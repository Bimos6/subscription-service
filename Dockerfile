FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o subscription-service ./cmd/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/subscription-service .
COPY --from=builder /app/.env.example .env
COPY --from=builder /app/swagger ./swagger

EXPOSE 8080

CMD ["./subscription-service"]