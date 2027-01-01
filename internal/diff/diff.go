package diff

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/grpcproto"
	"github.com/n44897162-eng/wiretwin/internal/infer"
	"github.com/n44897162-eng/wiretwin/internal/llm"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

type Options struct {
	SessionID          string
	TargetA            string
	TargetB            string
	Rounds             int
	LatencyThresholdMs float64
	TTFTThresholdMs    float64
	Epsilon            float64
	Timeout            time.Duration
	Rules              []model.NoiseRule
	ExtraHeaders       model.Headers
	SafeOnly           bool
	AllowPaths         []string
	BeforeRound        string
	AfterRound         string
	HookTimeout        time.Duration
	ProtoSchema        *grpcproto.Schema
	TokenThresholdPct  float64
	CostThresholdPct   float64
	LLMPricing         llm.PriceTable
}

const (
	CatTypeDrift      = "TYPE_DRIFT"
	CatSchemaBreak    = "SCHEMA_BREAK"
	CatFieldAdded     = "FIELD_ADDED"
	CatValueChange    = "VALUE_CHANGE"
	CatStatusChange   = "STATUS_CHANGE"
	CatHeaderChange   = "HEADER_CHANGE"
	CatNoiseMasked    = "NOISE_MASKED"
	CatLatency        = "LATENCY_INCREASE"
	CatTTFT           = "TTFT_INCREASE"
	CatStream         = "STREAM_CHANGE"
	CatEncoding       = "ENCODING_CORRUPTION"
	CatWSClose        = "WS_CLOSE_CODE"
	CatWSBinary       = "WS_BINARY_CHANGE"
	CatBinary         = "BINARY_CHANGE"
	CatTransport      = "TRANSPORT_ERROR"
	CatToolCallDrift  = "TOOL_CALL_SCHEMA_DRIFT"
	CatFinishReason   = "FINISH_REASON_CHANGE"
	CatTokenInflation = "TOKEN_INFLATION"
	CatCostInflation  = "COST_INFLATION"
	CatPromptDrift    = "PROMPT_DRIFT"
)

type Finding struct {
	ID             string `json:"id"`
	ExchangeSeq    int    `json:"exchange_seq"`
	ExchangeID     int64  `json:"exchange_id"`
	Method         string `json:"method,omitempty"`
	RequestPath    string `json:"request_path,omitempty"`
	Template       string `json:"template,omitempty"`
	Protocol       string `json:"protocol,omitempty"`
	RequestPreview string `json:"request_preview,omitempty"`
	Category       string `json:"category"`
	Badge          string `json:"badge"`
	Path           string `json:"path"`
	Message        string `json:"message"`
	A              any    `json:"a,omitempty"`
	B              any    `json:"b,omitempty"`
	Breaking       bool   `json:"breaking"`
	Latency        bool   `json:"latency"`
	NoiseClassified bool  `json:"noise_classified"`
	Severity       string `json:"severity"`
	Source         string `json:"source"`
}

type Comparison struct {
	ExchangeSeq       int      `json:"exchange_seq"`
	ExchangeID        int64    `json:"exchange_id"`
	Method            string   `json:"method"`
	Path              string   `json:"request_path"`
	Template          string   `json:"template"`
	Protocol          string   `json:"protocol"`
	RequestPreview    string   `json:"request_preview,omitempty"`
	AStatus           int      `json:"a_status"`
	BStatus           int      `json:"b_status"`
	ABody             any      `json:"a_body,omitempty"`
	BBody             any      `json:"b_body,omitempty"`
	AText             string   `json:"a_text,omitempty"`
	BText             string   `json:"b_text,omitempty"`
	HasStream         bool     `json:"has_stream,omitempty"`
	StreamDoneA       bool     `json:"stream_done_a,omitempty"`
	StreamDoneB       bool     `json:"stream_done_b,omitempty"`
	MedianDurationA   float64  `json:"median_duration_a_ms"`
	MedianDurationB   float64  `json:"median_duration_b_ms"`
	MedianTTFTA       float64  `json:"median_ttft_a_ms,omitempty"`
	MedianTTFTB       float64  `json:"median_ttft_b_ms,omitempty"`
	SamplesDurationA  []float64 `json:"samples_duration_a_ms,omitempty"`
	SamplesDurationB  []float64 `json:"samples_duration_b_ms,omitempty"`
	SamplesTTFTA      []float64 `json:"samples_ttft_a_ms,omitempty"`
	SamplesTTFTB      []float64 `json:"samples_ttft_b_ms,omitempty"`
	NoisePaths        []string `json:"noise_paths,omitempty"`
	Findings          []Finding `json:"-"`
}

