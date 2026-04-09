package cli

import (
	"bufio"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"dbtool/internal/gui"
	"dbtool/internal/profile"
	"dbtool/internal/render"
	"dbtool/internal/sqlite"
	"dbtool/internal/version"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

type App struct {
	dbPath      string
	dbType      string
	hexKey      string
	password    string
	noPrompt    bool
	plain       bool
	timeout     time.Duration
	profileName string
	profileFile string
}

type queryRunOptions struct {
	MaxRows      int
	MaxCellWidth int
	JSON         bool
	Page         int
	PageSize     int
	WithTotal    bool
}

func NewRootCmd() *cobra.Command {
	disableWindowsMousetrap()

	app := &App{}

	rootCmd := &cobra.Command{
		Use:          "dbtool",
		Short:        "Cross-platform SQLite desktop tool",
		Long:         "A standalone desktop-first SQLite tool (GUI + minimal CLI automation commands).",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return app.runGUI(cmd)
		},
	}

	rootCmd.PersistentFlags().StringVar(&app.dbPath, "db", "", "database file path")
	rootCmd.PersistentFlags().StringVar(&app.dbType, "db-type", "", "database type: adiantum|sqlite")
	rootCmd.PersistentFlags().StringVar(&app.hexKey, "hexkey", "", "64-char hex key for encrypted db (or env DBTOOL_HEXKEY)")
	rootCmd.PersistentFlags().StringVar(&app.password, "password", "", "database password (for adiantum, converted to hex key if not 64-hex)")
	rootCmd.PersistentFlags().BoolVar(&app.noPrompt, "no-prompt", false, "disable interactive prompts and fail fast on missing connect args")
	rootCmd.PersistentFlags().BoolVar(&app.plain, "plain", false, "connect as plain sqlite without encryption")
	rootCmd.PersistentFlags().DurationVar(&app.timeout, "timeout", 10*time.Second, "connection timeout")
	rootCmd.PersistentFlags().StringVar(&app.profileName, "profile", "", "profile name from profile store")
	rootCmd.PersistentFlags().StringVar(&app.profileFile, "profile-file", "", "custom profile json path (default: ~/.dbtool/profiles.json)")

	rootCmd.AddCommand(app.newPingCmd())
	rootCmd.AddCommand(app.newExportCmd())
	rootCmd.AddCommand(app.newProfileCmd())
	rootCmd.AddCommand(newVersionCmd())

	return rootCmd
}

func disableWindowsMousetrap() {
	cobra.MousetrapHelpText = ""
	cobra.MousetrapDisplayDuration = 0
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("version=%s buildTime=%s commit=%s\n", version.Version, version.BuildTime, version.GitCommit)
		},
	}
}

func (a *App) profileStorePath() (string, error) {
	if strings.TrimSpace(a.profileFile) != "" {
		return a.profileFile, nil
	}
	return profile.DefaultStorePath()
}

func (a *App) loadProfileStore() (string, profile.Store, error) {
	path, err := a.profileStorePath()
	if err != nil {
		return "", profile.Store{}, err
	}
	store, err := profile.Load(path)
	if err != nil {
		return "", profile.Store{}, err
	}
	return path, store, nil
}

