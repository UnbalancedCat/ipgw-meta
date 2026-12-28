---
title: WebUI HTTP API
searchTitle: WebUI HTTP API 接口与请求字段参考
description: 按用途查找 WebUI 的 HTTP 操作、请求和响应字段，了解访问条件，区分公开入口与客户端内部操作。
tableOfContents:
  maxHeadingLevel: 2
---

WebUI 客户端通过这些接口读取校园网状态、管理账号配置和接收任务进度。接口随 UI 版本更新，集成前请核对服务版本。需要长期运行的自动化任务，优先使用 [CLI JSON](/developer/json/) 或 [Go SDK](/developer/sdk/)。官网只展示说明，不会连接你的实例。

## 调用约定

先请求 `GET /api/v1/auth/status`，确认服务是否要求管理授权。管理员会话控制谁能操作 WebUI，校园网会话决定某个出口是否在线。退出管理界面不会注销校园网。

- **公开** 和 **鉴权** 标记服务探测与管理会话入口。其他接口受服务访问策略保护。只在可信的本机应用或 HTTPS 管理界面完成授权。
- **通用** 接口供桌面端和独立 WebUI 使用，写入能力取决于部署方式。**桌面** 接口需要原生窗口或操作系统支持。
- **内部** 接口用于多步验证、授权或界面协调。**兼容** 接口为旧客户端保留。升级 UI 后请核对这些接口的行为。
- 下文会注明路径参数、查询参数和请求头。其余输入默认放在 JSON 请求体中。不要把凭据放进 URL 或日志，也不要通过明文 HTTP 发送凭据。

## 读懂响应

普通 JSON 响应成功时，结果在 `data` 中。下面是 `GET /api/v1/status` 的虚构结果。HTTP 200 表示查询成功，`session` 显示这个出口仍处于离线状态。

```json
{"ok":true,"data":{"network":"reachable","session":"offline","observed_at":"2026-12-01T00:00:00Z"}}
```

请求缺少参数时可能收到 HTTP 400。根据 `error.code` 检查输入。若响应省略 `retryable`，请先查阅[错误处理建议](/developer/errors/)，避免重复写入。

```json
{"ok":false,"error":{"code":"invalid_argument","message":"参数不完整"}}
```

下文列出每个接口的主要输入和成功时的关键字段。重连快照与 `GET /api/v1/keepalive` 的结果一致，日志快照与 `GET /api/v1/logs` 的结果一致。文件下载和 [SSE 实时事件](/developer/events/)使用各自的响应格式。

## 健康检查与管理会话

### GET /api/v1/health

**公开** · 检查 WebUI 服务是否正常响应

- **输入** 无
- **返回** `status`、`version`。检查校园网会话请用 `GET /api/v1/status`

### GET /api/v1/auth/status

**公开** · 检查管理授权要求和服务版本

- **输入** 无
- **返回** `auth_required` 表示是否要求授权，`authenticated` 表示当前是否已获授权。另有 `desktop_mode`、`secure_credential_transport`、`version` 和 `core_version`

### POST /api/v1/auth/session

**鉴权** · 由管理界面建立会话

- **输入** `token`，仅限可信 HTTPS
- **返回** `authenticated`。若收到 401，请先核对 WebUI 管理令牌

### DELETE /api/v1/auth/session

**鉴权** · 退出管理界面

- **输入** 无
- **返回** `authenticated` 为 `false`，不会注销校园网

### GET /api/v1/events

**通用** · 订阅状态和任务变化

- **输入** 无。建立连接后保持订阅
- **返回** `text/event-stream`，事件名和断线恢复步骤见 [SSE 实时事件](/developer/events/)

### GET /api/v1/activities

**通用** · 查看近期操作

- **输入** 无
- **返回** `activities` 数组，含 `action`、`outcome`、`timestamp`

## 网关登录与注销

### GET /api/v1/status

**通用** · 只读探测当前出口

