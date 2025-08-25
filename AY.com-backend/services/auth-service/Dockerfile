FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
COPY .env .env

COPY services/auth-service ./services/auth-service
COPY common ./common
COPY .env .env

RUN CGO_ENABLED=0 GOOS=linux go build -o auth-service ./services/auth-service/cmd/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/auth-service .

EXPOSE 50051

CMD ["./auth-service"]