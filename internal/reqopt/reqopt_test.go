package reqopt

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestHookHelper(t *testing.T) {
	mode := ""
	for i, a := range os.Args {
		if a == "--" && i+1 < len(os.Args) {
			for _, kv := range os.Args[i+1:] {
				if strings.HasPrefix(kv, "mode=") {
					mode = strings.TrimPrefix(kv, "mode=")
				}
			}
		}
	}
	if mode == "" {
		return
	}
	switch mode {
	case "json":
		fmt.Println(`{"Authorization":"Bearer fresh-token","X-Auth-Hook":"v1"}`)
	case "lines":
		fmt.Println("Authorization: Bearer line-token")
		fmt.Println("Cookie: sid=abc123")
	case "env":
		fmt.Println("X-Hook-Env: " + os.Getenv("WT_TEST_ENV"))
	case "fail":
		fmt.Fprintln(os.Stderr, "login failed")
		os.Exit(3)
	default:
		os.Exit(2)
	}
	os.Exit(0)
}

func helperCmd(mode string) string {
	return fmt.Sprintf("%q -test.run=TestHookHelper -- mode=%s", os.Args[0], mode)
}

func TestParseHeadersAndText(t *testing.T) {
	h, err := ParseHeaders([]string{"Authorization: Bearer abc", "X-Test=one", "X-Multi: a", "X-Multi: b"})
	if err != nil {
		t.Fatalf("ParseHeaders: %v", err)
	}
	if got := h.Get("authorization"); got != "Bearer abc" {
		t.Fatalf("Authorization = %q", got)
	}
	if got := h.Values("x-multi"); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("X-Multi = %v", got)
	}
	if _, err := ParseHeaders([]string{"bad header"}); err == nil {
		t.Fatal("expected malformed header error")
	}
	if _, err := ParseHeaders([]string{"Bad Name: x"}); err == nil {
		t.Fatal("expected invalid header name error")
	}
	if _, err := ParseHeaders([]string{"X-Test: a\nb"}); err == nil {
		t.Fatal("expected newline error")
	}

	jh, err := ParseHeaderText("{\"Authorization\":\"Bearer json\",\"X-Multi\":[\"1\",\"2\"],\"X-Num\":42}")
	if err != nil {
		t.Fatalf("ParseHeaderText json: %v", err)
	}
	if jh.Get("Authorization") != "Bearer json" || len(jh.Values("X-Multi")) != 2 || jh.Get("X-Num") != "42" {
		t.Fatalf("json headers = %v", jh)
	}
	lh, err := ParseHeaderText("# comment\nAuthorization: Bearer lines\n\nX-One: 1\n")
	if err != nil {
		t.Fatalf("ParseHeaderText lines: %v", err)
	}
	if lh.Get("Authorization") != "Bearer lines" || lh.Get("X-One") != "1" {
		t.Fatalf("line headers = %v", lh)
	}
}

func TestResolveHeadersAuthHookAndRunCommand(t *testing.T) {
	h, err := ResolveHeaders([]string{"Authorization: Bearer old", "X-Static: yes"}, helperCmd("json"), 10*time.Second)
	if err != nil {
		t.Fatalf("ResolveHeaders: %v", err)
	}
	if h.Get("Authorization") != "Bearer fresh-token" || h.Get("X-Auth-Hook") != "v1" || h.Get("X-Static") != "yes" {
		t.Fatalf("resolved headers = %v", h)
	}
	lh, err := ResolveHeaders(nil, helperCmd("lines"), 10*time.Second)
	if err != nil {
		t.Fatalf("ResolveHeaders lines: %v", err)
	}
	if lh.Get("Cookie") != "sid=abc123" {
		t.Fatalf("line hook headers = %v", lh)
	}
	if _, err := ResolveHeaders(nil, helperCmd("fail"), 10*time.Second); err == nil || !strings.Contains(err.Error(), "login failed") {
		t.Fatalf("expected hook failure with stderr, got %v", err)
	}
	out, err := RunCommand(helperCmd("env"), map[string]string{"WT_TEST_ENV": "round-3"}, 10*time.Second)
	if err != nil || strings.TrimSpace(out) != "X-Hook-Env: round-3" {
		t.Fatalf("RunCommand env out=%q err=%v", out, err)
	}
	if _, err := RunCommand(helperCmd("fail"), nil, 10*time.Second); err == nil {
		t.Fatal("expected failing hook error")
	}
}

func TestApplyHeadersAndSafePolicy(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1/x", nil)
	req.Header.Set("authorization", "Bearer old")
	req.Header.Set("X-Keep", "1")
	req = ApplyToRequest(req, map[string][]string{"Authorization": {"Bearer new"}, "X-New": {"v"}})
	if req.Header.Get("Authorization") != "Bearer new" || req.Header.Get("X-Keep") != "1" || req.Header.Get("X-New") != "v" {
		t.Fatalf("overridden headers = %v", req.Header)
	}
	if !IsSafeMethod("GET") || !IsSafeMethod("head") || !IsSafeMethod("OPTIONS") || IsSafeMethod("POST") || IsSafeMethod("DELETE") {
		t.Fatal("IsSafeMethod mismatch")
	}
	if !IsSafeOrAllowed("GET", "/orders", nil) {
		t.Fatal("GET should be safe")
	}
	if IsSafeOrAllowed("POST", "/orders", nil) {
		t.Fatal("POST should not be safe by default")
	}
	if !IsSafeOrAllowed("POST", "/v1/chat/completions", []string{"POST /v1/chat/*"}) {
		t.Fatal("whitelisted method/path should be allowed")
	}
	if !IsSafeOrAllowed("DELETE", "/api/tmp/42", []string{"/api/tmp/*"}) {
		t.Fatal("glob path should be allowed")
	}
	if IsSafeOrAllowed("DELETE", "/api/orders/42", []string{"/api/tmp/*"}) {
		t.Fatal("non-matching path should not be allowed")
	}
}
