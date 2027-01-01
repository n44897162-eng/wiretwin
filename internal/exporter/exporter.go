package exporter

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/codec"
	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/infer"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

type EndpointSamples struct {
	Info        model.EndpointInfo
	Exchanges   []*model.Exchange
	ReqJSON     []any
	ReqRawCount int
	ReqCT       map[string]int
	QueryKeys   []string
	RespJSON    map[int][]any
	RespRaw     map[int][][]byte
	RespCT      map[int]string
	ReqBodies   map[int64][]byte
	RespBodies  map[int64][]byte
}

type ExportContext struct {
	Store       *storage.Store
	Session     *model.Session
	Analysis    *model.Analysis
	Rules       []model.NoiseRule
	Noise       infer.NoiseModel
	Endpoints   []*EndpointSamples
	EndpointMap map[string]*EndpointSamples
	ExByID      map[int64]*model.Exchange
}

func BuildContext(store *storage.Store, sessionID string, analysis *model.Analysis, rules []model.NoiseRule) (*ExportContext, error) {
	sess, err := store.GetSession(sessionID)
	if err != nil {
		return nil, err
	}
	if analysis == nil {
		analysis, err = store.GetAnalysis(sessionID)
		if err != nil {
			return nil, err
		}
		if analysis == nil {
			analysis, err = infer.AnalyzeAndSave(store, sessionID, rules)
			if err != nil {
				return nil, err
			}
		}
	}
	exchanges, err := store.ListExchanges(sessionID)
	if err != nil {
		return nil, err
	}
	exByID := map[int64]*model.Exchange{}
	for _, ex := range exchanges {
		exByID[ex.ID] = ex
	}
	noise := infer.NoiseModel{Fields: analysis.Noise.Fields, Headers: analysis.Noise.Headers}
	noise = noise.WithRules(rules)
	ctx := &ExportContext{
		Store: store, Session: sess, Analysis: analysis, Rules: rules, Noise: noise,
		EndpointMap: map[string]*EndpointSamples{}, ExByID: exByID,
	}
	for _, ep := range analysis.Endpoints {
		es := &EndpointSamples{
			Info: ep, ReqCT: map[string]int{}, RespJSON: map[int][]any{}, RespRaw: map[int][][]byte{},
			RespCT: map[int]string{}, ReqBodies: map[int64][]byte{}, RespBodies: map[int64][]byte{},
		}
		ids := append([]int64(nil), ep.ExchangeIDs...)
		sort.Slice(ids, func(i, j int) bool {
			a, b := exByID[ids[i]], exByID[ids[j]]
			if a == nil || b == nil {
				return ids[i] < ids[j]
			}
			return a.Seq < b.Seq
		})
		qkeys := map[string]bool{}
		for _, id := range ids {
			ex := exByID[id]
			if ex == nil {
				continue
			}
			es.Exchanges = append(es.Exchanges, ex)
			if ex.Query != "" {
				for _, kv := range strings.Split(ex.Query, "&") {
					if k := strings.SplitN(kv, "=", 2)[0]; k != "" {
						qkeys[k] = true
					}
				}
			}
			if reqBody, err := infer.DecodeExchangeBody(store, ex, true); err == nil && len(reqBody) > 0 {
				es.ReqBodies[ex.ID] = reqBody
				ct := codec.MediaType(ex.RequestContentType)
				if ct == "" {
					ct = "application/octet-stream"
				}
				es.ReqCT[ct]++
				if v, ok := decodeJSONValue(reqBody); ok {
					es.ReqJSON = append(es.ReqJSON, v)
				} else {
					es.ReqRawCount++
				}
			}
			if respBody, err := infer.DecodeExchangeBody(store, ex, false); err == nil && len(respBody) > 0 {
				es.RespBodies[ex.ID] = respBody
				ct := codec.MediaType(ex.ResponseContentType)
				if ct == "" {
					ct = "application/json"
				}
				if _, exists := es.RespCT[ex.Status]; !exists {
					es.RespCT[ex.Status] = ct
				}
				if v, ok := decodeJSONValue(respBody); ok {
					es.RespJSON[ex.Status] = append(es.RespJSON[ex.Status], v)
				} else {
					es.RespRaw[ex.Status] = append(es.RespRaw[ex.Status], respBody)
				}
			}
		}
		for k := range qkeys {
			es.QueryKeys = append(es.QueryKeys, k)
		}
		sort.Strings(es.QueryKeys)
		ctx.Endpoints = append(ctx.Endpoints, es)
		ctx.EndpointMap[ep.Key] = es
	}
	sort.Slice(ctx.Endpoints, func(i, j int) bool { return ctx.Endpoints[i].Info.Key < ctx.Endpoints[j].Info.Key })
	return ctx, nil
}

