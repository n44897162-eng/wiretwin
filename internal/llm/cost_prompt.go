package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Price describes per-1M-token USD pricing for a model or model prefix.
type Price struct {
	InputPer1M      float64 `yaml:"input_per_1m" json:"input_per_1m"`
	OutputPer1M     float64 `yaml:"output_per_1m" json:"output_per_1m"`
	CacheReadPer1M  float64 `yaml:"cache_read_per_1m,omitempty" json:"cache_read_per_1m,omitempty"`
	CacheWritePer1M float64 `yaml:"cache_write_per_1m,omitempty" json:"cache_write_per_1m,omitempty"`
}

// PriceTable maps normalized model names or prefixes to USD per 1M tokens.
type PriceTable map[string]Price

// CostEstimate summarizes estimated USD cost for a single LLM exchange.
type CostEstimate struct {
	Model         string  `json:"model,omitempty"`
	InputUSD      float64 `json:"input_usd"`
	OutputUSD     float64 `json:"output_usd"`
	CacheReadUSD  float64 `json:"cache_read_usd,omitempty"`
	CacheWriteUSD float64 `json:"cache_write_usd,omitempty"`
	TotalUSD      float64 `json:"total_usd"`
	Estimated     bool    `json:"estimated"`
	MatchedRule   string  `json:"matched_rule,omitempty"`
}

// PromptInfo captures prompt/request metadata extracted from an LLM request body.
type PromptInfo struct {
	Model        string   `json:"model,omitempty"`
	SystemPrompt string   `json:"system_prompt,omitempty"`
	UserPrompt   string   `json:"user_prompt,omitempty"`
	MessageCount int      `json:"message_count,omitempty"`
	ToolCount    int      `json:"tool_count,omitempty"`
	Temperature  *float64 `json:"temperature,omitempty"`
	MaxTokens    int      `json:"max_tokens,omitempty"`
}

// PromptDiff describes a difference between two LLM request prompt configurations.
type PromptDiff struct {
	Field string `json:"field"`
	A     any    `json:"a,omitempty"`
	B     any    `json:"b,omitempty"`
}

// DefaultPriceTable contains built-in approximate USD/1M-token rates for common
// OpenAI, Anthropic, and Gemini models. Callers may override via wiretwin.yaml
// or --pricing.
func DefaultPriceTable() PriceTable {
	return PriceTable{
		// OpenAI
		"gpt-5":         {InputPer1M: 1.25, OutputPer1M: 10.00, CacheReadPer1M: 0.125},
		"gpt-4.1":       {InputPer1M: 2.00, OutputPer1M: 8.00, CacheReadPer1M: 0.50},
		"gpt-4.1-mini":  {InputPer1M: 0.40, OutputPer1M: 1.60, CacheReadPer1M: 0.10},
		"gpt-4.1-nano":  {InputPer1M: 0.10, OutputPer1M: 0.40, CacheReadPer1M: 0.025},
		"gpt-4o":        {InputPer1M: 2.50, OutputPer1M: 10.00, CacheReadPer1M: 1.25},
		"gpt-4o-mini":   {InputPer1M: 0.15, OutputPer1M: 0.60, CacheReadPer1M: 0.075},
		"o3":            {InputPer1M: 2.00, OutputPer1M: 8.00, CacheReadPer1M: 0.50},
		"o3-mini":       {InputPer1M: 1.10, OutputPer1M: 4.40, CacheReadPer1M: 0.55},
		"o4-mini":       {InputPer1M: 1.10, OutputPer1M: 4.40, CacheReadPer1M: 0.275},
		// Anthropic
		"claude-opus-4":     {InputPer1M: 15.00, OutputPer1M: 75.00, CacheReadPer1M: 1.50, CacheWritePer1M: 18.75},
		"claude-sonnet-4":   {InputPer1M: 3.00, OutputPer1M: 15.00, CacheReadPer1M: 0.30, CacheWritePer1M: 3.75},
		"claude-3-7-sonnet": {InputPer1M: 3.00, OutputPer1M: 15.00, CacheReadPer1M: 0.30, CacheWritePer1M: 3.75},
		"claude-3-5-sonnet": {InputPer1M: 3.00, OutputPer1M: 15.00, CacheReadPer1M: 0.30, CacheWritePer1M: 3.75},
		"claude-3-5-haiku":  {InputPer1M: 0.80, OutputPer1M: 4.00, CacheReadPer1M: 0.08, CacheWritePer1M: 1.00},
		"claude-haiku-3-5":  {InputPer1M: 0.80, OutputPer1M: 4.00, CacheReadPer1M: 0.08, CacheWritePer1M: 1.00},
		// Google Gemini
		"gemini-2.5-pro":   {InputPer1M: 1.25, OutputPer1M: 10.00, CacheReadPer1M: 0.3125},
		"gemini-2.5-flash": {InputPer1M: 0.30, OutputPer1M: 2.50, CacheReadPer1M: 0.075},
		"gemini-2.0-flash": {InputPer1M: 0.10, OutputPer1M: 0.40, CacheReadPer1M: 0.025},
		"gemini-1.5-pro":   {InputPer1M: 1.25, OutputPer1M: 5.00, CacheReadPer1M: 0.3125},
		"gemini-1.5-flash": {InputPer1M: 0.075, OutputPer1M: 0.30, CacheReadPer1M: 0.01875},
	}
}

