package repository

import (
	"context"
	"database/sql"
	"fmt"
)

func CreateUserTransaction(ctx context.Context, db *sql.DB, name string, email string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("gagal memulai transaction: %w", err)
	}

	defer tx.Rollback()

	query := `
	INSERT INTO users (name, email)
	VALUES ($1, $2)
	`

	_, err = tx.ExecContext(ctx, query, name, email)
	if err != nil {
		return fmt.Errorf("gagal menyimpan pengguna: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("gagal menyelesaikan transaction: %w", err)
	}

	return nil
}
