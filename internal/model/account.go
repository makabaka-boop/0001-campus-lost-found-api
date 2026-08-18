package model

import (
	"regexp"
	"strings"
	"time"
)

// usernameRe allows alphanumerics plus underscore and dot, 3-32 chars.
var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_.]{3,32}$`)

// User is a registered account with a hashed password and a role.
type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	DisplayName  string    `json:"display_name"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

// RegisterInput is the payload for creating an account.
type RegisterInput struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

// Validate checks register payloads, returning field-level details.
func (in *RegisterInput) Validate() map[string]any {
	d := map[string]any{}
	in.Username = strings.TrimSpace(in.Username)
	in.DisplayName = strings.TrimSpace(in.DisplayName)
	if in.Username == "" {
		d["username"] = "required"
	} else if !usernameRe.MatchString(in.Username) {
		d["username"] = "3-32 chars, letters digits underscore dot"
	}
	if len(in.Password) < 8 {
		d["password"] = "min 8 chars"
	}
	if in.DisplayName == "" {
		d["display_name"] = "required"
	} else if len([]rune(in.DisplayName)) > 50 {
		d["display_name"] = "max 50 chars"
	}
	return d
}

// LoginInput is the payload for authenticating an existing account.
type LoginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Validate checks login payloads.
func (in *LoginInput) Validate() map[string]any {
	d := map[string]any{}
	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" {
		d["username"] = "required"
	}
	if in.Password == "" {
		d["password"] = "required"
	}
	return d
}
