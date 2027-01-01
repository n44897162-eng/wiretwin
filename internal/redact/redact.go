package redact

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

type Mode string

const (
	ModeHMAC Mode = "hmac"
	ModeMask Mode = "mask"
	ModeOff  Mode = "off"
)

type Redactor struct {
	mode Mode
	key  []byte
}

func New(mode string, salt []byte) (*Redactor, error) {
	m := Mode(strings.ToLower(strings.TrimSpace(mode)))
	if m == "" {
		m = ModeHMAC
	}
	switch m {
	case ModeHMAC, ModeMask, ModeOff:
	default:
		return nil, fmt.Errorf("invalid redact mode %q (want hmac, mask or off)", mode)
	}
	if len(salt) == 0 {
		salt = []byte("wiretwin-local-default-salt")
	}
	return &Redactor{mode: m, key: append([]byte(nil), salt...)}, nil
}

func (r *Redactor) Mode() Mode {
	if r == nil {
		return ModeOff
	}
	return r.mode
}

func DefaultSaltPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(".wiretwin", "redact.salt")
	}
	return filepath.Join(home, ".wiretwin", "redact.salt")
}

func LoadOrCreateSalt(path string) ([]byte, error) {
	if path == "" {
		path = DefaultSaltPath()
	}
	if b, err := os.ReadFile(path); err == nil {
		s := strings.TrimSpace(string(b))
		if s != "" {
			if raw, err := hex.DecodeString(s); err == nil && len(raw) >= 16 {
				return raw, nil
			}
			return []byte(s), nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, []byte(hex.EncodeToString(raw)), 0o600); err != nil {
		return nil, err
	}
	return raw, nil
}

func (r *Redactor) mac(kind, value string) []byte {
	m := hmac.New(sha256.New, r.key)
	m.Write([]byte(kind))
	m.Write([]byte{0})
	m.Write([]byte(value))
	return m.Sum(nil)
}

func (r *Redactor) hexMAC(kind, value string, n int) string {
	return hex.EncodeToString(r.mac(kind, value))[:n]
}

func (r *Redactor) Token(value string) string {
	if r.mode == ModeMask {
		return "[REDACTED]"
	}
	if r.mode == ModeOff {
		return value
	}
	return "hm_" + r.hexMAC("token", value, 32)
}

func (r *Redactor) numericToken(value string) int64 {
	sum := r.mac("num", value)
	var n int64
	for i := 0; i < 7; i++ {
		n = (n << 8) | int64(sum[i])
	}
	if n < 0 {
		n = -n
	}
	return 1000000000 + n%9000000000
}

func (r *Redactor) Email(value string) string {
	if r.mode == ModeMask {
		return "[REDACTED_EMAIL]"
	}
	if r.mode == ModeOff {
		return value
	}
	return "u." + r.hexMAC("email", strings.ToLower(value), 12) + "@redacted.local"
}

func (r *Redactor) Phone(value string) string {
	if r.mode == ModeMask {
		return "[REDACTED_PHONE]"
	}
	if r.mode == ModeOff {
		return value
	}
	sum := r.mac("phone", value)
	digits := make([]byte, 10)
	for i := range digits {
		digits[i] = '0' + byte(sum[i]%10)
	}
	if len(value) >= 11 && value[0] == '1' {
		return "1" + string(digits[:10])
	}
	return "+1" + string(digits[:10])
}

func (r *Redactor) Card(value string) string {
	if r.mode == ModeMask {
		return "[REDACTED_CARD]"
	}
	if r.mode == ModeOff {
		return value
	}
	sum := r.mac("card", value)
	out := make([]byte, 16)
	out[0] = '4'
	for i := 1; i < 16; i++ {
		out[i] = '0' + byte(sum[i]%10)
	}
	return string(out)
}

var (
	reJWT      = regexp.MustCompile(`eyJ[A-Za-z0-9_-]{6,}\.[A-Za-z0-9_-]{6,}\.[A-Za-z0-9_-]*`)
	reEmail    = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
	reCNMobile = regexp.MustCompile(`(?:\+?86[-\s]?)?1[3-9]\d{9}\b`)
	reIntlTel  = regexp.MustCompile(`\+\d{1,3}[-\s]?\d{6,14}\b`)
	reCard     = regexp.MustCompile(`\b(?:\d[ -]?){13,19}\b`)
	reUUID     = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	reDigits   = regexp.MustCompile(`^\d+$`)
	reTokenish = regexp.MustCompile(`^[A-Za-z0-9_\-\.=+/]+$`)
)

func luhnValid(s string) bool {
	digits := make([]int, 0, len(s))
	for _, c := range s {
		if c >= '0' && c <= '9' {
			digits = append(digits, int(c-'0'))
		}
	}
	if len(digits) < 13 || len(digits) > 19 {
		return false
	}
	sum := 0
	alt := false
	for i := len(digits) - 1; i >= 0; i-- {
		d := digits[i]
		if alt {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		alt = !alt
	}
	return sum%10 == 0
}

func ShannonEntropy(s string) float64 {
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

func LooksHighEntropySecret(s string) bool {
	if len(s) < 32 || strings.ContainsAny(s, " \t\r\n") {
		return false
	}
	if reUUID.MatchString(s) || strings.Contains(s, "://") || strings.Contains(s, "/") && !strings.HasPrefix(s, "hm_") {
		return false
	}
	if !reTokenish.MatchString(s) {
		return false
	}
	hasLetter, hasDigit := false, false
	for _, c := range s {
		if unicode.IsLetter(c) {
			hasLetter = true
		}
		if unicode.IsDigit(c) {
			hasDigit = true
		}
	}
	if !hasLetter {
		return false
	}
	// Long opaque tokens need both character classes or very high entropy.
	return (hasDigit && ShannonEntropy(s) >= 4.1) || ShannonEntropy(s) >= 4.6
}

func (r *Redactor) RedactJWT(tok string) string {
	if r.mode == ModeOff {
		return tok
	}
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return r.Token(tok)
	}
	if r.mode == ModeMask {
		return parts[0] + ".[REDACTED].[REDACTED]"
	}
	payloadRaw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return r.Token(tok)
	}
	dec := json.NewDecoder(bytes.NewReader(payloadRaw))
	dec.UseNumber()
	var payload any
	if err := dec.Decode(&payload); err != nil {
		return r.Token(tok)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return r.Token(tok)
	}
	red, ok := payload.(map[string]any)
	if !ok {
		return r.Token(tok)
	}
	for k, v := range red {
		if isSensitiveKey(k) || isSensitiveJWTClaim(k) {
			red[k] = r.redactSensitiveValue(k, v)
		}
	}
	encoded, err := json.Marshal(red)
	if err != nil {
		return r.Token(tok)
	}
	newPayload := base64.RawURLEncoding.EncodeToString(encoded)
	sig := "hm_" + r.hexMAC("jwt", tok, 32)
	return parts[0] + "." + newPayload + "." + sig
}

func isSensitiveJWTClaim(k string) bool {
	switch normKey(k) {
	case "sub", "subject", "userid", "uid", "accountid", "customerid", "sessionid", "sid", "email", "phone", "mobile", "jti", "azp", "preferredusername", "username", "name", "givenname", "familyname":
		return true
	}
	return false
}

func normKey(k string) string {
	k = strings.ToLower(strings.TrimSpace(k))
	repl := strings.NewReplacer("-", "", "_", "", " ", "")
	return repl.Replace(k)
}

func isSensitiveKey(k string) bool {
	switch normKey(k) {
	case "authorization", "proxyauthorization", "cookie", "setcookie", "xapikey", "apikey", "xauthtoken", "xaccesstoken",
		"token", "accesstoken", "refreshtoken", "idtoken", "bearertoken", "password", "passwd", "pwd", "secret", "clientsecret",
		"privatekey", "session", "sessionid", "sessionkey", "csrf", "csrftoken", "xsrf", "email", "emailaddress", "phone", "mobile",
		"tel", "telephone", "card", "cardnumber", "creditcard", "creditcardnumber", "pan", "ssn", "bankaccount", "iban",
		"userid", "uid", "accountid", "customerid", "subject":
		return true
	}
	return false
}

func isSensitiveHeader(k string) bool {
	switch strings.ToLower(strings.TrimSpace(k)) {
	case "authorization", "proxy-authorization", "cookie", "set-cookie", "x-api-key", "api-key", "apikey", "x-auth-token",
		"x-access-token", "x-session-token", "x-csrf-token", "x-xsrf-token":
		return true
	}
	return false
}

func isSensitiveQueryKey(k string) bool {
	return isSensitiveKey(k) || isSensitiveHeader(k) || normKey(k) == "key" || normKey(k) == "auth" || normKey(k) == "code"
}

func (r *Redactor) redactSensitiveValue(key string, v any) any {
	if r.mode == ModeOff {
		return v
	}
	nk := normKey(key)
	switch x := v.(type) {
	case string:
		if nk == "email" || nk == "emailaddress" {
			if reEmail.MatchString(x) {
				return r.Email(x)
			}
		}
		if nk == "phone" || nk == "mobile" || nk == "tel" || nk == "telephone" {
			if reCNMobile.MatchString(x) || reIntlTel.MatchString(x) {
				return r.Phone(x)
			}
		}
		if reJWT.MatchString(x) {
			return r.RedactJWT(x)
		}
		if nk == "email" || nk == "emailaddress" {
			return r.Email(x)
		}
		return r.Token(x)
	case json.Number:
		if r.mode == ModeMask {
			return "[REDACTED]"
		}
		return json.Number(strconv.FormatInt(r.numericToken(x.String()), 10))
	case float64:
		if r.mode == ModeMask {
			return "[REDACTED]"
		}
		return json.Number(strconv.FormatInt(r.numericToken(fmt.Sprintf("%v", x)), 10))
	case int:
		if r.mode == ModeMask {
			return "[REDACTED]"
		}
		return r.numericToken(strconv.Itoa(x))
	case int64:
		if r.mode == ModeMask {
			return "[REDACTED]"
		}
		return r.numericToken(strconv.FormatInt(x, 10))
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, vv := range x {
			out[k] = r.redactSensitiveValue(k, vv)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, vv := range x {
			out[i] = r.redactSensitiveValue(key, vv)
		}
		return out
	default:
		return v
	}
}

func (r *Redactor) RedactJSONValue(v any) any {
	if r.mode == ModeOff {
		return v
	}
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, vv := range x {
			if isSensitiveKey(k) {
				out[k] = r.redactSensitiveValue(k, vv)
			} else {
				out[k] = r.RedactJSONValue(vv)
			}
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, vv := range x {
			out[i] = r.RedactJSONValue(vv)
		}
		return out
	case string:
		return r.RedactText(x)
	default:
		return v
	}
}

func (r *Redactor) RedactJSON(data []byte) ([]byte, bool) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return data, false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return data, false
	}
	red := r.RedactJSONValue(v)
	out, err := json.Marshal(red)
	if err != nil {
		return data, false
	}
	return out, true
}

