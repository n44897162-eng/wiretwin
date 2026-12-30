# WireTwin

**有状态流量因果孪生与流式差分回归引擎**。单文件零运行时依赖二进制（Go 后端 + `go:embed` 内嵌离线 Web Studio），覆盖 HTTP/1.1、HTTP/2(h2c)、gRPC、SSE、WebSocket、GraphQL 与 HTTPS MITM 录制、因果 FSM 推导、动态噪声屏蔽、确定性流式混沌、有状态回放以及 OpenAPI 3.1 / pytest / k6 资产合成。

- 预编译二进制：`bin/wiretwin.exe`（Windows x64，纯 Go，无 CGO 依赖）
- 端到端验证报告：[testbed/verification_report.md](testbed/verification_report.md)
- 长程进度与 8 阶段门禁证据：[PROGRESS.md](PROGRESS.md)

## 1. 核心能力

| 能力 | 说明 |
| :--- | :--- |
| 全协议录制 | 反向代理 / 正向 MITM；HTTP/1.1 Keep-Alive、chunked、h2c、gRPC 长度前缀帧与 Trailer、WebSocket 双向逐帧、SSE 事件解析、GraphQL 单端点 AST 拆分；gzip/deflate/br/zstd 透明解压与回放重编码；大载荷 CAS 流式落盘；本地自签 CA |
| 安全脱敏 | `Authorization` / `Cookie` / `X-Api-Key` / 高熵密钥 / 邮箱 / 手机号 / 银行卡扫描；支持 `hmac` 带盐确定性假名化、`mask`、`off`；保留因果值映射 |
| 智能推导 | Prefix Trie URL 聚类、值溯源因果图（JSON/Header/Cookie/JWT/Base64）、Tarjan SCC 环路守卫、FSM 状态机、冷启动 Fallback 合成 |
| 噪声分类 | UUID / ISO-8601 / Unix 时间戳 / JWT / ULID / TraceID / 动态头正则 + 多样本香农熵；`.wiretwin-rules.yaml` 或 Studio 规则覆写（ignore / strong / auto） |
| 语义差分 | JSON 结构化 Diff（类型漂移 / 缺失 / 新增 / 值变更 / 浮点容差 / 主键数组对齐）、SSE 语义重组与 TTFT、Mann-Whitney U 延迟显著性检验、退出码 0/1/2、JUnit/SARIF/JSON/Markdown |
| 确定性混沌 | 固定 Seed SplitMix64；UTF-8 多字节强拆、SSE 帧抖动/长尾、TCP 断流、带宽限速、429/502/503/504 注入、时钟偏移；运行中热更新 |
| 有状态回放 | 内存 FSM 数字孪生，动态创建 ID 贯穿 GET/cancel/pay 生命周期；未知 ID 合成或 `--strict` 404；内嵌实时遥测 |
| 导出器 | OpenAPI 3.1（Schema 联合类型/枚举/概率/噪声跳过 + 结构校验）、可执行 pytest 契约脚本、k6 负载脚本 |
| Web Studio | React + TypeScript + Vite，零外部 CDN/UI 库，`go:embed` 单二进制；暗/浅主题、Bento 仪表盘、无限画布图谱、瀑布流与 SSE/WS 播放器、Split/Unified 差分、混沌编排与实时遥测、响应式与 `Ctrl/⌘+K` 命令面板 |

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

# 1) 前端（修改 web/src 后执行；输出到 internal/server/dist）
cd web && npm install && npm run build && cd ..

# 2) 纯 Go 静态二进制（CGO_ENABLED=0）
CGO_ENABLED=0 go build -trimpath -o bin/wiretwin.exe ./cmd/wiretwin
CGO_ENABLED=0 go build -trimpath -o bin/testbed.exe ./testbed/cmd/testbed
CGO_ENABLED=0 go build -trimpath -o bin/loadgen.exe ./testbed/loadgen
```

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
```

录制代理管理端点：`GET /__wiretwin/health`、`GET /__wiretwin/stats`、`POST /__wiretwin/shutdown`（仅 loopback）。停止时强制 WAL Checkpoint，保证会话文件完整。

### `wiretwin analyze`

