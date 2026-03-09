// Package oplog provides operation logging functionality.
package oplog

// ListRequest holds pagination parameters for listing operation logs.
type ListRequest struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}