func (a *App) dbConfig(cmd *cobra.Command) (sqlite.Config, error) {
	_, store, err := a.loadProfileStore()
	if err != nil {
		return sqlite.Config{}, err
	}

	dbPath := ""
	dbType := ""
	hexKey := ""
	password := ""
	plain := false
	timeout := 10 * time.Second

	selectedProfile := strings.TrimSpace(a.profileName)
	if selectedProfile == "" {
		selectedProfile = strings.TrimSpace(store.Default)
	}
	if selectedProfile != "" {
		p, ok := store.Profiles[selectedProfile]
		if !ok {
			return sqlite.Config{}, fmt.Errorf("profile %q not found", selectedProfile)
		}
		dbPath = strings.TrimSpace(p.DB)
		dbType = normalizeDBType("", p.Plain)
		hexKey = strings.TrimSpace(p.HexKey)
		plain = p.Plain
		if strings.TrimSpace(p.Timeout) != "" {
			t, err := time.ParseDuration(p.Timeout)
			if err != nil {
				return sqlite.Config{}, fmt.Errorf("invalid timeout in profile %q: %w", selectedProfile, err)
			}
			timeout = t
		}
		if hexKey == "" && strings.TrimSpace(p.HexKeyEnv) != "" {
			hexKey = strings.TrimSpace(os.Getenv(strings.TrimSpace(p.HexKeyEnv)))
		}
	}

	flags := cmd.Flags()
	if flags.Changed("db") {
		dbPath = strings.TrimSpace(a.dbPath)
	}
	if flags.Changed("db-type") {
		dbType = normalizeDBType(a.dbType, false)
	}
	if flags.Changed("hexkey") {
		hexKey = strings.TrimSpace(a.hexKey)
	}
	if flags.Changed("password") {
		password = strings.TrimSpace(a.password)
	}
	if flags.Changed("plain") {
		plain = a.plain
	}
	if flags.Changed("timeout") {
		timeout = a.timeout
	}

	if dbType == "" {
		dbType = normalizeDBType("", plain)
	}
	if dbType == "" {
		dbType = "adiantum"
	}

	if dbType == "sqlite" {
		plain = true
	}
	if dbType == "adiantum" {
		plain = false
	}
	if dbPath == "" {
		return sqlite.Config{}, errors.New("missing database path; use --db or configure profile")
	}

	if !plain {
		if hexKey == "" {
			hexKey = strings.TrimSpace(os.Getenv("DBTOOL_HEXKEY"))
		}
		if hexKey == "" && password == "" {
			password = strings.TrimSpace(os.Getenv("DBTOOL_PASSWORD"))
		}
		if hexKey == "" {
			if password == "" {
				return sqlite.Config{}, errors.New("encrypted mode requires --hexkey/--password or env DBTOOL_HEXKEY/DBTOOL_PASSWORD")
			}
			derived, err := secretToHexKey(password)
			if err != nil {
				return sqlite.Config{}, err
			}
			hexKey = derived
		}
	}

	return sqlite.Config{DBPath: dbPath, HexKey: hexKey, Plain: plain, Timeout: timeout}, nil
}

func (a *App) openDB(cmd *cobra.Command) (*sql.DB, error) {
	cfg, err := a.dbConfig(cmd)
	if err != nil {
		return nil, err
	}
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	return sqlite.Open(ctx, cfg)
}

func (a *App) runGUI(cmd *cobra.Command) error {
	desktop := gui.New(a.profileFile)
	return desktop.Run(cmd.Context())
}

func rowsToStrings(rows *sql.Rows, maxRows int, maxCellWidth int) ([]string, [][]string, bool, error) {
	columns, err := rows.Columns()
	if err != nil {
		return nil, nil, false, err
	}
	if maxRows <= 0 {
		maxRows = 200
	}

	data := make([][]string, 0, maxRows)
	truncated := false
	for rows.Next() {
		if len(data) >= maxRows {
			truncated = true
			break
		}
		raw := make([]any, len(columns))
		dest := make([]any, len(columns))
		for i := range raw {
			dest[i] = &raw[i]
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, nil, false, err
		}
		record := make([]string, len(columns))
		for i, v := range raw {
			record[i] = truncateCell(render.ToCell(v), maxCellWidth)
		}
		data = append(data, record)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, false, err
	}
	return columns, data, truncated, nil
}

