package store

import (
	"context"
	"database/sql"
	"errors"

	"campus-lost-found/internal/model"
)

const claimCols = `id,item_id,applicant_id,applicant_name,contact_type,contact_value,feature_desc,status,reviewer_id,reviewer_name,review_note,created_at,reviewed_at`

type claimScanner interface {
	Scan(dest ...any) error
}

func scanClaim(row claimScanner) (*model.Claim, error) {
	c := &model.Claim{}
	var reviewedAt sql.NullString
	var createdAt string
	if err := row.Scan(&c.ID, &c.ItemID, &c.ApplicantID, &c.ApplicantName, &c.ContactType, &c.ContactValue,
		&c.FeatureDesc, &c.Status, &c.ReviewerID, &c.ReviewerName, &c.ReviewNote, &createdAt, &reviewedAt); err != nil {
		return nil, err
	}
	c.CreatedAt = parseTime(createdAt)
	c.ReviewedAt = parseTS(reviewedAt)
	return c, nil
}

func (r *repo) CreateClaim(ctx context.Context, c *model.Claim) error {
	res, err := r.ex.ExecContext(ctx, `INSERT INTO claims
		(item_id,applicant_id,applicant_name,contact_type,contact_value,feature_desc,status,reviewer_id,reviewer_name,review_note,created_at,reviewed_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		c.ItemID, c.ApplicantID, c.ApplicantName, c.ContactType, c.ContactValue, c.FeatureDesc,
		c.Status, c.ReviewerID, c.ReviewerName, c.ReviewNote, formatTime(c.CreatedAt), tsOrNull(c.ReviewedAt))
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	c.ID = id
	return nil
}

func (r *repo) GetClaim(ctx context.Context, id int64) (*model.Claim, error) {
	c, err := scanClaim(r.ex.QueryRowContext(ctx, `SELECT `+claimCols+` FROM claims WHERE id=?`, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return c, nil
}

func (r *repo) listClaims(ctx context.Context, itemID int64, status string) ([]model.Claim, error) {
	q := `SELECT ` + claimCols + ` FROM claims WHERE item_id=?`
	args := []any{itemID}
	if status != "" {
		q += ` AND status=?`
		args = append(args, status)
	}
	q += ` ORDER BY id DESC`
	rows, err := r.ex.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Claim
	for rows.Next() {
		c, err := scanClaim(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

func (r *repo) ListClaims(ctx context.Context, itemID int64) ([]model.Claim, error) {
	return r.listClaims(ctx, itemID, "")
}

func (r *repo) ListPendingClaims(ctx context.Context, itemID int64) ([]model.Claim, error) {
	return r.listClaims(ctx, itemID, model.ClaimStatusPending)
}

func (r *repo) HasPendingClaim(ctx context.Context, itemID int64, applicantID string) (bool, error) {
	var n int
	err := r.ex.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM claims WHERE item_id=? AND applicant_id=? AND status='PENDING'`,
		itemID, applicantID).Scan(&n)
	return n > 0, err
}

func (r *repo) UpdateClaimStatus(ctx context.Context, id int64, status, reviewerID, reviewerName, note string) error {
	res, err := r.ex.ExecContext(ctx,
		`UPDATE claims SET status=?, reviewer_id=?, reviewer_name=?, review_note=?, reviewed_at=? WHERE id=? AND status='PENDING'`,
		status, reviewerID, reviewerName, note, nowUTC(), id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrConflict
	}
	return nil
}
