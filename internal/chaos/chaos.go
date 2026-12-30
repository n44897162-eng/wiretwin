package chaos

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Enabled       bool    `yaml:"enabled" json:"enabled"`
	Seed          int64   `yaml:"seed" json:"seed"`
	StatusRate    float64 `yaml:"status_rate" json:"status_rate"`
	StatusCodes   []int   `yaml:"status_codes" json:"status_codes"`
	UTF8SplitRate float64 `yaml:"utf8_split_rate" json:"utf8_split_rate"`
	JitterMs      float64 `yaml:"jitter_ms" json:"jitter_ms"`
	LongTailRate  float64 `yaml:"long_tail_rate" json:"long_tail_rate"`
	LongTailMs    float64 `yaml:"long_tail_ms" json:"long_tail_ms"`
	TCPCutRate    float64 `yaml:"tcp_cut_rate" json:"tcp_cut_rate"`
	BandwidthKbps float64 `yaml:"bandwidth_kbps" json:"bandwidth_kbps"`
	ClockSkewMs   int64   `yaml:"clock_skew_ms" json:"clock_skew_ms"`
}

func DefaultConfig(seed int64) Config {
	return Config{
		Enabled: true, Seed: seed, StatusRate: 0, StatusCodes: []int{429, 502, 503, 504},
		UTF8SplitRate: 0, JitterMs: 0, LongTailRate: 0, LongTailMs: 0, TCPCutRate: 0, BandwidthKbps: 0, ClockSkewMs: 0,
	}
}

