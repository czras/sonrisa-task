package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func main() {
	addr := env("ADDR", ":8080")
	dbPath := env("DATABASE_PATH", "data/sonrisa.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0750); err != nil { log.Fatal(err) }
	db, err := sql.Open("sqlite", dbPath)
	if err != nil { log.Fatal(err) }
	defer db.Close()
	if err := migrate(db); err != nil { log.Fatal(err) }

	store := Store{DB: db}
	handler := routes(store)
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" { return v }
	return fallback
}
