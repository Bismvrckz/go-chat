# ── Build Stage ──
FROM golang:latest AS builder
WORKDIR /app
COPY go.mod ./
COPY tcp_server.go ./
RUN CGO_ENABLED=0 go build -o tcp_server tcp_server.go

# ── Run Stage ──
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/tcp_server .
EXPOSE 9090
CMD ["./tcp_server"]
