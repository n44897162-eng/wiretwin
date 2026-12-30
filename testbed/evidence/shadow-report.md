# WireTwin Live Shadow Diff Report

- Generated: 2026-12-30T14:35:30Z
- Started: 2026-12-30T14:35:29Z
- Primary: `http://127.0.0.1:19147`
- Candidate: `http://127.0.0.1:19148`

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
| Drop policy | newest |
| Active findings | **9** |
| Breaking findings | 9 |
| Noise-masked differences | 137 |
| Mirror writes enabled | true |

## Endpoints

| Method | Template | Mirrored | Mismatches | Errors | Avg A (ms) | Avg B (ms) | Avg Δ (ms) |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| GET | `/api/v1/orders/{id}` | 4 | 4 | 0 | 0.531 | 0.000 | -0.530 |
| GET | `/api/v1/products/prod_basic` | 3 | 0 | 0 | 2.721 | 3.148 | +0.427 |
| GET | `/api/v1/products/prod_bundle` | 3 | 0 | 0 | 2.448 | 2.943 | +0.495 |
| GET | `/api/v1/products/prod_tail` | 3 | 0 | 0 | 2.925 | 48.158 | +45.233 |
| POST | `/api/v1/orders` | 2 | 2 | 0 | 0.000 | 0.505 | +0.505 |

## Findings

