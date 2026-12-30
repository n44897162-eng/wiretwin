package proxy

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"wiretwin/internal/codec"
	"wiretwin/internal/model"
	"wiretwin/internal/redact"
	"wiretwin/internal/storage"
)

const (
	spoolMemLimit = 1 << 20
	previewLimit  = 64 << 10
	redactLimit   = 4 << 20
	decodeLimit   = 16 << 20
)

type spool struct {
	mem     []byte
	tmpPath string
	f       *os.File
	spilled bool
	size    int64
	preview []byte
	closed  bool
}

func newSpool() *spool { return &spool{} }

func spoolFromReader(r io.Reader) (*spool, error) {
	sp := newSpool()
	buf := make([]byte, 32*1024)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			if err := sp.write(buf[:n]); err != nil {
				sp.Cleanup()
				return nil, err
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			sp.Cleanup()
			return nil, err
		}
	}
	if err := sp.finish(); err != nil {
		sp.Cleanup()
		return nil, err
	}
	return sp, nil
}

func (sp *spool) write(p []byte) error {
	if len(p) == 0 {
		return nil
	}
	if len(sp.preview) < previewLimit {
		need := previewLimit - len(sp.preview)
		if need > len(p) {
			need = len(p)
		}
		sp.preview = append(sp.preview, p[:need]...)
	}
	if !sp.spilled && len(sp.mem)+len(p) <= spoolMemLimit {
		sp.mem = append(sp.mem, p...)
		sp.size += int64(len(p))
		return nil
	}
	if !sp.spilled {
		f, err := os.CreateTemp("", "wiretwin-body-*")
		if err != nil {
			return err
		}
		sp.f = f
		sp.tmpPath = f.Name()
		sp.spilled = true
		if len(sp.mem) > 0 {
			if _, err := f.Write(sp.mem); err != nil {
				return err
			}
			sp.mem = nil
		}
	}
	if _, err := sp.f.Write(p); err != nil {
		return err
	}
	sp.size += int64(len(p))
	return nil
}

func (sp *spool) finish() error {
	if sp.f != nil {
		err := sp.f.Close()
		sp.f = nil
		sp.closed = true
		return err
	}
	sp.closed = true
	return nil
}

func (sp *spool) Bytes() []byte {
	if !sp.spilled {
		return sp.mem
	}
	b, _ := os.ReadFile(sp.tmpPath)
	return b
}

func (sp *spool) Open() (io.ReadCloser, error) {
	if !sp.spilled {
		return io.NopCloser(bytes.NewReader(sp.mem)), nil
	}
	return os.Open(sp.tmpPath)
}

func (sp *spool) Cleanup() {
	if sp == nil {
		return
	}
	if sp.f != nil {
		_ = sp.f.Close()
		sp.f = nil
	}
	if sp.tmpPath != "" {
		_ = os.Remove(sp.tmpPath)
		sp.tmpPath = ""
	}
	sp.mem = nil
}

type capturedFrame struct {
	Direction string
	Kind      string
	OffsetUs  int64
	Payload   []byte
	Meta      map[string]any
}

type recordJob struct {
	ex        *model.Exchange
	reqSpool  *spool
	respSpool *spool
	frames    []capturedFrame
}

type Recorder struct {
	store      *storage.Store
	sessionID  string
	upstream   *url.URL
	redactor   *redact.Redactor
	ca         *CA
	transport  *http.Transport
	wsTransport *http.Transport
	h2c        *http2.Transport
	jobs       chan recordJob
	wg         sync.WaitGroup
	closed     atomic.Bool
	recorded   atomic.Int64
	errors     atomic.Int64
	inflight   atomic.Int64
	closeOnce  sync.Once
	sendMu     sync.RWMutex
}

type RecorderOption func(*Recorder)

func WithCA(ca *CA) RecorderOption { return func(r *Recorder) { r.ca = ca } }

func NewRecorder(store *storage.Store, sessionID string, upstream *url.URL, red *redact.Redactor, opts ...RecorderOption) *Recorder {
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	tr := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          256,
		MaxIdleConnsPerHost:   128,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: time.Second,
		DisableCompression:    true,
	}
	wsTr := &http.Transport{
		Proxy:               nil,
		DialContext:         dialer.DialContext,
		ForceAttemptHTTP2:   false,
		TLSNextProto:        map[string]func(string, *tls.Conn) http.RoundTripper{},
		DisableCompression:  true,
		TLSHandshakeTimeout: 10 * time.Second,
		MaxIdleConns:        64,
		IdleConnTimeout:     30 * time.Second,
	}
	h2cTr := &http2.Transport{
		AllowHTTP: true,
		DialTLSContext: func(ctx context.Context, network, addr string, cfg *tls.Config) (net.Conn, error) {
			return dialer.DialContext(ctx, network, addr)
		},
	}
	r := &Recorder{
		store:       store,
		sessionID:   sessionID,
		upstream:    upstream,
		redactor:    red,
		transport:   tr,
		wsTransport: wsTr,
		h2c:         h2cTr,
		jobs:        make(chan recordJob, 512),
	}
	for _, o := range opts {
		o(r)
	}
	r.wg.Add(1)
	go r.worker()
	return r
}

