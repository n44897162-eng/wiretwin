// Package shadow implements a live traffic shadow proxy: requests are served by
// the primary upstream while an asynchronous copy is mirrored to a candidate
// upstream and compared semantically.
package shadow

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/n44897162-eng/wiretwin/internal/codec"
	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/infer"
	"github.com/n44897162-eng/wiretwin/internal/model"
)

type Config struct {
	PrimaryURL     string
	CandidateURL   string
	MirrorWrites   bool
	SampleRate     float64
	Timeout        time.Duration
	MaxBodyBytes   int64
	Epsilon        float64
	Rules          []model.NoiseRule
	ExtraHeaders   model.Headers
	Workers        int
	QueueSize      int
	MaxInflight    int
	MaxQueue       int
	DropPolicy     string
	ReportPath     string
	JSONPath       string
	FailOnDiff     bool
	LatencyWindow  int
	CaptureBodyCap int64
}

type Finding struct {
	ID              string `json:"id"`
	Time            int64  `json:"time"`
	Method          string `json:"method"`
	Path            string `json:"path"`
	Template        string `json:"template"`
	Category        string `json:"category"`
	FieldPath       string `json:"field_path"`
	Message         string `json:"message"`
	A               any    `json:"a,omitempty"`
	B               any    `json:"b,omitempty"`
	Breaking        bool   `json:"breaking"`
	NoiseClassified bool   `json:"noise_classified"`
	StatusA         int    `json:"status_a"`
	StatusB         int    `json:"status_b"`
}

type Record struct {
	ID              int64    `json:"id"`
	Time            int64    `json:"time"`
	Method          string   `json:"method"`
	Path            string   `json:"path"`
	Template        string   `json:"template"`
	StatusA         int      `json:"status_a"`
	StatusB         int      `json:"status_b"`
	LatencyAMs      float64  `json:"latency_a_ms"`
	LatencyBMs      float64  `json:"latency_b_ms"`
	LatencyDeltaMs  float64  `json:"latency_delta_ms"`
	BytesA          int      `json:"bytes_a"`
	BytesB          int      `json:"bytes_b"`
	Findings        int      `json:"findings"`
	NoiseMasked     int      `json:"noise_masked"`
	NoiseFields     []string `json:"noise_fields,omitempty"`
	Error           string   `json:"error,omitempty"`
	Skipped         string   `json:"skipped,omitempty"`
	PrimaryDuration float64  `json:"primary_duration_ms"`
}

type EndpointStat struct {
	Method      string  `json:"method"`
	Template    string  `json:"template"`
	Mirrored    int     `json:"mirrored"`
	Mismatches  int     `json:"mismatches"`
	Errors      int     `json:"errors"`
	AvgLatencyA float64 `json:"avg_latency_a_ms"`
	AvgLatencyB float64 `json:"avg_latency_b_ms"`
	AvgDeltaMs  float64 `json:"avg_delta_ms"`
	LastStatusA int     `json:"last_status_a"`
	LastStatusB int     `json:"last_status_b"`
}

type Summary struct {
	RequestsForwarded int  `json:"requests_forwarded"`
	Mirrored          int  `json:"mirrored"`
	Compared          int  `json:"compared"`
	SkippedUnsafe     int  `json:"skipped_unsafe"`
	SkippedSampled    int  `json:"skipped_sampled"`
	Dropped           int  `json:"dropped"`
	MirrorErrors      int  `json:"mirror_errors"`
	Mismatches        int  `json:"mismatches"`
	ActiveFindings    int  `json:"active_findings"`
	NoiseMasked       int  `json:"noise_masked"`
	BreakingFindings  int  `json:"breaking_findings"`
	MirrorWrites      bool `json:"mirror_writes"`
}

type Snapshot struct {
	GeneratedAt  string             `json:"generated_at"`
	StartedAt    string             `json:"started_at"`
	PrimaryURL   string             `json:"primary_url"`
	CandidateURL string             `json:"candidate_url"`
	Summary      Summary            `json:"summary"`
	Endpoints    []EndpointStat     `json:"endpoints"`
	Findings     []Finding          `json:"findings"`
	Recent       []Record           `json:"recent"`
	NoiseFields  []model.NoiseField `json:"noise_fields"`
	Rules        []model.NoiseRule  `json:"rules"`
	MaxInflight  int                `json:"max_inflight"`
	MaxQueue     int                `json:"max_queue"`
	DropPolicy   string             `json:"drop_policy"`
}

type sampleResp struct {
	method      string
	template    string
	path        string
	contentType string
	status      int
	headers     model.Headers
	body        []byte
}

type mirrorJob struct {
	id       int64
	method   string
	path     string
	query    string
	template string
	headers  http.Header
	body     []byte
	primary  primaryResult
}

