# WireTwin Semantic Regression Report

- **Session**: `orders` (sess_7b1362b9d2af0842)
- **Target A (baseline)**: `http://127.0.0.1:19114`
- **Target B (candidate)**: `http://127.0.0.1:19115`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-31T04:54:50Z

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
| Noise-classified differences masked | 130 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798692889727` | `1798692889730` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"1b07e81d-4267-4dda-a014-2a312ed0be4f"` | `"ab3d163b-ce1d-41f5-80d6-bfe711980a32"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T04:54:49.727163Z"` | `"2026-12-31T04:54:49.7302318Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"0a16e7fc-29b9-4370-ad0c-9b77047509e3"` | `"e6547fcb-d478-4790-8eb5-0874a59e35d0"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"5fb98b63-0505-4016-85da-0cb331b4bd06\""]` | `["\"0b218d5a-d30f-4c7b-b17f-ed7b0f4a39ab\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["cb8d873c-6f8c-43fc-afc4-09a10604d17b"]` | `["10064134-527d-4180-82ba-ae1cf4d8cd18"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["c19d6fef-049f-4c90-8a4f-23e60e79cf04"]` | `["2a25e491-ecb8-4b88-a1a5-e9ce15a84183"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798692889732` | `1798692889735` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"1a9b7f14-9f5f-4513-b0ef-6d09d8ae76fb"` | `"9e6220f2-fe97-447e-99aa-e2df9e7fe866"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T04:54:49.7328578Z"` | `"2026-12-31T04:54:49.7353918Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"89d3b639-4bb7-4556-aced-e6398e839d69"` | `"5abb2212-7a1d-4401-9415-5ee0a5670100"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"f8dc9567-797b-4bb6-921a-a53dad0a7552\""]` | `["\"512a232f-42c3-4fac-a642-8d38faaef7e5\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["902a9077-3ff5-49bb-bb81-4329721d7871"]` | `["8ef62511-c778-4e8e-a9f8-1fc45a004c6f"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["0db07b1c-696f-4539-bdad-9ea51ce6316e"]` | `["5f4680f4-fb81-400b-a857-1ef2f6cf789f"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798692889738` | `1798692889741` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"f133bd30-31ae-4390-b119-081e9381068a"` | `"b62ade5c-9402-47b7-8d68-271c895be4dd"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T04:54:49.7384793Z"` | `"2026-12-31T04:54:49.7411198Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"0f25b79d-02e6-442b-9890-040a1445b75d"` | `"8dd575ed-dd0b-44f3-adff-5f4f8a8c1a31"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"6bc4b7f2-99a4-408f-b332-f83d17e4152a\""]` | `["\"259054c3-d4c0-4d99-9bc1-38ab6f1a4b59\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["7287e16c-e874-470c-8d49-0f2145b3c7bc"]` | `["56d79a5d-b79f-4035-8f58-926fba1b9452"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.35"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["91568d3d-4642-4198-ad62-7975bc64d833"]` | `["c1abf371-6f98-4ee0-8aa9-5123cd297cb4"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798692889743` | `1798692889746` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"bd5f6c77-42b5-468e-bf14-f279e61bc1ef"` | `"466ad86d-05a2-4714-8a0a-e0514aa478a3"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T04:54:49.7437021Z"` | `"2026-12-31T04:54:49.7462175Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"7a451315-304e-444a-8ecc-2dae27200c31"` | `"5e25e562-13bc-4986-b946-0e8f75153ce4"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"3d875b7f-d4a5-4765-9dcd-d0bab9b2216d\""]` | `["\"e62d8d7a-ea56-450b-955e-d882c48edd3a\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["98530284-cd08-477b-97ce-bf81b9f15615"]` | `["ba570552-7d4e-4bf0-9afd-bb0a00701f55"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.45"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["35ff6086-1033-4ab9-b486-305959fe377d"]` | `["6de7d6d2-dc00-4b85-8c64-a79e87920e5b"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.created_at` | `"2026-12-31T04:54:49.7467234Z"` | `"2026-12-31T04:54:49.7483049Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.epoch_ms` | `1798692889746` | `1798692889748` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.request_id` | `"1fe70168-4c42-41e6-ac47-fe8988c0c22e"` | `"abd66598-bf7d-44c1-802c-2cb33d9398ea"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-31T04:54:49.7467234Z"` | `"2026-12-31T04:54:49.7483049Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.trace_id` | `"32ae5178-1fbf-4f84-912f-27ac2343a713"` | `"b80b0350-e391-4403-8e0e-42b01bd63a20"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.updated_at` | `"2026-12-31T04:54:49.7467234Z"` | `"2026-12-31T04:54:49.7483049Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:Etag` | `["\"9889096b-f0f4-4121-a182-5ef8850d6737\""]` | `["\"a53460e9-e07d-4fe7-94f4-9dba935f2db9\""]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Request-Id` | `["2e32239c-e097-41d9-b1e3-7f1e98d047dd"]` | `["156aa831-b000-4fad-a3bb-ec13d2bc6e87"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Runtime` | `["0.35"]` | `["0.25"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Trace-Id` | `["d725de40-5635-45c1-b401-823d7df88a77"]` | `["76c5380d-ece4-49a9-9c38-f8dc4381d1ee"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.created_at` | `"2026-12-31T04:54:49.7467234Z"` | `"2026-12-31T04:54:49.7483049Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.epoch_ms` | `1798692889748` | `1798692889749` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.request_id` | `"7d170067-8729-43ec-8454-823f2ac17cc5"` | `"1cf02357-82fa-47f6-b01d-4f15918cf2eb"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.timestamp` | `"2026-12-31T04:54:49.748831Z"` | `"2026-12-31T04:54:49.7493481Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.trace_id` | `"1991f7ff-04bd-47b1-a02c-6dc04b6e3876"` | `"91e5ad67-0d39-448b-96e6-37babeb8e1ab"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.updated_at` | `"2026-12-31T04:54:49.7467234Z"` | `"2026-12-31T04:54:49.7483049Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:Etag` | `["\"730e969c-f922-4e28-b647-637b32b534c3\""]` | `["\"fb8937b3-e8f4-4022-8c90-8dc33afb49e2\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Request-Id` | `["c7524ef0-c8e8-4894-b0f0-6fe7a579a4a2"]` | `["f96eb1ae-8382-4123-be1b-a7b52d063b3d"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Runtime` | `["0.35"]` | `["0.25"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Trace-Id` | `["6e0f5c6d-0b0c-438c-898b-5242745f6afd"]` | `["27b2d86a-0d46-4564-8184-6ff3bd5f98ee"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.created_at` | `"2026-12-31T04:54:49.7467234Z"` | `"2026-12-31T04:54:49.7483049Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.request_id` | `"8682012f-f340-4b0b-969b-902bcaa17d99"` | `"1f26f360-5cab-45c3-8ab1-86bc8d02a48f"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.timestamp` | `"2026-12-31T04:54:49.7493481Z"` | `"2026-12-31T04:54:49.7498643Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.trace_id` | `"267747a6-7654-4ac1-a827-4c7572a4f435"` | `"239ba6c2-aac2-4a1e-83c2-66305e412894"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.paid_at` | `"2026-12-31T04:54:49.7493481Z"` | `"2026-12-31T04:54:49.7498643Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.updated_at` | `"2026-12-31T04:54:49.7493481Z"` | `"2026-12-31T04:54:49.7498643Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:Etag` | `["\"28b5bbdf-a942-4c96-82b1-917e2e99d1f6\""]` | `["\"4e05cf00-3e82-470a-983a-f1b2ecf68709\""]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Request-Id` | `["50640ebe-b006-4edc-b0cc-06952e77c338"]` | `["ac6740fc-188e-44ec-b6cc-0d0313b1767b"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Runtime` | `["0.25"]` | `["0.45"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Trace-Id` | `["9db00570-74d7-4831-a691-88bb1f1cc198"]` | `["87aabef2-9fb4-40a9-bf4b-982f722836bb"]` |

_70 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | concrete | `GET /api/v1/orders/ord_1001` | 10/10 | 0.00 → 0.00 | 0.53 → 0.53 | +0.01 | 41.0 | 0.42826 | no |
| latency | concrete | `GET /api/v1/orders/ord_1002` | 10/10 | 0.26 → 0.00 | 0.53 → 0.28 | -0.25 | 29.5 | 0.06233 | no |
| latency | concrete | `POST /api/v1/orders/ord_1001/pay` | 10/10 | 0.52 → 0.00 | 0.54 → 0.53 | -0.01 | 27.0 | 0.07456 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/cancel` | 10/10 | 0.00 → 0.00 | 0.52 → 0.28 | -0.24 | 33.0 | 0.10116 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/pay` | 10/10 | 0.00 → 0.00 | 0.52 → 0.51 | -0.01 | 48.0 | 0.88154 | no |
| latency | template | `GET /api/v1/orders` | 10/10 | 0.51 → 0.00 | 0.54 → 0.51 | -0.03 | 17.0 | 0.00997 | no |
| latency | template | `GET /api/v1/orders/{id_1}` | 20/20 | 0.00 → 0.00 | 0.53 → 0.52 | -0.01 | 141.5 | 0.05296 | no |
| latency | template | `GET /api/v1/products/prod_tail` | 40/40 | 2.54 → 2.54 | 2.88 → 2.93 | +0.05 | 759.0 | 0.69675 | no |
| latency | template | `POST /api/v1/orders` | 50/50 | 0.00 → 0.00 | 0.53 → 0.53 | -0.01 | 1153.0 | 0.38836 | no |
| latency | template | `POST /api/v1/orders/{id_1}/cancel` | 10/10 | 0.00 → 0.00 | 0.52 → 0.28 | -0.24 | 33.0 | 0.10116 | no |
| latency | template | `POST /api/v1/orders/{id_1}/pay` | 20/20 | 0.26 → 0.00 | 0.53 → 0.52 | -0.01 | 149.0 | 0.12294 | no |

## Classified Noise Fields

- `$.cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=43)
- `$.items[*].cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=43)
- `$.items[*].meta.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=43)
- `$.items[*].paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=43)
- `$.meta.epoch_ms` — unix timestamp pattern (regex/keyword, confidence 0.95, samples=150, distinct=93)
- `$.meta.request_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=128)
- `$.meta.trace_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.next_cursor` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=1)
- `$.paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=62)

Dynamic headers: `date`, `etag`, `x-request-id`, `x-runtime`, `x-trace-id`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
