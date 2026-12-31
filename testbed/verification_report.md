# WireTwin 端到端验证报告

- 生成时间：2026-12-31T02:20:06.536Z
- 运行环境：win32 10.0.26200 (x64) · Node v24.16.0 · Python Python 3.12.4
- 二进制：`wiretwin 1.0.0 (windows/amd64)` · SHA-256 `c695cad6449652b6315a4f6d065a895a6ae08223e6d6ef7348e9112ff423ceda`（25,415,168 B）
- 证据目录：`testbed/evidence/`；截图目录：`docs/screenshots/`

## 1. 总结

- 3 个靶机（orders / ai / collab）均完成正式录制 → 分析 → v1 vs v2 语义差分 → 导出 → 回放 → Web Studio 全链路验证。
- **12 项埋雷自动检出：12/12**（全部来自真实 v1/v2 靶机运行与正式会话）。
- **动态噪声自比对 0 误报**：专用只读会话 `noise-self.wt` 对同一后端实例连续 10 轮自比对，活跃回归 0，屏蔽噪声 80；orders/ai/collab 全量会话同版本自比对同样 0 回归。
- **导出可执行契约测试**：pytest orders 15 passed / ai 4 passed / collab 1 passed；OpenAPI 3.1 由导出器内置校验；k6 脚本全部通过 `node --check`。
- **回放性能**：`orders.wt` 正式会话上 loadgen 32 并发 5s 实测 **89072 RPS**、errors=0、P50=0.509ms、P95=1.030ms、P99=1.309ms（门禁要求 ≥ 5,000 RPS）。
- **混沌回放**：seed=777 的 40 次请求触发故障类型 chunk_split / long_tail / sse_jitter / status_inject / tcp_cut / utf8_split，热更新成功；同 Seed 5 次逐字节确定性由 Go 测试 `TestChaosTraceDeterminismFiveRuns` 覆盖。
- **鉴权覆写 / 只读模式 / 轮次钩子 / 规则导出**：`diff --safe-only` 仅放行 GET/HEAD/OPTIONS 与 `--allow-path` 白名单（本次跳过 3 个危险交换），header/auth-hook 覆写使 48 次请求全部通过鉴权、0 次未授权；导出 `.wiretwin-rules.yaml` 已回灌 `analyze --rules` 验证。
- **gRPC Protobuf 语义解码 / Reflection / 双向流**：h2c 录制 `grpc.wt` 7 个交换（含 Chat 双向流 3 帧 C→S / 3 帧 S→C）；`analyze --proto approval.proto` 推断 Protobuf 噪声字段 `$.trace_id` / `$.updated_at`，`--grpc-reflect` 从真实靶机 Server Reflection 拉取描述符并成功解码；`diff --proto` 检出 20 个回归（`$.amount` 12.5 → 13.5、`$.decision` PENDING → APPROVED、双向流逐帧 `$.grpc.frames[0].amount` 12.5 → 13.5），屏蔽噪声 17。
- **TLS h2 反向代理**：gRPC 靶机启用自签 TLS + ALPN h2，录制代理 `--insecure-upstream` 协商 `upstream_proto=HTTP/2.0`，Chat 双向流记录 3 个 C→S 帧与 3 个 S→C 帧（`testbed/evidence/grpc-tls.wt`）。
- **LLM / MCP 语义**：录制 `llm.wt` 7 个交换，`analyze` 推断 4 个 MCP 虚拟端点（`/mcp#mcp:initialize` / `/mcp#mcp:tools/call:get_time` / `/mcp#mcp:tools/call:get_weather` / `/mcp#mcp:tools/list`）与 3 条 MCP 生命周期边；`diff` 检出 TOOL_CALL_SCHEMA_DRIFT（`llm.tool_calls[0].name`：get_weather → lookup_weather，参数截断/非法 JSON）、FINISH_REASON_CHANGE（tool_calls → length）与 TOKEN_INFLATION（24 → 52，含 P95 24 → 52）；PR Comment 报告 `testbed/evidence/llm-pr-comment.md`（2870 B）。
- **会话 slice / sanitize / merge 与安全背压**：`slice --endpoint '*pay*'` 得到 2 个交换、`--with-causal` 展开为 15 个交换（61 条因果边）；`sanitize` 使用 regex+JSONPath 规则与 `--redact-leaks` 将泄露 44 → 0（{"api_key":8,"bank_card":12,"email":8,"jwt":8,"phone":8} → {}）；`merge` 合并为 17 个交换。非 loopback 监听无 token 拒绝退出码 2；录制代理 token 未授权 401、Bearer/header 通过 200/200；`--max-exchanges 2` 触发 [200, 200, 507] + `X-Wiretwin-Limit: reached`；Studio token 未授权 401。
- **趋势基线与 PR Comment**：真实 diff 报告写入 `testbed/evidence/trend-history.wtdb` 后 `baseline check --window 5` 退出码 0（连续退化 2/5），`--window 2` 触发退出码 1（连续退化 2/2）；Studio diff 自动写入趋势库 1 条 run。
- **Live Shadow Diff**：镜像代理转发 15、镜像 15、比较 15，检出活跃回归 9（破坏性 9）、噪声屏蔽 141；`--mirror-writes` 生效，报告写入 `testbed/evidence/shadow-report.md` / `testbed/evidence/shadow-report.json`。
- **Shadow 背压与卡死隔离**：candidate 延迟 600ms、`max-inflight=2` / `max-queue=2` / `drop-policy=newest` 下 40 次主链路请求全部成功，mirrored=6、dropped=37、mirror_errors=0；主链路 P99 1.445ms → 1.257ms（Δ -0.188ms，<1ms=true）。
- **Studio 工作台**：多会话列表与切换（orders ⇄ ai，AI 会话 4 个交换）、Mock 模板保存至 sidecar 并热应用到内嵌回放（HTTP 209，`X-Wiretwin-Mock: mock-verify`，延迟 13ms，YAML 导出 347 B）、HAR 1.2 导入自动分析并打开（1 个交换）、.wt 上传自动打开（orders-slice，2 个交换）、一键录制启动/停止并自动打开（记录 1 个交换，录制中切换会话返回 409）、编辑重放 Side-by-Side Diff（修改路径产生 10 条差异）、最小复现包 zip（24840 B，15 个交换 + 61 条因果边）、趋势 API（2 条 run，degraded=true）。
- **Web Studio**：控制台错误 0、页面异常 0、外部 origin 请求 0；截图 30 张；噪声规则 ignore → strong → auto 三态回滚后规则清空且回归数恢复；导出面板覆盖 OpenAPI / pytest / k6 / Rules YAML 四种格式；新增趋势面板、瀑布流组合筛选与多选复现导出、Copy-as-Code、编辑重放 Side-by-Side、WS 心跳折叠、LLM 语义分轨与 gRPC 双向流请求帧检查。

