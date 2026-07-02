# ── Build Stage ──
FROM golang:latest AS builder
WORKDIR /app
COPY go.mod ./
COPY udp_server.go ./
RUN CGO_ENABLED=0 go build -o udp_server udp_server.go

# ── Run Stage ──
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/udp_server .
EXPOSE 8080/udp
CMD ["./udp_server"]
