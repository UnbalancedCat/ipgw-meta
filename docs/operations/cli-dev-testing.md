# cli-dev 异机构建与验收

本轮验证 CLI / SDK 1.9.3 和 GUI / WebUI 0.1.20-beta。起点为 `1728e819`。各批次独立提交，联合测试使用包含第四批的同一个候选提交。v1.10 终端控制台在独立的 [tui-dev 分支](https://github.com/UnbalancedCat/ipgw-meta/blob/tui-dev/docs/operations/v1.10-tui-verification.md)，请使用另一目录构建。

先用临时配置和模拟数据检查，随后按[联合验收清单](v1.9-cli-verification.md)补做有条件的现网项目。全程使用本次构建的程序，无需覆盖已安装版本。

## 1. 获取同一批源码

远端更新后可在新目录执行以下命令。仅有本地候选时请使用维护者提供的候选源码或 Git bundle，核对 `git rev-parse HEAD`，不要用旧的远端分支替代候选。

```sh
git clone --single-branch --branch cli-dev https://github.com/UnbalancedCat/ipgw-meta.git ipgw-cli-dev
cd ipgw-cli-dev
git status --short --branch
git rev-parse HEAD
git rev-parse origin/cli-dev
go version
```

分支应为 `cli-dev`，两个提交号应一致。已有专用检出可在确认分支后执行 `git pull --ff-only origin cli-dev`。多台机器联测时再对照维护者给出的提交号。使用 Go 1.27.0 或兼容的新版本。只测 CLI 可跳过前端步骤。**构建 WebUI 或 GUI 必须先完成第 2 节**，否则程序可能没有界面或嵌入了旧资源。

## 2. 准备嵌入式前端

使用 Node.js 24 和 npm。以下命令均在仓库根目录运行，Windows PowerShell 可将 `npm` 写成 `npm.cmd`。任一步失败先停止，避免继续使用旧产物。

```sh
node --version
npm --prefix web ci
npm --prefix web test
npm --prefix web run typecheck
npm --prefix web run build
```

确认 `internal/webui/dist/index.html` 和 `assets/` 已生成。Vite 会清理输出目录，若占位文件被删除，可在本次新克隆中运行 `git restore -- internal/webui/dist/.gitkeep`。每次修改前端后需要重新构建前端和对应的 Go 程序。

## 3. 选择测试机平台

### Linux / SSH 和 macOS

```sh
umask 077
work=$(mktemp -d)
cfg="$work/isolated/config.yaml"
out="$PWD/build/cli-dev"
mkdir -p "$out"
rev=$(git rev-parse --short=8 HEAD)
go build -trimpath -ldflags "-X main.version=v1.9.3-dev.$rev" -o "$out/ipgw-meta" ./cmd/ipgw-meta
"$out/ipgw-meta" --version
"$out/ipgw-meta" --config "$cfg" profile add sample --username sample-user --credential-provider prompt --default
"$out/ipgw-meta" --config "$cfg" doctor
```

已构建前端时可启动仅监听本机的 WebUI。按 Ctrl-C 停止这个测试进程。

```sh
go build -trimpath -o "$out/ipgw-web" ./cmd/ipgw-web
"$out/ipgw-web" --config "$cfg" --web-config "$work/isolated/web.yaml" --listen 127.0.0.1:19234
```

通过 SSH 测试时，在自己的电脑另开终端执行 `ssh -N -L 127.0.0.1:19235:127.0.0.1:19234 USER@HOST`，替换登录名和主机，再访问 [转发页面](http://127.0.0.1:19235/)。多人共用的主机请先按 [WebUI 手册](../reference/webui.md)配置管理鉴权。

有桌面环境时可在原终端继续测试 GUI。macOS 需要 Xcode 命令行工具，Linux 需要 C 编译器、pkg-config、GTK 4 和 WebKitGTK 6.0 开发库。

```sh
go build -C desktop -trimpath -o "$out/ipgw-gui" .
"$out/ipgw-gui" --config "$cfg" --show
```

### Windows PowerShell

桌面界面需要 WebView2。旧版仍在托盘会唤起旧窗口，承担重连的实例请保留，换一台独立测试机。先验证各端首次启动，**不要预建测试目录，也不要先运行 CLI 初始化 GUI 或 WebUI 的目录**。

```powershell
$work = Join-Path ([IO.Path]::GetTempPath()) ("ipgw-" + [guid]::NewGuid().ToString("N"))
$out = (New-Item -ItemType Directory -Force -Path .\build\cli-dev).FullName
$rev = git rev-parse --short=8 HEAD
go build -trimpath -ldflags "-X main.version=v1.9.3-dev.$rev" -o "$out\ipgw-meta.exe" ./cmd/ipgw-meta
go build -trimpath -o "$out\ipgw-web.exe" ./cmd/ipgw-web
go build -C desktop -trimpath -ldflags '-H windowsgui' -o "$out\ipgw-gui.exe" .
& "$out\ipgw-gui.exe" --config "$work\gui\config.yaml" --show
```

在完整主窗口核对版本，关闭开发演示后验证空账号引导。主动新建「每次输入」的测试账号，退出再开，确认能读取。随后在同一 PowerShell 窗口启动独立 WebUI，另用全新目录。

```powershell
& "$out\ipgw-web.exe" --config "$work\web\config.yaml" --web-config "$work\web\web.yaml" --listen 127.0.0.1:19234
```

访问 [本机页面](http://127.0.0.1:19234/)，重复上述步骤。按 Ctrl-C 停止测试服务后单独验证 CLI。

```powershell
$cfg = Join-Path $work 'cli\config.yaml'
& "$out\ipgw-meta.exe" --version
& "$out\ipgw-meta.exe" --config $cfg profile add sample --username sample-user --credential-provider prompt --default
& "$out\ipgw-meta.exe" --config $cfg doctor
```

仅测 CLI 时可直接运行对应构建及 CLI 验证段。三者同时初始化同一私有目录的离线测试为 `go test ./internal/webui -run TestColdConfigPaths -count=5`。

## 4. 测试优先级与预期

**先保护现有连接。** 桌面 GUI 是单实例程序，旧版仍在托盘时再次启动会唤起旧窗口。若原实例承担保活，请保留它，改测独立 WebUI 或使用另一台机器。临时配置隔离账号和历史，用户级保活锁仍会共享。不要在唯一的 SSH 链路上断网、注销或换号。

- [ ] **身份核对**　CLI 输出 `v1.9.3-dev.<短提交号>`。本机浏览器打开 [WebUI](http://127.0.0.1:19234/)，或使用 GUI。在「设置与安全」核对 `0.1.20-beta · dev`、内核 `v1.9.3` 和本次 Git 提交前缀。只有测试账号，保存和自动同步默认关闭。
- [ ] **无需认证**　按[清单第 2、3 节](v1.9-cli-verification.md)验证无秘密迁移、冲突处理、匿名探测。在当前示例配置中给 `doctor` 加 `--probe` 只做单次网关探测。使用测试账号时无需输入凭据或启用保活。
- [ ] **离线回归**　在根目录执行下列命令。桌面测试需要本平台桌面构建依赖，race 需要启用 CGO 和兼容的 C 编译器。保留多窗口临时记录、恢复后不自动落盘、ZIP 去重、锁失败和恢复竞态回归。在 Windows amd64 上先用 `gcc -dumpmachine` 核对 64 位编译器。

```sh
go test -count=1 -timeout=12m ./...
go vet ./...
go test -race -count=1 -timeout=15m ./...
go test -C desktop ./...
go vet -C desktop ./...
go test -C desktop -race ./...
```

- [ ] **独立测试出口**　另建授权测试配置，按[详细清单](v1.9-cli-verification.md)核对 Linux SSH 下 Key / 密码与 env / file、CLI 和 UI 双向互斥、手动恢复及断网退避。已在线不能证明新凭据认证成功。
- [ ] **实机专项**　Windows 普通与提权进程交替取得同一锁，GUI 钥匙串同步、关闭再开、休眠恢复及完整同步周期。核对真实账单、全年热力图、移动端操作和重启留存。只在隔离数据上做清空、故障模拟和 Docker 挂载恢复。

## 5. 第三轮集中修复必测项

依次记录每项的环境、期望与实际结果。真实网络和未具备的端侧条件保持 `live_unverified`。仅使用取得授权的测试环境，禁止为验证主动断开本机当前连接或切换账号。

| 场景 | 操作与通过条件 |
|---|---|
| Windows 首次运行 | GUI、WebUI、CLI 使用三个不存在的目录。首次保存、退出重开均成功。用独立测试目录模拟不安全权限，出现「查看修复步骤」「重新检查」，只读探测不建目录，原文件与权限不变。[恢复指引](../reference/webui.md#windows-目录恢复) |
| 旧版升级 | 从 0.1.19-beta 的隔离账号、授权及历史升级，核对原默认项、启用状态和记录数。无变化的授权不需重做。回退使用独立副本，已读版本不降低 |
| 更新窗口 | 关闭开发演示并重启验证偏好。分别预览首装、升级和账单卡片。用本地 `-ldflags "-X main.version=ui-v0.2.0-beta"` 构建独立测试副本，禁止打标。离线检查首次空配置静默、旧用户完整更新、无版本但有数据时显示「本版新内容」。并开窗口仅一个弹出，关闭未确认页面等待 45 秒可重领。确认后重启不再弹出，托盘和 Mini 不消耗机会 |
| 凭据与账号 | 分别验证系统钥匙串、受限文件、环境变量、每次输入。勾选复用引用前核对用途。两个配置共用引用时轮换一个，另一个仍可用。首个普通账号默认，新增保留，删除可指定接替或留空。扫码和短信先确认目标，已在线未验证不保存 |
| 官方入口 | 桌面在系统浏览器打开，WebUI 在访问者的新标签页打开，均无额外参数。复制地址后与官方入口比对。独立 WebUI 的钥匙串限制指向同账号同步配置 |
| ZIP 互导 | 两个独立窗口各取得不同的真实套餐快照并导出 ZIP。启用保存后导入本窗口包应识别为重复，另一窗口包只增加不同记录。复测旧版含 G、M 等单位的 ZIP，字节和显示精度不变。不要向反馈报告附加归档 |
| 同步补齐 | 先关同步保留历史，再开启。默认最多 5 页，折叠图表仍能识别部分记录。重新关闭再开并明确勾选补齐，只扩展已选分页类别。手动拉取期间先等待。验证中断、换来源、撤销与重启均不会自动重复全量拉取，可从最近同步手动继续 |
| 端侧兼容 | Linux SSH 测试 CLI 保活与 UI 同出口互斥、断网恢复。手机、深浅色及高 DPI 检查日期范围、禁用菜单、热力图横滑、首次引导、翻过第 9 页和第 99 页时按钮位置，以及同步配置名截断 |

## 6. 反馈模板

每项填一行，未实测的现网项目标为 `live_unverified`。只记录凭据来源类型，隐藏账号、IP、路径和金额。请勿附原始日志、配置、账单、ZIP、认证响应或未经遮盖的截图。

| 提交号 | 系统 / 架构 | 入口与场景 | 预期 | 脱敏结果 / 退出码 | 结论 |
|---|---|---|---|---|---|
| | | | | | 通过 / 失败 / live_unverified |
