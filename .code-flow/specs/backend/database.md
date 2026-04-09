# Backend Database

## Rules
- 所有查询必须参数化，禁止字符串拼接 SQL。
- 迁移脚本必须可回滚或可幂等。
- 数据库访问必须使用带 Context 的 API（`QueryContext`/`QueryRowContext`/`ExecContext`），并沿调用链传递上层 context。
- 动态标识符（如表名）必须先经过安全转义（如 `QuoteIdentifier`）后再拼接到 SQL/PRAGMA。
- 加密模式密钥必须为 64 位十六进制；禁止空密钥直连。

## Patterns
- 读写分离场景需要标注读库与写库。
- 连接建立后先执行 `Ping`，再读取 `sqlite_master` 做可用性验证；失败时先关闭连接再返回包装错误。

## Anti-Patterns
- 禁止在事务内发起外部网络调用。
