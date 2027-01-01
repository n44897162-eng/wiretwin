package server

import (
	"context"
	"crypto/rand"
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
	"time"

	"github.com/n44897162-eng/wiretwin/internal/chaos"
	"github.com/n44897162-eng/wiretwin/internal/grpcproto"
	"github.com/n44897162-eng/wiretwin/internal/infer"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/netguard"
	"github.com/n44897162-eng/wiretwin/internal/proxy"
	"github.com/n44897162-eng/wiretwin/internal/redact"
	"github.com/n44897162-eng/wiretwin/internal/replay"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

type recordState struct {
	Running   bool           `json:"running"`
	URL       string         `json:"url,omitempty"`
	Listen    string         `json:"listen,omitempty"`
	SessionID string         `json:"session_id,omitempty"`
	Path      string         `json:"path,omitempty"`
	Name      string         `json:"name,omitempty"`
	Upstream  string         `json:"upstream,omitempty"`
	StartedAt int64          `json:"started_at,omitempty"`
	Error     string         `json:"error,omitempty"`
	Stats     map[string]any `json:"stats,omitempty"`

	rec   *proxy.Recorder
	srv   *http.Server
	ln    net.Listener
	store *storage.Store
}

type sessionEntry struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	UpdatedAt int64  `json:"updated_at"`
	Current   bool   `json:"current"`
}

const (
	maxHARUploadBytes    int64 = 64 << 20
	maxWTUploadBytes     int64 = 256 << 20
	uploadOverheadBytes  int64 = 1 << 20
	multipartMemoryBytes int64 = 8 << 20
)

var (
	errRecordingActive    = errors.New("stop the active recording before switching sessions")
	errSessionOutsideDirs = errors.New("session path is outside configured session directories")
	errUploadTooLarge     = errors.New("upload exceeds size limit")
)

func copyLimited(dst io.Writer, src io.Reader, limit int64) (int64, error) {
	n, err := io.Copy(dst, io.LimitReader(src, limit+1))
	if err != nil {
		return n, err
	}
	if n > limit {
		return n, errUploadTooLarge
	}
	return n, nil
}

func removeSessionFiles(path string) {
	for _, p := range []string{path, path + "-wal", path + "-shm"} {
		_ = os.Remove(p)
	}
}

func sanitizeFileStem(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "session"
	}
	var b strings.Builder
	for _, c := range s {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_', c == '.':
			b.WriteRune(c)
		default:
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), "._")
	if out == "" {
		return "session"
	}
	if len(out) > 48 {
		out = out[:48]
	}
	return out
}

