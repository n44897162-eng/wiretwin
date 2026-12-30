# WireTwin Semantic Regression Report

- **Session**: `noise-self` (sess_313acbac428643d9)
- **Target A (baseline)**: `http://127.0.0.1:19112`
- **Target B (candidate)**: `http://127.0.0.1:19112`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T13:33:00Z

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
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798637580035` | `1798637580038` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"574db5df-3152-4b08-a37b-f154c19811ae"` | `"691b16c5-0b41-4358-9acf-be737c1d322a"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:33:00.0356893Z"` | `"2026-12-30T13:33:00.0387448Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"10ca17c8-dd3b-44e5-89fe-66c61d0cdb3d"` | `"da1a2151-a6ad-4056-9152-e6aaaeb39e55"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"c017188f-abc2-4c03-afa6-021210f836dc\""]` | `["\"dc7a464b-3af9-4a7f-b4f4-b8d65c3c7989\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["42bd190a-7d78-491e-8ae2-898b15141083"]` | `["a0a77687-7c64-47ea-bbeb-dc7954c80ea8"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.15"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["d1fdd554-b7e3-4625-9c1f-e65458e8ec36"]` | `["7e65147c-692f-460b-a0e1-6379ae78a00d"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798637580041` | `1798637580043` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"64ff16ea-562e-4b22-9612-0aea0a18aa4f"` | `"157a008d-0c1b-4f4a-b1b5-9be2f072f383"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:33:00.0411086Z"` | `"2026-12-30T13:33:00.0435279Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"ed735c40-c1c1-4233-978d-8067429da7cc"` | `"ebdf8eca-5051-4ade-875d-1cee4068c2c8"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"6cdc2f38-44f8-424c-8d51-24ad4df5c013\""]` | `["\"f1392beb-6bb0-420a-a7f0-242ae8e79adb\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["74ec9f0d-d25a-4673-bc89-243f324ce447"]` | `["99e4ce62-d453-46b9-aa73-d3f171ec173b"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.45"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["f2beb42f-e190-4e12-a25b-bea2c43436a8"]` | `["42ad373a-a49a-4c56-8083-714772bca249"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798637580046` | `1798637580049` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"65bfa653-0544-4570-abb2-bc78ead651e6"` | `"7c894499-ccad-4dfb-93e1-d7a3ea453275"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:33:00.0467603Z"` | `"2026-12-30T13:33:00.0493643Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"f1ad9f0b-9eb4-4021-b00c-f35559c29cd8"` | `"b09c4794-1d08-48e1-bfb4-8d28a68a2b31"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"69dd66ef-2863-40c2-b517-35254aafc62c\""]` | `["\"b2bd6f12-37de-45be-8d7f-0ad434c60a7a\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["d1680e26-ad1c-44dc-a73d-4953acbe920e"]` | `["3e0fd5eb-fe1a-4155-9cf8-fe0c2ad22e2f"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["d2a83ef7-7e29-406e-b5a6-c45da9ee9593"]` | `["4f215653-faae-441c-ba9c-a766baa8dfde"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798637580051` | `1798637580054` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"66096305-b691-4683-9d17-b2fb4de02f58"` | `"8846de7c-741b-4e36-bcd6-7d852a181bf7"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:33:00.0519086Z"` | `"2026-12-30T13:33:00.0547315Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"8ffae6ae-32c0-469e-9738-3ab1458e4bf0"` | `"331903f8-fe59-4feb-a04a-a37031a51d8c"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"cc91c237-7daa-4e07-be11-953bde95dbf0\""]` | `["\"33ad91cc-5e2d-48b0-9b79-0d533a89411a\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["111ea05e-8d35-4623-a3f4-df394c8bf98a"]` | `["744583b5-2831-459e-a753-cb3450c593de"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.45"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["54dcaad6-d9d9-4d38-9b34-88d9f1bb41bf"]` | `["75dbb898-5e90-4213-a999-720e172a9c43"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798637580057` | `1798637580059` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"356b02ca-3c31-48e0-a904-1cd0e40e76b5"` | `"c466f02b-7cea-4524-8eec-092569b6b78d"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:33:00.0572904Z"` | `"2026-12-30T13:33:00.059829Z"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"208e4fc2-9512-435e-93dc-2e7adffd5319"` | `"46c9242d-a8a7-4ccf-99b8-682a87443c42"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"8e55d80a-6bbc-4f91-a15c-27f8293f9008\""]` | `["\"726e9d90-1f8e-42a4-8628-43b5d7c66b6e\""]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["1fc4df9b-7fa9-44bb-9710-6494db157a42"]` | `["3f816d78-dc83-40c7-82a0-386ff43a72cb"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.35"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["8e1e91dc-3a62-4b31-86e9-6747b65e2cec"]` | `["a8943d99-c092-4507-986f-55ce496c77ac"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798637580062` | `1798637580065` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"9e9868ac-fd94-4a21-af71-fb2e4ab7ab3d"` | `"0e245fed-19d5-4c49-956e-da0a14e5c3b5"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:33:00.0623955Z"` | `"2026-12-30T13:33:00.0650681Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"e08a4dba-86ff-47f1-bf33-f18ec80c4de1"` | `"edde76b7-9dae-4ca8-adf1-355609a90954"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"94eacf9f-3169-4b98-8eba-d15118d1f416\""]` | `["\"1055d29f-bc33-4094-99f0-5b7bea698782\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["10f60e74-7336-4776-91cb-15e6ea0c8b5d"]` | `["96acaf79-da76-42d3-bff7-7a28a9d7cb1c"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.25"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["48e97e43-fb6a-4b1d-9a43-1bdf1a384837"]` | `["b3b3d1fe-4f9b-4b73-905d-4940fd09f06c"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798637580067` | `1798637580070` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"2721b45f-8b45-4b9d-84d4-b4311515622c"` | `"883167e5-783f-44c0-8092-019df0f49be3"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:33:00.0676014Z"` | `"2026-12-30T13:33:00.0701372Z"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"86c8598e-77df-41b0-83c3-66d120ba9b9f"` | `"4884f1ac-bfc9-4e0c-b259-8c82bda1cd39"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"24943fef-ed24-4b08-953c-7415f21f2941\""]` | `["\"c1b5be5c-0904-41ad-ba21-f6258ec01f71\""]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["36c3ad6c-34b8-4984-b309-f70c6a3420d5"]` | `["5d4282a5-0979-4abc-8700-59be547bac53"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["05ec8255-72bb-4adc-8e1a-1e6981a2d393"]` | `["2ca12e48-d4b6-4444-9a0e-ced35dbb0b3f"]` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798637580073` | `1798637580076` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"b7d64499-544d-4138-ad32-76ef3ef90514"` | `"ce8842cf-9847-4fe8-b1d1-2e824bbcd6d2"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:33:00.0737245Z"` | `"2026-12-30T13:33:00.0760484Z"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"e239639b-e1ab-4cdf-9ece-8646d5bdac75"` | `"2097f6f3-6cd7-45e8-9ef8-2d65ae96698f"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"90221416-4964-46eb-84b9-9c9717199603\""]` | `["\"5af6609f-0c28-4ec3-8f5b-31c5988025bd\""]` |

_18 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `GET /api/v1/products/prod_tail` | 100/100 | 2.55 → 2.55 | 2.87 → 3.06 | +0.18 | 4658.0 | 0.40405 | no |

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
