# Backend Code Quality & Performance

## Rules
- 关键路径必须有结构化日志。

## Patterns
- 对外部依赖调用设置超时与重试策略。
- 执行 SQL 前统一做标准化（去尾分号与首尾空白）；分页查询通过子查询包装并追加 `LIMIT/OFFSET`。
- 显示层分页与数据层解耦：全量结果存入 `resultRows`，`visibleRows()` 返回当前页切片；列宽计算基于全量数据，表格渲染基于当前页。
- Tab 或视图切换时必须清空共享结果状态（headers、rows、pageOffset），防止残留旧数据。

## Anti-Patterns
- 禁止在请求链路中吞掉异常。
