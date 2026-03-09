// Package creator handles creator management.
package creator

// UpdateStatusRequest is the request body for updating a creator's status.
type UpdateStatusRequest struct {
	Status int16 `json:"status"`
}
