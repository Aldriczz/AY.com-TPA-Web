FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY services/community-service ./services/community-service
COPY common ./common
COPY .env .env

RUN CGO_ENABLED=0 GOOS=linux go build -o community-service ./services/community-service/cmd/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/community-service .

EXPOSE 50052

CMD ["./community-service"]