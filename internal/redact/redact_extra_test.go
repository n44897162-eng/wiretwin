package redact

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func TestRedactJSONRejectsTrailingData(t *testing.T) {
	r := mustRedactor(t, "hmac", "salt")
	raw := []byte(`{"email":"alice@example.com"} {"extra":1}`)
	out, ok := r.RedactJSON(raw)
	if ok {
		t.Fatal("RedactJSON should reject trailing data")
	}
	if !bytes.Equal(out, raw) {
		t.Fatalf("rejected JSON should be returned unchanged: %q", out)
	}
}

func TestRedactJWTRejectsTrailingPayload(t *testing.T) {
	r := mustRedactor(t, "hmac", "salt")
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"u1"} trailing`))
	tok := "eyJhbGciOiJIUzI1NiJ9." + payload + ".sig"
	got := r.RedactJWT(tok)
	if strings.Contains(got, "u1") || !strings.HasPrefix(got, "hm_") {
		t.Fatalf("JWT with trailing payload should be token-redacted, got %q", got)
	}
}

func TestRedactQueryFallbackStillRedactsMalformedInput(t *testing.T) {
	r := mustRedactor(t, "hmac", "salt")
	if got := r.RedactQuery("not a query%%"); got != "not a query%%" {
		t.Fatalf("non-sensitive malformed query should pass through: %q", got)
	}
	for _, raw := range []string{
		"token=secret%ZZ&email=alice%40example.com&page=2",
		"token=abc123;page=2",
		"api_key=secret;page=2",
	} {
		got := r.RedactQuery(raw)
		for _, bad := range []string{"secret", "abc123", "alice"} {
			if strings.Contains(got, bad) {
				t.Fatalf("RedactQuery(%q) leaked %q: %q", raw, bad, got)
			}
		}
		if !strings.Contains(got, "page=2") {
			t.Fatalf("RedactQuery(%q) dropped non-sensitive param: %q", raw, got)
		}
	}
}

func TestRedactBodyEmptyContentTypeSniffing(t *testing.T) {
	r := mustRedactor(t, "hmac", "salt")
	jsonBody := []byte(`{"email":"alice@example.com","n":1}`)
	out := r.RedactBody("", jsonBody)
	if strings.Contains(string(out), "alice") {
		t.Fatalf("empty content-type JSON leaked email: %s", out)
	}
	var decoded map[string]any
	if err := json.Unmarshal(out, &decoded); err != nil {
		t.Fatalf("empty content-type JSON output invalid: %v (%s)", err, out)
	}
	textOut := r.RedactBody("", []byte("contact alice@example.com"))
	if strings.Contains(string(textOut), "alice") {
		t.Fatalf("empty content-type text leaked email: %s", textOut)
	}
	bin := []byte{0x00, 0x01, 0xff, 0xfe}
	if got := r.RedactBody("", bin); !bytes.Equal(got, bin) {
		t.Fatal("empty content-type binary body should pass through")
	}
}
