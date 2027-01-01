package proxy

import (
	"testing"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

func TestMarkWSHeartbeats(t *testing.T) {
	frames := []capturedFrame{
		{Direction: model.DirC2S, Kind: model.FramePing, Payload: []byte("hb")},
		{Direction: model.DirS2C, Kind: model.FramePong, Payload: []byte("hb")},
		{Direction: model.DirS2C, Kind: model.FrameText, Payload: []byte(`{"type":"ping"}`)},
		{Direction: model.DirS2C, Kind: model.FrameText, Payload: []byte(`{"type":"ping"}`)},
		{Direction: model.DirS2C, Kind: model.FrameText, Payload: []byte(`{"type":"ping"}`)},
		{Direction: model.DirS2C, Kind: model.FrameText, Payload: []byte(`{"type":"data","n":1}`)},
		{Direction: model.DirS2C, Kind: model.FrameBinary, Payload: []byte("small-bin")},
		{Direction: model.DirS2C, Kind: model.FrameBinary, Payload: []byte("small-bin")},
		{Direction: model.DirS2C, Kind: model.FrameBinary, Payload: []byte("small-bin")},
	}
	n := markWSHeartbeats(frames)
	if n != 8 {
		t.Fatalf("marked=%d want 8", n)
	}
	for i := 0; i < 5; i++ {
		if hb, _ := frames[i].Meta["heartbeat"].(bool); !hb {
			t.Fatalf("frame %d not marked heartbeat: %+v", i, frames[i].Meta)
		}
	}
	if hb, _ := frames[5].Meta["heartbeat"].(bool); hb {
		t.Fatalf("unique data frame wrongly marked heartbeat")
	}
	if frames[0].Meta["heartbeat_kind"] != "ping" || frames[1].Meta["heartbeat_kind"] != "pong" || frames[2].Meta["heartbeat_kind"] != "duplicate_small" {
		t.Fatalf("heartbeat kinds mismatch: %+v %+v %+v", frames[0].Meta, frames[1].Meta, frames[2].Meta)
	}
}
