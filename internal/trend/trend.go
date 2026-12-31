package trend

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type Run struct {
	ID                  int64          `json:"id"`
	CreatedAt           int64          `json:"created_at"`
	SessionID           string         `json:"session_id"`
	SessionName         string         `json:"session_name"`
	TargetA             string         `json:"target_a"`
	TargetB             string         `json:"target_b"`
	ReportPath          string         `json:"report_path,omitempty"`
	HealthScore         int            `json:"health_score"`
	Regressions         int            `json:"regressions"`
	Breaking            int            `json:"breaking"`
	TypeDrifts          int            `json:"type_drifts"`
	SchemaBreaks        int            `json:"schema_breaks"`
	ValueChanges        int            `json:"value_changes"`
	LatencyRegressions  int            `json:"latency_regressions"`
	TTFTRegressions     int            `json:"ttft_regressions"`
	ToolCallDrifts      int            `json:"tool_call_drifts"`
	FinishReasonChanges int            `json:"finish_reason_changes"`
	TokenInflations     int            `json:"token_inflations"`
	NoiseMasked         int            `json:"noise_masked"`
	ExitCode            int            `json:"exit_code"`
	Summary             map[string]any `json:"summary,omitempty"`
}

type Store struct {
	db   *sql.DB
	path string
}

func Open(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("trend database path is required")
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db, path: path}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) migrate() error {
	stmts := []string{
		`PRAGMA busy_timeout = 5000`,
		`PRAGMA journal_mode = WAL`,
		`CREATE TABLE IF NOT EXISTS baseline_runs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			created_at INTEGER NOT NULL,
			session_id TEXT NOT NULL DEFAULT '',
			session_name TEXT NOT NULL DEFAULT '',
			target_a TEXT NOT NULL DEFAULT '',
			target_b TEXT NOT NULL DEFAULT '',
			report_path TEXT NOT NULL DEFAULT '',
			health_score INTEGER NOT NULL DEFAULT 0,
			regressions INTEGER NOT NULL DEFAULT 0,
			breaking INTEGER NOT NULL DEFAULT 0,
			type_drifts INTEGER NOT NULL DEFAULT 0,
			schema_breaks INTEGER NOT NULL DEFAULT 0,
			value_changes INTEGER NOT NULL DEFAULT 0,
			latency_regressions INTEGER NOT NULL DEFAULT 0,
			ttft_regressions INTEGER NOT NULL DEFAULT 0,
			tool_call_drifts INTEGER NOT NULL DEFAULT 0,
			finish_reason_changes INTEGER NOT NULL DEFAULT 0,
			token_inflations INTEGER NOT NULL DEFAULT 0,
			noise_masked INTEGER NOT NULL DEFAULT 0,
			exit_code INTEGER NOT NULL DEFAULT 0,
			summary_json TEXT NOT NULL DEFAULT '{}'
		)`,
		`CREATE INDEX IF NOT EXISTS idx_baseline_runs_created ON baseline_runs(created_at)`,
	}
	for _, q := range stmts {
		if _, err := s.db.Exec(q); err != nil {
			return err
		}
	}
	return nil
}

type reportSummary struct {
	HealthScore         int `json:"health_score"`
	Regressions         int `json:"regressions"`
	Breaking            int `json:"breaking"`
	TypeDrifts          int `json:"type_drifts"`
	SchemaBreaks        int `json:"schema_breaks"`
	ValueChanges        int `json:"value_changes"`
	LatencyRegressions  int `json:"latency_regressions"`
	TTFTRegressions     int `json:"ttft_regressions"`
	ToolCallDrifts      int `json:"tool_call_drifts"`
	FinishReasonChanges int `json:"finish_reason_changes"`
	TokenInflations     int `json:"token_inflations"`
	NoiseMasked         int `json:"noise_masked"`
	ExitCode            int `json:"exit_code"`
}

type diffReport struct {
	GeneratedAt string         `json:"generated_at"`
	SessionID   string         `json:"session_id"`
	SessionName string         `json:"session_name"`
	TargetA     string         `json:"target_a"`
	TargetB     string         `json:"target_b"`
	Summary     reportSummary  `json:"summary"`
	RawSummary  map[string]any `json:"-"`
}

