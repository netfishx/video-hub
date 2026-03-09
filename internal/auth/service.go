package auth

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/errcode"
)

// UserQuerier is the subset of db.Queries used by the auth service.
type UserQuerier interface {
	GetUserByUsername(ctx context.Context, username string) (db.SysUser, error)
}

// Service handles authentication logic.
type Service struct {
	q   UserQuerier
	jwt *JWTService
}

// NewService creates a new auth Service.
func NewService(q UserQuerier, jwt *JWTService) *Service {
	return &Service{q: q, jwt: jwt}
}

// Authenticate verifies the credentials and returns a JWT token on success.
func (s *Service) Authenticate(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	user, err := s.q.GetUserByUsername(ctx, req.Username)
	if err != nil {
		// pgx returns no rows as an error; treat as wrong credentials.
		if isNotFound(err) {
			return nil, errcode.ErrWrongPassword
		}
		return nil, errcode.ErrInternal
	}

	if user.Status != 1 {
		return nil, errcode.ErrUserDisabled
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errcode.ErrWrongPassword
	}

	token, err := s.jwt.Generate(user.ID, user.Username)
	if err != nil {
		return nil, errcode.ErrInternal
	}

	return &LoginResponse{Token: token}, nil
}

// isNotFound checks if the error represents a "no rows" result.
func isNotFound(err error) bool {
	return errors.Is(err, errors.New("no rows in result set")) ||
		err.Error() == "no rows in result set"
}
