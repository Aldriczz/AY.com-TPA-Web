FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY services/notification-service ./services/notification-service
COPY common ./common

RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 GOOS=linux go build -o notification-service ./services/notification-service/cmd/main.go

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/notification-service .

EXPOSE 50055

USER nobody

CMD ["./notification-service"]
