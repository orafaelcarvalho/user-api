package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/user-api/internal/domain/entities"
	"github.com/user-api/internal/domain/ports"
)

var (
	// ErrUserNotFound indica que o usuário não foi encontrado
	ErrUserNotFound = errors.New("user not found")
	// ErrEmailAlreadyExists indica que o email já está em uso
	ErrEmailAlreadyExists = errors.New("email already exists")
)

// userService implementa a interface UserService
// Classe com responsabilidade única de gerenciar lógica de negócio de usuários (SOLID - S)
type userService struct {
	repository ports.UserRepository
}

// NewUserService cria uma nova instância do serviço de usuários
// Injeção de dependência através da interface (SOLID - D)
func NewUserService(repository ports.UserRepository) ports.UserService {
	return &userService{
		repository: repository,
	}
}

// CreateUser cria um novo usuário
func (s *userService) CreateUser(ctx context.Context, name, email string) (*entities.User, error) {
	// Verifica se o email já existe
	existingUser, err := s.repository.FindByEmail(ctx, email)
	if err == nil && existingUser != nil {
		return nil, ErrEmailAlreadyExists
	}

	// Cria nova entidade de usuário com validação
	user, err := entities.NewUser(name, email)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Persiste o usuário
	if err := s.repository.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to save user: %w", err)
	}

	return user, nil
}

// GetUser busca um usuário por ID
func (s *userService) GetUser(ctx context.Context, id string) (*entities.User, error) {
	user, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	if user == nil {
		return nil, ErrUserNotFound
	}

	return user, nil
}

// GetAllUsers retorna todos os usuários
func (s *userService) GetAllUsers(ctx context.Context) ([]*entities.User, error) {
	users, err := s.repository.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	return users, nil
}

// UpdateUser atualiza um usuário existente
func (s *userService) UpdateUser(ctx context.Context, id, name, email string) (*entities.User, error) {
	// Busca o usuário existente
	user, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	if user == nil {
		return nil, ErrUserNotFound
	}

	// Verifica se o novo email já está em uso por outro usuário
	if email != user.Email {
		existingUser, err := s.repository.FindByEmail(ctx, email)
		if err == nil && existingUser != nil && existingUser.ID != id {
			return nil, ErrEmailAlreadyExists
		}
	}

	// Atualiza os dados do usuário
	if err := user.Update(name, email); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	// Persiste as alterações
	if err := s.repository.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to save user: %w", err)
	}

	return user, nil
}

// DeleteUser remove um usuário
func (s *userService) DeleteUser(ctx context.Context, id string) error {
	// Verifica se o usuário existe
	user, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to find user: %w", err)
	}

	if user == nil {
		return ErrUserNotFound
	}

	// Remove o usuário
	if err := s.repository.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}
