package model

import "time"

// CategoryCount is one bucket of the admin dashboard aggregation.
type CategoryCount struct {
	Category string `json:"category"`
	Count    int64  `json:"count"`
}

// StatusCount is one bucket of the status aggregation.
type StatusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

// TypeCount is one bucket of the type aggregation.
type TypeCount struct {
	ItemType string `json:"item_type"`
	Count    int64  `json:"count"`
}

// Dashboard is the admin-oriented overview returned by the stats endpoint.
type Dashboard struct {
	TotalItems    int64           `json:"total_items"`
	OpenItems     int64           `json:"open_items"`
	TotalClaims   int64           `json:"total_claims"`
	PendingClaims int64           `json:"pending_claims"`
	ByCategory    []CategoryCount `json:"by_category"`
	ByStatus      []StatusCount   `json:"by_status"`
	ByType        []TypeCount     `json:"by_type"`
}

// MyItemSummary is a trimmed projection for a publisher's own records.
type MyItemSummary struct {
	ID         int64      `json:"id"`
	ItemType   string     `json:"item_type"`
	Title      string     `json:"title"`
	Category   string     `json:"category"`
	Location   string     `json:"location"`
	OccurredAt *time.Time `json:"occurred_at"`
	Status     string     `json:"status"`
	Version    int64      `json:"version"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	ClaimCount int64      `json:"claim_count"`
}

// MyClaimSummary is a trimmed projection for an applicant's own claims.
type MyClaimSummary struct {
	ID         int64      `json:"id"`
	ItemID     int64      `json:"item_id"`
	ItemTitle  string     `json:"item_title"`
	ItemType   string     `json:"item_type"`
	Category   string     `json:"category"`
	Status     string     `json:"status"`
	ReviewNote string     `json:"review_note"`
	ReviewedAt *time.Time `json:"reviewed_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

// Image is metadata for an uploaded item image stored on disk.
type Image struct {
	ID        int64     `json:"id"`
	ItemID    int64     `json:"item_id"`
	Filename  string    `json:"filename"`
	URL       string    `json:"url"`
	Bytes     int64     `json:"bytes"`
	CreatedAt time.Time `json:"created_at"`
}

// MyListResult envelopes a paginated "my items" response.
type MyListResult struct {
	Items    []MyItemSummary `json:"items"`
	Total    int64           `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

// MyClaimListResult envelopes a paginated "my claims" response.
type MyClaimListResult struct {
	Claims   []MyClaimSummary `json:"claims"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}
