package model

import (
	"net/http"
	"sort"
	"strings"
)

const (
	ProtoHTTP  = "http"
	ProtoSSE   = "sse"
	ProtoWS    = "ws"
	ProtoGRPC  = "grpc"
	ProtoGraphQL = "graphql"
	ProtoMCP   = "mcp"

	DirC2S = "c2s"
	DirS2C = "s2c"

	FrameSSE          = "sse"
	FrameText         = "text"
	FrameBinary       = "binary"
	FrameContinuation = "continuation"
	FramePing         = "ping"
	FramePong         = "pong"
	FrameClose        = "close"
	FrameGRPC         = "grpc"

	RuleIgnore = "ignore"
	RuleStrong = "strong"
)

type Headers map[string][]string

func HeadersFromHTTP(h http.Header) Headers {
	out := make(Headers, len(h))
	for k, vv := range h {
		cp := append([]string(nil), vv...)
		out[k] = cp
	}
	return out
}

func (h Headers) HTTP() http.Header {
	out := make(http.Header, len(h))
	for k, vv := range h {
		out[k] = append([]string(nil), vv...)
	}
	return out
}

func (h Headers) Get(key string) string {
	for k, vv := range h {
		if strings.EqualFold(k, key) && len(vv) > 0 {
			return vv[0]
		}
	}
	return ""
}

func (h Headers) Values(key string) []string {
	for k, vv := range h {
		if strings.EqualFold(k, key) {
			return vv
		}
	}
	return nil
}

func (h Headers) Set(key string, values ...string) {
	for k := range h {
		if strings.EqualFold(k, key) {
			delete(h, k)
		}
	}
	h[key] = append([]string(nil), values...)
}

func (h Headers) Del(key string) {
	for k := range h {
		if strings.EqualFold(k, key) {
			delete(h, k)
		}
	}
}

func (h Headers) Clone() Headers {
	out := make(Headers, len(h))
	for k, vv := range h {
		out[k] = append([]string(nil), vv...)
	}
	return out
}

func (h Headers) SortedKeys() []string {
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

type Session struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Source    string         `json:"source"`
	CreatedAt int64          `json:"created_at"`
	UpdatedAt int64          `json:"updated_at"`
	Meta      map[string]any `json:"meta,omitempty"`
}

type Frame struct {
	ID         int64          `json:"id"`
	ExchangeID int64          `json:"exchange_id,omitempty"`
	Seq        int            `json:"seq"`
	Direction  string         `json:"direction"`
	Kind       string         `json:"kind"`
	OffsetUs   int64          `json:"offset_us"`
	DataHash   string         `json:"data_hash,omitempty"`
	DataSize   int            `json:"data_size"`
	Text       string         `json:"text,omitempty"`
	Hex        string         `json:"hex,omitempty"`
	Meta       map[string]any `json:"meta,omitempty"`
}

type Exchange struct {
	ID                  int64          `json:"id"`
	SessionID           string         `json:"session_id"`
	Seq                 int            `json:"seq"`
	Method              string         `json:"method"`
	Scheme              string         `json:"scheme"`
	Host                string         `json:"host"`
	Path                string         `json:"path"`
	Query               string         `json:"query"`
	URL                 string         `json:"url"`
	Template            string         `json:"template,omitempty"`
	GraphQLOp           string         `json:"graphql_op,omitempty"`
	GraphQLHash         string         `json:"graphql_hash,omitempty"`
	Protocol            string         `json:"protocol"`
	Status              int            `json:"status"`
	Error               string         `json:"error,omitempty"`
	RequestHeaders      Headers        `json:"request_headers"`
	ResponseHeaders     Headers        `json:"response_headers"`
	Trailers            Headers        `json:"trailers,omitempty"`
	RequestBodyHash     string         `json:"request_body_hash,omitempty"`
	ResponseBodyHash    string         `json:"response_body_hash,omitempty"`
	RequestBodySize     int64          `json:"request_body_size"`
	ResponseBodySize    int64          `json:"response_body_size"`
	RequestContentType  string         `json:"request_content_type,omitempty"`
	ResponseContentType string         `json:"response_content_type,omitempty"`
	StartedAtNs         int64          `json:"started_at_ns"`
	TTFTNs              int64          `json:"ttft_ns"`
	DurationNs          int64          `json:"duration_ns"`
	SessionKey          string         `json:"session_key,omitempty"`
	RequestPreview      string         `json:"request_preview,omitempty"`
	ResponsePreview     string         `json:"response_preview,omitempty"`
	FrameCount          int            `json:"frame_count"`
	Frames              []Frame        `json:"frames,omitempty"`
	Meta                map[string]any `json:"meta,omitempty"`
}

func (e *Exchange) EndpointKey() string {
	if e.Template != "" {
		return e.Method + " " + e.Template
	}
	return e.Method + " " + e.Path
}

