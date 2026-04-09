package query

import (
	"context"
	"path/filepath"
	"testing"

	"dbtool/internal/sqlite"
)

func TestRunQueryAndExec(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "query.db")
	db, err := sqlite.Open(context.Background(), sqlite.Config{DBPath: dbPath, Plain: true})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	if _, err := Run(context.Background(), db, `CREATE TABLE t (id INTEGER PRIMARY KEY, name TEXT);`, 100); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := Run(context.Background(), db, `INSERT INTO t(name) VALUES ('alice')`, 100); err != nil {
		t.Fatalf("insert: %v", err)
	}

	got, err := Run(context.Background(), db, `SELECT name FROM t`, 100)
	if err != nil {
		t.Fatalf("select: %v", err)
	}
	if !got.IsQuery {
		t.Fatal("expected query result")
	}
	if len(got.Columns) != 1 || got.Columns[0] != "name" {
		t.Fatalf("columns=%v", got.Columns)
	}
	if len(got.Rows) != 1 || got.Rows[0][0] != "alice" {
		t.Fatalf("rows=%v", got.Rows)
	}
}
