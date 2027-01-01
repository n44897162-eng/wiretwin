package infer

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

type frameSpec struct {
	dir     string
	kind    string
	text    string
	offset  int64
}

type flowEx struct {
	method      string
	path        string
	query       string
	reqBody     string
	respBody    string
	reqHeaders  map[string]string
	respHeaders map[string]string
	protocol    string
	status      int
	contentType string
	reqCT       string
	frames      []frameSpec
}

type analyzedFlow struct {
	analysis *model.Analysis
	exs      []*model.Exchange
	bySeq    map[int]*model.Exchange
	tmpl     map[int64]string
}

func analyzeFlow(t *testing.T, name string, defs []flowEx) analyzedFlow {
	t.Helper()
	st, err := storage.Open(filepath.Join(t.TempDir(), name+".wt"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	sess, err := st.CreateSession(name, "unit")
	if err != nil {
		t.Fatal(err)
	}
	base := time.Now().UnixNano()
	for i, d := range defs {
		proto := d.protocol
		if proto == "" {
			proto = model.ProtoHTTP
		}
		status := d.status
		if status == 0 {
			status = 200
		}
		ct := d.contentType
		if ct == "" {
			ct = "application/json"
		}
		reqCT := d.reqCT
		if reqCT == "" && d.reqBody != "" {
			reqCT = "application/json"
		}
		ex := &model.Exchange{
			SessionID: sess.ID, Seq: i + 1, Method: d.method, Path: d.path, Query: d.query,
			URL: "http://example.test" + d.path, Protocol: proto, Status: status,
			RequestHeaders: model.Headers{}, ResponseHeaders: model.Headers{},
			RequestContentType: reqCT, ResponseContentType: ct,
			StartedAtNs: base + int64(i)*1_000_000, DurationNs: 2_000_000, TTFTNs: 500_000,
			SessionKey: fmt.Sprintf("sess-%d", i),
			Meta: map[string]any{},
		}
		for k, v := range d.reqHeaders {
			ex.RequestHeaders[k] = []string{v}
		}
		for k, v := range d.respHeaders {
			ex.ResponseHeaders[k] = []string{v}
		}
		if d.reqBody != "" {
			h, err := st.PutBlobBytes([]byte(d.reqBody))
			if err != nil {
				t.Fatal(err)
			}
			ex.RequestBodyHash = h
			ex.RequestBodySize = int64(len(d.reqBody))
		}
		if d.respBody != "" {
			h, err := st.PutBlobBytes([]byte(d.respBody))
			if err != nil {
				t.Fatal(err)
			}
			ex.ResponseBodyHash = h
			ex.ResponseBodySize = int64(len(d.respBody))
		}
		for _, fs := range d.frames {
			dir, kind := fs.dir, fs.kind
			if dir == "" {
				dir = model.DirS2C
			}
			if kind == "" {
				kind = model.FrameText
			}
			h := ""
			if fs.text != "" {
				hh, err := st.PutBlobBytes([]byte(fs.text))
				if err != nil {
					t.Fatal(err)
				}
				h = hh
			}
			ex.Frames = append(ex.Frames, model.Frame{Direction: dir, Kind: kind, OffsetUs: fs.offset, DataHash: h, DataSize: len(fs.text), Text: fs.text})
		}
		if err := st.CreateExchange(ex); err != nil {
			t.Fatalf("create exchange %d: %v", i+1, err)
		}
	}
	a, err := AnalyzeAndSave(st, sess.ID, nil)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	exs, _, _, err := LoadSessionData(st, sess.ID)
	if err != nil {
		t.Fatal(err)
	}
	bySeq := map[int]*model.Exchange{}
	for _, ex := range exs {
		bySeq[ex.Seq] = ex
	}
	return analyzedFlow{analysis: a, exs: exs, bySeq: bySeq, tmpl: AnalysisEndpointMap(a)}
}

func seqOf(af analyzedFlow, id int64) int {
	for seq, ex := range af.bySeq {
		if ex.ID == id {
			return seq
		}
	}
	return 0
}

type expectEdge struct {
	fromSeq    int
	toSeq      int
	fromPath   string
	toLocation string
	toPath     string
	sample     string
	transform  string
}

func checkEdges(t *testing.T, af analyzedFlow, expects []expectEdge) (int, int) {
	t.Helper()
	matched := 0
	for _, exp := range expects {
		from := af.bySeq[exp.fromSeq]
		to := af.bySeq[exp.toSeq]
		if from == nil || to == nil {
			t.Fatalf("bad expectation seqs %+v", exp)
		}
		found := false
		for _, e := range af.analysis.Edges {
			if e.FromExchange != from.ID || e.ToExchange != to.ID {
				continue
			}
			if exp.fromPath != "" && !strings.Contains(e.FromPath, exp.fromPath) {
				continue
			}
			if exp.toLocation != "" && e.ToLocation != exp.toLocation {
				continue
			}
			if exp.toPath != "" && !strings.Contains(e.ToPath, exp.toPath) {
				continue
			}
			if exp.sample != "" && e.SampleValue != exp.sample {
				continue
			}
			if exp.transform != "" && e.Transform != exp.transform {
				continue
			}
			found = true
			break
		}
		if found {
			matched++
		} else {
			t.Errorf("expected causal edge not found: from #%d(%s) %s -> #%d(%s) %s:%s sample=%q transform=%s",
				exp.fromSeq, from.Template, exp.fromPath, exp.toSeq, to.Template, exp.toLocation, exp.toPath, exp.sample, exp.transform)
			for _, e := range af.analysis.Edges {
				if e.ToExchange == to.ID {
					t.Logf("  target edge: #%d %s -> #%d %s:%s sample=%q transform=%s", seqOf(af, e.FromExchange), e.FromPath, seqOf(af, e.ToExchange), e.ToLocation, e.ToPath, e.SampleValue, e.Transform)
				}
			}
		}
	}
	// Noise values must never become causal values.
	noiseWords := []string{"request_id", "trace_id", "timestamp", "nonce", "etag", "x-request-id", "x-trace-id", "server_time"}
	for _, e := range af.analysis.Edges {
		lowFrom := strings.ToLower(e.FromPath)
		lowTo := strings.ToLower(e.ToPath)
		for _, nw := range noiseWords {
			if strings.Contains(lowFrom, nw) || strings.Contains(lowTo, nw) {
				t.Errorf("noise value leaked into causal edge: %s -> %s (sample=%s)", e.FromPath, e.ToPath, e.SampleValue)
			}
		}
	}
	return matched, len(expects)
}

func validateFSM(t *testing.T, fsm model.FSM) {
	t.Helper()
	states := map[string]bool{}
	for _, s := range fsm.States {
		if s.ID == "" || states[s.ID] {
			t.Fatalf("invalid/duplicate FSM state: %+v", s)
		}
		states[s.ID] = true
	}
	adj := map[string][]string{}
	for _, tr := range fsm.Transitions {
		if !states[tr.From] || !states[tr.To] {
			t.Fatalf("transition references unknown state: %+v", tr)
		}
		if tr.From == tr.To {
			t.Fatalf("self transition should be filtered as broken edge: %+v", tr)
		}
		if tr.Count <= 0 || len(tr.Mappings) == 0 {
			t.Fatalf("transition missing count/mappings: %+v", tr)
		}
		adj[tr.From] = append(adj[tr.From], tr.To)
	}
	cyclic := map[string]bool{}
	for _, cyc := range fsm.Cycles {
		if len(cyc) < 2 {
			t.Fatalf("invalid cycle: %+v", cyc)
		}
		for _, id := range cyc {
			if !states[id] {
				t.Fatalf("cycle references unknown state %q", id)
			}
			cyclic[id] = true
		}
	}
	if len(fsm.Guards) != len(fsm.Cycles) {
		t.Fatalf("guards=%d cycles=%d", len(fsm.Guards), len(fsm.Cycles))
	}
	for _, g := range fsm.Guards {
		if g.MaxIterations <= 0 || len(g.Cycle) < 2 {
			t.Fatalf("invalid guard: %+v", g)
		}
	}
	for _, tr := range fsm.Transitions {
		if cyclic[tr.From] && cyclic[tr.To] && (!tr.Guarded || tr.MaxIterations <= 0) {
			t.Fatalf("cycle transition must be guarded: %+v", tr)
		}
	}
	// Traversal must terminate when the FSM guard cap is respected on cyclic states.
	visited := map[string]int{}
	maxDepth := len(states)*34 + 8
	var walk func(id string, depth int)
	walk = func(id string, depth int) {
		if depth > maxDepth {
			t.Fatalf("FSM traversal exceeded bounded depth %d at %s", maxDepth, id)
		}
		visited[id]++
		if visited[id] > 33 {
			return
		}
		for _, nxt := range adj[id] {
			walk(nxt, depth+1)
		}
	}
	for id := range states {
		walk(id, 0)
	}
}

func endpointAccuracy(t *testing.T, af analyzedFlow, expected map[int]string) float64 {
	correct := 0
	total := 0
	for seq, want := range expected {
		ex := af.bySeq[seq]
		if ex == nil {
			continue
		}
		total++
		got := af.tmpl[ex.ID]
		if got == want {
			correct++
		} else {
			t.Logf("template mismatch seq %d: got %q want %q", seq, got, want)
		}
	}
	if total == 0 {
		return 1
	}
	return float64(correct) / float64(total)
}

func TestFlow1ConcurrentInterleavedOrders(t *testing.T) {
	uuid1, uuid2 := "11111111-2222-3333-4444-555555555555", "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	af := analyzeFlow(t, "flow-orders", []flowEx{
		{method: "POST", path: "/api/orders", status: 201, reqBody: `{"customer_id":"cust_1001","items":[{"sku":"sku_A"}]}`,
			respBody: `{"id":"ord_5001","customer_id":"cust_1001","status":"created","request_id":"` + uuid1 + `","created_at":"2026-01-01T00:00:00Z"}`,
			respHeaders: map[string]string{"Location": "/api/orders/ord_5001", "X-Request-Id": uuid1}},
		{method: "POST", path: "/api/orders", status: 201, reqBody: `{"customer_id":"cust_2002","items":[{"sku":"sku_B"}]}`,
			respBody: `{"id":"ord_6002","customer_id":"cust_2002","status":"created","request_id":"` + uuid2 + `","created_at":"2026-01-01T00:00:01Z"}`,
			respHeaders: map[string]string{"Location": "/api/orders/ord_6002", "X-Request-Id": uuid2}},
		{method: "GET", path: "/api/orders/ord_5001", respBody: `{"id":"ord_5001","customer_id":"cust_1001","status":"created"}`},
		{method: "GET", path: "/api/orders/ord_6002", respBody: `{"id":"ord_6002","customer_id":"cust_2002","status":"created"}`},
		{method: "POST", path: "/api/orders/ord_5001/pay", reqBody: `{"customer_id":"cust_1001","amount":99}`,
			respBody: `{"id":"ord_5001","status":"paid","paid_at":"2026-01-01T00:00:02Z"}`},
		{method: "POST", path: "/api/orders/ord_6002/pay", reqBody: `{"customer_id":"cust_2002","amount":50}`,
			respBody: `{"id":"ord_6002","status":"paid","paid_at":"2026-01-01T00:00:03Z"}`},
		{method: "GET", path: "/api/orders", query: "customer_id=cust_1001", respBody: `{"items":[{"id":"ord_5001"}],"next_cursor":"cur_abc123"}`},
		{method: "GET", path: "/api/orders", query: "customer_id=cust_2002", respBody: `{"items":[{"id":"ord_6002"}],"next_cursor":"cur_def456"}`},
	})
	expectedTmpl := map[int]string{1: "/api/orders", 2: "/api/orders", 3: "/api/orders/{id_1}", 4: "/api/orders/{id_1}", 5: "/api/orders/{id_1}/pay", 6: "/api/orders/{id_1}/pay", 7: "/api/orders", 8: "/api/orders"}
	matched, total := checkEdges(t, af, []expectEdge{
		{1, 3, "$.id", "path", "{id_1}", "ord_5001", ""},
		{2, 4, "$.id", "path", "{id_1}", "ord_6002", ""},
		{1, 5, "$.id", "path", "{id_1}", "ord_5001", ""},
		{1, 5, "$.customer_id", "body", "$.customer_id", "cust_1001", ""},
		{2, 6, "$.customer_id", "body", "$.customer_id", "cust_2002", ""},
		{1, 7, "$.customer_id", "query", "customer_id", "cust_1001", ""},
		{2, 8, "$.customer_id", "query", "customer_id", "cust_2002", ""},
	})
	acc := endpointAccuracy(t, af, expectedTmpl)
	overall := (acc*float64(len(expectedTmpl)) + float64(matched)) / float64(len(expectedTmpl)+total)
	t.Logf("Flow1 accuracy: endpoint=%.3f edges=%d/%d overall=%.3f", acc, matched, total, overall)
	if overall < 0.95 {
		t.Fatalf("Flow1 accuracy %.3f < 0.95", overall)
	}
	validateFSM(t, af.analysis.FSM)
	if len(af.analysis.FSM.Cycles) != 0 {
		t.Fatalf("unexpected cycles in orders flow: %+v", af.analysis.FSM.Cycles)
	}
	// Noise classifier should flag dynamic request_id / created_at / X-Request-Id.
	noisePaths := map[string]bool{}
	for _, nf := range af.analysis.Noise.Fields {
		noisePaths[nf.Path] = true
	}
	if !noisePaths["$.request_id"] || !noisePaths["$.created_at"] {
		t.Fatalf("noise fields missing: %+v", af.analysis.Noise.Fields)
	}
}

