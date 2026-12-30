package grpcproto

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

const approvalProto = `syntax = "proto3";
package approval;

enum Decision {
  DECISION_UNSPECIFIED = 0;
  PENDING = 1;
  APPROVED = 2;
  REJECTED = 3;
}

message Approval {
  string id = 1;
  Decision decision = 2;
  double amount = 3;
  string updated_at = 4;
  string trace_id = 5;
  bytes attachment = 6;
  repeated string tags = 7;
  map<string, string> labels = 8;
  Address address = 9;
  repeated Item items = 10;
  message Address {
    string city = 1;
    string zip = 2;
  }
  message Item {
    string sku = 1;
    int32 qty = 2;
    sint64 adjustment = 3;
  }
}

message GetApprovalRequest { string id = 1; }
message CreateApprovalRequest { string id = 1; string action = 2; string note = 3; }

service ApprovalService {
  rpc GetApproval(GetApprovalRequest) returns (Approval);
  rpc CreateApproval(CreateApprovalRequest) returns (Approval);
  rpc WatchApprovals(GetApprovalRequest) returns (stream Approval);
}
`

func mustSchema(t *testing.T, src string) *Schema {
	t.Helper()
	f, err := ParseString("approval.proto", src)
	if err != nil {
		t.Fatalf("parse proto: %v", err)
	}
	s := NewSchema()
	s.addFile(f)
	if err := s.Resolve(); err != nil {
		t.Fatalf("resolve proto: %v", err)
	}
	return s
}

func TestParseResolveAndWireRoundTrip(t *testing.T) {
	s := mustSchema(t, approvalProto)
	if len(s.Methods) != 3 {
		t.Fatalf("expected 3 methods, got %d", len(s.Methods))
	}
	m := s.MethodForPath("/approval.ApprovalService/GetApproval")
	if m == nil || m.Input == nil || m.Output == nil {
		t.Fatalf("method resolution failed: %+v", m)
	}
	if m.Output.FullName != "approval.Approval" {
		t.Fatalf("unexpected output message: %s", m.Output.FullName)
	}
	approval := m.Output
	if approval.ByName["decision"] == nil || approval.ByName["decision"].Enum == nil {
		t.Fatalf("enum field unresolved: %+v", approval.ByName["decision"])
	}
	if approval.ByName["address"].Message == nil || approval.ByName["address"].Message.FullName != "approval.Approval.Address" {
		t.Fatalf("nested message unresolved: %+v", approval.ByName["address"])
	}
	if approval.ByName["labels"] == nil || !approval.ByName["labels"].Map || approval.ByName["labels"].MapValue != "string" {
		t.Fatalf("map field unresolved: %+v", approval.ByName["labels"])
	}
	if approval.ByName["items"].Message == nil || approval.ByName["items"].Message.FullName != "approval.Approval.Item" {
		t.Fatalf("repeated nested message unresolved: %+v", approval.ByName["items"])
	}

	input := map[string]any{
		"id": "apr_1001", "decision": "APPROVED", "amount": 129.5,
		"updated_at": "2026-12-30T10:00:00Z", "trace_id": "trace-1",
		"attachment": base64.StdEncoding.EncodeToString([]byte("hello")),
		"tags":       []any{"priority", "finance"},
		"labels":     map[string]any{"region": "cn-east", "owner": "alice"},
		"address":    map[string]any{"city": "Shanghai", "zip": "200000"},
		"items": []any{
			map[string]any{"sku": "sku-1", "qty": int64(2), "adjustment": int64(-7)},
			map[string]any{"sku": "sku-2", "qty": int64(1), "adjustment": int64(12)},
		},
	}
	wire, err := EncodeMessage(approval, input)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	decoded, err := DecodeMessage(approval, wire)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	jb, _ := json.Marshal(decoded)
	var got map[string]any
	if err := json.Unmarshal(jb, &got); err != nil {
		t.Fatalf("json roundtrip: %v", err)
	}
	if got["id"] != "apr_1001" || got["decision"] != "APPROVED" || got["amount"] != 129.5 {
		t.Fatalf("unexpected decoded scalars: %v", got)
	}
	if got["trace_id"] != "trace-1" || got["attachment"] != base64.StdEncoding.EncodeToString([]byte("hello")) {
		t.Fatalf("unexpected decoded strings/bytes: %v", got)
	}
	tags, _ := got["tags"].([]any)
	if len(tags) != 2 || tags[0] != "priority" {
		t.Fatalf("unexpected tags: %v", got["tags"])
	}
	labels, _ := got["labels"].(map[string]any)
	if labels["region"] != "cn-east" || labels["owner"] != "alice" {
		t.Fatalf("unexpected labels: %v", got["labels"])
	}
	addr, _ := got["address"].(map[string]any)
	if addr["city"] != "Shanghai" || addr["zip"] != "200000" {
		t.Fatalf("unexpected address: %v", got["address"])
	}
	items, _ := got["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("unexpected items: %v", got["items"])
	}
	item0, _ := items[0].(map[string]any)
	if item0["sku"] != "sku-1" || item0["qty"] != float64(2) || item0["adjustment"] != float64(-7) {
		t.Fatalf("unexpected item0: %v", item0)
	}
}

