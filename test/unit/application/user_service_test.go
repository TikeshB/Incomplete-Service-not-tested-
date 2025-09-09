package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/user-service/internal/application"
	"github.com/user-service/internal/domain/model"
)

// Mock repositories and services
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepository) List(ctx context.Context, offset, limit int) ([]*model.User, int, error) {
	args := m.Called(ctx, offset, limit)
	return args.Get(0).([]*model.User), args.Int(1), args.Error(2)
}

func (m *MockUserRepository) Search(ctx context.Context, query string, offset, limit int) ([]*model.User, int, error) {
	args := m.Called(ctx, query, offset, limit)
	return args.Get(0).([]*model.User), args.Int(1), args.Error(2)
}

type MockJWTService struct {
	mock.Mock
}

func (m *MockJWTService) GenerateToken(userID uuid.UUID, username, email, role string) (string, error) {
	args := m.Called(userID, username, email, role)
	return args.String(0), args.Error(1)
}

func (m *MockJWTService) ValidateToken(tokenString string) (uuid.UUID, string, string, string, error) {
	args := m.Called(tokenString)
	return args.Get(0).(uuid.UUID), args.String(1), args.String(2), args.String(3), args.Error(4)
}

type MockCacheService struct {
	mock.Mock
}

func (m *MockCacheService) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	args := m.Called(ctx, key, value, expiration)
	return args.Error(0)
}

func (m *MockCacheService) Get(ctx context.Context, key string, dest interface{}) error {
	args := m.Called(ctx, key, dest)
	return args.Error(0)
}

func (m *MockCacheService) Delete(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

func (m *MockCacheService) Close() error {
	args := m.Called()
	return args.Error(0)
}

// Tests
func TestRegisterUser(t *testing.T) {
	// Setup
	mockRepo := new(MockUserRepository)
	mockJWT := new(MockJWTService)
	mockCache := new(MockCacheService)

	userService := application.NewUserService(mockRepo, mockJWT, mockCache, nil)

	ctx := context.Background()
	email := "test@example.com"
	username := "testuser"
	password := "password123"
	firstName := "Test"
	lastName := "User"

	// Test case: Email already exists
	mockRepo.On("GetByEmail", ctx, email).Return(&model.User{}, nil).Once()

	_, err := userService.RegisterUser(ctx, email, username, password, firstName, lastName)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "email already exists")

	// Test case: Username already exists
	mockRepo.On("GetByEmail", ctx, email).Return(nil, errors.New("not found")).Once()
	mockRepo.On("GetByUsername", ctx, username).Return(&model.User{}, nil).Once()

	_, err = userService.RegisterUser(ctx, email, username, password, firstName, lastName)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "username already exists")

	// Test case: Successful registration
	mockRepo.On("GetByEmail", ctx, email).Return(nil, errors.New("not found")).Once()
	mockRepo.On("GetByUsername", ctx, username).Return(nil, errors.New("not found")).Once()
	mockRepo.On("Create", ctx, mock.AnythingOfType("*model.User")).Return(nil).Once()

	token := "jwt-token"
	mockJWT.On("GenerateToken", mock.AnythingOfType("uuid.UUID"), username, email, "user").Return(token, nil).Once()

	resultToken, err := userService.RegisterUser(ctx, email, username, password, firstName, lastName)
	assert.NoError(t, err)
	assert.Equal(t, token, resultToken)

	mockRepo.AssertExpectations(t)
	mockJWT.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}

