# WireTwin Live Shadow Diff Report

- Generated: 2026-12-30T11:27:55Z
- Started: 2026-12-30T11:27:53Z
- Primary: `http://127.0.0.1:19130`
- Candidate: `http://127.0.0.1:19131`

## Summary

| Metric | Value |
| :--- | ---: |
| Requests forwarded | 15 |
| Mirrored | 15 |
| Compared | 15 |
| Skipped unsafe methods | 0 |
| Skipped by sampling | 0 |
| Queue dropped | 0 |
| Mirror errors | 0 |
| Active findings | **9** |
| Breaking findings | 9 |
| Noise-masked differences | 126 |
| Mirror writes enabled | true |

## Endpoints

| Method | Template | Mirrored | Mismatches | Errors | Avg A (ms) | Avg B (ms) | Avg Δ (ms) |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| GET | `/api/v1/orders/{id}` | 4 | 4 | 0 | 0.388 | 0.256 | -0.131 |
| GET | `/api/v1/products/prod_basic` | 3 | 0 | 0 | 2.762 | 3.102 | +0.340 |
| GET | `/api/v1/products/prod_bundle` | 3 | 0 | 0 | 2.556 | 2.666 | +0.110 |
| GET | `/api/v1/products/prod_tail` | 3 | 0 | 0 | 2.787 | 48.219 | +45.432 |
| POST | `/api/v1/orders` | 2 | 2 | 0 | 0.000 | 0.252 | +0.252 |

## Findings

