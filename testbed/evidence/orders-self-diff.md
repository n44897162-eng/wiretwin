# WireTwin Semantic Regression Report

- **Session**: `orders` (sess_cda61feb9a8b76d1)
- **Target A (baseline)**: `http://127.0.0.1:19114`
- **Target B (candidate)**: `http://127.0.0.1:19115`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T11:27:44Z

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
| Noise-classified differences masked | 119 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798630064478` | `1798630064481` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"0dfe66e6-8baa-4a96-ad57-581360f22fc6"` | `"67e7b86e-4f78-4d68-808d-ab47d5ba275a"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T11:27:44.4781011Z"` | `"2026-12-30T11:27:44.4814236Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"7316c2df-f970-401a-8f5e-5cb397bfb517"` | `"a12f7559-c88e-4885-a18b-3e943384af2a"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"c226d015-fe21-4783-851b-51b25604daa5\""]` | `["\"928f118f-fa35-4b11-9729-bc4144911a71\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["50e1388d-cb96-4ab7-96de-b5b41a10d6e2"]` | `["3685b6f0-2a75-46ea-9a5d-3187dae0038c"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.15"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["a2a5c0d1-0f86-4063-8f61-edac75f131c7"]` | `["3edee11e-2a80-455f-a8d9-b7541de4023a"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798630064484` | `1798630064487` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"80e52292-0980-4fd1-b009-59d0024b2cbe"` | `"a8eb1576-73a2-4eae-825d-408a4380b4a7"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T11:27:44.4846559Z"` | `"2026-12-30T11:27:44.4871961Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"e1507b4a-58c4-471b-aca7-a5883490d4da"` | `"2c4ce9b6-e43b-44a4-b13f-ae8ab0a459f6"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"8dad6b5c-7aa8-4f6a-8b20-18b2dd0e5f02\""]` | `["\"2d61601c-d01f-4ba6-aa1a-fcbf892ffa7a\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["62cb9900-50cb-4366-9fce-d6512468d9ae"]` | `["f0620745-e249-4e1a-a430-96d76711c3ec"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.25"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["bd8c8da2-e540-4428-b0d3-a0a93ac340b1"]` | `["83a64ca6-4d92-4bea-8c97-e51a9c51909f"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798630064490` | `1798630064493` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"2ed71b28-0d98-4338-a600-19e85c82a207"` | `"58d95942-9110-47fc-8a8a-853e5d9ecee0"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T11:27:44.4902279Z"` | `"2026-12-30T11:27:44.4930244Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"799702e6-d54c-4074-9bcf-0f2dbe1cc460"` | `"de510007-1044-48eb-a617-3ecec680710a"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"4f2fd328-c095-46ba-85d4-8ae6943dd855\""]` | `["\"c854fdb0-e8c4-4e12-9009-a41157f1a5ec\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["aeb271f3-91b9-45ce-9d1f-20f0e65431ce"]` | `["16cd2f03-09fd-4be5-bf18-a73e9c791248"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.15"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["ce3fa75d-4961-4384-b02d-69de96117cfb"]` | `["7e9984ca-295e-4d7e-9ee6-c1714166688a"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798630064495` | `1798630064498` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"62b3e982-4bcc-4462-808a-ab9c89fe220e"` | `"5c6df59d-eda7-425b-8eeb-cb81d00afd10"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T11:27:44.4955966Z"` | `"2026-12-30T11:27:44.4981202Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"45fb2bbc-68ef-41ba-99fa-61fb4294bfe1"` | `"4b836a07-3926-4efd-95f6-802126f77fc9"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"b52e4b8d-15d8-49fb-9b48-f001181dbc58\""]` | `["\"08a14f7f-e06d-478f-af0f-87a005f99376\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["d8fb0da3-af20-4e13-ad57-a2b8dc7aefec"]` | `["16eaff86-56c5-4f22-a76d-7cb334275069"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["9d07f58a-ef14-413d-85a6-4f6bdce2360a"]` | `["710c0a67-8db4-498a-8b06-021b67f23184"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.created_at` | `"2026-12-30T11:27:44.4981202Z"` | `"2026-12-30T11:27:44.4986263Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.request_id` | `"59fd3075-8d1c-4870-9f16-85806ecf6bc0"` | `"cc95acb3-ca77-42ef-83ab-bc67ee9b565c"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-30T11:27:44.4981202Z"` | `"2026-12-30T11:27:44.4986263Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.meta.trace_id` | `"14f00654-723a-40fd-a176-4eb1e680177a"` | `"1d854df9-d8f3-4aa2-a739-96e26e9b33d6"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `$.updated_at` | `"2026-12-30T11:27:44.4981202Z"` | `"2026-12-30T11:27:44.4986263Z"` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:Etag` | `["\"ca3ffeba-c6ea-48ce-a500-8ecbc59a7326\""]` | `["\"3e063327-037c-4be3-99d9-eeeaaf290300\""]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Request-Id` | `["be7d8a8c-afb1-418c-88fa-108f84557d93"]` | `["18c7c6d4-694c-45ba-bbe7-83b003a0b103"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Runtime` | `["0.35"]` | `["0.45"]` |
| `[NOISE MASKED]` | #5 `POST /api/v1/orders` | `header:X-Trace-Id` | `["778027bf-ebf6-48a3-bd49-6e45a00a3d54"]` | `["1aacfa06-bf48-4eb8-81ba-bafeb6be71ae"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.created_at` | `"2026-12-30T11:27:44.4981202Z"` | `"2026-12-30T11:27:44.4986263Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.request_id` | `"fbd33b06-86de-4710-8157-c06501debd67"` | `"c5bc3a2b-1c43-4458-9676-0ceff1c1afed"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.meta.trace_id` | `"1b864b31-45fd-4dff-bd81-273c1e8a568d"` | `"87aab865-77f3-418b-9e60-18565f81cdcc"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `$.updated_at` | `"2026-12-30T11:27:44.4981202Z"` | `"2026-12-30T11:27:44.4986263Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:Etag` | `["\"c45460a2-9382-49b0-9712-aeb72be73326\""]` | `["\"edbf01d0-9b90-41f7-9637-ab72560b964d\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Request-Id` | `["9a08215e-5d98-464d-ba6f-ebbf1555d46f"]` | `["e3e2f173-a71e-422b-a58b-62be2979e343"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/orders/ord_1001` | `header:X-Trace-Id` | `["fc81bfbe-1fca-45a0-97fa-f480874d8ec1"]` | `["6e2df426-9dc6-4b00-a8b4-1bc964b9d0f4"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.created_at` | `"2026-12-30T11:27:44.4981202Z"` | `"2026-12-30T11:27:44.4986263Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.epoch_ms` | `1798630064499` | `1798630064500` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.request_id` | `"7bfb43ff-53b7-4867-9cb7-710593ea2c4c"` | `"895468b2-4d44-4f13-8cbc-4982e6b7e0a8"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.timestamp` | `"2026-12-30T11:27:44.4996658Z"` | `"2026-12-30T11:27:44.5002059Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.meta.trace_id` | `"c7c331de-8b9a-41fa-9fb2-369bd47c01c2"` | `"fa7c544d-8d87-4fe3-b1ca-bb91bd0c821d"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.paid_at` | `"2026-12-30T11:27:44.4996658Z"` | `"2026-12-30T11:27:44.5002059Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `$.updated_at` | `"2026-12-30T11:27:44.4996658Z"` | `"2026-12-30T11:27:44.5002059Z"` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:Etag` | `["\"0e0082fc-a3f4-4ac5-a094-4e8947a34e7a\""]` | `["\"5fcaa47d-2aca-4512-8821-d7cc4ae7c88b\""]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Request-Id` | `["ad889596-5acc-49fb-a462-36bd80e85d7e"]` | `["b5f925d6-d479-4004-a1a0-baeb7ca7441d"]` |
| `[NOISE MASKED]` | #7 `POST /api/v1/orders/ord_1001/pay` | `header:X-Trace-Id` | `["e111a048-b3b2-4509-86c1-8bcab7f1817e"]` | `["759a971f-cfa2-4662-9340-dd4ea08da290"]` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.created_at` | `"2026-12-30T11:27:44.5002059Z"` | `"2026-12-30T11:27:44.500728Z"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.request_id` | `"765a3313-67f3-452c-8bff-f220a221cb57"` | `"c2156bd2-17c7-4df7-bed9-fedeb1012859"` |
| `[NOISE MASKED]` | #8 `POST /api/v1/orders` | `$.meta.timestamp` | `"2026-12-30T11:27:44.5002059Z"` | `"2026-12-30T11:27:44.500728Z"` |

_59 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | concrete | `GET /api/v1/orders/ord_1001` | 10/10 | 0.00 → 0.00 | 0.52 → 0.53 | +0.01 | 47.0 | 0.82451 | no |
| latency | concrete | `GET /api/v1/orders/ord_1002` | 10/10 | 0.00 → 0.00 | 0.54 → 0.29 | -0.25 | 36.0 | 0.17985 | no |
| latency | concrete | `POST /api/v1/orders/ord_1001/pay` | 10/10 | 0.00 → 0.26 | 0.53 → 0.52 | -0.01 | 47.5 | 0.86451 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/cancel` | 10/10 | 0.00 → 0.00 | 0.54 → 0.51 | -0.02 | 49.0 | 0.95688 | no |
| latency | concrete | `POST /api/v1/orders/ord_1002/pay` | 10/10 | 0.00 → 0.26 | 0.51 → 0.52 | +0.01 | 31.0 | 0.10081 | no |
| latency | template | `GET /api/v1/orders` | 10/10 | 0.51 → 0.51 | 0.53 → 0.52 | -0.01 | 44.0 | 0.66753 | no |
| latency | template | `GET /api/v1/orders/{id_1}` | 20/20 | 0.00 → 0.00 | 0.53 → 0.53 | +0.00 | 168.0 | 0.29324 | no |
| latency | template | `GET /api/v1/products/prod_tail` | 40/40 | 2.55 → 2.56 | 3.09 → 2.79 | -0.30 | 796.5 | 0.97697 | no |
| latency | template | `POST /api/v1/orders` | 50/50 | 0.00 → 0.00 | 0.52 → 0.53 | +0.01 | 1127.0 | 0.29193 | no |
| latency | template | `POST /api/v1/orders/{id_1}/cancel` | 10/10 | 0.00 → 0.00 | 0.54 → 0.51 | -0.02 | 49.0 | 0.95688 | no |
| latency | template | `POST /api/v1/orders/{id_1}/pay` | 20/20 | 0.00 → 0.26 | 0.53 → 0.52 | -0.01 | 156.0 | 0.17598 | no |

## Classified Noise Fields

- `$.cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=10, distinct=10)
- `$.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=90, distinct=45)
- `$.items[*].cancelled_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=45)
- `$.items[*].meta.created_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=45)
- `$.items[*].paid_at` — volatile key name (regex/keyword, confidence 0.95, samples=55, distinct=10)
- `$.items[*].updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=275, distinct=45)
- `$.meta.epoch_ms` — unix timestamp pattern (regex/keyword, confidence 0.95, samples=150, distinct=98)
- `$.meta.request_id` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=150)
- `$.meta.timestamp` — volatile key name (regex/keyword, confidence 0.95, samples=150, distinct=132)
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
