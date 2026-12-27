# Phase 2 / Task 3：插件工作区与 Phase 2 收尾

Phase 2 已完成插件系统的基础闭环：

- Manifest 和 ZIP 安全校验。
- 插件注册表、权限表、安装事务和 SHA-256 内容摘要。
- 插件启用、禁用、卸载和私有数据目录。
- Go 后端 `storage.get/set` 权限检查。
- MessageChannel 会话、nonce 握手、请求超时和方法白名单。
- Wails 资源服务按启用状态提供插件入口。
- 前端 Plugins 工作区列出已安装插件，并在 sandboxed iframe 中加载启用插件。

所有插件仍然必须通过后端权限检查；前端权限判断只用于提前反馈。卸载默认保留插件数据，清理数据需要显式选项。Phase 2 没有接入 AI、OJ 或官方插件业务。

验证：`go test -count=1 ./backend/...`、`pnpm build` 和 Wails 原生构建通过。下一阶段进入 Phase 3 AI Gateway。
