package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/projectguide/go/internal/domain/entity"
)

// UserRepository defines the interface for user data access operations
type UserRepository interface {
	// Create saves a new user to the database
	Create(ctx context.Context, user *entity.User) error

	// FindByID retrieves a user by their ID
	FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error)

	// FindByEmail retrieves a user by their email address
	FindByEmail(ctx context.Context, email string) (*entity.User, error)

	// Update modifies an existing user in the database
	Update(ctx context.Context, user *entity.User) error

	// Delete removes a user from the database by their ID
	Delete(ctx context.Context, id uuid.UUID) error

	// List retrieves a list of users with pagination
	List(ctx context.Context, limit, offset int) ([]*entity.User, error)

	// Count returns the total number of users
	Count(ctx context.Context) (int64, error)

	// ExistsByEmail checks if a user with the given email exists
	ExistsByEmail(ctx context.Context, email string) (bool, error)

	// FindByIDs retrieves users by their IDs
	FindByIDs(ctx context.Context, ids []uuid.UUID) ([]*entity.User, error)
}