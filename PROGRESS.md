# WireTwin 长程进度与门禁证据账本

- 项目路径：`F:\WireTwin`
- 完成日期：2026-12-31
- 最终二进制：`bin/wiretwin.exe` — `wiretwin 1.0.0 (windows/amd64)`，SHA-256 `fcc93e4195f6bd220abe0e6041a325af228903ded0feff80f71d78c6dcdada40`（25,436,672 B）
- 辅助二进制：`bin/testbed.exe`（SHA-256 `6d558cd5a4766bd7a77d42763ac11f610427a49340cb7a1ee53fedc7daab0529`）、`bin/loadgen.exe`（SHA-256 `faa18c2a3bf0c8469443e33e27d5da5bc3b7451ddfd992911e4535e1d3cc4411`）
- 工具链：Go 1.27.5（`F:\Tools\go`）、MinGW-w64（`F:\Tools\mingw64\mingw64`，仅 `-race` 需要 CGO）、Node v24.16.0、Python 3.12.4 + pytest 9.2.0
- 正式端到端报告：[testbed/verification_report.md](testbed/verification_report.md)
- 证据根目录：`testbed/evidence/`；截图：`docs/screenshots/`（30 张）
- 最终验证（2026-12-31 12:54–12:56 CST，日志 `testbed/evidence/logs/verify-final.log`，正式报告与 `verification-summary.json` 保留）：`ALL VERIFICATION CHECKS PASSED`（97.6s）

## 门禁总览

| 阶段 | 门禁要求 | 实测结果 | 状态 |
| :--- | :--- | :--- | :---: |
| Gate 1 | storage/proxy/redact `-race` 全绿；代理额外 P99 < 5ms；100MB 流式内存增量 < 50MB；`PRAGMA integrity_check = ok` | 全绿；额外 P99 **0.000ms**；100MB 堆增量 **12.32MB**；完整性测试通过 | ✅ |
| Gate 2 | 5 组复杂业务流；聚类与因果边准确率 >= 95%；有效 FSM 无死循环 | 5 组准确率全部 **1.000**（边 7/7、6/6、3/3、3/3、7/7）；Tarjan 环路守卫测试通过 | ✅ |
| Gate 3 | 同后端 10 轮自比对误报 0%；类型漂移/缺失/数组破坏/+30ms 尾延迟检出 100%；退出码与 JSON/JUnit/SARIF 校验 | 真实 `noise-self` 同实例 10 轮 **0 回归 / 78 噪声屏蔽**；全量自比对 0 回归（屏蔽 130/20/12）；注入测试全绿；报告解析通过 | ✅ |
| Gate 4 | 同 Seed 5 次混沌回放字节/故障/序号 100% 一致；未知 ID 冷启动与高并发动态创建 `-race` 无竞态 | `TestChaosTraceDeterminismFiveRuns` 通过；动态 CRUD/并发/热更新 `-race` 通过；真实混沌回放 413 trace 事件 | ✅ |
| Gate 5 | OpenAPI 3.1 结构合法；生成 pytest 直接执行全部通过 | OpenAPI 三服务导出内置校验通过；pytest **15 + 4 + 1 passed**；k6 `node --check` 通过 | ✅ |
| Gate 6 | 前端生产构建 0 TS 错误、0 外部 CDN；Studio API/静态资源/主题/核心视图 0 控制台错误 | `npm run build` 成功（`tsc --noEmit` + vite）；0 外部运行时请求；UI 验证 **0 console/page error、0 外部 origin** | ✅ |
| Gate 7 | 3 靶机 `record→analyze→replay(混沌)→diff→export` 全链路；>=11/12 埋雷；0 噪声误报；生成报告 | **12/12 埋雷**；0 误报；三服务 pytest 全通过；最终 loadgen 80,397.4 RPS；报告已生成 | ✅ |
| Gate 8 | Fuzz >= 1,000,000 次 0 崩溃；2 轮可量化优化；`go test -race ./...` 全绿；回放 >= 5,000 RPS；`git status` 整洁；独立二进制 | 历史 Fuzz 累计 **1,250,000 次 0 崩溃** + 本轮 5 个 Fuzz 冒烟 **535,195 次 0 崩溃**；2 轮优化（JSON 32.8×、SSE 27.2×、Engine 33.3×）；最终全量 test/race 全绿（158 Test 函数）；loadgen **80,397.4 RPS**；独立运行通过；最终本地提交 | ✅ |
| Gate 9（增强轮） | 通用状态推断、gRPC `.proto`/Reflection、鉴权/只读/钩子、Live Shadow Diff、Studio 录制/多会话/HAR/Mock、规则 YAML 导出、前端拆分、CI/跨平台 | 全部实现并通过真实端到端证据与 UI 截图（30 张）；跨平台编译 5 目标通过 | ✅ |
| Gate 10（第三轮全量优化） | LLM/MCP 语义、TLS h2 与 gRPC 双向流、slice/sanitize/merge、趋势基线与 PR Comment、Studio 排障体验、安全/背压/录制上限、前端拆分与 Docker/Release CI | 全部实现；`go test ./...` / `-race` 全绿（158 Test 函数）；Fuzz 冒烟通过；verify 全绿；UI 0 错误/30 截图；Docker CLI 缺失已如实说明，Release 5 目标交叉编译通过 | ✅ |
| Gate 11（第二轮全面审查与回归） | 并发锁序、请求体/JSON 严格校验、回放重定向与响应上限、Shadow 长流与 Date 噪声、k6/pytest WS 导出、CLI 输出防护、SSE/spool/前端状态稳健性 | 全部修复并新增 13 个回归测试（全仓 158 Test 函数）；`go vet`/`go test`/`-race` 全绿；5 个 Fuzz 冒烟 535,195 次 0 崩溃；verify 97.6s 全绿；英文审计 76 次扫描 0 非预期中文；5 目标交叉编译通过 | ✅ |

---

## 第五轮交付（第二轮全面审查与回归修复，2026-12-31）

在基线 `0db99f0` 之上完成第二轮应用级全面审查，覆盖后端全部包、CLI、导出器与 Web Studio 前端；本轮不重写架构、不弱化既有测试，修复确认的潜在缺陷并补充回归测试。最终二进制 SHA-256 `fcc93e4195f6bd220abe0e6041a325af228903ded0feff80f71d78c6dcdada40`（25,436,672 B），新增 13 个回归测试，全仓共 **158 个 `Test*` 函数**，五个 Fuzz 冒烟已本轮重跑。

