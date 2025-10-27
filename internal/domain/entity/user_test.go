package entity

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewUser(t *testing.T) {
	tests := []struct {
		name      string
		email     string
		nameInput string
		password  string
		wantErr   bool
		wantErr   error
	}{
		{
			name:      "valid user",
			email:     "test@example.com",
			nameInput: "Test User",
			password:  "password123",
			wantErr:   false,
		},
		{
			name:      "missing email",
			email:     "",
			nameInput: "Test User",
			password:  "password123",
			wantErr:   true,
			wantErr:   ErrEmailRequired,
		},
		{
			name:      "missing name",
			email:     "test@example.com",
			nameInput: "",
			password:  "password123",
			wantErr:   true,
			wantErr:   ErrNameRequired,
		},
		{
			name:      "missing password",
			email:     "test@example.com",
			nameInput: "Test User",
			password:  "",
			wantErr:   true,
			wantErr:   ErrPasswordRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := NewUser(tt.email, tt.nameInput, tt.password)

			if tt.wantErr {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, user)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, user)

			assert.NotEqual(t, uuid.Nil, user.ID)
			assert.Equal(t, tt.email, user.Email)
			assert.Equal(t, tt.nameInput, user.Name)
			assert.Equal(t, tt.password, user.Password)
			assert.False(t, user.CreatedAt.IsZero())
			assert.False(t, user.UpdatedAt.IsZero())
		})
	}
}

func TestUserGetters(t *testing.T) {
	email := "test@example.com"
	name := "Test User"
	password := "password123"

	user, err := NewUser(email, name, password)
	require.NoError(t, err)

	assert.Equal(t, user.ID, user.GetID())
	assert.Equal(t, email, user.GetEmail())
	assert.Equal(t, name, user.GetName())
	assert.Equal(t, password, user.GetPassword())
}

func TestUserUpdatePassword(t *testing.T) {
	user, err := NewUser("test@example.com", "Test User", "password123")
	require.NoError(t, err)

	originalUpdatedAt := user.UpdatedAt
	newPassword := "newpassword456"

	user.UpdatePassword(newPassword)

	assert.Equal(t, newPassword, user.GetPassword())
	assert.True(t, user.UpdatedAt.After(originalUpdatedAt))
}

func TestUserUpdateProfile(t *testing.T) {
	user, err := NewUser("test@example.com", "Test User", "password123")
	require.NoError(t, err)

	originalUpdatedAt := user.UpdatedAt
	newName := "Updated Name"

	user.UpdateProfile(newName)

	assert.Equal(t, newName, user.GetName())
	assert.True(t, user.UpdatedAt.After(originalUpdatedAt))

	// Test with empty name (should not update)
	anotherUpdatedAt := user.UpdatedAt
	user.UpdateProfile("")
	assert.Equal(t, newName, user.GetName())
	assert.Equal(t, anotherUpdatedAt, user.UpdatedAt)
}

func TestUserAggregate(t *testing.T) {
	user, err := NewUser("test@example.com", "Test User", "password123")
	require.NoError(t, err)

	aggregate := NewUserAggregate(user)

	// Test aggregate properties
	assert.Equal(t, user, aggregate.User)
	assert.Empty(t, aggregate.GetDomainEvents())

	// Test domain events
	event := "test-event"
	aggregate.AddDomainEvent(event)
	assert.Contains(t, aggregate.GetDomainEvents(), event)
	assert.Len(t, aggregate.GetDomainEvents(), 1)

	// Test clearing events
	aggregate.ClearDomainEvents()
	assert.Empty(t, aggregate.GetDomainEvents())
}