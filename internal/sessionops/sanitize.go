package sessionops

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/n44897162-eng/wiretwin/internal/codec"
	"github.com/n44897162-eng/wiretwin/internal/infer"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

type RegexRule struct {
	Name        string `yaml:"name" json:"name"`
	Pattern     string `yaml:"pattern" json:"pattern"`
	Replacement string `yaml:"replacement" json:"replacement"`
}

type JSONPathRule struct {
	Path        string `yaml:"path" json:"path"`
	Replacement string `yaml:"replacement" json:"replacement"`
}

type RuleFile struct {
	Regex    []RegexRule    `yaml:"regex" json:"regex"`
	JSONPath []JSONPathRule `yaml:"jsonpath" json:"jsonpath"`
}

type SanitizeRules struct {
	Regex       []RegexRule
	JSONPath    []JSONPathRule
	RedactLeaks bool
	Replacement string
}

func ParseRulesFile(path string) (RuleFile, error) {
	var rf RuleFile
	b, err := os.ReadFile(path)
	if err != nil {
		return rf, err
	}
	if err := yaml.Unmarshal(b, &rf); err != nil {
		return rf, fmt.Errorf("parse rules %s: %w", path, err)
	}
	return rf, nil
}

type leakSpan struct {
	Type  string
	Start int
	End   int
	Value string
}

var (
	reJWT        = regexp.MustCompile(`eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`)
	reKnownKey   = regexp.MustCompile(`\b(?:sk-[A-Za-z0-9]{16,}|ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|AKIA[0-9A-Z]{16}|AIza[0-9A-Za-z_-]{30,}|xox[baprs]-[A-Za-z0-9-]{10,})\b`)
	reContextKey = regexp.MustCompile(`(?i)\b(?:api[_-]?key|apikey|access[_-]?token|auth[_-]?token|secret|password)\b\s*[:=]\s*["']?([A-Za-z0-9_\-\.]{12,})`)
	reEmail      = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
	rePhone      = regexp.MustCompile(`(?:\+?86[-\s]?)?1[3-9]\d{9}`)
	reCard       = regexp.MustCompile(`\b(?:\d[ -]?){13,19}\b`)
)

