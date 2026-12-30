# WireTwin Semantic Regression Report

- **Session**: `orders` (sess_4e7f35f7ac53dc75)
- **Target A (baseline)**: `http://127.0.0.1:19114`
- **Target B (candidate)**: `http://127.0.0.1:19115`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T12:55:32Z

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
| Noise-classified differences masked | 121 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635332603` | `1798635332606` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"17b6550d-5080-4500-bb65-d98b287a9b67"` | `"b139dc82-ae5c-4754-be19-0934547aa065"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T12:55:32.6030111Z"` | `"2026-12-30T12:55:32.6067568Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"abe4b1fe-0512-4dce-a5e9-47a70063d7a7"` | `"98d1150a-eba0-4623-b6f2-c14005c0f83c"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"d73f96c3-b77c-4e3c-8e76-559afbd42615\""]` | `["\"c56fc373-bde4-41ff-ae7f-b81a6c37a982\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["e276ce89-df3b-4949-a4ea-9397eabe8df2"]` | `["e8f72288-8fd7-43c4-931c-e081181292d7"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.15"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["8799df90-a4ef-4f48-9a99-d06083d4eeed"]` | `["a67a6125-d655-47bb-9eea-4848100b78e6"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635332609` | `1798635332611` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"c3c92df1-a42c-4847-aad7-61a15ecc5df3"` | `"898b4279-7956-401f-95a6-8b43d2b7f5d9"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T12:55:32.6092966Z"` | `"2026-12-30T12:55:32.6118438Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"e1b83ba1-de9f-4f42-9761-3b118b2ad544"` | `"88e59ebd-5efe-4433-8e59-70673b304204"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"10a3d55b-8495-4ce7-b5e0-25163e721783\""]` | `["\"2e063d19-16fb-41d1-9075-1a755c7457cd\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["55c96547-2f63-46cd-850e-5ab5c54b3bb4"]` | `["7955545c-da14-4d05-a690-f7820c0c28a3"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["2add3217-9e90-4d12-9aa4-26cd1010a939"]` | `["e071e25e-f334-467e-a002-aa1de8dd29cc"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635332614` | `1798635332616` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"444593e2-cb9d-40af-85e5-f28a94436881"` | `"c4d7854c-dd23-4c10-915a-7beca3b548e3"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T12:55:32.6143207Z"` | `"2026-12-30T12:55:32.6168444Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"68f48af7-9294-472a-94fb-ff9ce5e3b99a"` | `"184c6fdc-5703-47df-ac37-49e486939d5b"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"e0c163c2-42ba-4eca-968e-2122da0cef8b\""]` | `["\"80f04a24-35a2-4f81-b363-7f04597c6cbd\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["ef7bf8f0-ebcc-4ef5-a85d-62d54b5c16d4"]` | `["353b17c7-43d3-430d-a1aa-8d77e4c94427"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.15"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["7eadd30d-db8f-4be2-b2ab-3b27cf7fbc9c"]` | `["6c8b6049-3ec2-4b11-b560-33c4cb53348a"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635332619` | `1798635332621` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"d0fc4320-7edf-41d2-896d-ec9947b4a252"` | `"a299fd8d-9b09-4641-9482-2eb260ce3f8a"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T12:55:32.6193595Z"` | `"2026-12-30T12:55:32.621909Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"b411329e-e905-462d-81e7-941cc16c80cd"` | `"6df3ceb6-374c-4ac4-8acd-722f9a605ef6"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"4f99e0b9-c9df-4fa6-8884-085d6626494f\""]` | `["\"8622ba7c-085b-4528-8f0d-ac22ecbad16f\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["2428a82c-44e2-4afb-92fa-7d55154c72fe"]` | `["18630081-0bfa-4f39-bf23-5a9903b00337"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.35"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["d822fb69-3a6c-44f9-99c2-c637545433c3"]` | `["81804fa1-0e75-4216-92ec-50a3b2218d13"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.created_at` | `"2026-12-30T12:55:32.6224128Z"` | `"2026-12-30T12:55:32.62293Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.request_id` | `"2db9eea7-5a3c-49fe-9a14-9531a7c872c7"` | `"a6539038-e75a-42ae-8a21-15d4bdf66857"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-30T12:55:32.6224128Z"` | `"2026-12-30T12:55:32.62293Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.trace_id` | `"57f53e4c-56eb-4af1-beee-7cf3853b0d05"` | `"b5b7f215-eccf-44c7-b6ce-d24c1ec44907"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.updated_at` | `"2026-12-30T12:55:32.6224128Z"` | `"2026-12-30T12:55:32.62293Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:Etag` | `["\"c5e0fcf4-c52a-457d-99fc-c532822bf548\""]` | `["\"fd1240a2-4346-48ec-ba7b-b9952e764eb1\""]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Request-Id` | `["5c550298-fce3-4dc9-816b-0738d025cd71"]` | `["60a8e330-ce9f-492d-aa9f-0afd2b03ca1c"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Trace-Id` | `["3f88640f-95ed-431d-a821-eaa9b0e66cad"]` | `["6b1cda88-d8ca-45d7-b09e-a51c1089235c"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.created_at` | `"2026-12-30T12:55:32.6224128Z"` | `"2026-12-30T12:55:32.62293Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.epoch_ms` | `1798635332623` | `1798635332624` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.request_id` | `"9bb525ac-0f33-4d3c-8bce-036399e61786"` | `"acee85c4-4a70-4420-aa0c-8e77e7a671a0"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.timestamp` | `"2026-12-30T12:55:32.6239634Z"` | `"2026-12-30T12:55:32.6244769Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.trace_id` | `"d7f1b7eb-4b49-4669-a246-1964ad41d12b"` | `"69002cef-d1a9-46b1-a283-ed2b533d8d5c"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.updated_at` | `"2026-12-30T12:55:32.6224128Z"` | `"2026-12-30T12:55:32.62293Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:Etag` | `["\"ee2c88eb-0045-43d7-a770-6cef59e7595b\""]` | `["\"c45a2fde-c8a2-471e-b109-23c75ae271a8\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Request-Id` | `["5a84c5cf-df84-482d-afc8-c02268d0dfbe"]` | `["6732108f-14ce-49c6-bdb4-50dd876e6577"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Runtime` | `["0.35"]` | `["0.25"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Trace-Id` | `["9221dc17-f288-41d8-a691-eee602726266"]` | `["90983527-eaa0-4fb4-9310-35e3daf09d92"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.created_at` | `"2026-12-30T12:55:32.6224128Z"` | `"2026-12-30T12:55:32.62293Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.request_id` | `"9cb211f3-612e-45d5-8af2-43d977ea7331"` | `"e3177651-ddc3-49c5-84a8-1d7db3662df3"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.trace_id` | `"d6a97b39-7c9d-4bef-b3b6-2df17bf1fa55"` | `"ef24b57a-a31c-4a85-b73c-3b9055f9b542"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:Etag` | `["\"2dd9282e-f819-4266-865e-3b0c6d516b57\""]` | `["\"7c58e7ff-c6b3-4de0-a336-10558d0e93c6\""]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Request-Id` | `["3001feae-47fa-4fe8-a296-75bf9521ea1e"]` | `["9ba7e3a5-9c4b-4cf4-8fff-377597eaaa29"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Trace-Id` | `["2a622142-25e9-4929-a17a-896ef55715b8"]` | `["6e1ebaad-e6f9-42f0-ae64-d7272139a7c8"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.request_id` | `"d7234008-b724-4847-ba0f-d89e1c34c8fa"` | `"d6845c92-ae36-42fb-8982-713c9bf416d7"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.trace_id` | `"b626f798-b1bc-4ea9-bbb6-ea7a38cf84e6"` | `"deae87b4-8439-40ef-90b6-01dc660757c5"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:Etag` | `["\"84b1d22a-b47a-47c0-9f6c-cbac1bc5a2eb\""]` | `["\"003ea624-f0fd-4963-a974-0f159c302e01\""]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:X-Request-Id` | `["a24f8122-3601-4432-bedc-df8832428655"]` | `["6ac30934-19df-4ae2-b26d-8cdb7b7c7ce6"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `header:X-Trace-Id` | `["7d2b6893-4e80-422d-b2ee-0c537fbaadd2"]` | `["3608ade2-348d-42e8-9c90-116f89b27060"]` |

_61 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | concrete | `GET /api/v1/orders/ord_1001` | 10/10 | 0.00 → 0.26 | 0.52 → 0.57 | +0.05 | 39.5 | 0.39354 | no |
| latency | concrete | `GET /api/v1/orders/ord_1002` | 10/10 | 0.00 → 0.00 | 0.30 → 0.29 | -0.01 | 49.5 | 1.00000 | no |
| latency | concrete | `POST /api/v1/orders/ord_1001/pay` | 10/10 | 0.00 → 0.00 | 0.52 → 0.52 | +0.00 | 42.0 | 0.48457 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/cancel` | 10/10 | 0.00 → 0.00 | 0.57 → 0.28 | -0.29 | 39.5 | 0.27956 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/pay` | 10/10 | 0.00 → 0.00 | 0.52 → 0.51 | -0.01 | 40.0 | 0.37596 | no |
| latency | template | `GET /api/v1/orders` | 10/10 | 0.26 → 0.26 | 0.52 → 0.52 | -0.00 | 43.0 | 0.59943 | no |
| latency | template | `GET /api/v1/orders/{id_1}` | 20/20 | 0.00 → 0.00 | 0.52 → 0.53 | +0.01 | 180.0 | 0.48793 | no |
| latency | template | `GET /api/v1/products/prod_tail` | 40/40 | 2.56 → 2.55 | 2.99 → 3.08 | +0.08 | 739.5 | 0.56370 | no |
| latency | template | `POST /api/v1/orders` | 50/50 | 0.00 → 0.00 | 0.52 → 0.54 | +0.02 | 1091.0 | 0.20336 | no |
| latency | template | `POST /api/v1/orders/{id_1}/cancel` | 10/10 | 0.00 → 0.00 | 0.57 → 0.28 | -0.29 | 39.5 | 0.27956 | no |
| latency | template | `POST /api/v1/orders/{id_1}/pay` | 20/20 | 0.00 → 0.00 | 0.52 → 0.52 | -0.00 | 199.0 | 0.98669 | no |

## Classified Noise Fields

- `$.cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=49)
- `$.items[*].cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=49)
- `$.items[*].meta.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=49)
- `$.items[*].paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=49)
- `$.meta.epoch_ms` — unix timestamp pattern (regex/keyword, confidence 0.95, samples=150, distinct=101)
- `$.meta.request_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=137)
- `$.meta.trace_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.next_cursor` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=1)
- `$.paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=69)

Dynamic headers: `date`, `etag`, `x-request-id`, `x-runtime`, `x-trace-id`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
