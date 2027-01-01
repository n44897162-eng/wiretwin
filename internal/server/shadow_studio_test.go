package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestStudioShadowWorkbenchLifecycleAndLoopbackGuard(t *testing.T) {
	fix := newStudioFixture(t, "shadow-test")
	studio, err := New(fix.store, Options{NoReplay: true})
	if err != nil {
		t.Fatal(err)
	}
	defer studio.Close()
	ts := httptest.NewServer(studio.Handler())
	defer ts.Close()

	// 1. Reject non-loopback listen.
	resp, err := http.Post(ts.URL+"/api/shadow/start", "application/json", strings.NewReader(`{"primary_url":"http://127.0.0.1:1","candidate_url":"http://127.0.0.1:2","listen":"0.0.0.0:0"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-loopback shadow listen, got %d", resp.StatusCode)
	}

	// 2. Start live shadow against mock v1/v2 targets.
	v1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"p1","price":12.5}`))
	}))
	defer v1.Close()
	v2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"p1","price":"12.5"}`))
	}))
	defer v2.Close()

	startBody, _ := json.Marshal(map[string]any{
		"primary_url":   v1.URL,
		"candidate_url": v2.URL,
		"listen":        "127.0.0.1:0",
		"mirror_writes": false,
		"sample_rate":   1.0,
		"max_inflight":  2,
		"max_queue":     16,
		"drop_policy":   "newest",
	})
	resp2, err := http.Post(ts.URL+"/api/shadow/start", "application/json", bytes.NewReader(startBody))
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("start shadow status=%d", resp2.StatusCode)
	}
	var started struct {
		Running bool   `json:"running"`
		URL     string `json:"url"`
	}
	if err := json.NewDecoder(resp2.Body).Decode(&started); err != nil || !started.Running || started.URL == "" {
		t.Fatalf("unexpected start payload: %+v err=%v", started, err)
	}

	// 3. Send live traffic through shadow URL.
	for i := 0; i < 3; i++ {
		r, err := http.Get(started.URL + "/api/v1/products/p1")
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
	}

	// Wait briefly for async candidate mirroring to finish.
	deadline := time.Now().Add(3 * time.Second)
	var activeFindings int
	for time.Now().Before(deadline) {
		sr, err := http.Get(ts.URL + "/api/shadow/status")
		if err != nil {
			t.Fatal(err)
		}
		var stPayload struct {
			Running  bool `json:"running"`
			Snapshot struct {
				Summary struct {
					Compared       int `json:"compared"`
					ActiveFindings int `json:"active_findings"`
				} `json:"summary"`
			} `json:"snapshot"`
		}
		_ = json.NewDecoder(sr.Body).Decode(&stPayload)
		sr.Body.Close()
		if stPayload.Snapshot.Summary.Compared >= 3 && stPayload.Snapshot.Summary.ActiveFindings >= 3 {
			activeFindings = stPayload.Snapshot.Summary.ActiveFindings
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	if activeFindings < 3 {
		t.Fatalf("expected >= 3 shadow active findings, got %d", activeFindings)
	}

	// 4. Stop shadow and verify snapshot & markdown report persist.
	stopResp, err := http.Post(ts.URL+"/api/shadow/stop", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	stopResp.Body.Close()
	if stopResp.StatusCode != http.StatusOK {
		t.Fatalf("stop shadow status=%d", stopResp.StatusCode)
	}

	mdResp, err := http.Get(ts.URL + "/api/shadow/report?format=md")
	if err != nil {
		t.Fatal(err)
	}
	defer mdResp.Body.Close()
	if mdResp.StatusCode != http.StatusOK || !strings.Contains(mdResp.Header.Get("Content-Type"), "text/markdown") {
		t.Fatalf("unexpected shadow md report response: %d %q", mdResp.StatusCode, mdResp.Header.Get("Content-Type"))
	}
}
