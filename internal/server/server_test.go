package server

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/n44897162-eng/wiretwin/internal/exporter"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

type studioFixture struct {
	store   *storage.Store
	session *model.Session
	seq     int
}

func newStudioFixture(t *testing.T, name string) *studioFixture {
	t.Helper()
	st, err := storage.Open(filepath.Join(t.TempDir(), "studio.wt"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	sess, err := st.CreateSession(name, "test")
	if err != nil {
		t.Fatal(err)
	}
	return &studioFixture{store: st, session: sess}
}

func (f *studioFixture) blob(t *testing.T, b []byte) string {
	t.Helper()
	h, err := f.store.PutBlobBytes(b)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func (f *studioFixture) add(t *testing.T, method, path string, status int, reqBody, reqCT string, respBody []byte, respCT, proto string, frames []model.Frame) *model.Exchange {
	t.Helper()
	f.seq++
	var reqHash, respHash string
	if reqBody != "" {
		reqHash = f.blob(t, []byte(reqBody))
	}
	if len(respBody) > 0 {
		respHash = f.blob(t, respBody)
	}
	ex := &model.Exchange{
		SessionID: f.session.ID, Seq: f.seq, Method: method, Scheme: "http", Host: "127.0.0.1",
		Path: path, URL: "http://127.0.0.1" + path, Protocol: proto, Status: status,
		RequestHeaders: model.Headers{}, ResponseHeaders: model.Headers{},
		RequestBodyHash: reqHash, ResponseBodyHash: respHash,
		RequestBodySize: int64(len(reqBody)), ResponseBodySize: int64(len(respBody)),
		RequestContentType: reqCT, ResponseContentType: respCT,
		StartedAtNs: 1_700_000_000_000_000_000 + int64(f.seq)*1_000_000,
		TTFTNs:      250_000, DurationNs: int64(f.seq) * 3_000_000,
		RequestPreview: truncateTest(reqBody, 200), ResponsePreview: truncateTest(string(respBody), 200),
		Frames: frames,
	}
	if reqCT != "" && reqBody != "" {
		ex.RequestHeaders.Set("Content-Type", reqCT)
	}
	if respCT != "" {
		ex.ResponseHeaders.Set("Content-Type", respCT)
	}
	if proto == model.ProtoWS {
		ex.Method = http.MethodGet
		ex.Status = 101
		ex.ResponseContentType = ""
	}
	if err := f.store.CreateExchange(ex); err != nil {
		t.Fatal(err)
	}
	return ex
}

func truncateTest(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

type mainStudioFixture struct {
	*studioFixture
	exs map[string]*model.Exchange
	sse []string
}

func newMainStudioFixture(t *testing.T) *mainStudioFixture {
	t.Helper()
	f := &mainStudioFixture{studioFixture: newStudioFixture(t, "Main Studio Session"), exs: map[string]*model.Exchange{}}
	const ct = "application/json"
	f.exs["order"] = f.add(t, http.MethodGet, "/api/orders/ord_1001", 200, "", "", []byte(`{"id":"ord_1001","status":"pending","total":12.5}`), ct, model.ProtoHTTP, nil)
	f.exs["list"] = f.add(t, http.MethodGet, "/api/orders", 200, "", "", []byte(`{"items":[{"id":"ord_1001","status":"pending"}],"total":1}`), ct, model.ProtoHTTP, nil)
	sseParts := []string{
		"data: {\"choices\":[{\"delta\":{\"content\":\"你好\"}}]}\n\n",
		"data: {\"choices\":[{\"delta\":{\"content\":\"，世界\"}}]}\n\n",
		"data: [DONE]\n\n",
	}
	f.sse = sseParts
	sseBody := strings.Join(sseParts, "")
	sseFrames := make([]model.Frame, 0, len(sseParts))
	off := int64(100)
	for i, p := range sseParts {
		sseFrames = append(sseFrames, model.Frame{
			Direction: model.DirS2C, Kind: model.FrameSSE, OffsetUs: off, DataHash: f.blob(t, []byte(p)), DataSize: len(p),
			Meta: map[string]any{"event": "message", "index": float64(i)},
		})
		off += 2200
	}
	f.exs["sse"] = f.add(t, http.MethodPost, "/v1/chat/completions", 200, `{"stream":true}`, ct, []byte(sseBody), "text/event-stream", model.ProtoSSE, sseFrames)
	join := []byte(`{"action":"join"}`)
	welcome := []byte(`{"type":"welcome","room":"general"}`)
	bin := []byte{0x57, 0x54, 0x53, 0x31, 1, 2, 3}
	wsFrames := []model.Frame{
		{Direction: model.DirC2S, Kind: model.FrameText, OffsetUs: 100, DataHash: f.blob(t, join), DataSize: len(join), Text: string(join), Meta: map[string]any{"opcode": float64(1), "fin": true}},
		{Direction: model.DirS2C, Kind: model.FrameText, OffsetUs: 5000, DataHash: f.blob(t, welcome), DataSize: len(welcome), Text: string(welcome), Meta: map[string]any{"opcode": float64(1)}},
		{Direction: model.DirS2C, Kind: model.FrameBinary, OffsetUs: 9000, DataHash: f.blob(t, bin), DataSize: len(bin), Meta: map[string]any{"opcode": float64(2)}},
	}
	f.exs["ws"] = f.add(t, http.MethodGet, "/ws/room", 101, "", "", nil, "", model.ProtoWS, wsFrames)
	binResp := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x01, 0x02}
	f.exs["binary"] = f.add(t, http.MethodGet, "/api/snapshot", 200, "", "", binResp, "application/octet-stream", model.ProtoHTTP, nil)
	f.exs["text"] = f.add(t, http.MethodGet, "/api/healthcheck", 200, "", "", []byte("ok"), "text/plain", model.ProtoHTTP, nil)
	f.exs["notfound"] = f.add(t, http.MethodGet, "/api/orders/ord_404", 404, "", "", []byte(`{"error":"not_found","id":"ord_404"}`), ct, model.ProtoHTTP, nil)
	return f
}

func rawJSONRequest(client *http.Client, method, rawURL string, body any) (int, map[string]any, []byte, error) {
	var rdr io.Reader
	if body != nil {
		switch b := body.(type) {
		case string:
			rdr = strings.NewReader(b)
		default:
			buf, err := json.Marshal(body)
			if err != nil {
				return 0, nil, nil, err
			}
			rdr = bytes.NewReader(buf)
		}
	}
	req, err := http.NewRequest(method, rawURL, rdr)
	if err != nil {
		return 0, nil, nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, nil, err
	}
	var m map[string]any
	if len(raw) > 0 && strings.HasPrefix(strings.TrimSpace(string(raw)), "{") {
		if err := json.Unmarshal(raw, &m); err != nil {
			return resp.StatusCode, nil, raw, fmt.Errorf("invalid JSON response from %s %s: %w\n%s", method, rawURL, err, raw)
		}
	}
	return resp.StatusCode, m, raw, nil
}

func doJSONRequest(t *testing.T, client *http.Client, method, rawURL string, body any) (int, map[string]any, []byte) {
	t.Helper()
	status, m, raw, err := rawJSONRequest(client, method, rawURL, body)
	if err != nil {
		t.Fatal(err)
	}
	return status, m, raw
}

func startStudio(t *testing.T, st *Studio) *httptest.Server {
	t.Helper()
	hs := httptest.NewServer(st.Handler())
	t.Cleanup(func() {
		hs.Close()
		st.Close()
	})
	return hs
}

func TestStudioCoreAPIsAndStaticAssets(t *testing.T) {
	f := newMainStudioFixture(t)
	studio, err := New(f.store, Options{SessionID: f.session.ID, NoReplay: true})
	if err != nil {
		t.Fatalf("New studio: %v", err)
	}
	hs := startStudio(t, studio)
	client := &http.Client{Timeout: 10 * time.Second}

	// Health & session.
	status, m, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/health", nil)
	if status != 200 || m["status"] != "ok" || m["session_id"] != f.session.ID {
		t.Fatalf("health: %d %v", status, m)
	}
	status, sess, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/session", nil)
	if status != 200 {
		t.Fatalf("session status %d", status)
	}
	if sess["session"].(map[string]any)["id"] != f.session.ID || sess["replay_running"] != false || sess["replay_url"] != "" {
		t.Fatalf("session payload: %v", sess)
	}
	if sess["diff_status"] != "idle" || sess["health_score"].(float64) != 100 || sess["rounds"].(float64) != 10 {
		t.Fatalf("session diff fields: %v", sess)
	}
	summary := sess["analysis_summary"].(map[string]any)
	if summary["exchange_count"].(float64) != 7 {
		t.Fatalf("analysis summary: %v", summary)
	}
	if rules, ok := sess["rules"].([]any); !ok || len(rules) != 0 {
		t.Fatalf("session rules: %v", sess["rules"])
	}

	// Overview.
	status, ov, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/overview", nil)
	if status != 200 {
		t.Fatalf("overview status %d", status)
	}
	kpis := ov["kpis"].(map[string]any)
	if kpis["requests"].(float64) != 7 || kpis["health_score"].(float64) != 86 || kpis["regressions"].(float64) != 0 {
		t.Fatalf("overview kpis: %v", kpis)
	}
	sc := ov["status_counts"].(map[string]any)
	if sc["2xx"].(float64) != 5 || sc["4xx"].(float64) != 1 || sc["other"].(float64) != 1 || sc["5xx"].(float64) != 0 {
		t.Fatalf("status counts: %v", sc)
	}
	if spark := ov["sparkline"].([]any); len(spark) != 12 {
		t.Fatalf("sparkline buckets: %d", len(spark))
	}
	protos := map[string]float64{}
	for _, p := range ov["protocols"].([]any) {
		pm := p.(map[string]any)
		protos[pm["name"].(string)] = pm["value"].(float64)
	}
	if protos["SSE"] != 1 || protos["WebSocket"] != 1 || protos["HTTP/1.1"] != 5 {
		t.Fatalf("protocol counts: %v", protos)
	}
	lat := ov["latency"].(map[string]any)
	if len(lat["bars"].([]any)) != 3 || len(lat["endpoints"].([]any)) == 0 {
		t.Fatalf("latency payload: %v", lat)
	}
	if ov["diff_available"] != false || len(ov["anomalies"].([]any)) != 0 || ov["replay_url"] != "" {
		t.Fatalf("overview diff/replay fields: %v", ov)
	}
	if ov["session"].(map[string]any)["name"] != "Main Studio Session" {
		t.Fatalf("overview session: %v", ov["session"])
	}

	// Endpoints and graph.
	status, eps, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/endpoints", nil)
	if status != 200 || len(eps["endpoints"].([]any)) < 6 {
		t.Fatalf("endpoints: %d %v", status, eps)
	}
	if _, ok := eps["noise_fields"].([]any); !ok {
		t.Fatalf("endpoints noise_fields missing: %v", eps)
	}
	status, graph, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/graph", nil)
	if status != 200 {
		t.Fatalf("graph status %d", status)
	}
	for _, k := range []string{"nodes", "edges", "cycles", "guards", "causal_edges", "stats"} {
		if _, ok := graph[k]; !ok {
			t.Errorf("graph missing %q", k)
		}
	}
	if graph["stats"].(map[string]any)["exchange_count"].(float64) != 7 {
		t.Fatalf("graph stats: %v", graph["stats"])
	}

	// Exchanges list & filters.
	status, exList, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/exchanges", nil)
	if status != 200 || exList["total"].(float64) != 7 {
		t.Fatalf("exchanges: %d %v", status, exList)
	}
	items := exList["items"].([]any)
	first := items[0].(map[string]any)
	for _, k := range []string{"id", "seq", "method", "path", "template", "endpoint", "protocol", "status", "duration_ms", "ttft_ms", "frame_count"} {
		if _, ok := first[k]; !ok {
			t.Errorf("exchange item missing %q: %v", k, first)
		}
	}
	if first["endpoint"] != "GET /api/orders/{id_1}" {
		t.Fatalf("unexpected first endpoint: %v", first["endpoint"])
	}
	checkFilter := func(query string, want int, check func(items []any)) {
		t.Helper()
		st, res, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/exchanges?"+query, nil)
		if st != 200 {
			t.Fatalf("filter %s status %d", query, st)
		}
		if int(res["total"].(float64)) != want {
			t.Fatalf("filter %s total=%v want %d", query, res["total"], want)
		}
		if check != nil {
			check(res["items"].([]any))
		}
	}
	checkFilter("protocol=sse", 1, func(items []any) {
		if items[0].(map[string]any)["path"] != "/v1/chat/completions" {
			t.Fatalf("sse filter: %v", items[0])
		}
	})
	checkFilter("protocol=ws", 1, nil)
	checkFilter("status=4xx", 1, func(items []any) {
		if items[0].(map[string]any)["status"].(float64) != 404 {
			t.Fatalf("4xx filter: %v", items[0])
		}
	})
	checkFilter("search=healthcheck", 1, nil)
	checkFilter("endpoint="+url.QueryEscape("GET /api/orders/{id_1}"), 2, nil)
	st, paged, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/exchanges?limit=2&offset=1", nil)
	if st != 200 || paged["total"].(float64) != 7 || len(paged["items"].([]any)) != 2 {
		t.Fatalf("pagination: %d total=%v items=%d", st, paged["total"], len(paged["items"].([]any)))
	}
	checkFilter("protocol=graphql", 0, nil)

	// Exchange detail: JSON, SSE frames, WS frames, binary body.
	orderID := int64(f.exs["order"].ID)
	status, detail, _ := doJSONRequest(t, client, "GET", fmt.Sprintf("%s/api/exchanges/%d", hs.URL, orderID), nil)
	if status != 200 {
		t.Fatalf("detail status %d", status)
	}
	if detail["exchange"].(map[string]any)["template"] != "/api/orders/{id_1}" {
		t.Fatalf("detail template: %v", detail["exchange"])
	}
	rb := detail["response_body"].(map[string]any)
	if rb["kind"] != "json" || !strings.Contains(rb["text"].(string), `"total": 12.5`) {
		t.Fatalf("order response body view: %v", rb)
	}
	sseID := int64(f.exs["sse"].ID)
	_, sseDetail, _ := doJSONRequest(t, client, "GET", fmt.Sprintf("%s/api/exchanges/%d", hs.URL, sseID), nil)
	if sseDetail["request_body"].(map[string]any)["kind"] != "json" {
		t.Fatalf("SSE request body view: %v", sseDetail["request_body"])
	}
	sseFrames := sseDetail["frames"].([]any)
	if len(sseFrames) != 3 {
		t.Fatalf("SSE frames count: %d", len(sseFrames))
	}
	f0 := sseFrames[0].(map[string]any)
	if f0["direction"] != model.DirS2C || f0["kind"] != model.FrameSSE || f0["hex"] != hex.EncodeToString([]byte(f.sse[0])) || !strings.Contains(f0["text"].(string), "你好") || f0["base64"] == "" {
		t.Fatalf("SSE frame detail: %v", f0)
	}
	wsID := int64(f.exs["ws"].ID)
	_, wsDetail, _ := doJSONRequest(t, client, "GET", fmt.Sprintf("%s/api/exchanges/%d", hs.URL, wsID), nil)
	wsFrames := wsDetail["frames"].([]any)
	if len(wsFrames) != 3 {
		t.Fatalf("WS frames count: %d", len(wsFrames))
	}
	wsBin := wsFrames[2].(map[string]any)
	if wsBin["direction"] != model.DirS2C || wsBin["kind"] != model.FrameBinary || wsBin["hex"] != hex.EncodeToString([]byte{0x57, 0x54, 0x53, 0x31, 1, 2, 3}) {
		t.Fatalf("WS binary frame detail: %v", wsBin)
	}
	binID := int64(f.exs["binary"].ID)
	_, binDetail, _ := doJSONRequest(t, client, "GET", fmt.Sprintf("%s/api/exchanges/%d", hs.URL, binID), nil)
	bb := binDetail["response_body"].(map[string]any)
	wantB64 := base64.StdEncoding.EncodeToString([]byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x01, 0x02})
	if bb["kind"] != "binary" || bb["base64"] != wantB64 || bb["size"].(float64) != 11 || bb["sha256"] == "" || bb["magic"] == "" {
		t.Fatalf("binary body view: %v", bb)
	}
	textID := int64(f.exs["text"].ID)
	_, textDetail, _ := doJSONRequest(t, client, "GET", fmt.Sprintf("%s/api/exchanges/%d", hs.URL, textID), nil)
	tb := textDetail["response_body"].(map[string]any)
	if tb["kind"] != "text" || tb["text"] != "ok" {
		t.Fatalf("text body view: %v", tb)
	}
	// Detail error paths.
	if st, _, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/exchanges/not-a-number", nil); st != 400 {
		t.Fatalf("invalid id status %d", st)
	}
	if st, _, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/exchanges/999999", nil); st != 404 {
		t.Fatalf("unknown id status %d", st)
	}
	if st, _, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/nope", nil); st != 404 {
		t.Fatalf("unknown api status %d", st)
	}
	if st, _, _ := doJSONRequest(t, client, "POST", hs.URL+"/api/health", nil); st != 404 {
		t.Fatalf("wrong method status %d", st)
	}

	// Static assets: embedded Studio, no external CDN, SPA fallback.
	resp, err := client.Get(hs.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	indexHTML, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Content-Type"), "text/html") || !strings.Contains(string(indexHTML), `<div id="root">`) {
		t.Fatalf("index response: %d %s", resp.StatusCode, indexHTML)
	}
	if strings.Contains(string(indexHTML), `src="http`) || strings.Contains(string(indexHTML), `href="http`) || strings.Contains(string(indexHTML), "cdn.") {
		t.Fatalf("index references external resources:\n%s", indexHTML)
	}
	// Extract asset paths from index.
	var assetPaths []string
	for _, part := range strings.Split(string(indexHTML), `"`) {
		if strings.HasPrefix(part, "/assets/") && !strings.Contains(part, " ") {
			assetPaths = append(assetPaths, part)
		}
	}
	if len(assetPaths) < 2 {
		t.Fatalf("expected JS/CSS asset references in index: %v", assetPaths)
	}
	for _, ap := range assetPaths {
		r, err := client.Get(hs.URL + ap)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(r.Body)
		r.Body.Close()
		if r.StatusCode != 200 || len(b) == 0 || r.Header.Get("Cache-Control") == "" {
			t.Fatalf("asset %s: status=%d len=%d cache=%q", ap, r.StatusCode, len(b), r.Header.Get("Cache-Control"))
		}
		if strings.HasSuffix(ap, ".js") && !strings.Contains(r.Header.Get("Content-Type"), "javascript") {
			t.Fatalf("asset %s content-type=%q", ap, r.Header.Get("Content-Type"))
		}
		if strings.HasSuffix(ap, ".css") && !strings.Contains(r.Header.Get("Content-Type"), "text/css") {
			t.Fatalf("asset %s content-type=%q", ap, r.Header.Get("Content-Type"))
		}
	}
	// SPA route fallback returns index, missing asset returns 404, HEAD/405 semantics.
	resp, err = client.Get(hs.URL + "/traffic/orders")
	if err != nil {
		t.Fatal(err)
	}
	spaBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(spaBody), `<div id="root">`) {
		t.Fatalf("SPA fallback: %d", resp.StatusCode)
	}
	if resp, _ := client.Get(hs.URL + "/assets/missing-file.js"); resp.StatusCode != 404 {
		t.Fatalf("missing asset status %d", resp.StatusCode)
	}
	if resp, _ := client.Post(hs.URL+"/", "text/plain", nil); resp.StatusCode != 405 {
		t.Fatalf("POST / status %d", resp.StatusCode)
	}
	reqHead, _ := http.NewRequest("HEAD", hs.URL+"/", nil)
	resp, err = client.Do(reqHead)
	if err != nil {
		t.Fatal(err)
	}
	headBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || len(headBody) != 0 {
		t.Fatalf("HEAD / status=%d body=%d", resp.StatusCode, len(headBody))
	}
	// Embedded JS/CSS bundle must not reference external CDNs.
	for _, ap := range assetPaths {
		r, _ := client.Get(hs.URL + ap)
		b, _ := io.ReadAll(r.Body)
		r.Body.Close()
		s := string(b)
		if strings.Contains(s, "https://cdn.") || strings.Contains(s, "unpkg.com") || strings.Contains(s, "cdnjs.cloudflare.com") || strings.Contains(s, "fonts.googleapis.com") {
			t.Fatalf("asset %s references external CDN", ap)
		}
	}
}

