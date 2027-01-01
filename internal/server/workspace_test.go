package server

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/infer"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

func makeSessionFile(t *testing.T, dir, file, name string, exs []struct{ method, path, resp string }) string {
	t.Helper()
	path := filepath.Join(dir, file)
	st, err := storage.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := st.CreateSession(name, "test")
	if err != nil {
		_ = st.Close()
		t.Fatal(err)
	}
	for i, e := range exs {
		respHash, err := st.PutBlobBytes([]byte(e.resp))
		if err != nil {
			_ = st.Close()
			t.Fatal(err)
		}
		ex := &model.Exchange{
			SessionID: sess.ID, Seq: i + 1, Method: e.method, Scheme: "http", Host: "127.0.0.1",
			Path: e.path, URL: "http://127.0.0.1" + e.path, Protocol: model.ProtoHTTP, Status: 200,
			RequestHeaders: model.Headers{}, ResponseHeaders: model.Headers{"Content-Type": {"application/json"}},
			ResponseBodyHash: respHash, ResponseBodySize: int64(len(e.resp)), ResponseContentType: "application/json",
			StartedAtNs: 1_700_000_000_000_000_000 + int64(i+1)*1_000_000, DurationNs: 2_000_000,
		}
		if err := st.CreateExchange(ex); err != nil {
			_ = st.Close()
			t.Fatal(err)
		}
	}
	if _, err := infer.AnalyzeAndSave(st, sess.ID, nil); err != nil {
		_ = st.Close()
		t.Fatal(err)
	}
	_ = st.Close()
	return path
}

func openStudioHTTP(t *testing.T, sessionPath string, noReplay bool) (*Studio, *httptest.Server) {
	t.Helper()
	st, err := storage.Open(sessionPath)
	if err != nil {
		t.Fatal(err)
	}
	studio, err := New(st, Options{SessionPath: sessionPath, NoReplay: noReplay})
	if err != nil {
		_ = st.Close()
		t.Fatal(err)
	}
	ts := httptest.NewServer(studio.Handler())
	t.Cleanup(func() {
		ts.Close()
		studio.Close()
		_ = st.Close()
	})
	return studio, ts
}

func apiJSON(t *testing.T, method, url string, body any) (int, map[string]any) {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, url, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	return resp.StatusCode, out
}

func TestStudioMocksPersistAndReplay(t *testing.T) {
	dir := t.TempDir()
	path := makeSessionFile(t, dir, "mocks.wt", "Mocks", []struct{ method, path, resp string }{
		{"GET", "/api/orders/ord_1001", `{"id":"ord_1001","status":"pending"}`},
	})
	studio, ts := openStudioHTTP(t, path, false)
	if studio.SessionID() == "" {
		t.Fatal("studio session id empty")
	}
	code, out := apiJSON(t, "GET", ts.URL+"/api/mocks", nil)
	if code != 200 {
		t.Fatalf("GET mocks code=%d %v", code, out)
	}
	rule := model.MockRule{Method: "GET", Path: "/api/orders/{id}", Status: 201, Headers: map[string]string{"X-Mock": "yes"}, Body: `{"mocked":true,"id":"ord_1001"}`, Enabled: true}
	code, out = apiJSON(t, "PUT", ts.URL+"/api/mocks", map[string]any{"mocks": []model.MockRule{rule}})
	if code != 200 {
		t.Fatalf("PUT mocks code=%d %v", code, out)
	}
	file := filepath.Join(dir, ".wiretwin-mocks.yaml")
	b, err := os.ReadFile(file)
	if err != nil || !strings.Contains(string(b), "mocked") || !strings.Contains(string(b), "/api/orders/{id}") {
		t.Fatalf("mock file not persisted: %v %s", err, string(b))
	}
	_, sess := apiJSON(t, "GET", ts.URL+"/api/session", nil)
	replayURL, _ := sess["replay_url"].(string)
	if replayURL == "" {
		t.Fatalf("replay url missing: %v", sess)
	}
	resp, err := http.Get(replayURL + "/api/orders/ord_1001")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 201 || resp.Header.Get("X-Wiretwin-Mock") == "" || !strings.Contains(string(body), `"mocked":true`) {
		t.Fatalf("mock not served: status=%d headers=%v body=%s", resp.StatusCode, resp.Header, body)
	}
	// Disable the rule and verify the recorded replay returns again.
	rule.Enabled = false
	code, out = apiJSON(t, "PUT", ts.URL+"/api/mocks", map[string]any{"mocks": []model.MockRule{rule}})
	if code != 200 {
		t.Fatalf("PUT disabled mocks code=%d %v", code, out)
	}
	resp, err = http.Get(replayURL + "/api/orders/ord_1001")
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), `"pending"`) {
		t.Fatalf("disabled mock should fall back to recorded response: %d %s", resp.StatusCode, body)
	}
}

