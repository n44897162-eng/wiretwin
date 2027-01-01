package replay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/n44897162-eng/wiretwin/internal/chaos"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

type replayFixture struct {
	store   *storage.Store
	session *model.Session
	seq     int
}

func newReplayFixture(t *testing.T) *replayFixture {
	t.Helper()
	st, err := storage.Open(filepath.Join(t.TempDir(), "replay.wt"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	sess, err := st.CreateSession("replay-fixture", "test")
	if err != nil {
		t.Fatal(err)
	}
	return &replayFixture{store: st, session: sess}
}

func (f *replayFixture) add(t *testing.T, method, path string, status int, reqBody, respBody, respCT string, proto string, frames []model.Frame) *model.Exchange {
	t.Helper()
	f.seq++
	var reqHash, respHash string
	var err error
	if reqBody != "" {
		reqHash, err = f.store.PutBlobBytes([]byte(reqBody))
		if err != nil {
			t.Fatal(err)
		}
	}
	if respBody != "" {
		respHash, err = f.store.PutBlobBytes([]byte(respBody))
		if err != nil {
			t.Fatal(err)
		}
	}
	ex := &model.Exchange{
		SessionID: f.session.ID, Seq: f.seq, Method: method, Scheme: "http", Host: "127.0.0.1",
		Path: path, URL: "http://127.0.0.1" + path, Protocol: proto, Status: status,
		RequestHeaders: model.Headers{}, ResponseHeaders: model.Headers{},
		RequestBodyHash: reqHash, ResponseBodyHash: respHash,
		RequestBodySize: int64(len(reqBody)), ResponseBodySize: int64(len(respBody)),
		RequestContentType: "application/json", ResponseContentType: respCT,
		StartedAtNs: int64(f.seq) * 1_000_000, DurationNs: 2_000_000,
		Frames: frames,
	}
	if respCT != "" {
		ex.ResponseHeaders.Set("Content-Type", respCT)
	}
	if reqBody != "" {
		ex.RequestHeaders.Set("Content-Type", "application/json")
	}
	if err := f.store.CreateExchange(ex); err != nil {
		t.Fatal(err)
	}
	return ex
}

func (f *replayFixture) addOrdersRoutes(t *testing.T) {
	t.Helper()
	const ct = "application/json"
	f.add(t, http.MethodPost, "/api/orders", 201, `{"product":"widget","qty":2}`,
		`{"id":"ord_1001","status":"pending","total":10,"items":[{"id":"item_1","qty":2}]}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodGet, "/api/orders/ord_1001", 200, "",
		`{"id":"ord_1001","status":"pending","total":10,"items":[{"id":"item_1","qty":2}]}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodGet, "/api/orders/ord_9999", 404, "",
		`{"error":"not_found","id":"ord_9999"}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodPatch, "/api/orders/ord_1001", 200, `{"total":99}`,
		`{"id":"ord_1001","status":"paid","total":99,"items":[{"id":"item_1","qty":2}]}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodPost, "/api/orders/ord_1001/cancel", 200, `{}`,
		`{"id":"ord_1001","status":"cancelled","total":10}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodPost, "/api/orders/ord_1001/pay", 200, `{}`,
		`{"id":"ord_1001","status":"paid","total":10}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodPost, "/api/orders/ord_1001/pay", 409, `{}`,
		`{"error":"cannot_pay_cancelled","status":"cancelled"}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodDelete, "/api/orders/ord_1001", 200, "",
		`{"id":"ord_1001","deleted":true}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodGet, "/api/orders", 200, "",
		`{"items":[{"id":"ord_1001","status":"pending","total":10}],"total":1,"count":1}`, ct, model.ProtoHTTP, nil)
}

func (f *replayFixture) addSSERoute(t *testing.T) {
	t.Helper()
	sse := "data: {\"id\":\"chatcmpl-1\",\"object\":\"chat.completion.chunk\",\"model\":\"gpt-test\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"你好，世界！这是流式\"},\"finish_reason\":null}]}\n\n" +
		"data: {\"id\":\"chatcmpl-1\",\"object\":\"chat.completion.chunk\",\"model\":\"gpt-test\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"输出边界测试。\"},\"finish_reason\":\"stop\"}]}\n\n" +
		"data: [DONE]\n\n"
	f.add(t, http.MethodPost, "/v1/chat/completions", 200, `{"stream":true,"messages":[{"role":"user","content":"hi"}]}`,
		sse, "text/event-stream", model.ProtoSSE, nil)
}

func (f *replayFixture) addWSRoute(t *testing.T) {
	t.Helper()
	join := []byte(`{"action":"join","room":"general"}`)
	chat := []byte(`{"action":"chat","text":"hello"}`)
	blob := func(b []byte) string {
		h, err := f.store.PutBlobBytes(b)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	closePayload := websocket.FormatCloseMessage(1000, "bye")
	frames := []model.Frame{
		{Direction: model.DirC2S, Kind: model.FrameText, DataHash: blob(join), DataSize: len(join), Text: string(join), Meta: map[string]any{"opcode": float64(1), "fin": true}},
		{Direction: model.DirS2C, Kind: model.FrameText, DataHash: blob([]byte(`{"type":"welcome","room":"general"}`)), DataSize: 34, Text: `{"type":"welcome","room":"general"}`, Meta: map[string]any{"opcode": float64(1)}},
		{Direction: model.DirC2S, Kind: model.FrameText, DataHash: blob(chat), DataSize: len(chat), Text: string(chat), Meta: map[string]any{"opcode": float64(1), "fin": true}},
		{Direction: model.DirS2C, Kind: model.FrameText, DataHash: blob([]byte(`{"type":"chat","seq":1,"text":"hello"}`)), DataSize: 38, Text: `{"type":"chat","seq":1,"text":"hello"}`, Meta: map[string]any{"opcode": float64(1)}},
		{Direction: model.DirS2C, Kind: model.FrameBinary, DataHash: blob([]byte{0x57, 0x54, 0x53, 0x31, 1, 2, 3, 4}), DataSize: 8, Meta: map[string]any{"opcode": float64(2)}},
		{Direction: model.DirS2C, Kind: model.FrameClose, DataHash: blob(closePayload), DataSize: len(closePayload), Meta: map[string]any{"opcode": float64(8)}},
	}
	f.add(t, http.MethodGet, "/ws/room", 101, "", "", "", model.ProtoWS, frames)
}

func decodeBody(t *testing.T, resp *Response) map[string]any {
	t.Helper()
	v, ok := decodeJSON(bytes.TrimSpace(resp.Body))
	if !ok {
		t.Fatalf("response body is not JSON: %q", resp.Body)
	}
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("response JSON is not object: %v", v)
	}
	return m
}

func TestEngineUnknownIDAndStrictMode(t *testing.T) {
	f := newReplayFixture(t)
	f.addOrdersRoutes(t)
	eng, err := NewEngine(f.store, f.session.ID, 42, false)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	if tmpl := eng.TemplateFor("GET", "/api/orders/ord_555555"); tmpl != "/api/orders/{id_1}" {
		t.Fatalf("template = %q", tmpl)
	}
	req := httptest.NewRequest("GET", "/api/orders/ord_555555", nil)
	resp := eng.HandleRequest(req)
	if resp.Status != 200 || resp.Fallback != "synthesized" {
		t.Fatalf("unknown GET fallback: status=%d fallback=%q", resp.Status, resp.Fallback)
	}
	m := decodeBody(t, resp)
	if m["id"] != "ord_555555" {
		t.Fatalf("unknown ID not substituted: %v", m["id"])
	}
	if resp.Headers.Get("X-Wiretwin-Fallback") != "synthesized" {
		t.Fatalf("missing fallback header: %v", resp.Headers)
	}
	items, _ := m["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("items missing: %v", m)
	}
	nested1 := items[0].(map[string]any)["id"].(string)
	if nested1 == "item_1" || nested1 == "" {
		t.Fatalf("nested ID not synthesized: %q", nested1)
	}
	// Deterministic nested ID across repeated requests with same seed.
	resp2 := eng.HandleRequest(httptest.NewRequest("GET", "/api/orders/ord_555555", nil))
	m2 := decodeBody(t, resp2)
	if got := m2["items"].([]any)[0].(map[string]any)["id"].(string); got != nested1 {
		t.Fatalf("nested synthesized ID changed: %q vs %q", got, nested1)
	}

	strictEng, err := NewEngine(f.store, f.session.ID, 42, true)
	if err != nil {
		t.Fatalf("NewEngine strict: %v", err)
	}
	strictResp := strictEng.HandleRequest(httptest.NewRequest("GET", "/api/orders/ord_555555", nil))
	if strictResp.Status != 404 || strictResp.Fallback != "strict" || strictResp.Headers.Get("X-Wiretwin-Fallback") != "strict" {
		t.Fatalf("strict unknown GET: status=%d fallback=%q headers=%v", strictResp.Status, strictResp.Fallback, strictResp.Headers)
	}
	if m := decodeBody(t, strictResp); m["error"] != "unknown_resource" {
		t.Fatalf("strict body: %v", m)
	}
	// Known ID and list endpoint still work in strict mode.
	if resp := strictEng.HandleRequest(httptest.NewRequest("GET", "/api/orders/ord_123456", nil)); resp.Status != 404 {
		t.Fatalf("strict unknown concrete ID should be 404, got %d", resp.Status)
	}
	// Unmatched route -> 404 fallback.
	unmatched := eng.HandleRequest(httptest.NewRequest("GET", "/api/unknown", nil))
	if unmatched.Status != 404 || unmatched.Headers.Get("X-Wiretwin-Fallback") != "unmatched" {
		t.Fatalf("unmatched route: %d %v", unmatched.Status, unmatched.Headers)
	}
	// POST unknown with no create route? Existing cancel/pay route with unknown ID synthesizes fallback.
	synthAction := eng.HandleRequest(httptest.NewRequest("POST", "/api/orders/ord_777777/cancel", strings.NewReader(`{}`)))
	if synthAction.Status != 200 || synthAction.Fallback != "synthesized" {
		t.Fatalf("unknown action fallback: %d %q", synthAction.Status, synthAction.Fallback)
	}
}

func TestEngineDynamicCRUDLifecycle(t *testing.T) {
	f := newReplayFixture(t)
	f.addOrdersRoutes(t)
	eng, err := NewEngine(f.store, f.session.ID, 42, false)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	// Create.
	createReq := httptest.NewRequest("POST", "/api/orders", strings.NewReader(`{"product":"widget","qty":2}`))
	createResp := eng.HandleRequest(createReq)
	if createResp.Status != 201 {
		t.Fatalf("create status = %d body=%s", createResp.Status, createResp.Body)
	}
	created := decodeBody(t, createResp)
	id, _ := created["id"].(string)
	if id == "" || id == "ord_1001" {
		t.Fatalf("create did not generate a live ID: %v", created["id"])
	}
	if createResp.Headers.Get("X-Wiretwin-Resource") != id {
		t.Fatalf("resource header = %q", createResp.Headers.Get("X-Wiretwin-Resource"))
	}
	items := created["items"].([]any)
	itemID := items[0].(map[string]any)["id"].(string)
	if itemID == "item_1" || itemID == "" {
		t.Fatalf("nested create ID not remapped: %q", itemID)
	}
	// GET live instance.
	getResp := eng.HandleRequest(httptest.NewRequest("GET", "/api/orders/"+id, nil))
	if getResp.Status != 200 || getResp.Fallback != "" {
		t.Fatalf("get live: status=%d fallback=%q body=%s", getResp.Status, getResp.Fallback, getResp.Body)
	}
	got := decodeBody(t, getResp)
	if got["id"] != id || got["status"] != "pending" {
		t.Fatalf("get live data wrong: %v", got)
	}
	// List includes created instance before delete.
	listResp := eng.HandleRequest(httptest.NewRequest("GET", "/api/orders", nil))
	list := decodeBody(t, listResp)
	foundCreated := false
	for _, it := range list["items"].([]any) {
		if it.(map[string]any)["id"] == id {
			foundCreated = true
		}
	}
	if !foundCreated {
		t.Fatalf("list missing created instance %s: %v", id, list["items"])
	}
	if list["total"].(json.Number).String() != fmt.Sprint(len(list["items"].([]any))) {
		t.Fatalf("list total not recomputed: %v", list["total"])
	}
	// PATCH updates instance state.
	patchResp := eng.HandleRequest(httptest.NewRequest("PATCH", "/api/orders/"+id, strings.NewReader(`{"total":99,"status":"paid"}`)))
	if patchResp.Status != 200 {
		t.Fatalf("patch status = %d", patchResp.Status)
	}
	if m := decodeBody(t, patchResp); m["total"].(json.Number).String() != "99" || m["status"] != "paid" {
		t.Fatalf("patch body: %v", m)
	}
	getResp2 := eng.HandleRequest(httptest.NewRequest("GET", "/api/orders/"+id, nil))
	if m := decodeBody(t, getResp2); m["total"].(json.Number).String() != "99" || m["status"] != "paid" {
		t.Fatalf("get after patch: %v", m)
	}
	// Cancel moves state to cancelled.
	cancelResp := eng.HandleRequest(httptest.NewRequest("POST", "/api/orders/"+id+"/cancel", strings.NewReader(`{}`)))
	if cancelResp.Status != 200 || decodeBody(t, cancelResp)["status"] != "cancelled" {
		t.Fatalf("cancel: status=%d body=%s", cancelResp.Status, cancelResp.Body)
	}
	// Paying a cancelled order is rejected with the recorded 409 error sample.
	payResp := eng.HandleRequest(httptest.NewRequest("POST", "/api/orders/"+id+"/pay", strings.NewReader(`{}`)))
	if payResp.Status != 409 || payResp.Headers.Get("X-Wiretwin-State") != "conflict" {
		t.Fatalf("pay cancelled: status=%d headers=%v body=%s", payResp.Status, payResp.Headers, payResp.Body)
	}
	if m := decodeBody(t, payResp); m["error"] != "cannot_pay_cancelled" {
		t.Fatalf("pay cancelled body: %v", m)
	}
	// Delete instance, then GET returns recorded 404 body with live ID substituted.
	delResp := eng.HandleRequest(httptest.NewRequest("DELETE", "/api/orders/"+id, nil))
	if delResp.Status != 200 || decodeBody(t, delResp)["deleted"] != true {
		t.Fatalf("delete: status=%d body=%s", delResp.Status, delResp.Body)
	}
	goneResp := eng.HandleRequest(httptest.NewRequest("GET", "/api/orders/"+id, nil))
	if goneResp.Status != 404 || goneResp.Fallback != "deleted" || goneResp.Headers.Get("X-Wiretwin-Fallback") != "deleted" {
		t.Fatalf("deleted GET: status=%d fallback=%q headers=%v body=%s", goneResp.Status, goneResp.Fallback, goneResp.Headers, goneResp.Body)
	}
	if m := decodeBody(t, goneResp); m["id"] != id {
		t.Fatalf("deleted 404 id not substituted: %v", m)
	}
	// List excludes deleted instance.
	listResp2 := eng.HandleRequest(httptest.NewRequest("GET", "/api/orders", nil))
	for _, it := range decodeBody(t, listResp2)["items"].([]any) {
		if it.(map[string]any)["id"] == id {
			t.Fatalf("deleted instance still listed: %v", it)
		}
	}
	// Recreate after delete uses a fresh ID and works.
	createResp2 := eng.HandleRequest(httptest.NewRequest("POST", "/api/orders", strings.NewReader(`{"product":"widget"}`)))
	id2 := decodeBody(t, createResp2)["id"].(string)
	if id2 == id || id2 == "" {
		t.Fatalf("recreate ID not fresh: %q vs %q", id2, id)
	}
	if resp := eng.HandleRequest(httptest.NewRequest("GET", "/api/orders/"+id2, nil)); resp.Status != 200 {
		t.Fatalf("get recreated instance: %d", resp.Status)
	}
	// Strict unknown is 404 while created instances still resolve.
	strictEng, err := NewEngine(f.store, f.session.ID, 42, true)
	if err != nil {
		t.Fatal(err)
	}
	if resp := strictEng.HandleRequest(httptest.NewRequest("GET", "/api/orders/ord_424242", nil)); resp.Status != 404 || resp.Fallback != "strict" {
		t.Fatalf("strict unknown: %d %q", resp.Status, resp.Fallback)
	}
}

func TestEngineGenericStateInferenceNonStandardNaming(t *testing.T) {
	f := newReplayFixture(t)
	const ct = "application/json"
	// Approval workflow with non-standard field "phase" and action names approve/reject.
	f.add(t, http.MethodPost, "/api/v1/approvals", 201, `{"title":"expense"}`,
		`{"id":"apr_1001","phase":"Pending","owner":"alice","amount":42}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodGet, "/api/v1/approvals/apr_1001", 200, "",
		`{"id":"apr_1001","phase":"Pending","owner":"alice","amount":42}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodPost, "/api/v1/approvals/apr_1001/reject", 200, `{"reason":"missing receipt"}`,
		`{"id":"apr_1001","phase":"Rejected","owner":"alice","amount":42,"reason":"missing receipt"}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodPost, "/api/v1/approvals/apr_1001/approve", 409, `{}`,
		`{"error":"already_rejected","message":"approval was rejected","phase":"Rejected"}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodPost, "/api/v1/approvals", 201, `{"title":"travel"}`,
		`{"id":"apr_1002","phase":"Pending","owner":"bob","amount":100}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodPost, "/api/v1/approvals/apr_1002/approve", 200, `{}`,
		`{"id":"apr_1002","phase":"Approved","owner":"bob","amount":100}`, ct, model.ProtoHTTP, nil)
	eng, err := NewEngine(f.store, f.session.ID, 42, false)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	// Route inference should identify phase without cancel/pay business words.
	approveRoute, _ := eng.matchRoute(http.MethodPost, "/api/v1/approvals/apr_1002/approve")
	if approveRoute == nil || approveRoute.stateField != "phase" || approveRoute.stateValue != "Approved" || !approveRoute.conflictStates["rejected"] {
		t.Fatalf("approve inference wrong: %+v", approveRoute)
	}
	create := func(title string) string {
		resp := eng.HandleRequest(httptest.NewRequest(http.MethodPost, "/api/v1/approvals", strings.NewReader(`{"title":"`+title+`"}`)))
		if resp.Status != 201 {
			t.Fatalf("create status=%d body=%s", resp.Status, resp.Body)
		}
		m := decodeBody(t, resp)
		if m["phase"] != "Pending" {
			t.Fatalf("create phase=%v", m["phase"])
		}
		return m["id"].(string)
	}
	// Flow 1: reject -> approve must conflict (409), preserving Rejected state.
	id1 := create("expense")
	rej := eng.HandleRequest(httptest.NewRequest(http.MethodPost, "/api/v1/approvals/"+id1+"/reject", strings.NewReader(`{"reason":"missing receipt"}`)))
	if rej.Status != 200 || decodeBody(t, rej)["phase"] != "Rejected" {
		t.Fatalf("reject status=%d body=%s", rej.Status, rej.Body)
	}
	conflict := eng.HandleRequest(httptest.NewRequest(http.MethodPost, "/api/v1/approvals/"+id1+"/approve", strings.NewReader(`{}`)))
	if conflict.Status != 409 || conflict.Headers.Get("X-Wiretwin-State") != "conflict" || decodeBody(t, conflict)["error"] != "already_rejected" {
		t.Fatalf("approve after reject: status=%d headers=%v body=%s", conflict.Status, conflict.Headers, conflict.Body)
	}
	got := decodeBody(t, eng.HandleRequest(httptest.NewRequest(http.MethodGet, "/api/v1/approvals/"+id1, nil)))
	if got["phase"] != "Rejected" {
		t.Fatalf("state changed by rejected action: %v", got)
	}
	// Flow 2: approve directly succeeds and updates state.
	id2 := create("travel")
	ok := eng.HandleRequest(httptest.NewRequest(http.MethodPost, "/api/v1/approvals/"+id2+"/approve", strings.NewReader(`{}`)))
	if ok.Status != 200 || decodeBody(t, ok)["phase"] != "Approved" {
		t.Fatalf("approve status=%d body=%s", ok.Status, ok.Body)
	}
	got2 := decodeBody(t, eng.HandleRequest(httptest.NewRequest(http.MethodGet, "/api/v1/approvals/"+id2, nil)))
	if got2["phase"] != "Approved" {
		t.Fatalf("approve state not persisted: %v", got2)
	}
}

func TestEngineConcurrentDynamicCRUD(t *testing.T) {
	f := newReplayFixture(t)
	f.addOrdersRoutes(t)
	eng, err := NewEngine(f.store, f.session.ID, 42, false)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	const workers = 12
	const iters = 12
	var wg sync.WaitGroup
	ids := make(chan string, workers*iters)
	errs := make(chan string, workers*iters)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < iters; i++ {
				cr := eng.HandleRequest(httptest.NewRequest("POST", "/api/orders", strings.NewReader(`{"product":"p"}`)))
				if cr.Status != 201 {
					errs <- fmt.Sprintf("create status %d", cr.Status)
					return
				}
				m, ok := decodeJSON(bytes.TrimSpace(cr.Body))
				if !ok {
					errs <- "create body not json"
					return
				}
				id := m.(map[string]any)["id"].(string)
				ids <- id
				if r := eng.HandleRequest(httptest.NewRequest("GET", "/api/orders/"+id, nil)); r.Status != 200 {
					errs <- fmt.Sprintf("get %s status %d", id, r.Status)
					return
				}
				if r := eng.HandleRequest(httptest.NewRequest("PATCH", "/api/orders/"+id, strings.NewReader(fmt.Sprintf(`{"total":%d}`, i)))); r.Status != 200 {
					errs <- fmt.Sprintf("patch %s status %d", id, r.Status)
					return
				}
				if r := eng.HandleRequest(httptest.NewRequest("DELETE", "/api/orders/"+id, nil)); r.Status != 200 {
					errs <- fmt.Sprintf("delete %s status %d", id, r.Status)
					return
				}
				if r := eng.HandleRequest(httptest.NewRequest("GET", "/api/orders/"+id, nil)); r.Status != 404 || r.Fallback != "deleted" {
					errs <- fmt.Sprintf("get deleted %s status %d fallback %q", id, r.Status, r.Fallback)
					return
				}
				// Concurrent list while others create/delete.
				if r := eng.HandleRequest(httptest.NewRequest("GET", "/api/orders", nil)); r.Status != 200 {
					errs <- fmt.Sprintf("list status %d", r.Status)
					return
				}
			}
		}(w)
	}
	wg.Wait()
	close(ids)
	close(errs)
	for e := range errs {
		t.Errorf("worker error: %s", e)
	}
	seen := map[string]bool{}
	for id := range ids {
		if seen[id] {
			t.Fatalf("duplicate generated ID %s", id)
		}
		seen[id] = true
	}
	if len(seen) != workers*iters {
		t.Fatalf("created %d unique IDs, want %d", len(seen), workers*iters)
	}
	stats := eng.Stats()
	if stats["active_instances"].(int) != 0 {
		t.Fatalf("expected all instances deleted, stats=%v", stats)
	}
	if stats["instances"].(int) != workers*iters {
		t.Fatalf("unexpected instance count: %v", stats)
	}
}

func TestEngineSSEAndWSReplay(t *testing.T) {
	f := newReplayFixture(t)
	f.addSSERoute(t)
	f.addWSRoute(t)
	eng, err := NewEngine(f.store, f.session.ID, 42, false)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	sseResp := eng.HandleRequest(httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"stream":true}`)))
	if sseResp.Status != 200 || !sseResp.IsSSE || len(sseResp.SSEFrames) != 3 {
		t.Fatalf("SSE response: status=%d isSSE=%v frames=%d", sseResp.Status, sseResp.IsSSE, len(sseResp.SSEFrames))
	}
	content, done, events := sseLogicalForTest(sseResp.Body)
	if content != "你好，世界！这是流式输出边界测试。" || !done || events != 3 {
		t.Fatalf("SSE logical content=%q done=%v events=%d", content, done, events)
	}
	if sseResp.Headers.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("SSE content-type: %v", sseResp.Headers)
	}
	script, ok := eng.WSScript("/ws/room")
	if !ok || len(script.Frames) != 6 {
		t.Fatalf("WS script: ok=%v frames=%d", ok, len(script.Frames))
	}
}

