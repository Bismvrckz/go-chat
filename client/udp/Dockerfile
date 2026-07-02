# ── Build Stage ──
FROM golang:latest AS builder
WORKDIR /app
COPY go.mod ./
COPY udp_client.go ./
RUN CGO_ENABLED=0 go build -o udp_client udp_client.go

# ── Run Stage ──
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/udp_client .
CMD ["./udp_client"]
