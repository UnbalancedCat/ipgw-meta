---
title: 安装包与校验
searchTitle: 离线安装与 SHA-256 校验指南
description: 无法直接访问 GitHub 时，如何下载安装包、核对校验和，在目标设备离线安装桌面端、独立 WebUI 或 CLI，并恢复旧版 Windows 入口。
---

目标设备无法访问 GitHub 时，可以先在另一台电脑下载文件。选包时看**目标设备**的系统和处理器架构。文件名中 `amd64` 对应 x64，`arm64` 对应 ARM64，`darwin` 表示 macOS。

## 核对下载

1. 从首页[下载与安装](/#install)进入对应的发布页。桌面端和独立 WebUI 使用 [ui-v0.2.4-beta](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/ui-v0.2.4-beta)，命令行使用 [v1.9.7](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/v1.9.7)。选用其他版本时，文件和安装命令里的版本号要一起换。
2. 下载安装包和同一发布页的 `SHA256SUMS`。离线安装 CLI 还要下载 `install.ps1`（Windows）或 `install.sh`（Linux、macOS）。UI 和 CLI 的清单同名，请放在不同目录。
3. 把同一版本的文件一起复制到目标设备上的私有目录。在该目录打开终端，按下表计算每个安装包和脚本的 SHA-256。请把示例文件名换成实际下载的文件名。

| 平台 | 校验命令示例 |
| --- | --- |
| Windows PowerShell | `Get-FileHash .\install.ps1 -Algorithm SHA256` |
| Linux | `sha256sum ipgw-web-linux-amd64.tar.gz` |
| macOS | `shasum -a 256 ipgw-gui-darwin-arm64.zip` |

在 `SHA256SUMS` 中找到与文件名完全一致的那一行，核对全部 64 位十六进制字符，字母大小写可以不同。找不到对应记录、摘要不一致或系统发出安全警告时，先停止安装，核对来源、版本和文件名。请保留系统防护。

## GUI 与 WebUI

离线安装可直接使用已校验的安装包。`install-ui.ps1` 和 `install-ui.sh` 运行时还要联网获取安装包。手动替换时，请先退出旧实例，备份配置和数据，将压缩包解压到独立目录。使用脚本时请参阅[桌面端升级说明](/getting-started/desktop-gui/#从旧版升级)。

| 平台 | 桌面端 `ipgw-gui` | 独立 WebUI `ipgw-web` |
| --- | --- | --- |
| Windows x64 | 解压 ZIP，运行 `ipgw-gui.exe`，需要 WebView2 | 解压 ZIP，运行 `.\ipgw-web.exe` |
| macOS Apple Silicon | 解压 ZIP，打开 `IPGW-Meta.app` | 解压 `.tar.gz`，运行 `./ipgw-web` |
| Linux x64 | Debian / Ubuntu 可用系统包管理器安装 `.deb`。也可解压 `.tar.gz`，运行 `./ipgw-gui` | 解压 `.tar.gz`，运行 `./ipgw-web` |
| Linux ARM64 | 此版本未提供桌面包 | 解压 `.tar.gz`，运行 `./ipgw-web` |

离线前确认系统依赖已备齐，尤其是 Windows 的 WebView2 和 Linux 桌面所需的 GTK4、WebKitGTK。独立 WebUI 默认只监听本机，跨设备使用请先配置[管理令牌和 HTTPS 入口](/guides/web-service/#反向代理)。

安装后，在桌面端或宽屏 WebUI 的「设置与安全 → 版本与安全更新」核对版本。手机端请打开「系统 → 关于」。

## CLI 离线安装

请先按[核对下载](#核对下载)检查脚本和压缩包。以下命令从清单读取对应文件的摘要，交给安装器再次核对压缩包和其中的程序。保留压缩包原样，无需手动解压。

| 平台 | x64 | ARM64 |
| --- | --- | --- |
| Linux | `ipgw-meta-linux-amd64.tar.gz` | `ipgw-meta-linux-arm64.tar.gz` |
| macOS | `ipgw-meta-darwin-amd64.tar.gz` | `ipgw-meta-darwin-arm64.tar.gz` |
| Windows | `ipgw-meta-windows-amd64.zip` | `ipgw-meta-windows-arm64.zip` |

### Linux 与 macOS

以下以 Linux x64 的个人安装为例。请在文件所在目录执行，并按上表更换 `archive`。压缩包和自定义安装目录都要使用不经过符号链接的绝对路径。macOS 上若安装器拒绝默认临时目录，可在下面的 `bash` 前加 `TMPDIR=/private/tmp`。

```bash
archive=ipgw-meta-linux-amd64.tar.gz
digest=$(awk -v f="$archive" '$2 == f || $2 == "*" f {print $1}' SHA256SUMS)
bash ./install.sh --bundle "$PWD/$archive" --bundle-sha256 "$digest" \
  --version v1.9.7 --install-root "$HOME/.local/share/ipgw-meta" \
  --bin-dir "$HOME/.local/bin"
```

确认 `$HOME/.local/bin` 在 `PATH` 中，重新打开终端，运行 `ipgw-meta --version` 核对版本。

### Windows PowerShell

以下以 Windows x64 为例。ARM64 用户请将 `$archive` 改为上表对应的文件名。压缩包、临时目录和安装目录都应位于本地固定磁盘，路径中不能包含符号链接、目录联接（Junction）或其他重解析点。自定义安装时，安装目录（`-InstallRoot`）和命令目录（`-BinDir`）必须在同一个卷上。

```powershell
$archive = 'ipgw-meta-windows-amd64.zip'
$pattern = '^([0-9a-fA-F]{64})\s+\*?' + [regex]::Escape($archive) + '$'
$entries = @(Select-String -LiteralPath .\SHA256SUMS -Pattern $pattern -CaseSensitive)
if ($entries.Count -ne 1) { throw '请核对安装包文件名和校验清单' }
$digest = $entries[0].Matches[0].Groups[1].Value
.\install.ps1 -BundlePath (Resolve-Path $archive).Path -BundleSha256 $digest -Version v1.9.7
```

安装后重新打开 PowerShell，运行 `ipgw-meta --version` 核对版本。如果系统阻止运行脚本，请先核对来源和摘要，再用 `Get-ExecutionPolicy -List` 查看本机策略，必要时联系管理员。

## 旧版 Windows 恢复

在 Windows 上用过 CLI `v1.5.0` 至 `v1.8.1` 的内置自更新时，终端中的命令和安装目录里的 `active` 可能指向不同版本。即使版本号正确，也建议用 `v1.8.2` 或更高版本的同批脚本和安装包，按原安装路径覆盖安装一次。自定义安装请沿用原来的 `-InstallRoot` 和 `-BinDir`。

重新打开 PowerShell，用 `Get-Command ipgw -All` 和 `where.exe ipgw` 查看入口顺序。若先找到旧版 `%USERPROFILE%\.ipgw\bin\ipgw.exe`，请按[路径检查](/getting-started/cli/#升级后仍显示旧版本)调整 `PATH`，保留旧配置。遇到无法确认归属的文件时，请保留原件，先核对安装路径。

确认路径正确后，分别运行 `ipgw -V`、`ipgw-meta -V` 和 `ipgw-legacy -V`，三个入口都应显示目标版本。
