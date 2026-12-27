# Phase 3 / Task 3：Provider 配置 API 与前端设置页

Provider 配置现在可以写入 `ai_providers`，列出已配置项并删除配置。前端 AI 设置页通过 Wails API 保存名称、类型、Base URL 和凭据引用。真实 API Key 仍由系统密钥环管理，前端只处理引用。

验证包括 Provider 配置 CRUD、全量 Go 测试、前端类型检查和生产构建。下一项任务接入连接测试、模型配置和用量记录。
