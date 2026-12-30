# WireTwin Semantic Regression Report

- **Session**: `orders` (sess_0badc4e3ddc6a6a2)
- **Target A (baseline)**: `http://127.0.0.1:19106`
- **Target B (candidate)**: `http://127.0.0.1:19107`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T14:35:06Z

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
| Noise-classified differences masked | 120 |
| CI exit code | `1` |

## Active Regressions

| Badge | Exchange | Field / Scope | A | B | Detail |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `[LATENCY ↑]` | latency | `latency:p95:GET /api/v1/products/prod_tail` | `3.24` | `48.33` | P95 latency increased by +45.1ms (A 3.2ms → B 48.3ms, p=0.0000, n=40/40) |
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
| `[FIELD ADDED]` | #11 `POST /api/v1/orders/ord_1002/pay` | `$.customer_id` | `∅` | `"__wt_id_hm_90d9aaff780c38b88a5720143757efb4__"` | field added in B |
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
| `[SCHEMA BREAK]` | #15 `GET /api/v1/orders` | `$.items[id=__wt_id_ord_1001__]` | `{"created_at":"2026-12-30T14:35:04.8896253Z","currency":"CNY","customer_id":"__wt_id_hm_90d9aaff780c38b88a5720143757efb4__","id":"__wt_id_ord_1001__","items":[{"id":"__wt_id_item_1001_1__","product_id":"__wt_id_prod_bund…` | `∅` | array element missing in B (primary key id=__wt_id_ord_1001__) |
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
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798641304686` | `1798641304735` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"ec3d0bab-6a76-44cf-830f-41e0f228205e"` | `"ffcdca58-ff9a-4f63-8349-8b3b01f6c4c4"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T14:35:04.6869423Z"` | `"2026-12-30T14:35:04.7357935Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"01fa4aa7-ddb5-425f-ab59-beae3442ba12"` | `"2d4d5b1c-b899-4a66-8a4d-a532007aad0e"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"d6231cb9-159f-44c2-8ebe-b161b34c7228\""]` | `["\"b49304ba-57bb-4b26-bd75-75374c4cccf8\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["d501b68f-0c99-45d7-93c5-68e6f02c2558"]` | `["b1d2bb28-4985-4290-8fd5-a57ef8a7e0c0"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["14dac9f8-a819-42e8-b355-d0702ffec28f"]` | `["c2a33e09-853e-49c9-90ff-ab9041962271"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798641304738` | `1798641304787` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"dad8ed5b-d212-45e0-9aa0-38960b8ac52a"` | `"136dd396-ba09-4403-87df-51085c86c38e"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T14:35:04.7389727Z"` | `"2026-12-30T14:35:04.7872971Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"db4f68e5-ee36-494d-b171-b9f1fe94b8cf"` | `"70b0f767-3e56-41b2-9957-7eb36d89d836"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"3bbee61a-a23d-400d-bcc5-d49d372221b7\""]` | `["\"02b7a6aa-9fa0-4340-ba4c-4bc863fecf58\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["a43ae9b3-9855-446c-9b86-4c3dc96af686"]` | `["b89ae53b-ddec-4ea9-8571-bcabcdc8766d"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["f7021e0e-cf3a-46ed-ba9e-9dc26cd31d55"]` | `["f5301abe-a3b3-4f9c-8ea9-487c39304791"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798641304790` | `1798641304838` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"62213a3d-c989-49db-8d01-7ea9f2349a48"` | `"b625fc29-01f6-4df3-9435-5b700fe7cf06"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T14:35:04.7903718Z"` | `"2026-12-30T14:35:04.8381276Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"3752c262-c6b7-4a98-8379-577cb25ca60b"` | `"546b310b-2da9-4197-b5fe-5f7369b5a1fb"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"9ef66920-5f27-4d59-8d47-eadc564b2927\""]` | `["\"22c4340c-ad5a-4cc3-a2ea-44f639f14071\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["42c1d97f-3231-48d3-b364-1b974c04dda3"]` | `["852b8696-bb03-4b8d-8fad-4f3a0971eb55"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["d29f10a2-ad06-4ca0-a2a1-2dd857f4b898"]` | `["0cf6606d-e5e6-47e9-9570-5979080a2fa2"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798641304840` | `1798641304889` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"b4066ae9-80b1-41ed-b8f5-0fcbf13b005e"` | `"cd50e150-df9e-4764-8205-9f6ed19802c7"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T14:35:04.8407352Z"` | `"2026-12-30T14:35:04.8890014Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"d6ef67aa-40d6-4c1b-80b3-5834ec8868d7"` | `"93523d61-f0ad-4e01-9cbc-1a3aa17ecbbd"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"2c08cdb6-ec42-4635-a892-39004273c374\""]` | `["\"26112200-c5b0-4403-9f12-d854af95aa8e\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["856a919e-b0c7-427a-8064-99a3efc7d8ba"]` | `["fbb80e51-83c7-44ae-96f3-22bf212b8dd0"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.35"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["9730b767-da3b-4988-ae3b-a5a700e7eeb7"]` | `["bef958c1-b66c-4183-b4c5-df34a9df290e"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.created_at` | `"2026-12-30T14:35:04.8896253Z"` | `"2026-12-30T14:35:04.8901492Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.epoch_ms` | `1798641304889` | `1798641304890` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.request_id` | `"ded8fa29-7d9f-450e-ac75-9c3ec6e1868d"` | `"d1da2b76-02d6-4fd3-bdda-3c1b33727c56"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-30T14:35:04.8896253Z"` | `"2026-12-30T14:35:04.8901492Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.trace_id` | `"495c6ce0-197f-4a34-8b66-3e7e8f41ea11"` | `"b023e075-8206-424e-802b-2c88100d8e90"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.updated_at` | `"2026-12-30T14:35:04.8896253Z"` | `"2026-12-30T14:35:04.8901492Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:Etag` | `["\"1559f3de-f36d-4506-96d8-d921372a57a5\""]` | `["\"e9fd05d2-7cdc-43bd-b91f-97405dbd1730\""]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Request-Id` | `["7b34c705-5011-414f-bb44-0de2cd87234a"]` | `["3c31efd5-1c44-4593-999a-73a15a59753a"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Runtime` | `["0.25"]` | `["0.15"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Trace-Id` | `["e19aa1d1-9aee-4efe-adc4-df7a165d6bde"]` | `["95e8fe76-bbe9-47da-8670-dfea90a84205"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.created_at` | `"2026-12-30T14:35:04.8896253Z"` | `"2026-12-30T14:35:04.8901492Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.epoch_ms` | `1798641304890` | `1798641304891` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.request_id` | `"ea04b798-82da-4046-8781-f3444d2fdfb3"` | `"4dd711ba-e7b0-4b8b-80a0-8cfac2bd7f9c"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.timestamp` | `"2026-12-30T14:35:04.8906668Z"` | `"2026-12-30T14:35:04.8912772Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.trace_id` | `"0a9603e7-fa9f-4f62-84d0-b5e736019113"` | `"a1bf9e3c-18a7-4543-ac85-c291c491ec33"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.updated_at` | `"2026-12-30T14:35:04.8896253Z"` | `"2026-12-30T14:35:04.8901492Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:Etag` | `["\"62496c9c-5d68-4d1e-bc70-27f77e707378\""]` | `["\"bce00f7b-5ff4-4e5f-8732-92f17f4e4ff6\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Request-Id` | `["cdc1c7a2-a893-4711-aec9-4d8cbaabd820"]` | `["0e861f1a-c9f6-4856-9a2e-841eab6c3344"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Trace-Id` | `["5de77029-19a5-4eb2-83e3-d604ac11b3dc"]` | `["07e009aa-7c53-4ff3-889b-12d8830df1ef"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.created_at` | `"2026-12-30T14:35:04.8896253Z"` | `"2026-12-30T14:35:04.8901492Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.request_id` | `"8ef1184c-11e9-4194-af21-345c2970df42"` | `"89dbf9ac-129b-4678-bf0d-e81a06ade5a7"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.trace_id` | `"6e9cbd95-06d9-4816-a3af-18126271b55a"` | `"a18b6836-04dd-4ca4-b557-9fc0d568bc20"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:Etag` | `["\"667b8f2b-e6d1-4e07-8642-78e12f0d4ef2\""]` | `["\"ed037c18-dc2e-4c0b-aa3e-d8ca6371478f\""]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Request-Id` | `["973947ab-395a-4e28-97be-9e6a90de5e0a"]` | `["919d727f-6d72-4116-90ab-8cfc902255a2"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Trace-Id` | `["f712834e-8c5b-43cc-ba24-fecd6862512e"]` | `["c465d67a-40fe-4d3c-9ee6-384cc753e442"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.request_id` | `"59344ac2-7b1f-48f9-9be0-24b6b4e6f7c9"` | `"09dc18f5-d4eb-40f8-af7b-fb0073b8e7cd"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.trace_id` | `"8b86b646-9b70-44fc-ac83-59d7a221d6e3"` | `"87cdb6ea-3f98-4675-a53e-05283a26ea2e"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:Etag` | `["\"ea73d9cb-6373-4492-962f-bccded469399\""]` | `["\"d79231f4-a6b2-4309-b7e6-f33b32cb3b20\""]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:X-Request-Id` | `["abd4cd62-8d3b-46f2-bbe3-d599080ce148"]` | `["a0cd28c2-d217-4036-a77c-d994a25ef762"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:X-Trace-Id` | `["a7f3cfeb-502c-46f6-9509-431bf9e93be0"]` | `["3ba0842a-74ec-4775-81e2-6d0b88bf9d8c"]` |

_60 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | concrete | `GET /api/v1/orders/ord_1001` | 10/10 | 0.00 → 0.00 | 0.52 → 0.52 | -0.00 | 47.0 | 0.80385 | no |
| latency | concrete | `GET /api/v1/orders/ord_1002` | 10/10 | 0.00 → 0.26 | 0.58 → 0.52 | -0.06 | 40.5 | 0.44255 | no |
| latency | concrete | `POST /api/v1/orders/ord_1001/pay` | 10/10 | 0.00 → 0.00 | 0.52 → 0.00 | -0.52 | 30.0 | 0.03498 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/cancel` | 10/10 | 0.00 → 0.00 | 0.52 → 0.52 | -0.00 | 46.0 | 0.72805 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/pay` | 10/10 | 0.00 → 0.00 | 0.28 → 0.52 | +0.23 | 41.5 | 0.38701 | no |
| latency | template | `GET /api/v1/orders` | 10/10 | 0.51 → 0.26 | 0.60 → 0.52 | -0.09 | 38.5 | 0.39010 | no |
| latency | template | `GET /api/v1/orders/{id_1}` | 20/20 | 0.00 → 0.00 | 0.53 → 0.52 | -0.02 | 178.0 | 0.48466 | no |
| latency | template | `GET /api/v1/products/prod_tail` | 40/40 | 2.68 → 47.84 | 3.24 → 48.33 | +45.09 | 0.0 | 0.00000 | **yes** |
| latency | template | `POST /api/v1/orders` | 50/50 | 0.00 → 0.00 | 0.56 → 0.53 | -0.03 | 942.5 | 0.01138 | no |
| latency | template | `POST /api/v1/orders/{id_1}/cancel` | 10/10 | 0.00 → 0.00 | 0.52 → 0.52 | -0.00 | 46.0 | 0.72805 | no |
| latency | template | `POST /api/v1/orders/{id_1}/pay` | 20/20 | 0.00 → 0.00 | 0.52 → 0.51 | -0.01 | 174.5 | 0.33311 | no |

## Classified Noise Fields

- `$.cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=46)
- `$.items[*].cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=46)
- `$.items[*].meta.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=46)
- `$.items[*].paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=46)
- `$.meta.epoch_ms` — unix timestamp pattern (regex/keyword, confidence 0.95, samples=150, distinct=98)
- `$.meta.request_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=132)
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
