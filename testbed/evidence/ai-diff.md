# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_c525a5afed2f65d8)
- **Target A (baseline)**: `http://127.0.0.1:19108`
- **Target B (candidate)**: `http://127.0.0.1:19109`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T14:35:11Z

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
| `[LATENCY ↑]` | latency | `latency:p95:POST /v1/chat/completions` | `28.42` | `84.85` | P95 latency increased by +56.4ms (A 28.4ms → B 84.9ms, p=0.0000, n=40/40) |
| `[TTFT ↑]` | latency | `ttft:p95:POST /v1/chat/completions` | `7.18` | `67.6` | P95 TTFT increased by +60.4ms (A 7.2ms → B 67.6ms, p=0.0000, n=40/40) |
| `[VALUE CHANGE]` | #1 `POST /v1/chat/completions` | `$.content` | `"你好，世界！WireTwin 流式网关工作正常。"` | `"你好，世界！WireTwin 流式网关已降级。"` | recombined SSE logical text differs |
| `[VALUE CHANGE]` | #3 `POST /v1/chat/completions` | `$.content` | `"中文多字节边界测试成功。"` | `"中文多字节��测试成功。"` | recombined SSE logical text differs |
| `[UTF-8 CORRUPTION]` | #3 `POST /v1/chat/completions` | `stream:utf8` | `"valid UTF-8"` | `"invalid UTF-8 byte sequence"` | invalid UTF-8 bytes at SSE chunk boundary (B) |
| `[SCHEMA BREAK]` | #4 `POST /v1/chat/completions` | `stream:done` | `true` | `false` | SSE terminator `data: [DONE]` missing in B |

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-3736ceff-3d37-4979-8bbe-ebf99f58b421"` | `"chatcmpl-11d74679-8d77-456c-aac5-577e48b939cb"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"0ffebf6e-af1b-4cce-9682-aacf1bb071ce\""]` | `["\"64727c41-a19a-43cf-9921-20a044490791\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["4c003f85-671e-43ad-ae48-f2279ff98e6d"]` | `["7c6d5670-3599-4618-aff1-62712156b708"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.30"]` | `["0.60"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["c802e8ae-fbc1-4f1b-bc0b-5220147e651a"]` | `["b6d0fa1b-9b3e-4a3b-8a76-554ac1cc4253"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-b685aebb-e91e-4e3d-abc0-77cc3ccc55d1"` | `"chatcmpl-b38a3910-fba2-4736-8caf-70fa910ed7cd"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"6868517e-41a5-4d11-b3f1-5207b09c90e9\""]` | `["\"686a39f3-3bde-4444-9cf6-0eb3b179e550\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["6506e1fe-f508-47bf-b2de-8ae04b67f7b7"]` | `["aa17c0d0-896c-4d1f-8023-162f2474d725"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.30"]` | `["0.40"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["d96ee3d8-5cc8-4035-8bab-de049c8d5745"]` | `["f6810896-c988-4c97-93ce-d8eb0bfdb701"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-5788df73-b040-4527-adab-bbb5078c2ae0"` | `"chatcmpl-b0728fa0-f09d-42ac-8617-ab3386f81e91"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"dec6cb05-3d16-4234-b792-d3925fcb5bd2\""]` | `["\"e595b3f7-86ab-4fb4-8e1d-6e4c5557f22d\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["bbdf9af2-6eba-4925-b917-29cf9903d316"]` | `["45183cc2-2bee-4635-9300-7957a7273b24"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.60"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["9a669d47-2aa8-43a5-a4c8-482745ff0b00"]` | `["7816ef96-88e6-4c11-95f3-05c978893862"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-02cdf1f8-023a-408d-8ae7-21998916e206"` | `"chatcmpl-27ceb702-5350-4d12-8e6d-2c064c45416d"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"a9a745a1-721e-48b9-90fc-12797d588db5\""]` | `["\"b09f7557-7136-44bb-a529-b05dced9c9bf\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["31618f0d-a5c9-4e98-9fd1-5af74cbf2830"]` | `["b6ba98fb-05e1-4486-8236-ec9de9543bfd"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.60"]` | `["0.50"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["74eda6f0-5c81-4f18-8943-c5f6bb4793dd"]` | `["5dff8471-2b83-4aea-87b7-8903cc46578a"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 27.64 → 81.45 | 28.42 → 84.85 | +56.43 | 0.0 | 0.00000 | **yes** |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.76 → 67.03 | 7.18 → 67.61 | +60.42 | 0.0 | 0.00000 | **yes** |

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
