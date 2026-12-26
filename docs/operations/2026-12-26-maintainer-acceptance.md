# 弹窗、Docker 保活与 CLI 更新验收记录

2026-12-26，四个候选均从 `develop` 的 [`dbdf483c`](https://github.com/UnbalancedCat/ipgw-meta/commit/dbdf483c2620e7f27e28a25fa00cfb8c2495ee2c) 独立移植。下表固定本次验证的提交。链接指向相应 PR 的单项检查，完整结果见各自的 Checks 页。若候选变化，需对新提交重新验证。

| [待办](../upgrade/backlog.md) | 原 PR → 维护者 PR | 候选提交 | CI 证据 |
| --- | --- | --- | --- |
| BL-065 弹窗高度 | [#96](https://github.com/UnbalancedCat/ipgw-meta/pull/96) → [#115](https://github.com/UnbalancedCat/ipgw-meta/pull/115) | [`0bf0e18d`](https://github.com/UnbalancedCat/ipgw-meta/commit/0bf0e18dddf6cef319eca417a331ba662f9958c6) | [Ubuntu 测试](https://github.com/UnbalancedCat/ipgw-meta/actions/runs/51962318109/job/160658151006) |
| BL-070 保活锁 | [#97](https://github.com/UnbalancedCat/ipgw-meta/pull/97) → [#114](https://github.com/UnbalancedCat/ipgw-meta/pull/114) | [`28c5aaed`](https://github.com/UnbalancedCat/ipgw-meta/commit/28c5aaedebd3c4dda645cdb6405fb8dc593df768) | [Ubuntu 测试](https://github.com/UnbalancedCat/ipgw-meta/actions/runs/51962057961/job/160657324070) |
| BL-069 下载进度 | [#98](https://github.com/UnbalancedCat/ipgw-meta/pull/98) → [#116](https://github.com/UnbalancedCat/ipgw-meta/pull/116) | [`bf453dc9`](https://github.com/UnbalancedCat/ipgw-meta/commit/bf453dc9bde2f5dffc411e0d5893e622beb502be) | [Ubuntu 测试](https://github.com/UnbalancedCat/ipgw-meta/actions/runs/51962341447/job/160658226343) |
| BL-066 更新权限 | [#99](https://github.com/UnbalancedCat/ipgw-meta/pull/99) → [#117](https://github.com/UnbalancedCat/ipgw-meta/pull/117) | [`935a1d0b`](https://github.com/UnbalancedCat/ipgw-meta/commit/935a1d0b37dd0ae282467c5c29ea1c91a38e7f6c) | [Ubuntu 测试](https://github.com/UnbalancedCat/ipgw-meta/actions/runs/51962397025/job/160658400835) |

## 桌面弹窗 · #90

在 Windows 上运行 Chrome 全套浏览器测试，109 项通过，其中[弹窗专项](https://github.com/UnbalancedCat/ipgw-meta/blob/0bf0e18dddf6cef319eca417a331ba662f9958c6/web/e2e/sheet-layout.spec.mjs) 6 项通过。将已打开的窗口从 1040 × 700 缩至 360 × 260 后，仍可滚动到取消按钮。取消时未写入设置，重新打开并确认只提交了一次。Node 测试 51 项、类型检查、生产构建和嵌入资源检查也已通过。

[原生桌面反馈](https://github.com/UnbalancedCat/ipgw-meta/issues/90#issuecomment-8036559547)使用自有分支 [`c1c68c6b`](https://github.com/UnbalancedCat/ipgw-meta/commit/c1c68c6b6fce79f0f5c496996458380d79dfa311)。Ubuntu 24.04.5、GNOME / X11、WebKitGTK 6.0 环境下，原先被裁切的正文和按钮已恢复。该次实机结果仅覆盖旧提交。复验新候选时，按[异机构建手册](https://github.com/UnbalancedCat/ipgw-meta/blob/0bf0e18dddf6cef319eca417a331ba662f9958c6/docs/operations/cli-dev-testing.md#浏览器专项)准备环境，在桌面客户端的「设置与安全 → 账单与历史」重新核对正文和操作按钮。

## Docker 保活锁 · #95

原部署在 Compose 设置 `XDG_CONFIG_HOME=/data/.config` 后恢复。新候选把它设为镜像默认值。Windows 本地保活包测试、`go vet`、脚本语法和 12 项仓库治理测试通过。本机 Docker 引擎未运行。

[镜像作业](https://github.com/UnbalancedCat/ipgw-meta/actions/runs/51962058008/job/160658171422)在构建后运行[离线脚本](https://github.com/UnbalancedCat/ipgw-meta/blob/28c5aaedebd3c4dda645cdb6405fb8dc593df768/scripts/test-docker-keepalive.sh)。检查默认服务进程的 UID、配置根目录、锁目录属主和 `0700` 权限。两个不同出口可同时运行，另一个进程不能占用相同出口。重建容器后应能恢复原规则。脚本使用临时卷和隔离网络，实际 NAS 的卷权限与文件锁能力仍需在部署环境核对。

## CLI 更新 · #94 和 #91

- **进度显示。** Windows 下[速度缩短用例](https://github.com/UnbalancedCat/ipgw-meta/blob/bf453dc9bde2f5dffc411e0d5893e622beb502be/internal/updater/progress_test.go)重复运行 100 次通过。40 列模拟终端中，未知总大小的下载由 1.00 MB/s 降至 128 KB/s 后，旧字符不残留。另有调整窗口和中断下载的用例。旧式 Windows 控制台与特殊终端仍需实测。
- **目录失去写权限。** WSL Ubuntu 22.04 以普通用户运行[独立安装回归](https://github.com/UnbalancedCat/ipgw-meta/blob/935a1d0b37dd0ae282467c5c29ea1c91a38e7f6c/internal/updater/writable_unix_test.go)，重复 20 次通过。预检后撤销临时目录的写权限，程序报告目标目录不可写，三个命令入口内容未变。Windows 受限环境首次创建目录联接失败，普通用户环境下更新器和 CLI 两包测试与静态检查通过。
- **组合验证。** 两个候选都改动 CLI 更新入口、更新器和参考手册。仅在临时目录组合两份文件，Git 文件树为 `71cc769c6150d273cd636e609b29239981e69b0a`。Windows 两包完整测试、专项竞态检查与静态检查通过。交叉编译的 Linux 测试在 WSL 普通用户环境下也通过。尚未对已安装的正式客户端执行真实升级。

## 验收边界

自有分支 [`6060c4da`](https://github.com/UnbalancedCat/ipgw-meta/commit/6060c4dac2530880e29235c5dd479e3e43d3b4d0) 上的旧版 CLI 测试保留为历史记录。上表四个候选的验证均按新提交登记。后续集成时还需核对实际合入的文件树和检查结果，再更新待办状态。

应用内授权升级 [#92](https://github.com/UnbalancedCat/ipgw-meta/issues/92) 与脚本重启 [#93](https://github.com/UnbalancedCat/ipgw-meta/issues/93) 分开跟踪。本轮未测试真实 APT 升级或 macOS 图形会话。历史同步偶发失败和官网构建依赖分别见[待办池](../upgrade/backlog.md)的 BL-071、BL-072。
