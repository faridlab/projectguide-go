package usecase

import (
	"context"
	"fmt"
	"math"

	"github.com/projectguide/go/internal/application/dto"
	"github.com/projectguide/go/internal/domain/repository"
)

// ListUsersUseCase handles retrieving a list of users
type ListUsersUseCase struct {
	userRepo repository.UserRepository
}

// NewListUsersUseCase creates a new ListUsersUseCase
func NewListUsersUseCase(userRepo repository.UserRepository) *ListUsersUseCase {
	return &ListUsersUseCase{
		userRepo: userRepo,
	}
}

// ListUsersRequest represents the request parameters for listing users
type ListUsersRequest struct {
	Page    int `json:"page" validate:"omitempty,min=1"`
	PerPage int `json:"per_page" validate:"omitempty,min=1,max=100"`
}

// Execute retrieves a list of users with pagination
func (uc *ListUsersUseCase) Execute(ctx context.Context, req ListUsersRequest) (*dto.UserListResponse, error) {
	// Set default values
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PerPage <= 0 {
		req.PerPage = 10
	}

	// Calculate offset
	offset := (req.Page - 1) * req.PerPage

	// Get total count
	total, err := uc.userRepo.Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to count users: %w", err)
	}

	// Get users
	users, err := uc.userRepo.List(ctx, req.PerPage, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	// Calculate total pages
	totalPages := int(math.Ceil(float64(total) / float64(req.PerPage)))

	// Build response
	response := &dto.UserListResponse{
		Users:      dto.ToUserResponses(users),
		Total:      total,
		Page:       req.Page,
		PerPage:    req.PerPage,
		TotalPages: totalPages,
	}

	return response, nil
}