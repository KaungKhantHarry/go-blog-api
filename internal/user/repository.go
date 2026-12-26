package user

import "context"

// Repository stores and finds users.
// PostgresRepository is the real version; FakeRepository is for tests.
type Repository interface {
	// Create saves u and fills in u.ID and u.CreatedAt.
	// It returns ErrEmailTaken if the email is already used.
	Create(ctx context.Context, u *User) error

	// GetByEmail returns the user with that email, or ErrNotFound.
	GetByEmail(ctx context.Context, email string) (User, error)

	// GetByID returns the user with that ID, or ErrNotFound.
	GetByID(ctx context.Context, id int64) (User, error)
}
