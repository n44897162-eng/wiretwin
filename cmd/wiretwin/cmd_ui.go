package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/spf13/pflag"

	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/netguard"
	"github.com/n44897162-eng/wiretwin/internal/server"
)

const uiHelp = `Usage: wiretwin ui <session.wt> --listen <addr> [flags]
  --config <file>        Project config YAML (default: auto-discover wiretwin.yaml)
  --listen <addr>        Listen address (default 127.0.0.1:8090)
  --open                 Open the Studio in the default browser
  --target-a <url>       Baseline target URL for Diff Studio
  --target-b <url>       Candidate target URL for Diff Studio
  --rounds <n>           Diff sampling rounds (default 10)
  --rules <file>         Noise rule overrides (.wiretwin-rules.yaml)
  --latency-threshold-ms <ms>  P95 latency delta threshold (default 20)
  --ttft-threshold-ms <ms>     P95 TTFT delta threshold (default 20)
  --proto <file>         Protobuf .proto file for gRPC decoding (repeatable)
  --proto-dir <dir>      Directory containing .proto files (repeatable)
  --grpc-reflect <url>   Fetch Protobuf descriptors via gRPC Server Reflection (h2c/TLS)
  --mock-file <file>     Mock response templates YAML (default: session sidecar)
  --session-dir <dir>    Extra directory scanned for .wt sessions (repeatable)
  --no-replay            Do not auto-start the embedded replay server
  --auth-token <token>   Require Bearer/header token on API/WS endpoints
  --allow-insecure-remote  Allow non-loopback listen without auth token
  --trend-db <file>      Baseline history SQLite database
  --pricing <file>       Custom LLM model pricing YAML/JSON file
  --session <id>         Session id inside the database (default: latest)
`

