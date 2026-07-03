# ── Etapa 1: build ─────────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

# gcc no es necesario; glebarez/sqlite es pure-Go (CGO_ENABLED=0)
RUN apk add --no-cache git

WORKDIR /app

# Copiar módulos primero para aprovechar caché de capas
COPY go.mod go.sum ./
RUN go mod download

# Copiar el resto del código
COPY . .

# Compilar binario estático
RUN CGO_ENABLED=0 GOOS=linux go build -o plaza-api ./cmd/api

# ── Etapa 2: imagen final (mínima) ─────────────────────────────────────────────
FROM alpine:3.19

WORKDIR /app

# Copiar solo el binario compilado
COPY --from=builder /app/plaza-api .

# Directorio para persistir la base de datos SQLite
VOLUME ["/app/data"]

EXPOSE 8080

CMD ["./plaza-api"]