func truncateCell(s string, max int) string {
	if max <= 0 {
		return s
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 3 {
		return string(r[:max])
	}
	return string(r[:max-3]) + "..."
}

func joinSQL(args []string) string {
	return strings.TrimSpace(strings.Join(args, " "))
}

func normalizeSQL(sqlText string) string {
	s := strings.TrimSpace(sqlText)
	for strings.HasSuffix(s, ";") {
		s = strings.TrimSpace(strings.TrimSuffix(s, ";"))
	}
	return s
}

func isLikelyQuerySQL(sqlText string) bool {
	s := strings.ToUpper(strings.TrimSpace(sqlText))
	return strings.HasPrefix(s, "SELECT") ||
		strings.HasPrefix(s, "WITH") ||
		strings.HasPrefix(s, "PRAGMA") ||
		strings.HasPrefix(s, "EXPLAIN")
}

func buildPagedSQL(sqlText string, page int, pageSize int) (string, error) {
	s := normalizeSQL(sqlText)
	if s == "" {
		return "", errors.New("sql cannot be empty")
	}
	if page < 1 {
		return "", errors.New("--page must be >= 1")
	}
	if pageSize < 1 {
		return "", errors.New("--page-size must be >= 1")
	}
	offset := (page - 1) * pageSize
	return fmt.Sprintf("SELECT * FROM (%s) AS _q LIMIT %d OFFSET %d", s, pageSize, offset), nil
}

func queryTotalRows(ctx context.Context, db *sql.DB, sqlText string) (int64, error) {
	s := normalizeSQL(sqlText)
	if s == "" {
		return 0, errors.New("sql cannot be empty")
	}
	countSQL := fmt.Sprintf("SELECT COUNT(1) FROM (%s) AS _q", s)
	var total int64
	if err := db.QueryRowContext(ctx, countSQL).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func normalizeDBType(v string, plain bool) string {
	if plain {
		return "sqlite"
	}
	s := strings.ToLower(strings.TrimSpace(v))
	switch s {
	case "", "adiantum", "encrypted":
		return s
	case "sqlite", "sqlite3", "plain":
		return "sqlite"
	default:
		return s
	}
}

func secretToHexKey(secret string) (string, error) {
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

func readLineNoBuffer(in io.Reader) (string, error) {
	if f, ok := in.(*os.File); ok {
		buf := make([]byte, 0, 256)
		one := make([]byte, 1)
		for {
			n, err := f.Read(one)
			if n > 0 {
				if one[0] == '\n' {
					return strings.TrimSpace(string(buf)), nil
				}
				buf = append(buf, one[0])
			}
			if err != nil {
				if errors.Is(err, io.EOF) {
					if len(buf) > 0 {
						return strings.TrimSpace(string(buf)), nil
					}
				}
				return "", err
			}
		}
	}
	reader := bufio.NewReader(in)
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func promptLine(in io.Reader, out io.Writer, prompt string) (string, error) {
	fmt.Fprint(out, prompt)
	return readLineNoBuffer(in)
}

func promptPassword(in io.Reader, out io.Writer, prompt string) (string, error) {
	fmt.Fprint(out, prompt)
	if f, ok := in.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		pw, err := term.ReadPassword(int(f.Fd()))
		fmt.Fprintln(out)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(pw)), nil
	}
	return readLineNoBuffer(in)
}

func (a *App) resolveShellConfig(cmd *cobra.Command) (sqlite.Config, error) {
	in := cmd.InOrStdin()
	out := cmd.OutOrStdout()

	dbType := normalizeDBType(a.dbType, a.plain)
	dbPath := strings.TrimSpace(a.dbPath)
	secret := strings.TrimSpace(a.hexKey)
	if secret == "" {
		secret = strings.TrimSpace(a.password)
	}
	if secret == "" {
		secret = strings.TrimSpace(os.Getenv("DBTOOL_HEXKEY"))
	}
	if secret == "" {
		secret = strings.TrimSpace(os.Getenv("DBTOOL_PASSWORD"))
	}

	if !a.noPrompt {
		if dbType == "" {
			fmt.Fprintln(out, "请选择数据库类型:")
			fmt.Fprintln(out, "  1) adiantum (加密 SQLite)")
			fmt.Fprintln(out, "  2) sqlite   (普通 SQLite)")
			choice, err := promptLine(in, out, "输入 1/2 (默认 1): ")
			if err != nil {
				return sqlite.Config{}, err
			}
			if strings.TrimSpace(choice) == "2" {
				dbType = "sqlite"
			} else {
				dbType = "adiantum"
			}
		}

		if dbPath == "" {
			v, err := promptLine(in, out, "请输入数据库文件路径: ")
			if err != nil {
				return sqlite.Config{}, err
			}
			dbPath = strings.TrimSpace(v)
		}

		if dbType != "sqlite" && secret == "" {
			v, err := promptPassword(in, out, "请输入密码/密钥: ")
			if err != nil {
				return sqlite.Config{}, err
			}
			secret = strings.TrimSpace(v)
		}
	}

	if dbPath == "" {
		return sqlite.Config{}, errors.New("missing database path; use --db")
	}

	switch dbType {
	case "", "adiantum":
		hexKey, err := secretToHexKey(secret)
		if err != nil {
			return sqlite.Config{}, err
		}
		return sqlite.Config{
			DBPath:  dbPath,
			HexKey:  hexKey,
			Plain:   false,
			Timeout: a.timeout,
		}, nil
	case "sqlite":
		return sqlite.Config{
			DBPath:  dbPath,
			Plain:   true,
			Timeout: a.timeout,
		}, nil
	default:
		return sqlite.Config{}, fmt.Errorf("unsupported --db-type: %s (supported: adiantum|sqlite)", dbType)
	}
}

func (a *App) runShell(cmd *cobra.Command, maxRows int, maxCellWidth int, jsonMode bool) error {
	return a.runShellWithOptions(cmd, maxRows, maxCellWidth, jsonMode, 1, 0, true)
}

func (a *App) runShellWithOptions(
	cmd *cobra.Command,
	maxRows int,
	maxCellWidth int,
	jsonMode bool,
	defaultPage int,
	defaultPageSize int,
	defaultWithTotal bool,
) error {
	cfg, err := a.resolveShellConfig(cmd)
	if err != nil {
		return err
	}
	db, err := sqlite.Open(cmd.Context(), cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	out := cmd.OutOrStdout()
	fmt.Fprintln(out, "Connected. Type .help for commands, .quit to exit.")

	currentPage := defaultPage
	if currentPage < 1 {
		currentPage = 1
	}
	currentPageSize := defaultPageSize
	if currentPageSize < 0 {
		currentPageSize = 0
	}
	currentWithTotal := defaultWithTotal

	scanner := bufio.NewScanner(cmd.InOrStdin())
	scanner.Buffer(make([]byte, 1024), 1024*1024)
	for {
		fmt.Fprint(out, "dbtool> ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return err
			}
			fmt.Fprintln(out)
			return nil
		}

		line := normalizeSQL(scanner.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, ".") {
			parts := strings.Fields(line)
			switch parts[0] {
			case ".quit", ".exit":
				return nil
			case ".help":
				fmt.Fprintln(out, ".help              show help")
				fmt.Fprintln(out, ".tables            list tables")
				fmt.Fprintln(out, ".schema <table>    show create table sql")
				fmt.Fprintln(out, ".describe <table>  describe table columns")
				fmt.Fprintln(out, ".query <sql>       run query")
				fmt.Fprintln(out, ".exec <sql>        run write sql")
				fmt.Fprintln(out, ".mode table|json   switch output mode")
				fmt.Fprintln(out, ".maxrows <n>       set max rows")
				fmt.Fprintln(out, ".maxcell <n>       set max cell width")
				fmt.Fprintln(out, ".page <n>          set default page for .query")
				fmt.Fprintln(out, ".pagesize <n>      set default page size for .query (0 disables)")
				fmt.Fprintln(out, ".total on|off      set whether .query returns total count when paged")
			case ".tables":
				if err := a.listTables(cmd.Context(), out, db); err != nil {
					fmt.Fprintf(out, "error: %v\n", err)
				}
			case ".schema":
				if len(parts) != 2 {
					fmt.Fprintln(out, "usage: .schema <table>")
					continue
				}
				var sqlText string
				err := db.QueryRowContext(cmd.Context(), `SELECT sql FROM sqlite_master WHERE type='table' AND name=?`, parts[1]).Scan(&sqlText)
				if err != nil {
					fmt.Fprintf(out, "error: %v\n", err)
					continue
				}
				fmt.Fprintln(out, sqlText)
			case ".describe":
				if len(parts) != 2 {
					fmt.Fprintln(out, "usage: .describe <table>")
					continue
				}
				quoted, err := sqlite.QuoteIdentifier(parts[1])
				if err != nil {
					fmt.Fprintf(out, "error: %v\n", err)
					continue
				}
				rows, err := db.QueryContext(cmd.Context(), "PRAGMA table_info("+quoted+")")
				if err != nil {
					fmt.Fprintf(out, "error: %v\n", err)
					continue
				}
				cols, data, _, err := rowsToStrings(rows, 2000, 0)
				_ = rows.Close()
				if err != nil {
					fmt.Fprintf(out, "error: %v\n", err)
					continue
				}
				render.PrintAdaptiveTable(out, cols, data, 140, false)
			case ".query":
				sqlText := strings.TrimSpace(line[len(".query"):])
				if sqlText == "" {
					fmt.Fprintln(out, "usage: .query <sql>")
					continue
				}
				err := a.runQuery(cmd.Context(), out, db, sqlText, queryRunOptions{
					MaxRows:      maxRows,
					MaxCellWidth: maxCellWidth,
					JSON:         jsonMode,
					Page:         currentPage,
					PageSize:     currentPageSize,
					WithTotal:    currentWithTotal,
				})
				if err != nil {
					fmt.Fprintf(out, "error: %v\n", err)
				}
			case ".exec":
				sqlText := normalizeSQL(strings.TrimSpace(line[len(".exec"):]))
				if sqlText == "" {
					fmt.Fprintln(out, "usage: .exec <sql>")
					continue
				}
				result, err := db.ExecContext(cmd.Context(), sqlText)
				if err != nil {
					fmt.Fprintf(out, "error: %v\n", err)
					continue
				}
				affected, _ := result.RowsAffected()
				lastID, _ := result.LastInsertId()
				fmt.Fprintf(out, "rows_affected=%d last_insert_id=%d\n", affected, lastID)
			case ".mode":
				if len(parts) != 2 || (parts[1] != "table" && parts[1] != "json") {
					fmt.Fprintln(out, "usage: .mode table|json")
					continue
				}
				jsonMode = parts[1] == "json"
			case ".maxrows":
				if len(parts) != 2 {
					fmt.Fprintln(out, "usage: .maxrows <n>")
					continue
				}
				n, err := strconv.Atoi(parts[1])
				if err != nil || n <= 0 {
					fmt.Fprintln(out, "maxrows must be positive integer")
					continue
				}
				maxRows = n
			case ".maxcell":
				if len(parts) != 2 {
					fmt.Fprintln(out, "usage: .maxcell <n>")
					continue
				}
				n, err := strconv.Atoi(parts[1])
				if err != nil || n < 0 {
					fmt.Fprintln(out, "maxcell must be integer >= 0")
					continue
				}
				maxCellWidth = n
			case ".page":
				if len(parts) != 2 {
					fmt.Fprintln(out, "usage: .page <n>")
					continue
				}
				n, err := strconv.Atoi(parts[1])
				if err != nil || n < 1 {
					fmt.Fprintln(out, "page must be integer >= 1")
					continue
				}
				currentPage = n
			case ".pagesize":
				if len(parts) != 2 {
					fmt.Fprintln(out, "usage: .pagesize <n>")
					continue
				}
				n, err := strconv.Atoi(parts[1])
				if err != nil || n < 0 {
					fmt.Fprintln(out, "pagesize must be integer >= 0")
					continue
				}
				currentPageSize = n
			case ".total":
				if len(parts) != 2 || (parts[1] != "on" && parts[1] != "off") {
					fmt.Fprintln(out, "usage: .total on|off")
					continue
				}
				currentWithTotal = parts[1] == "on"
			default:
				fmt.Fprintf(out, "unknown command: %s\n", parts[0])
			}
			continue
		}

		if isLikelyQuerySQL(line) {
			err := a.runQuery(cmd.Context(), out, db, line, queryRunOptions{
				MaxRows:      maxRows,
				MaxCellWidth: maxCellWidth,
				JSON:         jsonMode,
				Page:         currentPage,
				PageSize:     currentPageSize,
				WithTotal:    currentWithTotal,
			})
			if err != nil {
				fmt.Fprintf(out, "error: %v\n", err)
			}
			continue
		}

		result, err := db.ExecContext(cmd.Context(), line)
		if err != nil {
			fmt.Fprintf(out, "error: %v\n", err)
			continue
		}
		affected, _ := result.RowsAffected()
		lastID, _ := result.LastInsertId()
		fmt.Fprintf(out, "rows_affected=%d last_insert_id=%d\n", affected, lastID)
	}
}

func (a *App) runQuery(ctx context.Context, out io.Writer, db *sql.DB, sqlText string, opts queryRunOptions) error {
	q := normalizeSQL(sqlText)
	if q == "" {
		return errors.New("sql cannot be empty")
	}

	effective := q
	totalRows := int64(-1)
	if opts.PageSize > 0 {
		paged, err := buildPagedSQL(q, opts.Page, opts.PageSize)
		if err != nil {
			return err
		}
		effective = paged
		if opts.WithTotal {
			total, err := queryTotalRows(ctx, db, q)
			if err != nil {
				return err
			}
			totalRows = total
		}
	}

	rows, err := db.QueryContext(ctx, effective)
	if err != nil {
		return err
	}
	defer rows.Close()

	cols, data, truncated, err := rowsToStrings(rows, opts.MaxRows, opts.MaxCellWidth)
	if err != nil {
		return err
	}

	if opts.JSON {
		list := make([]map[string]string, 0, len(data))
		for _, one := range data {
			m := make(map[string]string, len(cols))
			for i := range cols {
				m[cols[i]] = one[i]
			}
			list = append(list, m)
		}
		payload := map[string]any{
			"columns":   cols,
			"rows":      list,
			"row_count": len(list),
			"truncated": truncated,
		}
		if opts.PageSize > 0 {
			payload["page"] = opts.Page
			payload["page_size"] = opts.PageSize
			if totalRows >= 0 {
				payload["total_rows"] = totalRows
			}
		}
		return render.PrintJSON(out, payload)
	}

	render.PrintAdaptiveTable(out, cols, data, 140, false)
	if opts.PageSize > 0 {
		if totalRows >= 0 {
			fmt.Fprintf(out, "\n-- page=%d page_size=%d total_rows=%d\n", opts.Page, opts.PageSize, totalRows)
		} else {
			fmt.Fprintf(out, "\n-- page=%d page_size=%d\n", opts.Page, opts.PageSize)
		}
	}
	if truncated {
		fmt.Fprintf(out, "-- truncated at %d rows\n", opts.MaxRows)
	}
	return nil
}

func (a *App) listTables(ctx context.Context, out io.Writer, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, `
		SELECT name
		FROM sqlite_master
		WHERE type='table' AND name NOT LIKE 'sqlite_%'
		ORDER BY name`)
	if err != nil {
		return err
	}
	defer rows.Close()

	cols, data, _, err := rowsToStrings(rows, 100000, 0)
	if err != nil {
		return err
	}
	render.PrintTable(out, cols, data)
	return nil
}

func (a *App) newPingCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ping",
		Short: "Test database connection",
		RunE: func(cmd *cobra.Command, args []string) error {
			db, err := a.openDB(cmd)
			if err != nil {
				return err
			}
			defer db.Close()
			fmt.Fprintln(cmd.OutOrStdout(), "ok")
			return nil
		},
	}
}

