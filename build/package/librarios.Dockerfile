# Build Stage
FROM golang:1.24-alpine3.21 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags "-s -w" -o /app/librarios ./cmd/librarios

# Run Stage
FROM alpine:3.21.3

RUN addgroup -S librarios && adduser -S librarios -G librarios
USER librarios

WORKDIR /app

COPY --from=builder /app/librarios .
COPY --from=builder /app/configs/librarios/config.dist.json ./config.json

EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --retries=3 --start-period=10s \
  CMD curl -f http://localhost:8080/health || exit 1

CMD ["./librarios"]
