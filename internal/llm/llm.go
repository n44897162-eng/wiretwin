// Package llm parses LLM provider responses (OpenAI Chat Completions / Responses,
// Anthropic Messages, Gemini GenerateContent) in both JSON and SSE streaming
// forms into structured semantic blocks.
package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

type ToolCall struct {
	Index          int    `json:"index"`
	ID             string `json:"id,omitempty"`
	Type           string `json:"type,omitempty"`
	Name           string `json:"name"`
	ArgumentsRaw   string `json:"arguments_raw,omitempty"`
	Arguments      any    `json:"arguments,omitempty"`
	ArgumentsValid bool   `json:"arguments_valid"`
}

type Usage struct {
	InputTokens      int `json:"input_tokens"`
	OutputTokens     int `json:"output_tokens"`
	TotalTokens      int `json:"total_tokens"`
	CacheReadTokens  int `json:"cache_read_tokens,omitempty"`
	CacheWriteTokens int `json:"cache_write_tokens,omitempty"`
	ReasoningTokens  int `json:"reasoning_tokens,omitempty"`
}

type Parsed struct {
	Provider     string        `json:"provider"`
	Protocol     string        `json:"protocol"`
	Model        string        `json:"model,omitempty"`
	Streaming    bool          `json:"streaming"`
	Thinking     string        `json:"thinking,omitempty"`
	Content      string        `json:"content,omitempty"`
	ToolCalls    []ToolCall    `json:"tool_calls,omitempty"`
	FinishReason string        `json:"finish_reason,omitempty"`
	Usage        Usage         `json:"usage"`
	Cost         *CostEstimate `json:"cost,omitempty"`
	Prompt       *PromptInfo   `json:"prompt,omitempty"`
	Instructions string        `json:"instructions,omitempty"`
	EventCount   int           `json:"event_count"`
	TTFTMs       float64       `json:"ttft_ms,omitempty"`
	DurationMs   float64       `json:"duration_ms,omitempty"`
	TPOTMs       float64       `json:"tpot_ms,omitempty"`
	Detected     bool          `json:"detected"`
	Error        string        `json:"error,omitempty"`
}

func (p Parsed) OutputTokens() int {
	if p.Usage.OutputTokens > 0 {
		return p.Usage.OutputTokens
	}
	n := len([]rune(p.Content)) + len([]rune(p.Thinking))
	for _, tc := range p.ToolCalls {
		n += len(tc.ArgumentsRaw)
	}
	if n == 0 {
		return 0
	}
	return (n + 3) / 4
}

type toolState struct {
	id   string
	typ  string
	name string
	args strings.Builder
	obj  any
}

type parser struct {
	out        Parsed
	tools      map[int]*toolState
	order      []int
	text       strings.Builder
	thinking   strings.Builder
	done       bool
	anthropic  bool
	openaiResp bool
}

func newParser() *parser { return &parser{tools: map[int]*toolState{}} }

func (p *parser) tool(index int) *toolState {
	ts := p.tools[index]
	if ts == nil {
		ts = &toolState{}
		p.tools[index] = ts
		p.order = append(p.order, index)
	}
	return ts
}

func (p *parser) finish() Parsed {
	p.out.Thinking = p.thinking.String()
	p.out.Content = p.text.String()
	if len(p.order) > 0 {
		idx := append([]int(nil), p.order...)
		// preserve insertion order but expose stable indexes
		calls := make([]ToolCall, 0, len(idx))
		for i, k := range idx {
			ts := p.tools[k]
			tc := ToolCall{Index: i, ID: ts.id, Type: ts.typ, Name: ts.name}
			if tc.Type == "" {
				tc.Type = "function"
			}
			if ts.obj != nil {
				if b, err := json.Marshal(ts.obj); err == nil {
					tc.ArgumentsRaw = string(b)
					tc.Arguments = ts.obj
					tc.ArgumentsValid = true
				}
			} else {
				tc.ArgumentsRaw = strings.TrimSpace(ts.args.String())
				if tc.ArgumentsRaw == "" {
					tc.ArgumentsValid = true
				} else if json.Valid([]byte(tc.ArgumentsRaw)) {
					_ = json.Unmarshal([]byte(tc.ArgumentsRaw), &tc.Arguments)
					tc.ArgumentsValid = true
				}
			}
			calls = append(calls, tc)
		}
		p.out.ToolCalls = calls
	}
	return p.out
}

