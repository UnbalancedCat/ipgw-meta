# 官方 CAS 匿名协议调研：智慧东大 App 扫码与短信登录

- 调研日期：2026-12-02
- 调研方式：**纯匿名只读 HTTPS** 访问 `https://pass.neu.edu.cn/tpass/login` 公开页面及同源公开脚本（不发送任何账号、密码、手机号、验证码或会话 Cookie，不保存原始令牌）。
- 关联决策：[ADR-0032](../architecture/decisions/ADR-0032-qr-providers-temp-image-and-sms-interaction.md)

---

## 一、两套官方扫码登录对比

官方 CAS 登录页同时提供两套互相独立的扫码登录机制，二维码**不通用**：

| 维度 | 智慧东大 App 扫码（页面左侧默认） | 微信 / 企业微信扫码（底部微信图标） |
|---|---|---|
| 公开前端脚本 | `/tpass/comm/neu/js/qr-scan-login.js` | `/tpass/comm/js/login-qrcode.js` |
| 创建二维码 | `GET /tpass/qrLogin?action=create&service=<SERVICE>` | 前端生成 UUID 并构造 `/tpass/qyQrLogin?uuid=<UUID>&service=<SERVICE>` |
| 创建响应 | JSON：`{"status":"ok","token":"...","qrUrl":"..."}` | 本地直接渲染 URL |
| 轮询端点（2s） | `GET /tpass/qrLogin?action=check&t=<TOKEN>` | `GET /tpass/checkQRCodeScan?uuid=<UUID>&random=<NONCE>` |
| 轮询状态 | `ok`（含 `redirect_url`）、`scanned`（已扫待确认）、`cancel`、`expired`、`invalid` | `redirect_url`（确认）、`expired`、`pending` 等 |

### 对接要点
- 智慧东大 App 扫码返回 `status == "ok"` 后，可直接复用现有 `finishQRConfirmation`（含 `ADR-0028` 无 ticket 接续与 `PROTO-LOGIN-001` 最终身份校验）。
- 轮询返回 `status == "scanned"` 时，CLI/WebUI 可向用户实时提示「已扫码，请在智慧东大 App 上确认登录」。

---

## 二、官方短信登录流程（`/tpass/comm/neu/js/login_neu_new.js`）

1. **图形验证码**（与后续 POST 共享同一内存 CAS Cookie Jar）：
   - `GET /tpass/code?<random>` → 返回图形验证码图片字节。
2. **发送短信验证码**：
   - `POST /tpass/loginByMorE`（`method=sendMobileCode` + 手机号 + 图形验证码答案）。
3. **提交 6 位短信验证码登录**：
   - `POST /tpass/loginByMorE`（`method=login`、`mobile`、`mobileCode`、`random`、`service`）。
   - 若手机号绑定多个学工号，服务端返回 `numberlist`（含 `ID_NUMBER`、`USER_NAME`）；客户端可严格匹配 `ExpectedUsername` 后携带 `account=<ExpectedUsername>` 二次提交 `loginByMorE`。
   - 登录成功后返回 `{"redirectUrl": "..."}`，随后按 `PROTO-REDIRECT-001` 截获 ticket 并按 `PROTO-LOGIN-001` 校验最终在线与目标学号。

### 安全与合规边界
- **严禁自动识别或绕过图形验证码**：必须将图形验证码原始图片交给用户本人查看并手动输入。
- 手机号、图形验证码答案与短信验证码全部归入 `SEC-SECRET-001`，仅在内存中消费，绝不落盘或写入日志。
