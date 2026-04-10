# dbtool

`dbtool` 是独立的跨平台 SQLite 桌面工具（GUI 优先，保留最小 CLI 自动化命令），第一目标就是：

- 启动即进入可视化界面
- 支持 `sqlite` 与 `adiantum` 两种连接
- 支持多标签 SQL 编辑执行
- 支持对象树浏览与表结构编辑

支持数据库类型：

- `adiantum`（加密 SQLite，兼容 `ncruces/go-sqlite3 + vfs/adiantum`）
- `sqlite`（普通 SQLite）

## 安装与构建

```bash
go mod tidy
go build -o bin/dbtool ./cmd/dbtool
```

## 最常用用法（GUI）

### 1) 直接启动（推荐）

```bash
./bin/dbtool
```

会打开桌面 GUI，连接后可在界面内执行 SQL：

1. 选择数据库类型（`adiantum` / `sqlite`）
2. 输入数据库文件路径
3. 输入密码/密钥（adiantum）

连接成功后即可在多标签页执行查询并查看结果。

## CLI 最小命令（自动化）

```bash
./bin/dbtool version
./bin/dbtool ping --db-type sqlite --db /path/to/plain.db
./bin/dbtool export --table users --out ./users.csv --db-type sqlite --db /path/to/plain.db
./bin/dbtool profile list
```

## 自动发版（GitHub Actions）

仓库已集成 tag 触发发布流水线：

- 触发条件：推送版本标签 `v*`（例如 `v1.0.0`）
- 流程：`go test ./...` → 多平台构建 → 自动创建 GitHub Release
- 产物命名：
  - `darwin`：`dbtool_<version>_darwin_<arch>.zip`（`.app` bundle，双击打开）
  - `linux`：`dbtool_<version>_linux_<arch>.tar.gz`（保留可执行权限）
  - `windows`：`dbtool_<version>_windows_<arch>.zip`（含 Mesa3D 软件渲染，解压后双击 `.exe`）

发布步骤：

```bash
git tag v1.0.0
git push origin v1.0.0
```

### macOS 首次打开

从 GitHub Release 下载 `.zip` 后解压，首次打开可能被 Gatekeeper 拦截提示"已损坏"，需执行：

```bash
xattr -cr dbtool.app
```

然后双击 `dbtool.app` 即可启动。或者右键点击 → "打开" → 确认打开。

### Windows 下载后

从 GitHub Release 下载 `.zip` 后解压，确保 `opengl32.dll` 和 `dbtool_*.exe` 在同一目录，双击 `.exe` 即可启动。

> `opengl32.dll` 是 Mesa3D 软件渲染库，用于兼容无 GPU 驱动的系统（VM、远程桌面等）。如需使用硬件 GPU 加速，可删除此文件。

### Linux 下载后

```bash
tar -xzf dbtool_v1.0.0_linux_amd64.tar.gz
./dbtool_v1.0.0_linux_amd64
```

## 安全建议

- 优先交互输入密码，避免在 shell 历史中暴露。
- 如果必须自动化，建议用进程级环境隔离与最小权限账号。
