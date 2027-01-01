package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/pflag"

	"github.com/n44897162-eng/wiretwin/internal/notify"
	"github.com/n44897162-eng/wiretwin/internal/trend"
)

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
