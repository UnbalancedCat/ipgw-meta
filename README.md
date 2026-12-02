<p align="center">
  <img src="./assets/logo.png" width="180" alt="IPGW-Meta logo"/>
</p>

<h1 align="center">IPGW-Meta</h1>

<p align="center">东北大学非官方、跨平台校园网关 Go SDK 与命令行客户端</p>

<p align="center">
  <img src="https://img.shields.io/github/v/release/UnbalancedCat/ipgw-meta" alt="Release"/>
  <img src="https://img.shields.io/github/license/UnbalancedCat/ipgw-meta" alt="License"/>
  <img src="https://img.shields.io/badge/Go-1.25%2B-00ADD8" alt="Go 1.25+"/>
</p>

<p align="center">
  <a href="#安装">安装</a> |
  <a href="#快速开始">快速开始</a> |
  <a href="#文档导航">文档导航</a> |
  <a href="https://github.com/UnbalancedCat/ipgw-meta/issues/new">反馈</a>
</p>

IPGW-Meta 是对 [`neucn/ipgw`](https://github.com/neucn/ipgw) 的安全重构升级：全程 HTTPS-only 与 ticket 截获、强身份校验、系统凭据库托管（禁止明文落盘），支持密码 / 终端扫码 / 官方 `ipgw-key`、`:8800` 设备与账务查询、多网卡绑定，并提供现代入口 `ipgw-meta`、1.x 兼容入口 `ipgw-legacy` 与分发器 `ipgw`。

---

## 安装

### 方式一：下载预编译发布包（推荐）

前往 [GitHub Releases](https://github.com/UnbalancedCat/ipgw-meta/releases/latest) 下载对应平台归档（支持 Windows / Linux / macOS 的 `amd64` 与 `arm64`）与 `SHA256SUMS`，按平台执行离线校验原子安装：

**Windows (PowerShell)：**
```powershell
.\install.ps1 -BundlePath C:\abs\path\ipgw-meta-windows-amd64.zip -BundleSha256 <SHA256>
```

**Linux / macOS：**
```shell
./install.sh --bundle /abs/path/ipgw-meta-linux-amd64.tar.gz --bundle-sha256 <SHA256>
```

> 也可直接解压归档，将 `ipgw`、`ipgw-meta`、`ipgw-legacy` 放入同一 `PATH` 目录即可使用。

### 方式二：从源码编译（Go 1.25+）

```shell
git clone https://github.com/UnbalancedCat/ipgw-meta.git
cd ipgw-meta
go build -o ipgw ./cmd/ipgw && go build -o ipgw-meta ./cmd/ipgw-meta && go build -o ipgw-legacy ./cmd/ipgw-legacy
```

---

## 快速开始

**1. 首次记住账号**（桌面默认写入系统凭据库，密码永不落盘）：
```shell
ipgw-meta profile add campus --username <你的学号> --default
```

**2. 登录校园网**（支持密码、终端二维码扫码、官方 `ipgw-key` 无头登录）：
```shell
ipgw-meta login                 # 默认密码登录（异账号切换加 -s）
ipgw-meta login -m qr           # 终端扫码登录（无 GUI / SSH TTY 可用）
ipgw-meta login -m key          # 官方 Gateway Key 无头登录
```

**3. 查看状态与注销**：
```shell
ipgw-meta status                # 无参数执行 ipgw-meta 同样只读查状态
ipgw-meta logout
```

**4. 查看套餐、在线设备与历史账单（`:8800` 自助服务）**：
```shell
ipgw-meta account               # 套餐、流量与余额概览
ipgw-meta session list          # 查看全部在线设备 SID
ipgw-meta session kick <SID>    # 精确下线指定设备（批量全踢加 -a）
ipgw-meta account usage         # 分页查看上网明细（另有 bills / recharges）
```

**5. 检查更新与切换默认模式**：
```shell
ipgw-meta update                # HTTPS + SHA-256 校验并原子更新（仅检查加 --check）
ipgw mode set legacy            # 将 ipgw 默认切换为兼容旧习惯的 legacy 模式（或切回 meta）
```

> 更多子命令与参数请直接运行 `ipgw-meta -h`、`ipgw-meta <command> -h` 或 `ipgw-legacy -h` 查看。

---

## 文档导航

| 主题 | 文档 |
|---|---|
| 完整 CLI 命令、短参数、退出码与 Profile 管理 | [CLI 参考](docs/reference/cli.md) |
| 自动化 JSON 输出契约（`--json`） | [JSON CLI 参考](docs/reference/json-cli.md) |
| Go SDK 嵌入与调用参考 | [Go SDK 参考](docs/reference/go-sdk.md) |
| 无头服务器、Clash/Mihomo TUN 代理超时与宿舍路由器排障 | [无 GUI 与常见网络排障手册](docs/runbooks/headless-auth.md) |
| 从旧版 `neucn/ipgw` 迁移配置 | [配置迁移手册](docs/operations/config-migration.md) |
| 离线事务安装、回滚与发布流程 | [离线安装规范](docs/operations/offline-install.md) · [发布手册](docs/operations/release.md) |
| 安全边界、协议规范、ADR 与认证能力矩阵 | [安全边界](docs/architecture/security.md) · [能力矩阵](docs/compatibility/auth-capabilities.md) · [文档中心](docs/README.md) |

---

## 致谢与声明

感谢 [`neucn/ipgw`](https://github.com/neucn/ipgw) 及社区实现提供的早期探索。本项目为非官方客户端，仅用于个人终端接入与协议研究；不代表东北大学，也不应被用于绕过学校网络或账号安全策略。
