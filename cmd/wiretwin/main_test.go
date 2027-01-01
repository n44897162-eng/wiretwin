package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/exporter"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

var cliBin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "wiretwin-cli-bin-*")
	if err != nil {
		fmt.Fprintln(os.Stderr, "mkdtemp:", err)
		os.Exit(1)
	}
	cliBin = filepath.Join(dir, "wiretwin.exe")
	cmd := exec.Command("go", "build", "-o", cliBin, ".")
	cmd.Dir = "."
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build CLI binary failed: %v\n%s\n", err, out)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func runCLI(t *testing.T, dir string, env []string, args ...string) (int, string, string) {
	t.Helper()
	cmd := exec.Command(cliBin, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = append(os.Environ(), env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("run CLI %v: %v", args, err)
		}
	}
	return code, stdout.String(), stderr.String()
}

func startCLI(t *testing.T, dir string, env []string, args ...string) (*exec.Cmd, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	cmd := exec.Command(cliBin, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = append(os.Environ(), env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start CLI %v: %v", args, err)
	}
	t.Cleanup(func() {
		if cmd.Process != nil && cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_, _ = cmd.Process.Wait()
		}
	})
	return cmd, &stdout, &stderr
}

func waitForExit(t *testing.T, cmd *exec.Cmd, timeout time.Duration) int {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err == nil {
			return 0
		}
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode()
		}
		t.Fatalf("wait: %v", err)
	case <-time.After(timeout):
		_ = cmd.Process.Kill()
		t.Fatalf("process did not exit within %v", timeout)
	}
	return -1
}

func waitHTTP(url string, timeout time.Duration) error {
	client := &http.Client{Timeout: 300 * time.Millisecond}
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode == 200 {
				return nil
			}
			lastErr = fmt.Errorf("status %d", resp.StatusCode)
		} else {
			lastErr = err
		}
		time.Sleep(25 * time.Millisecond)
	}
	return lastErr
}

func freePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr
}

func createSessionFile(t *testing.T, dir string, withDynamic bool) (string, *model.Exchange) {
	t.Helper()
	path := filepath.Join(dir, "session.wt")
	st, err := storage.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	sess, err := st.CreateSession("CLI Fixture", "test")
	if err != nil {
		t.Fatal(err)
	}
	body := `{"id":"ord_1001","price":12.5,"request_id":"base","status":"pending"}`
	respHash, err := st.PutBlobBytes([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	ex := &model.Exchange{
		SessionID: sess.ID, Seq: 1, Method: http.MethodGet, Scheme: "http", Host: "127.0.0.1",
		Path: "/api/orders/ord_1001", URL: "http://127.0.0.1/api/orders/ord_1001", Protocol: model.ProtoHTTP, Status: 200,
		RequestHeaders: model.Headers{}, ResponseHeaders: model.Headers{"Content-Type": {"application/json"}},
		ResponseBodyHash: respHash, ResponseBodySize: int64(len(body)), ResponseContentType: "application/json",
		StartedAtNs: 1_700_000_000_000_000_000, DurationNs: 2_000_000,
	}
	if err := st.CreateExchange(ex); err != nil {
		t.Fatal(err)
	}
	// Also add a list exchange for richer analysis/export.
	listBody := `{"items":[{"id":"ord_1001","price":12.5,"request_id":"base","status":"pending"}],"total":1}`
	listHash, err := st.PutBlobBytes([]byte(listBody))
	if err != nil {
		t.Fatal(err)
	}
	ex2 := &model.Exchange{
		SessionID: sess.ID, Seq: 2, Method: http.MethodGet, Scheme: "http", Host: "127.0.0.1",
		Path: "/api/orders", URL: "http://127.0.0.1/api/orders", Protocol: model.ProtoHTTP, Status: 200,
		RequestHeaders: model.Headers{}, ResponseHeaders: model.Headers{"Content-Type": {"application/json"}},
		ResponseBodyHash: listHash, ResponseBodySize: int64(len(listBody)), ResponseContentType: "application/json",
		StartedAtNs: 1_700_000_000_010_000_000, DurationNs: 3_000_000,
	}
	if err := st.CreateExchange(ex2); err != nil {
		t.Fatal(err)
	}
	return path, ex
}

func TestCLIHelpVersionAndUsageErrors(t *testing.T) {
	dir := t.TempDir()
	code, out, errOut := runCLI(t, dir, nil)
	if code != 0 || !strings.Contains(out, "WireTwin — stateful traffic causal twin") || !strings.Contains(out, "Exit codes: 0 = pass") || errOut != "" {
		t.Fatalf("no args: code=%d out=%q err=%q", code, out, errOut)
	}
	for _, args := range [][]string{{"--help"}, {"-h"}, {"help"}} {
		code, out, _ := runCLI(t, dir, nil, args...)
		if code != 0 || !strings.Contains(out, "Commands:") || !strings.Contains(out, "wiretwin <command>") {
			t.Fatalf("%v: code=%d out=%q", args, code, out)
		}
	}
	helpCases := map[string]string{
		"record":  "--upstream",
		"analyze": "--junit",
		"replay":  "--strict",
		"diff":    "--latency-threshold-ms",
		"export":  "openapi | pytest | k6",
		"ui":      "--no-replay",
		"ca":      "ca export",
	}
	for sub, want := range helpCases {
		code, out, _ := runCLI(t, dir, nil, "help", sub)
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("help %s: code=%d out=%q", sub, code, out)
		}
		code, out, _ = runCLI(t, dir, nil, sub, "--help")
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("%s --help: code=%d out=%q", sub, code, out)
		}
	}
	for _, args := range [][]string{{"version"}, {"--version"}} {
		code, out, _ := runCLI(t, dir, nil, args...)
		if code != 0 || !strings.Contains(out, "wiretwin 1.0.0") {
			t.Fatalf("%v: code=%d out=%q", args, code, out)
		}
	}
	code, _, errOut = runCLI(t, dir, nil, "nope")
	if code != 2 || !strings.Contains(errOut, `unknown command "nope"`) || !strings.Contains(errOut, "Usage:") {
		t.Fatalf("unknown command: code=%d err=%q", code, errOut)
	}
	errorCases := []struct {
		args []string
		want string
	}{
		{[]string{"record"}, "--out <session.wt> is required"},
		{[]string{"analyze"}, "<session.wt> is required"},
		{[]string{"replay"}, "<session.wt> is required"},
		{[]string{"diff"}, "<session.wt> is required"},
		{[]string{"export"}, "<session.wt> is required"},
		{[]string{"ui"}, "<session.wt> is required"},
		{[]string{"ca"}, "Usage:"},
		{[]string{"ca", "bogus"}, "Usage:"},
		{[]string{"analyze", filepath.Join(dir, "missing.wt")}, "not accessible"},
		{[]string{"analyze", "--bogus-flag"}, "unknown flag"},
	}
	for _, tc := range errorCases {
		code, _, errOut := runCLI(t, dir, nil, tc.args...)
		if code != 2 || !strings.Contains(errOut, tc.want) {
			t.Errorf("%v: code=%d err=%q want %q", tc.args, code, errOut, tc.want)
		}
	}
}

