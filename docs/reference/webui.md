---
plan_id: IPGW-META-1X
revision: 2026-12-11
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

| 手机端 WebUI 首页（窄屏自适应） | 手机端「关于」与版本信息 |
|---|---|
| <img src="../assets/screenshots/mobile-overview.png" width="260" alt="手机端 WebUI 首页" /> | <img src="../assets/screenshots/mobile-about.png" width="260" alt="手机端关于页" /> |

> 移动端自适应布局仅在非桌面模式的窄屏浏览器（`< 640px`）下启用，桌面端 `ipgw-gui` 始终保持标准桌面侧边栏布局。

在手机端，底部导航切换「状态」「配置」「系统」三组。在正文左滑切到本组下一个页签，右滑切到上一个，首尾停住。顶部页签也可直接点按。表单和可横向滚动的区域保留原有操作。系统开启「减少动态效果」时，横滑切页直接完成。

## 一键安装（GUI / WebUI）

桌面端与 WebUI 共用独立的 `ui-v*` 版本线。当前发布版为 [`ui-v0.1.16-beta`](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/ui-v0.1.16-beta)。下一版 `ui-v0.1.17-beta` 待发布，内置协议内核为 `v1.9.0`。

设置页只检查 `ui-v*` 客户端更新。内核版本来自当前构建。自行构建时显示「源码构建」，有 Git 构建信息时附前 12 位提交号。

- **Windows (PowerShell)**：
  ```powershell
  # 默认安装桌面客户端
  irm https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.ps1 | iex
  # 指定组件（web 或 all）时直接调用脚本块
  & ([scriptblock]::Create((irm https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.ps1))) -Component web
  ```
- **Linux / macOS**：
  ```bash
  # 安装桌面客户端（默认 gui；可传 --component web 或 all）
  curl -fsSL https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.sh | bash
  ```
  - Debian / Ubuntu 桌面环境（未显式传 `--bin-dir` 时）默认下载校验 `ipgw-gui-linux-amd64.deb` 并通过 `apt-get install` 安装至 `/usr/bin/ipgw-gui`，自动补齐 GTK4 / WebKitGTK 运行时依赖并写入 `/etc/apparmor.d/ipgw-gui`（适配 Ubuntu 24.04+ 默认 AppArmor 非特权 `userns` 限制），同时自动清理可能遮蔽应用菜单的旧用户级 `~/.local/share/applications/ipgw-meta.desktop` 与 `~/.local/bin/ipgw-gui` 残留；`--uninstall` 同步支持卸载 `ipgw-gui` `.deb` 包。
  - 非 Debian 发行版、显式传 `--bin-dir` 或安装历史不含 `.deb` 的旧版标签时回退为 `.tar.gz` 用户级安装。

### Linux 托盘快控

在「设置与安全 → 窗口与启动 → 高级设置」可选择「自动」「复用主窗口」或「贴边快控」（`BL-016`）。自动模式会检查当前会话的托盘宿主，识别到 GNOME AppIndicator 时复用主窗口，其他宿主使用贴边快控。手动选择优先于自动检测，保存在本机 `webui-state.json`，配置备份与恢复不包含此设置。

复用主窗口时，托盘菜单提供「打开完整面板」和「打开 Mini 面板」。两项都使用同一个主窗口，恢复隐藏或已最小化的窗口。Mini 面板在失焦后保持显示。

## 启动参数与环境变量

