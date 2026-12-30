# WireTwin Semantic Regression Report

- **Session**: `noise-self` (sess_92a1e05d51fd087c)
- **Target A (baseline)**: `http://127.0.0.1:19112`
- **Target B (candidate)**: `http://127.0.0.1:19112`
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
| Noise-classified differences masked | 78 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635331754` | `1798635331757` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"56bf6cc5-b29b-4fc9-aee4-ad392fd5c28c"` | `"358ec0e3-d8f8-4ed6-a9fe-1f4ba4d5c4bc"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T12:55:31.754107Z"` | `"2026-12-30T12:55:31.7571937Z"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"6f1d02f4-d1ff-45ff-9741-3edcc13d5678"` | `"1eb628c5-5fed-454e-83ad-e445dafc4f77"` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"30369ec3-edfc-49e7-935a-032bdc7a6770\""]` | `["\"081f8ca0-b1ed-476f-af1d-3cf713d1bb75\""]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["20914995-8439-4d78-a8c0-66077de41d98"]` | `["5b23e3eb-8e37-44bc-8d9b-1a839ad48bed"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.35"]` | `["0.25"]` |
| `[NOISE MASKED]` | #1 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["161561b1-2cc1-454a-a08f-85dbc9e07c3c"]` | `["981895d0-a20a-45bf-99cc-f5632d29566a"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635331759` | `1798635331762` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"6b59faef-6455-42a9-a759-5f01ece62f0e"` | `"85b95e0f-41ef-496f-82b1-8e6cd5811698"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T12:55:31.7595343Z"` | `"2026-12-30T12:55:31.7620614Z"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"63f53d48-ad16-4399-84bf-e9c7c1dbe590"` | `"40de1885-999b-446f-b29f-d071bce95d4f"` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"71f15996-dce8-45bd-8541-7b2f9da634dd\""]` | `["\"15cb3777-73b4-45c6-9d64-56059af07a08\""]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["912ae44c-53c8-4fce-829f-5e539aa1c2fb"]` | `["13b01654-7f7d-4f26-acbb-3182de3fe865"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.35"]` |
| `[NOISE MASKED]` | #2 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["46422096-cdf2-4118-a5ca-f5105e398497"]` | `["662870c7-5255-4fa2-91aa-1dc2a9bcf27d"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635331764` | `1798635331767` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"b1206816-428c-4474-952c-0c519c723907"` | `"164476b8-3d60-4aca-87d6-89826ab58fa4"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T12:55:31.7646108Z"` | `"2026-12-30T12:55:31.7671277Z"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"d16c2ba0-81e3-4118-993c-f0080d0b32a2"` | `"57333460-17a9-465d-b5ff-d9ff25bddcb2"` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"4eecbc4a-0cc9-4790-9f92-a7088efec567\""]` | `["\"4ac03f95-f92e-441a-aea1-19035b5a4a8f\""]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["4beeac93-5241-4174-bb4d-48979aff9e63"]` | `["96fbbce5-fd72-419b-8183-34cf9fd7b0f9"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.15"]` | `["0.25"]` |
| `[NOISE MASKED]` | #3 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["8cb6f8a2-62bb-41b4-8faa-d720535923d5"]` | `["c7dbe7ce-9258-404f-a027-03605a0bba3d"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635331769` | `1798635331772` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"6e80daba-629e-417c-b127-5e0d840e236c"` | `"05c697e0-fadd-4bfe-93c8-4134f20b9816"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T12:55:31.7696639Z"` | `"2026-12-30T12:55:31.7722141Z"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"7d6a453f-f273-4415-9f0e-7f419eda8fe6"` | `"e0944d79-b285-44c0-bb90-4c736892401f"` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"625b4727-7e50-42dd-a6bc-ef4878e5d3b6\""]` | `["\"982220a5-6fa9-4cb7-aced-68ca77940cd9\""]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["b4af459f-bb73-48e0-9bf2-7e4ebd971c0a"]` | `["34ab7057-6395-428b-a60a-0a89d149b4cd"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.45"]` | `["0.25"]` |
| `[NOISE MASKED]` | #4 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["8a5b44e1-23fb-40c5-a53f-4455a4ed3079"]` | `["43bf9208-9d58-4233-8d3a-8566bea30329"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635331774` | `1798635331777` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"b880be95-cbdd-4a72-8c2b-60409ca967ff"` | `"9a364daa-75e3-4596-a02f-d7280589738c"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T12:55:31.7749713Z"` | `"2026-12-30T12:55:31.7774885Z"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"c4cf4fdc-5f94-403d-bc34-e81bd3664748"` | `"96590916-f2f6-4554-b4ff-51d0bfb04503"` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"7f3dc73e-cb90-4897-b41e-a9730e128d63\""]` | `["\"7b094592-b95c-48c4-a613-70eafbca054b\""]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["8706156d-ad4a-45d2-b646-ca2eac5407c9"]` | `["090b205e-39f2-4810-a43a-b77f992f9826"]` |
| `[NOISE MASKED]` | #5 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["44640038-e521-484a-9d62-5cd33fc151a7"]` | `["de0591f3-5864-429a-9ef3-3263d8a6c2ef"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635331780` | `1798635331782` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"c6ed9e12-00c7-40bd-9bd1-a55ca351a1b1"` | `"8270950f-5e18-4909-b918-b579bd0044f4"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T12:55:31.7800041Z"` | `"2026-12-30T12:55:31.7827007Z"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"c311df10-a094-476b-b168-aab67390c49b"` | `"aa11bc2d-2b1b-496b-8aed-e1fb2c8d05f0"` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"cbaf16e9-62a8-4f2c-b427-ebe3be4ffbe0\""]` | `["\"0484909d-be9c-4a6a-866c-1b83b35a64a2\""]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["7348e430-13fd-4bb5-b469-b4f5fb6547f6"]` | `["a8b521d0-81f3-4255-aeea-5326f641a6e6"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.45"]` |
| `[NOISE MASKED]` | #6 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["2a13aca4-2e0f-4746-9385-664dff28d17e"]` | `["1dae7981-4789-4b13-bbf0-7c9656b6e16f"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635331785` | `1798635331788` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"6b9b3846-b080-4f75-953b-667b4ff18523"` | `"13f6b269-ec3c-435d-9ee4-528e2290f907"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T12:55:31.7852137Z"` | `"2026-12-30T12:55:31.7880503Z"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"2d824375-a15c-4d89-8a5e-701c36c03a9b"` | `"193450ca-affe-4236-8149-71dac05d97d2"` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"c378701f-9f09-4ad2-b459-acc7ea05225a\""]` | `["\"4de00fa8-2fb0-4a16-ba75-82164310b18a\""]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Request-Id` | `["49b7db4f-d37e-42f5-bef3-52758da26399"]` | `["0d284dd6-6a6f-475b-b6fa-d975c78bc06a"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Runtime` | `["0.25"]` | `["0.45"]` |
| `[NOISE MASKED]` | #7 `GET /api/v1/products/prod_tail` | `header:X-Trace-Id` | `["c404b000-ed03-4379-82f4-82609426868e"]` | `["0e40e54d-f473-44c7-b0ee-977eca1b5bf7"]` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.epoch_ms` | `1798635331791` | `1798635331793` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.request_id` | `"4c95ffee-9b22-4525-9d27-30819bdf17a4"` | `"a767405b-b8b1-429f-b69a-50dd17fa1243"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.timestamp` | `"2026-12-30T12:55:31.7912212Z"` | `"2026-12-30T12:55:31.793736Z"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `$.meta.trace_id` | `"2852ac1a-86d4-4a60-b5aa-c79bd85e3b76"` | `"9d983579-2907-4ebd-a0eb-aab98f4626ae"` |
| `[NOISE MASKED]` | #8 `GET /api/v1/products/prod_tail` | `header:Etag` | `["\"2b0ca307-6184-4d1a-8470-cecea9380f71\""]` | `["\"b6be1fd3-f60c-4fa3-a729-02d63bc7f4ee\""]` |

_18 additional masked differences omitted._

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `GET /api/v1/products/prod_tail` | 100/100 | 2.54 → 2.54 | 2.76 → 3.03 | +0.28 | 4795.5 | 0.61816 | no |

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