func (s *Studio) handleSessions(w http.ResponseWriter, r *http.Request) {
	dirs := map[string]bool{}
	s.stateMu.RLock()
	currentPath := s.sessionPath
	for _, d := range s.sessionDirs {
		if strings.TrimSpace(d) != "" {
			dirs[d] = true
		}
	}
	s.stateMu.RUnlock()
	if currentPath != "" {
		dirs[filepath.Dir(currentPath)] = true
	}
	if len(dirs) == 0 {
		if cwd, err := os.Getwd(); err == nil {
			dirs[cwd] = true
		}
	}
	seen := map[string]bool{}
	var out []sessionEntry
	for dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".wt") {
				continue
			}
			full, err := filepath.Abs(filepath.Join(dir, e.Name()))
			if err != nil {
				continue
			}
			if seen[full] {
				continue
			}
			seen[full] = true
			info, err := e.Info()
			if err != nil {
				continue
			}
			out = append(out, sessionEntry{Path: full, Name: e.Name(), Size: info.Size(), UpdatedAt: info.ModTime().UnixMilli(), Current: full == currentPath})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Current != out[j].Current {
			return out[i].Current
		}
		if out[i].UpdatedAt != out[j].UpdatedAt {
			return out[i].UpdatedAt > out[j].UpdatedAt
		}
		return out[i].Name < out[j].Name
	})
	if out == nil {
		out = []sessionEntry{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": out, "current": currentPath})
}

func (s *Studio) handleSessionOpen(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path string `json:"path"`
	}
	if err := decodeJSONRequest(r, 1<<20, &body); err != nil {
		writeBodyError(w, err, "invalid json body")
		return
	}
	if strings.TrimSpace(body.Path) == "" {
		writeErr(w, http.StatusBadRequest, "path is required")
		return
	}
	s.importMu.Lock()
	defer s.importMu.Unlock()
	sess, err := s.switchSession(body.Path)
	if err != nil {
		switch {
		case errors.Is(err, errRecordingActive):
			writeErr(w, http.StatusConflict, err.Error())
		case errors.Is(err, errSessionOutsideDirs):
			writeErr(w, http.StatusForbidden, err.Error())
		default:
			writeErr(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	s.log("info", "session", fmt.Sprintf("switched session to %q (%s)", sess.Name, sess.ID))
	writeJSON(w, http.StatusOK, map[string]any{"status": "opened", "session": sess, "session_path": s.sessionPathSnapshot(), "replay": s.replayInfo()})
}

func (s *Studio) recordingActive() bool {
	s.recordMu.Lock()
	defer s.recordMu.Unlock()
	return s.record != nil && s.record.Running
}

func (s *Studio) switchSession(newPath string) (*model.Session, error) {
	s.recordMu.Lock()
	defer s.recordMu.Unlock()
	if s.record != nil && s.record.Running {
		return nil, errRecordingActive
	}
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	return s.openSessionLocked(newPath)
}

func resolveSessionPath(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		abs = filepath.Clean(p)
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved
	}
	var tail []string
	cur := abs
	for {
		parent := filepath.Dir(cur)
		if parent == cur {
			return abs
		}
		tail = append([]string{filepath.Base(cur)}, tail...)
		cur = parent
		if resolved, err := filepath.EvalSymlinks(cur); err == nil {
			return filepath.Join(append([]string{resolved}, tail...)...)
		}
	}
}

func (s *Studio) sessionSearchDirsLocked() []string {
	dirs := map[string]bool{}
	for _, d := range s.sessionDirs {
		if strings.TrimSpace(d) != "" {
			dirs[d] = true
		}
	}
	if s.sessionPath != "" {
		dirs[filepath.Dir(s.sessionPath)] = true
	}
	if len(dirs) == 0 {
		if cwd, err := os.Getwd(); err == nil {
			dirs[cwd] = true
		}
	}
	out := make([]string, 0, len(dirs))
	for d := range dirs {
		out = append(out, d)
	}
	return out
}

func sessionPathAllowedDirs(abs string, dirs []string) bool {
	target := resolveSessionPath(abs)
	for _, dir := range dirs {
		base := resolveSessionPath(dir)
		rel, err := filepath.Rel(base, target)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
			continue
		}
		return true
	}
	return false
}

func (s *Studio) sessionPathSnapshot() string {
	s.stateMu.RLock()
	defer s.stateMu.RUnlock()
	return s.sessionPath
}

func (s *Studio) openSessionLocked(newPath string) (*model.Session, error) {
	newPath = strings.TrimSpace(newPath)
	if newPath == "" {
		return nil, errors.New("session path is empty")
	}
	abs, err := filepath.Abs(newPath)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(filepath.Ext(abs), ".wt") {
		return nil, errors.New("only .wt session files can be opened")
	}
	if !sessionPathAllowedDirs(abs, s.sessionSearchDirsLocked()) {
		return nil, errSessionOutsideDirs
	}
	st, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("session file not accessible: %w", err)
	}
	if st.IsDir() {
		return nil, errors.New("session path is a directory")
	}
	newStore, err := storage.Open(abs)
	if err != nil {
		return nil, fmt.Errorf("open session: %w", err)
	}
	cleanup := func() {
		_ = newStore.Close()
	}
	sess, err := newStore.LatestSession()
	if err != nil {
		cleanup()
		return nil, fmt.Errorf("load session: %w", err)
	}
	schema, schemaErr := grpcproto.Load(abs, s.protoFiles, s.protoDirs, s.reflectURL, 10)
	if schemaErr != nil {
		s.log("warn", "proto", "load proto schema failed: "+schemaErr.Error())
		schema = nil
	}
	dbRules, err := newStore.ListNoiseRules(sess.ID)
	if err != nil {
		cleanup()
		return nil, err
	}
	analysis, err := newStore.GetAnalysis(sess.ID)
	if err != nil {
		cleanup()
		return nil, err
	}
	if analysis == nil {
		analysis, err = infer.AnalyzeAndSaveWithOptions(newStore, sess.ID, nil, infer.AnalyzeOptions{ProtoSchema: schema})
		if err != nil {
			cleanup()
			return nil, fmt.Errorf("analyze session: %w", err)
		}
	}
	mocks, mockFile, mockErr := replay.DiscoverMocks(s.mockFileOption, abs)
	if mockErr != nil {
		s.log("warn", "mock", "load mock templates failed: "+mockErr.Error())
		mocks = []model.MockRule{}
	}
	// Wait for any in-flight diff and replay to finish before swapping the store.
	s.stopReplay()
	s.diffMu.Lock()
	s.diffRes = nil
	s.diffStatus = "idle"
	s.diffErr = ""
	s.diffLastRun = time.Time{}
	s.diffMu.Unlock()
	if s.currentOwned && s.store != nil {
		s.ownedStores = append(s.ownedStores, s.store)
	}
	s.store = newStore
	s.sessionID = sess.ID
	s.session = sess
	s.sessionPath = abs
	s.currentOwned = true
	s.analysisMu.Lock()
	s.analysis = analysis
	s.analysisMu.Unlock()
	s.protoSchema = schema
	s.rulesMu.Lock()
	s.rules = mergeRules(dbRules, s.explicitRules)
	s.rulesMu.Unlock()
	s.mocksMu.Lock()
	s.mocks = mocks
	s.mockFile = mockFile
	s.mocksMu.Unlock()
	s.replayMu.Lock()
	s.chaosCfg = chaos.DefaultConfig(42)
	s.chaosCfg.Normalize()
	s.replayMu.Unlock()
	s.log("info", "studio", fmt.Sprintf("loaded session %q: %d exchanges, %d endpoints, %d causal edges", sess.Name, analysis.Stats.ExchangeCount, analysis.Stats.EndpointCount, analysis.Stats.EdgeCount))
	if !s.noReplay {
		if err := s.startReplay(); err != nil {
			s.log("warn", "replay", "embedded replay failed to start: "+err.Error())
		}
	}
	return sess, nil
}

