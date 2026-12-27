FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY services/email-service ./services/email-service
COPY common ./common

RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 GOOS=linux go build -o email-service ./services/email-service/cmd/main.go

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/email-service .

EXPOSE 50055

USER nobody

CMD ["./email-service"]
