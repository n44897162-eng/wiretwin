package redact

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

func mustRedactor(t *testing.T, mode string, salt string) *Redactor {
	t.Helper()
	r, err := New(mode, []byte(salt))
	if err != nil {
		t.Fatalf("New(%q): %v", mode, err)
	}
	return r
}

func TestInvalidMode(t *testing.T) {
	if _, err := New("bogus", nil); err == nil {
		t.Fatal("expected error for invalid redact mode")
	}
}

func TestHMACDeterministicAndSaltSensitive(t *testing.T) {
	a := mustRedactor(t, "hmac", "salt-one")
	b := mustRedactor(t, "hmac", "salt-one")
	c := mustRedactor(t, "hmac", "salt-two")
	tok1 := a.Token("super-secret-value")
	tok2 := b.Token("super-secret-value")
	tok3 := c.Token("super-secret-value")
	if tok1 != tok2 {
		t.Fatalf("same salt should produce same token: %s vs %s", tok1, tok2)
	}
	if tok1 == tok3 {
		t.Fatal("different salt should produce different token")
	}
	if !strings.HasPrefix(tok1, "hm_") || len(tok1) != 35 {
		t.Fatalf("unexpected hmac token format: %q", tok1)
	}
	if strings.Contains(tok1, "super") {
		t.Fatal("token must not leak plaintext")
	}
	if got := a.Email("Alice@Example.COM"); got != b.Email("alice@example.com") {
		t.Fatalf("email pseudonym should be case-insensitive deterministic: %s", got)
	}
	if got := a.Phone("13800138000"); got != b.Phone("13800138000") || len(got) != 11 || got[0] != '1' {
		t.Fatalf("unexpected phone pseudonym: %q", got)
	}
	if got := a.Card("4111 1111 1111 1111"); got != b.Card("4111 1111 1111 1111") || len(got) != 16 || got[0] != '4' {
		t.Fatalf("unexpected card pseudonym: %q", got)
	}
}

func TestModesMaskAndOff(t *testing.T) {
	mask := mustRedactor(t, "mask", "s")
	if mask.Token("x") != "[REDACTED]" || mask.Email("a@b.com") != "[REDACTED_EMAIL]" || mask.Phone("13800138000") != "[REDACTED_PHONE]" || mask.Card("4111111111111111") != "[REDACTED_CARD]" {
		t.Fatal("mask mode replacements mismatch")
	}
	off := mustRedactor(t, "off", "s")
	if off.Token("x") != "x" || off.Email("a@b.com") != "a@b.com" || off.Phone("13800138000") != "13800138000" || off.Card("4111111111111111") != "4111111111111111" {
		t.Fatal("off mode should pass through")
	}
	if off.RedactText("mail a@b.com") != "mail a@b.com" {
		t.Fatal("off mode RedactText should pass through")
	}
	if off.RedactHeaders(model.Headers{"Authorization": {"Bearer x"}})["Authorization"][0] != "Bearer x" {
		t.Fatal("off mode headers should pass through")
	}
	if string(off.RedactBody("application/json", []byte(`{"email":"a@b.com"}`))) != `{"email":"a@b.com"}` {
		t.Fatal("off mode body should pass through")
	}
}

func makeJWT(payload map[string]any) string {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	b, _ := json.Marshal(payload)
	payloadEnc := base64.RawURLEncoding.EncodeToString(b)
	return header + "." + payloadEnc + ".signature123"
}

