package infer

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

var (
	reAnyUUID   = regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	reISO8601   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2})?$`)
	reJWTValue  = regexp.MustCompile(`^eyJ[A-Za-z0-9_-]{6,}\.[A-Za-z0-9_-]{6,}\.[A-Za-z0-9_-]*$`)
	reULIDValue = regexp.MustCompile(`^[0-9A-HJKMNP-TV-Z]{26}$`)
	reBracket   = regexp.MustCompile(`\[[^\]]*\]`)
)

type volatileSample struct {
	Key    string
	Value  any
	Sample string
	Shape  int
}

type NoiseModel struct {
	Fields      []model.NoiseField
	Headers     []string
	Rules       []model.NoiseRule
	fieldByNorm map[string]model.NoiseField
	volatile    map[string]bool
	headerSet   map[string]bool
}

func NormalizePath(path string) string {
	return reBracket.ReplaceAllString(path, "[*]")
}

func NormalizeKey(k string) string {
	k = strings.ToLower(strings.TrimSpace(k))
	return strings.NewReplacer("-", "", "_", "", " ", "").Replace(k)
}

func volatileKey(k string) bool {
	switch NormalizeKey(k) {
	case "requestid", "traceid", "spanid", "correlationid", "timestamp", "created", "createdat", "updatedat", "expiresat",
		"issuedat", "paidat", "cancelledat", "canceledat", "deletedat", "startedat", "finishedat", "completedat", "servertime",
		"ts", "etag", "nonce", "cursor", "nextcursor", "prevcursor", "sessionid", "random",
		"salt", "uuid", "requesttime", "processingtime", "servetime", "date", "xrequestid", "xtraceid", "xruntime", "responsetime":
		return true
	}
	return false
}

func isTimestampNumber(f float64) bool {
	return (f >= 1_500_000_000 && f <= 2_200_000_000) || (f >= 1_500_000_000_000 && f <= 2_200_000_000_000)
}

func AutoVolatile(path, key string, value any) (bool, string) {
	if volatileKey(key) {
		return true, "volatile key name"
	}
	switch v := value.(type) {
	case string:
		if reJWTValue.MatchString(v) {
			return true, "jwt token pattern"
		}
		if reAnyUUID.MatchString(v) {
			return true, "uuid pattern"
		}
		if reISO8601.MatchString(v) {
			return true, "iso-8601 timestamp pattern"
		}
		if reULIDValue.MatchString(v) {
			return true, "ulid pattern"
		}
		if isAllDigits(v) && (len(v) == 10 || len(v) == 13) {
			if f, err := strconv.ParseFloat(v, 64); err == nil && isTimestampNumber(f) {
				return true, "unix timestamp pattern"
			}
		}
	case json.Number:
		if f, err := v.Float64(); err == nil && isTimestampNumber(f) {
			return true, "unix timestamp pattern"
		}
	case float64:
		if isTimestampNumber(v) {
			return true, "unix timestamp pattern"
		}
	case int64:
		if isTimestampNumber(float64(v)) {
			return true, "unix timestamp pattern"
		}
	case int:
		if isTimestampNumber(float64(v)) {
			return true, "unix timestamp pattern"
		}
	}
	return false, ""
}

var dynamicHeaderNames = map[string]bool{
	"date": true, "etag": true, "x-request-id": true, "x-trace-id": true, "cf-ray": true, "age": true,
	"server-timing": true, "x-runtime": true, "x-response-time": true, "x-correlation-id": true,
	"x-amzn-trace-id": true, "x-vercel-id": true, "traceparent": true, "x-cloud-trace-context": true,
}

func IsDynamicHeader(name string) bool {
	return dynamicHeaderNames[strings.ToLower(strings.TrimSpace(name))]
}

func pathMatches(pattern, path string) bool {
	p := strings.TrimSpace(pattern)
	if p == "" {
		return false
	}
	if strings.HasPrefix(p, "header:") || strings.HasPrefix(p, "Header:") {
		return strings.EqualFold(p, path)
	}
	normP := NormalizePath(p)
	normPath := NormalizePath(path)
	if normP == normPath || p == path {
		return true
	}
	if !strings.Contains(p, "*") {
		return false
	}
	// Simple glob: * matches any sequence.
	var rb strings.Builder
	rb.WriteString("^")
	for _, r := range normP {
		if r == '*' {
			rb.WriteString(".*")
		} else {
			rb.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	rb.WriteString("$")
	re, err := regexp.Compile(rb.String())
	return err == nil && re.MatchString(normPath)
}

func RuleForPath(rules []model.NoiseRule, path string) (model.NoiseRule, bool) {
	// Last matching rule wins so explicit user overrides are deterministic.
	for i := len(rules) - 1; i >= 0; i-- {
		if pathMatches(rules[i].Path, path) {
			return rules[i], true
		}
	}
	return model.NoiseRule{}, false
}

func NormalizeRules(rules []model.NoiseRule) []model.NoiseRule {
	out := make([]model.NoiseRule, 0, len(rules))
	seen := map[string]int{}
	for _, r := range rules {
		r.Path = strings.TrimSpace(r.Path)
		r.Action = strings.ToLower(strings.TrimSpace(r.Action))
		if r.Action == "volatile" || r.Action == "mask" {
			r.Action = model.RuleIgnore
		}
		if r.Path == "" || (r.Action != model.RuleIgnore && r.Action != model.RuleStrong) {
			continue
		}
		key := strings.ToLower(r.Path)
		if i, ok := seen[key]; ok {
			out[i] = r
		} else {
			seen[key] = len(out)
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

func collectJSONSamples(v any, path, key string, sampleID int, out map[string][]volatileSample) {
	switch x := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			childPath := path + "." + k
			val := x[k]
			if _, isObj := val.(map[string]any); isObj {
				collectJSONSamples(val, childPath, k, sampleID, out)
			} else if _, isArr := val.([]any); isArr {
				collectJSONSamples(val, childPath+"[*]", k, sampleID, out)
			} else {
				np := NormalizePath(childPath)
				out[np] = append(out[np], volatileSample{Key: k, Value: val, Sample: fmt.Sprint(val), Shape: sampleID})
			}
		}
	case []any:
		for _, item := range x {
			switch item.(type) {
			case map[string]any, []any:
				collectJSONSamples(item, path, key, sampleID, out)
			default:
				np := NormalizePath(path)
				out[np] = append(out[np], volatileSample{Key: key, Value: item, Sample: fmt.Sprint(item), Shape: sampleID})
			}
		}
	}
}

func decodeJSONUseNumber(b []byte) (any, bool) {
	dec := json.NewDecoder(strings.NewReader(string(b)))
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

// ClassifyNoise performs multi-sample statistical classification over exchanges.
func ClassifyNoise(exchanges []*model.Exchange, bodies map[int64][]byte, rules []model.NoiseRule) NoiseModel {
	rules = NormalizeRules(rules)
	samplesByPath := map[string][]volatileSample{}
	shapeCounts := map[string]int{}
	headerValues := map[string]map[string]bool{}
	headerNames := map[string]string{}

	for _, ex := range exchanges {
		body := bodies[ex.ID]
		if len(body) == 0 {
			continue
		}
		shapeKey := ex.EndpointKey() + "|" + ex.Path + "|" + ex.Query + "|" + ex.RequestBodyHash
		shapeID, ok := shapeCounts[shapeKey]
		if !ok {
			shapeID = len(shapeCounts)
			shapeCounts[shapeKey] = shapeID
		}
		ct := ex.ResponseContentType
		if codecIsJSON(ct) {
			if v, ok := decodeJSONUseNumber(body); ok {
				collectJSONSamples(v, "$", "", shapeID, samplesByPath)
			}
		}
		if ex.Protocol == model.ProtoSSE {
			idx := 0
			for _, ev := range parseSSEEvents(body) {
				if ev.Data == "" || strings.TrimSpace(ev.Data) == "[DONE]" {
					continue
				}
				if v, ok := decodeJSONUseNumber([]byte(ev.Data)); ok {
					collectJSONSamples(v, fmt.Sprintf("$.sse[%d]", idx), "", shapeID, samplesByPath)
				}
				idx++
			}
		}
		if ex.Protocol == model.ProtoWS {
			for _, fr := range ex.Frames {
				if fr.Direction != model.DirS2C || fr.Kind != model.FrameText {
					continue
				}
				if v, ok := decodeJSONUseNumber([]byte(fr.Text)); ok {
					collectJSONSamples(v, "$.ws[0]", "", shapeID, samplesByPath)
				}
			}
		}
		for name, vv := range ex.ResponseHeaders {
			lname := strings.ToLower(name)
			if headerNames[lname] == "" {
				headerNames[lname] = name
			}
			if headerValues[lname] == nil {
				headerValues[lname] = map[string]bool{}
			}
			for _, v := range vv {
				headerValues[lname][v] = true
			}
		}
	}

	// Normalize SSE/WS path indices for field grouping.
	grouped := map[string][]volatileSample{}
	keyFor := map[string]string{}
	for path, samples := range samplesByPath {
		np := NormalizePath(path)
		grouped[np] = append(grouped[np], samples...)
		if len(samples) > 0 {
			keyFor[np] = samples[0].Key
		}
	}

	var fields []model.NoiseField
	for path, samples := range grouped {
		if len(samples) == 0 {
			continue
		}
		key := keyFor[path]
		first := samples[0]
		auto, reason := AutoVolatile(path, first.Key, first.Value)
		distinct := map[string]bool{}
		entropySum := 0.0
		strCount := 0
		for _, s := range samples {
			distinct[s.Sample] = true
			if str, ok := s.Value.(string); ok {
				entropySum += shannonEntropy(str)
				strCount++
			}
		}
		kind := ""
		confidence := 0.0
		if auto {
			kind = "regex/keyword"
			confidence = 0.95
		} else if len(distinct) >= 2 && len(samples) >= 2 && strCount == len(samples) {
			avgEntropy := entropySum / float64(strCount)
			minLen := 999
			for _, s := range samples {
				if l := len(s.Sample); l < minLen {
					minLen = l
				}
			}
			if len(distinct) == len(samples) && minLen >= 16 && avgEntropy >= 4.0 {
				kind = "entropy"
				reason = "high shannon entropy with full multi-sample diversity"
				confidence = 0.85
			}
		}
		if !auto && kind == "" {
			// Single-sample auto classification on every value (e.g. one field is a UUID).
			for _, s := range samples {
				if ok, r := AutoVolatile(path, s.Key, s.Value); ok {
					kind, reason, confidence = "regex/keyword", r, 0.9
					break
				}
			}
		}
		if kind == "" {
			continue
		}
		fields = append(fields, model.NoiseField{
			Path: path, Key: key, Kind: kind, Reason: reason, Source: "auto", Confidence: confidence,
			Samples: len(samples), Distinct: len(distinct),
		})
	}

	// Dynamic headers.
	var headers []string
	for lname, vals := range headerValues {
		name := headerNames[lname]
		if IsDynamicHeader(lname) || (len(vals) > 1 && strings.HasPrefix(lname, "x-") && (strings.Contains(lname, "trace") || strings.Contains(lname, "request-id") || strings.Contains(lname, "runtime"))) {
			headers = append(headers, name)
		}
	}
	sort.Strings(headers)
	sort.Slice(fields, func(i, j int) bool { return fields[i].Path < fields[j].Path })

	model := NoiseModel{Fields: fields, Headers: headers, Rules: rules}
	model.rebuild(rules)
	return model
}

func (m *NoiseModel) rebuild(rules []model.NoiseRule) {
	m.Rules = NormalizeRules(rules)
	m.fieldByNorm = map[string]model.NoiseField{}
	m.volatile = map[string]bool{}
	m.headerSet = map[string]bool{}
	for _, f := range m.Fields {
		np := NormalizePath(f.Path)
		m.fieldByNorm[np] = f
		m.volatile[np] = true
	}
	for _, h := range m.Headers {
		m.headerSet[strings.ToLower(h)] = true
	}
	// Apply explicit rule overrides.
	for _, r := range m.Rules {
		if strings.HasPrefix(strings.ToLower(r.Path), "header:") {
			lname := strings.ToLower(strings.TrimSpace(r.Path[len("header:"):]))
			if r.Action == model.RuleStrong {
				delete(m.headerSet, lname)
			} else {
				m.headerSet[lname] = true
			}
			continue
		}
		np := NormalizePath(r.Path)
		if r.Action == model.RuleStrong {
			delete(m.volatile, np)
			delete(m.fieldByNorm, np)
		} else if !strings.Contains(r.Path, "*") {
			m.volatile[np] = true
			if _, ok := m.fieldByNorm[np]; !ok {
				m.fieldByNorm[np] = model.NoiseField{Path: np, Kind: "rule", Reason: r.Reason, Source: "rule", Confidence: 1}
			}
		}
	}
	// Add rule-backed ignore fields to visible fields list if absent.
	for _, r := range m.Rules {
		if r.Action != model.RuleIgnore || strings.HasPrefix(strings.ToLower(r.Path), "header:") {
			continue
		}
		np := NormalizePath(r.Path)
		if _, ok := m.fieldByNorm[np]; !ok {
			f := model.NoiseField{Path: np, Kind: "rule", Reason: r.Reason, Source: "rule", Confidence: 1}
			m.fieldByNorm[np] = f
		}
	}
	m.Fields = make([]model.NoiseField, 0, len(m.fieldByNorm))
	for _, f := range m.fieldByNorm {
		m.Fields = append(m.Fields, f)
	}
	sort.Slice(m.Fields, func(i, j int) bool { return m.Fields[i].Path < m.Fields[j].Path })
	m.Headers = make([]string, 0, len(m.headerSet))
	for lname := range m.headerSet {
		m.Headers = append(m.Headers, lname)
	}
	sort.Strings(m.Headers)
}

func (m *NoiseModel) WithRules(rules []model.NoiseRule) NoiseModel {
	cp := *m
	cp.Fields = append([]model.NoiseField(nil), m.Fields...)
	cp.Headers = append([]string(nil), m.Headers...)
	cp.rebuild(rules)
	return cp
}

func (m *NoiseModel) IsVolatilePath(path string) bool {
	if m == nil {
		return false
	}
	if r, ok := RuleForPath(m.Rules, path); ok {
		return r.Action == model.RuleIgnore
	}
	np := NormalizePath(path)
	if m.volatile[np] {
		return true
	}
	if f, ok := m.fieldByNorm[np]; ok {
		return f.Source != "strong"
	}
	// Wildcard ignore rule support.
	for _, r := range m.Rules {
		if r.Action == model.RuleIgnore && strings.Contains(r.Path, "*") && pathMatches(r.Path, path) {
			return true
		}
	}
	return false
}

func (m *NoiseModel) IsVolatileHeader(name string) bool {
	if m == nil {
		return false
	}
	lname := strings.ToLower(strings.TrimSpace(name))
	if r, ok := RuleForPath(m.Rules, "header:"+name); ok {
		return r.Action == model.RuleIgnore
	}
	return m.headerSet[lname] || IsDynamicHeader(lname)
}

func shannonEntropy(s string) float64 {
	if s == "" {
		return 0
	}
	counts := map[rune]int{}
	n := 0
	for _, r := range s {
		counts[r]++
		n++
	}
	var h float64
	for _, c := range counts {
		p := float64(c) / float64(n)
		h -= p * math.Log2(p)
	}
	return h
}

func codecIsJSON(ct string) bool {
	ct = strings.ToLower(strings.TrimSpace(strings.Split(ct, ";")[0]))
	return ct == "application/json" || strings.HasSuffix(ct, "+json")
}

type simpleSSEEvent struct {
	Event string
	Data  string
	ID    string
}

func parseSSEEvents(body []byte) []simpleSSEEvent {
	// Deferred to proxy.ParseSSE via analyze helper; duplicated minimal parser avoids import cycles.
	lines := strings.Split(strings.ReplaceAll(string(body), "\r\n", "\n"), "\n")
	var out []simpleSSEEvent
	var ev simpleSSEEvent
	has := false
	for _, line := range lines {
		if line == "" {
			if has {
				out = append(out, ev)
			}
			ev = simpleSSEEvent{}
			has = false
			continue
		}
		if strings.HasPrefix(line, "event:") {
			ev.Event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			has = true
		} else if strings.HasPrefix(line, "data:") {
			d := strings.TrimPrefix(line, "data:")
			d = strings.TrimPrefix(d, " ")
			if ev.Data != "" {
				ev.Data += "\n" + d
			} else {
				ev.Data = d
			}
			has = true
		} else if strings.HasPrefix(line, "id:") {
			ev.ID = strings.TrimSpace(strings.TrimPrefix(line, "id:"))
			has = true
		}
	}
	if has {
		out = append(out, ev)
	}
	return out
}