func (r *Redactor) RedactText(s string) string {
	if r.mode == ModeOff || s == "" {
		return s
	}
	// JWT first so email-like payloads are not partially matched inside it.
	s = reJWT.ReplaceAllStringFunc(s, func(tok string) string { return r.RedactJWT(tok) })
	s = reEmail.ReplaceAllStringFunc(s, func(m string) string { return r.Email(m) })
	s = reCNMobile.ReplaceAllStringFunc(s, func(m string) string { return r.Phone(m) })
	s = reIntlTel.ReplaceAllStringFunc(s, func(m string) string { return r.Phone(m) })
	s = reCard.ReplaceAllStringFunc(s, func(m string) string {
		if luhnValid(m) {
			return r.Card(m)
		}
		return m
	})
	// High-entropy opaque tokens, bounded by common delimiters.
	var b strings.Builder
	last := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || strings.ContainsRune(" \t\r\n\"'`,;()[]{}<>", rune(s[i])) {
			if i > last {
				seg := s[last:i]
				if LooksHighEntropySecret(seg) && !strings.HasPrefix(seg, "hm_") {
					b.WriteString(r.Token(seg))
				} else {
					b.WriteString(seg)
				}
			}
			if i < len(s) {
				b.WriteByte(s[i])
			}
			last = i + 1
		}
	}
	return b.String()
}

