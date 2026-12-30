# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_c525a5afed2f65d8)
- **Target A (baseline)**: `http://127.0.0.1:19116`
- **Target B (candidate)**: `http://127.0.0.1:19117`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T14:35:16Z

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
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-7b51a7d1-e090-450c-b116-7826dcac59ae"` | `"chatcmpl-d9bbdee2-6345-40fe-b64c-1d2ff3e6eacf"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"fd85a8c6-a3ce-4557-9846-160fd8e76a8b\""]` | `["\"e365d821-9b29-4a95-9296-76c87bbca31c\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["97883dd2-4df4-484c-ac7a-ccd9c419a0d4"]` | `["915608e5-a9ef-4224-8b7a-e85c678ea733"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.50"]` | `["0.60"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["5575da9b-0ce9-474a-8aba-382a6af2e505"]` | `["864db8d1-f124-4682-82d7-0a3268b34727"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-efa72dca-d72a-4611-aabe-b61432ec0482"` | `"chatcmpl-7dd50fad-86d1-47d7-9e79-dcb2dc4165f3"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"10c67a5b-c738-4a6d-b3a4-9961d5676c24\""]` | `["\"87600f56-2baf-463a-a4e6-937221bed46d\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["eb683978-8d7b-409f-8228-73db683c34bf"]` | `["6e8b6a08-10cc-4a80-8fdc-bd1923c2d9e6"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.50"]` | `["0.40"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["abb8103d-1213-4524-920a-b93f477ea01d"]` | `["ef19ac62-48e9-4184-8e68-bb7069aa0327"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-a62f0f27-d10a-456b-8a03-da4a39c6bbb3"` | `"chatcmpl-20103efc-59c7-4517-92a0-1b66218fae02"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"ea1643d6-4c35-47dc-855e-f6f61f97b348\""]` | `["\"d89a16e3-b00d-4473-9a5f-4e14aa90f0fb\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["2c13d266-c66f-412e-ae98-404f0dab7284"]` | `["51afa0bc-fe28-4958-92a6-fdcbda49a5f2"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.40"]` | `["0.60"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["86d38828-b327-46b7-8aeb-8c5a563acbf6"]` | `["25eb8a2a-7880-4d70-87b2-cc94579565d7"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-3ec86382-0bd4-4d8e-a273-88e353c09d90"` | `"chatcmpl-b5364707-2311-42b8-aa28-5b2c03c23f04"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"43077224-a8f7-44dc-ac83-619ad74aa8a6\""]` | `["\"6d5e54d3-a2b8-4af3-9421-ab39ea7f4187\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["270fa5cd-c584-4c0a-b5f3-46b0f3c4a2d9"]` | `["9071a801-b70a-4748-acbb-3da83870153b"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.50"]` | `["0.40"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["21091dc0-40a1-4ed1-b5f7-96010e751789"]` | `["afc8f6a8-1737-48fe-b6a8-81581fa60f16"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 27.76 → 27.50 | 28.75 → 28.53 | -0.22 | 650.0 | 0.15027 | no |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.71 → 6.71 | 7.23 → 7.24 | +0.01 | 722.5 | 0.45873 | no |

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
