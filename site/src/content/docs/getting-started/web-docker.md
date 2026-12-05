---
title: NAS 与 Docker WebUI
description: 用 Docker Compose 在 NAS 或软路由部署 WebUI，或在本机直接运行 ipgw-web，并配置 HTTPS 访问。
---

`ipgw-web` 在接入校园网的 NAS、软路由或服务器上运行，用浏览器管理登录和[自动重连](/guides/network-and-reconnect/)。Docker 镜像支持 Linux amd64 和 arm64。也可单独安装内嵌网页的纯 Go 程序。

## 用 Docker Compose 部署

1. 将仓库的 [docker-compose.yml](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docker-compose.yml) 和 [.env.example](https://github.com/UnbalancedCat/ipgw-meta/blob/main/.env.example) 下载到 NAS 上的同一个目录。
2. 在该目录复制环境变量模板，然后在自己的终端生成管理员令牌。

   ```bash
   cp .env.example .env
   openssl rand -hex 24
   ```

   编辑 `.env`，将下方占位值替换为刚生成的随机字符串。使用群晖、极空间等图形化 Compose 界面时，填入生成的值即可。

   ```dotenv
   IPGW_WEB_TOKEN=<强随机令牌>
   ```

3. 保留模板中的 `network_mode: host`，让容器能够枚举宿主机网卡。使用浏览器跨设备访问时，先按下文配置 HTTPS 反向代理。
4. 启动服务，再用配置好的 HTTPS 地址打开 WebUI，输入管理员令牌登录控制台。

   ```bash
   docker compose up -d
   ```

默认使用 Docker Hub 的 `unbalancedcat/ipgw-meta:beta`。如需改用 GHCR，把 Compose 的 `image` 改为 `ghcr.io/unbalancedcat/ipgw-meta/ipgw-web:${IPGW_IMAGE_TAG:-beta}`。默认端口为 `19234`，用 `IPGW_WEB_PORT` 可一起调整监听端口和容器健康检查端口。

:::note
模板把宿主机的 `./data` 挂载到容器的 `/data`，用于保留配置和运行数据。镜像启动时按 `PUID` / `PGID` 调整目录属主和 `0700` 权限，再以非 root 用户运行。两项默认都是 `1000`，按 NAS 用户的 ID 调整时请选择非零值。容器里创建账号配置请选择 `file`（`0600` 权限文件）或 `env`（环境变量引用）。
:::

## 为跨设备访问配置 HTTPS

- 用 Caddy、Nginx 或 Nginx Proxy Manager 提供 HTTPS，再转发到 WebUI 的 `19234` 端口。让后端端口只对代理可达，浏览器从 HTTPS 入口提交令牌或校园网凭据。
- 在 Compose 的 `environment` 中启用 `IPGW_WEB_TRUST_PROXY_HTTPS: "true"` 并重建容器。让代理覆盖 `X-Forwarded-Proto` 为 `https`，并保留浏览器访问时的 `Host`（含端口）。
- 对 Nginx Proxy Manager，在「高级」中按参考配置设置 `Host $http_host` 和 `proxy_buffering off;`，保证写操作的同源校验和扫码、状态等实时推送正常。查看 [HTTPS 反代配置](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/reference/webui.md#反向代理-https-配置nginx-proxy-manager--caddy--nginx)。

:::caution
WebUI 绑定非回环地址时，管理员令牌至少需要 12 个字符。把实际令牌留在受保护的部署环境中。局域网明文 HTTP 下会拦截在网页里提交的密码与 Key，短信登录也要求本机访问或 HTTPS。
:::

## 直接安装纯 Go WebUI

只用浏览器管理一台机器时，可以单独安装 `ipgw-web`。安装脚本从 `ui-v*` 版本线下载并校验程序。

**Windows PowerShell**

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.ps1))) -Component web
```

**Linux 与 macOS**

```bash
curl -fsSL https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.sh | bash -s -- --component web
```

Windows 安装后重新打开终端。运行下方命令启动服务。Linux 或 macOS 上如果 `~/.local/bin` 还没加入 `PATH`，可用 `~/.local/bin/ipgw-web` 启动。

```bash
ipgw-web
```

默认监听本机回环地址的 `19234` 端口。在同一台设备的浏览器打开 `http://localhost:19234`。如需改监听地址或从文件读取管理员令牌，见 [WebUI 启动参数](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/reference/webui.md#启动参数与环境变量)和 [WebUI 安全边界](https://github.com/UnbalancedCat/ipgw-meta/blob/main/docs/architecture/security.md#sec-webui-001webui-与保活安全边界)。

## 更新 Docker 镜像

使用浮动标签 `beta` 时，拉取新镜像并重建容器。需要固定版本时，在 `.env` 中给 `IPGW_IMAGE_TAG` 填入具体标签，例如 `0.1.5-beta`。

```bash
docker compose pull && docker compose up -d
```
