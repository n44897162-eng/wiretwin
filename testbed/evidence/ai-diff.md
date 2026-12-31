# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_c4d5e0447d658633)
- **Target A (baseline)**: `http://127.0.0.1:19108`
- **Target B (candidate)**: `http://127.0.0.1:19109`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-31T02:18:42Z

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
| `[LATENCY ↑]` | latency | `latency:p95:POST /v1/chat/completions` | `27.89` | `84.89` | P95 latency increased by +57.0ms (A 27.9ms → B 84.9ms, p=0.0000, n=40/40) |
| `[TTFT ↑]` | latency | `ttft:p95:POST /v1/chat/completions` | `7.26` | `67.84` | P95 TTFT increased by +60.6ms (A 7.3ms → B 67.8ms, p=0.0000, n=40/40) |
| `[VALUE CHANGE]` | #1 `POST /v1/chat/completions` | `$.content` | `"你好，世界！WireTwin 流式网关工作正常。"` | `"你好，世界！WireTwin 流式网关已降级。"` | recombined SSE logical text differs |
| `[VALUE CHANGE]` | #3 `POST /v1/chat/completions` | `$.content` | `"中文多字节边界测试成功。"` | `"中文多字节��测试成功。"` | recombined SSE logical text differs |
| `[UTF-8 CORRUPTION]` | #3 `POST /v1/chat/completions` | `stream:utf8` | `"valid UTF-8"` | `"invalid UTF-8 byte sequence"` | invalid UTF-8 bytes at SSE chunk boundary (B) |
| `[SCHEMA BREAK]` | #4 `POST /v1/chat/completions` | `stream:done` | `true` | `false` | SSE terminator `data: [DONE]` missing in B |

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-61565739-635f-4e73-a1bc-37429b2b5b4c"` | `"chatcmpl-44d76263-fa7d-4714-8a46-83f40a1b2eb2"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"b0270670-53ec-4e9e-8e21-e4068a765fd5\""]` | `["\"9c5f952a-3040-444c-ac00-1c06f23732e9\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["bffa9a1c-44df-47a6-a220-9426a10a82e4"]` | `["c1ec1dd9-be46-4b1d-9e22-c0be74dcb6cb"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.60"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["73ffa73a-599e-48c5-b430-ad1ab22ca799"]` | `["e4ce4217-5058-42e3-b641-c357477c6f63"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-37002f35-a127-4da5-9177-568990502a25"` | `"chatcmpl-90510440-b95c-4ec7-a636-ad4596c3c535"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"1997fb27-9276-4b17-9583-7b55dff66440\""]` | `["\"da128dce-7efb-4148-9923-2fe0aa2fcccb\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["28b4b05d-8197-49c2-8b12-76c7dfbdfef7"]` | `["8deb91a0-c643-4b57-9c65-da584aafb371"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.50"]` | `["0.40"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["fcfb395f-ec9b-419b-b974-b2cfe3c20aee"]` | `["2d3ae256-9d46-4de1-9823-16eb1fbf21e2"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-94cc370e-6ced-44cb-85e5-7db88b49058b"` | `"chatcmpl-aa2b8521-72ca-4a0c-9fd6-d4fe0518f807"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"fcbc5f6b-2717-4dfd-8a81-2ac5f6312e28\""]` | `["\"fb0d48eb-3d0d-478e-b863-1dbe7e199725\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["0efe4ae3-6911-421b-a37e-e4d5153e379f"]` | `["9af4d1cc-be17-4992-893a-ac197c32d8d6"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.30"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["27d7a5b3-d913-4eef-a281-ca69dae4a849"]` | `["147e1bcb-8f75-4f6a-af51-347963d8d2bf"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-fb1025e0-3d21-46bf-b737-1c4b78c00410"` | `"chatcmpl-41cf2535-9f6f-4c8a-9f92-cb96f6fe855c"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"1086035d-0d1d-43c7-a42f-0ad580526348\""]` | `["\"7bd72e4c-7b83-4cc0-9d8c-84d31fc93e86\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["688499a9-4bd8-48e8-ad2d-5b561095a934"]` | `["3a2d5afd-5e47-40fd-baae-595cd6fb40cf"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.30"]` | `["0.20"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["c267f7a9-830b-44c2-8104-90f3a984b7a0"]` | `["61a31e3b-f98a-4064-b41b-184fec120303"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 26.45 → 81.28 | 27.89 → 84.89 | +57.00 | 0.0 | 0.00000 | **yes** |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.75 → 67.07 | 7.26 → 67.84 | +60.58 | 0.0 | 0.00000 | **yes** |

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
