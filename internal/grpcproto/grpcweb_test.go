package grpcproto

import (
	"encoding/base64"
	"testing"
)

func TestGRPCWebBinaryAndTextWithTrailers(t *testing.T) {
	protoSrc := `
syntax = "proto3";
package demo;
message PingReq { string name = 1; }
message PingResp { string reply = 1; int32 code = 2; }
service Echo {
  rpc Ping (PingReq) returns (PingResp);
}
`
	schema := mustSchema(t, protoSrc)
	m := schema.MethodForPath("/demo.Echo/Ping")
	if m == nil {
		t.Fatal("method not found")
	}
	wireMsg, err := EncodeMessage(m.Output, map[string]any{"reply": "pong", "code": 42})
	if err != nil {
		t.Fatal(err)
	}

	// 1. Binary gRPC-Web with data frame + trailer frame (flag 0x80).
	binBody := EncodeGRPCWebBinary([][]byte{wireMsg}, map[string]string{"grpc-status": "0", "grpc-message": "OK"})
	val, frames, err := DecodeBody(schema, "/demo.Echo/Ping", "response", binBody)
	if err != nil {
		t.Fatalf("DecodeBody binary grpc-web failed: %v", err)
	}
	if len(frames) != 2 || frames[0].Trailer || !frames[1].Trailer || frames[1].Trailers["grpc-status"] != "0" {
		t.Fatalf("unexpected binary grpc-web frames: %+v", frames)
	}
	mv, ok := val.(map[string]any)
	if !ok || mv["reply"] != "pong" {
		t.Fatalf("unexpected decoded message: %#v", val)
	}

	// 2. Concatenated base64 gRPC-Web text (two separately padded chunks: data + trailer).
	dataChunk := base64.StdEncoding.EncodeToString(JoinFrames([][]byte{wireMsg}))
	trailerRaw := EncodeGRPCWebBinary(nil, map[string]string{"grpc-status": "0"})
	trailerChunk := base64.StdEncoding.EncodeToString(trailerRaw)
	textBody := []byte(dataChunk + trailerChunk)
	val2, frames2, err := DecodeBody(schema, "/demo.Echo/Ping", "response", textBody)
	if err != nil {
		t.Fatalf("DecodeBody grpc-web-text failed: %v", err)
	}
	if len(frames2) != 2 || !frames2[1].Trailer || frames2[1].Trailers["grpc-status"] != "0" {
		t.Fatalf("unexpected text grpc-web frames: %+v", frames2)
	}
	mv2, ok := val2.(map[string]any)
	if !ok || mv2["reply"] != "pong" {
		t.Fatalf("unexpected text decoded message: %#v", val2)
	}
	if !IsGRPCWeb("application/grpc-web+proto") || !IsGRPCWebText("application/grpc-web-text; charset=utf-8") {
		t.Fatal("content-type detection failed")
	}
}