// LoadPricingFile loads a YAML or JSON pricing table (either a top-level map or
// wrapped under `llm_pricing:` / `pricing:`).
func LoadPricingFile(path string) (PriceTable, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read pricing file %s: %w", path, err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return PriceTable{}, nil
	}
	var wrapper struct {
		LLMPricing PriceTable `yaml:"llm_pricing" json:"llm_pricing"`
		Pricing    PriceTable `yaml:"pricing" json:"pricing"`
	}
	if err := yaml.Unmarshal(raw, &wrapper); err == nil {
		if len(wrapper.LLMPricing) > 0 {
			return validatePriceTable(wrapper.LLMPricing)
		}
		if len(wrapper.Pricing) > 0 {
			return validatePriceTable(wrapper.Pricing)
		}
	}
	var flat PriceTable
	if err := yaml.Unmarshal(raw, &flat); err != nil {
		return nil, fmt.Errorf("parse pricing file %s: %w", path, err)
	}
	return validatePriceTable(flat)
}

func validatePriceTable(pt PriceTable) (PriceTable, error) {
	out := make(PriceTable, len(pt))
	for k, p := range pt {
		key := strings.ToLower(strings.TrimSpace(k))
		if key == "" {
			continue
		}
		if p.InputPer1M < 0 || p.OutputPer1M < 0 || p.CacheReadPer1M < 0 || p.CacheWritePer1M < 0 {
			return nil, fmt.Errorf("negative pricing value for model %q", k)
		}
		out[key] = p
	}
	return out, nil
}

func lookupPrice(model string, overrides PriceTable) (Price, string, bool) {
	norm := strings.ToLower(strings.TrimSpace(model))
	if norm == "" {
		return Price{}, "", false
	}
	// Strip provider prefixes like "models/gemini-2.5-pro" or "openai/gpt-4o".
	if idx := strings.LastIndex(norm, "/"); idx >= 0 && idx+1 < len(norm) {
		norm = norm[idx+1:]
	}
	table := DefaultPriceTable()
	for k, v := range overrides {
		table[strings.ToLower(strings.TrimSpace(k))] = v
	}
	if p, ok := table[norm]; ok {
		return p, norm, true
	}
	// Longest prefix match (e.g. "gpt-4o-mini-2024-07-18" matches "gpt-4o-mini" before "gpt-4o").
	keys := make([]string, 0, len(table))
	for k := range table {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			return len(keys[i]) > len(keys[j])
		}
		return keys[i] < keys[j]
	})
	for _, k := range keys {
		if strings.HasPrefix(norm, k) {
			rest := norm[len(k):]
			if rest == "" || rest[0] == '-' || rest[0] == ':' || rest[0] == '@' || rest[0] == '.' {
				return table[k], k, true
			}
		}
	}
	return Price{}, "", false
}

