export type ViewKey = 'overview' | 'endpoints' | 'graph' | 'traffic' | 'diff' | 'shadow' | 'chaos' | 'sessions';
export type Theme = 'dark' | 'light';

export interface Session {
  id: string;
  name: string;
  source: string;
  created_at: number;
  updated_at: number;
  meta?: Record<string, unknown>;
}

export interface AnalysisStats {
  exchange_count: number;
  endpoint_count: number;
  edge_count: number;
  state_count: number;
  transition_count: number;
  cycle_count: number;
  noise_field_count: number;
  avg_latency_ms: number;
  p95_latency_ms: number;
}

export interface EndpointInfo {
  key: string;
  method: string;
  template: string;
  protocol: string;
  graphql_op?: string;
  graphql_hash?: string;
  count: number;
  exchange_ids: number[];
  status_codes: number[];
  request_content_types?: string[];
  content_types?: string[];
  avg_duration_ms: number;
  p95_duration_ms: number;
  error_count: number;
}

export interface CausalEdge {
  id: string;
  from_exchange: number;
  to_exchange: number;
  from_template: string;
  to_template: string;
  from_path: string;
  to_location: string;
  to_path: string;
  transform: string;
  confidence: number;
  session_match: boolean;
  sample_value?: string;
}

export interface NoiseRule {
  id?: string;
  session_id?: string;
  path: string;
  action: string;
  reason?: string;
  source?: string;
  created_at?: number;
}

export interface NoiseField {
  path: string;
  key?: string;
  kind: string;
  reason: string;
  source: string;
  confidence: number;
  samples?: number;
  distinct?: number;
}

export interface FSMState {
  id: string;
  method: string;
  template: string;
  protocol: string;
  name: string;
  count: number;
  in_degree: number;
  out_degree: number;
  status_codes: number[];
}

export interface FSMTransition {
  id: string;
  from: string;
  to: string;
  count: number;
  mappings: string[];
  guarded: boolean;
  max_iterations?: number;
}

export interface FSMGuard {
  cycle: string[];
  max_iterations: number;
}

export interface FSMGraph {
  nodes: FSMState[];
  edges: FSMTransition[];
  cycles: string[][];
  guards: FSMGuard[];
  broken_edges?: CausalEdge[];
  causal_edges: CausalEdge[];
  stats: AnalysisStats;
}

export interface SessionInfo {
  session: Session;
  analysis_summary: AnalysisStats;
  analysis_generated_at: string;
  replay_url: string;
  replay_running: boolean;
  rules: NoiseRule[];
  targets: { a: string; b: string };
  rounds: number;
  diff_status: string;
  diff_error: string;
  health_score: number;
  session_path?: string;
}

export interface EndpointsPayload {
  endpoints: EndpointInfo[];
  noise_fields: NoiseField[];
  noise_headers: string[];
  stats: AnalysisStats;
}

export interface ExchangeItem {
  id: number;
  seq: number;
  method: string;
  path: string;
  query: string;
  template: string;
  endpoint: string;
  protocol: string;
  graphql_op?: string;
  status: number;
  error?: string;
  duration_ms: number;
  ttft_ms: number;
  request_body_size: number;
  response_body_size: number;
  frame_count: number;
  started_at_ns: number;
  response_content_type?: string;
  summary: string;
  preview?: string;
}

export interface ExchangesPayload {
  items: ExchangeItem[];
  total: number;
}

export interface FrameDetail {
  id: number;
  seq: number;
  direction: string;
  kind: string;
  offset_us: number;
  data_size: number;
  text: string;
  hex: string;
  base64?: string;
  truncated?: boolean;
  meta?: Record<string, unknown>;
}

export interface BodyView {
  kind: string;
  text?: string;
  base64?: string;
  size: number;
  sha256?: string;
  magic?: string;
  truncated?: boolean;
}

export interface GrpcFrameDecoded {
  index: number;
  direction?: string;
  compressed: boolean;
  trailer?: boolean;
  trailers?: Record<string, string>;
  length: number;
  message?: unknown;
  error?: string;
}

