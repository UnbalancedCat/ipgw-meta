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
| `BL-001` | `已处理` | `ui-v*`（GUI / WebUI / Docker） | 中 | 内置协议内核版本 `coreVersion` 硬编码导致版本显示错位，改为内核版本单一来源 | 2026-12-04 |
| `BL-002` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 高 | 开机断网后手动连 Wi-Fi，托盘长期卡在「检测中」且无法即时感知网络恢复 | 2026-12-05 |
| `BL-003` | `已处理` | `ui-v*`（Desktop GUI） | 中 | 桌面 GUI 自动更新重启后仍沿用静默启动缩在托盘，改为重启后主动展示主界面 | 2026-12-05 |
| `BL-004` | `已处理` | `ui-v*`（Desktop GUI） | 低 | 桌面 GUI 自动更新重启打开主界面后，自动弹出展示最近几个版本的更新日志摘要 | 2026-12-05 |
| `BL-005` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 高 | 区分本机无网络与网关不可达状态，消除无网手动刷新报「探测异常」及旧在线状态残留 | 2026-12-06 |
| `BL-006` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 低 | 账号配置页「保存配置」按钮宽屏下对齐最右侧，统一表单底部操作位 | 2026-12-06 |
| `BL-007` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 中 | 账号配置页补充字段标签 Label、精简 placeholder 并在底部提供动态托管方式说明区 | 2026-12-06 |
| `BL-008` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 中 | 账号配置页出站 IPv4 绑定改为默认全宽下拉（「默认路由」），仅选自定义时展开右侧输入框 | 2026-12-06 |
| `BL-009` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 中 | 首页操作区拆分为「托管与注销」与「临时登录」两行左对齐，统一「Key 登录」为临时弹窗 | 2026-12-06 |
| `BL-010` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 中 | 首页「注销」升级为下拉选择（默认路由 + 本机各网卡），新增「全部注销」按钮（本机全网卡） | 2026-12-06 |
| `BL-011` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 中 | 注销与全部注销增加二次确认弹窗与「不再提醒」勾选，并在设置页提供统一开关恢复 | 2026-12-06 |
| `BL-012` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 低 | 网络网卡页首次进入时自动执行一次网卡枚举与网关状态扫描 | 2026-12-06 |
| `BL-013` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 中 | 自动重连页拆分为独立规则列表卡片，通过右上角「+ 添加规则」弹窗新建规则 | 2026-12-06 |
| `BL-014` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 中 | 自动重连规则与账号配置支持编辑（不回显已存密码，可修改其余参数或重设密码） | 2026-12-06 |
| `BL-015` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 中 | 升级后「已更新至新版本」弹窗在托盘小面板误弹且窄容器下版本号折行、正文可见区过小 | 2026-12-07 |
| `BL-016` | `已处理` | `ui-v*`（Linux Desktop GUI） | 低 | 托盘快控方式移入高级设置并统一下拉样式 | 2026-12-09 |
| `BL-017` | `待处理` | CLI | 低 | 评估 Profile 迁移支持选项在文件路径之前 | 2026-12-15 |
| `BL-018` | `待处理` | UI | 低 | 清理旧账单前端调用与重复测试，拆分大组件和构建分块 | 2026-12-15 |
| `BL-019` | `待处理` | UI / SDK | 低 | 评估 WebUI 独立模块和按账号读取历史的性能收益 | 2026-12-15 |
| `BL-020` | `搁置` | CLI | 低 | 评估 TLS / HTTP 阶段合成地址提示和多目标只读诊断 | 2026-12-15 |
| `BL-021` | `搁置` | UI | 低 | 评估 Gateway Key 自动重连的独立授权和交互 | 2026-12-15 |
| `BL-022` | `进行中` | `v1.x / ui-v*`（Windows） | 高 | Windows 首次启动的配置目录权限和三端并发写锁 | 2026-12-16 |
| `BL-023` | `已处理` | `v1.x / ui-v*`（SDK / WebUI） | 高 | `:8800` 单字母流量单位（如 `G`）与 ZIP 导入校验白名单不匹配导致真实导出包无法导入 | 2026-12-16 |
| `BL-024` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 中 | `.ip-menu` 下拉菜单禁用项缺少禁用态视觉区分且悬停仍高亮（如「导入 ZIP」） | 2026-12-16 |
| `BL-025` | `已处理` | `ui-v*`（WebUI） | 中 | 独立 WebUI「配置自动同步」弹窗未说明已有 `keyring` 配置受限于非 Windows 桌面环境 | 2026-12-16 |
| `BL-026` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 中 | 首次开启自动同步仅拉 5 页明细与全年热力图观感落差（补未拉全提示 + 可选首次全量拉取） | 2026-12-16 |
| `BL-027` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 中 | 新增账号配置「凭据用途」默认选 `CAS 密码` 并优化 `keyring`/`file` 引用与密码双留空提示 | 2026-12-16 |
| `BL-028` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 低 | 自动同步设置栏将 `每 - xx 小时 +` 置于配置下拉框之前，消除名称长度变化导致的控件位移 | 2026-12-16 |
| `BL-029` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 低 | 日期选择器 `.ip-calendar` 整体偏宽，单个日期格呈近 2:1 扁宽矩形 | 2026-12-16 |
| `BL-030` | `已处理` | `ui-v*`（Desktop GUI / WebUI） | 低 | 历史明细分页器 `上一页 1 / 30 下一页` 缺少固定最小宽度与等宽数字，翻页时「上一页」轻微位移 | 2026-12-16 |
| `BL-031` | `已处理` | CLI / UI | 中 | 凭据帮助、首次账号设置、默认接替与共享引用保护 | 2026-12-16 |
| `BL-032` | `已处理` | UI | 中 | 内置完整更新说明、首装引导及多窗口展示互斥 | 2026-12-16 |
| `BL-033` | `已处理` | UI | 高 | 普通可写安装目录被误判为不可原地更新 | 2026-12-16 |
| `BL-034` | `已处理` | UI | 低 | 配置目录尚未初始化时显示红色错误徽章 | 2026-12-16 |
| `BL-035` | `已处理` | UI | 低 | 历史筛选后总页数位数变化导致翻页按钮位移 | 2026-12-16 |

---

## 详细条目

### `BL-001` 内置协议内核版本 `coreVersion` 硬编码导致版本显示错位

- **状态**：`已处理`。内核版本收口至 `internal/webui/version.go` 并有版本单测。此前发布构建使用最近 CLI 标签进行注入。自 `ui-v0.1.15-beta` 起使用仓库声明的内核版本 `v1.8.1`，UI 只检查自身发布线。
- **适用版本线**：`ui-v*`（Desktop GUI / Headless WebUI / Docker）
- **现象**：
  - 在 `ui-v0.1.5-beta` 与 `v1.7.1` 基于同一提交（`115cb47`）发布后，GUI 的「版本与安全更新」卡片仍显示 `内置协议内核 (SDK / CLI) v1.7.0`，并亮起黄标 `内核新版 v1.7.1`。
  - 实际内置内核代码已是 `v1.7.1`（静态编译进同一 Go 二进制，无法脱离 UI 单独热更新），问题仅出在显示用的版本字符串未同步。
