package diff

import (
	"testing"

	"github.com/gorilla/websocket"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

func TestFilterWSHeartbeats(t *testing.T) {
	msgs := []wsMessage{
		{Type: websocket.TextMessage, Payload: []byte(`{"type":"ping"}`)},
		{Type: websocket.TextMessage, Payload: []byte(`{"type":"ping"}`)},
		{Type: websocket.TextMessage, Payload: []byte(`{"type":"ping"}`)},
		{Type: websocket.TextMessage, Payload: []byte(`{"type":"data"}`)},
	}
	out := filterWSHeartbeats(msgs)
	if len(out) != 1 || string(out[0].Payload) != `{"type":"data"}` {
		t.Fatalf("filtered messages=%+v", out)
	}
	f := &model.Frame{Meta: map[string]any{"heartbeat": true}}
	if !wsFrameIsHeartbeat(f) || !wsFrameIsHeartbeat(&model.Frame{Kind: model.FramePing}) || wsFrameIsHeartbeat(&model.Frame{Kind: model.FrameText}) {
		t.Fatal("wsFrameIsHeartbeat classification mismatch")
	}
}
