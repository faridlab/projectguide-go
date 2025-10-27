package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/projectguide/go/internal/application/dto"
	"github.com/projectguide/go/internal/application/usecase"
	"github.com/projectguide/go/internal/infrastructure/config"
	"github.com/projectguide/go/internal/infrastructure/persistence/postgres"
	"github.com/projectguide/go/internal/infrastructure/security"
	httppresentation "github.com/projectguide/go/internal/presentation/http"
	"github.com/projectguide/go/internal/presentation/http/handler"
)

// UserAPITestSuite runs integration tests for the user API
type UserAPITestSuite struct {
	suite.Suite
	server *httptest.Server
	router *gin.Engine
	db     *gorm.DB
}

// SetupSuite runs once before all tests
func (suite *UserAPITestSuite) SetupSuite() {
	// Setup test database
	db, err := postgres.NewConnection(config.DatabaseConfig{
		Host:                 "localhost",
		Port:                 5432,
		User:                 "postgres",
		Password:             "postgres",
		Name:                 "projectguide_go_test",
		SSLMode:              "disable",
		MaxConnections:       10,
		MaxIdleConnections:   5,
		MaxConnectionLifetime: 5 * time.Minute,
	})
	require.NoError(suite.T(), err)

	// Run migrations
	require.NoError(suite.T(), postgres.AutoMigrate(db))
	suite.db = db

	// Setup dependencies
	userRepo := postgres.NewUserRepository(db)
	passwordHasher := security.NewBcryptPasswordHasher(bcrypt.DefaultCost)
	jwtManager := security.NewJWTManager("test-secret", time.Hour)

	createUserUseCase := usecase.NewCreateUserUseCase(userRepo, passwordHasher)
	getUserUseCase := usecase.NewGetUserUseCase(userRepo)
	listUsersUseCase := usecase.NewListUsersUseCase(userRepo)

	// Create handlers
	userHandler := handler.NewUserHandler(
		createUserUseCase,
		getUserUseCase,
		listUsersUseCase,
	)

	// Setup router
	gin.SetMode(gin.TestMode)
	suite.router = httppresentation.NewRouter(
		nil, // logger not needed for tests
		jwtManager,
		createUserUseCase,
		getUserUseCase,
		listUsersUseCase,
	).GetEngine()

	// Create test server
	suite.server = httptest.NewServer(suite.router)
}

// TearDownSuite runs once after all tests
func (suite *UserAPITestSuite) TearDownSuite() {
	if suite.server != nil {
		suite.server.Close()
	}
	if suite.db != nil {
		sqlDB, _ := suite.db.DB()
		sqlDB.Close()
	}
}

// TestCreateUser tests creating a new user via API
func (suite *UserAPITestSuite) TestCreateUser() {
	// Prepare request body
	reqBody := dto.CreateUserRequest{
		Email:    "test@example.com",
		Name:     "Test User",
		Password: "StrongP@ssw0rd123",
	}

	body, err := json.Marshal(reqBody)
	require.NoError(suite.T(), err)

	// Create HTTP request
	req, err := http.NewRequest("POST", suite.server.URL+"/api/v1/users", bytes.NewBuffer(body))
	require.NoError(suite.T(), err)
	req.Header.Set("Content-Type", "application/json")

	// Send request
	resp, err := http.DefaultClient.Do(req)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	// Assertions
	assert.Equal(suite.T(), http.StatusCreated, resp.StatusCode)

	var response dto.UserResponse
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)

	assert.Equal(suite.T(), reqBody.Email, response.Email)
	assert.Equal(suite.T(), reqBody.Name, response.Name)
	assert.NotEqual(suite.T(), uuid.Nil, response.ID)
}