func cmdUI(args []string) error {
	fs := pflag.NewFlagSet("ui", pflag.ContinueOnError)
	cfgFile := fs.String("config", "", "project config yaml (default: auto-discover wiretwin.yaml)")
	listen := fs.String("listen", "127.0.0.1:8090", "listen address")
	open := fs.Bool("open", false, "open browser")
	targetA := fs.String("target-a", "", "baseline target")
	targetB := fs.String("target-b", "", "candidate target")
	rounds := fs.Int("rounds", 10, "diff rounds")
	rulesFile := fs.String("rules", "", "rules yaml")
	latTh := fs.Float64("latency-threshold-ms", 20, "p95 latency threshold ms")
	ttftTh := fs.Float64("ttft-threshold-ms", 20, "p95 ttft threshold ms")
	noReplay := fs.Bool("no-replay", false, "disable embedded replay")
	protoFiles := fs.StringArray("proto", nil, "protobuf .proto file (repeatable)")
	protoDirs := fs.StringArray("proto-dir", nil, "directory of .proto files (repeatable)")
	grpcReflect := fs.String("grpc-reflect", "", "gRPC server reflection target URL")
	mockFile := fs.String("mock-file", "", "mock response templates YAML (default: session sidecar)")
	sessionDirs := fs.StringArray("session-dir", nil, "additional directories to scan for .wt sessions")
	authToken := fs.String("auth-token", "", "require Bearer/header token on API/WS endpoints")
	allowInsecure := fs.Bool("allow-insecure-remote", false, "allow non-loopback listen without auth token")
	trendDB := fs.String("trend-db", "", "baseline history SQLite database")
	pricingFile := fs.String("pricing", "", "custom LLM pricing YAML/JSON file")
	sessionID := fs.String("session", "", "session id")
	pos, err := parseFlags(fs, args, uiHelp)
	if err != nil {
		return err
	}
	pcfg, err := loadProjectConfig(*cfgFile)
	if err != nil {
		return err
	}
	if !fs.Changed("target-a") && pcfg.TargetA != "" {
		*targetA = pcfg.TargetA
	}
	if !fs.Changed("target-b") && pcfg.TargetB != "" {
		*targetB = pcfg.TargetB
	}
	if !fs.Changed("rounds") && pcfg.Rounds > 0 {
		*rounds = pcfg.Rounds
	}
	if !fs.Changed("rules") && pcfg.Rules != "" {
		*rulesFile = pcfg.Rules
	}
	if !fs.Changed("latency-threshold-ms") && pcfg.LatencyThresholdMs > 0 {
		*latTh = pcfg.LatencyThresholdMs
	}
	if !fs.Changed("ttft-threshold-ms") && pcfg.TTFTThresholdMs > 0 {
		*ttftTh = pcfg.TTFTThresholdMs
	}
	if !fs.Changed("proto") && len(pcfg.Proto) > 0 {
		*protoFiles = pcfg.Proto
	}
	if !fs.Changed("proto-dir") && len(pcfg.ProtoDirs) > 0 {
		*protoDirs = pcfg.ProtoDirs
	}
	if !fs.Changed("grpc-reflect") && pcfg.GRPCReflect != "" {
		*grpcReflect = pcfg.GRPCReflect
	}
	if !fs.Changed("mock-file") && pcfg.MockFile != "" {
		*mockFile = pcfg.MockFile
	}
	if !fs.Changed("session-dir") && len(pcfg.SessionDirs) > 0 {
		*sessionDirs = pcfg.SessionDirs
	}
	if !fs.Changed("trend-db") && pcfg.TrendDB != "" {
		*trendDB = pcfg.TrendDB
	}
	if len(pos) < 1 && pcfg.Session != "" {
		pos = []string{pcfg.Session}
	}
	if len(pos) < 1 {
		return &exitErr{Code: 2, Msg: "wiretwin ui: <session.wt> is required\n\n" + uiHelp}
	}
	if *rounds < 1 || *rounds > 50 {
		return &exitErr{Code: 2, Msg: "wiretwin ui: --rounds must be between 1 and 50"}
	}
	if err := netguard.ValidateListen(*listen, *authToken, *allowInsecure); err != nil {
		return &exitErr{Code: 2, Msg: "wiretwin ui: " + err.Error()}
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
	rules, err := diff.DiscoverRules(*rulesFile, pos[0])
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("load rules: %v", err)}
	}
	schema, err := loadProtoSchema(pos[0], *protoFiles, *protoDirs, *grpcReflect)
	if err != nil {
		return err
	}
	pricing, err := resolveLLMPricing(*pricingFile, pcfg)
	if err != nil {
		return err
	}
	studio, err := server.New(st, server.Options{
		SessionID: sess.ID, TargetA: *targetA, TargetB: *targetB, Rounds: *rounds, Rules: rules,
		LatencyThresholdMs: *latTh, TTFTThresholdMs: *ttftTh, NoReplay: *noReplay, ProtoSchema: schema,
		SessionPath: pos[0], MockFile: *mockFile, SessionDirs: *sessionDirs,
		ProtoFiles: *protoFiles, ProtoDirs: *protoDirs, ReflectURL: *grpcReflect,
		AuthToken: *authToken, TrendDB: *trendDB, LLMPricing: pricing,
	})
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("start studio: %v", err)}
	}
	defer studio.Close()
	ln, err := listenOrSuggest(*listen)
	if err != nil {
		return err
	}
	hs := &http.Server{Handler: studio.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, "wiretwin ui: server error:", err)
		}
	}()
	uiURL := "http://" + ln.Addr().String()
	fmt.Printf("WireTwin Web Studio\n  url:     %s\n  session: %s (%s)\n  stop:    Ctrl+C\n", uiURL, sess.Name, sess.ID)
	if *open {
		openBrowser(uiURL)
	}
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, shutdownSignals()...)
	<-sigCh
	signal.Stop(sigCh)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	_ = hs.Shutdown(ctx)
	cancel()
	studio.Close()
	integrity, _ := st.IntegrityCheck()
	_ = st.Checkpoint()
	fmt.Printf("Studio stopped. Session integrity=%s\n", integrity)
	return nil
}
