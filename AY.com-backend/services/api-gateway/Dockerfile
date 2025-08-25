FROM golang:1.24-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download
COPY .env .env

COPY services/api-gateway ./services/api-gateway
COPY common ./common
COPY .env .env

# RUN go install github.com/swaggo/swag/cmd/swag@latest

# RUN swag init -g services/api-gateway/cmd/main.go --output services/api-gateway/docs --parseDependency --parseInternal

RUN CGO_ENABLED=0 GOOS=linux go build -o api-gateway ./services/api-gateway/cmd/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/api-gateway .
COPY --from=builder /app/services/api-gateway/docs ./docs
COPY --from=builder /app/.env .

CMD ["./api-gateway"]