func mediaType(ct string) string {
	ct = strings.ToLower(strings.TrimSpace(ct))
	if i := strings.IndexByte(ct, ';'); i >= 0 {
		ct = strings.TrimSpace(ct[:i])
	}
	return ct
}

func looksLikeSSE(body []byte) bool {
	t := bytes.TrimSpace(body)
	return bytes.HasPrefix(t, []byte("data:")) || bytes.HasPrefix(t, []byte("event:")) || bytes.HasPrefix(t, []byte("id:"))
}

// ParseResponse detects and parses an LLM response body. durationMs/ttftMs are
// optional timing inputs used to derive TPOT (time per output token).
func ParseResponse(body []byte, contentType, path string, streaming bool, durationMs, ttftMs float64) Parsed {
	p := newParser()
	p.out.TTFTMs = ttftMs
	p.out.DurationMs = durationMs
	isSSE := streaming || mediaType(contentType) == "text/event-stream" || looksLikeSSE(body)
	p.out.Streaming = isSSE
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return p.finish()
	}
	if isSSE {
		p.parseSSE(trimmed, path)
	} else {
		var obj map[string]any
		if err := json.Unmarshal(trimmed, &obj); err == nil {
			p.handleObject(obj, true, path)
		} else {
			p.out.Error = "response is not valid JSON"
		}
	}
	p.out.Detected = p.out.Detected || p.out.Protocol != ""
	if p.out.Detected {
		if p.out.Provider == "" {
			p.out.Provider = "unknown"
		}
		if p.out.Usage.TotalTokens == 0 {
			p.out.Usage.TotalTokens = p.out.Usage.InputTokens + p.out.Usage.OutputTokens
		}
		outTok := p.out.OutputTokens()
		if outTok > 0 && durationMs > 0 {
			gen := durationMs - ttftMs
			if gen <= 0 {
				gen = durationMs
			}
			p.out.TPOTMs = gen / float64(outTok)
		}
	}
	return p.finish()
}

// DetectPath returns a provider/protocol hint from the URL path.
func DetectPath(path string) (provider, protocol string) {
	p := strings.ToLower(path)
	switch {
	case strings.Contains(p, "/chat/completions"):
		return "openai", "chat_completions"
	case strings.Contains(p, "/responses"):
		return "openai", "responses"
	case strings.Contains(p, "/messages"):
		return "anthropic", "anthropic_messages"
	case strings.Contains(p, ":generatecontent"), strings.Contains(p, ":streamgeneratecontent"), strings.Contains(p, "/models/") && strings.Contains(p, "generatecontent"):
		return "gemini", "gemini_generate_content"
	}
	return "", ""
}

func (p *parser) parseSSE(body []byte, path string) {
	dataLines := []string{}
	flush := func() {
		if len(dataLines) == 0 {
			return
		}
		payload := strings.TrimSpace(strings.Join(dataLines, "\n"))
		dataLines = dataLines[:0]
		if payload == "" || payload == "[DONE]" {
			p.done = true
			return
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(payload), &obj); err != nil {
			return
		}
		p.out.EventCount++
		p.handleObject(obj, false, path)
	}
	for _, rawLine := range strings.Split(string(body), "\n") {
		line := strings.TrimSuffix(rawLine, "\r")
		if line == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, "data:") {
			dataLines = append(dataLines, strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
	}
	flush()
}

func num(v any) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case int:
		return x
	case json.Number:
		i, _ := x.Int64()
		return int(i)
	}
	return 0
}

