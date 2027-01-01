// Package mcp implements WireTwin's built-in stdio Model Context Protocol (MCP)
// server (JSON-RPC 2.0) so AI coding agents can directly inspect sessions,
// analyze causal graphs, run semantic diffs, generate repro slices, and query
// trend baselines without external SDK dependencies.
package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/grpcproto"
	"github.com/n44897162-eng/wiretwin/internal/infer"
	"github.com/n44897162-eng/wiretwin/internal/llm"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/sessionops"
	"github.com/n44897162-eng/wiretwin/internal/storage"
	"github.com/n44897162-eng/wiretwin/internal/trend"
)

const (
	protocolVersion = "2024-11-05"
	maxLineBytes    = 4 << 20
)

// Options configures the WireTwin MCP server and its filesystem allowlist.
type Options struct {
	Version        string
	DefaultSession string
	SessionDirs    []string
	TrendDB        string
	Rules          []model.NoiseRule
	ProtoFiles     []string
	ProtoDirs      []string
	LLMPricing     llm.PriceTable
}

type Server struct {
	opts        Options
	allowedDirs []string
}

func New(opts Options) *Server {
	if strings.TrimSpace(opts.Version) == "" {
		opts.Version = "1.0.0"
	}
	dirSet := map[string]bool{}
	addDir := func(d string) {
		d = strings.TrimSpace(d)
		if d == "" {
			return
		}
		if abs, err := filepath.Abs(d); err == nil {
			dirSet[abs] = true
		}
	}
	for _, d := range opts.SessionDirs {
		addDir(d)
	}
	if opts.DefaultSession != "" {
		if abs, err := filepath.Abs(opts.DefaultSession); err == nil {
			opts.DefaultSession = abs
			addDir(filepath.Dir(abs))
		}
	}
	if len(dirSet) == 0 {
		if cwd, err := os.Getwd(); err == nil {
			addDir(cwd)
		}
	}
	dirs := make([]string, 0, len(dirSet))
	for d := range dirSet {
		dirs = append(dirs, d)
	}
	return &Server{opts: opts, allowedDirs: dirs}
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Serve runs the newline-delimited JSON-RPC 2.0 loop until EOF.
func (s *Server) Serve(r io.Reader, w io.Writer) error {
	br := bufio.NewReaderSize(r, 64*1024)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	for {
		line, err := readLineLimited(br, maxLineBytes)
		if errors.Is(err, io.EOF) && len(line) == 0 {
			return nil
		}
		if err != nil && !errors.Is(err, io.EOF) {
			_ = enc.Encode(rpcResponse{
				JSONRPC: "2.0",
				ID:      json.RawMessage("null"),
				Error:   &rpcError{Code: -32600, Message: err.Error()},
			})
			return err
		}
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) == 0 {
			if errors.Is(err, io.EOF) {
				return nil
			}
			continue
		}
		resp := s.HandleRaw(trimmed)
		if resp != nil {
			if werr := enc.Encode(resp); werr != nil {
				return werr
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
	}
}

func readLineLimited(br *bufio.Reader, limit int) ([]byte, error) {
	var buf []byte
	for {
		part, isPrefix, err := br.ReadLine()
		if len(buf)+len(part) > limit {
			return nil, fmt.Errorf("JSON-RPC line exceeds %d bytes limit", limit)
		}
		buf = append(buf, part...)
		if err != nil {
			return buf, err
		}
		if !isPrefix {
			return buf, nil
		}
	}
}

// HandleRaw processes a single JSON-RPC request and returns nil for notifications.
func (s *Server) HandleRaw(raw []byte) *rpcResponse {
	var req rpcRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return &rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{Code: -32700, Message: "parse error: " + err.Error()}}
	}
	isNotification := len(bytes.TrimSpace(req.ID)) == 0
	if req.JSONRPC != "2.0" {
		if isNotification {
			return nil
		}
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32600, Message: "jsonrpc must be 2.0"}}
	}
	switch req.Method {
	case "initialize":
		if isNotification {
			return nil
		}
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": protocolVersion,
				"capabilities": map[string]any{
					"tools": map[string]any{},
				},
				"serverInfo": map[string]any{
					"name":    "wiretwin",
					"version": s.opts.Version,
				},
			},
		}
	case "notifications/initialized", "notifications/cancelled":
		return nil
	case "ping":
		if isNotification {
			return nil
		}
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}
	case "tools/list":
		if isNotification {
			return nil
		}
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"tools": toolDefinitions()}}
	case "tools/call":
		if isNotification {
			return nil
		}
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "invalid params: " + err.Error()}}
		}
		res, toolErr := s.callTool(params.Name, params.Arguments)
		if toolErr != nil {
			return &rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]any{
					"content": []map[string]any{{"type": "text", "text": toolErr.Error()}},
					"isError": true,
				},
			}
		}
		b, _ := json.MarshalIndent(res, "", "  ")
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content": []map[string]any{{"type": "text", "text": string(b)}},
				"isError": false,
			},
		}
	default:
		if isNotification {
			return nil
		}
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32601, Message: "method not found: " + req.Method}}
	}
}

func toolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"name":        "inspect_session",
			"description": "Inspect a WireTwin .wt session: metadata, exchange/endpoint/causal-edge/noise stats, and aggregated LLM token/cost estimates.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"session_path": map[string]any{"type": "string", "description": "Path to .wt file (optional when server has a default session)"},
				},
			},
		},
		{
			"name":        "list_endpoints",
			"description": "List inferred endpoint clusters in a WireTwin session with optional protocol/method/query filter.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"session_path": map[string]any{"type": "string"},
					"protocol":     map[string]any{"type": "string", "description": "Filter by protocol: http, sse, ws, grpc, graphql"},
					"method":       map[string]any{"type": "string"},
					"query":        map[string]any{"type": "string", "description": "Substring match on endpoint template"},
				},
			},
		},
		{
			"name":        "get_exchange",
			"description": "Fetch full details of a recorded exchange by ID, including decoded request/response previews, gRPC frames, and LLM semantic/cost/prompt analysis.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"exchange_id"},
				"properties": map[string]any{
					"session_path": map[string]any{"type": "string"},
					"exchange_id":  map[string]any{"type": "integer"},
				},
			},
		},
		{
			"name":        "analyze_session",
			"description": "Run or load full causal graph, FSM, endpoint clustering, and dynamic noise analysis for a WireTwin session.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"session_path": map[string]any{"type": "string"},
					"recompute":    map[string]any{"type": "boolean", "description": "Force re-running analysis even if cached"},
				},
			},
		},
		{
			"name":        "run_diff",
			"description": "Replay a WireTwin session against baseline target_a and candidate target_b to detect semantic, latency, LLM, and gRPC regressions.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"target_a", "target_b"},
				"properties": map[string]any{
					"session_path": map[string]any{"type": "string"},
					"target_a":     map[string]any{"type": "string", "description": "Baseline HTTP(S) target URL"},
					"target_b":     map[string]any{"type": "string", "description": "Candidate HTTP(S) target URL"},
					"rounds":       map[string]any{"type": "integer", "description": "Sampling rounds (1-20, default 3)"},
					"safe_only":    map[string]any{"type": "boolean", "description": "Replay only GET/HEAD/OPTIONS requests"},
				},
			},
		},
		{
			"name":        "export_repro",
			"description": "Extract selected exchange IDs (with optional causal closure) into a minimal reproducible .wt session inside an allowed directory.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"exchange_ids", "out_path"},
				"properties": map[string]any{
					"session_path": map[string]any{"type": "string"},
					"exchange_ids": map[string]any{"type": "array", "items": map[string]any{"type": "integer"}},
					"with_causal":  map[string]any{"type": "boolean", "description": "Include upstream/downstream causal closure (default true)"},
					"out_path":     map[string]any{"type": "string", "description": "Output .wt file path within allowed directories"},
				},
			},
		},
		{
			"name":        "query_trends",
			"description": "Query the SQLite trend baseline database and check for consecutive regression degradation.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"window": map[string]any{"type": "integer", "description": "Consecutive degrading run window (default 5)"},
					"limit":  map[string]any{"type": "integer", "description": "Max recent runs to return (default 20)"},
				},
			},
		},
	}
}