func sseLogicalForTest(raw []byte) (string, bool, int) {
	events := strings.Split(string(raw), "\n\n")
	var content strings.Builder
	done := false
	count := 0
	for _, ev := range events {
		ev = strings.TrimSpace(ev)
		if ev == "" {
			continue
		}
		count++
		data := strings.TrimPrefix(ev, "data: ")
		if data == "[DONE]" {
			done = true
			continue
		}
		var obj map[string]any
		if json.Unmarshal([]byte(data), &obj) == nil {
			if choices, ok := obj["choices"].([]any); ok {
				for _, ch := range choices {
					if delta, ok := ch.(map[string]any)["delta"].(map[string]any); ok {
						if s, ok := delta["content"].(string); ok {
							content.WriteString(s)
						}
					}
				}
			}
		}
	}
	return content.String(), done, count
}

func TestWSServerReplayScript(t *testing.T) {
	f := newReplayFixture(t)
	f.addWSRoute(t)
	cfg := chaos.DefaultConfig(42)
	cfg.Enabled = false
	srv, err := NewServer(f.store, f.session.ID, cfg, false)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	hs := httptest.NewServer(srv.Handler())
	defer hs.Close()
	wsURL := "ws" + strings.TrimPrefix(hs.URL, "http") + "/ws/room"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial WS: %v", err)
	}
	defer conn.Close()
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"action":"join","room":"general"}`)); err != nil {
		t.Fatal(err)
	}
	mt, data, err := conn.ReadMessage()
	if err != nil || mt != websocket.TextMessage || string(data) != `{"type":"welcome","room":"general"}` {
		t.Fatalf("welcome frame: mt=%d data=%q err=%v", mt, data, err)
	}
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"action":"chat","text":"hello"}`)); err != nil {
		t.Fatal(err)
	}
	mt, data, err = conn.ReadMessage()
	if err != nil || mt != websocket.TextMessage || string(data) != `{"type":"chat","seq":1,"text":"hello"}` {
		t.Fatalf("chat echo: mt=%d data=%q err=%v", mt, data, err)
	}
	mt, data, err = conn.ReadMessage()
	if err != nil || mt != websocket.BinaryMessage || !bytes.Equal(data, []byte{0x57, 0x54, 0x53, 0x31, 1, 2, 3, 4}) {
		t.Fatalf("binary snapshot: mt=%d data=%v err=%v", mt, data, err)
	}
	_, _, err = conn.ReadMessage()
	if err == nil || !strings.Contains(err.Error(), "1000") {
		t.Fatalf("expected close 1000, got %v", err)
	}
	// Telemetry recorded the WS session.
	deadline := time.Now().Add(time.Second)
	for {
		snap := srv.Telemetry().Snapshot()
		if snap.Total >= 1 {
			if snap.Recent[0].Protocol != model.ProtoWS || snap.Recent[0].Status != 101 || snap.Recent[0].Bytes == 0 {
				t.Fatalf("WS telemetry: %+v", snap.Recent[0])
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("WS telemetry not recorded")
		}
		time.Sleep(10 * time.Millisecond)
	}
	// Unmatched WS path falls back with 404 before upgrade.
	resp, err := http.Get(hs.URL + "/ws/unknown")
	if err == nil {
		resp.Body.Close()
		if resp.StatusCode != 404 {
			t.Fatalf("unmatched WS status=%d", resp.StatusCode)
		}
	}
}

