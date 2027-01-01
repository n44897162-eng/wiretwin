// Package config loads optional wiretwin.yaml project configuration files
// to supply default flags for CLI subcommands. Explicit CLI flags always take
// precedence over config file defaults.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// ModelPrice holds per-1M-token USD pricing overrides for an LLM model prefix.
type ModelPrice struct {
	InputPer1M      float64 `yaml:"input_per_1m" json:"input_per_1m"`
	OutputPer1M     float64 `yaml:"output_per_1m" json:"output_per_1m"`
	CacheReadPer1M  float64 `yaml:"cache_read_per_1m,omitempty" json:"cache_read_per_1m,omitempty"`
	CacheWritePer1M float64 `yaml:"cache_write_per_1m,omitempty" json:"cache_write_per_1m,omitempty"`
}

// ProjectConfig represents wiretwin.yaml project-level defaults.
type ProjectConfig struct {
	Session            string                `yaml:"session,omitempty" json:"session,omitempty"`
	SessionDirs        []string              `yaml:"session_dirs,omitempty" json:"session_dirs,omitempty"`
	Rules              string                `yaml:"rules,omitempty" json:"rules,omitempty"`
	Proto              []string              `yaml:"proto,omitempty" json:"proto,omitempty"`
	ProtoDirs          []string              `yaml:"proto_dirs,omitempty" json:"proto_dirs,omitempty"`
	GRPCReflect        string                `yaml:"grpc_reflect,omitempty" json:"grpc_reflect,omitempty"`
	TargetA            string                `yaml:"target_a,omitempty" json:"target_a,omitempty"`
	TargetB            string                `yaml:"target_b,omitempty" json:"target_b,omitempty"`
	Rounds             int                   `yaml:"rounds,omitempty" json:"rounds,omitempty"`
	LatencyThresholdMs float64               `yaml:"latency_threshold_ms,omitempty" json:"latency_threshold_ms,omitempty"`
	TTFTThresholdMs    float64               `yaml:"ttft_threshold_ms,omitempty" json:"ttft_threshold_ms,omitempty"`
	TokenThresholdPct  float64               `yaml:"token_threshold_pct,omitempty" json:"token_threshold_pct,omitempty"`
	CostThresholdPct   float64               `yaml:"cost_threshold_pct,omitempty" json:"cost_threshold_pct,omitempty"`
	TrendDB            string                `yaml:"trend_db,omitempty" json:"trend_db,omitempty"`
	MockFile           string                `yaml:"mock_file,omitempty" json:"mock_file,omitempty"`
	PricingFile        string                `yaml:"pricing_file,omitempty" json:"pricing_file,omitempty"`
	NotifyWebhook      string                `yaml:"notify_webhook,omitempty" json:"notify_webhook,omitempty"`
	WebhookFormat      string                `yaml:"webhook_format,omitempty" json:"webhook_format,omitempty"`
	Headers            []string              `yaml:"headers,omitempty" json:"headers,omitempty"`
	AuthHook           string                `yaml:"auth_hook,omitempty" json:"auth_hook,omitempty"`
	SafeOnly           bool                  `yaml:"safe_only,omitempty" json:"safe_only,omitempty"`
	AllowPaths         []string              `yaml:"allow_paths,omitempty" json:"allow_paths,omitempty"`
	LLMPricing         map[string]ModelPrice `yaml:"llm_pricing,omitempty" json:"llm_pricing,omitempty"`
}

var defaultNames = []string{"wiretwin.yaml", ".wiretwin.yaml", "wiretwin.yml", ".wiretwin.yml"}

// Discover loads explicitPath if non-empty, or searches default config file
// names in the current working directory. If no default config file exists,
// it returns an empty ProjectConfig with nil error.
func Discover(explicitPath string) (*ProjectConfig, string, error) {
	explicitPath = strings.TrimSpace(explicitPath)
	if explicitPath != "" {
		cfg, err := Load(explicitPath)
		return cfg, explicitPath, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return &ProjectConfig{}, "", nil
	}
	for _, name := range defaultNames {
		cand := filepath.Join(cwd, name)
		st, err := os.Stat(cand)
		if err == nil && !st.IsDir() {
			cfg, err := Load(cand)
			return cfg, cand, err
		}
	}
	return &ProjectConfig{}, "", nil
}

// Load reads and strictly parses a YAML project config file, resolving relative
// file paths against the directory containing the config file.
func Load(path string) (*ProjectConfig, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	cfg := &ProjectConfig{}
	if len(bytes.TrimSpace(raw)) == 0 {
		return cfg, nil
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(cfg); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	baseDir := filepath.Dir(path)
	cfg.Session = resolveRel(baseDir, cfg.Session)
	cfg.Rules = resolveRel(baseDir, cfg.Rules)
	cfg.TrendDB = resolveRel(baseDir, cfg.TrendDB)
	cfg.MockFile = resolveRel(baseDir, cfg.MockFile)
	cfg.PricingFile = resolveRel(baseDir, cfg.PricingFile)
	cfg.SessionDirs = resolveRelSlice(baseDir, cfg.SessionDirs)
	cfg.Proto = resolveRelSlice(baseDir, cfg.Proto)
	cfg.ProtoDirs = resolveRelSlice(baseDir, cfg.ProtoDirs)
	if cfg.Rounds < 0 || cfg.Rounds > 50 {
		return nil, fmt.Errorf("config %s: rounds must be between 0 and 50", path)
	}
	if cfg.LatencyThresholdMs < 0 || cfg.TTFTThresholdMs < 0 || cfg.TokenThresholdPct < 0 || cfg.CostThresholdPct < 0 {
		return nil, fmt.Errorf("config %s: thresholds must be non-negative", path)
	}
	for k, p := range cfg.LLMPricing {
		if p.InputPer1M < 0 || p.OutputPer1M < 0 || p.CacheReadPer1M < 0 || p.CacheWritePer1M < 0 {
			return nil, fmt.Errorf("config %s: negative llm_pricing for %q", path, k)
		}
	}
	return cfg, nil
}

func resolveRel(baseDir, p string) string {
	p = strings.TrimSpace(p)
	if p == "" || filepath.IsAbs(p) {
		return p
	}
	return filepath.Clean(filepath.Join(baseDir, p))
}

func resolveRelSlice(baseDir string, items []string) []string {
	if len(items) == 0 {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, it := range items {
		if r := resolveRel(baseDir, it); r != "" {
			out = append(out, r)
		}
	}
	return out
}
