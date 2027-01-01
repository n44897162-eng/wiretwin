# WireTwin Semantic Regression Report

- **Session**: `noise-self` (sess_302bffa742f998ca)
- **Target A (baseline)**: `http://127.0.0.1:19112`
- **Target B (candidate)**: `http://127.0.0.1:19112`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2027-01-01T04:19:29Z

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
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798777169026` | `1798777169030` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"a1667ab1-ca09-4338-b264-cb0fa95ad88b"` | `"d6046e2f-04da-456a-8c7c-8d93c189d2de"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2027-01-01T04:19:29.0267343Z"` | `"2027-01-01T04:19:29.0302994Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"59a16c04-c8f5-420b-9acd-a34092c2ed22"` | `"9cf0edce-b679-42f6-8388-ac461aa2042b"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"b0141760-0939-46cd-bded-b13bc3615454\""]` | `["\"a2a1ce37-a374-45c8-885a-f9e58212f66a\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["6cddae89-06aa-4f4e-a9a6-3e9a1095d0ca"]` | `["eaef88fe-4d92-43b5-ab16-b23969b285e8"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.35"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["2581bafb-d542-435e-8ca6-dda43599f43c"]` | `["b4c567ac-456e-4932-bf7f-fb3e21749c64"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798777169033` | `1798777169035` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"83923c23-b877-4be8-aee5-df5538f5b5ca"` | `"3f35354b-9824-4906-9fa0-aaad9b07d99f"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2027-01-01T04:19:29.0333392Z"` | `"2027-01-01T04:19:29.035922Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"6f93377c-9eb7-42fe-88d8-de144cd8ba20"` | `"dbf20e3c-e562-417f-85b7-110162097fe0"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"92de659d-d427-4383-89f0-7a2f716ce163\""]` | `["\"fa0b9ade-9554-46aa-b7c2-f0bfa85ce95b\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["d53771ec-1e22-4bd8-b493-05874c5118cb"]` | `["7ec9d0c8-568c-4278-886d-054cffb89afc"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["f145fed0-9e32-4f5c-9952-d169b39a3fdd"]` | `["c05bc534-abde-447a-a60d-46612f352fca"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798777169038` | `1798777169040` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"813b38dd-ebb3-4664-ae07-095fefa0b00b"` | `"105b06a5-9d71-4808-9625-cb5062d63360"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2027-01-01T04:19:29.0384474Z"` | `"2027-01-01T04:19:29.0409649Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"acd52a3e-e1e9-4780-90dd-96d797a61ccf"` | `"2a36aaf6-d115-48f3-8b78-508b9edd9380"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"bc9d92c9-8bed-45da-a7d0-463945c559d3\""]` | `["\"7c5f9ad5-2239-4c71-8e07-99efa5ddbdc0\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["db0c004d-c8c4-47ce-96ca-749819a57569"]` | `["8cab2496-55be-4088-a5bd-3cd0ee62775a"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.25"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["d1e31531-49b3-4348-b8a4-515345c2a2d3"]` | `["cd108e10-b8a7-4c12-87bb-b2102bb284ad"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798777169043` | `1798777169046` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"cf8f049f-a50c-40f4-93bd-ee52fbd09b08"` | `"ddf7cfe8-fb3d-491c-abfd-b70053569545"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2027-01-01T04:19:29.0435657Z"` | `"2027-01-01T04:19:29.0463216Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"69842db3-1f1e-4093-8f10-37c416e15fdc"` | `"ef287319-08dd-4961-adf9-f968f9922432"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"fc80f377-f348-405c-b964-9363da338f62\""]` | `["\"079b0798-16cb-48ea-a609-57fc71d39b07\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["40bf0017-c8eb-405a-ac0a-217d3d2e61e2"]` | `["eeb5f1a5-3b60-42af-a673-d186b7258c47"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.15"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["fa561cd2-0a06-45ad-aecd-e555d7cd4ac8"]` | `["91495bdd-3de0-4a17-b417-52d86ac4b0a8"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798777169048` | `1798777169051` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"51deac41-60fe-46cc-846b-903df4712126"` | `"02cb5b67-5cb1-4218-9a0e-1a643ea8628f"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2027-01-01T04:19:29.0488362Z"` | `"2027-01-01T04:19:29.051358Z"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"989f604a-5baa-4101-956e-aa42fd46559b"` | `"28182bda-73fa-40cc-b84a-a6b768f81d7b"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"dd443d8a-da97-4459-bb53-94d0e26894a4\""]` | `["\"59daf57e-e12e-4c74-9bc3-752d10fa47fe\""]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["272d03cc-9499-4e99-8ddc-32171e304f28"]` | `["7487906a-a5b0-4473-9521-b57dc33458e6"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["6c88c16c-794a-4754-a82e-6c0397f625b7"]` | `["e596a227-82a8-42cf-8093-58b3a19845ac"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798777169053` | `1798777169056` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"c7e0be4e-b349-4ce1-b644-7482139ef835"` | `"5e781e95-69e1-4b19-8c42-c26c8594213b"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2027-01-01T04:19:29.0539364Z"` | `"2027-01-01T04:19:29.0565052Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"1c3c7285-3e47-405b-94e9-6025d962fdfd"` | `"5e0409ca-115f-4d05-9f1f-323d452b9916"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"dc72bfb9-2d29-4e6c-bc8b-cb929caef678\""]` | `["\"5d56d4ef-a9df-4695-ba83-ddd2e6d33ef7\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["2f96067a-8d7e-4b38-bab7-187b34ab8f1c"]` | `["08038f46-54a1-428c-9666-b7c338a1da5e"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["1066ade9-67b1-4f58-acf3-32ecba2cb689"]` | `["afcf9fa3-de7c-4017-909e-9aa011978c13"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798777169059` | `1798777169061` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"a48cec4a-182f-4b83-a78c-15986ccd6f22"` | `"8fd7b13e-ff3f-4ff8-b585-0cd0be5dfbcb"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2027-01-01T04:19:29.0590714Z"` | `"2027-01-01T04:19:29.0615864Z"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"922f525f-2771-457a-9779-fdf3f8a5158c"` | `"35b60942-1212-4f94-9b3d-d63efb8f1df7"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"ee24e33d-bc0e-4c5a-8c5d-4e7f4d154e0a\""]` | `["\"e121a04d-acea-4de9-9dd3-09cafd2bd809\""]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["1914f723-e5d8-468d-b9fb-cb3daedb5193"]` | `["a4ccf9fc-e823-497d-81f1-8eb9b8e0e46f"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["4c67de01-5f4e-427d-a72c-6e172e60e348"]` | `["bafed3d4-55f0-4298-9787-14e6a99f0a8a"]` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798777169064` | `1798777169066` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"ae40753e-c147-4427-8b9f-740b280a6955"` | `"4abb5ea1-231e-4e5c-9c3b-9a37593d7ca6"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2027-01-01T04:19:29.0640998Z"` | `"2027-01-01T04:19:29.0666616Z"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"4a4ab390-62ac-485c-84f8-de9ff873b4a8"` | `"f875c851-c5ff-409c-878e-221b6cd93587"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"0790d9de-d601-4f7f-9be3-d2ce438d1c59\""]` | `["\"95d87e61-86b8-4a3d-97d5-545f9b0bda78\""]` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["468041d6-af0a-4de4-a36b-04472772952b"]` | `["6dd2f7fa-15c4-4d60-836f-cf03ddfbb877"]` |

_18 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `GET /api/v1/products/prod_tail` | 100/100 | 2.54 → 2.54 | 2.83 → 2.83 | +0.00 | 4896.0 | 0.80035 | no |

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
