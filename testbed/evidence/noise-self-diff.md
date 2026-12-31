# WireTwin Semantic Regression Report

- **Session**: `noise-self` (sess_ec4ba66d7f565182)
- **Target A (baseline)**: `http://127.0.0.1:19112`
- **Target B (candidate)**: `http://127.0.0.1:19112`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-31T04:54:49Z

## Regression Summary

| Metric | Value |
| :--- | ---: |
| Regression health score | **100 / 100** |
| Active regressions | **0** |
| Breaking changes | 0 |
| Type drifts | 0 |
| Schema breaks | 0 |
| Value changes | 0 |
| Status changes | 0 |
| Latency regressions | 0 |
| TTFT regressions | 0 |
| Tool call schema drifts | 0 |
| Finish reason changes | 0 |
| Token inflations | 0 |
| Noise-classified differences masked | 78 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798692888889` | `1798692888891` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"9d9624d3-fe29-480b-b0e7-3a8f8e94fc07"` | `"cbff805a-1018-420a-b784-c2903a1aae0f"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T04:54:48.8890657Z"` | `"2026-12-31T04:54:48.8918759Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"24be1a2a-a7ff-4b45-a656-3d8c493e6766"` | `"c0d3d620-f78d-47d1-8a63-7224810940ab"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"dc2e3f70-dcca-4d79-9b5d-118188b83e41\""]` | `["\"39e8cfae-cb71-4621-bc0b-e3080ba8c494\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["610a18ff-28ed-40a3-8866-7b4701c700a7"]` | `["732e2088-d190-4ac0-8987-a35b21d971e0"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.45"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["aa85feb6-3d44-4a42-9fd4-ae5f7c076239"]` | `["f0fde8a7-0aa9-4ce9-b17e-1d3053c5ab86"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798692888894` | `1798692888897` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"13677d7c-aa9b-453f-9c78-86710d5cc26c"` | `"bee7608b-8caa-4fa1-a21e-79abf480ff03"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T04:54:48.8944201Z"` | `"2026-12-31T04:54:48.8974553Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"a49420a8-c22c-45a1-bfbe-1ec646488c88"` | `"1d7d6449-acb0-4129-b25a-7719a6975449"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"26f9f8eb-d82d-4698-954b-d5bd247b0ae5\""]` | `["\"429214d9-bd92-48c0-a139-d4f09271554c\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["bd2f7cf1-351e-40a9-9c4e-d9c20c80922f"]` | `["e91f2d75-1f88-4aad-ad4e-9b8dcb99c51c"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["9591ced6-128b-4ea8-b714-0587f59dbb5a"]` | `["45c34afb-0a02-4eda-8923-6898ad256561"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798692888900` | `1798692888902` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"c4d44515-4cb3-4208-9f4b-001446d561c0"` | `"a924ebe2-8541-4a21-b475-cdf6a1805a98"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T04:54:48.9000289Z"` | `"2026-12-31T04:54:48.9027253Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"12bdd765-413a-454c-8d0f-e70e2af3fb60"` | `"f0b96ed7-5591-459f-b8c3-ced0e48e1b8b"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"d4e98323-2896-463e-a53d-8bf3982238e1\""]` | `["\"7de661a8-f4ef-40e6-9b2d-79729938dcd8\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["4529f4f1-f1c2-46f3-a68d-d4f8ca27dd38"]` | `["e8763237-1a08-4f5e-97b9-a8e0aac392a6"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["271ffd6c-40e8-4b6d-b052-70aec30e9641"]` | `["9a88b2cd-3f23-4061-b121-aca1d60ca1e0"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798692888905` | `1798692888907` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"51bbf566-0c04-4a29-8c76-f3076a9b81c6"` | `"801ffd23-e655-4822-99b6-85eccfef0d5e"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T04:54:48.9053304Z"` | `"2026-12-31T04:54:48.9076159Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"a40b0d8b-c2f0-4e59-b122-8ca0aa2b8a67"` | `"ab4d2a4f-33da-450b-a693-07cbe63d12ce"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"1c1caea6-13f7-45a3-8496-e92e192d74ef\""]` | `["\"2e5adb1a-6227-498c-aa33-643e5fa3cd96\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["8a16a149-b99c-4c8c-9a11-2b20c0cb2ebd"]` | `["240dd1f2-9782-4d65-95a2-5832ea44bb1c"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.45"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["680d0742-2fda-41d6-8e1a-9c7646e30c67"]` | `["0fcb538b-343b-4c75-ad87-c9794c4e60fc"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798692888910` | `1798692888912` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"dfddabb1-dc97-4a6d-bec6-0e972f0b83ca"` | `"bc06fa2c-3a97-40bd-82b1-60a992cd6b2c"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T04:54:48.9101622Z"` | `"2026-12-31T04:54:48.9125412Z"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"e324cad7-cea2-4773-a511-cdc74b0a5514"` | `"4614624c-8c81-4390-b3e0-e4b09e33e347"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"8ff8b981-7678-4d04-b055-cd1f2c3438e1\""]` | `["\"2a7b5111-3188-4a7b-ad32-6816d63cdb92\""]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["a3c1bf00-48e3-4e9a-a29e-51501241fcce"]` | `["4dc76424-5dab-46a1-9f8c-52f40d26952f"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["902bb653-3863-49be-a24f-05e46a1f1bc7"]` | `["9c714e7f-ac61-4add-96e1-1fd65d74e3de"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798692888915` | `1798692888917` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"89e3773c-fc29-4b1d-a8e0-d4bc7fa62cd0"` | `"decbd128-8a26-4a2e-a864-2569daf4c18e"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T04:54:48.9150818Z"` | `"2026-12-31T04:54:48.9177272Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"cc31be72-555f-4b63-af73-f48af7ba5571"` | `"143e83d8-60a6-4ad5-9209-fe131796cbef"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"ff2507e5-614d-4325-8c97-99c59ecede6e\""]` | `["\"8a3c9730-f577-482a-920f-50acec867f7f\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["84a0f590-7352-4b70-af89-912a69467276"]` | `["948bb226-7c19-413c-9ba0-9bb2c98fa237"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["d246ef31-1ef3-4872-b7ac-c03c6df5eafb"]` | `["11baa1f3-54ae-4e3f-95ff-3f82f7572d36"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798692888920` | `1798692888923` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"ed263e12-7647-4a38-94fa-41ae19d96230"` | `"c38f3436-b0e3-406a-a0d5-31afc7f0f5b8"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T04:54:48.9207993Z"` | `"2026-12-31T04:54:48.9230531Z"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"1f2da4fc-96f3-4df5-af8a-426d7b14f701"` | `"abbd2ea3-fbe5-4e0a-9c78-a9a0de084622"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"c688116b-ead1-4269-858d-e69a52cd1b28\""]` | `["\"cb757568-0b19-4ab8-b509-b42b1c6bcecc\""]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["ad05611c-5178-4ff8-aaa6-847dba15f6d0"]` | `["39de7746-8667-45f4-9742-a92a391219e6"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.45"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["b8e4ad7a-fdc9-4c3a-87cf-7fab12f4d7a1"]` | `["5d349ca0-9aee-4eaf-9018-99354641089c"]` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798692888925` | `1798692888928` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"90a158b5-514c-4797-871f-19b8dce86b3b"` | `"70dedc61-102d-4436-bd55-1c1e44e97754"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T04:54:48.9255984Z"` | `"2026-12-31T04:54:48.9281497Z"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"6d31185f-4c19-4306-9750-89a08eaa1848"` | `"d8daf0a5-a2b3-44f1-b678-269c8c3137b8"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"984b1bf2-44ce-491d-b74f-605856a3a49a\""]` | `["\"a160c301-884b-4956-ac42-f9809b8e0c02\""]` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["0ecf6ccc-e838-42e3-837b-7d062e19b4fc"]` | `["70f93c76-f31c-476c-80cf-76ba84f37d24"]` |

_18 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `GET /api/v1/products/prod_tail` | 100/100 | 2.54 → 2.54 | 2.83 → 2.80 | -0.02 | 4795.0 | 0.61730 | no |

## Classified Noise Fields

- `$.meta.epoch_ms` — unix timestamp pattern (regex/keyword, confidence 0.95, samples=100, distinct=100)
- `$.meta.request_id` — volatile key name (regex/keyword, confidence 0.95, samples=100, distinct=100)
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=100, distinct=100)
- `$.meta.trace_id` — volatile key name (regex/keyword, confidence 0.95, samples=100, distinct=100)

Dynamic headers: `date`, `etag`, `x-request-id`, `x-runtime`, `x-trace-id`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