func (c *ExportContext) Volatile(path string) bool {
	return c.Noise.IsVolatilePath(path)
}

func (c *ExportContext) ResponseSchemas(es *EndpointSamples) map[int]map[string]any {
	out := map[int]map[string]any{}
	statuses := map[int]bool{}
	for s := range es.RespJSON {
		statuses[s] = true
	}
	for s := range es.RespRaw {
		statuses[s] = true
	}
	for s := range statuses {
		if es.Info.Protocol == model.ProtoSSE {
			out[s] = map[string]any{"type": "string", "description": "Server-Sent Events stream", "x-wiretwin-sse": true}
		} else if es.Info.Protocol == model.ProtoGRPC {
			out[s] = map[string]any{"type": "string", "format": "binary", "x-wiretwin-grpc": true}
		} else if samples := es.RespJSON[s]; len(samples) > 0 {
			out[s] = InferSchema(samples, c.Volatile)
		} else {
			ct := es.RespCT[s]
			if codec.IsBinary(ct) {
				out[s] = map[string]any{"type": "string", "format": "binary"}
			} else {
				out[s] = map[string]any{"type": "string"}
			}
		}
	}
	return out
}

func (c *ExportContext) RequestSchema(es *EndpointSamples) (string, map[string]any) {
	ct := "application/json"
	if len(es.ReqCT) > 0 {
		// Prefer JSON if present.
		if _, ok := es.ReqCT["application/json"]; ok {
			ct = "application/json"
		} else {
			for k := range es.ReqCT {
				ct = k
				break
			}
		}
	}
	switch {
	case strings.HasPrefix(ct, "multipart/"):
		return ct, map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string", "format": "binary"}}
	case ct == "application/x-www-form-urlencoded":
		props := map[string]any{}
		for _, body := range es.ReqBodies {
			for _, kv := range strings.Split(string(body), "&") {
				k := strings.SplitN(kv, "=", 2)[0]
				if k != "" {
					props[k] = map[string]any{"type": "string"}
				}
			}
		}
		return ct, map[string]any{"type": "object", "properties": props}
	case len(es.ReqJSON) > 0:
		return "application/json", InferSchema(es.ReqJSON, c.Volatile)
	default:
		if codec.IsTextual(ct) {
			return ct, map[string]any{"type": "string"}
		}
		return ct, map[string]any{"type": "string", "format": "binary"}
	}
}

func b64(data []byte) string { return base64.StdEncoding.EncodeToString(data) }

func GenerateFiles(store *storage.Store, sessionID string, analysis *model.Analysis, rules []model.NoiseRule, format string) (map[string]string, error) {
	ctx, err := BuildContext(store, sessionID, analysis, rules)
	if err != nil {
		return nil, err
	}
	switch strings.ToLower(format) {
	case "openapi":
		y, err := GenerateOpenAPI(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]string{"openapi.yaml": y}, nil
	case "pytest":
		files, err := GeneratePytest(ctx)
		if err != nil {
			return nil, err
		}
		files["requirements.txt"] = "pytest>=8.0\n"
		return files, nil
	case "k6":
		js, err := GenerateK6(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]string{"wiretwin_load_test.js": js}, nil
	case "rules":
		y, err := diff.RulesToYAML(rules)
		if err != nil {
			return nil, err
		}
		return map[string]string{".wiretwin-rules.yaml": y}, nil
	case "postman":
		j, err := GeneratePostman(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]string{"postman_collection.json": j}, nil
	}
	return nil, fmt.Errorf("unsupported export format %q (want openapi, pytest, k6, rules or postman)", format)
}

func WriteFiles(files map[string]string, outDir string) ([]string, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	written := make([]string, 0, len(names))
	for _, name := range names {
		path := filepath.Join(outDir, name)
		if err := os.WriteFile(path, []byte(files[name]), 0o644); err != nil {
			return written, err
		}
		written = append(written, path)
	}
	return written, nil
}

func nowRFC3339() string { return time.Now().UTC().Format(time.RFC3339) }