func makeJWT(t *testing.T, claims map[string]any) string {
	t.Helper()
	head := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	b, _ := json.Marshal(claims)
	return head + "." + base64.RawURLEncoding.EncodeToString(b) + ".sig_" + fmt.Sprint(len(claims))
}

func TestFlow2JWTRefreshLoop(t *testing.T) {
	a1 := makeJWT(t, map[string]any{"sub": "user_77", "role": "admin", "jti": "jti_1"})
	r2 := makeJWT(t, map[string]any{"sub": "user_77", "typ": "refresh", "jti": "jti_2"})
	a2 := makeJWT(t, map[string]any{"sub": "user_77", "role": "admin", "jti": "jti_3"})
	r4 := makeJWT(t, map[string]any{"sub": "user_77", "typ": "refresh", "jti": "jti_4"})
	a3 := makeJWT(t, map[string]any{"sub": "user_77", "role": "admin", "jti": "jti_5"})
	af := analyzeFlow(t, "flow-jwt", []flowEx{
		{method: "POST", path: "/api/auth/login", reqBody: `{"email":"alice@example.com","password":"pw"}`,
			respBody: `{"access_token":"` + a1 + `","refresh_token":"` + r2 + `","user":{"id":"user_77","name":"Alice"}}`},
		{method: "GET", path: "/api/profile", reqHeaders: map[string]string{"Authorization": "Bearer " + a1, "X-User-Id": "user_77"},
			respBody: `{"user_id":"user_77","next_refresh_token":"` + r2 + `","request_id":"22222222-3333-4444-5555-666666666666"}`},
		{method: "POST", path: "/api/auth/refresh", reqBody: `{"refresh_token":"` + r2 + `","user_id":"user_77"}`,
			respBody: `{"access_token":"` + a2 + `","refresh_token":"` + r4 + `"}`},
		{method: "GET", path: "/api/profile", reqHeaders: map[string]string{"Authorization": "Bearer " + a2, "X-User-Id": "user_77"},
			respBody: `{"user_id":"user_77","next_refresh_token":"` + r4 + `"}`},
		{method: "POST", path: "/api/auth/refresh", reqBody: `{"refresh_token":"` + r4 + `","user_id":"user_77"}`,
			respBody: `{"access_token":"` + a3 + `","refresh_token":"` + r2 + `"}`},
	})
	expectedTmpl := map[int]string{1: "/api/auth/login", 2: "/api/profile", 3: "/api/auth/refresh", 4: "/api/profile", 5: "/api/auth/refresh"}
	matched, total := checkEdges(t, af, []expectEdge{
		{1, 2, "access_token", "header", "Authorization", a1, ""},
		{1, 2, "sub", "header", "X-User-Id", "user_77", "jwt"},
		{2, 3, "next_refresh_token", "body", "$.refresh_token", r2, ""},
		{3, 4, "access_token", "header", "Authorization", a2, ""},
		{3, 4, "sub", "header", "X-User-Id", "user_77", "jwt"},
		{4, 5, "next_refresh_token", "body", "$.refresh_token", r4, ""},
	})
	acc := endpointAccuracy(t, af, expectedTmpl)
	overall := (acc*float64(len(expectedTmpl)) + float64(matched)) / float64(len(expectedTmpl)+total)
	t.Logf("Flow2 accuracy: endpoint=%.3f edges=%d/%d overall=%.3f", acc, matched, total, overall)
	if overall < 0.95 {
		t.Fatalf("Flow2 accuracy %.3f < 0.95", overall)
	}
	validateFSM(t, af.analysis.FSM)
	if len(af.analysis.FSM.Cycles) == 0 {
		t.Fatalf("expected refresh cycle in FSM, transitions=%+v", af.analysis.FSM.Transitions)
	}
	guarded := 0
	for _, tr := range af.analysis.FSM.Transitions {
		if tr.Guarded {
			guarded++
		}
	}
	if guarded == 0 {
		t.Fatal("cycle transitions must be guarded")
	}
}

