package infer

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/codec"
	"github.com/n44897162-eng/wiretwin/internal/grpcproto"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

const maxAnalyzeBody = 8 << 20

// DecodeExchangeBody loads and decodes a stored request or response body.
func DecodeExchangeBody(store *storage.Store, ex *model.Exchange, request bool) ([]byte, error) {
	hash := ex.ResponseBodyHash
	enc := ex.ResponseHeaders.Get("Content-Encoding")
	if request {
		hash = ex.RequestBodyHash
		enc = ex.RequestHeaders.Get("Content-Encoding")
	}
	if hash == "" {
		return nil, nil
	}
	size, err := store.BlobSize(hash)
	if err != nil {
		return nil, err
	}
	if size > maxAnalyzeBody {
		return nil, fmt.Errorf("body too large for in-memory decode: %d bytes", size)
	}
	raw, err := store.GetBlob(hash)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(enc) != "" && !strings.EqualFold(enc, "identity") {
		if dec, derr := codec.Decode(raw, enc); derr == nil && len(dec) <= maxAnalyzeBody*2 {
			return dec, nil
		}
	}
	return raw, nil
}

// LoadSessionData loads exchanges with hydrated WS frames and decoded request/response bodies.
func LoadSessionData(store *storage.Store, sessionID string) ([]*model.Exchange, map[int64][]byte, map[int64][]byte, error) {
	exchanges, err := store.ListExchanges(sessionID)
	if err != nil {
		return nil, nil, nil, err
	}
	sort.SliceStable(exchanges, func(i, j int) bool {
		if exchanges[i].StartedAtNs != exchanges[j].StartedAtNs {
			return exchanges[i].StartedAtNs < exchanges[j].StartedAtNs
		}
		return exchanges[i].Seq < exchanges[j].Seq
	})
	reqBodies := map[int64][]byte{}
	respBodies := map[int64][]byte{}
	for _, ex := range exchanges {
		if b, err := DecodeExchangeBody(store, ex, true); err == nil && b != nil {
			reqBodies[ex.ID] = b
		}
		if b, err := DecodeExchangeBody(store, ex, false); err == nil && b != nil {
			respBodies[ex.ID] = b
		}
		if ex.Protocol == model.ProtoWS {
			frames, err := store.GetFrames(ex.ID)
			if err == nil {
				for i := range frames {
					f := &frames[i]
					if f.DataHash != "" && (f.Kind == model.FrameText || f.Kind == model.FrameClose) {
						if b, err := store.GetBlob(f.DataHash); err == nil {
							f.Text = string(b)
						}
					}
				}
				ex.Frames = frames
				ex.FrameCount = len(frames)
			}
		}
	}
	return exchanges, reqBodies, respBodies, nil
}

func isGraphQLRequest(ex *model.Exchange, reqBody []byte) (GraphQLInfo, bool) {
	p := strings.TrimSuffix(ex.Path, "/")
	if !strings.HasSuffix(p, "/graphql") && !strings.EqualFold(strings.TrimSpace(ex.Method), "GET") {
		return GraphQLInfo{}, false
	}
	if !strings.HasSuffix(p, "/graphql") {
		return GraphQLInfo{}, false
	}
	var query, opName string
	ct := strings.ToLower(strings.TrimSpace(strings.Split(ex.RequestContentType, ";")[0]))
	trimmed := strings.TrimSpace(string(reqBody))
	if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
		var obj map[string]any
		if err := json.Unmarshal(reqBody, &obj); err == nil {
			if q, ok := obj["query"].(string); ok {
				query = q
				if n, ok := obj["operationName"].(string); ok {
					opName = n
				}
			}
		}
	} else if ct == "application/graphql" && trimmed != "" {
		query = string(reqBody)
	} else if ex.Method == "GET" && ex.Query != "" {
		if vals, err := url.ParseQuery(ex.Query); err == nil {
			query = vals.Get("query")
			opName = vals.Get("operationName")
		}
	}
	if query == "" {
		return GraphQLInfo{}, false
	}
	return ParseGraphQL(query, opName), true
}

func uniqueInts(in []int) []int {
	m := map[int]bool{}
	for _, v := range in {
		m[v] = true
	}
	out := make([]int, 0, len(m))
	for v := range m {
		out = append(out, v)
	}
	sort.Ints(out)
	return out
}

