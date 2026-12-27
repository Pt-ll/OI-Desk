# Phase 2 / Task 2：插件注册表、安装事务与私有存储

## 范围

本任务完成插件管理核心：

- `plugin_registry`、`plugin_permissions` 迁移。
- ZIP 静态校验通过后的临时目录解包和激活。
- SHA-256 内容摘要和 Manifest 注册。
- 默认禁用、启用/禁用和卸载。
- 安装时逐权限记录授权结果。
- 插件私有存储目录和 `storage.get/set` 后端权限检查。
- Wails 暴露安装、启停、卸载、权限和存储 API。

安装目录和插件数据目录独立保存。卸载默认保留插件私有数据，只有显式传入清理选项才删除。所有存储 key 禁止路径穿越。

## 运行时边界

前端 `frontend/src/plugins/runtime.ts` 定义了 MessagePort 会话、握手 nonce、请求超时、方法白名单和权限拒绝逻辑。Go 后端仍是最终权限边界，插件不能通过前端绕过 `HasPermission`。当前 Task 2 仍未把任意插件页面接入主工作区；Hello World UI 集成和生命周期钩子属于下一项 Task 3。

## 验证结果

- `GOCACHE=/private/tmp/oidesk-gocache go test -count=1 ./backend/...` 通过。
- 插件安装、权限记录、启用、私有存储读写、路径穿越拒绝和卸载测试通过。
- `vue-tsc --noEmit && vite build` 通过。
- Wails 绑定已重新生成，包含插件管理和存储 API。

Phase 2 剩余工作是把已安装插件加载到 sandboxed iframe，完成生命周期、崩溃隔离和 Hello World 集成验收。
