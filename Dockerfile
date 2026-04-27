FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/subscription-service ./cmd/main

FROM alpine:3.20

RUN adduser -D -H -u 10001 appuser

WORKDIR /app

COPY --from=builder /out/subscription-service /app/subscription-service

EXPOSE 8080

USER appuser

ENTRYPOINT ["/app/subscription-service"]