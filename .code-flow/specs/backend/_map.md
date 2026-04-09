# Backend Retrieval Map

> AI 导航地图：帮助快速定位后端代码结构和关键模块。本文件由 cf-learn --map 生成，可手动补充。

## Purpose

基于 Go 的本地 SQLite/Adiantum 桌面工具后端，提供 GUI/CLI 双入口、连接管理、SQL 执行、对象树加载与 profile 持久化。

## Architecture

- Framework: Fyne（GUI）+ Cobra（最小 CLI）
- ORM: None（`database/sql` 直连）
- Database: SQLite（`ncruces/go-sqlite3`）+ Adiantum VFS
- Auth: N/A（本地工具）
- Queue: N/A

## Key Files

| File | Purpose |
|------|---------|
| `cmd/dbtool/main.go` | 可执行入口，统一处理退出码 |
| `internal/cli/root.go` | GUI 默认入口与最小 CLI（ping/export/profile/version） |
| `internal/gui/app.go` | Fyne 主窗口、连接对话框、对象树、SQL 标签页与表设计器 |
| `internal/gui/query/query.go` | GUI 查询/执行链路与结果模型 |
| `internal/gui/metadata/metadata.go` | sqlite 元数据读取（表/索引/视图） |
| `internal/gui/schema/schema.go` | 表结构编辑 SQL 生成（create/add column/index） |
| `internal/sqlite/conn.go` | DSN 构建、密钥校验、连接与探活验证 |
| `internal/profile/store.go` | profile JSON 读写与原子落盘 |
| `internal/render/render.go` | 表格/纵向/JSON 输出渲染 |
| `internal/version/version.go` | 版本元数据注入位点 |
| `.github/workflows/release.yml` | tag 触发自动测试、跨平台构建与 Release 发布 |

## Module Map

```
cmd/
└── dbtool/         # 可执行入口
internal/
├── cli/            # GUI 默认入口与最小 CLI 命令
├── gui/            # GUI 应用层（状态、查询、元数据、表设计）
├── sqlite/         # SQLite 连接与标识符安全处理
├── profile/        # profile 配置存储
├── render/         # 查询结果渲染
└── version/        # 版本元数据
```

## Data Flow

```
GUI Input/CLI Flags
→ GUI Actions / App.dbConfig
→ sqlite.Open (BuildDSN + Ping + sqlite_master verify)
→ Query/Exec (with Context) / Metadata Load / Schema SQL Build
→ GUI Result Table / CSV / Profile Store
```

## Navigation Guide

- 新增命令 → `internal/cli/root.go`（新增 `newXxxCmd` 并挂到 `rootCmd.AddCommand`）
- 新增 GUI 交互或页面动作 → `internal/gui/app.go`
- 新增对象树来源或元数据查询 → `internal/gui/metadata/metadata.go`
- 新增表结构编辑规则 → `internal/gui/schema/schema.go`
- 新增连接能力/驱动参数 → `internal/sqlite/conn.go`
- 新增 profile 字段或存储策略 → `internal/profile/store.go` 与 `profile` 子命令
- 调整输出格式（表格/JSON/纵向）→ `internal/render/render.go`
- 调整入口行为与退出策略 → `cmd/dbtool/main.go`
- 调整发版策略（tag 自动发布）→ `.github/workflows/release.yml`
