---
plan_id: IPGW-META-1X
revision: 2026-12-02
---

# WebUI 与自动重连参考（`ipgw-web`）

`ipgw-web` 是面向本机浏览器、NAS、软路由与 Linux 服务器的无头纯 Go WebUI 服务，内嵌 React/Tailwind 前端，复用现有 `config.yaml` 与凭据托管提供者（`env` / `file` / `keyring`）；桌面客户端 `ipgw-gui` 内嵌同一套服务与界面，并额外提供系统托盘、开机自启与本地目录快捷打开能力。

## 界面一览

| 总览与状态 | 多网卡扫描 |
|---|---|
| ![总览](../assets/screenshots/overview.png) | ![网络网卡](../assets/screenshots/network.png) |

| 多网卡自动重连 | 分级脱敏日志 |
|---|---|
| ![自动重连](../assets/screenshots/reconnect.png) | ![运行日志](../assets/screenshots/logs.png) |

| 设置、目录与备份 | 系统托盘快控 |
|---|---|
| ![设置与安全](../assets/screenshots/settings.png) | <img src="../assets/screenshots/tray.png" width="260" alt="托盘快控面板" /> |

| 手机端 WebUI 首页（窄屏自适应） | 手机端「关于」与双通道版本 |
|---|---|
| <img src="../assets/screenshots/mobile-overview.png" width="260" alt="手机端 WebUI 首页" /> | <img src="../assets/screenshots/mobile-about.png" width="260" alt="手机端关于页" /> |

> 移动端自适应布局仅在非桌面模式的窄屏浏览器（`< 640px`）下启用，桌面端 `ipgw-gui` 始终保持标准桌面侧边栏布局。

## 一键安装（GUI / WebUI）

UI 与 WebUI 使用独立的 `ui-v*` 版本线，提供独立安装脚本（不影响现有 CLI `install.sh` / `install.ps1`）：

- **Windows (PowerShell)**：
  ```powershell
  # 安装桌面客户端（默认 gui；可传 -Component web 或 all）
  irm https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.ps1 | iex
  ```
- **Linux / macOS**：
  ```bash
  # 安装桌面客户端（默认 gui；可传 --component web 或 all）
  curl -fsSL https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.sh | bash
  ```
  - Debian / Ubuntu 桌面环境（未显式传 `--bin-dir` 时）默认下载校验 `ipgw-gui-linux-amd64.deb` 并通过 `apt-get install` 安装至 `/usr/bin/ipgw-gui`，自动补齐 GTK4 / WebKitGTK 运行时依赖并写入 `/etc/apparmor.d/ipgw-gui`（适配 Ubuntu 24.04+ 默认 AppArmor 非特权 `userns` 限制），同时自动清理可能遮蔽应用菜单的旧用户级 `~/.local/share/applications/ipgw-meta.desktop` 与 `~/.local/bin/ipgw-gui` 残留；`--uninstall` 同步支持卸载 `ipgw-gui` `.deb` 包。
  - 非 Debian 发行版、显式传 `--bin-dir` 或安装历史不含 `.deb` 的旧版标签时回退为 `.tar.gz` 用户级安装。

### Linux 托盘快控

在「设置与安全 → 窗口与启动」可选择「自动」「复用主窗口」或「贴边快控」。自动模式会检查当前会话的托盘宿主，识别到 GNOME AppIndicator 时复用主窗口，其他宿主使用贴边快控。手动选择优先于自动检测，保存在本机 `webui-state.json`，配置备份与恢复不包含此设置。

复用主窗口时，托盘菜单提供「打开完整面板」和「打开 Mini 面板」。两项都使用同一个主窗口，恢复隐藏或已最小化的窗口。Mini 面板在失焦后保持显示。

## 启动参数与环境变量

