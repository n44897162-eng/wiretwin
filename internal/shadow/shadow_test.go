package shadow

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func randID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func TestLiveShadowDiffMirrorsAsyncAndMasksNoise(t *testing.T) {
	var mu sync.Mutex
	primaryPosts, candidatePosts := 0, 0
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			mu.Lock()
			primaryPosts++
			mu.Unlock()
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Trace-Id", randID())
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "ord_1", "status": "pending", "price": 12.5,
			"meta": map[string]any{"request_id": randID(), "timestamp": time.Now().UTC().Format(time.RFC3339Nano)},
		})
	}))
	defer primary.Close()
	candidate := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			mu.Lock()
			candidatePosts++
			mu.Unlock()
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Trace-Id", randID())
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "ord_1", "status": "pending", "price": "12.5",
			"meta": map[string]any{"request_id": randID(), "timestamp": time.Now().UTC().Format(time.RFC3339Nano)},
		})
	}))
	defer candidate.Close()

	dir := t.TempDir()
	reportPath := filepath.Join(dir, "shadow.md")
	jsonPath := filepath.Join(dir, "shadow.json")
	p, err := New(Config{
		PrimaryURL: primary.URL, CandidateURL: candidate.URL, MirrorWrites: false,
		Timeout: 3 * time.Second, Workers: 2, QueueSize: 32, ReportPath: reportPath, JSONPath: jsonPath,
	})
	if err != nil {
		t.Fatalf("new shadow: %v", err)
	}
	proxy := httptest.NewServer(p.Handler())
	defer proxy.Close()

	// GET requests are mirrored and compared.
	for i := 0; i < 6; i++ {
		resp, err := http.Get(proxy.URL + "/api/v1/orders/ord_1")
		if err != nil {
			t.Fatalf("proxy GET: %v", err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 || !bytes.Contains(body, []byte(`"price":12.5`)) {
			t.Fatalf("unexpected primary response: %d %s", resp.StatusCode, body)
		}
	}
	// POST is forwarded to primary but not mirrored by default.
	resp, err := http.Post(proxy.URL+"/api/v1/orders", "application/json", strings.NewReader(`{"x":1}`))
	if err != nil {
		t.Fatalf("proxy POST: %v", err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	waitFor(t, func() bool { return p.Snapshot().Summary.Compared >= 6 }, 4*time.Second)
	time.Sleep(150 * time.Millisecond)

	snap := p.Snapshot()
	if snap.Summary.RequestsForwarded != 7 || snap.Summary.Mirrored != 6 || snap.Summary.SkippedUnsafe != 1 {
		t.Fatalf("unexpected counters: %+v", snap.Summary)
	}
	if snap.Summary.ActiveFindings == 0 || snap.Summary.Mismatches == 0 {
		t.Fatalf("expected active findings, got %+v", snap.Summary)
	}
	foundTypeDrift := false
	for _, f := range snap.Findings {
		if f.NoiseClassified {
			continue
		}
		if f.Category == "TYPE_DRIFT" && f.FieldPath == "$.price" {
			foundTypeDrift = true
		}
		if strings.Contains(f.FieldPath, "request_id") || strings.Contains(f.FieldPath, "timestamp") {
			t.Fatalf("dynamic noise field leaked as active finding: %+v", f)
		}
	}
	if !foundTypeDrift {
		t.Fatalf("expected TYPE_DRIFT $.price, findings=%+v", snap.Findings)
	}
	if snap.Summary.NoiseMasked == 0 {
		t.Fatalf("expected noise-masked differences, summary=%+v", snap.Summary)
	}
	mu.Lock()
	pp, cp := primaryPosts, candidatePosts
	mu.Unlock()
	if pp != 1 || cp != 0 {
		t.Fatalf("POST should only reach primary: primary=%d candidate=%d", pp, cp)
	}

	if err := p.WriteReports(); err != nil {
		t.Fatalf("write reports: %v", err)
	}
	md, err := os.ReadFile(reportPath)
	if err != nil || !strings.Contains(string(md), "TYPE_DRIFT") || !strings.Contains(string(md), "Live Shadow Diff Report") {
		t.Fatalf("report missing findings: %v\n%s", err, string(md))
	}
	var decoded Snapshot
	jb, _ := os.ReadFile(jsonPath)
	if err := json.Unmarshal(jb, &decoded); err != nil || decoded.Summary.ActiveFindings == 0 {
		t.Fatalf("json report invalid: %v %s", err, string(jb))
	}
	p.Close()
}

func TestLiveShadowMirrorWritesAndAdmin(t *testing.T) {
	var mu sync.Mutex
	var candidatePaths []string
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "path": r.URL.Path})
	}))
	defer primary.Close()
	candidate := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		candidatePaths = append(candidatePaths, r.Method+" "+r.URL.Path)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "path": r.URL.Path})
	}))
	defer candidate.Close()
	p, err := New(Config{PrimaryURL: primary.URL, CandidateURL: candidate.URL, MirrorWrites: true, Timeout: 2 * time.Second, Workers: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	proxy := httptest.NewServer(p.Handler())
	defer proxy.Close()
	resp, err := http.Post(proxy.URL+"/api/items/42", "application/json", strings.NewReader(`{"name":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	waitFor(t, func() bool { return p.Snapshot().Summary.Compared >= 1 }, 3*time.Second)
	mu.Lock()
	got := append([]string(nil), candidatePaths...)
	mu.Unlock()
	if len(got) != 1 || got[0] != "POST /api/items/42" {
		t.Fatalf("mirror writes not forwarded: %v", got)
	}
	snap := p.Snapshot()
	if len(snap.Endpoints) != 1 || snap.Endpoints[0].Template != "/api/items/{id}" {
		t.Fatalf("unexpected endpoint template: %+v", snap.Endpoints)
	}
	// Admin endpoint is available on loopback.
	adminResp, err := http.Get(proxy.URL + "/__wiretwin/shadow/health")
	if err != nil {
		t.Fatal(err)
	}
	var adminSnap Snapshot
	_ = json.NewDecoder(adminResp.Body).Decode(&adminSnap)
	adminResp.Body.Close()
	if adminResp.StatusCode != 200 || adminSnap.Summary.Compared != snap.Summary.Compared {
		t.Fatalf("admin health mismatch: %d %+v", adminResp.StatusCode, adminSnap.Summary)
	}
	reportResp, err := http.Get(proxy.URL + "/__wiretwin/shadow/report")
	if err != nil {
		t.Fatal(err)
	}
	reportBody, _ := io.ReadAll(reportResp.Body)
	reportResp.Body.Close()
	if !strings.Contains(string(reportBody), "## Summary") {
		t.Fatalf("admin report missing summary: %s", reportBody)
	}
}

func TestLiveShadowStatusAndSampling(t *testing.T) {
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		_, _ = fmt.Fprint(w, `{"status":"ok"}`)
	}))
	defer primary.Close()
	candidate := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(503)
		_, _ = fmt.Fprint(w, `{"status":"down"}`)
	}))
	defer candidate.Close()
	p, err := New(Config{PrimaryURL: primary.URL, CandidateURL: candidate.URL, SampleRate: 0.5, Timeout: 2 * time.Second, Workers: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	proxy := httptest.NewServer(p.Handler())
	defer proxy.Close()
	for i := 0; i < 10; i++ {
		resp, err := http.Get(proxy.URL + "/health")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
	waitFor(t, func() bool { return p.Snapshot().Summary.Compared >= 4 }, 4*time.Second)
	snap := p.Snapshot()
	if snap.Summary.Mirrored == 0 || snap.Summary.SkippedSampled == 0 {
		t.Fatalf("sampling not applied: %+v", snap.Summary)
	}
	foundStatus := false
	for _, f := range snap.Findings {
		if f.Category == "STATUS_CHANGE" && f.FieldPath == "status" {
			foundStatus = true
		}
	}
	if !foundStatus {
		t.Fatalf("expected STATUS_CHANGE finding, got %+v", snap.Findings)
	}
}

func waitFor(t *testing.T, cond func() bool, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("condition not met within %v", timeout)
}
