// Package review handles the video review workflow.
package review

import "time"

// Request is the request body for reviewing a video.
type Request struct {
	Action string `json:"action"` // "approve" or "reject"
	Reason string `json:"reason"` // required when action is "reject"
}

// TaskDetail contains full detail for a review task.
type TaskDetail struct {
	Video         VideoInfo    `json:"video"`
	Creator       CreatorInfo  `json:"creator"`
	ReviewRecords []RecordInfo `json:"review_records"`
}

// VideoInfo is the video portion of a review task detail.
type VideoInfo struct {
	ID           int64     `json:"id"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	FileURL      string    `json:"file_url"`
	ThumbnailURL string    `json:"thumbnail_url"`
	Duration     int32     `json:"duration"`
	Tags         []string  `json:"tags"`
	Status       int16     `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

// CreatorInfo is the creator portion of a review task detail.
type CreatorInfo struct {
	ID             int64  `json:"id"`
	Nickname       string `json:"nickname"`
	AvatarURL      string `json:"avatar_url"`
	VideoCount     int32  `json:"video_count"`
	PublishedCount int32  `json:"published_count"`
}

// RecordInfo is a single review record in a task detail.
type RecordInfo struct {
	ID           int64     `json:"id"`
	ReviewerName string    `json:"reviewer_name"`
	Action       string    `json:"action"`
	Reason       string    `json:"reason"`
	CreatedAt    time.Time `json:"created_at"`
}
