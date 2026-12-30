package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/spf13/pflag"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"wiretwin/internal/chaos"
	"wiretwin/internal/diff"
	"wiretwin/internal/exporter"
	"wiretwin/internal/grpcproto"
	"wiretwin/internal/infer"
	"wiretwin/internal/model"
	"wiretwin/internal/proxy"
	"wiretwin/internal/redact"
	"wiretwin/internal/replay"
	"wiretwin/internal/reqopt"
	"wiretwin/internal/server"
	"wiretwin/internal/shadow"
	"wiretwin/internal/storage"
)

const version = "1.0.0"

type exitErr struct {
	Code   int
	Msg    string
	Silent bool
}

func (e *exitErr) Error() string { return e.Msg }

var errHelp = errors.New("help requested")

const rootHelp = `WireTwin — stateful traffic causal twin & streaming semantic diff engine

Usage:
  wiretwin <command> [flags] [args]

Commands:
  ca init|export        Initialize or export the local MITM root CA
  record                Record HTTP/1.1, HTTP/2, SSE, WebSocket, gRPC traffic (or import HAR)
  analyze               Infer URL clusters, causal graph, FSM and noise fields
  replay                Run the stateful digital-twin replay server with deterministic chaos
  diff                  Replay against target A/B and compute semantic + statistical regression diff
  shadow                Live shadow proxy: mirror traffic asynchronously to a candidate and compare
  export                Generate OpenAPI 3.1, pytest, k6 or noise-rules YAML artifacts
  ui                    Launch the embedded offline Web Studio
  version               Print version

Run "wiretwin <command> --help" for command-specific flags.
Exit codes: 0 = pass, 1 = contract/performance regression, 2 = configuration or runtime error.
`

const recordHelp = `Usage: wiretwin record --out <session.wt> [flags]
  --upstream <url>       Reverse proxy upstream (http://, https://, h2c://). Omit for forward MITM proxy.
  --listen <addr>        Listen address (default 127.0.0.1:8080)
  --out <session.wt>     Output session database (SQLite WAL + Zstd CAS)
  --redact <mode>        hmac (default) | mask | off
  --import-har <file>    Import a HAR 1.2 file instead of proxying
  --name <name>          Session name
  --ca-dir <dir>         MITM CA directory (default ~/.wiretwin/ca)
  --salt-file <file>     HMAC salt file (default ~/.wiretwin/redact.salt)
`

const analyzeHelp = `Usage: wiretwin analyze <session.wt> [flags]
  --rules <file>         Noise rule overrides (.wiretwin-rules.yaml)
  --json                 Print machine-readable JSON
  --junit <file>         Write JUnit analysis report
  --sarif <file>         Write SARIF 2.1.0 analysis report
  --proto <file>         Protobuf .proto file for gRPC semantic decoding (repeatable)
  --proto-dir <dir>      Directory containing .proto files (repeatable)
  --grpc-reflect <url>   Fetch Protobuf descriptors via gRPC Server Reflection (h2c/TLS)
  --session <id>         Session id inside the database (default: latest)
`

const replayHelp = `Usage: wiretwin replay <session.wt> --listen <addr> [flags]
  --listen <addr>        Listen address (default 127.0.0.1:8081)
  --chaos <file>         Chaos YAML configuration
  --seed <int>           Deterministic chaos seed (overrides chaos file; default 42)
  --strict               Return 404 for unknown resource IDs instead of synthesizing
  --header <h>           Extra request header "Name: Value" (repeatable; overrides incoming headers)
  --auth-hook <cmd>      Command printing fresh auth headers (JSON object or "Name: Value" lines)
  --safe-only            Reject mutating methods (GET/HEAD/OPTIONS only, plus --allow-path matches)
  --allow-path <glob>    Path or "METHOD /path" glob allowed in safe-only mode (repeatable)
  --mock-file <file>     Mock response templates YAML (default: session sidecar .wiretwin-mocks.yaml)
  --session <id>         Session id inside the database (default: latest)
`

