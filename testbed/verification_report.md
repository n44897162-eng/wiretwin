# WireTwin 端到端验证报告

- 生成时间：2026-12-30T08:51:07.281Z
- 运行环境：win32 10.0.26200 (x64) · Node v24.16.0 · Python Python 3.12.4
- 二进制：`wiretwin 1.0.0 (windows/amd64)`
- 证据目录：`testbed/evidence/`；截图目录：`docs/screenshots/`

## 1. 总结

- 3 个靶机（orders / ai / collab）均完成正式录制 → 分析 → v1 vs v2 语义差分 → 导出 → 回放 → Web Studio 全链路验证。
- **12 项埋雷自动检出：12/12**（全部来自真实 v1/v2 靶机运行与正式会话）。
- **动态噪声自比对 0 误报**：专用只读会话 `noise-self.wt` 对同一后端实例连续 10 轮自比对，活跃回归 0，屏蔽噪声 79；orders/ai/collab 全量会话同版本自比对同样 0 回归。
- **导出可执行契约测试**：pytest orders 15 passed / ai 4 passed / collab 1 passed；OpenAPI 3.1 由导出器内置校验；k6 脚本全部通过 `node --check`。
- **回放性能**：`orders.wt` 正式会话上 loadgen 32 并发 5s 实测 **75363 RPS**、errors=0、P50=0.526ms、P95=1.040ms、P99=1.315ms（门禁要求 ≥ 5,000 RPS）。
- **混沌回放**：seed=777 的 40 次请求触发故障类型 chunk_split / long_tail / sse_jitter / status_inject / tcp_cut / utf8_split，热更新成功；同 Seed 5 次逐字节确定性由 Go 测试 `TestChaosTraceDeterminismFiveRuns` 覆盖。
- **Web Studio**：控制台错误 0、页面异常 0、外部 origin 请求 0；截图 21 张；噪声规则 ignore → strong → auto 三态回滚后规则清空且回归数恢复。

## 2. 录制与分析

| 服务 | 会话文件 | 大小 | 请求数 | 端点数 | 因果边 | 噪声字段 | 噪声头 | 分析产物 |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | :--- |
| orders | `testbed/evidence/orders.wt` | 122880 B | 15 | 6 | 61 | 14 | 5 | `testbed/evidence/orders-analysis.json` · `testbed/evidence/orders-analysis.xml` (5 tests, 0 failures) · `testbed/evidence/orders-analysis.sarif` (2 results) |
| ai | `testbed/evidence/ai.wt` | 135168 B | 4 | 1 | 37 | 2 | 5 | `testbed/evidence/ai-analysis.json` · `testbed/evidence/ai-analysis.xml` (5 tests, 0 failures) · `testbed/evidence/ai-analysis.sarif` (1 results) |
| collab | `testbed/evidence/collab.wt` | 86016 B | 1 | 1 | 0 | 0 | 0 | `testbed/evidence/collab-analysis.json` · `testbed/evidence/collab-analysis.xml` (5 tests, 0 failures) · `testbed/evidence/collab-analysis.sarif` (1 results) |

场景驱动输出（节选）：

- **orders**：`orders scenario (v1) OK: 15 exchanges /   product#1 200 /   product#2 200 /   product#3 200 /   product#4 200 /   create ord_1001 201 price=129.5 zip=200000 /   get ord_1001 200 /   pay ord_1001 200 status=paid /   create ord_1002 201 price=99 zip=200000 /   get ord_1002 200 zip=200000 /   cancel ord_1002 200 status=cancelled /   pay-after-cancel ord_1002 409 status=order_cancelled /   create ord_1003 201 price=99 zip=200000 /   create ord_1004 201 price=99 zip=200000 /   create ord_1005 201 price=129.5 zip=200000 /   list 200 items=5 total=5`
- **ai**：`ai scenario (v1) OK: 4 exchanges /   chat "hello-normal" 200 events=8 done=true /   chat "chunk-only" 200 events=8 done=true /   chat "utf8-boundary" 200 events=8 done=true /   chat "done-check" 200 events=8 done=true`
- **collab**：`collab scenario (v1) OK: 7 steps /   welcome user=alice seq=0 /   presence seq=1 /   chat seq=2 text=hello twin /   snapshot binary bytes=153 /   explode error=bad_op /   chat-after-explode seq=3 text=after-explode /   close code=1000`

## 3. 12 项埋雷检出明细

