---
title: 桌面 GUI
description: 在 Windows、Linux 或 macOS 安装 IPGW-Meta，完成首次登录，并设置托盘与开机自启。
---

桌面客户端 `ipgw-gui` 适合日常使用校园网的个人电脑。连接校园有线网络或 Wi-Fi 后，可以在窗口里登录、查看在线账号，也可以在系统托盘里快速操作。

## 安装

脚本安装 `ui-v*` 版本线的桌面客户端，并自动校验下载包的 SHA-256。预编译桌面版支持 Windows x64、Linux x64 和搭载 Apple 芯片的 Mac。

### Windows PowerShell

```powershell
irm https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.ps1 | iex
```

安装完成后，在「开始」菜单打开 **IPGW-Meta**。

### Linux 与 macOS

```bash
curl -fsSL https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.sh | bash
```

Linux 可从应用菜单打开 **IPGW-Meta**，默认可执行文件在 `~/.local/bin/ipgw-gui`。macOS 打开 `~/Applications/IPGW-Meta.app`。

## 第一次登录

1. 打开「总览」，点「刷新状态」，查看网关显示的在线状态和当前账号。
2. 想先试用时，点「临时登录」，填写自己的学号，选择账密、扫码、短信或 Key。经常使用同一账号时，在「账号配置」建立一个常用配置，再回「总览」选择它登录。
3. 登录完成后，确认「总览」显示「已在线」，并核对当前账号。各方式的操作见[认证方式](/guides/auth-methods/)。

![桌面客户端总览，显示在线账号、认证方式和自动重连状态](/screenshots/overview.png)

## 托盘快控与开机自启

托盘图标用彩色、灰白、琥珀色分别表示在线、离线和告警。**单击**打开快控面板，可查看账号、登录、注销或切换自动重连。**双击**打开主窗口。

![托盘快控面板，可查看当前账号、登录或注销](/screenshots/tray.png)

在「设置与安全 → 窗口与启动」按需开启以下选项。

- **开机自启**在进入系统桌面后启动客户端。
- **静默启动**让客户端启动时直接驻留托盘。和开机自启搭配使用，登录系统时主窗口会保持隐藏。
- **关闭时最小化到托盘**让客户端在关掉窗口后继续运行，已启用的[自动重连](/guides/network-and-reconnect/)也会继续工作。

## 卸载

Windows 也可在「设置 → 应用 → 已安装的应用」里卸载。下面的命令会移除桌面客户端及已安装的无头 WebUI，默认保留共享配置与凭据。只想移除桌面端时，把命令里的 `all` 改为 `gui`。

### Windows PowerShell

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.ps1))) -Uninstall -Component all
```

### Linux 与 macOS

```bash
curl -fsSL https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.sh | bash -s -- --uninstall --component all
```

如需一并清理 UI 偏好和日志，Windows 追加 `-PurgeUIData`，Linux 与 macOS 追加 `--purge-ui-data`。查看[桌面端与 WebUI 参考](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/reference/webui.md)。
