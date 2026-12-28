---
title: 桌面 GUI
description: 在 Windows、macOS 或 Linux 上安装东北大学校园网桌面客户端，首次扫码登录，设置托盘、开机自启和断线自动重连。
---

在电脑上使用校园网，安装桌面客户端 `ipgw-gui` 后就可以扫码登录。以后从系统托盘打开快控面板，就能查看连接状态或切换账号。

## 安装

### 直接下载

在首页点「下载 Windows x64」或「下载 macOS Apple Silicon」可直接获取对应的 ZIP。如果电脑的系统或处理器架构不同，点[所有平台与安装方式](/#install)，选择「桌面客户端」和目标平台。

从下载区或同一版本的 GitHub 发布页获取 `SHA256SUMS`，按文件名[核对安装包的 SHA-256](/guides/verify/#核对下载)。校验通过后，按下表打开客户端。

| 平台 | 打开方式 |
| --- | --- |
| Windows x64 | 解压 ZIP，运行 `ipgw-gui.exe`。需要 WebView2。 |
| macOS Apple Silicon | 解压 ZIP，打开 `IPGW-Meta.app`。 |
| Linux x64 | Debian / Ubuntu 优先用系统包管理器安装 `.deb`。使用 `.tar.gz` 时，解压后运行 `ipgw-gui`。 |

Linux arm64 可使用[独立 WebUI 或 Docker](/getting-started/web-docker/)。遇到校验不符或系统安全警告时先停止运行，保留系统防护，核对[安装包来源、文件名和校验值](/guides/verify/#gui-与-webui)。

### 使用安装脚本

在首页[下载与安装](/#install)选择「桌面客户端」和目标平台。点「查看命令」检查脚本来源，再将在线安装命令复制到 PowerShell 或 Bash 运行。脚本会下载并校验安装包。目标设备无法联网时，请按[离线安装步骤](/guides/verify/#gui-与-webui)准备文件。

也可以先下载脚本和同版本的 `SHA256SUMS`，在下载目录核对脚本后再运行。下文以 [ui-v0.2.4-beta](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/ui-v0.2.4-beta) 为例。安装其他版本时，脚本、清单和版本参数要一起更换。

#### Windows PowerShell

运行 `Get-FileHash -Algorithm SHA256 .\install-ui.ps1` 核对脚本。通过脚本安装后，从「开始」菜单打开 **IPGW-Meta**。

```powershell
.\install-ui.ps1 -Version ui-v0.2.4-beta
```

#### Linux 与 macOS

Linux x64 用 `sha256sum install-ui.sh`，搭载 Apple 芯片的 Mac 用 `shasum -a 256 install-ui.sh` 核对脚本。

```bash
bash ./install-ui.sh --version ui-v0.2.4-beta
```

Debian / Ubuntu 默认优先通过 APT 安装 `.deb` 包及依赖，程序在 `/usr/bin/ipgw-gui`。没有 APT 时默认解压到 `~/.local/bin`。macOS 从 `~/Applications/IPGW-Meta.app` 打开。

## 第一次登录

1. 接入校园有线网络或 Wi-Fi，在「首页」点「刷新状态」。若已有其他账号在线，先确认换号会影响哪些设备。
2. 在「临时登录」区点「扫码登录」，填写学号或工号。客户端会用它核对最终在线的账号。选择智慧东大 App 或微信 / 企业微信，在手机上扫码确认。
3. 回到「首页」，确认状态为「已在线」，显示的账号与刚才填写的一致。

还可以用统一身份认证（CAS）密码、IPGW Key 或短信验证码登录。经常在这台电脑上使用同一账号，可以[保存账号配置](/guides/auth-methods/#账号密码托管)。需要断线后自动登录，再为该账号[授权自动重连](/guides/network-and-reconnect/)。

![桌面首页示例，显示在线账号、流量、余额与两张网卡的重连规则](/screenshots/overview.png)

<a href="/#demo" data-demo-scene="desktop">体验桌面客户端</a>

[查看流量与账单](/guides/devices-and-billing/) · [设置多网卡自动重连](/guides/network-and-reconnect/)

## 托盘快控与开机自启

在 Windows 和 macOS 上，单击托盘图标可打开贴边的**快控面板**。点到其他窗口，面板就会收起。

想把面板留在桌面上，可以将它从托盘旁拖出来。松手后，主窗口会切换到 **Mini 模式**。如果 Mini 窗口已经显示，单击托盘图标会让它回到前台。要恢复上次使用的窗口模式，在 Windows 上双击托盘图标，在 macOS 上从菜单选择「打开主面板」。

<img src="/screenshots/tray.png" width="332" alt="快控面板，可查看账号、登录或注销" />

<a href="/#demo" data-demo-scene="tray">体验快控面板</a>

在 Linux 上，进入「设置与安全 → 窗口与启动 → 高级设置」选择托盘快控方式。自动模式识别到 GNOME AppIndicator 时会复用主窗口。此时可从托盘菜单选择「打开完整面板」或「打开 Mini 面板」。

在「设置与安全 → 窗口与启动」按需开启以下选项。

- **开机自启**在进入系统桌面后启动客户端。
- **静默启动**让客户端启动时直接驻留托盘。和开机自启搭配使用，登录系统时主窗口会保持隐藏。
- **关闭时最小化到托盘**让客户端在关掉窗口后继续运行，已启用的[自动重连](/guides/network-and-reconnect/)也会继续工作。

## 从旧版升级

升级前保留原来的配置和数据目录。手动解压替换或使用 Windows 安装脚本时，先退出旧客户端。

在 Linux 或 macOS 上，请在自己的桌面终端以普通用户运行本版 `install-ui.sh`。APT 需要时会单独请求授权。安装前若当前会话只有一个能确认的目标客户端，校验通过后脚本会尝试重新打开它。能够识别原先在托盘时会恢复托盘，无法判断时默认显示主窗口。首次安装或原先没有运行时，默认不会启动。

使用 `--no-launch` 可保留原先的进程，之后需要手动重启。通过 SSH 升级、同时运行多个实例或看到手动重启提示时，先检查桌面和托盘，再决定是否打开新版。详见[安装脚本的适用条件](https://github.com/UnbalancedCat/ipgw-meta/blob/ui-v0.2.4-beta/docs/operations/ui-install.md#linux-和-macos-脚本升级后恢复桌面客户端)。

升级后在「设置与安全」核对版本、自动重连授权和[账单与历史](/guides/devices-and-billing/#保存和自动同步)。同一出口只保留一份运行中的重连任务。

需要查阅新版说明时，在「设置与安全 → 版本与安全更新」点「IPGW-Meta 官网」。桌面端会打开系统浏览器，独立 WebUI 会打开新标签页。没有跳转时，点「复制网址」并粘贴到浏览器。手机端入口在「系统 → 关于」。在本站演示中点击只会提示「已在官网」。

![设置与安全页面示例](/screenshots/settings.png)

## 卸载

以下命令适用于通过脚本安装的客户端。退出程序后，在已校验的脚本目录运行对应命令。自定义安装目录需沿用原路径。

- Windows PowerShell 运行 `.\install-ui.ps1 -Uninstall -Component gui`。
- Linux 与 macOS 运行 `bash ./install-ui.sh --uninstall --component gui`。

以上命令会保留共享账号配置和系统凭据库中的记录。将 `gui` 换成 `web` 可单独移除 WebUI，换成 `all` 可移除两者。需要删除账单历史时，卸载前先在「账单与历史」内按账号核对、导出或清理。
