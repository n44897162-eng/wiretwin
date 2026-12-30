package proxy

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRecorderExchangeAndSizeLimits(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"payload":"0123456789012345678901234567890123456789"}`)
	}))
	defer upstream.Close()

	_, _, rec := newTestRecorderWithOpts(t, upstream.URL, WithLimits(0, 2))
	proxy := httptest.NewServer(rec.Handler())
	defer proxy.Close()
	for i := 0; i < 3; i++ {
		resp, err := http.Get(proxy.URL + "/limit")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if i < 2 && resp.StatusCode != 200 {
			t.Fatalf("request %d status=%d", i, resp.StatusCode)
		}
		if i == 2 {
			if resp.StatusCode != http.StatusInsufficientStorage {
				t.Fatalf("third request status=%d want 507", resp.StatusCode)
			}
			if resp.Header.Get("X-Wiretwin-Limit") != "reached" {
				t.Fatalf("missing limit header: %v", resp.Header)
			}
		}
	}
	rec.Close()
	st := rec.Stats()
	if st["recorded"] != int64(2) || st["limit_hits"] != int64(1) {
		t.Fatalf("unexpected stats: %+v", st)
	}

	_, _, rec2 := newTestRecorderWithOpts(t, upstream.URL, WithLimits(20, 0))
	proxy2 := httptest.NewServer(rec2.Handler())
	defer proxy2.Close()
	resp, err := http.Get(proxy2.URL + "/big")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if rec2.Stats()["stored_bytes"].(int64) >= 20 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	resp, err = http.Get(proxy2.URL + "/big")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusInsufficientStorage {
		t.Fatalf("size-limited request status=%d want 507 (stats=%+v)", resp.StatusCode, rec2.Stats())
	}
	rec2.Close()
}

func TestParseByteSize(t *testing.T) {
	cases := map[string]int64{"": 0, "10": 10, "1KB": 1000, "1KiB": 1024, "500MB": 500_000_000, "2GB": 2_000_000_000, "1.5KiB": 1536}
	for in, want := range cases {
		got, err := ParseByteSize(in)
		if err != nil || got != want {
			t.Fatalf("ParseByteSize(%q)=%d,%v want %d", in, got, err, want)
		}
	}
	if _, err := ParseByteSize("abc"); err == nil {
		t.Fatal("expected error for invalid size")
	}
}