| 参数 | 环境变量 | 默认值 | 说明 |
|---|---|---|---|
| `--listen` | `IPGW_WEB_LISTEN` | `127.0.0.1:19234` | 监听地址；绑定非回环地址时必须设置 Admin Token |
| `--config` | `IPGW_CONFIG` | 用户默认配置路径 | `config.yaml` 路径 |
| `--web-config` | `IPGW_WEB_CONFIG` | `<config-dir>/ipgw-web.yaml` | WebUI 非秘密服务端配置文件，首次启动时尝试生成 |
| `--token-file` | `IPGW_WEB_TOKEN` | 无 | Admin Token 来源（禁止通过命令行参数明文传 Token，也不写入 `ipgw-web.yaml`） |
| `--trust-proxy` / `--trust-proxy-https` | `IPGW_WEB_TRUST_PROXY` / `IPGW_WEB_TRUST_PROXY_HTTPS` | `false` | 启用反向代理支持（优先使用 `IPGW_WEB_TRUST_PROXY`），识别 `X-Forwarded-Host` 与 `X-Forwarded-Proto` / `X-Forwarded-Scheme` / `Forwarded` |
| `--trusted-proxies` | `IPGW_WEB_TRUSTED_PROXIES` | 空（开启反代支持时信任任意来源的代理头） | 受信任反向代理 IP 或 CIDR（逗号分隔，如 `127.0.0.1,172.16.0.0/12`） |
| `--allowed-origins` | `IPGW_WEB_ALLOWED_ORIGINS` | 空 | 允许的来源/域名白名单（逗号分隔，支持通配如 `https://*.zspace.cn`） |
| `--clickjacking-protection` | `IPGW_WEB_CLICKJACKING_PROTECTION` | `true` | 是否输出 `X-Frame-Options: DENY` 与 CSP `frame-ancestors 'none'` |
| — | `IPGW_WEB_PORT` | `19234` | Docker 镜像与 Compose 端口变量（同时用于容器健康检查） |
| — | `PUID` / `PGID` | `1000` / `1000` | Docker 镜像运行 UID/GID（禁止为 `0`），启动时自动修正 `/data` 属主与 `0700` 权限后降权运行 |
| `--keepalive` | — | `false` | 启动时自动开启后台自动重连 |
| `--keepalive-profile` | — | 默认 Profile | 自动重连目标配置名 |
| `--keepalive-interval` | — | `60` | 网关 `Status()` 探测间隔（秒，最小 `15`） |
| `--keepalive-auto-switch` | — | `false` | 异账号在线时是否允许自动注销并切换（默认关闭） |
| `-V` / `--version` | — | — | 输出版本号并退出 |

## WebUI 服务端配置

启动时的优先级为命令行参数 > 环境变量 > `ipgw-web.yaml` > 默认值。显式传入命令行参数或环境变量覆盖反代开关、受信任代理、来源白名单或点击劫持保护时，对应项在「设置与安全 → 反向代理与访问安全」中锁定。

WebUI 保存未锁定的安全项时先写入 YAML，再立即应用。手动编辑 YAML、修改 `listen` 或更改启动参数需要重启服务，更改 Compose 环境变量需要重建容器。Admin Token 通过环境变量或 `--token-file` 提供。

## NAS / Docker & Docker Compose 部署

### Docker Compose（推荐）

仓库根目录已提供 [`docker-compose.yml`](../../docker-compose.yml) 与 [`.env.example`](../../.env.example)，Docker Hub 精简说明见 [`docs/dockerhub.md`](../dockerhub.md)：

```bash
cp .env.example .env
# 编辑 .env 设置强随机 IPGW_WEB_TOKEN（先在终端运行 openssl rand -hex 24 再粘贴真实值）
docker compose up -d
```

**镜像标签与升级**：
- 预发布阶段默认使用浮动标签 `beta`（自动指向最新 `ui-v*` 预发布版本；发布正式版时不会更新 `beta`）；正式版发布后可切换为 `latest` / `X.Y`，或锁定具体版本（如已发布的 `0.1.16-beta`）。
- Docker 不会自动替换本地缓存的浮动标签，升级时执行：
  ```bash
  docker compose pull && docker compose up -d
  ```

### 单条 `docker run`

镜像发布至 Docker Hub（`unbalancedcat/ipgw-meta`）与 GHCR（`ghcr.io/unbalancedcat/ipgw-meta/ipgw-web`）。先在当前 shell 设置 `IPGW_WEB_TOKEN`，再启动容器。

```bash
docker run -d --name ipgw-web \
  --network host \
  -e PUID=1000 \
  -e PGID=1000 \
  -e IPGW_WEB_LISTEN=0.0.0.0:19234 \
  -e IPGW_WEB_TOKEN \
  -v /path/to/ipgw-data:/data \
  unbalancedcat/ipgw-meta:beta \
  --keepalive
```

