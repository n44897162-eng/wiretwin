package server

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/infer"
	"github.com/n44897162-eng/wiretwin/internal/llm"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/replay"
	"github.com/n44897162-eng/wiretwin/internal/sessionops"
	"github.com/n44897162-eng/wiretwin/internal/storage"
	"github.com/n44897162-eng/wiretwin/internal/trend"
)

type trendState struct {
	store *trend.Store
	db    string
}

func openTrend(dbPath string) (*trendState, error) {
	dbPath = strings.TrimSpace(dbPath)
	if dbPath == "" {
		return nil, nil
	}
	st, err := trend.Open(dbPath)
	if err != nil {
		return nil, err
	}
	return &trendState{store: st, db: dbPath}, nil
}

func closeTrend(t *trendState) {
	if t != nil && t.store != nil {
		_ = t.store.Close()
	}
}

func (s *Studio) recordTrendRun(res *diff.Result) {
	if s == nil || s.trend == nil || s.trend.store == nil || res == nil {
		return
	}
	b, err := diff.RenderJSON(res)
	if err != nil {
		return
	}
	run, err := trend.RunFromDiffJSON(b)
	if err != nil {
		s.log("warn", "trend", "encode trend run failed: "+err.Error())
		return
	}
	rec, err := s.trend.store.Record(run)
	if err != nil {
		s.log("warn", "trend", "record trend run failed: "+err.Error())
		return
	}
	s.log("info", "trend", fmt.Sprintf("recorded baseline run #%d (health %d, regressions %d)", rec.ID, rec.HealthScore, rec.Regressions))
}

func (s *Studio) handleTrends(w http.ResponseWriter, r *http.Request) {
	window := 5
	if raw := strings.TrimSpace(r.URL.Query().Get("window")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			writeErr(w, http.StatusBadRequest, "window must be a positive integer")
			return
		}
		window = n
	}
	if s.trend == nil || s.trend.store == nil {
		chk := trend.Check(nil, window)
		chk.Message = "trend db not configured (launch Studio with --trend-db history.wtdb)"
		writeJSON(w, http.StatusOK, map[string]any{
			"enabled": false, "db": s.trendDB, "runs": []trend.Run{}, "check": chk,
		})
		return
	}
	runs, err := s.trend.store.History(200)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "read trend history: "+err.Error())
		return
	}
	if runs == nil {
		runs = []trend.Run{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"enabled": true, "db": s.trend.db, "runs": runs, "check": trend.Check(runs, window),
	})
}

func (s *Studio) llmDetail(ex *model.Exchange) map[string]any {
	if ex == nil {
		return nil
	}
	body, err := infer.DecodeExchangeBody(s.store, ex, false)
	if err != nil || len(body) == 0 {
		return nil
	}
	parsed := llm.ParseResponse(body, ex.ResponseContentType, ex.Path, ex.Protocol == model.ProtoSSE,
		float64(ex.DurationNs)/1e6, float64(ex.TTFTNs)/1e6)
	if !parsed.Detected {
		return nil
	}
	reqBody, _ := infer.DecodeExchangeBody(s.store, ex, true)
	llm.Enrich(&parsed, reqBody, s.llmPricing)
	raw, _ := json.Marshal(parsed)
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	out["detected"] = true
	out["output_tokens"] = parsed.OutputTokens()
	return out
}

