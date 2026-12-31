# WireTwin

**有状态流量因果孪生与流式差分回归引擎**。单文件零运行时依赖二进制（Go 后端 + `go:embed` 内嵌离线 Web Studio），覆盖 HTTP/1.1、HTTP/2（h2c 与 TLS ALPN h2）、gRPC（`.proto` / Server Reflection 语义解码、server/client/bidi 流式与逐帧回放）、SSE、WebSocket（心跳折叠）、GraphQL 与 HTTPS MITM 录制、LLM/MCP 语义解析、因果 FSM 推导、动态噪声屏蔽、确定性流式混沌、有状态回放、Live Shadow Diff（背压/卡死隔离）、会话 slice/sanitize/merge、SQLite 趋势基线与 PR Comment、Studio 一键录制/多会话/HAR/.wt/Mock/排障工作台，以及 OpenAPI 3.1 / pytest / k6 / 噪声规则 YAML 资产合成。

- 预编译二进制：`bin/wiretwin.exe`（Windows x64，纯 Go，无 CGO 依赖；SHA-256 `fcc93e4195f6bd220abe0e6041a325af228903ded0feff80f71d78c6dcdada40`）
- 端到端验证报告：[testbed/verification_report.md](testbed/verification_report.md)
- 长程进度与 8 阶段门禁证据：[PROGRESS.md](PROGRESS.md)

## 1. 核心能力

| 能力 | 说明 |
| :--- | :--- |
| 全协议录制 | 反向代理 / 正向 MITM；HTTP/1.1 Keep-Alive、chunked、h2c、gRPC 长度前缀帧与 Trailer、WebSocket 双向逐帧、SSE 事件解析、GraphQL 单端点 AST 拆分；gzip/deflate/br/zstd 透明解压与回放重编码；大载荷 CAS 流式落盘；本地自签 CA |
| gRPC 语义解码与双向流 | 内置 proto3 子集解析器（嵌套消息 / 枚举 / oneof / map / repeated / service / import / google.protobuf 常用类型）；`.proto`、`--proto-dir` 与 h2c/TLS gRPC Server Reflection（v1alpha/v1）加载描述符；length-prefixed Protobuf 帧（含 gzip 压缩帧）解码为字段级 JSON；支持 TLS ALPN h2 上游（`--insecure-upstream`）、client/server/bidi 流式录制与按记录 offset 的逐帧回放，多帧差分路径 `$.grpc.frames[i].field` |
| LLM / MCP 语义 | `internal/llm` 解析 OpenAI Chat Completions/Responses（JSON/SSE）、Anthropic Messages、Gemini 响应，提取 provider/model/thinking/content/tool_calls/finish_reason/usage/TTFT/TPOT；`diff` 产出 `TOOL_CALL_SCHEMA_DRIFT` / `FINISH_REASON_CHANGE` / `TOKEN_INFLATION`（含 P95）；MCP JSON-RPC/SSE 推断虚拟端点 `/mcp#mcp:initialize`、`tools/list`、`tools/call:<name>` 与生命周期因果边 |
| 会话变换与趋势基线 | `slice` 按 id/端点/时间与因果闭包裁剪；`sanitize` 支持 regex/JSONPath 规则与内置 JWT/API key/邮箱/手机号/银行卡泄露脱敏及前后审计报告；`merge` 按时间合并多会话并重算分析；`baseline record/check/list` 将 diff JSON 写入 SQLite 趋势库并按连续退化窗口告警；Studio 差分自动落库并在总览展示 Sparkline/verdict |
| 鉴权与安全回放 | `--header` / `--auth-hook` 动态覆写请求头（JSON 或 `Name: Value` 行，支持 shell 命令）；`--safe-only` 仅放行 GET/HEAD/OPTIONS，`--allow-path` 按路径/方法 glob 白名单；`--before-round` / `--after-round` 轮次钩子；Studio Mock 模板支持 `{id}` 路径段通配与模板匹配 |
| Live Shadow Diff | `wiretwin shadow` 异步镜像代理：主流量同步转发 primary，后台 worker 镜像到 candidate 并做 JSON 语义/状态/头/二进制对比；默认仅镜像读请求（`--mirror-writes` 放开写）、采样、动态噪声模型、延迟窗口统计、loopback 管理端点与 Markdown/JSON 报告；`--max-inflight` / `--max-queue` / `--drop-policy newest|oldest` 提供背压丢弃与 candidate 卡死隔离 |
| 安全与录制上限 | `internal/netguard` 默认拒绝非 loopback 监听（需 `--auth-token` 或显式 `--allow-insecure-remote`）；`record`/`replay`/`shadow`/`ui` 支持 Bearer/`X-WireTwin-Token`/query token 鉴权（静态资源免鉴权）；Studio 内录制代理强制 loopback（非 loopback 返回 400，远程录制走 CLI + token）；Studio 会话打开限制在已配置会话目录/当前会话目录内（越界 403），录制中禁止切换会话、导入 HAR 与上传 `.wt`（409）；录制 `--max-size` / `--max-exchanges` 超限返回 507 与 `X-Wiretwin-Limit: reached`；HAR/.wt 上传流式限流（64MB/256MB，超限 413 并清理 multipart 临时文件） |
| 安全脱敏 | `Authorization` / `Cookie` / `X-Api-Key` / 高熵密钥 / 邮箱 / 手机号 / 银行卡扫描；支持 `hmac` 带盐确定性假名化、`mask`、`off`；保留因果值映射 |
| 智能推导 | Prefix Trie URL 聚类、值溯源因果图（JSON/Header/Cookie/JWT/Base64）、Tarjan SCC 环路守卫、FSM 状态机、冷启动 Fallback 合成 |
| 噪声分类 | UUID / ISO-8601 / Unix 时间戳 / JWT / ULID / TraceID / 动态头正则 + 多样本香农熵；`.wiretwin-rules.yaml` 或 Studio 规则覆写（ignore / strong / auto）；支持规则 YAML 导出（`export --format rules` / `/api/rules/export`）并回灌 `analyze --rules` |
| 语义差分 | JSON 结构化 Diff（类型漂移 / 缺失 / 新增 / 值变更 / 浮点容差 / 主键数组对齐）、gRPC Protobuf 解码后逐帧比较、SSE 语义重组与 TTFT、LLM 语义差分、WS 心跳默认忽略、Mann-Whitney U 延迟显著性检验、退出码 0/1/2、JUnit/SARIF/JSON/Markdown/PR Comment（`--format pr-comment`） |
| 确定性混沌 | 固定 Seed SplitMix64；UTF-8 多字节强拆、SSE 帧抖动/长尾、TCP 断流、带宽限速、429/502/503/504 注入、时钟偏移；运行中热更新 |
| 有状态回放 | 内存 FSM 数字孪生，动态创建 ID 贯穿 GET/cancel/pay 生命周期；状态推断完全基于录制样本中的状态字段/冲突状态，不使用业务词启发式；未知 ID 合成或 `--strict` 404；Mock 响应模板（状态码/头/体/base64/延迟/启停）从 `.wiretwin-mocks.yaml` 加载并热更新；内嵌实时遥测 |
| 导出器 | OpenAPI 3.1（Schema 联合类型/枚举/概率/噪声跳过 + 结构校验）、可执行 pytest 契约脚本、k6 负载脚本、`.wiretwin-rules.yaml` 噪声规则 YAML |
| Web Studio | React + TypeScript + Vite，零外部 CDN/UI 库，`go:embed` 单二进制；暗/浅主题、中/英双语界面（`i18n.ts` 836 条英文词条、`wt.lang` 持久化、`html lang` 与日期/数字 locale 同步）、Bento 仪表盘与基线趋势面板、无限画布图谱、瀑布流组合筛选（协议/状态/耗时/关键词/仅回归/仅噪声）与多选最小复现包导出、SSE/WS/gRPC/LLM 解码播放器（LLM 语义分轨、gRPC 请求/响应帧、WS 心跳折叠）、Split/Unified 差分、混沌编排与实时遥测、会话/一键录制/HAR 与 .wt 上传/Mock 模板与 YAML 导出、Inspector Copy-as-Code 与编辑重放 Side-by-Side、响应式与 `Ctrl/⌘+K` 命令面板；样式按视图拆分到 `web/src/styles/*`（`tokens.css`/`layout.css` 等），数据/壳层拆分为 `state/useStudioData` 与 `components/{Topbar,Sidebar,Dock}` |

