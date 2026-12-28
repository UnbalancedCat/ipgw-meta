---
title: 账号与配置
searchTitle: 命令行账号配置与凭据管理
description: 用 ipgw-meta profile 创建和选择账号配置，设置默认账号与凭据来源，迁移旧配置并在新设备上重新关联凭据。
---

学号或工号是你的校园网账号。账号配置（Profile）给它起一个本机名称，例如 `campus`，并记录使用哪个网络出口、如何读取凭据。命令中的 `--profile` 后面填写配置名。

## 查看与选择

```bash
ipgw-meta profile list
ipgw-meta profile show campus
```

先在列表中找到配置名，再用 `profile show` 核对这份配置的账号和出口。省略名称时查看默认配置。

如果列表中有 `campus` 和 `server`，想让今后的命令默认使用 `campus`，可以运行 `ipgw-meta profile default campus`。切换默认配置不会更改当前在线账号。

## 新建与编辑

把 `20260001` 换成自己的学号或工号。下面的 `prompt` 表示需要凭据时再询问，配置文件中不保存密码。

```bash
ipgw-meta profile add campus --username 20260001 --credential-provider prompt
```

在桌面交互终端省略 `--credential-provider` 时，客户端默认尝试使用系统凭据库（`keyring`）。选用环境变量（`env`）或受限文件（`file`）时，用 `--credential-ref` 填写变量名或文件的绝对路径。请勿将凭据值写入命令。

已有配置可以单独修改。例如，把默认扫码渠道改为微信 / 企业微信，并在其他账号在线时拒绝换号。

```bash
ipgw-meta profile edit campus --qr-provider wechat --switch refuse
```

| 要修改的设置 | `profile edit` 选项 |
| --- | --- |
| 固定网络出口 | `--network-bind-ip` 后填本机 IPv4，`--clear-bind-ip` 取消绑定 |
| 扫码偏好 | `--qr-provider neu` 选择智慧东大 App，`--clear-qr-provider` 清除偏好 |
| 默认配置 | 追加 `--default`，同时把这份配置设为默认 |
| 系统凭据库中的凭据 | 在交互终端用 `--rotate-credential` 更新，仅适用于 `keyring` |

一次编辑不能同时设置和清空同一项。删除配置前先停止使用它的保活任务。`profile remove NAME` 只删除指定配置，系统凭据库里的条目、环境变量和凭据文件需另行管理。

## 迁移旧配置

同一台机器从旧版升级时，先查看迁移预览，再逐项确认来源、配置名和凭据存放方式。

```bash
ipgw-meta profile migrate
```

确认后请记下备份位置。遇到重名或其他冲突时，参阅[检查冲突与备份](/getting-started/migration/#检查冲突与备份)。

在非交互环境或 JSON 模式下迁移，需要传入 `--yes`，并为每份待迁移配置各指定一次 `--credential`。只接受环境变量名或受限文件的绝对路径，例如 `--credential campus=env:IPGW_PASSWORD`。请事先准备好相应的变量或文件。

## 跨机导入导出

在原机器导出 `campus`，文件名请选一个尚不存在的名称。要导出全部配置，把 `--profile campus` 换成 `--all`。

```bash
ipgw-meta profile export profiles.json --profile campus
```

文件含有学号或工号，请通过私有渠道传到目标机器。导出文件不含凭据及其引用，也不携带网卡绑定或换号授权。在目标机器上先预览导入。

```bash
ipgw-meta profile import profiles.json
```

预览时核对新增项和重名项。默认遇到重名会停止整批导入，可用 `--skip-existing` 跳过已有配置。为每份新增配置重新指定凭据来源，例如 `--credential campus=prompt`。确认预览无误后，在同一条导入命令末尾加 `--yes` 写入。导入的配置默认使用系统路由并拒绝换号。
