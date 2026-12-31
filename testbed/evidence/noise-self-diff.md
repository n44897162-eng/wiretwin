# WireTwin Semantic Regression Report

- **Session**: `noise-self` (sess_0c5850a4ea2298e8)
- **Target A (baseline)**: `http://127.0.0.1:19112`
- **Target B (candidate)**: `http://127.0.0.1:19112`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-31T02:18:44Z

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
| Noise-classified differences masked | 80 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798683523960` | `1798683523963` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"f9833746-62bd-4216-a4ee-a3efbbfb7e3e"` | `"b8f165fc-18dc-4fe6-906e-5c6b22a06f72"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T02:18:43.9602436Z"` | `"2026-12-31T02:18:43.9638501Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"a7a3f925-6ab1-4afa-a3b5-475fef861bc4"` | `"2247c25e-d2c9-47e3-bd1b-a7c3c98a685a"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"70afc7d7-6ca7-42d8-a9ff-facbefb67839\""]` | `["\"c08d0326-cc39-47d4-9299-96201b4ee557\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["8b178992-995a-4095-8336-581c6762c4df"]` | `["0d3591d3-0aa5-482c-b768-170b707c6559"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.25"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["9cf034bb-3cc3-4755-ae59-a4055224638e"]` | `["aebf8faa-8dec-42a8-8c1b-933ed034f0c1"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798683523966` | `1798683523969` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"ba1cc86c-46c8-4ccc-8116-2c5e7ca69250"` | `"1e5351fb-5ba3-4f9a-84a8-c911fccc26db"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T02:18:43.9663017Z"` | `"2026-12-31T02:18:43.9692644Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"69717853-0637-4062-b79e-d41c180af548"` | `"be26c776-f704-4711-9181-d9cbb55f022b"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"1e8c1d13-594b-49ad-bbff-4938caa6743d\""]` | `["\"f0ccbffa-401d-4e7f-8c74-6aa276aa5474\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["e363e65a-e16d-4363-9409-d5850f44f885"]` | `["565531dd-0c56-4e68-8f92-a2ae4b78c0ab"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.15"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["712d54cf-6c56-41f4-baad-2630801e7ed8"]` | `["412e198b-109d-484e-8d4c-960b50e0f0a8"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798683523971` | `1798683523973` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"8cf615dc-25d6-47f9-bc01-b7520bcce111"` | `"66093fbc-add9-42ab-a5e8-72345abaa56f"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T02:18:43.9716959Z"` | `"2026-12-31T02:18:43.973927Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"69766136-eed7-4e5f-ac27-795a5f68b025"` | `"1ce18fb9-b825-4ef8-9481-8cb8dbedb671"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"e75479b1-a158-49ca-8c4e-32a7b0110aa0\""]` | `["\"2a57e67b-85c6-48e8-84ed-4f6c14c4265f\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["76443e0e-d728-40cc-9958-0fc000b10143"]` | `["b8d6349d-fe28-4daa-bfe2-dbf765dba361"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.35"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["b29443ba-ae29-4f9e-87af-ebe447fff3c0"]` | `["266b06f4-fefa-4f01-bb05-e1d7eef6e24c"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798683523976` | `1798683523979` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"b44c9cc4-5416-458f-a3ce-94e123143ed5"` | `"e8ee8c6a-f0ae-44df-9158-0b18d148e7cd"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T02:18:43.9764541Z"` | `"2026-12-31T02:18:43.9792446Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"b35054b8-2627-4826-8e53-4f5cc3db9cb2"` | `"da1d3920-3fdf-40d0-ba5b-d083723c6a47"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"4afd2cd4-4997-4452-8f63-078a5a36cc3e\""]` | `["\"2f4748e0-fad9-4c73-b225-325e6a28ad7e\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["ac9a6195-010f-4e3d-b0e2-52dece3d604d"]` | `["05ddb1e5-6b5d-4dbb-be21-a55bc4ab78cc"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.35"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["3ef6e469-6399-48d3-ac0a-9b6c6f2df091"]` | `["50b7acf5-59d6-4e45-8992-7369f12d2356"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798683523981` | `1798683523984` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"fc6583a8-e217-4f3e-a143-a383c558e4ca"` | `"e20a8c36-d2d7-4eef-b259-472709197302"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T02:18:43.981789Z"` | `"2026-12-31T02:18:43.9843488Z"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"b5e95507-b1df-416c-97cc-cffca4e6becd"` | `"936eae49-c7a1-4135-9dae-e5a43f70dd0d"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"1eda91fc-6108-44c0-9f38-963707334c51\""]` | `["\"c685f594-2059-45d2-9381-2357ba6e96fc\""]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["0624caf9-c3e5-42cc-8131-82b7552ed5d8"]` | `["764f9850-034f-44fa-97e1-05dcfcea2f6b"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["767dc42a-1d15-4f7c-8da5-1a55fe075e42"]` | `["ab6ead65-cfdb-4a85-a913-94f2dc555d62"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798683523986` | `1798683523989` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"bbe3c465-60c6-4e15-87ba-0061eafca5d4"` | `"8499b952-4810-4c4c-8b74-87a0ea00a368"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T02:18:43.9865584Z"` | `"2026-12-31T02:18:43.9892527Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"48290f55-8e97-4da9-adda-9d23f2038031"` | `"e9996fbc-2fb5-468c-bd97-6ba36d9e872d"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"c47965a1-1809-4852-a32b-4eccfd461694\""]` | `["\"6ad0acc4-f893-4f74-a409-635dc4f9b6ad\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["5943d171-ca21-4c14-a41e-ef76bdf34ba6"]` | `["44b62fd9-9252-4043-98b8-401992b2000c"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.45"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["fc539dbe-9a56-4e6b-b6be-7b1a8f4e214a"]` | `["875c8dac-670d-4a08-9706-4f7ceb8bf15c"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798683523992` | `1798683523994` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"34bebe3e-6273-43db-bf47-d757b4b1da6b"` | `"ae05f3db-0ad4-4511-a232-e4c8822f365f"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T02:18:43.9923597Z"` | `"2026-12-31T02:18:43.9949156Z"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"5f630cfd-1759-4113-a93a-a432fda6aa8d"` | `"8783b64d-bf24-4553-8531-6ceff6703292"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"ee89c154-a876-49ee-8264-98d0cc469c2c\""]` | `["\"45e680d1-35ec-4b57-8f34-04a668a76e7a\""]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["e77e0a52-b700-45f3-9833-59464154388b"]` | `["c2ed16d6-53af-475d-8fab-c0917af2da13"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.15"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["df65687d-c111-47af-9da2-6ea66c318307"]` | `["2ebb28d5-7c8e-4a5b-8cfa-b20fd4e61b6e"]` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798683523997` | `1798683523999` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"e8183c73-f07a-4248-9fab-a17d268c3196"` | `"7a605282-8380-4c6a-833c-925a71aa96c5"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-31T02:18:43.9971077Z"` | `"2026-12-31T02:18:43.9991743Z"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"8676c282-babf-487f-b500-6ea566f6214a"` | `"93b6b286-dd1a-4a72-825d-6e4e26c394d9"` |

_20 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `GET /api/v1/products/prod_tail` | 100/100 | 2.54 → 2.54 | 2.81 → 2.81 | -0.00 | 4690.5 | 0.45024 | no |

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
