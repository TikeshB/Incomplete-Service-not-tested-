package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/user-service/internal/domain/model"
	"github.com/user-service/internal/domain/repository"
	"github.com/user-service/internal/infrastructure/auth"
	"github.com/user-service/internal/infrastructure/cache"
)

// UserServiceImpl implements the UserService interface
type UserServiceImpl struct {
	userRepo    repository.UserRepository
	cache       *cache.RedisClient
	authService *auth.JWTService
	logger      *zap.Logger
}

// NewUserService creates a new UserService instance
func NewUserService(
	userRepo repository.UserRepository,
	cache *cache.RedisClient,
	authService *auth.JWTService,
	logger *zap.Logger,
) *UserServiceImpl {
	return &UserServiceImpl{
		userRepo:    userRepo,
		cache:       cache,
		authService: authService,
		logger:      logger,
	}
}

// RegisterUser registers a new user
func (s *UserServiceImpl) RegisterUser(ctx context.Context, email, username, password, firstName, lastName string) (*model.User, error) {
	// Check if email already exists
	existingUser, err := s.userRepo.GetByEmail(ctx, email)
	if err == nil && existingUser != nil {
		return nil, errors.New("email already in use")
	}

	// Check if username already exists
	existingUser, err = s.userRepo.GetByUsername(ctx, username)
	if err == nil && existingUser != nil {
		return nil, errors.New("username already in use")
	}

	// Create new user
	user, err := model.NewUser(email, username, password, firstName, lastName)
	if err != nil {
		s.logger.Error("Failed to create user", zap.Error(err))
		return nil, err
	}

	// Save user to database
	if err := s.userRepo.Create(ctx, user); err != nil {
		s.logger.Error("Failed to save user", zap.Error(err))
		return nil, err
	}

	return user, nil
}

// AuthenticateUser authenticates a user and returns a JWT token
func (s *UserServiceImpl) AuthenticateUser(ctx context.Context, emailOrUsername, password string) (string, error) {
	// Try to find user by email
	user, err := s.userRepo.GetByEmail(ctx, emailOrUsername)
	if err != nil {
		// Try to find user by username
		user, err = s.userRepo.GetByUsername(ctx, emailOrUsername)
		if err != nil {
			return "", errors.New("invalid credentials")
		}
	}

	// Check if user is active
	if !user.Active {
		return "", errors.New("account is deactivated")
	}

	// Verify password
	if !user.CheckPassword(password) {
		return "", errors.New("invalid credentials")
	}

	// Update last login time
	user.RecordLogin()
	if err := s.userRepo.Update(ctx, user); err != nil {
		s.logger.Error("Failed to update last login time", zap.Error(err))
	}

	// Generate JWT token
	token, err := s.authService.GenerateToken(user.ID, user.Username, user.Email, user.Role)
	if err != nil {
		s.logger.Error("Failed to generate token", zap.Error(err))
		return "", err
	}

	return token, nil
}

// GetUserByID retrieves a user by their ID
func (s *UserServiceImpl) GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	// Try to get user from cache
	var user model.User
	cacheKey := fmt.Sprintf("user:%s", id.String())

	err := s.cache.Get(ctx, cacheKey, &user)
	if err == nil {
		return &user, nil
	}

	// Get user from database
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Cache user for future requests
	s.cache.Set(ctx, cacheKey, user, 15*time.Minute)

	return user, nil
}

// GetUserByEmail retrieves a user by their email
func (s *UserServiceImpl) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	return s.userRepo.GetByEmail(ctx, email)
}

// GetUserByUsername retrieves a user by their username
func (s *UserServiceImpl) GetUserByUsername(ctx context.Context, username string) (*model.User, error) {
	return s.userRepo.GetByUsername(ctx, username)
}

// UpdateUserProfile updates a user's profile information
func (s *UserServiceImpl) UpdateUserProfile(ctx context.Context, id uuid.UUID, firstName, lastName, bio, profilePicture string) (*model.User, error) {
	// Get user from database
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Update profile
	user.UpdateProfile(firstName, lastName, bio, profilePicture)

	// Save changes
	if err := s.userRepo.Update(ctx, user); err != nil {
		s.logger.Error("Failed to update user profile", zap.Error(err))
		return nil, err
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("user:%s", id.String())
	s.cache.Delete(ctx, cacheKey)

	return user, nil
}

// UpdateUserPassword updates a user's password
func (s *UserServiceImpl) UpdateUserPassword(ctx context.Context, id uuid.UUID, currentPassword, newPassword string) error {
	// Get user from database
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Verify current password
	if !user.CheckPassword(currentPassword) {
		return errors.New("current password is incorrect")
	}

	// Update password
	if err := user.UpdatePassword(newPassword); err != nil {
		s.logger.Error("Failed to hash new password", zap.Error(err))
		return err
	}

	// Save changes
	if err := s.userRepo.Update(ctx, user); err != nil {
		s.logger.Error("Failed to update user password", zap.Error(err))
		return err
	}

	return nil
}

// VerifyUser marks a user as verified
func (s *UserServiceImpl) VerifyUser(ctx context.Context, id uuid.UUID) error {
	// Get user from database
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Mark as verified
	user.VerifyUser()

	// Save changes
	if err := s.userRepo.Update(ctx, user); err != nil {
		s.logger.Error("Failed to verify user", zap.Error(err))
		return err
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("user:%s", id.String())
	s.cache.Delete(ctx, cacheKey)

	return nil
}

// DeactivateUser marks a user as inactive
func (s *UserServiceImpl) DeactivateUser(ctx context.Context, id uuid.UUID) error {
	// Get user from database
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Mark as inactive
	user.DeactivateUser()

	// Save changes
	if err := s.userRepo.Update(ctx, user); err != nil {
		s.logger.Error("Failed to deactivate user", zap.Error(err))
		return err
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("user:%s", id.String())
	s.cache.Delete(ctx, cacheKey)

	return nil
}

// ActivateUser marks a user as active
func (s *UserServiceImpl) ActivateUser(ctx context.Context, id uuid.UUID) error {
	// Get user from database
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Mark as active
	user.ActivateUser()

	// Save changes
	if err := s.userRepo.Update(ctx, user); err != nil {
		s.logger.Error("Failed to activate user", zap.Error(err))
		return err
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("user:%s", id.String())
	s.cache.Delete(ctx, cacheKey)

	return nil
}

// SetUserRole updates a user's role
func (s *UserServiceImpl) SetUserRole(ctx context.Context, id uuid.UUID, role string) error {
	// Get user from database
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Update role
	user.SetRole(role)

	// Save changes
	if err := s.userRepo.Update(ctx, user); err != nil {
		s.logger.Error("Failed to update user role", zap.Error(err))
		return err
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("user:%s", id.String())
	s.cache.Delete(ctx, cacheKey)

	return nil
}

// ListUsers retrieves users with pagination
func (s *UserServiceImpl) ListUsers(ctx context.Context, offset, limit int) ([]*model.User, int, error) {
	return s.userRepo.List(ctx, offset, limit)
}

// SearchUsers searches for users by name, email, or username
func (s *UserServiceImpl) SearchUsers(ctx context.Context, query string, offset, limit int) ([]*model.User, int, error) {
	return s.userRepo.Search(ctx, query, offset, limit)
}