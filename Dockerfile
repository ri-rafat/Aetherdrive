# syntax=docker/dockerfile:1
# AetherDrive v1.0.0 — single static binary with the React SPA embedded.
#
# Stage 1: build the frontend (Vite → dist/).
FROM node:22-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package*.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

# Stage 2: build the Go server with the frontend embedded (CGO off).
FROM golang:1.23-alpine AS backend
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=frontend /src/frontend/dist ./web/dist
ARG BUILD_TIME=unknown
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
      -ldflags "-s -w -X aetherdrive/web.BuildTime=${BUILD_TIME}" \
      -o /out/aetherdrive-server ./cmd/server

# Stage 3: minimal runtime — CA certs, timezone data, unprivileged user.
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S aetherdrive \
    && adduser -S -G aetherdrive -h /data aetherdrive
COPY --from=backend /out/aetherdrive-server /usr/local/bin/aetherdrive-server
RUN mkdir -p /data && chown -R aetherdrive:aetherdrive /data
USER aetherdrive

ENV HOST=0.0.0.0 \
    PORT=8080 \
    DATA_DIR=/data \
    DEV_MODE=false \
    STORAGE_PROFILE=auto

VOLUME ["/data"]
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/api/v1/health >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/usr/local/bin/aetherdrive-server"]