## 2. 录制与分析

| 服务 | 会话文件 | 大小 | 请求数 | 端点数 | 因果边 | 噪声字段 | 噪声头 | 分析产物 |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | :--- |
| orders | `testbed/evidence/orders.wt` | 122880 B | 15 | 6 | 61 | 14 | 5 | `testbed/evidence/orders-analysis.json` · `testbed/evidence/orders-analysis.xml` (5 tests, 0 failures) · `testbed/evidence/orders-analysis.sarif` (2 results) |
| ai | `testbed/evidence/ai.wt` | 135168 B | 4 | 1 | 37 | 2 | 5 | `testbed/evidence/ai-analysis.json` · `testbed/evidence/ai-analysis.xml` (5 tests, 0 failures) · `testbed/evidence/ai-analysis.sarif` (1 results) |
| collab | `testbed/evidence/collab.wt` | 94208 B | 1 | 1 | 0 | 0 | 0 | `testbed/evidence/collab-analysis.json` · `testbed/evidence/collab-analysis.xml` (5 tests, 0 failures) · `testbed/evidence/collab-analysis.sarif` (1 results) |

场景驱动输出（节选）：

- **orders**：`orders scenario (v1) OK: 15 exchanges /   product#1 200 /   product#2 200 /   product#3 200 /   product#4 200 /   create ord_1001 201 price=129.5 zip=200000 /   get ord_1001 200 /   pay ord_1001 200 status=paid /   create ord_1002 201 price=99 zip=200000 /   get ord_1002 200 zip=200000 /   cancel ord_1002 200 status=cancelled /   pay-after-cancel ord_1002 409 status=order_cancelled /   create ord_1003 201 price=99 zip=200000 /   create ord_1004 201 price=99 zip=200000 /   create ord_1005 201 price=129.5 zip=200000 /   list 200 items=5 total=5`
- **ai**：`ai scenario (v1) OK: 4 exchanges /   chat "hello-normal" 200 events=8 done=true /   chat "chunk-only" 200 events=8 done=true /   chat "utf8-boundary" 200 events=8 done=true /   chat "done-check" 200 events=8 done=true`
- **collab**：`collab scenario (v1) OK: 8 steps /   welcome user=alice seq=0 /   heartbeat ping/pong x3 /   presence seq=1 /   chat seq=2 text=hello twin /   snapshot binary bytes=153 /   explode error=bad_op /   chat-after-explode seq=3 text=after-explode /   close code=1000`
- **grpc**：`grpc scenario (v1) OK: 7 exchanges /   GetApproval#1 id=apr_1001 decision=1 amount=12.5 /   GetApproval#2 id=apr_1001 decision=1 amount=12.5 /   GetApproval#3 id=apr_1001 decision=1 amount=12.5 /   GetApproval#4 id=apr_1001 decision=1 amount=12.5 /   CreateApproval id=apr_2001 decision=1 /   WatchApprovals frames=2 decisions=1,2 /   Chat bidi frames=3 ids=apr_bidi_1,apr_bidi_2,apr_bidi_3 decision=2`

## 3. 12 项埋雷检出明细

| # | 服务 | 埋入的回归 Bug | 检出 Finding（活跃回归） | 结果 |
| ---: | :--- | :--- | :--- | :--- |
| 1 | orders | 价格字段 float → string 类型漂移 | TYPE_DRIFT $.price — type drift: number → string | ✅ 检出 |
| 2 | orders | 深层嵌套 shipping.zip 偶发丢失 | SCHEMA_BREAK $.shipping.zip — field missing in B | ✅ 检出 |
| 3 | orders | 取消订单后仍允许支付（409 → 200） | STATUS_CHANGE status — status code changed: 409 → 200 | ✅ 检出 |
| 4 | orders | prod_tail 商品 +45ms 尾延迟退化 | LATENCY_INCREASE latency:p95:GET /api/v1/products/prod_tail — P95 latency increased by +45.2ms (A 3.5ms → B 48.7ms, p=0.0000, n=40/40) (Mann-Whitney p=1.44e-14, ΔP95=+45.2ms, n=40/40) | ✅ 检出 |
| 5 | orders | 分页列表漏掉最后一条记录（total 5 → 4 / 元素缺失） | VALUE_CHANGE $.total — numeric value changed: 5 → 4 | ✅ 检出 |
| 6 | ai | SSE 重包语义文本被替换（语义重组比对） | VALUE_CHANGE $.content — recombined SSE logical text differs | ✅ 检出 |
| 7 | ai | 中文多字节 UTF-8 在 chunk 边界被截断乱码 | ENCODING_CORRUPTION stream:utf8 — invalid UTF-8 bytes at SSE chunk boundary (B) | ✅ 检出 |
| 8 | ai | 首字延迟 TTFT 退化 +60ms | TTFT_INCREASE ttft:p95:POST /v1/chat/completions — P95 TTFT increased by +60.6ms (A 7.3ms → B 67.8ms, p=0.0000, n=40/40) (Mann-Whitney p=1.44e-14, ΔTTFT=+60.6ms, n=40/40) | ✅ 检出 |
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
| noise-self | same backend instance, read-only GET /api/v1/products/prod_tail, 10 recorded exchanges × 10 rounds | 0 | 80 | 0 | `testbed/evidence/noise-self-diff.json` · `testbed/evidence/noise-self-diff.md` |
| orders | two isolated fresh v1 instances replaying the same recorded stateful flow | 0 | 111 | 0 | `testbed/evidence/orders-self-diff.json` · `testbed/evidence/orders-self-diff.md` |
| ai | two isolated fresh v1 instances replaying the same recorded stateful flow | 0 | 19 | 0 | `testbed/evidence/ai-self-diff.json` · `testbed/evidence/ai-self-diff.md` |
| collab | two isolated fresh v1 instances replaying the same recorded stateful flow | 0 | 12 | 0 | `testbed/evidence/collab-self-diff.json` · `testbed/evidence/collab-self-diff.md` |

说明：`noise-self.wt` 专门录制只读商品接口 10 次（含随机 UUID `request_id`/`trace_id`、ISO/Unix 时间戳、动态 `ETag`、`X-Request-Id`、`X-Trace-Id`、`X-Runtime`），对**同一后端实例**连续 10 轮自比对，误报严格为 0；`collab` 因 WebSocket 房间消息会在同一实例内累积，使用两个隔离的 fresh v1 实例验证同版本自比对，避免把真实状态累积误判为噪声。

