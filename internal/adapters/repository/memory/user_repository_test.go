package memory

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/user-api/internal/domain/entities"
)

func TestUserRepository_Create(t *testing.T) {
	repo := NewUserRepository()
	user, _ := entities.NewUser("John Doe", "john@example.com")

	err := repo.Create(context.Background(), user)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	// Verify user was created
	found, err := repo.FindByID(context.Background(), user.ID)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if found == nil {
		t.Error("Expected user to be found")
	}
}

func TestUserRepository_FindByID(t *testing.T) {
	repo := NewUserRepository()
	user, _ := entities.NewUser("John Doe", "john@example.com")
	repo.Create(context.Background(), user)

	t.Run("User exists", func(t *testing.T) {
		found, err := repo.FindByID(context.Background(), user.ID)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if found == nil {
			t.Error("Expected user to be found")
		}
		if found.ID != user.ID {
			t.Errorf("Expected ID %s, got %s", user.ID, found.ID)
		}
	})

	t.Run("User does not exist", func(t *testing.T) {
		_, err := repo.FindByID(context.Background(), "non-existent")
		if err == nil {
			t.Error("Expected error for non-existent user")
		}
	})
}

func TestUserRepository_FindByEmail(t *testing.T) {
	repo := NewUserRepository()
	user, _ := entities.NewUser("John Doe", "john@example.com")
	repo.Create(context.Background(), user)

	t.Run("User exists", func(t *testing.T) {
		found, err := repo.FindByEmail(context.Background(), "john@example.com")
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if found == nil {
			t.Error("Expected user to be found")
		}
		if found.Email != user.Email {
			t.Errorf("Expected email %s, got %s", user.Email, found.Email)
		}
	})

	t.Run("User does not exist", func(t *testing.T) {
		_, err := repo.FindByEmail(context.Background(), "nonexistent@example.com")
		if err == nil {
			t.Error("Expected error for non-existent user")
		}
	})
}

func TestUserRepository_FindAll(t *testing.T) {
	repo := NewUserRepository()

	user1, _ := entities.NewUser("User 1", "user1@example.com")
	user2, _ := entities.NewUser("User 2", "user2@example.com")

	repo.Create(context.Background(), user1)
	repo.Create(context.Background(), user2)

	users, err := repo.FindAll(context.Background())
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if len(users) != 2 {
		t.Errorf("Expected 2 users, got %d", len(users))
	}
}

func TestUserRepository_Update(t *testing.T) {
	repo := NewUserRepository()
	user, _ := entities.NewUser("John Doe", "john@example.com")
	repo.Create(context.Background(), user)

	t.Run("User exists", func(t *testing.T) {
		user.Update("Jane Doe", "jane@example.com")
		err := repo.Update(context.Background(), user)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		// Verify update
		found, _ := repo.FindByID(context.Background(), user.ID)
		if found.Name != "Jane Doe" {
			t.Errorf("Expected name 'Jane Doe', got '%s'", found.Name)
		}
	})

	t.Run("User does not exist", func(t *testing.T) {
		nonExistent, _ := entities.NewUser("Ghost", "ghost@example.com")
		err := repo.Update(context.Background(), nonExistent)
		if err == nil {
			t.Error("Expected error for non-existent user")
		}
	})
}

func TestUserRepository_Delete(t *testing.T) {
	repo := NewUserRepository()
	user, _ := entities.NewUser("John Doe", "john@example.com")
	repo.Create(context.Background(), user)

	t.Run("User exists", func(t *testing.T) {
		err := repo.Delete(context.Background(), user.ID)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}

		// Verify deletion
		_, err = repo.FindByID(context.Background(), user.ID)
		if err == nil {
			t.Error("Expected error when finding deleted user")
		}
	})

	t.Run("User does not exist", func(t *testing.T) {
		err := repo.Delete(context.Background(), "non-existent")
		if err == nil {
			t.Error("Expected error for non-existent user")
		}
	})
}

// TestUserRepositoryConcurrency testa operações concorrentes
func TestUserRepositoryConcurrency(t *testing.T) {
	repo := NewUserRepository()
	var wg sync.WaitGroup

	// Criar múltiplos usuários concorrentemente
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			user, err := entities.NewUser("User", fmt.Sprintf("user%d@example.com", index))
			if err != nil {
				return
			}
			repo.Create(context.Background(), user)
		}(i)
	}

	wg.Wait()

	// Verificar que todos os usuários foram criados
	users, _ := repo.FindAll(context.Background())
	if len(users) != 100 {
		t.Errorf("Expected 100 users, got %d", len(users))
	}

	// Ler e atualizar concorrentemente
	for _, user := range users {
		wg.Add(2)

		// Read
		go func(id string) {
			defer wg.Done()
			repo.FindByID(context.Background(), id)
		}(user.ID)

		// Update
		go func(u *entities.User) {
			defer wg.Done()
			u.Update("Updated", u.Email)
			repo.Update(context.Background(), u)
		}(user)
	}

	wg.Wait()
}
