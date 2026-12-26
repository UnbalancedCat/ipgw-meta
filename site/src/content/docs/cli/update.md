---
title: 更新与卸载
description: 检查 CLI 新版本，确认更新位置，了解卸载后保留的配置和凭据。
---

`ipgw-meta update` 一次更新 `ipgw`、`ipgw-meta` 和 `ipgw-legacy` 三个命令行入口。桌面端和 WebUI 需要[单独更新](/changelog/ui/)。

## 检查更新

```bash
ipgw-meta --version
ipgw-meta update --check
```

第一条显示正在运行的版本。第二条查询最新发布版，不会安装。看到 `up_to_date` 就无需操作。看到 `update_available` 时，先阅读[更新日志](/changelog/cli/)，再运行 `ipgw-meta update`，核对版本后确认。

非交互环境或 JSON 模式下，实际安装更新需要显式传入 `-y` 或 `--yes` 来跳过确认。请先核对脚本调用的程序和安装目录。

更新时客户端会校验发布归档。通过官方脚本安装的版本沿用原安装目录和命令入口目录。手动解压运行的版本会在程序所在目录更新三个入口。校验失败时请停止安装，按[安装包与校验](/guides/verify/)核对文件。

更新后重新打开终端，分别运行 `ipgw -V`、`ipgw-meta -V` 和 `ipgw-legacy -V`。三者应显示同一目标版本。若有入口仍显示旧版本，请[检查命令搜索路径](/getting-started/cli/#升级后仍显示旧版本)。

## 卸载范围

先停止正在运行的保活任务和相关服务。通过安装脚本安装的用户，请按[卸载步骤](/getting-started/cli/#卸载)使用已验证的脚本。安装时自定义过目录的，卸载时请传入原来的目录参数。

卸载脚本会保留账号配置和系统凭据库中的凭据。卸载后如果仍能运行 `ipgw`，请检查 `PATH` 中是否还有其他安装。