func (a *App) newTablesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tables",
		Short: "List user tables",
		RunE: func(cmd *cobra.Command, args []string) error {
			db, err := a.openDB(cmd)
			if err != nil {
				return err
			}
			defer db.Close()
			return a.listTables(cmd.Context(), cmd.OutOrStdout(), db)
		},
	}
}

func (a *App) newSchemaCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "schema <table>",
		Short: "Show CREATE TABLE SQL",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			db, err := a.openDB(cmd)
			if err != nil {
				return err
			}
			defer db.Close()

			var sqlText string
			err = db.QueryRowContext(
				cmd.Context(),
				`SELECT sql FROM sqlite_master WHERE type='table' AND name=?`,
				args[0],
			).Scan(&sqlText)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return fmt.Errorf("table %q not found", args[0])
				}
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), sqlText)
			return nil
		},
	}
}

func (a *App) newDescribeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "describe <table>",
		Short: "Describe table columns",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			db, err := a.openDB(cmd)
			if err != nil {
				return err
			}
			defer db.Close()

			quoted, err := sqlite.QuoteIdentifier(args[0])
			if err != nil {
				return err
			}

			rows, err := db.QueryContext(cmd.Context(), "PRAGMA table_info("+quoted+")")
			if err != nil {
				return err
			}
			defer rows.Close()

			cols, data, _, err := rowsToStrings(rows, 2000, 0)
			if err != nil {
				return err
			}
			if len(data) == 0 {
				return fmt.Errorf("table %q not found or has no columns", args[0])
			}
			render.PrintAdaptiveTable(cmd.OutOrStdout(), cols, data, 140, false)
			return nil
		},
	}
}