func luhnValid(digits string) bool {
	if len(digits) < 13 || len(digits) > 19 {
		return false
	}
	sum := 0
	double := false
	for i := len(digits) - 1; i >= 0; i-- {
		d := int(digits[i] - '0')
		if d < 0 || d > 9 {
			return false
		}
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return sum%10 == 0
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

func findLeaks(s string) []leakSpan {
	if s == "" {
		return nil
	}
	var spans []leakSpan
	add := func(typ string, loc []int) {
		if len(loc) < 2 || loc[0] < 0 || loc[1] > len(s) || loc[0] >= loc[1] {
			return
		}
		spans = append(spans, leakSpan{Type: typ, Start: loc[0], End: loc[1], Value: s[loc[0]:loc[1]]})
	}
	for _, loc := range reJWT.FindAllStringIndex(s, -1) {
		add("jwt", loc)
	}
	for _, loc := range reKnownKey.FindAllStringIndex(s, -1) {
		add("api_key", loc)
	}
	for _, m := range reContextKey.FindAllStringSubmatchIndex(s, -1) {
		if len(m) >= 4 {
			add("api_key", m[2:4])
		}
	}
	for _, loc := range reEmail.FindAllStringIndex(s, -1) {
		add("email", loc)
	}
	for _, loc := range rePhone.FindAllStringIndex(s, -1) {
		// Avoid matching a phone-length substring inside a longer digit run.
		if loc[0] > 0 && isDigit(s[loc[0]-1]) {
			continue
		}
		if loc[1] < len(s) && isDigit(s[loc[1]]) {
			continue
		}
		add("phone", loc)
	}
	for _, loc := range reCard.FindAllStringIndex(s, -1) {
		raw := s[loc[0]:loc[1]]
		var digits strings.Builder
		for i := 0; i < len(raw); i++ {
			if isDigit(raw[i]) {
				digits.WriteByte(raw[i])
			}
		}
		if luhnValid(digits.String()) {
			add("bank_card", loc)
		}
	}
	// Deduplicate overlapping spans, preferring the earliest/longest match.
	sort.SliceStable(spans, func(i, j int) bool {
		if spans[i].Start != spans[j].Start {
			return spans[i].Start < spans[j].Start
		}
		return spans[i].End > spans[j].End
	})
	var out []leakSpan
	lastEnd := -1
	for _, sp := range spans {
		if sp.Start < lastEnd {
			continue
		}
		out = append(out, sp)
		lastEnd = sp.End
	}
	return out
}

func maskLeak(v string) string {
	r := []rune(v)
	if len(r) <= 6 {
		return "***"
	}
	return string(r[:2]) + "***" + string(r[len(r)-2:])
}

func redactLeaks(s, replacement string) string {
	if replacement == "" {
		replacement = "[REDACTED]"
	}
	spans := findLeaks(s)
	if len(spans) == 0 {
		return s
	}
	var b strings.Builder
	pos := 0
	for _, sp := range spans {
		b.WriteString(s[pos:sp.Start])
		b.WriteString(replacement)
		pos = sp.End
	}
	b.WriteString(s[pos:])
	return b.String()
}

type compiledRegex struct {
	name string
	re   *regexp.Regexp
	repl string
}

type jsonPathSeg struct {
	key      string
	index    int
	wildcard bool
	isIndex  bool
}

func parseJSONPath(p string) ([]jsonPathSeg, error) {
	p = strings.TrimSpace(p)
	if p == "" || p[0] != '$' {
		return nil, fmt.Errorf("jsonpath must start with $: %q", p)
	}
	var segs []jsonPathSeg
	i := 1
	for i < len(p) {
		switch p[i] {
		case '.':
			i++
			if i < len(p) && p[i] == '*' {
				segs = append(segs, jsonPathSeg{wildcard: true})
				i++
				continue
			}
			start := i
			for i < len(p) && p[i] != '.' && p[i] != '[' {
				i++
			}
			if start == i {
				return nil, fmt.Errorf("empty jsonpath key in %q", p)
			}
			segs = append(segs, jsonPathSeg{key: p[start:i]})
		case '[':
			end := strings.IndexByte(p[i:], ']')
			if end < 0 {
				return nil, fmt.Errorf("unclosed [ in jsonpath %q", p)
			}
			inner := strings.TrimSpace(p[i+1 : i+end])
			i += end + 1
			if inner == "*" {
				segs = append(segs, jsonPathSeg{wildcard: true})
			} else if len(inner) >= 2 && (inner[0] == '\'' || inner[0] == '"') && inner[len(inner)-1] == inner[0] {
				segs = append(segs, jsonPathSeg{key: inner[1 : len(inner)-1]})
			} else if n, err := strconv.Atoi(inner); err == nil {
				segs = append(segs, jsonPathSeg{index: n, isIndex: true})
			} else {
				segs = append(segs, jsonPathSeg{key: inner})
			}
		default:
			return nil, fmt.Errorf("unsupported jsonpath syntax at %q", p[i:])
		}
	}
	return segs, nil
}

func applyJSONPath(v any, segs []jsonPathSeg, repl string) any {
	if len(segs) == 0 {
		return repl
	}
	seg := segs[0]
	rest := segs[1:]
	switch x := v.(type) {
	case map[string]any:
		if seg.wildcard {
			for k, vv := range x {
				x[k] = applyJSONPath(vv, rest, repl)
			}
			return x
		}
		if seg.isIndex {
			return x
		}
		if vv, ok := x[seg.key]; ok {
			x[seg.key] = applyJSONPath(vv, rest, repl)
		}
		return x
	case []any:
		if seg.wildcard {
			for i := range x {
				x[i] = applyJSONPath(x[i], rest, repl)
			}
			return x
		}
		if seg.isIndex {
			if seg.index >= 0 && seg.index < len(x) {
				x[seg.index] = applyJSONPath(x[seg.index], rest, repl)
			}
			return x
		}
		return x
	default:
		return v
	}
}

type Sanitizer struct {
	regex     []compiledRegex
	jsonpaths []struct {
		path []jsonPathSeg
		repl string
	}
	redactLeaks bool
	replacement string
}

func NewSanitizer(rules SanitizeRules) (*Sanitizer, error) {
	repl := rules.Replacement
	if repl == "" {
		repl = "[REDACTED]"
	}
	s := &Sanitizer{redactLeaks: rules.RedactLeaks, replacement: repl}
	for _, r := range rules.Regex {
		if strings.TrimSpace(r.Pattern) == "" {
			continue
		}
		re, err := regexp.Compile(r.Pattern)
		if err != nil {
			return nil, fmt.Errorf("compile regex %q: %w", r.Pattern, err)
		}
		rr := r.Replacement
		if rr == "" {
			rr = repl
		}
		s.regex = append(s.regex, compiledRegex{name: r.Name, re: re, repl: rr})
	}
	for _, r := range rules.JSONPath {
		if strings.TrimSpace(r.Path) == "" {
			continue
		}
		segs, err := parseJSONPath(r.Path)
		if err != nil {
			return nil, err
		}
		rr := r.Replacement
		if rr == "" {
			rr = repl
		}
		s.jsonpaths = append(s.jsonpaths, struct {
			path []jsonPathSeg
			repl string
		}{segs, rr})
	}
	return s, nil
}

func (s *Sanitizer) Text(in string) string {
	out := in
	for _, r := range s.regex {
		out = r.re.ReplaceAllString(out, r.repl)
	}
	if s.redactLeaks {
		out = redactLeaks(out, s.replacement)
	}
	return out
}

func (s *Sanitizer) JSONValue(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, vv := range x {
			x[k] = s.JSONValue(vv)
		}
		return x
	case []any:
		for i := range x {
			x[i] = s.JSONValue(x[i])
		}
		return x
	case string:
		return s.Text(x)
	case json.Number:
		if s.redactLeaks && len(findLeaks(x.String())) > 0 {
			return s.replacement
		}
		return x
	case float64:
		if s.redactLeaks {
			str := strconv.FormatFloat(x, 'f', -1, 64)
			if len(findLeaks(str)) > 0 {
				return s.replacement
			}
		}
		return x
	default:
		return v
	}
}

func (s *Sanitizer) Body(data []byte, contentType, contentEncoding string) []byte {
	if len(data) == 0 {
		return data
	}
	mt := codec.MediaType(contentType)
	if mt != "" && codec.IsBinary(mt) {
		return data
	}
	enc := strings.TrimSpace(contentEncoding)
	encoded := enc != "" && !strings.EqualFold(enc, "identity")
	raw := data
	if encoded {
		dec, err := codec.Decode(data, enc)
		if err != nil {
			return data
		}
		raw = dec
	}
	out := raw
	isJSON := codec.IsJSON(contentType) || looksLikeJSON(raw)
	if isJSON {
		if v, ok := decodeJSONValue(raw); ok {
			v = s.JSONValue(v)
			for _, jp := range s.jsonpaths {
				v = applyJSONPath(v, jp.path, jp.repl)
			}
			if b, err := json.Marshal(v); err == nil {
				out = b
			}
		} else {
			out = []byte(s.Text(string(raw)))
		}
	} else if codec.IsTextual(contentType) || contentType == "" || isTextBytes(raw) {
		out = []byte(s.Text(string(raw)))
	}
	if encoded {
		if bytes.Equal(out, raw) {
			return data
		}
		re, err := codec.Encode(out, enc)
		if err != nil {
			return data
		}
		return re
	}
	return out
}

func decodeJSONValue(b []byte) (any, bool) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return nil, false
	}
	return v, true
}

