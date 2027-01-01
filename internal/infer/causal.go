package infer

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

type valueOcc struct {
	Value     string
	Path      string
	Location  string
	Transform string
	Key       string
}

type sourceOcc struct {
	Value        string
	Path         string
	Transform    string
	ExchangeID   int64
	Seq          int
	Order        int
	Template     string
	SessionKey   string
	SetCookies   map[string]bool
	Exact        bool
}

var (
	reTokenText = regexp.MustCompile(`[A-Za-z0-9_.\-:@/]{4,}`)
	reJWTAny    = regexp.MustCompile(`eyJ[A-Za-z0-9_-]{6,}\.[A-Za-z0-9_-]{6,}\.[A-Za-z0-9_-]*`)
	reB64Text = regexp.MustCompile(`^[A-Za-z0-9_\-+/=]{8,}$`)
)

// CausalOptions configures optional behavior for causal value-provenance linking.
type CausalOptions struct {
	// ExtraStopwords lists optional domain-specific tokens (matched case-insensitively)
	// to exclude from value-provenance matching.
	ExtraStopwords []string
}

// protocolCausalStopwords contains protocol, serialization, HTTP, generic status,
// role, and currency literals that frequently recur across unrelated exchanges
// and must not be linked as causal identifiers. Domain-specific terms belong in
// CausalOptions.ExtraStopwords rather than here.
var protocolCausalStopwords = map[string]bool{
	// JSON / boolean literals
	"true": true, "false": true, "null": true,
	// Generic API / lifecycle statuses
	"ok": true, "success": true, "error": true, "failed": true,
	"pending": true, "active": true, "inactive": true, "archived": true,
	"created": true, "updated": true, "deleted": true, "completed": true,
	"cancelled": true, "canceled": true, "ready": true, "running": true,
	"done": true, "stop": true,
	// Common auth / LLM message roles
	"admin": true, "user": true, "assistant": true, "system": true, "tool": true, "developer": true,
	// Standard ISO-4217 currency codes
	"cny": true, "usd": true, "eur": true, "gbp": true, "jpy": true,
	// HTTP methods, schemes, media types, and protocol discriminators
	"http": true, "https": true,
	"get": true, "post": true, "put": true, "patch": true, "delete": true, "head": true, "options": true,
	"application/json": true, "text/event-stream": true, "text/plain": true, "application/octet-stream": true,
	"graphql": true, "chat.completion.chunk": true, "chat.completion": true,
}

type causalExtractor struct {
	extraStopwords map[string]bool
}

func newCausalExtractor(opts CausalOptions) causalExtractor {
	var extra map[string]bool
	if len(opts.ExtraStopwords) > 0 {
		extra = make(map[string]bool, len(opts.ExtraStopwords))
		for _, w := range opts.ExtraStopwords {
			if lw := strings.ToLower(strings.TrimSpace(w)); lw != "" {
				extra[lw] = true
			}
		}
	}
	return causalExtractor{extraStopwords: extra}
}

func (c causalExtractor) isStopword(low string) bool {
	return protocolCausalStopwords[low] || c.extraStopwords[low]
}

var responseNoiseHeaders = map[string]bool{
	"date": true, "etag": true, "age": true, "cf-ray": true, "x-request-id": true, "x-trace-id": true,
	"server-timing": true, "x-runtime": true, "x-response-time": true, "content-type": true, "content-length": true,
	"content-encoding": true, "cache-control": true, "connection": true, "transfer-encoding": true, "keep-alive": true,
	"trailer": true, "vary": true, "set-cookie": true, "location": true, "x-correlation-id": true,
}

func identifierKey(k string) bool {
	nk := NormalizeKey(k)
	if nk == "" {
		return false
	}
	switch nk {
	case "id", "uuid", "token", "key", "code", "cursor", "nextcursor", "slug", "sub", "sid", "uid":
		return true
	}
	if strings.HasSuffix(nk, "id") {
		switch nk {
		case "requestid", "traceid", "spanid", "correlationid", "sessionid", "clientid":
			return false
		}
		return true
	}
	return false
}

