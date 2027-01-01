package replay

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/chaos"
	"github.com/n44897162-eng/wiretwin/internal/model"
)

func TestNormalizeMocksRejectsInvalidHeaders(t *testing.T) {
	valid, err := NormalizeMocks([]model.MockRule{{Method: "get", Path: "/ok", Headers: map[string]string{"X-Test": "1"}}})
	if err != nil {
		t.Fatalf("valid mock rejected: %v", err)
	}
	if valid[0].Method != "GET" || valid[0].Status != 200 || valid[0].ID == "" {
		t.Fatalf("unexpected normalized mock: %+v", valid[0])
	}
	for _, headers := range []map[string]string{
		{"Bad Name": "x"},
		{"X-Test": "a\r\nb"},
		{"X-Test": "a\nb"},
		{"X-Test": "a\x00b"},
	} {
		if _, err := NormalizeMocks([]model.MockRule{{Method: "GET", Path: "/bad", Headers: headers}}); err == nil {
			t.Fatalf("headers %+v should be rejected", headers)
		}
	}
}

func TestGraphQLUnknownOperationReturns404(t *testing.T) {
	f := newReplayFixture(t)
	f.add(t, http.MethodPost, "/graphql", 200,
		`{"query":"query Known { hello }"}`,
		`{"data":{"hello":"world"}}`, "application/json", model.ProtoHTTP, nil)
	srv, err := NewServer(f.store, f.session.ID, chaos.DefaultConfig(42), false)
	if err != nil {
		t.Fatal(err)
	}
	post := func(query string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(query))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		srv.Handler().ServeHTTP(w, req)
		return w
	}
	known := post(`{"query":"query Known { hello }"}`)
	if known.Code != http.StatusOK {
		t.Fatalf("known operation status=%d body=%s", known.Code, known.Body.String())
	}
	unknown := post(`{"query":"query Unknown { nope }"}`)
	if unknown.Code != http.StatusNotFound {
		t.Fatalf("unknown operation status=%d want 404 body=%s", unknown.Code, unknown.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(unknown.Body.Bytes(), &body); err != nil || body["error"] != "no_graphql_operation" {
		t.Fatalf("unknown operation body=%s err=%v", unknown.Body.String(), err)
	}
}

func TestWSRoutesPreferStaticSegments(t *testing.T) {
	f := newReplayFixture(t)
	mk := func(path string) *model.Exchange {
		payload := []byte(`{"type":"hello"}`)
		h, err := f.store.PutBlobBytes(payload)
		if err != nil {
			t.Fatal(err)
		}
		frames := []model.Frame{{
			Direction: model.DirS2C, Kind: model.FrameText, OffsetUs: 100, DataHash: h,
			DataSize: len(payload), Text: string(payload), Meta: map[string]any{"opcode": float64(1)},
		}}
		return f.add(t, http.MethodGet, path, 101, "", "", "", model.ProtoWS, frames)
	}
	exVar := mk("/ws/room1")
	exStatic := mk("/ws/general")
	if err := f.store.SaveAnalysis(&model.Analysis{
		SessionID: f.session.ID,
		Endpoints: []model.EndpointInfo{
			{Key: "WS /ws/{room}", Method: http.MethodGet, Template: "/ws/{room}", Protocol: model.ProtoWS, Count: 1, ExchangeIDs: []int64{exVar.ID}},
			{Key: "WS /ws/general", Method: http.MethodGet, Template: "/ws/general", Protocol: model.ProtoWS, Count: 1, ExchangeIDs: []int64{exStatic.ID}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	srv, err := NewServer(f.store, f.session.ID, chaos.DefaultConfig(42), false)
	if err != nil {
		t.Fatal(err)
	}
	rt, _ := srv.Engine().matchWS("/ws/general")
	if rt == nil || rt.template != "/ws/general" {
		t.Fatalf("static WS route not preferred: %+v", rt)
	}
	rt, _ = srv.Engine().matchWS("/ws/other")
	if rt == nil || rt.template != "/ws/{room}" {
		t.Fatalf("variable WS route mismatch: %+v", rt)
	}
}

func TestTelemetrySecondBucketsAndStatusNormalization(t *testing.T) {
	tel := NewTelemetry()
	nowSec := time.Now().Unix()
	tel.Record(RequestLog{Time: (nowSec - 2) * 1000, Status: 200})
	tel.Record(RequestLog{Time: (nowSec - 1) * 1000, Status: 503})
	snap := tel.Snapshot()
	if snap.Total != 2 || snap.Status2xx != 1 || snap.Status5xx != 1 {
		t.Fatalf("unexpected telemetry totals: %+v", snap)
	}
	if len(snap.RPSeries) != 30 {
		t.Fatalf("rps series length=%d want 30", len(snap.RPSeries))
	}
	points := map[int64]float64{}
	for _, p := range snap.RPSeries {
		points[p.T/1000] = p.RPS
	}
	if points[nowSec-2] != 1 || points[nowSec-1] != 1 {
		t.Fatalf("per-second buckets wrong: %v (now=%d)", points, nowSec)
	}
	if normalizeStatus(0, http.StatusOK) != http.StatusOK || normalizeStatus(700, http.StatusBadGateway) != http.StatusBadGateway || normalizeStatus(201, http.StatusOK) != 201 {
		t.Fatal("normalizeStatus fallback mismatch")
	}
	resp := jsonResponse(999, map[string]any{"ok": true}, nil)
	if resp.Status != http.StatusBadGateway {
		t.Fatalf("jsonResponse invalid status=%d want 502", resp.Status)
	}
}
