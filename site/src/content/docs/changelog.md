---
title: 更新日志
description: 查看桌面客户端与 WebUI 的 ui-v 版本，以及命令行客户端与 Go SDK 的 v1 版本变更。
---

桌面客户端和 WebUI 使用 `ui-v*` 版本线，命令行和 Go SDK 使用 `v1.x` 版本线。日期按北京时间的 Git 标签日期列出。每个版本链接都可查看发布说明与下载文件。

## 桌面客户端与 WebUI

### ui-v0.1.5-beta

2026-12-04 · [发布说明与下载](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/ui-v0.1.5-beta)

升级至 Go 1.27 和 Alpine 3.25，更新构建依赖，加固 Docker 镜像，并更新桌面端与 WebUI 截图。

### ui-v0.1.4-beta

2026-12-04 · [发布说明与下载](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/ui-v0.1.4-beta)

镜像支持用 `PUID` / `PGID` 指定运行身份，并在启动时修正数据目录权限后降权运行。同步 Docker Hub 发布说明，调整桌面端和 WebUI 的界面细节。

### ui-v0.1.0-beta.1 至 beta.3

2026-12-03

- [ui-v0.1.0-beta.3](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/ui-v0.1.0-beta.3) 加入应用内更新和跨平台卸载，完善界面文案与截图。
- [ui-v0.1.0-beta.2](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/ui-v0.1.0-beta.2) 增加轮转日志、目录与备份管理，以及独立的自动重连页。
- [ui-v0.1.0-beta.1](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/ui-v0.1.0-beta.1) 首发基于 Wails v3 的桌面客户端与纯 Go 无头 WebUI，同时提供 Docker Compose 部署。

## 命令行 CLI 与 Go SDK

### v1.7.1

2026-12-04 · [发布说明与下载](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/v1.7.1)

升级至 Go 1.27，并更新安全相关依赖。

### v1.7.0

2026-12-03 · [发布说明与下载](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/v1.7.0)

CLI 扫码默认使用智慧东大 App，仍可选择微信或企业微信。新增 `--qr-image` 导出私有临时 PNG，流程结束后自动清理。新增支持人工图形验证码的短信登录。查看[扫码与短信交互设计（ADR-0032）](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/architecture/decisions/ADR-0032-qr-providers-temp-image-and-sms-interaction.md)。

### v1.6.0

2026-12-02 · [发布说明与下载](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/v1.6.0)

自更新和 Windows 安装加入下载进度与速率显示。慢网络操作增加终端进度提示，并完善无参数引导与常见错误提示。

### v1.5.0 至 v1.5.2

2026-12-02

- [v1.5.2](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/v1.5.2) 补充在线安装的阶段提示和下载进度。
- [v1.5.1](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/v1.5.1) 修复在 PowerShell 通过管道运行安装脚本的兼容问题。
- [v1.5.0](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/v1.5.0) 引入 `update`，校验发布包后整体替换三个 CLI 入口，失败时回滚。查看[原子自更新设计（ADR-0030）](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/architecture/decisions/ADR-0030-self-update-trust-and-atomic-apply.md)。

### v1.4.0

2026-12-02 · [发布说明与下载](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/v1.4.0)

终端改用无右边框的开放表格，补充分组帮助与常用短参数。加入 `ipgw mode` 模式管理，并在超时时提示排查 TUN 和 VPN。

### v1.3.0

2026-12-02 · [发布说明与下载](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/v1.3.0)

加入官方 `ipgw-key` 网关登录。随这版交付 `:8800` 自助服务支持，可查看与下线在线设备，并查询套餐、上网明细、结算账单和缴费记录。查看[官方网关 Key 认证设计（ADR-0029）](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/architecture/decisions/ADR-0029-gateway-key-auth.md)。

### v1.0.0

2026-11-30 · [发布说明与下载](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/v1.0.0)

首发仅使用 HTTPS 处理认证的协议内核、Go SDK 及 `ipgw`、`ipgw-meta`、`ipgw-legacy` 三个入口。支持按账号保存配置、旧配置迁移、离线安装和 JSON 输出。查看 [1.x 路线图](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/upgrade/roadmap.md)与 [实施状态](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/upgrade/status.md)。
