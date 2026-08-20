package store

import (
	"context"
	"database/sql"
	"errors"

	"campus-lost-found/internal/model"
)

const imageCols = `id,item_id,filename,url,bytes,created_at`

// InsertImage persists image metadata and sets the returned ID.
func (r *repo) InsertImage(ctx context.Context, img *model.Image) error {
	res, err := r.ex.ExecContext(context.Background(), `INSERT INTO images (item_id,filename,url,bytes,created_at) VALUES (?,?,?,?,?)`,
		img.ItemID, img.Filename, img.URL, img.Bytes, formatTime(img.CreatedAt))
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	img.ID = id
	return nil
}

// ListImages returns image metadata for an item in insertion order.
func (r *repo) ListImages(ctx context.Context, itemID int64) ([]model.Image, error) {
	rows, err := r.ex.QueryContext(ctx, `SELECT `+imageCols+` FROM images WHERE item_id=? ORDER BY id ASC`, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Image{}
	for rows.Next() {
		var img model.Image
		var createdAt string
		if err := rows.Scan(&img.ID, &img.ItemID, &img.Filename, &img.URL, &img.Bytes, &createdAt); err != nil {
			return nil, err
		}
		img.CreatedAt = parseTime(createdAt)
		out = append(out, img)
	}
	return out, rows.Err()
}

// GetImage returns a single image metadata record.
func (r *repo) GetImage(ctx context.Context, id int64) (*model.Image, error) {
	var img model.Image
	var createdAt string
	err := r.ex.QueryRowContext(ctx, `SELECT `+imageCols+` FROM images WHERE id=?`, id).
		Scan(&img.ID, &img.ItemID, &img.Filename, &img.URL, &img.Bytes, &createdAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	img.CreatedAt = parseTime(createdAt)
	return &img, nil
}
