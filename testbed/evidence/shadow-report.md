# WireTwin Live Shadow Diff Report

- Generated: 2026-12-30T13:02:41Z
- Started: 2026-12-30T13:02:39Z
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
| Noise-masked differences | 129 |
| Mirror writes enabled | true |

## Endpoints

| Method | Template | Mirrored | Mismatches | Errors | Avg A (ms) | Avg B (ms) | Avg Δ (ms) |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| GET | `/api/v1/orders/{id}` | 4 | 4 | 0 | 0.518 | 0.128 | -0.389 |
| GET | `/api/v1/products/prod_basic` | 3 | 0 | 0 | 2.833 | 2.875 | +0.042 |
| GET | `/api/v1/products/prod_bundle` | 3 | 0 | 0 | 2.508 | 2.763 | +0.255 |
| GET | `/api/v1/products/prod_tail` | 3 | 0 | 0 | 2.801 | 48.477 | +45.676 |
| POST | `/api/v1/orders` | 2 | 2 | 0 | 0.257 | 0.000 | -0.256 |

## Findings

| Time | Method | Path | Category | Field | Message | Noise | A | B |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:02:39 GMT"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"4cf9c480-b48a-4ccc-b858-c7d5fae9b213\""]` | `["\"5d851301-285e-4418-a0bc-6ff61f4c6f4b\""]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["272461d2-f868-4c6c-a23b-3f0f276abd6b"]` | `["fc1f2841-e705-4750-936e-531b74a920e5"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.15"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["5aafccd0-d75f-455d-a0be-140e53a179ac"]` | `["0653c07c-4f06-4dc1-b908-973b96ab9a00"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635759781 → 1798635759784 | masked | `1798635759781` | `1798635759784` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): a4de53de-cb82-4329-98e7-a7ad63da5eb9 → 86c0ead2-cdcd-4d8b-a886-c0c7deccc4de | masked | `"a4de53de-cb82-4329-98e7-a7ad63da5eb9"` | `"86c0ead2-cdcd-4d8b-a886-c0c7deccc4de"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:02:39.7818197Z → 2026-12-30T13:02:39.7848888Z | masked | `"2026-12-30T13:02:39.7818197Z"` | `"2026-12-30T13:02:39.7848888Z"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): f1488ede-3775-4a72-875f-caef0ecab0e7 → 3d6046d6-ec24-4159-aa0a-196494fd5016 | masked | `"f1488ede-3775-4a72-875f-caef0ecab0e7"` | `"3d6046d6-ec24-4159-aa0a-196494fd5016"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:02:39 GMT"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"1c265c3d-efd1-4e66-aa36-6cd0017c430f\""]` | `["\"6db10a75-69ed-41dd-a74b-82b755f05972\""]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["7143d24d-0f54-4000-beeb-36dba1bee45d"]` | `["ad9ffddc-525c-4fa5-b66c-618fa9de7c21"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.25"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["d4c0df3f-1f16-44f8-ae26-87596332be95"]` | `["457fd4eb-cb58-4e6e-b916-fede15554871"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635759784 → 1798635759787 | masked | `1798635759784` | `1798635759787` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 3203a757-4cea-4da3-8cc8-be88055c7162 → 3f43828d-5c49-4c54-96cc-ab79bae222f1 | masked | `"3203a757-4cea-4da3-8cc8-be88055c7162"` | `"3f43828d-5c49-4c54-96cc-ab79bae222f1"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:02:39.7848888Z → 2026-12-30T13:02:39.7879937Z | masked | `"2026-12-30T13:02:39.7848888Z"` | `"2026-12-30T13:02:39.7879937Z"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 00c7bdf3-f43c-4973-88fc-55c145475f6c → 50640d2d-3f88-425d-aaca-8c2c134e8cff | masked | `"00c7bdf3-f43c-4973-88fc-55c145475f6c"` | `"50640d2d-3f88-425d-aaca-8c2c134e8cff"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:02:39 GMT"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"39fc3bcc-fe0b-4199-b37f-e4a80cfaf7eb\""]` | `["\"d70b6358-d527-41a8-a3ec-ff225b80a456\""]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["f78f37b6-7983-43f4-8238-4670dc102669"]` | `["31ce5b12-168a-4233-84a9-3f9ecaa2b3d1"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.35"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["d01d0d80-4c35-4ac8-a63e-e57e8f84d3bd"]` | `["6772878d-b240-472c-8e65-4cee64c656d9"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635759791 → 1798635759793 | masked | `1798635759791` | `1798635759793` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): aaadb429-b239-4746-a5a1-b80113d75f89 → 5959c792-350b-4595-8ed4-777854b9a357 | masked | `"aaadb429-b239-4746-a5a1-b80113d75f89"` | `"5959c792-350b-4595-8ed4-777854b9a357"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:02:39.7911387Z → 2026-12-30T13:02:39.793733Z | masked | `"2026-12-30T13:02:39.7911387Z"` | `"2026-12-30T13:02:39.793733Z"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): ea73b5f9-c6e9-475a-a106-020d11d756d8 → 7a68d809-bf76-43fe-a204-1e0540c2eb84 | masked | `"ea73b5f9-c6e9-475a-a106-020d11d756d8"` | `"7a68d809-bf76-43fe-a204-1e0540c2eb84"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:02:39 GMT"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"b49ce2cc-ab85-4026-a4ff-df3d1d0204ba\""]` | `["\"97fe821b-99c8-4532-8607-4a76e2a07f9e\""]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["103267eb-5b20-478c-8c7c-69f62a4d5eee"]` | `["63f4d91f-aef9-4a1a-9e80-ad28bc7bbc68"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["591bac1c-25e4-461b-bbdd-bf202f019567"]` | `["254b03ed-7500-4254-bdf6-904683a48403"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635759794 → 1798635759796 | masked | `1798635759794` | `1798635759796` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): f6db73ff-fee7-42d1-86eb-0bef0db79eda → 67785f75-d246-43f0-b3ec-ad16cc79c54c | masked | `"f6db73ff-fee7-42d1-86eb-0bef0db79eda"` | `"67785f75-d246-43f0-b3ec-ad16cc79c54c"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:02:39.7942403Z → 2026-12-30T13:02:39.7968451Z | masked | `"2026-12-30T13:02:39.7942403Z"` | `"2026-12-30T13:02:39.7968451Z"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 2de35a17-99c0-4b82-aba7-49f0aff8bdac → 6a095c1f-0905-4527-bef7-5fede5f0d7f2 | masked | `"2de35a17-99c0-4b82-aba7-49f0aff8bdac"` | `"6a095c1f-0905-4527-bef7-5fede5f0d7f2"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:02:39 GMT"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"a912099d-e717-43de-8bb2-bedb6ca8fbec\""]` | `["\"604f575a-9003-4706-a77f-bbf223c3c146\""]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["13566f4a-2d01-44be-a101-66a5be47904b"]` | `["53908174-881c-4ec9-a442-aa6cd53f6bdd"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.15"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["8cb14c87-0354-4083-a922-1b1b0db3fcc1"]` | `["5d5d09f2-b646-4ddc-8c11-73a97a4a1ef1"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635759800 → 1798635759803 | masked | `1798635759800` | `1798635759803` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 4535d71b-d161-40b7-95c4-8d0ff6112c75 → 0a56a41c-e2bd-4dbc-8f2a-562de6cce7d4 | masked | `"4535d71b-d161-40b7-95c4-8d0ff6112c75"` | `"0a56a41c-e2bd-4dbc-8f2a-562de6cce7d4"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:02:39.8005322Z → 2026-12-30T13:02:39.8034932Z | masked | `"2026-12-30T13:02:39.8005322Z"` | `"2026-12-30T13:02:39.8034932Z"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 3399cb99-1915-4bb0-ad41-fab3b3f53f01 → b1cce8d2-49ca-4784-9395-441aaa2cdee6 | masked | `"3399cb99-1915-4bb0-ad41-fab3b3f53f01"` | `"b1cce8d2-49ca-4784-9395-441aaa2cdee6"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:02:39 GMT"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"8216d92d-7ae2-4c85-b096-3986b6450bde\""]` | `["\"4537f400-f2a3-4858-9dc2-dedbfe97e7a9\""]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["15e3d161-1832-4511-87d2-33ccdac54e24"]` | `["6d4e23c4-942d-4813-84bc-a79e941bdedd"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.45"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["a4ce7f80-1133-4a23-b0f0-e4c3e870a028"]` | `["266a1d15-c417-445f-a56e-8ee8f34436f8"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635759803 → 1798635759807 | masked | `1798635759803` | `1798635759807` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 2ba41d3d-52f5-4693-b33f-25b8c307e694 → 62202b7f-603f-4ae2-ba65-9970adaf4bfe | masked | `"2ba41d3d-52f5-4693-b33f-25b8c307e694"` | `"62202b7f-603f-4ae2-ba65-9970adaf4bfe"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:02:39.8034932Z → 2026-12-30T13:02:39.8072079Z | masked | `"2026-12-30T13:02:39.8034932Z"` | `"2026-12-30T13:02:39.8072079Z"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): cdc0f0e6-d646-455c-84d2-ce8dcfa7cb9f → 92fff4bd-8706-42e0-a889-025806e83b6a | masked | `"cdc0f0e6-d646-455c-84d2-ce8dcfa7cb9f"` | `"92fff4bd-8706-42e0-a889-025806e83b6a"` |
| 2026-12-30T13:02:39Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:02:39 GMT"]` |
| 2026-12-30T13:02:39Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"0d573bb0-ad24-44bd-9e02-6a42d2ac52e3\""]` | `["\"45cf2518-23fd-4e78-8154-07d5c7a3aee1\""]` |
| 2026-12-30T13:02:39Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["817e2360-30fd-451b-9309-9a8a312424e7"]` | `["a8bb616f-4d45-4b84-8557-f472095e9317"]` |
| 2026-12-30T13:02:39Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.35"]` |
| 2026-12-30T13:02:39Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["468a4c08-ca76-41c8-97c0-1ccf8800137c"]` | `["22be9e72-eb0b-488a-8efd-f8b22157d582"]` |
| 2026-12-30T13:02:39Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T13:02:39.8051488Z → 2026-12-30T13:02:39.8077266Z | masked | `"2026-12-30T13:02:39.8051488Z"` | `"2026-12-30T13:02:39.8077266Z"` |
| 2026-12-30T13:02:39Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635759805 → 1798635759807 | masked | `1798635759805` | `1798635759807` |
| 2026-12-30T13:02:39Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 0cca5703-f933-4b41-b826-dee0abf86a0b → 0144577a-4f47-4f53-ab28-5b3836313493 | masked | `"0cca5703-f933-4b41-b826-dee0abf86a0b"` | `"0144577a-4f47-4f53-ab28-5b3836313493"` |
| 2026-12-30T13:02:39Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:02:39.8051488Z → 2026-12-30T13:02:39.8077266Z | masked | `"2026-12-30T13:02:39.8051488Z"` | `"2026-12-30T13:02:39.8077266Z"` |
| 2026-12-30T13:02:39Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 9f3acc2b-849e-4f50-a200-15512ee2a7b9 → 77895ada-7275-4fad-b805-0d7c1c7d9f3c | masked | `"9f3acc2b-849e-4f50-a200-15512ee2a7b9"` | `"77895ada-7275-4fad-b805-0d7c1c7d9f3c"` |
| 2026-12-30T13:02:39Z | POST | `/api/v1/orders` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T13:02:39Z | POST | `/api/v1/orders` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-30T13:02:39Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T13:02:39.8051488Z → 2026-12-30T13:02:39.8077266Z | masked | `"2026-12-30T13:02:39.8051488Z"` | `"2026-12-30T13:02:39.8077266Z"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:02:39 GMT"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"64d70385-63c5-49c5-9d49-bcf4b5bcc9f4\""]` | `["\"2e0b5e96-8469-4877-8cab-667867445def\""]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["72d3fd25-8664-4e4c-a712-84cbda37c221"]` | `["b1975994-93be-4510-b92b-fc7d42dd0379"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.45"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["6fcb97ba-098b-43cb-a5cc-efc850a6a475"]` | `["197bee43-0341-44eb-b1c1-05edd4107011"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635759778 → 1798635759827 | masked | `1798635759778` | `1798635759827` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 13e6962d-9d56-471d-9757-edec6dfc22cb → 3e36179d-5091-4e94-af92-d39efbf767b1 | masked | `"13e6962d-9d56-471d-9757-edec6dfc22cb"` | `"3e36179d-5091-4e94-af92-d39efbf767b1"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:02:39.778039Z → 2026-12-30T13:02:39.8274503Z | masked | `"2026-12-30T13:02:39.778039Z"` | `"2026-12-30T13:02:39.8274503Z"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 2b6ba054-9d4d-4552-a086-bbbda67a3d19 → 514d7c15-69a9-4809-ad04-38d09d03e429 | masked | `"2b6ba054-9d4d-4552-a086-bbbda67a3d19"` | `"514d7c15-69a9-4809-ad04-38d09d03e429"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:02:39 GMT"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"041c82f1-c1d5-4bee-a0bf-f966ae2ef831\""]` | `["\"05bed7d0-ead2-41d5-b4ae-4c00501738e0\""]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["c8155dc8-5571-4bb8-b02d-991dc39f96e4"]` | `["58340882-1df4-4bc3-93be-87f691f5e063"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.45"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["e597eeb8-73a5-492c-b405-8c096a6c875d"]` | `["7ae4fe76-efe8-4ccd-9dc1-ed45031e85c7"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635759787 → 1798635759836 | masked | `1798635759787` | `1798635759836` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 2a98c486-1bf3-4e5b-b1e8-6a89cee989b4 → e740097d-4877-4019-ae6c-20d8e775abf5 | masked | `"2a98c486-1bf3-4e5b-b1e8-6a89cee989b4"` | `"e740097d-4877-4019-ae6c-20d8e775abf5"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:02:39.7879937Z → 2026-12-30T13:02:39.8361255Z | masked | `"2026-12-30T13:02:39.7879937Z"` | `"2026-12-30T13:02:39.8361255Z"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): a1518fb3-6ba9-4eb8-a110-78aec3b08523 → 76be343e-dd6d-4f52-801e-33e980456a5d | masked | `"a1518fb3-6ba9-4eb8-a110-78aec3b08523"` | `"76be343e-dd6d-4f52-801e-33e980456a5d"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:02:39 GMT"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"74609f26-153a-4a7e-b8e8-4814f6d24b52\""]` | `["\"195d3cd1-c55a-49a6-a939-5b919efc7bc8\""]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["97ec44dc-9669-4c09-af0e-722b00950677"]` | `["7dd00d9a-38eb-4148-8eae-3b1a2dc0e915"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.15"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["196fd82e-c5dd-49c5-88c8-f45808798d9b"]` | `["a0203ac5-8663-42c8-8e68-d63b5af06b2f"]` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635759797 → 1798635759845 | masked | `1798635759797` | `1798635759845` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): e37b1a7d-135f-48da-a13a-1b2289c46d1d → 3598f593-e8ba-4692-93a7-6c38df35f06a | masked | `"e37b1a7d-135f-48da-a13a-1b2289c46d1d"` | `"3598f593-e8ba-4692-93a7-6c38df35f06a"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:02:39.7973594Z → 2026-12-30T13:02:39.845246Z | masked | `"2026-12-30T13:02:39.7973594Z"` | `"2026-12-30T13:02:39.845246Z"` |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): e7b706f3-dfcf-4855-8d95-6eccc0efdf6b → 7b56cfae-22fe-4cc1-b851-b520fac3a434 | masked | `"e7b706f3-dfcf-4855-8d95-6eccc0efdf6b"` | `"7b56cfae-22fe-4cc1-b851-b520fac3a434"` |
| 2026-12-30T13:02:40Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:02:40 GMT"]` |
| 2026-12-30T13:02:40Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"42a6926e-6deb-4d95-b717-33749464022e\""]` | `["\"1d75306a-cc4d-4e20-a185-108471efebfc\""]` |
| 2026-12-30T13:02:40Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["5a9081c1-1a2c-4709-813c-b65d73ea55c6"]` | `["ad96a731-fc47-4f11-9d43-6b4c71b1befb"]` |
| 2026-12-30T13:02:40Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["4f4fee20-7e0a-4016-bff1-d39a36db6bc0"]` | `["8da86d09-9504-456a-9182-9515a7977775"]` |
| 2026-12-30T13:02:40Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 97094766-8cec-48dd-885f-e81817f8b61d → 13414c3e-5a4f-4004-9951-e4eba596d7bb | masked | `"97094766-8cec-48dd-885f-e81817f8b61d"` | `"13414c3e-5a4f-4004-9951-e4eba596d7bb"` |
| 2026-12-30T13:02:40Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 02109fd3-1f22-4be2-b9f9-51739801af0f → 6bc0358c-d061-4af0-9f8e-ff128835f9be | masked | `"02109fd3-1f22-4be2-b9f9-51739801af0f"` | `"6bc0358c-d061-4af0-9f8e-ff128835f9be"` |
| 2026-12-30T13:02:40Z | POST | `/api/v1/orders` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:02:40 GMT"]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"8b9cd5fc-6c39-4c5b-8e25-4852a9cebc09\""]` | `["\"7a778fd3-6c7c-4b9b-800d-833710d34714\""]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["feda0bb2-8e51-4e10-accc-1ef826f53f1e"]` | `["9463f237-7fd4-4433-abce-e91a4c79ac11"]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["de649c4c-e7fd-45c4-bf31-be47a792418d"]` | `["1c1cb62a-8f9c-4caf-94ce-9f0c052fa32d"]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T13:02:39.8051488Z → 2026-12-30T13:02:39.8077266Z | masked | `"2026-12-30T13:02:39.8051488Z"` | `"2026-12-30T13:02:39.8077266Z"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): bfd4569a-d8eb-4d36-8f1a-d17f399e3a41 → bd7ae195-a8d1-4fff-9001-a06c0538f94e | masked | `"bfd4569a-d8eb-4d36-8f1a-d17f399e3a41"` | `"bd7ae195-a8d1-4fff-9001-a06c0538f94e"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 35803218-b15c-4bf2-b651-b4b761657132 → 6af1fcb1-8065-4637-aafa-c09a1cacf1ac | masked | `"35803218-b15c-4bf2-b651-b4b761657132"` | `"6af1fcb1-8065-4637-aafa-c09a1cacf1ac"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T13:02:39.8051488Z → 2026-12-30T13:02:39.8077266Z | masked | `"2026-12-30T13:02:39.8051488Z"` | `"2026-12-30T13:02:39.8077266Z"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:02:40 GMT"]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"7dc5b94b-05b6-457f-9d18-526dff8a4ce9\""]` | `["\"9232e9f3-a971-4d93-97a3-23d5ce5baf61\""]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["5e8424d8-4a77-4772-afa2-09544779d8eb"]` | `["add89fcc-4c83-4f95-836a-e65ab8c464f4"]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.45"]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["f02d5f6f-4a08-494a-b738-4dab02e7345e"]` | `["f953b85c-f608-4182-be4d-a97b5c19ee85"]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 348fb34e-d970-4fed-b860-371e4755ac91 → 8a3520ec-59dd-497d-954c-6a522b296f16 | masked | `"348fb34e-d970-4fed-b860-371e4755ac91"` | `"8a3520ec-59dd-497d-954c-6a522b296f16"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:02:40.3280861Z → 2026-12-30T13:02:40.3286043Z | masked | `"2026-12-30T13:02:40.3280861Z"` | `"2026-12-30T13:02:40.3286043Z"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 7e18c4be-93d6-4034-a415-4594f9185d97 → 08d43c6c-3aad-4970-8872-b847b5473415 | masked | `"7e18c4be-93d6-4034-a415-4594f9185d97"` | `"08d43c6c-3aad-4970-8872-b847b5473415"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:02:40 GMT"]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"441d830c-573a-4809-9e81-613252bae971\""]` | `["\"fdd0919b-f3e0-4cde-bcf7-472920a97ce6\""]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["68ceb386-58fd-45ff-8cb6-c87bb27c62b5"]` | `["8256198c-81fe-4852-a803-4a644ca2ccbe"]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["f9f5b8c2-5eec-4d53-81d3-ae0127ec7073"]` | `["28872af0-16c7-4397-88eb-e951e8c1ba92"]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T13:02:39.8051488Z → 2026-12-30T13:02:39.8077266Z | masked | `"2026-12-30T13:02:39.8051488Z"` | `"2026-12-30T13:02:39.8077266Z"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 7909ceac-e73e-4574-9825-98d25418011d → 8add24e9-0493-476d-821e-38c894b4d6ba | masked | `"7909ceac-e73e-4574-9825-98d25418011d"` | `"8add24e9-0493-476d-821e-38c894b4d6ba"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 8c78f426-5552-4936-ad3d-acca058bf07b → a81d8ca0-64d6-42c6-b9e9-c57c0419a978 | masked | `"8c78f426-5552-4936-ad3d-acca058bf07b"` | `"a81d8ca0-64d6-42c6-b9e9-c57c0419a978"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T13:02:39.8051488Z → 2026-12-30T13:02:39.8077266Z | masked | `"2026-12-30T13:02:39.8051488Z"` | `"2026-12-30T13:02:39.8077266Z"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:02:40 GMT"]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"ae5b639c-4619-4d19-9435-22a4140d833f\""]` | `["\"81192b78-2e20-4fbe-a42b-fa044bd31c60\""]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["b05d4d46-f1c3-4568-b37e-b89a42a098a3"]` | `["84074ca3-2852-4fe9-bc8c-86601712957f"]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.45"]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["d14cd6ac-b461-4ca7-b58c-a13b69884ef0"]` | `["14931d4c-aca8-42a3-b72f-d439e5260299"]` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 5e8e3cd5-1e83-47e6-8095-47a9de5749e6 → 0d7d0760-6733-4210-b409-c6efb432ae7e | masked | `"5e8e3cd5-1e83-47e6-8095-47a9de5749e6"` | `"0d7d0760-6733-4210-b409-c6efb432ae7e"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:02:40.3301568Z → 2026-12-30T13:02:40.3306723Z | masked | `"2026-12-30T13:02:40.3301568Z"` | `"2026-12-30T13:02:40.3306723Z"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 12716fd0-0f61-48bc-bda5-566ed4a6c285 → c881ddbd-11ff-4abd-9548-ccfd5614236c | masked | `"12716fd0-0f61-48bc-bda5-566ed4a6c285"` | `"c881ddbd-11ff-4abd-9548-ccfd5614236c"` |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |

## Recent Mirrored Requests

| Time | Method | Path | Status A → B | Latency A → B (ms) | Findings |
| :--- | :--- | :--- | :--- | :--- | ---: |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 3.277 → 3.069 | 0 |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.536 → 3.105 | 0 |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.570 → 2.594 | 0 |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.572 → 2.605 | 0 |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.653 → 2.961 | 0 |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.418 → 2.581 | 0 |
| 2026-12-30T13:02:39Z | POST | `/api/v1/orders` | 201 → 201 | 0.000 → 0.000 | 2 |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 3.233 → 49.411 | 0 |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 2.564 → 48.132 | 0 |
| 2026-12-30T13:02:39Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 2.607 → 47.887 | 0 |
| 2026-12-30T13:02:40Z | POST | `/api/v1/orders` | 201 → 201 | 0.513 → 0.000 | 1 |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | 200 → 200 | 0.000 → 0.511 | 2 |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | 200 → 200 | 1.037 → 0.000 | 1 |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1001` | 200 → 200 | 0.519 → 0.000 | 2 |
| 2026-12-30T13:02:40Z | GET | `/api/v1/orders/ord_1002` | 200 → 200 | 0.516 → 0.000 | 1 |

---
_Generated by WireTwin Live Shadow Diff_
