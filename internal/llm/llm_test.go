package llm

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestOpenAIChatStreamingToolCallsAndUsage(t *testing.T) {
	sse := strings.Join([]string{
		`data: {"model":"gpt-4o","choices":[{"delta":{"role":"assistant","reasoning_content":"think "}}]}`,
		`data: {"choices":[{"delta":{"reasoning_content":"hard"}}]}`,
		`data: {"choices":[{"delta":{"content":"你好"}}]}`,
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Sha"}}]}}]}`,
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"nghai\"}"}}]}}]}`,
		`data: {"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
		`data: {"choices":[],"usage":{"prompt_tokens":120,"completion_tokens":30,"total_tokens":150,"completion_tokens_details":{"reasoning_tokens":8}}}`,
		`data: [DONE]`,
	}, "\n\n")
	p := ParseResponse([]byte(sse), "text/event-stream", "/v1/chat/completions", true, 500, 100)
	if !p.Detected || p.Protocol != "chat_completions" || p.Provider != "openai" || !p.Streaming {
		t.Fatalf("detection mismatch: %+v", p)
	}
	if p.Thinking != "think hard" || p.Content != "你好" || p.FinishReason != "tool_calls" || p.Model != "gpt-4o" {
		t.Fatalf("semantic mismatch: %+v", p)
	}
	if len(p.ToolCalls) != 1 || p.ToolCalls[0].Name != "get_weather" || !p.ToolCalls[0].ArgumentsValid {
		t.Fatalf("tool calls mismatch: %+v", p.ToolCalls)
	}
	if p.ToolCalls[0].ArgumentsRaw != `{"city":"Shanghai"}` {
		t.Fatalf("args = %q", p.ToolCalls[0].ArgumentsRaw)
	}
	if p.Usage.InputTokens != 120 || p.Usage.OutputTokens != 30 || p.Usage.ReasoningTokens != 8 || p.Usage.TotalTokens != 150 {
		t.Fatalf("usage = %+v", p.Usage)
	}
	if p.TPOTMs <= 0 {
		t.Fatalf("TPOT should be positive: %+v", p)
	}
}

