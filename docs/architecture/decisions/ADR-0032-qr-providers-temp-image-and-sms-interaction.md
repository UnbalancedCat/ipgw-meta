---
plan_id: IPGW-META-1X
revision: 2026-12-02
---

# ADR-0032：智慧东大 App 扫码、显式临时 QR 图片与人工短信登录抽象

- 状态：`accepted`（协议状态：智慧东大 QR 与短信登录在完成实网受控验证前标记为 `observed_anonymous` / `synthetic_covered + live_unverified`）
- 调研依据：[官方 CAS 匿名协议调研](../../research/2026-12-02-neu-app-qr-and-sms-survey.md)
- 关联规范：[安全边界](../security.md)、[认证能力矩阵](../../compatibility/auth-capabilities.md)、[无头认证手册](../../runbooks/headless-auth.md)

## 背景

1. 东北大学统一身份认证（CAS）页面已默认提供**智慧东大 App 扫码**（`/tpass/qrLogin`），同时保留底部**微信扫码**（`/tpass/qyQrLogin`），两套二维码不通用；学生群体普遍已登录智慧东大 App，无需额外绑定微信。
2. 在窄终端、非等宽字体或远端 SSH 环境下，终端字符二维码偶尔难以识别，用户需要安全地将一次性二维码临时保存为 PNG 图片扫码。
3. 官方 CAS 已开放**短信登录**（手机号 + 图形验证码 + 6 位短信码），需为 CLI 与即将落地的 WebUI / Desktop GUI 提供统一的 SDK 人工交互抽象。

## 决策

1. **双 QR 提供商（`QRProvider`）与默认策略**：
   - SDK 与 CLI 支持 `--qr-provider neu|wechat`（同时支持在 `config.yaml` 的 profile 中配置 `qr_provider`）。
   - 在智慧东大 App 扫码完成真实校园网受控验证并满足 `PROTO-LOGIN-001` 后，`--method qr` 默认提供商切换为 `neu`（智慧东大 App）；`wechat` 永久保留为显式可选项。
2. **显式临时二维码 PNG（`--qr-image`）**：
   - 默认行为保持仅在安全 TTY 终端渲染（不落盘）。
   - 仅当用户显式传入 `--qr-image` 时，CLI 在系统临时目录的私有子目录（Unix `0700`/`0600`、Windows 当前用户 ACL）生成一次性 PNG 文件，仅向 `stderr` 输出文件路径。
   - 必须在登录成功、过期、失败或 `Ctrl-C` / `context.Canceled` 时**立即自动删除**该临时文件，且不得将 QR payload 写入日志或 JSON。
3. **纯人工交互式短信登录（`AuthMethodSMS`）**：
   - 在公开 SDK 定义 `SMSInteractionHandler` 回调，将图形验证码原始图片字节透传给调用方（WebUI/GUI 前端直接渲染，CLI 写入用完即删的私有临时图片），由**用户本人辨认并输入图形验证码与短信验证码**。
   - **严禁**任何形式的自动 OCR 识别或验证码绕过；手机号、图形验证码答案与短信验证码均属 `SEC-SECRET-001`，仅在内存中消费，绝不落盘。
   - 非 TTY 或未提供交互回调时 fail-closed 返回 `interaction_required`（退出码 `7`）。