| 审查域 | 本轮修复与优化 |
| :--- | :--- |
| 录制 / 会话并发锁序 | 统一 `importMu -> recordMu -> stateMu` 锁序；`handleSessionOpen` 解码后再持 `importMu`；`handleRecordStop` 持 `importMu` 贯穿 stop 与 `switchSession`；`stopRecordingInternal` 全程持 `recordMu` 完成 Shutdown/Close/Checkpoint 与清理；`handleRecordStart` 在 `recordMu` 前取 `sessionPathSnapshot`；`/api/record/status` 脱离外层 `stateMu.RLock` 消除反向锁；新增 `TestStudioRecordStopSerializesWithStart`、`TestStudioRecordStopSerializesWithSessionOpen` |
| 请求体 / 严格 JSON | 新增 `readBodyLimited`、`decodeJSONStrict`、`decodeJSONRequest` 与统一 413/400 错误；接入 session open、HAR JSON、record start、diff run、noise、export JSON、replay send、export repro、mocks save、chaos update（128KB）；超限返回 413 `request body too large`，非法/尾随 JSON 返回 400 且保留既有错误文案 |
| 编辑重放 | `handleReplaySend` 设置 `CheckRedirect` 返回 `http.ErrUseLastResponse` 禁止跟随重定向；读取错误返回 502 `read replay response: ...`；响应体超过 8MB 返回 502 `replay response body exceeds 8MB limit`；新增 `TestStudioReplaySendRedirectAndBodyLimits` |
| Shadow | `comparePair` 两侧均跳过 `date` 响应头；primary 客户端不再设置覆盖整个响应体的总超时，改为 `ResponseHeaderTimeout`/`TLSHandshakeTimeout = cfg.Timeout`，允许长流式响应；新增 `TestShadowIgnoresDateOnBothSides`、`TestShadowPrimaryAllowsLongStreamingResponse` |
| 导出器 | k6 WebSocket 发送应用 `applyPath`/`applyQuery` 并支持二进制 `b64decode`；pytest 增加 WS 纯文本预期、文本断言、runner 文本捕获与 `run_ws(step, flow)` 路径/query/文本载荷替换；`exporter_test.go` 增加二进制 C2S 与纯文本 S2C 帧验证 |
| CLI | `record` 仅 `hmac` 模式加载 salt；先校验 upstream/listen/`--max-size` 并绑定 listener，再打开输出 store 与创建会话；HAR 导入先校验文件，失败清理本次新建输出；`slice`/`sanitize`（含 `--report`）/`merge` 增加同路径输出防护；新增 `TestCLIRecordValidationAndOutputGuards` |
| codec / reqopt / LLM / 代理 | `SniffMagic` gzip 放宽为 `1f 8b 08`；`reqopt` 用 `httpguts.ValidHeaderFieldName/Value` 并拒绝 JSON 头值控制字符；`llm.parseSSE` 传递 path 支持 SSE 路径回退；SSE 支持 CR/CRLF/CR-only 行结束并修正注释行不置字段/纯注释不派发事件；spool 错误传播并在 `ex.Meta` 记录 `request_capture_error`/`response_capture_error`，捕获失败时不改写 Content-Length；WS 升级拒绝响应改为 `Open()+io.Copy` 流式回写 |
| 前端稳健性 | `useStudioData.resetForSession` 清空旧会话状态；`App.tsx` 会话切换递增 epoch/seq、清 `diffActionError`、重置 busy 并防过期 diff/noise 响应；`toggleNoise` 同步 `selectedFinding`；`paletteItems` 依赖补全；`DiffView` 结果变化重置 `compareId`；`GraphView` 选中边清除节点选中；`CommandPalette` clamp 选中索引；`OverviewView` 趋势刷新去重；`SessionsView` 用 `util.copyText`；`CopyButton` 清理定时器 |

**最终验证结果（2026-12-31 12:54–12:56 CST，`node testbed/verify.mjs` 97.6s）**：

- `npm --prefix web run build`（`tsc --noEmit` + vite）通过，`internal/server/dist` 已重建并嵌入二进制；`go vet ./...` 通过；`go test ./... -count=1` 与 `CGO_ENABLED=1 go test -race ./... -count=1` 全绿（158 个 `Test*` 函数）；日志 `testbed/evidence/logs/go-test.log`、`go-test-race.log`。
- Fuzz 冒烟本轮全部重跑 PASS：`FuzzCompareJSONValues` 57,162、`FuzzClusterPaths` 155,960、`FuzzCausalExtraction` 52,270、`FuzzParseSSE` 138,575、`FuzzReadWSFrame` 131,228 次执行，合计 **535,195 次、0 崩溃**；日志 `testbed/evidence/logs/fuzz-round2.log`。
- 正式端到端：`ALL VERIFICATION CHECKS PASSED`；12/12 埋雷；`noise-self` 0 回归 / 78 噪声屏蔽；orders/ai/collab 自比对 0 回归（屏蔽 130/20/12）；orders/ai/collab diff 32/6/5 活跃回归（屏蔽 114/20/9）；Shadow 15/15/15、9 活跃、噪声 123；Shadow 隔离 forwarded=43、mirrored=6、dropped=37、mirror_errors=0、P99 1.349ms → 1.523ms（Δ +0.174ms）；sanitize 46→0（api_key 8、bank_card 14、email 8、jwt 8、phone 8）；趋势窗口 5/2 退出码 0/1；Studio 工作台趋势 2 条 run、degraded=true，Studio 独立趋势库 1 条 run、window=5 degraded=false。
- loadgen（32 并发 5s）：401,991 请求 / 0 errors / **80,397.4 RPS** / P50 0.515ms / P95 1.077ms / P99 1.548ms / Max 6.203ms。
- Studio 工作台：Mock HTTP 209 / 延迟 13ms / YAML 347 B；HAR 1 交换；`.wt` 上传 orders-slice 2 交换；一键录制 1 交换且录制中切换会话 409；编辑重放修改路径 10 条差异；最小复现包 24,585 B（15 交换 / 61 因果边）。
- Web Studio：0 console/page error、0 外部 origin、30 张截图、390px 无横向溢出；英文界面审计 76 次扫描 0 非预期中文残留（仅预期 `中文`），`wt.lang` 切换与重载持久化正常。
- 交叉编译：Linux amd64/arm64、macOS amd64/arm64、Windows amd64 五目标通过；`linux/amd64` 剥离后 17,416,352 B（约 16.6 MiB）；`windows/amd64` SHA-256 与 `bin/wiretwin.exe` 一致。
- 未验证项（如实说明）：Docker CLI 不可用，`docker build`/`docker compose` 未实际运行；GitHub Actions 未在远端实际触发。

---

## 第四轮交付（首轮全面审查与缺陷修复，2026-12-31，历史记录）

在基线 `e26e0b8` 之上完成全模块代码、界面/UI、人因体验与多语言审查，修复确认的潜在缺陷并补充回归测试；本轮不重写架构、不弱化既有测试。最终二进制 SHA-256 `c695cad6449652b6315a4f6d065a895a6ae08223e6d6ef7348e9112ff423ceda`，新增 26 个回归测试，全仓共 **145 个 `Test*` 函数**。

| 审查域 | 本轮修复与优化 |
| :--- | :--- |
| 存储 / 会话变换 | `CreateExchange` 写锁串行化避免并发 seq 冲突；`LatestSession/ListSessions` 加 `rowid DESC` 稳定同时间戳排序；`Slice` 仅时间范围选择器可用；`Merge` 拒绝全 nil 输入；`sanitize` 支持二进制直通、压缩编码解码/重编码失败回退、JSON 尾随拒绝、Path/Template/Host/GraphQLOp/SessionKey 脱敏与泄露审计扩展 |
| 协议 / 代理 / 编解码 | `codec.Encode` 支持逗号分隔多编码，`Decode` 限制解压 256MB；`ParseByteSize` 拒绝 NaN/Inf/溢出；代理预览空 Content-Type 仅合法 UTF-8 当文本、压缩预览基于脱敏数据；修复 WS 超时竞态与请求 spool 清理、握手失败记录、帧拷贝；HAR 空路径归一为 `/` |
| 回放 / 差分 | WS 路由按静态段数优先；GraphQL 未知操作返回 404 `no_graphql_operation`；Mock 头名/值拒绝 CR/LF/控制字符；状态码规范化防 panic；遥测按秒桶聚合；SSE/带宽延迟支持 context 取消；diff 增加 JSON 尾随校验、HTTP 超时、64MB 响应体上限与 h2c 客户端 |
| 推断 / 导出 / Shadow | 端点时长聚合改 map 消除 O(n²)；JSON 解码严格校验尾随；k6 会话名替换 CR/LF 防注释注入；OpenAPI 格式选择确定；Shadow 请求体 64MB 上限 413、Finding ID 稳定为 `shadow-<job>-<n>`、噪声分类移出锁外、文本判定严格 UTF-8 |
| Studio 后端 | `cloneDiffResult` 深拷贝全部切片；`.wt`/HAR 上传与录制加 `importMu` 互斥、multipart 内存阈值、失败/重命名后清理 `-wal/-shm` 与临时文件；会话切换先校验新 store/分析/Mock 再提交；帧详情仅截断 Hex/Base64（64KB）并保留完整 Text，前端显示截断标记；Overview 协议排序与 diff 计数快照一致 |
| 脱敏 / 趋势 / CLI | `RedactJSON`/`RedactJWT` 拒绝尾随；畸形 query 回退逐项脱敏敏感键与 PII（保留 `not a query%%` 等非敏感原样）；空 Content-Type 嗅探 JSON/文本；趋势报告必须含 `summary` 对象；CLI 帮助补全隐藏 flags，监听失败关闭 recorder/proxy，diff/ui 校验 rounds 1–50 |
| 前端 / 人因 / 多语言 | 会话加载序号防过期响应、跨会话选择与分栏布局稳健；URL token 在 localStorage 失败时仍从地址栏移除；Overview trends 请求序号；`parseChaosYAML` 拒绝未知字段并校验状态码/比率/延迟范围；Hex 视图显示截断标记；修复对话框/焦点/键盘/复制降级/防重复提交/加载与错误状态；英文审计 76 次扫描仅剩语言按钮原生标签 `中文`（预期），0 console/page error，390px 无横向溢出 |

