package diff

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

type diffFixture struct {
	store   *storage.Store
	session *model.Session
	ex      *model.Exchange
}

func newDiffFixture(t *testing.T, path, method, protocol, respCT string, respBody []byte, frames []model.Frame) *diffFixture {
	t.Helper()
	st, err := storage.Open(filepath.Join(t.TempDir(), "diff.wt"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	sess, err := st.CreateSession("diff-fixture", "test")
	if err != nil {
		t.Fatal(err)
	}
	reqHash, err := st.PutBlobBytes([]byte(`{"hello":"world"}`))
	if err != nil {
		t.Fatal(err)
	}
	var respHash string
	if len(respBody) > 0 {
		respHash, err = st.PutBlobBytes(respBody)
		if err != nil {
			t.Fatal(err)
		}
	}
	ex := &model.Exchange{
		SessionID: sess.ID, Seq: 1, Method: method, Scheme: "http", Host: "127.0.0.1",
		Path: path, URL: "http://127.0.0.1" + path, Protocol: protocol, Status: 200,
		RequestHeaders: model.Headers{"Content-Type": {"application/json"}},
		ResponseHeaders: model.Headers{"Content-Type": {respCT}},
		RequestBodyHash: reqHash, ResponseBodyHash: respHash,
		RequestBodySize: int64(len(`{"hello":"world"}`)), ResponseBodySize: int64(len(respBody)),
		RequestContentType: "application/json", ResponseContentType: respCT,
		StartedAtNs: 1_700_000_000_000_000_000, DurationNs: int64(2 * time.Millisecond),
		Frames: frames,
	}
	if protocol == model.ProtoWS {
		ex.Method = http.MethodGet
		ex.Status = http.StatusSwitchingProtocols
		ex.ResponseContentType = ""
	}
	if err := st.CreateExchange(ex); err != nil {
		t.Fatal(err)
	}
	return &diffFixture{store: st, session: sess, ex: ex}
}

func newJSONServer(t *testing.T, handler func(w http.ResponseWriter, r *http.Request)) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(handler))
	t.Cleanup(srv.Close)
	return srv
}

func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

func TestDiffHookHelper(t *testing.T) {
	mode, file := "", ""
	for i, a := range os.Args {
		if a == "--" {
			for _, kv := range os.Args[i+1:] {
				if strings.HasPrefix(kv, "mode=") {
					mode = strings.TrimPrefix(kv, "mode=")
				} else if strings.HasPrefix(kv, "file=") {
					file = strings.TrimPrefix(kv, "file=")
				}
			}
		}
	}
	if mode == "" {
		return
	}
	switch mode {
	case "fail":
		fmt.Fprintln(os.Stderr, "diff hook boom")
		os.Exit(5)
	case "record":
		f, err := os.OpenFile(file, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			os.Exit(6)
		}
		_, _ = fmt.Fprintf(f, "%s|%s|%s\n", os.Getenv("WIRETWIN_ROUND"), os.Getenv("WIRETWIN_TARGET_A"), os.Getenv("WIRETWIN_TARGET_B"))
		_ = f.Close()
		os.Exit(0)
	}
	os.Exit(2)
}

func diffHookCmd(mode, file string) string {
	if file == "" {
		return fmt.Sprintf("%q -test.run=TestDiffHookHelper -- mode=%s", os.Args[0], mode)
	}
	return fmt.Sprintf("%q -test.run=TestDiffHookHelper -- mode=%s file=%q", os.Args[0], mode, file)
}

