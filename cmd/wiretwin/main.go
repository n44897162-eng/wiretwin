package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
)

var (
	version   = "1.0.0"
	commit    = "none"
	buildDate = "unknown"
)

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