func (r *Redactor) RedactHeaderValue(name, value string) string {
	if r.mode == ModeOff {
		return value
	}
	lname := strings.ToLower(strings.TrimSpace(name))
	switch lname {
	case "authorization", "proxy-authorization":
		parts := strings.SplitN(strings.TrimSpace(value), " ", 2)
		if len(parts) == 2 {
			scheme, cred := parts[0], parts[1]
			if strings.EqualFold(scheme, "bearer") && reJWT.MatchString(cred) {
				return scheme + " " + r.RedactJWT(cred)
			}
			return scheme + " " + r.Token(cred)
		}
		if reJWT.MatchString(value) {
			return r.RedactJWT(value)
		}
		return r.Token(value)
	case "cookie":
		parts := strings.Split(value, ";")
		for i, p := range parts {
			kv := strings.SplitN(strings.TrimSpace(p), "=", 2)
			if len(kv) == 2 {
				parts[i] = kv[0] + "=" + r.Token(kv[1])
			}
		}
		return strings.Join(parts, "; ")
	case "set-cookie":
		parts := strings.Split(value, ";")
		if len(parts) > 0 {
			kv := strings.SplitN(strings.TrimSpace(parts[0]), "=", 2)
			if len(kv) == 2 {
				parts[0] = kv[0] + "=" + r.Token(kv[1])
			}
		}
		return strings.Join(parts, "; ")
	}
	if isSensitiveHeader(name) {
		return r.Token(value)
	}
	// Generic headers: only strong PII patterns, avoiding high-entropy path/etag mangling.
	s := reJWT.ReplaceAllStringFunc(value, func(tok string) string { return r.RedactJWT(tok) })
	s = reEmail.ReplaceAllStringFunc(s, func(m string) string { return r.Email(m) })
	return s
}

