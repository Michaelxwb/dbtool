package schema

import "testing"

func TestBuildCreateTableSQL(t *testing.T) {
	sqlText, err := BuildCreateTableSQL("users", []Column{
		{Name: "id", Type: "INTEGER", PrimaryKey: true},
		{Name: "name", Type: "TEXT", NotNull: true},
	})
	if err != nil {
		t.Fatalf("build create table: %v", err)
	}
	want := `CREATE TABLE "users" ("id" INTEGER PRIMARY KEY, "name" TEXT NOT NULL)`
	if sqlText != want {
		t.Fatalf("sql=%q want=%q", sqlText, want)
	}
}

func TestBuildCreateIndexSQL(t *testing.T) {
	sqlText, err := BuildCreateIndexSQL("users", Index{Name: "idx_users_name", Columns: []string{"name"}})
	if err != nil {
		t.Fatalf("build create index: %v", err)
	}
	want := `CREATE INDEX "idx_users_name" ON "users" ("name")`
	if sqlText != want {
		t.Fatalf("sql=%q want=%q", sqlText, want)
	}
}

func TestBuildAddAndDrop(t *testing.T) {
	add, err := BuildAddColumnSQL("users", Column{Name: "age", Type: "INTEGER", Default: "0"})
	if err != nil {
		t.Fatalf("build add: %v", err)
	}
	if add != `ALTER TABLE "users" ADD COLUMN "age" INTEGER DEFAULT 0` {
		t.Fatalf("add=%q", add)
	}
	drop, err := BuildDropIndexSQL("idx_users_name")
	if err != nil {
		t.Fatalf("build drop: %v", err)
	}
	if drop != `DROP INDEX "idx_users_name"` {
		t.Fatalf("drop=%q", drop)
	}
}
