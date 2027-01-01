package sessionops

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/infer"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

type ExchangeData struct {
	Ex            *model.Exchange
	Frames        []model.Frame
	ReqBody       []byte
	RespBody      []byte
	FramePayloads [][]byte
}

func cloneHeaders(h model.Headers) model.Headers {
	if h == nil {
		return model.Headers{}
	}
	out := make(model.Headers, len(h))
	for k, vv := range h {
		out[k] = append([]string(nil), vv...)
	}
	return out
}

func cloneMeta(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	b, err := json.Marshal(m)
	if err != nil {
		return map[string]any{}
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		return map[string]any{}
	}
	return out
}

// CopyExchange loads one exchange and all referenced blobs/frames from src,
// lets transform rewrite the payloads, then persists it into dst under dstSessionID.
func CopyExchange(src, dst *storage.Store, dstSessionID string, ex *model.Exchange, transform func(*ExchangeData) error) error {
	frames, err := src.GetFrames(ex.ID)
	if err != nil {
		return err
	}
	data := &ExchangeData{
		Ex: &model.Exchange{
			SessionID:           dstSessionID,
			Method:              ex.Method,
			Scheme:              ex.Scheme,
			Host:                ex.Host,
			Path:                ex.Path,
			Query:               ex.Query,
			URL:                 ex.URL,
			Template:            ex.Template,
			GraphQLOp:           ex.GraphQLOp,
			GraphQLHash:         ex.GraphQLHash,
			Protocol:            ex.Protocol,
			Status:              ex.Status,
			Error:               ex.Error,
			RequestHeaders:      cloneHeaders(ex.RequestHeaders),
			ResponseHeaders:     cloneHeaders(ex.ResponseHeaders),
			Trailers:            cloneHeaders(ex.Trailers),
			RequestContentType:  ex.RequestContentType,
			ResponseContentType: ex.ResponseContentType,
			StartedAtNs:         ex.StartedAtNs,
			TTFTNs:              ex.TTFTNs,
			DurationNs:          ex.DurationNs,
			SessionKey:          ex.SessionKey,
			RequestPreview:      ex.RequestPreview,
			ResponsePreview:     ex.ResponsePreview,
			Meta:                cloneMeta(ex.Meta),
		},
		Frames: make([]model.Frame, len(frames)),
	}
	if ex.RequestBodyHash != "" {
		b, err := src.GetBlob(ex.RequestBodyHash)
		if err != nil {
			return err
		}
		data.ReqBody = b
	}
	if ex.ResponseBodyHash != "" {
		b, err := src.GetBlob(ex.ResponseBodyHash)
		if err != nil {
			return err
		}
		data.RespBody = b
	}
	data.FramePayloads = make([][]byte, len(frames))
	for i, f := range frames {
		cp := f
		cp.ID = 0
		cp.ExchangeID = 0
		cp.Seq = i
		cp.Meta = cloneMeta(f.Meta)
		if f.DataHash != "" {
			b, err := src.GetBlob(f.DataHash)
			if err != nil {
				return err
			}
			data.FramePayloads[i] = b
		}
		data.Frames[i] = cp
	}
	if transform != nil {
		if err := transform(data); err != nil {
			return err
		}
	}
	cp := data.Ex
	cp.ID = 0
	cp.Seq = 0
	cp.Frames = nil
	cp.FrameCount = 0
	cp.SessionID = dstSessionID
	cp.RequestBodyHash = ""
	cp.ResponseBodyHash = ""
	if len(data.ReqBody) > 0 {
		h, err := dst.PutBlobBytes(data.ReqBody)
		if err != nil {
			return err
		}
		cp.RequestBodyHash = h
		cp.RequestBodySize = int64(len(data.ReqBody))
	}
	if len(data.RespBody) > 0 {
		h, err := dst.PutBlobBytes(data.RespBody)
		if err != nil {
			return err
		}
		cp.ResponseBodyHash = h
		cp.ResponseBodySize = int64(len(data.RespBody))
	}
	for i := range data.Frames {
		f := &data.Frames[i]
		f.ExchangeID = 0
		f.Seq = i
		f.DataHash = ""
		if len(data.FramePayloads[i]) > 0 {
			h, err := dst.PutBlobBytes(data.FramePayloads[i])
			if err != nil {
				return err
			}
			f.DataHash = h
			f.DataSize = len(data.FramePayloads[i])
		} else {
			f.DataSize = 0
		}
		cp.Frames = append(cp.Frames, *f)
	}
	return dst.CreateExchange(cp)
}

