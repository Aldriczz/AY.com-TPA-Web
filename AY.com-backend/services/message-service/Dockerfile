FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY services/message-service ./services/message-service
COPY common ./common
COPY .env .env

RUN CGO_ENABLED=0 GOOS=linux go build -o message-service ./services/message-service/cmd/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/message-service .

EXPOSE 50052

CMD ["./message-service"]