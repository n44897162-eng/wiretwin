package grpcproto

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"strings"
)

// IsGRPCWebText reports whether contentType denotes base64-encoded gRPC-Web text.
func IsGRPCWebText(contentType string) bool {
	ct := strings.ToLower(strings.TrimSpace(contentType))
	if i := strings.IndexByte(ct, ';'); i >= 0 {
		ct = strings.TrimSpace(ct[:i])
	}
	return ct == "application/grpc-web-text" || strings.HasPrefix(ct, "application/grpc-web-text+")
}

// IsGRPCWeb reports whether contentType denotes binary or text gRPC-Web.
func IsGRPCWeb(contentType string) bool {
	ct := strings.ToLower(strings.TrimSpace(contentType))
	if i := strings.IndexByte(ct, ';'); i >= 0 {
		ct = strings.TrimSpace(ct[:i])
	}
	return ct == "application/grpc-web" || strings.HasPrefix(ct, "application/grpc-web+") || IsGRPCWebText(ct)
}

// DecodeGRPCWebText decodes one or more concatenated standard base64 chunks
// used by application/grpc-web-text payloads.
func DecodeGRPCWebText(body []byte) ([]byte, error) {
	// Strip ASCII whitespace (\r, \n, space, tab) and split on '=' padding boundaries
	// because gRPC-Web text streams concatenate independently padded base64 chunks.
	clean := make([]byte, 0, len(body))
	for _, c := range body {
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			continue
		}
		clean = append(clean, c)
	}
	if len(clean) == 0 {
		return nil, nil
	}
	var out []byte
	pos := 0
	for pos < len(clean) {
		end := len(clean)
		// Find the end of the next padded chunk (one or two '=' chars).
		if eq := bytes.IndexByte(clean[pos:], '='); eq >= 0 {
			end = pos + eq + 1
			for end < len(clean) && clean[end] == '=' {
				end++
			}
		}
		chunk := clean[pos:end]
		dec := make([]byte, base64.StdEncoding.DecodedLen(len(chunk)))
		n, err := base64.StdEncoding.Decode(dec, chunk)
		if err != nil {
			return nil, fmt.Errorf("invalid grpc-web-text base64 chunk: %w", err)
		}
		out = append(out, dec[:n]...)
		if len(out) > 256<<20 {
			return nil, fmt.Errorf("grpc-web-text payload exceeds 256MB limit")
		}
		pos = end
	}
	return out, nil
}

// parseGRPCWebTrailers parses HTTP/1.1-style "key: value\r\n" trailer lines
// from a gRPC-Web trailer frame (flag bit 0x80).
func parseGRPCWebTrailers(payload []byte) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(string(payload), "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" {
			continue
		}
		if k, v, ok := strings.Cut(line, ":"); ok {
			key := strings.ToLower(strings.TrimSpace(k))
			if key != "" {
				out[key] = strings.TrimSpace(v)
			}
		}
	}
	return out
}

// EncodeGRPCWebBinary encodes protobuf message payloads plus optional inline
// gRPC-Web trailers (flag 0x80).
func EncodeGRPCWebBinary(payloads [][]byte, trailers map[string]string) []byte {
	out := JoinFrames(payloads)
	if len(trailers) > 0 {
		var tb bytes.Buffer
		for k, v := range trailers {
			tb.WriteString(strings.ToLower(strings.TrimSpace(k)))
			tb.WriteString(": ")
			tb.WriteString(strings.TrimSpace(v))
			tb.WriteString("\r\n")
		}
		payload := tb.Bytes()
		hdr := make([]byte, 5)
		hdr[0] = 0x80
		binary.BigEndian.PutUint32(hdr[1:], uint32(len(payload)))
		out = append(out, hdr...)
		out = append(out, payload...)
	}
	return out
}

// EncodeGRPCWebText encodes protobuf message payloads plus optional trailers
// into an application/grpc-web-text base64 body.
func EncodeGRPCWebText(payloads [][]byte, trailers map[string]string) []byte {
	bin := EncodeGRPCWebBinary(payloads, trailers)
	return []byte(base64.StdEncoding.EncodeToString(bin))
}

func looksLikeBase64GRPCWeb(body []byte) bool {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) < 8 {
		return false
	}
	for _, c := range trimmed {
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '+' || c == '/' || c == '=' || c == '\r' || c == '\n' || c == ' ' || c == '\t' {
			continue
		}
		return false
	}
	return true
}
