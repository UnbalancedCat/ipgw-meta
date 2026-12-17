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

## 使用安装脚本

从同一发布页下载安装脚本并校验。以下示例适用于 `ui-v0.2.0-beta` 发布后，其他版本请替换标签。默认安装桌面 GUI。

**Windows PowerShell**

```powershell
.\install-ui.ps1 -Version ui-v0.2.0-beta
```

**Linux 或 macOS**

```sh
bash ./install-ui.sh --version ui-v0.2.0-beta
```

独立 WebUI 在命令末尾添加 `-Component web` 或 `--component web`。同时安装两者时将 `web` 换成 `all`。远程部署前请阅读 [WebUI 管理鉴权与 HTTPS 设置](../reference/webui.md)。

## 升级须知

- 界面改用十进制流量单位，1 GB 等于 1,000,000,000 字节。旧版显示约 17.23 GB 的用量现在约为 18.50 GB，原始字节数不变。
- 持久保存与自动同步按账号独立授权，默认关闭，已有选择保留。历史在运行 UI 服务的机器上以未加密的本地文件保存，同一实例的管理员可查看。共享 WebUI 开启前请确认访问范围，妥善保管导出的 ZIP。
- 调用 `POST /api/v1/keepalive/trigger` 的脚本需明确提供 `rule_id`。检查全部已启用规则时发送 `{"rule_id":""}`，单条传对应 ID，空请求或缺失字段返回 400。已授权的规则可能执行重连或换号。
- 更新多个客户端时，请避免旧版与新版同时运行同一出口的保活。旧版不参与跨进程互斥。详见[自动重连与暂停](../reference/webui.md#自动重连与暂停)。
