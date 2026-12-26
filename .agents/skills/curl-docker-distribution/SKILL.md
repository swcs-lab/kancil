---
name: curl-docker-distribution
description: Guidelines for Kancil's curl | bash installer and minimal multi-stage Docker image.
---

# Skill: `curl | bash` & Docker Distribution

## 1. `install.sh` (Single-Binary Installer)
- Detect OS (`uname -s` -> `linux` / `darwin`) and Arch (`uname -m` -> `amd64` / `arm64`).
- Download `kancil-<os>-<arch>` and `checksums.txt` from GitHub Releases.
- Verify SHA256 checksum (`sha256sum` on Linux, `shasum -a 256` on macOS).
- Install binary to `/usr/local/bin/kancil` (or `~/.local/bin/kancil` if non-root).
- Create data directory (`~/.kancil/storage` or `/var/lib/kancil/storage`).

## 2. `Dockerfile` (Multi-Stage Minimal Image)
- **Stage 1 (`node:22-alpine`)**: Build `web/dist`.
- **Stage 2 (`golang:1.27-alpine`)**: `CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/bin/kancil .`.
- **Stage 3 (`scratch`)**:
  - Include `ca-certificates.crt` and `zoneinfo` (critical for outbound LLM HTTPS API calls and tool requests).
  - Copy `/app/bin/kancil`.
  - Mount `/app/storage` for SQLite persistence.
  - Expose default port `3000`.
