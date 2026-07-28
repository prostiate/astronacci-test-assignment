# syntax=docker/dockerfile:1

# ---- Build stage ----
# Pinned Go + Alpine for reproducible builds.
FROM golang:1.25.4-alpine3.21 AS build
WORKDIR /src

# Download dependencies first so this layer is cached until go.mod/go.sum change.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# Build a static, pure-Go binary (modernc.org/sqlite needs no CGO).
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server .

# ---- Runtime stage ----
FROM alpine:3.21 AS runtime

# wget (busybox) powers the container healthcheck.
RUN apk add --no-cache wget ca-certificates \
    && addgroup -S app && adduser -S -G app app

WORKDIR /app
# Data directory owned by the non-root user so SQLite can write vouchers.db.
RUN mkdir -p /app/data && chown -R app:app /app

COPY --from=build /out/server /app/server

ENV ADDR=":8080" \
    DB_PATH="/app/data/vouchers.db"

USER app
EXPOSE 8080

HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --quiet --spider http://127.0.0.1:8080/api/health || exit 1

ENTRYPOINT ["/app/server"]
