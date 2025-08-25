FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY services/email-service ./services/email-service
COPY common ./common
COPY .env .env

RUN CGO_ENABLED=0 GOOS=linux go build -o email-service ./services/email-service/cmd/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/email-service .

EXPOSE 50055

CMD ["./email-service"]