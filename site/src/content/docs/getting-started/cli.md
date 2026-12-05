---
title: 命令行客户端
description: 安装 Windows、Linux 或 macOS 命令行客户端，选择入口并完成登录、查询与更新。
---

命令行客户端使用 `v1.x` 稳定版本线。它适合在终端或 SSH 中登录校园网、查看账号状态，也可供脚本调用。

## 安装

### Windows PowerShell

```powershell
irm https://github.com/UnbalancedCat/ipgw-meta/releases/latest/download/install.ps1 | iex
```

### Linux 与 macOS

```bash
curl -fsSL https://github.com/UnbalancedCat/ipgw-meta/releases/latest/download/install.sh | bash
```

安装完成后，重新打开终端，运行 `ipgw-meta --version` 确认版本。目标机器连不上 GitHub 时，见[离线安装步骤](/faq/#无法访问-github-时如何离线安装)。已有原版 `neucn/ipgw` 配置时，见[旧版迁移](/getting-started/migration/)。

## 选哪个命令

| 入口 | 适合谁 | 直接运行时的行为 |
| --- | --- | --- |
| `ipgw-meta` | 新用户和脚本，使用完整的现代子命令 | 只读查看状态，必要时显示帮助 |
| `ipgw-legacy` | 熟悉原版 `neucn/ipgw` 的用户，继续使用 `info`、`kick` 等旧命令 | 发起登录 |
| `ipgw` | 想用更短的命令名，或需要继续兼容旧脚本的用户 | 按当前模式分发。全新安装默认走 `ipgw-meta` |

用 `ipgw mode` 查看当前模式。用 `ipgw mode set meta` 或 `ipgw mode set legacy` 保存选择。旧入口保留的 `-p` 参数会让密码暴露在终端历史或进程参数中，日常使用请选[凭据托管](/guides/auth-methods/)。

## 7 条常用命令

先连接校园网。第一行中的 `20260001` 是示例学号，请替换为自己的学号。桌面终端会提示隐藏输入密码，并将它交给系统凭据库。

```bash
ipgw-meta profile add campus --username 20260001 --default  # 建立并选用常用账号配置
ipgw-meta login                                              # 用默认配置的密码登录
ipgw-meta status                                             # 查看网关在线状态和账号
ipgw-meta logout                                             # 注销当前会话
ipgw-meta account                                            # 查看套餐用量与余额
ipgw-meta session list                                       # 查看当前账号的在线设备
ipgw-meta update                                             # 检查并按提示升级 CLI
```

:::tip
需要其他登录方式时，在 `login` 后加 `-m qr`（扫码）、`-m sms`（短信）或 `-m key`（官方 `ipgw-key`）。用 `ipgw-meta login --help` 查看参数。无图形界面的服务器可按[无人值守认证手册](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/runbooks/headless-auth.md)准备凭据。
:::

## 检查更新与自动化

只想查看可用版本时运行 `ipgw-meta update --check`。执行 `ipgw-meta update` 并确认后，客户端会校验发布包，整体替换三个入口，失败时回滚。查看 [CLI 自更新规范（ADR-0030）](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/architecture/decisions/ADR-0030-self-update-trust-and-atomic-apply.md)。

脚本可用 `ipgw-meta status --json` 获取结构化结果。参数、退出码及集成方式详见 [CLI 参考](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/reference/cli.md)、[JSON CLI 契约](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/reference/json-cli.md)和 [Go SDK 参考](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/reference/go-sdk.md)。
