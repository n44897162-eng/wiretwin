# WireTwin Semantic Regression Report

- **Session**: `noise-self` (sess_29f1285bfbc0d7d6)
- **Target A (baseline)**: `http://127.0.0.1:19112`
- **Target B (candidate)**: `http://127.0.0.1:19112`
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
| Noise-classified differences masked | 79 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798630063630` | `1798630063633` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"0a604236-cd07-4487-99f8-cc20b5c4bcf8"` | `"0ad73ef4-6204-4eea-a618-5af4c1d8bb6a"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T11:27:43.6302243Z"` | `"2026-12-30T11:27:43.6338026Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"fefcf389-7564-4039-958b-c6288d3cfd45"` | `"fce2f722-bb62-4904-bf06-968b85e086c5"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"f87df2d2-b657-44a4-8680-b57a5479cca7\""]` | `["\"62675960-a601-46a0-bab8-75835ad6f8df\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["92c3a4a3-3fed-4d87-a8b9-95adbddbc4a4"]` | `["911e7b88-1557-4694-b2b0-3aa65562abcc"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.35"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["efa8c54b-b21a-4d59-9bd7-a58ed449af7c"]` | `["ea318b20-bfc3-47ad-8893-6ca73d27f518"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798630063636` | `1798630063638` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"7e4f698f-7ac4-4389-b643-63575854ef06"` | `"21e0ec81-1efc-45ac-86d5-ebea8df9e3e0"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T11:27:43.6366212Z"` | `"2026-12-30T11:27:43.638969Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"34c2e68b-2d40-4408-9609-66b128b37b52"` | `"9fcb6a49-f907-4d4d-b467-3e0cbfbeeec3"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"1db68585-0dd3-40f9-9c3d-633f80a38b87\""]` | `["\"79920094-2959-468e-ab9a-89c0f7978f1e\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["f2f68ec9-71dc-4269-8115-667b96952d7f"]` | `["f415b93f-dbca-4a88-9001-512c1e9899e0"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.35"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["478bd3bc-23c7-463c-a024-d2cff15b71e1"]` | `["b6aa8e92-c83b-4470-950c-13e66c3c028a"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798630063641` | `1798630063644` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"b7fb0b52-573a-40c5-8850-eb5ebec2fb52"` | `"b78416c3-e82d-4f29-ab51-903004402878"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T11:27:43.6415224Z"` | `"2026-12-30T11:27:43.6440745Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"f4dbdf7a-36ac-4640-b773-1531c112f587"` | `"9d400f6b-3347-43cd-a290-254a6d10111c"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"5453c62d-411d-433f-9734-61d4326254c7\""]` | `["\"e5beadd2-0854-474a-8669-b8e07cd2f343\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["c5640aef-9579-4dd6-90b4-7d6fba571e93"]` | `["461990f6-dcc1-4655-b54e-f40eb85e08b6"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.25"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["4d2e3938-d75b-40e8-9232-fb78e26e48f9"]` | `["ace108be-eefe-4917-a80a-cb20d18499a9"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798630063646` | `1798630063649` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"69e216bc-af4f-489c-988a-7b20f9789cf8"` | `"c6a0bfef-c292-4298-ab85-82e3f35162da"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T11:27:43.6466339Z"` | `"2026-12-30T11:27:43.6492155Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"5124242d-c5b9-4821-90e8-e673cc08e4ec"` | `"ce3a1116-8508-422c-a8df-d4870c147ed8"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"d0e9b820-544e-424e-b3e8-7795bc1ae4a5\""]` | `["\"ade025ee-7d03-49d1-a33f-a1a23196f05c\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["4ae61fc8-7feb-450f-93d9-51b7f3147bd9"]` | `["307d7d04-36e6-4358-b46b-f1c349df925a"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["73412013-9a47-4fea-909d-fae57d956a58"]` | `["07ee4c6c-cb63-4c60-87c9-27ef6e05a812"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798630063651` | `1798630063654` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"64340e26-660d-47ef-9ed1-e2bd73594479"` | `"66854d81-2e9c-49d0-bed0-616e5185630c"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T11:27:43.6517317Z"` | `"2026-12-30T11:27:43.654523Z"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"441fcf7d-7dac-4340-8892-a5fb0f51e8b1"` | `"df145400-6a20-421e-903c-9f11e2179ad6"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"1bef75d1-09c7-4038-a820-d5e4e51bb3cd\""]` | `["\"3b7b20d9-2a6a-4863-9f93-bef810d05e1c\""]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["4e2dba0b-0fc3-414c-b2a2-a3e2be628861"]` | `["3d568797-acd0-4fba-8084-3408818a8ee1"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.35"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["9cc30287-04e8-428c-8ace-6cb4cc39140a"]` | `["b3dc6d62-2544-482d-a54a-f79cb3c0a5e5"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798630063657` | `1798630063659` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"2b3b4033-8eda-47e9-b518-dbcc8810b8d1"` | `"9f4e81c2-00eb-4212-b01b-37e065e62636"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T11:27:43.6576266Z"` | `"2026-12-30T11:27:43.6599304Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"80035ffc-d8bf-4dda-8dc2-751e9a7582b0"` | `"a6687c8f-37ac-4cd4-9ef9-c77782e96b6e"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"6b3195b5-6880-46ff-b07d-970f64fb07d1\""]` | `["\"83471c7e-6148-49e7-940c-71211abc3521\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["d6bd8d11-ddb9-4ba1-9529-cbc252414d49"]` | `["4bd3f287-aadf-4b0d-b88f-7d23722d78e8"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["0dd77164-2d93-4dce-a12f-e5a29fed908b"]` | `["ba8370f3-ff55-4182-95ae-6abcb480ed4a"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798630063662` | `1798630063665` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"23962af5-9751-404a-acb3-714a7a1485c0"` | `"accee517-04cc-4b3d-b5e5-fa2e59fb6288"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T11:27:43.6626606Z"` | `"2026-12-30T11:27:43.6651852Z"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"ad2ea18f-8345-43d9-8986-be3d53334a8a"` | `"abd8e7c7-d8ad-4b8a-8c98-c4c8e1a4bb72"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"3336bf7c-892d-42b5-ae28-f51936c2eb2f\""]` | `["\"45172bee-d374-40ae-9a80-d28690a75322\""]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["dc46754e-aa58-4025-891e-b1c0cbc4b39b"]` | `["dedde152-1f76-4f04-a062-6889622bfe2a"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["fbf31d3a-2887-477e-b433-43d36734927a"]` | `["b11a0d7f-bf79-4fc0-841c-c6f5f8a9b087"]` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798630063668` | `1798630063671` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"81b08c66-27d4-475a-bf5a-8cba76574c26"` | `"dfab428d-9160-4728-b4a2-2b28ae8743c4"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T11:27:43.6687183Z"` | `"2026-12-30T11:27:43.6712621Z"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"01365e0f-7931-4141-866b-91d44baa7a76"` | `"e22a515e-a873-4d3f-b7f7-931cd2a55694"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"35030375-1ca9-45a7-a587-542dc3dc65d1\""]` | `["\"659406cd-64cf-42b4-92ad-7915c1445328\""]` |

_19 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `GET /api/v1/products/prod_tail` | 100/100 | 2.55 → 2.55 | 3.03 → 3.00 | -0.03 | 4609.0 | 0.34001 | no |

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
