package replay

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"

	"github.com/n44897162-eng/wiretwin/internal/chaos"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/proxy"
	"github.com/n44897162-eng/wiretwin/internal/reqopt"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

type RPSPoint struct {
	T   int64   `json:"t"`
	RPS float64 `json:"rps"`
}

type HistBucket struct {
	Label string `json:"label"`
	Count int64  `json:"count"`
}

type RequestLog struct {
	ID         int64    `json:"id"`
	Trigger    uint64   `json:"trigger"`
	Time       int64    `json:"time"`
	Method     string   `json:"method"`
	Path       string   `json:"path"`
	Status     int      `json:"status"`
	DurationMs float64  `json:"duration_ms"`
	TTFTMs     float64  `json:"ttft_ms"`
	Protocol   string   `json:"protocol"`
	Faults     []string `json:"faults,omitempty"`
	Error      string   `json:"error,omitempty"`
	Bytes      int64    `json:"bytes"`
	Fallback   string   `json:"fallback,omitempty"`
}

type Snapshot struct {
	Now            int64            `json:"now"`
	UptimeMs       int64            `json:"uptime_ms"`
	Total          int64            `json:"total"`
	ActiveRequests int64            `json:"active_requests"`
	ActiveStreams  int64            `json:"active_streams"`
	RPS            float64          `json:"rps"`
	Status2xx      int64            `json:"status_2xx"`
	Status4xx      int64            `json:"status_4xx"`
	Status5xx      int64            `json:"status_5xx"`
	StatusOther    int64            `json:"status_other"`
	Faults         int64            `json:"faults"`
	RPSeries       []RPSPoint       `json:"rps_series"`
	TTFTBuckets    []HistBucket     `json:"ttft_buckets"`
	FaultCounts    map[string]int64 `json:"fault_counts"`
	Recent         []RequestLog     `json:"recent"`
	TotalBytes     int64            `json:"total_bytes"`
}

type Telemetry struct {
	mu             sync.Mutex
	start          time.Time
	total          int64
	activeRequests atomic.Int64
	activeStreams  atomic.Int64
	status2xx      int64
	status4xx      int64
	status5xx      int64
	statusOther    int64
	totalBytes     int64
	faultCounts    map[string]int64
	ttftCounts     [8]int64
	secCounts      map[int64]int64
	recent         []RequestLog
	recentPos      int
	nextID         int64
}

var ttftLabels = []string{"0-5ms", "5-10ms", "10-20ms", "20-40ms", "40-80ms", "80-160ms", "160-320ms", ">320ms"}

func NewTelemetry() *Telemetry {
	return &Telemetry{start: time.Now(), faultCounts: map[string]int64{}, secCounts: map[int64]int64{}}
}

func (t *Telemetry) IncActiveRequests() { t.activeRequests.Add(1) }
func (t *Telemetry) DecActiveRequests() { t.activeRequests.Add(-1) }
func (t *Telemetry) IncActiveStreams()  { t.activeStreams.Add(1) }
func (t *Telemetry) DecActiveStreams()  { t.activeStreams.Add(-1) }

func (t *Telemetry) Record(e RequestLog) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.nextID++
	e.ID = t.nextID
	if e.Time == 0 {
		e.Time = time.Now().UnixMilli()
	}
	t.total++
	if e.Status >= 200 && e.Status < 300 {
		t.status2xx++
	} else if e.Status >= 400 && e.Status < 500 {
		t.status4xx++
	} else if e.Status >= 500 && e.Status < 600 {
		t.status5xx++
	} else {
		t.statusOther++
	}
	t.totalBytes += e.Bytes
	for _, f := range e.Faults {
		t.faultCounts[f]++
	}
	if e.TTFTMs > 0 {
		switch {
		case e.TTFTMs < 5:
			t.ttftCounts[0]++
		case e.TTFTMs < 10:
			t.ttftCounts[1]++
		case e.TTFTMs < 20:
			t.ttftCounts[2]++
		case e.TTFTMs < 40:
			t.ttftCounts[3]++
		case e.TTFTMs < 80:
			t.ttftCounts[4]++
		case e.TTFTMs < 160:
			t.ttftCounts[5]++
		case e.TTFTMs < 320:
			t.ttftCounts[6]++
		default:
			t.ttftCounts[7]++
		}
	}
	if t.secCounts == nil {
		t.secCounts = map[int64]int64{}
	}
	t.secCounts[e.Time/1000]++
	cutoffSec := (e.Time - 65000) / 1000
	for sec := range t.secCounts {
		if sec < cutoffSec {
			delete(t.secCounts, sec)
		}
	}
	if len(t.recent) < 300 {
		t.recent = append(t.recent, e)
		if len(t.recent) == 300 {
			t.recentPos = 0
		}
	} else {
		t.recent[t.recentPos] = e
		t.recentPos = (t.recentPos + 1) % 300
	}
}