## 2. 安装与构建

### 2.1 直接使用

`bin/wiretwin.exe` 已内嵌 Web Studio 静态资源，可脱离源码目录独立运行：

```powershell
F:\WireTwin\bin\wiretwin.exe version
F:\WireTwin\bin\wiretwin.exe --help
F:\WireTwin\bin\wiretwin.exe ui F:\WireTwin\testbed\evidence\orders.wt --listen 127.0.0.1:18090
```

在浏览器打开 `http://127.0.0.1:18090` 即可离线使用 Studio。

### 2.2 从源码构建

环境要求：Go 1.27.5（依赖 `modernc.org/sqlite` / `x/net` 要求 Go 1.26+）；前端构建需要 Node.js 20+；运行导出的 pytest 需要 Python 3.9+ 与 pytest。

```bash
cd F:/WireTwin
export PATH="/f/Tools/go/bin:/f/Tools/mingw64/mingw64/bin:$PATH"

# 方式一：一键构建脚本（前端 npm ci + build，随后 CGO_ENABLED=0 构建三个二进制）
./scripts/build.sh              # Linux / macOS / Git Bash
# 或 Windows PowerShell: ./scripts/build.ps1
# 已构建前端时可跳过前端：SKIP_WEB=1 ./scripts/build.sh

# 方式二：手动构建
cd web && npm ci && npm run build && cd ..   # 输出到 internal/server/dist
CGO_ENABLED=0 go build -trimpath -o bin/wiretwin.exe ./cmd/wiretwin
CGO_ENABLED=0 go build -trimpath -o bin/testbed.exe ./testbed/cmd/testbed
CGO_ENABLED=0 go build -trimpath -o bin/loadgen.exe ./testbed/loadgen

# 跨平台交叉编译检查（Linux amd64/arm64、macOS amd64/arm64、Windows amd64）
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./...
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build ./...
```

CI：`.github/workflows/ci.yml` 在 `ubuntu-latest` / `windows-latest` / `macos-latest` 上执行前端构建、Go 构建、`go test ./...`、非 Windows 的 `-race` 与 Ubuntu fuzz smoke，并单独交叉编译 Linux/macOS/Windows 产物；`.github/workflows/release.yml` 在 `v*` Tag 上构建 Linux amd64/arm64、macOS amd64/arm64、Windows amd64 并生成 `SHA256SUMS` 发布 GitHub Release；`.github/workflows/pr-comment.yml` 在 PR 上对 v1/v2 靶机执行 `diff --format pr-comment` 并发布 sticky comment 与回归门禁。

Docker / Compose：

```bash
# 多架构镜像（scratch + 静态二进制 + CA 证书 + 非 root 65532，目标 < 25MB）
docker buildx build --platform linux/amd64,linux/arm64 -t wiretwin:local .
# 本地 Shadow + Studio 示例（发布端口仅绑定 127.0.0.1）
docker compose -f docker-compose.shadow.yml up --build
# 如远程暴露：移除 --allow-insecure-remote 并添加 --auth-token <secret>，Studio 打开 http://host:8090/?token=<secret>
```

> 说明：本次交付环境未安装 Docker CLI，因此镜像未实际构建；已通过 `linux/amd64` 等 5 个 Release 目标交叉编译验证（linux/amd64 剥离后 17,416,352 B，约 16.6 MiB，加 CA 证书仍低于 25MB 目标）。

### 2.3 测试

```bash
# 全量单元/集成测试
go test ./... -count=1

# 全量竞态检测（Windows 需要 MinGW-w64 gcc 在 PATH 中）
CGO_ENABLED=1 go test -race ./... -count=1

# 原生 Fuzz（示例）
go test ./internal/proxy -run=^$ -fuzz=FuzzParseSSE -fuzztime=250000x
go test ./internal/proxy -run=^$ -fuzz=FuzzReadWSFrame -fuzztime=250000x
go test ./internal/infer -run=^$ -fuzz=FuzzClusterPaths -fuzztime=250000x
go test ./internal/infer -run=^$ -fuzz=FuzzCausalExtraction -fuzztime=250000x
go test ./internal/diff -run=^$ -fuzz=FuzzCompareJSONValues -fuzztime=250000x
```

## 3. 快速上手

以下命令在 `F:\WireTwin` 下执行，使用靶机 `orders` 演示完整链路。

```bash
# 终端 A：启动 v1 订单靶机
./bin/testbed.exe --service orders --variant v1 --listen 127.0.0.1:18101

# 终端 B：录制代理（salt 建议放临时目录，避免入库）
./bin/wiretwin.exe record \
  --upstream http://127.0.0.1:18101 --listen 127.0.0.1:18102 \
  --out testbed/evidence/orders.wt --redact hmac \
  --salt-file "$TMP/redact.salt" --name orders

# 终端 C：通过代理跑有状态业务场景，然后优雅停止录制
node testbed/scenarios/run_scenarios.mjs orders http://127.0.0.1:18102 v1
curl -X POST http://127.0.0.1:18102/__wiretwin/shutdown

# 分析会话（输出 JSON / JUnit / SARIF）
./bin/wiretwin.exe analyze testbed/evidence/orders.wt --json \
  --junit testbed/evidence/orders-analysis.xml --sarif testbed/evidence/orders-analysis.sarif

# 启动 v1/v2 靶机做语义差分
./bin/testbed.exe --service orders --variant v1 --listen 127.0.0.1:18111 &
./bin/testbed.exe --service orders --variant v2 --listen 127.0.0.1:18112 &
./bin/wiretwin.exe diff testbed/evidence/orders.wt \
  --target-a http://127.0.0.1:18111 --target-b http://127.0.0.1:18112 \
  --report testbed/evidence/orders-diff.md --json \
  --junit testbed/evidence/orders-diff.xml --sarif testbed/evidence/orders-diff.sarif --rounds 10
# 退出码 1 表示检测到回归（0 = 无回归，2 = 配置/运行错误）

# 导出契约与测试资产
./bin/wiretwin.exe export testbed/evidence/orders.wt --format openapi --out testbed/evidence/exports/orders
./bin/wiretwin.exe export testbed/evidence/orders.wt --format pytest  --out testbed/evidence/exports/orders
./bin/wiretwin.exe export testbed/evidence/orders.wt --format k6      --out testbed/evidence/exports/orders

# 运行导出的 pytest（针对一个新的 v1 靶机）
./bin/testbed.exe --service orders --variant v1 --listen 127.0.0.1:18121 &
WIRETWIN_BASE_URL=http://127.0.0.1:18121 python -m pytest -q -p no:cacheprovider \
  testbed/evidence/exports/orders/test_wiretwin_contract.py

# 有状态回放 + 内嵌 Studio
./bin/wiretwin.exe ui testbed/evidence/orders.wt --listen 127.0.0.1:18090 \
  --target-a http://127.0.0.1:18111 --target-b http://127.0.0.1:18112 --rounds 10
```