func TestDiffHeadersAuthHooksSafeOnlyAndRoundHooks(t *testing.T) {
	st, err := storage.Open(filepath.Join(t.TempDir(), "diff-features.wt"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	sess, err := st.CreateSession("diff-features", "test")
	if err != nil {
		t.Fatal(err)
	}
	add := func(seq int, method, reqPath, respBody string) {
		t.Helper()
		reqHash, _ := st.PutBlobBytes([]byte(`{"title":"x"}`))
		respHash, _ := st.PutBlobBytes([]byte(respBody))
		ex := &model.Exchange{
			SessionID: sess.ID, Seq: seq, Method: method, Scheme: "http", Host: "127.0.0.1",
			Path: reqPath, URL: "http://127.0.0.1" + reqPath, Protocol: model.ProtoHTTP, Status: map[bool]int{true: 201, false: 200}[method == http.MethodPost],
			RequestHeaders:  model.Headers{"Content-Type": {"application/json"}, "X-Mode": {"old"}},
			ResponseHeaders: model.Headers{"Content-Type": {"application/json"}},
			RequestBodyHash: reqHash, ResponseBodyHash: respHash,
			RequestBodySize: int64(len(`{"title":"x"}`)), ResponseBodySize: int64(len(respBody)),
			RequestContentType: "application/json", ResponseContentType: "application/json",
			StartedAtNs: int64(seq) * 1_000_000, DurationNs: 1_000_000,
		}
		if err := st.CreateExchange(ex); err != nil {
			t.Fatal(err)
		}
	}
	add(1, http.MethodGet, "/api/items", `{"items":[]}`)
	add(2, http.MethodPost, "/api/items", `{"id":"item_1"}`)

	var hitsA, hitsB, postsA, postsB atomic.Int64
	mkTarget := func(hits, posts *atomic.Int64) *httptest.Server {
		return newJSONServer(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer fresh-token" || r.Header.Get("X-Mode") != "new" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = io.WriteString(w, `{"error":"bad_auth"}`)
				return
			}
			hits.Add(1)
			if r.Method == http.MethodPost {
				posts.Add(1)
				writeJSON(w, 201, `{"id":"item_1"}`)
				return
			}
			writeJSON(w, 200, `{"items":[]}`)
		})
	}
	srvA, srvB := mkTarget(&hitsA, &postsA), mkTarget(&hitsB, &postsB)
	headers := model.Headers{"Authorization": {"Bearer fresh-token"}, "X-Mode": {"new"}}
	beforeFile := filepath.Join(t.TempDir(), "before.log")
	afterFile := filepath.Join(t.TempDir(), "after.log")
	opts := Options{
		SessionID: sess.ID, TargetA: srvA.URL, TargetB: srvB.URL, Rounds: 2, Rules: nil,
		ExtraHeaders: headers,
		BeforeRound:  diffHookCmd("record", beforeFile),
		AfterRound:   diffHookCmd("record", afterFile),
	}
	res, err := Run(st, sess.ID, opts)
	if err != nil {
		t.Fatalf("Run headers/hooks: %v", err)
	}
	if res.Summary.Regressions != 0 || res.Summary.ExitCode != 0 {
		t.Fatalf("unexpected regressions with overridden headers: %+v", res.Summary)
	}
	if hitsA.Load() != 4 || hitsB.Load() != 4 || postsA.Load() != 2 || postsB.Load() != 2 {
		t.Fatalf("target hits wrong: A=%d/%d B=%d/%d", hitsA.Load(), postsA.Load(), hitsB.Load(), postsB.Load())
	}
	for _, tc := range []struct {
		name string
		file string
	}{{"before", beforeFile}, {"after", afterFile}} {
		b, err := os.ReadFile(tc.file)
		if err != nil {
			t.Fatalf("%s hook log: %v", tc.name, err)
		}
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		if len(lines) != 2 || !strings.HasPrefix(lines[0], "1|"+srvA.URL+"|"+srvB.URL) || !strings.HasPrefix(lines[1], "2|"+srvA.URL+"|"+srvB.URL) {
			t.Fatalf("%s hook lines: %q", tc.name, string(b))
		}
	}

	// Safe-only skips POST; allow-path whitelists it.
	hitsA.Store(0)
	hitsB.Store(0)
	postsA.Store(0)
	postsB.Store(0)
	res, err = Run(st, sess.ID, Options{
		SessionID: sess.ID, TargetA: srvA.URL, TargetB: srvB.URL, Rounds: 1, ExtraHeaders: headers, SafeOnly: true,
	})
	if err != nil {
		t.Fatalf("Run safe-only: %v", err)
	}
	if !res.SafeOnly || res.SkippedUnsafe != 1 || len(res.Comparisons) != 1 || res.Summary.ExitCode != 0 {
		t.Fatalf("safe-only result: safe=%v skipped=%d comparisons=%d exit=%d", res.SafeOnly, res.SkippedUnsafe, len(res.Comparisons), res.Summary.ExitCode)
	}
	if hitsA.Load() != 1 || hitsB.Load() != 1 || postsA.Load() != 0 || postsB.Load() != 0 {
		t.Fatalf("safe-only target hits: A=%d/%d B=%d/%d", hitsA.Load(), postsA.Load(), hitsB.Load(), postsB.Load())
	}
	res, err = Run(st, sess.ID, Options{
		SessionID: sess.ID, TargetA: srvA.URL, TargetB: srvB.URL, Rounds: 1, ExtraHeaders: headers, SafeOnly: true,
		AllowPaths: []string{"POST /api/items"},
	})
	if err != nil {
		t.Fatalf("Run safe-only allow-path: %v", err)
	}
	if res.SkippedUnsafe != 0 || len(res.Comparisons) != 2 || postsA.Load() != 1 || postsB.Load() != 1 {
		t.Fatalf("safe-only allow-path result: skipped=%d comparisons=%d postsA=%d postsB=%d", res.SkippedUnsafe, len(res.Comparisons), postsA.Load(), postsB.Load())
	}

	// Hook failures surface as errors and stop the run.
	if _, err := Run(st, sess.ID, Options{
		SessionID: sess.ID, TargetA: srvA.URL, TargetB: srvB.URL, Rounds: 1, ExtraHeaders: headers,
		BeforeRound: diffHookCmd("fail", ""),
	}); err == nil || !strings.Contains(err.Error(), "before-round hook") || !strings.Contains(err.Error(), "diff hook boom") {
		t.Fatalf("expected before-round hook error, got %v", err)
	}
	if _, err := Run(st, sess.ID, Options{
		SessionID: sess.ID, TargetA: srvA.URL, TargetB: srvB.URL, Rounds: 1, ExtraHeaders: headers,
		AfterRound: diffHookCmd("fail", ""),
	}); err == nil || !strings.Contains(err.Error(), "after-round hook") {
		t.Fatalf("expected after-round hook error, got %v", err)
	}
}

func TestPercentileAndMannWhitneyU(t *testing.T) {
	if got := Percentile(nil, 50); got != 0 {
		t.Fatalf("empty percentile = %v", got)
	}
	vals := []float64{1, 2, 3, 4}
	if got := Percentile(vals, 50); math.Abs(got-2.5) > 1e-9 {
		t.Fatalf("p50 = %v", got)
	}
	if got := Percentile(vals, 0); got != 1 || Percentile(vals, 100) != 4 {
		t.Fatalf("p0/p100 = %v/%v", Percentile(vals, 0), Percentile(vals, 100))
	}
	if got := Percentile(vals, 95); math.Abs(got-3.85) > 1e-9 {
		t.Fatalf("p95 = %v", got)
	}
	a := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	b := []float64{31, 32, 33, 34, 35, 36, 37, 38, 39, 40}
	u, p := MannWhitneyU(a, b)
	if u != 0 {
		t.Fatalf("separated U = %v", u)
	}
	if p >= 0.001 {
		t.Fatalf("separated p = %v, want < 0.001", p)
	}
	if _, pSame := MannWhitneyU(a, a); pSame < 0.9 {
		t.Fatalf("identical samples should not be significant: p=%v", pSame)
	}
	if _, pEmpty := MannWhitneyU(nil, b); pEmpty != 1 {
		t.Fatalf("empty sample p = %v", pEmpty)
	}
	// Reversed groups must be equally significant (two-sided).
	u2, p2 := MannWhitneyU(b, a)
	if u2 != 0 || p2 >= 0.001 {
		t.Fatalf("reversed U=%v p=%v", u2, p2)
	}
	// Same multiset in a different order must be identical (ties + overlap).
	c := []float64{2, 1, 4, 3, 6, 5, 8, 7, 10, 9}
	if _, pShift := MannWhitneyU(a, c); pShift < 0.9 {
		t.Fatalf("overlapping/permuted samples unexpectedly significant: p=%v", pShift)
	}
}

