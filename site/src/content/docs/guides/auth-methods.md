---
title: 认证方式
description: 选择账号密码、智慧东大或微信扫码、短信验证码和官方 ipgw-key，按场景完成校园网登录。
---

连接校园网后，先确定这次要登录的学号。桌面端和 WebUI 在「总览」选择目标配置或填写目标学号，CLI 通常从已保存的账号配置读取。客户端会用这个学号核对最终在线账号。

| 方式 | 适合什么场景 | CLI 登录参数 |
| --- | --- | --- |
| 账号密码托管 | 常用电脑、自动重连、设备与账单查询 | `-m password`，可省略 |
| 智慧东大 App 或微信 / 企业微信扫码 | 手边有手机，希望免输密码 | `-m qr` |
| 短信验证码 | 可以收学校的登录短信，并能亲自输入图形验证码 | `-m sms` |
| 官方 `ipgw-key` | NAS 或服务器等无人值守的网关登录 | `-m key` |

## 账号密码托管

1. 在桌面端或 WebUI 的「账号配置」新增配置，填写配置名和学号。个人电脑选 `keyring`，将密码保存到系统凭据库。容器可选权限受限的 `file`，或用 `env` 引用已配置的环境变量。
2. 在「总览」选中这个配置，点「托管登录」。在 CLI 中可用[常用命令](/getting-started/cli/#7-条常用命令)建立配置，再执行 `ipgw-meta login`。

通过其他设备的浏览器录入凭据前，请确认 [WebUI 已通过 HTTPS 访问](/getting-started/web-docker/#为跨设备访问配置-https)。

## 智慧东大 App 或微信 / 企业微信扫码

在「总览」点「扫码登录」，选智慧东大 App 或微信 / 企业微信。用对应 App 扫码，在手机上确认本次登录，再回到客户端查看结果。

在交互终端中，先为学号建立配置。若只打算用扫码或短信，可使用下方的 `prompt` 方式，创建时只需提供学号。将示例 `20260001` 换成自己的学号。

```bash
ipgw-meta profile add campus --username 20260001 --credential-provider prompt --default
```

按扫码渠道选一条命令运行。

```bash
ipgw-meta login -m qr                       # 默认使用智慧东大 App
ipgw-meta login -m qr --qr-provider wechat  # 微信 / 企业微信
```

终端显示不完整时，可在可信的交互环境下追加 `--qr-image`。CLI 会把二维码暂存为仅当前用户可访问的 PNG，登录完成、失败或取消后自动删除。请在本机打开，避免转发二维码。查看[扫码与短信交互规范（ADR-0032）](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/architecture/decisions/ADR-0032-qr-providers-temp-image-and-sms-interaction.md)。

## 短信验证码

在「总览」选「短信登录」，或在交互终端运行 `ipgw-meta login -m sms`。填写手机号，**亲自查看并输入图形验证码**，收到短信后输入 6 位验证码。CLI 会提示从哪里打开临时验证码图片，图片会在流程完成或取消后清理。通过浏览器使用时，请在本机打开 WebUI 或访问 HTTPS 地址。

:::note
扫码和短信都需要人工操作。脚本、管道或 `--json` 模式收到 `interaction_required`（退出码 `7`）时，请转到交互终端或学校官方门户。密码或扫码登录后若另外触发设备验证或短信挑战，也可到官方门户完成。
:::

## 官方 ipgw-key 免密登录

在学校的官方 `ipgw-key` 服务取得自己的 Gateway Key，为它建立独立的账号配置。桌面端或 WebUI 在「总览」选中配置后点「Key 登录」。在 CLI 中用 `--profile` 指定该配置，下方以 `campus-key` 为例。

```bash
ipgw-meta --profile campus-key login -m key
```

Key 和密码一样需要安全托管。无头服务器可用 `env` 或 `0600` 文件提供 Key，GUI 可使用系统凭据库。Key 的用途限于网关上线。要查[在线设备或账单](/guides/devices-and-billing/)，请选择自助服务支持的认证方式。查看[`ipgw-key` 规范（ADR-0029）](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/architecture/decisions/ADR-0029-gateway-key-auth.md)。

## 一次性临时登录

只想临时接入，或想让本次登录走指定网卡时，在桌面端或 WebUI 的「总览」点「临时登录」。填写目标学号，选择账密、扫码、短信或 Key，按需选择「出口网卡」，再点「继续登录」。默认只为这一次登录使用凭据。若界面提供「记住此账号并保存为配置」，按是否需要长期使用决定是否勾选。

各方式在校园网环境的验证情况见[认证能力矩阵](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/compatibility/auth-capabilities.md)。
