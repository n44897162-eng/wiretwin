// Package grpcproto provides lightweight Protocol Buffers schema parsing,
// gRPC frame decoding/encoding and gRPC Server Reflection without requiring
// protoc or the official protobuf runtime.
package grpcproto

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

type File struct {
	Name     string
	Package  string
	Syntax   string
	Imports  []string
	Messages []*Message
	Enums    []*Enum
	Services []*Service
}

type Service struct {
	Name     string
	FullName string
	Methods  []*Method
	File     *File
}

type Method struct {
	Name            string
	Service         string
	FullName        string
	InputName       string
	OutputName      string
	ClientStreaming bool
	ServerStreaming bool
	Input           *Message
	Output          *Message
	ServiceRef      *Service
}

type Message struct {
	Name      string
	FullName  string
	Fields    []*Field
	FieldByNo map[int32]*Field
	ByName    map[string]*Field
	Nested    []*Message
	Enums     []*Enum
	MapEntry  bool
	File      *File
}

type Field struct {
	Name           string
	JSONName       string
	Number         int32
	Label          string
	Type           string
	TypeName       string
	Repeated       bool
	Map            bool
	MapKey         string
	MapValue       string
	Oneof          string
	Proto3Optional bool
	Message        *Message
	Enum           *Enum
}

type Enum struct {
	Name     string
	FullName string
	Values   map[int32]string
	ByName   map[string]int32
	File     *File
}

type Schema struct {
	Messages map[string]*Message
	Enums    map[string]*Enum
	Methods  map[string]*Method
	Files    map[string]*File
	Order    []*File
}

func NewSchema() *Schema {
	return &Schema{
		Messages: map[string]*Message{}, Enums: map[string]*Enum{},
		Methods: map[string]*Method{}, Files: map[string]*File{},
	}
}

func (s *Schema) MethodForPath(p string) *Method {
	if s == nil {
		return nil
	}
	p = strings.TrimSpace(p)
	if i := strings.IndexByte(p, '?'); i >= 0 {
		p = p[:i]
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	if m := s.Methods[p]; m != nil {
		return m
	}
	// Some proxies strip the leading package or use a shortened service path.
	parts := strings.Split(strings.Trim(p, "/"), "/")
	if len(parts) == 2 {
		for _, m := range s.Methods {
			if m.Service == parts[0] && m.Name == parts[1] {
				return m
			}
		}
		short := parts[0]
		if i := strings.LastIndexByte(short, '.'); i >= 0 {
			short = short[i+1:]
		}
		for _, m := range s.Methods {
			if m.ServiceRef != nil && m.ServiceRef.Name == short && m.Name == parts[1] {
				return m
			}
		}
	}
	return nil
}

func (s *Schema) MethodsSorted() []*Method {
	out := make([]*Method, 0, len(s.Methods))
	for _, m := range s.Methods {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].FullName < out[j].FullName })
	return out
}

func (s *Schema) Message(name string) *Message {
	if s == nil {
		return nil
	}
	name = strings.TrimPrefix(strings.TrimSpace(name), ".")
	return s.Messages[name]
}

func (s *Schema) Merge(other *Schema) {
	if other == nil {
		return
	}
	for k, v := range other.Messages {
		if _, exists := s.Messages[k]; !exists {
			s.Messages[k] = v
		}
	}
	for k, v := range other.Enums {
		if _, exists := s.Enums[k]; !exists {
			s.Enums[k] = v
		}
	}
	for k, v := range other.Methods {
		if _, exists := s.Methods[k]; !exists {
			s.Methods[k] = v
		}
	}
	for k, v := range other.Files {
		if _, exists := s.Files[k]; !exists {
			s.Files[k] = v
			s.Order = append(s.Order, v)
		}
	}
}

var scalarTypes = map[string]bool{
	"double": true, "float": true, "int32": true, "int64": true, "uint32": true, "uint64": true,
	"sint32": true, "sint64": true, "fixed32": true, "fixed64": true, "sfixed32": true, "sfixed64": true,
	"bool": true, "string": true, "bytes": true,
}

