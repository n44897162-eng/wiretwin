# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_80885817983e39af)
- **Target A (baseline)**: `http://127.0.0.1:19116`
- **Target B (candidate)**: `http://127.0.0.1:19117`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T13:02:27Z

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
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-fc63e06f-3b10-418b-891d-d9a3e2ed3bd6"` | `"chatcmpl-3335e8d0-cea9-477b-9887-a86ed8053f39"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"d6c4fa43-53b6-4730-8090-41e5a615d5c9\""]` | `["\"e473e1d6-0c4c-4ddc-aae9-416e1ba8a4c9\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["a0216c65-48e8-4383-9949-1ce2164cff12"]` | `["31733916-b6df-469b-bd97-af2b902b1054"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.60"]` | `["0.30"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["159f9164-51ee-47c2-9853-77e26de52482"]` | `["eecd8e00-74f6-445d-8ff8-07e26959b7bf"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-5654c36e-8d1f-4900-81d1-8dc444683529"` | `"chatcmpl-c3cd097a-a62b-4728-956f-897437e1966e"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"9127c0b7-4042-4f61-a706-2a5061b62fd4\""]` | `["\"205a9640-3e32-4b08-b752-12ca0a27726f\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["431fe011-1974-4642-a772-d8994cc0becd"]` | `["4dc688df-580d-4258-908a-6530035d31f5"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.30"]` | `["0.40"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["037a8479-54ac-46fa-8ba7-563bcec26135"]` | `["1442f6dc-5419-4cd5-9497-16f4c64bafc8"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-83ecdc29-17d3-4d7d-a38e-62adc7bdc3b6"` | `"chatcmpl-2da0ae9f-c621-496d-af37-2efe54b472c3"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"0bab660c-c19b-4ecb-b13b-fbc4361c0137\""]` | `["\"9a254993-a798-4f64-bd91-02b32163bc41\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["937ed402-b0e2-4f9c-9dc3-c9da34784efc"]` | `["13ab9066-eead-4e59-8b17-4f84ceeb4b4e"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.60"]` | `["0.20"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["b3a5e210-ca3f-4e93-835f-240ac93f3930"]` | `["79b26281-f884-4ad5-a043-10183c925ece"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-a74f2a6e-b3d3-459f-ae66-c08af09313df"` | `"chatcmpl-01ac1872-895d-4937-a835-383853dce315"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"b1436f2e-276b-427f-a529-a175f704beba\""]` | `["\"7ec42ba8-b8d4-49f9-8cbc-a3227018ad84\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["456a7f13-b423-4d33-a34a-dc464f1c59bf"]` | `["e98a3522-c8c1-4b92-9bd9-92cc58f9b111"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.40"]` | `["0.60"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["623a9d5d-ee11-4c0b-aa10-3f43e41da90d"]` | `["3a0793c0-e1d4-4155-bc61-ff51b43cbd5f"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 26.94 → 26.92 | 27.91 → 28.10 | +0.19 | 794.0 | 0.95779 | no |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.70 → 6.83 | 7.19 → 7.17 | -0.02 | 701.0 | 0.34322 | no |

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
