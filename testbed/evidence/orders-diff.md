# WireTwin Semantic Regression Report

- **Session**: `orders` (sess_cda61feb9a8b76d1)
- **Target A (baseline)**: `http://127.0.0.1:19106`
- **Target B (candidate)**: `http://127.0.0.1:19107`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T11:27:37Z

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
| Noise-classified differences masked | 109 |
| CI exit code | `1` |

## Active Regressions

| Badge | Exchange | Field / Scope | A | B | Detail |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `[LATENCY ↑]` | latency | `latency:p95:GET /api/v1/products/prod_tail` | `3.2` | `48.15` | P95 latency increased by +44.9ms (A 3.2ms → B 48.2ms, p=0.0000, n=40/40) |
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
| `[FIELD ADDED]` | #11 `POST /api/v1/orders/ord_1002/pay` | `$.customer_id` | `∅` | `"__wt_id_hm_dd29d706f318e2fe815f884b324e677f__"` | field added in B |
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
| `[SCHEMA BREAK]` | #15 `GET /api/v1/orders` | `$.items[id=__wt_id_ord_1001__]` | `{"created_at":"2026-12-30T11:27:35.6551409Z","currency":"CNY","customer_id":"__wt_id_hm_dd29d706f318e2fe815f884b324e677f__","id":"__wt_id_ord_1001__","items":[{"id":"__wt_id_item_1001_1__","product_id":"__wt_id_prod_bund…` | `∅` | array element missing in B (primary key id=__wt_id_ord_1001__) |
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
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798630055453` | `1798630055501` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"4573ffa8-0724-444a-9d1d-ee55ab0b8910"` | `"7c5190dd-f0e3-4c24-805c-0a22b46a4962"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T11:27:35.4531481Z"` | `"2026-12-30T11:27:35.5017756Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"aad47238-d45a-408b-919e-74d37c42c9f9"` | `"56388d2a-447e-4d85-a9b3-7fe63a0203b2"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"e2ae2bc1-4d98-46f5-a5aa-5942abf392d5\""]` | `["\"3eb52004-904d-451e-821f-ce50f9cc99a7\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["acf937e7-b953-4458-961c-ae26b6593289"]` | `["63c90796-69d2-4a43-ad20-78aa1b2f5f8e"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.15"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["650533b0-9dec-4445-973e-1624c835d8ce"]` | `["2853127b-0bcf-4f88-9076-216b09479050"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798630055504` | `1798630055553` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"88f5f66e-50a5-48f9-8299-de94f8af542c"` | `"ece5840b-7dec-490b-933c-728e8d326b6e"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T11:27:35.5049972Z"` | `"2026-12-30T11:27:35.5530135Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"341fb576-c2e1-4895-b0f9-f15fce3b41c4"` | `"8bf3dfa1-88d2-4d8e-af02-c8e35d4c5709"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"ffd1850f-8201-4bbd-96a1-3c3912d17676\""]` | `["\"2ca70154-c425-46d2-831c-2fa6078849c3\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["340ddddf-0f23-44bb-8299-3bb0ea0eeeb8"]` | `["57c3550e-32fd-42ac-9d22-a16608a0023c"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.45"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["a9fd6f45-d23b-4141-84f4-9b026a7fc86e"]` | `["2f0c5a60-5888-4415-9339-2b1f8d6c8839"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798630055556` | `1798630055603` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"1eecf93e-0708-437e-b292-8f400542ea77"` | `"ce794eac-522e-4239-bfbb-ad02a269a155"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T11:27:35.5561715Z"` | `"2026-12-30T11:27:35.6039247Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"3decbb8e-a4de-419f-82c9-0eb9802cbff4"` | `"3d723400-4ccb-4bad-8b5a-b9a6097b58ea"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"a376958c-eabc-4476-b1ca-a212510d13a8\""]` | `["\"68e0d8e6-e0fe-403e-87b1-cfa20d83975f\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["fc90b8e7-96ad-41f4-a1d0-afb2b32497e0"]` | `["cd211b9b-b383-49b7-a76f-70c362f44721"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["95bb2347-05f0-4792-bb97-9539d4774117"]` | `["e460253a-2116-4306-b25f-f044de346322"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798630055607` | `1798630055654` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"cf0f7545-29f2-4075-a35d-9d81422d4b7d"` | `"2681e2f5-c072-4d96-a4c8-ed1a06821784"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T11:27:35.607008Z"` | `"2026-12-30T11:27:35.6545519Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"74af9966-2a5b-4999-93fe-7718051ba276"` | `"c45b9d68-038b-443d-9f7d-c94ca6cc2042"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"2f88307d-7c62-4b93-bc58-c3ff1f910789\""]` | `["\"ffa7efb2-627b-4532-80e2-cc3af33385ec\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["6ea371c6-57dc-4632-b1d9-91f1630d2fd3"]` | `["1b5b870f-12b0-4956-b197-eb1c77e6a15b"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.45"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["4b446ffd-f1ee-4b75-83ff-2575e8cf6de9"]` | `["d9aaa450-6336-4182-8432-395a89fa4b32"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.request_id` | `"2dd689f8-c995-4fea-a6e6-c24541e99dd8"` | `"6f1aef8c-8bf8-40af-8dbe-c320d70d759a"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.trace_id` | `"f162b0d1-7ca5-402d-b582-dd09677aaff3"` | `"6e9d4d2d-aec2-408b-8855-8a6a2925922d"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:Etag` | `["\"8db6a877-8e0f-4643-bc6a-3b717e0cafbb\""]` | `["\"c6f627b8-2666-46ed-a9d6-cd3ccd6bcab3\""]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Request-Id` | `["1d21724c-a871-4e73-9a2c-9b187f831c05"]` | `["0179fb1c-f0aa-413e-baf7-40c810fe1d4f"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Trace-Id` | `["0733f88c-2a9e-4e5e-aebe-ed6806257350"]` | `["b6ad6b03-15a2-4808-b899-23c70b7275ff"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.request_id` | `"2143ae0a-6a38-47fe-86da-c9e05e8f8a53"` | `"1673020c-dcab-435c-bcad-3329dea2b889"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.timestamp` | `"2026-12-30T11:27:35.6561856Z"` | `"2026-12-30T11:27:35.6567462Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.trace_id` | `"c67d473a-dd0c-445b-918c-55771d461685"` | `"6ac786cb-4f63-441a-bdad-68469b26d495"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:Etag` | `["\"881b78e0-ac9a-4711-9f00-ddc5dbf49179\""]` | `["\"2ccbaa48-2e6d-4f1c-b808-33f264649939\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Request-Id` | `["173dbb00-dbb0-4a55-be33-caa0490cafaf"]` | `["b29cd065-6526-4d7a-b328-7c124f14d392"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Runtime` | `["0.15"]` | `["0.35"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Trace-Id` | `["fa762ef8-bd5c-43e3-96a8-aa37f1a09455"]` | `["2ed15f55-7c58-418f-8db6-7b6b7a9f2a1d"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.request_id` | `"2c1442ab-2362-4c22-a150-1173fff43de6"` | `"e1b1e73c-fa80-42a4-8b73-70b3ef243677"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.trace_id` | `"e144d04d-f7b6-464f-a1e4-7f448cfdc772"` | `"3506935f-994a-4401-a503-cf7c27a5344b"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:Etag` | `["\"d87a7154-3695-47ec-b9e7-85dd9c311abf\""]` | `["\"89e98223-01b0-4e17-828b-e25deda7262a\""]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Request-Id` | `["2f4cbdb1-383c-4435-acd4-4f69d03755d5"]` | `["eb9afc59-efdf-45df-b9f6-05f115e072e9"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Trace-Id` | `["99e35fef-4e5f-4570-a520-b01e8feea697"]` | `["4b3272e7-c035-4b5c-b95a-423f51e1666e"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.request_id` | `"de5c04b6-892d-4ce9-b849-9e45a41fccb9"` | `"84d4a046-1b5e-4074-908d-8698c688fc5e"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.trace_id` | `"062d459a-a956-4ae5-883f-74c0518ed42e"` | `"a771be25-62b3-4a08-b22a-2a2b025af685"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:Etag` | `["\"1c50a171-0474-44d4-8cbe-2afd6e0467b2\""]` | `["\"cc33ffed-de8c-4bc4-ba41-27297ee479e8\""]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:X-Request-Id` | `["ab5ed7eb-8ee3-457e-ac29-098705adb954"]` | `["545a2278-0bc5-47f2-bc90-950dfade889d"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:X-Trace-Id` | `["d639e7c2-c606-45bd-b8d8-dcdd3219771d"]` | `["5532b66f-83f3-4d5f-8cff-87e9005f1473"]` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `$.meta.request_id` | `"8ad4b752-8c10-4ad6-ad5f-a07f89948466"` | `"e0b21b68-8731-46f5-81c9-8a2f0bac8765"` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `$.meta.trace_id` | `"58df3662-0dc3-444b-929d-3b9fe930b1a4"` | `"7a151271-f498-454f-945b-9bb6525e9120"` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `header:Etag` | `["\"0e2fb770-d4b9-4b17-b388-6a9608b39e85\""]` | `["\"7a548391-0955-4051-a401-9ddd2c2060d4\""]` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `header:X-Request-Id` | `["ba57addd-6a4e-4e94-92fb-9da6b4cdf0a4"]` | `["5f209e32-82d6-41c0-b4eb-9100c491e3eb"]` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `header:X-Trace-Id` | `["151666c9-af17-4d78-8dd8-dbe6941767dc"]` | `["05b9d032-52b3-44ec-9bcd-cd42b622945a"]` |
| `[NOISE MASKED]` | #10 `POST /api/v1/orders/ord_1002/cancel` | `$.cancelled_at` | `"2026-12-30T11:27:35.6577926Z"` | `"2026-12-30T11:27:35.658305Z"` |
| `[NOISE MASKED]` | #10 `POST /api/v1/orders/ord_1002/cancel` | `$.meta.epoch_ms` | `1798630055657` | `1798630055658` |

_49 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | concrete | `GET /api/v1/orders/ord_1001` | 10/10 | 0.00 → 0.00 | 0.52 → 0.55 | +0.03 | 46.5 | 0.77979 | no |
| latency | concrete | `GET /api/v1/orders/ord_1002` | 10/10 | 0.00 → 0.00 | 0.29 → 0.52 | +0.24 | 39.5 | 0.27956 | no |
| latency | concrete | `POST /api/v1/orders/ord_1001/pay` | 10/10 | 0.00 → 0.00 | 0.53 → 0.53 | -0.00 | 46.0 | 0.72805 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/cancel` | 10/10 | 0.26 → 0.00 | 0.52 → 0.28 | -0.23 | 32.5 | 0.11311 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/pay` | 10/10 | 0.00 → 0.00 | 0.28 → 0.52 | +0.24 | 33.0 | 0.10116 | no |
| latency | template | `GET /api/v1/orders` | 10/10 | 0.51 → 0.51 | 0.57 → 0.55 | -0.02 | 47.0 | 0.84898 | no |
| latency | template | `GET /api/v1/orders/{id_1}` | 20/20 | 0.00 → 0.00 | 0.52 → 0.53 | +0.01 | 174.0 | 0.36439 | no |
| latency | template | `GET /api/v1/products/prod_tail` | 40/40 | 2.67 → 47.78 | 3.20 → 48.15 | +44.95 | 0.0 | 0.00000 | **yes** |
| latency | template | `POST /api/v1/orders` | 50/50 | 0.00 → 0.00 | 0.58 → 0.53 | -0.04 | 1183.0 | 0.59355 | no |
| latency | template | `POST /api/v1/orders/{id_1}/cancel` | 10/10 | 0.26 → 0.00 | 0.52 → 0.28 | -0.23 | 32.5 | 0.11311 | no |
| latency | template | `POST /api/v1/orders/{id_1}/pay` | 20/20 | 0.00 → 0.00 | 0.52 → 0.52 | +0.00 | 160.5 | 0.16537 | no |

## Classified Noise Fields

- `$.cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=45)
- `$.items[*].cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=45)
- `$.items[*].meta.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=45)
- `$.items[*].paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=45)
- `$.meta.epoch_ms` — unix timestamp pattern (regex/keyword, confidence 0.95, samples=150, distinct=94)
- `$.meta.request_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=131)
- `$.meta.trace_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.next_cursor` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=1)
- `$.paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=65)

Dynamic headers: `date`, `etag`, `x-request-id`, `x-runtime`, `x-trace-id`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
