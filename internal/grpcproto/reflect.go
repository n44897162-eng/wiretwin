package grpcproto

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/http2"
)

const reflectionProtoSrc = `syntax = "proto3";
package grpc.reflection.v1alpha;

message ServerReflectionRequest {
  string host = 1;
  string file_by_filename = 3;
  string file_containing_symbol = 4;
  string all_extension_numbers_of_type = 6;
  string list_services = 7;
}
message FileDescriptorResponse { repeated bytes file_descriptor_proto = 1; }
message ExtensionNumberResponse { string base_type_name = 1; repeated int32 extension_number = 2; }
message ServiceResponse { string name = 1; }
message ListServiceResponse { repeated ServiceResponse service = 1; }
message ErrorResponse { int32 error_code = 1; string error_message = 2; }
message ServerReflectionResponse {
  string valid_host = 1;
  ServerReflectionRequest original_request = 2;
  FileDescriptorResponse file_descriptor_response = 4;
  ExtensionNumberResponse all_extension_numbers_response = 5;
  ListServiceResponse list_services_response = 6;
  ErrorResponse error_response = 7;
}
`

var (
	reflOnce   sync.Once
	reflSchema *Schema
	reflErr    error
)

func reflectionSchema() (*Schema, error) {
	reflOnce.Do(func() {
		f, err := ParseString("grpc_reflection.proto", reflectionProtoSrc)
		if err != nil {
			reflErr = err
			return
		}
		s := NewSchema()
		s.addFile(f)
		if err := s.Resolve(); err != nil {
			reflErr = err
			return
		}
		reflSchema = s
	})
	return reflSchema, reflErr
}

var reflectionPaths = []string{
	"/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo",
	"/grpc.reflection.v1.ServerReflection/ServerReflectionInfo",
}

type reflectionTransport struct {
	client *http.Client
	base   string
	path   string
}

func newReflectionTransport(target string, timeout time.Duration) (*reflectionTransport, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return nil, errors.New("empty reflection target")
	}
	if !strings.Contains(target, "://") {
		target = "http://" + target
	}
	u, err := url.Parse(target)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("invalid reflection target %q", target)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme == "h2c" {
		scheme = "http"
		u.Scheme = "http"
	}
	if scheme != "http" && scheme != "https" {
		return nil, fmt.Errorf("unsupported reflection scheme %q", u.Scheme)
	}
	u.Path = ""
	u.RawQuery = ""
	u.Fragment = ""
	dialer := &net.Dialer{Timeout: timeout}
	tr := &http2.Transport{
		AllowHTTP: scheme == "http",
		DialTLSContext: func(ctx context.Context, network, addr string, cfg *tls.Config) (net.Conn, error) {
			if scheme == "http" {
				return dialer.DialContext(ctx, network, addr)
			}
			td := &tls.Dialer{NetDialer: dialer, Config: &tls.Config{InsecureSkipVerify: true, NextProtos: []string{"h2"}}}
			return td.DialContext(ctx, network, addr)
		},
	}
	client := &http.Client{Transport: tr, Timeout: timeout}
	return &reflectionTransport{client: client, base: strings.TrimSuffix(u.String(), "/"), path: reflectionPaths[0]}, nil
}

func (rt *reflectionTransport) roundTrip(request map[string]any) (map[string]any, error) {
	rs, err := reflectionSchema()
	if err != nil {
		return nil, err
	}
	reqMsg := rs.Messages["grpc.reflection.v1alpha.ServerReflectionRequest"]
	respMsg := rs.Messages["grpc.reflection.v1alpha.ServerReflectionResponse"]
	payload, err := EncodeMessage(reqMsg, request)
	if err != nil {
		return nil, err
	}
	frame := JoinFrames([][]byte{payload})
	var lastErr error
	paths := []string{rt.path, reflectionPaths[0], reflectionPaths[1]}
	seen := map[string]bool{}
	for _, p := range paths {
		if seen[p] {
			continue
		}
		seen[p] = true
		ctx, cancel := context.WithTimeout(context.Background(), rt.client.Timeout)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, rt.base+p, bytes.NewReader(frame))
		if err != nil {
			cancel()
			return nil, err
		}
		req.Header.Set("Content-Type", "application/grpc")
		req.Header.Set("Te", "trailers")
		req.Header.Set("User-Agent", "wiretwin-grpc-reflection/1.0")
		resp, err := rt.client.Do(req)
		if err != nil {
			cancel()
			lastErr = err
			continue
		}
		body, rerr := readOneGRPCFrame(resp.Body)
		resp.Body.Close()
		cancel()
		if rerr != nil {
			lastErr = rerr
			continue
		}
		if len(body) == 0 {
			lastErr = errors.New("empty reflection response")
			continue
		}
		decoded, derr := DecodeMessage(respMsg, body)
		if derr != nil {
			lastErr = derr
			continue
		}
		rt.path = p
		if er, ok := decoded["error_response"].(map[string]any); ok {
			msg, _ := er["error_message"].(string)
			code := toInt64NoErr(er["error_code"])
			return nil, fmt.Errorf("reflection error %d: %s", code, msg)
		}
		return decoded, nil
	}
	if lastErr == nil {
		lastErr = errors.New("reflection request failed")
	}
	return nil, lastErr
}

