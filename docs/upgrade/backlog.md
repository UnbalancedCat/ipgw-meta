# IPGW-Meta 待办池（Backlog）

本文件用于集中记录日常发现的小缺陷、体验优化、构建/发布改进等非紧急事项，采取**“攒一攒、随下次版本合并处理”**的策略，避免为单个小改动频繁递增版本号。

## 使用规则

- **状态流转**：`待处理` → `进行中` → `已处理`（或标记 `搁置` / `放弃` 并注明原因）。
- **检查时机**：每次准备修改代码、准备发布新版本（`v1.x` / `ui-v*`）前，或由维护者单独询问时，Agent 应先查阅本文件，列出相关待办项供维护者决策（本次顺手处理 / 继续搁置 / 调整范围）。
- **脱敏要求**：严禁在待办记录中写入真实账号、密码、Token、IP 或原始认证响应。

---

## 待办总览

| ID | 状态 | 适用版本线 | 优先级 | 标题 | 记录日期 |
|---|---|---|---|---|---|
| `BL-001` | `已处理` | `ui-v*`（GUI / WebUI / Docker） | 中 | 内置协议内核版本 `coreVersion` 硬编码导致版本显示错位，改为单一来源 + CI 自动注入 | 2026-12-04 |
| `BL-002` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 高 | 开机断网后手动连 Wi-Fi，托盘长期卡在「检测中」且无法即时感知网络恢复 | 2026-12-05 |
| `BL-003` | `已处理` | `ui-v*`（Desktop GUI） | 中 | 桌面 GUI 自动更新重启后仍沿用静默启动缩在托盘，改为重启后主动展示主界面 | 2026-12-05 |
| `BL-004` | `待处理` | `ui-v*`（Desktop GUI） | 低 | 桌面 GUI 自动更新重启打开主界面后，自动弹出展示最近几个版本的更新日志摘要 | 2026-12-05 |

---

## 详细条目

### `BL-001` 内置协议内核版本 `coreVersion` 硬编码导致版本显示错位

- **状态**：`已处理`（已收口至 `internal/webui/version.go` 的 `DefaultCoreVersion` / `NormalizeCoreVersion`，`Dockerfile`、`release-gui.yml` 与 `release-web-docker.yml` 自动获取最近 `v*` 标签并注入 `-X main.coreVersion=...`，附单测 `version_test.go`）
- **适用版本线**：`ui-v*`（Desktop GUI / Headless WebUI / Docker）
- **现象**：
  - 在 `ui-v0.1.5-beta` 与 `v1.7.1` 基于同一提交（`115cb47`）发布后，GUI 的「版本与安全更新」卡片仍显示 `内置协议内核 (SDK / CLI) v1.7.0`，并亮起黄标 `内核新版 v1.7.1`。
  - 实际内置内核代码已是 `v1.7.1`（静态编译进同一 Go 二进制，无法脱离 UI 单独热更新），问题仅出在显示用的版本字符串未同步。
- **根因**：
  - 三处源码把 `coreVersion` 硬编码为 `"v1.7.0"`，且 CI 构建时 `-ldflags` 仅注入了 `main.version`，未注入 `coreVersion`：
    - `desktop/main.go`（`coreVersion = "v1.7.0"`）
    - `cmd/ipgw-web/main.go`（`coreVersion = "v1.7.0"`）
    - `internal/webui/server.go`（`opts.CoreVersion = "v1.7.0"`）
- **建议修复方案**：
  1. 将三处默认值收口为单一默认常量，避免多处手工维护。
  2. 在 `.github/workflows/release-gui.yml`、`.github/workflows/release-web-docker.yml` 与 `Dockerfile` 中，构建时自动获取当前提交对应的最新 `v*` 标签（如 `git describe --tags --abbrev=0 --match 'v*'`），通过 `-ldflags "-X main.coreVersion=..."` 注入 `ipgw-gui` 与 `ipgw-web`。
  3. 同步补充单元测试与发布前检查。
- **备注**：非阻断性显示问题，攒到下次 `ui-v*`（如 `ui-v0.1.6-beta`）一并处理。

---

### `BL-002` 开机断网后手动连 Wi-Fi，托盘长期卡在「检测中」且无法即时感知网络恢复

