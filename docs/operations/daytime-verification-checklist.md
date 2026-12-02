# 校园网现网验收清单（拟发布 `main` 构建 / `v1.3.0`）

本清单用于对拟发布的 `main` 提交（包含 **v1.1 / v1.2 / v1.3** 全部能力）进行校园网现网复核。所有操作均在受控个人终端（TTY）执行，**严禁将真实密码、Gateway Key、Cookie、CAS ticket 或原始认证响应写入仓库、日志或 issue**。

## 准备：确认提交并构建本机二进制

```powershell
git rev-parse --short HEAD
go build -o build/host/ipgw.exe ./cmd/ipgw
go build -o build/host/ipgw-meta.exe ./cmd/ipgw-meta
go build -o build/host/ipgw-legacy.exe ./cmd/ipgw-legacy
```

> 若本机开启了 TUN 代理（如 Mihomo），优先使用未绑定直连 IP 的 profile（如 `--profile bhk-dev-prompt`），或关闭 TUN 后再使用带 `bind_ip` 的 profile。

---

## 0. 核心网关关键路径（P0：有线 / Wi-Fi）

在有线校园网与目标 Wi-Fi SSID（`NEU`；若本版包含双 Wi-Fi 目标则补测 `NEU-2.4G`）分别复核：

```powershell
# 1. 状态查询与注销闭环
.\build\host\ipgw-meta.exe --profile bhk-dev-prompt --json status
.\build\host\ipgw-meta.exe --profile bhk-dev-prompt logout

# 2. CAS 密码登录 + 最终身份精确匹配（PROTO-LOGIN-001）
.\build\host\ipgw-meta.exe --profile bhk-dev-prompt --json login --method password

# 3. 网关 Terminal QR 登录闭环（私有 TTY）
.\build\host\ipgw-meta.exe --profile bhk-dev-prompt logout
.\build\host\ipgw-meta.exe --profile bhk-dev-prompt login --method qr
```

- **验收标准**：每次登录均满足网关业务成功、最终在线且 `status.username == ExpectedUsername`；注销后 `status` 为离线。

---

## 1. v1.1 现网验收（`:8800/home` 与会话管理）

### 1.1 只读查询（不影响网络）

```powershell
.\build\host\ipgw-meta.exe --profile bhk-dev-prompt account
.\build\host\ipgw-meta.exe --profile bhk-dev-prompt --json account
.\build\host\ipgw-meta.exe --profile bhk-dev-prompt session list
.\build\host\ipgw-meta.exe --profile bhk-dev-prompt --json session list
.\build\host\ipgw-legacy.exe --profile bhk-dev-prompt info -i
.\build\host\ipgw-legacy.exe --profile bhk-dev-prompt info -d
```

- **验收标准**：
  - 退出码 `0`；正确输出学号、姓名、已用流量、时长、套餐费、余额与在线设备列表（含纯数字 SID、IPv4、UTC 上线时间、接入位置）。
  - 若返回 `protocol_changed` 且 `protocol_part: "dashboard_home"`，说明现网 `:8800/home` DOM 列序号或标签文本有微调，记录脱敏结构差异后校准 `internal/dashboard/home.go`。

### 1.2 受控单设备下线（仅针对副设备 SID，避免踢掉本机）

```powershell
.\build\host\ipgw-meta.exe --profile bhk-dev-prompt session kick <副设备SID>
# 再次查询确认该 SID 已下线
.\build\host\ipgw-meta.exe --profile bhk-dev-prompt session list
```

- **验收标准**：返回 `kicked` 且退出码 `0`；再次 `session list` 该 SID 消失。

---

## 2. v1.2 现网验收（`:8800/log/{detail,check-out,pay}` 分页历史）

```powershell
.\build\host\ipgw-meta.exe --profile bhk-dev-prompt account usage --page 1
.\build\host\ipgw-meta.exe --profile bhk-dev-prompt account bills --page 1
.\build\host\ipgw-meta.exe --profile bhk-dev-prompt account recharges --page 1
.\build\host\ipgw-meta.exe --profile bhk-dev-prompt --json account bills --page 1
.\build\host\ipgw-legacy.exe --profile bhk-dev-prompt info -a
.\build\host\ipgw-legacy.exe --profile bhk-dev-prompt info -l 1 -b 1 -r 1
```

