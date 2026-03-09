package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/ethanwang/video-hub/pkg/errcode"
)

// JWTService handles JWT token generation and parsing.
type JWTService struct {
	secret []byte
	expire time.Duration
}

// NewJWTService creates a new JWTService with the given secret and token expiration.
func NewJWTService(secret string, expire time.Duration) *JWTService {
	return &JWTService{
		secret: []byte(secret),
		expire: expire,
	}
}

// Generate creates a signed JWT token string for the given user.
func (s *JWTService) Generate(userID int64, username string) (string, error) {
	now := time.Now()
	claims := &Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.expire)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "video-hub",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

// Parse validates and parses a JWT token string, returning the claims.
// Returns ErrTokenExpired if the token has expired, ErrTokenInvalid otherwise.
func (s *JWTService) Parse(tokenStr string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errcode.ErrTokenInvalid
		}
		return s.secret, nil
	}, jwt.WithIssuer("video-hub"), jwt.WithExpirationRequired())
	if err != nil {
		if isExpiredErr(err) {
			return nil, errcode.ErrTokenExpired
		}
		return nil, errcode.ErrTokenInvalid
	}
	if !token.Valid {
		return nil, errcode.ErrTokenInvalid
	}
	return claims, nil
}

// isExpiredErr checks whether the JWT parse error is due to token expiration.
func isExpiredErr(err error) bool {
	return errors.Is(err, jwt.ErrTokenExpired)
}
