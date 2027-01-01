package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
	"github.com/n44897162-eng/wiretwin/internal/trend"
)

func TestStudioLLMDetailAndMocksExport(t *testing.T) {
	f := newMainStudioFixture(t)
	studio, err := New(f.store, Options{SessionID: f.session.ID, NoReplay: true, MockFile: filepath.Join(t.TempDir(), "mocks.yaml")})
	if err != nil {
		t.Fatal(err)
	}
	hs := startStudio(t, studio)
	client := &http.Client{Timeout: 10 * time.Second}

	status, detail, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/exchanges/"+itoa64(f.exs["sse"].ID), nil)
	if status != 200 {
		t.Fatalf("exchange detail status=%d", status)
	}
	llm, ok := detail["llm"].(map[string]any)
	if !ok {
		t.Fatalf("llm detail missing: %v", detail)
	}
	if llm["provider"] != "openai" || llm["detected"] != true || !strings.Contains(str(llm["content"]), "你好，世界") {
		t.Fatalf("llm detail unexpected: %v", llm)
	}
	if outTok, ok := llm["output_tokens"].(float64); !ok || outTok < 0 {
		t.Fatalf("llm output tokens unexpected: %v", llm["output_tokens"])
	}

	rule := model.MockRule{ID: "m1", Method: "GET", Path: "/api/orders/{id}", Status: 209, Body: `{"mocked":true}`, Enabled: true}
	status, out := apiJSON(t, "PUT", hs.URL+"/api/mocks", map[string]any{"mocks": []model.MockRule{rule}})
	if status != 200 {
		t.Fatalf("PUT mocks status=%d %v", status, out)
	}
	resp, err := client.Get(hs.URL + "/api/mocks/export")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Content-Type"), "yaml") || !strings.Contains(string(raw), "/api/orders/{id}") || !strings.Contains(string(raw), "m1") {
		t.Fatalf("mocks export failed: %d %s", resp.StatusCode, raw)
	}
}

func TestStudioTrendsAPI(t *testing.T) {
	dir := t.TempDir()
	sessionPath := makeSessionFile(t, dir, "trend.wt", "Trend", []struct{ method, path, resp string }{
		{"GET", "/api/orders", `{"items":[]}`},
	})
	db := filepath.Join(dir, "trend.wtdb")
	ts, err := trend.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ts.Record(trend.Run{SessionID: "s1", HealthScore: 100, Regressions: 0}); err != nil {
		t.Fatal(err)
	}
	if _, err := ts.Record(trend.Run{SessionID: "s1", HealthScore: 0, Regressions: 5, Breaking: 5}); err != nil {
		t.Fatal(err)
	}
	_ = ts.Close()

	st, err := storage.Open(sessionPath)
	if err != nil {
		t.Fatal(err)
	}
	studio, err := New(st, Options{SessionPath: sessionPath, NoReplay: true, TrendDB: db})
	if err != nil {
		t.Fatal(err)
	}
	hs := httptest.NewServer(studio.Handler())
	t.Cleanup(func() {
		hs.Close()
		studio.Close()
		_ = st.Close()
	})
	client := &http.Client{Timeout: 10 * time.Second}
	status, out, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/trends?window=2", nil)
	if status != 200 || out["enabled"] != true {
		t.Fatalf("trends status=%d %v", status, out)
	}
	runs, _ := out["runs"].([]any)
	check, _ := out["check"].(map[string]any)
	if len(runs) != 2 || check["degraded"] != true || check["consecutive_degradations"].(float64) != 2 {
		t.Fatalf("trends payload unexpected: %v", out)
	}
	status, bad, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/trends?window=0", nil)
	if status != 400 {
		t.Fatalf("invalid trend window should be 400, got %d %v", status, bad)
	}
}

