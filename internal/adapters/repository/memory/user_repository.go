package memory

import (
	"context"
	"errors"
	"sync"

	"github.com/user-api/internal/domain/entities"
	"github.com/user-api/internal/domain/ports"
)

// ErrUserNotFound indica que o usuário não foi encontrado
var ErrUserNotFound = errors.New("user not found")

// userRepository implementa UserRepository usando memória
// Adaptador seguindo arquitetura hexagonal
type userRepository struct {
	users map[string]*entities.User
	mu    sync.RWMutex
}

// NewUserRepository cria uma nova instância do repositório em memória
func NewUserRepository() ports.UserRepository {
	return &userRepository{
		users: make(map[string]*entities.User),
	}
}

// Create persiste um novo usuário
func (r *userRepository) Create(ctx context.Context, user *entities.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.users[user.ID] = user
	return nil
}

// FindByID busca um usuário por ID
func (r *userRepository) FindByID(ctx context.Context, id string) (*entities.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, ErrUserNotFound
	}

	return user, nil
}

// FindByEmail busca um usuário por email
func (r *userRepository) FindByEmail(ctx context.Context, email string) (*entities.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, user := range r.users {
		if user.Email == email {
			return user, nil
		}
	}

	return nil, ErrUserNotFound
}

// FindAll retorna todos os usuários usando concorrência
func (r *userRepository) FindAll(ctx context.Context) ([]*entities.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	users := make([]*entities.User, 0, len(r.users))
	for _, user := range r.users {
		users = append(users, user)
	}

	return users, nil
}

// Update atualiza um usuário existente
func (r *userRepository) Update(ctx context.Context, user *entities.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.users[user.ID]; !exists {
		return ErrUserNotFound
	}

	r.users[user.ID] = user
	return nil
}

// Delete remove um usuário
func (r *userRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.users[id]; !exists {
		return ErrUserNotFound
	}

	delete(r.users, id)
	return nil
}
