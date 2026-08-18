package store

import (
	"database/sql"
	"errors"
	"time"
)

// ErrConflict indicates an optimistic-lock or state conflict.
var ErrConflict = errors.New("conflict")

func nowUTC() time.Time {
	return time.Now().UTC().Truncate(time.Second)
}

func tsOrNull(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC().Truncate(time.Second).Format(time.RFC3339)
}

func formatTime(t time.Time) string {
	return t.UTC().Truncate(time.Second).Format(time.RFC3339)
}

func parseTS(ns sql.NullString) *time.Time {
	if !ns.Valid || ns.String == "" {
		return nil
	}
	tt, err := time.Parse(time.RFC3339, ns.String)
	if err != nil {
		return nil
	}
	return &tt
}

func parseTime(s string) time.Time {
	tt, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return tt
}
