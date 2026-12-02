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
| **v1.5** | `ADR-0030`<br>`MIG-UPDATE-001`<br>精简 `README.md` | 1. 安全自更新：`ipgw-meta update` / `ipgw-legacy update`（`--check` / `-y` / `--json`）<br>2. 精简快速上手版 `README.md`（安装 + 5 条核心命令 + `docs/` 文档导航） | HTTPS-only + 系统 PKI、内外层 `SHA256SUMS` 与 `bundle-manifest.json` 校验、官方安装器与裸目录双布局原子替换及失败回滚 | 已实现并通过离线验证 |

## 后续备选（未承诺排期）

- Linux / Nix 声明式分发（`flake.nix`）及包管理器渠道（Homebrew / Scoop / Winget）。
- `:8800` 自助服务 QR 扫码轮询现网定位与补齐。
- `ipgw-legacy` 生命周期：整个 1.x 保持兼容，最早于 2.0 移除。
