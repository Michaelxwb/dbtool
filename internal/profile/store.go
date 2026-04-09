package profile

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Profile struct {
	DB        string `json:"db"`
	HexKey    string `json:"hex_key,omitempty"`
	HexKeyEnv string `json:"hex_key_env,omitempty"`
	Plain     bool   `json:"plain"`
	Timeout   string `json:"timeout,omitempty"`
}

type Store struct {
	Default  string             `json:"default,omitempty"`
	Profiles map[string]Profile `json:"profiles"`
}

func DefaultStorePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".dbtool", "profiles.json"), nil
}

func Load(path string) (Store, error) {
	if path == "" {
		return Store{}, errors.New("profile path is required")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Store{Profiles: map[string]Profile{}}, nil
		}
		return Store{}, err
	}

	store := Store{}
	if err := json.Unmarshal(data, &store); err != nil {
		return Store{}, fmt.Errorf("parse profile file: %w", err)
	}
	if store.Profiles == nil {
		store.Profiles = map[string]Profile{}
	}
	return store, nil
}

func Save(path string, store Store) error {
	if path == "" {
		return errors.New("profile path is required")
	}
	if store.Profiles == nil {
		store.Profiles = map[string]Profile{}
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	return nil
}