**最终验证结果（2026-12-31 10:18–10:20 CST，`node testbed/verify.mjs` 97.1s）**：

- `npm --prefix web run build`（`tsc --noEmit` + vite）通过，`internal/server/dist` 已重建并嵌入二进制；`go vet ./...` 通过；`go test ./... -count=1` 与 `CGO_ENABLED=1 go test -race ./... -count=1` 全绿（145 个 `Test*` 函数）。
- 正式端到端：`ALL VERIFICATION CHECKS PASSED`；12/12 埋雷；`noise-self` 0 回归 / 80 噪声屏蔽；orders/ai/collab 自比对 0 回归（屏蔽 111/19/12）；orders/ai/collab diff 32/6/5 活跃回归；gRPC 20 回归 / 噪声 17；LLM 24 回归 / 噪声 20；Shadow 15/15/15、9 活跃、噪声 141；Shadow 隔离 forwarded=43、mirrored=6、dropped=37、P99 Δ -0.188ms；sanitize 44→0；趋势窗口 5/2 退出码 0/1。
- loadgen（32 并发 5s）：445,417 请求 / 0 errors / **89,072.1 RPS** / P50 0.509ms / P95 1.030ms / P99 1.309ms / Max 6.689ms。
- Web Studio：0 console/page error、0 外部 origin、30 张截图；英文界面审计 76 次扫描 0 非预期中文残留，`wt.lang` 切换与重载持久化正常。
- 交叉编译：Linux amd64/arm64、macOS amd64/arm64、Windows amd64 五目标通过；`linux/amd64` 剥离后 17,408,160 B（约 16.6 MiB）。
- 未验证项（如实说明）：Docker CLI 不可用，`docker build`/`docker compose` 未实际运行；GitHub Actions 未在远端实际触发；Fuzz 冒烟沿用历史记录（本轮未重跑）。

---

## 增强轮交付（2026-12-30 第二轮）

在基线 `a8edbcc` 之上按完整清单补齐并验证以下能力（全部已进入源码、测试、正式证据与最终二进制）：

| 能力 | 实现与验证证据 |
| :--- | :--- |
| 通用回放状态推断 | `internal/replay/engine.go` 移除 cancel/pay 业务词启发式，`inferStateRules()` 基于录制样本推断状态字段/冲突状态；`TestEngineGenericStateInferenceNonStandardNaming`（phase Pending/Rejected/Approved + approve/reject 409）通过 |
| 鉴权 / 只读 / 轮次钩子 | 新包 `internal/reqopt`：header 解析、auth-hook（JSON / `Name: Value` 行）、shell 命令（Windows 临时 `.cmd` / Unix `sh -c`）、safe-only/allow-path；`diff`/`replay` 支持 `--header`、`--auth-hook`、`--safe-only`、`--allow-path`、`--before-round`、`--after-round`；正式验证 48 次鉴权请求 0 未授权、跳过 3 个危险交换 |
| 规则 YAML 导出 | `export --format rules`、`/api/rules/export`、前端 ExportModal Rules YAML 页签与 DiffView 下载；`model.NoiseRule` snake_case yaml omitempty；导出 `.wiretwin-rules.yaml` 回灌 `analyze --rules` 通过 |
| gRPC Protobuf 语义解码 | 新包 `internal/grpcproto`：proto3 子集解析、wire 编解码、length-prefixed 帧（含 gzip）、FileDescriptorSet 与 h2c/TLS Server Reflection；CLI `--proto`/`--proto-dir`/`--grpc-reflect` 接入 `analyze`/`diff`/`ui`；Studio `/api/exchanges/{id}` 返回 `grpc` 解码信息与前端 `GrpcPanel`；`grpc.wt` 6 交换，噪声字段 `$.trace_id`/`$.updated_at`，Reflection 同样识别；`diff --proto` 14 回归（`$.amount` 12.5→13.5、`$.decision` PENDING→APPROVED、Watch 第二帧 APPROVED→REJECTED），噪声屏蔽 12 |
| Live Shadow Diff | 新包 `internal/shadow` + CLI `shadow`：异步镜像代理、默认仅 GET/HEAD/OPTIONS（`--mirror-writes` 放开写）、采样、动态噪声模型、JSON 语义/状态/头/二进制比较、延迟窗口、loopback 管理端点、Markdown/JSON 报告；orders v1→v2 转发/镜像/比较 15，活跃发现 9（6 TYPE_DRIFT + 3 SCHEMA_BREAK），噪声屏蔽 126 |
| Studio 一键录制 / 多会话 / HAR / Mock | `internal/server/workspace.go`：`/api/sessions`、`/api/session/open`、`/api/record/status|start|stop`（进程内代理、默认 `127.0.0.1:0`、停止自动打开）、`/api/import/har`（multipart/JSON，自动分析并切换）、`/api/mocks`（`.wiretwin-mocks.yaml` sidecar 持久化 + 回放热更新）；`SessionsView.tsx` 可视化工作台；正式验证 orders⇄ai 切换、Mock 命中 HTTP 209 + `X-Wiretwin-Mock: mock-verify` + 延迟 14ms、HAR 导入 1 交换、一键录制 1 交换且录制中切换 409 |
| 前端样式与状态拆分 | 删除单文件 `styles.css`，拆分为 `web/src/styles/{index,base,components,shell,overlays,overview,endpoints-graph,traffic,diff,chaos,workspace,responsive}.css`；`App.tsx` 接入 `state/useStudioData.ts` 与 `components/{Topbar,Sidebar,Dock}.tsx`；`npm run build` 46 modules 0 TS 错误 |
| 跨平台与 CI | `.github/workflows/ci.yml`（ubuntu/windows/macos 矩阵、Go+Node 构建、`go test`、非 Windows `-race`、Ubuntu fuzz smoke、Linux/macOS/Windows 交叉编译）；`scripts/build.sh`/`build.ps1`；本机交叉编译 Linux amd64/arm64、macOS amd64/arm64、Windows amd64 通过 |
| 测试与证据 | 全量 `go test ./...` 与 `CGO_ENABLED=1 go test -race ./...` 全绿（87 个 Test 函数）；新增 `internal/grpcproto`、`internal/reqopt`、`internal/shadow`、`internal/server/workspace_test.go` 等测试；`testbed/verify.mjs` 新增 gRPC/Shadow/Studio 工作台检查并全绿；`final_ui_verify.mjs` 新增 Sessions 视图、Mock 保存/热应用/删除、会话切换、gRPC 解码/流式面板检查，0 控制台/页面错误、0 外部 origin；截图 24 张（新增 `18-sessions.png`、`19-grpc.png`、`20-grpc-stream.png`） |

最终验证（2026-12-30 19:28 CST，第二轮历史记录，日志 `testbed/evidence/logs/verify-run.log`）：`ALL VERIFICATION CHECKS PASSED`；loadgen 348,391 请求 / 0 errors / **69,677.6 RPS** / P50 0.532ms / P95 1.272ms / P99 1.455ms / Max 5.135ms；证据 `testbed/evidence/studio-workspace.json`、`shadow-report.*`、`grpc-analysis*`、`grpc-diff.*`；独立二进制运行日志 `testbed/evidence/logs/gate8-standalone.log`（第二轮 SHA-256 `d8cf88f0b03081886c9900037820d428100b43b9767c06d544d7311d8fd4f5e2`）。

> 以下 Gate 1–8 详细章节保留第二轮历史实测记录；第三轮最终数据以文首与下方“第三轮交付”章节为准。

---

## 第三轮交付（7 模块全量优化，2026-12-30）

在基线 `e5ec939` 之上完成 7 模块全量落地；最终二进制 SHA-256 见文首；正式报告：[testbed/verification_report.md](testbed/verification_report.md)，UI 验证：`testbed/evidence/ui-verification.json`。

