# WireTwin Semantic Regression Report

- **Session**: `grpc` (sess_66606b17453c5688)
- **Target A (baseline)**: `http://127.0.0.1:19128`
- **Target B (candidate)**: `http://127.0.0.1:19129`
- **Rounds**: 3 · **Latency threshold**: 20.0 ms · **TTFT threshold**: 20.0 ms · **p < 0.05**
- **Generated**: 2026-12-30T12:55:41Z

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
| Noise-classified differences masked | 10 |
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
| `[NOISE MASKED]` | #1 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"734f0b52-7ee1-46ad-87c2-5db38353ff77"` | `"f49ea534-a61b-4e0f-b786-ccf813804940"` |
| `[NOISE MASKED]` | #1 `POST /approval.ApprovalService/GetApproval` | `$.updated_at` | `"2026-12-30T12:55:41.7116012Z"` | `"2026-12-30T12:55:41.7121264Z"` |
| `[NOISE MASKED]` | #2 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"1e60710d-90f9-469d-b64c-304122cb41cc"` | `"61470ac5-c2b9-448a-8853-40bdca76b4b3"` |
| `[NOISE MASKED]` | #3 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"3aa499a8-52a2-4765-b405-01764dd63a23"` | `"a394550e-b2e3-40d8-8288-60b8e221e7c2"` |
| `[NOISE MASKED]` | #3 `POST /approval.ApprovalService/GetApproval` | `$.updated_at` | `"2026-12-30T12:55:41.7126456Z"` | `"2026-12-30T12:55:41.7131839Z"` |
| `[NOISE MASKED]` | #4 `POST /approval.ApprovalService/GetApproval` | `$.trace_id` | `"556d0450-dd63-413c-bf51-6b4ae09f8aae"` | `"a91ed53b-4f03-4c2a-a94c-472afa9a7992"` |
| `[NOISE MASKED]` | #5 `POST /approval.ApprovalService/CreateApproval` | `$.trace_id` | `"d32ca31d-f14a-484f-b5db-9c5dd1909ff3"` | `"20537058-e846-4858-80ee-3452786ee421"` |
| `[NOISE MASKED]` | #5 `POST /approval.ApprovalService/CreateApproval` | `$.updated_at` | `"2026-12-30T12:55:41.7131839Z"` | `"2026-12-30T12:55:41.713697Z"` |
| `[NOISE MASKED]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[0].trace_id` | `"8cdc48c9-dd1e-4433-832c-6fcf0804420c"` | `"460f5600-5110-4996-b400-12eb266149d1"` |
| `[NOISE MASKED]` | #6 `POST /approval.ApprovalService/WatchApprovals` | `$.grpc.frames[1].trace_id` | `"3fdac25b-13d8-4c52-bc11-22150c29fd25"` | `"e01a545e-d213-43bb-9e0c-d40c07764c7c"` |

## Latency Significance (Mann-Whitney U)

| Kind | Scope | Endpoint | nA/nB | P50 A→B (ms) | P95 A→B (ms) | ΔP95 | U | p-value | Significant |
| :--- | :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | :--- |
| latency | template | `POST /approval.ApprovalService/GetApproval` | 12/12 | 0.00 → 0.26 | 1.61 → 0.80 | -0.82 | 45.0 | 0.05682 | no |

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
