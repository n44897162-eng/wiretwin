package reqopt

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/textproto"
	"os"
	"os/exec"
	"path"
	"runtime"
	"strings"
	"time"

	"golang.org/x/net/http/httpguts"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

// ParseHeaders parses repeated --header flags of the form "Name: Value" or "Name=Value".
func ParseHeaders(flags []string) (model.Headers, error) {
	h := model.Headers{}
	for _, raw := range flags {
		name, value, err := splitHeader(raw)
		if err != nil {
			return nil, err
		}
		key := textproto.CanonicalMIMEHeaderKey(name)
		h[key] = append(h[key], value)
	}
	return h, nil
}

// ParseHeaderText parses auth-hook stdout. It accepts either a JSON object
// (string, array or scalar values) or lines of "Name: Value".
func ParseHeaderText(text string) (model.Headers, error) {
	h := model.Headers{}
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return h, nil
	}
	if strings.HasPrefix(trimmed, "{") {
		var raw map[string]any
		dec := json.NewDecoder(strings.NewReader(trimmed))
		dec.UseNumber()
		if err := dec.Decode(&raw); err != nil {
			return nil, fmt.Errorf("parse header JSON: %w", err)
		}
		if err := dec.Decode(&struct{}{}); err != io.EOF {
			return nil, fmt.Errorf("parse header JSON: unexpected trailing data")
		}
		for k, v := range raw {
			if err := validateHeaderName(k); err != nil {
				return nil, err
			}
			key := textproto.CanonicalMIMEHeaderKey(strings.TrimSpace(k))
			switch vv := v.(type) {
			case nil:
				continue
			case string:
				if err := validateHeaderValue(k, vv); err != nil {
					return nil, err
				}
				h[key] = append(h[key], vv)
			case []any:
				for _, item := range vv {
					s, ok := scalarHeaderValue(item)
					if !ok {
						return nil, fmt.Errorf("header %q: unsupported array value", k)
					}
					if err := validateHeaderValue(k, s); err != nil {
						return nil, err
					}
					h[key] = append(h[key], s)
				}
			default:
				s, ok := scalarHeaderValue(vv)
				if !ok {
					return nil, fmt.Errorf("header %q: unsupported value type", k)
				}
				if err := validateHeaderValue(k, s); err != nil {
					return nil, err
				}
				h[key] = append(h[key], s)
			}
		}
		return h, nil
	}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, value, err := splitHeader(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		key := textproto.CanonicalMIMEHeaderKey(name)
		h[key] = append(h[key], value)
	}
	return h, nil
}

func scalarHeaderValue(v any) (string, bool) {
	switch x := v.(type) {
	case string:
		return x, true
	case json.Number:
		return x.String(), true
	case bool:
		if x {
			return "true", true
		}
		return "false", true
	case float64:
		return fmt.Sprintf("%v", x), true
	default:
		return "", false
	}
}

func splitHeader(raw string) (string, string, error) {
	raw = strings.TrimSpace(raw)
	idx := strings.IndexByte(raw, ':')
	if idx < 0 {
		idx = strings.IndexByte(raw, '=')
	}
	if idx < 0 {
		return "", "", fmt.Errorf("header %q must be 'Name: Value'", raw)
	}
	name := strings.TrimSpace(raw[:idx])
	value := strings.TrimSpace(raw[idx+1:])
	if err := validateHeaderName(name); err != nil {
		return "", "", err
	}
	if err := validateHeaderValue(name, value); err != nil {
		return "", "", err
	}
	return name, value, nil
}

func validateHeaderValue(name, value string) error {
	if strings.ContainsAny(value, "\r\n") {
		return fmt.Errorf("header %q contains a newline", name)
	}
	if !httpguts.ValidHeaderFieldValue(value) {
		return fmt.Errorf("header %q contains invalid control characters", name)
	}
	return nil
}

func validateHeaderName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("header name is required")
	}
	if !httpguts.ValidHeaderFieldName(name) {
		return fmt.Errorf("invalid header name %q", name)
	}
	return nil
}