export interface LLMToolCall {
  index: number;
  id?: string;
  type?: string;
  name: string;
  arguments_raw?: string;
  arguments?: unknown;
  arguments_valid: boolean;
}

export interface LLMUsage {
  input_tokens: number;
  output_tokens: number;
  total_tokens: number;
  cache_read_tokens?: number;
  cache_write_tokens?: number;
  reasoning_tokens?: number;
}

export interface LLMCostEstimate {
  model?: string;
  input_usd: number;
  output_usd: number;
  cache_read_usd?: number;
  cache_write_usd?: number;
  total_usd: number;
  estimated: boolean;
  matched_rule?: string;
}

export interface LLMPromptInfo {
  model?: string;
  system_prompt?: string;
  user_prompt?: string;
  message_count?: number;
  tool_count?: number;
  temperature?: number;
  max_tokens?: number;
}

export interface LLMDetail {
  detected: boolean;
  provider: string;
  protocol: string;
  model?: string;
  streaming: boolean;
  thinking?: string;
  content?: string;
  tool_calls?: LLMToolCall[];
  finish_reason?: string;
  usage: LLMUsage;
  cost?: LLMCostEstimate;
  prompt?: LLMPromptInfo;
  instructions?: string;
  event_count: number;
  ttft_ms?: number;
  duration_ms?: number;
  tpot_ms?: number;
  output_tokens?: number;
  error?: string;
}

export interface GrpcDetail {
  schema_loaded: boolean;
  method: string;
  error?: string;
  service?: string;
  rpc?: string;
  input_type?: string;
  output_type?: string;
  server_streaming?: boolean;
  client_streaming?: boolean;
  request?: unknown;
  response?: unknown;
  request_frames?: GrpcFrameDecoded[];
  response_frames?: GrpcFrameDecoded[];
  request_error?: string;
  response_error?: string;
}

export interface ExchangeDetail {
  exchange: ExchangeItem & {
    session_id: string;
    scheme: string;
    host: string;
    url: string;
    request_headers?: Record<string, string[]>;
    response_headers?: Record<string, string[]>;
    trailers?: Record<string, string[]>;
    request_body_hash?: string;
    response_body_hash?: string;
    request_content_type?: string;
    response_content_type?: string;
    started_at_ns: number;
    ttft_ns: number;
    duration_ns: number;
    request_preview?: string;
    response_preview?: string;
    meta?: Record<string, unknown>;
  };
  request_body: BodyView;
  response_body: BodyView;
  frames: FrameDetail[];
  grpc?: GrpcDetail;
  llm?: LLMDetail;
}

export interface DiffFinding {
  id: string;
  exchange_seq: number;
  exchange_id: number;
  method?: string;
  request_path?: string;
  template?: string;
  protocol?: string;
  request_preview?: string;
  category: string;
  badge: string;
  path: string;
  message: string;
  a?: unknown;
  b?: unknown;
  breaking: boolean;
  latency: boolean;
  noise_classified: boolean;
  severity: string;
  source: string;
}

export interface DiffComparison {
  exchange_seq: number;
  exchange_id: number;
  method: string;
  request_path: string;
  template: string;
  protocol: string;
  request_preview?: string;
  a_status: number;
  b_status: number;
  a_body?: unknown;
  b_body?: unknown;
  a_text?: string;
  b_text?: string;
  has_stream?: boolean;
  stream_done_a?: boolean;
  stream_done_b?: boolean;
  median_duration_a_ms?: number;
  median_duration_b_ms?: number;
  median_ttft_a_ms?: number;
  median_ttft_b_ms?: number;
  noise_paths?: string[];
}

export interface LatencyStat {
  id: string;
  scope: string;
  kind: string;
  method: string;
  template: string;
  path: string;
  n_a: number;
  n_b: number;
  p50_a_ms: number;
  p50_b_ms: number;
  p95_a_ms: number;
  p95_b_ms: number;
  delta_p95_ms: number;
  u: number;
  p_value: number;
  significant: boolean;
  threshold_ms: number;
  finding_id?: string;
}