func IsScalar(t string) bool { return scalarTypes[t] }

// ---------------- lexer ----------------

type tokenKind int

const (
	tokEOF tokenKind = iota
	tokIdent
	tokNumber
	tokString
	tokSymbol
)

type token struct {
	kind tokenKind
	text string
	line int
}

type lexer struct {
	src  string
	pos  int
	line int
}

func (l *lexer) next() (token, error) {
	for l.pos < len(l.src) {
		c := l.src[l.pos]
		if c == '\n' {
			l.line++
			l.pos++
			continue
		}
		if c == ' ' || c == '\t' || c == '\r' || c == '\f' || c == '\v' {
			l.pos++
			continue
		}
		if c == '/' && l.pos+1 < len(l.src) {
			if l.src[l.pos+1] == '/' {
				l.pos += 2
				for l.pos < len(l.src) && l.src[l.pos] != '\n' {
					l.pos++
				}
				continue
			}
			if l.src[l.pos+1] == '*' {
				l.pos += 2
				for l.pos+1 < len(l.src) && !(l.src[l.pos] == '*' && l.src[l.pos+1] == '/') {
					if l.src[l.pos] == '\n' {
						l.line++
					}
					l.pos++
				}
				if l.pos+1 >= len(l.src) {
					return token{}, fmt.Errorf("unterminated block comment at line %d", l.line)
				}
				l.pos += 2
				continue
			}
		}
		break
	}
	if l.pos >= len(l.src) {
		return token{kind: tokEOF, line: l.line}, nil
	}
	startLine := l.line
	c := l.src[l.pos]
	if c == '"' || c == '\'' {
		quote := c
		l.pos++
		var b strings.Builder
		for l.pos < len(l.src) {
			ch := l.src[l.pos]
			if ch == '\\' && l.pos+1 < len(l.src) {
				l.pos++
				esc := l.src[l.pos]
				switch esc {
				case 'n':
					b.WriteByte('\n')
				case 't':
					b.WriteByte('\t')
				case 'r':
					b.WriteByte('\r')
				case '\\', '"', '\'':
					b.WriteByte(esc)
				default:
					b.WriteByte(esc)
				}
				l.pos++
				continue
			}
			if ch == quote {
				l.pos++
				return token{kind: tokString, text: b.String(), line: startLine}, nil
			}
			if ch == '\n' {
				l.line++
			}
			b.WriteByte(ch)
			l.pos++
		}
		return token{}, fmt.Errorf("unterminated string at line %d", startLine)
	}
	if c == '_' || unicode.IsLetter(rune(c)) {
		start := l.pos
		l.pos++
		for l.pos < len(l.src) {
			ch := l.src[l.pos]
			if ch == '_' || unicode.IsLetter(rune(ch)) || unicode.IsDigit(rune(ch)) {
				l.pos++
				continue
			}
			break
		}
		return token{kind: tokIdent, text: l.src[start:l.pos], line: startLine}, nil
	}
	if c >= '0' && c <= '9' {
		start := l.pos
		l.pos++
		for l.pos < len(l.src) {
			ch := l.src[l.pos]
			if (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F') || ch == 'x' || ch == 'X' || ch == '.' || ch == 'e' || ch == 'E' || ch == '+' || ch == '-' {
				l.pos++
				continue
			}
			break
		}
		return token{kind: tokNumber, text: l.src[start:l.pos], line: startLine}, nil
	}
	l.pos++
	return token{kind: tokSymbol, text: string(c), line: startLine}, nil
}

type parser struct {
	tokens []token
	pos    int
	file   *File
	path   string
}

func tokenize(src string) ([]token, error) {
	l := &lexer{src: src, line: 1}
	var out []token
	for {
		t, err := l.next()
		if err != nil {
			return nil, err
		}
		out = append(out, t)
		if t.kind == tokEOF {
			return out, nil
		}
	}
}

