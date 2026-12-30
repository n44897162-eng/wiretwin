# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_be11adb3555ecb15)
- **Target A (baseline)**: `http://127.0.0.1:19116`
- **Target B (candidate)**: `http://127.0.0.1:19117`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T12:55:35Z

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
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-9fd339d0-e427-4d09-878d-eecef8c580f8"` | `"chatcmpl-603d0d74-b60f-4685-a13a-d3b20ec62bc9"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"5cb5e3a5-1536-4c12-b4c0-b9d6e8295a26\""]` | `["\"350a424c-5ac3-4288-9b8b-936b678021e5\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["c6dca768-5bb0-4f74-a75b-5f89140a91a3"]` | `["01f4f959-e4b5-4bb7-b8ac-4d4932d131fb"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.30"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["172de15a-2161-4bdf-999d-fd6d24e4a409"]` | `["0a9e1d6f-d0e9-4583-8b4c-2c010c9f4a9e"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-d9db3470-bda5-4198-9243-4862c45dd708"` | `"chatcmpl-216904fc-e34f-4a84-97db-1998c21ff4da"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"b993113c-344c-4ffd-b28b-85e88c3d404a\""]` | `["\"fcd59172-960c-4c82-99e8-cdedbda60082\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["fd6381ba-f9ed-41ea-931f-7cdf6eb9d045"]` | `["9656cef6-09f2-4189-bc1b-78762432b968"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.50"]` | `["0.60"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["3104406b-0d90-4d16-b1e2-ada50a46fa2b"]` | `["861c8932-40b4-4e46-9a0f-102a9d7bb49d"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-a7e10608-0366-4955-aef5-cbf5bebdc6ef"` | `"chatcmpl-15f1ca04-cec5-40f5-93cd-5d74139f6772"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"b338f7e5-05a1-47f0-89e4-8fa138b7e3e7\""]` | `["\"d9f4c3ac-cf72-4685-aea4-5ba8d65ef20f\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["c7449a3a-024f-49ec-a8d5-17ded8df2f27"]` | `["9ed69669-fda4-4347-990e-918689bba039"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.50"]` | `["0.30"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["aa112049-7901-4acc-8baf-ba8791c0c8a8"]` | `["a13df9af-613e-4bf6-827e-e31942e4cfaa"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-3c0a6370-4b5f-461f-8597-af5b0563f095"` | `"chatcmpl-cf99442b-1e31-4ace-a5d2-a4cd221ca384"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"565d4d11-bd0e-4fe7-b2f0-5eab8e8212b5\""]` | `["\"2b6dede8-ac0e-4696-97a8-903b532d0e43\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["e116ba94-9558-480a-8bee-8b8b14b82521"]` | `["89286879-5d78-4a40-93c4-0cfaf0c90edc"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.50"]` | `["0.40"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["cbbcefc5-5f72-4b5d-880f-2df9fab54a72"]` | `["35e3e63e-17d5-4d05-82c3-ceaa6ce72797"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 26.74 → 26.78 | 27.85 → 27.94 | +0.09 | 795.0 | 0.96546 | no |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.69 → 6.67 | 7.21 → 7.24 | +0.04 | 784.0 | 0.88144 | no |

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