// RunFromDiffJSON parses a `wiretwin diff --format json` report into a trend Run.
func RunFromDiffJSON(data []byte) (Run, error) {
	var rep diffReport
	if err := json.Unmarshal(data, &rep); err != nil {
		return Run{}, fmt.Errorf("parse diff report: %w", err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return Run{}, fmt.Errorf("parse diff report: %w", err)
	}
	summary, ok := raw["summary"].(map[string]any)
	if !ok {
		return Run{}, errors.New("diff report missing summary object")
	}
	run := Run{
		SessionID: rep.SessionID, SessionName: rep.SessionName, TargetA: rep.TargetA, TargetB: rep.TargetB,
		HealthScore: rep.Summary.HealthScore, Regressions: rep.Summary.Regressions, Breaking: rep.Summary.Breaking,
		TypeDrifts: rep.Summary.TypeDrifts, SchemaBreaks: rep.Summary.SchemaBreaks, ValueChanges: rep.Summary.ValueChanges,
		LatencyRegressions: rep.Summary.LatencyRegressions, TTFTRegressions: rep.Summary.TTFTRegressions,
		ToolCallDrifts: rep.Summary.ToolCallDrifts, FinishReasonChanges: rep.Summary.FinishReasonChanges,
		TokenInflations: rep.Summary.TokenInflations, NoiseMasked: rep.Summary.NoiseMasked,
		ExitCode: rep.Summary.ExitCode, Summary: summary,
	}
	if rep.GeneratedAt != "" {
		if t, err := time.Parse(time.RFC3339Nano, rep.GeneratedAt); err == nil {
			run.CreatedAt = t.UnixMilli()
		} else if t, err := time.Parse(time.RFC3339, rep.GeneratedAt); err == nil {
			run.CreatedAt = t.UnixMilli()
		}
	}
	return run, nil
}

func (s *Store) Record(run Run) (Run, error) {
	if s == nil || s.db == nil {
		return run, errors.New("trend store is not open")
	}
	if run.CreatedAt == 0 {
		run.CreatedAt = time.Now().UnixMilli()
	}
	summary := run.Summary
	if summary == nil {
		summary = map[string]any{}
	}
	sb, _ := json.Marshal(summary)
	res, err := s.db.Exec(`INSERT INTO baseline_runs(created_at,session_id,session_name,target_a,target_b,report_path,health_score,regressions,breaking,type_drifts,schema_breaks,value_changes,latency_regressions,ttft_regressions,tool_call_drifts,finish_reason_changes,token_inflations,noise_masked,exit_code,summary_json)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		run.CreatedAt, run.SessionID, run.SessionName, run.TargetA, run.TargetB, run.ReportPath,
		run.HealthScore, run.Regressions, run.Breaking, run.TypeDrifts, run.SchemaBreaks, run.ValueChanges,
		run.LatencyRegressions, run.TTFTRegressions, run.ToolCallDrifts, run.FinishReasonChanges, run.TokenInflations,
		run.NoiseMasked, run.ExitCode, string(sb))
	if err != nil {
		return run, err
	}
	run.ID, _ = res.LastInsertId()
	return run, nil
}

// History returns up to limit most recent runs in chronological order (oldest first).
func (s *Store) History(limit int) ([]Run, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("trend store is not open")
	}
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.Query(`SELECT id,created_at,session_id,session_name,target_a,target_b,report_path,health_score,regressions,breaking,type_drifts,schema_breaks,value_changes,latency_regressions,ttft_regressions,tool_call_drifts,finish_reason_changes,token_inflations,noise_masked,exit_code,summary_json
		FROM baseline_runs ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Run
	for rows.Next() {
		var r Run
		var summary string
		if err := rows.Scan(&r.ID, &r.CreatedAt, &r.SessionID, &r.SessionName, &r.TargetA, &r.TargetB, &r.ReportPath,
			&r.HealthScore, &r.Regressions, &r.Breaking, &r.TypeDrifts, &r.SchemaBreaks, &r.ValueChanges,
			&r.LatencyRegressions, &r.TTFTRegressions, &r.ToolCallDrifts, &r.FinishReasonChanges, &r.TokenInflations,
			&r.NoiseMasked, &r.ExitCode, &summary); err != nil {
			return nil, err
		}
		r.Summary = map[string]any{}
		_ = json.Unmarshal([]byte(summary), &r.Summary)
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

type CheckResult struct {
	Degraded     bool    `json:"degraded"`
	Consecutive  int     `json:"consecutive_degradations"`
	Window       int     `json:"window"`
	Runs         int     `json:"runs"`
	LatestHealth int     `json:"latest_health"`
	DeltaHealth  int     `json:"delta_health"`
	DeltaRegress int     `json:"delta_regressions"`
	StreakIDs    []int64 `json:"streak_ids,omitempty"`
	Message      string  `json:"message"`
}

func isDegraded(prev, cur Run) bool {
	return cur.HealthScore < prev.HealthScore || cur.Regressions > prev.Regressions || cur.Breaking > prev.Breaking
}

// Check evaluates whether the most recent `window` consecutive transitions are
// all degradations (health down, regressions up, or breaking findings up).
func Check(runs []Run, window int) CheckResult {
	if window <= 0 {
		window = 5
	}
	res := CheckResult{Window: window, Runs: len(runs)}
	if len(runs) == 0 {
		res.Message = "no baseline runs recorded yet"
		return res
	}
	latest := runs[len(runs)-1]
	res.LatestHealth = latest.HealthScore
	if len(runs) >= 2 {
		prev := runs[len(runs)-2]
		res.DeltaHealth = latest.HealthScore - prev.HealthScore
		res.DeltaRegress = latest.Regressions - prev.Regressions
	}
	transitions := 0
	startIdx := len(runs) - 1
	for i := len(runs) - 1; i >= 1; i-- {
		if !isDegraded(runs[i-1], runs[i]) {
			break
		}
		transitions++
		startIdx = i - 1
	}
	streak := 0
	if transitions > 0 {
		streak = transitions + 1
		for i := startIdx; i < len(runs); i++ {
			res.StreakIDs = append(res.StreakIDs, runs[i].ID)
		}
	}
	res.Consecutive = streak
	if streak >= window {
		res.Degraded = true
		res.Message = fmt.Sprintf("consecutive degradation detected: %d runs >= window %d", streak, window)
	} else {
		res.Message = fmt.Sprintf("baseline OK: consecutive degrading runs %d < window %d", streak, window)
	}
	return res
}
