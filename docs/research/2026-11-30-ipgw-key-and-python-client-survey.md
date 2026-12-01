# 外部方案调研：官方 `ipgw-key` 与 `Neboer/ipgw-py-manager`

- 调研日期：2026-11-30
- 文档性质：**信息性调研参考**（非规范性契约；不修改当前 v1 协议、安全边界或发布门禁，后续主线若采纳需另行立项 ADR 并同步更新对应规范与测试）
- 关联规范：[总体架构](../architecture/overview.md)、[协议正确性](../architecture/protocol-correctness.md)、[安全边界](../architecture/security.md)、[认证能力矩阵](../compatibility/auth-capabilities.md)、[无 GUI / 无人值守认证手册](../runbooks/headless-auth.md)

---

## 一、东北大学官方 `ipgw-key` 机制调研

### 1.1 来源与定位

东北大学信息化部门针对**无图形界面的 Linux / Windows 服务器**提供了官方 Key 方式登录校园网网关：

- 入口页面：`https://ipgw.neu.edu.cn/ipgw-key`
- 说明入口：`https://xwb.neu.edu.cn/10119/listm.htm`

用户先在浏览器通过统一身份认证访问 `https://ipgw.neu.edu.cn/ipgw-key` 获取与本人账号绑定的不透明密钥 `<KEY>`，随后在无头服务器上只需通过单次 HTTPS GET 即可激活当前客户端 IP 的网关会话：

```text
GET https://ipgw.neu.edu.cn/ipgw-key/ippass?key=<KEY>
```

该机制由服务端根据 `<KEY>` 查出绑定账号并直接为请求来源 IP 放行，完全绕开了 CAS 登录页 HTML/JS 解析、RSA-512 表单加密、`ac_id` 发现、ticket 跳转以及 CAS 短信验证码 / 设备验证 / 扫码挑战。

### 1.2 官方客户端示例与缺陷分析

官方页面分别给出了 Linux 脚本导出（`network_login.sh`）和 Windows PowerShell 单行命令：

- **Windows**：直接执行 `Invoke-WebRequest -Uri "https://ipgw.neu.edu.cn/ipgw-key/ippass?key=<KEY>"`。
- **Linux**：先用 `curl -m 10 -LI https://mrtg.synet.edu.cn -k -o /dev/null -w '%{http_code}\n' -s` 判断返回码是否为 `200`，若为 `200` 则打印 `the ip is already online` 并退出；否则执行 `curl "https://ipgw.neu.edu.cn/ipgw-key/ippass?key=<KEY>"`。

对照 `IPGW-Meta` 约束，官方示例存在以下明显短板，**不可照搬其客户端做法**：

| 维度 | 官方脚本/命令做法 | 违反的 `IPGW-Meta` 约束与风险 |
|---|---|---|
| 传输安全 | Linux 探测步骤使用 `curl -k` 关闭 TLS 验证 | 违反 `PROTO-TRANSPORT-001` / `SEC-TRANSPORT-001` |
| 在线判据 | 以访问 `mrtg.synet.edu.cn` 返回 200 作为已在线 | 违反 `PROTO-LOGIN-001`；无法证明目标账号在线，异账号在线或中间页都会误判 |
| 凭据保护 | Linux 脚本硬编码明文 `<KEY>` 且通过 `curl` 命令行参数传递；Windows 命令直接进入 `PSReadLine` 历史 | 违反 `SEC-SECRET-001`；同机 `ps`、宽松文件权限、终端历史与日志均可能泄露 `<KEY>` |
| 闭环与运维 | 不查 `rad_user_info`、不校验业务返回、无异账号冲突保护、不支持 `--bind-ip`、无稳定退出码与 JSON；且导出脚本首行存在空行导致 shebang 失效 | 无法满足服务器/多网卡/systemd 无人值守自动化需求 |

### 1.3 纳入 `IPGW-Meta` 主线的价值与设计建议

