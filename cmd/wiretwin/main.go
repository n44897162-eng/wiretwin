package main

import (
	"context"
	"crypto/tls"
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

	"github.com/n44897162-eng/wiretwin/internal/chaos"
	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/exporter"
	"github.com/n44897162-eng/wiretwin/internal/grpcproto"
	"github.com/n44897162-eng/wiretwin/internal/infer"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/netguard"
	"github.com/n44897162-eng/wiretwin/internal/notify"
	"github.com/n44897162-eng/wiretwin/internal/proxy"
	"github.com/n44897162-eng/wiretwin/internal/redact"
	"github.com/n44897162-eng/wiretwin/internal/replay"
	"github.com/n44897162-eng/wiretwin/internal/reqopt"
	"github.com/n44897162-eng/wiretwin/internal/server"
	"github.com/n44897162-eng/wiretwin/internal/sessionops"
	"github.com/n44897162-eng/wiretwin/internal/shadow"
	"github.com/n44897162-eng/wiretwin/internal/storage"
	"github.com/n44897162-eng/wiretwin/internal/trend"
)

var (
	version   = "1.0.0"
	commit    = "none"
	buildDate = "unknown"
)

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
  baseline              Record diff runs into a trend SQLite DB and check consecutive degradation
  shadow                Live shadow proxy: mirror traffic asynchronously to a candidate and compare
  slice                 Extract selected exchanges (with optional causal closure) into a new session
  sanitize              Apply custom regex/JSONPath redaction rules and audit secrets/PII leaks
  merge                 Merge multiple sessions chronologically into one session
  export                Generate OpenAPI 3.1, pytest, k6, Postman or noise-rules YAML artifacts
  ui                    Launch the embedded offline Web Studio
  demo                  Launch a zero-setup interactive demo (record → analyze → diff → Studio)
  mcp                   Start the built-in stdio MCP server for AI agents
  completion            Generate shell completion scripts (bash, zsh, powershell, fish)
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
  --import-postman <file>  Import a Postman Collection v2.1 JSON file instead of proxying
  --name <name>          Session name
  --ca-dir <dir>         MITM CA directory (default ~/.wiretwin/ca)
  --salt-file <file>     HMAC salt file (default ~/.wiretwin/redact.salt)
  --max-size <size>      Maximum stored body bytes (e.g. 500MB; 0 = unlimited)
  --max-exchanges <n>    Maximum recorded exchanges (0 = unlimited)
  --auth-token <token>   Require Bearer/header token on all endpoints
  --allow-insecure-remote  Allow non-loopback listen without auth token
  --insecure-upstream    Skip upstream TLS certificate verification (local test targets)
`

const analyzeHelp = `Usage: wiretwin analyze <session.wt> [flags]
  --config <file>        Project config YAML (default: auto-discover wiretwin.yaml)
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

const diffHelp = `Usage: wiretwin diff <session.wt> --target-a <url> --target-b <url> --report <out> [flags]
  --config <file>        Project config YAML (default: auto-discover wiretwin.yaml)
  --target-a <url>       Baseline target URL
  --target-b <url>       Candidate target URL
  --report <file>        Report output path ("-" for stdout)
  --format <fmt>         md (default) | json | junit | sarif | pr-comment (inferred from --report extension)
  --rules <file>         Noise rule overrides (.wiretwin-rules.yaml)
  --rounds <n>           Sampling rounds per exchange (default 10)
  --latency-threshold-ms <ms>  P95 latency delta threshold (default 20)
  --ttft-threshold-ms <ms>     P95 TTFT delta threshold (default 20)
  --token-threshold-pct <pct>  Token usage inflation threshold percent (default 20)
  --cost-threshold-pct <pct>   Estimated LLM cost inflation threshold percent (default 20)
  --pricing <file>             Custom LLM model pricing YAML/JSON file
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
  --notify-webhook <url> Webhook URL to notify on regressions (SSRF-guarded)
  --webhook-format <fmt> Webhook format: json (default) | slack
  --notify-always        Send webhook even when no regressions occur
  --allow-private-webhook  Allow loopback/private IP webhook URLs
  --json                 Also print JSON result to stdout
  --junit <file>         Write JUnit report
  --sarif <file>         Write SARIF 2.1.0 report
  --session <id>         Session id inside the database (default: latest)
`

