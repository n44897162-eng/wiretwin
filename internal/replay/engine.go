package replay

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/textproto"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"wiretwin/internal/infer"
	"wiretwin/internal/model"
	"wiretwin/internal/proxy"
	"wiretwin/internal/storage"
)

type Response struct {
	Status      int
	Headers     model.Headers
	Body        []byte
	JSON        any
	IsSSE       bool
	SSEFrames   [][]byte
	Protocol    string
	Template    string
	EndpointKey string
	Fallback    string
}

type routeSeg struct {
	literal string
	param   string
}

type sampleResp struct {
	ex           *model.Exchange
	status       int
	headers      model.Headers
	cleanHeaders model.Headers
	body         []byte
	jsonVal      any
	jsonMap      map[string]any
	frames       [][]byte
	wsFrames     []WSFrameRec
	sseFrames    [][]byte
	sseBody      []byte
	sseHeaders   model.Headers
}

type WSFrameRec struct {
	Direction string
	Kind      string
	Opcode    int
	Payload   []byte
}

type route struct {
	key         string
	method      string
	template    string
	protocol    string
	graphqlOp   string
	graphqlHash string
	graphqlPath string
	segs        []routeSeg
	paramOrder  []string
	staticCount int
	order       int
	samples     []*sampleResp
	canonical   *sampleResp
	success     *sampleResp
	create      *sampleResp
	errorSample *sampleResp
	notFound    *sampleResp
	deleteOK    *sampleResp
	rootIDKey   string
	wsScript    *WSScript
	recordedGET map[string]*sampleResp
}

type WSScript struct {
	Frames []WSFrameRec
}

type Instance struct {
	ID         string
	RecordedID string
	Template   string
	Endpoint   string
	Data       map[string]any
	Status     string
	Deleted    bool
	Seq        int64
	Subst      map[string]string
}

type Engine struct {
	store     *storage.Store
	sessionID string
	analysis  *model.Analysis
	routes    []*route
	gqlRoutes []*route
	wsRoutes  []*route
	instances map[string]*Instance
	mu        sync.RWMutex
	counter   atomic.Uint64
	seed      atomic.Int64
	strict    bool
	created   atomic.Int64
}