func TestStudioWSOnlyOverviewHealth(t *testing.T) {
	f := newStudioFixture(t, "WS Only")
	bin := []byte{0x57, 0x54, 0x53, 0x31, 9, 8, 7}
	frames := []model.Frame{
		{Direction: model.DirC2S, Kind: model.FrameText, OffsetUs: 100, DataHash: f.blob(t, []byte(`{"action":"join"}`)), DataSize: 16, Text: `{"action":"join"}`, Meta: map[string]any{"opcode": float64(1), "fin": true}},
		{Direction: model.DirS2C, Kind: model.FrameBinary, OffsetUs: 4000, DataHash: f.blob(t, bin), DataSize: len(bin), Meta: map[string]any{"opcode": float64(2)}},
	}
	f.add(t, http.MethodGet, "/ws/room", 101, "", "", nil, "", model.ProtoWS, frames)
	studio, err := New(f.store, Options{SessionID: f.session.ID, NoReplay: true})
	if err != nil {
		t.Fatalf("New studio: %v", err)
	}
	hs := startStudio(t, studio)
	client := &http.Client{Timeout: 5 * time.Second}
	status, ov, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/overview", nil)
	if status != 200 {
		t.Fatalf("overview status %d", status)
	}
	kpis := ov["kpis"].(map[string]any)
	if kpis["requests"].(float64) != 1 || kpis["health_score"].(float64) != 100 {
		t.Fatalf("WS-only overview health wrong (101 counted as failure): %v", kpis)
	}
	sc := ov["status_counts"].(map[string]any)
	if sc["other"].(float64) != 1 || sc["4xx"].(float64) != 0 || sc["5xx"].(float64) != 0 {
		t.Fatalf("WS-only status counts: %v", sc)
	}
	protos := ov["protocols"].([]any)
	if len(protos) != 1 || protos[0].(map[string]any)["name"] != "WebSocket" {
		t.Fatalf("WS-only protocols: %v", protos)
	}
	spark := ov["sparkline"].([]any)
	var errs float64
	for _, sp := range spark {
		errs += sp.(map[string]any)["errors"].(float64)
	}
	if errs != 0 {
		t.Fatalf("WS-only sparkline errors: %v", errs)
	}
}

