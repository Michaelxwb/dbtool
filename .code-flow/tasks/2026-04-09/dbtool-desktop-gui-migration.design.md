# Design: dbtool 桌面 GUI 迁移

## Goal
- 为 `dbtool` 构建一个可用的跨平台桌面 GUI，替代当前以 shell 为主的使用体验。
- 最终交付 macOS、Windows、Linux 的可执行二进制文件。
- 复用现有核心模块（`sqlite`、`profile`、`render` 等）以避免逻辑重复。
- 从交互式 CLI 迁移为 GUI 优先，同时保留最小可自动化的 CLI 能力。

## Non-goals
- 本阶段不实现外部数据库引擎（PostgreSQL/MySQL）。
- v1 不实现 ER 图拖拽式建模编辑。
- 不重做加密算法与连接原语，继续沿用现有 adiantum/sqlite 行为。
- 不立即删除全部 CLI 命令，保留最小 CLI 以兼容自动化与已有流程。

## Interface Design

### Desktop GUI Information Architecture
- 左侧面板：连接信息 + 对象树（数据库、表、索引、视图）。
- 主区域（标签页）：SQL 编辑器多标签，每个标签绑定一个连接上下文。
- 底部面板：结果表格、消息/输出、执行统计。
- 表结构设计器：可视化表结构编辑（创建/修改）+ SQL 预览与应用。

### GUI Core Flows
- 从连接对话框或已保存 profile 打开/创建连接（sqlite/adiantum）。
- 浏览表列表，在新标签页打开 schema/详情。
- 在当前 SQL 标签执行语句并渲染分页结果。
- 打开表结构设计器，对新表/已有表编辑列与索引，预览 SQL 并应用。

### CLI Minimal Surface (post-migration)
- 保留：`version`、`ping`、`export`、`profile`。
- 从长期主流程中移除 shell-first 默认路径（GUI 成为默认入口）。

## Technical Approach

### Change Scope
- 新增 `internal/gui/` 模块：
  - `app`：应用启动、窗口生命周期、页面路由。
  - `state`：内存态 UI 状态（当前连接、活动标签、选中对象）。
  - `views`：连接面板、对象树面板、SQL 编辑器、结果面板、表设计器。
  - `actions`：连接/查询/导出/schema 应用等动作处理。
- 复用/扩展现有模块：
  - `internal/sqlite`：保留连接、DSN、标识符安全；按需补充 schema introspection helper。
  - `internal/profile`：保留 JSON profile 持久化与原子写入。
- 入口调整：
  - 保留 `cmd/dbtool/main.go`，默认路由到 GUI 模式。
  - 保留最小 CLI 子命令用于自动化。

### Implementation Plan
1. 用 Fyne 搭建 GUI 外壳：窗口布局、分栏、标签容器。
2. 接入现有连接流程（`sqlite.Config`、密钥派生规则、超时行为）。
3. 增加对象树加载逻辑（基于 sqlite 元数据）。
4. 增加 SQL 多标签编辑与执行链路，并渲染结果表格。
5. 增加表结构设计器：
   - 新建表向导
   - 修改表（支持范围内的增/删/改列）
   - 索引创建/删除
   - SQL 预览 + 显式应用
6. 保留并测试最小 CLI 命令（`version/ping/export/profile`）。
7. 集成 GitHub Actions CI/CD：推送版本标签时自动测试、打包、发布。
8. 产出各平台二进制，并补充构建/发布文档。

### CI/CD Design
- 触发条件：`push tag`（版本标签规范 `v*`，例如 `v1.0.0`）。
- 流水线阶段：
  - `test`：执行 `go test ./...`。
  - `build`：构建 macOS/Windows/Linux 可执行文件（含 amd64/arm64 目标）。
  - `release`：自动创建 GitHub Release 并上传构建产物。
- 产物命名：包含版本号、操作系统、架构（如 `dbtool_v1.0.0_linux_amd64`）。
- 失败策略：任一阶段失败即中断发布，禁止发布不完整产物。
- 凭据策略：使用 GitHub Actions 默认 `GITHUB_TOKEN`，不引入明文发布密钥。

### Key Decisions
- GUI 技术栈：Fyne。
  - 原因：Go 单语言栈，跨平台二进制交付路径直接。
- 迁移策略：B（渐进迁移到 GUI 优先，保留最小 CLI）。
  - 原因：风险更低，并保留自动化场景。
- 核心逻辑复用优先于重写。
  - 原因：现有模块已覆盖加密、profile 与数据库安全行为。

## Constraints
- 最终交付必须是 macOS、Windows、Linux 的可执行二进制文件。
- 必须集成 GitHub Actions 发布流水线，并在推送新版本 tag 时自动触发。
- 严格遵守安全规则：不得输出明文密钥，不得硬编码凭据。
- 严格遵守数据库安全规则：适用场景下使用参数化查询；标识符必须安全转义。
- 错误处理必须显式，禁止吞错。
- 所有改动必须包含测试。

## Acceptance Criteria
- [ ] 在桌面平台运行 `dbtool` 可启动 GUI。
- [ ] GUI 可连接 `sqlite` 与 `adiantum` 两种数据库。
- [ ] GUI 支持 SQL 多标签编辑与执行。
- [ ] GUI 展示表列表/对象树，并支持打开表详情。
- [ ] GUI 包含可视化表结构编辑，支持 SQL 预览与应用。
- [ ] 最小 CLI 命令（`version`、`ping`、`export`、`profile`）仍可用。
- [ ] 发布流程可输出 macOS/Windows/Linux 可执行文件。
- [ ] 推送版本标签（如 `v1.0.0`）后，GitHub Actions 自动执行测试、打包并创建 Release。
- [ ] Release 附件包含多平台构建产物，命名包含版本号、OS、架构。
- [ ] 新增/更新测试覆盖核心迁移路径，且连接/profile 行为无回归。