func splitPath(p string) []string {
	p = strings.Trim(p, "/")
	if p == "" {
		return nil
	}
	parts := strings.Split(p, "/")
	out := make([]string, 0, len(parts))
	for _, s := range parts {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func NewEngine(store *storage.Store, sessionID string, seed int64, strict bool) (*Engine, error) {
	if seed == 0 {
		seed = 42
	}
	exchanges, err := store.ListExchanges(sessionID)
	if err != nil {
		return nil, err
	}
	analysis, err := store.GetAnalysis(sessionID)
	if err != nil {
		return nil, err
	}
	if analysis == nil {
		analysis, err = infer.AnalyzeAndSave(store, sessionID, nil)
		if err != nil {
			return nil, err
		}
	}
	exByID := map[int64]*model.Exchange{}
	for _, ex := range exchanges {
		exByID[ex.ID] = ex
	}
	e := &Engine{
		store: store, sessionID: sessionID, analysis: analysis, instances: map[string]*Instance{}, strict: strict,
	}
	e.seed.Store(seed)

	for order, ep := range analysis.Endpoints {
		r := &route{
			key: ep.Key, method: ep.Method, template: ep.Template, protocol: ep.Protocol,
			graphqlOp: ep.GraphQLOp, graphqlHash: ep.GraphQLHash, order: order,
		}
		isGQL := ep.Protocol == model.ProtoGraphQL || ep.GraphQLHash != ""
		if isGQL {
			r.protocol = model.ProtoGraphQL
		}
		ids := append([]int64(nil), ep.ExchangeIDs...)
		sort.Slice(ids, func(i, j int) bool {
			a, b := exByID[ids[i]], exByID[ids[j]]
			if a == nil || b == nil {
				return ids[i] < ids[j]
			}
			return a.Seq < b.Seq
		})
		for _, id := range ids {
			ex := exByID[id]
			if ex == nil {
				continue
			}
			if isGQL && r.graphqlPath == "" {
				r.graphqlPath = ex.Path
			}
			sr, err := e.loadSample(ex)
			if err != nil {
				continue
			}
			r.samples = append(r.samples, sr)
		}
		if len(r.samples) == 0 {
			continue
		}
		if isGQL {
			r.segs = parseRouteSegs(r.graphqlPath)
			for _, s := range r.segs {
				if s.param == "" {
					r.staticCount++
				}
			}
			e.gqlRoutes = append(e.gqlRoutes, r)
		} else {
			r.segs = parseRouteSegs(ep.Template)
			for _, s := range r.segs {
				if s.param == "" {
					r.staticCount++
				} else {
					r.paramOrder = append(r.paramOrder, s.param)
				}
			}
			if r.protocol == model.ProtoWS {
				e.wsRoutes = append(e.wsRoutes, r)
			}
			e.routes = append(e.routes, r)
		}
		e.prepareSamples(r)
		if len(r.paramOrder) > 0 {
			r.recordedGET = map[string]*sampleResp{}
			for _, sr := range r.samples {
				if sr.ex == nil || sr.ex.Method != http.MethodGet {
					continue
				}
				key := strings.TrimSuffix(sr.ex.Path, "/")
				if key == "" {
					key = "/"
				}
				if _, exists := r.recordedGET[key]; !exists {
					r.recordedGET[key] = sr
				}
			}
		}
	}
	sort.SliceStable(e.routes, func(i, j int) bool {
		if e.routes[i].staticCount != e.routes[j].staticCount {
			return e.routes[i].staticCount > e.routes[j].staticCount
		}
		return e.routes[i].order < e.routes[j].order
	})
	sort.SliceStable(e.gqlRoutes, func(i, j int) bool { return e.gqlRoutes[i].order < e.gqlRoutes[j].order })
	return e, nil
}

func parseRouteSegs(template string) []routeSeg {
	parts := splitPath(template)
	out := make([]routeSeg, 0, len(parts))
	for _, p := range parts {
		if strings.HasPrefix(p, "{") && strings.HasSuffix(p, "}") && len(p) > 2 {
			out = append(out, routeSeg{param: strings.Trim(p, "{}")})
		} else {
			out = append(out, routeSeg{literal: p})
		}
	}
	return out
}

func (e *Engine) loadSample(ex *model.Exchange) (*sampleResp, error) {
	body, _ := infer.DecodeExchangeBody(e.store, ex, false)
	sr := &sampleResp{ex: ex, status: ex.Status, headers: ex.ResponseHeaders.Clone(), body: body}
	if sr.headers == nil {
		sr.headers = model.Headers{}
	}
	frames, _ := e.store.GetFrames(ex.ID)
	if len(frames) > 0 {
		for _, f := range frames {
			var payload []byte
			if f.DataHash != "" {
				if b, err := e.store.GetBlob(f.DataHash); err == nil {
					payload = b
				}
			}
			if ex.Protocol == model.ProtoSSE {
				if f.Direction == model.DirS2C && f.Kind == model.FrameSSE {
					sr.frames = append(sr.frames, payload)
				}
				continue
			}
			if ex.Protocol == model.ProtoWS {
				opcode := 0
				if v, ok := f.Meta["opcode"].(float64); ok {
					opcode = int(v)
				}
				if opcode == 0 {
					switch f.Kind {
					case model.FrameText:
						opcode = 1
					case model.FrameBinary:
						opcode = 2
					case model.FrameClose:
						opcode = 8
					case model.FramePing:
						opcode = 9
					case model.FramePong:
						opcode = 10
					}
				}
				sr.wsFrames = append(sr.wsFrames, WSFrameRec{Direction: f.Direction, Kind: f.Kind, Opcode: opcode, Payload: payload})
			}
		}
	}
	if ex.Protocol == model.ProtoSSE {
		if len(sr.frames) == 0 && len(body) > 0 {
			for _, ev := range proxy.ParseSSE(body) {
				sr.frames = append(sr.frames, ev.Raw)
			}
		}
		if len(sr.body) == 0 && len(sr.frames) > 0 {
			sr.body = bytes.Join(sr.frames, nil)
		}
		if len(sr.frames) == 0 && len(sr.body) > 0 {
			sr.frames = [][]byte{sr.body}
		}
		sr.sseFrames = sr.frames
		sr.sseBody = sr.body
		sr.sseHeaders = headersForSample(sr, nil)
		if sr.sseHeaders.Get("Content-Type") == "" {
			sr.sseHeaders.Set("Content-Type", "text/event-stream")
		}
		if sr.sseHeaders.Get("Cache-Control") == "" {
			sr.sseHeaders.Set("Cache-Control", "no-cache")
		}
	}
	sr.cleanHeaders = headersForSample(sr, nil)
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
		if v, ok := decodeJSON(trimmed); ok {
			sr.jsonVal = v
			if m, ok := v.(map[string]any); ok {
				sr.jsonMap = m
			}
		}
	}
	return sr, nil
}

func (e *Engine) prepareSamples(r *route) {
	for _, s := range r.samples {
		if r.canonical == nil && s.status >= 200 && s.status < 300 {
			r.canonical = s
		}
		if r.success == nil && s.status >= 200 && s.status < 300 {
			r.success = s
		}
		if r.errorSample == nil && s.status >= 400 && s.status < 500 {
			r.errorSample = s
		}
		if r.notFound == nil && s.status == 404 {
			r.notFound = s
		}
		if r.method == http.MethodDelete && r.deleteOK == nil && s.status >= 200 && s.status < 300 {
			r.deleteOK = s
		}
	}
	if r.canonical == nil {
		r.canonical = r.samples[0]
	}
	if r.success == nil {
		r.success = r.canonical
	}
	if r.method == http.MethodPost && len(r.paramOrder) == 0 && r.success != nil && r.success.jsonMap != nil {
		if key, val, ok := rootIDField(r.success.jsonMap); ok {
			r.create = r.success
			r.rootIDKey = key
			_ = val
		}
	}
	if r.protocol == model.ProtoWS {
		for _, s := range r.samples {
			if len(s.wsFrames) > 0 {
				r.wsScript = &WSScript{Frames: s.wsFrames}
				break
			}
		}
	}
}

func rootIDField(m map[string]any) (string, string, bool) {
	if v, ok := m["id"]; ok {
		if s, ok := scalarStr(v); ok && s != "" {
			return "id", s, true
		}
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if mapIDKey(k) {
			if s, ok := scalarStr(m[k]); ok && s != "" {
				return k, s, true
			}
		}
	}
	return "", "", false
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

func decodeJSON(data []byte) (any, bool) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, false
	}
	return v, true
}

