# Arquitetura Hexagonal - User API

## Visão Geral

Este documento detalha a implementação da Arquitetura Hexagonal (também conhecida como Ports and Adapters) no projeto User API.

## O que é Arquitetura Hexagonal?

A Arquitetura Hexagonal, proposta por Alistair Cockburn, é um padrão arquitetural que visa:

1. **Isolar o domínio**: A lógica de negócio fica no centro, independente de frameworks e tecnologias
2. **Testabilidade**: Facilita testes através de interfaces bem definidas
3. **Flexibilidade**: Permite trocar implementações sem afetar o domínio
4. **Manutenibilidade**: Código mais organizado e fácil de manter

## Camadas da Arquitetura

### 1. Domain (Núcleo/Centro)

O domínio é o coração da aplicação, contendo a lógica de negócio pura, sem dependências externas.

#### Entities (`internal/domain/entities/`)
- Representam os conceitos de negócio
- Contêm regras de validação do domínio
- **Exemplo**: `User` com validações de email e nome

```go
type User struct {
    ID        string
    Name      string
    Email     string
    CreatedAt time.Time
    UpdatedAt time.Time
}
```

#### Ports (`internal/domain/ports/`)
- **Interfaces** que definem contratos
- Não contêm implementação
- Dois tipos:
  - **Driving Ports** (Service): Como o domínio é usado
  - **Driven Ports** (Repository): O que o domínio precisa

```go
// Driving Port - Como usar o domínio
type UserService interface {
    CreateUser(ctx context.Context, name, email string) (*entities.User, error)
    GetUser(ctx context.Context, id string) (*entities.User, error)
    // ...
}

// Driven Port - O que o domínio precisa
type UserRepository interface {
    Create(ctx context.Context, user *entities.User) error
    FindByID(ctx context.Context, id string) (*entities.User, error)
    // ...
}
```

#### Services (`internal/domain/services/`)
- Implementam os casos de uso
- Orquestram a lógica de negócio
- Dependem apenas de interfaces (ports)

### 2. Adapters (Implementações)

Adaptadores implementam as interfaces definidas pelos ports, conectando o domínio ao mundo externo.

#### HTTP Adapter (`internal/adapters/http/`)
- **Driving Adapter** (ou Primary Adapter)
- Recebe requisições HTTP
- Chama o domínio através da interface `UserService`
- Retorna respostas HTTP

**Fluxo**:
```
HTTP Request → Handler → Service (port) → Domain Logic
```

#### Repository Adapter (`internal/adapters/repository/`)
- **Driven Adapter** (ou Secondary Adapter)
- Implementa a persistência de dados
- Satisfaz a interface `UserRepository`
- Pode ter múltiplas implementações (Memory, PostgreSQL, MongoDB, etc.)

**Fluxo**:
```
Domain Logic → Repository (port) → Implementation (Memory/DB)
```

## Fluxo de Dados Completo

```
1. HTTP Request
   ↓
2. Router
   ↓
3. Handler (HTTP Adapter)
   ↓
4. UserService (Port/Interface)
   ↓
5. UserService Implementation (Domain)
   ↓
6. UserRepository (Port/Interface)
   ↓
7. Repository Implementation (Adapter)
   ↓
8. Data Storage
```

## Dependency Inversion

Um dos princípios fundamentais da arquitetura é a **Inversão de Dependência**:

```go
// ❌ ERRADO - Domínio depende de implementação concreta
type UserService struct {
    repo *PostgresRepository // Acoplamento!
}

// ✅ CORRETO - Domínio depende de interface
type UserService struct {
    repo ports.UserRepository // Abstração!
}
```

Isso permite:
- Trocar PostgreSQL por MongoDB sem alterar o domínio
- Usar repository fake/mock nos testes
- Adicionar cache sem modificar o service

## Injeção de Dependências

A injeção acontece no `main.go`:

