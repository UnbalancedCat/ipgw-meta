---
title: 换机与旧版迁移
searchTitle: 换机迁移账号配置与升级旧版 ipgw
description: 用命令行导出和导入校园网账号配置，从 neucn/ipgw 迁移旧版设置，在新设备重新关联凭据并核对登录状态。
---

已经在使用 IPGW-Meta，换电脑时可以用 CLI `v1.9.7` [导出和导入账号配置](#把账号配置转到另一台电脑)。如果原来用的是 `neucn/ipgw`，请在保留旧配置的电脑上[运行交互迁移](#运行交互迁移)。

## 把账号配置转到另一台电脑

账号是你的学号或工号。账号配置（Profile）保存登录方式等设置，同一账号可以有多份配置。下面把名为 `campus` 的配置转到新电脑，登录时再询问密码。

1. 在原电脑导出到一个尚不存在的文件。要导出全部配置，将 `--profile campus` 换成 `--all`。

   ```bash
   ipgw-meta profile export profiles.json --profile campus
   ```

2. 导出文件含有账号信息，请通过私有渠道传到新电脑。在新电脑上运行下面的命令，只预览将要新增的配置和同名冲突。

   ```bash
   ipgw-meta profile import profiles.json
   ```

3. 为每份新配置选择凭据方式。确认预览无误后，加上 `--yes` 执行导入。遇到同名配置时整批导入会停止，如需保留原配置并继续导入其他项，可加 `--skip-existing`。

   ```bash
   ipgw-meta profile import profiles.json --credential campus=prompt --yes
   ipgw-meta profile list
   ```

4. 在新电脑重新设置网卡绑定和凭据。要改用系统凭据库，运行 `ipgw-meta profile edit campus --credential-provider keyring` 并按提示操作。

导出文件不包含凭据、凭据引用、网卡地址或换号授权。新导入的配置使用系统默认路由，自动换号默认关闭。桌面端和 WebUI 的自动重连与账单同步需在目标机重新授权。账单历史请另行[导出和导入 ZIP](/guides/devices-and-billing/#保存和自动同步)。

## 运行交互迁移

1. 先[安装新版 CLI](/getting-started/cli/)，用原来保存 `~/.ipgw` 配置的系统账号打开终端。运行 `ipgw -V` 和 `ipgw-meta -V` 确认版本。若仍指向旧程序，请先[调整终端的查找顺序](/getting-started/cli/#升级后仍显示旧版本)，保留原配置文件。
2. 运行迁移命令，查看脱敏预览，核对来源、配置名和冲突提示。

   ```bash
   ipgw-meta profile migrate
   ```

3. 按提示为每个待迁移账号选择下表的凭据方式，再核对最终预览并确认。如果旧密码可以导入，且桌面环境能访问系统凭据库，优先选择 `keyring`。
4. 用 `ipgw-meta profile list` 确认账号已导入。有多份配置时，可用 `ipgw-meta profile default campus` 设定默认项，把 `campus` 换成实际配置名。接入校园网后，按所选方式[登录](/guides/auth-methods/)，再运行 `ipgw-meta status` 确认在线账号。

## 选择凭据存储位置

| 方式 | 迁移时会做什么 |
| --- | --- |
| `keyring` | 确认后将旧密码写入系统凭据库的新条目。支持 Windows 凭据管理器、macOS 钥匙串和 Linux Secret Service。 |
| `file` | 只登记绝对文件路径。请单独准备凭据文件，Unix 权限设为 `0600`，Windows 用 ACL 限制为当前用户及必要系统主体。 |
| `env` | 只登记环境变量名，由运行客户端的环境提供变量值。 |
| `prompt` | 需要凭据时再询问，适合在交互终端手动输入。 |

:::note
NAS、容器和未解锁的桌面会话可能无法访问系统凭据库，此时可选择 `file` 或 `env`。非交互迁移需要加上 `--yes`，并为每份配置指定环境变量名或凭据文件的绝对路径。查看 [CLI 迁移参数](/cli/profiles/#迁移旧配置)。
:::

## 检查冲突与备份

如果预览提示同名冲突，请先对照已有配置，确认要保留哪一份。解决冲突后重新运行迁移命令。迁移成功后，终端会显示备份位置，通常在新配置目录的 `migration-backups/` 下。

:::caution
旧配置及其完整备份可能仍含可还原的密码。请保存在只有自己可访问的位置，确认新版可用且无需回退后再清理。新版 `config.yaml` 记录的是凭据引用。查看[配置迁移手册](/cli/profiles/#跨机导入导出)。
:::
