# WireTwin Live Shadow Diff Report

- Generated: 2027-01-01T04:19:45Z
- Started: 2027-01-01T04:19:44Z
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
| Noise-masked differences | 127 |
| Mirror writes enabled | true |

## Endpoints

| Method | Template | Mirrored | Mismatches | Errors | Avg A (ms) | Avg B (ms) | Avg Δ (ms) |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| GET | `/api/v1/orders/{id}` | 4 | 4 | 0 | 0.260 | 0.147 | -0.112 |
| GET | `/api/v1/products/prod_basic` | 3 | 0 | 0 | 2.539 | 2.924 | +0.385 |
| GET | `/api/v1/products/prod_bundle` | 3 | 0 | 0 | 2.564 | 2.778 | +0.214 |
| GET | `/api/v1/products/prod_tail` | 3 | 0 | 0 | 2.780 | 48.010 | +45.230 |
| POST | `/api/v1/orders` | 2 | 2 | 0 | 0.514 | 0.000 | -0.513 |

## Findings

| Time | Method | Path | Category | Field | Message | Noise | A | B |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"98c07d0b-9c25-4242-803d-94b412c24df7\""]` | `["\"f1e9068c-8adf-4885-b6fe-28c0ae243694\""]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["21c7d501-e01e-4ad7-b1d2-5009b302db7d"]` | `["9bd3c0ab-32cc-4e15-82f7-e39b1bd13962"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["8303b84b-11d5-46dd-b8be-6e6c53f3ec77"]` | `["3b985ad1-e358-4574-8f89-ccd8ac1c42d5"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798777184545 → 1798777184548 | masked | `1798777184545` | `1798777184548` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 0ae1a916-34a3-4899-88ef-5cd64edc2c8c → 5fb7d985-19a9-46cb-8848-bcea0dbe1a06 | masked | `"0ae1a916-34a3-4899-88ef-5cd64edc2c8c"` | `"5fb7d985-19a9-46cb-8848-bcea0dbe1a06"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2027-01-01T04:19:44.5452735Z → 2027-01-01T04:19:44.5483563Z | masked | `"2027-01-01T04:19:44.5452735Z"` | `"2027-01-01T04:19:44.5483563Z"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 3eb57b99-cf3a-4361-91c4-347513d57049 → fe6b71ce-f5e3-42e5-a497-e27e2baaf7fc | masked | `"3eb57b99-cf3a-4361-91c4-347513d57049"` | `"fe6b71ce-f5e3-42e5-a497-e27e2baaf7fc"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"72541add-72a3-45b7-91ab-60da97e8e01f\""]` | `["\"7f08a8a2-ea4e-41d4-a2b6-6c2c330988ca\""]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["64a5f9db-98b9-4f2f-af25-d7c2e55b9540"]` | `["5483f296-6743-45cb-a8b4-db8c1aa7e5d7"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.35"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["4bde7233-7240-430d-90fe-0cda63dae040"]` | `["0e03c9f7-0fa4-4b1d-bea0-d8715b8ae011"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798777184548 → 1798777184551 | masked | `1798777184548` | `1798777184551` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 8b8c1d44-8bae-4e4b-99e0-8164bbf994dc → 459f9027-79e2-4d13-91db-6d00af551179 | masked | `"8b8c1d44-8bae-4e4b-99e0-8164bbf994dc"` | `"459f9027-79e2-4d13-91db-6d00af551179"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2027-01-01T04:19:44.5483563Z → 2027-01-01T04:19:44.5514426Z | masked | `"2027-01-01T04:19:44.5483563Z"` | `"2027-01-01T04:19:44.5514426Z"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 804b10d6-3334-4f58-82f4-4b45a9661896 → 1c908338-1fa3-4f53-b266-7a6bf0ba8696 | masked | `"804b10d6-3334-4f58-82f4-4b45a9661896"` | `"1c908338-1fa3-4f53-b266-7a6bf0ba8696"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"428f5240-787d-42ff-84de-9eee4994adbc\""]` | `["\"271d8a71-5415-4a46-b072-481e8f3529ee\""]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["e206737a-f1a1-4963-bf1d-e4435df47cc9"]` | `["069f1b00-d860-44b8-8dcb-e15e5c6174da"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.45"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["05034b11-f8b0-46db-a58a-159087c2af16"]` | `["ef21898a-cfe0-4319-b490-f9646090999a"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798777184553 → 1798777184556 | masked | `1798777184553` | `1798777184556` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 21692e0d-7cd7-41e9-9220-d481fa30db15 → edcf11ad-045f-4777-a5db-87bb5dbd3510 | masked | `"21692e0d-7cd7-41e9-9220-d481fa30db15"` | `"edcf11ad-045f-4777-a5db-87bb5dbd3510"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2027-01-01T04:19:44.553466Z → 2027-01-01T04:19:44.5566039Z | masked | `"2027-01-01T04:19:44.553466Z"` | `"2027-01-01T04:19:44.5566039Z"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): b5f9012e-b718-4363-9906-323352e57945 → a132a19c-63ee-400b-8992-160ab332a2c4 | masked | `"b5f9012e-b718-4363-9906-323352e57945"` | `"a132a19c-63ee-400b-8992-160ab332a2c4"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"928a2c87-417b-400d-8f1d-22758ff81953\""]` | `["\"d7049369-2f01-4afa-abcd-43ade255705d\""]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["1a736dac-4e1b-4215-a010-7e281547d616"]` | `["c0778969-25f5-420f-9e37-47cd5de4ddfc"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.15"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["eecdb435-7f7a-407c-923a-2066e202fbb6"]` | `["152db74c-bae2-4591-9764-83668c074729"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798777184557 → 1798777184559 | masked | `1798777184557` | `1798777184559` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 4025c69e-8f5a-4fc7-9f76-80a23b1ce2cf → 98c7fef5-52a7-4f84-92ce-e02362bc34ca | masked | `"4025c69e-8f5a-4fc7-9f76-80a23b1ce2cf"` | `"98c7fef5-52a7-4f84-92ce-e02362bc34ca"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2027-01-01T04:19:44.5571161Z → 2027-01-01T04:19:44.5596952Z | masked | `"2027-01-01T04:19:44.5571161Z"` | `"2027-01-01T04:19:44.5596952Z"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 8915fe18-2b55-4d48-ab5d-4ab0b761f5f7 → 29000337-8b42-4771-93bf-6da80397e58c | masked | `"8915fe18-2b55-4d48-ab5d-4ab0b761f5f7"` | `"29000337-8b42-4771-93bf-6da80397e58c"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"34c7c66e-4705-4621-a94a-10ef51259196\""]` | `["\"8731ecfe-a950-45e6-8987-d3d92ae1f373\""]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["d2a891b4-0fa8-440f-8970-3c04f1eb79b5"]` | `["895cd16d-a319-4e91-bd32-f420b47a8747"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.45"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["2c26419c-8a63-48b8-9dd5-5cf504144d7a"]` | `["2b61dfbe-36a2-484f-a718-3807cecacd71"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798777184563 → 1798777184566 | masked | `1798777184563` | `1798777184566` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): ad2e1c8e-772a-49e3-a841-c648c4af7d05 → dba5b316-79d8-4e78-b4ed-3f89bf891c86 | masked | `"ad2e1c8e-772a-49e3-a841-c648c4af7d05"` | `"dba5b316-79d8-4e78-b4ed-3f89bf891c86"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2027-01-01T04:19:44.5632934Z → 2027-01-01T04:19:44.5663467Z | masked | `"2027-01-01T04:19:44.5632934Z"` | `"2027-01-01T04:19:44.5663467Z"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 92a3c357-d934-43a2-9161-0310db55f91a → 95d77c4f-0a0e-4752-a36a-06cc920179fd | masked | `"92a3c357-d934-43a2-9161-0310db55f91a"` | `"95d77c4f-0a0e-4752-a36a-06cc920179fd"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"6b0342f8-d592-4a9d-92a2-b80a0a0773d8\""]` | `["\"529e2527-e468-4027-b978-87f9cca72355\""]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["f412fca2-affa-47d4-bfe5-08f27ee777a7"]` | `["83e9b68b-f045-4f16-849b-531e88060bcc"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.35"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["a26c732b-758d-4f19-b9f3-0380a50be5b4"]` | `["183a792d-b8de-4acb-a17e-130865e9e054"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798777184566 → 1798777184569 | masked | `1798777184566` | `1798777184569` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): ae50af11-393b-4910-9c61-c082708b1874 → 3ab1ad82-58b4-4c6d-a71d-05c33f627672 | masked | `"ae50af11-393b-4910-9c61-c082708b1874"` | `"3ab1ad82-58b4-4c6d-a71d-05c33f627672"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2027-01-01T04:19:44.5663467Z → 2027-01-01T04:19:44.5695182Z | masked | `"2027-01-01T04:19:44.5663467Z"` | `"2027-01-01T04:19:44.5695182Z"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): f2ba201e-eae0-4365-8fe1-7c8668903ad2 → 6ff0f122-427e-4d44-9861-64729e51c60b | masked | `"f2ba201e-eae0-4365-8fe1-7c8668903ad2"` | `"6ff0f122-427e-4d44-9861-64729e51c60b"` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"2c15bab1-0241-4881-8978-05ac4067e839\""]` | `["\"29aa78cc-8741-4427-9715-717638e0f759\""]` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["25c0ac62-e4c8-4471-b565-50121d831b81"]` | `["9c2bec0a-ce23-4315-bc2f-def3011f557d"]` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.35"]` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["3dfdd239-7886-4e60-a2ba-0ca598f91d9d"]` | `["14cac737-4b58-45d7-9e1f-d570f6ab8f3b"]` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2027-01-01T04:19:44.5673708Z → 2027-01-01T04:19:44.5695182Z | masked | `"2027-01-01T04:19:44.5673708Z"` | `"2027-01-01T04:19:44.5695182Z"` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798777184567 → 1798777184569 | masked | `1798777184567` | `1798777184569` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 113a0636-8abb-490a-afb9-73c55dee5387 → 543b4aae-3204-491c-b913-3ed4812f73a2 | masked | `"113a0636-8abb-490a-afb9-73c55dee5387"` | `"543b4aae-3204-491c-b913-3ed4812f73a2"` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2027-01-01T04:19:44.5673708Z → 2027-01-01T04:19:44.5695182Z | masked | `"2027-01-01T04:19:44.5673708Z"` | `"2027-01-01T04:19:44.5695182Z"` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): e1434a15-9418-49bd-ad27-123fb5d322b1 → 8eaf6212-af1d-4458-9908-8b5dce866f41 | masked | `"e1434a15-9418-49bd-ad27-123fb5d322b1"` | `"8eaf6212-af1d-4458-9908-8b5dce866f41"` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2027-01-01T04:19:44.5673708Z → 2027-01-01T04:19:44.5695182Z | masked | `"2027-01-01T04:19:44.5673708Z"` | `"2027-01-01T04:19:44.5695182Z"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"d60d044f-be28-40a5-9932-f9e29c99b96d\""]` | `["\"6cda1508-d916-47e8-8528-4cca3bc2e09a\""]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["37b8b985-03c3-4423-95ca-0f7baedee680"]` | `["5821ac5d-71f3-4e36-bbde-0683733360ff"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["e832b305-9897-4b32-b1c6-c02ad1c80971"]` | `["e218290a-7ad7-4047-abda-b51481cf6623"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798777184542 → 1798777184590 | masked | `1798777184542` | `1798777184590` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): fc80fa3c-77ce-4baa-ae28-abc1ace28328 → 43725262-c4ce-47ba-bba5-8124df50fb78 | masked | `"fc80fa3c-77ce-4baa-ae28-abc1ace28328"` | `"43725262-c4ce-47ba-bba5-8124df50fb78"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2027-01-01T04:19:44.5422059Z → 2027-01-01T04:19:44.5908779Z | masked | `"2027-01-01T04:19:44.5422059Z"` | `"2027-01-01T04:19:44.5908779Z"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 2641e293-c567-42de-9520-46262fe19f3f → 9d85bb80-4dff-4d00-9726-20a2cc60f4ee | masked | `"2641e293-c567-42de-9520-46262fe19f3f"` | `"9d85bb80-4dff-4d00-9726-20a2cc60f4ee"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"0baabb2d-10a6-4b9b-917e-b01f8389f28c\""]` | `["\"b9c3e6b3-c5d8-4ff8-90a9-890d17bbbf87\""]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["0b4b88a5-f6b5-4c55-a796-53c4e332efb1"]` | `["6e0018cb-fb0f-4e56-a121-2cdaaa503f33"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.45"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["f5974408-77fd-4bb4-b1b9-129d595fe8c1"]` | `["2b9b4b91-ae12-4e93-aa63-ecb266f418c1"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798777184551 → 1798777184599 | masked | `1798777184551` | `1798777184599` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 77f344c4-36d0-4c3b-97ab-124def97945a → 3b1b7dcf-b3a9-4b96-b5c2-be1c90ee3334 | masked | `"77f344c4-36d0-4c3b-97ab-124def97945a"` | `"3b1b7dcf-b3a9-4b96-b5c2-be1c90ee3334"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2027-01-01T04:19:44.5514426Z → 2027-01-01T04:19:44.5990615Z | masked | `"2027-01-01T04:19:44.5514426Z"` | `"2027-01-01T04:19:44.5990615Z"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): a5e208aa-3210-44f2-ae8b-09232ad09c78 → 60393b6d-1da0-41f1-93fc-530196228c77 | masked | `"a5e208aa-3210-44f2-ae8b-09232ad09c78"` | `"60393b6d-1da0-41f1-93fc-530196228c77"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"9b7b6daa-5eb0-4db4-ab8c-97e408cb394c\""]` | `["\"f156bdc9-0c66-4a39-b8f9-1930aee8fb1e\""]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["add9d81b-7a21-46c2-913e-2eaaa9fca70e"]` | `["a2dc71c4-4ba9-455f-8825-55bd0df6476a"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.15"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["ecb354e8-a59d-4182-8b06-043e519c2b8e"]` | `["ebca7450-5290-4c44-b5c6-f23ab7ad37c9"]` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798777184560 → 1798777184607 | masked | `1798777184560` | `1798777184607` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 436c27a1-cb06-4115-914d-19a199fe048c → 56027fb4-bbb1-4ac9-9bca-bb211271e8d4 | masked | `"436c27a1-cb06-4115-914d-19a199fe048c"` | `"56027fb4-bbb1-4ac9-9bca-bb211271e8d4"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2027-01-01T04:19:44.560213Z → 2027-01-01T04:19:44.607952Z | masked | `"2027-01-01T04:19:44.560213Z"` | `"2027-01-01T04:19:44.607952Z"` |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 9303ce48-2847-4217-b0e0-4ffdf17c6340 → 3a1895aa-3556-4227-b01f-0122e756b76f | masked | `"9303ce48-2847-4217-b0e0-4ffdf17c6340"` | `"3a1895aa-3556-4227-b01f-0122e756b76f"` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"a83d4767-b656-47b1-8985-89c04d011a68\""]` | `["\"b1950250-fd7e-4414-9452-a6ef0c9bcf7a\""]` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["30c70633-79cb-42ee-8886-3c8304db783e"]` | `["ed08f74d-8fc7-4019-85ee-df9a3351c8a1"]` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["b290495b-a448-44a3-a37d-fe662a1f6d93"]` | `["003b6750-fe1d-42e7-9cf5-bb6bd7c8c50f"]` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2027-01-01T04:19:44.8334103Z → 2027-01-01T04:19:44.8339187Z | masked | `"2027-01-01T04:19:44.8334103Z"` | `"2027-01-01T04:19:44.8339187Z"` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 405ab253-6d92-4ba2-98e5-94568c5a8c99 → b5a89eaf-2abd-4311-9a38-b6547b9e666a | masked | `"405ab253-6d92-4ba2-98e5-94568c5a8c99"` | `"b5a89eaf-2abd-4311-9a38-b6547b9e666a"` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2027-01-01T04:19:44.8334103Z → 2027-01-01T04:19:44.8339187Z | masked | `"2027-01-01T04:19:44.8334103Z"` | `"2027-01-01T04:19:44.8339187Z"` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): ffad601b-5ebd-4930-a03a-329d10f58366 → 4cc9fc5b-f7a6-43ff-bff7-51902ae06a24 | masked | `"ffad601b-5ebd-4930-a03a-329d10f58366"` | `"4cc9fc5b-f7a6-43ff-bff7-51902ae06a24"` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2027-01-01T04:19:44.8334103Z → 2027-01-01T04:19:44.8339187Z | masked | `"2027-01-01T04:19:44.8334103Z"` | `"2027-01-01T04:19:44.8339187Z"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"0c6ec49d-7dc6-4960-bebe-92fe3b51d001\""]` | `["\"d32c9b32-6008-45b6-984f-6c7f245714c8\""]` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["280a54ca-52f5-4cbc-a463-38515a6dca3f"]` | `["285cfb5b-a638-418b-8a4e-baf8d8672909"]` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.35"]` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["6f5a78e7-d570-4003-bf19-92ea9bc649c1"]` | `["2cf86f55-3a0e-440e-b64e-52745710dc1c"]` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2027-01-01T04:19:44.5673708Z → 2027-01-01T04:19:44.5695182Z | masked | `"2027-01-01T04:19:44.5673708Z"` | `"2027-01-01T04:19:44.5695182Z"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798777185096 → 1798777185097 | masked | `1798777185096` | `1798777185097` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): f9b64284-81da-4969-a720-50c4f42421f1 → 48b214c3-20cd-401a-9217-18bfaa9d1352 | masked | `"f9b64284-81da-4969-a720-50c4f42421f1"` | `"48b214c3-20cd-401a-9217-18bfaa9d1352"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2027-01-01T04:19:45.096834Z → 2027-01-01T04:19:45.0973422Z | masked | `"2027-01-01T04:19:45.096834Z"` | `"2027-01-01T04:19:45.0973422Z"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 1f19ab29-adc6-41d0-826d-04a4e6a911f7 → f9e1f1fd-c993-44b4-8c24-6cb75284b5d0 | masked | `"1f19ab29-adc6-41d0-826d-04a4e6a911f7"` | `"f9e1f1fd-c993-44b4-8c24-6cb75284b5d0"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2027-01-01T04:19:44.5673708Z → 2027-01-01T04:19:44.5695182Z | masked | `"2027-01-01T04:19:44.5673708Z"` | `"2027-01-01T04:19:44.5695182Z"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"397f03a6-ca56-478b-b656-2de5412f47fd\""]` | `["\"53f69d1b-12f1-49ae-b2d8-669a32cbbdc4\""]` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["b4a5ab47-f3b8-47f1-80c5-bfeb1ec3146a"]` | `["f80f0ad7-5b20-4eb8-af7e-22d52a295389"]` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.15"]` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["afaa7cef-89b3-4033-8bc7-0c02f8f46617"]` | `["87fdea6e-c001-4be0-bb2a-5f90bb9a6ffe"]` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2027-01-01T04:19:44.8334103Z → 2027-01-01T04:19:44.8339187Z | masked | `"2027-01-01T04:19:44.8334103Z"` | `"2027-01-01T04:19:44.8339187Z"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798777185097 → 1798777185098 | masked | `1798777185097` | `1798777185098` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): c988b357-b201-40ec-ab4c-2753cd47da7f → 8e23b65d-cc1f-4b95-b8a0-17c832b30c9a | masked | `"c988b357-b201-40ec-ab4c-2753cd47da7f"` | `"8e23b65d-cc1f-4b95-b8a0-17c832b30c9a"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2027-01-01T04:19:45.0978751Z → 2027-01-01T04:19:45.0984648Z | masked | `"2027-01-01T04:19:45.0978751Z"` | `"2027-01-01T04:19:45.0984648Z"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 74f96c25-dcf0-4bfd-827f-fa6eca58243c → bc257ce6-9411-419e-b05f-0e04386abf27 | masked | `"74f96c25-dcf0-4bfd-827f-fa6eca58243c"` | `"bc257ce6-9411-419e-b05f-0e04386abf27"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2027-01-01T04:19:44.8334103Z → 2027-01-01T04:19:44.8339187Z | masked | `"2027-01-01T04:19:44.8334103Z"` | `"2027-01-01T04:19:44.8339187Z"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"a89f9e07-5ca1-4c4b-bc0f-a06760ece3d6\""]` | `["\"1e0bc719-0f56-4466-b578-81c224429b15\""]` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["8b5ab5d2-ca9c-468a-bc7f-62c33c8c1a17"]` | `["194d4d96-9911-4626-9432-9c2f07d3eaea"]` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.45"]` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["9e479c5e-e0a8-4e73-bd7f-657c6921eae4"]` | `["85043e52-6418-4557-ac68-a06cf7bfc74a"]` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2027-01-01T04:19:44.5673708Z → 2027-01-01T04:19:44.5695182Z | masked | `"2027-01-01T04:19:44.5673708Z"` | `"2027-01-01T04:19:44.5695182Z"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): fd4ef5ab-a1d0-4590-8329-9780a84d35ee → ba4e9a3a-3f87-412d-be65-8ac5ea9964d1 | masked | `"fd4ef5ab-a1d0-4590-8329-9780a84d35ee"` | `"ba4e9a3a-3f87-412d-be65-8ac5ea9964d1"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2027-01-01T04:19:45.0984648Z → 2027-01-01T04:19:45.0989915Z | masked | `"2027-01-01T04:19:45.0984648Z"` | `"2027-01-01T04:19:45.0989915Z"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 8c6e0b8e-b427-400e-9d7b-c11c2009d6f3 → 0ddcfd03-b316-4f1e-81da-d4ccb4068275 | masked | `"8c6e0b8e-b427-400e-9d7b-c11c2009d6f3"` | `"0ddcfd03-b316-4f1e-81da-d4ccb4068275"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2027-01-01T04:19:44.5673708Z → 2027-01-01T04:19:44.5695182Z | masked | `"2027-01-01T04:19:44.5673708Z"` | `"2027-01-01T04:19:44.5695182Z"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"a59f8099-e6c9-4f24-b0c5-38026615bdd9\""]` | `["\"ca94e259-a921-4d46-a001-ae29e71dbe9f\""]` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["e04ef49c-b870-443c-8bf7-d00364885878"]` | `["b96196fe-43c5-4670-ba88-431fe5e91d3b"]` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.15"]` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["8f6d1c3e-3702-4695-81e5-d1c7baf5280d"]` | `["b1dc06ed-b805-42db-bfcf-0861b9dbeb7a"]` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2027-01-01T04:19:44.8334103Z → 2027-01-01T04:19:44.8339187Z | masked | `"2027-01-01T04:19:44.8334103Z"` | `"2027-01-01T04:19:44.8339187Z"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798777185098 → 1798777185099 | masked | `1798777185098` | `1798777185099` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 5bce20ea-5ff7-4d34-9553-2f0e4bbce106 → 6dfbbaba-02c1-41f0-9c97-4699a38d6e31 | masked | `"5bce20ea-5ff7-4d34-9553-2f0e4bbce106"` | `"6dfbbaba-02c1-41f0-9c97-4699a38d6e31"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2027-01-01T04:19:45.0989915Z → 2027-01-01T04:19:45.0995068Z | masked | `"2027-01-01T04:19:45.0989915Z"` | `"2027-01-01T04:19:45.0995068Z"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): a55d6713-66ab-4729-a4b0-913be6c4c312 → 73717cb4-2ce0-4723-bc7c-9e150408defc | masked | `"a55d6713-66ab-4729-a4b0-913be6c4c312"` | `"73717cb4-2ce0-4723-bc7c-9e150408defc"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2027-01-01T04:19:44.8334103Z → 2027-01-01T04:19:44.8339187Z | masked | `"2027-01-01T04:19:44.8334103Z"` | `"2027-01-01T04:19:44.8339187Z"` |

## Recent Mirrored Requests

| Time | Method | Path | Status A → B | Latency A → B (ms) | Findings |
| :--- | :--- | :--- | :--- | :--- | ---: |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.533 → 3.083 | 0 |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.548 → 3.086 | 0 |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.527 → 2.634 | 0 |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.624 → 2.579 | 0 |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.555 → 3.053 | 0 |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.521 → 2.667 | 0 |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | 201 → 201 | 0.520 → 0.000 | 2 |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 3.228 → 48.672 | 0 |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 2.552 → 47.619 | 0 |
| 2027-01-01T04:19:44Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 2.560 → 47.739 | 0 |
| 2027-01-01T04:19:44Z | POST | `/api/v1/orders` | 201 → 201 | 0.508 → 0.000 | 1 |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | 200 → 200 | 0.000 → 0.000 | 2 |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | 200 → 200 | 0.000 → 0.590 | 1 |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1001` | 200 → 200 | 0.527 → 0.000 | 2 |
| 2027-01-01T04:19:45Z | GET | `/api/v1/orders/ord_1002` | 200 → 200 | 0.515 → 0.000 | 1 |

---
_Generated by WireTwin Live Shadow Diff_