**结论：高优先级推荐作为 1.x / 后续独立认证方式（如 `AuthMethodGatewayKey` / `--method key`）纳入主线，对接其官方 HTTPS 接口并用 `IPGW-Meta` 的安全与状态闭环包裹。**

1. **核心价值**
   - **权限最小化**：无头服务器只需托管网关专用 Key，不必保存校园统一身份认证（CAS）主密码，大幅缩小凭据泄露影响面。
   - **规避 CAS 前端变更与设备验证挑战**：不依赖 CAS 表单、JS 公钥或 `ac_id`，也不受 CAS 设备指纹/短信验证码影响，极适合 `systemd` / `cron` / 实验室服务器。
   - **能力互补**：`ipgw-key` 只负责网关放行（`Login`），不建立 CAS 会话，无法替代 `password` / `terminal_qr` 访问 `ipgw.neu.edu.cn:8800` 自助服务（会话管理、用量与账单）。

2. **建议的协议与安全边界（立项 ADR 时细化）**
   - **显式选择，禁止隐式回退**：新增 `AuthMethodKey`（CLI：`login --method key`），不与 `password` / `qr` 自动回退。
   - **凭据托管与脱敏**：通过现有 `CredentialProvider`（`env`、`0600`/ACL `file`、`keyring`、`prompt`）读取，严禁写入 YAML、严禁提供 `--key` 明文 CLI 参数；将 Gateway Key 纳入 `SEC-SECRET-001` 与 canary 泄漏测试，继续依赖 `errors.go` 中 `wrapError` 剥离底层 `url.Error`，防止含 `?key=` 的 URL 泄露到错误、日志、JSON 或 Observer。
   - **完整保持 `PROTO-LOGIN-001`**：仍要求 `ExpectedUsername`。登录前先查 HTTPS `Status`（同账号已在线则直接返回 `already_online` 且不读取/不发送 Key；异账号在线默认返回 `session_conflict`，仅 `--switch` 先注销并复核离线）；仅向固定 HTTPS 端点发起请求（系统 PKI、绑定 `--bind-ip`、响应体上限、默认拒绝重定向）；解析网关明确业务成功后，再查 `Status` 复核 `SessionOnline` 且 `Username == ExpectedUsername`。

3. **编码前待受控实测确认的协议细节**（遵循 `AUTH-STATUS-001`，不得将真实 Key 或原始响应写入仓库）
   - `GET /ipgw-key/ippass?key=<KEY>` 在「新登录成功」「同账号已在线」「异账号已在线」「Key 无效/过期/吊销」「欠费/超设备数」下的 HTTP 状态码、Content-Type、响应体结构以及是否存在 3xx 重定向；
   - 当前 IP 已有他人在线时，服务端是拒绝还是直接覆盖会话；
   - 适用网络范围（校内有线 / 服务器网段 / `NEU` / `NEU-2.4G` Wi-Fi）；
   - Key 的生命周期、是否绑定 IP、以及重新生成后旧 Key 是否立即失效。

---

## 二、开源 Python 客户端调研：`Neboer/ipgw-py-manager`

### 2.1 项目概览

- **仓库**：`https://github.com/Neboer/ipgw-py-manager`（PyPI 包名：`NEU-ipgw-manager`，MIT License）
- **版本与活跃度**：截至调研时最新为 `v3.4`（2026-11-13），2025–2026 年持续维护：
  - `v3.2`（2025-01）：通过 `platformdirs` 将 `ipgw.json` 迁至操作系统标准配置目录；
  - PR #7（2025-03）：新增 `--bypass-system-proxy`（`sess.trust_env = False`）；
  - PR #11（2025-11）：增加 Nix 打包（`flake.nix` / `default.nix`）；
  - `v3.3`（2026-03，PR #13）：适配东北大学新版 CAS RSA 登录（`sso_rsa.py`），增加默认 3 秒超时 `TimeoutSession` 与 PyPI OIDC 发布；
  - PR #19（2026-05）：GitHub Actions 构建多平台独立二进制（Linux/Windows/macOS）；
  - `v3.4`（2026-11，PR #21）：适配 CAS 脚本改名（同时匹配 `login_neu.js` 与 `login_neu_new.js`）。