| 模块 | 实现与验证证据 |
| :--- | :--- |
| 1. 安全 / 背压 / 录制上限 | `internal/netguard` 非 loopback 监听默认拒绝（`record`/`ui` 无 token 退出码 2）；`record`/`shadow`/`ui` 支持 Bearer/`X-WireTwin-Token`/query token（未授权 401，Bearer/header/query 200，静态资源 200）；Studio 内录制代理强制 loopback（`0.0.0.0:0`/`:0`/`[::]:0` 返回 400 且不落盘），并发启动录制通过 `recordMu` 串行化，`/api/mocks` 读取 `sessionID` 加 `stateMu` 读锁；录制 `--max-exchanges 2` 第 3 次请求 507 + `X-Wiretwin-Limit: reached`，health `limit_hits=1`、落库 2 交换；`internal/shadow` 背压 `--max-inflight 2 --max-queue 2 --drop-policy newest`，candidate 600ms 卡死下 40 次主链路请求全部成功，mirrored=6、dropped=37、mirror_errors=0，P99 1.154ms→1.996ms（Δ +0.842ms < 1ms）；`shadow_test.go`、`limits_test.go`、`netguard_test.go` 覆盖 |
| 2. LLM/MCP 语义 | 新包 `internal/llm`（OpenAI Chat/Responses、Anthropic、Gemini JSON/SSE）与 `internal/infer/mcp.go`；`llm.wt` 7 交换；`analyze` 产出 4 个 MCP 虚拟端点（initialize / tools/list / tools/call:get_weather / tools/call:get_time）与 3 条生命周期边；`diff` 24 回归（`TOOL_CALL_SCHEMA_DRIFT` 5、`FINISH_REASON_CHANGE` 3、`TOKEN_INFLATION` 6，含 P95 24→52），噪声屏蔽 18；PR Comment `llm-pr-comment.md` 2,870 B；Studio LLM detail API 验证 OpenAI SSE 与 Anthropic thinking/tool_use；`llm_test.go`、`llm_diff_test.go` 覆盖 |
| 3. TLS h2 / gRPC 双向流 / WS 心跳 | 代理支持 `--insecure-upstream`、TLS ALPN h2、MITM h2 与 gRPC client/bidi 流式录制（`frameSeq` 交错、`upstream_proto`/`grpc_status` 元数据）；回放按记录 offset 逐帧输出 s2c 帧与 trailers；`grpc.wt` 7 交换（Chat 3 C→S + 3 S→C），diff 多帧路径 `$.grpc.frames[i].field`；`grpc-tls.wt` 证明 `client_proto=HTTP/2.0`、`upstream_proto=HTTP/2.0`、`grpc_status=0`；WS ping/pong 与重复小消息标记心跳，diff/回放默认过滤，Studio 折叠开关 13→19→13 bubbles；`h2_grpc_test.go`、`grpc_stream_test.go`、`grpc_frame_test.go`、`ws_heartbeat_test.go` 覆盖 |
| 4. 会话 slice/sanitize/merge | 新包 `internal/sessionops`；`slice --endpoint '*pay*'` 2 交换、`--with-causal` 15 交换/61 因果边；`sanitize` regex+JSONPath+`--redact-leaks` 审计 42→0（api_key 8、bank_card 10、email 8、jwt 8、phone 8），Studio 抽查确认 `[CUSTOMER]`/`[ZIP]` 标记且原收件人移除；`merge` 17 交换/75 因果边；`sessionops_test.go` 覆盖 |
| 5. 趋势基线与 PR Comment | 新包 `internal/trend`（SQLite `baseline_runs`、`Check` 尾部连续退化窗口）；CLI `baseline record/check/list` 对真实报告验证 `--window 5` 退出码 0（2/5）、`--window 2` 退出码 1（2/2）；`diff --format pr-comment` 输出 Markdown 摘要+Top findings；Studio `--trend-db` 差分自动落库并在总览展示 Sparkline/verdict；`trend_test.go` 覆盖 5 连降算法边界 |
| 6. Studio 排障体验 | 新 `internal/server/troubleshoot.go`：`/api/trends`、`/api/replay/send`（编辑重放 + Side-by-Side JSON diff）、`/api/export/repro`（多选 ids + 因果闭包 zip：repro.wt/README/manifest）、`/api/import/wt`、`/api/mocks/export`、exchange detail `llm`；前端新增趋势面板、组合筛选（协议/状态/耗时/关键词/仅回归/仅噪声）、多选复现导出、WS 心跳折叠、LLM 语义分轨、gRPC 请求帧、Copy-as-Code（curl/fetch/Python/pytest）、编辑重放页签、.wt 上传、Mock YAML 导出；`troubleshoot_test.go` 覆盖全部新 API |
| 7. 前端拆分与 Docker/Release CI | 删除 `styles/base.css` 拆为 `tokens.css` + `layout.css` 并更新各视图样式；`Dockerfile`（Node 构建→Go 交叉编译→scratch 非 root 65532）、`.dockerignore`、`docker-compose.shadow.yml`（loopback 发布 + `--allow-insecure-remote` 演示说明）、`.github/workflows/release.yml`（5 目标 + SHA256SUMS + GitHub Release）、`.github/workflows/pr-comment.yml`（PR 启动 orders v1/v2、`--format pr-comment`、sticky comment + artifact + 回归门禁）；YAML 语法校验通过；5 目标本地交叉编译通过（linux/amd64 剥离后 17,281,184 B ≈ 16.5 MiB）；Docker CLI 未安装，镜像未实际构建 |

**收尾增量修复（2026-12-30，已进入最终二进制）**：

- 安全：Studio 内录制代理拒绝非 loopback 监听地址（`TestStudioRecordRejectsNonLoopbackListen` 覆盖 `0.0.0.0:0`、`:0`、`[::]:0`，返回 400 且不创建 `.wt`）；录制启动与状态检查串行化，避免并发 POST 产生双监听/覆盖状态；`/api/mocks` 保存时在 `stateMu.RLock` 下读取 `sessionID`。
- 体验：`SessionsView` 录制失败错误内联保留、Mock 保存失败不再清空表单、状态码/延迟前端范围校验、拖入非 HAR/.wt 文件即时提示、剪贴板 API 不可用时降级 `execCommand('copy')`。
- 复检：`npm --prefix web run build` 通过；`go test ./... -count=1` 与 `CGO_ENABLED=1 go test -race ./... -count=1` 全绿（119 个 `Test*` 函数）；`go vet ./...` 通过。

**全面审查与中英文国际化（2026-12-30，已进入最终二进制）**：

- 审查与体验：在既有修复（会话读取竞态、参数校验、鉴权下载、跨会话多选、上传限流、Mock 预填重置、会话目录白名单、录制 loopback 守卫、Mock 表单反馈、功能指南/快速上手、并发与 `focus-visible`/`reduced-motion`）基础上，补齐 `SessionsView` 防重复点击、`useStudioData` 加载序号、Mock 保存互斥与 Inspector 标签语义。
- 国际化：新增 `web/src/i18n.ts`（`Lang = zh | en`、`t()` 占位符插值、`useSyncExternalStore` 响应式订阅、`wt.lang` 持久化、`html lang` 同步、`getLocale()` 日期/数字格式）与 `web/src/i18n.en.ts`（821 条英文词条，0 中文残留、占位符与空格一致性校验通过）；语言按钮位于左侧栏底部与命令面板；`GuideModal`/`ExportModal` 文案改为渲染时求值；英文模式覆盖 7 个视图、指南、导出、命令面板、Inspector、Diff findings、Sessions/Chaos/Graph 与所有 `title`/`aria-label`/`placeholder`。
- 英文界面复检：75 次全界面扫描（含 7 视图、6 个交换 × Inspector 6 页签、Diff findings、4 种导出格式、指南、命令面板、390px 移动端）仅剩语言按钮原生标签 `中文`（预期），0 console/page error，`scrollWidth=390` 无横向溢出；`Side-by-Side` 分段按钮已加 `white-space: nowrap` 避免英文换行；修复英文冒号前缀拼接空格、`{0}× · {1}`、`Min (ms)`、`Unlimited` 等文案细节。
- 复检命令：`npm --prefix web run build` 通过；`go vet ./...` 通过；`go test ./... -count=1` 与 `CGO_ENABLED=1 go test -race ./... -count=1` 全绿（119 个 `Test*` 函数）；全量 `node testbed/verify.mjs` 通过（99.0s）。

**最终验证结果（2026-12-30 22:36 CST）**：