func noiseValueKey(k string) bool {
	switch NormalizeKey(k) {
	case "requestid", "traceid", "spanid", "correlationid", "timestamp", "createdat", "updatedat", "etag", "nonce",
		"ts", "servertime", "expiresat", "issuedat", "date", "random", "salt":
		return true
	}
	return false
}

func numberToString(v any) string {
	switch x := v.(type) {
	case json.Number:
		s := x.String()
		if f, err := x.Float64(); err == nil {
			if f == float64(int64(f)) {
				return fmt.Sprintf("%d", int64(f))
			}
		}
		return s
	case float64:
		if x == float64(int64(x)) {
			return fmt.Sprintf("%d", int64(x))
		}
		return fmt.Sprintf("%v", x)
	case int:
		return fmt.Sprintf("%d", x)
	case int64:
		return fmt.Sprintf("%d", x)
	}
	return ""
}

func isLowerAlpha(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 'a' || s[i] > 'z' {
			return false
		}
	}
	return true
}

func (c causalExtractor) distinctiveValue(key, val string, fromID bool) bool {
	val = strings.TrimSpace(val)
	if len(val) < 1 || len(val) > 512 {
		return false
	}
	low := strings.ToLower(val)
	if c.isStopword(low) {
		return false
	}
	if strings.HasPrefix(val, "[REDACTED") || val == "[REDACTED]" {
		return false
	}
	if isAllDigits(val) {
		if fromID {
			return true
		}
		if len(val) >= 4 {
			return true
		}
		return false
	}
	if fromID {
		return len(val) >= 2
	}
	if len(val) >= 4 {
		if hasDigit(val) || strings.ContainsAny(val, "_-@.:/") {
			return true
		}
	}
	if len(val) >= 8 && !isLowerAlpha(val) {
		return true
	}
	if len(val) >= 16 {
		return true
	}
	if reUUID.MatchString(val) || reJWTAny.MatchString(val) || rePrefixedID.MatchString(val) {
		return true
	}
	return false
}

func decodeJWTPayload(token string) (any, bool) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return nil, false
	}
	return decodeJSONUseNumber(raw)
}

func tryDecodeBase64(s string) ([]byte, bool) {
	if len(s) < 8 || len(s) > 64*1024 || !reB64Text.MatchString(s) {
		return nil, false
	}
	// Skip strings that are plainly prefixed identifiers or have no base64 padding traits.
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if b, err := enc.DecodeString(s); err == nil && len(b) >= 4 {
			if utf8.Valid(b) && printableRatio(b) >= 0.9 {
				return b, true
			}
		}
	}
	return nil, false
}

func printableRatio(b []byte) float64 {
	if len(b) == 0 {
		return 0
	}
	ok := 0
	for _, c := range b {
		if c == '\n' || c == '\r' || c == '\t' || (c >= 0x20 && c != 0x7f) {
			ok++
		}
	}
	return float64(ok) / float64(len(b))
}

func (c causalExtractor) extractJSONOccs(v any, path string, key string, fromID bool, depth int, out *[]valueOcc) {
	if depth > 8 {
		return
	}
	switch x := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if noiseValueKey(k) {
				continue
			}
			c.extractJSONOccs(x[k], path+"."+k, k, identifierKey(k), depth+1, out)
		}
	case []any:
		for i, item := range x {
			c.extractJSONOccs(item, fmt.Sprintf("%s[%d]", path, i), key, fromID, depth+1, out)
		}
	case string:
		c.extractStringOccs(x, path, key, fromID, depth, out)
	case json.Number:
		s := numberToString(x)
		if s == "" {
			return
		}
		if fromID {
			*out = append(*out, valueOcc{Value: s, Path: path, Transform: "direct", Key: key})
		} else if f, err := x.Float64(); err == nil && (f >= 1000 || f <= -1000) {
			*out = append(*out, valueOcc{Value: s, Path: path, Transform: "direct", Key: key})
		}
	case float64:
		s := numberToString(x)
		if fromID || x >= 1000 || x <= -1000 {
			*out = append(*out, valueOcc{Value: s, Path: path, Transform: "direct", Key: key})
		}
	}
}