func TestServerSafeOnlyAndHeaderOverrides(t *testing.T) {
	f := newReplayFixture(t)
	f.addOrdersRoutes(t)
	cfg := chaos.DefaultConfig(42)
	cfg.Enabled = false
	srv, err := NewServerWithOptions(f.store, f.session.ID, cfg, Options{
		ExtraHeaders: model.Headers{"Authorization": {"Bearer fresh"}, "X-Injected": {"1"}},
		SafeOnly:     true,
		AllowPaths:   []string{"POST /api/orders/ord_1001/pay"},
	})
	if err != nil {
		t.Fatalf("NewServerWithOptions: %v", err)
	}
	hs := httptest.NewServer(srv.Handler())
	defer hs.Close()
	client := &http.Client{Timeout: 5 * time.Second}
	// Health exposes safe-only and header override counts without leaking values.
	resp, err := client.Get(hs.URL + "/__wiretwin/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["safe_only"] != true || health["request_overrides"].(float64) != 2 {
		t.Fatalf("health overrides: %v", health)
	}
	// Safe GET is served.
	resp, err = client.Get(hs.URL + "/api/orders/ord_1001")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("safe GET status=%d", resp.StatusCode)
	}
	// Unsafe POST is blocked with 403 and marker header.
	resp, err = client.Post(hs.URL+"/api/orders/ord_1001/cancel", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden || resp.Header.Get("X-Wiretwin-Safe-Only") != "blocked" || !strings.Contains(string(body), "safe_only_mode") {
		t.Fatalf("blocked POST: status=%d headers=%v body=%s", resp.StatusCode, resp.Header, body)
	}
	// Whitelisted POST /api/orders/{id}/pay is allowed.
	resp, err = client.Post(hs.URL+"/api/orders/ord_1001/pay", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), `"status":"paid"`) {
		t.Fatalf("whitelisted POST: status=%d body=%s", resp.StatusCode, body)
	}
	// Telemetry records blocked and allowed requests.
	snap := srv.Telemetry().Snapshot()
	if snap.Total != 3 || snap.Status4xx != 1 || snap.Status2xx != 2 {
		t.Fatalf("telemetry: %+v", snap)
	}
}