### NAS 图形化部署注意事项（极空间 / 群晖 / 威联通）

1. **勿直接粘贴 `$(openssl rand -hex 24)`**：图形化 Compose 界面不会执行 shell 命令替换，请先在终端生成随机字符串再粘贴真实值。修改后重建容器。
2. **`/data` 权限自动修正与兜底**：容器入口脚本会按 `PUID`/`PGID`（默认 `1000:1000`，拒绝 `0`）自动对 `/data` 执行 `chown` + `chmod 700` 再降权运行。若使用旧版镜像或显式 `--user` 触发 `open config: config directory is not owned by the current user`，可在容器 `root` 终端执行 `chown -R 1000:1000 /data && chmod 700 /data`（旧版 `0.1.0-beta.3` 为 `chown -R ipgw:ipgw /data && chmod 700 /data`）。
3. **Docker 容器无系统钥匙串（`keyring`）**：无头容器内不支持 `keyring`，新增 Profile 请选 **`file`**（自动存为 `/data/secrets/` 下 `0600` 权限受限文件）或 **`env`**（通过环境变量托管）。

### 反向代理与 NAS 远程访问配置（极空间 / 群晖 / Nginx Proxy Manager / Caddy）

> [!IMPORTANT]
> 通过 HTTPS 访问远程 WebUI。对于非回环明文 HTTP，`ipgw-web` 会拒绝通过网页表单写入凭据。

1. 在 Compose 的 `environment` 中设置 `IPGW_WEB_TRUST_PROXY: "true"` 和代理实际连接 `ipgw-web` 的 IP 或 CIDR（`IPGW_WEB_TRUSTED_PROXIES`）。也可在未设置覆盖项时，通过 WebUI「设置与安全 → 反向代理与访问安全」保存到 `/data/ipgw-web.yaml`。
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

## 多网卡自动重连

已保存的规则优先于启动时的 `--keepalive*` 参数。每条规则独立选择出口。`bind_ip` 有值时，状态探测和重连绑定该 IPv4 地址。省略或留空时使用系统默认路由，覆盖 Profile 的绑定设置。`auto_switch` 同样优先于 Profile 的换号策略。`false`（默认）在发现异账号在线时暂停规则，`true` 允许注销异账号后重连。

编辑或删除规则时先取消正在进行的检查或重连，再保存到 `webui-state.json`。规则新增、编辑和删除在写入成功后才提交，写入失败时保留原规则并返回 HTTP `500`（`internal`）。旧版 `PUT /api/v1/keepalive` 与批量暂停或恢复在写入失败时返回原快照，保留原任务和出口锁。

接入 [ADR-0033](../architecture/decisions/ADR-0033-foreground-keepalive.md) 的版本与 CLI 共用出口锁。其他进程已占用时，规则显示 `paused_conflict`、错误码 `config`，不发起登录。停止占用任务后手动触发「检查并重连」或重新启用。网卡变化不会自动解除锁冲突。旧版 UI 不参与此互斥。

## 桌面快控与诊断复制

- Windows 和 macOS 单击托盘图标显示贴边快控。Mini 已显示时，单击直接聚焦 Mini。快控已显示时，重复单击只聚焦，点击其他窗口后收起。Windows 双击托盘或 macOS 从菜单选择「打开主面板」时，恢复上次的完整或 Mini 模式。
- 拖出贴边快控并松手后，主窗口切到 Mini，沿用置顶偏好。Windows 快控在拖动过程中跟随鼠标。macOS 和 Linux 在松手后切换，Wayland 由桌面环境放置窗口。展开完整窗口时恢复本次运行中记住的完整窗口位置、尺寸及最大化状态。
- 「设置与安全 → 导出脱敏诊断信息」支持一键复制。若已取得诊断但自动写入失败，点击「查看诊断信息」可手动复制只读文本。关闭预览后会清除页面中的诊断副本。

## HTTP / SSE API 契约（`/api/v1`）

所有 JSON 接口返回统一信封：`{"ok": true, "data": ...}` 或 `{"ok": false, "error": {"code": "...", "message": "...", "retryable": false}}`。

