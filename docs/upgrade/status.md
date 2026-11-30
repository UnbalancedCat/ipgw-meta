# 实施状态

| 里程碑 | 状态 | 说明 |
|---|---|---|
| M0 文档与紧急安全 | complete（历史外置缓存除外） | 历史秘密已重写清理，main/tag 保护与 gitleaks 门禁生效 |
| M1 协议正确性与 SDK | complete | HTTPS-only、ticket 截获、动态 CAS/RSA/QR 接续、typed errors、最终身份校验 |
| M2 三入口、配置与自动化 | complete | `ipgw`/`ipgw-meta`/`ipgw-legacy`、JSON/退出码、profile/迁移、离线事务安装器 |
| M3 v1 稳定发布 | in_progress | 已精简为标准 CI + `v*` tag 自动构建发布（`.github/workflows/release.yml`），待合入并打 `v1.0.0` |
| 1.x 后续功能迁移 | not_started | 在线设备管理/下线（`session`/`kick`）→ 套餐与当前用量（`account`/`info`）→ 账单/充值 |

## 2026-11-30 发布流程精简

- 保留全部产品安全与协议边界（HTTPS-only、无不安全降级、最终身份校验、keyring/安全配置、离线事务安装、全历史 gitleaks 扫描）。
- 移除过重的不可变 Candidate 零重建晋升链、`labpath` 路径形式化证明、`livegate`/`auxgate`/`doccheck` 及一次性排障脚手架（历史记录保留在 Git 历史与归档分支 `archive/adr-0029-path-relevance`）。
- 切换为常规 CI（`ci.yml` + `native-install.yml`）与 `v*` tag 触发的标准发布工作流（`release.yml`）。