func TestRecomputeNoiseRulesAndHealth(t *testing.T) {
	res := &Result{
		SessionID: "s1", SessionName: "demo", Rounds: 10,
		Comparisons: []Comparison{{ExchangeID: 7, ExchangeSeq: 1, Method: "GET", Path: "/x"}},
		NoiseFields: []model.NoiseField{{Path: "$.request_id", Key: "request_id", Kind: "volatile-key", Reason: "volatile key name", Source: "auto"}},
		AllFindings: []Finding{
			{ID: "f1", ExchangeID: 7, ExchangeSeq: 1, Category: CatValueChange, Path: "$.request_id", Message: "value changed", A: "a", B: "b", Breaking: true, NoiseClassified: true},
			{ID: "f2", ExchangeID: 7, ExchangeSeq: 1, Category: CatTypeDrift, Path: "$.price", Message: "type drift", A: 1, B: "1", Breaking: true},
			{ID: "f3", ExchangeSeq: 0, Category: CatLatency, Path: "latency:p95:GET /x", Message: "P95 latency increased", A: 1.0, B: 40.0, Latency: true, Source: "latency"},
		},
	}
	Recompute(res, nil)
	if len(res.Findings) != 2 || len(res.Masked) != 1 {
		t.Fatalf("active=%d masked=%d", len(res.Findings), len(res.Masked))
	}
	if res.Masked[0].Path != "$.request_id" || res.Masked[0].Badge != "[NOISE MASKED]" {
		t.Fatalf("unexpected masked finding: %+v", res.Masked[0])
	}
	if res.Summary.Regressions != 2 || res.Summary.TypeDrifts != 1 || res.Summary.LatencyRegressions != 1 || res.Summary.NoiseMasked != 1 {
		t.Fatalf("unexpected summary: %+v", res.Summary)
	}
	if res.Summary.ExitCode != 1 || res.Summary.HealthScore != 82 {
		t.Fatalf("health=%d exit=%d (want 82/1)", res.Summary.HealthScore, res.Summary.ExitCode)
	}
	if len(res.Comparisons[0].Findings) != 1 || len(res.Comparisons[0].NoisePaths) != 1 || res.Comparisons[0].NoisePaths[0] != "$.request_id" {
		t.Fatalf("comparison findings/noise paths not refreshed: %+v", res.Comparisons[0])
	}

	// Ignore rule masks the type drift; strong rule unmasks the auto-classified noise field.
	Recompute(res, []model.NoiseRule{
		{Path: "$.price", Action: model.RuleIgnore, Reason: "pricing feed"},
		{Path: "$.request_id", Action: model.RuleStrong, Reason: "must match"},
	})
	if len(res.Findings) != 2 || len(res.Masked) != 1 {
		t.Fatalf("after rules active=%d masked=%d", len(res.Findings), len(res.Masked))
	}
	byPath := map[string]Finding{}
	for _, f := range res.Findings {
		byPath[f.Path] = f
	}
	if _, ok := byPath["$.request_id"]; !ok {
		t.Fatalf("strong rule did not force request_id active: %+v", res.Findings)
	}
	if _, ok := byPath["$.price"]; ok {
		t.Fatalf("ignore rule did not mask price: %+v", res.Findings)
	}
	if res.Masked[0].Path != "$.price" || res.Masked[0].Badge != "[NOISE MASKED]" {
		t.Fatalf("masked price missing: %+v", res.Masked)
	}
	// Ignore latency and strong noise -> only request_id active.
	Recompute(res, []model.NoiseRule{
		{Path: "latency:*", Action: model.RuleIgnore},
		{Path: "$.price", Action: model.RuleIgnore},
		{Path: "$.request_id", Action: model.RuleStrong},
	})
	if len(res.Findings) != 1 || res.Findings[0].Path != "$.request_id" {
		t.Fatalf("expected only request_id active: %+v", res.Findings)
	}
	// Empty rules restore auto behavior and latency active again.
	Recompute(res, nil)
	if len(res.Findings) != 2 || len(res.Masked) != 1 || len(res.Rules) != 0 {
		t.Fatalf("auto restore failed: active=%d masked=%d rules=%d", len(res.Findings), len(res.Masked), len(res.Rules))
	}
	for _, f := range res.Findings {
		if f.Path == "latency:p95:GET /x" && f.Badge != "[LATENCY ↑]" && f.Badge != "[LATENCY INCREASE]" {
			// badgeFor determines the exact label; just ensure it is non-empty and latency is active.
			if f.Badge == "" {
				t.Fatalf("empty latency badge: %+v", f)
			}
		}
	}
	// A clean result must produce exit code 0 and health 100.
	clean := &Result{Comparisons: []Comparison{{ExchangeID: 1, ExchangeSeq: 1}}}
	Recompute(clean, nil)
	if clean.Summary.ExitCode != 0 || clean.Summary.HealthScore != 100 || clean.Summary.Regressions != 0 {
		t.Fatalf("clean summary: %+v", clean.Summary)
	}
}

