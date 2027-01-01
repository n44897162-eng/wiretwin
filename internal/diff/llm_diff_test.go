package diff

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

func llmSSE(parts ...string) []byte {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString("data: ")
		b.WriteString(p)
		b.WriteString("\n\n")
	}
	b.WriteString("data: [DONE]\n\n")
	return []byte(b.String())
}

func TestLLMToolCallFinishReasonAndTokenInflation(t *testing.T) {
	recorded := llmSSE(
		`{"model":"gpt-4o","choices":[{"delta":{"content":"checking"}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Shanghai\"}"}}]},"finish_reason":"tool_calls"}]}`,
		`{"choices":[],"usage":{"prompt_tokens":100,"completion_tokens":20,"total_tokens":120}}`,
	)
	fx := newDiffFixture(t, "/v1/chat/completions", http.MethodPost, model.ProtoSSE, "text/event-stream", recorded, nil)
	goodA := llmSSE(
		`{"model":"gpt-4o","choices":[{"delta":{"content":"checking"}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Shanghai\"}"}}]},"finish_reason":"tool_calls"}]}`,
		`{"choices":[],"usage":{"prompt_tokens":100,"completion_tokens":20,"total_tokens":120}}`,
	)
	badB := llmSSE(
		`{"model":"gpt-4o","choices":[{"delta":{"content":"checking"}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"lookup_weather","arguments":"{\"city\":\"Shanghai\""}}]},"finish_reason":"length"}]}`,
		`{"choices":[],"usage":{"prompt_tokens":100,"completion_tokens":45,"total_tokens":145}}`,
	)
	serve := func(body []byte) *httptest.Server {
		return newJSONServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(200)
			_, _ = w.Write(body)
		})
	}
	a, b := serve(goodA), serve(badB)
	res, err := Run(fx.store, fx.session.ID, Options{TargetA: a.URL, TargetB: b.URL, Rounds: 3, LatencyThresholdMs: 100, TokenThresholdPct: 20})
	if err != nil {
		t.Fatal(err)
	}
	cats := map[string][]Finding{}
	for _, f := range res.Findings {
		cats[f.Category] = append(cats[f.Category], f)
	}
	if len(cats[CatToolCallDrift]) < 2 {
		t.Fatalf("expected tool name + invalid arguments drift, got %v", keysOfFindings(res.Findings))
	}
	foundName, foundInvalid := false, false
	for _, f := range cats[CatToolCallDrift] {
		if strings.Contains(f.Message, "tool name changed") {
			foundName = true
		}
		if strings.Contains(f.Message, "truncated/invalid") {
			foundInvalid = true
		}
	}
	if !foundName || !foundInvalid {
		t.Fatalf("tool drift details missing: %+v", cats[CatToolCallDrift])
	}
	if len(cats[CatFinishReason]) != 1 || !strings.Contains(cats[CatFinishReason][0].Message, "tool_calls → length") {
		t.Fatalf("finish reason finding mismatch: %+v", cats[CatFinishReason])
	}
	if len(cats[CatTokenInflation]) == 0 {
		t.Fatalf("token inflation not detected: %v", keysOfFindings(res.Findings))
	}
	if res.Summary.ToolCallDrifts < 2 || res.Summary.FinishReasonChanges != 1 || res.Summary.TokenInflations == 0 || res.Summary.ExitCode != 1 {
		t.Fatalf("summary counts unexpected: %+v", res.Summary)
	}
	// Threshold above observed increase must suppress token inflation.
	res2, err := Run(fx.store, fx.session.ID, Options{TargetA: a.URL, TargetB: b.URL, Rounds: 1, LatencyThresholdMs: 100, TokenThresholdPct: 500})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range res2.Findings {
		if f.Category == CatTokenInflation {
			t.Fatalf("token inflation should be suppressed at 500%% threshold: %+v", f)
		}
	}
}

func TestLLMAnthropicNonStreamFinishReasonDrift(t *testing.T) {
	rec := []byte(`{"id":"msg_1","type":"message","role":"assistant","model":"claude-3-7-sonnet","content":[{"type":"text","text":"ok"}],"stop_reason":"end_turn","usage":{"input_tokens":20,"output_tokens":5}}`)
	fx := newDiffFixture(t, "/v1/messages", http.MethodPost, model.ProtoHTTP, "application/json", rec, nil)
	a := newJSONServer(t, func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, string(rec)) })
	b := newJSONServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, `{"id":"msg_1","type":"message","role":"assistant","model":"claude-3-7-sonnet","content":[{"type":"text","text":"ok"}],"stop_reason":"max_tokens","usage":{"input_tokens":20,"output_tokens":5}}`)
	})
	res, err := Run(fx.store, fx.session.ID, Options{TargetA: a.URL, TargetB: b.URL, Rounds: 1, LatencyThresholdMs: 100})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range res.Findings {
		if f.Category == CatFinishReason && f.Source == "llm" && strings.Contains(f.Message, "end_turn → max_tokens") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected finish reason drift, got %v", keysOfFindings(res.Findings))
	}
}