func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func asMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return nil
}

func asSlice(v any) []any {
	if a, ok := v.([]any); ok {
		return a
	}
	return nil
}

func (p *parser) handleObject(obj map[string]any, final bool, path string) {
	if model := str(obj["model"]); model != "" {
		p.out.Model = model
	}
	// Anthropic SSE events.
	if typ := str(obj["type"]); typ != "" {
		switch typ {
		case "message_start":
			p.out.Detected = true
			p.out.Provider = "anthropic"
			p.out.Protocol = "anthropic_messages"
			if m := asMap(obj["message"]); m != nil {
				if model := str(m["model"]); model != "" {
					p.out.Model = model
				}
				applyAnthropicUsage(&p.out.Usage, asMap(m["usage"]))
				if blocks := asSlice(m["content"]); len(blocks) > 0 {
					p.applyAnthropicBlocks(blocks)
				}
			}
			return
		case "content_block_start":
			p.out.Detected = true
			p.out.Provider = "anthropic"
			p.out.Protocol = "anthropic_messages"
			idx := num(obj["index"])
			cb := asMap(obj["content_block"])
			if cb == nil {
				return
			}
			switch str(cb["type"]) {
			case "thinking":
				if t := str(cb["thinking"]); t != "" {
					p.thinking.WriteString(t)
				}
			case "text":
				if t := str(cb["text"]); t != "" {
					p.text.WriteString(t)
				}
			case "tool_use":
				ts := p.tool(idx)
				ts.id = str(cb["id"])
				ts.name = str(cb["name"])
				ts.typ = "function"
				if in, ok := cb["input"]; ok {
					if m, ok := in.(map[string]any); !ok || len(m) > 0 {
						ts.obj = in
					}
				}
			}
			return
		case "content_block_delta":
			p.out.Detected = true
			idx := num(obj["index"])
			delta := asMap(obj["delta"])
			if delta == nil {
				return
			}
			switch str(delta["type"]) {
			case "thinking_delta":
				p.thinking.WriteString(str(delta["thinking"]))
			case "text_delta":
				p.text.WriteString(str(delta["text"]))
			case "input_json_delta":
				ts := p.tool(idx)
				ts.args.WriteString(str(delta["partial_json"]))
			case "signature_delta":
				// ignore cryptographic signature
			}
			return
		case "content_block_stop":
			return
		case "message_delta":
			if delta := asMap(obj["delta"]); delta != nil {
				if fr := str(delta["stop_reason"]); fr != "" {
					p.out.FinishReason = fr
				}
			}
			applyAnthropicUsage(&p.out.Usage, asMap(obj["usage"]))
			return
		case "message_stop":
			p.done = true
			return
		}
		if strings.HasPrefix(typ, "response.") {
			p.handleResponsesEvent(typ, obj)
			return
		}
	}
	// OpenAI Chat Completions chunks / non-stream.
	if _, ok := obj["choices"]; ok {
		p.out.Detected = true
		if p.out.Protocol == "" {
			p.out.Provider = "openai"
			p.out.Protocol = "chat_completions"
		}
		p.applyOpenAIChat(obj, final)
		return
	}
	// OpenAI Responses non-stream / completed object.
	if _, ok := obj["output"]; ok || str(obj["object"]) == "response" {
		p.out.Detected = true
		if p.out.Protocol == "" {
			p.out.Provider = "openai"
			p.out.Protocol = "responses"
		}
		p.applyOpenAIResponses(obj, final)
		return
	}
	// Anthropic non-stream message.
	if _, ok := obj["content"]; ok && (obj["stop_reason"] != nil || str(obj["type"]) == "message" || asMap(obj["usage"]) != nil) {
		p.out.Detected = true
		if p.out.Protocol == "" {
			p.out.Provider = "anthropic"
			p.out.Protocol = "anthropic_messages"
		}
		if blocks := asSlice(obj["content"]); blocks != nil {
			p.applyAnthropicBlocks(blocks)
		}
		if fr := str(obj["stop_reason"]); fr != "" {
			p.out.FinishReason = fr
		}
		applyAnthropicUsage(&p.out.Usage, asMap(obj["usage"]))
		return
	}
	// Gemini chunks / non-stream.
	if _, ok := obj["candidates"]; ok || obj["usageMetadata"] != nil || obj["promptFeedback"] != nil {
		p.out.Detected = true
		if p.out.Protocol == "" {
			p.out.Provider = "gemini"
			p.out.Protocol = "gemini_generate_content"
		}
		p.applyGemini(obj)
		return
	}
	// Path-based fallback for error/partial payloads.
	if !p.out.Detected {
		if prov, proto := DetectPath(path); prov != "" {
			p.out.Provider, p.out.Protocol, p.out.Detected = prov, proto, true
		}
	}
}