func (s *Studio) handleReplaySend(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ExchangeID int64             `json:"exchange_id"`
		Method     string            `json:"method"`
		Path       string            `json:"path"`
		Query      string            `json:"query"`
		Body       string            `json:"body"`
		Headers    map[string]string `json:"headers"`
		Target     string            `json:"target"`
	}
	if err := decodeJSONRequest(r, 8<<20, &req); err != nil {
		writeBodyError(w, err, "invalid json body")
		return
	}
	if req.ExchangeID <= 0 {
		writeErr(w, http.StatusBadRequest, "exchange_id is required")
		return
	}
	ex, err := s.store.GetExchange(req.ExchangeID)
	if err != nil || ex.SessionID != s.sessionID {
		writeErr(w, http.StatusNotFound, "exchange not found")
		return
	}
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = ex.Method
	}
	path := strings.TrimSpace(req.Path)
	if path == "" {
		path = ex.Path
	}
	query := strings.TrimSpace(req.Query)
	if query == "" {
		query = ex.Query
	}
	base := strings.TrimSpace(req.Target)
	if base == "" {
		s.diffMu.RLock()
		base = s.targetA
		s.diffMu.RUnlock()
	}
	if base == "" {
		if rp := s.replayInfo(); rp != nil {
			if u, _ := rp["url"].(string); u != "" {
				base = u
			}
		}
	}
	if base == "" {
		writeErr(w, http.StatusBadRequest, "no replay target configured (set --target-a or start embedded replay)")
		return
	}
	var reqURL string
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		reqURL = path
	} else {
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		reqURL = strings.TrimRight(base, "/") + path
	}
	if query != "" {
		if strings.Contains(reqURL, "?") {
			reqURL += "&" + query
		} else {
			reqURL += "?" + query
		}
	}
	if _, perr := url.ParseRequestURI(reqURL); perr != nil {
		writeErr(w, http.StatusBadRequest, "invalid request URL: "+perr.Error())
		return
	}
	hdrs := http.Header{}
	if req.Headers == nil {
		for k, vv := range ex.RequestHeaders {
			if len(vv) > 0 {
				hdrs.Set(k, vv[0])
			}
		}
	} else {
		for k, v := range req.Headers {
			if strings.TrimSpace(k) != "" {
				hdrs.Set(k, v)
			}
		}
	}
	for _, h := range []string{"Connection", "Proxy-Connection", "Keep-Alive", "Transfer-Encoding", "Content-Length", "Host", "Accept-Encoding"} {
		hdrs.Del(h)
	}
	if hdrs.Get("Content-Type") == "" && ex.RequestContentType != "" {
		hdrs.Set("Content-Type", ex.RequestContentType)
	}
	httpReq, err := http.NewRequestWithContext(r.Context(), method, reqURL, strings.NewReader(req.Body))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "build request: "+err.Error())
		return
	}
	httpReq.Header = hdrs
	client := &http.Client{
		Timeout: 20 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	started := time.Now()
	resp, err := client.Do(httpReq)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "replay request failed: "+err.Error())
		return
	}
	liveBody, err := io.ReadAll(io.LimitReader(resp.Body, (8<<20)+1))
	resp.Body.Close()
	if err != nil {
		writeErr(w, http.StatusBadGateway, "read replay response: "+err.Error())
		return
	}
	if len(liveBody) > 8<<20 {
		writeErr(w, http.StatusBadGateway, "replay response body exceeds 8MB limit")
		return
	}
	durationMs := float64(time.Since(started).Microseconds()) / 1000

	recBody, _ := infer.DecodeExchangeBody(s.store, ex, false)
	recMap, recJSON := diff.DecodeJSONUseNumber(bytes.TrimSpace(recBody))
	liveMap, liveJSON := diff.DecodeJSONUseNumber(bytes.TrimSpace(liveBody))
	var findings []diff.Finding
	if resp.StatusCode != ex.Status {
		findings = append(findings, diff.Finding{
			ID: "replay_status", ExchangeID: ex.ID, ExchangeSeq: ex.Seq, Method: method, RequestPath: path, Protocol: ex.Protocol,
			Category: diff.CatStatusChange, Badge: "[STATUS CHANGE]", Path: "status", Message: fmt.Sprintf("status code changed: %d → %d", ex.Status, resp.StatusCode),
			A: ex.Status, B: resp.StatusCode, Breaking: true, Severity: "high", Source: "replay",
		})
	}
	if recJSON && liveJSON {
		findings = append(findings, diff.CompareJSONShadow(recMap, liveMap, "$", nil, 1e-9)...)
	} else if !bytes.Equal(bytes.TrimSpace(recBody), bytes.TrimSpace(liveBody)) {
		findings = append(findings, diff.Finding{
			ID: "replay_body", ExchangeID: ex.ID, ExchangeSeq: ex.Seq, Method: method, RequestPath: path, Protocol: ex.Protocol,
			Category: diff.CatValueChange, Badge: "[VALUE CHANGE]", Path: "$.body", Message: "response body differs from recorded exchange",
			A: string(recBody), B: string(liveBody), Breaking: true, Severity: "medium", Source: "replay",
		})
	}
	if findings == nil {
		findings = []diff.Finding{}
	}
	liveHdr := map[string][]string{}
	for k, vv := range resp.Header {
		liveHdr[k] = append([]string(nil), vv...)
	}
	liveView := map[string]any{"status": resp.StatusCode, "headers": liveHdr, "size": len(liveBody), "duration_ms": durationMs}
	if utf8.Valid(liveBody) {
		liveView["body"] = string(liveBody)
	} else {
		liveView["body_base64"] = base64.StdEncoding.EncodeToString(liveBody)
	}
	recView := map[string]any{"status": ex.Status, "headers": ex.ResponseHeaders, "size": len(recBody)}
	if utf8.Valid(recBody) {
		recView["body"] = string(recBody)
	} else {
		recView["body_base64"] = base64.StdEncoding.EncodeToString(recBody)
	}
	out := map[string]any{
		"exchange_id": ex.ID, "target": reqURL,
		"request":  map[string]any{"method": method, "url": reqURL, "headers": hdrs, "body": req.Body},
		"recorded": recView, "live": liveView, "findings": findings,
	}
	if recJSON || liveJSON {
		out["side_by_side"] = map[string]any{"a": recMap, "b": liveMap, "a_json": recJSON, "b_json": liveJSON}
	}
	s.log("info", "replay", fmt.Sprintf("edited replay #%d %s %s → %d (%d findings, %.1fms)", ex.Seq, method, path, resp.StatusCode, len(findings), durationMs))
	writeJSON(w, http.StatusOK, out)
}

