---
title: 命令行客户端
description: 安装 v1.9.5 命令行客户端，完成首次登录、网络诊断、前台保活和更新。
---

命令行客户端使用 `v1.x` 稳定版本线。它适合在终端或 SSH 中登录校园网、查看账号状态，也可供脚本调用。

## 安装

Windows、Linux、macOS 都有 x64 和 arm64 版本。在 [v1.9.5 发布页](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/v1.9.5) 下载对应平台的脚本和 `SHA256SUMS`。在下载目录按系统核对脚本的 SHA-256，匹配后再执行安装命令，安装器会联网下载并校验归档。

### Windows PowerShell

运行 `Get-FileHash -Algorithm SHA256 .\install.ps1` 核对脚本。默认安装到当前用户目录。

```powershell
.\install.ps1 -Version v1.9.5
```

### Linux 与 macOS

Linux 用 `sha256sum install.sh`，macOS 用 `shasum -a 256 install.sh` 核对脚本。以下命令安装到当前用户目录，请确认 `~/.local/bin` 已加入 `PATH`。

```bash
bash ./install.sh --version v1.9.5 \
  --install-root "$HOME/.local/share/ipgw-meta" --bin-dir "$HOME/.local/bin"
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

先连上校园网。将 `20260001` 换成自己的学号或工号，`campus` 是配置名。此例用 `prompt` 保留账号，每次需要密码时再询问。输入账号后也可直接选择扫码。

```bash
ipgw-meta profile add campus --username 20260001 --credential-provider prompt --default
```

下面的命令按需单独运行。登录后，用 `status` 核对最终在线账号。

| 操作 | 命令 |
| --- | --- |
| 查询当前出口状态 | `ipgw-meta status` |
| 用智慧东大 App 扫码登录 | `ipgw-meta login --method qr --qr-provider neu` |
| 输入统一身份认证密码登录 | `ipgw-meta login` |
| 查看套餐用量与余额 | `ipgw-meta account` |
| 查看该账号的在线设备 | `ipgw-meta session list` |
| 查看所有账号配置 | `ipgw-meta profile list` |
| 注销当前出口的会话 | `ipgw-meta logout` |

其他登录方式见[短信、微信扫码与 IPGW Key](/guides/auth-methods/)。已有配置时，用 `--profile` 指定账号。换机可[导出和导入配置](/getting-started/migration/)，不必复制凭据。

## 网络诊断与前台保活

- `ipgw-meta doctor` 离线检查配置、网卡、绑定和凭据引用。它不会读取凭据内容。
- `ipgw-meta doctor --probe` 额外发起一次匿名网关查询，帮助区分 DNS、连接、证书和响应解析问题。显示 `session=offline` 表示网关可达、当前未登录。详见[网络排障](/faq/)。
- 要在 SSH 中持续保活，先为目标账号准备环境变量或受限文件中的 IPGW Key 或 CAS 密码，再按[终端保活指南](/guides/network-and-reconnect/#在终端里保活)启动任务。交互式 `prompt` 和钥匙串不能用于 CLI 前台保活。

## 检查更新与自动化

旧版 Windows 用户若曾在 `v1.5.0` 至 `v1.8.1` 用过内置自更新，请先按原路径用新版安装器覆盖安装一次，详见[旧版安装恢复](https://github.com/UnbalancedCat/ipgw-meta/blob/v1.9.5/docs/operations/offline-install.md#旧版-windows-安装迁移与恢复)。

只想查看可用版本时运行 `ipgw-meta update --check`。执行 `ipgw-meta update` 并确认后，客户端会校验发布包，整体替换三个入口，失败时回滚。查看 [CLI 自更新规范（ADR-0030）](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/architecture/decisions/ADR-0030-self-update-trust-and-atomic-apply.md)。

脚本可用 `ipgw-meta --json status` 获取结构化结果。参数、退出码及集成方式详见 [CLI 参考](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/reference/cli.md)、[JSON CLI 契约](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/reference/json-cli.md)和 [Go SDK 参考](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/reference/go-sdk.md)。

## 卸载

退出客户端后，Windows 在已校验的安装脚本目录运行 `.\install.ps1 -Uninstall`。Linux 或 macOS 如果按本页路径安装，运行以下命令。

```bash
bash ./install.sh --uninstall \
  --install-root "$HOME/.local/share/ipgw-meta" --bin-dir "$HOME/.local/bin"
```

自定义安装请沿用原目录。卸载只清理 CLI 管理的程序和入口，保留账号配置、系统凭据库和独立安装的桌面端。