func (p *parser) peek() token {
	if p.pos >= len(p.tokens) {
		return token{kind: tokEOF}
	}
	return p.tokens[p.pos]
}
func (p *parser) peekN(n int) token {
	if p.pos+n >= len(p.tokens) {
		return token{kind: tokEOF}
	}
	return p.tokens[p.pos+n]
}
func (p *parser) next() token {
	t := p.peek()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return t
}
func (p *parser) accept(text string) bool {
	if p.peek().text == text {
		p.pos++
		return true
	}
	return false
}
func (p *parser) expect(text string) error {
	t := p.next()
	if t.text != text {
		return fmt.Errorf("%s:%d: expected %q, got %q", p.path, t.line, text, t.text)
	}
	return nil
}
func (p *parser) expectIdent() (string, error) {
	t := p.next()
	if t.kind != tokIdent {
		return "", fmt.Errorf("%s:%d: expected identifier, got %q", p.path, t.line, t.text)
	}
	return t.text, nil
}

func (p *parser) qualifiedName() (string, error) {
	var b strings.Builder
	if p.accept(".") {
		b.WriteByte('.')
	}
	id, err := p.expectIdent()
	if err != nil {
		return "", err
	}
	b.WriteString(id)
	for p.accept(".") {
		id, err := p.expectIdent()
		if err != nil {
			return "", err
		}
		b.WriteByte('.')
		b.WriteString(id)
	}
	return b.String(), nil
}

func (p *parser) skipUntilSemicolon() error {
	depth := 0
	for {
		t := p.next()
		if t.kind == tokEOF {
			return fmt.Errorf("%s: unexpected EOF while skipping statement", p.path)
		}
		switch t.text {
		case "{":
			depth++
		case "}":
			if depth == 0 {
				p.pos--
				return nil
			}
			depth--
			if depth == 0 {
				return nil
			}
		case ";":
			if depth == 0 {
				return nil
			}
		}
	}
}

func (p *parser) skipBalanced(open, close string) error {
	if err := p.expect(open); err != nil {
		return err
	}
	depth := 1
	for depth > 0 {
		t := p.next()
		if t.kind == tokEOF {
			return fmt.Errorf("%s: unterminated %s", p.path, open)
		}
		if t.text == open {
			depth++
		} else if t.text == close {
			depth--
		}
	}
	return nil
}

