package entities

import (
	"testing"
)

func TestNewUser(t *testing.T) {
	tests := []struct {
		name        string
		userName    string
		email       string
		expectError bool
	}{
		{
			name:        "Valid user",
			userName:    "John Doe",
			email:       "john@example.com",
			expectError: false,
		},
		{
			name:        "Empty name",
			userName:    "",
			email:       "john@example.com",
			expectError: true,
		},
		{
			name:        "Empty email",
			userName:    "John Doe",
			email:       "",
			expectError: true,
		},
		{
			name:        "Invalid email format",
			userName:    "John Doe",
			email:       "invalid-email",
			expectError: true,
		},
		{
			name:        "Valid email with subdomain",
			userName:    "John Doe",
			email:       "john@mail.example.com",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := NewUser(tt.userName, tt.email)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if user == nil {
					t.Errorf("Expected user but got nil")
				}
				if user != nil {
					if user.Name != tt.userName {
						t.Errorf("Expected name %s, got %s", tt.userName, user.Name)
					}
					if user.Email != tt.email {
						t.Errorf("Expected email %s, got %s", tt.email, user.Email)
					}
					if user.ID == "" {
						t.Errorf("Expected ID to be generated")
					}
				}
			}
		})
	}
}

func TestUser_Update(t *testing.T) {
	user, err := NewUser("John Doe", "john@example.com")
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	tests := []struct {
		name        string
		newName     string
		newEmail    string
		expectError bool
	}{
		{
			name:        "Valid update",
			newName:     "Jane Doe",
			newEmail:    "jane@example.com",
			expectError: false,
		},
		{
			name:        "Empty name",
			newName:     "",
			newEmail:    "jane@example.com",
			expectError: true,
		},
		{
			name:        "Invalid email",
			newName:     "Jane Doe",
			newEmail:    "invalid",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := user.Update(tt.newName, tt.newEmail)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if user.Name != tt.newName {
					t.Errorf("Expected name %s, got %s", tt.newName, user.Name)
				}
				if user.Email != tt.newEmail {
					t.Errorf("Expected email %s, got %s", tt.newEmail, user.Email)
				}
			}
		})
	}
}

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name        string
		email       string
		expectError bool
	}{
		{"Valid email", "test@example.com", false},
		{"Valid with numbers", "user123@example.com", false},
		{"Valid with subdomain", "user@mail.example.com", false},
		{"Valid with plus", "user+tag@example.com", false},
		{"Empty email", "", true},
		{"No @", "invalidemail.com", true},
		{"No domain", "user@", true},
		{"No TLD", "user@example", true},
		{"Spaces", "user @example.com", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateEmail(tt.email)
			if tt.expectError && err == nil {
				t.Errorf("Expected error for email %s", tt.email)
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error for email %s: %v", tt.email, err)
			}
		})
	}
}