func (c causalExtractor) extractStringOccs(s, path, key string, fromID bool, depth int, out *[]valueOcc) {
	if depth > 8 || s == "" {
		return
	}
	// Embedded JWTs (including "Bearer <jwt>").
	for _, m := range reJWTAny.FindAllString(s, -1) {
		if pv, ok := decodeJWTPayload(m); ok {
			c.extractJWTClaimOccs(pv, path+"|jwt:$", out)
		}
	}
	if c.distinctiveValue(key, s, fromID) {
		*out = append(*out, valueOcc{Value: s, Path: path, Transform: "direct", Key: key})
	}
	// URL/path-like strings: index their dynamic-looking segments and query values.
	if strings.HasPrefix(s, "/") || strings.Contains(s, "://") {
		if u, err := url.Parse(s); err == nil {
			for _, seg := range splitPath(u.Path) {
				if c.distinctiveValue("", seg, SegmentIsDynamic(seg)) {
					*out = append(*out, valueOcc{Value: seg, Path: path, Transform: "direct", Key: key})
				}
			}
			for _, vv := range u.Query() {
				for _, qv := range vv {
					if c.distinctiveValue("", qv, true) {
						*out = append(*out, valueOcc{Value: qv, Path: path, Transform: "direct", Key: key})
					}
				}
			}
		}
	}
	// Base64-encoded JSON or text.
	if decoded, ok := tryDecodeBase64(s); ok {
		trimmed := bytes.TrimSpace(decoded)
		if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
			if v, ok := decodeJSONUseNumber(trimmed); ok {
				var tmp []valueOcc
				c.extractJSONOccs(v, path+"|base64:$", "", false, depth+1, &tmp)
				for _, o := range tmp {
					if o.Transform == "direct" {
						o.Transform = "base64"
					}
					*out = append(*out, o)
				}
			}
		} else if utf8.Valid(decoded) {
			for _, tok := range reTokenText.FindAllString(string(decoded), -1) {
				if c.distinctiveValue("", tok, false) {
					*out = append(*out, valueOcc{Value: tok, Path: path + "|base64", Transform: "base64", Key: key})
				}
			}
		}
	}
}

func parseCookiePairs(header string) map[string]string {
	out := map[string]string{}
	for _, part := range strings.Split(header, ";") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) == 2 && kv[0] != "" {
			out[kv[0]] = kv[1]
		}
	}
	return out
}

func (c causalExtractor) extractResponseValues(ex *model.Exchange, body []byte, out *[]valueOcc) {
	for k, vv := range ex.ResponseHeaders {
		lk := strings.ToLower(k)
		for _, v := range vv {
			switch lk {
			case "location":
				if u, err := url.Parse(v); err == nil {
					for _, seg := range splitPath(u.Path) {
						if c.distinctiveValue("", seg, SegmentIsDynamic(seg)) {
							*out = append(*out, valueOcc{Value: seg, Path: "header:Location", Transform: "direct", Key: "Location"})
						}
					}
					for _, vals := range u.Query() {
						for _, qv := range vals {
							if c.distinctiveValue("", qv, true) {
								*out = append(*out, valueOcc{Value: qv, Path: "header:Location", Transform: "direct", Key: "Location"})
							}
						}
					}
				}
			case "set-cookie":
				first := strings.SplitN(v, ";", 2)[0]
				kv := strings.SplitN(strings.TrimSpace(first), "=", 2)
				if len(kv) == 2 && c.distinctiveValue(kv[0], kv[1], true) {
					*out = append(*out, valueOcc{Value: kv[1], Path: "cookie:" + kv[0], Transform: "cookie", Key: kv[0]})
				}
			default:
				if responseNoiseHeaders[lk] || strings.HasPrefix(lk, "access-control-") {
					continue
				}
				if c.distinctiveValue("", v, false) {
					*out = append(*out, valueOcc{Value: v, Path: "header:" + k, Transform: "direct", Key: k})
				}
			}
		}
	}
	if len(body) == 0 {
		return
	}
	if ex.Protocol == model.ProtoSSE {
		idx := 0
		for _, ev := range parseSSEEvents(body) {
			if ev.Data == "" || strings.TrimSpace(ev.Data) == "[DONE]" {
				continue
			}
			if v, ok := decodeJSONUseNumber([]byte(ev.Data)); ok {
				c.extractJSONOccs(v, fmt.Sprintf("$.sse[%d]", idx), "", false, 0, out)
			}
			idx++
		}
		return
	}
	if ex.Protocol == model.ProtoWS {
		for i, fr := range ex.Frames {
			if fr.Direction != model.DirS2C || fr.Kind != model.FrameText {
				continue
			}
			if v, ok := decodeJSONUseNumber([]byte(fr.Text)); ok {
				c.extractJSONOccs(v, fmt.Sprintf("$.ws[%d]", i), "", false, 0, out)
			}
		}
		return
	}
	if ex.Protocol == model.ProtoGRPC {
		return
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
		if v, ok := decodeJSONUseNumber(trimmed); ok {
			c.extractJSONOccs(v, "$", "", false, 0, out)
			return
		}
	}
	if utf8.Valid(body) {
		for _, tok := range reTokenText.FindAllString(string(body), -1) {
			if c.distinctiveValue("", tok, false) {
				*out = append(*out, valueOcc{Value: tok, Path: "body", Transform: "direct"})
			}
		}
	}
}

