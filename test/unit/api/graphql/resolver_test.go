package graphql_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/user-service/internal/api/graphql"
	"github.com/user-service/internal/domain/model"
	"go.uber.org/zap"
)

// Mock user service
type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) RegisterUser(ctx context.Context, email, username, password, firstName, lastName string) (string, error) {
	args := m.Called(ctx, email, username, password, firstName, lastName)
	return args.String(0), args.Error(1)
}

func (m *MockUserService) AuthenticateUser(ctx context.Context, emailOrUsername, password string) (string, error) {
	args := m.Called(ctx, emailOrUsername, password)
	return args.String(0), args.Error(1)
}

func (m *MockUserService) GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserService) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserService) GetUserByUsername(ctx context.Context, username string) (*model.User, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserService) UpdateUserProfile(ctx context.Context, id uuid.UUID, firstName, lastName, bio, profilePicture string) (*model.User, error) {
	args := m.Called(ctx, id, firstName, lastName, bio, profilePicture)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserService) UpdateUserPassword(ctx context.Context, id uuid.UUID, currentPassword, newPassword string) error {
	args := m.Called(ctx, id, currentPassword, newPassword)
	return args.Error(0)
}

func (m *MockUserService) VerifyUser(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserService) DeactivateUser(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserService) ActivateUser(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserService) SetUserRole(ctx context.Context, id uuid.UUID, role string) error {
	args := m.Called(ctx, id, role)
	return args.Error(0)
}

func (m *MockUserService) ListUsers(ctx context.Context, offset, limit int) ([]*model.User, int, error) {
	args := m.Called(ctx, offset, limit)
	return args.Get(0).([]*model.User), args.Int(1), args.Error(2)
}

func (m *MockUserService) SearchUsers(ctx context.Context, query string, offset, limit int) ([]*model.User, int, error) {
	args := m.Called(ctx, query, offset, limit)
	return args.Get(0).([]*model.User), args.Int(1), args.Error(2)
}

// Mock auth service
type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) GenerateToken(userID uuid.UUID, username, email, role string) (string, error) {
	args := m.Called(userID, username, email, role)
	return args.String(0), args.Error(1)
}

func (m *MockAuthService) ValidateToken(tokenString string) (uuid.UUID, string, string, string, error) {
	args := m.Called(tokenString)
	return args.Get(0).(uuid.UUID), args.String(1), args.String(2), args.String(3), args.Error(4)
}

// Tests
func TestRegisterUserResolver(t *testing.T) {
	// Setup
	mockUserService := new(MockUserService)
	mockAuthService := new(MockAuthService)
	logger, _ := zap.NewDevelopment()

	resolver := graphql.NewResolver(mockUserService, mockAuthService, logger)

	// Test case: Valid registration
	ctx := context.Background()

	input := graphql.RegisterUserInput{
		Email:     "test@example.com",
		Username:  "testuser",
		Password:  "password123",
		FirstName: "Test",
		LastName:  "User",
	}

	// Mock the service call
	token := "jwt-token"
	userID := uuid.New()
	user := &model.User{
		ID:        userID,
		Email:     "test@example.com",
		Username:  "testuser",
		FirstName: "Test",
		LastName:  "User",
	}

	mockUserService.On("RegisterUser", ctx, input.Email, input.Username, input.Password, input.FirstName, input.LastName).Return(token, nil).Once()
	mockUserService.On("GetUserByEmail", ctx, input.Email).Return(user, nil).Once()

	// Call the resolver
	response, err := resolver.Mutation().RegisterUser(ctx, input)

	// Assertions
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, token, response.Token)
	assert.Equal(t, userID.String(), response.User.ID)
	assert.Equal(t, input.Email, response.User.Email)
	assert.Equal(t, input.Username, response.User.Username)

	// Test case: Service error
	mockUserService.On("RegisterUser", ctx, input.Email, input.Username, input.Password, input.FirstName, input.LastName).Return("", errors.New("email already exists")).Once()

	response, err = resolver.Mutation().RegisterUser(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, response)

	mockUserService.AssertExpectations(t)
	mockAuthService.AssertExpectations(t)
}

func TestLoginResolver(t *testing.T) {
	// Setup
	mockUserService := new(MockUserService)
	mockAuthService := new(MockAuthService)
	logger, _ := zap.NewDevelopment()

	resolver := graphql.NewResolver(mockUserService, mockAuthService, logger)

	// Test case: Valid login
	ctx := context.Background()

	input := graphql.LoginInput{
		EmailOrUsername: "test@example.com",
		Password:        "password123",
	}

	// Mock the service calls
	token := "jwt-token"
	userID := uuid.New()
	user := &model.User{
		ID:       userID,
		Email:    "test@example.com",
		Username: "testuser",
	}

	mockUserService.On("AuthenticateUser", ctx, input.EmailOrUsername, input.Password).Return(token, nil).Once()
	mockUserService.On("GetUserByEmail", ctx, input.EmailOrUsername).Return(user, nil).Once()

	// Call the resolver
	response, err := resolver.Mutation().Login(ctx, input)

	// Assertions
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, token, response.Token)
	assert.Equal(t, userID.String(), response.User.ID)
	assert.Equal(t, user.Email, response.User.Email)
	assert.Equal(t, user.Username, response.User.Username)

	// Test case: Invalid credentials
	mockUserService.On("AuthenticateUser", ctx, input.EmailOrUsername, input.Password).Return("", errors.New("invalid credentials")).Once()

	response, err = resolver.Mutation().Login(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, response)

	mockUserService.AssertExpectations(t)
	mockAuthService.AssertExpectations(t)
}

