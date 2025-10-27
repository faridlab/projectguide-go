package security

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestBcryptPasswordHasher_Hash(t *testing.T) {
	hasher := NewBcryptPasswordHasher(bcrypt.DefaultCost)
	password := "testPassword123"

	// Test password hashing
	hashedPassword, err := hasher.Hash(password)

	// Assertions
	require.NoError(t, err)
	assert.NotEmpty(t, hashedPassword)
	assert.NotEqual(t, password, hashedPassword)
	assert.True(t, len(hashedPassword) > 50) // bcrypt hashes are typically 60 chars
}

func TestBcryptPasswordHasher_Verify(t *testing.T) {
	hasher := NewBcryptPasswordHasher(bcrypt.DefaultCost)
	password := "testPassword123"

	// Hash the password
	hashedPassword, err := hasher.Hash(password)
	require.NoError(t, err)

	// Test correct password verification
	isValid := hasher.Verify(hashedPassword, password)
	assert.True(t, isValid)

	// Test incorrect password verification
	isValid = hasher.Verify(hashedPassword, "wrongPassword")
	assert.False(t, isValid)
}

func TestBcryptPasswordHasher_VerifyInvalidHash(t *testing.T) {
	hasher := NewBcryptPasswordHasher(bcrypt.DefaultCost)

	// Test with invalid hash
	isValid := hasher.Verify("invalid_hash", "password")
	assert.False(t, isValid)
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
		errMsg   string
	}{
		{
			name:     "valid password",
			password: "StrongP@ssw0rd",
			wantErr:  false,
		},
		{
			name:     "too short",
			password: "Abc123",
			wantErr:  true,
			errMsg:   "at least 8 characters",
		},
		{
			name:     "too long",
			password: strings.Repeat("a", 130),
			wantErr:  true,
			errMsg:   "less than 128 characters",
		},
		{
			name:     "no uppercase",
			password: "strongpassword123!",
			wantErr:  true,
			errMsg:   "uppercase letter",
		},
		{
			name:     "no lowercase",
			password: "STRONGPASSWORD123!",
			wantErr:  true,
			errMsg:   "lowercase letter",
		},
		{
			name:     "no digit",
			password: "StrongPassword!",
			wantErr:  true,
			errMsg:   "digit",
		},
		{
			name:     "no special character",
			password: "StrongPassword123",
			wantErr:  true,
			errMsg:   "special character",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.password)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestNewBcryptPasswordHasher_CostValidation(t *testing.T) {
	// Test with invalid cost (too low)
	hasher := NewBcryptPasswordHasher(bcrypt.MinCost - 1)
	assert.Equal(t, bcrypt.DefaultCost, hasher.cost)

	// Test with invalid cost (too high)
	hasher = NewBcryptPasswordHasher(bcrypt.MaxCost + 1)
	assert.Equal(t, bcrypt.DefaultCost, hasher.cost)

	// Test with valid cost
	hasher = NewBcryptPasswordHasher(12)
	assert.Equal(t, 12, hasher.cost)
}