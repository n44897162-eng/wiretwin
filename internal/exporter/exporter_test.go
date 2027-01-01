package exporter

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gorilla/websocket"

	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

type exporterFixture struct {
	store   *storage.Store
	session *model.Session
	seq     int
}

func newExporterFixture(t *testing.T) *exporterFixture {
	t.Helper()
	st, err := storage.Open(filepath.Join(t.TempDir(), "export.wt"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	sess, err := st.CreateSession("Exporter Fixture", "test")
	if err != nil {
		t.Fatal(err)
	}
	return &exporterFixture{store: st, session: sess}
}

func (f *exporterFixture) add(t *testing.T, method, path string, status int, reqBody, respBody, respCT string, proto string, frames []model.Frame) {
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
	if reqBody != "" {
		ex.RequestHeaders.Set("Content-Type", "application/json")
	}
	if respCT != "" {
		ex.ResponseHeaders.Set("Content-Type", respCT)
	}
	if err := f.store.CreateExchange(ex); err != nil {
		t.Fatal(err)
	}
}

const (
	fxSSEBody   = "data: {\"id\":\"chatcmpl-1\",\"object\":\"chat.completion.chunk\",\"model\":\"gpt-test\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"你好，世界！这是流式\"},\"finish_reason\":null}]}\n\ndata: {\"id\":\"chatcmpl-1\",\"object\":\"chat.completion.chunk\",\"model\":\"gpt-test\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"输出边界测试。\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n"
	fxWSWelcome = `{"type":"welcome","room":"general"}`
	fxWSEcho    = `{"type":"chat","seq":1,"text":"hello"}`
)

func newExportFixture(t *testing.T) *exporterFixture {
	t.Helper()
	f := newExporterFixture(t)
	const ct = "application/json"
	f.add(t, http.MethodPost, "/api/orders", 201, `{"product":"widget","qty":2}`,
		`{"id":"ord_1001","status":"pending","total":10,"items":[{"id":"item_1","qty":2}]}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodGet, "/api/orders/ord_1001", 200, "",
		`{"id":"ord_1001","status":"pending","total":10,"items":[{"id":"item_1","qty":2}]}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodGet, "/api/orders/ord_9999", 404, "",
		`{"error":"not_found","id":"ord_9999"}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodPost, "/api/orders/ord_1001/cancel", 200, `{}`,
		`{"id":"ord_1001","status":"cancelled","total":10}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodPost, "/api/orders/ord_1001/pay", 409, `{}`,
		`{"error":"cannot_pay_cancelled","status":"cancelled"}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodGet, "/api/orders", 200, "",
		`{"items":[{"id":"ord_1001","status":"pending","total":10}],"total":1,"count":1}`, ct, model.ProtoHTTP, nil)
	f.add(t, http.MethodGet, "/api/text", 200, "", "hello world", "text/plain", model.ProtoHTTP, nil)
	f.add(t, http.MethodPost, "/v1/chat/completions", 200, `{"stream":true,"messages":[{"role":"user","content":"hi"}]}`,
		fxSSEBody, "text/event-stream", model.ProtoSSE, nil)
	blob := func(b []byte) string {
		h, err := f.store.PutBlobBytes(b)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	join := []byte(`{"action":"join","room":"general"}`)
	chat := []byte(`{"action":"chat","text":"hello"}`)
	clientBinary := []byte{0x01, 0x02, 0x03}
	plainText := "plain server text"
	binary := []byte{0xDE, 0xAD, 0xBE, 0xEF, 1, 2, 3, 4}
	closePayload := websocket.FormatCloseMessage(1000, "bye")
	frames := []model.Frame{
		{Direction: model.DirC2S, Kind: model.FrameText, DataHash: blob(join), DataSize: len(join), Text: string(join), Meta: map[string]any{"opcode": float64(1), "fin": true}},
		{Direction: model.DirS2C, Kind: model.FrameText, DataHash: blob([]byte(fxWSWelcome)), DataSize: len(fxWSWelcome), Text: fxWSWelcome, Meta: map[string]any{"opcode": float64(1)}},
		{Direction: model.DirC2S, Kind: model.FrameText, DataHash: blob(chat), DataSize: len(chat), Text: string(chat), Meta: map[string]any{"opcode": float64(1), "fin": true}},
		{Direction: model.DirC2S, Kind: model.FrameBinary, DataHash: blob(clientBinary), DataSize: len(clientBinary), Meta: map[string]any{"opcode": float64(2), "fin": true}},
		{Direction: model.DirS2C, Kind: model.FrameText, DataHash: blob([]byte(fxWSEcho)), DataSize: len(fxWSEcho), Text: fxWSEcho, Meta: map[string]any{"opcode": float64(1)}},
		{Direction: model.DirS2C, Kind: model.FrameText, DataHash: blob([]byte(plainText)), DataSize: len(plainText), Text: plainText, Meta: map[string]any{"opcode": float64(1)}},
		{Direction: model.DirS2C, Kind: model.FrameBinary, DataHash: blob(binary), DataSize: len(binary), Meta: map[string]any{"opcode": float64(2)}},
		{Direction: model.DirS2C, Kind: model.FrameClose, DataHash: blob(closePayload), DataSize: len(closePayload), Meta: map[string]any{"opcode": float64(8)}},
	}
	f.add(t, http.MethodGet, "/ws/room", 101, "", "", "", model.ProtoWS, frames)
	return f
}

func TestInferSchemaFormatsEnumsAndNoise(t *testing.T) {
	samples := []any{
		map[string]any{"id": "a", "price": json.Number("1.5"), "count": json.Number("2"), "email": "a@example.com", "status": "open", "ts": "2026-01-01T00:00:00Z", "tags": []any{"x", "y"}, "opt": "v"},
		map[string]any{"id": "b", "price": json.Number("2.5"), "count": json.Number("3"), "email": "b@example.com", "status": "closed", "ts": "2026-01-02T00:00:00Z", "tags": []any{"z"}, "opt": nil},
	}
	schema := InferSchema(samples, nil)
	if schema["type"] != "object" {
		t.Fatalf("root schema type = %v", schema["type"])
	}
	props := schema["properties"].(map[string]any)
	if props["id"].(map[string]any)["type"] != "string" {
		t.Fatalf("id schema: %v", props["id"])
	}
	if _, hasEnum := props["id"].(map[string]any)["enum"]; hasEnum {
		t.Fatalf("identifier field must not infer enum: %v", props["id"])
	}
	if props["price"].(map[string]any)["type"] != "number" {
		t.Fatalf("price schema: %v", props["price"])
	}
	if props["count"].(map[string]any)["type"] != "integer" {
		t.Fatalf("count schema: %v", props["count"])
	}
	if props["email"].(map[string]any)["format"] != "email" {
		t.Fatalf("email format: %v", props["email"])
	}
	if props["ts"].(map[string]any)["format"] != "date-time" {
		t.Fatalf("ts format: %v", props["ts"])
	}
	if _, ok := props["status"].(map[string]any)["enum"]; !ok {
		t.Fatalf("status should infer enum: %v", props["status"])
	}
	if _, ok := props["opt"].(map[string]any)["oneOf"]; !ok {
		t.Fatalf("nullable field should infer oneOf: %v", props["opt"])
	}
	req := schema["required"].([]string)
	if len(req) == 0 {
		t.Fatalf("required missing: %v", schema)
	}
	// Volatile field must not get enum even with repeated values.
	volSamples := []any{
		map[string]any{"request_id": "same-1", "kind": "a"},
		map[string]any{"request_id": "same-1", "kind": "b"},
		map[string]any{"request_id": "same-1", "kind": "c"},
	}
	volSchema := InferSchema(volSamples, func(p string) bool { return strings.Contains(p, "request_id") })
	vprops := volSchema["properties"].(map[string]any)
	if _, hasEnum := vprops["request_id"].(map[string]any)["enum"]; hasEnum {
		t.Fatalf("volatile field should not be enum: %v", vprops["request_id"])
	}
}

func TestGenerateOpenAPIAndValidation(t *testing.T) {
	f := newExportFixture(t)
	ctx, err := BuildContext(f.store, f.session.ID, nil, nil)
	if err != nil {
		t.Fatalf("BuildContext: %v", err)
	}
	if len(ctx.Endpoints) == 0 {
		t.Fatal("no endpoints in context")
	}
	files, err := GenerateFiles(f.store, f.session.ID, nil, nil, "openapi")
	if err != nil {
		t.Fatalf("GenerateFiles openapi: %v", err)
	}
	docText := files["openapi.yaml"]
	if docText == "" {
		t.Fatal("openapi.yaml missing")
	}
	if err := ValidateOpenAPI(docText); err != nil {
		t.Fatalf("generated OpenAPI invalid: %v\n%s", err, docText)
	}
	for _, want := range []string{"openapi: 3.1.0", "title: WireTwin Inferred API", "/api/orders/{id_1}", "/v1/chat/completions", "text/event-stream", "x-wiretwin", "x-field-probability"} {
		if !strings.Contains(docText, want) {
			t.Errorf("openapi missing %q", want)
		}
	}
	if strings.Contains(docText, "/ws/room:") {
		t.Errorf("WebSocket endpoint should not be emitted as a normal OpenAPI path")
	}
	if _, err := GenerateFiles(f.store, f.session.ID, nil, nil, "bogus"); err == nil {
		t.Fatal("unsupported export format should error")
	}
	if _, err := BuildContext(f.store, "missing-session", nil, nil); err == nil {
		t.Fatal("unknown session should error")
	}
	// WriteFiles materializes files.
	outDir := t.TempDir()
	written, err := WriteFiles(map[string]string{"b.txt": "b", "a.txt": "a"}, outDir)
	if err != nil || len(written) != 2 || filepath.Base(written[0]) != "a.txt" || filepath.Base(written[1]) != "b.txt" {
		t.Fatalf("WriteFiles: %v err=%v", written, err)
	}
	// Invalid OpenAPI documents must be rejected.
	badDocs := []string{
		"openapi: 2.0\ninfo:\n  title: x\n  version: 1\npaths:\n  /a:\n    get:\n      operationId: a\n      responses:\n        '200':\n          description: ok\n",
		"openapi: 3.1.0\ninfo:\n  title: x\npaths:\n  /a: {}\n",
		"openapi: 3.1.0\ninfo:\n  title: x\n  version: '1'\npaths:\n  /a:\n    get:\n      responses:\n        '200':\n          description: ok\n",
		"openapi: 3.1.0\ninfo:\n  title: x\n  version: '1'\npaths:\n  /a/{id}:\n    get:\n      operationId: a\n      responses:\n        '200':\n          description: ok\n",
		"openapi: 3.1.0\ninfo:\n  title: x\n  version: '1'\npaths:\n  /a:\n    get:\n      operationId: a\n      responses:\n        '200':\n          description: ok\n          content:\n            application/json:\n              schema:\n                type: bogus\n",
		"openapi: 3.1.0\ninfo:\n  title: x\n  version: '1'\npaths:\n  /a:\n    get:\n      operationId: a\n      responses:\n        '200':\n          description: ok\n          content:\n            application/json:\n              schema:\n                type: object\n                required: [missing]\n                properties: {}\n",
	}
	for i, bad := range badDocs {
		if err := ValidateOpenAPI(bad); err == nil {
			t.Errorf("bad OpenAPI doc #%d was accepted:\n%s", i+1, bad)
		}
	}
}

func TestValidateOpenAPIEmptyPathsWithWebSockets(t *testing.T) {
	wsOnly := "openapi: 3.1.0\ninfo:\n  title: x\n  version: '1'\npaths: {}\nx-wiretwin:\n  websockets:\n    - method: GET\n      template: /ws/rooms/{room}\n"
	if err := ValidateOpenAPI(wsOnly); err != nil {
		t.Fatalf("WebSocket-only OpenAPI document should be valid: %v", err)
	}
	noWS := "openapi: 3.1.0\ninfo:\n  title: x\n  version: '1'\npaths: {}\n"
	if err := ValidateOpenAPI(noWS); err == nil {
		t.Fatal("empty paths without WebSocket metadata should still be rejected")
	}
}

func TestExportRulesYAML(t *testing.T) {
	f := newExportFixture(t)
	rules := []model.NoiseRule{
		{Path: "$.meta.request_id", Action: model.RuleIgnore, Reason: "trace noise"},
		{Path: "$.price", Action: model.RuleStrong, Reason: "type drift must fail"},
	}
	files, err := GenerateFiles(f.store, f.session.ID, nil, rules, "rules")
	if err != nil {
		t.Fatalf("GenerateFiles rules: %v", err)
	}
	text, ok := files[".wiretwin-rules.yaml"]
	if !ok || !strings.Contains(text, "path: $.price") || !strings.Contains(text, "action: strong") {
		t.Fatalf("rules YAML missing: %v", files)
	}
	parsed, err := diff.ParseRules([]byte(text))
	if err != nil || len(parsed) != 2 || parsed[0].Action != model.RuleIgnore || parsed[1].Action != model.RuleStrong {
		t.Fatalf("rules YAML round-trip failed: %+v err=%v", parsed, err)
	}
	if _, err := GenerateFiles(f.store, f.session.ID, nil, nil, "bogus"); err == nil {
		t.Fatal("unsupported format should still error")
	}
}

func TestGenerateK6Syntax(t *testing.T) {
	f := newExportFixture(t)
	files, err := GenerateFiles(f.store, f.session.ID, nil, nil, "k6")
	if err != nil {
		t.Fatalf("GenerateFiles k6: %v", err)
	}
	js := files["wiretwin_load_test.js"]
	if js == "" {
		t.Fatal("k6 script missing")
	}
	for _, want := range []string{"import http from 'k6/http'", "export const options", "/api/orders", "WS_STEPS", "/v1/chat/completions", `"protocol":"sse"`, "socket.sendBinary(encoding.b64decode(b64, 'std'))", "applyPath(step.path)", "applyQuery(step.query || '')"} {
		if !strings.Contains(js, want) {
			t.Errorf("k6 script missing %q", want)
		}
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed; skipping k6 syntax check")
	}
	path := filepath.Join(t.TempDir(), "wiretwin_load_test.mjs")
	if err := os.WriteFile(path, []byte(js), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, "--check", path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node --check failed: %v\n%s\n--- script ---\n%s", err, out, js)
	}
}

func TestGeneratePytestRunsAgainstMockServer(t *testing.T) {
	f := newExportFixture(t)
	files, err := GenerateFiles(f.store, f.session.ID, nil, nil, "pytest")
	if err != nil {
		t.Fatalf("GenerateFiles pytest: %v", err)
	}
	script := files["test_wiretwin_contract.py"]
	if script == "" || files["requirements.txt"] == "" {
		t.Fatal("pytest files missing")
	}
	if !strings.Contains(script, "def test_") || !strings.Contains(script, "def run_ws") {
		t.Fatal("pytest script missing generated tests/client")
	}
	python, err := exec.LookPath("python")
	if err != nil {
		t.Skip("python not installed; skipping generated pytest execution")
	}
	if err := exec.Command(python, "-m", "pytest", "--version").Run(); err != nil {
		t.Skip("pytest not installed; skipping generated pytest execution")
	}

	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = body
		switch {
		case r.URL.Path == "/api/orders" && r.Method == http.MethodPost:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(201)
			_, _ = io.WriteString(w, `{"id":"ord_555001","status":"pending","total":10,"items":[{"id":"item_1","qty":2}]}`)
		case r.URL.Path == "/api/orders" && r.Method == http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"items":[{"id":"ord_555001","status":"pending","total":10}],"total":1,"count":1}`)
		case strings.HasPrefix(r.URL.Path, "/api/orders/"):
			rest := strings.TrimPrefix(r.URL.Path, "/api/orders/")
			w.Header().Set("Content-Type", "application/json")
			switch {
			case strings.HasSuffix(rest, "/cancel"):
				id := strings.TrimSuffix(rest, "/cancel")
				_, _ = io.WriteString(w, fmt.Sprintf(`{"id":%q,"status":"cancelled","total":10}`, id))
			case strings.HasSuffix(rest, "/pay"):
				w.WriteHeader(409)
				_, _ = io.WriteString(w, `{"error":"cannot_pay_cancelled","status":"cancelled"}`)
			case rest == "ord_9999":
				w.WriteHeader(404)
				_, _ = io.WriteString(w, `{"error":"not_found","id":"ord_9999"}`)
			default:
				_, _ = io.WriteString(w, fmt.Sprintf(`{"id":%q,"status":"pending","total":10,"items":[{"id":"item_1","qty":2}]}`, rest))
			}
		case r.URL.Path == "/api/text":
			w.Header().Set("Content-Type", "text/plain")
			_, _ = io.WriteString(w, "hello world")
		case r.URL.Path == "/v1/chat/completions":
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, fxSSEBody)
		case r.URL.Path == "/ws/room":
			conn, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			defer conn.Close()
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
			_ = conn.WriteMessage(websocket.TextMessage, []byte(fxWSWelcome))
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
			_ = conn.WriteMessage(websocket.TextMessage, []byte(fxWSEcho))
			_ = conn.WriteMessage(websocket.TextMessage, []byte("plain server text"))
			_ = conn.WriteMessage(websocket.BinaryMessage, []byte{0xDE, 0xAD, 0xBE, 0xEF, 1, 2, 3, 4})
			_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(1000, "bye"))
		default:
			http.NotFound(w, r)
		}
	})
	hs := httptest.NewServer(handler)
	defer hs.Close()

	dir := t.TempDir()
	written, err := WriteFiles(files, dir)
	if err != nil {
		t.Fatalf("WriteFiles: %v", err)
	}
	_ = written
	cmd := exec.Command(python, "-m", "pytest", "-q", "-p", "no:cacheprovider", "test_wiretwin_contract.py")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"WIRETWIN_BASE_URL="+hs.URL,
		"PYTHONIOENCODING=utf-8",
		"PYTHONUTF8=1",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("generated pytest failed: %v\n%s", err, out)
	}
	text := string(out)
	if !strings.Contains(text, "passed") {
		t.Fatalf("unexpected pytest output:\n%s", text)
	}
	if strings.Contains(text, "failed") || strings.Contains(text, "error") {
		// "error" may appear in test names; only fail on explicit failure summary.
		if strings.Contains(text, "failed") || strings.Contains(text, " errors") {
			t.Fatalf("pytest reported failures:\n%s", text)
		}
	}
}
