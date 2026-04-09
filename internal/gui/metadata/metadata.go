package metadata

import (
	"context"
	"database/sql"
	"sort"
)

type Object struct {
	Type string
	Name string
}

type Tree struct {
	Tables  []string
	Indexes []string
	Views   []string
}

func Load(ctx context.Context, db *sql.DB) (Tree, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT type, name
		FROM sqlite_master
		WHERE type IN ('table','index','view')
		  AND name NOT LIKE 'sqlite_%'
		ORDER BY type, name`)
	if err != nil {
		return Tree{}, err
	}
	defer rows.Close()

	out := Tree{}
	for rows.Next() {
		var kind string
		var name string
		if err := rows.Scan(&kind, &name); err != nil {
			return Tree{}, err
		}
		switch kind {
		case "table":
			out.Tables = append(out.Tables, name)
		case "index":
			out.Indexes = append(out.Indexes, name)
		case "view":
			out.Views = append(out.Views, name)
		}
	}
	if err := rows.Err(); err != nil {
		return Tree{}, err
	}
	sort.Strings(out.Tables)
	sort.Strings(out.Indexes)
	sort.Strings(out.Views)
	return out, nil
}