| 参数 | 环境变量 | 默认值 | 说明 |
|---|---|---|---|
| `--listen` | `IPGW_WEB_LISTEN` | `127.0.0.1:19234` | 监听地址；绑定非回环地址时必须设置 Admin Token |
| `--config` | `IPGW_CONFIG` | 用户默认配置路径 | `config.yaml` 路径 |
| `--web-config` | `IPGW_WEB_CONFIG` | `<config-dir>/ipgw-web.yaml` | WebUI 服务端配置文件（非秘密项，首次启动自动生成，支持在「设置与安全」热编辑） |
| `--token-file` | `IPGW_WEB_TOKEN` | 无 | Admin Token 来源（禁止通过命令行参数明文传 Token，也不写入 `ipgw-web.yaml`） |
| `--trust-proxy` / `--trust-proxy-https` | `IPGW_WEB_TRUST_PROXY` / `IPGW_WEB_TRUST_PROXY_HTTPS` | `false` | 启用反向代理支持，自动识别 `X-Forwarded-Host` 与 `X-Forwarded-Proto` / `X-Forwarded-Scheme` / `Forwarded` |
| `--trusted-proxies` | `IPGW_WEB_TRUSTED_PROXIES` | 空（信任所有代理头） | 受信任反向代理 IP 或 CIDR（逗号分隔，如 `127.0.0.1,172.16.0.0/12`） |
| `--allowed-origins` | `IPGW_WEB_ALLOWED_ORIGINS` | 空 | 允许的来源/域名白名单（逗号分隔，支持通配如 `https://*.zspace.cn`） |
| `--clickjacking-protection` | `IPGW_WEB_CLICKJACKING_PROTECTION` | `true` | 是否输出 `X-Frame-Options: DENY`；NAS iframe 嵌入被拦截时可设为 `false` |
| — | `IPGW_WEB_PORT` | `19234` | Docker 镜像与 Compose 端口变量（同时用于容器健康检查） |
| — | `PUID` / `PGID` | `1000` / `1000` | Docker 镜像运行 UID/GID（禁止为 `0`），启动时自动修正 `/data` 属主与 `0700` 权限后降权运行 |
| `--keepalive` | — | `false` | 启动时自动开启后台自动重连 |
| `--keepalive-profile` | — | 默认 Profile | 自动重连目标配置名 |
| `--keepalive-interval` | — | `60` | 网关 `Status()` 探测间隔（秒，最小 `15`） |
| `--keepalive-auto-switch` | — | `false` | 异账号在线时是否允许自动注销并切换（默认关闭） |
| `-V` / `--version` | — | — | 输出版本号并退出 |

## NAS / Docker & Docker Compose 部署

### Docker Compose（推荐）

仓库根目录已提供 [`docker-compose.yml`](../../docker-compose.yml) 与 [`.env.example`](../../.env.example)，Docker Hub 精简说明见 [`docs/dockerhub.md`](../dockerhub.md)：

```bash
cp .env.example .env
# 编辑 .env 设置强随机 IPGW_WEB_TOKEN（先在终端运行 openssl rand -hex 24 再粘贴真实值）
docker compose up -d
```

**镜像标签与升级**：
- 预发布阶段默认使用浮动标签 `beta`（自动指向最新 `ui-v*` 预发布版本；发布正式版时不会更新 `beta`）；正式版发布后可切换为 `latest` / `X.Y`，或锁定具体版本（如 `0.1.5-beta`）。
- Docker 不会自动替换本地缓存的浮动标签，升级时执行：
  ```bash
  docker compose pull && docker compose up -d
  ```

### 单条 `docker run`

镜像同时发布至 Docker Hub（`unbalancedcat/ipgw-meta`）与 GHCR（`ghcr.io/unbalancedcat/ipgw-meta/ipgw-web`）：

```bash
docker run -d --name ipgw-web \
  --network host \
  -e PUID=1000 \
  -e PGID=1000 \
  -e IPGW_WEB_LISTEN=0.0.0.0:19234 \
  -e IPGW_WEB_TOKEN="replace-with-strong-random-token" \
  -e IPGW_PASSWORD="your-campus-password" \
  -v /path/to/ipgw-data:/data \
  unbalancedcat/ipgw-meta:beta \
  --keepalive
```

### NAS 图形化部署注意事项（极空间 / 群晖 / 威联通）

1. **勿直接粘贴 `$(openssl rand -hex 24)`**：图形化 Compose 界面不会执行 shell 命令替换，请先在终端生成随机字符串再粘贴真实值。排查容器内实际生效的 Token 可在容器终端执行 `printenv IPGW_WEB_TOKEN`。
2. **`/data` 权限自动修正与兜底**：容器入口脚本会按 `PUID`/`PGID`（默认 `1000:1000`，拒绝 `0`）自动对 `/data` 执行 `chown` + `chmod 700` 再降权运行。若使用旧版镜像或显式 `--user` 触发 `open config: config directory is not owned by the current user`，可在容器 `root` 终端执行 `chown -R 1000:1000 /data && chmod 700 /data`（旧版 `0.1.0-beta.3` 为 `chown -R ipgw:ipgw /data && chmod 700 /data`）。
3. **Docker 容器无系统钥匙串（`keyring`）**：无头容器内不支持 `keyring`，新增 Profile 请选 **`file`**（自动存为 `/data/secrets/` 下 `0600` 权限受限文件）或 **`env`**（通过环境变量托管）。

