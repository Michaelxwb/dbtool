package gui

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"dbtool/internal/gui/metadata"
	"dbtool/internal/gui/query"
	"dbtool/internal/gui/schema"
	"dbtool/internal/gui/state"
	"dbtool/internal/profile"
	"dbtool/internal/sqlite"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type Desktop struct {
	app         fyne.App
	win         fyne.Window
	profileFile string
	state       *state.Store

	db           *sql.DB
	queryRunning int32
	queryCancel  context.CancelFunc

	treeData map[string][]string
	tree     *widget.Tree

	tabs       *container.AppTabs
	tabCounter int
	tabByID    map[string]*container.TabItem
	idByTab    map[*container.TabItem]string
	editorByID map[string]*widget.Entry

	resultHeaders []string
	resultRows    [][]string
	resultTable   *widget.Table
	cellPreview   *widget.RichText

	pageSize   int
	pageOffset int
	pageLabel  *widget.Label
	pageInput  *widget.Entry

	logBox *widget.Entry
	status *widget.Label
}

func New(profileFile string) *Desktop {
	return &Desktop{
		profileFile: strings.TrimSpace(profileFile),
		state:       state.New(),
		treeData:    map[string][]string{},
		tabByID:     map[string]*container.TabItem{},
		idByTab:     map[*container.TabItem]string{},
		editorByID:  map[string]*widget.Entry{},
		pageSize:    20,
	}
}

func (d *Desktop) initApp() {
	if os.Getenv("FYNE_RENDERER") == "" {
		os.Setenv("FYNE_RENDERER", "software")
	}
	a := app.NewWithID("dbtool.desktop")
	a.Settings().SetTheme(newCompactTheme(theme.DefaultTheme(), 0.90))
	d.app = a
	d.win = a.NewWindow("dbtool")
}

func newDesktop(a fyne.App, w fyne.Window, profileFile string) *Desktop {
	d := New(profileFile)
	d.app = a
	d.win = w
	return d
}

func (d *Desktop) visibleRows() [][]string {
	if len(d.resultRows) == 0 {
		return nil
	}
	start := d.pageOffset
	if start >= len(d.resultRows) {
		start = 0
		d.pageOffset = 0
	}
	end := start + d.pageSize
	if end > len(d.resultRows) {
		end = len(d.resultRows)
	}
	return d.resultRows[start:end]
}

func (d *Desktop) totalPages() int {
	if len(d.resultRows) == 0 {
		return 1
	}
	return (len(d.resultRows) + d.pageSize - 1) / d.pageSize
}

func (d *Desktop) currentPage() int {
	return d.pageOffset/d.pageSize + 1
}

func (d *Desktop) refreshPage() {
	d.hideCellTip()
	d.resultTable.Refresh()
	d.applyResultLayout()
	d.pageLabel.SetText(fmt.Sprintf("%d/%d页", d.currentPage(), d.totalPages()))
	d.pageInput.SetText("")
}

func (d *Desktop) jumpToPage(v string) {
	p, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || p < 1 {
		return
	}
	total := d.totalPages()
	if p > total {
		p = total
	}
	d.pageOffset = (p - 1) * d.pageSize
	d.refreshPage()
}

func (d *Desktop) Run(_ context.Context) error {
	d.initApp()
	d.buildUI()
	d.win.SetCloseIntercept(func() {
		if d.db != nil {
			_ = d.db.Close()
			d.db = nil
		}
		d.app.Quit()
	})
	d.win.Resize(fyne.NewSize(1300, 820))
	d.win.ShowAndRun()
	return nil
}

