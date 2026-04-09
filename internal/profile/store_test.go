package profile

import (
	"path/filepath"
	"testing"
)

func TestLoadMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profiles.json")
	store, err := Load(path)
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	if len(store.Profiles) != 0 {
		t.Fatalf("profiles should be empty")
	}
}

func TestSaveThenLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profiles.json")
	in := Store{
		Default: "prod",
		Profiles: map[string]Profile{
			"prod": {DB: "/tmp/app.db", Plain: false, Timeout: "10s", HexKeyEnv: "DBTOOL_HEXKEY"},
		},
	}
	if err := Save(path, in); err != nil {
		t.Fatalf("Save error: %v", err)
	}

	out, err := Load(path)
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	if out.Default != "prod" {
		t.Fatalf("default=%q", out.Default)
	}
	p, ok := out.Profiles["prod"]
	if !ok {
		t.Fatal("missing profile prod")
	}
	if p.DB != "/tmp/app.db" || p.HexKeyEnv != "DBTOOL_HEXKEY" {
		t.Fatalf("unexpected profile: %+v", p)
	}
}
