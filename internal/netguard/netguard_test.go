package netguard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsLoopbackListenAndValidate(t *testing.T) {
	loop := []string{"127.0.0.1:8080", "127.0.0.2:0", "[::1]:9000", "localhost:8080"}
	for _, a := range loop {
		if !IsLoopbackListen(a) {
			t.Fatalf("expected loopback: %s", a)
		}
		if err := ValidateListen(a, "", false); err != nil {
			t.Fatalf("loopback should not require token: %v", err)
		}
	}
	remote := []string{"0.0.0.0:8080", ":8080", "[::]:9000", "192.168.1.10:8080"}
	for _, a := range remote {
		if IsLoopbackListen(a) {
			t.Fatalf("expected non-loopback: %s", a)
		}
		if err := ValidateListen(a, "", false); err == nil {
			t.Fatalf("expected rejection for %s", a)
		}
		if err := ValidateListen(a, "secret", false); err != nil {
			t.Fatalf("token should allow %s: %v", a, err)
		}
		if err := ValidateListen(a, "", true); err != nil {
			t.Fatalf("allow-insecure should allow %s: %v", a, err)
		}
	}
}

func TestWrapAuth(t *testing.T) {
	h := WrapAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}), "s3cret")
	cases := []struct {
		name   string
		mutate func(r *http.Request)
		want   int
	}{
		{"missing", func(r *http.Request) {}, 401},
		{"wrong", func(r *http.Request) { r.Header.Set("Authorization", "Bearer nope") }, 401},
		{"bearer", func(r *http.Request) { r.Header.Set("Authorization", "Bearer s3cret") }, 200},
		{"header", func(r *http.Request) { r.Header.Set("X-WireTwin-Token", "s3cret") }, 200},
		{"query", func(r *http.Request) { r.URL.RawQuery = "token=s3cret" }, 200},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, "http://example.test/api/health", nil)
		c.mutate(req)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		if rr.Code != c.want {
			t.Fatalf("%s: got %d want %d", c.name, rr.Code, c.want)
		}
		if c.want == 401 {
			var body map[string]any
			if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil || body["error"] != "unauthorized" {
				t.Fatalf("%s: unexpected unauthorized body %s", c.name, rr.Body.String())
			}
		}
	}
	open := WrapAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("open")) }), "")
	rr := httptest.NewRecorder()
	open.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if rr.Code != 200 || rr.Body.String() != "open" {
		t.Fatalf("empty token should disable auth: %d %q", rr.Code, rr.Body.String())
	}
}
