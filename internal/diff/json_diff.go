package diff

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/n44897162-eng/wiretwin/internal/infer"
	"github.com/n44897162-eng/wiretwin/internal/model"
)

type findingContext struct {
	ex       *model.Exchange
	template string
}

type jsonDiffer struct {
	noise    *infer.NoiseModel
	epsilon  float64
	ctx      findingContext
	findings []Finding
	limit    int
	stopped  bool
}

// CompareJSONShadow compares two JSON values without an exchange context; it is
// used by the live shadow diff engine while traffic is still in flight.
func CompareJSONShadow(a, b any, basePath string, noise *infer.NoiseModel, epsilon float64) []Finding {
	return CompareJSONValues(a, b, basePath, noise, epsilon, findingContext{ex: &model.Exchange{}, template: "shadow"})
}

func CompareJSONValues(a, b any, basePath string, noise *infer.NoiseModel, epsilon float64, ctx findingContext) []Finding {
	d := &jsonDiffer{noise: noise, epsilon: epsilon, ctx: ctx, limit: 250}
	d.compare(a, b, basePath, "")
	return d.findings
}

func (d *jsonDiffer) add(category, path, message string, a, b any, breaking, noiseClassified bool) {
	if d.stopped {
		return
	}
	if len(d.findings) >= d.limit {
		d.stopped = true
		f := makeFinding(d.ctx.ex, d.ctx.template, CatSchemaBreak, "difference_limit", "difference limit reached; further changes omitted", d.limit, "> limit", true)
		d.findings = append(d.findings, f)
		return
	}
	f := makeFinding(d.ctx.ex, d.ctx.template, category, path, message, compactForFinding(a), compactForFinding(b), breaking)
	f.NoiseClassified = noiseClassified
	d.findings = append(d.findings, f)
}

func compactForFinding(v any) any {
	if v == nil {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	if len(b) > 1800 {
		return string(b[:1800]) + "...(truncated)"
	}
	return v
}

func jsonKind(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case string:
		return "string"
	case json.Number:
		s := v.(json.Number).String()
		if !strings.ContainsAny(s, ".eE") {
			return "integer"
		}
		return "number"
	case float64, float32:
		return "number"
	case int, int64, int32:
		return "integer"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return fmt.Sprintf("%T", v)
}

func toFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case int32:
		return float64(x), true
	}
	return 0, false
}

func scalarString(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return x
	case bool:
		return strconv.FormatBool(x)
	case json.Number:
		return x.String()
	case float64:
		if x == math.Trunc(x) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	}
	return fmt.Sprint(v)
}

func valuesEqual(a, b any, epsilon float64) bool {
	ka, kb := jsonKind(a), jsonKind(b)
	if (ka == "integer" || ka == "number") && (kb == "integer" || kb == "number") {
		fa, _ := toFloat(a)
		fb, _ := toFloat(b)
		return math.Abs(fa-fb) <= epsilon
	}
	if ka != kb {
		return false
	}
	switch ka {
	case "null":
		return true
	case "string", "boolean":
		return scalarString(a) == scalarString(b)
	case "array":
		aa, bb := a.([]any), b.([]any)
		if len(aa) != len(bb) {
			return false
		}
		for i := range aa {
			if !valuesEqual(aa[i], bb[i], epsilon) {
				return false
			}
		}
		return true
	case "object":
		ma, mb := a.(map[string]any), b.(map[string]any)
		if len(ma) != len(mb) {
			return false
		}
		for k, va := range ma {
			vb, ok := mb[k]
			if !ok || !valuesEqual(va, vb, epsilon) {
				return false
			}
		}
		return true
	}
	return fmt.Sprint(a) == fmt.Sprint(b)
}

func (d *jsonDiffer) isNoise(path, key string, a, b any) (bool, bool) {
	if r, ok := infer.RuleForPath(d.rulesSafe(), path); ok {
		return r.Action == model.RuleIgnore, true
	}
	if d.noise != nil && d.noise.IsVolatilePath(path) {
		return true, true
	}
	for _, v := range []any{a, b} {
		if v == nil {
			continue
		}
		if ok, _ := infer.AutoVolatile(path, key, v); ok {
			return true, true
		}
	}
	return false, false
}

func (d *jsonDiffer) rulesSafe() []model.NoiseRule {
	if d.noise == nil {
		return nil
	}
	return d.noise.Rules
}

func (d *jsonDiffer) underlyingCategory(a, b any, aOK, bOK bool) (string, string, bool) {
	if aOK && !bOK {
		return CatSchemaBreak, "field missing in B (noise-classified)", true
	}
	if !aOK && bOK {
		return CatFieldAdded, "field added in B (noise-classified)", false
	}
	ka, kb := jsonKind(a), jsonKind(b)
	if ka != kb {
		return CatTypeDrift, fmt.Sprintf("type drift: %s → %s (noise-classified)", ka, kb), true
	}
	return CatValueChange, fmt.Sprintf("value changed (noise-classified): %s → %s", shortVal(a), shortVal(b)), true
}

func shortVal(v any) string {
	s := scalarString(v)
	if len(s) > 80 {
		s = s[:80] + "…"
	}
	return s
}

