FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY services/user-service ./services/user-service
COPY common ./common
COPY .env .env

RUN CGO_ENABLED=0 GOOS=linux go build -o user-service ./services/user-service/cmd/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/user-service .

EXPOSE 50052

CMD ["./user-service"]