- `go test ./... -count=1` 全绿；`CGO_ENABLED=1 go test -race ./... -count=1` 全绿；共 119 个 `Test*` 函数。
- Fuzz 冒烟（既有记录）：`FuzzParseSSE` PASS；`FuzzCompareJSONValues` 12.6s 内 196,706 次执行 0 崩溃（历史累计 1,250,000 次记录保留）。
- `node testbed/verify.mjs`：`ALL VERIFICATION CHECKS PASSED`；12/12 埋雷；`noise-self` 0 回归/79 噪声屏蔽；loadgen 321,044 请求 / 0 errors / **64,206.8 RPS** / P50 0.547ms / P95 1.143ms / P99 1.582ms / Max 6.189ms；gRPC 7 交换/14 回归/噪声 11；TLS h2 `upstream_proto=HTTP/2.0`；LLM 24 回归；Shadow 15/15/15、9 活跃、噪声 137；Shadow 隔离 ΔP99 +0.842ms（1.154→1.996ms）；sanitize 42→0；Studio/Web UI 0 console/page error、0 外部 origin、30 张截图。
- 前端 `npm --prefix web run build` 0 TS 错误；Release 5 目标交叉编译通过；`git status` 仅包含本轮交付文件（`launch-studio.bat` 为既有未跟踪文件，未纳入提交）。
- 未验证项（如实说明）：Docker CLI 不存在，`docker build` / `docker compose` 未实际运行；GitHub Actions workflow 未在远端实际触发，仅完成 YAML 语法与本地等价命令/交叉编译校验。

---

## Gate 1：存储内核、脱敏管线与全协议透明代理

**实现**：纯 Go SQLite WAL（`modernc.org/sqlite`）+ Zstd CAS 分块存储；HTTP/1.1、h2c、gRPC 长度前缀与 Trailer、WebSocket 逐帧、SSE 解析、压缩编解码、HAR 导入、本地 MITM CA、结构保留 HMAC 脱敏。

**真实命令与结果**：

```text
$ go test -v ./internal/proxy -run TestProxyConcurrentRequestsAndLatency -count=1
=== RUN   TestProxyConcurrentRequestsAndLatency
    proxy_test.go:499: proxy overhead: direct P99=1.506ms proxied P99=1.506ms extra=0.000ms
--- PASS: TestProxyConcurrentRequestsAndLatency (0.10s)
PASS
ok  	wiretwin/internal/proxy	0.262s
```

```text
$ go test -v ./internal/storage -run 'TestPutBlobReader100MBMemoryBounded|TestStoreLifecycleAndIntegrity' -count=1
=== RUN   TestStoreLifecycleAndIntegrity
--- PASS: TestStoreLifecycleAndIntegrity (0.02s)
=== RUN   TestPutBlobReader100MBMemoryBounded
    storage_test.go:242: 100MB PutBlobReader heap delta after GC: 12.32 MB (hash=bd35b5298486)
--- PASS: TestPutBlobReader100MBMemoryBounded (2.14s)
PASS
ok  	wiretwin/internal/storage	3.095s
```

- `TestStoreLifecycleAndIntegrity` 断言优雅关闭后 `PRAGMA integrity_check` 返回 `ok`；`TestPutBlobReader100MBMemoryBounded` 同时校验流式回读 SHA-256。
- 全量 `CGO_ENABLED=1 go test -race ./... -count=1` 包含 `internal/storage`、`internal/proxy`、`internal/redact` 全绿（日志 `testbed/evidence/logs/go-test-race.log`）。
- 录制代理停止端点强制 `PRAGMA wal_checkpoint(TRUNCATE)`；正式录制会话关闭后无残留非空 WAL。

**证据**：`testbed/evidence/logs/gate1-proxy-latency.log`、`gate1-storage.log`、`go-test-race.log`。

---

## Gate 2：URL 聚类、值溯源因果图与 FSM 推导引擎

**实现**：Prefix Trie + 段基数/词法特征聚类（保护版本前缀与低基数枚举）；GraphQL `operationName` + 规范化 Query AST 哈希拆分；JSON/Header/Cookie/JWT/Base64 值溯源；Tarjan SCC 环路检测与守卫；FSM 状态机。

**真实命令与结果**：

```text
$ go test -v ./internal/infer -run 'TestFlow' -count=1
=== RUN   TestFlow1ConcurrentInterleavedOrders
    infer_test.go:339: Flow1 accuracy: endpoint=1.000 edges=7/7 overall=1.000
--- PASS: TestFlow1ConcurrentInterleavedOrders (0.02s)
=== RUN   TestFlow2JWTRefreshLoop
    infer_test.go:393: Flow2 accuracy: endpoint=1.000 edges=6/6 overall=1.000
--- PASS: TestFlow2JWTRefreshLoop (0.02s)
=== RUN   TestFlow3GraphQLMultiOperation
    infer_test.go:445: Flow3 accuracy: endpoint=1.000 edges=3/3 overall=1.000 (endpoints=3)
--- PASS: TestFlow3GraphQLMultiOperation (0.02s)
=== RUN   TestFlow4SSEGatewayAndFiles
    infer_test.go:488: Flow4 accuracy: endpoint=1.000 edges=3/3 overall=1.000
--- PASS: TestFlow4SSEGatewayAndFiles (0.02s)
=== RUN   TestFlow5CookieBase64AndNoise
    infer_test.go:526: Flow5 accuracy: endpoint=1.000 edges=7/7 overall=1.000
--- PASS: TestFlow5CookieBase64AndNoise (0.02s)
PASS
ok  	wiretwin/internal/infer	0.252s
```

正式 orders 会话分析产出：15 exchanges、6 endpoints、61 causal edges、6 states、14 transitions、1 cycle（已安全守卫）、14 noise fields、5 dynamic headers。

**证据**：`testbed/evidence/logs/gate2-infer-flows.log`、`orders-analysis.json`、`ai-analysis.json`、`collab-analysis.json`。

---

## Gate 3：统计学噪声分类器与语义差分回归引擎

**实现**：UUID/ISO-8601/Unix 时间戳/JWT/ULID/TraceID/动态头正则 + 多样本香农熵；JSON 结构化 Diff（类型漂移/缺失/新增/值变更/epsilon/主键数组对齐）；SSE 语义重组与 TTFT；Mann-Whitney U（p < 0.05 且 P95 增量 >= 阈值）；`.wiretwin-rules.yaml` 与 Studio 规则 ignore/strong/auto；退出码 0/1/2；JSON/JUnit/SARIF/Markdown。

**真实命令与结果**：

```text
$ go test -v ./internal/diff -run 'TestSelfComparisonDynamicNoiseZeroFalsePositives|TestJSONNestedRegressionsAndArrayOrder|TestLatencyTailRegression|TestSSESemanticRecombineAndRegressions|TestWebSocketReplayDiff|TestReportsFormatsAndAnalysisReports' -count=1
--- PASS: TestSelfComparisonDynamicNoiseZeroFalsePositives (0.03s)
--- PASS: TestJSONNestedRegressionsAndArrayOrder (0.02s)
--- PASS: TestLatencyTailRegression (0.33s)
--- PASS: TestSSESemanticRecombineAndRegressions (0.02s)
--- PASS: TestWebSocketReplayDiff (0.02s)
--- PASS: TestReportsFormatsAndAnalysisReports (0.00s)
PASS
ok  	wiretwin/internal/diff	0.580s
```

**真实端到端自比对（正式证据）**：

| 会话 | 比对方式 | 活跃回归 | 屏蔽噪声 | 退出码 |
| :--- | :--- | ---: | ---: | ---: |
| `noise-self` | 同一 orders v1 实例，只读 GET `/api/v1/products/prod_tail` 10 次 × 10 轮 | **0** | 79 | 0 |
| `orders` | 两个隔离 fresh v1 实例重放完整有状态流程 10 轮 | **0** | 113 | 0 |
| `ai` | 两个隔离 fresh v1 实例重放 SSE 流程 10 轮 | **0** | 19 | 0 |
| `collab` | 两个隔离 fresh v1 实例重放 WebSocket 流程 | **0** | 12 | 0 |

说明：`noise-self.wt` 响应同时包含随机 UUID `request_id`/`trace_id`、ISO 时间戳、Unix 毫秒、动态 `ETag`、`X-Request-Id`、`X-Trace-Id`、`X-Runtime`；对**同一后端实例**连续 10 轮自比对严格 0 误报。`collab` 因同一实例的房间消息会真实累积，使用隔离 fresh v1 实例验证同版本自比对，不把真实状态累积误判为噪声。

