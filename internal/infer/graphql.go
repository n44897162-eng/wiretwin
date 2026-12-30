package infer

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

type GraphQLInfo struct {
	OperationName string `json:"operation_name"`
	OperationType string `json:"operation_type"`
	Hash          string `json:"hash"`
	Canonical     string `json:"canonical,omitempty"`
}

type gqlToken struct {
	kind string
	val  string
}

type gqlLexer struct {
	src string
	pos int
}

func (l *gqlLexer) skip() {
	for l.pos < len(l.src) {
		c := l.src[l.pos]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == ',' {
			l.pos++
			continue
		}
		if c == '#' {
			for l.pos < len(l.src) && l.src[l.pos] != '\n' {
				l.pos++
			}
			continue
		}
		if strings.HasPrefix(l.src[l.pos:], "\uFEFF") {
			l.pos += len("\uFEFF")
			continue
		}
		break
	}
}

func (l *gqlLexer) next() (gqlToken, error) {
	l.skip()
	if l.pos >= len(l.src) {
		return gqlToken{kind: "eof"}, nil
	}
	c := l.src[l.pos]
	if c == '"' {
		if strings.HasPrefix(l.src[l.pos:], `"""`) {
			end := strings.Index(l.src[l.pos+3:], `"""`)
			if end < 0 {
				return gqlToken{}, errors.New("unterminated block string")
			}
			val := l.src[l.pos+3 : l.pos+3+end]
			l.pos += 3 + end + 3
			return gqlToken{kind: "string", val: val}, nil
		}
		start := l.pos
		l.pos++
		for l.pos < len(l.src) {
			if l.src[l.pos] == '\\' {
				l.pos += 2
				continue
			}
			if l.src[l.pos] == '"' {
				l.pos++
				var s string
				if err := json.Unmarshal([]byte(l.src[start:l.pos]), &s); err != nil {
					return gqlToken{}, err
				}
				return gqlToken{kind: "string", val: s}, nil
			}
			l.pos++
		}
		return gqlToken{}, errors.New("unterminated string")
	}
	if strings.HasPrefix(l.src[l.pos:], "...") {
		l.pos += 3
		return gqlToken{kind: "punct", val: "..."}, nil
	}
	if strings.ContainsRune("!$():=@[]{|}&", rune(c)) {
		l.pos++
		return gqlToken{kind: "punct", val: string(c)}, nil
	}
	if c == '-' || (c >= '0' && c <= '9') {
		start := l.pos
		l.pos++
		for l.pos < len(l.src) && (isDigit(l.src[l.pos]) || strings.ContainsRune(".eE+-", rune(l.src[l.pos]))) {
			l.pos++
		}
		return gqlToken{kind: "number", val: l.src[start:l.pos]}, nil
	}
	if c == '_' || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
		start := l.pos
		l.pos++
		for l.pos < len(l.src) {
			r := rune(l.src[l.pos])
			if r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) {
				l.pos++
			} else {
				break
			}
		}
		return gqlToken{kind: "name", val: l.src[start:l.pos]}, nil
	}
	return gqlToken{}, errors.New("unexpected graphql character")
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

type gqlParser struct {
	lex      *gqlLexer
	cur      gqlToken
	peeked   bool
	depth    int
	tokens   int
	fragments []any
}

const maxGQLDepth = 48
const maxGQLTokens = 20000

func (p *gqlParser) pull() (gqlToken, error) {
	p.tokens++
	if p.tokens > maxGQLTokens {
		return gqlToken{}, errors.New("graphql document too large")
	}
	return p.lex.next()
}

func (p *gqlParser) peek() (gqlToken, error) {
	if p.peeked {
		return p.cur, nil
	}
	t, err := p.pull()
	if err != nil {
		return t, err
	}
	p.cur = t
	p.peeked = true
	return t, nil
}

func (p *gqlParser) take() (gqlToken, error) {
	if p.peeked {
		p.peeked = false
		return p.cur, nil
	}
	t, err := p.pull()
	if err != nil {
		return t, err
	}
	p.cur = t
	return t, nil
}

func (p *gqlParser) expect(val string) error {
	t, err := p.take()
	if err != nil {
		return err
	}
	if t.val != val {
		return errors.New("expected " + val)
	}
	return nil
}

