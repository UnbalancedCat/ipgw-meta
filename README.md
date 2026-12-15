<p align="center">
  <img src="./assets/logo.png" width="180" alt="IPGW-Meta logo"/>
</p>

<h1 align="center">IPGW-Meta</h1>

<p align="center">东北大学非官方、跨平台校园网客户端（桌面 GUI / NAS WebUI / 命令行 CLI）与 Go SDK</p>

<p align="center">
  <a href="https://github.com/UnbalancedCat/ipgw-meta/releases"><img src="https://img.shields.io/github/v/release/UnbalancedCat/ipgw-meta?filter=v*&label=CLI%20%2F%20SDK&color=2563eb" alt="CLI / SDK Release"/></a>
  <a href="https://github.com/UnbalancedCat/ipgw-meta/releases"><img src="https://img.shields.io/github/v/release/UnbalancedCat/ipgw-meta?include_prereleases&filter=ui-v*&label=GUI%20%2F%20WebUI&color=10b981" alt="GUI / WebUI Release"/></a>
  <a href="https://hub.docker.com/r/unbalancedcat/ipgw-meta"><img src="https://img.shields.io/docker/v/unbalancedcat/ipgw-meta?sort=semver&label=Docker&color=0ea5e9" alt="Docker Image"/></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-green" alt="License: MIT"/></a>
  <img src="https://img.shields.io/badge/Go-1.27%2B-00ADD8" alt="Go 1.27+"/>
</p>

<p align="center">
  <a href="#为什么选择-ipgw-meta">核心优势</a> |
  <a href="#桌面客户端与-webui--docker">桌面 GUI & WebUI</a> |
  <a href="#命令行客户端cli">命令行 CLI</a> |
  <a href="#版本与同类工具对比">对比</a> |
  <a href="#文档导航">文档导航</a> |
  <a href="#致谢与声明">致谢与声明</a>
</p>