export interface DiffSummary {
  total_exchanges: number;
  regressions: number;
  breaking: number;
  value_changes: number;
  type_drifts: number;
  schema_breaks: number;
  field_additions: number;
  status_changes: number;
  header_changes: number;
  encoding_corruptions: number;
  latency_regressions: number;
  ttft_regressions: number;
  tool_call_drifts?: number;
  finish_reason_changes?: number;
  token_inflations?: number;
  noise_masked: number;
  noise_fields: number;
  health_score: number;
  exit_code: number;
  rounds: number;
  p_value_threshold: number;
}

export interface DiffResult {
  generated_at: string;
  session_id: string;
  session_name: string;
  target_a: string;
  target_b: string;
  rounds: number;
  latency_threshold_ms: number;
  ttft_threshold_ms: number;
  epsilon: number;
  summary: DiffSummary;
  comparisons: DiffComparison[];
  all_findings: DiffFinding[];
  findings: DiffFinding[];
  masked: DiffFinding[];
  latency: LatencyStat[] | null;
  noise_fields: NoiseField[];
  noise_headers: string[];
  rules: NoiseRule[];
  notes: string[];
}

export interface DiffPayload {
  status: string;
  error: string;
  targets: { a: string; b: string };
  rounds: number;
  result: DiffResult | null;
  last_run?: string;
}

export interface Overview {
  kpis: {
    requests: number;
    endpoints: number;
    causal_edges: number;
    health_score: number;
    regressions: number;
    noise_masked: number;
  };
  sparkline: { t: number; requests: number; errors: number; p95_ms: number }[];
  protocols: { name: string; value: number }[];
  latency: {
    p50_ms: number;
    p95_ms: number;
    p99_ms: number;
    bars: { label: string; value: number }[];
    endpoints: { endpoint: string; p50: number; p95: number; p99: number; count: number }[];
  };
  status_counts: Record<string, number>;
  anomalies: DiffFinding[];
  diff_available: boolean;
  diff_summary: DiffSummary | null;
  session: { id: string; name: string; source: string };
  replay_url: string;
}

export interface ChaosConfig {
  enabled: boolean;
  seed: number;
  status_rate: number;
  status_codes: number[];
  utf8_split_rate: number;
  jitter_ms: number;
  long_tail_rate: number;
  long_tail_ms: number;
  tcp_cut_rate: number;
  bandwidth_kbps: number;
  clock_skew_ms: number;
}

export interface ReplayInfo {
  running: boolean;
  url: string;
  chaos: ChaosConfig;
  seed: number;
}

export interface RequestLog {
  id: number;
  trigger: number;
  time: number;
  method: string;
  path: string;
  status: number;
  duration_ms: number;
  ttft_ms: number;
  protocol: string;
  faults?: string[];
  error?: string;
  bytes: number;
  fallback?: string;
}

export interface TelemetrySnapshot {
  now: number;
  uptime_ms: number;
  total: number;
  active_requests: number;
  active_streams: number;
  rps: number;
  status_2xx: number;
  status_4xx: number;
  status_5xx: number;
  status_other: number;
  faults: number;
  rps_series: { t: number; rps: number }[];
  ttft_buckets: { label: string; count: number }[];
  fault_counts: Record<string, number>;
  recent: RequestLog[];
  total_bytes: number;
}

export interface TelemetryEnvelope {
  running: boolean;
  replay_url: string;
  chaos: ChaosConfig;
  snapshot: TelemetrySnapshot;
}

export interface LogEntry {
  id: number;
  time: number;
  level: string;
  source: string;
  message: string;
  exchange_id?: number;
}

export interface ExportFile {
  name: string;
  content_type: string;
  content: string;
}

export interface ExportPayload {
  format: string;
  files: ExportFile[];
}

export interface SessionEntry {
  path: string;
  name: string;
  size: number;
  updated_at: number;
  current: boolean;
}

export interface SessionsPayload {
  sessions: SessionEntry[];
  current: string;
}