**人为注入检出**：orders 差分 32 活跃回归（13 类型漂移、8 Schema 破坏、2 值变更、1 状态码变更、1 延迟退化）；ai 6 活跃回归（2 值变更、1 Schema 破坏、1 编码损坏、1 延迟退化、1 TTFT 退化）；collab 5 活跃回归（3 Schema 破坏、1 Close Code、1 二进制截断）。JSON/JUnit/SARIF 在 `verify.mjs` 中逐文件解析校验，差分退出码为 `1`，自比对退出码为 `0`。

**证据**：`testbed/evidence/logs/gate3-diff.log`、`noise-self-diff.json`、`orders-self-diff.json`、`ai-self-diff.json`、`collab-self-diff.json`、`*-diff.{json,md,xml,sarif}`。

---

## Gate 4：有状态数字孪生回放服务与确定性混沌引擎

**实现**：内存 FSM 数字孪生、动态创建 ID 贯穿 GET/cancel/pay 生命周期、未知 ID Fallback 合成与 `--strict` 404、SSE/WS 回放、固定 Seed SplitMix64 混沌、实时遥测与 Trace、loopback-only 管理端点与热更新。

**真实命令与结果**：

```text
$ go test -v ./internal/replay -run 'TestEngineDynamicCRUDLifecycle|TestEngineConcurrentDynamicCRUD|TestChaosTraceDeterminismFiveRuns|TestChaosHotUpdateAndAdmin|TestConcurrentRequestsAndChaosHotReloadRaceFree' -count=1
--- PASS: TestEngineDynamicCRUDLifecycle (0.02s)
--- PASS: TestEngineConcurrentDynamicCRUD (0.03s)
--- PASS: TestChaosHotUpdateAndAdmin (0.04s)
--- PASS: TestChaosTraceDeterminismFiveRuns (2.08s)
--- PASS: TestConcurrentRequestsAndChaosHotReloadRaceFree (0.17s)
PASS
ok  	wiretwin/internal/replay	2.504s
```

**真实回放（正式 `orders.wt`，seed=42）**：

| 检查 | 结果 |
| :--- | :--- |
| GET 已录制 `ord_1001` | 200，`id=ord_1001` |
| 未知 ID `ord_999999`（非 strict） | 200，`id=ord_999999`，`X-Wiretwin-Fallback: synthesized` |
| POST `/api/v1/orders` 动态创建 | 201，`id=ord_100001`，`price=129.5` |
| GET 新 ID | 200，`id=ord_100001` |
| POST 新 ID `/cancel` | 200，`status=cancelled` |
| POST 新 ID `/pay`（取消后） | 409 `order_cancelled` |
| strict：已录制 ID / 未知 ID | 200 / 404 `unknown_resource` |

**真实混沌回放（正式 `ai.wt`，seed=777，40 次 SSE 请求）**：

- 状态分布：`{"200":33,"429":1,"502":3,"503":2,"504":1}`；读取中断 8 次；网络错误 0 次。
- Trace 413 条事件：`{"sse_frame":232,"utf8_split":166,"tcp_cut":8,"status_inject":7}`，long_tail SSE 帧 69 次。
- 遥测故障计数：`{"chunk_split":31,"long_tail":29,"sse_jitter":33,"status_inject":7,"tcp_cut":8,"utf8_split":32}`。
- 热更新 `PUT /__wiretwin/chaos` → `enabled=false, seed=99`，随后 `/health` 返回一致。

**证据**：`testbed/evidence/logs/gate4-replay.log`、`orders-replay-crud.json`、`orders-replay-strict.json`、`ai-chaos-trace.json`、`ai-chaos-telemetry.json`、`ai-chaos-hotupdate.json`。

---

## Gate 5：OpenAPI 3.1 与可执行测试代码合成器

**实现**：JSON Schema 联合类型 `oneOf`、必填概率与枚举推断（噪声字段跳过枚举）、OpenAPI 3.1 YAML 生成与结构校验、pytest 契约测试生成、k6 脚本生成。

**真实命令与结果**：

```text
$ go test -v ./internal/exporter -run 'TestGenerateOpenAPIAndValidation|TestValidateOpenAPIEmptyPathsWithWebSockets|TestGenerateK6Syntax|TestGeneratePytestRunsAgainstMockServer' -count=1
--- PASS: TestGenerateOpenAPIAndValidation (0.03s)
--- PASS: TestValidateOpenAPIEmptyPathsWithWebSockets (0.00s)
--- PASS: TestGenerateK6Syntax (0.09s)
--- PASS: TestGeneratePytestRunsAgainstMockServer (1.07s)
PASS
ok  	wiretwin/internal/exporter	1.357s
```

**正式导出与真实靶机执行**：

| 服务 | OpenAPI 3.1 | pytest 实测 | k6 语法检查 |
| :--- | :--- | :--- | :--- |
| orders | 31,081 B，5 paths，内置校验通过 | **15 passed** in 0.10s，exit 0 | `node --check` 通过 |
| ai | 2,545 B，1 path，内置校验通过 | **4 passed** in 0.19s，exit 0 | `node --check` 通过 |
| collab | 515 B，0 paths + `x-wiretwin.websockets`，内置校验通过 | **1 passed** in 0.59s，exit 0 | `node --check` 通过 |

> 说明：OpenAPI 3.1 允许空 Paths Object（例如仅 WebSocket 会话）；校验器对带 `x-wiretwin.websockets` 元数据的会话接受空 `paths`，对既无 HTTP 路径又无 WebSocket 元数据的空 paths 仍拒绝。该行为已添加回归测试 `TestValidateOpenAPIEmptyPathsWithWebSockets`。

**证据**：`testbed/evidence/logs/gate5-exporter.log`、`exports/<service>/*`、`<service>-pytest.txt`、`<service>-k6-check.txt`。

---

## Gate 6：全布局内嵌 Web Studio 开发与联调

**实现**：React + TypeScript + Vite，零外部 CDN/UI 库；`go:embed` 内嵌 `internal/server/dist`。6 大核心视图 + 响应式断点 + 暗/浅主题 + `Ctrl/⌘+K` 命令面板 + 可拖拽三栏/检查器/Dock 并持久化 `localStorage`。

**构建输出**：

```text
$ cd web && npm run build
> wiretwin-studio@1.0.0 build
> tsc --noEmit && vite build
vite v6.4.6 building for production...
✓ 41 modules transformed.
../internal/server/dist/index.html                   0.80 kB │ gzip:   0.50 kB
../internal/server/dist/assets/style-wHPKRrUR.css   78.14 kB │ gzip:  14.63 kB
../internal/server/dist/assets/index-LxMoAHJi.js   303.28 kB │ gzip:  92.61 kB
✓ built in 654ms
```

- TypeScript 检查 0 错误；构建产物无外部 CDN 引用（仅 SVG 命名空间/React 错误文档字符串等非运行时链接）。
- 后端 API/静态资源/并发访问测试：

```text
$ go test -v ./internal/server -run 'TestStudioCoreAPIsAndStaticAssets|TestStudioWSOnlyOverviewHealth|TestStudioDiffRunNoiseToggleAndPersistence|TestStudioReplayChaosTelemetryLogs|TestStudioExportAndLogs|TestStudioConcurrentRequestsRaceFree' -count=1
--- PASS: TestStudioCoreAPIsAndStaticAssets (0.04s)
--- PASS: TestStudioWSOnlyOverviewHealth (0.02s)
--- PASS: TestStudioDiffRunNoiseToggleAndPersistence (0.02s)
--- PASS: TestStudioReplayChaosTelemetryLogs (0.53s)
--- PASS: TestStudioExportAndLogs (0.03s)
--- PASS: TestStudioConcurrentRequestsRaceFree (0.06s)
PASS
ok  	wiretwin/internal/server	0.854s
```

**最终浏览器验证**（Playwright + Chrome headless，正式 `orders.wt`/`ai.wt`/`collab.wt`）：

