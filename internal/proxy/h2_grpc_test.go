package proxy

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/redact"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

func newTestRecorderWithOpts(t *testing.T, upstreamURL string, opts ...RecorderOption) (*storage.Store, *model.Session, *Recorder) {
	t.Helper()
	st, err := storage.Open(filepath.Join(t.TempDir(), "proxy.wt"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	sess, err := st.CreateSession("proxy-test", "proxy")
	if err != nil {
		t.Fatal(err)
	}
	var up *url.URL
	if upstreamURL != "" {
		up, err = url.Parse(upstreamURL)
		if err != nil {
			t.Fatal(err)
		}
	}
	red, err := redact.New("off", nil)
	if err != nil {
		t.Fatal(err)
	}
	rec := NewRecorder(st, sess.ID, up, red, opts...)
	return st, sess, rec
}

func TestProxyReverseHTTPSNegotiatesHTTP2(t *testing.T) {
	up := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"proto":%q,"major":%d}`, r.Proto, r.ProtoMajor)
	}))
	up.EnableHTTP2 = true
	up.StartTLS()
	defer up.Close()

	st, sess, rec := newTestRecorderWithOpts(t, up.URL, WithUpstreamTLSConfig(&tls.Config{InsecureSkipVerify: true}))
	proxy := httptest.NewServer(rec.Handler())
	defer proxy.Close()

	resp, err := http.Get(proxy.URL + "/h2")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), `"major":2`) {
		t.Fatalf("upstream did not negotiate h2: status=%d body=%s", resp.StatusCode, body)
	}
	rec.Close()
	exs, err := st.ListExchanges(sess.ID)
	if err != nil || len(exs) != 1 {
		t.Fatalf("exchanges=%d err=%v", len(exs), err)
	}
	if exs[0].Meta["upstream_proto"] != "HTTP/2.0" {
		t.Fatalf("recorded upstream_proto=%v", exs[0].Meta["upstream_proto"])
	}
}

type bufferedConn struct {
	net.Conn
	r *bufio.Reader
}

func (c *bufferedConn) Read(p []byte) (int, error) { return c.r.Read(p) }

func TestProxyMITMHTTP2(t *testing.T) {
	up := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"proto":%q,"major":%d}`, r.Proto, r.ProtoMajor)
	}))
	up.EnableHTTP2 = true
	up.StartTLS()
	defer up.Close()

	ca, err := InitCA(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	st, sess, rec := newTestRecorderWithOpts(t, "", WithCA(ca), WithUpstreamTLSConfig(&tls.Config{InsecureSkipVerify: true}))
	proxy := httptest.NewServer(rec.Handler())
	defer proxy.Close()
	proxyURL, _ := url.Parse(proxy.URL)
	upURL, _ := url.Parse(up.URL)
	host := upURL.Host
	hostOnly, _, _ := net.SplitHostPort(host)
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(ca.CertPEM) {
		t.Fatal("append CA PEM failed")
	}

	tr := &http2.Transport{
		TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: hostOnly, NextProtos: []string{"h2"}},
		DialTLSContext: func(ctx context.Context, network, addr string, cfg *tls.Config) (net.Conn, error) {
			conn, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", proxyURL.Host)
			if err != nil {
				return nil, err
			}
			if _, err := fmt.Fprintf(conn, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", host, host); err != nil {
				conn.Close()
				return nil, err
			}
			br := bufio.NewReader(conn)
			cresp, err := http.ReadResponse(br, &http.Request{Method: http.MethodConnect})
			if err != nil {
				conn.Close()
				return nil, err
			}
			cresp.Body.Close()
			if cresp.StatusCode != 200 {
				conn.Close()
				return nil, fmt.Errorf("CONNECT status %d", cresp.StatusCode)
			}
			tlsCfg := cfg.Clone()
			tlsCfg.RootCAs = pool
			tlsCfg.ServerName = hostOnly
			tlsCfg.NextProtos = []string{"h2"}
			tc := tls.Client(&bufferedConn{Conn: conn, r: br}, tlsCfg)
			if err := tc.HandshakeContext(ctx); err != nil {
				conn.Close()
				return nil, err
			}
			if tc.ConnectionState().NegotiatedProtocol != "h2" {
				conn.Close()
				return nil, fmt.Errorf("proxy MITM negotiated %q, want h2", tc.ConnectionState().NegotiatedProtocol)
			}
			return tc, nil
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, up.URL+"/echo", strings.NewReader("hello-h2"))
	req.Header.Set("Content-Type", "text/plain")
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), `"major":2`) {
		t.Fatalf("MITM upstream did not negotiate h2: status=%d body=%s", resp.StatusCode, body)
	}
	tr.CloseIdleConnections()
	rec.Close()
	exs, err := st.ListExchanges(sess.ID)
	if err != nil || len(exs) != 1 {
		t.Fatalf("exchanges=%d err=%v", len(exs), err)
	}
	ex := exs[0]
	if ex.Scheme != "https" || ex.Meta["client_proto"] != "HTTP/2.0" || ex.Meta["upstream_proto"] != "HTTP/2.0" {
		t.Fatalf("recorded ex scheme=%s meta=%v", ex.Scheme, ex.Meta)
	}
}

