package diff

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"golang.org/x/net/http2"

	"github.com/n44897162-eng/wiretwin/internal/codec"
	"github.com/n44897162-eng/wiretwin/internal/grpcproto"
	"github.com/n44897162-eng/wiretwin/internal/infer"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/reqopt"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

type sideMapper struct {
	toLive            map[string]string
	liveToPlaceholder map[string]string
}

func newSideMapper() *sideMapper {
	return &sideMapper{toLive: map[string]string{}, liveToPlaceholder: map[string]string{}}
}

func (m *sideMapper) add(recorded, live string) {
	if recorded == "" || live == "" {
		return
	}
	if recorded != live {
		m.toLive[recorded] = live
	}
	m.liveToPlaceholder[live] = "__wt_id_" + recorded + "__"
}

func sortedKeysByLen(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			return len(keys[i]) > len(keys[j])
		}
		return keys[i] < keys[j]
	})
	return keys
}

func (m *sideMapper) applyTextRaw(s string) string {
	if s == "" || len(m.toLive) == 0 {
		return s
	}
	for _, k := range sortedKeysByLen(m.toLive) {
		if len(k) < 2 {
			continue
		}
		s = strings.ReplaceAll(s, k, m.toLive[k])
	}
	return s
}

func (m *sideMapper) applyPath(p string) string {
	if len(m.toLive) == 0 {
		return p
	}
	parts := strings.Split(p, "/")
	for i, seg := range parts {
		if live, ok := m.toLive[seg]; ok {
			parts[i] = live
		} else {
			parts[i] = m.applyTextRaw(seg)
		}
	}
	return strings.Join(parts, "/")
}

func (m *sideMapper) applyQuery(q string) string {
	if q == "" || len(m.toLive) == 0 {
		return q
	}
	vals, err := url.ParseQuery(q)
	if err != nil {
		return m.applyTextRaw(q)
	}
	for k, vv := range vals {
		for i, v := range vv {
			if live, ok := m.toLive[v]; ok {
				vals[k][i] = live
			} else {
				vals[k][i] = m.applyTextRaw(v)
			}
		}
	}
	return vals.Encode()
}

func (m *sideMapper) applyJSON(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, vv := range x {
			out[k] = m.applyJSON(vv)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, vv := range x {
			out[i] = m.applyJSON(vv)
		}
		return out
	case string:
		if live, ok := m.toLive[x]; ok {
			return live
		}
		return m.applyTextRaw(x)
	case json.Number:
		s := x.String()
		if live, ok := m.toLive[s]; ok {
			if _, err := json.Number(live).Float64(); err == nil {
				return json.Number(live)
			}
			return live
		}
		return x
	default:
		return v
	}
}

func (m *sideMapper) applyBody(body []byte, contentType string) []byte {
	if len(body) == 0 {
		return body
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
		if v, ok := DecodeJSONUseNumber(trimmed); ok {
			mapped := m.applyJSON(v)
			if out, err := json.Marshal(mapped); err == nil {
				return out
			}
		}
	}
	ct := codec.MediaType(contentType)
	if ct == "application/x-www-form-urlencoded" {
		if vals, err := url.ParseQuery(string(trimmed)); err == nil {
			for k, vv := range vals {
				for i, v := range vv {
					if live, ok := m.toLive[v]; ok {
						vals[k][i] = live
					}
				}
			}
			return []byte(vals.Encode())
		}
	}
	return []byte(m.applyTextRaw(string(body)))
}

func (m *sideMapper) normalizeText(s string) string {
	if s == "" || len(m.liveToPlaceholder) == 0 {
		return s
	}
	for _, k := range sortedKeysByLen(m.liveToPlaceholder) {
		s = strings.ReplaceAll(s, k, m.liveToPlaceholder[k])
	}
	return s
}

func (m *sideMapper) normalizeJSON(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, vv := range x {
			out[k] = m.normalizeJSON(vv)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, vv := range x {
			out[i] = m.normalizeJSON(vv)
		}
		return out
	case string:
		return m.normalizeText(x)
	case json.Number:
		if ph, ok := m.liveToPlaceholder[x.String()]; ok {
			return ph
		}
		return x
	case float64:
		s := scalarString(x)
		if ph, ok := m.liveToPlaceholder[s]; ok {
			return ph
		}
		return x
	default:
		return v
	}
}

func mapIDKey(k string) bool {
	nk := infer.NormalizeKey(k)
	if nk == "id" {
		return true
	}
	if strings.HasSuffix(nk, "id") {
		switch nk {
		case "requestid", "traceid", "spanid", "correlationid", "sessionid":
			return false
		}
		return true
	}
	return false
}

func scalarPair(v any) (string, bool) {
	switch x := v.(type) {
	case string:
		return x, true
	case json.Number:
		return x.String(), true
	case float64:
		return scalarString(x), true
	case int:
		return fmt.Sprint(x), true
	case int64:
		return fmt.Sprint(x), true
	}
	return "", false
}

func (m *sideMapper) learn(recEx *model.Exchange, recBody []byte, live httpSideResult) {
	if live.Err != "" || live.Status < 200 || live.Status >= 300 {
		return
	}
	recVal, okR := DecodeJSONUseNumber(bytes.TrimSpace(recBody))
	liveVal, okL := DecodeJSONUseNumber(bytes.TrimSpace(live.Body))
	if okR && okL {
		rm, ok1 := recVal.(map[string]any)
		lm, ok2 := liveVal.(map[string]any)
		if ok1 && ok2 {
			hasRootID := false
			for k := range rm {
				if mapIDKey(k) {
					hasRootID = true
					break
				}
			}
			if hasRootID {
				m.learnWalk(rm, lm)
			}
		}
	}
	// Location header mapping.
	recLoc := headerFirst(recEx.ResponseHeaders, "Location")
	liveLoc := headerFirst(live.Headers, "Location")
	if recLoc != "" && liveLoc != "" {
		rs := strings.Split(strings.TrimRight(recLoc, "/"), "/")
		ls := strings.Split(strings.TrimRight(liveLoc, "/"), "/")
		if len(rs) > 0 && len(ls) > 0 && rs[len(rs)-1] != "" && ls[len(ls)-1] != "" {
			m.add(rs[len(rs)-1], ls[len(ls)-1])
		}
	}
}