- **代码结构**：纯 CLI 工具（`argparse`，无 TUI/GUI），分为 `ipgw/cli/`（命令行与 `tabulate` 表格输出）与 `ipgw/core/`（可复用的会话、配置与 `api/{SSO,sso_rsa,portal}.py`）。

### 2.2 核心实现拆解

1. **CAS / SSO 登录流程（`ipgw/core/api/SSO.py`、`sso_rsa.py`、`portal.py`）**
   - 不支持 `ipgw-key`，也不支持 QR 登录。
   - 请求 `https://pass.neu.edu.cn/tpass/login?service=http%3A%2F%2Fipgw.neu.edu.cn%2Fsrun_portal_sso%3Fac_id%3D1`，解析 `<form id="loginForm">` 中的 `lt`、`execution`、`action`。
   - 扫描 `<script src=...>`，按白名单文件名 `login_neu.js` / `login_neu_new.js` 拉取脚本，并用正则提取 `publicKeyStr = "..."`。
   - 通过纯 Python DER/ASN.1 解析公钥并用 PKCS#1 v1.5 加密 `(username + password)`（UTF-8）后 Base64 编码，POST 提交 `rsa`、`ul`、`pl`、`lt`、`execution`、`_eventId="submit"`（`allow_redirects=True`）。
   - 根据最终页面 `<title>` 分类：
     - `"IP控制网关"`：从 URL query 提取 `ticket`；
     - `"智慧东大--统一身份认证"`：判定为用户名或密码错误；
     - `"智慧东大"`（未绑定邮箱提示页）：记录告警后再次访问 `/tpass/login?service=...` 跳过并获取 `ticket`。
   - 拿到 `ticket` 后调用 `GET http://ipgw.neu.edu.cn/v1/srun_portal_sso?ac_id={ac_id}&ticket={ticket}` 完成激活。

2. **状态查询、错误解析与注销（`ipgw/core/api/portal.py`、`ipgw/core/ipgw.py`）**
   - 状态查询：`GET http://ipgw.neu.edu.cn/cgi-bin/rad_user_info?callback=jQuery...&_=...`，用首尾大括号剥离 JSONP 包装，识别 `error == 'ok'` 与 `'not_online_error'`；登录后若 `billing_name` 为空，最多重试 5 次（间隔 1 秒）。
   - 网关登录 JSON 响应识别：`code == 0 && message == 'success'` 为成功；显式识别 `E2616: Arrearage users.`（欠费）与 `no_response_data_error`（缴费后未重连网络）。`docs/errors.md` 收录了 `E2401`–`E6515` 等常见深澜错误码说明。
   - 单设备注销：`GET http://ipgw.neu.edu.cn/cgi-bin/srun_portal?callback=...&action=logout&username=...&ip=...&ac_id=...&_=...`。
   - 全设备下线（`ipgw logout --all`）：调用 `POST http://ipgw.neu.edu.cn/v1/batch-online-drop`。

3. **配置与安全现状（`ipgw/core/config.py`）**
   - 在 OS 配置目录保存 `ipgw.json`，账号密码以**明文**存储；CLI 仍保留 `-p`/`--password`（README 提示有历史记录风险）。
   - Cookie 仅保存在内存 `requests.Session` 中，不落盘。

4. **社区 Issue / PR 暴露的现网痛点**
   - **CAS 设备指纹 / 绑定设备验证**（Issue #10，2025-05 起持续存在）：部分未信任设备在网页版 CAS 认证时触发设备绑定流程导致失败；PR #18 曾尝试接入逆向移动端 SSO 接口绕过，最终未合并关闭。这也从侧面印证了接入官方 `ipgw-key` 对无头服务器的必要性。
   - **CAS 前端频繁微调**（Issue #12、#20、#23）：2026 年内先后发生 RSA 加密改版与脚本文件改名（`login_neu.js` → `login_neu_new.js`）。

