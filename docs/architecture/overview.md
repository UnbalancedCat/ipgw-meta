---
plan_id: IPGW-META-V1
revision: 2026-08-28-r2
---

# 总体架构

## ARCH-BOUNDARY-001：产品边界

IPGW-Meta 在单仓库中维护两个 Go module。根 module `github.com/UnbalancedCat/ipgw-meta` 包含公共 `ipgw` SDK、CLI、共享应用层以及 `cmd/ipgw-web` 与 `internal/webui/`。`desktop/` 是独立的 Go module `github.com/UnbalancedCat/ipgw-meta/desktop`，Wails v3 桌面壳复用根 module 的应用层与 WebUI 后端。

```text
ipgw ──> ipgw-meta / ipgw-legacy ───────┐
ipgw-web / desktop ──> internal/webui ─┴─> internal/app ─> ipgw SDK ─> CAS / Srun / Dashboard
                                                └─> 配置与凭据托管
```

- `ipgw-legacy`：1.x 兼容旧工作流，无参数保持旧登录语义。
- `ipgw-meta`：新命令；无参数只执行只读 status/help。
- `ipgw-meta tui` 显式加载[交互式控制台](decisions/ADR-0034-terminal-console.md)。终端事件与渲染在 `internal/tui` 中处理，和单次命令复用应用服务、诊断及保活逻辑。
- `ipgw`：只做模式选择和进程分发，不包含网络或凭据逻辑。
- 三个 CLI 入口作为同一个原子发布包安装和回滚。`ipgw-meta` 和 `ipgw-legacy` 共用应用服务、SDK 和 CLI renderer。

## ARCH-MODE-001：模式选择

优先级固定为：`--mode` > `IPGW_MODE` > 独立 launcher 配置 > 安装批次默认值。旧安装升级后固定 legacy；v1 后的新安装默认 meta；任何升级不得静默改变已保存选择。legacy 最早在 2.0 移除。

## ARCH-SDK-001：职责划分

SDK 是无配置文件、无 profile、无 keyring 决策的状态无关协议库。应用层负责：

- profile 和配置迁移；
- credential provider 选择；
- TTY/JSON 呈现；
- 三入口兼容与退出码；
- launcher 和协议缓存的持久化位置。

协议内部边界为 CAS、Srun 和 Dashboard。CLI 原子包保持纯 Go、零 CGO、无图形依赖。无头 WebUI 与桌面壳共用 `internal/webui/` 的 API 和保活服务，通过 `ui-v*` 独立发布。非 Go 客户端可使用稳定 JSON CLI 或 `ipgw-web` HTTP/SSE API。见 [ADR-0031](decisions/ADR-0031-webui-desktop-and-keepalive.md)。

## ARCH-CONCURRENCY-001：生命周期

`NewClient` 不访问网络。Client 只读操作并发安全，`Login`/`Logout` 在同一个 Client 内串行；每次认证使用独立 Cookie Jar 和 redirect policy，不能修改调用者传入的 Transport 或共享 Client。

相关决策见 [ADR 索引](decisions/README.md)。
