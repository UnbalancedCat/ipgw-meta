---
title: 入口与旧版兼容
searchTitle: ipgw 旧版命令兼容与模式切换
description: 查看 ipgw 使用的分发模式，在 meta 和 legacy 之间切换，对照旧命令迁移脚本并保留原有使用方式。
---

如果升级后 `ipgw` 仍按旧命令运行，先查它当前的分发模式。`meta` 使用现代命令，`legacy` 兼容旧脚本。要让脚本固定使用某一种行为，可以直接调用 `ipgw-meta` 或 `ipgw-legacy`。

## 查看模式帮助

在两种模式下，`ipgw help` 和 `ipgw --help` 都会列出分发器命令。只想看模式优先级和切换方法时，用 `ipgw` 入口运行以下命令。

```bash
ipgw help mode
```

`ipgw mode --help` 和 `ipgw mode -h` 显示相同的帮助。三种写法都支持 [`--json`](/developer/json/#分发器帮助)，不会登录或修改配置。可以在[命令行演示](/#demo)里试用帮助，查询和切换本机模式请在自己的终端执行。

## 查看和修改默认模式

先看当前模式和来源，再临时用现代模式查询网关状态。下面两条命令都不会改变默认模式。

```bash
ipgw mode show
ipgw --mode meta status
```

`ipgw mode` 等同于 `ipgw mode show`。如果看到 `legacy` 来自 `launcher.yaml`，说明本机保存了兼容模式。客户端依次检查命令行的 `--mode`、环境变量 `IPGW_MODE`、`launcher.yaml` 和安装默认值，优先采用最先指定的模式。

全新安装默认使用 `meta`，升级会保留已有选择。确认现有脚本可以切换后，运行 `ipgw mode set meta` 保存现代模式。要恢复兼容模式，用 `ipgw mode set legacy`。查看和设置模式都支持 `--json`。

## 旧脚本对照

迁移前先在独立终端核对输出。旧命令的参数和新命令的子命令对应如下。

| 旧入口或命令 | 迁移到 `ipgw-meta` 时怎么写 |
| --- | --- |
| `ipgw-legacy` 无参数 | 会尝试登录。改用 `ipgw-meta login` 明确发起登录 |
| `info` | 用 `status` 查询当前出口 |
| `info -a` | 按需分别查询套餐、在线设备及第一页用量、账单和缴费记录 |
| `info -i`、`info -d` | 分别用 `account summary` 和 `session list` |
| `info -l N`、`info -b N`、`info -r N` | 分别用 `account usage`、`account bills`、`account recharges`，加 `--page N` 选择第 N 页 |
| `kick` | 核对本人设备后改用 [`session kick`](/cli/sessions/) |
| `update --check` | 仍用 `update --check` 查询新版本 |

旧入口的 `-p` 参数可能让密码留在终端历史或进程列表中。迁移时请改用[账号配置](/cli/profiles/)管理凭据，旧配置的处理方式见[迁移指南](/getting-started/migration/)。
