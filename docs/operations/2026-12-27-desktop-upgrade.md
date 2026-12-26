# 桌面升级脚本验收记录（2026-12-27）

关联 [#93](https://github.com/UnbalancedCat/ipgw-meta/issues/93) 与 [BL-068](../upgrade/backlog.md)。基线为 `develop` 的 `a86a6864`。此次只涉及脚本升级后的桌面恢复。[#92](https://github.com/UnbalancedCat/ipgw-meta/issues/92) 的应用内授权另行跟踪。

## 来源和复现

- [#100 的 b5c7a913](https://github.com/UnbalancedCat/ipgw-meta/commit/b5c7a91337f900cdd8d9d5dd17712d7639d731a9) 提供启动开关、原工作目录和 X11 处理思路。[884e159c](https://github.com/UnbalancedCat/ipgw-meta/commit/884e159c88a2528cd67a27dea7048b939b81c199) 移植假客户端和八类场景，保留 JimmyPowell 的作者字段和日期、Claude Opus 5.6 的共同署名。维护者隔离了进程列表和清理范围。
- 以拦截信号的夹具复现两项审查意见。原逻辑对两个匹配进程发出两次停止请求，只发出一次启动请求。在目录 A 验证通过的相对程序路径，切换至旧工作目录 B 后启动失败。
- 结合[原维护分支 d3fecc4a](https://github.com/UnbalancedCat/ipgw-meta/commit/d3fecc4a34b87f3df7c880bca4798bb7837c0c7b)，分别提交[桌面窗口提示](https://github.com/UnbalancedCat/ipgw-meta/commit/1884eff42ce4b3c91a40904be722e768f3843450)、[安装器](https://github.com/UnbalancedCat/ipgw-meta/commit/8ff548a9be05788dbe2f53fd4293b10e9d1c979a)和[回归测试与 CI](https://github.com/UnbalancedCat/ipgw-meta/commit/667c459d1050fcbed632453688932dc1c19ccd18)。

## 本地离线结果

在普通用户环境从仓库根目录运行。两组测试均只使用临时目录、合成发行包和独立的假客户端。首组需要 Go，第二组需要 Linux 和 C 编译器。

```bash
bash -n install-ui.sh
bash scripts/test-install-ui.sh
bash scripts/test-ui-upgrade.sh
```

- WSL Ubuntu 22.04 下，首组使用从同一夹具交叉编译的 Linux 客户端，25 项通过。两会话只退出当前目标，另一实例的进程和可执行文件保持不变。同一会话有两个目标时两者都保留。用 `bash -s --` 从 A 指定相对安装路径，确认新程序在 B 中启动，带空格的相对配置和 `--keepalive` 保持原意。
- 首轮有两个提示文案断言失配，修订为核对手动重启指引并继续核对进程。补测还发现 X11 查询成功却缺少窗口 PID 时会误判为托盘。修订后按未知状态显示主窗口。其余场景包括升级中自行退出、工作目录消失、超时不强杀、启动失败和过期提示。
- 第二组 17 组通过。涵盖模拟 APT 取消、失败和版本不符、原入口保护、同一 PID 更换程序、安装时出现竞争实例、终端挂断信号、压缩包替换失败、WebUI 后续失败及模拟 macOS 回滚。未使用系统包管理器安装任何软件。
- Windows 单独运行桌面模块测试、竞态和静态检查。Linux 无界面桌面测试在 WSL 运行，托盘提示专项重复 20 次。Windows 打包夹具首次因沙箱拒绝创建硬链接中止，在本机临时目录复测 4 项通过。macOS 进程与窗口状态还需原生验证。CI 的图形会话和应用打开操作使用替身。

## 首轮 CI 后的迁移复查

[#119](https://github.com/UnbalancedCat/ipgw-meta/pull/119) 首轮提交 `44272dec` 的[脚本测试](https://github.com/UnbalancedCat/ipgw-meta/actions/runs/51977393968)在 Ubuntu 执行 42 个场景，在 macOS 执行 14 个场景。复审后用该提交另行复现三个问题。授权期间启动用户级客户端、其他桌面会话仍在使用它以及新版启动失败时，程序和菜单项均被清理，自启动文件也被改写。

修订后在 APT 迁移清理之前重新检查用户的所有桌面会话。新版启动无法确认时保留原件。另加自启动命令带 `--keepalive` 的场景，避免保留自定义命令却删除其目标。四个场景分别核对旧程序、应用菜单和自启动文件的 SHA256，以及相关进程的去留。在 `929c3851` 上继续检查多动作桌面项，发现附加动作可能被当作主命令，或被遗留在原路径。现在只迁移命令唯一且目标明确的简单入口。补测自启动附加动作与其他应用菜单中的客户端动作，两种情况都保留原件。WSL 普通用户复测，首组 25 项、第二组 23 组均通过。

## 实机待验

下表保留接手时的验收范围。Linux 的测试结果见[图形会话复验](#linux-图形会话复验)和[发行包与桌面补验](#发行包与桌面补验)。仍需在 Apple Silicon 桌面上复验应用包升级，并在真实校园网下核对升级前后的保活状态。

| 环境 | 操作和判据 |
| --- | --- |
| Ubuntu 桌面 APT | 安装旧版后分别取消授权、完成升级。前者保持旧实例，后者确认包管理器版本、实际进程路径、托盘和开机自启入口 |
| Linux 用户目录压缩包，X11 和 Wayland | 切换可见与托盘状态，测试静默偏好、双会话和相对配置。核对升级后目标只有一个实例，其他会话的保活持续运行，关闭终端后仍可使用 |
| Apple Silicon 桌面 | 用真实应用包核对当前用户的图形会话、应用包替换、显示与托盘恢复。无法识别自定义配置或进程归属时，旧实例应保留并提示手动重启 |

每个平台还需核对首次安装、原先未运行及用户自行退出时默认不启动。凡涉及真实客户端，均需核对界面版本、原配置与保活规则状态。只记录脱敏结论。进程存活不能证明账号已成功登录。

## 整合复核

[#119](https://github.com/UnbalancedCat/ipgw-meta/pull/119) 已合入 `develop`，合并提交为 [`62e7e576`](https://github.com/UnbalancedCat/ipgw-meta/commit/62e7e576134312b78f9dbd7c73b9f996ce36f6a3)。[联合验收](v1.9-cli-verification.md#release-197)另列脚本与上一版公开归档的兼容结果。以上真实桌面矩阵继续按实际环境记录。

## Linux 图形会话复验

2026-12-27，在两台临时 amd64 虚拟机内隔离外网。使用 `ui-v0.2.3-beta` 公开包、[候选构建](https://github.com/UnbalancedCat/ipgw-meta/actions/runs/51988779784)（`ebc2a9bb`）和 `1dad7d11` 对应的安装脚本。安装器从本地夹具获取归档与校验和。只把候选 Debian 包的版本从 `0.0.0~dev` 调整为 `0.2.4~beta~local1`，核实可执行文件逐字节相同。

- Ubuntu 24.04 首轮把两台虚拟显示器上的客户端各自注册成系统服务。APT 的 `needrestart` 重启了两个服务，安装器识别到身份变化，提示手动重启。这一轮不能用于证明会话隔离。
- 第二轮从普通用户会话启动。模拟拒绝授权后，两个进程与安装版本均不变。实际 APT 升级后，X11 仅有一个新实例，主窗口可见。Wayland 的 PID 和正在运行的程序与旧版相同。Ubuntu 的 AppArmor 会拦截用户目录程序启动 WebKitGTK 沙箱，故本机使用带配置的系统包，未更改安全策略。
- Debian 13 上两个会话运行同一个用户目录中的旧程序。从其他工作目录传入含空格的相对安装路径。升级后仅 Wayland 目标被替换，旧版本缺少状态提示，新进程使用 `--show`，保留工作目录及带空格的相对配置参数。X11 进程和映射的旧程序均未改变。

### 应用菜单与自启动

上一步还暴露了独立故障。带空格的目录使旧脚本生成的 `Exec` 无法由 GIO 载入。自启动文件遇引号、反斜杠或字段码也可能失效。修订后，安装脚本和桌面端按 [Desktop Entry 规范](https://specifications.freedesktop.org/desktop-entry/latest/exec-variables.html)处理命令参数与外层字符串。GIO 在展开字段码前查找程序，因此含百分号或等号的安装目录由 GNU `env -C` 接收。

两组脚本回归分别通过 25 和 27 项。新增的菜单路径断言与 Linux 自启动测试在修订前均失败。修订后在 Debian 上比较两端产出的 14 组命令，逐项通过 GIO 启动计数程序，均命中对应文件且没有多余参数。另用候选客户端实测首次安装不自启、从带空格目录的菜单启动单一可见窗口、关闭窗口后重新安装恢复最小化状态。另两个桌面会话不变。

上述结果不涵盖 macOS 原生图形会话、真实校园网保活或正式发行包。授权拒绝为夹具模拟。系统托盘图标和实际操作另行记录。

## 发行包与桌面补验

以下三项分别使用候选包和正式发布的测试版。全程使用隔离的普通用户环境，未访问校园网。

- **取消系统授权**　2026-12-27，Ubuntu 24.04 amd64、X11。用上述本地版本夹具，等真实 `sudo` 授权提示出现后按 Ctrl+C。未输入凭据，APT 事务未开始，安装脚本返回 1。再次核对原有 `0.2.3~beta` 的包版本、程序摘要、进程身份、窗口和实例数，均未变。
- **托盘恢复**　2026-12-27，Debian 13 的 Xfce 桌面。用 [#124](https://github.com/UnbalancedCat/ipgw-meta/pull/124) 的候选程序验证最小化恢复，状态文件权限为 0600。托盘图标可见，单击恢复主窗口，按 Alt+F4 后隐藏。该项按候选程序记录。
- **公开包升级**　2026-12-27，Ubuntu 24.04 amd64，使用 [`543dda30`](https://github.com/UnbalancedCat/ipgw-meta/commit/543dda3099a3be2c8e80c1dcad061fc08b59b884) 的安装脚本、[`ui-v0.2.4-beta`](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/ui-v0.2.4-beta) 的原始 `.deb` 和校验文件。本地夹具只提供经核对的下载内容，安装由系统 APT 执行。由 `0.2.3~beta` 升至 `0.2.4~beta` 后，程序与公开包解出的文件一致，配置摘要未变。X11 恢复单个可见窗口，关闭安装终端后仍可用。另一个 Wayland 会话的 PID、启动时间及其运行的旧文件未变。

Apple Silicon 原生应用包和真实校园网下的保活连续性仍为 `live_unverified`。
