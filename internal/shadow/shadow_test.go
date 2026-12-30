package shadow

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestShadowBackpressureDropsAndIsolatesStalledCandidate(t *testing.T) {
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer primary.Close()
	release := make(chan struct{})
	candidate := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer candidate.Close()

	p, err := New(Config{
		PrimaryURL: primary.URL, CandidateURL: candidate.URL,
		Workers: 2, MaxInflight: 2, MaxQueue: 2, DropPolicy: "newest", Timeout: 3 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	proxy := httptest.NewServer(p.Handler())
	defer proxy.Close()

	client := &http.Client{Timeout: 2 * time.Second}
	var wg sync.WaitGroup
	var mu sync.Mutex
	var maxLatency time.Duration
	errs := 0
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			start := time.Now()
			resp, err := client.Get(fmt.Sprintf("%s/api/items/%d", proxy.URL, i))
			if err != nil {
				mu.Lock()
				errs++
				mu.Unlock()
				return
			}
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode != 200 {
				mu.Lock()
				errs++
				mu.Unlock()
			}
			lat := time.Since(start)
			mu.Lock()
			if lat > maxLatency {
				maxLatency = lat
			}
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	if errs != 0 {
		t.Fatalf("primary path errors=%d, want 0", errs)
	}
	if maxLatency > 500*time.Millisecond {
		t.Fatalf("primary latency %v indicates candidate stall leaked into main path", maxLatency)
	}
	close(release)
	p.Close()
	snap := p.Snapshot()
	if snap.Summary.RequestsForwarded != 16 {
		t.Fatalf("forwarded=%d want 16", snap.Summary.RequestsForwarded)
	}
	if snap.Summary.Dropped == 0 {
		t.Fatalf("expected backpressure drops with MaxInflight=2 MaxQueue=2, summary=%+v", snap.Summary)
	}
	if snap.Summary.Mirrored+snap.Summary.Dropped != 16 {
		t.Fatalf("mirrored+dropped=%d+%d != 16", snap.Summary.Mirrored, snap.Summary.Dropped)
	}
	if snap.Summary.MirrorErrors != 0 {
		t.Fatalf("mirror errors=%d want 0 after releasing candidate", snap.Summary.MirrorErrors)
	}
	if snap.MaxInflight != 2 || snap.MaxQueue != 2 || snap.DropPolicy != "newest" {
		t.Fatalf("snapshot limits=%d/%d/%s", snap.MaxInflight, snap.MaxQueue, snap.DropPolicy)
	}
	b, _ := json.Marshal(snap)
	if len(b) == 0 {
		t.Fatal("snapshot json empty")
	}
}

func TestShadowOldestDropPolicyAndInvalidPolicy(t *testing.T) {
	if _, err := New(Config{PrimaryURL: "http://127.0.0.1:1", CandidateURL: "http://127.0.0.1:2", DropPolicy: "bogus"}); err == nil {
		t.Fatal("expected invalid drop policy error")
	}
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer primary.Close()
	release := make(chan struct{})
	candidate := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer candidate.Close()
	p, err := New(Config{
		PrimaryURL: primary.URL, CandidateURL: candidate.URL,
		Workers: 1, MaxInflight: 1, MaxQueue: 1, DropPolicy: "oldest", Timeout: 3 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	proxy := httptest.NewServer(p.Handler())
	defer proxy.Close()
	client := &http.Client{Timeout: 2 * time.Second}
	for i := 0; i < 5; i++ {
		resp, err := client.Get(fmt.Sprintf("%s/api/items/%d", proxy.URL, i))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("status=%d", resp.StatusCode)
		}
	}
	close(release)
	p.Close()
	snap := p.Snapshot()
	if snap.Summary.Dropped == 0 {
		t.Fatalf("expected dropped > 0 for oldest policy, summary=%+v", snap.Summary)
	}
	if snap.Summary.Mirrored+snap.Summary.Dropped != 5 {
		t.Fatalf("mirrored+dropped=%d+%d != 5", snap.Summary.Mirrored, snap.Summary.Dropped)
	}
	if snap.Summary.MirrorErrors != 0 {
		t.Fatalf("mirror errors=%d", snap.Summary.MirrorErrors)
	}
}