func (p *parser) applyAnthropicBlocks(blocks []any) {
	for _, b := range blocks {
		bm := asMap(b)
		if bm == nil {
			continue
		}
		switch str(bm["type"]) {
		case "thinking":
			p.thinking.WriteString(str(bm["thinking"]))
		case "text":
			p.text.WriteString(str(bm["text"]))
		case "tool_use":
			idx := len(p.order)
			ts := p.tool(idx)
			ts.id = str(bm["id"])
			ts.name = str(bm["name"])
			ts.typ = "function"
			if in, ok := bm["input"]; ok {
				ts.obj = in
			}
		}
	}
}

func applyAnthropicUsage(u *Usage, m map[string]any) {
	if m == nil {
		return
	}
	if v := num(m["input_tokens"]); v > 0 {
		u.InputTokens = v
	}
	if v := num(m["output_tokens"]); v > 0 {
		u.OutputTokens = v
	}
	if v := num(m["cache_read_input_tokens"]); v > 0 {
		u.CacheReadTokens = v
	}
	if v := num(m["cache_creation_input_tokens"]); v > 0 {
		u.CacheWriteTokens = v
	}
	u.TotalTokens = u.InputTokens + u.OutputTokens + u.CacheReadTokens + u.CacheWriteTokens
}

func (p *parser) applyOpenAIChat(obj map[string]any, final bool) {
	if u := asMap(obj["usage"]); u != nil {
		if v := num(u["prompt_tokens"]); v > 0 {
			p.out.Usage.InputTokens = v
		}
		if v := num(u["completion_tokens"]); v > 0 {
			p.out.Usage.OutputTokens = v
		}
		if v := num(u["total_tokens"]); v > 0 {
			p.out.Usage.TotalTokens = v
		}
		if d := asMap(u["prompt_tokens_details"]); d != nil {
			if v := num(d["cached_tokens"]); v > 0 {
				p.out.Usage.CacheReadTokens = v
			}
		}
		if d := asMap(u["completion_tokens_details"]); d != nil {
			if v := num(d["reasoning_tokens"]); v > 0 {
				p.out.Usage.ReasoningTokens = v
			}
		}
	}
	for _, ch := range asSlice(obj["choices"]) {
		cm := asMap(ch)
		if cm == nil {
			continue
		}
		if fr := str(cm["finish_reason"]); fr != "" {
			p.out.FinishReason = fr
		}
		msg := asMap(cm["delta"])
		if msg == nil {
			msg = asMap(cm["message"])
		}
		if msg == nil {
			continue
		}
		if s := str(msg["content"]); s != "" {
			p.text.WriteString(s)
		}
		if s := str(msg["reasoning_content"]); s != "" {
			p.thinking.WriteString(s)
		} else if s := str(msg["reasoning"]); s != "" {
			p.thinking.WriteString(s)
		}
		for _, tcv := range asSlice(msg["tool_calls"]) {
			tm := asMap(tcv)
			if tm == nil {
				continue
			}
			idx := num(tm["index"])
			if tm["index"] == nil {
				idx = len(p.order)
			}
			ts := p.tool(idx)
			if id := str(tm["id"]); id != "" {
				ts.id = id
			}
			if typ := str(tm["type"]); typ != "" {
				ts.typ = typ
			}
			if fn := asMap(tm["function"]); fn != nil {
				if name := str(fn["name"]); name != "" {
					ts.name = name
				}
				if args := str(fn["arguments"]); args != "" {
					ts.args.WriteString(args)
				}
			}
		}
	}
}