- `GET /api/v1/health`：健康检查（免鉴权）
- `GET /api/v1/auth/status`、`POST /api/v1/auth/session`、`DELETE /api/v1/auth/session` 提供 WebUI Token 鉴权与 `HttpOnly; SameSite=Strict` 会话管理。状态接口通过 `version` 和 `core_version` 分别返回客户端与内置内核版本。源码构建附 `source_build: true`，有 Git 构建信息时附 12 位 `build_revision`。
- `GET /api/v1/events`：SSE 实时推送（`status`、`keepalive`、`autostart`、`preferences`、`qr_prompt`、`qr_status`、`sms_captcha`、`sms_status`、`dashboard_data`、`activity`）。桌面连接与重连时会收到当前 `preferences` 快照。
- `GET /api/v1/status`：网关实时状态探测
- `POST /api/v1/login`（支持 `password` / `qr` + `qr_provider: neu|wechat` / `key`）、`GET /api/v1/login/qr/status`、`DELETE /api/v1/login/qr`、`POST /api/v1/logout`
- `POST /api/v1/logout/all` 逐个注销本机可用 IPv4 出口，按地址去重。无法枚举或没有可用出口时使用系统默认路由。单出口失败后继续执行，返回 `total`、`succeeded`、`failed` 和 `results`。默认路由的后续状态探测成功时还会返回 `status` 并广播状态。
- `POST /api/v1/login/sms/start`、`POST /api/v1/login/sms/captcha`、`POST /api/v1/login/sms/code`、`GET /api/v1/login/sms/status`、`DELETE /api/v1/login/sms`：1.7.0 人工交互式 CAS 短信登录（`ADR-0032`，仅回环或 HTTPS）
- `GET/POST /api/v1/profiles`（回环/HTTPS 下支持可选 `secret` 安全写入 `keyring` 或 `0600` 受限 `file`）、`DELETE /api/v1/profiles/{name}`、`POST /api/v1/profiles/{name}/default`
- `POST /api/v1/dashboard/qr/start`：通过扫码认证拉取自助服务概况与在线设备（免存 CAS 密码，适配 Gateway Key 用户）
- `GET/POST /api/v1/sessions`、`POST /api/v1/sessions/kick`
- `GET/POST /api/v1/account/summary`、`GET/POST /api/v1/account/usage?page=N`、`GET/POST /api/v1/account/bills?page=N`、`GET/POST /api/v1/account/recharges?page=N`
- `GET /api/v1/network/interfaces`、`POST /api/v1/network/scan`
- `GET /api/v1/update/check` 仅通过 HTTPS 检查客户端界面 `ui-v*`。响应保留旧 `core` 对象以兼容调用方，返回 `current_version`、`platform` 和固定为 `false` 的 `update_available`，省略内核候选版本、发布链接及错误。
- `GET /api/v1/update/status` 与 `POST /api/v1/update/apply` 提供受支持的桌面及本机 WebUI 应用内 SHA-256 校验自更新。Docker 模式禁用应用内替换。
- `GET /api/v1/update/changelog` 通过 HTTPS 读取最近最多五个 `ui-v*` 版本摘要，供「设置与安全 → 版本与安全更新 → 查看更新日志」使用。启动时以 `?only_check=1` 检查是否需要显示升级摘要，首次安装静默记录当前版本。`POST /api/v1/update/changelog/seen` 将当前版本标记为已阅。
- `GET/PUT /api/v1/preferences`：读写无秘密本地偏好（`silent_start`、`close_to_tray`、`default_qr_provider`、`log_level`、`auto_check_update`、`confirm_before_logout`、`window_mode: full|mini`、`mini_always_on_top`，持久化至 `webui-state.json`）
- `GET/PUT /api/v1/keepalive`、`POST /api/v1/keepalive/rules`、`DELETE /api/v1/keepalive/rules/{id}`、`POST /api/v1/keepalive/toggle-all`、`POST /api/v1/keepalive/trigger`：多网卡、多/同账号独立自动重连规则调度与原子批量暂停/恢复
- `GET /api/v1/activities`：最近活动记录
- `GET /api/v1/system/info`、`GET /api/v1/system/backup`、`POST /api/v1/system/restore`、`GET /api/v1/system/diagnostics`：运行模式识别（`desktop` / `local_web` / `docker`）、自更新能力探测（`can_self_update`、`update_method`、`self_update_disabled_reason`、`install_dir`）、目录可写状态、无秘密配置备份/恢复与脱敏诊断摘要
- `GET/PUT /api/v1/system/web-config` 读写 WebUI 服务端安全设置。响应含 `config_path`、`writable`、生效中的 `config` 和逐字段 `locks`。`PUT` 接受 `trust_proxy`、`trusted_proxies`、`allowed_origins` 和 `clickjacking_protection`，跳过锁定字段。保存失败返回 HTTP `500`（`config_save_failed`）。
- `GET /api/v1/logs`、`POST /api/v1/logs/recording`、`PUT /api/v1/logs/level`、`DELETE /api/v1/logs`、`GET /api/v1/logs/download`：分级脱敏日志（内存 500 条环形缓冲 + 手动开启/暂停磁盘 5 MB × 3 轮转记录 + 导出）
- `POST /api/v1/desktop/open-dashboard`、`POST /api/v1/desktop/open-path`、`GET/PUT /api/v1/desktop/autostart`、`POST /api/v1/desktop/window`：桌面壳专用控制接口（含白名单本地目录/文件打开、窗口拖拽/8 向缩放、完整↔Mini 模式切换、置顶开关与快控拖出）。Windows 用 `tray_drag` 请求原生快控拖动，可附带抓取点 `anchor_x`、`anchor_y`。WebView 收到松手事件时，通过 `tray_drop` 提交位移 `dx`、`dy`。坐标及位移使用有符号整数 CSS 像素。
- `GET/PUT /api/v1/desktop/tray-mode` 供 Linux 桌面端读取和设置托盘快控方式。`PUT` 接收 `mode`，允许 `auto`、`main_window` 或 `popover`。响应包含 `available`、已保存的 `mode` 和生效的 `effective`（`main_window` 或 `popover`）。其他运行形态读取时返回 `available: false`，写入时返回 `unsupported`。

