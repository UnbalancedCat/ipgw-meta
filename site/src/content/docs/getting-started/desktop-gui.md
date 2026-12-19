---
title: 桌面 GUI
description: 在 Windows、Linux 或 macOS 安装 IPGW-Meta，完成首次登录，并设置托盘与开机自启。
---

桌面客户端 `ipgw-gui` 适合日常使用校园网的电脑。第一次使用可以直接扫码，常用账号可以保存配置，随后从托盘查看状态或登录。

## 安装

在 [ui-v0.2.0-beta 发布页](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/ui-v0.2.0-beta) 下载系统对应的安装脚本和 `SHA256SUMS`。在下载目录核对脚本的 SHA-256，匹配后再运行对应的安装命令。脚本会联网下载并校验安装包。

### Windows PowerShell

支持 Windows x64，需要 WebView2。运行 `Get-FileHash -Algorithm SHA256 .\install-ui.ps1` 核对脚本。安装后从「开始」菜单打开 **IPGW-Meta**。

```powershell
.\install-ui.ps1 -Version ui-v0.2.0-beta
```

### Linux 与 macOS

Linux x64 用 `sha256sum install-ui.sh`，搭载 Apple 芯片的 Mac 用 `shasum -a 256 install-ui.sh` 核对脚本。

```bash
bash ./install-ui.sh --version ui-v0.2.0-beta
```

Debian / Ubuntu 默认优先通过 APT 安装 `.deb` 包及依赖，程序在 `/usr/bin/ipgw-gui`。没有 APT 时默认解压到 `~/.local/bin`。macOS 从 `~/Applications/IPGW-Meta.app` 打开。

:::note
也可按[平台选包表](https://github.com/UnbalancedCat/ipgw-meta/blob/ui-v0.2.0-beta/docs/operations/ui-install.md)手动下载安装。Linux arm64 可使用[独立 WebUI 或 Docker](/getting-started/web-docker/)。遇到校验不符或系统安全警告时先停止运行，核对来源和文件名，保留系统防护。
:::

## 第一次登录

1. 接入校园有线网络或 Wi-Fi，在「首页」点「刷新状态」，核对当前在线账号。已有其他账号在线时，先确认换号会影响哪些设备。
2. 在「临时登录」区点「扫码登录」，填写学号或工号，按提示扫码确认。也可选择密码、IPGW Key 或短信。经常使用同一账号时，可到「账号配置」[保存常用配置](/guides/auth-methods/)。
3. 确认客户端提示登录成功，「首页」显示「已在线」，并核对显示的账号与目标一致。

![桌面首页示例，显示在线账号、流量、余额与两张网卡的重连规则](/screenshots/overview.png)

[查看流量与账单](/guides/devices-and-billing/) · [设置多网卡自动重连](/guides/network-and-reconnect/)

## 托盘快控与开机自启

Windows 和 macOS 单击托盘图标可打开快控面板。如果 Mini 已显示，单击会聚焦 Mini。Windows 双击托盘图标、macOS 从菜单选择「打开主面板」，可以恢复上次使用的窗口模式。

<img src="/screenshots/tray.png" width="332" alt="托盘快控面板，可查看账号、登录或注销" />

Linux 可在「设置与安全 → 窗口与启动 → 高级设置」选择托盘快控方式。自动模式识别到 GNOME AppIndicator 时会复用主窗口，托盘菜单提供「打开完整面板」和「打开 Mini 面板」。

在「设置与安全 → 窗口与启动」按需开启以下选项。

- **开机自启**在进入系统桌面后启动客户端。
- **静默启动**让客户端启动时直接驻留托盘。和开机自启搭配使用，登录系统时主窗口会保持隐藏。
- **关闭时最小化到托盘**让客户端在关掉窗口后继续运行，已启用的[自动重连](/guides/network-and-reconnect/)也会继续工作。

## 从旧版升级

升级前先退出旧实例，保留原来的配置和数据目录。升级后在「设置与安全」核对版本、自动重连授权和[账单与历史](/guides/devices-and-billing/#保存和自动同步)。同一出口只保留一份运行中的重连任务。

![设置与安全页面示例](/screenshots/settings.png)

## 卸载

退出程序后，在已校验的脚本目录运行对应命令。自定义安装目录需沿用原路径。

- Windows PowerShell 运行 `.\install-ui.ps1 -Uninstall -Component gui`。
- Linux 与 macOS 运行 `bash ./install-ui.sh --uninstall --component gui`。

以上命令保留共享账号配置和系统钥匙串。将 `gui` 换成 `web` 可单独移除 WebUI，换成 `all` 可移除两者。需要删除账单历史时，卸载前先在「账单与历史」内按账号核对、导出或清理。
