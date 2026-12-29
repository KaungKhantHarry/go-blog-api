package user

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// newTestPostgres connects to TEST_DATABASE_URL, or skips the test if it
// is not set, so `go test ./...` never needs a database.
// The schema must already exist (run migrate up first).
func newTestPostgres(t *testing.T) (*PostgresRepository, *pgxpool.Pool) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping Postgres integration test")
	}

	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return NewPostgresRepository(pool), pool
}

// uniqueEmail returns an email no real row or earlier run uses, and
// deletes that user when the test ends, even if it failed.
func uniqueEmail(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	email := fmt.Sprintf("it-%d@example.test", time.Now().UnixNano())
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), "DELETE FROM users WHERE email = $1", email); err != nil {
			t.Logf("cleanup: %v", err)
		}
	})
	return email
}

func TestPostgresRepository(t *testing.T) {
	repo, pool := newTestPostgres(t)
	ctx := context.Background()

	email := uniqueEmail(t, pool)
	u := &User{Email: email, PasswordHash: "hash", Name: "Integration"}

	t.Run("create fills id and created_at", func(t *testing.T) {
		if err := repo.Create(ctx, u); err != nil {
			t.Fatalf("Create: %v", err)
		}
		if u.ID == 0 || u.CreatedAt.IsZero() {
			t.Errorf("Create did not fill ID/CreatedAt: %+v", u)
		}
	})

	t.Run("get by email", func(t *testing.T) {
		got, err := repo.GetByEmail(ctx, email)
		if err != nil {
			t.Fatalf("GetByEmail: %v", err)
		}
		if got.ID != u.ID || got.PasswordHash != "hash" || got.Name != "Integration" {
			t.Errorf("got %+v, want %+v", got, *u)
		}
	})

	t.Run("get by id", func(t *testing.T) {
		got, err := repo.GetByID(ctx, u.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.Email != email {
			t.Errorf("email = %q, want %q", got.Email, email)
		}
	})

	t.Run("duplicate email gives ErrEmailTaken", func(t *testing.T) {
		err := repo.Create(ctx, &User{Email: email, PasswordHash: "x", Name: "Dup"})
		if !errors.Is(err, ErrEmailTaken) {
			t.Errorf("err = %v, want ErrEmailTaken", err)
		}
	})

	t.Run("unknown email and id give ErrNotFound", func(t *testing.T) {
		if _, err := repo.GetByEmail(ctx, "nobody@example.test"); !errors.Is(err, ErrNotFound) {
			t.Errorf("GetByEmail err = %v, want ErrNotFound", err)
		}
		if _, err := repo.GetByID(ctx, -1); !errors.Is(err, ErrNotFound) {
			t.Errorf("GetByID err = %v, want ErrNotFound", err)
		}
	})
}
