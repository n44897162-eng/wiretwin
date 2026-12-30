# WireTwin Semantic Regression Report

- **Session**: `orders` (sess_4e7f35f7ac53dc75)
- **Target A (baseline)**: `http://127.0.0.1:19106`
- **Target B (candidate)**: `http://127.0.0.1:19107`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T12:55:25Z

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
| Noise-classified differences masked | 113 |
| CI exit code | `1` |

## Active Regressions

| Badge | Exchange | Field / Scope | A | B | Detail |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `[LATENCY ↑]` | latency | `latency:p95:GET /api/v1/products/prod_tail` | `3.17` | `48.34` | P95 latency increased by +45.2ms (A 3.2ms → B 48.3ms, p=0.0000, n=40/40) |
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
| `[FIELD ADDED]` | #11 `POST /api/v1/orders/ord_1002/pay` | `$.customer_id` | `∅` | `"__wt_id_hm_743aceb740f2177b52a7cb1d03502a72__"` | field added in B |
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
| `[SCHEMA BREAK]` | #15 `GET /api/v1/orders` | `$.items[id=__wt_id_ord_1001__]` | `{"created_at":"2026-12-30T12:55:23.7715062Z","currency":"CNY","customer_id":"__wt_id_hm_743aceb740f2177b52a7cb1d03502a72__","id":"__wt_id_ord_1001__","items":[{"id":"__wt_id_item_1001_1__","product_id":"__wt_id_prod_bund…` | `∅` | array element missing in B (primary key id=__wt_id_ord_1001__) |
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
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635323569` | `1798635323618` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"3ef290e5-4246-4a7c-bbcf-fc33de7a4118"` | `"7020adee-e387-4690-a115-4dceb7aacbe4"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T12:55:23.5698808Z"` | `"2026-12-30T12:55:23.6186691Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"159b61a0-839c-4c67-b39c-5c646c13c051"` | `"8391daf1-ce0b-4981-93db-8a6263aad7e5"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"fa884c78-970e-47c6-9300-d512e4514554\""]` | `["\"dcea7cd6-e0bb-4917-b9e2-eefb4b177f17\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["b7d5cc15-b428-4cdb-b26e-a2e3d1ab898a"]` | `["25714db1-8309-4f23-812e-5a675d8903eb"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.45"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["99a062cb-a2d6-4dcd-a1a0-17f2ff8f0e73"]` | `["aac2410f-b6d3-4474-bbfd-18b567cebb47"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635323621` | `1798635323669` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"5cc401d9-e815-40da-b2eb-89003ae82a5e"` | `"5ca5a4f6-c57b-4acc-8570-33cf9108c7fe"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T12:55:23.6217861Z"` | `"2026-12-30T12:55:23.6694355Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"ac03067d-4c03-4d7e-b064-7fbea8aab2da"` | `"6c34cf9c-b469-47b0-806f-a00c5ba09de3"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"ac5de4bc-6556-433d-8c62-bd8f3a5680cf\""]` | `["\"b927eadc-1afb-4114-bd6a-f429337b3472\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["1e61d8b1-138e-42ef-a238-cc4f45dd401c"]` | `["a69e0a66-5760-4bf5-85b0-ac21ceb11e00"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.45"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["5a412b07-4d6e-4af4-bf79-0602c8d0b5c4"]` | `["318f6a6b-21d1-4aa3-952d-dbbfe6dacf47"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635323672` | `1798635323720` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"f52082bd-e378-4bb4-a6ed-1ef0a33c298f"` | `"939352e9-c51f-4ab6-968c-91c0170de122"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T12:55:23.6724746Z"` | `"2026-12-30T12:55:23.7205352Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"5e2e3999-1cf2-4437-a339-8c8dd955abf9"` | `"ad513ca5-4f29-4b4d-a2a0-6f350b4d9b1f"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"f3b53ae0-7ed6-4c0a-8ca0-fedf4b1e4857\""]` | `["\"865a6232-0969-436d-b78b-43fb976da17d\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["05d3dc49-0cd5-4b4c-b037-e03e4c71e033"]` | `["85f00acf-d431-429a-91a0-1b2f740408d7"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["7f334012-96f5-441b-8181-7241a72b7531"]` | `["839b67f4-be56-4aef-8508-768f54e2489c"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635323722` | `1798635323770` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"ba8241b3-b5e5-4186-94a2-676069f0da4a"` | `"8b7394d8-6bd4-46af-ac18-1b309712f92e"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T12:55:23.7226581Z"` | `"2026-12-30T12:55:23.7707765Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"d6db02f5-d967-4a91-9e0a-61cee489bdff"` | `"507aaf7d-4b0f-40d9-831d-efb5c758a33f"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"d68a7406-2048-4c37-b2e3-ed604aeae712\""]` | `["\"116dda8b-f541-4b6e-b42e-3765045db968\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["c0529323-fdf5-45c7-91c7-f0a585d4bddf"]` | `["43c7c0b1-6f64-46a0-80ec-f9d76d963b8a"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["ceaf92aa-bfe1-49d9-bf1c-3435900b8f13"]` | `["ea8a558f-dccd-494f-b969-aced6610e0af"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.created_at` | `"2026-12-30T12:55:23.7715062Z"` | `"2026-12-30T12:55:23.7720348Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.epoch_ms` | `1798635323771` | `1798635323772` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.request_id` | `"269c71a2-2960-420e-93ee-e22fe5953473"` | `"c5e1bc14-9bf2-45ff-90c3-1b04aa6f27d3"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-30T12:55:23.7715062Z"` | `"2026-12-30T12:55:23.7720348Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.trace_id` | `"5b4cf013-0e76-47e6-b26a-01d0a764d814"` | `"31596d4c-b7a4-42ff-bbd0-38af55584ea8"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.updated_at` | `"2026-12-30T12:55:23.7715062Z"` | `"2026-12-30T12:55:23.7720348Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:Etag` | `["\"e6f99153-c947-4fd4-a47e-1b93af946d22\""]` | `["\"3f037002-a0e1-4a94-97c3-4e854137920b\""]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Request-Id` | `["71a45cf1-cd67-473d-98de-fe85aec501d6"]` | `["38ac6e67-6de2-4d84-9b3d-c8c1d3c52e67"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Trace-Id` | `["bccdbe3e-232b-4065-be52-11d8e93a0228"]` | `["65439630-6323-4591-af6c-62db4e4b7dcb"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.created_at` | `"2026-12-30T12:55:23.7715062Z"` | `"2026-12-30T12:55:23.7720348Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.epoch_ms` | `1798635323772` | `1798635323773` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.request_id` | `"41f3ee60-69ff-49f8-aaad-0d08a71bf103"` | `"0f1790b4-db25-4fd9-b832-fc8ea4263e9b"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.timestamp` | `"2026-12-30T12:55:23.7725523Z"` | `"2026-12-30T12:55:23.7730682Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.trace_id` | `"0ac1ca2b-87a4-4014-82ac-0e76b14aa339"` | `"7469805e-6086-47ca-8b67-7bf441fa981b"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.updated_at` | `"2026-12-30T12:55:23.7715062Z"` | `"2026-12-30T12:55:23.7720348Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:Etag` | `["\"f807820d-ef74-4ba5-950e-1ddd7a57cbd2\""]` | `["\"9934416b-396f-4b61-8e6c-c5336623ec16\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Request-Id` | `["516daeae-1904-44b6-a0f9-9099d7d10f54"]` | `["1fb5512d-821d-4d87-8eb8-810a5797b943"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Runtime` | `["0.45"]` | `["0.35"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Trace-Id` | `["c7904fb6-2c5d-4637-88fe-3d3040eadd94"]` | `["da252ca6-31f0-42b8-b690-cadc6c5ca7c7"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.created_at` | `"2026-12-30T12:55:23.7715062Z"` | `"2026-12-30T12:55:23.7720348Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.request_id` | `"1072ded6-caff-4017-b515-a51770de082a"` | `"737195e1-8f3f-4fb1-8a78-9063a4f63840"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.trace_id` | `"4a4e7b02-5672-426b-b922-ba3a3b4bec86"` | `"14a75192-2adf-4075-ba50-8b2bfedf61ee"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:Etag` | `["\"83a3419f-1ab9-4537-9880-e9ad0ee8c202\""]` | `["\"e0af672f-7a4a-4056-808c-6abd296db0d7\""]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Request-Id` | `["e3979efe-0774-457a-9535-882eefbf2632"]` | `["55212423-5099-46b9-9d09-7e065d2781f2"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Trace-Id` | `["48c9255d-990a-427c-8181-6f0028c011ec"]` | `["0c14bb68-74d0-4f17-9b2e-21773c5d3cab"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.request_id` | `"4b6adf01-7691-4922-ae98-199923686379"` | `"a6d2dafe-940b-4140-9a0b-d737156c1c41"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.trace_id` | `"003a5b24-d873-4efc-8779-bb55c6c26aec"` | `"4fa87037-40b6-4a1b-af6b-a54e168b30db"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:Etag` | `["\"a0a932c3-996c-46f2-83e5-99353df6f6d3\""]` | `["\"d2fdb88e-1001-4d80-8cb5-d263ef3ad5c4\""]` |

_53 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | concrete | `GET /api/v1/orders/ord_1001` | 10/10 | 0.00 → 0.00 | 0.54 → 0.94 | +0.40 | 48.0 | 0.89816 | no |
| latency | concrete | `GET /api/v1/orders/ord_1002` | 10/10 | 0.26 → 0.00 | 0.56 → 0.52 | -0.04 | 36.0 | 0.23114 | no |
| latency | concrete | `POST /api/v1/orders/ord_1001/pay` | 10/10 | 0.00 → 0.00 | 0.60 → 0.77 | +0.17 | 46.0 | 0.76523 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/cancel` | 10/10 | 0.00 → 0.00 | 0.51 → 0.51 | +0.00 | 50.0 | 1.00000 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/pay` | 10/10 | 0.00 → 0.00 | 0.28 → 0.51 | +0.23 | 41.5 | 0.38701 | no |
| latency | template | `GET /api/v1/orders` | 10/10 | 0.51 → 0.51 | 0.66 → 0.54 | -0.13 | 43.0 | 0.61564 | no |
| latency | template | `GET /api/v1/orders/{id_1}` | 20/20 | 0.00 → 0.00 | 0.55 → 0.56 | +0.01 | 175.0 | 0.44596 | no |
| latency | template | `GET /api/v1/products/prod_tail` | 40/40 | 2.67 → 47.92 | 3.17 → 48.34 | +45.17 | 0.0 | 0.00000 | **yes** |
| latency | template | `POST /api/v1/orders` | 50/50 | 0.00 → 0.00 | 0.56 → 0.53 | -0.04 | 1176.0 | 0.52216 | no |
| latency | template | `POST /api/v1/orders/{id_1}/cancel` | 10/10 | 0.00 → 0.00 | 0.51 → 0.51 | +0.00 | 50.0 | 1.00000 | no |
| latency | template | `POST /api/v1/orders/{id_1}/pay` | 20/20 | 0.00 → 0.00 | 0.53 → 0.57 | +0.04 | 180.5 | 0.52610 | no |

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
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=134)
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