func newDiffStudioFixture(t *testing.T) (*studioFixture, *httptest.Server, *httptest.Server) {
	t.Helper()
	f := newStudioFixture(t, "Diff Studio Session")
	f.add(t, http.MethodGet, "/api/orders/ord_1001", 200, "", "", []byte(`{"id":"ord_1001","price":12.5,"request_id":"base"}`), "application/json", model.ProtoHTTP, nil)
	var seq int64
	srvA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt64(&seq, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"id":"ord_1001","price":12.5,"request_id":"a-%d"}`, n)
	}))
	t.Cleanup(srvA.Close)
	srvB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt64(&seq, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"id":"ord_1001","price":"12.5","request_id":"b-%d"}`, n)
	}))
	t.Cleanup(srvB.Close)
	return f, srvA, srvB
}

func TestStudioDiffRunNoiseToggleAndPersistence(t *testing.T) {
	f, srvA, srvB := newDiffStudioFixture(t)
	studio, err := New(f.store, Options{SessionID: f.session.ID, NoReplay: true})
	if err != nil {
		t.Fatalf("New studio: %v", err)
	}
	hs := startStudio(t, studio)
	client := &http.Client{Timeout: 15 * time.Second}

	// Before diff: idle, missing targets -> 400.
	status, diff, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/diff", nil)
	if status != 200 || diff["status"] != "idle" {
		t.Fatalf("initial diff payload: %d %v", status, diff)
	}
	status, body, _ := doJSONRequest(t, client, "POST", hs.URL+"/api/diff/run", map[string]any{})
	if status != 400 || !strings.Contains(fmt.Sprint(body["error"]), "not configured") {
		t.Fatalf("diff without targets: %d %v", status, body)
	}
	// Invalid target -> 400 and error status.
	status, body, _ = doJSONRequest(t, client, "POST", hs.URL+"/api/diff/run", map[string]any{"target_a": "ftp://bad", "target_b": srvB.URL})
	if status != 400 || !strings.Contains(fmt.Sprint(body["error"]), "http") {
		t.Fatalf("invalid target diff: %d %v", status, body)
	}
	dp := body["diff"].(map[string]any)
	if dp["status"] != "error" || dp["error"] == "" {
		t.Fatalf("diff error payload: %v", dp)
	}
	// Valid run: price type drift active, request_id masked noise.
	status, body, _ = doJSONRequest(t, client, "POST", hs.URL+"/api/diff/run", map[string]any{"target_a": srvA.URL, "target_b": srvB.URL, "rounds": 2})
	if status != 200 {
		t.Fatalf("diff run status=%d body=%v", status, body)
	}
	if body["status"] != "done" || body["error"] != "" {
		t.Fatalf("diff run payload: %v", body)
	}
	res := body["result"].(map[string]any)
	sum := res["summary"].(map[string]any)
	if sum["regressions"].(float64) != 1 || sum["type_drifts"].(float64) != 1 || sum["noise_masked"].(float64) < 1 || sum["exit_code"].(float64) != 1 {
		t.Fatalf("diff summary: %v", sum)
	}
	findings := res["findings"].([]any)
	if len(findings) != 1 || findings[0].(map[string]any)["path"] != "$.price" || findings[0].(map[string]any)["category"] != "TYPE_DRIFT" {
		t.Fatalf("diff findings: %v", findings)
	}
	masked := res["masked"].([]any)
	foundReqMasked := false
	for _, mf := range masked {
		if mf.(map[string]any)["path"] == "$.request_id" {
			foundReqMasked = true
		}
	}
	if !foundReqMasked {
		t.Fatalf("request_id not masked: %v", masked)
	}
	if sum["health_score"].(float64) != 90 {
		t.Fatalf("health after type drift = %v", sum["health_score"])
	}
	// Session health reflects diff result.
	_, sess, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/session", nil)
	if sess["diff_status"] != "done" || sess["health_score"].(float64) != 90 || sess["targets"].(map[string]any)["a"] != srvA.URL {
		t.Fatalf("session after diff: %v", sess)
	}

	activeCount := func(resp map[string]any) float64 {
		return resp["diff"].(map[string]any)["result"].(map[string]any)["summary"].(map[string]any)["regressions"].(float64)
	}
	healthOf := func(resp map[string]any) float64 {
		return resp["diff"].(map[string]any)["result"].(map[string]any)["summary"].(map[string]any)["health_score"].(float64)
	}
	// Ignore price -> no active regressions, health 100.
	status, resp, _ := doJSONRequest(t, client, "POST", hs.URL+"/api/noise", map[string]any{"path": "$.price", "action": "ignore", "reason": "pricing"})
	if status != 200 || activeCount(resp) != 0 || healthOf(resp) != 100 {
		t.Fatalf("ignore price: %d %v", status, resp)
	}
	if rules := resp["rules"].([]any); len(rules) != 1 || rules[0].(map[string]any)["action"] != "ignore" {
		t.Fatalf("ignore price rules: %v", resp["rules"])
	}
	// Strong request_id unmasks auto noise; price remains ignored -> 1 active.
	status, resp, _ = doJSONRequest(t, client, "POST", hs.URL+"/api/noise", map[string]any{"path": "$.request_id", "action": "strong", "reason": "must match"})
	if status != 200 || activeCount(resp) != 1 || healthOf(resp) >= 100 {
		t.Fatalf("strong request_id: %d %v", status, resp)
	}
	strongFindings := resp["diff"].(map[string]any)["result"].(map[string]any)["findings"].([]any)
	if len(strongFindings) != 1 || strongFindings[0].(map[string]any)["path"] != "$.request_id" {
		t.Fatalf("strong request_id findings: %v", strongFindings)
	}
	// Auto request_id restores noise masking -> 0 active.
	status, resp, _ = doJSONRequest(t, client, "POST", hs.URL+"/api/noise", map[string]any{"path": "$.request_id", "action": "auto"})
	if status != 200 || activeCount(resp) != 0 || healthOf(resp) != 100 {
		t.Fatalf("auto request_id: %d %v", status, resp)
	}
	// Auto price removes ignore rule -> price drift active again.
	status, resp, _ = doJSONRequest(t, client, "POST", hs.URL+"/api/noise", map[string]any{"path": "$.price", "action": "auto"})
	if status != 200 || activeCount(resp) != 1 || healthOf(resp) != 90 {
		t.Fatalf("auto price: %d %v", status, resp)
	}
	if emptyRules, ok := resp["rules"].([]any); !ok || len(emptyRules) != 0 {
		t.Fatalf("auto price must return empty rules array (not null): %#v", resp["rules"])
	}
	diffRules := resp["diff"].(map[string]any)["result"].(map[string]any)["rules"]
	if emptyRules, ok := diffRules.([]any); !ok || len(emptyRules) != 0 {
		t.Fatalf("auto price diff.result.rules must be empty array (not null): %#v", diffRules)
	}
	// Persist ignore price for reload.
	status, resp, _ = doJSONRequest(t, client, "POST", hs.URL+"/api/noise", map[string]any{"path": "$.price", "action": "ignore"})
	if status != 200 || activeCount(resp) != 0 {
		t.Fatalf("persist ignore price: %d %v", status, resp)
	}
	// Rules endpoint and DB state.
	_, rulesResp, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/rules", nil)
	if rules := rulesResp["rules"].([]any); len(rules) != 1 || rules[0].(map[string]any)["path"] != "$.price" {
		t.Fatalf("rules endpoint: %v", rulesResp)
	}
	dbRules, err := f.store.ListNoiseRules(f.session.ID)
	if err != nil || len(dbRules) != 1 || dbRules[0].Action != model.RuleIgnore {
		t.Fatalf("db rules: %+v err=%v", dbRules, err)
	}
	// Noise validation errors.
	for _, bad := range []map[string]any{
		{"path": "$.price", "action": "bogus"},
		{"path": "", "action": "ignore"},
	} {
		if st, _, _ := doJSONRequest(t, client, "POST", hs.URL+"/api/noise", bad); st != 400 {
			t.Errorf("noise %v status %d want 400", bad, st)
		}
	}
	if st, _, _ := doJSONRequest(t, client, "POST", hs.URL+"/api/noise", "{bad json"); st != 400 {
		t.Errorf("bad noise JSON status %d", st)
	}
	hs.Close()
	studio.Close()

	// Reload studio with same store/session: DB rule must be loaded.
	studio2, err := New(f.store, Options{SessionID: f.session.ID, NoReplay: true})
	if err != nil {
		t.Fatalf("reload studio: %v", err)
	}
	hs2 := startStudio(t, studio2)
	_, sess2, _ := doJSONRequest(t, client, "GET", hs2.URL+"/api/session", nil)
	rules2 := sess2["rules"].([]any)
	if len(rules2) != 1 || rules2[0].(map[string]any)["path"] != "$.price" || rules2[0].(map[string]any)["action"] != "ignore" {
		t.Fatalf("reloaded rules: %v", rules2)
	}
	if sess2["diff_status"] != "idle" || sess2["health_score"].(float64) != 100 {
		t.Fatalf("reloaded session state: %v", sess2)
	}
	// Re-run diff on reloaded studio: ignore rule applies immediately.
	status, body, _ = doJSONRequest(t, client, "POST", hs2.URL+"/api/diff/run", map[string]any{"target_a": srvA.URL, "target_b": srvB.URL, "rounds": 2})
	if status != 200 {
		t.Fatalf("reloaded diff status %d", status)
	}
	if s := body["result"].(map[string]any)["summary"].(map[string]any); s["regressions"].(float64) != 0 || s["health_score"].(float64) != 100 {
		t.Fatalf("reloaded diff should apply persisted ignore rule: %v", s)
	}
}

