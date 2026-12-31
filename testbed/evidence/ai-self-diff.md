# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_ab31d3fd652c148a)
- **Target A (baseline)**: `http://127.0.0.1:19116`
- **Target B (candidate)**: `http://127.0.0.1:19117`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-31T04:54:52Z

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
| Noise-classified differences masked | 20 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-0ae999dc-4fb2-4b4c-89f8-efc46eb1011d"` | `"chatcmpl-5a9211c2-38a2-4d2d-a24d-3bf1b4a5e7f5"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"5108f9fa-8e2c-455e-98e8-11225d11306b\""]` | `["\"115c3e70-6bf4-49d7-996d-1f7d07cf2b8d\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["016a94a3-fc65-4498-9bdf-18caa6d7df31"]` | `["676ec486-3ecc-4965-b3bd-b2574846d414"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.30"]` | `["0.60"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["887395ed-a3e7-4045-adcf-f6d270a2360e"]` | `["3288abc4-bc9a-466c-b03a-9c43f8cef212"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-587eb1d3-79be-4473-87b4-2ac762a66c2a"` | `"chatcmpl-8dcd5185-abf6-4f4b-9c02-68d0564523f8"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"ab339442-356a-47a9-8f09-0bb0a17ebfd6\""]` | `["\"07068a5b-9ee6-40ff-bad3-36f0e0cf8541\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["ce570365-c37a-46b6-a371-989baf607ecd"]` | `["be7e0977-fee8-48ed-8e1d-fef19c241c8e"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.60"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["40fcde58-dd47-4ae6-8e95-3ccb74db75cb"]` | `["22709cd6-8998-4194-b83f-36d7f2bb11be"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-b483cb24-bcaf-418d-8f19-cfa59c9f195f"` | `"chatcmpl-0b6978e0-3ff8-4814-8f78-73eba8786baf"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"637febc4-c80f-4fcf-9902-4affe211d06f\""]` | `["\"414ed33e-573c-490e-93ee-3c920916ab8f\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["3176f5f6-66bc-4ca5-af79-597192d39ff5"]` | `["b4373cc6-03b5-4e35-8bb2-d6a0a75ffbc3"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.30"]` | `["0.50"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["761e8657-e2d1-4eb8-829e-221fc4edbe01"]` | `["77b205e2-e863-4490-89df-6f9ef4c86408"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-a9dadda1-08ab-4535-a5ad-433cc15a8ddf"` | `"chatcmpl-e29d6ffd-ff44-4d6b-b194-731f028f0a64"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"a6bc387f-9417-4171-9a70-9c90f586f6ec\""]` | `["\"88b589f0-e021-42ea-857a-4dfd3ade87ce\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["582de755-f76a-4a7a-8566-0c2ff58c5343"]` | `["2c600b68-34f6-40a7-8f42-ed74a67ee6fb"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.60"]` | `["0.50"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["3963a871-e0b2-4331-bb01-c26223f6b3f1"]` | `["708f9c6b-8703-47ea-b98e-2d18ca65b8c6"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 26.84 → 26.76 | 28.18 → 28.05 | -0.13 | 778.0 | 0.83610 | no |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.70 → 6.72 | 7.08 → 7.10 | +0.02 | 719.0 | 0.43857 | no |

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