func (m *sideMapper) learnWalk(rec, live any) {
	switch r := rec.(type) {
	case map[string]any:
		l, ok := live.(map[string]any)
		if !ok {
			return
		}
		for k, rv := range r {
			lv, exists := l[k]
			if !exists {
				continue
			}
			if mapIDKey(k) {
				rs, ok1 := scalarPair(rv)
				ls, ok2 := scalarPair(lv)
				if ok1 && ok2 && rs != "" && ls != "" {
					m.add(rs, ls)
				}
				continue
			}
			m.learnWalk(rv, lv)
		}
	case []any:
		l, ok := live.([]any)
		if !ok || len(l) != len(r) {
			return
		}
		for i := range r {
			m.learnWalk(r[i], l[i])
		}
	}
}

func headerFirst(h map[string][]string, name string) string {
	for k, vv := range h {
		if strings.EqualFold(k, name) && len(vv) > 0 {
			return vv[0]
		}
	}
	return ""
}

func headerValuesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

type httpSideResult struct {
	Status     int
	Headers    map[string][]string
	Body       []byte
	DurationMs float64
	TTFTMs     float64
	Err        string
}

var replayHopHeaders = map[string]bool{
	"connection": true, "proxy-connection": true, "keep-alive": true, "proxy-authenticate": true, "proxy-authorization": true,
	"te": true, "trailer": true, "transfer-encoding": true, "upgrade": true, "host": true, "content-length": true,
	"accept-encoding": true, "content-encoding": true,
}

func joinTargetURL(base *url.URL, ex *model.Exchange, mapper *sideMapper) (string, error) {
	u := *base
	basePath := strings.TrimSuffix(u.Path, "/")
	p := ex.Path
	if p == "" {
		p = "/"
	}
	p = mapper.applyPath(p)
	if basePath != "" {
		u.Path = basePath + "/" + strings.TrimPrefix(p, "/")
	} else {
		u.Path = p
	}
	u.RawPath = ""
	u.RawQuery = mapper.applyQuery(ex.Query)
	return u.String(), nil
}

const maxReplayBodyBytes = 64 << 20

func h2cHTTPClient() *http.Client {
	tr := &http2.Transport{
		AllowHTTP:         true,
		DisableCompression: true,
		DialTLSContext: func(ctx context.Context, network, addr string, cfg *tls.Config) (net.Conn, error) {
			return (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, network, addr)
		},
	}
	return &http.Client{
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func elapsedMs(start time.Time) float64 {
	ms := float64(time.Since(start).Nanoseconds()) / 1e6
	if ms <= 0 {
		// Coarse platform clocks (e.g. Windows ~0.5ms tick) can report zero for very fast local responses.
		return 0.001
	}
	return ms
}

func replayHTTP(ctx context.Context, client *http.Client, h2cClient *http.Client, target *url.URL, ex *model.Exchange, reqBody []byte, mapper *sideMapper, extraHeaders model.Headers) httpSideResult {
	var res httpSideResult
	targetURL, err := joinTargetURL(target, ex, mapper)
	if err != nil {
		res.Err = err.Error()
		return res
	}
	mappedBody := mapper.applyBody(reqBody, ex.RequestContentType)
	var bodyReader io.Reader
	if len(mappedBody) > 0 {
		bodyReader = bytes.NewReader(mappedBody)
	}
	req, err := http.NewRequestWithContext(ctx, ex.Method, targetURL, bodyReader)
	if err != nil {
		res.Err = err.Error()
		return res
	}
	for k, vv := range ex.RequestHeaders {
		lk := strings.ToLower(k)
		if replayHopHeaders[lk] || strings.HasPrefix(lk, "x-forwarded-") || strings.HasPrefix(lk, "sec-websocket") {
			continue
		}
		for _, v := range vv {
			req.Header.Add(k, mapper.applyTextRaw(v))
		}
	}
	reqopt.ApplyToHTTPHeader(req.Header, extraHeaders)
	if len(mappedBody) > 0 && req.Header.Get("Content-Type") == "" && ex.RequestContentType != "" {
		req.Header.Set("Content-Type", ex.RequestContentType)
	}
	if ex.Protocol == model.ProtoGRPC && req.Header.Get("Te") == "" {
		req.Header.Set("Te", "trailers")
	}
	reqClient := client
	if ex.Protocol == model.ProtoGRPC && target.Scheme == "http" && h2cClient != nil {
		reqClient = h2cClient
	}
	start := time.Now()
	resp, err := reqClient.Do(req)
	if err != nil {
		res.Err = err.Error()
		res.DurationMs = elapsedMs(start)
		return res
	}
	defer resp.Body.Close()
	res.Status = resp.StatusCode
	res.Headers = map[string][]string{}
	for k, vv := range resp.Header {
		res.Headers[k] = append([]string(nil), vv...)
	}
	buf := make([]byte, 16*1024)
	var out bytes.Buffer
	first := true
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if first {
				first = false
				res.TTFTMs = elapsedMs(start)
			}
			if out.Len()+n > maxReplayBodyBytes {
				res.Err = fmt.Sprintf("response body exceeds %d bytes", maxReplayBodyBytes)
				break
			}
			out.Write(buf[:n])
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			res.Err = rerr.Error()
			break
		}
	}
	res.Body = out.Bytes()
	res.DurationMs = elapsedMs(start)
	if res.Err == "" && first {
		res.TTFTMs = res.DurationMs
	}
	return res
}

// ---- WebSocket replay ----

type wsReplayResult struct {
	Messages  []wsMessage
	CloseCode int
	Err       string
}

type wsMessage struct {
	Type    int
	Payload []byte
}

func wsFrameIsHeartbeat(f *model.Frame) bool {
	if f == nil {
		return false
	}
	if hb, _ := f.Meta["heartbeat"].(bool); hb {
		return true
	}
	return f.Kind == model.FramePing || f.Kind == model.FramePong
}

func filterWSHeartbeats(msgs []wsMessage) []wsMessage {
	type sig struct {
		typ  int
		data string
	}
	counts := map[sig]int{}
	for _, m := range msgs {
		if (m.Type == websocket.TextMessage || m.Type == websocket.BinaryMessage) && len(m.Payload) > 0 && len(m.Payload) <= 64 {
			counts[sig{m.Type, string(m.Payload)}]++
		}
	}
	out := make([]wsMessage, 0, len(msgs))
	for _, m := range msgs {
		if (m.Type == websocket.TextMessage || m.Type == websocket.BinaryMessage) && len(m.Payload) > 0 && len(m.Payload) <= 64 && counts[sig{m.Type, string(m.Payload)}] >= 3 {
			continue
		}
		out = append(out, m)
	}
	return out
}

