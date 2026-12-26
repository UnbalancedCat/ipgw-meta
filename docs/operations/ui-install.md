# 桌面客户端与 WebUI 安装指南

在 [GitHub Releases](https://github.com/UnbalancedCat/ipgw-meta/releases) 中选择目标 `ui-v*` 版本。个人电脑通常安装 `ipgw-gui`，服务器可选独立 `ipgw-web` 或 [Docker 部署](../dockerhub.md)。命令行客户端使用[独立安装包](offline-install.md)。

## 选包与校验

| 平台 | 桌面 GUI | 独立 WebUI |
|---|---|---|
| Windows x64 | `ipgw-gui-windows-amd64.zip` | `ipgw-web-windows-amd64.zip` |
| macOS Apple Silicon | `ipgw-gui-darwin-arm64.zip` | `ipgw-web-darwin-arm64.tar.gz` |
| Linux x64 | `ipgw-gui-linux-amd64.deb` 或 `ipgw-gui-linux-amd64.tar.gz` | `ipgw-web-linux-amd64.tar.gz` |
| Linux arm64 | 暂无 | `ipgw-web-linux-arm64.tar.gz` |

从同一版本下载 `SHA256SUMS` 和所需文件。在 PowerShell 中用 `Get-FileHash -Algorithm SHA256 文件名`，在 Linux 用 `sha256sum 文件名`，在 macOS 用 `shasum -a 256 文件名` 比对。手动安装时解压对应归档，Debian / Ubuntu 优先安装 .deb 包以自动处理依赖。Windows GUI 需要 WebView2。

发现校验不符或系统安全警告时，请停止运行，复核发布来源、文件名和校验值。保留防护设置，向维护者反馈版本、平台和脱敏后的告警信息。

在 Debian / Ubuntu 上，桌面安装脚本优先用 APT 安装 `.deb` 到 `/usr/bin/ipgw-gui`，同时处理 GTK4 和 WebKitGTK 依赖。包内提供 Ubuntu 24.04+ 的 WebKitGTK 沙箱配置。显式指定 `--bin-dir` 或没有 APT 时使用压缩包。Linux arm64 可运行 WebUI，桌面包目前仅提供 x64。

Ubuntu 24.04 及以上版本若提示 WebKitGTK 沙箱权限不足，请改用带 AppArmor 配置的 `.deb`，保留系统防护。Linux 用户目录含空格时，请把整个路径放进引号，例如 `--bin-dir "$HOME/My Apps/bin"`。安装目录含 `%` 或 `=` 时，菜单与自启动入口需要支持 `-C` 的 GNU `/usr/bin/env`。

## 使用安装脚本

从同一发布页下载安装脚本并校验。以下示例适用于 `ui-v0.2.4-beta` 发布后，其他版本请替换标签。默认安装桌面 GUI。

**Windows PowerShell**

```powershell
.\install-ui.ps1 -Version ui-v0.2.4-beta
```

**Linux 或 macOS**

```sh
bash ./install-ui.sh --version ui-v0.2.4-beta
```

独立 WebUI 在命令末尾添加 `-Component web` 或 `--component web`。同时安装两者时将 `web` 换成 `all`。远程部署前请阅读 [WebUI 管理鉴权与 HTTPS 设置](../reference/webui.md)。

### Linux 和 macOS 脚本升级后恢复桌面客户端

以下行为适用于本分支的 `install-ui.sh`。先运行 `bash ./install-ui.sh --help` 查看脚本是否支持这两个开关。历史发行包中的脚本可能没有这些选项。

| 选项 | 安装完成后的行为 |
| --- | --- |
| 默认 | 仅当安装前在本次桌面会话中运行着唯一可确认的目标客户端时，尝试恢复它。首次安装、原先没运行或升级中自行退出时不启动 |
| `--no-launch` | 保留运行中的客户端，不自动停止或启动。请自行重启以使用新版 |
| `--launch` | 允许原先没有实例时启动。仍须通过用户、桌面会话及实例检查 |

两个开关互斥，仅适用于安装 `gui` 或 `all`。用于 `--component web` 或 `--uninstall` 时，脚本在下载安装前以状态码 2 退出。安装 `all` 时先处理桌面端。如果后续 WebUI 安装失败，脚本仍报告失败，已恢复的桌面端不会再重启一次。

请在自己的桌面终端以普通用户执行。APT 需要时会单独请求授权。脚本在安装校验通过后，才向确认的旧实例请求正常退出，最多等待约 10 秒。可以判断原先只有托盘图标时恢复托盘，无法判断则优先显示主窗口。若目标版本不支持对应开关，则使用该版本自身的启动行为。

如果从用户目录迁移到 APT 安装，脚本会在清理前重新检查旧程序。其他会话仍在使用旧版、等待授权期间启动了旧版、新版恢复失败或自启动命令含自定义参数时，脚本会保留用户目录中的程序和入口。请先核对应用菜单、开机自启动指向的路径和实际运行版本。

如果看到手动重启提示，请先检查桌面和托盘，确认原客户端是否仍在运行，再用原来的配置打开已安装版本并核对自动重连。多实例、SSH、无桌面、整段脚本以 root 运行、工作目录或自定义配置无法确认时都可能需要手动操作。安装成功并不保证新进程已启动。macOS 替换失败且无法自动恢复时，请保留提示中的备份目录。

## 卸载

退出应用，用原安装目录对应的脚本操作。下面示例卸载两种 UI 程序。只移除桌面端或独立 WebUI 时，把 `all` 改为 `gui` 或 `web`。

```powershell
.\install-ui.ps1 -Uninstall -Component all
```

```bash
bash ./install-ui.sh --uninstall --component all
```

Windows 也可从系统的「已安装的应用」卸载。上述命令保留共享账号配置和系统钥匙串。确认需要额外清除界面状态和日志时再加 `-PurgeUIData` 或 `--purge-ui-data`。若要删除账单历史，请先在「账单与历史」内逐个账号核对、导出或清理。容器的 `/data` 由部署者单独管理。

## 升级须知

- Linux 和 macOS 要使用新版的自动恢复功能，请先下载本次发行的脚本。安装前只运行一个目标客户端，留意终端中的手动重启提示。使用旧安装脚本仍按旧逻辑执行。
- Docker 镜像从 `0.2.4-beta` 起将保活锁放在可写配置目录下。原有 `XDG_CONFIG_HOME` 可保留。若使用 `0.2.0-beta` 至 `0.2.3-beta`，请按[容器说明](../dockerhub.md#3-自动重连规则显示无法取得保活锁)显式指定可写目录。
- 从 `ui-v0.2.3-beta` 或更早版本手动升级到 `ui-v0.2.4-beta` 时，先停止旧实例并保留原来的配置和数据目录。核对自动重连规则、授权来源和历史记录后再恢复使用。升级后在「设置与安全 → 版本与安全更新」核对客户端版本和内置内核 `v1.9.7`，手机端在「系统 → 关于」查看。
- 手机访问 WebUI 时，点按或拖动底栏切换分组，在顶部选择页面。详见[手机导航](../reference/webui.md#手机导航)。桌面客户端仍使用侧边栏。
- 从 `ui-v0.2.2-beta` 起，「IPGW-Meta 官网」直接打开[新官网](https://ipgw-meta.unbalancedcat.cn/)。若浏览器未打开，可点击「复制网址」。`ui-v0.2.1-beta` 的旧入口会自动跳转，无需先升级才能查看安装指南。
- 界面改用十进制流量单位，1 GB 等于 1,000,000,000 字节。旧版显示约 17.23 GB 的用量现在约为 18.50 GB，原始字节数不变。
- 持久保存与自动同步按账号独立授权，默认关闭，已有选择保留。历史在运行 UI 服务的机器上以未加密的本地文件保存，同一实例的管理员可查看。共享 WebUI 开启前请确认访问范围，妥善保管导出的 ZIP。
- 调用 `POST /api/v1/keepalive/trigger` 的脚本需明确提供 `rule_id`。检查全部已启用规则时发送 `{"rule_id":""}`，单条传对应 ID，空请求或缺失字段返回 400。已授权的规则可能执行重连或换号。
- 更新多个客户端时，请避免旧版与新版同时运行同一出口的保活。旧版不参与跨进程互斥。详见[自动重连与暂停](../reference/webui.md#自动重连与暂停)。
