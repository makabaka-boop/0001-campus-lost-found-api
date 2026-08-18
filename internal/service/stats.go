package service

import (
	"context"

	"campus-lost-found/internal/model"
)

// Dashboard returns the admin overview aggregation.
func (s *Service) Dashboard(ctx context.Context) (*model.Dashboard, error) {
	return s.store.Dashboard(ctx)
}
