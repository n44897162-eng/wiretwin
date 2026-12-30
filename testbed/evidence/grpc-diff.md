# WireTwin Semantic Regression Report

- **Session**: `grpc` (sess_7ac83c71f11ecb66)
- **Target A (baseline)**: `http://127.0.0.1:19128`
- **Target B (candidate)**: `http://127.0.0.1:19129`
- **Rounds**: 3 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T13:02:33Z

## Regression Summary

| Metric | Value |
| :--- | ---: |
| Regression health score | **0 / 100** |
| Active regressions | **14** |
| Breaking changes | 14 |
| Type drifts | 0 |
| Schema breaks | 0 |
| Value changes | 14 |
| Status changes | 0 |
| Latency regressions | 0 |
| TTFT regressions | 0 |
| Tool call schema drifts | 0 |
| Finish reason changes | 0 |
| Token inflations | 0 |
| Noise-classified differences masked | 8 |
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

## Noise-Masked Differences (Not Regressions)

| Badge | Exchange | Field / Scope | A | B |
| :--- | :--- | :--- | :--- | :--- |
| `[NOISE MASKED]` | #1 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"5b6d4705-c338-4078-a098-b9b3a670913b"` | `"1a1d17ac-51ab-468f-9139-58a77f942bd2"` |
| `[NOISE MASKED]` | #1 `POST /approval.ApprovalService/GetApproval` | `$.updated_at` | `"2026-12-30T13:02:33.7013106Z"` | `"2026-12-30T13:02:33.7018334Z"` |
| `[NOISE MASKED]` | #2 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"442dfd10-a195-4964-93eb-bc6821f6a51f"` | `"4e187d9a-19f0-4597-aba4-c7da39e00851"` |
| `[NOISE MASKED]` | #3 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"c54e41a4-9d12-4925-971f-cc219c1ee11e"` | `"d03ca7a1-57f1-4fc8-a55f-fe5aa059cc6e"` |
| `[NOISE MASKED]` | #4 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"f2358af3-1027-40c0-949a-525ece876fea"` | `"111c760e-f8b6-44d1-9c5f-f9e4706942aa"` |
| `[NOISE MASKED]` | #5 `POST /approval.ApprovalService/CreateApproval` | `$.trace_id` | `"844e3872-e4a0-4610-9756-396cb272045e"` | `"c0e72dbc-1fe0-42f6-a6d6-50af2a41a140"` |
| `[NOISE MASKED]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[0].trace_id` | `"b8eb146c-1319-468f-8a6d-2ede26d77df6"` | `"a888507a-1ddb-44fb-9323-e53a574bedf6"` |
| `[NOISE MASKED]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[1].trace_id` | `"969072ec-78cc-4275-9f1e-87e01f4de91d"` | `"201780da-a611-4724-9e64-f7276fe4d852"` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /approval.ApprovalService/GetApproval` | 12/12 | 0.00 → 0.00 | 1.91 → 0.56 | -1.35 | 70.0 | 0.91781 | no |

## Classified Noise Fields

- `$.trace_id` — volatile key name (regex/keyword, confidence 0.95, samples=21, distinct=21)
- `$.updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=21, distinct=11)

Dynamic headers: `date`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