func (p *gqlParser) parseDocument() ([]map[string]any, error) {
	var ops []map[string]any
	for {
		t, err := p.peek()
		if err != nil {
			return nil, err
		}
		if t.kind == "eof" {
			break
		}
		if t.kind == "punct" && t.val == "{" {
			sel, err := p.parseSelectionSet()
			if err != nil {
				return nil, err
			}
			ops = append(ops, map[string]any{"type": "query", "name": "", "variables": []any{}, "directives": []any{}, "selections": sel})
			continue
		}
		if t.kind != "name" {
			return nil, errors.New("expected operation")
		}
		p.take()
		switch t.val {
		case "query", "mutation", "subscription":
			op := map[string]any{"type": t.val}
			nt, err := p.peek()
			if err != nil {
				return nil, err
			}
			name := ""
			if nt.kind == "name" {
				p.take()
				name = nt.val
			}
			op["name"] = name
			vars := []any{}
			nt, err = p.peek()
			if err != nil {
				return nil, err
			}
			if nt.kind == "punct" && nt.val == "(" {
				vars, err = p.parseVarDefs()
				if err != nil {
					return nil, err
				}
			}
			op["variables"] = vars
			dirs, err := p.parseDirectives()
			if err != nil {
				return nil, err
			}
			op["directives"] = dirs
			sel, err := p.parseSelectionSet()
			if err != nil {
				return nil, err
			}
			op["selections"] = sel
			ops = append(ops, op)
		case "fragment":
			nt, err := p.take()
			if err != nil || nt.kind != "name" {
				return nil, errors.New("expected fragment name")
			}
			fname := nt.val
			if err := p.expect("on"); err != nil {
				return nil, err
			}
			tt, err := p.take()
			if err != nil || tt.kind != "name" {
				return nil, errors.New("expected fragment type")
			}
			dirs, err := p.parseDirectives()
			if err != nil {
				return nil, err
			}
			sel, err := p.parseSelectionSet()
			if err != nil {
				return nil, err
			}
			p.fragments = append(p.fragments, map[string]any{"name": fname, "on": tt.val, "directives": dirs, "selections": sel})
		default:
			return nil, errors.New("unexpected definition")
		}
	}
	sort.Slice(p.fragments, func(i, j int) bool {
		a, _ := json.Marshal(p.fragments[i])
		b, _ := json.Marshal(p.fragments[j])
		return string(a) < string(b)
	})
	return ops, nil
}

func (p *gqlParser) parseVarDefs() ([]any, error) {
	if err := p.expect("("); err != nil {
		return nil, err
	}
	var vars []any
	for {
		t, err := p.peek()
		if err != nil {
			return nil, err
		}
		if t.kind == "punct" && t.val == ")" {
			p.take()
			break
		}
		if t.kind == "eof" {
			return nil, errors.New("unterminated variables")
		}
		p.take()
		if t.kind != "punct" || t.val != "$" {
			return nil, errors.New("expected $")
		}
		nt, err := p.take()
		if err != nil || nt.kind != "name" {
			return nil, errors.New("expected variable name")
		}
		if err := p.expect(":"); err != nil {
			return nil, err
		}
		typ, err := p.parseType()
		if err != nil {
			return nil, err
		}
		v := map[string]any{"name": nt.val, "type": typ}
		pt, err := p.peek()
		if err != nil {
			return nil, err
		}
		if pt.kind == "punct" && pt.val == "=" {
			p.take()
			dv, err := p.parseValue(0)
			if err != nil {
				return nil, err
			}
			v["default"] = dv
		}
		vars = append(vars, v)
	}
	sort.Slice(vars, func(i, j int) bool {
		return vars[i].(map[string]any)["name"].(string) < vars[j].(map[string]any)["name"].(string)
	})
	return vars, nil
}

func (p *gqlParser) parseType() (string, error) {
	t, err := p.take()
	if err != nil {
		return "", err
	}
	var base string
	if t.kind == "punct" && t.val == "[" {
		inner, err := p.parseType()
		if err != nil {
			return "", err
		}
		if err := p.expect("]"); err != nil {
			return "", err
		}
		base = "[" + inner + "]"
	} else if t.kind == "name" {
		base = t.val
	} else {
		return "", errors.New("expected type")
	}
	nt, err := p.peek()
	if err == nil && nt.kind == "punct" && nt.val == "!" {
		p.take()
		base += "!"
	}
	return base, nil
}