| # | 服务 | 埋入的回归 Bug | 检出 Finding（活跃回归） | 结果 |
| ---: | :--- | :--- | :--- | :--- |
| 1 | orders | 价格字段 float → string 类型漂移 | TYPE_DRIFT $.price — type drift: number → string | ✅ 检出 |
| 2 | orders | 深层嵌套 shipping.zip 偶发丢失 | SCHEMA_BREAK $.shipping.zip — field missing in B | ✅ 检出 |
| 3 | orders | 取消订单后仍允许支付（409 → 200） | STATUS_CHANGE status — status code changed: 409 → 200 | ✅ 检出 |
| 4 | orders | prod_tail 商品 +45ms 尾延迟退化 | LATENCY_INCREASE latency:p95:GET /api/v1/products/prod_tail — P95 latency increased by +45.4ms (A 3.3ms → B 48.7ms, p=0.0000, n=40/40) (Mann-Whitney p=1.44e-14, ΔP95=+45.4ms, n=40/40) | ✅ 检出 |
| 5 | orders | 分页列表漏掉最后一条记录（total 5 → 4 / 元素缺失） | VALUE_CHANGE $.total — numeric value changed: 5 → 4 | ✅ 检出 |
| 6 | ai | SSE 重包语义文本被替换（语义重组比对） | VALUE_CHANGE $.content — recombined SSE logical text differs | ✅ 检出 |
| 7 | ai | 中文多字节 UTF-8 在 chunk 边界被截断乱码 | ENCODING_CORRUPTION stream:utf8 — invalid UTF-8 bytes at SSE chunk boundary (B) | ✅ 检出 |
| 8 | ai | 首字延迟 TTFT 退化 +60ms | TTFT_INCREASE ttft:p95:POST /v1/chat/completions — P95 TTFT increased by +60.3ms (A 7.2ms → B 67.5ms, p=0.0000, n=40/40) (Mann-Whitney p=1.44e-14, ΔTTFT=+60.3ms, n=40/40) | ✅ 检出 |
| 9 | ai | 丢失末尾 data: [DONE] 终止帧 | SCHEMA_BREAK stream:done — SSE terminator `data: [DONE]` missing in B | ✅ 检出 |
| 10 | collab | 广播消息缺失 seq 递增字段 | SCHEMA_BREAK $.ws[1].seq — field missing in B | ✅ 检出 |
| 11 | collab | 特定操作触发异常 Close 1011 | WS_CLOSE_CODE ws:close_code — WebSocket close code changed: 1000 → 1011 | ✅ 检出 |
| 12 | collab | 二进制快照帧 Payload 静默截断 | WS_BINARY_CHANGE ws:messages[3] — binary WebSocket frame truncated: 153 → 137 bytes | ✅ 检出 |

合计：**12/12** 检出。

## 4. 语义差分摘要与噪声零误报自比对

| 服务 | 活跃回归 | 破坏性 | 类型漂移 | Schema 破坏 | 值变更 | 状态码变更 | 延迟退化 | TTFT 退化 | 编码损坏 | 屏蔽噪声 | 健康分 | 退出码 | 差分报告 |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :--- |
| orders | 32 | 24 | 13 | 8 | 2 | 1 | 1 | 0 | 0 | 127 | 0 | 1 | `testbed/evidence/orders-diff.md` · `testbed/evidence/orders-diff.json` · `testbed/evidence/orders-diff.xml` · `testbed/evidence/orders-diff.sarif` |
| ai | 6 | 4 | 0 | 1 | 2 | 0 | 1 | 1 | 1 | 20 | 48 | 1 | `testbed/evidence/ai-diff.md` · `testbed/evidence/ai-diff.json` · `testbed/evidence/ai-diff.xml` · `testbed/evidence/ai-diff.sarif` |
| collab | 5 | 5 | 0 | 3 | 0 | 0 | 0 | 0 | 0 | 9 | 50 | 1 | `testbed/evidence/collab-diff.md` · `testbed/evidence/collab-diff.json` · `testbed/evidence/collab-diff.xml` · `testbed/evidence/collab-diff.sarif` |

CI 导出校验：analysis/diff 的 JUnit XML 与 SARIF 2.1.0 均可被解析；差分退出码为 `1`（检测到回归），自比对退出码为 `0`（无回归）。

| 自比对会话 | 比对方式 | 活跃回归 | 屏蔽噪声 | 退出码 | 证据 |
| :--- | :--- | ---: | ---: | ---: | :--- |
| noise-self | same backend instance, read-only GET /api/v1/products/prod_tail, 10 recorded exchanges × 10 rounds | 0 | 79 | 0 | `testbed/evidence/noise-self-diff.json` · `testbed/evidence/noise-self-diff.md` |
| orders | two isolated fresh v1 instances replaying the same recorded stateful flow | 0 | 113 | 0 | `testbed/evidence/orders-self-diff.json` · `testbed/evidence/orders-self-diff.md` |
| ai | two isolated fresh v1 instances replaying the same recorded stateful flow | 0 | 19 | 0 | `testbed/evidence/ai-self-diff.json` · `testbed/evidence/ai-self-diff.md` |
| collab | two isolated fresh v1 instances replaying the same recorded stateful flow | 0 | 12 | 0 | `testbed/evidence/collab-self-diff.json` · `testbed/evidence/collab-self-diff.md` |

