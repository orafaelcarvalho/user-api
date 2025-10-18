# User API - Golang Hexagonal Architecture

[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Uma API RESTful completa em Go seguindo princípios SOLID, arquitetura hexagonal (ports and adapters), com testes unitários e suporte a concorrência.

## 📋 Índice

- [Características](#características)
- [Arquitetura](#arquitetura)
- [Estrutura do Projeto](#estrutura-do-projeto)
- [Princípios SOLID](#princípios-solid)
- [Instalação](#instalação)
- [Uso](#uso)
- [Testes](#testes)
- [API Endpoints](#api-endpoints)
- [Exemplos](#exemplos)

## ✨ Características

- **Arquitetura Hexagonal**: Separação clara entre domínio, portas e adaptadores
- **Princípios SOLID**: Código limpo e manutenível seguindo todos os princípios SOLID
- **Testes Unitários**: Cobertura completa de testes com mocks
- **Concorrência**: Suporte a operações concorrentes com segurança (sync.RWMutex)
- **Validação**: Validação robusta de dados de entrada
- **Graceful Shutdown**: Desligamento gracioso do servidor
- **RESTful**: API RESTful completa com operações CRUD
- **Clean Code**: Código bem documentado e organizado

## 🏗️ Arquitetura

Este projeto segue a **Arquitetura Hexagonal (Ports and Adapters)**, proposta por Alistair Cockburn:

```
┌─────────────────────────────────────────────────────────┐
│                     Adapters (HTTP)                      │
│                   (Interface Layer)                      │
│                                                          │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐ │
│  │   Handlers   │  │   Router     │  │    Health    │ │
│  └──────────────┘  └──────────────┘  └──────────────┘ │
└────────────────────────┬────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────┐
│                    Domain (Core)                         │
│                   (Business Logic)                       │
│                                                          │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐ │
│  │   Entities   │  │    Ports     │  │   Services   │ │
│  │   (User)     │  │ (Interfaces) │  │ (Use Cases)  │ │
│  └──────────────┘  └──────────────┘  └──────────────┘ │
└────────────────────────┬────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────┐
│               Adapters (Repository)                      │
│                (Persistence Layer)                       │
│                                                          │
│  ┌──────────────┐  ┌──────────────┐                    │
│  │  In-Memory   │  │   Database   │  (Extensível)      │
│  │  Repository  │  │  Repository  │                    │
│  └──────────────┘  └──────────────┘                    │
└─────────────────────────────────────────────────────────┘
```

### Camadas

1. **Domain (Núcleo)**
   - **Entities**: Modelos de negócio (User)
   - **Ports**: Interfaces (Repository, Service)
   - **Services**: Casos de uso e lógica de negócio

2. **Adapters**
   - **HTTP**: Handlers REST, routers, middlewares
   - **Repository**: Implementações de persistência (In-Memory, Database)

3. **Application (cmd)**
   - Ponto de entrada da aplicação
   - Configuração e inicialização
   - Injeção de dependências

## 📁 Estrutura do Projeto

```
user-api/
├── cmd/
│   └── api/
│       └── main.go                 # Ponto de entrada da aplicação
├── internal/
│   ├── domain/                     # Camada de domínio (núcleo)
│   │   ├── entities/
│   │   │   ├── user.go            # Entidade User
│   │   │   └── user_test.go       # Testes da entidade
│   │   ├── ports/
│   │   │   ├── repository.go      # Interface do repositório
│   │   │   └── service.go         # Interface do serviço
│   │   └── services/
│   │       ├── user_service.go    # Implementação dos casos de uso
│   │       └── user_service_test.go # Testes do serviço
│   └── adapters/                   # Camada de adaptadores
│       ├── http/
│       │   ├── handlers/
│       │   │   └── user_handler.go # HTTP handlers
│       │   ├── router.go          # Configuração de rotas
│       │   └── health.go          # Health check endpoint
│       └── repository/
│           └── memory/
│               ├── user_repository.go      # Repositório em memória
│               └── user_repository_test.go # Testes do repositório
├── go.mod                          # Dependências do Go
├── go.sum                          # Checksums das dependências
├── .gitignore                      # Arquivos ignorados pelo Git
└── README.md                       # Este arquivo
```

## 🎯 Princípios SOLID

### Single Responsibility Principle (S)
- Cada struct/interface tem uma única responsabilidade
- `User`: Representa dados do usuário
- `UserRepository`: Apenas persistência
- `UserService`: Apenas lógica de negócio
- `UserHandler`: Apenas manipulação HTTP

### Open/Closed Principle (O)
- Extensível através de interfaces
- Novos adaptadores podem ser adicionados sem modificar o domínio
- Exemplo: Adicionar PostgreSQL repository sem alterar o service

### Liskov Substitution Principle (L)
- Qualquer implementação de `UserRepository` pode ser substituída
- `memoryRepository` pode ser trocado por `postgresRepository`

### Interface Segregation Principle (I)
- Interfaces específicas e focadas
- `UserRepository`: Apenas operações de persistência
- `UserService`: Apenas operações de negócio

### Dependency Inversion Principle (D)
- Domínio não depende de implementações concretas
- Dependências injetadas através de interfaces
- `UserService` depende de `UserRepository` (interface), não da implementação

## 🚀 Instalação

### Pré-requisitos

- Go 1.25 ou superior
- Git

### Passos

1. Clone o repositório:
```bash
git clone <repository-url>
cd user-api
```

2. Baixe as dependências:
```bash
go mod download
```

3. Execute os testes:
```bash
go test ./...
```

4. Execute a aplicação:
```bash
go run cmd/api/main.go
```

A API estará disponível em `http://localhost:8080`

## 📖 Uso

### Variáveis de Ambiente

- `PORT`: Porta do servidor (padrão: 8080)

### Executar em Desenvolvimento

```bash
go run cmd/api/main.go
```

### Executar com Porta Customizada

```bash
PORT=3000 go run cmd/api/main.go
```

### Build da Aplicação

```bash
go build -o bin/api cmd/api/main.go
./bin/api
```

## 🧪 Testes

### Executar Todos os Testes

```bash
go test ./...
```

### Testes com Verbose

```bash
go test -v ./...
```

### Cobertura de Testes

```bash
go test -cover ./...
```

### Relatório de Cobertura Detalhado

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Testes de Concorrência

Os testes incluem cenários de concorrência para garantir thread-safety:
- Criação concorrente de usuários
- Leitura e escrita simultâneas
- Uso de `sync.RWMutex` para segurança

## 🔌 API Endpoints

### Base URL
```
http://localhost:8080/api/v1
```

### Endpoints

#### Health Check
```http
GET /health
```

**Resposta**
```json
{
  "status": "ok"
}
```

#### Criar Usuário
```http
POST /api/v1/users
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com"
}
```

**Resposta (201 Created)**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "John Doe",
  "email": "john@example.com",
  "created_at": "2025-10-17T10:30:00Z",
  "updated_at": "2025-10-17T10:30:00Z"
}
```

#### Listar Todos os Usuários
```http
GET /api/v1/users
```

**Resposta (200 OK)**
```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2025-10-17T10:30:00Z",
    "updated_at": "2025-10-17T10:30:00Z"
  }
]
```

#### Buscar Usuário por ID
```http
GET /api/v1/users/{id}
```

**Resposta (200 OK)**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "John Doe",
  "email": "john@example.com",
  "created_at": "2025-10-17T10:30:00Z",
  "updated_at": "2025-10-17T10:30:00Z"
}
```

#### Atualizar Usuário
```http
PUT /api/v1/users/{id}
Content-Type: application/json

{
  "name": "Jane Doe",
  "email": "jane@example.com"
}
```

**Resposta (200 OK)**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Jane Doe",
  "email": "jane@example.com",
  "created_at": "2025-10-17T10:30:00Z",
  "updated_at": "2025-10-17T10:35:00Z"
}
```

#### Deletar Usuário
```http
DELETE /api/v1/users/{id}
```

**Resposta (204 No Content)**

### Códigos de Status

- `200 OK`: Requisição bem-sucedida
- `201 Created`: Recurso criado com sucesso
- `204 No Content`: Recurso deletado com sucesso
- `400 Bad Request`: Dados inválidos
- `404 Not Found`: Recurso não encontrado
- `500 Internal Server Error`: Erro no servidor

## 💡 Exemplos

### Usando cURL

**Criar usuário**
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com"}'
```

**Listar usuários**
```bash
curl http://localhost:8080/api/v1/users
```

**Buscar usuário**
```bash
curl http://localhost:8080/api/v1/users/{id}
```

**Atualizar usuário**
```bash
curl -X PUT http://localhost:8080/api/v1/users/{id} \
  -H "Content-Type: application/json" \
  -d '{"name":"Jane Doe","email":"jane@example.com"}'
```

**Deletar usuário**
```bash
curl -X DELETE http://localhost:8080/api/v1/users/{id}
```

### Usando PowerShell (Windows)

**Criar usuário**
```powershell
$body = @{
    name = "John Doe"
    email = "john@example.com"
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost:8080/api/v1/users" `
  -Method Post `
  -ContentType "application/json" `
  -Body $body
```

**Listar usuários**
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/users"
```

## 🔄 Extensibilidade

### Adicionar Nova Persistência

Para adicionar um novo tipo de persistência (ex: PostgreSQL):

1. Crie uma nova implementação em `internal/adapters/repository/postgres/`
2. Implemente a interface `ports.UserRepository`
3. Injete a nova implementação no `main.go`

```go
// internal/adapters/repository/postgres/user_repository.go
type postgresRepository struct {
    db *sql.DB
}

func NewUserRepository(db *sql.DB) ports.UserRepository {
    return &postgresRepository{db: db}
}

// Implemente todos os métodos da interface...
```

```go
// cmd/api/main.go
db := connectToPostgres() // sua função de conexão
userRepository := postgres.NewUserRepository(db)
userService := services.NewUserService(userRepository)
```

### Adicionar Novos Casos de Uso

1. Adicione o método na interface `ports.UserService`
2. Implemente no `services/user_service.go`
3. Adicione o handler em `adapters/http/handlers/`
4. Registre a rota em `adapters/http/router.go`

## 📝 Validações

- **Nome**: Não pode ser vazio
- **Email**: 
  - Não pode ser vazio
  - Deve ter formato válido (regex)
  - Deve ser único no sistema

## 🔒 Concorrência

O repositório em memória utiliza `sync.RWMutex` para garantir:
- Múltiplas leituras simultâneas (RLock)
- Escritas exclusivas (Lock)
- Thread-safety em operações concorrentes

## 🤝 Contribuindo

1. Faça fork do projeto
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

## 📄 Licença

Este projeto está sob a licença MIT. Veja o arquivo [LICENSE](LICENSE) para mais detalhes.

## 👨‍💻 Autor

Desenvolvido seguindo as melhores práticas de desenvolvimento em Go.

## � Atualizações Recentes

### v2.0 - Outubro 2025
- ⬆️ **Upgrade para Go 1.25**: Atualizado da versão 1.21 para 1.25
- 📦 **Dependências atualizadas**: 
  - `google/uuid`: v1.4.0 → v1.6.0
  - `gorilla/mux`: mantido na v1.8.1 (versão mais recente)
- 🐛 **Correções de bugs**: Corrigidos testes de concorrência
- 🔧 **Dockerfile atualizado**: Base image atualizada para `golang:1.25-alpine`

## �📚 Referências

- [Clean Architecture - Robert C. Martin](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Hexagonal Architecture - Alistair Cockburn](https://alistair.cockburn.us/hexagonal-architecture/)
- [SOLID Principles](https://en.wikipedia.org/wiki/SOLID)
- [Effective Go](https://golang.org/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

---

⭐️ Se este projeto foi útil, considere dar uma estrela!
