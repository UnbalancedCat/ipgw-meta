# 白天现网验收清单（IPGW-Meta 1.1 / 1.2 / 1.3）

本清单用于对 `feat/1.x-overnight` 分支的 **v1.1 / v1.2 / v1.3** 代码进行校园网现网验收。所有操作均在受控个人终端（TTY）执行，**严禁将真实密码、Gateway Key、Cookie、CAS ticket 或原始认证响应写入仓库、日志或 issue**。

## 准备：构建本机二进制

```powershell
go build -o build/host/ipgw.exe ./cmd/ipgw
go build -o build/host/ipgw-meta.exe ./cmd/ipgw-meta
go build -o build/host/ipgw-legacy.exe ./cmd/ipgw-legacy
```

> 若本机开启了 TUN 代理（如 Mihomo），优先使用未绑定直连 IP 的 profile（如 `--profile bhk-dev-prompt`），或关闭 TUN 后再使用带 `bind_ip` 的 profile。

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

## 4. CI 门禁与发布收尾

```powershell
# 1. 推送分支触发 GitHub Actions（Linux -race + 6 平台 make all + gitleaks）
git push -u origin feat/1.x-overnight

# 2. CI 全绿且白天验收通过后，合并至 main 并按需打 tag 发布
# git checkout main && git merge --ff-only feat/1.x-overnight
# git tag -s v1.1.0 -m "Release v1.1.0" && git push origin main --tags
```
