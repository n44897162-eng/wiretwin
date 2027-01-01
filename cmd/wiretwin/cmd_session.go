package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/pflag"

	"github.com/n44897162-eng/wiretwin/internal/sessionops"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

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
