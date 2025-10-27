package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/projectguide/go/internal/application/dto"
	"github.com/projectguide/go/internal/domain/entity"
)

// MockUserRepository is a mock for UserRepository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *entity.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, user *entity.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepository) List(ctx context.Context, limit, offset int) ([]*entity.User, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]*entity.User), args.Error(1)
}

func (m *MockUserRepository) Count(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	args := m.Called(ctx, email)
	return args.Bool(0), args.Error(1)
}

func (m *MockUserRepository) FindByIDs(ctx context.Context, ids []uuid.UUID) ([]*entity.User, error) {
	args := m.Called(ctx, ids)
	return args.Get(0).([]*entity.User), args.Error(1)
}

// MockPasswordHasher is a mock for PasswordHasher
type MockPasswordHasher struct {
	mock.Mock
}

func (m *MockPasswordHasher) Hash(password string) (string, error) {
	args := m.Called(password)
	return args.String(0), args.Error(1)
}

func (m *MockPasswordHasher) Verify(hashedPassword, password string) bool {
	args := m.Called(hashedPassword, password)
	return args.Bool(0)
}

func TestCreateUserUseCase_Execute_Success(t *testing.T) {
	// Setup
	ctx := context.Background()
	mockRepo := &MockUserRepository{}
	mockHasher := &MockPasswordHasher{}

	req := dto.CreateUserRequest{
		Email:    "test@example.com",
		Name:     "Test User",
		Password: "password123",
	}

	// Mock expectations
	mockRepo.On("FindByEmail", ctx, req.Email).Return(nil, entity.ErrUserNotFound)
	mockHasher.On("Hash", req.Password).Return("hashed_password", nil)

	// Create user entity to expect in Create call
	expectedUser, _ := entity.NewUser(req.Email, req.Name, "hashed_password")
	mockRepo.On("Create", ctx, mock.AnythingOfType("*entity.User")).Return(nil)

	// Execute
	useCase := NewCreateUserUseCase(mockRepo, mockHasher)
	result, err := useCase.Execute(ctx, req)

	// Assertions
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, req.Email, result.Email)
	assert.Equal(t, req.Name, result.Name)
	assert.NotEqual(t, uuid.Nil, result.ID)

	// Verify mock calls
	mockRepo.AssertExpectations(t)
	mockHasher.AssertExpectations(t)
}

func TestCreateUserUseCase_Execute_UserAlreadyExists(t *testing.T) {
	// Setup
	ctx := context.Background()
	mockRepo := &MockUserRepository{}
	mockHasher := &MockPasswordHasher{}

	req := dto.CreateUserRequest{
		Email:    "test@example.com",
		Name:     "Test User",
		Password: "password123",
	}

	existingUser, _ := entity.NewUser(req.Email, req.Name, "hashed_password")

	// Mock expectations
	mockRepo.On("FindByEmail", ctx, req.Email).Return(existingUser, nil)

	// Execute
	useCase := NewCreateUserUseCase(mockRepo, mockHasher)
	result, err := useCase.Execute(ctx, req)

	// Assertions
	require.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, errors.Is(err, entity.ErrUserExists))

	// Verify mock calls
	mockRepo.AssertExpectations(t)
	mockHasher.AssertNotCalled(t)
}

func TestCreateUserUseCase_Execute_PasswordHashError(t *testing.T) {
	// Setup
	ctx := context.Background()
	mockRepo := &MockUserRepository{}
	mockHasher := &MockPasswordHasher{}

	req := dto.CreateUserRequest{
		Email:    "test@example.com",
		Name:     "Test User",
		Password: "password123",
	}

	// Mock expectations
	mockRepo.On("FindByEmail", ctx, req.Email).Return(nil, entity.ErrUserNotFound)
	mockHasher.On("Hash", req.Password).Return("", errors.New("hashing failed"))

	// Execute
	useCase := NewCreateUserUseCase(mockRepo, mockHasher)
	result, err := useCase.Execute(ctx, req)

	// Assertions
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to hash password")

	// Verify mock calls
	mockRepo.AssertExpectations(t)
	mockHasher.AssertExpectations(t)
}