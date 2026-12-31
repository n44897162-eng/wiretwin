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

func TestSniffMagicGzipFlags(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"gzip-flags", []byte{0x1F, 0x8B, 0x08, 0x04, 0x00, 0x00}, "gzip"},
		{"gzip-fname", []byte{0x1F, 0x8B, 0x08, 0x08}, "gzip"},
		{"gzip-too-short", []byte{0x1F, 0x8B}, "binary"},
		{"png", []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}, "png"},
	} {
		if got := SniffMagic(tc.data); got != tc.want {
			t.Errorf("%s: SniffMagic = %q, want %q", tc.name, got, tc.want)
		}
	}
}