## 5. 导出器与可执行契约测试

| 服务 | OpenAPI 3.1 | pytest 实测 | k6 语法检查 | Rules YAML | 导出目录 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| orders | `openapi.yaml` 31081 B, 5 paths, version 3.1.0（内置校验通过） | **15 passed**, exit 0（`testbed/evidence/orders-pytest.txt`） | 通过（`testbed/evidence/orders-k6-check.txt`） | `.wiretwin-rules.yaml` 10 B, 0 条规则（`testbed/evidence/exports/orders/.wiretwin-rules.yaml`） | `testbed/evidence/exports/orders` |
| ai | `openapi.yaml` 2545 B, 1 paths, version 3.1.0（内置校验通过） | **4 passed**, exit 0（`testbed/evidence/ai-pytest.txt`） | 通过（`testbed/evidence/ai-k6-check.txt`） | `.wiretwin-rules.yaml` 10 B, 0 条规则（`testbed/evidence/exports/ai/.wiretwin-rules.yaml`） | `testbed/evidence/exports/ai` |
| collab | `openapi.yaml` 515 B, 0 paths, version 3.1.0（内置校验通过） | **1 passed**, exit 0（`testbed/evidence/collab-pytest.txt`） | 通过（`testbed/evidence/collab-k6-check.txt`） | `.wiretwin-rules.yaml` 10 B, 0 条规则（`testbed/evidence/exports/collab/.wiretwin-rules.yaml`） | `testbed/evidence/exports/collab` |

## 6. 回放服务、动态生命周期与混沌引擎

动态 CRUD 与严格模式：

| 检查项 | 结果 | 详情 |
| :--- | :--- | :--- |
| GET recorded order ord_1001 | ✅ | `{"status":200,"id":"ord_1001"}` |
| cold-start unknown ID fallback synth (non-strict) | ✅ | `{"status":200,"id":"ord_999999","fallback":"synthesized"}` |
| POST create dynamic resource ID | ✅ | `{"status":201,"id":"ord_100001","price":129.5}` |
| GET dynamic resource by new ID | ✅ | `{"status":200,"id":"ord_100001"}` |
| POST cancel dynamic resource -> cancelled | ✅ | `{"status":200,"state":"cancelled"}` |
| POST pay after cancel -> 409 conflict | ✅ | `{"status":409,"body":"{\"error\":\"order_cancelled\",\"message\":\"cancelled orders cannot be paid\",\"meta\":{\"epoch_ms\":1798683509970,\"request_id\":\"a24c6bd4-0731-4280-872b-4897cfe126a5\",\"timestamp\":\"2026-12-31T02:18:29.9700399Z\",\""}` |
| strict: 已录制 ID GET | ✅ | {"status":200,"id":"ord_1001"} |
| strict: 未知 ID GET | ✅ | {"status":404,"body":"{\"error\":\"unknown_resource\",\"id\":\"ord_missing_xyz\",\"wiretwin\":\"strict\"}"} |

证据：`testbed/evidence/orders-replay-crud.json` · `testbed/evidence/orders-replay-strict.json`。

负载测试（正式 `orders.wt`，loadgen 32 并发，5s，warmup 500ms）：

| 指标 | 实测值 |
| :--- | ---: |
| requests | 445417 |
| errors | 0 |
| RPS | **89072.1** |
| P50 | 0.509 ms |
| P95 | 1.030 ms |
| P99 | 1.309 ms |
| Max | 6.689 ms |

证据：`testbed/evidence/orders-replay-load.json`。

确定性混沌回放（`ai.wt`，seed=777，40 次 SSE 请求）：

- 响应状态分布：`{"200":33,"429":1,"502":3,"503":2,"504":1}`；读取中断 8 次；网络错误 0 次。
- Trace 事件 413 条，类型计数：`{"sse_frame":232,"utf8_split":166,"tcp_cut":8,"status_inject":7}`；long_tail SSE 帧 69 次。
- 遥测故障计数：`{"chunk_split":31,"long_tail":29,"sse_jitter":33,"status_inject":7,"tcp_cut":8,"utf8_split":32}`（包含 status_inject / utf8_split / tcp_cut / long_tail）。
- 热更新：PUT `/__wiretwin/chaos` → enabled=false, seed=99，随后 health 返回一致；证据 `testbed/evidence/ai-chaos-hotupdate.json`。
- 证据文件：`testbed/evidence/ai-chaos-trace.json` · `testbed/evidence/ai-chaos-telemetry.json`。
- 同 Seed 连续 5 次逐字节一致、触发序号从 1 递增：由 `go test ./internal/replay -run TestChaosTraceDeterminismFiveRuns` 验证。

## 7. 鉴权覆写、只读模式、轮次钩子与规则 YAML 导出

真实 `orders.wt` 对临时 Node HTTP 靶机执行 `diff --safe-only --allow-path "POST /api/v1/orders" --header X-Verify:1 --auth-hook ... --before-round ... --after-round ... --rounds 2`（A/B 同一实例，鉴权头由 auth-hook 动态注入；缺少 `Authorization: Bearer verify-token` 或 `X-Verify: 1` 即返回 401）：

| 检查项 | 结果 | 详情 |
| :--- | :--- | :--- |
| safe_only mode enabled | ✅ | `true` |
| unsafe mutating exchanges skipped (pay/cancel) | ✅ | `3` |
| all allowed requests carried auth-hook + header overrides | ✅ | `{"authHits":48,"badHits":0}` |
| round hooks ran and zero regressions on identical targets | ✅ | `{"regressions":0,"rounds":2}` |

证据：`testbed/evidence/orders-auth-safe-diff.json` · `testbed/evidence/orders-auth-safe-diff.md`；观察到请求示例：`GET /api/v1/products/prod_tail / GET /api/v1/products/prod_tail / GET /api/v1/products/prod_tail / GET /api/v1/products/prod_tail / GET /api/v1/products/prod_tail / GET /api/v1/products/prod_tail / GET /api/v1/products/prod_tail / GET /api/v1/products/prod_tail`。

`replay --safe-only --header X-Demo:1 --auth-hook ...` 只读保护与 health 元数据：