func TestMeResolver(t *testing.T) {
	// Setup
	mockUserService := new(MockUserService)
	mockAuthService := new(MockAuthService)
	logger, _ := zap.NewDevelopment()

	resolver := graphql.NewResolver(mockUserService, mockAuthService, logger)

	// Test case: Authenticated user
	userID := uuid.New()
	user := &model.User{
		ID:       userID,
		Email:    "test@example.com",
		Username: "testuser",
	}

	// Create a context with user ID
	ctx := context.WithValue(context.Background(), "user_id", userID)

	mockUserService.On("GetUserByID", ctx, userID).Return(user, nil).Once()

	// Call the resolver
	response, err := resolver.Query().Me(ctx)

	// Assertions
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, userID.String(), response.ID)
	assert.Equal(t, user.Email, response.Email)
	assert.Equal(t, user.Username, response.Username)

	// Test case: No user ID in context
	ctx = context.Background()

	response, err = resolver.Query().Me(ctx)

	assert.Error(t, err)
	assert.Nil(t, response)

	mockUserService.AssertExpectations(t)
	mockAuthService.AssertExpectations(t)
}

func TestUserResolver(t *testing.T) {
	// Setup
	mockUserService := new(MockUserService)
	mockAuthService := new(MockAuthService)
	logger, _ := zap.NewDevelopment()

	resolver := graphql.NewResolver(mockUserService, mockAuthService, logger)

	// Test case: Valid user ID
	ctx := context.Background()
	userID := uuid.New()
	user := &model.User{
		ID:       userID,
		Email:    "test@example.com",
		Username: "testuser",
	}

	mockUserService.On("GetUserByID", ctx, userID).Return(user, nil).Once()

	// Call the resolver
	response, err := resolver.Query().User(ctx, userID.String())

	// Assertions
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, userID.String(), response.ID)
	assert.Equal(t, user.Email, response.Email)
	assert.Equal(t, user.Username, response.Username)

	// Test case: Invalid user ID
	response, err = resolver.Query().User(ctx, "invalid-uuid")

	assert.Error(t, err)
	assert.Nil(t, response)

	// Test case: User not found
	validID := uuid.New()
	mockUserService.On("GetUserByID", ctx, validID).Return(nil, errors.New("user not found")).Once()

	response, err = resolver.Query().User(ctx, validID.String())

	assert.Error(t, err)
	assert.Nil(t, response)

	mockUserService.AssertExpectations(t)
	mockAuthService.AssertExpectations(t)
}

func TestUpdateProfileResolver(t *testing.T) {
	// Setup
	mockUserService := new(MockUserService)
	mockAuthService := new(MockAuthService)
	logger, _ := zap.NewDevelopment()

	resolver := graphql.NewResolver(mockUserService, mockAuthService, logger)

	// Test case: Valid profile update
	userID := uuid.New()

	// Create a context with user ID
	ctx := context.WithValue(context.Background(), "user_id", userID)

	input := graphql.UpdateProfileInput{
		FirstName:      "Updated",
		LastName:       "User",
		Bio:            "New bio",
		ProfilePicture: "new-profile.jpg",
	}

	updatedUser := &model.User{
		ID:             userID,
		Email:          "test@example.com",
		Username:       "testuser",
		FirstName:      "Updated",
		LastName:       "User",
		Bio:            "New bio",
		ProfilePicture: "new-profile.jpg",
	}

	mockUserService.On("UpdateUserProfile", ctx, userID, input.FirstName, input.LastName, input.Bio, input.ProfilePicture).Return(updatedUser, nil).Once()

	// Call the resolver
	response, err := resolver.Mutation().UpdateProfile(ctx, input)

	// Assertions
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, userID.String(), response.ID)
	assert.Equal(t, input.FirstName, response.FirstName)
	assert.Equal(t, input.LastName, response.LastName)
	assert.Equal(t, input.Bio, response.Bio)
	assert.Equal(t, input.ProfilePicture, response.ProfilePicture)

	// Test case: No user ID in context
	ctx = context.Background()

	response, err = resolver.Mutation().UpdateProfile(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, response)

	mockUserService.AssertExpectations(t)
	mockAuthService.AssertExpectations(t)
}