func looksLikeJSON(b []byte) bool {
	t := bytes.TrimSpace(b)
	return len(t) > 0 && (t[0] == '{' || t[0] == '[')
}

func isTextBytes(b []byte) bool {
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

func sanitizeHeaders(s *Sanitizer, h model.Headers) model.Headers {
	out := make(model.Headers, len(h))
	for k, vv := range h {
		nv := make([]string, len(vv))
		for i, v := range vv {
			nv[i] = s.Text(v)
		}
		out[k] = nv
	}
	return out
}

func sanitizeMeta(s *Sanitizer, m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = sanitizeMetaValue(s, v)
	}
	return out
}

func sanitizeMetaValue(s *Sanitizer, v any) any {
	switch x := v.(type) {
	case string:
		return s.Text(x)
	case map[string]any:
		return sanitizeMeta(s, x)
	case []any:
		out := make([]any, len(x))
		for i := range x {
			out[i] = sanitizeMetaValue(s, x[i])
		}
		return out
	default:
		return v
	}
}

// Sanitize copies the source session into dst applying custom regex/JSONPath
// rules and optional built-in leak redaction, then returns before/after audits.
type SanitizeReport struct {
	SessionID string         `json:"session_id"`
	Name      string         `json:"name"`
	Exchanges int            `json:"exchanges"`
	Rules     map[string]int `json:"rules"`
	Before    *LeakReport    `json:"before"`
	After     *LeakReport    `json:"after"`
}

