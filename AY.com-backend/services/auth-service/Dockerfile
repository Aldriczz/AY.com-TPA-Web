FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY services/auth-service ./services/auth-service
COPY common ./common

RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 GOOS=linux go build -o auth-service ./services/auth-service/cmd/main.go

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/auth-service .

EXPOSE 50051

USER nobody

CMD ["./auth-service"]
