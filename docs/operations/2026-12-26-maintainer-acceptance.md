# 弹窗、Docker 保活与 CLI 更新验收记录

2026-12-26，四个候选均从 `develop` 的 [`dbdf483c`](https://github.com/UnbalancedCat/ipgw-meta/commit/dbdf483c2620e7f27e28a25fa00cfb8c2495ee2c) 独立移植。下表固定本次验证的提交。链接指向相应 PR 的检查作业，完整结果见各自的 Checks 页。若候选变化，需对新提交重新验证。

| [待办](../upgrade/backlog.md) | 原 PR → 维护者 PR | 候选提交 | CI 证据 |
| --- | --- | --- | --- |
| BL-065 弹窗高度 | [#96](https://github.com/UnbalancedCat/ipgw-meta/pull/96) → [#115](https://github.com/UnbalancedCat/ipgw-meta/pull/115) | [`0bf0e18d`](https://github.com/UnbalancedCat/ipgw-meta/commit/0bf0e18dddf6cef319eca417a331ba662f9958c6) | [Ubuntu 测试](https://github.com/UnbalancedCat/ipgw-meta/actions/runs/51962318109/job/160658151006) |
| BL-070 保活锁 | [#97](https://github.com/UnbalancedCat/ipgw-meta/pull/97) → [#114](https://github.com/UnbalancedCat/ipgw-meta/pull/114) | [`28c5aaed`](https://github.com/UnbalancedCat/ipgw-meta/commit/28c5aaedebd3c4dda645cdb6405fb8dc593df768) | [Ubuntu 测试](https://github.com/UnbalancedCat/ipgw-meta/actions/runs/51962057961/job/160657324070) |
| BL-069 下载进度 | [#98](https://github.com/UnbalancedCat/ipgw-meta/pull/98) → [#116](https://github.com/UnbalancedCat/ipgw-meta/pull/116) | [`bf453dc9`](https://github.com/UnbalancedCat/ipgw-meta/commit/bf453dc9bde2f5dffc411e0d5893e622beb502be) | [Ubuntu 测试](https://github.com/UnbalancedCat/ipgw-meta/actions/runs/51962341447/job/160658226343) |
| BL-066 更新权限 | [#99](https://github.com/UnbalancedCat/ipgw-meta/pull/99) → [#117](https://github.com/UnbalancedCat/ipgw-meta/pull/117) | [`d340bf21`](https://github.com/UnbalancedCat/ipgw-meta/commit/d340bf2119714ba6576d9f134e38ce10e99fc73b) | [Windows 测试](https://github.com/UnbalancedCat/ipgw-meta/actions/runs/51965143838/job/160667058233) · [Ubuntu 测试](https://github.com/UnbalancedCat/ipgw-meta/actions/runs/51965143838/job/160667058163) |

## 桌面弹窗 · #90

在 Windows 上运行 Chrome 全套浏览器测试，109 项通过，其中[弹窗专项](https://github.com/UnbalancedCat/ipgw-meta/blob/0bf0e18dddf6cef319eca417a331ba662f9958c6/web/e2e/sheet-layout.spec.mjs) 6 项通过。将已打开的窗口从 1040 × 700 缩至 360 × 260 后，仍可滚动到取消按钮。取消时未写入设置，重新打开并确认只提交了一次。Node 测试 51 项、类型检查、生产构建和嵌入资源检查也已通过。

同一提交在 Windows Playwright WebKit 26.4 上复测弹窗专项，6 项全部通过。第一次启动时 WinLDD 尚未安装完成，6 项均未进入页面。依赖就绪后按原用例重测。

[原生桌面反馈](https://github.com/UnbalancedCat/ipgw-meta/issues/90#issuecomment-8036559547)使用自有分支 [`c1c68c6b`](https://github.com/UnbalancedCat/ipgw-meta/commit/c1c68c6b6fce79f0f5c496996458380d79dfa311)。Ubuntu 24.04.5、GNOME / X11、WebKitGTK 6.0 环境下，原先被裁切的正文和按钮已恢复。该次实机结果仅覆盖旧提交。复验新候选时，按[异机构建手册](https://github.com/UnbalancedCat/ipgw-meta/blob/0bf0e18dddf6cef319eca417a331ba662f9958c6/docs/operations/cli-dev-testing.md#浏览器专项)准备环境，在桌面客户端的「设置与安全 → 账单与历史」重新核对正文和操作按钮。

## Docker 保活锁 · #95

原部署在 Compose 设置 `XDG_CONFIG_HOME=/data/.config` 后恢复。新候选把它设为镜像默认值。Windows 本地保活包测试、`go vet`、脚本语法和 12 项仓库治理测试通过。本机 Docker 引擎未运行，镜像验证在 GitHub Actions 上完成。

[镜像作业](https://github.com/UnbalancedCat/ipgw-meta/actions/runs/51962058008/job/160658171422)完成 amd64 和 arm64 构建后，在 amd64 镜像上运行[离线脚本](https://github.com/UnbalancedCat/ipgw-meta/blob/28c5aaedebd3c4dda645cdb6405fb8dc593df768/scripts/test-docker-keepalive.sh)。检查默认服务进程的 UID、配置根目录、锁目录属主和 `0700` 权限。两个不同出口可同时运行，另一个进程不能占用相同出口。重建容器后原规则恢复，脚本通过。重建后仅核对规则状态和锁文件，未再次启动竞争进程。脚本使用临时卷和隔离网络，实际 NAS 的卷权限与文件锁能力仍需在部署环境核对。

## CLI 更新 · #94 和 #91

- **进度显示。** Windows 下[速度缩短用例](https://github.com/UnbalancedCat/ipgw-meta/blob/bf453dc9bde2f5dffc411e0d5893e622beb502be/internal/updater/progress_test.go)重复运行 100 次通过。40 列模拟终端中，未知总大小的下载由 1.00 MB/s 降至 128 KB/s 后，旧字符不残留。另有调整窗口和中断下载的用例。旧式 Windows 控制台与特殊终端仍需实测。

### #117 补修前

[原候选 `935a1d0b`](https://github.com/UnbalancedCat/ipgw-meta/commit/935a1d0b37dd0ae282467c5c29ea1c91a38e7f6c)的 [Ubuntu 测试](https://github.com/UnbalancedCat/ipgw-meta/actions/runs/51962397025/job/160658400835)通过。WSL Ubuntu 22.04 普通用户运行[独立安装回归](https://github.com/UnbalancedCat/ipgw-meta/blob/935a1d0b37dd0ae282467c5c29ea1c91a38e7f6c/internal/updater/writable_unix_test.go) 20 次通过。Windows 受限环境首次创建目录联接失败，普通用户环境下两包测试和静态检查通过。与 #116 组合的原文件树为 `71cc769c6150d273cd636e609b29239981e69b0a`。

### #117 补修后

以下记录对应 [`d340bf21`](https://github.com/UnbalancedCat/ipgw-meta/commit/d340bf2119714ba6576d9f134e38ce10e99fc73b)。Windows 上更新器和 CLI 两个包的完整测试、竞态检查及静态检查通过。

- **Windows 删除权限。** [临时目录测试](https://github.com/UnbalancedCat/ipgw-meta/blob/d340bf2119714ba6576d9f134e38ce10e99fc73b/internal/updater/writable_windows_test.go)允许新建文件，禁止删除。旧实现放行并留下一个空文件。新实现另行检查删除权限，并在关闭句柄时清理探针。普通目录通过预检，受限目录返回 `not_writable` 对应的程序目录错误。两种情况下均无探针残留，连续 20 次通过。
- **本机存储错误。** [本地 TLS 测试](https://github.com/UnbalancedCat/ipgw-meta/blob/d340bf2119714ba6576d9f134e38ce10e99fc73b/internal/updater/updater_test.go)中，服务成功响应，目标子目录不存在。程序尚未得到摘要就报告本机文件创建失败。[JSON 参考](https://github.com/UnbalancedCat/ipgw-meta/blob/d340bf2119714ba6576d9f134e38ce10e99fc73b/docs/reference/json-cli.md#update-失败原因)明确 `install_failed` 不能证明归档已通过校验。下载时的网络错误仍可重试。
- **PowerShell 路径。** [路径测试](https://github.com/UnbalancedCat/ipgw-meta/blob/d340bf2119714ba6576d9f134e38ce10e99fc73b/internal/cli/update_test.go)覆盖空格、变量、反引号、单引号、弯引号和控制字符。用 5 组虚构路径在 PowerShell 5.1 和 7.7 验证字面量，均保留原值。控制字符另测替换，避免影响终端显示。

### #116 和 #117 组合验证

在临时目录组合 `bf453dc9` 和 `d340bf21`，文件树为 `0744cbae36bae6cd3352d6f7f0a59d8010c892bc`。Windows 两包完整测试、竞态检查与静态检查通过。交叉编译的 Linux 测试在 WSL Ubuntu 22.04 普通用户环境下运行。首次从仓库根目录启动 CLI 测试时无法读取包内的 `testdata`。改从各包目录启动同一批测试二进制后，两包完整测试通过。下载中失去写权限、本地文件创建失败及速度缩短三项各重复 20 次通过。失去写权限时，三个命令入口内容均未改变。

## 验收边界

尚未在实际 NAS 部署新镜像，未用新候选复验 Linux 或 macOS 原生桌面客户端，也未对已安装的正式客户端执行真实升级。

自有分支 [`6060c4da`](https://github.com/UnbalancedCat/ipgw-meta/commit/6060c4dac2530880e29235c5dd479e3e43d3b4d0) 上的旧版 CLI 测试保留为历史记录。上表四个候选的验证均按新提交登记。后续集成时还需核对实际合入的文件树和检查结果，再更新待办状态。

应用内授权升级 [#92](https://github.com/UnbalancedCat/ipgw-meta/issues/92) 与脚本重启 [#93](https://github.com/UnbalancedCat/ipgw-meta/issues/93) 分开跟踪。本轮未测试真实 APT 升级或 macOS 图形会话。历史同步偶发失败和官网构建依赖分别见[待办池](../upgrade/backlog.md)的 BL-071、BL-072。

## 2026-12-27 整合复核

上述四个候选和验收记录已由 [#114](https://github.com/UnbalancedCat/ipgw-meta/pull/114)、[#115](https://github.com/UnbalancedCat/ipgw-meta/pull/115)、[#116](https://github.com/UnbalancedCat/ipgw-meta/pull/116)、[#117](https://github.com/UnbalancedCat/ipgw-meta/pull/117) 和 [#118](https://github.com/UnbalancedCat/ipgw-meta/pull/118) 依次合入 `develop`。自有旧线用[非发行标签](https://github.com/UnbalancedCat/ipgw-meta/tree/archive/fix-issues-90-95-6703932)保留。自定义锁目录、容器重建和终端缩窗的补充证据见[本轮联合验收](v1.9-cli-verification.md#release-197)。