| 检查项 | 结果 | 详情 |
| :--- | :--- | :--- |
| health reports safe_only + request_overrides | ✅ | `{"status":200,"safe_only":true,"request_overrides":2}` |
| GET recorded resource allowed in safe-only mode | ✅ | `{"status":200,"id":"ord_1001"}` |
| GET collection allowed in safe-only mode | ✅ | `{"status":200,"items":5}` |
| POST create rejected 403 safe_only_mode + X-Wiretwin-Safe-Only | ✅ | `{"status":403,"header":"blocked","body":{"error":"safe_only_mode","method":"POST","path":"/api/v1/orders","hint":"use --allow-path or disable --safe-only"}}` |
| POST pay rejected 403 safe_only_mode | ✅ | `{"status":403,"body":{"error":"safe_only_mode","method":"POST","path":"/api/v1/orders/ord_1001/pay","hint":"use --allow-path or disable --safe-only"}}` |

证据：`testbed/evidence/orders-replay-safe.json`。规则 YAML 导出与回灌：以显式规则 `testbed/evidence/orders-verify-rules.yaml` 执行 `export --format rules` 生成 `testbed/evidence/exports/orders-rules/.wiretwin-rules.yaml`（227 B，2 条规则），再经 `analyze --rules` 成功解析（15 个交换，14 个噪声字段）。

## 8. gRPC / TLS h2 / LLM·MCP 语义与 Live Shadow Diff

### 8.1 gRPC 录制、.proto 解码与 Server Reflection

- 会话：`testbed/evidence/grpc.wt`（102400 B，h2c 录制代理 → gRPC 靶机）；场景输出见第 2 节。
- `analyze grpc.wt --proto testbed/cmd/testbed/approval.proto`：7 个交换、4 个端点、0 条因果边；gRPC 端点 `POST /approval.ApprovalService/Chat`（protocol=grpc，count=1）。
- Protobuf 语义噪声字段：`$.trace_id`、`$.updated_at`；JUnit `testbed/evidence/grpc-analysis.xml`（5 tests / 0 failures）、SARIF `testbed/evidence/grpc-analysis.sarif`（1 results）、JSON `testbed/evidence/grpc-analysis.json`。
- Server Reflection：对真实 h2c gRPC 靶机 `http://127.0.0.1:19127` 执行 `analyze --grpc-reflect`，无需本地 `.proto` 即拉取 FileDescriptorProto 并识别噪声字段 `$.trace_id`、`$.updated_at`（`testbed/evidence/grpc-analysis-reflect.json`）。
- `diff grpc.wt --target-a v1 --target-b v2 --proto testbed/cmd/testbed/approval.proto`：退出码 1，summary regressions=20、noise_masked=17；关键语义发现 `VALUE_CHANGE $.amount: 12.5 → 13.5`、`VALUE_CHANGE $.decision: "PENDING" → "APPROVED"`，以及双向流 Chat 逐帧发现 `VALUE_CHANGE $.grpc.frames[0].amount: 12.5 → 13.5`；报告 `testbed/evidence/grpc-diff.md` · `testbed/evidence/grpc-diff.json` · `testbed/evidence/grpc-diff.xml` · `testbed/evidence/grpc-diff.sarif`。

| 类别 | 字段路径 | A | B | 消息 |
| :--- | :--- | :--- | :--- | :--- |
| VALUE_CHANGE | `$.amount` | `12.5` | `13.5` | numeric value changed: 12.5 → 13.5 |
| VALUE_CHANGE | `$.decision` | `"PENDING"` | `"APPROVED"` | value changed: PENDING → APPROVED |
| VALUE_CHANGE | `$.amount` | `12.5` | `13.5` | numeric value changed: 12.5 → 13.5 |
| VALUE_CHANGE | `$.decision` | `"PENDING"` | `"APPROVED"` | value changed: PENDING → APPROVED |
| VALUE_CHANGE | `$.amount` | `12.5` | `13.5` | numeric value changed: 12.5 → 13.5 |
| VALUE_CHANGE | `$.decision` | `"PENDING"` | `"APPROVED"` | value changed: PENDING → APPROVED |
| VALUE_CHANGE | `$.amount` | `12.5` | `13.5` | numeric value changed: 12.5 → 13.5 |
| VALUE_CHANGE | `$.decision` | `"PENDING"` | `"APPROVED"` | value changed: PENDING → APPROVED |
| VALUE_CHANGE | `$.amount` | `12.5` | `13.5` | numeric value changed: 12.5 → 13.5 |
| VALUE_CHANGE | `$.decision` | `"PENDING"` | `"APPROVED"` | value changed: PENDING → APPROVED |
| VALUE_CHANGE | `$.grpc.frames[0].amount` | `12.5` | `13.5` | numeric value changed: 12.5 → 13.5 |
| VALUE_CHANGE | `$.grpc.frames[0].decision` | `"PENDING"` | `"APPROVED"` | value changed: PENDING → APPROVED |

### 8.2 TLS + ALPN h2 反向代理与 gRPC 双向流

- 靶机：testbed grpc 启用 `--tls` 自签证书并仅提供 ALPN h2；录制代理以 `--insecure-upstream` 访问 https 上游。
- 会话：`testbed/evidence/grpc-tls.wt`（7 个交换）；分析产物 `testbed/evidence/grpc-tls-analysis.json`。
- 协议协商：Chat 交换 #7 `/approval.ApprovalService/Chat` 的 meta 为 `{"client_proto":"HTTP/2.0","grpc_status":"0","upstream_proto":"HTTP/2.0"}`，证明代理上游协商为 HTTP/2.0 且 gRPC status=0。
- 双向流帧：C→S 3 帧、S→C 3 帧；Studio 依据 schema 标记 `rpc=Chat`、`client_streaming=true`、`server_streaming=true`。

### 8.3 LLM / MCP 语义解析、差分与 PR Comment

- 会话：`testbed/evidence/llm.wt`（106496 B，8 行场景输出）；场景：llm scenario (v1) OK: 7 exchanges /   chat stream 200 tool=get_weather finish=tool_calls events=8 /   chat json 200 tool=get_weather finish=tool_calls /   anthropic 200 stop_reason=end_turn /   mcp initialize 200 protocol=2025-03-26 /   mcp tools/list 200 stream=true tools=2 /   mcp tools/call:get_weather 200 /   mcp tools/call:get_time 200。
- MCP 虚拟端点（4 个）：`POST /mcp#mcp:initialize`、`POST /mcp#mcp:tools/call:get_time`、`POST /mcp#mcp:tools/call:get_weather`、`POST /mcp#mcp:tools/list`；MCP 生命周期边（3 条）：`mcp:lifecycle:initialize->tools/list → tools/list`、`mcp:lifecycle:tools/list->tools/call → tools/call:get_weather`、`mcp:lifecycle:tools/list->tools/call → tools/call:get_time`。
- 语义差分（v1 vs v2，rounds=3）：regressions=24、tool_call_drifts=5、finish_reason_changes=3、token_inflations=6；分类集合 `FINISH_REASON_CHANGE, TOKEN_INFLATION, TOOL_CALL_SCHEMA_DRIFT, VALUE_CHANGE`。
- 关键发现：`llm.tool_calls[0].name` get_weather → lookup_weather（tool name changed: "get_weather" → "lookup_weather"）；`llm.tool_calls[0].arguments` tool call arguments JSON truncated/invalid in B；`llm.finish_reason` tool_calls → length；`llm.usage.output_tokens` 24 → 52（output token usage increased by 116.7% (A 24 → B 52, threshold 20.0%)）；P95 `llm.usage.p95_output_tokens` 24 → 52。
- PR Comment：`testbed/evidence/llm-pr-comment.md`（2870 B，Markdown 摘要 + Top findings，含 Tool drift / Finish / Token 指标列）。
- Studio LLM detail API：OpenAI SSE 交换 #1 provider=openai model=gpt-4o-mini finish=tool_calls output_tokens=24 events=7 tool=get_weather(valid=true)；Anthropic 交换 #3 provider=anthropic finish=end_turn output_tokens=12 thinking=Plan the answer briefly. tool=get_weather。