func copyNoiseRules(src *storage.Store, srcSessID string, dst *storage.Store, dstSessID string) {
	rules, err := src.ListNoiseRules(srcSessID)
	if err != nil {
		return
	}
	for _, r := range rules {
		r.SessionID = dstSessID
		_ = dst.UpsertNoiseRule(r)
	}
}

type SliceOptions struct {
	IDs        []int64
	Endpoints  []string
	From       *time.Time
	To         *time.Time
	WithCausal bool
	Name       string
}

func matchEndpointPattern(pattern string, ex *model.Exchange) bool {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return false
	}
	candidates := []string{ex.EndpointKey(), ex.Template, ex.Path, ex.Method + " " + ex.Path}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if c == pattern || wildcardMatch(pattern, c) {
			return true
		}
	}
	return false
}

func wildcardMatch(pattern, s string) bool { return globMatch(pattern, s) }

func globMatch(pat, s string) bool {
	// Iterative wildcard matching where '*' matches any run (including '/').
	pi, si := 0, 0
	star, match := -1, 0
	for si < len(s) {
		if pi < len(pat) && (pat[pi] == '?' || pat[pi] == s[si]) {
			pi++
			si++
		} else if pi < len(pat) && pat[pi] == '*' {
			star = pi
			match = si
			pi++
		} else if star >= 0 {
			pi = star + 1
			match++
			si = match
		} else {
			return false
		}
	}
	for pi < len(pat) && pat[pi] == '*' {
		pi++
	}
	return pi == len(pat)
}

// Slice copies selected exchanges (and optionally their causal closure) into dst.
func Slice(src *storage.Store, srcSessionID string, dst *storage.Store, opts SliceOptions) (*model.Session, *model.Analysis, int, error) {
	srcSess, err := src.GetSession(srcSessionID)
	if err != nil {
		return nil, nil, 0, err
	}
	exchanges, err := src.ListExchanges(srcSessionID)
	if err != nil {
		return nil, nil, 0, err
	}
	selected := map[int64]bool{}
	hasSelector := len(opts.IDs) > 0 || len(opts.Endpoints) > 0 || opts.From != nil || opts.To != nil
	idSet := map[int64]bool{}
	for _, id := range opts.IDs {
		idSet[id] = true
	}
	for _, ex := range exchanges {
		if !hasSelector {
			selected[ex.ID] = true
			continue
		}
		match := false
		if len(opts.IDs) > 0 || len(opts.Endpoints) > 0 {
			match = idSet[ex.ID]
			if !match {
				for _, p := range opts.Endpoints {
					if matchEndpointPattern(p, ex) {
						match = true
						break
					}
				}
			}
		} else {
			match = true
		}
		if opts.From != nil || opts.To != nil {
			ts := time.Unix(0, ex.StartedAtNs)
			if opts.From != nil && ts.Before(*opts.From) {
				match = false
			}
			if opts.To != nil && ts.After(*opts.To) {
				match = false
			}
		}
		if match {
			selected[ex.ID] = true
		}
	}
	if len(opts.IDs) > 0 && !opts.WithCausal {
		for id := range idSet {
			if !selected[id] {
				// IDs explicitly requested but missing: still report count difference naturally.
				_ = id
			}
		}
	}
	if opts.WithCausal && len(selected) > 0 {
		analysis, aerr := src.GetAnalysis(srcSessionID)
		if aerr != nil || analysis == nil {
			analysis, aerr = infer.Analyze(src, srcSessionID, nil)
		}
		if aerr != nil {
			return nil, nil, 0, aerr
		}
		adj := map[int64][]int64{}
		for _, e := range analysis.Edges {
			adj[e.FromExchange] = append(adj[e.FromExchange], e.ToExchange)
			adj[e.ToExchange] = append(adj[e.ToExchange], e.FromExchange)
		}
		queue := make([]int64, 0, len(selected))
		for id := range selected {
			queue = append(queue, id)
		}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for _, nxt := range adj[cur] {
				if !selected[nxt] {
					selected[nxt] = true
					queue = append(queue, nxt)
				}
			}
		}
	}
	name := opts.Name
	if name == "" {
		name = srcSess.Name + " (slice)"
	}
	dstSess, err := dst.CreateSession(name, "slice")
	if err != nil {
		return nil, nil, 0, err
	}
	count := 0
	for _, ex := range exchanges {
		if !selected[ex.ID] {
			continue
		}
		if err := CopyExchange(src, dst, dstSess.ID, ex, nil); err != nil {
			return nil, nil, count, err
		}
		count++
	}
	copyNoiseRules(src, srcSessionID, dst, dstSess.ID)
	analysis, err := infer.AnalyzeAndSave(dst, dstSess.ID, nil)
	if err != nil {
		return dstSess, nil, count, err
	}
	return dstSess, analysis, count, nil
}