func (c causalExtractor) extractRequestValues(ex *model.Exchange, body []byte, template string, out *[]valueOcc) {
	// Path parameters only: static route words are never causal targets.
	tmplSegs := splitPath(template)
	pathSegs := splitPath(ex.Path)
	for i, seg := range pathSegs {
		if i < len(tmplSegs) && strings.HasPrefix(tmplSegs[i], "{") {
			if c.distinctiveValue("", seg, true) {
				*out = append(*out, valueOcc{Value: seg, Path: template, Location: "path", Transform: "direct", Key: strings.Trim(tmplSegs[i], "{}")})
			}
		}
	}
	if ex.Query != "" {
		if vals, err := url.ParseQuery(ex.Query); err == nil {
			keys := make([]string, 0, len(vals))
			for k := range vals {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				for _, v := range vals[k] {
					if c.distinctiveValue(k, v, identifierKey(k)) {
						*out = append(*out, valueOcc{Value: v, Path: "query:" + k, Location: "query", Transform: "direct", Key: k})
					}
				}
			}
		}
	}
	for k, vv := range ex.RequestHeaders {
		lk := strings.ToLower(k)
		for _, v := range vv {
			switch lk {
			case "authorization", "proxy-authorization":
				cred := strings.TrimSpace(v)
				if parts := strings.SplitN(cred, " ", 2); len(parts) == 2 {
					cred = strings.TrimSpace(parts[1])
				}
				if reJWTAny.MatchString(cred) {
					if pv, ok := decodeJWTPayload(cred); ok {
						c.extractJWTClaimOccs(pv, "header:Authorization(jwt:$)", out)
					}
				}
				if c.distinctiveValue("authorization", cred, true) {
					*out = append(*out, valueOcc{Value: cred, Path: "header:Authorization", Location: "header", Transform: "direct", Key: "Authorization"})
				}
			case "cookie":
				for name, val := range parseCookiePairs(v) {
					if c.distinctiveValue(name, val, true) {
						*out = append(*out, valueOcc{Value: val, Path: "cookie:" + name, Location: "cookie", Transform: "cookie", Key: name})
					}
				}
			default:
				if responseNoiseHeaders[lk] || lk == "content-type" || lk == "content-length" || lk == "accept" || lk == "user-agent" || lk == "host" || lk == "accept-encoding" || strings.HasPrefix(lk, "sec-") {
					continue
				}
				if c.distinctiveValue("", v, false) {
					*out = append(*out, valueOcc{Value: v, Path: "header:" + k, Location: "header", Transform: "direct", Key: k})
				}
			}
		}
	}
	if len(body) == 0 {
		return
	}
	trimmed := bytes.TrimSpace(body)
	ct := strings.ToLower(strings.TrimSpace(strings.Split(ex.RequestContentType, ";")[0]))
	if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
		if v, ok := decodeJSONUseNumber(trimmed); ok {
			var tmp []valueOcc
			c.extractJSONOccs(v, "$", "", false, 0, &tmp)
			for _, o := range tmp {
				o.Path = "body:" + o.Path
				o.Location = "body"
				*out = append(*out, o)
			}
			return
		}
	}
	if ct == "application/x-www-form-urlencoded" {
		if vals, err := url.ParseQuery(string(trimmed)); err == nil {
			for k, vv := range vals {
				for _, v := range vv {
					if c.distinctiveValue(k, v, identifierKey(k)) {
						*out = append(*out, valueOcc{Value: v, Path: "body:" + k, Location: "body", Transform: "direct", Key: k})
					}
				}
			}
		}
		return
	}
	if utf8.Valid(trimmed) {
		for _, tok := range reTokenText.FindAllString(string(trimmed), -1) {
			if c.distinctiveValue("", tok, false) {
				*out = append(*out, valueOcc{Value: tok, Path: "body", Location: "body", Transform: "direct"})
			}
		}
	}
}