func ParseString(name, src string) (*File, error) {
	toks, err := tokenize(src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	p := &parser{tokens: toks, file: &File{Name: name, Syntax: "proto2"}, path: name}
	for p.peek().kind != tokEOF {
		t := p.next()
		switch t.text {
		case ";":
			continue
		case "syntax":
			if err := p.expect("="); err != nil {
				return nil, err
			}
			st := p.next()
			if st.kind != tokString {
				return nil, fmt.Errorf("%s:%d: expected syntax string", name, st.line)
			}
			p.file.Syntax = st.text
			if err := p.expect(";"); err != nil {
				return nil, err
			}
		case "package":
			pkg, err := p.qualifiedName()
			if err != nil {
				return nil, err
			}
			p.file.Package = pkg
			if err := p.expect(";"); err != nil {
				return nil, err
			}
		case "import":
			if p.peek().text == "public" || p.peek().text == "weak" {
				p.next()
			}
			st := p.next()
			if st.kind != tokString {
				return nil, fmt.Errorf("%s:%d: expected import path string", name, st.line)
			}
			p.file.Imports = append(p.file.Imports, st.text)
			if err := p.expect(";"); err != nil {
				return nil, err
			}
		case "option":
			if err := p.skipUntilSemicolon(); err != nil {
				return nil, err
			}
		case "message":
			msg, err := p.parseMessage("")
			if err != nil {
				return nil, err
			}
			p.file.Messages = append(p.file.Messages, msg)
		case "enum":
			en, err := p.parseEnum("")
			if err != nil {
				return nil, err
			}
			p.file.Enums = append(p.file.Enums, en)
		case "service":
			svc, err := p.parseService()
			if err != nil {
				return nil, err
			}
			p.file.Services = append(p.file.Services, svc)
		case "extend":
			if _, err := p.qualifiedName(); err != nil {
				return nil, err
			}
			if p.peek().text == "{" {
				if err := p.skipBalanced("{", "}"); err != nil {
					return nil, err
				}
			} else if err := p.skipUntilSemicolon(); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("%s:%d: unexpected top-level token %q", name, t.line, t.text)
		}
	}
	return p.file, nil
}

func fullName(scope, name string) string {
	if scope == "" {
		return name
	}
	return scope + "." + name
}

func (p *parser) parseMessage(parentScope string) (*Message, error) {
	name, err := p.expectIdent()
	if err != nil {
		return nil, err
	}
	scope := parentScope
	if p.file.Package != "" {
		scope = p.file.Package
	}
	if parentScope != "" {
		scope = parentScope
	}
	msg := &Message{Name: name, FullName: fullName(scope, name), FieldByNo: map[int32]*Field{}, ByName: map[string]*Field{}, File: p.file}
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		if t.kind == tokEOF {
			return nil, fmt.Errorf("%s:%d: unterminated message %s", p.path, t.line, msg.FullName)
		}
		if p.accept("}") {
			return msg, nil
		}
		if p.accept(";") {
			continue
		}
		switch t.text {
		case "message":
			p.next()
			nested, err := p.parseMessage(msg.FullName)
			if err != nil {
				return nil, err
			}
			msg.Nested = append(msg.Nested, nested)
		case "enum":
			p.next()
			en, err := p.parseEnum(msg.FullName)
			if err != nil {
				return nil, err
			}
			msg.Enums = append(msg.Enums, en)
		case "oneof":
			p.next()
			oneofName, err := p.expectIdent()
			if err != nil {
				return nil, err
			}
			if err := p.expect("{"); err != nil {
				return nil, err
			}
			for !p.accept("}") {
				if p.peek().kind == tokEOF {
					return nil, fmt.Errorf("%s: unterminated oneof %s", p.path, oneofName)
				}
				if p.accept(";") {
					continue
				}
				if p.peek().text == "option" {
					p.next()
					if err := p.skipUntilSemicolon(); err != nil {
						return nil, err
					}
					continue
				}
				f, err := p.parseField(msg, oneofName)
				if err != nil {
					return nil, err
				}
				p.addField(msg, f)
			}
		case "option", "reserved", "extensions":
			p.next()
			if err := p.skipUntilSemicolon(); err != nil {
				return nil, err
			}
		case "extend":
			p.next()
			if _, err := p.qualifiedName(); err != nil {
				return nil, err
			}
			if err := p.skipBalanced("{", "}"); err != nil {
				return nil, err
			}
		default:
			f, err := p.parseField(msg, "")
			if err != nil {
				return nil, err
			}
			p.addField(msg, f)
		}
	}
}

func (p *parser) addField(msg *Message, f *Field) {
	msg.Fields = append(msg.Fields, f)
	if f.Number > 0 {
		msg.FieldByNo[f.Number] = f
	}
	msg.ByName[f.Name] = f
	if f.JSONName == "" {
		f.JSONName = jsonName(f.Name)
	}
}

