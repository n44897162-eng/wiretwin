package trend

import "testing"

func TestRunFromDiffJSONRejectsInvalidReports(t *testing.T) {
	for _, raw := range []string{`{}`, `{"summary":null}`, `{"summary":[]}`, `[]`, `not json`} {
		if _, err := RunFromDiffJSON([]byte(raw)); err == nil {
			t.Fatalf("RunFromDiffJSON(%s) should fail", raw)
		}
	}
}