// TestCreateUser_InvalidData tests creating a user with invalid data
func (suite *UserAPITestSuite) TestCreateUser_InvalidData() {
	// Test cases
	testCases := []struct {
		name      string
		request   dto.CreateUserRequest
		expectErr string
	}{
		{
			name: "missing email",
			request: dto.CreateUserRequest{
				Email:    "",
				Name:     "Test User",
				Password: "StrongP@ssw0rd123",
			},
			expectErr: "Validation failed",
		},
		{
			name: "invalid email",
			request: dto.CreateUserRequest{
				Email:    "invalid-email",
				Name:     "Test User",
				Password: "StrongP@ssw0rd123",
			},
			expectErr: "Validation failed",
		},
		{
			name: "weak password",
			request: dto.CreateUserRequest{
				Email:    "test@example.com",
				Name:     "Test User",
				Password: "weak",
			},
			expectErr: "Password validation failed",
		},
	}

	for _, tc := range testCases {
		suite.T().Run(tc.name, func() {
			body, err := json.Marshal(tc.request)
			require.NoError(suite.T(), err)

			req, err := http.NewRequest("POST", suite.server.URL+"/api/v1/users", bytes.NewBuffer(body))
			require.NoError(suite.T(), err)
			req.Header.Set("Content-Type", "application/json")

			resp, err := http.DefaultClient.Do(req)
			require.NoError(suite.T(), err)
			defer resp.Body.Close()

			assert.Equal(suite.T(), http.StatusBadRequest, resp.StatusCode)

			var errorResp map[string]interface{}
			err = json.NewDecoder(resp.Body).Decode(&errorResp)
			require.NoError(suite.T(), err)

			assert.Contains(suite.T(), errorResp["error"], tc.expectErr)
		})
	}
}

// TestGetUser tests retrieving a user by ID
func (suite *UserAPITestSuite) TestGetUser() {
	// First create a user
	createdUser := suite.createTestUser("test2@example.com", "Test User 2", "StrongP@ssw0rd123")

	// Get user by ID
	req, err := http.NewRequest("GET", suite.server.URL+"/api/v1/users/"+createdUser.ID, nil)
	require.NoError(suite.T(), err)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	// Assertions
	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var response dto.UserResponse
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)

	assert.Equal(suite.T(), createdUser.ID, response.ID)
	assert.Equal(suite.T(), createdUser.Email, response.Email)
	assert.Equal(suite.T(), createdUser.Name, response.Name)
}

// TestGetUser_NotFound tests retrieving a non-existent user
func (suite *UserAPITestSuite) TestGetUser_NotFound() {
	req, err := http.NewRequest("GET", suite.server.URL+"/api/v1/users/00000000-0000-0000-0000-000000000000", nil)
	require.NoError(suite.T(), err)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	// Assertions
	assert.Equal(suite.T(), http.StatusNotFound, resp.StatusCode)

	var errorResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&errorResp)
	require.NoError(suite.T(), err)

	assert.Equal(suite.T(), "User not found", errorResp["error"])
}

// TestListUsers tests retrieving a list of users
func (suite *UserAPITestSuite) TestListUsers() {
	// Create some test users
	suite.createTestUser("user1@example.com", "User One", "StrongP@ssw0rd123")
	suite.createTestUser("user2@example.com", "User Two", "StrongP@ssw0rd123")

	// List users
	req, err := http.NewRequest("GET", suite.server.URL+"/api/v1/users", nil)
	require.NoError(suite.T(), err)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	// Assertions
	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var response dto.UserListResponse
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)

	assert.Greater(suite.T(), len(response.Users), 0)
	assert.Greater(suite.T(), response.Total, int64(0))
}

// createTestUser is a helper to create a test user
func (suite *UserAPITestSuite) createTestUser(email, name, password string) *dto.UserResponse {
	reqBody := dto.CreateUserRequest{
		Email:    email,
		Name:     name,
		Password: password,
	}

	body, err := json.Marshal(reqBody)
	require.NoError(suite.T(), err)

	req, err := http.NewRequest("POST", suite.server.URL+"/api/v1/users", bytes.NewBuffer(body))
	require.NoError(suite.T(), err)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusCreated, resp.StatusCode)

	var response dto.UserResponse
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)

	return &response
}

// TestIntegrationSuite runs the integration test suite
func TestIntegrationSuite(t *testing.T) {
	suite.Run(t, new(UserAPITestSuite))
}