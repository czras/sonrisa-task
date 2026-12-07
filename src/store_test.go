package main

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		t.Fatal(err)
	}
	if err := migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func TestMigrateCreatesSchemaAndIsRepeatable(t *testing.T) {
	db := testDB(t)
	if err := migrate(db); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	var version int
	if err := db.QueryRow("SELECT MAX(version) FROM schema_migrations").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != 3 {
		t.Fatalf("migration version = %d, want 3", version)
	}
	for _, table := range []string{"earthquake_events", "delivery_jobs"} {
		var count int
		if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("table %q missing after migration", table)
		}
	}
}

func TestEnsureDemoUserIsStableAndRequiresEmail(t *testing.T) {
	store := Store{DB: testDB(t)}
	if _, err := store.ensureDemoUser(""); err == nil {
		t.Fatal("expected empty email to fail")
	}
	first, err := store.ensureDemoUser("person@example.test")
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.ensureDemoUser("person@example.test")
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatalf("IDs differ: %d != %d", first, second)
	}
}

func TestSubscriptionConstraintsAndUserOwnership(t *testing.T) {
	db := testDB(t)
	store := Store{DB: db}
	owner, err := store.ensureDemoUser("owner@example.test")
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.ensureDemoUser("other@example.test")
	if err != nil {
		t.Fatal(err)
	}
	res, err := db.Exec("INSERT INTO subscriptions(user_id, geography, minimum_magnitude) VALUES (?, ?, ?)", owner, "europe", 4.5)
	if err != nil {
		t.Fatal(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRow("SELECT count(*) FROM subscriptions WHERE id = ? AND user_id = ?", id, owner).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("owner sees %d rows, want 1", count)
	}
	if err := db.QueryRow("SELECT count(*) FROM subscriptions WHERE id = ? AND user_id = ?", id, other).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("other user sees %d rows, want 0", count)
	}
	if _, err := db.Exec("INSERT INTO subscriptions(user_id, geography, minimum_magnitude) VALUES (?, ?, ?)", owner, "europe", 5.0); err == nil {
		t.Fatal("expected unsupported magnitude to fail")
	}
	if _, err := db.Exec("INSERT INTO subscriptions(user_id, geography, minimum_magnitude) VALUES (?, ?, ?)", 9999, "europe", 3.0); err == nil {
		t.Fatal("expected missing user foreign key to fail")
	}
}
