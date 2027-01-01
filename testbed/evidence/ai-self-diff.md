# WireTwin Semantic Regression Report

- **Session**: `ai` (sess_2d8d18da0d778cfc)
- **Target A (baseline)**: `http://127.0.0.1:19116`
- **Target B (candidate)**: `http://127.0.0.1:19117`
- **Rounds**: 10 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2027-01-01T04:19:32Z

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
| Noise-classified differences masked | 20 |
| CI exit code | `0` |

## Active Regressions

No active regressions detected. All semantic checks passed.

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-bfc05c8d-18fc-46c4-901a-a70cb302f20a"` | `"chatcmpl-d3e70bb2-2849-4c94-a79b-60beb5e80a5a"` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:Etag` | `["\"1e64db3b-f817-46e4-88c4-db76f6646991\""]` | `["\"e54c39f7-84bb-49c3-a577-ba14ce5bda95\""]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Request-Id` | `["5c796bc7-d1d1-487e-bf94-699bedc8cd77"]` | `["52f463e7-af64-431f-82c0-cf3efc42e3fa"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.20"]` | `["0.50"]` |
| `[NOISE MASKED]` | #1 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["f6eb6768-1b29-4a58-a11e-f4aba2d3fc69"]` | `["c16d31de-a5c7-431f-9add-6a27e9fab3e3"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-52db0bdf-8960-4902-9429-5356f374688e"` | `"chatcmpl-70c0c2b8-fa11-4ce6-9091-c424738d49cc"` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:Etag` | `["\"e4bda9b3-2a35-45cc-b4ca-233884d07802\""]` | `["\"3c9f8725-58b6-49dd-99b4-2b6196700f88\""]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Request-Id` | `["e9ff5d3a-1045-4c11-92de-542866b181c0"]` | `["ae02e961-3a6c-41f3-8c11-8e5e7d0bb9b1"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.60"]` | `["0.50"]` |
| `[NOISE MASKED]` | #2 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["e02c3713-237f-4ebc-b82d-26b22f9bcd51"]` | `["3320b4fa-8f93-49ab-9cd0-073eb1a78e3e"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-0c6cf487-9a2b-45a2-89de-e0eb0a30ad93"` | `"chatcmpl-d8688c90-635c-4488-b36d-9af08774d388"` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:Etag` | `["\"b39b67e7-ca9f-4e76-aebd-de7328fef550\""]` | `["\"d0b6f479-2469-4aff-b0bf-c66f25fd2a28\""]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Request-Id` | `["9bee135a-0d06-4a1a-936a-bb3279987fcf"]` | `["d25dd842-9df7-47f6-b1c0-7132fc7cc76e"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.50"]` | `["0.40"]` |
| `[NOISE MASKED]` | #3 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["f3ba074b-5ffc-471e-a38c-4a96d8de9506"]` | `["d9f6e1b3-771b-4702-9c0d-9a4f2a6863f9"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `$.sse[*].id` | `"chatcmpl-23b5d912-e381-40f6-bcfa-bcb8b1533991"` | `"chatcmpl-70202c0a-0c1d-4bcf-92dd-382fff9ac09e"` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:Etag` | `["\"0e980af6-42b6-49a3-b23c-9a2a5cd8ae77\""]` | `["\"8b3cfa37-42b3-43f2-acc1-46df0fb75e31\""]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Request-Id` | `["ab8f5302-041f-4ee6-b790-b3f40d23c92d"]` | `["56a239d8-be7f-4f7f-b662-db35144c9a0b"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Runtime` | `["0.40"]` | `["0.30"]` |
| `[NOISE MASKED]` | #4 `POST /v1/chat/completions` | `header:X-Trace-Id` | `["fe27d185-5f45-491b-8e84-c90236361496"]` | `["a153f551-691a-4cb6-a32b-44e771ec3389"]` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /v1/chat/completions` | 40/40 | 27.56 → 27.57 | 28.16 → 28.50 | +0.34 | 768.0 | 0.76181 | no |
| ttft | template | `POST /v1/chat/completions` | 40/40 | 6.63 → 6.65 | 6.93 → 7.10 | +0.17 | 654.5 | 0.16293 | no |

## Classified Noise Fields

- `$.sse[*].created` — volatile key name (regex/keyword, confidence 0.95, samples=280, distinct=3)
- `$.sse[*].id` — uuid pattern (regex/keyword, confidence 0.95, samples=280, distinct=40)

Dynamic headers: `date`, `etag`, `x-request-id`, `x-runtime`, `x-trace-id`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
