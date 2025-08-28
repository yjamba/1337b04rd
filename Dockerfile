# 1. Этап сборки
FROM golang:1.22 AS builder

WORKDIR /app

# Кэшируем зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь проект
COPY . .

# Сборка бинарника
RUN CGO_ENABLED=0 GOOS=linux go build -o app ./cmd

# 2. Этап запуска (минимальный образ)
FROM alpine:3.20

WORKDIR /root/

# Копируем бинарник из builder
COPY --from=builder /app/app .

# Добавляем сертификаты для HTTPS-запросов
RUN apk --no-cache add ca-certificates

# Запускаем
CMD ["./app"]