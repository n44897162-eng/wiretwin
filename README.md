# WireTwin

**Stateful Traffic Causal Twin & Streaming Semantic Diff Engine**

[![CI](https://github.com/n44897162-eng/wiretwin/actions/workflows/ci.yml/badge.svg)](https://github.com/n44897162-eng/wiretwin/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/n44897162-eng/wiretwin)](https://github.com/n44897162-eng/wiretwin/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8.svg)](go.mod)

English | [简体中文](README_ZH.md)

WireTwin is a **single-binary, zero-runtime-dependency** Go engine with an embedded offline React Web Studio (`go:embed`). Record real multi-step API traffic once, and turn it into:

- **Causal Graphs & Stateful Digital Twins** — automatic URL clustering, cross-request value provenance, Tarjan-guarded FSM inference, and 80k+ RPS in-memory stateful replay.
- **Zero-False-Positive Semantic Diff** — multi-round baseline vs. candidate comparison with automatic dynamic noise masking (UUIDs, timestamps, JWTs, Shannon entropy), Mann-Whitney U tail-latency testing, and CI/PR Comment / Webhook gates.
- **First-Class Streaming, gRPC & LLM/MCP Support** — HTTP/1.1, HTTP/2 (h2c & TLS ALPN h2), gRPC & gRPC-Web (`.proto` / Server Reflection / bidi streaming), SSE, WebSocket (heartbeat folding), GraphQL, OpenAI/Anthropic/Gemini semantic parsing (cost estimation, token/tool/prompt drift), and MCP lifecycle graphs.
- **Built-in AI Agent MCP Server** — run `wiretwin mcp` to let Claude Code, Cursor, Antigravity, or any MCP client inspect sessions, diagnose regressions, and slice minimal repro bundles.
- **Deterministic Chaos & Live Shadow Diff** — SplitMix64 seeded fault injection (UTF-8 boundary split, TCP cut, jitter, 429/5xx) and non-blocking live traffic shadowing with backpressure isolation—both controllable from CLI and Web Studio.
- **Executable Contract Synthesis** — export OpenAPI 3.1, pytest contract suites, k6 load tests, Postman Collection v2.1, and `.wiretwin-rules.yaml`.

---

## 30-Second Quick Start

Try the entire pipeline (built-in v1/v2 services → live record → causal & noise inference → semantic diff → embedded Web Studio) with **one command**:

```bash
wiretwin demo --open
```

Want a quick CLI-only smoke run?

```bash
wiretwin demo --no-ui
```

---

## Installation

### Prebuilt Binaries (Linux, macOS, Windows)

Download the static single binary from [GitHub Releases](https://github.com/n44897162-eng/wiretwin/releases) and verify with `SHA256SUMS`.

### Go Install

```bash
go install github.com/n44897162-eng/wiretwin/cmd/wiretwin@latest
```

### Docker (Multi-Arch `scratch` Image, < 25 MB)

```bash
docker pull ghcr.io/n44897162-eng/wiretwin:latest
docker run --rm ghcr.io/n44897162-eng/wiretwin:latest version
```

### Build from Source

Requires Go 1.27+ and Node.js 20+.

```bash
git clone https://github.com/n44897162-eng/wiretwin.git
cd wiretwin
./scripts/build.sh        # Linux / macOS / Git Bash
# or Windows PowerShell:
./scripts/build.ps1
```

### Shell Completions

```bash
# Bash
source <(wiretwin completion bash)

# Zsh
source <(wiretwin completion zsh)

# PowerShell
wiretwin completion powershell | Out-String | Invoke-Expression

# Fish
wiretwin completion fish | source
```

---

## Core Capabilities

| Capability | Highlights |
| :--- | :--- |
| **Full-Protocol Recording** | Reverse proxy or forward MITM CA; HTTP/1.1, h2c, TLS ALPN h2, gRPC & gRPC-Web (binary & base64 text + inline trailers), SSE, WebSocket (heartbeat tagging), GraphQL AST splitting; gzip/deflate/br/zstd; SQLite WAL + Zstd CAS streaming storage; HAR 1.2 & Postman Collection v2.1 import |
| **Causal & Noise Inference** | Prefix Trie URL clustering, JSON/Header/Cookie/JWT/Base64 value provenance, Tarjan SCC cycle guards, generic state-rule inference, regex + Shannon entropy dynamic noise classifier, `.wiretwin-rules.yaml` overrides |
| **Semantic & Statistical Diff** | Structural JSON diff (type drift, schema break, array key alignment, float epsilon), gRPC / gRPC-Web per-frame diff, SSE semantic recombine + TTFT, WebSocket close/binary/payload diff, Mann-Whitney U latency testing, JUnit / SARIF / JSON / Markdown / GitHub PR Comment, SSRF-guarded JSON & Slack Webhook alerts |
| **LLM & MCP Intelligence** | OpenAI Chat/Responses, Anthropic Messages, Gemini parsing (thinking, content, tool calls, TTFT/TPOT, token usage); built-in & custom USD cost estimation (`COST_INFLATION`), `TOOL_CALL_SCHEMA_DRIFT`, `FINISH_REASON_CHANGE`, `TOKEN_INFLATION`, `PROMPT_DRIFT`; MCP virtual endpoints & lifecycle edges; built-in stdio MCP Server (`wiretwin mcp`) |
| **Live Shadow Diff** | Asynchronous mirroring proxy (CLI `wiretwin shadow` + Web Studio workbench): synchronous primary forwarding, background candidate comparison, dynamic noise masking, `--max-inflight` / `--max-queue` / `--drop-policy` backpressure and candidate stall isolation, Markdown/JSON report export |
| **Stateful Replay & Chaos** | In-memory FSM digital twin (80k+ RPS, < 2 ms P99), dynamic CRUD lifecycle, cold-start fallback or `--strict` 404, hot-reloadable `.wiretwin-mocks.yaml`, SplitMix64 deterministic chaos (UTF-8 split, SSE jitter, long-tail, TCP cut, bandwidth cap, 429/5xx, clock skew) |
| **Session Ops & Trends** | `slice` (with causal closure), `sanitize` (regex/JSONPath + built-in JWT/API-key/email/phone/card leak audit), `merge`, SQLite trend baselines (`baseline record/check/list`), `wiretwin.yaml` project defaults |
| **Asset Export** | OpenAPI 3.1 (with validation), executable pytest suites, k6 load scripts, Postman Collection v2.1, `.wiretwin-rules.yaml` |
| **Offline Web Studio** | 8 views (Overview, Endpoints, Causal Graph, Waterfall & Stream Player, Semantic Diff, Live Shadow Diff, Chaos & Telemetry, Sessions/Record/Mock), dark/light theme, full English/Chinese bilingual UI, Copy-as-Code, Edit-and-Replay Side-by-Side, minimal repro ZIP export, `Ctrl/⌘+K` command palette |

---

## Common Workflows

### 1. Record → Analyze → Semantic Diff → Export

```bash
# Record traffic through reverse proxy (HMAC redaction enabled by default)
wiretwin record --upstream http://127.0.0.1:8080 --listen 127.0.0.1:18080 --out session.wt

# Infer endpoints, causal graph, FSM, and dynamic noise fields
wiretwin analyze session.wt

# Replay against baseline (v1) vs. candidate (v2) with CI exit code (0=pass, 1=regression, 2=error)
wiretwin diff session.wt \
  --target-a http://127.0.0.1:18101 \
  --target-b http://127.0.0.1:18102 \
  --rounds 10 \
  --report diff-report.md \
  --notify-webhook https://hooks.slack.com/services/...

# Export executable contract assets
wiretwin export session.wt --format openapi --out ./exports
wiretwin export session.wt --format pytest  --out ./exports
wiretwin export session.wt --format k6      --out ./exports
wiretwin export session.wt --format postman --out ./exports

# Launch the embedded offline Web Studio
wiretwin ui session.wt --listen 127.0.0.1:18090 --open
```

### 2. Project Configuration (`wiretwin.yaml`)

Place a `wiretwin.yaml` (or `.wiretwin.yaml`) in your repository root to supply default flags (explicit CLI flags always override config defaults):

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

### 3. Built-in MCP Server for AI Coding Agents

Expose WireTwin directly to Claude Code, Cursor, Antigravity, or any MCP host over stdio:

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

Exposed MCP tools: `inspect_session`, `list_endpoints`, `get_exchange`, `analyze_session`, `run_diff`, `export_repro`, and `query_trends`. All filesystem paths are strictly confined to configured `--session-dir` allowlists.

### 4. Live Shadow Diff

```bash
wiretwin shadow \
  --primary http://127.0.0.1:18101 \
  --candidate http://127.0.0.1:18102 \
  --listen 127.0.0.1:8080 \
  --max-inflight 4 --max-queue 512 --drop-policy newest \
  --report shadow-report.md --fail-on-diff
```

Or open the **Live Shadow Diff** view directly inside Web Studio to start/stop loopback shadow proxies, watch live findings and backpressure drops, and download Markdown/JSON reports.

---

## Web Studio Gallery

| Overview & Trends | Causal Graph & FSM | Semantic Diff |
| :---: | :---: | :---: |
| ![Overview](docs/screenshots/01-overview.png) | ![Causal Graph](docs/screenshots/03-graph.png) | ![Semantic Diff](docs/screenshots/05-diff-findings.png) |
| **SSE Semantic Player** | **LLM Semantic Tracks** | **gRPC Bidirectional Stream** |
| ![SSE Player](docs/screenshots/13-ai-sse-player.png) | ![LLM Panel](docs/screenshots/25-llm-panel.png) | ![gRPC Bidi](docs/screenshots/24-grpc-bidi.png) |
| **Chaos & Live Telemetry** | **Sessions / Record / Mock** | **Edit & Replay Side-by-Side** |
| ![Chaos](docs/screenshots/06-chaos.png) | ![Sessions](docs/screenshots/18-sessions.png) | ![Edit Replay](docs/screenshots/22-inspector-replay.png) |

Browse all 30 verified screenshots in [docs/screenshots/](docs/screenshots/).

---

## Performance & Verification

WireTwin is verified against 5 adversarial stateful testbed services (`orders`, `ai`, `collab`, `grpc`, `llm`) with 12 planted regressions plus full unit, `-race`, fuzz, and headless Playwright UI checks (see [testbed/verification_report.md](testbed/verification_report.md) and [CHANGELOG.md](CHANGELOG.md)):

| Benchmark (`-benchmem`) | Baseline | Optimized | Speedup |
| :--- | ---: | ---: | ---: |
| `BenchmarkReplayServerJSON` | 17,306 ns/op · 136 allocs | **527.5 ns/op · 3 allocs** | **32.8×** (−97.8% allocs) |
| `BenchmarkReplayServerSSE` | 15,357 ns/op · 56 allocs | **565.3 ns/op · 5 allocs** | **27.2×** (−91.1% allocs) |
| `BenchmarkEngineGetRecorded` | 11,845 ns/op · 128 allocs | **356.2 ns/op · 3 allocs** | **33.3×** (−97.7% allocs) |

- **Replay throughput**: 80,000+ RPS at 32 concurrency (0 errors, P99 ~1.5 ms) via `loadgen`.
- **Regression accuracy**: 12/12 planted regressions caught, 0 false positives across 10-round self-comparisons with dynamic noise.
- **Shadow stall isolation**: < 1 ms primary P99 impact even when candidate stalls for 600 ms.
- **Fuzz testing**: 1,785,000+ cumulative fuzz executions across SSE, WebSocket, URL clustering, causal extraction, and JSON diff with 0 crashes.

---

## Security

- **Default redaction**: `hmac` salted deterministic pseudonymization on recorded sessions (never stores salt in the repo).
- **Loopback-first guards**: `record`, `replay`, `shadow`, and `ui` refuse non-loopback binds unless `--auth-token` or explicit `--allow-insecure-remote` is supplied; Studio in-process recording/shadow proxies are strictly loopback-only.
- **Directory allowlists & SSRF guards**: Studio session opening and MCP Server tools enforce strict directory allowlists; Webhook alerts block link-local/cloud-metadata IPs unconditionally and block loopback/private IPs unless `--allow-private-webhook` is explicitly passed.

See [SECURITY.md](SECURITY.md) for reporting vulnerabilities and [CONTRIBUTING.md](CONTRIBUTING.md) to get involved.

## License

[MIT](LICENSE) © 2026–2027 n44897162-eng and WireTwin Contributors.