混沌回放与负载测试：

```bash
./bin/wiretwin.exe replay testbed/evidence/orders.wt --listen 127.0.0.1:18081 --seed 42
./bin/loadgen.exe -url http://127.0.0.1:18081/api/v1/orders/ord_1001 \
  -concurrency 32 -duration 5s -warmup 500ms -json

./bin/wiretwin.exe replay testbed/evidence/ai.wt --listen 127.0.0.1:18082 \
  --chaos testbed/chaos-ai.yaml --seed 777
# 管理端点（仅 loopback）：GET /__wiretwin/health|telemetry|trace|chaos
# PUT /__wiretwin/chaos 热更新；POST /__wiretwin/shutdown 优雅停止
```

一键重跑完整端到端验证（需要 Node、`testbed/node_modules` 中的 playwright-core、Python + pytest、Chrome/Edge）：

```bash
node testbed/verify.mjs
```

该脚本会基于全新靶机重新录制三套正式会话，生成分析/差分/导出/回放/混沌/UI 证据，并重写 [testbed/verification_report.md](testbed/verification_report.md) 与 `docs/screenshots/` 截图；salt 只写入 OS 临时目录，不进入仓库。

## 4. CLI 手册

通用约定：

- 退出码：`0` 无回归/成功，`1` 检测到契约或性能回归，`2` 工具配置或运行错误。
- 分析/差分支持 `--json` 机器可读输出，`--junit <file>` 与 `--sarif <file>` 报告；`diff --report` 根据扩展名推断 `md/json/junit/sarif`。
- 所有子命令支持 `--help`。

### `wiretwin ca init|export`

本地自签 MITM 根证书管理（默认目录 `~/.wiretwin/ca`）。

```bash
wiretwin ca init [--dir <ca-dir>]
wiretwin ca export [--dir <ca-dir>] [--out <root-ca.pem>]
```

### `wiretwin record`

```text
wiretwin record --out <session.wt> [flags]
  --upstream <url>       反向代理上游（http://、https://、h2c://）；省略则启用正向 MITM 代理
  --listen <addr>        监听地址（默认 127.0.0.1:8080）
  --out <session.wt>     输出 SQLite WAL + Zstd CAS 会话数据库
  --redact <mode>        hmac（默认）| mask | off
  --import-har <file>    改为导入 HAR 1.2 文件
  --name <name>          会话名称
  --ca-dir <dir>         MITM CA 目录
  --salt-file <file>     HMAC 脱敏盐文件（默认 ~/.wiretwin/redact.salt）
  --insecure-upstream    跳过上游 TLS 证书校验（本地自签靶机 / TLS h2 录制）
  --max-size <size>      最大存储字节数（如 500MB）；超限返回 507
  --max-exchanges <n>    最大录制交换数（0 不限）；超限返回 507
  --auth-token <token>   所有端点要求 Bearer / X-WireTwin-Token / ?token=
  --allow-insecure-remote  显式允许非 loopback 监听且无 token（默认拒绝）
```

录制代理管理端点：`GET /__wiretwin/health`、`GET /__wiretwin/stats`、`POST /__wiretwin/shutdown`（仅 loopback）。停止时强制 WAL Checkpoint，保证会话文件完整。`--max-size`/`--max-exchanges` 超限时返回 HTTP 507 与 `X-Wiretwin-Limit: reached`，并记录 `limit_hits` 统计。

### `wiretwin analyze`

```text
wiretwin analyze <session.wt> [flags]
  --rules <file>     噪声规则覆写 YAML
  --json             输出机器可读 JSON
  --junit <file>     写 JUnit 报告
  --sarif <file>     写 SARIF 2.1.0 报告
  --proto <file>     Protobuf .proto 文件（可重复；用于 gRPC 请求/响应语义解码）
  --proto-dir <dir>  扫描 .proto 的目录（可重复）
  --grpc-reflect <url>  通过 gRPC Server Reflection 拉取描述符（支持 h2c://、http://、https://）
  --session <id>     指定数据库内会话（默认最新）
```

输出端点聚类、因果边、FSM 状态机/状态转移/环路、噪声字段/动态头与统计摘要。gRPC 交换在提供 `--proto` / `--proto-dir` / `--grpc-reflect` 后会将 Protobuf 帧解码为字段级 JSON 参与因果与噪声分类。

### `wiretwin diff`

```text
wiretwin diff <session.wt> --target-a <url> --target-b <url> --report <out> [flags]
  --target-a <url>             基线目标
  --target-b <url>             候选目标
  --report <file>              报告输出（"-" 为标准输出）
  --format <fmt>               md（默认）| json | junit | sarif | pr-comment（可由扩展名推断）
  --rules <file>               噪声规则覆写 YAML
  --rounds <n>                 每个交换采样轮次（默认 10）
  --latency-threshold-ms <ms>  P95 延迟增量阈值（默认 20）
  --ttft-threshold-ms <ms>     P95 TTFT 增量阈值（默认 20）
  --token-threshold-pct <pct>  LLM 输出 token 膨胀阈值（默认 20%）
  --epsilon <float>            JSON 浮点误差容忍（默认 1e-9）
  --timeout <duration>         单请求超时（默认 15s）
  --header <h>                 额外请求头 "Name: Value"（可重复，覆盖录制头）
  --auth-hook <cmd>            输出新鉴权头的命令（JSON 对象或 "Name: Value" 行）
  --safe-only                  仅重放 GET/HEAD/OPTIONS（可配合 --allow-path）
  --allow-path <glob>          safe-only 白名单（路径或 "METHOD /path" glob，可重复）
  --before-round <cmd>         每轮采样前执行 shell 钩子（env: WIRETWIN_ROUND/TARGET_A/TARGET_B）
  --after-round <cmd>          每轮采样后执行 shell 钩子
  --proto <file>               Protobuf .proto 文件（gRPC 语义差分，可重复）
  --proto-dir <dir>            .proto 目录（可重复）
  --grpc-reflect <url>         从 gRPC Server Reflection 拉取描述符
  --json                       同时向 stdout 打印 JSON
  --junit <file>               写 JUnit 报告
  --sarif <file>               写 SARIF 2.1.0 报告
  --session <id>               指定会话
```

