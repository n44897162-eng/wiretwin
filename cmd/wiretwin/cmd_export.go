package main

import (
	"fmt"
	"strings"

	"github.com/spf13/pflag"

	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/exporter"
	"github.com/n44897162-eng/wiretwin/internal/infer"
)

const exportHelp = `Usage: wiretwin export <session.wt> --format openapi|pytest|k6|postman|rules --out <dir> [flags]
  --config <file>        Project config YAML (default: auto-discover wiretwin.yaml)
  --format <fmt>         openapi | pytest | k6 | postman | rules
  --out <dir>            Output directory
  --rules <file>         Noise rule overrides (.wiretwin-rules.yaml)
  --session <id>         Session id inside the database (default: latest)
`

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