- **根因**：
  - 三处源码把 `coreVersion` 硬编码为 `"v1.7.0"`，且 CI 构建时 `-ldflags` 仅注入了 `main.version`，未注入 `coreVersion`：
    - `desktop/main.go`（`coreVersion = "v1.7.0"`）
    - `cmd/ipgw-web/main.go`（`coreVersion = "v1.7.0"`）
    - `internal/webui/server.go`（`opts.CoreVersion = "v1.7.0"`）
- **当时的修复方案**：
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

- **状态**：`已处理`（`UIState` 新增 `last_seen_version`，后端新增 `GET /api/v1/update/changelog` 与 `POST /api/v1/update/changelog/seen` 复用 HTTPS GitHub Releases 提取最近 5 个 `ui-v*` 版本摘要，首次安装静默记录不打扰、升级重启自动弹出 `WhatsNewModal`，并在设置页「版本与安全更新」提供「查看更新日志」手动入口，附单测 `phase7_test.go`）
- **适用版本线**：`ui-v*`（Desktop GUI）
- **需求描述**：在 `BL-003`（自动更新重启后主动打开主界面）的基础上，首次以更新后新版本启动主界面时，自动弹出或展示一个轻量“更新完成 / What's New”弹窗，呈现最近几个版本的更新日志摘要。
- **备注**：待后续 `ui-v*` 版本规划一并实现。

---

### `BL-005` 区分本机无网络与网关不可达状态，消除无网手动刷新报「探测异常」及旧在线状态残留

- **状态**：`已处理`（已新增 `StatusPayload` / `HasActiveLocalIPv4()` / `ExtractStatusPayload()`，`GET /api/v1/status`、`KeepAliveManager.handleNetworkChanged` 与桌面端托盘均区分 `local_network: "none"` 与网关不可达；前端首页精准展示「无网络连接 / 网关不可达」、非在线态清空旧流量/余额显示，附单测 `phase7_test.go`）
- **适用版本线**：`ui-v*`（Desktop GUI / WebUI）
- **现象与问题**：
  - `BL-002` 已解决网卡变化感知问题，但当本机**完全无活跃网络接口**时，在首页手动点击「刷新状态」仍会返回底层网络错误并弹出红色/黄色 `探测异常 (network request failed)` 提示，且不会清空先前的 `status` 与缓存流量/余额，导致界面同时出现“探测异常”横幅与“已在线”旧状态。
  - 当后端通过 SSE 推送 `network: "unreachable"` 且 `session: "unknown"` 时，前端状态徽章目前笼统显示为「未知」，未区分“本机无网络”与“非校园网/网关不可达”。
- **建议修复方案**：
  1. **本机前置无网判定**：在状态探测入口（`GET /api/v1/status` 与 `NetworkWatcher`）先通过本地活跃非回环 IPv4 网卡检查，若无任何活跃接口，直接返回结构化“无网络连接”状态（而非报错），不触发异常横幅。
  2. **区分展示语义**：前端徽章与托盘文案明确区分「无网络连接」「非校园网 / 网关不可达」「离线」「已在线」，避免笼统显示「未知」。
  3. **清理过期在线状态**：探测确认无网络、网关不可达或刷新失败时，同步清理首页旧的在线状态徽章与账号/IP/缓存摘要展示，避免状态分裂。

---

### `BL-006` 账号配置页「保存配置」按钮宽屏下对齐最右侧，统一表单底部操作位

- **状态**：`已处理`（账号配置页表单底部操作栏已跨满两列 `md:col-span-2`，宽/窄屏下「保存配置」均稳定靠最右侧对齐）
- **适用版本线**：`ui-v*`（Desktop GUI / WebUI）
- **现象**：宽屏（`md:` 及以上）下「新增 / 更新 Profile 引用」表单采用 2 列网格，底部「设为默认 Profile」复选框与「保存配置」按钮所在的 `div` 未跨满两列（缺少 `md:col-span-2`），导致「保存配置」停留在表单中间，与窄屏单列（按钮在最右侧）及自动重连页的对齐风格不一致。
- **建议修复方案**：将表单底部操作栏容器调整为跨两列（`md:col-span-2`），使「设为默认 Profile」靠左、「保存配置」在宽/窄屏下均稳定靠最右侧对齐。

---

### `BL-007` 账号配置页补充字段标签 Label、精简 placeholder 并在底部提供动态托管方式说明区

- **状态**：`已处理`（已为账号配置页新增与编辑表单补充简短字段 Label、精简 placeholder，并在表单底部提供随 `keyring` / `file` / `env` / `prompt` 动态变化的说明提示区 `providerHelpText`）
- **适用版本线**：`ui-v*`（Desktop GUI / WebUI）
- **现象**：账号配置页当前将较长的说明文字直接写入输入框 `placeholder`（如密钥写入说明、IPv4 绑定提示等），在双列布局或中等窗口宽度下文字被截断无法看全。
- **已确认设计方案**：
  1. 为每个表单字段上方补充简短清晰的字段标签（Label），并将输入框 `placeholder` 精简为短示例/短提示。
  2. 在卡片底部增加一个**随所选凭据托管方式（`keyring` / `file` / `env`）动态变化**的说明提示区，集中解释当前托管方式的零明文存储位置、权限与适用环境（桌面 / Docker / NAS）。

---

### `BL-008` 账号配置页出站 IPv4 绑定改为默认全宽下拉（「默认路由」），仅选自定义时展开右侧输入框

- **状态**：`已处理`（已抽离 `BindIPField.tsx` 组件，默认全宽下拉展示「默认路由（不绑定）」，仅选中「自定义 IPv4…」时收缩至左侧并展开右侧输入框，新增表单与编辑弹窗共用）
- **适用版本线**：`ui-v*`（Desktop GUI / WebUI）
- **现象**：当前「绑定出站 IPv4」由左侧较窄的文本输入框 + 右侧「不绑定」下拉框固定并排组成，默认无需手填时输入框占位且提示词易截断。
- **已确认设计方案**：
  1. 默认状态下仅展示一个**全宽下拉框**，默认选中「默认路由（不绑定）」；下拉项包括：`默认路由（不绑定）`、枚举到的各本机网卡、`自定义 IPv4…`。
  2. 当且仅当用户选择「自定义 IPv4…」时，下拉框收缩至左侧，右侧平滑展开 IPv4 输入框供手动填写；切回「默认路由」或具体网卡时收起输入框，下拉框恢复全宽。