func (c causalExtractor) extractJWTClaimOccs(v any, prefix string, out *[]valueOcc) {
	switch x := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if noiseValueKey(k) || strings.EqualFold(k, "iss") || strings.EqualFold(k, "aud") || strings.EqualFold(k, "exp") || strings.EqualFold(k, "iat") || strings.EqualFold(k, "nbf") {
				continue
			}
			c.extractJWTClaimOccs(x[k], prefix+"."+k, out)
		}
	case []any:
		for i, item := range x {
			c.extractJWTClaimOccs(item, fmt.Sprintf("%s[%d]", prefix, i), out)
		}
	case string:
		if c.distinctiveValue("", x, false) {
			*out = append(*out, valueOcc{Value: x, Path: prefix, Location: "header", Transform: "jwt"})
		}
	case json.Number:
		s := numberToString(x)
		if s != "" {
			*out = append(*out, valueOcc{Value: s, Path: prefix, Location: "header", Transform: "jwt"})
		}
	}
}

// BuildCausalEdges builds value-provenance edges across chronologically ordered exchanges.
func BuildCausalEdges(exchanges []*model.Exchange, reqBodies, respBodies map[int64][]byte, templates map[int64]string) []model.CausalEdge {
	return BuildCausalEdgesWithOptions(exchanges, reqBodies, respBodies, templates, CausalOptions{})
}

