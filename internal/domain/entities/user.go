package entities

import (
	"errors"
	"regexp"
	"time"

	"github.com/google/uuid"
)

var (
	// ErrInvalidEmail representa erro de email inválido
	ErrInvalidEmail = errors.New("invalid email format")
	// ErrEmptyName representa erro de nome vazio
	ErrEmptyName = errors.New("name cannot be empty")
	// ErrEmptyEmail representa erro de email vazio
	ErrEmptyEmail = errors.New("email cannot be empty")
)

// User representa a entidade de usuário no domínio
type User struct {
	ID        string
	Name      string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewUser cria uma nova instância de User com validação
func NewUser(name, email string) (*User, error) {
	if err := validateName(name); err != nil {
		return nil, err
	}

	if err := validateEmail(email); err != nil {
		return nil, err
	}

	now := time.Now()
	return &User{
		ID:        uuid.New().String(),
		Name:      name,
		Email:     email,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// Update atualiza os dados do usuário com validação
func (u *User) Update(name, email string) error {
	if err := validateName(name); err != nil {
		return err
	}

	if err := validateEmail(email); err != nil {
		return err
	}

	u.Name = name
	u.Email = email
	u.UpdatedAt = time.Now()
	return nil
}

// validateName valida o nome do usuário
func validateName(name string) error {
	if name == "" {
		return ErrEmptyName
	}
	return nil
}

// validateEmail valida o formato do email
func validateEmail(email string) error {
	if email == "" {
		return ErrEmptyEmail
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return ErrInvalidEmail
	}

	return nil
}
