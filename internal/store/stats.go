package store

import (
	"context"

	"campus-lost-found/internal/model"
)

// Dashboard aggregates item and claim numbers for the admin overview.
func (r *repo) Dashboard(ctx context.Context) (*model.Dashboard, error) {
	d := &model.Dashboard{}
	if err := r.ex.QueryRowContext(ctx, `SELECT COUNT(*) FROM items`).Scan(&d.TotalItems); err != nil {
		return nil, err
	}
	if err := r.ex.QueryRowContext(ctx, `SELECT COUNT(*) FROM items WHERE status='OPEN'`).Scan(&d.OpenItems); err != nil {
		return nil, err
	}
	if err := r.ex.QueryRowContext(ctx, `SELECT COUNT(*) FROM claims`).Scan(&d.TotalClaims); err != nil {
		return nil, err
	}
	if err := r.ex.QueryRowContext(ctx, `SELECT COUNT(*) FROM claims WHERE status='PENDING'`).Scan(&d.PendingClaims); err != nil {
		return nil, err
	}

	var err error
	d.ByCategory, err = r.countCategories(ctx)
	if err != nil {
		return nil, err
	}
	d.ByStatus, err = r.countStatuses(ctx)
	if err != nil {
		return nil, err
	}
	d.ByType, err = r.countTypes(ctx)
	if err != nil {
		return nil, err
	}
	return d, nil
}

func (r *repo) countCategories(ctx context.Context) ([]model.CategoryCount, error) {
	rows, err := r.ex.QueryContext(ctx, `SELECT category AS k, COUNT(*) AS n FROM items GROUP BY category ORDER BY n DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.CategoryCount{}
	for rows.Next() {
		var c model.CategoryCount
		if err := rows.Scan(&c.Category, &c.Count); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *repo) countStatuses(ctx context.Context) ([]model.StatusCount, error) {
	rows, err := r.ex.QueryContext(ctx, `SELECT status AS k, COUNT(*) AS n FROM items GROUP BY status ORDER BY n DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.StatusCount{}
	for rows.Next() {
		var c model.StatusCount
		if err := rows.Scan(&c.Status, &c.Count); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *repo) countTypes(ctx context.Context) ([]model.TypeCount, error) {
	rows, err := r.ex.QueryContext(ctx, `SELECT item_type AS k, COUNT(*) AS n FROM items GROUP BY item_type ORDER BY n DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.TypeCount{}
	for rows.Next() {
		var c model.TypeCount
		if err := rows.Scan(&c.ItemType, &c.Count); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