---

## 三、与 `IPGW-Meta` 的对比及主线可借鉴项

### 3.1 `IPGW-Meta` 已有显著优势（应继续坚持）

- **更强的传输与凭据安全**：`IPGW-Meta` 全程 HTTPS-only、ticket 截获避免明文 HTTP 发出（`PROTO-REDIRECT-001`）、默认 `Proxy: nil` 天然绕过系统代理（`internal/transport/transport.go`）、禁止明文密码落盘（`keyring`/`env`/`0600` 文件/`prompt`）。
- **更稳健的动态公钥发现**：`ADR-0021` 基于有限局部登录使用关系做静态取键，不依赖 `login_neu.js` / `login_neu_new.js` 这类硬编码文件名，对 CAS 脚本改名具备天然韧性。
- **更严谨的成功与挑战语义**：`PROTO-LOGIN-001` 强制最终在线与用户名精确匹配，`AUTH-CHALLENGE-001` 避免将验证码/设备验证误判为密码错误。

### 3.2 值得主线参考的要点

| 主题 | 来源观察 | 对 `IPGW-Meta` 主线的参考建议 |
|---|---|---|
| 官方 `ipgw-key` 认证方式 | 东北大学官方 `/ipgw-key/ippass` + `ipgw-py-manager` Issue #10 设备指纹痛点 | **高优先级（1.x）**：作为独立 `AuthMethodKey` 纳入，专门解决无头服务器与无人值守场景，彻底规避主密码落盘与 CAS 交互挑战 |
| 深澜业务错误细分与用户提示 | `ipgw-py-manager` 对 `E2616`（欠费）、`no_response_data_error`（缴费后需重连）及 `docs/errors.md` 的梳理 | **中优先级（1.x）**：在不违反 `SEC-LOG-001`（不透传原始上游文本）前提下，评估为常见网关业务失败增加固定脱敏原因码或排障帮助 ID |
| 登录后计费摘要延迟同步 | `ipgw-py-manager` 在 `billing_name` 为空时最多 5 次 × 1s 重试 `rad_user_info` | **低优先级观察项**：`IPGW-Meta` 当前 `verifyDelay` 为 500ms；若实网观测到登录后状态/摘要延迟，可按需微调有界重试窗口 |
| CAS 未绑定邮箱过渡页 | `ipgw-py-manager` 识别 `<title>智慧东大</title>` 后重访 `/tpass/login` 跳过 | **保持 fail-closed**：未获实网匿名/受控证据前不做自动跳过，可优先将其归类到 `ChallengeAccountSetup`（`interaction_required`） |
| `/v1/batch-online-drop` 端点 | `ipgw-py-manager` 用于 `logout --all` | **备选核验项**：`IPGW-Meta` 已通过 `:8800` Dashboard 实现细粒度 `KickSessions` / `KickAllSessions`；仅当确认该端点支持 HTTPS 且具备明确鉴权边界时再评估是否需要 |
| 人类模式表格展示与 Nix 打包 | `tabulate` 简洁汇总表（含计费区间、月流量占比）及 `flake.nix` 分发 | **体验增强项**：后续完善 `status` / `account` 人类模式排版与 Linux/Nix 分发渠道时可参考 |

### 3.3 明确不借鉴的做法

1. **不借鉴**明文 HTTP 发送 CAS `ticket`、查询 `rad_user_info` 或执行 `logout` / `batch-online-drop`。
2. **不借鉴**明文保存密码到 JSON 配置文件，或鼓励 `-p` 命令行传密码。
3. **不借鉴**依赖 `curl -k` 或外部公网站点（如 `mrtg.synet.edu.cn`）判断登录状态。
4. **不借鉴**硬编码 CAS 脚本文件名白名单或逆向闭源移动端私有登录协议（如 `ipgw-py-manager` 未合入的 PR #18）。
