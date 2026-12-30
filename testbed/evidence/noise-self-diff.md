# WireTwin Semantic Regression Report

- **Session**: `noise-self` (sess_8c76e26d0485aade)
- **Target A (baseline)**: `http://127.0.0.1:19112`
- **Target B (candidate)**: `http://127.0.0.1:19112`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T14:35:13Z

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
| Noise-classified differences masked | 79 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798641312887` | `1798641312891` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"fc77c186-a08e-4a63-9164-f1bb77b1cc26"` | `"5daf3d04-55a3-44eb-b7b1-96e41fde28c9"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T14:35:12.8877816Z"` | `"2026-12-30T14:35:12.8913798Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"0ba61c5c-1323-456c-a867-0bf0ddc42285"` | `"29680383-e441-416a-83e5-21e23b593a63"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"4bacd803-5039-4c91-9d9b-207eb2dc4dd3\""]` | `["\"880d2de0-119c-41ff-8210-16202fa3cf2a\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["0ff8f9e8-341d-464b-a9b5-74b06ce26388"]` | `["ce166dcd-fd9e-4f10-9f37-9e8176988af7"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.35"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["68aa5ebc-0370-4c1f-84a8-7aa4c6215d74"]` | `["0217746e-da83-4546-8219-31c342de3166"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798641312893` | `1798641312896` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"0554e9a1-7f49-4512-9573-9d65a2a02e97"` | `"4f644201-ebe9-4b72-963c-8488455da4fb"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T14:35:12.8938068Z"` | `"2026-12-30T14:35:12.8963641Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"0e7f4412-c21a-4678-a317-6738dd487969"` | `"cb952e62-3639-4aee-973c-73dfaadcb194"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"4252fa18-cacc-43dd-b943-4587fb8fa037\""]` | `["\"64dbac4e-55f0-43a8-8a76-b0e91cdc1c2d\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["b4fc9455-d9fc-4ab8-b077-ab505412c447"]` | `["05b7bd39-ac63-435e-b5c9-e30f1d4a4a0f"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.25"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["82ac8bf9-75f0-4267-8bc7-74d2f70b9877"]` | `["2a12a5e7-ae6a-49ff-ac40-470c5ce40016"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798641312899` | `1798641312901` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"8c567a08-eb9e-497c-90b3-d2bb5d638f2f"` | `"02212eb7-831c-40a2-a524-c52ab91df043"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T14:35:12.8994095Z"` | `"2026-12-30T14:35:12.9019863Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"ba237d2d-c6c4-4f6e-9f9b-2f5432d6d5ea"` | `"4852cc57-0ddf-42aa-9d5d-f3b98c53273e"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"031e8aef-e7c0-4642-a115-921a340817ac\""]` | `["\"a7e8f995-4e56-4e06-8c96-595c572ea8af\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["1688a2eb-173a-420f-bc6e-8c40ae5ea9d0"]` | `["70133d73-f7cc-4ede-aa00-f17927716c08"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["50478b43-f1f2-4a58-930e-b9e050f6ec6e"]` | `["fc48d3e0-a0d4-444e-b65a-d5fb6b1ca610"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798641312904` | `1798641312907` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"776f723a-da61-47da-a3f4-7a8ff0361f3a"` | `"3da05c7e-486d-4aff-a1c1-13259e5635c0"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T14:35:12.9045156Z"` | `"2026-12-30T14:35:12.9075506Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"06b11ca4-7f32-4eee-a9b7-8358bc1300bd"` | `"71c93687-e45f-4f3e-93b0-d9d73d0339e9"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"ce9ef171-fc7b-4de5-8817-ed00ba3cbf5a\""]` | `["\"81721025-da41-4f89-883a-c9e193f945ae\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["abafe6bd-ec0f-4faa-8ed8-4a8e29b2dd87"]` | `["de8fbda7-a37e-49fb-ab05-d4ff6163dbad"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.35"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["4e4e0e02-b001-4b90-b357-9408cefe01b9"]` | `["939ed1a0-a05f-45b6-91c4-32e9c213cd65"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798641312910` | `1798641312912` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"8cf5b72b-0563-45d3-93c1-73e2dc552943"` | `"73eada43-1369-430d-bc2e-a855fdecbb53"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T14:35:12.9100708Z"` | `"2026-12-30T14:35:12.9126047Z"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"98eeef28-f1b7-432d-b0b3-03c364130d0a"` | `"7b05d69d-f88b-492d-9783-be1461fecbca"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"31293e94-d594-4ea2-b7b6-147fc2024178\""]` | `["\"8d315541-3b81-4fd2-923b-69e425e4366c\""]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["b15bbb45-449e-4d30-b044-8a1957bc3274"]` | `["1e998f30-9423-4f09-812e-50067d8b00e6"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.45"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["5072ba83-4363-45d5-a68b-20eec93fede2"]` | `["1b25b4f2-a3f7-4265-ac16-fb3f97153d73"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798641312915` | `1798641312918` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"88def23a-b885-4368-8ae2-35a74d1a9a60"` | `"0721b00b-3ce8-4c3e-965f-67cc70dde6ba"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T14:35:12.9152672Z"` | `"2026-12-30T14:35:12.9188619Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"4368d93b-d20c-4ff7-b1f5-9f1ee3cf7edc"` | `"fd28b1bd-5bbf-4397-91b6-650a7e5a2d10"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"498f8e7a-635c-45e9-87f6-c4ddbe089646\""]` | `["\"c4ae2ba2-ed3a-4502-ab44-e71af172012d\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["f940da28-9d1c-4e3e-9c69-e361ba8edf96"]` | `["5fba15ae-03ae-42a4-be32-3684d7499b38"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.45"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["f549a56e-1a45-43ea-911a-cca990f7fe31"]` | `["f0e238ac-a3c1-4402-9e81-47837ed310a2"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798641312921` | `1798641312923` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"21129817-1549-486d-a64d-4172e85e5eb1"` | `"3ef18c39-8b0f-4413-b34b-1f3c3db4fd6d"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T14:35:12.9214228Z"` | `"2026-12-30T14:35:12.9239723Z"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"634dee85-5528-433d-b9bb-689ca38f3fd5"` | `"3976c918-8770-4405-8812-2d34d361a9fd"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"8312f534-a1fe-4f7c-8140-030b298a1d05\""]` | `["\"af26368e-1bc2-4df6-8e81-a8c19b3cc8e9\""]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["4f104d74-5867-482b-8625-1fc266d1f04b"]` | `["f89f3aae-9873-4de8-9689-44eacd05c881"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.45"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["081d574f-1864-4c80-8084-4ae9bf29b841"]` | `["5bf18bb8-cbc2-4229-a2bf-f1fb724f30e5"]` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798641312926` | `1798641312929` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"f7d6a70c-cf3b-494b-8707-3cf8cdc0025f"` | `"17d88838-4a75-459b-a3b7-31085421988a"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T14:35:12.9265237Z"` | `"2026-12-30T14:35:12.9290658Z"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"0371e73c-062d-4e12-9139-36aec4aba6c6"` | `"7b490829-0901-4c5c-80d7-7f65a26bdaba"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"1c90d63a-a067-4d8e-a8cc-9214f3ceaf88\""]` | `["\"4132f90b-5628-47e7-9340-20d15317db00\""]` |

_19 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `GET /api/v1/products/prod_tail` | 100/100 | 2.54 → 2.55 | 3.07 → 3.04 | -0.04 | 4927.0 | 0.85939 | no |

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
