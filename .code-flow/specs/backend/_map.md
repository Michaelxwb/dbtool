# Backend Retrieval Map

> AI 导航地图：帮助快速定位后端代码结构和关键模块。本文件由 cf-learn --map 生成，可手动补充。

## Purpose

基于 Go + Cobra 的本地 SQLite/Adiantum CLI 后端，实现连接管理、SQL 执行、结果渲染与 profile 持久化。

## Architecture

- Framework: Cobra CLI
- ORM: None（`database/sql` 直连）
- Database: SQLite（`ncruces/go-sqlite3`）+ Adiantum VFS
- Auth: N/A（本地工具）
- Queue: N/A

## Key Files

| File | Purpose |
|------|---------|
| `cmd/dbtool/main.go` | 可执行入口，统一处理退出码 |
| `internal/cli/root.go` | Cobra 命令注册、交互 shell、query/exec/export/profile |
| `internal/sqlite/conn.go` | DSN 构建、密钥校验、连接与探活验证 |
| `internal/profile/store.go` | profile JSON 读写与原子落盘 |
| `internal/render/render.go` | 表格/纵向/JSON 输出渲染 |
| `internal/version/version.go` | 版本元数据注入位点 |

## Module Map

```
cmd/
└── dbtool/         # 可执行入口
internal/
├── cli/            # 命令解析与交互式 shell
├── sqlite/         # SQLite 连接与标识符安全处理
├── profile/        # profile 配置存储
├── render/         # 查询结果渲染
└── version/        # 版本元数据
```

## Data Flow

```
CLI Input/Flags
→ App.dbConfig / resolveShellConfig
→ sqlite.Open (BuildDSN + Ping + sqlite_master verify)
→ Query/Exec (with Context)
→ rowsToStrings / render
→ Terminal Output / CSV / Profile Store
```

## Navigation Guide

- 新增命令 → `internal/cli/root.go`（新增 `newXxxCmd` 并挂到 `rootCmd.AddCommand`）
- 新增连接能力/驱动参数 → `internal/sqlite/conn.go`
- 新增 profile 字段或存储策略 → `internal/profile/store.go` 与 `profile` 子命令
- 调整输出格式（表格/JSON/纵向）→ `internal/render/render.go`
- 调整入口行为与退出策略 → `cmd/dbtool/main.go`
