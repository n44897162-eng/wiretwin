package infer

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

func FuzzClusterPaths(f *testing.F) {
	seeds := []string{
		"/api/v1/orders/98213/items/44",
		"/api/v1/orders/98214/items/99",
		"/users/550e8400-e29b-41d4-a716-446655440000/profile",
		"/files/2026-01-02/report.pdf",
		"/webhooks/ord_12345/pay",
		"/graphql",
		"/",
		"",
		"/a/b/c/d/e/f/g/h",
		"/v2/中文/路径/123",
		"/api//double//slash",
		"/items/0xdeadbeef",
		"/auth/eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.sig",
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 4096 {
			raw = raw[:4096]
		}
		text := strings.ToValidUTF8(string(raw), "x")
		lines := strings.Split(text, "\n")
		if len(lines) > 12 {
			lines = lines[:12]
		}
		samples := make([]URLSample, 0, len(lines))
		paths := make([]string, 0, len(lines))
		methods := []string{"GET", "POST", "PUT", "DELETE", "PATCH"}
		for i, line := range lines {
			p := "/" + strings.TrimLeft(line, "/")
			if len(p) > 512 {
				p = p[:512]
			}
			samples = append(samples, URLSample{Method: methods[i%len(methods)], Path: p, Protocol: model.ProtoHTTP})
			paths = append(paths, p)
		}
		res := ClusterSamples(samples)
		for _, r := range res {
			if r.Template == "" || !strings.HasPrefix(r.Template, "/") {
				t.Fatalf("invalid template %q for path %q", r.Template, r.Key)
			}
		}
		got := ClusterPaths(paths)
		if len(got) != len(paths) {
			t.Fatalf("ClusterPaths returned %d results for %d paths", len(got), len(paths))
		}
		for _, tmpl := range got {
			if tmpl == "" || !strings.HasPrefix(tmpl, "/") {
				t.Fatalf("invalid ClusterPaths template %q", tmpl)
			}
		}
	})
}

func FuzzCausalExtraction(f *testing.F) {
	seeds := [][]byte{
		[]byte(`{"id":"ord_123","token":"eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwidXNlciI6ImFsaWNlIn0.sig","next":"/api/orders/ord_123"}`),
		[]byte(`{"session":"abc123","cookie":"sid=xyz","nested":{"items":[{"id":"item_9"}]}}`),
		[]byte(`{"data":"eyJpZCI6Im9yZF85OTkifQ=="}`),
		[]byte(`[1,2,3,{"key":"value"},true,null]`),
		[]byte(`not json at all`),
		[]byte(`{"deep":{"a":{"b":{"c":{"d":{"e":{"f":{"g":{"h":{"i":1}}}}}}}}}}`),
		[]byte(``),
		[]byte(`query Q($id: ID!) { order(id: $id) { id items { sku } } }`),
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 8192 {
			data = data[:8192]
		}
		var body []byte
		if json.Valid(data) {
			body = data
		} else {
			b, _ := json.Marshal(map[string]any{"id": string(data), "token": string(data), "data": string(data), "next": "/api/orders/" + string(data)})
			body = b
		}
		ex1 := &model.Exchange{
			ID: 1, Seq: 1, Method: "GET", Path: "/api/a", Template: "/api/a", Protocol: model.ProtoHTTP,
			ResponseHeaders: model.Headers{"Content-Type": {"application/json"}, "Set-Cookie": {"sid=" + string(data[:minInt(len(data), 64)]) + "; Path=/"}},
			RequestHeaders:  model.Headers{}, StartedAtNs: 1, SessionKey: "s1",
		}
		ex2 := &model.Exchange{
			ID: 2, Seq: 2, Method: "POST", Path: "/api/b/abc", Template: "/api/b/{id_1}", Protocol: model.ProtoHTTP,
			RequestHeaders: model.Headers{"Content-Type": {"application/json"}, "Cookie": {"sid=" + string(data[:minInt(len(data), 64)])}, "Authorization": {"Bearer " + string(data[:minInt(len(data), 64)])}},
			ResponseHeaders: model.Headers{"Content-Type": {"application/json"}}, StartedAtNs: 2, SessionKey: "s1",
		}
		reqBodies := map[int64][]byte{1: []byte(`{"id":"abc"}`), 2: body}
		respBodies := map[int64][]byte{1: body}
		templates := map[int64]string{1: "/api/a", 2: "/api/b/{id_1}"}
		edges := BuildCausalEdges([]*model.Exchange{ex1, ex2}, reqBodies, respBodies, templates)
		for _, e := range edges {
			if e.FromExchange == e.ToExchange {
				t.Fatalf("self edge: %+v", e)
			}
			if e.Confidence < 0 || e.Confidence > 1 {
				t.Fatalf("confidence out of range: %+v", e)
			}
		}
		_ = ParseGraphQL(string(data), "")
		_ = ParseGraphQL("query X { "+string(data), "")
		_ = ClassifyNoise([]*model.Exchange{ex1, ex2}, respBodies, nil)
	})
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
