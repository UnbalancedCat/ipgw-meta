# cli-dev 异机构建与验收

本轮验证 CLI / SDK 1.9.2 和 GUI / WebUI 0.1.19-beta。代码基线为 `39b8358f`，本次分支末尾另有测试文档提交。v1.10 终端控制台在独立的 [tui-dev 分支](https://github.com/UnbalancedCat/ipgw-meta/blob/tui-dev/docs/operations/v1.10-tui-verification.md)，请使用另一目录构建。

先用临时配置和模拟数据检查，随后按[联合验收清单](v1.9-cli-verification.md)补做有条件的现网项目。全程使用本次构建的程序，无需覆盖已安装版本。

## 1. 获取同一批源码

在新的工作目录执行。Linux、macOS 和 Windows PowerShell 都可使用下列命令。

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
go build -trimpath -ldflags "-X main.version=v1.9.2-dev.$rev" -o "$out/ipgw-meta" ./cmd/ipgw-meta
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

桌面界面需要 WebView2。以下示例让程序在临时目录中新建私有配置目录。保留当前 PowerShell 窗口以复用同一份配置。

```powershell
$work = Join-Path ([IO.Path]::GetTempPath()) ("ipgw-" + [guid]::NewGuid().ToString("N"))
$cfg = Join-Path $work 'config.yaml'
$out = (New-Item -ItemType Directory -Force -Path .\build\cli-dev).FullName
$rev = git rev-parse --short=8 HEAD
go build -trimpath -ldflags "-X main.version=v1.9.2-dev.$rev" -o "$out\ipgw-meta.exe" ./cmd/ipgw-meta
& "$out\ipgw-meta.exe" --version
& "$out\ipgw-meta.exe" --config $cfg profile add sample --username sample-user --credential-provider prompt --default
& "$out\ipgw-meta.exe" --config $cfg doctor
```

已构建前端时可执行以下命令。最后两行任选一个运行。若旧 GUI 仍在托盘，优先使用 WebUI，避免唤起旧版窗口。

```powershell
go build -trimpath -o "$out\ipgw-web.exe" ./cmd/ipgw-web
go build -C desktop -trimpath -ldflags '-H windowsgui' -o "$out\ipgw-gui.exe" .
& "$out\ipgw-gui.exe" --config $cfg --show
& "$out\ipgw-web.exe" --config $cfg --web-config "$work\web.yaml" --listen 127.0.0.1:19234
```

## 4. 测试优先级与预期

**先保护现有连接。** 桌面 GUI 是单实例程序，旧版仍在托盘时再次启动会唤起旧窗口。若原实例承担保活，请保留它，改测独立 WebUI 或使用另一台机器。临时配置隔离账号和历史，用户级保活锁仍会共享。不要在唯一的 SSH 链路上断网、注销或换号。

- [ ] **身份核对**　CLI 输出 `v1.9.2-dev.<短提交号>`。本机浏览器打开 [WebUI](http://127.0.0.1:19234/)，或使用 GUI。在「设置与安全」核对 `0.1.19-beta · dev`、内核 `v1.9.2` 和本次 Git 提交前缀。只有测试账号，保存和自动同步默认关闭。
- [ ] **无需认证**　按[清单第 2、3 节](v1.9-cli-verification.md)验证无秘密迁移、冲突处理、匿名探测。在当前示例配置中给 `doctor` 加 `--probe` 只做单次网关探测。使用测试账号时无需输入凭据或启用保活。
- [ ] **离线回归**　在根目录执行下列命令。桌面测试需要本平台桌面构建依赖，race 需要启用 CGO 和兼容的 C 编译器。第二轮重点覆盖多窗口临时记录、恢复后不自动落盘、ZIP 去重、锁失败及恢复竞态。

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

## 5. 反馈模板

每项填一行，未实测的现网项目标为 `live_unverified`。只记录凭据来源类型，隐藏账号、IP、路径和金额。请勿附原始日志、配置、账单、ZIP、认证响应或未经遮盖的截图。

| 提交号 | 系统 / 架构 | 入口与场景 | 预期 | 脱敏结果 / 退出码 | 结论 |
|---|---|---|---|---|---|
| | | | | | 通过 / 失败 / live_unverified |