func (p *gqlParser) parseDirectives() ([]any, error) {
	dirs := []any{}
	for {
		t, err := p.peek()
		if err != nil {
			return nil, err
		}
		if t.kind != "punct" || t.val != "@" {
			break
		}
		p.take()
		nt, err := p.take()
		if err != nil || nt.kind != "name" {
			return nil, errors.New("expected directive name")
		}
		args := map[string]any{}
		at, err := p.peek()
		if err != nil {
			return nil, err
		}
		if at.kind == "punct" && at.val == "(" {
			args, err = p.parseArgs()
			if err != nil {
				return nil, err
			}
		}
		dirs = append(dirs, map[string]any{"name": nt.val, "args": args})
	}
	sort.Slice(dirs, func(i, j int) bool {
		a, _ := json.Marshal(dirs[i])
		b, _ := json.Marshal(dirs[j])
		return string(a) < string(b)
	})
	return dirs, nil
}

func (p *gqlParser) parseArgs() (map[string]any, error) {
	if err := p.expect("("); err != nil {
		return nil, err
	}
	args := map[string]any{}
	for {
		t, err := p.peek()
		if err != nil {
			return nil, err
		}
		if t.kind == "punct" && t.val == ")" {
			p.take()
			break
		}
		if t.kind == "eof" {
			return nil, errors.New("unterminated arguments")
		}
		p.take()
		if t.kind != "name" {
			return nil, errors.New("expected argument name")
		}
		if err := p.expect(":"); err != nil {
			return nil, err
		}
		v, err := p.parseValue(0)
		if err != nil {
			return nil, err
		}
		args[t.val] = v
	}
	return args, nil
}

func (p *gqlParser) parseSelectionSet() ([]any, error) {
	p.depth++
	if p.depth > maxGQLDepth {
		return nil, errors.New("graphql nesting too deep")
	}
	defer func() { p.depth-- }()
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	sel := []any{}
	for {
		t, err := p.peek()
		if err != nil {
			return nil, err
		}
		if t.kind == "punct" && t.val == "}" {
			p.take()
			break
		}
		if t.kind == "eof" {
			return nil, errors.New("unterminated selection set")
		}
		if t.kind == "punct" && t.val == "..." {
			p.take()
			nt, err := p.peek()
			if err != nil {
				return nil, err
			}
			if nt.kind == "name" && nt.val == "on" {
				p.take()
				tt, err := p.take()
				if err != nil || tt.kind != "name" {
					return nil, errors.New("expected inline fragment type")
				}
				dirs, err := p.parseDirectives()
				if err != nil {
					return nil, err
				}
				inner, err := p.parseSelectionSet()
				if err != nil {
					return nil, err
				}
				sel = append(sel, map[string]any{"inline": tt.val, "directives": dirs, "selections": inner})
			} else {
				nt, err := p.take()
				if err != nil || nt.kind != "name" {
					return nil, errors.New("expected fragment spread")
				}
				dirs, err := p.parseDirectives()
				if err != nil {
					return nil, err
				}
				sel = append(sel, map[string]any{"spread": nt.val, "directives": dirs})
			}
			continue
		}
		if t.kind != "name" {
			return nil, errors.New("expected field")
		}
		first, err := p.take()
		if err != nil {
			return nil, err
		}
		alias, name := "", first.val
		nt, err := p.peek()
		if err != nil {
			return nil, err
		}
		if nt.kind == "punct" && nt.val == ":" {
			p.take()
			alias = first.val
			ft, err := p.take()
			if err != nil || ft.kind != "name" {
				return nil, errors.New("expected field name")
			}
			name = ft.val
		}
		args := map[string]any{}
		nt, err = p.peek()
		if err != nil {
			return nil, err
		}
		if nt.kind == "punct" && nt.val == "(" {
			args, err = p.parseArgs()
			if err != nil {
				return nil, err
			}
		}
		dirs, err := p.parseDirectives()
		if err != nil {
			return nil, err
		}
		var inner []any
		nt, err = p.peek()
		if err != nil {
			return nil, err
		}
		if nt.kind == "punct" && nt.val == "{" {
			inner, err = p.parseSelectionSet()
			if err != nil {
				return nil, err
			}
		}
		f := map[string]any{"name": name, "args": args, "directives": dirs}
		if alias != "" {
			f["alias"] = alias
		}
		if inner != nil {
			f["selections"] = inner
		}
		sel = append(sel, f)
	}
	sort.Slice(sel, func(i, j int) bool {
		a, _ := json.Marshal(sel[i])
		b, _ := json.Marshal(sel[j])
		return string(a) < string(b)
	})
	return sel, nil
}