- 控制台错误 **0**、页面异常 **0**、外部 origin 请求 **0**。
- 校验：KPI 4 张、端点 6 行、交换 15 条、图谱节点 6 个/边 14 条/边映射卡片、图谱节点选择高亮；Diff 32 活跃 finding、Unified/Side-by-Side 切换、噪声三态 `ignore → strong → auto`（32 → 31 → 恢复 32，最终规则 0）；导出弹窗四格式文件（`openapi.yaml`、`test_wiretwin_contract.py`、`wiretwin_load_test.js`、`.wiretwin-rules.yaml`）；会话/录制/Mock 工作台预填并保存 Mock 热命中、删除清空；会话切换 orders⇄ai；gRPC 解码面板与 WatchApprovals 双帧/流式标记；命令面板打开/关闭；浅色主题 `data-theme=light`；混沌分屏与 RPS 图、遥测总数 24；900px 移动导航可见；390px `scrollWidth=390` 无横向溢出；AI SSE 语义播放器/原始帧/Hex；Collab WS 气泡与二进制 Hex。
- 截图 24 张全部来自正式证据：`01-overview.png`、`02-endpoints.png`、`03-graph.png`、`03-graph-edge.png`、`03-graph-causal.png`、`04-traffic.png`、`05-diff.png`、`05-diff-findings.png`、`05-diff-unified.png`、`06-chaos.png`、`07-export.png`、`08-palette.png`、`09-overview-light.png`、`10-medium-1280.png`、`11-mobile-900.png`、`12-phone-390.png`、`13-ai-sse-player.png`、`14-ai-raw-frames.png`、`15-ai-hex.png`、`16-collab-ws-player.png`、`17-collab-ws-hex.png`、`18-sessions.png`、`19-grpc.png`、`20-grpc-stream.png`。

**证据**：`testbed/evidence/logs/gate6-server.log`、`ui-verification.json`、`orders-studio-diff.json`、`docs/screenshots/*`。

---

## Gate 7：自建对抗性埋雷基准测试台端到端验证

**测试台**：`testbed/cmd/testbed`（orders / ai / collab / grpc，前三个各含 v1 基线与 v2 回归版，grpc 提供 approval 服务与 Server Reflection）；场景驱动 `testbed/scenarios/run_scenarios.mjs`；正式验证脚本 `testbed/verify.mjs`；负载生成器 `testbed/loadgen`。

**正式链路**（全新靶机录制 → 分析 → fresh v1/v2 差分 → 导出 → 真实 pytest → 回放 CRUD/strict/loadgen → 混沌回放 → Studio UI）：

- 12/12 埋雷自动检出（明细见 [testbed/verification_report.md](testbed/verification_report.md) 第 3 节）：
  1. orders：`TYPE_DRIFT $.price`（number → string）
  2. orders：`SCHEMA_BREAK $.shipping.zip`（field missing）
  3. orders：`STATUS_CHANGE status` POST `/pay` 409 → 200
  4. orders：`LATENCY_INCREASE latency:p95:GET /api/v1/products/prod_tail` +45.4ms（Mann-Whitney p=1.44e-14, n=40/40）
  5. orders：`VALUE_CHANGE $.total` 5 → 4（并检出列表元素缺失）
  6. ai：`VALUE_CHANGE $.content`（SSE 语义重组文本替换）
  7. ai：`ENCODING_CORRUPTION stream:utf8`
  8. ai：`TTFT_INCREASE ttft:p95:POST /v1/chat/completions` +60.3ms（p=1.44e-14, n=40/40）
  9. ai：`SCHEMA_BREAK stream:done`（缺少 `data: [DONE]`）
  10. collab：`SCHEMA_BREAK $.ws[1].seq`（广播缺失 seq）
  11. collab：`WS_CLOSE_CODE ws:close_code` 1000 → 1011
  12. collab：`WS_BINARY_CHANGE ws:messages[3]` 153 → 137 bytes（truncated）
- 动态噪声 0 误报：见 Gate 3 表。
- 导出 pytest：orders 15 passed、ai 4 passed、collab 1 passed；OpenAPI 校验与 k6 语法检查通过。
- 回放负载（正式 `orders.wt`，32 并发，5s，warmup 500ms）：348,391 请求，0 errors，**69,677.6 RPS**，P50 0.532ms，P95 1.272ms，P99 1.455ms，Max 5.135ms（门禁 ≥ 5,000 RPS）。
- 混沌与回放证据见 Gate 4；Web Studio 见 Gate 6。

**证据**：`testbed/verification_report.md`、`testbed/evidence/verification-summary.json`、`orders-replay-load.json`、`orders-replay-crud.json`、`*-diff.*`、`*-pytest.txt`。

---

## Gate 8：持续模糊测试、性能剖析优化与最终打包

### 8.1 Fuzz（累计 1,250,000 次，0 崩溃）

| Fuzz Target | 包 | 迭代次数 | 结果 | 日志 |
| :--- | :--- | ---: | :--- | :--- |
| `FuzzParseSSE` | `internal/proxy` | 250,000 | PASS（5.892s） | `testbed/evidence/fuzz/FuzzParseSSE.log` |
| `FuzzReadWSFrame` | `internal/proxy` | 250,000 | PASS（8.353s） | `testbed/evidence/fuzz/FuzzReadWSFrame.log` |
| `FuzzClusterPaths` | `internal/infer` | 250,000 | PASS（4.149s） | `testbed/evidence/fuzz/FuzzClusterPaths.log` |
| `FuzzCausalExtraction` | `internal/infer` | 250,000 | PASS（20.933s） | `testbed/evidence/fuzz/FuzzCausalExtraction.log` |
| `FuzzCompareJSONValues` | `internal/diff` | 250,000 | PASS（10.279s） | `testbed/evidence/fuzz/FuzzCompareJSONValues.log` |
| **合计** | | **1,250,000** | **0 panic / 0 OOM / 0 crash** | |

命令：

```bash
go test ./internal/proxy -run=^$ -fuzz=FuzzParseSSE -fuzztime=250000x
go test ./internal/proxy -run=^$ -fuzz=FuzzReadWSFrame -fuzztime=250000x
go test ./internal/infer -run=^$ -fuzz=FuzzClusterPaths -fuzztime=250000x
go test ./internal/infer -run=^$ -fuzz=FuzzCausalExtraction -fuzztime=250000x
go test ./internal/diff -run=^$ -fuzz=FuzzCompareJSONValues -fuzztime=250000x
```

### 8.2 性能优化（两轮，pprof CPU + Heap）

**优化内容**：

- **Round 1**：回放 GET fast path 共享响应体与规范化头、跳过 GET body 读取；SSE 响应缓存 frames/body/headers；chaos fast path 跳过无故障时的 BuildStreamPlan/状态预检；trace/telemetry 使用环形缓冲；Server header 拷贝优化。
- **Round 2**：`recordedGET map[string]*sampleResp` 精确路径查找；`matchRoute` 栈数组零 splitPath；仅动态路由分配 params；`headersForSample` 规范化+重建；GET 使用 `RWMutex`；Telemetry activeRequests/Streams 改 atomic；Server header `EqualFold` + 直接赋值。

**真实 `go test -bench` 结果**（日志与 pprof 在 `testbed/evidence/perf/`）：

| 基准 | 基线 | Round 1 | Round 2 | 总提升 |
| :--- | ---: | ---: | ---: | ---: |
| `BenchmarkReplayServerJSON` | 17,306 ns/op · 8,595 B/op · 136 allocs/op | 771.7 ns/op · 764 B/op · 9 allocs/op | **527.5 ns/op · 541 B/op · 3 allocs/op** | 32.8× 更快，allocs −97.8% |
| `BenchmarkReplayServerSSE` | 15,357 ns/op · 6,447 B/op · 56 allocs/op | 1,015 ns/op · 937 B/op · 12 allocs/op | **565.3 ns/op · 730 B/op · 5 allocs/op** | 27.2× 更快，allocs −91.1% |
| `BenchmarkEngineGetRecorded` | 11,845 ns/op · 7,987 B/op · 128 allocs/op | 546.8 ns/op · 688 B/op · 7 allocs/op | **356.2 ns/op · 496 B/op · 3 allocs/op** | 33.3× 更快，allocs −97.7% |

**RPS / P99 口径说明**：