func (a *App) newQueryCmd() *cobra.Command {
	var opts queryRunOptions

	cmd := &cobra.Command{
		Use:   "query <sql>",
		Short: "Run a SELECT/PRAGMA query",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			db, err := a.openDB(cmd)
			if err != nil {
				return err
			}
			defer db.Close()
			return a.runQuery(cmd.Context(), cmd.OutOrStdout(), db, joinSQL(args), opts)
		},
	}

	cmd.Flags().IntVar(&opts.MaxRows, "max-rows", 200, "max rows to print")
	cmd.Flags().IntVar(&opts.MaxCellWidth, "max-cell-width", 80, "max chars per cell before truncation (0 disables)")
	cmd.Flags().BoolVar(&opts.JSON, "json", false, "output json")
	cmd.Flags().IntVar(&opts.Page, "page", 1, "page number when --page-size > 0")
	cmd.Flags().IntVar(&opts.PageSize, "page-size", 0, "page size; 0 disables SQL-level pagination")
	cmd.Flags().BoolVar(&opts.WithTotal, "with-total", true, "when paginated, also return total row count")
	return cmd
}

func (a *App) newExecCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "exec <sql>",
		Short: "Run INSERT/UPDATE/DELETE/DDL",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			db, err := a.openDB(cmd)
			if err != nil {
				return err
			}
			defer db.Close()

			sqlText := normalizeSQL(joinSQL(args))
			result, err := db.ExecContext(cmd.Context(), sqlText)
			if err != nil {
				return err
			}
			affected, _ := result.RowsAffected()
			lastID, _ := result.LastInsertId()
			fmt.Fprintf(cmd.OutOrStdout(), "rows_affected=%d last_insert_id=%d\n", affected, lastID)
			return nil
		},
	}
}

