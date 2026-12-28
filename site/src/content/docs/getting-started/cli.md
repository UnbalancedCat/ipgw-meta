---
title: 命令行客户端
searchTitle: 安装东北大学校园网命令行客户端并首次登录
description: 在 Windows、macOS 或 Linux 安装 ipgw-meta，查看校园网状态、扫码登录、诊断网络，并在终端运行前台保活。
---

在本机终端或 SSH 会话里，用 `ipgw-meta` 可以登录校园网、查询状态和管理在线设备。写脚本时可用 [JSON 输出](/developer/json/)读取结果。本页适用于 CLI `v1.x` 稳定版。

想先试用，可以在[首页演示](/#demo)中切换到「命令行」，输入 `help` 查看可用命令。依次运行 `ipgw-meta logout` 和 `ipgw-meta login`，观察桌面端和快控面板如何同步显示连接状态。演示只用虚构数据，请勿输入个人信息。

- 输入 `help profile` 查看配置命令。出现 `•` 时可按 Ctrl+U 清除光标前的输入。导出、迁移和服务模板只在浏览器内模拟。
- 点「保活演示」后，备用网卡 WLAN 2 每隔 15 秒检查一次连接。点「模拟断线」，等下一轮检查就能看到重新登录的结果。点「停止保活」或按 Ctrl+C 可停止检查，保留连接。

<a href="/#demo" data-demo-scene="cli">体验命令行</a>

下面的安装和配置步骤请在自己的设备上执行。已安装的用户可直接看[常用命令](#7-条常用命令)或[命令行手册](/cli/overview/)。

## 安装

Windows、Linux 和 macOS 均提供 x64 和 ARM64 版本。在首页[下载与安装](/#install)选择「命令行 CLI」和目标平台。检查命令来源后，在目标设备上运行。安装脚本会按本机架构下载并校验安装包。

需要先检查脚本时，请下载对应平台的脚本和同版本的 `SHA256SUMS`，按[校验指南](/guides/verify/#核对下载)核对脚本后，在下载目录运行下方命令。示例使用 [v1.9.7](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/v1.9.7)，版本参数要与脚本一致。目标设备无法联网时，还需准备安装包，按 [CLI 离线安装步骤](/guides/verify/#cli-离线安装)操作。

### Windows PowerShell

默认安装到当前用户目录。

```powershell
.\install.ps1 -Version v1.9.7
```

### Linux 与 macOS

以下命令安装到当前用户目录。请确认 `~/.local/bin` 已加入 `PATH`。

```bash
bash ./install.sh --version v1.9.7 \
  --install-root "$HOME/.local/share/ipgw-meta" --bin-dir "$HOME/.local/bin"
```

安装完成后，重新打开终端，运行 `ipgw-meta --version` 确认版本。已有原版 `neucn/ipgw` 配置时，见[旧版迁移](/getting-started/migration/)。

### 升级后仍显示旧版本

从早期 CLI `v0.1.x` 升级时，请用上面的安装脚本。旧版更新器无法识别新版包含三个命令入口的安装包。

看到 `PATH shadowing detected`，说明终端会先找到另一个 `ipgw`。脚本会列出实际路径和新版路径，保留旧程序和配置。请先对照这两个目录，再调整查找顺序。

- Windows 用 `Get-Command ipgw -All` 查看顺序。在用户 `Path` 中将新版 `%LOCALAPPDATA%\IPGW-Meta\bin` 移到旧版 `%USERPROFILE%\.ipgw\bin` 之前，保留 `.ipgw` 下的配置。
- Linux 和 macOS 用 `command -v ipgw` 查看路径。按上面的个人目录安装时，可在 shell 启动文件中添加 `export PATH="$HOME/.local/bin:$PATH"`。

重新打开终端，确认 `ipgw -V` 和 `ipgw-meta -V` 都显示目标版本。两者版本一致后，如果 `ipgw` 的行为仍像旧版，请检查下面的[启动模式](#选哪个命令)。

## 试试彩色 Logo

在终端或[首页演示](/#demo)的「命令行」中运行 `ipgw-meta logo`，随机显示一种字符画，无需登录。用 `ipgw-meta logo -s pixel` 指定风格，也可换成 `shade` 或 `ascii`。想一次看完三种，运行 `ipgw-meta logo --style all`。

终端宽度达到 94 列时，三种风格都能完整显示图标和文字。窄窗口会简化为大字或彩色版本名。`ipgw-meta --json logo` 只返回风格名称和可选项。

## 选哪个命令

| 入口 | 适合谁 | 直接运行时的行为 |
| --- | --- | --- |
| `ipgw-meta` | 新用户和脚本，使用完整的现代子命令 | 只读查看状态，必要时显示帮助 |
| `ipgw-legacy` | 熟悉原版 `neucn/ipgw` 的用户，继续使用 `info`、`kick` 等旧命令 | 发起登录 |
| `ipgw` | 想用更短的命令名，或需要继续兼容旧脚本的用户 | 按当前模式分发。全新安装默认走 `ipgw-meta` |

用 `ipgw mode` 查看当前模式和来源，`ipgw help mode` 查看选择顺序。需要切换默认入口时，先核对[对旧脚本的影响](/cli/legacy/)，再运行 `ipgw mode set meta` 或 `ipgw mode set legacy`。

旧入口保留的 `-p` 参数会让密码暴露在终端历史或进程参数中，日常使用请选[凭据托管](/guides/auth-methods/)。

## 7 条常用命令

先连上校园网。下面的命令会创建名为 `campus` 的默认账号配置。将 `20260001` 换成自己的学号或工号。选择 `prompt` 后，客户端会在需要密码时询问，不保存密码。

```bash
ipgw-meta profile add campus --username 20260001 --credential-provider prompt --default
```

建好配置后，按需选用下表的命令。扫码和密码登录任选一种，登录后用 `status` 核对最终在线账号。

| 操作 | 命令 |
| --- | --- |
| 查询当前出口状态 | `ipgw-meta status` |
| 用智慧东大 App 扫码登录 | `ipgw-meta login --method qr --qr-provider neu` |
| 输入统一身份认证（CAS）密码登录 | `ipgw-meta login` |
| 查看套餐用量与余额 | `ipgw-meta account` |
| 查看该账号的在线设备 | `ipgw-meta session list` |
| 查看所有账号配置 | `ipgw-meta profile list` |
| 注销当前出口的会话 | `ipgw-meta logout` |

其他登录方式见[短信验证码登录、微信 / 企业微信扫码与 IPGW Key](/guides/auth-methods/)。已有配置时，用 `--profile` 指定账号。换机可[导出和导入配置](/getting-started/migration/)，不必复制凭据。

## 网络诊断与前台保活

- `ipgw-meta doctor` 离线检查配置、网卡、绑定和凭据引用。它不会读取凭据内容。
- `ipgw-meta doctor --probe` 额外发起一次匿名网关查询，帮助区分 DNS、连接、证书和响应解析问题。显示 `session=offline` 表示网关可达、当前未登录。详见[网络排障](/faq/)。
- 要在 SSH 中持续保活，先为目标账号准备环境变量或受限文件中的 IPGW Key 或 CAS 密码，再按[终端保活指南](/guides/network-and-reconnect/#在终端里保活)启动任务。CLI 前台保活无法使用 `prompt` 或系统凭据库。

## 检查更新与自动化

旧版 Windows 用户若曾在 `v1.5.0` 至 `v1.8.1` 用过内置自更新，请先按原路径用新版安装器覆盖安装一次，详见[旧版安装恢复](/guides/verify/#旧版-windows-恢复)。

只想查看可用版本时运行 `ipgw-meta update --check`。执行 `ipgw-meta update` 并确认后，客户端会校验发布包，整体更新三个入口。若更新中断或提示回滚失败，先[检查目录和三个入口的版本](/cli/update/#更新时提示目录不可写)。查看 [CLI 自更新规范（ADR-0030）](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/architecture/decisions/ADR-0030-self-update-trust-and-atomic-apply.md)。

脚本可用 `ipgw-meta --json status` 获取结构化结果。参数、退出码及集成方式详见 [CLI 参考](/cli/commands/)、[JSON CLI 契约](/developer/json/)和 [Go SDK 参考](/developer/sdk/)。

## 卸载

退出客户端后，Windows 在已校验的安装脚本目录运行 `.\install.ps1 -Uninstall`。Linux 或 macOS 如果按本页路径安装，运行以下命令。

```bash
bash ./install.sh --uninstall \
  --install-root "$HOME/.local/share/ipgw-meta" --bin-dir "$HOME/.local/bin"
```

自定义安装请沿用原目录。卸载只清理 CLI 管理的程序和入口，保留账号配置、系统凭据库和独立安装的桌面端。