| Time | Method | Path | Category | Field | Message | Noise | A | B |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 11:27:53 GMT"]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"10916ad6-a1f4-4cbe-a772-0dc645fef36e\""]` | `["\"636ba282-6c2d-467b-ac98-792d6e2de82b\""]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["40f98439-7b80-41c6-ae5f-ebc0c7a4bb83"]` | `["21894f96-2f72-4fe4-a944-2b444f67d8e3"]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.15"]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["6ff50a9c-3abd-445e-a4db-414a97d008cd"]` | `["c15af1cc-29d9-4a49-b241-3e700b20afd4"]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798630073980 → 1798630073983 | masked | `1798630073980` | `1798630073983` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): db015d04-e8a2-4d61-9e20-341ec5bdc7b9 → e40d6f84-cf46-4d97-88ea-e9394d2d4a47 | masked | `"db015d04-e8a2-4d61-9e20-341ec5bdc7b9"` | `"e40d6f84-cf46-4d97-88ea-e9394d2d4a47"` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T11:27:53.9804567Z → 2026-12-30T11:27:53.9835736Z | masked | `"2026-12-30T11:27:53.9804567Z"` | `"2026-12-30T11:27:53.9835736Z"` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): a319618c-663d-433f-80bf-c410220a30ab → 25efd212-fab2-4f10-beee-6b3fb12afe3c | masked | `"a319618c-663d-433f-80bf-c410220a30ab"` | `"25efd212-fab2-4f10-beee-6b3fb12afe3c"` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 11:27:53 GMT"]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"2059765d-ba7f-4252-85f0-7a0986c4637f\""]` | `["\"d5559bd6-c26b-482e-a13a-c4e0cfc9db06\""]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["c306b5f4-702d-4db8-b4df-0442d0bab8e5"]` | `["1906fe9b-a9f5-4a94-bd50-4cb13cd84f36"]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.45"]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["90133da1-0ade-4fd0-b0f8-802af9700fd3"]` | `["e0922042-b57e-40b5-b523-3521ae564daf"]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798630073983 → 1798630073986 | masked | `1798630073983` | `1798630073986` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): c2d5eb5f-6827-4a35-9aaf-6ad3d1ad25c6 → 28a17c0f-b930-4f91-b2ca-52ac4c2e37f9 | masked | `"c2d5eb5f-6827-4a35-9aaf-6ad3d1ad25c6"` | `"28a17c0f-b930-4f91-b2ca-52ac4c2e37f9"` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T11:27:53.9835736Z → 2026-12-30T11:27:53.9861455Z | masked | `"2026-12-30T11:27:53.9835736Z"` | `"2026-12-30T11:27:53.9861455Z"` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 0ad47e10-379e-4b38-a893-6eb07ffec6b3 → 28666e3c-9d06-487c-a322-fafb48bdc512 | masked | `"0ad47e10-379e-4b38-a893-6eb07ffec6b3"` | `"28666e3c-9d06-487c-a322-fafb48bdc512"` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 11:27:53 GMT"]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"ff76a80b-5271-48df-902f-28f8fb7f09b5\""]` | `["\"98a7550d-ae64-41f6-890d-12f5814cbcd7\""]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["79134d01-5da8-4725-891a-e077860a26f1"]` | `["8461e911-6a0d-4da8-8958-7d61808d1637"]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["b62e9b11-f0d4-4d56-b5a6-8ee722755139"]` | `["b5952a67-57b4-4ea5-a42d-f8a64f9590d1"]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798630073989 → 1798630073992 | masked | `1798630073989` | `1798630073992` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 147213ae-c08b-4e5a-8b4a-82eb0220f3f4 → 20a09a2b-b6f1-4515-b5c3-e6071885db3c | masked | `"147213ae-c08b-4e5a-8b4a-82eb0220f3f4"` | `"20a09a2b-b6f1-4515-b5c3-e6071885db3c"` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T11:27:53.9892494Z → 2026-12-30T11:27:53.9923374Z | masked | `"2026-12-30T11:27:53.9892494Z"` | `"2026-12-30T11:27:53.9923374Z"` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 79eb3ee6-1a63-4cdf-95fe-3c580bd0051e → 5adb5872-dc7d-42de-b073-00e08abc9b02 | masked | `"79eb3ee6-1a63-4cdf-95fe-3c580bd0051e"` | `"5adb5872-dc7d-42de-b073-00e08abc9b02"` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 11:27:53 GMT"]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"524acefb-7027-4d0e-b854-d8a97227eaa0\""]` | `["\"d754f8fb-8dc1-4622-8599-5cc288475a00\""]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["77370135-f967-4877-bf30-9a45e9f831b0"]` | `["9d7794fa-7b1f-49ac-a0f7-4c7135fe6f0a"]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["f1ace563-f67e-462b-8a67-7b3c3e3d4ff4"]` | `["f825b351-6ff1-4885-af22-6850699e41d5"]` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798630073992 → 1798630073995 | masked | `1798630073992` | `1798630073995` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): dcf95d15-df47-4a13-8ea4-6c5e3216661d → 50285460-ec44-44ce-bb7a-f7804a811d03 | masked | `"dcf95d15-df47-4a13-8ea4-6c5e3216661d"` | `"50285460-ec44-44ce-bb7a-f7804a811d03"` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T11:27:53.9928467Z → 2026-12-30T11:27:53.9957119Z | masked | `"2026-12-30T11:27:53.9928467Z"` | `"2026-12-30T11:27:53.9957119Z"` |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 537bcc0d-bdb7-4054-b5bc-8ea17e88a6bb → b54f538a-cb58-43e3-a4e7-7a66644bf7c6 | masked | `"537bcc0d-bdb7-4054-b5bc-8ea17e88a6bb"` | `"b54f538a-cb58-43e3-a4e7-7a66644bf7c6"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 11:27:54 GMT"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"68f29715-5a82-4297-a630-0014e2952932\""]` | `["\"4694a4ee-0c16-4a25-b3c3-f2691c31fa6f\""]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["224f4d18-7923-4b5a-a520-9f31aab92760"]` | `["6c880b5f-2eb1-4dac-8f07-17cf3cbb99a0"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.15"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["d95d77da-4f31-44c9-96c0-cf49070a2040"]` | `["e364c69c-2d70-40d4-b9f5-4636f220d2b4"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798630073999 → 1798630074002 | masked | `1798630073999` | `1798630074002` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 4cd476a0-a32a-4504-a1e4-9f9cc646de9d → cad9f449-8b93-49c7-a880-5b8ca004a3cf | masked | `"4cd476a0-a32a-4504-a1e4-9f9cc646de9d"` | `"cad9f449-8b93-49c7-a880-5b8ca004a3cf"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T11:27:53.999405Z → 2026-12-30T11:27:54.0025072Z | masked | `"2026-12-30T11:27:53.999405Z"` | `"2026-12-30T11:27:54.0025072Z"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): b8fb1b00-190c-442e-a06c-183d4ec1c168 → 2e88390f-b762-46cc-b4f5-63594f114477 | masked | `"b8fb1b00-190c-442e-a06c-183d4ec1c168"` | `"2e88390f-b762-46cc-b4f5-63594f114477"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 11:27:54 GMT"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"de3ae5f7-8bdd-4d4c-a98a-97d3fdd2e5eb\""]` | `["\"afd8eacf-31c6-479e-8dbe-c026e26e4572\""]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["4a919da2-004a-479f-9666-aec06902f996"]` | `["08d67896-f479-4ce9-b1d5-d6fcdcdbafae"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.25"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["f99bd97b-d1cf-463d-a9db-d8e27e465e4b"]` | `["89ac30f1-e27d-4aa6-aec3-9f05f4a1615e"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798630074002 → 1798630074006 | masked | `1798630074002` | `1798630074006` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 55ae1143-e9ef-4a98-8285-4a1c611abd07 → 0ad31421-b641-40a9-afd5-b6b26ec1942f | masked | `"55ae1143-e9ef-4a98-8285-4a1c611abd07"` | `"0ad31421-b641-40a9-afd5-b6b26ec1942f"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T11:27:54.0025072Z → 2026-12-30T11:27:54.0061993Z | masked | `"2026-12-30T11:27:54.0025072Z"` | `"2026-12-30T11:27:54.0061993Z"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): bb12da55-09b9-4748-858e-7b3538738290 → bf5dfcd2-5a83-441e-9efa-63d6275eeb35 | masked | `"bb12da55-09b9-4748-858e-7b3538738290"` | `"bf5dfcd2-5a83-441e-9efa-63d6275eeb35"` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 11:27:54 GMT"]` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"39f79cc3-943c-43cd-95da-eaf94081df2b\""]` | `["\"9624b1fc-0293-4925-95fe-400da63d8c9f\""]` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["39b044af-96bc-4281-a297-49dea9dbe26f"]` | `["f78eba01-953d-4344-b880-c2815cb91172"]` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.15"]` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["c822b162-b464-4d6d-bff1-343a2507930b"]` | `["60532039-443a-4569-be44-c14dd11be94a"]` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T11:27:54.0036382Z → 2026-12-30T11:27:54.0067064Z | masked | `"2026-12-30T11:27:54.0036382Z"` | `"2026-12-30T11:27:54.0067064Z"` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798630074003 → 1798630074006 | masked | `1798630074003` | `1798630074006` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 50763eaa-3526-4fce-9416-8e5003ed8c32 → 05c3466c-4bbf-4379-814b-3f520fa27081 | masked | `"50763eaa-3526-4fce-9416-8e5003ed8c32"` | `"05c3466c-4bbf-4379-814b-3f520fa27081"` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T11:27:54.0036382Z → 2026-12-30T11:27:54.0067064Z | masked | `"2026-12-30T11:27:54.0036382Z"` | `"2026-12-30T11:27:54.0067064Z"` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): a79e4be4-61e0-4b03-a88b-00e615313172 → a3617fb3-500a-4e69-9448-fdeee6598226 | masked | `"a79e4be4-61e0-4b03-a88b-00e615313172"` | `"a3617fb3-500a-4e69-9448-fdeee6598226"` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T11:27:54.0036382Z → 2026-12-30T11:27:54.0067064Z | masked | `"2026-12-30T11:27:54.0036382Z"` | `"2026-12-30T11:27:54.0067064Z"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 11:27:54 GMT"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"b336e05b-2003-4372-a540-b3536d4f53c3\""]` | `["\"ea4d0f97-351f-465f-abac-5cfc5fd63cfa\""]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["f530a976-7e2c-4884-98ea-dacfab5b4ade"]` | `["533bda3a-6f35-4bb1-862a-7c46509b850e"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.25"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["d348c288-e107-485d-9417-f6ba8404ae47"]` | `["26d35a9b-111f-4952-b73e-c2883c259629"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798630073976 → 1798630074025 | masked | `1798630073976` | `1798630074025` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 52bcb570-d5ce-4693-b498-908d5881d146 → b60d6f45-6136-46a1-b3f8-998b881ac843 | masked | `"52bcb570-d5ce-4693-b498-908d5881d146"` | `"b60d6f45-6136-46a1-b3f8-998b881ac843"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T11:27:53.9768679Z → 2026-12-30T11:27:54.0256049Z | masked | `"2026-12-30T11:27:53.9768679Z"` | `"2026-12-30T11:27:54.0256049Z"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): e99de806-aaf0-436a-bc78-3881754fad5c → 32219d08-cbaa-45fc-83d3-b1f4384ec16d | masked | `"e99de806-aaf0-436a-bc78-3881754fad5c"` | `"32219d08-cbaa-45fc-83d3-b1f4384ec16d"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 11:27:54 GMT"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"c93450b8-f219-4f13-8465-5a7710b6b4b6\""]` | `["\"13c4c99c-fbd8-40e4-9ee4-3cac772d0331\""]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["4725db6e-667c-4c10-8a77-ecee7e9d7ea5"]` | `["816d1165-52ad-4dd6-a3e6-8e66f26b1fa1"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.35"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["bd6d4da7-c09e-4451-925a-fb2d9362ee1c"]` | `["54154ca5-519b-4f7e-a50a-00a7e6a658e1"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798630073986 → 1798630074034 | masked | `1798630073986` | `1798630074034` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 70cea4a3-5179-4c3a-b13a-edf4ff682447 → 61e94323-d253-496c-8299-8b881db80ac8 | masked | `"70cea4a3-5179-4c3a-b13a-edf4ff682447"` | `"61e94323-d253-496c-8299-8b881db80ac8"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T11:27:53.9861455Z → 2026-12-30T11:27:54.0342658Z | masked | `"2026-12-30T11:27:53.9861455Z"` | `"2026-12-30T11:27:54.0342658Z"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 83697759-3657-4e61-80e5-82329ec0b7a1 → bc83f4ab-999a-496f-9e38-98145f284eb3 | masked | `"83697759-3657-4e61-80e5-82329ec0b7a1"` | `"bc83f4ab-999a-496f-9e38-98145f284eb3"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 11:27:54 GMT"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"9afe7f33-f7ac-457f-b9f3-2986d2b14664\""]` | `["\"345273b9-e556-402c-99e4-c4145c5d4d91\""]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["e66aad4d-77fe-4786-a81e-483ec6db4b69"]` | `["9f32ee96-21fc-4180-b052-bf39f310560f"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.15"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["513ea2f7-e4fc-4c1f-8f5a-81412439a5da"]` | `["a0bc3dec-3331-4122-acdd-2c74e8653e74"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798630073996 → 1798630074044 | masked | `1798630073996` | `1798630074044` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 7cfa2c8b-cc83-405a-b47f-b214c554201f → c511d420-d3dc-4790-acc5-d18b09f2bad1 | masked | `"7cfa2c8b-cc83-405a-b47f-b214c554201f"` | `"c511d420-d3dc-4790-acc5-d18b09f2bad1"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T11:27:53.9962214Z → 2026-12-30T11:27:54.0440204Z | masked | `"2026-12-30T11:27:53.9962214Z"` | `"2026-12-30T11:27:54.0440204Z"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 3dc933f3-04c7-4faf-a790-dc7091816a1f → dde974f3-1c7c-4317-903e-3ca353b12c0b | masked | `"3dc933f3-04c7-4faf-a790-dc7091816a1f"` | `"dde974f3-1c7c-4317-903e-3ca353b12c0b"` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 11:27:54 GMT"]` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"3f5f456d-93a1-40b2-9fba-2a462ebd3583\""]` | `["\"d08c3d62-0d7f-4729-a33a-bc9a96828331\""]` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["b58000e7-e726-4562-909c-40f1ad4b7728"]` | `["2acf17d0-184d-4f03-9dcf-41d682f7f7b4"]` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["ed48333c-d13c-4895-a1eb-f8b193f435bf"]` | `["be63112a-0b01-49cf-8cbf-c4e9a532551d"]` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 25e95ba9-dcc8-4de3-a4b1-77751da004ea → 40fc1351-cddb-4c6c-8d2f-75af2d122c22 | masked | `"25e95ba9-dcc8-4de3-a4b1-77751da004ea"` | `"40fc1351-cddb-4c6c-8d2f-75af2d122c22"` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): d5ce9517-9de5-49dd-8b08-5f9918b60093 → 82213986-d706-40e0-9cee-4a94ea0dd81f | masked | `"d5ce9517-9de5-49dd-8b08-5f9918b60093"` | `"82213986-d706-40e0-9cee-4a94ea0dd81f"` |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 11:27:54 GMT"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"571dfc73-a077-409b-849c-134c35b85327\""]` | `["\"e4b06486-8e6c-4772-91bc-ab56cf20b550\""]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["8d30fe92-8837-409a-b5a5-45b3e8be2188"]` | `["d34801c7-b73a-4cd1-8cd1-afd66c0a203d"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["87999d86-36f0-4a89-b68a-254144c30d94"]` | `["2bd20ad9-1e55-4cac-8026-69dea5f45f2e"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T11:27:54.0036382Z → 2026-12-30T11:27:54.0067064Z | masked | `"2026-12-30T11:27:54.0036382Z"` | `"2026-12-30T11:27:54.0067064Z"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 6ed500d1-cbe0-4cc6-b177-f198cdfb9e06 → 5f15251b-8edd-44da-b0d6-7a85d2d6ed4c | masked | `"6ed500d1-cbe0-4cc6-b177-f198cdfb9e06"` | `"5f15251b-8edd-44da-b0d6-7a85d2d6ed4c"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 0b8595ae-8a0a-474a-ba37-359e990ef94d → 37eee7e7-53d6-4f81-b645-bb5695ab6e87 | masked | `"0b8595ae-8a0a-474a-ba37-359e990ef94d"` | `"37eee7e7-53d6-4f81-b645-bb5695ab6e87"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T11:27:54.0036382Z → 2026-12-30T11:27:54.0067064Z | masked | `"2026-12-30T11:27:54.0036382Z"` | `"2026-12-30T11:27:54.0067064Z"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 11:27:54 GMT"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"a2fba637-ca45-4653-b7ea-75f7bebd6ec5\""]` | `["\"ac9f55a5-b1a6-43ce-ae8d-2d1e38e05066\""]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["65980f3c-2fa1-4f96-8518-3fb5682aef64"]` | `["8c7062a6-4647-4134-af8c-a4b66d0552c0"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.15"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["86e0f6e3-6c9b-47f5-80b2-b4d4991e12a5"]` | `["eb5ccf93-028f-497b-a4de-f1407e53854d"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): ed31bf2b-59de-4a77-879b-1f9de4800274 → 77856aef-590a-4809-a0da-7ab1f287f837 | masked | `"ed31bf2b-59de-4a77-879b-1f9de4800274"` | `"77856aef-590a-4809-a0da-7ab1f287f837"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T11:27:54.5314235Z → 2026-12-30T11:27:54.5319588Z | masked | `"2026-12-30T11:27:54.5314235Z"` | `"2026-12-30T11:27:54.5319588Z"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 2f0de989-3480-4084-ab92-7c0ae9173373 → 310fbd55-a0ae-4b2b-8cd4-875061d087aa | masked | `"2f0de989-3480-4084-ab92-7c0ae9173373"` | `"310fbd55-a0ae-4b2b-8cd4-875061d087aa"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 11:27:54 GMT"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"ad07ed40-36d0-436c-806a-df147d3f8bca\""]` | `["\"dd1fc745-3088-43f6-824f-6e768543ff08\""]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["b480f232-a3fd-4fe2-a4b3-7e542f7f7f4e"]` | `["83fcefa4-9566-4167-b79f-8f5b54b71a18"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["f56d1de1-73aa-43e7-89be-73934ee8bad1"]` | `["1b0e7eb7-fed2-4d7f-b458-fe6573ee7f7d"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T11:27:54.0036382Z → 2026-12-30T11:27:54.0067064Z | masked | `"2026-12-30T11:27:54.0036382Z"` | `"2026-12-30T11:27:54.0067064Z"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 2ebbd4c3-713a-4594-9a99-72ce95f708da → fbd8cfa2-dc09-48c0-bab5-b92efe792d53 | masked | `"2ebbd4c3-713a-4594-9a99-72ce95f708da"` | `"fbd8cfa2-dc09-48c0-bab5-b92efe792d53"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 3f38adec-3777-46ad-b2ec-0c88165f4110 → 795f9029-ebdf-4729-9cbd-9e2b1fc360fd | masked | `"3f38adec-3777-46ad-b2ec-0c88165f4110"` | `"795f9029-ebdf-4729-9cbd-9e2b1fc360fd"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T11:27:54.0036382Z → 2026-12-30T11:27:54.0067064Z | masked | `"2026-12-30T11:27:54.0036382Z"` | `"2026-12-30T11:27:54.0067064Z"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 11:27:54 GMT"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"80235ece-666b-4139-8d81-02f2e0e5963f\""]` | `["\"f6435941-d898-41ad-93bd-8232ff812cdd\""]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["40428cb2-3452-4722-b6ae-3463070c0ca2"]` | `["fd710fbf-8892-452b-9470-f790978e638a"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["eaaee822-a6bd-4cac-be8c-5f12e6154e5b"]` | `["e84cf9cd-7419-43f2-a0f4-7b3846a0070d"]` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 97c22a52-53aa-4de2-8244-6683ba439253 → fb64cba9-2145-4306-a08c-d0fedbbf9399 | masked | `"97c22a52-53aa-4de2-8244-6683ba439253"` | `"fb64cba9-2145-4306-a08c-d0fedbbf9399"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 235de059-05d3-4996-be49-47af5e93834e → dab4f8db-ea3e-4c60-9fde-dd8625473af3 | masked | `"235de059-05d3-4996-be49-47af5e93834e"` | `"dab4f8db-ea3e-4c60-9fde-dd8625473af3"` |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |

## Recent Mirrored Requests

| Time | Method | Path | Status A → B | Latency A → B (ms) | Findings |
| :--- | :--- | :--- | :--- | :--- | ---: |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 3.084 → 3.117 | 0 |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.570 → 2.572 | 0 |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.549 → 3.088 | 0 |
| 2026-12-30T11:27:53Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.533 → 2.865 | 0 |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.653 → 3.102 | 0 |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.567 → 2.561 | 0 |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | 201 → 201 | 0.000 → 0.000 | 2 |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 3.798 → 48.737 | 0 |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 2.038 → 48.120 | 0 |
| 2026-12-30T11:27:54Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 2.525 → 47.799 | 0 |
| 2026-12-30T11:27:54Z | POST | `/api/v1/orders` | 201 → 201 | 0.000 → 0.504 | 1 |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | 200 → 200 | 0.000 → 0.506 | 2 |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | 200 → 200 | 0.519 → 0.000 | 1 |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1001` | 200 → 200 | 0.516 → 0.517 | 2 |
| 2026-12-30T11:27:54Z | GET | `/api/v1/orders/ord_1002` | 200 → 200 | 0.518 → 0.000 | 1 |

---
_Generated by WireTwin Live Shadow Diff_
