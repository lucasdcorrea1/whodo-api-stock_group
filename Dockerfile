# Etapa de build: usa uma imagem oficial do Go 1.22 para compilar o binário
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copia os arquivos de mod e baixa as dependências
# COPY go.mod go.sum ./

# Copia todo o código-fonte e compila a aplicação
COPY code-crafterrs-api-common ./code-crafterrs-api-common
COPY code-crafterrs-api-stock_group/ ./
# COPY go.work .

RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o myapp ./cmd/myapp

# Etapa final: cria uma imagem leve com o binário compilado
FROM alpine:latest

# Instala certificados (útil para chamadas HTTPS)
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copia o binário da etapa de build
COPY --from=builder /app/myapp .

# Expõe a porta que sua aplicação utiliza (ex.: 8080)
EXPOSE 8090

# Comando para iniciar a aplicação
CMD ["./myapp"]