func (p *parser) handleResponsesEvent(typ string, obj map[string]any) {
	p.out.Detected = true
	p.out.Provider = "openai"
	p.out.Protocol = "responses"
	switch typ {
	case "response.created", "response.in_progress":
		if resp := asMap(obj["response"]); resp != nil {
			if m := str(resp["model"]); m != "" {
				p.out.Model = m
			}
		}
	case "response.output_text.delta":
		p.text.WriteString(str(obj["delta"]))
	case "response.reasoning_summary_text.delta", "response.reasoning_text.delta":
		p.thinking.WriteString(str(obj["delta"]))
	case "response.output_item.added":
		if item := asMap(obj["item"]); item != nil && str(item["type"]) == "function_call" {
			idx := num(obj["output_index"])
			ts := p.tool(idx)
			ts.id = str(item["call_id"])
			ts.name = str(item["name"])
			ts.typ = "function"
		}
	case "response.function_call_arguments.delta":
		idx := num(obj["output_index"])
		ts := p.tool(idx)
		ts.args.WriteString(str(obj["delta"]))
	case "response.completed", "response.incomplete", "response.failed":
		if resp := asMap(obj["response"]); resp != nil {
			p.applyOpenAIResponses(resp, false)
		}
	}
}

func (p *parser) applyOpenAIResponses(obj map[string]any, final bool) {
	if m := str(obj["model"]); m != "" {
		p.out.Model = m
	}
	if inst := str(obj["instructions"]); inst != "" {
		p.out.Instructions = inst
	}
	if u := asMap(obj["usage"]); u != nil {
		if v := num(u["input_tokens"]); v > 0 {
			p.out.Usage.InputTokens = v
		}
		if v := num(u["output_tokens"]); v > 0 {
			p.out.Usage.OutputTokens = v
		}
		if v := num(u["total_tokens"]); v > 0 {
			p.out.Usage.TotalTokens = v
		}
		if d := asMap(u["input_tokens_details"]); d != nil {
			if v := num(d["cached_tokens"]); v > 0 {
				p.out.Usage.CacheReadTokens = v
			}
		}
		if d := asMap(u["output_tokens_details"]); d != nil {
			if v := num(d["reasoning_tokens"]); v > 0 {
				p.out.Usage.ReasoningTokens = v
			}
		}
	}
	if st := str(obj["status"]); st != "" {
		switch st {
		case "incomplete":
			if det := asMap(obj["incomplete_details"]); det != nil && str(det["reason"]) == "max_output_tokens" {
				p.out.FinishReason = "length"
			} else {
				p.out.FinishReason = "incomplete"
			}
		case "failed":
			p.out.FinishReason = "error"
		case "completed":
			if p.out.FinishReason == "" {
				p.out.FinishReason = "stop"
			}
		}
	}
	if s := str(obj["output_text"]); s != "" && p.text.Len() == 0 {
		p.text.WriteString(s)
	}
	for _, ov := range asSlice(obj["output"]) {
		om := asMap(ov)
		if om == nil {
			continue
		}
		switch str(om["type"]) {
		case "reasoning":
			for _, sv := range asSlice(om["summary"]) {
				if sm := asMap(sv); sm != nil {
					if t := str(sm["text"]); t != "" && !strings.Contains(p.thinking.String(), t) {
						p.thinking.WriteString(t)
					}
				}
			}
		case "message":
			for _, cv := range asSlice(om["content"]) {
				cm := asMap(cv)
				if cm == nil {
					continue
				}
				if t := str(cm["text"]); t != "" && p.text.Len() == 0 {
					p.text.WriteString(t)
				}
			}
		case "function_call":
			idx := len(p.order)
			// If streaming created a tool with the same call_id, merge into it.
			found := -1
			callID := str(om["call_id"])
			for k, ts := range p.tools {
				if callID != "" && ts.id == callID {
					found = k
					break
				}
			}
			if found >= 0 {
				idx = found
			}
			ts := p.tool(idx)
			if callID != "" {
				ts.id = callID
			}
			ts.name = str(om["name"])
			ts.typ = "function"
			args := str(om["arguments"])
			if args != "" && (ts.args.Len() == 0 || !final) {
				if ts.args.Len() == 0 {
					ts.args.WriteString(args)
				}
			}
		}
	}
}