func uniqueStrings(in []string) []string {
	m := map[string]bool{}
	for _, v := range in {
		if v != "" {
			m[v] = true
		}
	}
	out := make([]string, 0, len(m))
	for v := range m {
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}

func percentileSorted(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 100 {
		return sorted[len(sorted)-1]
	}
	rank := p / 100 * float64(len(sorted)-1)
	lo := int(math.Floor(rank))
	hi := int(math.Ceil(rank))
	if lo == hi {
		return sorted[lo]
	}
	frac := rank - float64(lo)
	return sorted[lo]*(1-frac) + sorted[hi]*frac
}

func P95Ms(durationsNs []int64) float64 {
	if len(durationsNs) == 0 {
		return 0
	}
	vals := make([]float64, len(durationsNs))
	for i, d := range durationsNs {
		vals[i] = float64(d) / 1e6
	}
	sort.Float64s(vals)
	return percentileSorted(vals, 95)
}

func buildFSM(endpoints []model.EndpointInfo, edges []model.CausalEdge) model.FSM {
	fsm := model.FSM{States: []model.FSMState{}, Transitions: []model.FSMTransition{}, Cycles: [][]string{}, Guards: []model.FSMGuard{}}
	stateSet := map[string]bool{}
	stateByKey := map[string]*model.FSMState{}
	for _, ep := range endpoints {
		st := model.FSMState{
			ID: ep.Key, Method: ep.Method, Template: ep.Template, Protocol: ep.Protocol,
			Name: ep.Method + " " + ep.Template, Count: ep.Count, StatusCodes: ep.StatusCodes,
		}
		fsm.States = append(fsm.States, st)
		stateSet[ep.Key] = true
	}
	for i := range fsm.States {
		stateByKey[fsm.States[i].ID] = &fsm.States[i]
	}
	exchangeState := map[int64]string{}
	for _, ep := range endpoints {
		for _, id := range ep.ExchangeIDs {
			exchangeState[id] = ep.Key
		}
	}
	transMap := map[string]*model.FSMTransition{}
	for _, e := range edges {
		fromKey := exchangeState[e.FromExchange]
		toKey := exchangeState[e.ToExchange]
		if fromKey == "" || toKey == "" {
			continue
		}
		if fromKey == toKey {
			fsm.BrokenEdges = append(fsm.BrokenEdges, e)
			continue
		}
		tid := transitionID(fromKey, toKey)
		t := transMap[tid]
		if t == nil {
			t = &model.FSMTransition{ID: tid, From: fromKey, To: toKey}
			transMap[tid] = t
		}
		t.Count++
		mapping := e.FromPath + " -> " + e.ToPath
		found := false
		for _, m := range t.Mappings {
			if m == mapping {
				found = true
				break
			}
		}
		if !found && len(t.Mappings) < 12 {
			t.Mappings = append(t.Mappings, mapping)
		}
		if st := stateByKey[fromKey]; st != nil {
			st.OutDegree++
		}
		if st := stateByKey[toKey]; st != nil {
			st.InDegree++
		}
	}
	for _, t := range transMap {
		fsm.Transitions = append(fsm.Transitions, *t)
	}
	sort.Slice(fsm.Transitions, func(i, j int) bool {
		if fsm.Transitions[i].From != fsm.Transitions[j].From {
			return fsm.Transitions[i].From < fsm.Transitions[j].From
		}
		return fsm.Transitions[i].To < fsm.Transitions[j].To
	})

	// Tarjan SCC over FSM state transitions.
	adj := map[string][]string{}
	for _, t := range fsm.Transitions {
		adj[t.From] = append(adj[t.From], t.To)
	}
	sccs := tarjanSCC(stateSet, adj)
	cyclic := map[string]bool{}
	for _, scc := range sccs {
		if len(scc) > 1 {
			sort.Strings(scc)
			fsm.Cycles = append(fsm.Cycles, scc)
			fsm.Guards = append(fsm.Guards, model.FSMGuard{Cycle: append([]string(nil), scc...), MaxIterations: 32})
			for _, id := range scc {
				cyclic[id] = true
			}
		}
	}
	sort.Slice(fsm.Cycles, func(i, j int) bool { return strings.Join(fsm.Cycles[i], "|") < strings.Join(fsm.Cycles[j], "|") })
	sort.Slice(fsm.Guards, func(i, j int) bool { return strings.Join(fsm.Guards[i].Cycle, "|") < strings.Join(fsm.Guards[j].Cycle, "|") })
	for i := range fsm.Transitions {
		t := &fsm.Transitions[i]
		if cyclic[t.From] && cyclic[t.To] {
			t.Guarded = true
			t.MaxIterations = 32
		}
	}
	return fsm
}

func transitionID(from, to string) string {
	sum := sha256.Sum256([]byte(from + "=>" + to))
	return "tr_" + hex.EncodeToString(sum[:6])
}

func tarjanSCC(nodes map[string]bool, adj map[string][]string) [][]string {
	index := 0
	idx := map[string]int{}
	low := map[string]int{}
	onStack := map[string]bool{}
	var stack []string
	var out [][]string
	names := make([]string, 0, len(nodes))
	for n := range nodes {
		names = append(names, n)
	}
	sort.Strings(names)
	var strong func(v string)
	strong = func(v string) {
		index++
		idx[v] = index
		low[v] = index
		stack = append(stack, v)
		onStack[v] = true
		for _, w := range adj[v] {
			if idx[w] == 0 {
				strong(w)
				if low[w] < low[v] {
					low[v] = low[w]
				}
			} else if onStack[w] && idx[w] < low[v] {
				low[v] = idx[w]
			}
		}
		if low[v] == idx[v] {
			var comp []string
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[w] = false
				comp = append(comp, w)
				if w == v {
					break
				}
			}
			out = append(out, comp)
		}
	}
	for _, n := range names {
		if idx[n] == 0 {
			strong(n)
		}
	}
	return out
}

