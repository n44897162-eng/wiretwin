package diff

import "testing"

func TestNormalizeOptionsRejectsRoundsOverLimit(t *testing.T) {
	opts, err := normalizeOptions(Options{TargetA: "http://127.0.0.1:1", TargetB: "http://127.0.0.1:2", Rounds: 50})
	if err != nil || opts.Rounds != 50 {
		t.Fatalf("rounds=50 should be accepted: opts=%+v err=%v", opts, err)
	}
	if _, err := normalizeOptions(Options{TargetA: "http://127.0.0.1:1", TargetB: "http://127.0.0.1:2", Rounds: 51}); err == nil {
		t.Fatal("rounds=51 should be rejected")
	}
}

func TestDecodeJSONUseNumberRejectsTrailing(t *testing.T) {
	v, ok := DecodeJSONUseNumber([]byte(`{"a":1}`))
	if !ok {
		t.Fatal("valid JSON should decode")
	}
	if _, isObj := v.(map[string]any); !isObj {
		t.Fatalf("unexpected decoded value: %#v", v)
	}
	for _, raw := range []string{`{"a":1} {"b":2}`, `{"a":1} junk`, `[1,2] 3`} {
		if _, ok := DecodeJSONUseNumber([]byte(raw)); ok {
			t.Fatalf("DecodeJSONUseNumber(%q) should reject trailing data", raw)
		}
	}
}
