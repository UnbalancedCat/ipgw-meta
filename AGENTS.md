# IPGW-Meta Agent 导航

本仓库是东北大学校园网认证 Go SDK 与跨平台命令行客户端（`ipgw` / `ipgw-meta` / `ipgw-legacy`），产品规范位于 [`docs/`](docs/README.md)。

## 强制安全与协议约束

- 不把密码、手机号、验证码、Cookie、CAS ticket、TGT、LT、原始认证响应或带查询参数的认证 URL 写入仓库、测试或日志。
- 不以 HTTP 发送任何凭据、Cookie 或 ticket，不禁用 TLS 验证（禁止 `InsecureSkipVerify`），不加入不安全降级开关。
- 不把“公网可访问”当作目标账号登录成功；成功判据以 [`PROTO-LOGIN-001`](docs/architecture/protocol-correctness.md#proto-login-001登录成功不变量) 为准（网关业务成功 + 最终在线 + 最终用户名精确匹配）。
- 修改公共 SDK、CLI、JSON、退出码或配置契约时，同步更新对应 `docs/` 文档与测试。

## 开发与验证命令

```bash
go test ./...
go test -race ./...
go vet ./...
make all
```

## 文档入口

- 架构：[`docs/architecture/overview.md`](docs/architecture/overview.md)
- 协议正确性：[`docs/architecture/protocol-correctness.md`](docs/architecture/protocol-correctness.md)
- 安全边界：[`docs/architecture/security.md`](docs/architecture/security.md)
- CLI / SDK / JSON：[`docs/reference/`](docs/reference/)
- 认证能力：[`docs/compatibility/auth-capabilities.md`](docs/compatibility/auth-capabilities.md)
- 配置迁移 / 离线安装 / 发布：[`docs/operations/`](docs/operations/)
- 1.x 后续功能矩阵：[`docs/upgrade/migration-matrix.md`](docs/upgrade/migration-matrix.md)
