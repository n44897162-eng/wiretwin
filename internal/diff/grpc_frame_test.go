package diff

import (
	"strings"
	"testing"

	"github.com/n44897162-eng/wiretwin/internal/grpcproto"
	"github.com/n44897162-eng/wiretwin/internal/model"
)

const testApprovalProto = `syntax = "proto3";
package approval;
enum Decision { DECISION_UNSPECIFIED = 0; PENDING = 1; APPROVED = 2; REJECTED = 3; }
message Approval { string id = 1; Decision decision = 2; double amount = 3; }
service ApprovalService { rpc Chat(stream Approval) returns (stream Approval); }
`

func TestCompareGRPCFramesSemanticAndCountChange(t *testing.T) {
	schema, err := grpcproto.ParseSchema("approval.proto", testApprovalProto)
	if err != nil {
		t.Fatal(err)
	}
	path := "/approval.ApprovalService/Chat"
	body := func(msgs []map[string]any) []byte {
		arr := make([]any, len(msgs))
		for i, m := range msgs {
			arr[i] = m
		}
		raw, err := grpcproto.EncodeBody(schema, path, "response", arr)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	a := body([]map[string]any{{"id": "a1", "decision": 1, "amount": 12.5}, {"id": "a2", "decision": 1, "amount": 12.5}})
	b := body([]map[string]any{{"id": "a1", "decision": 2, "amount": 13.5}, {"id": "a2", "decision": 1, "amount": 12.5}})
	ex := &model.Exchange{ID: 1, Seq: 1, Method: "POST", Path: path, Protocol: model.ProtoGRPC}
	run := &httpRun{ex: ex, tmpl: path, reqBody: body([]map[string]any{{"id": "a1"}})}
	comp := Comparison{}
	ctx := findingContext{ex: ex, template: path}
	findings, handled := compareGRPCFrames(run, httpSideResult{Status: 200, Body: a}, httpSideResult{Status: 200, Body: b}, newSideMapper(), newSideMapper(), nil, Options{ProtoSchema: schema, Epsilon: 1e-9}, ctx, &comp)
	if !handled {
		t.Fatal("multi-frame gRPC should be handled by frame-level comparison")
	}
	var gotDecision, gotAmount bool
	for _, f := range findings {
		if strings.HasPrefix(f.Path, "$.grpc.frames[0]") && strings.HasSuffix(f.Path, ".decision") && f.A != nil && f.B != nil {
			gotDecision = true
		}
		if strings.HasPrefix(f.Path, "$.grpc.frames[0]") && strings.HasSuffix(f.Path, ".amount") {
			gotAmount = true
		}
	}
	if !gotDecision || !gotAmount {
		t.Fatalf("missing frame semantic findings: %+v", findings)
	}
	// Frame count mismatch should emit a schema break.
	comp2 := Comparison{}
	findings2, handled := compareGRPCFrames(run, httpSideResult{Status: 200, Body: a}, httpSideResult{Status: 200, Body: body([]map[string]any{{"id": "a1"}})}, newSideMapper(), newSideMapper(), nil, Options{ProtoSchema: schema, Epsilon: 1e-9}, ctx, &comp2)
	if !handled {
		t.Fatal("frame count change should be handled")
	}
	foundCount := false
	for _, f := range findings2 {
		if f.Category == CatSchemaBreak && f.Path == "$.grpc.frames" {
			foundCount = true
		}
	}
	if !foundCount {
		t.Fatalf("expected frame count schema break, got %+v", findings2)
	}
	if !comp.HasStream {
		t.Fatal("comparison metadata mismatch")
	}
	// Without schema, binary frame diff still compares each frame.
	comp3 := Comparison{}
	f3, handled3 := compareGRPCFrames(run, httpSideResult{Status: 200, Body: a}, httpSideResult{Status: 200, Body: b}, newSideMapper(), newSideMapper(), nil, Options{Epsilon: 1e-9}, ctx, &comp3)
	if !handled3 || len(f3) == 0 || f3[0].Category != CatBinary || !strings.HasPrefix(f3[0].Path, "$.grpc.frames[") {
		t.Fatalf("expected binary frame diff, got %+v", f3)
	}
}
