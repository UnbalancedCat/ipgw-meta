---
plan_id: IPGW-META-1X
revision: 2026-12-01
---

# IPGW-Meta 1.x 完整 Roadmap

本文汇总 `v1.0.0` 之后的 1.x 演进路线，结合 [功能与兼容迁移矩阵](migration-matrix.md) 及外部方案调研（[2026-11-30-ipgw-key-and-python-client-survey.md](../research/2026-11-30-ipgw-key-and-python-client-survey.md)）。

## 版本规划总览

| 版本 | 迁移项 / ADR | 核心能力 | 协议与安全边界 | 验收状态 |
|---|---|---|---|---|
| **v1.0.0** | M0–M3 | 核心 Go SDK、三入口（`ipgw` / `ipgw-meta` / `ipgw-legacy`）、HTTPS-only CAS password / QR、`profile` 与迁移、离线事务安装器 | `PROTO-LOGIN-001`、`PROTO-REDIRECT-001`、`SEC-SECRET-001` | 已发布 |
| **v1.1** | `MIG-SESSION-001`<br>`MIG-USAGE-001` | `:8800` 自助服务 `DashboardSession`；`ipgw-meta session {list, kick}`、`account [summary]`；`ipgw-legacy kick`、`info -a/-i/-d` | `PROTO-DASHBOARD-001`（HTTPS-only、`:8800` SSO `ticket` 截获、内存会话不落盘、强校验 `ExpectedUsername`） | 已合入 `main`（随 `v1.3.0` 交付）；有线 + `NEU` + `NEU-2.4G` 密码路径 `live_verified`，`:8800` QR 轮询 `live_unverified` |
| **v1.2** | `MIG-BILL-001` | `:8800` 分页只读历史：上网明细（`/log/detail`）、结算账单（`/log/check-out`）、缴费/充值记录（`/log/pay`，只读不含支付）；`ipgw-meta account {usage, bills, recharges}` 与 `ipgw-legacy info -l/-b/-r/-a` | DOM 严格校验页面 `<title>` 与列结构，数值遵循 `JSON-VALUE-001`（整型字节/秒、`Money` minor units、UTC RFC3339） | 已合入 `main`（随 `v1.3.0` 交付）；有线 + `NEU` + `NEU-2.4G` 密码路径 `live_verified` |
| **v1.3** | `ADR-0029`<br>深澜业务错误提示 | 1. 官方 **`ipgw-key`** 认证（`AuthMethodKey` / `login --method key`），面向无头服务器与无人值守场景<br>2. 深澜常见业务错误脱敏分类（`E2616` 欠费、`no_response_data_error`、设备上限 → 固定白名单 `help_id`） | 显式选择不隐式回退；Key 通过 `CredentialProvider` 托管，严禁 CLI 明文参数与 URL 泄露；严格保持 `PROTO-LOGIN-001` 与 `SEC-LOG-001`；Key 仅用于网关登录 | 已发布 `v1.3.0`；有线 + `NEU` + `NEU-2.4G` 均已完成现网复核 |
| **v1.4** | CLI 体验与排版升级 | 1. 无右框开放表格与 East Asian Width 对齐（中文列置尾防非等宽错位）+ TTY/`NO_COLOR` 语义配色<br>2. 全入口分组 `--help`/`-h` 与子命令帮助<br>3. `ipgw-meta` 常用短参数（`-V/-m/-s/-a/-y`）与 `profile default <name>`<br>4. `ipgw mode` / `ipgw mode set <meta\|legacy>` 持久化模式切换<br>5. 网络超时脱敏 TUN/VPN 排障提示与 TUN/自有路由器使用文档 | 严格保持 `--json` 契约零破坏、继续禁止 `meta` `-p` 密码参数、`ipgw` 分发器不触碰网络与凭据、不绕过系统 DNS/路由边界 | 已发布 `v1.4.0` |
| **v1.5** | `ADR-0030`<br>`MIG-UPDATE-001`<br>精简 `README.md` | 1. 安全自更新：`ipgw-meta update` / `ipgw-legacy update`（`--check` / `-y` / `--json`）<br>2. 精简快速上手版 `README.md`（安装 + 5 条核心命令 + `docs/` 文档导航） | HTTPS-only + 系统 PKI、内外层 `SHA256SUMS` 与 `bundle-manifest.json` 校验、官方安装器与裸目录双布局原子替换及失败回滚 | 已发布 `v1.5.0`–`v1.5.2` |
| **v1.6** | CLI 交互打磨与通俗 `README` | 1. `ipgw update` / `install.ps1` 实时下载进度条与速率<br>2. 慢网络操作 TTY 轻量进度行、无参智能引导、常见错误下一步提示与通俗化 `README.md` | 仅作用于人类模式 `stderr`/展示层，`--json` 零破坏 | 已发布 `v1.6.0` |
| **v1.7** | `ADR-0032`<br>智慧东大 QR + 短信登录抽象 | 1. `--qr-provider neu\|wechat`（智慧东大 App 扫码已设为 CLI 默认，支持 profile 配置）<br>2. 显式 `--qr-image` 私有临时 PNG（`0600`/ACL，退出自动删除）<br>3. SDK 级 `AuthMethodSMS` 与纯人工图形验证码回调（供 CLI 与 WebUI/GUI 复用） | 严禁自动识别/绕过图形验证码；手机号/验证码/QR payload 严禁落盘；严格遵循 `PROTO-LOGIN-001` | 已发布 `v1.7.0`；智慧东大 App 扫码与网关短信登录均已完成校园网现网实测 |

