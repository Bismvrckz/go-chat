# ── Build Stage ──
FROM golang:latest AS builder
WORKDIR /app
COPY go.mod ./
COPY tcp_client.go ./
RUN CGO_ENABLED=0 go build -o tcp_client tcp_client.go

# ── Run Stage ──
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/tcp_client .
# Folder untuk menyimpan file yang diterima
RUN mkdir -p received_files
CMD ["./tcp_client"]