func jsonName(name string) string {
	parts := strings.Split(name, "_")
	for i := 1; i < len(parts); i++ {
		if parts[i] != "" {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}

func (p *parser) parseField(msg *Message, oneof string) (*Field, error) {
	f := &Field{Label: "optional", Oneof: oneof}
	if p.accept("repeated") {
		f.Label = "repeated"
		f.Repeated = true
	} else if p.accept("required") {
		f.Label = "required"
	} else if p.accept("optional") {
		f.Label = "optional"
		f.Proto3Optional = true
	}
	if p.peek().text == "map" && p.peekN(1).text == "<" {
		p.next()
		p.next()
		keyType, err := p.qualifiedName()
		if err != nil {
			return nil, err
		}
		if err := p.expect(","); err != nil {
			return nil, err
		}
		valType, err := p.qualifiedName()
		if err != nil {
			return nil, err
		}
		if err := p.expect(">"); err != nil {
			return nil, err
		}
		name, err := p.expectIdent()
		if err != nil {
			return nil, err
		}
		if err := p.expect("="); err != nil {
			return nil, err
		}
		numTok := p.next()
		num, err := parseFieldNumber(numTok.text)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", p.path, numTok.line, err)
		}
		f.Name = name
		f.Number = num
		f.Map = true
		f.Repeated = true
		f.Label = "repeated"
		f.Type = "message"
		f.MapKey = keyType
		f.MapValue = valType
		f.TypeName = ""
		if p.peek().text == "[" {
			if err := p.skipBalanced("[", "]"); err != nil {
				return nil, err
			}
		}
		if err := p.expect(";"); err != nil {
			return nil, err
		}
		return f, nil
	}
	typeName, err := p.qualifiedName()
	if err != nil {
		return nil, err
	}
	name, err := p.expectIdent()
	if err != nil {
		return nil, err
	}
	if err := p.expect("="); err != nil {
		return nil, err
	}
	numTok := p.next()
	num, err := parseFieldNumber(numTok.text)
	if err != nil {
		return nil, fmt.Errorf("%s:%d: %w", p.path, numTok.line, err)
	}
	f.Name = name
	f.Number = num
	if scalarTypes[typeName] {
		f.Type = typeName
	} else {
		f.Type = "named"
		f.TypeName = typeName
	}
	if p.peek().text == "[" {
		if err := p.skipBalanced("[", "]"); err != nil {
			return nil, err
		}
	}
	if err := p.expect(";"); err != nil {
		return nil, err
	}
	return f, nil
}

func parseFieldNumber(s string) (int32, error) {
	var n int64
	_, err := fmt.Sscanf(strings.TrimSpace(s), "%d", &n)
	if err != nil || n <= 0 || n > 536870911 {
		return 0, fmt.Errorf("invalid field number %q", s)
	}
	return int32(n), nil
}

func (p *parser) parseEnum(parentScope string) (*Enum, error) {
	name, err := p.expectIdent()
	if err != nil {
		return nil, err
	}
	scope := p.file.Package
	if parentScope != "" {
		scope = parentScope
	}
	en := &Enum{Name: name, FullName: fullName(scope, name), Values: map[int32]string{}, ByName: map[string]int32{}, File: p.file}
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		if t.kind == tokEOF {
			return nil, fmt.Errorf("%s: unterminated enum %s", p.path, en.FullName)
		}
		if p.accept("}") {
			return en, nil
		}
		if p.accept(";") {
			continue
		}
		if t.text == "option" || t.text == "reserved" {
			p.next()
			if err := p.skipUntilSemicolon(); err != nil {
				return nil, err
			}
			continue
		}
		valName, err := p.expectIdent()
		if err != nil {
			return nil, err
		}
		if err := p.expect("="); err != nil {
			return nil, err
		}
		neg := p.accept("-")
		numTok := p.next()
		var num int64
		if _, err := fmt.Sscanf(numTok.text, "%d", &num); err != nil {
			return nil, fmt.Errorf("%s:%d: invalid enum number %q", p.path, numTok.line, numTok.text)
		}
		if neg {
			num = -num
		}
		if p.peek().text == "[" {
			if err := p.skipBalanced("[", "]"); err != nil {
				return nil, err
			}
		}
		if err := p.expect(";"); err != nil {
			return nil, err
		}
		en.Values[int32(num)] = valName
		if _, exists := en.ByName[valName]; !exists {
			en.ByName[valName] = int32(num)
		}
	}
}