func (t *Telemetry) Snapshot() Snapshot {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now().UnixMilli()
	s := Snapshot{
		Now: now, UptimeMs: time.Since(t.start).Milliseconds(), Total: t.total,
		ActiveRequests: t.activeRequests.Load(), ActiveStreams: t.activeStreams.Load(),
		Status2xx: t.status2xx, Status4xx: t.status4xx, Status5xx: t.status5xx, StatusOther: t.statusOther,
		TotalBytes: t.totalBytes, FaultCounts: map[string]int64{},
	}
	for k, v := range t.faultCounts {
		s.FaultCounts[k] = v
		s.Faults += v
	}
	lastSec := now / 1000
	s.RPSeries = make([]RPSPoint, 0, 30)
	seriesStart := lastSec - 29
	for i := 0; i < 30; i++ {
		sec := seriesStart + int64(i)
		s.RPSeries = append(s.RPSeries, RPSPoint{T: sec * 1000, RPS: float64(t.secCounts[sec])})
	}
	s.RPS = float64(t.secCounts[lastSec])
	s.TTFTBuckets = make([]HistBucket, 8)
	for i, l := range ttftLabels {
		s.TTFTBuckets[i] = HistBucket{Label: l, Count: t.ttftCounts[i]}
	}
	s.Recent = make([]RequestLog, 0, len(t.recent))
	limit := 100
	count := len(t.recent)
	if count > limit {
		count = limit
	}
	if len(t.recent) < 300 {
		for i := len(t.recent) - 1; i >= len(t.recent)-count; i-- {
			e := t.recent[i]
			if len(e.Faults) > 0 {
				e.Faults = append([]string(nil), e.Faults...)
			}
			s.Recent = append(s.Recent, e)
		}
	} else {
		for k := 0; k < count; k++ {
			idx := (t.recentPos - 1 - k + 300*2) % 300
			e := t.recent[idx]
			if len(e.Faults) > 0 {
				e.Faults = append([]string(nil), e.Faults...)
			}
			s.Recent = append(s.Recent, e)
		}
	}
	return s
}

func (t *Telemetry) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.total = 0
	t.status2xx, t.status4xx, t.status5xx, t.statusOther = 0, 0, 0, 0
	t.totalBytes = 0
	t.faultCounts = map[string]int64{}
	t.ttftCounts = [8]int64{}
	t.secCounts = map[int64]int64{}
	t.recent = nil
	t.recentPos = 0
}

type Server struct {
	engine     *Engine
	store      *storage.Store
	sessionID  string
	chaosMu    sync.RWMutex
	cfg        chaos.Config
	reqCounter atomic.Uint64
	telemetry  *Telemetry
	traceMu    sync.Mutex
	trace      []chaos.TraceEvent
	tracePos   int
	traceSeq   int
	traceLimit int
	start      time.Time
	shutdown   func()
	shutdownMu sync.RWMutex

	extraHeaders model.Headers
	safeOnly     bool
	allowPaths   []string
}

type Options struct {
	Strict       bool
	ExtraHeaders model.Headers
	SafeOnly     bool
	AllowPaths   []string
	Mocks        []model.MockRule
}

func NewServer(store *storage.Store, sessionID string, cfg chaos.Config, strict bool) (*Server, error) {
	return NewServerWithOptions(store, sessionID, cfg, Options{Strict: strict})
}

