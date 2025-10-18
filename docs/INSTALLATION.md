# Guia de Instalação - User API

## 1. Instalar Go

### Windows

1. Baixe o instalador do Go:
   - Acesse: https://go.dev/dl/
   - Baixe o instalador para Windows (`.msi`)
   - Execute o instalador

2. Verifique a instalação:
   ```powershell
   go version
   ```

### Linux/Mac

```bash
# Linux
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

# Mac (usando Homebrew)
brew install go
```

## 2. Configurar o Projeto

### Opção 1: Usando Make (Recomendado)

```bash
# Instalar dependências
make install-deps

# Executar testes
make test

# Executar a aplicação
make run
```

### Opção 2: Comandos Manuais

```bash
# Navegar até o diretório do projeto
cd user-api

# Baixar dependências
go mod download
go mod tidy

# Executar testes
go test ./...

# Executar testes com cobertura
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Executar a aplicação
go run cmd/api/main.go

# Ou compilar e executar
go build -o bin/api cmd/api/main.go
./bin/api  # Linux/Mac
.\bin\api.exe  # Windows
```

## 3. Verificar a Instalação

Após iniciar a aplicação, teste os endpoints:

### Health Check
```bash
curl http://localhost:8080/health
```

Resposta esperada:
```json
{"status":"ok"}
```

### Criar um Usuário
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Test User","email":"test@example.com"}'
```

## 4. Executar Testes

### Todos os Testes
```bash
go test ./...
```

### Com Verbose
```bash
go test -v ./...
```

### Com Cobertura
```bash
go test -cover ./...
```

### Gerar Relatório HTML de Cobertura
```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

Abra `coverage.html` no navegador para ver a cobertura detalhada.

## 5. Estrutura de Comandos

### Desenvolvimento
```bash
go run cmd/api/main.go
```

### Build
```bash
go build -o bin/api cmd/api/main.go
```

### Build para Produção (otimizado)
```bash
go build -ldflags="-s -w" -o bin/api cmd/api/main.go
```

### Cross-compilation
```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o bin/api-linux cmd/api/main.go

# Windows
GOOS=windows GOARCH=amd64 go build -o bin/api.exe cmd/api/main.go

# Mac
GOOS=darwin GOARCH=amd64 go build -o bin/api-mac cmd/api/main.go
```

## 6. Variáveis de Ambiente

Crie um arquivo `.env` (opcional):

```env
PORT=8080
```

Uso:
```bash
# Linux/Mac
export PORT=3000
go run cmd/api/main.go

# Windows PowerShell
$env:PORT="3000"
go run cmd/api/main.go
```

## 7. Troubleshooting

### "go: command not found"
- Verifique se o Go está instalado: `go version`
- Adicione o Go ao PATH do sistema

### "cannot find package"
- Execute: `go mod download`
- Execute: `go mod tidy`

### Porta em uso
- Mude a porta: `PORT=3000 go run cmd/api/main.go`
- Ou mate o processo usando a porta 8080

### Testes falhando
- Verifique as dependências: `go mod tidy`
- Execute: `go clean -testcache`
- Execute os testes novamente

## 8. Ferramentas Adicionais (Opcional)

### golangci-lint (Linter)
```bash
# Instalar
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Usar
golangci-lint run
```

### Air (Hot Reload)
```bash
# Instalar
go install github.com/cosmtrek/air@latest

# Usar
air
```

### Delve (Debugger)
```bash
# Instalar
go install github.com/go-delve/delve/cmd/dlv@latest

# Usar
dlv debug cmd/api/main.go
```

## 9. Docker (Opcional)

Se você tiver Docker instalado:

```dockerfile
# Criar Dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o api cmd/api/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/api .
EXPOSE 8080
CMD ["./api"]
```

```bash
# Build
docker build -t user-api:latest .

# Run
docker run -p 8080:8080 user-api:latest
```

## 10. Próximos Passos

Após a instalação, consulte:
- `README.md` - Documentação geral
- `docs/ARCHITECTURE.md` - Detalhes da arquitetura
- `docs/SOLID.md` - Princípios SOLID implementados
