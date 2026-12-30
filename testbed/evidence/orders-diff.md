# WireTwin Semantic Regression Report

- **Session**: `orders` (sess_71d55a4cc2cccbab)
- **Target A (baseline)**: `http://127.0.0.1:19106`
- **Target B (candidate)**: `http://127.0.0.1:19107`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T13:02:17Z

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
| Noise-classified differences masked | 112 |
| CI exit code | `1` |

## Active Regressions

| Badge | Exchange | Field / Scope | A | B | Detail |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `[LATENCY ↑]` | latency | `latency:p95:GET /api/v1/products/prod_tail` | `3.29` | `48.64` | P95 latency increased by +45.4ms (A 3.3ms → B 48.6ms, p=0.0000, n=40/40) |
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
| `[FIELD ADDED]` | #11 `POST /api/v1/orders/ord_1002/pay` | `$.customer_id` | `∅` | `"__wt_id_hm_90bc6c29aa5577bd78b13899c6de9739__"` | field added in B |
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
| `[SCHEMA BREAK]` | #15 `GET /api/v1/orders` | `$.items[id=__wt_id_ord_1001__]` | `{"created_at":"2026-12-30T13:02:15.8126324Z","currency":"CNY","customer_id":"__wt_id_hm_90bc6c29aa5577bd78b13899c6de9739__","id":"__wt_id_ord_1001__","items":[{"id":"__wt_id_item_1001_1__","product_id":"__wt_id_prod_bund…` | `∅` | array element missing in B (primary key id=__wt_id_ord_1001__) |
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
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635735608` | `1798635735657` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"0e613f72-2021-48c5-9d56-e31e3f3dd32f"` | `"8febeb66-3041-446d-aa35-3575223876e9"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:02:15.6087411Z"` | `"2026-12-30T13:02:15.6576217Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"76103e2f-60db-45a9-9d7e-e275caf97a18"` | `"55c0df80-30d9-4f3b-9332-8c188ec45280"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"f87f3fc1-b933-4b5b-b586-367fb53b02ba\""]` | `["\"3c272c62-0834-4b5c-bdd6-391c36ec9e29\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["44a06b79-9ddf-4508-a436-8a16befd2a1f"]` | `["ebbc04cd-971d-4ddb-81c3-0914a7bc0cd6"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.25"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["5e33287f-d472-4b67-926c-382d9925f8d7"]` | `["aba406cc-084e-42df-aa22-eef85ccbbd8c"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635735660` | `1798635735709` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"dcdf8583-cfec-4318-bbda-f088bcbb9795"` | `"fb47094c-e584-4c2a-95fa-abb3740d2c3a"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:02:15.6609627Z"` | `"2026-12-30T13:02:15.7092224Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"fc925f3b-8944-4b73-b956-345dd5f493ea"` | `"41e4df48-6a93-461e-9658-45fa9e0dfeb7"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"5f7504af-c804-479b-9125-8755f8446061\""]` | `["\"0732a2d9-d716-4790-873a-ba3a514ff9fe\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["81d2603c-9380-4be4-a4b3-456d09638947"]` | `["165b123c-5863-4041-a936-34fe3111d144"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.15"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["0b179183-43bb-4a31-9df8-c3d25ac46f74"]` | `["c398a547-0653-4653-b4a4-25f8a1d83b3e"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635735712` | `1798635735760` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"7f507860-9d5d-41c4-a01b-21bea5a58344"` | `"465d9542-cf2e-43bd-a10b-cfc8c75b06d4"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:02:15.7123919Z"` | `"2026-12-30T13:02:15.7608764Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"bcc2e5c7-4a19-42b1-85f3-859c7814b364"` | `"68bc13c5-7aa8-4eba-8fe9-6b1928ad8cfa"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"8d3db369-4048-4045-80cb-9a1f3d406790\""]` | `["\"c498e77f-fcc5-4f39-96cb-849699e4ad80\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["9703bc64-cc3b-4361-a9da-f4cd292fb23e"]` | `["71ce80d1-b9a4-4c5b-b611-7aa02cebb5e6"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.15"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["7189e0c5-0684-4ee9-8760-2f1911a04465"]` | `["42d2e403-ef8b-4ba4-b062-d5fc686fa7cc"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635735764` | `1798635735812` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"63d7a504-aa52-4273-b155-f33bcc5080ee"` | `"2558ef94-380e-4d67-b46b-24b1626c3912"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:02:15.7642755Z"` | `"2026-12-30T13:02:15.8121283Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"3481e1d9-43ee-446a-b0ed-e2111355ef5f"` | `"ef6fecad-3a7e-4832-a0b0-5dd5880c6179"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"7aa92160-3782-416d-a273-ccf236fbfa3f\""]` | `["\"51a9210e-3402-4f32-a9e3-4d2147bf7a2f\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["fb18d826-b797-4e73-9b07-6e26ece2e63d"]` | `["53b6904a-684f-4edf-877e-6a7e9421fdc1"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["e51f9329-5d37-46f6-96c4-45910f9432fa"]` | `["e127536f-78cd-401f-bb7b-de7833778fbe"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.request_id` | `"0fc736b8-cc3f-4dae-a19d-dbf490d40873"` | `"7fec585d-c51a-4b7a-9f0b-97f214432486"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.trace_id` | `"59d6541c-3bed-4ec2-b957-baab77f43a89"` | `"1e6658f9-5725-48e4-9940-92fd2edb8a78"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:Etag` | `["\"299f18fb-3f97-43de-a425-c3bf871687d0\""]` | `["\"329f2c98-a68b-426b-8518-0cd647948ab4\""]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Request-Id` | `["ce5145e9-29d3-484e-ac50-fb0e6aac0546"]` | `["88e72a3e-604b-4ebd-b962-0dc0da5914d1"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Trace-Id` | `["e5f66940-9f10-4284-9de2-1aba413e0cba"]` | `["6effc557-8b31-4c9f-a587-42f1164c9eab"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.request_id` | `"eac2b87f-1492-48ea-a0e4-2aa251bcaff1"` | `"8cac88be-6eda-44d1-a119-9ef40aa741eb"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.trace_id` | `"e0418eca-ed15-4afe-8079-f0f268756fc9"` | `"13e4215c-02b6-4d97-90f7-b133c33b61d0"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:Etag` | `["\"9a1afcd9-e4b5-4606-9659-ad81678ab19f\""]` | `["\"fd10cfad-f016-4a89-a780-eb5479a459de\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Request-Id` | `["8c293cb6-f5cc-42dd-b61a-856e0028d683"]` | `["cb4bbd07-e477-4f2a-a11c-f557721dea6d"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Trace-Id` | `["f82afe42-9a48-4c24-83bc-371d7491fc93"]` | `["07990077-9731-4edf-8239-a5bfa05a23f2"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.request_id` | `"01cde91b-6cb9-46bd-a4b1-a28b1b71b297"` | `"6a34af7d-ce89-40b2-8759-b2e0d8e0084a"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.trace_id` | `"22285bbf-357a-43f8-af39-0f9dd5dc420f"` | `"c388bb2c-d0ae-46a3-9add-0c21814148a9"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:Etag` | `["\"7a5ebf88-328f-4f07-bf24-3bdd89eac27e\""]` | `["\"c6ff067d-b44f-454a-9bf4-91fa1c517121\""]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Request-Id` | `["ef1b2aa6-8ef1-4f48-8d15-ab46abaa5d81"]` | `["586b4f25-238c-44b5-b2ba-b6a8f4169c0b"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Trace-Id` | `["f997a252-7de7-4859-8378-ee4258350839"]` | `["2a8d06dd-28e7-4b7d-8748-5445f17ee53f"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.request_id` | `"ab634905-ad5e-4982-aa89-f1c70c30844a"` | `"050d4a5d-4554-494f-8a30-34d7a4d97d80"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.trace_id` | `"53deca44-c2e0-43c7-bf47-50d0f2d1fc17"` | `"be373dea-c691-4933-8a76-b87566208ac9"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:Etag` | `["\"555990c9-40d4-477a-a870-c718e6bf7924\""]` | `["\"3b6bd659-9b73-4642-be0e-a5b9dbed7da9\""]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:X-Request-Id` | `["ad35d729-e229-4788-aeed-9bb61a392678"]` | `["7c061ba3-1844-44ed-8641-027e14e15884"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:X-Trace-Id` | `["6314dbc8-4028-42a6-9e46-4aac011ee0d9"]` | `["d8c2e864-96f2-471d-b77b-f860ce0e8a4e"]` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `$.meta.epoch_ms` | `1798635735814` | `1798635735815` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `$.meta.request_id` | `"00731737-371a-4ca9-8001-bef67c84c7bd"` | `"8dd64325-fa7d-4488-a185-9ed6602e3997"` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `$.meta.timestamp` | `"2026-12-30T13:02:15.8147056Z"` | `"2026-12-30T13:02:15.8152175Z"` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `$.meta.trace_id` | `"e3214c10-22f7-4898-9d73-38b9f02c1cf9"` | `"5a01e34f-283e-4afe-9179-05f18f6a4542"` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `header:Etag` | `["\"112e5e31-8ee2-4664-b7e1-60c8f1fd7c49\""]` | `["\"7bc23838-686b-4e4c-b5e0-495366a2a30c\""]` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `header:X-Request-Id` | `["a8d338ed-9017-46db-9669-125d75347ee1"]` | `["00b8b7f7-2d19-40d0-9deb-82405cb9e509"]` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `header:X-Runtime` | `["0.15"]` | `["0.45"]` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `header:X-Trace-Id` | `["4fc2f3af-2c5b-4108-ae98-fb5aa6ef5863"]` | `["7c511bea-165b-4aad-ad3b-6588140a5c5e"]` |
| `[NOISE MASKED]` | #10 `POST /api/v1/orders/ord_1002/cancel` | `$.meta.request_id` | `"32174f66-f37e-46a0-a3f9-724c033f1bb5"` | `"9f2ad6bb-306e-4703-a9f1-f8946dc9787f"` |

_52 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | concrete | `GET /api/v1/orders/ord_1001` | 10/10 | 0.00 → 0.52 | 0.52 → 0.54 | +0.02 | 23.0 | 0.02832 | no |
| latency | concrete | `GET /api/v1/orders/ord_1002` | 10/10 | 0.00 → 0.00 | 0.52 → 0.28 | -0.23 | 40.5 | 0.33046 | no |
| latency | concrete | `POST /api/v1/orders/ord_1001/pay` | 10/10 | 0.00 → 0.00 | 0.55 → 0.52 | -0.03 | 44.0 | 0.58478 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/cancel` | 10/10 | 0.00 → 0.00 | 0.51 → 0.52 | +0.00 | 43.0 | 0.56425 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/pay` | 10/10 | 0.00 → 0.00 | 0.28 → 0.52 | +0.23 | 34.0 | 0.12358 | no |
| latency | template | `GET /api/v1/orders` | 10/10 | 0.51 → 0.52 | 0.60 → 0.52 | -0.07 | 47.0 | 0.84806 | no |
| latency | template | `GET /api/v1/orders/{id_1}` | 20/20 | 0.00 → 0.00 | 0.52 → 0.54 | +0.02 | 161.0 | 0.21082 | no |
| latency | template | `GET /api/v1/products/prod_tail` | 40/40 | 2.65 → 47.74 | 3.29 → 48.65 | +45.36 | 0.0 | 0.00000 | **yes** |
| latency | template | `POST /api/v1/orders` | 50/50 | 0.00 → 0.00 | 0.56 → 0.52 | -0.04 | 1242.0 | 0.94793 | no |
| latency | template | `POST /api/v1/orders/{id_1}/cancel` | 10/10 | 0.00 → 0.00 | 0.51 → 0.52 | +0.00 | 43.0 | 0.56425 | no |
| latency | template | `POST /api/v1/orders/{id_1}/pay` | 20/20 | 0.00 → 0.00 | 0.53 → 0.52 | -0.01 | 182.0 | 0.53363 | no |

## Classified Noise Fields

- `$.cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=46)
- `$.items[*].cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=46)
- `$.items[*].meta.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=46)
- `$.items[*].paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=46)
- `$.meta.epoch_ms` — unix timestamp pattern (regex/keyword, confidence 0.95, samples=150, distinct=96)
- `$.meta.request_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=130)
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
