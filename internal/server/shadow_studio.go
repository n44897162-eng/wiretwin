package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/netguard"
	"github.com/n44897162-eng/wiretwin/internal/shadow"
)

type shadowState struct {
	Running      bool             `json:"running"`
	URL          string           `json:"url,omitempty"`
	Listen       string           `json:"listen,omitempty"`
	PrimaryURL   string           `json:"primary_url,omitempty"`
	CandidateURL string           `json:"candidate_url,omitempty"`
	MirrorWrites bool             `json:"mirror_writes"`
	SampleRate   float64          `json:"sample_rate"`
	MaxInflight  int              `json:"max_inflight"`
	MaxQueue     int              `json:"max_queue"`
	DropPolicy   string           `json:"drop_policy,omitempty"`
	StartedAt    int64            `json:"started_at,omitempty"`
	Error        string           `json:"error,omitempty"`
	LastSnapshot *shadow.Snapshot `json:"snapshot,omitempty"`

	proxy *shadow.Proxy
	srv   *http.Server
	ln    net.Listener
}

func (s *Studio) shadowStatusPayloadLocked() map[string]any {
	out := map[string]any{
		"running":       false,
		"mirror_writes": false,
		"sample_rate":   1.0,
		"max_inflight":  4,
		"max_queue":     512,
		"drop_policy":   "newest",
	}
	if s.shadow == nil {
		return out
	}
	st := s.shadow
	out["running"] = st.Running
	out["url"] = st.URL
	out["listen"] = st.Listen
	out["primary_url"] = st.PrimaryURL
	out["candidate_url"] = st.CandidateURL
	out["mirror_writes"] = st.MirrorWrites
	out["sample_rate"] = st.SampleRate
	out["max_inflight"] = st.MaxInflight
	out["max_queue"] = st.MaxQueue
	out["drop_policy"] = st.DropPolicy
	out["started_at"] = st.StartedAt
	if st.Error != "" {
		out["error"] = st.Error
	}
	if st.Running && st.proxy != nil {
		snap := st.proxy.Snapshot()
		out["snapshot"] = snap
	} else if st.LastSnapshot != nil {
		out["snapshot"] = st.LastSnapshot
	}
	return out
}

func (s *Studio) handleShadowStatus(w http.ResponseWriter, r *http.Request) {
	s.shadowMu.Lock()
	payload := s.shadowStatusPayloadLocked()
	s.shadowMu.Unlock()
	writeJSON(w, http.StatusOK, payload)
}