type LatencyStat struct {
	ID           string  `json:"id"`
	Scope        string  `json:"scope"`
	Kind         string  `json:"kind"`
	Method       string  `json:"method"`
	Template     string  `json:"template"`
	Path         string  `json:"path"`
	NA           int     `json:"n_a"`
	NB           int     `json:"n_b"`
	P50A         float64 `json:"p50_a_ms"`
	P50B         float64 `json:"p50_b_ms"`
	P95A         float64 `json:"p95_a_ms"`
	P95B         float64 `json:"p95_b_ms"`
	DeltaP95     float64 `json:"delta_p95_ms"`
	U            float64 `json:"u"`
	P            float64 `json:"p_value"`
	Significant  bool    `json:"significant"`
	ThresholdMs  float64 `json:"threshold_ms"`
	FindingID    string  `json:"finding_id,omitempty"`
}

type Summary struct {
	TotalExchanges     int     `json:"total_exchanges"`
	Regressions        int     `json:"regressions"`
	Breaking           int     `json:"breaking"`
	ValueChanges       int     `json:"value_changes"`
	TypeDrifts         int     `json:"type_drifts"`
	SchemaBreaks       int     `json:"schema_breaks"`
	FieldAdditions     int     `json:"field_additions"`
	StatusChanges      int     `json:"status_changes"`
	HeaderChanges      int     `json:"header_changes"`
	EncodingCorruptions int    `json:"encoding_corruptions"`
	LatencyRegressions int     `json:"latency_regressions"`
	TTFTRegressions    int     `json:"ttft_regressions"`
	ToolCallDrifts      int     `json:"tool_call_drifts"`
	FinishReasonChanges int     `json:"finish_reason_changes"`
	TokenInflations     int     `json:"token_inflations"`
	CostInflations      int     `json:"cost_inflations,omitempty"`
	PromptDrifts        int     `json:"prompt_drifts,omitempty"`
	NoiseMasked         int     `json:"noise_masked"`
	NoiseFields        int     `json:"noise_fields"`
	HealthScore        int     `json:"health_score"`
	ExitCode           int     `json:"exit_code"`
	Rounds             int     `json:"rounds"`
	PValue             float64 `json:"p_value_threshold"`
}

type Result struct {
	GeneratedAt        string             `json:"generated_at"`
	SessionID          string             `json:"session_id"`
	SessionName        string             `json:"session_name"`
	TargetA            string             `json:"target_a"`
	TargetB            string             `json:"target_b"`
	Rounds             int                `json:"rounds"`
	LatencyThresholdMs float64            `json:"latency_threshold_ms"`
	TTFTThresholdMs    float64            `json:"ttft_threshold_ms"`
	TokenThresholdPct  float64            `json:"token_threshold_pct"`
	Epsilon            float64            `json:"epsilon"`
	Summary            Summary            `json:"summary"`
	Comparisons        []Comparison       `json:"comparisons"`
	AllFindings        []Finding          `json:"all_findings"`
	Findings           []Finding          `json:"findings"`
	Masked             []Finding          `json:"masked"`
	Latency            []LatencyStat      `json:"latency"`
	NoiseFields        []model.NoiseField `json:"noise_fields"`
	NoiseHeaders       []string           `json:"noise_headers"`
	Rules              []model.NoiseRule  `json:"rules"`
	SafeOnly           bool               `json:"safe_only,omitempty"`
	SkippedUnsafe      int                `json:"skipped_unsafe,omitempty"`
	Notes              []string           `json:"notes"`
}

func badgeFor(category string) string {
	switch category {
	case CatTypeDrift:
		return "[TYPE DRIFT]"
	case CatSchemaBreak:
		return "[SCHEMA BREAK]"
	case CatFieldAdded:
		return "[FIELD ADDED]"
	case CatValueChange:
		return "[VALUE CHANGE]"
	case CatStatusChange:
		return "[STATUS CHANGE]"
	case CatHeaderChange:
		return "[HEADER CHANGE]"
	case CatNoiseMasked:
		return "[NOISE MASKED]"
	case CatLatency:
		return "[LATENCY ↑]"
	case CatTTFT:
		return "[TTFT ↑]"
	case CatStream:
		return "[STREAM CHANGE]"
	case CatEncoding:
		return "[UTF-8 CORRUPTION]"
	case CatWSClose:
		return "[WS CLOSE CODE]"
	case CatWSBinary:
		return "[BINARY TRUNCATION]"
	case CatBinary:
		return "[BINARY CHANGE]"
	case CatTransport:
		return "[TRANSPORT ERROR]"
	case CatToolCallDrift:
		return "[TOOL CALL DRIFT]"
	case CatFinishReason:
		return "[FINISH REASON]"
	case CatTokenInflation:
		return "[TOKEN INFLATION]"
	case CatCostInflation:
		return "[COST INFLATION]"
	case CatPromptDrift:
		return "[PROMPT DRIFT]"
	}
	return "[" + strings.ReplaceAll(category, "_", " ") + "]"
}

