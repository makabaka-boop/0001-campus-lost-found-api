package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var (
	// ErrNotFound is the storage-layer sentinel returned when a requested
	// record does not exist.
	ErrNotFound = errors.New("not found")

	// ErrConflict indicates an optimistic-lock or state conflict.
	ErrConflict = errors.New("conflict")
)

// NotFoundError identifies the record lookup that failed while preserving
// compatibility with errors.Is(err, ErrNotFound).
type NotFoundError struct {
	Resource string
	Key      any
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s %v: %s", e.Resource, e.Key, ErrNotFound)
}

func (e *NotFoundError) Unwrap() error {
	return ErrNotFound
}

// normalizeLookupError establishes the Store contract for single-record
// queries: database/sql's driver-specific absence signal must not escape the
// persistence boundary.
func normalizeLookupError(err error, resource string, key any) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return &NotFoundError{Resource: resource, Key: key}
	}
	return err
}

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
