package diff

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"wiretwin/internal/infer"
	"wiretwin/internal/proxy"
)

type sseCompareResult struct {
	ContentA        string
	ContentB        string
	DoneA           bool
	DoneB           bool
	MetaA           map[string]any
	MetaB           map[string]any
	EventCountA     int
	EventCountB     int
	Findings        []Finding
	EncodingIssueA  bool
	EncodingIssueB  bool
}

type noisePair struct {
	aVal any
	bVal any
	aHas bool
	bHas bool
}

type sseParseResult struct {
	content     string
	done        bool
	eventCount  int
	encodingBad bool
	metaEvents  []map[string]any
	noise       map[string]noisePair
}

func parseSSEForDiff(raw []byte, side string, ctx findingContext, noise *infer.NoiseModel) sseParseResult {
	res := sseParseResult{noise: map[string]noisePair{}}
	events := proxy.ParseSSE(raw)
	res.eventCount = len(events)
	for idx, ev := range events {
		data := strings.TrimSpace(ev.Data)
		if data == "" {
			continue
		}
		if data == "[DONE]" {
			res.done = true
			continue
		}
		if !utf8.ValidString(ev.Data) {
			res.encodingBad = true
		}
		dec := json.NewDecoder(strings.NewReader(ev.Data))
		dec.UseNumber()
		var obj map[string]any
		if err := dec.Decode(&obj); err != nil || obj == nil {
			res.content += ev.Data + "\n"
			continue
		}
		collectSSENoise(obj, fmt.Sprintf("$.sse[%d]", idx), "", ctx, noise, side, res.noise)
		text := extractSSEContent(obj, ev.Event)
		res.content += text
		masked := maskVolatileValue(obj, fmt.Sprintf("$.sse[%d]", idx), "", noise, nil)
		if m, ok := masked.(map[string]any); ok {
			res.metaEvents = append(res.metaEvents, map[string]any{"event": ev.Event, "data": m})
		}
	}
	return res
}

func extractSSEContent(obj map[string]any, sseEvent string) string {
	var b strings.Builder
	if choices, ok := obj["choices"].([]any); ok {
		for _, ch := range choices {
			cm, ok := ch.(map[string]any)
			if !ok {
				continue
			}
			for _, holderKey := range []string{"delta", "message"} {
				if holder, ok := cm[holderKey].(map[string]any); ok {
					appendContentFields(&b, holder)
				}
			}
		}
	}
	if holder, ok := obj["delta"].(map[string]any); ok {
		appendContentFields(&b, holder)
	}
	for _, k := range []string{"content", "text", "response", "token", "completion"} {
		if s, ok := obj[k].(string); ok {
			b.WriteString(s)
		}
	}
	if holder, ok := obj["message"].(map[string]any); ok {
		if content, ok := holder["content"].([]any); ok {
			for _, block := range content {
				if bm, ok := block.(map[string]any); ok {
					if s, ok := bm["text"].(string); ok {
						b.WriteString(s)
					}
				}
			}
		} else if s, ok := holder["content"].(string); ok {
			b.WriteString(s)
		}
	}
	if cb, ok := obj["content_block"].(map[string]any); ok {
		if s, ok := cb["text"].(string); ok {
			b.WriteString(s)
		}
	}
	return b.String()
}

func appendContentFields(b *strings.Builder, holder map[string]any) {
	for _, k := range []string{"content", "text", "reasoning_content", "reasoning", "thinking", "partial_json"} {
		if s, ok := holder[k].(string); ok {
			b.WriteString(s)
		}
	}
}

func collectSSENoise(v any, path, key string, ctx findingContext, noise *infer.NoiseModel, side string, out map[string]noisePair) {
	switch x := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			childPath := path + "." + k
			val := x[k]
			vol := false
			if noise != nil {
				if r, ok := infer.RuleForPath(noise.Rules, childPath); ok {
					vol = r.Action == "ignore"
				} else if noise.IsVolatilePath(childPath) {
					vol = true
				}
			}
			if !vol {
				if ok, _ := infer.AutoVolatile(childPath, k, val); ok {
					vol = true
				}
			}
			if vol {
				switch val.(type) {
				case map[string]any, []any:
					continue
				}
				np := infer.NormalizePath(childPath)
				pair := out[np]
				if side == "a" && !pair.aHas {
					pair.aVal, pair.aHas = val, true
				}
				if side == "b" && !pair.bHas {
					pair.bVal, pair.bHas = val, true
				}
				out[np] = pair
				continue
			}
			collectSSENoise(val, childPath, k, ctx, noise, side, out)
		}
	case []any:
		for i, item := range x {
			collectSSENoise(item, fmt.Sprintf("%s[%d]", path, i), key, ctx, noise, side, out)
		}
	}
}

