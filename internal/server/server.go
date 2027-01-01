package server

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"net"
	"net/http"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/gorilla/websocket"

	"github.com/n44897162-eng/wiretwin/internal/chaos"
	"github.com/n44897162-eng/wiretwin/internal/codec"
	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/exporter"
	"github.com/n44897162-eng/wiretwin/internal/grpcproto"
	"github.com/n44897162-eng/wiretwin/internal/infer"
	"github.com/n44897162-eng/wiretwin/internal/llm"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/netguard"
	"github.com/n44897162-eng/wiretwin/internal/replay"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

type Options struct {
	SessionID          string
	TargetA            string
	TargetB            string
	Rounds             int
	Rules              []model.NoiseRule
	LatencyThresholdMs float64
	TTFTThresholdMs    float64
	NoReplay           bool
	ProtoSchema        *grpcproto.Schema
	SessionPath        string
	MockFile           string
	SessionDirs        []string
	ProtoFiles         []string
	ProtoDirs          []string
	ReflectURL         string
	AuthToken          string
	TrendDB            string
	SkipInitialDiff    bool
	LLMPricing         llm.PriceTable
}

type LogEntry struct {
	ID         int64  `json:"id"`
	Time       int64  `json:"time"`
	Level      string `json:"level"`
	Source     string `json:"source"`
	Message    string `json:"message"`
	ExchangeID int64  `json:"exchange_id,omitempty"`
}

type logRing struct {
	mu      sync.Mutex
	nextID  int64
	limit   int
	entries []LogEntry
}

func newLogRing(limit int) *logRing { return &logRing{limit: limit} }

func (l *logRing) add(level, source, message string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.nextID++
	l.entries = append(l.entries, LogEntry{ID: l.nextID, Time: time.Now().UnixMilli(), Level: level, Source: source, Message: message})
	if len(l.entries) > l.limit {
		l.entries = append(l.entries[:0], l.entries[len(l.entries)-l.limit:]...)
	}
}

func (l *logRing) list() []LogEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]LogEntry, len(l.entries))
	copy(out, l.entries)
	return out
}

type Studio struct {
	stateMu   sync.RWMutex
	store     *storage.Store
	sessionID string
	session   *model.Session
	started   time.Time
	sessionPath string
	ownedStores []*storage.Store
	currentOwned bool
	noReplay    bool
	explicitRules []model.NoiseRule
	protoFiles  []string
	protoDirs   []string
	reflectURL  string
	mockFileOption string
	sessionDirs []string
	authToken  string
	trendDB    string
	trend      *trendState
	llmPricing llm.PriceTable

	importMu    sync.Mutex
	mocksMu     sync.RWMutex
	mocksSaveMu sync.Mutex
	mocks       []model.MockRule
	mockFile    string

	recordMu  sync.Mutex
	record    *recordState

	shadowMu  sync.Mutex
	shadow    *shadowState

	analysisMu sync.RWMutex
	analysis   *model.Analysis

	protoSchema *grpcproto.Schema

	rulesMu sync.RWMutex
	rules   []model.NoiseRule

	diffMu      sync.RWMutex
	diffRes     *diff.Result
	diffStatus  string
	diffErr     string
	diffLastRun time.Time
	targetA     string
	targetB     string
	rounds      int
	latencyMs   float64
	ttftMs      float64

	replayMu      sync.Mutex
	replaySrv     *replay.Server
	replayHTTP    *http.Server
	replayLn      net.Listener
	replayURL     string
	replayRunning bool
	chaosCfg      chaos.Config

	logs *logRing
}

func mergeRules(dbRules, explicit []model.NoiseRule) []model.NoiseRule {
	merged := map[string]model.NoiseRule{}
	for _, r := range dbRules {
		if r.Source == "" {
			r.Source = "db"
		}
		merged[strings.ToLower(strings.TrimSpace(r.Path))] = r
	}
	for _, r := range explicit {
		if r.Source == "" {
			r.Source = "rules-file"
		}
		merged[strings.ToLower(strings.TrimSpace(r.Path))] = r
	}
	out := make([]model.NoiseRule, 0, len(merged))
	for _, r := range merged {
		out = append(out, r)
	}
	return infer.NormalizeRules(out)
}

func New(store *storage.Store, opts Options) (*Studio, error) {
	if opts.Rounds <= 0 {
		opts.Rounds = 10
	}
	if opts.LatencyThresholdMs <= 0 {
		opts.LatencyThresholdMs = 20
	}
	if opts.TTFTThresholdMs <= 0 {
		opts.TTFTThresholdMs = 20
	}
	var sess *model.Session
	var err error
	if strings.TrimSpace(opts.SessionID) == "" {
		sess, err = store.LatestSession()
	} else {
		sess, err = store.GetSession(opts.SessionID)
	}
	if err != nil {
		return nil, err
	}
	dbRules, err := store.ListNoiseRules(sess.ID)
	if err != nil {
		return nil, err
	}
	analysis, err := store.GetAnalysis(sess.ID)
	if err != nil {
		return nil, err
	}
	if analysis == nil {
		analysis, err = infer.AnalyzeAndSave(store, sess.ID, nil)
		if err != nil {
			return nil, err
		}
	}
	mocks, mockFile, mockErr := replay.DiscoverMocks(opts.MockFile, opts.SessionPath)
	if mockErr != nil {
		mocks = []model.MockRule{}
	}
	sessionPath := strings.TrimSpace(opts.SessionPath)
	if sessionPath != "" {
		if abs, aerr := filepath.Abs(sessionPath); aerr == nil {
			sessionPath = abs
		}
	}
	s := &Studio{
		store: store, sessionID: sess.ID, session: sess, started: time.Now(),
		analysis: analysis, rules: mergeRules(dbRules, opts.Rules), protoSchema: opts.ProtoSchema,
		diffStatus: "idle", targetA: strings.TrimSpace(opts.TargetA), targetB: strings.TrimSpace(opts.TargetB),
		rounds: opts.Rounds, latencyMs: opts.LatencyThresholdMs, ttftMs: opts.TTFTThresholdMs,
		logs: newLogRing(500), sessionPath: sessionPath, noReplay: opts.NoReplay,
		explicitRules: append([]model.NoiseRule(nil), opts.Rules...),
		protoFiles: append([]string(nil), opts.ProtoFiles...), protoDirs: append([]string(nil), opts.ProtoDirs...),
		reflectURL: opts.ReflectURL, mockFileOption: opts.MockFile,
		sessionDirs: append([]string(nil), opts.SessionDirs...),
		mocks: mocks, mockFile: mockFile, authToken: strings.TrimSpace(opts.AuthToken), trendDB: strings.TrimSpace(opts.TrendDB),
		llmPricing: opts.LLMPricing,
	}
	if ts, terr := openTrend(opts.TrendDB); terr != nil {
		return nil, fmt.Errorf("open trend db: %w", terr)
	} else {
		s.trend = ts
	}
	if mockErr != nil {
		s.log("warn", "mock", "load mock templates failed: "+mockErr.Error())
	}
	s.chaosCfg = chaos.DefaultConfig(42)
	s.chaosCfg.Normalize()
	s.log("info", "studio", fmt.Sprintf("loaded session %q: %d exchanges, %d endpoints, %d causal edges", sess.Name, analysis.Stats.ExchangeCount, analysis.Stats.EndpointCount, analysis.Stats.EdgeCount))
	if !opts.NoReplay {
		if err := s.startReplay(); err != nil {
			s.log("warn", "replay", "embedded replay failed to start: "+err.Error())
		}
	}
	if s.targetA != "" && s.targetB != "" && !opts.SkipInitialDiff {
		if err := s.runDiff(); err != nil {
			s.log("error", "diff", "initial diff failed: "+err.Error())
		}
	}
	return s, nil
}

