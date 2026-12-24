## 提交前核对

- [ ] 已阅读[贡献指南](../CONTRIBUTING.md)，普通贡献投 `develop`，独立官网内容投 `website-dev`。仅维护者发起主线集成。
- [ ] 已检查 PR 内每个提交的签名（Verified），列出实测平台与尚未验证的部分。

## 变更摘要

<!-- 简要说明本 PR 解决的问题或新增的能力，并关联对应 Issue（如 Closes #123） -->

- 

## 涉及模块

- [ ] 桌面客户端（`desktop/`）
- [ ] WebUI / Docker（`internal/webui/`、`cmd/ipgw-web/`、`web/`）
- [ ] 命令行客户端 / Go SDK（`cmd/ipgw*`、`internal/`、根包）
- [ ] 文档 / 安装脚本 / CI（`docs/`、`install*`、`.github/`）

## 安全与协议自查

- [ ] 源码、测试、日志与截图中**不包含**真实密码、手机号、验证码、Admin Token、Cookie、CAS ticket 或带查询参数的认证 URL
- [ ] 未以非回环明文 HTTP 发送凭据，未禁用 TLS 证书校验（无 `InsecureSkipVerify`）
- [ ] 若改动公共 SDK / CLI / JSON / 配置契约，已同步更新对应 `docs/` 文档与测试

## 本地验证

```bash
go test ./...
go vet ./...
# 如涉及前端改动：
npm --prefix web run build
```
