# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_219f231828762290)
- **Target A (baseline)**: `http://127.0.0.1:19116`
- **Target B (candidate)**: `http://127.0.0.1:19117`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T08:50:23Z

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
| Noise-classified differences masked | 19 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-4d44d800-1dd1-40f7-b519-aff3f6ec4e50"` | `"chatcmpl-3acb2948-cfbd-493b-b8e2-3d3e72876aa6"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"1e3cae22-4edd-4463-8829-9ca9db511d6f\""]` | `["\"980f1a00-2357-4889-bf8b-4fbd2f6333a9\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["e6759c69-824e-4680-ae20-e235225474cc"]` | `["75c94c4b-b5c1-4b12-a9d8-64906476fa7a"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.50"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["dccf271e-47fe-49bb-a5ae-910b04e6423f"]` | `["fe009597-ad20-4c9b-9201-3c63a03318e1"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-7b4bb47f-30aa-44ab-8a4e-6ae205714ff8"` | `"chatcmpl-a64b4373-7d9f-4488-90dd-64cc56b7c901"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"cecdc18e-24bc-4189-ac9b-4a0d0ea67ff8\""]` | `["\"562c51cd-157e-4412-a340-a591d9886326\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["eed63460-716a-492d-87a2-caba3ee9ac04"]` | `["ebc27b3e-bf5a-4caa-a0d6-ff685bf39ed2"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.50"]` | `["0.60"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["7d455b9c-7989-4513-88e0-42eb71e85ffe"]` | `["4c265163-4812-441f-a812-5503d60a5f4f"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-7383cb86-3e2d-4479-b0ce-3d31adb44cf2"` | `"chatcmpl-28da9fcc-544e-4bce-a155-d5baa52cc417"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"4166c8ff-02b4-40d7-91d9-41857d395454\""]` | `["\"507384d1-6192-4532-b702-c20761e8e470\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["6c8ac5b3-96c0-4648-a0ec-a22309670865"]` | `["e57140ce-bc24-4339-9b6b-4dd8ab310077"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["bb6d49db-8d0f-431b-9709-9a50121444da"]` | `["3bb94e19-9a3c-4e11-9930-c4c6914308b3"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-2424aa77-3c9b-4fd0-9f83-dccef7ed1647"` | `"chatcmpl-514ef5d1-0b47-4809-84d2-ee3cbf4d5303"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"7792e45c-c3f1-48f7-90f5-f0d98ca840a9\""]` | `["\"67f265d4-2519-4aed-a721-68d7f4a40c19\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["a823b0db-7fbf-46fc-9063-e0e748342136"]` | `["ad2351f2-e83c-499f-aedf-48c7ab5c5e1d"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.60"]` | `["0.30"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["977238f6-3ae6-420c-9fb5-69586fed2771"]` | `["0d94d8ef-4eff-4333-9137-e730383848f2"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 26.62 → 26.62 | 27.75 → 27.76 | +0.01 | 727.0 | 0.48541 | no |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.78 → 6.62 | 7.13 → 7.05 | -0.08 | 512.0 | 0.00567 | no |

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
