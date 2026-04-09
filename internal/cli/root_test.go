package cli

import "testing"

func TestNormalizeSQL(t *testing.T) {
	got := normalizeSQL("  select 1; ; ")
	if got != "select 1" {
		t.Fatalf("got=%q", got)
	}
}

func TestBuildPagedSQL(t *testing.T) {
	sql, err := buildPagedSQL("select * from users;", 2, 50)
	if err != nil {
		t.Fatalf("buildPagedSQL error: %v", err)
	}
	want := "SELECT * FROM (select * from users) AS _q LIMIT 50 OFFSET 50"
	if sql != want {
		t.Fatalf("sql=%q want=%q", sql, want)
	}
}

func TestTruncateCell(t *testing.T) {
	if got := truncateCell("abcdef", 4); got != "a..." {
		t.Fatalf("got=%q", got)
	}
	if got := truncateCell("abc", 4); got != "abc" {
		t.Fatalf("got=%q", got)
	}
}

func TestNormalizeDBType(t *testing.T) {
	if got := normalizeDBType("", false); got != "" {
		t.Fatalf("got=%q", got)
	}
	if got := normalizeDBType("sqlite3", false); got != "sqlite" {
		t.Fatalf("got=%q", got)
	}
	if got := normalizeDBType("", true); got != "sqlite" {
		t.Fatalf("got=%q", got)
	}
}

func TestSecretToHexKey(t *testing.T) {
	hexKey, err := secretToHexKey("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if hexKey != "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef" {
		t.Fatalf("hexKey=%q", hexKey)
	}

	derived, err := secretToHexKey("pass123")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(derived) != 64 {
		t.Fatalf("derived len=%d", len(derived))
	}
}
