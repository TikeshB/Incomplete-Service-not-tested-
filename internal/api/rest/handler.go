package rest

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/user-service/internal/domain/service"
	"github.com/user-service/internal/infrastructure/auth"
)

// Handler handles REST API requests
type Handler struct {
	userService service.UserService
	authService *auth.JWTService
	logger      *zap.Logger
}

// NewHandler creates a new REST API handler
func NewHandler(
	userService service.UserService,
	authService *auth.JWTService,
	logger *zap.Logger,
) *Handler {
	return &Handler{
		userService: userService,
		authService: authService,
		logger:      logger,
	}
}

// RegisterRoutes registers the REST API routes
func (h *Handler) RegisterRoutes(r chi.Router) {
	// Public routes
	r.Group(func(r chi.Router) {
		r.Post("/api/v1/users/register", h.RegisterUser)
		r.Post("/api/v1/users/login", h.Login)
	})

	// Protected routes
	r.Group(func(r chi.Router) {
		// Add authentication middleware
		r.Use(h.AuthMiddleware)

		// User routes
		r.Get("/api/v1/users/me", h.GetCurrentUser)
		r.Put("/api/v1/users/me", h.UpdateProfile)
		r.Put("/api/v1/users/me/password", h.UpdatePassword)

		// Admin routes
		r.Group(func(r chi.Router) {
			// Add admin middleware
			r.Use(h.AdminMiddleware)

			r.Get("/api/v1/users", h.ListUsers)
			r.Get("/api/v1/users/search", h.SearchUsers)
			r.Get("/api/v1/users/{id}", h.GetUser)
			r.Put("/api/v1/users/{id}/verify", h.VerifyUser)
			r.Put("/api/v1/users/{id}/deactivate", h.DeactivateUser)
			r.Put("/api/v1/users/{id}/activate", h.ActivateUser)
			r.Put("/api/v1/users/{id}/role", h.SetUserRole)
		})
	})
}

// AuthMiddleware authenticates requests
func (h *Handler) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract token from Authorization header
		token := r.Header.Get("Authorization")
		if token == "" {
			h.respondWithError(w, http.StatusUnauthorized, "missing authorization header")
			return
		}

		// Remove "Bearer " prefix
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		// Validate token
		claims, err := h.authService.ValidateToken(token)
		if err != nil {
			h.respondWithError(w, http.StatusUnauthorized, "invalid token")
			return
		}

		// Add claims to context
		ctx := r.Context()
		ctx = context.WithValue(ctx, "user_id", claims.UserID)
		ctx = context.WithValue(ctx, "username", claims.Username)
		ctx = context.WithValue(ctx, "email", claims.Email)
		ctx = context.WithValue(ctx, "role", claims.Role)

		// Call next handler
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// AdminMiddleware checks if the user is an admin
func (h *Handler) AdminMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get role from context
		role, ok := r.Context().Value("role").(string)
		if !ok || role != "admin" {
			h.respondWithError(w, http.StatusForbidden, "admin role required")
			return
		}

		// Call next handler
		next.ServeHTTP(w, r)
	})
}

// RegisterUser handles user registration
func (h *Handler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var req struct {
		Email     string `json:"email"`
		Username  string `json:"username"`
		Password  string `json:"password"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Register user
	user, err := h.userService.RegisterUser(
		r.Context(),
		req.Email,
		req.Username,
		req.Password,
		req.FirstName,
		req.LastName,
	)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Respond with user
	h.respondWithJSON(w, http.StatusCreated, user)
}

// Login handles user login
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var req struct {
		EmailOrUsername string `json:"email_or_username"`
		Password        string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Authenticate user
	token, err := h.userService.AuthenticateUser(r.Context(), req.EmailOrUsername, req.Password)
	if err != nil {
		h.respondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}

	// Get user
	var user interface{}
	userByEmail, err := h.userService.GetUserByEmail(r.Context(), req.EmailOrUsername)
	if err != nil {
		// Try by username
		userByUsername, err := h.userService.GetUserByUsername(r.Context(), req.EmailOrUsername)
		if err != nil {
			h.respondWithError(w, http.StatusInternalServerError, "failed to get user")
			return
		}
		user = userByUsername
	} else {
		user = userByEmail
	}

	// Respond with token and user
	h.respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"token": token,
		"user":  user,
	})
}

// GetCurrentUser returns the current authenticated user
func (h *Handler) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context
	userID, ok := r.Context().Value("user_id").(uuid.UUID)
	if !ok {
		h.respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Get user from service
	user, err := h.userService.GetUserByID(r.Context(), userID)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "failed to get user")
		return
	}

	// Respond with user
	h.respondWithJSON(w, http.StatusOK, user)
}

// UpdateProfile updates the current user's profile
func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context
	userID, ok := r.Context().Value("user_id").(uuid.UUID)
	if !ok {
		h.respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Parse request body
	var req struct {
		FirstName      string `json:"first_name"`
		LastName       string `json:"last_name"`
		Bio            string `json:"bio"`
		ProfilePicture string `json:"profile_picture"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Update profile
	user, err := h.userService.UpdateUserProfile(
		r.Context(),
		userID,
		req.FirstName,
		req.LastName,
		req.Bio,
		req.ProfilePicture,
	)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "failed to update profile")
		return
	}

	// Respond with updated user
	h.respondWithJSON(w, http.StatusOK, user)
}

