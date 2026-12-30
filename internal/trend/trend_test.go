package trend

import (
	"path/filepath"
	"testing"
)

func TestRunFromDiffJSONAndHistoryCheck(t *testing.T) {
	report := []byte(`{
		"generated_at":"2026-12-30T12:00:00Z",
		"session_id":"sess_demo","session_name":"orders",
		"target_a":"http://127.0.0.1:18101","target_b":"http://127.0.0.1:18102",
		"summary":{"health_score":60,"regressions":12,"breaking":4,"type_drifts":2,"schema_breaks":1,"value_changes":5,
			"latency_regressions":1,"ttft_regressions":0,"tool_call_drifts":1,"finish_reason_changes":1,"token_inflations":1,
			"noise_masked":9,"exit_code":1}
	}`)
	run, err := RunFromDiffJSON(report)
	if err != nil {
		t.Fatal(err)
	}
	if run.SessionID != "sess_demo" || run.HealthScore != 60 || run.TokenInflations != 1 || run.ExitCode != 1 {
		t.Fatalf("unexpected run: %+v", run)
	}
	if run.CreatedAt == 0 {
		t.Fatal("expected parsed generated_at")
	}

	ts, err := Open(filepath.Join(t.TempDir(), "history.wtdb"))
	if err != nil {
		t.Fatal(err)
	}
	defer ts.Close()
	heights := []int{100, 90, 80, 70, 60}
	for i, h := range heights {
		r := run
		r.ID = 0
		r.HealthScore = h
		r.Regressions = i
		r.CreatedAt = int64(1000 + i)
		if _, err := ts.Record(r); err != nil {
			t.Fatal(err)
		}
	}
	history, err := ts.History(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 5 || history[0].HealthScore != 100 || history[4].HealthScore != 60 {
		t.Fatalf("history order mismatch: %+v", history)
	}
	chk := Check(history, 5)
	if !chk.Degraded || chk.Consecutive != 5 || len(chk.StreakIDs) != 5 {
		t.Fatalf("expected 5 consecutive degrading runs, got %+v", chk)
	}
	if chk.DeltaHealth != -10 || chk.DeltaRegress != 1 {
		t.Fatalf("deltas mismatch: %+v", chk)
	}
	// Improvement resets the streak.
	better := Run{HealthScore: 95, Regressions: 1, CreatedAt: 2000}
	history = append(history, better)
	chk = Check(history, 5)
	if chk.Degraded || chk.Consecutive != 0 {
		t.Fatalf("improvement should reset streak, got %+v", chk)
	}
	// Fewer runs than window should not fail.
	chk = Check(history[:2], 5)
	if chk.Degraded {
		t.Fatalf("short history should pass: %+v", chk)
	}
	empty := Check(nil, 5)
	if empty.Degraded || empty.Message == "" {
		t.Fatalf("empty check mismatch: %+v", empty)
	}
}