func (d *jsonDiffer) compare(a, b any, path, key string) {
	if d.stopped {
		return
	}
	ka, kb := jsonKind(a), jsonKind(b)
	if noise, _ := d.isNoise(path, key, a, b); noise {
		if !valuesEqual(a, b, d.epsilon) {
			cat, msg, breaking := d.underlyingCategory(a, b, true, true)
			d.add(cat, path, msg, a, b, breaking, true)
		}
		return
	}
	if (ka == "integer" || ka == "number") && (kb == "integer" || kb == "number") {
		fa, _ := toFloat(a)
		fb, _ := toFloat(b)
		if math.Abs(fa-fb) > d.epsilon {
			d.add(CatValueChange, path, fmt.Sprintf("numeric value changed: %s → %s", scalarString(a), scalarString(b)), a, b, true, false)
		}
		return
	}
	if ka != kb {
		d.add(CatTypeDrift, path, fmt.Sprintf("type drift: %s → %s", ka, kb), a, b, true, false)
		return
	}
	switch ka {
	case "null":
		return
	case "boolean", "string":
		if scalarString(a) != scalarString(b) {
			d.add(CatValueChange, path, fmt.Sprintf("value changed: %s → %s", shortVal(a), shortVal(b)), a, b, true, false)
		}
	case "object":
		ma, mb := a.(map[string]any), b.(map[string]any)
		keysMap := map[string]bool{}
		for k := range ma {
			keysMap[k] = true
		}
		for k := range mb {
			keysMap[k] = true
		}
		keys := make([]string, 0, len(keysMap))
		for k := range keysMap {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			childPath := path + "." + k
			va, aOK := ma[k]
			vb, bOK := mb[k]
			if noise, _ := d.isNoise(childPath, k, va, vb); noise && (aOK != bOK || !valuesEqual(va, vb, d.epsilon)) {
				cat, msg, breaking := d.underlyingCategory(va, vb, aOK, bOK)
				d.add(cat, childPath, msg, va, vb, breaking, true)
				continue
			}
			if aOK && !bOK {
				d.add(CatSchemaBreak, childPath, "field missing in B", va, nil, true, false)
				continue
			}
			if !aOK && bOK {
				d.add(CatFieldAdded, childPath, "field added in B", nil, vb, false, false)
				continue
			}
			d.compare(va, vb, childPath, k)
		}
	case "array":
		d.compareArray(a.([]any), b.([]any), path, key)
	}
}

func primaryKeyCandidates() []string { return []string{"id", "key", "sku", "code", "uuid", "name"} }

func (d *jsonDiffer) compareArray(aa, bb []any, path, key string) {
	if len(aa) == 0 && len(bb) == 0 {
		return
	}
	pk := ""
	var keyA, keyB map[string]any
	if len(aa) > 0 && len(bb) > 0 {
		for _, cand := range primaryKeyCandidates() {
			ma, okA := arrayKeyMap(aa, cand)
			mb, okB := arrayKeyMap(bb, cand)
			if !okA || !okB {
				continue
			}
			if noise, _ := d.isNoise(path+"."+cand, cand, nil, nil); noise {
				continue
			}
			pk, keyA, keyB = cand, ma, mb
			break
		}
	}
	if pk != "" {
		keysMap := map[string]bool{}
		for k := range keyA {
			keysMap[k] = true
		}
		for k := range keyB {
			keysMap[k] = true
		}
		keys := make([]string, 0, len(keysMap))
		for k := range keysMap {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			childPath := fmt.Sprintf("%s[%s=%s]", path, pk, k)
			va, aOK := keyA[k]
			vb, bOK := keyB[k]
			if aOK && !bOK {
				d.add(CatSchemaBreak, childPath, fmt.Sprintf("array element missing in B (primary key %s=%s)", pk, k), va, nil, true, false)
				continue
			}
			if !aOK && bOK {
				d.add(CatFieldAdded, childPath, fmt.Sprintf("array element added in B (primary key %s=%s)", pk, k), nil, vb, false, false)
				continue
			}
			d.compare(va, vb, childPath, pk)
		}
		return
	}
	if len(aa) != len(bb) {
		if len(bb) < len(aa) {
			d.add(CatSchemaBreak, path, fmt.Sprintf("array length decreased: A has %d items, B has %d", len(aa), len(bb)), len(aa), len(bb), true, false)
		} else {
			d.add(CatFieldAdded, path, fmt.Sprintf("array length increased: A has %d items, B has %d", len(aa), len(bb)), len(aa), len(bb), false, false)
		}
	}
	n := len(aa)
	if len(bb) < n {
		n = len(bb)
	}
	for i := 0; i < n; i++ {
		d.compare(aa[i], bb[i], fmt.Sprintf("%s[%d]", path, i), key)
	}
}

func arrayKeyMap(arr []any, key string) (map[string]any, bool) {
	out := make(map[string]any, len(arr))
	for _, item := range arr {
		m, ok := item.(map[string]any)
		if !ok {
			return nil, false
		}
		v, exists := m[key]
		if !exists || v == nil {
			return nil, false
		}
		switch v.(type) {
		case map[string]any, []any:
			return nil, false
		}
		s := scalarString(v)
		if s == "" {
			return nil, false
		}
		if _, dup := out[s]; dup {
			return nil, false
		}
		out[s] = item
	}
	return out, len(out) > 0
}

func DecodeJSONUseNumber(data []byte) (any, bool) {
	dec := json.NewDecoder(bytes.NewReader(data))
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
