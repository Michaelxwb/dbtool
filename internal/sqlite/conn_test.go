package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestBuildDSNEncrypted(t *testing.T) {
	hex := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	dsn, err := BuildDSN("data/app.db", hex, false)
	if err != nil {
		t.Fatalf("BuildDSN error: %v", err)
	}
	want := "file:data/app.db?vfs=adiantum&_pragma=hexkey('" + hex + "')&_pragma=busy_timeout(5000)"
	if dsn != want {
		t.Fatalf("dsn=%q want=%q", dsn, want)
	}
}

func TestBuildDSNPlain(t *testing.T) {
	dsn, err := BuildDSN("data/app.db", "", true)
	if err != nil {
		t.Fatalf("BuildDSN error: %v", err)
	}
	if dsn != "file:data/app.db?_pragma=busy_timeout(5000)" {
		t.Fatalf("dsn=%q", dsn)
	}
}

func TestValidateHexKey(t *testing.T) {
	if err := ValidateHexKey("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := ValidateHexKey("xyz"); err == nil {
		t.Fatal("expected error for invalid key")
	}
}

func TestOpenPlainSQLite(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "plain.db")

	db, err := Open(context.Background(), Config{DBPath: dbPath, Plain: true})
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(`CREATE TABLE t (id INTEGER PRIMARY KEY, name TEXT)`); err != nil {
		t.Fatalf("create table: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO t(name) VALUES ('alice')`); err != nil {
		t.Fatalf("insert: %v", err)
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM t`).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Fatalf("count=%d want=1", count)
	}
}

func TestOpenEncryptedWrongKeyShouldFail(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "enc.db")

	correctKey := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	wrongKey := "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789"

	db, err := Open(context.Background(), Config{DBPath: dbPath, HexKey: correctKey, Plain: false})
	if err != nil {
		t.Fatalf("open encrypted db with correct key: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE t (id INTEGER PRIMARY KEY, name TEXT)`); err != nil {
		t.Fatalf("create table: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}

	_, err = Open(context.Background(), Config{DBPath: dbPath, HexKey: wrongKey, Plain: false})
	if err == nil {
		t.Fatal("expected error when opening encrypted db with wrong key")
	}
}
