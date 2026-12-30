# WireTwin Semantic Regression Report

- **Session**: `noise-self` (sess_9269e7224a6bb4eb)
- **Target A (baseline)**: `http://127.0.0.1:19112`
- **Target B (candidate)**: `http://127.0.0.1:19112`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T08:50:20Z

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
| Noise-classified differences masked | 79 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798620620174` | `1798620620178` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"96b8c1f1-0254-4f8c-bed7-8515e66da1e7"` | `"8493561f-806e-470b-80fc-08c2a712289e"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T08:50:20.174461Z"` | `"2026-12-30T08:50:20.1780508Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"77f32284-950f-4e5f-a622-1579b1b965aa"` | `"fd23a24a-780c-4e62-954d-c31f33800452"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"eee4c473-06d5-420f-8610-1e27321ec9c1\""]` | `["\"83ac7ea7-7f9a-4234-a2ee-66b0a7d465b6\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["454444fe-ed18-46a5-b28e-7fd3c3789bca"]` | `["d9649ef8-522f-46e2-a8ac-f1c8251fd116"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["aa458613-b9a0-4a76-a5cf-5b4bb44f005a"]` | `["dbba669e-6d91-42e0-987a-a2ffe299e5b4"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798620620180` | `1798620620183` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"0e14d749-9be9-40ed-9ab2-57ccc5366ede"` | `"f5c720a9-feb7-4b45-bd69-a2cc826c809e"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T08:50:20.1806477Z"` | `"2026-12-30T08:50:20.1831766Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"4a3c92b0-7aae-45c3-9cdb-c5494e041474"` | `"6f292d7c-c69f-4eb1-9759-d2c6008ca16c"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"6dae8416-7340-4b65-8ff6-377028bb40cd\""]` | `["\"aa3f09ba-5e8c-4d26-980c-ea4577814184\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["be744c13-c66a-474e-81b4-f0e328a679eb"]` | `["da4c63b7-2b13-4d70-b6fa-e2a1f577f00a"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.35"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["d8e83f7a-b2f5-4159-82f0-2376a3e243b5"]` | `["44d1a543-9951-4066-b9a1-b7ac398745b6"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798620620185` | `1798620620188` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"580a7f56-8ba7-4dd7-8c4d-838f3b023e79"` | `"99cd0ecb-3c6b-4bae-b094-18b2d902c71e"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T08:50:20.1857472Z"` | `"2026-12-30T08:50:20.1882913Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"87c2e4c2-433e-4406-b77d-390666bc1bb6"` | `"adb4f365-8b12-495b-8051-914b324211a3"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"87755830-e3ad-4759-899f-52589975329d\""]` | `["\"066489bd-576b-4712-8d5c-98c7b8667c03\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["29ab6903-a4be-4549-8434-9186f3938560"]` | `["e71a4717-3fe1-4d2b-b40c-94d92c83de88"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.25"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["e5490e06-4551-4785-9a7d-881f21e42f79"]` | `["5bc9ae6f-66a6-4a2a-b105-622ea2c2d84d"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798620620190` | `1798620620193` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"2d0cc15f-37b9-45b1-91d6-45c0816b4197"` | `"fa045ae0-efcb-4430-b9d9-7577671e1f6f"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T08:50:20.1908082Z"` | `"2026-12-30T08:50:20.1938441Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"b0711ade-5169-40e8-bed4-d1d0e6b2c267"` | `"2b7baeb8-8c27-49ab-b59d-0dd9f810a20a"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"dc519367-3614-4e83-a84e-3c2a7d2893c3\""]` | `["\"9d62c7c4-3af4-421b-b216-523df8f4e005\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["b18efca4-dceb-4ed8-955d-14649e635648"]` | `["f6ebabf9-56c0-4cbb-8630-9518dfce52ad"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.25"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["a48bd55f-808b-40e7-a3f8-98000cd0f295"]` | `["38b3f192-1557-498b-8207-afd7e5a92636"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798620620196` | `1798620620198` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"494ed2be-0796-4d67-9c6c-22a87d2d48f4"` | `"9818fd21-f726-422f-8679-0fd0b3bceaeb"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T08:50:20.1963617Z"` | `"2026-12-30T08:50:20.1988783Z"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"926e9491-a751-4dd4-81f3-d84883875a7a"` | `"3927d166-50d7-4c03-8ed9-dba50696a444"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"963ee53d-40e0-4c7e-b579-f0c07baa5a3a\""]` | `["\"d81f5b1f-7892-4c6a-b8c5-d11075abbdce\""]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["caecddae-0f06-479f-aeb9-f4795b69559c"]` | `["dfac8a5f-1593-4a4d-bcc4-f6785d04c4bc"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.45"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["d342ae7d-6371-4aa5-b8b8-16547f937e1f"]` | `["da1c7a0e-e95e-46ef-8805-5a4a6957ea23"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798620620201` | `1798620620203` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"208b6584-0a41-4481-b670-27eba3373fb6"` | `"153443ab-e2d3-4aff-abb8-f048db2cff54"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T08:50:20.2013107Z"` | `"2026-12-30T08:50:20.2038545Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"7c1d597f-9278-4f1e-ae90-7ccf69b5f4b5"` | `"6f4ca54a-903b-4541-8fbb-c5325abe9838"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"285bc9ba-13f5-4809-ba64-60229f83cdd7\""]` | `["\"9aaf117c-304f-4f7a-9dfd-950e774a9151\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["ca8a81d0-7e07-4217-ba16-d5ef3a6c48be"]` | `["66f8580f-3611-41db-b046-d165db558e76"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.25"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["704b33d4-dbad-4c44-8826-1efccee6dcb5"]` | `["bb100fb0-ebf6-4a6a-8a4e-36a006293215"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798620620206` | `1798620620209` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"3003c733-1adc-48b7-8152-8684f7f60b9b"` | `"933dd310-b40b-42b1-b682-1921333aa811"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T08:50:20.2063726Z"` | `"2026-12-30T08:50:20.2099993Z"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"35c71df7-c0c5-4ae5-a141-c3604fb2a7f1"` | `"a2552605-32f6-43ec-94ed-28df358c3cc6"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"7df3fe58-89ae-4503-a994-99d0e714e9a4\""]` | `["\"c093094c-9a44-4f7d-85e2-445abbd82ad6\""]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["010d8fb3-653e-4d86-89af-5316a0609109"]` | `["3323c769-fba9-4907-a639-a751c9d38371"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.25"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["8d8ac681-d00a-480d-909c-1eedede25472"]` | `["bf7a09eb-21be-4411-b900-b38c22cf9d10"]` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798620620212` | `1798620620215` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"77f1e972-5276-49d8-9527-e451815fed6c"` | `"eef6c4f3-d0f8-4a98-b4c8-6025fb72c761"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T08:50:20.2125472Z"` | `"2026-12-30T08:50:20.2150896Z"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"53a1d9f9-0b2e-4e27-9512-d0138416d97a"` | `"58974ea8-f43d-4c26-a9a0-ad978a85dbc4"` |

_19 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `GET /api/v1/products/prod_tail` | 100/100 | 2.52 → 2.54 | 3.08 → 3.04 | -0.04 | 4751.0 | 0.54373 | no |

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
