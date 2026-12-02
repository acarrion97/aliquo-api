# syntax=docker/dockerfile:1

# ---------- build stage ----------
FROM golang:1.27-alpine AS builder

WORKDIR /src

# Download dependencies first so this layer is cached when go.mod changes.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .

ARG VERSION=dev
ARG COMMIT=none
ARG BUILT_AT=unknown

RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w \
      -X github.com/acarrion97/aliquo-api/internal/version.Version=${VERSION} \
      -X github.com/acarrion97/aliquo-api/internal/version.Commit=${COMMIT} \
      -X github.com/acarrion97/aliquo-api/internal/version.BuiltAt=${BUILT_AT}" \
    -o /out/api ./cmd/api

# ---------- runtime stage: PostgreSQL + API in the same container ----------
FROM postgres:17-alpine

ENV POSTGRES_DB=aliquo \
    POSTGRES_USER=aliquo \
    APP_ENV=production \
    HTTP_PORT=8080

COPY --from=builder /out/api /app/api
COPY supabase/init/001-plataforma-base.sql /docker-entrypoint-initdb.d/001-plataforma-base.sql
COPY container-entrypoint.sh /usr/local/bin/container-entrypoint.sh
RUN chmod +x /usr/local/bin/container-entrypoint.sh

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD wget -qO- "http://127.0.0.1:${HTTP_PORT}/healthz" >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/usr/local/bin/container-entrypoint.sh"]