`.wiretwin-rules.yaml` 示例：

```yaml
rules:
  - path: "$.meta.request_id"
    action: ignore
    reason: "request id is noise"
  - path: "$.price"
    action: strong
    reason: "price type drift must fail"
```

### `wiretwin shadow`

Live Shadow Diff 异步镜像代理：primary 响应同步返回给客户端，candidate 在后台 worker 中异步镜像并对比，不阻塞主流量。

```text
wiretwin shadow --primary <url> --candidate <url> --listen <addr> [flags]
  --primary <url>       主流量上游（同步转发）
  --candidate <url>     候选上游（异步镜像副本）
  --listen <addr>       监听地址（默认 127.0.0.1:8080）
  --mirror-writes       同时镜像 POST/PUT/PATCH/DELETE（默认仅 GET/HEAD/OPTIONS）
  --sample-rate <0..1>  镜像采样比例（默认 1）
  --timeout <duration>  单次上游超时（默认 10s）
  --max-body-bytes <n>  最大捕获/比较响应体（默认 8MiB）
  --rules <file>        噪声规则 YAML
  --header <h>          同时附加到两个上游的请求头（可重复）
  --max-inflight <n>    最大并发 candidate 镜像请求（默认 4）
  --max-queue <n>       最大镜像等待队列（默认 512）
  --drop-policy <p>     队列溢出策略：newest | oldest（默认 newest）
  --auth-token <token>  所有端点要求 token
  --allow-insecure-remote  显式允许非 loopback 监听且无 token（默认拒绝）
  --report <file>       关闭时写 Markdown 报告
  --json <file>         关闭时写 JSON 报告
  --fail-on-diff        存在活跃差异时退出码 1
```

管理端点（仅 loopback）：`GET /__wiretwin/shadow/health|stats|findings|report`，`POST /__wiretwin/shutdown` 或 `/__wiretwin/shadow/shutdown`。Shadow 使用动态噪声模型屏蔽 UUID/时间戳/动态头等噪声，默认 `TYPE_DRIFT`/`SCHEMA_BREAK`/`STATUS_CHANGE` 等语义差异计入活跃发现。`--max-inflight`/`--max-queue`/`--drop-policy` 提供背压丢弃，candidate 卡死或超时不会阻塞主链路；统计满足 `mirrored + dropped = forwarded`。

### `wiretwin slice` / `sanitize` / `merge`

```text
wiretwin slice <session.wt> --out <sliced.wt> [--id <n> ...] [--endpoint <glob> ...]
  [--from <time>] [--to <time>] [--with-causal] [--name <name>] [--force]
wiretwin sanitize <session.wt> --out <sanitized.wt> [--regex <pattern> ...] [--jsonpath <path> ...]
  [--rules <file>] [--replacement <text>] [--redact-leaks] [--report <file>] [--json] [--name <name>] [--force]
wiretwin merge <a.wt> <b.wt> [...] --out <merged.wt> [--name <name>] [--force]
```

- `slice`：按交换 id、端点 glob（模板/路径/`METHOD path`）、RFC3339 或 Unix 时间裁剪；`--with-causal` 沿因果图展开完整因果闭包并重算分析。
- `sanitize`：自定义 regex 与 JSONPath 规则（支持 YAML/JSON `rules` 文件），`--redact-leaks` 额外遮蔽内置 JWT / API key / 邮箱 / 手机号 / Luhn 银行卡泄露；`--report`/`--json` 输出脱敏前后泄露审计（by_type 计数与 findings）。
- `merge`：按 `StartedAtNs` 合并多个会话、复制噪声规则并重算分析。

### `wiretwin baseline`

```text
wiretwin baseline record --db <history.wtdb> --report <diff.json> [--session <id>] [--target-a <url>] [--target-b <url>]
wiretwin baseline check --db <history.wtdb> [--window 5] [--report <current.json>] [--json]
wiretwin baseline list --db <history.wtdb> [--limit 20] [--json]
```

将 `diff --format json` 报告写入 SQLite `baseline_runs` 表；`check` 计算尾部连续严格退化 run 数，达到 `--window` 时退出码 1（否则 0）；`--report` 可在不落库的情况下追加当前报告评估。Studio 传入 `--trend-db` 后，每次差分完成会自动写入趋势库并在总览面板展示健康分 Sparkline、连续退化 verdict 与最近 runs。

### `wiretwin replay`

```text
wiretwin replay <session.wt> --listen <addr> [flags]
  --listen <addr>   监听地址（默认 127.0.0.1:8081）
  --chaos <file>    混沌 YAML 配置
  --seed <int>      Seed（覆盖配置文件；默认 42）
  --strict          未知资源 ID 返回 404（默认合成 Fallback 响应）
  --header <h>      额外请求头 "Name: Value"（可重复）
  --auth-hook <cmd> 输出新鉴权头的命令（JSON 对象或 "Name: Value" 行）
  --safe-only       拒绝写方法（GET/HEAD/OPTIONS 与 --allow-path 白名单除外）
  --allow-path <glob>  safe-only 白名单（路径或 "METHOD /path" glob，可重复）
  --mock-file <file>  Mock 响应模板 YAML（默认读取会话旁 .wiretwin-mocks.yaml）
  --session <id>    指定会话
```

混沌 YAML 字段：`enabled`、`seed`、`status_rate`、`status_codes`、`utf8_split_rate`、`jitter_ms`、`long_tail_rate`、`long_tail_ms`、`tcp_cut_rate`、`bandwidth_kbps`、`clock_skew_ms`。

回放管理端点（仅 loopback）：`GET /__wiretwin/health`、`GET /__wiretwin/telemetry`、`GET /__wiretwin/trace`、`POST /__wiretwin/trace/reset`、`GET/PUT /__wiretwin/chaos`、`POST /__wiretwin/shutdown`。

### `wiretwin export`

```text
wiretwin export <session.wt> --format openapi|pytest|k6|rules --out <dir> [--rules <file>] [--session <id>]
```

产物：`openapi.yaml`（OpenAPI 3.1，含 `x-wiretwin` 扩展；纯 WebSocket 会话在 `x-wiretwin.websockets` 中记录并通过校验）；`test_wiretwin_contract.py` + `requirements.txt`；`wiretwin_load_test.js`；`.wiretwin-rules.yaml`（`rules` 列表，不含空 id/session/created_at 噪声字段，可回灌 `analyze --rules` / `diff --rules`）。

### `wiretwin ui`