---

### `BL-009` 首页操作区拆分为「托管与注销」与「临时登录」两行左对齐，统一「Key 登录」为临时弹窗

- **状态**：`已处理`（首页操作区已重构为两行左对齐：第一行「目标配置 + 托管登录 + 注销 ▾ + 全部注销」，第二行「临时登录：账号密码 / Key 登录 / 扫码登录 / 短信登录」，四项均通过 `OneTimeLoginDialog` 独立收集临时目标学号，遵守 `PROTO-LOGIN-001`）
- **适用版本线**：`ui-v*`（Desktop GUI / WebUI）
- **背景**：扫码登录、短信登录等均无法长久记忆凭据，与可持久托管的 Profile 登录属于不同心智模型；当前所有按钮混排在同一行，层次不够清晰。
- **已确认设计方案**：
  1. 首页操作区拆分为两行，均**靠左对齐**：
     - **第一行（托管与注销）**：`目标配置` 下拉选择 + `托管登录` + `注销 ▾`（见 `BL-010`）+ `全部注销`（见 `BL-010`）。
     - **第二行（临时登录）**：`账号密码`（原临时登录密码模式）+ `Key 登录` + `扫码登录` + `短信登录`。
  2. 第二行的「Key 登录」改为打开临时输入弹窗（学号 + Key，不依赖上方目标配置），与账号密码 / 扫码 / 短信彻底统一为一次性临时登录入口。

---

### `BL-010` 首页「注销」升级为下拉选择（默认路由 + 本机各网卡），新增「全部注销」按钮（本机全网卡）

- **状态**：`已处理`（首页已升级为「注销 ▾」下拉菜单 + 「全部注销」按钮，后端新增聚合接口 `POST /api/v1/logout/all` 逐一注销本机活跃 IPv4 网卡并广播最新状态，附单测 `phase7_test.go`）
- **适用版本线**：`ui-v*`（Desktop GUI / WebUI）
- **背景**：当前首页单一的「注销」按钮未明确提示注销对象是默认路由还是特定网卡，多网卡环境下容易误判。
- **已确认设计方案与术语约定**：
  1. **「注销 ▾」下拉菜单按钮**：点击后展开选项列表，包含 `默认路由` 与所有枚举到的本机网卡，点击具体项后执行该目标的网关注销。
  2. **「全部注销」按钮**：紧跟在「注销 ▾」之后，用于逐一对**本机全部 IPv4 网卡（含默认路由）**执行网关注销。
  3. **术语区分**：明确将「**全部注销**」定义为**本机全部网卡注销**；将「**全部下线**」保留用于**自助服务踢掉账号名下全部在线设备会话**（如手机、平板、其他电脑），避免首页操作产生语义混淆。

---

### `BL-011` 注销与全部注销增加二次确认弹窗与「不再提醒」勾选，并在设置页提供统一开关恢复

- **状态**：`已处理`（`Preferences` 新增后端持久化字段 `confirm_before_logout` 默认 `true`，`ConfirmDialog` 支持「不再提醒」复选框并在勾选确认后自动保存偏好，设置页「通用偏好」已增加统一恢复开关，附单测 `phase7_test.go`）
- **适用版本线**：`ui-v*`（Desktop GUI / WebUI）
- **需求描述**：防止在首页误触导致意外断网，为「注销」和「全部注销」增加二次确认机制。
- **已确认设计方案**：
  1. 点击「注销 ▾」中的任意目标或点击「全部注销」时，弹出二次确认弹窗，明确告知即将注销的目标范围，并在弹窗内提供「**不再提醒**」勾选项。
  2. 「注销」与「全部注销」**共用一个确认开关**（如「注销 / 全部注销前二次确认」），状态持久化至后端 `preferences`（跨窗口/重启保留）。
  3. 在「设置与安全」页提供对应开关，方便用户在勾选「不再提醒」后随时重新开启二次确认。

---

### `BL-012` 网络网卡页首次进入时自动执行一次网卡枚举与网关状态扫描

- **状态**：`已处理`（`web/src/App.tsx` 通过 `networkAutoScannedRef` 在应用单次运行周期内首次切换到「网络网卡」页时静默触发一次全网卡枚举与网关状态扫描，后续切回保留缓存结果）
- **适用版本线**：`ui-v*`（Desktop GUI / WebUI）
- **背景**：当前切到「网络网卡」页时默认显示「未扫描」，需手动点击「扫描全部网卡」才能看到各网卡网关在线状态。由于网卡枚举为纯本机查询、网关状态探测仅为本地轻量 `srun_portal_status` 只读查询（无登录/自助服务风控风险），首次进入自动加载体验更佳。
- **已确认设计方案**：应用单次运行生命周期内，用户**首次切换到「网络网卡」页**时自动触发一次网卡枚举与全网卡网关状态扫描；后续切换 Tab 返回时保留已有结果，需要更新时再手动点击刷新/扫描按钮。

---

### `BL-013` 自动重连页拆分为独立规则列表卡片，通过右上角「+ 添加规则」弹窗新建规则

- **状态**：`已处理`（自动重连页规则列表已独占卡片，移除底部常驻表单，右上角通过「添加规则」按钮触发 `KeepAliveRuleDialog` 弹窗新建）
- **适用版本线**：`ui-v*`（Desktop GUI / WebUI）
- **背景**：当前自动重连页将已建规则列表与「添加自动重连规则」表单放在同一张卡片中，规则增多后新增表单会被挤到页面最底部，操作不便。
- **已确认设计方案**：
  1. 已创建的自动重连规则列表独占卡片展示，结构更清晰。
  2. 移除页面底部的常驻新建表单，在卡片右上角提供「`+ 添加规则`」按钮，点击弹出 Modal 表单完成规则创建（与 `BL-014` 的规则编辑复用同一个弹窗组件）。

---

### `BL-014` 自动重连规则与账号配置支持编辑（不回显已存密码，可修改其余参数或重设密码）

- **状态**：`已处理`（自动重连规则通过 `KeepAliveRuleDialog` 复用弹窗原地编辑参数；已保存账号配置新增「编辑」按钮弹出 `ProfileEditDialog`，配置名只读、不回显已存密码，可修改其余参数或录入新密码覆盖托管存储，附单测 `phase7_test.go`）
- **适用版本线**：`ui-v*`（Desktop GUI / WebUI）
- **背景**：当前已创建的自动重连规则仅支持启停、探测与删除，已保存的账号配置（Profile）仅支持设为默认与删除，修改参数需要手动覆盖或重建。
- **已确认设计方案**：
  1. **自动重连规则编辑**：每条规则增加「编辑」按钮，复用 `BL-013` 的规则弹窗，支持修改规则备注名、绑定网卡/默认路由、目标 Profile、检测间隔与自动切换账号开关。
  2. **账号配置（Profile）编辑**：每条已保存的 Profile 增加「编辑」按钮，打开编辑视图/弹窗，**严禁回显已保存的旧密码**，允许修改学号/工号、凭据托管方式、引用名、绑定出站 IPv4、默认标记，或按需录入新密码覆盖写入钥匙串/受限文件。

