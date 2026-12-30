# WireTwin Live Shadow Diff Report

- Generated: 2026-12-30T13:33:17Z
- Started: 2026-12-30T13:33:15Z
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
| Noise-masked differences | 133 |
| Mirror writes enabled | true |

## Endpoints

| Method | Template | Mirrored | Mismatches | Errors | Avg A (ms) | Avg B (ms) | Avg Δ (ms) |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| GET | `/api/v1/orders/{id}` | 4 | 4 | 0 | 0.514 | 0.000 | -0.513 |
| GET | `/api/v1/products/prod_basic` | 3 | 0 | 0 | 2.714 | 3.064 | +0.350 |
| GET | `/api/v1/products/prod_bundle` | 3 | 0 | 0 | 2.543 | 2.701 | +0.158 |
| GET | `/api/v1/products/prod_tail` | 3 | 0 | 0 | 3.103 | 48.099 | +44.996 |
| POST | `/api/v1/orders` | 2 | 2 | 0 | 0.000 | 0.363 | +0.363 |

## Findings

| Time | Method | Path | Category | Field | Message | Noise | A | B |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:33:16 GMT"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"abe80b8b-964e-4a36-88b0-6f11fc2f9c41\""]` | `["\"23572c91-b2af-46b6-9842-4d9b1067f61e\""]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["ba0379ed-a2c8-455d-a58c-b3ccd499a70c"]` | `["3a2bc0c1-4a93-441f-9f13-8a4e5a5c91e4"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.15"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["655687d5-f9b2-4b6a-ae02-25037954881b"]` | `["bc226536-36af-4cb1-8133-633fdc33d925"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798637596020 → 1798637596023 | masked | `1798637596020` | `1798637596023` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 6ab00c39-8aae-451f-b727-cc35debbb69c → 50740860-746b-4695-9130-4ad9e15b3cc5 | masked | `"6ab00c39-8aae-451f-b727-cc35debbb69c"` | `"50740860-746b-4695-9130-4ad9e15b3cc5"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:33:16.0206042Z → 2026-12-30T13:33:16.0236612Z | masked | `"2026-12-30T13:33:16.0206042Z"` | `"2026-12-30T13:33:16.0236612Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): f89ac247-c089-4076-abbf-9121d9e9497a → 5f01baed-5ed3-4c5d-b7db-bc74a6f9beac | masked | `"f89ac247-c089-4076-abbf-9121d9e9497a"` | `"5f01baed-5ed3-4c5d-b7db-bc74a6f9beac"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:33:16 GMT"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"ed1f6700-0e2a-4b3c-ab2c-837a63c8abad\""]` | `["\"ce138598-3736-4356-a7f1-732501d9f3c0\""]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["e0266a64-4fa9-45a5-b965-ec5e68c2b028"]` | `["f8cca2de-c6a6-4e14-8d45-4189cb953c11"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.45"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["94d696d3-3e4a-4fb0-aca9-f568e849531b"]` | `["8e519458-f367-4690-8377-dc7086e0388b"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798637596023 → 1798637596026 | masked | `1798637596023` | `1798637596026` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 55e84f4e-221e-43aa-a8b8-d4fcc8e527f6 → ae115331-c8a5-4013-84a4-3984b50e350f | masked | `"55e84f4e-221e-43aa-a8b8-d4fcc8e527f6"` | `"ae115331-c8a5-4013-84a4-3984b50e350f"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:33:16.0236612Z → 2026-12-30T13:33:16.0262515Z | masked | `"2026-12-30T13:33:16.0236612Z"` | `"2026-12-30T13:33:16.0262515Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 2036a3b6-04df-4ac3-a87d-e5c51ec4b570 → f394d55d-a3ff-4f72-aaa7-3c68f26b578a | masked | `"2036a3b6-04df-4ac3-a87d-e5c51ec4b570"` | `"f394d55d-a3ff-4f72-aaa7-3c68f26b578a"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:33:16 GMT"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"df6b28de-ce80-4972-af1d-04d294364ebb\""]` | `["\"434a9718-f6ff-495d-bc19-9c96d3a29a4b\""]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["1faae21e-ea56-4f94-8770-9be581ad4c44"]` | `["dc1fea56-d066-432f-ada6-e4e5870c7450"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.25"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["e7b38bed-cb03-4e94-865f-fdd6ba6d9c64"]` | `["ce975284-ffe4-4ad0-aedc-6b038cf047e1"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798637596030 → 1798637596033 | masked | `1798637596030` | `1798637596033` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 8039ab2f-8aab-4860-aa42-53573d1fdc99 → 8d9e10e4-9675-488f-855e-5b03339d518e | masked | `"8039ab2f-8aab-4860-aa42-53573d1fdc99"` | `"8d9e10e4-9675-488f-855e-5b03339d518e"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:33:16.0305962Z → 2026-12-30T13:33:16.0336321Z | masked | `"2026-12-30T13:33:16.0305962Z"` | `"2026-12-30T13:33:16.0336321Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): b9694a96-4654-4724-9d59-8cad96767cf7 → faa0ed59-117a-4583-acd4-801b50b8bb74 | masked | `"b9694a96-4654-4724-9d59-8cad96767cf7"` | `"faa0ed59-117a-4583-acd4-801b50b8bb74"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:33:16 GMT"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"a4d71ef7-be43-4b21-a0ba-b1d03c310e21\""]` | `["\"890779d4-36da-43e6-a463-cfae4b75c60a\""]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["6d38d036-e8c3-4561-ad71-618a82aa1736"]` | `["64b5d604-2e63-4fbb-8d84-32e6bb266f42"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.25"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["a926ec6d-2aad-4cf1-8204-6dd4cfd12325"]` | `["8e85437c-007d-4c84-a422-d61190f05d7a"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798637596034 → 1798637596036 | masked | `1798637596034` | `1798637596036` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 09efadb1-a15a-4f40-88d5-0a0269ab1f5a → 8b912fd4-938c-45cf-8368-b78b80c43bfd | masked | `"09efadb1-a15a-4f40-88d5-0a0269ab1f5a"` | `"8b912fd4-938c-45cf-8368-b78b80c43bfd"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:33:16.0341484Z → 2026-12-30T13:33:16.0369909Z | masked | `"2026-12-30T13:33:16.0341484Z"` | `"2026-12-30T13:33:16.0369909Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 8a1bd37a-d683-4001-b095-6bf6ec1e11cf → d5f83c40-06ce-454c-95c8-dd7740902ea6 | masked | `"8a1bd37a-d683-4001-b095-6bf6ec1e11cf"` | `"d5f83c40-06ce-454c-95c8-dd7740902ea6"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:33:16 GMT"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"8b2b81b4-5f59-4203-a288-89c5c6b68691\""]` | `["\"72f7acc7-f174-4bfa-bc66-e77987b78e0f\""]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["20ebab59-6518-40db-ade0-701aa6d9803f"]` | `["97b9e960-70c9-4004-967e-0f85611dca6a"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["0d4c1e7c-433e-4058-9f33-0a708c66ce89"]` | `["7b04c848-8fd9-4aae-8098-19c19a75f532"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798637596041 → 1798637596044 | masked | `1798637596041` | `1798637596044` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): bbae7b3a-98c2-4f79-bbee-0dd969bf3519 → 619ce701-8dfc-4f5b-95d8-3f779ff65d4d | masked | `"bbae7b3a-98c2-4f79-bbee-0dd969bf3519"` | `"619ce701-8dfc-4f5b-95d8-3f779ff65d4d"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:33:16.0413451Z → 2026-12-30T13:33:16.0444431Z | masked | `"2026-12-30T13:33:16.0413451Z"` | `"2026-12-30T13:33:16.0444431Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 2251242c-79f3-49a6-9430-6cf719ec604c → 5def69ef-bd10-4992-a8aa-d0d2e89a7001 | masked | `"2251242c-79f3-49a6-9430-6cf719ec604c"` | `"5def69ef-bd10-4992-a8aa-d0d2e89a7001"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:33:16 GMT"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"40a4fef2-37f3-4715-b216-2df586ccdc4c\""]` | `["\"9f6f7421-d9ef-45bd-b64a-91b193727c8c\""]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["4baf6b20-239d-464a-9948-865270c80108"]` | `["6781390e-58ea-4677-b5a2-88d02d89cf35"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["6ac39516-e57b-4f65-be03-1a8808cf4c19"]` | `["65af1738-431e-45d3-8d05-1d2e37422eb0"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798637596044 → 1798637596047 | masked | `1798637596044` | `1798637596047` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): bdab1b23-2d61-4a75-b5c2-32ae177eac43 → d0853fdf-39bc-4d53-af25-26c6649a74dd | masked | `"bdab1b23-2d61-4a75-b5c2-32ae177eac43"` | `"d0853fdf-39bc-4d53-af25-26c6649a74dd"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:33:16.0444431Z → 2026-12-30T13:33:16.0477383Z | masked | `"2026-12-30T13:33:16.0444431Z"` | `"2026-12-30T13:33:16.0477383Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 738dce22-8924-42fb-82ce-305e4168d3cd → 59de1352-4c3e-4579-a49e-b07212785c8f | masked | `"738dce22-8924-42fb-82ce-305e4168d3cd"` | `"59de1352-4c3e-4579-a49e-b07212785c8f"` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:33:16 GMT"]` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"2010a499-07b9-418f-a081-ca2da98c4055\""]` | `["\"519096da-5cd0-49d9-87f2-3b0b5a06d0aa\""]` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["a836b935-a196-4593-8fb9-ee3e26cdb37e"]` | `["18e9fb04-5218-486f-983c-c1609044b8a5"]` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["1b9b3d42-35d5-4278-99c0-f6da92c947ae"]` | `["39331400-994a-49d0-bf5a-fe527cba491d"]` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T13:33:16.0455979Z → 2026-12-30T13:33:16.0482683Z | masked | `"2026-12-30T13:33:16.0455979Z"` | `"2026-12-30T13:33:16.0482683Z"` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798637596045 → 1798637596048 | masked | `1798637596045` | `1798637596048` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): b900259b-1ed6-474f-a3c8-ca2e70279b16 → e6a83f11-0dfa-4efe-be54-8e48471115af | masked | `"b900259b-1ed6-474f-a3c8-ca2e70279b16"` | `"e6a83f11-0dfa-4efe-be54-8e48471115af"` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:33:16.0455979Z → 2026-12-30T13:33:16.0482683Z | masked | `"2026-12-30T13:33:16.0455979Z"` | `"2026-12-30T13:33:16.0482683Z"` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 97ba65e7-8633-4286-99e6-03fb02d4051b → 2c205003-fdd7-4835-b9f7-7bed540002ef | masked | `"97ba65e7-8633-4286-99e6-03fb02d4051b"` | `"2c205003-fdd7-4835-b9f7-7bed540002ef"` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T13:33:16.0455979Z → 2026-12-30T13:33:16.0482683Z | masked | `"2026-12-30T13:33:16.0455979Z"` | `"2026-12-30T13:33:16.0482683Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:33:16 GMT"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"8cc54aaa-d724-409f-b303-f98665f449e8\""]` | `["\"9c9b89e0-e729-4972-88f5-a9e6e5f95a3b\""]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["6e1be71f-e2c4-4c46-94c2-34336aca4f44"]` | `["1572d9c4-ddb6-4ffe-adbf-b9314365cbc0"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.35"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["4301084b-d770-49e5-85f5-373323144c38"]` | `["69402ba7-79fe-4804-aa94-330b3daa41af"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798637596017 → 1798637596066 | masked | `1798637596017` | `1798637596066` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 5b25c8a0-7688-4f58-9250-27ad82b9ac91 → dd27af3c-bd52-45d5-a24c-104ba3c6e99e | masked | `"5b25c8a0-7688-4f58-9250-27ad82b9ac91"` | `"dd27af3c-bd52-45d5-a24c-104ba3c6e99e"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:33:16.0175209Z → 2026-12-30T13:33:16.066521Z | masked | `"2026-12-30T13:33:16.0175209Z"` | `"2026-12-30T13:33:16.066521Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 4ebc7fed-d765-4f6b-aa3d-80eb51166d52 → d8b2d3db-a2b9-4474-b440-0b1fcea82346 | masked | `"4ebc7fed-d765-4f6b-aa3d-80eb51166d52"` | `"d8b2d3db-a2b9-4474-b440-0b1fcea82346"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:33:16 GMT"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"408f089f-00f3-4a13-a0eb-34e1b84881be\""]` | `["\"1a1c8c36-59fb-4d4d-a6cb-ac7643f77eb1\""]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["891c1977-2f1a-4df9-b68b-368e54f848ce"]` | `["9c2cdc51-c4ce-4366-90a9-fe7d0425781b"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.25"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["bfac99fc-9f94-4512-83bc-787304b1a0cc"]` | `["a9a9374b-b1c4-4e64-ad11-377b8bb1e98f"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798637596027 → 1798637596075 | masked | `1798637596027` | `1798637596075` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 3f3718b0-d7bc-4b8d-acc4-060633c9147e → d1437f86-d898-40db-a626-03bf3074215c | masked | `"3f3718b0-d7bc-4b8d-acc4-060633c9147e"` | `"d1437f86-d898-40db-a626-03bf3074215c"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:33:16.0272682Z → 2026-12-30T13:33:16.0751305Z | masked | `"2026-12-30T13:33:16.0272682Z"` | `"2026-12-30T13:33:16.0751305Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): cfbb76c5-5496-4bdb-8dc7-1b98fd576a95 → 5ae034ce-00e4-41db-8bef-bc021e59b7f2 | masked | `"cfbb76c5-5496-4bdb-8dc7-1b98fd576a95"` | `"5ae034ce-00e4-41db-8bef-bc021e59b7f2"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:33:16 GMT"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"89bc3381-1b31-4a14-8211-31c38a8931a1\""]` | `["\"e60aec10-0f5d-4b57-95ef-3ad8d65f0dd6\""]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["b966ec3e-6138-41da-b255-d4ea6c8da468"]` | `["2c57d40f-8d79-4925-90be-7d911bafaad3"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.35"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["103a7278-7a14-481d-961a-e9ad8fca2be6"]` | `["8d1243b6-7a70-4851-bceb-b2a6378b4e2a"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798637596037 → 1798637596085 | masked | `1798637596037` | `1798637596085` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 289aa1b3-fff9-4293-9f2f-2e33b5d0e542 → ffc2e7aa-3c74-4558-9b89-96f10894c9a5 | masked | `"289aa1b3-fff9-4293-9f2f-2e33b5d0e542"` | `"ffc2e7aa-3c74-4558-9b89-96f10894c9a5"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:33:16.0375056Z → 2026-12-30T13:33:16.0854674Z | masked | `"2026-12-30T13:33:16.0375056Z"` | `"2026-12-30T13:33:16.0854674Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 8f01a779-3dc0-4e27-8762-66a12e6e70c8 → 70d279e8-5aef-44b6-843e-3d6cd892f7d8 | masked | `"8f01a779-3dc0-4e27-8762-66a12e6e70c8"` | `"70d279e8-5aef-44b6-843e-3d6cd892f7d8"` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:33:16 GMT"]` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"4fe6e7ed-16d9-4eb1-b4f0-ebfd684122d2\""]` | `["\"864358c0-69fb-432d-bdd3-eb9b69ac3baf\""]` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["5f779a55-70c2-4125-a82d-6b9468c22ca8"]` | `["e3252b53-d9b4-4210-bcb3-123ff9ebaa08"]` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.45"]` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["05fa4b2f-e995-418a-be0d-4292e0962e8e"]` | `["080d85e6-05e7-4ca1-859b-5919de1ea949"]` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T13:33:16.3097921Z → 2026-12-30T13:33:16.3105183Z | masked | `"2026-12-30T13:33:16.3097921Z"` | `"2026-12-30T13:33:16.3105183Z"` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798637596309 → 1798637596310 | masked | `1798637596309` | `1798637596310` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 32b4291c-f632-4bed-a977-ca9e58123f1a → 02c8ac06-a019-418f-b310-457b2c847efb | masked | `"32b4291c-f632-4bed-a977-ca9e58123f1a"` | `"02c8ac06-a019-418f-b310-457b2c847efb"` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:33:16.3097921Z → 2026-12-30T13:33:16.3105183Z | masked | `"2026-12-30T13:33:16.3097921Z"` | `"2026-12-30T13:33:16.3105183Z"` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 494d1626-00f6-419b-8b08-0e5175ec344d → 6b77f097-16ee-496f-a811-fba7de3df16d | masked | `"494d1626-00f6-419b-8b08-0e5175ec344d"` | `"6b77f097-16ee-496f-a811-fba7de3df16d"` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T13:33:16.3097921Z → 2026-12-30T13:33:16.3105183Z | masked | `"2026-12-30T13:33:16.3097921Z"` | `"2026-12-30T13:33:16.3105183Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:33:16 GMT"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"d96890d9-0430-4c62-8443-d6583b3fbb84\""]` | `["\"06c49164-1119-439f-a2be-9e542e969359\""]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["fe9ef5f2-123a-4089-b687-67a125c03c1d"]` | `["99c48370-72fb-43a7-b5d5-3957112b5ef7"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["b0ed3daf-3b70-4f28-a7d3-1276d1ff5476"]` | `["94587c04-f01d-4087-8734-f53e2db4d3d7"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T13:33:16.0455979Z → 2026-12-30T13:33:16.0482683Z | masked | `"2026-12-30T13:33:16.0455979Z"` | `"2026-12-30T13:33:16.0482683Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 53822ca7-3714-4c0b-8c64-788e3286c0c4 → cea818e2-eadf-49de-85e7-0f00cfe3567c | masked | `"53822ca7-3714-4c0b-8c64-788e3286c0c4"` | `"cea818e2-eadf-49de-85e7-0f00cfe3567c"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T13:33:16.5721858Z → 2026-12-30T13:33:16.572691Z | masked | `"2026-12-30T13:33:16.5721858Z"` | `"2026-12-30T13:33:16.572691Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 4dfc99d5-8142-487b-82ed-5c56803c53dc → e1cfd548-7d78-45d6-8bbd-63a92f2dced2 | masked | `"4dfc99d5-8142-487b-82ed-5c56803c53dc"` | `"e1cfd548-7d78-45d6-8bbd-63a92f2dced2"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T13:33:16.0455979Z → 2026-12-30T13:33:16.0482683Z | masked | `"2026-12-30T13:33:16.0455979Z"` | `"2026-12-30T13:33:16.0482683Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:33:16 GMT"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"a5f98498-909e-45ae-86b5-0c327fd5fb64\""]` | `["\"68d0b824-6093-4aab-b57c-0c1a3dcfcbd3\""]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["f911c45a-2f1e-4780-b8fe-8c44ae178268"]` | `["0962742c-7b8a-440f-8019-ac88f9af1951"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["797e33b4-471e-4de0-a1c6-1cb2a8d1052a"]` | `["e0a8de19-7bea-4241-b731-833f451b7911"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T13:33:16.3097921Z → 2026-12-30T13:33:16.3105183Z | masked | `"2026-12-30T13:33:16.3097921Z"` | `"2026-12-30T13:33:16.3105183Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): bd1596f9-c544-4a1a-81cb-da4cfe2eb01d → a77b4bd2-efcd-4ed1-8d0f-5c4efa4389e0 | masked | `"bd1596f9-c544-4a1a-81cb-da4cfe2eb01d"` | `"a77b4bd2-efcd-4ed1-8d0f-5c4efa4389e0"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): ea2a747d-955a-4587-a10c-cb0ac763d042 → a610ec2e-cd8d-404d-bbc6-46190ebc6298 | masked | `"ea2a747d-955a-4587-a10c-cb0ac763d042"` | `"a610ec2e-cd8d-404d-bbc6-46190ebc6298"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T13:33:16.3097921Z → 2026-12-30T13:33:16.3105183Z | masked | `"2026-12-30T13:33:16.3097921Z"` | `"2026-12-30T13:33:16.3105183Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:33:16 GMT"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"1be15e13-1aba-44d1-b228-385a00dc2d7d\""]` | `["\"ce46196b-f9b0-45bf-950b-f07bd64e8eef\""]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["15b65468-6e57-4697-99c7-88b65741bcb5"]` | `["444b15ea-ef8e-412a-95b9-f6f514cbe2a5"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["9c407fdd-5735-48fd-8c1b-0f30cc843a60"]` | `["14af8eed-3fa2-48bc-8ac5-924ff5530311"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T13:33:16.0455979Z → 2026-12-30T13:33:16.0482683Z | masked | `"2026-12-30T13:33:16.0455979Z"` | `"2026-12-30T13:33:16.0482683Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 9faad6f2-9c42-4de9-af57-ca215b6b4cff → 9b3da0da-9297-4900-884b-873e49fca5b9 | masked | `"9faad6f2-9c42-4de9-af57-ca215b6b4cff"` | `"9b3da0da-9297-4900-884b-873e49fca5b9"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): da3acadb-7b36-4c9d-9110-e695e940b310 → ed2b9b39-1a8a-4c24-84f4-993ad72626b1 | masked | `"da3acadb-7b36-4c9d-9110-e695e940b310"` | `"ed2b9b39-1a8a-4c24-84f4-993ad72626b1"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T13:33:16.0455979Z → 2026-12-30T13:33:16.0482683Z | masked | `"2026-12-30T13:33:16.0455979Z"` | `"2026-12-30T13:33:16.0482683Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 13:33:16 GMT"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"08ce17bc-00a6-4d95-93b0-880cc307cc5f\""]` | `["\"03412c22-0531-477d-8d9c-51c2142c94d4\""]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["9733eb7a-46ea-47fe-822b-4f194499fa3d"]` | `["e524bab7-fe96-48ff-b506-c1594574d46a"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["01c742d8-dc4a-4002-a8fe-de9c6f945d40"]` | `["e0c65602-a036-4b1a-b46e-c6babe7b17c8"]` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T13:33:16.3097921Z → 2026-12-30T13:33:16.3105183Z | masked | `"2026-12-30T13:33:16.3097921Z"` | `"2026-12-30T13:33:16.3105183Z"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): aa80e182-150a-4daf-97c5-9ec3912dfca0 → 72bbe5d0-267a-454c-9f14-cda67a09c6c5 | masked | `"aa80e182-150a-4daf-97c5-9ec3912dfca0"` | `"72bbe5d0-267a-454c-9f14-cda67a09c6c5"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): d7eaa427-d98c-4d84-8493-0da8a9c0778b → 75a81894-ad85-4cdd-b1c8-3419db86c65d | masked | `"d7eaa427-d98c-4d84-8493-0da8a9c0778b"` | `"75a81894-ad85-4cdd-b1c8-3419db86c65d"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T13:33:16.3097921Z → 2026-12-30T13:33:16.3105183Z | masked | `"2026-12-30T13:33:16.3097921Z"` | `"2026-12-30T13:33:16.3105183Z"` |

## Recent Mirrored Requests

| Time | Method | Path | Status A → B | Latency A → B (ms) | Findings |
| :--- | :--- | :--- | :--- | :--- | ---: |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.580 → 3.057 | 0 |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.546 → 2.590 | 0 |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.784 → 3.036 | 0 |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.531 → 2.843 | 0 |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.779 → 3.098 | 0 |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.553 → 2.669 | 0 |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | 201 → 201 | 0.000 → 0.000 | 2 |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 3.191 → 49.000 | 0 |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 3.058 → 47.862 | 0 |
| 2026-12-30T13:33:16Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 3.059 → 47.434 | 0 |
| 2026-12-30T13:33:16Z | POST | `/api/v1/orders` | 201 → 201 | 0.000 → 0.726 | 1 |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | 200 → 200 | 0.505 → 0.000 | 2 |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | 200 → 200 | 0.515 → 0.000 | 1 |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1001` | 200 → 200 | 0.520 → 0.000 | 2 |
| 2026-12-30T13:33:16Z | GET | `/api/v1/orders/ord_1002` | 200 → 200 | 0.517 → 0.000 | 1 |

---
_Generated by WireTwin Live Shadow Diff_
