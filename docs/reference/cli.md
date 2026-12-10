---
plan_id: IPGW-META-V1
revision: 2026-08-28-r2
---

# CLI 参考

## CLI-BINARY-001：三个入口

| 二进制 | 无参数行为 | 生命周期 |
|---|---|---|
| `ipgw-legacy` | 保留 1.x 旧版无参数登录 | 整个 1.x 支持，最早 2.0 移除 |
| `ipgw-meta` | 只读 status/help，不隐式登录或注销 | 新命令主入口 |
| `ipgw` | 按模式分发，不执行网络或凭据逻辑 | 安装级稳定入口 |

分发模式优先级为 `--mode` > `IPGW_MODE` > 独立 launcher 配置（`launcher.yaml`） > 安装批次默认值。现有安装永不被升级静默切换；新安装从 v1 起默认 meta。

v1.4 起 `ipgw` 分发器新增模式管理子命令（仅读写 `launcher.yaml`，不含任何网络、凭据或协议逻辑）：

```text
ipgw mode [show] [--json]            # 查看当前生效模式、来源优先级与 launcher.yaml 路径
ipgw mode set <meta|legacy> [--json] # 原子写入 launcher.yaml 持久化切换默认模式
ipgw mode -h | --help
```

## CLI-TREE-001：现代命令树

```text
ipgw-meta
  status
  login [-m|--method password|qr|sms|key] [--qr-provider neu|wechat] [--qr-image] [-s|--switch]
  logout [-a|--all] [-y|--yes]
  session
    list [-m|--method password|qr|sms] [--qr-provider neu|wechat] [--qr-image]
    kick [<id>...] [-a|--all] [-y|--yes] [-m|--method password|qr|sms] [--qr-provider neu|wechat] [--qr-image]
  account
    [summary] [-m|--method password|qr|sms] [--qr-provider neu|wechat] [--qr-image]
    usage [--page N] [-m|--method password|qr|sms] [--qr-provider neu|wechat] [--qr-image]
    bills [--page N] [-m|--method password|qr|sms] [--qr-provider neu|wechat] [--qr-image]
    recharges [--page N] [-m|--method password|qr|sms] [--qr-provider neu|wechat] [--qr-image]
  network
    list
    scan [--scope all|bound]
  profile
    list
    show [NAME]
    add NAME ...
    edit NAME [--username USER] [--network-bind-ip IPv4|--clear-bind-ip] [--switch refuse|logout-current] [--qr-provider neu|wechat|--clear-qr-provider] [--credential-provider PROVIDER] [--credential-ref REF] [--rotate-credential] [--default]
    default NAME
    remove NAME
    migrate [-y|--yes] [--credential PROFILE=PROVIDER]
  doctor [--probe]
  logo [--style pixel|shade|ascii|all]
  update [--check] [-y|--yes]
  help [command]
```

所有顶层与子命令均支持 `-h` / `--help`（不触碰网络与凭据）；`profile default NAME` 于 v1.4 引入，用于原子切换已保存的默认账号（不触碰凭据存储）；`update` 于 v1.5 引入（`ipgw-meta update` 与 `ipgw-legacy update` 共用同一安全实现，详见 [`ADR-0030`](../architecture/decisions/ADR-0030-self-update-trust-and-atomic-apply.md)）。`ipgw-meta` 继续严格禁止 `-p` / `--password` 命令行密码参数。

`session` 与 `account`（`account` 无子命令等同 `account summary`）于 v1.1 引入；`account usage`、`account bills` 与 `account recharges`（只读缴费记录，不含在线支付）于 v1.2 引入，支持 `--page N`（默认 `1`）。`session kick` 要求显式提供纯数字 `<id>...` 或 `--all`（不可混用）；`--all` 在非 TTY 或 `--json` 模式下强制要求 `--yes`，在 TTY 未提供 `--yes` 时于 stderr 提示确认（拒绝返回退出码 `130`）；批量踢下线逐项执行并完整输出每项成败，存在任一失败时返回首个失败对应的非零退出码。

`ipgw-legacy` 在 1.x 同步支持 `kick [-u USER] [-p PASS] [<id>...] [-a|--all] [--yes]` 与 `info [-u USER] [-p PASS] [-a|--all] [-i|--package] [-d|--device] [-l|--log N] [-b|--bill N] [-r|--recharge N]`：无参数 `info` 保持本地只读 `status`，`info -a` 回归原版 `neucn/ipgw` 语义（在单次自助服务会话中查询账户套餐、在线设备与第 1 页明细/账单/缴费记录；多网卡扫描请使用 `ipgw-meta network scan`）。

`network list` 只枚举本地 UP、非 loopback IPv4；`network scan` 才对候选地址组合调用 status。单网卡超时仅记入该项错误，不中断整次扫描；父上下文取消时立即中止。