```text
wiretwin ui <session.wt> --listen <addr> [flags]
  --target-a <url>              Diff Studio 基线目标
  --target-b <url>              Diff Studio 候选目标
  --rounds <n>                  差分采样轮次（默认 10）
  --rules <file>                噪声规则文件
  --proto <file>                Protobuf .proto 文件（可重复；gRPC 解码面板）
  --proto-dir <dir>             .proto 目录（可重复）
  --grpc-reflect <url>          从 gRPC Server Reflection 拉取描述符
  --mock-file <file>            Mock 模板 YAML（默认会话旁 .wiretwin-mocks.yaml）
  --session-dir <dir>           额外扫描 .wt 会话的目录（可重复）
  --trend-db <file>             趋势基线 SQLite 数据库（自动记录 Studio 差分）
  --auth-token <token>          API/WS 要求 token（静态资源免鉴权；支持 ?token= 供浏览器 WebSocket）
  --allow-insecure-remote       显式允许非 loopback 监听且无 token（默认拒绝）
  --no-replay                   不自动启动内嵌回放服务
  --open                        启动后尝试打开浏览器
  --session <id>                指定数据库内会话
```

Studio 管理/数据 API 全部挂载在同一端口：`/api/health|session|sessions|session/open|overview|exchanges|exchanges/{id}|endpoints|graph|diff|diff/run|noise|rules|rules/export|replay|replay/start|replay/stop|replay/restart|replay/send|replay/chaos|trends|telemetry|export|export/repro|logs`、`/api/record/status|record/start|record/stop`、`/api/import/har|import/wt`、`/api/mocks|mocks/export` 与 WebSocket `/ws/telemetry`。其中 `/api/replay/send` 支持编辑单个请求并返回录制/实际响应与 Side-by-Side JSON diff；`/api/export/repro` 按多选 ids + 因果闭包打包 zip（`repro.wt`、`README.md`、`manifest.json`、`findings.json`）；`/api/trends` 返回趋势历史与连续退化检查；`/api/exchanges/{id}` 额外返回 `llm` 语义摘要。

Mock 模板 YAML 示例（保存到 sidecar 后热更新内嵌回放）：

```yaml
mocks:
  - id: mock-product
    method: GET
    path: /api/v1/products/{id}
    status: 209
    headers:
      Content-Type: application/json
      X-Mock-Test: wiretwin
    body: '{"mocked":true}'
    delay_ms: 12
    enabled: true
```

`enabled` 缺省为 true；命中响应带 `X-Wiretwin-Mock: <id>` 头；路径支持精确匹配、`{id}` 单段通配与录制模板匹配。

## 5. 架构

```text
wiretwin/
├── cmd/wiretwin/            CLI 入口、子命令路由、退出码、信号优雅停机
├── internal/
│   ├── model/               Exchange / Frame / Analysis / DiffFinding / NoiseRule 等领域模型
│   ├── codec/               压缩编解码（gzip/deflate/br/zstd）、二进制魔数与内容类型
│   ├── storage/             纯 Go SQLite WAL + Zstd CAS；Sessions/Exchanges/Frames/Blobs/...
│   ├── redact/              结构保留型 PII/密钥脱敏与带盐确定性 HMAC 假名化
│   ├── proxy/               HTTP/1.1、h2c/TLS h2、gRPC（含 bidi）、SSE、WebSocket（心跳标记）录制代理、HAR 导入、MITM CA、录制上限
│   ├── grpcproto/           proto3 子集解析、length-prefixed Protobuf 帧编解码、FileDescriptorSet 与 Server Reflection
│   ├── reqopt/              header/auth-hook 解析、shell 命令钩子、safe-only/allow-path 策略
│   ├── netguard/            loopback 监听校验、非 loopback 安全门禁、Bearer/header/query token 鉴权
│   ├── llm/                 OpenAI Chat/Responses、Anthropic、Gemini（JSON/SSE）语义解析与 token/TTFT/TPOT 指标
│   ├── infer/               URL Trie 聚类、GraphQL AST 拆分、因果图、Tarjan FSM、噪声分类器、MCP 虚拟端点与生命周期边
│   ├── chaos/               固定 Seed SplitMix64 确定性故障与流式分帧注入
│   ├── diff/                JSON/SSE/WS/gRPC/LLM 语义差分、Mann-Whitney U、报告与规则引擎、PR Comment、心跳过滤
│   ├── shadow/              Live Shadow Diff 异步镜像代理、动态噪声模型、延迟窗口、背压队列与报告
│   ├── sessionops/          会话 slice/sanitize/merge、自定义与内置泄露脱敏审计
│   ├── trend/               SQLite 趋势基线、连续退化检查
│   ├── replay/              内存 FSM 数字孪生、通用状态推断、gRPC 流式回放、Mock 模板、Fallback 合成、内嵌回放与遥测
│   ├── exporter/            OpenAPI 3.1 生成/校验、pytest / k6 / rules YAML 合成
│   └── server/              Studio REST/WS API、会话切换/录制/HAR/.wt/Mock/趋势/排障 API、静态资源 go:embed（dist/）
├── web/src/
│   ├── styles/              按视图拆分的样式表（tokens/layout/components/shell/overlays/traffic/diff/...）
│   ├── state/useStudioData.ts   Studio 数据加载、轮询与遥测 WebSocket 状态
│   ├── components/          Topbar / Sidebar / Dock 壳层组件
│   └── views/               Overview / Endpoints / Graph / Traffic / Diff / Chaos / Sessions
├── testbed/                 5 个对抗性靶机（orders/ai/collab/grpc/llm）、场景驱动、verify.mjs、final_ui_verify.mjs、loadgen、正式证据
├── scripts/                 build.sh / build.ps1 跨平台构建脚本
├── .github/workflows/       ci.yml 三平台 CI、release.yml Tag 发布、pr-comment.yml 语义差分 PR 评论
├── Dockerfile               Node 构建 → Go 静态交叉编译 → scratch 非 root 镜像（目标 <25MB）
├── docker-compose.shadow.yml Shadow + Studio 本地 Compose 示例
├── docs/screenshots/        正式验证截图（30 张）
├── PROGRESS.md              门禁证据与性能优化账本
└── README.md
```

数据流：`record` 将请求/响应、帧与元数据写入 SQLite WAL，大载荷按 Zstd 分块进入 CAS（可设 `--max-size`/`--max-exchanges` 背压上限）；`analyze` 读取交换生成端点聚类、因果边与 FSM 并保存噪声模型（gRPC 经 `.proto`/Reflection 解码为字段级 JSON，MCP 推断虚拟端点与生命周期边）；`diff` 按多轮采样重放并比较 A/B 语义结果（JSON/SSE/WS/gRPC 帧/LLM 指标），噪声规则实时重算健康分并输出 Markdown/PR Comment；`shadow` 将线上流量同步转发 primary 并异步镜像到 candidate 做持续语义对比；`replay` 基于通用状态推断与录制样本合成有状态响应（含 gRPC 逐帧时序回放），优先返回 Mock 模板并叠加确定性混沌与遥测；`exporter` 复用同一分析与噪声上下文生成契约资产与规则 YAML；`server` 将全部能力暴露给内嵌 Studio，并提供会话切换、进程内录制、HAR/.wt 导入、Mock 热更新、趋势面板、编辑重放与最小复现包导出。

## 6. Web Studio 操作指引

打开 Studio 后：

