# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_c4d5e0447d658633)
- **Target A (baseline)**: `http://127.0.0.1:19116`
- **Target B (candidate)**: `http://127.0.0.1:19117`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-31T02:18:47Z

## Regression Summary

| Metric | Value |
| :--- | ---: |
| Regression health score | **100 / 100** |
| Active regressions | **0** |
| Breaking changes | 0 |
| Type drifts | 0 |
| Schema breaks | 0 |
| Value changes | 0 |
| Status changes | 0 |
| Latency regressions | 0 |
| TTFT regressions | 0 |
| Tool call schema drifts | 0 |
| Finish reason changes | 0 |
| Token inflations | 0 |
| Noise-classified differences masked | 19 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-e824ff35-d9e6-4d47-82f0-6976bb6bc342"` | `"chatcmpl-7a7d93d6-9d89-491b-a646-933a261b3b22"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"8d18db2f-6811-4613-8a96-4ef06bf92ab4\""]` | `["\"8f323f64-890a-4203-93a6-66909e100c1b\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["45f8d76b-b282-4b72-80c9-328920865b5a"]` | `["0c1babbd-f26e-44be-9d52-dd57f4689905"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.40"]` | `["0.50"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["b405d4e8-1cee-474e-aa50-278f52559e9c"]` | `["9ab1aea6-d558-4441-a4f0-31caccb6a3a8"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-1b3da429-6338-4ef1-a8f2-d5e26207d855"` | `"chatcmpl-e82d1a33-f85a-4e38-9e41-635bc7d0d990"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"29be7d00-a28e-4ad2-a206-4bf8edc23f15\""]` | `["\"56b5ba75-f94a-42e9-91a1-f3a97e9eedef\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["d6d70b4c-3d61-428e-a156-bbc14db9d151"]` | `["bb541f6b-f65b-40fb-83c3-c2d02ceefff3"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["14d09642-9c41-4460-9d8c-07ea82c6c7be"]` | `["4f5999e2-0d22-49f2-a8eb-36eafdf97f25"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-9f9362a9-4164-462f-a829-9e09314669b7"` | `"chatcmpl-2e41919f-d890-421d-be2c-79ce8ab9c39a"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"bc1c96fb-df59-47b5-ae07-ae2b6549e1c9\""]` | `["\"f12ee139-4b3a-4f48-b7c2-cdfd00d23890\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["12fee852-7a62-4166-a9a7-c6fabe939585"]` | `["0f120062-7d76-480b-a007-ded1513da485"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.40"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["f6b85a37-6723-4c2c-80f4-dcab8dd5d863"]` | `["6fda0d2f-97a4-466c-9853-11ec8a715d11"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-a0b1bfaf-0e70-473a-a95b-32426515f477"` | `"chatcmpl-a0bdada0-9882-4768-89dd-2d105de98a32"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"15492c20-3df0-48f2-8591-33dbb05f8aba\""]` | `["\"f2195e5b-eaf1-491e-af80-2f7a381ffeda\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["3fcf4ac2-9271-45f2-961a-1dce0338361a"]` | `["34165c5c-33df-40ce-9c40-88ca6f84a243"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.50"]` | `["0.20"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["e0cf2e81-a8c7-4f22-ba09-622d3b9ec1c1"]` | `["98ac2317-2b69-4df5-9872-73c2f3584f8f"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 26.24 → 26.69 | 27.76 → 27.54 | -0.22 | 739.0 | 0.56046 | no |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.59 → 6.71 | 7.09 → 7.19 | +0.10 | 633.0 | 0.10912 | no |

## Classified Noise Fields

- `$.sse[*].created` — volatile key name (regex/keyword, confidence 0.95, samples=280, distinct=3)
- `$.sse[*].id` — uuid pattern (regex/keyword, confidence 0.95, samples=280, distinct=40)

Dynamic headers: `date`, `etag`, `x-request-id`, `x-runtime`, `x-trace-id`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