func TestGRPCFramesAndDecodeBody(t *testing.T) {
	s := mustSchema(t, approvalProto)
	m := s.MethodForPath("approval.ApprovalService/GetApproval")
	msg1, _ := EncodeMessage(m.Output, map[string]any{"id": "apr_1001", "decision": "PENDING", "amount": 12.5, "trace_id": "trace-a"})
	msg2, _ := EncodeMessage(m.Output, map[string]any{"id": "apr_1001", "decision": "APPROVED", "amount": 12.5, "trace_id": "trace-b"})
	body := JoinFrames([][]byte{msg1, msg2})
	val, frames, err := DecodeBody(s, "/approval.ApprovalService/GetApproval", "response", body)
	if err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(frames) != 2 {
		t.Fatalf("expected 2 frames, got %d", len(frames))
	}
	arr, ok := val.([]any)
	if !ok || len(arr) != 2 {
		t.Fatalf("expected multi-message array, got %T %v", val, val)
	}
	second, _ := arr[1].(map[string]any)
	if second["decision"] != "APPROVED" {
		t.Fatalf("unexpected second message: %v", second)
	}
	singleBody := JoinFrames([][]byte{msg1})
	valSingle, _, err := DecodeBody(s, "/approval.ApprovalService/GetApproval", "response", singleBody)
	if err != nil {
		t.Fatalf("decode single: %v", err)
	}
	if obj, ok := valSingle.(map[string]any); !ok || obj["id"] != "apr_1001" {
		t.Fatalf("expected single object, got %T %v", valSingle, valSingle)
	}
	// Truncated frame should report an error but still expose any complete frames.
	truncated := append(append([]byte{}, body[:len(body)-3]...), 0x01)
	if _, frames, err := DecodeBody(s, "/approval.ApprovalService/GetApproval", "response", truncated); err == nil || len(frames) != 1 {
		t.Fatalf("expected truncation error with one complete frame, frames=%d err=%v", len(frames), err)
	}
	// EncodeBody roundtrip.
	encoded, err := EncodeBody(s, "/approval.ApprovalService/GetApproval", "response", []any{
		map[string]any{"id": "apr_1001", "decision": "REJECTED", "amount": 5.5},
		map[string]any{"id": "apr_1002", "decision": "PENDING", "amount": 6.5},
	})
	if err != nil {
		t.Fatalf("encode body: %v", err)
	}
	val2, _, err := DecodeBody(s, "/approval.ApprovalService/GetApproval", "response", encoded)
	if err != nil || len(val2.([]any)) != 2 {
		t.Fatalf("encoded body decode: %v %v", err, val2)
	}
}

