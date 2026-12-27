package repository

import (
	"context"
	"database/sql"

	"sentinel-api/internal/model"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) Create (ctx context.Context, user model.User,) (int64, error) {
	query := `
	INSERT INTO user (name, email)
	VALUES ($1, $2)
	RETURNING id
	`

	var userID int64

	err := r.db.QueryRowContext(
		ctx,
		query,
		user.Name,
		user.Email,
	).Scan(&userID)

	if err != nil {
		return 0, err
	}

	return userID, nil
}

func (r *UserRepository) FindByID (ctx context.Context, id int64,) (*model.User, error) {
	query := `
	SELECT id, name, email, created_at
	FROM users
	WHERE id = $1
	`

	var user model.User

	err := r.db.QueryRowContext(
		ctx,
		query,
		id,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string,) (*model.User, error) {
	query := `
	SELECT id, name, email, created_at
	FROM users
	WHERE email = $1
	`

	var user model.User

	err := r.db.QueryRowContext(
		ctx,
		query,
		email,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
