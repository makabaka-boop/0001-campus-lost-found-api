package service

import (
	"errors"
	"time"

	"campus-lost-found/internal/errs"
	"campus-lost-found/internal/model"
	"campus-lost-found/internal/store"
)

func nowTime() time.Time {
	return time.Now().UTC().Truncate(time.Second)
}

// normalizePage coerces pagination inputs into safe bounds shared by list paths.
func normalizePage(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

// newLog builds a ChangeLog entry with common audit fields populated.
func newLog(entityType string, entityID int64, field, oldV, newV, op string, actor model.Actor, reason string, now time.Time) model.ChangeLog {
	return model.ChangeLog{
		EntityType:   entityType,
		EntityID:     entityID,
		Field:        field,
		OldValue:     oldV,
		NewValue:     newV,
		Operation:    op,
		OperatorID:   actor.ID,
		OperatorName: actor.Name,
		Reason:       reason,
		CreatedAt:    now,
	}
}

// mapErr translates storage-level errors into business errors.
func mapErr(err error, entity string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, store.ErrNotFound) {
		return errs.NotFound(entity)
	}
	if errors.Is(err, store.ErrConflict) {
		return errs.Conflict("version or state conflict")
	}
	if _, ok := err.(*errs.Error); ok {
		return err
	}
	return err
}

// maskContact hides sensitive contact info for non-admin viewers.
func maskContact(contactType, value string) string {
	if value == "" {
		return ""
	}
	switch contactType {
	case model.ContactPhone:
		if len(value) >= 7 {
			return value[:3] + "****" + value[len(value)-4:]
		}
		return "****"
	case model.ContactEmail:
		at := -1
		for i, c := range value {
			if c == '@' {
				at = i
				break
			}
		}
		if at > 1 {
			return value[:2] + "****" + value[at:]
		}
		return "****"
	default:
		if len([]rune(value)) > 2 {
			r := []rune(value)
			return string(r[0]) + "****"
		}
		return "****"
	}
}