// UpdatePassword updates the current user's password
func (h *Handler) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context
	userID, ok := r.Context().Value("user_id").(uuid.UUID)
	if !ok {
		h.respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Parse request body
	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Update password
	err := h.userService.UpdateUserPassword(r.Context(), userID, req.CurrentPassword, req.NewPassword)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Respond with success
	h.respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "password updated successfully",
	})
}

// GetUser returns a user by ID
func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	// Parse user ID from URL
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	// Get user from service
	user, err := h.userService.GetUserByID(r.Context(), id)
	if err != nil {
		h.respondWithError(w, http.StatusNotFound, "user not found")
		return
	}

	// Respond with user
	h.respondWithJSON(w, http.StatusOK, user)
}

// ListUsers returns a list of users with pagination
func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	offset := 0
	limit := 10

	offsetStr := r.URL.Query().Get("offset")
	if offsetStr != "" {
		if offsetVal, err := strconv.Atoi(offsetStr); err == nil && offsetVal >= 0 {
			offset = offsetVal
		}
	}

	limitStr := r.URL.Query().Get("limit")
	if limitStr != "" {
		if limitVal, err := strconv.Atoi(limitStr); err == nil && limitVal > 0 && limitVal <= 100 {
			limit = limitVal
		}
	}

	// Get users from service
	users, totalCount, err := h.userService.ListUsers(r.Context(), offset, limit)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "failed to list users")
		return
	}

	// Respond with users
	h.respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"users":       users,
		"total_count": totalCount,
	})
}

// SearchUsers searches for users
func (h *Handler) SearchUsers(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	query := r.URL.Query().Get("q")
	if query == "" {
		h.respondWithError(w, http.StatusBadRequest, "search query is required")
		return
	}

	offset := 0
	limit := 10

	offsetStr := r.URL.Query().Get("offset")
	if offsetStr != "" {
		if offsetVal, err := strconv.Atoi(offsetStr); err == nil && offsetVal >= 0 {
			offset = offsetVal
		}
	}

	limitStr := r.URL.Query().Get("limit")
	if limitStr != "" {
		if limitVal, err := strconv.Atoi(limitStr); err == nil && limitVal > 0 && limitVal <= 100 {
			limit = limitVal
		}
	}

	// Search users
	users, totalCount, err := h.userService.SearchUsers(r.Context(), query, offset, limit)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "failed to search users")
		return
	}

	// Respond with users
	h.respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"users":       users,
		"total_count": totalCount,
	})
}

// VerifyUser marks a user as verified
func (h *Handler) VerifyUser(w http.ResponseWriter, r *http.Request) {
	// Parse user ID from URL
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	// Verify user
	err = h.userService.VerifyUser(r.Context(), id)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "failed to verify user")
		return
	}

	// Respond with success
	h.respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "user verified successfully",
	})
}

// DeactivateUser marks a user as inactive
func (h *Handler) DeactivateUser(w http.ResponseWriter, r *http.Request) {
	// Parse user ID from URL
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	// Deactivate user
	err = h.userService.DeactivateUser(r.Context(), id)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "failed to deactivate user")
		return
	}

	// Respond with success
	h.respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "user deactivated successfully",
	})
}

// ActivateUser marks a user as active
func (h *Handler) ActivateUser(w http.ResponseWriter, r *http.Request) {
	// Parse user ID from URL
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	// Activate user
	err = h.userService.ActivateUser(r.Context(), id)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "failed to activate user")
		return
	}

	// Respond with success
	h.respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "user activated successfully",
	})
}

// SetUserRole updates a user's role
func (h *Handler) SetUserRole(w http.ResponseWriter, r *http.Request) {
	// Parse user ID from URL
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	// Parse request body
	var req struct {
		Role string `json:"role"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Set user role
	err = h.userService.SetUserRole(r.Context(), id, req.Role)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "failed to set user role")
		return
	}

	// Respond with success
	h.respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "user role updated successfully",
	})
}

// Helper functions for HTTP responses

func (h *Handler) respondWithJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("Failed to encode response", zap.Error(err))
	}
}

func (h *Handler) respondWithError(w http.ResponseWriter, status int, message string) {
	h.respondWithJSON(w, status, map[string]string{"error": message})
}