func (a *App) newExportCmd() *cobra.Command {
	var tableName string
	var outPath string
	var where string
	var limit int
	var delimiter string

	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export table rows to CSV",
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(tableName) == "" {
				return errors.New("--table is required")
			}
			if strings.TrimSpace(outPath) == "" {
				return errors.New("--out is required")
			}
			if delimiter == "" {
				delimiter = ","
			}
			delimRune := []rune(delimiter)
			if len(delimRune) != 1 {
				return errors.New("--delimiter must be a single character")
			}

			db, err := a.openDB(cmd)
			if err != nil {
				return err
			}
			defer db.Close()

			quoted, err := sqlite.QuoteIdentifier(tableName)
			if err != nil {
				return err
			}
			sqlText := "SELECT * FROM " + quoted
			if strings.TrimSpace(where) != "" {
				sqlText += " WHERE " + where
			}
			if limit > 0 {
				sqlText += " LIMIT " + strconv.Itoa(limit)
			}

			rows, err := db.QueryContext(cmd.Context(), sqlText)
			if err != nil {
				return err
			}
			defer rows.Close()

			columns, err := rows.Columns()
			if err != nil {
				return err
			}

			outFile, err := os.Create(outPath)
			if err != nil {
				return err
			}
			defer outFile.Close()

			writer := csv.NewWriter(outFile)
			writer.Comma = delimRune[0]
			defer writer.Flush()

			if err := writer.Write(columns); err != nil {
				return err
			}

			count := 0
			for rows.Next() {
				raw := make([]any, len(columns))
				dest := make([]any, len(columns))
				for i := range raw {
					dest[i] = &raw[i]
				}
				if err := rows.Scan(dest...); err != nil {
					return err
				}
				record := make([]string, len(columns))
				for i, v := range raw {
					record[i] = render.ToCell(v)
				}
				if err := writer.Write(record); err != nil {
					return err
				}
				count++
			}
			if err := rows.Err(); err != nil {
				return err
			}
			if err := writer.Error(); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "exported %d rows to %s\n", count, outPath)
			return nil
		},
	}

	cmd.Flags().StringVar(&tableName, "table", "", "table name to export")
	cmd.Flags().StringVar(&outPath, "out", "", "output csv file path")
	cmd.Flags().StringVar(&where, "where", "", "optional SQL WHERE clause (without the WHERE keyword)")
	cmd.Flags().IntVar(&limit, "limit", 0, "optional row limit")
	cmd.Flags().StringVar(&delimiter, "delimiter", ",", "csv delimiter")
	return cmd
}