func TestCLICAInitAndExport(t *testing.T) {
	dir := t.TempDir()
	caDir := filepath.Join(dir, "ca")
	code, out, errOut := runCLI(t, dir, nil, "ca", "init", "--dir", caDir)
	if code != 0 || !strings.Contains(out, "MITM root CA ready") || !strings.Contains(out, "fingerprint:") || errOut != "" {
		t.Fatalf("ca init: code=%d out=%q err=%q", code, out, errOut)
	}
	certPath := filepath.Join(caDir, "root-ca.pem")
	keyPath := filepath.Join(caDir, "root-ca-key.pem")
	cert, err := os.ReadFile(certPath)
	if err != nil || !bytes.Contains(cert, []byte("BEGIN CERTIFICATE")) {
		t.Fatalf("CA cert missing/invalid: %v", err)
	}
	if key, err := os.ReadFile(keyPath); err != nil || !bytes.Contains(key, []byte("PRIVATE KEY")) {
		t.Fatalf("CA key missing/invalid: %v", err)
	}
	outPEM := filepath.Join(dir, "exported-ca.pem")
	code, out, errOut = runCLI(t, dir, nil, "ca", "export", "--dir", caDir, "--out", outPEM)
	if code != 0 || !strings.Contains(out, "Exported MITM root CA") || errOut != "" {
		t.Fatalf("ca export: code=%d out=%q err=%q", code, out, errOut)
	}
	exported, err := os.ReadFile(outPEM)
	if err != nil || !bytes.Equal(exported, cert) {
		t.Fatalf("exported CA mismatch: %v", err)
	}
	code, _, errOut = runCLI(t, dir, nil, "ca", "export", "--dir", filepath.Join(dir, "no-ca"))
	if code != 2 || !strings.Contains(errOut, "CA not initialized") {
		t.Fatalf("ca export missing: code=%d err=%q", code, errOut)
	}
	// Re-init loads existing CA deterministically.
	code, out2, _ := runCLI(t, dir, nil, "ca", "init", "--dir", caDir)
	if code != 0 || !strings.Contains(out2, "fingerprint:") {
		t.Fatalf("ca re-init failed: %d %q", code, out2)
	}
	// Fingerprints must match between init and re-init.
	fp := func(s string) string {
		for _, line := range strings.Split(s, "\n") {
			if strings.Contains(line, "fingerprint:") {
				return strings.TrimSpace(strings.SplitN(line, ":", 2)[1])
			}
		}
		return ""
	}
	if fp(out) == "" || fp(out) != fp(out2) {
		t.Fatalf("fingerprint changed across init: %q vs %q", fp(out), fp(out2))
	}
}