- **状态**：`已处理`（已新增跨平台轻量本机 IPv4 感知器 `internal/webui/netwatch.go`，3s 轮询 + 1.5s 防抖，变更时立即探测并广播 `EventStatus` 且调用 `KeepAliveManager.NotifyNetworkChanged()` 重置退避唤醒；修复 `desktop/main.go` 启动失败与全状态托盘图标/tooltip/菜单同步，附单测 `netwatch_test.go`）
- **适用版本线**：`ui-v*`（Desktop GUI / Headless WebUI）
- **复现场景**：
  - 笔记本开启 `ipgw-gui` 开机自启，但开机时不自动连 Wi-Fi（处于无网状态）；
  - 此时应用内显示 `探测异常 (network request failed)`，托盘图标为灰色、悬停提示为 `IPGW-Meta · 检测中`；
  - 随后用户手动连接 Wi-Fi（例如已认证过校园网的路由器），托盘仍长时间保持灰色且提示「检测中」，应用内状态不自动更新，必须手动进软件点击「刷新状态」才恢复在线显示。
- **根因分析**：
  1. **启动探测失败被静默吞掉，导致托盘文案卡死在「检测中」**：
     - `desktop/main.go` 初始设置托盘 tooltip 为 `IPGW-Meta · 检测中`、菜单为 `状态：检测中…`。
     - `ApplicationStarted` 回调只执行一次 `svc.Status`，无网返回错误时未发布任何事件，也未将托盘文案更新为「未连接/网络不可达」。
  2. **缺少网络接口/路由变更监听，叠加 KeepAlive 指数退避导致长达 5 分钟的盲区**：
     - `internal/webui/keepalive.go` 默认基础间隔 60s、最大退避 300s（1m → 2m → 4m → 5m）；开机断网连续失败几次后退避被拉长至 5 分钟。
     - 当前未监听系统网络变更（如 Windows `NotifyIpInterfaceChange` / `NotifyAddrChange` 或跨平台轻量网卡 IP/默认路由快照变化），连上 Wi-Fi 后既不会主动触发一次 `Status` 探测，也不会重置 KeepAlive 退避并立即唤醒（`TriggerNow`）。
  3. **托盘 `EventKeepAlive` 事件处理不完整**：
     - `desktop/main.go` 收到 `EventKeepAlive` 且处于 `reconnecting`（无告警、未在线）时未同步更新 tooltip/菜单；非默认路由规则恢复在线时仅换了绿色图标，未同步更新 tooltip 与菜单状态文字。
- **建议修复方案**：
  1. **增加网络变更感知器（Network Change Watcher）**：
     - 监听本机有效 IPv4 网卡集合/默认路由变化（Windows 可用原生 `iphlpapi` 回调或跨平台 3~5 秒轻量本地 `net.Interfaces()` 差分，零网络请求、近零开销，防抖 1~2 秒）。
     - 一旦检测到新网卡上线或 IPv4 变更：自动执行一次网关 `Status` 探测并广播 `EventStatus`，同时唤醒已启用的 KeepAlive worker（重置连续失败计数并 `TriggerNow()`）。
  2. **修复托盘状态机与文案同步**：
     - 启动探测或 KeepAlive 探测返回网络错误时，将托盘 tooltip/菜单明确更新为 `网络不可达 / 等待网络恢复`（而非误导性的「检测中」）。
     - 补全 `EventKeepAlive` 在各状态（在线 / 重连中 / 网络异常 / 已暂停）下的图标、tooltip 与菜单文案一致性。
  3. **前端状态卡片同步**：
     - 当后端广播网络恢复后的 `EventStatus` / `EventKeepAlive` 时，确认前端概览页 SSE 自动清除先前的 `探测异常 (network request failed)` 横幅并刷新在线信息。
- **备注**：日常笔记本开机自启高频痛点，建议在下次 `ui-v*` 版本优先一并修复。

---

### `BL-003` 桌面 GUI 自动更新重启后仍静默缩在托盘，应主动展示主界面

- **状态**：`已处理`（`desktop/main.go` 新增 `--show` 参数覆盖一次 `silent_start` / `--minimized`，`internal/webui/selfupdate.go` 在桌面端自更新重启时统一携带 `--show`（macOS `.app` 走 `open -n <appBundle> --args --show`），无头 `ipgw-web` 保持无参数不变，附跨平台单测 `selfupdate_launch_test.go` 与 `desktop/main_test.go`）
- **适用版本线**：`ui-v*`（Desktop GUI）
- **背景**：用户通常在应用主界面中主动触发检查更新与应用升级；若此前开启了开机静默启动（`silent_start`），更新重启后窗口隐藏在系统托盘，缺少直观完成反馈。

---

### `BL-004` 桌面 GUI 自动更新重启后展示最近版本的更新日志摘要

- **状态**：`待处理`
- **适用版本线**：`ui-v*`（Desktop GUI）
- **需求描述**：在 `BL-003`（自动更新重启后主动打开主界面）的基础上，首次以更新后新版本启动主界面时，自动弹出或展示一个轻量“更新完成 / What's New”弹窗，呈现最近几个版本的更新日志摘要。
- **备注**：待后续 `ui-v*` 版本规划一并实现。