### 8.4 Live Shadow Diff 异步镜像对比

- 场景：主流量发往 orders v1（primary），Shadow 异步镜像到 orders v2（candidate），开启 `--mirror-writes`；共发送 15 个请求（商品读取 + 创建订单 + 订单读取）。
- 统计：forwarded=15、mirrored=15、compared=15、active_findings=9、breaking=9、noise_masked=141、mirror_errors=0。
- 活跃发现分类：`{"TYPE_DRIFT":6,"SCHEMA_BREAK":3}`；报告 `testbed/evidence/shadow-report.md`（37588 B）· `testbed/evidence/shadow-report.json`（91600 B）· 日志 `testbed/evidence/logs/shadow.log`。

| 类别 | 方法 | 路径 | 字段 | 消息 |
| :--- | :--- | :--- | :--- | :--- |
| TYPE_DRIFT | POST | `/api/v1/orders` | `$.price` | type drift: number → string |
| SCHEMA_BREAK | POST | `/api/v1/orders` | `$.shipping.zip` | field missing in B |
| TYPE_DRIFT | POST | `/api/v1/orders` | `$.price` | type drift: number → string |
| TYPE_DRIFT | GET | `/api/v1/orders/ord_1001` | `$.price` | type drift: number → string |
| SCHEMA_BREAK | GET | `/api/v1/orders/ord_1001` | `$.shipping.zip` | field missing in B |
| TYPE_DRIFT | GET | `/api/v1/orders/ord_1002` | `$.price` | type drift: number → string |
| TYPE_DRIFT | GET | `/api/v1/orders/ord_1001` | `$.price` | type drift: number → string |
| SCHEMA_BREAK | GET | `/api/v1/orders/ord_1001` | `$.shipping.zip` | field missing in B |

### 8.5 Shadow 背压丢弃与 candidate 卡死隔离

- 场景：primary/candidate 为真实本地 HTTP 服务，candidate 每个响应延迟 600ms；Shadow 配置 `--max-inflight 2 --max-queue 2 --drop-policy newest`，发送 40 个主链路请求（另有 3 个预热请求）。
- 统计：forwarded=43、mirrored=6、compared=4、dropped=37、mirror_errors=0；所有主链路响应均为 primary 且状态 200。
- 主链路延迟：直连 primary P50/P95/P99 = 0.354/0.606/1.445ms；经 Shadow P50/P95/P99 = 0.446/0.914/1.257ms；P99 增量 -0.188ms（<1ms 门禁=true），最大 1.257ms（未出现 candidate 600ms 卡死传导）。
- 报告：`testbed/evidence/shadow-isolation-report.md` · `testbed/evidence/shadow-isolation-report.json`。

## 9. Studio 一键录制、多会话、HAR/.wt 导入、Mock 热应用与排障

- 证据：`testbed/evidence/studio-workspace.json`（真实 `wiretwin ui` 进程 + HTTP API 调用，临时副本会话与 sidecar 位于 OS 临时目录）。
- 会话列表：`orders.wt`（当前）、`ai.wt`；切换 orders → ai 后交换数 4，再切回 orders。
- Mock 热应用：PUT `/api/mocks` 保存 `GET /api/v1/products/{id}` 到 `C:/Users/Lenovo/AppData/Local/Temp/wiretwin-verify-SiVm4f/studio/mocks.yaml`（347 B）；内嵌回放立即命中，状态 209、`X-Wiretwin-Mock: mock-verify`、延迟 13ms、响应体 `{"mocked":true,"source":"studio-mock"}`。
- HAR 导入：multipart 上传 HAR 1.2 → 自动分析并打开会话 `har-verify`（`C:\Users\Lenovo\AppData\Local\Temp\wiretwin-verify-SiVm4f\studio\har-verify.wt`，1 个交换）。
- 一键录制：POST `/api/record/start`（upstream=http://127.0.0.1:19152，listen=127.0.0.1:3685）→ 通过录制代理请求后 stats.recorded=1 → POST `/api/record/stop` 自动打开 `studio-rec-verify`（1 个交换）；录制中切换会话被拒绝（HTTP 409）。
- 趋势 API：GET `/api/trends?window=2` → enabled=true、runs=2、degraded=true、consecutive=2/2（consecutive degradation detected: 2 runs >= window 2）。
- 编辑重放：POST `/api/replay/send` 原请求 live=200/findings=0；将路径改为 `/api/v1/orders/ord_1002` 后 live=200、findings=10（示例：VALUE_CHANGE `$.created_at` value changed (noise-classified): 2026-12-31T02:18:29.9616592Z → 2026-12-31T02:18:29.9664173Z），响应含 `side_by_side`。
- 最小复现包：POST `/api/export/repro` 选中 2 个请求并含因果闭包 → zip 24840 B，条目 `repro.wt`(180224B)、`README.md`(1360B)、`manifest.json`(3627B)、`findings.json`(2B)；manifest exchange_count=15、causal_edges=61。
- .wt 上传：POST `/api/import/wt` multipart 上传并自动打开 `orders-slice`（2 个交换），切回 orders；会话列表包含 `orders.wt`、`uploaded-slice.wt`、`studio-rec-verify.wt`、`har-verify.wt`、`ai.wt`。Mock YAML 导出：GET `/api/mocks/export` → 200（347 B）。

### 9.1 会话 slice / sanitize / merge 与安全/录制上限

