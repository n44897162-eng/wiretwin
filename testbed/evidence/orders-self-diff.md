# WireTwin Semantic Regression Report

- **Session**: `orders` (sess_71d55a4cc2cccbab)
- **Target A (baseline)**: `http://127.0.0.1:19114`
- **Target B (candidate)**: `http://127.0.0.1:19115`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T13:02:24Z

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
| Noise-classified differences masked | 124 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635744612` | `1798635744616` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"b71a04eb-efc5-43dd-9921-4a0a2350badd"` | `"44fbd1cf-180d-4340-86a6-0d44f0996587"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:02:24.6127668Z"` | `"2026-12-30T13:02:24.6160723Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"36294da9-89d5-4e9d-8d83-be9b4358a5e1"` | `"15d9b15c-7124-490c-b614-7d1753f97a68"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"3033e995-fd54-483e-a8c2-2b9a6f457aa8\""]` | `["\"0a8eed33-edaf-4954-8d92-bd78ee702842\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["a4fb8c86-d700-40ee-8b14-2c700eba2bd9"]` | `["d29d52eb-608c-4acd-a3fd-d53980b2b296"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.45"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["1df9086d-fe40-461e-818d-90cc8834c630"]` | `["cb1992cd-b376-46ee-84b3-4ac37cf1a071"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635744618` | `1798635744621` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"ab6a3778-36f6-4545-92ab-fec294cbf2cf"` | `"8b13cfc7-72cb-4ae2-a761-0aa2806ab548"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:02:24.6186303Z"` | `"2026-12-30T13:02:24.6211722Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"d8f229e4-320f-4da4-aa9b-54a8641a30c6"` | `"55a1e240-e132-4ad0-aacf-6a2e6854b740"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"0c77e546-2b69-433e-8e76-324a7323f375\""]` | `["\"26389f35-2bbf-4893-b98e-62e879c5b115\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["1d6e6fda-df25-40bd-bcb0-f48e37556d8d"]` | `["c19baa2b-2c79-442b-aca2-484de9d9df83"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.35"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["769e792f-4ed0-448d-b3bf-2ea6f7a720ef"]` | `["af288084-6650-4526-92fb-6224b0f669fe"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635744623` | `1798635744626` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"b0629674-95c8-41dc-9fe0-31924f1aef93"` | `"85e90768-c56b-4aeb-86c0-b4609422e086"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:02:24.6235894Z"` | `"2026-12-30T13:02:24.6261767Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"94c349c9-3df3-4fe5-bf93-904055261630"` | `"07863837-7725-45da-9677-0fc1b35f5751"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"e2f6fbef-8900-4f55-86d2-559e376839bb\""]` | `["\"27d19369-ce4b-4e91-93b4-f63e5149398e\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["998d343c-7dc6-4fbb-af99-c6ade2d71415"]` | `["196239de-e540-424e-9978-ee1dbf30245e"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.45"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["e52dd625-fdfb-45dc-93cf-453800e15edc"]` | `["47901835-0562-41cc-b260-5bc95a14fbc4"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635744628` | `1798635744631` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"1a118cd6-bf72-441b-8f52-0f872753acc7"` | `"2ab7a24a-69e1-4a8a-9aa5-32bad5a8b95a"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:02:24.6289909Z"` | `"2026-12-30T13:02:24.6317331Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"5d5e8351-ab74-4976-a5d3-c1309d0a2544"` | `"ca8b6eec-c584-437f-91b6-72eb34d2a6f1"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"91b16361-bbaf-4f10-850b-32dac4393a7c\""]` | `["\"b6402440-7fc9-42e9-9383-362a99a86c12\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["2c10f178-b9d8-4e9b-944e-670753ff7151"]` | `["9919e09b-6167-4221-84c1-d8a3fb11fcc9"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.45"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["9a8bc318-3a6b-46b1-a3d8-247fc05b13e8"]` | `["fae9f004-d9de-4cbc-85a6-3e926c83410c"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.created_at` | `"2026-12-30T13:02:24.6322368Z"` | `"2026-12-30T13:02:24.6337998Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.epoch_ms` | `1798635744632` | `1798635744633` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.request_id` | `"9de899d6-aaaf-4dea-9a77-9359ad85ec85"` | `"e3371a5f-9060-4942-80dd-bf5846a994b6"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-30T13:02:24.6322368Z"` | `"2026-12-30T13:02:24.6337998Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.trace_id` | `"30573fcc-2887-4a12-ae85-976a95113351"` | `"3cb5a662-f5de-4167-b6b0-6e033194b978"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.updated_at` | `"2026-12-30T13:02:24.6322368Z"` | `"2026-12-30T13:02:24.6337998Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:Etag` | `["\"32007cb8-9814-42cf-9f2c-17780a58f540\""]` | `["\"f1c696ef-1368-4bd0-89d7-ec56b3f2d98f\""]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Request-Id` | `["afb58196-de9d-499e-a4ae-9d23906cf680"]` | `["5ca05119-2c62-4e66-ac85-4b7e047560b4"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Runtime` | `["0.15"]` | `["0.35"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Trace-Id` | `["fbf0ef4f-b779-47cc-9a4d-6f61e9e58db5"]` | `["7d2bc5a8-d339-4ad3-a958-3b1ae406a2c6"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.created_at` | `"2026-12-30T13:02:24.6322368Z"` | `"2026-12-30T13:02:24.6337998Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.epoch_ms` | `1798635744633` | `1798635744634` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.request_id` | `"8699d981-3f7c-4826-a3d9-67343e01553e"` | `"1233d8d9-8f28-4f43-8098-e2e3434009ab"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.timestamp` | `"2026-12-30T13:02:24.6337998Z"` | `"2026-12-30T13:02:24.6343194Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.trace_id` | `"2ce1b49c-26ed-4cf1-9e56-e5d8ab341a4e"` | `"4e0e2719-57cf-4f36-b092-90d075f41228"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.updated_at` | `"2026-12-30T13:02:24.6322368Z"` | `"2026-12-30T13:02:24.6337998Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:Etag` | `["\"e9748146-dc28-4d09-86b0-ceb6ecfc21c2\""]` | `["\"40c0171a-aa74-44bf-985e-33edb0b8abe2\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Request-Id` | `["cd1145ca-7d37-4c39-9cfe-7521fd156329"]` | `["37f0b96a-b497-46ee-b2ed-afbc0528ee8f"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Trace-Id` | `["d9912f02-c2c6-449d-a66e-1ae1af14a103"]` | `["11247c22-bc56-4cd7-9483-e6bb16229f2e"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.created_at` | `"2026-12-30T13:02:24.6322368Z"` | `"2026-12-30T13:02:24.6337998Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.request_id` | `"13a6dfec-e033-4dd3-ba66-72209a42cd1c"` | `"0a2dedfa-8bf1-44cf-bd76-00a44929297a"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.trace_id` | `"017979f3-64e1-493c-a2d0-42447f7ee5a0"` | `"a51564a7-e64b-47d9-9a3f-75237bdc2b69"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:Etag` | `["\"4867d161-fd87-47c8-a5d3-c25576cab53f\""]` | `["\"7d6004bb-428d-4112-9129-91bd0239f9d9\""]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Request-Id` | `["438953aa-eba2-4d93-bc36-127b1481d2ab"]` | `["18772228-83f8-4b92-ad2b-9cf457896635"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Trace-Id` | `["d48b0d9c-074c-4f83-be7e-b42a14151a57"]` | `["6fad0207-1f7f-4aa0-8820-d343b52e5d12"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.created_at` | `"2026-12-30T13:02:24.6348357Z"` | `"2026-12-30T13:02:24.635343Z"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.epoch_ms` | `1798635744634` | `1798635744635` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.request_id` | `"18f4e536-8a5e-4722-a03a-f4a66a637473"` | `"654dc2d2-daf0-49c4-bc98-076fd5a3e7ad"` |

_64 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | concrete | `GET /api/v1/orders/ord_1001` | 10/10 | 0.00 → 0.26 | 0.54 → 0.58 | +0.05 | 48.0 | 0.90122 | no |
| latency | concrete | `GET /api/v1/orders/ord_1002` | 10/10 | 0.00 → 0.00 | 0.52 → 0.52 | -0.00 | 45.0 | 0.65483 | no |
| latency | concrete | `POST /api/v1/orders/ord_1001/pay` | 10/10 | 0.00 → 0.00 | 0.55 → 0.52 | -0.03 | 47.0 | 0.82451 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/cancel` | 10/10 | 0.00 → 0.00 | 0.52 → 0.54 | +0.03 | 45.0 | 0.65483 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/pay` | 10/10 | 0.00 → 0.00 | 0.52 → 0.56 | +0.05 | 42.0 | 0.45620 | no |
| latency | template | `GET /api/v1/orders` | 10/10 | 0.51 → 0.26 | 0.52 → 0.82 | +0.30 | 48.5 | 0.93841 | no |
| latency | template | `GET /api/v1/orders/{id_1}` | 20/20 | 0.00 → 0.00 | 0.53 → 0.53 | -0.00 | 196.5 | 0.92410 | no |
| latency | template | `GET /api/v1/products/prod_tail` | 40/40 | 2.54 → 2.54 | 2.86 → 2.75 | -0.11 | 751.5 | 0.64416 | no |
| latency | template | `POST /api/v1/orders` | 50/50 | 0.25 → 0.00 | 0.54 → 0.52 | -0.02 | 853.0 | 0.00120 | no |
| latency | template | `POST /api/v1/orders/{id_1}/cancel` | 10/10 | 0.00 → 0.00 | 0.52 → 0.54 | +0.03 | 45.0 | 0.65483 | no |
| latency | template | `POST /api/v1/orders/{id_1}/pay` | 20/20 | 0.00 → 0.00 | 0.54 → 0.54 | -0.01 | 174.5 | 0.40419 | no |

## Classified Noise Fields

- `$.cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=44)
- `$.items[*].cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=44)
- `$.items[*].meta.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=44)
- `$.items[*].paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=44)
- `$.meta.epoch_ms` — unix timestamp pattern (regex/keyword, confidence 0.95, samples=150, distinct=102)
- `$.meta.request_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=133)
- `$.meta.trace_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.next_cursor` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=1)
- `$.paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=61)

Dynamic headers: `date`, `etag`, `x-request-id`, `x-runtime`, `x-trace-id`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
