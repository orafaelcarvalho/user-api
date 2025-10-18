# Makefile para User API

.PHONY: help build run test test-coverage clean install-deps

help: ## Mostra esta mensagem de ajuda
	@echo "Comandos disponíveis:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

install-deps: ## Instala as dependências do projeto
	go mod download
	go mod tidy

build: ## Compila a aplicação
	go build -o bin/api cmd/api/main.go

run: ## Executa a aplicação
	go run cmd/api/main.go

test: ## Executa todos os testes
	go test -v ./...

test-coverage: ## Executa testes com cobertura
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Relatório de cobertura gerado em coverage.html"

test-race: ## Executa testes com detector de race conditions
	go test -race ./...

clean: ## Remove arquivos de build
	rm -rf bin/
	rm -f coverage.out coverage.html

fmt: ## Formata o código
	go fmt ./...

vet: ## Executa go vet
	go vet ./...

lint: ## Executa golangci-lint (requer instalação)
	golangci-lint run

docker-build: ## Constrói imagem Docker
	docker build -t user-api:latest .

docker-run: ## Executa container Docker
	docker run -p 8080:8080 user-api:latest
