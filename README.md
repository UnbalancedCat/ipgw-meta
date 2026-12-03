<p align="center">
  <img src="./assets/logo.png" width="180" alt="IPGW-Meta logo"/>
</p>

<h1 align="center">IPGW-Meta</h1>

<p align="center">东北大学非官方、跨平台校园网命令行客户端与 Go SDK</p>

<p align="center">
  <img src="https://img.shields.io/github/v/release/UnbalancedCat/ipgw-meta" alt="Release"/>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-green" alt="License: MIT"/></a>
  <img src="https://img.shields.io/badge/Go-1.25%2B-00ADD8" alt="Go 1.25+"/>
</p>

<p align="center">
  <a href="#安装">安装</a> |
  <a href="#快速开始">快速开始</a> |
  <a href="#版本与同类工具对比">对比</a> |
  <a href="#文档导航">文档导航</a> |
  <a href="https://github.com/UnbalancedCat/ipgw-meta/issues/new">反馈</a>
</p>

IPGW-Meta 是原版 [`neucn/ipgw`](https://github.com/neucn/ipgw) 的新一代重制版，适配东北大学最新统一身份认证（CAS）与校园网网关：

- **更安全**：全程 HTTPS 加密，密码由系统凭据库保管（不以明文存进配置文件），登录后精确核对当前在线学号，不会误判。
- **更全能**：支持 **账号密码 / 终端扫码（企业微信）/ 官方 `ipgw-key` 免密登录**，可查套餐流量、在线设备、远程踢下线、查账单与上网明细，支持多网卡指定出口与一键升级。
- **更省心**：同时提供新版命令 `ipgw-meta` 和老习惯兼容命令 `ipgw-legacy`，升级不破坏原有脚本。

---

## 安装

### 一键安装（推荐）

自动下载当前系统对应的安装包并校验文件完整性（支持 Windows / Linux / macOS 的 `amd64` 与 `arm64`）：

**Windows (PowerShell)：**
```powershell
irm https://github.com/UnbalancedCat/ipgw-meta/releases/latest/download/install.ps1 | iex
```

**Linux / macOS：**
```shell
curl -fsSL https://github.com/UnbalancedCat/ipgw-meta/releases/latest/download/install.sh | bash
```

> 无法连接 GitHub 需要离线安装，请参阅 [离线安装手册](docs/operations/offline-install.md)。

### 桌面客户端（GUI）与 WebUI / Docker（Beta）

桌面端 (`ipgw-gui`) 与无头 WebUI (`ipgw-web`) 使用独立版本线 `ui-v*`，与 CLI 共享配置和协议内核：

**Windows (PowerShell) 一键安装 GUI / WebUI：**
```powershell
# 默认安装桌面客户端 ipgw-gui（如需安装 WebUI 可追加 -Component web 或 -Component all）
irm https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/ui-beta/install-ui.ps1 | iex
```

**Linux / macOS 一键安装 GUI / WebUI：**
```shell
# 默认安装桌面客户端 ipgw-gui（如需安装 WebUI 可加 --component web 或 all）
curl -fsSL https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/ui-beta/install-ui.sh | bash
```

**NAS / 软路由 Docker Compose 部署 WebUI（默认端口 `19234`）：**
```shell
cp .env.example .env   # 设置强随机 IPGW_WEB_TOKEN
docker compose up -d
```

> 详细参数、反代 HTTPS 配置与 API 说明请参阅 [WebUI 与自动重连参考](docs/reference/webui.md)。

### 从源码编译（Go 1.25+）

```shell
git clone https://github.com/UnbalancedCat/ipgw-meta.git
cd ipgw-meta
go build -o ipgw ./cmd/ipgw && go build -o ipgw-meta ./cmd/ipgw-meta && go build -o ipgw-legacy ./cmd/ipgw-legacy
```

---

## 快速开始

**1. 记住账号**（只需输入一次密码，自动加密存入系统凭据管理器）：
```shell
ipgw-meta profile add campus --username <你的学号> --default
```

**2. 登录校园网**（三种方式按需选择）：
```shell
ipgw-meta login                 # 使用记住的账号密码登录（切换其他账号加 -s）
ipgw-meta login -m qr           # 终端直接显示二维码，企业微信扫码登录（SSH 也可用）
ipgw-meta login -m key          # 使用学校官方 Gateway Key 登录（适合 Linux 服务器）
```

**3. 查看状态与断开网络**：
```shell
ipgw-meta status                # 直接运行 ipgw-meta 不带参数也是查状态
ipgw-meta logout
```

**4. 查套餐、在线设备、踢下线与账单**：
```shell
ipgw-meta account               # 查看已用流量、时长与余额
ipgw-meta session list          # 查看当前在线的所有设备
ipgw-meta session kick <SID>    # 踢下线指定设备（全踢加 -a）
ipgw-meta account usage         # 查看上网明细（还可查 bills 账单 / recharges 缴费记录）
```

**5. 一键更新与切换默认模式**：
```shell
ipgw-meta update                # 自动校验并升级到最新版（只检查不更新加 --check）
ipgw mode set legacy            # 让 ipgw 命令默认按老版习惯运行（切回新版用 meta）
```

> 更多用法与参数说明，直接在终端运行 `ipgw-meta -h`、`ipgw-meta <子命令> -h` 或 `ipgw-legacy -h` 查看。

---

## 版本与同类工具对比

### 三个命令的区别

安装后会提供三个命令，按自己习惯选用即可：

| 命令 | 适合谁 | 直接运行（不带参数）会做什么 |
|---|---|---|
| `ipgw-meta` | **大多数用户（推荐）**，功能最全、排版最清晰 | 只查当前在线状态，不会误登录或误断网 |
| `ipgw-legacy` | **习惯老版 `neucn/ipgw` 的用户**（保留 `info` / `kick` / `-p`） | 直接执行登录（底层同样走新版安全校验） |
| `ipgw` | **快捷入口**，可用 `ipgw mode set meta\|legacy` 自由切换指向谁 | 按你设定的默认模式运行（全新安装默认指向 `ipgw-meta`） |

### 与常见校园网客户端对比

| 对比项 | 原版 `neucn/ipgw` | `ipgw-py-manager` (Python) | **IPGW-Meta** |
|---|---|---|---|
| **登录方式** | 旧版密码（现网已失效） | 新版密码 | **新版密码 + 终端扫码 + 官方 `ipgw-key`** |
| **密码与传输安全** | 明文 HTTP + Base64 存本地 | 明文 HTTP + 明文 JSON 存本地 | **全程 HTTPS + 系统凭据库加密保管** |
| **套餐、设备与账单** | 支持 | 仅查余额和全踢，无明细账单 | **全部支持**（套餐、设备列表、单踢/全踢、明细/账单/缴费） |
| **多网卡与脚本调用** | 仅基础接口指定 | 主要面向终端查看 | **支持指定网卡/多口扫描、JSON 输出与一键安全升级** |

---

## 文档导航

| 想了解什么 | 查看文档 |
|---|---|
| 所有命令、短参数、退出码与多账号管理 | [CLI 完整参考](docs/reference/cli.md) |
| 脚本自动化与 `--json` 输出格式 | [JSON 输出参考](docs/reference/json-cli.md) |
| 在自己的 Go 程序里调用校园网 SDK | [Go SDK 参考](docs/reference/go-sdk.md) |
| **排障指南**：开 Clash/Mihomo TUN 超时、宿舍路由器、Linux 服务器无人值守 | [无头服务器与常见网络排障](docs/runbooks/headless-auth.md) |
| 从旧版 `neucn/ipgw` 平滑迁移已保存的账号 | [配置迁移手册](docs/operations/config-migration.md) |
| 无外网离线安装与安全更新机制 | [离线安装规范](docs/operations/offline-install.md) · [自更新说明 (ADR-0030)](docs/architecture/decisions/ADR-0030-self-update-trust-and-atomic-apply.md) |
| 安全设计、协议规范与功能验证状态 | [安全边界](docs/architecture/security.md) · [认证能力矩阵](docs/compatibility/auth-capabilities.md) · [文档总目录](docs/README.md) |

---

## 致谢与声明

感谢 [`neucn/ipgw`](https://github.com/neucn/ipgw) 及社区项目提供的早期探索。本项目为非官方工具，仅用于个人终端接入与协议学习，不代表东北大学，也不应用于绕过学校网络或账号安全策略。