// SetPrecomputedDiff seeds the Studio diff view with an already-computed diff result.
func (s *Studio) SetPrecomputedDiff(res *diff.Result) {
	if res == nil {
		return
	}
	s.diffMu.Lock()
	s.diffRes = res
	s.diffStatus = "done"
	s.diffErr = ""
	s.diffLastRun = time.Now()
	s.diffMu.Unlock()
}

func (s *Studio) log(level, source, msg string) {
	if s.logs != nil {
		s.logs.add(level, source, msg)
	}
}

func (s *Studio) Close() {
	s.stopShadow()
	s.stopRecording()
	s.stopReplay()
	s.stateMu.Lock()
	stores := append([]*storage.Store(nil), s.ownedStores...)
	if s.currentOwned && s.store != nil {
		stores = append(stores, s.store)
	}
	s.ownedStores = nil
	s.currentOwned = false
	s.stateMu.Unlock()
	for _, st := range stores {
		if st != nil {
			_ = st.Close()
		}
	}
	closeTrend(s.trend)
	s.trend = nil
}

func (s *Studio) SessionID() string {
	s.stateMu.RLock()
	defer s.stateMu.RUnlock()
	return s.sessionID
}

func (s *Studio) Handler() http.Handler {
	return http.HandlerFunc(s.serveHTTP)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

var errRequestBodyTooLarge = errors.New("request body too large")

func readBodyLimited(r *http.Request, limit int64) ([]byte, error) {
	if r.Body == nil {
		return nil, nil
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > limit {
		return nil, errRequestBodyTooLarge
	}
	return raw, nil
}

func decodeJSONStrict(raw []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var extra json.RawMessage
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("unexpected trailing JSON value")
		}
		return err
	}
	return nil
}

func decodeJSONRequest(r *http.Request, limit int64, dst any) error {
	raw, err := readBodyLimited(r, limit)
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return io.EOF
	}
	return decodeJSONStrict(raw, dst)
}

func writeBodyError(w http.ResponseWriter, err error, invalidMsg string) {
	if errors.Is(err, errRequestBodyTooLarge) {
		writeErr(w, http.StatusRequestEntityTooLarge, errRequestBodyTooLarge.Error())
		return
	}
	if invalidMsg == "" {
		invalidMsg = "invalid json body"
	}
	writeErr(w, http.StatusBadRequest, invalidMsg)
}

func (s *Studio) serveHTTP(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if s.authToken != "" && (strings.HasPrefix(p, "/api/") || p == "/ws/telemetry") && !netguard.RequestAuthorized(r, s.authToken) {
		w.Header().Set("WWW-Authenticate", `Bearer realm="wiretwin"`)
		writeErr(w, http.StatusUnauthorized, "unauthorized: send Authorization: Bearer <token> or X-WireTwin-Token")
		return
	}
	if p == "/ws/telemetry" {
		s.handleTelemetryWS(w, r)
		return
	}
	if strings.HasPrefix(p, "/api/") {
		switch p {
		case "/api/session/open", "/api/import/har", "/api/import/postman", "/api/import/wt", "/api/record/start", "/api/record/stop", "/api/record/status", "/api/shadow/status", "/api/shadow/start", "/api/shadow/stop", "/api/shadow/report", "/api/sessions", "/api/mocks":
			s.handleAPI(w, r)
			return
		}
		s.stateMu.RLock()
		defer s.stateMu.RUnlock()
		s.handleAPI(w, r)
		return
	}
	s.serveStatic(w, r)
}