| Time | Method | Path | Category | Field | Message | Noise | A | B |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 14:35:29 GMT"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"0bf48ce3-bf2f-4a37-b1e2-330be4578abe\""]` | `["\"5b0ed4ef-f703-487d-9d35-753a7f2b232c\""]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["f0dc15d9-72a5-4a57-92f5-b59b24f51ad3"]` | `["641c1804-c4c7-449b-a7e6-34a0d1ee0a94"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.45"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["07754273-8faf-4daf-9963-8a62aa88f743"]` | `["867cc114-bef7-48d1-904c-672bd2c623c9"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798641329370 → 1798641329373 | masked | `1798641329370` | `1798641329373` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 225ef363-3585-4abe-8e7b-95c864c4a4d9 → 15c6cd05-9469-481f-8b1a-5a862bbd2c2e | masked | `"225ef363-3585-4abe-8e7b-95c864c4a4d9"` | `"15c6cd05-9469-481f-8b1a-5a862bbd2c2e"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T14:35:29.3703573Z → 2026-12-30T14:35:29.3734067Z | masked | `"2026-12-30T14:35:29.3703573Z"` | `"2026-12-30T14:35:29.3734067Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): dcd292d7-891e-4fb5-a259-d543915d7ca0 → 539dd87d-65e9-43fa-80e8-0b3222ab825b | masked | `"dcd292d7-891e-4fb5-a259-d543915d7ca0"` | `"539dd87d-65e9-43fa-80e8-0b3222ab825b"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 14:35:29 GMT"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"2a5ad9f8-7e36-4b4a-873f-c8de369e467a\""]` | `["\"9e1d77df-834d-433b-bc95-40433e55c8de\""]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["952b0327-2c6f-444e-9bad-3b04158e36bd"]` | `["c961c1be-e4df-4f04-aaa7-8d2819d4ca5c"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.35"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["709035fa-b362-4fd7-a039-0b072704b3ed"]` | `["29be9191-58c6-453f-8a13-5a808e2036dd"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798641329373 → 1798641329375 | masked | `1798641329373` | `1798641329375` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 76df9575-0d4e-4ee1-b164-726ed8acd906 → cfcb3bf7-05b1-411a-859d-21a8dd887eaa | masked | `"76df9575-0d4e-4ee1-b164-726ed8acd906"` | `"cfcb3bf7-05b1-411a-859d-21a8dd887eaa"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T14:35:29.3734067Z → 2026-12-30T14:35:29.3759602Z | masked | `"2026-12-30T14:35:29.3734067Z"` | `"2026-12-30T14:35:29.3759602Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): af3954ed-7a09-4389-88b2-83b94f9e51a7 → e7e60a15-8899-4cd1-8f6c-54011cce46e0 | masked | `"af3954ed-7a09-4389-88b2-83b94f9e51a7"` | `"e7e60a15-8899-4cd1-8f6c-54011cce46e0"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 14:35:29 GMT"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"2f7aed6b-0117-493f-a2f1-384801ea4373\""]` | `["\"6fad9b29-e9d1-4403-bbae-970677fdd389\""]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["e799815d-727a-4785-ad25-cdbf2489ad27"]` | `["2a0e1a8c-f32e-49d7-bd62-3b51bbc3bd93"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.15"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["6a614835-8eaf-41d2-add1-6a81b30acb71"]` | `["dc7038bf-a2ce-4658-91ad-4802f446d6b6"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798641329379 → 1798641329383 | masked | `1798641329379` | `1798641329383` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 0c2c8ae9-2296-45e7-b1e2-4669f9a16ecc → a94ced6f-b44f-4fb6-b1c2-dc2aac1f9f4b | masked | `"0c2c8ae9-2296-45e7-b1e2-4669f9a16ecc"` | `"a94ced6f-b44f-4fb6-b1c2-dc2aac1f9f4b"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T14:35:29.3796405Z → 2026-12-30T14:35:29.3832808Z | masked | `"2026-12-30T14:35:29.3796405Z"` | `"2026-12-30T14:35:29.3832808Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): a755ef05-4b4d-46b5-9a16-11ee86379015 → b31a106a-9f02-4426-af40-1d7129e65b62 | masked | `"a755ef05-4b4d-46b5-9a16-11ee86379015"` | `"b31a106a-9f02-4426-af40-1d7129e65b62"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 14:35:29 GMT"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"04ddbb84-9bcf-4b1b-b328-d5c37ce08ba4\""]` | `["\"15936921-6212-43f3-ad68-50d9de292283\""]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["a4d9fa5e-08b3-4516-8f17-86ba875f89f7"]` | `["929d9ebc-5ac7-4dd4-920c-92367a471811"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.35"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["57a32b78-7fa2-4731-96bd-8ef877c2e732"]` | `["df0fc754-49e6-4b97-b5ed-701238a08746"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798641329382 → 1798641329385 | masked | `1798641329382` | `1798641329385` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): d9068c50-97ff-4c83-92c9-2251f6b6a0ed → c410156b-9110-4205-9c2c-15467f8ef2e6 | masked | `"d9068c50-97ff-4c83-92c9-2251f6b6a0ed"` | `"c410156b-9110-4205-9c2c-15467f8ef2e6"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T14:35:29.3827617Z → 2026-12-30T14:35:29.3859678Z | masked | `"2026-12-30T14:35:29.3827617Z"` | `"2026-12-30T14:35:29.3859678Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 46b9e71f-e240-4cd4-a668-01123c6fcd8b → 7d65b825-965d-4cb1-935e-2dbb3146a032 | masked | `"46b9e71f-e240-4cd4-a668-01123c6fcd8b"` | `"7d65b825-965d-4cb1-935e-2dbb3146a032"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 14:35:29 GMT"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"aa690f89-b122-42a6-8726-4530ac109459\""]` | `["\"0b88af43-5f93-4433-a367-c29e4c62ecea\""]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["0a7212d3-76e0-44b2-a808-6fe526767d04"]` | `["c4e68985-21b3-4c60-89a4-cdd13cd2cf6f"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["c7be805d-1aaf-40a7-8b40-973f22b5b6eb"]` | `["28da539d-67c6-4adc-ae00-9fb858d42972"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798641329390 → 1798641329392 | masked | `1798641329390` | `1798641329392` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 0694d42c-0c25-4cd1-ae4e-d57ea893a683 → 8f70cb7c-b181-433f-97d1-87513117fefd | masked | `"0694d42c-0c25-4cd1-ae4e-d57ea893a683"` | `"8f70cb7c-b181-433f-97d1-87513117fefd"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T14:35:29.3900312Z → 2026-12-30T14:35:29.392784Z | masked | `"2026-12-30T14:35:29.3900312Z"` | `"2026-12-30T14:35:29.392784Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 3a3961fc-f6a9-4b6f-b716-e6aabd5018e3 → a0cc4bcf-c54f-4f7a-b47a-f97a0e75db75 | masked | `"3a3961fc-f6a9-4b6f-b716-e6aabd5018e3"` | `"a0cc4bcf-c54f-4f7a-b47a-f97a0e75db75"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 14:35:29 GMT"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"a9ae0dbc-8867-4a68-9d73-ab88d71f9045\""]` | `["\"1ee5cf0d-60a3-4c38-9b9b-71d2ed73d96f\""]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["2e052cbe-9c19-4bfe-81b4-1169eb3ef029"]` | `["d7ce670e-2fe5-4ec0-bb41-f17f067afbce"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["17c4887f-c07e-40c3-b306-1d7c5b291c04"]` | `["7db2fb23-8a70-43c3-9a46-a40351ed5fc9"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798641329392 → 1798641329396 | masked | `1798641329392` | `1798641329396` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): b075ff36-5844-4667-9619-5bb10903a5d4 → 0ca9edc8-7ac5-4584-a3cd-65b994b98823 | masked | `"b075ff36-5844-4667-9619-5bb10903a5d4"` | `"0ca9edc8-7ac5-4584-a3cd-65b994b98823"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T14:35:29.392784Z → 2026-12-30T14:35:29.396462Z | masked | `"2026-12-30T14:35:29.392784Z"` | `"2026-12-30T14:35:29.396462Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 3c4b343a-452c-4c52-90d3-bd1436ac5541 → d128f335-e1b8-4c23-acd4-4f65d7d82d35 | masked | `"3c4b343a-452c-4c52-90d3-bd1436ac5541"` | `"d128f335-e1b8-4c23-acd4-4f65d7d82d35"` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 14:35:29 GMT"]` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"8000f249-d3e0-4f8a-b302-c10ed671886b\""]` | `["\"433d22d0-2df6-41d5-8d29-f39d7ae9885d\""]` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["f2caf1e0-8086-441a-831b-87685e4c1f88"]` | `["ec15bbdf-89c4-4c2a-90c3-d222d8044d6a"]` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["a74b633e-9922-4fc1-b157-746f0aa501e1"]` | `["c15d5969-b61e-4c26-b603-fb138356606d"]` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T14:35:29.3939237Z → 2026-12-30T14:35:29.3969661Z | masked | `"2026-12-30T14:35:29.3939237Z"` | `"2026-12-30T14:35:29.3969661Z"` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798641329393 → 1798641329396 | masked | `1798641329393` | `1798641329396` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 4357021c-3d21-4c63-bda5-572783b5ed9d → 2fae2a17-8360-4dc5-812b-1467b0badcc0 | masked | `"4357021c-3d21-4c63-bda5-572783b5ed9d"` | `"2fae2a17-8360-4dc5-812b-1467b0badcc0"` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T14:35:29.3939237Z → 2026-12-30T14:35:29.3969661Z | masked | `"2026-12-30T14:35:29.3939237Z"` | `"2026-12-30T14:35:29.3969661Z"` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 655168f1-8c65-42af-8f0b-875019ee91c6 → 159fbf7c-1b3e-4c99-bb68-d4e46ec9d4b8 | masked | `"655168f1-8c65-42af-8f0b-875019ee91c6"` | `"159fbf7c-1b3e-4c99-bb68-d4e46ec9d4b8"` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T14:35:29.3939237Z → 2026-12-30T14:35:29.3969661Z | masked | `"2026-12-30T14:35:29.3939237Z"` | `"2026-12-30T14:35:29.3969661Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 14:35:29 GMT"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"c75eae2b-8359-4847-b56e-a84e3cc6d7ad\""]` | `["\"d3abd300-43d4-403f-a5eb-6b13929b604b\""]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["dfd8a67e-b488-4f8e-8306-a8ae4c0d6075"]` | `["993958a1-276e-4979-b1e8-ef6e0d40e96a"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["c00aa77b-3d68-4b3e-b68e-e0b828ba6461"]` | `["3038213d-4b90-45c6-91d4-06a4452db328"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798641329366 → 1798641329415 | masked | `1798641329366` | `1798641329415` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 0d7aa7e4-b3ff-407b-b00b-1344b2d75bd0 → 0283038e-1646-4d3b-aa51-074dd2bde994 | masked | `"0d7aa7e4-b3ff-407b-b00b-1344b2d75bd0"` | `"0283038e-1646-4d3b-aa51-074dd2bde994"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T14:35:29.366781Z → 2026-12-30T14:35:29.4159058Z | masked | `"2026-12-30T14:35:29.366781Z"` | `"2026-12-30T14:35:29.4159058Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 243454f3-5d99-4e06-aa3f-40a9e60342e8 → 5327ef7e-f929-42d8-99f3-015584d9ff71 | masked | `"243454f3-5d99-4e06-aa3f-40a9e60342e8"` | `"5327ef7e-f929-42d8-99f3-015584d9ff71"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 14:35:29 GMT"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"a55072e7-681a-472b-ab3b-2e10fb3d3d14\""]` | `["\"5b7ebf48-3145-4ce6-8c2b-ae58caae2186\""]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["ba13096d-cb21-45ae-8cb3-45015e54fe43"]` | `["63885a48-884c-4621-99c5-d2ae2d781963"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.45"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["d93ce3be-1908-414d-941a-f54b64eacf24"]` | `["b3152d88-58f4-4f27-8a0e-3653449647f4"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798641329376 → 1798641329424 | masked | `1798641329376` | `1798641329424` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 9108583d-8621-4aef-a709-904d3e4d75a4 → 23482809-bfc0-44c8-a064-ca8f413ca7e5 | masked | `"9108583d-8621-4aef-a709-904d3e4d75a4"` | `"23482809-bfc0-44c8-a064-ca8f413ca7e5"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T14:35:29.376463Z → 2026-12-30T14:35:29.4243603Z | masked | `"2026-12-30T14:35:29.376463Z"` | `"2026-12-30T14:35:29.4243603Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 6ace3be7-4af1-4242-a1c6-a6a4271fb2fc → be1f2155-fc88-4908-8fc9-663b9f91ad6d | masked | `"6ace3be7-4af1-4242-a1c6-a6a4271fb2fc"` | `"be1f2155-fc88-4908-8fc9-663b9f91ad6d"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 14:35:29 GMT"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"3c3b6b2d-eb3e-405b-ac41-dc5325337c77\""]` | `["\"e690684e-f21b-437f-bfde-9daac3f1a761\""]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["fef18c40-9b01-40c6-881a-fefa8e752c91"]` | `["4a438a40-1681-4a92-8547-c3715797b9b9"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["0c05e5d0-1362-4039-a9e5-e39cd6f14351"]` | `["268654b4-54d7-4c24-80ca-e31175fe8070"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798641329386 → 1798641329434 | masked | `1798641329386` | `1798641329434` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 27e4ba57-a7bf-4c28-aa1a-d75a375dd6ae → a1c1c91c-9384-4faa-9ae7-28b5ae2f2ac6 | masked | `"27e4ba57-a7bf-4c28-aa1a-d75a375dd6ae"` | `"a1c1c91c-9384-4faa-9ae7-28b5ae2f2ac6"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T14:35:29.3864771Z → 2026-12-30T14:35:29.4344343Z | masked | `"2026-12-30T14:35:29.3864771Z"` | `"2026-12-30T14:35:29.4344343Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): d1f1d8de-e745-4489-b9bf-5d685be11c30 → c83d74aa-819c-4fa5-9522-2a0a521013c3 | masked | `"d1f1d8de-e745-4489-b9bf-5d685be11c30"` | `"c83d74aa-819c-4fa5-9522-2a0a521013c3"` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 14:35:29 GMT"]` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"cc3fc82f-eb77-418d-9cfd-05edb2b61c22\""]` | `["\"1b321638-bf63-448e-acb3-17b74693534a\""]` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["db9d0daa-ae45-4dac-aafe-d4a187985495"]` | `["8098342b-2c0b-4de7-9f64-52cb3aa985b7"]` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["b347ad0b-cdeb-490d-b5d2-e4b853fc69f2"]` | `["393ac01e-56af-4515-b19b-8d6ac076250c"]` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T14:35:29.6599739Z → 2026-12-30T14:35:29.6604807Z | masked | `"2026-12-30T14:35:29.6599739Z"` | `"2026-12-30T14:35:29.6604807Z"` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798641329659 → 1798641329660 | masked | `1798641329659` | `1798641329660` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 9506d8ba-f93e-4701-9444-b5c64e892036 → bd702fa8-6a7f-4fd7-8a00-0a2ee1fbf030 | masked | `"9506d8ba-f93e-4701-9444-b5c64e892036"` | `"bd702fa8-6a7f-4fd7-8a00-0a2ee1fbf030"` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T14:35:29.6599739Z → 2026-12-30T14:35:29.6604807Z | masked | `"2026-12-30T14:35:29.6599739Z"` | `"2026-12-30T14:35:29.6604807Z"` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 26576302-1ef2-4112-b91e-28bf9c77d1dd → e8fcdb0b-fc8b-4603-b1d2-0629999a684e | masked | `"26576302-1ef2-4112-b91e-28bf9c77d1dd"` | `"e8fcdb0b-fc8b-4603-b1d2-0629999a684e"` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T14:35:29.6599739Z → 2026-12-30T14:35:29.6604807Z | masked | `"2026-12-30T14:35:29.6599739Z"` | `"2026-12-30T14:35:29.6604807Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 14:35:29 GMT"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"1d5467a1-7a60-4f46-adb9-69f68bb0ca18\""]` | `["\"ce65d7c9-72c7-49d5-858a-1d9d1816cb20\""]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["ca6ed2f5-e5a0-4534-bd87-2e916803033c"]` | `["2b6effe3-5bac-409d-b961-08dfbc4f8c06"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["6fb343f2-125d-473a-bf53-00880e06fe50"]` | `["ee4c9b5e-aab5-457e-8ffa-f762125587e5"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T14:35:29.3939237Z → 2026-12-30T14:35:29.3969661Z | masked | `"2026-12-30T14:35:29.3939237Z"` | `"2026-12-30T14:35:29.3969661Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798641329924 → 1798641329925 | masked | `1798641329924` | `1798641329925` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 35f2a9e8-37be-4688-9c2d-ef69ec2109cc → d01c8e2d-08c5-4a54-afa3-982662921438 | masked | `"35f2a9e8-37be-4688-9c2d-ef69ec2109cc"` | `"d01c8e2d-08c5-4a54-afa3-982662921438"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T14:35:29.9245396Z → 2026-12-30T14:35:29.9251128Z | masked | `"2026-12-30T14:35:29.9245396Z"` | `"2026-12-30T14:35:29.9251128Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 29c52c6e-7794-4032-b233-70ab82e32ab5 → 5d9764c3-a098-48c0-9df2-868e9b829382 | masked | `"29c52c6e-7794-4032-b233-70ab82e32ab5"` | `"5d9764c3-a098-48c0-9df2-868e9b829382"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T14:35:29.3939237Z → 2026-12-30T14:35:29.3969661Z | masked | `"2026-12-30T14:35:29.3939237Z"` | `"2026-12-30T14:35:29.3969661Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 14:35:29 GMT"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"8888af5a-06e1-4146-8496-2d860a7e21cf\""]` | `["\"05ea0f01-a486-40ff-adeb-0ce2549e379d\""]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["bda0a3b4-4735-41dc-94ee-37dd7b4a7eb3"]` | `["ffe7597b-89e5-4aa0-bd5b-2483a6efbfc2"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["d0cf8644-a332-483b-9754-87068504be7e"]` | `["12d61a5f-4048-49a3-83ad-64bf364d3639"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T14:35:29.6599739Z → 2026-12-30T14:35:29.6604807Z | masked | `"2026-12-30T14:35:29.6599739Z"` | `"2026-12-30T14:35:29.6604807Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 4e8b8ab0-9359-4679-a7a0-46aff44f497a → 2c6a389c-0849-4228-a69e-6008ac2eb3d5 | masked | `"4e8b8ab0-9359-4679-a7a0-46aff44f497a"` | `"2c6a389c-0849-4228-a69e-6008ac2eb3d5"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 0495d189-c600-4c7b-99a2-c908d912d73c → 565a0f0f-6614-4174-a203-093e3a96ebf2 | masked | `"0495d189-c600-4c7b-99a2-c908d912d73c"` | `"565a0f0f-6614-4174-a203-093e3a96ebf2"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T14:35:29.6599739Z → 2026-12-30T14:35:29.6604807Z | masked | `"2026-12-30T14:35:29.6599739Z"` | `"2026-12-30T14:35:29.6604807Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 14:35:29 GMT"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"a424d55c-e3f1-48ff-864f-d772c8a71210\""]` | `["\"3c0406d5-3dcd-4181-8f85-55be8c527671\""]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["e4c3bf60-4c0b-4892-bd54-f7d0bae205c1"]` | `["cee9f71f-6f76-4976-818c-ba6c16fdcc68"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.45"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["1c8795c5-6997-41fc-8649-027310a74df1"]` | `["ce5ee1e1-5050-4ca2-8d00-da81b804aa7e"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T14:35:29.3939237Z → 2026-12-30T14:35:29.3969661Z | masked | `"2026-12-30T14:35:29.3939237Z"` | `"2026-12-30T14:35:29.3969661Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798641329926 → 1798641329927 | masked | `1798641329926` | `1798641329927` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): ebc9611f-ba1b-4046-8868-c2a1dc8ecad5 → 421e1000-d671-49df-a650-d571e5c7575c | masked | `"ebc9611f-ba1b-4046-8868-c2a1dc8ecad5"` | `"421e1000-d671-49df-a650-d571e5c7575c"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T14:35:29.9266566Z → 2026-12-30T14:35:29.9271743Z | masked | `"2026-12-30T14:35:29.9266566Z"` | `"2026-12-30T14:35:29.9271743Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 7e90c6f9-dd18-49db-b067-d84435adcc1b → dd304358-4125-45e3-a9fb-5017db936ca0 | masked | `"7e90c6f9-dd18-49db-b067-d84435adcc1b"` | `"dd304358-4125-45e3-a9fb-5017db936ca0"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T14:35:29.3939237Z → 2026-12-30T14:35:29.3969661Z | masked | `"2026-12-30T14:35:29.3939237Z"` | `"2026-12-30T14:35:29.3969661Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 14:35:29 GMT"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"aeb20111-c065-48c8-b769-dee03cb88ee7\""]` | `["\"5b089c3b-5641-44e1-8618-6a866cffee38\""]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["b61e73ee-370e-4c60-a91c-11ff6fc0e804"]` | `["4cb493d2-b2d4-4158-a075-f5dcabd44529"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.35"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["c5d280e0-7c6b-4e4b-a632-d6618123566d"]` | `["88a24fbc-90d4-4ac5-b0f4-999917bdbe11"]` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T14:35:29.6599739Z → 2026-12-30T14:35:29.6604807Z | masked | `"2026-12-30T14:35:29.6599739Z"` | `"2026-12-30T14:35:29.6604807Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798641329927 → 1798641329928 | masked | `1798641329927` | `1798641329928` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 39fbbc70-8a9c-4d10-bc53-2484725a008b → e121dd7b-2b4f-48b3-822d-827d2a4310e8 | masked | `"39fbbc70-8a9c-4d10-bc53-2484725a008b"` | `"e121dd7b-2b4f-48b3-822d-827d2a4310e8"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T14:35:29.9276825Z → 2026-12-30T14:35:29.9282022Z | masked | `"2026-12-30T14:35:29.9276825Z"` | `"2026-12-30T14:35:29.9282022Z"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): aaf69077-60c6-4c19-8e60-508217f6d7b0 → 001d0805-31e9-42f1-ba6b-742285371f27 | masked | `"aaf69077-60c6-4c19-8e60-508217f6d7b0"` | `"001d0805-31e9-42f1-ba6b-742285371f27"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T14:35:29.6599739Z → 2026-12-30T14:35:29.6604807Z | masked | `"2026-12-30T14:35:29.6599739Z"` | `"2026-12-30T14:35:29.6604807Z"` |

## Recent Mirrored Requests

| Time | Method | Path | Status A → B | Latency A → B (ms) | Findings |
| :--- | :--- | :--- | :--- | :--- | ---: |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.550 → 3.049 | 0 |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.545 → 2.554 | 0 |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.586 → 3.640 | 0 |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.585 → 3.206 | 0 |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 3.028 → 2.753 | 0 |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.214 → 3.069 | 0 |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | 201 → 201 | 0.000 → 0.504 | 2 |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 3.027 → 48.621 | 0 |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 2.551 → 47.897 | 0 |
| 2026-12-30T14:35:29Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 3.196 → 47.957 | 0 |
| 2026-12-30T14:35:29Z | POST | `/api/v1/orders` | 201 → 201 | 0.000 → 0.507 | 1 |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | 200 → 200 | 0.573 → 0.000 | 2 |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | 200 → 200 | 0.514 → 0.000 | 1 |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1001` | 200 → 200 | 0.518 → 0.000 | 2 |
| 2026-12-30T14:35:29Z | GET | `/api/v1/orders/ord_1002` | 200 → 200 | 0.520 → 0.000 | 1 |

---
_Generated by WireTwin Live Shadow Diff_