func (d *Desktop) buildUI() {
	d.tree = d.newTree()
	d.resultTable = d.newResultTable()
	d.logBox = widget.NewMultiLineEntry()
	d.logBox.Wrapping = fyne.TextWrapWord
	d.logBox.Disable()
	d.status = widget.NewLabel("未连接")
	d.status.Alignment = fyne.TextAlignTrailing
	d.status.Truncation = fyne.TextTruncateEllipsis

	d.cellPreview = widget.NewRichTextWithText("")
	d.cellPreview.Wrapping = fyne.TextWrapWord

	d.pageLabel = widget.NewLabel("")
	d.pageInput = widget.NewEntry()
	d.pageInput.SetPlaceHolder("页码")
	d.pageInput.OnSubmitted = func(v string) {
		d.jumpToPage(v)
	}

	d.tabs = container.NewAppTabs()
	d.tabs.SetTabLocation(container.TabLocationTop)
	d.tabs.OnSelected = func(item *container.TabItem) {
		if id, ok := d.idByTab[item]; ok {
			d.state.SetActiveTab(id)
		}
		d.resultHeaders = nil
		d.resultRows = nil
		d.pageOffset = 0
		d.refreshPage()
	}
	d.addTab("SQL 1", "")

	left := container.NewBorder(widget.NewLabel("对象"), nil, nil, nil, d.tree)
	resultArea := container.NewBorder(nil, container.NewPadded(d.cellPreview), nil, nil, d.resultTable)
	bottom := container.NewVSplit(resultArea, d.logBox)
	bottom.Offset = 0.92

	center := container.NewVSplit(d.tabs, bottom)
	center.Offset = 0.22

	content := container.NewHSplit(left, center)
	content.Offset = 0.14

	topBar := container.NewBorder(nil, nil, nil, d.status, d.newToolbar())
	root := container.NewBorder(topBar, nil, nil, nil, content)
	d.win.SetContent(root)
}

func (d *Desktop) newToolbar() *widget.Toolbar {
	return widget.NewToolbar(
		widget.NewToolbarAction(theme.LoginIcon(), func() {
			d.openConnectDialog()
		}),
		widget.NewToolbarAction(theme.ContentAddIcon(), func() {
			d.addTab("", "")
		}),
		widget.NewToolbarAction(theme.ContentRemoveIcon(), func() {
			d.closeActiveTab()
		}),
		widget.NewToolbarAction(theme.MediaPlayIcon(), func() {
			d.runActiveSQL()
		}),
		widget.NewToolbarAction(theme.DocumentCreateIcon(), func() {
			d.openTableDesigner()
		}),
		widget.NewToolbarAction(theme.ViewRefreshIcon(), func() {
			d.reloadTree()
		}),
	)
}

func (d *Desktop) newTree() *widget.Tree {
	d.resetTreeData()
	tree := widget.NewTree(
		func(id string) []string {
			return d.treeData[id]
		},
		func(id string) bool {
			_, ok := d.treeData[id]
			return ok
		},
		func(_ bool) fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(id string, branch bool, obj fyne.CanvasObject) {
			lbl := obj.(*widget.Label)
			if branch {
				lbl.SetText(branchLabel(id))
				return
			}
			lbl.SetText(leafLabel(id))
		},
	)
	tree.OnSelected = func(id string) {
		if _, isBranch := d.treeData[id]; isBranch {
			if tree.IsBranchOpen(id) {
				tree.CloseBranch(id)
			} else {
				tree.OpenBranch(id)
			}
			tree.UnselectAll()
			return
		}
		if strings.HasPrefix(id, "table:") {
			name := strings.TrimPrefix(id, "table:")
			d.state.SetSelected(name)
			d.fillActiveEditorWithTable(name)
		}
	}
	tree.CloseAllBranches()
	return tree
}

func branchLabel(id string) string {
	switch id {
	case "tables":
		return "表"
	case "indexes":
		return "索引"
	case "views":
		return "视图"
	default:
		return ""
	}
}

func leafLabel(id string) string {
	for _, one := range []string{"table:", "index:", "view:"} {
		if strings.HasPrefix(id, one) {
			return strings.TrimPrefix(id, one)
		}
	}
	return id
}

func (d *Desktop) resetTreeData() {
	d.treeData = map[string][]string{
		"":        {"tables", "indexes", "views"},
		"tables":  {},
		"indexes": {},
		"views":   {},
	}
}

