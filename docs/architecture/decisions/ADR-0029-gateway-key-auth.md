---
plan_id: IPGW-META-1X
revision: 2026-12-01
---

# ADR-0029：官方 `ipgw-key` 网关密钥认证（`AuthMethodKey`）

- 状态：`accepted`（能力状态：`synthetic_covered + live_unverified`，待校园网受控实测后晋升）
- 背景参考：[外部方案调研：官方 `ipgw-key` 与 `Neboer/ipgw-py-manager`](../../research/2026-11-30-ipgw-key-and-python-client-survey.md)

## 背景

东北大学信息化部门针对无图形界面的 Linux / Windows 服务器提供了官方 Key 认证接口（`https://ipgw.neu.edu.cn/ipgw-key` → `GET https://ipgw.neu.edu.cn/ipgw-key/ippass?key=<KEY>`）。相比 CAS 用户名密码登录：

1. 无头服务器只需托管作用域仅限校园网放行的 Gateway Key，无需保存校园统一身份认证（CAS）主密码；
2. 完全绕开 CAS 前端脚本变动、RSA 表单、设备指纹验证与短信验证码挑战；
3. 官方示例脚本存在 `curl -k`、以公网连通性冒充登录成功、脚本硬编码明文 Key 等安全缺陷，不适合直接用于自动化运维。

## 决策

1. **显式认证方式**：在公开 SDK 新增 `AuthMethodKey`（CLI：`ipgw-meta login --method key [--switch]`），与 `password`、`terminal_qr` 并列；严禁不同认证方式之间隐式回退。
2. **凭据托管与秘密边界**：
   - 将 Gateway Key 纳入 `SEC-SECRET-001` 秘密定义；
   - 通过既有 `CredentialProvider`（`env`、`0600`/ACL `file`、`keyring`、`prompt`）按 `CredentialPurposeGatewayKey` 读取；
   - 禁止在 YAML 中保存明文 Key，禁止新增 `--key` 明文命令行参数；
   - 请求失败时继续通过 `wrapError` 丢弃底层 `url.Error`，确保含 `?key=<KEY>` 的 URL 绝不进入错误消息、日志、JSON 或 Observer。
3. **完整保持 `PROTO-LOGIN-001` 与 HTTPS-only**：
   - `ExpectedUsername` 必填；登录前先查 HTTPS `Status`，同账号已在线返回 `already_online` 且不读取、不发送 Key；异账号在线默认返回 `session_conflict`，仅显式 `--switch` 先注销并复核离线。
   - 仅向固定 HTTPS 端点 `https://ipgw.neu.edu.cn/ipgw-key/ippass` 发 GET，启用系统 PKI 校验、支持 `--bind-ip`、默认拒绝重定向、限制响应体大小。
   - 通过独立可插拔解析层 `internal/srun/key.go` 校验明确业务成功，随后调用 `verifyStatus` 复核最终 `SessionOnline` 且 `Username == ExpectedUsername`。
4. **能力范围边界**：`AuthMethodKey` 仅用于网关登录（`Login`），不建立 CAS 会话，不可用于访问 `:8800` 自助服务（`OpenDashboard` / `session` / `account`）。

## 验收与校准

在获得校园网受控实测的脱敏响应形态前，能力矩阵标记为 `synthetic_covered + live_unverified`；白天实测如观察到具体 JSON/文本格式差异，仅需校准 `internal/srun/key.go` 薄解析层而不破坏公开 SDK/CLI 契约。
