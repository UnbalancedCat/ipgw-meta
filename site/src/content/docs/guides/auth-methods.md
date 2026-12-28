---
title: 认证方式
searchTitle: 东北大学校园网登录方式怎么选？扫码、CAS 与 IPGW Key
description: 临时上网、自动重连、终端保活或查账单分别用哪种认证方式？对照扫码、短信、CAS 密码和 IPGW Key 的适用范围与操作步骤。
---

先按使用目的选择方式，再跳到下方步骤。IPGW Key 能登录网关，也能用于 CLI 前台保活；不能用于桌面端或 WebUI 的自动重连，也不能查账单。从其他设备打开 WebUI 时，请通过 [HTTPS](/getting-started/web-docker/#为跨设备访问配置-https) 访问。

| 我想做什么 | 该选什么 |
| --- | --- |
| 临时上网 | 手边有手机可[扫码](#智慧东大-app-或微信--企业微信扫码)或用[短信验证码](#短信验证码)；若已有 [IPGW Key](#官方-ipgw-key-免密登录)，也可用它登录网关。 |
| 让桌面端或 NAS WebUI 断线后自动重连 | 配置客户端可读取的[统一身份认证（CAS）密码](#账号密码托管)，再单独授权[自动重连](/guides/network-and-reconnect/#按网卡和账号配置自动重连)规则。「每次输入」和 IPGW Key 都不适用。 |
| 在终端前台保活 | CLI 支持 [CAS 密码](#账号密码托管)或 [IPGW Key](#官方-ipgw-key-免密登录)，凭据须来自环境变量或受限文件，详见[终端前台保活](/guides/network-and-reconnect/#在终端里保活)。 |
| 查在线设备或账单 | 桌面端和 WebUI 可通过「[扫码查询](/guides/devices-and-billing/)」查看套餐总览和在线设备。下线设备或拉取历史账单需要 [CAS 密码](#账号密码托管)。 |
| 自动同步账单 | 选择能读取 CAS 密码的配置，单独授权[自动同步](/guides/devices-and-billing/#保存和自动同步)。仅 Windows 桌面版可从系统凭据库读取密码进行同步。其他平台和独立 WebUI 可用环境变量或受限文件。 |

## 账号密码托管

1. 打开「账号配置 → 新增配置」，填写配置名和学号或工号，凭据用途选「统一身份认证密码（CAS）」。
2. 选择密码的保存方式。桌面端默认使用系统凭据库，例如 Windows 凭据管理器、macOS 钥匙串或 Linux Secret Service。独立 WebUI 和 Docker 默认「每次输入」，也可引用环境变量或受限文件。受限文件保存在运行服务的机器上，内容未加密。
3. 在「首页」选中配置，点「托管登录」或「临时输入登录」。CLI 用户可先[建立配置](/getting-started/cli/#7-条常用命令)，再执行 `ipgw-meta login`（默认 `-m password`）。

保存配置后，按需分别授权[自动重连](/guides/network-and-reconnect/)和[账单自动同步](/guides/devices-and-billing/#保存和自动同步)。修改凭据来源或用途后，请按提示重新授权。

忘记 CAS 密码时，可前往学校的[密码重置页面](https://pass.neu.edu.cn/tpass/pwd)。

## 智慧东大 App 或微信 / 企业微信扫码

在「首页」的「临时登录」区点「扫码登录」，填写学号或工号。客户端会用它核对最终在线账号。点「继续登录」，选择扫码渠道，用对应的 App 扫码并确认，再回到客户端查看结果。

在交互终端中，先为学号建立账号配置。已有配置可跳过这一步。以下示例用 `prompt` 保存账号，需要密码时才询问。请将 `20260001` 换成自己的学号。

```bash
ipgw-meta profile add campus --username 20260001 --credential-provider prompt --default
```

按扫码渠道选一条命令运行。

```bash
ipgw-meta login -m qr                       # 默认使用智慧东大 App
ipgw-meta login -m qr --qr-provider wechat  # 微信 / 企业微信
```

终端显示不完整时，可在可信的交互环境下追加 `--qr-image`。CLI 会把二维码暂存为仅当前用户可访问的 PNG，登录完成、失败或取消后自动删除。请在本机打开，不要转发二维码。详见[扫码与短信交互规范（ADR-0032）](https://github.com/UnbalancedCat/ipgw-meta/blob/v1.9.7/docs/architecture/decisions/ADR-0032-qr-providers-temp-image-and-sms-interaction.md)。

## 短信验证码

在「首页」选「短信登录」，或在交互终端运行 `ipgw-meta login -m sms`。按提示填写手机号，亲自查看并输入图形验证码，收到短信后输入 6 位验证码。CLI 会提示从哪里打开临时验证码图片，流程完成或取消后会清理图片。

:::note
扫码和短信验证码登录都需要人工操作。脚本、管道或 `--json` 模式收到 `interaction_required`（退出码 `7`）时，请转到交互终端。密码或扫码登录后若另外触发设备验证或短信验证，请到学校官方门户完成。
:::

## 官方 IPGW Key 免密登录

从[学校 IPGW Key 服务](https://ipgw.neu.edu.cn/ipgw-key/)获取自己的 IPGW Key，为它建立独立的账号配置，凭据用途选「IPGW Key（网关密钥）」。在桌面端或 WebUI 的「首页」选中配置后点「IPGW Key 登录」。在 CLI 中用 `--profile` 指定配置，下方以 `campus-key` 为例。

```bash
ipgw-meta --profile campus-key login -m key
```

请像保管密码一样保管 IPGW Key。无头服务器可用环境变量或受限文件（Unix 权限 `0600`），桌面端可用系统凭据库。详见 [IPGW Key 规范（ADR-0029）](https://github.com/UnbalancedCat/ipgw-meta/blob/v1.9.7/docs/architecture/decisions/ADR-0029-gateway-key-auth.md)。

IPGW Key 只能用于网关登录和 [CLI 前台保活](/guides/network-and-reconnect/#在终端里保活)。桌面端和 WebUI 的自动重连、账单自动同步都需要 CAS 密码。要查[在线设备或账单](/guides/devices-and-billing/)，请另选自助服务支持的认证方式。

## 一次性临时登录

在「首页」的「临时登录」区点「扫码登录」「密码登录」「IPGW Key 登录」或「短信登录」。填写目标学号或工号，按需选择「出口网卡」，再点「继续登录」。

默认只使用一次。用 CAS 密码或 IPGW Key 登录时，还可以勾选「登录验证成功后保存为配置」。只有本次登录成功且最终在线账号匹配时才会保存，不会覆盖同名配置。桌面端使用系统凭据库，独立 WebUI 使用服务端受限文件。

各方式的适用范围和校园网验证情况见[认证能力](/guides/security/#认证能力)。