func TestCLIRecordAnalyzeExport(t *testing.T) {
	dir := t.TempDir()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/items" {
			_, _ = io.WriteString(w, `{"id":"item_1001","name":"Widget","price":9.5,"request_id":"r1"}`)
			return
		}
		w.WriteHeader(404)
		_, _ = io.WriteString(w, `{"error":"not_found"}`)
	}))
	defer upstream.Close()
	addr := freePort(t)
	sessionPath := filepath.Join(dir, "recorded.wt")
	saltPath := filepath.Join(dir, "salt.bin")
	cmd, stdout, stderr := startCLI(t, dir, nil, "record", "--upstream", upstream.URL, "--listen", addr, "--out", sessionPath, "--redact", "hmac", "--salt-file", saltPath, "--name", "CLI Record")
	if err := waitHTTP("http://"+addr+"/__wiretwin/health", 8*time.Second); err != nil {
		_ = cmd.Process.Kill()
		t.Fatalf("record proxy did not start: %v stderr=%q", err, stderr.String())
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://" + addr + "/api/items")
	if err != nil {
		t.Fatalf("proxy request: %v", err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(b), `"item_1001"`) {
		t.Fatalf("proxied response: %d %s", resp.StatusCode, b)
	}
	// Wait until recorder persisted the exchange before shutdown.
	deadline := time.Now().Add(5 * time.Second)
	recorded := false
	for time.Now().Before(deadline) {
		r, err := client.Get("http://" + addr + "/__wiretwin/health")
		if err == nil {
			hb, _ := io.ReadAll(r.Body)
			r.Body.Close()
			if strings.Contains(string(hb), `"recorded":1`) {
				recorded = true
				break
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !recorded {
		t.Fatal("recorder did not persist the proxied exchange")
	}
	// Shutdown endpoint requires POST.
	r, err := client.Get("http://" + addr + "/__wiretwin/shutdown")
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 405 {
		t.Fatalf("GET shutdown status %d", r.StatusCode)
	}
	req, _ := http.NewRequest("POST", "http://"+addr+"/__wiretwin/shutdown", nil)
	r, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 200 {
		t.Fatalf("shutdown status %d", r.StatusCode)
	}
	if code := waitForExit(t, cmd, 10*time.Second); code != 0 {
		t.Fatalf("record exit code %d\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "Recording stopped") || !strings.Contains(stdout.String(), "integrity=ok") {
		t.Fatalf("record stdout: %q", stdout.String())
	}
	if saltBytes, err := os.ReadFile(saltPath); err != nil || len(saltBytes) == 0 {
		t.Fatalf("salt file missing: %v", err)
	}

	// Analyze JSON + JUnit + SARIF.
	junitPath := filepath.Join(dir, "analysis.xml")
	sarifPath := filepath.Join(dir, "analysis.sarif")
	code, out, errOut := runCLI(t, dir, nil, "analyze", sessionPath, "--json", "--junit", junitPath, "--sarif", sarifPath)
	if code != 0 {
		t.Fatalf("analyze --json: code=%d err=%q", code, errOut)
	}
	var analysis map[string]any
	if err := json.Unmarshal([]byte(out), &analysis); err != nil {
		t.Fatalf("analyze JSON invalid: %v\n%s", err, out)
	}
	if analysis["stats"].(map[string]any)["exchange_count"].(float64) != 1 {
		t.Fatalf("analyze stats: %v", analysis["stats"])
	}
	var aj struct {
		Tests int `xml:"tests,attr"`
	}
	jb, err := os.ReadFile(junitPath)
	if err != nil || xml.Unmarshal(jb, &aj) != nil || aj.Tests == 0 {
		t.Fatalf("analysis junit invalid: %v\n%s", err, jb)
	}
	var as map[string]any
	sb, err := os.ReadFile(sarifPath)
	if err != nil || json.Unmarshal(sb, &as) != nil || as["version"] != "2.1.0" {
		t.Fatalf("analysis sarif invalid: %v", err)
	}
	// Analyze human-readable mode.
	code, out, _ = runCLI(t, dir, nil, "analyze", sessionPath)
	if code != 0 || !strings.Contains(out, "WireTwin analysis") || !strings.Contains(out, "endpoints:") || !strings.Contains(out, "noise fields:") {
		t.Fatalf("analyze text: code=%d out=%q", code, out)
	}
	// Rules file error.
	code, _, errOut = runCLI(t, dir, nil, "analyze", sessionPath, "--rules", filepath.Join(dir, "missing-rules.yaml"))
	if code != 2 || !strings.Contains(errOut, "load rules") {
		t.Fatalf("analyze missing rules: code=%d err=%q", code, errOut)
	}
	// Unknown session.
	code, _, errOut = runCLI(t, dir, nil, "analyze", sessionPath, "--session", "nope")
	if code != 2 || !strings.Contains(errOut, "not found") {
		t.Fatalf("analyze unknown session: code=%d err=%q", code, errOut)
	}

	// Export openapi/pytest/k6.
	for _, format := range []string{"openapi", "pytest", "k6"} {
		outDir := filepath.Join(dir, "export-"+format)
		code, out, errOut := runCLI(t, dir, nil, "export", sessionPath, "--format", format, "--out", outDir)
		if code != 0 || !strings.Contains(out, "Exported "+format+" artifacts") || errOut != "" {
			t.Fatalf("export %s: code=%d out=%q err=%q", format, code, out, errOut)
		}
		entries, err := os.ReadDir(outDir)
		if err != nil || len(entries) == 0 {
			t.Fatalf("export %s produced no files: %v", format, err)
		}
		if format == "openapi" {
			oa, err := os.ReadFile(filepath.Join(outDir, "openapi.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if err := exporter.ValidateOpenAPI(string(oa)); err != nil {
				t.Fatalf("CLI exported OpenAPI invalid: %v", err)
			}
		}
	}
	code, _, errOut = runCLI(t, dir, nil, "export", sessionPath, "--format", "bogus", "--out", filepath.Join(dir, "x"))
	if code != 2 || !strings.Contains(errOut, "unsupported export format") {
		t.Fatalf("export bogus: code=%d err=%q", code, errOut)
	}
	code, _, errOut = runCLI(t, dir, nil, "export", sessionPath, "--format", "openapi")
	if code != 2 || !strings.Contains(errOut, "--format and --out are required") {
		t.Fatalf("export missing out: code=%d err=%q", code, errOut)
	}
}

func TestCLIReplayStrictChaosAndPortHint(t *testing.T) {
	dir := t.TempDir()
	sessionPath, _ := createSessionFile(t, dir, true)
	addr := freePort(t)
	cmd, stdout, stderr := startCLI(t, dir, nil, "replay", sessionPath, "--listen", addr, "--seed", "123", "--strict")
	if err := waitHTTP("http://"+addr+"/__wiretwin/health", 8*time.Second); err != nil {
		_ = cmd.Process.Kill()
		t.Fatalf("replay did not start: %v stderr=%q", err, stderr.String())
	}
	client := &http.Client{Timeout: 3 * time.Second}
	// Known ID.
	resp, err := client.Get("http://" + addr + "/api/orders/ord_1001")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(b), `"ord_1001"`) {
		t.Fatalf("replay known: %d %s", resp.StatusCode, b)
	}
	// Strict mode unknown ID -> 404.
	resp, err = client.Get("http://" + addr + "/api/orders/ord_999999")
	if err != nil {
		t.Fatal(err)
	}
	b, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 404 || resp.Header.Get("X-Wiretwin-Fallback") != "strict" || !strings.Contains(string(b), "unknown_resource") {
		t.Fatalf("replay strict unknown: %d %s headers=%v", resp.StatusCode, b, resp.Header)
	}
	// Hot chaos update via admin API.
	req, _ := http.NewRequest("PUT", "http://"+addr+"/__wiretwin/chaos", strings.NewReader("enabled: true\nseed: 123\nstatus_rate: 1.0\nstatus_codes: [503]\n"))
	req.Header.Set("Content-Type", "application/yaml")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(b), `"status":"updated"`) {
		t.Fatalf("replay chaos update: %d %s", resp.StatusCode, b)
	}
	resp, err = client.Get("http://" + addr + "/api/orders/ord_1001")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 503 || resp.Header.Get("X-Wiretwin-Chaos") != "status_inject" {
		t.Fatalf("replay chaos response: %d headers=%v", resp.StatusCode, resp.Header)
	}
	// Shutdown.
	req, _ = http.NewRequest("POST", "http://"+addr+"/__wiretwin/shutdown", nil)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if code := waitForExit(t, cmd, 10*time.Second); code != 0 {
		t.Fatalf("replay exit %d stderr=%q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "WireTwin stateful replay server") || !strings.Contains(stdout.String(), "Replay stopped. Requests served:") || !strings.Contains(stdout.String(), "integrity=ok") {
		t.Fatalf("replay stdout: %q", stdout.String())
	}

	// Port occupied -> exit 2 with alternative port suggestion.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	occupied := ln.Addr().String()
	code, _, errOut := runCLI(t, dir, nil, "replay", sessionPath, "--listen", occupied)
	if code != 2 || !strings.Contains(errOut, "cannot listen on "+occupied) || !regexp.MustCompile(`try --listen 127\.0\.0\.1:\d+`).MatchString(errOut) {
		t.Fatalf("port occupied: code=%d err=%q", code, errOut)
	}
	// Invalid chaos file and invalid listen address.
	badChaos := filepath.Join(dir, "bad-chaos.yaml")
	_ = os.WriteFile(badChaos, []byte("status_rate: 5\n"), 0o600)
	code, _, errOut = runCLI(t, dir, nil, "replay", sessionPath, "--chaos", badChaos, "--listen", freePort(t))
	if code != 2 || !strings.Contains(errOut, "load chaos config") {
		t.Fatalf("bad chaos: code=%d err=%q", code, errOut)
	}
	code, _, errOut = runCLI(t, dir, nil, "replay", sessionPath, "--listen", "not-an-address")
	if code != 2 || !strings.Contains(errOut, "listen not-an-address failed") {
		t.Fatalf("bad listen: code=%d err=%q", code, errOut)
	}
	// Valid chaos file runs with its seed and non-strict unknown fallback.
	chaosFile := filepath.Join(dir, "chaos.yaml")
	_ = os.WriteFile(chaosFile, []byte("enabled: true\nseed: 555\nstatus_rate: 0\nstatus_codes: [429]\nutf8_split_rate: 0\n"), 0o600)
	addr2 := freePort(t)
	cmd2, _, stderr2 := startCLI(t, dir, nil, "replay", sessionPath, "--listen", addr2, "--chaos", chaosFile)
	if err := waitHTTP("http://"+addr2+"/__wiretwin/health", 8*time.Second); err != nil {
		_ = cmd2.Process.Kill()
		t.Fatalf("replay chaos-file did not start: %v stderr=%q", err, stderr2.String())
	}
	resp, err = client.Get("http://" + addr2 + "/api/orders/ord_555555")
	if err != nil {
		t.Fatal(err)
	}
	b, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || resp.Header.Get("X-Wiretwin-Fallback") != "synthesized" || !strings.Contains(string(b), `"ord_555555"`) {
		t.Fatalf("non-strict fallback: %d %s headers=%v", resp.StatusCode, b, resp.Header)
	}
	req, _ = http.NewRequest("POST", "http://"+addr2+"/__wiretwin/shutdown", nil)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if code := waitForExit(t, cmd2, 10*time.Second); code != 0 {
		t.Fatalf("replay2 exit %d", code)
	}
}

func TestCLIDiffExitCodesAndReports(t *testing.T) {
	dir := t.TempDir()
	sessionPath, _ := createSessionFile(t, dir, true)
	var seq int64
	srvA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt64(&seq, 1)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/orders" {
			_, _ = fmt.Fprintf(w, `{"items":[{"id":"ord_1001","price":12.5,"request_id":"a-%d","status":"pending"}],"total":1}`, n)
			return
		}
		_, _ = fmt.Fprintf(w, `{"id":"ord_1001","price":12.5,"request_id":"a-%d","status":"pending"}`, n)
	}))
	defer srvA.Close()
	srvB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt64(&seq, 1)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/orders" {
			_, _ = fmt.Fprintf(w, `{"items":[{"id":"ord_1001","price":"12.5","request_id":"b-%d","status":"pending"}],"total":1}`, n)
			return
		}
		_, _ = fmt.Fprintf(w, `{"id":"ord_1001","price":"12.5","request_id":"b-%d","status":"pending"}`, n)
	}))
	defer srvB.Close()

	reportMD := filepath.Join(dir, "report.md")
	junitPath := filepath.Join(dir, "diff.xml")
	sarifPath := filepath.Join(dir, "diff.sarif")
	code, out, errOut := runCLI(t, dir, nil, "diff", sessionPath,
		"--target-a", srvA.URL, "--target-b", srvB.URL, "--report", reportMD,
		"--rounds", "2", "--json", "--junit", junitPath, "--sarif", sarifPath)
	if code != 1 {
		t.Fatalf("diff regression exit=%d stderr=%q stdout=%q", code, errOut, out)
	}
	var res map[string]any
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("diff --json invalid: %v\n%s", err, out)
	}
	sum := res["summary"].(map[string]any)
	if sum["regressions"].(float64) < 1 || sum["exit_code"].(float64) != 1 {
		t.Fatalf("diff summary: %v", sum)
	}
	md, err := os.ReadFile(reportMD)
	if err != nil || !strings.Contains(string(md), "WireTwin Semantic Regression Report") || !strings.Contains(string(md), "[TYPE DRIFT]") {
		t.Fatalf("diff markdown report invalid: %v\n%s", err, md)
	}
	var js struct {
		Tests    int `xml:"tests,attr"`
		Failures int `xml:"failures,attr"`
	}
	jb, err := os.ReadFile(junitPath)
	if err != nil || xml.Unmarshal(jb, &js) != nil || js.Failures == 0 {
		t.Fatalf("diff junit invalid: %v\n%s", err, jb)
	}
	var sr map[string]any
	sb, err := os.ReadFile(sarifPath)
	if err != nil || json.Unmarshal(sb, &sr) != nil || sr["version"] != "2.1.0" {
		t.Fatalf("diff sarif invalid: %v", err)
	}
	// Clean comparison: exit 0 and format inferred from .json extension.
	cleanReport := filepath.Join(dir, "clean.json")
	code, out, errOut = runCLI(t, dir, nil, "diff", sessionPath,
		"--target-a", srvA.URL, "--target-b", srvA.URL, "--report", cleanReport, "--rounds", "2", "--json")
	if code != 0 {
		t.Fatalf("clean diff exit=%d stderr=%q", code, errOut)
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("clean diff json invalid: %v", err)
	}
	if res["summary"].(map[string]any)["regressions"].(float64) != 0 || res["summary"].(map[string]any)["exit_code"].(float64) != 0 {
		t.Fatalf("clean diff summary: %v", res["summary"])
	}
	cleanBytes, err := os.ReadFile(cleanReport)
	if err != nil || !strings.Contains(string(cleanBytes), `"summary"`) {
		t.Fatalf("clean json report not inferred: %v", err)
	}
	// Report to stdout with explicit markdown.
	code, out, _ = runCLI(t, dir, nil, "diff", sessionPath, "--target-a", srvA.URL, "--target-b", srvA.URL, "--report", "-", "--format", "md", "--rounds", "1")
	if code != 0 || !strings.Contains(out, "# WireTwin Semantic Regression Report") {
		t.Fatalf("diff stdout report: code=%d out=%q", code, out)
	}
	// Rules file masks the price type drift -> exit 0.
	rulesPath := filepath.Join(dir, "rules.yaml")
	_ = os.WriteFile(rulesPath, []byte("- path: $.price\n  action: ignore\n  reason: cli test\n- path: $.items[*].price\n  action: ignore\n"), 0o600)
	code, out, errOut = runCLI(t, dir, nil, "diff", sessionPath, "--target-a", srvA.URL, "--target-b", srvB.URL, "--report", filepath.Join(dir, "masked.md"), "--rounds", "2", "--rules", rulesPath, "--json")
	if code != 0 {
		t.Fatalf("masked diff exit=%d stderr=%q", code, errOut)
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res["summary"].(map[string]any)["regressions"].(float64) != 0 || res["summary"].(map[string]any)["noise_masked"].(float64) < 2 {
		t.Fatalf("masked diff summary: %v", res["summary"])
	}
	// Config/usage errors -> exit 2.
	errorCases := []struct {
		args []string
		want string
	}{
		{[]string{"diff", sessionPath, "--target-a", srvA.URL}, "--target-b and --target-b"},
		{[]string{"diff", sessionPath, "--target-a", srvA.URL, "--target-b", srvB.URL}, "--report <out> is required"},
		{[]string{"diff", sessionPath, "--target-a", "ftp://bad", "--target-b", srvB.URL, "--report", filepath.Join(dir, "x.md")}, "diff failed"},
		{[]string{"diff", sessionPath, "--target-a", srvA.URL, "--target-b", srvB.URL, "--report", "-", "--format", "bogus"}, "unsupported report format"},
		{[]string{"diff", sessionPath, "--target-a", srvA.URL, "--target-b", srvB.URL, "--report", "-", "--rules", filepath.Join(dir, "nope.yaml")}, "load rules"},
	}
	for _, tc := range errorCases {
		code, _, errOut := runCLI(t, dir, nil, tc.args...)
		if code != 2 {
			t.Errorf("%v: code=%d want 2 (stderr=%q)", tc.args, code, errOut)
		}
		// For the missing target-b case, check the actual message separately.
		if strings.Contains(tc.want, "--target-b and --target-b") {
			if !strings.Contains(errOut, "--target-a and --target-b are required") {
				t.Errorf("%v: stderr=%q", tc.args, errOut)
			}
		} else if !strings.Contains(errOut, tc.want) {
			t.Errorf("%v: stderr=%q want %q", tc.args, errOut, tc.want)
		}
	}
}

