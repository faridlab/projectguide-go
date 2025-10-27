package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/projectguide/go/internal/application/dto"
	"github.com/projectguide/go/internal/domain/entity"
	"github.com/projectguide/go/internal/domain/repository"
)

// CreateUserUseCase handles the creation of new users
type CreateUserUseCase struct {
	userRepo   repository.UserRepository
	passwordHasher PasswordHasher
}

// PasswordHasher interface for password hashing
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hashedPassword, password string) bool
}

// NewCreateUserUseCase creates a new CreateUserUseCase
func NewCreateUserUseCase(userRepo repository.UserRepository, passwordHasher PasswordHasher) *CreateUserUseCase {
	return &CreateUserUseCase{
		userRepo:       userRepo,
		passwordHasher: passwordHasher,
	}
}

// Execute creates a new user
func (uc *CreateUserUseCase) Execute(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error) {
	// Check if user already exists
	existingUser, err := uc.userRepo.FindByEmail(ctx, req.Email)
	if err != nil && !errors.Is(err, entity.ErrUserNotFound) {
		return nil, fmt.Errorf("failed to check existing user: %w", err)
	}
	if existingUser != nil {
		return nil, entity.ErrUserExists
	}

	// Hash password
	hashedPassword, err := uc.passwordHasher.Hash(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user entity
	user, err := entity.NewUser(req.Email, req.Name, hashedPassword)
	if err != nil {
		return nil, fmt.Errorf("failed to create user entity: %w", err)
	}

	// Save user
	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to save user: %w", err)
	}

	// Return response
	return dto.ToUserResponse(user), nil
}