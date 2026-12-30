# WireTwin Semantic Regression Report

- **Session**: `orders` (sess_34da5170a140876c)
- **Target A (baseline)**: `http://127.0.0.1:19106`
- **Target B (candidate)**: `http://127.0.0.1:19107`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T13:32:53Z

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
| Noise-classified differences masked | 137 |
| CI exit code | `1` |

## Active Regressions

| Badge | Exchange | Field / Scope | A | B | Detail |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `[LATENCY ↑]` | latency | `latency:p95:GET /api/v1/products/prod_tail` | `3.16` | `48.38` | P95 latency increased by +45.2ms (A 3.2ms → B 48.4ms, p=0.0000, n=40/40) |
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
| `[FIELD ADDED]` | #11 `POST /api/v1/orders/ord_1002/pay` | `$.customer_id` | `∅` | `"__wt_id_hm_a5af148529df02777644afdbb98e4eba__"` | field added in B |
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
| `[SCHEMA BREAK]` | #15 `GET /api/v1/orders` | `$.items[id=__wt_id_ord_1001__]` | `{"created_at":"2026-12-30T13:32:52.0713243Z","currency":"CNY","customer_id":"__wt_id_hm_a5af148529df02777644afdbb98e4eba__","id":"__wt_id_ord_1001__","items":[{"id":"__wt_id_item_1001_1__","product_id":"__wt_id_prod_bund…` | `∅` | array element missing in B (primary key id=__wt_id_ord_1001__) |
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
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798637571868` | `1798637571917` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"db40a269-1d10-4d25-aac3-9d4204823d18"` | `"593c42db-6794-46f7-9cc4-1f15518d34fa"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:32:51.8682933Z"` | `"2026-12-30T13:32:51.9172901Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"11e71c01-6889-44c2-9312-24535a3c4c40"` | `"8c7a04f3-47c8-4ad9-a150-ab60bfd4730d"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"1167fa2d-80e8-479e-9659-19aaa524367d\""]` | `["\"aba55de3-f13e-4738-a552-f9dbaacc2ddf\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["6ecc5444-719a-44f2-ae79-2ba391b8ff0a"]` | `["29b0dbae-52c8-46f9-9e59-62bd6cc01623"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["62a6398d-6116-4490-adb6-2a2f17ab3677"]` | `["92797cb7-1741-4e92-ae2a-ea766ea5ca7e"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798637571920` | `1798637571968` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"d079e2e7-0fe3-4521-a6b8-870bd0ce8ab5"` | `"36c7c073-cc43-42a8-a538-06f90d1fd36a"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:32:51.920423Z"` | `"2026-12-30T13:32:51.9686653Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"ab3b5fea-007e-4eda-89de-71a0901eea3a"` | `"bd27acc5-ffca-4615-b195-87e4bfab284a"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"ad14f24b-d692-4a8a-9628-8e3a71b25303\""]` | `["\"3d72f016-e704-4443-90fb-512d291c96d0\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["8c4e2976-b3c4-4575-b59c-bb1c41642faa"]` | `["ad48111d-6261-4e79-9b8d-05b88a79e564"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.25"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["a737b0f0-522c-4bad-bb8a-867491c24ec9"]` | `["44b75751-ad5b-476f-9483-e62929d95373"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798637571971` | `1798637572019` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"2e28d2a0-aaff-48d8-8249-7eef396296b7"` | `"052e77e9-7f08-4800-88fc-39a0ee281228"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:32:51.971746Z"` | `"2026-12-30T13:32:52.019821Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"46187c69-87f0-4cbb-adb6-1b177ec6c770"` | `"4e338255-7a51-474a-b2a5-df4c96eefdae"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Date` | `["Wed, 30 Dec 2026 13:32:51 GMT"]` | `["Wed, 30 Dec 2026 13:32:52 GMT"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"14047a74-1cc5-44ae-91ca-ad5658517e65\""]` | `["\"52324a06-79ff-4985-96c5-cb103ac28452\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["ab9cbcc0-b88d-4738-953e-ac7b13b67f08"]` | `["76008b54-21f5-4abf-aff1-0373b2104950"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.35"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["da995510-f93b-4b9c-8f34-e298ad590df3"]` | `["0131141b-ac1a-4757-855e-76bbe76c01c2"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798637572023` | `1798637572070` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"693fa050-5c94-4ab5-809f-4de24e1f3919"` | `"65556232-5c51-4afe-89a4-272d3c08f4b1"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:32:52.0231659Z"` | `"2026-12-30T13:32:52.0708205Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"0688b2c8-9832-40a0-beed-e2a1f88518c9"` | `"0261d228-3c65-444a-a960-f7a11bb77e48"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"93cb4324-67b9-42ab-989c-aa04a11c47d4\""]` | `["\"af5d0afa-8e58-4e8e-955e-0b6357e275a7\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["c1b7a704-2c37-4d95-b9a9-582303a10f4c"]` | `["1dff0117-e9c2-46c9-90bc-e26b3c5874c0"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.25"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["10efa20e-bb9f-4b74-a5b1-58ec7ba03917"]` | `["36e468bd-942b-45c4-85af-eeab3b65d81d"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.created_at` | `"2026-12-30T13:32:52.0713243Z"` | `"2026-12-30T13:32:52.0725361Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.epoch_ms` | `1798637572071` | `1798637572072` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.request_id` | `"fe263e13-6623-492f-9101-42ad3789f646"` | `"7e58a207-ef79-4773-944c-d8c09be64014"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-30T13:32:52.0713243Z"` | `"2026-12-30T13:32:52.0725361Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.trace_id` | `"6c3393a5-8e05-4173-9612-11f209c56609"` | `"8c72772d-d8d3-4c36-a1b3-f6c27c52057c"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.updated_at` | `"2026-12-30T13:32:52.0713243Z"` | `"2026-12-30T13:32:52.0725361Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:Etag` | `["\"2ac250c0-7fd1-4ee8-a920-de41aa853a4d\""]` | `["\"a5c2310a-af99-4979-a920-81324242e870\""]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Request-Id` | `["c2779eed-6b37-4cb6-9e47-a791656f728e"]` | `["72e7fc3e-2732-4a35-a500-a2df33c237e9"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Runtime` | `["0.45"]` | `["0.25"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Trace-Id` | `["c76c395f-cde4-4d2d-b050-331fa6f1bed0"]` | `["d07befb9-a2f9-49c5-a804-46f5753ded7d"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.created_at` | `"2026-12-30T13:32:52.0713243Z"` | `"2026-12-30T13:32:52.0725361Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.request_id` | `"eb1a4976-9a0d-4b31-9054-5888fcfbd31b"` | `"44844aab-5b7f-4137-85bb-15588b1788d5"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.trace_id` | `"b2fd62c8-5c56-44f9-8bbe-40b84c137caa"` | `"92b75ce7-75ac-42d7-9aa3-3dbd1fc96ec4"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.updated_at` | `"2026-12-30T13:32:52.0713243Z"` | `"2026-12-30T13:32:52.0725361Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:Etag` | `["\"58d53f7c-f1f5-4ff6-97f9-6a9215d8c6d1\""]` | `["\"1775abc4-ecc2-4796-86f1-deb7f99e54a3\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Request-Id` | `["91b839fb-2cfb-41c5-8d9f-a703d1bf43a4"]` | `["ee206c30-41c7-413b-b5a8-1d7caffcaa73"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Trace-Id` | `["c2b7cc0f-65cd-428c-9df8-3c7e6a630ed2"]` | `["88f874aa-765c-44cd-a0ca-803fe17721bb"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.created_at` | `"2026-12-30T13:32:52.0713243Z"` | `"2026-12-30T13:32:52.0725361Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.request_id` | `"b28ed556-388a-4d7a-86b1-d6dbb86d72a6"` | `"5d44bc71-bd1d-4495-b469-f634bbf52b63"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.trace_id` | `"7b4077c0-a3f1-4430-bb67-3f4003b08ebc"` | `"22c68973-87b8-4929-8fd1-6e14ccb9fc45"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:Etag` | `["\"57c236b0-1825-49d9-8f4a-ec07152394bc\""]` | `["\"660b98bf-53b5-450d-b432-4063a72467f1\""]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Request-Id` | `["b58a30d0-eac0-4e3a-95da-dcb752f96ac2"]` | `["69ade6eb-4dd7-40e5-9e1b-10984b8fae59"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Trace-Id` | `["cfe77fe8-03dc-4a0a-9186-48d0ee9437d1"]` | `["cf93b495-ec6e-4a25-91ba-5de3eb6f2dee"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.created_at` | `"2026-12-30T13:32:52.073566Z"` | `"2026-12-30T13:32:52.0740781Z"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.epoch_ms` | `1798637572073` | `1798637572074` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.request_id` | `"14b0d12e-99fe-4227-92ec-a8625cfa16f2"` | `"472498b6-f1b9-45bb-a9b5-320a930a494f"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-30T13:32:52.073566Z"` | `"2026-12-30T13:32:52.0740781Z"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.trace_id` | `"3ef56002-73e2-4c98-9a1f-cafe46c1ea43"` | `"3eb94ef5-24aa-4f73-8be0-3436380a9a1e"` |

_77 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | concrete | `GET /api/v1/orders/ord_1001` | 10/10 | 0.00 → 0.00 | 0.53 → 0.52 | -0.01 | 49.0 | 0.96597 | no |
| latency | concrete | `GET /api/v1/orders/ord_1002` | 10/10 | 0.26 → 0.00 | 0.52 → 0.52 | -0.00 | 38.0 | 0.30771 | no |
| latency | concrete | `POST /api/v1/orders/ord_1001/pay` | 10/10 | 0.00 → 0.00 | 0.58 → 0.53 | -0.05 | 48.0 | 0.89416 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/cancel` | 10/10 | 0.26 → 0.00 | 0.57 → 0.28 | -0.29 | 30.5 | 0.07660 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/pay` | 10/10 | 0.00 → 0.00 | 0.52 → 0.57 | +0.06 | 36.0 | 0.20833 | no |
| latency | template | `GET /api/v1/orders` | 10/10 | 0.26 → 0.51 | 0.52 → 2.18 | +1.67 | 46.0 | 0.78148 | no |
| latency | template | `GET /api/v1/orders/{id_1}` | 20/20 | 0.00 → 0.00 | 0.52 → 0.52 | -0.00 | 182.0 | 0.58617 | no |
| latency | template | `GET /api/v1/products/prod_tail` | 40/40 | 2.59 → 47.86 | 3.16 → 48.38 | +45.22 | 0.0 | 0.00000 | **yes** |
| latency | template | `POST /api/v1/orders` | 50/50 | 0.00 → 0.00 | 0.57 → 0.53 | -0.04 | 1248.0 | 0.99047 | no |
| latency | template | `POST /api/v1/orders/{id_1}/cancel` | 10/10 | 0.26 → 0.00 | 0.57 → 0.28 | -0.29 | 30.5 | 0.07660 | no |
| latency | template | `POST /api/v1/orders/{id_1}/pay` | 20/20 | 0.00 → 0.00 | 0.54 → 0.55 | +0.01 | 169.5 | 0.32951 | no |

## Classified Noise Fields

- `$.cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=47)
- `$.items[*].cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=47)
- `$.items[*].meta.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=47)
- `$.items[*].paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=47)
- `$.meta.epoch_ms` — unix timestamp pattern (regex/keyword, confidence 0.95, samples=150, distinct=98)
- `$.meta.request_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=136)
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