type primaryResult struct {
	status      int
	headers     model.Headers
	body        []byte
	durationMs  float64
	bodyBytes   int
	contentType string
	err         error
	truncated   bool
}

type Proxy struct {
	cfg          Config
	primaryURL   *url.URL
	candidateURL *url.URL
	clientA      *http.Client
	clientB      *http.Client
	jobs         chan mirrorJob
	wg           sync.WaitGroup
	sendMu       sync.RWMutex
	closeOnce    sync.Once
	closed       atomic.Bool
	reqCount     atomic.Int64
	mirrorSeq    atomic.Int64

	noiseMu     sync.Mutex
	mu          sync.RWMutex
	startedAt   time.Time
	summary     Summary
	endpoints   map[string]*EndpointStat
	latencyA    map[string][]float64
	latencyB    map[string][]float64
	findings    []Finding
	records     []Record
	noise       *infer.NoiseModel
	noiseFields []model.NoiseField
	samples     []sampleResp
	findingSeq  int64
	lastNoiseAt int
}

func normalizeConfig(cfg Config) (Config, error) {
	cfg.PrimaryURL = strings.TrimSpace(cfg.PrimaryURL)
	cfg.CandidateURL = strings.TrimSpace(cfg.CandidateURL)
	if cfg.PrimaryURL == "" || cfg.CandidateURL == "" {
		return cfg, errors.New("shadow requires both primary and candidate URLs")
	}
	pu, err := url.Parse(cfg.PrimaryURL)
	if err != nil || pu.Host == "" || (pu.Scheme != "http" && pu.Scheme != "https") {
		return cfg, fmt.Errorf("invalid primary URL %q", cfg.PrimaryURL)
	}
	cu, err := url.Parse(cfg.CandidateURL)
	if err != nil || cu.Host == "" || (cu.Scheme != "http" && cu.Scheme != "https") {
		return cfg, fmt.Errorf("invalid candidate URL %q", cfg.CandidateURL)
	}
	if cfg.SampleRate <= 0 || cfg.SampleRate > 1 {
		cfg.SampleRate = 1
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 10 * time.Second
	}
	if cfg.MaxBodyBytes <= 0 {
		cfg.MaxBodyBytes = 8 << 20
	}
	if cfg.CaptureBodyCap <= 0 {
		cfg.CaptureBodyCap = cfg.MaxBodyBytes
	}
	if cfg.Epsilon <= 0 {
		cfg.Epsilon = 1e-9
	}
	if cfg.Workers <= 0 {
		cfg.Workers = 4
	}
	if cfg.MaxInflight <= 0 {
		cfg.MaxInflight = cfg.Workers
	}
	if cfg.MaxInflight > 512 {
		cfg.MaxInflight = 512
	}
	if cfg.MaxQueue > 0 {
		cfg.QueueSize = cfg.MaxQueue
	}
	if cfg.QueueSize <= 0 {
		cfg.QueueSize = 512
	}
	cfg.DropPolicy = strings.ToLower(strings.TrimSpace(cfg.DropPolicy))
	if cfg.DropPolicy == "" {
		cfg.DropPolicy = "newest"
	}
	if cfg.DropPolicy != "newest" && cfg.DropPolicy != "oldest" {
		return cfg, fmt.Errorf("invalid drop policy %q (want newest or oldest)", cfg.DropPolicy)
	}
	if cfg.LatencyWindow <= 0 {
		cfg.LatencyWindow = 200
	}
	cfg.PrimaryURL = strings.TrimRight(cfg.PrimaryURL, "/")
	cfg.CandidateURL = strings.TrimRight(cfg.CandidateURL, "/")
	return cfg, nil
}

func New(cfg Config) (*Proxy, error) {
	cfg, err := normalizeConfig(cfg)
	if err != nil {
		return nil, err
	}
	pu, _ := url.Parse(cfg.PrimaryURL)
	cu, _ := url.Parse(cfg.CandidateURL)
	dialer := &net.Dialer{Timeout: cfg.Timeout, KeepAlive: 30 * time.Second}
	mkClient := func(totalTimeout time.Duration) *http.Client {
		return &http.Client{
			Timeout: totalTimeout,
			Transport: &http.Transport{
				Proxy: nil, DialContext: dialer.DialContext, ForceAttemptHTTP2: true,
				TLSHandshakeTimeout: cfg.Timeout, ResponseHeaderTimeout: cfg.Timeout,
				MaxIdleConns: 128, MaxIdleConnsPerHost: 64, IdleConnTimeout: 60 * time.Second,
				DisableCompression: true,
			},
		}
	}
	p := &Proxy{
		cfg: cfg, primaryURL: pu, candidateURL: cu, clientA: mkClient(0), clientB: mkClient(cfg.Timeout),
		jobs: make(chan mirrorJob, cfg.QueueSize), startedAt: time.Now(),
		endpoints: map[string]*EndpointStat{}, latencyA: map[string][]float64{}, latencyB: map[string][]float64{},
	}
	p.summary.MirrorWrites = cfg.MirrorWrites
	if len(cfg.Rules) > 0 {
		rules := infer.NormalizeRules(cfg.Rules)
		nm := infer.NoiseModel{Rules: rules}
		p.noise = &nm
	}
	for i := 0; i < cfg.MaxInflight; i++ {
		p.wg.Add(1)
		go p.worker()
	}
	return p, nil
}

