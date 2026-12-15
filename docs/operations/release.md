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

### v1.9.0 候选验收

按 [v1.9 CLI 换机验收清单](v1.9-cli-verification.md)记录测试提交号、适用环境和逐项结果。

发布前复查[待办池](../upgrade/backlog.md)，在 Linux SSH 环境分别验证受限文件和环境变量托管的 Key / 密码保活。核对断网退避、恢复登录、其他账号在线时退出 5、Ctrl-C 不注销，以及与新版 UI 抢占同出口时退出 2。检查导入预览无写入、重新绑定后的单次登录及网关探测失败阶段。仅记录脱敏结果，未完成的现网项保持 `live_unverified`。UI 后端互斥改动随独立 UI 发布线验收。

当前已发布 CLI [`v1.8.2`](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/v1.8.2) 与 UI [`ui-v0.1.15-beta`](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/ui-v0.1.15-beta)，本轮 UI 发版候选为 `ui-v0.1.16-beta`，UI 内置协议内核版本保持 `v1.8.1`。两条发布线可独立或从同一已验收提交打标。

### v1.10.0 TUI 候选验收

按 [TUI 换机验收清单](v1.10-tui-verification.md)记录测试提交、终端与认证路径。重点复核 Linux SSH / tmux 的扫码、会话变更前复核、同机保活互斥和终端恢复。既有单次 CLI 的现网结果不替代 TUI 验收。

## CLI / SDK 发布包

通过 `make package`（调用 `scripts/release.sh`）生成六平台发布包，每个目标平台归档包含版本一致的：

- `ipgw`（模式分发器）
- `ipgw-meta`（现代 CLI）
- `ipgw-legacy`（1.x 兼容 CLI）
- `LICENSE`、`bundle-manifest.json` 与内部 `SHA256SUMS`

同时在 `release/` 根目录产出 `install.sh`、`install.ps1` 与顶层 `SHA256SUMS`。安装器在离线核验 SHA-256 后原子切换 `active` 指向，失败自动回滚。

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

- **GitHub Release `ui-v*`**。`.github/workflows/release-gui.yml` 共用一份构建后的前端，打包桌面 GUI、独立 `ipgw-web`、UI 安装脚本及 `SHA256SUMS`。带预发布后缀的 tag 发布为 GitHub prerelease，例如 [`ui-v0.1.15-beta`](https://github.com/UnbalancedCat/ipgw-meta/releases/tag/ui-v0.1.15-beta)。
- **Docker `linux/amd64` / `linux/arm64`**。`.github/workflows/release-web-docker.yml` 在 `ui-v*` tag 推送时构建镜像，并发布到 GHCR `ghcr.io/unbalancedcat/ipgw-meta/ipgw-web` 及已配置发布凭据时的 Docker Hub `unbalancedcat/ipgw-meta`。预发布 tag 去掉 `ui-v` 前缀后用作固定镜像 tag（例如 `0.1.15-beta`），同时更新 `beta`。正式发布更新完整版本、次版本和 `latest`。镜像还带有 `sha-<短提交>`，无发布 tag 的手动构建使用 `edge`。手动重发时应选择与输入 `release_tag` 对应的运行 ref。见 [Docker 部署说明](../dockerhub.md)。