func (p *parser) parseService() (*Service, error) {
	name, err := p.expectIdent()
	if err != nil {
		return nil, err
	}
	scope := p.file.Package
	svc := &Service{Name: name, FullName: fullName(scope, name), File: p.file}
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		if t.kind == tokEOF {
			return nil, fmt.Errorf("%s: unterminated service %s", p.path, svc.FullName)
		}
		if p.accept("}") {
			return svc, nil
		}
		if p.accept(";") {
			continue
		}
		if t.text == "option" {
			p.next()
			if err := p.skipUntilSemicolon(); err != nil {
				return nil, err
			}
			continue
		}
		if t.text != "rpc" {
			return nil, fmt.Errorf("%s:%d: unexpected token %q in service", p.path, t.line, t.text)
		}
		p.next()
		mName, err := p.expectIdent()
		if err != nil {
			return nil, err
		}
		m := &Method{Name: mName, Service: svc.FullName, FullName: svc.FullName + "." + mName, ServiceRef: svc}
		if err := p.expect("("); err != nil {
			return nil, err
		}
		if p.accept("stream") {
			m.ClientStreaming = true
		}
		m.InputName, err = p.qualifiedName()
		if err != nil {
			return nil, err
		}
		if err := p.expect(")"); err != nil {
			return nil, err
		}
		kw := p.next()
		if kw.text != "returns" {
			return nil, fmt.Errorf("%s:%d: expected returns, got %q", p.path, kw.line, kw.text)
		}
		if err := p.expect("("); err != nil {
			return nil, err
		}
		if p.accept("stream") {
			m.ServerStreaming = true
		}
		m.OutputName, err = p.qualifiedName()
		if err != nil {
			return nil, err
		}
		if err := p.expect(")"); err != nil {
			return nil, err
		}
		if p.peek().text == "{" {
			if err := p.skipBalanced("{", "}"); err != nil {
				return nil, err
			}
		} else if err := p.expect(";"); err != nil {
			return nil, err
		}
		svc.Methods = append(svc.Methods, m)
	}
}

// ---------------- loading & resolution ----------------

type LoadOptions struct {
	IncludeDirs []string
}

func LoadFiles(paths []string, opts ...LoadOptions) (*Schema, error) {
	schema := NewSchema()
	visited := map[string]bool{}
	var dirs []string
	if len(opts) > 0 {
		dirs = append(dirs, opts[0].IncludeDirs...)
	}
	for _, p := range paths {
		if p == "" {
			continue
		}
		dirs = append(dirs, filepath.Dir(p))
	}
	var queue []string
	queue = append(queue, paths...)
	// built-ins are loaded lazily via builtinFile.
	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		if path == "" {
			continue
		}
		abs, err := filepath.Abs(path)
		if err == nil {
			path = abs
		}
		if visited[path] {
			continue
		}
		visited[path] = true
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read proto %s: %w", path, err)
		}
		f, err := ParseString(filepath.Base(path), string(data))
		if err != nil {
			return nil, err
		}
		if f.Name == "" {
			f.Name = filepath.Base(path)
		}
		f.Name = path
		schema.addFile(f)
		for _, imp := range f.Imports {
			resolved := resolveImport(imp, filepath.Dir(path), dirs)
			if resolved == "" {
				if bf := builtinFile(imp); bf != nil {
					schema.addFile(bf)
					continue
				}
				return nil, fmt.Errorf("proto %s: import %q not found", path, imp)
			}
			queue = append(queue, resolved)
		}
	}
	if err := schema.Resolve(); err != nil {
		return nil, err
	}
	return schema, nil
}

func resolveImport(imp, importerDir string, dirs []string) string {
	candidates := []string{filepath.Join(importerDir, imp)}
	for _, d := range dirs {
		candidates = append(candidates, filepath.Join(d, imp))
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			abs, _ := filepath.Abs(c)
			if abs != "" {
				return abs
			}
			return c
		}
	}
	return ""
}

func (s *Schema) addFile(f *File) {
	if _, exists := s.Files[f.Name]; exists {
		return
	}
	s.Files[f.Name] = f
	s.Order = append(s.Order, f)
	for _, m := range f.Messages {
		s.addMessage(m)
	}
	for _, e := range f.Enums {
		s.Enums[e.FullName] = e
	}
	for _, svc := range f.Services {
		for _, m := range svc.Methods {
			key := "/" + svc.FullName + "/" + m.Name
			s.Methods[key] = m
		}
	}
}