func (s *Server) resolveAllowedSession(raw string) (string, error) {
	p := strings.TrimSpace(raw)
	if p == "" {
		p = s.opts.DefaultSession
	}
	if p == "" {
		return "", errors.New("session_path is required (or launch `wiretwin mcp --session <file.wt>`)")
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(filepath.Ext(abs), ".wt") {
		return "", errors.New("only .wt session files are allowed")
	}
	if !pathWithinAllowed(abs, s.allowedDirs) {
		return "", fmt.Errorf("session_path %q is outside allowed session directories", p)
	}
	return abs, nil
}

func (s *Server) resolveAllowedOutput(raw string) (string, error) {
	p := strings.TrimSpace(raw)
	if p == "" {
		return "", errors.New("out_path is required")
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(filepath.Ext(abs), ".wt") {
		return "", errors.New("out_path must end with .wt")
	}
	if !pathWithinAllowed(filepath.Dir(abs), s.allowedDirs) {
		return "", fmt.Errorf("out_path %q is outside allowed directories", p)
	}
	return abs, nil
}

func resolveReal(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		abs = filepath.Clean(p)
	}
	if r, err := filepath.EvalSymlinks(abs); err == nil {
		return r
	}
	var tail []string
	cur := abs
	for {
		parent := filepath.Dir(cur)
		if parent == cur {
			return abs
		}
		tail = append([]string{filepath.Base(cur)}, tail...)
		cur = parent
		if r, err := filepath.EvalSymlinks(cur); err == nil {
			return filepath.Join(append([]string{r}, tail...)...)
		}
	}
}

func pathWithinAllowed(target string, dirs []string) bool {
	realTarget := resolveReal(target)
	for _, d := range dirs {
		base := resolveReal(d)
		rel, err := filepath.Rel(base, realTarget)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
			continue
		}
		return true
	}
	return false
}

