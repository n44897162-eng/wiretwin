package storage

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

func TestStoreLifecycleAndIntegrity(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.wt")
	st, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	sess, err := st.CreateSession("orders", "proxy")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if sess.ID == "" || sess.Name != "orders" {
		t.Fatalf("unexpected session: %+v", sess)
	}
	body := []byte(`{"id":"ord_1","items":[1,2,3]}`)
	hash, err := st.PutBlobBytes(body)
	if err != nil {
		t.Fatalf("put blob: %v", err)
	}
	sum := sha256.Sum256(body)
	if hash != hex.EncodeToString(sum[:]) {
		t.Fatalf("blob hash mismatch: %s", hash)
	}
	if ok, _ := st.BlobExists(hash); !ok {
		t.Fatal("blob should exist")
	}
	if sz, err := st.BlobSize(hash); err != nil || sz != int64(len(body)) {
		t.Fatalf("blob size: %d %v", sz, err)
	}
	got, err := st.GetBlob(hash)
	if err != nil || !bytes.Equal(got, body) {
		t.Fatalf("get blob mismatch: %v", err)
	}
	prefix, err := st.ReadBlobPrefix(hash, 10)
	if err != nil || string(prefix) != `{"id":"ord` {
		t.Fatalf("prefix: %q %v", prefix, err)
	}

	ex := &model.Exchange{
		SessionID: sess.ID, Method: "POST", Path: "/api/orders", URL: "http://example.test/api/orders",
		Protocol: model.ProtoHTTP, Status: 201, RequestHeaders: model.Headers{"X-Test": {"1"}},
		ResponseHeaders: model.Headers{"Content-Type": {"application/json"}}, ResponseBodyHash: hash,
		ResponseBodySize: int64(len(body)), ResponseContentType: "application/json",
		DurationNs: 1_500_000, TTFTNs: 500_000,
		Frames: []model.Frame{{Direction: "s2c", Kind: "sse", DataSize: 10, Text: "data: hi\n\n"}},
	}
	if err := st.CreateExchange(ex); err != nil {
		t.Fatalf("create exchange: %v", err)
	}
	if ex.ID == 0 || ex.Seq != 1 {
		t.Fatalf("exchange id/seq: %+v", ex)
	}
	ex2 := &model.Exchange{SessionID: sess.ID, Method: "GET", Path: "/api/orders/ord_1", Protocol: model.ProtoHTTP, Status: 200}
	if err := st.CreateExchange(ex2); err != nil {
		t.Fatalf("create exchange 2: %v", err)
	}
	if ex2.Seq != 2 {
		t.Fatalf("expected seq 2, got %d", ex2.Seq)
	}
	list, err := st.ListExchanges(sess.ID)
	if err != nil || len(list) != 2 || list[0].FrameCount != 1 || list[0].ResponseHeaders["Content-Type"][0] != "application/json" {
		t.Fatalf("list exchanges: %+v err=%v", list, err)
	}
	full, err := st.GetExchange(ex.ID)
	if err != nil || len(full.Frames) != 1 || full.Frames[0].Text != "data: hi\n\n" || full.RequestHeaders["X-Test"][0] != "1" {
		t.Fatalf("get exchange: %+v err=%v", full, err)
	}
	if _, err := st.GetExchange(999999); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if n, _ := st.CountExchanges(sess.ID); n != 2 {
		t.Fatalf("count exchanges: %d", n)
	}

	analysis := &model.Analysis{
		SessionID: sess.ID, GeneratedAt: "2026-01-01T00:00:00Z",
		Endpoints: []model.EndpointInfo{{Key: "POST /api/orders", Method: "POST", Template: "/api/orders", Protocol: "http", Count: 1}},
		Edges:     []model.CausalEdge{{ID: "e1", FromExchange: 1, ToExchange: 2, FromPath: "$.id", ToPath: "path:id", Transform: "direct", Confidence: 1}},
		Stats:     model.AnalysisStats{ExchangeCount: 2, EndpointCount: 1, EdgeCount: 1},
	}
	if err := st.SaveAnalysis(analysis); err != nil {
		t.Fatalf("save analysis: %v", err)
	}
	gotA, err := st.GetAnalysis(sess.ID)
	if err != nil || gotA == nil || len(gotA.Endpoints) != 1 || len(gotA.Edges) != 1 {
		t.Fatalf("get analysis: %+v err=%v", gotA, err)
	}
	// Replacing analysis should not duplicate endpoints/edges.
	if err := st.SaveAnalysis(analysis); err != nil {
		t.Fatalf("re-save analysis: %v", err)
	}
	if err := st.UpsertNoiseRule(model.NoiseRule{SessionID: sess.ID, Path: "$.id", Action: model.RuleIgnore, Reason: "test", Source: "unit"}); err != nil {
		t.Fatalf("upsert rule: %v", err)
	}
	if err := st.UpsertNoiseRule(model.NoiseRule{SessionID: sess.ID, Path: "$.id", Action: model.RuleStrong, Reason: "override", Source: "unit"}); err != nil {
		t.Fatalf("upsert rule override: %v", err)
	}
	rules, err := st.ListNoiseRules(sess.ID)
	if err != nil || len(rules) != 1 || rules[0].Action != model.RuleStrong || rules[0].Reason != "override" {
		t.Fatalf("noise rules: %+v err=%v", rules, err)
	}
	if err := st.DeleteNoiseRule(sess.ID, "$.id"); err != nil {
		t.Fatalf("delete rule: %v", err)
	}
	rules, _ = st.ListNoiseRules(sess.ID)
	if len(rules) != 0 {
		t.Fatalf("expected rule deleted, got %+v", rules)
	}
	if err := st.UpsertNoiseRule(model.NoiseRule{SessionID: sess.ID, Path: "", Action: "bad"}); err == nil {
		t.Fatal("expected invalid rule error")
	}
	if err := st.Checkpoint(); err != nil {
		t.Fatalf("checkpoint: %v", err)
	}
	integrity, err := st.IntegrityCheck()
	if err != nil || integrity != "ok" {
		t.Fatalf("integrity: %q err=%v", integrity, err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	// Reopen and verify persistence + WAL recovery.
	st2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer st2.Close()
	latest, err := st2.LatestSession()
	if err != nil || latest.ID != sess.ID {
		t.Fatalf("latest session after reopen: %+v err=%v", latest, err)
	}
	got2, err := st2.GetBlob(hash)
	if err != nil || !bytes.Equal(got2, body) {
		t.Fatalf("blob after reopen mismatch: %v", err)
	}
	integrity, err = st2.IntegrityCheck()
	if err != nil || integrity != "ok" {
		t.Fatalf("integrity after reopen: %q err=%v", integrity, err)
	}
}

func TestBlobChunkingAndDedup(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "chunks.wt"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	data := bytes.Repeat([]byte("0123456789abcdef"), (BlobChunkSize*3)/16+77)
	h1, err := st.PutBlobBytes(data)
	if err != nil {
		t.Fatal(err)
	}
	h2, err := st.PutBlobBytes(data)
	if err != nil || h1 != h2 {
		t.Fatalf("dedup mismatch: %s %s %v", h1, h2, err)
	}
	var out bytes.Buffer
	if err := st.StreamBlob(h1, &out); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out.Bytes(), data) {
		t.Fatalf("streamed blob mismatch: %d vs %d", out.Len(), len(data))
	}
	if got, _ := st.GetBlob(""); got != nil {
		t.Fatalf("empty hash should return nil, got %d bytes", len(got))
	}
	if err := st.StreamBlob("missing", &out); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

// pseudoRandomReader yields deterministic incompressible bytes without allocating the full payload.
type pseudoRandomReader struct {
	remaining int64
	state     uint64
}

func (p *pseudoRandomReader) Read(b []byte) (int, error) {
	if p.remaining <= 0 {
		return 0, io.EOF
	}
	n := len(b)
	if int64(n) > p.remaining {
		n = int(p.remaining)
	}
	x := p.state
	for i := 0; i < n; i++ {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		b[i] = byte(x)
	}
	p.state = x
	p.remaining -= int64(n)
	return n, nil
}

func TestPutBlobReader100MBMemoryBounded(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping 100MB streaming memory test in -short")
	}
	st, err := Open(filepath.Join(t.TempDir(), "large.wt"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	const size = 100 << 20
	runtime.GC()
	var before runtime.MemStats
	runtime.ReadMemStats(&before)
	hash, n, err := st.PutBlobReader(&pseudoRandomReader{remaining: size, state: 0x9e3779b97f4a7c15})
	if err != nil {
		t.Fatalf("put large blob: %v", err)
	}
	if n != size {
		t.Fatalf("size = %d, want %d", n, size)
	}
	runtime.GC()
	var after runtime.MemStats
	runtime.ReadMemStats(&after)
	// HeapAlloc can be signed; compute growth conservatively.
	var growth int64
	if after.HeapAlloc > before.HeapAlloc {
		growth = int64(after.HeapAlloc - before.HeapAlloc)
	}
	const limit = 50 << 20
	t.Logf("100MB PutBlobReader heap delta after GC: %.2f MB (hash=%s)", float64(growth)/(1<<20), hash[:12])
	if growth > limit {
		t.Fatalf("heap growth %.2f MB exceeds 50 MB streaming limit", float64(growth)/(1<<20))
	}
	// Stream back out and verify SHA-256 without buffering the whole blob.
	pr, pw := io.Pipe()
	go func() {
		_ = st.StreamBlob(hash, pw)
		_ = pw.Close()
	}()
	h := sha256.New()
	if _, err := io.Copy(h, pr); err != nil {
		t.Fatalf("stream out: %v", err)
	}
	// Compute expected digest from the deterministic reader.
	exp := sha256.New()
	_, _ = io.Copy(exp, &pseudoRandomReader{remaining: size, state: 0x9e3779b97f4a7c15})
	if hex.EncodeToString(h.Sum(nil)) != hex.EncodeToString(exp.Sum(nil)) {
		t.Fatal("streamed back content digest mismatch")
	}
	if integrity, err := st.IntegrityCheck(); err != nil || integrity != "ok" {
		t.Fatalf("integrity: %q %v", integrity, err)
	}
}

func TestStoreCloseConcurrentWritesNoPanic(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "concurrent-close.wt"))
	if err != nil {
		t.Fatal(err)
	}
	sess, err := st.CreateSession("concurrent", "unit")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	ready := make(chan struct{})
	var readyOnce sync.Once
	for g := 0; g < 6; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 40; i++ {
				h, err := st.PutBlobBytes([]byte(`{"ok":true}`))
				if err != nil {
					if errors.Is(err, ErrClosed) {
						return
					}
					t.Errorf("PutBlobBytes unexpected error: %v", err)
					return
				}
				readyOnce.Do(func() { close(ready) })
				ex := &model.Exchange{
					SessionID: sess.ID, Method: "GET", Path: "/ping", Protocol: model.ProtoHTTP, Status: 200,
					ResponseBodyHash: h, ResponseBodySize: 11,
				}
				if err := st.CreateExchange(ex); err != nil {
					if errors.Is(err, ErrClosed) {
						return
					}
					t.Errorf("CreateExchange unexpected error: %v", err)
					return
				}
			}
		}(g)
	}
	<-ready
	// Close the store while writers are active; must not panic or hit SQLITE_BUSY.
	if err := st.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	wg.Wait()
	if _, err := st.PutBlobBytes([]byte("after")); !errors.Is(err, ErrClosed) {
		t.Fatalf("expected ErrClosed after Close, got %v", err)
	}
}