const diffHelp = `Usage: wiretwin diff <session.wt> --target-a <url> --target-b <url> --report <out> [flags]
  --target-a <url>       Baseline target URL
  --target-b <url>       Candidate target URL
  --report <file>        Report output path ("-" for stdout)
  --format <fmt>         md (default) | json | junit | sarif (inferred from --report extension)
  --rules <file>         Noise rule overrides (.wiretwin-rules.yaml)
  --rounds <n>           Sampling rounds per exchange (default 10)
  --latency-threshold-ms <ms>  P95 latency delta threshold (default 20)
  --ttft-threshold-ms <ms>     P95 TTFT delta threshold (default 20)
  --epsilon <float>      Float tolerance for JSON diff (default 1e-9)
  --timeout <duration>   Per-request timeout (default 15s)
  --header <h>           Extra request header "Name: Value" (repeatable; overrides recorded headers)
  --auth-hook <cmd>      Command printing fresh auth headers (JSON object or "Name: Value" lines)
  --safe-only            Replay only GET/HEAD/OPTIONS exchanges (plus --allow-path matches)
  --allow-path <glob>    Path or "METHOD /path" glob allowed in safe-only mode (repeatable)
  --before-round <cmd>   Shell hook run before each sampling round (env WIRETWIN_ROUND/TARGET_A/TARGET_B)
  --after-round <cmd>    Shell hook run after each sampling round
  --proto <file>         Protobuf .proto file for gRPC semantic diff (repeatable)
  --proto-dir <dir>      Directory containing .proto files (repeatable)
  --grpc-reflect <url>   Fetch Protobuf descriptors via gRPC Server Reflection (h2c/TLS)
  --json                 Also print JSON result to stdout
  --junit <file>         Write JUnit report
  --sarif <file>         Write SARIF 2.1.0 report
  --session <id>         Session id inside the database (default: latest)
`

const exportHelp = `Usage: wiretwin export <session.wt> --format openapi|pytest|k6|rules --out <dir> [flags]
  --format <fmt>         openapi | pytest | k6 | rules
  --out <dir>            Output directory
  --rules <file>         Noise rule overrides (.wiretwin-rules.yaml)
  --session <id>         Session id inside the database (default: latest)
`

const uiHelp = `Usage: wiretwin ui <session.wt> --listen <addr> [flags]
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
  --session <id>         Session id inside the database (default: latest)
`

const shadowHelp = `Usage: wiretwin shadow --primary <url> --candidate <url> --listen <addr> [flags]
  --primary <url>        Primary upstream serving live traffic
  --candidate <url>      Candidate upstream receiving asynchronous mirrored copies
  --listen <addr>        Listen address (default 127.0.0.1:8080)
  --mirror-writes        Also mirror POST/PUT/PATCH/DELETE (default: only GET/HEAD/OPTIONS)
  --sample-rate <0..1>   Fraction of eligible requests mirrored (default 1)
  --timeout <duration>   Per-request upstream timeout (default 10s)
  --max-body-bytes <n>   Maximum body bytes captured/compared (default 8388608)
  --rules <file>         Noise rules YAML
  --header <h>           Extra request header "Name: Value" for both upstreams (repeatable)
  --report <file>        Markdown report path (written on shutdown)
  --json <file>          JSON report path (written on shutdown)
  --fail-on-diff         Exit 1 when active findings were observed
`