func TestCLIDiffHeadersHooksSafeOnlyAndRulesExport(t *testing.T) {
	dir := t.TempDir()
	sessionPath, _ := createSessionFile(t, dir, true)
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer cli-token" || r.Header.Get("X-Mode") != "override" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"error":"unauthorized"}`)
			return
		}
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/orders" {
			_, _ = io.WriteString(w, `{"items":[{"id":"ord_1001","price":12.5,"request_id":"base","status":"pending"}],"total":1}`)
			return
		}
		_, _ = io.WriteString(w, `{"id":"ord_1001","price":12.5,"request_id":"base","status":"pending"}`)
	}))
	defer srv.Close()
	report := filepath.Join(dir, "diff.md")
	code, out, errOut := runCLI(t, dir, nil, "diff", sessionPath,
		"--target-a", srv.URL, "--target-b", srv.URL, "--report", report, "--rounds", "1", "--json",
		"--header", "X-Mode: override", "--auth-hook", "echo Authorization: Bearer cli-token",
		"--safe-only", "--before-round", "echo before", "--after-round", "echo after")
	if code != 0 {
		t.Fatalf("diff with auth hook/header exit=%d stderr=%q stdout=%q", code, errOut, out)
	}
	var res map[string]any
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("diff json: %v\n%s", err, out)
	}
	if res["safe_only"] != true || res["summary"].(map[string]any)["exit_code"].(float64) != 0 || hits.Load() < 4 {
		t.Fatalf("diff result: safe_only=%v hits=%d summary=%v", res["safe_only"], hits.Load(), res["summary"])
	}
	// Bad header and failing auth hook are configuration errors (exit 2).
	if code, _, errOut := runCLI(t, dir, nil, "diff", sessionPath, "--target-a", srv.URL, "--target-b", srv.URL, "--report", filepath.Join(dir, "bad.md"), "--header", "badheader"); code != 2 || !strings.Contains(errOut, "resolve request headers") {
		t.Fatalf("bad header: code=%d stderr=%q", code, errOut)
	}
	if code, _, errOut := runCLI(t, dir, nil, "diff", sessionPath, "--target-a", srv.URL, "--target-b", srv.URL, "--report", filepath.Join(dir, "bad2.md"), "--auth-hook", "exit 1"); code != 2 || !strings.Contains(errOut, "auth hook") {
		t.Fatalf("bad auth hook: code=%d stderr=%q", code, errOut)
	}
	// Export rules YAML CLI format.
	exportDir := filepath.Join(dir, "rules-out")
	code, out, errOut = runCLI(t, dir, nil, "export", sessionPath, "--format", "rules", "--out", exportDir)
	if code != 0 || !strings.Contains(out, ".wiretwin-rules.yaml") {
		t.Fatalf("export rules: code=%d out=%q stderr=%q", code, out, errOut)
	}
	if b, err := os.ReadFile(filepath.Join(exportDir, ".wiretwin-rules.yaml")); err != nil || !strings.Contains(string(b), "rules:") {
		t.Fatalf("rules yaml: %v %q", err, string(b))
	}
	// Replay CLI safe-only + header overrides.
	addr := freePort(t)
	cmd, _, _ := startCLI(t, dir, nil, "replay", sessionPath, "--listen", addr, "--safe-only",
		"--header", "X-Mode: override", "--auth-hook", "echo Authorization: Bearer cli-token")
	base := "http://" + addr
	if err := waitHTTP(base+"/__wiretwin/health", 5*time.Second); err != nil {
		t.Fatalf("replay health: %v", err)
	}
	resp, err := http.Get(base + "/__wiretwin/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["safe_only"] != true || health["request_overrides"].(float64) != 2 {
		t.Fatalf("replay health overrides: %v", health)
	}
	resp, err = http.Get(base + "/api/orders/ord_1001")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("replay safe GET status=%d", resp.StatusCode)
	}
	resp, err = http.Post(base+"/api/orders", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("replay blocked POST status=%d", resp.StatusCode)
	}
	if shutdownResp, err := http.Post(base+"/__wiretwin/shutdown", "application/json", nil); err == nil {
		_, _ = io.Copy(io.Discard, shutdownResp.Body)
		shutdownResp.Body.Close()
	}
	if code := waitForExit(t, cmd, 8*time.Second); code != 0 {
		t.Fatalf("replay exit=%d", code)
	}
}