```text
wiretwin analyze <session.wt> [flags]
  --rules <file>     噪声规则覆写 YAML
  --json             输出机器可读 JSON
  --junit <file>     写 JUnit 报告
  --sarif <file>     写 SARIF 2.1.0 报告
  --session <id>     指定数据库内会话（默认最新）
```

输出端点聚类、因果边、FSM 状态机/状态转移/环路、噪声字段/动态头与统计摘要。

### `wiretwin diff`

```text
wiretwin diff <session.wt> --target-a <url> --target-b <url> --report <out> [flags]
  --target-a <url>             基线目标
  --target-b <url>             候选目标
  --report <file>              报告输出（"-" 为标准输出）
  --format <fmt>               md（默认）| json | junit | sarif（可由扩展名推断）
  --rules <file>               噪声规则覆写 YAML
  --rounds <n>                 每个交换采样轮次（默认 10）
  --latency-threshold-ms <ms>  P95 延迟增量阈值（默认 20）
  --ttft-threshold-ms <ms>     P95 TTFT 增量阈值（默认 20）
  --epsilon <float>            JSON 浮点误差容忍（默认 1e-9）
  --timeout <duration>         单请求超时（默认 15s）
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

### `wiretwin replay`

```text
wiretwin replay <session.wt> --listen <addr> [flags]
  --listen <addr>   监听地址（默认 127.0.0.1:8081）
  --chaos <file>    混沌 YAML 配置
  --seed <int>      Seed（覆盖配置文件；默认 42）
  --strict          未知资源 ID 返回 404（默认合成 Fallback 响应）
  --session <id>    指定会话
```

混沌 YAML 字段：`enabled`、`seed`、`status_rate`、`status_codes`、`utf8_split_rate`、`jitter_ms`、`long_tail_rate`、`long_tail_ms`、`tcp_cut_rate`、`bandwidth_kbps`、`clock_skew_ms`。

回放管理端点（仅 loopback）：`GET /__wiretwin/health`、`GET /__wiretwin/telemetry`、`GET /__wiretwin/trace`、`POST /__wiretwin/trace/reset`、`GET/PUT /__wiretwin/chaos`、`POST /__wiretwin/shutdown`。

### `wiretwin export`

```text
wiretwin export <session.wt> --format openapi|pytest|k6 --out <dir> [--rules <file>] [--session <id>]
```

产物：`openapi.yaml`（OpenAPI 3.1，含 `x-wiretwin` 扩展；纯 WebSocket 会话在 `x-wiretwin.websockets` 中记录并通过校验）；`test_wiretwin_contract.py` + `requirements.txt`；`wiretwin_load_test.js`。

### `wiretwin ui`

```text
wiretwin ui <session.wt> --listen <addr> [flags]
  --target-a <url>              Diff Studio 基线目标
  --target-b <url>              Diff Studio 候选目标
  --rounds <n>                  差分采样轮次（默认 10）
  --rules <file>                噪声规则文件
  --no-replay                   不自动启动内嵌回放服务
  --open                        启动后尝试打开浏览器