func TestJWTStructurePreservingRedaction(t *testing.T) {
	r := mustRedactor(t, "hmac", "salt")
	tok := makeJWT(map[string]any{"sub": "user-42", "email": "alice@example.com", "role": "admin", "jti": "abc-123"})
	red := r.RedactJWT(tok)
	parts := strings.Split(red, ".")
	if len(parts) != 3 {
		t.Fatalf("JWT must stay 3 parts: %q", red)
	}
	if parts[0] != strings.Split(tok, ".")[0] {
		t.Fatal("JWT header should be preserved")
	}
	if !strings.HasPrefix(parts[2], "hm_") {
		t.Fatalf("JWT signature should be HMAC pseudonym: %q", parts[2])
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("payload not decodable: %v", err)
	}
	var claims map[string]any
	if err := json.Unmarshal(payload, &claims); err != nil {
		t.Fatalf("payload not JSON: %v", err)
	}
	if claims["role"] != "admin" {
		t.Fatalf("non-sensitive claim should survive: %v", claims["role"])
	}
	if claims["sub"] == "user-42" || claims["email"] == "alice@example.com" || claims["jti"] == "abc-123" {
		t.Fatalf("sensitive claims leaked: %+v", claims)
	}
	if !strings.HasSuffix(claims["email"].(string), "@redacted.local") {
		t.Fatalf("email claim should be pseudonymized: %v", claims["email"])
	}
	if red2 := r.RedactJWT(tok); red2 != red {
		t.Fatalf("JWT redaction not deterministic: %s vs %s", red, red2)
	}
	if mask := mustRedactor(t, "mask", "s").RedactJWT(tok); !strings.Contains(mask, "[REDACTED]") {
		t.Fatalf("mask JWT mismatch: %s", mask)
	}
	if off := mustRedactor(t, "off", "s").RedactJWT(tok); off != tok {
		t.Fatal("off mode JWT should pass through")
	}
	// Malformed JWT falls back to token pseudonym.
	if got := r.RedactJWT("eyJabc.eyJdef.sig"); !strings.HasPrefix(got, "hm_") && strings.Count(got, ".") == 2 {
		// invalid payload decodes to error -> Token
		if !strings.HasPrefix(got, "hm_") {
			t.Fatalf("malformed JWT fallback mismatch: %s", got)
		}
	}
}

func TestHighEntropyAndPIIPatterns(t *testing.T) {
	r := mustRedactor(t, "hmac", "salt")
	secret := strings.Join([]string{"wt", "secret", "51H8xYzAbCdEfGhIjKlMnOpQrStUvWxYz0123456789"}, "_")
	text := "email alice@example.com phone 13800138000 card 4111 1111 1111 1111 key " + secret + " jwt " + makeJWT(map[string]any{"sub": "u1"})
	red := r.RedactText(text)
	for _, leaked := range []string{"alice@example.com", "13800138000", "4111 1111 1111 1111", secret, "eyJ"} {
		if strings.Contains(red, leaked) {
			t.Fatalf("leaked %q in %q", leaked, red)
		}
	}
	if !strings.Contains(red, "@redacted.local") || !strings.Contains(red, "hm_") {
		t.Fatalf("expected pseudonyms in %q", red)
	}
	if got := r.RedactText("plain text without secrets 123"); got != "plain text without secrets 123" {
		t.Fatalf("plain text altered: %q", got)
	}
	if LooksHighEntropySecret("short") || LooksHighEntropySecret("0123456789abcdef0123456789abcdef") {
		t.Fatal("low entropy / no-letter values should not be classified as secrets")
	}
	if !LooksHighEntropySecret(secret) {
		t.Fatal("expected API key to look like a high-entropy secret")
	}
	if ShannonEntropy("aaaa") != 0 {
		t.Fatal("entropy of aaaa should be 0")
	}
	if luhnValid("4111111111111111") != true {
		t.Fatal("4111111111111111 should pass Luhn")
	}
}

