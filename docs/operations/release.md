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

## 原子发布包

通过 `make package`（调用 `scripts/release.sh`）生成六平台发布包，每个目标平台归档包含版本一致的：

- `ipgw`（模式分发器）
- `ipgw-meta`（现代 CLI）
- `ipgw-legacy`（1.x 兼容 CLI）
- `LICENSE`、`bundle-manifest.json` 与内部 `SHA256SUMS`

同时在 `release/` 根目录产出 `install.sh`、`install.ps1` 与顶层 `SHA256SUMS`。安装器在离线核验 SHA-256 后原子切换 `active` 指向，失败自动回滚。

## 发布步骤

1. 确保变更已通过 PR 合入受保护的 `main`，且 CI 与原生安装检查全部通过。
2. 维护者在本机校园网环境对拟发布提交完成关键路径复核（有线/Wi-Fi 登录、状态查询、注销、网关 QR，以及本版新增的 Gateway Key 与 `:8800` 密码主路径），并按 [现网验收清单](daytime-verification-checklist.md) 留存脱敏复核摘要（提交/构建、平台、网络/SSID、方法、时间、脱敏结果与身份匹配）。
3. 维护者在受保护 `main` 上创建并推送带签名的版本 tag（例如 `v1.3.0`）：

```bash
git tag -s v1.3.0 -m "Release v1.3.0"
git push origin v1.3.0
```

4. `.github/workflows/release.yml` 监听 `v*` tag 自动执行测试、静态检查、六平台打包、校验 `SHA256SUMS`，并发布 GitHub Release（附带全部归档、安装脚本与校验和）。
5. 建议在 Release Notes 中简要说明：三入口默认模式策略（升级保持 legacy，新装默认 meta）、配置迁移方式、已复核的网络与认证方法范围、已知限制（如短信/设备验证为 `detected_only`、`:8800` 自助服务 QR 或未复核 SSID 为 `live_unverified`）以及客户端内置自更新保持禁用。
