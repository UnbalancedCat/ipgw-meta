---
title: 登录与注销
searchTitle: 命令行登录、切换账号与注销校园网
description: 用 ipgw-meta login 选择密码、扫码、短信或 IPGW Key 登录，核对在线账号，按需注销本机的一个或多个网络出口。
---

登录前先用 `ipgw-meta status --profile campus` 查看当前出口和在线账号。下文用 `campus` 代表[已保存的账号配置](/cli/profiles/)，请换成自己的配置名。

## 登录当前出口

在交互终端运行以下命令，用智慧东大 App 扫码确认。

```bash
ipgw-meta login --profile campus --method qr --qr-provider neu
```

用 `-m` 或 `--method` 选择[认证方式](/guides/auth-methods/)。如果省略这个选项，客户端默认使用统一身份认证（CAS）密码。

| 参数 | 使用条件 |
| --- | --- |
| `-m password` | 账号配置能提供 CAS 密码，或在登录时提示你输入 |
| `-m qr` | 用智慧东大 App 或微信 / 企业微信扫码 |
| `-m sms` | 按终端提示完成短信验证码登录 |
| `-m key` | 账号配置提供的是 IPGW Key |

扫码时，`--qr-provider neu` 选择智慧东大 App，`--qr-provider wechat` 选择微信 / 企业微信。省略时优先沿用配置中的偏好，未设置则用智慧东大 App。`--qr-image` 会额外生成仅当前用户可访问的临时图片，认证结束后自动删除。

扫码和短信验证码登录都需要交互终端。使用管道或 `--json` 时，这两种方式会返回 `interaction_required`，退出码为 `7`。

如果目标账号已在这个出口在线，命令会返回 `already_online`，无需再次认证。新登录则要等网关确认成功，再复查在线状态并逐字核对目标账号。详见[登录成功的判断](/guides/security/#登录成功的判断)。

**另一个账号在线时，默认会停止登录，退出码为 `5`。** 确认可以断开原连接后，才给本次登录加上 `-s` 或 `--switch`。如果配置中已设 `logout-current`，登录时也会先注销原账号。换号失败后原连接可能已断开，请在同一出口重新查询状态。

## 注销本机出口

`logout` 按出口注销。`--profile` 用于选择配置里的网卡绑定，执行前请确认当前在线账号和出口都是你要断开的。

```bash
ipgw-meta logout --profile campus
```

出口已离线时，命令返回 `already_offline`。若要断开另一台设备，请先[查看在线设备](/cli/sessions/)。

:::caution
`--all` 或 `-a` 会逐个注销本机所有可用 IPv4 地址上的会话，不能与 `--bind-ip` 同用。交互终端默认会请求确认，拒绝后退出码为 `130`。非交互环境或 JSON 模式下需要明确传入 `--yes`。

批量注销时，单个出口失败后仍会继续处理其他出口。请逐项核对结果，退出码取首个失败项。
:::