func TestStudioSessionSwitchAndSessionsList(t *testing.T) {
	dir := t.TempDir()
	a := makeSessionFile(t, dir, "alpha.wt", "Alpha", []struct{ method, path, resp string }{
		{"GET", "/api/alpha", `{"service":"alpha"}`},
	})
	b := makeSessionFile(t, dir, "beta.wt", "Beta", []struct{ method, path, resp string }{
		{"GET", "/api/beta", `{"service":"beta"}`},
	})
	_, ts := openStudioHTTP(t, a, false)
	code, out := apiJSON(t, "GET", ts.URL+"/api/sessions", nil)
	if code != 200 {
		t.Fatalf("sessions code=%d %v", code, out)
	}
	list, _ := out["sessions"].([]any)
	if len(list) < 2 {
		t.Fatalf("expected 2 sessions, got %v", out)
	}
	code, out = apiJSON(t, "POST", ts.URL+"/api/session/open", map[string]any{"path": b})
	if code != 200 {
		t.Fatalf("open beta code=%d %v", code, out)
	}
	_, sess := apiJSON(t, "GET", ts.URL+"/api/session", nil)
	sessObj, _ := sess["session"].(map[string]any)
	if sessObj["name"] != "Beta" {
		t.Fatalf("session not switched: %v", sess)
	}
	_, exs := apiJSON(t, "GET", ts.URL+"/api/exchanges?limit=100", nil)
	items, _ := exs["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("expected 1 beta exchange, got %v", exs)
	}
	item, _ := items[0].(map[string]any)
	if item["path"] != "/api/beta" {
		t.Fatalf("unexpected exchange after switch: %v", item)
	}
	replayURL, _ := sess["replay_url"].(string)
	if replayURL == "" {
		t.Fatalf("replay did not restart: %v", sess)
	}
	deadline := time.Now().Add(3 * time.Second)
	ok := false
	for time.Now().Before(deadline) {
		resp, err := http.Get(replayURL + "/api/beta")
		if err == nil {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode == 200 && strings.Contains(string(body), "beta") {
				ok = true
				break
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !ok {
		t.Fatalf("switched replay did not serve beta at %s", replayURL)
	}
	// Invalid path rejected.
	code, _ = apiJSON(t, "POST", ts.URL+"/api/session/open", map[string]any{"path": filepath.Join(dir, "missing.wt")})
	if code != 400 {
		t.Fatalf("missing session should be 400, got %d", code)
	}
}

func TestStudioHARImport(t *testing.T) {
	dir := t.TempDir()
	cur := makeSessionFile(t, dir, "current.wt", "Current", []struct{ method, path, resp string }{
		{"GET", "/api/current", `{"ok":true}`},
	})
	_, ts := openStudioHTTP(t, cur, true)
	har := map[string]any{
		"log": map[string]any{
			"version": "1.2",
			"entries": []any{
				map[string]any{
					"startedDateTime": "2026-12-30T00:00:00Z",
					"time":            12,
					"request": map[string]any{
						"method": "GET", "url": "http://example.test/api/har-items/1",
						"httpVersion": "HTTP/1.1", "headers": []any{}, "queryString": []any{}, "cookies": []any{}, "headersSize": -1, "bodySize": 0,
					},
					"response": map[string]any{
						"status": 200, "statusText": "OK", "httpVersion": "HTTP/1.1",
						"headers": []any{map[string]any{"name": "Content-Type", "value": "application/json"}},
						"cookies": []any{}, "content": map[string]any{"size": 23, "mimeType": "application/json", "text": `{"items":["har"]}`},
						"redirectURL": "", "headersSize": -1, "bodySize": 23,
					},
					"cache": map[string]any{}, "timings": map[string]any{"send": 0, "wait": 10, "receive": 2},
				},
			},
		},
	}
	harBytes, _ := json.Marshal(har)
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", "imported.har")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write(harBytes)
	_ = mw.WriteField("name", "har-import-test")
	_ = mw.Close()
	req, _ := http.NewRequest("POST", ts.URL+"/api/import/har", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("import HAR status=%d body=%s", resp.StatusCode, raw)
	}
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	newPath, _ := out["session_path"].(string)
	if newPath == "" || !strings.HasSuffix(newPath, ".wt") {
		t.Fatalf("missing imported session path: %v", out)
	}
	if _, err := os.Stat(newPath); err != nil {
		t.Fatalf("imported session file missing: %v", err)
	}
	_, sess := apiJSON(t, "GET", ts.URL+"/api/session", nil)
	so, _ := sess["session"].(map[string]any)
	if so["source"] != "har" {
		t.Fatalf("session not switched to HAR import: %v", sess)
	}
	_, exs := apiJSON(t, "GET", ts.URL+"/api/exchanges?limit=100", nil)
	items, _ := exs["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("expected 1 imported exchange, got %v", exs)
	}
	item, _ := items[0].(map[string]any)
	if item["path"] != "/api/har-items/1" {
		t.Fatalf("unexpected imported path: %v", item)
	}
}

func TestStudioRecordStartStopAndOpen(t *testing.T) {
	dir := t.TempDir()
	cur := makeSessionFile(t, dir, "record-base.wt", "Base", []struct{ method, path, resp string }{
		{"GET", "/api/base", `{"ok":true}`},
	})
	_, ts := openStudioHTTP(t, cur, true)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"recorded_path":"`+r.URL.Path+`"}`)
	}))
	defer upstream.Close()
	code, out := apiJSON(t, "POST", ts.URL+"/api/record/start", map[string]any{
		"name": "studio-rec-test", "upstream": upstream.URL, "listen": "127.0.0.1:0", "redact": "mask",
	})
	if code != 200 || out["running"] != true {
		t.Fatalf("record start code=%d %v", code, out)
	}
	recURL, _ := out["url"].(string)
	if recURL == "" {
		t.Fatalf("missing recording URL: %v", out)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		resp, err := http.Get(recURL + "/api/recorded/42")
		if err == nil {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode == 200 && strings.Contains(string(body), "/api/recorded/42") {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("recording proxy not reachable at %s", recURL)
		}
		time.Sleep(40 * time.Millisecond)
	}
	code, out = apiJSON(t, "POST", ts.URL+"/api/record/stop", nil)
	if code != 200 || out["stopped"] != true {
		t.Fatalf("record stop code=%d %v", code, out)
	}
	recPath, _ := out["session_path"].(string)
	if recPath == "" {
		t.Fatalf("missing recorded session path: %v", out)
	}
	if _, err := os.Stat(recPath); err != nil {
		t.Fatalf("recorded session missing: %v", err)
	}
	_, sess := apiJSON(t, "GET", ts.URL+"/api/session", nil)
	so, _ := sess["session"].(map[string]any)
	if so["name"] != "studio-rec-test" {
		t.Fatalf("recorded session not opened: %v", sess)
	}
	_, exs := apiJSON(t, "GET", ts.URL+"/api/exchanges?limit=100", nil)
	items, _ := exs["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("expected 1 recorded exchange, got %v", exs)
	}
	item, _ := items[0].(map[string]any)
	if item["path"] != "/api/recorded/42" {
		t.Fatalf("unexpected recorded path: %v", item)
	}
}

func TestStudioRecordRejectsNonLoopbackListen(t *testing.T) {
	dir := t.TempDir()
	cur := makeSessionFile(t, dir, "record-guard.wt", "Guard", []struct{ method, path, resp string }{
		{"GET", "/api/base", `{"ok":true}`},
	})
	_, ts := openStudioHTTP(t, cur, true)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer upstream.Close()
	for _, listen := range []string{"0.0.0.0:0", ":0", "[::]:0"} {
		code, out := apiJSON(t, "POST", ts.URL+"/api/record/start", map[string]any{
			"name": "should-not-exist", "upstream": upstream.URL, "listen": listen, "redact": "mask",
		})
		if code != http.StatusBadRequest {
			t.Fatalf("listen %s: expected 400, got %d %v", listen, code, out)
		}
		msg, _ := out["error"].(string)
		if !strings.Contains(msg, "loopback") {
			t.Fatalf("listen %s: expected loopback hint, got %q", listen, msg)
		}
	}
	code, out := apiJSON(t, "GET", ts.URL+"/api/record/status", nil)
	if code != http.StatusOK || out["running"] != false {
		t.Fatalf("recording should not be running: code=%d %v", code, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "should-not-exist.wt")); !os.IsNotExist(err) {
		t.Fatalf("rejected recording must not create a session file: %v", err)
	}
}

func TestStudioSessionOpenRejectsOutsideDirectories(t *testing.T) {
	root := t.TempDir()
	dirA := filepath.Join(root, "sessions")
	dirB := filepath.Join(root, "elsewhere")
	if err := os.MkdirAll(dirA, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dirB, 0o755); err != nil {
		t.Fatal(err)
	}
	a := makeSessionFile(t, dirA, "alpha.wt", "Alpha", []struct{ method, path, resp string }{
		{"GET", "/api/alpha", `{"service":"alpha"}`},
	})
	b := makeSessionFile(t, dirB, "beta.wt", "Beta", []struct{ method, path, resp string }{
		{"GET", "/api/beta", `{"service":"beta"}`},
	})
	_, ts := openStudioHTTP(t, a, true)
	code, out := apiJSON(t, "POST", ts.URL+"/api/session/open", map[string]any{"path": b})
	if code != http.StatusForbidden {
		t.Fatalf("outside session dir should be 403, got %d %v", code, out)
	}
	msg, _ := out["error"].(string)
	if !strings.Contains(msg, "outside configured session directories") {
		t.Fatalf("unexpected error: %q", msg)
	}
	_, sess := apiJSON(t, "GET", ts.URL+"/api/session", nil)
	so, _ := sess["session"].(map[string]any)
	if so["name"] != "Alpha" {
		t.Fatalf("session should remain Alpha, got %v", sess)
	}
}

func TestStudioImportBlockedWhileRecording(t *testing.T) {
	dir := t.TempDir()
	cur := makeSessionFile(t, dir, "record-guard-base.wt", "Base", []struct{ method, path, resp string }{
		{"GET", "/api/base", `{"ok":true}`},
	})
	_, ts := openStudioHTTP(t, cur, true)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer upstream.Close()
	code, out := apiJSON(t, "POST", ts.URL+"/api/record/start", map[string]any{
		"name": "guard-import", "upstream": upstream.URL, "listen": "127.0.0.1:0", "redact": "mask",
	})
	if code != http.StatusOK || out["running"] != true {
		t.Fatalf("record start code=%d %v", code, out)
	}
	code, out = apiJSON(t, "POST", ts.URL+"/api/import/har", map[string]any{"path": "ignored.har", "name": "blocked"})
	if code != http.StatusConflict {
		t.Fatalf("HAR import during recording should be 409, got %d %v", code, out)
	}
	req, _ := http.NewRequest("POST", ts.URL+"/api/import/wt", strings.NewReader(""))
	req.Header.Set("Content-Type", "multipart/form-data; boundary=blocked")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf(".wt upload during recording should be 409, got %d", resp.StatusCode)
	}
	code, out = apiJSON(t, "POST", ts.URL+"/api/session/open", map[string]any{"path": cur})
	if code != http.StatusConflict {
		t.Fatalf("session switch during recording should be 409, got %d %v", code, out)
	}
	_, sess := apiJSON(t, "GET", ts.URL+"/api/session", nil)
	so, _ := sess["session"].(map[string]any)
	if so["name"] != "Base" {
		t.Fatalf("session should remain Base, got %v", sess)
	}
}

func TestStudioNormalizesRelativeSessionPath(t *testing.T) {
	dir := t.TempDir()
	makeSessionFile(t, dir, "relative.wt", "Relative", []struct{ method, path, resp string }{
		{"GET", "/api/rel", `{"ok":true}`},
	})
	t.Chdir(dir)
	st, err := storage.Open("relative.wt")
	if err != nil {
		t.Fatal(err)
	}
	studio, err := New(st, Options{SessionPath: "relative.wt", NoReplay: true})
	if err != nil {
		_ = st.Close()
		t.Fatal(err)
	}
	ts := httptest.NewServer(studio.Handler())
	defer func() {
		ts.Close()
		studio.Close()
		_ = st.Close()
	}()
	if !filepath.IsAbs(studio.sessionPath) {
		t.Fatalf("sessionPath should be absolute, got %q", studio.sessionPath)
	}
	code, out := apiJSON(t, "GET", ts.URL+"/api/sessions", nil)
	if code != http.StatusOK {
		t.Fatalf("sessions code=%d %v", code, out)
	}
	list, _ := out["sessions"].([]any)
	found := false
	for _, item := range list {
		m, _ := item.(map[string]any)
		if m["name"] == "relative.wt" {
			found = true
			if m["current"] != true {
				t.Fatalf("relative session should be marked current: %v", m)
			}
		}
	}
	if !found {
		t.Fatalf("relative session missing from list: %v", out)
	}
}

func TestCopyLimited(t *testing.T) {
	var buf bytes.Buffer
	n, err := copyLimited(&buf, strings.NewReader("1234"), 4)
	if err != nil || n != 4 || buf.String() != "1234" {
		t.Fatalf("exact limit copy failed: n=%d err=%v buf=%q", n, err, buf.String())
	}
	buf.Reset()
	if _, err := copyLimited(&buf, strings.NewReader("12345"), 4); err != errUploadTooLarge {
		t.Fatalf("expected errUploadTooLarge, got %v", err)
	}
}

func TestStudioConcurrentSessionReadsAndSwitch(t *testing.T) {
	dir := t.TempDir()
	a := makeSessionFile(t, dir, "concurrent-a.wt", "A", []struct{ method, path, resp string }{
		{"GET", "/api/a", `{"name":"a"}`},
	})
	b := makeSessionFile(t, dir, "concurrent-b.wt", "B", []struct{ method, path, resp string }{
		{"GET", "/api/b", `{"name":"b"}`},
	})
	_, ts := openStudioHTTP(t, a, true)
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		client := &http.Client{Timeout: 5 * time.Second}
		for {
			select {
			case <-stop:
				return
			default:
			}
			for _, u := range []string{ts.URL + "/api/session", ts.URL + "/api/telemetry", ts.URL + "/api/health", ts.URL + "/api/sessions", ts.URL + "/api/mocks"} {
				resp, err := client.Get(u)
				if err == nil {
					_, _ = io.Copy(io.Discard, resp.Body)
					_ = resp.Body.Close()
				}
			}
			resp, err := client.Post(ts.URL+"/api/diff/run", "application/json", strings.NewReader(`{"target_a":"bad","target_b":"bad","rounds":1}`))
			if err == nil {
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
			}
			putReq, err := http.NewRequest(http.MethodPut, ts.URL+"/api/mocks", strings.NewReader(`{"mocks":[]}`))
			if err == nil {
				putReq.Header.Set("Content-Type", "application/json")
				if resp, err := client.Do(putReq); err == nil {
					_, _ = io.Copy(io.Discard, resp.Body)
					_ = resp.Body.Close()
				}
			}
		}
	}()
	for i := 0; i < 6; i++ {
		target := b
		if i%2 == 1 {
			target = a
		}
		code, out := apiJSON(t, "POST", ts.URL+"/api/session/open", map[string]any{"path": target})
		if code != http.StatusOK {
			close(stop)
			wg.Wait()
			t.Fatalf("switch %d failed: code=%d %v", i, code, out)
		}
	}
	close(stop)
	wg.Wait()
}

func TestStudioRejectsInvalidDiffAndTrendParams(t *testing.T) {
	dir := t.TempDir()
	cur := makeSessionFile(t, dir, "params.wt", "Params", []struct{ method, path, resp string }{
		{"GET", "/api/params", `{"ok":true}`},
	})
	_, ts := openStudioHTTP(t, cur, true)
	resp, err := http.Post(ts.URL+"/api/diff/run", "application/json", strings.NewReader("{"))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(string(body), "invalid json body") {
		t.Fatalf("invalid diff body should be 400 invalid json body, got %d %s", resp.StatusCode, body)
	}
	code, out := apiJSON(t, "GET", ts.URL+"/api/trends?window=2x", nil)
	if code != http.StatusBadRequest {
		t.Fatalf("trends window=2x should be 400, got %d %v", code, out)
	}
	for _, rounds := range []int{999, -1} {
		code, out = apiJSON(t, "POST", ts.URL+"/api/diff/run", map[string]any{"target_a": "http://127.0.0.1:1", "target_b": "http://127.0.0.1:1", "rounds": rounds})
		if code != http.StatusBadRequest || !strings.Contains(out["error"].(string), "rounds") {
			t.Fatalf("rounds=%d should be 400 rounds error, got %d %v", rounds, code, out)
		}
	}
}

func TestStudioNoiseSnapshotIsolation(t *testing.T) {
	dir := t.TempDir()
	cur := makeSessionFile(t, dir, "noise-snapshot.wt", "Noise", []struct{ method, path, resp string }{
		{"GET", "/api/items", `{"id":"1","price":10}`},
	})
	studio, ts := openStudioHTTP(t, cur, true)
	finding := diff.Finding{
		ID: "f1", ExchangeSeq: 1, ExchangeID: 1, Method: "GET", RequestPath: "/api/items", Template: "GET /api/items",
		Category: diff.CatValueChange, Path: "$.price", Message: "value changed", A: 10, B: 20, Breaking: true,
	}
	published := &diff.Result{
		GeneratedAt: "2026-01-01T00:00:00Z", SessionID: studio.SessionID(), SessionName: "Noise", Rounds: 1,
		Summary:      diff.Summary{TotalExchanges: 1, Regressions: 1, Breaking: 1, HealthScore: 90, Rounds: 1, PValue: 0.05},
		AllFindings:  []diff.Finding{finding},
		Findings:     []diff.Finding{finding},
		Masked:       []diff.Finding{},
		NoiseFields:  []model.NoiseField{},
		NoiseHeaders: []string{},
	}
	studio.diffMu.Lock()
	studio.diffRes = published
	studio.diffMu.Unlock()

	code, out := apiJSON(t, "POST", ts.URL+"/api/noise", map[string]any{"path": "$.price", "action": "ignore"})
	if code != http.StatusOK {
		t.Fatalf("ignore noise code=%d %v", code, out)
	}
	if len(published.Masked) != 0 || len(published.Findings) != 1 || published.Summary.NoiseMasked != 0 {
		t.Fatalf("published diff snapshot was mutated in place: masked=%d findings=%d summary=%+v", len(published.Masked), len(published.Findings), published.Summary)
	}

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			client := &http.Client{Timeout: 5 * time.Second}
			for {
				select {
				case <-stop:
					return
				default:
				}
				resp, err := client.Get(ts.URL + "/api/diff")
				if err == nil {
					_, _ = io.Copy(io.Discard, resp.Body)
					_ = resp.Body.Close()
				}
			}
		}()
	}
	for i := 0; i < 12; i++ {
		action := "ignore"
		if i%2 == 1 {
			action = "auto"
		}
		code, out = apiJSON(t, "POST", ts.URL+"/api/noise", map[string]any{"path": "$.price", "action": action})
		if code != http.StatusOK {
			close(stop)
			wg.Wait()
			t.Fatalf("noise %s code=%d %v", action, code, out)
		}
	}
	close(stop)
	wg.Wait()
	if len(published.Masked) != 0 || len(published.Findings) != 1 || published.Summary.NoiseMasked != 0 {
		t.Fatalf("published diff snapshot was mutated during concurrent noise updates: masked=%d findings=%d summary=%+v", len(published.Masked), len(published.Findings), published.Summary)
	}
	code, out = apiJSON(t, "POST", ts.URL+"/api/noise", map[string]any{"path": "$.price", "action": "auto"})
	if code != http.StatusOK {
		t.Fatalf("restore noise code=%d %v", code, out)
	}
	code, diffOut := apiJSON(t, "GET", ts.URL+"/api/diff", nil)
	if code != http.StatusOK {
		t.Fatalf("get diff code=%d %v", code, diffOut)
	}
	result, _ := diffOut["result"].(map[string]any)
	summary, _ := result["summary"].(map[string]any)
	if summary["noise_masked"].(float64) != 0 || len(result["findings"].([]any)) != 1 {
		t.Fatalf("auto should restore active finding, got %v", summary)
	}
}

func TestStudioRecordStopSerializesWithStart(t *testing.T) {
	dir := t.TempDir()
	cur := makeSessionFile(t, dir, "record-race-base.wt", "Base", []struct{ method, path, resp string }{
		{"GET", "/api/base", `{"ok":true}`},
	})
	_, ts := openStudioHTTP(t, cur, true)
	upstreamHit := make(chan struct{}, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseAll := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseAll()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			select {
			case upstreamHit <- struct{}{}:
			default:
			}
			<-release
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer upstream.Close()
	code, out := apiJSON(t, "POST", ts.URL+"/api/record/start", map[string]any{
		"name": "rec-race-1", "upstream": upstream.URL, "listen": "127.0.0.1:0", "redact": "mask",
	})
	if code != 200 || out["running"] != true {
		t.Fatalf("first record start code=%d %v", code, out)
	}
	recURL1, _ := out["url"].(string)
	slowDone := make(chan error, 1)
	go func() {
		resp, err := http.Get(recURL1 + "/slow")
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}
		slowDone <- err
	}()
	select {
	case <-upstreamHit:
	case <-time.After(3 * time.Second):
		t.Fatal("recording proxy did not reach upstream")
	}
	client := &http.Client{Timeout: 10 * time.Second}
	type apiRes struct {
		status int
		out    map[string]any
		err    error
	}
	stopCh := make(chan apiRes, 1)
	go func() {
		st, m, _, err := rawJSONRequest(client, "POST", ts.URL+"/api/record/stop", nil)
		stopCh <- apiRes{st, m, err}
	}()
	time.Sleep(200 * time.Millisecond)
	startCh := make(chan apiRes, 1)
	go func() {
		st, m, _, err := rawJSONRequest(client, "POST", ts.URL+"/api/record/start", map[string]any{
			"name": "rec-race-2", "upstream": upstream.URL, "listen": "127.0.0.1:0", "redact": "mask",
		})
		startCh <- apiRes{st, m, err}
	}()
	time.Sleep(200 * time.Millisecond)
	releaseAll()
	stopRes := <-stopCh
	startRes := <-startCh
	if err := <-slowDone; err != nil {
		t.Fatalf("slow recorded request failed: %v", err)
	}
	if stopRes.err != nil || stopRes.status != 200 || stopRes.out["stopped"] != true {
		t.Fatalf("stop result status=%d out=%v err=%v", stopRes.status, stopRes.out, stopRes.err)
	}
	if startRes.err != nil || startRes.status != 200 || startRes.out["running"] != true {
		t.Fatalf("second start result status=%d out=%v err=%v", startRes.status, startRes.out, startRes.err)
	}
	code, statusOut := apiJSON(t, "GET", ts.URL+"/api/record/status", nil)
	if code != 200 || statusOut["running"] != true || statusOut["name"] != "rec-race-2" {
		t.Fatalf("second recording was clobbered by stop cleanup: code=%d status=%v", code, statusOut)
	}
	recURL2, _ := startRes.out["url"].(string)
	resp, err := client.Get(recURL2 + "/after")
	if err != nil {
		t.Fatalf("second recording not serving: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("second recording response unexpected: %d %s", resp.StatusCode, body)
	}
}

func TestStudioRecordStopSerializesWithSessionOpen(t *testing.T) {
	dir := t.TempDir()
	cur := makeSessionFile(t, dir, "record-open-base.wt", "Base", []struct{ method, path, resp string }{
		{"GET", "/api/base", `{"ok":true}`},
	})
	other := makeSessionFile(t, dir, "record-open-other.wt", "Race B", []struct{ method, path, resp string }{
		{"GET", "/api/other", `{"name":"race-b"}`},
	})
	_, ts := openStudioHTTP(t, cur, true)
	upstreamHit := make(chan struct{}, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseAll := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseAll()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			select {
			case upstreamHit <- struct{}{}:
			default:
			}
			<-release
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer upstream.Close()
	code, out := apiJSON(t, "POST", ts.URL+"/api/record/start", map[string]any{
		"name": "rec-open-race", "upstream": upstream.URL, "listen": "127.0.0.1:0", "redact": "mask",
	})
	if code != 200 || out["running"] != true {
		t.Fatalf("record start code=%d %v", code, out)
	}
	recURL, _ := out["url"].(string)
	slowDone := make(chan error, 1)
	go func() {
		resp, err := http.Get(recURL + "/slow")
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}
		slowDone <- err
	}()
	select {
	case <-upstreamHit:
	case <-time.After(3 * time.Second):
		t.Fatal("recording proxy did not reach upstream")
	}
	client := &http.Client{Timeout: 10 * time.Second}
	type apiRes struct {
		status int
		out    map[string]any
		err    error
	}
	stopCh := make(chan apiRes, 1)
	go func() {
		st, m, _, err := rawJSONRequest(client, "POST", ts.URL+"/api/record/stop", nil)
		stopCh <- apiRes{st, m, err}
	}()
	time.Sleep(200 * time.Millisecond)
	openCh := make(chan apiRes, 1)
	go func() {
		st, m, _, err := rawJSONRequest(client, "POST", ts.URL+"/api/session/open", map[string]any{"path": other})
		openCh <- apiRes{st, m, err}
	}()
	time.Sleep(200 * time.Millisecond)
	releaseAll()
	stopRes := <-stopCh
	openRes := <-openCh
	if err := <-slowDone; err != nil {
		t.Fatalf("slow recorded request failed: %v", err)
	}
	if stopRes.err != nil || stopRes.status != 200 || stopRes.out["stopped"] != true {
		t.Fatalf("stop result status=%d out=%v err=%v", stopRes.status, stopRes.out, stopRes.err)
	}
	if openRes.err != nil || openRes.status != 200 || openRes.out["status"] != "opened" {
		t.Fatalf("session open result status=%d out=%v err=%v", openRes.status, openRes.out, openRes.err)
	}
	_, sess := apiJSON(t, "GET", ts.URL+"/api/session", nil)
	so, _ := sess["session"].(map[string]any)
	if so["name"] != "Race B" {
		t.Fatalf("session open was overwritten by recording stop: %v", sess)
	}
}

func TestStudioStrictJSONRequestBodies(t *testing.T) {
	dir := t.TempDir()
	cur := makeSessionFile(t, dir, "strict-json.wt", "Strict", []struct{ method, path, resp string }{
		{"GET", "/api/items", `{"ok":true}`},
	})
	_, ts := openStudioHTTP(t, cur, true)
	client := &http.Client{Timeout: 10 * time.Second}
	trailing := `{"path":"` + strings.ReplaceAll(cur, `\`, `\\`) + `"} {"extra":true}`
	cases := []struct {
		method string
		path   string
		body   string
		want   string
	}{
		{"POST", "/api/session/open", trailing, "invalid json body"},
		{"POST", "/api/import/har", trailing, "provide a multipart HAR file"},
		{"POST", "/api/record/start", `{"upstream":"http://127.0.0.1:1"} {"extra":true}`, "invalid json body"},
		{"POST", "/api/diff/run", `{"rounds":1} {"extra":true}`, "invalid json body"},
		{"POST", "/api/noise", `{"path":"$.x","action":"ignore"} {"extra":true}`, "invalid json body"},
		{"POST", "/api/export", `{"format":"openapi"} {"extra":true}`, "invalid json body"},
		{"POST", "/api/replay/send", `{"exchange_id":1} {"extra":true}`, "invalid json body"},
		{"POST", "/api/export/repro", `{"ids":[1]} {"extra":true}`, "invalid json body"},
		{"PUT", "/api/mocks", `{"mocks":[]} {"extra":true}`, "invalid mocks json"},
	}
	for _, tc := range cases {
		req, err := http.NewRequest(tc.method, ts.URL+tc.path, strings.NewReader(tc.body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", tc.method, tc.path, err)
		}
		raw, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest || !strings.Contains(string(raw), tc.want) {
			t.Errorf("%s %s trailing JSON: status=%d body=%s want %q", tc.method, tc.path, resp.StatusCode, raw, tc.want)
		}
	}
	// Oversized bodies are rejected with 413 rather than silently truncated.
	big := `{"path":"$.x","action":"ignore","reason":"` + strings.Repeat("a", 1<<20) + `"}`
	resp, err := client.Post(ts.URL+"/api/noise", "application/json", strings.NewReader(big))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusRequestEntityTooLarge || !strings.Contains(string(raw), "request body too large") {
		t.Fatalf("oversized noise body: status=%d body=%s", resp.StatusCode, raw)
	}
	chaosBig := "enabled: true\nseed: 42\n" + strings.Repeat("# padding\n", 20000)
	req, _ := http.NewRequest(http.MethodPut, ts.URL+"/api/replay/chaos", strings.NewReader(chaosBig))
	req.Header.Set("Content-Type", "application/yaml")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusRequestEntityTooLarge || !strings.Contains(string(raw), "request body too large") {
		t.Fatalf("oversized chaos body: status=%d body=%s", resp.StatusCode, raw)
	}
	// Empty /api/diff/run body remains accepted as before (targets are not configured here).
	resp, err = client.Post(ts.URL+"/api/diff/run", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(string(raw), "diff targets not configured") {
		t.Fatalf("empty diff body should keep previous behavior: status=%d body=%s", resp.StatusCode, raw)
	}
}
