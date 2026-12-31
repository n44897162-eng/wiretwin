package reqopt

import "testing"

func TestParseHeaderTextRejectsTrailingJSON(t *testing.T) {
	for _, in := range []string{`{"X-A":"1"} {"X-B":"2"}`, `{"X-A":"1"} trailing`} {
		if _, err := ParseHeaderText(in); err == nil {
			t.Fatalf("ParseHeaderText(%q) should reject trailing data", in)
		}
	}
}