export interface RecordStatus {
  running: boolean;
  url?: string;
  listen?: string;
  session_id?: string;
  path?: string;
  name?: string;
  upstream?: string;
  started_at?: number;
  error?: string;
  stats?: Record<string, unknown>;
}

export interface MockRule {
  id?: string;
  session_id?: string;
  method: string;
  path: string;
  status: number;
  headers?: Record<string, string>;
  body?: string;
  body_base64?: string;
  delay_ms?: number;
  enabled: boolean;
  updated_at?: number;
}

export interface MocksPayload {
  mocks: MockRule[];
  file: string;
}

export interface TrendRun {
  id: number;
  created_at: number;
  session_id: string;
  session_name: string;
  target_a: string;
  target_b: string;
  report_path?: string;
  health_score: number;
  regressions: number;
  breaking: number;
  type_drifts: number;
  schema_breaks: number;
  value_changes: number;
  latency_regressions: number;
  ttft_regressions: number;
  tool_call_drifts: number;
  finish_reason_changes: number;
  token_inflations: number;
  noise_masked: number;
  exit_code: number;
}

export interface TrendCheck {
  degraded: boolean;
  consecutive_degradations: number;
  window: number;
  runs: number;
  latest_health: number;
  delta_health: number;
  delta_regressions: number;
  message: string;
}

export interface TrendsPayload {
  enabled: boolean;
  db: string;
  runs: TrendRun[];
  check: TrendCheck;
}

export interface ReplaySendResponse {
  exchange_id: number;
  target: string;
  request: { method: string; url: string; headers: Record<string, string[]>; body: string };
  recorded: { status: number; headers: Record<string, string[]>; size: number; body?: string; body_base64?: string };
  live: { status: number; headers: Record<string, string[]>; size: number; duration_ms: number; body?: string; body_base64?: string };
  findings: DiffFinding[];
  side_by_side?: { a: unknown; b: unknown; a_json: boolean; b_json: boolean };
}

export interface ShadowSummary {
  requests_forwarded: number;
  mirrored: number;
  compared: number;
  skipped_unsafe: number;
  skipped_sampled: number;
  dropped: number;
  mirror_errors: number;
  mismatches: number;
  active_findings: number;
  noise_masked: number;
  breaking_findings: number;
  mirror_writes: boolean;
}

export interface ShadowFinding {
  id: string;
  time: number;
  method: string;
  path: string;
  template: string;
  category: string;
  field_path: string;
  message: string;
  a?: unknown;
  b?: unknown;
  breaking: boolean;
  noise_classified: boolean;
  status_a: number;
  status_b: number;
}

export interface ShadowEndpointStat {
  method: string;
  template: string;
  mirrored: number;
  mismatches: number;
  errors: number;
  avg_latency_a_ms: number;
  avg_latency_b_ms: number;
  avg_delta_ms: number;
  last_status_a: number;
  last_status_b: number;
}

export interface ShadowRecord {
  id: number;
  time: number;
  method: string;
  path: string;
  template: string;
  status_a: number;
  status_b: number;
  latency_a_ms: number;
  latency_b_ms: number;
  latency_delta_ms: number;
  bytes_a: number;
  bytes_b: number;
  findings: number;
  noise_masked: number;
  error?: string;
  skipped?: string;
}

export interface ShadowSnapshot {
  generated_at: string;
  started_at: string;
  primary_url: string;
  candidate_url: string;
  summary: ShadowSummary;
  endpoints?: ShadowEndpointStat[];
  findings?: ShadowFinding[];
  recent?: ShadowRecord[];
  max_inflight: number;
  max_queue: number;
  drop_policy: string;
}

export interface ShadowStatus {
  running: boolean;
  url?: string;
  listen?: string;
  primary_url?: string;
  candidate_url?: string;
  mirror_writes?: boolean;
  sample_rate?: number;
  max_inflight?: number;
  max_queue?: number;
  drop_policy?: string;
  started_at?: number;
  error?: string;
  snapshot?: ShadowSnapshot;
}
