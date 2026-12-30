# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_e9d715f19e811e23)
- **Target A (baseline)**: `http://127.0.0.1:19116`
- **Target B (candidate)**: `http://127.0.0.1:19117`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T11:27:47Z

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
| Noise-classified differences masked | 20 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-01a3d323-adb2-4e37-a217-f34e5c618cff"` | `"chatcmpl-69f2c962-b638-4fc0-bc36-fccfa38e2d47"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"9a249ba8-bb31-4865-95b4-0c52fedb2eac\""]` | `["\"483862f0-c604-4c39-ae56-8994ff5c0af5\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["fe0f6ee2-c642-41d4-aafd-fcc398a1bcb0"]` | `["a84f11c6-6e12-4f61-baa7-0de25c501a32"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.60"]` | `["0.50"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["9e27328a-f450-40d0-a3f2-c2da63d9532f"]` | `["71d61835-bd44-47e6-98e8-7615c0b724e4"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-666bd4c1-7119-48dc-91fb-62b8e8737db8"` | `"chatcmpl-83296aa9-60a6-496d-bb1d-e9d5df27b1b1"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"9edf4438-f8fa-4ef2-a491-36d87b16e1f8\""]` | `["\"ae0907ad-03b1-4f0e-a209-aab22495ada7\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["eaa2cf3e-8c66-436f-8ab4-8dbeb699f732"]` | `["e8b49c53-d1db-4a09-9bb7-9c4be00bf95a"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.30"]` | `["0.50"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["582c9066-6c8d-4eef-bcd0-cdf6a7db22ad"]` | `["324c2de8-575f-47ec-8022-005c355ab850"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-9ef6d87f-9876-4fc5-9562-e6053e6bcd48"` | `"chatcmpl-709e9962-2678-4971-8488-b449b60f9bb4"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"6df814da-415b-4221-9682-c3bf6aff2e09\""]` | `["\"9ec67ea8-69db-42a4-bf1c-d736392eb1d5\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["fcca6177-3655-4e4d-98be-11d2f58d2284"]` | `["5405792c-0dd8-4c79-8033-e53fd8e0e6d9"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.30"]` | `["0.40"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["d4c7f29a-3a87-4619-b7ff-22008e6bd9f8"]` | `["52625942-e2f0-496f-8b5c-0ca081ecee93"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-f99d9230-1fca-44f3-8973-d3075cacef43"` | `"chatcmpl-3aba2f11-7d02-41bc-af7d-7858a4bf243a"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"547d0532-260a-4ee9-8a0c-c72537b7a5f5\""]` | `["\"7ba4b190-20f8-4ccd-aed9-55419b79e71e\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["4cdda108-a825-492a-8018-236cceda1ab0"]` | `["d2da330e-687c-41c6-b36c-ed56b5bd1dfc"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.30"]` | `["0.60"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["0604dc73-243d-4511-aea8-59deb479abc4"]` | `["5ce848bb-6cca-48f7-bd78-d23d55d0ba4a"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 27.05 → 26.86 | 28.45 → 28.18 | -0.27 | 690.0 | 0.29204 | no |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.82 → 6.83 | 7.29 → 7.21 | -0.08 | 792.0 | 0.94247 | no |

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
