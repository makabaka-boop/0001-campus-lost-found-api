package model

import "fmt"

// CanTransitItemStatus validates an item status transition. Terminal states
// cannot move forward again, FOUND cannot be marked RETURNED, and LOST cannot
// be marked CLAIMED.
func CanTransitItemStatus(current, next string, itemType string) error {
	if current != ItemStatusOpen {
		return fmt.Errorf("item status %s is terminal and cannot change", current)
	}
	switch next {
	case ItemStatusClosed:
		return nil
	case ItemStatusClaimed:
		if itemType != ItemTypeFound {
			return fmt.Errorf("LOST item cannot be marked CLAIMED")
		}
		return nil
	case ItemStatusReturned:
		if itemType != ItemTypeLost {
			return fmt.Errorf("FOUND item cannot be marked RETURNED")
		}
		return nil
	default:
		return fmt.Errorf("invalid target status %s", next)
	}
}