func newReplayStudioFixture(t *testing.T) *studioFixture {
	t.Helper()
	f := newStudioFixture(t, "Replay Studio Session")
	const ct = "application/json"
	f.add(t, http.MethodGet, "/api/orders/ord_1001", 200, "", "", []byte(`{"id":"ord_1001","status":"pending","total":12.5}`), ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodGet, "/api/orders", 200, "", "", []byte(`{"items":[{"id":"ord_1001","status":"pending"}],"total":1}`), ct, model.ProtoHTTP, nil)
	return f
}

func TestStudioReplayChaosTelemetryLogs(t *testing.T) {
	f := newReplayStudioFixture(t)
	studio, err := New(f.store, Options{SessionID: f.session.ID})
	if err != nil {
		t.Fatalf("New studio: %v", err)
	}
	hs := startStudio(t, studio)
	client := &http.Client{Timeout: 5 * time.Second}

	// Embedded replay is running by default.
	_, rp, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/replay", nil)
	if rp["running"] != true {
		t.Fatalf("embedded replay not running: %v", rp)
	}
	replayURL, _ := rp["url"].(string)
	if !strings.HasPrefix(replayURL, "http://127.0.0.1:") {
		t.Fatalf("replay url: %q", replayURL)
	}
	if rp["seed"].(float64) != 42 {
		t.Fatalf("replay seed: %v", rp["seed"])
	}
	// Replay normal and unknown ID (synthesized fallback).
	resp, err := client.Get(replayURL + "/api/orders/ord_1001")
	if err != nil {
		t.Fatalf("replay request: %v", err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(b), `"ord_1001"`) {
		t.Fatalf("replay known ID: %d %s", resp.StatusCode, b)
	}
	resp, err = client.Get(replayURL + "/api/orders/ord_777777")
	if err != nil {
		t.Fatal(err)
	}
	b, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || resp.Header.Get("X-Wiretwin-Fallback") != "synthesized" || !strings.Contains(string(b), `"ord_777777"`) {
		t.Fatalf("replay synthesized fallback: %d %s headers=%v", resp.StatusCode, b, resp.Header)
	}
	// Telemetry snapshot reflects both replay requests.
	_, tel, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/telemetry", nil)
	if tel["running"] != true || tel["replay_url"] != replayURL {
		t.Fatalf("telemetry envelope: %v", tel)
	}
	snap := tel["snapshot"].(map[string]any)
	if snap["total"].(float64) != 2 || snap["status_2xx"].(float64) != 2 || len(snap["recent"].([]any)) != 2 {
		t.Fatalf("telemetry snapshot: %v", snap)
	}
	if snap["recent"].([]any)[0].(map[string]any)["path"] != "/api/orders/ord_777777" {
		t.Fatalf("telemetry recent order: %v", snap["recent"])
	}
	// Logs include studio logs and proxy request logs, newest first.
	_, logsResp, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/logs", nil)
	logs := logsResp["logs"].([]any)
	if len(logs) < 3 {
		t.Fatalf("logs too short: %v", logs)
	}
	sources := map[string]bool{}
	for _, l := range logs {
		sources[l.(map[string]any)["source"].(string)] = true
	}
	if !sources["studio"] || !sources["proxy"] {
		t.Fatalf("logs sources missing: %v", sources)
	}
	// Chaos config GET + invalid PUT + valid PUT.
	_, chaosResp, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/replay/chaos", nil)
	if !strings.Contains(chaosResp["yaml"].(string), "seed: 42") {
		t.Fatalf("chaos yaml: %v", chaosResp["yaml"])
	}
	if st, _, _ := doJSONRequest(t, client, "PUT", hs.URL+"/api/replay/chaos", "status_rate: 2\n"); st != 400 {
		t.Fatalf("invalid chaos status %d", st)
	}
	status, chaosResp, _ := doJSONRequest(t, client, "PUT", hs.URL+"/api/replay/chaos", "enabled: true\nseed: 77\nstatus_rate: 1.0\nstatus_codes:\n  - 503\n")
	if status != 200 || chaosResp["status"] != "updated" || chaosResp["running"] != true {
		t.Fatalf("chaos update: %d %v", status, chaosResp)
	}
	cfg := chaosResp["config"].(map[string]any)
	if cfg["seed"].(float64) != 77 || cfg["status_rate"].(float64) != 1.0 {
		t.Fatalf("chaos config: %v", cfg)
	}
	// Next replay request gets injected 503.
	resp, err = client.Get(replayURL + "/api/orders/ord_1001")
	if err != nil {
		t.Fatal(err)
	}
	b, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 503 || resp.Header.Get("X-Wiretwin-Chaos") != "status_inject" || !strings.Contains(string(b), "chaos_injected") {
		t.Fatalf("chaos 503 response: %d %s headers=%v", resp.StatusCode, b, resp.Header)
	}
	_, tel, _ = doJSONRequest(t, client, "GET", hs.URL+"/api/telemetry", nil)
	snap = tel["snapshot"].(map[string]any)
	if snap["status_5xx"].(float64) != 1 || snap["faults"].(float64) != 1 {
		t.Fatalf("telemetry after chaos: %v", snap)
	}
	// Stop replay -> running false, old URL stops serving, telemetry resets envelope.
	status, rp, _ = doJSONRequest(t, client, "POST", hs.URL+"/api/replay/stop", nil)
	if status != 200 || rp["running"] != false || rp["url"] != "" {
		t.Fatalf("replay stop: %d %v", status, rp)
	}
	_, tel, _ = doJSONRequest(t, client, "GET", hs.URL+"/api/telemetry", nil)
	if tel["running"] != false || tel["snapshot"].(map[string]any)["total"].(float64) != 0 {
		t.Fatalf("telemetry after stop: %v", tel)
	}
	shortClient := &http.Client{Timeout: 800 * time.Millisecond}
	if _, err := shortClient.Get(replayURL + "/api/orders/ord_1001"); err == nil {
		t.Fatalf("stopped replay URL still served requests")
	}
	// Start replay -> chaos config persists across restart.
	status, rp, _ = doJSONRequest(t, client, "POST", hs.URL+"/api/replay/start", nil)
	if status != 200 || rp["running"] != true || rp["url"] == "" {
		t.Fatalf("replay start: %d %v", status, rp)
	}
	replayURL2 := rp["url"].(string)
	resp, err = client.Get(replayURL2 + "/api/orders/ord_1001")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 503 {
		t.Fatalf("chaos config should persist after start, got %d", resp.StatusCode)
	}
	// Disable chaos -> normal 200 again.
	status, chaosResp, _ = doJSONRequest(t, client, "PUT", hs.URL+"/api/replay/chaos", map[string]any{"enabled": false, "seed": 42})
	if status != 200 {
		t.Fatalf("disable chaos status %d", status)
	}
	resp, err = client.Get(replayURL2 + "/api/orders/ord_1001")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("after disabling chaos status %d", resp.StatusCode)
	}
	// Restart -> new URL, still works.
	status, rp, _ = doJSONRequest(t, client, "POST", hs.URL+"/api/replay/restart", nil)
	if status != 200 || rp["running"] != true || rp["url"] == replayURL2 {
		t.Fatalf("replay restart: %d %v", status, rp)
	}
	replayURL3 := rp["url"].(string)
	resp, err = client.Get(replayURL3 + "/api/orders/ord_1001")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("after restart status %d", resp.StatusCode)
	}

	// Telemetry WebSocket pushes envelopes and live updates.
	wsURL := "ws" + strings.TrimPrefix(hs.URL, "http") + "/ws/telemetry"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("telemetry WS dial: %v", err)
	}
	defer conn.Close()
	readEnvelope := func() map[string]any {
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		var env map[string]any
		if err := conn.ReadJSON(&env); err != nil {
			t.Fatalf("telemetry WS read: %v", err)
		}
		return env
	}
	env := readEnvelope()
	if env["type"] != "telemetry" {
		t.Fatalf("telemetry WS type: %v", env)
	}
	data := env["data"].(map[string]any)
	if data["running"] != true || data["replay_url"] != replayURL3 {
		t.Fatalf("telemetry WS initial data: %v", data)
	}
	resp, err = client.Get(replayURL3 + "/api/orders/ord_1001")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	deadline := time.Now().Add(3 * time.Second)
	sawUpdate := false
	for time.Now().Before(deadline) {
		env = readEnvelope()
		d := env["data"].(map[string]any)
		if d["snapshot"].(map[string]any)["total"].(float64) >= 1 {
			sawUpdate = true
			break
		}
	}
	if !sawUpdate {
		t.Fatal("telemetry WS did not push replay request updates")
	}

	// NoReplay option: starts stopped, can start/stop explicitly.
	studio2, err := New(f.store, Options{SessionID: f.session.ID, NoReplay: true})
	if err != nil {
		t.Fatalf("New NoReplay studio: %v", err)
	}
	hs2 := startStudio(t, studio2)
	_, rp, _ = doJSONRequest(t, client, "GET", hs2.URL+"/api/replay", nil)
	if rp["running"] != false {
		t.Fatalf("NoReplay studio replay running: %v", rp)
	}
	status, rp, _ = doJSONRequest(t, client, "POST", hs2.URL+"/api/replay/start", nil)
	if status != 200 || rp["running"] != true {
		t.Fatalf("NoReplay start: %d %v", status, rp)
	}
	status, rp, _ = doJSONRequest(t, client, "POST", hs2.URL+"/api/replay/stop", nil)
	if status != 200 || rp["running"] != false {
		t.Fatalf("NoReplay stop: %d %v", status, rp)
	}
}

