# WireTwin Live Shadow Diff Report

- Generated: 2026-12-31T04:55:05Z
- Started: 2026-12-31T04:55:04Z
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
| Noise-masked differences | 123 |
| Mirror writes enabled | true |

## Endpoints

| Method | Template | Mirrored | Mismatches | Errors | Avg A (ms) | Avg B (ms) | Avg Δ (ms) |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| GET | `/api/v1/orders/{id}` | 4 | 4 | 0 | 0.386 | 0.127 | -0.258 |
| GET | `/api/v1/products/prod_basic` | 3 | 0 | 0 | 2.613 | 3.016 | +0.403 |
| GET | `/api/v1/products/prod_bundle` | 3 | 0 | 0 | 2.470 | 2.593 | +0.123 |
| GET | `/api/v1/products/prod_tail` | 3 | 0 | 0 | 2.735 | 48.221 | +45.486 |
| POST | `/api/v1/orders` | 2 | 2 | 0 | 0.262 | 0.252 | -0.009 |

## Findings

| Time | Method | Path | Category | Field | Message | Noise | A | B |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"5cee13ea-39a8-4b73-bcc2-1a04cf68b72f\""]` | `["\"963798cf-1be1-44fa-98f2-a6bd6e866cbe\""]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["bb72a703-923f-4daf-b79f-2fe7c36cf982"]` | `["e8c310be-94a7-458b-a5a4-9581b3cf3d0f"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["ec49cf75-11f2-4530-a6a9-9470d46f360c"]` | `["383cfb23-4ab5-4a34-87c9-bcb01ab2fbe4"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798692904493 → 1798692904496 | masked | `1798692904493` | `1798692904496` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 098790ba-b95f-468c-b25b-d61bc270e016 → 22adee29-993f-45da-b16e-22815d669218 | masked | `"098790ba-b95f-468c-b25b-d61bc270e016"` | `"22adee29-993f-45da-b16e-22815d669218"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T04:55:04.4932274Z → 2026-12-31T04:55:04.4961022Z | masked | `"2026-12-31T04:55:04.4932274Z"` | `"2026-12-31T04:55:04.4961022Z"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): ab80a6ac-edab-4ba5-a677-210912c7633e → 1ee0d093-a8c0-4abe-99a1-060259e561e9 | masked | `"ab80a6ac-edab-4ba5-a677-210912c7633e"` | `"1ee0d093-a8c0-4abe-99a1-060259e561e9"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"015de6c0-ae97-4582-b240-0616439c4cc2\""]` | `["\"d41fb21a-a4c6-4e0b-9aa3-e9ab865f485e\""]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["52b8ae2d-0176-4c17-bbc3-a76ede992a20"]` | `["94da3978-34fc-4913-89bc-23b494a2fa7f"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.45"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["00eb38f9-4037-415b-9f00-c04ec6ccaf5d"]` | `["ae55e060-fe13-4a79-b77e-07c3534af2f5"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798692904496 → 1798692904498 | masked | `1798692904496` | `1798692904498` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 0f7b4ea9-a456-4c74-9fd5-b0add020eae3 → 740e0240-a0a4-498b-92d9-263e6d08fecc | masked | `"0f7b4ea9-a456-4c74-9fd5-b0add020eae3"` | `"740e0240-a0a4-498b-92d9-263e6d08fecc"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T04:55:04.4961022Z → 2026-12-31T04:55:04.4986903Z | masked | `"2026-12-31T04:55:04.4961022Z"` | `"2026-12-31T04:55:04.4986903Z"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 05150e57-3fd1-4a7c-ab1c-2d7de224d331 → ff26ffc9-c26e-423a-bad0-142b2dbff469 | masked | `"05150e57-3fd1-4a7c-ab1c-2d7de224d331"` | `"ff26ffc9-c26e-423a-bad0-142b2dbff469"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"08afa48c-62c9-4b35-a1f0-561d893afdc9\""]` | `["\"9c95d286-7f06-427a-86ed-b6c24c34b962\""]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["6d8b48d6-b7b6-46e8-bb26-c6afcce70b65"]` | `["767fcb98-3fc1-450e-b14d-2afc0e502704"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["5dd17daa-1ff1-4a34-9e78-3f83c688c380"]` | `["d0d4efc8-a5b9-4335-bda3-b2d153b29a31"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798692904501 → 1798692904504 | masked | `1798692904501` | `1798692904504` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 829304ca-740b-4714-9388-fcbcf1c7494b → 958bc682-7c32-45c0-b319-11b9c0a00fdc | masked | `"829304ca-740b-4714-9388-fcbcf1c7494b"` | `"958bc682-7c32-45c0-b319-11b9c0a00fdc"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T04:55:04.5018581Z → 2026-12-31T04:55:04.5049293Z | masked | `"2026-12-31T04:55:04.5018581Z"` | `"2026-12-31T04:55:04.5049293Z"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 692bce5a-c89f-450f-8884-923511ccf5aa → 719ca681-5ef5-4f1e-b1e4-52070a0aee31 | masked | `"692bce5a-c89f-450f-8884-923511ccf5aa"` | `"719ca681-5ef5-4f1e-b1e4-52070a0aee31"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"3e445d56-c1d4-4e9e-a435-4a842f211fc1\""]` | `["\"67077ede-dbb4-46ce-b23e-80b69c2e159c\""]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["9acbc4ce-dde7-4bd5-b510-9fbcb8508e3d"]` | `["729d74ce-ad3b-46af-b759-9d273f469a83"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.15"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["038121be-db16-4193-be31-06d51669cdcb"]` | `["59757dd4-79f3-4fe8-be59-baff9f045865"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798692904504 → 1798692904507 | masked | `1798692904504` | `1798692904507` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): b1c0da18-8990-4ef8-8d4c-d2802af0ca8a → dee22de8-be3f-4244-95a1-03be1e971cb1 | masked | `"b1c0da18-8990-4ef8-8d4c-d2802af0ca8a"` | `"dee22de8-be3f-4244-95a1-03be1e971cb1"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T04:55:04.5049293Z → 2026-12-31T04:55:04.5074928Z | masked | `"2026-12-31T04:55:04.5049293Z"` | `"2026-12-31T04:55:04.5074928Z"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 76af691f-3b75-472f-9fe7-2013ee617043 → b37f2c60-6748-431d-82d3-1c09f58e6ff7 | masked | `"76af691f-3b75-472f-9fe7-2013ee617043"` | `"b37f2c60-6748-431d-82d3-1c09f58e6ff7"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"9522d2e7-e22b-4caa-ab24-6d58f508dd91\""]` | `["\"2e363286-5318-428e-aa7b-1f247fe701bc\""]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["61b96934-5565-4028-bc23-cb0b19ee787d"]` | `["9282a8cc-6138-4236-bf91-a65cedf039db"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.45"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["329403ad-70f3-4ff3-8c65-f0d21cec5d10"]` | `["85f6162d-93d8-4e59-abd0-5794539358ac"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798692904511 → 1798692904514 | masked | `1798692904511` | `1798692904514` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 1661273d-8ccd-43ef-8435-008c7f4856c9 → 1e07582a-a1a2-4c5a-a423-8638f2b25db3 | masked | `"1661273d-8ccd-43ef-8435-008c7f4856c9"` | `"1e07582a-a1a2-4c5a-a423-8638f2b25db3"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T04:55:04.5111166Z → 2026-12-31T04:55:04.5142187Z | masked | `"2026-12-31T04:55:04.5111166Z"` | `"2026-12-31T04:55:04.5142187Z"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 16ae42de-7153-4466-97f0-4ab9a566504e → 34a53477-4c50-498f-9806-4152e44d4fd4 | masked | `"16ae42de-7153-4466-97f0-4ab9a566504e"` | `"34a53477-4c50-498f-9806-4152e44d4fd4"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"d1273aed-7c4c-4533-9393-192a29030ad1\""]` | `["\"bb023eb5-fbfd-4816-bee6-fd9c3e2a03ee\""]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["39365211-f97b-4b92-b4b4-5c5a91c04aed"]` | `["7d7f4990-fcde-4092-919f-3ba7cf1a2c56"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.35"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["d7394ce1-3596-4a1b-b3e0-c42d51d5d953"]` | `["a64a3483-e40b-4009-bec1-3bd6c10a20c3"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798692904514 → 1798692904517 | masked | `1798692904514` | `1798692904517` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): da2b4cc9-7ca9-4e62-a753-82ba6ef53502 → 814fb1c5-8d8b-41dc-866b-d2a3b16abc08 | masked | `"da2b4cc9-7ca9-4e62-a753-82ba6ef53502"` | `"814fb1c5-8d8b-41dc-866b-d2a3b16abc08"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T04:55:04.5142187Z → 2026-12-31T04:55:04.517381Z | masked | `"2026-12-31T04:55:04.5142187Z"` | `"2026-12-31T04:55:04.517381Z"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 2a633c62-5564-4dd8-b98e-3e46a569d7b2 → 1e266899-1962-45aa-bb65-7314ccb35a7a | masked | `"2a633c62-5564-4dd8-b98e-3e46a569d7b2"` | `"1e266899-1962-45aa-bb65-7314ccb35a7a"` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"9ff30152-fae7-4f3d-9734-79ce990ca23a\""]` | `["\"ea77c12a-7b74-4d02-b999-10e75feaa805\""]` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["b8b351b8-0c9c-4c1b-a69c-491a3c92cc07"]` | `["b6573c81-c08f-4236-a725-2394802ab03d"]` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.35"]` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["64311b4f-860a-4ca2-8906-005cd3fd3e6f"]` | `["c6958186-08ff-49c0-9460-c33945d35f65"]` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-31T04:55:04.5152759Z → 2026-12-31T04:55:04.5178902Z | masked | `"2026-12-31T04:55:04.5152759Z"` | `"2026-12-31T04:55:04.5178902Z"` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798692904515 → 1798692904517 | masked | `1798692904515` | `1798692904517` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 814c2bb2-905a-442f-95bf-56a7375d9c8c → 0f48fe01-b64a-4dda-a224-db70a8ccd55b | masked | `"814c2bb2-905a-442f-95bf-56a7375d9c8c"` | `"0f48fe01-b64a-4dda-a224-db70a8ccd55b"` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T04:55:04.5152759Z → 2026-12-31T04:55:04.5178902Z | masked | `"2026-12-31T04:55:04.5152759Z"` | `"2026-12-31T04:55:04.5178902Z"` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): a453a660-43fb-4493-a531-6dab392a5b5a → d57a0bc2-9cd7-4768-9999-33e26435c052 | masked | `"a453a660-43fb-4493-a531-6dab392a5b5a"` | `"d57a0bc2-9cd7-4768-9999-33e26435c052"` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-31T04:55:04.5152759Z → 2026-12-31T04:55:04.5178902Z | masked | `"2026-12-31T04:55:04.5152759Z"` | `"2026-12-31T04:55:04.5178902Z"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"6438d9c2-6d4f-4b36-92e6-49805a4dc96c\""]` | `["\"30031b89-e5de-4eaa-b8d9-3d3e972b4f43\""]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["72a87020-8558-4b75-a732-07b132f5e23f"]` | `["c5d9547f-46a8-46a4-8eac-c46da2379846"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.45"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["65fbcf9f-da0e-4199-a362-baf70c6e4ec5"]` | `["9ded1a4f-f4e9-4c88-bf29-da19500972a5"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798692904490 → 1798692904538 | masked | `1798692904490` | `1798692904538` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 2199dde3-ad27-4473-947c-dcf84a0397d0 → c8af1fe1-03d0-4175-a226-fc976ca3501a | masked | `"2199dde3-ad27-4473-947c-dcf84a0397d0"` | `"c8af1fe1-03d0-4175-a226-fc976ca3501a"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T04:55:04.4900661Z → 2026-12-31T04:55:04.5383199Z | masked | `"2026-12-31T04:55:04.4900661Z"` | `"2026-12-31T04:55:04.5383199Z"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 9b30a7d3-3204-4a8b-bea3-4fd52c13090a → 1108894f-64eb-4876-ae53-46c1f212cdd3 | masked | `"9b30a7d3-3204-4a8b-bea3-4fd52c13090a"` | `"1108894f-64eb-4876-ae53-46c1f212cdd3"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"ec2ff3c2-8df5-4d4d-a77f-8f2b7f5ecb36\""]` | `["\"96b7790a-8e76-4e0f-8c77-dad48bcb72a5\""]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["a305c2b9-200a-4c08-8438-241ff81a11ad"]` | `["b119f918-e280-43f4-abc6-d20859d1b89f"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.25"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["7d45e741-cd79-4833-ae9f-6fdbb35d2f77"]` | `["96af165d-5008-4155-8ffd-7b2937a40e38"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798692904498 → 1798692904547 | masked | `1798692904498` | `1798692904547` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): b2ef5d30-cc2f-4430-9480-b2265021b055 → c7da368e-4d02-44d7-893c-53fb444cc9b6 | masked | `"b2ef5d30-cc2f-4430-9480-b2265021b055"` | `"c7da368e-4d02-44d7-893c-53fb444cc9b6"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T04:55:04.4986903Z → 2026-12-31T04:55:04.5473433Z | masked | `"2026-12-31T04:55:04.4986903Z"` | `"2026-12-31T04:55:04.5473433Z"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 3740fc25-18f2-41b8-8312-752f87b95db6 → fc420292-0bd7-49f5-97f2-d3091d083bb8 | masked | `"3740fc25-18f2-41b8-8312-752f87b95db6"` | `"fc420292-0bd7-49f5-97f2-d3091d083bb8"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"6cd7e634-d93b-4de5-9bfb-848652addae8\""]` | `["\"27026819-3dd0-41e5-bb61-65ec5ab3cc57\""]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["e7258789-f92f-4949-8a70-7af8ef4c0dea"]` | `["5fc0c258-a0f5-45a4-a574-a511979cd534"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.15"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["b1f999b7-4655-4cb7-8a42-00156cdff9e4"]` | `["4e019e36-6492-4549-9643-185476315e66"]` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798692904508 → 1798692904555 | masked | `1798692904508` | `1798692904555` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 448d9e07-a1f3-4fc4-84cd-9d94b82967fe → 9e8674c2-6d39-4b5f-a31c-615e07ec2492 | masked | `"448d9e07-a1f3-4fc4-84cd-9d94b82967fe"` | `"9e8674c2-6d39-4b5f-a31c-615e07ec2492"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T04:55:04.5080083Z → 2026-12-31T04:55:04.5557648Z | masked | `"2026-12-31T04:55:04.5080083Z"` | `"2026-12-31T04:55:04.5557648Z"` |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 9de23193-3537-48c6-8fad-4483ccd8d8fd → f9e5bcea-fce9-46aa-b498-f7e5f35ac068 | masked | `"9de23193-3537-48c6-8fad-4483ccd8d8fd"` | `"f9e5bcea-fce9-46aa-b498-f7e5f35ac068"` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"630ccd24-9f32-4608-9ff4-6ceb5efc61c1\""]` | `["\"898f7a11-9130-43f5-a3b6-0d5267a27e30\""]` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["bf6bbcfb-8835-4688-8cf5-6ef49e193959"]` | `["fa740f5d-bd60-4177-92e8-e37386b30cbd"]` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.15"]` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["08453e9d-d410-4be6-92f4-22f7a31b6db2"]` | `["e3e15219-03b2-4673-8002-cc6b1a9b7d09"]` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-31T04:55:04.7788242Z → 2026-12-31T04:55:04.7793284Z | masked | `"2026-12-31T04:55:04.7788242Z"` | `"2026-12-31T04:55:04.7793284Z"` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798692904778 → 1798692904779 | masked | `1798692904778` | `1798692904779` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): d272845f-b63f-4812-a0b8-ca70a3c46267 → 6a2697ea-d8e4-4f7b-92f1-26adb87bd5e7 | masked | `"d272845f-b63f-4812-a0b8-ca70a3c46267"` | `"6a2697ea-d8e4-4f7b-92f1-26adb87bd5e7"` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T04:55:04.7788242Z → 2026-12-31T04:55:04.7793284Z | masked | `"2026-12-31T04:55:04.7788242Z"` | `"2026-12-31T04:55:04.7793284Z"` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 89b8db70-bbb6-4d33-8ad4-1a9ec874b983 → b9248c01-15fa-4837-abcc-be3ce0dd0508 | masked | `"89b8db70-bbb6-4d33-8ad4-1a9ec874b983"` | `"b9248c01-15fa-4837-abcc-be3ce0dd0508"` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-31T04:55:04.7788242Z → 2026-12-31T04:55:04.7793284Z | masked | `"2026-12-31T04:55:04.7788242Z"` | `"2026-12-31T04:55:04.7793284Z"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"2de4162b-49c8-413e-9a90-956c6b73a4bf\""]` | `["\"9b89c44b-3cca-4d94-8914-2325454086a5\""]` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["c1c218c7-5bd2-4984-886d-516017d86e2a"]` | `["b5f16eed-297c-4619-aaa6-43d1ec837eb3"]` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.25"]` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["3d3aa0a3-0c56-4540-a756-1499e27e7e69"]` | `["5abd2afa-1dc5-4995-aa93-af243ba8d4ab"]` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-31T04:55:04.5152759Z → 2026-12-31T04:55:04.5178902Z | masked | `"2026-12-31T04:55:04.5152759Z"` | `"2026-12-31T04:55:04.5178902Z"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798692905041 → 1798692905042 | masked | `1798692905041` | `1798692905042` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 786a0e76-fe4b-49d1-b161-634e73269de9 → 89d03db8-34e3-4050-92f4-95b283843076 | masked | `"786a0e76-fe4b-49d1-b161-634e73269de9"` | `"89d03db8-34e3-4050-92f4-95b283843076"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T04:55:05.0417947Z → 2026-12-31T04:55:05.0423017Z | masked | `"2026-12-31T04:55:05.0417947Z"` | `"2026-12-31T04:55:05.0423017Z"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 4841ff99-37a7-449f-a0fe-ab1371bcae08 → e0fe8683-c9ce-4314-b1fe-2745ddf1bcbb | masked | `"4841ff99-37a7-449f-a0fe-ab1371bcae08"` | `"e0fe8683-c9ce-4314-b1fe-2745ddf1bcbb"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-31T04:55:04.5152759Z → 2026-12-31T04:55:04.5178902Z | masked | `"2026-12-31T04:55:04.5152759Z"` | `"2026-12-31T04:55:04.5178902Z"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"d3ab6a8c-dba7-481d-8a96-343f2e469392\""]` | `["\"febf0d88-c62e-402c-8b30-3174fb2bb436\""]` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["574c3280-2278-4ffc-81f4-56eedc86cb6a"]` | `["7ee5ce3e-2502-49f3-8f41-b878b767d0f5"]` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.35"]` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["dbe3510d-938c-4488-91ce-58f83704e748"]` | `["622dd1ca-0f84-4b94-9560-8920e6bfe940"]` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-31T04:55:04.7788242Z → 2026-12-31T04:55:04.7793284Z | masked | `"2026-12-31T04:55:04.7788242Z"` | `"2026-12-31T04:55:04.7793284Z"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 6a1b7b5c-0f0c-4f6b-838a-ec49800e7446 → 74e28c25-e6cf-4eed-9ed7-49879ac10506 | masked | `"6a1b7b5c-0f0c-4f6b-838a-ec49800e7446"` | `"74e28c25-e6cf-4eed-9ed7-49879ac10506"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-31T04:55:05.0423017Z → 2026-12-31T04:55:05.042815Z | masked | `"2026-12-31T04:55:05.0423017Z"` | `"2026-12-31T04:55:05.042815Z"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 066314c9-d227-49e7-81e2-f2085eda8ca8 → d22e1faa-fefa-4d2c-acd9-b0175d121c81 | masked | `"066314c9-d227-49e7-81e2-f2085eda8ca8"` | `"d22e1faa-fefa-4d2c-acd9-b0175d121c81"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-31T04:55:04.7788242Z → 2026-12-31T04:55:04.7793284Z | masked | `"2026-12-31T04:55:04.7788242Z"` | `"2026-12-31T04:55:04.7793284Z"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"f62dd4ea-0a8d-4044-af52-7f64e9459a66\""]` | `["\"2adc1a07-c24c-4fd3-89f1-5f8b9f0c52ef\""]` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["c0bea7b3-8ac9-4c9e-80d6-0a90d49b0305"]` | `["2e5cc7d6-f374-4e34-a0df-e0e2bf56ae08"]` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["7b8245f5-9bf8-4e3b-a136-6ba965667c3a"]` | `["1673c4e8-37e3-4ff3-aa83-91e12afd5464"]` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-31T04:55:04.5152759Z → 2026-12-31T04:55:04.5178902Z | masked | `"2026-12-31T04:55:04.5152759Z"` | `"2026-12-31T04:55:04.5178902Z"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 9b8e853c-b755-4db3-b3eb-659cfc78ed2a → 4276a749-0a03-4f6f-b459-a1cb21dc785d | masked | `"9b8e853c-b755-4db3-b3eb-659cfc78ed2a"` | `"4276a749-0a03-4f6f-b459-a1cb21dc785d"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 871587fa-251c-4809-9a37-acbb2c716596 → 5cf398c8-3187-4e9f-98dc-fb6fcb854084 | masked | `"871587fa-251c-4809-9a37-acbb2c716596"` | `"5cf398c8-3187-4e9f-98dc-fb6fcb854084"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-31T04:55:04.5152759Z → 2026-12-31T04:55:04.5178902Z | masked | `"2026-12-31T04:55:04.5152759Z"` | `"2026-12-31T04:55:04.5178902Z"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"5fadd23e-c4bb-42f3-b29e-65a346eabae4\""]` | `["\"c25aaf40-1237-4201-a161-44c1617f53d0\""]` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["eeae991c-954e-420f-9f74-cf7129f09aae"]` | `["59bf57b4-53e9-4bc9-9151-dcadc72ed4c4"]` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["aa02101f-e092-4415-b04c-893d4e83731a"]` | `["0c1fd9cc-481f-482c-a88d-71c496424473"]` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-31T04:55:04.7788242Z → 2026-12-31T04:55:04.7793284Z | masked | `"2026-12-31T04:55:04.7788242Z"` | `"2026-12-31T04:55:04.7793284Z"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 1380c9fd-b1c6-4157-bd8d-69e8b6172423 → c1fba488-222f-4089-8b7e-fdb36df73d94 | masked | `"1380c9fd-b1c6-4157-bd8d-69e8b6172423"` | `"c1fba488-222f-4089-8b7e-fdb36df73d94"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): dd4f952f-de2f-4d7b-8bff-25d3938d53bd → d997c77b-33f3-4b92-a307-5fc625d3a9bb | masked | `"dd4f952f-de2f-4d7b-8bff-25d3938d53bd"` | `"d997c77b-33f3-4b92-a307-5fc625d3a9bb"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-31T04:55:04.7788242Z → 2026-12-31T04:55:04.7793284Z | masked | `"2026-12-31T04:55:04.7788242Z"` | `"2026-12-31T04:55:04.7793284Z"` |

## Recent Mirrored Requests

| Time | Method | Path | Status A → B | Latency A → B (ms) | Findings |
| :--- | :--- | :--- | :--- | :--- | ---: |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.633 → 2.875 | 0 |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.339 → 2.588 | 0 |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.623 → 3.071 | 0 |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.533 → 2.564 | 0 |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.581 → 3.102 | 0 |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.537 → 2.629 | 0 |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | 201 → 201 | 0.524 → 0.000 | 2 |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 3.044 → 48.254 | 0 |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 2.588 → 48.653 | 0 |
| 2026-12-31T04:55:04Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 2.572 → 47.757 | 0 |
| 2026-12-31T04:55:04Z | POST | `/api/v1/orders` | 201 → 201 | 0.000 → 0.504 | 1 |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | 200 → 200 | 0.000 → 0.507 | 2 |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | 200 → 200 | 0.513 → 0.000 | 1 |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1001` | 200 → 200 | 0.515 → 0.000 | 2 |
| 2026-12-31T04:55:05Z | GET | `/api/v1/orders/ord_1002` | 200 → 200 | 0.517 → 0.000 | 1 |

---
_Generated by WireTwin Live Shadow Diff_
