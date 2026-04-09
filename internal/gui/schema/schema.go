package schema

import (
	"errors"
	"fmt"
	"strings"

	"dbtool/internal/sqlite"
)

type Column struct {
	Name       string
	Type       string
	NotNull    bool
	PrimaryKey bool
	Default    string
}

type Index struct {
	Name    string
	Unique  bool
	Columns []string
}

func BuildCreateTableSQL(table string, cols []Column) (string, error) {
	qTable, err := sqlite.QuoteIdentifier(table)
	if err != nil {
		return "", err
	}
	if len(cols) == 0 {
		return "", errors.New("at least one column is required")
	}
	parts := make([]string, 0, len(cols))
	for _, c := range cols {
		one, err := buildColumnDef(c)
		if err != nil {
			return "", err
		}
		parts = append(parts, one)
	}
	return fmt.Sprintf("CREATE TABLE %s (%s)", qTable, strings.Join(parts, ", ")), nil
}

func BuildAddColumnSQL(table string, col Column) (string, error) {
	qTable, err := sqlite.QuoteIdentifier(table)
	if err != nil {
		return "", err
	}
	def, err := buildColumnDef(col)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s", qTable, def), nil
}

func BuildCreateIndexSQL(table string, idx Index) (string, error) {
	qIdx, err := sqlite.QuoteIdentifier(idx.Name)
	if err != nil {
		return "", err
	}
	qTable, err := sqlite.QuoteIdentifier(table)
	if err != nil {
		return "", err
	}
	if len(idx.Columns) == 0 {
		return "", errors.New("index columns cannot be empty")
	}
	cols := make([]string, 0, len(idx.Columns))
	for _, one := range idx.Columns {
		qCol, err := sqlite.QuoteIdentifier(one)
		if err != nil {
			return "", err
		}
		cols = append(cols, qCol)
	}
	keyword := "INDEX"
	if idx.Unique {
		keyword = "UNIQUE INDEX"
	}
	return fmt.Sprintf("CREATE %s %s ON %s (%s)", keyword, qIdx, qTable, strings.Join(cols, ", ")), nil
}

func BuildDropIndexSQL(name string) (string, error) {
	qName, err := sqlite.QuoteIdentifier(name)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("DROP INDEX %s", qName), nil
}

func buildColumnDef(c Column) (string, error) {
	qName, err := sqlite.QuoteIdentifier(c.Name)
	if err != nil {
		return "", err
	}
	typ := strings.TrimSpace(c.Type)
	if typ == "" {
		return "", errors.New("column type cannot be empty")
	}
	parts := []string{qName, typ}
	if c.PrimaryKey {
		parts = append(parts, "PRIMARY KEY")
	}
	if c.NotNull {
		parts = append(parts, "NOT NULL")
	}
	if strings.TrimSpace(c.Default) != "" {
		parts = append(parts, "DEFAULT "+c.Default)
	}
	return strings.Join(parts, " "), nil
}
