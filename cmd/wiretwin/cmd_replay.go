package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"time"

	"github.com/spf13/pflag"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"github.com/n44897162-eng/wiretwin/internal/chaos"
	"github.com/n44897162-eng/wiretwin/internal/netguard"
	"github.com/n44897162-eng/wiretwin/internal/replay"
	"github.com/n44897162-eng/wiretwin/internal/reqopt"
)

const replayHelp = `Usage: wiretwin replay <session.wt> --listen <addr> [flags]
  --config <file>        Project config YAML (default: auto-discover wiretwin.yaml)
  --listen <addr>        Listen address (default 127.0.0.1:8081)
  --chaos <file>         Chaos YAML configuration
  --seed <int>           Deterministic chaos seed (overrides chaos file; default 42)
  --strict               Return 404 for unknown resource IDs instead of synthesizing
  --header <h>           Extra request header "Name: Value" (repeatable; overrides incoming headers)
  --auth-hook <cmd>      Command printing fresh auth headers (JSON object or "Name: Value" lines)
  --safe-only            Reject mutating methods (GET/HEAD/OPTIONS only, plus --allow-path matches)
  --allow-path <glob>    Path or "METHOD /path" glob allowed in safe-only mode (repeatable)
  --mock-file <file>     Mock response templates YAML (default: session sidecar .wiretwin-mocks.yaml)
  --auth-token <token>   Require Bearer/header token on all endpoints
  --allow-insecure-remote  Allow non-loopback listen without auth token
  --session <id>         Session id inside the database (default: latest)
`

func cmdReplay(args []string) error {
	fs := pflag.NewFlagSet("replay", pflag.ContinueOnError)
	cfgFile := fs.String("config", "", "project config yaml (default: auto-discover wiretwin.yaml)")
	listen := fs.String("listen", "127.0.0.1:8081", "listen address")
	chaosFile := fs.String("chaos", "", "chaos yaml")
	seed := fs.Int64("seed", 42, "chaos seed")
	strict := fs.Bool("strict", false, "strict unknown IDs")
	headerFlags := fs.StringArray("header", nil, "extra request header")
	authHook := fs.String("auth-hook", "", "auth hook command")
	safeOnly := fs.Bool("safe-only", false, "reject mutating methods")
	allowPaths := fs.StringArray("allow-path", nil, "allowed path patterns in safe-only mode")
	mockFile := fs.String("mock-file", "", "mock response templates YAML")
	authToken := fs.String("auth-token", "", "require Bearer/header token on all endpoints")
	allowInsecure := fs.Bool("allow-insecure-remote", false, "allow non-loopback listen without auth token")
	sessionID := fs.String("session", "", "session id")
	pos, err := parseFlags(fs, args, replayHelp)
	if err != nil {
		return err
	}
	pcfg, err := loadProjectConfig(*cfgFile)
	if err != nil {
		return err
	}
	if !fs.Changed("header") && len(pcfg.Headers) > 0 {
		*headerFlags = pcfg.Headers
	}
	if !fs.Changed("auth-hook") && pcfg.AuthHook != "" {
		*authHook = pcfg.AuthHook
	}
	if !fs.Changed("safe-only") && pcfg.SafeOnly {
		*safeOnly = true
	}
	if !fs.Changed("allow-path") && len(pcfg.AllowPaths) > 0 {
		*allowPaths = pcfg.AllowPaths
	}
	if !fs.Changed("mock-file") && pcfg.MockFile != "" {
		*mockFile = pcfg.MockFile
	}
	if len(pos) < 1 && pcfg.Session != "" {
		pos = []string{pcfg.Session}
	}
	if len(pos) < 1 {
		return &exitErr{Code: 2, Msg: "wiretwin replay: <session.wt> is required\n\n" + replayHelp}
	}
	if err := netguard.ValidateListen(*listen, *authToken, *allowInsecure); err != nil {
		return &exitErr{Code: 2, Msg: "wiretwin replay: " + err.Error()}
	}
	st, err := openStore(pos[0])
	if err != nil {
		return err
	}
	defer st.Close()
	sess, err := resolveSession(st, *sessionID)
	if err != nil {
		return err
	}
	cfg := chaos.DefaultConfig(42)
	if *chaosFile != "" {
		cfg, err = chaos.LoadConfigFile(*chaosFile)
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("load chaos config: %v", err)}
		}
	}
	if fs.Changed("seed") || *chaosFile == "" {
		cfg.Seed = *seed
	}
	if cfg.Seed == 0 {
		cfg.Seed = 42
	}
	extraHeaders, err := reqopt.ResolveHeaders(*headerFlags, *authHook, 30*time.Second)
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("resolve request headers: %v", err)}
	}
	mocks, _, mockErr := replay.DiscoverMocks(*mockFile, pos[0])
	if mockErr != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("load mocks: %v", mockErr)}
	}
	srv, err := replay.NewServerWithOptions(st, sess.ID, cfg, replay.Options{
		Strict: *strict, ExtraHeaders: extraHeaders, SafeOnly: *safeOnly, AllowPaths: *allowPaths, Mocks: mocks,
	})
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("init replay: %v", err)}
	}
	ln, err := listenOrSuggest(*listen)
	if err != nil {
		return err
	}
	shutdownCh := make(chan struct{})
	var once sync.Once
	trigger := func() { once.Do(func() { close(shutdownCh) }) }
	srv.SetShutdown(trigger)
	replayHandler := h2c.NewHandler(netguard.WrapAuth(srv.Handler(), *authToken), &http2.Server{})
	hs := &http.Server{Handler: replayHandler, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, "wiretwin replay: server error:", err)
		}
	}()
	cfgNow := srv.ChaosConfig()
	fmt.Printf("WireTwin stateful replay server\n  listen:  http://%s\n  session: %s (%s)\n  seed:    %d (deterministic chaos)\n  chaos:   enabled=%v status_rate=%.2f utf8_split=%.2f jitter=%.1fms long_tail=%.2f/%.0fms tcp_cut=%.2f bandwidth=%.0fkbps clock_skew=%dms\n  strict:  %v · safe-only: %v · header overrides: %d\n  admin:   GET /__wiretwin/telemetry · GET/PUT /__wiretwin/chaos · GET /__wiretwin/trace · POST /__wiretwin/shutdown\n", ln.Addr().String(), sess.Name, sess.ID, cfgNow.Seed, cfgNow.Enabled, cfgNow.StatusRate, cfgNow.UTF8SplitRate, cfgNow.JitterMs, cfgNow.LongTailRate, cfgNow.LongTailMs, cfgNow.TCPCutRate, cfgNow.BandwidthKbps, cfgNow.ClockSkewMs, *strict, *safeOnly, len(extraHeaders))
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, shutdownSignals()...)
	select {
	case <-sigCh:
	case <-shutdownCh:
	}
	signal.Stop(sigCh)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	_ = hs.Shutdown(ctx)
	cancel()
	snap := srv.Telemetry().Snapshot()
	integrity, _ := st.IntegrityCheck()
	_ = st.Checkpoint()
	fmt.Printf("Replay stopped. Requests served: %d · integrity=%s\n", snap.Total, integrity)
	return nil
}
