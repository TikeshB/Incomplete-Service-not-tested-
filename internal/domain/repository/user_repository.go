package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/user-service/internal/domain/model"
)

// UserRepository defines the interface for user data access
type UserRepository interface {
	// Create adds a new user to the repository
	Create(ctx context.Context, user *model.User) error

	// GetByID retrieves a user by their ID
	GetByID(ctx context.Context, id uuid.UUID) (*model.User, error)

	// GetByEmail retrieves a user by their email address
	GetByEmail(ctx context.Context, email string) (*model.User, error)

	// GetByUsername retrieves a user by their username
	GetByUsername(ctx context.Context, username string) (*model.User, error)

	// Update updates an existing user in the repository
	Update(ctx context.Context, user *model.User) error

	// Delete removes a user from the repository
	Delete(ctx context.Context, id uuid.UUID) error

	// List retrieves users with pagination
	List(ctx context.Context, offset, limit int) ([]*model.User, int, error)

	// Search searches for users by name, email, or username
	Search(ctx context.Context, query string, offset, limit int) ([]*model.User, int, error)
}