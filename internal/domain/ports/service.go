package ports

import (
	"context"

	"github.com/user-api/internal/domain/entities"
)

// UserService define os casos de uso para gerenciamento de usuários
// Interface seguindo o princípio de segregação de interfaces (SOLID - I)
type UserService interface {
	// CreateUser cria um novo usuário
	CreateUser(ctx context.Context, name, email string) (*entities.User, error)

	// GetUser busca um usuário por ID
	GetUser(ctx context.Context, id string) (*entities.User, error)

	// GetAllUsers retorna todos os usuários
	GetAllUsers(ctx context.Context) ([]*entities.User, error)

	// UpdateUser atualiza um usuário existente
	UpdateUser(ctx context.Context, id, name, email string) (*entities.User, error)

	// DeleteUser remove um usuário
	DeleteUser(ctx context.Context, id string) error
}
