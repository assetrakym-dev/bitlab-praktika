# ── Этап 1: сборка ──────────────────────────────────────────────────────────
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Копируем зависимости отдельно — кешируем слой
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код и собираем статический бинарник
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# ── Этап 2: минимальный образ ────────────────────────────────────────────────
FROM alpine:3.21

WORKDIR /app

# ca-certificates нужны для HTTPS-запросов (если понадобится)
RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app/server .

EXPOSE 8080

CMD ["./server"]
