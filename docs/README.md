# IPGW-Meta 文档中心

`docs/` 维护 IPGW-Meta 的产品架构、协议正确性、安全边界、CLI / Go SDK / JSON 参考与操作手册。

## 导航

- [总体架构](architecture/overview.md)
- [协议正确性](architecture/protocol-correctness.md)
- [安全边界](architecture/security.md)
- [架构决策记录（ADR）](architecture/decisions/README.md)
- [认证能力矩阵](compatibility/auth-capabilities.md)
- [CLI 参考](reference/cli.md)
- [WebUI 与桌面端参考](reference/webui.md)
- [Go SDK 参考](reference/go-sdk.md)
- [JSON CLI 参考](reference/json-cli.md)
- [配置迁移手册](operations/config-migration.md)
- [离线安装规范](operations/offline-install.md)
- [发布手册](operations/release.md)
- [内部版本与公开发版目标](upgrade/internal-versions.md)
- [cli-dev 异机构建与验收（CLI / SDK、GUI、WebUI）](operations/cli-dev-testing.md)
- Windows 实机报告 · [第一阶段 `9b655645`](operations/2026-12-17-windows-acceptance.md) · [第二阶段 `56ede555`](operations/2026-12-17-windows-phase2-acceptance.md) · [本机最终验收 `f00a82ff` 与 W06 方案](operations/2026-12-17-windows-final-acceptance.md)
- [BL-022 跨权限锁复用补测与发布建议（2026-12-18）](operations/2026-12-18-windows-bl022-acceptance.md)
- [桌面客户端与 WebUI 安装、校验与升级须知](operations/ui-install.md)
- [v1.9 CLI 换机验收清单](operations/v1.9-cli-verification.md)
- [Docker Hub 部署手册](dockerhub.md)
- [校园网现网验收清单（`v1.3.0` 历史清单）](operations/daytime-verification-checklist.md)
- [无 GUI / 无人值守认证手册](runbooks/headless-auth.md)
- [Clash / Mihomo TUN 与 Fake-IP 排障](runbooks/tun-troubleshooting.md)
- [功能与兼容迁移矩阵（v1 / 1.x）](upgrade/migration-matrix.md)
- [1.x 完整 Roadmap](upgrade/roadmap.md)
- [实施状态](upgrade/status.md)
- [待办池与发版前检查](upgrade/backlog.md)
- [外部方案调研：官方 `ipgw-key` 与 `Neboer/ipgw-py-manager`](research/2026-11-30-ipgw-key-and-python-client-survey.md)
- [官方 CAS 匿名协议调研：智慧东大 App 扫码与短信登录](research/2026-12-02-neu-app-qr-and-sms-survey.md)