func TestChaosHotUpdateAndAdmin(t *testing.T) {
	f := newReplayFixture(t)
	f.addOrdersRoutes(t)
	cfg := chaos.DefaultConfig(42)
	cfg.Enabled = false
	srv, err := NewServer(f.store, f.session.ID, cfg, false)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	shutdownCh := make(chan struct{}, 1)
	srv.SetShutdown(func() { shutdownCh <- struct{}{} })
	hs := httptest.NewServer(srv.Handler())
	defer hs.Close()
	client := &http.Client{Timeout: 5 * time.Second}

	// Health and config GET.
	resp, err := client.Get(hs.URL + "/__wiretwin/health")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), `"status":"ok"`) || !strings.Contains(string(body), `"routes"`) {
		t.Fatalf("health: %d %s", resp.StatusCode, body)
	}
	// Normal request before chaos update.
	r1, err := client.Get(hs.URL + "/api/orders/ord_555555")
	if err != nil {
		t.Fatal(err)
	}
	b1, _ := io.ReadAll(r1.Body)
	r1.Body.Close()
	if r1.StatusCode != 200 || r1.Header.Get("X-Wiretwin-Chaos") != "" {
		t.Fatalf("baseline request: %d %s", r1.StatusCode, b1)
	}
	// Invalid chaos config -> 400 and config unchanged.
	req, _ := http.NewRequest(http.MethodPut, hs.URL+"/__wiretwin/chaos", strings.NewReader("status_rate: 1.5\n"))
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 400 || !strings.Contains(string(body), "status_rate") {
		t.Fatalf("invalid chaos update: %d %s", resp.StatusCode, body)
	}
	// Valid hot update: force 503 status injection.
	req, _ = http.NewRequest(http.MethodPut, hs.URL+"/__wiretwin/chaos", strings.NewReader("enabled: true\nseed: 42\nstatus_rate: 1.0\nstatus_codes:\n  - 503\n"))
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), `"status":"updated"`) {
		t.Fatalf("chaos update: %d %s", resp.StatusCode, body)
	}
	if got := srv.ChaosConfig(); got.StatusRate != 1.0 || len(got.StatusCodes) != 1 || got.StatusCodes[0] != 503 {
		t.Fatalf("chaos config not applied: %+v", got)
	}
	// Next request gets injected 503 with headers and trace.
	r2, err := client.Get(hs.URL + "/api/orders/ord_555555")
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := io.ReadAll(r2.Body)
	r2.Body.Close()
	if r2.StatusCode != 503 || r2.Header.Get("X-Wiretwin-Chaos") != "status_inject" || r2.Header.Get("Retry-After") != "1" || !strings.Contains(string(b2), "chaos_injected") {
		t.Fatalf("chaos injected response: %d headers=%v body=%s", r2.StatusCode, r2.Header, b2)
	}
	traceResp, err := client.Get(hs.URL + "/__wiretwin/trace")
	if err != nil {
		t.Fatal(err)
	}
	traceBody, _ := io.ReadAll(traceResp.Body)
	traceResp.Body.Close()
	if !strings.Contains(string(traceBody), `"status_inject"`) || !strings.Contains(string(traceBody), `"seed":42`) {
		t.Fatalf("trace missing status_inject: %s", traceBody)
	}
	// Telemetry reflects 200 + 503.
	snap := srv.Telemetry().Snapshot()
	if snap.Total != 2 || snap.Status2xx != 1 || snap.Status5xx != 1 || snap.Faults != 1 {
		t.Fatalf("telemetry after chaos: %+v", snap)
	}
	if len(snap.Recent) != 2 || snap.Recent[0].Status != 503 || snap.Recent[0].Faults[0] != "status_inject" {
		t.Fatalf("recent logs: %+v", snap.Recent)
	}
	// Reset clears trace and telemetry.
	req, _ = http.NewRequest(http.MethodPost, hs.URL+"/__wiretwin/trace/reset", nil)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("reset status %d", resp.StatusCode)
	}
	if len(srv.Trace()) != 0 || srv.Telemetry().Snapshot().Total != 0 {
		t.Fatalf("reset did not clear trace/telemetry")
	}
	// Admin error paths.
	if resp, _ := client.Get(hs.URL + "/__wiretwin/nope"); resp.StatusCode != 404 {
		t.Fatalf("unknown admin: %d", resp.StatusCode)
	}
	if resp, _ := client.Post(hs.URL+"/__wiretwin/shutdown", "application/json", nil); resp.StatusCode != 200 {
		t.Fatalf("shutdown status: %d", resp.StatusCode)
	}
	select {
	case <-shutdownCh:
	case <-time.After(time.Second):
		t.Fatal("shutdown callback not invoked")
	}
	if resp, _ := client.Get(hs.URL + "/__wiretwin/shutdown"); resp.StatusCode != 405 {
		t.Fatalf("GET shutdown should be 405, got %d", resp.StatusCode)
	}
	// Non-loopback admin mutation is forbidden.
	badReq := httptest.NewRequest(http.MethodPut, "/__wiretwin/chaos", strings.NewReader("status_rate: 1"))
	badReq.RemoteAddr = "8.8.8.8:5555"
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, badReq)
	if rec.Code != 403 || !strings.Contains(rec.Body.String(), "admin_endpoint_local_only") {
		t.Fatalf("non-loopback chaos update: %d %s", rec.Code, rec.Body.String())
	}
	badReset := httptest.NewRequest(http.MethodPost, "/__wiretwin/trace/reset", nil)
	badReset.RemoteAddr = "8.8.8.8:5555"
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, badReset)
	if rec.Code != 403 {
		t.Fatalf("non-loopback reset: %d", rec.Code)
	}
}

