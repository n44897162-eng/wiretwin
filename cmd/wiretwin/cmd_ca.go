package main

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/pflag"

	"github.com/n44897162-eng/wiretwin/internal/proxy"
)

const caHelp = `Usage:
  wiretwin ca init [--dir <ca-dir>]
  wiretwin ca export [--dir <ca-dir>] [--out <pem-file>]
`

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