func (s *Schema) addMessage(m *Message) {
	s.Messages[m.FullName] = m
	for _, nested := range m.Nested {
		s.addMessage(nested)
	}
	for _, e := range m.Enums {
		s.Enums[e.FullName] = e
	}
}

func (s *Schema) Resolve() error {
	for _, f := range s.Order {
		for _, m := range f.Messages {
			if err := s.resolveMessage(m); err != nil {
				return err
			}
		}
		for _, svc := range f.Services {
			for _, m := range svc.Methods {
				in := s.resolveType(f, f.Package, m.InputName)
				if in.msg == nil {
					return fmt.Errorf("service %s rpc %s: input type %q not found", svc.FullName, m.Name, m.InputName)
				}
				out := s.resolveType(f, f.Package, m.OutputName)
				if out.msg == nil {
					return fmt.Errorf("service %s rpc %s: output type %q not found", svc.FullName, m.Name, m.OutputName)
				}
				m.Input = in.msg
				m.Output = out.msg
			}
		}
	}
	return nil
}

type resolvedType struct {
	msg *Message
	en  *Enum
}

func (s *Schema) resolveMessage(m *Message) error {
	for _, f := range m.Fields {
		if f.Map {
			kr := s.resolveType(m.File, m.FullName, f.MapKey)
			if f.MapKey != "" && !scalarTypes[f.MapKey] && kr.en == nil && kr.msg == nil {
				return fmt.Errorf("%s.%s: unknown map key type %q", m.FullName, f.Name, f.MapKey)
			}
			vr := s.resolveType(m.File, m.FullName, f.MapValue)
			if f.MapValue != "" && !scalarTypes[f.MapValue] {
				if vr.msg == nil && vr.en == nil {
					return fmt.Errorf("%s.%s: unknown map value type %q", m.FullName, f.Name, f.MapValue)
				}
				f.Message = vr.msg
				f.Enum = vr.en
			}
			continue
		}
		if f.Type == "named" {
			r := s.resolveType(m.File, m.FullName, f.TypeName)
			if r.msg == nil && r.en == nil {
				return fmt.Errorf("%s.%s: unknown type %q", m.FullName, f.Name, f.TypeName)
			}
			f.Message = r.msg
			f.Enum = r.en
			if r.en != nil {
				f.Type = "enum"
			} else {
				f.Type = "message"
			}
		}
	}
	for _, nested := range m.Nested {
		if err := s.resolveMessage(nested); err != nil {
			return err
		}
	}
	return nil
}

func (s *Schema) resolveType(file *File, scope, name string) resolvedType {
	if name == "" || scalarTypes[name] {
		return resolvedType{}
	}
	if strings.HasPrefix(name, ".") {
		n := strings.TrimPrefix(name, ".")
		if m := s.Messages[n]; m != nil {
			return resolvedType{msg: m}
		}
		if e := s.Enums[n]; e != nil {
			return resolvedType{en: e}
		}
		return resolvedType{}
	}
	var scopes []string
	if scope != "" {
		parts := strings.Split(scope, ".")
		for i := len(parts); i > 0; i-- {
			scopes = append(scopes, strings.Join(parts[:i], "."))
		}
	}
	if file != nil && file.Package != "" {
		scopes = append(scopes, file.Package)
	}
	for _, sc := range scopes {
		n := sc + "." + name
		if m := s.Messages[n]; m != nil {
			return resolvedType{msg: m}
		}
		if e := s.Enums[n]; e != nil {
			return resolvedType{en: e}
		}
	}
	if m := s.Messages[name]; m != nil {
		return resolvedType{msg: m}
	}
	if e := s.Enums[name]; e != nil {
		return resolvedType{en: e}
	}
	// Search suffix match as a fallback for cross-package references.
	for full, m := range s.Messages {
		if strings.HasSuffix(full, "."+name) {
			return resolvedType{msg: m}
		}
	}
	for full, e := range s.Enums {
		if strings.HasSuffix(full, "."+name) {
			return resolvedType{en: e}
		}
	}
	return resolvedType{}
}

