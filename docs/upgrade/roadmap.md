---
plan_id: IPGW-META-1X
revision: 2026-12-12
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
| **v1.7** | `ADR-0032`<br>智慧东大 QR + 短信登录抽象 | 1. `--qr-provider neu\|wechat`（智慧东大 App 扫码已设为 CLI 默认，支持 profile 配置）<br>2. 显式 `--qr-image` 私有临时 PNG（`0600`/ACL，退出自动删除）<br>3. SDK 级 `AuthMethodSMS` 与纯人工图形验证码回调（供 CLI 与 WebUI/GUI 复用） | 严禁自动识别/绕过图形验证码；手机号/验证码/QR payload 严禁落盘；严格遵循 `PROTO-LOGIN-001` | 已发布 `v1.7.0` / `v1.7.1`；智慧东大 App 扫码与网关短信登录均已完成校园网现网实测 |
| **v1.8** | CLI 能力补齐与核心层同步 | 1. CLI 新命令：`profile edit`（原地修改、显式清空与安全轮换）、`doctor [--probe]`（默认离线脱敏诊断）、`logout --all`（本机全网卡去重注销）、`logo`（三套彩虹字符画风格）<br>2. CLI 随机彩色字符画 Banner（仅 TTY 人类模式顶层 `help` / `doctor` / `update`，窄终端自适应降级）与 CLI 小修（`network scan` 单网卡超时隔离、`account summary` 短信预检、可取消终端输入）<br>3. SDK / `internal/app` / `internal/config` 底层加固：出口三态（`BindInherit` / `BindDefaultRoute` / `BindExplicitIP`）、换号三态、同进程按出口互斥锁、换号前依赖预检与凭据原子提交下沉<br>4. GUI 后端同步接入三态出口/换号、保活在途取消与持久化错误可见、Profile 原子提交，以及 Linux 桌面端 `BL-016` 托盘快控移入高级设置 | 严格保持 `--json` 单 envelope 零污染与脱敏白名单；`logout --all` 非交互/JSON 强制 `--yes`；`doctor` 默认零网络请求且不读明文凭据；`ipgw-legacy` 保持兼容 | 已发布 `v1.8.0` / `ui-v0.1.13-beta` |
| **v1.9** | 无状态前台保活、配置迁移与排障诊断增强（[ADR-0033](../architecture/decisions/ADR-0033-foreground-keepalive.md)） | 1. 面向 Linux 服务器 / SSH 无桌面场景的**无状态前台 `ipgw-meta keepalive run`**（单 Profile、单出口、可取消与指数退避、禁止自动换号，显式选择密码或 Gateway Key，仅支持 env/file），不读写 `ipgw-web` 状态文件；后台常驻交由 `systemd --user` / `tmux`（附只读 `systemd` unit 生成辅助，不做跨平台自 daemonize）<br>2. 无秘密 `profile export` / `profile import`（先预览冲突与凭据重绑，`--yes` 原子提交，不覆盖已有项）<br>3. 排障与网络诊断增强（`#75` / `#76`）：独立 Clash / Mihomo TUN 与 Fake-IP 中文排障 FAQ，CLI 超时先引导 `doctor --probe` 与 FAQ；增强 `doctor --probe` 通过 `httptrace` 区分 DNS、TCP、TLS、HTTP 与网关响应解析异常，疑似 Fake-IP 仅失败时提示（后续可选扩展网关 / CAS / `:8800` 深度只读检查） | 前台保活严禁静默换号（强制 `SwitchForceRefuse`）；不与 `ipgw-gui` / `ipgw-web` 争抢状态文件或制造双保活冲突；导出文件绝不包含任何明文密码/Key；`doctor` 保持默认零请求且 `--probe` 复用单次匿名只读请求，输出仅含脱敏分类，遵循系统路由绝不绕过 TUN 或修改代理配置 | 开发版，`synthetic_covered + live_unverified` |
| **v1.10** | Linux / SSH [交互式终端控制台](../runbooks/tui.md)（[ADR-0034](../architecture/decisions/ADR-0034-terminal-console.md)） | `ipgw-meta tui` 提供网关概览与查询耗时图、账号和出口选择、密码 / Key / 扫码登录、`:8800` 设备管理、多网卡扫描、诊断及单任务前台保活 | 仅限人类 TTY，独立子包，保持单次 CLI 与 JSON 兼容。确认注销、换号或设备下线后重新核对目标。临时账号、扫码与图表历史不落盘 | 开发版，[换机验收](../operations/v1.10-tui-verification.md) `live_unverified` |

## UI 版本线（`ui-v*`）近期规划

| 规划阶段 | 关联 Issue | 核心能力 | 安全与数据边界 | 状态 |
|---|---|---|---|---|
| **下个 `ui-v*`（首期）** | `#78` | 桌面端与 WebUI「套餐与账单」新增历史结算流量趋势图：复用已查询结算账单及分页缓存，按结算时间排序并保留同月多条结算记录与明细表；明确标注数据来源、当前覆盖范围与刷新时间，缺失数据不填零；切换账号隔离曲线与在途请求；支持桌面端/移动端读数及浅色/深色主题 | 纯前端复用已有只读结算查询结果，首期不新增本地历史落盘或后台认证 | 规划中 |
| **后续评估** | `#78` / `#76` | 1. 评估近 7 天 / 近 30 天流量趋势（先核实 `:8800` 上网明细分页、跨日长连接与未结算会话统计口径；若引入可选本地历史，按账号隔离且不进入配置备份或诊断包）<br>2. 桌面端与 WebUI「网络网卡」页手动触发多目标只读网络深度诊断（标明探测来自客户端或 WebUI 服务所在环境） | 不主动绕过系统路由/TUN，不提交凭据，严格脱敏展示 | 评估中 |

## 后续备选（未承诺排期）

- 套餐流量快照与离线比较（`#77`）：`ipgw-meta account snapshot` / `account compare`，仅在 `:8800` 总览查询成功时写入版本化受限权限 JSON（含账号校验标识、观测时间、数据源、显式计费周期及来源、流量值、单位与显示精度），支持无网离线比较与明确错误提示；待确认原始显示精度透出与账号标识脱敏策略后排期。
- Linux / Nix 声明式分发（`flake.nix`）及包管理器渠道（Homebrew / Scoop / Winget）。
- `:8800` 自助服务 QR 扫码轮询现网定位与补齐。
- `ipgw-legacy` 生命周期：整个 1.x 保持兼容，最早于 2.0 移除。