- **验收标准**：
  - 退出码 `0`；上网明细、结算清单、缴费清单均解析成功（无数据时返回空数组，不报错）。
  - 若返回 `protocol_changed`（`protocol_part: "dashboard_log"`），按脱敏后的 `<title>` 与列序号校准 `internal/dashboard/logs.go`。

---

## 3. v1.3 现网验收（官方 `ipgw-key`：`--method key`）

### 3.1 配置临时环境变量 Profile（不落盘明文 Key）

```powershell
# 仅在当前 PowerShell 进程内注入 Key（不写入配置文件与历史脚本）
$env:IPGW_TEST_KEY = "<从 https://ipgw.neu.edu.cn/ipgw-key 获取的 Key>"

.\build\host\ipgw-meta.exe profile add campus-key `
  --username <你的学号> `
  --credential-provider env `
  --credential-ref IPGW_TEST_KEY
```

### 3.2 幂等预检（当前已在线时）

```powershell
.\build\host\ipgw-meta.exe --profile campus-key --json login --method key
```

- **验收标准**：直接返回 `outcome: "already_online"`（退出码 `0`），不触发 `/ipgw-key/ippass` 请求。

### 3.3 离线后实测 Key 登录（有线 / Wi-Fi）

```powershell
.\build\host\ipgw-meta.exe --profile campus-key logout
.\build\host\ipgw-meta.exe --profile campus-key --json login --method key
```

- **验收标准**：
  - 成功返回 `outcome: "logged_in"` 且 `status.username == <你的学号>`（退出码 `0`）。
  - 若返回 `protocol_changed`（`protocol_part: "gateway_key"`），说明现网 `/ipgw-key/ippass` 返回体格式未覆盖，记录**脱敏后的**状态码/结构形态后更新 `internal/srun/key.go`（5 分钟内即可校准）。
  - 验证完毕后清理环境变量：`Remove-Item Env:\IPGW_TEST_KEY`；若不再需要临时 profile，执行 `ipgw-meta profile remove campus-key`。

---

## 4. 最小脱敏复核记录模板

复核完成后，只记录以下脱敏字段（不得包含账号明文、密码、Key、Cookie、ticket、IP 或原始响应体）：

| 提交 / 构建 | 日期 (UTC) | 平台 | 网络 / SSID | 认证方法 / 功能 | 脱敏结果 | 身份精确匹配 | 备注 |
|---|---|---|---|---|---|---|---|
| `<git-sha>` | `YYYY-MM-DD` | `windows/amd64` | 有线 | `password` / `logout` | `pass` / `fail` | `true` / `false` | |
| `<git-sha>` | `YYYY-MM-DD` | `windows/amd64` | 有线 | 网关 `qr` / `logout` | `pass` / `fail` | `true` / `false` | |
| `<git-sha>` | `YYYY-MM-DD` | `windows/amd64` | 有线 | `key` / `logout` | `pass` / `fail` | `true` / `false` | 仅网关登录 |
| `<git-sha>` | `YYYY-MM-DD` | `windows/amd64` | 有线 | `:8800` 密码路径（`account` / `session` / 历史） | `pass` / `fail` | `true` / `false` | `:8800` QR 单独记录 |
| `<git-sha>` | `YYYY-MM-DD` | `windows/amd64` | Wi-Fi `NEU` | `password` / 网关 `qr` / `key` / `:8800` | `pass` / `fail` | `true` / `false` | |
| `<git-sha>` | `YYYY-MM-DD` | `windows/amd64` | Wi-Fi `NEU-2.4G` | `password` | `pass` / `live_unverified` | `true` / `n/a` | 视本版范围决定 |

---

## 5. CI 门禁与发布收尾

确认目标 `main` 提交的 `.github/workflows/ci.yml` 与 `.github/workflows/native-install.yml` 全部通过，且上述 P0 现网复核完成并留存脱敏摘要后，按 [发布操作手册](release.md) 签名打 `v1.3.0` tag：

```powershell
git checkout main
git pull --ff-only origin main
git tag -s v1.3.0 -m "Release v1.3.0"
git push origin v1.3.0
```
