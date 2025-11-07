FROM golang:1.23-alpine AS builder

WORKDIR /build

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Собираем main.go из корня
RUN go build -o rsshub .

FROM alpine:latest

WORKDIR /app

RUN apk --no-cache add ca-certificates

# Копируем бинарник
COPY --from=builder /build/rsshub .

# Копируем миграции из корня
COPY migrations ./migrations

RUN chmod +x /app/rsshub

ENV PATH="/app:${PATH}"

CMD ["sh"]