func (s *Studio) handleImportHAR(w http.ResponseWriter, r *http.Request) {
	s.importMu.Lock()
	defer s.importMu.Unlock()
	if s.recordingActive() {
		writeErr(w, http.StatusConflict, errRecordingActive.Error())
		return
	}
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	var harPath string
	var name string
	var cleanupTmp func()
	if strings.HasPrefix(ct, "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, maxHARUploadBytes+uploadOverheadBytes)
		if err := r.ParseMultipartForm(multipartMemoryBytes); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				writeErr(w, http.StatusRequestEntityTooLarge, "HAR upload exceeds 64MB limit")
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
		tmp, err := os.CreateTemp("", "wiretwin-har-*.json")
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		if _, err := copyLimited(tmp, file, maxHARUploadBytes); err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
			if errors.Is(err, errUploadTooLarge) {
				writeErr(w, http.StatusRequestEntityTooLarge, "HAR upload exceeds 64MB limit")
				return
			}
			writeErr(w, http.StatusBadRequest, "read upload: "+err.Error())
			return
		}
		tmp.Close()
		harPath = tmp.Name()
		cleanupTmp = func() { _ = os.Remove(harPath) }
		name = strings.TrimSuffix(filepath.Base(hdr.Filename), filepath.Ext(hdr.Filename))
		if v := r.FormValue("name"); strings.TrimSpace(v) != "" {
			name = strings.TrimSpace(v)
		}
	} else {
		var body struct {
			Path string `json:"path"`
			Name string `json:"name"`
		}
		if err := decodeJSONRequest(r, 1<<20, &body); err != nil {
			if errors.Is(err, errRequestBodyTooLarge) {
				writeBodyError(w, err, "")
				return
			}
			writeErr(w, http.StatusBadRequest, "provide a multipart HAR file or JSON {\"path\": \"file.har\"}")
			return
		}
		if strings.TrimSpace(body.Path) == "" {
			writeErr(w, http.StatusBadRequest, "provide a multipart HAR file or JSON {\"path\": \"file.har\"}")
			return
		}
		harPath = body.Path
		name = body.Name
	}
	if cleanupTmp != nil {
		defer cleanupTmp()
	}
	baseDir := filepath.Dir(s.sessionPathSnapshot())
	if baseDir == "" || baseDir == "." {
		baseDir, _ = os.Getwd()
	}
	if name == "" {
		name = "har-import"
	}
	outPath := filepath.Join(baseDir, sanitizeFileStem(name)+".wt")
	if _, err := os.Stat(outPath); err == nil {
		outPath = filepath.Join(baseDir, fmt.Sprintf("%s-%d.wt", sanitizeFileStem(name), time.Now().UnixMilli()))
	}
	st, err := storage.Open(outPath)
	if err != nil {
		removeSessionFiles(outPath)
		writeErr(w, http.StatusInternalServerError, "open imported session: "+err.Error())
		return
	}
	red, _ := redact.New("mask", nil)
	sess, err := proxy.ImportHAR(st, harPath, red, name)
	if err == nil {
		_, err = infer.AnalyzeAndSaveWithOptions(st, sess.ID, nil, infer.AnalyzeOptions{})
	}
	_ = st.Close()
	if err != nil {
		removeSessionFiles(outPath)
		writeErr(w, http.StatusBadRequest, "import HAR: "+err.Error())
		return
	}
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
	s.log("info", "import", fmt.Sprintf("imported HAR %q into %s", name, outPath))
	writeJSON(w, http.StatusOK, map[string]any{"status": "imported", "session": opened, "session_path": outPath, "replay": s.replayInfo()})
}