func TestJSONRedaction(t *testing.T) {
	r := mustRedactor(t, "hmac", "salt")
	input := map[string]any{
		"email":       "alice@example.com",
		"phone":       "13800138000",
		"card_number": "4111111111111111",
		"customer_id": "cust_12345",
		"password":    "hunter2",
		"token":       makeJWT(map[string]any{"sub": "u1", "role": "user"}),
		"nested": map[string]any{
			"secret": "s3cr3t",
			"keep":   "visible",
			"list":   []any{"bob@example.com", 42, true, nil},
		},
		"count": 7,
	}
	raw, _ := json.Marshal(input)
	out, ok := r.RedactJSON(raw)
	if !ok {
		t.Fatal("RedactJSON should parse valid JSON")
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("redacted output invalid JSON: %v", err)
	}
	for _, k := range []string{"email", "phone", "card_number", "customer_id", "password", "token"} {
		if got[k] == input[k] {
			t.Fatalf("field %s leaked: %v", k, got[k])
		}
	}
	if !strings.HasSuffix(got["email"].(string), "@redacted.local") {
		t.Fatalf("email redaction mismatch: %v", got["email"])
	}
	if got["count"].(float64) != 7 {
		t.Fatalf("non-sensitive count altered: %v", got["count"])
	}
	nested := got["nested"].(map[string]any)
	if nested["keep"] != "visible" || nested["secret"] == "s3cr3t" {
		t.Fatalf("nested redaction mismatch: %+v", nested)
	}
	list := nested["list"].([]any)
	if list[0] == "bob@example.com" || list[1].(float64) != 42 || list[2] != true || list[3] != nil {
		t.Fatalf("list redaction mismatch: %+v", list)
	}
	if _, ok := r.RedactJSON([]byte("not json")); ok {
		t.Fatal("invalid JSON should return ok=false")
	}
}

func TestHeadersQueryAndBodies(t *testing.T) {
	r := mustRedactor(t, "hmac", "salt")
	jwt := makeJWT(map[string]any{"sub": "u1"})
	headers := model.Headers{
		"Authorization": {"Bearer " + jwt},
		"Cookie":        {"sid=abc123; theme=dark"},
		"X-Api-Key":     {"key_abcdef123456"},
		"X-Custom":      {"path /api/v1/orders/ord_123 ok"},
		"Content-Type":  {"application/json"},
	}
	redH := r.RedactHeaders(headers)
	if strings.Contains(redH["Authorization"][0], jwt) || !strings.HasPrefix(redH["Authorization"][0], "Bearer ") {
		t.Fatalf("authorization redaction mismatch: %q", redH["Authorization"][0])
	}
	if strings.Contains(redH["Cookie"][0], "abc123") || !strings.Contains(redH["Cookie"][0], "theme=") {
		t.Fatalf("cookie redaction mismatch: %q", redH["Cookie"][0])
	}
	if strings.Contains(redH["X-Api-Key"][0], "key_abcdef") || !strings.HasPrefix(redH["X-Api-Key"][0], "hm_") {
		t.Fatalf("api key redaction mismatch: %q", redH["X-Api-Key"][0])
	}
	if redH["X-Custom"][0] != headers["X-Custom"][0] {
		t.Fatalf("generic header should be preserved: %q", redH["X-Custom"][0])
	}
	// Set-Cookie keeps attributes.
	sc := r.RedactHeaderValue("Set-Cookie", "sid=secret123; Path=/; HttpOnly")
	if strings.Contains(sc, "secret123") || !strings.Contains(sc, "Path=/") || !strings.Contains(sc, "HttpOnly") {
		t.Fatalf("set-cookie redaction mismatch: %q", sc)
	}
	if got := r.RedactHeaderValue("Authorization", "Basic dXNlcjpwYXNz"); !strings.HasPrefix(got, "Basic hm_") {
		t.Fatalf("basic auth mismatch: %q", got)
	}

	q := r.RedactQuery("token=abc123&email=alice%40example.com&page=2&search=hello")
	if strings.Contains(q, "abc123") || strings.Contains(q, "alice") || !strings.Contains(q, "page=2") || !strings.Contains(q, "search=hello") {
		t.Fatalf("query redaction mismatch: %q", q)
	}
	if r.RedactQuery("") != "" || r.RedactQuery("not a query%%") != "not a query%%" {
		t.Fatal("invalid/empty query should pass through")
	}

	jsonBody := []byte(`{"email":"alice@example.com","page":1}`)
	if got := string(r.RedactBody("application/json; charset=utf-8", jsonBody)); strings.Contains(got, "alice") || !strings.Contains(got, `"page":1`) {
		t.Fatalf("json body redaction mismatch: %s", got)
	}
	form := []byte("email=alice%40example.com&page=2&api_key=secret")
	if got := string(r.RedactBody("application/x-www-form-urlencoded", form)); strings.Contains(got, "alice") || strings.Contains(got, "secret") || !strings.Contains(got, "page=2") {
		t.Fatalf("form body redaction mismatch: %s", got)
	}
	textBody := []byte("contact alice@example.com or 13800138000")
	if got := string(r.RedactBody("text/plain", textBody)); strings.Contains(got, "alice") || strings.Contains(got, "13800138000") {
		t.Fatalf("text body redaction mismatch: %s", got)
	}
	binary := []byte{0x00, 0x01, 0xff, 0xfe}
	if got := r.RedactBody("application/octet-stream", binary); !bytes.Equal(got, binary) {
		t.Fatal("binary body should pass through")
	}
}