func builtinFile(name string) *File {
	switch name {
	case "google/protobuf/empty.proto":
		f, _ := ParseString(name, `syntax = "proto3"; package google.protobuf; message Empty {}`)
		return f
	case "google/protobuf/timestamp.proto":
		f, _ := ParseString(name, `syntax = "proto3"; package google.protobuf; message Timestamp { int64 seconds = 1; int32 nanos = 2; }`)
		return f
	case "google/protobuf/duration.proto":
		f, _ := ParseString(name, `syntax = "proto3"; package google.protobuf; message Duration { int64 seconds = 1; int32 nanos = 2; }`)
		return f
	case "google/protobuf/wrappers.proto":
		f, _ := ParseString(name, `syntax = "proto3"; package google.protobuf;
message DoubleValue { double value = 1; }
message FloatValue { float value = 1; }
message Int64Value { int64 value = 1; }
message UInt64Value { uint64 value = 1; }
message Int32Value { int32 value = 1; }
message UInt32Value { uint32 value = 1; }
message BoolValue { bool value = 1; }
message StringValue { string value = 1; }
message BytesValue { bytes value = 1; }`)
		return f
	case "google/protobuf/struct.proto":
		f, _ := ParseString(name, `syntax = "proto3"; package google.protobuf;
message Struct { map<string, Value> fields = 1; }
message Value { oneof kind { NullValue null_value = 1; double number_value = 2; string string_value = 3; bool bool_value = 4; Struct struct_value = 5; ListValue list_value = 6; } }
message ListValue { repeated Value values = 1; }
enum NullValue { NULL_VALUE = 0; }`)
		return f
	}
	return nil
}

// Discover returns .proto files from explicit paths/dirs or next to the session.
func Discover(sessionPath string, explicitFiles, dirs []string) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		if p == "" {
			return
		}
		abs, err := filepath.Abs(p)
		if err == nil {
			p = abs
		}
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	for _, f := range explicitFiles {
		if f == "" {
			continue
		}
		st, err := os.Stat(f)
		if err != nil {
			return nil, fmt.Errorf("proto file %s: %w", f, err)
		}
		if st.IsDir() {
			dirs = append(dirs, f)
			continue
		}
		add(f)
	}
	scanDir := func(d string) error {
		entries, err := os.ReadDir(d)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return err
		}
		for _, e := range entries {
			if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".proto") {
				add(filepath.Join(d, e.Name()))
			}
		}
		return nil
	}
	for _, d := range dirs {
		if err := scanDir(d); err != nil {
			return nil, err
		}
	}
	if len(out) == 0 && sessionPath != "" {
		base := filepath.Dir(sessionPath)
		_ = scanDir(base)
		_ = scanDir(filepath.Join(base, "proto"))
	}
	sort.Strings(out)
	return out, nil
}

// ParseSchema parses a single proto source string and resolves its types.
func ParseSchema(name, src string) (*Schema, error) {
	f, err := ParseString(name, src)
	if err != nil {
		return nil, err
	}
	s := NewSchema()
	s.addFile(f)
	if err := s.Resolve(); err != nil {
		return nil, err
	}
	return s, nil
}

// Load resolves a schema from explicit proto files/dirs and/or reflection.
func Load(sessionPath string, protoFiles, protoDirs []string, reflectURL string, timeoutSeconds int) (*Schema, error) {
	files, err := Discover(sessionPath, protoFiles, protoDirs)
	if err != nil {
		return nil, err
	}
	schema := NewSchema()
	if len(files) > 0 {
		s, err := LoadFiles(files)
		if err != nil {
			return nil, err
		}
		schema.Merge(s)
	}
	if strings.TrimSpace(reflectURL) != "" {
		s, err := FetchReflection(strings.TrimSpace(reflectURL), timeoutSeconds)
		if err != nil {
			return nil, fmt.Errorf("grpc reflection %s: %w", reflectURL, err)
		}
		schema.Merge(s)
	}
	if len(schema.Messages) == 0 && len(schema.Methods) == 0 {
		return nil, nil
	}
	return schema, nil
}