func TestAuthenticateUser(t *testing.T) {
	// Setup
	mockRepo := new(MockUserRepository)
	mockJWT := new(MockJWTService)
	mockCache := new(MockCacheService)

	userService := application.NewUserService(mockRepo, mockJWT, mockCache, nil)

	ctx := context.Background()
	email := "test@example.com"
	username := "testuser"
	password := "password123"
	hashedPassword := "$2a$10$abcdefghijklmnopqrstuvwxyz"

	user := &model.User{
		ID:           uuid.New(),
		Email:        email,
		Username:     username,
		PasswordHash: hashedPassword,
		Role:         "user",
	}

	// Test case: User not found by email or username
	mockRepo.On("GetByEmail", ctx, email).Return(nil, errors.New("not found")).Once()
	mockRepo.On("GetByUsername", ctx, email).Return(nil, errors.New("not found")).Once()

	_, err := userService.AuthenticateUser(ctx, email, password)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid credentials")

	// Test case: Incorrect password
	mockRepo.On("GetByEmail", ctx, email).Return(user, nil).Once()

	// Mock the password check to fail
	_, err = userService.AuthenticateUser(ctx, email, "wrongpassword")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid credentials")

	// Test case: Successful authentication
	// This would require mocking the bcrypt.CompareHashAndPassword function which is difficult
	// In a real test, you might use a test helper or dependency injection for the password checking

	mockRepo.AssertExpectations(t)
	mockJWT.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}

func TestGetUserByID(t *testing.T) {
	// Setup
	mockRepo := new(MockUserRepository)
	mockJWT := new(MockJWTService)
	mockCache := new(MockCacheService)

	userService := application.NewUserService(mockRepo, mockJWT, mockCache, nil)

	ctx := context.Background()
	userID := uuid.New()

	user := &model.User{
		ID:       userID,
		Email:    "test@example.com",
		Username: "testuser",
	}

	// Test case: User found in cache
	mockCache.On("Get", ctx, "user:"+userID.String(), mock.AnythingOfType("*model.User")).Run(func(args mock.Arguments) {
		arg := args.Get(2).(*model.User)
		*arg = *user
	}).Return(nil).Once()

	result, err := userService.GetUserByID(ctx, userID)
	assert.NoError(t, err)
	assert.Equal(t, user, result)

	// Test case: User not in cache but found in repository
	mockCache.On("Get", ctx, "user:"+userID.String(), mock.AnythingOfType("*model.User")).Return(errors.New("not found")).Once()
	mockRepo.On("GetByID", ctx, userID).Return(user, nil).Once()
	mockCache.On("Set", ctx, "user:"+userID.String(), user, time.Hour).Return(nil).Once()

	result, err = userService.GetUserByID(ctx, userID)
	assert.NoError(t, err)
	assert.Equal(t, user, result)

	// Test case: User not found
	mockCache.On("Get", ctx, "user:"+userID.String(), mock.AnythingOfType("*model.User")).Return(errors.New("not found")).Once()
	mockRepo.On("GetByID", ctx, userID).Return(nil, errors.New("not found")).Once()

	result, err = userService.GetUserByID(ctx, userID)
	assert.Error(t, err)
	assert.Nil(t, result)

	mockRepo.AssertExpectations(t)
	mockJWT.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}

func TestUpdateUserProfile(t *testing.T) {
	// Setup
	mockRepo := new(MockUserRepository)
	mockJWT := new(MockJWTService)
	mockCache := new(MockCacheService)

	userService := application.NewUserService(mockRepo, mockJWT, mockCache, nil)

	ctx := context.Background()
	userID := uuid.New()

	user := &model.User{
		ID:       userID,
		Email:    "test@example.com",
		Username: "testuser",
	}

	// Test case: User not found
	mockRepo.On("GetByID", ctx, userID).Return(nil, errors.New("not found")).Once()

	_, err := userService.UpdateUserProfile(ctx, userID, "New", "User", "Bio", "profile.jpg")
	assert.Error(t, err)

	// Test case: Successful update
	mockRepo.On("GetByID", ctx, userID).Return(user, nil).Once()
	mockRepo.On("Update", ctx, mock.AnythingOfType("*model.User")).Return(nil).Once()
	mockCache.On("Delete", ctx, "user:"+userID.String()).Return(nil).Once()

	updatedUser, err := userService.UpdateUserProfile(ctx, userID, "New", "User", "Bio", "profile.jpg")
	assert.NoError(t, err)
	assert.Equal(t, "New", updatedUser.FirstName)
	assert.Equal(t, "User", updatedUser.LastName)
	assert.Equal(t, "Bio", updatedUser.Bio)
	assert.Equal(t, "profile.jpg", updatedUser.ProfilePicture)

	mockRepo.AssertExpectations(t)
	mockJWT.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}