# WireTwin Semantic Regression Report

- **Session**: `orders` (sess_34da5170a140876c)
- **Target A (baseline)**: `http://127.0.0.1:19114`
- **Target B (candidate)**: `http://127.0.0.1:19115`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T13:33:01Z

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
| Noise-classified differences masked | 105 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798637580876` | `1798637580880` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"0719dda2-a233-4354-a366-f5e53e414d72"` | `"bd8bea2c-4cd1-4443-9a87-cb6d73e81611"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:33:00.8766464Z"` | `"2026-12-30T13:33:00.880336Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"93b28a7f-cd43-4d6d-a2c3-5b86e93b379b"` | `"589fb45a-b073-46e8-901b-79e80f827320"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"163a40a9-0a95-4830-b467-0ab728b393bf\""]` | `["\"e88edc10-87ad-46c7-a86d-a49cb1865c3f\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["5de9acc0-6bed-46e3-920c-e32f88e9162a"]` | `["086e939d-fb6a-4c59-9302-114ad628e93f"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["a5ea038e-9822-4e28-a850-42345833f513"]` | `["242f3319-0306-4068-83c7-45637ee54a1c"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798637580882` | `1798637580885` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"d16af1b9-ae98-40d7-bd15-a6644d631b2c"` | `"3da42680-ccfc-4164-9d6b-1d3ddad89289"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:33:00.8829019Z"` | `"2026-12-30T13:33:00.8855827Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"59ffc265-6579-43b2-a946-d6e5c4dc6516"` | `"03f61c67-a96b-4cb6-8d98-08e3d46bef51"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"b3ddc004-41b7-4a83-8a5b-db39d16e0e71\""]` | `["\"f2f4bb65-e6f2-4196-a354-f6334274fe3e\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["19142de5-15df-4d05-af79-7b3b1d6ca8ac"]` | `["dc55b3ea-b2ef-4c87-93ad-1b588bb5a0c6"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["81e50800-af73-4d52-8552-6ad3bf583ce5"]` | `["e1a38221-b89c-4c81-ad72-a7a7fd97de15"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798637580888` | `1798637580890` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"c3fe5712-1c53-4918-bb06-04c973fd11a6"` | `"e2c2e057-918c-4643-b642-1b6b3da56379"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:33:00.8880182Z"` | `"2026-12-30T13:33:00.8902902Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"59fc5626-1374-4bdd-a936-35f816da57e7"` | `"ee4c79d1-70ee-417a-8f4e-48846ce6cf02"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"ab3c18ea-3c77-4e86-97c6-4571b9264fe9\""]` | `["\"b06a76d0-8800-4ce8-af95-cb1e7426fe2a\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["be4c9a7d-81ec-467a-9cec-5b610e6735ea"]` | `["050b75ed-abbc-4a8b-814c-dc2e352de1b7"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["19e3b94f-5f87-4e09-9ce3-2d4babe38322"]` | `["603231e1-775a-4655-a000-de291559716b"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798637580892` | `1798637580895` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"53911552-c23e-4b47-9c04-c5e1ad97dd98"` | `"646e0952-e5ac-4a24-90f3-7f1240e78e5f"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:33:00.8929508Z"` | `"2026-12-30T13:33:00.8954506Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"5a5de6d1-b58b-473e-b559-328e0c058470"` | `"caf1b699-c201-4098-9f00-4cff1fdca1ca"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"1c68f5ed-4bba-4809-aa48-186462747094\""]` | `["\"a067b4d0-e4e0-4662-93a3-ee5602c12d04\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["191b6556-30a2-48c2-a9ac-2616a1341bce"]` | `["4e35f970-7abc-4f3c-b077-a38e2c42839f"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.35"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["5214a8c0-d1f7-45f0-8f9a-c8ed6900122e"]` | `["d8ecc0a7-1f38-41fa-9c3f-817686aeba13"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.created_at` | `"2026-12-30T13:33:00.895979Z"` | `"2026-12-30T13:33:00.8970136Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.epoch_ms` | `1798637580895` | `1798637580897` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.request_id` | `"bb877a09-a4bf-4a5e-8bee-bcfc41ddfc80"` | `"a9aa8a2c-b077-431d-a6dc-0b911421bf98"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-30T13:33:00.895979Z"` | `"2026-12-30T13:33:00.8970136Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.trace_id` | `"e2e53c03-514d-4309-80ae-e8b808abb5cb"` | `"848cfb15-f713-4a87-a4ce-2848bb3e29b6"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.updated_at` | `"2026-12-30T13:33:00.895979Z"` | `"2026-12-30T13:33:00.8970136Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:Etag` | `["\"3d4e4ad2-f13a-410a-b4d9-40380457808f\""]` | `["\"aedecdb2-3600-43bb-bfac-9282eb97584b\""]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Request-Id` | `["97334c3f-a3ed-44d7-9306-751d6898825a"]` | `["e1372bf4-0e88-4152-804a-4b314901f957"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Trace-Id` | `["25a5a472-9d1e-40a5-931f-a61019c09fed"]` | `["06b7e93a-0668-4ac3-91d2-8cabdf79b305"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.created_at` | `"2026-12-30T13:33:00.895979Z"` | `"2026-12-30T13:33:00.8970136Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.request_id` | `"bee17c40-7b40-4c7c-8580-ff14501345b1"` | `"03d1915e-7db5-41b9-9478-5323c2a077c6"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.trace_id` | `"f0003c6e-2d0c-4e97-87c0-9a6c068fe6fa"` | `"a879a871-4ed2-4e7f-8e12-73da193b220a"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.updated_at` | `"2026-12-30T13:33:00.895979Z"` | `"2026-12-30T13:33:00.8970136Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:Etag` | `["\"128ce04b-b069-4c38-98ae-85dc2bac222d\""]` | `["\"5389931e-8506-4c1f-b2c9-fef401f53f9b\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Request-Id` | `["d203c66d-ad21-4d4a-b199-df8c1a75c131"]` | `["8085e596-eae4-4b7e-95c6-dee8715539fe"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Trace-Id` | `["f62c720e-6638-4f48-b9c4-9b13a3355e7d"]` | `["8bfb766c-88c7-477d-b8c0-f786fb099694"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.created_at` | `"2026-12-30T13:33:00.895979Z"` | `"2026-12-30T13:33:00.8970136Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.request_id` | `"21dbfe54-f361-43c2-837a-5c479b880f45"` | `"531544a4-3020-4bea-989d-75fae077cf86"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.trace_id` | `"ea96e7c7-15d8-460e-82cd-76c110841d9f"` | `"b1b7c440-088e-4547-be65-bf9e1ba7907c"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:Etag` | `["\"25bd732f-c51e-4c55-9bf4-f280e967a45f\""]` | `["\"c4b11984-c219-4262-afe8-4b266e2169ae\""]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Request-Id` | `["ae1140cd-f927-4e62-932d-bc93701284a0"]` | `["c950e369-13ca-49d9-afe7-eb39ae2811b9"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Trace-Id` | `["1bdf29da-9e4d-4a75-a675-9c33ab09bf7f"]` | `["1f05ae93-dd7f-4753-b361-c51a26b0be41"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.request_id` | `"2c73bcd5-4d41-4fd1-8a98-d58ae78e839b"` | `"4318fd52-c3e4-443d-93cf-645883c3b29c"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.trace_id` | `"9d41e930-7371-478c-a575-61305f00f096"` | `"c459a2f5-9575-4404-a90b-daf01a61ea48"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:Etag` | `["\"7aba489c-5ce2-4c19-b0c1-745c136922a8\""]` | `["\"db079f66-1052-4710-83a4-c6c8d949931a\""]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:X-Request-Id` | `["47a4dbf2-e73b-4188-9520-e9e9b1d63494"]` | `["b4cb27da-a311-40b5-baa0-a58a2359c091"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:X-Trace-Id` | `["660fdec3-f861-4fcd-8cac-b74611b7dca7"]` | `["1ed5528e-e1ba-4488-884e-4ad6acfdde0d"]` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `$.meta.request_id` | `"67a37da9-5544-43ab-8ea7-448affdb4ed1"` | `"77f9ad88-c177-4002-a694-3d0a3bc283c1"` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `$.meta.trace_id` | `"e5a72830-527c-41f3-8d74-d74c0676748a"` | `"d20fbb30-fc9f-4105-bac6-2b54ffdff295"` |
| `[NOISE MASKED]` | #9 `GET /api/v1/orders/ord_1002` | `header:Etag` | `["\"fc5f599a-ecdc-49c3-9ae2-ec2017cd7811\""]` | `["\"96ada824-32c0-4e21-a0a9-147a0f71841e\""]` |

_45 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | concrete | `GET /api/v1/orders/ord_1001` | 10/10 | 0.00 → 0.00 | 0.53 → 0.52 | -0.01 | 44.0 | 0.60824 | no |
| latency | concrete | `GET /api/v1/orders/ord_1002` | 10/10 | 0.00 → 0.00 | 0.52 → 0.28 | -0.24 | 44.0 | 0.50363 | no |
| latency | concrete | `POST /api/v1/orders/ord_1001/pay` | 10/10 | 0.00 → 0.00 | 0.53 → 0.57 | +0.05 | 50.0 | 1.00000 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/cancel` | 10/10 | 0.00 → 0.00 | 0.28 → 0.54 | +0.25 | 38.5 | 0.23427 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/pay` | 10/10 | 0.00 → 0.00 | 0.52 → 0.52 | +0.00 | 46.0 | 0.72805 | no |
| latency | template | `GET /api/v1/orders` | 10/10 | 0.51 → 0.51 | 0.83 → 0.52 | -0.32 | 45.0 | 0.73159 | no |
| latency | template | `GET /api/v1/orders/{id_1}` | 20/20 | 0.00 → 0.00 | 0.52 → 0.51 | -0.01 | 198.5 | 0.97049 | no |
| latency | template | `GET /api/v1/products/prod_tail` | 40/40 | 2.53 → 2.54 | 2.76 → 3.00 | +0.23 | 696.0 | 0.31928 | no |
| latency | template | `POST /api/v1/orders` | 50/50 | 0.00 → 0.00 | 0.52 → 0.53 | +0.01 | 945.0 | 0.01124 | no |
| latency | template | `POST /api/v1/orders/{id_1}/cancel` | 10/10 | 0.00 → 0.00 | 0.28 → 0.54 | +0.25 | 38.5 | 0.23427 | no |
| latency | template | `POST /api/v1/orders/{id_1}/pay` | 20/20 | 0.00 → 0.00 | 0.52 → 0.52 | +0.01 | 193.0 | 0.80998 | no |

## Classified Noise Fields

- `$.cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=46)
- `$.items[*].cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=46)
- `$.items[*].meta.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=46)
- `$.items[*].paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=46)
- `$.meta.epoch_ms` — unix timestamp pattern (regex/keyword, confidence 0.95, samples=150, distinct=97)
- `$.meta.request_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=135)
- `$.meta.trace_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.next_cursor` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=1)
- `$.paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=66)

Dynamic headers: `date`, `etag`, `x-request-id`, `x-runtime`, `x-trace-id`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
