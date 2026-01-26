# Базовый образ для сборки
FROM golang:1.25.6-alpine AS base
LABEL maintainer="Dmitry_Stelmakh"

ENV WORKDIR_PROJECT=/app

WORKDIR $WORKDIR_PROJECT

RUN apk --no-cache update \
    && apk --no-cache upgrade \
    && apk add --no-cache ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# ========== DEV STAGE ==========
FROM base AS dev
WORKDIR $WORKDIR_PROJECT

# air для перезапуска приложения при изменении
RUN go install github.com/air-verse/air@latest && \
    mkdir -p tmp

EXPOSE 8081
CMD ["air", "-c", ".air.toml"]

# ========== BUILDER STAGE ==========
FROM base AS builder
WORKDIR $WORKDIR_PROJECT

# сборка бинарника с оптимизацией
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /app/bin/api \
    ./cmd/api/main.go

# ========== PRODUCTION STAGE ==========
FROM base AS production
WORKDIR $WORKDIR_PROJECT

ENV APP_PORT=8081 \
    API_PREFIX=api \
    API_VERSION=v1

RUN apk add --no-cache wget && \
    addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# копируем бинарники из builder
COPY --from=builder --chown=appuser:appgroup /app/bin/api /app/api

# и стат. файлы
COPY --chown=appuser:appgroup docs/ /app/docs/

USER appuser
EXPOSE 8081

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:${APP_PORT}/${API_PREFIX}/${API_VERSION}/liveness-probe || exit 1

CMD ["/app/api"]
