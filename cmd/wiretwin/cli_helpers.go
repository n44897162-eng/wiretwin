package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/pflag"

	"github.com/n44897162-eng/wiretwin/internal/grpcproto"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

type exitErr struct {
	Code   int
	Msg    string
	Silent bool
}

func (e *exitErr) Error() string { return e.Msg }

var errHelp = errors.New("help requested")

func parseFlags(fs *pflag.FlagSet, args []string, help string) ([]string, error) {
	fs.SetInterspersed(true)
	fs.SortFlags = false
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			fmt.Print(help)
			return nil, errHelp
		}
		return nil, &exitErr{Code: 2, Msg: fmt.Sprintf("wiretwin: %v\n\n%s", err, help)}
	}
	return fs.Args(), nil
}

func openStore(path string) (*storage.Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, &exitErr{Code: 2, Msg: "session path is required"}
	}
	if _, err := os.Stat(path); err != nil {
		return nil, &exitErr{Code: 2, Msg: fmt.Sprintf("session file %q not accessible: %v", path, err)}
	}
	st, err := storage.Open(path)
	if err != nil {
		return nil, &exitErr{Code: 2, Msg: fmt.Sprintf("open session %q: %v", path, err)}
	}
	return st, nil
}

func resolveSession(st *storage.Store, id string) (*model.Session, error) {
	if strings.TrimSpace(id) != "" {
		sess, err := st.GetSession(id)
		if err != nil {
			return nil, &exitErr{Code: 2, Msg: fmt.Sprintf("session %q not found", id)}
		}
		return sess, nil
	}
	sess, err := st.LatestSession()
	if errors.Is(err, storage.ErrNotFound) {
		return nil, &exitErr{Code: 2, Msg: "no session found in database"}
	}
	if err != nil {
		return nil, &exitErr{Code: 2, Msg: err.Error()}
	}
	return sess, nil
}

func listenOrSuggest(addr string) (net.Listener, error) {
	ln, err := net.Listen("tcp", addr)
	if err == nil {
		return ln, nil
	}
	host, portStr, perr := net.SplitHostPort(addr)
	if perr != nil {
		return nil, &exitErr{Code: 2, Msg: fmt.Sprintf("listen %s failed: %v", addr, err)}
	}
	port, _ := strconv.Atoi(portStr)
	suggestion := ""
	for p := port + 1; p <= port+20 && p < 65535; p++ {
		alt := net.JoinHostPort(host, strconv.Itoa(p))
		if l2, e2 := net.Listen("tcp", alt); e2 == nil {
			_ = l2.Close()
			suggestion = alt
			break
		}
	}
	msg := fmt.Sprintf("wiretwin: cannot listen on %s: %v", addr, err)
	if suggestion != "" {
		msg += fmt.Sprintf(" (port occupied; try --listen %s)", suggestion)
	}
	return nil, &exitErr{Code: 2, Msg: msg}
}

func loadProtoSchema(sessionPath string, protoFiles, protoDirs []string, reflectURL string) (*grpcproto.Schema, error) {
	schema, err := grpcproto.Load(sessionPath, protoFiles, protoDirs, reflectURL, 10)
	if err != nil {
		return nil, &exitErr{Code: 2, Msg: fmt.Sprintf("load proto schema: %v", err)}
	}
	return schema, nil
}

func inferFormat(report, explicit string) (string, error) {
	f := strings.ToLower(strings.TrimSpace(explicit))
	if f == "" {
		switch strings.ToLower(filepath.Ext(report)) {
		case ".json":
			f = "json"
		case ".xml":
			f = "junit"
		case ".sarif":
			f = "sarif"
		default:
			f = "md"
		}
	}
	switch f {
	case "md", "markdown", "json", "junit", "xml", "sarif", "pr-comment", "pr_comment", "github":
		return f, nil
	}
	return "", &exitErr{Code: 2, Msg: fmt.Sprintf("unsupported report format %q (want md, json, junit, sarif or pr-comment)", explicit)}
}

func removeStoreFiles(path string) {
	for _, suffix := range []string{"", "-wal", "-shm"} {
		_ = os.Remove(path + suffix)
	}
}

func sameFilePath(a, b string) bool {
	if fa, err := os.Stat(a); err == nil {
		if fb, err := os.Stat(b); err == nil {
			return os.SameFile(fa, fb)
		}
	}
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	if resolved, err := filepath.EvalSymlinks(absA); err == nil {
		absA = resolved
	}
	if resolved, err := filepath.EvalSymlinks(absB); err == nil {
		absB = resolved
	}
	absA = filepath.Clean(absA)
	absB = filepath.Clean(absB)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(absA, absB)
	}
	return absA == absB
}

func openNewStore(path string, force bool) (*storage.Store, error) {
	if _, err := os.Stat(path); err == nil {
		if !force {
			return nil, &exitErr{Code: 2, Msg: fmt.Sprintf("output %s already exists (use --force to overwrite)", path)}
		}
		removeStoreFiles(path)
	}
	st, err := storage.Open(path)
	if err != nil {
		return nil, &exitErr{Code: 2, Msg: fmt.Sprintf("open output store: %v", err)}
	}
	return st, nil
}

func parseFlexibleTime(raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return &t, nil
		}
	}
	if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
		if n > 1e12 {
			t := time.UnixMilli(n)
			return &t, nil
		}
		t := time.Unix(n, 0)
		return &t, nil
	}
	return nil, fmt.Errorf("invalid time %q (use RFC3339 or Unix timestamp)", raw)
}