func (p *Proxy) Close() {
	p.closeOnce.Do(func() {
		p.sendMu.Lock()
		p.closed.Store(true)
		close(p.jobs)
		p.sendMu.Unlock()
		p.wg.Wait()
	})
}

func (p *Proxy) Handler() http.Handler {
	return http.HandlerFunc(p.serveHTTP)
}

func (p *Proxy) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/__wiretwin/shadow/") {
		p.handleAdmin(w, r)
		return
	}
	p.forward(w, r)
}

func (p *Proxy) handleAdmin(w http.ResponseWriter, r *http.Request) {
	if !isLoopback(r.RemoteAddr) {
		http.Error(w, `{"error":"local_only"}`, http.StatusForbidden)
		return
	}
	switch r.URL.Path {
	case "/__wiretwin/shadow/health", "/__wiretwin/shadow/stats":
		writeJSON(w, http.StatusOK, p.Snapshot())
	case "/__wiretwin/shadow/findings":
		snap := p.Snapshot()
		writeJSON(w, http.StatusOK, map[string]any{"summary": snap.Summary, "findings": snap.Findings, "recent": snap.Recent})
	case "/__wiretwin/shadow/report":
		snap := p.Snapshot()
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		_, _ = io.WriteString(w, RenderReport(snap))
	default:
		http.NotFound(w, r)
	}
}

func isLoopback(remote string) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func templateForPath(path string) string {
	if path == "" {
		return "/"
	}
	segs := strings.Split(path, "/")
	for i, seg := range segs {
		if seg == "" {
			continue
		}
		if looksLikeID(seg) {
			segs[i] = "{id}"
		}
	}
	return strings.Join(segs, "/")
}

func looksLikeID(seg string) bool {
	if seg == "" {
		return false
	}
	allDigits := true
	for _, c := range seg {
		if c < '0' || c > '9' {
			allDigits = false
			break
		}
	}
	if allDigits {
		return true
	}
	hexOnly := len(seg) >= 8
	for _, c := range seg {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') || c == '-') {
			hexOnly = false
			break
		}
	}
	if hexOnly {
		return true
	}
	if strings.Contains(seg, "_") {
		hasDigit := false
		for _, c := range seg {
			if c >= '0' && c <= '9' {
				hasDigit = true
				break
			}
		}
		if hasDigit {
			return true
		}
	}
	return len(seg) >= 16
}

func joinTarget(base *url.URL, path, query string) string {
	u := *base
	bp := strings.TrimSuffix(u.Path, "/")
	if path == "" {
		path = "/"
	}
	if bp != "" {
		u.Path = bp + "/" + strings.TrimPrefix(path, "/")
	} else {
		u.Path = path
	}
	u.RawQuery = query
	return u.String()
}

const maxForwardRequestBody = 64 << 20

var hopHeaders = map[string]bool{
	"connection": true, "proxy-connection": true, "keep-alive": true, "proxy-authenticate": true,
	"proxy-authorization": true, "te": true, "trailer": true, "transfer-encoding": true,
	"upgrade": true, "host": true, "content-length": true, "accept-encoding": true,
}