- **slice**：`slice orders.wt --endpoint '*pay*'` → `testbed/evidence/orders-slice.wt`（2 个交换，0 条因果边）；加 `--with-causal` → `testbed/evidence/orders-slice-causal.wt`（15 个交换，61 条因果边）；`merge orders.wt orders-slice.wt` → `testbed/evidence/orders-merge.wt`（17 个交换）。
- **sanitize**：`testbed/evidence/orders-raw.wt`（122880 B，含合成 PII/密钥的未脱敏审计夹具，已由 .gitignore 排除不入库）→ `testbed/evidence/orders-sanitized.wt`；规则文件 `testbed/evidence/sanitize-rules.json`（regex=1、jsonpath=1）+ `--redact-leaks`；审计报告 `testbed/evidence/orders-sanitize-report.json`：before=44（{"api_key":8,"bank_card":12,"email":8,"jwt":8,"phone":8}）→ after=0（{}）；Studio 抽查确认自定义规则标记与原始收件人移除（`{"exchange_seq":5,"contains_customer_marker":true,"contains_zip_marker":true,"raw_recipient_removed":true}`）。
- **安全守卫**：非 loopback 监听无 token 被拒绝（record/ui 退出码 2/2，消息：`wiretwin record: refusing non-loopback listen address "0.0.0.0:19140": pass --auth-token <token> or explicitly opt in with --allow-insecure-remote `）；录制代理启用 token 后未授权 health/proxy=401/401，Bearer/header 均 200，录制 1 个交换；Studio 未授权=401、Bearer/header/query=200/200/200、静态资源=200。
- **录制上限**：`--max-exchanges 2` 连续 3 次请求状态 `200, 200, 507`，响应头 `X-Wiretwin-Limit: reached`，health stats accepted=2、recorded=2、limit_hits=1；落库交换数 2。
- **趋势 CLI**：`testbed/evidence/trend-history.wtdb` 记录真实报告 run：#1(health=100, regressions=0, breaking=0) → #2(health=0, regressions=32, breaking=24)；`baseline check --window 5` 退出码 0（baseline OK: consecutive degrading runs 2 < window 5），`--window 2` 退出码 1（consecutive degradation detected: 2 runs >= window 2）；Studio 差分自动写入趋势库 1 条 run（latest health=0, regressions=32）。
- 说明：5 连降窗口的算法边界由 Go 单测 `TestCheckConsecutiveDegradation` 覆盖；正式 CLI 使用两份真实 diff 报告（健康自比对 + 真实回归）验证窗口 5 放行、窗口 2 告警。

## 10. Web Studio 最终验证

- 验证输出：`testbed/evidence/ui-verification.json`；控制台错误 **0**，页面异常 **0**，外部 origin **0**。
- 因果图谱节点数：6；端点目录行数：6；差分活跃 Finding：32；Studio 内嵌差分 summary：regressions=32, breaking=24, masked=123, exit_code=1（`testbed/evidence/orders-studio-diff.json`）。
- 噪声三态交互（路径 `latency:p95:GET /api/v1/products/prod_tail`）：初始活跃回归 32 → 点击“标记为噪声”（ignore 规则）后 31 → 显示被屏蔽并点击“取消噪声”（strong 规则，按钮变为“恢复自动”）→ 点击“恢复自动”（auto 规则移除）后回归数恢复 32，最终规则数 0（与初始一致）。
- 响应式：900px 移动导航可见=true；390px 横向溢出检测={"sw":390,"iw":390,"bodySw":390}。
- 规则 YAML 导出入口：差分规则面板下载链接数=1；导出面板文件列表=["openapi.yaml","requirements.txt","test_wiretwin_contract.py","wiretwin_load_test.js",".wiretwin-rules.yaml"]；Rules YAML 预览含 `rules:`=true。
- 会话/录制/Mock 工作台 UI：会话行 12、当前会话卡片 1、录制表单 1、HAR/.wt 拖拽区 1、Mock 编辑器 1；从已录制请求预填 `/api/v1/products/prod_tail` → 保存后 API 规则数 1，内嵌回放热命中=true，Mock YAML 下载=`wiretwin-mocks.yaml`；删除后规则清空；.wt 上传会话=orders-slice（2 个交换，accept 含 .wt）。
- UI 会话切换：切换到 ai 会话=ai，切回 orders=orders。
- gRPC UI 面板：交换数 7，解码 RPC `approval.ApprovalService / GetApproval`，请求/响应列 2，WatchApprovals 逐帧解码 3 帧、server streaming 标记=1；Chat 双向流 badges=gRPC Protobufapproval.ApprovalService / Chatin GetApprovalRequest · out Approvalserver streamingclie、请求帧区块=1、解码帧卡片=6。
- 趋势面板 UI：历史基线行数=1、Sparkline=1、verdict=`基线稳定：连续退化 0 次 < 窗口 5`。
- 瀑布流组合筛选与复现包：初始行 15；SSE 筛选 0；4xx-5xx 1；关键词 8；仅回归 11；多选导出按钮 `导出复现包 (2)`、下载文件名 `wiretwin-repro-orders.zip`、含因果闭包默认=true。
- Inspector 排障：Copy-as-Code 覆盖 curl/fetch/python/pytest（`curl -X GET 'http://127.0.0.1:19101/api/v1/orders/ord_1001' \   -H 'Accept: */*'` …），复制按钮=`复制代码`；编辑重放将路径改为 ord_1002 后 Side-by-Side 面板=2、差异=12、结果头部=`录制 200  → 实际 2001.31 ms · 642 B12 条差异`。
- WS 心跳折叠：默认折叠 bubbles=13，展开心跳后 bubbles=19、heartbeat badges=6，重新折叠恢复=13；开关文案=`折叠心跳 (6)`。
- LLM 语义分轨 UI：交换数=7；OpenAI 面板头=`LLM 语义分轨gpt-4o-miniopenaichat_completionsstreamingfinish: tool_calls`、Tool Calls=1（get_weather，args valid JSON）、思考链=`展开 / 折叠思考链内容The user asks about weather; call the weather tool.`、正文=`I will check the weather.`；Anthropic 面板头=`LLM 语义分轨claude-3-7-sonnetanthropicanthropic_messagesnon-streamfinish: end_turn`、tools=["get_weather"]。
- 内嵌回放：running=true；遥测请求总数=24，混沌分屏布局与 RPS 图表均渲染。
- 截图（30 张，位于 `docs/screenshots/`）：`01-overview.png`、`02-endpoints.png`、`04-traffic.png`、`21-inspector-code.png`、`22-inspector-replay.png`、`03-graph.png`、`03-graph-edge.png`、`03-graph-causal.png`、`05-diff.png`、`05-diff-findings.png`、`05-diff-unified.png`、`07-export.png`、`08-palette.png`、`09-overview-light.png`、`06-chaos.png`、`18-sessions.png`、`10-medium-1280.png`、`11-mobile-900.png`、`12-phone-390.png`、`13-ai-sse-player.png`、`14-ai-raw-frames.png`、`15-ai-hex.png`、`23-collab-heartbeats.png`、`16-collab-ws-player.png`、`17-collab-ws-hex.png`、`19-grpc.png`、`20-grpc-stream.png`、`24-grpc-bidi.png`、`25-llm-panel.png`、`26-llm-anthropic.png`。

