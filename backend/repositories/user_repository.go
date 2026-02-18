package repositories

import (
	"backend/models"
	"context"
	"database/sql"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindByUsername(username string) (*models.User, error) {
	user := &models.User{}
	query := `SELECT id, username, password, full_name, role, created_at 
			  FROM users WHERE username = $1`

	err := r.db.QueryRow(query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Password,
		&user.FullName,
		&user.Role,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}

// GetAll returns all users
func (r *UserRepository) GetAll(ctx context.Context) ([]models.User, error) {
	query := `SELECT id, username, email, full_name, role, created_at, updated_at 
			  FROM users ORDER BY id ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(
			&user.ID,
			&user.Username,
			&user.Email,
			&user.FullName,
			&user.Role,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

// GetByID returns a user by ID
func (r *UserRepository) GetByID(ctx context.Context, id int) (*models.User, error) {
	user := &models.User{}
	query := `SELECT id, username, email, full_name, role, created_at, updated_at 
			  FROM users WHERE id = $1`

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.FullName,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}

// Create creates a new user
func (r *UserRepository) Create(ctx context.Context, user *models.User) (int, error) {
	query := `INSERT INTO users (username, password, email, full_name, role)
			  VALUES ($1, $2, $3, $4, $5) RETURNING id`

	var id int
	err := r.db.QueryRowContext(ctx, query,
		user.Username,
		user.Password,
		user.Email,
		user.FullName,
		user.Role,
	).Scan(&id)

	return id, err
}

// Update updates user information
func (r *UserRepository) Update(ctx context.Context, id int, user *models.User) error {
	var query string
	var args []interface{}

	if user.Password != "" {
		query = `UPDATE users SET email = $1, full_name = $2, role = $3, password = $4, updated_at = NOW()
				 WHERE id = $5`
		args = []interface{}{user.Email, user.FullName, user.Role, user.Password, id}
	} else {
		query = `UPDATE users SET email = $1, full_name = $2, role = $3, updated_at = NOW()
				 WHERE id = $4`
		args = []interface{}{user.Email, user.FullName, user.Role, id}
	}

	_, err := r.db.ExecContext(ctx, query, args...)
	return err
}

// Delete deletes a user
func (r *UserRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
