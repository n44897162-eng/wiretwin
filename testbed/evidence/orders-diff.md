# WireTwin Semantic Regression Report

- **Session**: `orders` (sess_2a64e50c5d2cf2b3)
- **Target A (baseline)**: `http://127.0.0.1:19106`
- **Target B (candidate)**: `http://127.0.0.1:19107`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-31T02:18:37Z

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
| Tool call schema drifts | 0 |
| Finish reason changes | 0 |
| Token inflations | 0 |
| Noise-classified differences masked | 127 |
| CI exit code | `1` |

## Active Regressions

| Badge | Exchange | Field / Scope | A | B | Detail |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `[LATENCY ↑]` | latency | `latency:p95:GET /api/v1/products/prod_tail` | `3.5` | `48.69` | P95 latency increased by +45.2ms (A 3.5ms → B 48.7ms, p=0.0000, n=40/40) |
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
| `[FIELD ADDED]` | #11 `POST /api/v1/orders/ord_1002/pay` | `$.customer_id` | `∅` | `"__wt_id_hm_626e56f12aec78ee2f5be670e4f5768e__"` | field added in B |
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
| `[SCHEMA BREAK]` | #15 `GET /api/v1/orders` | `$.items[id=__wt_id_ord_1001__]` | `{"created_at":"2026-12-31T02:18:35.9491306Z","currency":"CNY","customer_id":"__wt_id_hm_626e56f12aec78ee2f5be670e4f5768e__","id":"__wt_id_ord_1001__","items":[{"id":"__wt_id_item_1001_1__","product_id":"__wt_id_prod_bund…` | `∅` | array element missing in B (primary key id=__wt_id_ord_1001__) |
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
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798683515746` | `1798683515795` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"282b30cf-d16d-467a-abfb-744d659fcc6d"` | `"c0ad1d11-170b-48cd-af73-01a430046cb5"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T02:18:35.7462948Z"` | `"2026-12-31T02:18:35.7951618Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"171eda34-4951-43ed-87a9-8586f2dea53d"` | `"844c9192-c8a4-41b7-9eb4-a00cf1538cc0"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"9e77cfdf-0345-4f66-a191-321675b9a4cf\""]` | `["\"78599a6c-e7c6-46f9-9f3a-8a086bda2ccf\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["c5c1383e-fc4c-4cc4-aa46-146dd702d824"]` | `["3479d3c4-f58a-43f3-845a-8f8537fd0eb6"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.35"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["45bb7e1a-f97b-4905-b955-2b71d22d6ab7"]` | `["63844b5c-938f-49b9-9449-d92cd384f23a"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798683515798` | `1798683515846` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"d4bd89cb-7fed-4da5-afe8-4c96609976b7"` | `"e41dc698-4f3d-4937-ab74-de96e7e08fa1"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T02:18:35.7985552Z"` | `"2026-12-31T02:18:35.8462333Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"fd2b2499-be06-4753-8f0f-418aa9dae14f"` | `"60f1522c-3aa8-4c4b-9bb7-d408dec437ab"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"17e49fbb-9b26-49f6-902b-b8fcb227935c\""]` | `["\"fe3d5dc3-eaf5-4446-984e-4413306b633c\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["7b714058-cb7a-44b7-93fc-fdabc6620f44"]` | `["e8e094aa-ca40-469f-9131-d3b7c163c6c4"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.25"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["79461943-3524-4d81-a72f-701de474457a"]` | `["df992338-1549-41f5-bb46-787fbb963cad"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798683515849` | `1798683515897` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"90af82ec-508e-4d24-8afd-2c8ac74df0e1"` | `"c14eaf41-7c1d-43da-ad51-5d62c203ee94"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T02:18:35.8492683Z"` | `"2026-12-31T02:18:35.8971332Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"dffb4bd9-cb78-4485-940a-684d25f010b5"` | `"4835cf57-d69e-4656-a641-55bb918a2d88"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"8afb7877-9f02-4cf8-8e4f-321f5f56999a\""]` | `["\"970df980-b6b7-4c61-b86b-731b9ca61d7d\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["00458b86-d547-46bf-b871-9b65a2715636"]` | `["cd5bef7c-2f5b-45ec-927a-bfac856b6e6d"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.15"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["873ee738-d762-435d-aded-56215195d8e0"]` | `["63e1496d-83cd-43c3-aa78-7cf471a7ee0e"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798683515899` | `1798683515947` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"5537cf6e-73ba-4c94-bf88-409991cb389a"` | `"c42438ef-854e-4abc-b2da-a496e841cada"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T02:18:35.8997989Z"` | `"2026-12-31T02:18:35.9476916Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"7415ac4d-3719-4aeb-bb9e-a729f9a9f887"` | `"e7deb338-16c1-4e79-982e-516ef75625de"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"527af4b3-e3d7-492b-982e-2384eeb05fcf\""]` | `["\"59bbb00c-a37f-4021-8f25-314b2d8b64f3\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["e5eb3912-8345-4aec-817b-13aa80cc8dcb"]` | `["78431c0c-29e0-457d-b79a-aa5e6e38faf6"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.15"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["dc288a22-3dde-4a7f-90b9-9169a410c7f2"]` | `["0623aeb4-ba36-438b-8ed9-006f43a5bcc3"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.created_at` | `"2026-12-31T02:18:35.9491306Z"` | `"2026-12-31T02:18:35.9501944Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.epoch_ms` | `1798683515949` | `1798683515950` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.request_id` | `"56b667a1-b0a0-45ca-865a-c7e6ef106364"` | `"79dc08b1-8961-4c0f-a852-49b781e3c4c9"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-31T02:18:35.9491306Z"` | `"2026-12-31T02:18:35.9501944Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.trace_id` | `"0582bacf-3f10-4598-a1d7-05ab26f55bb6"` | `"0d8e6538-41e1-484f-b1e9-4919340a7c9b"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.updated_at` | `"2026-12-31T02:18:35.9491306Z"` | `"2026-12-31T02:18:35.9501944Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:Etag` | `["\"a70609b8-65d8-4e8a-8a99-44282b2b57a7\""]` | `["\"4f83a7c0-0bb6-4771-b717-f194ca8d18a4\""]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Request-Id` | `["267d021c-b92b-4e66-b975-53183962c9cc"]` | `["57c2f89a-d40f-4bdf-b9d1-e28c93525523"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Trace-Id` | `["9f7cbbe9-d6d7-4601-b87e-10c1d45b4741"]` | `["cc46d2d9-8993-48c7-b471-135b53f4e445"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.created_at` | `"2026-12-31T02:18:35.9491306Z"` | `"2026-12-31T02:18:35.9501944Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.request_id` | `"607be807-73a6-46a7-95de-0e1d4cf4376a"` | `"dee28150-6bec-40c7-be42-5ce0de2ac70f"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.trace_id` | `"82ed5634-dcbc-4686-af3e-e92a3e9d84fc"` | `"33efda72-d443-42e2-bfaa-e300ceaa3c6b"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.updated_at` | `"2026-12-31T02:18:35.9491306Z"` | `"2026-12-31T02:18:35.9501944Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:Etag` | `["\"9aa2fa4c-8408-4641-b8ce-2cbee326b236\""]` | `["\"4be1ffb4-f9e6-413e-a092-ad80e9ccf68b\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Request-Id` | `["f17f1c9d-b85f-44fb-a5f3-af8bfc3dcc53"]` | `["8a704d8d-2d30-4013-aa8f-1e84625dfa2c"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Trace-Id` | `["6730dd6c-2d48-4423-a896-a8c7c58ff7aa"]` | `["0d3424d1-9b8e-47aa-8968-f3f54ac721f2"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.created_at` | `"2026-12-31T02:18:35.9491306Z"` | `"2026-12-31T02:18:35.9501944Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.request_id` | `"941935d8-ec42-42b8-acf3-c08d18ea5054"` | `"dc246650-3c84-46e3-bba5-d82a8d6a9e46"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.trace_id` | `"43839ca1-99a8-4c21-8a0c-f20d7dc59dc6"` | `"2616a7e0-ad4e-41e4-874e-717de2e114ae"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:Etag` | `["\"5c467a89-991d-4f51-b1c7-c64f5eae2a36\""]` | `["\"f69dbc94-bb89-45fb-85ba-f63536f402b1\""]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Request-Id` | `["e1db17ac-a4eb-4c73-8d98-dfbe3419365b"]` | `["f4c0bcaf-431e-4d6d-843b-367f5200208e"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Trace-Id` | `["c74f7259-3681-48c0-937a-3df0220fe543"]` | `["ae6fee14-b1e3-4250-9a3c-d9fe0f16980e"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.created_at` | `"2026-12-31T02:18:35.9512256Z"` | `"2026-12-31T02:18:35.9517423Z"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.request_id` | `"cba66e74-8deb-4747-afa6-5862ac0eebf0"` | `"230aa3d9-6fad-4768-9354-e6e8e9fdfa22"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-31T02:18:35.9512256Z"` | `"2026-12-31T02:18:35.9517423Z"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.trace_id` | `"1d8e684f-f8c4-4a83-ae77-fdb7609b59b7"` | `"b2c1de42-0201-4a47-ad28-591bfe235841"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.updated_at` | `"2026-12-31T02:18:35.9512256Z"` | `"2026-12-31T02:18:35.9517423Z"` |

_67 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | concrete | `GET /api/v1/orders/ord_1001` | 10/10 | 0.00 → 0.00 | 0.52 → 0.29 | -0.23 | 37.0 | 0.21429 | no |
| latency | concrete | `GET /api/v1/orders/ord_1002` | 10/10 | 0.00 → 0.00 | 0.31 → 0.53 | +0.22 | 46.0 | 0.67041 | no |
| latency | concrete | `POST /api/v1/orders/ord_1001/pay` | 10/10 | 0.00 → 0.00 | 0.52 → 0.28 | -0.24 | 39.5 | 0.27956 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/cancel` | 10/10 | 0.00 → 0.00 | 0.51 → 0.52 | +0.00 | 43.0 | 0.51843 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/pay` | 10/10 | 0.00 → 0.00 | 0.52 → 0.52 | -0.00 | 45.0 | 0.65483 | no |
| latency | template | `GET /api/v1/orders` | 10/10 | 0.51 → 0.51 | 0.79 → 0.54 | -0.25 | 47.0 | 0.84892 | no |
| latency | template | `GET /api/v1/orders/{id_1}` | 20/20 | 0.00 → 0.00 | 0.53 → 0.53 | -0.00 | 181.5 | 0.48588 | no |
| latency | template | `GET /api/v1/products/prod_tail` | 40/40 | 2.81 → 47.93 | 3.50 → 48.69 | +45.19 | 0.0 | 0.00000 | **yes** |
| latency | template | `POST /api/v1/orders` | 50/50 | 0.00 → 0.00 | 0.64 → 0.54 | -0.10 | 1244.5 | 0.96825 | no |
| latency | template | `POST /api/v1/orders/{id_1}/cancel` | 10/10 | 0.00 → 0.00 | 0.51 → 0.52 | +0.00 | 43.0 | 0.51843 | no |
| latency | template | `POST /api/v1/orders/{id_1}/pay` | 20/20 | 0.00 → 0.00 | 0.52 → 0.51 | -0.01 | 169.0 | 0.25921 | no |

## Classified Noise Fields

- `$.cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=49)
- `$.items[*].cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=49)
- `$.items[*].meta.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=49)
- `$.items[*].paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=49)
- `$.meta.epoch_ms` — unix timestamp pattern (regex/keyword, confidence 0.95, samples=150, distinct=100)
- `$.meta.request_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=128)
- `$.meta.trace_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.next_cursor` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=1)
- `$.paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=66)

Dynamic headers: `date`, `etag`, `x-request-id`, `x-runtime`, `x-trace-id`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
