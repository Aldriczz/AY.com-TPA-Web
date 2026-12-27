FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY services/api-gateway ./services/api-gateway
COPY common ./common

# RUN go install github.com/swaggo/swag/cmd/swag@latest

# RUN swag init -g services/api-gateway/cmd/main.go --output services/api-gateway/docs --parseDependency --parseInternal

RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 GOOS=linux go build -o api-gateway ./services/api-gateway/cmd/main.go

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/api-gateway .
COPY --from=builder /app/services/api-gateway/docs ./docs

USER nobody

CMD ["./api-gateway"]