`logout [-a|--all] [-y|--yes]` 默认注销当前解析目标；使用 `--all` 时不可与全局 `--bind-ip` 混用，按本机可用 IPv4 去重逐项注销并完整报告每项成败（账号名下其他设备仍由 `session kick --all` 管理）。网卡枚举失败或无活跃 IPv4 时直接报错不回退默认路由；非 TTY 或 `--json` 模式强制要求 `--yes`，人类 TTY 未传 `--yes` 时在 stderr 确认（拒绝返回退出码 `130`）；存在任一失败返回首个失败对应的非零退出码。

`doctor [--probe]` 输出脱敏诊断报告（版本、配置、Profile 托管类型与静态就绪度、活跃 IPv4 与绑定检查）。默认纯离线只读且绝不读取明文凭据；仅显式 `--probe` 时发起一次匿名只读 `status` 探测。仅存在 `fail` 项时返回首个失败对应的非零退出码（配置类 `2`、网络类 `3`），`warn` 项仍返回 `0`。

`network scan --scope all|bound` 默认 all，保持枚举全部地址后逐项 status 的行为。bound 要求命令中显式有效的 `--bind-ip IPv4`，不能从 profile 补齐；枚举必须恰有一个匹配项，随后仅探测该项。缺失、无匹配、重复匹配、非法 scope 在请求前返回现有 invalid_argument，取消沿用取消分类；不回退到 all。全局 --bind-ip 本身不缩小扫描范围。产品 JSON 仍使用现有 results 数组。

现代入口接受以下全局参数：

| 参数 | 含义 |
|---|---|
| `--json` / `--output json` | 启用单 envelope JSON 输出 |
| `--output human` | 显式使用人类输出 |
| `--profile NAME` | 选择 named profile；省略时使用默认 profile |
| `--bind-ip IPv4` | 为本次请求覆盖出站 IPv4 |
| `--config PATH` | 覆盖 profile 配置路径；相关 marker、journal、protocol cache 与 migration backup 以该文件父目录为 BaseDir |
| `-V` / `--version` | 三个入口输出同一构建版本并退出；人类输出固定为 `IPGW-Meta VERSION`，JSON 沿用单 envelope 契约；不得读取 profile、凭据或网络 |
| `-h` / `--help` | 显示分组帮助信息（支持顶层及各子命令后接 `-h`/`--help`） |

## CLI-AUTH-001：登录与账号切换

- 默认 method 是 `password`；QR、短信登录与官方 Gateway Key 必须分别显式使用 `login --method qr`、`login --method sms` 或 `login --method key`（不提供 `--key` 明文命令行参数，Key 同样通过 profile 的 `keyring`/`env`/`file`/`prompt` 托管）。
- 使用 `--method sms` 时（仅限人类 TTY），CLI 会将官方图形验证码保存至仅当前用户可读写的私有临时文件并在输入完成或取消后自动删除；手机号、图形验证码答案与 6 位短信验证码仅在内存中消费，绝不落盘或写入日志。非 TTY 或 `--json` 模式直接返回 `interaction_required`（退出码 `7`）。
- 使用 `--method qr` 时，可通过 `--qr-provider <neu|wechat>` 选择智慧东大 App（`neu`，CLI 默认）或企业微信/微信（`wechat`）扫码渠道（亦可在 profile 中通过 `--qr-provider` 配置默认渠道），并可通过显式 `--qr-image` 导出仅当前用户可访问的临时 PNG 二维码（登录结束、失败或取消后自动删除）。
- `ExpectedUsername` 必须来自显式参数或选定 profile，不得从在线状态反推目标账号。
- 同账号已在线返回成功 `already_online`，且不读取凭据。
- 异账号在线默认退出 5；只有显式 `--switch` 才先注销，注销及离线复核失败时不得继续。
- meta 不提供推荐的命令行密码参数。`ipgw-legacy -p` 只为 1.x 兼容保留，并必须警告 shell history 风险。
- 非 TTY 或 JSON 模式遇到二维码、OTP 或设备验证时不呈现、不轮询，返回 `interaction_required` 和退出码 7。

## CLI-STREAM-001：输出通道

人类模式为默认。业务结果写 stdout；提示、二维码、警告和脱敏诊断写 stderr。v1.4 起人类模式采用无右框开放表格与对齐键值块（基于 Unicode East Asian Width 计算宽度并将中文/变宽列固定置尾，避免非 2:1 字体错位），且仅在安全 TTY、非 `TERM=dumb` 且未设置 `NO_COLOR` 时启用克制语义配色；非 TTY / 管道 / `--json` 自动纯文本。`--json` 时 stdout 恰好包含一个以换行结尾的 JSON envelope；stderr 不得混入 JSON 或秘密。取消、参数解析错误和启动期失败也遵循同一规则。

启用配色且 stdout 连接终端时，顶层 ipgw-meta 帮助、doctor 报告和 update 结果前会显示彩色横幅。COLUMNS 指定终端列数，默认 80 列，少于 60 列时显示单行版本标题。