- **左侧 Icon Rail**：会话总览、端点目录、因果图谱、瀑布流与流、语义差分、混沌与遥测、会话/录制/Mock；底部命令面板与暗/浅主题切换；顶栏会话名按钮可直达会话工作台。
- **因果图谱**：滚轮缩放（20%–300%）、拖拽平移、缩略图、分层/力导向布局、FSM 与因果 DAG 切换；点击节点高亮上下游链路，点击边弹出字段映射卡片并联动右侧 Inspector。
- **瀑布流与流**：组合筛选（协议/状态含 4xx–5xx 与错误/最小耗时/正文关键词/仅回归/仅噪声）与多选“导出复现包”（含因果闭包）；上方微秒级时间轴；下方 SSE/LLM 播放器支持播放/暂停/倍速/逐帧、语义重组/原始帧/UTF-8 Hex 三态；LLM 语义分轨展示 provider/model/finish/TTFT/TPOT/Token/事件指标、思考链折叠、正文与 Tool Call 卡片（非法参数警告）；WebSocket 展示双向消息气泡、二进制 Hex 与心跳折叠开关；gRPC 展示请求/响应字段级 JSON、请求/响应逐帧解码（含 client/server/bidi streaming 标记与 gzip 帧），未加载 schema 时给出 `--proto`/`--grpc-reflect` 提示。
- **Inspector 排障**：交换详情新增“代码”页签（curl / fetch / Python / pytest Copy-as-Code + 复制）与“编辑重放”页签（修改 method/path/query/headers/body/target 后发送，实时展示状态差异、findings 与 JSON Side-by-Side / 文本对比）。
- **趋势基线**：总览面板展示 SQLite 历史 run 数量、健康分 Sparkline、健康分/回归变化、连续退化 verdict 与最近 8 条记录；未配置 `--trend-db` 时给出启动提示。
- **会话、录制与 Mock**：列出当前目录与 `--session-dir` 中的 `.wt` 会话并点击切换（自动重载分析/回放/Mock）；一键启动进程内录制代理（显示代理 URL/统计，停止后自动保存并打开新会话）；拖拽/选择 HAR 1.2 或 `.wt` 会话导入并自动分析；可视化编辑 Mock 响应模板（从已录制请求预填响应，状态码/头/体/延迟/启停），保存到 `.wiretwin-mocks.yaml` 并热应用到内嵌回放，支持一键导出 Mock YAML。
- **语义差分**：Side-by-Side / Unified 切换；筛选“仅破坏性 / 含噪声字段 / 仅延迟退化”；每条差异旁按钮三态循环：`标记为噪声`（ignore）→ `取消噪声`（strong）→ `恢复自动`（auto，移除规则），后端实时重算健康分与退出码。
- **混沌与遥测**：左侧滑块与原生 YAML 双向同步、Seed 锁定与热更新；右侧 RPS 折线、4xx/5xx 占比、TTFT 直方图、活跃流与故障类型分布，通过 WebSocket 实时推送。
- **导出**：顶栏导出按钮切换 OpenAPI 3.1 / pytest / k6 / Rules YAML，实时生成文件、支持复制/单文件下载/ZIP 下载；差分规则面板也提供 `.wiretwin-rules.yaml` 直接下载。
- **快捷键**：`Ctrl/⌘ + K` 命令面板，`/` 聚焦搜索，`j`/`k` 上下选择交换，`Esc` 关闭弹层/抽屉；分栏尺寸持久化到 `localStorage`。
- **功能指南与快速上手**：首次进入总览显示四步上手条与「查看功能指南」，左侧栏「指南」、命令面板或 `?` 可打开完整指南；指南卡片可点击跳转对应视图。
- **界面语言（中/英）**：左侧栏语言按钮或命令面板在简体中文与 English 间切换；选择持久化到 `localStorage`（`wt.lang`），同步 `<html lang>` 与日期/数字 locale；英文模式覆盖全部 7 个视图、指南、导出、命令面板、Inspector 与无障碍属性（`title`/`aria-label`/`placeholder`），390px 下无横向溢出。
- **响应式**：≥1440px 三栏；1024–1439px Inspector 抽屉；<1024px 顶部导航 + 移动底栏 + 单列卡片；390px 无横向溢出。

### 截图

| 概览 | 因果图谱 | 语义差分 |
| :---: | :---: | :---: |
| ![会话总览](docs/screenshots/01-overview.png) | ![因果图谱](docs/screenshots/03-graph.png) | ![语义差分](docs/screenshots/05-diff-findings.png) |
| **SSE 语义播放器** | **WebSocket 播放器** | **混沌与遥测** |
| ![SSE 播放器](docs/screenshots/13-ai-sse-player.png) | ![WebSocket 播放器](docs/screenshots/16-collab-ws-player.png) | ![混沌与遥测](docs/screenshots/06-chaos.png) |
| **会话/录制/Mock 工作台** | **gRPC 语义解码** | **gRPC Server Streaming** |
| ![会话工作台](docs/screenshots/18-sessions.png) | ![gRPC 解码](docs/screenshots/19-grpc.png) | ![gRPC 流式](docs/screenshots/20-grpc-stream.png) |
| **Copy-as-Code 排障** | **编辑重放 Side-by-Side** | **WS 心跳折叠** |
| ![Copy-as-Code](docs/screenshots/21-inspector-code.png) | ![编辑重放](docs/screenshots/22-inspector-replay.png) | ![WS 心跳](docs/screenshots/23-collab-heartbeats.png) |
| **gRPC 双向流** | **LLM 语义分轨** | **Anthropic 思考链/Tool Use** |
| ![gRPC 双向流](docs/screenshots/24-grpc-bidi.png) | ![LLM 语义](docs/screenshots/25-llm-panel.png) | ![Anthropic](docs/screenshots/26-llm-anthropic.png) |

完整 30 张截图（含端点目录、图谱边映射、Unified Diff、导出、命令面板、浅色主题、1280/900/390 响应式、原始帧与 Hex 视图、会话工作台、gRPC/LLM 面板与排障视图）位于 [docs/screenshots/](docs/screenshots/)。

## 7. 自建对抗性测试台与验证

`testbed/cmd/testbed` 提供五个有状态靶机（orders / ai / collab / grpc / llm），前三个各有 `v1` 基线与 `v2` 回归版，共埋入 12 个隐蔽 Bug；gRPC 靶机提供 `approval.ApprovalService`（GetApproval / CreateApproval / WatchApprovals / Chat 双向流 + h2c/TLS ALPN h2 + Server Reflection），v2 将 `amount` 12.5→13.5、`decision` PENDING→APPROVED、Watch 第二帧 REJECTED、Chat 逐帧 decision APPROVED→REJECTED；`--tls` 使用自签证书验证 TLS h2；`--pii` 在商品响应中注入合成 PII/密钥用于 sanitize 审计；llm 靶机提供 OpenAI Chat Completions（JSON/SSE + reasoning_content/tool_calls/usage）、Anthropic Messages（thinking/tool_use）与 MCP JSON-RPC/SSE（initialize / tools/list / tools/call get_weather|get_time）：

