package service

import (
	"context"
	"errors"

	"campus-lost-found/internal/errs"
	"campus-lost-found/internal/model"
	"campus-lost-found/internal/store"
)

// Service implements business rules, state machine, audit and masking on top of Store.
type Service struct {
	store store.Store
}

func New(s store.Store) *Service {
	return &Service{store: s}
}

// Store exposes the underlying persistence layer for sibling services such as
// the auth service which reuse the same connection.
func (s *Service) Store() store.Store {
	return s.store
}

// CreateItem validates, dedups and persists a new item with its creation log.
func (s *Service) CreateItem(ctx context.Context, in model.CreateItemInput, actor model.Actor) (*model.Item, []model.ChangeLog, error) {
	if d := in.Validate(); len(d) > 0 {
		return nil, nil, errs.Validation(d)
	}
	dup, err := s.store.FindDuplicateItem(ctx, actor.ID, in.ItemType, in.Title)
	if err != nil {
		return nil, nil, err
	}
	if dup > 0 {
		return nil, nil, errs.Conflict("duplicate item")
	}

	now := nowTime()
	it := &model.Item{
		ItemType:      in.ItemType,
		Title:         in.Title,
		Category:      in.Category,
		Location:      in.Location,
		OccurredAt:    in.OccurredAt,
		ContactName:   in.ContactName,
		ContactType:   in.ContactType,
		ContactValue:  in.ContactValue,
		Description:   in.Description,
		Status:        model.ItemStatusOpen,
		PublisherID:   actor.ID,
		PublisherName: actor.Name,
		Version:       1,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	log := newLog(model.EntityItem, 0, "status", "", model.ItemStatusOpen, model.OpCreate, actor, "", now)

	err = s.store.WithTx(ctx, func(ctx context.Context, tx store.Store) error {
		if err := tx.CreateItem(ctx, it); err != nil {
			return err
		}
		log.EntityID = it.ID
		return tx.AppendChangeLogs(ctx, []model.ChangeLog{log})
	})
	if err != nil {
		return nil, nil, err
	}
	return it, []model.ChangeLog{log}, nil
}

// GetItem returns an item with contact info masked for non-admin viewers.
func (s *Service) GetItem(ctx context.Context, id int64, role string) (*model.Item, error) {
	it, err := s.store.GetItem(ctx, id)
	if err != nil {
		return nil, mapErr(err, "item")
	}
	if role != model.RoleAdmin {
		it.ContactValue = maskContact(it.ContactType, it.ContactValue)
	}
	return it, nil
}

// ListItems paginates items with contact masking for non-admins.
func (s *Service) ListItems(ctx context.Context, f store.ItemFilter, role string) (*model.ListResult, error) {
	items, total, err := s.store.ListItems(ctx, f)
	if err != nil {
		return nil, err
	}
	if role != model.RoleAdmin {
		for i := range items {
			items[i].ContactValue = maskContact(items[i].ContactType, items[i].ContactValue)
		}
	}
	return &model.ListResult{Items: items, Total: total, Page: f.Page, PageSize: f.PageSize}, nil
}

// CreateClaim submits a claim application with duplicate-protection.
func (s *Service) CreateClaim(ctx context.Context, itemID int64, in model.CreateClaimInput, actor model.Actor) (*model.Claim, error) {
	if d := in.Validate(); len(d) > 0 {
		return nil, errs.Validation(d)
	}
	it, err := s.store.GetItem(ctx, itemID)
	if err != nil {
		return nil, mapErr(err, "item")
	}
	if it.Status != model.ItemStatusOpen {
		return nil, errs.Conflict("item is not open for claims")
	}
	dup, err := s.store.HasPendingClaim(ctx, itemID, actor.ID)
	if err != nil {
		return nil, err
	}
	if dup {
		return nil, errs.Conflict("applicant already has a pending claim")
	}

	now := nowTime()
	c := &model.Claim{
		ItemID:        itemID,
		ApplicantID:   actor.ID,
		ApplicantName: in.ApplicantName,
		ContactType:   in.ContactType,
		ContactValue:  in.ContactValue,
		FeatureDesc:   in.FeatureDesc,
		Status:        model.ClaimStatusPending,
		CreatedAt:     now,
	}

	log := newLog(model.EntityClaim, 0, "status", "", model.ClaimStatusPending, model.OpCreate, actor, "", now)

	err = s.store.WithTx(ctx, func(ctx context.Context, tx store.Store) error {
		if err := tx.CreateClaim(ctx, c); err != nil {
			return err
		}
		log.EntityID = c.ID
		return tx.AppendChangeLogs(ctx, []model.ChangeLog{log})
	})
	if err != nil {
		return nil, err
	}
	return c, nil
}

// ListClaims returns the claims for an item (admin-only).
func (s *Service) ListClaims(ctx context.Context, itemID int64) ([]model.Claim, error) {
	if _, err := s.store.GetItem(ctx, itemID); err != nil {
		return nil, mapErr(err, "item")
	}
	return s.store.ListClaims(ctx, itemID)
}

// ReviewClaim approves or rejects a claim, propagating status to the item.
func (s *Service) ReviewClaim(ctx context.Context, claimID int64, action, note string, actor model.Actor) (*model.Claim, *model.Item, error) {
	cl, err := s.store.GetClaim(ctx, claimID)
	if err != nil {
		return nil, nil, mapErr(err, "claim")
	}
	if cl.Status != model.ClaimStatusPending {
		return nil, nil, errs.Conflict("claim already reviewed")
	}
	newStatus := model.ClaimStatusRejected
	if action == "approve" {
		newStatus = model.ClaimStatusApproved
	} else if action != "reject" {
		return nil, nil, errs.InvalidInput("action must be approve or reject")
	}

	it, err := s.store.GetItem(ctx, cl.ItemID)
	if err != nil {
		return nil, nil, mapErr(err, "item")
	}

	itemTarget := ""
	if newStatus == model.ClaimStatusApproved {
		// FOUND items are claimed by the applicant; LOST items are returned
		// to the applicant on approval.
		if it.ItemType == model.ItemTypeLost {
			itemTarget = model.ItemStatusReturned
		} else {
			itemTarget = model.ItemStatusClaimed
		}
		if err := model.CanTransitItemStatus(it.Status, itemTarget, it.ItemType); err != nil {
			return nil, nil, errs.Conflict(err.Error())
		}
	}

	now := nowTime()
	var cls []model.ChangeLog

	err = s.store.WithTx(ctx, func(ctx context.Context, tx store.Store) error {
		if err := tx.UpdateClaimStatus(ctx, cl.ID, newStatus, actor.ID, actor.Name, note); err != nil {
			return err
		}
		cls = append(cls, newLog(model.EntityClaim, cl.ID, "status", model.ClaimStatusPending, newStatus, model.OpReview, actor, note, now))

		if newStatus == model.ClaimStatusApproved {
			if err := tx.UpdateItemStatus(ctx, it.ID, it.Version, itemTarget); err != nil {
				return err
			}
			cls = append(cls, newLog(model.EntityItem, it.ID, "status", it.Status, itemTarget, model.OpStatusChange, actor, note, now))
			// close other pending claims of the same item
			pending, err := tx.ListPendingClaims(ctx, it.ID)
			if err != nil {
				return err
			}
			for _, p := range pending {
				if p.ID == cl.ID {
					continue
				}
				if err := tx.UpdateClaimStatus(ctx, p.ID, model.ClaimStatusRejected, actor.ID, actor.Name, "auto-closed by approval"); err != nil {
					return err
				}
				cls = append(cls, newLog(model.EntityClaim, p.ID, "status", model.ClaimStatusPending, model.ClaimStatusRejected, model.OpClose, actor, "auto-closed by approval", now))
			}
		}
		return tx.AppendChangeLogs(ctx, cls)
	})
	if err != nil {
		return nil, nil, err
	}

	updatedClaim, err := s.store.GetClaim(ctx, cl.ID)
	if err != nil {
		return nil, nil, err
	}
	updatedItem, err := s.store.GetItem(ctx, cl.ItemID)
	if err != nil {
		return nil, nil, err
	}
	return updatedClaim, updatedItem, nil
}

// UpdateItemStatus transitions an item to a terminal status (admin-only).
func (s *Service) UpdateItemStatus(ctx context.Context, itemID int64, status, reason string, actor model.Actor) (*model.Item, error) {
	it, err := s.store.GetItem(ctx, itemID)
	if err != nil {
		return nil, mapErr(err, "item")
	}
	if err := model.CanTransitItemStatus(it.Status, status, it.ItemType); err != nil {
		return nil, errs.Conflict(err.Error())
	}

	now := nowTime()
	op := model.OpStatusChange
	if status == model.ItemStatusClosed {
		op = model.OpClose
	}
	log := newLog(model.EntityItem, it.ID, "status", it.Status, status, op, actor, reason, now)

	err = s.store.WithTx(ctx, func(ctx context.Context, tx store.Store) error {
		if err := tx.UpdateItemStatus(ctx, it.ID, it.Version, status); err != nil {
			return err
		}
		return tx.AppendChangeLogs(ctx, []model.ChangeLog{log})
	})
	if err != nil {
		if errors.Is(err, store.ErrConflict) {
			return nil, errs.Conflict("version conflict")
		}
		return nil, err
	}
	return s.store.GetItem(ctx, itemID)
}

// ListChangeLogs returns the audit trail for an item.
func (s *Service) ListChangeLogs(ctx context.Context, itemID int64) ([]model.ChangeLog, error) {
	if _, err := s.store.GetItem(ctx, itemID); err != nil {
		return nil, mapErr(err, "item")
	}
	return s.store.ListChangeLogs(ctx, model.EntityItem, itemID)
}