func (s *Studio) handleExportRepro(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs        []int64 `json:"ids"`
		WithCausal *bool   `json:"with_causal"`
		Name       string  `json:"name"`
	}
	if err := decodeJSONRequest(r, 1<<20, &req); err != nil {
		writeBodyError(w, err, "invalid json body")
		return
	}
	if len(req.IDs) == 0 {
		writeErr(w, http.StatusBadRequest, "select at least one exchange id")
		return
	}
	withCausal := true
	if req.WithCausal != nil {
		withCausal = *req.WithCausal
	}
	tmpDir, err := os.MkdirTemp("", "wiretwin-repro-*")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer os.RemoveAll(tmpDir)
	wtPath := filepath.Join(tmpDir, "repro.wt")
	tmpStore, err := storage.Open(wtPath)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	name := req.Name
	if name == "" {
		name = "minimal-repro"
	}
	_, analysis, count, serr := sessionops.Slice(s.store, s.sessionID, tmpStore, sessionops.SliceOptions{
		IDs: req.IDs, WithCausal: withCausal, Name: name,
	})
	_ = tmpStore.Checkpoint()
	_ = tmpStore.Close()
	if serr != nil {
		writeErr(w, http.StatusInternalServerError, "slice repro: "+serr.Error())
		return
	}
	wtBytes, err := os.ReadFile(wtPath)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	allEx, _ := s.store.ListExchanges(s.sessionID)
	tm := s.templateMap()
	selectedIDs := map[int64]bool{}
	causalEdges := 0
	if analysis != nil {
		causalEdges = len(analysis.Edges)
		for _, ep := range analysis.Endpoints {
			for _, id := range ep.ExchangeIDs {
				selectedIDs[id] = true
			}
		}
	}
	if len(selectedIDs) == 0 {
		for _, id := range req.IDs {
			selectedIDs[id] = true
		}
	}
	var manifestEx []map[string]any
	var lines []string
	for _, ex := range allEx {
		if !selectedIDs[ex.ID] {
			continue
		}
		tmpl := tm[ex.ID]
		if tmpl == "" {
			tmpl = ex.Path
		}
		manifestEx = append(manifestEx, map[string]any{
			"id": ex.ID, "seq": ex.Seq, "method": ex.Method, "path": ex.Path, "template": tmpl,
			"protocol": ex.Protocol, "status": ex.Status, "duration_ms": float64(ex.DurationNs) / 1e6,
		})
		lines = append(lines, fmt.Sprintf("- #%d `%s %s` → %d (%s, %.1f ms)", ex.Seq, ex.Method, ex.Path, ex.Status, ex.Protocol, float64(ex.DurationNs)/1e6))
	}
	manifest := map[string]any{
		"generated_at": time.Now().UTC().Format(time.RFC3339), "session_id": s.sessionID, "session_name": s.session.Name,
		"source_exchange_ids": req.IDs, "with_causal": withCausal, "exchange_count": count,
		"causal_edges": causalEdges, "exchanges": manifestEx,
	}
	mb, _ := json.MarshalIndent(manifest, "", "  ")
	readme := fmt.Sprintf("# WireTwin minimal reproduction bundle\n\n- Session: %s (`%s`)\n- Selected exchanges: %d\n- Causal closure: %v\n- Causal edges: %d\n- Generated: %s\n\n## Exchanges\n\n%s\n\n## Reproduce\n\n```bash\nwiretwin analyze repro.wt --json\nwiretwin replay repro.wt --listen 127.0.0.1:8081\nwiretwin diff repro.wt --target-a http://127.0.0.1:8081 --target-b http://127.0.0.1:8082 --report diff.md\n```\n\nOpen `repro.wt` in WireTwin Studio (`wiretwin ui repro.wt`) to inspect the full trace.\n",
		s.session.Name, s.session.ID, count, withCausal, causalEdges, time.Now().UTC().Format(time.RFC3339), strings.Join(lines, "\n"))
	filtered := make([]diff.Finding, 0)
	if res := s.diffResult(); res != nil {
		for _, f := range res.Findings {
			if selectedIDs[f.ExchangeID] {
				filtered = append(filtered, f)
			}
		}
	}
	findingsJSON, _ := json.MarshalIndent(filtered, "", "  ")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name string, data []byte) {
		fw, err := zw.Create(name)
		if err == nil {
			_, _ = fw.Write(data)
		}
	}
	add("repro.wt", wtBytes)
	add("README.md", []byte(readme))
	add("manifest.json", mb)
	add("findings.json", findingsJSON)
	_ = zw.Close()
	s.log("info", "export", fmt.Sprintf("exported minimal repro bundle (%d exchanges, causal=%v)", count, withCausal))
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="wiretwin-repro-%s.zip"`, sanitizeFileStem(s.session.Name)))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}

func (s *Studio) diffResult() *diff.Result {
	s.diffMu.RLock()
	defer s.diffMu.RUnlock()
	return cloneDiffResult(s.diffRes)
}

func cloneDiffResult(res *diff.Result) *diff.Result {
	if res == nil {
		return nil
	}
	out := *res
	out.Comparisons = make([]diff.Comparison, len(res.Comparisons))
	for i, c := range res.Comparisons {
		cp := c
		cp.SamplesDurationA = append([]float64(nil), c.SamplesDurationA...)
		cp.SamplesDurationB = append([]float64(nil), c.SamplesDurationB...)
		cp.SamplesTTFTA = append([]float64(nil), c.SamplesTTFTA...)
		cp.SamplesTTFTB = append([]float64(nil), c.SamplesTTFTB...)
		cp.NoisePaths = append([]string(nil), c.NoisePaths...)
		cp.Findings = append([]diff.Finding(nil), c.Findings...)
		out.Comparisons[i] = cp
	}
	out.AllFindings = append([]diff.Finding(nil), res.AllFindings...)
	out.Findings = append([]diff.Finding(nil), res.Findings...)
	out.Masked = append([]diff.Finding(nil), res.Masked...)
	out.Latency = append([]diff.LatencyStat(nil), res.Latency...)
	out.NoiseFields = append([]model.NoiseField(nil), res.NoiseFields...)
	out.NoiseHeaders = append([]string(nil), res.NoiseHeaders...)
	out.Rules = append([]model.NoiseRule(nil), res.Rules...)
	out.Notes = append([]string(nil), res.Notes...)
	return &out
}

func previewSnippet(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 512 {
		s = s[:512]
	}
	return s
}

func (s *Studio) handleMocksExport(w http.ResponseWriter, r *http.Request) {
	s.mocksMu.RLock()
	mocks := append([]model.MockRule(nil), s.mocks...)
	s.mocksMu.RUnlock()
	yamlBytes, err := replayMocksYAML(mocks)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename=".wiretwin-mocks.yaml"`)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(yamlBytes)
}