func loadWSClientMessages(store *storage.Store, ex *model.Exchange) ([]wsMessage, int) {
	frames, err := store.GetFrames(ex.ID)
	if err != nil {
		return nil, 0
	}
	var msgs []wsMessage
	expectedS2C := 0
	var curType int
	var curBuf []byte
	inMsg := false
	for _, f := range frames {
		if wsFrameIsHeartbeat(&f) {
			continue
		}
		if f.Direction == model.DirS2C && f.Kind != model.FrameClose {
			expectedS2C++
		}
		if f.Direction != model.DirC2S {
			continue
		}
		opcode := -1
		if v, ok := f.Meta["opcode"].(float64); ok {
			opcode = int(v)
		}
		if opcode < 0 {
			switch f.Kind {
			case model.FrameText:
				opcode = 1
			case model.FrameBinary:
				opcode = 2
			case model.FrameContinuation:
				opcode = 0
			}
		}
		if opcode != 0 && opcode != 1 && opcode != 2 {
			continue
		}
		payload := []byte{}
		if f.DataHash != "" {
			if b, err := store.GetBlob(f.DataHash); err == nil {
				payload = b
			}
		}
		if opcode == 0 {
			if inMsg {
				curBuf = append(curBuf, payload...)
			}
		} else {
			if inMsg {
				msgs = append(msgs, wsMessage{Type: curType, Payload: curBuf})
			}
			curType = opcode
			curBuf = append([]byte(nil), payload...)
			inMsg = true
		}
		fin := true
		if v, ok := f.Meta["fin"].(bool); ok {
			fin = v
		}
		if inMsg && fin {
			msgs = append(msgs, wsMessage{Type: curType, Payload: curBuf})
			inMsg = false
			curBuf = nil
		}
	}
	if inMsg {
		msgs = append(msgs, wsMessage{Type: curType, Payload: curBuf})
	}
	return msgs, expectedS2C
}

