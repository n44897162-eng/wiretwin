package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/spf13/pflag"

	"github.com/n44897162-eng/wiretwin/internal/config"
	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/infer"
	"github.com/n44897162-eng/wiretwin/internal/netguard"
	"github.com/n44897162-eng/wiretwin/internal/proxy"
	"github.com/n44897162-eng/wiretwin/internal/redact"
	"github.com/n44897162-eng/wiretwin/internal/server"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

const completionHelp = `Usage: wiretwin completion <bash|zsh|powershell|fish>

Generate shell completion scripts for WireTwin CLI.

Examples:
  # Bash (add to ~/.bashrc)
  source <(wiretwin completion bash)

  # Zsh (add to ~/.zshrc)
  source <(wiretwin completion zsh)

  # PowerShell (add to $PROFILE)
  wiretwin completion powershell | Out-String | Invoke-Expression

  # Fish
  wiretwin completion fish | source
`

const demoHelp = `Usage: wiretwin demo [flags]

Launch a self-contained zero-setup WireTwin interactive demo:
  1. Starts built-in baseline (v1) and candidate (v2) orders services on loopback
  2. Records a live stateful workflow through WireTwin's proxy
  3. Infers URL clusters, causal graph, FSM and dynamic noise fields
  4. Runs semantic diff (v1 vs v2) catching 3 real regressions with 0 noise false positives
  5. Opens the embedded offline Web Studio preloaded with the session and diff results

Flags:
  --listen <addr>   Web Studio listen address (default 127.0.0.1:18090)
  --out <file>      Save the demo session to a specific .wt path (default: temp dir)
  --rounds <n>      Diff sampling rounds (default 3)
  --open            Open the Studio URL in the default browser
  --no-ui           Run record + analyze + diff summary and exit without launching Studio
`

