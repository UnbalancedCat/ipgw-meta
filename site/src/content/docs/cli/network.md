---
title: 网络诊断
searchTitle: 用命令行扫描网卡与诊断校园网出口
description: 用 network list 和 network scan 查看本机 IPv4 地址，检查所有网卡或指定出口的网关状态和在线账号。
---

有线和无线网络同时连接时，可以先列出本机地址，再选择要查的出口。如果连网关都访问不了，先做[离线检查和匿名探测](#离线检查和匿名探测)。

## 枚举和扫描

```bash
ipgw-meta network list
ipgw-meta network scan
```

`network list` 只列出本机已启用的非回环网卡及其 IPv4 地址。`network scan` 默认使用 `--scope all`，逐个向网关查询这些地址的在线状态。即使某个出口超时，客户端也会记下该项错误，继续检查其他地址。

**单独指定 `--bind-ip` 不会缩小扫描范围。** 如果只想查无线网卡，先从列表中找到它的 IPv4 地址，再把下面的示例地址换成该地址。请同时传入 `--scope bound` 和 `--bind-ip`。

```bash
ipgw-meta network scan --scope bound --bind-ip 10.10.24.108
```

`bound` 要求命令中明确给出本机可用的 IPv4，不能沿用账号配置里的绑定。找不到匹配项或有多个匹配项时，命令会在发出请求前停止，退出码为 `2`。

## 离线检查和匿名探测

```bash
ipgw-meta doctor
ipgw-meta doctor --probe
```

`doctor` 检查配置、网卡绑定、凭据引用和文件权限，不读取凭据值。加上 `--probe` 后，客户端还会匿名查询一次网关状态。看到 `session=offline` 说明网关回应了请求，即使没有账号在线，探测也可以通过。

只有警告时退出码为 `0`。检查失败时，首个错误决定退出码。配置问题为 `2`，网络问题为 `3`，协议问题为 `6`。可按[代理与网关排障](/guides/proxy/)中的步骤定位失败原因。
