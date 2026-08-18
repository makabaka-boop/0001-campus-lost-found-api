package model

import "time"

// Item types.
const (
	ItemTypeLost  = "LOST"
	ItemTypeFound = "FOUND"
)

// Item statuses.
const (
	ItemStatusOpen     = "OPEN"
	ItemStatusClaimed  = "CLAIMED"
	ItemStatusReturned = "RETURNED"
	ItemStatusClosed   = "CLOSED"
)

// Claim statuses.
const (
	ClaimStatusPending  = "PENDING"
	ClaimStatusApproved = "APPROVED"
	ClaimStatusRejected = "REJECTED"
)

// Contact types.
const (
	ContactPhone  = "PHONE"
	ContactWechat = "WECHAT"
	ContactEmail  = "EMAIL"
	ContactQQ     = "QQ"
)

// ChangeLog entity types and operations.
const (
	EntityItem  = "ITEM"
	EntityClaim = "CLAIM"

	OpCreate       = "CREATE"
	OpStatusChange = "STATUS_CHANGE"
	OpReview       = "REVIEW"
	OpClose        = "CLOSE"
)

// Roles.
const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

// Item is a lost/found record.
type Item struct {
	ID            int64      `json:"id"`
	ItemType      string     `json:"item_type"`
	Title         string     `json:"title"`
	Category      string     `json:"category"`
	Location      string     `json:"location"`
	OccurredAt    *time.Time `json:"occurred_at"`
	ContactName   string     `json:"contact_name"`
	ContactType   string     `json:"contact_type"`
	ContactValue  string     `json:"contact_value"`
	Description   string     `json:"description"`
	Status        string     `json:"status"`
	PublisherID   string     `json:"publisher_id"`
	PublisherName string     `json:"publisher_name"`
	Version       int64      `json:"version"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// Claim is an application to claim an item.
type Claim struct {
	ID            int64      `json:"id"`
	ItemID        int64      `json:"item_id"`
	ApplicantID   string     `json:"applicant_id"`
	ApplicantName string     `json:"applicant_name"`
	ContactType   string     `json:"contact_type"`
	ContactValue  string     `json:"contact_value"`
	FeatureDesc   string     `json:"feature_desc"`
	Status        string     `json:"status"`
	ReviewerID    string     `json:"reviewer_id"`
	ReviewerName  string     `json:"reviewer_name"`
	ReviewNote    string     `json:"review_note"`
	CreatedAt     time.Time  `json:"created_at"`
	ReviewedAt    *time.Time `json:"reviewed_at"`
}

// ChangeLog is an audit entry recording a field change.
type ChangeLog struct {
	ID           int64     `json:"id"`
	EntityType   string    `json:"entity_type"`
	EntityID     int64     `json:"entity_id"`
	Field        string    `json:"field"`
	OldValue     string    `json:"old_value"`
	NewValue     string    `json:"new_value"`
	Operation    string    `json:"operation"`
	OperatorID   string    `json:"operator_id"`
	OperatorName string    `json:"operator_name"`
	Reason       string    `json:"reason"`
	CreatedAt    time.Time `json:"created_at"`
}

// Actor identifies the user performing an operation.
type Actor struct {
	ID   string
	Name string
	Role string
}

// ListResult is a pagination response envelope.
type ListResult struct {
	Items    []Item `json:"items"`
	Total    int64  `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}