## 11. 复现命令

```bash
cd F:/WireTwin
./bin/wiretwin.exe record --upstream http://127.0.0.1:<v1> --listen 127.0.0.1:<proxy> --out testbed/evidence/orders.wt --redact hmac --salt-file <tmp-salt> --name orders
node testbed/scenarios/run_scenarios.mjs orders http://127.0.0.1:<proxy> v1
./bin/wiretwin.exe analyze testbed/evidence/orders.wt --json --junit testbed/evidence/orders-analysis.xml --sarif testbed/evidence/orders-analysis.sarif
./bin/wiretwin.exe diff testbed/evidence/orders.wt --target-a http://127.0.0.1:<v1> --target-b http://127.0.0.1:<v2> --report testbed/evidence/orders-diff.md --json --junit testbed/evidence/orders-diff.xml --sarif testbed/evidence/orders-diff.sarif --rounds 10
./bin/wiretwin.exe export testbed/evidence/orders.wt --format openapi --out testbed/evidence/exports/orders
./bin/wiretwin.exe export testbed/evidence/orders.wt --format rules --out testbed/evidence/exports/orders
./bin/wiretwin.exe diff testbed/evidence/orders.wt --target-a http://127.0.0.1:<v1> --target-b http://127.0.0.1:<v1> --safe-only --allow-path "POST /api/v1/orders" --header "X-Verify: 1" --auth-hook "echo Authorization: Bearer verify-token" --before-round "echo before" --after-round "echo after" --report testbed/evidence/orders-auth-safe-diff.md --json
./bin/wiretwin.exe replay testbed/evidence/orders.wt --listen 127.0.0.1:18082 --safe-only --header "X-Demo: 1" --auth-hook "echo Authorization: Bearer verify-token"
./bin/wiretwin.exe record --upstream h2c://127.0.0.1:<grpc-v1> --listen 127.0.0.1:<proxy> --out testbed/evidence/grpc.wt --redact hmac --salt-file <tmp-salt> --name grpc
node testbed/scenarios/run_scenarios.mjs grpc http://127.0.0.1:<proxy> v1
./bin/wiretwin.exe analyze testbed/evidence/grpc.wt --proto testbed/cmd/testbed/approval.proto --json --junit testbed/evidence/grpc-analysis.xml --sarif testbed/evidence/grpc-analysis.sarif
./bin/wiretwin.exe analyze testbed/evidence/grpc.wt --grpc-reflect http://127.0.0.1:<grpc-v1> --json
./bin/wiretwin.exe diff testbed/evidence/grpc.wt --target-a http://127.0.0.1:<grpc-v1> --target-b http://127.0.0.1:<grpc-v2> --proto testbed/cmd/testbed/approval.proto --rounds 3 --report testbed/evidence/grpc-diff.md --json
./bin/wiretwin.exe record --upstream https://127.0.0.1:<grpc-tls-v1> --insecure-upstream --listen 127.0.0.1:<proxy> --out testbed/evidence/grpc-tls.wt --redact hmac --salt-file <tmp-salt> --name grpc-tls
node testbed/scenarios/run_scenarios.mjs grpc http://127.0.0.1:<proxy> v1
./bin/wiretwin.exe record --upstream http://127.0.0.1:<llm-v1> --listen 127.0.0.1:<proxy> --out testbed/evidence/llm.wt --redact hmac --salt-file <tmp-salt> --name llm
node testbed/scenarios/run_scenarios.mjs llm http://127.0.0.1:<proxy> v1
./bin/wiretwin.exe analyze testbed/evidence/llm.wt --json
./bin/wiretwin.exe diff testbed/evidence/llm.wt --target-a http://127.0.0.1:<llm-v1> --target-b http://127.0.0.1:<llm-v2> --rounds 3 --format pr-comment --report testbed/evidence/llm-pr-comment.md --json
./bin/wiretwin.exe record --upstream http://127.0.0.1:<orders-v1> --listen 127.0.0.1:<proxy> --out testbed/evidence/orders-raw.wt --redact off --name orders-raw
node testbed/scenarios/run_scenarios.mjs orders http://127.0.0.1:<proxy> v1
./bin/wiretwin.exe sanitize testbed/evidence/orders-raw.wt --out testbed/evidence/orders-sanitized.wt --rules testbed/evidence/sanitize-rules.json --redact-leaks --report testbed/evidence/orders-sanitize-report.json --json
./bin/wiretwin.exe slice testbed/evidence/orders.wt --out testbed/evidence/orders-slice.wt --endpoint "*pay*" --name orders-slice --force
./bin/wiretwin.exe slice testbed/evidence/orders.wt --out testbed/evidence/orders-slice-causal.wt --endpoint "*pay*" --with-causal --name orders-slice-causal --force
./bin/wiretwin.exe merge testbed/evidence/orders.wt testbed/evidence/orders-slice.wt --out testbed/evidence/orders-merge.wt --name orders-merge --force
./bin/wiretwin.exe baseline record --db testbed/evidence/trend-history.wtdb --report testbed/evidence/orders-auth-safe-diff.json
./bin/wiretwin.exe baseline record --db testbed/evidence/trend-history.wtdb --report testbed/evidence/orders-diff.json
./bin/wiretwin.exe baseline check --db testbed/evidence/trend-history.wtdb --window 5 --json
./bin/wiretwin.exe baseline check --db testbed/evidence/trend-history.wtdb --window 2 --json
./bin/wiretwin.exe record --upstream http://127.0.0.1:<orders-v1> --listen 127.0.0.1:<proxy> --out <tmp.wt> --auth-token <token> --max-exchanges 2 --redact hmac --salt-file <tmp-salt>
./bin/wiretwin.exe shadow --primary http://127.0.0.1:<orders-v1> --candidate http://127.0.0.1:<orders-v2> --listen 127.0.0.1:<shadow> --mirror-writes --report testbed/evidence/shadow-report.md --json testbed/evidence/shadow-report.json
./bin/wiretwin.exe shadow --primary http://127.0.0.1:<primary> --candidate http://127.0.0.1:<slow-candidate> --listen 127.0.0.1:<shadow> --max-inflight 2 --max-queue 2 --drop-policy newest --report testbed/evidence/shadow-isolation-report.md --json testbed/evidence/shadow-isolation-report.json
./bin/wiretwin.exe replay testbed/evidence/orders.wt --listen 127.0.0.1:18081 --seed 42 --mock-file <mocks.yaml>
./bin/wiretwin.exe ui testbed/evidence/grpc.wt --listen 127.0.0.1:18090 --proto testbed/cmd/testbed/approval.proto
./bin/wiretwin.exe ui testbed/evidence/llm.wt --listen 127.0.0.1:18092 --no-replay
./bin/wiretwin.exe ui testbed/evidence/orders.wt --listen 127.0.0.1:18091 --mock-file <mocks.yaml> --trend-db testbed/evidence/trend-history.wtdb
./bin/loadgen.exe -url http://127.0.0.1:18081/api/v1/orders/ord_1001 -concurrency 32 -duration 5s -warmup 500ms -json
node testbed/verify.mjs   # 重新生成全部正式证据、报告与 UI 截图
```