func (r *Recorder) SessionID() string { return r.sessionID }
func (r *Recorder) Store() *storage.Store { return r.store }
func (r *Recorder) Stats() map[string]any {
	return map[string]any{"session_id": r.sessionID, "recorded": r.recorded.Load(), "errors": r.errors.Load(), "inflight": r.inflight.Load()}
}

func (r *Recorder) Close() {
	r.closeOnce.Do(func() {
		r.sendMu.Lock()
		r.closed.Store(true)
		close(r.jobs)
		r.sendMu.Unlock()
		r.wg.Wait()
	})
}

func (r *Recorder) Handler() http.Handler {
	return h2c.NewHandler(http.HandlerFunc(r.serve), &http2.Server{})
}

func (r *Recorder) serve(w http.ResponseWriter, req *http.Request) {
	if req.Method == http.MethodConnect {
		r.handleConnect(w, req)
		return
	}
	if isWebSocketUpgrade(req) {
		r.handleWS(w, req)
		return
	}
	r.handleHTTP(w, req)
}

func isWebSocketUpgrade(r *http.Request) bool {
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

func (r *Recorder) worker() {
	defer r.wg.Done()
	for job := range r.jobs {
		if err := r.persistJob(job); err != nil {
			r.errors.Add(1)
			log.Printf("wiretwin record: persist exchange failed: %v", err)
		}
		job.reqSpool.Cleanup()
		job.respSpool.Cleanup()
		r.recorded.Add(1)
		r.inflight.Add(-1)
	}
}

func (r *Recorder) enqueue(job recordJob) {
	r.sendMu.RLock()
	defer r.sendMu.RUnlock()
	if r.closed.Load() {
		job.reqSpool.Cleanup()
		job.respSpool.Cleanup()
		return
	}
	r.inflight.Add(1)
	r.jobs <- job
}

func (r *Recorder) persistJob(job recordJob) error {
	ex := job.ex
	ex.RequestHeaders = r.redactor.RedactHeaders(ex.RequestHeaders)
	ex.ResponseHeaders = r.redactor.RedactHeaders(ex.ResponseHeaders)
	ex.Trailers = r.redactor.RedactHeaders(ex.Trailers)

	reqHash, reqSize, reqPreview := r.storeSpooled(job.reqSpool, ex.RequestContentType, ex.RequestHeaders.Get("Content-Encoding"))
	ex.RequestBodyHash = reqHash
	ex.RequestBodySize = reqSize
	if ex.RequestHeaders.Get("Content-Length") != "" {
		ex.RequestHeaders.Set("Content-Length", strconv.FormatInt(reqSize, 10))
	}
	ex.RequestPreview = reqPreview

	respHash, respSize, respPreview := r.storeSpooled(job.respSpool, ex.ResponseContentType, ex.ResponseHeaders.Get("Content-Encoding"))
	ex.ResponseBodyHash = respHash
	ex.ResponseBodySize = respSize
	if ex.ResponseHeaders.Get("Content-Length") != "" {
		ex.ResponseHeaders.Set("Content-Length", strconv.FormatInt(respSize, 10))
	}
	ex.ResponsePreview = respPreview

	for _, cf := range job.frames {
		payload := r.redactor.RedactFrame(cf.Kind, cf.Payload)
		hash := ""
		if len(payload) > 0 {
			h, err := r.store.PutBlobBytes(payload)
			if err != nil {
				return err
			}
			hash = h
		}
		f := model.Frame{
			Direction: cf.Direction,
			Kind:      cf.Kind,
			OffsetUs:  cf.OffsetUs,
			DataHash:  hash,
			DataSize:  len(payload),
			Meta:      cf.Meta,
		}
		switch cf.Kind {
		case model.FrameText, model.FrameSSE, model.FrameClose:
			f.Text = truncateString(string(payload), 1024)
		}
		ex.Frames = append(ex.Frames, f)
	}
	ex.FrameCount = len(ex.Frames)
	return r.store.CreateExchange(ex)
}

func truncateString(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

func previewFromBytes(data []byte, contentType string) string {
	if len(data) == 0 {
		return ""
	}
	if codec.IsTextual(contentType) || contentType == "" {
		if len(data) > previewLimit {
			data = data[:previewLimit]
		}
		return string(data)
	}
	n := len(data)
	if n > 4096 {
		n = 4096
	}
	return "base64:" + base64.StdEncoding.EncodeToString(data[:n])
}

func (r *Recorder) storeSpooled(sp *spool, contentType, contentEncoding string) (string, int64, string) {
	if sp == nil || sp.size == 0 {
		return "", 0, ""
	}
	preview := r.redactor.RedactText(string(sp.preview))
	if sp.size > redactLimit {
		rc, err := sp.Open()
		if err != nil {
			return "", 0, preview
		}
		hash, n, err := r.store.PutBlobReader(rc)
		rc.Close()
		if err != nil {
			return "", 0, preview
		}
		return hash, n, preview
	}
	data := sp.Bytes()
	enc := strings.TrimSpace(contentEncoding)
	if enc != "" && !strings.EqualFold(enc, "identity") {
		if decoded, err := codec.Decode(data, enc); err == nil && len(decoded) <= decodeLimit {
			red := r.redactor.RedactBody(contentType, decoded)
			if reenc, err2 := codec.Encode(red, enc); err2 == nil {
				data = reenc
				preview = previewFromBytes(red, contentType)
			}
		}
	} else {
		red := r.redactor.RedactBody(contentType, data)
		if !bytes.Equal(red, data) || codec.IsTextual(contentType) {
			preview = previewFromBytes(red, contentType)
		}
		data = red
	}
	hash, err := r.store.PutBlobBytes(data)
	if err != nil {
		return "", 0, preview
	}
	return hash, int64(len(data)), preview
}

func (r *Recorder) targetURL(req *http.Request) (*url.URL, error) {
	if r.upstream != nil {
		u := *r.upstream
		if u.Scheme == "h2c" {
			u.Scheme = "http"
		}
		base := strings.TrimSuffix(u.Path, "/")
		p := req.URL.Path
		if p == "" {
			p = "/"
		}
		if base != "" {
			u.Path = base + "/" + strings.TrimPrefix(p, "/")
		} else {
			u.Path = p
		}
		u.RawPath = ""
		u.RawQuery = req.URL.RawQuery
		return &u, nil
	}
	if req.URL.IsAbs() {
		u := *req.URL
		if u.Path == "" {
			u.Path = "/"
		}
		return &u, nil
	}
	scheme := "http"
	if req.TLS != nil {
		scheme = "https"
	}
	host := req.Host
	if host == "" {
		return nil, errors.New("missing target host")
	}
	return &url.URL{Scheme: scheme, Host: host, Path: req.URL.Path, RawQuery: req.URL.RawQuery}, nil
}

func sessionKeyFromHeaders(h model.Headers) string {
	cookie := strings.Join(h.Values("Cookie"), "; ")
	auth := h.Get("Authorization")
	if cookie == "" && auth == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(cookie + "|" + auth))
	return hex.EncodeToString(sum[:8])
}

var hopHeaders = map[string]bool{
	"Connection":          true,
	"Proxy-Connection":    true,
	"Keep-Alive":          true,
	"Proxy-Authenticate":  true,
	"Proxy-Authorization": true,
	"Te":                  true,
	"Trailer":             true,
	"Transfer-Encoding":   true,
	"Upgrade":             true,
}

func stripHopHeaders(h http.Header) {
	for _, v := range h.Values("Connection") {
		for _, f := range strings.Split(v, ",") {
			if name := strings.TrimSpace(f); name != "" {
				h.Del(name)
			}
		}
	}
	for k := range hopHeaders {
		h.Del(k)
	}
}

func cloneHeader(h http.Header) http.Header {
	out := make(http.Header, len(h))
	for k, vv := range h {
		out[k] = append([]string(nil), vv...)
	}
	return out
}

func (r *Recorder) recordedRequestURL(req *http.Request, query string) (scheme, host, path, rawURL string) {
	scheme = "http"
	if req.TLS != nil {
		scheme = "https"
	}
	host = req.Host
	path = req.URL.Path
	if path == "" {
		path = "/"
	}
	if req.URL.IsAbs() {
		if req.URL.Scheme != "" {
			scheme = req.URL.Scheme
		}
		if req.URL.Host != "" {
			host = req.URL.Host
		}
	}
	rawURL = scheme + "://" + host + path
	if query != "" {
		rawURL += "?" + query
	}
	return
}

func (r *Recorder) handleHTTP(w http.ResponseWriter, req *http.Request) {
	started := time.Now()
	target, err := r.targetURL(req)
	if err != nil {
		http.Error(w, `{"error":"bad_target","message":`+strconv.Quote(err.Error())+`}`, http.StatusBadGateway)
		return
	}
	var reqSpool *spool
	if req.Body != nil && req.ContentLength != 0 {
		sp, err := spoolFromReader(req.Body)
		_ = req.Body.Close()
		if err != nil {
			http.Error(w, `{"error":"request_read_failed"}`, http.StatusBadRequest)
			return
		}
		reqSpool = sp
	}
	if reqSpool == nil {
		reqSpool = newSpool()
	}

	outURL := *target
	outReq, err := http.NewRequestWithContext(req.Context(), req.Method, outURL.String(), nil)
	if err != nil {
		reqSpool.Cleanup()
		http.Error(w, `{"error":"bad_request"}`, http.StatusBadRequest)
		return
	}
	if reqSpool.size > 0 {
		rc, err := reqSpool.Open()
		if err != nil {
			reqSpool.Cleanup()
			http.Error(w, `{"error":"request_spool_failed"}`, http.StatusInternalServerError)
			return
		}
		outReq.Body = rc
		outReq.ContentLength = reqSpool.size
	}
	outReq.Header = cloneHeader(req.Header)
	stripHopHeaders(outReq.Header)
	outReq.Header.Del("Content-Length")
	if strings.HasPrefix(codec.MediaType(req.Header.Get("Content-Type")), "application/grpc") {
		outReq.Header.Set("Te", "trailers")
	}
	outReq.Host = target.Host
	xff := req.Header.Get("X-Forwarded-For")
	if req.RemoteAddr != "" {
		ip, _, e := net.SplitHostPort(req.RemoteAddr)
		if e != nil {
			ip = req.RemoteAddr
		}
		if xff != "" {
			xff += ", " + ip
		} else {
			xff = ip
		}
		outReq.Header.Set("X-Forwarded-For", xff)
	}
	proto := "http"
	if req.TLS != nil {
		proto = "https"
	}
	outReq.Header.Set("X-Forwarded-Proto", proto)
	if req.Host != "" {
		outReq.Header.Set("X-Forwarded-Host", req.Host)
	}

	reqQueryRedacted := r.redactor.RedactQuery(req.URL.RawQuery)
	scheme, host, path, recURL := r.recordedRequestURL(req, reqQueryRedacted)
	reqHeadersRedacted := r.redactor.RedactHeaders(model.HeadersFromHTTP(req.Header))
	ex := &model.Exchange{
		SessionID:          r.sessionID,
		Method:             req.Method,
		Scheme:             scheme,
		Host:               host,
		Path:               path,
		Query:              reqQueryRedacted,
		URL:                recURL,
		Protocol:           model.ProtoHTTP,
		RequestHeaders:     model.HeadersFromHTTP(req.Header),
		RequestContentType: req.Header.Get("Content-Type"),
		StartedAtNs:        started.UnixNano(),
		SessionKey:         sessionKeyFromHeaders(reqHeadersRedacted),
		Meta:               map[string]any{},
	}
	if req.ProtoMajor == 2 {
		ex.Meta["client_proto"] = req.Proto
	}

	tr := http.RoundTripper(r.transport)
	if (r.upstream != nil && r.upstream.Scheme == "h2c") || target.Scheme == "h2c" {
		tr = r.h2c
	}
	resp, err := tr.RoundTrip(outReq)
	if err != nil {
		ex.Error = "upstream_error: " + err.Error()
		ex.Status = 0
		ex.DurationNs = time.Since(started).Nanoseconds()
		if errors.Is(err, context.Canceled) || req.Context().Err() != nil {
			ex.Error = "client_canceled"
			ex.Status = 499
			r.enqueue(recordJob{ex: ex, reqSpool: reqSpool, respSpool: newSpool()})
			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			ex.Error = "upstream_timeout"
		}
		msg := `{"error":"bad_gateway","message":` + strconv.Quote(err.Error()) + `}`
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(msg))
		ex.Status = http.StatusBadGateway
		bodySpool := newSpool()
		_ = bodySpool.write([]byte(msg))
		_ = bodySpool.finish()
		ex.ResponseHeaders = model.Headers{"Content-Type": {"application/json"}}
		ex.ResponseContentType = "application/json"
		r.enqueue(recordJob{ex: ex, reqSpool: reqSpool, respSpool: bodySpool})
		return
	}
	defer resp.Body.Close()

	respCT := resp.Header.Get("Content-Type")
	mt := codec.MediaType(respCT)
	protocol := model.ProtoHTTP
	if mt == "text/event-stream" {
		protocol = model.ProtoSSE
	} else if strings.HasPrefix(mt, "application/grpc") {
		protocol = model.ProtoGRPC
	}
	ex.Protocol = protocol
	ex.Status = resp.StatusCode
	ex.ResponseContentType = respCT
	ex.ResponseHeaders = model.HeadersFromHTTP(resp.Header)

	streaming := protocol == model.ProtoSSE || protocol == model.ProtoGRPC
	trailerKeys := map[string]bool{}
	for _, tv := range resp.Header.Values("Trailer") {
		for _, k := range strings.Split(tv, ",") {
			if k = strings.TrimSpace(k); k != "" {
				trailerKeys[k] = true
			}
		}
	}
	for k := range resp.Trailer {
		trailerKeys[k] = true
	}

	dst := w.Header()
	for k, vv := range resp.Header {
		lk := strings.ToLower(k)
		if lk == "trailer" || lk == "transfer-encoding" || lk == "connection" || lk == "keep-alive" || lk == "upgrade" || lk == "proxy-authenticate" || lk == "proxy-connection" {
			continue
		}
		if streaming && lk == "content-length" {
			continue
		}
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
	if len(trailerKeys) > 0 {
		keys := make([]string, 0, len(trailerKeys))
		for k := range trailerKeys {
			keys = append(keys, k)
		}
		dst.Set("Trailer", strings.Join(keys, ", "))
	}
	w.WriteHeader(resp.StatusCode)
	flusher, _ := w.(http.Flusher)
	if streaming && flusher != nil {
		flusher.Flush()
	}

	respSpool := newSpool()
	buf := make([]byte, 32*1024)
	var firstByte time.Time
	var parser *SSEParser
	var grpcP *grpcParser
	var frames []capturedFrame
	if protocol == model.ProtoSSE {
		parser = NewSSEParser()
	}
	if protocol == model.ProtoGRPC {
		grpcP = newGRPCParser()
	}
	var clientErr, upstreamErr error
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			now := time.Now()
			if firstByte.IsZero() {
				firstByte = now
			}
			_ = respSpool.write(buf[:n])
			if _, werr := w.Write(buf[:n]); werr != nil {
				clientErr = werr
				break
			}
			if flusher != nil && (streaming || resp.ContentLength < 0) {
				flusher.Flush()
			}
			offUs := now.Sub(started).Microseconds()
			if parser != nil {
				for _, ev := range parser.Feed(buf[:n], offUs) {
					meta := map[string]any{"event": ev.Event, "id": ev.ID, "retry": ev.Retry, "data_preview": truncateString(ev.Data, 512)}
					frames = append(frames, capturedFrame{Direction: model.DirS2C, Kind: model.FrameSSE, OffsetUs: ev.OffsetUs, Payload: ev.Raw, Meta: meta})
				}
			}
			if grpcP != nil {
				frames = append(frames, grpcP.Feed(buf[:n], offUs)...)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			upstreamErr = rerr
			break
		}
	}
	if parser != nil {
		offUs := time.Since(started).Microseconds()
		for _, ev := range parser.Finish(offUs) {
			meta := map[string]any{"event": ev.Event, "id": ev.ID, "retry": ev.Retry, "data_preview": truncateString(ev.Data, 512)}
			frames = append(frames, capturedFrame{Direction: model.DirS2C, Kind: model.FrameSSE, OffsetUs: ev.OffsetUs, Payload: ev.Raw, Meta: meta})
		}
	}
	if grpcP != nil {
		frames = append(frames, grpcP.Flush()...)
	}
	_ = respSpool.finish()

	if clientErr != nil {
		ex.Error = "client_canceled"
	} else if upstreamErr != nil {
		ex.Error = "upstream_reset: " + upstreamErr.Error()
	}
	if firstByte.IsZero() {
		ex.TTFTNs = 0
	} else {
		ex.TTFTNs = firstByte.Sub(started).Nanoseconds()
	}
	ex.DurationNs = time.Since(started).Nanoseconds()

	if clientErr == nil && upstreamErr == nil {
		for k, vv := range resp.Trailer {
			if ex.Trailers == nil {
				ex.Trailers = model.Headers{}
			}
			ex.Trailers[k] = append([]string(nil), vv...)
			for _, v := range vv {
				dst[http.TrailerPrefix+k] = append(dst[http.TrailerPrefix+k], v)
			}
		}
	}
	r.enqueue(recordJob{ex: ex, reqSpool: reqSpool, respSpool: respSpool, frames: frames})
	if clientErr == nil && upstreamErr != nil {
		panic(http.ErrAbortHandler)
	}
}

