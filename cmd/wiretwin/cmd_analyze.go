package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/pflag"

	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/infer"
)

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