const caHelp = `Usage:
  wiretwin ca init [--dir <ca-dir>]
  wiretwin ca export [--dir <ca-dir>] [--out <pem-file>]
`

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Print(rootHelp)
		return 0
	}
	cmd := args[0]
	if cmd == "help" || cmd == "--help" || cmd == "-h" {
		if len(args) > 1 {
			switch args[1] {
			case "record":
				fmt.Print(recordHelp)
			case "analyze":
				fmt.Print(analyzeHelp)
			case "replay":
				fmt.Print(replayHelp)
			case "diff":
				fmt.Print(diffHelp)
			case "shadow":
				fmt.Print(shadowHelp)
			case "export":
				fmt.Print(exportHelp)
			case "ui":
				fmt.Print(uiHelp)
			case "ca":
				fmt.Print(caHelp)
			default:
				fmt.Print(rootHelp)
			}
			return 0
		}
		fmt.Print(rootHelp)
		return 0
	}
	var err error
	switch cmd {
	case "version", "--version":
		fmt.Printf("wiretwin %s (%s/%s)\n", version, runtime.GOOS, runtime.GOARCH)
		return 0
	case "ca":
		err = cmdCA(args[1:])
	case "record":
		err = cmdRecord(args[1:])
	case "analyze":
		err = cmdAnalyze(args[1:])
	case "replay":
		err = cmdReplay(args[1:])
	case "diff":
		err = cmdDiff(args[1:])
	case "shadow":
		err = cmdShadow(args[1:])
	case "export":
		err = cmdExport(args[1:])
	case "ui":
		err = cmdUI(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "wiretwin: unknown command %q\n\n%s", cmd, rootHelp)
		return 2
	}
	if err == nil || errors.Is(err, errHelp) {
		return 0
	}
	var ee *exitErr
	if errors.As(err, &ee) {
		if !ee.Silent && ee.Msg != "" {
			fmt.Fprintln(os.Stderr, ee.Msg)
		}
		return ee.Code
	}
	fmt.Fprintln(os.Stderr, "wiretwin:", err)
	return 2
}

func parseFlags(fs *pflag.FlagSet, args []string, help string) ([]string, error) {
	fs.SetInterspersed(true)
	fs.SortFlags = false
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			fmt.Print(help)
			return nil, errHelp
		}
		return nil, &exitErr{Code: 2, Msg: fmt.Sprintf("wiretwin: %v\n\n%s", err, help)}
	}
	return fs.Args(), nil
}

func openStore(path string) (*storage.Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, &exitErr{Code: 2, Msg: "session path is required"}
	}
	if _, err := os.Stat(path); err != nil {
		return nil, &exitErr{Code: 2, Msg: fmt.Sprintf("session file %q not accessible: %v", path, err)}
	}
	st, err := storage.Open(path)
	if err != nil {
		return nil, &exitErr{Code: 2, Msg: fmt.Sprintf("open session %q: %v", path, err)}
	}
	return st, nil
}

func resolveSession(st *storage.Store, id string) (*model.Session, error) {
	if strings.TrimSpace(id) != "" {
		sess, err := st.GetSession(id)
		if err != nil {
			return nil, &exitErr{Code: 2, Msg: fmt.Sprintf("session %q not found", id)}
		}
		return sess, nil
	}
	sess, err := st.LatestSession()
	if errors.Is(err, storage.ErrNotFound) {
		return nil, &exitErr{Code: 2, Msg: "no session found in database"}
	}
	if err != nil {
		return nil, &exitErr{Code: 2, Msg: err.Error()}
	}
	return sess, nil
}

func listenOrSuggest(addr string) (net.Listener, error) {
	ln, err := net.Listen("tcp", addr)
	if err == nil {
		return ln, nil
	}
	host, portStr, perr := net.SplitHostPort(addr)
	if perr != nil {
		return nil, &exitErr{Code: 2, Msg: fmt.Sprintf("listen %s failed: %v", addr, err)}
	}
	port, _ := strconv.Atoi(portStr)
	suggestion := ""
	for p := port + 1; p <= port+20 && p < 65535; p++ {
		alt := net.JoinHostPort(host, strconv.Itoa(p))
		if l2, e2 := net.Listen("tcp", alt); e2 == nil {
			_ = l2.Close()
			suggestion = alt
			break
		}
	}
	msg := fmt.Sprintf("wiretwin: cannot listen on %s: %v", addr, err)
	if suggestion != "" {
		msg += fmt.Sprintf(" (port occupied; try --listen %s)", suggestion)
	}
	return nil, &exitErr{Code: 2, Msg: msg}
}