type grpcParser struct {
	buf     []byte
	index   int
	started bool
}

func newGRPCParser() *grpcParser { return &grpcParser{} }

func (g *grpcParser) Feed(chunk []byte, offUs int64) []capturedFrame {
	g.buf = append(g.buf, chunk...)
	var out []capturedFrame
	for len(g.buf) >= 5 {
		compressed := g.buf[0]
		length := int(binary.BigEndian.Uint32(g.buf[1:5]))
		if length < 0 || length > 64*1024*1024 {
			g.buf = g.buf[:0]
			return out
		}
		if len(g.buf) < 5+length {
			break
		}
		raw := append([]byte(nil), g.buf[:5+length]...)
		g.buf = g.buf[5+length:]
		meta := map[string]any{"compressed": compressed != 0, "message_length": length, "index": g.index}
		g.index++
		out = append(out, capturedFrame{Direction: model.DirS2C, Kind: model.FrameGRPC, OffsetUs: offUs, Payload: raw, Meta: meta})
	}
	return out
}

func (g *grpcParser) Flush() []capturedFrame {
	if len(g.buf) == 0 {
		return nil
	}
	raw := append([]byte(nil), g.buf...)
	g.buf = g.buf[:0]
	return []capturedFrame{{Direction: model.DirS2C, Kind: model.FrameGRPC, Payload: raw, Meta: map[string]any{"truncated": true}}}
}

