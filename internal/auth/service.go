package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/KaungKhantHarry/go-blog-api/internal/user"
)

const (
	minPasswordBytes = 8
	maxPasswordBytes = 72 // bcrypt ignores anything past 72 bytes
)

var (
	ErrInvalidEmail    = errors.New("auth: invalid email")
	ErrInvalidPassword = errors.New("auth: password must be 8 to 72 bytes")
	ErrInvalidName     = errors.New("auth: name is required")
)

// Service holds the sign-up rules: validate, hash, save.
type Service struct {
	users user.Repository
}

// NewService returns a Service that saves users to repo.
func NewService(repo user.Repository) *Service {
	return &Service{users: repo}
}

// Signup validates the input, hashes the password and saves the user.
// It returns ErrInvalidEmail, ErrInvalidPassword, ErrInvalidName,
// user.ErrEmailTaken, or another error if something unexpected fails.
func (s *Service) Signup(ctx context.Context, email, password, name string) (user.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	name = strings.TrimSpace(name)

	if !validEmail(email) {
		return user.User{}, ErrInvalidEmail
	}
	if n := len(password); n < minPasswordBytes || n > maxPasswordBytes {
		return user.User{}, ErrInvalidPassword
	}
	if name == "" {
		return user.User{}, ErrInvalidName
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return user.User{}, fmt.Errorf("auth: hash password: %w", err)
	}

	u := user.User{Email: email, PasswordHash: string(hash), Name: name}
	if err := s.users.Create(ctx, &u); err != nil {
		return user.User{}, err
	}
	return u, nil
}

// validEmail accepts a bare address like ann@example.com,
// not "Ann <ann@example.com>".
func validEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email
}