### 反向代理与 NAS 远程访问配置（极空间 / 群晖 / Nginx Proxy Manager / Caddy）

> [!IMPORTANT]
> 局域网明文 HTTP 访问时，`ipgw-web` 会自动启用凭据写保护（拒绝通过网页表单提交明文密码）。推荐通过环境变量 `env`、`file` 托管密码，或配置 HTTPS 反向代理访问。

1. **推荐做法**：在 Compose 的 `environment` 中开启 `IPGW_WEB_TRUST_PROXY: "true"`（或登录后在 WebUI「设置与安全 → 反向代理与访问安全」中开启并自动持久化到 `/data/ipgw-web.yaml`，立即热生效）。开启后会自动识别 `X-Forwarded-Host`、`X-Forwarded-Proto` / `X-Forwarded-Scheme` 与标准 `Forwarded` 头。
2. **极空间等代理未透传 `X-Forwarded-Host` 时**：可在 `IPGW_WEB_ALLOWED_ORIGINS` 或 `ipgw-web.yaml` 的 `allowed_origins` 中加入通配域名（如 `https://*.zspace.cn`）；若通过 NAS 门户 iframe 嵌入打开被拦截，可同时设置 `IPGW_WEB_CLICKJACKING_PROTECTION: "false"`。
3. 若使用 **Nginx Proxy Manager（NPM）**，尤其是通过**非标准 HTTPS 端口（如 `:8443`）**访问时，也可在 **「高级（Advanced）」** 标签页显式透传完整 Host：

```nginx
location ~ ^/ {
    proxy_pass http://<NAS内网IP或目标主机>:19234;
    proxy_http_version 1.1;
    proxy_set_header Host $http_host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_buffering off;
}
```

- `proxy_pass` 末尾**不要加 `/`**；`proxy_buffering off;` 用于保证 `/api/v1/events` SSE 实时推送不被缓冲。
- 不要在 NPM「自定义位置 `/`」中重复写 `proxy_set_header Host $http_host;`（会与 NPM 模板自带的 `Host $host` 产生重复 `Host` 头，导致 Go 返回 `400 Bad Request`），也不要用 `location ^~ /`（会触发 `duplicate location "/"` 导致站点离线）。

## 桌面快控与诊断复制

- Windows 和 macOS 单击托盘图标显示贴边快控。Mini 已显示时，单击直接聚焦 Mini。快控已显示时，重复单击只聚焦，点击其他窗口后收起。Windows 双击托盘或 macOS 从菜单选择「打开主面板」时，恢复上次的完整或 Mini 模式。
- 拖出贴边快控并松手后，主窗口切到 Mini，沿用置顶偏好。Windows 快控在拖动过程中跟随鼠标。macOS 和 Linux 在松手后切换，Wayland 由桌面环境放置窗口。展开完整窗口时恢复本次运行中记住的完整窗口位置、尺寸及最大化状态。
- 「设置与安全 → 导出脱敏诊断信息」支持一键复制。若已取得诊断但自动写入失败，点击「查看诊断信息」可手动复制只读文本。关闭预览后会清除页面中的诊断副本。

## HTTP / SSE API 契约（`/api/v1`）

所有 JSON 接口返回统一信封：`{"ok": true, "data": ...}` 或 `{"ok": false, "error": {"code": "...", "message": "...", "retryable": false}}`。