func TestStudioExportAndLogs(t *testing.T) {
	f := newMainStudioFixture(t)
	studio, err := New(f.store, Options{SessionID: f.session.ID, NoReplay: true})
	if err != nil {
		t.Fatalf("New studio: %v", err)
	}
	hs := startStudio(t, studio)
	client := &http.Client{Timeout: 10 * time.Second}

	export := func(format string) map[string]any {
		t.Helper()
		status, body, _ := doJSONRequest(t, client, "POST", hs.URL+"/api/export", map[string]any{"format": format})
		if status != 200 {
			t.Fatalf("export %s status %d body=%v", format, status, body)
		}
		return body
	}
	openapi := export("openapi")
	files := openapi["files"].([]any)
	if len(files) != 1 || files[0].(map[string]any)["name"] != "openapi.yaml" || files[0].(map[string]any)["content_type"] != "application/yaml; charset=utf-8" {
		t.Fatalf("openapi export files: %v", files)
	}
	oaText := files[0].(map[string]any)["content"].(string)
	if err := exporter.ValidateOpenAPI(oaText); err != nil {
		t.Fatalf("exported openapi invalid: %v", err)
	}
	pytest := export("pytest")
	pfiles := pytest["files"].([]any)
	names := map[string]string{}
	for _, pf := range pfiles {
		pm := pf.(map[string]any)
		names[pm["name"].(string)] = pm["content_type"].(string)
	}
	if len(names) != 2 || names["test_wiretwin_contract.py"] != "text/x-python; charset=utf-8" || names["requirements.txt"] != "text/plain; charset=utf-8" {
		t.Fatalf("pytest export files: %v", names)
	}
	k6 := export("k6")
	kfiles := k6["files"].([]any)
	if len(kfiles) != 1 || kfiles[0].(map[string]any)["name"] != "wiretwin_load_test.js" || !strings.Contains(kfiles[0].(map[string]any)["content"].(string), "export const options") {
		t.Fatalf("k6 export files: %v", kfiles)
	}
	// Rules YAML export and one-click download endpoint.
	if st, _, _ := doJSONRequest(t, client, "POST", hs.URL+"/api/noise", map[string]any{"path": "$.price", "action": "ignore", "reason": "rules export test"}); st != 200 {
		t.Fatalf("create rule for export status %d", st)
	}
	rulesExp := export("rules")
	rfiles := rulesExp["files"].([]any)
	if len(rfiles) != 1 || rfiles[0].(map[string]any)["name"] != ".wiretwin-rules.yaml" || rfiles[0].(map[string]any)["content_type"] != "application/yaml; charset=utf-8" {
		t.Fatalf("rules export files: %v", rfiles)
	}
	ruleContent := rfiles[0].(map[string]any)["content"].(string)
	if !strings.Contains(ruleContent, "path: $.price") || !strings.Contains(ruleContent, "action: ignore") {
		t.Fatalf("rules export content: %s", ruleContent)
	}
	ruleResp, err := client.Get(hs.URL + "/api/rules/export")
	if err != nil {
		t.Fatal(err)
	}
	ruleBody, _ := io.ReadAll(ruleResp.Body)
	ruleResp.Body.Close()
	if ruleResp.StatusCode != 200 || !strings.Contains(ruleResp.Header.Get("Content-Type"), "application/yaml") || !strings.Contains(ruleResp.Header.Get("Content-Disposition"), ".wiretwin-rules.yaml") || !strings.Contains(string(ruleBody), "path: $.price") {
		t.Fatalf("rules download: status=%d headers=%v body=%s", ruleResp.StatusCode, ruleResp.Header, ruleBody)
	}
	// Export error paths.
	if st, _, _ := doJSONRequest(t, client, "POST", hs.URL+"/api/export", map[string]any{"format": "bogus"}); st != 400 {
		t.Fatalf("bogus export status %d", st)
	}
	if st, _, _ := doJSONRequest(t, client, "POST", hs.URL+"/api/export", "{bad"); st != 400 {
		t.Fatalf("bad export json status %d", st)
	}
	// Zip downloads.
	for _, tc := range []struct {
		format string
		names  []string
	}{{"openapi", []string{"openapi.yaml"}}, {"pytest", []string{"requirements.txt", "test_wiretwin_contract.py"}}, {"k6", []string{"wiretwin_load_test.js"}}, {"rules", []string{".wiretwin-rules.yaml"}}} {
		resp, err := client.Get(hs.URL + "/api/export/" + tc.format + "/download")
		if err != nil {
			t.Fatal(err)
		}
		zb, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Content-Type"), "application/zip") || !strings.Contains(resp.Header.Get("Content-Disposition"), "wiretwin-"+tc.format+".zip") {
			t.Fatalf("zip %s: status=%d headers=%v", tc.format, resp.StatusCode, resp.Header)
		}
		zr, err := zip.NewReader(bytes.NewReader(zb), int64(len(zb)))
		if err != nil {
			t.Fatalf("zip %s invalid: %v", tc.format, err)
		}
		var got []string
		for _, zf := range zr.File {
			got = append(got, zf.Name)
			rc, _ := zf.Open()
			content, _ := io.ReadAll(rc)
			rc.Close()
			if len(content) == 0 {
				t.Errorf("zip %s file %s empty", tc.format, zf.Name)
			}
			if zf.Name == "openapi.yaml" {
				if err := exporter.ValidateOpenAPI(string(content)); err != nil {
					t.Fatalf("zipped openapi invalid: %v", err)
				}
			}
		}
		if strings.Join(got, ",") != strings.Join(tc.names, ",") {
			t.Fatalf("zip %s entries=%v want %v", tc.format, got, tc.names)
		}
	}
	if st, _, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/export/bogus/download", nil); st != 400 {
		t.Fatalf("bogus zip status %d", st)
	}
	// Logs contain export audit entries.
	_, logsResp, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/logs", nil)
	foundExport := false
	for _, l := range logsResp["logs"].([]any) {
		lm := l.(map[string]any)
		if lm["source"] == "export" && strings.Contains(lm["message"].(string), "contract") {
			foundExport = true
		}
	}
	if !foundExport {
		t.Fatalf("export logs missing: %v", logsResp["logs"])
	}
}