func (d *Desktop) reloadTree() {
	d.resetTreeData()
	if d.db == nil {
		d.tree.Refresh()
		return
	}
	tree, err := metadata.Load(context.Background(), d.db)
	if err != nil {
		d.appendLog(fmt.Sprintf("加载对象树失败: %v", err))
		d.tree.Refresh()
		return
	}
	for _, name := range tree.Tables {
		id := "table:" + name
		d.treeData["tables"] = append(d.treeData["tables"], id)
	}
	for _, name := range tree.Indexes {
		id := "index:" + name
		d.treeData["indexes"] = append(d.treeData["indexes"], id)
	}
	for _, name := range tree.Views {
		id := "view:" + name
		d.treeData["views"] = append(d.treeData["views"], id)
	}
	d.tree.Refresh()
}

func (d *Desktop) addTab(title string, sqlText string) {
	d.tabCounter++
	id := "tab-" + strconv.Itoa(d.tabCounter)
	if strings.TrimSpace(title) == "" {
		title = "SQL " + strconv.Itoa(d.tabCounter)
	}
	editor := widget.NewMultiLineEntry()
	editor.Wrapping = fyne.TextWrapWord
	editor.SetText(sqlText)
	editor.OnChanged = func(v string) {
		d.state.UpdateTabSQL(id, v)
	}

	runBtn := widget.NewButtonWithIcon("执行", theme.MediaPlayIcon(), func() {
		d.state.SetActiveTab(id)
		d.runActiveSQL()
	})
	prevBtn := widget.NewButtonWithIcon("", theme.NavigateBackIcon(), func() {
		if d.pageOffset-d.pageSize >= 0 {
			d.pageOffset -= d.pageSize
			d.refreshPage()
		}
	})
	nextBtn := widget.NewButtonWithIcon("", theme.NavigateNextIcon(), func() {
		if d.pageOffset+d.pageSize < len(d.resultRows) {
			d.pageOffset += d.pageSize
			d.refreshPage()
		}
	})
	pageInputBox := container.NewGridWrap(fyne.NewSize(60, 30), d.pageInput)
	top := container.NewHBox(runBtn, layout.NewSpacer(), prevBtn, d.pageLabel, pageInputBox, nextBtn)
	content := container.NewBorder(top, nil, nil, nil, editor)

	tab := container.NewTabItem(title, content)
	d.tabs.Append(tab)
	d.tabs.Select(tab)

	d.tabByID[id] = tab
	d.idByTab[tab] = id
	d.editorByID[id] = editor

	d.state.AddTab(state.Tab{ID: id, Title: title, SQL: sqlText})
}

func (d *Desktop) closeActiveTab() {
	if len(d.tabByID) <= 1 {
		return
	}
	item := d.tabs.Selected()
	if item == nil {
		return
	}
	id := d.idByTab[item]
	d.tabs.Remove(item)
	delete(d.idByTab, item)
	delete(d.tabByID, id)
	delete(d.editorByID, id)
	d.state.RemoveTab(id)
}

func (d *Desktop) activeEditor() *widget.Entry {
	snap := d.state.Snapshot()
	if snap.ActiveTabID != "" {
		if one, ok := d.editorByID[snap.ActiveTabID]; ok {
			return one
		}
	}
	item := d.tabs.Selected()
	if item == nil {
		return nil
	}
	id := d.idByTab[item]
	d.state.SetActiveTab(id)
	return d.editorByID[id]
}

func (d *Desktop) fillActiveEditorWithTable(name string) {
	editor := d.activeEditor()
	if editor == nil {
		return
	}
	qName, err := sqlite.QuoteIdentifier(name)
	if err != nil {
		d.appendLog(fmt.Sprintf("标识符转义失败: %v", err))
		return
	}
	editor.SetText("SELECT * FROM " + qName + " LIMIT 20;")
	d.runActiveSQL()
}

