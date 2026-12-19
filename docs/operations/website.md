# 官网开发、演示与发布检查

官网位于 `site/`，目标域名为 `https://ipgw.unbalancedcat.cn`。站点使用 Astro、Starlight、React 和 Pagefind，生成静态中文页面。面向用户的任务指南放在 [site/src/content/docs](../../site/src/content/docs/)，协议、配置和命令契约以[仓库文档](../README.md)为准。初版设计和任务分工保留在 [website-dev 首版记录](https://github.com/UnbalancedCat/ipgw-meta/blob/9bde3e7c1f5ab8e95041ba536723164c81a4fdcf/docs/operations/website.md)。

## 本机预览

在仓库根目录使用与工作流一致的 Node.js 24。首次使用或锁文件变化后安装两套依赖。

```sh
npm --prefix web ci
npm --prefix site ci
npm --prefix web run typecheck
npm --prefix site run typecheck
npm --prefix site run build
npm --prefix site run preview -- --host 127.0.0.1
```

打开预览命令打印的本机地址。完整构建会先生成 `site/public/app-demo/`，再把官网、演示、搜索索引与 CNAME 写入 `site/dist/`。两个目录均不提交。

日常调整首页和文档可用 `npm --prefix site run dev`。首次启动前以及每次修改 `web/` 后运行 `npm --prefix site run build:demo`。站内搜索需要完整构建后预览。

## 更新发布版本

1. 先核对 GitHub Releases 的公开状态、两个标签的目标提交、下载文件名和 Docker 镜像标签。CLI / SDK 与 GUI / WebUI 分别选版本，开发版本号只供内测辨识。
2. 在 [releases.ts](../../web/src/demo/releases.ts) 维护公开标签。官网经 [site/src/releases.ts](../../site/src/releases.ts) 复用，桌面演示、命令行模拟和下载选择器使用同一组数值。`web/` 能独立运行类型检查，Docker 的前端构建阶段只会复制该目录。
3. 在 [Installer.tsx](../../site/src/components/landing/Installer.tsx) 逐平台核对包名、架构、脚本参数和同版本 `SHA256SUMS`。Docker 的固定镜像标签与 Compose 默认的浮动标签要分别说明。
4. 同步[首页](../../site/src/components/landing/Landing.astro)、[快速开始](../../site/src/content/docs/getting-started/)、[使用指南](../../site/src/content/docs/guides/)、[常见问题](../../site/src/content/docs/faq.md)和[更新日志](../../site/src/content/docs/changelog.md)。界面文字按发布版本核对。截图只使用 [docs/assets/screenshots](../assets/screenshots/) 中已脱敏的示例，按需原样同步至 `site/public/screenshots/`。
5. 按下节检查真实前端及模拟接口的变化，并同步下载回归中的期望标签。演示状态格式不兼容时递增 `storeKey`。

## 交互演示边界

[SimulatorShowcase](../../site/src/components/simulator/SimulatorShowcase.tsx) 在同源 iframe 中加载主窗口和托盘。窄屏使用 WebUI 移动布局。命令行是 xterm.js 终端，只解析预设命令，通过 MessageChannel 向主窗口请求结果，不能运行系统命令。主窗口和托盘共享当前标签页的虚构会话，使用 BroadcastChannel 同步。重置演示会恢复样本。

- [独立入口](../../web/src/demo/main.tsx) 复用正式前端的 `useApplication`、`AppShell` 和 `CompactWindow`。正式应用保留自己的 [App.tsx](../../web/src/App.tsx)，不导入演示入口。
- [模拟服务](../../web/src/demo/mockServer.ts) 在渲染前接管 fetch 和 EventSource。只允许模拟接口，未知请求在本地失败。示例登录使用预设账号，二维码只含演示标记。短信、个人凭据、真实文件导入和系统窗口操作都不连接真实服务。
- [历史演示](../../web/src/demo/history.ts) 按校园日期在当前窗口生成样本。热力图、趋势、明细和示例 CSV 取自同一组记录。ZIP、跨窗口持久保存及真正的定时拉取需要安装客户端。
- 所有模拟数据、截图和检查记录遵守 [AGENTS.md](../../AGENTS.md) 的脱敏要求。演示可验证网页交互，不能用于判断校园网登录结果。

## 回归与部署

完成官网构建后，运行 `npm --prefix web test` 和 `npm --prefix web run test:demo`。后者使用 Playwright，在回环地址启动独立预览，拒绝外部请求和抵达服务器的业务 API 请求。可使用已安装的 Chromium，或在 Windows PowerShell 中选择本机 Edge。

```powershell
$env:IPGW_TEST_BROWSER = 'msedge'
npm.cmd --prefix web run test:demo
```

检查深浅色、桌面与窄屏、热力图与账单、设备和重连、终端和托盘联动、重置与全屏、下载切换、中文搜索。浏览器模拟尺寸与实体手机验证分开记录。修改演示后另行构建正式前端，检查正式资源不含 `ipgw-demo:` 或模拟数据。工作流修改后运行 `actionlint .github/workflows/deploy-site.yml`。

[Pages 工作流](../../.github/workflows/deploy-site.yml) 按 `site/**`、`web/**` 及工作流路径触发。PR 只构建。符合路径的 `main` 推送或手动触发会进入部署。首次上线需在 GitHub Pages 设置 GitHub Actions、域名与 HTTPS，DNS 的 `ipgw` 别名指向 `unbalancedcat.github.io`。部署后另行验证域名、HTTPS、首页、静态资源、搜索和演示。
