package rest_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/user-service/internal/api/rest"
	"github.com/user-service/internal/domain/model"
	"github.com/user-service/internal/domain/service"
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
func TestRegisterHandler(t *testing.T) {
	// Setup
	mockUserService := new(MockUserService)
	mockAuthService := new(MockAuthService)
	logger, _ := zap.NewDevelopment()

	handler := rest.NewHandler(mockUserService, mockAuthService, logger)

	// Test case: Valid registration
	reqBody := map[string]interface{}{
		"email":      "test@example.com",
		"username":   "testuser",
		"password":   "password123",
		"first_name": "Test",
		"last_name":  "User",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/v1/users/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	// Mock the service call
	token := "jwt-token"
	mockUserService.On("RegisterUser", mock.Anything, "test@example.com", "testuser", "password123", "Test", "User").Return(token, nil).Once()

	// Call the handler
	handler.Register(rr, req)

	// Assertions
	assert.Equal(t, http.StatusCreated, rr.Code)

	var response map[string]interface{}
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, token, response["token"])

	// Test case: Invalid request body
	req = httptest.NewRequest("POST", "/api/v1/users/register", bytes.NewBuffer([]byte(`{invalid json}`))
	rr = httptest.NewRecorder()

	handler.Register(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)

	// Test case: Service error
	body, _ = json.Marshal(reqBody)
	req = httptest.NewRequest("POST", "/api/v1/users/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr = httptest.NewRecorder()

	mockUserService.On("RegisterUser", mock.Anything, "test@example.com", "testuser", "password123", "Test", "User").Return("", errors.New("email already exists")).Once()

	handler.Register(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)

	mockUserService.AssertExpectations(t)
	mockAuthService.AssertExpectations(t)
}

func TestLoginHandler(t *testing.T) {
	// Setup
	mockUserService := new(MockUserService)
	mockAuthService := new(MockAuthService)
	logger, _ := zap.NewDevelopment()

	handler := rest.NewHandler(mockUserService, mockAuthService, logger)

	// Test case: Valid login
	reqBody := map[string]interface{}{
		"email_or_username": "test@example.com",
		"password":         "password123",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/v1/users/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	// Mock the service calls
	token := "jwt-token"
	mockUserService.On("AuthenticateUser", mock.Anything, "test@example.com", "password123").Return(token, nil).Once()

	userID := uuid.New()
	user := &model.User{
		ID:       userID,
		Email:    "test@example.com",
		Username: "testuser",
	}

	mockUserService.On("GetUserByEmail", mock.Anything, "test@example.com").Return(user, nil).Once()

	// Call the handler
	handler.Login(rr, req)

	// Assertions
	assert.Equal(t, http.StatusOK, rr.Code)

	var response map[string]interface{}
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, token, response["token"])

	// Test case: Invalid credentials
	body, _ = json.Marshal(reqBody)
	req = httptest.NewRequest("POST", "/api/v1/users/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr = httptest.NewRecorder()

	mockUserService.On("AuthenticateUser", mock.Anything, "test@example.com", "password123").Return("", errors.New("invalid credentials")).Once()

	handler.Login(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code)

	mockUserService.AssertExpectations(t)
	mockAuthService.AssertExpectations(t)
}

func TestGetCurrentUserHandler(t *testing.T) {
	// Setup
	mockUserService := new(MockUserService)
	mockAuthService := new(MockAuthService)
	logger, _ := zap.NewDevelopment()

	handler := rest.NewHandler(mockUserService, mockAuthService, logger)

	// Test case: Valid request with authenticated user
	req := httptest.NewRequest("GET", "/api/v1/users/me", nil)
	rr := httptest.NewRecorder()

	userID := uuid.New()
	user := &model.User{
		ID:       userID,
		Email:    "test@example.com",
		Username: "testuser",
	}

	// Create a context with user ID
	ctx := context.WithValue(req.Context(), "user_id", userID)
	req = req.WithContext(ctx)

	mockUserService.On("GetUserByID", mock.Anything, userID).Return(user, nil).Once()

	// Call the handler
	handler.GetCurrentUser(rr, req)

	// Assertions
	assert.Equal(t, http.StatusOK, rr.Code)

	var response model.User
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, userID, response.ID)

	// Test case: No user ID in context
	req = httptest.NewRequest("GET", "/api/v1/users/me", nil)
	rr = httptest.NewRecorder()

	handler.GetCurrentUser(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code)

	mockUserService.AssertExpectations(t)
	mockAuthService.AssertExpectations(t)
}

func TestUpdateProfileHandler(t *testing.T) {
	// Setup
	mockUserService := new(MockUserService)
	mockAuthService := new(MockAuthService)
	logger, _ := zap.NewDevelopment()

	handler := rest.NewHandler(mockUserService, mockAuthService, logger)

	// Test case: Valid profile update
	reqBody := map[string]interface{}{
		"first_name":      "Updated",
		"last_name":       "User",
		"bio":             "New bio",
		"profile_picture": "new-profile.jpg",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("PUT", "/api/v1/users/profile", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	userID := uuid.New()
	updatedUser := &model.User{
		ID:             userID,
		Email:          "test@example.com",
		Username:       "testuser",
		FirstName:      "Updated",
		LastName:       "User",
		Bio:            "New bio",
		ProfilePicture: "new-profile.jpg",
	}

	// Create a context with user ID
	ctx := context.WithValue(req.Context(), "user_id", userID)
	req = req.WithContext(ctx)

	mockUserService.On("UpdateUserProfile", mock.Anything, userID, "Updated", "User", "New bio", "new-profile.jpg").Return(updatedUser, nil).Once()

	// Call the handler
	handler.UpdateProfile(rr, req)

	// Assertions
	assert.Equal(t, http.StatusOK, rr.Code)

	var response model.User
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Updated", response.FirstName)
	assert.Equal(t, "User", response.LastName)
	assert.Equal(t, "New bio", response.Bio)
	assert.Equal(t, "new-profile.jpg", response.ProfilePicture)

	mockUserService.AssertExpectations(t)
	mockAuthService.AssertExpectations(t)
}

func TestGetUserHandler(t *testing.T) {
	// Setup
	mockUserService := new(MockUserService)
	mockAuthService := new(MockAuthService)
	logger, _ := zap.NewDevelopment()

	handler := rest.NewHandler(mockUserService, mockAuthService, logger)

	// Create a router to use URL parameters
	r := chi.NewRouter()
	r.Get("/{id}", handler.GetUser)

	// Test case: Valid user ID
	userID := uuid.New()
	user := &model.User{
		ID:       userID,
		Email:    "test@example.com",
		Username: "testuser",
	}

	mockUserService.On("GetUserByID", mock.Anything, userID).Return(user, nil).Once()

	req := httptest.NewRequest("GET", "/"+userID.String(), nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	// Assertions
	assert.Equal(t, http.StatusOK, rr.Code)

	var response model.User
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, userID, response.ID)

	// Test case: Invalid user ID
	req = httptest.NewRequest("GET", "/invalid-uuid", nil)
	rr = httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)

	mockUserService.AssertExpectations(t)
	mockAuthService.AssertExpectations(t)
}