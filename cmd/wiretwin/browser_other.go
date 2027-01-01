//go:build !windows

package main

import (
	"os/exec"
	"runtime"
	"strings"
)

func openBrowser(u string) {
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		return
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("open", u)
	} else {
		cmd = exec.Command("xdg-open", u)
	}
	_ = cmd.Start()
}
