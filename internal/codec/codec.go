package codec

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"strings"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/zstd"
)

func NormalizeEncoding(enc string) string {
	return strings.ToLower(strings.TrimSpace(enc))
}

func IsSupportedEncoding(enc string) bool {
	switch NormalizeEncoding(enc) {
	case "", "identity", "gzip", "x-gzip", "deflate", "br", "zstd":
		return true
	}
	return false
}

// Decode applies content codings in reverse order (RFC 9110).
func Decode(data []byte, contentEncoding string) ([]byte, error) {
	if len(data) == 0 || strings.TrimSpace(contentEncoding) == "" {
		return data, nil
	}
	encs := strings.Split(contentEncoding, ",")
	cur := data
	for i := len(encs) - 1; i >= 0; i-- {
		enc := NormalizeEncoding(encs[i])
		if enc == "" || enc == "identity" {
			continue
		}
		var err error
		cur, err = decodeOne(cur, enc)
		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", enc, err)
		}
	}
	return cur, nil
}

const maxDecodedBytes = 256 << 20

func readDecoded(r io.Reader) ([]byte, error) {
	out, err := io.ReadAll(io.LimitReader(r, maxDecodedBytes+1))
	if err != nil {
		return nil, err
	}
	if len(out) > maxDecodedBytes {
		return nil, fmt.Errorf("decoded content exceeds %d bytes", maxDecodedBytes)
	}
	return out, nil
}

func decodeOne(data []byte, enc string) ([]byte, error) {
	switch enc {
	case "gzip", "x-gzip":
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		defer zr.Close()
		return readDecoded(zr)
	case "deflate":
		// Most servers send zlib-wrapped deflate; some send raw DEFLATE.
		if zr, err := zlib.NewReader(bytes.NewReader(data)); err == nil {
			out, rerr := readDecoded(zr)
			_ = zr.Close()
			if rerr == nil {
				return out, nil
			}
		}
		fr := flate.NewReader(bytes.NewReader(data))
		defer fr.Close()
		return readDecoded(fr)
	case "br":
		return readDecoded(brotli.NewReader(bytes.NewReader(data)))
	case "zstd":
		dec, err := zstd.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		defer dec.Close()
		return readDecoded(dec)
	}
	return nil, fmt.Errorf("unsupported content-encoding %q", enc)
}

func Encode(data []byte, contentEncoding string) ([]byte, error) {
	if strings.TrimSpace(contentEncoding) == "" {
		return data, nil
	}
	cur := data
	for _, raw := range strings.Split(contentEncoding, ",") {
		enc := NormalizeEncoding(raw)
		if enc == "" || enc == "identity" {
			continue
		}
		var err error
		cur, err = encodeOne(cur, enc)
		if err != nil {
			return nil, err
		}
	}
	return cur, nil
}

func encodeOne(data []byte, enc string) ([]byte, error) {
	switch enc {
	case "gzip", "x-gzip":
		var buf bytes.Buffer
		zw := gzip.NewWriter(&buf)
		if _, err := zw.Write(data); err != nil {
			return nil, err
		}
		if err := zw.Close(); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	case "deflate":
		var buf bytes.Buffer
		zw := zlib.NewWriter(&buf)
		if _, err := zw.Write(data); err != nil {
			return nil, err
		}
		if err := zw.Close(); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	case "br":
		var buf bytes.Buffer
		bw := brotli.NewWriter(&buf)
		if _, err := bw.Write(data); err != nil {
			return nil, err
		}
		if err := bw.Close(); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	case "zstd":
		enc, err := zstd.NewWriter(nil)
		if err != nil {
			return nil, err
		}
		defer enc.Close()
		return enc.EncodeAll(data, nil), nil
	}
	return nil, fmt.Errorf("unsupported content-encoding %q", enc)
}

func MediaType(contentType string) string {
	mt, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	}
	return strings.ToLower(mt)
}

func IsJSON(contentType string) bool {
	mt := MediaType(contentType)
	return mt == "application/json" || strings.HasSuffix(mt, "+json") || mt == "application/graphql-response+json"
}

func IsTextual(contentType string) bool {
	mt := MediaType(contentType)
	if strings.HasPrefix(mt, "text/") {
		return true
	}
	switch mt {
	case "application/json", "application/xml", "application/javascript", "application/x-www-form-urlencoded",
		"application/graphql", "application/graphql-response+json", "application/x-ndjson", "application/yaml",
		"application/x-yaml", "application/xhtml+xml":
		return true
	}
	return strings.HasSuffix(mt, "+json") || strings.HasSuffix(mt, "+xml")
}

func IsBinary(contentType string) bool {
	if IsTextual(contentType) {
		return false
	}
	mt := MediaType(contentType)
	if mt == "" || mt == "application/octet-stream" || strings.HasPrefix(mt, "image/") || strings.HasPrefix(mt, "audio/") ||
		strings.HasPrefix(mt, "video/") || strings.HasPrefix(mt, "font/") {
		return true
	}
	switch mt {
	case "application/pdf", "application/zip", "application/gzip", "application/x-gzip", "application/x-tar",
		"application/protobuf", "application/grpc", "application/wasm", "application/msword",
		"application/vnd.ms-excel", "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		return true
	}
	return strings.HasPrefix(mt, "application/vnd.")
}

func SniffMagic(data []byte) string {
	switch {
	case len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}):
		return "png"
	case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return "jpeg"
	case len(data) >= 5 && bytes.HasPrefix(data, []byte("%PDF-")):
		return "pdf"
	case len(data) >= 4 && bytes.Equal(data[:4], []byte{'G', 'I', 'F', '8'}):
		return "gif"
	case len(data) >= 4 && bytes.Equal(data[:4], []byte{0x50, 0x4B, 0x03, 0x04}):
		return "zip"
	case len(data) >= 4 && bytes.Equal(data[:4], []byte{0x1F, 0x8B, 0x08, 0x00}):
		return "gzip"
	case len(data) >= 4 && bytes.Equal(data[:4], []byte{0x28, 0xB5, 0x2F, 0xFD}):
		return "zstd"
	case len(data) >= 4 && bytes.Equal(data[:4], []byte{'R', 'I', 'F', 'F'}):
		return "riff"
	case len(data) >= 4 && bytes.Equal(data[:4], []byte{0x00, 0x61, 0x73, 0x6D}):
		return "wasm"
	}
	return "binary"
}

func Base64(data []byte) string { return base64.StdEncoding.EncodeToString(data) }

var ErrTooLarge = errors.New("payload exceeds decode limit")
