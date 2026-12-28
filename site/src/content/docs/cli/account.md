---
title: 流量与账单
searchTitle: 命令行查询校园网余额、流量和历史账单
description: 用 ipgw-meta account 查看套餐余额和流量，按页查询上网明细、结算账单与历史缴费记录。
---

想知道还剩多少余额，用 `account summary` 查看套餐。想核对某笔扣费或充值，直接查[月账单或缴费记录](#分页查询)。下文的 `campus` 请换成自己的[账号配置名](/cli/profiles/)。

## 套餐概览

```bash
ipgw-meta account summary --profile campus
```

`account` 与 `account summary` 等效。先核对 `Username`，再看已用流量 `Used Traffic` 和余额 `Balance`。如果没有显示余额，说明本次查询没有拿到这项数据，不能据此认定余额为零。

查询校园网自助服务默认使用统一身份认证（CAS）密码。IPGW Key 只能登录网关。

命令行查询套餐和历史记录时，也可以选择扫码（`-m qr`）或短信验证码登录（`-m sms`）。两种方式都要求交互终端，不能加 `--json`，且当前版本尚未完成校园网自助服务实测。建议优先使用 CAS 密码。扫码渠道和临时图片选项见[登录与注销](/cli/login/#登录当前出口)。

## 分页查询

下面三条命令分别查上网记录、月账单和缴费记录。每次只需运行你要查的那一条。

```bash
ipgw-meta account usage --profile campus --page 1
ipgw-meta account bills --profile campus --page 2
ipgw-meta account recharges --profile campus --page 1
```

| 命令 | 可以核对的内容 |
| --- | --- |
| `usage` | 每次连接的起止时间、用量和时长。时间按 UTC 显示 |
| `bills` | 各账期的费用 |
| `recharges` | 已入账的缴费记录。该命令不能付款 |

`--page` 从 `1` 开始，省略时读取第一页。示例中的 `bills` 读取第二页，如果没有记录，先回第一页核对。需要在本机长期保存和对比数据时，请看 WebUI 的[账单与历史](/guides/web-service/#账单与历史)。
