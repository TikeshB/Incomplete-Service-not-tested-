package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/user-service/internal/domain/model"
)

// UserService defines the interface for user business logic
type UserService interface {
	// RegisterUser registers a new user
	RegisterUser(ctx context.Context, email, username, password, firstName, lastName string) (*model.User, error)

	// AuthenticateUser authenticates a user and returns a JWT token
	AuthenticateUser(ctx context.Context, emailOrUsername, password string) (string, error)

	// GetUserByID retrieves a user by their ID
	GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error)

	// GetUserByEmail retrieves a user by their email
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)

	// GetUserByUsername retrieves a user by their username
	GetUserByUsername(ctx context.Context, username string) (*model.User, error)

	// UpdateUserProfile updates a user's profile information
	UpdateUserProfile(ctx context.Context, id uuid.UUID, firstName, lastName, bio, profilePicture string) (*model.User, error)

	// UpdateUserPassword updates a user's password
	UpdateUserPassword(ctx context.Context, id uuid.UUID, currentPassword, newPassword string) error

	// VerifyUser marks a user as verified
	VerifyUser(ctx context.Context, id uuid.UUID) error

	// DeactivateUser marks a user as inactive
	DeactivateUser(ctx context.Context, id uuid.UUID) error

	// ActivateUser marks a user as active
	ActivateUser(ctx context.Context, id uuid.UUID) error

	// SetUserRole updates a user's role
	SetUserRole(ctx context.Context, id uuid.UUID, role string) error

	// ListUsers retrieves users with pagination
	ListUsers(ctx context.Context, offset, limit int) ([]*model.User, int, error)

	// SearchUsers searches for users by name, email, or username
	SearchUsers(ctx context.Context, query string, offset, limit int) ([]*model.User, int, error)
}