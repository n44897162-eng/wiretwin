# WireTwin Semantic Regression Report

- **Session**: `grpc` (sess_b616bd93168adbc3)
- **Target A (baseline)**: `http://127.0.0.1:19128`
- **Target B (candidate)**: `http://127.0.0.1:19129`
- **Rounds**: 3 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-31T04:54:58Z

## Regression Summary

| Metric | Value |
| :--- | ---: |
| Regression health score | **0 / 100** |
| Active regressions | **20** |
| Breaking changes | 20 |
| Type drifts | 0 |
| Schema breaks | 0 |
| Value changes | 20 |
| Status changes | 0 |
| Latency regressions | 0 |
| TTFT regressions | 0 |
| Tool call schema drifts | 0 |
| Finish reason changes | 0 |
| Token inflations | 0 |
| Noise-classified differences masked | 17 |
| CI exit code | `1` |

## Active Regressions

| Badge | Exchange | Field / Scope | A | B | Detail |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `[VALUE CHANGE]` | #1 `POST /approval.ApprovalService/GetApproval` | `$.amount` | `12.5` | `13.5` | numeric value changed: 12.5 → 13.5 |
| `[VALUE CHANGE]` | #1 `POST /approval.ApprovalService/GetApproval` | `$.decision` | `"PENDING"` | `"APPROVED"` | value changed: PENDING → APPROVED |
| `[VALUE CHANGE]` | #2 `POST /approval.ApprovalService/GetApproval` | `$.amount` | `12.5` | `13.5` | numeric value changed: 12.5 → 13.5 |
| `[VALUE CHANGE]` | #2 `POST /approval.ApprovalService/GetApproval` | `$.decision` | `"PENDING"` | `"APPROVED"` | value changed: PENDING → APPROVED |
| `[VALUE CHANGE]` | #3 `POST /approval.ApprovalService/GetApproval` | `$.amount` | `12.5` | `13.5` | numeric value changed: 12.5 → 13.5 |
| `[VALUE CHANGE]` | #3 `POST /approval.ApprovalService/GetApproval` | `$.decision` | `"PENDING"` | `"APPROVED"` | value changed: PENDING → APPROVED |
| `[VALUE CHANGE]` | #4 `POST /approval.ApprovalService/GetApproval` | `$.amount` | `12.5` | `13.5` | numeric value changed: 12.5 → 13.5 |
| `[VALUE CHANGE]` | #4 `POST /approval.ApprovalService/GetApproval` | `$.decision` | `"PENDING"` | `"APPROVED"` | value changed: PENDING → APPROVED |
| `[VALUE CHANGE]` | #5 `POST /approval.ApprovalService/CreateApproval` | `$.amount` | `12.5` | `13.5` | numeric value changed: 12.5 → 13.5 |
| `[VALUE CHANGE]` | #5 `POST /approval.ApprovalService/CreateApproval` | `$.decision` | `"PENDING"` | `"APPROVED"` | value changed: PENDING → APPROVED |
| `[VALUE CHANGE]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[0].amount` | `12.5` | `13.5` | numeric value changed: 12.5 → 13.5 |
| `[VALUE CHANGE]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[0].decision` | `"PENDING"` | `"APPROVED"` | value changed: PENDING → APPROVED |
| `[VALUE CHANGE]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[1].amount` | `12.5` | `13.5` | numeric value changed: 12.5 → 13.5 |
| `[VALUE CHANGE]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[1].decision` | `"APPROVED"` | `"REJECTED"` | value changed: APPROVED → REJECTED |
| `[VALUE CHANGE]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[0].amount` | `12.5` | `13.5` | numeric value changed: 12.5 → 13.5 |
| `[VALUE CHANGE]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[0].decision` | `"APPROVED"` | `"REJECTED"` | value changed: APPROVED → REJECTED |
| `[VALUE CHANGE]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[1].amount` | `12.5` | `13.5` | numeric value changed: 12.5 → 13.5 |
| `[VALUE CHANGE]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[1].decision` | `"APPROVED"` | `"REJECTED"` | value changed: APPROVED → REJECTED |
| `[VALUE CHANGE]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[2].amount` | `12.5` | `13.5` | numeric value changed: 12.5 → 13.5 |
| `[VALUE CHANGE]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[2].decision` | `"APPROVED"` | `"REJECTED"` | value changed: APPROVED → REJECTED |

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"0a62f354-4fb4-4876-9b8e-75b81e72bf14"` | `"53d4812b-3d01-4d55-befa-7481ec60780e"` |
| `[NOISE MASKED]` | #1 `POST /approval.ApprovalService/GetApproval` | `$.updated_at` | `"2026-12-31T04:54:58.4259719Z"` | `"2026-12-31T04:54:58.4270598Z"` |
| `[NOISE MASKED]` | #2 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"e1b8567e-205e-415b-9747-40dba8f94164"` | `"59b946d5-36c2-43a2-a2da-50640bb681b0"` |
| `[NOISE MASKED]` | #3 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"e652a50d-0ab5-437a-af5c-30d920766f12"` | `"5a6fde6c-66d5-4713-ba18-682942a7680f"` |
| `[NOISE MASKED]` | #4 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"c1cc07c9-adc7-424f-ac6d-7211dd8856e2"` | `"8930a4e5-b1f4-4945-931b-74d5a87fc62e"` |
| `[NOISE MASKED]` | #4 `POST /approval.ApprovalService/GetApproval` | `$.updated_at` | `"2026-12-31T04:54:58.4280912Z"` | `"2026-12-31T04:54:58.4286072Z"` |
| `[NOISE MASKED]` | #5 `POST /approval.ApprovalService/CreateApproval` | `$.trace_id` | `"a0e54200-2e26-4d16-9ca5-5746db2278d4"` | `"e9dd46a3-9f4c-4851-8521-2140240a83af"` |
| `[NOISE MASKED]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[0].trace_id` | `"e3b3782e-5532-4adf-9273-d65e1bb3d26e"` | `"7b3bbd6f-924f-40cf-8615-d5a1221ad71c"` |
| `[NOISE MASKED]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[0].updated_at` | `"2026-12-31T04:54:58.4291204Z"` | `"2026-12-31T04:54:58.4296336Z"` |
| `[NOISE MASKED]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[1].trace_id` | `"12b250ad-9d72-4210-81c9-412d1f362a3f"` | `"c28d870e-31d7-413c-892e-5cf3f51bf613"` |
| `[NOISE MASKED]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[1].updated_at` | `"2026-12-31T04:54:58.4291204Z"` | `"2026-12-31T04:54:58.4296336Z"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[0].trace_id` | `"f04327f3-9dd3-4e28-b47f-df420f555f97"` | `"efb758e2-ac96-4e2e-ba4e-673e8e427884"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[0].updated_at` | `"2026-12-31T04:54:58.4296336Z"` | `"2026-12-31T04:54:58.4371974Z"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[1].trace_id` | `"7e161dc9-5f3f-4e31-98f1-211a2910ea97"` | `"cd0ffe32-58d4-47ad-ad54-d4457025e150"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[1].updated_at` | `"2026-12-31T04:54:58.4321581Z"` | `"2026-12-31T04:54:58.4397431Z"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[2].trace_id` | `"2f9db95d-d909-4a38-b9fb-974a31e30853"` | `"abe12b14-4674-4e63-a4a5-d9c9644defd5"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[2].updated_at` | `"2026-12-31T04:54:58.4346761Z"` | `"2026-12-31T04:54:58.4418202Z"` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /approval.ApprovalService/GetApproval` | 12/12 | 0.00 → 0.51 | 2.16 → 0.76 | -1.41 | 63.0 | 0.59272 | no |

## Classified Noise Fields

- `$.trace_id` — volatile key name (regex/keyword, confidence 0.95, samples=30, distinct=30)
- `$.updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=30, distinct=23)

Dynamic headers: `date`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
