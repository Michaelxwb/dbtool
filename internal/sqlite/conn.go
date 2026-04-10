package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
	_ "github.com/ncruces/go-sqlite3/vfs/adiantum"
)

const driverName = "sqlite3"

var hex64Re = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

type Config struct {
	DBPath  string
	HexKey  string
	Plain   bool
	Timeout time.Duration
}

func ValidateHexKey(hexKey string) error {
	if hex64Re.MatchString(hexKey) {
		return nil
	}
	return errors.New("hex key must be exactly 64 hexadecimal characters")
}

func BuildDSN(dbPath, hexKey string, plain bool) (string, error) {
	if strings.TrimSpace(dbPath) == "" {
		return "", errors.New("db path is required")
	}
	if plain {
		return fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)", dbPath), nil
	}
	if err := ValidateHexKey(hexKey); err != nil {
		return "", err
	}

	// 与业务服务保持一致：adiantum VFS + hexkey pragma
	return fmt.Sprintf("file:%s?vfs=adiantum&_pragma=hexkey('%s')&_pragma=busy_timeout(5000)", dbPath, hexKey), nil
}

func Open(ctx context.Context, cfg Config) (*sql.DB, error) {
	dsn, err := BuildDSN(cfg.DBPath, cfg.HexKey, cfg.Plain)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	pingCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, err
	}

	// 强制读取系统表，确保在连接阶段就能发现密钥错误/库文件损坏。
	verifyCtx, verifyCancel := context.WithTimeout(ctx, timeout)
	defer verifyCancel()
	var cnt int
	if err := db.QueryRowContext(verifyCtx, `SELECT COUNT(1) FROM sqlite_master`).Scan(&cnt); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("database verify failed: %w", err)
	}

	return db, nil
}

func QuoteIdentifier(identifier string) (string, error) {
	trimmed := strings.TrimSpace(identifier)
	if trimmed == "" {
		return "", errors.New("identifier cannot be empty")
	}
	return `"` + strings.ReplaceAll(trimmed, `"`, `""`) + `"`, nil
}