func TestRulesParsingAndDiscovery(t *testing.T) {
	yamlList := "- path: $.timestamp\n  action: mask\n  reason: time\n- path: $.price\n  action: STRONG\n"
	rules, err := ParseRules([]byte(yamlList))
	if err != nil {
		t.Fatalf("ParseRules: %v", err)
	}
	if len(rules) != 2 || rules[0].Action != model.RuleIgnore || rules[1].Action != model.RuleStrong || rules[1].Path != "$.price" {
		t.Fatalf("unexpected parsed rules: %+v", rules)
	}
	wrapped, err := ParseRules([]byte("rules:\n  - path: header:x-trace-id\n    action: ignore\n"))
	if err != nil || len(wrapped) != 1 || wrapped[0].Action != model.RuleIgnore {
		t.Fatalf("wrapped rules: %+v err=%v", wrapped, err)
	}
	if empty, err := ParseRules([]byte("   \n")); err != nil || len(empty) != 0 {
		t.Fatalf("empty rules: %+v err=%v", empty, err)
	}
	for _, bad := range []string{"- path: ''\n  action: ignore\n", "- path: $.x\n  action: delete\n", "rules: [broken\n"} {
		if _, err := ParseRules([]byte(bad)); err == nil {
			t.Errorf("expected parse error for %q", bad)
		}
	}
	rendered, err := RulesToYAML(rules)
	if err != nil {
		t.Fatal(err)
	}
	roundTrip, err := ParseRules([]byte(rendered))
	if err != nil || len(roundTrip) != 2 || roundTrip[1].Action != model.RuleStrong {
		t.Fatalf("roundtrip: %+v err=%v yaml=%s", roundTrip, err, rendered)
	}
	emptyYAML, err := RulesToYAML(nil)
	if err != nil || !strings.Contains(emptyYAML, "rules: []") {
		t.Fatalf("empty yaml: %q err=%v", emptyYAML, err)
	}

	dir := t.TempDir()
	explicit := filepath.Join(dir, "explicit.yaml")
	if err := os.WriteFile(explicit, []byte(yamlList), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := DiscoverRules(explicit, "")
	if err != nil || len(got) != 2 {
		t.Fatalf("explicit rules: %+v err=%v", got, err)
	}
	if _, err := DiscoverRules(filepath.Join(dir, "missing.yaml"), ""); err == nil {
		t.Fatal("missing explicit rules file should error")
	}
	t.Chdir(dir)
	if err := os.WriteFile(filepath.Join(dir, ".wiretwin-rules.yaml"), []byte(yamlList), 0o600); err != nil {
		t.Fatal(err)
	}
	discovered, err := DiscoverRules("", "")
	if err != nil || len(discovered) != 2 {
		t.Fatalf("discovered rules: %+v err=%v", discovered, err)
	}
	if none, err := DiscoverRules("", ""); err != nil {
		t.Fatalf("second discover: %v", err)
	} else if len(none) != 2 {
		t.Fatalf("unexpected rules: %+v", none)
	}
	_ = os.Remove(filepath.Join(dir, ".wiretwin-rules.yaml"))
	if none, err := DiscoverRules("", ""); err != nil || len(none) != 0 {
		t.Fatalf("expected no discovered rules: %+v err=%v", none, err)
	}
}

func TestValidateTargetAndOptions(t *testing.T) {
	for _, raw := range []string{"http://127.0.0.1:8080", "https://example.com/base", "http://localhost"} {
		if _, err := ValidateTarget(raw); err != nil {
			t.Errorf("ValidateTarget(%q): %v", raw, err)
		}
	}
	for _, raw := range []string{"", "ftp://example.com", "http://", "://bad", "example.com"} {
		if _, err := ValidateTarget(raw); err == nil {
			t.Errorf("ValidateTarget(%q) should fail", raw)
		}
	}
	opts, err := normalizeOptions(Options{TargetA: "http://127.0.0.1:1", TargetB: "http://127.0.0.1:2"})
	if err != nil {
		t.Fatal(err)
	}
	if opts.Rounds != 10 || opts.LatencyThresholdMs != 20 || opts.TTFTThresholdMs != 20 || opts.Epsilon != 1e-9 || opts.Timeout != 15*time.Second {
		t.Fatalf("defaults not applied: %+v", opts)
	}
	if _, err := normalizeOptions(Options{TargetA: "bad", TargetB: "http://127.0.0.1:2"}); err == nil {
		t.Fatal("invalid TargetA should error")
	}
	if _, err := normalizeOptions(Options{TargetA: "http://127.0.0.1:1", TargetB: "bad"}); err == nil {
		t.Fatal("invalid TargetB should error")
	}
}

func TestSelfComparisonDynamicNoiseZeroFalsePositives(t *testing.T) {
	baseline := `{"request_id":"baseline","timestamp":1700000000000,"orders":[{"id":"o1","total":10.5,"status":"paid"},{"id":"o2","total":20,"status":"open"}],"count":2}`
	fx := newDiffFixture(t, "/api/orders", http.MethodGet, model.ProtoHTTP, "application/json", []byte(baseline), nil)
	var counter int64
	srv := newJSONServer(t, func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt64(&counter, 1)
		w.Header().Set("X-Request-Id", fmt.Sprintf("req-%d", n))
		w.Header().Set("ETag", fmt.Sprintf(`"etag-%d"`, n))
		body := fmt.Sprintf(`{"request_id":"req-%d","timestamp":%d,"orders":[{"id":"o1","total":10.5,"status":"paid"},{"id":"o2","total":20,"status":"open"}],"count":2}`, n, 1_700_000_000_000+n)
		writeJSON(w, 200, body)
	})
	res, err := Run(fx.store, fx.session.ID, Options{TargetA: srv.URL, TargetB: srv.URL, Rounds: 10})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(res.Findings) != 0 || res.Summary.Regressions != 0 {
		t.Fatalf("self-comparison false positives: findings=%+v summary=%+v", res.Findings, res.Summary)
	}
	if res.Summary.ExitCode != 0 || res.Summary.HealthScore != 100 {
		t.Fatalf("clean self-comparison exit=%d health=%d", res.Summary.ExitCode, res.Summary.HealthScore)
	}
	if res.Summary.NoiseMasked < 2 {
		t.Fatalf("expected dynamic fields to be masked as noise, masked=%d (%+v)", res.Summary.NoiseMasked, res.Masked)
	}
	maskedPaths := map[string]bool{}
	for _, f := range res.Masked {
		maskedPaths[f.Path] = true
		if f.Badge != "[NOISE MASKED]" {
			t.Fatalf("masked finding badge=%q", f.Badge)
		}
	}
	for _, p := range []string{"$.request_id", "$.timestamp"} {
		if !maskedPaths[p] {
			t.Errorf("expected %s to be classified and masked; masked=%v", p, maskedPaths)
		}
	}
	if len(res.Comparisons) != 1 || res.Comparisons[0].AStatus != 200 || res.Comparisons[0].BStatus != 200 {
		t.Fatalf("unexpected comparisons: %+v", res.Comparisons)
	}
	md := RenderMarkdown(res)
	if !strings.Contains(md, "No active regressions detected") || !strings.Contains(md, "Noise-Masked Differences") {
		t.Fatalf("markdown report missing clean sections:\n%s", md)
	}
	if !strings.Contains(md, "[NOISE MASKED]") {
		t.Fatalf("markdown report should list masked noise:\n%s", md)
	}
}

