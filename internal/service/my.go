package service

import (
	"context"
	"time"

	"campus-lost-found/internal/model"
	"campus-lost-found/internal/store"
)

// MyItemsPaginated returns a publisher's own records with pagination.
func (s *Service) MyItemsPaginated(ctx context.Context, publisherID string, page, pageSize int) (model.MyListResult, error) {
	page, pageSize = normalizePage(page, pageSize)
	offset := (page - 1) * pageSize
	items, err := s.store.ListItemsByPublisher(ctx, publisherID, offset, pageSize)
	if err != nil {
		return model.MyListResult{}, err
	}
	total, err := s.store.CountItemsByPublisher(ctx, publisherID)
	if err != nil {
		return model.MyListResult{}, err
	}
	return model.MyListResult{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// MyClaimsPaginated returns an applicant's own claims with pagination.
func (s *Service) MyClaimsPaginated(ctx context.Context, applicantID string, page, pageSize int) (model.MyClaimListResult, error) {
	page, pageSize = normalizePage(page, pageSize)
	offset := (page - 1) * pageSize
	claims, err := s.store.ListClaimsByApplicant(ctx, applicantID, offset, pageSize)
	if err != nil {
		return model.MyClaimListResult{}, err
	}
	total, err := s.store.CountClaimsByApplicant(ctx, applicantID)
	if err != nil {
		return model.MyClaimListResult{}, err
	}
	return model.MyClaimListResult{Claims: claims, Total: total, Page: page, PageSize: pageSize}, nil
}

// CloseExpired marks OPEN items untouched past the threshold as CLOSED.
// It is invoked by the background worker on a fixed interval. The returned
// count is the number of items actually closed in this run.
func (s *Service) CloseExpired(ctx context.Context, threshold time.Duration, author model.Actor) (int, error) {
	cutoff := nowTime().Add(-threshold)
	ids, err := s.store.ListExpiredOpen(ctx, cutoff.Format(time.RFC3339), 100)
	if err != nil {
		return 0, err
	}

	closed := 0
	for _, id := range ids {
		it, err := s.store.GetItem(ctx, id)
		if err != nil {
			continue
		}
		if err := model.CanTransitItemStatus(it.Status, model.ItemStatusClosed, it.ItemType); err != nil {
			continue
		}
		log := newLog(model.EntityItem, it.ID, "status", it.Status, model.ItemStatusClosed, model.OpClose, author, "expired auto-close", nowTime())
		err = s.store.WithTx(ctx, func(ctx context.Context, tx store.Store) error {
			if err := tx.UpdateItemStatus(ctx, it.ID, it.Version, model.ItemStatusClosed); err != nil {
				return err
			}
			return tx.AppendChangeLogs(ctx, []model.ChangeLog{log})
		})
		if err != nil {
			continue
		}
		closed++
	}
	return closed, nil
}