func mergeRules(dbRules, explicit []model.NoiseRule) []model.NoiseRule {
	merged := map[string]model.NoiseRule{}
	for _, r := range dbRules {
		r.Source = "db"
		merged[strings.ToLower(strings.TrimSpace(r.Path))] = r
	}
	for _, r := range explicit {
		if r.Source == "" {
			r.Source = "rules-file"
		}
		merged[strings.ToLower(strings.TrimSpace(r.Path))] = r
	}
	out := make([]model.NoiseRule, 0, len(merged))
	for _, r := range merged {
		out = append(out, r)
	}
	return NormalizeRules(out)
}

// AnalyzeOptions carries optional semantic decoders used during analysis.
type AnalyzeOptions struct {
	ProtoSchema *grpcproto.Schema
}

// Analyze infers endpoints, causal edges, FSM, and noise fields for a session.
func Analyze(store *storage.Store, sessionID string, explicitRules []model.NoiseRule) (*model.Analysis, error) {
	return AnalyzeWithOptions(store, sessionID, explicitRules, AnalyzeOptions{})
}

// AnalyzeWithOptions is Analyze with optional gRPC protobuf decoding.
func AnalyzeWithOptions(store *storage.Store, sessionID string, explicitRules []model.NoiseRule, opts AnalyzeOptions) (*model.Analysis, error) {
	if _, err := store.GetSession(sessionID); err != nil {
		return nil, err
	}
	exchanges, reqBodies, respBodies, err := LoadSessionData(store, sessionID)
	if err != nil {
		return nil, err
	}
	noiseExchanges := make([]*model.Exchange, len(exchanges))
	copy(noiseExchanges, exchanges)
	if opts.ProtoSchema != nil {
		for i, ex := range exchanges {
			if ex.Protocol != model.ProtoGRPC {
				continue
			}
			decoded := false
			if b := reqBodies[ex.ID]; len(b) > 0 {
				if jb, _, _, derr := grpcproto.DecodeBodyToJSONDirection(opts.ProtoSchema, ex.Path, "request", b); derr == nil && len(jb) > 0 {
					reqBodies[ex.ID] = jb
					decoded = true
				}
			}
			if b := respBodies[ex.ID]; len(b) > 0 {
				if jb, _, _, derr := grpcproto.DecodeBodyToJSONDirection(opts.ProtoSchema, ex.Path, "response", b); derr == nil && len(jb) > 0 {
					respBodies[ex.ID] = jb
					decoded = true
				}
			}
			if decoded {
				cp := *ex
				cp.ResponseContentType = "application/json"
				cp.RequestContentType = "application/json"
				noiseExchanges[i] = &cp
			}
		}
	}
	samples := make([]URLSample, len(exchanges))
	mcpByID := map[int64]MCPInfo{}
	for i, ex := range exchanges {
		if info, ok := isGraphQLRequest(ex, reqBodies[ex.ID]); ok {
			ex.GraphQLOp = info.OperationName
			ex.GraphQLHash = info.Hash
		}
		if info, ok := ParseMCPRequest(ex, reqBodies[ex.ID]); ok {
			mcpByID[ex.ID] = info
			ex.Protocol = model.ProtoMCP
			ex.Template = info.Template
			if ex.Meta == nil {
				ex.Meta = map[string]any{}
			}
			ex.Meta["mcp_method"] = info.Method
			if info.Name != "" {
				ex.Meta["mcp_name"] = info.Name
			}
		}
		samples[i] = URLSample{
			Method: ex.Method, Path: ex.Path, Protocol: ex.Protocol,
			GraphQLOp: ex.GraphQLOp, GraphQLHash: ex.GraphQLHash,
		}
	}
	clusters := ClusterSamples(samples)
	templates := map[int64]string{}
	for i, ex := range exchanges {
		if _, isMCP := mcpByID[ex.ID]; isMCP {
			templates[ex.ID] = ex.Template
			continue
		}
		ex.Template = clusters[i].Template
		templates[ex.ID] = ex.Template
	}

	epMap := map[string]*model.EndpointInfo{}
	durByID := map[int64]int64{}
	for _, ex := range exchanges {
		if ex.DurationNs > 0 {
			durByID[ex.ID] = ex.DurationNs
		}
		key := ex.Method + " " + ex.Template
		ep := epMap[key]
		if ep == nil {
			proto := ex.Protocol
			if ex.GraphQLHash != "" {
				proto = model.ProtoGraphQL
			}
			ep = &model.EndpointInfo{Key: key, Method: ex.Method, Template: ex.Template, Protocol: proto, GraphQLOp: ex.GraphQLOp, GraphQLHash: ex.GraphQLHash}
			epMap[key] = ep
		}
		ep.Count++
		ep.ExchangeIDs = append(ep.ExchangeIDs, ex.ID)
		ep.StatusCodes = append(ep.StatusCodes, ex.Status)
		if ex.RequestContentType != "" {
			ep.RequestContentTypes = append(ep.RequestContentTypes, codec.MediaType(ex.RequestContentType))
		}
		if ex.ResponseContentType != "" {
			ep.ContentTypes = append(ep.ContentTypes, codec.MediaType(ex.ResponseContentType))
		}
		if ex.Error != "" {
			ep.ErrorCount++
		}
	}
	var allDur []int64
	for _, ex := range exchanges {
		if ex.DurationNs > 0 {
			allDur = append(allDur, ex.DurationNs)
		}
	}
	endpoints := make([]model.EndpointInfo, 0, len(epMap))
	for _, ep := range epMap {
		ep.StatusCodes = uniqueInts(ep.StatusCodes)
		ep.RequestContentTypes = uniqueStrings(ep.RequestContentTypes)
		ep.ContentTypes = uniqueStrings(ep.ContentTypes)
		var durs []int64
		for _, id := range ep.ExchangeIDs {
			if d, ok := durByID[id]; ok {
				durs = append(durs, d)
			}
		}
		if len(durs) > 0 {
			var sum int64
			for _, d := range durs {
				sum += d
			}
			ep.AvgDurationMs = float64(sum) / float64(len(durs)) / 1e6
			ep.P95DurationMs = P95Ms(durs)
		}
		endpoints = append(endpoints, *ep)
	}
	sort.Slice(endpoints, func(i, j int) bool { return endpoints[i].Key < endpoints[j].Key })

	edges := BuildCausalEdges(exchanges, reqBodies, respBodies, templates)
	edges = append(edges, BuildMCPEdges(exchanges, templates, mcpByID)...)
	fsm := buildFSM(endpoints, edges)

	dbRules, err := store.ListNoiseRules(sessionID)
	if err != nil {
		return nil, err
	}
	rules := mergeRules(dbRules, explicitRules)
	noise := ClassifyNoise(noiseExchanges, respBodies, rules)

	avgMs := 0.0
	if len(allDur) > 0 {
		var sum int64
		for _, d := range allDur {
			sum += d
		}
		avgMs = float64(sum) / float64(len(allDur)) / 1e6
	}
	stats := model.AnalysisStats{
		ExchangeCount: len(exchanges), EndpointCount: len(endpoints), EdgeCount: len(edges),
		StateCount: len(fsm.States), TransitionCount: len(fsm.Transitions), CycleCount: len(fsm.Cycles),
		NoiseFieldCount: len(noise.Fields), AvgLatencyMs: avgMs, P95LatencyMs: P95Ms(allDur),
	}
	return &model.Analysis{
		SessionID: sessionID, GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Endpoints: endpoints, Edges: edges, FSM: fsm, Noise: model.NoiseReport{Fields: noise.Fields, Headers: noise.Headers, Rules: noise.Rules}, Stats: stats,
	}, nil
}

func AnalyzeAndSave(store *storage.Store, sessionID string, explicitRules []model.NoiseRule) (*model.Analysis, error) {
	return AnalyzeAndSaveWithOptions(store, sessionID, explicitRules, AnalyzeOptions{})
}

// AnalyzeAndSaveWithOptions analyzes and persists a session with optional gRPC decoding.
func AnalyzeAndSaveWithOptions(store *storage.Store, sessionID string, explicitRules []model.NoiseRule, opts AnalyzeOptions) (*model.Analysis, error) {
	a, err := AnalyzeWithOptions(store, sessionID, explicitRules, opts)
	if err != nil {
		return nil, err
	}
	if err := store.SaveAnalysis(a); err != nil {
		return nil, err
	}
	return a, nil
}

func AnalysisEndpointMap(a *model.Analysis) map[int64]string {
	out := map[int64]string{}
	if a == nil {
		return out
	}
	for _, ep := range a.Endpoints {
		for _, id := range ep.ExchangeIDs {
			out[id] = ep.Template
		}
	}
	return out
}
