# Tasks: dbtool Desktop GUI Migration

- **Source**: .code-flow/tasks/2026-04-09/dbtool-desktop-gui-migration.design.md
- **Created**: 2026-04-09
- **Updated**: 2026-04-09

## Proposal

本次变更将 `dbtool` 从 shell-first 迁移为 GUI-first，采用 Fyne 快速交付跨平台桌面应用，同时复用现有 sqlite/profile 核心能力以降低迁移风险。  
在保证核心连接与查询能力可用的前提下，补齐多标签 SQL、对象树、表结构可视化编辑，并保留最小 CLI 用于自动化。  
发布链路通过 GitHub Actions 在推送版本 tag 时自动完成测试、构建和 Release 发布。

---

## TASK-001: 搭建 Fyne 应用骨架与主窗口布局

- **Status**: done
- **Priority**: P0
- **Depends**:
- **Source**: dbtool-desktop-gui-migration.design.md#Technical Approach, dbtool-desktop-gui-migration.design.md#Interface Design

### Description
创建 `internal/gui` 基础目录与应用启动逻辑，落地主窗口三段式布局（左对象区/中编辑区/下结果区）和标签容器骨架。

### Checklist
- [x] 新建 GUI 启动入口与应用初始化代码
- [x] 实现主窗口分栏与标签容器占位
- [x] 增加 GUI 启动基础测试（至少可实例化主窗口）

### Log
- [2026-04-09] created (draft)
- [2026-04-09] started (in-progress)
- [2026-04-09] completed (done)

## TASK-002: 建立 GUI 状态管理模型

- **Status**: done
- **Priority**: P0
- **Depends**: TASK-001
- **Source**: dbtool-desktop-gui-migration.design.md#Technical Approach

### Description
实现连接上下文、活动标签、选中对象等内存态状态模型，为后续连接、对象树、编辑器协同提供统一状态层。

### Checklist
- [x] 定义 GUI state 结构与状态变更接口
- [x] 实现活动连接/标签切换状态同步
- [x] 为状态层编写单元测试

### Log
- [2026-04-09] created (draft)
- [2026-04-09] started (in-progress)
- [2026-04-09] completed (done)

## TASK-003: 实现连接向导与 Profile 集成

- **Status**: done
- **Priority**: P0
- **Depends**: TASK-001, TASK-002
- **Source**: dbtool-desktop-gui-migration.design.md#GUI Core Flows, dbtool-desktop-gui-migration.design.md#Technical Approach

### Description
在 GUI 中接入 sqlite/adiantum 连接流程，复用 `internal/profile` 与 `internal/sqlite`，支持读取/保存连接配置并建立连接。

### Checklist
- [x] 实现连接对话框（db-type/db-path/secret/timeout）
- [x] 复用现有密钥规则与连接校验逻辑
- [x] 打通 profile 读写并验证连接成功/失败提示
- [x] 增加连接与 profile 回归测试

### Log
- [2026-04-09] created (draft)
- [2026-04-09] started (in-progress)
- [2026-04-09] completed (done)

## TASK-004: 实现对象树加载（表/索引/视图）

- **Status**: done
- **Priority**: P1
- **Depends**: TASK-003
- **Source**: dbtool-desktop-gui-migration.design.md#Desktop GUI Information Architecture, dbtool-desktop-gui-migration.design.md#Implementation Plan

### Description
基于 sqlite 元数据查询加载对象树，支持连接后刷新并展示数据库对象层级。

### Checklist
- [x] 实现对象树数据加载与刷新逻辑
- [x] 在左侧面板展示表/索引/视图层级
- [x] 增加元数据查询与渲染测试

### Log
- [2026-04-09] created (draft)
- [2026-04-09] started (in-progress)
- [2026-04-09] completed (done)

## TASK-005: 实现 SQL 多标签编辑器

- **Status**: done
- **Priority**: P0
- **Depends**: TASK-001, TASK-002
- **Source**: dbtool-desktop-gui-migration.design.md#Desktop GUI Information Architecture, dbtool-desktop-gui-migration.design.md#GUI Core Flows

### Description
实现 SQL 编辑器多标签管理（新建/关闭/切换），每个标签绑定当前连接上下文并维护独立编辑内容。

### Checklist
- [x] 实现标签创建、关闭、切换能力
- [x] 绑定编辑器内容与标签状态
- [x] 增加标签状态行为测试

### Log
- [2026-04-09] created (draft)
- [2026-04-09] started (in-progress)
- [2026-04-09] completed (done)

## TASK-006: 实现查询执行链路与结果面板

- **Status**: done
- **Priority**: P0
- **Depends**: TASK-003, TASK-005
- **Source**: dbtool-desktop-gui-migration.design.md#GUI Core Flows, dbtool-desktop-gui-migration.design.md#Acceptance Criteria

### Description
从活动标签执行 SQL，展示结果表格/消息/统计，支持分页与错误可视化反馈。

