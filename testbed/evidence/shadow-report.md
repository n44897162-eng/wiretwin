# WireTwin Live Shadow Diff Report

- Generated: 2026-12-30T12:55:49Z
- Started: 2026-12-30T12:55:47Z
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
| GET | `/api/v1/orders/{id}` | 4 | 4 | 0 | 0.386 | 0.384 | -0.001 |
| GET | `/api/v1/products/prod_basic` | 3 | 0 | 0 | 2.812 | 3.357 | +0.545 |
| GET | `/api/v1/products/prod_bundle` | 3 | 0 | 0 | 2.824 | 2.598 | -0.225 |
| GET | `/api/v1/products/prod_tail` | 3 | 0 | 0 | 2.870 | 48.127 | +45.257 |
| POST | `/api/v1/orders` | 2 | 2 | 0 | 0.260 | 0.252 | -0.007 |

## Findings

| Time | Method | Path | Category | Field | Message | Noise | A | B |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 12:55:47 GMT"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"19d4c013-a8ce-4475-b738-846bc2d93ebd\""]` | `["\"44ca63bd-542c-4905-9163-7bb5667e9ed4\""]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["7a66ac57-1042-4cc7-a297-f31760b61a7e"]` | `["c8d13bd7-5da3-4bbb-86c2-094455ab1f6e"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.35"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["13ebc8c2-891a-4ed1-999f-f0a631096a3e"]` | `["51114a81-dcd5-49b8-8800-34ca9c85cfb6"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635347827 → 1798635347831 | masked | `1798635347827` | `1798635347831` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): c7a28918-016b-45a2-8986-ad9322c8275a → b8d4506b-8021-4c1a-a85c-162a190239d6 | masked | `"c7a28918-016b-45a2-8986-ad9322c8275a"` | `"b8d4506b-8021-4c1a-a85c-162a190239d6"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T12:55:47.8277321Z → 2026-12-30T12:55:47.831295Z | masked | `"2026-12-30T12:55:47.8277321Z"` | `"2026-12-30T12:55:47.831295Z"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 4f9af9c9-b0f0-4ecb-8a5f-842ef206dac9 → 4ff6dd79-4f24-47dc-963a-aa3398702e17 | masked | `"4f9af9c9-b0f0-4ecb-8a5f-842ef206dac9"` | `"4ff6dd79-4f24-47dc-963a-aa3398702e17"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 12:55:47 GMT"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"e4b4cb18-2f5b-456c-9022-195ba7c7dd3f\""]` | `["\"3acebe0c-f69d-481d-9423-368773135e30\""]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["d82fc600-3ab6-4d1d-a701-feec1e7f29a9"]` | `["143a4090-67e5-4b1d-9fff-184bc90fcfec"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["3191b9d5-8425-453a-bff6-0bb77deef497"]` | `["98f14102-6531-48d7-9f6b-59ffa0261d3d"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635347831 → 1798635347833 | masked | `1798635347831` | `1798635347833` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 3bb3796f-4176-464f-a40f-7e2dadba60d3 → b05ac67c-a444-4090-b5cf-4ebb1a927e0f | masked | `"3bb3796f-4176-464f-a40f-7e2dadba60d3"` | `"b05ac67c-a444-4090-b5cf-4ebb1a927e0f"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T12:55:47.831295Z → 2026-12-30T12:55:47.8338886Z | masked | `"2026-12-30T12:55:47.831295Z"` | `"2026-12-30T12:55:47.8338886Z"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 0c07d0a0-c986-490a-9255-84188150d7de → ba87eedc-6f02-4a04-8285-9ff406fce3a9 | masked | `"0c07d0a0-c986-490a-9255-84188150d7de"` | `"ba87eedc-6f02-4a04-8285-9ff406fce3a9"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 12:55:47 GMT"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"6d18efa9-ba54-437b-9a05-0c18f25cc90f\""]` | `["\"2cc70214-1285-43a7-8e5a-b06854c1d6f0\""]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["8a2601c0-9358-4699-b7a0-9246d627c868"]` | `["2b54e357-c18d-4b56-a542-405235bb41df"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.25"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["0a689101-5754-4ff3-80b5-4aafe3226fba"]` | `["292f4ccc-d3c5-4c1e-bf14-38c34639d57b"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635347838 → 1798635347841 | masked | `1798635347838` | `1798635347841` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 4ef23f96-2f35-4fed-817f-eec665e4522c → d6b99537-d25b-4ba1-89e3-6e6f8d73ed4f | masked | `"4ef23f96-2f35-4fed-817f-eec665e4522c"` | `"d6b99537-d25b-4ba1-89e3-6e6f8d73ed4f"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T12:55:47.8381238Z → 2026-12-30T12:55:47.8415009Z | masked | `"2026-12-30T12:55:47.8381238Z"` | `"2026-12-30T12:55:47.8415009Z"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): e18bdfb4-ff5f-45b6-9e37-4b563d1cd4df → 060592d2-7526-437f-9524-49603bb7970d | masked | `"e18bdfb4-ff5f-45b6-9e37-4b563d1cd4df"` | `"060592d2-7526-437f-9524-49603bb7970d"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 12:55:47 GMT"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"b46b314b-3fd1-4157-a64e-7b7c9e7ce11e\""]` | `["\"a62212d5-ff72-480a-868d-d505708dd12f\""]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["6e123087-8939-43aa-961c-6fdfbbd3b760"]` | `["77ae7bd9-42bb-4387-bead-062796bbb2bf"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["31548cd5-7658-443b-af2c-4adfe11541ee"]` | `["dbc11f7d-67fe-4c60-a81f-7c0d7c6b31ad"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635347841 → 1798635347844 | masked | `1798635347841` | `1798635347844` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): b0e83634-9e93-4999-afc4-17288b3b2b02 → fe3565dd-8464-4f71-90ef-b3b8eb4322db | masked | `"b0e83634-9e93-4999-afc4-17288b3b2b02"` | `"fe3565dd-8464-4f71-90ef-b3b8eb4322db"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T12:55:47.8415009Z → 2026-12-30T12:55:47.8441561Z | masked | `"2026-12-30T12:55:47.8415009Z"` | `"2026-12-30T12:55:47.8441561Z"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): a07c6237-d6f2-47a7-abae-1bf402599a20 → 662d6523-f770-4670-a93f-bf3e52bad251 | masked | `"a07c6237-d6f2-47a7-abae-1bf402599a20"` | `"662d6523-f770-4670-a93f-bf3e52bad251"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 12:55:47 GMT"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"02615dda-8764-4a7b-8432-f4d64de0a2aa\""]` | `["\"6ade0c20-4600-4bd5-9845-55e83e065b11\""]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["4a75c6f1-b721-4b14-a08d-51f71ca48ad3"]` | `["c435e000-b8f8-4b9b-b69a-c57b55c64820"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.35"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["1d24c239-a984-4d0b-acc9-4bdd4e42c031"]` | `["020b530d-e102-4508-9cbe-9bfc76a2bf83"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635347847 → 1798635347850 | masked | `1798635347847` | `1798635347850` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 3adb4f3c-2889-4de1-a139-5b9219d879f5 → 7c87cc5c-2c6a-4072-b1a3-63dc09677df3 | masked | `"3adb4f3c-2889-4de1-a139-5b9219d879f5"` | `"7c87cc5c-2c6a-4072-b1a3-63dc09677df3"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T12:55:47.8478483Z → 2026-12-30T12:55:47.8509778Z | masked | `"2026-12-30T12:55:47.8478483Z"` | `"2026-12-30T12:55:47.8509778Z"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 4ad9daca-838b-4bc3-abd7-c09dc19301fb → ff2754cf-3c42-48f3-8a6b-92ec70bdf04d | masked | `"4ad9daca-838b-4bc3-abd7-c09dc19301fb"` | `"ff2754cf-3c42-48f3-8a6b-92ec70bdf04d"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 12:55:47 GMT"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"d8676ed0-3c0a-4538-b7aa-23975d195221\""]` | `["\"b75c9136-3fc2-448e-a114-37a8698e6ea9\""]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["d1c5c486-6d08-4f62-bd7b-4076f7f94c66"]` | `["bde9729e-06c0-43c3-a714-d9f36d313273"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.15"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["e656c82b-9793-4699-81c0-8576945231c9"]` | `["d7df5c02-05a7-479e-be04-8debf39cd790"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635347850 → 1798635347854 | masked | `1798635347850` | `1798635347854` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 53d928a5-c14e-4dc6-8e19-572261741b92 → ea815f24-f664-49de-b94f-d02e08c977cb | masked | `"53d928a5-c14e-4dc6-8e19-572261741b92"` | `"ea815f24-f664-49de-b94f-d02e08c977cb"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T12:55:47.8509778Z → 2026-12-30T12:55:47.8545888Z | masked | `"2026-12-30T12:55:47.8509778Z"` | `"2026-12-30T12:55:47.8545888Z"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 1158d9f3-6e9e-486e-859b-691e44c75c19 → 64878e7b-77cb-4a76-8ee4-72685e30e724 | masked | `"1158d9f3-6e9e-486e-859b-691e44c75c19"` | `"64878e7b-77cb-4a76-8ee4-72685e30e724"` |
| 2026-12-30T12:55:47Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 12:55:47 GMT"]` |
| 2026-12-30T12:55:47Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"6e7f7158-4623-45cd-847e-00f3d1aa42c5\""]` | `["\"47dc2612-9e9d-4244-873a-db7eb279003e\""]` |
| 2026-12-30T12:55:47Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["9bc158ff-be11-496b-946f-9938bfe61838"]` | `["19c12a40-1d05-4ca7-9a29-2fb0e38b1fa0"]` |
| 2026-12-30T12:55:47Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.45"]` |
| 2026-12-30T12:55:47Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["d5d36f1d-0a2f-4197-ba41-61b42c6c9c3a"]` | `["b8a89392-aba7-43f3-bafc-af4fa65c57b2"]` |
| 2026-12-30T12:55:47Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T12:55:47.8520442Z → 2026-12-30T12:55:47.8551231Z | masked | `"2026-12-30T12:55:47.8520442Z"` | `"2026-12-30T12:55:47.8551231Z"` |
| 2026-12-30T12:55:47Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635347852 → 1798635347855 | masked | `1798635347852` | `1798635347855` |
| 2026-12-30T12:55:47Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): f4c30de8-b1e9-4a20-85be-3ced55ef6e4f → e716f577-46e6-41a7-be60-aaf1221ea5fd | masked | `"f4c30de8-b1e9-4a20-85be-3ced55ef6e4f"` | `"e716f577-46e6-41a7-be60-aaf1221ea5fd"` |
| 2026-12-30T12:55:47Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T12:55:47.8520442Z → 2026-12-30T12:55:47.8551231Z | masked | `"2026-12-30T12:55:47.8520442Z"` | `"2026-12-30T12:55:47.8551231Z"` |
| 2026-12-30T12:55:47Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 38f5dfe3-811b-42fe-a45d-08e02c82aa94 → fd12e967-1a22-4560-a831-e78e000eb115 | masked | `"38f5dfe3-811b-42fe-a45d-08e02c82aa94"` | `"fd12e967-1a22-4560-a831-e78e000eb115"` |
| 2026-12-30T12:55:47Z | POST | `/api/v1/orders` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T12:55:47Z | POST | `/api/v1/orders` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-30T12:55:47Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T12:55:47.8520442Z → 2026-12-30T12:55:47.8551231Z | masked | `"2026-12-30T12:55:47.8520442Z"` | `"2026-12-30T12:55:47.8551231Z"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 12:55:47 GMT"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"c484d205-db74-4b4b-968c-a39d13b1d89c\""]` | `["\"db818864-4462-4fd9-9d3b-ded1eaf9f54d\""]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["77920236-c454-4d9d-9aef-7dd4627d3ce5"]` | `["2858c748-fec5-4b6a-9a50-2121da10986c"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.35"]` | `["0.15"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["c395c394-dee4-47fd-baa7-66894b798720"]` | `["e7786326-c626-444c-8b4d-9ca1bca563a3"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635347824 → 1798635347872 | masked | `1798635347824` | `1798635347872` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): e181a78b-6898-4755-9eff-8f7bd46e7781 → d66eeafe-504e-4654-a88b-b7058930fcf3 | masked | `"e181a78b-6898-4755-9eff-8f7bd46e7781"` | `"d66eeafe-504e-4654-a88b-b7058930fcf3"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T12:55:47.8241118Z → 2026-12-30T12:55:47.8728216Z | masked | `"2026-12-30T12:55:47.8241118Z"` | `"2026-12-30T12:55:47.8728216Z"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 8b62c370-2de5-4956-81a8-33751f6dbd5e → b3cf6da2-0bfe-4aad-b047-6c9919fac4b0 | masked | `"8b62c370-2de5-4956-81a8-33751f6dbd5e"` | `"b3cf6da2-0bfe-4aad-b047-6c9919fac4b0"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 12:55:47 GMT"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"bf4397f6-0282-43d3-a185-6dc293684faa\""]` | `["\"93ddc7d7-2162-4edc-a2af-d81842f7f548\""]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["9aff0d92-9b42-4bf7-9d06-190749eb7a7a"]` | `["c47d4365-af1a-4a25-88af-d63cb18779f6"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.25"]` | `["0.45"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["0ef457df-5b4e-4662-9f24-41cc163fe9e2"]` | `["131591be-18ca-418e-bd5b-20a45c3f3c43"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635347834 → 1798635347882 | masked | `1798635347834` | `1798635347882` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 977b0602-e12f-4148-93f9-8a449617da76 → 6ed1a282-b578-4489-bc7f-17a44fb632ac | masked | `"977b0602-e12f-4148-93f9-8a449617da76"` | `"6ed1a282-b578-4489-bc7f-17a44fb632ac"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T12:55:47.8349041Z → 2026-12-30T12:55:47.8827395Z | masked | `"2026-12-30T12:55:47.8349041Z"` | `"2026-12-30T12:55:47.8827395Z"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): f70f2405-a106-4438-96f3-081c4ba6eb99 → 0382b630-4246-411b-b9bd-b3681be897ee | masked | `"f70f2405-a106-4438-96f3-081c4ba6eb99"` | `"0382b630-4246-411b-b9bd-b3681be897ee"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 12:55:47 GMT"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"2635947a-5f28-45fd-a065-971a595b0a89\""]` | `["\"b8d9e873-2d18-49eb-ad0e-26b140e2d107\""]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["0ce694f3-8f05-4517-aff8-f59d3d18d4fd"]` | `["78a76851-8948-45f4-bc8c-130770513607"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.25"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["3652f825-b19b-46a4-8444-3af429f321e8"]` | `["73ddbee3-8159-4da2-a3de-84deeba459ec"]` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635347844 → 1798635347892 | masked | `1798635347844` | `1798635347892` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): d1b8b8d4-1983-43bf-a18d-b9efadacea93 → c2f6a31f-2d8a-485d-97c2-1fbd424f214a | masked | `"d1b8b8d4-1983-43bf-a18d-b9efadacea93"` | `"c2f6a31f-2d8a-485d-97c2-1fbd424f214a"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T12:55:47.8446627Z → 2026-12-30T12:55:47.8924981Z | masked | `"2026-12-30T12:55:47.8446627Z"` | `"2026-12-30T12:55:47.8924981Z"` |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): b969ee12-70f4-4002-b290-2f7af3c14705 → 2963ae43-e97f-4de8-9c47-7273e0887b85 | masked | `"b969ee12-70f4-4002-b290-2f7af3c14705"` | `"2963ae43-e97f-4de8-9c47-7273e0887b85"` |
| 2026-12-30T12:55:48Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 12:55:48 GMT"]` |
| 2026-12-30T12:55:48Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"44e9d32d-82a0-4ff6-ae48-c0ec90cfbc7d\""]` | `["\"f77009b4-7230-4a40-afe1-be08099a821a\""]` |
| 2026-12-30T12:55:48Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["7fadd88c-2a95-4691-8ffa-097dae22203f"]` | `["5fa0ae65-f63e-49e2-947c-f134fa21efa4"]` |
| 2026-12-30T12:55:48Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.15"]` | `["0.35"]` |
| 2026-12-30T12:55:48Z | POST | `/api/v1/orders` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["4dbcfceb-0910-4582-93ae-f913b1bc3bf4"]` | `["a19b6c05-2a33-4f57-a613-7df80d902cf2"]` |
| 2026-12-30T12:55:48Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T12:55:48.113238Z → 2026-12-30T12:55:48.1137418Z | masked | `"2026-12-30T12:55:48.113238Z"` | `"2026-12-30T12:55:48.1137418Z"` |
| 2026-12-30T12:55:48Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 8b41908e-85b3-4285-a99a-6e96585066f1 → 8ed70640-181c-4479-a295-afe926550a4e | masked | `"8b41908e-85b3-4285-a99a-6e96585066f1"` | `"8ed70640-181c-4479-a295-afe926550a4e"` |
| 2026-12-30T12:55:48Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T12:55:48.113238Z → 2026-12-30T12:55:48.1137418Z | masked | `"2026-12-30T12:55:48.113238Z"` | `"2026-12-30T12:55:48.1137418Z"` |
| 2026-12-30T12:55:48Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 214f8ffe-f8c2-40e6-acb2-62d778e1a4bc → ab01d893-02e2-4233-b866-1ff987162920 | masked | `"214f8ffe-f8c2-40e6-acb2-62d778e1a4bc"` | `"ab01d893-02e2-4233-b866-1ff987162920"` |
| 2026-12-30T12:55:48Z | POST | `/api/v1/orders` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T12:55:48Z | POST | `/api/v1/orders` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T12:55:48.113238Z → 2026-12-30T12:55:48.1137418Z | masked | `"2026-12-30T12:55:48.113238Z"` | `"2026-12-30T12:55:48.1137418Z"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 12:55:48 GMT"]` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"afcdf13f-d66e-4aac-9ccb-8d86c3d3e5bc\""]` | `["\"28802f86-3b1e-4978-96c3-91af04b497a8\""]` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["cd49b8cb-24ac-4226-afae-2fc7c8afc2cb"]` | `["e6acd3fb-ef96-48d9-96fd-fbb20a09a266"]` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["cc82577f-efc1-48ce-94a4-8ba7a61b1ea2"]` | `["36af6932-5956-49c6-9ac4-8b60d368f1fc"]` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T12:55:47.8520442Z → 2026-12-30T12:55:47.8551231Z | masked | `"2026-12-30T12:55:47.8520442Z"` | `"2026-12-30T12:55:47.8551231Z"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 8bd002f0-88ac-4881-b1b8-5ea3d617a4ea → c0fe5e50-6bbc-49ed-a248-8cbee0acd53a | masked | `"8bd002f0-88ac-4881-b1b8-5ea3d617a4ea"` | `"c0fe5e50-6bbc-49ed-a248-8cbee0acd53a"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 4099207c-d71a-43e2-9c47-36b69189207c → 98841aa6-e1c9-4bcd-adc7-417bbee6ffe4 | masked | `"4099207c-d71a-43e2-9c47-36b69189207c"` | `"98841aa6-e1c9-4bcd-adc7-417bbee6ffe4"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T12:55:47.8520442Z → 2026-12-30T12:55:47.8551231Z | masked | `"2026-12-30T12:55:47.8520442Z"` | `"2026-12-30T12:55:47.8551231Z"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 12:55:48 GMT"]` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"fd84468b-e01c-41f9-8e24-7edd7ffce3dd\""]` | `["\"e7affd6f-926c-4d72-a671-3896bd16cfa5\""]` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["f47bf223-5ea3-46ca-8c40-5a08fdd1036e"]` | `["5068eda0-4e8d-4956-99c3-cdeb0af4b3f0"]` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["79fcba7a-6a31-477f-892c-bf1b094aebbf"]` | `["8b9705a5-2e9c-4e6b-a426-4973a4cd4281"]` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T12:55:48.113238Z → 2026-12-30T12:55:48.1137418Z | masked | `"2026-12-30T12:55:48.113238Z"` | `"2026-12-30T12:55:48.1137418Z"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635348377 → 1798635348378 | masked | `1798635348377` | `1798635348378` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 261adc78-d74e-4df2-abf3-9bbfc866ed3b → 1c2a7946-88e1-4012-9b42-65e717ebdad5 | masked | `"261adc78-d74e-4df2-abf3-9bbfc866ed3b"` | `"1c2a7946-88e1-4012-9b42-65e717ebdad5"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T12:55:48.3775662Z → 2026-12-30T12:55:48.3780738Z | masked | `"2026-12-30T12:55:48.3775662Z"` | `"2026-12-30T12:55:48.3780738Z"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 13234e84-8db3-466c-9646-ff8801512f11 → 6d4dd387-f714-4bf7-bf0b-eee353bf8980 | masked | `"13234e84-8db3-466c-9646-ff8801512f11"` | `"6d4dd387-f714-4bf7-bf0b-eee353bf8980"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T12:55:48.113238Z → 2026-12-30T12:55:48.1137418Z | masked | `"2026-12-30T12:55:48.113238Z"` | `"2026-12-30T12:55:48.1137418Z"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 12:55:48 GMT"]` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"f563c3cf-17f0-49d8-868d-9dda656527e2\""]` | `["\"f24c7001-d9c4-49e0-aa41-0456e95c3b97\""]` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["10677b21-2b10-4b7b-badb-642c31fd04b8"]` | `["6abcf467-27ba-41f6-9992-3815d47b22e5"]` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-runtime` | header x-runtime changed | masked | `["0.45"]` | `["0.15"]` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["554d21dc-4991-4a03-95ff-9f63d1a27345"]` | `["90e1666c-e67e-46f4-a4ca-04e809d150b9"]` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T12:55:47.8520442Z → 2026-12-30T12:55:47.8551231Z | masked | `"2026-12-30T12:55:47.8520442Z"` | `"2026-12-30T12:55:47.8551231Z"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.epoch_ms` | value changed (noise-classified): 1798635348378 → 1798635348379 | masked | `1798635348378` | `1798635348379` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): a796b9f6-55fc-42e2-9b6b-a2baae635e78 → 56837553-60a1-4b76-9cd6-3ef35a2584f1 | masked | `"a796b9f6-55fc-42e2-9b6b-a2baae635e78"` | `"56837553-60a1-4b76-9cd6-3ef35a2584f1"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.timestamp` | value changed (noise-classified): 2026-12-30T12:55:48.3785851Z → 2026-12-30T12:55:48.3790992Z | masked | `"2026-12-30T12:55:48.3785851Z"` | `"2026-12-30T12:55:48.3790992Z"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 9af054e9-a353-433a-a581-00c474e58dd1 → c7765cf9-1a02-409f-b3a2-8f2b2bbec322 | masked | `"9af054e9-a353-433a-a581-00c474e58dd1"` | `"c7765cf9-1a02-409f-b3a2-8f2b2bbec322"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | SCHEMA_BREAK | `$.shipping.zip` | field missing in B | no | `"200000"` | `` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T12:55:47.8520442Z → 2026-12-30T12:55:47.8551231Z | masked | `"2026-12-30T12:55:47.8520442Z"` | `"2026-12-30T12:55:47.8551231Z"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:date` | header date changed | masked | `null` | `["Wed, 30 Dec 2026 12:55:48 GMT"]` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:etag` | header etag changed | masked | `["\"e4a252b7-2b04-48d0-aa8e-f65c9e3d7282\""]` | `["\"71091224-36cc-43de-aa96-8f003c2b4131\""]` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-request-id` | header x-request-id changed | masked | `["98672bee-aa5e-4499-be63-25c23aedf321"]` | `["2ec0fc2b-9aee-4f9b-ab64-5bf3256e41f7"]` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | HEADER_CHANGE | `header:x-trace-id` | header x-trace-id changed | masked | `["22490f40-fc1d-44ac-b630-eaaf01269786"]` | `["5c9e54d2-326d-47b6-a574-e5c6a84e2d69"]` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.created_at` | value changed (noise-classified): 2026-12-30T12:55:48.113238Z → 2026-12-30T12:55:48.1137418Z | masked | `"2026-12-30T12:55:48.113238Z"` | `"2026-12-30T12:55:48.1137418Z"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.request_id` | value changed (noise-classified): 534adf9d-cb7b-48b6-a7b3-257048a141ee → 15d587e8-931c-4666-91e2-2364d28ec5f1 | masked | `"534adf9d-cb7b-48b6-a7b3-257048a141ee"` | `"15d587e8-931c-4666-91e2-2364d28ec5f1"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.meta.trace_id` | value changed (noise-classified): 2dec8d58-d749-4f8c-8beb-1ddd9c19437e → 34b17690-c8a2-4b50-8508-bc08695d66d7 | masked | `"2dec8d58-d749-4f8c-8beb-1ddd9c19437e"` | `"34b17690-c8a2-4b50-8508-bc08695d66d7"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | TYPE_DRIFT | `$.price` | type drift: number → string | no | `129.5` | `"129.50"` |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | VALUE_CHANGE | `$.updated_at` | value changed (noise-classified): 2026-12-30T12:55:48.113238Z → 2026-12-30T12:55:48.1137418Z | masked | `"2026-12-30T12:55:48.113238Z"` | `"2026-12-30T12:55:48.1137418Z"` |

