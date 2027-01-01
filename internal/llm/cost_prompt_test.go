package llm

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestEstimateCostDefaultAndOverride(t *testing.T) {
	u := Usage{InputTokens: 1000, OutputTokens: 500, TotalTokens: 1500}
	est := EstimateCost("gpt-4o-mini-2024-07-18", u, nil)
	if !est.Estimated || est.MatchedRule != "gpt-4o-mini" {
		t.Fatalf("expected prefix match gpt-4o-mini, got %+v", est)
	}
	// 1000/1e6 * 0.15 + 500/1e6 * 0.60 = 0.00015 + 0.0003 = 0.00045
	if math.Abs(est.TotalUSD-0.00045) > 1e-9 {
		t.Fatalf("unexpected cost: %+v", est)
	}

	overrides := PriceTable{"custom-llm": {InputPer1M: 10, OutputPer1M: 20}}
	est2 := EstimateCost("custom-llm-v2", u, overrides)
	if !est2.Estimated || math.Abs(est2.TotalUSD-0.02) > 1e-9 {
		t.Fatalf("unexpected override cost: %+v", est2)
	}
}

func TestParseRequestAndEnrich(t *testing.T) {
	req := []byte(`{
		"model":"gpt-4o",
		"temperature":0.2,
		"max_tokens":512,
		"messages":[
			{"role":"system","content":"You are a terse assistant."},
			{"role":"user","content":"Check order 42"}
		],
		"tools":[{"type":"function","function":{"name":"get_order"}}]
	}`)
	resp := []byte(`{
		"model":"gpt-4o-2024-08-06",
		"choices":[{"message":{"role":"assistant","content":"Done"},"finish_reason":"stop"}],
		"usage":{"prompt_tokens":200,"completion_tokens":50,"total_tokens":250}
	}`)
	p := ParseResponse(resp, "application/json", "/v1/chat/completions", false, 120, 40)
	Enrich(&p, req, nil)
	if p.Prompt == nil || p.Prompt.SystemPrompt != "You are a terse assistant." || p.Prompt.UserPrompt != "Check order 42" || p.Prompt.ToolCount != 1 {
		t.Fatalf("unexpected prompt info: %+v", p.Prompt)
	}
	if p.Cost == nil || !p.Cost.Estimated || p.Cost.TotalUSD <= 0 {
		t.Fatalf("expected cost estimate, got %+v", p.Cost)
	}

	diffs := ComparePrompts(req, []byte(`{"model":"gpt-4o-mini","messages":[{"role":"system","content":"Changed system prompt"}]}`))
	if len(diffs) < 2 {
		t.Fatalf("expected model + system_prompt diffs, got %+v", diffs)
	}
}

func TestLoadPricingFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "pricing.yaml")
	if err := os.WriteFile(p, []byte("llm_pricing:\n  my-model:\n    input_per_1m: 1.5\n    output_per_1m: 6.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pt, err := LoadPricingFile(p)
	if err != nil {
		t.Fatalf("LoadPricingFile failed: %v", err)
	}
	if pt["my-model"].OutputPer1M != 6.0 {
		t.Fatalf("unexpected pricing: %+v", pt)
	}
}