### Checklist
- [x] 打通 SQL 执行动作到数据库调用
- [x] 实现结果表格、执行消息、统计信息展示
- [x] 处理查询/执行失败并给出可读错误
- [x] 增加查询执行回归测试

### Log
- [2026-04-09] created (draft)
- [2026-04-09] started (in-progress)
- [2026-04-09] completed (done)

## TASK-007: 实现表结构设计器后端能力（SQL 生成与校验）

- **Status**: done
- **Priority**: P1
- **Depends**: TASK-003, TASK-004
- **Source**: dbtool-desktop-gui-migration.design.md#Implementation Plan, dbtool-desktop-gui-migration.design.md#Acceptance Criteria

### Description
实现表结构操作的数据模型与 SQL 生成逻辑，支持新建表、列编辑、索引增删及 SQL 预览数据准备。

### Checklist
- [x] 定义表结构编辑数据模型
- [x] 实现 create/alter/index SQL 生成器
- [x] 增加 SQL 生成与输入校验测试

### Log
- [2026-04-09] created (draft)
- [2026-04-09] started (in-progress)
- [2026-04-09] completed (done)

## TASK-008: 实现表结构设计器 UI 与应用流程

- **Status**: done
- **Priority**: P1
- **Depends**: TASK-007
- **Source**: dbtool-desktop-gui-migration.design.md#GUI Core Flows, dbtool-desktop-gui-migration.design.md#Acceptance Criteria

### Description
实现可视化表结构编辑界面，提供 SQL 预览与显式应用，执行后刷新对象树与结果提示。

### Checklist
- [x] 实现表设计器交互界面（列、索引、属性）
- [x] 实现 SQL 预览弹窗与确认应用
- [x] 应用成功后刷新对象树和反馈信息
- [x] 增加设计器集成测试

### Log
- [2026-04-09] created (draft)
- [2026-04-09] started (in-progress)
- [2026-04-09] completed (done)

## TASK-009: 调整 CLI 为最小命令集并切换默认入口策略

- **Status**: done
- **Priority**: P0
- **Depends**: TASK-001, TASK-003
- **Source**: dbtool-desktop-gui-migration.design.md#CLI Minimal Surface (post-migration), dbtool-desktop-gui-migration.design.md#Goal

### Description
保留 `version/ping/export/profile` 最小 CLI 能力，调整默认用户入口为 GUI，避免破坏自动化命令。

### Checklist
- [x] 调整主入口默认行为（GUI-first）
- [x] 校验并保留最小 CLI 子命令
- [x] 补充 CLI 兼容性回归测试

### Log
- [2026-04-09] created (draft)
- [2026-04-09] started (in-progress)
- [2026-04-09] completed (done)

## TASK-010: 集成 GitHub Actions tag 发布流水线

- **Status**: done
- **Priority**: P0
- **Depends**:
- **Source**: dbtool-desktop-gui-migration.design.md#CI/CD Design, dbtool-desktop-gui-migration.design.md#Constraints

### Description
新增 GitHub Actions workflow，在推送 `v*` tag 时自动执行测试、跨平台构建，并创建 GitHub Release 上传产物。

### Checklist
- [x] 新增 `push tag(v*)` 触发 workflow
- [x] 实现 `test -> build -> release` 阶段
- [x] 配置产物命名（版本/OS/架构）
- [x] 增加 workflow 说明文档

### Log
- [2026-04-09] created (draft)
- [2026-04-09] started (in-progress)
- [2026-04-09] completed (done)

## TASK-011: 完成跨平台打包脚本与发布文档

- **Status**: done
- **Priority**: P1
- **Depends**: TASK-010
- **Source**: dbtool-desktop-gui-migration.design.md#Implementation Plan, dbtool-desktop-gui-migration.design.md#Acceptance Criteria

### Description
整理本地与 CI 一致的构建产物规则，完善发布与验证说明，确保可重复生成多平台可执行文件。

### Checklist
- [x] 明确各平台构建目标与产物目录规范
- [x] 补充 Release 与下载使用说明
- [x] 校验文档与 workflow 一致性

### Log
- [2026-04-09] created (draft)
- [2026-04-09] started (in-progress)
- [2026-04-09] completed (done)

## TASK-012: 建立迁移回归测试基线

- **Status**: done
- **Priority**: P0
- **Depends**: TASK-003, TASK-006, TASK-008, TASK-009
- **Source**: dbtool-desktop-gui-migration.design.md#Constraints, dbtool-desktop-gui-migration.design.md#Acceptance Criteria

### Description
补齐 GUI 核心流程与 CLI 最小能力回归测试，确保连接/profile 行为无回归并满足验收标准。

### Checklist
- [x] 增加 GUI 连接、查询、表设计器关键路径测试
- [x] 增加 CLI 最小命令回归测试
- [x] 执行完整测试并记录结果

### Log
- [2026-04-09] created (draft)
- [2026-04-09] started (in-progress)
- [2026-04-09] completed (done)