type MergeInput struct {
	Store     *storage.Store
	SessionID string
}

func Merge(inputs []MergeInput, dst *storage.Store, name string) (*model.Session, *model.Analysis, int, error) {
	if len(inputs) == 0 {
		return nil, nil, 0, errors.New("merge requires at least one input session")
	}
	type item struct {
		src *storage.Store
		ex  *model.Exchange
		sid string
		idx int
	}
	var items []item
	usable := 0
	for i, in := range inputs {
		if in.Store == nil {
			continue
		}
		usable++
		sid := in.SessionID
		if sid == "" {
			sess, err := in.Store.LatestSession()
			if err != nil {
				return nil, nil, 0, fmt.Errorf("input %d: %w", i+1, err)
			}
			sid = sess.ID
		}
		if _, err := in.Store.GetSession(sid); err != nil {
			return nil, nil, 0, fmt.Errorf("input %d: %w", i+1, err)
		}
		exs, err := in.Store.ListExchanges(sid)
		if err != nil {
			return nil, nil, 0, err
		}
		for _, ex := range exs {
			items = append(items, item{src: in.Store, ex: ex, sid: sid, idx: i})
		}
	}
	if usable == 0 {
		return nil, nil, 0, errors.New("merge requires at least one input session with a store")
	}
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.ex.StartedAtNs != b.ex.StartedAtNs {
			return a.ex.StartedAtNs < b.ex.StartedAtNs
		}
		if a.idx != b.idx {
			return a.idx < b.idx
		}
		return a.ex.Seq < b.ex.Seq
	})
	if name == "" {
		name = "merged"
	}
	dstSess, err := dst.CreateSession(name, "merge")
	if err != nil {
		return nil, nil, 0, err
	}
	count := 0
	for _, it := range items {
		if err := CopyExchange(it.src, dst, dstSess.ID, it.ex, nil); err != nil {
			return nil, nil, count, err
		}
		count++
	}
	seenRules := map[string]bool{}
	for _, in := range inputs {
		if in.Store == nil {
			continue
		}
		sid := in.SessionID
		if sid == "" {
			if sess, err := in.Store.LatestSession(); err == nil {
				sid = sess.ID
			}
		}
		if sid == "" {
			continue
		}
		rules, _ := in.Store.ListNoiseRules(sid)
		for _, r := range rules {
			if seenRules[r.Path] {
				continue
			}
			seenRules[r.Path] = true
			r.SessionID = dstSess.ID
			_ = dst.UpsertNoiseRule(r)
		}
	}
	analysis, err := infer.AnalyzeAndSave(dst, dstSess.ID, nil)
	if err != nil {
		return dstSess, nil, count, err
	}
	return dstSess, analysis, count, nil
}

func joinFramesPayload(frames []model.Frame, payloads [][]byte) []byte {
	var buf bytes.Buffer
	for i, f := range frames {
		if f.Direction != model.DirS2C || f.Kind != model.FrameGRPC {
			continue
		}
		if i < len(payloads) {
			buf.Write(payloads[i])
		}
	}
	return buf.Bytes()
}
