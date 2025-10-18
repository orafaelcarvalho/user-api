# Script de Setup - User API
# Execute este script após instalar o Go

Write-Host "================================================" -ForegroundColor Cyan
Write-Host "  User API - Setup Script" -ForegroundColor Cyan
Write-Host "================================================" -ForegroundColor Cyan
Write-Host ""

# Verificar se Go está instalado
Write-Host "1. Verificando instalação do Go..." -ForegroundColor Yellow
if (Get-Command go -ErrorAction SilentlyContinue) {
    $goVersion = go version
    Write-Host "   ✓ Go encontrado: $goVersion" -ForegroundColor Green
} else {
    Write-Host "   ✗ Go não encontrado!" -ForegroundColor Red
    Write-Host "   Por favor, instale o Go de: https://go.dev/dl/" -ForegroundColor Red
    Write-Host "   Após instalar, reinicie o PowerShell e execute este script novamente." -ForegroundColor Yellow
    exit 1
}

Write-Host ""
Write-Host "2. Baixando dependências..." -ForegroundColor Yellow
go mod download
if ($LASTEXITCODE -eq 0) {
    Write-Host "   ✓ Dependências baixadas com sucesso" -ForegroundColor Green
} else {
    Write-Host "   ✗ Erro ao baixar dependências" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "3. Organizando módulos..." -ForegroundColor Yellow
go mod tidy
if ($LASTEXITCODE -eq 0) {
    Write-Host "   ✓ Módulos organizados com sucesso" -ForegroundColor Green
} else {
    Write-Host "   ✗ Erro ao organizar módulos" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "4. Executando testes..." -ForegroundColor Yellow
go test ./...
if ($LASTEXITCODE -eq 0) {
    Write-Host "   ✓ Todos os testes passaram!" -ForegroundColor Green
} else {
    Write-Host "   ✗ Alguns testes falharam" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "5. Gerando relatório de cobertura..." -ForegroundColor Yellow
go test -coverprofile=coverage.out ./... | Out-Null
if ($LASTEXITCODE -eq 0) {
    go tool cover -html=coverage.out -o coverage.html
    Write-Host "   ✓ Relatório gerado: coverage.html" -ForegroundColor Green
} else {
    Write-Host "   ✗ Erro ao gerar relatório" -ForegroundColor Red
}

Write-Host ""
Write-Host "================================================" -ForegroundColor Cyan
Write-Host "  Setup Concluído com Sucesso! " -ForegroundColor Green
Write-Host "================================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Comandos úteis:" -ForegroundColor Yellow
Write-Host "  - Executar API:     " -NoNewline; Write-Host "go run cmd/api/main.go" -ForegroundColor White
Write-Host "  - Executar testes:  " -NoNewline; Write-Host "go test ./..." -ForegroundColor White
Write-Host "  - Build:            " -NoNewline; Write-Host "go build -o bin/api.exe cmd/api/main.go" -ForegroundColor White
Write-Host "  - Ver cobertura:    " -NoNewline; Write-Host "Abrir coverage.html no navegador" -ForegroundColor White
Write-Host ""
Write-Host "Documentação disponível em:" -ForegroundColor Yellow
Write-Host "  - README.md           - Documentação geral" -ForegroundColor White
Write-Host "  - docs/ARCHITECTURE.md - Arquitetura hexagonal" -ForegroundColor White
Write-Host "  - docs/SOLID.md        - Princípios SOLID" -ForegroundColor White
Write-Host "  - docs/INSTALLATION.md - Guia de instalação" -ForegroundColor White
Write-Host ""
Write-Host "Para iniciar a API agora, execute:" -ForegroundColor Cyan
Write-Host "  go run cmd/api/main.go" -ForegroundColor Green
Write-Host ""
