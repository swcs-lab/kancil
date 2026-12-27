# Stage 1: Build Frontend
FROM --platform=$BUILDPLATFORM node:22-alpine AS fe-builder
WORKDIR /app/web
COPY web/package*.json ./
RUN npm ci --legacy-peer-deps
COPY web/ ./
RUN npm run build-only

# Stage 2: Build Go Binary (CGO_ENABLED=1 for hugot ONNX Runtime; SQLite remains Pure-Go)
FROM golang:1.27-bookworm AS be-builder
ARG VERSION=dev
ARG ORT_VERSION=1.20.1
WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends curl ca-certificates tar \
    && ARCH=$(dpkg --print-architecture) \
    && ORT_ARCH=$( [ "$ARCH" = "arm64" ] && echo "aarch64" || echo "x64" ) \
    && curl -fsSL "https://github.com/microsoft/onnxruntime/releases/download/v${ORT_VERSION}/onnxruntime-linux-${ORT_ARCH}-${ORT_VERSION}.tgz" -o /tmp/ort.tgz \
    && tar -xzf /tmp/ort.tgz -C /tmp \
    && cp /tmp/onnxruntime-linux-${ORT_ARCH}-${ORT_VERSION}/lib/libonnxruntime.so* /usr/local/lib/ \
    && ldconfig \
    && rm -rf /tmp/ort* /var/lib/apt/lists/* \
    && mkdir -p /app/storage /app/models

COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=fe-builder /app/web/dist ./web/dist
RUN CGO_ENABLED=1 go build -tags ORT -ldflags="-s -w -X main.Version=${VERSION}" -o /app/bin/kancil .

# Stage 3: Minimal Debian Runtime with libonnxruntime
FROM debian:bookworm-slim
WORKDIR /app
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*
COPY --from=be-builder /usr/local/lib/libonnxruntime.so* /usr/local/lib/
RUN ldconfig
COPY --from=be-builder /app/storage /app/storage
COPY --from=be-builder /app/models /app/models
COPY --from=be-builder /app/bin/kancil /app/bin/kancil

ENV LD_LIBRARY_PATH=/usr/local/lib
ENV EMBEDDING_MODEL_PATH=/app/models/all-MiniLM-L6-v2
EXPOSE 3000
VOLUME ["/app/storage", "/app/models"]
CMD ["/app/bin/kancil"]
