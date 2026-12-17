# Phase 1: Compile the binary
FROM golang:1.26-alpine AS builder
WORKDIR /app

# First we copy go.mod and go.sum to leverage Docker's cache
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/server

# Phase 2: final minimal image
FROM alpine:3.20
RUN adduser -D -u 10001 appuser
WORKDIR /app

COPY --from=builder /app/server .

# We don't run the application as root
USER appuser
EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --retries=3 \
  CMD wget -qO- http://localhost:8080/health || exit 1

CMD ["./server"]