func TestAnthropicMessagesStreamingThinkingAndTools(t *testing.T) {
	sse := strings.Join([]string{
		`event: message_start`,
		`data: {"type":"message_start","message":{"model":"claude-3-7-sonnet","usage":{"input_tokens":50,"cache_read_input_tokens":20,"output_tokens":1}}}`,
		`event: content_block_start`,
		`data: {"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":""}}`,
		`event: content_block_delta`,
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"plan"}}`,
		`event: content_block_start`,
		`data: {"type":"content_block_start","index":1,"content_block":{"type":"text","text":""}}`,
		`event: content_block_delta`,
		`data: {"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":"Hi "}}`,
		`event: content_block_start`,
		`data: {"type":"content_block_start","index":2,"content_block":{"type":"tool_use","id":"toolu_1","name":"lookup","input":{}}}`,
		`event: content_block_delta`,
		`data: {"type":"content_block_delta","index":2,"delta":{"type":"input_json_delta","partial_json":"{\"q\":\"wire\"}"}}`,
		`event: message_delta`,
		`data: {"type":"message_delta","delta":{"stop_reason":"tool_use"},"usage":{"output_tokens":42}}`,
		`event: message_stop`,
		`data: {"type":"message_stop"}`,
	}, "\n\n")
	p := ParseResponse([]byte(sse), "text/event-stream", "/v1/messages", true, 800, 120)
	if !p.Detected || p.Protocol != "anthropic_messages" || p.Provider != "anthropic" {
		t.Fatalf("detection: %+v", p)
	}
	if p.Thinking != "plan" || p.Content != "Hi " || p.FinishReason != "tool_use" {
		t.Fatalf("semantics: %+v", p)
	}
	if len(p.ToolCalls) != 1 || p.ToolCalls[0].Name != "lookup" || p.ToolCalls[0].ArgumentsRaw != `{"q":"wire"}` || !p.ToolCalls[0].ArgumentsValid {
		t.Fatalf("tool: %+v", p.ToolCalls)
	}
	if p.Usage.InputTokens != 50 || p.Usage.CacheReadTokens != 20 || p.Usage.OutputTokens != 42 {
		t.Fatalf("usage: %+v", p.Usage)
	}
}

func TestGeminiAndOpenAIResponsesNonStream(t *testing.T) {
	gem := map[string]any{
		"candidates": []any{map[string]any{
			"finishReason": "STOP",
			"content": map[string]any{"parts": []any{
				map[string]any{"thought": true, "text": "reasoning"},
				map[string]any{"text": "answer"},
				map[string]any{"functionCall": map[string]any{"name": "calc", "args": map[string]any{"x": 1}}},
			}},
		}},
		"usageMetadata": map[string]any{"promptTokenCount": 10, "candidatesTokenCount": 5, "totalTokenCount": 15, "thoughtsTokenCount": 2},
	}
	b, _ := json.Marshal(gem)
	p := ParseResponse(b, "application/json", "/v1beta/models/gemini-2.5:generateContent", false, 200, 50)
	if p.Protocol != "gemini_generate_content" || p.Thinking != "reasoning" || p.Content != "answer" || p.FinishReason != "STOP" || len(p.ToolCalls) != 1 || p.ToolCalls[0].Name != "calc" || !p.ToolCalls[0].ArgumentsValid {
		t.Fatalf("gemini: %+v", p)
	}
	if p.Usage.InputTokens != 10 || p.Usage.OutputTokens != 5 || p.Usage.ReasoningTokens != 2 {
		t.Fatalf("gemini usage: %+v", p.Usage)
	}

	resp := map[string]any{
		"object": "response", "status": "completed", "model": "gpt-4.1",
		"output": []any{
			map[string]any{"type": "reasoning", "summary": []any{map[string]any{"type": "summary_text", "text": "r"}}},
			map[string]any{"type": "message", "content": []any{map[string]any{"type": "output_text", "text": "hello"}}},
			map[string]any{"type": "function_call", "call_id": "call_9", "name": "search", "arguments": `{"q":"x"}`},
		},
		"usage": map[string]any{"input_tokens": 7, "output_tokens": 3, "total_tokens": 10},
	}
	b, _ = json.Marshal(resp)
	p = ParseResponse(b, "application/json", "/v1/responses", false, 150, 30)
	if p.Protocol != "responses" || p.Thinking != "r" || p.Content != "hello" || p.FinishReason != "stop" || len(p.ToolCalls) != 1 || p.ToolCalls[0].Name != "search" || p.ToolCalls[0].ArgumentsRaw != `{"q":"x"}` {
		t.Fatalf("responses: %+v", p)
	}
}

func TestInvalidToolArgumentsDetected(t *testing.T) {
	bad := `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"c1","function":{"name":"write","arguments":"{\"path\":\"a\""}}]},"finish_reason":"length"}]}`
	p := ParseResponse([]byte(bad), "text/event-stream", "/v1/chat/completions", true, 100, 10)
	if p.Detected || p.Protocol == "" {
		// Streaming chunk is detected; arguments must be invalid and finish_reason length.
		if len(p.ToolCalls) != 1 || p.ToolCalls[0].ArgumentsValid || p.FinishReason != "length" {
			t.Fatalf("expected invalid truncated args and length finish: %+v", p)
		}
	}
	if !IsLLMExchange("/v1/chat/completions", "application/json", "text/event-stream", []byte(bad)) {
		t.Fatal("IsLLMExchange should detect chat completions path")
	}
}

func TestParseResponseSSEPathFallback(t *testing.T) {
	p := ParseResponse([]byte("data: {\"error\":\"upstream truncated\"}\n\n"), "text/event-stream", "/v1/chat/completions", true, 100, 20)
	if !p.Detected || p.Provider != "openai" || p.Protocol != "chat_completions" {
		t.Fatalf("SSE path fallback should detect provider/protocol: %+v", p)
	}
	if p.EventCount != 1 {
		t.Fatalf("event count = %d, want 1", p.EventCount)
	}
}