func replayMocksYAML(mocks []model.MockRule) ([]byte, error) {
	return replay.MocksYAML(mocks)
}

func (s *Studio) handleImportWT(w http.ResponseWriter, r *http.Request) {
	s.importMu.Lock()
	defer s.importMu.Unlock()
	if s.recordingActive() {
		writeErr(w, http.StatusConflict, errRecordingActive.Error())
		return
	}
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	if !strings.HasPrefix(ct, "multipart/form-data") {
		writeErr(w, http.StatusBadRequest, "multipart field 'file' is required")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxWTUploadBytes+uploadOverheadBytes)
	if err := r.ParseMultipartForm(multipartMemoryBytes); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeErr(w, http.StatusRequestEntityTooLarge, ".wt upload exceeds 256MB limit")
			return
		}
		writeErr(w, http.StatusBadRequest, "invalid multipart upload: "+err.Error())
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, hdr, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "multipart field 'file' is required")
		return
	}
	defer file.Close()
	if !strings.EqualFold(filepath.Ext(hdr.Filename), ".wt") {
		writeErr(w, http.StatusBadRequest, "only .wt session files can be uploaded")
		return
	}
	baseDir := filepath.Dir(s.sessionPathSnapshot())
	if baseDir == "" || baseDir == "." {
		baseDir, _ = os.Getwd()
	}
	name := strings.TrimSuffix(filepath.Base(hdr.Filename), filepath.Ext(hdr.Filename))
	outPath := filepath.Join(baseDir, sanitizeFileStem(name)+".wt")
	if _, err := os.Stat(outPath); err == nil {
		outPath = filepath.Join(baseDir, fmt.Sprintf("%s-%d.wt", sanitizeFileStem(name), time.Now().UnixMilli()))
	}
	tmpPath := outPath + ".upload"
	f, err := os.Create(tmpPath)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if _, err := copyLimited(f, file, maxWTUploadBytes); err != nil {
		f.Close()
		removeSessionFiles(tmpPath)
		if errors.Is(err, errUploadTooLarge) {
			writeErr(w, http.StatusRequestEntityTooLarge, ".wt upload exceeds 256MB limit")
			return
		}
		writeErr(w, http.StatusBadRequest, "read upload: "+err.Error())
		return
	}
	_ = f.Close()
	check, err := storage.Open(tmpPath)
	if err != nil {
		removeSessionFiles(tmpPath)
		writeErr(w, http.StatusBadRequest, "invalid .wt session: "+err.Error())
		return
	}
	_, serr := check.LatestSession()
	_ = check.Close()
	if serr != nil {
		removeSessionFiles(tmpPath)
		writeErr(w, http.StatusBadRequest, "invalid .wt session: "+serr.Error())
		return
	}
	if err := os.Rename(tmpPath, outPath); err != nil {
		removeSessionFiles(tmpPath)
		writeErr(w, http.StatusInternalServerError, "save upload: "+err.Error())
		return
	}
	removeSessionFiles(tmpPath)
	opened, oerr := s.switchSession(outPath)
	if oerr != nil {
		removeSessionFiles(outPath)
		status := http.StatusInternalServerError
		if errors.Is(oerr, errRecordingActive) {
			status = http.StatusConflict
		}
		writeErr(w, status, oerr.Error())
		return
	}
	s.log("info", "import", fmt.Sprintf("uploaded .wt session %q to %s", name, outPath))
	writeJSON(w, http.StatusOK, map[string]any{"status": "imported", "session": opened, "session_path": outPath, "replay": s.replayInfo()})
}