func (r *Redactor) RedactHeaders(h model.Headers) model.Headers {
	if r == nil || r.mode == ModeOff || h == nil {
		return h.Clone()
	}
	out := make(model.Headers, len(h))
	for k, vv := range h {
		cp := make([]string, len(vv))
		for i, v := range vv {
			cp[i] = r.RedactHeaderValue(k, v)
		}
		out[k] = cp
	}
	return out
}

func (r *Redactor) RedactQuery(raw string) string {
	if r == nil || r.mode == ModeOff || raw == "" {
		return raw
	}
	vals, err := url.ParseQuery(raw)
	if err != nil {
		return r.redactRawQuery(raw)
	}
	for k, vv := range vals {
		for i, v := range vv {
			if isSensitiveQueryKey(k) {
				vals[k][i] = r.Token(v)
			} else {
				vals[k][i] = r.RedactText(v)
			}
		}
	}
	return vals.Encode()
}

func (r *Redactor) redactRawQuery(raw string) string {
	var b strings.Builder
	start := 0
	for i := 0; i <= len(raw); i++ {
		if i == len(raw) || raw[i] == '&' || raw[i] == ';' {
			if i > start {
				b.WriteString(r.redactRawQueryPart(raw[start:i]))
			}
			if i < len(raw) {
				b.WriteByte(raw[i])
			}
			start = i + 1
		}
	}
	return b.String()
}