func (s *Studio) handleShadowStart(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PrimaryURL   string   `json:"primary_url"`
		CandidateURL string   `json:"candidate_url"`
		Listen       string   `json:"listen"`
		MirrorWrites bool     `json:"mirror_writes"`
		SampleRate   *float64 `json:"sample_rate"`
		MaxInflight  *int     `json:"max_inflight"`
		MaxQueue     *int     `json:"max_queue"`
		DropPolicy   string   `json:"drop_policy"`
		TimeoutMs    *int     `json:"timeout_ms"`
	}
	if err := decodeJSONRequest(r, 1<<20, &body); err != nil {
		writeBodyError(w, err, "invalid json body")
		return
	}
	body.PrimaryURL = strings.TrimSpace(body.PrimaryURL)
	body.CandidateURL = strings.TrimSpace(body.CandidateURL)
	if body.PrimaryURL == "" || body.CandidateURL == "" {
		writeErr(w, http.StatusBadRequest, "primary_url and candidate_url are required")
		return
	}
	listen := strings.TrimSpace(body.Listen)
	if listen == "" {
		listen = "127.0.0.1:0"
	}
	if !netguard.IsLoopbackListen(listen) {
		writeErr(w, http.StatusBadRequest, "Studio shadow proxy only listens on loopback (127.0.0.1, localhost or ::1); use `wiretwin shadow --listen <addr> --auth-token <token>` for remote traffic")
		return
	}
	sampleRate := 1.0
	if body.SampleRate != nil {
		if *body.SampleRate <= 0 || *body.SampleRate > 1 {
			writeErr(w, http.StatusBadRequest, "sample_rate must be in (0, 1]")
			return
		}
		sampleRate = *body.SampleRate
	}
	maxInflight := 4
	if body.MaxInflight != nil {
		if *body.MaxInflight < 1 || *body.MaxInflight > 64 {
			writeErr(w, http.StatusBadRequest, "max_inflight must be between 1 and 64")
			return
		}
		maxInflight = *body.MaxInflight
	}
	maxQueue := 512
	if body.MaxQueue != nil {
		if *body.MaxQueue < 1 || *body.MaxQueue > 4096 {
			writeErr(w, http.StatusBadRequest, "max_queue must be between 1 and 4096")
			return
		}
		maxQueue = *body.MaxQueue
	}
	dropPolicy := strings.ToLower(strings.TrimSpace(body.DropPolicy))
	if dropPolicy == "" {
		dropPolicy = "newest"
	}
	if dropPolicy != "newest" && dropPolicy != "oldest" {
		writeErr(w, http.StatusBadRequest, "drop_policy must be newest or oldest")
		return
	}
	timeout := 10 * time.Second
	if body.TimeoutMs != nil {
		if *body.TimeoutMs < 100 || *body.TimeoutMs > 120000 {
			writeErr(w, http.StatusBadRequest, "timeout_ms must be between 100 and 120000")
			return
		}
		timeout = time.Duration(*body.TimeoutMs) * time.Millisecond
	}

	// Copy current noise rules before acquiring shadowMu (keeps lock order independent).
	s.rulesMu.RLock()
	rules := append([]model.NoiseRule(nil), s.rules...)
	s.rulesMu.RUnlock()

	s.shadowMu.Lock()
	if s.shadow != nil && s.shadow.Running {
		s.shadowMu.Unlock()
		writeErr(w, http.StatusConflict, "live shadow proxy is already running")
		return
	}
	p, err := shadow.New(shadow.Config{
		PrimaryURL:   body.PrimaryURL,
		CandidateURL: body.CandidateURL,
		MirrorWrites: body.MirrorWrites,
		SampleRate:   sampleRate,
		Timeout:      timeout,
		MaxInflight:  maxInflight,
		MaxQueue:     maxQueue,
		DropPolicy:   dropPolicy,
		Rules:        rules,
	})
	if err != nil {
		s.shadowMu.Unlock()
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	ln, err := net.Listen("tcp", listen)
	if err != nil {
		p.Close()
		s.shadowMu.Unlock()
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("listen %s: %v", listen, err))
		return
	}
	hs := &http.Server{Handler: p.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.log("error", "shadow", "shadow server error: "+err.Error())
		}
	}()
	urlStr := "http://" + ln.Addr().String()
	s.shadow = &shadowState{
		Running:      true,
		URL:          urlStr,
		Listen:       ln.Addr().String(),
		PrimaryURL:   body.PrimaryURL,
		CandidateURL: body.CandidateURL,
		MirrorWrites: body.MirrorWrites,
		SampleRate:   sampleRate,
		MaxInflight:  maxInflight,
		MaxQueue:     maxQueue,
		DropPolicy:   dropPolicy,
		StartedAt:    time.Now().UnixMilli(),
		proxy:        p,
		srv:          hs,
		ln:           ln,
	}
	payload := s.shadowStatusPayloadLocked()
	s.shadowMu.Unlock()
	s.log("info", "shadow", fmt.Sprintf("live shadow started on %s (%s -> %s)", urlStr, body.PrimaryURL, body.CandidateURL))
	writeJSON(w, http.StatusOK, payload)
}

func (s *Studio) stopShadow() (bool, *shadow.Snapshot) {
	s.shadowMu.Lock()
	st := s.shadow
	if st == nil || !st.Running {
		var snap *shadow.Snapshot
		if st != nil {
			snap = st.LastSnapshot
		}
		s.shadowMu.Unlock()
		return false, snap
	}
	st.Running = false
	srv := st.srv
	p := st.proxy
	st.srv = nil
	st.ln = nil
	st.proxy = nil
	s.shadowMu.Unlock()

	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := srv.Shutdown(ctx); err != nil {
			_ = srv.Close()
		}
		cancel()
	}
	var finalSnap *shadow.Snapshot
	if p != nil {
		p.Close()
		snap := p.Snapshot()
		finalSnap = &snap
	}
	s.shadowMu.Lock()
	if s.shadow == st {
		st.LastSnapshot = finalSnap
	}
	s.shadowMu.Unlock()
	return true, finalSnap
}

func (s *Studio) handleShadowStop(w http.ResponseWriter, r *http.Request) {
	stopped, _ := s.stopShadow()
	s.shadowMu.Lock()
	payload := s.shadowStatusPayloadLocked()
	s.shadowMu.Unlock()
	payload["stopped"] = stopped
	if stopped {
		s.log("info", "shadow", "live shadow proxy stopped")
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *Studio) handleShadowReport(w http.ResponseWriter, r *http.Request) {
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" {
		format = "md"
	}
	s.shadowMu.Lock()
	var snap *shadow.Snapshot
	if s.shadow != nil {
		if s.shadow.Running && s.shadow.proxy != nil {
			cp := s.shadow.proxy.Snapshot()
			snap = &cp
		} else if s.shadow.LastSnapshot != nil {
			cp := *s.shadow.LastSnapshot
			snap = &cp
		}
	}
	s.shadowMu.Unlock()
	if snap == nil {
		writeErr(w, http.StatusNotFound, "no shadow snapshot available (start a shadow run first)")
		return
	}
	switch format {
	case "md", "markdown":
		md := shadow.RenderReport(*snap)
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="wiretwin-shadow-report.md"`)
		_, _ = w.Write([]byte(md))
	case "json":
		b, err := json.MarshalIndent(snap, "", "  ")
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="wiretwin-shadow-report.json"`)
		_, _ = w.Write(b)
	default:
		writeErr(w, http.StatusBadRequest, "format must be md or json")
	}
}