func replayWS(ctx context.Context, target *url.URL, ex *model.Exchange, msgs []wsMessage, expectedS2C int, extraHeaders model.Headers) wsReplayResult {
	var res wsReplayResult
	wsURL := *target
	if wsURL.Scheme == "https" {
		wsURL.Scheme = "wss"
	} else {
		wsURL.Scheme = "ws"
	}
	wsURL.Path = ex.Path
	wsURL.RawQuery = ex.Query
	dialer := *websocket.DefaultDialer
	dialer.HandshakeTimeout = 5 * time.Second
	dialHeaders := http.Header{}
	reqopt.ApplyToHTTPHeader(dialHeaders, extraHeaders)
	conn, _, err := dialer.DialContext(ctx, wsURL.String(), dialHeaders)
	if err != nil {
		res.Err = err.Error()
		return res
	}
	var mu sync.Mutex
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			mt, data, rerr := conn.ReadMessage()
			if rerr != nil {
				mu.Lock()
				var ce *websocket.CloseError
				if websocket.IsCloseError(rerr, websocket.CloseNormalClosure, websocket.CloseGoingAway, websocket.CloseNoStatusReceived, websocket.CloseAbnormalClosure, websocket.CloseInternalServerErr, websocket.CloseProtocolError, websocket.CloseUnsupportedData, websocket.CloseInvalidFramePayloadData, websocket.ClosePolicyViolation, websocket.CloseMessageTooBig, websocket.CloseMandatoryExtension, websocket.CloseServiceRestart, websocket.CloseTryAgainLater, websocket.CloseTLSHandshake) {
					ce, _ = rerr.(*websocket.CloseError)
					if ce != nil {
						res.CloseCode = ce.Code
					}
				}
				mu.Unlock()
				return
			}
			mu.Lock()
			res.Messages = append(res.Messages, wsMessage{Type: mt, Payload: append([]byte(nil), data...)})
			mu.Unlock()
		}
	}()
	for _, m := range msgs {
		_ = conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
		if werr := conn.WriteMessage(m.Type, m.Payload); werr != nil {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	// Wait briefly for broadcast messages to drain.
	deadline := time.Now().Add(150 * time.Millisecond)
	for time.Now().Before(deadline) {
		mu.Lock()
		n := len(res.Messages)
		mu.Unlock()
		select {
		case <-done:
			goto closed
		default:
		}
		if n >= expectedS2C {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "done"))
	select {
	case <-done:
	case <-time.After(700 * time.Millisecond):
		_ = conn.Close()
		<-done
	}
closed:
	_ = conn.Close()
	<-done
	mu.Lock()
	defer mu.Unlock()
	if res.CloseCode == 0 {
		// Peer closed TCP without a close frame.
		res.CloseCode = 1006
	}
	return res
}

// ---- Run orchestration ----

type httpRun struct {
	ex      *model.Exchange
	tmpl    string
	reqBody []byte
	aRounds []httpSideResult
	bRounds []httpSideResult
	aMaps   []*sideMapper
	bMaps   []*sideMapper
}

type wsRun struct {
	ex          *model.Exchange
	tmpl        string
	c2s         []wsMessage
	expectedS2C int
	aRes        wsReplayResult
	bRes        wsReplayResult
}

func makeFindingFor(ctx findingContext, category, path, msg string, a, b any, breaking bool) Finding {
	return makeFinding(ctx.ex, ctx.template, category, path, msg, compactForFinding(a), compactForFinding(b), breaking)
}

func compareHTTP(run *httpRun, resA, resB httpSideResult, mA, mB *sideMapper, nm *infer.NoiseModel, opts Options) (Comparison, []Finding) {
	ex := run.ex
	comp := Comparison{
		ExchangeSeq: ex.Seq, ExchangeID: ex.ID, Method: ex.Method, Path: ex.Path, Template: run.tmpl,
		Protocol: ex.Protocol, RequestPreview: truncatePreview(ex.RequestPreview), AStatus: resA.Status, BStatus: resB.Status,
	}
	ctx := findingContext{ex: ex, template: run.tmpl}
	var findings []Finding
	add := func(f Finding) { findings = append(findings, f) }

	if resA.Err != "" || resB.Err != "" {
		msg := "transport error"
		if resA.Err != "" {
			msg = "target A error: " + resA.Err
		}
		if resB.Err != "" {
			if resA.Err != "" {
				msg += "; target B error: " + resB.Err
			} else {
				msg = "target B error: " + resB.Err
			}
		}
		add(makeFindingFor(ctx, CatTransport, "transport", msg, resA.Err, resB.Err, true))
	}
	if resA.Status != resB.Status {
		add(makeFindingFor(ctx, CatStatusChange, "status", fmt.Sprintf("status code changed: %d → %d", resA.Status, resB.Status), resA.Status, resB.Status, true))
	}

	// Headers.
	type hdr struct {
		name string
		a, b []string
	}
	hdrMap := map[string]*hdr{}
	for k, vv := range resA.Headers {
		lk := strings.ToLower(k)
		if replayHopHeaders[lk] || lk == "content-length" || lk == "date" {
			if lk == "date" {
				// Date is noise-classified below like any dynamic header.
			} else {
				continue
			}
		}
		h := hdrMap[lk]
		if h == nil {
			h = &hdr{name: k}
			hdrMap[lk] = h
		}
		h.a = append([]string(nil), vv...)
	}
	for k, vv := range resB.Headers {
		lk := strings.ToLower(k)
		if replayHopHeaders[lk] || lk == "content-length" {
			continue
		}
		h := hdrMap[lk]
		if h == nil {
			h = &hdr{name: k}
			hdrMap[lk] = h
		}
		h.b = append([]string(nil), vv...)
	}
	hdrKeys := make([]string, 0, len(hdrMap))
	for k := range hdrMap {
		hdrKeys = append(hdrKeys, k)
	}
	sort.Strings(hdrKeys)
	for _, lk := range hdrKeys {
		h := hdrMap[lk]
		normA := make([]string, len(h.a))
		for i, v := range h.a {
			normA[i] = mA.normalizeText(v)
		}
		normB := make([]string, len(h.b))
		for i, v := range h.b {
			normB[i] = mB.normalizeText(v)
		}
		if headerValuesEqual(normA, normB) {
			continue
		}
		path := "header:" + h.name
		noiseFlag := false
		if r, ok := infer.RuleForPath(opts.Rules, path); ok {
			noiseFlag = r.Action == model.RuleIgnore
		} else if nm != nil && nm.IsVolatileHeader(h.name) {
			noiseFlag = true
		}
		msg := fmt.Sprintf("header %s changed", h.name)
		if noiseFlag {
			msg += " (noise-classified)"
		}
		f := makeFindingFor(ctx, CatHeaderChange, path, msg, normA, normB, true)
		f.NoiseClassified = noiseFlag
		add(f)
	}

	if ex.Protocol == model.ProtoGRPC {
		if frameFindings, handled := compareGRPCFrames(run, resA, resB, mA, mB, nm, opts, ctx, &comp); handled {
			findings = append(findings, frameFindings...)
			return comp, findings
		}
	}
	// gRPC: decode length-prefixed protobuf messages into canonical JSON when a schema is available.
	if ex.Protocol == model.ProtoGRPC && opts.ProtoSchema != nil {
		ja, oka := decodeGRPCBody(opts.ProtoSchema, ex.Path, resA.Body)
		jb, okb := decodeGRPCBody(opts.ProtoSchema, ex.Path, resB.Body)
		if oka || okb {
			if oka {
				resA.Body = ja
				resA.Headers = withJSONContentType(resA.Headers)
			}
			if okb {
				resB.Body = jb
				resB.Headers = withJSONContentType(resB.Headers)
			}
		}
	}
	// Body.
	ctA := headerFirst(resA.Headers, "Content-Type")
	ctB := headerFirst(resB.Headers, "Content-Type")
	isSSE := ex.Protocol == model.ProtoSSE || codec.MediaType(ctA) == "text/event-stream" || codec.MediaType(ctB) == "text/event-stream"
	if isSSE {
		sr := compareSSE(resA.Body, resB.Body, ctx, nm, opts.Epsilon)
		comp.HasStream = true
		comp.StreamDoneA = sr.DoneA
		comp.StreamDoneB = sr.DoneB
		comp.AText = sr.ContentA
		comp.BText = sr.ContentB
		comp.ABody = map[string]any{"content": sr.ContentA, "done": sr.DoneA, "meta": sr.MetaA, "events": sr.EventCountA}
		comp.BBody = map[string]any{"content": sr.ContentB, "done": sr.DoneB, "meta": sr.MetaB, "events": sr.EventCountB}
		findings = append(findings, sr.Findings...)
		findings = append(findings, compareLLM(ctx, resA, resB, nm, opts)...)
		return comp, findings
	}
	valA, okA := DecodeJSONUseNumber(bytes.TrimSpace(resA.Body))
	valB, okB := DecodeJSONUseNumber(bytes.TrimSpace(resB.Body))
	if okA && okB {
		normA := mA.normalizeJSON(valA)
		normB := mB.normalizeJSON(valB)
		comp.ABody = normA
		comp.BBody = normB
		findings = append(findings, CompareJSONValues(normA, normB, "$", nm, opts.Epsilon, ctx)...)
		findings = append(findings, compareLLM(ctx, resA, resB, nm, opts)...)
		return comp, findings
	}
	if !bytes.Equal(resA.Body, resB.Body) {
		binA := isBinaryPayload(resA.Body, ctA)
		binB := isBinaryPayload(resB.Body, ctB)
		if binA || binB || !isTextPayload(resA.Body, ctA) || !isTextPayload(resB.Body, ctB) {
			sa := payloadSummary(resA.Body)
			sb := payloadSummary(resB.Body)
			comp.ABody = sa
			comp.BBody = sb
			msg := fmt.Sprintf("binary payload differs (A %d bytes, B %d bytes)", len(resA.Body), len(resB.Body))
			if len(resA.Body) != len(resB.Body) {
				msg = fmt.Sprintf("binary payload length changed: %d → %d bytes", len(resA.Body), len(resB.Body))
			}
			add(makeFindingFor(ctx, CatBinary, "body", msg, sa, sb, true))
		} else {
			ta := mA.normalizeText(string(resA.Body))
			tb := mB.normalizeText(string(resB.Body))
			comp.AText = ta
			comp.BText = tb
			add(makeFindingFor(ctx, CatValueChange, "$.body", "response text differs", ta, tb, true))
		}
	} else {
		if okA {
			comp.ABody = mA.normalizeJSON(valA)
		} else {
			comp.AText = string(resA.Body)
		}
		comp.BBody = comp.ABody
		comp.BText = comp.AText
	}
	return comp, findings
}

func splitGRPCFrames(body []byte) ([][]byte, bool) {
	if len(body) == 0 {
		return nil, true
	}
	var out [][]byte
	rest := body
	for len(rest) > 0 {
		if len(rest) < 5 {
			return out, false
		}
		n := int(binary.BigEndian.Uint32(rest[1:5]))
		if n < 0 || n > 64*1024*1024 || 5+n > len(rest) {
			return out, false
		}
		out = append(out, append([]byte(nil), rest[:5+n]...))
		rest = rest[5+n:]
	}
	return out, true
}

func compareGRPCFrames(run *httpRun, resA, resB httpSideResult, mA, mB *sideMapper, nm *infer.NoiseModel, opts Options, ctx findingContext, comp *Comparison) ([]Finding, bool) {
	fa, okA := splitGRPCFrames(resA.Body)
	fb, okB := splitGRPCFrames(resB.Body)
	if len(fa) == 0 && len(fb) == 0 {
		return nil, false
	}
	// Preserve the existing unary JSON diff paths ($.field) when a schema is present.
	if opts.ProtoSchema != nil && okA && okB && len(fa) <= 1 && len(fb) <= 1 {
		return nil, false
	}
	var findings []Finding
	frameVals := func(frames [][]byte, mapper *sideMapper) []any {
		vals := make([]any, 0, len(frames))
		for _, f := range frames {
			if opts.ProtoSchema != nil {
				if jb, ok := decodeGRPCBody(opts.ProtoSchema, run.ex.Path, f); ok {
					if v, vok := DecodeJSONUseNumber(bytes.TrimSpace(jb)); vok {
						if mapper != nil {
							v = mapper.normalizeJSON(v)
						}
						vals = append(vals, v)
						continue
					}
				}
			}
			vals = append(vals, payloadSummary(f))
		}
		return vals
	}
	c2sCount := 0
	if run != nil && len(run.reqBody) > 0 {
		if cf, ok := splitGRPCFrames(run.reqBody); ok {
			c2sCount = len(cf)
		}
	}
	comp.HasStream = true
	comp.ABody = map[string]any{"direction": "s2c", "frame_count": len(fa), "c2s_frame_count": c2sCount, "frames": frameVals(fa, mA)}
	comp.BBody = map[string]any{"direction": "s2c", "frame_count": len(fb), "c2s_frame_count": c2sCount, "frames": frameVals(fb, mB)}
	if len(fa) != len(fb) {
		findings = append(findings, makeFindingFor(ctx, CatSchemaBreak, "$.grpc.frames",
			fmt.Sprintf("gRPC response frame count changed: %d → %d", len(fa), len(fb)), len(fa), len(fb), true))
	}
	minN := len(fa)
	if len(fb) < minN {
		minN = len(fb)
	}
	for i := 0; i < minN; i++ {
		path := fmt.Sprintf("$.grpc.frames[%d]", i)
		var va, vb any
		jsonA, jsonB := false, false
		if opts.ProtoSchema != nil {
			if jb, ok := decodeGRPCBody(opts.ProtoSchema, run.ex.Path, fa[i]); ok {
				if v, vok := DecodeJSONUseNumber(bytes.TrimSpace(jb)); vok {
					if mA != nil {
						v = mA.normalizeJSON(v)
					}
					va, jsonA = v, true
				}
			}
			if jb, ok := decodeGRPCBody(opts.ProtoSchema, run.ex.Path, fb[i]); ok {
				if v, vok := DecodeJSONUseNumber(bytes.TrimSpace(jb)); vok {
					if mB != nil {
						v = mB.normalizeJSON(v)
					}
					vb, jsonB = v, true
				}
			}
		}
		if jsonA && jsonB {
			findings = append(findings, CompareJSONValues(va, vb, path, nm, opts.Epsilon, ctx)...)
			continue
		}
		if !bytes.Equal(fa[i], fb[i]) {
			msg := fmt.Sprintf("gRPC response frame %d differs (A %d bytes, B %d bytes)", i, len(fa[i]), len(fb[i]))
			findings = append(findings, makeFindingFor(ctx, CatBinary, path, msg, payloadSummary(fa[i]), payloadSummary(fb[i]), true))
		}
	}
	return findings, true
}

func decodeGRPCBody(schema *grpcproto.Schema, methodPath string, body []byte) ([]byte, bool) {
	if len(body) == 0 {
		return []byte("null"), true
	}
	jb, _, _, err := grpcproto.DecodeBodyToJSONDirection(schema, methodPath, "response", body)
	if err != nil || len(jb) == 0 {
		return nil, false
	}
	return jb, true
}

func withJSONContentType(h map[string][]string) map[string][]string {
	out := make(map[string][]string, len(h)+1)
	for k, vv := range h {
		if strings.EqualFold(k, "Content-Type") {
			continue
		}
		out[k] = vv
	}
	out["Content-Type"] = []string{"application/json"}
	return out
}

func isBinaryPayload(body []byte, ct string) bool {
	if len(body) == 0 {
		return false
	}
	if codec.IsBinary(ct) {
		return true
	}
	return !isValidUTF8Bytes(body)
}

func isValidUTF8Bytes(b []byte) bool { return utf8ValidSimple(b) }

func utf8ValidSimple(b []byte) bool {
	for len(b) > 0 {
		if b[0] < 0x80 {
			b = b[1:]
			continue
		}
		n := 0
		switch {
		case b[0]&0xE0 == 0xC0:
			n = 2
		case b[0]&0xF0 == 0xE0:
			n = 3
		case b[0]&0xF8 == 0xF0:
			n = 4
		default:
			return false
		}
		if len(b) < n {
			return false
		}
		for i := 1; i < n; i++ {
			if b[i]&0xC0 != 0x80 {
				return false
			}
		}
		b = b[n:]
	}
	return true
}

func isTextPayload(body []byte, ct string) bool {
	if len(body) == 0 {
		return true
	}
	if codec.IsBinary(ct) {
		return false
	}
	if codec.IsTextual(ct) {
		return utf8ValidSimple(body)
	}
	return utf8ValidSimple(body) && json.Valid(body)
}

func payloadSummary(body []byte) map[string]any {
	sum := sha256.Sum256(body)
	return map[string]any{"size": len(body), "sha256": hex.EncodeToString(sum[:]), "magic": codec.SniffMagic(body)}
}

func wsMessageSummary(m wsMessage) map[string]any {
	sum := sha256.Sum256(m.Payload)
	out := map[string]any{"size": len(m.Payload), "sha256": hex.EncodeToString(sum[:])}
	if m.Type == websocket.TextMessage {
		out["type"] = "text"
		out["text"] = string(m.Payload)
		if v, ok := DecodeJSONUseNumber(m.Payload); ok {
			out["json"] = v
		}
	} else {
		out["type"] = "binary"
		out["magic"] = codec.SniffMagic(m.Payload)
	}
	return out
}

func compareWS(run *wsRun, nm *infer.NoiseModel, opts Options) (Comparison, []Finding) {
	ex := run.ex
	a, b := run.aRes, run.bRes
	a.Messages = filterWSHeartbeats(a.Messages)
	b.Messages = filterWSHeartbeats(b.Messages)
	comp := Comparison{
		ExchangeSeq: ex.Seq, ExchangeID: ex.ID, Method: ex.Method, Path: ex.Path, Template: run.tmpl,
		Protocol: model.ProtoWS, RequestPreview: truncatePreview(ex.RequestPreview), AStatus: 101, BStatus: 101,
	}
	ctx := findingContext{ex: ex, template: run.tmpl}
	var findings []Finding
	add := func(f Finding) { findings = append(findings, f) }
	summaries := func(r wsReplayResult) []map[string]any {
		out := make([]map[string]any, 0, len(r.Messages))
		for _, m := range r.Messages {
			out = append(out, wsMessageSummary(m))
		}
		return out
	}
	comp.ABody = map[string]any{"messages": summaries(a), "close_code": a.CloseCode}
	comp.BBody = map[string]any{"messages": summaries(b), "close_code": b.CloseCode}
	if a.Err != "" || b.Err != "" {
		msg := "websocket replay error"
		if a.Err != "" {
			msg = "target A error: " + a.Err
		}
		if b.Err != "" {
			if a.Err != "" {
				msg += "; target B error: " + b.Err
			} else {
				msg = "target B error: " + b.Err
			}
		}
		add(makeFindingFor(ctx, CatTransport, "transport", msg, a.Err, b.Err, true))
	}
	if a.CloseCode != b.CloseCode {
		add(makeFindingFor(ctx, CatWSClose, "ws:close_code", fmt.Sprintf("WebSocket close code changed: %d → %d", a.CloseCode, b.CloseCode), a.CloseCode, b.CloseCode, true))
	}
	maxN := len(a.Messages)
	if len(b.Messages) > maxN {
		maxN = len(b.Messages)
	}
	for i := 0; i < maxN; i++ {
		if i >= len(a.Messages) {
			add(makeFindingFor(ctx, CatFieldAdded, fmt.Sprintf("ws:messages[%d]", i), "extra WebSocket server frame in B", nil, wsMessageSummary(b.Messages[i]), false))
			continue
		}
		if i >= len(b.Messages) {
			add(makeFindingFor(ctx, CatSchemaBreak, fmt.Sprintf("ws:messages[%d]", i), "WebSocket server frame missing in B (connection closed early)", wsMessageSummary(a.Messages[i]), nil, true))
			continue
		}
		ma, mb := a.Messages[i], b.Messages[i]
		if ma.Type != mb.Type {
			add(makeFindingFor(ctx, CatSchemaBreak, fmt.Sprintf("ws:messages[%d]", i), "WebSocket frame type changed", wsMessageSummary(ma), wsMessageSummary(mb), true))
			continue
		}
		if ma.Type == websocket.BinaryMessage {
			if !bytes.Equal(ma.Payload, mb.Payload) {
				sa, sb := payloadSummary(ma.Payload), payloadSummary(mb.Payload)
				msg := fmt.Sprintf("binary WebSocket frame differs (A %d bytes, B %d bytes)", len(ma.Payload), len(mb.Payload))
				if len(ma.Payload) != len(mb.Payload) {
					msg = fmt.Sprintf("binary WebSocket frame truncated: %d → %d bytes", len(ma.Payload), len(mb.Payload))
				}
				add(makeFindingFor(ctx, CatWSBinary, fmt.Sprintf("ws:messages[%d]", i), msg, sa, sb, true))
			}
			continue
		}
		va, okA := DecodeJSONUseNumber(ma.Payload)
		vb, okB := DecodeJSONUseNumber(mb.Payload)
		if okA && okB {
			findings = append(findings, CompareJSONValues(va, vb, fmt.Sprintf("$.ws[%d]", i), nm, opts.Epsilon, ctx)...)
			continue
		}
		ta, tb := string(ma.Payload), string(mb.Payload)
		if ta != tb {
			add(makeFindingFor(ctx, CatValueChange, fmt.Sprintf("$.ws[%d].text", i), "WebSocket text frame differs", ta, tb, true))
		}
	}
	return comp, findings
}

type latAgg struct {
	kind     string
	scope    string
	method   string
	template string
	path     string
	a, b     []float64
}

func computeLatency(runs []*httpRun, opts Options) ([]LatencyStat, []Finding) {
	aggs := map[string]*latAgg{}
	getAgg := func(key, kind, scope, method, template, path string) *latAgg {
		a := aggs[key]
		if a == nil {
			a = &latAgg{kind: kind, scope: scope, method: method, template: template, path: path}
			aggs[key] = a
		}
		return a
	}
	for _, run := range runs {
		tmpl := run.tmpl
		ex := run.ex
		isSSE := ex.Protocol == model.ProtoSSE
		for r := 0; r < opts.Rounds; r++ {
			if r >= len(run.aRounds) || r >= len(run.bRounds) {
				break
			}
			ra, rb := run.aRounds[r], run.bRounds[r]
			if ra.Err == "" && rb.Err == "" && ra.DurationMs > 0 && rb.DurationMs > 0 {
				key := "latency|template|" + ex.Method + "|" + tmpl
				agg := getAgg(key, "latency", "template", ex.Method, tmpl, tmpl)
				agg.a = append(agg.a, ra.DurationMs)
				agg.b = append(agg.b, rb.DurationMs)
				if ex.Path != tmpl {
					keyC := "latency|concrete|" + ex.Method + "|" + ex.Path
					aggC := getAgg(keyC, "latency", "concrete", ex.Method, tmpl, ex.Path)
					aggC.a = append(aggC.a, ra.DurationMs)
					aggC.b = append(aggC.b, rb.DurationMs)
				}
			}
			if isSSE && ra.Err == "" && rb.Err == "" && ra.TTFTMs > 0 && rb.TTFTMs > 0 {
				key := "ttft|template|" + ex.Method + "|" + tmpl
				agg := getAgg(key, "ttft", "template", ex.Method, tmpl, tmpl)
				agg.a = append(agg.a, ra.TTFTMs)
				agg.b = append(agg.b, rb.TTFTMs)
				if ex.Path != tmpl {
					keyC := "ttft|concrete|" + ex.Method + "|" + ex.Path
					aggC := getAgg(keyC, "ttft", "concrete", ex.Method, tmpl, ex.Path)
					aggC.a = append(aggC.a, ra.TTFTMs)
					aggC.b = append(aggC.b, rb.TTFTMs)
				}
			}
		}
	}
	keys := make([]string, 0, len(aggs))
	for k := range aggs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var stats []LatencyStat
	var findings []Finding
	for _, k := range keys {
		agg := aggs[k]
		if len(agg.a) < 4 || len(agg.b) < 4 {
			continue
		}
		u, p := MannWhitneyU(agg.a, agg.b)
		p50a, p50b := median(agg.a), median(agg.b)
		p95a, p95b := Percentile(agg.a, 95), Percentile(agg.b, 95)
		delta := p95b - p95a
		threshold := opts.LatencyThresholdMs
		kindLabel := "latency"
		cat := CatLatency
		if agg.kind == "ttft" {
			threshold = opts.TTFTThresholdMs
			kindLabel = "ttft"
			cat = CatTTFT
		}
		significant := p < 0.05 && delta >= threshold
		scopeLabel := agg.scope
		statID := findingID(0, "stat", k, fmt.Sprintf("%s|%s", agg.template, agg.path))
		stat := LatencyStat{
			ID: statID, Scope: scopeLabel, Kind: agg.kind, Method: agg.method, Template: agg.template, Path: agg.path,
			NA: len(agg.a), NB: len(agg.b), P50A: roundTo(p50a, 3), P50B: roundTo(p50b, 3), P95A: roundTo(p95a, 3), P95B: roundTo(p95b, 3),
			DeltaP95: roundTo(delta, 3), U: u, P: p, Significant: significant, ThresholdMs: threshold,
		}
		if significant {
			label := fmt.Sprintf("%s:p95:%s %s", kindLabel, agg.method, agg.path)
			msg := fmt.Sprintf("P95 %s increased by +%.1fms (A %.1fms → B %.1fms, p=%.4f, n=%d/%d)", kindLabel, delta, p95a, p95b, p, len(agg.a), len(agg.b))
			if agg.kind == "ttft" {
				msg = fmt.Sprintf("P95 TTFT increased by +%.1fms (A %.1fms → B %.1fms, p=%.4f, n=%d/%d)", delta, p95a, p95b, p, len(agg.a), len(agg.b))
			}
			f := makeFinding(nil, agg.template, cat, label, msg, roundTo(p95a, 2), roundTo(p95b, 2), false)
			f.Method = agg.method
			f.RequestPath = agg.path
			f.Latency = true
			f.Source = "latency"
			f.Severity = "high"
			f.Breaking = false
			stat.FindingID = f.ID
			findings = append(findings, f)
		}
		stats = append(stats, stat)
	}
	return stats, findings
}

func Run(store *storage.Store, sessionID string, opts Options) (*Result, error) {
	opts, err := normalizeOptions(opts)
	if err != nil {
		return nil, err
	}
	sess, err := requireSession(store, sessionID)
	if err != nil {
		return nil, err
	}
	exchanges, reqBodies, respBodies, err := infer.LoadSessionData(store, sess.ID)
	if err != nil {
		return nil, err
	}
	analysis, err := store.GetAnalysis(sess.ID)
	if err != nil {
		return nil, err
	}
	if analysis == nil {
		analysis, err = infer.AnalyzeAndSave(store, sess.ID, opts.Rules)
		if err != nil {
			return nil, err
		}
	}
	tmplByEx := infer.AnalysisEndpointMap(analysis)
	for _, ex := range exchanges {
		if ex.Template == "" {
			ex.Template = tmplByEx[ex.ID]
		}
		if ex.Template == "" {
			ex.Template = ex.Path
		}
	}
	var httpRuns []*httpRun
	var wsRuns []*wsRun
	skippedUnsafe := 0
	for _, ex := range exchanges {
		if opts.SafeOnly && !reqopt.IsSafeOrAllowed(ex.Method, ex.Path, opts.AllowPaths) {
			skippedUnsafe++
			continue
		}
		tmpl := tmplByEx[ex.ID]
		if tmpl == "" {
			tmpl = ex.Template
		}
		if ex.Protocol == model.ProtoWS {
			msgs, exp := loadWSClientMessages(store, ex)
			wsRuns = append(wsRuns, &wsRun{ex: ex, tmpl: tmpl, c2s: msgs, expectedS2C: exp})
		} else {
			httpRuns = append(httpRuns, &httpRun{ex: ex, tmpl: tmpl, reqBody: reqBodies[ex.ID], aMaps: make([]*sideMapper, opts.Rounds), bMaps: make([]*sideMapper, opts.Rounds)})
		}
	}
	targetA, _ := ValidateTarget(opts.TargetA)
	targetB, _ := ValidateTarget(opts.TargetB)
	clientA := httpClient(opts.Timeout)
	clientB := httpClient(opts.Timeout)
	h2cClient := h2cHTTPClient()
	defer clientA.CloseIdleConnections()
	defer clientB.CloseIdleConnections()
	defer h2cClient.CloseIdleConnections()

	runHook := func(kind, command string, round int) error {
		if strings.TrimSpace(command) == "" {
			return nil
		}
		env := map[string]string{
			"WIRETWIN_ROUND":    fmt.Sprintf("%d", round+1),
			"WIRETWIN_TARGET_A": opts.TargetA, "WIRETWIN_TARGET_B": opts.TargetB,
		}
		if _, err := reqopt.RunCommand(command, env, opts.HookTimeout); err != nil {
			return fmt.Errorf("%s hook (round %d): %w", kind, round+1, err)
		}
		return nil
	}
	for round := 0; round < opts.Rounds; round++ {
		if err := runHook("before-round", opts.BeforeRound, round); err != nil {
			return nil, err
		}
		mA, mB := newSideMapper(), newSideMapper()
		for _, run := range httpRuns {
			doA := func() {
				ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
				res := replayHTTP(ctx, clientA, h2cClient, targetA, run.ex, run.reqBody, mA, opts.ExtraHeaders)
				cancel()
				mA.learn(run.ex, respBodies[run.ex.ID], res)
				run.aRounds = append(run.aRounds, res)
			}
			doB := func() {
				ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
				res := replayHTTP(ctx, clientB, h2cClient, targetB, run.ex, run.reqBody, mB, opts.ExtraHeaders)
				cancel()
				mB.learn(run.ex, respBodies[run.ex.ID], res)
				run.bRounds = append(run.bRounds, res)
			}
			if round%2 == 0 {
				doA()
				doB()
			} else {
				doB()
				doA()
			}
		}
		for _, run := range httpRuns {
			run.aMaps[round] = mA
			run.bMaps[round] = mB
		}
		if round == 0 {
			for _, run := range wsRuns {
				ctxA, cancelA := context.WithTimeout(context.Background(), opts.Timeout)
				run.aRes = replayWS(ctxA, targetA, run.ex, run.c2s, run.expectedS2C, opts.ExtraHeaders)
				cancelA()
				ctxB, cancelB := context.WithTimeout(context.Background(), opts.Timeout)
				run.bRes = replayWS(ctxB, targetB, run.ex, run.c2s, run.expectedS2C, opts.ExtraHeaders)
				cancelB()
			}
		}
		if err := runHook("after-round", opts.AfterRound, round); err != nil {
			return nil, err
		}
	}

	// Multi-sample noise classification over A samples (and WS server frames).
	var synthEx []*model.Exchange
	synthBodies := map[int64][]byte{}
	synthID := int64(1)
	for _, run := range httpRuns {
		for _, res := range run.aRounds {
			if res.Err != "" || len(res.Body) == 0 {
				continue
			}
			body := res.Body
			ct := headerFirst(res.Headers, "Content-Type")
			if ct == "" {
				ct = run.ex.ResponseContentType
			}
			proto := run.ex.Protocol
			if proto == model.ProtoSSE || codec.MediaType(ct) == "text/event-stream" {
				proto = model.ProtoSSE
			}
			if proto == model.ProtoGRPC && opts.ProtoSchema != nil {
				if jb, ok := decodeGRPCBody(opts.ProtoSchema, run.ex.Path, res.Body); ok && len(jb) > 0 {
					body = jb
					ct = "application/json"
				}
			}
			se := &model.Exchange{
				ID: synthID, Method: run.ex.Method, Template: run.tmpl, Path: run.ex.Path, Query: run.ex.Query,
				RequestBodyHash: run.ex.RequestBodyHash, ResponseContentType: ct, Protocol: proto, Status: res.Status,
				ResponseHeaders: model.Headers(res.Headers),
			}
			synthEx = append(synthEx, se)
			synthBodies[synthID] = body
			synthID++
		}
	}
	for _, run := range wsRuns {
		se := &model.Exchange{ID: synthID, Method: run.ex.Method, Template: run.tmpl, Path: run.ex.Path, Query: run.ex.Query, Protocol: model.ProtoWS, ResponseContentType: "application/json"}
		for _, m := range run.aRes.Messages {
			if m.Type == websocket.TextMessage {
				se.Frames = append(se.Frames, model.Frame{Direction: model.DirS2C, Kind: model.FrameText, Text: string(m.Payload)})
			}
		}
		synthEx = append(synthEx, se)
		synthID++
	}
	baseNoise := infer.ClassifyNoise(synthEx, synthBodies, nil)
	nm := baseNoise.WithRules(opts.Rules)

	var comparisons []Comparison
	var allFindings []Finding
	for _, run := range httpRuns {
		comp, fs := compareHTTP(run, run.aRounds[0], run.bRounds[0], run.aMaps[0], run.bMaps[0], &nm, opts)
		dursA := make([]float64, 0, len(run.aRounds))
		dursB := make([]float64, 0, len(run.bRounds))
		var ttftA, ttftB []float64
		for r := range run.aRounds {
			if run.aRounds[r].Err == "" && run.aRounds[r].DurationMs > 0 {
				dursA = append(dursA, roundTo(run.aRounds[r].DurationMs, 3))
			}
			if r < len(run.bRounds) && run.bRounds[r].Err == "" && run.bRounds[r].DurationMs > 0 {
				dursB = append(dursB, roundTo(run.bRounds[r].DurationMs, 3))
			}
			if run.ex.Protocol == model.ProtoSSE {
				if r < len(run.aRounds) && run.aRounds[r].TTFTMs > 0 {
					ttftA = append(ttftA, roundTo(run.aRounds[r].TTFTMs, 3))
				}
				if r < len(run.bRounds) && run.bRounds[r].TTFTMs > 0 {
					ttftB = append(ttftB, roundTo(run.bRounds[r].TTFTMs, 3))
				}
			}
		}
		comp.SamplesDurationA, comp.SamplesDurationB = dursA, dursB
		comp.MedianDurationA, comp.MedianDurationB = roundTo(median(dursA), 3), roundTo(median(dursB), 3)
		if len(ttftA) > 0 || len(ttftB) > 0 {
			comp.SamplesTTFTA, comp.SamplesTTFTB = ttftA, ttftB
			comp.MedianTTFTA, comp.MedianTTFTB = roundTo(median(ttftA), 3), roundTo(median(ttftB), 3)
		}
		comparisons = append(comparisons, comp)
		allFindings = append(allFindings, fs...)
		allFindings = append(allFindings, compareLLMTokensP95(run, opts)...)
	}
	for _, run := range wsRuns {
		comp, fs := compareWS(run, &nm, opts)
		comparisons = append(comparisons, comp)
		allFindings = append(allFindings, fs...)
	}
	latStats, latFindings := computeLatency(httpRuns, opts)
	allFindings = append(allFindings, latFindings...)
	sort.SliceStable(comparisons, func(i, j int) bool { return comparisons[i].ExchangeSeq < comparisons[j].ExchangeSeq })
	allFindings = dedupeFindings(allFindings)

	res := &Result{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339), SessionID: sess.ID, SessionName: sess.Name,
		TargetA: opts.TargetA, TargetB: opts.TargetB, Rounds: opts.Rounds,
		LatencyThresholdMs: opts.LatencyThresholdMs, TTFTThresholdMs: opts.TTFTThresholdMs, TokenThresholdPct: opts.TokenThresholdPct, Epsilon: opts.Epsilon,
		Comparisons: comparisons, AllFindings: allFindings, Latency: latStats,
		NoiseFields: baseNoise.Fields, NoiseHeaders: baseNoise.Headers, Rules: opts.Rules,
		SafeOnly: opts.SafeOnly, SkippedUnsafe: skippedUnsafe,
		Notes: []string{
			"SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.",
			"Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.",
			"Generated resource IDs are mapped per round and normalized before semantic comparison.",
			"Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.",
		},
	}
	if opts.SafeOnly {
		res.Notes = append(res.Notes, fmt.Sprintf("Safe-only mode skipped %d unsafe exchange(s); only GET/HEAD/OPTIONS and --allow-path matches were replayed.", skippedUnsafe))
	}
	Recompute(res, opts.Rules)
	return res, nil
}
