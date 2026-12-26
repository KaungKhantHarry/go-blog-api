package user

import (
	"context"
	"sync"
	"time"
)

// FakeRepository keeps users in memory. Use it in tests instead of Postgres.
// It returns the same errors as PostgresRepository.
type FakeRepository struct {
	mu     sync.Mutex
	users  map[string]User // keyed by email
	nextID int64
}

var _ Repository = (*FakeRepository)(nil)

// NewFakeRepository returns an empty in-memory repository.
func NewFakeRepository() *FakeRepository {
	return &FakeRepository{users: make(map[string]User), nextID: 1}
}

func (f *FakeRepository) Create(ctx context.Context, u *User) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if _, exists := f.users[u.Email]; exists {
		return ErrEmailTaken
	}

	u.ID = f.nextID
	u.CreatedAt = time.Now()
	f.nextID++
	f.users[u.Email] = *u
	return nil
}

func (f *FakeRepository) GetByEmail(ctx context.Context, email string) (User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	u, ok := f.users[email]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func (f *FakeRepository) GetByID(ctx context.Context, id int64) (User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	for _, u := range f.users {
		if u.ID == id {
			return u, nil
		}
	}
	return User{}, ErrNotFound
}
