# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_be11adb3555ecb15)
- **Target A (baseline)**: `http://127.0.0.1:19108`
- **Target B (candidate)**: `http://127.0.0.1:19109`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T12:55:30Z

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
| `[LATENCY ↑]` | latency | `latency:p95:POST /v1/chat/completions` | `27.73` | `84.53` | P95 latency increased by +56.8ms (A 27.7ms → B 84.5ms, p=0.0000, n=40/40) |
| `[TTFT ↑]` | latency | `ttft:p95:POST /v1/chat/completions` | `7.11` | `67.45` | P95 TTFT increased by +60.3ms (A 7.1ms → B 67.4ms, p=0.0000, n=40/40) |
| `[VALUE CHANGE]` | #1 `POST /v1/chat/completions` | `$.content` | `"你好，世界！WireTwin 流式网关工作正常。"` | `"你好，世界！WireTwin 流式网关已降级。"` | recombined SSE logical text differs |
| `[VALUE CHANGE]` | #3 `POST /v1/chat/completions` | `$.content` | `"中文多字节边界测试成功。"` | `"中文多字节��测试成功。"` | recombined SSE logical text differs |
| `[UTF-8 CORRUPTION]` | #3 `POST /v1/chat/completions` | `stream:utf8` | `"valid UTF-8"` | `"invalid UTF-8 byte sequence"` | invalid UTF-8 bytes at SSE chunk boundary (B) |
| `[SCHEMA BREAK]` | #4 `POST /v1/chat/completions` | `stream:done` | `true` | `false` | SSE terminator `data: [DONE]` missing in B |

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-6ea63452-d2f3-4a3e-850e-9b624ced994b"` | `"chatcmpl-31adfff5-6fac-43cd-81e3-c2a9d5ac26d9"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"5099f116-9e14-43c6-96bc-629b27531e47\""]` | `["\"9768ceab-e0e7-4d82-8647-63eaa94fcd8c\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["bbc72016-290c-483d-b5b4-0e35b03dc872"]` | `["83b47066-e70e-4155-b171-e993acebe9fe"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["4c9ce75d-f337-422f-90a6-f23548a1adec"]` | `["91c15c77-8799-431e-81f8-61d5cf7e46b2"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-8fc86cac-55eb-441b-93a4-50fc7c155a95"` | `"chatcmpl-6c8ecc95-c1f5-4433-93f4-6046bdfdea0e"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"04e340d9-1dda-41b1-9775-510989ba6360\""]` | `["\"c9fc1f2b-9118-4ffd-a854-c522c47ef267\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["b317c252-e637-4edf-a690-02a7106387f2"]` | `["8566c7bc-8183-4ef7-ab41-97ea4a3d0420"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.40"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["f1b79e36-fe31-461a-9ddf-082be4326efa"]` | `["a3dc09eb-e351-4642-9d3b-da307aa64898"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-70962123-f252-4191-89d2-1e4756e3c079"` | `"chatcmpl-4f75a51e-e879-4498-8552-6a61b1025af0"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"ca1786d9-763d-48c4-8375-286c0f90f8de\""]` | `["\"c30af187-f0a9-4873-a57c-11a152fa23ec\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["d483d8a3-090a-4984-8432-acef9a63f700"]` | `["e32bf07a-b408-49d8-b2f2-ea0754201f5d"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.50"]` | `["0.20"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["a2b28877-1e67-4053-ae7e-d1ae4644c9d8"]` | `["c24bc67b-5364-4c95-800a-d164bdddb37c"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-1ca268a8-314b-432d-af90-063353f36e7f"` | `"chatcmpl-0e2445f8-023e-4ec2-bbbd-477d8ff34312"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"92c17965-7099-438a-9a36-3f771903641f\""]` | `["\"23fb7f5c-3903-4602-a064-bb434562e0ad\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["c2c9a21a-c5b2-42c1-a4e1-c4b015764840"]` | `["c96b2c8a-a594-4e1c-87ca-70d07ef46dd7"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.40"]` | `["0.50"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["2747df87-c102-4b8b-9758-f82db336d1cb"]` | `["2e2caf36-85dd-43d9-a530-b79fb6a8a79d"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 26.88 → 80.87 | 27.73 → 84.53 | +56.80 | 0.0 | 0.00000 | **yes** |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.73 → 66.96 | 7.11 → 67.45 | +60.34 | 0.0 | 0.00000 | **yes** |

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
