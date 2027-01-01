# WireTwin Semantic Regression Report

- **Session**: `orders` (sess_6c2cd6aa9e1fed1e)
- **Target A (baseline)**: `http://127.0.0.1:19114`
- **Target B (candidate)**: `http://127.0.0.1:19115`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2027-01-01T04:19:30Z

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
| Noise-classified differences masked | 110 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798777169874` | `1798777169878` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"0499c244-2a25-49c9-9e36-523cb375a33c"` | `"8e99e410-80a5-4767-816c-9cefbd209e79"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2027-01-01T04:19:29.8749394Z"` | `"2027-01-01T04:19:29.8787152Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"8fb8fb26-2230-4aef-9665-b4c11c998f81"` | `"447ce763-037f-410f-9a0b-670236d4f9ce"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"fb72a09a-c9f2-4ad1-9afc-a082045c26e0\""]` | `["\"fd9bc7d9-16b0-4b21-8e3d-9a0273a63b28\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["f881daf9-a839-4270-9910-fcaaef0d60b3"]` | `["791415da-94d2-4f38-b125-c66ea244bda0"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["44bc8a21-7bb1-42a6-8a40-e28a42e0b13e"]` | `["1bd61502-d7f8-4c3e-b4cf-4d86205f787d"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798777169881` | `1798777169884` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"bcc267de-3b7c-4766-860c-18558a8364f9"` | `"7171bb6a-c759-4c69-baf2-5bef711a8011"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2027-01-01T04:19:29.8818633Z"` | `"2027-01-01T04:19:29.8844262Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"e9c96671-4fbd-424e-a4fa-ca7d8378aec2"` | `"f620dfc7-38b2-4f9b-b06a-33d62d57632d"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"a424ca95-abaa-4dd5-80ce-ad3e41ffca70\""]` | `["\"b5ff9301-4010-430d-a338-767ff84d7b38\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["352c2e60-2e00-46f8-8499-0911150f0ded"]` | `["39eb4666-a0ff-477e-abaf-e1d2d5743260"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.35"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["54b6866e-b88b-4c1c-b2ad-2c63b3864422"]` | `["0c996f2d-fc64-488a-bf25-cfea6ecdf3f8"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798777169886` | `1798777169889` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"ce33c9b2-c009-4b11-ac68-8f7d50942f01"` | `"464dc2b1-283e-4aa8-87c4-e46b0da68f5b"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2027-01-01T04:19:29.8869923Z"` | `"2027-01-01T04:19:29.8895424Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"277d7567-fe89-427f-9d82-eb95ccf101b2"` | `"2fef4db9-d82a-4d17-bb5e-35947bcb991a"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"c050f5c0-2a9f-4218-aaf1-b50e2da95621\""]` | `["\"80ebb3d7-f259-4491-9c7c-60b814b0c5f1\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["8ac6be04-eba4-4d20-abe2-8b4c834e695b"]` | `["f517dff0-0c61-4fdd-8bc7-d6dcef03b961"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.15"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["85f9c3c6-943b-47e4-8316-e0bceb14fb88"]` | `["388be5c7-9e5b-4254-b875-2c102f4e4178"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798777169892` | `1798777169894` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"83ed9845-d74b-478e-9a1d-0cd7c2528e51"` | `"c60713cd-95f3-40a3-8444-b49dea165afc"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2027-01-01T04:19:29.8921196Z"` | `"2027-01-01T04:19:29.8947456Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"d2d4241a-20ab-4fac-91fa-518d4cd4807b"` | `"5f4cc1e6-6638-4701-b732-46e7f1bb3149"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"f33be1cb-90d2-4142-9ffd-c1abe18eb4de\""]` | `["\"c4b4b391-adda-4d65-ae41-b347db5c48c2\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["ebb6b285-9850-4db5-8b97-36430aa6125d"]` | `["7620092c-ff9f-46d0-b69e-fb668f550a58"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["1a91e867-b68b-4fe5-9d8b-0f726cea3f1f"]` | `["4211e284-8e81-4bb0-8e2e-5a3ebc1aad23"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.created_at` | `"2027-01-01T04:19:29.8947456Z"` | `"2027-01-01T04:19:29.8958031Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.request_id` | `"f72b3bf9-ed2a-45dc-9670-a547c037d506"` | `"2101fcf8-9f56-417a-94a6-d59d302baf6a"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.timestamp` | `"2027-01-01T04:19:29.8952875Z"` | `"2027-01-01T04:19:29.8958031Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.trace_id` | `"fa9b0e2a-fe06-42c0-9118-b0110b1eadda"` | `"1288c7ee-1d72-45d7-a493-8cb200c53a11"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.updated_at` | `"2027-01-01T04:19:29.8947456Z"` | `"2027-01-01T04:19:29.8958031Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:Etag` | `["\"c3e5164b-c666-464d-a36b-1207bf2f2669\""]` | `["\"7e912837-b459-4767-9d35-4285fdf3a85b\""]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Request-Id` | `["2af3a8d0-2e5e-4297-9a5f-e087df2b0de2"]` | `["d65ee2c4-121e-4930-af90-ec0915672385"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Trace-Id` | `["ee377bc4-ba68-4951-ba4c-af512fb0f0d0"]` | `["c2223a1d-0727-4772-ad82-51a5f6c28801"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.created_at` | `"2027-01-01T04:19:29.8947456Z"` | `"2027-01-01T04:19:29.8958031Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.request_id` | `"97cd05b7-46d1-4f22-a36e-72580c320bb7"` | `"4848da65-2091-4829-8532-a79eb11ca4e2"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.trace_id` | `"7b1e202f-d039-488f-99d9-86234deb1b8e"` | `"67c45449-a2a9-4ade-ad1a-02925b3091c2"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.updated_at` | `"2027-01-01T04:19:29.8947456Z"` | `"2027-01-01T04:19:29.8958031Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:Etag` | `["\"eea867e8-8d8e-4a42-88f7-decedced6a1c\""]` | `["\"c9ae7839-1e4d-496f-b5cf-e4e5ef6a176e\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Request-Id` | `["05b90865-14d0-45e3-8acd-87183a960f79"]` | `["e02625dc-09e1-4cd7-bf7f-de40a5d0cbb4"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Trace-Id` | `["5f5ea954-5bdc-498c-9a50-fd8317132652"]` | `["50868790-d80b-415b-869e-800bcea1deda"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.created_at` | `"2027-01-01T04:19:29.8947456Z"` | `"2027-01-01T04:19:29.8958031Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.request_id` | `"7d4fa866-d07c-45d8-aaeb-009142a5c807"` | `"a8fcfd64-4a00-4a89-9789-d91f552f6dfe"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.trace_id` | `"19580e54-d8d1-4fba-98e2-0f84da6c2874"` | `"c615a1f8-8089-4c8c-8af1-1d1ed171d083"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:Etag` | `["\"30aef913-d71d-4488-852b-b72556010113\""]` | `["\"151260e3-6c51-4dd9-b081-eb2bfcae1d8d\""]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Request-Id` | `["b4fb1080-2472-4de5-9f57-6e109c2a1898"]` | `["b6f1a405-0385-43c0-8363-81363334696a"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Trace-Id` | `["59e057f5-472a-4b5a-baab-2b81b5e5c3c0"]` | `["5f3d088c-4eeb-405a-88e1-9ef3d258b543"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.request_id` | `"1f5c36cc-adba-401f-88bc-7ebf532a804e"` | `"ca2cbb4b-bfe7-479c-a379-7182de8552c8"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.trace_id` | `"09110624-2156-492b-800b-83aa96e6b26e"` | `"4fe6ac15-80ea-4f1a-a421-b690834ba28c"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:Etag` | `["\"20cc5b1b-425b-4551-a3a3-f1df7e663730\""]` | `["\"57991139-8e1f-4eed-8c89-4912a75e61e1\""]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:X-Request-Id` | `["a371335f-1b1a-4a59-aff8-43c3720fa1b6"]` | `["9aab3df2-115c-4771-96ae-c9a90fe0a084"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:X-Trace-Id` | `["196778e9-419a-4f84-ad01-4dbc922f5ae6"]` | `["138976b1-11b0-4573-a7c3-1f059a27ff43"]` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `$.meta.request_id` | `"d02cbd3b-9dc2-44f8-ab3e-2f4a7e2d75c3"` | `"22eaf458-7136-44dd-a047-0af814c52229"` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `$.meta.trace_id` | `"69334f65-89dd-4a5c-a385-62cb13d99044"` | `"9971cf62-1e92-4c74-8a1d-78744273fc3f"` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `header:Etag` | `["\"c51b680c-0886-4913-8d7f-15f6cf7485ce\""]` | `["\"8639f6c6-e102-4ace-a7c2-8bf59060e44a\""]` |

_50 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | concrete | `GET /api/v1/orders/ord_1001` | 10/10 | 0.51 → 0.00 | 0.53 → 0.52 | -0.01 | 31.0 | 0.11446 | no |
| latency | concrete | `GET /api/v1/orders/ord_1002` | 10/10 | 0.00 → 0.00 | 0.52 → 0.53 | +0.02 | 39.0 | 0.32779 | no |
| latency | concrete | `POST /api/v1/orders/ord_1001/pay` | 10/10 | 0.51 → 0.00 | 0.52 → 0.30 | -0.22 | 28.0 | 0.05652 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/cancel` | 10/10 | 0.00 → 0.51 | 0.28 → 0.63 | +0.35 | 23.0 | 0.01875 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/pay` | 10/10 | 0.00 → 0.00 | 0.00 → 0.52 | +0.52 | 35.0 | 0.07787 | no |
| latency | template | `GET /api/v1/orders` | 10/10 | 0.51 → 0.26 | 0.80 → 0.52 | -0.28 | 40.5 | 0.48212 | no |
| latency | template | `GET /api/v1/orders/{id_1}` | 20/20 | 0.00 → 0.00 | 0.52 → 0.53 | +0.01 | 182.0 | 0.57840 | no |
| latency | template | `GET /api/v1/products/prod_tail` | 40/40 | 2.55 → 2.54 | 3.08 → 2.66 | -0.42 | 685.0 | 0.27055 | no |
| latency | template | `POST /api/v1/orders` | 50/50 | 0.00 → 0.00 | 0.54 → 0.52 | -0.02 | 1151.0 | 0.41217 | no |
| latency | template | `POST /api/v1/orders/{id_1}/cancel` | 10/10 | 0.00 → 0.51 | 0.28 → 0.63 | +0.35 | 23.0 | 0.01875 | no |
| latency | template | `POST /api/v1/orders/{id_1}/pay` | 20/20 | 0.00 → 0.00 | 0.52 → 0.53 | +0.01 | 185.0 | 0.60602 | no |

## Classified Noise Fields

- `$.cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=46)
- `$.items[*].cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=46)
- `$.items[*].meta.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=46)
- `$.items[*].paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=46)
- `$.meta.epoch_ms` — unix timestamp pattern (regex/keyword, confidence 0.95, samples=150, distinct=99)
- `$.meta.request_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=136)
- `$.meta.trace_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.next_cursor` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=1)
- `$.paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=64)

Dynamic headers: `date`, `etag`, `x-request-id`, `x-runtime`, `x-trace-id`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
