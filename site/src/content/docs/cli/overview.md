---
title: 命令行概览
searchTitle: 校园网命令行手册与入口选择
description: 了解 ipgw、ipgw-meta 和 ipgw-legacy 的区别，查看命令帮助与版本，为交互终端和自动化脚本选择输出方式。
---

第一次使用，建议从 `ipgw-meta` 开始。直接运行它只会查询状态或显示帮助。要沿用旧脚本，请先查看 [`ipgw` 的分发模式](/cli/legacy/)，因为 `ipgw-legacy` 不带参数就会尝试登录。

## 从任务开始

- 还没安装客户端？先看[命令行客户端](/getting-started/cli/)，再按[快速上手](/cli/start/)核对网络和账号。
- 想查某个参数？[命令速查](/cli/commands/)列出了完整语法和退出码。脚本可以用 `--json` 读取[结构化结果](/developer/json/)。
- 需要让服务器断线后自动登录？先确认[无人值守的条件](/guides/security/#无人值守)，再设置[保活](/cli/keepalive/)。

手册中的学号和 IP 地址都是虚构示例。运行命令前，请把 `campus`、`server` 换成你自己的账号配置名。

## 帮助和版本

```bash
ipgw-meta --version
ipgw-meta help login
ipgw-meta profile edit --help
```

本版的版本信息是 `IPGW-Meta v1.9.7`。如果显示旧版本，先[检查终端实际调用的程序](/getting-started/cli/#升级后仍显示旧版本)。

后两条命令分别列出登录和编辑配置的选项。任何一级子命令后面都可以加 `-h` 或 `--help`。查看帮助和版本无需联网。

## 查看横幅

```bash
ipgw-meta logo --style ascii
```

用 `-s` 或 `--style` 选择 `pixel`、`shade` 或 `ascii`。省略时随机显示一种，选 `all` 可以看完三种。

客户端先读取环境变量 `COLUMNS` 中的正整数，再尝试获取终端宽度。两者都不可用时，按 100 列排版。宽度达到 94 列时，三种样式都能完整显示图标和文字。窗口较窄时只显示字标或单行标题，禁用颜色时只显示纯文本版本信息。
