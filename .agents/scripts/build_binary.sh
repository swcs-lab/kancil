#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT_DIR"

echo "==> Building frontend (web/dist)..."
(cd web && npm run build)

echo "==> Building single binary (bin/kancil, CGO_ENABLED=1 for ONNX Runtime)..."
mkdir -p bin
CGO_ENABLED=1 go build -tags ORT -ldflags="-s -w" -o bin/kancil .

echo "✅ Built bin/kancil ($(du -h bin/kancil | cut -f1))"