const exportHelp = `Usage: wiretwin export <session.wt> --format openapi|pytest|k6|postman|rules --out <dir> [flags]
  --config <file>        Project config YAML (default: auto-discover wiretwin.yaml)
  --format <fmt>         openapi | pytest | k6 | postman | rules
  --out <dir>            Output directory
  --rules <file>         Noise rule overrides (.wiretwin-rules.yaml)
  --session <id>         Session id inside the database (default: latest)
`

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

const sliceHelp = `Usage: wiretwin slice <session.wt> --out <sliced.wt> [flags]
  --out <file>           Output session database
  --id <n>               Exchange id to include (repeatable)
  --endpoint <glob>      Endpoint key/template/path glob to include (repeatable)
  --from <time>          Include exchanges at/after RFC3339 or Unix timestamp
  --to <time>            Include exchanges at/before RFC3339 or Unix timestamp
  --with-causal          Include full causal closure connected to selected exchanges
  --name <name>          Session name
  --session <id>         Session id inside the database (default: latest)
  --force                Overwrite existing output file
`

const sanitizeHelp = `Usage: wiretwin sanitize <session.wt> --out <sanitized.wt> [flags]
  --out <file>           Output sanitized session database
  --regex <pattern>      Custom regex to redact (repeatable)
  --jsonpath <path>      JSONPath to redact in JSON bodies (repeatable, e.g. $.user.email)
  --rules <file>         YAML/JSON rules file (regex + jsonpath lists)
  --replacement <text>   Replacement text (default [REDACTED])
  --redact-leaks         Also mask built-in JWT/API key/email/phone/bank card leaks
  --report <file>        Write JSON leak audit report
  --json                 Print JSON report to stdout
  --name <name>          Session name
  --session <id>         Session id inside the database (default: latest)
  --force                Overwrite existing output file
`

const mergeHelp = `Usage: wiretwin merge <a.wt> <b.wt> [...] --out <merged.wt> [flags]
  --out <file>           Output merged session database
  --name <name>          Session name
  --force                Overwrite existing output file
`