// ---- WebSocket proxy ----

func (r *Recorder) wsTarget(req *http.Request) (*url.URL, error) {
	if r.upstream != nil {
		u := *r.upstream
		scheme := "ws"
		if u.Scheme == "https" || u.Scheme == "wss" {
			scheme = "wss"
		}
		base := strings.TrimSuffix(u.Path, "/")
		p := req.URL.Path
		if p == "" {
			p = "/"
		}
		if base != "" {
			p = base + "/" + strings.TrimPrefix(p, "/")
		}
		return &url.URL{Scheme: scheme, Host: u.Host, Path: p, RawQuery: req.URL.RawQuery}, nil
	}
	scheme := "ws"
	if req.TLS != nil || req.URL.Scheme == "wss" {
		scheme = "wss"
	}
	host := req.Host
	if req.URL.IsAbs() && req.URL.Host != "" {
		host = req.URL.Host
	}
	return &url.URL{Scheme: scheme, Host: host, Path: req.URL.Path, RawQuery: req.URL.RawQuery}, nil
}

func wsToHTTP(u *url.URL) string {
	scheme := "http"
	if u.Scheme == "wss" || u.Scheme == "https" {
		scheme = "https"
	}
	return scheme + "://" + u.Host + u.RequestURI()
}

func (r *Recorder) handleWS(w http.ResponseWriter, req *http.Request) {
	started := time.Now()
	target, err := r.wsTarget(req)
	if err != nil {
		http.Error(w, `{"error":"bad_websocket_target"}`, http.StatusBadGateway)
		return
	}
	upReq, err := http.NewRequestWithContext(req.Context(), http.MethodGet, wsToHTTP(target), nil)
	if err != nil {
		http.Error(w, `{"error":"bad_websocket_request"}`, http.StatusBadRequest)
		return
	}
	upReq.Header = cloneHeader(req.Header)
	stripHopHeaders(upReq.Header)
	upReq.Header.Del("Sec-WebSocket-Extensions")
	upReq.Header.Set("Connection", "Upgrade")
	upReq.Header.Set("Upgrade", "websocket")
	upReq.Host = target.Host

	reqQueryRedacted := r.redactor.RedactQuery(req.URL.RawQuery)
	scheme, host, path, recURL := r.recordedRequestURL(req, reqQueryRedacted)
	reqHeadersRedacted := r.redactor.RedactHeaders(model.HeadersFromHTTP(req.Header))
	ex := &model.Exchange{
		SessionID:      r.sessionID,
		Method:         req.Method,
		Scheme:         scheme,
		Host:           host,
		Path:           path,
		Query:          reqQueryRedacted,
		URL:            recURL,
		Protocol:       model.ProtoWS,
		RequestHeaders: model.HeadersFromHTTP(req.Header),
		StartedAtNs:    started.UnixNano(),
		SessionKey:     sessionKeyFromHeaders(reqHeadersRedacted),
		Meta:           map[string]any{},
	}

	resp, err := r.wsTransport.RoundTrip(upReq)
	if err != nil {
		ex.Error = "upstream_error: " + err.Error()
		ex.Status = 0
		ex.DurationNs = time.Since(started).Nanoseconds()
		http.Error(w, `{"error":"websocket_upstream_failed","message":`+strconv.Quote(err.Error())+`}`, http.StatusBadGateway)
		r.enqueue(recordJob{ex: ex, reqSpool: newSpool(), respSpool: newSpool()})
		return
	}
	ex.Status = resp.StatusCode
	ex.ResponseHeaders = model.HeadersFromHTTP(resp.Header)
	ex.ResponseContentType = resp.Header.Get("Content-Type")
	if resp.StatusCode != http.StatusSwitchingProtocols {
		defer resp.Body.Close()
		bodySpool, _ := spoolFromReader(resp.Body)
		if bodySpool == nil {
			bodySpool = newSpool()
		}
		for k, vv := range resp.Header {
			if strings.EqualFold(k, "connection") || strings.EqualFold(k, "transfer-encoding") || strings.EqualFold(k, "content-length") {
				continue
			}
			for _, v := range vv {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(bodySpool.Bytes())
		ex.Error = "websocket_upgrade_rejected"
		ex.DurationNs = time.Since(started).Nanoseconds()
		r.enqueue(recordJob{ex: ex, reqSpool: newSpool(), respSpool: bodySpool})
		return
	}
	upRW, ok := resp.Body.(io.ReadWriteCloser)
	if !ok {
		resp.Body.Close()
		http.Error(w, `{"error":"upstream_not_upgradable"}`, http.StatusBadGateway)
		ex.Error = "upstream_not_upgradable"
		ex.DurationNs = time.Since(started).Nanoseconds()
		r.enqueue(recordJob{ex: ex, reqSpool: newSpool(), respSpool: newSpool()})
		return
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		upRW.Close()
		http.Error(w, `{"error":"websocket_requires_http11"}`, http.StatusUpgradeRequired)
		ex.Error = "websocket_requires_http11"
		ex.DurationNs = time.Since(started).Nanoseconds()
		r.enqueue(recordJob{ex: ex, reqSpool: newSpool(), respSpool: newSpool()})
		return
	}
	clientConn, clientBuf, err := hj.Hijack()
	if err != nil {
		upRW.Close()
		return
	}
	var hs bytes.Buffer
	hs.WriteString("HTTP/1.1 101 Switching Protocols\r\n")
	respKeys := make([]string, 0, len(resp.Header))
	for k := range resp.Header {
		respKeys = append(respKeys, k)
	}
	sort.Strings(respKeys)
	for _, k := range respKeys {
		if strings.EqualFold(k, "transfer-encoding") || strings.EqualFold(k, "content-length") {
			continue
		}
		for _, v := range resp.Header[k] {
			hs.WriteString(k + ": " + v + "\r\n")
		}
	}
	hs.WriteString("\r\n")
	if _, err := clientConn.Write(hs.Bytes()); err != nil {
		clientConn.Close()
		upRW.Close()
		return
	}

	var mu sync.Mutex
	var frames []capturedFrame
	var firstFrameNs atomic.Int64
	var c2sClose, s2cClose atomic.Bool
	appendFrame := func(direction string, f *WSFrame, offUs int64) {
		if firstFrameNs.Load() == 0 {
			firstFrameNs.CompareAndSwap(0, started.UnixNano()+offUs*1000)
		}
		meta := map[string]any{"fin": f.Fin, "opcode": int(f.Opcode), "masked": f.Masked}
		if f.Opcode == 8 {
			meta["close_code"] = WSCloseCode(f.Payload)
			if len(f.Payload) > 2 {
				meta["close_reason"] = truncateString(string(f.Payload[2:]), 256)
			}
		}
		mu.Lock()
		frames = append(frames, capturedFrame{Direction: direction, Kind: WSFrameKind(f.Opcode), OffsetUs: offUs, Payload: append([]byte(nil), f.Payload...), Meta: meta})
		mu.Unlock()
	}
	pump := func(direction string, src *bufio.Reader, dst io.Writer, onClose *atomic.Bool) error {
		for {
			fr, err := ReadWSFrame(src, MaxWSFramePayload)
			if err != nil {
				return err
			}
			offUs := time.Since(started).Microseconds()
			if _, err := dst.Write(fr.Raw); err != nil {
				return err
			}
			appendFrame(direction, fr, offUs)
			if fr.Opcode == 8 {
				onClose.Store(true)
				return nil
			}
		}
	}

	type pumpResult struct {
		dir string
		err error
	}
	results := make(chan pumpResult, 2)
	go func() {
		err := pump(model.DirC2S, clientBuf.Reader, upRW, &c2sClose)
		results <- pumpResult{model.DirC2S, err}
		if err != nil && !c2sClose.Load() {
			upRW.Close()
		}
	}()
	go func() {
		err := pump(model.DirS2C, bufio.NewReaderSize(upRW, 64*1024), clientConn, &s2cClose)
		results <- pumpResult{model.DirS2C, err}
		if err != nil && !s2cClose.Load() {
			clientConn.Close()
		}
	}()
	done := 0
	var firstErr error
	var timer *time.Timer
	for done < 2 {
		var res pumpResult
		select {
		case res = <-results:
			done++
			if res.err != nil && firstErr == nil {
				firstErr = res.err
			}
			if res.dir == model.DirC2S && res.err == nil {
				timer = time.AfterFunc(3*time.Second, func() { clientConn.Close(); upRW.Close() })
			}
			if res.dir == model.DirS2C && res.err == nil {
				timer = time.AfterFunc(3*time.Second, func() { clientConn.Close(); upRW.Close() })
			}
			if done == 1 && firstErr != nil {
				clientConn.Close()
				upRW.Close()
			}
		case <-time.After(30 * time.Second):
			clientConn.Close()
			upRW.Close()
			done = 2
		}
	}
	if timer != nil {
		timer.Stop()
	}
	clientConn.Close()
	upRW.Close()

	if !c2sClose.Load() || !s2cClose.Load() {
		if firstErr != nil && !errors.Is(firstErr, io.EOF) {
			ex.Error = "ws_reset: " + firstErr.Error()
		} else if !c2sClose.Load() {
			ex.Error = "client_disconnected"
		} else if !s2cClose.Load() {
			ex.Error = "upstream_reset"
		}
	}
	if t := firstFrameNs.Load(); t > 0 {
		ex.TTFTNs = t - started.UnixNano()
	}
	ex.DurationNs = time.Since(started).Nanoseconds()
	r.enqueue(recordJob{ex: ex, reqSpool: newSpool(), respSpool: newSpool(), frames: frames})
}

// ---- HTTPS MITM / forward proxy ----

type singleConnListener struct {
	conn     net.Conn
	accepted bool
	done     chan struct{}
	once     sync.Once
	mu       sync.Mutex
}

func newSingleConnListener(c net.Conn) *singleConnListener {
	return &singleConnListener{conn: c, done: make(chan struct{})}
}

func (l *singleConnListener) Accept() (net.Conn, error) {
	l.mu.Lock()
	if !l.accepted {
		l.accepted = true
		l.mu.Unlock()
		return &notifyConn{Conn: l.conn, closeFn: func() { l.once.Do(func() { close(l.done) }) }}, nil
	}
	l.mu.Unlock()
	<-l.done
	return nil, net.ErrClosed
}

func (l *singleConnListener) Close() error {
	l.once.Do(func() { close(l.done) })
	return nil
}

func (l *singleConnListener) Addr() net.Addr {
	if l.conn != nil {
		return l.conn.LocalAddr()
	}
	return &net.TCPAddr{}
}

type notifyConn struct {
	net.Conn
	closeFn func()
}

func (c *notifyConn) Close() error {
	err := c.Conn.Close()
	if c.closeFn != nil {
		c.closeFn()
	}
	return err
}

func (r *Recorder) handleConnect(w http.ResponseWriter, req *http.Request) {
	if r.upstream != nil {
		http.Error(w, `{"error":"connect_not_supported_in_reverse_proxy_mode"}`, http.StatusMethodNotAllowed)
		return
	}
	if r.ca == nil {
		http.Error(w, `{"error":"mitm_ca_not_configured"}`, http.StatusNotImplemented)
		return
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, `{"error":"connect_requires_http11"}`, http.StatusUpgradeRequired)
		return
	}
	conn, _, err := hj.Hijack()
	if err != nil {
		return
	}
	host := req.Host
	if host == "" {
		host = req.URL.Host
	}
	if _, _, err := net.SplitHostPort(host); err != nil {
		host += ":443"
	}
	if _, err := conn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n")); err != nil {
		conn.Close()
		return
	}
	tlsCfg := r.ca.TLSConfig().Clone()
	origGet := tlsCfg.GetCertificate
	tlsCfg.GetCertificate = func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
		if hello.ServerName == "" {
			h, _, _ := net.SplitHostPort(host)
			return r.ca.CertForHost(h)
		}
		return origGet(hello)
	}
	tlsConn := tls.Server(conn, tlsCfg)
	ln := newSingleConnListener(tlsConn)
	srv := &http.Server{
		Handler:           http.HandlerFunc(r.serve),
		ReadHeaderTimeout: 15 * time.Second,
		ErrorLog:          log.New(io.Discard, "", 0),
	}
	go func() {
		_ = srv.Serve(ln)
	}()
}