func TestCLIUIAndDetachedBinary(t *testing.T) {
	dir := t.TempDir()
	sessionPath, _ := createSessionFile(t, dir, true)
	addr := freePort(t)
	// Run from a completely different working directory without source files.
	runDir := filepath.Join(dir, "empty-cwd")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd, stdout, stderr := startCLI(t, runDir, nil, "ui", sessionPath, "--listen", addr, "--no-replay")
	if err := waitHTTP("http://"+addr+"/api/health", 8*time.Second); err != nil {
		_ = cmd.Process.Kill()
		t.Fatalf("ui did not start: %v stderr=%q", err, stderr.String())
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://" + addr + "/")
	if err != nil {
		t.Fatal(err)
	}
	html, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(html), `<div id="root">`) {
		t.Fatalf("ui index: %d", resp.StatusCode)
	}
	resp, err = client.Get("http://" + addr + "/api/session")
	if err != nil {
		t.Fatal(err)
	}
	var sess map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&sess)
	resp.Body.Close()
	if sess["session"].(map[string]any)["name"] != "CLI Fixture" || sess["replay_running"] != false {
		t.Fatalf("ui session: %v", sess)
	}
	// Stop process; graceful SIGINT is platform-dependent, so terminate.
	_ = cmd.Process.Kill()
	_ = waitForExit(t, cmd, 5*time.Second)
	_ = stdout
	// UI port occupied error.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	code, _, errOut := runCLI(t, dir, nil, "ui", sessionPath, "--listen", ln.Addr().String(), "--no-replay")
	if code != 2 || !strings.Contains(errOut, "cannot listen on") || !strings.Contains(errOut, "try --listen") {
		t.Fatalf("ui occupied port: code=%d err=%q", code, errOut)
	}
	// UI initial diff with targets runs synchronously and surfaces results.
	srvA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/orders" {
			_, _ = io.WriteString(w, `{"items":[{"id":"ord_1001","price":12.5,"request_id":"r","status":"pending"}],"total":1}`)
			return
		}
		_, _ = io.WriteString(w, `{"id":"ord_1001","price":12.5,"request_id":"r","status":"pending"}`)
	}))
	defer srvA.Close()
	srvB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/orders" {
			_, _ = io.WriteString(w, `{"items":[{"id":"ord_1001","price":"12.5","request_id":"r","status":"pending"}],"total":1}`)
			return
		}
		_, _ = io.WriteString(w, `{"id":"ord_1001","price":"12.5","request_id":"r","status":"pending"}`)
	}))
	defer srvB.Close()
	addr2 := freePort(t)
	cmd2, _, stderr2 := startCLI(t, runDir, nil, "ui", sessionPath, "--listen", addr2, "--no-replay", "--target-a", srvA.URL, "--target-b", srvB.URL, "--rounds", "2")
	if err := waitHTTP("http://"+addr2+"/api/health", 10*time.Second); err != nil {
		_ = cmd2.Process.Kill()
		t.Fatalf("ui diff did not start: %v stderr=%q", err, stderr2.String())
	}
	deadline := time.Now().Add(5 * time.Second)
	done := false
	for time.Now().Before(deadline) {
		r, err := client.Get("http://" + addr2 + "/api/diff")
		if err == nil {
			var dp map[string]any
			_ = json.NewDecoder(r.Body).Decode(&dp)
			r.Body.Close()
			if dp["status"] == "done" {
				res := dp["result"].(map[string]any)
				if res["summary"].(map[string]any)["regressions"].(float64) >= 1 {
					done = true
				}
				break
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !done {
		t.Fatal("ui initial diff did not complete with regressions")
	}
	_ = cmd2.Process.Kill()
	_ = waitForExit(t, cmd2, 5*time.Second)
	// Detached binary can run version/help without the source tree.
	code, out, errOut := runCLI(t, runDir, nil, "version")
	if code != 0 || !strings.Contains(out, "wiretwin 1.0.0") || errOut != "" {
		t.Fatalf("detached version: code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestCLIRecordValidationAndOutputGuards(t *testing.T) {
	dir := t.TempDir()
	saltDir := filepath.Join(dir, "salt-dir")
	if err := os.MkdirAll(saltDir, 0o700); err != nil {
		t.Fatal(err)
	}
	badCases := []struct {
		name string
		out  string
		args []string
		want string
	}{
		{
			name: "bad max-size",
			out:  filepath.Join(dir, "bad-max.wt"),
			args: []string{"record", "--upstream", "http://127.0.0.1:1", "--out", filepath.Join(dir, "bad-max.wt"), "--listen", "127.0.0.1:0", "--redact", "mask", "--salt-file", saltDir, "--max-size", "bogus"},
			want: "invalid --max-size",
		},
		{
			name: "non-loopback listen",
			out:  filepath.Join(dir, "bad-listen.wt"),
			args: []string{"record", "--upstream", "http://127.0.0.1:1", "--out", filepath.Join(dir, "bad-listen.wt"), "--listen", "0.0.0.0:0", "--redact", "mask", "--salt-file", saltDir},
			want: "loopback",
		},
		{
			name: "bad upstream scheme",
			out:  filepath.Join(dir, "bad-upstream.wt"),
			args: []string{"record", "--upstream", "ftp://example.test", "--out", filepath.Join(dir, "bad-upstream.wt"), "--listen", "127.0.0.1:0", "--redact", "off", "--salt-file", saltDir},
			want: "unsupported upstream scheme",
		},
		{
			name: "invalid redact mode",
			out:  filepath.Join(dir, "bad-redact.wt"),
			args: []string{"record", "--upstream", "http://127.0.0.1:1", "--out", filepath.Join(dir, "bad-redact.wt"), "--listen", "127.0.0.1:0", "--redact", "bogus", "--salt-file", saltDir},
			want: "invalid redact mode",
		},
	}
	for _, tc := range badCases {
		code, _, errOut := runCLI(t, dir, nil, tc.args...)
		if code != 2 || !strings.Contains(errOut, tc.want) {
			t.Errorf("%s: code=%d stderr=%q want %q", tc.name, code, errOut, tc.want)
		}
		if _, err := os.Stat(tc.out); !os.IsNotExist(err) {
			t.Errorf("%s: invalid record invocation should not create output session, stat err=%v", tc.name, err)
		}
	}
	// Invalid HAR import must not leave an empty output session behind.
	badHAR := filepath.Join(dir, "bad.har")
	if err := os.WriteFile(badHAR, []byte("{not valid json"), 0o600); err != nil {
		t.Fatal(err)
	}
	badHAROut := filepath.Join(dir, "bad-har.wt")
	code, _, errOut := runCLI(t, dir, nil, "record", "--import-har", badHAR, "--out", badHAROut, "--redact", "mask", "--salt-file", saltDir)
	if code != 2 || !strings.Contains(errOut, "import HAR") {
		t.Fatalf("invalid HAR import: code=%d stderr=%q", code, errOut)
	}
	if _, err := os.Stat(badHAROut); !os.IsNotExist(err) {
		t.Fatalf("failed HAR import should remove newly created output session, stat err=%v", err)
	}

	sessionPath, _ := createSessionFile(t, dir, true)
	guardCases := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "slice same path",
			args: []string{"slice", "session.wt", "--out", sessionPath, "--force"},
			want: "must differ",
		},
		{
			name: "sanitize same path",
			args: []string{"sanitize", sessionPath, "--out", sessionPath, "--force", "--regex", "secret"},
			want: "must differ",
		},
		{
			name: "sanitize report overwrites input",
			args: []string{"sanitize", sessionPath, "--out", filepath.Join(dir, "sanitized.wt"), "--report", sessionPath, "--regex", "secret"},
			want: "--report must differ",
		},
		{
			name: "merge output matches input",
			args: []string{"merge", sessionPath, sessionPath, "--out", sessionPath, "--force"},
			want: "must differ",
		},
	}
	for _, tc := range guardCases {
		code, _, errOut := runCLI(t, dir, nil, tc.args...)
		if code != 2 || !strings.Contains(errOut, tc.want) {
			t.Errorf("%s: code=%d stderr=%q want %q", tc.name, code, errOut, tc.want)
		}
	}
	// The source session must remain intact after rejected same-path invocations.
	code, out, errOut := runCLI(t, dir, nil, "analyze", sessionPath, "--json")
	if code != 0 || !strings.Contains(out, `"exchange_count"`) {
		t.Fatalf("source session was damaged by rejected same-path output: code=%d err=%q out=%q", code, errOut, out)
	}
}