func (a *App) newShellCmd() *cobra.Command {
	var maxRows int
	var maxCellWidth int
	var jsonMode bool
	var defaultPage int
	var defaultPageSize int
	var defaultWithTotal bool

	cmd := &cobra.Command{
		Use:   "shell",
		Short: "Start interactive SQL shell",
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.runShellWithOptions(cmd, maxRows, maxCellWidth, jsonMode, defaultPage, defaultPageSize, defaultWithTotal)
		},
	}

	cmd.Flags().IntVar(&maxRows, "max-rows", 200, "max rows to print per query")
	cmd.Flags().IntVar(&maxCellWidth, "max-cell-width", 80, "max chars per cell before truncation (0 disables)")
	cmd.Flags().BoolVar(&jsonMode, "json", false, "default output mode: json")
	cmd.Flags().IntVar(&defaultPage, "page", 1, "default page for .query")
	cmd.Flags().IntVar(&defaultPageSize, "page-size", 0, "default page size for .query (0 disables)")
	cmd.Flags().BoolVar(&defaultWithTotal, "with-total", true, "default total-count behavior for .query when paginated")
	return cmd
}

func (a *App) newProfileCmd() *cobra.Command {
	profileCmd := &cobra.Command{
		Use:   "profile",
		Short: "Manage connection profiles",
	}

	profileCmd.AddCommand(a.newProfileListCmd())
	profileCmd.AddCommand(a.newProfileShowCmd())
	profileCmd.AddCommand(a.newProfileAddCmd())
	profileCmd.AddCommand(a.newProfileRemoveCmd())
	profileCmd.AddCommand(a.newProfileSetDefaultCmd())

	return profileCmd
}

