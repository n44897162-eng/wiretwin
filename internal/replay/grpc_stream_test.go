package replay

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"github.com/n44897162-eng/wiretwin/internal/chaos"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

func testGRPCFrame(payload string) []byte {
	b := make([]byte, 5+len(payload))
	binary.BigEndian.PutUint32(b[1:5], uint32(len(payload)))
	copy(b[5:], payload)
	return b
}

func TestReplayGRPCBidirectionalFramesInOrder(t *testing.T) {
	st, err := storage.Open(filepath.Join(t.TempDir(), "grpc-replay.wt"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	sess, err := st.CreateSession("grpc-bidi", "test")
	if err != nil {
		t.Fatal(err)
	}
	path := "/approval.ApprovalService/Chat"
	s2c := [][]byte{testGRPCFrame("reply-1"), testGRPCFrame("reply-2"), testGRPCFrame("reply-3")}
	respBody := bytes.Join(s2c, nil)
	reqHash, _ := st.PutBlobBytes(testGRPCFrame("req-1"))
	respHash, _ := st.PutBlobBytes(respBody)
	frames := []model.Frame{
		{Direction: model.DirC2S, Kind: model.FrameGRPC, OffsetUs: 0, DataHash: reqHash, DataSize: 10},
	}
	offsets := []int64{0, 20000, 40000}
	for i, b := range s2c {
		h, _ := st.PutBlobBytes(b)
		frames = append(frames, model.Frame{Direction: model.DirS2C, Kind: model.FrameGRPC, OffsetUs: offsets[i], DataHash: h, DataSize: len(b)})
	}
	ex := &model.Exchange{
		SessionID: sess.ID, Method: "POST", Scheme: "http", Host: "127.0.0.1", Path: path, URL: "http://127.0.0.1" + path,
		Protocol: model.ProtoGRPC, Status: 200,
		RequestHeaders:  model.Headers{"Content-Type": {"application/grpc"}},
		ResponseHeaders: model.Headers{"Content-Type": {"application/grpc"}},
		Trailers:        model.Headers{"Grpc-Status": {"0"}},
		RequestBodyHash: reqHash, RequestBodySize: 10, RequestContentType: "application/grpc",
		ResponseBodyHash: respHash, ResponseBodySize: int64(len(respBody)), ResponseContentType: "application/grpc",
		StartedAtNs: time.Now().UnixNano(), DurationNs: 50000000, TTFTNs: 1000000, Frames: frames,
	}
	if err := st.CreateExchange(ex); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveAnalysis(&model.Analysis{
		SessionID: sess.ID, GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Endpoints: []model.EndpointInfo{{Key: "POST " + path, Method: "POST", Template: path, Protocol: model.ProtoGRPC, Count: 1, ExchangeIDs: []int64{ex.ID}, StatusCodes: []int{200}}},
	}); err != nil {
		t.Fatal(err)
	}
	srv, err := NewServerWithOptions(st, sess.ID, chaos.Config{Enabled: false}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	h := h2c.NewHandler(srv.Handler(), &http2.Server{})
	ts := httptest.NewServer(h)
	defer ts.Close()

	tr := &http2.Transport{
		AllowHTTP: true,
		DialTLSContext: func(ctx context.Context, network, addr string, cfg *tls.Config) (net.Conn, error) {
			return (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, "tcp", addr)
		},
	}
	defer tr.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	reqBody := append(testGRPCFrame("req-1"), testGRPCFrame("req-2")...)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, ts.URL+path, bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/grpc")
	req.Header.Set("Te", "trailers")
	start := time.Now()
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	elapsed := time.Since(start)
	if resp.StatusCode != 200 || !bytes.Equal(body, respBody) {
		t.Fatalf("replay gRPC body mismatch status=%d len=%d want=%d", resp.StatusCode, len(body), len(respBody))
	}
	if resp.Trailer.Get("Grpc-Status") != "0" {
		t.Fatalf("grpc-status trailer=%q", resp.Trailer.Get("Grpc-Status"))
	}
	if elapsed < 25*time.Millisecond {
		t.Fatalf("expected timed frame replay >=25ms, got %v", elapsed)
	}
}
