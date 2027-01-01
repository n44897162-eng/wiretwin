# WireTwin Semantic Regression Report

- **Session**: `grpc` (sess_929bf3363ba6458e)
- **Target A (baseline)**: `http://127.0.0.1:19128`
- **Target B (candidate)**: `http://127.0.0.1:19129`
- **Rounds**: 3 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2027-01-01T04:19:38Z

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
| Noise-classified differences masked | 15 |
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
| `[NOISE MASKED]` | #1 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"9b8b95f9-2aa4-433a-82c8-e7146826fb53"` | `"f6968dac-f216-4535-882e-9e4b708ae7fb"` |
| `[NOISE MASKED]` | #1 `POST /approval.ApprovalService/GetApproval` | `$.updated_at` | `"2027-01-01T04:19:38.4963154Z"` | `"2027-01-01T04:19:38.4973456Z"` |
| `[NOISE MASKED]` | #2 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"9dee8dd5-04a3-419b-a056-3f85e4027f7e"` | `"3b776024-2d96-4403-a517-407011da2eab"` |
| `[NOISE MASKED]` | #3 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"41edd41a-4e58-4899-ad52-dab1379f8cfc"` | `"79fa370a-d9e5-4475-9dd4-091c6b31ad21"` |
| `[NOISE MASKED]` | #3 `POST /approval.ApprovalService/GetApproval` | `$.updated_at` | `"2027-01-01T04:19:38.4978838Z"` | `"2027-01-01T04:19:38.4983947Z"` |
| `[NOISE MASKED]` | #4 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"bc84aa3d-56fe-4465-854e-dc1ccdb4498f"` | `"7e4411b6-8c50-46b0-beb7-5c9283144376"` |
| `[NOISE MASKED]` | #5 `POST /approval.ApprovalService/CreateApproval` | `$.trace_id` | `"ce2f4fa1-5f1a-44ed-ad8d-a44623ce4a63"` | `"48723ade-d813-4121-a7d4-0941b22c0251"` |
| `[NOISE MASKED]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[0].trace_id` | `"1c0cf6fe-d56d-435c-b04f-ddb4a1350bcb"` | `"b2206857-977f-4c1b-af92-45d724848618"` |
| `[NOISE MASKED]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[1].trace_id` | `"c4f4dd4e-4eb9-4f75-8ced-f5cf1e89b6f1"` | `"14e9c66f-3fdb-44a6-873e-cd982872aee2"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[0].trace_id` | `"aad89683-3350-4904-902e-7995189bc621"` | `"994c7593-36bb-48c6-9f8d-57e3c8f3ba9f"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[0].updated_at` | `"2027-01-01T04:19:38.4994178Z"` | `"2027-01-01T04:19:38.5065976Z"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[1].trace_id` | `"5f0dd6d3-7a7f-4836-879d-8fb449e4ca40"` | `"068753a8-8a43-4628-9b35-36a41c6973e9"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[1].updated_at` | `"2027-01-01T04:19:38.5019605Z"` | `"2027-01-01T04:19:38.5091742Z"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[2].trace_id` | `"ebd24811-f573-465c-ba16-37fea19eb4c1"` | `"e662ec2a-38cc-4fd3-be40-24b600acd727"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[2].updated_at` | `"2027-01-01T04:19:38.5045167Z"` | `"2027-01-01T04:19:38.5116993Z"` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /approval.ApprovalService/GetApproval` | 12/12 | 0.51 → 0.00 | 1.91 → 0.53 | -1.38 | 52.5 | 0.24097 | no |

## Classified Noise Fields

- `$.trace_id` — volatile key name (regex/keyword, confidence 0.95, samples=30, distinct=30)
- `$.updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=30, distinct=22)

Dynamic headers: `date`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