func (p *Proxy) forward(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxForwardRequestBody))
	_ = r.Body.Close()
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"error": "request_too_large", "message": "request body exceeds 64MB limit"})
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "request_read_failed", "message": err.Error()})
		return
	}
	p.reqCount.Add(1)
	p.mu.Lock()
	p.summary.RequestsForwarded++
	p.mu.Unlock()

	target := joinTarget(p.primaryURL, r.URL.Path, r.URL.RawQuery)
	reqA, err := http.NewRequestWithContext(r.Context(), r.Method, target, bytes.NewReader(body))
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": "bad_request", "message": err.Error()})
		return
	}
	copyRequestHeaders(reqA.Header, r.Header, p.cfg.ExtraHeaders)
	respA, err := p.clientA.Do(reqA)
	if err != nil {
		p.mu.Lock()
		p.summary.MirrorErrors++
		p.mu.Unlock()
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": "primary_error", "message": err.Error()})
		return
	}
	defer respA.Body.Close()
	dst := w.Header()
	for k, vv := range respA.Header {
		lk := strings.ToLower(k)
		if hopHeaders[lk] || lk == "content-length" || lk == "date" {
			continue
		}
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
	w.WriteHeader(respA.StatusCode)
	capture := &limitedCapture{limit: p.cfg.CaptureBodyCap}
	copyErr := error(nil)
	if flusher, ok := w.(http.Flusher); ok && strings.Contains(strings.ToLower(respA.Header.Get("Content-Type")), "text/event-stream") {
		buf := make([]byte, 16*1024)
		for {
			n, rerr := respA.Body.Read(buf)
			if n > 0 {
				_, werr := w.Write(buf[:n])
				_, _ = capture.Write(buf[:n])
				flusher.Flush()
				if werr != nil {
					copyErr = werr
					break
				}
			}
			if rerr == io.EOF {
				break
			}
			if rerr != nil {
				copyErr = rerr
				break
			}
		}
	} else {
		_, copyErr = io.Copy(io.MultiWriter(w, capture), respA.Body)
	}
	durA := float64(time.Since(start).Nanoseconds()) / 1e6
	primary := primaryResult{
		status: respA.StatusCode, headers: model.HeadersFromHTTP(respA.Header),
		body: capture.buf.Bytes(), durationMs: durA, bodyBytes: int(capture.total),
		contentType: respA.Header.Get("Content-Type"), err: copyErr, truncated: capture.truncated,
	}
	if copyErr != nil {
		p.recordSkipped(r, primary, "primary_copy_error")
		return
	}
	if !p.shouldMirror(r.Method) {
		p.mu.Lock()
		p.summary.SkippedUnsafe++
		p.mu.Unlock()
		return
	}
	if !p.sampled() {
		p.mu.Lock()
		p.summary.SkippedSampled++
		p.mu.Unlock()
		return
	}
	job := mirrorJob{
		id: p.mirrorSeq.Add(1), method: r.Method, path: r.URL.Path, query: r.URL.RawQuery,
		template: templateForPath(r.URL.Path), headers: cloneHeader(r.Header), body: append([]byte(nil), body...), primary: primary,
	}
	p.enqueueMirror(job)
}

func (p *Proxy) enqueueMirror(job mirrorJob) {
	p.sendMu.RLock()
	defer p.sendMu.RUnlock()
	if p.closed.Load() {
		return
	}
	select {
	case p.jobs <- job:
		return
	default:
	}
	if p.cfg.DropPolicy == "oldest" {
		select {
		case <-p.jobs:
			p.mu.Lock()
			p.summary.Dropped++
			p.mu.Unlock()
		default:
		}
		select {
		case p.jobs <- job:
			return
		default:
		}
	}
	p.mu.Lock()
	p.summary.Dropped++
	p.mu.Unlock()
}

func (p *Proxy) shouldMirror(method string) bool {
	m := strings.ToUpper(method)
	if m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions {
		return true
	}
	return p.cfg.MirrorWrites
}

func (p *Proxy) sampled() bool {
	if p.cfg.SampleRate >= 1 {
		return true
	}
	x := uint64(p.reqCount.Load())*0x9e3779b97f4a7c15 + 0xbf58476d1ce4e5b9
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	return float64(x%10000)/10000.0 < p.cfg.SampleRate
}

