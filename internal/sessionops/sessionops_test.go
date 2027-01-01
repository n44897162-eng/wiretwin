package sessionops

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

func openTestStore(t *testing.T, name string) *storage.Store {
	t.Helper()
	st, err := storage.Open(filepath.Join(t.TempDir(), name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func addExchange(t *testing.T, st *storage.Store, sessID, method, path, reqCT, respCT string, reqBody, respBody []byte, started time.Time, status int) *model.Exchange {
	t.Helper()
	reqHash, _ := st.PutBlobBytes(reqBody)
	respHash, _ := st.PutBlobBytes(respBody)
	ex := &model.Exchange{
		SessionID: sessID, Method: method, Scheme: "http", Host: "example.test", Path: path, URL: "http://example.test" + path,
		Protocol: model.ProtoHTTP, Status: status,
		RequestHeaders: model.Headers{"Content-Type": {reqCT}}, ResponseHeaders: model.Headers{"Content-Type": {respCT}},
		RequestBodyHash: reqHash, RequestBodySize: int64(len(reqBody)), RequestContentType: reqCT,
		ResponseBodyHash: respHash, ResponseBodySize: int64(len(respBody)), ResponseContentType: respCT,
		StartedAtNs: started.UnixNano(), DurationNs: int64(time.Millisecond), TTFTNs: int64(time.Millisecond),
		RequestPreview: string(reqBody), ResponsePreview: string(respBody), Meta: map[string]any{},
	}
	if err := st.CreateExchange(ex); err != nil {
		t.Fatal(err)
	}
	return ex
}

func TestSliceEndpointTimeAndCausalClosure(t *testing.T) {
	src := openTestStore(t, "src.wt")
	sess, err := src.CreateSession("orders", "test")
	if err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	e1 := addExchange(t, src, sess.ID, "POST", "/api/v1/orders", "application/json", "application/json", []byte(`{"item":"a"}`), []byte(`{"id":"ord_1"}`), base, 201)
	e2 := addExchange(t, src, sess.ID, "GET", "/api/v1/orders/ord_1", "application/json", "application/json", nil, []byte(`{"id":"ord_1","status":"NEW"}`), base.Add(time.Second), 200)
	e3 := addExchange(t, src, sess.ID, "GET", "/api/v1/products/prod_1", "application/json", "application/json", nil, []byte(`{"id":"prod_1"}`), base.Add(2*time.Second), 200)
	_ = e3
	// Save an analysis with a causal edge e1 -> e2 so selecting e2 with --with-causal pulls e1 too.
	if err := src.SaveAnalysis(&model.Analysis{
		SessionID: sess.ID, GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Endpoints: []model.EndpointInfo{
			{Key: "POST /api/v1/orders", Method: "POST", Template: "/api/v1/orders", Protocol: model.ProtoHTTP, Count: 1, ExchangeIDs: []int64{e1.ID}},
			{Key: "GET /api/v1/orders/{id}", Method: "GET", Template: "/api/v1/orders/{id}", Protocol: model.ProtoHTTP, Count: 1, ExchangeIDs: []int64{e2.ID}},
			{Key: "GET /api/v1/products/{id}", Method: "GET", Template: "/api/v1/products/{id}", Protocol: model.ProtoHTTP, Count: 1, ExchangeIDs: []int64{e3.ID}},
		},
		Edges: []model.CausalEdge{{ID: "edge1", FromExchange: e1.ID, ToExchange: e2.ID, FromTemplate: "/api/v1/orders", ToTemplate: "/api/v1/orders/{id}", Confidence: 1}},
	}); err != nil {
		t.Fatal(err)
	}
	dst := openTestStore(t, "slice.wt")
	sl, an, count, err := Slice(src, sess.ID, dst, SliceOptions{IDs: []int64{e2.ID}, WithCausal: true})
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 || sl == nil || an == nil {
		t.Fatalf("count=%d sess=%v analysis=%v", count, sl, an)
	}
	exs, _ := dst.ListExchanges(sl.ID)
	if len(exs) != 2 || exs[0].Path != "/api/v1/orders" || exs[1].Path != "/api/v1/orders/ord_1" {
		t.Fatalf("unexpected sliced exchanges: %+v", exs)
	}
	// Endpoint wildcard and time range.
	dst2 := openTestStore(t, "slice2.wt")
	to := base.Add(3 * time.Second)
	_, _, count, err = Slice(src, sess.ID, dst2, SliceOptions{Endpoints: []string{"*products*"}, From: &base, To: &to})
	if err != nil || count != 1 {
		t.Fatalf("endpoint slice count=%d err=%v", count, err)
	}
}

func TestSanitizeCustomRulesAndLeakAudit(t *testing.T) {
	src := openTestStore(t, "raw.wt")
	sess, err := src.CreateSession("leaky", "test")
	if err != nil {
		t.Fatal(err)
	}
	reqBody := []byte(`{"email":"alice@example.com","token":"eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.c2lnbmF0dXJlMTIz","order":"ORD-1234","card":4111111111111111}`)
	respBody := []byte(`{"api_key":"sk-1234567890abcdefghijklmnop","phone":"13812345678","order":"ORD-9999","email":"alice@example.com"}`)
	_ = addExchange(t, src, sess.ID, "POST", "/api/v1/orders", "application/json", "application/json", reqBody, respBody, time.Now(), 200)

	before, err := Audit(src, sess.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, typ := range []string{"jwt", "email", "api_key", "phone", "bank_card"} {
		if before.ByType[typ] == 0 {
			t.Fatalf("expected leak type %s in %+v", typ, before.ByType)
		}
	}
	for _, f := range before.Findings {
		if strings.Contains(f.Masked, "alice@example.com") || strings.Contains(f.Masked, "13812345678") {
			t.Fatalf("report leaked raw secret: %+v", f)
		}
	}

	dst := openTestStore(t, "sanitized.wt")
	rules := SanitizeRules{
		Regex:       []RegexRule{{Name: "order-id", Pattern: `ORD-\d+`}},
		JSONPath:    []JSONPathRule{{Path: "$.email"}},
		RedactLeaks: true,
		Replacement: "[REDACTED]",
	}
	outSess, report, err := Sanitize(src, sess.ID, dst, "clean", rules)
	if err != nil {
		t.Fatal(err)
	}
	if report.Before.Total == 0 || report.After.Total != 0 {
		t.Fatalf("audit before=%d after=%d byType=%v", report.Before.Total, report.After.Total, report.After.ByType)
	}
	outExs, _ := dst.ListExchanges(outSess.ID)
	if len(outExs) != 1 {
		t.Fatalf("out exchanges=%d", len(outExs))
	}
	out := outExs[0]
	reqB, _ := dst.GetBlob(out.RequestBodyHash)
	respB, _ := dst.GetBlob(out.ResponseBodyHash)
	all := string(reqB) + string(respB)
	for _, bad := range []string{"alice@example.com", "eyJhbGci", "sk-123456", "13812345678", "4111111111111111", "ORD-1234", "ORD-9999"} {
		if strings.Contains(all, bad) {
			t.Fatalf("sanitized body still contains %q: %s", bad, all)
		}
	}
	var parsed map[string]any
	if err := json.Unmarshal(reqB, &parsed); err != nil {
		t.Fatalf("sanitized request body invalid JSON: %v (%s)", err, reqB)
	}
	if parsed["email"] != "[REDACTED]" {
		t.Fatalf("jsonpath email=%v want [REDACTED]", parsed["email"])
	}
	if !strings.Contains(all, "[REDACTED]") {
		t.Fatalf("expected replacement marker in sanitized body: %s", all)
	}
}

func TestMergeChronologicalAndRulesFile(t *testing.T) {
	a := openTestStore(t, "a.wt")
	b := openTestStore(t, "b.wt")
	sa, _ := a.CreateSession("a", "test")
	sb, _ := b.CreateSession("b", "test")
	t0 := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	addExchange(t, a, sa.ID, "GET", "/a/1", "application/json", "application/json", nil, []byte(`{"n":1}`), t0, 200)
	addExchange(t, b, sb.ID, "GET", "/b/1", "application/json", "application/json", nil, []byte(`{"n":2}`), t0.Add(-time.Second), 200)
	addExchange(t, b, sb.ID, "GET", "/b/2", "application/json", "application/json", nil, []byte(`{"n":3}`), t0.Add(2*time.Second), 200)
	dst := openTestStore(t, "merged.wt")
	ms, an, count, err := Merge([]MergeInput{{Store: a}, {Store: b}}, dst, "merged")
	if err != nil || count != 3 || ms == nil || an == nil {
		t.Fatalf("merge count=%d err=%v", count, err)
	}
	exs, _ := dst.ListExchanges(ms.ID)
	if len(exs) != 3 || exs[0].Path != "/b/1" || exs[1].Path != "/a/1" || exs[2].Path != "/b/2" {
		t.Fatalf("merge order mismatch: %+v", exs)
	}
	rf, err := ParseRulesFile(writeTempFile(t, `
regex:
  - name: order
    pattern: 'ORD-\d+'
    replacement: 'ORD-***'
jsonpath:
  - path: '$.user.email'
    replacement: '***'
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(rf.Regex) != 1 || len(rf.JSONPath) != 1 || rf.Regex[0].Name != "order" || rf.JSONPath[0].Path != "$.user.email" {
		t.Fatalf("rules parse mismatch: %+v", rf)
	}
}