- 最终正式验证 `orders.wt` loadgen 实测：**69,677.6 RPS**，errors=0，P50 0.532ms，P95 1.272ms，P99 **1.455ms**，Max 5.135ms（348,391 请求 / 5.000s，32 并发，warmup 500ms）。证据：`testbed/evidence/orders-replay-load.json`。
- 优化前未运行 loadgen（仅保留优化前 `go test -bench` 基线），因此**不伪造优化前 RPS/P99**。作为参考，单核 benchmark 吞吐换算（1e9 / ns/op，非 loadgen 实测）：JSON 57,783 → 1,895,735 ops/s，SSE 65,116 → 1,769,000 ops/s，Engine 84,423 → 2,807,412 ops/s；单请求基准耗时 17.306µs → 0.5275µs（JSON）、15.357µs → 0.5653µs（SSE）。优化前 P99 未采集，标记 N/A。
- pprof 档案：`testbed/evidence/perf/cpu_before.prof`、`mem_before.prof`、`cpu_r1.prof`、`mem_r1.prof`、`cpu_r2.prof`、`mem_r2.prof`；基准日志 `bench_baseline2.txt`、`bench_round1.txt`、`bench_round2.txt`。

### 8.3 全量测试与竞态

```text
$ go test ./... -count=1
ok  	wiretwin/cmd/wiretwin	4.619s
ok  	wiretwin/internal/chaos	0.613s
ok  	wiretwin/internal/diff	0.725s
ok  	wiretwin/internal/exporter	2.185s
ok  	wiretwin/internal/infer	0.260s
ok  	wiretwin/internal/proxy	0.563s
ok  	wiretwin/internal/redact	0.829s
ok  	wiretwin/internal/replay	2.820s
ok  	wiretwin/internal/server	1.074s
ok  	wiretwin/internal/storage	3.446s
```

```text
$ CGO_ENABLED=1 go test -race ./... -count=1
ok  	wiretwin/cmd/wiretwin	7.129s
ok  	wiretwin/internal/chaos	1.373s
ok  	wiretwin/internal/diff	3.621s
ok  	wiretwin/internal/exporter	4.789s
ok  	wiretwin/internal/infer	2.513s
ok  	wiretwin/internal/proxy	3.160s
ok  	wiretwin/internal/redact	1.389s
ok  	wiretwin/internal/replay	5.741s
ok  	wiretwin/internal/server	4.568s
ok  	wiretwin/internal/storage	8.720s
```

- 全仓共 87 个 `Test*` 函数、5 个 `Fuzz*` 目标；日志：`testbed/evidence/logs/go-test.log`、`go-test-race.log`、`improvements.log`。

### 8.4 最终构建与独立二进制运行

```text
$ wiretwin version
wiretwin 1.0.0 (windows/amd64)
$ sha256sum bin/wiretwin.exe
d8cf88f0b03081886c9900037820d428100b43b9767c06d544d7311d8fd4f5e2
$ sha256sum bin/testbed.exe
b7441ccf5a1881ad8874337386c7322a81b65b6562a99522405f26fd3138f37e
$ sha256sum bin/loadgen.exe
2c682af58efc825ac7e7b6437f03958c13b60c77f183e01ecd54745317ec5244
```

从 OS 临时目录（脱离源码目录）复制并运行：

```text
== standalone dir: C:\Users\Lenovo\AppData\Local\Temp\tmp.FCbZqIYk4c ==
help root: exit 0
help ca: exit 0
help record: exit 0
help analyze: exit 0
help replay: exit 0
help diff: exit 0
help export: exit 0
help ui: exit 0
wiretwin 1.0.0 (windows/amd64)
standalone analyze exchanges=15 endpoints=6
Exported k6 artifacts ...\export\wiretwin_load_test.js
WireTwin local MITM root CA ready (fingerprint 9332016f...)
Exported MITM root CA to ...\root-ca.pem
```

- 全部子命令 `--help`（含新增 `shadow` 与 `--proto`/`--mock-file`/`--session-dir` 帮助）退出码 0；独立执行 `analyze grpc.wt --proto approval.proto`、`export --format openapi|rules`、`ca init`、`ca export` 均成功；内嵌 Studio 静态资源随二进制运行。
- 日志：`testbed/evidence/logs/gate8-standalone.log`。

### 8.5 最终交付与工作区

- 最终源码、文档、测试台、正式证据与截图均位于 `F:\WireTwin`；`bin/` 保留构建产物。
- 已添加 `.gitignore` 排除 `web/node_modules/`、`testbed/node_modules/`、临时日志/证据、salt、pprof 临时文件等；无 `tmp-*`、salt、`*.wt-wal/-shm` 垃圾进入提交。
- 本地 git 提交（无远端），提交后 `git status` 保持整洁；详见最终提交记录。

---

## 验证期间发现并修复的真实问题

1. **WebSocket-only 会话 OpenAPI 导出失败**：`collab.wt` 只有 WS 端点时 `paths` 为空被校验器拒绝。修复 `ValidateOpenAPI` 在存在 `x-wiretwin.websockets` 元数据时接受空 `paths`（符合 OpenAPI 3.1 允许空 Paths Object），同时保持无 WS 元数据空 paths 拒绝；新增回归测试 `TestValidateOpenAPIEmptyPathsWithWebSockets`。
2. **移除最后一条噪声规则后 Studio 属性检查器崩溃**：`handleNoise` 返回 `rules: null`（`append([]T(nil), empty...)`），前端 `SessionInspector` 访问 `info.rules.length` 触发 TypeError 并被错误边界捕获后长期停留。修复后端始终返回非 nil 空切片（`make` + `copy`），前端增加 `Array.isArray` 防御，并让 Inspector ErrorBoundary 的 key 随选中对象变化自动恢复；新增服务端测试断言 `rules: []` 且 `diff.result.rules: []`。
3. **Chaos 配置解析顺序**：`ParseConfig` 先 `Validate` 再 `Normalize`，导致部分默认/边界值处理顺序错误；调整为先校验后归一化并补测试。
4. **Diff 噪声规则切片共享污染**：`NoiseModel.WithRules` 复用底层切片导致 `res.NoiseFields` 被污染；改为复制切片并补回归测试。
5. **Windows 低分辨率时钟导致快请求 DurationMs=0**：差分录制快请求被 0ms 过滤；新增纳秒精度 `elapsedMs()` 并在 <=0 时回退 0.001ms。
6. **回放与导出边界**：修复 `handleList` 实例模板匹配、样本 WS 丢弃 C2S 帧导致脚本无法交互、strict 模式已录制 ID 应回放而非 404；导出空 WS/HTTP 列表 JSON `null` → `[]`、pytest WS close 竞态、ID 字段被误推断 enum、pytest 对 `WTS1` 二进制快照改为结构校验（magic + declared == len-8）；Studio overview 将 WS 101 从 other 中扣除修复健康分；`ca --help` 退出码 0。
7. **性能问题**：两轮优化详见 8.2，所有基准与 pprof 均已归档。

## 已知说明与诚实边界

- 优化前只采集了 `go test -bench` 基线与 pprof，未在优化前运行 loadgen；因此优化前 RPS/P99 未伪造，仅提供基准换算参考；优化后正式 loadgen 数据来自 `orders-replay-load.json`。
- 全量自比对中 `collab` 使用两个隔离的 fresh v1 实例（同一实例的房间消息累积属于真实状态变化，不是噪声）；同实例连续 10 轮零误报由只读 `noise-self.wt` 与 Go 测试覆盖。
- Go 依赖 `modernc.org/sqlite` / `golang.org/x/net` 要求 Go 1.26+；本次使用 Go 1.27.5 构建与测试。
- 正式证据不包含 salt/密钥；验证脚本将 salt 写入 OS 临时目录并在结束时清理。
- 所有截图、报告与数据均来自真实运行；未使用 Mock UI 数据或硬编码测试结果。
- 增强轮边界：gRPC 使用自研 proto3 子集与 descriptor/Reflection 实现，不依赖官方 protobuf 运行时；不保留未知字段，不完整支持 proto2 groups、复杂自定义选项或全部 descriptor 依赖图，client streaming 双向实时交互未实现（server streaming 多帧录制/解码/比较已支持）；Shadow 默认只镜像读请求，写镜像需 `--mirror-writes`；Studio 录制为进程内代理，默认仅 loopback；CI 工作流已提交但本次未在 GitHub 远端实际触发，跨平台编译与本地 Windows 全量验证已实测。