- **输入** 可选查询参数 `profile` 和 `bind_ip`
- **返回** `network`、`session`、`observed_at`，可含 `local_network`

### POST /api/v1/login

**通用** · 按选定账号登录

- **输入** `profile`、`method`，可选 `bind_ip`、`expected_username`、`qr_provider`、`force_refresh`、`switch`
- **返回** 同步登录返回 `outcome` 和 `status`。扫码时 HTTP 202 和 `state` 表示请求已受理，请继续查询扫码状态，并按[登录成功条件](/guides/security/#登录成功的判断)核验结果

### GET /api/v1/login/qr/status

**通用** · 读取扫码状态

- **输入** 无
- **返回** `state`、`provider`，可含 `expires_at`、`outcome`

### DELETE /api/v1/login/qr

**通用** · 取消待处理的扫码

- **输入** 无
- **返回** 取消后的 `state`

### POST /api/v1/login/sms/start

**内部** · 开始短信验证码登录

- **输入** `profile`、`expected_username`、`bind_ip`、`switch`
- **返回** `state`，等待用户操作

### POST /api/v1/login/sms/captcha

**内部** · 提交用户填写的图形验证码

- **输入** `phone`、`captcha_code`，仅在原界面处理
- **返回** 下一步 `state`

### POST /api/v1/login/sms/code

**内部** · 提交用户收到的短信验证码

- **输入** `code`，仅在原界面处理
- **返回** `state`，完成后复查 `status`

### GET /api/v1/login/sms/status

**内部** · 查看短信进度

- **输入** 无
- **返回** `state`、`outcome`，失败可含 `error_code`

### DELETE /api/v1/login/sms

**内部** · 取消短信验证码登录

- **输入** 无
- **返回** 最终 `state`

### POST /api/v1/logout

**通用** · 注销选定出口

- **输入** `profile`、`bind_ip`
- **返回** `outcome` 和 `status`

### POST /api/v1/logout/all

**通用** · 逐一注销本机出口

- **输入** 无。操作前先确认本机需要注销的出口范围
- **返回** `total`、`succeeded`、`failed`、`results`，逐项检查

## 账号与授权

一个校园网账号可以有多份账号配置。`username` 是学号或工号，`name` 是配置名称。其他接口通过 `profile` 选择这份配置。修改凭据用途或重新授权前，请先读取最新的配置列表。

### GET /api/v1/profiles

**通用** · 列出服务端保存的账号配置

- **输入** 无
- **返回** `default_profile` 和 `profiles`。各项的 `binding` 标识当前凭据来源及用途状态。授权信息异常时还可能返回 `auth_recovery`

### POST /api/v1/profiles

**通用** · 新增或编辑账号配置

- **输入** `name`、`username`、`provider`，可选 `reference`、`bind_ip`、`switch`、`qr_provider`、`set_default`、`create_only`
- **返回** `name`、`reference`。启用 `create_only` 后遇到同名配置会返回 409

### DELETE /api/v1/profiles/{name}

**通用** · 删除指定的账号配置

- **输入** 路径参数 `name`。删除默认配置时，可用查询参数 `successor` 指定接替它的配置
- **返回** `deleted`，可能附带 `history_account`、`history_sync`

### POST /api/v1/profiles/{name}/default

**通用** · 选择默认账号配置

- **输入** 路径参数 `name`
- **返回** `default_profile`。若 `reconnect_paused` 为真，请检查受影响的重连规则

### POST /api/v1/profiles/purpose

**内部** · 调整凭据用途

- **输入** `name` 和 `purpose`，同时原样传回配置列表中该项的 `binding`。用途可选 `password`、`key` 或 `unknown`
- **返回** `name`。若返回 409，请刷新列表，核对凭据来源后再操作

### POST /api/v1/profiles/purpose/reset

**内部** · 用户确认后恢复损坏或缺失的授权状态

- **输入** `revision`、`confirm`，过期返回 409
- **返回** `reset`。恢复后请分别检查自动重连和账单同步授权

## 自助服务

桌面端和 WebUI 的扫码查询只提供套餐总览和在线设备列表。查询历史明细、账单、缴费记录或下线设备需要统一身份认证（CAS）密码。IPGW Key 仅用于网关登录。

下文的账号选项包括账号配置名 `profile`、本机出口地址 `bind_ip` 和自动请求标志 `automatic`。分页参数 `page` 从 1 开始，GET 和 POST 都通过查询参数传页码。

### POST /api/v1/dashboard/qr/start

**内部** · 扫码查询套餐总览和在线设备

- **输入** `profile`、`expected_username`、`bind_ip`、`qr_provider`
- **返回** `state`。通过 `dashboard_data` 事件分别读取套餐和设备结果，可能只有一项成功

### GET /api/v1/sessions

**通用** · 列出在线设备

- **输入** 将账号选项放入查询参数
- **返回** `sessions` 数组

### POST /api/v1/sessions

**通用** · 按账号配置查询在线设备

- **输入** 在请求体中填写账号选项
- **返回** `sessions` 数组

### POST /api/v1/sessions/kick

**通用** · 下线选中的设备或本人账号下的全部设备

- **输入** `profile`、`bind_ip`。指定设备时传 `ids`。下线全部设备时，`all` 和 `confirm` 都要设为 `true`，并省略 `ids`
- **返回** `items` 和 `succeeded`。部分失败时请检查 `error.succeeded`，重新列出设备再决定下一步

### GET /api/v1/account/summary

**通用** · 查询套餐

- **输入** 将账号选项放入查询参数
- **返回** `identity`、`online_session_count` 等

### POST /api/v1/account/summary

**通用** · 按账号配置查询套餐

- **输入** 在请求体中填写账号选项
- **返回** `identity`、`online_session_count` 等

### GET /api/v1/account/usage

**通用** · 查询上网明细

- **输入** 将账号选项和 `page` 放入查询参数
- **返回** `page`、`records`

### POST /api/v1/account/usage

**通用** · 按账号配置查询上网明细

- **输入** 请求体中填写账号选项，查询参数中填写 `page`
- **返回** `page`、`records`

### GET /api/v1/account/bills

**通用** · 查询结算账单

- **输入** 将账号选项和 `page` 放入查询参数
- **返回** `page`、`records`、`points`、`revision`

### POST /api/v1/account/bills

**通用** · 按账号配置查询结算账单

- **输入** 请求体中填写账号选项，查询参数中填写 `page`
- **返回** `page`、`records`、`points`、`revision`

### GET /api/v1/account/recharges

**通用** · 查看缴费记录

- **输入** 将账号选项和 `page` 放入查询参数
- **返回** `page`、`records`

### POST /api/v1/account/recharges

**通用** · 按账号配置查询缴费记录

- **输入** 请求体中填写账号选项，查询参数中填写 `page`
- **返回** `page` 和 `records`。此接口只查询记录，不能缴费

### GET /api/v1/account/bills/history

**兼容** · 读取旧版保存的精简结算记录

- **输入** 查询参数 `profile`
- **返回** `enabled`、`months`、`revision`、`points`

### PUT /api/v1/account/bills/history

**兼容** · 修改旧版结算记录的保存策略

- **输入** 查询参数 `profile`，请求体中填写 `enabled`、`months`、`revision`
- **返回** 刷新后的结算记录

### DELETE /api/v1/account/bills/history

**兼容** · 清理旧版结算记录

- **输入** 查询参数 `profile` 和 `revision`
- **返回** 清理后的结算记录

## 账单与历史

同一窗口的所有历史请求都要带上请求头 `X-History-Window`，值为 16 至 100 字节的窗口标识。请为不同窗口分别分配标识，关闭窗口时调用 `release` 释放资源。

先读取 `GET /api/v1/account/history/accounts`，从当前窗口的列表中取账号标识 `account` 和该账号的 `policy.revision`。`account` 用于区分历史记录的归属，`profile` 用于选择访问该账号的配置。写入时若收到 409，请重新读取并核对变化，避免覆盖其他窗口的修改。

### GET /api/v1/account/history/accounts

**内部** · 查看可查询账号

- **输入** 请求头 `X-History-Window`
- **返回** `accounts`、`bytes`、`warning`、`storage`

### GET /api/v1/account/history/sync

**内部** · 查询同步队列

- **输入** 请求头 `X-History-Window`
- **返回** 按账号列出的任务状态，包括任务 `id`、`state`、`page` 和 `count`

### POST /api/v1/account/history/preview

**内部** · 预览开启保存后可保留的临时记录

- **输入** `account` 和 `months`，按记录类别指定保留月数
- **返回** 当前窗口内各类别可保存的记录数

### POST /api/v1/account/history/records

**内部** · 分页读取历史明细

- **输入** `account` 和 `filter`。在 `filter` 中用 `kind` 选类别，`page` 选页码，`size` 选每页条数（10、20、50 或 100）
- **返回** `records`、`total`，部分查询还会返回 `coverage`

### POST /api/v1/account/history/statistics

**内部** · 统计选定范围的用量或账单

- **输入** `account` 和 `filter`。在 `filter` 中指定 `kind`，可用 `from`、`to` 限定日期
- **返回** 统计点 `points`、可用来源 `sources`、跳过的记录数 `skipped` 和覆盖情况 `coverage`

### POST /api/v1/account/history/snapshots

**内部** · 查找或比较两次流量快照

- **输入** `account`、`filter.kind=snapshots`。用 `action=recent` 和 `filter.source`（`gateway` 或 `package`）查找最近一对可比较的快照，或用 `first` 和 `second` 指定两条记录
- **返回** 匹配的快照或比较结果

### POST /api/v1/account/history/capture

**内部** · 生成一次快照

- **输入** `account`、`revision`、`profile` 和 `source`。`gateway` 读取网关当前用量，`package` 查询套餐用量，后者需用户授权 `consent`
- **返回** 快照 `reading` 和保存结果 `saved`。采集快照不会触发网关登录

### POST /api/v1/account/history/settings

**内部** · 修改保存或同步策略

- **输入** `account` 和 `revision`。用 `action=storage` 修改各类别的保留月数 `months`，用 `action=schedule` 设置自动同步开关 `auto` 和间隔 `hours`（1 至 168 小时）。授权时按需填写 `profile`、`binding` 和 `consent`
- **返回** `true`。重新读取账号策略，核对保存期限和同步状态

### POST /api/v1/account/history/clear

**内部** · 按类别清空历史记录

- **输入** `account`、`revision`。只清空一类记录时必须指定 `filter.kind`。省略类别会清空全部类别，日期筛选不会缩小清理范围
- **返回** `true`。重新读取该账号的统计数据

### POST /api/v1/account/history/delete

**内部** · 删除已归档账号的全部历史记录并重置保存策略

- **输入** `account` 和 `revision`。仅限已归档账号，不接受 `filter.kind`。要按类别清理，请用 `POST /api/v1/account/history/clear`
- **返回** `true`。重新读取账号列表

### POST /api/v1/account/history/link

**内部** · 把归档记录重新关联到已有账号配置

- **输入** `account` 和 `revision`。该账号必须已归档，并且已有匹配的账号配置
- **返回** `true`。重新关联后自动同步仍处于关闭状态，如有需要请重新授权

### POST /api/v1/account/history/sync

**内部** · 启动或取消一次同步

- **输入** 启动时提供 `account`、`revision`、`profile`，按需指定 `full` 和 `filter.kind`。使用已保存的凭据须经用户同意并传入 `consent`。取消时传 `account`、`action=cancel`，并将任务标识放入 `first`
- **返回** 启动时返回任务信息，后续进度见 `history_sync` 事件。取消请求成功时返回 `true`

### POST /api/v1/account/history/export

**内部** · 导出个人记录

- **输入** `account`、`filter` 和 `action`。`archive` 导出 ZIP 备份，`csv` 和 `redacted` 分别导出普通和脱敏 CSV。导出 CSV 还需指定 `filter.kind`
- **返回** ZIP 或 CSV 文件。请保存在受限目录，分享前检查个人信息

### POST /api/v1/account/history/import

**内部** · 检查或导入备份

- **输入** 查询参数 `account` 和 `revision`，请求体为 ZIP 备份。首次预览省略 `apply`。确认导入时，提交同一文件，将预览返回的 `digest` 作为 `apply` 的值
- **返回** `added`、`duplicates`、`conflicts` 和 `digest` 等。预览不会写入记录

### POST /api/v1/account/history/retry-storage

**内部** · 修复存储后重试

- **输入** 空 JSON 对象
- **返回** `true`。重新读取账号列表中的 `storage`，确认存储已恢复

### POST /api/v1/account/history/release

**内部** · 释放当前窗口资源

- **输入** 请求头 `X-History-Window`
- **返回** `true`

## 网络与重连

只想查看当前网络时，用网卡列表和出口扫描接口。触发重连检查可能会执行已授权的登录操作。修改规则前，请核对目标配置和绑定地址。

### GET /api/v1/network/interfaces

**通用** · 查看网络接口

- **输入** 无
- **返回** `interfaces`，含 `name`、`ip`

### POST /api/v1/network/scan

**通用** · 读取出口状态

- **输入** `scope` 默认为 `all`。只查一个出口时，传入 `scope=bound` 和该出口的 `bind_ip`
- **返回** `results`，逐项核对状态

### GET /api/v1/keepalive

**通用** · 查看自动重连

- **输入** 无
- **返回** `state`、`rules`、`enabled_count`、`online_count`、`alert_count`

### PUT /api/v1/keepalive

**兼容** · 更新旧版自动重连配置

- **输入** `enabled`、`profile`、`bind_ip`、`interval_seconds`、`max_backoff_seconds`、`auto_switch`
- **返回** 重连快照

### POST /api/v1/keepalive/rules

**通用** · 新建或编辑规则

- **输入** `id`、`name`、`enabled`、`profile`、`bind_ip`、`interval_seconds`，按需提供 `authorize` 和 `binding`
- **返回** 重连快照。若规则未运行，请查看暂停原因

### DELETE /api/v1/keepalive/rules/{id}

**通用** · 移除一条规则

- **输入** 路径参数 `id`
- **返回** 重连快照

### POST /api/v1/keepalive/toggle-all

**通用** · 统一启用或停用全部重连规则

- **输入** `enabled`
- **返回** 重连快照

### POST /api/v1/keepalive/trigger

**通用** · 立即检查指定规则

- **输入** 必须传 `rule_id`。指定已启用的规则编号可检查单条规则，传空字符串会检查全部已启用规则
- **返回** 重连快照。后续状态变化可通过 `keepalive` 事件跟踪

## 偏好和桌面窗口

### GET /api/v1/preferences

**通用** · 读取偏好

- **输入** 无
- **返回** `window_mode`、`default_qr_provider`、`confirm_before_logout` 等

### PUT /api/v1/preferences

**通用** · 保存偏好

- **输入** 先读取并保留其他偏好，再修改目标字段
- **返回** 保存后的偏好。窗口设置只在桌面端生效

### POST /api/v1/desktop/open-dashboard

**桌面** · 打开主界面

- **输入** 无
- **返回** `handled`。当前环境无法打开原生窗口时为 `false`

### POST /api/v1/desktop/open-help

**桌面** · 打开指定的帮助页面

- **输入** `target`
- **返回** `opened`

### POST /api/v1/desktop/open-path

**桌面** · 打开允许的本地位置

- **输入** `target` 只接受预设的位置标识，不能传任意路径
- **返回** `opened`

### GET /api/v1/desktop/autostart

**桌面** · 查询开机启动

- **输入** 无
- **返回** `available`、`enabled`

### PUT /api/v1/desktop/autostart

**桌面** · 调整开机启动

- **输入** `enabled`
- **返回** `available`、`enabled`

### GET /api/v1/desktop/tray-mode

**桌面** · 查询 Linux 托盘模式

- **输入** 无
- **返回** `available`、`mode`、`effective`

### PUT /api/v1/desktop/tray-mode

**桌面** · 设置 Linux 托盘模式

- **输入** `mode` 选 `auto`、`main_window` 或 `popover`
- **返回** `mode` 是选定的模式，`effective` 是实际生效的模式

### POST /api/v1/desktop/window

**桌面** · 控制原生窗口

- **输入** `action`，按操作附加 `mode`、`edge`、`dx`、`dy` 等
- **返回** `ok`。可用操作取决于当前窗口和操作系统

## 系统与日志

### GET /api/v1/system/info

**通用** · 查看运行环境

- **输入** 无
- **返回** `runtime_mode`、`version`、`core_version`、`can_self_update`

### GET /api/v1/system/web-config

**通用** · 检查服务配置和锁定项

- **输入** 无
- **返回** `config_path`、`writable`、`config`、`locks`

### PUT /api/v1/system/web-config

**通用** · 更新允许修改的服务配置

- **输入** `trust_proxy`、`trusted_proxies`、`allowed_origins`、`clickjacking_protection`
- **返回** `config` 和 `locks`。请检查哪些更改需要重启服务才能生效

### GET /api/v1/system/backup

**通用** · 导出配置

- **输入** 无
- **返回** `schema_version`、`profiles`、`preferences`、`keepalive_rules`

### POST /api/v1/system/restore

**通用** · 恢复配置

- **输入** 完整配置备份，`schema_version` 为 1
- **返回** `profiles_restored`、`rules_restored`

### GET /api/v1/system/diagnostics

**通用** · 生成诊断摘要

- **输入** 无
- **返回** `text`。分享前检查并移除个人信息

### GET /api/v1/logs

**通用** · 查看日志缓冲

- **输入** 无
- **返回** `recording`、`level`、`entries`

### POST /api/v1/logs/recording

**通用** · 切换日志记录

- **输入** `enabled`
- **返回** 日志快照

### PUT /api/v1/logs/level

**通用** · 设置级别

- **输入** `level`
- **返回** 日志快照

### DELETE /api/v1/logs

**通用** · 清理日志

- **输入** 无。清理前请先确认是否需要保留排障记录
- **返回** 日志快照

### GET /api/v1/logs/download

**通用** · 下载本地日志

- **输入** 无
- **返回** `text/plain` 附件

## 软件更新

### GET /api/v1/update/check

**通用** · 检查界面是否有新版

- **输入** 无
- **返回** `ui` 和 `core`。判断界面更新时看 `ui`，`core` 用于兼容旧版

### GET /api/v1/update/status

**通用** · 查询更新任务

- **输入** 无
- **返回** `state`、`target_version`、`progress_percent`

### POST /api/v1/update/apply

**通用** · 应用已确认版本

- **输入** `version`。先确认 `GET /api/v1/system/info` 返回的 `can_self_update` 为真
- **返回** 更新任务状态。Docker 部署请更新容器镜像

### GET /api/v1/update/changelog

**通用** · 查看更新说明

- **输入** 查询参数 `only_check`、`local`、`mode`
- **返回** `current_version`、`releases`、`should_show_whats_new` 等

### POST /api/v1/update/changelog/seen

**内部** · 记录更新弹窗的处理结果

- **输入** `claim`、`action`，过期时返回 409
- **返回** `last_seen_version`

### POST /api/v1/update/preview

**内部** · 检查是否显示开发版的新版本体验预览

- **输入** 无
- **返回** `show` 表示是否展示预览。窗口暂时不可见时可能返回 `deferred`。发行版不会显示开发预览
