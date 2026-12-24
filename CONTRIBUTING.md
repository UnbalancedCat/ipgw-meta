# 参与 IPGW-Meta

感谢帮助改进东北大学校园网客户端。提交问题时请写明版本、平台、最小复现步骤和预期结果。一次 PR 聚焦一件事，说明关联的 Issue、验证结果和未验证环境。

## 先选目标分支

| 你的改动 | 基线及 PR 目标 |
| --- | --- |
| SDK、CLI、GUI、WebUI、安装器、Docker、工作流、技术文档及跨模块修改 | `develop` |
| 仅官网内容（`site/**`、`internal/webui/website.txt`） | `website-dev` |
| 官网与客户端共享的 `web/**`，或混合修改 | `develop` |

`main` 是默认分支，在线安装脚本也从这里读取。创建 PR 时请主动选择上表的 **base**。例如，从自己的 `fix/sheet-height` 向上游 `develop` 提交。误选 `main` 时编辑目标，复核差异，关闭后重新打开同一个 PR 以触发全套检查。仅维护者从本仓库的 `develop`、`website-dev` 或经授权的 `hotfix/*` 提交主线 PR。不要向历史开发分支投稿。

## 从 Fork 开始

先在 GitHub Fork 仓库，再将自己的 Fork 克隆到本机。以下命令在克隆目录运行。首次添加上游后，后续只需 fetch。官网贡献将示例中的 `develop` 换成 `website-dev`。

```bash
git remote add upstream https://github.com/UnbalancedCat/ipgw-meta.git
git fetch upstream
git switch -c fix/sheet-height upstream/develop
```

使用简短的 `fix/*`、`feat/*`、`docs/*` 或 `refactor/*` 分支名。多人协作分支更新前先协调。需要同步基线时保留本地修改，重新变基后复查每个签名。

## 提交和补签

按 [GitHub 提交签名指南](https://docs.github.com/en/authentication/managing-commit-signature-verification/signing-commits) 配置 SSH 或 GPG，向 GitHub 登记签名公钥，使用已验证的提交邮箱。SSH 登录用途和签名用途需要分别登记。不要分享私钥。以下设置只针对当前仓库。

```bash
git config commit.gpgsign true
git add --patch
git diff --cached --check
git commit -S -m "fix: 调整确认弹窗高度"
git push -u origin HEAD
```

新文件请按路径单独暂存。在 PR 的 Commits 页面核对**每个**提交均显示 Verified。`-s` 只添加 Signed-off-by 文本，签名使用大写 `-S`。

补签已有 PR 时先确认工作树干净，备份并核对自己 Fork 上的远端提交。仅在本人独占、没有他人新增提交的线性分支上改写。单个提交用 `git commit --amend --no-edit -S`。以下多提交示例适用于基于 develop 的分支，按实际目标替换基线。

```bash
git fetch upstream
git fetch origin
git branch backup/before-signing
git rebase --force-rebase --gpg-sign upstream/develop
git range-diff upstream/develop..backup/before-signing upstream/develop..HEAD
git push --force-with-lease origin HEAD
```

如有冲突或远端分支已更新，暂停推送，保留备份并重新核对差异。不要强推共享分支。补签会改变 SHA，需要重新检查。签名配置有困难可以在原 PR 留言。

## 测试和文档

- Go 版本见 [go.mod](go.mod)。运行 `go test ./...`、`go test -race ./...`、`go vet ./...` 和 `make all`。缺少对应平台或工具链时说明限制。
- 前端使用 Node.js 24，运行 `npm --prefix web ci`、`npm --prefix web test`、`npm --prefix web run build`。涉及官网时还要安装 site 依赖并运行 `npm --prefix site run contracts:verify`、`npm --prefix site run typecheck` 与 `npm --prefix site run build`。
- 修改公共 API、CLI、配置、JSON 或退出码时同步更新 [技术文档](docs/README.md) 和回归测试。官网只描述已发布版本，示例全部虚构。将本地模拟、CI、原生安装、真实桌面与 NAS 验收分开报告。
- 不提交真实身份、网络标识、凭据、验证码、原始认证响应或含认证参数的链接。先脱敏再分享日志与截图。保持 HTTPS 和证书验证。登录成功必须满足网关业务成功、最终在线且用户名精确匹配。
- 提交后查看 Checks。外部 PR 的工作流可能等待维护者批准。请在原分支推送修正并逐条回复。CI 批准、代码审查、合并与正式发布是独立步骤。
