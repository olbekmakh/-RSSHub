# --- Stage 1: build ---
FROM golang:1.23-alpine AS builder
WORKDIR /build

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o rsshub main.go

# --- Stage 2: runtime ---
FROM alpine:latest
WORKDIR /rsshub

RUN apk --no-cache add ca-certificates

COPY --from=builder /build/rsshub .
COPY --from=builder /build/migrations ./migrations  

RUN chmod +x rsshub

CMD ["./rsshub", "fetch"]
