# 当前状态交接

- **当前分支**：`chore/simplify-release-and-prune-scaffolding`
- **已完成**：
  - 归档 ADR-0029 未提交改动至本地分支 `archive/adr-0029-path-relevance`。
  - 清理 20 个非产品诊断/门禁包、30+ 一次性脚本以及 `candidate.yml`/`promotion.yml`。
  - 精简 `ci.yml`（保留全部 6 个 required check 名称）、`Makefile`、`AGENTS.md` 与文档导航。
  - 新增标准 `v*` tag 触发的 `.github/workflows/release.yml`（六平台打包 + `SHA256SUMS` + GitHub Release）。
- **下一步**：
  1. 合入本 PR 至 `main` 并确认 CI 全绿。
  2. 维护者本机复核有线与 Wi-Fi 登录/注销。
  3. 推送签名 `v1.0.0` tag，自动构建并发布 `v1.0.0`。
  4. 启动 `1.x`：`session`（在线设备管理/踢下线 `kick`）与 `account`（套餐与用量查询 `info`）。
