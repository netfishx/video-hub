package video

// UploadURLRequest is the request body for generating a presigned upload URL.
type UploadURLRequest struct {
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	CreatorID   int64  `json:"creator_id"`
}

// UploadURLResponse contains the presigned URL and metadata for a video upload.
type UploadURLResponse struct {
	UploadURL string `json:"upload_url"`
	FileURL   string `json:"file_url"`
	S3Key     string `json:"s3_key"`
}

// ConfirmUploadRequest is the request body for confirming a completed upload.
type ConfirmUploadRequest struct {
	S3Key        string   `json:"s3_key"`
	FileURL      string   `json:"file_url"`
	FileName     string   `json:"file_name"`
	FileSize     int64    `json:"file_size"`
	MimeType     string   `json:"mime_type"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	ThumbnailURL string   `json:"thumbnail_url"`
	Duration     int32    `json:"duration"`
	Tags         []string `json:"tags"`
	CreatorID    int64    `json:"creator_id"`
}

// UpdateStatusRequest is the request body for updating a video's status.
type UpdateStatusRequest struct {
	Status int16 `json:"status"`
}

// Response is the API response for a single video.
type Response struct {
	ID           int64    `json:"id"`
	S3Key        string   `json:"s3_key"`
	FileURL      string   `json:"file_url"`
	FileName     string   `json:"file_name"`
	FileSize     int64    `json:"file_size"`
	MimeType     string   `json:"mime_type"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	ThumbnailURL string   `json:"thumbnail_url"`
	Duration     int32    `json:"duration"`
	Tags         []string `json:"tags"`
	Status       int16    `json:"status"`
	CreatorID    int64    `json:"creator_id"`
	CreatorName  string   `json:"creator_name,omitempty"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
}