## v0.1.17 自动重连

规则快照、操作响应和 SSE 共用可选的 `last_help_id`、`lock_reason`（`busy`、`unavailable`、`duplicate_rule`）、`conflict_rule_id`。只有超时和可恢复网络错误定时退避。`error` 与 `paused_*` 均计入暂停，暂停无下次检查时间。业务暂停仍保留锁，网络变化可唤醒。充值本身不会通知应用，处理欠费、重连、设备上限或账号配置问题后可手动重试。锁冲突须先释放占用再手动重试。

`POST /api/v1/keepalive/trigger` 只接受显式 `{"rule_id":"规则 ID"}` 或 `{"rule_id":""}`（全部启用规则）。遗漏、非法、重复字段或不存在及已关闭的单条返回 400。原先省略字段的脚本需要更新。操作会按规则登录，允许自动换号时可能中断已有连接，UI 手动触发前要求确认。收到快照仅表示已处理请求，受阻项不会登录，最终状态查看单条规则。

## 套餐与账单

进入页面先读取服务端本机数据。首次使用时点「刷新最新」或「拉取全部历史」，选择范围，核对配置和 CAS 密码来源后确认。Gateway Key 无法查询自助服务。扫码拉取仍用于总览和设备。切换标签、年份、图形、页长或本地筛选都不触发校园网认证。

- **刷新最新**从第 1 页开始合并，连续两页都已知且顺序可信时停止，每类最多读取 5 页。大量新增记录可用「拉取全部历史」补齐。找不到的旧记录继续保留。
- **拉取全部历史**按页读取官网仍可见的记录。每页 10 条，逐页提交。短页、空页或重复整页时停止。中断后可再次拉取，已保存且未完成的进度会核对首页和断点页，内容变化时从前面重新合并。官网不提供的数据无法还原。拉取可能重新取回清空过的记录。
- 同步范围选「全部类别」或「上网明细与每日流量」时，在同一个自助服务会话中先查一次每日流量，再读取分页明细。也可只选「每日流量」。按天接口没有翻页，完整拉取也只获取官网当前提供的日期。日统计格式变化时保留旧日值，继续读取其他明细并提示部分完成。认证失效或服务端限流时停止本次任务。
- 同步时点浮动进度可查看类别、页码、已处理条数或取消任务。一个账号的单次任务共用一次自助服务认证。取消不注销网关，前面已合并的页保留。页面总数仅指符合筛选的本地记录。
- 明细可按时间、数值排序，按日期、IP 或编号筛选，每页 10、20、50、100 条。点图形可选取日期范围，再点取消。CSV 导出当前筛选范围，可选择隐藏 IP 和编号。金额、时间和使用量仍属私人信息。

