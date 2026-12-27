# Phase 3 / Task 1：AI Gateway 契约与 Provider 注册基础

本任务建立 AI Gateway 的后端边界，不连接真实厂商：

- Provider、请求、消息、响应和流式事件类型。
- 统一 AI 错误码，包括 Provider、权限、超时和取消。
- Provider 注册表和启用状态。
- 后端 Authorizer 入口，插件 caller 不能自行授权。
- 普通请求、流式请求、超时和取消的统一处理。
- `ai_providers`、`ai_models`、`ai_usage` 初始迁移。

本机 fixture provider 测试覆盖普通响应、分块响应、权限拒绝、未注册 Provider 和超时。真实 OpenAI-compatible Provider、系统密钥环读取、用量持久化和前端 Provider 设置留到后续任务。

验证：`go test -count=1 ./backend/ai` 通过；Phase 0、Phase 1 和 Phase 2 后端测试仍保持通过。
