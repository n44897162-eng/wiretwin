package replay

import (
	"bytes"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/n44897162-eng/wiretwin/internal/chaos"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

func benchFixture(tb testing.TB) (*storage.Store, *model.Session) {
	tb.Helper()
	dir, err := os.MkdirTemp("", "wiretwin-bench-*")
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() { _ = os.RemoveAll(dir) })
	st, err := storage.Open(filepath.Join(dir, "bench.wt"))
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() { _ = st.Close() })
	sess, err := st.CreateSession("Benchmark Session", "bench")
	if err != nil {
		tb.Fatal(err)
	}
	seq := 0
	add := func(method, path string, status int, respBody, ct, proto string) {
		seq++
		hash, err := st.PutBlobBytes([]byte(respBody))
		if err != nil {
			tb.Fatal(err)
		}
		ex := &model.Exchange{
			SessionID: sess.ID, Seq: seq, Method: method, Scheme: "http", Host: "127.0.0.1",
			Path: path, URL: "http://127.0.0.1" + path, Protocol: proto, Status: status,
			RequestHeaders: model.Headers{}, ResponseHeaders: model.Headers{"Content-Type": {ct}},
			ResponseBodyHash: hash, ResponseBodySize: int64(len(respBody)), ResponseContentType: ct,
			StartedAtNs: 1_700_000_000_000_000_000, DurationNs: 2_000_000,
		}
		if err := st.CreateExchange(ex); err != nil {
			tb.Fatal(err)
		}
	}
	order := `{"id":"ord_1001","status":"pending","total":12.5,"currency":"CNY","items":[{"id":"item_1","sku":"SKU-1","qty":2,"price":5.0},{"id":"item_2","sku":"SKU-2","qty":1,"price":2.5}],"shipping":{"city":"Shanghai","zip":"200000","method":"express"},"request_id":"req-123456"}`
	add(http.MethodGet, "/api/orders/ord_1001", 200, order, "application/json", model.ProtoHTTP)
	sse := "data: {\"id\":\"chatcmpl-1\",\"object\":\"chat.completion.chunk\",\"model\":\"gpt-test\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"Hello \"},\"finish_reason\":null}]}\n\n" +
		"data: {\"id\":\"chatcmpl-1\",\"object\":\"chat.completion.chunk\",\"model\":\"gpt-test\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"streaming world\"},\"finish_reason\":null}]}\n\n" +
		"data: {\"id\":\"chatcmpl-1\",\"object\":\"chat.completion.chunk\",\"model\":\"gpt-test\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n" +
		"data: [DONE]\n\n"
	add(http.MethodPost, "/v1/chat/completions", 200, sse, "text/event-stream", model.ProtoSSE)
	return st, sess
}

type benchResponseWriter struct {
	header http.Header
	status int
	bytes  int
}

func newBenchResponseWriter() *benchResponseWriter {
	return &benchResponseWriter{header: make(http.Header, 8)}
}

func (w *benchResponseWriter) Header() http.Header { return w.header }
func (w *benchResponseWriter) WriteHeader(status int) { w.status = status }
func (w *benchResponseWriter) Write(p []byte) (int, error) {
	w.bytes += len(p)
	return len(p), nil
}
func (w *benchResponseWriter) Flush() {}
func (w *benchResponseWriter) reset() {
	clear(w.header)
	w.status = 0
	w.bytes = 0
}

func benchRequest(method, path string) *http.Request {
	return &http.Request{
		Method: method, URL: &url.URL{Path: path}, Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1,
		Header: make(http.Header), Host: "127.0.0.1", RemoteAddr: "127.0.0.1:50000", Body: http.NoBody,
	}
}

func BenchmarkReplayServerJSON(b *testing.B) {
	st, sess := benchFixture(b)
	srv, err := NewServer(st, sess.ID, chaos.DefaultConfig(42), false)
	if err != nil {
		b.Fatal(err)
	}
	h := srv.Handler()
	req := benchRequest(http.MethodGet, "/api/orders/ord_1001")
	w := newBenchResponseWriter()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.reset()
		h.ServeHTTP(w, req)
		if w.status != 200 {
			b.Fatalf("status %d", w.status)
		}
	}
}

func BenchmarkReplayServerSSE(b *testing.B) {
	st, sess := benchFixture(b)
	srv, err := NewServer(st, sess.ID, chaos.DefaultConfig(42), false)
	if err != nil {
		b.Fatal(err)
	}
	h := srv.Handler()
	w := newBenchResponseWriter()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.reset()
		req := benchRequest(http.MethodPost, "/v1/chat/completions")
		req.Body = http.NoBody
		h.ServeHTTP(w, req)
		if w.status != 200 {
			b.Fatalf("status %d", w.status)
		}
	}
}

func BenchmarkEngineGetRecorded(b *testing.B) {
	st, sess := benchFixture(b)
	eng, err := NewEngine(st, sess.ID, 42, false)
	if err != nil {
		b.Fatal(err)
	}
	req := benchRequest(http.MethodGet, "/api/orders/ord_1001")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp := eng.HandleRequest(req)
		if resp.Status != 200 {
			b.Fatalf("status %d", resp.Status)
		}
	}
}

var _ = bytes.NewReader