说明：`noise-self.wt` 专门录制只读商品接口 10 次（含随机 UUID `request_id`/`trace_id`、ISO/Unix 时间戳、动态 `ETag`、`X-Request-Id`、`X-Trace-Id`、`X-Runtime`），对**同一后端实例**连续 10 轮自比对，误报严格为 0；`collab` 因 WebSocket 房间消息会在同一实例内累积，使用两个隔离的 fresh v1 实例验证同版本自比对，避免把真实状态累积误判为噪声。

## 5. 导出器与可执行契约测试

| 服务 | OpenAPI 3.1 | pytest 实测 | k6 语法检查 | 导出目录 |
| :--- | :--- | :--- | :--- | :--- |
| orders | `openapi.yaml` 31081 B, 5 paths, version 3.1.0（内置校验通过） | **15 passed**, exit 0（`testbed/evidence/orders-pytest.txt`） | 通过（`testbed/evidence/orders-k6-check.txt`） | `testbed/evidence/exports/orders` |
| ai | `openapi.yaml` 2545 B, 1 paths, version 3.1.0（内置校验通过） | **4 passed**, exit 0（`testbed/evidence/ai-pytest.txt`） | 通过（`testbed/evidence/ai-k6-check.txt`） | `testbed/evidence/exports/ai` |
| collab | `openapi.yaml` 515 B, 0 paths, version 3.1.0（内置校验通过） | **1 passed**, exit 0（`testbed/evidence/collab-pytest.txt`） | 通过（`testbed/evidence/collab-k6-check.txt`） | `testbed/evidence/exports/collab` |

## 6. 回放服务、动态生命周期与混沌引擎

动态 CRUD 与严格模式：

| 检查项 | 结果 | 详情 |
| :--- | :--- | :--- |
| GET recorded order ord_1001 | ✅ | `{"status":200,"id":"ord_1001"}` |
| cold-start unknown ID fallback synth (non-strict) | ✅ | `{"status":200,"id":"ord_999999","fallback":"synthesized"}` |
| POST create dynamic resource ID | ✅ | `{"status":201,"id":"ord_100001","price":129.5}` |
| GET dynamic resource by new ID | ✅ | `{"status":200,"id":"ord_100001"}` |
| POST cancel dynamic resource -> cancelled | ✅ | `{"status":200,"state":"cancelled"}` |
| POST pay after cancel -> 409 conflict | ✅ | `{"status":409,"body":"{\"error\":\"order_cancelled\",\"message\":\"cancelled orders cannot be paid\",\"meta\":{\"epoch_ms\":1798620606202,\"request_id\":\"15f69624-4fc1-4330-9a6c-9d14939b529f\",\"timestamp\":\"2026-12-30T08:50:06.2028488Z\",\""}` |
| strict: 已录制 ID GET | ✅ | {"status":200,"id":"ord_1001"} |
| strict: 未知 ID GET | ✅ | {"status":404,"body":"{\"error\":\"unknown_resource\",\"id\":\"ord_missing_xyz\",\"wiretwin\":\"strict\"}"} |

证据：`testbed/evidence/orders-replay-crud.json` · `testbed/evidence/orders-replay-strict.json`。

负载测试（正式 `orders.wt`，loadgen 32 并发，5s，warmup 500ms）：

| 指标 | 实测值 |
| :--- | ---: |
| requests | 376831 |
| errors | 0 |
| RPS | **75362.9** |
| P50 | 0.526 ms |
| P95 | 1.040 ms |
| P99 | 1.315 ms |
| Max | 7.397 ms |

证据：`testbed/evidence/orders-replay-load.json`。

确定性混沌回放（`ai.wt`，seed=777，40 次 SSE 请求）：

- 响应状态分布：`{"200":33,"429":1,"502":3,"503":2,"504":1}`；读取中断 8 次；网络错误 0 次。
- Trace 事件 413 条，类型计数：`{"sse_frame":232,"utf8_split":166,"tcp_cut":8,"status_inject":7}`；long_tail SSE 帧 69 次。
- 遥测故障计数：`{"chunk_split":31,"long_tail":29,"sse_jitter":33,"status_inject":7,"tcp_cut":8,"utf8_split":32}`（包含 status_inject / utf8_split / tcp_cut / long_tail）。
- 热更新：PUT `/__wiretwin/chaos` → enabled=false, seed=99，随后 health 返回一致；证据 `testbed/evidence/ai-chaos-hotupdate.json`。
- 证据文件：`testbed/evidence/ai-chaos-trace.json` · `testbed/evidence/ai-chaos-telemetry.json`。
- 同 Seed 连续 5 次逐字节一致、触发序号从 1 递增：由 `go test ./internal/replay -run TestChaosTraceDeterminismFiveRuns` 验证。

