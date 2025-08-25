FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY services/supabase-service ./services/supabase-service
COPY common ./common
COPY .env .env

RUN CGO_ENABLED=0 GOOS=linux go build -o supabase-service ./services/supabase-service/cmd/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/supabase-service .

EXPOSE 50052

CMD ["./supabase-service"]