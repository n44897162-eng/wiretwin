# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_80885817983e39af)
- **Target A (baseline)**: `http://127.0.0.1:19108`
- **Target B (candidate)**: `http://127.0.0.1:19109`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T13:02:22Z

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
| Tool call schema drifts | 0 |
| Finish reason changes | 0 |
| Token inflations | 0 |
| Noise-classified differences masked | 20 |
| CI exit code | `1` |

## Active Regressions

| Badge | Exchange | Field / Scope | A | B | Detail |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `[LATENCY ↑]` | latency | `latency:p95:POST /v1/chat/completions` | `28.27` | `84.91` | P95 latency increased by +56.6ms (A 28.3ms → B 84.9ms, p=0.0000, n=40/40) |
| `[TTFT ↑]` | latency | `ttft:p95:POST /v1/chat/completions` | `7.32` | `67.63` | P95 TTFT increased by +60.3ms (A 7.3ms → B 67.6ms, p=0.0000, n=40/40) |
| `[VALUE CHANGE]` | #1 `POST /v1/chat/completions` | `$.content` | `"你好，世界！WireTwin 流式网关工作正常。"` | `"你好，世界！WireTwin 流式网关已降级。"` | recombined SSE logical text differs |
| `[VALUE CHANGE]` | #3 `POST /v1/chat/completions` | `$.content` | `"中文多字节边界测试成功。"` | `"中文多字节��测试成功。"` | recombined SSE logical text differs |
| `[UTF-8 CORRUPTION]` | #3 `POST /v1/chat/completions` | `stream:utf8` | `"valid UTF-8"` | `"invalid UTF-8 byte sequence"` | invalid UTF-8 bytes at SSE chunk boundary (B) |
| `[SCHEMA BREAK]` | #4 `POST /v1/chat/completions` | `stream:done` | `true` | `false` | SSE terminator `data: [DONE]` missing in B |

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-f5637051-b13c-4c6a-8f1a-827ad27b3b45"` | `"chatcmpl-50e03ffe-f0a2-4244-84d1-ba6b24f9dc21"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"29c90224-e6a1-4469-acbb-da7e1662b97c\""]` | `["\"48c1a50c-4753-45b4-9939-57dd641f8e57\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["661ff372-d913-4069-a375-06a4fa53ffa4"]` | `["c8b35697-d6a8-4708-a6eb-257275ab2bf2"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.40"]` | `["0.60"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["923d7242-9804-48e0-9684-3f7a995decb2"]` | `["952d2fff-caf3-4984-9c05-08dd211a6308"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-fa15702c-5b64-4556-8f1e-9581d173911f"` | `"chatcmpl-b1d728db-7f23-48f0-b76e-c3a4390b800e"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"3e6eb0e1-8609-429c-b154-b809beddbb33\""]` | `["\"f274a3c8-2843-4d1f-8d1f-0a0051ed7d05\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["7fa75f9e-2950-49b7-9cc0-d36be86b8d2c"]` | `["a2a20e48-104b-4e00-bbba-d58caf10118f"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.40"]` | `["0.50"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["defc46df-d79b-4124-9947-fab5a69316eb"]` | `["aab0a276-3cf1-4a46-bc43-283429e2e3c3"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-5ebf166c-0158-42bf-8175-1197d1763ad7"` | `"chatcmpl-69204748-853f-419c-9ad1-737ba8098de9"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"048c5d27-9930-413e-95ca-535a21dc9ffd\""]` | `["\"c5d87a46-cbdb-4d25-93c4-8531957ca22c\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["ceee0773-9a47-418c-b910-f9aacac00a98"]` | `["278da15d-a775-4eb5-b581-7e9871eb163f"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.40"]` | `["0.60"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["098e9316-6772-40d5-95fb-d000de8913c1"]` | `["9145c38d-8fa5-4434-b78c-e80eec0d20d1"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-f834a150-5118-43bf-aaaa-0fb3ccb10c71"` | `"chatcmpl-87f461e7-c8f7-4e18-a1ad-7d46983451a6"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"838b8290-1925-4f0e-a21e-83b650e0b4ca\""]` | `["\"f55b297e-fd0d-4f9a-9b4b-8de125f9a75d\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["590e21b2-e44e-4b54-bee1-dda6b6300818"]` | `["35ef549a-fe34-403c-ab36-17105a5fdd7b"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.50"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["a792e570-152b-4008-8cbb-78e729837d3b"]` | `["c8fda5e9-09c9-4e5f-b9d0-0efc15736391"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 26.62 → 80.92 | 28.27 → 84.91 | +56.63 | 0.0 | 0.00000 | **yes** |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.71 → 66.97 | 7.32 → 67.63 | +60.31 | 0.0 | 0.00000 | **yes** |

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