func (s *Studio) handleAPI(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	switch {
	case p == "/api/health" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "session_id": s.sessionID})
	case p == "/api/session" && r.Method == http.MethodGet:
		s.handleSession(w, r)
	case p == "/api/sessions" && r.Method == http.MethodGet:
		s.handleSessions(w, r)
	case p == "/api/session/open" && r.Method == http.MethodPost:
		s.handleSessionOpen(w, r)
	case p == "/api/import/har" && r.Method == http.MethodPost:
		s.handleImportHAR(w, r)
	case p == "/api/import/postman" && r.Method == http.MethodPost:
		s.handleImportPostman(w, r)
	case p == "/api/import/wt" && r.Method == http.MethodPost:
		s.handleImportWT(w, r)
	case p == "/api/record/status" && r.Method == http.MethodGet:
		s.handleRecordStatus(w, r)
	case p == "/api/record/start" && r.Method == http.MethodPost:
		s.handleRecordStart(w, r)
	case p == "/api/record/stop" && r.Method == http.MethodPost:
		s.handleRecordStop(w, r)
	case p == "/api/shadow/status" && r.Method == http.MethodGet:
		s.handleShadowStatus(w, r)
	case p == "/api/shadow/start" && r.Method == http.MethodPost:
		s.handleShadowStart(w, r)
	case p == "/api/shadow/stop" && r.Method == http.MethodPost:
		s.handleShadowStop(w, r)
	case p == "/api/shadow/report" && r.Method == http.MethodGet:
		s.handleShadowReport(w, r)
	case p == "/api/mocks" && r.Method == http.MethodGet:
		s.handleMocksGet(w, r)
	case p == "/api/mocks" && (r.Method == http.MethodPost || r.Method == http.MethodPut):
		s.handleMocksSave(w, r)
	case p == "/api/mocks/export" && r.Method == http.MethodGet:
		s.handleMocksExport(w, r)
	case p == "/api/overview" && r.Method == http.MethodGet:
		s.handleOverview(w, r)
	case p == "/api/exchanges" && r.Method == http.MethodGet:
		s.handleExchanges(w, r)
	case strings.HasPrefix(p, "/api/exchanges/") && r.Method == http.MethodGet:
		s.handleExchangeDetail(w, r, strings.TrimPrefix(p, "/api/exchanges/"))
	case p == "/api/endpoints" && r.Method == http.MethodGet:
		s.handleEndpoints(w, r)
	case p == "/api/graph" && r.Method == http.MethodGet:
		s.handleGraph(w, r)
	case p == "/api/diff" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, s.diffPayload())
	case p == "/api/diff/run" && r.Method == http.MethodPost:
		s.handleDiffRun(w, r)
	case p == "/api/noise" && r.Method == http.MethodPost:
		s.handleNoise(w, r)
	case p == "/api/rules" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"rules": s.rulesSnapshot()})
	case p == "/api/rules/export" && r.Method == http.MethodGet:
		s.handleRulesExport(w, r)
	case p == "/api/replay" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, s.replayInfo())
	case p == "/api/replay/start" && r.Method == http.MethodPost:
		if err := s.startReplay(); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, s.replayInfo())
	case p == "/api/replay/stop" && r.Method == http.MethodPost:
		s.stopReplay()
		writeJSON(w, http.StatusOK, s.replayInfo())
	case p == "/api/replay/restart" && r.Method == http.MethodPost:
		s.stopReplay()
		if err := s.startReplay(); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, s.replayInfo())
	case p == "/api/replay/send" && r.Method == http.MethodPost:
		s.handleReplaySend(w, r)
	case p == "/api/trends" && r.Method == http.MethodGet:
		s.handleTrends(w, r)
	case p == "/api/replay/chaos" && (r.Method == http.MethodPut || r.Method == http.MethodPost):
		s.handleChaosUpdate(w, r)
	case p == "/api/replay/chaos" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"config": s.currentChaos(), "yaml": s.chaosYAML()})
	case p == "/api/telemetry" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, s.telemetryEnvelope())
	case p == "/api/export" && r.Method == http.MethodPost:
		s.handleExportJSON(w, r)
	case p == "/api/export/repro" && r.Method == http.MethodPost:
		s.handleExportRepro(w, r)
	case strings.HasPrefix(p, "/api/export/") && strings.HasSuffix(p, "/download") && r.Method == http.MethodGet:
		format := strings.TrimSuffix(strings.TrimPrefix(p, "/api/export/"), "/download")
		s.handleExportZip(w, r, format)
	case p == "/api/logs" && r.Method == http.MethodGet:
		s.handleLogs(w, r)
	default:
		writeErr(w, http.StatusNotFound, "unknown api endpoint")
	}
}

func (s *Studio) rulesSnapshot() []model.NoiseRule {
	s.rulesMu.RLock()
	defer s.rulesMu.RUnlock()
	out := make([]model.NoiseRule, len(s.rules))
	copy(out, s.rules)
	return out
}

func (s *Studio) analysisSnapshot() *model.Analysis {
	s.analysisMu.RLock()
	defer s.analysisMu.RUnlock()
	return s.analysis
}

