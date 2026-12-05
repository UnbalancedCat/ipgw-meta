# IPGW-Meta 官方网站架构与 Codex 协作手册

本文档定义 IPGW-Meta 官方网站（**`https://ipgw.unbalancedcat.cn`**）的仓库布局、信息架构、交互式软件模拟器契约、GitHub Pages 自定义域名部署方式，以及 **Antigravity（任务发布与审核验收）+ Codex CLI（`astra 6.2 中` 编码实现）** 的标准化协作流程。

---

## 1. 仓库位置与架构决策

- **存放位置**：同仓子目录 `site/`（不另建独立仓库，不使用手动 `gh-pages` 分支）。
- **核心理由**：
  1. 与 [`web/`](../../web/package.json)（真实桌面 GUI / WebUI 前端）共享同一套 Slate/Zinc 视觉规范与产品心智，便于交互模拟器与真实客户端演进保持同步。
  2. 与 [`docs/`](../README.md) 及双版本线（CLI/SDK `v1.x`、桌面端/WebUI `ui-v*`）同仓治理，发布新版本时可在同一 PR 内同步更新日志与下载指引。
  3. Go 构建链（`go test ./...` / `go vet ./...` / `make all`）天然忽略 `site/`；GitHub Actions 通过 `paths` 过滤隔离官网部署，不拖慢主干 Go CI。
- **技术栈**：
  - **文档与站点框架**：Astro + Starlight（中文 `zh-CN`、内置 Pagefind 站内全文搜索、明暗双色主题、静态零冗余运行时）。
  - **交互式软件模拟器（1:1 真实前端复用）**：通过独立 Vite Demo 构建（`web/vite.demo.config.ts` -> `npm --prefix web run build:demo`）直接编译真实 [`web/src/App.tsx`](../../web/src/App.tsx) 与 [`web/src/tray/TrayView.tsx`](../../web/src/tray/TrayView.tsx) 至 `site/public/app-demo/`（由 `.gitignore` 忽略、构建与 CI 自动产出），注入纯前端内存脱敏 `/api/v1/*` 与 SSE Mock 后端，并由 `SimulatorShowcase` 以同源 `iframe` 挂载主窗口与系统托盘快控面板，通过 `BroadcastChannel` 实现双向实时同步；生产构建 `npm --prefix web run build` 自动 tree-shake 所有 Demo 桥接代码，零影响生产二进制。

### 目标目录规划（M1 起落地）

```text
site/
├── astro.config.mjs                 # Astro + Starlight + React + Tailwind v4 配置（site: https://ipgw.unbalancedcat.cn）
├── package.json                     # typecheck / dev / build / preview 脚本
├── tsconfig.json
├── public/
│   ├── CNAME                        # 内容：ipgw.unbalancedcat.cn
│   ├── logo.png                     # 同步自 assets/logo.png
│   └── screenshots/                 # 精选自 docs/assets/screenshots/
└── src/
    ├── styles/
    │   └── custom.css               # 贴合 web/src/index.css 的 Slate/Zinc 明暗双色设计 Token
    ├── components/
    │   ├── landing/                 # 首页区块（Hero、四端 Bento、安装命令切换、FAQ 手风琴、Footer）
    │   └── simulator/               # 交互式软件模拟器（桌面主界面 + 托盘快控联动 + CLI 终端）
    │       ├── mockState.ts         # 100% 脱敏虚构状态机与预设数据
    │       ├── SimulatorShowcase.tsx
    │       ├── DesktopWindow.tsx    # 总览/账号/设备/账单/多网卡/自动重连/脱敏日志/设置
    │       ├── TrayPopover.tsx      # 系统托盘状态图标 + 快控小面板（与主界面状态实时联动）
    │       └── CliTerminal.tsx      # 交互式 CLI 终端体验（East Asian 对齐表格输出）
    └── content/
        └── docs/
            ├── index.mdx            # 宣传首页入口（splash 模板 + 自定义 Landing & 模拟器）
            ├── getting-started/     # 快速上手（桌面 GUI / NAS Docker & WebUI / CLI / 老版迁移）
            ├── guides/              # 核心指南（多方式认证 / 多网卡自动重连 / 设备与账单）
            ├── faq.md               # 常见问题（TUN/VPN 排障、宿舍路由器、离线安装、安全、三入口区别）
            └── changelog/           # 更新日志（聚合 v1.x CLI/SDK 与 ui-v* 桌面端/WebUI）
```

