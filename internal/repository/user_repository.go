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
