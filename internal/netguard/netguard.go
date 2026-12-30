// Package netguard enforces listen-address safety and token authentication for
// WireTwin servers that can bind beyond loopback.
package netguard

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
)

// IsLoopbackListen reports whether addr binds only to a loopback interface.
func IsLoopbackListen(addr string) bool {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return false
	}
	host := addr
	if h, _, err := net.SplitHostPort(addr); err == nil {
		host = h
	} else {
		host = strings.Trim(addr, "[]")
	}
	host = strings.TrimSpace(host)
	if host == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	return ip.IsLoopback()
}

// ValidateListen rejects non-loopback listeners unless a token is configured or
// the operator explicitly opted into an insecure remote listener.
func ValidateListen(addr, authToken string, allowInsecure bool) error {
	if _, _, err := net.SplitHostPort(strings.TrimSpace(addr)); err != nil {
		// Malformed addresses are reported by the listener itself.
		return nil
	}
	if IsLoopbackListen(addr) {
		return nil
	}
	if strings.TrimSpace(authToken) == "" && !allowInsecure {
		return fmt.Errorf("refusing non-loopback listen address %q: pass --auth-token <token> or explicitly opt in with --allow-insecure-remote", addr)
	}
	return nil
}

func tokenEqual(got, want string) bool {
	if got == "" || want == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

// RequestAuthorized checks Bearer Authorization, X-WireTwin-Token or a token
// query parameter (used by browser WebSocket clients).
func RequestAuthorized(r *http.Request, token string) bool {
	if token == "" {
		return true
	}
	if h := strings.TrimSpace(r.Header.Get("Authorization")); strings.HasPrefix(strings.ToLower(h), "bearer ") {
		if tokenEqual(strings.TrimSpace(h[7:]), token) {
			return true
		}
	}
	if tokenEqual(strings.TrimSpace(r.Header.Get("X-WireTwin-Token")), token) {
		return true
	}
	if tokenEqual(strings.TrimSpace(r.URL.Query().Get("token")), token) {
		return true
	}
	return false
}

// WrapAuth protects an entire HTTP handler when token is non-empty.
func WrapAuth(next http.Handler, token string) http.Handler {
	if strings.TrimSpace(token) == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !RequestAuthorized(r, token) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("WWW-Authenticate", `Bearer realm="wiretwin"`)
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "unauthorized", "hint": "send Authorization: Bearer <token> or X-WireTwin-Token"})
			return
		}
		next.ServeHTTP(w, r)
	})
}
