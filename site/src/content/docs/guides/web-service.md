---
title: WebUI 服务与数据
searchTitle: 独立 WebUI 的 HTTPS 反向代理与数据管理
description: 配置 ipgw-web 监听地址、管理令牌和反向代理，了解 Docker 数据目录、账号凭据和账单历史的保存方式。
---

WebUI 管理的是运行 `ipgw-web` 那台机器的网络。只在本机使用时，保留默认监听地址即可。要从手机或另一台电脑访问，请先按 [NAS 与 Docker WebUI](/getting-started/web-docker/) 准备数据目录和管理令牌，再配置 HTTPS 入口。

## 启动参数

| 参数 | 环境变量 | 用途 |
| --- | --- | --- |
| `--listen` | `IPGW_WEB_LISTEN` | 默认监听 `127.0.0.1:19234`。监听非回环地址时必须配置管理令牌 |
| `--web-config` | `IPGW_WEB_CONFIG` | 指定服务端配置文件 `ipgw-web.yaml`，只保存非敏感设置 |
| `--token-file` | `IPGW_WEB_TOKEN` | 参数填写受限文件的路径，环境变量填写令牌本身。请勿把令牌写入普通配置 |
| `--trust-proxy` | `IPGW_WEB_TRUST_PROXY` | 默认关闭，只在受控反向代理后启用 |
| `--trusted-proxies` | `IPGW_WEB_TRUSTED_PROXIES` | 填写可信代理的 IP 地址或 CIDR 网段，多项用逗号分隔 |
| `--allowed-origins` | `IPGW_WEB_ALLOWED_ORIGINS` | 额外允许的浏览器来源，按实际访问地址填写 |
| `--clickjacking-protection` | `IPGW_WEB_CLICKJACKING_PROTECTION` | 默认开启，限制其他页面嵌入 WebUI |

旧名称 `--trust-proxy-https` 与 `IPGW_WEB_TRUST_PROXY_HTTPS` 仍可识别。使用 Docker 时，`IPGW_WEB_PORT` 也影响健康检查。改端口后，请一并核对服务监听、代理转发和健康检查端口。

还没有保存规则时，`--keepalive` 控制启动时是否启用「默认网卡」规则。直接运行 `ipgw-web` 时默认关闭，Compose 模板则默认开启。已有规则时，服务按各条规则保存的开关、账号和出口运行，移除启动参数也不会停用它们。要暂停或修改规则，请打开[自动重连](/guides/network-and-reconnect/#按网卡和账号配置自动重连)。账单自动同步需另行授权。

## 反向代理

1. 只通过 HTTPS 对外提供服务。限制 WebUI 后端端口，只允许受信任的代理访问，避免将管理端口直接暴露到公网。
2. 在代理上核对外部域名。对于 HTTPS 入口，由代理将 `X-Forwarded-Proto` 设为 `https`，用 `Host` 或 `X-Forwarded-Host` 保留浏览器访问的主机名和端口。代理应清除或重写客户端自带的同名转发头、`X-Forwarded-Scheme` 和 `Forwarded`，防止外部请求伪造来源。
3. 在 WebUI 启用 `--trust-proxy` 时，同时用 `--trusted-proxies` 限定代理连接后端时使用的来源地址。留空会信任任意来源的转发头。如果代理改写了 `Host` 且无法传递原主机名，可用 `--allowed-origins` 添加实际访问的 HTTPS 来源。
4. 从浏览器登录并刷新页面，确认状态持续更新。若状态更新总是延迟或中断，请检查[事件流](/developer/events/)，关闭代理对事件流的缓冲，将读取超时设得比心跳间隔长。

## 账单与历史

在「设置与安全 → 账单与历史」按账号设置[保存和自动同步](/guides/devices-and-billing/#保存和自动同步)。临时查询的记录只在当前窗口可用。开启持久保存后，历史保存在服务端，同一实例的管理员可以读取。开启自动同步后，服务才会按计划查询已选类别。

使用 Compose 模板时，宿主机的 `./data` 对应容器内的 `/data`。更新容器前，确认挂载指向原来的数据目录并做好备份。看到临时存储告警时，先导出需要的记录，再检查剩余空间和目录写权限。

导出的 ZIP 和历史文件含个人数据，请放在仅授权用户能访问的目录中。换机后，先检查账号关联、流量统计周期和凭据授权，再恢复定期同步。