func (p *gqlParser) parseValue(depth int) (any, error) {
	if depth > maxGQLDepth {
		return nil, errors.New("graphql value too deep")
	}
	t, err := p.take()
	if err != nil {
		return nil, err
	}
	switch t.kind {
	case "string":
		return map[string]any{"kind": "string", "value": t.val}, nil
	case "number":
		return map[string]any{"kind": "number", "value": t.val}, nil
	case "name":
		switch t.val {
		case "true", "false":
			return map[string]any{"kind": "bool", "value": t.val == "true"}, nil
		case "null":
			return map[string]any{"kind": "null"}, nil
		default:
			return map[string]any{"kind": "enum", "value": t.val}, nil
		}
	case "punct":
		switch t.val {
		case "$":
			nt, err := p.take()
			if err != nil || nt.kind != "name" {
				return nil, errors.New("expected variable name")
			}
			return map[string]any{"kind": "variable", "name": nt.val}, nil
		case "[":
			var list []any
			for {
				pt, err := p.peek()
				if err != nil {
					return nil, err
				}
				if pt.kind == "punct" && pt.val == "]" {
					p.take()
					break
				}
				if pt.kind == "eof" {
					return nil, errors.New("unterminated list")
				}
				v, err := p.parseValue(depth + 1)
				if err != nil {
					return nil, err
				}
				list = append(list, v)
			}
			return map[string]any{"kind": "list", "values": list}, nil
		case "{":
			obj := map[string]any{}
			for {
				pt, err := p.peek()
				if err != nil {
					return nil, err
				}
				if pt.kind == "punct" && pt.val == "}" {
					p.take()
					break
				}
				if pt.kind == "eof" {
					return nil, errors.New("unterminated object")
				}
				nt, err := p.take()
				if err != nil || nt.kind != "name" {
					return nil, errors.New("expected object field")
				}
				if err := p.expect(":"); err != nil {
					return nil, err
				}
				v, err := p.parseValue(depth + 1)
				if err != nil {
					return nil, err
				}
				obj[nt.val] = v
			}
			return map[string]any{"kind": "object", "fields": obj}, nil
		}
	}
	return nil, errors.New("unexpected graphql value")
}

var reGQLOpName = regexp.MustCompile(`(?m)(?:query|mutation|subscription)\s+([A-Za-z_][A-Za-z0-9_]*)`)

func ParseGraphQL(query, operationName string) GraphQLInfo {
	query = strings.TrimSpace(query)
	fallback := func() GraphQLInfo {
		norm := normalizeGQLFallback(query)
		sum := sha256.Sum256([]byte(norm))
		h := hex.EncodeToString(sum[:])
		name := ""
		if m := reGQLOpName.FindStringSubmatch(query); len(m) == 2 {
			name = m[1]
		}
		if operationName != "" {
			name = operationName
		}
		return GraphQLInfo{OperationName: name, OperationType: "query", Hash: h, Canonical: norm}
	}
	if query == "" {
		return fallback()
	}
	p := &gqlParser{lex: &gqlLexer{src: query}}
	ops, err := p.parseDocument()
	if err != nil || len(ops) == 0 {
		return fallback()
	}
	chosen := ops[0]
	if operationName != "" {
		for _, op := range ops {
			if op["name"].(string) == operationName {
				chosen = op
				break
			}
		}
	}
	canonObj := map[string]any{
		"operation": chosen,
		"fragments": p.fragments,
	}
	b, _ := json.Marshal(canonObj)
	sum := sha256.Sum256(b)
	name, _ := chosen["name"].(string)
	typ, _ := chosen["type"].(string)
	return GraphQLInfo{OperationName: name, OperationType: typ, Hash: hex.EncodeToString(sum[:]), Canonical: string(b)}
}

func normalizeGQLFallback(q string) string {
	var b strings.Builder
	inStr := false
	esc := false
	prevSpace := false
	for i := 0; i < len(q); i++ {
		c := q[i]
		if inStr {
			b.WriteByte(c)
			if esc {
				esc = false
			} else if c == '\\' {
				esc = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '#' {
			for i < len(q) && q[i] != '\n' {
				i++
			}
			continue
		}
		if c == '"' {
			inStr = true
			prevSpace = false
			b.WriteByte(c)
			continue
		}
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == ',' {
			if !prevSpace && b.Len() > 0 {
				b.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		prevSpace = false
		b.WriteByte(c)
	}
	return strings.TrimSpace(b.String())
}

func GraphQLLabel(info GraphQLInfo) string {
	name := info.OperationName
	if name == "" {
		name = "anonymous"
	}
	h := info.Hash
	if len(h) > 8 {
		h = h[:8]
	}
	return "/graphql#" + name + ":" + h
}
