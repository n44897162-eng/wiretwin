# WireTwin Semantic Regression Report

- **Session**: `orders` (sess_5e603301fb9e9cfe)
- **Target A (baseline)**: `http://127.0.0.1:19106`
- **Target B (candidate)**: `http://127.0.0.1:19107`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T08:50:14Z

## Regression Summary

| Metric | Value |
| :--- | ---: |
| Regression health score | **0 / 100** |
| Active regressions | **32** |
| Breaking changes | 24 |
| Type drifts | 13 |
| Schema breaks | 8 |
| Value changes | 2 |
| Status changes | 1 |
| Latency regressions | 1 |
| TTFT regressions | 0 |
| Noise-classified differences masked | 127 |
| CI exit code | `1` |

## Active Regressions

| Badge | Exchange | Field / Scope | A | B | Detail |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `[LATENCY ↑]` | latency | `latency:p95:GET /api/v1/products/prod_tail` | `3.3` | `48.73` | P95 latency increased by +45.4ms (A 3.3ms → B 48.7ms, p=0.0000, n=40/40) |
| `[TYPE DRIFT]` | #5 `POST /api/v1/orders` | `$.price` | `129.5` | `"129.50"` | type drift: number → string |
| `[SCHEMA BREAK]` | #5 `POST /api/v1/orders` | `$.shipping.zip` | `"200000"` | `∅` | field missing in B |
| `[TYPE DRIFT]` | #6 `GET /api/v1/orders/ord_1001` | `$.price` | `129.5` | `"129.50"` | type drift: number → string |
| `[SCHEMA BREAK]` | #6 `GET /api/v1/orders/ord_1001` | `$.shipping.zip` | `"200000"` | `∅` | field missing in B |
| `[TYPE DRIFT]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.price` | `129.5` | `"129.50"` | type drift: number → string |
| `[SCHEMA BREAK]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.shipping.zip` | `"200000"` | `∅` | field missing in B |
| `[TYPE DRIFT]` | #8 `POST /api/v1/orders` | `$.price` | `99` | `"99.00"` | type drift: integer → string |
| `[TYPE DRIFT]` | #9 `GET /api/v1/orders/ord_1002` | `$.price` | `99` | `"99.00"` | type drift: integer → string |
| `[TYPE DRIFT]` | #10 `POST /api/v1/orders/ord_1002/cancel` | `$.price` | `99` | `"99.00"` | type drift: integer → string |
| `[FIELD ADDED]` | #11 `POST /api/v1/orders/ord_1002/pay` | `$.currency` | `∅` | `"CNY"` | field added in B |
| `[FIELD ADDED]` | #11 `POST /api/v1/orders/ord_1002/pay` | `$.customer_id` | `∅` | `"__wt_id_hm_e2d00612209f70f2a65846477033ec01__"` | field added in B |
| `[SCHEMA BREAK]` | #11 `POST /api/v1/orders/ord_1002/pay` | `$.error` | `"order_cancelled"` | `∅` | field missing in B |
| `[FIELD ADDED]` | #11 `POST /api/v1/orders/ord_1002/pay` | `$.id` | `∅` | `"__wt_id_ord_1002__"` | field added in B |
| `[FIELD ADDED]` | #11 `POST /api/v1/orders/ord_1002/pay` | `$.items` | `∅` | `[{"id":"__wt_id_item_1002_1__","product_id":"__wt_id_prod_tail__","qty":1,"subtotal":99,"unit_price":99}]` | field added in B |
| `[SCHEMA BREAK]` | #11 `POST /api/v1/orders/ord_1002/pay` | `$.message` | `"cancelled orders cannot be paid"` | `∅` | field missing in B |
| `[FIELD ADDED]` | #11 `POST /api/v1/orders/ord_1002/pay` | `$.price` | `∅` | `"99.00"` | field added in B |
| `[FIELD ADDED]` | #11 `POST /api/v1/orders/ord_1002/pay` | `$.shipping` | `∅` | `{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"}` | field added in B |
| `[FIELD ADDED]` | #11 `POST /api/v1/orders/ord_1002/pay` | `$.status` | `∅` | `"paid"` | field added in B |
| `[STATUS CHANGE]` | #11 `POST /api/v1/orders/ord_1002/pay` | `status` | `409` | `200` | status code changed: 409 → 200 |
| `[TYPE DRIFT]` | #12 `POST /api/v1/orders` | `$.price` | `99` | `"99.00"` | type drift: integer → string |
| `[TYPE DRIFT]` | #13 `POST /api/v1/orders` | `$.price` | `99` | `"99.00"` | type drift: integer → string |
| `[SCHEMA BREAK]` | #13 `POST /api/v1/orders` | `$.shipping.zip` | `"200000"` | `∅` | field missing in B |
| `[TYPE DRIFT]` | #14 `POST /api/v1/orders` | `$.price` | `129.5` | `"129.50"` | type drift: number → string |
| `[SCHEMA BREAK]` | #15 `GET /api/v1/orders` | `$.items[id=__wt_id_ord_1001__]` | `{"created_at":"2026-12-30T08:50:12.2002431Z","currency":"CNY","customer_id":"__wt_id_hm_e2d00612209f70f2a65846477033ec01__","id":"__wt_id_ord_1001__","items":[{"id":"__wt_id_item_1001_1__","product_id":"__wt_id_prod_bund…` | `∅` | array element missing in B (primary key id=__wt_id_ord_1001__) |
| `[TYPE DRIFT]` | #15 `GET /api/v1/orders` | `$.items[id=__wt_id_ord_1002__].price` | `99` | `"99.00"` | type drift: integer → string |
| `[VALUE CHANGE]` | #15 `GET /api/v1/orders` | `$.items[id=__wt_id_ord_1002__].status` | `"cancelled"` | `"paid"` | value changed: cancelled → paid |
| `[TYPE DRIFT]` | #15 `GET /api/v1/orders` | `$.items[id=__wt_id_ord_1003__].price` | `99` | `"99.00"` | type drift: integer → string |
| `[TYPE DRIFT]` | #15 `GET /api/v1/orders` | `$.items[id=__wt_id_ord_1004__].price` | `99` | `"99.00"` | type drift: integer → string |
| `[SCHEMA BREAK]` | #15 `GET /api/v1/orders` | `$.items[id=__wt_id_ord_1004__].shipping.zip` | `"200000"` | `∅` | field missing in B |
| `[TYPE DRIFT]` | #15 `GET /api/v1/orders` | `$.items[id=__wt_id_ord_1005__].price` | `129.5` | `"129.50"` | type drift: number → string |
| `[VALUE CHANGE]` | #15 `GET /api/v1/orders` | `$.total` | `5` | `4` | numeric value changed: 5 → 4 |

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798620611997` | `1798620612046` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"5c2305c4-3219-4bb2-8a06-eaa713a66188"` | `"a2d9c6ed-1bf8-492b-bac8-d3bf87663273"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T08:50:11.997763Z"` | `"2026-12-30T08:50:12.0466941Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"859545cc-891a-4553-b6b1-a81a2064ba97"` | `"2f19c149-b393-4a0c-bb66-7d6534064f8f"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Date` | `["Wed, 30 Dec 2026 08:50:11 GMT"]` | `["Wed, 30 Dec 2026 08:50:12 GMT"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"05b70caa-f4f4-4183-948e-28164f9cff7a\""]` | `["\"8066a68c-5c67-4a56-acf2-6d032e795802\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["c9382695-9e75-4db3-8b57-1b43111c1f02"]` | `["c8186743-43b1-4280-b5fe-688054526f4d"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.25"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["72f833b0-db01-4319-a960-301ec8d4d002"]` | `["68b64019-59c5-4a09-9b05-e85b619bd1e1"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798620612049` | `1798620612097` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"bd8a0c26-c8d7-4f0e-af8b-f27f7760f959"` | `"cb9aab2d-e7db-4795-a16c-61d68322b04c"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T08:50:12.0493669Z"` | `"2026-12-30T08:50:12.0977834Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"064e7ec2-cc9b-4454-832c-bae9e75ec143"` | `"af4d9606-0cf9-45d9-83a9-8e496052a272"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"531bed4b-1d5c-4d82-b51b-f6ae3282569e\""]` | `["\"8e325eb0-f321-4fda-b64b-02b4c2a2ea6e\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["85507071-5d11-4ff0-80d1-87cab03027ba"]` | `["205d2619-26ff-4161-885e-0089763f3fd4"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.35"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["faad17bd-258c-4679-a9c7-8fe69e310a86"]` | `["f9bd448a-d3cc-4ed1-b305-61fd70f7f08a"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798620612100` | `1798620612148` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"1478e612-d93d-4516-a3c0-6d29adc4ae86"` | `"04bc5221-848d-4df5-aa18-68ba0fd337b1"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T08:50:12.1004715Z"` | `"2026-12-30T08:50:12.1480586Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"1823ab3f-380b-423f-832c-45e0fd627655"` | `"991563ba-20e8-4a90-8551-d78811bebd78"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"fa6950f5-bdbc-4b71-9b65-d735035daf79\""]` | `["\"2b2c3ae9-261c-4e8b-b369-409be43363c7\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["3cf80300-1d5d-4a07-86ae-eddd26249465"]` | `["1dba6dbe-499b-4b66-9dc3-ee908bd37d90"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.35"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["2be5d74b-606e-4428-8c2e-b6bdf8cb156a"]` | `["8a9d9589-1cfd-4ef8-866c-6c48b87cd825"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798620612151` | `1798620612199` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"27e548e8-90b2-4fb4-b4cb-4bad0c3bb13a"` | `"70072f7c-32b1-4a13-a935-647f46a2cc6a"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T08:50:12.1513491Z"` | `"2026-12-30T08:50:12.1990554Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"cf8cbdc7-ba9f-41d1-9767-6a3d171191c6"` | `"ee67647d-d59b-49d9-991d-51ec8ffd7992"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"f54ab6ec-332c-4503-bc32-81484ed70dd0\""]` | `["\"dce38acc-a5a4-4b7a-8c30-4739b9064e97\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["ad632ecb-bf90-4a00-b0df-0e8fcd96cfe6"]` | `["9c5a7867-8090-4c2f-a576-4f033829a115"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.35"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["96e5aac0-ef13-468e-b07f-0438149f732a"]` | `["fa1c9123-e3a8-4793-8eac-cdcb89089f8b"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.created_at` | `"2026-12-30T08:50:12.2002431Z"` | `"2026-12-30T08:50:12.20078Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.request_id` | `"287aebe9-ea8b-49f8-b6af-dacdab9f8cb2"` | `"b83815f9-ca63-4ac2-9d0a-13f8031b2823"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-30T08:50:12.2002431Z"` | `"2026-12-30T08:50:12.20078Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.trace_id` | `"28bd54e9-a1f5-499c-85f8-1ac5fd80e1fe"` | `"8e37aeda-ede9-4d5e-afa6-8b175a3b3a7e"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.updated_at` | `"2026-12-30T08:50:12.2002431Z"` | `"2026-12-30T08:50:12.20078Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:Etag` | `["\"f77400fb-91ce-4ae0-a422-1a91eca3699b\""]` | `["\"242bc4a0-c8f0-4d9f-8a5d-f6baa1b51598\""]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Request-Id` | `["8dbb9dff-04ca-4019-9b41-623e38bdb71b"]` | `["d108497b-6411-4e88-ba67-572e771b8a53"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Runtime` | `["0.45"]` | `["0.15"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Trace-Id` | `["b03dbe3e-af38-4dfb-994d-69fc8543d4ed"]` | `["fa0fcc8e-c547-43dc-82a7-5cc2cadfa366"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.created_at` | `"2026-12-30T08:50:12.2002431Z"` | `"2026-12-30T08:50:12.20078Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.request_id` | `"7fe29879-580b-4283-b0fd-6bf00eedb3f5"` | `"b2f9b0c4-edf6-41b4-8d0a-f2ef6470235d"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.timestamp` | `"2026-12-30T08:50:12.2012891Z"` | `"2026-12-30T08:50:12.2018023Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.trace_id` | `"6d62f610-41b4-498b-9a9b-d55ba4bd830f"` | `"4ad550a9-734d-47d6-af0e-6ce55d3f9341"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.updated_at` | `"2026-12-30T08:50:12.2002431Z"` | `"2026-12-30T08:50:12.20078Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:Etag` | `["\"7a5a35d9-eaea-47b5-b280-857d575479f6\""]` | `["\"354e59e0-a83a-453b-a80e-d791e11d6c8b\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Request-Id` | `["ba42941d-7dc6-4a86-b117-092b93359bed"]` | `["c09574fb-4d50-435b-8c52-3ab45c3937a2"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Trace-Id` | `["81b1b714-4b07-4824-8c59-4f18d3929e15"]` | `["5c9f9164-dadb-45cf-bcca-8108726295d3"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.created_at` | `"2026-12-30T08:50:12.2002431Z"` | `"2026-12-30T08:50:12.20078Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.request_id` | `"5f82e60a-2361-435a-959f-f87fa9c60dba"` | `"76d2ab02-2338-4917-b683-cfb7236e6dff"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.trace_id` | `"eb160869-0e5d-4d4d-a1ad-49875e7ef141"` | `"caaf8add-be41-4b2d-93ea-60f26dbc078b"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:Etag` | `["\"3eecf0b8-ccd5-4d69-bc5e-c854b94d0679\""]` | `["\"80feb9ea-1e67-4f2c-a1f9-a3ee412f991c\""]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Request-Id` | `["d9d7a397-0bd2-498f-b46a-752f64a6e043"]` | `["6135623a-ce90-4be6-95db-7f1ea79dc23f"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Trace-Id` | `["3ca6d9cc-f1c3-44fb-93c3-cd30560af804"]` | `["3c821076-0c15-4738-bbd3-df5d2e13f376"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.request_id` | `"4f69abe8-0616-4a24-aa04-ba124988d7cd"` | `"5860b775-2730-4661-a318-1f162d404ca4"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.trace_id` | `"4387ac39-d0bc-4b2e-a5ee-11060cd6e016"` | `"e6c03a14-cde7-476c-b3b7-02b3a2743bbc"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:Etag` | `["\"3d48e8d0-4a0a-44b4-bff7-e490a77eb0b6\""]` | `["\"1f5c72de-553d-4a0b-8222-86ea25798b92\""]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:X-Request-Id` | `["b7455f05-1b52-4ff6-8699-5ef2987803fe"]` | `["b4c9e20c-2d10-460a-82d9-9f82487599f4"]` |

_67 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | concrete | `GET /api/v1/orders/ord_1001` | 10/10 | 0.00 → 0.00 | 0.52 → 0.59 | +0.07 | 48.0 | 0.89416 | no |
| latency | concrete | `GET /api/v1/orders/ord_1002` | 10/10 | 0.00 → 0.00 | 0.51 → 0.58 | +0.07 | 42.0 | 0.50590 | no |
| latency | concrete | `POST /api/v1/orders/ord_1001/pay` | 10/10 | 0.00 → 0.00 | 0.52 → 0.52 | +0.00 | 46.0 | 0.75622 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/cancel` | 10/10 | 0.26 → 0.00 | 0.52 → 0.51 | -0.01 | 30.0 | 0.08370 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/pay` | 10/10 | 0.00 → 0.00 | 0.51 → 0.52 | +0.00 | 49.0 | 0.95688 | no |
| latency | template | `GET /api/v1/orders` | 10/10 | 0.51 → 0.51 | 0.53 → 0.80 | +0.28 | 46.0 | 0.78683 | no |
| latency | template | `GET /api/v1/orders/{id_1}` | 20/20 | 0.00 → 0.00 | 0.52 → 0.62 | +0.11 | 178.0 | 0.49477 | no |
| latency | template | `GET /api/v1/products/prod_tail` | 40/40 | 2.64 → 47.90 | 3.30 → 48.73 | +45.43 | 0.0 | 0.00000 | **yes** |
| latency | template | `POST /api/v1/orders` | 50/50 | 0.00 → 0.00 | 0.54 → 0.53 | -0.00 | 1135.5 | 0.36415 | no |
| latency | template | `POST /api/v1/orders/{id_1}/cancel` | 10/10 | 0.26 → 0.00 | 0.52 → 0.51 | -0.01 | 30.0 | 0.08370 | no |
| latency | template | `POST /api/v1/orders/{id_1}/pay` | 20/20 | 0.00 → 0.00 | 0.52 → 0.52 | +0.00 | 189.0 | 0.71813 | no |

## Classified Noise Fields

- `$.cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=49)
- `$.items[*].cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=49)
- `$.items[*].meta.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=49)
- `$.items[*].paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=49)
- `$.meta.epoch_ms` — unix timestamp pattern (regex/keyword, confidence 0.95, samples=150, distinct=103)
- `$.meta.request_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=139)
- `$.meta.trace_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.next_cursor` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=1)
- `$.paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=68)

Dynamic headers: `date`, `etag`, `x-request-id`, `x-runtime`, `x-trace-id`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
