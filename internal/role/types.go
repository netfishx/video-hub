// Package role handles role management and Casbin policy synchronization.
package role

import "time"

// CreateRoleRequest is the request body for creating a new role.
type CreateRoleRequest struct {
	Name    string  `json:"name"`
	Code    string  `json:"code"`
	Sort    int32   `json:"sort"`
	Status  int16   `json:"status"`
	MenuIDs []int64 `json:"menu_ids"`
}

// UpdateRoleRequest is the request body for updating an existing role.
type UpdateRoleRequest struct {
	Name    string  `json:"name"`
	Code    string  `json:"code"`
	Sort    int32   `json:"sort"`
	Status  int16   `json:"status"`
	MenuIDs []int64 `json:"menu_ids"`
}

// Response is the API response DTO for a role.
type Response struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	Sort      int32     `json:"sort"`
	Status    int16     `json:"status"`
	MenuIDs   []int64   `json:"menu_ids"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
