#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT_DIR"

echo "==> Building frontend (web/dist)..."
(cd web && npm run build)

echo "==> Building Pure-Go single binary (bin/kancil)..."
mkdir -p bin
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/kancil .

echo "✅ Built bin/kancil ($(du -h bin/kancil | cut -f1))"
