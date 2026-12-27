FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY services/thread-service ./services/thread-service
COPY common ./common

RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 GOOS=linux go build -o thread-service ./services/thread-service/cmd/main.go

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/thread-service .

EXPOSE 50052

USER nobody

CMD ["./thread-service"]
