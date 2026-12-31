# WireTwin Semantic Regression Report

- **Session**: `grpc` (sess_958e24180af05fc8)
- **Target A (baseline)**: `http://127.0.0.1:19128`
- **Target B (candidate)**: `http://127.0.0.1:19129`
- **Rounds**: 3 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-31T02:18:53Z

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
| `[NOISE MASKED]` | #1 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"f10fa551-483e-4672-832b-c3c2c4b83c03"` | `"20cd2614-d0bb-4f6d-b6fb-1ce65362a3d8"` |
| `[NOISE MASKED]` | #1 `POST /approval.ApprovalService/GetApproval` | `$.updated_at` | `"2026-12-31T02:18:53.4497961Z"` | `"2026-12-31T02:18:53.4513506Z"` |
| `[NOISE MASKED]` | #2 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"e168a8e5-f677-4986-b689-db259fa045c3"` | `"9dbe16df-9417-420e-addb-8dfc6edee8df"` |
| `[NOISE MASKED]` | #2 `POST /approval.ApprovalService/GetApproval` | `$.updated_at` | `"2026-12-31T02:18:53.4513506Z"` | `"2026-12-31T02:18:53.4518728Z"` |
| `[NOISE MASKED]` | #3 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"5b98c112-7a00-483d-ac60-f67bc2a67117"` | `"978062c7-bcc5-428f-9a09-f0e89ae6b6b9"` |
| `[NOISE MASKED]` | #3 `POST /approval.ApprovalService/GetApproval` | `$.updated_at` | `"2026-12-31T02:18:53.4518728Z"` | `"2026-12-31T02:18:53.4523893Z"` |
| `[NOISE MASKED]` | #4 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"34ff1d46-0df4-4925-87c5-f1a4e8fed28c"` | `"08892bc6-b14c-4e32-8608-ff421c4b4ec9"` |
| `[NOISE MASKED]` | #4 `POST /approval.ApprovalService/GetApproval` | `$.updated_at` | `"2026-12-31T02:18:53.4523893Z"` | `"2026-12-31T02:18:53.4529104Z"` |
| `[NOISE MASKED]` | #5 `POST /approval.ApprovalService/CreateApproval` | `$.trace_id` | `"50c1725f-72bf-4649-9480-f3a3ad587bcd"` | `"1098097d-d67c-4826-86e7-91afc8ceb456"` |
| `[NOISE MASKED]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[0].trace_id` | `"6fd6e258-1b58-498e-abed-42fcb305da17"` | `"f279af33-d0b8-44fa-bf4d-bb0103bcc64b"` |
| `[NOISE MASKED]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[1].trace_id` | `"69e9728f-6fbf-46e0-8be0-d03451656736"` | `"944e13e5-370c-4269-907d-05081f6fe3bf"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[0].trace_id` | `"4d707f46-e2be-4788-a4af-50aba81e4708"` | `"48f74715-51f4-444a-b31b-416a51ce19ef"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[0].updated_at` | `"2026-12-31T02:18:53.4539363Z"` | `"2026-12-31T02:18:53.4606661Z"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[1].trace_id` | `"06607d7d-9781-496f-a6ac-8a8d976ec1c2"` | `"2c2445bf-5742-4bc9-822a-b29c24e2db90"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[1].updated_at` | `"2026-12-31T02:18:53.4564572Z"` | `"2026-12-31T02:18:53.4632653Z"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[2].trace_id` | `"e8a75576-0551-4e6f-bcdc-05307b3277bc"` | `"35731b5b-a965-4b9c-bbb4-72de431e7cdf"` |
| `[NOISE MASKED]` | #7 `POST /approval.ApprovalService/Chat` | `$.grpc.frames[2].updated_at` | `"2026-12-31T02:18:53.4585972Z"` | `"2026-12-31T02:18:53.4653803Z"` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /approval.ApprovalService/GetApproval` | 12/12 | 0.00 → 0.26 | 2.12 → 0.76 | -1.35 | 67.0 | 0.77704 | no |

## Classified Noise Fields

- `$.trace_id` — volatile key name (regex/keyword, confidence 0.95, samples=30, distinct=30)
- `$.updated_at` — volatile key name (regex/keyword, confidence 0.95, samples=30, distinct=26)

Dynamic headers: `date`

## Methodology Notes

- SSE comparison recombines logical delta text; different chunk boundaries with identical text and metadata produce no regression.
- Latency regression requires Mann-Whitney U p < 0.05 and P95 delta >= threshold.
- Generated resource IDs are mapped per round and normalized before semantic comparison.
- Noise-classified differences are masked unless overridden by a strong rule; ignore/strong rules are applied live.

---
_Generated by WireTwin · deterministic seed-driven chaos & statistical semantic diff_