---

## 2. 视觉设计原则与交互模拟器契约

### 2.1 视觉定位
- **借鉴点**：借鉴同类桌面工具官网“在首页直接可点击体验真实软件”的产品演示形态，让访客无需安装即可理解软件能力。
- **差异化要求**：不照搬堆砌式营销暖色块布局，采用克制、高信噪比的**现代开发者工具 / 原生桌面应用美学**：
  - 色彩基准对齐 [`web/src/index.css`](../../web/src/index.css)：亮色 `#f8fafc` / `#ffffff` / `#0f172a`，暗色 `#09090b` / `#111113` / `#fafafa`，状态色语义清晰（在线绿、离线中性灰、告警琥珀、危险红）。
  - 排版层级克制，数字（流量、余额、时长、端口）使用等宽/表格数字（`tabular-nums`），命令与路径使用等宽字体。
  - 支持桌面端与移动端响应式自适应，确保模拟器在小屏上仍可平滑浏览或横向/精简交互。

### 2.2 全能交互模拟器范围（M2）
1. **桌面主界面（仿 Wails v3 `ipgw-gui` 无边框窗口）**：
   - **总览（Overview）**：在线/离线状态徽标、一键登录/注销、4 种认证方式切换（账号密码 / 智慧东大与微信扫码弹窗 / 短信与模拟图形验证码 / 官方 `ipgw-key`）及一次性临时登录演示。
   - **账号与套餐（Account）**：套餐流量、时长、余额及上网明细 / 账单 / 缴费记录子标签切换。
   - **在线设备（Sessions）**：模拟多端在线列表，支持单设备踢下线与一键全踢，列表实时更新。
   - **多网卡扫描（Network）**：模拟有线网卡、`NEU`、`NEU-2.4G` 扫描与状态刷新。
   - **自动重连（Reconnect）**：多网卡 / 多账号独立规则开关与检测间隔调整。
   - **分级脱敏日志（Logs）**：展示 `INFO/WARN/ERROR` 分级过滤，并直观演示敏感凭据/ticket 脱敏占位（`[REDACTED]`）。
   - **设置（Settings）**：明暗主题切换、双通道更新检查（`v1.x` CLI 与 `ui-v*` 桌面端）与无秘密配置备份演示。
2. **系统托盘快控联动（Tray Popover）**：
   - 模拟任务栏/菜单栏托盘图标（随在线/离线状态实时变色），点击展开仿 [`web/src/tray/TrayView.tsx`](../../web/src/tray/TrayView.tsx) 的快控小面板；在托盘或主界面执行登录、注销、切换账号、开关自动重连时，两侧状态实时同步。
3. **CLI 终端交互模式（CLI Terminal）**：
   - 可在模拟器顶部切换至「CLI 终端」，点击预设命令按钮（`ipgw-meta status`、`ipgw-meta login`、`ipgw-meta account`、`ipgw-meta session list`、`ipgw-meta update --check`）即时渲染逼真的终端彩色输出。

### 2.3 安全与脱敏强制约束（继承 `AGENTS.md`）
- 模拟器与文档中**严禁出现任何真实学号、真实手机号、真实密码、真实 Cookie、CAS ticket、真实公网/校园网 IP 或 BSSID**。
- 统一使用固定虚构示例值：
  - 示例学号：`20260001`（或 `20260002`）
  - 示例 IP：`10.10.10.42` / `10.10.24.18`（RFC1918 私有示例地址）
  - 示例会话 ID：`SID-9001` / `SID-9002`
  - 示例脱敏日志：`ticket=[REDACTED]`、`password=[REDACTED]`
