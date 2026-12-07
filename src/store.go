package main

import (
	"database/sql"
	"fmt"
)

type Store struct{ DB *sql.DB }

func migrate(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS schema_migrations (
  version INTEGER PRIMARY KEY,
  applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY,
  email TEXT NOT NULL UNIQUE,
  is_admin INTEGER NOT NULL DEFAULT 0 CHECK (is_admin IN (0,1)),
  created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS subscriptions (
  id INTEGER PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  geography TEXT NOT NULL CHECK (geography IN ('worldwide','africa','asia','europe','north-america','south-america','oceania','antarctica')),
  minimum_magnitude REAL NOT NULL CHECK (minimum_magnitude IN (3.0,4.5,6.0)),
  enabled INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0,1)),
  created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
INSERT OR IGNORE INTO schema_migrations(version) VALUES (1);
PRAGMA foreign_keys = ON;
`)
	if err != nil {
		return err
	}
	var version int
	if err := db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&version); err != nil {
		return err
	}
	if version < 2 {
		if _, err := db.Exec("ALTER TABLE subscriptions ADD COLUMN recipient_email TEXT NOT NULL DEFAULT ''"); err != nil {
			return err
		}
		if _, err := db.Exec("INSERT INTO schema_migrations(version) VALUES (2)"); err != nil {
			return err
		}
		version = 2
	}
	if version < 3 {
		_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS earthquake_events (
  id INTEGER PRIMARY KEY,
  source TEXT NOT NULL,
  source_id TEXT NOT NULL,
  magnitude REAL,
  place TEXT NOT NULL DEFAULT '',
  event_time_ms INTEGER NOT NULL,
  updated_time_ms INTEGER NOT NULL,
  longitude REAL NOT NULL,
  latitude REAL NOT NULL,
  depth_km REAL NOT NULL,
  event_url TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE(source, source_id)
);
CREATE INDEX IF NOT EXISTS idx_earthquake_events_event_time ON earthquake_events(event_time_ms DESC);
CREATE TABLE IF NOT EXISTS delivery_jobs (
  id INTEGER PRIMARY KEY,
  subscription_id INTEGER NOT NULL REFERENCES subscriptions(id) ON DELETE CASCADE,
  event_id INTEGER NOT NULL REFERENCES earthquake_events(id) ON DELETE CASCADE,
  channel TEXT NOT NULL,
  recipient TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','sent','failed')),
  created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE(subscription_id, event_id, channel)
);
CREATE INDEX IF NOT EXISTS idx_delivery_jobs_status_created ON delivery_jobs(status, created_at);
INSERT INTO schema_migrations(version) VALUES (3);
`)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s Store) ensureDemoUser(email string) (int64, error) {
	if email == "" {
		return 0, fmt.Errorf("demo user email is required")
	}
	_, err := s.DB.Exec("INSERT OR IGNORE INTO users(email) VALUES (?)", email)
	if err != nil {
		return 0, err
	}
	var id int64
	err = s.DB.QueryRow("SELECT id FROM users WHERE email = ?", email).Scan(&id)
	return id, err
}
