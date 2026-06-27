# =============================================================================
# Estágio 1: Build
# Usa a imagem oficial do Go para compilar o binário.
# =============================================================================
FROM golang:1.22-alpine AS builder

# Diretório de trabalho dentro do container de build
WORKDIR /app

# Copia os arquivos de dependência primeiro (aproveita cache de camadas)
COPY go.mod go.sum ./
RUN go mod download

# Copia o código fonte
COPY . .

# Compila o binário estático (sem dependências do sistema)
# CGO_ENABLED=0 garante um binário estático
# -o /app/server define o nome do binário de saída
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server .

# =============================================================================
# Estágio 2: Produção
# Usa uma imagem mínima (scratch) para o container final.
# Resultado: imagem de ~10MB em vez de ~300MB
# =============================================================================
FROM alpine:3.20

# Certificados SSL para conexões HTTPS
RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copia apenas o binário compilado do estágio anterior
COPY --from=builder /app/server .

# Porta que o servidor usa
EXPOSE 8080

# Comando para iniciar o servidor
CMD ["./server"]