func TestFlow3GraphQLMultiOperation(t *testing.T) {
	qUser := `query GetUser($id: ID!) { user(id: $id) { id name email } }`
	qOrders := `query GetOrders($userId: ID!) { orders(userId: $userId) { id total } }`
	mUpdate := `mutation UpdateOrder($id: ID!, $total: Float!) { updateOrder(id: $id, total: $total) { id total } }`
	gql := func(q, vars string) string {
		return fmt.Sprintf(`{"query":%q,"variables":%s}`, q, vars)
	}
	userHash := ParseGraphQL(qUser, "").Hash
	ordersHash := ParseGraphQL(qOrders, "").Hash
	updateHash := ParseGraphQL(mUpdate, "").Hash
	af := analyzeFlow(t, "flow-graphql", []flowEx{
		{method: "POST", path: "/graphql", reqBody: gql(qUser, `{"id":"user_500"}`),
			respBody: `{"data":{"user":{"id":"user_500","name":"Alice","email":"alice@example.com"}}}`},
		{method: "POST", path: "/graphql", reqBody: gql(qOrders, `{"userId":"user_500"}`),
			respBody: `{"data":{"orders":[{"id":"ord_9001","total":42}]}}`},
		{method: "POST", path: "/graphql", reqBody: gql(qUser, `{"id":"user_500"}`),
			respBody: `{"data":{"user":{"id":"user_500","name":"Alice","email":"alice@example.com"}}}`},
		{method: "POST", path: "/graphql", reqBody: gql(mUpdate, `{"id":"ord_9001","total":43}`),
			respBody: `{"data":{"updateOrder":{"id":"ord_9001","total":43}}}`},
		{method: "POST", path: "/graphql", reqBody: gql(qOrders, `{"userId":"user_500"}`),
			respBody: `{"data":{"orders":[{"id":"ord_9001","total":43}]}}`},
	})
	userTmpl := "/graphql#GetUser:" + userHash[:8]
	ordersTmpl := "/graphql#GetOrders:" + ordersHash[:8]
	updateTmpl := "/graphql#UpdateOrder:" + updateHash[:8]
	expectedTmpl := map[int]string{1: userTmpl, 2: ordersTmpl, 3: userTmpl, 4: updateTmpl, 5: ordersTmpl}
	matched, total := checkEdges(t, af, []expectEdge{
		{1, 2, "user.id", "body", "userId", "user_500", ""},
		{1, 3, "user.id", "body", "id", "user_500", ""},
		{2, 4, "orders[0].id", "body", "id", "ord_9001", ""},
	})
	acc := endpointAccuracy(t, af, expectedTmpl)
	overall := (acc*float64(len(expectedTmpl)) + float64(matched)) / float64(len(expectedTmpl)+total)
	t.Logf("Flow3 accuracy: endpoint=%.3f edges=%d/%d overall=%.3f (endpoints=%d)", acc, matched, total, overall, len(af.analysis.Endpoints))
	if overall < 0.95 {
		t.Fatalf("Flow3 accuracy %.3f < 0.95", overall)
	}
	if len(af.analysis.Endpoints) != 3 {
		t.Fatalf("expected 3 GraphQL operation endpoints, got %d: %+v", len(af.analysis.Endpoints), af.analysis.Endpoints)
	}
	for _, ep := range af.analysis.Endpoints {
		if ep.Protocol != model.ProtoGraphQL || ep.GraphQLHash == "" {
			t.Fatalf("GraphQL endpoint metadata missing: %+v", ep)
		}
	}
	validateFSM(t, af.analysis.FSM)
	// Same operation with different formatting should hash identically.
	alt := ParseGraphQL("query GetUser($id: ID!) {\n  user(id: $id) {\n    id\n    name\n    email\n  }\n}", "")
	if alt.Hash != userHash {
		t.Fatalf("GraphQL AST hash should ignore whitespace: %s vs %s", alt.Hash, userHash)
	}
}