// BuildCausalEdgesWithOptions builds value-provenance edges with optional custom stopword configuration.
func BuildCausalEdgesWithOptions(exchanges []*model.Exchange, reqBodies, respBodies map[int64][]byte, templates map[int64]string, opts CausalOptions) []model.CausalEdge {
	extractor := newCausalExtractor(opts)
	ordered := append([]*model.Exchange(nil), exchanges...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].StartedAtNs != ordered[j].StartedAtNs {
			return ordered[i].StartedAtNs < ordered[j].StartedAtNs
		}
		return ordered[i].Seq < ordered[j].Seq
	})
	index := map[string][]sourceOcc{}
	edges := map[string]model.CausalEdge{}
	orderOf := map[int64]int{}

	for order, ex := range ordered {
		orderOf[ex.ID] = order
		tmpl := templates[ex.ID]
		if tmpl == "" {
			tmpl = ex.Template
		}
		if tmpl == "" {
			tmpl = ex.Path
		}
		var reqOccs []valueOcc
		extractor.extractRequestValues(ex, reqBodies[ex.ID], tmpl, &reqOccs)

		cookieVals := map[string]bool{}
		for _, c := range ex.RequestHeaders.Values("Cookie") {
			for _, v := range parseCookiePairs(c) {
				cookieVals[v] = true
			}
		}
		type candidate struct {
			edge  model.CausalEdge
			score float64
		}
		byEdge := map[string]candidate{}
		for _, occ := range reqOccs {
			cands := index[occ.Value]
			if len(cands) == 0 {
				continue
			}
			for _, src := range cands {
				if src.Order >= order || src.ExchangeID == ex.ID {
					continue
				}
				sessionMatch := false
				score := float64(src.Order) * 0.01
				// Full-value provenance (exact token/cookie/base64 string) outranks decoded claim-level edges.
				if src.Transform == occ.Transform && occ.Transform != "jwt" {
					score += 0.35
				}
				if ex.SessionKey != "" && src.SessionKey == ex.SessionKey {
					sessionMatch = true
					score += 4
				}
				if cookieVals[occ.Value] || src.SetCookies[occ.Value] {
					sessionMatch = true
					score += 3
				}
				if src.Transform == "jwt" || occ.Transform == "jwt" {
					score += 0.2
				}
				conf := 1.0
				transform := "direct"
				switch {
				case occ.Transform == "jwt" || src.Transform == "jwt":
					transform = "jwt"
					conf = 0.94
				case occ.Transform == "base64" || src.Transform == "base64":
					transform = "base64"
					conf = 0.92
				case occ.Transform == "cookie" || src.Transform == "cookie":
					transform = "cookie"
					conf = 0.98
				}
				if sessionMatch {
					conf = minFloat(0.99, conf+0.03)
				}
				eidRaw := fmt.Sprintf("%d|%s|%d|%s|%s", src.ExchangeID, src.Path, ex.ID, occ.Location, occ.Path)
				sum := sha256.Sum256([]byte(eidRaw))
				eid := "edge_" + hex.EncodeToString(sum[:8])
				edge := model.CausalEdge{
					ID: eid, FromExchange: src.ExchangeID, ToExchange: ex.ID,
					FromTemplate: src.Template, ToTemplate: tmpl,
					FromPath: src.Path, ToLocation: occ.Location, ToPath: occ.Path,
					Transform: transform, Confidence: conf, SessionMatch: sessionMatch, SampleValue: occ.Value,
				}
				key := fmt.Sprintf("%d|%s|%d|%s|%s", src.ExchangeID, src.Path, ex.ID, occ.Location, occ.Path)
				if prev, ok := byEdge[key]; !ok || score > prev.score {
					byEdge[key] = candidate{edge: edge, score: score}
				}
			}
		}
		cands := make([]candidate, 0, len(byEdge))
		for _, c := range byEdge {
			cands = append(cands, c)
		}
		sort.Slice(cands, func(i, j int) bool {
			if cands[i].score != cands[j].score {
				return cands[i].score > cands[j].score
			}
			return cands[i].edge.ID < cands[j].edge.ID
		})
		if len(cands) > 16 {
			cands = cands[:16]
		}
		for _, c := range cands {
			edges[c.edge.ID] = c.edge
		}

		// Index this exchange's response values for future requests.
		var respOccs []valueOcc
		extractor.extractResponseValues(ex, respBodies[ex.ID], &respOccs)
		setCookies := map[string]bool{}
		for _, c := range ex.ResponseHeaders.Values("Set-Cookie") {
			first := strings.SplitN(c, ";", 2)[0]
			kv := strings.SplitN(strings.TrimSpace(first), "=", 2)
			if len(kv) == 2 {
				setCookies[kv[1]] = true
			}
		}
		seen := map[string]bool{}
		for _, occ := range respOccs {
			if occ.Value == "" || seen[occ.Value+"|"+occ.Path] {
				continue
			}
			seen[occ.Value+"|"+occ.Path] = true
			list := index[occ.Value]
			list = append(list, sourceOcc{
				Value: occ.Value, Path: occ.Path, Transform: occ.Transform, ExchangeID: ex.ID, Seq: ex.Seq,
				Order: order, Template: tmpl, SessionKey: ex.SessionKey, SetCookies: setCookies, Exact: true,
			})
			if len(list) > 64 {
				list = list[len(list)-64:]
			}
			index[occ.Value] = list
		}
	}
	out := make([]model.CausalEdge, 0, len(edges))
	for _, e := range edges {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ToExchange != out[j].ToExchange {
			return orderOf[out[i].ToExchange] < orderOf[out[j].ToExchange]
		}
		if out[i].FromExchange != out[j].FromExchange {
			return orderOf[out[i].FromExchange] < orderOf[out[j].FromExchange]
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
