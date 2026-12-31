# WireTwin Semantic Regression Report

- **Session**: `orders` (sess_7b1362b9d2af0842)
- **Target A (baseline)**: `http://127.0.0.1:19106`
- **Target B (candidate)**: `http://127.0.0.1:19107`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-31T04:54:42Z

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
| Noise-classified differences masked | 114 |
| CI exit code | `1` |

## Active Regressions

| Badge | Exchange | Field / Scope | A | B | Detail |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `[LATENCY ↑]` | latency | `latency:p95:GET /api/v1/products/prod_tail` | `3.17` | `48.11` | P95 latency increased by +44.9ms (A 3.2ms → B 48.1ms, p=0.0000, n=40/40) |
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
| `[FIELD ADDED]` | #11 `POST /api/v1/orders/ord_1002/pay` | `$.customer_id` | `∅` | `"__wt_id_hm_b5ccf0006dc182402e343687660c0efd__"` | field added in B |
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
| `[SCHEMA BREAK]` | #15 `GET /api/v1/orders` | `$.items[id=__wt_id_ord_1001__]` | `{"created_at":"2026-12-31T04:54:41.0030883Z","currency":"CNY","customer_id":"__wt_id_hm_b5ccf0006dc182402e343687660c0efd__","id":"__wt_id_ord_1001__","items":[{"id":"__wt_id_item_1001_1__","product_id":"__wt_id_prod_bund…` | `∅` | array element missing in B (primary key id=__wt_id_ord_1001__) |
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
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798692880801` | `1798692880849` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"484883b3-eae3-4ad5-ae89-14ba76e164d9"` | `"acc0868c-1adf-4d98-b0fc-856088dcb659"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T04:54:40.8017514Z"` | `"2026-12-31T04:54:40.8499858Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"650acd5c-ae07-4f67-afbb-ff5b39d97261"` | `"4a8ac74a-8235-4849-9272-0afa0a0414e3"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"fce346f3-11aa-4a8e-83be-bf0be327e586\""]` | `["\"6a63ad9c-a04d-4d81-a03f-5e14753fa1d1\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["e140313c-6cc2-40e4-afd8-bd771ffb78ce"]` | `["52b11582-7b55-4b20-8531-576bc31f45a0"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["203c1d57-1a3d-4902-88e5-77c6ace8b8da"]` | `["0b86cdda-dbc8-4a41-bd29-bbb5e396aa45"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798692880853` | `1798692880900` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"39a98bf6-213d-468e-aedf-174a2e826de3"` | `"d9f13ba8-bbcb-4d31-a9fb-a42fd682b8e6"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T04:54:40.8530807Z"` | `"2026-12-31T04:54:40.9009726Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"0847e251-5856-4ea9-97b3-d80126d8bcf9"` | `"7a605228-7be7-4297-a4ac-c7c0d13b263c"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"2278f873-23f3-4bd0-8527-824c8a2664ee\""]` | `["\"4e201607-ad2a-4b0b-a2e0-6d5c02afeb3f\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["22d450da-e037-4241-b9c5-d7fbc038ce71"]` | `["8339c62c-0bc7-493a-a675-64fa94668634"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.35"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["f1d41bca-75d9-40fb-83df-131925331294"]` | `["63c65abf-e5df-4cc6-bc93-e6f461aaf14f"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798692880903` | `1798692880951` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"a25b6595-a67d-48d4-9e9a-bd5974befce6"` | `"5efe2bc2-d8ef-4b49-9218-a7bccb1aa840"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T04:54:40.9035101Z"` | `"2026-12-31T04:54:40.9514881Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"54bafd88-919e-479a-969c-347009727bd3"` | `"84553ce6-e008-41d4-84bd-aa5cc533b88d"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"e2fdbf43-d69c-4bff-888f-d45c335d3a67\""]` | `["\"37297977-4212-479c-bb72-6572a45cbec3\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["d4579e11-021a-48ec-90ca-9a264c1a7084"]` | `["dd2a221d-492a-48bc-b240-725c07794295"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["f32ed1aa-149a-4181-86a3-708d84219d8f"]` | `["78fbafde-1148-46d8-92a7-75d0da0b9eee"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798692880954` | `1798692881002` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"975eb901-1343-4451-bb73-edf2bb30808d"` | `"724a5ed9-6bf2-4131-bbff-a22a0b8703ae"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T04:54:40.9546275Z"` | `"2026-12-31T04:54:41.0025047Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"5aa83430-8e32-4b24-9d2e-1920fee4f4ab"` | `"9354fb42-8cc8-471d-b6be-9e3cc59821ac"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Date` | `["Thu, 31 Dec 2026 04:54:40 GMT"]` | `["Thu, 31 Dec 2026 04:54:41 GMT"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"276c20d7-801f-43c0-9280-3c9d1a640ad7\""]` | `["\"e9ef7cac-03e0-49da-8c40-98cd8f92d42a\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["a5268fe5-ad8b-4bbc-8906-249036b2208a"]` | `["515e265a-b2cd-4e89-8c49-ed24d121f4ef"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["ac01eae9-4bb7-4809-892d-f2f0937b26c9"]` | `["cd11ff93-49bd-4e22-b300-8d0ac64a453b"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.created_at` | `"2026-12-31T04:54:41.0030883Z"` | `"2026-12-31T04:54:41.0041143Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.epoch_ms` | `1798692881003` | `1798692881004` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.request_id` | `"3fd53278-6e93-4462-b424-e20f43584b8e"` | `"3e9b0c0f-100b-4e80-bdf7-6637fabc578c"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-31T04:54:41.0030883Z"` | `"2026-12-31T04:54:41.0041143Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.trace_id` | `"887e06a2-ff6c-4636-9e26-16f2f8a868cb"` | `"670077af-1bf1-4e04-a893-da482ce14e02"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.updated_at` | `"2026-12-31T04:54:41.0030883Z"` | `"2026-12-31T04:54:41.0041143Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:Etag` | `["\"4c3a324b-e818-4915-87a7-ff14ea088dd9\""]` | `["\"84036b56-08af-4614-9268-99b4fb69f744\""]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Request-Id` | `["50a1db6e-8594-4776-acda-e5655c4a8534"]` | `["f0caf3b6-09d1-4691-889a-4b7fcdf4ae91"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Trace-Id` | `["01fed9f0-b385-4b41-bffa-cd6d98d48e85"]` | `["217aefe9-3c4d-4b4d-895f-99b825270e0d"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.created_at` | `"2026-12-31T04:54:41.0030883Z"` | `"2026-12-31T04:54:41.0041143Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.request_id` | `"a5c9f3b8-2f74-4a96-b091-9afa11907dd9"` | `"ece3f393-16be-48ef-b42b-1205658d14ce"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.timestamp` | `"2026-12-31T04:54:41.0041143Z"` | `"2026-12-31T04:54:41.0047035Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.trace_id` | `"4c84cafe-ff93-4aa9-a9b9-7b165e32cbb9"` | `"0a4e0e14-d10b-4e1f-9df6-05d7c576ee14"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.updated_at` | `"2026-12-31T04:54:41.0030883Z"` | `"2026-12-31T04:54:41.0041143Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:Etag` | `["\"4ec9f11f-2f3e-4589-8aa8-d9fd8723286f\""]` | `["\"bee1fe19-b1ed-42f0-9e27-6a3113d99a56\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Request-Id` | `["8e2eb611-4308-45c7-8ca6-e5a9be44b616"]` | `["1ed2a6e9-0135-41c5-82fb-ffeb732268b6"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Trace-Id` | `["5b6f8d77-5ab8-4d36-a524-2d3e0274c577"]` | `["5cd25dbf-c06f-4639-8b36-34523511d304"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.created_at` | `"2026-12-31T04:54:41.0030883Z"` | `"2026-12-31T04:54:41.0041143Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.request_id` | `"84048c7e-dae5-4790-b353-2bc7e873e5ad"` | `"603aa45f-aaf0-4cad-a586-09e48ab54d79"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.trace_id` | `"f82deb0d-7e12-4fab-a1b2-a168eaa2a65a"` | `"d9593522-d3db-4104-9a27-008820a5bf7d"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:Etag` | `["\"52914efb-ae83-4e03-a5ef-4e8bc51eaf4c\""]` | `["\"1627c5c4-20e7-494c-88c4-4bcc7316a2e3\""]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Request-Id` | `["d5472d40-2332-4586-8c3e-a35f839cce8f"]` | `["06f1343d-bfbd-4234-a06e-ec3da890ee29"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Trace-Id` | `["f9e6e695-13b0-4c55-9c33-95f0d65c483d"]` | `["20533356-4f7f-4b4a-9e00-7897b6d355c9"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.request_id` | `"334125b9-93ff-482e-bf40-e2a028207a27"` | `"650f7da7-8b65-4857-9132-7850de43817e"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.trace_id` | `"ba645375-4acb-497d-a45f-ed2cea6f6fb6"` | `"2c8d47a1-33ea-447e-9fc6-8141fc86dcae"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:Etag` | `["\"30723e73-cc12-4cfc-b884-a23f285e0f46\""]` | `["\"7d332bd4-fee1-4bbe-979e-bd1f48366ad0\""]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:X-Request-Id` | `["80123f11-6cf7-4cdc-8aac-c468a07f7125"]` | `["fb22af59-8eca-4404-bbec-3fcd1519263b"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:X-Trace-Id` | `["a6e9fda1-c0ea-47e9-a81b-9907b166064a"]` | `["5a3dd6bc-bee6-4104-96f8-189934bd1a6a"]` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `$.meta.request_id` | `"2cca51ff-a388-40a3-9106-ab8132e5a914"` | `"a58c05d1-7805-439b-a3d0-bc78123ed28c"` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `$.meta.trace_id` | `"d1615712-7614-46b4-9e5c-7d81b08a826a"` | `"252dd22c-bc66-41eb-9ad0-a638e9b01e01"` |

_54 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | concrete | `GET /api/v1/orders/ord_1001` | 10/10 | 0.00 → 0.00 | 0.53 → 0.54 | +0.01 | 45.0 | 0.68979 | no |
| latency | concrete | `GET /api/v1/orders/ord_1002` | 10/10 | 0.00 → 0.00 | 0.55 → 0.54 | -0.01 | 46.0 | 0.75622 | no |
| latency | concrete | `POST /api/v1/orders/ord_1001/pay` | 10/10 | 0.00 → 0.26 | 0.54 → 0.54 | +0.00 | 40.5 | 0.44255 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/cancel` | 10/10 | 0.26 → 0.00 | 0.53 → 0.52 | -0.02 | 35.5 | 0.21408 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/pay` | 10/10 | 0.00 → 0.00 | 0.28 → 0.28 | +0.00 | 49.5 | 1.00000 | no |
| latency | template | `GET /api/v1/orders` | 10/10 | 0.26 → 0.00 | 0.52 → 0.51 | -0.00 | 33.5 | 0.15563 | no |
| latency | template | `GET /api/v1/orders/{id_1}` | 20/20 | 0.00 → 0.00 | 0.54 → 0.55 | +0.01 | 196.5 | 0.92410 | no |
| latency | template | `GET /api/v1/products/prod_tail` | 40/40 | 2.61 → 47.83 | 3.17 → 48.11 | +44.94 | 0.0 | 0.00000 | **yes** |
| latency | template | `POST /api/v1/orders` | 50/50 | 0.00 → 0.00 | 0.58 → 0.53 | -0.05 | 1241.5 | 0.94299 | no |
| latency | template | `POST /api/v1/orders/{id_1}/cancel` | 10/10 | 0.26 → 0.00 | 0.53 → 0.52 | -0.02 | 35.5 | 0.21408 | no |
| latency | template | `POST /api/v1/orders/{id_1}/pay` | 20/20 | 0.00 → 0.00 | 0.52 → 0.54 | +0.02 | 180.0 | 0.48793 | no |

## Classified Noise Fields

- `$.cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=45)
- `$.items[*].cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=45)
- `$.items[*].meta.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=45)
- `$.items[*].paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=45)
- `$.meta.epoch_ms` — unix timestamp pattern (regex/keyword, confidence 0.95, samples=150, distinct=93)
- `$.meta.request_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=128)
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