func NewServerWithOptions(store *storage.Store, sessionID string, cfg chaos.Config, opts Options) (*Server, error) {
	cfg.Normalize()
	if cfg.Seed == 0 {
		cfg.Seed = 42
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	engine, err := NewEngine(store, sessionID, cfg.Seed, opts.Strict)
	if err != nil {
		return nil, err
	}
	engine.SetMocks(opts.Mocks)
	var extra model.Headers
	if opts.ExtraHeaders != nil {
		extra = opts.ExtraHeaders.Clone()
	}
	allow := append([]string(nil), opts.AllowPaths...)
	return &Server{
		engine: engine, store: store, sessionID: sessionID, cfg: cfg, telemetry: NewTelemetry(),
		traceLimit: 5000, start: time.Now(),
		extraHeaders: extra, safeOnly: opts.SafeOnly, allowPaths: allow,
	}, nil
}

func (s *Server) Engine() *Engine                 { return s.engine }
func (s *Server) SetMocks(mocks []model.MockRule) { s.engine.SetMocks(mocks) }
func (s *Server) Telemetry() *Telemetry           { return s.telemetry }
func (s *Server) StartTime() time.Time            { return s.start }
func (s *Server) SessionID() string               { return s.sessionID }
func (s *Server) SetShutdown(fn func())           { s.shutdownMu.Lock(); s.shutdown = fn; s.shutdownMu.Unlock() }

func (s *Server) ChaosConfig() chaos.Config {
	s.chaosMu.RLock()
	defer s.chaosMu.RUnlock()
	return s.cfg
}

func (s *Server) SetChaos(cfg chaos.Config) error {
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return err
	}
	if cfg.Seed == 0 {
		cfg.Seed = 42
	}
	s.chaosMu.Lock()
	s.cfg = cfg
	s.chaosMu.Unlock()
	s.engine.SetSeed(cfg.Seed)
	return nil
}

func (s *Server) addTrace(trigger uint64, typ string, frame int, detail map[string]any) {
	s.traceMu.Lock()
	defer s.traceMu.Unlock()
	s.traceSeq++
	ev := chaos.TraceEvent{Trigger: trigger, Seq: s.traceSeq, Type: typ, Frame: frame, Detail: detail}
	if s.traceLimit <= 0 {
		s.traceLimit = 5000
	}
	if len(s.trace) < s.traceLimit {
		s.trace = append(s.trace, ev)
		if len(s.trace) == s.traceLimit {
			s.tracePos = 0
		}
		return
	}
	s.trace[s.tracePos] = ev
	s.tracePos = (s.tracePos + 1) % s.traceLimit
}

func (s *Server) Trace() []chaos.TraceEvent {
	s.traceMu.Lock()
	defer s.traceMu.Unlock()
	out := make([]chaos.TraceEvent, len(s.trace))
	if len(s.trace) < s.traceLimit || s.traceLimit <= 0 {
		copy(out, s.trace)
		return out
	}
	n := copy(out, s.trace[s.tracePos:])
	copy(out[n:], s.trace[:s.tracePos])
	return out
}

func (s *Server) ResetTrace() {
	s.traceMu.Lock()
	s.trace = nil
	s.tracePos = 0
	s.traceSeq = 0
	s.traceMu.Unlock()
	s.telemetry.Reset()
	s.reqCounter.Store(0)
}

func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(s.serveHTTP)
}

func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/__wiretwin/") {
		s.handleAdmin(w, r)
		return
	}
	r = reqopt.ApplyToRequest(r, s.extraHeaders)
	if isWSUpgrade(r) {
		s.handleWS(w, r)
		return
	}
	s.handleReplay(w, r)
}

func isWSUpgrade(r *http.Request) bool {
	if !strings.EqualFold(strings.TrimSpace(r.Header.Get("Upgrade")), "websocket") {
		return false
	}
	for _, part := range strings.Split(r.Header.Get("Connection"), ",") {
		if strings.EqualFold(strings.TrimSpace(part), "upgrade") {
			return true
		}
	}
	return false
}

func isLoopback(remote string) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

func (s *Server) handleAdmin(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/__wiretwin")
	switch path {
	case "/health":
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "ok", "session_id": s.sessionID, "engine": s.engine.Stats(), "chaos": s.ChaosConfig(),
			"safe_only": s.safeOnly, "request_overrides": len(s.extraHeaders),
		})
	case "/telemetry":
		writeJSON(w, http.StatusOK, s.telemetry.Snapshot())
	case "/trace":
		writeJSON(w, http.StatusOK, map[string]any{"seed": s.ChaosConfig().Seed, "events": s.Trace()})
	case "/chaos":
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, s.ChaosConfig())
		case http.MethodPut, http.MethodPost:
			if !isLoopback(r.RemoteAddr) {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": "admin_endpoint_local_only"})
				return
			}
			body, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
			cfg, err := chaos.ParseConfig(body)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
			if err := s.SetChaos(cfg); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"status": "updated", "config": s.ChaosConfig()})
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		}
	case "/trace/reset", "/reset":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
			return
		}
		if !isLoopback(r.RemoteAddr) {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "admin_endpoint_local_only"})
			return
		}
		s.ResetTrace()
		writeJSON(w, http.StatusOK, map[string]any{"status": "reset"})
	case "/shutdown":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
			return
		}
		if !isLoopback(r.RemoteAddr) {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "admin_endpoint_local_only"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "shutting_down"})
		s.shutdownMu.RLock()
		fn := s.shutdown
		s.shutdownMu.RUnlock()
		if fn != nil {
			go fn()
		}
	default:
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "unknown_admin_endpoint"})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func chunksToAny(chunks []chaos.ChunkRange) []any {
	out := make([]any, 0, len(chunks))
	for _, ch := range chunks {
		out = append(out, map[string]any{"start": ch.Start, "end": ch.End, "utf8_boundary": ch.UTF8Boundary})
	}
	return out
}

