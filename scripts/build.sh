#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if [ "${SKIP_WEB:-0}" != "1" ]; then
  (cd web && npm ci && npm run build)
fi

EXT=""
case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*) EXT=".exe" ;;
esac

VER="${VERSION:-1.0.0}"
COMMIT="${COMMIT:-$(git rev-parse --short HEAD 2>/dev/null || echo none)}"
BUILD_DATE="${BUILD_DATE:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}"
LDFLAGS="-s -w -X main.version=${VER} -X main.commit=${COMMIT} -X main.buildDate=${BUILD_DATE}"

mkdir -p bin
CGO_ENABLED=0 go build -trimpath -ldflags="${LDFLAGS}" -o "bin/wiretwin${EXT}" ./cmd/wiretwin
CGO_ENABLED=0 go build -trimpath -o "bin/testbed${EXT}" ./testbed/cmd/testbed
CGO_ENABLED=0 go build -trimpath -o "bin/loadgen${EXT}" ./testbed/loadgen
echo "built bin/wiretwin${EXT}, bin/testbed${EXT}, bin/loadgen${EXT}"