## 7. Web Studio 最终验证

- 验证输出：`testbed/evidence/ui-verification.json`；控制台错误 **0**，页面异常 **0**，外部 origin **0**。
- 因果图谱节点数：6；端点目录行数：6；差分活跃 Finding：32；Studio 内嵌差分 summary：regressions=32, breaking=24, masked=112, exit_code=1（`testbed/evidence/orders-studio-diff.json`）。
- 噪声三态交互（路径 `latency:p95:GET /api/v1/products/prod_tail`）：初始活跃回归 32 → 点击“标记为噪声”（ignore 规则）后 31 → 显示被屏蔽并点击“取消噪声”（strong 规则，按钮变为“恢复自动”）→ 点击“恢复自动”（auto 规则移除）后回归数恢复 32，最终规则数 0（与初始一致）。
- 响应式：900px 移动导航可见=true；390px 横向溢出检测={"sw":390,"iw":390,"bodySw":390}。
- 内嵌回放：running=true；遥测请求总数=24，混沌分屏布局与 RPS 图表均渲染。
- 截图（21 张，位于 `docs/screenshots/`）：`01-overview.png`、`02-endpoints.png`、`04-traffic.png`、`03-graph.png`、`03-graph-edge.png`、`03-graph-causal.png`、`05-diff.png`、`05-diff-findings.png`、`05-diff-unified.png`、`07-export.png`、`08-palette.png`、`09-overview-light.png`、`06-chaos.png`、`10-medium-1280.png`、`11-mobile-900.png`、`12-phone-390.png`、`13-ai-sse-player.png`、`14-ai-raw-frames.png`、`15-ai-hex.png`、`16-collab-ws-player.png`、`17-collab-ws-hex.png`。

## 8. 复现命令

```bash
cd F:/WireTwin
./bin/wiretwin.exe record --upstream http://127.0.0.1:<v1> --listen 127.0.0.1:<proxy> --out testbed/evidence/orders.wt --redact hmac --salt-file <tmp-salt> --name orders
node testbed/scenarios/run_scenarios.mjs orders http://127.0.0.1:<proxy> v1
./bin/wiretwin.exe analyze testbed/evidence/orders.wt --json --junit testbed/evidence/orders-analysis.xml --sarif testbed/evidence/orders-analysis.sarif
./bin/wiretwin.exe diff testbed/evidence/orders.wt --target-a http://127.0.0.1:<v1> --target-b http://127.0.0.1:<v2> --report testbed/evidence/orders-diff.md --json --junit testbed/evidence/orders-diff.xml --sarif testbed/evidence/orders-diff.sarif --rounds 10
./bin/wiretwin.exe export testbed/evidence/orders.wt --format openapi --out testbed/evidence/exports/orders
./bin/wiretwin.exe replay testbed/evidence/orders.wt --listen 127.0.0.1:18081 --seed 42
./bin/loadgen.exe -url http://127.0.0.1:18081/api/v1/orders/ord_1001 -concurrency 32 -duration 5s -warmup 500ms -json
node testbed/verify.mjs   # 重新生成全部正式证据、报告与 UI 截图
```

## 9. 正式证据文件索引

- 会话：`orders.wt`、`ai.wt`、`collab.wt`、`noise-self.wt`（salt 仅在 OS 临时目录，不入库）
- 分析：`*-analysis.json`、`*-analysis.xml`、`*-analysis.sarif`、`noise-self-analysis.json`
- 差分：`*-diff.json`、`*-diff.md`、`*-diff.xml`、`*-diff.sarif`、`*-self-diff.*`、`noise-self-diff.*`
- 导出：`exports/<service>/openapi.yaml`、`test_wiretwin_contract.py`、`requirements.txt`、`wiretwin_load_test.js`
- 测试日志：`*-pytest.txt`、`*-k6-check.txt`、`logs/*`
- 回放：`orders-replay-crud.json`、`orders-replay-load.json`、`orders-replay-strict.json`、`ai-chaos-trace.json`、`ai-chaos-telemetry.json`、`ai-chaos-hotupdate.json`
- Studio/UI：`orders-studio-diff.json`、`ui-verification.json`、`docs/screenshots/01..17-*.png`

> 所有数据均由 `testbed/verify.mjs` 当次真实运行采集；未使用模拟 UI 数据或硬编码测试结果。
