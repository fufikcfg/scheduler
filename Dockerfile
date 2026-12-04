# syntax=docker/dockerfile:1

# --- Сборка (binary-режим; миграции и seed встроены в бинарник) ---
FROM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG VERSION=snapshot
RUN CGO_ENABLED=0 go build -trimpath \
      -ldflags "-s -w -X github.com/fufikcfg/scheduler/internal/transport/cli.Version=${VERSION}" \
      -o /out/scheduler ./cmd/schedulerapp

# --- Минимальный рантайм ---
FROM alpine:3.20
RUN apk add --no-cache ca-certificates \
    && addgroup -S scheduler && adduser -S -G scheduler scheduler

WORKDIR /app
COPY --from=build /out/scheduler /app/scheduler

USER scheduler
VOLUME ["/app/logs"]
EXPOSE 8080

# Конфигурация — только через переменные окружения (см. docs/CONFIGURATION.md);
# settings.xml/.env в образ не входят.
# Миграции: `docker run --rm <image> migrate up` либо entrypoint в compose.yaml.
ENTRYPOINT ["/app/scheduler"]
