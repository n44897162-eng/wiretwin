# Contributing to WireTwin

Thanks for your interest in contributing to WireTwin!

## Prerequisites

- **Go** 1.27+ (1.27.5 recommended; see `go.mod`)
- **Node.js** 20+ (22 recommended for Web Studio builds)
- **Python** 3.9+ with `pytest` (optional, for running exported pytest contract suites)
- **C compiler** (`gcc` / MinGW-w64 on Windows) only if running `go test -race`

## Development Setup

```bash
git clone https://github.com/n44897162-eng/wiretwin.git
cd wiretwin

# Build Web Studio (outputs to internal/server/dist) and Go binaries
./scripts/build.sh        # Linux / macOS / Git Bash
# or Windows PowerShell:
./scripts/build.ps1
```

For frontend hot-reload during development:

```bash
# Terminal 1: run WireTwin Studio backend
./bin/wiretwin ui testbed/evidence/orders.wt --listen 127.0.0.1:8090

# Terminal 2: run Vite dev server (proxies /api and /ws to 127.0.0.1:8090)
cd web && npm ci && npm run dev
```

## Testing & Verification

Before opening a pull request, please verify:

```bash
# Go vet and full test suite
go vet ./...
go test ./... -count=1

# Race detector (Linux/macOS or Windows with gcc in PATH)
CGO_ENABLED=1 go test -race ./... -count=1

# Web Studio typecheck + production bundle
cd web && npm run build && cd ..
```

Optional deep verification:

```bash
# Fuzz smoke tests
go test ./internal/proxy -run=^$ -fuzz=FuzzParseSSE -fuzztime=10000x
go test ./internal/diff  -run=^$ -fuzz=FuzzCompareJSONValues -fuzztime=10000x

# Full adversarial testbed + Playwright UI verification (requires Chrome/Edge + pytest)
node testbed/verify.mjs
```

## Coding Conventions

- Keep the binary **zero-runtime-dependency** (`CGO_ENABLED=0` buildable) and keep Web Studio **100% offline** (no external CDN scripts, fonts, or styles).
- Every user-visible string in `web/src/` must use `t("...")` with a corresponding English entry in `web/src/i18n.en.ts`.
- Follow the security invariants in [SECURITY.md](SECURITY.md): loopback-first defaults, strict directory allowlists, bounded request/upload sizes, and SSRF protection on outbound URLs.
- Add unit tests (and `-race` coverage for concurrent state) for every new feature or bug fix.
