# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_219f231828762290)
- **Target A (baseline)**: `http://127.0.0.1:19108`
- **Target B (candidate)**: `http://127.0.0.1:19109`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T08:50:18Z

## Regression Summary

| Metric | Value |
| :--- | ---: |
| Regression health score | **48 / 100** |
| Active regressions | **6** |
| Breaking changes | 4 |
| Type drifts | 0 |
| Schema breaks | 1 |
| Value changes | 2 |
| Status changes | 0 |
| Latency regressions | 1 |
| TTFT regressions | 1 |
| Noise-classified differences masked | 20 |
| CI exit code | `1` |

## Active Regressions

| Badge | Exchange | Field / Scope | A | B | Detail |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `[LATENCY ↑]` | latency | `latency:p95:POST /v1/chat/completions` | `27.7` | `85.13` | P95 latency increased by +57.4ms (A 27.7ms → B 85.1ms, p=0.0000, n=40/40) |
| `[TTFT ↑]` | latency | `ttft:p95:POST /v1/chat/completions` | `7.24` | `67.51` | P95 TTFT increased by +60.3ms (A 7.2ms → B 67.5ms, p=0.0000, n=40/40) |
| `[VALUE CHANGE]` | #1 `POST /v1/chat/completions` | `$.content` | `"你好，世界！WireTwin 流式网关工作正常。"` | `"你好，世界！WireTwin 流式网关已降级。"` | recombined SSE logical text differs |
| `[VALUE CHANGE]` | #3 `POST /v1/chat/completions` | `$.content` | `"中文多字节边界测试成功。"` | `"中文多字节��测试成功。"` | recombined SSE logical text differs |
| `[UTF-8 CORRUPTION]` | #3 `POST /v1/chat/completions` | `stream:utf8` | `"valid UTF-8"` | `"invalid UTF-8 byte sequence"` | invalid UTF-8 bytes at SSE chunk boundary (B) |
| `[SCHEMA BREAK]` | #4 `POST /v1/chat/completions` | `stream:done` | `true` | `false` | SSE terminator `data: [DONE]` missing in B |

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-c35c84ff-0710-46e6-a0e8-22007304096d"` | `"chatcmpl-e60757ce-3daf-49b2-930b-94488c750f1a"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"ee27bad4-cc27-4fac-8c79-de1a48c28134\""]` | `["\"8333f378-488e-4a31-94ba-5ae4098a867a\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["5a95f179-e068-43c2-9e66-37bb6e6914de"]` | `["c892b8dd-fba8-49b3-8138-202c5d090142"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.60"]` | `["0.40"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["36b59267-e246-4809-8005-93d271f33c2e"]` | `["6d228aba-7d7f-4a42-b6f8-b0f1b54c0e42"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-bfc3b120-9b4e-41ee-bab6-2a97c14550ff"` | `"chatcmpl-522affc8-e864-4619-95af-871f5cfc7f80"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"35b05b6b-7902-4ed1-b7ac-00abebe91345\""]` | `["\"796f6d88-18b9-4e29-a7a0-dc860ebd9ddd\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["55ce00e7-2495-495d-805e-99a75699009d"]` | `["0ed69581-4312-4f46-a8bc-3576fb0daddc"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.60"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["d4e7ec56-b6fe-48e6-9368-16a47106800d"]` | `["7f6bade8-741c-4e2c-a0a8-1e28d4ce9734"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-da6d725b-516b-4872-998a-834557440aa1"` | `"chatcmpl-347f77ac-27b2-4086-adf9-39eb1f3eed5d"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"7904e3f3-5e3c-497e-83a2-07594092c107\""]` | `["\"4af7301e-5db6-4ca1-b86a-ebba1b800ba6\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["3973dac3-4955-4436-a76e-367d7dba0a8a"]` | `["3572df30-dc5d-42a9-b097-ed68a43c40e3"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.40"]` | `["0.50"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["dc4f5197-16de-4659-9850-8eb6d8e89cba"]` | `["9cd36be3-d1cf-4fb4-b93e-cc21d2193967"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-c0bb5bb8-29c6-4d5d-9146-549539ee6d42"` | `"chatcmpl-d7a6d87c-137f-48c4-b62e-e851160a031c"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"4ff3d6a8-5058-4dbc-b510-108f8121feb6\""]` | `["\"3c806cf1-80b9-443a-906c-9ca064cdf4b3\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["00d4dcc5-08e6-43a6-856b-6853db825b3a"]` | `["06f2d140-c939-4628-9898-1fa7e7c31838"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.40"]` | `["0.60"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["3f0d0be8-e84b-49af-bafc-dd551ea31a08"]` | `["d69c126d-fa78-46de-aee5-d0fe1206ee9c"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 26.71 → 81.17 | 27.70 → 85.13 | +57.42 | 0.0 | 0.00000 | **yes** |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.70 → 66.91 | 7.25 → 67.51 | +60.26 | 0.0 | 0.00000 | **yes** |

## Classified Noise Fields

- `$.sse[*].created` — volatile key name (regex/keyword, confidence 0.95, samples=280, distinct=5)
- `$.sse[*].id` — uuid pattern (regex/keyword, confidence 0.95, samples=280, distinct=40)

Dynamic headers: `date`, `etag`, `x-request-id`, `x-runtime`, `x-trace-id`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
