package ports

import (
	"context"

	"github.com/user-api/internal/domain/entities"
)

// UserRepository define as operações de persistência para User
// Interface seguindo o princípio de inversão de dependência (SOLID - D)
type UserRepository interface {
	// Create persiste um novo usuário
	Create(ctx context.Context, user *entities.User) error

	// FindByID busca um usuário por ID
	FindByID(ctx context.Context, id string) (*entities.User, error)

	// FindByEmail busca um usuário por email
	FindByEmail(ctx context.Context, email string) (*entities.User, error)

	// FindAll retorna todos os usuários
	FindAll(ctx context.Context) ([]*entities.User, error)

	// Update atualiza um usuário existente
	Update(ctx context.Context, user *entities.User) error

	// Delete remove um usuário
	Delete(ctx context.Context, id string) error
}
