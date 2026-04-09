# dbtool

`dbtool` 是独立的跨平台 SQLite 终端工具，第一目标就是：

- 启动即进入交互式 shell
- 用户指定数据库类型 + 数据库文件
- 输入密码后连接并执行 SQL
- 常用能力只在 shell 内通过 `.command` 使用

支持数据库类型：

- `adiantum`（加密 SQLite，兼容 `ncruces/go-sqlite3 + vfs/adiantum`）
- `sqlite`（普通 SQLite）

## 安装与构建

```bash
go mod tidy
go build -o bin/dbtool ./cmd/dbtool
```

## 最常用用法

### 1) 直接启动（推荐）

```bash
./bin/dbtool
```

会进入连接向导：

1. 选择数据库类型（`adiantum` / `sqlite`）
2. 输入数据库文件路径
3. 输入密码/密钥（adiantum 模式，终端隐藏输入）

连接成功后进入 `dbtool>` 交互终端。

### 2) 非交互启动

```bash
# adiantum
./bin/dbtool --db-type adiantum --db /path/to/app.db --password your_password --no-prompt

# sqlite
./bin/dbtool --db-type sqlite --db /path/to/plain.db --no-prompt
```

> adiantum 模式下：
> - 若输入是 64 位 hex，会直接当作 hex key 使用；
> - 否则会对密码做 SHA-256 转为 hex key 后连接。

## shell 内置命令（核心）

- `.help`
- `.tables`
- `.schema <table>`
- `.describe <table>`
- `.query <sql>`
- `.exec <sql>`
- `.mode table|json`
- `.maxrows <n>`
- `.maxcell <n>`
- `.page <n>`
- `.pagesize <n>`
- `.total on|off`
- `.quit` / `.exit`

> 结果集字段很多或内容过长时，会自动切换为纵向记录视图（`-- row N --`）以提升可读性。

## 对外命令（保留）

- `ping` 测试连接
- `export` 导出 CSV
- `profile` 管理连接配置
- `version` 查看版本

## 全局参数

- `--db-type`：`adiantum|sqlite`
- `--db`：数据库文件路径
- `--password`：连接密码
- `--hexkey`：64位 hex 密钥（优先于 password）
- `--no-prompt`：禁用交互提示，参数缺失即报错
- `--timeout`：连接超时（默认 `10s`）

## 安全建议

- 优先交互输入密码，避免在 shell 历史中暴露。
- 如果必须自动化，建议用进程级环境隔离与最小权限账号。
