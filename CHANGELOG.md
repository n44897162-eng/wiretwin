# Changelog

All notable changes to WireTwin are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2027-01-01

### Added

- **Full-Protocol Recording & Storage**: Pure-Go SQLite WAL + Zstd CAS streaming recorder covering HTTP/1.1, HTTP/2 (h2c & TLS ALPN h2), gRPC & gRPC-Web (binary + base64 text + inline trailer frames), SSE, WebSocket (with heartbeat tagging), GraphQL AST splitting, transparent gzip/deflate/br/zstd decoding, MITM root CA, HAR 1.2 import, and Postman Collection v2.1 import (`--import-postman` / Studio upload).
- **Causal Graph, FSM & Noise Inference**: Prefix Trie URL clustering, JSON/Header/Cookie/JWT/Base64 value provenance, Tarjan SCC cycle guards, generic state-rule inference, multi-sample Shannon entropy + regex dynamic noise classifier, and `.wiretwin-rules.yaml` overrides.
- **Semantic & Statistical Diff Engine**: Structural JSON diff, gRPC/gRPC-Web frame-level diff, SSE semantic recombine + TTFT, WebSocket diff, Mann-Whitney U tail-latency testing, JUnit/SARIF/JSON/Markdown/GitHub PR Comment outputs, and SSRF-guarded JSON/Slack Webhook regression alerts (`--notify-webhook`).
- **LLM & MCP Intelligence**: OpenAI Chat/Responses, Anthropic Messages, and Gemini semantic parsers (thinking, content, tool calls, usage, TTFT/TPOT); built-in & custom USD cost estimation (`COST_INFLATION`), `TOOL_CALL_SCHEMA_DRIFT`, `FINISH_REASON_CHANGE`, `TOKEN_INFLATION`, and `PROMPT_DRIFT`; MCP virtual endpoints and lifecycle edges; built-in stdio MCP Server (`wiretwin mcp`) with 7 agent tools and directory allowlist enforcement.
- **Live Shadow Diff (CLI + Web Studio)**: Asynchronous mirroring proxy (`wiretwin shadow`) and in-process loopback Studio workbench (`/api/shadow/*`, Live Shadow Diff view) with dynamic noise masking, backpressure queue/inflight limits, candidate stall isolation, and Markdown/JSON report export.
- **Stateful Replay & Deterministic Chaos**: 80k+ RPS in-memory FSM digital twin, dynamic CRUD lifecycle, cold-start synthesis & `--strict` 404, hot-reloadable `.wiretwin-mocks.yaml`, SplitMix64 seeded chaos injection, and real-time WebSocket telemetry.
- **Session Ops & Trend Baselines**: `slice` (with causal closure), `sanitize` (regex/JSONPath + built-in PII/secret leak audit), `merge`, and SQLite trend baselines (`baseline record/check/list`).
- **Developer Experience**: `wiretwin demo` one-command interactive walkthrough, `wiretwin completion` (`bash`/`zsh`/`powershell`/`fish`), and `wiretwin.yaml` / `.wiretwin.yaml` auto-discovered project config.
- **Contract & Test Asset Exporters**: OpenAPI 3.1 (with validator), pytest contract suites, k6 load scripts, Postman Collection v2.1, and `.wiretwin-rules.yaml`.
- **Embedded Offline Web Studio**: Zero-CDN React + TypeScript UI embedded via `go:embed` with 8 views, dark/light theme, full English/Chinese bilingual interface, Copy-as-Code, Edit-and-Replay Side-by-Side, minimal repro ZIP export, and `Ctrl/⌘+K` command palette.
- **CI, Cross-Platform Release & Multi-Arch Container**: GitHub Actions CI (`ubuntu`/`windows`/`macos` + race + fuzz + Docker build verification), 5-platform release binaries with `SHA256SUMS`, and multi-arch `scratch` Docker images published to GHCR (`linux/amd64`, `linux/arm64`).