func cmdCA(args []string) error {
	if len(args) == 0 {
		return &exitErr{Code: 2, Msg: caHelp}
	}
	sub := args[0]
	if sub == "--help" || sub == "-h" || sub == "help" {
		fmt.Print(caHelp)
		return nil
	}
	fs := pflag.NewFlagSet("ca "+sub, pflag.ContinueOnError)
	dir := fs.String("dir", "", "CA directory")
	out := fs.String("out", "", "export output PEM path")
	rest, err := parseFlags(fs, args[1:], caHelp)
	if err != nil {
		return err
	}
	_ = rest
	switch sub {
	case "init":
		ca, err := proxy.InitCA(*dir)
		if err != nil {
			return &exitErr{Code: 2, Msg: err.Error()}
		}
		fmt.Printf("WireTwin local MITM root CA ready\n  cert:        %s\n  key:         %s\n  fingerprint: %s\n", ca.CertPath(), filepath.Join(ca.Dir, "root-ca-key.pem"), ca.Fingerprint())
		return nil
	case "export":
		ca, err := proxy.LoadCA(*dir)
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("CA not initialized: %v (run `wiretwin ca init` first)", err)}
		}
		target := *out
		if target == "" {
			target = "wiretwin-root-ca.pem"
		}
		if err := ca.Export(target); err != nil {
			return &exitErr{Code: 2, Msg: err.Error()}
		}
		abs, _ := filepath.Abs(target)
		fmt.Printf("Exported MITM root CA to %s\n  fingerprint: %s\n", abs, ca.Fingerprint())
		return nil
	}
	return &exitErr{Code: 2, Msg: caHelp}
}

func cmdRecord(args []string) error {
	fs := pflag.NewFlagSet("record", pflag.ContinueOnError)
	upstream := fs.String("upstream", "", "upstream URL")
	listen := fs.String("listen", "127.0.0.1:8080", "listen address")
	out := fs.String("out", "", "output session path")
	redactMode := fs.String("redact", "hmac", "hmac|mask|off")
	importHAR := fs.String("import-har", "", "HAR file to import")
	name := fs.String("name", "", "session name")
	caDir := fs.String("ca-dir", "", "MITM CA directory")
	saltFile := fs.String("salt-file", "", "HMAC salt file")
	if _, err := parseFlags(fs, args, recordHelp); err != nil {
		return err
	}
	if *out == "" {
		return &exitErr{Code: 2, Msg: "wiretwin record: --out <session.wt> is required"}
	}
	salt, err := redact.LoadOrCreateSalt(*saltFile)
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("load redaction salt: %v", err)}
	}
	red, err := redact.New(*redactMode, salt)
	if err != nil {
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	st, err := storage.Open(*out)
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("open output session: %v", err)}
	}
	defer st.Close()

	if *importHAR != "" {
		sess, err := proxy.ImportHAR(st, *importHAR, red, *name)
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("import HAR: %v", err)}
		}
		a, aerr := infer.AnalyzeAndSave(st, sess.ID, nil)
		if aerr != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("analyze imported session: %v", aerr)}
		}
		fmt.Printf("Imported HAR into session %s (%d exchanges, %d endpoints, %d causal edges)\n  session: %s\n", sess.ID, a.Stats.ExchangeCount, a.Stats.EndpointCount, a.Stats.EdgeCount, *out)
		return nil
	}

	var upstreamURL *url.URL
	if strings.TrimSpace(*upstream) != "" {
		u, err := url.Parse(*upstream)
		if err != nil || u.Host == "" {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("invalid --upstream %q", *upstream)}
		}
		switch u.Scheme {
		case "http", "https", "h2c":
		default:
			return &exitErr{Code: 2, Msg: fmt.Sprintf("unsupported upstream scheme %q (want http, https or h2c)", u.Scheme)}
		}
		upstreamURL = u
	}
	var ca *proxy.CA
	if upstreamURL == nil {
		ca, err = proxy.InitCA(*caDir)
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("init MITM CA: %v", err)}
		}
	}
	sessionName := *name
	if sessionName == "" {
		base := filepath.Base(*out)
		sessionName = strings.TrimSuffix(base, filepath.Ext(base))
	}
	sess, err := st.CreateSession(sessionName, "proxy")
	if err != nil {
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	rec := proxy.NewRecorder(st, sess.ID, upstreamURL, red, proxy.WithCA(ca))
	ln, err := listenOrSuggest(*listen)
	if err != nil {
		return err
	}
	shutdownCh := make(chan struct{})
	var once sync.Once
	triggerShutdown := func() { once.Do(func() { close(shutdownCh) }) }
	mux := http.NewServeMux()
	mux.HandleFunc("/__wiretwin/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok", "session_id": sess.ID, "stats": rec.Stats()})
	})
	mux.HandleFunc("/__wiretwin/stats", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(rec.Stats())
	})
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
		go triggerShutdown()
	})
	mux.Handle("/", rec.Handler())
	srv := &http.Server{Handler: h2c.NewHandler(mux, &http2.Server{}), ReadHeaderTimeout: 15 * time.Second}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, "wiretwin record: server error:", err)
		}
	}()
	modeDesc := "forward MITM proxy"
	if upstreamURL != nil {
		modeDesc = "reverse proxy → " + upstreamURL.String()
	}
	fmt.Printf("WireTwin recording proxy\n  listen:  http://%s\n  mode:    %s\n  session: %s\n  output:  %s\n  redact:  %s\n  stop:    Ctrl+C or POST http://%s/__wiretwin/shutdown\n", ln.Addr().String(), modeDesc, sess.ID, *out, red.Mode(), ln.Addr().String())
	if ca != nil {
		fmt.Printf("  MITM CA: %s\n", ca.CertPath())
	}
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, shutdownSignals()...)
	select {
	case <-sigCh:
	case <-shutdownCh:
	}
	signal.Stop(sigCh)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	_ = srv.Shutdown(ctx)
	cancel()
	rec.Close()
	stats := rec.Stats()
	integrity, _ := st.IntegrityCheck()
	_ = st.Checkpoint()
	fmt.Printf("Recording stopped. Session %s saved to %s (recorded=%v, errors=%v, integrity=%s)\n", sess.ID, *out, stats["recorded"], stats["errors"], integrity)
	return nil
}