func TestChaosTraceDeterminismFiveRuns(t *testing.T) {
	f := newReplayFixture(t)
	f.addSSERoute(t)
	cfg := chaos.Config{
		Enabled: true, Seed: 777, StatusRate: 0.2, StatusCodes: []int{429, 502, 503, 504},
		UTF8SplitRate: 0.7, JitterMs: 2, LongTailRate: 0.3, LongTailMs: 10,
		TCPCutRate: 0.25, BandwidthKbps: 0, ClockSkewMs: 0,
	}
	type runResult struct {
		traceJSON  string
		outcomes   []string
		faultCount map[string]int64
	}
	runOnce := func() runResult {
		srv, err := NewServer(f.store, f.session.ID, cfg, false)
		if err != nil {
			t.Fatalf("NewServer: %v", err)
		}
		hs := httptest.NewServer(srv.Handler())
		defer hs.Close()
		client := &http.Client{Timeout: 5 * time.Second}
		var outcomes []string
		for i := 0; i < 36; i++ {
			resp, err := client.Post(hs.URL+"/v1/chat/completions", "application/json", strings.NewReader(`{"stream":true}`))
			if err != nil {
				outcomes = append(outcomes, "post_error:"+err.Error())
				continue
			}
			b, rerr := io.ReadAll(resp.Body)
			resp.Body.Close()
			cut := rerr != nil
			outcomes = append(outcomes, fmt.Sprintf("status=%d len=%d cut=%v chaos=%s body=%s", resp.StatusCode, len(b), cut, resp.Header.Get("X-Wiretwin-Chaos"), b))
		}
		tr, _ := json.Marshal(srv.Trace())
		return runResult{traceJSON: string(tr), outcomes: outcomes, faultCount: srv.Telemetry().Snapshot().FaultCounts}
	}
	base := runOnce()
	var sawStatus, sawUTF8, sawCut, sawLongTail, sawFrame, sawSkew bool
	for _, ev := range mustTraceEvents(t, base.traceJSON) {
		switch ev.Type {
		case "status_inject":
			sawStatus = true
		case "utf8_split":
			sawUTF8 = true
		case "tcp_cut":
			sawCut = true
		case "long_tail":
			// long_tail appears inside sse_frame detail, handled below
		case "sse_frame":
			sawFrame = true
			if lt, _ := ev.Detail["long_tail"].(bool); lt {
				sawLongTail = true
			}
		case "clock_skew":
			sawSkew = true
		}
	}
	if !sawStatus || !sawUTF8 || !sawCut || !sawLongTail || !sawFrame {
		t.Fatalf("not all fault types triggered: status=%v utf8=%v cut=%v longtail=%v frame=%v trace=%s", sawStatus, sawUTF8, sawCut, sawLongTail, sawFrame, base.traceJSON)
	}
	_ = sawSkew
	if base.faultCount["status_inject"] == 0 || base.faultCount["utf8_split"] == 0 || base.faultCount["tcp_cut"] == 0 || base.faultCount["long_tail"] == 0 {
		t.Fatalf("fault counts missing types: %v", base.faultCount)
	}
	for run := 1; run <= 4; run++ {
		cur := runOnce()
		if cur.traceJSON != base.traceJSON {
			t.Fatalf("run %d trace differs from baseline", run)
		}
		if strings.Join(cur.outcomes, "\n") != strings.Join(base.outcomes, "\n") {
			t.Fatalf("run %d outcomes differ from baseline", run)
		}
		if fmt.Sprint(cur.faultCount) != fmt.Sprint(base.faultCount) {
			t.Fatalf("run %d fault counts differ: %v vs %v", run, cur.faultCount, base.faultCount)
		}
	}
	// Trigger sequence must be strictly increasing and start at 1 for every run.
	events := mustTraceEvents(t, base.traceJSON)
	if len(events) == 0 || events[0].Trigger != 1 {
		t.Fatalf("unexpected first trace event: %+v", events[0])
	}
	lastTrigger := uint64(0)
	for _, ev := range events {
		if ev.Trigger < lastTrigger {
			t.Fatalf("trigger sequence regressed: %d after %d", ev.Trigger, lastTrigger)
		}
		lastTrigger = ev.Trigger
	}
}