func TestJSONNestedRegressionsAndArrayOrder(t *testing.T) {
	baseline := `{"request_id":"base","timestamp":1700000000000,"items":[{"id":"a","name":"Alpha","price":12.5,"meta":{"stock":5}},{"id":"b","name":"Beta","price":20,"meta":{"stock":8,"warehouse":"east"}}],"tags":["alpha","beta","gamma"],"count":2}`
	fx := newDiffFixture(t, "/api/orders", http.MethodGet, model.ProtoHTTP, "application/json", []byte(baseline), nil)
	var seq int64
	srvA := newJSONServer(t, func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt64(&seq, 1)
		body := fmt.Sprintf(`{"request_id":"a-%d","timestamp":%d,"items":[{"id":"a","name":"Alpha","price":12.5,"meta":{"stock":5}},{"id":"b","name":"Beta","price":20,"meta":{"stock":8,"warehouse":"east"}}],"tags":["alpha","beta","gamma"],"count":2}`, n, 1_700_000_000_000+n)
		writeJSON(w, 200, body)
	})
	srvB := newJSONServer(t, func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt64(&seq, 1)
		// Nested type drift: items[a].price becomes string; missing field items[b].meta.stock;
		// keyed items array is reordered (must NOT be reported); unkeyed tags array reordered (must be reported).
		body := fmt.Sprintf(`{"request_id":"b-%d","timestamp":%d,"items":[{"id":"b","name":"Beta","price":20,"meta":{"warehouse":"east"}},{"id":"a","name":"Alpha","price":"12.5","meta":{"stock":5}}],"tags":["gamma","alpha","beta"],"count":2}`, n, 1_700_000_000_000+n)
		writeJSON(w, 200, body)
	})
	res, err := Run(fx.store, fx.session.ID, Options{TargetA: srvA.URL, TargetB: srvB.URL, Rounds: 4, LatencyThresholdMs: 50})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	byPath := map[string]Finding{}
	for _, f := range res.Findings {
		byPath[f.Path] = f
	}
	checks := map[string]string{
		"$.items[id=a].price":      CatTypeDrift,
		"$.items[id=b].meta.stock": CatSchemaBreak,
		"$.tags[0]":                CatValueChange,
		"$.tags[1]":                CatValueChange,
		"$.tags[2]":                CatValueChange,
	}
	for path, cat := range checks {
		f, ok := byPath[path]
		if !ok {
			t.Errorf("missing finding at %s; got paths %v", path, keysOfFindings(res.Findings))
			continue
		}
		if f.Category != cat {
			t.Errorf("finding at %s category=%s want %s", path, f.Category, cat)
		}
		if f.Badge == "" || f.ID == "" || !f.Breaking {
			t.Errorf("finding at %s incomplete: %+v", path, f)
		}
	}
	if len(res.Findings) != len(checks) {
		t.Errorf("unexpected extra active findings: %v", keysOfFindings(res.Findings))
	}
	if res.Summary.TypeDrifts != 1 || res.Summary.SchemaBreaks != 1 || res.Summary.ValueChanges != 3 || res.Summary.ExitCode != 1 {
		t.Fatalf("unexpected summary: %+v", res.Summary)
	}
	if len(res.Masked) < 2 {
		t.Fatalf("expected request_id/timestamp masked, got %d", len(res.Masked))
	}
	if res.Summary.HealthScore >= 100 || res.Summary.HealthScore <= 0 {
		t.Fatalf("unexpected health score: %d", res.Summary.HealthScore)
	}
	// Every comparison should be linked to its findings.
	if len(res.Comparisons) != 1 || len(res.Comparisons[0].Findings) != len(checks) {
		t.Fatalf("comparison findings not linked: %+v", res.Comparisons)
	}
	// Verify the active-finding JSON export round trips.
	jsonBytes, err := RenderJSON(res)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(jsonBytes, &decoded); err != nil {
		t.Fatalf("RenderJSON invalid: %v", err)
	}
	if decoded["summary"].(map[string]any)["exit_code"].(float64) != 1 {
		t.Fatalf("json summary exit_code mismatch")
	}
}

func keysOfFindings(fs []Finding) []string {
	out := make([]string, 0, len(fs))
	for _, f := range fs {
		out = append(out, f.Category+"@"+f.Path)
	}
	return out
}

func TestLatencyTailRegression(t *testing.T) {
	baseline := `{"request_id":"base","timestamp":1700000000000,"ok":true}`
	fx := newDiffFixture(t, "/api/orders", http.MethodGet, model.ProtoHTTP, "application/json", []byte(baseline), nil)
	var seq int64
	fast := newJSONServer(t, func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt64(&seq, 1)
		writeJSON(w, 200, fmt.Sprintf(`{"request_id":"fast-%d","timestamp":%d,"ok":true}`, n, 1_700_000_000_000+n))
	})
	slow := newJSONServer(t, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(30 * time.Millisecond)
		n := atomic.AddInt64(&seq, 1)
		writeJSON(w, 200, fmt.Sprintf(`{"request_id":"slow-%d","timestamp":%d,"ok":true}`, n, 1_700_000_000_000+n))
	})
	res, err := Run(fx.store, fx.session.ID, Options{TargetA: fast.URL, TargetB: slow.URL, Rounds: 10, LatencyThresholdMs: 20})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	latFindings := []Finding{}
	for _, f := range res.Findings {
		if f.Category == CatLatency {
			latFindings = append(latFindings, f)
		} else {
			t.Errorf("unexpected active finding: %s %s", f.Category, f.Path)
		}
	}
	if len(latFindings) != 1 {
		t.Fatalf("expected exactly one latency finding, got %d: %+v", len(latFindings), res.Findings)
	}
	f := latFindings[0]
	if !f.Latency || f.Source != "latency" || f.Breaking {
		t.Fatalf("latency finding flags wrong: %+v", f)
	}
	aVal, aOK := f.A.(float64)
	bVal, bOK := f.B.(float64)
	if !aOK || !bOK || bVal <= aVal || bVal-aVal < 20 {
		t.Fatalf("latency finding delta too small: A=%v B=%v", f.A, f.B)
	}
	if !strings.Contains(f.Message, "P95 latency increased") || !strings.Contains(f.Message, "p=") {
		t.Fatalf("latency message: %s", f.Message)
	}
	if res.Summary.LatencyRegressions != 1 || res.Summary.ExitCode != 1 || res.Summary.HealthScore != 92 {
		t.Fatalf("latency summary: %+v", res.Summary)
	}
	if len(res.Latency) != 1 {
		t.Fatalf("expected one latency stat, got %+v", res.Latency)
	}
	stat := res.Latency[0]
	if !stat.Significant || stat.P >= 0.05 || stat.DeltaP95 < 20 || stat.NA != 10 || stat.NB != 10 || stat.Kind != "latency" {
		t.Fatalf("latency stat unexpected: %+v", stat)
	}
	if stat.FindingID != f.ID {
		t.Fatalf("stat finding id %q != finding id %q", stat.FindingID, f.ID)
	}
	// Applying an ignore rule to the latency finding must clear the regression and exit code.
	Recompute(res, []model.NoiseRule{{Path: "latency:*", Action: model.RuleIgnore}})
	if res.Summary.Regressions != 0 || res.Summary.ExitCode != 0 || res.Summary.LatencyRegressions != 0 || res.Summary.HealthScore != 100 {
		t.Fatalf("ignored latency should clear regression: %+v", res.Summary)
	}
}

func sseBody(parts ...string) []byte {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString("data: ")
		b.WriteString(p)
		b.WriteString("\n\n")
	}
	return []byte(b.String())
}