// RunCommand executes a hook command through the platform shell and returns stdout.
func RunCommand(command string, env map[string]string, timeout time.Duration) (string, error) {
	command = strings.TrimSpace(command)
	if command == "" {
		return "", nil
	}
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var cmd *exec.Cmd
	var scriptPath string
	if runtime.GOOS == "windows" {
		// Run through a temporary .cmd file so commands containing quotes or
		// executable paths with spaces survive cmd.exe argument escaping.
		tmp, err := os.CreateTemp("", "wiretwin-hook-*.cmd")
		if err != nil {
			return "", fmt.Errorf("create hook script: %w", err)
		}
		scriptPath = tmp.Name()
		_, werr := tmp.WriteString("@echo off\r\n" + command + "\r\n")
		cerr := tmp.Close()
		if werr != nil || cerr != nil {
			_ = os.Remove(scriptPath)
			if werr != nil {
				return "", fmt.Errorf("write hook script: %w", werr)
			}
			return "", fmt.Errorf("write hook script: %w", cerr)
		}
		defer os.Remove(scriptPath)
		cmd = exec.CommandContext(ctx, "cmd", "/C", scriptPath)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", command)
	}
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), envSlice(env)...)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return "", fmt.Errorf("hook timed out after %s", timeout)
	}
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if len(msg) > 400 {
			msg = msg[len(msg)-400:]
		}
		if msg != "" {
			return "", fmt.Errorf("hook failed: %w (stderr: %s)", err, msg)
		}
		return "", fmt.Errorf("hook failed: %w", err)
	}
	return stdout.String(), nil
}

func envSlice(env map[string]string) []string {
	out := make([]string, 0, len(env))
	for k, v := range env {
		out = append(out, k+"="+v)
	}
	return out
}

// ResolveHeaders merges static --header flags with a one-shot --auth-hook output.
// The hook output overrides static headers with the same name (case-insensitive).
func ResolveHeaders(static []string, authHook string, timeout time.Duration) (model.Headers, error) {
	h, err := ParseHeaders(static)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(authHook) != "" {
		out, err := RunCommand(authHook, map[string]string{"WIRETWIN_AUTH_HOOK": "1"}, timeout)
		if err != nil {
			return nil, fmt.Errorf("auth hook: %w", err)
		}
		hookHeaders, err := ParseHeaderText(out)
		if err != nil {
			return nil, fmt.Errorf("auth hook output: %w", err)
		}
		if len(hookHeaders) == 0 {
			return nil, fmt.Errorf("auth hook produced no headers")
		}
		for k, vv := range hookHeaders {
			h.Set(k, vv...)
		}
	}
	return h, nil
}

// ApplyOverrides applies override headers to a model.Headers map case-insensitively.
func ApplyOverrides(dst model.Headers, overrides model.Headers) {
	if dst == nil || len(overrides) == 0 {
		return
	}
	for k, vv := range overrides {
		dst.Set(k, vv...)
	}
}

// ApplyToHTTPHeader applies override headers to an http.Header case-insensitively.
func ApplyToHTTPHeader(dst http.Header, overrides model.Headers) {
	if dst == nil || len(overrides) == 0 {
		return
	}
	for k, vv := range overrides {
		dst.Del(k)
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}

// ApplyToRequest returns a shallow clone of r with overridden request headers.
func ApplyToRequest(r *http.Request, overrides model.Headers) *http.Request {
	if r == nil || len(overrides) == 0 {
		return r
	}
	clone := r.Clone(r.Context())
	clone.Header = r.Header.Clone()
	ApplyToHTTPHeader(clone.Header, overrides)
	return clone
}

func IsSafeMethod(method string) bool {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	return false
}

// IsAllowed matches a method/path against glob patterns. Patterns can match
// the path (e.g. "/api/*") or "METHOD /path" (e.g. "POST /v1/chat/*").
func IsAllowed(method, reqPath string, allowPaths []string) bool {
	method = strings.ToUpper(strings.TrimSpace(method))
	reqPath = strings.TrimSpace(reqPath)
	for _, raw := range allowPaths {
		pattern := strings.TrimSpace(raw)
		if pattern == "" {
			continue
		}
		target := reqPath
		if strings.Contains(pattern, " ") {
			target = method + " " + reqPath
		}
		if ok, _ := path.Match(pattern, target); ok {
			return true
		}
		if strings.HasSuffix(pattern, "*") && strings.HasPrefix(target, strings.TrimSuffix(pattern, "*")) {
			return true
		}
	}
	return false
}

// IsSafeOrAllowed reports whether an exchange is read-only or explicitly whitelisted.
func IsSafeOrAllowed(method, reqPath string, allowPaths []string) bool {
	return IsSafeMethod(method) || IsAllowed(method, reqPath, allowPaths)
}
