package reqopt

import "testing"

func TestParseHeaderTextRejectsTrailingJSON(t *testing.T) {
	for _, in := range []string{`{"X-A":"1"} {"X-B":"2"}`, `{"X-A":"1"} trailing`} {
		if _, err := ParseHeaderText(in); err == nil {
			t.Fatalf("ParseHeaderText(%q) should reject trailing data", in)
		}
	}
}

func TestParseHeaderTextRejectsInvalidTokensAndControls(t *testing.T) {
	for _, in := range []string{
		"Bad/Name: value",
		"Bad(Name): value",
		"X-Test: ok\u0001bad",
		`{"X-Test":"line1\u000abreak"}`,
		`{"X-Test":"nul\u0000byte"}`,
		`{"Bad[Name]":"value"}`,
	} {
		if _, err := ParseHeaderText(in); err == nil {
			t.Errorf("ParseHeaderText(%q) should reject invalid header name/value", in)
		}
	}
	valid, err := ParseHeaderText("")
	if err != nil || len(valid) != 0 {
		t.Fatalf("empty headers should parse: %v %v", valid, err)
	}
	valid, err = ParseHeaderText(`{"X-Test":"tab\tvalue"}`)
	if err != nil || valid.Get("X-Test") != "tab\tvalue" {
		t.Fatalf("tab in header value should be allowed: %v %v", valid, err)
	}
}
