# cli-dev 异机构建与验收

本轮验证 CLI / SDK 1.9.3 和 GUI / WebUI 0.1.20-beta。请使用**包含 BL-022 并发修复的同一完整提交号**构建全部程序。第五批 `3cc0bdcc` 可复现 Windows 配置写锁权限错误，仅作对照。第四批 `9e51667f` 还缺少 BL-033～035。v1.10 终端控制台在独立的 [tui-dev 分支](https://github.com/UnbalancedCat/ipgw-meta/blob/tui-dev/docs/operations/v1.10-tui-verification.md)，请使用另一目录构建。

先用临时配置和模拟数据检查，随后按[联合验收清单](v1.9-cli-verification.md)补做有条件的现网项目。全程使用本次构建的程序，无需覆盖已安装版本。

已完成的候选验证见 [2026-12-17 Windows 实机验收报告](2026-12-17-windows-acceptance.md)，覆盖 `9b655645` 的并发初始化、CLI 与 GUI 双向互斥、自动重连及账单同步。

## 1. 获取同一批源码

在新目录克隆 `cli-dev`，保留日常使用的客户端和其他分支。已有专用检出时，先确认工作树干净且当前分支为 `cli-dev`，再执行 `git pull --ff-only origin cli-dev` 并从下方的版本核对步骤开始。

```sh
git clone --single-branch --no-tags --branch cli-dev https://github.com/UnbalancedCat/ipgw-meta.git ipgw-cli-dev
cd ipgw-cli-dev
git status --short --branch
git rev-parse HEAD
git rev-parse origin/cli-dev
git log --oneline --abbrev=8 --reverse 1728e819..HEAD
go version
```

- [ ] **提交核对**　日志应包含 `2b13677b`、`096fad61`、`c33b60fe`、`9e51667f`、`3cc0bdcc` 及后续 BL-022 修复。若远端仍停在 `3cc0bdcc`，请等候候选提交。若已前进，可在新检出中用 `git switch --detach <本轮完整提交号>` 锁定候选，再核对 `git rev-parse HEAD`。
- [ ] **构建核对**　使用 Go 1.27.0 或兼容的新版本。只测 CLI 可跳过前端步骤。**构建 WebUI 或 GUI 必须先完成第 2 节**。内测版本号未变，需核对程序显示的短提交号。
- [ ] **验收顺序**　先按第 3 节用独立目录启动。Windows 优先做 [BL-022 专项](#bl-022-windows-并发初始化)，再做[第五批专项](#第五批专项)和[前四批联合回归](#前四批联合回归)。未覆盖的端侧条件按第 6 节记录。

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

仅测 CLI 时可直接运行对应构建及 CLI 验证段。首次启动成功后，仍需单独验证并发初始化。

### BL-022 Windows 并发初始化

在 Windows 上，从包含本轮修复的仓库根目录运行。下面的测试均离线运行，使用临时目录、模拟网关和测试锁。**不要删除实际的 `config.yaml.lock`，不要更改真实配置目录权限。**

1. 先核对新锁创建时即受保护、合法旧锁原地恢复、异常锁拒绝、已有目录权限不变、迁移及 `.lkg` 轮换。再测只读探测和首次添加账号。符号链接测试若因权限跳过，请注明 `SKIP`，目录联接和硬链接结果分别记录。在允许创建文件符号链接的测试机补测所有跳过的相关用例。

```powershell
go test -v -count=1 -run '^Test(StoreWindowsLock|StoreSaveWindowsRejectsLock|PrivateWritesWindows|LegacyPrivateLockWindows|SharedLockWindows|AtomicWrite|MigrationJournal)' ./internal/config
go test -v -count=1 -run '^Test(ExistingInheritedDirectoryIsNotRepaired|ColdConfigDesktopFirstProfile)$' ./internal/webui
```

2. 常规复测每项 100 轮。`fresh` 从不存在的配置目录开始，`legacy` 仅预置合法私有目录和带继承权限的旧锁。三子进程测试将桌面、WebUI 和 CLI 的初始化代码分别放入独立测试进程，全部就绪后一起放行。每轮核对首次写入、再次保存和重新读取。任一失败、少跑或缺少用例都不得判为通过。

```powershell
function Invoke-Bl022Check([string]$Pattern, [int]$Rounds, [int]$Cases, [switch]$Race) {
    $options = @('test', '-v', '-timeout=15m', "-count=$Rounds", '-run', $Pattern)
    if ($Race) { $options += '-race' }
    $lines = & go @options ./internal/webui
    $code = $LASTEXITCODE
    $passed = @($lines -match '^\s*--- PASS: (TestColdConfigPaths/\S+|TestColdConfigLegacyLock|TestWindowsConfigInitProcesses/\S+) ').Count
    $expected = $Rounds * $Cases
    Write-Output "$Pattern  race=$Race  $passed/$expected  exit=$code"
    if ($code -ne 0 -or $passed -ne $expected) {
        $lines | Select-String -Pattern '--- FAIL|initialization:|child:|DACL|WARNING: DATA RACE' | Select-Object -First 12
        throw 'BL-022 验收未通过，记录失败入口和阶段后停止'
    }
}
Invoke-Bl022Check '^TestColdConfigPaths$/^(desktop|web|cli)$' 100 3
Invoke-Bl022Check '^TestColdConfigPaths$/^concurrent$' 100 1
Invoke-Bl022Check '^TestColdConfigLegacyLock$' 100 1
Invoke-Bl022Check '^TestWindowsConfigInitProcesses$' 100 2
```

3. 在同一 PowerShell 窗口做 500 轮压力复测。`-Race` 需启用 CGO 并使用匹配架构的编译器，Windows amd64 上先确认 `gcc -dumpmachine` 输出以 `x86_64` 开头。两种场景在普通与 race 模式下都应为 500/500。随后完成第 4 节全量回归。

```powershell
Invoke-Bl022Check '^TestColdConfigPaths$/^concurrent$' 500 1
Invoke-Bl022Check '^TestColdConfigLegacyLock$' 500 1
Invoke-Bl022Check '^TestColdConfigPaths$/^concurrent$' 500 1 -Race
Invoke-Bl022Check '^TestColdConfigLegacyLock$' 500 1 -Race
```

4. **实机三端同启**　在没有旧 GUI 实例的隔离测试机上，另选一个尚不存在的专用目录。按上方示例在三个终端分别准备 GUI、WebUI 和 CLI `profile add` 命令。三个 `--config` 指向同一个新路径，`--web-config` 也放在该目录下，使用空闲的回环端口。尽量同时启动，只添加 `prompt` 测试账号。确认三端没有权限错误，完全退出后重新打开，核对配置可读且可再次保存。条件允许时用普通和提权进程交替复用同一锁。记录独立结果，自动化子进程通过不能代替此项。
5. **异常目录**　在另一临时位置预先创建带继承权限的目录，确认程序拒绝写入，保留原权限和文件，并展示[恢复指引](../reference/webui.md#windows-目录恢复)。只有位于合规私有目录且权限符合旧版规则的锁文件可以原地恢复。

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

### 第五批专项

先在 Windows amd64 普通用户可写的目录中运行独立 WebUI，使用第 3 节为其分配的全新配置路径。不要改动真实安装目录、配置权限或现有账号。

- [ ] **BL-033　应用内更新能力**　进入 WebUI 后打开浏览器开发者工具的「网络」面板并刷新页面。在 `GET /api/v1/system/info` 的响应中查看 `data`。受支持的便携版应返回 `can_self_update=true`、`update_method=in_place`，不再报告 `install_dir_not_writable`。开发版不显示安装按钮属于预期。只读核对即可，**不执行真实更新**。
- [ ] **BL-033　限制与清理**　对照以下表格。检测后不应残留 `.ipgw-writecheck-*` 文件。无法在真机复现的情况可先跑本节离线测试，单独记录真机覆盖情况。
- [ ] **BL-034　设置与安全**　在「目录、运行环境与备份」核对徽章。尚未初始化显示灰色，可写显示绿色，权限异常或不可写显示红色。启动流程可能已经创建目录，此时直接显示绿色正常。检查安装目录可写性不应改变配置目录权限。
- [ ] **BL-035　历史分页**　在固定窗口宽度下先翻过第 9、99 页，再用筛选把总页数从三位数缩到两位、一位并清除筛选。1～999 页期间两个按钮横向位置应保持不变。1000 页起允许页码扩宽。用 320、360、390 px 窄屏确认两个按钮和页码始终同排、页面无横向溢出。流量对比有多页时也应保持同排。数据不足时用组件测试覆盖页数边界。

| BL-033 对照环境 | `can_self_update` | `update_method` |
|---|---|---|
| 受支持的普通可写便携目录 | `true` | `in_place` |
| 受支持的便携版所在目录不可写 | `false` | `manual` |
| Docker | `false` | `docker` |
| Linux 由系统包管理器管理 | `false` | `deb` 或 `rpm` |

在仓库根目录可单独复跑以下检查。更新测试只替换临时文件，涵盖 Windows 继承权限目录、缺失目录、macOS 模拟应用包和平台限制。前端测试包括徽章状态与分页位数变化。

```sh
go test ./internal/webui -count=1 -run 'Test(SelfUpdate|DetectSelfUpdate|ColdConfigPaths|ExistingInheritedDirectory)'
npm --prefix web test
```

### 前四批联合回归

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

本轮前四批也可用合成数据快速核对，覆盖旧 ZIP 与双窗口去重、账号默认项、凭据轮换、首次补齐中断、离线更新说明和多窗口展示。

```sh
go test ./internal/config ./internal/webui -count=1 -run 'Test(SharedKeyringRotation|SnapshotAliasRoundTrip|TwoWindowPackageArchives|HelpDestinations|DeleteDefaultSuccessor|ProfileIndependentFileAndDefaults|SingleUseHistoryBackfill|BackfillCanceledDuringAuthentication|BundledIntroduction|NewInstallationBillingCard|InvalidStateCannotConsumeIntro)$'
```

## 6. 反馈模板

按编号或场景每项填一行，注明使用真机还是模拟数据。BL-022 请按单端、全新目录并发、旧锁并发、三子进程、实机同启分别报告。注明是否启用 race、通过数/总轮数、失败入口及阶段（目录校验、锁创建、旧锁恢复、首次写入或重读）。BL-033 只需反馈运行方式、更新能力、更新方式及禁用原因，避免粘贴完整系统信息。未实测的现网项目标为 `live_unverified`。只记录凭据来源类型，隐藏账号、IP、路径和金额。请勿附原始日志、配置、账单、ZIP、认证响应或未经遮盖的截图。

| 提交号 | 系统 / 架构 | 入口与场景 | 预期 | 脱敏结果 / 退出码 | 结论 |
|---|---|---|---|---|---|
| | | | | | 通过 / 失败 / live_unverified |
