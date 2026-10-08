# syntax=docker/dockerfile:1
# Build context = repository root (docker-compose.yml: `context: .`, `dockerfile: backend/Dockerfile`):
#   docker build -f backend/Dockerfile .
# Stages: admin SPA (Node) → API + seed (Go) → minimal runtime image serving the SPA at /admin.

# ---- 1. Admin SPA (admin/ → /src/admin/dist) ----
FROM node:22-alpine AS admin
WORKDIR /src/admin
COPY admin/package.json admin/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY admin/ ./
RUN npm run build

# ---- 2. Go binaries (server + seed) ----
FROM golang:1.24-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
ARG VERSION=docker
RUN go build -ldflags "-s -w -X sevinde/internal/server.Version=${VERSION}" -o /out/server ./cmd/server \
 && go build -ldflags "-s -w" -o /out/seed ./cmd/seed

# ---- 3. Runtime ----
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 sevinde
WORKDIR /app
COPY --from=build /out/server /out/seed /app/
COPY --from=admin /src/admin/dist /app/admin
# /app/data: default SQLite + uploads; /data/uploads: UPLOAD_DIR used by docker-compose (named volume
# inherits this ownership on first mount, so the non-root user can write uploads and seed images).
RUN mkdir -p /app/data/uploads /data/uploads && chown -R sevinde /app/data /data
USER sevinde
ENV PORT=8080 DB_DRIVER=sqlite DB_DSN=/app/data/sevinde.db UPLOAD_DIR=/app/data/uploads \
    ADMIN_DIR=/app/admin SEED_ON_START=false
VOLUME ["/app/data"]
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=3s --start-period=20s --retries=5 \
  CMD wget -qO- "http://127.0.0.1:${PORT}/healthz" >/dev/null || exit 1
CMD ["/app/server"]
