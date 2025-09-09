package model

import (
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// User represents the user entity in the domain
type User struct {
	ID             uuid.UUID  `json:"id"`
	Email          string     `json:"email"`
	Username       string     `json:"username"`
	PasswordHash   string     `json:"-"`
	FirstName      string     `json:"first_name"`
	LastName       string     `json:"last_name"`
	ProfilePicture string     `json:"profile_picture,omitempty"`
	Bio            string     `json:"bio,omitempty"`
	Verified       bool       `json:"verified"`
	Active         bool       `json:"active"`
	Role           string     `json:"role"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	LastLoginAt    *time.Time `json:"last_login_at,omitempty"`
}

// NewUser creates a new user with the given details
func NewUser(email, username, password, firstName, lastName string) (*User, error) {
	// Generate a new UUID for the user
	id := uuid.New()

	// Hash the password
	hashedPassword, err := HashPassword(password)
	if err != nil {
		return nil, err
	}

	// Create a new user with default values
	now := time.Now()
	return &User{
		ID:           id,
		Email:        email,
		Username:     username,
		PasswordHash: hashedPassword,
		FirstName:    firstName,
		LastName:     lastName,
		Verified:     false,
		Active:       true,
		Role:         "user", // Default role
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

// HashPassword hashes a password using bcrypt
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword verifies if the provided password matches the stored hash
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	return err == nil
}

// UpdatePassword updates the user's password
func (u *User) UpdatePassword(newPassword string) error {
	hashedPassword, err := HashPassword(newPassword)
	if err != nil {
		return err
	}

	u.PasswordHash = hashedPassword
	u.UpdatedAt = time.Now()
	return nil
}

// UpdateProfile updates the user's profile information
func (u *User) UpdateProfile(firstName, lastName, bio, profilePicture string) {
	u.FirstName = firstName
	u.LastName = lastName
	u.Bio = bio
	u.ProfilePicture = profilePicture
	u.UpdatedAt = time.Now()
}

// RecordLogin updates the last login timestamp
func (u *User) RecordLogin() {
	now := time.Now()
	u.LastLoginAt = &now
}

// VerifyUser marks the user as verified
func (u *User) VerifyUser() {
	u.Verified = true
	u.UpdatedAt = time.Now()
}

// DeactivateUser marks the user as inactive
func (u *User) DeactivateUser() {
	u.Active = false
	u.UpdatedAt = time.Now()
}

// ActivateUser marks the user as active
func (u *User) ActivateUser() {
	u.Active = true
	u.UpdatedAt = time.Now()
}

// SetRole updates the user's role
func (u *User) SetRole(role string) {
	u.Role = role
	u.UpdatedAt = time.Now()
}