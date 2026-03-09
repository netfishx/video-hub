// Package dashboard provides statistics and reporting.
package dashboard

// StatusCount represents the count of videos in a given status.
type StatusCount struct {
	Status int16 `json:"status"`
	Count  int64 `json:"count"`
}

// StatsResponse is the response payload for the dashboard stats endpoint.
type StatsResponse struct {
	TodayPending  int64         `json:"today_pending"`
	TodayReviewed int64         `json:"today_reviewed"`
	TodayApproved int64         `json:"today_approved"`
	ApprovalRate  float64       `json:"approval_rate"`
	StatusCounts  []StatusCount `json:"status_counts"`
}
