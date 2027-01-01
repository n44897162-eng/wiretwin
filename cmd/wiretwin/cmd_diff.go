package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/pflag"

	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/notify"
	"github.com/n44897162-eng/wiretwin/internal/reqopt"
)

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
