FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY services/notification-service ./services/notification-service
COPY common ./common
COPY .env .env

RUN CGO_ENABLED=0 GOOS=linux go build -o notification-service ./services/notification-service/cmd/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/notification-service .

EXPOSE 50055

CMD ["./notification-service"]