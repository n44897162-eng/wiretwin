package mcp

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

func createTestSession(t *testing.T, dir string) string {
	t.Helper()
	p := filepath.Join(dir, "sample.wt")
	st, err := storage.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	sess, err := st.CreateSession("sample", "test")
	if err != nil {
		t.Fatal(err)
	}
	reqBody := []byte(`{"model":"gpt-4o-mini","messages":[{"role":"system","content":"be brief"},{"role":"user","content":"hi"}]}`)
	respBody := []byte(`{"model":"gpt-4o-mini","choices":[{"message":{"role":"assistant","content":"hello"},"finish_reason":"stop"}],"usage":{"prompt_tokens":100,"completion_tokens":50,"total_tokens":150}}`)
	reqH, _ := st.PutBlobBytes(reqBody)
	respH, _ := st.PutBlobBytes(respBody)
	ex := &model.Exchange{
		SessionID: sess.ID, Seq: 1, Method: "POST", Scheme: "http", Host: "127.0.0.1", Path: "/v1/chat/completions",
		URL: "http://127.0.0.1/v1/chat/completions", Protocol: model.ProtoHTTP, Status: 200,
		RequestHeaders: model.Headers{"Content-Type": {"application/json"}}, ResponseHeaders: model.Headers{"Content-Type": {"application/json"}},
		RequestBodyHash: reqH, ResponseBodyHash: respH, RequestBodySize: int64(len(reqBody)), ResponseBodySize: int64(len(respBody)),
		RequestContentType: "application/json", ResponseContentType: "application/json",
		StartedAtNs: 1000, DurationNs: 20_000_000,
	}
	if err := st.CreateExchange(ex); err != nil {
		t.Fatal(err)
	}
	_ = st.Checkpoint()
	return p
}

func TestMCPServeAndTools(t *testing.T) {
	dir := t.TempDir()
	wt := createTestSession(t, dir)
	srv := New(Options{Version: "1.0.0", DefaultSession: wt, SessionDirs: []string{dir}})

	// Initialize + tools/list + inspect_session + list_endpoints + get_exchange + export_repro + path traversal check.
	outRepro := filepath.Join(dir, "repro.wt")
	inputLines := []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"inspect_session","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"get_exchange","arguments":{"exchange_id":1}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"export_repro","arguments":{"exchange_ids":[1],"out_path":` + mustJSON(outRepro) + `}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"inspect_session","arguments":{"session_path":"/etc/outside.wt"}}}`,
	}
	var out bytes.Buffer
	if err := srv.Serve(strings.NewReader(strings.Join(inputLines, "\n")+"\n"), &out); err != nil {
		t.Fatalf("Serve failed: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 6 {
		t.Fatalf("expected 6 responses (notification skipped), got %d:\n%s", len(lines), out.String())
	}
	// Check tools/list has 7 tools.
	var listResp struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	_ = json.Unmarshal([]byte(lines[1]), &listResp)
	if len(listResp.Result.Tools) != 7 {
		t.Fatalf("expected 7 tools, got %d", len(listResp.Result.Tools))
	}
	// Check inspect_session reports LLM cost estimate.
	if !strings.Contains(lines[2], "estimated_total_usd") || !strings.Contains(lines[2], `"isError":false`) {
		t.Fatalf("unexpected inspect_session response: %s", lines[2])
	}
	// Check get_exchange includes enriched prompt + cost.
	if !strings.Contains(lines[3], "be brief") || !strings.Contains(lines[3], "total_usd") {
		t.Fatalf("unexpected get_exchange response: %s", lines[3])
	}
	// Check export_repro succeeded.
	if !strings.Contains(lines[4], `"isError":false`) || !strings.Contains(lines[4], `\"exchange_count\": 1`) {
		t.Fatalf("unexpected export_repro response: %s", lines[4])
	}
	// Check path traversal rejected.
	if !strings.Contains(lines[5], `"isError":true`) || !strings.Contains(lines[5], "outside allowed") {
		t.Fatalf("expected path outside allowed dirs error, got: %s", lines[5])
	}
}

func TestMCPRunDiffTool(t *testing.T) {
	dir := t.TempDir()
	wt := createTestSession(t, dir)
	a := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"model":"gpt-4o-mini","choices":[{"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":100,"completion_tokens":50,"total_tokens":150}}`))
	}))
	defer a.Close()
	b := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"model":"gpt-4o-mini","choices":[{"message":{"role":"assistant","content":"ok"},"finish_reason":"length"}],"usage":{"prompt_tokens":100,"completion_tokens":200,"total_tokens":300}}`))
	}))
	defer b.Close()

	srv := New(Options{DefaultSession: wt, SessionDirs: []string{dir}})
	req := `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"run_diff","arguments":{"target_a":` + mustJSON(a.URL) + `,"target_b":` + mustJSON(b.URL) + `,"rounds":2}}}`
	resp := srv.HandleRaw([]byte(req))
	raw, _ := json.Marshal(resp)
	if !strings.Contains(string(raw), "COST_INFLATION") || !strings.Contains(string(raw), "FINISH_REASON_CHANGE") {
		t.Fatalf("expected COST_INFLATION & FINISH_REASON_CHANGE in MCP run_diff, got: %s", string(raw))
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
