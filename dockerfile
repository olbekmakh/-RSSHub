# Используем официальный образ Go
FROM golang:1.23-alpine AS builder

# Устанавливаем рабочую директорию внутри контейнера
WORKDIR /app

# Копируем go.mod и go.sum, чтобы заранее скачать зависимости
COPY go.mod go.sum ./

# Загружаем зависимости
RUN go mod download

# Копируем весь проект
COPY . .

# Собираем бинарник
RUN go build -o rsshub .

# Используем лёгкий образ для запуска
FROM alpine:latest

# Рабочая директория
WORKDIR /app

# Копируем бинарник из предыдущего этапа
COPY --from=builder /app/rsshub .

# Копируем бинарник и нужные файлы
COPY --from=builder /app/rsshub .
COPY internal/adapter/storage/migrations ./internal/adapter/storage/migrations

# Устанавливаем команду по умолчанию
CMD ["./rsshub"]
