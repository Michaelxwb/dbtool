package gui

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"dbtool/internal/sqlite"
)

func toHexKey(secret string) (string, error) {
	s := strings.TrimSpace(secret)
	if s == "" {
		return "", errors.New("password/key cannot be empty")
	}
	if err := sqlite.ValidateHexKey(s); err == nil {
		return strings.ToLower(s), nil
	}
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:]), nil
}