---

### `BL-015` 升级后「已更新至新版本」弹窗在托盘小面板误弹且窄容器下版本号折行、正文可见区过小

- **状态**：`已处理`（`web/src/App.tsx` 已在托盘视图分支 `isTrayRoute` 跳过 `api.getChangelog(true)` 自动拉取并移除 `<WhatsNewModal />` 渲染；`web/src/components/WhatsNewModal.tsx` 已为版本号/徽章/日期增加 `whitespace-nowrap shrink-0`、标题行 `flex-wrap` 与窄屏头部紧凑内边距）
- **适用版本线**：`ui-v*`（Desktop GUI / WebUI）
- **现象**：
  - 桌面端更新重启后，若打开系统托盘快控小面板（`?view=tray`，窗口尺寸极小），小面板也会渲染并自动弹出 `WhatsNewModal`，导致弹窗被压扁，更新正文几乎只露出标题「本次更新」；
  - 在窄容器（托盘小面板或极窄手机屏）下，版本标题行中的 `rel.tag_name`（如 `ui-v0.1.8-beta`）未设置 `whitespace-nowrap` 且标题行未合理 `flex-wrap`，导致版本号在连字符处被折成 3 行（`ui-` / `v0.1.8-` / `beta`），`详情 ↗` 也被挤到下一行。
- **建议修复方案**：
  1. **托盘小面板禁止触发 `WhatsNewModal`**：在 `App.tsx` 的托盘视图分支（`isTrayView`）跳过 `api.getChangelog(true)` 自动检查与 `WhatsNewModal` 渲染，仅在主窗口/常规 WebUI 弹出。
  2. **修复窄屏版本标题行排版**：在 `WhatsNewModal.tsx` 中为版本号 `rel.tag_name` 增加 `whitespace-nowrap shrink-0`，左侧信息组允许 `flex-wrap`（徽章与日期自然换行不挤压版本号），并优化底部高度留白。
- **备注**：攒至下次 `ui-v*` 版本合并处理。

---

### `BL-016` 托盘快控方式移入高级设置并统一下拉样式

- **状态** `已处理`（「窗口与启动」新增「高级设置」弹窗，托盘快控方式复用「日志等级」的共享 `Select`，保留三档选项、默认值、生效方式和本机保存说明。）
- **适用版本线** `ui-v*`（Linux Desktop GUI）
- **现象** `ui-v0.1.12-beta` 的「窗口与启动」卡片直接显示「托盘快控方式」。该项使用原生 `<select>`，与同页「日志等级」的共享 `Select` 在暗色主题下样式不一致。
- **验收标准**
  1. 在「设置与安全 → 窗口与启动」增加「高级设置」入口，将「托盘快控方式」选择器从卡片移入弹窗。
  2. 托盘选项复用日志等级的共享 `Select`。保留三档选项、默认「自动」、当前生效方式和仅保存在本机的说明。
