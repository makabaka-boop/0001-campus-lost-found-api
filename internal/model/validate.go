package model

import (
	"regexp"
	"strings"
	"time"
)

var (
	emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	phoneRe = regexp.MustCompile(`^1[0-9]{10}$`)
)

// ValidCategories is the whitelist of allowed item categories.
var ValidCategories = []string{
	"证卡", "手机", "电脑", "数码", "钱包", "钥匙", "书籍", "文具",
	"衣物", "箱包", "雨伞", "水杯", "运动", "乐器", "首饰", "其他",
}

// IsValidCategory reports whether c is in the whitelist.
func IsValidCategory(c string) bool {
	for _, v := range ValidCategories {
		if v == c {
			return true
		}
	}
	return false
}

func IsValidItemType(t string) bool {
	return t == ItemTypeLost || t == ItemTypeFound
}

// ValidContactTypes is the whitelist of contact types.
var ValidContactTypes = []string{ContactPhone, ContactWechat, ContactEmail, ContactQQ}

func IsValidContactType(t string) bool {
	for _, v := range ValidContactTypes {
		if v == t {
			return true
		}
	}
	return false
}

// ValidateContactValue checks a contact value against its declared type.
func ValidateContactValue(contactType, value string) bool {
	switch contactType {
	case ContactPhone:
		return phoneRe.MatchString(value)
	case ContactEmail:
		return emailRe.MatchString(value)
	case ContactWechat, ContactQQ:
		return strings.TrimSpace(value) != ""
	default:
		return false
	}
}

// CreateItemInput is the validated payload for creating an item.
type CreateItemInput struct {
	ItemType     string     `json:"item_type"`
	Title        string     `json:"title"`
	Category     string     `json:"category"`
	Location     string     `json:"location"`
	OccurredAt   *time.Time `json:"occurred_at"`
	ContactName  string     `json:"contact_name"`
	ContactType  string     `json:"contact_type"`
	ContactValue string     `json:"contact_value"`
	Description  string     `json:"description"`
}

// Validate checks required fields and formats, returning field-level details.
func (in *CreateItemInput) Validate() map[string]any {
	d := map[string]any{}
	in.Title = strings.TrimSpace(in.Title)
	in.Location = strings.TrimSpace(in.Location)
	in.ContactName = strings.TrimSpace(in.ContactName)
	in.ContactValue = strings.TrimSpace(in.ContactValue)

	if in.ItemType == "" {
		d["item_type"] = "required"
	} else if !IsValidItemType(in.ItemType) {
		d["item_type"] = "must be LOST or FOUND"
	}
	if in.Title == "" {
		d["title"] = "required"
	} else if len([]rune(in.Title)) > 100 {
		d["title"] = "max 100 chars"
	}
	if in.Category == "" {
		d["category"] = "required"
	} else if !IsValidCategory(in.Category) {
		d["category"] = "invalid category"
	}
	if in.Location == "" {
		d["location"] = "required"
	} else if len([]rune(in.Location)) > 100 {
		d["location"] = "max 100 chars"
	}
	if in.ContactName == "" {
		d["contact_name"] = "required"
	}
	if in.ContactType == "" {
		d["contact_type"] = "required"
	} else if !IsValidContactType(in.ContactType) {
		d["contact_type"] = "invalid contact type"
	} else if in.ContactValue == "" {
		d["contact_value"] = "required"
	} else if !ValidateContactValue(in.ContactType, in.ContactValue) {
		d["contact_value"] = "invalid format for " + in.ContactType
	}
	if len([]rune(in.Description)) > 1000 {
		d["description"] = "max 1000 chars"
	}
	if in.OccurredAt != nil && in.OccurredAt.After(time.Now()) {
		d["occurred_at"] = "must not be in the future"
	}
	return d
}

// CreateClaimInput is the validated payload for submitting a claim.
type CreateClaimInput struct {
	ApplicantName string `json:"applicant_name"`
	ContactType   string `json:"contact_type"`
	ContactValue  string `json:"contact_value"`
	FeatureDesc   string `json:"feature_desc"`
}

func (in *CreateClaimInput) Validate() map[string]any {
	d := map[string]any{}
	in.ApplicantName = strings.TrimSpace(in.ApplicantName)
	in.ContactValue = strings.TrimSpace(in.ContactValue)
	in.FeatureDesc = strings.TrimSpace(in.FeatureDesc)

	if in.ApplicantName == "" {
		d["applicant_name"] = "required"
	}
	if in.ContactType == "" {
		d["contact_type"] = "required"
	} else if !IsValidContactType(in.ContactType) {
		d["contact_type"] = "invalid contact type"
	} else if in.ContactValue == "" {
		d["contact_value"] = "required"
	} else if !ValidateContactValue(in.ContactType, in.ContactValue) {
		d["contact_value"] = "invalid format for " + in.ContactType
	}
	if in.FeatureDesc == "" {
		d["feature_desc"] = "required"
	} else if len([]rune(in.FeatureDesc)) > 1000 {
		d["feature_desc"] = "max 1000 chars"
	}
	return d
}
