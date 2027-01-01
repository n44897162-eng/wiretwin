# WireTwin

**有状态流量因果孪生与流式差分回归引擎**

[![CI](https://github.com/n44897162-eng/wiretwin/actions/workflows/ci.yml/badge.svg)](https://github.com/n44897162-eng/wiretwin/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/n44897162-eng/wiretwin)](https://github.com/n44897162-eng/wiretwin/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8.svg)](go.mod)

[English](README.md) | 简体中文

单文件零运行时依赖二进制（Go 后端 + `go:embed` 内嵌离线 Web Studio），覆盖 HTTP/1.1、HTTP/2（h2c 与 TLS ALPN h2）、gRPC 与 gRPC-Web（`.proto` / Server Reflection / binary & base64 text / 双向流）、SSE、WebSocket（心跳折叠）、GraphQL 与 HTTPS MITM 录制、LLM/MCP 语义解析（含费用估算与 Prompt 漂移）、内置 stdio MCP Server（`wiretwin mcp`）、因果 FSM 推导、动态噪声屏蔽、确定性流式混沌、有状态回放、Live Shadow Diff（CLI 与 Studio 工作台，含背压/卡死隔离）、会话 slice/sanitize/merge、SQLite 趋势基线与 PR Comment / Webhook 告警、OpenAPI 3.1 / pytest / k6 / Postman v2.1 / 噪声规则 YAML 资产合成。

- 端到端验证报告：[testbed/verification_report.md](testbed/verification_report.md)
- 长程进度与门禁证据：[PROGRESS.md](PROGRESS.md)
- 变更日志：[CHANGELOG.md](CHANGELOG.md)

## 30 秒快速体验

一条命令启动内置 v1/v2 演练靶机，自动完成 **录制 → 因果与噪声推导 → 语义差分 → 启动离线 Web Studio**：

```bash
wiretwin demo --open
# 仅跑 CLI 演练摘要（不启动 Web Studio）：
wiretwin demo --no-ui
```

## 安装与构建

### 方式一：下载预编译二进制

前往 [GitHub Releases](https://github.com/n44897162-eng/wiretwin/releases) 下载对应平台单文件二进制（Linux amd64/arm64、macOS amd64/arm64、Windows amd64），并通过 `SHA256SUMS` 校验。

### 方式二：Go Install

```bash
go install github.com/n44897162-eng/wiretwin/cmd/wiretwin@latest
```

### 方式三：Docker 多架构镜像（GHCR，scratch < 25MB）

```bash
docker pull ghcr.io/n44897162-eng/wiretwin:latest
docker run --rm ghcr.io/n44897162-eng/wiretwin:latest version
```

### 方式四：源码构建

环境要求：Go 1.26+、Node.js 20+。

```bash
git clone https://github.com/n44897162-eng/wiretwin.git
cd wiretwin
./scripts/build.sh          # Linux / macOS / Git Bash
# 或 Windows PowerShell:
./scripts/build.ps1
```

### Shell 自动补全

```bash
source <(wiretwin completion bash)                             # Bash
source <(wiretwin completion zsh)                              # Zsh
wiretwin completion powershell | Out-String | Invoke-Expression # PowerShell
wiretwin completion fish | source                              # Fish
```

## 核心能力一览

| 能力 | 说明 |
| :--- | :--- |
| **全协议录制与导入** | 反向代理 / 正向 MITM CA；HTTP/1.1、h2c、TLS ALPN h2、gRPC 与 gRPC-Web（binary & base64 text + 内联 Trailer 帧）、SSE、WebSocket（心跳标记）、GraphQL AST 拆分；gzip/deflate/br/zstd 透明解压；SQLite WAL + Zstd CAS 流式落盘；HAR 1.2 与 Postman Collection v2.1 导入 |
| **智能推导与噪声屏蔽** | Prefix Trie URL 聚类、JSON/Header/Cookie/JWT/Base64 值溯源因果图、Tarjan SCC 环路守卫、通用 FSM 状态机、正则 + 香农熵动态噪声分类、`.wiretwin-rules.yaml` 规则覆写 |
| **语义与统计差分** | JSON 结构化 Diff（类型漂移/缺失/新增/浮点容差/主键数组对齐）、gRPC / gRPC-Web 逐帧比较、SSE 语义重组与 TTFT、WebSocket 关闭码/二进制/载荷比较、Mann-Whitney U 延迟显著性检验、JUnit/SARIF/JSON/Markdown/PR Comment、JSON/Slack Webhook 回归告警（内置 SSRF 防护） |
| **LLM / MCP 与 Agent 集成** | OpenAI Chat/Responses、Anthropic Messages、Gemini 语义解析（思考链/正文/Tool Calls/Usage/TTFT/TPOT）；内置与自定义模型 USD 费用估算（`COST_INFLATION`）、`TOOL_CALL_SCHEMA_DRIFT`、`FINISH_REASON_CHANGE`、`TOKEN_INFLATION`、`PROMPT_DRIFT`；MCP 虚拟端点与生命周期边；内置 stdio MCP Server（`wiretwin mcp`）供 Claude Code / Cursor / Antigravity 直接查询与生成复现包 |
| **Live Shadow Diff** | `wiretwin shadow` 异步镜像代理与 Web Studio 实时影子工作台：主流量同步转发 primary、后台异步镜像 candidate、动态噪声屏蔽、`--max-inflight`/`--max-queue`/`--drop-policy` 背压丢弃与卡死隔离、Markdown/JSON 报告导出 |
| **有状态回放与混沌** | 内存 FSM 数字孪生（80,000+ RPS、P99 ~1.5ms）、动态创建 ID 贯穿生命周期、冷启动合成或 `--strict` 404、`.wiretwin-mocks.yaml` 热更新、SplitMix64 固定 Seed 确定性混沌（UTF-8 多字节强拆/SSE 抖动/长尾/TCP 断流/限速/429-5xx/时钟偏移） |
| **会话变换与趋势基线** | `slice`（支持因果闭包）、`sanitize`（regex/JSONPath + 内置 JWT/API key/邮箱/手机号/银行卡泄露审计）、`merge`、SQLite 趋势基线（`baseline record/check/list`）、`wiretwin.yaml` 项目配置自动发现 |
| **资产合成** | OpenAPI 3.1（含结构校验）、可执行 pytest 契约脚本、k6 负载脚本、Postman Collection v2.1、`.wiretwin-rules.yaml` |
| **内嵌离线 Web Studio** | 8 大视图（总览、端点、因果图谱、瀑布流与流播放器、语义差分、实时影子差分、混沌与遥测、会话/录制/Mock）、暗/浅主题、中/英完整双语、Copy-as-Code、编辑重放 Side-by-Side、多选最小复现包导出、`Ctrl/⌘+K` 命令面板 |

## 常用工作流

### 1. 录制 → 分析 → 语义差分 → 导出 → Studio

```bash
# 反向代理录制（默认启用 hmac 脱敏）
wiretwin record --upstream http://127.0.0.1:18101 --listen 127.0.0.1:18102 --out orders.wt

# 推导端点、因果图、FSM 与动态噪声
wiretwin analyze orders.wt

# 基线 vs 候选语义差分（退出码 0=无回归，1=检测到回归，2=错误）
wiretwin diff orders.wt \
  --target-a http://127.0.0.1:18111 \
  --target-b http://127.0.0.1:18112 \
  --rounds 10 --report orders-diff.md \
  --notify-webhook https://hooks.slack.com/services/...

# 导出契约与测试资产
wiretwin export orders.wt --format openapi --out ./exports
wiretwin export orders.wt --format pytest  --out ./exports
wiretwin export orders.wt --format k6      --out ./exports
wiretwin export orders.wt --format postman --out ./exports
wiretwin export orders.wt --format rules   --out ./exports

# 启动离线 Web Studio
wiretwin ui orders.wt --listen 127.0.0.1:18090 --open
```

### 2. 项目配置（`wiretwin.yaml`）

在项目根目录放置 `wiretwin.yaml`（或 `.wiretwin.yaml`），即可为各子命令提供默认配置（CLI 显式参数始终优先）：

```yaml
session: testbed/evidence/orders.wt
session_dirs:
  - testbed/evidence
rules: .wiretwin-rules.yaml
proto_dirs:
  - api/proto
target_a: http://127.0.0.1:18101
target_b: http://127.0.0.1:18102
rounds: 5
latency_threshold_ms: 20
token_threshold_pct: 20
cost_threshold_pct: 20
trend_db: history.wtdb
llm_pricing:
  my-custom-model:
    input_per_1m: 1.50
    output_per_1m: 6.00
```

### 3. 接入 AI Coding Agent（内置 MCP Server）

```json
{
  "mcpServers": {
    "wiretwin": {
      "command": "wiretwin",
      "args": [
        "mcp",
        "--session", "/path/to/session.wt",
        "--session-dir", "/path/to/sessions",
        "--trend-db", "/path/to/history.wtdb"
      ]
    }
  }
}
```

提供工具：`inspect_session`、`list_endpoints`、`get_exchange`、`analyze_session`、`run_diff`、`export_repro`、`query_trends`（所有会话与导出路径均受 `--session-dir` 白名单严格约束）。

## Web Studio 截图预览

| 会话总览 | 因果图谱 | 语义差分 |
| :---: | :---: | :---: |
| ![会话总览](docs/screenshots/01-overview.png) | ![因果图谱](docs/screenshots/03-graph.png) | ![语义差分](docs/screenshots/05-diff-findings.png) |
| **SSE 语义播放器** | **LLM 语义分轨** | **gRPC 双向流** |
| ![SSE 播放器](docs/screenshots/13-ai-sse-player.png) | ![LLM 语义](docs/screenshots/25-llm-panel.png) | ![gRPC 双向流](docs/screenshots/24-grpc-bidi.png) |
| **混沌与遥测** | **会话/录制/Mock 工作台** | **编辑重放 Side-by-Side** |
| ![混沌与遥测](docs/screenshots/06-chaos.png) | ![会话工作台](docs/screenshots/18-sessions.png) | ![编辑重放](docs/screenshots/22-inspector-replay.png) |

完整 30 张验证截图位于 [docs/screenshots/](docs/screenshots/)。

## 性能与安全

- **回放性能**：32 并发 5s 实测 **80,000+ RPS**、0 errors、P99 ~1.5ms；`BenchmarkReplayServerJSON` 较基线提升 32.8×（3 allocs/op）。
- **安全门禁**：默认 `hmac` 带盐脱敏；非 loopback 监听默认拒绝（需 `--auth-token` 或 `--allow-insecure-remote`）；Studio 内录制与影子代理强制 loopback；MCP 与会话打开强制目录白名单；Webhook 告警默认拦截云元数据与私网地址（支持 `--allow-private-webhook` 显式放行）。详见 [SECURITY.md](SECURITY.md)。

## 开源协议

基于 [MIT License](LICENSE) 开源。欢迎通过 [CONTRIBUTING.md](CONTRIBUTING.md) 参与贡献。