func scalarStr(v any) (string, bool) {
	switch x := v.(type) {
	case string:
		return x, true
	case json.Number:
		return x.String(), true
	case float64:
		if x == float64(int64(x)) {
			return strconv.FormatInt(int64(x), 10), true
		}
		return strconv.FormatFloat(x, 'f', -1, 64), true
	case int:
		return strconv.Itoa(x), true
	case int64:
		return strconv.FormatInt(x, 10), true
	}
	return "", false
}

func deepCopyJSON(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, vv := range x {
			out[k] = deepCopyJSON(vv)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, vv := range x {
			out[i] = deepCopyJSON(vv)
		}
		return out
	default:
		return v
	}
}

var (
	reUUID = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	reHex  = regexp.MustCompile(`(?i)^[0-9a-f]{8,64}$`)
	rePref = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9]*[_-])(.+)$`)
)

func hashBytes(seed int64, counter uint64, recorded string) []byte {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%d|%s", seed, counter, recorded)))
	return sum[:]
}

func uuidFromBytes(b []byte) string {
	x := append([]byte(nil), b[:16]...)
	x[6] = (x[6] & 0x0f) | 0x40
	x[8] = (x[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", x[0:4], x[4:6], x[6:8], x[8:10], x[10:16])
}

func GenerateID(recorded string, counter uint64, seed int64) string {
	recorded = strings.TrimSpace(recorded)
	if recorded == "" {
		return fmt.Sprintf("wt_%d", 100000+counter)
	}
	h := hashBytes(seed, counter, recorded)
	hexh := hex.EncodeToString(h)
	if reUUID.MatchString(recorded) {
		return uuidFromBytes(h)
	}
	if isDigits(recorded) {
		return strconv.FormatUint(100000+counter, 10)
	}
	if m := rePref.FindStringSubmatch(recorded); len(m) == 3 {
		prefix, suffix := m[1], m[2]
		switch {
		case isDigits(suffix):
			return prefix + strconv.FormatUint(100000+counter, 10)
		case reUUID.MatchString(suffix):
			return prefix + uuidFromBytes(h)
		case reHex.MatchString(suffix):
			return prefix + hexh[:len(suffix)]
		default:
			return prefix + strconv.FormatUint(100000+counter, 10)
		}
	}
	if reHex.MatchString(recorded) {
		return hexh[:len(recorded)]
	}
	return fmt.Sprintf("wt_%d_%s", 100000+counter, hexh[:6])
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func (e *Engine) newID(recorded string) string {
	return GenerateID(recorded, e.counter.Add(1), e.seed.Load())
}

func (e *Engine) SetSeed(seed int64) {
	if seed != 0 {
		e.seed.Store(seed)
	}
}

func (e *Engine) matchRoute(method, path string) (*route, map[string]string) {
	var segBuf [16]string
	segs := segBuf[:0]
	trimmed := strings.Trim(path, "/")
	if trimmed != "" {
		start := 0
		for i := 0; i <= len(trimmed); i++ {
			if i == len(trimmed) || trimmed[i] == '/' {
				if i > start {
					segs = append(segs, trimmed[start:i])
				}
				start = i + 1
			}
		}
	}
	for _, r := range e.routes {
		if r.method != method || len(r.segs) != len(segs) {
			continue
		}
		if len(r.paramOrder) == 0 {
			ok := true
			for i, rs := range r.segs {
				if rs.literal != segs[i] {
					ok = false
					break
				}
			}
			if ok {
				return r, nil
			}
			continue
		}
		var params map[string]string
		ok := true
		for i, rs := range r.segs {
			if rs.param != "" {
				if params == nil {
					params = make(map[string]string, len(r.paramOrder))
				}
				params[rs.param] = segs[i]
			} else if rs.literal != segs[i] {
				ok = false
				break
			}
		}
		if ok {
			return r, params
		}
	}
	return nil, nil
}

func (e *Engine) matchWS(path string) (*route, map[string]string) {
	segs := splitPath(path)
	for _, r := range e.wsRoutes {
		if len(r.segs) != len(segs) {
			continue
		}
		params := map[string]string{}
		ok := true
		for i, rs := range r.segs {
			if rs.param != "" {
				params[rs.param] = segs[i]
			} else if rs.literal != segs[i] {
				ok = false
				break
			}
		}
		if ok {
			return r, params
		}
	}
	return nil, nil
}

func (e *Engine) WSScript(path string) (*WSScript, bool) {
	r, _ := e.matchWS(path)
	if r == nil || r.wsScript == nil {
		return nil, false
	}
	return r.wsScript, true
}

func jsonResponse(status int, v any, headers model.Headers) *Response {
	b, _ := json.Marshal(v)
	h := headers.Clone()
	if h == nil {
		h = model.Headers{}
	}
	h.Del("Content-Encoding")
	h.Del("Transfer-Encoding")
	h.Del("Content-Length")
	if h.Get("Content-Type") == "" {
		h.Set("Content-Type", "application/json")
	}
	return &Response{Status: status, Headers: h, Body: b, JSON: v, Protocol: model.ProtoHTTP}
}

func (e *Engine) HandleRequest(r *http.Request) *Response {
	var body []byte
	if r.Body != nil && r.Body != http.NoBody {
		body, _ = io.ReadAll(io.LimitReader(r.Body, 8<<20))
	}
	method := strings.ToUpper(r.Method)
	path := r.URL.Path
	if path == "" {
		path = "/"
	}
	trimmedPath := strings.TrimSuffix(path, "/")
	if method == http.MethodPost && strings.HasSuffix(trimmedPath, "/graphql") {
		return e.handleGraphQL(r, body)
	}
	rt, params := e.matchRoute(method, path)
	if rt == nil {
		return jsonResponse(http.StatusNotFound, map[string]any{
			"error": "no_matching_endpoint", "method": method, "path": path, "wiretwin": "fallback",
		}, model.Headers{"X-Wiretwin-Fallback": {"unmatched"}})
	}
	if rt.protocol == model.ProtoWS {
		return jsonResponse(http.StatusUpgradeRequired, map[string]any{"error": "websocket_upgrade_required", "endpoint": rt.key}, model.Headers{})
	}
	if rt.protocol == model.ProtoSSE {
		return e.serveSSE(rt)
	}
	if method == http.MethodGet {
		e.mu.RLock()
		defer e.mu.RUnlock()
		return e.handleStateful(rt, params, r, body)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.handleStateful(rt, params, r, body)
}

func (e *Engine) handleGraphQL(r *http.Request, body []byte) *Response {
	var query, opName string
	var obj map[string]any
	if v, ok := decodeJSON(bytes.TrimSpace(body)); ok {
		if m, ok := v.(map[string]any); ok {
			obj = m
			query, _ = m["query"].(string)
			opName, _ = m["operationName"].(string)
		}
	}
	info := infer.ParseGraphQL(query, opName)
	var chosen *route
	for _, rt := range e.gqlRoutes {
		if rt.graphqlHash == info.Hash {
			chosen = rt
			break
		}
	}
	if chosen == nil && info.OperationName != "" {
		for _, rt := range e.gqlRoutes {
			if rt.graphqlOp == info.OperationName {
				chosen = rt
				break
			}
		}
	}
	if chosen == nil && len(e.gqlRoutes) > 0 {
		chosen = e.gqlRoutes[0]
	}
	if chosen == nil {
		return jsonResponse(http.StatusNotFound, map[string]any{"error": "no_graphql_operation", "wiretwin": "fallback"}, model.Headers{"X-Wiretwin-Fallback": {"unmatched"}})
	}
	sample := chosen.success
	if sample == nil {
		sample = chosen.canonical
	}
	var val any
	if sample.jsonVal != nil {
		val = deepCopyJSON(sample.jsonVal)
		if m, ok := val.(map[string]any); ok {
			if vars, ok := obj["variables"].(map[string]any); ok {
				for k, v := range vars {
					if _, exists := m[k]; exists {
						m[k] = deepCopyJSON(v)
					}
				}
			}
			val = m
		}
	}
	resp := jsonResponse(sample.status, val, sample.headers)
	resp.Template = chosen.template
	resp.EndpointKey = chosen.key
	return resp
}

func (e *Engine) serveSSE(rt *route) *Response {
	sample := rt.canonical
	if sample == nil {
		sample = rt.samples[0]
	}
	h := sample.sseHeaders
	if h == nil {
		h = headersForSample(sample, nil)
	}
	return &Response{Status: sample.status, Headers: h, Body: sample.sseBody, IsSSE: true, SSEFrames: sample.sseFrames, Protocol: model.ProtoSSE, Template: rt.template, EndpointKey: rt.key}
}

func headersForSample(sample *sampleResp, subst map[string]string) model.Headers {
	h := make(model.Headers, len(sample.headers))
	for k, vv := range sample.headers {
		lk := strings.ToLower(k)
		switch lk {
		case "content-length", "content-encoding", "transfer-encoding", "connection":
			continue
		}
		ck := textproto.CanonicalMIMEHeaderKey(k)
		vals := append([]string(nil), vv...)
		if ck == "Location" && len(subst) > 0 {
			for i := range vals {
				vals[i] = replaceEmbedded(vals[i], subst)
			}
		}
		h[ck] = vals
	}
	return h
}

func replaceEmbedded(s string, subst map[string]string) string {
	keys := make([]string, 0, len(subst))
	for k := range subst {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			return len(keys[i]) > len(keys[j])
		}
		return keys[i] < keys[j]
	})
	for _, k := range keys {
		if k != "" {
			s = strings.ReplaceAll(s, k, subst[k])
		}
	}
	return s
}

func adaptValue(v any, subst map[string]string) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, vv := range x {
			out[k] = adaptValue(vv, subst)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, vv := range x {
			out[i] = adaptValue(vv, subst)
		}
		return out
	case string:
		if live, ok := subst[x]; ok {
			return live
		}
		return replaceEmbedded(x, subst)
	case json.Number:
		s := x.String()
		if live, ok := subst[s]; ok {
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

func (e *Engine) pathSubst(rt *route, sample *sampleResp, params map[string]string) map[string]string {
	subst := map[string]string{}
	if sample == nil || sample.ex == nil {
		return subst
	}
	recSegs := splitPath(sample.ex.Path)
	for i, rs := range rt.segs {
		if rs.param != "" && i < len(recSegs) {
			if live, ok := params[rs.param]; ok && live != "" && live != recSegs[i] {
				subst[recSegs[i]] = live
			}
		}
	}
	return subst
}

func firstParam(rt *route, params map[string]string) string {
	for _, name := range rt.paramOrder {
		if v := params[name]; v != "" {
			return v
		}
	}
	for _, v := range params {
		if v != "" {
			return v
		}
	}
	return ""
}

func mergeMaps(dst, src map[string]any) {
	for k, v := range src {
		if sm, ok := v.(map[string]any); ok {
			if dm, ok2 := dst[k].(map[string]any); ok2 {
				mergeMaps(dm, sm)
				continue
			}
		}
		dst[k] = deepCopyJSON(v)
	}
}

func statusOf(data map[string]any) string {
	for _, k := range []string{"status", "state"} {
		if s, ok := data[k].(string); ok {
			return strings.ToLower(s)
		}
	}
	return ""
}

func (e *Engine) handleStateful(rt *route, params map[string]string, r *http.Request, reqBody []byte) *Response {
	method := strings.ToUpper(r.Method)
	primary := firstParam(rt, params)
	// Create endpoint.
	if rt.create != nil && len(params) == 0 && method == http.MethodPost {
		sample := rt.create
		data, ok := deepCopyJSON(sample.jsonMap).(map[string]any)
		if !ok {
			data = map[string]any{}
		}
		recordedRoot, _ := scalarStr(sample.jsonMap[rt.rootIDKey])
		liveRoot := e.newID(recordedRoot)
		subst := map[string]string{recordedRoot: liveRoot}
		e.replaceCreateIDs(data, rt.rootIDKey, recordedRoot, liveRoot, subst, true)
		inst := &Instance{
			ID: liveRoot, RecordedID: recordedRoot, Template: rt.template, Endpoint: rt.key, Data: data,
			Status: statusOf(data), Seq: e.created.Add(1), Subst: subst,
		}
		e.instances[liveRoot] = inst
		h := headersForSample(sample, subst)
		h.Set("X-Wiretwin-Resource", liveRoot)
		resp := jsonResponse(sample.status, data, h)
		resp.Template = rt.template
		resp.EndpointKey = rt.key
		return resp
	}

	inst := e.instances[primary]
	if primary != "" && inst != nil && inst.Deleted {
		return e.deletedResponse(rt, primary)
	}
	if primary != "" && inst != nil {
		return e.handleInstance(rt, inst, params, r, reqBody)
	}
	// Collection/list endpoint without params.
	if primary == "" && method == http.MethodGet && rt.create == nil {
		return e.handleList(rt)
	}
	// Cold-start fallback synthesizer for unknown resource IDs.
	return e.handleUnknownID(rt, params, r, reqBody)
}

func (e *Engine) replaceCreateIDs(data map[string]any, rootKey, recordedRoot, liveRoot string, subst map[string]string, isRoot bool) {
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := data[k]
		if isRoot && k == rootKey {
			data[k] = liveScalar(v, liveRoot)
			continue
		}
		switch vv := v.(type) {
		case map[string]any:
			e.replaceCreateIDs(vv, rootKey, recordedRoot, liveRoot, subst, false)
		case []any:
			e.replaceCreateIDsInSlice(vv, rootKey, recordedRoot, liveRoot, subst)
		default:
			if k == "id" {
				if s, ok := scalarStr(v); ok && s != "" {
					if live, exists := subst[s]; exists {
						data[k] = liveScalar(v, live)
					} else {
						live := e.newID(s)
						subst[s] = live
						data[k] = liveScalar(v, live)
					}
				}
			} else if mapIDKey(k) {
				if s, ok := scalarStr(v); ok {
					if live, exists := subst[s]; exists {
						data[k] = liveScalar(v, live)
					}
				}
			}
		}
	}
}

func (e *Engine) replaceCreateIDsInSlice(arr []any, rootKey, recordedRoot, liveRoot string, subst map[string]string) {
	for _, item := range arr {
		switch vv := item.(type) {
		case map[string]any:
			e.replaceCreateIDs(vv, rootKey, recordedRoot, liveRoot, subst, false)
		case []any:
			e.replaceCreateIDsInSlice(vv, rootKey, recordedRoot, liveRoot, subst)
		}
	}
}

func liveScalar(orig any, live string) any {
	switch orig.(type) {
	case json.Number:
		if _, err := json.Number(live).Float64(); err == nil {
			return json.Number(live)
		}
		return live
	case float64, int, int64:
		if f, err := strconv.ParseFloat(live, 64); err == nil {
			return f
		}
		return live
	default:
		return live
	}
}

func (e *Engine) deletedResponse(rt *route, id string) *Response {
	if rt.notFound != nil {
		subst := map[string]string{}
		if rt.notFound.jsonMap != nil {
			if k, v, ok := rootIDField(rt.notFound.jsonMap); ok {
				subst[v] = id
				_ = k
			}
		}
		for k, v := range e.pathSubst(rt, rt.notFound, map[string]string{"": id}) {
			subst[k] = v
		}
		if len(subst) == 0 {
			for _, name := range rt.paramOrder {
				if id != "" {
					subst[name] = id
					break
				}
			}
		}
		val := adaptValue(deepCopyJSON(rt.notFound.jsonVal), subst)
		if val == nil {
			val = map[string]any{"error": "not_found", "id": id}
		}
		h := headersForSample(rt.notFound, nil)
		h.Set("X-Wiretwin-Fallback", "deleted")
		resp := jsonResponse(rt.notFound.status, val, h)
		resp.Template = rt.template
		resp.EndpointKey = rt.key
		resp.Fallback = "deleted"
		return resp
	}
	h := model.Headers{"X-Wiretwin-Fallback": {"deleted"}}
	resp := jsonResponse(http.StatusNotFound, map[string]any{"error": "not_found", "id": id, "wiretwin": "deleted"}, h)
	resp.Template = rt.template
	resp.EndpointKey = rt.key
	resp.Fallback = "deleted"
	return resp
}

func (e *Engine) handleInstance(rt *route, inst *Instance, params map[string]string, r *http.Request, reqBody []byte) *Response {
	method := strings.ToUpper(r.Method)
	primary := firstParam(rt, params)
	subst := map[string]string{}
	for k, v := range inst.Subst {
		subst[k] = v
	}
	for k, v := range e.pathSubst(rt, rt.canonical, params) {
		subst[k] = v
	}
	subst[inst.RecordedID] = primary
	// If instance.Data root ID differs from primary (nested resource), keep requested ID in response.
	sample := rt.success
	if method == http.MethodDelete && rt.deleteOK != nil {
		sample = rt.deleteOK
	}
	if method == http.MethodGet {
		data, _ := deepCopyJSON(inst.Data).(map[string]any)
		if key, _, ok := rootIDField(data); ok {
			data[key] = liveScalar(data[key], primary)
		}
		h := headersForSample(rt.canonical, subst)
		resp := jsonResponse(http.StatusOK, data, h)
		resp.Template = rt.template
		resp.EndpointKey = rt.key
		return resp
	}
	if method == http.MethodDelete {
		inst.Deleted = true
		if sample != nil {
			val := adaptValue(deepCopyJSON(sample.jsonVal), subst)
			if val == nil {
				h := headersForSample(sample, subst)
				return &Response{Status: sample.status, Headers: h, Body: nil, Protocol: model.ProtoHTTP, Template: rt.template, EndpointKey: rt.key}
			}
			resp := jsonResponse(sample.status, val, headersForSample(sample, subst))
			resp.Template = rt.template
			resp.EndpointKey = rt.key
			return resp
		}
		return &Response{Status: http.StatusNoContent, Headers: model.Headers{}, Protocol: model.ProtoHTTP, Template: rt.template, EndpointKey: rt.key}
	}
	if method == http.MethodPut || method == http.MethodPatch {
		if reqMap, ok := decodeJSON(bytes.TrimSpace(reqBody)); ok {
			if m, ok := reqMap.(map[string]any); ok {
				mergeMaps(inst.Data, m)
			}
		}
		if key, _, ok := rootIDField(inst.Data); ok {
			inst.Data[key] = liveScalar(inst.Data[key], primary)
		}
		inst.Status = statusOf(inst.Data)
		val := deepCopyJSON(inst.Data)
		resp := jsonResponse(http.StatusOK, val, headersForSample(rt.success, subst))
		resp.Template = rt.template
		resp.EndpointKey = rt.key
		return resp
	}
	// State-changing action (cancel, pay, etc.).
	st := strings.ToLower(inst.Status)
	if (st == "cancelled" || st == "canceled") && rt.errorSample != nil {
		val := adaptValue(deepCopyJSON(rt.errorSample.jsonVal), subst)
		if val == nil {
			val = map[string]any{"error": "invalid_state", "status": st}
		}
		h := headersForSample(rt.errorSample, subst)
		h.Set("X-Wiretwin-State", "conflict")
		resp := jsonResponse(rt.errorSample.status, val, h)
		resp.Template = rt.template
		resp.EndpointKey = rt.key
		return resp
	}
	if sample == nil {
		sample = rt.canonical
	}
	var val any
	if sample != nil {
		val = adaptValue(deepCopyJSON(sample.jsonVal), subst)
	}
	if m, ok := val.(map[string]any); ok {
		mergeMaps(inst.Data, m)
		inst.Status = statusOf(inst.Data)
		if inst.Status == "" {
			lowerPath := strings.ToLower(rt.template)
			if strings.Contains(lowerPath, "cancel") {
				inst.Data["status"] = "cancelled"
				inst.Status = "cancelled"
			} else if strings.Contains(lowerPath, "pay") {
				inst.Data["status"] = "paid"
				inst.Status = "paid"
			}
		}
	}
	if sample == nil {
		resp := jsonResponse(http.StatusOK, inst.Data, model.Headers{})
		resp.Template = rt.template
		resp.EndpointKey = rt.key
		return resp
	}
	h := headersForSample(sample, subst)
	if val == nil {
		return &Response{Status: sample.status, Headers: h, Body: nil, Protocol: model.ProtoHTTP, Template: rt.template, EndpointKey: rt.key}
	}
	resp := jsonResponse(sample.status, val, h)
	resp.Template = rt.template
	resp.EndpointKey = rt.key
	return resp
}

func (e *Engine) handleList(rt *route) *Response {
	sample := rt.success
	if sample == nil {
		sample = rt.canonical
	}
	val := deepCopyJSON(sample.jsonVal)
	if m, ok := val.(map[string]any); ok {
		if items, ok := m["items"].([]any); ok {
			existing := map[string]bool{}
			for _, it := range items {
				if im, ok := it.(map[string]any); ok {
					if id, ok := scalarStr(im["id"]); ok {
						existing[id] = true
					}
				}
			}
			var created []*Instance
			for _, inst := range e.instances {
				if inst.Deleted {
					continue
				}
				if inst.Template == rt.template {
					created = append(created, inst)
				}
			}
			sort.Slice(created, func(i, j int) bool { return created[i].Seq > created[j].Seq })
			var merged []any
			for _, inst := range created {
				if existing[inst.ID] {
					continue
				}
				merged = append(merged, deepCopyJSON(inst.Data))
				existing[inst.ID] = true
				if len(merged) >= 50 {
					break
				}
			}
			m["items"] = append(merged, items...)
			if len(m["items"].([]any)) > 50 {
				m["items"] = m["items"].([]any)[:50]
			}
			if _, ok := m["total"]; ok {
				m["total"] = len(m["items"].([]any))
			}
			if _, ok := m["count"]; ok {
				m["count"] = len(m["items"].([]any))
			}
		}
	}
	h := headersForSample(sample, nil)
	resp := jsonResponse(sample.status, val, h)
	resp.Template = rt.template
	resp.EndpointKey = rt.key
	return resp
}

func (e *Engine) handleUnknownID(rt *route, params map[string]string, r *http.Request, reqBody []byte) *Response {
	method := strings.ToUpper(r.Method)
	primary := firstParam(rt, params)
	var recorded *sampleResp
	if method == http.MethodGet && len(rt.paramOrder) > 0 && rt.recordedGET != nil {
		key := strings.TrimSuffix(r.URL.Path, "/")
		if key == "" {
			key = "/"
		}
		recorded = rt.recordedGET[key]
	}
	if e.strict && method == http.MethodGet && recorded == nil {
		resp := jsonResponse(http.StatusNotFound, map[string]any{"error": "unknown_resource", "id": primary, "wiretwin": "strict"}, model.Headers{"X-Wiretwin-Fallback": {"strict"}})
		resp.Template = rt.template
		resp.EndpointKey = rt.key
		resp.Fallback = "strict"
		return resp
	}
	if recorded != nil {
		h := recorded.cleanHeaders
		if h == nil {
			h = headersForSample(recorded, nil)
		}
		return &Response{Status: recorded.status, Headers: h, Body: recorded.body, JSON: recorded.jsonVal, Protocol: model.ProtoHTTP, Template: rt.template, EndpointKey: rt.key}
	}
	sample := recorded
	if sample == nil {
		sample = rt.success
		if method == http.MethodDelete && rt.deleteOK != nil {
			sample = rt.deleteOK
		}
	}
	if sample == nil {
		sample = rt.canonical
	}
	subst := e.pathSubst(rt, sample, params)
	rootKey := "id"
	recordedRoot := ""
	if sample.jsonMap != nil {
		if k, v, ok := rootIDField(sample.jsonMap); ok {
			rootKey, recordedRoot = k, v
		}
	}
	if recordedRoot != "" && primary != "" {
		subst[recordedRoot] = primary
	}
	// Deterministic nested IDs for synthesized fallback.
	if sample.jsonMap != nil {
		e.synthNestedSubst(sample.jsonMap, rootKey, primary, subst)
	}
	val := adaptValue(deepCopyJSON(sample.jsonVal), subst)
	if (method == http.MethodPut || method == http.MethodPatch) && val != nil {
		if reqMap, ok := decodeJSON(bytes.TrimSpace(reqBody)); ok {
			if m, ok := reqMap.(map[string]any); ok {
				if vm, ok := val.(map[string]any); ok {
					mergeMaps(vm, m)
					val = vm
				}
			}
		}
	}
	h := headersForSample(sample, subst)
	fallback := ""
	if recorded == nil {
		fallback = "synthesized"
		h.Set("X-Wiretwin-Fallback", "synthesized")
	}
	resp := jsonResponse(sample.status, val, h)
	resp.Template = rt.template
	resp.EndpointKey = rt.key
	resp.Fallback = fallback
	if method == http.MethodDelete && rt.deleteOK == nil {
		resp.Status = http.StatusNoContent
		resp.Body = nil
		resp.JSON = nil
	}
	return resp
}

func (e *Engine) synthNestedSubst(m map[string]any, rootKey, primary string, subst map[string]string) {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := m[k]
		switch vv := v.(type) {
		case map[string]any:
			e.synthNestedSubst(vv, rootKey, primary, subst)
		case []any:
			for _, item := range vv {
				if im, ok := item.(map[string]any); ok {
					e.synthNestedSubst(im, rootKey, primary, subst)
				}
			}
		default:
			if k == "id" {
				if s, ok := scalarStr(v); ok && s != "" {
					if _, exists := subst[s]; !exists {
						h := sha256.Sum256([]byte(primary + "|" + s + "|" + fmt.Sprint(e.seed.Load())))
						subst[s] = GenerateID(s, uint64(h[0])<<8|uint64(h[1]), e.seed.Load())
					}
				}
			}
		}
	}
}

// Stats returns basic engine stats for tests and diagnostics.
func (e *Engine) Stats() map[string]any {
	e.mu.RLock()
	defer e.mu.RUnlock()
	active := 0
	for _, inst := range e.instances {
		if !inst.Deleted {
			active++
		}
	}
	return map[string]any{"routes": len(e.routes), "graphql_routes": len(e.gqlRoutes), "ws_routes": len(e.wsRoutes), "instances": len(e.instances), "active_instances": active}
}

// AnalyzeRoute is exposed for tests to inspect matched templates.
func (e *Engine) TemplateFor(method, path string) string {
	rt, _ := e.matchRoute(strings.ToUpper(method), path)
	if rt == nil {
		return ""
	}
	return rt.template
}
