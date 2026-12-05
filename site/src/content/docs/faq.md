---
title: 常见问题
description: 排查 Clash 或 Mihomo TUN 超时、宿舍路由器断网，以及离线安装、凭据存放和客户端更新问题。
---

## 网络与登录

### 开启 Clash 或 Mihomo 代理后登录超时怎么办？

如果出现 `operation timed out` 或 CLI 退出码 `3`，先确认设备已接入校园网。客户端默认直连网关，TUN 的系统路由和 Fake-IP 仍会影响网关访问。开启 TUN 时可按下面的步骤检查配置。

1. 把 `+.neu.edu.cn` 加入当前配置的 `dns.fake-ip-filter`。
2. 把 `DOMAIN-SUFFIX,neu.edu.cn,DIRECT` 放到 `rules` 顶部，重新加载配置后再试。
3. 若仍超时，可临时关闭 TUN 确认问题是否与代理有关，再检查校园网接入、DNS 和系统时间。更多检查项见[无头认证与网络排障手册](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/runbooks/headless-auth.md)。

### 宿舍路由器或多设备环境下如何避免误踢或断网？

NAT 模式下，校园网看到的是宿舍路由器外网口的会话。路由器下的电脑和手机可能共享这条会话，注销或踢掉它都会影响这些设备。

- 先用「刷新状态」或 `ipgw-meta status` 确认当前在线账号。管理设备时先查看[在线设备列表](/guides/devices-and-billing/)，按会话 ID 单独下线。
- 保留自动重连的「其他账号在线时自动注销并切换」为关闭。确实要切换账号或全踢时，先确认同一会话上的设备可以断网。
- 如果路由器改写跳转，使客户端无法识别接入点（`ac_id` 发现失败，退出码 `6`），可按[官方 Key 登录步骤](/guides/auth-methods/#官方-ipgw-key-免密登录)改用 `ipgw-key`。

### 为什么不能用「能否访问公网」判断登录成功？

公网可能经另一张网卡可达，也可能是路由器上已有的账号在放行。一次新登录必须先得到**网关明确的业务成功响应**，再确认**最终状态在线**，并核对**最终用户名与目标账号精确匹配**。三项都满足时，客户端才会报告成功。可在「总览」或用 `ipgw-meta status` 核对账号。查看[登录成功判据（PROTO-LOGIN-001）](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/architecture/protocol-correctness.md#proto-login-001登录成功不变量)。

## 安装与更新

### 无法访问 GitHub 时如何离线安装？

1. 在一台能访问 GitHub 的设备上，从同一个 CLI 发布页下载目标系统和架构对应的归档、安装器（Windows 的 `install.ps1`，Linux 或 macOS 的 `install.sh`）及发布页中的 `SHA256SUMS`。[GitHub Releases](https://github.com/UnbalancedCat/ipgw-meta/releases)
2. 把文件转到目标设备的私有本地目录。在安装器所在目录运行下面对应平台的命令。把示例路径换成归档的本地绝对路径，把校验值换成 `SHA256SUMS` 中对应归档的 64 位十六进制值。

   **Windows PowerShell**

   ```powershell
   .\install.ps1 -BundlePath 'C:\Downloads\ipgw-meta-windows-amd64.zip' -BundleSha256 '<归档的 SHA-256>'
   ```

   **Linux 示例，macOS 使用对应的 darwin 归档**

   ```bash
   bash ./install.sh --bundle '/home/user/downloads/ipgw-meta-linux-amd64.tar.gz' --bundle-sha256 '<归档的 SHA-256>'
   ```

3. 安装器会在本机校验归档并安装。重新打开终端，运行 `ipgw-meta --version` 核对结果。[CLI 离线安装规范](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/operations/offline-install.md)

如需离线使用桌面端或独立 WebUI，从对应 `ui-v*` 发布页下载适合目标系统的 GUI 或 WebUI 压缩包和 `SHA256SUMS`，转到目标设备校验后解压运行。[桌面端与 WebUI 发布记录](/changelog/#桌面客户端与-webui)

### ipgw、ipgw-meta、ipgw-legacy 三个命令怎么选？

日常操作和新脚本优先用 `ipgw-meta`，直接运行会进行只读状态查询或显示帮助。要延续旧版 `info`、`kick` 等用法可选 `ipgw-legacy`，它在无参数时会尝试登录。想用短命令时用 `ipgw`，运行 `ipgw mode` 可确认它指向哪个入口。查看[三个 CLI 入口](/getting-started/cli/#选哪个命令)。

### CLI 与桌面端、WebUI 怎么分别更新？

| 安装方式 | 版本线 | 如何更新 |
| --- | --- | --- |
| 命令行客户端 | `v1.x` | 用 `ipgw-meta update --check` 检查，用 `ipgw-meta update` 校验并安装更新。 |
| 桌面客户端、独立运行的 WebUI | `ui-v*` | 在「设置与安全」检查更新，看到可用的界面版本时，可点「立即更新并重启」。 |
| Docker WebUI | `ui-v*` 对应的镜像标签 | 在 Compose 目录拉取新镜像并重建容器，见 [Docker 镜像升级步骤](/getting-started/web-docker/#更新-docker-镜像)。 |

桌面端与 WebUI 的更新页同时显示界面版本和内置协议内核版本。应用内更新会一起替换当前程序及其内核。查看[双版本线更新日志](/changelog/)和 [CLI 自更新规范（ADR-0030）](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/architecture/decisions/ADR-0030-self-update-trust-and-atomic-apply.md)。

## 凭据安全

### 密码和 ipgw-key 存在哪里？安全吗？

桌面端可交给系统凭据库保管，例如 macOS 钥匙串（Keychain）或 Windows 凭据管理器（Credential Manager）。NAS 和服务器可选 `file` 文件托管（Unix 用 `0600`，Windows 限制文件 ACL）或 `env` 环境变量托管。CLI 单次交互时还可选 `prompt`，每次用到时再输入。

`config.yaml` 只记录引用，如钥匙串条目标识、文件路径或环境变量名。客户端通过校验证书的 HTTPS 与学校认证服务通信。从其他设备打开 WebUI 时请使用 HTTPS，并把密码、Key 和管理员令牌留在所选的存储位置。查看[凭据与传输安全边界](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/architecture/security.md)。
