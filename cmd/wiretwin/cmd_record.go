package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/spf13/pflag"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"github.com/n44897162-eng/wiretwin/internal/infer"
	"github.com/n44897162-eng/wiretwin/internal/netguard"
	"github.com/n44897162-eng/wiretwin/internal/proxy"
	"github.com/n44897162-eng/wiretwin/internal/redact"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

const recordHelp = `Usage: wiretwin record --out <session.wt> [flags]
  --upstream <url>       Reverse proxy upstream (http://, https://, h2c://). Omit for forward MITM proxy.
  --listen <addr>        Listen address (default 127.0.0.1:8080)
  --out <session.wt>     Output session database (SQLite WAL + Zstd CAS)
  --redact <mode>        hmac (default) | mask | off
  --import-har <file>    Import a HAR 1.2 file instead of proxying
  --import-postman <file>  Import a Postman Collection v2.1 JSON file instead of proxying
  --name <name>          Session name
  --ca-dir <dir>         MITM CA directory (default ~/.wiretwin/ca)
  --salt-file <file>     HMAC salt file (default ~/.wiretwin/redact.salt)
  --max-size <size>      Maximum stored body bytes (e.g. 500MB; 0 = unlimited)
  --max-exchanges <n>    Maximum recorded exchanges (0 = unlimited)
  --auth-token <token>   Require Bearer/header token on all endpoints
  --allow-insecure-remote  Allow non-loopback listen without auth token
  --insecure-upstream    Skip upstream TLS certificate verification (local test targets)
`

