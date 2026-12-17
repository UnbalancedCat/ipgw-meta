# 发布操作手册

本文档说明 IPGW-Meta 的自动化验证、打包与发布流程。

## 自动化门禁（CI）

每个 PR 和 `main` 推送必须通过 `.github/workflows/ci.yml` 与 `.github/workflows/native-install.yml`：

```text
go test ./...        (Linux / Windows / macOS)
go test -race ./...  (Linux)
go vet ./...
actionlint
gitleaks             (规则自检 + 全历史秘密扫描)
make all             (六平台三入口交叉编译)
native-install       (六平台原生安装与回滚覆盖：三平台完整套件 + 三平台 smoke)
```

### v1.9.x 候选验收

按[内部版本记录](../upgrade/internal-versions.md)区分本地验证包与公开版本。内部包不打发布标签、不推送到 GitHub Releases 或 Docker。公开标签中的 `x` 必须换成最终通过验收的补丁号。

按 [v1.9 CLI 换机验收清单](v1.9-cli-verification.md)记录测试提交号、适用环境和逐项结果。

发布前复查[待办池](../upgrade/backlog.md)，在 Linux SSH 环境分别验证受限文件和环境变量托管的 Key / 密码保活。核对断网退避、恢复登录、其他账号在线时退出 5、Ctrl-C 不注销，以及与新版 UI 抢占同出口时退出 2。检查导入预览无写入、重新绑定后的单次登录及网关探测失败阶段。仅记录脱敏结果，未完成的现网项保持 `live_unverified`。同一候选提交须通过 [CLI 和 UI 联合验收](v1.9-cli-verification.md#6-联合发版必验项)。完成 PR 审阅、主线 CI 与原生安装矩阵后，先发布 `v1.9.x`，再发布 `ui-v0.2.0-beta`。复核 CLI 校验和、GUI 与独立 WebUI 包、Docker 双架构镜像和实际内核版本。旧 UI 不参与跨进程互斥。

发布说明提醒用户，网络流量改为十进制换算，旧版约 17.23 GB 的显示值可能变为 18.50 GB，原始字节未改变。明确触发全部规则的请求体变更、默认不保存历史以及共享实例的可见范围。

当前已发布 CLI [`v1.8.2`](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/v1.8.2) 与 UI [`ui-v0.1.16-beta`](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/ui-v0.1.16-beta)，本轮 UI 公开目标为 `ui-v0.2.0-beta`，当前内部验证使用协议内核 `v1.9.5`。两条发布线可独立或从同一已验收提交打标。

## CLI / SDK 发布包

通过 `make package`（调用 `scripts/release.sh`）生成六平台发布包，每个目标平台归档包含版本一致的：

- `ipgw`（模式分发器）
- `ipgw-meta`（现代 CLI）
- `ipgw-legacy`（1.x 兼容 CLI）
- `LICENSE`、`bundle-manifest.json` 与内部 `SHA256SUMS`

同时在 `release/` 根目录产出 `install.sh`、`install.ps1` 与顶层 `SHA256SUMS`。内外两份校验清单均对原始文件字节计算 SHA-256，摘要与文件名之间固定为两个空格，以兼容 Git Bash 与 Linux 构建环境。安装器在离线核验 SHA-256 后原子切换 `active` 指向，失败自动回滚。

## CLI / SDK 发布步骤

1. 确保变更已通过 PR 合入受保护的 `main`，且 CI 与原生安装检查全部通过。
2. 维护者在校园网环境对拟发布提交复核有线和 Wi-Fi 的登录、查询、注销、网关 QR、Gateway Key、网关主动短信及 `:8800` 密码主路径。留存提交或构建、平台、网络、方法、时间、脱敏结果与身份匹配记录。记录格式可参考 [v1.3.0 历史现网验收清单](daytime-verification-checklist.md)。
3. 维护者为 `main` 上通过验证的提交创建并推送带签名的版本 tag，以 `v1.8.0` 为例。

```bash
git tag -s v1.8.0 -m "Release v1.8.0"
git push origin v1.8.0
```

4. `.github/workflows/release.yml` 监听 `v*` tag 自动执行测试、静态检查、六平台打包、校验 `SHA256SUMS`，并发布 GitHub Release（附带全部归档、安装脚本与校验和）。
5. 在 Release Notes 中列出默认模式（升级保留已选模式，新装默认 `meta`）、配置迁移方式、已复核范围与已知限制。CLI 安全自更新自 `v1.5.0` 提供，主动网关短信登录自 `v1.7.0` 提供。密码或扫码后的被动短信挑战与设备验证仍为 `detected_only`，`:8800` 自助服务 QR / SMS 为 `live_unverified`。详见 [CLI 参考](../reference/cli.md) 和 [认证能力矩阵](../compatibility/auth-capabilities.md)。

## UI 与 Docker 发布

应用版本来自 `ui-v*` 标签。GUI、独立 WebUI 与 Docker 共用 `internal/webui/version.go` 的内核版本值，内核变更时单独维护该值。自行构建默认显示源码构建标记，有 Git 构建信息时附短提交号。

- **GitHub Release `ui-v*`**。`.github/workflows/release-gui.yml` 共用一份构建后的前端，打包桌面 GUI、独立 `ipgw-web`、UI 安装脚本及 `SHA256SUMS`。带预发布后缀的 tag 发布为 GitHub prerelease，例如 [`ui-v0.1.16-beta`](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/ui-v0.1.16-beta)。
- **Docker `linux/amd64` / `linux/arm64`**。`.github/workflows/release-web-docker.yml` 在 `ui-v*` tag 推送时构建镜像，并发布到 GHCR `ghcr.io/unbalancedcat/ipgw-meta/ipgw-web` 及已配置发布凭据时的 Docker Hub `unbalancedcat/ipgw-meta`。预发布 tag 去掉 `ui-v` 前缀后用作固定镜像 tag（例如 `0.1.16-beta`），同时更新 `beta`。正式发布更新完整版本、次版本和 `latest`。镜像还带有 `sha-<短提交>`，无发布 tag 的手动构建使用 `edge`。手动重发时应选择与输入 `release_tag` 对应的运行 ref。见 [Docker 部署说明](../dockerhub.md)。

## UI 离线更新说明校验

本轮正式 UI 目标为 `ui-v0.2.0-beta`。维护 `web/src/release-notes.md` 的四组正文，客户端构建直接内置。发布流程通过 `scripts/render-ui-notes.py` 将同一文件填入 `.github/release-notes/ui-release.md.tmpl`。本地可以执行 `python -X utf8 scripts/render-ui-notes.py ui-v0.2.0-beta` 预览结果。模板标记不唯一、目标版本或内核版本不匹配时停止。后续变更发布目标时同步核对 `internal/webui/version.go`、工作流和版本测试。内部开发号不打标签。