- 不引入第三方商业埋点或未经审查的外链可执行脚本。

---

## 3. 文档、FAQ 与更新日志治理

- **语言**：仅维护中文（`zh-CN`）。
- **内容分层**：
  - 官网 `site/src/content/docs/` 面向**终端用户**：以任务导向的快速上手、常见场景与排障 FAQ 为主，语言通俗直观。
  - 仓库 [`docs/`](../README.md) 保持**唯一权威技术规范**地位：协议正确性、安全边界、ADR、Go SDK / JSON 详细契约由官网以链接指向 GitHub 对应文档，不重复抄写维护。
- **双版本线更新日志**：
  - 聚合 CLI/SDK（`v1.0.0`–`v1.7.0` 及后续 `v1.x`）与桌面端/WebUI（`ui-v0.1.x` 及后续 `ui-v*`），按版本线与时间倒序清晰标注变更重点与 GitHub Release 下载链接。

---

## 4. 域名与 GitHub Pages 部署规范

### 4.1 DNS 配置（`unbalancedcat.cn`）
在 `unbalancedcat.cn` 域名解析控制台添加一条 `CNAME` 记录：

| 主机记录（Host） | 记录类型（Type） | 记录值（Value） | TTL |
|---|---|---|---|
| `ipgw` | `CNAME` | `unbalancedcat.github.io` | 自动 / 600 |

### 4.2 GitHub 仓库与工作流配置
- 在仓库 `Settings -> Pages` 中将 Source 设为 **GitHub Actions**，Custom domain 填入 `ipgw.unbalancedcat.cn` 并勾选 **Enforce HTTPS**。
- `site/public/CNAME` 固定包含 `ipgw.unbalancedcat.cn`，随静态构建产物一并发布。
- 新增工作流 `.github/workflows/deploy-site.yml`：
  - **PR 校验**：当 PR 触及 `site/**` 或 `.github/workflows/deploy-site.yml` 时运行 `npm ci`、`npm run typecheck`、`npm run build`。
  - **自动部署**：仅在推送至 `main` 且变更涉及 `site/**`（或手动触发 `workflow_dispatch`）时执行构建并通过 `actions/upload-pages-artifact` + `actions/deploy-pages` 发布，使用最小权限（`pages: write`、`id-token: write`）。
  - 工作流文件须通过 `actionlint` 校验（与现有 `.github/workflows/ci.yml` 门禁一致）。

---

## 5. Antigravity + Codex CLI（`astra 6.2 中`）任务发布与验收 SOP

官网代码实施（M1–M5）采用**职责分离的“架构/验收 + 编码执行”双角色闭环**：
- **Antigravity（统筹 / 架构师 / 审核验收）**：拆分里程碑、编写 Task Brief、调度 Codex CLI、逐项执行 Diff 审查、安全核查、构建校验与浏览器视觉交互验收。
- **Codex CLI（`astra 6.2 中`，编码执行引擎）**：在 `workspace-write` 沙箱内严格按 Task Brief 实现代码与本地自测，并输出结构化完成报告。

### 5.1 标准调用命令模板

本仓库已确认的 Codex CLI 模型与并发配额：
- **Astra 6.2 Medium**（跨模块架构/复杂交互 UI，单次最多并发 2 个）：`-m gpt-6.2-astra -c model_reasoning_effort=medium`
- **Sol 6.2 Max**（范围明确的文档/配置/定向修复，单次最多并发 4 个）：`-m gpt-6.2-sol -c model_reasoning_effort=max`
- **Astra 6.2 High**（跨模块疑难故障排查，可与最多 2 个 Sol Max 混编）：`-m gpt-6.2-astra -c model_reasoning_effort=high`

