# WireTwin Live Shadow Diff Report

- Generated: 2026-12-31T02:19:00Z
- Started: 2026-12-31T02:18:59Z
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
| Noise-masked differences | 141 |
| Mirror writes enabled | true |

## Endpoints

| Method | Template | Mirrored | Mismatches | Errors | Avg A (ms) | Avg B (ms) | Avg Δ (ms) |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| GET | `/api/v1/orders/{id}` | 4 | 4 | 0 | 0.127 | 0.565 | +0.438 |
| GET | `/api/v1/products/prod_basic` | 3 | 0 | 0 | 2.895 | 2.894 | +0.000 |
| GET | `/api/v1/products/prod_bundle` | 3 | 0 | 0 | 2.727 | 2.983 | +0.256 |
| GET | `/api/v1/products/prod_tail` | 3 | 0 | 0 | 2.594 | 48.531 | +45.937 |
| POST | `/api/v1/orders` | 2 | 2 | 0 | 0.394 | 0.258 | -0.135 |

## Findings

| Time | Method | Path | Category | Field | Message | Noise | A | B |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Thu, 31 Dec 2026 02:18:59 GMT"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"56cce023-90e4-4d5a-a1b6-f4f39a92ec06\""]` | `["\"ec931765-b946-4471-8302-117d11badfe1\""]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["24b546bb-8987-43b4-9ff2-b6779f9fa0b3"]` | `["e90966dd-bb6d-45e2-b4c1-21afb5e64467"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.35"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["96582109-a083-40aa-9c0e-88e8e0eef51c"]` | `["f4461a55-ff66-488c-80a3-ff8bbe490b0f"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798683539559 → 1798683539562 | masked | `1798683539559` | `1798683539562` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 82237bbf-5963-4140-a6ff-2acd8c298871 → 69155976-f859-4360-bf49-55e2976d64ef | masked | `"82237bbf-5963-4140-a6ff-2acd8c298871"` | `"69155976-f859-4360-bf49-55e2976d64ef"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T02:18:59.559208Z → 2026-12-31T02:18:59.5622546Z | masked | `"2026-12-31T02:18:59.559208Z"` | `"2026-12-31T02:18:59.5622546Z"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 4ea48f82-f019-4d77-aef9-fbe3c0d4d1c3 → 79ed4367-2fe4-48db-b9b7-d257635a5395 | masked | `"4ea48f82-f019-4d77-aef9-fbe3c0d4d1c3"` | `"79ed4367-2fe4-48db-b9b7-d257635a5395"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Thu, 31 Dec 2026 02:18:59 GMT"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"0d64da37-48f9-4b14-b27a-86c38f2fb212\""]` | `["\"9f006ecf-0ef0-4365-a87d-58cc2a16ba2d\""]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["2308f643-e429-43df-99c1-e7e6303d49a4"]` | `["1d8d455a-7598-46b4-9dcb-f3100e03e56a"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.35"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["377dd88d-055a-4329-af65-dc93c69d204d"]` | `["d947a426-bec4-46c9-ae7f-cc5af3026bbb"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798683539562 → 1798683539565 | masked | `1798683539562` | `1798683539565` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 26583832-d9b1-4a5a-b914-7fb709aec46a → 45418a26-d295-4b6a-8a97-3ff10caa0134 | masked | `"26583832-d9b1-4a5a-b914-7fb709aec46a"` | `"45418a26-d295-4b6a-8a97-3ff10caa0134"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T02:18:59.5627712Z → 2026-12-31T02:18:59.5653262Z | masked | `"2026-12-31T02:18:59.5627712Z"` | `"2026-12-31T02:18:59.5653262Z"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): e68ee5c3-e448-4481-bf69-a9c589ef0f15 → 3ddb3de4-6923-43cf-9339-a4c1f41d50ef | masked | `"e68ee5c3-e448-4481-bf69-a9c589ef0f15"` | `"3ddb3de4-6923-43cf-9339-a4c1f41d50ef"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Thu, 31 Dec 2026 02:18:59 GMT"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"5125abf5-5675-4611-b651-35ca32382d16\""]` | `["\"69f2e2bc-26b2-49dd-887a-b00cacaebafe\""]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["7cee8ab0-d39e-4cff-b246-6534ffd71ca4"]` | `["13a64a30-7e69-43de-b245-60edd43180c7"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.25"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["819fd3fe-2de7-4465-89df-81f931da4d1e"]` | `["2944ea2c-30c7-489a-be82-df016f480427"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798683539568 → 1798683539571 | masked | `1798683539568` | `1798683539571` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 9c066d5f-424f-4265-a124-963072b8473d → 2807d1fc-7616-4b44-ace5-752b9c265bd5 | masked | `"9c066d5f-424f-4265-a124-963072b8473d"` | `"2807d1fc-7616-4b44-ace5-752b9c265bd5"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T02:18:59.5684366Z → 2026-12-31T02:18:59.5715141Z | masked | `"2026-12-31T02:18:59.5684366Z"` | `"2026-12-31T02:18:59.5715141Z"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): ecbd529e-a8f2-447a-a5e1-3d6384367781 → 1bca068a-e9b3-4b76-b0ea-583b92c0202b | masked | `"ecbd529e-a8f2-447a-a5e1-3d6384367781"` | `"1bca068a-e9b3-4b76-b0ea-583b92c0202b"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Thu, 31 Dec 2026 02:18:59 GMT"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"81f53706-8283-4979-8bb8-ca84b017e9dc\""]` | `["\"b69b7fe9-346d-4038-9184-cfe15de62798\""]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["3bf69176-f34c-44be-ac6b-95034f19be8f"]` | `["8debcb1d-9e7b-4c7a-9097-a036e29bf7d7"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.25"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["3d1923e9-3402-4457-997e-19c2f09753c5"]` | `["4f3bf21d-7e06-4135-91ba-20726bc074f9"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798683539571 → 1798683539574 | masked | `1798683539571` | `1798683539574` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 6d8a3973-08a7-41ea-bcdd-6b20bb6a35da → 7bb71ac3-7b84-4efe-8f1f-219236596985 | masked | `"6d8a3973-08a7-41ea-bcdd-6b20bb6a35da"` | `"7bb71ac3-7b84-4efe-8f1f-219236596985"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T02:18:59.5710004Z → 2026-12-31T02:18:59.5746881Z | masked | `"2026-12-31T02:18:59.5710004Z"` | `"2026-12-31T02:18:59.5746881Z"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 0b8513db-9dfe-4136-a3d5-bac4f2b78a40 → dbe77d73-8f6d-468f-bb63-b656a3eae996 | masked | `"0b8513db-9dfe-4136-a3d5-bac4f2b78a40"` | `"dbe77d73-8f6d-468f-bb63-b656a3eae996"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Thu, 31 Dec 2026 02:18:59 GMT"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"28600e07-f390-4425-aff3-91154b3f072d\""]` | `["\"a0616aeb-078c-48a9-8102-77e18712fbd6\""]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["04e9bbad-1ce9-4719-ba84-cfbee1fc169c"]` | `["050dfce8-b32a-420a-98cc-91fd8143f7d9"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.25"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["ada41455-d6d0-4c9e-b26a-0412384de57a"]` | `["c7ef9792-9538-4071-a03e-252331785fdf"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798683539578 → 1798683539580 | masked | `1798683539578` | `1798683539580` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 7005da95-4215-4694-abe9-3f2d69fcdbd4 → 0bcd6e1e-af1d-4913-9076-f1d7a86dd59a | masked | `"7005da95-4215-4694-abe9-3f2d69fcdbd4"` | `"0bcd6e1e-af1d-4913-9076-f1d7a86dd59a"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T02:18:59.5783774Z → 2026-12-31T02:18:59.5809341Z | masked | `"2026-12-31T02:18:59.5783774Z"` | `"2026-12-31T02:18:59.5809341Z"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 910c2fd2-75fd-48f1-8e6d-289b0e5cbef4 → 354ba5af-6176-4923-981f-86449cc672cd | masked | `"910c2fd2-75fd-48f1-8e6d-289b0e5cbef4"` | `"354ba5af-6176-4923-981f-86449cc672cd"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Thu, 31 Dec 2026 02:18:59 GMT"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"c3e1f546-d666-4756-86e8-6751d270672f\""]` | `["\"302db46f-6825-49c4-a75e-97bb568d2fa9\""]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["98b6085d-7910-422e-8944-b1c0c97fada9"]` | `["0c45a682-3419-47a3-b12c-7efb8f486343"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.45"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["229dc6d3-6bac-4998-8ace-f29471527265"]` | `["236e0eb5-3e18-4c81-9791-12d241804745"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798683539580 → 1798683539584 | masked | `1798683539580` | `1798683539584` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): de1053fd-765a-4a3f-9225-025261d71922 → c1449e27-9aa0-41c7-9bea-cde2b812f393 | masked | `"de1053fd-765a-4a3f-9225-025261d71922"` | `"c1449e27-9aa0-41c7-9bea-cde2b812f393"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T02:18:59.5809341Z → 2026-12-31T02:18:59.5842007Z | masked | `"2026-12-31T02:18:59.5809341Z"` | `"2026-12-31T02:18:59.5842007Z"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 2e1d4a49-9f81-4c49-8644-71fd365ff95f → 6f7655d9-b1d1-4acd-9091-dc5c2fca06c9 | masked | `"2e1d4a49-9f81-4c49-8644-71fd365ff95f"` | `"6f7655d9-b1d1-4acd-9091-dc5c2fca06c9"` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Thu, 31 Dec 2026 02:18:59 GMT"]` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"fcd757c5-2459-477f-a533-38b9e09dd91c\""]` | `["\"f40acc9e-3b98-40d7-b3ff-d349d41f7350\""]` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["041068eb-abb5-44b6-b11a-7713e3a6c961"]` | `["23caa141-5a51-4f64-add0-5f4115d31eea"]` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.25"]` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["1140b8bd-7aa9-4307-9e0c-84f56c4ac22a"]` | `["1506f486-85d8-40cd-b01c-570a127f24aa"]` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-31T02:18:59.582021Z → 2026-12-31T02:18:59.5852553Z | masked | `"2026-12-31T02:18:59.582021Z"` | `"2026-12-31T02:18:59.5852553Z"` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798683539582 → 1798683539585 | masked | `1798683539582` | `1798683539585` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 41f9a4c8-91ed-43b5-970c-161732065205 → 62fc3bac-5cad-4dc7-9a62-1f27a15e7fe9 | masked | `"41f9a4c8-91ed-43b5-970c-161732065205"` | `"62fc3bac-5cad-4dc7-9a62-1f27a15e7fe9"` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T02:18:59.582021Z → 2026-12-31T02:18:59.5852553Z | masked | `"2026-12-31T02:18:59.582021Z"` | `"2026-12-31T02:18:59.5852553Z"` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): f13a525f-1c5a-4886-a1c4-ef4fd5e70fba → 1fbc9883-4630-40a7-b352-171ddaf36ca7 | masked | `"f13a525f-1c5a-4886-a1c4-ef4fd5e70fba"` | `"1fbc9883-4630-40a7-b352-171ddaf36ca7"` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-31T02:18:59.582021Z → 2026-12-31T02:18:59.5852553Z | masked | `"2026-12-31T02:18:59.582021Z"` | `"2026-12-31T02:18:59.5852553Z"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Thu, 31 Dec 2026 02:18:59 GMT"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"0aa45d26-e8d7-4d75-a4af-435c84afb973\""]` | `["\"f1e95095-189f-43f4-bb7f-e7444465aeda\""]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["be91696a-3c6a-429d-a26f-308a4083f5ff"]` | `["2299d560-1801-460f-b6a3-7f31b0e89c31"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.45"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["bf99843f-bac7-4dc5-9482-ce1878b9c7a4"]` | `["fbcb9401-1783-4f89-b5a1-23f55be9f534"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798683539555 → 1798683539604 | masked | `1798683539555` | `1798683539604` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 42a0159c-af14-48da-99a0-880f66f30255 → 9f88cdcd-904e-453c-8252-b4f6729ff9f3 | masked | `"42a0159c-af14-48da-99a0-880f66f30255"` | `"9f88cdcd-904e-453c-8252-b4f6729ff9f3"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T02:18:59.5556724Z → 2026-12-31T02:18:59.6049463Z | masked | `"2026-12-31T02:18:59.5556724Z"` | `"2026-12-31T02:18:59.6049463Z"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): f5c1ffb4-df0f-431e-b9b8-a69a05809cb2 → cea23ae2-b5ea-4eaa-81d3-1fe027c14dc2 | masked | `"f5c1ffb4-df0f-431e-b9b8-a69a05809cb2"` | `"cea23ae2-b5ea-4eaa-81d3-1fe027c14dc2"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Thu, 31 Dec 2026 02:18:59 GMT"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"21ddc492-c38d-46b7-8831-4499668058fd\""]` | `["\"76b65db4-5dc6-49e9-92ea-9e3dc665ed0c\""]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["eddbb050-d717-4c44-8d81-94352ab5a89a"]` | `["a5ae3b54-b41b-4f82-88fd-0640ee6e30d7"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.45"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["a98a0c51-9234-491d-a898-c15881b6ea20"]` | `["ca54d573-f7d7-4a6f-ae21-e94d1ae12886"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798683539565 → 1798683539613 | masked | `1798683539565` | `1798683539613` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 51300e2d-f6e8-4ebd-9a84-1d8276f1d730 → 42cd7397-48b0-4aff-8f27-38036b345267 | masked | `"51300e2d-f6e8-4ebd-9a84-1d8276f1d730"` | `"42cd7397-48b0-4aff-8f27-38036b345267"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T02:18:59.5653262Z → 2026-12-31T02:18:59.6133167Z | masked | `"2026-12-31T02:18:59.5653262Z"` | `"2026-12-31T02:18:59.6133167Z"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 0501fd0c-6d50-406c-80c9-8a9e293149cc → f646a7da-ba65-417c-8386-d6eb4a2cef9a | masked | `"0501fd0c-6d50-406c-80c9-8a9e293149cc"` | `"f646a7da-ba65-417c-8386-d6eb4a2cef9a"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Thu, 31 Dec 2026 02:18:59 GMT"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"b75453ae-b346-4558-8957-8db881033612\""]` | `["\"f0e033f4-3445-4afb-b9cc-62f0baef3e60\""]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["00d783ab-809e-4d43-af79-76f2483703c9"]` | `["ddb7b55b-3538-4790-b54b-830b3c596b62"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["8a81f6be-ab2e-4686-8046-20fcc5677898"]` | `["0cc3b445-e3cf-403e-8f36-fd043b36e5e2"]` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798683539575 → 1798683539622 | masked | `1798683539575` | `1798683539622` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): a0c03260-4508-4c1c-baf7-3005724c8615 → 79488244-4e3e-408d-8505-b44059618792 | masked | `"a0c03260-4508-4c1c-baf7-3005724c8615"` | `"79488244-4e3e-408d-8505-b44059618792"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T02:18:59.5752813Z → 2026-12-31T02:18:59.6229917Z | masked | `"2026-12-31T02:18:59.5752813Z"` | `"2026-12-31T02:18:59.6229917Z"` |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): f9cdb3da-0881-4dcf-840c-fa50391278e7 → 9503f91b-acd2-4457-983c-80aba27dec29 | masked | `"f9cdb3da-0881-4dcf-840c-fa50391278e7"` | `"9503f91b-acd2-4457-983c-80aba27dec29"` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Thu, 31 Dec 2026 02:18:59 GMT"]` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"52288523-890e-4b35-b513-21da0a1d7048\""]` | `["\"4f5c0912-3224-40eb-b767-af443b3e96e4\""]` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["d700cf52-ff3b-40aa-bbb6-68faca99d95e"]` | `["d862c9b1-ad22-48a7-9cfe-f3fb7bd46ba3"]` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.45"]` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["878fdcc7-ec96-457e-9ce4-5dd6ae904c09"]` | `["29020dc6-3750-4269-812b-29821512ecac"]` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-31T02:18:59.8338917Z → 2026-12-31T02:18:59.8346803Z | masked | `"2026-12-31T02:18:59.8338917Z"` | `"2026-12-31T02:18:59.8346803Z"` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798683539833 → 1798683539834 | masked | `1798683539833` | `1798683539834` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 070946c8-c6bf-4ee2-86ee-f091ae59c3a1 → d083069f-41db-4aac-9756-fe0d3421eb77 | masked | `"070946c8-c6bf-4ee2-86ee-f091ae59c3a1"` | `"d083069f-41db-4aac-9756-fe0d3421eb77"` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T02:18:59.8338917Z → 2026-12-31T02:18:59.8346803Z | masked | `"2026-12-31T02:18:59.8338917Z"` | `"2026-12-31T02:18:59.8346803Z"` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 2ee56411-2b97-42e8-b4c0-6efef857624a → 7da9e3f5-5eda-49d3-9b9e-8af4d2732bbb | masked | `"2ee56411-2b97-42e8-b4c0-6efef857624a"` | `"7da9e3f5-5eda-49d3-9b9e-8af4d2732bbb"` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-31T02:18:59.8338917Z → 2026-12-31T02:18:59.8346803Z | masked | `"2026-12-31T02:18:59.8338917Z"` | `"2026-12-31T02:18:59.8346803Z"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Thu, 31 Dec 2026 02:19:00 GMT"]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"a38e32ee-bff5-417a-ac7f-4f9b9acef7e8\""]` | `["\"8118480e-7bd4-4769-b5e9-47e293d0856e\""]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["9f05ae07-651f-4fc3-b33a-91f712e6394e"]` | `["68f58cf7-b5d3-4f7e-87e8-e6a7f80def66"]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.15"]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["46ff88e2-1124-44e1-ad8a-8e08d27c5b35"]` | `["1fcf3edc-93b3-4c5f-9bf7-2a0cbe68de7e"]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-31T02:18:59.582021Z → 2026-12-31T02:18:59.5852553Z | masked | `"2026-12-31T02:18:59.582021Z"` | `"2026-12-31T02:18:59.5852553Z"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798683540099 → 1798683540100 | masked | `1798683540099` | `1798683540100` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): dad0f1c5-1a92-4399-9156-16fdb0b985c3 → f16c346e-1f1b-4ff8-867d-99c22da8668e | masked | `"dad0f1c5-1a92-4399-9156-16fdb0b985c3"` | `"f16c346e-1f1b-4ff8-867d-99c22da8668e"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T02:19:00.0999937Z → 2026-12-31T02:19:00.100514Z | masked | `"2026-12-31T02:19:00.0999937Z"` | `"2026-12-31T02:19:00.100514Z"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): c4e66282-1d0f-40d4-ae68-ac783f509e36 → b00eb6d9-0839-4b41-b25e-625d501af1ec | masked | `"c4e66282-1d0f-40d4-ae68-ac783f509e36"` | `"b00eb6d9-0839-4b41-b25e-625d501af1ec"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-31T02:18:59.582021Z → 2026-12-31T02:18:59.5852553Z | masked | `"2026-12-31T02:18:59.582021Z"` | `"2026-12-31T02:18:59.5852553Z"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Thu, 31 Dec 2026 02:19:00 GMT"]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"598a0a2b-4b86-49e6-b41a-8d95b7bd2518\""]` | `["\"890f57d3-3ffa-4ee6-ad13-70968526ffb4\""]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["05d4b0da-03b3-420a-ac50-2b955029683c"]` | `["b2f35af2-8ef7-4ba4-a8a9-8d9d986cffb1"]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["14d59f97-f3f3-4450-bc66-14d1c5522438"]` | `["67d34ada-d450-4f1d-b138-5322568748a8"]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-31T02:18:59.8338917Z → 2026-12-31T02:18:59.8346803Z | masked | `"2026-12-31T02:18:59.8338917Z"` | `"2026-12-31T02:18:59.8346803Z"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798683540100 → 1798683540101 | masked | `1798683540100` | `1798683540101` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 48b3bfb0-8534-497d-b04c-5cf6033b35f8 → ef06b9e0-750a-49bd-93c2-f010dca3b011 | masked | `"48b3bfb0-8534-497d-b04c-5cf6033b35f8"` | `"ef06b9e0-750a-49bd-93c2-f010dca3b011"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T02:19:00.100514Z → 2026-12-31T02:19:00.1010336Z | masked | `"2026-12-31T02:19:00.100514Z"` | `"2026-12-31T02:19:00.1010336Z"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): e98b81e5-6106-44a0-b4ac-67878624960d → b66c1a97-1d25-49e3-8631-9920e6e77306 | masked | `"e98b81e5-6106-44a0-b4ac-67878624960d"` | `"b66c1a97-1d25-49e3-8631-9920e6e77306"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-31T02:18:59.8338917Z → 2026-12-31T02:18:59.8346803Z | masked | `"2026-12-31T02:18:59.8338917Z"` | `"2026-12-31T02:18:59.8346803Z"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Thu, 31 Dec 2026 02:19:00 GMT"]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"a200a367-0f20-486f-8d74-bffdabdcfc5b\""]` | `["\"06d70000-3c17-4cf9-b780-ae37d0b5724e\""]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["2ba452ae-be27-477e-9129-f7d09a3c2f6b"]` | `["0e9d0b59-2db1-435f-8ec2-9aa91af03516"]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.35"]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["b0f8226a-581a-4bf0-a574-2b226322181a"]` | `["a9e8187c-6514-48a0-9784-d6ca2c5d8668"]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-31T02:18:59.582021Z → 2026-12-31T02:18:59.5852553Z | masked | `"2026-12-31T02:18:59.582021Z"` | `"2026-12-31T02:18:59.5852553Z"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 1749c763-bac9-49d2-bbc1-3a0d7c81a96c → bea0e373-23e1-4b29-ac17-f018b3e0d9b5 | masked | `"1749c763-bac9-49d2-bbc1-3a0d7c81a96c"` | `"bea0e373-23e1-4b29-ac17-f018b3e0d9b5"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T02:19:00.1010336Z → 2026-12-31T02:19:00.1015594Z | masked | `"2026-12-31T02:19:00.1010336Z"` | `"2026-12-31T02:19:00.1015594Z"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): cc783817-dc03-417d-a8c0-8314c6372824 → d3de306e-bcce-482d-b510-f354b994d2e2 | masked | `"cc783817-dc03-417d-a8c0-8314c6372824"` | `"d3de306e-bcce-482d-b510-f354b994d2e2"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-31T02:18:59.582021Z → 2026-12-31T02:18:59.5852553Z | masked | `"2026-12-31T02:18:59.582021Z"` | `"2026-12-31T02:18:59.5852553Z"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Thu, 31 Dec 2026 02:19:00 GMT"]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"895c73fe-14c8-45f8-8648-ec1d6acd65ce\""]` | `["\"adc19cc0-07e3-4ead-a9a5-3908a2573146\""]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["01d54fb9-f6b1-4d78-ad1f-e4517e629b9b"]` | `["28db3c9b-e0d3-4a7f-8248-447d94d36859"]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["0e228688-af95-49af-97e7-570272ec5bbc"]` | `["5e61c286-9fda-4e8e-9b25-46a75371d37f"]` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-31T02:18:59.8338917Z → 2026-12-31T02:18:59.8346803Z | masked | `"2026-12-31T02:18:59.8338917Z"` | `"2026-12-31T02:18:59.8346803Z"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): b292929d-eec9-4781-be9a-dbd9fe1f2fc2 → 6eb88aa5-e0f8-423b-bed0-0ee31179c407 | masked | `"b292929d-eec9-4781-be9a-dbd9fe1f2fc2"` | `"6eb88aa5-e0f8-423b-bed0-0ee31179c407"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 797f54d5-323b-46f3-bffc-38ffce147e7a → 1452aa20-bec2-43e5-b45c-f1c2780278f2 | masked | `"797f54d5-323b-46f3-bffc-38ffce147e7a"` | `"1452aa20-bec2-43e5-b45c-f1c2780278f2"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-31T02:18:59.8338917Z → 2026-12-31T02:18:59.8346803Z | masked | `"2026-12-31T02:18:59.8338917Z"` | `"2026-12-31T02:18:59.8346803Z"` |

## Recent Mirrored Requests

| Time | Method | Path | Status A → B | Latency A → B (ms) | Findings |
| :--- | :--- | :--- | :--- | :--- | ---: |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 3.032 → 3.047 | 0 |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 3.059 → 2.555 | 0 |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 3.110 → 3.078 | 0 |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.564 → 3.688 | 0 |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.541 → 2.557 | 0 |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.557 → 2.707 | 0 |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | 201 → 201 | 0.000 → 0.516 | 2 |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 3.055 → 49.274 | 0 |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 2.039 → 47.991 | 0 |
| 2026-12-31T02:18:59Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 2.688 → 48.329 | 0 |
| 2026-12-31T02:18:59Z | POST | `/api/v1/orders` | 201 → 201 | 0.789 → 0.000 | 1 |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | 200 → 200 | 0.507 → 0.520 | 2 |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | 200 → 200 | 0.000 → 0.520 | 1 |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1001` | 200 → 200 | 0.000 → 0.526 | 2 |
| 2026-12-31T02:19:00Z | GET | `/api/v1/orders/ord_1002` | 200 → 200 | 0.000 → 0.695 | 1 |

---
_Generated by WireTwin Live Shadow Diff_
