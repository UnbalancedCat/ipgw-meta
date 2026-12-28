---
title: 在线设备
searchTitle: 用命令行查看和下线校园网在线设备
description: 用 ipgw-meta session list 查看本人账号的在线设备，核对会话编号，下线指定设备并检查每条操作结果。
---

遇到设备数已满，或想断开另一台电脑时，先到校园网自助服务查看自己账号下的在线设备。如果只想断开当前电脑，请用[本机注销](/cli/login/#注销本机出口)。

## 查看会话

把 `campus` 换成自己的[账号配置名](/cli/profiles/)。下面的命令默认用统一身份认证（CAS）密码查询。

```bash
ipgw-meta session list --profile campus
```

在结果中用 `IP`、上线时间 `STARTED (UTC)` 和位置 `LOCATION` 确认设备，再记下它的会话编号 `SID`。例如，地址为 `10.10.24.108` 的电脑这次编号是 `12`，重新登录后编号可能会变。下线前请重新查询。

命令行的 `session list` 和 `session kick` 都接受扫码（`-m qr`）和短信验证码登录（`-m sms`）。两种方式都只能在交互终端使用，不能加 `--json`，且当前版本尚未完成校园网自助服务实测。建议优先使用 CAS 密码。IPGW Key 只能登录网关。

扫码时可用 `--qr-provider` 选择渠道，或用 `--qr-image` 生成临时图片，详见[扫码选项](/cli/login/#登录当前出口)。

## 下线选定设备

先查看帮助，确认命令参数。这条命令不会断开设备。

```bash
ipgw-meta session kick --help
```

核对设备后，按 `ipgw-meta session kick SID --profile campus` 的格式执行。把 `SID` 换成刚查到的纯数字会话编号，多台设备的编号之间用空格分隔。**指定编号后不会再次请求确认。**

结果中的 `OUTCOME` 显示每一项是否成功。有失败项时，`ERROR` 列会列出原因，退出码取首个失败项。先重新运行 `session list`，只处理仍在线且需要下线的设备。

:::caution
`--all` 会断开该账号的所有在线会话，不能与编号同用。交互终端默认会请求确认，拒绝后退出码为 `130`。非交互环境或 JSON 模式下必须明确传入 `--yes`。
:::
