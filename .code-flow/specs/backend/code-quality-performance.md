# Backend Code Quality & Performance

## Rules
- 关键路径必须有结构化日志。

## Patterns
- 对外部依赖调用设置超时与重试策略。
- 执行 SQL 前统一做标准化（去尾分号与首尾空白）；分页查询通过子查询包装并追加 `LIMIT/OFFSET`。

## Anti-Patterns
- 禁止在请求链路中吞掉异常。