func readOneGRPCFrame(r io.Reader) ([]byte, error) {
	hdr := make([]byte, 5)
	if _, err := io.ReadFull(r, hdr); err != nil {
		return nil, err
	}
	flag := hdr[0]
	length := int(hdr[1])<<24 | int(hdr[2])<<16 | int(hdr[3])<<8 | int(hdr[4])
	if length < 0 || length > 64<<20 {
		return nil, fmt.Errorf("invalid gRPC frame length %d", length)
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, err
	}
	if flag&1 != 0 {
		return gunzip(payload)
	}
	return payload, nil
}

func decodeDescriptorResponse(resp map[string]any) ([][]byte, error) {
	fdr, ok := resp["file_descriptor_response"].(map[string]any)
	if !ok {
		return nil, nil
	}
	var out [][]byte
	for _, item := range asAnySlice(fdr["file_descriptor_proto"]) {
		switch x := item.(type) {
		case string:
			b, err := base64.StdEncoding.DecodeString(x)
			if err != nil {
				b = []byte(x)
			}
			out = append(out, b)
		case []byte:
			out = append(out, x)
		}
	}
	return out, nil
}

// FetchReflection fetches service descriptors from a gRPC Server Reflection endpoint.
func FetchReflection(target string, timeoutSeconds int) (*Schema, error) {
	if timeoutSeconds <= 0 {
		timeoutSeconds = 10
	}
	rt, err := newReflectionTransport(target, time.Duration(timeoutSeconds)*time.Second)
	if err != nil {
		return nil, err
	}
	listResp, err := rt.roundTrip(map[string]any{"list_services": ""})
	if err != nil {
		return nil, err
	}
	var services []string
	if lsr, ok := listResp["list_services_response"].(map[string]any); ok {
		for _, item := range asAnySlice(lsr["service"]) {
			if sm, ok := item.(map[string]any); ok {
				if name, _ := sm["name"].(string); name != "" {
					services = append(services, name)
				}
			}
		}
	}
	if len(services) == 0 {
		return nil, errors.New("reflection returned no services")
	}
	ds, err := descriptorSchema()
	if err != nil {
		return nil, err
	}
	fileMsg := ds.Messages["google.protobuf.FileDescriptorProto"]
	rawFiles := map[string][]byte{}
	pendingDeps := map[string]bool{}
	knownNames := map[string]bool{}
	addRaw := func(raws [][]byte) error {
		for _, raw := range raws {
			m, err := DecodeMessage(fileMsg, raw)
			if err != nil {
				return fmt.Errorf("decode reflected FileDescriptorProto: %w", err)
			}
			name, _ := m["name"].(string)
			if name == "" {
				name = fmt.Sprintf("reflected_%d.proto", len(rawFiles))
			}
			if _, exists := rawFiles[name]; exists {
				continue
			}
			rawFiles[name] = raw
			knownNames[name] = true
			for _, d := range asAnySlice(m["dependency"]) {
				if ds, ok := d.(string); ok && ds != "" {
					if _, exists := rawFiles[ds]; !exists {
						pendingDeps[ds] = true
					}
				}
			}
		}
		return nil
	}
	for _, svc := range services {
		resp, err := rt.roundTrip(map[string]any{"file_containing_symbol": svc})
		if err != nil {
			// Some servers only expose file_by_filename; continue and try others.
			continue
		}
		raws, _ := decodeDescriptorResponse(resp)
		if err := addRaw(raws); err != nil {
			return nil, err
		}
	}
	// Fetch dependencies not yet returned, with a bounded loop.
	for i := 0; i < 64 && len(pendingDeps) > 0; i++ {
		var next []string
		for dep := range pendingDeps {
			if _, ok := rawFiles[dep]; ok {
				continue
			}
			next = append(next, dep)
		}
		if len(next) == 0 {
			break
		}
		sortStrings(next)
		pendingDeps = map[string]bool{}
		progressed := false
		for _, dep := range next {
			if _, ok := rawFiles[dep]; ok {
				continue
			}
			resp, err := rt.roundTrip(map[string]any{"file_by_filename": dep})
			if err != nil {
				continue
			}
			raws, _ := decodeDescriptorResponse(resp)
			if len(raws) == 0 {
				continue
			}
			before := len(rawFiles)
			if err := addRaw(raws); err != nil {
				return nil, err
			}
			if len(rawFiles) > before {
				progressed = true
			}
		}
		if !progressed {
			break
		}
	}
	if len(rawFiles) == 0 {
		return nil, errors.New("reflection returned no file descriptors")
	}
	names := make([]string, 0, len(rawFiles))
	for name := range rawFiles {
		names = append(names, name)
	}
	sortStrings(names)
	ordered := make([][]byte, 0, len(names))
	for _, name := range names {
		ordered = append(ordered, rawFiles[name])
	}
	return SchemaFromDescriptorFiles(ordered)
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// BuildReflectionResponse serves one ServerReflectionRequest frame using the schema.
// It is used by testbeds and lightweight embedded gRPC reflection endpoints.
func BuildReflectionResponse(schema *Schema, requestFrame []byte) ([]byte, error) {
	rs, err := reflectionSchema()
	if err != nil {
		return nil, err
	}
	reqFrames, err := SplitFrames(requestFrame)
	if err != nil || len(reqFrames) == 0 {
		return nil, errors.New("invalid reflection request frame")
	}
	reqMsg := rs.Messages["grpc.reflection.v1alpha.ServerReflectionRequest"]
	respMsg := rs.Messages["grpc.reflection.v1alpha.ServerReflectionResponse"]
	req, err := DecodeMessage(reqMsg, reqFrames[0].Payload)
	if err != nil {
		return nil, err
	}
	resp := map[string]any{}
	switch {
	case req["list_services"] != nil:
		seen := map[string]bool{}
		var svcs []string
		for _, m := range schema.Methods {
			if !seen[m.Service] {
				seen[m.Service] = true
				svcs = append(svcs, m.Service)
			}
		}
		sortStrings(svcs)
		list := make([]any, 0, len(svcs))
		for _, svc := range svcs {
			list = append(list, map[string]any{"name": svc})
		}
		resp["list_services_response"] = map[string]any{"service": list}
	case req["file_containing_symbol"] != nil:
		sym, _ := req["file_containing_symbol"].(string)
		file := fileForSymbol(schema, sym)
		if file == nil {
			resp["error_response"] = map[string]any{"error_code": int32(5), "error_message": "symbol not found: " + sym}
		} else {
			raw, err := BuildFileDescriptorProto(schema, file)
			if err != nil {
				return nil, err
			}
			resp["file_descriptor_response"] = map[string]any{"file_descriptor_proto": []any{base64.StdEncoding.EncodeToString(raw)}}
		}
	case req["file_by_filename"] != nil:
		fname, _ := req["file_by_filename"].(string)
		var file *File
		for _, f := range schema.Order {
			if descriptorFileName(f) == fname || filepath.Base(f.Name) == filepath.Base(fname) {
				file = f
				break
			}
		}
		if file == nil {
			resp["error_response"] = map[string]any{"error_code": int32(5), "error_message": "file not found: " + fname}
		} else {
			raw, err := BuildFileDescriptorProto(schema, file)
			if err != nil {
				return nil, err
			}
			resp["file_descriptor_response"] = map[string]any{"file_descriptor_proto": []any{base64.StdEncoding.EncodeToString(raw)}}
		}
	default:
		resp["error_response"] = map[string]any{"error_code": int32(12), "error_message": "unsupported reflection request"}
	}
	payload, err := EncodeMessage(respMsg, resp)
	if err != nil {
		return nil, err
	}
	return JoinFrames([][]byte{payload}), nil
}

func fileForSymbol(schema *Schema, sym string) *File {
	sym = strings.TrimPrefix(strings.TrimSpace(sym), ".")
	if sym == "" {
		return nil
	}
	for _, f := range schema.Order {
		for _, svc := range f.Services {
			if svc.FullName == sym || strings.HasPrefix(svc.FullName, sym+".") {
				return f
			}
		}
		for _, m := range f.Messages {
			if m.FullName == sym || strings.HasPrefix(m.FullName, sym+".") {
				return f
			}
		}
	}
	return nil
}
