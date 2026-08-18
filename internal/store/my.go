package store

import (
	"context"
	"database/sql"

	"campus-lost-found/internal/model"
)

// ListItemsByPublisher returns summaries of a publisher's own records.
func (r *repo) ListItemsByPublisher(ctx context.Context, publisherID string, offset, limit int) ([]model.MyItemSummary, error) {
	rows, err := r.ex.QueryContext(ctx, `
		SELECT i.id, i.item_type, i.title, i.category, i.location, i.occurred_at, i.status,
		       i.version, i.created_at, i.updated_at,
		       (SELECT COUNT(*) FROM claims c WHERE c.item_id = i.id) AS claim_count
		FROM items i
		WHERE i.publisher_id = ?
		ORDER BY i.id DESC
		LIMIT ? OFFSET ?`, publisherID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.MyItemSummary{}
	for rows.Next() {
		var it model.MyItemSummary
		var occurredAt sql.NullString
		var createdAt, updatedAt string
		if err := rows.Scan(&it.ID, &it.ItemType, &it.Title, &it.Category, &it.Location, &occurredAt,
			&it.Status, &it.Version, &createdAt, &updatedAt, &it.ClaimCount); err != nil {
			return nil, err
		}
		it.OccurredAt = parseTS(occurredAt)
		it.CreatedAt = parseTime(createdAt)
		it.UpdatedAt = parseTime(updatedAt)
		out = append(out, it)
	}
	return out, rows.Err()
}

// CountItemsByPublisher returns the total number of a publisher's records.
func (r *repo) CountItemsByPublisher(ctx context.Context, publisherID string) (int64, error) {
	var n int64
	err := r.ex.QueryRowContext(ctx, `SELECT COUNT(*) FROM items WHERE publisher_id=?`, publisherID).Scan(&n)
	return n, err
}

// ListClaimsByApplicant returns summaries of an applicant's own claims.
func (r *repo) ListClaimsByApplicant(ctx context.Context, applicantID string, offset, limit int) ([]model.MyClaimSummary, error) {
	rows, err := r.ex.QueryContext(ctx, `
		SELECT c.id, c.item_id, i.title, i.item_type, i.category, c.status,
		       c.review_note, c.reviewed_at, c.created_at
		FROM claims c
		JOIN items i ON i.id = c.item_id
		WHERE c.applicant_id = ?
		ORDER BY c.id DESC
		LIMIT ? OFFSET ?`, applicantID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.MyClaimSummary{}
	for rows.Next() {
		var it model.MyClaimSummary
		var reviewedAt sql.NullString
		var createdAt string
		if err := rows.Scan(&it.ID, &it.ItemID, &it.ItemTitle, &it.ItemType, &it.Category,
			&it.Status, &it.ReviewNote, &reviewedAt, &createdAt); err != nil {
			return nil, err
		}
		it.ReviewedAt = parseTS(reviewedAt)
		it.CreatedAt = parseTime(createdAt)
		out = append(out, it)
	}
	return out, rows.Err()
}

// CountClaimsByApplicant returns the total number of an applicant's claims.
func (r *repo) CountClaimsByApplicant(ctx context.Context, applicantID string) (int64, error) {
	var n int64
	err := r.ex.QueryRowContext(ctx, `SELECT COUNT(*) FROM claims WHERE applicant_id=?`, applicantID).Scan(&n)
	return n, err
}

// ListExpiredOpen returns IDs of OPEN items last updated before the cutoff.
func (r *repo) ListExpiredOpen(ctx context.Context, cutoff string, limit int) ([]int64, error) {
	rows, err := r.ex.QueryContext(ctx,
		`SELECT id FROM items WHERE status='OPEN' AND updated_at < ? ORDER BY id ASC LIMIT ?`, cutoff, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