## CLI-EXIT-001：稳定退出码

| 退出码 | 错误 code / 语义 |
|---:|---|
| 0 | 成功，包括 offline status、already_online、already_offline |
| 1 | `internal` 或未分类错误 |
| 2 | usage、`config`、`invalid_argument`、`unsupported` |
| 3 | `network`、deadline |
| 4 | `authentication` |
| 5 | `session_conflict` |
| 6 | `protocol_changed` |
| 7 | `interaction_required` |
| 130 | 用户取消、Ctrl-C、`context.Canceled` |

命令实现必须返回错误到统一入口映射退出码；禁止打印错误后返回 `nil`。

## CLI-PROFILE-001：Profile

profile 是应用层概念，保存 username、可选 bind IP、switch policy、可选默认扫码渠道 `qr_provider`（`neu` 或 `wechat`）与 credential provider 引用，不保存密码。支持的 provider 为 `keyring`、`env`、`file` 和 `prompt`；command provider 不属于 v1。

### 新建 profile

桌面交互环境默认选择 keyring。省略 `--credential-provider` 时，CLI 生成不可预测的全新引用，在人类 TTY 中隐藏输入密码，确认 keyring 写入并回读成功后才提交 profile；该路径在非 TTY 或 JSON 模式下失败，不从 keyring 自动降级：

```shell
ipgw-meta profile add campus --username YOUR_USERNAME --default
```

其他 provider 只保存引用或读取策略，不在 profile 命令中接收密码：

```shell
ipgw-meta profile add campus-env \
  --username YOUR_USERNAME \
  --credential-provider env \
  --credential-ref IPGW_PASSWORD

ipgw-meta profile add campus-file \
  --username YOUR_USERNAME \
  --credential-provider file \
  --credential-ref /absolute/private/path/ipgw.password

ipgw-meta profile add campus-prompt \
  --username YOUR_USERNAME \
  --credential-provider prompt
```

可选的 `--network-bind-ip IPv4` 写入 profile 级绑定，`--switch refuse|logout-current` 写入默认切换策略（未指定时采用 `refuse`），`--qr-provider neu|wechat` 写入 profile 默认扫码渠道。`--default` 将新 profile 设为默认；若此前没有默认 profile，第一个新 profile 自动成为默认。

file provider 的路径应使用绝对路径。迁移命令强制绝对路径；普通 profile 虽可把相对引用解释为 BaseDir 下路径，也不建议依赖这一行为。Unix credential 文件不得授予 group/other 或 execute 权限；Windows 必须通过当前用户 ACL 检查。profile YAML 只记录引用。

`profile list`、`profile show [NAME]`、`profile edit NAME` 和 `profile remove NAME` 分别用于枚举、查看、原地修改和删除。`profile edit NAME` 仅修改显式传入的字段，支持 `--clear-bind-ip` 与 `--clear-qr-provider` 显式清除可选绑定；普通字段编辑保留原凭据引用且不触碰凭据后端；显式 `--rotate-credential` 或切换至 `keyring` 时要求人类 TTY 隐藏输入，生成新不透明引用写入回读后再原子提交配置，提交成功后尽力清理旧 keyring 项。remove 不删除 keyring 项、环境变量或 credential file，防止在共享 provider 场景误删秘密；需要时由用户在对应 provider 中单独清理。

### 迁移旧配置

交互迁移先输出脱敏 preview，逐 profile 解决冲突和 credential provider，再请求最终确认：

```shell
ipgw-meta profile migrate
```

TTY 可选择 `keyring`、`env:VARIABLE`、`file:ABSOLUTE_PATH` 或 `prompt`。只有来源中存在可安全导入的旧秘密时才允许 keyring；CLI 为其创建全新不透明引用，且绝不覆盖既有 keyring 项。可重复提供 `--credential` 预先解决部分或全部 profile：

```shell
ipgw-meta profile migrate \
  --credential campus=keyring \
  --credential lab=prompt
```

非 TTY 或 JSON 模式必须使用 `--yes`，并为每个 pending profile 恰好提供一个 env 或绝对 file 映射；keyring 和 prompt 在自动化迁移中被拒绝：

```shell
ipgw-meta --json profile migrate --yes \
  --credential campus=env:IPGW_PASSWORD \
  --credential lab=file:/absolute/private/path/lab.password
```

映射值是 provider 引用，不是密码。迁移器不读取或设置 env，不创建或写入 credential file；操作者必须通过独立的秘密管理流程准备它们。缺失、重复、未知 profile、相对 file 路径、未解决冲突或配置损坏都会在副作用前失败，并在 JSON 的脱敏 `error.details.migration` 中提供不含秘密的报告。

迁移的事务、备份与幂等规则详见 [`MIG-CONFIG-001`](../operations/config-migration.md#mig-config-001目标布局)。