## 生态与官网演进（Website & Interactive Demo）

官方网站与交互式软件模拟器统一维护在仓库 `site/` 子目录，通过 GitHub Actions 部署至 GitHub Pages 并绑定自定义子域名 **`https://ipgw.unbalancedcat.cn`**。详细架构、域名部署与 Codex CLI 协作规范见 [官方网站架构与 Codex 协作手册](../operations/website.md)。

| 里程碑 | 核心目标 | 交付物与技术选型 | 状态 |
|---|---|---|---|
| **W0：规划与治理** | 锁定同仓 `site/` 方案、域名托管、技术栈与 Codex CLI 审核协作协议 | 更新 `AGENTS.md`、`docs/README.md`、`roadmap.md`，新增 `docs/operations/website.md` | 已完成 |
| **W1：工程脚手架与 CI** | 初始化静态官网工程与自动化部署流水线 | `site/`（Astro + Starlight + React 19 + Tailwind v4）、`site/public/CNAME`、`.github/workflows/deploy-site.yml` | 已完成 |
| **W2：交互式软件模拟器** | 网页内嵌可点击体验的客户端模拟器（全脱敏状态机） | 桌面 GUI 主界面（7 视图）+ 系统托盘快控联动 + CLI 终端交互切换 | 已完成 |
| **W3：宣传首页与下载中心** | 贴合原生客户端美学的现代开发者工具首页 | Hero + 交互模拟器核心展区 + 四端 Bento + 安全协议亮点 + 一键安装复制 + 首页 FAQ | 已完成 |
| **W4：中文文档、FAQ 与更新日志** | 面向终端用户精炼文档体系并聚合双版本线更新日志 | `site/src/content/docs/`（快速上手 / 指南 / FAQ / `v1.x` & `ui-v*` 更新日志）+ Pagefind 站内搜索 | 已完成 |
| **W5：全面验收与上线** | 视觉、交互、响应式、安全与部署端到端验收 | 浏览器实测、SEO/OG、`actionlint`/`astro build` 全绿（待合入 `main` 与配置 DNS `CNAME` 切流上线） | 已完成 |

## 后续备选（未承诺排期）

- Linux / Nix 声明式分发（`flake.nix`）及包管理器渠道（Homebrew / Scoop / Winget）。
- `:8800` 自助服务 QR 扫码轮询现网定位与补齐。
- `ipgw-legacy` 生命周期：整个 1.x 保持兼容，最早于 2.0 移除。
