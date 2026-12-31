# WireTwin Semantic Regression Report

- **Session**: `orders` (sess_2a64e50c5d2cf2b3)
- **Target A (baseline)**: `http://127.0.0.1:19114`
- **Target B (candidate)**: `http://127.0.0.1:19115`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-31T02:18:45Z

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
| Noise-classified differences masked | 111 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798683524800` | `1798683524803` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"543db710-0723-4b24-8e90-56f80499d291"` | `"d660ddc2-7dfc-41da-9ae2-c94f1c8376de"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T02:18:44.8007643Z"` | `"2026-12-31T02:18:44.8038639Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"056c600f-7287-4378-9f3e-ed438354ede4"` | `"a0d1960f-8cfc-4ed0-a101-c8cf41f5def8"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"ad2e2645-7579-4d38-8863-c706c42be828\""]` | `["\"57f20416-bffa-4d2a-8629-68c632d0f122\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["315d4e0a-d7f1-4736-bbe1-778f67502a2a"]` | `["6f1839fc-3d03-488d-8f71-5248f8b2f25f"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["f3738ad1-b3b4-423f-84e7-9239cce6d3a5"]` | `["ec58fdfd-dd1f-42de-b009-6505c12f3c14"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798683524806` | `1798683524809` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"74459025-50c5-4850-ab60-453a9d0a04ae"` | `"f3fd9031-4714-461a-ad61-62fa050268d7"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T02:18:44.8066335Z"` | `"2026-12-31T02:18:44.8092294Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"e15e7cbe-b624-4c47-b1b7-25bb658da1b4"` | `"75aeb3de-abca-4078-8bb7-6e198319bd8e"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"b81acd78-4c2d-455d-ad6d-a7939fcf551e\""]` | `["\"9850d625-63db-48e1-8773-b56ec9a22685\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["45ab1f17-4d97-4de9-bd26-6b6fe56beba5"]` | `["46062281-77a6-4688-b984-b2ced6c82e9c"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.35"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["23d33e8d-75ba-449e-87aa-76377a49a4f1"]` | `["28dcc70b-a8f4-43c0-aeae-572203652c89"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798683524811` | `1798683524814` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"157a776b-231c-4d2e-84e8-a4972050a1d4"` | `"8e16e91f-1f4e-4716-8f47-1ae5cbaddc8a"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T02:18:44.8117419Z"` | `"2026-12-31T02:18:44.8142623Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"c6a407bf-5e92-476c-9e5e-d46a9b9fa9f2"` | `"073e1251-30a9-48eb-abae-f1e39c98a1ed"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"ce33b397-70a1-4ffd-b3f9-23aa3c289041\""]` | `["\"b177afa8-6c12-4fe5-88d6-2d88243e20b6\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["2e1d2571-97dc-4cf1-86a6-89ccd8d86642"]` | `["5d07913e-11c3-4657-bfe6-1e1c9f4adfcd"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["2dcb73fe-c2a5-4714-8de8-fd9f1cb8ee7e"]` | `["7db27a7e-a64b-43f9-8c6c-29a4e1aec1c7"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798683524816` | `1798683524819` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"3c2f7c9a-f0f0-435c-8dd5-305139551ad8"` | `"5cb90860-b653-4edd-b031-1aa52c6e188f"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T02:18:44.8167702Z"` | `"2026-12-31T02:18:44.8190421Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"16dcbe2b-c509-444f-8c94-633ecea52698"` | `"decaaa9a-f2cb-466e-831d-8e04bf9be524"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"82d4aa84-ab05-4376-9f13-a58e53a576f3\""]` | `["\"f9a920f5-c963-4463-8b7a-6cee817824fe\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["b8ea547d-f33a-4bb8-96a1-99ae77964e81"]` | `["806fa016-cb55-4ef3-bedb-592787c50ff4"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.25"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["8f0a147d-687c-46ab-a21a-d305da0617a4"]` | `["3521c5a3-7a8a-4272-a28a-7c097203e0d7"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.created_at` | `"2026-12-31T02:18:44.8196065Z"` | `"2026-12-31T02:18:44.8206735Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.epoch_ms` | `1798683524819` | `1798683524820` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.request_id` | `"aae44ef2-cbbc-413d-87f2-605a0528dfeb"` | `"e070925b-fb6f-4d0b-bf88-74a8916710fa"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-31T02:18:44.8196065Z"` | `"2026-12-31T02:18:44.8206735Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.trace_id` | `"4e2b8921-801f-409e-9d51-e9154d299d39"` | `"78cc40db-64f0-4fc5-b1b1-9d0d152ff95f"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.updated_at` | `"2026-12-31T02:18:44.8196065Z"` | `"2026-12-31T02:18:44.8206735Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:Etag` | `["\"0e5bc66f-4f80-4620-a6e9-03f424aa9f22\""]` | `["\"c8b9ad0c-1c7b-48f6-b423-679ebddf97e4\""]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Request-Id` | `["2aaedaae-1e56-4da1-adfb-e27657030300"]` | `["360895a8-eff3-433a-acb6-1e26c23930a5"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Runtime` | `["0.25"]` | `["0.45"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Trace-Id` | `["65390f70-86b1-4261-bf06-fbca1fc8680c"]` | `["01d85fef-873f-4cd1-a62c-bdf934ebd056"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.created_at` | `"2026-12-31T02:18:44.8196065Z"` | `"2026-12-31T02:18:44.8206735Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.request_id` | `"604870b0-7692-47c0-b6a3-6c2787e19d19"` | `"d145aca3-b825-40e8-8e6e-b669e5134649"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.trace_id` | `"c37e53d8-d22a-44cc-aca4-82d12baf39bc"` | `"2248745d-2795-4286-905c-07e83f57c412"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.updated_at` | `"2026-12-31T02:18:44.8196065Z"` | `"2026-12-31T02:18:44.8206735Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:Etag` | `["\"2a88fc9e-c683-4a3e-bc99-693fce664756\""]` | `["\"7452d206-046f-4b8b-93e1-27fae0747e8e\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Request-Id` | `["950fe01b-c3a9-4aad-90e9-3de6de1fa4eb"]` | `["3702516f-7eda-4db1-b40b-9d2278a46367"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Trace-Id` | `["3362f620-8fc9-4ac0-b607-2858adf63d09"]` | `["b2dd5b2f-73a9-4f52-bbef-8bb2f4be97e8"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.created_at` | `"2026-12-31T02:18:44.8196065Z"` | `"2026-12-31T02:18:44.8206735Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.request_id` | `"35843166-1fd8-4231-ae3b-1b06eb51ddf8"` | `"702ac8e2-5ad4-468d-aa76-f0d6c46c5db2"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.trace_id` | `"207fe187-d27d-4156-a5e5-4309aa6b21eb"` | `"bf8068bd-5840-434b-a5cc-957ffb9e2d76"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:Etag` | `["\"33166dc8-b761-4392-8d70-879457d088dd\""]` | `["\"9c4bcc0e-8b42-4f5d-9152-d91127eab26a\""]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Request-Id` | `["a74eb026-eea4-47a3-a942-8608e91da605"]` | `["d75bce89-35f9-461c-b887-722413721e62"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Trace-Id` | `["9c5ee928-3e22-4c03-bc12-7904a499edf6"]` | `["6feab011-67b6-4a9d-ac6e-d3c0c026acce"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.created_at` | `"2026-12-31T02:18:44.8217198Z"` | `"2026-12-31T02:18:44.8222428Z"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.epoch_ms` | `1798683524821` | `1798683524822` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.request_id` | `"b22bfa4e-eea5-4b3b-8e6f-08c7474b9b8c"` | `"9d181cd3-0200-40a7-bd6f-2515220d4893"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-31T02:18:44.8217198Z"` | `"2026-12-31T02:18:44.8222428Z"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.trace_id` | `"850de2e5-c7e8-4ea1-af5a-465dba50c778"` | `"38beda4c-deb9-46da-bb16-ec0ca60135c2"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.updated_at` | `"2026-12-31T02:18:44.8217198Z"` | `"2026-12-31T02:18:44.8222428Z"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:Etag` | `["\"e5b52d6c-7e54-456f-a01b-8941393f610a\""]` | `["\"f37af45b-3aa2-4ef4-90d5-48380d226efe\""]` |

_51 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | concrete | `GET /api/v1/orders/ord_1001` | 10/10 | 0.00 → 0.00 | 0.52 → 0.52 | +0.00 | 46.0 | 0.75622 | no |
| latency | concrete | `GET /api/v1/orders/ord_1002` | 10/10 | 0.00 → 0.00 | 0.52 → 0.52 | +0.01 | 41.0 | 0.42826 | no |
| latency | concrete | `POST /api/v1/orders/ord_1001/pay` | 10/10 | 0.26 → 0.00 | 0.52 → 0.52 | -0.00 | 39.5 | 0.39309 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/cancel` | 10/10 | 0.00 → 0.00 | 0.51 → 0.54 | +0.02 | 38.0 | 0.28382 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/pay` | 10/10 | 0.00 → 0.00 | 0.52 → 0.52 | +0.00 | 48.0 | 0.87115 | no |
| latency | template | `GET /api/v1/orders` | 10/10 | 0.26 → 0.00 | 0.51 → 0.52 | +0.00 | 49.0 | 0.96694 | no |
| latency | template | `GET /api/v1/orders/{id_1}` | 20/20 | 0.00 → 0.00 | 0.52 → 0.53 | +0.00 | 192.0 | 0.80742 | no |
| latency | template | `GET /api/v1/products/prod_tail` | 40/40 | 2.54 → 2.53 | 2.96 → 2.64 | -0.32 | 646.0 | 0.13966 | no |
| latency | template | `POST /api/v1/orders` | 50/50 | 0.00 → 0.00 | 0.54 → 0.53 | -0.01 | 1246.0 | 0.97675 | no |
| latency | template | `POST /api/v1/orders/{id_1}/cancel` | 10/10 | 0.00 → 0.00 | 0.51 → 0.54 | +0.02 | 38.0 | 0.28382 | no |
| latency | template | `POST /api/v1/orders/{id_1}/pay` | 20/20 | 0.00 → 0.00 | 0.52 → 0.52 | -0.00 | 181.5 | 0.54805 | no |

## Classified Noise Fields

- `$.cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=50)
- `$.items[*].cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=50)
- `$.items[*].meta.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=50)
- `$.items[*].paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=50)
- `$.meta.epoch_ms` — unix timestamp pattern (regex/keyword, confidence 0.95, samples=150, distinct=100)
- `$.meta.request_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=133)
- `$.meta.trace_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.next_cursor` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=1)
- `$.paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=69)

Dynamic headers: `date`, `etag`, `x-request-id`, `x-runtime`, `x-trace-id`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
