package store

import (
	"context"
	"database/sql"
	"errors"

	"campus-lost-found/internal/model"
)

const userCols = `id,username,display_name,password_hash,role,created_at`

// CreateUser inserts a new account and sets the returned ID.
func (r *repo) CreateUser(ctx context.Context, u *model.User) error {
	res, err := r.ex.ExecContext(ctx,
		`INSERT INTO users (username,display_name,password_hash,role,created_at) VALUES (?,?,?,?,?)`,
		u.Username, u.DisplayName, u.PasswordHash, u.Role, formatTime(u.CreatedAt))
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	u.ID = id
	return nil
}

// GetUserByUsername fetches an account by its unique username.
func (r *repo) GetUserByUsername(ctx context.Context, username string) (*model.User, error) {
	var u model.User
	var createdAt string
	err := r.ex.QueryRowContext(ctx, `SELECT `+userCols+` FROM users WHERE username=?`, username).
		Scan(&u.ID, &u.Username, &u.DisplayName, &u.PasswordHash, &u.Role, &createdAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	u.CreatedAt = parseTime(createdAt)
	return &u, nil
}

// GetUserByID fetches an account by its primary key.
func (r *repo) GetUserByID(ctx context.Context, id int64) (*model.User, error) {
	var u model.User
	var createdAt string
	err := r.ex.QueryRowContext(ctx, `SELECT `+userCols+` FROM users WHERE id=?`, id).
		Scan(&u.ID, &u.Username, &u.DisplayName, &u.PasswordHash, &u.Role, &createdAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	u.CreatedAt = parseTime(createdAt)
	return &u, nil
}

// UsernameExists reports whether a username is already taken.
func (r *repo) UsernameExists(ctx context.Context, username string) (bool, error) {
	var n int
	err := r.ex.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE username=?`, username).Scan(&n)
	return n > 0, err
}