- **orders**：价格 float→string 类型漂移；`shipping.zip` 偶发丢失；取消后仍可支付（409→200）；`prod_tail` +45ms 尾延迟；分页列表漏最后一条。
- **ai**：SSE 分包边界变化 + 语义文本替换；中文 UTF-8 chunk 边界截断；TTFT +60ms；丢失 `[DONE]`。
- **collab**：广播缺失 `seq`；异常 Close 1011；二进制快照截断。
- **grpc**：Protobuf 字段级语义回归（`$.amount`、`$.decision`、Watch 流第二帧、Chat 双向流逐帧 `$.grpc.frames[0].amount`），用于验证 `.proto` 解码、Reflection、TLS ALPN h2、噪声字段 `$.trace_id`/`$.updated_at` 屏蔽、流式多帧比较与按 offset 回放。
- **llm**：LLM/MCP 语义回归（tool name `get_weather`→`lookup_weather`、参数截断非法 JSON、finish_reason `tool_calls`→`length`、output token 24→52、Anthropic stop_reason `end_turn`→`max_tokens`），以及 MCP 4 个虚拟端点与 3 条生命周期边。

正式验证结果（详见 [testbed/verification_report.md](testbed/verification_report.md)）：

- 12/12 埋雷自动检出；动态噪声自比对 10 轮 0 误报（`noise-self` 同实例 0 回归 / 78 噪声屏蔽 + orders/ai/collab 同版本全量自比对 0 回归，分别屏蔽 130 / 20 / 12）。
- pytest：orders 15 passed、ai 4 passed、collab 1 passed；OpenAPI 3.1 内置校验通过；k6 `node --check` 通过。
- 回放：动态创建/查询/取消/支付生命周期、未知 ID 冷启动合成、`--strict` 404；loadgen 32 并发 5s 实测 **80,397.4 RPS**、0 errors、P50 0.515ms、P95 1.077ms、P99 **1.548ms**、Max 6.203ms（401,991 请求）。
- 混沌：seed=777 的 40 次 SSE 请求触发 `status_inject` / `utf8_split` / `tcp_cut` / `long_tail` / `sse_jitter` / `chunk_split`；同 Seed 5 次逐字节确定性由 Go 测试验证；热更新成功。
- 鉴权/只读/钩子/规则：`diff --safe-only --allow-path ... --header ... --auth-hook ... --before-round ... --after-round ...` 48 次鉴权请求全部通过、0 未授权、跳过 3 个危险交换；`.wiretwin-rules.yaml` 导出并回灌 `analyze --rules` 成功。
- gRPC：h2c 录制 `grpc.wt` 7 个交换（含 Chat bidi 3+3 帧）；`analyze --proto approval.proto` 与 `--grpc-reflect` 均识别 `$.trace_id`/`$.updated_at`；`diff --proto` 检出 20 个回归（`$.amount` 12.5→13.5、`$.decision` PENDING→APPROVED、双向流 `$.grpc.frames[0].amount` 12.5→13.5），噪声屏蔽 17。TLS h2 录制 `grpc-tls.wt` 协商 `upstream_proto=HTTP/2.0`、`client_proto=HTTP/2.0`、`grpc_status=0`。
- LLM/MCP：`llm.wt` 7 个交换，`analyze` 产出 4 个 MCP 虚拟端点（`/mcp#mcp:initialize`、`tools/list`、`tools/call:get_weather`、`tools/call:get_time`）与 3 条 MCP 生命周期边；`diff` 检出 24 个回归（`tool_call_drifts=5`、`finish_reason_changes=3`、`token_inflations=6`），噪声屏蔽 20；`llm-pr-comment.md`（2,870 B）为真实 `--format pr-comment` 输出；Studio LLM detail API 验证 OpenAI SSE 与 Anthropic 语义。
- 会话变换与安全：`slice --endpoint '*pay*'` 得到 2 个交换、`--with-causal` 展开 15 个交换/61 条因果边；`sanitize` 对合成 PII/密钥从 46 处泄露（api_key 8、bank_card 14、email 8、jwt 8、phone 8）降至 0，并验证 regex/JSONPath 标记；`merge` 得到 17 个交换。非 loopback 监听无 token 拒绝退出码 2；录制代理与 Studio token 未授权 401、Bearer/header/query 200；`--max-exchanges 2` 第 3 次请求返回 507 + `X-Wiretwin-Limit: reached`。
- 趋势基线：真实 diff 报告写入 `trend-history.wtdb` 后，`baseline check --window 5` 退出码 0（连续退化 2/5），`--window 2` 退出码 1（2/2）；Studio 差分自动落库 1 条 run，`/api/trends?window=2` 返回 degraded=true。
- Live Shadow Diff：orders v1 primary / v2 candidate，`--mirror-writes` 下转发/镜像/比较 15 个请求，检出 9 个活跃发现（全部 breaking），动态噪声屏蔽 123，报告 `testbed/evidence/shadow-report.md` / `.json`。
- Shadow 背压与卡死隔离：candidate 延迟 600ms，`--max-inflight 2 --max-queue 2 --drop-policy newest` 下 40 次主链路请求全部成功，mirrored=6、dropped=37、mirror_errors=0；直连 primary P99 1.349ms → 经 Shadow P99 1.523ms（Δ +0.174ms < 1ms）。
- Studio 工作台：会话列表与 orders⇄ai 切换、Mock 保存 sidecar 并热应用（HTTP 209、`X-Wiretwin-Mock: mock-verify`、延迟 13ms、YAML 导出 347 B）、HAR 1.2 导入自动打开（1 交换）、`.wt` 上传自动打开（orders-slice，2 交换）、一键录制启动/停止并自动打开（1 交换，录制中切换会话 409）、编辑重放修改路径产生 10 条差异、最小复现包 zip（24,585 B，15 个交换 + 61 条因果边，含 `repro.wt`/`README.md`/`manifest.json`/`findings.json`）；均经 `studio-workspace.json` 记录。
- Web Studio：0 控制台错误、0 页面异常、0 外部 origin 请求；噪声 ignore→strong→auto 三态回滚正常；趋势面板、瀑布流组合筛选/多选复现导出、Copy-as-Code、编辑重放 Side-by-Side、WS 心跳折叠（13→19→13 bubbles）、gRPC 双向流请求帧与 LLM 语义分轨（OpenAI/Anthropic）均通过；30 张截图来自正式证据。
- 测试：全量 `go test ./...` 与 `CGO_ENABLED=1 go test -race ./...` 全绿（158 个 Test 函数）；本轮重跑五个 Fuzz 冒烟全部 PASS（`FuzzCompareJSONValues` 57,162、`FuzzClusterPaths` 155,960、`FuzzCausalExtraction` 52,270、`FuzzParseSSE` 138,575、`FuzzReadWSFrame` 131,228 次执行，合计 535,195 次、0 崩溃，日志 `testbed/evidence/logs/fuzz-round2.log`）；跨平台编译 Linux amd64/arm64、macOS amd64/arm64、Windows amd64 通过。Docker CLI 未安装，镜像未实际构建（已用 linux/amd64 剥离后静态二进制 17,416,352 B 验证体积目标）。
- 第二轮全面审查与回归（2026-12-31）：对全部后端包、CLI、导出器与前端交互逐项复审并修复确认的潜在缺陷：统一录制/会话并发锁序（`importMu -> recordMu -> stateMu`，`handleRecordStop` 全程持 `importMu`、`stopRecordingInternal` 全程持 `recordMu`、`/api/record/status` 脱离外层 `stateMu`）；Studio 写请求严格 JSON 与请求体限流（413/400，保留既有错误文案）；编辑重放拒绝跟随重定向并限制响应体 8MB；Shadow 双侧忽略 `Date`、primary 不再对长流式响应设置总超时；k6/pytest WS 导出补齐路径/query/二进制 base64 与纯文本预期；CLI `record` 仅 `hmac` 加载盐、先校验参数与监听再创建输出、HAR 失败清理、`slice`/`sanitize`/`merge` 同路径输出防护；codec gzip 魔数放宽为 `1f 8b 08`、reqopt 头名/头值严格校验、LLM SSE 路径回退与 CR/CRLF/注释行处理、代理 spool 错误传播与 WS 拒绝响应流式回写；前端会话切换清空旧状态并防过期响应、命令面板/差分/图谱/趋势/复制按钮等交互稳健性修复；新增 13 个回归测试（全仓 158 个 `Test*` 函数）；英文审计 76 次扫描 0 非预期中文残留（仅语言按钮/命令 hint 的 `中文`），0 console/page error、390px 无横向溢出；`node testbed/verify.mjs` 全绿（97.6s）。

