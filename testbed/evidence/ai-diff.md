# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_e9d715f19e811e23)
- **Target A (baseline)**: `http://127.0.0.1:19108`
- **Target B (candidate)**: `http://127.0.0.1:19109`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T11:27:42Z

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
| `[LATENCY ↑]` | latency | `latency:p95:POST /v1/chat/completions` | `28.15` | `84.24` | P95 latency increased by +56.1ms (A 28.1ms → B 84.2ms, p=0.0000, n=40/40) |
| `[TTFT ↑]` | latency | `ttft:p95:POST /v1/chat/completions` | `7.15` | `67.59` | P95 TTFT increased by +60.4ms (A 7.2ms → B 67.6ms, p=0.0000, n=40/40) |
| `[VALUE CHANGE]` | #1 `POST /v1/chat/completions` | `$.content` | `"你好，世界！WireTwin 流式网关工作正常。"` | `"你好，世界！WireTwin 流式网关已降级。"` | recombined SSE logical text differs |
| `[VALUE CHANGE]` | #3 `POST /v1/chat/completions` | `$.content` | `"中文多字节边界测试成功。"` | `"中文多字节��测试成功。"` | recombined SSE logical text differs |
| `[UTF-8 CORRUPTION]` | #3 `POST /v1/chat/completions` | `stream:utf8` | `"valid UTF-8"` | `"invalid UTF-8 byte sequence"` | invalid UTF-8 bytes at SSE chunk boundary (B) |
| `[SCHEMA BREAK]` | #4 `POST /v1/chat/completions` | `stream:done` | `true` | `false` | SSE terminator `data: [DONE]` missing in B |

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-6b270b6e-c2de-40c4-b569-860b5cae5752"` | `"chatcmpl-45b89569-7b54-4f85-9224-0d3843b84d7c"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"fa1f0638-c477-4d5a-b0c8-12cff955c46b\""]` | `["\"cef01836-ef42-4c8a-a4de-71c6b51302ff\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["41d3ade4-4f78-4171-880b-f8964f6976b4"]` | `["09109f28-06a3-410f-8fbd-aa14e8f75786"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.60"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["ad19839a-d211-4cfd-bf6d-ccb6e796f52b"]` | `["f74507a4-4486-41d3-825e-5417a82144f6"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-0808115c-2ad2-4899-9bec-bd0b1a4cc23d"` | `"chatcmpl-831b53a5-100a-4805-b368-fe68140b5030"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"d1827048-1cd5-4b4e-be73-304ececbbf1e\""]` | `["\"e908e392-05d9-4093-866d-cf68cc586696\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["7635c60b-12ae-4460-9460-5a895317d0fe"]` | `["78b1c1a5-87cd-48ff-b862-f89a5a637926"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.30"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["fa9f02e9-d547-4708-9b6c-bbd56477b931"]` | `["e8c61dbc-2b93-4013-b360-50f5d7c51f66"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-2ac5c414-6548-4a7f-98d0-8505f93c348b"` | `"chatcmpl-26f4668f-c77e-4e68-a72f-dadca25559bb"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"38cc75e1-691d-455e-8529-355ab8cc7adc\""]` | `["\"b145548d-ebcc-4655-ad13-fa179d5639d2\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["c8b2843d-f355-4395-acbf-90171868a61e"]` | `["be832508-9fcf-450a-a214-dc78208689a6"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.60"]` | `["0.20"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["72c36b85-80b5-4ee2-a7cb-dab0ff5e4923"]` | `["7f1c82be-a661-4f4d-a896-857dc2ef7fa0"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-156cd80e-5189-48c0-aa4d-efff8cb7421a"` | `"chatcmpl-5ea02c14-e826-4cd4-a2dc-69ca605570e2"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"783a402a-c176-4c41-9d62-0dae6de6062a\""]` | `["\"c93b4132-8271-47f8-83d6-ccd36ad4a65e\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["37d61d3c-3dda-43c5-b4cb-339a439e800f"]` | `["5b8ed0c6-ab4f-43b3-b8ad-a0d449459549"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.40"]` | `["0.60"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["775e86bd-23e5-49ce-ac00-e56d5112468a"]` | `["da7b3bcf-5959-4251-a9a5-fa53f58e826e"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 26.93 → 81.04 | 28.14 → 84.24 | +56.09 | 0.0 | 0.00000 | **yes** |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.75 → 66.97 | 7.15 → 67.59 | +60.43 | 0.0 | 0.00000 | **yes** |

## Classified Noise Fields

- `$.sse[*].created` — volatile key name (regex/keyword, confidence 0.95, samples=280, distinct=6)
- `$.sse[*].id` — uuid pattern (regex/keyword, confidence 0.95, samples=280, distinct=40)

Dynamic headers: `date`, `etag`, `x-request-id`, `x-runtime`, `x-trace-id`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
