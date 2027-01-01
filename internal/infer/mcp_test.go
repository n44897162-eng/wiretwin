package infer

import (
	"path/filepath"
	"testing"

	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

func TestMCPVirtualEndpointsAndLifecycleEdges(t *testing.T) {
	st, err := storage.Open(filepath.Join(t.TempDir(), "mcp.wt"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	sess, err := st.CreateSession("mcp", "test")
	if err != nil {
		t.Fatal(err)
	}
	reqs := []struct {
		method string
		body   string
		resp   string
	}{
		{"POST", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","clientInfo":{"name":"t"}}}`, `{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-03-26"}}`},
		{"POST", `{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`, `{"jsonrpc":"2.0","id":2,"result":{"tools":[{"name":"get_weather"}]}}`},
		{"POST", `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_weather","arguments":{"city":"Shanghai"}}}`, `{"jsonrpc":"2.0","id":3,"result":{"content":[{"type":"text","text":"sunny"}]}}`},
		{"POST", `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"get_time","arguments":{"tz":"UTC"}}}`, `{"jsonrpc":"2.0","id":4,"result":{"content":[{"type":"text","text":"12:00"}]}}`},
	}
	for i, r := range reqs {
		reqHash, _ := st.PutBlobBytes([]byte(r.body))
		respHash, _ := st.PutBlobBytes([]byte(r.resp))
		ex := &model.Exchange{
			SessionID: sess.ID, Seq: i + 1, Method: r.method, Scheme: "http", Host: "mcp.local", Path: "/mcp",
			URL: "http://mcp.local/mcp", Protocol: model.ProtoHTTP, Status: 200,
			RequestHeaders: model.Headers{"Content-Type": {"application/json"}},
			ResponseHeaders: model.Headers{"Content-Type": {"application/json"}},
			RequestBodyHash: reqHash, ResponseBodyHash: respHash,
			RequestBodySize: int64(len(r.body)), ResponseBodySize: int64(len(r.resp)),
			RequestContentType: "application/json", ResponseContentType: "application/json",
			StartedAtNs: int64(1_700_000_000_000_000_000 + i*1_000_000), DurationNs: 1_000_000,
		}
		if err := st.CreateExchange(ex); err != nil {
			t.Fatal(err)
		}
	}
	a, err := AnalyzeAndSave(st, sess.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Endpoints) != 4 {
		t.Fatalf("expected 4 virtual MCP endpoints, got %d: %+v", len(a.Endpoints), a.Endpoints)
	}
	wantTemplates := map[string]bool{
		"/mcp#mcp:initialize": true, "/mcp#mcp:tools/list": true,
		"/mcp#mcp:tools/call:get_weather": true, "/mcp#mcp:tools/call:get_time": true,
	}
	for _, ep := range a.Endpoints {
		if ep.Protocol != model.ProtoMCP || !wantTemplates[ep.Template] {
			t.Fatalf("unexpected MCP endpoint: %+v", ep)
		}
		delete(wantTemplates, ep.Template)
	}
	if len(wantTemplates) != 0 {
		t.Fatalf("missing MCP templates: %v", wantTemplates)
	}
	// Lifecycle edges: initialize(1)->tools/list(2), tools/list(2)->call(3) and call(4).
	edges := map[string]bool{}
	for _, e := range a.Edges {
		edges[e.ID] = true
		if e.Transform == "" || e.Confidence <= 0 {
			t.Fatalf("invalid MCP edge: %+v", e)
		}
	}
	for _, id := range []string{"mcp-1-2", "mcp-2-3", "mcp-2-4"} {
		if !edges[id] {
			t.Fatalf("missing MCP causal edge %s; edges=%v", id, edges)
		}
	}
}
