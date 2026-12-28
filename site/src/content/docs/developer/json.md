---
title: CLI JSON
searchTitle: CLI JSON 输出格式与脚本错误处理
description: 在脚本中解析 ipgw-meta 的 JSON 输出，判断校园网在线状态，区分业务错误、退出码和需要人工操作的情况。
---

在脚本中运行 `status` 时，要分开判断命令是否执行成功、当前出口是否在线，以及在线账号是否符合预期。下面从一条只读查询开始。

## 请求与输出

```bash
ipgw-meta --json status
```

`--output json` 与 `--json` 等效。CLI 在标准输出中写入一个 JSON 对象，以换行结束。只把标准输出交给解析器，诊断提示留在标准错误中。前台保活要等到进程结束才会输出最终结果。

## 成功示例

下面的虚构结果表示查询成功，当前出口在线，在线用户名为 `20260001`。

```json
{
  "schema_version": 1,
  "command": "status",
  "ok": true,
  "data": {
    "network": "reachable",
    "session": "online",
    "username": "20260001",
    "online_ip": "10.10.24.108",
    "observed_at": "2026-12-01T00:00:00Z"
  }
}
```

1. 先检查 `schema_version` 是否为整数 `1`，再核对 `command`。参数解析阶段出错时，命令名可能是 `cli`。
2. 当 `ok` 为 `true` 时，从 `data` 读取结果。查询到离线也是一次成功的查询，此时 `session` 为 `offline`，`username`、`online_ip` 或 `summary` 可能缺失。
3. 读取用量和账单时，流量按字节、时长按秒计算。金额要结合 `currency` 和 `minor_units` 解读。缺失的值保留为未知，避免计入零值。

## 失败示例

```json
{"schema_version":1,"command":"login","ok":false,"error":{"code":"interaction_required","message":"需要人工确认","retryable":false}}
```

这次登录需要用户确认，进程返回退出码 7。脚本应暂停重试并通知用户。

成功时只有 `data`，失败时只有 `error`。根据 `error.code` 选择处理方式，将 `message` 留给用户阅读。`error.details` 可能给出失败阶段 `protocol_part`、帮助编号 `help_id` 或文件锁信息 `lock_reason`。解析器应允许出现新字段。

## 更新失败原因

`v1.9.7` 起，脚本执行 `ipgw-meta update --yes --json` 失败时可以读取 `error.details.update_reason`。下表中的错误都返回 `retryable=false`。

| `update_reason` | `error.code` | 退出码 | 下一步 |
| --- | --- | --- | --- |
| `not_writable` | `config` | 2 | 按 `update_target` 检查写入权限 |
| `unsafe_layout` | `config` | 2 | 核对命令位置与安装目录的归属 |
| `install_failed` | `internal` | 1 | 检查临时文件、本地存储和安装状态 |
| `verification_failed` | `protocol_changed` | 6 | 停止安装，重新核对发布文件和校验和 |

目录不可写时，`error.details.update_target` 取值为 `install_root`（安装根目录）、`bin_dir`（命令入口目录）或 `program_dir`（独立程序目录）。JSON 中不含本机路径或安装器输出。写入失败也可能发生在安装阶段，请逐个核对三个命令的版本。

仅检查版本或网络请求失败时不提供 `update_reason`。网络错误返回 `network` 和退出码 3，可稍后重试。用户取消时退出码为 130。

## 分发器帮助

```bash
ipgw help mode --json
```

`ipgw mode --help --json` 和 `ipgw mode -h --json` 也会查询帮助。要区分帮助、读取和修改操作，请看返回的 `command`。

| 操作 | 成功时的 `command` | 结果 |
| --- | --- | --- |
| `ipgw help mode --json` | `mode.help` | `data.command` 为 `mode` |
| `ipgw mode --json` | `mode` | 读取当前启动模式 |
| `ipgw mode set` 加目标模式和 `--json` | `mode.set` | 保存默认启动模式 |

启动模式和适用场景见[入口与旧版兼容](/cli/legacy/)。

## 在脚本中判断

下面的 Shell 片段需要 `jq`。查询成功后，它只打印当前出口是否在线，避免把账号和地址写入日志。查询失败时，它将 CLI 退出码传给调用方。

```bash
if result=$(ipgw-meta --json status); then
  printf '%s\n' "$result" | jq -e '.schema_version == 1 and .ok and .data.session == "online"'
else
  rc=$?
  printf '查询失败，退出码 %s\n' "$rc" >&2
  exit "$rc"
fi
```

`jq -e` 在判断为 `false` 时返回 1。若要确认特定账号，请在进程内同时比较 `data.username` 与目标用户名，要求两者完全一致。验证刚发起的登录还应检查[网关业务结果](/guides/security/#登录成功的判断)。CLI 返回错误时，请按[退出码及恢复方式](/developer/errors/)处理。