func TestFlow4SSEGatewayAndFiles(t *testing.T) {
	sse := func(id, content string) string {
		ev1 := fmt.Sprintf(`data: {"id":%q,"model":"gpt-x","choices":[{"delta":{"role":"assistant"},"finish_reason":null}]}`, id)
		ev2 := fmt.Sprintf(`data: {"id":%q,"model":"gpt-x","choices":[{"delta":{"content":%q},"finish_reason":"stop"}]}`, id, content)
		return ev1 + "\n\n" + ev2 + "\n\ndata: [DONE]\n\n"
	}
	af := analyzeFlow(t, "flow-sse", []flowEx{
		{method: "POST", path: "/v1/chat/completions", protocol: model.ProtoSSE, contentType: "text/event-stream",
			reqBody: `{"model":"gpt-x","messages":[{"role":"user","content":"hello"}]}`, respBody: sse("chatcmpl-abc123", "hi there")},
		{method: "POST", path: "/v1/chat/completions", protocol: model.ProtoSSE, contentType: "text/event-stream",
			reqBody: `{"model":"gpt-x","messages":[{"role":"user","content":"again"}],"conversation_id":"chatcmpl-abc123"}`, respBody: sse("chatcmpl-def456", "second")},
		{method: "POST", path: "/v1/files", status: 201,
			reqBody: `{"purpose":"assistants","filename":"report.pdf"}`, respBody: `{"id":"file_7788","url":"https://cdn.example.test/files/file_7788","created":1798616000}`},
		{method: "GET", path: "/v1/files/file_7788", respBody: `{"id":"file_7788","status":"ready","conversation_id":"chatcmpl-abc123"}`},
	})
	expectedTmpl := map[int]string{1: "/v1/chat/completions", 2: "/v1/chat/completions", 3: "/v1/files", 4: "/v1/files/{id_1}"}
	matched, total := checkEdges(t, af, []expectEdge{
		{1, 2, "id", "body", "conversation_id", "chatcmpl-abc123", ""},
		{3, 4, "id", "path", "{id_1}", "file_7788", ""},
		{3, 4, "url", "path", "{id_1}", "file_7788", ""},
	})
	acc := endpointAccuracy(t, af, expectedTmpl)
	overall := (acc*float64(len(expectedTmpl)) + float64(matched)) / float64(len(expectedTmpl)+total)
	t.Logf("Flow4 accuracy: endpoint=%.3f edges=%d/%d overall=%.3f", acc, matched, total, overall)
	if overall < 0.95 {
		t.Fatalf("Flow4 accuracy %.3f < 0.95", overall)
	}
	validateFSM(t, af.analysis.FSM)
	if len(af.analysis.FSM.Cycles) != 0 {
		t.Fatalf("unexpected cycles in SSE flow: %+v", af.analysis.FSM.Cycles)
	}
}

