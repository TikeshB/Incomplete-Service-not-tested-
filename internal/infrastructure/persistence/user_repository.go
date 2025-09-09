package persistence

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/user-service/internal/domain/model"
	"github.com/user-service/internal/domain/repository"
)

// UserRepositoryImpl implements the UserRepository interface
type UserRepositoryImpl struct {
	db *sql.DB
}

// NewUserRepository creates a new UserRepository instance
func NewUserRepository(db *sql.DB) repository.UserRepository {
	return &UserRepositoryImpl{
		db: db,
	}
}

// Create adds a new user to the database
func (r *UserRepositoryImpl) Create(ctx context.Context, user *model.User) error {
	query := `
		INSERT INTO users (
			id, email, username, password_hash, first_name, last_name, 
			profile_picture, bio, verified, active, role, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		user.ID,
		user.Email,
		user.Username,
		user.PasswordHash,
		user.FirstName,
		user.LastName,
		user.ProfilePicture,
		user.Bio,
		user.Verified,
		user.Active,
		user.Role,
		user.CreatedAt,
		user.UpdatedAt,
	)

	return err
}

// GetByID retrieves a user by their ID
func (r *UserRepositoryImpl) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	query := `
		SELECT 
			id, email, username, password_hash, first_name, last_name, 
			profile_picture, bio, verified, active, role, created_at, updated_at, last_login_at
		FROM users 
		WHERE id = $1
	`

	return r.scanUser(r.db.QueryRowContext(ctx, query, id))
}

// GetByEmail retrieves a user by their email address
func (r *UserRepositoryImpl) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `
		SELECT 
			id, email, username, password_hash, first_name, last_name, 
			profile_picture, bio, verified, active, role, created_at, updated_at, last_login_at
		FROM users 
		WHERE email = $1
	`

	return r.scanUser(r.db.QueryRowContext(ctx, query, email))
}

// GetByUsername retrieves a user by their username
func (r *UserRepositoryImpl) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	query := `
		SELECT 
			id, email, username, password_hash, first_name, last_name, 
			profile_picture, bio, verified, active, role, created_at, updated_at, last_login_at
		FROM users 
		WHERE username = $1
	`

	return r.scanUser(r.db.QueryRowContext(ctx, query, username))
}

// Update updates an existing user in the database
func (r *UserRepositoryImpl) Update(ctx context.Context, user *model.User) error {
	query := `
		UPDATE users SET 
			email = $1, 
			username = $2, 
			password_hash = $3, 
			first_name = $4, 
			last_name = $5, 
			profile_picture = $6, 
			bio = $7, 
			verified = $8, 
			active = $9, 
			role = $10, 
			updated_at = $11,
			last_login_at = $12
		WHERE id = $13
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		user.Email,
		user.Username,
		user.PasswordHash,
		user.FirstName,
		user.LastName,
		user.ProfilePicture,
		user.Bio,
		user.Verified,
		user.Active,
		user.Role,
		user.UpdatedAt,
		user.LastLoginAt,
		user.ID,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("user not found")
	}

	return nil
}

// Delete removes a user from the database
func (r *UserRepositoryImpl) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM users WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("user not found")
	}

	return nil
}

// List retrieves users with pagination
func (r *UserRepositoryImpl) List(ctx context.Context, offset, limit int) ([]*model.User, int, error) {
	// Get total count
	var totalCount int
	countErr := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&totalCount)
	if countErr != nil {
		return nil, 0, countErr
	}

	// Get users with pagination
	query := `
		SELECT 
			id, email, username, password_hash, first_name, last_name, 
			profile_picture, bio, verified, active, role, created_at, updated_at, last_login_at
		FROM users 
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users, err := r.scanUsers(rows)
	if err != nil {
		return nil, 0, err
	}

	return users, totalCount, nil
}

// Search searches for users by name, email, or username
func (r *UserRepositoryImpl) Search(ctx context.Context, query string, offset, limit int) ([]*model.User, int, error) {
	// Prepare search pattern
	searchPattern := fmt.Sprintf("%%%s%%", query)

	// Get total count
	var totalCount int
	countQuery := `
		SELECT COUNT(*) FROM users
		WHERE 
			email ILIKE $1 OR 
			username ILIKE $1 OR 
			first_name ILIKE $1 OR 
			last_name ILIKE $1
	`
	countErr := r.db.QueryRowContext(ctx, countQuery, searchPattern).Scan(&totalCount)
	if countErr != nil {
		return nil, 0, countErr
	}

	// Get users with pagination
	searchQuery := `
		SELECT 
			id, email, username, password_hash, first_name, last_name, 
			profile_picture, bio, verified, active, role, created_at, updated_at, last_login_at
		FROM users 
		WHERE 
			email ILIKE $1 OR 
			username ILIKE $1 OR 
			first_name ILIKE $1 OR 
			last_name ILIKE $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, searchQuery, searchPattern, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users, err := r.scanUsers(rows)
	if err != nil {
		return nil, 0, err
	}

	return users, totalCount, nil
}

// scanUser scans a single user from a row
func (r *UserRepositoryImpl) scanUser(row *sql.Row) (*model.User, error) {
	user := &model.User{}
	var lastLoginAt sql.NullTime

	err := row.Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.PasswordHash,
		&user.FirstName,
		&user.LastName,
		&user.ProfilePicture,
		&user.Bio,
		&user.Verified,
		&user.Active,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
		&lastLoginAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	if lastLoginAt.Valid {
		user.LastLoginAt = &lastLoginAt.Time
	}

	return user, nil
}

// scanUsers scans multiple users from rows
func (r *UserRepositoryImpl) scanUsers(rows *sql.Rows) ([]*model.User, error) {
	users := []*model.User{}

	for rows.Next() {
		user := &model.User{}
		var lastLoginAt sql.NullTime

		err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.Username,
			&user.PasswordHash,
			&user.FirstName,
			&user.LastName,
			&user.ProfilePicture,
			&user.Bio,
			&user.Verified,
			&user.Active,
			&user.Role,
			&user.CreatedAt,
			&user.UpdatedAt,
			&lastLoginAt,
		)

		if err != nil {
			return nil, err
		}

		if lastLoginAt.Valid {
			user.LastLoginAt = &lastLoginAt.Time
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}