func findingID(seq int, category, path, extra string) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%s|%s|%s", seq, category, path, extra)))
	return "f_" + hex.EncodeToString(sum[:8])
}

func makeFinding(ex *model.Exchange, template string, category, path, message string, a, b any, breaking bool) Finding {
	seq := 0
	var id int64
	method, reqPath, proto, preview := "", "", "", ""
	if ex != nil {
		seq = ex.Seq
		id = ex.ID
		method, reqPath, proto, preview = ex.Method, ex.Path, ex.Protocol, truncatePreview(ex.RequestPreview)
	}
	sev := "medium"
	if breaking {
		sev = "high"
	}
	return Finding{
		ID: findingID(seq, category, path, message), ExchangeSeq: seq, ExchangeID: id, Method: method, RequestPath: reqPath,
		Template: template, Protocol: proto, RequestPreview: preview, Category: category, Badge: badgeFor(category),
		Path: path, Message: message, A: a, B: b, Breaking: breaking, Severity: sev, Source: "semantic",
	}
}

func truncatePreview(s string) string {
	if len(s) > 240 {
		return s[:240]
	}
	return s
}

func ValidateTarget(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("target %q must use http or https", raw)
	}
	if u.Host == "" {
		return nil, fmt.Errorf("target %q is missing host", raw)
	}
	return u, nil
}

func normalizeOptions(opts Options) (Options, error) {
	if opts.Rounds <= 0 {
		opts.Rounds = 10
	}
	if opts.Rounds > 50 {
		return opts, fmt.Errorf("rounds must be between 1 and 50")
	}
	if opts.LatencyThresholdMs <= 0 {
		opts.LatencyThresholdMs = 20
	}
	if opts.TTFTThresholdMs <= 0 {
		opts.TTFTThresholdMs = 20
	}
	if opts.Epsilon <= 0 {
		opts.Epsilon = 1e-9
	}
	if opts.Timeout <= 0 {
		opts.Timeout = 15 * time.Second
	}
	if opts.HookTimeout <= 0 {
		opts.HookTimeout = 30 * time.Second
	}
	if opts.TokenThresholdPct <= 0 {
		opts.TokenThresholdPct = 20
	}
	if opts.CostThresholdPct <= 0 {
		opts.CostThresholdPct = 20
	}
	if opts.ExtraHeaders != nil {
		opts.ExtraHeaders = opts.ExtraHeaders.Clone()
	}
	if _, err := ValidateTarget(opts.TargetA); err != nil {
		return opts, err
	}
	if _, err := ValidateTarget(opts.TargetB); err != nil {
		return opts, err
	}
	opts.Rules = infer.NormalizeRules(opts.Rules)
	return opts, nil
}

