FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY services/message-service ./services/message-service
COPY common ./common

RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 GOOS=linux go build -o message-service ./services/message-service/cmd/main.go

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/message-service .

EXPOSE 50052

USER nobody

CMD ["./message-service"]
