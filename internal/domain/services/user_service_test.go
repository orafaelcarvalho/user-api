package services

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/user-api/internal/domain/entities"
)

// mockRepository é um mock do UserRepository para testes
type mockRepository struct {
	users       map[string]*entities.User
	createError error
	findError   error
	updateError error
	deleteError error
}

func newMockRepository() *mockRepository {
	return &mockRepository{
		users: make(map[string]*entities.User),
	}
}

func (m *mockRepository) Create(ctx context.Context, user *entities.User) error {
	if m.createError != nil {
		return m.createError
	}
	m.users[user.ID] = user
	return nil
}

func (m *mockRepository) FindByID(ctx context.Context, id string) (*entities.User, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	user, exists := m.users[id]
	if !exists {
		return nil, nil
	}
	return user, nil
}

func (m *mockRepository) FindByEmail(ctx context.Context, email string) (*entities.User, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	for _, user := range m.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, nil
}

func (m *mockRepository) FindAll(ctx context.Context) ([]*entities.User, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	users := make([]*entities.User, 0, len(m.users))
	for _, user := range m.users {
		users = append(users, user)
	}
	return users, nil
}

func (m *mockRepository) Update(ctx context.Context, user *entities.User) error {
	if m.updateError != nil {
		return m.updateError
	}
	if _, exists := m.users[user.ID]; !exists {
		return errors.New("user not found")
	}
	m.users[user.ID] = user
	return nil
}

func (m *mockRepository) Delete(ctx context.Context, id string) error {
	if m.deleteError != nil {
		return m.deleteError
	}
	if _, exists := m.users[id]; !exists {
		return errors.New("user not found")
	}
	delete(m.users, id)
	return nil
}

func TestUserService_CreateUser(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		repo := newMockRepository()
		service := NewUserService(repo)

		user, err := service.CreateUser(context.Background(), "John Doe", "john@example.com")

		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if user == nil {
			t.Fatal("Expected user but got nil")
		}
		if user.Name != "John Doe" {
			t.Errorf("Expected name 'John Doe', got '%s'", user.Name)
		}
		if user.Email != "john@example.com" {
			t.Errorf("Expected email 'john@example.com', got '%s'", user.Email)
		}
	})

	t.Run("Duplicate email", func(t *testing.T) {
		repo := newMockRepository()
		service := NewUserService(repo)

		// Create first user
		_, err := service.CreateUser(context.Background(), "John Doe", "john@example.com")
		if err != nil {
			t.Fatalf("Failed to create first user: %v", err)
		}

		// Try to create second user with same email
		_, err = service.CreateUser(context.Background(), "Jane Doe", "john@example.com")
		if err == nil {
			t.Error("Expected error for duplicate email")
		}
		if !errors.Is(err, ErrEmailAlreadyExists) {
			t.Errorf("Expected ErrEmailAlreadyExists, got %v", err)
		}
	})

	t.Run("Invalid name", func(t *testing.T) {
		repo := newMockRepository()
		service := NewUserService(repo)

		_, err := service.CreateUser(context.Background(), "", "john@example.com")
		if err == nil {
			t.Error("Expected error for empty name")
		}
	})

	t.Run("Invalid email", func(t *testing.T) {
		repo := newMockRepository()
		service := NewUserService(repo)

		_, err := service.CreateUser(context.Background(), "John Doe", "invalid-email")
		if err == nil {
			t.Error("Expected error for invalid email")
		}
	})
}

func TestUserService_GetUser(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		repo := newMockRepository()
		service := NewUserService(repo)

		// Create a user
		created, err := service.CreateUser(context.Background(), "John Doe", "john@example.com")
		if err != nil {
			t.Fatalf("Failed to create user: %v", err)
		}

		// Get the user
		user, err := service.GetUser(context.Background(), created.ID)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if user == nil {
			t.Fatal("Expected user but got nil")
		}
		if user.ID != created.ID {
			t.Errorf("Expected ID '%s', got '%s'", created.ID, user.ID)
		}
	})

	t.Run("User not found", func(t *testing.T) {
		repo := newMockRepository()
		service := NewUserService(repo)

		_, err := service.GetUser(context.Background(), "non-existent-id")
		if err == nil {
			t.Error("Expected error for non-existent user")
		}
	})
}