func (r *Redactor) redactRawQueryPart(part string) string {
	keyRaw, valRaw, hasEq := strings.Cut(part, "=")
	key, err := url.QueryUnescape(keyRaw)
	if err != nil {
		key = keyRaw
	}
	if isSensitiveQueryKey(key) {
		if !hasEq {
			return part
		}
		return keyRaw + "=" + r.Token(valRaw)
	}
	if !hasEq {
		return r.RedactText(part)
	}
	val, err := url.QueryUnescape(valRaw)
	if err != nil {
		val = valRaw
	}
	red := r.RedactText(val)
	if red == val {
		return part
	}
	return keyRaw + "=" + red
}

func (r *Redactor) RedactBody(contentType string, body []byte) []byte {
	if r == nil || r.mode == ModeOff || len(body) == 0 {
		return body
	}
	mt, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		mt = strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	}
	switch {
	case mt == "":
		trimmed := bytes.TrimSpace(body)
		if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
			if out, ok := r.RedactJSON(body); ok {
				return out
			}
		}
		if isTextBody(body) {
			return []byte(r.RedactText(string(body)))
		}
		return body
	case mt == "application/json" || strings.HasSuffix(mt, "+json"):
		if out, ok := r.RedactJSON(body); ok {
			return out
		}
		return []byte(r.RedactText(string(body)))
	case mt == "application/x-www-form-urlencoded":
		if out := r.RedactQuery(string(body)); out != "" {
			return []byte(out)
		}
		return body
	case mt == "text/event-stream":
		return r.RedactSSE(body)
	case strings.HasPrefix(mt, "text/") || mt == "application/xml" || mt == "application/graphql" || mt == "application/javascript":
		return []byte(r.RedactText(string(body)))
	default:
		return body
	}
}

func (r *Redactor) redactSSELine(line string) string {
	if strings.HasPrefix(line, "data:") {
		payload := strings.TrimPrefix(line, "data:")
		lead := ""
		if strings.HasPrefix(payload, " ") {
			lead = " "
			payload = payload[1:]
		}
		trimmed := strings.TrimSpace(payload)
		if trimmed == "" || trimmed == "[DONE]" {
			return line
		}
		if out, ok := r.RedactJSON([]byte(trimmed)); ok {
			return "data:" + lead + string(out)
		}
		return "data:" + lead + r.RedactText(payload)
	}
	if strings.HasPrefix(line, "event:") || strings.HasPrefix(line, "id:") || strings.HasPrefix(line, "retry:") || strings.HasPrefix(line, ":") {
		return r.RedactText(line)
	}
	return r.RedactText(line)
}

func (r *Redactor) RedactSSE(body []byte) []byte {
	if r == nil || r.mode == ModeOff || len(body) == 0 {
		return body
	}
	// Preserve invalid UTF-8 byte sequences: only line-redact when valid text.
	if !isValidUTF8(body) {
		return body
	}
	lines := strings.Split(string(body), "\n")
	for i, line := range lines {
		cr := ""
		if strings.HasSuffix(line, "\r") {
			cr = "\r"
			line = strings.TrimSuffix(line, "\r")
		}
		lines[i] = r.redactSSELine(line) + cr
	}
	return []byte(strings.Join(lines, "\n"))
}

func isValidUTF8(b []byte) bool { return utf8.Valid(b) }

func isTextBody(b []byte) bool {
	if !utf8.Valid(b) {
		return false
	}
	for _, c := range b {
		if c == 0x7f || (c < 0x20 && c != '\t' && c != '\n' && c != '\r') {
			return false
		}
	}
	return true
}

func (r *Redactor) RedactFrame(kind string, raw []byte) []byte {
	if r == nil || r.mode == ModeOff || len(raw) == 0 {
		return raw
	}
	switch kind {
	case model.FrameSSE:
		return r.RedactSSE(raw)
	case model.FrameText:
		if out, ok := r.RedactJSON(raw); ok {
			return out
		}
		if isValidUTF8(raw) {
			return []byte(r.RedactText(string(raw)))
		}
		return raw
	case model.FrameClose, model.FramePing, model.FramePong, model.FrameContinuation:
		return raw
	default:
		return raw
	}
}
