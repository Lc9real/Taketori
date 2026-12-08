package auth

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Lc9real/Taketori/internal/identity"
	"github.com/Lc9real/Taketori/internal/user"
)

var ErrInvalidCredentials = errors.New("invalid username or password")

type Service struct {
	users *user.Repository
}

func NewService(users *user.Repository) *Service {
	return &Service{
		users: users,
	}
}

func (s *Service) Login(ctx context.Context, username string, password string) (string, error) {
	foundUser, err := s.users.GetByUsername(ctx, username)

	if err != nil {
		slog.Warn("Wtf", "err", err)
		return "", ErrInvalidCredentials
	}

	if foundUser.PasswordHash != password {
		return "", ErrInvalidCredentials
	}

	token, err := GenerateToken()
	if err != nil {
		return "", err
	}

	tokenHash := HashToken(token)

	err = s.users.SetToken(ctx, foundUser.Id, tokenHash)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *Service) Logout(ctx context.Context, user identity.UserContext) error {
	return s.users.ClearToken(
		ctx,
		user.Id,
		user.TokenHash,
	)
}
