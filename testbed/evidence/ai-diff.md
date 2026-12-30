# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_476ae74031d7c191)
- **Target A (baseline)**: `http://127.0.0.1:19108`
- **Target B (candidate)**: `http://127.0.0.1:19109`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T13:32:58Z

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
| `[LATENCY ↑]` | latency | `latency:p95:POST /v1/chat/completions` | `28.18` | `84.42` | P95 latency increased by +56.2ms (A 28.2ms → B 84.4ms, p=0.0000, n=40/40) |
| `[TTFT ↑]` | latency | `ttft:p95:POST /v1/chat/completions` | `7.35` | `67.57` | P95 TTFT increased by +60.2ms (A 7.3ms → B 67.6ms, p=0.0000, n=40/40) |
| `[VALUE CHANGE]` | #1 `POST /v1/chat/completions` | `$.content` | `"你好，世界！WireTwin 流式网关工作正常。"` | `"你好，世界！WireTwin 流式网关已降级。"` | recombined SSE logical text differs |
| `[VALUE CHANGE]` | #3 `POST /v1/chat/completions` | `$.content` | `"中文多字节边界测试成功。"` | `"中文多字节��测试成功。"` | recombined SSE logical text differs |
| `[UTF-8 CORRUPTION]` | #3 `POST /v1/chat/completions` | `stream:utf8` | `"valid UTF-8"` | `"invalid UTF-8 byte sequence"` | invalid UTF-8 bytes at SSE chunk boundary (B) |
| `[SCHEMA BREAK]` | #4 `POST /v1/chat/completions` | `stream:done` | `true` | `false` | SSE terminator `data: [DONE]` missing in B |

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-b8d6a2f3-19c6-46f3-9b06-851bf9e05fd7"` | `"chatcmpl-a45cd6a0-5bd6-4232-a389-a95f34bf9f18"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"bc822624-062c-4001-8c80-6def6e403b8b\""]` | `["\"44f89bba-6d40-4e92-a92e-733edd8fa601\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["97e812f3-852c-40a8-b7b0-6a557fba98f6"]` | `["0be245df-e3e0-47de-a6f1-aa3b14e88551"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["980bfe1b-6ac0-4a63-b648-79169272b809"]` | `["add7422f-8d7e-4caa-9f4e-692744d90c7b"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-89827821-1f5b-457d-8007-d14063856f5d"` | `"chatcmpl-adb9ec47-356f-4232-b0ea-a8a90a57b71b"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"7e3da92e-4f24-423e-8a50-5da3c596a8cd\""]` | `["\"6ade82aa-dab8-482b-a81c-e579fe5d2761\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["18214d00-c722-4011-b7ea-ea74d9adb92b"]` | `["edaab422-c3ca-45c9-bc1f-5107f6a0b360"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.60"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["6c327201-e7c8-4d5e-8563-bf4d8df3d513"]` | `["0a114b57-ba90-4e9c-984d-8265dedc6228"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-77728230-bd02-4dae-af9d-eaf2ca9fc931"` | `"chatcmpl-f667867d-4c74-4a5e-8318-dbd456e9d945"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"699a4c7e-8d4c-4d32-ac97-b863f60c45ac\""]` | `["\"068fd8ac-73a1-46d1-9f4a-5c14366bea69\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["7beb3cf5-e471-49ae-a5e3-ca77488e3f7c"]` | `["2ffa619e-99fb-4f83-8c59-8514e806bdad"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.50"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["46d2bf65-29de-4b06-bec1-6f5fe7323d39"]` | `["69cd923b-3de0-4099-9b7a-a831c707af65"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-8fd4bb2d-cd3a-4c85-aa12-aaa1779c4bf9"` | `"chatcmpl-b96959c4-8890-486c-b20a-e2d1a43fd082"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"ec400f4d-77e3-4884-9e77-ad4688697ada\""]` | `["\"700ad7eb-a9d6-419f-8490-aac50d0082bc\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["5c106c77-4cee-49f6-aa84-7d8e210ffe0c"]` | `["3e2cc805-cea1-4dad-b091-1a1115f1edd1"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.30"]` | `["0.20"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["cc3f342e-fc89-4ed4-8b3c-e36c6db578a0"]` | `["8a950aa5-72fe-499e-affb-d59f210594b3"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 26.87 → 80.88 | 28.18 → 84.42 | +56.24 | 0.0 | 0.00000 | **yes** |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.70 → 66.94 | 7.35 → 67.57 | +60.22 | 0.0 | 0.00000 | **yes** |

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
