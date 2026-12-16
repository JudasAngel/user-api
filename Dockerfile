# Etapa 1: compilar el binario
FROM golang:1.25-alpine AS builder
WORKDIR /app

# Copiamos primero go.mod y go.sum para aprovechar la caché de Docker
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/server

# Etapa 2: imagen final mínima
FROM alpine:3.20
RUN adduser -D -u 10001 appuser
WORKDIR /app

COPY --from=builder /app/server .

# No ejecutamos la aplicación como root
USER appuser
EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --retries=3 \
  CMD wget -qO- http://localhost:8080/health || exit 1

CMD ["./server"]