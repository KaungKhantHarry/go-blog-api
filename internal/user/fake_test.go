package user

import (
	"context"
	"errors"
	"testing"
)

func TestFakeRepository_CreateThenGetByEmail(t *testing.T) {
	ctx := context.Background()
	repo := NewFakeRepository()

	u := &User{Email: "ann@example.com", PasswordHash: "hash", Name: "Ann"}
	if err := repo.Create(ctx, u); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if u.ID == 0 {
		t.Error("Create did not set ID")
	}
	if u.CreatedAt.IsZero() {
		t.Error("Create did not set CreatedAt")
	}

	got, err := repo.GetByEmail(ctx, "ann@example.com")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	if got != *u {
		t.Errorf("GetByEmail = %+v, want %+v", got, *u)
	}
}

func TestFakeRepository_Errors(t *testing.T) {
	tests := []struct {
		name    string
		run     func(repo *FakeRepository) error
		wantErr error
	}{
		{
			name: "duplicate email",
			run: func(repo *FakeRepository) error {
				return repo.Create(context.Background(), &User{Email: "ann@example.com", Name: "Someone else"})
			},
			wantErr: ErrEmailTaken,
		},
		{
			name: "unknown email",
			run: func(repo *FakeRepository) error {
				_, err := repo.GetByEmail(context.Background(), "nobody@example.com")
				return err
			},
			wantErr: ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewFakeRepository()
			if err := repo.Create(context.Background(), &User{Email: "ann@example.com", Name: "Ann"}); err != nil {
				t.Fatalf("setup Create: %v", err)
			}

			if err := tt.run(repo); !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestFakeRepository_GetByID(t *testing.T) {
	ctx := context.Background()
	repo := NewFakeRepository()

	u := &User{Email: "ann@example.com", Name: "Ann"}
	if err := repo.Create(ctx, u); err != nil {
		t.Fatal(err)
	}

	got, err := repo.GetByID(ctx, u.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got != *u {
		t.Errorf("GetByID = %+v, want %+v", got, *u)
	}

	if _, err := repo.GetByID(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetByID(999) err = %v, want ErrNotFound", err)
	}
}

func TestFakeRepository_UniqueIDs(t *testing.T) {
	ctx := context.Background()
	repo := NewFakeRepository()

	a := &User{Email: "a@example.com", Name: "A"}
	b := &User{Email: "b@example.com", Name: "B"}
	if err := repo.Create(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := repo.Create(ctx, b); err != nil {
		t.Fatal(err)
	}
	if a.ID == b.ID {
		t.Errorf("both users got ID %d", a.ID)
	}
}
