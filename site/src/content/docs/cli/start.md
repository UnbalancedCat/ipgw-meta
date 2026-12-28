---
title: 快速上手与状态
searchTitle: 用命令行检查校园网状态并扫码登录
description: 从 ipgw-meta status 开始，了解网关在线状态和出口地址，创建第一个账号配置并在交互终端扫码登录。
---

安装好[命令行客户端](/getting-started/cli/)后，先连上校园网。即使还没保存账号，也可以检查本机配置和网关状态。

## 核对环境

```bash
ipgw-meta doctor
ipgw-meta status
```

`doctor` 在本机检查配置和网卡。`status` 查询当前网络出口的网关状态，无需输入密码。假如终端显示以下两行，说明网关可以访问，但这个出口还没有账号在线。

```text
Network:  reachable
Session:  offline
```

`status` 的退出码 `0` 表示查询成功。要判断谁在上网，请看 `Session` 是否为 `online`，再核对 `Username`。如果状态是 `unknown`，先[检查网络](/cli/network/)。

同时连接有线和无线网络时，可以给 `status` 加上 `--bind-ip 10.10.24.108`，把示例地址换成本机要查的 IPv4。已有账号配置时，`--profile campus` 可以沿用其中的出口设置。

## 建立第一个配置

把 `20260001` 换成自己的学号或工号。`campus` 是给这份配置起的名字。已有同名配置时，先用 [`profile show`](/cli/profiles/#查看与选择) 核对，确认无误后跳过第一条命令。

```bash
ipgw-meta profile add campus --username 20260001 --credential-provider prompt
ipgw-meta login --profile campus --method qr
ipgw-meta status --profile campus
```

`prompt` 表示需要密码时再询问。这里选择扫码登录，按终端提示扫码确认后，用最后一条命令检查在线状态和账号。关闭终端不会断开连接，结束上网时可以主动[注销](/cli/login/#注销本机出口)。