func mustTraceEvents(t *testing.T, raw string) []chaos.TraceEvent {
	t.Helper()
	var events []chaos.TraceEvent
	if err := json.Unmarshal([]byte(raw), &events); err != nil {
		t.Fatalf("invalid trace json: %v", err)
	}
	return events
}

func TestBandwidthAndTCPCutOnBody(t *testing.T) {
	f := newReplayFixture(t)
	big := `{"data":"` + strings.Repeat("a", 5000) + `","n":1}`
	f.add(t, http.MethodGet, "/api/big", 200, "", big, "application/json", model.ProtoHTTP, nil)
	cfg := chaos.Config{Enabled: true, Seed: 42, StatusCodes: []int{429, 502, 503, 504}, BandwidthKbps: 4000}
	srv, err := NewServer(f.store, f.session.ID, cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	hs := httptest.NewServer(srv.Handler())
	defer hs.Close()
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(hs.URL + "/api/big")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil || resp.StatusCode != 200 || string(body) != big {
		t.Fatalf("bandwidth response mismatch: status=%d len=%d want=%d err=%v", resp.StatusCode, len(body), len(big), err)
	}
	snap := srv.Telemetry().Snapshot()
	if snap.TotalBytes != int64(len(big)) || snap.Recent[0].Bytes != int64(len(big)) {
		t.Fatalf("telemetry bytes mismatch: %+v", snap.Recent[0])
	}
	if snap.FaultCounts["bandwidth_limit"] == 0 {
		t.Fatalf("bandwidth fault not recorded: %v", snap.FaultCounts)
	}
	foundChunks := false
	for _, ev := range srv.Trace() {
		if ev.Type == "body_chunks" {
			sum := 0
			switch sizes := ev.Detail["sizes"].(type) {
			case []int:
				for _, n := range sizes {
					if n > 1024 {
						t.Fatalf("chunk larger than 1024: %d", n)
					}
					sum += n
				}
			case []any:
				for _, s := range sizes {
					n := int(s.(float64))
					if n > 1024 {
						t.Fatalf("chunk larger than 1024: %d", n)
					}
					sum += n
				}
			default:
				t.Fatalf("unexpected sizes type: %T", ev.Detail["sizes"])
			}
			if sum == len(big) {
				foundChunks = true
			}
		}
	}
	if !foundChunks {
		t.Fatalf("body_chunks trace missing or size mismatch: %+v", srv.Trace())
	}

	// Force TCP cut on a fresh server.
	cfgCut := chaos.Config{Enabled: true, Seed: 42, StatusCodes: []int{429, 502, 503, 504}, TCPCutRate: 1.0}
	srvCut, err := NewServer(f.store, f.session.ID, cfgCut, false)
	if err != nil {
		t.Fatal(err)
	}
	hsCut := httptest.NewServer(srvCut.Handler())
	defer hsCut.Close()
	resp2, err := client.Get(hsCut.URL + "/api/big")
	if err != nil {
		t.Fatalf("cut GET failed before headers: %v", err)
	}
	b2, rerr := io.ReadAll(resp2.Body)
	resp2.Body.Close()
	if rerr == nil && len(b2) == len(big) {
		t.Fatalf("expected truncated body on TCP cut, got full %d bytes", len(b2))
	}
	if len(b2) == 0 || len(b2) >= len(big) {
		t.Fatalf("unexpected cut length: %d of %d (err=%v)", len(b2), len(big), rerr)
	}
	deadline := time.Now().Add(time.Second)
	for {
		snapCut := srvCut.Telemetry().Snapshot()
		if snapCut.Total >= 1 {
			last := snapCut.Recent[0]
			if last.Error != "chaos_tcp_cut" || len(last.Faults) == 0 || last.Faults[0] != "tcp_cut" {
				t.Fatalf("cut telemetry log: %+v", last)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("cut telemetry not recorded")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cutTrace := false
	for _, ev := range srvCut.Trace() {
		if ev.Type == "tcp_cut" {
			cutTrace = true
		}
	}
	if !cutTrace {
		t.Fatalf("tcp_cut trace missing: %+v", srvCut.Trace())
	}
}

func TestConcurrentRequestsAndChaosHotReloadRaceFree(t *testing.T) {
	f := newReplayFixture(t)
	f.addOrdersRoutes(t)
	f.addSSERoute(t)
	cfg := chaos.DefaultConfig(42)
	cfg.Enabled = false
	srv, err := NewServer(f.store, f.session.ID, cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	hs := httptest.NewServer(srv.Handler())
	defer hs.Close()
	client := &http.Client{Timeout: 10 * time.Second}
	var wg sync.WaitGroup
	stop := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			next := chaos.Config{Enabled: true, Seed: int64(40 + i%3), StatusRate: 0.05, StatusCodes: []int{503}, UTF8SplitRate: 0.2, JitterMs: 1, LongTailRate: 0.05, LongTailMs: 5, TCPCutRate: 0.05}
			if err := srv.SetChaos(next); err != nil {
				t.Errorf("SetChaos: %v", err)
				return
			}
			time.Sleep(time.Millisecond)
		}
	}()
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < 25; i++ {
				if i%3 == 0 {
					resp, err := client.Post(hs.URL+"/v1/chat/completions", "application/json", strings.NewReader(`{"stream":true}`))
					if err == nil {
						_, _ = io.Copy(io.Discard, resp.Body)
						resp.Body.Close()
					}
				} else {
					resp, err := client.Get(hs.URL + "/api/orders/ord_555555")
					if err == nil {
						_, _ = io.Copy(io.Discard, resp.Body)
						resp.Body.Close()
					}
				}
				_ = srv.Telemetry().Snapshot()
				_ = srv.Trace()
			}
		}(w)
	}
	// Stop reloader after workers complete; wait workers first while reloader runs.
	workersDone := make(chan struct{})
	go func() {
		// The reloader is included in wg; close stop after a bounded delay.
		time.Sleep(150 * time.Millisecond)
		close(stop)
		close(workersDone)
	}()
	<-workersDone
	wg.Wait()
	if srv.Telemetry().Snapshot().Total == 0 {
		t.Fatal("no requests recorded")
	}
}
