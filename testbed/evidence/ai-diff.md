# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_ab31d3fd652c148a)
- **Target A (baseline)**: `http://127.0.0.1:19108`
- **Target B (candidate)**: `http://127.0.0.1:19109`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-31T04:54:47Z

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
| `[LATENCY ↑]` | latency | `latency:p95:POST /v1/chat/completions` | `27.9` | `84.28` | P95 latency increased by +56.4ms (A 27.9ms → B 84.3ms, p=0.0000, n=40/40) |
| `[TTFT ↑]` | latency | `ttft:p95:POST /v1/chat/completions` | `7.16` | `67.52` | P95 TTFT increased by +60.4ms (A 7.2ms → B 67.5ms, p=0.0000, n=40/40) |
| `[VALUE CHANGE]` | #1 `POST /v1/chat/completions` | `$.content` | `"你好，世界！WireTwin 流式网关工作正常。"` | `"你好，世界！WireTwin 流式网关已降级。"` | recombined SSE logical text differs |
| `[VALUE CHANGE]` | #3 `POST /v1/chat/completions` | `$.content` | `"中文多字节边界测试成功。"` | `"中文多字节��测试成功。"` | recombined SSE logical text differs |
| `[UTF-8 CORRUPTION]` | #3 `POST /v1/chat/completions` | `stream:utf8` | `"valid UTF-8"` | `"invalid UTF-8 byte sequence"` | invalid UTF-8 bytes at SSE chunk boundary (B) |
| `[SCHEMA BREAK]` | #4 `POST /v1/chat/completions` | `stream:done` | `true` | `false` | SSE terminator `data: [DONE]` missing in B |

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-7740cca7-45b2-4513-b963-531085f6cf7d"` | `"chatcmpl-b9490bf6-cddb-4ec1-8fde-c1d55a553c11"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"8446c897-d759-488e-af66-c36c459736fb\""]` | `["\"1bb0f75f-5b63-4576-9573-3602b7253d52\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["b09b1868-086e-46f3-ab69-e7f12350dac9"]` | `["fb3f9eb7-0d61-4735-88c4-65f47de6c1fe"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.30"]` | `["0.50"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["111c4ea2-f897-41b4-a88f-4d55096e8f89"]` | `["b22b9905-877e-4d64-8e9c-0a81c8859bba"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-c81932d9-6607-4381-81de-33ccb0855e5f"` | `"chatcmpl-97ba0688-2f09-4d5b-b924-57426a3f009f"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"7e970d0b-2588-4b51-9841-045916b6f60f\""]` | `["\"1648c17d-54e7-4899-8eae-e9d20b8540c7\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["a2754c96-4b7c-4d90-9828-0da7558581a1"]` | `["49416713-d6e1-4b95-8bce-a3027644de21"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.60"]` | `["0.30"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["7c2d3dea-43ca-4f69-9dfa-420654fbed2c"]` | `["6992f5b5-e09e-4fb4-9646-51b74cdc23ea"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-dcff551e-5010-4f08-b183-d3066eb178db"` | `"chatcmpl-9813eae5-1e3d-4f4d-89bb-b953d1b4164b"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"88583350-a7c3-4a92-99b5-45e944d9621b\""]` | `["\"07862e69-e8d2-472c-9570-9576dc6d673f\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["edb78381-3849-4451-8455-8602ab21f299"]` | `["eae54e98-537b-46c1-8961-575ccfa9fc21"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.50"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["56f7b713-0416-4cbc-bf86-30aad7770497"]` | `["5536d0ed-b280-42ff-84aa-38f0c53cafb2"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-92840425-7cda-44b7-b471-32533d420343"` | `"chatcmpl-d4416f80-3f73-45d6-976a-e1108d415ce4"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"d5e946ca-13bd-4f6b-83d3-7a209998ca96\""]` | `["\"04de7719-a75b-453d-8846-a5929db9a9af\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["b69989cd-56bf-4aea-a807-76c86f2f2259"]` | `["0e0a3067-e160-4181-88ad-5348ec6849e5"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.60"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["5adcc351-2d09-4034-8dbd-eabb895dbe52"]` | `["46a893bb-70d3-4546-acd1-6c848b3a23c9"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 26.75 → 80.61 | 27.90 → 84.28 | +56.38 | 0.0 | 0.00000 | **yes** |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.60 → 66.97 | 7.16 → 67.52 | +60.36 | 0.0 | 0.00000 | **yes** |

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