func (s *Studio) handleRulesExport(w http.ResponseWriter, r *http.Request) {
	yamlText, err := diff.RulesToYAML(s.rulesSnapshot())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.log("info", "export", fmt.Sprintf("exported .wiretwin-rules.yaml (%d rules)", len(s.rulesSnapshot())))
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename=".wiretwin-rules.yaml"`)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, yamlText)
}

func (s *Studio) handleSession(w http.ResponseWriter, r *http.Request) {
	a := s.analysisSnapshot()
	dp := s.diffPayload()
	rp := s.replayInfo()
	writeJSON(w, http.StatusOK, map[string]any{
		"session": s.session, "analysis_summary": a.Stats, "analysis_generated_at": a.GeneratedAt,
		"replay_url": rp["url"], "replay_running": rp["running"], "rules": s.rulesSnapshot(),
		"targets": dp["targets"], "rounds": dp["rounds"],
		"diff_status": dp["status"], "diff_error": dp["error"], "health_score": s.healthScore(),
		"session_path": s.sessionPath,
	})
}

func (s *Studio) diffPayload() map[string]any {
	s.diffMu.RLock()
	defer s.diffMu.RUnlock()
	out := map[string]any{
		"status": s.diffStatus, "error": s.diffErr, "targets": map[string]any{"a": s.targetA, "b": s.targetB},
		"rounds": s.rounds, "result": s.diffRes,
	}
	if !s.diffLastRun.IsZero() {
		out["last_run"] = s.diffLastRun.UTC().Format(time.RFC3339)
	}
	return out
}

func (s *Studio) healthScore() int {
	s.diffMu.RLock()
	defer s.diffMu.RUnlock()
	if s.diffRes != nil {
		return s.diffRes.Summary.HealthScore
	}
	return 100
}

func (s *Studio) handleDiffRun(w http.ResponseWriter, r *http.Request) {
	var body struct {
		TargetA string `json:"target_a"`
		TargetB string `json:"target_b"`
		Rounds  int    `json:"rounds"`
	}
	if r.Body != nil {
		if err := decodeJSONRequest(r, 1<<20, &body); err != nil && !errors.Is(err, io.EOF) {
			writeBodyError(w, err, "invalid json body")
			return
		}
	}
	if body.Rounds < 0 || body.Rounds > 50 {
		writeErr(w, http.StatusBadRequest, "rounds must be between 1 and 50")
		return
	}
	s.diffMu.Lock()
	if body.TargetA != "" {
		s.targetA = strings.TrimSpace(body.TargetA)
	}
	if body.TargetB != "" {
		s.targetB = strings.TrimSpace(body.TargetB)
	}
	if body.Rounds > 0 {
		s.rounds = body.Rounds
	}
	s.diffMu.Unlock()
	if err := s.runDiff(); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "diff": s.diffPayload()})
		return
	}
	writeJSON(w, http.StatusOK, s.diffPayload())
}

func (s *Studio) runDiff() error {
	s.diffMu.Lock()
	defer s.diffMu.Unlock()
	if s.targetA == "" || s.targetB == "" {
		s.diffStatus = "idle"
		s.diffErr = "diff targets not configured"
		return errors.New("diff targets not configured (pass --target-a and --target-b)")
	}
	if _, err := diff.ValidateTarget(s.targetA); err != nil {
		s.diffStatus = "error"
		s.diffErr = err.Error()
		return err
	}
	if _, err := diff.ValidateTarget(s.targetB); err != nil {
		s.diffStatus = "error"
		s.diffErr = err.Error()
		return err
	}
	s.diffStatus = "running"
	s.diffErr = ""
	rules := s.rulesSnapshot()
	res, err := diff.Run(s.store, s.sessionID, diff.Options{
		SessionID: s.sessionID, TargetA: s.targetA, TargetB: s.targetB, Rounds: s.rounds, Rules: rules,
		LatencyThresholdMs: s.latencyMs, TTFTThresholdMs: s.ttftMs,
	})
	if err != nil {
		s.diffStatus = "error"
		s.diffErr = err.Error()
		s.log("error", "diff", "diff failed: "+err.Error())
		return err
	}
	s.diffRes = res
	s.recordTrendRun(res)
	s.diffStatus = "done"
	s.diffLastRun = time.Now()
	s.log("info", "diff", fmt.Sprintf("diff completed: %d regressions (%d breaking), %d noise masked, health %d", res.Summary.Regressions, res.Summary.Breaking, res.Summary.NoiseMasked, res.Summary.HealthScore))
	return nil
}

func (s *Studio) handleNoise(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path   string `json:"path"`
		Action string `json:"action"`
		Reason string `json:"reason"`
	}
	if err := decodeJSONRequest(r, 1<<20, &body); err != nil {
		writeBodyError(w, err, "invalid json body")
		return
	}
	body.Path = strings.TrimSpace(body.Path)
	body.Action = strings.ToLower(strings.TrimSpace(body.Action))
	if body.Path == "" {
		writeErr(w, http.StatusBadRequest, "path is required")
		return
	}
	switch body.Action {
	case model.RuleIgnore, model.RuleStrong, "auto":
	default:
		writeErr(w, http.StatusBadRequest, "action must be ignore, strong or auto")
		return
	}
	if body.Action == "auto" {
		if err := s.store.DeleteNoiseRule(s.sessionID, body.Path); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
	} else {
		reason := body.Reason
		if reason == "" {
			reason = "Web Studio override"
		}
		rule := model.NoiseRule{SessionID: s.sessionID, Path: body.Path, Action: body.Action, Reason: reason, Source: "studio", CreatedAt: time.Now().UnixMilli()}
		if err := s.store.UpsertNoiseRule(rule); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	s.rulesMu.Lock()
	filtered := make([]model.NoiseRule, 0, len(s.rules))
	for _, rule := range s.rules {
		if !strings.EqualFold(rule.Path, body.Path) {
			filtered = append(filtered, rule)
		}
	}
	if body.Action != "auto" {
		reason := body.Reason
		if reason == "" {
			reason = "Web Studio override"
		}
		filtered = append(filtered, model.NoiseRule{Path: body.Path, Action: body.Action, Reason: reason, Source: "studio", CreatedAt: time.Now().UnixMilli()})
	}
	s.rules = infer.NormalizeRules(filtered)
	rules := make([]model.NoiseRule, len(s.rules))
	copy(rules, s.rules)
	s.rulesMu.Unlock()

	s.diffMu.Lock()
	if s.diffRes != nil {
		next := cloneDiffResult(s.diffRes)
		diff.Recompute(next, rules)
		s.diffRes = next
	}
	s.diffMu.Unlock()
	s.log("info", "noise", fmt.Sprintf("rule %s on %s → %d active regressions, %d masked", body.Action, body.Path, s.diffActiveCount(), s.diffMaskedCount()))
	writeJSON(w, http.StatusOK, map[string]any{"rules": rules, "diff": s.diffPayload()})
}

func (s *Studio) diffActiveCount() int {
	s.diffMu.RLock()
	defer s.diffMu.RUnlock()
	if s.diffRes == nil {
		return 0
	}
	return len(s.diffRes.Findings)
}

func (s *Studio) diffMaskedCount() int {
	s.diffMu.RLock()
	defer s.diffMu.RUnlock()
	if s.diffRes == nil {
		return 0
	}
	return len(s.diffRes.Masked)
}

func (s *Studio) handleEndpoints(w http.ResponseWriter, r *http.Request) {
	a := s.analysisSnapshot()
	writeJSON(w, http.StatusOK, map[string]any{"endpoints": a.Endpoints, "noise_fields": a.Noise.Fields, "noise_headers": a.Noise.Headers, "stats": a.Stats})
}

func (s *Studio) handleGraph(w http.ResponseWriter, r *http.Request) {
	a := s.analysisSnapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"nodes": a.FSM.States, "edges": a.FSM.Transitions, "cycles": a.FSM.Cycles, "guards": a.FSM.Guards,
		"broken_edges": a.FSM.BrokenEdges, "causal_edges": a.Edges, "stats": a.Stats,
	})
}

func (s *Studio) templateMap() map[int64]string {
	return infer.AnalysisEndpointMap(s.analysisSnapshot())
}

func (s *Studio) handleExchanges(w http.ResponseWriter, r *http.Request) {
	exchanges, err := s.store.ListExchanges(s.sessionID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	tm := s.templateMap()
	q := r.URL.Query()
	epFilter := q.Get("endpoint")
	protoFilter := strings.ToLower(q.Get("protocol"))
	statusFilter := strings.ToLower(q.Get("status"))
	search := strings.ToLower(strings.TrimSpace(q.Get("search")))
	limit := 500
	if v, err := strconv.Atoi(q.Get("limit")); err == nil && v > 0 && v <= 2000 {
		limit = v
	}
	offset := 0
	if v, err := strconv.Atoi(q.Get("offset")); err == nil && v >= 0 {
		offset = v
	}
	items := make([]map[string]any, 0, len(exchanges))
	for _, ex := range exchanges {
		tmpl := tm[ex.ID]
		if tmpl == "" {
			tmpl = ex.Path
		}
		epKey := ex.Method + " " + tmpl
		if epFilter != "" && epFilter != epKey && epFilter != tmpl && epFilter != ex.Method+" "+ex.Path {
			continue
		}
		proto := ex.Protocol
		if ex.GraphQLHash != "" {
			proto = "graphql"
		}
		if protoFilter != "" && protoFilter != strings.ToLower(proto) && protoFilter != strings.ToLower(ex.Protocol) {
			continue
		}
		if statusFilter != "" {
			cls := fmt.Sprintf("%dxx", ex.Status/100)
			if statusFilter != cls && statusFilter != strconv.Itoa(ex.Status) && statusFilter != strings.ToLower(proto) {
				continue
			}
		}
		if search != "" {
			hay := strings.ToLower(strings.Join([]string{ex.Method, ex.Path, ex.Query, tmpl, ex.RequestPreview, ex.ResponsePreview}, " "))
			if !strings.Contains(hay, search) {
				continue
			}
		}
		items = append(items, map[string]any{
			"id": ex.ID, "seq": ex.Seq, "method": ex.Method, "path": ex.Path, "query": ex.Query, "template": tmpl,
			"endpoint": epKey, "protocol": ex.Protocol, "graphql_op": ex.GraphQLOp, "status": ex.Status, "error": ex.Error,
			"duration_ms": float64(ex.DurationNs) / 1e6, "ttft_ms": float64(ex.TTFTNs) / 1e6,
			"request_body_size": ex.RequestBodySize, "response_body_size": ex.ResponseBodySize, "frame_count": ex.FrameCount,
			"started_at_ns": ex.StartedAtNs, "response_content_type": ex.ResponseContentType,
			"summary": strings.TrimSpace(ex.Method + " " + ex.Path),
			"preview": previewSnippet(ex.RequestPreview + " " + ex.ResponsePreview),
		})
	}
	total := len(items)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items[offset:end], "total": total})
}

type frameDetail struct {
	ID        int64          `json:"id"`
	Seq       int            `json:"seq"`
	Direction string         `json:"direction"`
	Kind      string         `json:"kind"`
	OffsetUs  int64          `json:"offset_us"`
	DataSize  int            `json:"data_size"`
	Text      string         `json:"text"`
	Hex       string         `json:"hex"`
	Base64    string         `json:"base64,omitempty"`
	Truncated bool           `json:"truncated,omitempty"`
	Meta      map[string]any `json:"meta,omitempty"`
}

type bodyView struct {
	Kind      string `json:"kind"`
	Text      string `json:"text,omitempty"`
	Base64    string `json:"base64,omitempty"`
	Size      int64  `json:"size"`
	Sha256    string `json:"sha256,omitempty"`
	Magic     string `json:"magic,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
}