func loadProtoSchema(sessionPath string, protoFiles, protoDirs []string, reflectURL string) (*grpcproto.Schema, error) {
	schema, err := grpcproto.Load(sessionPath, protoFiles, protoDirs, reflectURL, 10)
	if err != nil {
		return nil, &exitErr{Code: 2, Msg: fmt.Sprintf("load proto schema: %v", err)}
	}
	return schema, nil
}

func cmdAnalyze(args []string) error {
	fs := pflag.NewFlagSet("analyze", pflag.ContinueOnError)
	rulesFile := fs.String("rules", "", "rules yaml")
	jsonOut := fs.Bool("json", false, "json output")
	junit := fs.String("junit", "", "junit report")
	sarif := fs.String("sarif", "", "sarif report")
	protoFiles := fs.StringArray("proto", nil, "protobuf .proto file (repeatable)")
	protoDirs := fs.StringArray("proto-dir", nil, "directory of .proto files (repeatable)")
	grpcReflect := fs.String("grpc-reflect", "", "gRPC server reflection target URL")
	sessionID := fs.String("session", "", "session id")
	pos, err := parseFlags(fs, args, analyzeHelp)
	if err != nil {
		return err
	}
	if len(pos) < 1 {
		return &exitErr{Code: 2, Msg: "wiretwin analyze: <session.wt> is required\n\n" + analyzeHelp}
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
	a, err := infer.AnalyzeAndSaveWithOptions(st, sess.ID, rules, infer.AnalyzeOptions{ProtoSchema: schema})
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("analyze: %v", err)}
	}
	if *junit != "" {
		if err := os.WriteFile(*junit, diff.RenderAnalysisJUnit(a), 0o644); err != nil {
			return &exitErr{Code: 2, Msg: err.Error()}
		}
	}
	if *sarif != "" {
		b, err := diff.RenderAnalysisSARIF(a)
		if err != nil {
			return &exitErr{Code: 2, Msg: err.Error()}
		}
		if err := os.WriteFile(*sarif, b, 0o644); err != nil {
			return &exitErr{Code: 2, Msg: err.Error()}
		}
	}
	if *jsonOut {
		b, _ := json.MarshalIndent(a, "", "  ")
		fmt.Println(string(b))
		return nil
	}
	fmt.Printf("WireTwin analysis · session %s (%s)\n", sess.Name, sess.ID)
	fmt.Printf("  exchanges: %d · endpoints: %d · causal edges: %d\n", a.Stats.ExchangeCount, a.Stats.EndpointCount, a.Stats.EdgeCount)
	fmt.Printf("  latency: avg %.2fms · p95 %.2fms\n", a.Stats.AvgLatencyMs, a.Stats.P95LatencyMs)
	fmt.Printf("  FSM: %d states · %d transitions · %d guarded cycles · %d broken self-loops\n", a.Stats.StateCount, a.Stats.TransitionCount, a.Stats.CycleCount, len(a.FSM.BrokenEdges))
	fmt.Println("  endpoints:")
	for _, ep := range a.Endpoints {
		fmt.Printf("    %-6s %-48s %3d reqs  statuses=%v  proto=%s\n", ep.Method, ep.Template, ep.Count, ep.StatusCodes, ep.Protocol)
	}
	fmt.Printf("  noise fields: %d", len(a.Noise.Fields))
	if len(a.Noise.Headers) > 0 {
		fmt.Printf(" · dynamic headers: %s", strings.Join(a.Noise.Headers, ", "))
	}
	fmt.Println()
	for _, nf := range a.Noise.Fields {
		fmt.Printf("    ~ %-38s %s (%s)\n", nf.Path, nf.Reason, nf.Kind)
	}
	return nil
}