- **关联** [#64](https://github.com/UnbalancedCat/ipgw-meta/issues/64) · [#66](https://github.com/UnbalancedCat/ipgw-meta/pull/66)

### `BL-017` Profile 迁移参数顺序

当前要求先提供文件路径。若支持两种顺序，需一并覆盖冲突选项、重复凭据映射和带连字符的文件名。

### `BL-018` 账单前端与资源体积

核对旧账单接口的生产调用方后再清理前端遗留代码，保留已公开的后端兼容接口。按功能拆分大组件和构建产物，复测首屏、离线资源、缩放和交互状态。

### `BL-019` 历史存储与模块拆分

评估按账号读取、减少重复数据库连接的收益，保留跨进程一致性。评估将 WebUI 的 SQLite 依赖移至独立模块对下游 SDK、桌面和发布流程的影响。

### `BL-020` 扩展网关诊断

当前只有 TCP 阶段失败才给出疑似合成地址提示。先评估真实网络中的误报和额外请求成本，再决定是否扩展提示与探测范围。

### `BL-021` 网关 Key 自动重连

本轮 UI 自动重连只允许使用密码。后续按认证方式分别设计规则与换号确认，保留 Key 不能用于账单同步的边界。

---

### `BL-022` Windows 首次启动的配置目录权限和三端并发写锁

- **状态**　`进行中`，发布阻断。保留第一轮的只读探测和目录初始化修复，撤回并发验收通过的结论。
- **适用版本线**　`v1.x / ui-v*`（Windows GUI、WebUI、CLI）
- **重开依据**　`3cc0bdcc` 上，另一台 Windows 机器独立初始化各通过 5/5，并发 4/5。本机独立各 100/100，并发 98/100。预置仅当前用户可用的继承旧锁时，并发仅 279/300。失败来自 CLI 写入时校验 `config.yaml.lock`，与第一轮配置目录异常分开验收。
- **并发原因**　新锁创建后才设置受保护的 DACL，同时其他写入会重设父目录上可继承的权限。只调整新锁无法覆盖遗留锁。
- **本轮修复**　独占配置锁与共享锁复用创建时的用户所有权和受保护 DACL。合规旧锁在原句柄上修复并复查。异常权限、重解析点及多硬链接拒绝使用。配置、WebUI 设置、迁移文件和 `.lkg` 写入只验证已有 Windows 目录，不重复下发可继承权限。保留 Unix 权限处理。
- **本机回归**　Windows amd64、Go 1.27.0，基于 `3cc0bdcc` 的修复工作树。三入口单独各 100/100。全新目录和合法旧锁两组同进程并发，普通及 `-race` 各 500/500。三子进程同时初始化，两组各 100/100。模拟网关下的首次查询、保存与重读通过。
- **联合回归**　根模块与桌面模块的测试、`-race` 和 `go vet` 通过。`make all`、Windows GUI 构建及 Windows、Linux、macOS 各 amd64／arm64 WebUI 交叉构建通过。清单脚本在 PowerShell 7 完成全部轮次，Windows PowerShell 5.1 每组试跑 2 轮。
- **限制**　拒绝硬链接、目录联接、过宽权限和已有异常目录的测试通过。本机无文件符号链接创建权限，锁文件符号链接用例跳过，须在具备条件的 Windows 环境补测。
- **异机验收**　`live_unverified`。按[Windows 并发初始化清单](../operations/cli-dev-testing.md#bl-022-windows-并发初始化)复测同一候选，分别记录子进程与三端实机结果。验收通过后再关闭。

#### 第一轮目录问题（历史记录）

- **实测环境**：`cli-dev`（`1728e819`），Windows 11，Go `1.27.0`，Node `v20.14.0`
- **现象与复现流程（脱敏）**：
  1. 在 Windows 上指定一个尚不存在的全新隔离配置目录，直接启动桌面端（等价于全新 Windows 用户首次双击打开 `ipgw-gui.exe`，`%APPDATA%\ipgw-meta` 尚未创建）：
     ```powershell
     $guiDir = Join-Path ([IO.Path]::GetTempPath()) ("ipgw-gui-" + [guid]::NewGuid().ToString("N"))
     $guiCfg = Join-Path $guiDir "cfg\config.yaml"
     & .\build\cli-dev\ipgw-gui.exe --config $guiCfg --show
     ```
  2. 窗口打开后，首页状态立即显示红色「探测异常」与黄色告警横幅：`open config: config directory DACL is inherited; require a protected DACL`。
  3. 点击「刷新状态」或尝试在界面内新建账号配置均无法恢复。
  4. **对比对照**：若先通过 CLI 运行 `ipgw-meta.exe --config $guiCfg profile add ...` 让 `config.Store` 率先以受保护 DACL 建好 `cfg\` 目录，再启动 `ipgw-gui.exe`，则一切正常。
- **根因定位**：
  1. **首要触发点**：前端首屏加载时并发请求 `GET /api/v1/system/info` 与 `GET /api/v1/status`。[`internal/webui/handlers_phase6.go`](../../internal/webui/handlers_phase6.go) 中的 `handleSystemInfo`（L106）调用 `checkDirWritable(configDir)`（L56–L71），在 `configDir` 尚不存在时直接执行裸 `os.MkdirAll(dir, 0o700)`（L60）。
  2. Windows 下 `os.MkdirAll` 忽略 Unix 权限位 `0o700`，创建出的 `cfg\` 带有继承 DACL（`SE_DACL_PROTECTED == 0`），且未调用 `config.RestrictPrivateDirectory`。
  3. 随后的 `store.Load()` / `ensureWindowsStoreDirectory`（[`internal/config/store_private_windows.go`](../../internal/config/store_private_windows.go) L61–L116）见 `cfg\` 已存在（`created == false`），既不会补加受保护 DACL，又因 `validateWindowsStoreDirectoryDACL` 拒绝继承 DACL 而永久报错。
  4. **排查出的另外 3 处同类隐患**（在全新 Windows 配置目录下同样可能以裸 `os.MkdirAll` 建出无保护父目录）：
     - `internal/webui/handlers_phase6.go`（L150，`handleDesktopOpenPath`）
     - `internal/webui/logger.go`（L139、L264，创建 `<configDir>\logs` 时连带创建无保护 `<configDir>`）
     - `internal/webui/webconfig.go`（L236，`SaveWebConfig`）
     - *（对比：`internal/webui/history_db.go` L98–L107 已显式调用 `config.RestrictPrivateDirectory(dir)`。）*
- **第一轮处理**　只读探测不创建目录。需要写入时，在创建系统调用中设置私有权限。已有异常目录拒绝写入，并提供[恢复指引](../reference/webui.md#windows-目录恢复)。
- **入口回归**　`TestColdConfigDesktopFirstProfile` 从不存在的目录创建桌面服务，使用模拟网关依次请求 `GET /api/v1/system/info`、`GET /api/v1/status`、`POST /api/v1/profiles`，再读取首次保存的测试配置。

---

### `BL-023` `:8800` 单字母流量单位（如 `G`）与 ZIP 导入校验白名单不匹配导致真实导出包无法导入

- **状态**　`已处理`。规范旧库及 ZIP 流量单位并保护原始数值。内部验证 `1.9.3 / 0.1.20-beta`，异机验收 `live_unverified`。
- **适用版本线**：`v1.x / ui-v*`（SDK / WebUI）
- **实测环境**：`cli-dev`（`1728e819`），Windows 11，独立 `ipgw-web.exe`，真实校园网 `:8800` 自助服务数据
- **现象与复现流程（脱敏）**：
  1. 用 CLI 初始化全新隔离配置 `<TEMP_DIR>\cfg\config.yaml`，添加使用受限文件（`file`）凭据的测试账号 `<TEST_USER>`，启动 `ipgw-web.exe --config <TEMP_DIR>\cfg\config.yaml --listen 127.0.0.1:19238`。
  2. 在浏览器并排打开标签页 A 与标签页 B，将凭据用途设为 `CAS 密码`，确认「设置与安全 → 账单与历史」中「持久保存」保持关闭（`0 / 5`）。
  3. 仅在标签页 A 进入「套餐与账单」，点击「刷新最新」拉取「上网明细与每日流量」（同步过程中后端会先采集并写入一条 `:8800` 套餐快照 `snapshots`）。验证标签页 B 看不到标签页 A 的临时记录（多窗口隔离通过）。
  4. 仅在标签页 B 进入「结算账单」，点击「刷新最新」拉取「结算账单」（同样附带一条 `:8800` 套餐快照）。验证双窗口互不串数据。
  5. 在标签页 A 与标签页 B 分别通过「管理数据 → 导出 ZIP」导出 `A.zip` 与 `B.zip`（均成功）。刷新标签页 B 验证未开启保存时临时数据不落盘（通过）。
  6. 在标签页 A 开启「持久保存（全部 5 项）」并点击「应用更改」，确认本窗口临时记录被纳入本地库。
  7. 在标签页 A 点击「管理数据 → 导入 ZIP」，先后选择刚刚导出的 `A.zip` 与 `B.zip`：
     - **预期**：`A.zip` 预览显示新增 0 条、全部识别为重复；`B.zip` 预览显示增量新增结算账单条数。
     - **实际**：导入 `A.zip` 与 `B.zip` **均立即报错** `请检查账号、数据类型、保存设置或同步来源`（HTTP 400 `invalid_argument`）。
- **根因定位**：
  1. 东北大学 `:8800/home` 实际返回的套餐已用流量使用单字母单位（如 `12.34G`，亦见 [`internal/dashboard/dashboard_test.go`](../../internal/dashboard/dashboard_test.go) L27 夹具）。
  2. [`internal/dashboard/home.go`](../../internal/dashboard/home.go)（L23、L218–L228）中的 `trafficValueRE` 允许 `|b|bytes?|k|kb|kib|m|mb|mib|g|gb|gib|t|tb|tib`，并将正则捕获组 `parts[2]` 原样赋给 `PackageInfo.TrafficUnit` → [`traffic_snapshot.go`](../../traffic_snapshot.go) L49 `ipgw.TrafficSnapshot.DisplayUnit` → [`internal/webui/history_records.go`](../../internal/webui/history_records.go) L162 `historyRow.Unit`，原样导出至 `records.ndjson`。
  3. [`internal/webui/history_transfer.go`](../../internal/webui/history_transfer.go)（L297–L301）中的 `validTransferFields` 对 `snapshots` 仅允许 `"", "B", "KB", "MB", "GB", "TB", "KIB", "MIB", "GIB", "TIB"`，**遗漏了 `"K" / "M" / "G" / "T" / "BYTE" / "BYTES"`**。
  4. 因此所有包含真实 `:8800` 套餐快照的导出 ZIP 在导入校验阶段 100% 返回 `errParams`（既有自动化测试仅使用合成 `"GB"` 或 `""`，未能命中）。
- **可能的解决方法**：
  - **方案 A（源头规范化）**：在 `internal/dashboard/home.go` 解析时即把 `TrafficUnit` 规范化为统一标准集合（`"" / "b" / "byte" / "bytes" → "B"`、`k / kb → "KB"`、`m / mb → "MB"`、`g / gb → "GB"`、`t / tb → "TB"`、`kib → "KiB"`、`mib → "MiB"`、`gib → "GiB"`、`tib → "TiB"`），并让 `history_transfer.go` 复用同一套标准单位集合校验。需同步核查并更新公开 SDK `ipgw.TrafficSnapshot.DisplayUnit` 的相关单测与参考文档。
  - **方案 B（仅放宽导入白名单）**：保持抓取侧原始单位不变，将 `validTransferFields` 白名单补齐为与 `trafficValueRE` 一致（增加 `K/M/G/T/BYTE/BYTES`）。
  - **方案 C（源头规范化 + 导入向后兼容）**：源头按方案 A 规范化，同时评估 `validTransferFields` 是否额外兼容单字母单位（可读取历史内测包）。
- **维护者期望的解决方法（仅供参考）**：
  - 鉴于带历史导入导出功能的版本尚未公开发布，倾向采用**方案 A（源头规范化）**，同时在实现时确认 `ipgw.TrafficSnapshot.DisplayUnit` 的文档、单测与导入校验保持单一来源对齐。
- **后续验证要点**：
  - 补充使用真实 `:8800` 单字母格式（如 `12.34G`、`512M`、`1024K`）的端到端测试：`ParseHome` → `TrafficSnapshot` → `packageRow` → 导出 ZIP → 导入预览与去重提交；并复测 1.8.4 多窗口导出 `A.zip`/`B.zip` 互相导入。

---

### `BL-024` `.ip-menu` 下拉菜单禁用项缺少禁用态视觉区分且悬停仍高亮（如「导入 ZIP」）

- **状态**　`已处理`。统一菜单禁用样式。内部验证 `1.9.3 / 0.1.20-beta`，异机验收 `live_unverified`。
- **适用版本线**：`ui-v*`（Desktop GUI / WebUI）
- **实测环境**：`cli-dev`（`1728e819`），Windows 独立 WebUI（暗色主题）
- **现象与复现流程**：
  1. 进入「设置与安全 → 账单与历史」，保持「持久保存」为关闭状态（`0 / 5`），点击「管理数据」展开下拉菜单。
  2. 「导入 ZIP」（`disabled={!saved || remote}`）实际不可点击，但文字亮度与「导出 ZIP」完全一致，鼠标移入仍显示手型指针（`cursor: pointer`）且背景高亮，无法直观判断已禁用。
- **根因定位**：
  - `web/src/components/Overlays.tsx` 将 `.ip-menu` 弹层通过 Portal 渲染至 `document.body` 下，脱离了 `.vault` 容器作用域，导致 [`web/src/components/history.css`](../../web/src/components/history.css)（L29–L32）的 `.vault button:disabled { cursor: default; opacity: 0.48; }` 规则不生效。
  - [`web/src/components/overlays.css`](../../web/src/components/overlays.css)（L51–L63）对 `.ip-menu > button` 无条件设置 `cursor: pointer`，且 `.ip-menu > button:hover` 未限定 `:enabled`。
- **可能的解决方法**：
  - 在 `web/src/components/overlays.css` 中：
    1. 为 `.ip-menu > button:disabled` 补充符合暗/亮双主题风格的禁用态样式（如 `opacity: 0.42;` 或柔和 muted 文字色 + `cursor: not-allowed;` / `default`）；
    2. 将悬停规则收紧为 `.ip-menu > button:enabled:hover`，防止禁用项在悬停时高亮。
- **维护者期望的解决方法（仅供参考）**：
  - 视觉上需明显看出不可点击（而非纯硬编码灰块，需与现有暗/亮主题风格统一），同时取消禁用项的悬停高亮与可点手型光标。

---

### `BL-025` 独立 WebUI「配置自动同步」弹窗未说明已有 `keyring` 配置受限于非 Windows 桌面环境

- **状态**　`已处理`。明确钥匙串同步的运行端限制及替代入口。内部验证 `1.9.3 / 0.1.20-beta`，异机验收 `live_unverified`。
- **适用版本线**：`ui-v*`（WebUI）
- **实测环境**：`cli-dev`（`1728e819`），Windows 独立 `ipgw-web.exe`
- **现象与复现流程（脱敏）**：
  1. 在独立 `ipgw-web.exe` 中为测试账号 `<TEST_USER>` 创建了一个用途为 `CAS 密码` 的 `keyring（系统钥匙串）` Profile。
  2. 进入「设置与安全 → 账单与历史」，点击「配置同步来源」。
  3. 弹出的「配置自动同步」弹窗仅显示：`账号 <TEST_USER> 暂无可在后台使用的配置。请添加使用环境变量或受限文件的 CAS 密码配置，网关 Key 无法用于自助服务。`
  4. 虽然背后卡片正文（被弹窗遮罩盖住的位置）实际写有「此环境无法在后台静默读取钥匙串」，但弹窗内未提及已有 `keyring` 配置为何被排除，用户容易误解为刚建好的 `keyring` 配置没有生效。
- **根因定位**：
  - [`web/src/components/HistorySettings.tsx`](../../web/src/components/HistorySettings.tsx) 卡片正文（L490–L492）判断了 `!keyringSync && accountProfiles.some((v) => v.credential.provider === "keyring")`，但弹窗内容（L651–L660）未复用该条件分支，仅使用固定泛化文案。
- **可能的解决方法**：
  - 在「配置自动同步」弹窗中复用相同的 `keyring` 存在性判断：当 `!keyringSync` 且账号已有 `keyring` Profile 时，明确说明“当前为独立 WebUI 环境，无法在后台静默读取已有的系统钥匙串配置（仅 Windows 桌面端支持），如需在此处开启自动同步，请添加使用环境变量或受限文件的 CAS 密码配置，或改在 Windows 桌面端授权”。
- **维护者期望的解决方法（仅供参考）**：
  - 弹窗文案必须明确写出“因 `keyring` 在当前环境受限”的具体原因，再引导改用 `file`/`env` 或桌面端。

---

### `BL-026` 首次开启自动同步仅拉 5 页明细与全年热力图观感落差（补未拉全提示 + 可选首次全量拉取）

- **状态**　`已处理`。提供单次补齐、覆盖提示与手动继续。内部验证 `1.9.3 / 0.1.20-beta`，异机验收 `live_unverified`。
- **适用版本线**：`ui-v*`（Desktop GUI / WebUI）
- **实测环境**：`cli-dev`（`1728e819`），Windows Desktop GUI 与 WebUI，真实校园网账号
- **现象与复现流程（脱敏）**：
  1. 在设置中首次开启账号「自动同步」（触发首次增量校验）或在账单页点击「刷新最新」。
  2. 同步完成后，顶部「上网流量」热力图显示了整月（例如 12 月 1 日至当月当前日）的官方统计数据，但下方「上网明细」仅显示 50 条（`5 / 5` 到底），对高频重连账号仅覆盖最近 1–2 天，且列表附近没有任何“仅同步最近 5 页”的提示，容易被误判为分页截断或数据丢失。
  3. 手动点击右上角「拉取全部历史」后，可正常拉回全部 30 页（300 条）。
- **根因定位**：
  - 上方热力图的数据源 `ListDailyTraffic` 无分页，一次请求即拉回官网可见的全部自然日；
  - 下方列表的数据源 `ListUsageHistory` 按 10 条/页分页，[`internal/webui/history_sync.go`](../../internal/webui/history_sync.go)（L945）对非全量同步（`!p.Full`，含「刷新最新」及开启自动同步触发的首次增量校验）设有 `n >= 5`（最多 5 页 = 50 条）的保守上限以防触发 `:8800` 限流；
  - 前端 `HistoryCenter.tsx` 未在列表区展示 `coverage.complete === false` 时的未拉全提示，且「开启自动同步」弹窗也未提供首次全量拉取的可选项。
- **可能的解决方法**：
  - **方案 A（仅补清晰引导）**：保持首次自动同步为 5 页增量，在「开启自动同步」弹窗注明“首次仅增量拉取最近 5 页明细”，并在明细列表未覆盖完整历史（`!coverage.complete`）时显示提示与一键「拉取全部历史」入口。
  - **方案 B（引导 + 弹窗可选「首次拉取全部历史」）**：在方案 A 基础上，在「开启自动同步」弹窗增加一个**默认关闭**的勾选「首次同时拉取全部历史（记录较多时可能耗时数分钟）」，由用户显式勾选后首次走 `full=true`（仍受限流退避与断点续传保护）。
  - **方案 C（默认首次全量）**：首次开启自动同步直接默认 `full=true`（风险：老账号上百页时后台连翻易触发 `:8800` 限流）。
- **维护者期望的解决方法（仅供参考）**：
  - 倾向采用**方案 B**（默认保守 5 页防限流 + 弹窗提供默认关闭的「首次同时拉取全部历史」可选项 + 列表未拉全时展示温和引导）。

---

### `BL-027` 新增账号配置「凭据用途」默认选 `CAS 密码` 并优化 `keyring`/`file` 引用与密码双留空提示

- **状态**　`已处理`。分离新凭据与已有引用并修正默认用途和校验。内部验证 `1.9.3 / 0.1.20-beta`，异机验收 `live_unverified`。
- **适用版本线**：`ui-v*`（Desktop GUI / WebUI）
- **实测环境**：`cli-dev`（`1728e819`），Windows WebUI / Desktop GUI
- **现象与复现流程**：
  1. 在「账号配置」点击「新增账号配置」，`凭据用途（仅本机 UI）` 默认选中 `未声明`（仅从「添加同步配置」入口打开时才默认 `CAS 密码`）；下方密码输入框标签随之退化为模糊的 `凭据（可选）`，保存后绝大多数 CAS 密码用户仍需在首次查询/开启同步时再次声明用途。
  2. 选择 `keyring（系统钥匙串）` 时，`钥匙串引用名` 占位符写着「留空则在填新密码时自动生成」，右侧 `凭据（可选）` 占位符写着「可留空并使用现有引用」；若两栏均留空直接点击「保存配置」，浏览器原生气泡在「钥匙串引用名」上弹出 `请填写此字段`，与占位符字面意思冲突，不够直白。
- **根因定位**：
  - [`web/src/components/ProfileEditDialog.tsx`](../../web/src/components/ProfileEditDialog.tsx) L92 初始化 `setPurpose(syncUser ? "password" : "unknown")`，L173 切换托管方式时也会重置 `if (!syncUser) setPurpose("unknown")`。
  - L235 使用 `required={provider === "env" || !newSecret}` 直接依赖浏览器原生必填气泡，未给出“引用名与新凭据二者至少填一项”的明确表单校验提示。
- **可能的解决方法**：
  1. **默认值调整**：仅对 **UI 新建配置**（`!profile` 且 `provider !== "prompt"`）将 `purpose` 默认设为 `"password"`（`CAS 密码`），在非 `prompt` 托管方式间切换时保持所选用途不重置回 `"unknown"`；**编辑已有配置**（`profile !== null`）严格保留原有 `purposeOf(profile)`（即旧配置/CLI 导入配置仍保持 `未声明`），且继续显示「用途声明不会开启自动同步或自动重连」（完全遵守 ADR-0036，不自动开启任何后台任务）。同时下方输入框标签直接显示为 `CAS 密码（可选）`，使用 Gateway Key 的用户可一眼识别并切换。
  2. **表单双留空提示**：在 `handleSubmit` 中对 `keyring`/`file` 模式检查 `!reference.trim() && !newSecret`，以清晰的表单内提示（如「未填写新凭据时，请填写已有的钥匙串引用名 / 密钥文件路径」）替代矛盾的原生 `请填写此字段` 气泡。
- **维护者期望的解决方法（仅供参考）**：
  - 同意上述两项合并处理：新建默认选 `CAS 密码`（不碰旧配置安全边界），并优化双留空校验提示。

---

### `BL-028` 自动同步设置栏将 `每 - xx 小时 +` 置于配置下拉框之前，消除名称长度变化导致的控件位移

- **状态**　`已处理`。间隔步进器前置，长名称截断。内部验证 `1.9.3 / 0.1.20-beta`，异机验收 `live_unverified`。
- **适用版本线**：`ui-v*`（Desktop GUI / WebUI）
- **实测环境**：`cli-dev`（`1728e819`），Windows WebUI / Desktop GUI
- **现象**：在「设置与安全 → 账单与历史 → 自动同步」中，当前控件顺序为 `[同步配置下拉框（如 sample · 受限文件 · CAS 密码）]` → `[每 - 6 小时 +]` → `[应用同步设置]`。由于同步配置下拉框宽度随 Profile 名称长度动态变化，切换不同配置或不同账号时，右侧较短且固定宽度的 `每 - 6 小时 +` 步进器会跟着左右跳动。
- **根因定位**：[`web/src/components/HistorySettings.tsx`](../../web/src/components/HistorySettings.tsx) L446–L484 先渲染不定宽 `<Select>`，再渲染固定宽 `w-40` 的 `<NumberStepper>`。
- **可能的解决方法 & 维护者期望方向**：
  - 调换二者顺序，将固定紧凑宽度的 `每 [ - | xx 小时 | + ]` 放在左侧，配置下拉框放中间（配合 `min-w-0` 与文字截断），右侧仍为 `应用同步设置`（`ml-auto`），使固定控件位置保持稳定。

---

### `BL-029` 日期选择器 `.ip-calendar` 整体偏宽，单个日期格呈近 2:1 扁宽矩形

- **状态**　`已处理`。日期面板收窄至 21.5rem，日期按钮等宽高。内部验证 `1.9.3 / 0.1.20-beta`，异机验收 `live_unverified`。
- **适用版本线**：`ui-v*`（Desktop GUI / WebUI）
- **实测环境**：`cli-dev`（`1728e819`），Windows 桌面 WebUI / GUI
- **现象**：打开账单日期筛选器时，每个日期按钮横向拉得很宽，选中日期（如起始日/结束日高亮块）呈明显偏宽的圆角横条，视觉不够紧凑精致。
- **根因定位**：
  - [`web/src/components/overlays.css`](../../web/src/components/overlays.css)（L64–L73）将 `.ip-calendar` 宽度设为 `min(28rem, calc(100vw - 32px))`（约 `448px`），扣除内边距后 7 列平分导致每个日期格宽约 `60px`、高仅 `min-height: 2rem`（`32px`），宽高比接近 `2:1`（见 [`web/src/components/DatePicker.tsx`](../../web/src/components/DatePicker.tsx) L123–L141）。
- **可能的解决方法 & 维护者期望方向**：
  - 适当收窄 `.ip-calendar` 弹层宽度（例如 `20.5rem`–`22rem` 区间，需兼顾顶部快捷范围按钮与双日期输入卡片不换行挤压），或让 7 列日期格保持紧凑近正方形比例，同步核对区间连接带（`data-between="true"`）与键盘焦点圈视觉协调性。

---

### `BL-030` 历史明细分页器 `上一页 1 / 30 下一页` 缺少固定最小宽度与等宽数字，翻页时「上一页」轻微位移

- **状态**　`已处理`。按页数位数预留宽度并使用等宽数字。内部验证 `1.9.3 / 0.1.20-beta`，异机验收 `live_unverified`。
- **适用版本线**：`ui-v*`（Desktop GUI / WebUI）
- **实测环境**：`cli-dev`（`1728e819`），Windows Desktop GUI（300 条明细，`1 / 30` 分页）
- **现象**：在历史明细底部连续翻页（如 `1 / 30` → `8 / 30` → `10 / 30`）时，左侧「上一页」按钮会随页码字符宽度变化轻微左右移动。
- **根因定位**：
  - [`web/src/components/HistoryCenter.tsx`](../../web/src/components/HistoryCenter.tsx)（L621–L638）分页栏采用右对齐（`justify-end`，左侧每页条数 `mr-auto`），「下一页」钉死在最右侧，中间的 `<span>{page} / {pages}</span>` 既未启用 `tabular-nums`，也没有设置最小宽度约束。
- **可能的解决方法 & 维护者期望方向**：
  - 为页码 `<span>` 添加 `min-w-[9ch] text-center tabular-nums`（`999 / 999` 占 9 个等宽字符位，含斜杠两侧空格）：在三位数/三位数（`999 / 999`）范围内「上一页」按钮位置完全固定不抖动；当总页数或当前页超过三位数（如 `1000 / 1200`）时由 `min-w` 自动撑开，既不截断也不影响排版。


### `BL-031` 凭据帮助与首次设置

- **状态**　`已处理`。内部验证 `1.9.3 / 0.1.20-beta`。
- **结果**　固定官方帮助入口、账号命名与默认接替、凭据替换保护已接入。合成测试覆盖临时登录是否记住、默认接替及共享引用。无头浏览器验证空配置、在线账号主动选用、普通 WebUI 和桌面表单。真实系统浏览器及钥匙串交互为 `live_unverified`。

### `BL-032` 更新说明与多窗口展示

- **状态**　`已处理`。内部验证 `0.1.20-beta`。
- **结果**　正式说明与发布模板共用正文，首装单独引导。离线测试覆盖首次使用、已有数据、升级、回退、六窗口认领与写入失败。原生托盘、Mini 和真机升级为 `live_unverified`。

### `BL-033` 普通可写安装目录被误判为不可原地更新

- **状态**　`已处理`，内部版本 `ui-v0.1.20-beta`。
- **原因**　BL-022 收紧配置目录检查后，更新能力探测和 macOS 应用包替换前的复查也套用了私有配置目录要求。Windows 上普通可写的继承权限目录因此被标为 `install_dir_not_writable`。
- **修复**　[更新器](../../internal/webui/selfupdate.go)在已有安装目录中独立检查临时文件的创建、关闭和清理。配置、诊断及 WebUI 设置仍严格校验私有目录。两种检查都不创建缺失的目录、不修改现有权限。保留 Docker、系统包管理器、平台和安装布局限制。
- **验证**　Windows 普通目录中实测独立 WebUI，`9e51667f` 返回 `manual`，修复后返回 `in_place`。私有目录对照组始终允许原地更新。Windows 和 Linux 离线测试覆盖配置保护、缺失目录、临时文件清理及模拟应用包替换。macOS 原生替换和真实发布包更新为 `live_unverified`。

### `BL-034` 未初始化目录徽章

- **状态**　`已处理`，内部版本 `ui-v0.1.20-beta`。
- **修复与验证**　[目录徽章](../../web/src/components/ConfigDirectoryBadge.tsx)优先区分尚未初始化和权限异常。未初始化显示中性色，可写显示绿色，权限异常及不可写显示红色。组件测试覆盖旧接口未返回状态字段的情形，离线浏览器验证未初始化时不出现权限错误提示。

### `BL-035` 历史筛选后翻页按钮位移

- **状态**　`已处理`，内部版本 `ui-v0.1.20-beta`，接续 BL-030。
- **修复**　[历史明细](../../web/src/components/HistoryCenter.tsx)和流量对比共用分页控件。至少预留 `9ch`，超过三位数时按总页数扩宽。两个按钮和页码作为一组换行。
- **验证**　离线浏览器在宽度 320、360、390、1100 px 下切换 1、5、30、300、999 页，按钮横坐标不变。1000 页时预留 `11ch`，按钮仍同排。手机真机和高 DPI 复测为 `live_unverified`。

第三轮 [异机验收](../operations/cli-dev-testing.md)按同一候选提交复测。以上「已处理」表示内部修复完成，尚未公开发布。
