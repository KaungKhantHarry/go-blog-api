package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"sync"
	"time"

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

	// ErrInvalidCredentials covers both "no such email" and "wrong password",
	// so callers can't tell which emails are registered.
	ErrInvalidCredentials = errors.New("auth: invalid email or password")
)

// dummyHash is compared against when the email is unknown, so a failed
// login takes about as long whether or not the user exists.
var dummyHash = sync.OnceValue(func() []byte {
	h, _ := bcrypt.GenerateFromPassword([]byte("dummy-password-for-timing"), bcrypt.DefaultCost)
	return h
})

// Service holds the auth rules: sign up, log in, look up the current user.
type Service struct {
	users  user.Repository
	tokens *TokenManager
}

// NewService returns a Service that stores users in repo and issues tokens.
func NewService(repo user.Repository, tokens *TokenManager) *Service {
	return &Service{users: repo, tokens: tokens}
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

// Login checks the email and password and returns a signed token.
// It returns ErrInvalidCredentials if either is wrong.
func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	u, err := s.users.GetByEmail(ctx, email)
	if errors.Is(err, user.ErrNotFound) {
		_ = bcrypt.CompareHashAndPassword(dummyHash(), []byte(password))
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}

	return s.tokens.Issue(u.ID)
}

// TokenTTL is how long tokens from Login stay valid.
func (s *Service) TokenTTL() time.Duration { return s.tokens.TTL() }

// CurrentUser returns the user with the given ID, or user.ErrNotFound.
func (s *Service) CurrentUser(ctx context.Context, id int64) (user.User, error) {
	return s.users.GetByID(ctx, id)
}

// validEmail accepts a bare address like ann@example.com,
// not "Ann <ann@example.com>".
func validEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email
}
