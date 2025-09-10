# 1. Этап сборки
FROM golang:1.23 AS builder

WORKDIR /app

# Кэшируем зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь проект (но без лишних файлов — см. .dockerignore)
COPY . .

# Сборка бинарника
RUN CGO_ENABLED=0 GOOS=linux go build -o app ./cmd

# 2. Этап запуска
FROM alpine:3.20

WORKDIR /root/

# Копируем бинарник
COPY --from=builder /app/app .

# Копируем шаблоны (если есть)
COPY --from=builder /app/templates ./templates

# Копируем статические файлы (если есть)
COPY --from=builder /app/static ./static

# Добавляем сертификаты для HTTPS-запросов
RUN apk --no-cache add ca-certificates

# Запускаем
CMD ["./app"]