func TestFlow5CookieBase64AndNoise(t *testing.T) {
	token := base64.StdEncoding.EncodeToString([]byte("token_1234567890"))
	uuid := "33333333-4444-5555-6666-777777777777"
	af := analyzeFlow(t, "flow-cookie", []flowEx{
		{method: "POST", path: "/api/login", reqBody: `{"username":"carol","password":"pw"}`,
			respBody:    `{"user":{"id":"usr_8888","profile":"https://cdn.example.test/avatars/usr_8888.png"},"token":"` + token + `"}`,
			respHeaders: map[string]string{"Set-Cookie": "sid=sess_9f8e7d6c5b4a; Path=/; HttpOnly", "ETag": `"` + uuid + `"`}},
		{method: "GET", path: "/api/me", reqHeaders: map[string]string{"Cookie": "sid=sess_9f8e7d6c5b4a"},
			respBody: `{"user_id":"usr_8888","session":"sess_9f8e7d6c5b4a","token":"` + token + `","profile":"https://cdn.example.test/avatars/usr_8888.png","request_id":"` + uuid + `","trace_id":"` + uuid + `","timestamp":1798616000123,"server_time":"2026-01-01T00:00:00Z"}`,
			respHeaders: map[string]string{"X-Request-Id": uuid, "X-Trace-Id": uuid, "Date": "Thu, 01 Jan 2026 00:00:00 GMT"}},
		{method: "POST", path: "/api/upload", reqHeaders: map[string]string{"Cookie": "sid=sess_9f8e7d6c5b4a", "X-Avatar": "https://cdn.example.test/avatars/usr_8888.png"},
			reqBody: `{"token":"` + token + `","user_id":"usr_8888"}`, respBody: `{"file_id":"file_9001","owner":"usr_8888"}`},
		{method: "GET", path: "/api/files/file_9001", reqHeaders: map[string]string{"Cookie": "sid=sess_9f8e7d6c5b4a"},
			respBody: `{"id":"file_9001","owner":"usr_8888","url":"https://cdn.example.test/files/file_9001"}`},
	})
	expectedTmpl := map[int]string{1: "/api/login", 2: "/api/me", 3: "/api/upload", 4: "/api/files/{id_1}"}
	var matched, total int
	matched, total = checkEdges(t, af, []expectEdge{
		{1, 2, "cookie:sid", "cookie", "sid", "sess_9f8e7d6c5b4a", "cookie"},
		{1, 3, "cookie:sid", "cookie", "sid", "sess_9f8e7d6c5b4a", "cookie"},
		{1, 3, "profile", "header", "X-Avatar", "https://cdn.example.test/avatars/usr_8888.png", ""},
		{1, 3, "user.id", "body", "user_id", "usr_8888", ""},
		{2, 3, "user_id", "body", "user_id", "usr_8888", ""},
		{2, 3, "token", "body", "token", token, ""},
		{3, 4, "file_id", "path", "{id_1}", "file_9001", ""},
	})
	acc := endpointAccuracy(t, af, expectedTmpl)
	overall := (acc*float64(len(expectedTmpl)) + float64(matched)) / float64(len(expectedTmpl)+total)
	t.Logf("Flow5 accuracy: endpoint=%.3f edges=%d/%d overall=%.3f", acc, matched, total, overall)
	if overall < 0.95 {
		t.Fatalf("Flow5 accuracy %.3f < 0.95", overall)
	}
	validateFSM(t, af.analysis.FSM)
	if len(af.analysis.FSM.Cycles) != 0 {
		t.Fatalf("unexpected cycles: %+v", af.analysis.FSM.Cycles)
	}
	// Noise fields and headers classified.
	fields := map[string]string{}
	for _, nf := range af.analysis.Noise.Fields {
		fields[nf.Path] = nf.Kind
	}
	for _, want := range []string{"$.request_id", "$.trace_id", "$.timestamp", "$.server_time"} {
		if fields[want] == "" {
			t.Errorf("expected noise field %s, got %+v", want, fields)
		}
	}
	headers := map[string]bool{}
	for _, h := range af.analysis.Noise.Headers {
		headers[strings.ToLower(h)] = true
	}
	for _, want := range []string{"x-request-id", "x-trace-id", "etag", "date"} {
		if !headers[want] {
			t.Errorf("expected noise header %s, got %+v", want, af.analysis.Noise.Headers)
		}
	}
}