func TestSSESemanticRecombineAndRegressions(t *testing.T) {
	recorded := sseBody(
		`{"id":"chatcmpl-1","object":"chat.completion.chunk","model":"gpt-test","choices":[{"index":0,"delta":{"role":"assistant","content":"Hello world"},"finish_reason":"stop"}]}`,
		`[DONE]`,
	)
	fx := newDiffFixture(t, "/v1/chat/completions", http.MethodPost, model.ProtoSSE, "text/event-stream", recorded, nil)
	chunkA := sseBody(
		`{"id":"chatcmpl-1","object":"chat.completion.chunk","model":"gpt-test","choices":[{"index":0,"delta":{"role":"assistant","content":"Hel"},"finish_reason":null}]}`,
		`{"id":"chatcmpl-1","object":"chat.completion.chunk","model":"gpt-test","choices":[{"index":0,"delta":{"content":"lo world"},"finish_reason":"stop"}]}`,
		`[DONE]`,
	)
	// Same logical text, different chunk boundary, same metadata: must be zero regressions.
	chunkB := sseBody(
		`{"id":"chatcmpl-1","object":"chat.completion.chunk","model":"gpt-test","choices":[{"index":0,"delta":{"role":"assistant","content":"Hello "},"finish_reason":null}]}`,
		`{"id":"chatcmpl-1","object":"chat.completion.chunk","model":"gpt-test","choices":[{"index":0,"delta":{"content":"world"},"finish_reason":"stop"}]}`,
		`[DONE]`,
	)
	serveSSE := func(body []byte) *httptest.Server {
		return newJSONServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(200)
			_, _ = w.Write(body)
		})
	}
	srvA, srvB := serveSSE(chunkA), serveSSE(chunkB)
	resSame, err := Run(fx.store, fx.session.ID, Options{TargetA: srvA.URL, TargetB: srvB.URL, Rounds: 4, LatencyThresholdMs: 100})
	if err != nil {
		t.Fatalf("Run same: %v", err)
	}
	if len(resSame.Findings) != 0 {
		t.Fatalf("SSE recombined identical text produced findings: %+v", resSame.Findings)
	}
	if resSame.Summary.ExitCode != 0 || resSame.Summary.HealthScore != 100 {
		t.Fatalf("SSE same summary: %+v", resSame.Summary)
	}
	comp := resSame.Comparisons[0]
	if !comp.HasStream || !comp.StreamDoneA || !comp.StreamDoneB || comp.AText != "Hello world" || comp.BText != "Hello world" {
		t.Fatalf("SSE comparison summary wrong: %+v", comp)
	}
	// Direct unit check of SSELogical.
	content, done, events := SSELogical(chunkA)
	if content != "Hello world" || !done || events != 3 {
		t.Fatalf("SSELogical = %q done=%v events=%d", content, done, events)
	}

	// Server B: semantic text replacement, missing [DONE], invalid UTF-8 at chunk boundary.
	badB := sseBody(
		`{"id":"chatcmpl-1","object":"chat.completion.chunk","model":"gpt-test","choices":[{"index":0,"delta":{"role":"assistant","content":"Hello brave world"},"finish_reason":"stop"}]}`,
		"{\"id\":\"chatcmpl-1\",\"object\":\"chat.completion.chunk\",\"model\":\"gpt-test\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"\xff\"},\"finish_reason\":null}]}",
	)
	srvBad := serveSSE(badB)
	resBad, err := Run(fx.store, fx.session.ID, Options{TargetA: srvA.URL, TargetB: srvBad.URL, Rounds: 4, LatencyThresholdMs: 100})
	if err != nil {
		t.Fatalf("Run bad: %v", err)
	}
	got := map[string]string{}
	for _, f := range resBad.Findings {
		got[f.Path] = f.Category
	}
	want := map[string]string{
		"$.content":    CatValueChange,
		"stream:done":  CatSchemaBreak,
		"stream:utf8":  CatEncoding,
	}
	for path, cat := range want {
		if got[path] != cat {
			t.Errorf("SSE finding at %s = %q, want %q (all=%v)", path, got[path], cat, keysOfFindings(resBad.Findings))
		}
	}
	if len(resBad.Findings) != len(want) {
		t.Errorf("unexpected extra SSE findings: %v", keysOfFindings(resBad.Findings))
	}
	if resBad.Summary.EncodingCorruptions != 1 || resBad.Summary.SchemaBreaks != 1 || resBad.Summary.ValueChanges != 1 || resBad.Summary.ExitCode != 1 {
		t.Fatalf("SSE summary: %+v", resBad.Summary)
	}
	if resBad.Comparisons[0].StreamDoneB || !resBad.Comparisons[0].StreamDoneA {
		t.Fatalf("done flags wrong: %+v", resBad.Comparisons[0])
	}
}

