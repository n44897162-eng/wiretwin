# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_476ae74031d7c191)
- **Target A (baseline)**: `http://127.0.0.1:19116`
- **Target B (candidate)**: `http://127.0.0.1:19117`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T13:33:03Z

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
| Noise-classified differences masked | 19 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-de3dcf8e-0843-49bb-a958-d58a7982a694"` | `"chatcmpl-782c6a25-2905-4e74-91d3-ca38d5e5931a"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"2d750ced-3159-45e1-98ed-d8965e485398\""]` | `["\"08de98ca-7211-4221-8127-ee515683664e\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["04cdc5dc-fb22-450d-a375-7dd3592bdf89"]` | `["741c7c57-8a07-4d7f-b2ed-88c48b0d6e51"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["a9bc38ff-8248-4223-ae37-7fab124b1985"]` | `["d0a77cf8-2ea1-49a4-bafb-e73726dfcbec"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-aa72d762-6041-409b-b78f-e1a81640f993"` | `"chatcmpl-290a1b87-0fec-4cfa-8805-d3d92ebcb6e0"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"44559bfe-f636-44be-a2c5-ecae9436973e\""]` | `["\"7ef98d6e-371b-458e-808c-a874fe4a5d9a\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["ab9102e9-7704-40b9-a731-c461f528019e"]` | `["5b14c527-9471-4bee-8c9f-0ea7f6151f23"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.60"]` | `["0.30"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["539c8f75-aee3-4a35-a7c9-10ca0c54a2a6"]` | `["aeed3b44-cb21-48dc-8cc5-df87db930b33"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-9385dceb-5f29-4bcf-b197-a28e75cfb1e2"` | `"chatcmpl-215272fa-6b35-4f99-88aa-949deab77b43"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"896fdf66-ac0b-45fa-a7a2-6e0308323c76\""]` | `["\"191cc50c-561e-4ec6-b95e-d36ba31ded4e\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["0f448ed1-37a1-4b53-b3b8-bc6b8cd0eab2"]` | `["94a58015-fa07-442a-9117-7b819a693c8d"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.50"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["a7a10e79-6144-4aea-8269-867d595b3e6b"]` | `["61cfcddb-5e18-4834-a910-52037b0df281"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-8a4b38a3-272b-4df1-bf3d-ac8e164c1ac6"` | `"chatcmpl-2c06a36a-a7bb-48d8-9084-40cda144c189"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"ea221d6b-34fe-447e-af7b-0b0795f4f307\""]` | `["\"47bc2f47-ea8d-4210-bd63-8f2a9be2cf0f\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["e28dc781-2810-4071-bdf3-a76a982f6939"]` | `["afbbbb05-6c4d-4756-b3fb-45db70b43d1c"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.40"]` | `["0.60"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["4c88d6c0-e781-485c-8b58-7feea5d7b3c9"]` | `["f315f307-d3d4-477d-967f-ba5df9286694"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 26.57 → 26.93 | 28.20 → 27.78 | -0.42 | 717.0 | 0.42728 | no |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.75 → 6.76 | 7.33 → 7.33 | -0.00 | 700.0 | 0.33835 | no |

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
