# 当前状态交接

- **当前主线**：`main` 已合入 `v1.1`–`v1.3`（在线会话/套餐、分页历史、官方 `ipgw-key` 认证与深澜业务错误脱敏提示）。
- **已完成（2026-12-02）**：
  - `docs/` 与能力矩阵全部口径对齐，清理全部失效历史相对链接（`0 broken`）。
  - 走查 `:8800` 自助服务 QR 轮询并补充 `dashboard_test.go` 定向回归测试（确认不影响网关 QR 与身份校验）。
  - 维护者在 `windows/amd64` 校园网完成有线、`NEU`、`NEU-2.4G` 三网全量复核（`password` / 网关 `qr` / `key` / `logout` / `:8800` 密码主路径），脱敏复核摘要已记入 `docs/upgrade/status.md`。
- **已知保留限制**：
  - `:8800` 自助服务 QR 轮询：`synthetic_covered + live_unverified`（后续现网观测后定位，不阻塞 `v1.3.0`）。
  - `NEU-Mobile`：暂缓；短信/设备验证：`detected_only`；异账号切换：`live_unverified`。
- **下一步**：
  1. 合入 `v1.3.0` 文档与测试收口 PR 至 `main`，确认 CI 与 `native-install` 全绿。
  2. 在 `main` 上推送签名 `v1.3.0` tag，触发 `.github/workflows/release.yml` 自动打包发布。