func argStr(args map[string]any, key string) string {
	if args == nil {
		return ""
	}
	if s, ok := args[key].(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

func argBool(args map[string]any, key string, def bool) bool {
	if args == nil {
		return def
	}
	if b, ok := args[key].(bool); ok {
		return b
	}
	return def
}

func argInt(args map[string]any, key string, def int) int {
	if args == nil {
		return def
	}
	switch v := args[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	}
	return def
}

func (s *Server) callTool(name string, args map[string]any) (any, error) {
	switch name {
	case "inspect_session":
		return s.toolInspectSession(args)
	case "list_endpoints":
		return s.toolListEndpoints(args)
	case "get_exchange":
		return s.toolGetExchange(args)
	case "analyze_session":
		return s.toolAnalyzeSession(args)
	case "run_diff":
		return s.toolRunDiff(args)
	case "export_repro":
		return s.toolExportRepro(args)
	case "query_trends":
		return s.toolQueryTrends(args)
	default:
		return nil, fmt.Errorf("unknown tool %q", name)
	}
}

func (s *Server) openAndAnalyze(sessionPath string, force bool) (*storage.Store, *model.Session, *model.Analysis, *grpcproto.Schema, error) {
	st, err := storage.Open(sessionPath)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	sess, err := st.LatestSession()
	if err != nil {
		_ = st.Close()
		return nil, nil, nil, nil, err
	}
	schema, _ := grpcproto.Load(sessionPath, s.opts.ProtoFiles, s.opts.ProtoDirs, "", 5)
	var a *model.Analysis
	if !force {
		a, _ = st.GetAnalysis(sess.ID)
	}
	if a == nil {
		a, err = infer.AnalyzeAndSaveWithOptions(st, sess.ID, s.opts.Rules, infer.AnalyzeOptions{ProtoSchema: schema})
		if err != nil {
			_ = st.Close()
			return nil, nil, nil, nil, err
		}
	}
	return st, sess, a, schema, nil
}

func (s *Server) toolInspectSession(args map[string]any) (any, error) {
	p, err := s.resolveAllowedSession(argStr(args, "session_path"))
	if err != nil {
		return nil, err
	}
	st, sess, a, _, err := s.openAndAnalyze(p, false)
	if err != nil {
		return nil, err
	}
	defer st.Close()
	exchanges, _ := st.ListExchanges(sess.ID)
	var llmCalls int
	var totalCostUSD float64
	var totalInTok, totalOutTok int
	for _, ex := range exchanges {
		respBody, err := infer.DecodeExchangeBody(st, ex, false)
		if err != nil || len(respBody) == 0 {
			continue
		}
		if !llm.IsLLMExchange(ex.Path, ex.RequestContentType, ex.ResponseContentType, respBody) {
			continue
		}
		parsed := llm.ParseResponse(respBody, ex.ResponseContentType, ex.Path, ex.Protocol == model.ProtoSSE, float64(ex.DurationNs)/1e6, float64(ex.TTFTNs)/1e6)
		if parsed.Detected {
			reqBody, _ := infer.DecodeExchangeBody(st, ex, true)
			llm.Enrich(&parsed, reqBody, s.opts.LLMPricing)
			llmCalls++
			totalInTok += parsed.Usage.InputTokens
			totalOutTok += parsed.Usage.OutputTokens
			if parsed.Cost != nil && parsed.Cost.Estimated {
				totalCostUSD += parsed.Cost.TotalUSD
			}
		}
	}
	return map[string]any{
		"session_path": p,
		"session":      sess,
		"stats":        a.Stats,
		"llm_summary": map[string]any{
			"exchanges":           llmCalls,
			"total_input_tokens":  totalInTok,
			"total_output_tokens": totalOutTok,
			"estimated_total_usd": totalCostUSD,
		},
	}, nil
}

func (s *Server) toolListEndpoints(args map[string]any) (any, error) {
	p, err := s.resolveAllowedSession(argStr(args, "session_path"))
	if err != nil {
		return nil, err
	}
	st, _, a, _, err := s.openAndAnalyze(p, false)
	if err != nil {
		return nil, err
	}
	defer st.Close()
	protoFilter := strings.ToLower(argStr(args, "protocol"))
	methodFilter := strings.ToUpper(argStr(args, "method"))
	q := strings.ToLower(argStr(args, "query"))
	out := make([]model.EndpointInfo, 0, len(a.Endpoints))
	for _, ep := range a.Endpoints {
		if protoFilter != "" && strings.ToLower(ep.Protocol) != protoFilter {
			continue
		}
		if methodFilter != "" && strings.ToUpper(ep.Method) != methodFilter {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(ep.Template), q) {
			continue
		}
		out = append(out, ep)
	}
	return map[string]any{"count": len(out), "endpoints": out}, nil
}

func (s *Server) toolGetExchange(args map[string]any) (any, error) {
	p, err := s.resolveAllowedSession(argStr(args, "session_path"))
	if err != nil {
		return nil, err
	}
	id := int64(argInt(args, "exchange_id", 0))
	if id <= 0 {
		return nil, errors.New("exchange_id must be a positive integer")
	}
	st, sess, _, schema, err := s.openAndAnalyze(p, false)
	if err != nil {
		return nil, err
	}
	defer st.Close()
	ex, err := st.GetExchange(id)
	if err != nil || ex == nil || ex.SessionID != sess.ID {
		return nil, fmt.Errorf("exchange %d not found in session %s", id, sess.ID)
	}
	reqBody, _ := infer.DecodeExchangeBody(st, ex, true)
	respBody, _ := infer.DecodeExchangeBody(st, ex, false)
	res := map[string]any{
		"exchange":         ex,
		"request_preview":  previewLimit(reqBody, 8192),
		"response_preview": previewLimit(respBody, 8192),
	}
	if llm.IsLLMExchange(ex.Path, ex.RequestContentType, ex.ResponseContentType, respBody) {
		parsed := llm.ParseResponse(respBody, ex.ResponseContentType, ex.Path, ex.Protocol == model.ProtoSSE, float64(ex.DurationNs)/1e6, float64(ex.TTFTNs)/1e6)
		if parsed.Detected {
			llm.Enrich(&parsed, reqBody, s.opts.LLMPricing)
			res["llm"] = parsed
		}
	}
	if schema != nil && ex.Protocol == model.ProtoGRPC {
		if m := schema.MethodForPath(ex.Path); m != nil {
			ginfo := map[string]any{"method": m.FullName}
			if _, frames, derr := grpcproto.DecodeBody(schema, ex.Path, "request", reqBody); derr == nil {
				ginfo["request_frames"] = frames
			}
			if _, frames, derr := grpcproto.DecodeBody(schema, ex.Path, "response", respBody); derr == nil {
				ginfo["response_frames"] = frames
			}
			res["grpc"] = ginfo
		}
	}
	return res, nil
}

func previewLimit(b []byte, limit int) string {
	if len(b) == 0 {
		return ""
	}
	if len(b) > limit {
		return string(b[:limit]) + "...(truncated)"
	}
	return string(b)
}

func (s *Server) toolAnalyzeSession(args map[string]any) (any, error) {
	p, err := s.resolveAllowedSession(argStr(args, "session_path"))
	if err != nil {
		return nil, err
	}
	st, _, a, _, err := s.openAndAnalyze(p, argBool(args, "recompute", false))
	if err != nil {
		return nil, err
	}
	defer st.Close()
	return a, nil
}

func (s *Server) toolRunDiff(args map[string]any) (any, error) {
	p, err := s.resolveAllowedSession(argStr(args, "session_path"))
	if err != nil {
		return nil, err
	}
	targetA := argStr(args, "target_a")
	targetB := argStr(args, "target_b")
	if targetA == "" || targetB == "" {
		return nil, errors.New("target_a and target_b are required")
	}
	rounds := argInt(args, "rounds", 3)
	if rounds < 1 || rounds > 20 {
		return nil, errors.New("rounds must be between 1 and 20")
	}
	st, sess, _, schema, err := s.openAndAnalyze(p, false)
	if err != nil {
		return nil, err
	}
	defer st.Close()
	res, err := diff.Run(st, sess.ID, diff.Options{
		SessionID:   sess.ID,
		TargetA:     targetA,
		TargetB:     targetB,
		Rounds:      rounds,
		Timeout:     15 * time.Second,
		Rules:       s.opts.Rules,
		SafeOnly:    argBool(args, "safe_only", false),
		ProtoSchema: schema,
		LLMPricing:  s.opts.LLMPricing,
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"summary":      res.Summary,
		"findings":     res.Findings,
		"noise_masked": len(res.Masked),
		"latency":      res.Latency,
	}, nil
}

func (s *Server) toolExportRepro(args map[string]any) (any, error) {
	p, err := s.resolveAllowedSession(argStr(args, "session_path"))
	if err != nil {
		return nil, err
	}
	outPath, err := s.resolveAllowedOutput(argStr(args, "out_path"))
	if err != nil {
		return nil, err
	}
	if resolveReal(p) == resolveReal(outPath) {
		return nil, errors.New("out_path must differ from session_path")
	}
	rawIDs, ok := args["exchange_ids"].([]any)
	if !ok || len(rawIDs) == 0 {
		return nil, errors.New("exchange_ids must be a non-empty array of integers")
	}
	var ids []int64
	for _, it := range rawIDs {
		if f, ok := it.(float64); ok && int64(f) > 0 {
			ids = append(ids, int64(f))
		}
	}
	if len(ids) == 0 {
		return nil, errors.New("exchange_ids must contain positive integers")
	}
	st, sess, _, _, err := s.openAndAnalyze(p, false)
	if err != nil {
		return nil, err
	}
	defer st.Close()
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return nil, err
	}
	_ = os.Remove(outPath)
	dst, err := storage.Open(outPath)
	if err != nil {
		return nil, err
	}
	defer dst.Close()
	outSess, outAnalysis, count, err := sessionops.Slice(st, sess.ID, dst, sessionops.SliceOptions{
		IDs:        ids,
		WithCausal: argBool(args, "with_causal", true),
		Name:       sess.Name + "-repro",
	})
	if err != nil {
		return nil, err
	}
	_ = dst.Checkpoint()
	edgeCount := 0
	if outAnalysis != nil {
		edgeCount = len(outAnalysis.Edges)
	}
	return map[string]any{
		"out_path":       outPath,
		"session_id":     outSess.ID,
		"exchange_count": count,
		"causal_edges":   edgeCount,
	}, nil
}

func (s *Server) toolQueryTrends(args map[string]any) (any, error) {
	if strings.TrimSpace(s.opts.TrendDB) == "" {
		return nil, errors.New("trend db not configured (launch `wiretwin mcp --trend-db <file.wtdb>`)")
	}
	window := argInt(args, "window", 5)
	limit := argInt(args, "limit", 20)
	if window < 1 {
		window = 5
	}
	if limit < 1 || limit > 200 {
		limit = 20
	}
	ts, err := trend.Open(s.opts.TrendDB)
	if err != nil {
		return nil, err
	}
	defer ts.Close()
	runs, err := ts.History(limit)
	if err != nil {
		return nil, err
	}
	chk := trend.Check(runs, window)
	return map[string]any{"check": chk, "runs": runs}, nil
}