func appendFault(faults []string, f string) []string {
	for _, x := range faults {
		if x == f {
			return faults
		}
	}
	return append(faults, f)
}

func roundMs(d time.Duration) float64 {
	return math.Round(float64(d.Microseconds())/10) / 100
}

func sleepWithContext(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}

func (s *Server) handleReplay(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	trigger := s.reqCounter.Add(1)
	cfg := s.ChaosConfig()
	s.telemetry.IncActiveRequests()
	var (
		status    int
		protocol  = model.ProtoHTTP
		ttftMs    float64
		bytesSent int64
		faults    []string
		errStr    string
		fallback  string
	)
	defer func() {
		s.telemetry.DecActiveRequests()
		s.telemetry.Record(RequestLog{
			Trigger: trigger, Method: r.Method, Path: r.URL.Path, Status: status, DurationMs: roundMs(time.Since(start)),
			TTFTMs: roundMs(time.Duration(ttftMs * float64(time.Millisecond))), Protocol: protocol, Faults: faults, Error: errStr,
			Bytes: bytesSent, Fallback: fallback,
		})
	}()

	if s.safeOnly && !reqopt.IsSafeOrAllowed(r.Method, r.URL.Path, s.allowPaths) {
		status = http.StatusForbidden
		protocol = model.ProtoHTTP
		errStr = "safe_only_mode"
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Wiretwin-Safe-Only", "blocked")
		w.WriteHeader(status)
		body := []byte(fmt.Sprintf(`{"error":"safe_only_mode","method":%q,"path":%q,"hint":"use --allow-path or disable --safe-only"}`, r.Method, r.URL.Path))
		n, _ := w.Write(body)
		bytesSent = int64(n)
		return
	}

	if tmpl := s.engine.TemplateForPath(r.Method, r.URL.Path); true {
		if mock, ok := s.engine.MockFor(r.Method, r.URL.Path, tmpl); ok {
			if mock.DelayMs > 0 {
				if !sleepWithContext(r.Context(), time.Duration(mock.DelayMs)*time.Millisecond) {
					status = 0
					errStr = "client_disconnected"
					return
				}
			}
			hdr := w.Header()
			for k, v := range mock.Headers {
				hdr.Set(k, v)
			}
			body := []byte(mock.Body)
			if mock.BodyBase64 != "" {
				if b, derr := base64.StdEncoding.DecodeString(mock.BodyBase64); derr == nil {
					body = b
				}
			}
			if hdr.Get("Content-Type") == "" && json.Valid(body) {
				hdr.Set("Content-Type", "application/json")
			}
			st := mock.Status
			if st == 0 {
				st = http.StatusOK
			}
			st = normalizeStatus(st, http.StatusInternalServerError)
			if mock.ID != "" {
				hdr.Set("X-Wiretwin-Mock", mock.ID)
			} else {
				hdr.Set("X-Wiretwin-Mock", "true")
			}
			status = st
			fallback = "mock"
			w.WriteHeader(st)
			n, _ := w.Write(body)
			bytesSent = int64(n)
			ttftMs = 0.01
			return
		}
	}

	if cfg.Enabled && cfg.StatusRate > 0 && len(cfg.StatusCodes) > 0 {
		if pre := chaos.StatusCodeFor(cfg, trigger); pre != 0 {
			pre = normalizeStatus(pre, http.StatusServiceUnavailable)
			status = pre
			protocol = model.ProtoHTTP
			faults = appendFault(faults, "status_inject")
			s.addTrace(trigger, "status_inject", 0, map[string]any{"code": pre})
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Wiretwin-Chaos", "status_inject")
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(pre)
			body := []byte(fmt.Sprintf(`{"error":"chaos_injected","code":%d,"trigger":%d}`, pre, trigger))
			n, _ := w.Write(body)
			bytesSent = int64(n)
			ttftMs = 0.01
			return
		}
	}

	resp := s.engine.HandleRequest(r)
	status = normalizeStatus(resp.Status, http.StatusBadGateway)
	protocol = resp.Protocol
	fallback = resp.Fallback
	frames := resp.SSEFrames
	if resp.IsSSE && len(frames) == 0 && len(resp.Body) > 0 {
		frames = [][]byte{resp.Body}
	}
	planNeeded := cfg.Enabled && (cfg.UTF8SplitRate > 0 || cfg.JitterMs > 0 || cfg.LongTailRate > 0 || cfg.TCPCutRate > 0 || cfg.BandwidthKbps > 0 || cfg.ClockSkewMs != 0)
	var plan chaos.StreamPlan
	if planNeeded {
		plan = *chaos.BuildStreamPlan(cfg, trigger, resp.IsSSE, frames, resp.Body)
	}
	if plan.StatusCode != 0 {
		code := normalizeStatus(plan.StatusCode, http.StatusServiceUnavailable)
		status = code
		faults = appendFault(faults, "status_inject")
		s.addTrace(trigger, "status_inject", 0, map[string]any{"code": code})
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Wiretwin-Chaos", "status_inject")
		w.WriteHeader(code)
		n, _ := w.Write([]byte(fmt.Sprintf(`{"error":"chaos_injected","code":%d,"trigger":%d}`, code, trigger)))
		bytesSent = int64(n)
		return
	}

	hdr := w.Header()
	for k, vv := range resp.Headers {
		if strings.EqualFold(k, "content-length") || strings.EqualFold(k, "transfer-encoding") || strings.EqualFold(k, "connection") {
			continue
		}
		if existing, ok := hdr[k]; ok {
			hdr[k] = append(existing, vv...)
		} else {
			hdr[k] = vv
		}
	}
	if fallback != "" {
		hdr.Set("X-Wiretwin-Fallback", fallback)
	}
	if plan.ClockSkewMs != 0 {
		hdr.Set("Date", time.Now().Add(time.Duration(plan.ClockSkewMs)*time.Millisecond).UTC().Format(http.TimeFormat))
		faults = appendFault(faults, "clock_skew")
		s.addTrace(trigger, "clock_skew", 0, map[string]any{"ms": plan.ClockSkewMs})
	}
	flusher, _ := w.(http.Flusher)
	markTTFT := func() {
		if ttftMs == 0 {
			ttftMs = float64(time.Since(start).Microseconds()) / 1000
			if ttftMs < 0.01 {
				ttftMs = 0.01
			}
		}
	}
	bandwidthSleep := func(n int) bool {
		if plan.BandwidthKbps > 0 && n > 0 {
			sec := float64(n*8) / (plan.BandwidthKbps * 1000)
			return sleepWithContext(r.Context(), time.Duration(sec*float64(time.Second)))
		}
		return true
	}

	if resp.IsGRPC {
		protocol = model.ProtoGRPC
		if hdr.Get("Content-Type") == "" {
			hdr.Set("Content-Type", "application/grpc")
		}
		trailerKeys := resp.Trailers.SortedKeys()
		if len(trailerKeys) > 0 {
			hdr.Set("Trailer", strings.Join(trailerKeys, ", "))
		}
		w.WriteHeader(status)
		if flusher != nil {
			flusher.Flush()
		}
		s.telemetry.IncActiveStreams()
		defer s.telemetry.DecActiveStreams()
		reqDone := make(chan struct{})
		go func() {
			if r.Body != nil {
				_, _ = io.Copy(io.Discard, r.Body)
			}
			close(reqDone)
		}()
		s2c := make([]GRPCFrameRec, 0, len(resp.GRPCFrames))
		for _, f := range resp.GRPCFrames {
			if f.Direction == model.DirS2C {
				s2c = append(s2c, f)
			}
		}
		sort.SliceStable(s2c, func(i, j int) bool { return s2c[i].OffsetUs < s2c[j].OffsetUs })
		if len(s2c) == 0 && len(resp.Body) > 0 {
			markTTFT()
			n, werr := w.Write(resp.Body)
			if werr != nil {
				errStr = "client_disconnected"
				status = 0
				return
			}
			bytesSent += int64(n)
			if flusher != nil {
				flusher.Flush()
			}
		}
		for _, f := range s2c {
			if wait := time.Duration(f.OffsetUs)*time.Microsecond - time.Since(start); wait > 0 && wait < 30*time.Second {
				timer := time.NewTimer(wait)
				select {
				case <-timer.C:
				case <-r.Context().Done():
					timer.Stop()
					errStr = "client_disconnected"
					status = 0
					return
				}
			}
			markTTFT()
			n, werr := w.Write(f.Payload)
			if werr != nil {
				errStr = "client_disconnected"
				status = 0
				return
			}
			bytesSent += int64(n)
			if flusher != nil {
				flusher.Flush()
			}
		}
		for k, vv := range resp.Trailers {
			for _, v := range vv {
				hdr.Add(http.TrailerPrefix+k, v)
			}
		}
		_ = r.Body.Close()
		select {
		case <-reqDone:
		case <-time.After(200 * time.Millisecond):
		}
		return
	}

	if resp.IsSSE {
		protocol = model.ProtoSSE
		if hdr.Get("Content-Type") == "" {
			hdr.Set("Content-Type", "text/event-stream")
		}
		if hdr.Get("Cache-Control") == "" {
			hdr.Set("Cache-Control", "no-cache")
		}
		hdr.Set("X-Accel-Buffering", "no")
		w.WriteHeader(status)
		if flusher != nil {
			flusher.Flush()
		}
		s.telemetry.IncActiveStreams()
		defer s.telemetry.DecActiveStreams()
		if !planNeeded {
			for _, frame := range frames {
				markTTFT()
				n, werr := w.Write(frame)
				if werr != nil {
					errStr = "client_disconnected"
					status = 0
					return
				}
				bytesSent += int64(n)
				if flusher != nil {
					flusher.Flush()
				}
			}
			return
		}
		if plan.BandwidthKbps > 0 {
			faults = appendFault(faults, "bandwidth_limit")
			s.addTrace(trigger, "bandwidth_limit", 0, map[string]any{"kbps": plan.BandwidthKbps, "chunk_size": 1024})
		}
		total := 0
		for fi, frame := range frames {
			var fp chaos.FramePlan
			if fi < len(plan.Frames) {
				fp = plan.Frames[fi]
			} else {
				fp = chaos.FramePlan{Index: fi, Chunks: []chaos.ChunkRange{{Start: 0, End: len(frame)}}}
			}
			if fp.DelayMs > 0 {
				if !sleepWithContext(r.Context(), time.Duration(fp.DelayMs*float64(time.Millisecond))) {
					status = 0
					errStr = "client_disconnected"
					return
				}
				if fp.LongTail {
					faults = appendFault(faults, "long_tail")
				} else {
					faults = appendFault(faults, "sse_jitter")
				}
			}
			detail := map[string]any{"delay_ms": fp.DelayMs, "long_tail": fp.LongTail, "chunks": chunksToAny(fp.Chunks), "bytes": len(frame), "split": fp.Split, "multibyte_split": fp.MultiByte}
			s.addTrace(trigger, "sse_frame", fi, detail)
			if fp.Split {
				var bounds []int
				for _, ch := range fp.Chunks {
					if ch.UTF8Boundary {
						bounds = append(bounds, ch.End)
					}
				}
				if fp.MultiByte {
					faults = appendFault(faults, "utf8_split")
				} else {
					faults = appendFault(faults, "chunk_split")
				}
				s.addTrace(trigger, "utf8_split", fi, map[string]any{"boundaries": bounds, "multibyte": fp.MultiByte})
			}
			for _, ch := range fp.Chunks {
				if ch.Start < 0 || ch.End > len(frame) || ch.Start > ch.End {
					continue
				}
				part := frame[ch.Start:ch.End]
				if plan.TCPCut && plan.TCPCutAfterBytes > 0 && total+len(part) > plan.TCPCutAfterBytes {
					remain := plan.TCPCutAfterBytes - total
					if remain > 0 {
						markTTFT()
						n, _ := w.Write(part[:remain])
						bytesSent += int64(n)
						total += n
						if flusher != nil {
							flusher.Flush()
						}
					}
					faults = appendFault(faults, "tcp_cut")
					s.addTrace(trigger, "tcp_cut", fi, map[string]any{"after_bytes": total, "after_frames": fi})
					status = 0
					errStr = "chaos_tcp_cut"
					panic(http.ErrAbortHandler)
				}
				markTTFT()
				n, werr := w.Write(part)
				if werr != nil {
					errStr = "client_disconnected"
					status = 0
					return
				}
				bytesSent += int64(n)
				total += n
				if flusher != nil {
					flusher.Flush()
				}
				if !bandwidthSleep(n) {
					status = 0
					errStr = "client_disconnected"
					return
				}
			}
			if plan.TCPCut && plan.TCPCutAfterFrames > 0 && fi+1 >= plan.TCPCutAfterFrames {
				if flusher != nil {
					flusher.Flush()
				}
				faults = appendFault(faults, "tcp_cut")
				s.addTrace(trigger, "tcp_cut", fi, map[string]any{"after_bytes": total, "after_frames": fi + 1})
				status = 0
				errStr = "chaos_tcp_cut"
				panic(http.ErrAbortHandler)
			}
		}
		if plan.TCPCut && plan.TCPCutAfterBytes > 0 && total >= plan.TCPCutAfterBytes {
			if flusher != nil {
				flusher.Flush()
			}
			faults = appendFault(faults, "tcp_cut")
			s.addTrace(trigger, "tcp_cut", len(frames), map[string]any{"after_bytes": total, "after_frames": len(frames)})
			status = 0
			errStr = "chaos_tcp_cut"
			panic(http.ErrAbortHandler)
		}
		return
	}

	// Non-SSE responses.
	body := resp.Body
	if !planNeeded {
		w.WriteHeader(status)
		if len(body) > 0 {
			markTTFT()
			n, werr := w.Write(body)
			if werr != nil {
				errStr = "client_disconnected"
				status = 0
				return
			}
			bytesSent += int64(n)
		}
		return
	}
	chunks := plan.BodyChunks
	if len(chunks) == 0 && len(body) > 0 {
		chunks = []chaos.ChunkRange{{Start: 0, End: len(body)}}
	}
	if len(body) > 0 && (plan.BandwidthKbps > 0 || plan.TCPCut) {
		sizes := make([]int, 0, len(chunks))
		for _, ch := range chunks {
			sizes = append(sizes, ch.End-ch.Start)
		}
		s.addTrace(trigger, "body_chunks", 0, map[string]any{"sizes": sizes, "bandwidth_kbps": plan.BandwidthKbps})
	}
	if plan.BandwidthKbps > 0 {
		faults = appendFault(faults, "bandwidth_limit")
		s.addTrace(trigger, "bandwidth_limit", 0, map[string]any{"kbps": plan.BandwidthKbps, "chunk_size": 1024})
	}
	w.WriteHeader(status)
	total := 0
	streaming := len(chunks) > 1 || plan.BandwidthKbps > 0 || plan.TCPCut
	for _, ch := range chunks {
		if ch.Start < 0 || ch.End > len(body) || ch.Start > ch.End {
			continue
		}
		part := body[ch.Start:ch.End]
		if plan.TCPCut && plan.TCPCutAfterBytes > 0 && total+len(part) > plan.TCPCutAfterBytes {
			remain := plan.TCPCutAfterBytes - total
			if remain > 0 {
				markTTFT()
				n, _ := w.Write(part[:remain])
				bytesSent += int64(n)
				total += n
				if flusher != nil {
					flusher.Flush()
				}
			}
			faults = appendFault(faults, "tcp_cut")
			s.addTrace(trigger, "tcp_cut", 0, map[string]any{"after_bytes": total, "after_frames": 0})
			status = 0
			errStr = "chaos_tcp_cut"
			panic(http.ErrAbortHandler)
		}
		if len(part) > 0 {
			markTTFT()
			n, werr := w.Write(part)
			if werr != nil {
				errStr = "client_disconnected"
				status = 0
				return
			}
			bytesSent += int64(n)
			total += n
			if streaming && flusher != nil {
				flusher.Flush()
			}
			if !bandwidthSleep(n) {
				status = 0
				errStr = "client_disconnected"
				return
			}
		}
	}
	if plan.TCPCut && plan.TCPCutAfterBytes > 0 && total >= plan.TCPCutAfterBytes {
		faults = appendFault(faults, "tcp_cut")
		s.addTrace(trigger, "tcp_cut", 0, map[string]any{"after_bytes": total, "after_frames": 0})
		status = 0
		errStr = "chaos_tcp_cut"
		panic(http.ErrAbortHandler)
	}
}

