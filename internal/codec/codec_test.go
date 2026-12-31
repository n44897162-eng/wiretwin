package codec

import (
	"bytes"
	"strings"
	"testing"
)

func TestEncodeDecodeMultipleCodings(t *testing.T) {
	payload := []byte(strings.Repeat("WireTwin multi coding payload. ", 32))
	for _, enc := range []string{"gzip, br", "br, gzip", "gzip, deflate", "zstd"} {
		encoded, err := Encode(payload, enc)
		if err != nil {
			t.Fatalf("Encode(%q): %v", enc, err)
		}
		if bytes.Equal(encoded, payload) {
			t.Fatalf("Encode(%q) did not compress payload", enc)
		}
		decoded, err := Decode(encoded, enc)
		if err != nil {
			t.Fatalf("Decode(%q): %v", enc, err)
		}
		if !bytes.Equal(decoded, payload) {
			t.Fatalf("Decode(%q) round trip mismatch", enc)
		}
	}
}

func TestCodecRejectsInvalidAndUnsupported(t *testing.T) {
	if _, err := Decode([]byte("not gzip"), "gzip"); err == nil {
		t.Fatal("expected invalid gzip error")
	}
	if _, err := Encode([]byte("x"), "bogus"); err == nil {
		t.Fatal("expected unsupported encoding error")
	}
	out, err := Decode([]byte("plain"), "")
	if err != nil || string(out) != "plain" {
		t.Fatalf("identity decode mismatch: %q %v", out, err)
	}
}