func TestCausalStopwordsDecoupledAndConfigurable(t *testing.T) {
	ex1 := &model.Exchange{
		ID: 1, Seq: 1, Method: "POST", Path: "/api/events", Template: "/api/events", Protocol: model.ProtoHTTP,
		RequestHeaders:  model.Headers{},
		ResponseHeaders: model.Headers{"Content-Type": {"application/json"}, "Location": {"/api/products/prod_101"}},
		StartedAtNs:     1, SessionKey: "s1",
	}
	ex2 := &model.Exchange{
		ID: 2, Seq: 2, Method: "POST", Path: "/api/actions", Template: "/api/actions", Protocol: model.ProtoHTTP,
		RequestHeaders:  model.Headers{},
		ResponseHeaders: model.Headers{"Content-Type": {"application/json"}},
		StartedAtNs:     2, SessionKey: "s1",
	}
	respBodies := map[int64][]byte{
		1: []byte(`{"id":"prod_101","kind":"snapshot","state":"presence","op":"explode","greeting":"welcome","tag":"custom_tok_42"}`),
	}
	reqBodies := map[int64][]byte{
		2: []byte(`{"product_id":"prod_101","kind":"snapshot","state":"presence","op":"explode","greeting":"welcome","tag":"custom_tok_42"}`),
	}
	templates := map[int64]string{1: "/api/events", 2: "/api/actions"}

	edges := BuildCausalEdges([]*model.Exchange{ex1, ex2}, reqBodies, respBodies, templates)
	seen := map[string]bool{}
	for _, e := range edges {
		seen[e.SampleValue] = true
	}
	if !seen["prod_101"] || !seen["custom_tok_42"] {
		t.Fatalf("expected real identifier edges, got %+v", edges)
	}
	for _, plainWord := range []string{"snapshot", "presence", "explode", "welcome", "products"} {
		if seen[plainWord] {
			t.Errorf("plain domain word %q should not form a causal edge: %+v", plainWord, edges)
		}
	}

	// Custom ExtraStopwords should suppress caller-specified domain tokens.
	filtered := BuildCausalEdgesWithOptions([]*model.Exchange{ex1, ex2}, reqBodies, respBodies, templates, CausalOptions{
		ExtraStopwords: []string{"custom_tok_42"},
	})
	for _, e := range filtered {
		if e.SampleValue == "custom_tok_42" {
			t.Fatalf("expected ExtraStopwords to suppress custom_tok_42, got %+v", filtered)
		}
	}
}