const baselineHelp = `Usage:
  wiretwin baseline record --db <history.wtdb> --report <diff.json> [flags]
  wiretwin baseline check --db <history.wtdb> [--window 5] [--report <current.json>] [--json]
  wiretwin baseline list --db <history.wtdb> [--limit 20] [--json]

baseline record flags:
  --db <file>            Trend SQLite database (default history.wtdb)
  --report <file>        diff --format json report ("-" for stdin)
  --session <id>         Session id override
  --target-a <url>       Baseline target override
  --target-b <url>       Candidate target override

baseline check flags:
  --db <file>            Trend SQLite database
  --window <n>           Consecutive degrading runs required to fail (default 5)
  --report <file>        Optional current diff JSON report to evaluate without recording
  --notify-webhook <url> Webhook URL to notify when baseline degrades
  --webhook-format <fmt> Webhook format: json (default) | slack
  --notify-always        Send webhook even when baseline is OK
  --allow-private-webhook  Allow loopback/private IP webhook URLs
  --json                 Print machine-readable result

Exit codes: 0 = baseline OK, 1 = consecutive degradation detected, 2 = configuration/runtime error.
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
			case "baseline":
				fmt.Print(baselineHelp)
			case "slice":
				fmt.Print(sliceHelp)
			case "sanitize":
				fmt.Print(sanitizeHelp)
			case "merge":
				fmt.Print(mergeHelp)
			case "export":
				fmt.Print(exportHelp)
			case "ui":
				fmt.Print(uiHelp)
			case "demo":
				fmt.Print(demoHelp)
			case "mcp":
				fmt.Print(mcpHelp)
			case "completion":
				fmt.Print(completionHelp)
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
		if commit != "" && commit != "none" {
			fmt.Printf("wiretwin %s (%s/%s, commit %s, built %s)\n", version, runtime.GOOS, runtime.GOARCH, commit, buildDate)
		} else {
			fmt.Printf("wiretwin %s (%s/%s)\n", version, runtime.GOOS, runtime.GOARCH)
		}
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
	case "baseline":
		err = cmdBaseline(args[1:])
	case "slice":
		err = cmdSlice(args[1:])
	case "sanitize":
		err = cmdSanitize(args[1:])
	case "merge":
		err = cmdMerge(args[1:])
	case "export":
		err = cmdExport(args[1:])
	case "ui":
		err = cmdUI(args[1:])
	case "demo":
		err = cmdDemo(args[1:])
	case "mcp":
		err = cmdMCP(args[1:])
	case "completion":
		err = cmdCompletion(args[1:])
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
	importPostman := fs.String("import-postman", "", "Postman Collection v2.1 JSON file to import")
	name := fs.String("name", "", "session name")
	caDir := fs.String("ca-dir", "", "MITM CA directory")
	saltFile := fs.String("salt-file", "", "HMAC salt file")
	maxSize := fs.String("max-size", "", "maximum stored body bytes (e.g. 500MB)")
	maxExchanges := fs.Int("max-exchanges", 0, "maximum recorded exchanges (0 = unlimited)")
	authToken := fs.String("auth-token", "", "require Bearer/header token on all endpoints")
	allowInsecure := fs.Bool("allow-insecure-remote", false, "allow non-loopback listen without auth token")
	insecureUpstream := fs.Bool("insecure-upstream", false, "skip upstream TLS certificate verification (local test targets)")
	if _, err := parseFlags(fs, args, recordHelp); err != nil {
		return err
	}
	if *out == "" {
		return &exitErr{Code: 2, Msg: "wiretwin record: --out <session.wt> is required"}
	}
	mode := strings.ToLower(strings.TrimSpace(*redactMode))
	if mode == "" {
		mode = "hmac"
	}
	var salt []byte
	if mode == "hmac" {
		var err error
		salt, err = redact.LoadOrCreateSalt(*saltFile)
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("load redaction salt: %v", err)}
		}
	}
	red, err := redact.New(mode, salt)
	if err != nil {
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	_, outStatErr := os.Stat(*out)
	outExisted := outStatErr == nil

	if *importHAR != "" && *importPostman != "" {
		return &exitErr{Code: 2, Msg: "wiretwin record: --import-har and --import-postman are mutually exclusive"}
	}
	if *importPostman != "" {
		if _, statErr := os.Stat(*importPostman); statErr != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("import Postman: %v", statErr)}
		}
		st, err := storage.Open(*out)
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("open output session: %v", err)}
		}
		defer st.Close()
		sess, err := proxy.ImportPostman(st, *importPostman, red, *name)
		if err != nil {
			_ = st.Close()
			if !outExisted {
				removeStoreFiles(*out)
			}
			return &exitErr{Code: 2, Msg: fmt.Sprintf("import Postman: %v", err)}
		}
		a, aerr := infer.AnalyzeAndSave(st, sess.ID, nil)
		if aerr != nil {
			_ = st.Close()
			if !outExisted {
				removeStoreFiles(*out)
			}
			return &exitErr{Code: 2, Msg: fmt.Sprintf("analyze imported session: %v", aerr)}
		}
		fmt.Printf("Imported Postman collection into session %s (%d exchanges, %d endpoints, %d causal edges)\n  session: %s\n", sess.ID, a.Stats.ExchangeCount, a.Stats.EndpointCount, a.Stats.EdgeCount, *out)
		return nil
	}

	if *importHAR != "" {
		if _, statErr := os.Stat(*importHAR); statErr != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("import HAR: %v", statErr)}
		}
		st, err := storage.Open(*out)
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("open output session: %v", err)}
		}
		defer st.Close()
		sess, err := proxy.ImportHAR(st, *importHAR, red, *name)
		if err != nil {
			_ = st.Close()
			if !outExisted {
				removeStoreFiles(*out)
			}
			return &exitErr{Code: 2, Msg: fmt.Sprintf("import HAR: %v", err)}
		}
		a, aerr := infer.AnalyzeAndSave(st, sess.ID, nil)
		if aerr != nil {
			_ = st.Close()
			if !outExisted {
				removeStoreFiles(*out)
			}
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
	if err := netguard.ValidateListen(*listen, *authToken, *allowInsecure); err != nil {
		return &exitErr{Code: 2, Msg: "wiretwin record: " + err.Error()}
	}
	maxBytes, err := proxy.ParseByteSize(*maxSize)
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("invalid --max-size: %v", err)}
	}
	ln, err := listenOrSuggest(*listen)
	if err != nil {
		return err
	}
	var ca *proxy.CA
	if upstreamURL == nil {
		ca, err = proxy.InitCA(*caDir)
		if err != nil {
			_ = ln.Close()
			return &exitErr{Code: 2, Msg: fmt.Sprintf("init MITM CA: %v", err)}
		}
	}
	st, err := storage.Open(*out)
	if err != nil {
		_ = ln.Close()
		return &exitErr{Code: 2, Msg: fmt.Sprintf("open output session: %v", err)}
	}
	defer st.Close()
	sessionName := *name
	if sessionName == "" {
		base := filepath.Base(*out)
		sessionName = strings.TrimSuffix(base, filepath.Ext(base))
	}
	sess, err := st.CreateSession(sessionName, "proxy")
	if err != nil {
		_ = ln.Close()
		if !outExisted {
			_ = st.Close()
			removeStoreFiles(*out)
		}
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	recOpts := []proxy.RecorderOption{proxy.WithCA(ca), proxy.WithLimits(maxBytes, *maxExchanges)}
	if *insecureUpstream {
		recOpts = append(recOpts, proxy.WithUpstreamTLSConfig(&tls.Config{InsecureSkipVerify: true}))
	}
	rec := proxy.NewRecorder(st, sess.ID, upstreamURL, red, recOpts...)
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
	recordHandler := h2c.NewHandler(netguard.WrapAuth(mux, *authToken), &http2.Server{})
	srv := &http.Server{Handler: recordHandler, ReadHeaderTimeout: 15 * time.Second}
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
	cfgFile := fs.String("config", "", "project config yaml (default: auto-discover wiretwin.yaml)")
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
	pcfg, err := loadProjectConfig(*cfgFile)
	if err != nil {
		return err
	}
	if !fs.Changed("rules") && pcfg.Rules != "" {
		*rulesFile = pcfg.Rules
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
	if len(pos) < 1 && pcfg.Session != "" {
		pos = []string{pcfg.Session}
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
	case "md", "markdown", "json", "junit", "xml", "sarif", "pr-comment", "pr_comment", "github":
		return f, nil
	}
	return "", &exitErr{Code: 2, Msg: fmt.Sprintf("unsupported report format %q (want md, json, junit, sarif or pr-comment)", explicit)}
}

func cmdDiff(args []string) error {
	fs := pflag.NewFlagSet("diff", pflag.ContinueOnError)
	cfgFile := fs.String("config", "", "project config yaml (default: auto-discover wiretwin.yaml)")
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
	tokenTh := fs.Float64("token-threshold-pct", 20, "token usage inflation threshold percent")
	costTh := fs.Float64("cost-threshold-pct", 20, "estimated LLM cost inflation threshold percent")
	pricingFile := fs.String("pricing", "", "custom LLM pricing YAML/JSON file")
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
	notifyWebhook := fs.String("notify-webhook", "", "webhook URL to notify on regression")
	webhookFormat := fs.String("webhook-format", "", "webhook payload format: json|slack")
	notifyAlways := fs.Bool("notify-always", false, "send webhook notification even when no regressions occur")
	allowPrivateWebhook := fs.Bool("allow-private-webhook", false, "allow loopback/private IP webhook URLs")
	sessionID := fs.String("session", "", "session id")
	pos, err := parseFlags(fs, args, diffHelp)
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
	if !fs.Changed("rules") && pcfg.Rules != "" {
		*rulesFile = pcfg.Rules
	}
	if !fs.Changed("rounds") && pcfg.Rounds > 0 {
		*rounds = pcfg.Rounds
	}
	if !fs.Changed("latency-threshold-ms") && pcfg.LatencyThresholdMs > 0 {
		*latTh = pcfg.LatencyThresholdMs
	}
	if !fs.Changed("ttft-threshold-ms") && pcfg.TTFTThresholdMs > 0 {
		*ttftTh = pcfg.TTFTThresholdMs
	}
	if !fs.Changed("token-threshold-pct") && pcfg.TokenThresholdPct > 0 {
		*tokenTh = pcfg.TokenThresholdPct
	}
	if !fs.Changed("cost-threshold-pct") && pcfg.CostThresholdPct > 0 {
		*costTh = pcfg.CostThresholdPct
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
	if !fs.Changed("proto") && len(pcfg.Proto) > 0 {
		*protoFiles = pcfg.Proto
	}
	if !fs.Changed("proto-dir") && len(pcfg.ProtoDirs) > 0 {
		*protoDirs = pcfg.ProtoDirs
	}
	if !fs.Changed("grpc-reflect") && pcfg.GRPCReflect != "" {
		*grpcReflect = pcfg.GRPCReflect
	}
	if !fs.Changed("notify-webhook") && pcfg.NotifyWebhook != "" {
		*notifyWebhook = pcfg.NotifyWebhook
	}
	if !fs.Changed("webhook-format") && pcfg.WebhookFormat != "" {
		*webhookFormat = pcfg.WebhookFormat
	}
	if len(pos) < 1 && pcfg.Session != "" {
		pos = []string{pcfg.Session}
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
	if *rounds < 1 || *rounds > 50 {
		return &exitErr{Code: 2, Msg: "wiretwin diff: --rounds must be between 1 and 50"}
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
	pricing, err := resolveLLMPricing(*pricingFile, pcfg)
	if err != nil {
		return err
	}
	res, err := diff.Run(st, sess.ID, diff.Options{
		SessionID: sess.ID, TargetA: *targetA, TargetB: *targetB, Rounds: *rounds,
		LatencyThresholdMs: *latTh, TTFTThresholdMs: *ttftTh, TokenThresholdPct: *tokenTh, CostThresholdPct: *costTh, LLMPricing: pricing,
		Epsilon: *epsilon, Timeout: *timeout, Rules: rules,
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
	if strings.TrimSpace(*notifyWebhook) != "" && (res.Summary.Regressions > 0 || *notifyAlways) {
		nctx, ncancel := context.WithTimeout(context.Background(), 15*time.Second)
		nerr := notify.Send(nctx, notify.Options{
			URL:          *notifyWebhook,
			Format:       *webhookFormat,
			AllowPrivate: *allowPrivateWebhook,
		}, notify.EventFromDiff(res))
		ncancel()
		if nerr != nil {
			fmt.Fprintf(os.Stderr, "wiretwin diff: webhook notification failed: %v\n", nerr)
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

func cmdBaseline(args []string) error {
	if len(args) == 0 {
		return &exitErr{Code: 2, Msg: "wiretwin baseline: subcommand required (record|check|list)\n\n" + baselineHelp}
	}
	sub := args[0]
	fs := pflag.NewFlagSet("baseline "+sub, pflag.ContinueOnError)
	dbPath := fs.String("db", "history.wtdb", "trend sqlite database")
	reportPath := fs.String("report", "", "diff JSON report path")
	sessionID := fs.String("session", "", "session id override")
	targetA := fs.String("target-a", "", "target A override")
	targetB := fs.String("target-b", "", "target B override")
	window := fs.Int("window", 5, "consecutive degrading runs to fail")
	limit := fs.Int("limit", 20, "number of runs to list")
	asJSON := fs.Bool("json", false, "print JSON")
	notifyWebhook := fs.String("notify-webhook", "", "webhook URL to notify when baseline degrades")
	webhookFormat := fs.String("webhook-format", "", "webhook payload format: json|slack")
	notifyAlways := fs.Bool("notify-always", false, "send webhook even when baseline is OK")
	allowPrivateWebhook := fs.Bool("allow-private-webhook", false, "allow loopback/private IP webhook URLs")
	if _, err := parseFlags(fs, args[1:], baselineHelp); err != nil {
		return err
	}
	if strings.TrimSpace(*dbPath) == "" {
		return &exitErr{Code: 2, Msg: "wiretwin baseline: --db is required"}
	}
	switch sub {
	case "record":
		if *reportPath == "" {
			return &exitErr{Code: 2, Msg: "wiretwin baseline record: --report <diff.json> is required"}
		}
		var data []byte
		var err error
		if *reportPath == "-" {
			data, err = io.ReadAll(os.Stdin)
		} else {
			data, err = os.ReadFile(*reportPath)
		}
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("read report: %v", err)}
		}
		run, err := trend.RunFromDiffJSON(data)
		if err != nil {
			return &exitErr{Code: 2, Msg: err.Error()}
		}
		if *sessionID != "" {
			run.SessionID = *sessionID
		}
		if *targetA != "" {
			run.TargetA = *targetA
		}
		if *targetB != "" {
			run.TargetB = *targetB
		}
		if *reportPath != "-" {
			run.ReportPath = *reportPath
		}
		ts, err := trend.Open(*dbPath)
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("open trend db: %v", err)}
		}
		defer ts.Close()
		rec, err := ts.Record(run)
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("record baseline: %v", err)}
		}
		if *asJSON {
			b, _ := json.MarshalIndent(rec, "", "  ")
			fmt.Println(string(b))
			return nil
		}
		fmt.Printf("Baseline run #%d recorded into %s\n  session: %s · health=%d/100 · regressions=%d (breaking=%d)\n  targets: %s -> %s\n",
			rec.ID, *dbPath, rec.SessionID, rec.HealthScore, rec.Regressions, rec.Breaking, rec.TargetA, rec.TargetB)
		return nil
	case "check":
		ts, err := trend.Open(*dbPath)
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("open trend db: %v", err)}
		}
		defer ts.Close()
		history, err := ts.History(500)
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("read history: %v", err)}
		}
		if *reportPath != "" {
			var data []byte
			var rerr error
			if *reportPath == "-" {
				data, rerr = io.ReadAll(os.Stdin)
			} else {
				data, rerr = os.ReadFile(*reportPath)
			}
			if rerr != nil {
				return &exitErr{Code: 2, Msg: fmt.Sprintf("read report: %v", rerr)}
			}
			cur, perr := trend.RunFromDiffJSON(data)
			if perr != nil {
				return &exitErr{Code: 2, Msg: perr.Error()}
			}
			history = append(history, cur)
		}
		res := trend.Check(history, *window)
		if *asJSON {
			b, _ := json.MarshalIndent(res, "", "  ")
			fmt.Println(string(b))
		} else {
			fmt.Printf("Baseline check: %s\n  runs=%d · consecutive_degradations=%d · window=%d · latest_health=%d · delta_health=%+d · delta_regressions=%+d\n",
				res.Message, res.Runs, res.Consecutive, res.Window, res.LatestHealth, res.DeltaHealth, res.DeltaRegress)
		}
		if strings.TrimSpace(*notifyWebhook) != "" && (res.Degraded || *notifyAlways) {
			nctx, ncancel := context.WithTimeout(context.Background(), 15*time.Second)
			nerr := notify.Send(nctx, notify.Options{
				URL:          *notifyWebhook,
				Format:       *webhookFormat,
				AllowPrivate: *allowPrivateWebhook,
			}, notify.EventFromBaseline(res))
			ncancel()
			if nerr != nil {
				fmt.Fprintf(os.Stderr, "wiretwin baseline: webhook notification failed: %v\n", nerr)
			}
		}
		if res.Degraded {
			return &exitErr{Code: 1, Msg: "baseline check failed: " + res.Message}
		}
		return nil
	case "list":
		ts, err := trend.Open(*dbPath)
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("open trend db: %v", err)}
		}
		defer ts.Close()
		runs, err := ts.History(*limit)
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("read history: %v", err)}
		}
		if *asJSON {
			b, _ := json.MarshalIndent(runs, "", "  ")
			fmt.Println(string(b))
			return nil
		}
		if len(runs) == 0 {
			fmt.Println("No baseline runs recorded.")
			return nil
		}
		for _, r := range runs {
			fmt.Printf("#%d %s health=%d/100 regressions=%d breaking=%d session=%s targets=%s -> %s\n",
				r.ID, time.UnixMilli(r.CreatedAt).Format(time.RFC3339), r.HealthScore, r.Regressions, r.Breaking, r.SessionID, r.TargetA, r.TargetB)
		}
		return nil
	default:
		return &exitErr{Code: 2, Msg: fmt.Sprintf("wiretwin baseline: unknown subcommand %q (want record|check|list)", sub)}
	}
}

func removeStoreFiles(path string) {
	for _, suffix := range []string{"", "-wal", "-shm"} {
		_ = os.Remove(path + suffix)
	}
}

func sameFilePath(a, b string) bool {
	if fa, err := os.Stat(a); err == nil {
		if fb, err := os.Stat(b); err == nil {
			return os.SameFile(fa, fb)
		}
	}
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	if resolved, err := filepath.EvalSymlinks(absA); err == nil {
		absA = resolved
	}
	if resolved, err := filepath.EvalSymlinks(absB); err == nil {
		absB = resolved
	}
	absA = filepath.Clean(absA)
	absB = filepath.Clean(absB)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(absA, absB)
	}
	return absA == absB
}

func openNewStore(path string, force bool) (*storage.Store, error) {
	if _, err := os.Stat(path); err == nil {
		if !force {
			return nil, &exitErr{Code: 2, Msg: fmt.Sprintf("output %s already exists (use --force to overwrite)", path)}
		}
		removeStoreFiles(path)
	}
	st, err := storage.Open(path)
	if err != nil {
		return nil, &exitErr{Code: 2, Msg: fmt.Sprintf("open output store: %v", err)}
	}
	return st, nil
}

func parseFlexibleTime(raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return &t, nil
		}
	}
	if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
		if n > 1e12 {
			t := time.UnixMilli(n)
			return &t, nil
		}
		t := time.Unix(n, 0)
		return &t, nil
	}
	return nil, fmt.Errorf("invalid time %q (use RFC3339 or Unix timestamp)", raw)
}

func cmdSlice(args []string) error {
	fs := pflag.NewFlagSet("slice", pflag.ContinueOnError)
	out := fs.String("out", "", "output session path")
	ids := fs.Int64Slice("id", nil, "exchange id to include (repeatable)")
	endpoints := fs.StringArray("endpoint", nil, "endpoint glob to include (repeatable)")
	from := fs.String("from", "", "include exchanges at/after time")
	to := fs.String("to", "", "include exchanges at/before time")
	withCausal := fs.Bool("with-causal", false, "include causal closure")
	name := fs.String("name", "", "session name")
	sessionID := fs.String("session", "", "session id (default: latest)")
	force := fs.Bool("force", false, "overwrite existing output")
	pos, err := parseFlags(fs, args, sliceHelp)
	if err != nil {
		return err
	}
	if len(pos) == 0 || *out == "" {
		return &exitErr{Code: 2, Msg: "wiretwin slice: <session.wt> and --out are required\n\n" + sliceHelp}
	}
	if sameFilePath(pos[0], *out) {
		return &exitErr{Code: 2, Msg: "wiretwin slice: --out must differ from the input session path"}
	}
	src, err := openStore(pos[0])
	if err != nil {
		return err
	}
	defer src.Close()
	sess, err := resolveSession(src, *sessionID)
	if err != nil {
		return err
	}
	fromT, err := parseFlexibleTime(*from)
	if err != nil {
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	toT, err := parseFlexibleTime(*to)
	if err != nil {
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	dst, err := openNewStore(*out, *force)
	if err != nil {
		return err
	}
	defer dst.Close()
	newSess, analysis, count, err := sessionops.Slice(src, sess.ID, dst, sessionops.SliceOptions{
		IDs: *ids, Endpoints: *endpoints, From: fromT, To: toT, WithCausal: *withCausal, Name: *name,
	})
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("slice: %v", err)}
	}
	_ = dst.Checkpoint()
	edgeCount := 0
	if analysis != nil {
		edgeCount = len(analysis.Edges)
	}
	fmt.Printf("Sliced %d exchanges into %s (session %s, %d causal edges)\n  output: %s\n", count, newSess.Name, newSess.ID, edgeCount, *out)
	return nil
}

func cmdSanitize(args []string) error {
	fs := pflag.NewFlagSet("sanitize", pflag.ContinueOnError)
	out := fs.String("out", "", "output sanitized session path")
	regexFlags := fs.StringArray("regex", nil, "custom regex to redact (repeatable)")
	jsonpathFlags := fs.StringArray("jsonpath", nil, "JSONPath to redact (repeatable)")
	rulesFile := fs.String("rules", "", "YAML/JSON rules file")
	replacement := fs.String("replacement", "[REDACTED]", "replacement text")
	redactLeaks := fs.Bool("redact-leaks", false, "redact built-in secret/PII patterns")
	reportFile := fs.String("report", "", "write JSON leak audit report")
	asJSON := fs.Bool("json", false, "print JSON report")
	name := fs.String("name", "", "session name")
	sessionID := fs.String("session", "", "session id (default: latest)")
	force := fs.Bool("force", false, "overwrite existing output")
	pos, err := parseFlags(fs, args, sanitizeHelp)
	if err != nil {
		return err
	}
	if len(pos) == 0 || *out == "" {
		return &exitErr{Code: 2, Msg: "wiretwin sanitize: <session.wt> and --out are required\n\n" + sanitizeHelp}
	}
	if sameFilePath(pos[0], *out) {
		return &exitErr{Code: 2, Msg: "wiretwin sanitize: --out must differ from the input session path"}
	}
	if *reportFile != "" && (sameFilePath(*reportFile, pos[0]) || sameFilePath(*reportFile, *out)) {
		return &exitErr{Code: 2, Msg: "wiretwin sanitize: --report must differ from the input and output session paths"}
	}
	var rules sessionops.SanitizeRules
	rules.Replacement = *replacement
	rules.RedactLeaks = *redactLeaks
	if *rulesFile != "" {
		rf, rerr := sessionops.ParseRulesFile(*rulesFile)
		if rerr != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("load rules: %v", rerr)}
		}
		rules.Regex = append(rules.Regex, rf.Regex...)
		rules.JSONPath = append(rules.JSONPath, rf.JSONPath...)
	}
	for i, pat := range *regexFlags {
		if strings.TrimSpace(pat) == "" {
			continue
		}
		rules.Regex = append(rules.Regex, sessionops.RegexRule{Name: fmt.Sprintf("cli-regex-%d", i+1), Pattern: pat})
	}
	for _, p := range *jsonpathFlags {
		if strings.TrimSpace(p) == "" {
			continue
		}
		rules.JSONPath = append(rules.JSONPath, sessionops.JSONPathRule{Path: p})
	}
	if len(rules.Regex) == 0 && len(rules.JSONPath) == 0 && !rules.RedactLeaks {
		return &exitErr{Code: 2, Msg: "wiretwin sanitize: " + sessionops.ErrNoRules.Error()}
	}
	src, err := openStore(pos[0])
	if err != nil {
		return err
	}
	defer src.Close()
	sess, err := resolveSession(src, *sessionID)
	if err != nil {
		return err
	}
	dst, err := openNewStore(*out, *force)
	if err != nil {
		return err
	}
	defer dst.Close()
	newSess, report, err := sessionops.Sanitize(src, sess.ID, dst, *name, rules)
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("sanitize: %v", err)}
	}
	_ = dst.Checkpoint()
	reportBytes, _ := json.MarshalIndent(report, "", "  ")
	if *reportFile != "" {
		if err := os.WriteFile(*reportFile, reportBytes, 0o644); err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("write report: %v", err)}
		}
	}
	if *asJSON {
		fmt.Println(string(reportBytes))
	} else {
		fmt.Printf("Sanitized %d exchanges into %s (session %s)\n  rules: regex=%d jsonpath=%d redact_leaks=%v\n  leaks before: %d %v\n  leaks after:  %d %v\n  output: %s\n",
			report.Exchanges, newSess.Name, newSess.ID, report.Rules["regex"], report.Rules["jsonpath"], *redactLeaks,
			report.Before.Total, report.Before.ByType, report.After.Total, report.After.ByType, *out)
	}
	return nil
}

func cmdMerge(args []string) error {
	fs := pflag.NewFlagSet("merge", pflag.ContinueOnError)
	out := fs.String("out", "", "output merged session path")
	name := fs.String("name", "", "session name")
	force := fs.Bool("force", false, "overwrite existing output")
	pos, err := parseFlags(fs, args, mergeHelp)
	if err != nil {
		return err
	}
	if len(pos) < 2 || *out == "" {
		return &exitErr{Code: 2, Msg: "wiretwin merge: at least two input sessions and --out are required\n\n" + mergeHelp}
	}
	for _, p := range pos {
		if sameFilePath(p, *out) {
			return &exitErr{Code: 2, Msg: "wiretwin merge: --out must differ from every input session path"}
		}
	}
	var inputs []sessionops.MergeInput
	var closers []*storage.Store
	defer func() {
		for _, st := range closers {
			_ = st.Close()
		}
	}()
	for _, p := range pos {
		st, oerr := openStore(p)
		if oerr != nil {
			return oerr
		}
		closers = append(closers, st)
		inputs = append(inputs, sessionops.MergeInput{Store: st})
	}
	dst, err := openNewStore(*out, *force)
	if err != nil {
		return err
	}
	defer dst.Close()
	sess, analysis, count, err := sessionops.Merge(inputs, dst, *name)
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("merge: %v", err)}
	}
	_ = dst.Checkpoint()
	edgeCount := 0
	if analysis != nil {
		edgeCount = len(analysis.Edges)
	}
	fmt.Printf("Merged %d exchanges from %d sessions into %s (session %s, %d causal edges)\n  output: %s\n", count, len(inputs), sess.Name, sess.ID, edgeCount, *out)
	return nil
}

func cmdExport(args []string) error {
	fs := pflag.NewFlagSet("export", pflag.ContinueOnError)
	cfgFile := fs.String("config", "", "project config yaml (default: auto-discover wiretwin.yaml)")
	format := fs.String("format", "", "openapi|pytest|k6|rules|postman")
	outDir := fs.String("out", "", "output dir")
	rulesFile := fs.String("rules", "", "rules yaml")
	sessionID := fs.String("session", "", "session id")
	pos, err := parseFlags(fs, args, exportHelp)
	if err != nil {
		return err
	}
	pcfg, err := loadProjectConfig(*cfgFile)
	if err != nil {
		return err
	}
	if !fs.Changed("rules") && pcfg.Rules != "" {
		*rulesFile = pcfg.Rules
	}
	if len(pos) < 1 && pcfg.Session != "" {
		pos = []string{pcfg.Session}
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