func (s *Studio) handleImportPostman(w http.ResponseWriter, r *http.Request) {
	s.importMu.Lock()
	defer s.importMu.Unlock()
	if s.recordingActive() {
		writeErr(w, http.StatusConflict, errRecordingActive.Error())
		return
	}
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	var pmPath string
	var name string
	var cleanupTmp func()
	if strings.HasPrefix(ct, "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, maxHARUploadBytes+uploadOverheadBytes)
		if err := r.ParseMultipartForm(multipartMemoryBytes); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				writeErr(w, http.StatusRequestEntityTooLarge, "Postman collection upload exceeds 64MB limit")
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
		tmp, err := os.CreateTemp("", "wiretwin-postman-*.json")
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		if _, err := copyLimited(tmp, file, maxHARUploadBytes); err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
			if errors.Is(err, errUploadTooLarge) {
				writeErr(w, http.StatusRequestEntityTooLarge, "Postman collection upload exceeds 64MB limit")
				return
			}
			writeErr(w, http.StatusBadRequest, "read upload: "+err.Error())
			return
		}
		tmp.Close()
		pmPath = tmp.Name()
		cleanupTmp = func() { _ = os.Remove(pmPath) }
		name = strings.TrimSuffix(filepath.Base(hdr.Filename), filepath.Ext(hdr.Filename))
		if v := r.FormValue("name"); strings.TrimSpace(v) != "" {
			name = strings.TrimSpace(v)
		}
	} else {
		var body struct {
			Path string `json:"path"`
			Name string `json:"name"`
		}
		if err := decodeJSONRequest(r, 1<<20, &body); err != nil {
			if errors.Is(err, errRequestBodyTooLarge) {
				writeBodyError(w, err, "")
				return
			}
			writeErr(w, http.StatusBadRequest, "provide a multipart Postman collection or JSON {\"path\": \"collection.json\"}")
			return
		}
		if strings.TrimSpace(body.Path) == "" {
			writeErr(w, http.StatusBadRequest, "provide a multipart Postman collection or JSON {\"path\": \"collection.json\"}")
			return
		}
		pmPath = body.Path
		name = body.Name
	}
	if cleanupTmp != nil {
		defer cleanupTmp()
	}
	baseDir := filepath.Dir(s.sessionPathSnapshot())
	if baseDir == "" || baseDir == "." {
		baseDir, _ = os.Getwd()
	}
	if name == "" {
		name = "postman-import"
	}
	outPath := filepath.Join(baseDir, sanitizeFileStem(name)+".wt")
	if _, err := os.Stat(outPath); err == nil {
		outPath = filepath.Join(baseDir, fmt.Sprintf("%s-%d.wt", sanitizeFileStem(name), time.Now().UnixMilli()))
	}
	st, err := storage.Open(outPath)
	if err != nil {
		removeSessionFiles(outPath)
		writeErr(w, http.StatusInternalServerError, "open imported session: "+err.Error())
		return
	}
	red, _ := redact.New("mask", nil)
	sess, err := proxy.ImportPostman(st, pmPath, red, name)
	if err == nil {
		_, err = infer.AnalyzeAndSaveWithOptions(st, sess.ID, nil, infer.AnalyzeOptions{})
	}
	_ = st.Close()
	if err != nil {
		removeSessionFiles(outPath)
		writeErr(w, http.StatusBadRequest, "import Postman: "+err.Error())
		return
	}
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
	s.log("info", "import", fmt.Sprintf("imported Postman collection %q into %s", name, outPath))
	writeJSON(w, http.StatusOK, map[string]any{"status": "imported", "session": opened, "session_path": outPath, "replay": s.replayInfo()})
}