type EndpointInfo struct {
	Key                string   `json:"key"`
	Method             string   `json:"method"`
	Template           string   `json:"template"`
	Protocol           string   `json:"protocol"`
	GraphQLOp          string   `json:"graphql_op,omitempty"`
	GraphQLHash        string   `json:"graphql_hash,omitempty"`
	Count              int      `json:"count"`
	ExchangeIDs        []int64  `json:"exchange_ids"`
	StatusCodes        []int    `json:"status_codes"`
	RequestContentTypes []string `json:"request_content_types,omitempty"`
	ContentTypes       []string `json:"content_types,omitempty"`
	AvgDurationMs      float64  `json:"avg_duration_ms"`
	P95DurationMs      float64  `json:"p95_duration_ms"`
	ErrorCount         int      `json:"error_count"`
}

type CausalEdge struct {
	ID           string  `json:"id"`
	FromExchange int64   `json:"from_exchange"`
	ToExchange   int64   `json:"to_exchange"`
	FromTemplate string  `json:"from_template"`
	ToTemplate   string  `json:"to_template"`
	FromPath     string  `json:"from_path"`
	ToLocation   string  `json:"to_location"`
	ToPath       string  `json:"to_path"`
	Transform    string  `json:"transform"`
	Confidence   float64 `json:"confidence"`
	SessionMatch bool    `json:"session_match"`
	SampleValue  string  `json:"sample_value,omitempty"`
}

type NoiseRule struct {
	ID        string `json:"id,omitempty" yaml:"id,omitempty"`
	SessionID string `json:"session_id,omitempty" yaml:"session_id,omitempty"`
	Path      string `json:"path" yaml:"path"`
	Action    string `json:"action" yaml:"action"`
	Reason    string `json:"reason,omitempty" yaml:"reason,omitempty"`
	Source    string `json:"source,omitempty" yaml:"source,omitempty"`
	CreatedAt int64  `json:"created_at,omitempty" yaml:"created_at,omitempty"`
}

type MockRule struct {
	ID         string            `json:"id,omitempty" yaml:"id,omitempty"`
	SessionID  string            `json:"session_id,omitempty" yaml:"session_id,omitempty"`
	Method     string            `json:"method" yaml:"method"`
	Path       string            `json:"path" yaml:"path"`
	Status     int               `json:"status" yaml:"status"`
	Headers    map[string]string `json:"headers,omitempty" yaml:"headers,omitempty"`
	Body       string            `json:"body,omitempty" yaml:"body,omitempty"`
	BodyBase64 string            `json:"body_base64,omitempty" yaml:"body_base64,omitempty"`
	DelayMs    int               `json:"delay_ms,omitempty" yaml:"delay_ms,omitempty"`
	Enabled    bool              `json:"enabled" yaml:"enabled"`
	UpdatedAt  int64             `json:"updated_at,omitempty" yaml:"updated_at,omitempty"`
}

type NoiseField struct {
	Path       string  `json:"path"`
	Key        string  `json:"key,omitempty"`
	Kind       string  `json:"kind"`
	Reason     string  `json:"reason"`
	Source     string  `json:"source"`
	Confidence float64 `json:"confidence"`
	Samples    int     `json:"samples,omitempty"`
	Distinct   int     `json:"distinct,omitempty"`
}

type NoiseReport struct {
	Fields  []NoiseField `json:"fields"`
	Headers []string     `json:"headers"`
	Rules   []NoiseRule  `json:"rules,omitempty"`
}

type FSMState struct {
	ID          string `json:"id"`
	Method      string `json:"method"`
	Template    string `json:"template"`
	Protocol    string `json:"protocol"`
	Name        string `json:"name"`
	Count       int    `json:"count"`
	InDegree    int    `json:"in_degree"`
	OutDegree   int    `json:"out_degree"`
	StatusCodes []int  `json:"status_codes"`
}

type FSMTransition struct {
	ID            string   `json:"id"`
	From          string   `json:"from"`
	To            string   `json:"to"`
	Count         int      `json:"count"`
	Mappings      []string `json:"mappings"`
	Guarded       bool     `json:"guarded"`
	MaxIterations int      `json:"max_iterations,omitempty"`
}

type FSMGuard struct {
	Cycle         []string `json:"cycle"`
	MaxIterations int      `json:"max_iterations"`
}

type FSM struct {
	States      []FSMState      `json:"states"`
	Transitions []FSMTransition `json:"transitions"`
	Cycles      [][]string      `json:"cycles"`
	Guards      []FSMGuard      `json:"guards"`
	BrokenEdges []CausalEdge    `json:"broken_edges,omitempty"`
}

type AnalysisStats struct {
	ExchangeCount   int     `json:"exchange_count"`
	EndpointCount   int     `json:"endpoint_count"`
	EdgeCount       int     `json:"edge_count"`
	StateCount      int     `json:"state_count"`
	TransitionCount int     `json:"transition_count"`
	CycleCount      int     `json:"cycle_count"`
	NoiseFieldCount int     `json:"noise_field_count"`
	AvgLatencyMs    float64 `json:"avg_latency_ms"`
	P95LatencyMs    float64 `json:"p95_latency_ms"`
}

type Analysis struct {
	SessionID   string        `json:"session_id"`
	GeneratedAt string        `json:"generated_at"`
	Endpoints   []EndpointInfo `json:"endpoints"`
	Edges       []CausalEdge  `json:"edges"`
	FSM         FSM           `json:"fsm"`
	Noise       NoiseReport   `json:"noise"`
	Stats       AnalysisStats `json:"stats"`
}

func CloneMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
