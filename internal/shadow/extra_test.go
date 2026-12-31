package shadow

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestShadowFindingIDsAndTextClassification(t *testing.T) {
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer primary.Close()
	candidate := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":false}`)
	}))
	defer candidate.Close()
	p, err := New(Config{
		PrimaryURL: primary.URL, CandidateURL: candidate.URL,
		Workers: 1, MaxInflight: 1, MaxQueue: 1, DropPolicy: "newest", Timeout: 3 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	proxy := httptest.NewServer(p.Handler())
	defer proxy.Close()
	resp, err := http.Get(proxy.URL + "/api/items/1")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	p.Close()
	snap := p.Snapshot()
	if len(snap.Findings) == 0 {
		t.Fatal("expected findings for differing candidate response")
	}
	for _, f := range snap.Findings {
		if !strings.HasPrefix(f.ID, "shadow-1-") {
			t.Fatalf("unexpected finding ID %q", f.ID)
		}
	}
	if isBinaryBytes([]byte("hello"), "") {
		t.Fatal("plain text with empty content-type should not be binary")
	}
	if !isBinaryBytes([]byte{0, 1, 2}, "application/octet-stream") {
		t.Fatal("octet-stream bytes should be binary")
	}
	if isTextLike([]byte{0xff, 0xfe}) {
		t.Fatal("invalid UTF-8 should not be text-like")
	}
}