```powershell
# Astra 6.2 Medium：首次执行架构/复杂交互里程碑（如 M1 / M2 / M3）
Get-Content -Raw <artifact_dir>\scratch\task-mX.md | codex exec `
  -m gpt-6.2-astra `
  -c model_reasoning_effort=medium `
  -s workspace-write `
  -C d:\project\Go\IPGW-Meta `
  -o <artifact_dir>\scratch\codex-mX-report.md `
  -

# Sol 6.2 Max：执行范围明确、目录独立的文档/配置/定向修复（如 M4，可与 M2 并行）
Get-Content -Raw <artifact_dir>\scratch\task-m4.md | codex exec `
  -m gpt-6.2-sol `
  -c model_reasoning_effort=max `
  -s workspace-write `
  -C d:\project\Go\IPGW-Meta `
  -o <artifact_dir>\scratch\codex-m4-report.md `
  -

# 若审核发现缺陷，基于上一轮会话定向返工修复
Get-Content -Raw <artifact_dir>\scratch\fix-mX.md | codex exec resume --last `
  -m gpt-6.2-astra `
  -c model_reasoning_effort=medium `
  -o <artifact_dir>\scratch\codex-mX-fix-report.md `
  -
```

> **并行安全规则**：当并行启动两个 Codex CLI 任务（如 Wave 2 的 M2 交互模拟器与 M4 中文文档）时，必须在各自的 Task Brief 中严格声明**互不重叠的文件写入白名单**，且均禁止修改共享配置文件（`site/package.json`、`site/astro.config.mjs` 等）。

### 5.2 Task Brief 必备 6 要素
每次向 Codex CLI 发布里程碑任务前，Antigravity 必须生成包含以下章节的独立 Markdown 任务书：
1. **里程碑目标**：明确本次要交付的功能点与非目标（Out of Scope）。
2. **必读上下文**：列出 Codex CLI 应参考的仓库文件（如 `AGENTS.md`、`docs/operations/website.md`、`web/src/index.css`、`web/src/tray/TrayView.tsx`、`README.md`）。
3. **允许修改路径白名单**：例如仅限 `site/**` 与 `.github/workflows/deploy-site.yml`，禁止擅自修改 Go 源码或 `web/**`。
4. **安全与视觉红线**：重申 100% 脱敏虚构数据、无真实凭据、明暗双色一致性、无第三方追踪脚本。
5. **具体实现要求**：组件拆分、交互状态联动、页面区块、文档目录与链接规范。
6. **自测与输出要求**：要求 Codex CLI 完成 `npm --prefix site run typecheck` 与 `npm --prefix site run build`，并在最终报告中列出新增/修改文件清单、验证命令结果与遗留风险。

### 5.3 Antigravity 四步审核验收门禁
每当 Codex CLI 完成一个里程碑并退出后，Antigravity 必须按顺序执行以下 4 项验收，全部通过方可进入下一里程碑：

1. **变更范围审查**：运行 `git status --short` 与 `git diff --stat`，核对无越界文件修改（未误改 Go 代码、`web/`、锁文件或敏感配置）。
2. **安全与合规核查**：抽查 `mockState.ts` 与新增文档，确认零真实学号/凭据/IP；必要时运行 `gitleaks` 与 `actionlint`。
3. **本地构建与静态检查**：
   - `npm --prefix site run typecheck`
   - `npm --prefix site run build`
   - 若涉及根仓库配置或工作流，追加 `go vet ./...` / `go test ./...`。
4. **浏览器实测验收（M2–M5 必检）**：
   - 启动本地预览服务，通过 `browser` subagent 访问预览页面。
   - 逐项点击验证：桌面模拟器各标签页切换、登录/注销与托盘快控状态联动、CLI 终端命令点击、明暗主题切换、移动端视口排版与文档站内搜索。
   - 若存在视觉粗糙、布局错位、交互死按钮或控制台报错，记录具体问题清单并派发返工修复，直至复验通过。
