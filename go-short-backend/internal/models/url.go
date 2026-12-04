package models

import "time"

type URL struct {
	ID           int64      `json:"id"`
	LongURL      string     `json:"long_url"`
	ClickCount   int64      `json:"click_count"`
	LastAccessed *time.Time `json:"last_accessed"`
	ExpiresAt    *time.Time `json:"expires_at"`
}

type CreateURLRequest struct {
	URL string `json:"url"`
}