func cmdReplay(args []string) error {
	fs := pflag.NewFlagSet("replay", pflag.ContinueOnError)
	listen := fs.String("listen", "127.0.0.1:8081", "listen address")
	chaosFile := fs.String("chaos", "", "chaos yaml")
	seed := fs.Int64("seed", 42, "chaos seed")
	strict := fs.Bool("strict", false, "strict unknown IDs")
	headerFlags := fs.StringArray("header", nil, "extra request header")
	authHook := fs.String("auth-hook", "", "auth hook command")
	safeOnly := fs.Bool("safe-only", false, "reject mutating methods")
	allowPaths := fs.StringArray("allow-path", nil, "allowed path patterns in safe-only mode")
	mockFile := fs.String("mock-file", "", "mock response templates YAML")
	sessionID := fs.String("session", "", "session id")
	pos, err := parseFlags(fs, args, replayHelp)
	if err != nil {
		return err
	}
	if len(pos) < 1 {
		return &exitErr{Code: 2, Msg: "wiretwin replay: <session.wt> is required\n\n" + replayHelp}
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
	hs := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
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

func inferFormat(report, explicit string) (string, error) {
	f := strings.ToLower(strings.TrimSpace(explicit))
	if f == "" {
		switch strings.ToLower(filepath.Ext(report)) {
		case ".json":
			f = "json"
		case ".xml":
			f = "junit"
		case ".sarif":
			f = "sarif"
		default:
			f = "md"
		}
	}
	switch f {
	case "md", "markdown", "json", "junit", "xml", "sarif":
		return f, nil
	}
	return "", &exitErr{Code: 2, Msg: fmt.Sprintf("unsupported report format %q (want md, json, junit or sarif)", explicit)}
}

func cmdDiff(args []string) error {
	fs := pflag.NewFlagSet("diff", pflag.ContinueOnError)
	targetA := fs.String("target-a", "", "baseline target")
	targetB := fs.String("target-b", "", "candidate target")
	report := fs.String("report", "", "report path")
	format := fs.String("format", "", "report format")
	rulesFile := fs.String("rules", "", "rules yaml")
	jsonOut := fs.Bool("json", false, "print json")
	junit := fs.String("junit", "", "junit file")
	sarif := fs.String("sarif", "", "sarif file")
	rounds := fs.Int("rounds", 10, "rounds")
	latTh := fs.Float64("latency-threshold-ms", 20, "p95 latency threshold ms")
	ttftTh := fs.Float64("ttft-threshold-ms", 20, "p95 ttft threshold ms")
	epsilon := fs.Float64("epsilon", 1e-9, "float epsilon")
	timeout := fs.Duration("timeout", 15*time.Second, "request timeout")
	headerFlags := fs.StringArray("header", nil, "extra request header")
	authHook := fs.String("auth-hook", "", "auth hook command")
	safeOnly := fs.Bool("safe-only", false, "replay only read-only exchanges")
	allowPaths := fs.StringArray("allow-path", nil, "allowed path patterns in safe-only mode")
	beforeRound := fs.String("before-round", "", "hook before each round")
	afterRound := fs.String("after-round", "", "hook after each round")
	protoFiles := fs.StringArray("proto", nil, "protobuf .proto file (repeatable)")
	protoDirs := fs.StringArray("proto-dir", nil, "directory of .proto files (repeatable)")
	grpcReflect := fs.String("grpc-reflect", "", "gRPC server reflection target URL")
	sessionID := fs.String("session", "", "session id")
	pos, err := parseFlags(fs, args, diffHelp)
	if err != nil {
		return err
	}
	if len(pos) < 1 {
		return &exitErr{Code: 2, Msg: "wiretwin diff: <session.wt> is required\n\n" + diffHelp}
	}
	if *targetA == "" || *targetB == "" {
		return &exitErr{Code: 2, Msg: "wiretwin diff: --target-a and --target-b are required"}
	}
	if *report == "" {
		return &exitErr{Code: 2, Msg: "wiretwin diff: --report <out> is required (use '-' for stdout)"}
	}
	fmtName, err := inferFormat(*report, *format)
	if err != nil {
		return err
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
	extraHeaders, err := reqopt.ResolveHeaders(*headerFlags, *authHook, 30*time.Second)
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("resolve request headers: %v", err)}
	}
	schema, err := loadProtoSchema(pos[0], *protoFiles, *protoDirs, *grpcReflect)
	if err != nil {
		return err
	}
	res, err := diff.Run(st, sess.ID, diff.Options{
		SessionID: sess.ID, TargetA: *targetA, TargetB: *targetB, Rounds: *rounds,
		LatencyThresholdMs: *latTh, TTFTThresholdMs: *ttftTh, Epsilon: *epsilon, Timeout: *timeout, Rules: rules,
		ExtraHeaders: extraHeaders, SafeOnly: *safeOnly, AllowPaths: *allowPaths,
		BeforeRound: *beforeRound, AfterRound: *afterRound, ProtoSchema: schema,
	})
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("diff failed: %v", err)}
	}
	data, err := diff.RenderReport(res, fmtName)
	if err != nil {
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	if *report == "-" {
		_, _ = os.Stdout.Write(data)
		if len(data) > 0 && data[len(data)-1] != '\n' {
			fmt.Println()
		}
	} else {
		if dir := filepath.Dir(*report); dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return &exitErr{Code: 2, Msg: err.Error()}
			}
		}
		if err := os.WriteFile(*report, data, 0o644); err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("write report: %v", err)}
		}
	}
	if *junit != "" {
		if err := os.WriteFile(*junit, diff.RenderJUnit(res), 0o644); err != nil {
			return &exitErr{Code: 2, Msg: err.Error()}
		}
	}
	if *sarif != "" {
		b, err := diff.RenderSARIF(res)
		if err != nil {
			return &exitErr{Code: 2, Msg: err.Error()}
		}
		if err := os.WriteFile(*sarif, b, 0o644); err != nil {
			return &exitErr{Code: 2, Msg: err.Error()}
		}
	}
	if *jsonOut {
		b, _ := json.MarshalIndent(res, "", "  ")
		fmt.Println(string(b))
	} else {
		s := res.Summary
		fmt.Printf("WireTwin semantic diff · session %s\n  targets: %s → %s · rounds=%d\n  regressions=%d (breaking=%d, type_drifts=%d, schema_breaks=%d, value_changes=%d, latency=%d, ttft=%d)\n  noise_masked=%d · health=%d/100 · exit_code=%d\n  report: %s (%s)\n", sess.Name, *targetA, *targetB, res.Rounds, s.Regressions, s.Breaking, s.TypeDrifts, s.SchemaBreaks, s.ValueChanges, s.LatencyRegressions, s.TTFTRegressions, s.NoiseMasked, s.HealthScore, s.ExitCode, *report, fmtName)
		for _, f := range res.Findings {
			fmt.Printf("  %s #%d %s %s — %s\n", f.Badge, f.ExchangeSeq, f.Method, f.Path, f.Message)
		}
	}
	if res.Summary.Regressions > 0 {
		return &exitErr{Code: 1, Silent: true}
	}
	return nil
}