func Sanitize(src *storage.Store, srcSessionID string, dst *storage.Store, name string, rules SanitizeRules) (*model.Session, *SanitizeReport, error) {
	san, err := NewSanitizer(rules)
	if err != nil {
		return nil, nil, err
	}
	srcSess, err := src.GetSession(srcSessionID)
	if err != nil {
		return nil, nil, err
	}
	before, err := Audit(src, srcSessionID)
	if err != nil {
		return nil, nil, err
	}
	if name == "" {
		name = srcSess.Name + " (sanitized)"
	}
	dstSess, err := dst.CreateSession(name, "sanitize")
	if err != nil {
		return nil, nil, err
	}
	exchanges, err := src.ListExchanges(srcSessionID)
	if err != nil {
		return nil, nil, err
	}
	count := 0
	for _, ex := range exchanges {
		err := CopyExchange(src, dst, dstSess.ID, ex, func(data *ExchangeData) error {
			d := data.Ex
			reqEnc := d.RequestHeaders.Get("Content-Encoding")
			respEnc := d.ResponseHeaders.Get("Content-Encoding")
			d.RequestHeaders = sanitizeHeaders(san, d.RequestHeaders)
			d.ResponseHeaders = sanitizeHeaders(san, d.ResponseHeaders)
			d.Trailers = sanitizeHeaders(san, d.Trailers)
			d.Host = san.Text(d.Host)
			d.Path = san.Text(d.Path)
			d.Template = san.Text(d.Template)
			d.GraphQLOp = san.Text(d.GraphQLOp)
			d.SessionKey = san.Text(d.SessionKey)
			d.Query = san.Text(d.Query)
			d.URL = san.Text(d.URL)
			d.RequestPreview = san.Text(d.RequestPreview)
			d.ResponsePreview = san.Text(d.ResponsePreview)
			d.Error = san.Text(d.Error)
			d.Meta = sanitizeMeta(san, d.Meta)
			data.ReqBody = san.Body(data.ReqBody, d.RequestContentType, reqEnc)
			data.RespBody = san.Body(data.RespBody, d.ResponseContentType, respEnc)
			for i := range data.Frames {
				f := &data.Frames[i]
				if f.Kind == model.FrameText || f.Kind == model.FrameSSE {
					if len(data.FramePayloads[i]) > 0 {
						sanitized := []byte(san.Text(string(data.FramePayloads[i])))
						data.FramePayloads[i] = sanitized
						if len(sanitized) > 1024 {
							f.Text = string(sanitized[:1024])
						} else {
							f.Text = string(sanitized)
						}
					} else if f.Text != "" {
						f.Text = san.Text(f.Text)
					}
				}
				if f.Meta != nil {
					f.Meta = sanitizeMeta(san, f.Meta)
				}
			}
			return nil
		})
		if err != nil {
			return nil, nil, err
		}
		count++
	}
	after, err := Audit(dst, dstSess.ID)
	if err != nil {
		return nil, nil, err
	}
	copyNoiseRules(src, srcSessionID, dst, dstSess.ID)
	if _, err := infer.AnalyzeAndSave(dst, dstSess.ID, nil); err != nil {
		return nil, nil, err
	}
	report := &SanitizeReport{
		SessionID: dstSess.ID, Name: dstSess.Name, Exchanges: count,
		Rules:  map[string]int{"regex": len(san.regex), "jsonpath": len(san.jsonpaths)},
		Before: before, After: after,
	}
	return dstSess, report, nil
}

// ---- Leak audit ----

type LeakFinding struct {
	ExchangeID int64  `json:"exchange_id"`
	Seq        int    `json:"seq"`
	Method     string `json:"method"`
	Path       string `json:"path"`
	Location   string `json:"location"`
	Type       string `json:"type"`
	Masked     string `json:"masked"`
}

type LeakReport struct {
	SessionID string         `json:"session_id"`
	Exchanges int            `json:"exchanges"`
	Total     int            `json:"total"`
	ByType    map[string]int `json:"by_type"`
	Findings  []LeakFinding  `json:"findings"`
}

