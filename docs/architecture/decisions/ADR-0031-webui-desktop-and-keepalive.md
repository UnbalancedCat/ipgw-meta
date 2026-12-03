---
plan_id: IPGW-META-1X
revision: 2026-12-02
---

# ADR-0031：WebUI、桌面 GUI 壳与后台轻量保活边界

- 状态：accepted
- 日期：2026-12-02

## 背景

在 1.x CLI 与公共 Go SDK 稳定之后，用户需要面向两类典型场景的图形化交互：
1. **NAS / Linux 服务器 / 容器场景**：无图形环境，需要通过浏览器访问轻量 WebUI，并在需要时启用断线自动重连（保活）。
2. **个人桌面场景（Windows / macOS / Linux）**：需要系统托盘常驻、状态指示、快捷切换与完整管理面板。

同时必须保持现有 `ipgw` / `ipgw-meta` / `ipgw-legacy` 三入口的纯 Go、零 CGO 原子发布包不受膨胀或破坏，且严格遵循 `PROTO-LOGIN-001`、`SEC-SECRET-001` 与 `SEC-TRANSPORT-001`。

## 决策

1. **同仓独立入口与统一 HTTP/SSE 服务层**：
   - 在 `internal/webui` 提供统一的 Go HTTP/SSE 服务、鉴权中间件、QR 异步登录协调器与轻量保活调度器，直接复用 `internal/app` 与 `internal/config`。
   - 新增纯 Go 零 CGO 的无头入口 `cmd/ipgw-web`（内嵌 `web/` 构建产物）及多架构 `Dockerfile`，供 NAS / Docker / 服务器部署。
   - 后续桌面壳（`desktop/`，基于 Wails v3）使用独立子 `go.mod`，内嵌启动 `internal/webui` 于随机回环端口并加载同一套前端（主窗口 `/` 与托盘快控 `/tray`），保证根目录与 CLI/WebUI 保持零 CGO。

2. **WebUI 安全边界（`SEC-WEBUI-001`）**：
   - 默认仅监听 `127.0.0.1:19234`。
   - 绑定非回环地址（如 `0.0.0.0`）时，**必须**通过环境变量 `IPGW_WEB_TOKEN` 或 `--token-file` 提供至少 12 字符的 Admin Token（禁止通过明文命令行参数传入 Token）；缺失或过短时 fail closed 拒绝启动。
   - 认证通过后签发 `HttpOnly; SameSite=Strict` 会话 Cookie，并对所有写操作执行同源（`Origin` vs `Host`）校验。
   - 非回环明文 HTTP 通道下**禁止**通过网页接口提交或修改明文密码（返回 `403 insecure_transport`），仅允许触发已托管 Profile 的登录/注销、QR 扫码登录、状态查询、在线设备下线与保活管理。
   - QR 登录挑战的临时 payload 仅通过瞬态 SSE `qr_prompt` 推送给当前客户端，绝不写入内存历史、状态接口或日志。

3. **轻量保活状态机（遵循 `PROTO-LOGIN-001`）**：
   - 仅通过网关 `Status()` 判断在线与账号一致性，**绝不以公网连通性作为在线或登录成功判据**。
   - 检测到异账号在线时，默认暂停保活（`paused_conflict`）并推送告警，除非用户显式开启 `auto_switch`。
   - 遇到认证失败（`authentication`）、配置错误或人工挑战（`interaction_required`）时立即熔断停试，避免反复登录触发校园网账号锁定。
   - 网络瞬断等可重试错误采用指数退避重试。

## 后果

- GUI 与 WebUI 100% 共享前后端与协议契约，避免两套接口漂移。
- 现有 CLI 三入口的构建、体积、零 CGO 特性和自更新原子包完全不受影响。
