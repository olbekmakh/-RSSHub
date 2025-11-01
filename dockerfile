FROM golang:1.21-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o rsshub ./cmd/rsshub

FROM alpine:latest

WORKDIR /app

RUN apk --no-cache add ca-certificates

COPY --from=builder /app/rsshub .

RUN chmod +x /app/rsshub

ENV PATH="/app:${PATH}"

CMD ["sh"]