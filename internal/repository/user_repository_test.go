package repository

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"sentinel-api/internal/model"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestUserRepository_CreateAndFindByID(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")

	if dsn == "" {
		t.Fatal("TEST_DATABASE_URL belum disetting")
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("gagal membuka database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("database tidak dapat dihubungkan: %v", err)
	}

	repo := NewUserRepository(db)

	user := model.User{
		Name: "Integration Test",
		Email: "integration-test@example.test",
	}

	id, err := repo.Create(ctx, user)
	if err != nil {
		t.Fatalf("gagal membuat user: %v", err)
	}

	defer func() {
		_, err := db.ExecContext(context.Background(), "DELETE FROM users WHERE id = $1", id)

		if err != nil {
			t.Errorf("gagal membersihakan data test: %v", err)
		}
	}()

	foundUser, err := repo.FindByID(ctx, id)
	if err != nil {
		t.Fatalf("gagal mencari user: %v", err)
	}

	if foundUser.ID != id {
		t.Errorf("ID tidak sesuai: mendapatkan %d, mengharapkan %d", foundUser.ID, id)
	}

	if foundUser.Name != user.Name {
		t.Errorf("nama tidak sesuai: mendapatkan %s, mengharapkan %s", foundUser.Name, user.Name)
	}

	if foundUser.Email != user.Email {
		t.Errorf("email tidak sesuai: mendapatkan %s, mengharapkan %s", foundUser.Email, user.Email)
	}
}
