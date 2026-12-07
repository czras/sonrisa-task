package main

import (
	"database/sql"
	"fmt"
)

type Store struct { DB *sql.DB }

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
	return err
}

func (s Store) ensureDemoUser(email string) (int64, error) {
	if email == "" { return 0, fmt.Errorf("demo user email is required") }
	_, err := s.DB.Exec("INSERT OR IGNORE INTO users(email) VALUES (?)", email)
	if err != nil { return 0, err }
	var id int64
	err = s.DB.QueryRow("SELECT id FROM users WHERE email = ?", email).Scan(&id)
	return id, err
}