func (a *App) newProfileListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all profiles",
		RunE: func(cmd *cobra.Command, args []string) error {
			_, store, err := a.loadProfileStore()
			if err != nil {
				return err
			}
			if len(store.Profiles) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "no profiles")
				return nil
			}

			names := make([]string, 0, len(store.Profiles))
			for name := range store.Profiles {
				names = append(names, name)
			}
			sort.Strings(names)

			rows := make([][]string, 0, len(names))
			for _, name := range names {
				p := store.Profiles[name]
				flag := ""
				if store.Default == name {
					flag = "*"
				}
				keySource := ""
				if p.HexKey != "" {
					keySource = "inline"
				} else if p.HexKeyEnv != "" {
					keySource = "env:" + p.HexKeyEnv
				}
				rows = append(rows, []string{flag, name, p.DB, strconv.FormatBool(p.Plain), keySource, p.Timeout})
			}
			render.PrintTable(cmd.OutOrStdout(), []string{"default", "name", "db", "plain", "key_source", "timeout"}, rows)
			return nil
		},
	}
}

func (a *App) newProfileShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <name>",
		Short: "Show one profile in JSON",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, store, err := a.loadProfileStore()
			if err != nil {
				return err
			}
			p, ok := store.Profiles[args[0]]
			if !ok {
				return fmt.Errorf("profile %q not found", args[0])
			}
			return render.PrintJSON(cmd.OutOrStdout(), map[string]any{"name": args[0], "default": store.Default == args[0], "profile": p})
		},
	}
}

func (a *App) newProfileAddCmd() *cobra.Command {
	var dbPath string
	var hexKey string
	var hexKeyEnv string
	var plain bool
	var timeout string
	var setDefault bool

	cmd := &cobra.Command{
		Use:   "add <name>",
		Short: "Create or update a profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := strings.TrimSpace(args[0])
			if name == "" {
				return errors.New("profile name cannot be empty")
			}
			if strings.TrimSpace(dbPath) == "" {
				return errors.New("--db is required")
			}
			if strings.TrimSpace(timeout) != "" {
				if _, err := time.ParseDuration(timeout); err != nil {
					return fmt.Errorf("invalid --timeout: %w", err)
				}
			}
			if !plain && strings.TrimSpace(hexKey) != "" {
				if err := sqlite.ValidateHexKey(strings.TrimSpace(hexKey)); err != nil {
					return err
				}
			}

			path, store, err := a.loadProfileStore()
			if err != nil {
				return err
			}

			store.Profiles[name] = profile.Profile{
				DB:        strings.TrimSpace(dbPath),
				HexKey:    strings.TrimSpace(hexKey),
				HexKeyEnv: strings.TrimSpace(hexKeyEnv),
				Plain:     plain,
				Timeout:   strings.TrimSpace(timeout),
			}
			if setDefault || store.Default == "" {
				store.Default = name
			}
			if err := profile.Save(path, store); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "saved profile %q\n", name)
			return nil
		},
	}

	cmd.Flags().StringVar(&dbPath, "db", "", "database file path")
	cmd.Flags().StringVar(&hexKey, "hexkey", "", "64-char hex key")
	cmd.Flags().StringVar(&hexKeyEnv, "hexkey-env", "", "environment variable containing hex key")
	cmd.Flags().BoolVar(&plain, "plain", false, "plain sqlite mode")
	cmd.Flags().StringVar(&timeout, "timeout", "10s", "connection timeout duration")
	cmd.Flags().BoolVar(&setDefault, "default", false, "set as default profile")
	return cmd
}

func (a *App) newProfileRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <name>",
		Short: "Remove a profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			path, store, err := a.loadProfileStore()
			if err != nil {
				return err
			}
			if _, ok := store.Profiles[name]; !ok {
				return fmt.Errorf("profile %q not found", name)
			}
			delete(store.Profiles, name)
			if store.Default == name {
				store.Default = ""
			}
			if err := profile.Save(path, store); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "removed profile %q\n", name)
			return nil
		},
	}
}

func (a *App) newProfileSetDefaultCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "set-default <name>",
		Short: "Set default profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			path, store, err := a.loadProfileStore()
			if err != nil {
				return err
			}
			if _, ok := store.Profiles[name]; !ok {
				return fmt.Errorf("profile %q not found", name)
			}
			store.Default = name
			if err := profile.Save(path, store); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "default profile is now %q\n", name)
			return nil
		},
	}
}
