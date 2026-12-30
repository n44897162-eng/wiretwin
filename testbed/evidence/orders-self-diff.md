# WireTwin Semantic Regression Report

- **Session**: `orders` (sess_0badc4e3ddc6a6a2)
- **Target A (baseline)**: `http://127.0.0.1:19114`
- **Target B (candidate)**: `http://127.0.0.1:19115`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T14:35:14Z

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
| Noise-classified differences masked | 120 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798641313748` | `1798641313752` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"c6e570c8-5aab-4cea-842b-8ec1504b4ad1"` | `"3a452284-6401-42e0-ace5-b25e45feeb6f"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T14:35:13.7489275Z"` | `"2026-12-30T14:35:13.7526136Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"fc3e294b-36ca-4422-af56-eeb66209973f"` | `"61453c46-c439-4872-baf1-249b0dd5f27f"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"a97db4a9-e09a-4b5e-b535-6dab3885d7d6\""]` | `["\"33cfdd3d-e947-4c00-916e-9974c74739cd\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["36f35319-41f8-43b2-b285-3058e76f06b7"]` | `["be166040-c5b3-4f4c-9c2d-d842142f34a8"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.15"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["68eac1fe-d9f3-4d9b-b35d-9103bb03851f"]` | `["7fbfe611-8156-4f1a-9290-e3b431a2e544"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798641313755` | `1798641313758` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"e24d0a0c-27f1-49c2-bb0f-32b8b592eb09"` | `"497986c7-e801-4c6d-8015-aeec90cbc713"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T14:35:13.7556462Z"` | `"2026-12-30T14:35:13.7581935Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"c0c9df99-5814-45bb-999d-3eaa3939ca09"` | `"ad1afbee-27f5-4208-95da-3cbbfed28883"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"1d0aac67-cfb4-4ab4-96f8-7f6a4c3f3c74\""]` | `["\"430432f7-cc22-4a9f-88d4-1de8bfb18857\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["a6d6f569-decc-4d89-86d5-1b7e5c89220e"]` | `["2b1649d1-98e0-403c-a319-6b8635241724"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.45"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["8c08a678-022c-4722-983f-6edd75816667"]` | `["84d24005-7fde-4bca-a1ed-05089f80c39d"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798641313760` | `1798641313763` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"f9d9000b-0aa0-4e9a-9440-e587b697d745"` | `"bfde256e-c088-49c0-8d5e-df78beeab4eb"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T14:35:13.7607418Z"` | `"2026-12-30T14:35:13.7637805Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"54a6d3e8-849e-44e5-b51a-03daaba79ed7"` | `"507e766d-5f5a-4fd0-b813-6df6db55f268"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"2e2c1fec-c8f0-48b0-9336-c1097c070a51\""]` | `["\"279213c6-9cff-4466-88ee-678da56137f6\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["df045352-7847-4d69-bfde-197c703adaaa"]` | `["edab7cc4-1953-4082-a2a6-62f4b0231227"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.25"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["02f07429-2010-4441-ac84-0944a25c61b7"]` | `["6b16afb5-c1ff-42e8-a6b6-88cab1e7c98e"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798641313766` | `1798641313769` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"5e2d538a-bce8-4096-9e07-08174fa1bc65"` | `"f8160cc1-42c4-45d3-b800-5246de394e33"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T14:35:13.7667584Z"` | `"2026-12-30T14:35:13.769298Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"da557962-4a37-4c67-b6a3-164f06c67a75"` | `"d517889d-a71c-4ca3-96f6-826d4f03912b"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"6ac9b8ad-83d8-40a6-9e1f-f7ac7daa4bae\""]` | `["\"dfa2b931-0091-4cea-bc6b-7be830c81ce0\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["0fd598b5-2cd4-4cc8-a032-81d3533b8f48"]` | `["c783f6b2-376b-44ba-8137-c19ddfe2eda2"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["0467dfb3-bec4-42af-9753-39540f4eeef8"]` | `["6a900ead-6a58-4c1f-9d39-4637149cb3f6"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.created_at` | `"2026-12-30T14:35:13.769298Z"` | `"2026-12-30T14:35:13.7704074Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.epoch_ms` | `1798641313769` | `1798641313770` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.request_id` | `"f11f41b0-a1f9-4723-99b2-d609c6fcf6e1"` | `"d3ab24f5-08ab-4911-98fe-b7e8e3a28db5"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-30T14:35:13.769298Z"` | `"2026-12-30T14:35:13.7704074Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.trace_id` | `"442343d7-8cc0-4baa-a944-8ffb90ff863b"` | `"dc29ccec-ba0f-456a-ba1e-42fe9b04c5a4"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.updated_at` | `"2026-12-30T14:35:13.769298Z"` | `"2026-12-30T14:35:13.7704074Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:Etag` | `["\"c3507b0f-4ffe-4cef-904a-66c082de612c\""]` | `["\"e8751dfe-f5c3-4c73-ab93-d60388fb631f\""]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Request-Id` | `["24806360-7b20-40eb-9720-9d1017dacf62"]` | `["e567b938-1cb3-404b-99cf-d9b2422f50e5"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Runtime` | `["0.15"]` | `["0.35"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Trace-Id` | `["d70bbd76-4330-433b-aa21-59e0dc41e867"]` | `["ed09f69c-6391-4056-b00b-e6fefeeedb63"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.created_at` | `"2026-12-30T14:35:13.769298Z"` | `"2026-12-30T14:35:13.7704074Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.request_id` | `"327a71f8-0929-4207-b633-ddab6ff60fdb"` | `"85c46801-3140-40c4-8e6d-a86a0d09a23e"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.trace_id` | `"c25119e5-ef37-4e83-83e3-1149ff59ca75"` | `"bef0bf73-fffd-463e-8724-c36f47c8f00d"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.updated_at` | `"2026-12-30T14:35:13.769298Z"` | `"2026-12-30T14:35:13.7704074Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:Etag` | `["\"e7c92c68-16be-4bd2-8681-0c16bafb0e25\""]` | `["\"2e2b2e78-ebab-4743-9ea0-753708b9d4ae\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Request-Id` | `["6f595565-89b2-4c3f-b8a4-f98116c074a8"]` | `["20baea46-e364-45a7-93cd-bd9c976532ac"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Trace-Id` | `["646be5bd-f935-4d3d-8460-16a08fb9e53b"]` | `["8a0c2240-cca6-449d-85c2-f8c8384d3658"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.created_at` | `"2026-12-30T14:35:13.769298Z"` | `"2026-12-30T14:35:13.7704074Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.request_id` | `"e401b06a-60d0-4c8e-b908-ddaef3fed77f"` | `"47d796f2-e7a8-42f0-a603-96ecd1a708a8"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.timestamp` | `"2026-12-30T14:35:13.7714354Z"` | `"2026-12-30T14:35:13.7719458Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.trace_id` | `"ac71e6a0-33e9-44d1-a3d5-84891c3dcc81"` | `"677b2bce-f933-4931-9eab-becb3862294b"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.paid_at` | `"2026-12-30T14:35:13.7714354Z"` | `"2026-12-30T14:35:13.7719458Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.updated_at` | `"2026-12-30T14:35:13.7714354Z"` | `"2026-12-30T14:35:13.7719458Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:Etag` | `["\"f2551c7f-c99d-455a-af10-16f7c5902f5e\""]` | `["\"6b3a1303-7d4b-4284-afe5-03107108c31a\""]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Request-Id` | `["9c4152b7-ca0c-436e-9f09-60f67ea1a629"]` | `["97778255-cec9-4bed-bcc2-6595aa1a302f"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Trace-Id` | `["bcddaa22-009b-46f6-9854-eada2fd19a12"]` | `["70a5d1fe-398d-4aeb-b370-b3d801de7c49"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.created_at` | `"2026-12-30T14:35:13.7719458Z"` | `"2026-12-30T14:35:13.7724582Z"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.epoch_ms` | `1798641313771` | `1798641313772` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.request_id` | `"929dbf75-ccd6-41a3-9166-e2f89e7a3943"` | `"311bd076-ce37-4a9f-aa80-d81421a91b1a"` |

_60 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | concrete | `GET /api/v1/orders/ord_1001` | 10/10 | 0.00 → 0.00 | 0.52 → 0.51 | -0.00 | 41.0 | 0.45088 | no |
| latency | concrete | `GET /api/v1/orders/ord_1002` | 10/10 | 0.00 → 0.00 | 0.52 → 0.58 | +0.06 | 48.0 | 0.87115 | no |
| latency | concrete | `POST /api/v1/orders/ord_1001/pay` | 10/10 | 0.00 → 0.00 | 0.51 → 0.59 | +0.08 | 42.0 | 0.45620 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/cancel` | 10/10 | 0.00 → 0.00 | 0.57 → 0.52 | -0.05 | 42.0 | 0.48457 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/pay` | 10/10 | 0.00 → 0.00 | 0.52 → 0.58 | +0.06 | 41.0 | 0.42826 | no |
| latency | template | `GET /api/v1/orders` | 10/10 | 0.51 → 0.51 | 0.53 → 0.57 | +0.04 | 39.5 | 0.44608 | no |
| latency | template | `GET /api/v1/orders/{id_1}` | 20/20 | 0.00 → 0.00 | 0.52 → 0.52 | +0.01 | 189.0 | 0.71813 | no |
| latency | template | `GET /api/v1/products/prod_tail` | 40/40 | 2.55 → 2.55 | 3.04 → 3.04 | +0.01 | 771.0 | 0.78390 | no |
| latency | template | `POST /api/v1/orders` | 50/50 | 0.00 → 0.00 | 0.54 → 0.56 | +0.02 | 1129.0 | 0.32939 | no |
| latency | template | `POST /api/v1/orders/{id_1}/cancel` | 10/10 | 0.00 → 0.00 | 0.57 → 0.52 | -0.05 | 42.0 | 0.48457 | no |
| latency | template | `POST /api/v1/orders/{id_1}/pay` | 20/20 | 0.00 → 0.00 | 0.52 → 0.63 | +0.11 | 199.0 | 0.98629 | no |

## Classified Noise Fields

- `$.cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=48)
- `$.items[*].cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=48)
- `$.items[*].meta.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=48)
- `$.items[*].paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=48)
- `$.meta.epoch_ms` — unix timestamp pattern (regex/keyword, confidence 0.95, samples=150, distinct=99)
- `$.meta.request_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=134)
- `$.meta.trace_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.next_cursor` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=1)
- `$.paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=67)

Dynamic headers: `date`, `etag`, `x-request-id`, `x-runtime`, `x-trace-id`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
