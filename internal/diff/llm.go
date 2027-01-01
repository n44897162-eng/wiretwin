package diff

import (
	"fmt"
	"sort"
	"strings"

	"github.com/n44897162-eng/wiretwin/internal/codec"
	"github.com/n44897162-eng/wiretwin/internal/infer"
	"github.com/n44897162-eng/wiretwin/internal/llm"
	"github.com/n44897162-eng/wiretwin/internal/model"
)

func parseLLMSide(ex *model.Exchange, body []byte, ct string, durationMs, ttftMs float64) llm.Parsed {
	streaming := ex.Protocol == model.ProtoSSE || codec.MediaType(ct) == "text/event-stream"
	return llm.ParseResponse(body, ct, ex.Path, streaming, durationMs, ttftMs)
}

func compareLLM(ctx findingContext, resA, resB httpSideResult, nm *infer.NoiseModel, opts Options) []Finding {
	ctA := headerFirst(resA.Headers, "Content-Type")
	ctB := headerFirst(resB.Headers, "Content-Type")
	if !llm.IsLLMExchange(ctx.ex.Path, ctx.ex.RequestContentType, ctA, resA.Body) && !llm.IsLLMExchange(ctx.ex.Path, ctx.ex.RequestContentType, ctB, resB.Body) {
		return nil
	}
	pa := parseLLMSide(ctx.ex, resA.Body, ctA, resA.DurationMs, resA.TTFTMs)
	pb := parseLLMSide(ctx.ex, resB.Body, ctB, resB.DurationMs, resB.TTFTMs)
	if !pa.Detected && !pb.Detected {
		return nil
	}
	var out []Finding
	add := func(f Finding) {
		f.Source = "llm"
		out = append(out, f)
	}

	// Tool call schema drift: missing calls, name changes, truncated/invalid
	// arguments, missing keys or argument type/value drift.
	maxCalls := len(pa.ToolCalls)
	if len(pb.ToolCalls) > maxCalls {
		maxCalls = len(pb.ToolCalls)
	}
	for i := 0; i < maxCalls; i++ {
		var ta, tb *llm.ToolCall
		if i < len(pa.ToolCalls) {
			ta = &pa.ToolCalls[i]
		}
		if i < len(pb.ToolCalls) {
			tb = &pb.ToolCalls[i]
		}
		if ta == nil || tb == nil {
			msg := fmt.Sprintf("tool call #%d missing in %s", i, map[bool]string{true: "A", false: "B"}[ta == nil])
			add(makeFindingFor(ctx, CatToolCallDrift, fmt.Sprintf("llm.tool_calls[%d]", i), msg, ta, tb, true))
			continue
		}
		if ta.Name != tb.Name {
			add(makeFindingFor(ctx, CatToolCallDrift, fmt.Sprintf("llm.tool_calls[%d].name", i),
				fmt.Sprintf("tool name changed: %q → %q", ta.Name, tb.Name), ta.Name, tb.Name, true))
		}
		if !ta.ArgumentsValid || !tb.ArgumentsValid {
			msg := "tool call arguments JSON is truncated or invalid"
			if !ta.ArgumentsValid && tb.ArgumentsValid {
				msg = "tool call arguments JSON invalid in A"
			} else if ta.ArgumentsValid && !tb.ArgumentsValid {
				msg = "tool call arguments JSON truncated/invalid in B"
			}
			add(makeFindingFor(ctx, CatToolCallDrift, fmt.Sprintf("llm.tool_calls[%d].arguments", i), msg,
				truncatePreview(ta.ArgumentsRaw), truncatePreview(tb.ArgumentsRaw), true))
			continue
		}
		if ta.Arguments != nil && tb.Arguments != nil {
			sub := CompareJSONValues(ta.Arguments, tb.Arguments, fmt.Sprintf("$.tool_calls[%d].arguments", i), nm, opts.Epsilon, ctx)
			for _, f := range sub {
				msg := fmt.Sprintf("tool call %q: %s", tb.Name, f.Message)
				nf := makeFindingFor(ctx, CatToolCallDrift, f.Path, msg, f.A, f.B, true)
				add(nf)
			}
		}
	}

	// Finish reason degradation.
	if pa.FinishReason != pb.FinishReason && (pa.FinishReason != "" || pb.FinishReason != "") {
		msg := fmt.Sprintf("finish_reason changed: %s → %s", orDash(pa.FinishReason), orDash(pb.FinishReason))
		add(makeFindingFor(ctx, CatFinishReason, "llm.finish_reason", msg, pa.FinishReason, pb.FinishReason, true))
	}

	// Per-request token inflation.
	ta, tb := pa.Usage.OutputTokens, pb.Usage.OutputTokens
	if ta > 0 && tb > 0 {
		pct := float64(tb-ta) / float64(ta) * 100
		if pct >= opts.TokenThresholdPct {
			msg := fmt.Sprintf("output token usage increased by %.1f%% (A %d → B %d, threshold %.1f%%)", pct, ta, tb, opts.TokenThresholdPct)
			add(makeFindingFor(ctx, CatTokenInflation, "llm.usage.output_tokens", msg, ta, tb, true))
		}
	}

	// Estimated USD cost inflation.
	costA := llm.EstimateCost(pa.Model, pa.Usage, opts.LLMPricing)
	costB := llm.EstimateCost(pb.Model, pb.Usage, opts.LLMPricing)
	if costA.Estimated && costB.Estimated && costA.TotalUSD > 0 {
		pct := (costB.TotalUSD - costA.TotalUSD) / costA.TotalUSD * 100
		costTh := opts.CostThresholdPct
		if costTh <= 0 {
			costTh = 20
		}
		if pct >= costTh {
			msg := fmt.Sprintf("estimated LLM cost increased by %.1f%% (A $%.6f → B $%.6f, threshold %.1f%%)", pct, costA.TotalUSD, costB.TotalUSD, costTh)
			add(makeFindingFor(ctx, CatCostInflation, "llm.cost.total_usd", msg, costA.TotalUSD, costB.TotalUSD, true))
		}
	}

	// Echoed system instructions / model drift between baseline and candidate.
	if pa.Instructions != pb.Instructions && (pa.Instructions != "" || pb.Instructions != "") {
		msg := "echoed system instructions changed between baseline and candidate"
		add(makeFindingFor(ctx, CatPromptDrift, "llm.prompt.instructions", msg, truncatePreview(pa.Instructions), truncatePreview(pb.Instructions), true))
	}
	if pa.Model != pb.Model && pa.Model != "" && pb.Model != "" {
		msg := fmt.Sprintf("LLM model changed: %s → %s", pa.Model, pb.Model)
		add(makeFindingFor(ctx, CatPromptDrift, "llm.model", msg, pa.Model, pb.Model, false))
	}
	return out
}