func (s *Studio) handleRecordStatus(w http.ResponseWriter, r *http.Request) {
	s.recordMu.Lock()
	defer s.recordMu.Unlock()
	out := map[string]any{"running": false}
	if s.record != nil {
		rec := s.record
		out["running"] = rec.Running
		out["url"] = rec.URL
		out["listen"] = rec.Listen
		out["session_id"] = rec.SessionID
		out["path"] = rec.Path
		out["name"] = rec.Name
		out["upstream"] = rec.Upstream
		out["started_at"] = rec.StartedAt
		out["error"] = rec.Error
		if rec.Running && rec.rec != nil {
			out["stats"] = rec.rec.Stats()
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Studio) handleRecordStart(w http.ResponseWriter, r *http.Request) {
	s.importMu.Lock()
	defer s.importMu.Unlock()
	var body struct {
		Name     string `json:"name"`
		Upstream string `json:"upstream"`
		Listen   string `json:"listen"`
		Redact   string `json:"redact"`
	}
	if err := decodeJSONRequest(r, 1<<20, &body); err != nil {
		writeBodyError(w, err, "invalid json body")
		return
	}
	body.Upstream = strings.TrimSpace(body.Upstream)
	if body.Upstream == "" {
		writeErr(w, http.StatusBadRequest, "upstream is required (e.g. http://127.0.0.1:18101)")
		return
	}
	u, err := url.Parse(body.Upstream)
	if err != nil || u.Host == "" {
		writeErr(w, http.StatusBadRequest, "invalid upstream URL")
		return
	}
	switch u.Scheme {
	case "http", "https", "h2c":
	default:
		writeErr(w, http.StatusBadRequest, "upstream scheme must be http, https or h2c")
		return
	}
	if strings.TrimSpace(body.Listen) == "" {
		body.Listen = "127.0.0.1:0"
	}
	if !netguard.IsLoopbackListen(body.Listen) {
		writeErr(w, http.StatusBadRequest, "Studio recording proxy only listens on loopback (127.0.0.1, localhost or ::1); use `wiretwin record --listen <addr> --auth-token <token>` for remote recording")
		return
	}
	if strings.TrimSpace(body.Redact) == "" {
		body.Redact = "mask"
	}
	mode := strings.ToLower(strings.TrimSpace(body.Redact))
	var salt []byte
	if mode == "hmac" {
		salt = make([]byte, 32)
		if _, err := rand.Read(salt); err != nil {
			writeErr(w, http.StatusInternalServerError, "generate salt: "+err.Error())
			return
		}
	}
	red, err := redact.New(mode, salt)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		name = "studio-rec-" + time.Now().Format("20060102-150405")
	}
	baseDir := filepath.Dir(s.sessionPathSnapshot())
	if baseDir == "" || baseDir == "." {
		baseDir, _ = os.Getwd()
	}
	s.recordMu.Lock()
	if s.record != nil && s.record.Running {
		s.recordMu.Unlock()
		writeErr(w, http.StatusConflict, "a recording is already running")
		return
	}
	outPath := filepath.Join(baseDir, sanitizeFileStem(name)+".wt")
	if _, err := os.Stat(outPath); err == nil {
		outPath = filepath.Join(baseDir, fmt.Sprintf("%s-%d.wt", sanitizeFileStem(name), time.Now().UnixMilli()))
	}
	st, err := storage.Open(outPath)
	if err != nil {
		s.recordMu.Unlock()
		writeErr(w, http.StatusInternalServerError, "open output session: "+err.Error())
		return
	}
	sess, err := st.CreateSession(name, "studio-record")
	if err != nil {
		_ = st.Close()
		removeSessionFiles(outPath)
		s.recordMu.Unlock()
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	rec := proxy.NewRecorder(st, sess.ID, u, red)
	ln, err := net.Listen("tcp", body.Listen)
	if err != nil {
		rec.Close()
		_ = st.Close()
		removeSessionFiles(outPath)
		s.recordMu.Unlock()
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("listen %s: %v", body.Listen, err))
		return
	}
	hs := &http.Server{Handler: rec.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.log("error", "record", "recording server error: "+err.Error())
		}
	}()
	urlStr := "http://" + ln.Addr().String()
	s.record = &recordState{
		Running: true, URL: urlStr, Listen: ln.Addr().String(), SessionID: sess.ID, Path: outPath,
		Name: name, Upstream: u.String(), StartedAt: time.Now().UnixMilli(),
		rec: rec, srv: hs, ln: ln, store: st,
	}
	s.recordMu.Unlock()
	s.log("info", "record", fmt.Sprintf("recording %q → %s (upstream %s)", name, outPath, u.String()))
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "recording", "running": true, "url": urlStr, "listen": ln.Addr().String(),
		"session_id": sess.ID, "path": outPath, "name": name, "upstream": u.String(),
	})
}