func cmdRecord(args []string) error {
	fs := pflag.NewFlagSet("record", pflag.ContinueOnError)
	upstream := fs.String("upstream", "", "upstream URL")
	listen := fs.String("listen", "127.0.0.1:8080", "listen address")
	out := fs.String("out", "", "output session path")
	redactMode := fs.String("redact", "hmac", "hmac|mask|off")
	importHAR := fs.String("import-har", "", "HAR file to import")
	importPostman := fs.String("import-postman", "", "Postman Collection v2.1 JSON file to import")
	name := fs.String("name", "", "session name")
	caDir := fs.String("ca-dir", "", "MITM CA directory")
	saltFile := fs.String("salt-file", "", "HMAC salt file")
	maxSize := fs.String("max-size", "", "maximum stored body bytes (e.g. 500MB)")
	maxExchanges := fs.Int("max-exchanges", 0, "maximum recorded exchanges (0 = unlimited)")
	authToken := fs.String("auth-token", "", "require Bearer/header token on all endpoints")
	allowInsecure := fs.Bool("allow-insecure-remote", false, "allow non-loopback listen without auth token")
	insecureUpstream := fs.Bool("insecure-upstream", false, "skip upstream TLS certificate verification (local test targets)")
	if _, err := parseFlags(fs, args, recordHelp); err != nil {
		return err
	}
	if *out == "" {
		return &exitErr{Code: 2, Msg: "wiretwin record: --out <session.wt> is required"}
	}
	mode := strings.ToLower(strings.TrimSpace(*redactMode))
	if mode == "" {
		mode = "hmac"
	}
	var salt []byte
	if mode == "hmac" {
		var err error
		salt, err = redact.LoadOrCreateSalt(*saltFile)
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("load redaction salt: %v", err)}
		}
	}
	red, err := redact.New(mode, salt)
	if err != nil {
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	_, outStatErr := os.Stat(*out)
	outExisted := outStatErr == nil

	if *importHAR != "" && *importPostman != "" {
		return &exitErr{Code: 2, Msg: "wiretwin record: --import-har and --import-postman are mutually exclusive"}
	}
	if *importPostman != "" {
		if _, statErr := os.Stat(*importPostman); statErr != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("import Postman: %v", statErr)}
		}
		st, err := storage.Open(*out)
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("open output session: %v", err)}
		}
		defer st.Close()
		sess, err := proxy.ImportPostman(st, *importPostman, red, *name)
		if err != nil {
			_ = st.Close()
			if !outExisted {
				removeStoreFiles(*out)
			}
			return &exitErr{Code: 2, Msg: fmt.Sprintf("import Postman: %v", err)}
		}
		a, aerr := infer.AnalyzeAndSave(st, sess.ID, nil)
		if aerr != nil {
			_ = st.Close()
			if !outExisted {
				removeStoreFiles(*out)
			}
			return &exitErr{Code: 2, Msg: fmt.Sprintf("analyze imported session: %v", aerr)}
		}
		fmt.Printf("Imported Postman collection into session %s (%d exchanges, %d endpoints, %d causal edges)\n  session: %s\n", sess.ID, a.Stats.ExchangeCount, a.Stats.EndpointCount, a.Stats.EdgeCount, *out)
		return nil
	}

	if *importHAR != "" {
		if _, statErr := os.Stat(*importHAR); statErr != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("import HAR: %v", statErr)}
		}
		st, err := storage.Open(*out)
		if err != nil {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("open output session: %v", err)}
		}
		defer st.Close()
		sess, err := proxy.ImportHAR(st, *importHAR, red, *name)
		if err != nil {
			_ = st.Close()
			if !outExisted {
				removeStoreFiles(*out)
			}
			return &exitErr{Code: 2, Msg: fmt.Sprintf("import HAR: %v", err)}
		}
		a, aerr := infer.AnalyzeAndSave(st, sess.ID, nil)
		if aerr != nil {
			_ = st.Close()
			if !outExisted {
				removeStoreFiles(*out)
			}
			return &exitErr{Code: 2, Msg: fmt.Sprintf("analyze imported session: %v", aerr)}
		}
		fmt.Printf("Imported HAR into session %s (%d exchanges, %d endpoints, %d causal edges)\n  session: %s\n", sess.ID, a.Stats.ExchangeCount, a.Stats.EndpointCount, a.Stats.EdgeCount, *out)
		return nil
	}

	var upstreamURL *url.URL
	if strings.TrimSpace(*upstream) != "" {
		u, err := url.Parse(*upstream)
		if err != nil || u.Host == "" {
			return &exitErr{Code: 2, Msg: fmt.Sprintf("invalid --upstream %q", *upstream)}
		}
		switch u.Scheme {
		case "http", "https", "h2c":
		default:
			return &exitErr{Code: 2, Msg: fmt.Sprintf("unsupported upstream scheme %q (want http, https or h2c)", u.Scheme)}
		}
		upstreamURL = u
	}
	if err := netguard.ValidateListen(*listen, *authToken, *allowInsecure); err != nil {
		return &exitErr{Code: 2, Msg: "wiretwin record: " + err.Error()}
	}
	maxBytes, err := proxy.ParseByteSize(*maxSize)
	if err != nil {
		return &exitErr{Code: 2, Msg: fmt.Sprintf("invalid --max-size: %v", err)}
	}
	ln, err := listenOrSuggest(*listen)
	if err != nil {
		return err
	}
	var ca *proxy.CA
	if upstreamURL == nil {
		ca, err = proxy.InitCA(*caDir)
		if err != nil {
			_ = ln.Close()
			return &exitErr{Code: 2, Msg: fmt.Sprintf("init MITM CA: %v", err)}
		}
	}
	st, err := storage.Open(*out)
	if err != nil {
		_ = ln.Close()
		return &exitErr{Code: 2, Msg: fmt.Sprintf("open output session: %v", err)}
	}
	defer st.Close()
	sessionName := *name
	if sessionName == "" {
		base := filepath.Base(*out)
		sessionName = strings.TrimSuffix(base, filepath.Ext(base))
	}
	sess, err := st.CreateSession(sessionName, "proxy")
	if err != nil {
		_ = ln.Close()
		if !outExisted {
			_ = st.Close()
			removeStoreFiles(*out)
		}
		return &exitErr{Code: 2, Msg: err.Error()}
	}
	recOpts := []proxy.RecorderOption{proxy.WithCA(ca), proxy.WithLimits(maxBytes, *maxExchanges)}
	if *insecureUpstream {
		recOpts = append(recOpts, proxy.WithUpstreamTLSConfig(&tls.Config{InsecureSkipVerify: true}))
	}
	rec := proxy.NewRecorder(st, sess.ID, upstreamURL, red, recOpts...)
	shutdownCh := make(chan struct{})
	var once sync.Once
	triggerShutdown := func() { once.Do(func() { close(shutdownCh) }) }
	mux := http.NewServeMux()
	mux.HandleFunc("/__wiretwin/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok", "session_id": sess.ID, "stats": rec.Stats()})
	})
	mux.HandleFunc("/__wiretwin/stats", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(rec.Stats())
	})
	mux.HandleFunc("/__wiretwin/shutdown", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST required", http.StatusMethodNotAllowed)
			return
		}
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
			http.Error(w, "local only", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"shutting_down"}`))
		go triggerShutdown()
	})
	mux.Handle("/", rec.Handler())
	recordHandler := h2c.NewHandler(netguard.WrapAuth(mux, *authToken), &http2.Server{})
	srv := &http.Server{Handler: recordHandler, ReadHeaderTimeout: 15 * time.Second}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, "wiretwin record: server error:", err)
		}
	}()
	modeDesc := "forward MITM proxy"
	if upstreamURL != nil {
		modeDesc = "reverse proxy → " + upstreamURL.String()
	}
	fmt.Printf("WireTwin recording proxy\n  listen:  http://%s\n  mode:    %s\n  session: %s\n  output:  %s\n  redact:  %s\n  stop:    Ctrl+C or POST http://%s/__wiretwin/shutdown\n", ln.Addr().String(), modeDesc, sess.ID, *out, red.Mode(), ln.Addr().String())
	if ca != nil {
		fmt.Printf("  MITM CA: %s\n", ca.CertPath())
	}
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, shutdownSignals()...)
	select {
	case <-sigCh:
	case <-shutdownCh:
	}
	signal.Stop(sigCh)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	_ = srv.Shutdown(ctx)
	cancel()
	rec.Close()
	stats := rec.Stats()
	integrity, _ := st.IntegrityCheck()
	_ = st.Checkpoint()
	fmt.Printf("Recording stopped. Session %s saved to %s (recorded=%v, errors=%v, integrity=%s)\n", sess.ID, *out, stats["recorded"], stats["errors"], integrity)
	return nil
}