func copyRequestHeaders(dst http.Header, src http.Header, extra model.Headers) {
	for k, vv := range src {
		lk := strings.ToLower(k)
		if hopHeaders[lk] || lk == "accept-encoding" {
			continue
		}
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
	for k, vv := range extra {
		dst.Del(k)
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}

func cloneHeader(h http.Header) http.Header {
	out := make(http.Header, len(h))
	for k, vv := range h {
		out[k] = append([]string(nil), vv...)
	}
	return out
}

type limitedCapture struct {
	buf       bytes.Buffer
	total     int64
	limit     int64
	truncated bool
}

func (c *limitedCapture) Write(b []byte) (int, error) {
	c.total += int64(len(b))
	if c.limit > 0 && int64(c.buf.Len()) < c.limit {
		remain := c.limit - int64(c.buf.Len())
		if int64(len(b)) > remain {
			c.buf.Write(b[:remain])
			c.truncated = true
		} else {
			c.buf.Write(b)
		}
	} else if c.limit > 0 && len(b) > 0 {
		c.truncated = true
	}
	return len(b), nil
}

func (p *Proxy) recordSkipped(r *http.Request, primary primaryResult, reason string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.summary.MirrorErrors++
	p.appendRecordLocked(Record{
		ID: p.mirrorSeq.Add(1), Time: time.Now().UnixMilli(), Method: r.Method, Path: r.URL.Path,
		Template: templateForPath(r.URL.Path), StatusA: primary.status, LatencyAMs: round3(primary.durationMs),
		PrimaryDuration: round3(primary.durationMs), Skipped: reason, Error: reason,
	})
}

func (p *Proxy) worker() {
	defer p.wg.Done()
	for job := range p.jobs {
		p.mu.Lock()
		p.summary.Mirrored++
		p.mu.Unlock()
		p.process(job)
	}
}

func (p *Proxy) process(job mirrorJob) {
	target := joinTarget(p.candidateURL, job.path, job.query)
	ctx, cancel := context.WithTimeout(context.Background(), p.cfg.Timeout)
	defer cancel()
	reqB, err := http.NewRequestWithContext(ctx, job.method, target, bytes.NewReader(job.body))
	if err != nil {
		p.recordMirrorError(job, err.Error())
		return
	}
	copyRequestHeaders(reqB.Header, job.headers, p.cfg.ExtraHeaders)
	startB := time.Now()
	respB, err := p.clientB.Do(reqB)
	durB := float64(time.Since(startB).Nanoseconds()) / 1e6
	if err != nil {
		p.recordMirrorError(job, err.Error())
		return
	}
	bodyB, rerr := io.ReadAll(io.LimitReader(respB.Body, p.cfg.MaxBodyBytes+1))
	_ = respB.Body.Close()
	if rerr != nil {
		p.recordMirrorError(job, rerr.Error())
		return
	}
	truncatedB := int64(len(bodyB)) > p.cfg.MaxBodyBytes
	if truncatedB {
		bodyB = bodyB[:p.cfg.MaxBodyBytes]
	}
	rec := Record{
		ID: job.id, Time: time.Now().UnixMilli(), Method: job.method, Path: job.path, Template: job.template,
		StatusA: job.primary.status, StatusB: respB.StatusCode,
		LatencyAMs: round3(job.primary.durationMs), LatencyBMs: round3(durB),
		LatencyDeltaMs: round3(durB - job.primary.durationMs), BytesA: job.primary.bodyBytes, BytesB: len(bodyB),
		PrimaryDuration: round3(job.primary.durationMs),
	}
	if job.primary.truncated || truncatedB {
		rec.Skipped = "body_too_large"
		p.recordRecord(rec, job.template)
		return
	}
	noise, noiseFields := p.updateNoise(job, respB.StatusCode, model.HeadersFromHTTP(respB.Header), bodyB)
	findings := comparePair(job, respB.StatusCode, model.HeadersFromHTTP(respB.Header), bodyB, noise, p.cfg.Epsilon)
	active, masked := 0, 0
	for i := range findings {
		findings[i].ID = fmt.Sprintf("shadow-%d-%d", job.id, i+1)
		if findings[i].NoiseClassified {
			masked++
		} else {
			active++
		}
	}
	rec.Findings = active
	rec.NoiseMasked = masked
	for _, f := range findings {
		if f.NoiseClassified {
			for _, nf := range noiseFields {
				rec.NoiseFields = append(rec.NoiseFields, nf.Path)
			}
			break
		}
	}
	if active > 0 {
		rec.Findings = active
	}
	p.mu.Lock()
	p.summary.Compared++
	p.summary.Mismatches += boolInt(active > 0)
	p.summary.ActiveFindings += active
	p.summary.NoiseMasked += masked
	for _, f := range findings {
		if !f.NoiseClassified && f.Breaking {
			p.summary.BreakingFindings++
		}
	}
	ep := p.endpointLocked(job.method, job.template)
	ep.Mirrored++
	ep.LastStatusA = job.primary.status
	ep.LastStatusB = respB.StatusCode
	if active > 0 {
		ep.Mismatches++
	}
	if rec.Error != "" {
		ep.Errors++
	}
	p.latencyA[job.template] = appendWindow(p.latencyA[job.template], job.primary.durationMs, p.cfg.LatencyWindow)
	p.latencyB[job.template] = appendWindow(p.latencyB[job.template], durB, p.cfg.LatencyWindow)
	ep.AvgLatencyA = avg(p.latencyA[job.template])
	ep.AvgLatencyB = avg(p.latencyB[job.template])
	ep.AvgDeltaMs = round3(ep.AvgLatencyB - ep.AvgLatencyA)
	p.findings = append(p.findings, findings...)
	if len(p.findings) > 1000 {
		p.findings = append([]Finding(nil), p.findings[len(p.findings)-1000:]...)
	}
	p.appendRecordLocked(rec)
	p.mu.Unlock()
}

func (p *Proxy) recordMirrorError(job mirrorJob, msg string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.summary.MirrorErrors++
	ep := p.endpointLocked(job.method, job.template)
	ep.Errors++
	ep.LastStatusA = job.primary.status
	p.appendRecordLocked(Record{
		ID: job.id, Time: time.Now().UnixMilli(), Method: job.method, Path: job.path, Template: job.template,
		StatusA: job.primary.status, LatencyAMs: round3(job.primary.durationMs), PrimaryDuration: round3(job.primary.durationMs),
		Error: msg, Skipped: "mirror_error",
	})
}

func (p *Proxy) recordRecord(rec Record, template string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.summary.Compared++
	ep := p.endpointLocked(rec.Method, template)
	ep.Mirrored++
	ep.LastStatusA = rec.StatusA
	ep.LastStatusB = rec.StatusB
	p.appendRecordLocked(rec)
}

func (p *Proxy) endpointLocked(method, template string) *EndpointStat {
	key := method + " " + template
	ep := p.endpoints[key]
	if ep == nil {
		ep = &EndpointStat{Method: method, Template: template}
		p.endpoints[key] = ep
	}
	return ep
}

func (p *Proxy) appendRecordLocked(rec Record) {
	p.records = append(p.records, rec)
	if len(p.records) > 500 {
		p.records = append([]Record(nil), p.records[len(p.records)-500:]...)
	}
}

func (p *Proxy) updateNoise(job mirrorJob, status int, headers model.Headers, bodyB []byte) (*infer.NoiseModel, []model.NoiseField) {
	p.noiseMu.Lock()
	defer p.noiseMu.Unlock()
	p.mu.Lock()
	if len(p.samples) < 400 {
		p.samples = append(p.samples, sampleResp{
			method: job.method, template: job.template, path: job.path,
			contentType: job.primary.contentType, status: job.primary.status, headers: job.primary.headers, body: append([]byte(nil), job.primary.body...),
		})
	}
	samples := append([]sampleResp(nil), p.samples...)
	rules := append([]model.NoiseRule(nil), p.cfg.Rules...)
	p.mu.Unlock()
	var exs []*model.Exchange
	bodies := map[int64][]byte{}
	for i, s := range samples {
		ct := s.contentType
		if ct == "" {
			ct = "application/json"
		}
		ex := &model.Exchange{
			ID: int64(i + 1), Method: s.method, Template: s.template, Path: s.path,
			Protocol: model.ProtoHTTP, ResponseContentType: ct, Status: s.status,
			ResponseHeaders: s.headers,
		}
		exs = append(exs, ex)
		bodies[ex.ID] = s.body
	}
	base := infer.ClassifyNoise(exs, bodies, rules)
	nm := base.WithRules(rules)
	fields := append([]model.NoiseField(nil), base.Fields...)
	p.mu.Lock()
	p.noise = &nm
	p.noiseFields = fields
	p.lastNoiseAt = len(samples)
	p.mu.Unlock()
	return &nm, fields
}

func comparePair(job mirrorJob, statusB int, headersB model.Headers, bodyB []byte, noise *infer.NoiseModel, epsilon float64) []Finding {
	now := time.Now().UnixMilli()
	mk := func(cat, path, msg string, a, b any, breaking, noiseFlag bool) Finding {
		return Finding{
			Time: now, Method: job.method, Path: job.path, Template: job.template, Category: cat, FieldPath: path,
			Message: msg, A: a, B: b, Breaking: breaking, NoiseClassified: noiseFlag, StatusA: job.primary.status, StatusB: statusB,
		}
	}
	var out []Finding
	if job.primary.status != statusB {
		out = append(out, mk("STATUS_CHANGE", "status", fmt.Sprintf("status code changed: %d → %d", job.primary.status, statusB), job.primary.status, statusB, true, false))
	}
	// Headers.
	headerMap := map[string][2][]string{}
	for k, vv := range job.primary.headers {
		lk := strings.ToLower(k)
		if hopHeaders[lk] || lk == "content-length" || lk == "date" {
			continue
		}
		cur := headerMap[lk]
		cur[0] = append([]string(nil), vv...)
		headerMap[lk] = cur
	}
	for k, vv := range headersB {
		lk := strings.ToLower(k)
		if hopHeaders[lk] || lk == "content-length" || lk == "date" {
			continue
		}
		cur := headerMap[lk]
		cur[1] = append([]string(nil), vv...)
		headerMap[lk] = cur
	}
	keys := make([]string, 0, len(headerMap))
	for k := range headerMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, lk := range keys {
		hv := headerMap[lk]
		if strings.Join(hv[0], "\n") == strings.Join(hv[1], "\n") {
			continue
		}
		noiseFlag := false
		if r, ok := infer.RuleForPath(jobRules(noise), "header:"+lk); ok {
			noiseFlag = r.Action == model.RuleIgnore
		} else if noise != nil && noise.IsVolatileHeader(lk) {
			noiseFlag = true
		}
		out = append(out, mk("HEADER_CHANGE", "header:"+lk, fmt.Sprintf("header %s changed", lk), hv[0], hv[1], true, noiseFlag))
	}
	// Body.
	ctA := job.primary.contentType
	ctB := headersB.Get("Content-Type")
	trimA := bytes.TrimSpace(job.primary.body)
	trimB := bytes.TrimSpace(bodyB)
	isJSON := (codec.MediaType(ctA) == "application/json" || codec.MediaType(ctB) == "application/json" || bytes.HasPrefix(trimA, []byte("{")) || bytes.HasPrefix(trimA, []byte("["))) &&
		(bytes.HasPrefix(trimA, []byte("{")) || bytes.HasPrefix(trimA, []byte("[")) || len(trimA) == 0) &&
		(bytes.HasPrefix(trimB, []byte("{")) || bytes.HasPrefix(trimB, []byte("[")) || len(trimB) == 0)
	if isJSON {
		valA, okA := diff.DecodeJSONUseNumber(trimA)
		valB, okB := diff.DecodeJSONUseNumber(trimB)
		if okA && okB {
			for _, f := range diff.CompareJSONShadow(valA, valB, "$", noise, epsilon) {
				out = append(out, mk(f.Category, f.Path, f.Message, f.A, f.B, f.Breaking, f.NoiseClassified))
			}
			return out
		}
	}
	if !bytes.Equal(job.primary.body, bodyB) {
		if isBinaryBytes(job.primary.body, ctA) || isBinaryBytes(bodyB, ctB) {
			sa := payloadSummary(job.primary.body)
			sb := payloadSummary(bodyB)
			out = append(out, mk("BINARY_CHANGE", "body", fmt.Sprintf("binary payload differs (A %d bytes, B %d bytes)", len(job.primary.body), len(bodyB)), sa, sb, true, false))
		} else {
			out = append(out, mk("VALUE_CHANGE", "$.body", "response body differs", string(job.primary.body), string(bodyB), true, false))
		}
	}
	return out
}

func jobRules(noise *infer.NoiseModel) []model.NoiseRule {
	if noise == nil {
		return nil
	}
	return noise.Rules
}

func isBinaryBytes(b []byte, ct string) bool {
	if len(b) == 0 {
		return false
	}
	if mt := codec.MediaType(ct); mt != "" && codec.IsBinary(mt) {
		return true
	}
	return !json.Valid(b) && !isTextLike(b)
}

func isTextLike(b []byte) bool {
	if len(b) == 0 {
		return true
	}
	limit := len(b)
	if limit > 4096 {
		limit = 4096
	}
	sample := b[:limit]
	if limit < len(b) {
		for i := 0; i < 3 && len(sample) > 0 && !utf8.Valid(sample); i++ {
			sample = sample[:len(sample)-1]
		}
	}
	if !utf8.Valid(sample) {
		return false
	}
	for _, c := range sample {
		if c == 0 || c == 0x7f || (c < 0x20 && c != '\t' && c != '\n' && c != '\r') {
			return false
		}
	}
	return true
}

func payloadSummary(b []byte) map[string]any {
	sum := sha256.Sum256(b)
	return map[string]any{"size": len(b), "sha256": hex.EncodeToString(sum[:]), "magic": codec.SniffMagic(b)}
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func appendWindow(s []float64, v float64, n int) []float64 {
	s = append(s, v)
	if len(s) > n {
		s = s[len(s)-n:]
	}
	return s
}

func avg(s []float64) float64 {
	if len(s) == 0 {
		return 0
	}
	var sum float64
	for _, v := range s {
		sum += v
	}
	return round3(sum / float64(len(s)))
}

func round3(v float64) float64 {
	return float64(int64(v*1000+0.5)) / 1000
}

// Snapshot returns a consistent copy of current live shadow statistics.
func (p *Proxy) Snapshot() Snapshot {
	p.mu.RLock()
	defer p.mu.RUnlock()
	snap := Snapshot{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339), StartedAt: p.startedAt.UTC().Format(time.RFC3339),
		PrimaryURL: p.cfg.PrimaryURL, CandidateURL: p.cfg.CandidateURL,
		Summary: p.summary, NoiseFields: append([]model.NoiseField(nil), p.noiseFields...),
		Rules:       append([]model.NoiseRule(nil), p.cfg.Rules...),
		MaxInflight: p.cfg.MaxInflight, MaxQueue: p.cfg.QueueSize, DropPolicy: p.cfg.DropPolicy,
	}
	epKeys := make([]string, 0, len(p.endpoints))
	for k := range p.endpoints {
		epKeys = append(epKeys, k)
	}
	sort.Strings(epKeys)
	for _, k := range epKeys {
		snap.Endpoints = append(snap.Endpoints, *p.endpoints[k])
	}
	snap.Findings = append([]Finding(nil), p.findings...)
	snap.Recent = append([]Record(nil), p.records...)
	if len(snap.Recent) > 100 {
		snap.Recent = snap.Recent[len(snap.Recent)-100:]
	}
	return snap
}

func (p *Proxy) HasActiveFindings() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.summary.ActiveFindings > 0
}

func (p *Proxy) WriteReports() error {
	snap := p.Snapshot()
	if p.cfg.JSONPath != "" {
		if err := os.MkdirAll(filepath.Dir(p.cfg.JSONPath), 0o755); err != nil {
			return err
		}
		b, err := json.MarshalIndent(snap, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(p.cfg.JSONPath, b, 0o644); err != nil {
			return err
		}
	}
	if p.cfg.ReportPath != "" {
		if err := os.MkdirAll(filepath.Dir(p.cfg.ReportPath), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p.cfg.ReportPath, []byte(RenderReport(snap)), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func RenderReport(snap Snapshot) string {
	var b strings.Builder
	b.WriteString("# WireTwin Live Shadow Diff Report\n\n")
	fmt.Fprintf(&b, "- Generated: %s\n- Started: %s\n- Primary: `%s`\n- Candidate: `%s`\n\n", snap.GeneratedAt, snap.StartedAt, snap.PrimaryURL, snap.CandidateURL)
	b.WriteString("## Summary\n\n| Metric | Value |\n| :--- | ---: |\n")
	fmt.Fprintf(&b, "| Requests forwarded | %d |\n| Mirrored | %d |\n| Compared | %d |\n", snap.Summary.RequestsForwarded, snap.Summary.Mirrored, snap.Summary.Compared)
	fmt.Fprintf(&b, "| Skipped unsafe methods | %d |\n| Skipped by sampling | %d |\n| Queue dropped | %d |\n| Mirror errors | %d |\n| Drop policy | %s |\n", snap.Summary.SkippedUnsafe, snap.Summary.SkippedSampled, snap.Summary.Dropped, snap.Summary.MirrorErrors, snap.DropPolicy)
	fmt.Fprintf(&b, "| Active findings | **%d** |\n| Breaking findings | %d |\n| Noise-masked differences | %d |\n| Mirror writes enabled | %v |\n\n", snap.Summary.ActiveFindings, snap.Summary.BreakingFindings, snap.Summary.NoiseMasked, snap.Summary.MirrorWrites)
	if len(snap.Endpoints) > 0 {
		b.WriteString("## Endpoints\n\n| Method | Template | Mirrored | Mismatches | Errors | Avg A (ms) | Avg B (ms) | Avg Δ (ms) |\n| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: |\n")
		for _, ep := range snap.Endpoints {
			fmt.Fprintf(&b, "| %s | `%s` | %d | %d | %d | %.3f | %.3f | %+.3f |\n", ep.Method, ep.Template, ep.Mirrored, ep.Mismatches, ep.Errors, ep.AvgLatencyA, ep.AvgLatencyB, ep.AvgDeltaMs)
		}
		b.WriteString("\n")
	}
	b.WriteString("## Findings\n\n")
	if len(snap.Findings) == 0 {
		b.WriteString("No differences observed.\n\n")
	} else {
		b.WriteString("| Time | Method | Path | Category | Field | Message | Noise | A | B |\n| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |\n")
		for _, f := range snap.Findings {
			noise := "no"
			if f.NoiseClassified {
				noise = "masked"
			}
			fmt.Fprintf(&b, "| %s | %s | `%s` | %s | `%s` | %s | %s | `%s` | `%s` |\n",
				time.UnixMilli(f.Time).UTC().Format(time.RFC3339), f.Method, f.Path, f.Category, f.FieldPath,
				strings.ReplaceAll(f.Message, "|", "\\|"), noise, compactJSON(f.A), compactJSON(f.B))
		}
		b.WriteString("\n")
	}
	if len(snap.Recent) > 0 {
		b.WriteString("## Recent Mirrored Requests\n\n| Time | Method | Path | Status A → B | Latency A → B (ms) | Findings |\n| :--- | :--- | :--- | :--- | :--- | ---: |\n")
		start := len(snap.Recent) - 20
		if start < 0 {
			start = 0
		}
		for _, r := range snap.Recent[start:] {
			fmt.Fprintf(&b, "| %s | %s | `%s` | %d → %d | %.3f → %.3f | %d |\n", time.UnixMilli(r.Time).UTC().Format(time.RFC3339), r.Method, r.Path, r.StatusA, r.StatusB, r.LatencyAMs, r.LatencyBMs, r.Findings)
		}
		b.WriteString("\n")
	}
	b.WriteString("---\n_Generated by WireTwin Live Shadow Diff_\n")
	return b.String()
}

func compactJSON(v any) string {
	if v == nil {
		return ""
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	s := string(b)
	if len(s) > 160 {
		s = s[:160] + "..."
	}
	return strings.ReplaceAll(s, "|", "\\|")
}