func TestStudioConcurrentRequestsRaceFree(t *testing.T) {
	f := newReplayStudioFixture(t)
	studio, err := New(f.store, Options{SessionID: f.session.ID})
	if err != nil {
		t.Fatalf("New studio: %v", err)
	}
	hs := startStudio(t, studio)
	client := &http.Client{Timeout: 10 * time.Second}
	_, rp, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/replay", nil)
	replayURL := rp["url"].(string)
	exID := f.seq
	errs := make(chan string, 200)
	var wg sync.WaitGroup
	for w := 0; w < 6; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			paths := []string{"/api/overview", "/api/exchanges", "/api/endpoints", "/api/graph", "/api/session", "/api/telemetry", "/api/logs", "/api/rules", fmt.Sprintf("/api/exchanges/%d", exID)}
			for i := 0; i < 18; i++ {
				p := paths[(w+i)%len(paths)]
				resp, err := client.Get(hs.URL + p)
				if err != nil {
					errs <- fmt.Sprintf("GET %s: %v", p, err)
					return
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if resp.StatusCode != 200 {
					errs <- fmt.Sprintf("GET %s status %d", p, resp.StatusCode)
					return
				}
			}
		}(w)
	}
	for w := 0; w < 2; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < 20; i++ {
				path := "$.field_a"
				if i%2 == 1 {
					path = "$.field_b"
				}
				action := "ignore"
				if i%3 == 0 {
					action = "auto"
				}
				status, _, _, err := rawJSONRequest(client, "POST", hs.URL+"/api/noise", map[string]any{"path": path, "action": action})
				if err != nil {
					errs <- fmt.Sprintf("noise %s %s: %v", action, path, err)
					return
				}
				if status != 200 {
					errs <- fmt.Sprintf("noise %s %s status %d", action, path, status)
					return
				}
			}
		}(w)
	}
	for w := 0; w < 2; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < 20; i++ {
				resp, err := client.Get(replayURL + "/api/orders/ord_1001")
				if err != nil {
					errs <- fmt.Sprintf("replay GET: %v", err)
					return
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if resp.StatusCode != 200 {
					errs <- fmt.Sprintf("replay GET status %d", resp.StatusCode)
					return
				}
			}
		}(w)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Errorf("concurrent error: %s", e)
	}
	_, tel, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/telemetry", nil)
	if tel["snapshot"].(map[string]any)["total"].(float64) < 40 {
		t.Fatalf("concurrent replay requests not all recorded: %v", tel["snapshot"].(map[string]any)["total"])
	}
}