func sendWSRecorded(conn *websocket.Conn, fr WSFrameRec) error {
	deadline := time.Now().Add(2 * time.Second)
	switch fr.Opcode {
	case 1, 2:
		_ = conn.SetWriteDeadline(deadline)
		return conn.WriteMessage(fr.Opcode, fr.Payload)
	case 8:
		return conn.WriteControl(websocket.CloseMessage, fr.Payload, deadline)
	case 9:
		return conn.WriteControl(websocket.PingMessage, fr.Payload, deadline)
	case 10:
		return conn.WriteControl(websocket.PongMessage, fr.Payload, deadline)
	default:
		_ = conn.SetWriteDeadline(deadline)
		return conn.WriteMessage(websocket.TextMessage, fr.Payload)
	}
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	trigger := s.reqCounter.Add(1)
	cfg := s.ChaosConfig()
	if s.safeOnly && !reqopt.IsSafeOrAllowed(r.Method, r.URL.Path, s.allowPaths) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Wiretwin-Safe-Only", "blocked")
		w.WriteHeader(http.StatusForbidden)
		body := []byte(fmt.Sprintf(`{"error":"safe_only_mode","method":%q,"path":%q,"hint":"use --allow-path or disable --safe-only"}`, r.Method, r.URL.Path))
		n, _ := w.Write(body)
		s.telemetry.Record(RequestLog{Trigger: trigger, Method: r.Method, Path: r.URL.Path, Status: http.StatusForbidden, DurationMs: roundMs(time.Since(start)), Protocol: model.ProtoWS, Error: "safe_only_mode", Bytes: int64(n)})
		return
	}
	if pre := normalizeStatus(chaos.StatusCodeFor(cfg, trigger), 0); pre != 0 {
		s.addTrace(trigger, "status_inject", 0, map[string]any{"code": pre})
		s.telemetry.Record(RequestLog{Trigger: trigger, Method: r.Method, Path: r.URL.Path, Status: pre, Protocol: model.ProtoWS, Faults: []string{"status_inject"}})
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Wiretwin-Chaos", "status_inject")
		w.WriteHeader(pre)
		_, _ = w.Write([]byte(fmt.Sprintf(`{"error":"chaos_injected","code":%d,"trigger":%d}`, pre, trigger)))
		return
	}
	script, ok := s.engine.WSScript(r.URL.Path)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "no_matching_websocket_endpoint", "path": r.URL.Path, "wiretwin": "fallback"})
		return
	}
	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	conn.SetReadLimit(proxy.MaxWSFramePayload)
	s.telemetry.IncActiveRequests()
	s.telemetry.IncActiveStreams()
	var ttftMs float64
	var sentBytes int64
	defer func() {
		s.telemetry.DecActiveStreams()
		s.telemetry.DecActiveRequests()
		s.telemetry.Record(RequestLog{Trigger: trigger, Method: r.Method, Path: r.URL.Path, Status: 101, DurationMs: roundMs(time.Since(start)), TTFTMs: ttftMs, Protocol: model.ProtoWS, Bytes: sentBytes})
	}()
	frames := script.Frames
	cursor := 0
	closed := false
	sendS2C := func() {
		for cursor < len(frames) && frames[cursor].Direction == model.DirS2C {
			fr := frames[cursor]
			cursor++
			if fr.Opcode == 1 || fr.Opcode == 2 {
				if ttftMs == 0 {
					ttftMs = float64(time.Since(start).Microseconds()) / 1000
					if ttftMs < 0.01 {
						ttftMs = 0.01
					}
				}
			}
			if err := sendWSRecorded(conn, fr); err != nil {
				closed = true
				return
			}
			sentBytes += int64(len(fr.Payload))
			if fr.Opcode == 8 {
				closed = true
				return
			}
		}
	}
	sendS2C()
	if closed {
		return
	}
	for {
		_ = conn.SetReadDeadline(time.Now().Add(30 * time.Second))
		mt, _, rerr := conn.ReadMessage()
		if rerr != nil {
			return
		}
		if mt == websocket.CloseMessage {
			// Send recorded server close frame if still pending.
			for cursor < len(frames) {
				fr := frames[cursor]
				cursor++
				if fr.Direction == model.DirS2C && fr.Opcode == 8 {
					_ = sendWSRecorded(conn, fr)
					return
				}
			}
			return
		}
		found := false
		for cursor < len(frames) {
			fr := frames[cursor]
			if fr.Direction == model.DirC2S && (fr.Opcode == 1 || fr.Opcode == 2) {
				if (mt == websocket.TextMessage && fr.Opcode == 1) || (mt == websocket.BinaryMessage && fr.Opcode == 2) {
					cursor++
					found = true
					break
				}
			}
			cursor++
		}
		if !found {
			_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
			_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"error","error":"replay_script_exhausted"}`))
			continue
		}
		sendS2C()
		if closed {
			return
		}
	}
}

var _ = strconv.Itoa
