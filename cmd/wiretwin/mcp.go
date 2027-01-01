package main

import (
	"fmt"
	"os"

	"github.com/spf13/pflag"

	"github.com/n44897162-eng/wiretwin/internal/config"
	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/llm"
	"github.com/n44897162-eng/wiretwin/internal/mcp"
)

const mcpHelp = `Usage: wiretwin mcp [flags]

Start WireTwin's built-in stdio MCP (Model Context Protocol) server so AI coding
agents (Claude Code, Cursor, Antigravity, etc.) can inspect sessions, analyze
causal graphs, run semantic diffs, export repro slices, and query trend baselines.

Flags:
  --config <file>        Project config YAML (default: auto-discover wiretwin.yaml)
  --session <file.wt>    Default .wt session file
  --session-dir <dir>    Allowed directory for session files & repro outputs (repeatable)
  --trend-db <file>      SQLite trend history database for query_trends
  --rules <file>         Noise rules YAML
  --proto <file>         Protobuf .proto file for gRPC decoding (repeatable)
  --proto-dir <dir>      Directory of .proto files (repeatable)
  --pricing <file>       Custom LLM model pricing YAML/JSON file
`

func resolveLLMPricing(pricingFile string, pcfg *config.ProjectConfig) (llm.PriceTable, error) {
	merged := llm.PriceTable{}
	if pcfg != nil {
		for k, v := range pcfg.LLMPricing {
			merged[k] = llm.Price{
				InputPer1M:      v.InputPer1M,
				OutputPer1M:     v.OutputPer1M,
				CacheReadPer1M:  v.CacheReadPer1M,
				CacheWritePer1M: v.CacheWritePer1M,
			}
		}
		if pricingFile == "" && pcfg.PricingFile != "" {
			pricingFile = pcfg.PricingFile
		}
	}
	if pricingFile != "" {
		pt, err := llm.LoadPricingFile(pricingFile)
		if err != nil {
			return nil, &exitErr{Code: 2, Msg: err.Error()}
		}
		for k, v := range pt {
			merged[k] = v
		}
	}
	if len(merged) == 0 {
		return nil, nil
	}
	return merged, nil
}

func cmdMCP(args []string) error {
	fs := pflag.NewFlagSet("mcp", pflag.ContinueOnError)
	cfgFile := fs.String("config", "", "project config yaml")
	session := fs.String("session", "", "default .wt session path")
	sessionDirs := fs.StringArray("session-dir", nil, "allowed session directory (repeatable)")
	trendDB := fs.String("trend-db", "", "trend history SQLite database")
	rulesFile := fs.String("rules", "", "noise rules YAML")
	protoFiles := fs.StringArray("proto", nil, "protobuf .proto file (repeatable)")
	protoDirs := fs.StringArray("proto-dir", nil, "directory of .proto files (repeatable)")
	pricingFile := fs.String("pricing", "", "custom LLM pricing YAML/JSON")
	pos, err := parseFlags(fs, args, mcpHelp)
	if err != nil {
		return err
	}
	pcfg, err := loadProjectConfig(*cfgFile)
	if err != nil {
		return err
	}
	if !fs.Changed("session") && len(pos) > 0 {
		*session = pos[0]
	}
	if !fs.Changed("session") && *session == "" && pcfg.Session != "" {
		*session = pcfg.Session
	}
	if !fs.Changed("session-dir") && len(pcfg.SessionDirs) > 0 {
		*sessionDirs = pcfg.SessionDirs
	}
	if !fs.Changed("trend-db") && pcfg.TrendDB != "" {
		*trendDB = pcfg.TrendDB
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
	rules, err := diff.DiscoverRules(*rulesFile, *session)
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("load rules: %v", err)}
	}
	pricing, err := resolveLLMPricing(*pricingFile, pcfg)
	if err != nil {
		return err
	}
	srv := mcp.New(mcp.Options{
		Version:        version,
		DefaultSession: *session,
		SessionDirs:    *sessionDirs,
		TrendDB:        *trendDB,
		Rules:          rules,
		ProtoFiles:     *protoFiles,
		ProtoDirs:      *protoDirs,
		LLMPricing:     pricing,
	})
	if err := srv.Serve(os.Stdin, os.Stdout); err != nil {
		return &exitErr{Code: 2, Msg: "mcp server: " + err.Error()}
	}
	return nil
}