func TestWebSocketReplayDiff(t *testing.T) {
	recordedText := []byte(`{"type":"chat","seq":1,"text":"hi"}`)
	recordedBin := []byte{0x57, 0x54, 0x53, 0x31, 0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07}
	st, err := storage.Open(filepath.Join(t.TempDir(), "ws.wt"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	sess, err := st.CreateSession("ws-diff", "test")
	if err != nil {
		t.Fatal(err)
	}
	joinHash, err := st.PutBlobBytes([]byte(`{"action":"join"}`))
	if err != nil {
		t.Fatal(err)
	}
	textHash, err := st.PutBlobBytes(recordedText)
	if err != nil {
		t.Fatal(err)
	}
	binHash, err := st.PutBlobBytes(recordedBin)
	if err != nil {
		t.Fatal(err)
	}
	ex := &model.Exchange{
		SessionID: sess.ID, Seq: 1, Method: http.MethodGet, Scheme: "http", Host: "127.0.0.1",
		Path: "/ws/room", URL: "http://127.0.0.1/ws/room", Protocol: model.ProtoWS, Status: 101,
		RequestHeaders: model.Headers{}, ResponseHeaders: model.Headers{},
		StartedAtNs: 1_700_000_000_000_000_000,
		Frames: []model.Frame{
			{Direction: model.DirC2S, Kind: model.FrameText, DataHash: joinHash, DataSize: 16, Text: `{"action":"join"}`, Meta: map[string]any{"opcode": float64(1), "fin": true}},
			{Direction: model.DirS2C, Kind: model.FrameText, DataHash: textHash, DataSize: len(recordedText), Text: string(recordedText), Meta: map[string]any{"opcode": float64(1)}},
			{Direction: model.DirS2C, Kind: model.FrameBinary, DataHash: binHash, DataSize: len(recordedBin), Meta: map[string]any{"opcode": float64(2)}},
		},
	}
	if err := st.CreateExchange(ex); err != nil {
		t.Fatal(err)
	}
	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	serveWS := func(handler func(conn *websocket.Conn)) *httptest.Server {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			conn, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			defer conn.Close()
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
			handler(conn)
		}))
		t.Cleanup(srv.Close)
		return srv
	}
	srvA := serveWS(func(conn *websocket.Conn) {
		_ = conn.WriteMessage(websocket.TextMessage, recordedText)
		_ = conn.WriteMessage(websocket.BinaryMessage, recordedBin)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	})
	srvB := serveWS(func(conn *websocket.Conn) {
		_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"chat","text":"hi"}`))
		_ = conn.WriteMessage(websocket.BinaryMessage, recordedBin[:4])
		_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(1011, "unexpected"))
	})
	res, err := Run(st, sess.ID, Options{TargetA: srvA.URL, TargetB: srvB.URL, Rounds: 1})
	if err != nil {
		t.Fatalf("Run WS: %v", err)
	}
	got := map[string]string{}
	for _, f := range res.Findings {
		got[f.Path] = f.Category
	}
	want := map[string]string{
		"$.ws[0].seq":    CatSchemaBreak,
		"ws:messages[1]": CatWSBinary,
		"ws:close_code":  CatWSClose,
	}
	for path, cat := range want {
		if got[path] != cat {
			t.Errorf("WS finding at %s = %q, want %q (all=%v)", path, got[path], cat, keysOfFindings(res.Findings))
		}
	}
	if len(res.Findings) != len(want) {
		t.Errorf("unexpected extra WS findings: %v", keysOfFindings(res.Findings))
	}
	if len(res.Comparisons) != 1 || res.Comparisons[0].Protocol != model.ProtoWS || res.Comparisons[0].AStatus != 101 || res.Comparisons[0].BStatus != 101 {
		t.Fatalf("WS comparison: %+v", res.Comparisons)
	}
	if res.Summary.ExitCode != 1 || res.Summary.Regressions != len(want) {
		t.Fatalf("WS summary: %+v", res.Summary)
	}
	for _, f := range res.Findings {
		if strings.Contains(f.Message, "replay error") || f.Category == CatTransport {
			t.Fatalf("WS replay transport error: %+v", f)
		}
	}
}

func TestReportsFormatsAndAnalysisReports(t *testing.T) {
	res := &Result{
		GeneratedAt: "2026-01-01T00:00:00Z", SessionID: "sess-1", SessionName: "Orders <v1 & v2>",
		TargetA: "http://127.0.0.1:1", TargetB: "http://127.0.0.1:2", Rounds: 10,
		LatencyThresholdMs: 20, TTFTThresholdMs: 20, Epsilon: 1e-9,
		Comparisons: []Comparison{{ExchangeID: 5, ExchangeSeq: 1, Method: "GET", Path: "/api/orders", Template: "/api/orders", Protocol: "http", AStatus: 200, BStatus: 200, MedianDurationB: 12.5}},
		Latency: []LatencyStat{{ID: "lat1", Kind: "latency", Scope: "template", Method: "GET", Path: "/api/orders", NA: 10, NB: 10, P50A: 1, P50B: 35, P95A: 2, P95B: 40, DeltaP95: 38, U: 0, P: 0.0001, Significant: true, ThresholdMs: 20, FindingID: "f-lat"}},
		AllFindings: []Finding{
			{ID: "f1", ExchangeID: 5, ExchangeSeq: 1, Method: "GET", RequestPath: "/api/orders", Template: "/api/orders", Category: CatTypeDrift, Badge: "[TYPE DRIFT]", Path: "$.price", Message: "type drift: number → string", A: 12.5, B: "12.5", Breaking: true},
			{ID: "f2", ExchangeID: 5, ExchangeSeq: 1, Method: "GET", RequestPath: "/api/orders", Template: "/api/orders", Category: CatSchemaBreak, Badge: "[SCHEMA BREAK]", Path: "$.shipping.zip", Message: "field missing in B", A: "10001", B: nil, Breaking: true},
			{ID: "f-lat", ExchangeSeq: 0, Category: CatLatency, Badge: "[LATENCY ↑]", Path: "latency:p95:GET /api/orders", Message: "P95 latency increased by +38.0ms", A: 2.0, B: 40.0, Latency: true, Source: "latency"},
		},
		NoiseFields: []model.NoiseField{{Path: "$.request_id", Key: "request_id", Kind: "volatile-key", Reason: "volatile key name", Source: "auto", Confidence: 1, Samples: 10, Distinct: 10}},
		NoiseHeaders: []string{"Date", "X-Request-Id"},
		Rules:        []model.NoiseRule{{Path: "$.timestamp", Action: model.RuleIgnore, Reason: "clock"}},
		Notes:        []string{"note one"},
	}
	Recompute(res, res.Rules)
	if res.Summary.Regressions != 3 || res.Summary.ExitCode != 1 || res.Summary.Breaking != 2 {
		t.Fatalf("summary before reports: %+v", res.Summary)
	}

	md, err := RenderReport(res, "md")
	if err != nil {
		t.Fatal(err)
	}
	mdText := string(md)
	for _, want := range []string{"# WireTwin Semantic Regression Report", "[TYPE DRIFT]", "[SCHEMA BREAK]", "Orders <v1 & v2>", "$.shipping.zip", "Mann-Whitney U", "$.request_id", "Rule Overrides"} {
		if !strings.Contains(mdText, want) {
			t.Errorf("markdown missing %q", want)
		}
	}
	jsonReport, err := RenderReport(res, "json")
	if err != nil {
		t.Fatal(err)
	}
	var jr Result
	if err := json.Unmarshal(jsonReport, &jr); err != nil {
		t.Fatalf("json report invalid: %v", err)
	}
	if jr.Summary.ExitCode != 1 || len(jr.Findings) != 3 || len(jr.Latency) != 1 {
		t.Fatalf("json report mismatch: %+v", jr.Summary)
	}
	junit, err := RenderReport(res, "junit")
	if err != nil {
		t.Fatal(err)
	}
	var suites struct {
		XMLName  xml.Name `xml:"testsuites"`
		Tests    int      `xml:"tests,attr"`
		Failures int      `xml:"failures,attr"`
		Suites   []struct {
			Name     string `xml:"name,attr"`
			Tests    int    `xml:"tests,attr"`
			Failures int    `xml:"failures,attr"`
			Cases    []struct {
				Name    string `xml:"name,attr"`
				Failure *struct {
					Message string `xml:"message,attr"`
					Type    string `xml:"type,attr"`
					Text    string `xml:",chardata"`
				} `xml:"failure"`
			} `xml:"testcase"`
		} `xml:"testsuite"`
	}
	if err := xml.Unmarshal(junit, &suites); err != nil {
		t.Fatalf("junit invalid XML: %v\n%s", err, junit)
	}
	if suites.Tests != 2 || suites.Failures != 2 || len(suites.Suites) != 1 || suites.Suites[0].Failures != 2 {
		t.Fatalf("junit counts wrong: %+v\n%s", suites, junit)
	}
	semCase := suites.Suites[0].Cases[0]
	if semCase.Failure == nil || semCase.Failure.Type != CatTypeDrift || !strings.Contains(semCase.Failure.Text, "[SCHEMA BREAK] $.shipping.zip") || !strings.Contains(semCase.Failure.Text, "12.5") {
		t.Fatalf("junit failure content wrong: %+v\n%s", semCase.Failure, junit)
	}
	if suites.Suites[0].Cases[1].Failure == nil || suites.Suites[0].Cases[1].Failure.Type != "LATENCY_INCREASE" {
		t.Fatalf("junit latency failure wrong: %+v", suites.Suites[0].Cases[1])
	}
	sarif, err := RenderReport(res, "sarif")
	if err != nil {
		t.Fatal(err)
	}
	var sr struct {
		Schema  string `json:"$schema"`
		Version string `json:"version"`
		Runs    []struct {
			Tool struct {
				Driver struct {
					Name  string `json:"name"`
					Rules []struct {
						ID string `json:"id"`
					} `json:"rules"`
				} `json:"driver"`
			} `json:"tool"`
			Results []struct {
				RuleID  string `json:"ruleId"`
				Level   string `json:"level"`
				Message struct {
					Text string `json:"text"`
				} `json:"message"`
			} `json:"results"`
			Properties map[string]any `json:"properties"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(sarif, &sr); err != nil {
		t.Fatalf("sarif invalid JSON: %v", err)
	}
	if sr.Version != "2.1.0" || !strings.Contains(sr.Schema, "sarif") || len(sr.Runs) != 1 || sr.Runs[0].Tool.Driver.Name != "WireTwin" {
		t.Fatalf("sarif header mismatch: %+v", sr)
	}
	if len(sr.Runs[0].Results) != 3 || len(sr.Runs[0].Tool.Driver.Rules) < 10 {
		t.Fatalf("sarif results/rules mismatch: %+v", sr.Runs[0])
	}
	if sr.Runs[0].Properties["exit_code"].(float64) != 1 {
		t.Fatalf("sarif exit code property mismatch")
	}
	if _, err := RenderReport(res, "bogus"); err == nil {
		t.Fatal("unsupported format should error")
	}

	// Empty result must still render valid JUnit and SARIF.
	empty := &Result{SessionID: "empty", SessionName: "empty", TargetA: "http://127.0.0.1:1", TargetB: "http://127.0.0.1:2"}
	Recompute(empty, nil)
	emptyJUnit := RenderJUnit(empty)
	if err := xml.Unmarshal(emptyJUnit, &suites); err != nil {
		t.Fatalf("empty junit invalid: %v\n%s", err, emptyJUnit)
	}
	if suites.Tests != 1 || suites.Failures != 0 {
		t.Fatalf("empty junit counts: %+v", suites)
	}
	emptySARIF, err := RenderSARIF(empty)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(emptySARIF, &sr); err != nil {
		t.Fatalf("empty sarif invalid: %v", err)
	}
	if len(sr.Runs[0].Results) != 0 {
		t.Fatalf("empty sarif results: %+v", sr.Runs[0].Results)
	}

	// Analysis JUnit/SARIF export.
	analysis := &model.Analysis{
		SessionID: "sess-1",
		Stats:     model.AnalysisStats{ExchangeCount: 5, EndpointCount: 3, EdgeCount: 2, StateCount: 3, TransitionCount: 2, CycleCount: 1, NoiseFieldCount: 4},
		FSM: model.FSM{
			Cycles: [][]string{{"GET /a", "POST /b"}},
			Guards: []model.FSMGuard{{Cycle: []string{"GET /a", "POST /b"}, MaxIterations: 32}},
		},
	}
	aj := RenderAnalysisJUnit(analysis)
	var ajSuites struct {
		Tests    int `xml:"tests,attr"`
		Failures int `xml:"failures,attr"`
	}
	if err := xml.Unmarshal(aj, &ajSuites); err != nil {
		t.Fatalf("analysis junit invalid: %v\n%s", err, aj)
	}
	if ajSuites.Tests != 5 || ajSuites.Failures != 0 {
		t.Fatalf("analysis junit counts: %+v", ajSuites)
	}
	// An unguarded cycle must fail the analysis check.
	analysis.FSM.Guards = nil
	aj2 := RenderAnalysisJUnit(analysis)
	if err := xml.Unmarshal(aj2, &ajSuites); err != nil {
		t.Fatalf("analysis junit invalid: %v", err)
	}
	if ajSuites.Failures != 1 {
		t.Fatalf("unguarded cycle should fail one check: %+v", ajSuites)
	}
	as, err := RenderAnalysisSARIF(analysis)
	if err != nil {
		t.Fatal(err)
	}
	var am map[string]any
	if err := json.Unmarshal(as, &am); err != nil {
		t.Fatalf("analysis sarif invalid: %v", err)
	}
	if am["version"] != "2.1.0" {
		t.Fatalf("analysis sarif version: %v", am["version"])
	}
	runs := am["runs"].([]any)
	results := runs[0].(map[string]any)["results"].([]any)
	if len(results) < 2 {
		t.Fatalf("analysis sarif should include summary + cycle: %+v", results)
	}
}