func maskVolatileValue(v any, path, key string, noise *infer.NoiseModel, collector map[string]noisePair) any {
	vol := false
	if noise != nil {
		if r, ok := infer.RuleForPath(noise.Rules, path); ok {
			vol = r.Action == "ignore"
		} else if noise.IsVolatilePath(path) {
			vol = true
		}
	}
	if !vol {
		if ok, _ := infer.AutoVolatile(path, key, v); ok {
			vol = true
		}
	}
	if vol {
		if collector != nil {
			np := infer.NormalizePath(path)
			if _, exists := collector[np]; !exists {
				collector[np] = noisePair{aVal: v, aHas: true}
			}
		}
		return "<masked>"
	}
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, vv := range x {
			out[k] = maskVolatileValue(vv, path+"."+k, k, noise, collector)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, vv := range x {
			out[i] = maskVolatileValue(vv, fmt.Sprintf("%s[%d]", path, i), key, noise, collector)
		}
		return out
	default:
		return v
	}
}

func buildSSESummary(metaEvents []map[string]any) map[string]any {
	models, objects, types, roles, finishReasons, stopReasons := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	var usage any
	var errors []any
	extra := map[string]any{}
	standard := map[string]bool{
		"id": true, "object": true, "created": true, "model": true, "choices": true, "system_fingerprint": true,
		"usage": true, "type": true, "delta": true, "content": true, "text": true, "role": true, "stop_reason": true,
		"stop_sequence": true, "error": true, "index": true, "completion": true, "message": true, "event": true,
		"content_block": true, "response": true, "token": true,
	}
	for _, me := range metaEvents {
		evName, _ := me["event"].(string)
		if evName != "" {
			types[evName] = true
		}
		data, _ := me["data"].(map[string]any)
		if data == nil {
			continue
		}
		for _, k := range []string{"model", "object", "type"} {
			if s, ok := data[k].(string); ok && s != "" {
				switch k {
				case "model":
					models[s] = true
				case "object":
					objects[s] = true
				case "type":
					types[s] = true
				}
			}
		}
		if u, ok := data["usage"]; ok && u != nil {
			usage = u
		}
		if e, ok := data["error"]; ok && e != nil {
			errors = append(errors, e)
		}
		if sr, ok := data["stop_reason"]; ok && sr != nil {
			stopReasons[scalarString(sr)] = true
		}
		if choices, ok := data["choices"].([]any); ok {
			for _, ch := range choices {
				cm, ok := ch.(map[string]any)
				if !ok {
					continue
				}
				if fr, ok := cm["finish_reason"]; ok && fr != nil {
					finishReasons[scalarString(fr)] = true
				}
				for _, holderKey := range []string{"delta", "message"} {
					if holder, ok := cm[holderKey].(map[string]any); ok {
						if r, ok := holder["role"].(string); ok && r != "" {
							roles[r] = true
						}
					}
				}
			}
		}
		for k, v := range data {
			if standard[k] {
				continue
			}
			if v != nil {
				extra[k] = v
			}
		}
	}
	summary := map[string]any{
		"models":         sortedSet(models),
		"objects":        sortedSet(objects),
		"types":          sortedSet(types),
		"roles":          sortedSet(roles),
		"finish_reasons": sortedSet(finishReasons),
		"stop_reasons":   sortedSet(stopReasons),
		"errors":         errors,
		"extra":          extra,
	}
	if usage != nil {
		summary["usage"] = usage
	}
	return summary
}

