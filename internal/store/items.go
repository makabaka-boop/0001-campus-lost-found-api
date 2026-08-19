package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"campus-lost-found/internal/model"
)

var ErrNotFound = errors.New("not found")

const itemCols = `id,item_type,title,category,location,occurred_at,contact_name,contact_type,contact_value,description,status,publisher_id,publisher_name,version,created_at,updated_at`

type itemScanner interface {
	Scan(dest ...any) error
}

func scanItem(row itemScanner) (*model.Item, error) {
	it := &model.Item{}
	var occurredAt sql.NullString
	var createdAt, updatedAt string
	if err := row.Scan(&it.ID, &it.ItemType, &it.Title, &it.Category, &it.Location, &occurredAt,
		&it.ContactName, &it.ContactType, &it.ContactValue, &it.Description, &it.Status,
		&it.PublisherID, &it.PublisherName, &it.Version, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	it.OccurredAt = parseTS(occurredAt)
	it.CreatedAt = parseTime(createdAt)
	it.UpdatedAt = parseTime(updatedAt)
	return it, nil
}

func (r *repo) CreateItem(ctx context.Context, it *model.Item) error {
	res, err := r.ex.ExecContext(ctx, `INSERT INTO items
		(item_type,title,category,location,occurred_at,contact_name,contact_type,contact_value,description,status,publisher_id,publisher_name,version,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		it.ItemType, it.Title, it.Category, it.Location, tsOrNull(it.OccurredAt),
		it.ContactName, it.ContactType, it.ContactValue, it.Description, it.Status,
		it.PublisherID, it.PublisherName, it.Version, formatTime(it.CreatedAt), formatTime(it.UpdatedAt))
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	it.ID = id
	return nil
}

func (r *repo) GetItem(ctx context.Context, id int64) (*model.Item, error) {
	it, err := scanItem(r.ex.QueryRowContext(ctx, `SELECT `+itemCols+` FROM items WHERE id=?`, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return it, nil
}

func (r *repo) ListItems(ctx context.Context, f ItemFilter) ([]model.Item, int64, error) {
	where := []string{"1=1"}
	args := []any{}
	if f.ItemType != "" {
		where = append(where, "item_type=?")
		args = append(args, f.ItemType)
	}
	if f.Category != "" {
		where = append(where, "category=?")
		args = append(args, f.Category)
	}
	if f.Status != "" {
		where = append(where, "status=?")
		args = append(args, f.Status)
	}
	if f.Keyword != "" {
		where = append(where, "(title LIKE ? OR description LIKE ? OR location LIKE ?)")
		kw := "%" + f.Keyword + "%"
		args = append(args, kw, kw, kw)
	}
	whereClause := strings.Join(where, " AND ")

	var total int64
	if err := r.ex.QueryRowContext(ctx, "SELECT COUNT(*) FROM items WHERE "+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (f.Page - 1) * f.PageSize
	queryArgs := append(append([]any{}, args...), f.PageSize, offset)
	rows, err := r.ex.QueryContext(ctx,
		`SELECT `+itemCols+` FROM items WHERE `+whereClause+` ORDER BY id DESC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.Item, 0, f.PageSize)
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *it)
	}
	return items, total, rows.Err()
}

func (r *repo) UpdateItemStatus(ctx context.Context, id, version int64, status string) error {
	res, err := r.ex.ExecContext(ctx,
		`UPDATE items SET status=?, version=version+1, updated_at=? WHERE id=? AND version=?`,
		status, time.Now().UTC().Truncate(time.Second), id, version)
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

func (r *repo) FindDuplicateItem(ctx context.Context, publisherID, itemType, title string) (int64, error) {
	var id int64
	const query = `SELECT id
		FROM items
		WHERE publisher_id=?
		  AND item_type=?
		  AND title=?
		  AND status=?
		ORDER BY id DESC LIMIT 1`
	err := r.ex.QueryRowContext(ctx, query,
		publisherID, itemType, title, model.ItemStatusOpen).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}
	return id, nil
}
