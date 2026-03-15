package types

import "time"

// ImagePullRequest is the request body for pulling an image.
type ImagePullRequest struct {
	Reference string `json:"reference"`
	Platform  string `json:"platform,omitempty"`
}

// ImagePullProgress represents a progress update during image pull.
type ImagePullProgress struct {
	Status string `json:"status"`
	Detail string `json:"detail,omitempty"`
	Error  string `json:"error,omitempty"`
}

// ImageInfo represents an image's metadata.
type ImageInfo struct {
	ID        string    `json:"id"`
	Reference string    `json:"reference"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"created_at"`
}

// ImageRemoveResponse is returned after removing an image.
type ImageRemoveResponse struct {
	Deleted string `json:"deleted"`
}