func sortedSet(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func compareSSE(aRaw, bRaw []byte, ctx findingContext, noise *infer.NoiseModel, epsilon float64) sseCompareResult {
	pa := parseSSEForDiff(aRaw, "a", ctx, noise)
	pb := parseSSEForDiff(bRaw, "b", ctx, noise)
	res := sseCompareResult{
		ContentA: pa.content, ContentB: pb.content, DoneA: pa.done, DoneB: pb.done,
		EventCountA: pa.eventCount, EventCountB: pb.eventCount, EncodingIssueA: pa.encodingBad, EncodingIssueB: pb.encodingBad,
	}
	res.MetaA = buildSSESummary(pa.metaEvents)
	res.MetaB = buildSSESummary(pb.metaEvents)
	add := func(category, path, msg string, a, b any, breaking, noiseFlag bool) {
		f := makeFinding(ctx.ex, ctx.template, category, path, msg, compactForFinding(a), compactForFinding(b), breaking)
		f.NoiseClassified = noiseFlag
		res.Findings = append(res.Findings, f)
	}
	if pa.encodingBad != pb.encodingBad {
		if pb.encodingBad {
			add(CatEncoding, "stream:utf8", "invalid UTF-8 bytes at SSE chunk boundary (B)", "valid UTF-8", "invalid UTF-8 byte sequence", true, false)
		} else {
			add(CatEncoding, "stream:utf8", "invalid UTF-8 bytes at SSE chunk boundary (A)", "invalid UTF-8 byte sequence", "valid UTF-8", true, false)
		}
	}
	if pa.content != pb.content {
		add(CatValueChange, "$.content", "recombined SSE logical text differs", pa.content, pb.content, true, false)
	}
	if pa.done != pb.done {
		if pa.done && !pb.done {
			add(CatSchemaBreak, "stream:done", "SSE terminator `data: [DONE]` missing in B", true, false, true, false)
		} else {
			add(CatSchemaBreak, "stream:done", "SSE terminator `data: [DONE]` added in B", false, true, true, false)
		}
	}
	metaFindings := CompareJSONValues(res.MetaA, res.MetaB, "$.stream", nil, epsilon, ctx)
	res.Findings = append(res.Findings, metaFindings...)

	// Merge noise observations from both sides.
	allNoise := map[string]noisePair{}
	for p, pr := range pa.noise {
		allNoise[p] = pr
	}
	for p, pr := range pb.noise {
		cur := allNoise[p]
		cur.bVal, cur.bHas = pr.bVal, pr.bHas
		allNoise[p] = cur
	}
	for p, pr := range allNoise {
		if pr.aHas && pr.bHas && valuesEqual(pr.aVal, pr.bVal, epsilon) {
			continue
		}
		if !pr.aHas && !pr.bHas {
			continue
		}
		cat, msg, breaking := CatValueChange, "noise-classified SSE field differs (masked)", true
		if pr.aHas && !pr.bHas {
			cat, msg, breaking = CatSchemaBreak, "noise-classified SSE field missing in B (masked)", true
		} else if !pr.aHas && pr.bHas {
			cat, msg, breaking = CatFieldAdded, "noise-classified SSE field added in B (masked)", false
		} else if jsonKind(pr.aVal) != jsonKind(pr.bVal) {
			cat, msg, breaking = CatTypeDrift, "noise-classified SSE field type drift (masked)", true
		}
		add(cat, p, msg, pr.aVal, pr.bVal, breaking, true)
	}
	return res
}

// SSELogical extracts the recombined logical text and [DONE] terminator flag from an SSE stream.
func SSELogical(raw []byte) (content string, done bool, eventCount int) {
	events := proxy.ParseSSE(raw)
	eventCount = len(events)
	var b strings.Builder
	for _, ev := range events {
		data := strings.TrimSpace(ev.Data)
		if data == "" {
			continue
		}
		if data == "[DONE]" {
			done = true
			continue
		}
		dec := json.NewDecoder(strings.NewReader(ev.Data))
		dec.UseNumber()
		var obj map[string]any
		if err := dec.Decode(&obj); err != nil || obj == nil {
			b.WriteString(ev.Data)
			b.WriteByte('\n')
			continue
		}
		b.WriteString(extractSSEContent(obj, ev.Event))
	}
	return b.String(), done, eventCount
}
