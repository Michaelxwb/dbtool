package query

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"dbtool/internal/render"
)

type Result struct {
	IsQuery      bool
	Columns      []string
	Rows         [][]string
	RowsAffected int64
	LastInsertID int64
	Duration     time.Duration
}

func Run(ctx context.Context, db *sql.DB, sqlText string, maxRows int) (Result, error) {
	start := time.Now()
	sqlText = normalize(sqlText)
	if sqlText == "" {
		return Result{}, errors.New("sql cannot be empty")
	}
	if maxRows <= 0 {
		maxRows = 500
	}
	if !looksLikeQuery(sqlText) {
		return runExec(ctx, db, sqlText, start)
	}
	return runQuery(ctx, db, sqlText, maxRows, start)
}

func normalize(sqlText string) string {
	s := strings.TrimSpace(sqlText)
	for strings.HasSuffix(s, ";") {
		s = strings.TrimSpace(strings.TrimSuffix(s, ";"))
	}
	return s
}

func looksLikeQuery(sqlText string) bool {
	s := strings.ToUpper(strings.TrimSpace(sqlText))
	return strings.HasPrefix(s, "SELECT") ||
		strings.HasPrefix(s, "WITH") ||
		strings.HasPrefix(s, "PRAGMA") ||
		strings.HasPrefix(s, "EXPLAIN")
}

func runExec(ctx context.Context, db *sql.DB, sqlText string, start time.Time) (Result, error) {
	res, err := db.ExecContext(ctx, sqlText)
	if err != nil {
		return Result{}, err
	}
	affected, _ := res.RowsAffected()
	lastID, _ := res.LastInsertId()
	return Result{
		IsQuery:      false,
		RowsAffected: affected,
		LastInsertID: lastID,
		Duration:     time.Since(start),
	}, nil
}

func runQuery(ctx context.Context, db *sql.DB, sqlText string, maxRows int, start time.Time) (Result, error) {
	rows, err := db.QueryContext(ctx, sqlText)
	if err != nil {
		return Result{}, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return Result{}, err
	}

	data := make([][]string, 0, maxRows)
	for rows.Next() {
		if len(data) >= maxRows {
			break
		}
		raw := make([]any, len(columns))
		dest := make([]any, len(columns))
		for i := range raw {
			dest[i] = &raw[i]
		}
		if err := rows.Scan(dest...); err != nil {
			return Result{}, err
		}
		record := make([]string, len(columns))
		for i, v := range raw {
			record[i] = render.ToCell(v)
		}
		data = append(data, record)
	}
	if err := rows.Err(); err != nil {
		return Result{}, err
	}
	return Result{
		IsQuery:  true,
		Columns:  columns,
		Rows:     data,
		Duration: time.Since(start),
	}, nil
}
