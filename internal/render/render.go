package render

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"
)

func ToCell(v any) string {
	switch x := v.(type) {
	case nil:
		return "NULL"
	case []byte:
		return string(x)
	case time.Time:
		return x.Format(time.RFC3339Nano)
	default:
		return fmt.Sprint(x)
	}
}

func PrintTable(w io.Writer, headers []string, rows [][]string) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, strings.Join(headers, "\t"))
	for _, row := range rows {
		_, _ = fmt.Fprintln(tw, strings.Join(row, "\t"))
	}
	_ = tw.Flush()
}

func PrintVertical(w io.Writer, headers []string, rows [][]string) {
	for i, row := range rows {
		_, _ = fmt.Fprintf(w, "-- row %d --\n", i+1)
		for j, h := range headers {
			v := ""
			if j < len(row) {
				v = row[j]
			}
			_, _ = fmt.Fprintf(w, "%s: %s\n", h, v)
		}
		if i < len(rows)-1 {
			_, _ = fmt.Fprintln(w)
		}
	}
}

func shouldUseVertical(headers []string, rows [][]string, maxWidth int) bool {
	if len(headers) == 0 {
		return false
	}
	if len(headers) > 8 {
		return true
	}
	if maxWidth <= 0 {
		maxWidth = 140
	}

	width := 0
	for _, h := range headers {
		width += len([]rune(h)) + 2
	}
	sample := rows
	if len(sample) > 3 {
		sample = sample[:3]
	}
	for _, row := range sample {
		for _, cell := range row {
			width += len([]rune(cell)) + 2
		}
	}

	if len(sample) > 0 {
		avgRowWidth := width / (len(sample) + 1)
		return avgRowWidth > maxWidth
	}
	return width > maxWidth
}

func PrintAdaptiveTable(w io.Writer, headers []string, rows [][]string, maxWidth int, forceVertical bool) {
	if len(rows) == 0 {
		PrintTable(w, headers, rows)
		return
	}
	if forceVertical || shouldUseVertical(headers, rows, maxWidth) {
		PrintVertical(w, headers, rows)
		return
	}
	PrintTable(w, headers, rows)
}

func PrintJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