func TestDescriptorSetRoundTripAndReflection(t *testing.T) {
	s := mustSchema(t, approvalProto)
	dsBytes, err := BuildDescriptorSet(s)
	if err != nil {
		t.Fatalf("build descriptor set: %v", err)
	}
	parsed, err := SchemaFromDescriptorSet(dsBytes)
	if err != nil {
		t.Fatalf("parse descriptor set: %v", err)
	}
	m := parsed.MethodForPath("/approval.ApprovalService/GetApproval")
	if m == nil || m.Output == nil {
		t.Fatalf("descriptor method missing: %+v", m)
	}
	labels := m.Output.ByName["labels"]
	if labels == nil || !labels.Map || labels.MapValue != "string" {
		t.Fatalf("descriptor map field lost: %+v", labels)
	}
	wire, err := EncodeMessage(m.Output, map[string]any{"id": "apr_9", "decision": "APPROVED", "labels": map[string]any{"k": "v"}, "address": map[string]any{"city": "Beijing"}})
	if err != nil {
		t.Fatalf("encode with descriptor schema: %v", err)
	}
	dec, err := DecodeMessage(m.Output, wire)
	if err != nil {
		t.Fatalf("decode with descriptor schema: %v", err)
	}
	if dec["decision"] != "APPROVED" || dec["address"].(map[string]any)["city"] != "Beijing" {
		t.Fatalf("unexpected descriptor decode: %v", dec)
	}

	// Fake h2c reflection server serving the FileDescriptorProto bytes.
	fileDescBytes, err := BuildFileDescriptorProto(s, s.Order[0])
	if err != nil {
		t.Fatalf("build file descriptor: %v", err)
	}
	rs, err := reflectionSchema()
	if err != nil {
		t.Fatal(err)
	}
	reqMsg := rs.Messages["grpc.reflection.v1alpha.ServerReflectionRequest"]
	respMsg := rs.Messages["grpc.reflection.v1alpha.ServerReflectionResponse"]
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		frames, err := SplitFrames(body)
		if err != nil || len(frames) == 0 {
			http.Error(w, "bad frame", 400)
			return
		}
		req, err := DecodeMessage(reqMsg, frames[0].Payload)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		var resp map[string]any
		if _, ok := req["list_services"]; ok {
			resp = map[string]any{"list_services_response": map[string]any{"service": []any{map[string]any{"name": "approval.ApprovalService"}}}}
		} else if _, ok := req["file_containing_symbol"]; ok {
			resp = map[string]any{"file_descriptor_response": map[string]any{"file_descriptor_proto": []any{base64.StdEncoding.EncodeToString(fileDescBytes)}}}
		} else {
			resp = map[string]any{"error_response": map[string]any{"error_code": int32(5), "error_message": "not found"}}
		}
		payload, _ := EncodeMessage(respMsg, resp)
		w.Header().Set("Content-Type", "application/grpc")
		w.Header().Set("Trailer", "Grpc-Status")
		w.WriteHeader(200)
		_, _ = w.Write(JoinFrames([][]byte{payload}))
		w.Header().Set("Grpc-Status", "0")
	})
	srv := httptest.NewServer(h2c.NewHandler(handler, &http2.Server{}))
	defer srv.Close()
	ref, err := FetchReflection(srv.URL, 5)
	if err != nil {
		t.Fatalf("reflection fetch: %v", err)
	}
	rm := ref.MethodForPath("/approval.ApprovalService/CreateApproval")
	if rm == nil || rm.Input == nil || rm.Output == nil {
		t.Fatalf("reflected method missing: %+v methods=%v msgs=%v", rm, ref.Methods, len(ref.Messages))
	}
	if !strings.Contains(rm.Input.FullName, "CreateApprovalRequest") {
		t.Fatalf("unexpected reflected input: %s", rm.Input.FullName)
	}
}