func TestStudioReplaySendAndReproExport(t *testing.T) {
	f := newMainStudioFixture(t)
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/orders/ord_1001":
			_, _ = io.WriteString(w, `{"id":"ord_1001","status":"pending","total":12.5}`)
		case "/api/orders/ord_1002":
			_, _ = io.WriteString(w, `{"id":"ord_1002","status":"pending","total":99.5}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer target.Close()
	studio, err := New(f.store, Options{SessionID: f.session.ID, NoReplay: true, TargetA: target.URL})
	if err != nil {
		t.Fatal(err)
	}
	hs := startStudio(t, studio)
	client := &http.Client{Timeout: 10 * time.Second}

	status, same, _ := doJSONRequest(t, client, "POST", hs.URL+"/api/replay/send", map[string]any{
		"exchange_id": f.exs["order"].ID, "method": "GET", "path": "/api/orders/ord_1001",
	})
	if status != 200 || same["live"].(map[string]any)["status"].(float64) != 200 || len(same["findings"].([]any)) != 0 {
		t.Fatalf("replay/send unchanged unexpected: %d %v", status, same)
	}
	if _, ok := same["side_by_side"].(map[string]any); !ok {
		t.Fatalf("replay/send side_by_side missing: %v", same)
	}
	status, edited, _ := doJSONRequest(t, client, "POST", hs.URL+"/api/replay/send", map[string]any{
		"exchange_id": f.exs["order"].ID, "method": "GET", "path": "/api/orders/ord_1002",
	})
	if status != 200 || len(edited["findings"].([]any)) == 0 {
		t.Fatalf("replay/send edited expected findings: %d %v", status, edited)
	}
	live := edited["live"].(map[string]any)
	if !strings.Contains(str(live["body"]), "ord_1002") {
		t.Fatalf("replay/send edited body unexpected: %v", live)
	}

	status, _, raw := doJSONRequest(t, client, "POST", hs.URL+"/api/export/repro", map[string]any{
		"ids": []int64{f.exs["order"].ID, f.exs["list"].ID}, "with_causal": true, "name": "unit-repro",
	})
	if status != 200 {
		t.Fatalf("export/repro status=%d", status)
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("repro zip invalid: %v", err)
	}
	names := map[string]bool{}
	var manifest map[string]any
	for _, f := range zr.File {
		names[f.Name] = true
		if f.Name == "manifest.json" {
			rc, _ := f.Open()
			b, _ := io.ReadAll(rc)
			rc.Close()
			_ = json.Unmarshal(b, &manifest)
		}
	}
	for _, want := range []string{"repro.wt", "README.md", "manifest.json", "findings.json"} {
		if !names[want] {
			t.Fatalf("repro zip missing %s: %v", want, names)
		}
	}
	if manifest["with_causal"] != true || manifest["exchange_count"].(float64) < 2 {
		t.Fatalf("repro manifest unexpected: %v", manifest)
	}
}

func TestStudioImportWTUpload(t *testing.T) {
	dir := t.TempDir()
	alpha := makeSessionFile(t, dir, "alpha.wt", "Alpha", []struct{ method, path, resp string }{
		{"GET", "/api/alpha", `{"service":"alpha"}`},
	})
	beta := makeSessionFile(t, dir, "beta.wt", "Beta", []struct{ method, path, resp string }{
		{"GET", "/api/beta", `{"service":"beta"}`},
		{"GET", "/api/beta/2", `{"service":"beta","n":2}`},
	})
	_, ts := openStudioHTTP(t, alpha, true)
	raw, err := os.ReadFile(beta)
	if err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("file", "uploaded-beta.wt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(raw); err != nil {
		t.Fatal(err)
	}
	_ = mw.Close()
	req, _ := http.NewRequest("POST", ts.URL+"/api/import/wt", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	respBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("import wt status=%d %s", resp.StatusCode, respBody)
	}
	var out map[string]any
	_ = json.Unmarshal(respBody, &out)
	if out["status"] != "imported" || out["session_path"] == "" {
		t.Fatalf("import wt response unexpected: %v", out)
	}
	if _, err := os.Stat(out["session_path"].(string)); err != nil {
		t.Fatalf("imported session path missing: %v", err)
	}
	_, sess := apiJSON(t, "GET", ts.URL+"/api/session", nil)
	if sess["session"].(map[string]any)["name"] != "Beta" {
		t.Fatalf("imported session not opened: %v", sess)
	}
	_, exs := apiJSON(t, "GET", ts.URL+"/api/exchanges?limit=20", nil)
	if items, _ := exs["items"].([]any); len(items) != 2 {
		t.Fatalf("imported session expected 2 exchanges, got %v", exs)
	}
}

func itoa64(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func TestStudioReplaySendRedirectAndBodyLimits(t *testing.T) {
	f := newMainStudioFixture(t)
	var redirectedHits atomic.Int64
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/orders/ord_1001":
			http.Redirect(w, r, "/redirected", http.StatusFound)
		case "/redirected":
			redirectedHits.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"redirected":true}`)
		case "/big":
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write(bytes.Repeat([]byte("x"), (8<<20)+1))
		case "/partial":
			w.Header().Set("Content-Type", "text/plain")
			w.Header().Set("Content-Length", "100")
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "short")
		default:
			http.NotFound(w, r)
		}
	}))
	defer target.Close()
	studio, err := New(f.store, Options{SessionID: f.session.ID, NoReplay: true, TargetA: target.URL})
	if err != nil {
		t.Fatal(err)
	}
	hs := startStudio(t, studio)
	client := &http.Client{Timeout: 20 * time.Second}

	status, redirect, _ := doJSONRequest(t, client, "POST", hs.URL+"/api/replay/send", map[string]any{
		"exchange_id": f.exs["order"].ID, "method": "GET", "path": "/api/orders/ord_1001",
	})
	if status != 200 {
		t.Fatalf("redirect replay status=%d body=%v", status, redirect)
	}
	live, _ := redirect["live"].(map[string]any)
	if live["status"].(float64) != http.StatusFound {
		t.Fatalf("replay/send followed redirect: live=%v", live)
	}
	if redirectedHits.Load() != 0 {
		t.Fatalf("replay/send followed redirect %d time(s)", redirectedHits.Load())
	}
	findings, _ := redirect["findings"].([]any)
	if len(findings) == 0 {
		t.Fatalf("expected status change finding for 200 -> 302, got %v", redirect)
	}
	if f := findings[0].(map[string]any); f["id"] != "replay_status" {
		t.Fatalf("unexpected first finding: %v", f)
	}

	status, big, _ := doJSONRequest(t, client, "POST", hs.URL+"/api/replay/send", map[string]any{
		"exchange_id": f.exs["order"].ID, "method": "GET", "path": "/big",
	})
	if status != http.StatusBadGateway || !strings.Contains(str(big["error"]), "exceeds 8MB limit") {
		t.Fatalf("oversized replay response should be explicit 502, got %d %v", status, big)
	}
	status, partial, _ := doJSONRequest(t, client, "POST", hs.URL+"/api/replay/send", map[string]any{
		"exchange_id": f.exs["order"].ID, "method": "GET", "path": "/partial",
	})
	if status != http.StatusBadGateway || !strings.Contains(str(partial["error"]), "read replay response") {
		t.Fatalf("truncated replay response should be explicit 502, got %d %v", status, partial)
	}
}
