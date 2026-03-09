// Package user handles admin user management.
package user

import "time"

// CreateUserRequest is the request body for creating a new user.
type CreateUserRequest struct {
	Username string  `json:"username"`
	Password string  `json:"password"`
	Nickname string  `json:"nickname"`
	Email    string  `json:"email"`
	Phone    string  `json:"phone"`
	Status   int16   `json:"status"`
	RoleIDs  []int64 `json:"role_ids"`
}

// UpdateUserRequest is the request body for updating an existing user.
type UpdateUserRequest struct {
	Nickname string  `json:"nickname"`
	Email    string  `json:"email"`
	Phone    string  `json:"phone"`
	Status   int16   `json:"status"`
	RoleIDs  []int64 `json:"role_ids"`
}

// ResetPasswordRequest is the request body for resetting a user's password.
type ResetPasswordRequest struct {
	Password string `json:"password"`
}

// Response is the API response DTO for a user.
type Response struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Nickname  string    `json:"nickname"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Status    int16     `json:"status"`
	RoleIDs   []int64   `json:"role_ids"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
