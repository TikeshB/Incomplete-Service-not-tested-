package graphql

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/user-service/internal/domain/service"
	"github.com/user-service/internal/infrastructure/auth"
)

// Resolver is the resolver for GraphQL queries and mutations
type Resolver struct {
	userService service.UserService
	authService *auth.JWTService
	logger      *zap.Logger
}

// Query returns the query resolver
func (r *Resolver) Query() QueryResolver {
	return &queryResolver{r}
}

// Mutation returns the mutation resolver
func (r *Resolver) Mutation() MutationResolver {
	return &mutationResolver{r}
}

// queryResolver implements the QueryResolver interface
type queryResolver struct{ *Resolver }

// Me returns the current authenticated user
func (r *queryResolver) Me(ctx context.Context) (*User, error) {
	// Get user ID from context
	userID, ok := ctx.Value("user_id").(uuid.UUID)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	// Get user from service
	user, err := r.userService.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Convert to GraphQL user
	return mapDomainUserToGraphQL(user), nil
}

// User returns a user by ID
func (r *queryResolver) User(ctx context.Context, id uuid.UUID) (*User, error) {
	// Get user from service
	user, err := r.userService.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Convert to GraphQL user
	return mapDomainUserToGraphQL(user), nil
}

// UserByUsername returns a user by username
func (r *queryResolver) UserByUsername(ctx context.Context, username string) (*User, error) {
	// Get user from service
	user, err := r.userService.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	// Convert to GraphQL user
	return mapDomainUserToGraphQL(user), nil
}

// Users returns a list of users with pagination
func (r *queryResolver) Users(ctx context.Context, offset *int, limit *int) (*UserConnection, error) {
	// Set default values
	offsetVal := 0
	if offset != nil {
		offsetVal = *offset
	}

	limitVal := 10
	if limit != nil {
		limitVal = *limit
	}

	// Get users from service
	users, totalCount, err := r.userService.ListUsers(ctx, offsetVal, limitVal)
	if err != nil {
		return nil, err
	}

	// Convert to GraphQL users
	gqlUsers := make([]*User, len(users))
	for i, user := range users {
		gqlUsers[i] = mapDomainUserToGraphQL(user)
	}

	return &UserConnection{
		Users:      gqlUsers,
		TotalCount: totalCount,
	}, nil
}

// SearchUsers searches for users
func (r *queryResolver) SearchUsers(ctx context.Context, query string, offset *int, limit *int) (*UserConnection, error) {
	// Set default values
	offsetVal := 0
	if offset != nil {
		offsetVal = *offset
	}

	limitVal := 10
	if limit != nil {
		limitVal = *limit
	}

	// Search users
	users, totalCount, err := r.userService.SearchUsers(ctx, query, offsetVal, limitVal)
	if err != nil {
		return nil, err
	}

	// Convert to GraphQL users
	gqlUsers := make([]*User, len(users))
	for i, user := range users {
		gqlUsers[i] = mapDomainUserToGraphQL(user)
	}

	return &UserConnection{
		Users:      gqlUsers,
		TotalCount: totalCount,
	}, nil
}

// mutationResolver implements the MutationResolver interface
type mutationResolver struct{ *Resolver }

// RegisterUser registers a new user
func (r *mutationResolver) RegisterUser(ctx context.Context, input RegisterUserInput) (*User, error) {
	// Register user
	user, err := r.userService.RegisterUser(
		ctx,
		input.Email,
		input.Username,
		input.Password,
		input.FirstName,
		input.LastName,
	)
	if err != nil {
		return nil, err
	}

	// Convert to GraphQL user
	return mapDomainUserToGraphQL(user), nil
}

