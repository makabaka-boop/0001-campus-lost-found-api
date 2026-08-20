package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"campus-lost-found/internal/model"
)

const imageCols = `id,item_id,filename,url,bytes,created_at`

type imageScanner interface {
	Scan(dest ...any) error
}

func scanImage(row imageScanner) (*model.Image, error) {
	img := &model.Image{}
	var storedURL sql.NullString
	var createdAt string
	if err := row.Scan(&img.ID, &img.ItemID, &img.Filename, &storedURL, &img.Bytes, &createdAt); err != nil {
		return nil, err
	}
	img.URL = storedURL.String
	img.CreatedAt = parseTime(createdAt)
	img.NormalizeURL()
	return img, nil
}

// InsertImage persists image metadata and sets the returned ID.
func (r *repo) InsertImage(ctx context.Context, img *model.Image) error {
	res, err := r.ex.ExecContext(ctx, `INSERT INTO images (item_id,filename,url,bytes,created_at) VALUES (?,?,?,?,?)`,
		img.ItemID, img.Filename, img.URL, img.Bytes, formatTime(img.CreatedAt))
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	img.AssignID(id)

	res, err = r.ex.ExecContext(ctx, `UPDATE images SET url=? WHERE id=?`, img.URL, img.ID)
	if err != nil {
		return err
	}
	updated, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if updated != 1 {
		return fmt.Errorf("persist image url: updated %d rows for image %d", updated, img.ID)
	}
	return nil
}

// ListImages returns image metadata for an item in insertion order.
func (r *repo) ListImages(ctx context.Context, itemID int64) ([]model.Image, error) {
	rows, err := r.ex.QueryContext(ctx, `SELECT `+imageCols+` FROM images WHERE item_id=? ORDER BY id ASC`, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Image, 0)
	for rows.Next() {
		img, err := scanImage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *img)
	}
	return out, rows.Err()
}

// GetImage returns a single image metadata record.
func (r *repo) GetImage(ctx context.Context, id int64) (*model.Image, error) {
	img, err := scanImage(r.ex.QueryRowContext(ctx, `SELECT `+imageCols+` FROM images WHERE id=?`, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return img, nil
}