func orDash(s string) string {
	if s == "" {
		return "(none)"
	}
	return s
}

func percentileTokens(vals []int) int {
	if len(vals) == 0 {
		return 0
	}
	s := append([]int(nil), vals...)
	sort.Ints(s)
	idx := int(float64(len(s)-1) * 0.95)
	if idx < 0 {
		idx = 0
	}
	if idx >= len(s) {
		idx = len(s) - 1
	}
	return s[idx]
}

func compareLLMTokensP95(run *httpRun, opts Options) []Finding {
	if len(run.aRounds) < 2 && len(run.bRounds) < 2 {
		return nil
	}
	ct := run.ex.ResponseContentType
	if !llm.IsLLMExchange(run.ex.Path, run.ex.RequestContentType, ct, nil) {
		// Path-based check may be enough; body-based detection is done below.
	}
	var aTokens, bTokens []int
	for _, r := range run.aRounds {
		if r.Err != "" || len(r.Body) == 0 {
			continue
		}
		p := parseLLMSide(run.ex, r.Body, headerFirst(r.Headers, "Content-Type"), r.DurationMs, r.TTFTMs)
		if p.Detected {
			if n := p.Usage.OutputTokens; n > 0 {
				aTokens = append(aTokens, n)
			}
		}
	}
	for _, r := range run.bRounds {
		if r.Err != "" || len(r.Body) == 0 {
			continue
		}
		p := parseLLMSide(run.ex, r.Body, headerFirst(r.Headers, "Content-Type"), r.DurationMs, r.TTFTMs)
		if p.Detected {
			if n := p.Usage.OutputTokens; n > 0 {
				bTokens = append(bTokens, n)
			}
		}
	}
	if len(aTokens) < 2 || len(bTokens) < 2 {
		return nil
	}
	pa, pb := percentileTokens(aTokens), percentileTokens(bTokens)
	if pa <= 0 || pb <= pa {
		return nil
	}
	pct := float64(pb-pa) / float64(pa) * 100
	if pct < opts.TokenThresholdPct {
		return nil
	}
	ctx := findingContext{ex: run.ex, template: run.tmpl}
	msg := fmt.Sprintf("P95 output token usage increased by %.1f%% (A P95 %d → B P95 %d, threshold %.1f%%)", pct, pa, pb, opts.TokenThresholdPct)
	return []Finding{makeFindingFor(ctx, CatTokenInflation, "llm.usage.p95_output_tokens", msg, pa, pb, true)}
}

func llmPathIsStream(ex *model.Exchange) bool {
	return ex.Protocol == model.ProtoSSE || strings.Contains(strings.ToLower(ex.ResponseContentType), "text/event-stream")
}