```

Studio 管理/数据 API 全部挂载在同一端口：`/api/health|session|overview|exchanges|endpoints|graph|diff|diff/run|noise|rules|replay|replay/start|replay/stop|replay/restart|replay/chaos|telemetry|export|logs` 与 WebSocket `/ws/telemetry`。

## 5. 架构

```text
wiretwin/
├── cmd/wiretwin/            CLI 入口、子命令路由、退出码、信号优雅停机
├── internal/
│   ├── model/               Exchange / Frame / Analysis / DiffFinding / NoiseRule 等领域模型
│   ├── codec/               压缩编解码（gzip/deflate/br/zstd）、二进制魔数与内容类型
│   ├── storage/             纯 Go SQLite WAL + Zstd CAS；Sessions/Exchanges/Frames/Blobs/...
│   ├── redact/              结构保留型 PII/密钥脱敏与带盐确定性 HMAC 假名化
│   ├── proxy/               HTTP/1.1、h2c、gRPC、SSE、WebSocket 录制代理、HAR 导入、MITM CA
│   ├── infer/               URL Trie 聚类、GraphQL AST 拆分、因果图、Tarjan FSM、噪声分类器
│   ├── chaos/               固定 Seed SplitMix64 确定性故障与流式分帧注入
│   ├── diff/                JSON/SSE/WS 语义差分、Mann-Whitney U、报告与规则引擎
│   ├── replay/              内存 FSM 数字孪生、Fallback 合成器、内嵌回放与实时遥测
│   ├── exporter/            OpenAPI 3.1 生成/校验、pytest 与 k6 合成
│   └── server/              Studio REST/WS API、静态资源 go:embed（dist/）
├── web/                     React + TypeScript + Vite 前端工程（构建到 internal/server/dist）
├── testbed/                 3 个对抗性靶机、场景驱动、verify.mjs、loadgen、正式证据
├── docs/screenshots/        正式验证截图（21 张）
├── PROGRESS.md              门禁证据与性能优化账本
└── README.md
```

数据流：`record` 将请求/响应、帧与元数据写入 SQLite WAL，大载荷按 Zstd 分块进入 CAS；`analyze` 读取交换生成端点聚类、因果边与 FSM 并保存噪声模型；`diff` 按多轮采样重放并比较 A/B 语义结果，噪声规则实时重算健康分；`replay` 基于 FSM 与录制样本合成有状态响应，并叠加确定性混沌与遥测；`exporter` 复用同一分析与噪声上下文生成契约资产；`server` 将全部能力暴露给内嵌 Studio。

## 6. Web Studio 操作指引

打开 Studio 后：

- **左侧 Icon Rail**：会话总览、端点目录、因果图谱、瀑布流与流、语义差分、混沌与遥测；底部命令面板与暗/浅主题切换。
- **因果图谱**：滚轮缩放（20%–300%）、拖拽平移、缩略图、分层/力导向布局、FSM 与因果 DAG 切换；点击节点高亮上下游链路，点击边弹出字段映射卡片并联动右侧 Inspector。
- **瀑布流与流**：上方微秒级时间轴；下方 SSE 播放器支持播放/暂停/倍速/逐帧、语义重组/原始帧/UTF-8 Hex 三态；WebSocket 展示双向消息气泡与二进制 Hex。
- **语义差分**：Side-by-Side / Unified 切换；筛选“仅破坏性 / 含噪声字段 / 仅延迟退化”；每条差异旁按钮三态循环：`标记为噪声`（ignore）→ `取消噪声`（strong）→ `恢复自动`（auto，移除规则），后端实时重算健康分与退出码。
- **混沌与遥测**：左侧滑块与原生 YAML 双向同步、Seed 锁定与热更新；右侧 RPS 折线、4xx/5xx 占比、TTFT 直方图、活跃流与故障类型分布，通过 WebSocket 实时推送。
- **导出**：顶栏导出按钮切换 OpenAPI 3.1 / pytest / k6，实时生成文件、支持复制/单文件下载/ZIP 下载。
- **快捷键**：`Ctrl/⌘ + K` 命令面板，`/` 聚焦搜索，`j`/`k` 上下选择交换，`Esc` 关闭弹层/抽屉；分栏尺寸持久化到 `localStorage`。
- **响应式**：≥1440px 三栏；1024–1439px Inspector 抽屉；<1024px 顶部导航 + 移动底栏 + 单列卡片；390px 无横向溢出。

### 截图

| 概览 | 因果图谱 | 语义差分 |
| :---: | :---: | :---: |
| ![会话总览](docs/screenshots/01-overview.png) | ![因果图谱](docs/screenshots/03-graph.png) | ![语义差分](docs/screenshots/05-diff-findings.png) |
| **SSE 语义播放器** | **WebSocket 播放器** | **混沌与遥测** |
| ![SSE 播放器](docs/screenshots/13-ai-sse-player.png) | ![WebSocket 播放器](docs/screenshots/16-collab-ws-player.png) | ![混沌与遥测](docs/screenshots/06-chaos.png) |

完整 21 张截图（含端点目录、图谱边映射、Unified Diff、导出、命令面板、浅色主题、1280/900/390 响应式、原始帧与 Hex 视图）位于 [docs/screenshots/](docs/screenshots/)。

## 7. 自建对抗性测试台与验证

`testbed/cmd/testbed` 提供三个有状态靶机，各有 `v1` 基线与 `v2` 回归版，共埋入 12 个隐蔽 Bug：

- **orders**：价格 float→string 类型漂移；`shipping.zip` 偶发丢失；取消后仍可支付（409→200）；`prod_tail` +45ms 尾延迟；分页列表漏最后一条。
- **ai**：SSE 分包边界变化 + 语义文本替换；中文 UTF-8 chunk 边界截断；TTFT +60ms；丢失 `[DONE]`。
- **collab**：广播缺失 `seq`；异常 Close 1011；二进制快照截断。

正式验证结果（详见 [testbed/verification_report.md](testbed/verification_report.md)）：

- 12/12 埋雷自动检出；动态噪声自比对 10 轮 0 误报（`noise-self` 同实例 + orders/ai/collab 同版本全量自比对）。
- pytest：orders 15 passed、ai 4 passed、collab 1 passed；OpenAPI 3.1 内置校验通过；k6 `node --check` 通过。
- 回放：动态创建/查询/取消/支付生命周期、未知 ID 冷启动合成、`--strict` 404；loadgen 32 并发 5s 实测 **75,362.9 RPS**、0 errors、P99 **1.315ms**。
- 混沌：seed=777 的 40 次 SSE 请求触发 `status_inject` / `utf8_split` / `tcp_cut` / `long_tail` / `sse_jitter` / `chunk_split`；同 Seed 5 次逐字节确定性由 Go 测试验证；热更新成功。
- Web Studio：0 控制台错误、0 页面异常、0 外部 origin 请求；噪声 ignore→strong→auto 三态回滚正常；21 张截图来自正式证据。
- Fuzz：5 个目标各 250,000 次，累计 **1,250,000** 次，0 崩溃；全量 `go test -race ./...` 全绿。

## 8. 性能

两轮性能优化（完整数据与 pprof 见 [PROGRESS.md](PROGRESS.md) 与 `testbed/evidence/perf/`）：

| 基准（16 核，`-benchmem`） | 基线 | 第 1 轮 | 第 2 轮 | 总提升 |
| :--- | ---: | ---: | ---: | ---: |
| `BenchmarkReplayServerJSON` | 17,306 ns/op · 8,595 B/op · 136 allocs/op | 771.7 ns/op · 764 B/op · 9 allocs/op | **527.5 ns/op · 541 B/op · 3 allocs/op** | 32.8× 更快，allocs −97.8% |
| `BenchmarkReplayServerSSE` | 15,357 ns/op · 6,447 B/op · 56 allocs/op | 1,015 ns/op · 937 B/op · 12 allocs/op | **565.3 ns/op · 730 B/op · 5 allocs/op** | 27.2× 更快，allocs −91.1% |
| `BenchmarkEngineGetRecorded` | 11,845 ns/op · 7,987 B/op · 128 allocs/op | 546.8 ns/op · 688 B/op · 7 allocs/op | **356.2 ns/op · 496 B/op · 3 allocs/op** | 33.3× 更快，allocs −97.7% |

正式 `orders.wt` 回放负载（32 并发，5s，warmup 500ms）：376,831 请求，0 errors，**75,362.9 RPS**，P50 0.526ms，P95 1.040ms，P99 1.315ms，Max 7.397ms。优化前未运行 loadgen（不伪造优化前 RPS/P99），基线与优化后均保留真实 `go test -bench` 数据及 pprof CPU/Heap 档案。

## 9. 安全与说明

- 录制脱敏默认开启 `hmac`，盐文件只保存在用户指定路径（验证脚本使用 OS 临时目录）；仓库不包含 salt、密钥或凭据。
- 录制/回放/Studio 管理端点仅面向本地开发；`/__wiretwin/chaos` 与 `/__wiretwin/trace/reset` 强制 loopback 校验。
- Studio 静态资源全部内嵌，无外部 CDN 请求；自动化验证确认浏览器请求仅访问本地 Studio origin。
- 大型 100MB 载荷通过流式 CAS 落盘，实测堆增长 12.32MB（门禁 <50MB）；代理额外延迟 P99 实测 0.000ms（门禁 <5ms）。
- 平台：纯 Go 后端与 SQLite 实现支持 Windows/macOS/Linux；本次交付与全部实测在 Windows x64 完成。