func cmdCompletion(args []string) error {
	fs := pflag.NewFlagSet("completion", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	help := fs.BoolP("help", "h", false, "help")
	if err := fs.Parse(args); err != nil {
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	if *help {
		fmt.Print(completionHelp)
		return nil
	}
	if fs.NArg() != 1 {
		return &exitErr{Code: 2, Msg: "completion requires one argument: bash, zsh, powershell, or fish"}
	}
	shell := strings.ToLower(strings.TrimSpace(fs.Arg(0)))
	script, err := generateCompletionScript(shell)
	if err != nil {
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	fmt.Print(script)
	return nil
}

var cliSubcommands = []string{
	"ca", "record", "analyze", "replay", "diff", "shadow", "baseline",
	"slice", "sanitize", "merge", "export", "ui", "demo", "mcp",
	"completion", "version", "help",
}

func generateCompletionScript(shell string) (string, error) {
	cmds := strings.Join(cliSubcommands, " ")
	switch shell {
	case "bash":
		return fmt.Sprintf(`# bash completion for wiretwin
_wiretwin_completions() {
  local cur prev words cword
  cur="${COMP_WORDS[COMP_CWORD]}"
  prev="${COMP_WORDS[COMP_CWORD-1]}"
  local commands="%s"
  if [[ ${COMP_CWORD} -eq 1 ]]; then
    COMPREPLY=( $(compgen -W "${commands}" -- "${cur}") )
    return 0
  fi
  case "${COMP_WORDS[1]}" in
    ca)
      COMPREPLY=( $(compgen -W "init export --dir --out --help" -- "${cur}") )
      ;;
    baseline)
      COMPREPLY=( $(compgen -W "record check list --db --report --window --limit --json --notify-webhook --webhook-format --help" -- "${cur}") )
      ;;
    completion)
      COMPREPLY=( $(compgen -W "bash zsh powershell fish" -- "${cur}") )
      ;;
    record)
      COMPREPLY=( $(compgen -W "--upstream --listen --out --redact --import-har --import-postman --name --ca-dir --salt-file --max-size --max-exchanges --auth-token --allow-insecure-remote --insecure-upstream --help" -- "${cur}") )
      ;;
    analyze)
      COMPREPLY=( $(compgen -W "--config --rules --json --junit --sarif --proto --proto-dir --grpc-reflect --session --help" -- "${cur}") )
      ;;
    diff)
      COMPREPLY=( $(compgen -W "--config --target-a --target-b --report --format --rules --rounds --latency-threshold-ms --ttft-threshold-ms --token-threshold-pct --cost-threshold-pct --pricing --epsilon --timeout --header --auth-hook --safe-only --allow-path --before-round --after-round --proto --proto-dir --grpc-reflect --notify-webhook --webhook-format --notify-always --allow-private-webhook --json --junit --sarif --session --help" -- "${cur}") )
      ;;
    replay)
      COMPREPLY=( $(compgen -W "--config --listen --chaos --seed --strict --header --auth-hook --safe-only --allow-path --mock-file --auth-token --allow-insecure-remote --session --help" -- "${cur}") )
      ;;
    shadow)
      COMPREPLY=( $(compgen -W "--config --primary --candidate --listen --mirror-writes --sample-rate --timeout --max-body-bytes --max-inflight --max-queue --drop-policy --rules --header --report --json --auth-token --allow-insecure-remote --fail-on-diff --help" -- "${cur}") )
      ;;
    export)
      COMPREPLY=( $(compgen -W "--config --format --out --rules --session --help" -- "${cur}") )
      ;;
    ui)
      COMPREPLY=( $(compgen -W "--config --listen --open --target-a --target-b --rounds --rules --latency-threshold-ms --ttft-threshold-ms --proto --proto-dir --grpc-reflect --mock-file --session-dir --no-replay --auth-token --allow-insecure-remote --trend-db --pricing --session --help" -- "${cur}") )
      ;;
    demo)
      COMPREPLY=( $(compgen -W "--listen --out --rounds --open --no-ui --help" -- "${cur}") )
      ;;
    mcp)
      COMPREPLY=( $(compgen -W "--config --session --session-dir --trend-db --rules --proto --proto-dir --pricing --help" -- "${cur}") )
      ;;
    *)
      COMPREPLY=( $(compgen -f -- "${cur}") )
      ;;
  esac
}
complete -F _wiretwin_completions wiretwin
`, cmds), nil

	case "zsh":
		return fmt.Sprintf(`#compdef wiretwin
_wiretwin() {
  local -a commands
  commands=(
    'ca:Initialize or export local MITM root CA'
    'record:Record traffic or import HAR/Postman'
    'analyze:Infer URL clusters, causal graph, FSM and noise fields'
    'replay:Run stateful digital-twin replay server with chaos'
    'diff:Run semantic and statistical regression diff'
    'shadow:Run live asynchronous shadow diff proxy'
    'baseline:Manage SQLite regression trend baselines'
    'slice:Extract selected exchanges with optional causal closure'
    'sanitize:Redact secrets/PII and audit leaks'
    'merge:Merge multiple sessions chronologically'
    'export:Generate OpenAPI, pytest, k6, Postman or rules YAML'
    'ui:Launch embedded offline Web Studio'
    'demo:Run zero-setup interactive WireTwin demo'
    'mcp:Start built-in stdio MCP server for AI agents'
    'completion:Generate shell completion scripts'
    'version:Print version'
    'help:Show help'
  )
  if (( CURRENT == 2 )); then
    _describe 'command' commands
    return
  fi
  case "$words[2]" in
    completion)
      _values 'shell' bash zsh powershell fish
      ;;
    ca)
      _values 'action' init export
      ;;
    baseline)
      _values 'action' record check list
      ;;
    *)
      _files
      ;;
  esac
}
compdef _wiretwin wiretwin
`), nil

	case "powershell":
		quoted := make([]string, len(cliSubcommands))
		for i, c := range cliSubcommands {
			quoted[i] = "'" + c + "'"
		}
		return fmt.Sprintf(`# PowerShell completion for wiretwin
Register-ArgumentCompleter -Native -CommandName wiretwin -ScriptBlock {
  param($wordToComplete, $commandAst, $cursorPosition)
  $tokens = $commandAst.CommandElements | ForEach-Object { $_.Extent.Text }
  $commands = @(%s)
  if ($tokens.Count -le 2) {
    $commands | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
      [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
    }
    return
  }
  $sub = $tokens[1]
  $opts = switch ($sub) {
    'completion' { @('bash', 'zsh', 'powershell', 'fish') }
    'ca'         { @('init', 'export', '--dir', '--out') }
    'baseline'   { @('record', 'check', 'list', '--db', '--report', '--window', '--limit', '--json', '--notify-webhook', '--webhook-format') }
    'export'     { @('--format', 'openapi', 'pytest', 'k6', 'rules', 'postman', '--out', '--rules', '--config') }
    'demo'       { @('--listen', '--out', '--rounds', '--open', '--no-ui') }
    'mcp'        { @('--config', '--session', '--session-dir', '--trend-db', '--rules', '--proto-dir', '--pricing') }
    default      { @('--config', '--help') }
  }
  $opts | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
    [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
  }
}
`, strings.Join(quoted, ", ")), nil

	case "fish":
		var b strings.Builder
		b.WriteString("# fish completion for wiretwin\n")
		b.WriteString("complete -c wiretwin -f\n")
		descs := map[string]string{
			"ca":         "Initialize or export local MITM root CA",
			"record":     "Record traffic or import HAR/Postman",
			"analyze":    "Infer URL clusters, causal graph, FSM and noise",
			"replay":     "Run stateful digital-twin replay with chaos",
			"diff":       "Run semantic and statistical regression diff",
			"shadow":     "Run live asynchronous shadow diff proxy",
			"baseline":   "Manage SQLite regression trend baselines",
			"slice":      "Extract selected exchanges with causal closure",
			"sanitize":   "Redact secrets/PII and audit leaks",
			"merge":      "Merge multiple sessions chronologically",
			"export":     "Generate OpenAPI, pytest, k6, Postman or rules",
			"ui":         "Launch embedded offline Web Studio",
			"demo":       "Run zero-setup interactive demo",
			"mcp":        "Start built-in stdio MCP server",
			"completion": "Generate shell completion scripts",
			"version":    "Print version",
			"help":       "Show help",
		}
		for _, c := range cliSubcommands {
			b.WriteString(fmt.Sprintf("complete -c wiretwin -n '__fish_use_subcommand' -a '%s' -d '%s'\n", c, descs[c]))
		}
		b.WriteString("complete -c wiretwin -n '__fish_seen_subcommand_from completion' -a 'bash zsh powershell fish'\n")
		b.WriteString("complete -c wiretwin -n '__fish_seen_subcommand_from ca' -a 'init export'\n")
		b.WriteString("complete -c wiretwin -n '__fish_seen_subcommand_from baseline' -a 'record check list'\n")
		return b.String(), nil

	default:
		return "", fmt.Errorf("unsupported shell %q (want bash, zsh, powershell, or fish)", shell)
	}
}

// ---------------- built-in demo command ----------------

type demoOrder struct {
	ID        string  `json:"id"`
	ProductID string  `json:"product_id"`
	Status    string  `json:"status"`
	Price     float64 `json:"price"`
	Zip       string  `json:"zip"`
}

func startDemoTarget(variant string) (string, func(), error) {
	var mu sync.Mutex
	var seq atomic.Int64
	orders := map[string]*demoOrder{
		"ord_demo_1": {ID: "ord_demo_1", ProductID: "prod_alpha", Status: "created", Price: 49.5, Zip: "94107"},
	}
	randHex := func(n int) string {
		b := make([]byte, n)
		_, _ = rand.Read(b)
		return hex.EncodeToString(b)
	}
	writeResp := func(w http.ResponseWriter, status int, payload map[string]any) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Request-Id", "req-"+randHex(6))
		w.Header().Set("X-Trace-Id", randHex(16))
		payload["request_id"] = fmt.Sprintf("%s-%s-4%s-8%s-%s", randHex(4), randHex(2), randHex(2)[:3], randHex(2)[:3], randHex(6))
		payload["timestamp"] = time.Now().UTC().Format(time.RFC3339Nano)
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(payload)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"variant":"` + variant + `"}`))
	})
	mux.HandleFunc("/api/v1/products/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/api/v1/products/")
		price := any(49.5)
		if variant == "v2" {
			// Regression #1: numeric price drifts to string in v2.
			price = "49.50"
		}
		shipping := map[string]any{"country": "US", "city": "San Francisco"}
		if variant != "v2" {
			// Regression #2: shipping.zip disappears in v2.
			shipping["zip"] = "94107"
		}
		writeResp(w, http.StatusOK, map[string]any{
			"id":       id,
			"name":     "WireTwin Starter Kit",
			"price":    price,
			"currency": "USD",
			"shipping": shipping,
		})
	})
	mux.HandleFunc("/api/v1/orders", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var in struct {
				ProductID string `json:"product_id"`
			}
			_ = json.NewDecoder(r.Body).Decode(&in)
			if in.ProductID == "" {
				in.ProductID = "prod_alpha"
			}
			id := fmt.Sprintf("ord_%d", seq.Add(1)+1000)
			o := &demoOrder{ID: id, ProductID: in.ProductID, Status: "created", Price: 49.5, Zip: "94107"}
			mu.Lock()
			orders[id] = o
			mu.Unlock()
			price := any(o.Price)
			if variant == "v2" {
				price = fmt.Sprintf("%.2f", o.Price)
			}
			writeResp(w, http.StatusCreated, map[string]any{
				"id":         o.ID,
				"product_id": o.ProductID,
				"status":     o.Status,
				"price":      price,
			})
			return
		}
		mu.Lock()
		items := make([]map[string]any, 0, len(orders))
		for _, o := range orders {
			items = append(items, map[string]any{"id": o.ID, "status": o.Status, "product_id": o.ProductID})
		}
		mu.Unlock()
		writeResp(w, http.StatusOK, map[string]any{"orders": items, "total": len(items)})
	})
	mux.HandleFunc("/api/v1/orders/", func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/api/v1/orders/")
		parts := strings.Split(strings.Trim(rest, "/"), "/")
		if len(parts) == 0 || parts[0] == "" {
			writeResp(w, http.StatusNotFound, map[string]any{"error": "not_found"})
			return
		}
		id := parts[0]
		action := ""
		if len(parts) > 1 {
			action = parts[1]
		}
		mu.Lock()
		o, ok := orders[id]
		if !ok {
			o = &demoOrder{ID: id, ProductID: "prod_alpha", Status: "created", Price: 49.5, Zip: "94107"}
			orders[id] = o
		}
		switch action {
		case "":
			st, pid, price := o.Status, o.ProductID, o.Price
			mu.Unlock()
			pVal := any(price)
			if variant == "v2" {
				pVal = fmt.Sprintf("%.2f", price)
			}
			writeResp(w, http.StatusOK, map[string]any{"id": id, "product_id": pid, "status": st, "price": pVal})
		case "cancel":
			o.Status = "cancelled"
			mu.Unlock()
			writeResp(w, http.StatusOK, map[string]any{"id": id, "status": "cancelled"})
		case "pay":
			if o.Status == "cancelled" && variant != "v2" {
				mu.Unlock()
				writeResp(w, http.StatusConflict, map[string]any{"error": "order_cancelled", "id": id})
				return
			}
			// Regression #3: v2 permits paying an already-cancelled order (409 -> 200).
			o.Status = "paid"
			mu.Unlock()
			writeResp(w, http.StatusOK, map[string]any{"id": id, "status": "paid"})
		default:
			mu.Unlock()
			writeResp(w, http.StatusNotFound, map[string]any{"error": "unknown_action"})
		}
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	hs := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = hs.Serve(ln) }()
	cleanup := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = hs.Shutdown(ctx)
		cancel()
	}
	return "http://" + ln.Addr().String(), cleanup, nil
}

func cmdDemo(args []string) error {
	fs := pflag.NewFlagSet("demo", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	listen := fs.String("listen", "127.0.0.1:18090", "Web Studio listen address")
	outFile := fs.String("out", "", "Save demo session to path")
	rounds := fs.Int("rounds", 3, "Diff sampling rounds")
	openBrowserFlag := fs.Bool("open", false, "Open Studio in browser")
	noUI := fs.Bool("no-ui", false, "Run demo pipeline without launching Studio")
	help := fs.BoolP("help", "h", false, "help")
	if err := fs.Parse(args); err != nil {
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	if *help {
		fmt.Print(demoHelp)
		return nil
	}
	if *rounds < 1 || *rounds > 20 {
		return &exitErr{Code: 2, Msg: "--rounds must be between 1 and 20"}
	}
	if !*noUI && !netguard.IsLoopbackListen(*listen) {
		return &exitErr{Code: 2, Msg: "demo Studio only listens on loopback (127.0.0.1 / localhost / ::1)"}
	}

	var tmpDir string
	sessionPath := strings.TrimSpace(*outFile)
	if sessionPath == "" {
		var err error
		tmpDir, err = os.MkdirTemp("", "wiretwin-demo-*")
		if err != nil {
			return &exitErr{Code: 2, Msg: err.Error()}
		}
		defer os.RemoveAll(tmpDir)
		sessionPath = filepath.Join(tmpDir, "demo.wt")
	} else {
		if err := os.MkdirAll(filepath.Dir(sessionPath), 0o755); err != nil {
			return &exitErr{Code: 2, Msg: err.Error()}
		}
	}

	v1URL, stopV1, err := startDemoTarget("v1")
	if err != nil {
		return &exitErr{Code: 2, Msg: "start demo v1: " + err.Error()}
	}
	defer stopV1()
	v2URL, stopV2, err := startDemoTarget("v2")
	if err != nil {
		return &exitErr{Code: 2, Msg: "start demo v2: " + err.Error()}
	}
	defer stopV2()

	// Step 1: Record a live stateful workflow against v1 through WireTwin's proxy.
	st, err := storage.Open(sessionPath)
	if err != nil {
		return &exitErr{Code: 2, Msg: "open demo session: " + err.Error()}
	}
	sess, err := st.CreateSession("wiretwin-demo", "demo")
	if err != nil {
		_ = st.Close()
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	upURL, _ := url.Parse(v1URL)
	red, _ := redact.New("mask", nil)
	rec := proxy.NewRecorder(st, sess.ID, upURL, red)
	recLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		rec.Close()
		_ = st.Close()
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	recSrv := &http.Server{Handler: rec.Handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = recSrv.Serve(recLn) }()
	proxyBase := "http://" + recLn.Addr().String()

	client := &http.Client{Timeout: 5 * time.Second}
	doReq := func(method, p string, body string) map[string]any {
		var rdr io.Reader
		if body != "" {
			rdr = bytes.NewBufferString(body)
		}
		req, _ := http.NewRequest(method, proxyBase+p, rdr)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil
		}
		defer resp.Body.Close()
		var m map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&m)
		return m
	}

	// Execute realistic stateful workflow (3 iterations so URL clustering, causal graph and noise classifier all shine).
	for i := 0; i < 3; i++ {
		prodID := fmt.Sprintf("prod_%d", i+1)
		_ = doReq(http.MethodGet, "/api/v1/products/"+prodID, "")
		created := doReq(http.MethodPost, "/api/v1/orders", fmt.Sprintf(`{"product_id":%q}`, prodID))
		if oid, ok := created["id"].(string); ok && oid != "" {
			_ = doReq(http.MethodGet, "/api/v1/orders/"+oid, "")
			_ = doReq(http.MethodPost, "/api/v1/orders/"+oid+"/cancel", "")
			_ = doReq(http.MethodPost, "/api/v1/orders/"+oid+"/pay", "")
		}
	}

	sctx, scancel := context.WithTimeout(context.Background(), 2*time.Second)
	_ = recSrv.Shutdown(sctx)
	scancel()
	rec.Close()

	// Step 2: Analyze session.
	analysis, err := infer.AnalyzeAndSave(st, sess.ID, nil)
	if err != nil {
		_ = st.Close()
		return &exitErr{Code: 2, Msg: "analyze demo: " + err.Error()}
	}

	// Step 3: Semantic diff v1 vs v2.
	diffRes, err := diff.Run(st, sess.ID, diff.Options{
		SessionID: sess.ID,
		TargetA:   v1URL,
		TargetB:   v2URL,
		Rounds:    *rounds,
		Timeout:   5 * time.Second,
	})
	if err != nil {
		_ = st.Close()
		return &exitErr{Code: 2, Msg: "diff demo: " + err.Error()}
	}

	fmt.Printf("WireTwin Interactive Demo ready!\n")
	fmt.Printf("  Session:     %s (%d exchanges, %d endpoints, %d causal edges, %d noise fields)\n",
		sessionPath, analysis.Stats.ExchangeCount, analysis.Stats.EndpointCount, analysis.Stats.EdgeCount, analysis.Stats.NoiseFieldCount)
	fmt.Printf("  Targets:     baseline(v1)=%s  candidate(v2)=%s\n", v1URL, v2URL)
	fmt.Printf("  Diff result: health=%d/100  active_regressions=%d  noise_masked=%d\n",
		diffRes.Summary.HealthScore, diffRes.Summary.Regressions, diffRes.Summary.NoiseMasked)

	if *noUI {
		_ = st.Close()
		return nil
	}

	studio, err := server.New(st, server.Options{
		SessionID:       sess.ID,
		TargetA:         v1URL,
		TargetB:         v2URL,
		Rounds:          *rounds,
		SessionPath:     sessionPath,
		SkipInitialDiff: true,
	})
	if err != nil {
		_ = st.Close()
		return &exitErr{Code: 2, Msg: "start demo studio: " + err.Error()}
	}
	defer func() {
		studio.Close()
		_ = st.Close()
	}()
	studio.SetPrecomputedDiff(diffRes)

	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("listen %s: %v", *listen, err)}
	}
	studioURL := "http://" + ln.Addr().String()
	fmt.Printf("  Web Studio:  %s  (press Ctrl+C to stop)\n", studioURL)
	if *openBrowserFlag {
		openBrowser(studioURL)
	}
	hs := &http.Server{Handler: studio.Handler(), ReadHeaderTimeout: 10 * time.Second}
	errCh := make(chan error, 1)
	go func() {
		if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()
	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, shutdownSignals()...)
	defer signal.Stop(sigCh)
	select {
	case err := <-errCh:
		if err != nil {
			return &exitErr{Code: 2, Msg: err.Error()}
		}
	case <-sigCh:
		fmt.Println("\nStopping WireTwin demo...")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	_ = hs.Shutdown(ctx)
	cancel()
	return nil
}

func loadProjectConfig(explicit string) (*config.ProjectConfig, error) {
	cfg, _, err := config.Discover(explicit)
	if err != nil {
		return nil, &exitErr{Code: 2, Msg: err.Error()}
	}
	return cfg, nil
}