func (s *Studio) handleRecordStop(w http.ResponseWriter, r *http.Request) {
	s.importMu.Lock()
	defer s.importMu.Unlock()
	stopped, path, err := s.stopRecordingInternal()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !stopped {
		writeJSON(w, http.StatusOK, map[string]any{"stopped": false, "running": false})
		return
	}
	if path == "" {
		writeJSON(w, http.StatusOK, map[string]any{"stopped": true, "running": false})
		return
	}
	sess, oerr := s.switchSession(path)
	if oerr != nil {
		writeErr(w, http.StatusInternalServerError, "recording saved but open session failed: "+oerr.Error())
		return
	}
	s.log("info", "record", "recording stopped and opened: "+path)
	writeJSON(w, http.StatusOK, map[string]any{"stopped": true, "running": false, "session": sess, "session_path": path, "replay": s.replayInfo()})
}

func (s *Studio) stopRecordingInternal() (bool, string, error) {
	s.recordMu.Lock()
	defer s.recordMu.Unlock()
	rec := s.record
	if rec == nil || !rec.Running {
		return false, "", nil
	}
	rec.Running = false
	path := rec.Path
	var firstErr error
	if rec.srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := rec.srv.Shutdown(ctx); err != nil {
			_ = rec.srv.Close()
		}
		cancel()
	}
	if rec.rec != nil {
		rec.rec.Close()
	}
	if rec.store != nil {
		if err := rec.store.Checkpoint(); err != nil && firstErr == nil {
			firstErr = err
		}
		if err := rec.store.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	rec.rec = nil
	rec.srv = nil
	rec.ln = nil
	rec.store = nil
	rec.Running = false
	return true, path, firstErr
}

func (s *Studio) stopRecording() {
	s.importMu.Lock()
	defer s.importMu.Unlock()
	_, _, _ = s.stopRecordingInternal()
}

func (s *Studio) handleMocksGet(w http.ResponseWriter, r *http.Request) {
	s.mocksMu.RLock()
	mocks := append([]model.MockRule(nil), s.mocks...)
	file := s.mockFile
	s.mocksMu.RUnlock()
	if mocks == nil {
		mocks = []model.MockRule{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"mocks": mocks, "file": file})
}

func (s *Studio) handleMocksSave(w http.ResponseWriter, r *http.Request) {
	s.mocksSaveMu.Lock()
	defer s.mocksSaveMu.Unlock()
	s.stateMu.RLock()
	defer s.stateMu.RUnlock()
	raw, err := readBodyLimited(r, 8<<20)
	if err != nil {
		if errors.Is(err, errRequestBodyTooLarge) {
			writeBodyError(w, err, "")
			return
		}
		writeErr(w, http.StatusBadRequest, "read body failed")
		return
	}
	var body struct {
		Mocks []model.MockRule `json:"mocks"`
	}
	if err := decodeJSONStrict(raw, &body); err != nil {
		var arr []model.MockRule
		if err2 := decodeJSONStrict(raw, &arr); err2 != nil {
			writeErr(w, http.StatusBadRequest, "invalid mocks json")
			return
		}
		body.Mocks = arr
	}
	s.mocksMu.RLock()
	file := s.mockFile
	s.mocksMu.RUnlock()
	if strings.TrimSpace(file) == "" {
		writeErr(w, http.StatusBadRequest, "no mock file configured (open a session file first)")
		return
	}
	normalized, err := replay.NormalizeMocks(body.Mocks)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	sessionID := s.sessionID
	for i := range normalized {
		normalized[i].SessionID = sessionID
	}
	if err := replay.SaveMocks(file, normalized); err != nil {
		writeErr(w, http.StatusInternalServerError, "save mocks: "+err.Error())
		return
	}
	s.mocksMu.Lock()
	s.mocks = normalized
	s.mocksMu.Unlock()
	s.replayMu.Lock()
	if s.replayRunning && s.replaySrv != nil {
		s.replaySrv.SetMocks(normalized)
	}
	running := s.replayRunning
	s.replayMu.Unlock()
	s.log("info", "mock", fmt.Sprintf("saved %d mock template(s) to %s", len(normalized), file))
	writeJSON(w, http.StatusOK, map[string]any{"status": "saved", "mocks": normalized, "file": file, "replay_running": running})
}