func roundUSD(v float64) float64 {
	return math.Round(v*1e8) / 1e8
}

// EstimateCost calculates estimated USD cost for the given model and token usage.
func EstimateCost(model string, u Usage, overrides PriceTable) CostEstimate {
	est := CostEstimate{Model: model}
	p, rule, ok := lookupPrice(model, overrides)
	if !ok {
		return est
	}
	est.Estimated = true
	est.MatchedRule = rule
	billableInput := u.InputTokens
	if u.CacheReadTokens > 0 && u.CacheReadTokens <= billableInput && p.CacheReadPer1M > 0 {
		billableInput -= u.CacheReadTokens
	}
	est.InputUSD = roundUSD(float64(billableInput) / 1_000_000 * p.InputPer1M)
	est.OutputUSD = roundUSD(float64(u.OutputTokens) / 1_000_000 * p.OutputPer1M)
	if u.CacheReadTokens > 0 && p.CacheReadPer1M > 0 {
		est.CacheReadUSD = roundUSD(float64(u.CacheReadTokens) / 1_000_000 * p.CacheReadPer1M)
	}
	if u.CacheWriteTokens > 0 && p.CacheWritePer1M > 0 {
		est.CacheWriteUSD = roundUSD(float64(u.CacheWriteTokens) / 1_000_000 * p.CacheWritePer1M)
	}
	est.TotalUSD = roundUSD(est.InputUSD + est.OutputUSD + est.CacheReadUSD + est.CacheWriteUSD)
	return est
}

// ParseRequest extracts prompt metadata (system prompt, user prompt, model,
// message/tool counts, sampling settings) from an LLM JSON request body.
func ParseRequest(reqBody []byte) PromptInfo {
	var info PromptInfo
	trimmed := bytes.TrimSpace(reqBody)
	if len(trimmed) == 0 {
		return info
	}
	var obj map[string]any
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return info
	}
	info.Model = str(obj["model"])
	if temp, ok := obj["temperature"].(float64); ok {
		t := temp
		info.Temperature = &t
	}
	if mt := num(obj["max_tokens"]); mt > 0 {
		info.MaxTokens = mt
	} else if mt := num(obj["max_completion_tokens"]); mt > 0 {
		info.MaxTokens = mt
	} else if mt := num(obj["max_output_tokens"]); mt > 0 {
		info.MaxTokens = mt
	}
	if tools := asSlice(obj["tools"]); len(tools) > 0 {
		info.ToolCount = len(tools)
	}

	var sysParts []string
	var lastUser string

	// OpenAI Responses API: top-level instructions + input.
	if inst := str(obj["instructions"]); inst != "" {
		sysParts = append(sysParts, inst)
	}
	// Anthropic: top-level system (string or array of content blocks).
	if sysStr := str(obj["system"]); sysStr != "" {
		sysParts = append(sysParts, sysStr)
	} else if sysBlocks := asSlice(obj["system"]); len(sysBlocks) > 0 {
		if joined := extractContentText(sysBlocks); joined != "" {
			sysParts = append(sysParts, joined)
		}
	}
	// Gemini: systemInstruction.parts[].text + contents[].
	if si := asMap(obj["systemInstruction"]); si != nil {
		if joined := extractGeminiParts(asSlice(si["parts"])); joined != "" {
			sysParts = append(sysParts, joined)
		}
	}
	if contents := asSlice(obj["contents"]); len(contents) > 0 {
		info.MessageCount = len(contents)
		for _, c := range contents {
			cm := asMap(c)
			if cm == nil {
				continue
			}
			role := strings.ToLower(str(cm["role"]))
			txt := extractGeminiParts(asSlice(cm["parts"]))
			if role == "user" || role == "" {
				if txt != "" {
					lastUser = txt
				}
			}
		}
	}
	// OpenAI / Anthropic messages array.
	if msgs := asSlice(obj["messages"]); len(msgs) > 0 {
		info.MessageCount = len(msgs)
		for _, m := range msgs {
			mm := asMap(m)
			if mm == nil {
				continue
			}
			role := strings.ToLower(str(mm["role"]))
			txt := extractContentText(mm["content"])
			switch role {
			case "system", "developer":
				if txt != "" {
					sysParts = append(sysParts, txt)
				}
			case "user":
				if txt != "" {
					lastUser = txt
				}
			}
		}
	}
	// OpenAI Responses input field.
	if inpStr := str(obj["input"]); inpStr != "" {
		if info.MessageCount == 0 {
			info.MessageCount = 1
		}
		if lastUser == "" {
			lastUser = inpStr
		}
	} else if inpArr := asSlice(obj["input"]); len(inpArr) > 0 && info.MessageCount == 0 {
		info.MessageCount = len(inpArr)
		for _, m := range inpArr {
			mm := asMap(m)
			if mm == nil {
				continue
			}
			role := strings.ToLower(str(mm["role"]))
			txt := extractContentText(mm["content"])
			if (role == "system" || role == "developer") && txt != "" {
				sysParts = append(sysParts, txt)
			} else if role == "user" && txt != "" {
				lastUser = txt
			}
		}
	}

	info.SystemPrompt = strings.TrimSpace(strings.Join(sysParts, "\n"))
	info.UserPrompt = strings.TrimSpace(lastUser)
	return info
}