## 12. 正式证据文件索引

- 会话：`orders.wt`、`ai.wt`、`collab.wt`、`grpc.wt`、`grpc-tls.wt`、`llm.wt`、`noise-self.wt`、`orders-sanitized.wt`、`orders-slice.wt`、`orders-slice-causal.wt`、`orders-merge.wt`（salt 仅在 OS 临时目录，不入库；`orders-raw.wt` 为未脱敏合成泄露夹具，由 verify 生成但不入库）
- 分析：`*-analysis.json`、`*-analysis.xml`、`*-analysis.sarif`、`grpc-analysis-reflect.json`、`llm-analysis.json`、`noise-self-analysis.json`
- 差分：`*-diff.json`、`*-diff.md`、`*-diff.xml`、`*-diff.sarif`、`*-self-diff.*`、`noise-self-diff.*`、`llm-pr-comment.md`、`llm-diff.json`
- 导出：`exports/<service>/openapi.yaml`、`test_wiretwin_contract.py`、`requirements.txt`、`wiretwin_load_test.js`、`.wiretwin-rules.yaml`、`repro-bundle.zip`
- 增强能力：`orders-auth-safe-diff.json`、`orders-auth-safe-diff.md`、`orders-replay-safe.json`、`transforms-security.json`、`orders-sanitize-report.json`、`sanitize-rules.json`、`trend-history.wtdb`
- gRPC / TLS / LLM / Shadow / Studio 工作台：`grpc-diff.*`、`grpc-tls.*`、`grpc-tls-analysis.json`、`grpc-scenario.log`、`grpc-tls-scenario.log`、`llm-scenario.log`、`shadow-report.*`、`shadow-isolation-report.*`、`logs/shadow.log`、`studio-workspace.json`
- 测试日志：`*-pytest.txt`、`*-k6-check.txt`、`logs/*`
- 回放：`orders-replay-crud.json`、`orders-replay-load.json`、`orders-replay-strict.json`、`ai-chaos-trace.json`、`ai-chaos-telemetry.json`、`ai-chaos-hotupdate.json`
- Studio/UI：`orders-studio-diff.json`、`ui-verification.json`、`docs/screenshots/01..26-*.png`（含 `18-sessions.png`、`19-grpc.png`、`20-grpc-stream.png`、`21-inspector-code.png`、`22-inspector-replay.png`、`23-collab-heartbeats.png`、`24-grpc-bidi.png`、`25-llm-panel.png`、`26-llm-anthropic.png`）

## 13. 本轮全面审查与修复记录（2026-12-31）

在基线 `e26e0b8` 之上完成全模块代码、界面/UI、人因体验与多语言适配审查，修复确认的潜在缺陷并新增 26 个回归测试（全仓共 145 个 `Test*` 函数）；`go vet ./...`、`go test ./... -count=1`、`CGO_ENABLED=1 go test -race ./... -count=1` 全部通过。

- 后端根因修复：storage 并发写入串行化与会话稳定排序；sessionops `Slice` 时间范围、`Merge` 空输入、`sanitize` 编码/二进制/路径模板脱敏与 JSON 尾随校验；codec 多编码与 256MB 解压上限；proxy 大小解析/预览脱敏/WS 超时竞态/HAR 空路径；replay WS 静态路由优先、GraphQL 未知操作 404、状态码规范化、遥测秒桶、Mock 头注入校验；diff 超时/h2c/64MB 响应体与 JSON 尾随；infer O(n²) 消除；exporter k6 注释注入；shadow 请求体 64MB 上限与 Finding ID；Studio 深拷贝、上传清理、导入互斥与帧 Hex 截断；redact 畸形 query 回退与空 Content-Type 嗅探；trend 报告校验；CLI 帮助补全、监听失败清理与 rounds 校验。
- 前端与多语言：URL token 清理、trends 请求序号、混沌 YAML 严格校验、Hex 截断提示、会话加载竞态/跨会话选择/焦点与键盘可达性/复制降级/防重复提交等体验修复；英文界面审计 76 次扫描仅剩语言按钮原生标签 `中文`（预期），0 console/page error，390px 无横向溢出，`wt.lang` 切换与重载持久化正常；审计原始结果 `testbed/evidence/i18n-audit.json`。
- 正式复验（`node testbed/verify.mjs`，97.1s）：`ALL VERIFICATION CHECKS PASSED`；12/12 埋雷；`noise-self` 0 回归/80 噪声屏蔽；orders/ai/collab 自比对 0 回归（屏蔽 111/19/12）；orders/ai/collab diff 32/6/5 活跃回归；gRPC 20 回归/噪声 17；LLM 24 回归/噪声 20；Shadow 15/15/15、9 活跃、噪声 141；Shadow 隔离 mirrored=6/dropped=37/P99 Δ -0.188ms；sanitize 44→0；loadgen 445,417 请求、0 errors、89,072.1 RPS、P50 0.509ms、P95 1.030ms、P99 1.309ms、Max 6.689ms；Web Studio 0 console/page error、0 外部 origin、30 张截图。
- 交叉编译：Linux amd64/arm64、macOS amd64/arm64、Windows amd64 五目标通过；`linux/amd64` 剥离后 17,408,160 B（约 16.6 MiB）。
- 未验证项：Docker CLI 不可用，镜像与 Compose 未实际构建；GitHub Actions 未在远端实际触发；Fuzz 冒烟沿用历史记录，本轮未重跑。

> 所有数据均由 `testbed/verify.mjs` 当次真实运行采集；未使用模拟 UI 数据或硬编码测试结果。