- `GET /api/v1/health`：健康检查（免鉴权）
- `GET /api/v1/auth/status`、`POST /api/v1/auth/session`、`DELETE /api/v1/auth/session`：WebUI Token 鉴权与 `HttpOnly; SameSite=Strict` 会话管理
- `GET /api/v1/events`：SSE 实时推送（`status`、`keepalive`、`autostart`、`preferences`、`qr_prompt`、`qr_status`、`sms_captcha`、`sms_status`、`dashboard_data`、`activity`）。桌面连接与重连时会收到当前 `preferences` 快照。
- `GET /api/v1/status`：网关实时状态探测
- `POST /api/v1/login`（支持 `password` / `qr` + `qr_provider: neu|wechat` / `key`）、`GET /api/v1/login/qr/status`、`DELETE /api/v1/login/qr`、`POST /api/v1/logout`
- `POST /api/v1/login/sms/start`、`POST /api/v1/login/sms/captcha`、`POST /api/v1/login/sms/code`、`GET /api/v1/login/sms/status`、`DELETE /api/v1/login/sms`：1.7.0 人工交互式 CAS 短信登录（`ADR-0032`，仅回环或 HTTPS）
- `GET/POST /api/v1/profiles`（回环/HTTPS 下支持可选 `secret` 安全写入 `keyring` 或 `0600` 受限 `file`）、`DELETE /api/v1/profiles/{name}`、`POST /api/v1/profiles/{name}/default`
- `POST /api/v1/dashboard/qr/start`：通过扫码认证拉取自助服务概况与在线设备（免存 CAS 密码，适配 Gateway Key 用户）
- `GET/POST /api/v1/sessions`、`POST /api/v1/sessions/kick`
- `GET/POST /api/v1/account/summary`、`GET/POST /api/v1/account/usage?page=N`、`GET/POST /api/v1/account/bills?page=N`、`GET/POST /api/v1/account/recharges?page=N`
- `GET /api/v1/network/interfaces`、`POST /api/v1/network/scan`
- `GET /api/v1/update/check`、`GET /api/v1/update/status`、`POST /api/v1/update/apply`：只读双版本线更新检查（客户端界面 `ui-v*` + 内置协议内核 `v1.x`，HTTPS-only）及桌面/本机 WebUI 应用内 SHA256 校验自更新（Docker 模式自动禁用）
- `GET/PUT /api/v1/preferences`：读写无秘密本地偏好（`silent_start`、`close_to_tray`、`default_qr_provider`、`log_level`、`auto_check_update`、`confirm_before_logout`、`window_mode: full|mini`、`mini_always_on_top`，持久化至 `webui-state.json`）
- `GET/PUT /api/v1/keepalive`、`POST /api/v1/keepalive/rules`、`DELETE /api/v1/keepalive/rules/{id}`、`POST /api/v1/keepalive/toggle-all`、`POST /api/v1/keepalive/trigger`：多网卡、多/同账号独立自动重连规则调度与原子批量暂停/恢复
- `GET /api/v1/activities`：最近活动记录
- `GET /api/v1/system/info`、`GET /api/v1/system/backup`、`POST /api/v1/system/restore`、`GET /api/v1/system/diagnostics`：运行模式识别（`desktop` / `local_web` / `docker`）、自更新能力探测（`can_self_update`、`update_method`、`self_update_disabled_reason`、`install_dir`）、目录可写状态、无秘密配置备份/恢复与脱敏诊断摘要
- `GET /api/v1/logs`、`POST /api/v1/logs/recording`、`PUT /api/v1/logs/level`、`DELETE /api/v1/logs`、`GET /api/v1/logs/download`：分级脱敏日志（内存 500 条环形缓冲 + 手动开启/暂停磁盘 5 MB × 3 轮转记录 + 导出）
- `POST /api/v1/desktop/open-dashboard`、`POST /api/v1/desktop/open-path`、`GET/PUT /api/v1/desktop/autostart`、`POST /api/v1/desktop/window`：桌面壳专用控制接口（含白名单本地目录/文件打开、窗口拖拽/8 向缩放、完整↔Mini 模式切换、置顶开关与快控拖出）。Windows 用 `tray_drag` 请求原生快控拖动，可附带抓取点 `anchor_x`、`anchor_y`。WebView 收到松手事件时，通过 `tray_drop` 提交位移 `dx`、`dy`。坐标及位移使用有符号整数 CSS 像素。
- `GET/PUT /api/v1/desktop/tray-mode` 供 Linux 桌面端读取和设置托盘快控方式。`PUT` 接收 `mode`，允许 `auto`、`main_window` 或 `popover`。响应包含 `available`、已保存的 `mode` 和生效的 `effective`（`main_window` 或 `popover`）。其他运行形态读取时返回 `available: false`，写入时返回 `unsupported`。
