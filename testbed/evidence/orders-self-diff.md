# WireTwin Semantic Regression Report

- **Session**: `orders` (sess_5e603301fb9e9cfe)
- **Target A (baseline)**: `http://127.0.0.1:19114`
- **Target B (candidate)**: `http://127.0.0.1:19115`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T08:50:21Z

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
| Noise-classified differences masked | 113 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798620621009` | `1798620621012` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"24702c32-572d-4a09-9214-b878c2f7f882"` | `"9cc5b704-f050-47d1-988b-55c7b6ec5134"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T08:50:21.0091395Z"` | `"2026-12-30T08:50:21.0121682Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"c74cc374-8bd8-4c6a-a229-d079bc3748f4"` | `"deb3ecc4-dbe6-4dfb-8460-158ce23e9b44"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"61961f17-d177-40bd-bf45-9f6637ccef0d\""]` | `["\"b5ce13c4-76fa-407f-9a0d-d5c69ea0d7fa\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["28ef23ac-6c69-455c-b457-e85a590aad2a"]` | `["84438e99-b3d7-4f18-b1df-99a92e6b972a"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.35"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["84b6ac42-3536-481b-bdef-51dce249771c"]` | `["91fbce1e-86e1-44cf-afc1-78d8d4001dd4"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798620621014` | `1798620621017` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"ed4041a9-6958-445b-bddc-c36252678cbb"` | `"82f2cc04-f302-4d70-ad26-24129a292232"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T08:50:21.0147598Z"` | `"2026-12-30T08:50:21.0173089Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"8ad366f9-73c2-42a4-af7e-050eff3633eb"` | `"ab9ad2a9-a059-4497-8838-aa0e6cd04af7"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"52eb0b7c-cc65-4fc0-8fb2-0057e7b7e07f\""]` | `["\"5400b4dc-ed4f-4b64-bb0d-379af5872c95\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["b5b36bde-a0ea-4fb0-9903-2ef6c5f0f84c"]` | `["ef37f0b9-bec4-484a-bda6-bed3544b364f"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.25"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["23bfafab-cd10-48e4-86c2-12b2371ce708"]` | `["fffc1905-d4d2-4ee0-91fd-51e186493e56"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798620621019` | `1798620621022` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"9d371c68-5793-4ebc-b4bb-5ecb70b740f8"` | `"bc38abaf-f2aa-4d8b-968d-d06f57f6e784"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T08:50:21.0196472Z"` | `"2026-12-30T08:50:21.0222005Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"efa60104-02d8-438a-87e9-e5d0c1417379"` | `"923cd88d-7d93-4245-95ca-57d99f00ecf3"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"c5eac7af-7065-4fe7-bec5-6ca8b3ed6ce0\""]` | `["\"9865d7f6-b09f-4d1e-ac4e-7112c15d3caa\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["41e0ac16-167c-4b9c-8662-48e1b6cdee29"]` | `["309d2810-3d9b-4908-8c68-0116b4a245f5"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.25"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["7d44b33d-a3ec-41db-873b-2f14ea2083c9"]` | `["bda58b28-4ffa-4ccb-a60f-fa6b7fa8d6ae"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798620621024` | `1798620621027` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"48db1a75-2a2a-4e8f-b818-905d6b2cb889"` | `"20d4d9e8-f601-419d-acec-ad258e8ce343"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T08:50:21.0247182Z"` | `"2026-12-30T08:50:21.0273444Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"739ab07b-c81d-4513-a8ee-068341c6b87a"` | `"20da2a5f-488f-4ca2-acfd-b6921b563285"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"ecebfd49-021b-456c-9316-8d0d980d4951\""]` | `["\"182f8930-0a15-4edd-91c2-c694f1320816\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["bfb9fe3a-c644-438b-a4c4-1760e49986ac"]` | `["98a9679d-c773-4c63-a891-52658675db56"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["146660a6-4eca-42d6-b619-9e839f91391a"]` | `["757c4c61-25ee-492b-b331-d4dda7137f79"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.created_at` | `"2026-12-30T08:50:21.0273444Z"` | `"2026-12-30T08:50:21.0278712Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.request_id` | `"8ffecde3-ba56-41dc-ba89-924e9e611f16"` | `"bf6ff91c-e802-4c1b-80db-6769b2db2b24"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-30T08:50:21.0273444Z"` | `"2026-12-30T08:50:21.0278712Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.trace_id` | `"7377c604-3da1-4a9b-aad3-8cee3e838a0d"` | `"4cd1f51e-8cc1-448c-822f-ed132f73bf11"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.updated_at` | `"2026-12-30T08:50:21.0273444Z"` | `"2026-12-30T08:50:21.0278712Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:Etag` | `["\"cfbbda56-e93e-40bc-aac2-a00b6b81649d\""]` | `["\"7f40336c-95f8-4c92-a60f-96de5f05363c\""]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Request-Id` | `["1e83aa37-9ed7-40b5-b0cf-ab12a167bf78"]` | `["5550c587-1427-434a-8764-6255299218ae"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Trace-Id` | `["9b4e7eb8-255b-4f21-85a4-4f20332a4194"]` | `["1b334633-c71a-4863-bdaa-ce2b68e9cacc"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.created_at` | `"2026-12-30T08:50:21.0273444Z"` | `"2026-12-30T08:50:21.0278712Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.epoch_ms` | `1798620621028` | `1798620621029` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.request_id` | `"93c3632b-9d04-4065-bed3-80757cc5510b"` | `"654bfe82-eb3a-4c29-b441-55dbd2e1f9d3"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.timestamp` | `"2026-12-30T08:50:21.0289122Z"` | `"2026-12-30T08:50:21.029436Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.trace_id` | `"2bfe3bb7-5f2d-4ce2-97cd-5a04990e47d7"` | `"6f1b345a-0c31-4493-b7b2-133fde1772d5"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.updated_at` | `"2026-12-30T08:50:21.0273444Z"` | `"2026-12-30T08:50:21.0278712Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:Etag` | `["\"e0321e15-d10c-4d42-898a-8cd5d72e3eeb\""]` | `["\"13202479-3b71-4900-9571-e3c5a4f56411\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Request-Id` | `["afc7fa7d-793b-42d8-a162-fdf438289530"]` | `["4c1133a0-269b-41d7-9c7d-a420d493bf05"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Trace-Id` | `["12858263-4233-4e19-b85b-89c7b8c9d61f"]` | `["3f11cf4a-0951-4278-8d97-4f4fe501ef4b"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.created_at` | `"2026-12-30T08:50:21.0273444Z"` | `"2026-12-30T08:50:21.0278712Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.request_id` | `"55b47118-0664-4684-be49-52bd21c2389e"` | `"7e656067-0e61-4d34-b625-38685e89a67f"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.trace_id` | `"42d880d4-e520-4253-b99e-f2dd64dad47d"` | `"49fffa09-d5ca-4feb-9228-7d5b239dbac2"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:Etag` | `["\"5d2bba32-19b0-490c-a664-db250900a16d\""]` | `["\"4bf95430-6823-49da-842e-dbcfa70ce8ce\""]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Request-Id` | `["62e68f5d-d868-4d4e-887f-c0396de90521"]` | `["39664d8a-f7ec-4f49-abde-b3fb203dcc10"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Trace-Id` | `["8ab79e09-0773-45ab-85c6-e5726e26f785"]` | `["72390b01-26c5-4d09-acbc-8b318d5dd260"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.request_id` | `"90970312-38a9-4369-99e3-f78d1ca10b7d"` | `"6f8733c2-dc84-464d-8385-8d1e4ffe1483"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.trace_id` | `"2b592f83-aa5a-4ed9-868d-be1592cbfd2a"` | `"5e431d49-1875-4ee0-9136-6094a98e4e63"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:Etag` | `["\"cb5c3768-e761-43b9-9a0b-49908667cc15\""]` | `["\"a5ad1434-ccb5-4ad2-888d-bbf90d7f9879\""]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:X-Request-Id` | `["b2ada252-7f63-4457-9038-f0ac86e02dfd"]` | `["2bf9e925-0842-479c-a677-e5fbd1b0e24b"]` |

_53 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | concrete | `GET /api/v1/orders/ord_1001` | 10/10 | 0.00 → 0.51 | 0.54 → 0.53 | -0.01 | 44.0 | 0.65688 | no |
| latency | concrete | `GET /api/v1/orders/ord_1002` | 10/10 | 0.00 → 0.00 | 0.52 → 0.52 | -0.00 | 48.0 | 0.89811 | no |
| latency | concrete | `POST /api/v1/orders/ord_1001/pay` | 10/10 | 0.00 → 0.00 | 0.59 → 0.53 | -0.06 | 46.0 | 0.76523 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/cancel` | 10/10 | 0.00 → 0.00 | 0.52 → 0.51 | -0.00 | 43.0 | 0.51843 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/pay` | 10/10 | 0.00 → 0.00 | 0.52 → 0.56 | +0.04 | 41.0 | 0.42826 | no |
| latency | template | `GET /api/v1/orders` | 10/10 | 0.51 → 0.51 | 0.57 → 0.55 | -0.02 | 40.5 | 0.49466 | no |
| latency | template | `GET /api/v1/orders/{id_1}` | 20/20 | 0.00 → 0.26 | 0.53 → 0.53 | +0.01 | 183.0 | 0.62498 | no |
| latency | template | `GET /api/v1/products/prod_tail` | 40/40 | 2.54 → 2.53 | 3.05 → 3.03 | -0.02 | 669.0 | 0.20921 | no |
| latency | template | `POST /api/v1/orders` | 50/50 | 0.00 → 0.00 | 0.55 → 0.53 | -0.01 | 1146.5 | 0.40445 | no |
| latency | template | `POST /api/v1/orders/{id_1}/cancel` | 10/10 | 0.00 → 0.00 | 0.52 → 0.51 | -0.00 | 43.0 | 0.51843 | no |
| latency | template | `POST /api/v1/orders/{id_1}/pay` | 20/20 | 0.00 → 0.00 | 0.55 → 0.53 | -0.01 | 188.0 | 0.71497 | no |

## Classified Noise Fields

- `$.cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=46)
- `$.items[*].cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=46)
- `$.items[*].meta.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=46)
- `$.items[*].paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=46)
- `$.meta.epoch_ms` — unix timestamp pattern (regex/keyword, confidence 0.95, samples=150, distinct=101)
- `$.meta.request_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=132)
- `$.meta.trace_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.next_cursor` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=1)
- `$.paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=64)

Dynamic headers: `date`, `etag`, `x-request-id`, `x-runtime`, `x-trace-id`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
