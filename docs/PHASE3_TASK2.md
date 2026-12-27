# Phase 3 / Task 2：凭据引用与 OpenAI-compatible Provider

本任务完成了 AI Gateway 的首个可运行 Provider 链路：

- `CredentialStore` 接口和系统密钥环实现。
- 内存凭据存储用于测试，真实 Provider 不把 API Key 放进数据库或前端。
- OpenAI-compatible `/chat/completions` 普通请求。
- SSE 流式响应、chunk 解析、取消和限流错误映射。
- Provider 凭据缺失、401/429/非 2xx 响应的统一错误边界。
- Gateway Runtime 初始化和本机 HTTP fixture 测试。

测试覆盖普通响应、流式响应、Bearer 认证、凭据缺失和网关权限。真实服务商连接仍需要用户自己的 Endpoint、模型和密钥，下一项任务再接入 Provider 配置 API 与前端设置页面。