// Login authenticates a user
func (r *mutationResolver) Login(ctx context.Context, input LoginInput) (*AuthResponse, error) {
	// Authenticate user
	token, err := r.userService.AuthenticateUser(ctx, input.EmailOrUsername, input.Password)
	if err != nil {
		return nil, err
	}

	// Get user
	user, err := r.userService.GetUserByEmail(ctx, input.EmailOrUsername)
	if err != nil {
		// Try by username
		user, err = r.userService.GetUserByUsername(ctx, input.EmailOrUsername)
		if err != nil {
			return nil, err
		}
	}

	// Convert to GraphQL user
	gqlUser := mapDomainUserToGraphQL(user)

	return &AuthResponse{
		Token: token,
		User:  gqlUser,
	}, nil
}

// UpdateProfile updates a user's profile
func (r *mutationResolver) UpdateProfile(ctx context.Context, input UpdateProfileInput) (*User, error) {
	// Get user ID from context
	userID, ok := ctx.Value("user_id").(uuid.UUID)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	// Update profile
	user, err := r.userService.UpdateUserProfile(
		ctx,
		userID,
		input.FirstName,
		input.LastName,
		input.Bio,
		input.ProfilePicture,
	)
	if err != nil {
		return nil, err
	}

	// Convert to GraphQL user
	return mapDomainUserToGraphQL(user), nil
}

// UpdatePassword updates a user's password
func (r *mutationResolver) UpdatePassword(ctx context.Context, input UpdatePasswordInput) (bool, error) {
	// Get user ID from context
	userID, ok := ctx.Value("user_id").(uuid.UUID)
	if !ok {
		return false, errors.New("unauthorized")
	}

	// Update password
	err := r.userService.UpdateUserPassword(ctx, userID, input.CurrentPassword, input.NewPassword)
	if err != nil {
		return false, err
	}

	return true, nil
}

// VerifyUser marks a user as verified
func (r *mutationResolver) VerifyUser(ctx context.Context, id uuid.UUID) (bool, error) {
	// Check if user is admin
	role, ok := ctx.Value("role").(string)
	if !ok || role != "admin" {
		return false, errors.New("unauthorized: admin role required")
	}

	// Verify user
	err := r.userService.VerifyUser(ctx, id)
	if err != nil {
		return false, err
	}

	return true, nil
}

// DeactivateUser marks a user as inactive
func (r *mutationResolver) DeactivateUser(ctx context.Context, id uuid.UUID) (bool, error) {
	// Check if user is admin
	role, ok := ctx.Value("role").(string)
	if !ok || role != "admin" {
		return false, errors.New("unauthorized: admin role required")
	}

	// Deactivate user
	err := r.userService.DeactivateUser(ctx, id)
	if err != nil {
		return false, err
	}

	return true, nil
}

// ActivateUser marks a user as active
func (r *mutationResolver) ActivateUser(ctx context.Context, id uuid.UUID) (bool, error) {
	// Check if user is admin
	role, ok := ctx.Value("role").(string)
	if !ok || role != "admin" {
		return false, errors.New("unauthorized: admin role required")
	}

	// Activate user
	err := r.userService.ActivateUser(ctx, id)
	if err != nil {
		return false, err
	}

	return true, nil
}

// SetUserRole updates a user's role
func (r *mutationResolver) SetUserRole(ctx context.Context, id uuid.UUID, role string) (bool, error) {
	// Check if user is admin
	userRole, ok := ctx.Value("role").(string)
	if !ok || userRole != "admin" {
		return false, errors.New("unauthorized: admin role required")
	}

	// Set user role
	err := r.userService.SetUserRole(ctx, id, role)
	if err != nil {
		return false, err
	}

	return true, nil
}

// Helper function to map domain user to GraphQL user
func mapDomainUserToGraphQL(user *model.User) *User {
	return &User{
		ID:             user.ID,
		Email:          user.Email,
		Username:       user.Username,
		FirstName:      user.FirstName,
		LastName:       user.LastName,
		ProfilePicture: user.ProfilePicture,
		Bio:            user.Bio,
		Verified:       user.Verified,
		Active:         user.Active,
		Role:           user.Role,
		CreatedAt:      user.CreatedAt,
		UpdatedAt:      user.UpdatedAt,
		LastLoginAt:    user.LastLoginAt,
	}
}