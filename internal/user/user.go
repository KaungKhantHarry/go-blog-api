package user

import (
	"errors"
	"time"
)

// User is a registered account, stored in the users table.
type User struct {
	ID           int64
	Email        string
	PasswordHash string
	Name         string
	CreatedAt    time.Time
}

var (
	// ErrNotFound is returned when no user matches the lookup.
	ErrNotFound = errors.New("user: not found")
	// ErrEmailTaken is returned when another user already has the email.
	ErrEmailTaken = errors.New("user: email already taken")
)
