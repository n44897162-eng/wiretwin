# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_2d8d18da0d778cfc)
- **Target A (baseline)**: `http://127.0.0.1:19108`
- **Target B (candidate)**: `http://127.0.0.1:19109`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2027-01-01T04:19:27Z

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
| Noise-classified differences masked | 19 |
| CI exit code | `1` |

## Active Regressions

| Badge | Exchange | Field / Scope | A | B | Detail |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `[LATENCY ↑]` | latency | `latency:p95:POST /v1/chat/completions` | `28.18` | `84.86` | P95 latency increased by +56.7ms (A 28.2ms → B 84.9ms, p=0.0000, n=40/40) |
| `[TTFT ↑]` | latency | `ttft:p95:POST /v1/chat/completions` | `6.74` | `67.47` | P95 TTFT increased by +60.7ms (A 6.7ms → B 67.5ms, p=0.0000, n=40/40) |
| `[VALUE CHANGE]` | #1 `POST /v1/chat/completions` | `$.content` | `"你好，世界！WireTwin 流式网关工作正常。"` | `"你好，世界！WireTwin 流式网关已降级。"` | recombined SSE logical text differs |
| `[VALUE CHANGE]` | #3 `POST /v1/chat/completions` | `$.content` | `"中文多字节边界测试成功。"` | `"中文多字节��测试成功。"` | recombined SSE logical text differs |
| `[UTF-8 CORRUPTION]` | #3 `POST /v1/chat/completions` | `stream:utf8` | `"valid UTF-8"` | `"invalid UTF-8 byte sequence"` | invalid UTF-8 bytes at SSE chunk boundary (B) |
| `[SCHEMA BREAK]` | #4 `POST /v1/chat/completions` | `stream:done` | `true` | `false` | SSE terminator `data: [DONE]` missing in B |

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-f13a0deb-b5de-4a72-9df8-67583fe949c1"` | `"chatcmpl-64741afd-e9e4-4c7c-a6ee-98ec31bcd68a"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"85f8c675-c8d7-491e-93fb-02d1e19492ce\""]` | `["\"6626b9e6-a2e7-457d-9a57-cb6f9797bc80\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["80f02fcb-cea3-4aaf-98a2-dfdd4f73267f"]` | `["4206e9e4-7fe1-48d6-b254-7dd26ce44b11"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.60"]` | `["0.20"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["3a054578-1cae-4047-8c58-f65357481346"]` | `["ecd12ec4-0077-43cd-9940-3c79d81664c6"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-9ab56066-0799-432c-b76e-4ac279a4a9f1"` | `"chatcmpl-a96cce63-9050-4bf0-92f5-c23cb1f66767"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"5251ae0a-11f1-435c-8a8a-dfc0dabb5322\""]` | `["\"41c4b22d-8ede-45e7-9969-c6c63c66972c\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["173f74ee-eeff-4667-a4f0-8801b1d6fe08"]` | `["ce8369d3-99ef-4c73-a792-9d0bdd1d85c8"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.30"]` | `["0.20"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["0678c6d7-e5e2-4d87-a8ee-c91eb87aa644"]` | `["0b9068ec-509b-4364-84f3-7bc112fdf9f3"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-3b24df43-848a-49a7-b69a-3636087bf698"` | `"chatcmpl-04c62c2c-07bd-4639-8a55-ed1fed8d8dfc"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"565f4cec-96fc-4ef3-b197-cb90a338e663\""]` | `["\"94eaa28f-d08c-464e-bad1-47fb0926081b\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["a10cfce8-e3c1-43da-ab25-8516c0624de3"]` | `["06166900-0af5-49a6-82e3-c26216ae5e71"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["7c412ba6-32ea-4299-8050-6d819cf7f950"]` | `["f17b5b12-b347-4ef4-9af6-f54293f8dd1b"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-503c1159-14a4-4030-ba27-c7a17e7969c9"` | `"chatcmpl-d13e3873-5f0a-4ce6-9912-3d455da9bdda"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"b64bfe9c-e096-4761-95b1-dc37c00b09e3\""]` | `["\"84a6d278-857a-44ee-bf4d-f98749d27c15\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["bb9e0bb6-0b60-4ca1-8e8c-c6905b2518c3"]` | `["e9ce990e-a3f8-4895-a11a-5d9d6b013a67"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.40"]` | `["0.30"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["38eb078b-7043-4f7d-b3a0-1d8761db4713"]` | `["11cf43aa-57ef-4c31-80f2-87b78ac70cf7"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 27.53 → 81.22 | 28.18 → 84.86 | +56.68 | 0.0 | 0.00000 | **yes** |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.60 → 66.94 | 6.75 → 67.47 | +60.72 | 0.0 | 0.00000 | **yes** |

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
