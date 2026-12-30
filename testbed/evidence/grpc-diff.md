# WireTwin Semantic Regression Report

- **Session**: `grpc` (sess_f995eca22ec9142a)
- **Target A (baseline)**: `http://127.0.0.1:19128`
- **Target B (candidate)**: `http://127.0.0.1:19129`
- **Rounds**: 3 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T13:33:09Z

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
| Noise-classified differences masked | 11 |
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
| `[NOISE MASKED]` | #1 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"4181e363-c32c-402e-8f22-99f9ce83017a"` | `"fd5467bd-759b-4957-838e-64932740537d"` |
| `[NOISE MASKED]` | #1 `POST /approval.ApprovalService/GetApproval` | `$.updated_at` | `"2026-12-30T13:33:09.8817903Z"` | `"2026-12-30T13:33:09.8828255Z"` |
| `[NOISE MASKED]` | #2 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"eb7cc15e-acf5-405d-b6b3-be05ff03a885"` | `"8393de6f-e13e-4a0d-865d-6e0d6ebb12a8"` |
| `[NOISE MASKED]` | #3 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"6f8cd975-b30b-42d7-9da5-233d352a0f80"` | `"a2e36180-d74f-4d06-8cac-9d50ec4341cb"` |
| `[NOISE MASKED]` | #4 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"25df0b93-6e07-4480-9ec2-65e782c082f9"` | `"ab84213d-6696-4e4b-bebc-640a3391f586"` |
| `[NOISE MASKED]` | #4 `POST /approval.ApprovalService/GetApproval` | `$.updated_at` | `"2026-12-30T13:33:09.8838611Z"` | `"2026-12-30T13:33:09.8843773Z"` |
| `[NOISE MASKED]` | #5 `POST /approval.ApprovalService/CreateApproval` | `$.trace_id` | `"e61dd8c5-47ec-4e8c-9913-f3b85b425b2b"` | `"53361d85-110c-4484-8353-5b8b8690fafa"` |
| `[NOISE MASKED]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[0].trace_id` | `"29c3904b-6af6-4adc-8bcc-f8553c4e4ec7"` | `"eaf2d534-4c9d-4e9f-aff3-1b0329858fad"` |
| `[NOISE MASKED]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[0].updated_at` | `"2026-12-30T13:33:09.8843773Z"` | `"2026-12-30T13:33:09.8848877Z"` |
| `[NOISE MASKED]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[1].trace_id` | `"f93fb5ed-0bca-405a-8e5c-406d296da30e"` | `"9e7099db-0dfd-4c67-ab2c-adfbe6dd319c"` |
| `[NOISE MASKED]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[1].updated_at` | `"2026-12-30T13:33:09.8843773Z"` | `"2026-12-30T13:33:09.8848877Z"` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /approval.ApprovalService/GetApproval` | 12/12 | 0.00 → 0.00 | 1.90 → 0.76 | -1.14 | 54.0 | 0.20845 | no |

## Classified Noise Fields

- `$.trace_id` — volatile key name (regex/keyword, confidence 0.95, samples=21, distinct=21)
- `$.updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=21, distinct=10)

Dynamic headers: `date`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
