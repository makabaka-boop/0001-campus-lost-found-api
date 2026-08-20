package store

import "campus-lost-found/internal/model"

// migrate applies the versioned schema. Version is tracked in the meta table.
func (s *DB) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS meta (key TEXT PRIMARY KEY, value TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			item_type TEXT NOT NULL,
			title TEXT NOT NULL,
			category TEXT NOT NULL,
			location TEXT NOT NULL,
			occurred_at TEXT,
			contact_name TEXT NOT NULL,
			contact_type TEXT NOT NULL,
			contact_value TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'OPEN',
			publisher_id TEXT NOT NULL,
			publisher_name TEXT NOT NULL,
			version INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_items_type ON items(item_type)`,
		`CREATE INDEX IF NOT EXISTS idx_items_category ON items(category)`,
		`CREATE INDEX IF NOT EXISTS idx_items_status ON items(status)`,
		`CREATE TABLE IF NOT EXISTS claims (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			item_id INTEGER NOT NULL REFERENCES items(id),
			applicant_id TEXT NOT NULL,
			applicant_name TEXT NOT NULL,
			contact_type TEXT NOT NULL,
			contact_value TEXT NOT NULL,
			feature_desc TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'PENDING',
			reviewer_id TEXT NOT NULL DEFAULT '',
			reviewer_name TEXT NOT NULL DEFAULT '',
			review_note TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			reviewed_at TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_claims_item ON claims(item_id)`,
		`CREATE INDEX IF NOT EXISTS idx_claims_status ON claims(status)`,
		`CREATE TABLE IF NOT EXISTS changelogs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			entity_type TEXT NOT NULL,
			entity_id INTEGER NOT NULL,
			field TEXT NOT NULL,
			old_value TEXT NOT NULL DEFAULT '',
			new_value TEXT NOT NULL DEFAULT '',
			operation TEXT NOT NULL,
			operator_id TEXT NOT NULL DEFAULT '',
			operator_name TEXT NOT NULL DEFAULT '',
			reason TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_changelogs_entity ON changelogs(entity_type, entity_id)`,
		`CREATE TABLE IF NOT EXISTS images (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			item_id INTEGER NOT NULL REFERENCES items(id),
			filename TEXT NOT NULL,
			url TEXT NOT NULL,
			bytes INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_images_item ON images(item_id)`,
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL UNIQUE,
			display_name TEXT NOT NULL,
			password_hash TEXT NOT NULL,
			role TEXT NOT NULL DEFAULT 'user',
			created_at TEXT NOT NULL
		)`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return err
		}
	}
	if _, err := s.db.Exec(`UPDATE images
		SET url = ? || CAST(id AS TEXT)
		WHERE url IS NULL OR TRIM(url) = ''`, model.ImageURLPrefix); err != nil {
		return err
	}
	_, err := s.db.Exec(`INSERT INTO meta(key,value) VALUES('schema_version','2')
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`)
	return err
}
