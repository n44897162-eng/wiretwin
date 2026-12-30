# WireTwin Semantic Regression Report

- **Session**: `noise-self` (sess_8da3c735175f5b7f)
- **Target A (baseline)**: `http://127.0.0.1:19112`
- **Target B (candidate)**: `http://127.0.0.1:19112`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T13:02:24Z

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
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635743767` | `1798635743770` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"73f33fa8-a6a3-4cc8-956d-5a97498e2973"` | `"c3e407f4-9f2e-4c9a-882e-ff3d1bafd57f"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:02:23.7677004Z"` | `"2026-12-30T13:02:23.7707399Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"8a30751b-ef52-473d-9369-2373283c1407"` | `"4b9eb4d4-d994-420e-a90d-faaacaf50996"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"0dc521eb-d3e7-414d-bbdf-2bde5bf4aa1a\""]` | `["\"a6e5bb13-d3b1-4c56-acc5-3126e5259dc6\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["98fe203c-8157-497e-8a41-ad0e8165e749"]` | `["6a7e04bf-ba03-468f-8ecb-7f8ab2216c5d"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.45"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["b2477450-eeb8-48eb-82a8-c6f163cd88b1"]` | `["1b0e0be8-901a-4f29-9eec-de005a01f6ce"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635743773` | `1798635743776` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"0d614905-e7a3-420e-9de5-cca9de5194ab"` | `"403b2c7e-5fbd-4e4a-8cf1-f6df172cb73f"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:02:23.7734798Z"` | `"2026-12-30T13:02:23.776102Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"6196eda5-63bb-46c5-8929-f7563d7b85f2"` | `"a446b508-d4a8-461b-a011-65fa3c1c4270"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"f1611874-fbd2-4767-8dad-445487442131\""]` | `["\"ffe86a49-96b2-4a04-99f2-83c3222f196d\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["d5bcdf22-3708-411a-b483-e5a57a70adc6"]` | `["39bee7a4-e436-4ce0-986b-f6e39b7e2ac0"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.15"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["7e2035af-75de-48a4-85be-b06324749529"]` | `["c32c4197-4a04-42b8-b5ef-ba99294eb542"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635743778` | `1798635743781` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"b6ed680c-3d37-4cbe-a894-22de6ec730c8"` | `"2740dd09-7260-4c24-8025-f2b6ec0bd31e"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:02:23.7786849Z"` | `"2026-12-30T13:02:23.7813328Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"5e43b029-a6f4-47d3-8a1e-5f6474dce0dc"` | `"5273c47b-2b6e-43a1-a268-4ff6cd4347bf"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"5fe595ee-b3c4-426b-97d0-283d3b8d72f5\""]` | `["\"4663eac6-4cfd-45e0-b826-b8c4ca5b7ca6\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["e8a36376-8be8-4288-8ac5-37c041d198a2"]` | `["4f7e4c39-e1fd-4cf1-ae98-6eec7e555302"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.15"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["30391336-9968-47a5-b60a-697c8b21085c"]` | `["b33298c0-9ccb-4cb4-8dbc-efe66729f7d8"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635743783` | `1798635743786` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"43eb4821-cd41-4129-a4a5-8d4d6369e65c"` | `"4e8511ee-91e4-494b-a10e-44be1d7b882a"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:02:23.7835724Z"` | `"2026-12-30T13:02:23.786162Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"85c9ca16-97b4-47ab-8bdc-9b03eb29c526"` | `"77ef3867-fab1-4288-8932-b838aa82f459"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"76e58724-1669-4ced-8121-76d47f8a59fe\""]` | `["\"0e2c5eb1-ca51-4ce3-ac8f-853facffd0bc\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["8b540f9d-c12f-411f-825e-25bd759949b1"]` | `["14c8278f-04c6-488c-b36e-9c35e1a0fe5e"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["bd38ef64-a828-4578-97d2-c9429439d596"]` | `["8efda39d-6169-433c-a85b-1bcb5aaf0b02"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635743788` | `1798635743791` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"25a3ea55-4ef3-4b6e-af2e-6f9c3369fb63"` | `"6653728d-daba-458c-bf15-c19ace7af6f8"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:02:23.7889469Z"` | `"2026-12-30T13:02:23.7916726Z"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"9848928b-8904-4ba4-bfd5-ddacf8a151a9"` | `"ddac5ec4-7800-4e1d-8307-3daf0d949ca1"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"734abdeb-c843-4894-a28d-b7bc1b16a36c\""]` | `["\"812b489b-dd73-41e5-ad4b-7c205a07a85a\""]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["8d0a6bb8-7841-461f-953b-f81cf0af353c"]` | `["2a117574-944a-4eea-9727-54d35e309b7a"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.35"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["1d906be9-c88f-46b7-aaf6-63249a5b6c69"]` | `["86a61799-1c33-402c-b698-ee18e8ff78c8"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635743794` | `1798635743797` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"99c4d4e2-49eb-42b1-b801-5b823de2cd14"` | `"4f7bc1a6-dc39-4be0-8e78-ffdbc14fa9ad"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:02:23.7943218Z"` | `"2026-12-30T13:02:23.7972046Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"7473f19f-14f4-4991-80af-d3762a39f183"` | `"7e786bcd-17fa-48b1-a94b-877dadaa07e0"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"e3915fbb-2565-468f-990b-95c50364cab0\""]` | `["\"dc254d54-5ffb-4e1b-b28f-a50e89e4d02e\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["1d4a19b9-c258-48ad-8ff7-a407aad1afa2"]` | `["80edce8b-71e0-46e5-8b41-4da56fd8ddc8"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["982c95dd-5b0e-404e-9588-ff9725cdcd1b"]` | `["a2e924cd-b9a8-4a41-9f82-ffd55b28698e"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635743799` | `1798635743802` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"cf096143-9b30-460a-aae0-2fb473e0c467"` | `"b358cd9a-d737-4b25-81d6-69ea6ac36fff"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:02:23.7999562Z"` | `"2026-12-30T13:02:23.8028971Z"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"203c4e65-f1aa-49b5-a317-893150e70574"` | `"2aa10599-ba11-49e1-847c-2b28ecb1f202"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"f56c67eb-7784-4834-9f9e-e24ab88b879f\""]` | `["\"86978778-3953-493e-89ce-8a23d76c359d\""]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["c1a2f9cb-6a41-4e02-871c-624f5db0bd51"]` | `["6fd71a5d-f3df-4e53-86c2-3db159de2a38"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.45"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["4d52992c-6976-473f-90d7-f518839e2984"]` | `["4752f68a-dcbc-4510-a165-f408b87c804d"]` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635743805` | `1798635743808` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"2da3d867-37c0-4df2-bb3a-dd1b7a152f70"` | `"412c46bc-d7a0-40f5-9e88-8312ca32f3a6"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T13:02:23.805637Z"` | `"2026-12-30T13:02:23.80819Z"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"5bb59aca-4b6c-42de-8b40-73242e9cb955"` | `"9cba7cc5-f7ea-4e5f-8de2-bc8ed1177754"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"1017a3cd-fa2a-492e-b071-b2cf7d7f4ea4\""]` | `["\"3e9c25d6-6549-4ffb-b3f0-7a6ae04612eb\""]` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["79cf14c7-1b81-4a8f-b996-42afb75d020f"]` | `["c1588f6c-8965-4d5b-abde-fd5625a285e4"]` |

_18 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `GET /api/v1/products/prod_tail` | 100/100 | 2.55 → 2.54 | 2.89 → 2.88 | -0.01 | 4679.5 | 0.43428 | no |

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