```go
func main() {
    // Criação dos adaptadores
    userRepository := memory.NewUserRepository()
    
    // Injeção no domínio (através da interface)
    userService := services.NewUserService(userRepository)
    
    // Injeção no handler
    userHandler := handlers.NewUserHandler(userService)
    
    // Setup das rotas
    router := httpAdapter.SetupRoutes(userHandler)
}
```

## Vantagens Implementadas

### 1. Testabilidade

```go
// Mock simples, sem bibliotecas externas
type mockRepository struct {
    users map[string]*entities.User
}

func (m *mockRepository) Create(ctx context.Context, user *entities.User) error {
    m.users[user.ID] = user
    return nil
}

// Teste do serviço sem dependências externas
func TestUserService_CreateUser(t *testing.T) {
    repo := newMockRepository()
    service := NewUserService(repo)
    // ...
}
```

### 2. Flexibilidade

Podemos facilmente adicionar novos adaptadores:

```go
// Novo adaptador PostgreSQL
type postgresRepository struct {
    db *sql.DB
}

func (p *postgresRepository) Create(ctx context.Context, user *entities.User) error {
    // Implementação PostgreSQL
}

// No main.go, basta trocar:
// userRepository := memory.NewUserRepository()
userRepository := postgres.NewUserRepository(db)
```

### 3. Isolamento

- HTTP handlers não sabem qual banco está sendo usado
- Serviços de domínio não sabem que estão sendo chamados via HTTP
- Cada camada tem sua responsabilidade bem definida

## Comparação com outras Arquiteturas

### MVC Tradicional
```
Controller → Model → Database
(Tudo acoplado)
```

### Arquitetura Hexagonal
```
HTTP Adapter → Domain (Ports) → Repository Adapter
(Desacoplado via interfaces)
```

## Regras de Dependência

1. **Domínio não depende de nada**: Zero imports de frameworks ou libs externas (exceto stdlib)
2. **Adaptadores dependem do domínio**: Importam as interfaces (ports)
3. **Fluxo de dependência é sempre para dentro**: External → Adapters → Domain

## Estrutura de Diretórios Detalhada

```
internal/
├── domain/                    # NÚCLEO - Sem dependências externas
│   ├── entities/             # Modelos de negócio
│   │   ├── user.go          # Entidade com validações
│   │   └── user_test.go     # Testes unitários da entidade
│   ├── ports/                # Interfaces (contratos)
│   │   ├── repository.go    # Contrato de persistência
│   │   └── service.go       # Contrato de casos de uso
│   └── services/             # Lógica de negócio
│       ├── user_service.go  # Implementação dos casos de uso
│       └── user_service_test.go
│
└── adapters/                 # ADAPTADORES - Implementações
    ├── http/                 # Driving Adapter
    │   ├── handlers/
    │   │   └── user_handler.go  # Converte HTTP → Domain
    │   ├── router.go         # Configuração de rotas
    │   └── health.go
    └── repository/           # Driven Adapter
        └── memory/
            ├── user_repository.go      # Implementa persistência
            └── user_repository_test.go
```

## Extensões Futuras

A arquitetura facilita adicionar:

1. **Novos adaptadores de persistência**:
   - PostgreSQL
   - MongoDB
   - Redis (cache)

2. **Novos adaptadores de entrada**:
   - gRPC
   - GraphQL
   - CLI

3. **Novos casos de uso**:
   - Basta adicionar no service
   - Criar novo handler
   - Registrar rota

4. **Middlewares e cross-cutting concerns**:
   - Logging
   - Authentication
   - Rate limiting
   - (Todos ficam nos adapters, não no domínio)

## Recursos Adicionais

- [Hexagonal Architecture - Alistair Cockburn](https://alistair.cockburn.us/hexagonal-architecture/)
- [Ports and Adapters Pattern](https://softwarecampament.wordpress.com/portsadapters/)
- [Clean Architecture - Uncle Bob](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