func TestRunErrorPaths(t *testing.T) {
	st, err := storage.Open(filepath.Join(t.TempDir(), "empty.wt"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := Run(st, "", Options{TargetA: "http://127.0.0.1:1", TargetB: "http://127.0.0.1:2"}); err == nil || !strings.Contains(err.Error(), "no session") {
		t.Fatalf("expected no-session error, got %v", err)
	}
	if _, err := Run(st, "does-not-exist", Options{TargetA: "http://127.0.0.1:1", TargetB: "http://127.0.0.1:2"}); err == nil {
		t.Fatal("expected unknown session error")
	}
	sess, err := st.CreateSession("empty-session", "test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Run(st, sess.ID, Options{TargetA: "ftp://bad", TargetB: "http://127.0.0.1:2"}); err == nil {
		t.Fatal("expected invalid target error")
	}
	// A session with no exchanges still produces a valid empty result.
	res, err := Run(st, sess.ID, Options{TargetA: "http://127.0.0.1:1", TargetB: "http://127.0.0.1:2"})
	if err != nil {
		t.Fatalf("empty session Run: %v", err)
	}
	if len(res.Comparisons) != 0 || res.Summary.ExitCode != 0 || res.Summary.HealthScore != 100 {
		t.Fatalf("empty session result: %+v", res.Summary)
	}
	// Unreachable target must surface a transport error and exit code 1.
	fx := newDiffFixture(t, "/api/x", http.MethodGet, model.ProtoHTTP, "application/json", []byte(`{"ok":true}`), nil)
	closed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	closedURL := closed.URL
	closed.Close()
	resTransport, err := Run(fx.store, fx.session.ID, Options{TargetA: closedURL, TargetB: closedURL, Rounds: 1, Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("transport Run: %v", err)
	}
	foundTransport := false
	for _, f := range resTransport.Findings {
		if f.Category == CatTransport {
			foundTransport = true
		}
	}
	if !foundTransport || resTransport.Summary.ExitCode != 1 {
		t.Fatalf("expected transport finding: %+v", resTransport.Findings)
	}
}
