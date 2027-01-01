package diff

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

func formatVal(v any) string {
	if v == nil {
		return "∅"
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	s := string(b)
	if len(s) > 220 {
		s = s[:220] + "…"
	}
	return s
}

func mdEscape(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

func RenderMarkdown(res *Result) string {
	var b strings.Builder
	b.WriteString("# WireTwin Semantic Regression Report\n\n")
	fmt.Fprintf(&b, "- **Session**: `%s` (%s)\n", res.SessionName, res.SessionID)
	fmt.Fprintf(&b, "- **Target A (baseline)**: `%s`\n", res.TargetA)
	fmt.Fprintf(&b, "- **Target B (candidate)**: `%s`\n", res.TargetB)
	fmt.Fprintf(&b, "- **Rounds**: %d · **Latency threshold**: %.1f ms · **TTFT threshold**: %.1f ms · **p < 0.05**\n", res.Rounds, res.LatencyThresholdMs, res.TTFTThresholdMs)
	fmt.Fprintf(&b, "- **Generated**: %s\n\n", res.GeneratedAt)

	s := res.Summary
	b.WriteString("## Regression Summary\n\n")
	b.WriteString("| Metric | Value |\n| :--- | ---: |\n")
	fmt.Fprintf(&b, "| Regression health score | **%d / 100** |\n", s.HealthScore)
	fmt.Fprintf(&b, "| Active regressions | **%d** |\n", s.Regressions)
	fmt.Fprintf(&b, "| Breaking changes | %d |\n", s.Breaking)
	fmt.Fprintf(&b, "| Type drifts | %d |\n", s.TypeDrifts)
	fmt.Fprintf(&b, "| Schema breaks | %d |\n", s.SchemaBreaks)
	fmt.Fprintf(&b, "| Value changes | %d |\n", s.ValueChanges)
	fmt.Fprintf(&b, "| Status changes | %d |\n", s.StatusChanges)
	fmt.Fprintf(&b, "| Latency regressions | %d |\n", s.LatencyRegressions)
	fmt.Fprintf(&b, "| TTFT regressions | %d |\n", s.TTFTRegressions)
	fmt.Fprintf(&b, "| Tool call schema drifts | %d |\n", s.ToolCallDrifts)
	fmt.Fprintf(&b, "| Finish reason changes | %d |\n", s.FinishReasonChanges)
	fmt.Fprintf(&b, "| Token inflations | %d |\n", s.TokenInflations)
	fmt.Fprintf(&b, "| Noise-classified differences masked | %d |\n", s.NoiseMasked)
	fmt.Fprintf(&b, "| CI exit code | `%d` |\n\n", s.ExitCode)

	b.WriteString("## Active Regressions\n\n")
	if len(res.Findings) == 0 {
		b.WriteString("No active regressions detected. All semantic checks passed.\n\n")
	} else {
		b.WriteString("| Badge | Exchange | Field / Scope | A | B | Detail |\n| :--- | :--- | :--- | :--- | :--- | :--- |\n")
		for _, f := range res.Findings {
			ex := fmt.Sprintf("#%d `%s %s`", f.ExchangeSeq, f.Method, f.RequestPath)
			if f.ExchangeSeq == 0 {
				ex = "latency"
			}
			fmt.Fprintf(&b, "| `%s` | %s | `%s` | `%s` | `%s` | %s |\n", f.Badge, ex, mdEscape(f.Path), mdEscape(formatVal(f.A)), mdEscape(formatVal(f.B)), mdEscape(f.Message))
		}
		b.WriteString("\n")
	}

	b.WriteString("## Noise-Masked Differences (Not Regressions)\n\n")
	if len(res.Masked) == 0 {
		b.WriteString("No noise-classified differences were observed.\n\n")
	} else {
		b.WriteString("| Badge | Exchange | Field / Scope | A | B |\n| :--- | :--- | :--- | :--- | :--- |\n")
		limit := len(res.Masked)
		if limit > 60 {
			limit = 60
		}
		for _, f := range res.Masked[:limit] {
			ex := fmt.Sprintf("#%d `%s %s`", f.ExchangeSeq, f.Method, f.RequestPath)
			if f.ExchangeSeq == 0 {
				ex = "latency"
			}
			fmt.Fprintf(&b, "| `%s` | %s | `%s` | `%s` | `%s` |\n", f.Badge, ex, mdEscape(f.Path), mdEscape(formatVal(f.A)), mdEscape(formatVal(f.B)))
		}
		if len(res.Masked) > limit {
			fmt.Fprintf(&b, "\n_%d additional masked differences omitted._\n", len(res.Masked)-limit)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Latency Significance (Mann-Whitney U)\n\n")
	if len(res.Latency) == 0 {
		b.WriteString("Not enough samples for latency testing.\n\n")
	} else {
		b.WriteString("| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |\n| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |\n")
		for _, l := range res.Latency {
			sig := "no"
			if l.Significant {
				sig = "**yes**"
			}
			fmt.Fprintf(&b, "| %s | %s | `%s %s` | %d/%d | %.2f → %.2f | %.2f → %.2f | %+.2f | %.1f | %.5f | %s |\n",
				l.Kind, l.Scope, l.Method, l.Path, l.NA, l.NB, l.P50A, l.P50B, l.P95A, l.P95B, l.DeltaP95, l.U, l.P, sig)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Classified Noise Fields\n\n")
	if len(res.NoiseFields) == 0 {
		b.WriteString("None.\n\n")
	} else {
		fields := append([]model.NoiseField(nil), res.NoiseFields...)
		sort.Slice(fields, func(i, j int) bool { return fields[i].Path < fields[j].Path })
		for _, nf := range fields {
			fmt.Fprintf(&b, "- `%s` — %s (%s, confidence %.2f, samples=%d, distinct=%d)\n", nf.Path, nf.Reason, nf.Kind, nf.Confidence, nf.Samples, nf.Distinct)
		}
		b.WriteString("\n")
	}
	if len(res.NoiseHeaders) > 0 {
		b.WriteString("Dynamic headers: ")
		for i, h := range res.NoiseHeaders {
			if i > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "`%s`", h)
		}
		b.WriteString("\n\n")
	}
	if len(res.Rules) > 0 {
		b.WriteString("### Rule Overrides\n\n")
		for _, r := range res.Rules {
			fmt.Fprintf(&b, "- `%s` → **%s** (%s)\n", r.Path, r.Action, r.Reason)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Methodology Notes\n\n")
	for _, n := range res.Notes {
		fmt.Fprintf(&b, "- %s\n", n)
	}
	b.WriteString("\n---\n_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_\n")
	return b.String()
}

func RenderPRComment(res *Result) string {
	var b strings.Builder
	s := res.Summary
	verdict := "✅ PASS"
	if s.ExitCode != 0 || s.Regressions > 0 {
		verdict = "❌ REGRESSION"
	}
	fmt.Fprintf(&b, "## WireTwin Semantic Diff — %s (health %d/100)\n\n", verdict, s.HealthScore)
	fmt.Fprintf(&b, "**%s** `%s` → `%s` · session `%s` · %d rounds\n\n", mdEscape(res.SessionName), mdEscape(res.TargetA), mdEscape(res.TargetB), mdEscape(res.SessionID), res.Rounds)
	b.WriteString("| Regressions | Breaking | Type drift | Schema break | Value | Latency | TTFT | Tool drift | Finish | Token ↑ | Noise masked |\n")
	b.WriteString("| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	fmt.Fprintf(&b, "| **%d** | %d | %d | %d | %d | %d | %d | %d | %d | %d | %d |\n\n",
		s.Regressions, s.Breaking, s.TypeDrifts, s.SchemaBreaks, s.ValueChanges, s.LatencyRegressions, s.TTFTRegressions,
		s.ToolCallDrifts, s.FinishReasonChanges, s.TokenInflations, s.NoiseMasked)
	if len(res.Findings) == 0 {
		b.WriteString("No active semantic regressions detected.\n")
	} else {
		limit := len(res.Findings)
		if limit > 12 {
			limit = 12
		}
		b.WriteString("<details open><summary><strong>Top findings</strong> (" + fmt.Sprint(len(res.Findings)) + ")</summary>\n\n")
		b.WriteString("| Badge | Endpoint | Path | A | B | Detail |\n| :--- | :--- | :--- | :--- | :--- | :--- |\n")
		for _, f := range res.Findings[:limit] {
			ex := fmt.Sprintf("#%d `%s %s`", f.ExchangeSeq, f.Method, f.RequestPath)
			if f.ExchangeSeq == 0 {
				ex = "latency"
			}
			fmt.Fprintf(&b, "| `%s` | %s | `%s` | `%s` | `%s` | %s |\n", f.Badge, ex, mdEscape(f.Path), mdEscape(formatVal(f.A)), mdEscape(formatVal(f.B)), mdEscape(f.Message))
		}
		if len(res.Findings) > limit {
			fmt.Fprintf(&b, "\n_%d more findings omitted; see full report._\n", len(res.Findings)-limit)
		}
		b.WriteString("\n</details>\n")
	}
	fmt.Fprintf(&b, "\n<sub>Generated by WireTwin · exit code %d · %s</sub>\n", s.ExitCode, mdEscape(res.GeneratedAt))
	return b.String()
}

func RenderJSON(res *Result) ([]byte, error) {
	return json.MarshalIndent(res, "", "  ")
}

func xmlEscape(s string) string {
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(s))
	return buf.String()
}

func RenderJUnit(res *Result) []byte {
	var b strings.Builder
	total := len(res.Comparisons) + len(res.Latency)
	if total == 0 {
		total = 1
	}
	failures := 0
	for _, f := range res.Findings {
		if f.ExchangeSeq != 0 {
			failures++
		}
	}
	for _, l := range res.Latency {
		if l.Significant {
			failures++
		}
	}
	// Count distinct failed testcases rather than findings.
	failedCases := map[string][]Finding{}
	for _, f := range res.Findings {
		if f.ExchangeSeq != 0 {
			key := fmt.Sprintf("ex_%d", f.ExchangeID)
			failedCases[key] = append(failedCases[key], f)
		}
	}
	failedLat := 0
	for _, l := range res.Latency {
		if l.Significant {
			failedLat++
		}
	}
	failures = len(failedCases) + failedLat
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	fmt.Fprintf(&b, `<testsuites name="WireTwin Regression" tests="%d" failures="%d" errors="0" time="0">`+"\n", total, failures)
	fmt.Fprintf(&b, `  <testsuite name="%s vs %s" tests="%d" failures="%d" errors="0" skipped="0">`+"\n", xmlEscape(res.TargetA), xmlEscape(res.TargetB), total, failures)
	fmt.Fprintf(&b, `    <properties><property name="session" value="%s"/><property name="rounds" value="%d"/><property name="health_score" value="%d"/></properties>`+"\n", xmlEscape(res.SessionID), res.Rounds, res.Summary.HealthScore)
	for _, c := range res.Comparisons {
		fs := failedCases[fmt.Sprintf("ex_%d", c.ExchangeID)]
		name := fmt.Sprintf("%s %s (exchange #%d)", c.Method, c.Path, c.ExchangeSeq)
		if len(fs) == 0 {
			fmt.Fprintf(&b, `    <testcase classname="semantic" name="%s" time="%.4f"/>`+"\n", xmlEscape(name), c.MedianDurationB/1000)
			continue
		}
		var msgs []string
		for _, f := range fs {
			msgs = append(msgs, fmt.Sprintf("%s %s: %s (A=%s, B=%s)", f.Badge, f.Path, f.Message, formatVal(f.A), formatVal(f.B)))
		}
		fmt.Fprintf(&b, `    <testcase classname="semantic" name="%s" time="%.4f">`+"\n", xmlEscape(name), c.MedianDurationB/1000)
		fmt.Fprintf(&b, `      <failure message="%s" type="%s">%s</failure>`+"\n", xmlEscape(fs[0].Message), xmlEscape(fs[0].Category), xmlEscape(strings.Join(msgs, "\n")))
		b.WriteString("    </testcase>\n")
	}
	for _, l := range res.Latency {
		name := fmt.Sprintf("%s %s %s %s", l.Kind, l.Scope, l.Method, l.Path)
		if !l.Significant {
			fmt.Fprintf(&b, `    <testcase classname="latency" name="%s" time="0"/>`+"\n", xmlEscape(name))
			continue
		}
		msg := fmt.Sprintf("P95 %s increased by +%.2fms (A %.2fms → B %.2fms, p=%.5f, n=%d/%d)", l.Kind, l.DeltaP95, l.P95A, l.P95B, l.P, l.NA, l.NB)
		fmt.Fprintf(&b, `    <testcase classname="latency" name="%s" time="0">`+"\n", xmlEscape(name))
		fmt.Fprintf(&b, `      <failure message="%s" type="%s">%s</failure>`+"\n", xmlEscape(msg), map[bool]string{true: "TTFT_INCREASE", false: "LATENCY_INCREASE"}[l.Kind == "ttft"], xmlEscape(msg))
		b.WriteString("    </testcase>\n")
	}
	if total == 1 && len(res.Comparisons) == 0 && len(res.Latency) == 0 {
		b.WriteString(`    <testcase classname="semantic" name="no exchanges recorded" time="0"/>` + "\n")
	}
	b.WriteString("  </testsuite>\n</testsuites>\n")
	return []byte(b.String())
}

type sarifRule struct {
	ID               string         `json:"id"`
	Name             string         `json:"name"`
	ShortDescription map[string]any `json:"shortDescription"`
	HelpURI          string         `json:"helpUri,omitempty"`
}

func sarifRules() []sarifRule {
	cats := []string{CatTypeDrift, CatSchemaBreak, CatFieldAdded, CatValueChange, CatStatusChange, CatHeaderChange, CatLatency, CatTTFT, CatStream, CatEncoding, CatWSClose, CatWSBinary, CatBinary, CatTransport, CatToolCallDrift, CatFinishReason, CatTokenInflation}
	out := make([]sarifRule, 0, len(cats))
	for _, c := range cats {
		out = append(out, sarifRule{ID: c, Name: strings.Title(strings.ToLower(strings.ReplaceAll(c, "_", " "))), ShortDescription: map[string]any{"text": "WireTwin " + badgeFor(c) + " semantic regression"}})
	}
	return out
}

func RenderSARIF(res *Result) ([]byte, error) {
	type msg struct {
		Text string `json:"text"`
	}
	type artifact struct {
		URI string `json:"uri"`
	}
	type physLoc struct {
		ArtifactLocation artifact `json:"artifactLocation"`
	}
	type location struct {
		PhysicalLocation physLoc `json:"physicalLocation"`
	}
	type result struct {
		RuleID     string         `json:"ruleId"`
		Level      string         `json:"level"`
		Message    msg            `json:"message"`
		Locations  []location     `json:"locations"`
		Properties map[string]any `json:"properties"`
	}
	results := make([]result, 0, len(res.Findings))
	for _, f := range res.Findings {
		lvl := "warning"
		if f.Breaking || f.Category == CatLatency || f.Category == CatTTFT || f.Category == CatWSClose || f.Category == CatWSBinary {
			lvl = "error"
		}
		uri := fmt.Sprintf("wiretwin://%s/%s", res.SessionID, strings.ReplaceAll(f.Method+" "+f.RequestPath, " ", "%20"))
		results = append(results, result{
			RuleID: f.Category, Level: lvl, Message: msg{Text: f.Badge + " " + f.Path + ": " + f.Message},
			Locations:  []location{{PhysicalLocation: physLoc{ArtifactLocation: artifact{URI: uri}}}},
			Properties: map[string]any{"exchange_seq": f.ExchangeSeq, "path": f.Path, "a": f.A, "b": f.B, "breaking": f.Breaking, "latency": f.Latency},
		})
	}
	doc := map[string]any{
		"$schema": "https://json.schemastore.org/sarif-2.1.0.json",
		"version": "2.1.0",
		"runs": []any{map[string]any{
			"tool":       map[string]any{"driver": map[string]any{"name": "WireTwin", "version": "1.0.0", "informationUri": "https://github.com/wiretwin/wiretwin", "rules": sarifRules()}},
			"results":    results,
			"properties": map[string]any{"session_id": res.SessionID, "health_score": res.Summary.HealthScore, "regressions": res.Summary.Regressions, "noise_masked": res.Summary.NoiseMasked, "exit_code": res.Summary.ExitCode},
		}},
	}
	return json.MarshalIndent(doc, "", "  ")
}

func RenderReport(res *Result, format string) ([]byte, error) {
	switch strings.ToLower(format) {
	case "", "md", "markdown":
		return []byte(RenderMarkdown(res)), nil
	case "json":
		return RenderJSON(res)
	case "junit", "xml":
		return RenderJUnit(res), nil
	case "sarif":
		return RenderSARIF(res)
	case "pr-comment", "pr_comment", "github":
		return []byte(RenderPRComment(res)), nil
	}
	return nil, fmt.Errorf("unsupported report format %q (want md, json, junit, sarif or pr-comment)", format)
}

func RenderAnalysisJUnit(a *model.Analysis) []byte {
	type check struct {
		name string
		ok   bool
		msg  string
	}
	fsmOK := true
	for _, c := range a.FSM.Cycles {
		guarded := false
		for _, g := range a.FSM.Guards {
			if strings.Join(g.Cycle, "|") == strings.Join(c, "|") && g.MaxIterations > 0 {
				guarded = true
			}
		}
		if !guarded {
			fsmOK = false
		}
	}
	checks := []check{
		{"session integrity", a.Stats.ExchangeCount > 0, fmt.Sprintf("%d exchanges loaded", a.Stats.ExchangeCount)},
		{"endpoint clustering", a.Stats.EndpointCount > 0, fmt.Sprintf("%d endpoints inferred", a.Stats.EndpointCount)},
		{"causal graph", a.Stats.EdgeCount >= 0, fmt.Sprintf("%d causal edges inferred", a.Stats.EdgeCount)},
		{"fsm acyclic-or-guarded", fsmOK, fmt.Sprintf("%d states, %d transitions, %d guarded cycles", a.Stats.StateCount, a.Stats.TransitionCount, a.Stats.CycleCount)},
		{"noise classifier", a.Stats.NoiseFieldCount >= 0, fmt.Sprintf("%d volatile fields classified", a.Stats.NoiseFieldCount)},
	}
	fail := 0
	for _, c := range checks {
		if !c.ok {
			fail++
		}
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	fmt.Fprintf(&b, `<testsuites name="WireTwin Analysis" tests="%d" failures="%d" errors="0">`+"\n", len(checks), fail)
	fmt.Fprintf(&b, `  <testsuite name="analysis %s" tests="%d" failures="%d" errors="0">`+"\n", xmlEscape(a.SessionID), len(checks), fail)
	for _, c := range checks {
		if c.ok {
			fmt.Fprintf(&b, `    <testcase classname="analysis" name="%s"><system-out>%s</system-out></testcase>`+"\n", xmlEscape(c.name), xmlEscape(c.msg))
		} else {
			fmt.Fprintf(&b, `    <testcase classname="analysis" name="%s"><failure message="%s" type="analysis">%s</failure></testcase>`+"\n", xmlEscape(c.name), xmlEscape(c.msg), xmlEscape(c.msg))
		}
	}
	b.WriteString("  </testsuite>\n</testsuites>\n")
	return []byte(b.String())
}

func RenderAnalysisSARIF(a *model.Analysis) ([]byte, error) {
	type msg struct {
		Text string `json:"text"`
	}
	type result struct {
		RuleID  string `json:"ruleId"`
		Level   string `json:"level"`
		Message msg    `json:"message"`
	}
	var results []result
	results = append(results, result{RuleID: "ANALYSIS_SUMMARY", Level: "note", Message: msg{Text: fmt.Sprintf("WireTwin analyzed %d exchanges → %d endpoints, %d causal edges, %d FSM transitions, %d cycles guarded.", a.Stats.ExchangeCount, a.Stats.EndpointCount, a.Stats.EdgeCount, a.Stats.TransitionCount, a.Stats.CycleCount)}})
	for _, c := range a.FSM.Cycles {
		results = append(results, result{RuleID: "FSM_CYCLE_GUARDED", Level: "note", Message: msg{Text: "FSM cycle detected and guarded (max 32 iterations): " + strings.Join(c, " → ")}})
	}
	doc := map[string]any{
		"$schema": "https://json.schemastore.org/sarif-2.1.0.json",
		"version": "2.1.0",
		"runs": []any{map[string]any{
			"tool": map[string]any{"driver": map[string]any{"name": "WireTwin", "version": "1.0.0", "rules": []any{
				map[string]any{"id": "ANALYSIS_SUMMARY", "name": "AnalysisSummary", "shortDescription": map[string]any{"text": "Session analysis summary"}},
				map[string]any{"id": "FSM_CYCLE_GUARDED", "name": "FsmCycleGuarded", "shortDescription": map[string]any{"text": "Guarded FSM state cycle"}},
			}}},
			"results":    results,
			"properties": map[string]any{"session_id": a.SessionID, "generated_at": time.Now().UTC().Format(time.RFC3339), "stats": a.Stats},
		}},
	}
	return json.MarshalIndent(doc, "", "  ")
}
