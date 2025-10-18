# SOLID Principles na User API

Este documento explica como cada princípio SOLID foi implementado no projeto.

## 📚 Índice

1. [Single Responsibility Principle (SRP)](#1-single-responsibility-principle-srp)
2. [Open/Closed Principle (OCP)](#2-openclosed-principle-ocp)
3. [Liskov Substitution Principle (LSP)](#3-liskov-substitution-principle-lsp)
4. [Interface Segregation Principle (ISP)](#4-interface-segregation-principle-isp)
5. [Dependency Inversion Principle (DIP)](#5-dependency-inversion-principle-dip)

---

## 1. Single Responsibility Principle (SRP)

> "Uma classe deve ter apenas uma razão para mudar"

### Implementação

Cada componente tem uma única responsabilidade:

#### ✅ User Entity
```go
// user.go - Responsabilidade: Representar e validar dados de usuário
type User struct {
    ID        string
    Name      string
    Email     string
    CreatedAt time.Time
    UpdatedAt time.Time
}

func (u *User) Update(name, email string) error {
    // Apenas valida e atualiza dados
}
```

#### ✅ UserService
```go
// user_service.go - Responsabilidade: Orquestrar lógica de negócio
type userService struct {
    repository ports.UserRepository
}

func (s *userService) CreateUser(ctx context.Context, name, email string) (*entities.User, error) {
    // Apenas lógica de negócio: validar regras, orquestrar chamadas
}
```

#### ✅ UserRepository
```go
// user_repository.go - Responsabilidade: Persistir e recuperar dados
type userRepository struct {
    users map[string]*entities.User
    mu    sync.RWMutex
}

func (r *userRepository) Create(ctx context.Context, user *entities.User) error {
    // Apenas persistência
}
```

#### ✅ UserHandler
```go
// user_handler.go - Responsabilidade: Lidar com HTTP (request/response)
type UserHandler struct {
    service ports.UserService
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
    // Apenas HTTP: parse request, call service, return response
}
```

### ❌ Violação (Exemplo do que NÃO fazer)

```go
// ERRADO - Múltiplas responsabilidades
type UserController struct {
    db *sql.DB // ❌ Conhece detalhes de persistência
}

func (c *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
    // ❌ Parse HTTP
    var req CreateUserRequest
    json.NewDecoder(r.Body).Decode(&req)
    
    // ❌ Validação de negócio
    if req.Email == "" { ... }
    
    // ❌ Acesso direto ao banco
    c.db.Exec("INSERT INTO users...")
    
    // ❌ Formatação de resposta
    json.NewEncoder(w).Encode(...)
}
```

---

## 2. Open/Closed Principle (OCP)

> "Entidades devem estar abertas para extensão, mas fechadas para modificação"

### Implementação

#### ✅ Extensível via Interfaces

```go
// ports/repository.go - Interface permite extensão
type UserRepository interface {
    Create(ctx context.Context, user *entities.User) error
    FindByID(ctx context.Context, id string) (*entities.User, error)
    // ...
}
```

#### ✅ Múltiplas Implementações (sem modificar código existente)

```go
// memory/user_repository.go - Implementação 1
type userRepository struct {
    users map[string]*entities.User
}

// postgres/user_repository.go - Implementação 2 (extensão)
type postgresRepository struct {
    db *sql.DB
}

// mongodb/user_repository.go - Implementação 3 (extensão)
type mongoRepository struct {
    collection *mongo.Collection
}

// Todas implementam a mesma interface!
// O UserService não precisa mudar!
```

#### ✅ Adicionar Cache sem Modificar Service

```go
// cache/user_repository.go - Nova funcionalidade via decorator
type cachedRepository struct {
    base  ports.UserRepository
    cache map[string]*entities.User
}

func (c *cachedRepository) FindByID(ctx context.Context, id string) (*entities.User, error) {
    // Tenta cache primeiro
    if user, exists := c.cache[id]; exists {
        return user, nil
    }
    
    // Delega para base
    user, err := c.base.FindByID(ctx, id)
    if err == nil {
        c.cache[id] = user
    }
    return user, err
}
```

### Uso

```go
// main.go - Composição sem modificar código existente
baseRepo := memory.NewUserRepository()
cachedRepo := cache.NewCachedRepository(baseRepo) // Extensão!
service := services.NewUserService(cachedRepo)
```

---

## 3. Liskov Substitution Principle (LSP)

> "Objetos de uma superclasse devem poder ser substituídos por objetos de suas subclasses sem quebrar o programa"

### Implementação

Qualquer implementação de `UserRepository` pode ser usada no lugar de outra:

#### ✅ Substituição Perfeita

```go
// Todas essas implementações são substituíveis
var repo ports.UserRepository

repo = memory.NewUserRepository()      // ✅ Funciona
repo = postgres.NewUserRepository(db)  // ✅ Funciona
repo = mongo.NewUserRepository(client) // ✅ Funciona

// O UserService não sabe a diferença!
service := services.NewUserService(repo)
```

#### ✅ Contrato Respeitado

```go
// Todas as implementações respeitam o contrato
func (r *anyRepository) FindByID(ctx context.Context, id string) (*entities.User, error) {
    // ✅ Retorna User ou erro
    // ✅ Retorna ErrUserNotFound quando não encontra
    // ✅ Respeita context
}
```

### ❌ Violação (Exemplo)

```go
// ERRADO - Violação do LSP
type BrokenRepository struct{}

func (r *BrokenRepository) FindByID(ctx context.Context, id string) (*entities.User, error) {
    // ❌ Retorna panic ao invés de erro
    panic("not implemented")
    
    // ❌ Ignora context
    // ❌ Retorna nil, nil (deveria retornar erro)
}
```

---

## 4. Interface Segregation Principle (ISP)

> "Clientes não devem ser forçados a depender de interfaces que não usam"

### Implementação

#### ✅ Interfaces Específicas e Focadas

```go
// ports/repository.go - Interface focada em persistência
type UserRepository interface {
    Create(ctx context.Context, user *entities.User) error
    FindByID(ctx context.Context, id string) (*entities.User, error)
    FindByEmail(ctx context.Context, email string) (*entities.User, error)
    FindAll(ctx context.Context) ([]*entities.User, error)
    Update(ctx context.Context, user *entities.User) error
    Delete(ctx context.Context, id string) error
}

// ports/service.go - Interface focada em casos de uso
type UserService interface {
    CreateUser(ctx context.Context, name, email string) (*entities.User, error)
    GetUser(ctx context.Context, id string) (*entities.User, error)
    GetAllUsers(ctx context.Context) ([]*entities.User, error)
    UpdateUser(ctx context.Context, id, name, email string) (*entities.User, error)
    DeleteUser(ctx context.Context, id string) error
}
```

#### ✅ Segregação Adicional (se necessário)

```go
// Se algum cliente precisar apenas leitura:
type UserReader interface {
    FindByID(ctx context.Context, id string) (*entities.User, error)
    FindAll(ctx context.Context) ([]*entities.User, error)
}

// Se algum cliente precisar apenas escrita:
type UserWriter interface {
    Create(ctx context.Context, user *entities.User) error
    Update(ctx context.Context, user *entities.User) error
    Delete(ctx context.Context, id string) error
}

// Repository pode implementar ambas
type UserRepository interface {
    UserReader
    UserWriter
}
```

### ❌ Violação (Exemplo)

```go
// ERRADO - Interface muito grande (God Interface)
type UserManager interface {
    // CRUD
    Create(ctx context.Context, user *entities.User) error
    FindByID(ctx context.Context, id string) (*entities.User, error)
    Update(ctx context.Context, user *entities.User) error
    Delete(ctx context.Context, id string) error
    
    // HTTP
    ServeHTTP(w http.ResponseWriter, r *http.Request) // ❌
    
    // Email
    SendWelcomeEmail(user *entities.User) error // ❌
    
    // Analytics
    TrackUserCreation(user *entities.User) error // ❌
    
    // Logs
    LogOperation(op string) error // ❌
}
```

---

## 5. Dependency Inversion Principle (DIP)

> "Dependa de abstrações, não de implementações concretas"

### Implementação

#### ✅ Domínio Depende de Interfaces

```go
// services/user_service.go
type userService struct {
    repository ports.UserRepository // ✅ Interface (abstração)
}

func NewUserService(repository ports.UserRepository) ports.UserService {
    return &userService{
        repository: repository, // ✅ Injeção de dependência
    }
}
```

#### ✅ Handlers Dependem de Interfaces

```go
// handlers/user_handler.go
type UserHandler struct {
    service ports.UserService // ✅ Interface (abstração)
}

func NewUserHandler(service ports.UserService) *UserHandler {
    return &UserHandler{
        service: service, // ✅ Injeção de dependência
    }
}
```

#### ✅ Injeção no Main

```go
// cmd/api/main.go
func main() {
    // 1. Criar implementação concreta
    userRepository := memory.NewUserRepository()
    
    // 2. Injetar através da interface
    userService := services.NewUserService(userRepository)
    
    // 3. Injetar através da interface
    userHandler := handlers.NewUserHandler(userService)
    
    // A inversão está completa:
    // - UserService não conhece implementação do repository
    // - UserHandler não conhece implementação do service
    // - Todas as dependências apontam para abstrações
}
```

### Diagrama de Dependências

```
┌─────────────────┐
│   Main (app)    │
│   (Concreto)    │
└────────┬────────┘
         │ cria e injeta
         │
    ┌────▼────────────────┐
    │   UserHandler       │
    │   (Concreto)        │
    │   ┌───────────────┐ │
    │   │ UserService   │ │ ◄── Interface (Abstração)
    │   └───────────────┘ │
    └────────┬────────────┘
             │ usa
        ┌────▼────────────┐
        │  UserService    │
        │  (Concreto)     │
        │  ┌────────────┐ │
        │  │ Repository │ │ ◄── Interface (Abstração)
        │  └────────────┘ │
        └────────┬────────┘
                 │ usa
            ┌────▼────────────┐
            │ UserRepository  │
            │ (Concreto)      │
            └─────────────────┘

Fluxo: Concreto → Interface → Concreto → Interface → Concreto
Todas as camadas intermediárias dependem de abstrações!
```

### ❌ Violação (Exemplo)

```go
// ERRADO - Dependência de implementação concreta
type UserService struct {
    repository *memoryRepository // ❌ Struct concreta!
}

func NewUserService() *UserService {
    return &UserService{
        repository: &memoryRepository{ // ❌ Criação interna!
            users: make(map[string]*entities.User),
        },
    }
}

// Problemas:
// 1. Impossível trocar para PostgreSQL
// 2. Difícil de testar (não pode injetar mock)
// 3. UserService fortemente acoplado ao repository
```

### ✅ Correção

```go
// CORRETO - Dependência de abstração
type userService struct {
    repository ports.UserRepository // ✅ Interface!
}

func NewUserService(repository ports.UserRepository) ports.UserService {
    return &userService{
        repository: repository, // ✅ Injetado de fora!
    }
}

// Vantagens:
// 1. Fácil trocar implementação
// 2. Fácil testar (inject mock)
// 3. UserService desacoplado
```

---

## Resumo Visual

```
┌──────────────────────────────────────────────────────────┐
│                         SOLID                             │
├──────────────────────────────────────────────────────────┤
│                                                           │
│  S - Single Responsibility                                │
│      ✅ User, Service, Repository, Handler separados     │
│                                                           │
│  O - Open/Closed                                          │
│      ✅ Extensível via interfaces, sem modificar core    │
│                                                           │
│  L - Liskov Substitution                                  │
│      ✅ Qualquer Repository é substituível               │
│                                                           │
│  I - Interface Segregation                                │
│      ✅ Interfaces focadas (Repository, Service)         │
│                                                           │
│  D - Dependency Inversion                                 │
│      ✅ Todos dependem de interfaces, não de structs     │
│                                                           │
└──────────────────────────────────────────────────────────┘
```

## Benefícios Alcançados

1. **Manutenibilidade**: Fácil entender e modificar
2. **Testabilidade**: Fácil criar mocks e testar isoladamente
3. **Flexibilidade**: Fácil trocar implementações
4. **Escalabilidade**: Fácil adicionar novas features
5. **Desacoplamento**: Componentes independentes

## Recursos

- [SOLID Principles in Go](https://dave.cheney.net/2016/08/20/solid-go-design)
- [Clean Code - Robert C. Martin](https://www.amazon.com/Clean-Code-Handbook-Software-Craftsmanship/dp/0132350882)
- [Effective Go](https://golang.org/doc/effective_go)
