package store

import (
	"context"
	"database/sql"

	"campus-lost-found/internal/model"
	_ "modernc.org/sqlite"
)

// executor abstracts *sql.DB and *sql.Tx for shared query methods.
type executor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// ItemFilter carries list-query filters.
type ItemFilter struct {
	ItemType string
	Category string
	Keyword  string
	Status   string
	Page     int
	PageSize int
}

// Store is the persistence abstraction used by the service layer.
type Store interface {
	CreateItem(ctx context.Context, it *model.Item) error
	// GetItem returns an error matching ErrNotFound when id does not exist.
	GetItem(ctx context.Context, id int64) (*model.Item, error)
	ListItems(ctx context.Context, f ItemFilter) ([]model.Item, int64, error)
	UpdateItemStatus(ctx context.Context, id, version int64, status string) error
	FindDuplicateItem(ctx context.Context, publisherID, itemType, title string) (int64, error)

	CreateClaim(ctx context.Context, c *model.Claim) error
	ListClaims(ctx context.Context, itemID int64) ([]model.Claim, error)
	// GetClaim returns an error matching ErrNotFound when id does not exist.
	GetClaim(ctx context.Context, id int64) (*model.Claim, error)
	HasPendingClaim(ctx context.Context, itemID int64, applicantID string) (bool, error)
	ListPendingClaims(ctx context.Context, itemID int64) ([]model.Claim, error)
	UpdateClaimStatus(ctx context.Context, id int64, status, reviewerID, reviewerName, note string) error

	AppendChangeLogs(ctx context.Context, logs []model.ChangeLog) error
	ListChangeLogs(ctx context.Context, entityType string, entityID int64) ([]model.ChangeLog, error)

	Dashboard(ctx context.Context) (*model.Dashboard, error)
	ListItemsByPublisher(ctx context.Context, publisherID string, offset, limit int) ([]model.MyItemSummary, error)
	CountItemsByPublisher(ctx context.Context, publisherID string) (int64, error)
	ListClaimsByApplicant(ctx context.Context, applicantID string, offset, limit int) ([]model.MyClaimSummary, error)
	CountClaimsByApplicant(ctx context.Context, applicantID string) (int64, error)
	ListExpiredOpen(ctx context.Context, cutoff string, limit int) ([]int64, error)

	InsertImage(ctx context.Context, img *model.Image) error
	ListImages(ctx context.Context, itemID int64) ([]model.Image, error)
	// GetImage returns an error matching ErrNotFound when id does not exist.
	GetImage(ctx context.Context, id int64) (*model.Image, error)

	CreateUser(ctx context.Context, u *model.User) error
	// User lookups return an error matching ErrNotFound when no user matches.
	GetUserByUsername(ctx context.Context, username string) (*model.User, error)
	GetUserByID(ctx context.Context, id int64) (*model.User, error)
	UsernameExists(ctx context.Context, username string) (bool, error)

	WithTx(ctx context.Context, fn func(ctx context.Context, tx Store) error) error
}

// repo holds the data-access methods shared by DB and transaction stores.
type repo struct {
	ex executor
}

// DB is the concrete SQLite-backed store.
type DB struct {
	db *sql.DB
	repo
}

// New opens the SQLite database and applies migrations.
func New(path string) (*DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := execPragmas(db); err != nil {
		db.Close()
		return nil, err
	}
	s := &DB{db: db, repo: repo{ex: db}}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func execPragmas(db *sql.DB) error {
	pragmas := []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA foreign_keys=ON",
		"PRAGMA busy_timeout=5000",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			return err
		}
	}
	return nil
}

func (s *DB) Close() error { return s.db.Close() }