func (s *Studio) makeBodyView(ex *model.Exchange, request bool) bodyView {
	ct := ex.ResponseContentType
	hash := ex.ResponseBodyHash
	size := ex.ResponseBodySize
	if request {
		ct = ex.RequestContentType
		hash = ex.RequestBodyHash
		size = ex.RequestBodySize
	}
	if hash == "" {
		return bodyView{Kind: "empty", Size: 0}
	}
	body, err := infer.DecodeExchangeBody(s.store, ex, request)
	if err != nil || body == nil {
		prefix, _ := s.store.ReadBlobPrefix(hash, 128*1024)
		bv := bodyView{Size: size, Truncated: true}
		if len(prefix) > 0 {
			sum := sha256.Sum256(prefix)
			bv.Sha256 = hex.EncodeToString(sum[:])
			if utf8.Valid(prefix) && (codec.IsTextual(ct) || ct == "") {
				bv.Kind = "text"
				bv.Text = string(prefix)
			} else {
				bv.Kind = "binary"
				bv.Magic = codec.SniffMagic(prefix)
				bv.Base64 = base64.StdEncoding.EncodeToString(prefix)
			}
		} else {
			bv.Kind = "binary"
		}
		return bv
	}
	sum := sha256.Sum256(body)
	bv := bodyView{Size: int64(len(body)), Sha256: hex.EncodeToString(sum[:])}
	if len(body) == 0 {
		bv.Kind = "empty"
		return bv
	}
	if v, ok := diff.DecodeJSONUseNumber(bytes.TrimSpace(body)); ok && (codec.IsJSON(ct) || ct == "" || len(bytes.TrimSpace(body)) > 0) {
		pretty, _ := json.MarshalIndent(v, "", "  ")
		if pretty != nil {
			bv.Kind = "json"
			bv.Text = string(pretty)
			return bv
		}
	}
	if utf8.Valid(body) && (codec.IsTextual(ct) || ct == "" || !codec.IsBinary(ct)) {
		bv.Kind = "text"
		bv.Text = string(body)
		return bv
	}
	bv.Kind = "binary"
	bv.Magic = codec.SniffMagic(body)
	if len(body) <= 512*1024 {
		bv.Base64 = base64.StdEncoding.EncodeToString(body)
	} else {
		bv.Base64 = base64.StdEncoding.EncodeToString(body[:512*1024])
		bv.Truncated = true
	}
	return bv
}