func grpcFrame(payload []byte) []byte {
	out := make([]byte, 5+len(payload))
	out[0] = 0
	binary.BigEndian.PutUint32(out[1:5], uint32(len(payload)))
	copy(out[5:], payload)
	return out
}

func readGRPCFrame(r io.Reader) ([]byte, error) {
	hdr := make([]byte, 5)
	if _, err := io.ReadFull(r, hdr); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(hdr[1:5])
	payload := make([]byte, n)
	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, err
	}
	return payload, nil
}

func TestProxyGRPCBidirectionalStreaming(t *testing.T) {
	upstream := h2c.NewHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/grpc")
		w.Header().Set("Trailer", "Grpc-Status, Grpc-Message")
		w.WriteHeader(http.StatusOK)
		fl, _ := w.(http.Flusher)
		if fl != nil {
			fl.Flush()
		}
		for {
			payload, err := readGRPCFrame(r.Body)
			if err != nil {
				break
			}
			reply := grpcFrame(append([]byte("echo:"), payload...))
			if _, werr := w.Write(reply); werr != nil {
				break
			}
			if fl != nil {
				fl.Flush()
			}
		}
		w.Header().Set("Grpc-Status", "0")
	}), &http2.Server{})
	up := httptest.NewServer(upstream)
	defer up.Close()

	st, sess, rec := newTestRecorderWithOpts(t, "h2c://"+strings.TrimPrefix(up.URL, "http://"))
	proxy := httptest.NewServer(rec.Handler())
	defer proxy.Close()

	tr := &http2.Transport{
		AllowHTTP: true,
		DialTLSContext: func(ctx context.Context, network, addr string, cfg *tls.Config) (net.Conn, error) {
			return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", addr)
		},
	}
	defer tr.CloseIdleConnections()
	pr, pw := io.Pipe()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, proxy.URL+"/grpc.test.Echo/Bidi", pr)
	req.Header.Set("Content-Type", "application/grpc")
	req.Header.Set("Te", "trailers")
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/grpc") {
		t.Fatalf("unexpected response status=%d ct=%s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	if _, err := pw.Write(grpcFrame([]byte("one"))); err != nil {
		t.Fatal(err)
	}
	p1, err := readGRPCFrame(resp.Body)
	if err != nil || string(p1) != "echo:one" {
		t.Fatalf("first reply=%q err=%v", p1, err)
	}
	if _, err := pw.Write(grpcFrame([]byte("two"))); err != nil {
		t.Fatal(err)
	}
	p2, err := readGRPCFrame(resp.Body)
	if err != nil || string(p2) != "echo:two" {
		t.Fatalf("second reply=%q err=%v", p2, err)
	}
	_ = pw.Close()
	rest, _ := io.ReadAll(resp.Body)
	if len(rest) != 0 {
		t.Fatalf("unexpected trailing body %d bytes", len(rest))
	}
	if got := resp.Trailer.Get("Grpc-Status"); got != "0" {
		t.Fatalf("grpc-status trailer=%q", got)
	}
	rec.Close()

	exs, err := st.ListExchanges(sess.ID)
	if err != nil || len(exs) != 1 {
		t.Fatalf("exchanges=%d err=%v", len(exs), err)
	}
	ex := exs[0]
	if ex.Protocol != model.ProtoGRPC {
		t.Fatalf("protocol=%s", ex.Protocol)
	}
	if ex.Meta["grpc_status"] != "0" {
		t.Fatalf("meta grpc_status=%v", ex.Meta["grpc_status"])
	}
	frames, err := st.GetFrames(ex.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) < 4 {
		t.Fatalf("expected 4 grpc frames (2 c2s + 2 s2c), got %d", len(frames))
	}
	var got []string
	for _, f := range frames {
		if f.Kind != model.FrameGRPC {
			continue
		}
		blob, _ := st.GetBlob(f.DataHash)
		payload, _ := readGRPCFrame(bytes.NewReader(blob))
		got = append(got, f.Direction+":"+string(payload))
	}
	want := []string{"c2s:one", "s2c:echo:one", "c2s:two", "s2c:echo:two"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("frame order/content mismatch: got %v want %v", got, want)
	}
	for i := 1; i < len(frames); i++ {
		if frames[i].OffsetUs < frames[i-1].OffsetUs {
			t.Fatalf("frame offsets not monotonic: %+v", frames)
		}
	}
}