| 页面 | 读数与范围 |
|---|---|
| 上网明细 | 年份固定为 1 月至 12 月，星期一在上，窄屏横滑。日、周、月累计共用格位。灰格可表示零、未知或未来，选中查看读数。周柱统计已查到的日期。月累计在每月 1 日重置，遇到缺日后暂不显示当月后续累计 |
| 结算账单 | 每笔结算流量独立展示，支持精确到分钟和秒的日期。同月多笔不合并，无法可靠解析的日期仅保留明细 |
| 缴费记录 | 按校园自然月对人民币整数分求和，保留符号、笔数和零元月份。尚未覆盖的月份留在横轴，折线断开 |
| 流量快照 | 套餐和网关读数分开。可跨页勾选两条同月同来源记录，比较本地观测增量。计数回退、跨月或来源不同不比较。按校园时间 UTC+8 每月 1 日零点换月 |

上网热力图默认显示「综合」。每个校园自然日依次选取官方统计、明细小计、套餐快照估算、网关快照估算中的第一项可用读数。同日不相加。官方明确返回 0 时保留 0，缺少日期才回退。可以单独切换到「官方统计」「明细小计」或「快照估算」。图表说明中显示所选年份官方数据的覆盖范围和天数。

- 「官方统计」取自[按天流量统计](https://ipgw.neu.edu.cn:8800/statistic/index)，按十进制 kB 转成字节。官网可能只返回部分日期，当前日也可能尚未公布。再次获取同一日时采用最新值，保留其他已查询的日期。
- 「明细小计」按下线日汇总整段会话，受跨日、正在使用的连接和官网明细范围影响。「快照估算」只计算同日同来源的有效增量。周和月累计按所选读数计算，混用官方和其他来源时标注「含小计或估算」。

所有网络流量显示使用十进制单位，1 GB 等于 1,000,000,000 字节。

### 设置与安全 → 账单与历史

每个账号分别选择上网明细、结算账单、缴费记录、流量快照、每日流量。首次使用全部关闭。升级后原有保存和同步授权不包含每日流量。勾选类别后选择最近 3、6、12、24、36、48 个自然月或永久，每日流量默认 12 个月，其他默认 24 个月，含当月。每日流量只保存账号下的官方日期、字节数和查询时间，周和月累计由本地计算。保存前查看本窗口待纳入条数并确认。缩短期限立即清理，关闭类别删除相应记录，清空保留开关。清空后普通增量查询跳过旧记录，完整拉取或显式导入可以补回。

同一配置文件中用户名完全一致的 Profile 共享历史。设置页选择账号不影响网关、保活或套餐页的配置。最后一个关联配置删除后，已保存历史归档并停止自动同步。删除配置时也可明确勾选永久删除该账号历史。可查看、导出、删除归档，重新添加同账号配置后可手动关联。恢复配置备份不包含历史数据库。

**自动同步**需要单独授权 env 或受限文件中的 CAS 密码。默认间隔 6 小时，可选 1–168 小时。应用或 WebUI 服务运行期间调度已启用类别，套餐和明细按间隔检查。官方每日流量、结算和缴费在校园自然日首次到期时检查，日统计有独立的成功时间。只有同时开启「保存每日流量」和「自动同步」才会在后台请求官方日值。退出后不唤醒应用。网络故障退避，限流参考服务端建议，认证失败或绑定发生变化时暂停。确认来源后在设置中保存并恢复。网关快照只复用已有在线状态观测，同账号最多每 15 分钟记录一次，不启动新的保活。

数据在 GUI 或 WebUI 服务所在机器的配置目录 `history/<配置摘要>/history.db`，容器应持久挂载配置目录。开启后可能包含上下线时间、IP、账单号、费用、缴费金额、余额和设备数。数据库依赖文件系统权限，未加密。实例管理员可以直接读取。窗口临时数据只存在服务端内存，退出控制台或关闭页面会请求清理，未正常关闭的窗口记录在 24 小时后过期。数据库损坏时检查权限和磁盘，保留原文件并重启应用重试。

**导出 ZIP**包括本地与当前窗口中的完整记录。文件未经加密，请妥善保管。导入只接受同账号版本 1 的 ZIP 文件，先预览再确认，重复跳过，冲突保留本机版本，超期和未开启的类别跳过。压缩包上限 128 MiB，记录解压上限 512 MiB。导入不会复制凭据、设置或自动授权。

### 历史 API

管理鉴权和同源规则与现有接口相同。`/api/v1/account/history/` 下的请求带随机窗口标识 `X-History-Window`，长度 16–100。该标识仅区分临时数据。除归档和 CSV 下载外，沿用 JSON 信封。写操作使用账号索引中的 `account` 标识和 `revision`，冲突时重新读取。

| 方法与相对路径 | 用途 |
|---|---|
| `GET accounts` | 本地账号、关联配置、归档、策略、数量、最近套餐快照、磁盘占用和存储警告 |
| `POST records`、`POST statistics` | 输入 `filter.kind` 及可选日期、来源、筛选条件。明细返回 `records/total`，统计返回 `points/sources/coverage/skipped` |
| `POST snapshots` | 按 `first`、`second` 的记录键比较，类型为 `snapshots` |
| `GET sync`、`POST sync` | 获取任务或发起查询。`profile` 指定来源，`full` 选择全量，`filter.kind` 为空表示全部，`action=cancel` 与 `first` 指定任务。SSE 事件 `history_sync` 推送持久任务进度 |
| `POST preview/settings/clear/link/delete` | 预览保存条数、更新策略、清空、重新关联或删除归档。`months` 按类别设置，缺项为关闭，0 为永久 |
| `POST export/import` | 导出 `archive`、`csv` 或 `redacted`。导入发送 ZIP，查询参数含 `account`、`revision`，确认时提交预览返回的摘要 `apply` |
| `POST release` | 释放当前窗口临时记录和临时任务 |

每日流量的类别为 `daily`，适用于 `months`、清空、查询、传输和同步范围。`POST sync` 的 `filter.kind=usage` 也会查询每日流量。任务的 `daily_failed=true` 表示官方统计查询失败。进度中的条数包含收到的官方日值，按日期覆盖已有值时仍计入处理数。

`POST statistics` 使用 `filter.kind=usage` 时，`filter.source` 可选 `combined`（默认）、`official`、`usage` 或 `estimates`。`points` 是选择后的逐日结果，`sources` 提供同日的候选读数。来源标识分别为 `official`、`usage`、`package`、`gateway`。`coverage` 描述分页明细的范围，官方日值以实际返回的日期为准。

### 旧版精简结算接口

沿用 WebUI 的管理鉴权和同源要求，`profile` 查询参数指定配置，省略时解析默认配置。响应使用现有信封，禁止缓存。

| 请求 | 行为 |
|---|---|
| `GET /api/v1/account/bills/history` | 返回 `enabled`、`months`、`revision`、`points`，不打开自助服务会话 |
| `PUT /api/v1/account/bills/history` | 提交 `enabled`、`months`、读取时的 `revision` 和可选 `include`，后者仅接受本服务当前版本签发的查询点 |
| `DELETE /api/v1/account/bills/history?revision=…` | 清空当前账号趋势，保留开关和期限 |

`GET/POST /api/v1/account/bills` 保留 `page` 和 `records`，附加 `revision`、`queried_at`、`points` 及可选 `history_warning`。每个查询点包含 `key`、`date`、`traffic_bytes`、`queried_at` 及用于首次保存的临时 `proof`。旧版精简趋势排除 `proof`、明细、费用、时长、账单号、凭据和认证材料。设置冲突返回 409，请重新加载本地状态。存储失败不影响已成功的在线查询。
