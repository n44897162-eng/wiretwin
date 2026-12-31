package exporter

import (
	"encoding/json"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type schemaAcc struct {
	count        int
	types        map[string]int
	props        map[string]*schemaAcc
	propCount    map[string]int
	items        *schemaAcc
	strVals      map[string]int
	strCount     int
	enumOK       bool
	formatCounts map[string]int
}

func newSchemaAcc() *schemaAcc {
	return &schemaAcc{
		types: map[string]int{}, props: map[string]*schemaAcc{}, propCount: map[string]int{},
		strVals: map[string]int{}, enumOK: true, formatCounts: map[string]int{},
	}
}

var (
	reSchemaUUID   = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	reSchemaDate   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2})?$`)
	reSchemaEmail  = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)
	reSchemaURI    = regexp.MustCompile(`^https?://\S+$`)
	reSchemaIPv4   = regexp.MustCompile(`^(?:\d{1,3}\.){3}\d{1,3}$`)
)

func detectFormat(s string) string {
	switch {
	case reSchemaUUID.MatchString(s):
		return "uuid"
	case reSchemaDate.MatchString(s):
		return "date-time"
	case reSchemaEmail.MatchString(s):
		return "email"
	case reSchemaURI.MatchString(s):
		return "uri"
	case reSchemaIPv4.MatchString(s):
		return "ipv4"
	}
	return ""
}

func (a *schemaAcc) add(v any, path string, volatile func(string) bool) {
	a.count++
	switch x := v.(type) {
	case nil:
		a.types["null"]++
	case bool:
		a.types["boolean"]++
	case string:
		a.types["string"]++
		a.strCount++
		if len(a.strVals) < 40 {
			a.strVals[x]++
		} else {
			a.enumOK = false
		}
		if f := detectFormat(x); f != "" {
			a.formatCounts[f]++
		}
	case json.Number:
		if strings.ContainsAny(x.String(), ".eE") {
			a.types["number"]++
		} else {
			a.types["integer"]++
		}
	case float64:
		if x == math.Trunc(x) {
			a.types["integer"]++
		} else {
			a.types["number"]++
		}
	case int, int64, int32:
		a.types["integer"]++
	case []any:
		a.types["array"]++
		if a.items == nil {
			a.items = newSchemaAcc()
		}
		for _, item := range x {
			a.items.add(item, path+"[*]", volatile)
		}
	case map[string]any:
		a.types["object"]++
		for k, vv := range x {
			child := a.props[k]
			if child == nil {
				child = newSchemaAcc()
				a.props[k] = child
			}
			a.propCount[k]++
			child.add(vv, path+"."+k, volatile)
		}
	default:
		a.types["string"]++
		a.strCount++
	}
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func isIdentifierPath(path string) bool {
	seg := path
	if i := strings.LastIndex(seg, "."); i >= 0 {
		seg = seg[i+1:]
	}
	if i := strings.Index(seg, "["); i >= 0 {
		seg = seg[:i]
	}
	nk := strings.ToLower(strings.NewReplacer("_", "", "-", "", " ", "").Replace(seg))
	if nk == "" {
		return false
	}
	if nk == "id" || strings.HasSuffix(nk, "id") {
		return true
	}
	switch nk {
	case "uuid", "guid", "ulid":
		return true
	}
	return false
}

func (a *schemaAcc) render(path string, volatile func(string) bool) map[string]any {
	if a == nil || a.count == 0 {
		return map[string]any{}
	}
	types := make([]string, 0, len(a.types))
	for t := range a.types {
		types = append(types, t)
	}
	sort.Strings(types)
	branches := make([]any, 0, len(types))
	for _, t := range types {
		branch := map[string]any{"type": t}
		switch t {
		case "string":
			if a.strCount > 0 {
				formats := make([]string, 0, len(a.formatCounts))
				for f, c := range a.formatCounts {
					if c == a.strCount {
						formats = append(formats, f)
					}
				}
				if len(formats) > 0 {
					sort.Strings(formats)
					branch["format"] = formats[0]
				}
			}
			isVol := volatile != nil && volatile(path)
			if !isVol && !isIdentifierPath(path) && a.enumOK && a.strCount >= 2 && len(a.strVals) >= 1 && len(a.strVals) <= 6 && a.strCount == a.types["string"] {
				enum := make([]string, 0, len(a.strVals))
				ok := true
				for s := range a.strVals {
					if len(s) > 48 || strings.ContainsAny(s, "\r\n") {
						ok = false
						break
					}
					enum = append(enum, s)
				}
				if ok {
					sort.Strings(enum)
					branch["enum"] = enum
				}
			}
		case "array":
			if a.items != nil {
				branch["items"] = a.items.render(path+"[*]", volatile)
			} else {
				branch["items"] = map[string]any{}
			}
		case "object":
			props := map[string]any{}
			required := []string{}
			prob := map[string]any{}
			keys := make([]string, 0, len(a.props))
			for k := range a.props {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				props[k] = a.props[k].render(path+"."+k, volatile)
				ratio := float64(a.propCount[k]) / float64(a.count)
				prob[k] = round2(ratio)
				if ratio >= 0.8 {
					required = append(required, k)
				}
			}
			branch["properties"] = props
			if len(required) > 0 {
				branch["required"] = required
			}
			branch["x-field-probability"] = prob
		}
		branches = append(branches, branch)
	}
	if len(branches) == 1 {
		return branches[0].(map[string]any)
	}
	return map[string]any{"oneOf": branches}
}

// InferSchema infers a JSON Schema (OpenAPI 3.1 compatible) from observed values.
func InferSchema(samples []any, volatile func(path string) bool) map[string]any {
	if len(samples) == 0 {
		return map[string]any{}
	}
	acc := newSchemaAcc()
	for _, s := range samples {
		acc.add(s, "$", volatile)
	}
	return acc.render("$", volatile)
}

func decodeJSONValue(data []byte) (any, bool) {
	dec := json.NewDecoder(strings.NewReader(string(data)))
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

func numberString(v any) string {
	switch x := v.(type) {
	case json.Number:
		return x.String()
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	}
	return ""
}