func (r *LeakReport) scan(ex *model.Exchange, location, text string, seen map[string]bool) {
	for _, sp := range findLeaks(text) {
		key := fmt.Sprintf("%d|%s|%s|%s", ex.ID, location, sp.Type, sp.Value)
		if seen[key] {
			continue
		}
		seen[key] = true
		r.Findings = append(r.Findings, LeakFinding{
			ExchangeID: ex.ID, Seq: ex.Seq, Method: ex.Method, Path: ex.Path,
			Location: location, Type: sp.Type, Masked: maskLeak(sp.Value),
		})
		r.Total++
		r.ByType[sp.Type]++
	}
}

func Audit(src *storage.Store, sessionID string) (*LeakReport, error) {
	if _, err := src.GetSession(sessionID); err != nil {
		return nil, err
	}
	exchanges, err := src.ListExchanges(sessionID)
	if err != nil {
		return nil, err
	}
	report := &LeakReport{SessionID: sessionID, Exchanges: len(exchanges), ByType: map[string]int{}, Findings: []LeakFinding{}}
	seen := map[string]bool{}
	for _, ex := range exchanges {
		for _, k := range ex.RequestHeaders.SortedKeys() {
			for _, v := range ex.RequestHeaders[k] {
				report.scan(ex, "header:"+k, v, seen)
			}
		}
		for _, k := range ex.ResponseHeaders.SortedKeys() {
			for _, v := range ex.ResponseHeaders[k] {
				report.scan(ex, "header:"+k, v, seen)
			}
		}
		for _, k := range ex.Trailers.SortedKeys() {
			for _, v := range ex.Trailers[k] {
				report.scan(ex, "trailer:"+k, v, seen)
			}
		}
		report.scan(ex, "path", ex.Path, seen)
		report.scan(ex, "template", ex.Template, seen)
		report.scan(ex, "host", ex.Host, seen)
		report.scan(ex, "graphql_op", ex.GraphQLOp, seen)
		report.scan(ex, "session_key", ex.SessionKey, seen)
		report.scan(ex, "query", ex.Query, seen)
		report.scan(ex, "url", ex.URL, seen)
		report.scan(ex, "request_preview", ex.RequestPreview, seen)
		report.scan(ex, "response_preview", ex.ResponsePreview, seen)
		if ex.RequestBodyHash != "" {
			if b, berr := src.GetBlob(ex.RequestBodyHash); berr == nil && len(b) > 0 {
				if dec, derr := codec.Decode(b, ex.RequestHeaders.Get("Content-Encoding")); derr == nil {
					b = dec
				}
				if shouldScanBody(ex.RequestContentType, b) {
					report.scan(ex, "request_body", string(b), seen)
				}
			}
		}
		if ex.ResponseBodyHash != "" {
			if b, berr := src.GetBlob(ex.ResponseBodyHash); berr == nil && len(b) > 0 {
				if dec, derr := codec.Decode(b, ex.ResponseHeaders.Get("Content-Encoding")); derr == nil {
					b = dec
				}
				if shouldScanBody(ex.ResponseContentType, b) {
					report.scan(ex, "response_body", string(b), seen)
				}
			}
		}
		if frames, ferr := src.GetFrames(ex.ID); ferr == nil {
			for i, f := range frames {
				if f.Kind != model.FrameText && f.Kind != model.FrameSSE {
					continue
				}
				if f.DataHash != "" {
					if b, berr := src.GetBlob(f.DataHash); berr == nil {
						report.scan(ex, fmt.Sprintf("frame[%d]", i), string(b), seen)
					}
				} else if f.Text != "" {
					report.scan(ex, fmt.Sprintf("frame[%d]", i), f.Text, seen)
				}
			}
		}
	}
	sort.SliceStable(report.Findings, func(i, j int) bool {
		if report.Findings[i].Seq != report.Findings[j].Seq {
			return report.Findings[i].Seq < report.Findings[j].Seq
		}
		if report.Findings[i].Location != report.Findings[j].Location {
			return report.Findings[i].Location < report.Findings[j].Location
		}
		return report.Findings[i].Type < report.Findings[j].Type
	})
	return report, nil
}

func shouldScanBody(contentType string, b []byte) bool {
	mt := codec.MediaType(contentType)
	if mt != "" && codec.IsBinary(mt) {
		return false
	}
	return codec.IsTextual(contentType) || mt == "" || isTextBytes(b)
}

var ErrNoRules = errors.New("no sanitize rules provided (use --regex, --jsonpath, --rules or --redact-leaks)")
