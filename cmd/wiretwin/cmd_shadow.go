package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"

	"github.com/spf13/pflag"

	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/netguard"
	"github.com/n44897162-eng/wiretwin/internal/reqopt"
	"github.com/n44897162-eng/wiretwin/internal/shadow"
)

const shadowHelp = `Usage: wiretwin shadow --primary <url> --candidate <url> --listen <addr> [flags]
  --primary <url>        Primary upstream serving live traffic
  --candidate <url>      Candidate upstream receiving asynchronous mirrored copies
  --listen <addr>        Listen address (default 127.0.0.1:8080)
  --mirror-writes        Also mirror POST/PUT/PATCH/DELETE (default: only GET/HEAD/OPTIONS)
  --sample-rate <0..1>   Fraction of eligible requests mirrored (default 1)
  --timeout <duration>   Per-request upstream timeout (default 10s)
  --max-body-bytes <n>   Maximum body bytes captured/compared (default 8388608)
  --max-inflight <n>     Maximum concurrent candidate mirror requests (default 4)
  --max-queue <n>        Maximum queued mirror requests (default 512)
  --drop-policy <p>      Queue overflow policy: newest|oldest (default newest)
  --rules <file>         Noise rules YAML
  --header <h>           Extra request header "Name: Value" for both upstreams (repeatable)
  --report <file>        Markdown report path (written on shutdown)
  --json <file>          JSON report path (written on shutdown)
  --auth-token <token>   Require Bearer/header token on all endpoints
  --allow-insecure-remote  Allow non-loopback listen without auth token
  --fail-on-diff         Exit 1 when active findings were observed
`

func cmdShadow(args []string) error {
	fs := pflag.NewFlagSet("shadow", pflag.ContinueOnError)
	primary := fs.String("primary", "", "primary upstream URL")
	candidate := fs.String("candidate", "", "candidate upstream URL")
	listen := fs.String("listen", "127.0.0.1:8080", "listen address")
	mirrorWrites := fs.Bool("mirror-writes", false, "mirror mutating methods")
	sampleRate := fs.Float64("sample-rate", 1, "mirror sampling rate 0..1")
	timeout := fs.Duration("timeout", 10*time.Second, "upstream timeout")
	maxBody := fs.Int64("max-body-bytes", 8<<20, "maximum body bytes")
	maxInflight := fs.Int("max-inflight", 4, "maximum concurrent candidate mirror requests")
	maxQueue := fs.Int("max-queue", 512, "maximum queued mirror requests")
	dropPolicy := fs.String("drop-policy", "newest", "queue overflow policy: newest|oldest")
	authToken := fs.String("auth-token", "", "require Bearer/header token on all endpoints")
	allowInsecure := fs.Bool("allow-insecure-remote", false, "allow non-loopback listen without auth token")
	rulesFile := fs.String("rules", "", "noise rules YAML")
	headerFlags := fs.StringArray("header", nil, "extra request header")
	report := fs.String("report", "", "markdown report path")
	jsonPath := fs.String("json", "", "json report path")
	failOnDiff := fs.Bool("fail-on-diff", false, "exit 1 when active findings exist")
	pos, err := parseFlags(fs, args, shadowHelp)
	if err != nil {
		return err
	}
	_ = pos
	if strings.TrimSpace(*primary) == "" || strings.TrimSpace(*candidate) == "" {
		return &exitErr{Code: 2, Msg: "wiretwin shadow: --primary and --candidate are required\n\n" + shadowHelp}
	}
	if err := netguard.ValidateListen(*listen, *authToken, *allowInsecure); err != nil {
		return &exitErr{Code: 2, Msg: "wiretwin shadow: " + err.Error()}
	}
	rules, err := diff.DiscoverRules(*rulesFile, "")
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("load rules: %v", err)}
	}
	extraHeaders, err := reqopt.ResolveHeaders(*headerFlags, "", 30*time.Second)
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("resolve request headers: %v", err)}
	}
	proxySrv, err := shadow.New(shadow.Config{
		PrimaryURL: *primary, CandidateURL: *candidate, MirrorWrites: *mirrorWrites, SampleRate: *sampleRate,
		Timeout: *timeout, MaxBodyBytes: *maxBody, Rules: rules, ExtraHeaders: extraHeaders,
		MaxInflight: *maxInflight, MaxQueue: *maxQueue, DropPolicy: *dropPolicy,
		ReportPath: *report, JSONPath: *jsonPath, FailOnDiff: *failOnDiff,
	})
	if err != nil {
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	ln, err := listenOrSuggest(*listen)
	if err != nil {
		proxySrv.Close()
		return err
	}
	shutdownCh := make(chan struct{})
	var once sync.Once
	trigger := func() { once.Do(func() { close(shutdownCh) }) }
	mux := http.NewServeMux()
	mux.HandleFunc("/__wiretwin/shutdown", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST required", http.StatusMethodNotAllowed)
			return
		}
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
			http.Error(w, "local only", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"shutting_down"}`))
		go trigger()
	})
	mux.HandleFunc("/__wiretwin/shadow/shutdown", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST required", http.StatusMethodNotAllowed)
			return
		}
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
			http.Error(w, "local only", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"shutting_down"}`))
		go trigger()
	})
	mux.Handle("/", proxySrv.Handler())
	hs := &http.Server{Handler: netguard.WrapAuth(mux, *authToken), ReadHeaderTimeout: 15 * time.Second}
	go func() {
		if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, "wiretwin shadow: server error:", err)
		}
	}()
	fmt.Printf("WireTwin live shadow diff\n  listen:    http://%s\n  primary:   %s\n  candidate: %s\n  mirror-writes: %v · sample-rate: %.2f\n  admin:     GET /__wiretwin/shadow/health|stats|findings|report · POST /__wiretwin/shutdown\n", ln.Addr().String(), *primary, *candidate, *mirrorWrites, *sampleRate)
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, shutdownSignals()...)
	select {
	case <-sigCh:
	case <-shutdownCh:
	}
	signal.Stop(sigCh)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	_ = hs.Shutdown(ctx)
	cancel()
	proxySrv.Close()
	if err := proxySrv.WriteReports(); err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("write shadow report: %v", err)}
	}
	snap := proxySrv.Snapshot()
	fmt.Printf("Shadow stopped. forwarded=%d mirrored=%d compared=%d active_findings=%d noise_masked=%d\n", snap.Summary.RequestsForwarded, snap.Summary.Mirrored, snap.Summary.Compared, snap.Summary.ActiveFindings, snap.Summary.NoiseMasked)
	if *failOnDiff && snap.Summary.ActiveFindings > 0 {
		return &exitErr{Code: 1, Silent: true}
	}
	return nil
}