func (s *Studio) handleExchangeDetail(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid exchange id")
		return
	}
	ex, err := s.store.GetExchange(id)
	if errors.Is(err, storage.ErrNotFound) || (err == nil && ex.SessionID != s.sessionID) {
		writeErr(w, http.StatusNotFound, "exchange not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	tm := s.templateMap()
	ex.Template = tm[ex.ID]
	frames := make([]frameDetail, 0, len(ex.Frames))
	for _, f := range ex.Frames {
		fd := frameDetail{ID: f.ID, Seq: f.Seq, Direction: f.Direction, Kind: f.Kind, OffsetUs: f.OffsetUs, DataSize: f.DataSize, Meta: f.Meta}
		var payload []byte
		if f.DataHash != "" {
			payload, _ = s.store.GetBlob(f.DataHash)
		}
		if len(payload) == 0 && f.Text != "" {
			payload = []byte(f.Text)
		}
		hexPayload := payload
		if len(hexPayload) > 64*1024 {
			hexPayload = hexPayload[:64*1024]
			fd.Truncated = true
		}
		fd.Hex = hex.EncodeToString(hexPayload)
		fd.Text = strings.ToValidUTF8(string(payload), "\uFFFD")
		if len(payload) <= 64*1024 {
			fd.Base64 = base64.StdEncoding.EncodeToString(payload)
		}
		if fd.DataSize == 0 {
			fd.DataSize = len(payload)
		}
		frames = append(frames, fd)
	}
	ex.Frames = nil
	out := map[string]any{
		"exchange": ex, "request_body": s.makeBodyView(ex, true), "response_body": s.makeBodyView(ex, false), "frames": frames,
	}
	if ex.Protocol == model.ProtoGRPC {
		out["grpc"] = s.grpcDetail(ex)
	}
	if ld := s.llmDetail(ex); ld != nil {
		out["llm"] = ld
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Studio) grpcDetail(ex *model.Exchange) map[string]any {
	res := map[string]any{"schema_loaded": s.protoSchema != nil, "method": ex.Path}
	if s.protoSchema == nil {
		res["error"] = "no protobuf schema loaded (use --proto or --grpc-reflect)"
		return res
	}
	m := s.protoSchema.MethodForPath(ex.Path)
	if m == nil {
		res["error"] = "no gRPC method matches " + ex.Path
		return res
	}
	res["service"] = m.Service
	res["rpc"] = m.Name
	res["input_type"] = m.InputName
	res["output_type"] = m.OutputName
	res["server_streaming"] = m.ServerStreaming
	res["client_streaming"] = m.ClientStreaming
	if reqBody, err := infer.DecodeExchangeBody(s.store, ex, true); err == nil && len(reqBody) > 0 {
		val, frames, derr := grpcproto.DecodeBody(s.protoSchema, ex.Path, "request", reqBody)
		res["request"] = val
		res["request_frames"] = frames
		if derr != nil {
			res["request_error"] = derr.Error()
		}
	}
	if respBody, err := infer.DecodeExchangeBody(s.store, ex, false); err == nil && len(respBody) > 0 {
		val, frames, derr := grpcproto.DecodeBody(s.protoSchema, ex.Path, "response", respBody)
		res["response"] = val
		res["response_frames"] = frames
		if derr != nil {
			res["response_error"] = derr.Error()
		}
	}
	return res
}

func percentile(vals []float64, p float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	cp := append([]float64(nil), vals...)
	sort.Float64s(cp)
	if len(cp) == 1 {
		return cp[0]
	}
	rank := p / 100 * float64(len(cp)-1)
	lo := int(math.Floor(rank))
	hi := int(math.Ceil(rank))
	if lo == hi {
		return cp[lo]
	}
	return cp[lo] + (cp[hi]-cp[lo])*(rank-float64(lo))
}

func (s *Studio) handleOverview(w http.ResponseWriter, r *http.Request) {
	exchanges, err := s.store.ListExchanges(s.sessionID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	a := s.analysisSnapshot()
	tm := s.templateMap()
	var durs []float64
	statusCounts := map[string]int{"2xx": 0, "3xx": 0, "4xx": 0, "5xx": 0, "other": 0}
	protoCounts := map[string]int{}
	type epLat struct {
		vals []float64
	}
	epLatMap := map[string]*epLat{}
	var minT, maxT int64
	wsUpgrades := 0
	for _, ex := range exchanges {
		ms := float64(ex.DurationNs) / 1e6
		if ex.DurationNs > 0 {
			durs = append(durs, ms)
		}
		switch {
		case ex.Status >= 200 && ex.Status < 300:
			statusCounts["2xx"]++
		case ex.Status >= 300 && ex.Status < 400:
			statusCounts["3xx"]++
		case ex.Status >= 400 && ex.Status < 500:
			statusCounts["4xx"]++
		case ex.Status >= 500 && ex.Status < 600:
			statusCounts["5xx"]++
		default:
			statusCounts["other"]++
		}
		if ex.Status == http.StatusSwitchingProtocols {
			wsUpgrades++
		}
		proto := "HTTP/1.1"
		if ex.GraphQLHash != "" {
			proto = "GraphQL"
		} else if ex.Protocol == model.ProtoWS {
			proto = "WebSocket"
		} else if ex.Protocol == model.ProtoSSE {
			proto = "SSE"
		} else if ex.Protocol == model.ProtoGRPC {
			proto = "gRPC"
		} else if cp, _ := ex.Meta["client_proto"].(string); strings.Contains(cp, "HTTP/2") {
			proto = "HTTP/2"
		}
		protoCounts[proto]++
		tmpl := tm[ex.ID]
		if tmpl == "" {
			tmpl = ex.Path
		}
		key := ex.Method + " " + tmpl
		if epLatMap[key] == nil {
			epLatMap[key] = &epLat{}
		}
		epLatMap[key].vals = append(epLatMap[key].vals, ms)
		if minT == 0 || ex.StartedAtNs < minT {
			minT = ex.StartedAtNs
		}
		if ex.StartedAtNs > maxT {
			maxT = ex.StartedAtNs
		}
	}
	type spark struct {
		T        int64   `json:"t"`
		Requests int     `json:"requests"`
		Errors   int     `json:"errors"`
		P95Ms    float64 `json:"p95_ms"`
	}
	const buckets = 12
	sparkline := make([]spark, buckets)
	bucketDurs := make([][]float64, buckets)
	if maxT <= minT {
		maxT = minT + 1
	}
	span := float64(maxT - minT)
	for i := 0; i < buckets; i++ {
		sparkline[i].T = minT + int64(span*float64(i)/float64(buckets))
	}
	for _, ex := range exchanges {
		idx := int(float64(ex.StartedAtNs-minT) / span * float64(buckets))
		if idx >= buckets {
			idx = buckets - 1
		}
		if idx < 0 {
			idx = 0
		}
		sparkline[idx].Requests++
		if ex.Status >= 400 || ex.Error != "" {
			sparkline[idx].Errors++
		}
		bucketDurs[idx] = append(bucketDurs[idx], float64(ex.DurationNs)/1e6)
	}
	for i := range sparkline {
		sparkline[i].P95Ms = math.Round(percentile(bucketDurs[i], 95)*100) / 100
	}
	type kv struct {
		Name  string `json:"name"`
		Value int    `json:"value"`
	}
	var protocols []kv
	for k, v := range protoCounts {
		protocols = append(protocols, kv{k, v})
	}
	sort.Slice(protocols, func(i, j int) bool {
		if protocols[i].Value != protocols[j].Value {
			return protocols[i].Value > protocols[j].Value
		}
		return protocols[i].Name < protocols[j].Name
	})
	p50, p95, p99 := percentile(durs, 50), percentile(durs, 95), percentile(durs, 99)
	type epBar struct {
		Endpoint string  `json:"endpoint"`
		P50      float64 `json:"p50"`
		P95      float64 `json:"p95"`
		P99      float64 `json:"p99"`
		Count    int     `json:"count"`
	}
	var epBars []epBar
	for k, v := range epLatMap {
		epBars = append(epBars, epBar{Endpoint: k, P50: round2(percentile(v.vals, 50)), P95: round2(percentile(v.vals, 95)), P99: round2(percentile(v.vals, 99)), Count: len(v.vals)})
	}
	sort.Slice(epBars, func(i, j int) bool {
		if epBars[i].P95 != epBars[j].P95 {
			return epBars[i].P95 > epBars[j].P95
		}
		return epBars[i].Endpoint < epBars[j].Endpoint
	})
	if len(epBars) > 8 {
		epBars = epBars[:8]
	}
	s.diffMu.RLock()
	var anomalies []diff.Finding
	var diffSummary any
	var diffAvailable bool
	diffRegressions, diffMasked := 0, 0
	if s.diffRes != nil {
		anomalies = append(anomalies, s.diffRes.Findings...)
		sort.SliceStable(anomalies, func(i, j int) bool {
			if anomalies[i].Latency != anomalies[j].Latency {
				return anomalies[i].Latency
			}
			return anomalies[i].ExchangeSeq < anomalies[j].ExchangeSeq
		})
		if len(anomalies) > 12 {
			anomalies = anomalies[:12]
		}
		diffSummary = s.diffRes.Summary
		diffAvailable = true
		diffRegressions = len(s.diffRes.Findings)
		diffMasked = len(s.diffRes.Masked)
	}
	health := 100
	if s.diffRes != nil {
		health = s.diffRes.Summary.HealthScore
	} else if len(exchanges) > 0 {
		bad := statusCounts["4xx"] + statusCounts["5xx"] + statusCounts["other"] - wsUpgrades
		if bad < 0 {
			bad = 0
		}
		health = int(math.Round(100 * (1 - float64(bad)/float64(len(exchanges)))))
	}
	s.diffMu.RUnlock()
	if anomalies == nil {
		anomalies = []diff.Finding{}
	}
	if protocols == nil {
		protocols = []kv{}
	}
	if epBars == nil {
		epBars = []epBar{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"kpis": map[string]any{
			"requests": len(exchanges), "endpoints": len(a.Endpoints), "causal_edges": len(a.Edges), "health_score": health,
			"regressions": diffRegressions, "noise_masked": diffMasked,
		},
		"sparkline": sparkline, "protocols": protocols,
		"latency": map[string]any{
			"p50_ms": round2(p50), "p95_ms": round2(p95), "p99_ms": round2(p99),
			"bars": []any{map[string]any{"label": "P50", "value": round2(p50)}, map[string]any{"label": "P95", "value": round2(p95)}, map[string]any{"label": "P99", "value": round2(p99)}},
			"endpoints": epBars,
		},
		"status_counts": statusCounts, "anomalies": anomalies, "diff_available": diffAvailable, "diff_summary": diffSummary,
		"session": map[string]any{"id": s.session.ID, "name": s.session.Name, "source": s.session.Source},
		"replay_url": s.replayInfo()["url"],
	})
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// ---- Embedded replay ----

func (s *Studio) currentChaos() chaos.Config {
	s.replayMu.Lock()
	defer s.replayMu.Unlock()
	if s.replayRunning && s.replaySrv != nil {
		return s.replaySrv.ChaosConfig()
	}
	return s.chaosCfg
}

func (s *Studio) chaosYAML() string {
	y, _ := s.currentChaos().YAML()
	return y
}

func (s *Studio) startReplay() error {
	s.replayMu.Lock()
	defer s.replayMu.Unlock()
	if s.replayRunning {
		return nil
	}
	s.mocksMu.RLock()
	mocks := append([]model.MockRule(nil), s.mocks...)
	s.mocksMu.RUnlock()
	srv, err := replay.NewServerWithOptions(s.store, s.sessionID, s.chaosCfg, replay.Options{Mocks: mocks})
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	hs := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	srv.SetShutdown(func() { go s.stopReplay() })
	s.replaySrv = srv
	s.replayHTTP = hs
	s.replayLn = ln
	s.replayURL = "http://" + ln.Addr().String()
	s.replayRunning = true
	go func() {
		_ = hs.Serve(ln)
	}()
	s.log("info", "replay", "embedded replay server listening on "+s.replayURL)
	return nil
}

func (s *Studio) stopReplay() {
	s.replayMu.Lock()
	if !s.replayRunning {
		s.replayMu.Unlock()
		return
	}
	hs := s.replayHTTP
	srv := s.replaySrv
	url := s.replayURL
	if srv != nil {
		srv.SetShutdown(nil)
	}
	s.replayRunning = false
	s.replaySrv = nil
	s.replayHTTP = nil
	s.replayLn = nil
	s.replayURL = ""
	s.replayMu.Unlock()
	if hs != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
		if err := hs.Shutdown(ctx); err != nil {
			_ = hs.Close()
		}
		cancel()
	}
	s.log("info", "replay", "embedded replay server stopped ("+url+")")
}

func (s *Studio) replayInfo() map[string]any {
	s.replayMu.Lock()
	defer s.replayMu.Unlock()
	cfg := s.chaosCfg
	if s.replayRunning && s.replaySrv != nil {
		cfg = s.replaySrv.ChaosConfig()
	}
	return map[string]any{"running": s.replayRunning, "url": s.replayURL, "chaos": cfg, "seed": cfg.Seed}
}

func (s *Studio) telemetryEnvelope() map[string]any {
	s.replayMu.Lock()
	running := s.replayRunning
	url := s.replayURL
	srv := s.replaySrv
	cfg := s.chaosCfg
	if running && srv != nil {
		cfg = srv.ChaosConfig()
	}
	s.replayMu.Unlock()
	var snap replay.Snapshot
	if running && srv != nil {
		snap = srv.Telemetry().Snapshot()
	} else {
		snap = replay.NewTelemetry().Snapshot()
	}
	return map[string]any{"running": running, "replay_url": url, "chaos": cfg, "snapshot": snap}
}

func (s *Studio) handleChaosUpdate(w http.ResponseWriter, r *http.Request) {
	body, err := readBodyLimited(r, 128*1024)
	if err != nil {
		if errors.Is(err, errRequestBodyTooLarge) {
			writeBodyError(w, err, "")
			return
		}
		writeErr(w, http.StatusBadRequest, "failed to read body")
		return
	}
	cfg, err := chaos.ParseConfig(body)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := cfg.Validate(); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.replayMu.Lock()
	s.chaosCfg = cfg
	if s.replayRunning && s.replaySrv != nil {
		if err := s.replaySrv.SetChaos(cfg); err != nil {
			s.replayMu.Unlock()
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	running := s.replayRunning
	s.replayMu.Unlock()
	s.log("info", "chaos", fmt.Sprintf("chaos config hot-updated: seed=%d status_rate=%.2f utf8_split=%.2f jitter=%.1fms long_tail=%.2f tcp_cut=%.2f bandwidth=%.0fkbps", cfg.Seed, cfg.StatusRate, cfg.UTF8SplitRate, cfg.JitterMs, cfg.LongTailRate, cfg.TCPCutRate, cfg.BandwidthKbps))
	yamlText, _ := cfg.YAML()
	writeJSON(w, http.StatusOK, map[string]any{"status": "updated", "running": running, "config": cfg, "yaml": yamlText, "telemetry": s.telemetryEnvelope()})
}

func (s *Studio) handleTelemetryWS(w http.ResponseWriter, r *http.Request) {
	up := websocket.Upgrader{}
	conn, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	conn.SetReadLimit(1024)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()
	send := func() bool {
		_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		return conn.WriteJSON(map[string]any{"type": "telemetry", "data": s.telemetryEnvelope()}) == nil
	}
	if !send() {
		return
	}
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-r.Context().Done():
			return
		case <-ticker.C:
			if !send() {
				return
			}
		}
	}
}

// ---- Export / logs ----

func (s *Studio) generateFiles(format string) (map[string]string, error) {
	rules := s.rulesSnapshot()
	a := s.analysisSnapshot()
	files, err := exporter.GenerateFiles(s.store, s.sessionID, a, rules, format)
	if err != nil {
		return nil, err
	}
	return files, nil
}

func (s *Studio) handleExportJSON(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Format string `json:"format"`
	}
	if err := decodeJSONRequest(r, 1<<20, &body); err != nil {
		writeBodyError(w, err, "invalid json body")
		return
	}
	files, err := s.generateFiles(strings.ToLower(strings.TrimSpace(body.Format)))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	type fileOut struct {
		Name        string `json:"name"`
		ContentType string `json:"content_type"`
		Content     string `json:"content"`
	}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	out := make([]fileOut, 0, len(names))
	for _, n := range names {
		ct := "text/plain; charset=utf-8"
		if strings.HasSuffix(n, ".yaml") || strings.HasSuffix(n, ".yml") {
			ct = "application/yaml; charset=utf-8"
		} else if strings.HasSuffix(n, ".py") {
			ct = "text/x-python; charset=utf-8"
		} else if strings.HasSuffix(n, ".js") {
			ct = "text/javascript; charset=utf-8"
		}
		out = append(out, fileOut{Name: n, ContentType: ct, Content: files[n]})
	}
	s.log("info", "export", fmt.Sprintf("exported %s contract (%d files)", body.Format, len(files)))
	writeJSON(w, http.StatusOK, map[string]any{"format": body.Format, "files": out})
}

func (s *Studio) handleExportZip(w http.ResponseWriter, r *http.Request, format string) {
	files, err := s.generateFiles(strings.ToLower(strings.TrimSpace(format)))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fw, err := zw.Create(n)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		_, _ = fw.Write([]byte(files[n]))
	}
	_ = zw.Close()
	s.log("info", "export", fmt.Sprintf("downloaded %s contract bundle (%d files)", format, len(files)))
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="wiretwin-%s.zip"`, strings.ToLower(format)))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}

func (s *Studio) handleLogs(w http.ResponseWriter, r *http.Request) {
	studioLogs := s.logs.list()
	env := s.telemetryEnvelope()
	var out []LogEntry
	out = append(out, studioLogs...)
	if snap, ok := env["snapshot"].(replay.Snapshot); ok {
		for _, e := range snap.Recent {
			level := "info"
			if e.Status >= 500 || e.Error != "" {
				level = "error"
			} else if e.Status >= 400 || len(e.Faults) > 0 {
				level = "warn"
			}
			msg := fmt.Sprintf("%s %s → %d (%.1fms)", e.Method, e.Path, e.Status, e.DurationMs)
			if len(e.Faults) > 0 {
				msg += " · faults: " + strings.Join(e.Faults, ",")
			}
			if e.Error != "" {
				msg += " · " + e.Error
			}
			out = append(out, LogEntry{ID: (1 << 40) + e.ID, Time: e.Time, Level: level, Source: "proxy", Message: msg})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Time != out[j].Time {
			return out[i].Time > out[j].Time
		}
		return out[i].ID > out[j].ID
	})
	if len(out) > 200 {
		out = out[:200]
	}
	if out == nil {
		out = []LogEntry{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"logs": out})
}

// ---- Static assets ----

var staticTypes = map[string]string{
	".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".mjs": "text/javascript; charset=utf-8",
	".css": "text/css; charset=utf-8", ".svg": "image/svg+xml", ".json": "application/json", ".png": "image/png",
	".jpg": "image/jpeg", ".ico": "image/x-icon", ".woff2": "font/woff2", ".map": "application/json",
}

func (s *Studio) serveStatic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	fsys := distFS()
	clean := path.Clean("/" + r.URL.Path)
	rel := strings.TrimPrefix(clean, "/")
	if rel == "" || rel == "." {
		rel = "index.html"
	}
	data, err := fs.ReadFile(fsys, rel)
	isIndex := rel == "index.html"
	if err != nil {
		if path.Ext(rel) != "" {
			http.NotFound(w, r)
			return
		}
		data, err = fs.ReadFile(fsys, "index.html")
		if err != nil {
			http.Error(w, "studio assets unavailable", http.StatusInternalServerError)
			return
		}
		isIndex = true
	}
	ext := strings.ToLower(path.Ext(rel))
	if isIndex {
		ext = ".html"
	}
	ct := staticTypes[ext]
	if ct == "" {
		ct = http.DetectContentType(data)
	}
	w.Header().Set("Content-Type", ct)
	if isIndex {
		w.Header().Set("Cache-Control", "no-cache")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(data)
	}
}
