package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadAndResolvePaths(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "proj")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(sub, "wiretwin.yaml")
	content := `session: sessions/orders.wt
session_dirs:
  - sessions
rules: .wiretwin-rules.yaml
proto:
  - api/orders.proto
proto_dirs:
  - api
target_a: http://127.0.0.1:18101
target_b: http://127.0.0.1:18102
rounds: 5
latency_threshold_ms: 25
token_threshold_pct: 15
cost_threshold_pct: 10
trend_db: data/trends.wtdb
notify_webhook: https://hooks.example.com/wiretwin
webhook_format: slack
llm_pricing:
  gpt-4o:
    input_per_1m: 2.5
    output_per_1m: 10.0
`
	if err := os.WriteFile(cfgPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Session != filepath.Join(sub, "sessions", "orders.wt") {
		t.Fatalf("unexpected resolved session: %q", cfg.Session)
	}
	if cfg.Rules != filepath.Join(sub, ".wiretwin-rules.yaml") {
		t.Fatalf("unexpected resolved rules: %q", cfg.Rules)
	}
	if len(cfg.Proto) != 1 || cfg.Proto[0] != filepath.Join(sub, "api", "orders.proto") {
		t.Fatalf("unexpected proto: %v", cfg.Proto)
	}
	if cfg.Rounds != 5 || cfg.CostThresholdPct != 10 || cfg.WebhookFormat != "slack" {
		t.Fatalf("unexpected fields: %+v", cfg)
	}
	if p, ok := cfg.LLMPricing["gpt-4o"]; !ok || p.InputPer1M != 2.5 || p.OutputPer1M != 10.0 {
		t.Fatalf("unexpected llm_pricing: %+v", cfg.LLMPricing)
	}
}

func TestLoadRejectsUnknownFieldsAndBadValues(t *testing.T) {
	dir := t.TempDir()
	badField := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(badField, []byte("unknown_key: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(badField); err == nil {
		t.Fatal("expected error for unknown field")
	}
	badRounds := filepath.Join(dir, "rounds.yaml")
	if err := os.WriteFile(badRounds, []byte("rounds: 99\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(badRounds); err == nil || !strings.Contains(err.Error(), "rounds") {
		t.Fatalf("expected rounds error, got %v", err)
	}
}

func TestDiscoverDefaultFile(t *testing.T) {
	dir := t.TempDir()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(orig) }()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	// No config file returns empty defaults.
	cfg, found, err := Discover("")
	if err != nil || found != "" || cfg.Rounds != 0 {
		t.Fatalf("expected empty discover, got cfg=%+v found=%q err=%v", cfg, found, err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".wiretwin.yaml"), []byte("rounds: 7\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, found, err = Discover("")
	if err != nil || !strings.HasSuffix(found, ".wiretwin.yaml") || cfg.Rounds != 7 {
		t.Fatalf("expected discovered .wiretwin.yaml, got cfg=%+v found=%q err=%v", cfg, found, err)
	}
}
