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

func TestShadowIgnoresDateOnBothSides(t *testing.T) {
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Date", "Mon, 01 Jan 2024 00:00:00 GMT")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer primary.Close()
	candidate := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Date", "Tue, 02 Jan 2024 00:00:00 GMT")
		_, _ = io.WriteString(w, `{"ok":true}`)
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
	if snap.Summary.Compared == 0 {
		t.Fatalf("expected mirrored comparison, summary=%+v", snap.Summary)
	}
	if len(snap.Findings) != 0 || snap.Summary.NoiseMasked != 0 || snap.Summary.ActiveFindings != 0 {
		t.Fatalf("date header should be ignored on both sides, findings=%+v summary=%+v", snap.Findings, snap.Summary)
	}
}

func TestShadowPrimaryAllowsLongStreamingResponse(t *testing.T) {
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "data: first\n\n")
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		time.Sleep(250 * time.Millisecond)
		_, _ = io.WriteString(w, "data: second\n\n")
	}))
	defer primary.Close()
	candidate := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: first\n\ndata: second\n\n")
	}))
	defer candidate.Close()
	p, err := New(Config{
		PrimaryURL: primary.URL, CandidateURL: candidate.URL,
		Workers: 1, MaxInflight: 1, MaxQueue: 1, DropPolicy: "newest", Timeout: 120 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	proxy := httptest.NewServer(p.Handler())
	defer proxy.Close()
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(proxy.URL + "/stream")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatalf("primary stream read failed: %v", err)
	}
	if resp.StatusCode != 200 || !strings.Contains(string(body), "data: first") || !strings.Contains(string(body), "data: second") {
		t.Fatalf("primary streaming response was truncated: status=%d body=%q", resp.StatusCode, body)
	}
	p.Close()
}
