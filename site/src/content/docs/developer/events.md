---
title: SSE 实时事件
searchTitle: WebUI SSE 实时事件与断线恢复
description: 订阅 WebUI 状态、自动重连和任务进度事件，处理初始快照、后续更新与事件流断开后的恢复。
---

管理界面可以用服务器发送事件（SSE）持续接收状态和进度更新。首次打开页面时，先确认哪些数据会随订阅送达，哪些需要另行查询。

## 建立订阅

1. 沿用当前的[管理会话](/developer/http/#调用约定)，从同一来源请求 `GET /api/v1/events`。连接成功后，响应类型为 `text/event-stream`。
2. 服务端先建立订阅，再发送 `keepalive` 和 `qr_status` 两份初始快照。桌面窗口还会收到 `preferences`。
3. 要显示当前出口的在线状态，请再请求 `GET /api/v1/status`。之后用 `status` 事件更新对应出口的显示。

## 数据格式

下面是一条虚构的状态事件。网关可达，但当前出口的会话已离线。

```text
event: status
data: {"type":"status","timestamp":"2026-12-01T00:00:00Z","data":{"network":"reachable","session":"offline","observed_at":"2026-12-01T00:00:00Z"}}

```

空行标记一条事件结束。按事件名监听，收到消息后将 `data:` 后的内容解析为 JSON。外层 `type` 是事件名，`timestamp` 是发送时间，内层 `data` 的结构取决于事件类型。服务端每 25 秒发送一条心跳注释，解析时可以跳过。

## 事件速查

| 事件 | 范围 | 关键字段和处理方式 |
| --- | --- | --- |
| `status` | 通用 | 分别读取 `network` 和 `session`。用 `probe_window` 识别发起查询的窗口，避免重复处理结果 |
| `keepalive` | 通用 | 用完整快照更新重连状态和规则，包括 `state`、`rules` 和 `online_count` |
| `activity` | 通用 | 根据 `id`、`action`、`outcome` 和 `timestamp` 更新操作记录。可从 `GET /api/v1/activities` 补读近期记录 |
| `log` | 通用 | 按 `id` 合并条目，显示 `level`、`source` 和 `message`。不要保存敏感内容 |
| `update_progress` | 通用 | 用 `state`、`target_version` 和 `progress_percent` 更新本机升级进度 |
| `autostart` | 桌面 | 根据 `available` 和 `enabled` 显示开机启动开关 |
| `preferences` | 桌面 | 应用当前偏好，包括 `window_mode` 和 `mini_always_on_top` |
| `qr_prompt` | 内部 | 仅在当前扫码界面展示临时内容，留意 `expires_at`，到期或用完即清除 |
| `qr_status` | 内部 | 根据 `state`、`provider` 和 `outcome` 更新扫码进度，结束后清除临时图像 |
| `sms_captcha` | 内部 | 仅在当前验证界面临时展示 `image_data_url` 对应的图像 |
| `sms_status` | 内部 | 根据 `state`、`outcome` 和 `error_code` 提示用户继续或结束短信验证码登录 |
| `dashboard_data` | 内部 | 分别检查 `summary` 和 `sessions`，套餐总览和设备列表可能只有一项可用 |
| `history_changed` | 内部 | 根据 `profiles`、`storage`、`schedule`、`import` 或 `snapshots` 等变化标记重新读取相关数据 |
| `history_sync` | 内部 | 按 `account` 和 `id` 定位任务，用 `state`、`page` 和 `count` 更新进度 |

## 断开与恢复

断线期间的事件可能丢失。重新连接后，按需复查当前状态、任务进度和设备列表。遇到未知事件可跳过，继续处理后续消息。

如果服务端返回 [HTTP 401](/developer/errors/)，请停止重连，等管理员重新授权后再订阅。扫码和短信验证的临时内容只供当前用户操作，切勿保存、转发或写入日志。
