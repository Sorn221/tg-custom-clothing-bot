# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Устанавливаем зависимости
RUN apk add --no-cache git gcc musl-dev

# Копируем go.mod и go.sum
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/bot cmd/bot/main.go

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Копируем бинарник из builder stage
COPY --from=builder /app/bot .

# Копируем конфигурационные файлы
COPY --from=builder /app/.env.example .env

# Создаем пользователя для безопасности
RUN adduser -D -g '' appuser && \
    chown -R appuser:appuser /root

USER appuser

EXPOSE 8080

ENTRYPOINT ["./bot"]