func (c *Config) Normalize() {
	if c.StatusCodes == nil {
		c.StatusCodes = []int{429, 502, 503, 504}
	}
	c.StatusRate = clamp01(c.StatusRate)
	c.UTF8SplitRate = clamp01(c.UTF8SplitRate)
	c.LongTailRate = clamp01(c.LongTailRate)
	c.TCPCutRate = clamp01(c.TCPCutRate)
	if c.JitterMs < 0 {
		c.JitterMs = 0
	}
	if c.LongTailMs < 0 {
		c.LongTailMs = 0
	}
	if c.BandwidthKbps < 0 {
		c.BandwidthKbps = 0
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (c Config) Validate() error {
	for name, v := range map[string]float64{
		"status_rate": c.StatusRate, "utf8_split_rate": c.UTF8SplitRate, "long_tail_rate": c.LongTailRate, "tcp_cut_rate": c.TCPCutRate,
	} {
		if v < 0 || v > 1 || math.IsNaN(v) {
			return fmt.Errorf("%s must be within [0,1]", name)
		}
	}
	for name, v := range map[string]float64{"jitter_ms": c.JitterMs, "long_tail_ms": c.LongTailMs, "bandwidth_kbps": c.BandwidthKbps} {
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("%s must be a finite non-negative number", name)
		}
	}
	if c.ClockSkewMs < -86400000 || c.ClockSkewMs > 86400000 {
		return errors.New("clock_skew_ms out of range")
	}
	if len(c.StatusCodes) == 0 {
		return errors.New("status_codes must not be empty")
	}
	for _, code := range c.StatusCodes {
		if code < 100 || code > 599 {
			return fmt.Errorf("invalid status code %d", code)
		}
	}
	return nil
}

func ParseConfig(data []byte) (Config, error) {
	cfg := DefaultConfig(42)
	if len(data) == 0 {
		return cfg, nil
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse chaos config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return cfg, err
	}
	cfg.Normalize()
	return cfg, nil
}

func LoadConfigFile(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	return ParseConfig(b)
}

func (c Config) YAML() (string, error) {
	c.Normalize()
	b, err := yaml.Marshal(c)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (c Config) JSON() string {
	b, _ := json.Marshal(c)
	return string(b)
}

// RNG is a deterministic SplitMix64 generator (stable across platforms/Go versions).
type RNG struct {
	state uint64
}

func NewRNG(seed uint64) *RNG {
	r := &RNG{state: seed}
	r.Uint64()
	return r
}

func (r *RNG) Uint64() uint64 {
	r.state += 0x9E3779B97F4A7C15
	z := r.state
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

func (r *RNG) Float64() float64 {
	return float64(r.Uint64()>>11) / float64(uint64(1)<<53)
}

func (r *RNG) Intn(n int) int {
	if n <= 1 {
		return 0
	}
	return int(r.Uint64() % uint64(n))
}

func (r *RNG) NormFloat64() float64 {
	u1 := r.Float64()
	if u1 < 1e-12 {
		u1 = 1e-12
	}
	u2 := r.Float64()
	return math.Sqrt(-2*math.Log(u1)) * math.Cos(2*math.Pi*u2)
}

func mix(seed int64, index uint64, salt uint64) uint64 {
	x := uint64(seed) ^ (index * 0x9E3779B97F4A7C15) ^ (salt * 0xD1B54A32D192ED03)
	x ^= x >> 30
	x *= 0xBF58476D1CE4E5B9
	x ^= x >> 27
	x *= 0x94D049BB133111EB
	x ^= x >> 31
	return x
}

func round3(v float64) float64 { return math.Round(v*1000) / 1000 }

type ChunkRange struct {
	Start        int  `json:"start"`
	End          int  `json:"end"`
	UTF8Boundary bool `json:"utf8_boundary,omitempty"`
}

type FramePlan struct {
	Index       int          `json:"index"`
	DelayMs     float64      `json:"delay_ms"`
	LongTail    bool         `json:"long_tail"`
	Split       bool         `json:"split"`
	MultiByte   bool         `json:"multibyte_split"`
	Chunks      []ChunkRange `json:"chunks"`
}

type StreamPlan struct {
	Seed               int64       `json:"seed"`
	RequestIndex       uint64      `json:"request_index"`
	StatusCode         int         `json:"status_code,omitempty"`
	ClockSkewMs        int64       `json:"clock_skew_ms,omitempty"`
	TCPCut             bool        `json:"tcp_cut,omitempty"`
	TCPCutFraction     float64     `json:"tcp_cut_fraction,omitempty"`
	TCPCutAfterFrames  int         `json:"tcp_cut_after_frames,omitempty"`
	TCPCutAfterBytes   int         `json:"tcp_cut_after_bytes,omitempty"`
	BandwidthKbps      float64     `json:"bandwidth_kbps,omitempty"`
	IsSSE              bool        `json:"is_sse,omitempty"`
	Frames             []FramePlan `json:"frames,omitempty"`
	BodyChunks         []ChunkRange `json:"body_chunks,omitempty"`
}

func UTF8InternalBoundaries(b []byte) []int {
	var out []int
	for i := 0; i < len(b); {
		r, size := utf8.DecodeRune(b[i:])
		if r == utf8.RuneError && size == 1 {
			i++
			continue
		}
		for k := 1; k < size; k++ {
			out = append(out, i+k)
		}
		i += size
	}
	return out
}

func splitChunksByBandwidth(chunks []ChunkRange, kbps float64) []ChunkRange {
	if kbps <= 0 {
		return chunks
	}
	const maxChunk = 1024
	var out []ChunkRange
	for _, ch := range chunks {
		start := ch.Start
		for start < ch.End {
			end := start + maxChunk
			if end > ch.End {
				end = ch.End
			}
			out = append(out, ChunkRange{Start: start, End: end, UTF8Boundary: ch.UTF8Boundary && end == ch.End})
			start = end
		}
	}
	return out
}

func planFrameChunks(frame []byte, split bool, rng *RNG, bandwidth float64) ([]ChunkRange, bool, bool) {
	n := len(frame)
	if n == 0 {
		return nil, split, false
	}
	multi := false
	var chunks []ChunkRange
	if split && n > 1 {
		internal := UTF8InternalBoundaries(frame)
		if len(internal) > 0 {
			multi = true
			idx := internal[rng.Intn(len(internal))]
			points := []int{idx}
			if len(internal) > 2 && rng.Float64() < 0.5 {
				idx2 := internal[rng.Intn(len(internal))]
				if idx2 != idx {
					points = append(points, idx2)
				}
			}
			sort.Ints(points)
			prev := 0
			for i, p := range points {
				chunks = append(chunks, ChunkRange{Start: prev, End: p, UTF8Boundary: i < len(points)})
				prev = p
			}
			chunks = append(chunks, ChunkRange{Start: prev, End: n})
		} else {
			mid := n / 2
			if mid <= 0 {
				mid = 1
			}
			chunks = []ChunkRange{{Start: 0, End: mid}, {Start: mid, End: n}}
		}
	} else {
		chunks = []ChunkRange{{Start: 0, End: n}}
	}
	chunks = splitChunksByBandwidth(chunks, bandwidth)
	// Mark boundary flag on chunk ending inside a multibyte rune.
	if multi {
		for i := range chunks {
			if i < len(chunks)-1 {
				// UTF8Boundary already set for planned split boundaries; preserve.
			}
		}
	}
	return chunks, split, multi
}

// StatusCodeFor returns the deterministic injected status code for a trigger, or 0.
func StatusCodeFor(cfg Config, requestIndex uint64) int {
	cfg.Normalize()
	if !cfg.Enabled || cfg.StatusRate <= 0 || len(cfg.StatusCodes) == 0 {
		return 0
	}
	r := NewRNG(mix(cfg.Seed, requestIndex, 1))
	if r.Float64() < cfg.StatusRate {
		return cfg.StatusCodes[r.Intn(len(cfg.StatusCodes))]
	}
	return 0
}

// BuildStreamPlan deterministically plans all chaos decisions for one request.
func BuildStreamPlan(cfg Config, requestIndex uint64, isSSE bool, frames [][]byte, body []byte) *StreamPlan {
	cfg.Normalize()
	plan := &StreamPlan{
		Seed: cfg.Seed, RequestIndex: requestIndex, ClockSkewMs: cfg.ClockSkewMs, BandwidthKbps: cfg.BandwidthKbps,
		IsSSE: isSSE,
	}
	if !cfg.Enabled {
		plan.ClockSkewMs = 0
		plan.BandwidthKbps = 0
	}
	// Status injection decision.
	plan.StatusCode = StatusCodeFor(cfg, requestIndex)
	// TCP cut decision.
	if cfg.Enabled && cfg.TCPCutRate > 0 {
		r := NewRNG(mix(cfg.Seed, requestIndex, 2))
		if r.Float64() < cfg.TCPCutRate {
			plan.TCPCut = true
			plan.TCPCutFraction = round3(0.25 + r.Float64()*0.5)
		}
	}
	if isSSE {
		for i, fr := range frames {
			fp := FramePlan{Index: i}
			if cfg.Enabled {
				rj := NewRNG(mix(cfg.Seed, requestIndex, 0x100+uint64(i)))
				base := math.Abs(rj.NormFloat64()) * cfg.JitterMs
				lt := rj.Float64() < cfg.LongTailRate
				delay := base
				if lt {
					delay += cfg.LongTailMs
				}
				fp.DelayMs = round3(delay)
				fp.LongTail = lt
				rs := NewRNG(mix(cfg.Seed, requestIndex, 0x200+uint64(i)))
				split := cfg.UTF8SplitRate > 0 && rs.Float64() < cfg.UTF8SplitRate
				fp.Chunks, fp.Split, fp.MultiByte = planFrameChunks(fr, split, rs, plan.BandwidthKbps)
			} else {
				fp.Chunks, _, _ = planFrameChunks(fr, false, nil, 0)
			}
			plan.Frames = append(plan.Frames, fp)
		}
		if plan.TCPCut {
			if len(frames) > 1 {
				cut := 1 + int(plan.TCPCutFraction*float64(len(frames)-1))
				if cut < 1 {
					cut = 1
				}
				if cut >= len(frames) {
					cut = len(frames) - 1
				}
				plan.TCPCutAfterFrames = cut
			} else {
				plan.TCPCutAfterBytes = cutBytes(len(body), plan.TCPCutFraction)
			}
		}
		return plan
	}
	// Non-SSE body chunks (used for bandwidth throttling / cut).
	if len(body) > 0 {
		base := []ChunkRange{{Start: 0, End: len(body)}}
		plan.BodyChunks = splitChunksByBandwidth(base, plan.BandwidthKbps)
	}
	if plan.TCPCut {
		plan.TCPCutAfterBytes = cutBytes(len(body), plan.TCPCutFraction)
	}
	return plan
}

func cutBytes(n int, frac float64) int {
	if n <= 1 {
		return 0
	}
	cut := int(frac * float64(n))
	if cut < 1 {
		cut = 1
	}
	if cut >= n {
		cut = n - 1
	}
	return cut
}

type TraceEvent struct {
	Trigger uint64         `json:"trigger"`
	Seq     int            `json:"seq"`
	Type    string         `json:"type"`
	Frame   int            `json:"frame,omitempty"`
	Detail  map[string]any `json:"detail,omitempty"`
}