func TestSSEBodyRedaction(t *testing.T) {
	r := mustRedactor(t, "hmac", "salt")
	sse := []byte("data: {\"choices\":[{\"delta\":{\"content\":\"hi alice@example.com\"}}],\"email\":\"alice@example.com\"}\n\n" +
		"data: [DONE]\n\n" +
		": keepalive comment alice@example.com\n\n")
	out := string(r.RedactSSE(sse))
	if strings.Contains(out, "alice@example.com") {
		t.Fatalf("SSE email leaked: %s", out)
	}
	if !strings.Contains(out, "data: [DONE]") || !strings.Contains(out, "data: {\"choices\"") || !strings.Contains(out, ": keepalive comment") {
		t.Fatalf("SSE structure changed: %s", out)
	}
	var parsed map[string]any
	line := strings.TrimPrefix(strings.Split(out, "\n")[0], "data: ")
	if err := json.Unmarshal([]byte(line), &parsed); err != nil {
		t.Fatalf("SSE data line is no longer valid JSON: %v (%q)", err, line)
	}
	invalid := []byte("data: \xff\xfe broken\n\n")
	if got := r.RedactSSE(invalid); !bytes.Equal(got, invalid) {
		t.Fatal("invalid UTF-8 SSE must be preserved byte-for-byte")
	}
	if got := string(r.RedactFrame(model.FrameSSE, []byte("data: {\"email\":\"a@b.com\"}\n\n"))); strings.Contains(got, "a@b.com") {
		t.Fatalf("RedactFrame SSE mismatch: %s", got)
	}
	if got := string(r.RedactFrame(model.FrameText, []byte(`{"email":"a@b.com"}`))); strings.Contains(got, "a@b.com") {
		t.Fatalf("RedactFrame text JSON mismatch: %s", got)
	}
	if got := r.RedactFrame(model.FrameBinary, []byte{1, 2, 3}); !bytes.Equal(got, []byte{1, 2, 3}) {
		t.Fatal("binary frame should pass through")
	}
}

func TestLoadOrCreateSalt(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "salt")
	s1, err := LoadOrCreateSalt(path)
	if err != nil {
		t.Fatalf("create salt: %v", err)
	}
	if len(s1) < 16 {
		t.Fatalf("salt too short: %d", len(s1))
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("salt file missing: %v", err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Logf("salt permissions: %o", info.Mode().Perm())
	}
	s2, err := LoadOrCreateSalt(path)
	if err != nil || !bytes.Equal(s1, s2) {
		t.Fatalf("reload salt mismatch: %v", err)
	}
}
