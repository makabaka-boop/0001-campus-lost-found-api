package model

import "fmt"

// CanTransitItemStatus validates an item status transition. Terminal states
// cannot move forward again, and FOUND cannot be marked RETURNED.
func CanTransitItemStatus(current, next string, itemType string) error {
	if current != ItemStatusOpen {
		return fmt.Errorf("item status %s is terminal and cannot change", current)
	}
	switch next {
	case ItemStatusClosed:
		return nil
	case ItemStatusClaimed:
		if itemType != ItemTypeFound {
			return fmt.Errorf("%s item cannot be marked CLAIMED", itemType)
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

// ItemStatusAfterClaimApproval returns the terminal status produced by an
// approved claim for the given item type.
func ItemStatusAfterClaimApproval(itemType string) (string, error) {
	switch itemType {
	case ItemTypeFound:
		return ItemStatusClaimed, nil
	case ItemTypeLost:
		return ItemStatusReturned, nil
	default:
		return "", fmt.Errorf("invalid item type %s", itemType)
	}
}
