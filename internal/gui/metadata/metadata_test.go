package metadata

import (
	"context"
	"path/filepath"
	"testing"

	"dbtool/internal/sqlite"
)

func TestLoad(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "meta.db")
	db, err := sqlite.Open(context.Background(), sqlite.Config{DBPath: dbPath, Plain: true})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT)`); err != nil {
		t.Fatalf("create table: %v", err)
	}
	if _, err := db.Exec(`CREATE INDEX idx_users_name ON users(name)`); err != nil {
		t.Fatalf("create index: %v", err)
	}
	if _, err := db.Exec(`CREATE VIEW users_v AS SELECT id,name FROM users`); err != nil {
		t.Fatalf("create view: %v", err)
	}

	got, err := Load(context.Background(), db)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(got.Tables) != 1 || got.Tables[0] != "users" {
		t.Fatalf("tables=%v", got.Tables)
	}
	if len(got.Indexes) != 1 || got.Indexes[0] != "idx_users_name" {
		t.Fatalf("indexes=%v", got.Indexes)
	}
	if len(got.Views) != 1 || got.Views[0] != "users_v" {
		t.Fatalf("views=%v", got.Views)
	}
}