func (p *parser) applyGemini(obj map[string]any) {
	if m := str(obj["modelVersion"]); m != "" {
		p.out.Model = m
	}
	if um := asMap(obj["usageMetadata"]); um != nil {
		if v := num(um["promptTokenCount"]); v > 0 {
			p.out.Usage.InputTokens = v
		}
		if v := num(um["candidatesTokenCount"]); v > 0 {
			p.out.Usage.OutputTokens = v
		}
		if v := num(um["totalTokenCount"]); v > 0 {
			p.out.Usage.TotalTokens = v
		}
		if v := num(um["cachedContentTokenCount"]); v > 0 {
			p.out.Usage.CacheReadTokens = v
		}
		if v := num(um["thoughtsTokenCount"]); v > 0 {
			p.out.Usage.ReasoningTokens = v
		}
	}
	for _, cv := range asSlice(obj["candidates"]) {
		cm := asMap(cv)
		if cm == nil {
			continue
		}
		if fr := str(cm["finishReason"]); fr != "" {
			p.out.FinishReason = fr
		}
		content := asMap(cm["content"])
		if content == nil {
			continue
		}
		for _, pv := range asSlice(content["parts"]) {
			pm := asMap(pv)
			if pm == nil {
				continue
			}
			if fc := asMap(pm["functionCall"]); fc != nil {
				idx := len(p.order)
				ts := p.tool(idx)
				ts.id = fmt.Sprintf("call_%d", idx+1)
				ts.name = str(fc["name"])
				ts.typ = "function"
				if args, ok := fc["args"]; ok {
					ts.obj = args
				}
				continue
			}
			if t := str(pm["text"]); t != "" {
				if thought, _ := pm["thought"].(bool); thought {
					p.thinking.WriteString(t)
				} else {
					p.text.WriteString(t)
				}
			}
		}
	}
}

// IsLLMExchange reports whether an exchange looks like an LLM API call.
func IsLLMExchange(path, reqCT, respCT string, respBody []byte) bool {
	if prov, _ := DetectPath(path); prov != "" {
		return true
	}
	ct := mediaType(respCT)
	if ct == "text/event-stream" {
		if bytes.Contains(respBody, []byte(`"choices"`)) || bytes.Contains(respBody, []byte(`"usageMetadata"`)) || bytes.Contains(respBody, []byte(`"message_start"`)) || bytes.Contains(respBody, []byte(`"response.output_text`)) {
			return true
		}
	}
	if strings.Contains(mediaType(reqCT), "json") || ct == "application/json" {
		if bytes.Contains(respBody, []byte(`"choices"`)) || bytes.Contains(respBody, []byte(`"candidates"`)) || bytes.Contains(respBody, []byte(`"usageMetadata"`)) || bytes.Contains(respBody, []byte(`"stop_reason"`)) || bytes.Contains(respBody, []byte(`"object":"response"`)) {
			return true
		}
	}
	return false
}
