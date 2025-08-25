FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY services/thread-service ./services/thread-service
COPY common ./common
COPY .env .env

RUN CGO_ENABLED=0 GOOS=linux go build -o thread-service ./services/thread-service/cmd/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/thread-service .

EXPOSE 50052

CMD ["./thread-service"]