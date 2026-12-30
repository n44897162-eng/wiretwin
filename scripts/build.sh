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

mkdir -p bin
CGO_ENABLED=0 go build -trimpath -o "bin/wiretwin${EXT}" ./cmd/wiretwin
CGO_ENABLED=0 go build -trimpath -o "bin/testbed${EXT}" ./testbed/cmd/testbed
CGO_ENABLED=0 go build -trimpath -o "bin/loadgen${EXT}" ./testbed/loadgen
echo "built bin/wiretwin${EXT}, bin/testbed${EXT}, bin/loadgen${EXT}"
