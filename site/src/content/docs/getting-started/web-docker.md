---
title: NAS 与 Docker WebUI
searchTitle: 用 Docker 在 NAS 上部署东北大学校园网 WebUI
description: 用 Docker Compose 在 NAS 或软路由上部署 IPGW-Meta，或直接运行独立 WebUI。了解网络模式、数据存放和跨设备 HTTPS 访问。
---

想用手机管理 NAS、软路由或服务器的校园网连接？在这台设备上运行 `ipgw-web`，再用电脑或手机浏览器打开 WebUI。登录校园网的是**运行服务的设备**，你可以远程设置[自动重连](/guides/network-and-reconnect/)和查看[账单历史](/guides/devices-and-billing/)。

Linux x64 和 ARM64 可用 [Docker Compose 部署](#用-docker-compose-部署)。不使用容器时，可以[安装独立 WebUI](#安装独立-webui)。

<a href="/#demo" data-demo-scene="mobile">体验移动 WebUI</a>

## 在手机上切换页面

部署完成后，用手机浏览器打开 WebUI 的 HTTPS 地址，无需安装 App。点底部的「状态」「配置」或「系统」切换分组，也可以按住底栏左右拖动，看到目标选项高亮后松手。再点顶部标题进入对应页面。标题显示不全时，可左右滑动标题栏。

- 在「状态 → 套餐与账单」查看流量，在「状态 → 在线设备」核对设备。
- 在「配置 → 自动重连」查看和管理重连规则。
- 在「系统 → 关于」核对界面和内核版本。

## 用 Docker Compose 部署

首页[下载与安装](/#install)中的「Docker」命令只拉取镜像。启动服务时请在 `.env` 中使用同一镜像标签。以下以 `0.2.4-beta` 为例，其他版本请选对应的 Compose 模板和标签。

1. 将仓库的 [docker-compose.yml](https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/ui-v0.2.4-beta/docker-compose.yml) 和 [.env.example](https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/ui-v0.2.4-beta/.env.example) 下载到 NAS 上的独立目录。
2. 将 `.env.example` 复制为 `.env`，只允许部署者读写。设置 `IPGW_IMAGE_TAG=0.2.4-beta` 可固定镜像版本，保留 `beta` 则会在拉取时跟随最新测试版。
3. 用密码管理器生成至少 12 个字符的强随机令牌，在 `.env` 中设为 `IPGW_WEB_TOKEN`。它只用来管理 WebUI，请勿填写统一身份认证（CAS）密码或 IPGW Key。
4. 模板使用 `network_mode: host`，容器能看到宿主机网卡，默认在所有接口监听 `19234` 端口。启动前请限制端口访问范围，并按下文[配置 HTTPS 反向代理](#为跨设备访问配置-https)。
5. 运行下面的命令，再用 HTTPS 地址打开 WebUI，输入管理令牌登录。

   ```bash
   docker compose up -d
   ```

**重连规则**

模板启用了 `--keepalive`。如果还没有保存任何规则，服务启动时会启用「默认网卡」规则。如果已经保存了规则，服务会沿用每条规则各自的开关状态。升级前请在「配置 → 自动重连」核对规则和授权。

容器内新增配置默认选「每次输入」。要自动重连，请通过受限文件或环境变量提供 CAS 密码，再[单独授权重连规则](/guides/network-and-reconnect/)。

**数据目录**

模板把宿主机的 `./data` 挂载到容器的 `/data`，用于保存配置和运行数据。镜像启动时按 `PUID` 和 `PGID` 设置目录属主，将权限设为 `0700`，再以非 root 身份运行。两项默认都是 `1000`，如需调整，请填写 NAS 用户和用户组的非零 ID。

**镜像与端口**

默认从 Docker Hub 拉取 `unbalancedcat/ipgw-meta:beta`。如需使用 GHCR，把 Compose 的 `image` 改为 `ghcr.io/unbalancedcat/ipgw-meta/ipgw-web:${IPGW_IMAGE_TAG:-beta}`。用 `IPGW_WEB_PORT` 可以同时更改监听端口和容器健康检查端口。

### 排查保活锁

如果多张网卡都提示「无法取得保活锁」，先核对容器实际运行的镜像版本。

- **`0.2.4-beta` 及以上** 默认把保活锁放在 `/data/.config/ipgw-meta-locks`。保留原来的 `/data` 挂载即可。已显式设置 `XDG_CONFIG_HOME: /data/.config` 的部署可以保留这行。
- **`0.2.0-beta` 至 `0.2.3-beta`** 在 Compose 服务的 `environment` 下加入 `XDG_CONFIG_HOME: /data/.config`，然后[重建容器](#更新-docker-镜像)。

若仍然暂停，检查运行用户能否在配置目录创建文件，以及文件系统是否支持文件锁。自定义 `XDG_CONFIG_HOME` 时请使用容器内的绝对路径。同一出口的任务应共用锁目录。修好后手动重试，网络变化不会自动恢复这类暂停。

看到「出口被占用」时，先确认是否已经有其他任务在管理这个出口，详见[恢复重连规则](/guides/network-and-reconnect/#规则暂停后怎么恢复)。

## 为跨设备访问配置 HTTPS

1. 用 Caddy、Nginx 或 Nginx Proxy Manager 提供 HTTPS 入口。限制 WebUI 后端端口，只允许受信任的代理访问。
2. 在 `.env` 中设置 `IPGW_WEB_TRUST_PROXY=true`，并将 `IPGW_WEB_TRUSTED_PROXIES` 限定为代理连接服务时使用的来源 IP 或 CIDR。启用代理支持却留空地址范围，会信任任意来源的转发头。
3. 让代理覆盖客户端传入的转发头，将 `X-Forwarded-Proto` 设为 `https`，并写入浏览器访问的外部主机名和端口。修改配置后重建容器。

命令行或环境变量指定的设置在「设置与安全 → 反向代理与访问安全」中会显示为锁定。详见[反向代理配置](/guides/web-service/#反向代理)。

:::caution
请勿通过明文 HTTP 提交管理令牌、账号密码或 IPGW Key。实例管理员可以读取服务端保存的账单历史和未加密的受限文件。共享 WebUI 前请核对访问范围。
:::

<!-- 保留旧版安装指南和浏览器书签使用的章节地址。 -->
<span id="直接安装纯-go-webui"></span>

## 安装独立 WebUI

在首页[下载与安装](/#install)选择「独立 WebUI」，按运行服务的设备选择 Windows x64、macOS Apple Silicon、Linux x64 或 Linux ARM64。

- **在线安装**可直接复制对应的 PowerShell 或 Bash 命令，检查来源后运行。命令已指定只安装 WebUI。
- **离线安装**请先[校验压缩包并解压](/guides/verify/#gui-与-webui)。Windows 运行 `ipgw-web.exe`，Linux 和 macOS 运行 `ipgw-web`。

如果想先检查安装脚本，再让脚本联网下载并校验压缩包，请下载脚本和同版本的 `SHA256SUMS`。按[安装说明](/getting-started/desktop-gui/#使用安装脚本)核对脚本的 SHA-256 后，运行对应命令。下文以 [ui-v0.2.4-beta](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/ui-v0.2.4-beta) 为例，版本参数要与脚本一致。

**Windows PowerShell**

```powershell
.\install-ui.ps1 -Version ui-v0.2.4-beta -Component web
```

**Linux 与 macOS**

```bash
bash ./install-ui.sh --version ui-v0.2.4-beta --component web
```

通过脚本安装后，运行下方命令启动服务。Windows 用户请先重新打开终端。Linux 或 macOS 上如果 `~/.local/bin` 还没加入 `PATH`，可用 `~/.local/bin/ipgw-web` 启动。

```bash
ipgw-web
```

服务默认只监听本机回环地址，可在本机浏览器打开 `localhost:19234` 查看界面。跨设备访问前，请配置管理令牌和 HTTPS 入口。更改监听地址或从文件读取令牌的步骤见 [WebUI 启动参数](/guides/web-service/#启动参数)和[凭据安全说明](/guides/security/)。

直接运行 `ipgw-web` 时，`--keepalive` 默认关闭。没有已保存的规则时，「默认网卡」规则初始为关闭。已有规则仍按各自的开关状态运行。要暂停重连，请在「自动重连」中关闭对应规则。

## 更新 Docker 镜像

使用浮动标签 `beta` 时，拉取新镜像并重建容器。需要固定版本时，在 `.env` 中给 `IPGW_IMAGE_TAG` 填入具体标签，例如 `0.2.4-beta`。升级前保留 `./data` 挂载和原有 `.env` 配置。

```bash
docker compose pull && docker compose up -d
```