IPGW-Meta 是原版 [`neucn/ipgw`](https://github.com/neucn/ipgw) 的新一代重制版，全面适配东北大学最新统一身份认证（CAS）与校园网网关，同时提供 **桌面客户端（`ipgw-gui`）**、**NAS / 服务器无头 WebUI（`ipgw-web` & Docker）**、**命令行客户端（`ipgw` / `ipgw-meta` / `ipgw-legacy`）** 与 **Go SDK**，四端共用同一套协议内核与安全凭据托管。

---

**tui-dev 异机测试**　[构建、离线预览并验证 v1.10 终端控制台](docs/operations/v1.10-tui-verification.md)。测试 CLI / SDK 1.9.2 和 GUI / WebUI 0.1.19-beta 请单独检出 [cli-dev](https://github.com/UnbalancedCat/ipgw-meta/blob/cli-dev/docs/operations/cli-dev-testing.md)。

## 为什么选择 IPGW-Meta

- **更安全**：全程 HTTPS 严格校验证书，密码默认存入操作系统凭据库（钥匙串 / Credential Manager）或 `0600` 权限文件，配置文件零明文密码；登录后精确核对网关返回的实际在线学号，不以“能访问公网”误判登录成功。
- **全方式认证**：完整支持 **账号密码托管 / 扫码登录（智慧东大 App & 微信 / 企业微信）/ 短信验证码登录 / 官方 `ipgw-key` 免密登录**，以及免建配置的一次性临时登录（支持指定出口网卡）。
- **全场景覆盖**：
  - **个人电脑**：轻量桌面客户端（系统托盘状态、快控面板、完整和 Mini 主窗口、开机自启与静默启动）；
  - **NAS / 软路由 / 服务器**：纯 Go 无头 WebUI 与 `linux/amd64` + `linux/arm64` 多架构 Docker 镜像（支持多网卡自动重连、手机端自适应布局，以及面向极空间 / 群晖 / Nginx / Caddy 反向代理的 `/data/ipgw-web.yaml` 可视化热配置）；
  - **终端与脚本用户**：零依赖单文件 CLI（保留老版 `ipgw-legacy` 兼容习惯）+ JSON 机器输出 + 公共 Go SDK。
- **更省心维护**：在线设备查看与远程踢下线、套餐流量余额与账单明细、多网卡状态扫描、分级脱敏日志与轮转、无秘密配置备份恢复，以及CLI 与客户端各自检查更新、Markdown 更新日志弹窗与一键升级/卸载。

---

## 桌面客户端与 WebUI / Docker

桌面客户端（`ipgw-gui`）与无头 WebUI（`ipgw-web`）使用独立版本线 `ui-v*`，当前发布版为 [`ui-v0.1.15-beta`](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/ui-v0.1.15-beta)。下一版 `ui-v0.1.16-beta` 待发布（新增手机端正文横滑切页），内置协议内核版本为 `v1.8.1`，客户端检查更新时只查询 UI 发布线。功能、API 与反向代理说明见 [WebUI 与桌面端参考](docs/reference/webui.md)。

### 界面预览

<table>
  <tr>
    <td width="72%" align="center">
      <img src="./docs/assets/screenshots/overview.png" alt="IPGW-Meta 总览页" />
      <br /><sub>总览面板（实时网关状态 / 多方式登录 / 自动重连 / 最近活动）</sub>
    </td>
    <td width="28%" align="center">
      <img src="./docs/assets/screenshots/tray.png" alt="IPGW-Meta 托盘快控面板" />
      <br /><sub>系统托盘快控小面板</sub>
    </td>
  </tr>
</table>

<details>
<summary>展开查看更多界面截图（多网卡扫描 / 自动重连 / 分级日志 / 设置与安全 / 手机端 WebUI）</summary>

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./docs/assets/screenshots/network.png" alt="多网卡扫描" />
      <br /><sub>多网卡枚举与校园网状态扫描</sub>
    </td>
    <td width="50%" align="center">
      <img src="./docs/assets/screenshots/reconnect.png" alt="自动重连规则" />
      <br /><sub>多网卡 / 多账号独立自动重连</sub>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center">
      <img src="./docs/assets/screenshots/logs.png" alt="运行日志" />
      <br /><sub>分级脱敏日志（手动落盘 + 轮转）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./docs/assets/screenshots/settings.png" alt="设置与安全" />
      <br /><sub>通用偏好 / 目录备份 / 客户端更新与反代安全</sub>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center">
      <img src="./docs/assets/screenshots/mobile-overview.png" width="260" alt="手机端 WebUI 首页" />
      <br /><sub>手机端 WebUI 首页（无边界渐进模糊顶栏 + 深锌磨砂悬浮 Dock）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./docs/assets/screenshots/mobile-about.png" width="260" alt="手机端 WebUI 关于页" />
      <br /><sub>手机端「关于」页（版本信息与 Docker 升级命令）</sub>
    </td>
  </tr>
</table>

</details>

### 1. 一键安装与卸载（自动校验 SHA256，不影响已有 CLI）

预构建 GUI 与 WebUI 均支持 Windows x64 和 macOS Apple Silicon。Linux GUI 支持 x64，Linux WebUI 支持 x64 和 ARM64。

**Windows（PowerShell）**

```powershell
# 安装桌面客户端 ipgw-gui
irm https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.ps1 | iex

# 仅安装 WebUI。将 web 改为 all 可同时安装 GUI 和 WebUI
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.ps1))) -Component web

# 卸载。也可在「设置 → 应用 → 已安装的应用」中操作，默认保留共享配置与凭据
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.ps1))) -Uninstall -Component all
```

**Linux / macOS**

```shell
# 安装桌面客户端 ipgw-gui
curl -fsSL https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.sh | bash

# 仅安装 WebUI。将 web 改为 all 可同时安装 GUI 和 WebUI
curl -fsSL https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.sh | bash -s -- --component web

# 卸载。默认保留 config.yaml 与系统钥匙串，加 --purge-ui-data 可同时清理 UI 偏好与日志
curl -fsSL https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.sh | bash -s -- --uninstall --component all
```

在 Debian / Ubuntu 上，安装器默认通过 APT 安装 `ipgw-gui-linux-amd64.deb` 到 `/usr/bin/ipgw-gui`，由 APT 安装 GTK4 / WebKitGTK 运行依赖。包内的 AppArmor 配置供 Ubuntu 24.04+ 的 WebKitGTK 沙箱使用。显式指定 `--bin-dir` 或缺少 APT 时使用 `.tar.gz`。

首次打开预发布版可能遇到 Windows SmartScreen 或 macOS Gatekeeper。核对发布页的 `SHA256SUMS` 后，Windows 可在 SmartScreen 选择「更多信息 → 仍要运行」，macOS 可在「系统设置 → 隐私与安全性」选择「仍要打开」。

### 2. NAS / 软路由 Docker Compose 部署（默认端口 `19234`）

仓库根目录已提供 [`docker-compose.yml`](docker-compose.yml) 与 [`.env.example`](.env.example)（镜像同时发布至 Docker Hub `unbalancedcat/ipgw-meta` 与 GHCR `ghcr.io/unbalancedcat/ipgw-meta/ipgw-web`）：

```shell
cp .env.example .env   # 编辑 .env 设置强随机 IPGW_WEB_TOKEN
docker compose up -d
```

> 推荐 `network_mode: host`，容器可直接枚举宿主机网卡并执行自动重连。通过极空间 / 群晖远程访问或 Caddy / Nginx 反向代理访问时，可用 `IPGW_WEB_TRUST_PROXY` 和 `IPGW_WEB_TRUSTED_PROXIES` 配置受信任代理。留空相关环境变量时，可在「设置与安全」热配置并保存至 `/data/ipgw-web.yaml`。见 [Docker 部署说明](docs/dockerhub.md)。

---

## 命令行客户端（CLI）

命令行客户端使用 `v1.x` 稳定版本线，当前发布版为 [`v1.8.2`](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/v1.8.2)（包含三端安装与自更新修复）。完整命令和脚本用法见 [CLI 参考](docs/reference/cli.md) 与 [JSON CLI 参考](docs/reference/json-cli.md)。

### 一键安装与卸载 CLI

#### Windows（PowerShell）

```powershell
# 安装（默认当前用户，自动加入用户 PATH）
irm https://github.com/UnbalancedCat/ipgw-meta/releases/latest/download/install.ps1 | iex

# 卸载（保留 GUI、用户配置和 Windows 凭据管理器）
& ([scriptblock]::Create((irm https://github.com/UnbalancedCat/ipgw-meta/releases/latest/download/install.ps1))) -Uninstall
```

默认按当前用户安装，安装根目录为 `%LOCALAPPDATA%\Programs\IPGW-Meta`，命令入口目录为 `%LOCALAPPDATA%\IPGW-Meta\bin`。安装器会将命令入口目录加入用户 `PATH`。

使用自定义参数（如自定义安装目录或卸载自定义目录）时，以脚本块调用安装器。

```powershell
& ([scriptblock]::Create((irm https://github.com/UnbalancedCat/ipgw-meta/releases/latest/download/install.ps1))) -InstallRoot "$env:LOCALAPPDATA\Programs\IPGW-Meta-Custom" -BinDir "$env:LOCALAPPDATA\IPGW-Meta-Custom\bin"
```

下载 `.ps1` 文件后直接运行时，以本机 PowerShell 执行策略为准。可用 `Get-ExecutionPolicy -List` 查看策略。若 `RemoteSigned` 阻止运行，核对脚本 SHA-256 后用 `Unblock-File -LiteralPath .\install.ps1` 解除下载标记。

旧版 `ipgw update` 后若出现 `Existing binary entries do not match the managed active version`，请在 `v1.8.2` 发布后用上面的 PowerShell 安装命令覆盖一次。自定义安装须带上原来的两个目录参数。安装器会自动修复可核验的官方 CLI 文件。见 [旧版 Windows 安装迁移与恢复](docs/operations/offline-install.md#旧版-windows-安装迁移与恢复)。

#### Linux / macOS

**个人安装与卸载（推荐，免 sudo）**

```shell
# 安装
curl -fsSL https://github.com/UnbalancedCat/ipgw-meta/releases/latest/download/install.sh | bash -s -- --install-root "$HOME/.local/share/ipgw-meta" --bin-dir "$HOME/.local/bin"

# 卸载（默认保留 config.yaml 与系统钥匙串）
curl -fsSL https://github.com/UnbalancedCat/ipgw-meta/releases/latest/download/install.sh | bash -s -- --uninstall --install-root "$HOME/.local/share/ipgw-meta" --bin-dir "$HOME/.local/bin"
```

请确保 `~/.local/bin` 在 `PATH` 中。可在 shell 启动文件中加入 `export PATH="$HOME/.local/bin:$PATH"`。

**系统安装与卸载（全局 `/usr/local`）**

```shell
# 安装
curl -fsSL https://github.com/UnbalancedCat/ipgw-meta/releases/latest/download/install.sh | sudo bash

# 卸载（默认保留 config.yaml 与系统钥匙串）
curl -fsSL https://github.com/UnbalancedCat/ipgw-meta/releases/latest/download/install.sh | sudo bash -s -- --uninstall
```

`sudo` 必须在管道右侧，让执行安装或卸载的 `bash` 有权写入 `/usr/local/lib/ipgw-meta` 和 `/usr/local/bin`。

> 无法连接 GitHub，或在 macOS 上遇到临时目录路径错误时，见 [离线安装与路径说明](docs/operations/offline-install.md)。

### CLI 常用命令速览

```shell
ipgw-meta profile add campus --username <你的学号> --default   # 记住账号（加密存入系统凭据库）
ipgw-meta profile edit campus --rotate-credential   # 在 TTY 中轮换凭据
ipgw-meta login                     # 密码登录（-m qr 终端扫码，-m sms 短信登录，-m key 免密登录）
ipgw-meta status                    # 查看当前在线状态
ipgw-meta doctor [--probe]          # 本机脱敏诊断，可选探测网关连通性
ipgw-meta logout                    # 注销当前出口
ipgw-meta logout --all              # 注销本机各网卡
ipgw-meta logo                      # 显示彩虹终端横幅
ipgw-meta account                   # 查看套餐流量、时长与余额（支持 usage / bills / recharges）
ipgw-meta session list              # 查看全部在线设备（踢下线：ipgw-meta session kick <SID> / -a）
ipgw-meta update                    # 一键校验并安全升级 CLI
```

**v1.9 开发版**新增 `ipgw-meta keepalive run --profile campus --method key` 前台保活（需已用 env/file 托管 Gateway Key），以及 `profile export` 和 `profile import` 跨机迁移。见[服务器部署](docs/runbooks/headless-auth.md)和[配置迁移](docs/operations/config-migration.md#profile-transfer)。网关连接超时时，先用 `ipgw-meta doctor --probe` 定位阶段，再查阅[排障 FAQ](docs/runbooks/tun-troubleshooting.md)。

**v1.10 开发版**可运行 `ipgw-meta tui` 打开[终端控制台](docs/runbooks/tui.md)。在 SSH 里查看网关状态、切换账号和出口、扫码登录、管理设备或启动前台保活，按 `?` 查看快捷键，`Q` 退出。

### 三个命令行入口的区别

| 命令 | 适合谁 | 直接运行（不带参数）会做什么 |
|---|---|---|
| `ipgw-meta` | **大多数用户（推荐）**，功能最全、排版最清晰 | 只查当前在线状态，不会误登录或误断网 |
| `ipgw-legacy` | **习惯老版 `neucn/ipgw` 的用户**（保留 `info` / `kick` / `-p`） | 直接执行登录（底层同样走新版安全校验） |
| `ipgw` | **快捷入口**，可用 `ipgw mode set meta\|legacy` 自由切换指向 | 按设定默认模式运行（全新安装默认指向 `ipgw-meta`） |

---

## 版本与同类工具对比

| 对比项 | 原版 `neucn/ipgw` | `ipgw-py-manager` (Python) | **IPGW-Meta** |
|---|---|---|---|
| **客户端形态** | 仅 CLI | 仅 CLI | **桌面 GUI + NAS WebUI / Docker + CLI + Go SDK** |
| **登录方式** | 旧版密码（现网已失效） | 新版密码 | **新版密码 + 智慧东大/微信扫码 + 短信登录 + 官方 `ipgw-key`** |
| **密码与传输安全** | 明文 HTTP + Base64 存本地 | 明文 HTTP + 明文 JSON 存本地 | **全程 HTTPS + 系统凭据库加密保管 + 非回环写保护** |
| **套餐、设备与账单** | 支持 | 仅查余额和全踢，无明细账单 | **全部支持**（套餐、设备列表、单踢/全踢、明细/账单/缴费） |
| **多网卡与自动重连** | 仅基础接口指定 | 主要面向终端查看 | **多网卡扫描 + 独立多网卡/多账号自动重连 + 分级脱敏日志** |

---

## 文档导航

| 想了解什么 | 查看文档 |
|---|---|
| 桌面 GUI、无头 WebUI、Docker 部署、自更新与 API | [WebUI 与桌面端参考](docs/reference/webui.md) |
| 所有命令、短参数、退出码与多账号管理 | [CLI 完整参考](docs/reference/cli.md) |
| SSH 交互控制台（v1.10 开发版） | [TUI 操作手册](docs/runbooks/tui.md) · [换机验收](docs/operations/v1.10-tui-verification.md) |
| 脚本自动化与 `--json` 输出格式 | [JSON 输出参考](docs/reference/json-cli.md) |
| 在自己的 Go 程序里调用校园网 SDK | [Go SDK 参考](docs/reference/go-sdk.md) |
| Clash / Mihomo TUN、Fake-IP 与连接超时 | [网络排障 FAQ](docs/runbooks/tun-troubleshooting.md) |
| SSH、无人值守保活、宿舍路由器 | [无头服务器与常见网络排障](docs/runbooks/headless-auth.md) |
| v1.9 开发版的跨机 Profile 迁移 | [导出与导入](docs/operations/config-migration.md#profile-transfer) |
| 从旧版 `neucn/ipgw` 平滑迁移已保存的账号 | [配置迁移手册](docs/operations/config-migration.md) |
| 无外网离线安装与安全更新机制 | [离线安装规范](docs/operations/offline-install.md) · [自更新说明 (ADR-0030)](docs/architecture/decisions/ADR-0030-self-update-trust-and-atomic-apply.md) |
| 安全设计、协议规范与功能验证状态 | [安全边界](docs/architecture/security.md) · [认证能力矩阵](docs/compatibility/auth-capabilities.md) · [文档总目录](docs/README.md) |

---

## 技术栈

供参与开发或二次构建的开发者参考：

- **协议内核、CLI 与无头 WebUI**：Go 1.27+（纯 Go 零 CGO，内嵌静态资源）
- **桌面端外壳**：[Wails v3](https://github.com/wailsapp/wails)（Windows / macOS / Linux 原生系统托盘与 WebView）
- **前端界面**：React 19 + TypeScript + Vite + Tailwind CSS v4 + Radix UI + Lucide Icons

---

## 致谢与声明

感谢 [`neucn/ipgw`](https://github.com/neucn/ipgw) 与 [`Neboer/ipgw-py-manager`](https://github.com/Neboer/ipgw-py-manager) 等社区项目提供的早期探索与实践参考；桌面端与面板交互参考了 [Clash Verge Rev](https://github.com/clash-verge-rev/clash-verge-rev) 与 [CC Switch](https://github.com/farion1231/cc-switch) 的设计思路。

本项目为非官方工具，仅用于个人终端接入与协议学习，不代表东北大学，也不应用于绕过学校网络或账号安全策略。

---

## 开源协议

本项目基于 [MIT License](LICENSE) 开源。