func extractContentText(v any) string {
	if s := str(v); s != "" {
		return s
	}
	arr := asSlice(v)
	if len(arr) == 0 {
		return ""
	}
	var parts []string
	for _, it := range arr {
		if s := str(it); s != "" {
			parts = append(parts, s)
			continue
		}
		if m := asMap(it); m != nil {
			if t := str(m["text"]); t != "" {
				parts = append(parts, t)
			}
		}
	}
	return strings.Join(parts, "\n")
}

func extractGeminiParts(parts []any) string {
	var out []string
	for _, it := range parts {
		if m := asMap(it); m != nil {
			if t := str(m["text"]); t != "" {
				out = append(out, t)
			}
		}
	}
	return strings.Join(out, "\n")
}

// Enrich attaches prompt metadata (from reqBody) and USD cost estimate to a Parsed result.
func Enrich(p *Parsed, reqBody []byte, overrides PriceTable) {
	if p == nil || !p.Detected {
		return
	}
	if len(reqBody) > 0 {
		pi := ParseRequest(reqBody)
		if pi.Model != "" || pi.SystemPrompt != "" || pi.UserPrompt != "" || pi.MessageCount > 0 || pi.ToolCount > 0 {
			p.Prompt = &pi
			if p.Model == "" && pi.Model != "" {
				p.Model = pi.Model
			}
		}
	}
	if p.Model != "" && (p.Usage.InputTokens > 0 || p.Usage.OutputTokens > 0) {
		cost := EstimateCost(p.Model, p.Usage, overrides)
		if cost.Estimated {
			p.Cost = &cost
		}
	}
}

// ComparePrompts diffs two LLM JSON requests for system prompt, model, or tool changes.
func ComparePrompts(reqA, reqB []byte) []PromptDiff {
	pa := ParseRequest(reqA)
	pb := ParseRequest(reqB)
	var out []PromptDiff
	if pa.Model != pb.Model && (pa.Model != "" || pb.Model != "") {
		out = append(out, PromptDiff{Field: "model", A: pa.Model, B: pb.Model})
	}
	if pa.SystemPrompt != pb.SystemPrompt {
		out = append(out, PromptDiff{Field: "system_prompt", A: pa.SystemPrompt, B: pb.SystemPrompt})
	}
	if pa.ToolCount != pb.ToolCount {
		out = append(out, PromptDiff{Field: "tool_count", A: pa.ToolCount, B: pb.ToolCount})
	}
	return out
}
