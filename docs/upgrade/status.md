# 实施状态

| 里程碑 | 状态 | 说明 |
|---|---|---|
| M0 文档与紧急安全 | complete（历史外置缓存除外） | 历史秘密已重写清理，main/tag 保护与 gitleaks 门禁生效 |
| M1 协议正确性与 SDK | complete | HTTPS-only、ticket 截获、动态 CAS/RSA/QR 接续、typed errors、最终身份校验 |
| M2 三入口、配置与自动化 | complete | `ipgw`/`ipgw-meta`/`ipgw-legacy`、JSON/退出码、profile/迁移、离线事务安装器 |
| M3 v1.0.0 稳定发布 | complete | `v1.0.0` 已发布，标准 CI（`ci.yml` + `native-install.yml`）与 `v*` tag 自动发布（`release.yml`）生效 |
| v1.1 在线会话与套餐概览 | live_verified（有线 + 无线 `NEU`） | `MIG-SESSION-001` + `MIG-USAGE-001` 现网已通过（`account` / `session list` / `session kick` / `ipgw-legacy info -i/-d`；`:8800` QR 扫码轮询待后续排查） |
| v1.2 历史明细、账单与缴费记录 | live_verified（有线 + 无线 `NEU`） | `MIG-BILL-001` 现网已通过（`account usage` / `bills` / `recharges` / `ipgw-legacy info -a`） |
| v1.3 官方 `ipgw-key` 与深澜错误脱敏提示 | live_verified（有线 + 无线 `NEU`） | `ADR-0029`（`--method key`）已在有线与无线 `NEU` 全部跑通（含 `password`/`qr`/`key`/`logout` 闭环）；深澜业务错误固定 `help_id` 脱敏提示已落地 |

完整路线图见 [1.x Roadmap](roadmap.md)，白天现网验收步骤见 [白天现网验收清单](../operations/daytime-verification-checklist.md)。

## 2026-11-30 发布流程精简

- 保留全部产品安全与协议边界（HTTPS-only、无不安全降级、最终身份校验、keyring/安全配置、离线事务安装、全历史 gitleaks 扫描）。
- 移除过重的不可变 Candidate 零重建晋升链、`labpath` 路径形式化证明、`livegate`/`auxgate`/`doccheck` 及一次性排障脚手架（历史记录保留在 Git 历史与归档分支 `archive/adr-0029-path-relevance`）。
- 切换为常规 CI（`ci.yml` + `native-install.yml`）与 `v*` tag 触发的标准发布工作流（`release.yml`）。
