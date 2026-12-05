---
title: 旧版迁移
description: 从 neucn/ipgw 导入已保存的账号配置，选择凭据存储位置，并验证迁移结果。
---

从原版 `neucn/ipgw` 换到 IPGW-Meta 时，可以把旧 `~/.ipgw` 里的账号与网卡配置导入新版。每份保存的账号配置称为一个 Profile，记录学号、可选的绑定网卡 IP 和凭据引用。

## 运行交互迁移

1. 先[安装新版 CLI](/getting-started/cli/)，以保存旧配置的同一系统用户打开终端。
2. 运行迁移命令，查看脱敏预览，核对来源、配置名和冲突提示。

   ```bash
   ipgw-meta profile migrate
   ```

3. 按提示为每个待迁移账号选择下表的凭据方式，再核对最终预览并确认。在桌面上，如果来源中有可导入的旧密码，优先选择 `keyring`。
4. 用 `ipgw-meta profile list` 确认账号已导入。有多份配置时，可用 `ipgw-meta profile default campus` 设定默认项，把 `campus` 换成实际配置名。接入校园网后，按所选方式[登录](/guides/auth-methods/)，再运行 `ipgw-meta status` 确认在线账号。

## 选择凭据存储位置

| 方式 | 迁移时会做什么 |
| --- | --- |
| `keyring` | 确认后把可导入的旧密码写入新的系统凭据项，例如 macOS 钥匙串（Keychain）、Windows 凭据管理器（Credential Manager）或可访问的 Linux Secret Service。 |
| `file` | 只登记绝对文件路径。请单独准备凭据文件，Unix 权限设为 `0600`，Windows 用 ACL 限制为当前用户及必要系统主体。 |
| `env` | 只登记环境变量名，由运行客户端的环境提供变量值。 |
| `prompt` | 保存登录时再询问的设置，适合在交互终端每次手动输入。 |

:::note
NAS、容器和未解锁的系统会话可能无法访问凭据库，此时可选择 `file` 或 `env`。非交互迁移需要 `--yes`，并为每个待处理的 Profile 提供一个明确的 `env` 或绝对 `file` 映射。查看 [CLI 迁移参数](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/reference/cli.md#迁移旧配置)。
:::

## 检查冲突与备份

迁移遇到同名配置冲突时，先根据预览核对现有配置，再处理冲突并重跑。成功后，终端会报告受限备份的位置，通常在新配置目录的 `migration-backups/` 下。

:::caution
旧配置及其完整备份可能仍含可还原的密码。请保存在只有自己可访问的位置，确认新版可用且无需回退后再清理。新版 `config.yaml` 记录的是凭据引用。查看[配置迁移手册](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/operations/config-migration.md)。
:::