func TestUserService_GetAllUsers(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		repo := newMockRepository()
		service := NewUserService(repo)

		// Create multiple users
		_, _ = service.CreateUser(context.Background(), "User 1", "user1@example.com")
		_, _ = service.CreateUser(context.Background(), "User 2", "user2@example.com")

		users, err := service.GetAllUsers(context.Background())
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if len(users) != 2 {
			t.Errorf("Expected 2 users, got %d", len(users))
		}
	})

	t.Run("Empty list", func(t *testing.T) {
		repo := newMockRepository()
		service := NewUserService(repo)

		users, err := service.GetAllUsers(context.Background())
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if len(users) != 0 {
			t.Errorf("Expected 0 users, got %d", len(users))
		}
	})
}

func TestUserService_UpdateUser(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		repo := newMockRepository()
		service := NewUserService(repo)

		// Create a user
		created, _ := service.CreateUser(context.Background(), "John Doe", "john@example.com")

		// Update the user
		updated, err := service.UpdateUser(context.Background(), created.ID, "Jane Doe", "jane@example.com")
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if updated.Name != "Jane Doe" {
			t.Errorf("Expected name 'Jane Doe', got '%s'", updated.Name)
		}
		if updated.Email != "jane@example.com" {
			t.Errorf("Expected email 'jane@example.com', got '%s'", updated.Email)
		}
	})

	t.Run("User not found", func(t *testing.T) {
		repo := newMockRepository()
		service := NewUserService(repo)

		_, err := service.UpdateUser(context.Background(), "non-existent", "Jane Doe", "jane@example.com")
		if err == nil {
			t.Error("Expected error for non-existent user")
		}
	})

	t.Run("Duplicate email", func(t *testing.T) {
		repo := newMockRepository()
		service := NewUserService(repo)

		// Create two users
		user1, _ := service.CreateUser(context.Background(), "User 1", "user1@example.com")
		_, _ = service.CreateUser(context.Background(), "User 2", "user2@example.com")

		// Try to update user1 with user2's email
		_, err := service.UpdateUser(context.Background(), user1.ID, "User 1", "user2@example.com")
		if err == nil {
			t.Error("Expected error for duplicate email")
		}
	})
}

func TestUserService_DeleteUser(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		repo := newMockRepository()
		service := NewUserService(repo)

		// Create a user
		created, _ := service.CreateUser(context.Background(), "John Doe", "john@example.com")

		// Delete the user
		err := service.DeleteUser(context.Background(), created.ID)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		// Verify user is deleted
		_, err = service.GetUser(context.Background(), created.ID)
		if err == nil {
			t.Error("Expected error when getting deleted user")
		}
	})

	t.Run("User not found", func(t *testing.T) {
		repo := newMockRepository()
		service := NewUserService(repo)

		err := service.DeleteUser(context.Background(), "non-existent")
		if err == nil {
			t.Error("Expected error for non-existent user")
		}
	})
}

// TestUserServiceConcurrency testa operações concorrentes
func TestUserServiceConcurrency(t *testing.T) {
	repo := newMockRepository()
	service := NewUserService(repo)

	done := make(chan bool)
	errors := make(chan error, 10)

	// Criar usuários concorrentemente
	for i := 0; i < 10; i++ {
		go func(index int) {
			name := fmt.Sprintf("User %d", index)
			email := fmt.Sprintf("user%d@example.com", index)
			_, err := service.CreateUser(context.Background(), name, email)
			if err != nil {
				errors <- err
			}
			done <- true
		}(i)
	}

	// Aguardar todas as goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	close(errors)
	for err := range errors {
		t.Errorf("Concurrent operation failed: %v", err)
	}
}