func cmdShadow(args []string) error {
	fs := pflag.NewFlagSet("shadow", pflag.ContinueOnError)
	primary := fs.String("primary", "", "primary upstream URL")
	candidate := fs.String("candidate", "", "candidate upstream URL")
	listen := fs.String("listen", "127.0.0.1:8080", "listen address")
	mirrorWrites := fs.Bool("mirror-writes", false, "mirror mutating methods")
	sampleRate := fs.Float64("sample-rate", 1, "mirror sampling rate 0..1")
	timeout := fs.Duration("timeout", 10*time.Second, "upstream timeout")
	maxBody := fs.Int64("max-body-bytes", 8<<20, "maximum body bytes")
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
		ReportPath: *report, JSONPath: *jsonPath, FailOnDiff: *failOnDiff,
	})
	if err != nil {
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	ln, err := listenOrSuggest(*listen)
	if err != nil {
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
	hs := &http.Server{Handler: mux, ReadHeaderTimeout: 15 * time.Second}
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

func cmdExport(args []string) error {
	fs := pflag.NewFlagSet("export", pflag.ContinueOnError)
	format := fs.String("format", "", "openapi|pytest|k6|rules")
	outDir := fs.String("out", "", "output dir")
	rulesFile := fs.String("rules", "", "rules yaml")
	sessionID := fs.String("session", "", "session id")
	pos, err := parseFlags(fs, args, exportHelp)
	if err != nil {
		return err
	}
	if len(pos) < 1 {
		return &exitErr{Code: 2, Msg: "wiretwin export: <session.wt> is required\n\n" + exportHelp}
	}
	if *format == "" || *outDir == "" {
		return &exitErr{Code: 2, Msg: "wiretwin export: --format and --out are required"}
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
	a, err := st.GetAnalysis(sess.ID)
	if err != nil {
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	if a == nil {
		a, err = infer.AnalyzeAndSave(st, sess.ID, rules)
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("analyze: %v", err)}
		}
	}
	files, err := exporter.GenerateFiles(st, sess.ID, a, rules, strings.ToLower(*format))
	if err != nil {
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	written, err := exporter.WriteFiles(files, *outDir)
	if err != nil {
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	fmt.Printf("Exported %s artifacts for session %s:\n", strings.ToLower(*format), sess.Name)
	for _, w := range written {
		fmt.Printf("  %s\n", w)
	}
	return nil
}

func cmdUI(args []string) error {
	fs := pflag.NewFlagSet("ui", pflag.ContinueOnError)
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
	sessionID := fs.String("session", "", "session id")
	pos, err := parseFlags(fs, args, uiHelp)
	if err != nil {
		return err
	}
	if len(pos) < 1 {
		return &exitErr{Code: 2, Msg: "wiretwin ui: <session.wt> is required\n\n" + uiHelp}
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
	studio, err := server.New(st, server.Options{
		SessionID: sess.ID, TargetA: *targetA, TargetB: *targetB, Rounds: *rounds, Rules: rules,
		LatencyThresholdMs: *latTh, TTFTThresholdMs: *ttftTh, NoReplay: *noReplay, ProtoSchema: schema,
		SessionPath: pos[0], MockFile: *mockFile, SessionDirs: *sessionDirs,
		ProtoFiles: *protoFiles, ProtoDirs: *protoDirs, ReflectURL: *grpcReflect,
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

func openBrowser(u string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	_ = cmd.Start()
}