// Recompute applies noise rules to the cached findings and recomputes summary/health.
func Recompute(res *Result, rules []model.NoiseRule) {
	rules = infer.NormalizeRules(rules)
	res.Rules = rules
	base := infer.NoiseModel{Fields: res.NoiseFields, Headers: res.NoiseHeaders}
	base = base.WithRules(rules)
	active := make([]Finding, 0, len(res.AllFindings))
	masked := make([]Finding, 0)
	noisePaths := map[string]bool{}
	for _, nf := range res.NoiseFields {
		noisePaths[infer.NormalizePath(nf.Path)] = true
	}
	sum := Summary{TotalExchanges: len(res.Comparisons), Rounds: res.Rounds, PValue: 0.05}
	for _, f := range res.AllFindings {
		f.Badge = badgeFor(f.Category)
		maskedFlag := f.NoiseClassified
		if r, ok := infer.RuleForPath(rules, f.Path); ok {
			maskedFlag = r.Action == model.RuleIgnore
		} else if strings.HasPrefix(f.Path, "header:") && base.IsVolatileHeader(strings.TrimPrefix(f.Path, "header:")) {
			maskedFlag = true
		} else if !strings.HasPrefix(f.Path, "header:") && base.IsVolatilePath(f.Path) {
			maskedFlag = true
		}
		if f.Category == CatLatency || f.Category == CatTTFT {
			maskedFlag = false
			if r, ok := infer.RuleForPath(rules, f.Path); ok && r.Action == model.RuleIgnore {
				maskedFlag = true
			}
		}
		if maskedFlag {
			f.Badge = badgeFor(CatNoiseMasked)
			masked = append(masked, f)
			noisePaths[infer.NormalizePath(f.Path)] = true
			continue
		}
		active = append(active, f)
		switch f.Category {
		case CatTypeDrift:
			sum.TypeDrifts++
		case CatSchemaBreak:
			sum.SchemaBreaks++
		case CatFieldAdded:
			sum.FieldAdditions++
		case CatValueChange:
			sum.ValueChanges++
		case CatStatusChange:
			sum.StatusChanges++
		case CatHeaderChange:
			sum.HeaderChanges++
		case CatEncoding:
			sum.EncodingCorruptions++
		case CatLatency:
			sum.LatencyRegressions++
		case CatTTFT:
			sum.TTFTRegressions++
		case CatToolCallDrift:
			sum.ToolCallDrifts++
		case CatFinishReason:
			sum.FinishReasonChanges++
		case CatTokenInflation:
			sum.TokenInflations++
		case CatCostInflation:
			sum.CostInflations++
		case CatPromptDrift:
			sum.PromptDrifts++
		}
		if f.Breaking {
			sum.Breaking++
		}
	}
	sortFindings(active)
	sortFindings(masked)
	res.Findings = active
	res.Masked = masked
	sum.Regressions = len(active)
	sum.NoiseMasked = len(masked)
	sum.NoiseFields = len(noisePaths)
	score := 100
	for _, f := range active {
		switch f.Category {
		case CatTypeDrift, CatSchemaBreak, CatStatusChange, CatStream, CatEncoding, CatWSClose, CatWSBinary, CatBinary, CatTransport:
			score -= 10
		case CatValueChange:
			if f.Breaking {
				score -= 8
			} else {
				score -= 5
			}
		case CatLatency, CatTTFT:
			score -= 8
		case CatToolCallDrift, CatFinishReason, CatTokenInflation, CatCostInflation, CatPromptDrift:
			score -= 10
		case CatHeaderChange:
			score -= 5
		case CatFieldAdded:
			score -= 3
		default:
			score -= 4
		}
	}
	if score < 0 {
		score = 0
	}
	sum.HealthScore = score
	if sum.Regressions > 0 {
		sum.ExitCode = 1
	}
	res.Summary = sum
	// Refresh per-comparison noise paths and finding slices.
	byEx := map[int64][]Finding{}
	for _, f := range active {
		if f.ExchangeID != 0 {
			byEx[f.ExchangeID] = append(byEx[f.ExchangeID], f)
		}
	}
	for i := range res.Comparisons {
		c := &res.Comparisons[i]
		c.Findings = byEx[c.ExchangeID]
		npSet := map[string]bool{}
		for _, f := range masked {
			if f.ExchangeID == c.ExchangeID {
				npSet[infer.NormalizePath(f.Path)] = true
			}
		}
		c.NoisePaths = c.NoisePaths[:0]
		for p := range npSet {
			c.NoisePaths = append(c.NoisePaths, p)
		}
		sort.Strings(c.NoisePaths)
	}
}

func sortFindings(fs []Finding) {
	sort.SliceStable(fs, func(i, j int) bool {
		if fs[i].ExchangeSeq != fs[j].ExchangeSeq {
			return fs[i].ExchangeSeq < fs[j].ExchangeSeq
		}
		if fs[i].Path != fs[j].Path {
			return fs[i].Path < fs[j].Path
		}
		return fs[i].ID < fs[j].ID
	})
}

func dedupeFindings(in []Finding) []Finding {
	seen := map[string]bool{}
	out := make([]Finding, 0, len(in))
	for _, f := range in {
		key := f.ID + "|" + f.Path + "|" + f.Message
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, f)
	}
	return out
}

func httpClient(timeout time.Duration) *http.Client {
	tr := &http.Transport{
		Proxy:               nil,
		ForceAttemptHTTP2:   true,
		MaxIdleConns:        64,
		MaxIdleConnsPerHost: 32,
		IdleConnTimeout:     60 * time.Second,
		DisableCompression:  true,
	}
	return &http.Client{
		Transport: tr,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func requireSession(store *storage.Store, id string) (*model.Session, error) {
	if strings.TrimSpace(id) == "" {
		s, err := store.LatestSession()
		if errors.Is(err, storage.ErrNotFound) {
			return nil, errors.New("no session found in database")
		}
		return s, err
	}
	return store.GetSession(id)
}
