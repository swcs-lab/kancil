#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT_DIR"

echo "==> [1/4] Checking i18n keys, anti-slop rules, linting & building frontend (web/dist)..."
python3 .agents/scripts/check_i18n.py
python3 .agents/scripts/check_slop.py
(cd web && npm run lint && npm run build)

echo "==> [2/4] Running golangci-lint..."
if command -v golangci-lint >/dev/null 2>&1; then
  golangci-lint run
else
  echo "⚠️  golangci-lint not found, skipping lint."
fi

echo "==> [3/4] Running Go tests..."
CGO_ENABLED=1 go test -tags ORT ./...

echo "==> [4/4] Building binary (CGO_ENABLED=1 for ONNX Runtime; SQLite remains Pure-Go)..."
mkdir -p bin
CGO_ENABLED=1 go build -tags ORT -ldflags="-s -w" -o bin/kancil .

echo "✅ All checks passed! Binary ready at bin/kancil"