## Recent Mirrored Requests

| Time | Method | Path | Status A → B | Latency A → B (ms) | Findings |
| :--- | :--- | :--- | :--- | :--- | ---: |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 3.079 → 3.563 | 0 |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 3.024 → 2.594 | 0 |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.708 → 3.377 | 0 |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.847 → 2.655 | 0 |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_basic` | 200 → 200 | 2.648 → 3.130 | 0 |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_bundle` | 200 → 200 | 2.602 → 2.545 | 0 |
| 2026-12-30T12:55:47Z | POST | `/api/v1/orders` | 201 → 201 | 0.521 → 0.000 | 2 |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 2.915 → 48.710 | 0 |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 3.067 → 47.835 | 0 |
| 2026-12-30T12:55:47Z | GET | `/api/v1/products/prod_tail` | 200 → 200 | 2.627 → 47.835 | 0 |
| 2026-12-30T12:55:48Z | POST | `/api/v1/orders` | 201 → 201 | 0.000 → 0.504 | 1 |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | 200 → 200 | 0.000 → 0.514 | 2 |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | 200 → 200 | 0.516 → 0.508 | 1 |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1001` | 200 → 200 | 0.511 → 0.514 | 2 |
| 2026-12-30T12:55:48Z | GET | `/api/v1/orders/ord_1002` | 200 → 200 | 0.515 → 0.000 | 1 |

---
_Generated by WireTwin Live Shadow Diff_
