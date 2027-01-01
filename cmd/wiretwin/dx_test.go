package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompletionScripts(t *testing.T) {
	for _, sh := range []string{"bash", "zsh", "powershell", "fish"} {
		script, err := generateCompletionScript(sh)
		if err != nil {
			t.Fatalf("completion %s failed: %v", sh, err)
		}
		if !strings.Contains(script, "wiretwin") || !strings.Contains(script, "demo") || !strings.Contains(script, "mcp") {
			t.Fatalf("completion %s missing expected commands", sh)
		}
	}
	if _, err := generateCompletionScript("cmdexe"); err == nil {
		t.Fatal("expected error for unsupported shell")
	}
}

func TestDemoNoUIEndToEnd(t *testing.T) {
	out := filepath.Join(t.TempDir(), "demo.wt")
	if err := cmdDemo([]string{"--no-ui", "--rounds", "2", "--out", out}); err != nil {
		t.Fatalf("cmdDemo --no-ui failed: %v", err)
	}
	st, err := os.Stat(out)
	if err != nil || st.Size() == 0 {
		t.Fatalf("expected non-empty demo session at %s: err=%v", out, err)
	}
	// Verify wiretwin.yaml supplies default session to analyze.
	cfgPath := filepath.Join(filepath.Dir(out), "wiretwin.yaml")
	if err := os.WriteFile(cfgPath, []byte("session: demo.wt\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := cmdAnalyze([]string{"--config", cfgPath, "--json"}); err != nil {
		t.Fatalf("cmdAnalyze with --config failed: %v", err)
	}
	st2, err := openStore(out)
	if err != nil {
		t.Fatalf("open demo store: %v", err)
	}
	defer st2.Close()
	sess, err := st2.LatestSession()
	if err != nil {
		t.Fatalf("latest session: %v", err)
	}
	a, err := st2.GetAnalysis(sess.ID)
	if err != nil || a == nil {
		t.Fatalf("get analysis: %v", err)
	}
	if a.Stats.ExchangeCount != 15 || a.Stats.EndpointCount != 5 || a.Stats.EdgeCount < 6 || a.Stats.NoiseFieldCount == 0 {
		t.Fatalf("unexpected demo analysis stats: %+v", a.Stats)
	}
}