## 8. 性能

两轮性能优化（完整数据与 pprof 见 [PROGRESS.md](PROGRESS.md) 与 `testbed/evidence/perf/`）：

| 基准（16 核，`-benchmem`） | 基线 | 第 1 轮 | 第 2 轮 | 总提升 |
| :--- | ---: | ---: | ---: | ---: |
| `BenchmarkReplayServerJSON` | 17,306 ns/op · 8,595 B/op · 136 allocs/op | 771.7 ns/op · 764 B/op · 9 allocs/op | **527.5 ns/op · 541 B/op · 3 allocs/op** | 32.8× 更快，allocs −97.8% |
| `BenchmarkReplayServerSSE` | 15,357 ns/op · 6,447 B/op · 56 allocs/op | 1,015 ns/op · 937 B/op · 12 allocs/op | **565.3 ns/op · 730 B/op · 5 allocs/op** | 27.2× 更快，allocs −91.1% |
| `BenchmarkEngineGetRecorded` | 11,845 ns/op · 7,987 B/op · 128 allocs/op | 546.8 ns/op · 688 B/op · 7 allocs/op | **356.2 ns/op · 496 B/op · 3 allocs/op** | 33.3× 更快，allocs −97.7% |

最终正式 `orders.wt` 回放负载（32 并发，5s，warmup 500ms，2026-12-31 最终验证运行）：401,991 请求，0 errors，**80,397.4 RPS**，P50 0.515ms，P95 1.077ms，P99 1.548ms，Max 6.203ms（门禁要求 ≥ 5,000 RPS；RPS 随机器负载波动，报告以当次 `orders-replay-load.json` 为准）。优化前未运行 loadgen（不伪造优化前 RPS/P99），基线与优化后均保留真实 `go test -bench` 数据及 pprof CPU/Heap 档案。

## 9. 安全与说明

- 录制脱敏默认开启 `hmac`，盐文件只保存在用户指定路径（验证脚本使用 OS 临时目录）；仓库不包含 salt、密钥或凭据。
- 非 loopback 监听默认拒绝：`record`/`replay`/`shadow`/`ui` 绑定非 loopback 地址时必须提供 `--auth-token` 或显式 `--allow-insecure-remote`；鉴权支持 Bearer / `X-WireTwin-Token` / `?token=`（静态资源免鉴权）；Studio 导出 ZIP、规则 YAML、Mock YAML 与最小复现包均通过带鉴权 fetch 下载（支持 `--auth-token` 模式）；`/__wiretwin/chaos` 与 `/__wiretwin/trace/reset` 强制 loopback 校验。
- 录制背压上限：`--max-size` 与 `--max-exchanges` 超限返回 507 + `X-Wiretwin-Limit: reached`；`sanitize --redact-leaks` 可对存量会话做 JWT/API key/邮箱/手机号/银行卡泄露扫描与脱敏审计（不记录原始泄露值，仅记录掩码与类型计数）；验证脚本使用的未脱敏合成夹具 `orders-raw.wt` 由 `--pii` 靶机临时生成，已被 `.gitignore` 排除，不进入仓库。
- Studio 静态资源全部内嵌，无外部 CDN 请求；自动化验证确认浏览器请求仅访问本地 Studio origin。
- 大型 100MB 载荷通过流式 CAS 落盘，实测堆增长 12.32MB（门禁 <50MB）；代理额外延迟 P99 实测 0.000ms（门禁 <5ms）。
- 平台：纯 Go 后端与 SQLite 实现支持 Windows/macOS/Linux；本次交付与全部实测在 Windows x64 完成，并已通过 Linux amd64/arm64、macOS amd64/arm64、Windows amd64 交叉编译检查；CI 工作流覆盖三平台。
- Live Shadow Diff 管理端点强制 loopback；默认不镜像写方法（需显式 `--mirror-writes`），避免误向候选服务写入。
- Studio 一键录制强制 loopback 监听（`127.0.0.1:0` / `localhost` / `::1`，非 loopback 返回 400；远程录制请使用 `wiretwin record --listen <addr> --auth-token <token>`）、`mask` 脱敏；`hmac` 使用进程内临时随机盐（不落盘）；并发启动录制串行化，录制中禁止切换会话与导入会话（UI 禁用导入区并给出提示）；`/api/session/open` 仅允许已配置会话目录/当前会话目录内的 `.wt`（越界 403），相对 `--session` 路径会规范化为绝对路径；HAR 导入上限 64MB、`.wt` 上传上限 256MB（`http.MaxBytesReader` + 计数复制，超限返回 413 且不落盘，multipart 临时文件自动清理）且默认脱敏；Mock 模板仅支持本地回放，`delay_ms` 上限 60000ms。
- gRPC 支持边界（如实说明）：内置 proto3 子集解析器支持常见标量/枚举/嵌套消息/oneof/map/repeated/service/import 与 `google.protobuf` 常用类型；支持 length-prefixed 帧、gzip 帧、h2c/TLS ALPN h2、client/server/bidi streaming 录制与按记录 offset 的逐帧回放、h2c/TLS 上的 Server Reflection（v1alpha/v1）与 FileDescriptorSet；不依赖官方 protobuf 运行时，不保留未知字段，不完整支持 proto2 groups/复杂自定义选项/全部 descriptor 依赖图解析。
- Docker / CI 说明：Dockerfile 与 Compose 示例已提供并通过 YAML 语法检查，但本次交付环境无 Docker CLI，未实际执行 `docker build`/`docker compose`；Release 工作流 5 个目标均已本地交叉编译通过，Docker 镜像体积目标基于 linux/amd64 剥离后静态二进制（17,416,352 B）估算。
