// Package auth handles authentication, JWT token management, and login.
package auth

import "github.com/golang-jwt/jwt/v5"

// Claims represents the JWT claims for the video-hub platform.
type Claims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}