func (d *Desktop) runActiveSQL() {
	if d.db == nil {
		d.status.SetText("请先连接数据库")
		return
	}
	if !atomic.CompareAndSwapInt32(&d.queryRunning, 0, 1) {
		d.status.SetText("查询执行中，请等待...")
		return
	}
	editor := d.activeEditor()
	if editor == nil {
		atomic.StoreInt32(&d.queryRunning, 0)
		d.status.SetText("没有可执行的 SQL 标签")
		return
	}
	sqlText := editor.Text
	if d.queryCancel != nil {
		d.queryCancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	d.queryCancel = cancel
	d.status.SetText("查询中...")
	go func() {
		res, err := query.Run(ctx, d.db, sqlText, 1000)
		cancel()
		atomic.StoreInt32(&d.queryRunning, 0)
		if err != nil {
			d.resultHeaders = nil
			d.resultRows = nil
			d.pageOffset = 0
			d.refreshPage()
			if ctx.Err() == context.DeadlineExceeded {
				d.status.SetText("查询超时（30s）")
			} else {
				d.status.SetText("执行失败")
			}
			d.appendLog(fmt.Sprintf("error: %v", err))
			return
		}
		d.renderResult(res)
	}()
}

func (d *Desktop) renderResult(res query.Result) {
	d.pageOffset = 0
	if res.IsQuery {
		d.resultHeaders = res.Columns
		d.resultRows = res.Rows
		d.refreshPage()
		d.status.SetText(fmt.Sprintf("查询成功: rows=%d latency=%s", len(res.Rows), res.Duration.Round(time.Millisecond)))
		return
	}
	d.resultHeaders = nil
	d.resultRows = nil
	d.refreshPage()
	d.status.SetText(fmt.Sprintf("执行成功: rows_affected=%d latency=%s", res.RowsAffected, res.Duration.Round(time.Millisecond)))
	d.appendLog(fmt.Sprintf("rows_affected=%d last_insert_id=%d", res.RowsAffected, res.LastInsertID))
}

func (d *Desktop) newResultTable() *widget.Table {
	table := widget.NewTableWithHeaders(
		func() (int, int) {
			page := d.visibleRows()
			rows := len(page)
			cols := len(d.resultHeaders)
			if cols == 0 {
				cols = 1
			}
			if rows == 0 {
				rows = 1
			}
			return rows, cols
		},
		func() fyne.CanvasObject {
			lbl := widget.NewLabel("")
			lbl.Alignment = fyne.TextAlignLeading
			lbl.Wrapping = fyne.TextWrapOff
			lbl.Truncation = fyne.TextTruncateEllipsis
			lbl.TextStyle = fyne.TextStyle{Monospace: true}
			return lbl
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			lbl := obj.(*widget.Label)
			lbl.TextStyle = fyne.TextStyle{Monospace: true}
			page := d.visibleRows()
			if len(d.resultHeaders) == 0 {
				if id.Row == 0 && id.Col == 0 {
					lbl.SetText("--")
				} else {
					lbl.SetText("")
				}
				return
			}
			if id.Row < len(page) && id.Col < len(page[id.Row]) {
				lbl.SetText(page[id.Row][id.Col])
				return
			}
			lbl.SetText("")
		},
	)
	table.ShowHeaderColumn = false
	table.CreateHeader = func() fyne.CanvasObject {
		lbl := widget.NewLabel("")
		lbl.Alignment = fyne.TextAlignLeading
		lbl.Wrapping = fyne.TextWrapOff
		lbl.Truncation = fyne.TextTruncateEllipsis
		lbl.TextStyle = fyne.TextStyle{Bold: true}
		return lbl
	}
	table.UpdateHeader = func(id widget.TableCellID, obj fyne.CanvasObject) {
		lbl := obj.(*widget.Label)
		lbl.TextStyle = fyne.TextStyle{Bold: true}
		if id.Row == -1 {
			if len(d.resultHeaders) == 0 {
				lbl.SetText("--")
				return
			}
			if id.Col >= 0 && id.Col < len(d.resultHeaders) {
				lbl.SetText(d.resultHeaders[id.Col])
				return
			}
		}
		lbl.SetText("")
	}
	table.OnSelected = func(id widget.TableCellID) {
		d.showSelectedCellTip(id)
	}
	table.OnUnselected = func(_ widget.TableCellID) {
		d.hideCellTip()
	}
	return table
}

func (d *Desktop) applyResultLayout() {
	if d.resultTable == nil {
		return
	}
	cols := len(d.resultHeaders)
	if cols == 0 {
		cols = 1
	}
	for c := 0; c < cols; c++ {
		d.resultTable.SetColumnWidth(c, d.columnWidth(c))
	}
	page := d.visibleRows()
	rowCount := len(page)
	if rowCount == 0 {
		rowCount = 1
	}
	for r := 0; r < rowCount; r++ {
		d.resultTable.SetRowHeight(r, 24)
	}
}

func (d *Desktop) columnWidth(col int) float32 {
	if len(d.resultHeaders) == 0 {
		return 200
	}
	maxLen := len([]rune(d.resultHeaders[col]))
	sample := d.resultRows
	if len(sample) > 100 {
		sample = sample[:100]
	}
	for _, row := range sample {
		if col >= len(row) {
			continue
		}
		l := len([]rune(row[col]))
		if l > maxLen {
			maxLen = l
		}
	}
	width := float32(maxLen*9 + 28)
	if width < 100 {
		return 100
	}
	if width > 420 {
		return 420
	}
	return width
}

func (d *Desktop) cellValueAt(id widget.TableCellID) (string, bool) {
	if len(d.resultHeaders) == 0 {
		return "", false
	}
	if id.Row < 0 || id.Col < 0 {
		return "", false
	}
	page := d.visibleRows()
	if id.Row >= len(page) || id.Col >= len(page[id.Row]) {
		return "", false
	}
	return page[id.Row][id.Col], true
}

func (d *Desktop) showSelectedCellTip(id widget.TableCellID) {
	text, ok := d.cellValueAt(id)
	if !ok || strings.TrimSpace(text) == "" {
		d.hideCellTip()
		return
	}
	d.cellPreview.Segments = []widget.RichTextSegment{
		&widget.TextSegment{Text: text, Style: widget.RichTextStyle{
			TextStyle: fyne.TextStyle{Monospace: true},
			SizeName:  theme.SizeNameText,
		}},
	}
	d.cellPreview.Refresh()
	d.status.SetText(fmt.Sprintf("单元格[%d,%d]: %s", id.Row+1, id.Col+1, compactText(text, 80)))
}

func (d *Desktop) hideCellTip() {
	d.cellPreview.Segments = nil
	d.cellPreview.Refresh()
}

func compactText(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= max {
		return string(r)
	}
	if max <= 3 {
		return string(r[:max])
	}
	return string(r[:max-3]) + "..."
}

func (d *Desktop) appendLog(line string) {
	text := strings.TrimSpace(d.logBox.Text)
	if text == "" {
		d.logBox.SetText(line)
		return
	}
	d.logBox.SetText(text + "\n" + line)
}

func (d *Desktop) profilePath() (string, error) {
	if d.profileFile != "" {
		return d.profileFile, nil
	}
	return profile.DefaultStorePath()
}

func (d *Desktop) openConnectDialog() {
	path, err := d.profilePath()
	if err != nil {
		dialog.ShowError(err, d.win)
		return
	}
	store, err := profile.Load(path)
	if err != nil {
		dialog.ShowError(err, d.win)
		return
	}
	names := profileNames(store)

	profileSel := widget.NewSelect(append([]string{""}, names...), nil)
	dbTypeSel := widget.NewSelect([]string{"adiantum", "sqlite"}, nil)
	dbPathEntry := widget.NewEntry()
	secretEntry := widget.NewPasswordEntry()
	timeoutEntry := widget.NewEntry()
	timeoutEntry.SetText("10s")
	saveAsEntry := widget.NewEntry()

	profileSel.OnChanged = func(name string) {
		p, ok := store.Profiles[name]
		if !ok {
			return
		}
		if p.Plain {
			dbTypeSel.SetSelected("sqlite")
		} else {
			dbTypeSel.SetSelected("adiantum")
		}
		dbPathEntry.SetText(p.DB)
		timeoutEntry.SetText(p.Timeout)
		if p.HexKey != "" {
			secretEntry.SetText(p.HexKey)
		}
	}
	if store.Default != "" {
		profileSel.SetSelected(store.Default)
	}

	items := []*widget.FormItem{
		widget.NewFormItem("Profile", profileSel),
		widget.NewFormItem("DB Type", dbTypeSel),
		widget.NewFormItem("DB Path", dbPathEntry),
		widget.NewFormItem("Secret", secretEntry),
		widget.NewFormItem("Timeout", timeoutEntry),
		widget.NewFormItem("Save As", saveAsEntry),
	}
	form := dialog.NewForm("连接数据库", "连接", "取消", items, func(ok bool) {
		if !ok {
			return
		}
		cfg, saveName, err := buildConfigFromForm(dbTypeSel.Selected, dbPathEntry.Text, secretEntry.Text, timeoutEntry.Text, saveAsEntry.Text)
		if err != nil {
			dialog.ShowError(err, d.win)
			return
		}
		if err := d.connect(cfg); err != nil {
			dialog.ShowError(err, d.win)
			return
		}
		if saveName != "" {
			if err := saveProfile(path, store, saveName, cfg); err != nil {
				dialog.ShowError(err, d.win)
				return
			}
		}
	}, d.win)
	form.Resize(fyne.NewSize(560, 380))
	form.Show()
}

func profileNames(store profile.Store) []string {
	names := make([]string, 0, len(store.Profiles))
	for name := range store.Profiles {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func buildConfigFromForm(dbType, dbPath, secret, timeout, saveAs string) (sqlite.Config, string, error) {
	dbType = strings.TrimSpace(strings.ToLower(dbType))
	dbPath = strings.TrimSpace(dbPath)
	secret = strings.TrimSpace(secret)
	timeout = strings.TrimSpace(timeout)
	saveAs = strings.TrimSpace(saveAs)
	if dbPath == "" {
		return sqlite.Config{}, "", errors.New("db path is required")
	}
	dur := 10 * time.Second
	if timeout != "" {
		v, err := time.ParseDuration(timeout)
		if err != nil {
			return sqlite.Config{}, "", fmt.Errorf("invalid timeout: %w", err)
		}
		dur = v
	}
	if dbType == "" {
		dbType = "adiantum"
	}
	if dbType == "sqlite" {
		return sqlite.Config{DBPath: dbPath, Plain: true, Timeout: dur}, saveAs, nil
	}
	if dbType != "adiantum" {
		return sqlite.Config{}, "", fmt.Errorf("unsupported db type: %s", dbType)
	}
	hexKey, err := toHexKey(secret)
	if err != nil {
		return sqlite.Config{}, "", err
	}
	return sqlite.Config{DBPath: dbPath, HexKey: hexKey, Plain: false, Timeout: dur}, saveAs, nil
}

func saveProfile(path string, store profile.Store, name string, cfg sqlite.Config) error {
	if strings.TrimSpace(name) == "" {
		return nil
	}
	if store.Profiles == nil {
		store.Profiles = map[string]profile.Profile{}
	}
	store.Profiles[name] = profile.Profile{
		DB:      cfg.DBPath,
		HexKey:  cfg.HexKey,
		Plain:   cfg.Plain,
		Timeout: cfg.Timeout.String(),
	}
	store.Default = name
	return profile.Save(path, store)
}

func (d *Desktop) connect(cfg sqlite.Config) error {
	if d.db != nil {
		_ = d.db.Close()
		d.db = nil
	}
	db, err := sqlite.Open(context.Background(), cfg)
	if err != nil {
		return err
	}
	d.db = db
	d.state.SetConnectedDB(cfg.DBPath)
	d.status.SetText("已连接: " + cfg.DBPath)
	d.reloadTree()
	return nil
}

func (d *Desktop) openTableDesigner() {
	if d.db == nil {
		dialog.ShowInformation("提示", "请先连接数据库", d.win)
		return
	}
	mode := widget.NewSelect([]string{"create-table", "add-column", "create-index", "drop-index"}, nil)
	mode.SetSelected("create-table")
	tableEntry := widget.NewEntry()
	nameEntry := widget.NewEntry()
	typeEntry := widget.NewEntry()
	typeEntry.SetText("TEXT")
	defaultEntry := widget.NewEntry()
	notNull := widget.NewCheck("NOT NULL", nil)
	pk := widget.NewCheck("PRIMARY KEY", nil)
	unique := widget.NewCheck("UNIQUE", nil)
	colsEntry := widget.NewEntry()
	colsEntry.SetPlaceHolder("col1,col2")

	preview := widget.NewMultiLineEntry()
	preview.Disable()
	preview.Wrapping = fyne.TextWrapWord

	doPreview := func() {
		sqlText, err := buildDesignerSQL(mode.Selected, tableEntry.Text, nameEntry.Text, typeEntry.Text, defaultEntry.Text, colsEntry.Text, notNull.Checked, pk.Checked, unique.Checked)
		if err != nil {
			preview.SetText("error: " + err.Error())
			return
		}
		preview.SetText(sqlText)
	}

	btnPreview := widget.NewButton("预览 SQL", doPreview)
	btnApply := widget.NewButton("应用", func() {
		sqlText, err := buildDesignerSQL(mode.Selected, tableEntry.Text, nameEntry.Text, typeEntry.Text, defaultEntry.Text, colsEntry.Text, notNull.Checked, pk.Checked, unique.Checked)
		if err != nil {
			dialog.ShowError(err, d.win)
			return
		}
		res, err := query.Run(context.Background(), d.db, sqlText, 10)
		if err != nil {
			dialog.ShowError(err, d.win)
			return
		}
		d.renderResult(res)
		d.reloadTree()
	})

	form := container.NewVBox(
		widget.NewForm(
			widget.NewFormItem("Mode", mode),
			widget.NewFormItem("Table", tableEntry),
			widget.NewFormItem("Name", nameEntry),
			widget.NewFormItem("Type", typeEntry),
			widget.NewFormItem("Default", defaultEntry),
			widget.NewFormItem("Columns", colsEntry),
			widget.NewFormItem("", container.NewHBox(notNull, pk, unique)),
		),
		container.NewHBox(btnPreview, btnApply),
		preview,
	)
	dlg := dialog.NewCustom("表结构设计器", "关闭", form, d.win)
	dlg.Resize(fyne.NewSize(640, 540))
	dlg.Show()
}

func buildDesignerSQL(mode, table, name, typ, def, cols string, notNull, pk, unique bool) (string, error) {
	switch mode {
	case "create-table":
		col := schema.Column{Name: name, Type: typ, NotNull: notNull, PrimaryKey: pk, Default: strings.TrimSpace(def)}
		return schema.BuildCreateTableSQL(table, []schema.Column{col})
	case "add-column":
		col := schema.Column{Name: name, Type: typ, NotNull: notNull, PrimaryKey: pk, Default: strings.TrimSpace(def)}
		return schema.BuildAddColumnSQL(table, col)
	case "create-index":
		parts := splitColumns(cols)
		idx := schema.Index{Name: name, Unique: unique, Columns: parts}
		return schema.BuildCreateIndexSQL(table, idx)
	case "drop-index":
		return schema.BuildDropIndexSQL(name)
	default:
		return "", errors.New("unsupported mode")
	}
}

func splitColumns(v string) []string {
	items := strings.Split(v, ",")
	out := make([]string, 0, len(items))
	for _, one := range items {
		s := strings.TrimSpace(one)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}
