# 佩戴 PICO Space Pro 时的 Mac × Apple Watch × 1Password 无感安全工作流

> **核心安全原则（Zero Bypass）**：本文档所有方案均严格基于 **Apple 官方安全机制**、**1Password 官方桌面/CLI/SSH 集成**与 **macOS 标准 PAM 认证接口**。**严禁且绝不提供任何绕过 FileVault、macOS 锁屏、SIP 或 iOS Secure Enclave / Face ID 的黑客手段或降级方案。**

佩戴 **PICO Space Pro** 通过 `PICO Connect` 在空间多屏上写代码、看文档或开会时，最打断心流的日常摩擦来自四件事：
1. 面部被头显遮挡，iPhone Face ID 屡屡失效；
2. 专注看屏幕或语音交互几分钟未碰键鼠，Mac 自动息屏锁屏，连带断开串流与凭据会话；
3. 终端跑 `sudo`、Git SSH 签名或 `op` 取凭据时频繁弹窗打断；
4. 手机收到验证码或通知，不得不反复摘下头显解锁实体 iPhone。

下面是一套基于官方安全机制、**在不削弱任何安全强度的前提下把认证摩擦降到最低**的配置方案。其中第 5 节的佩戴联动守护已由仓库内 `spacepro mac keepawake` CLI 实现并补齐安装固化逻辑，提供三步交付路径、单元测试与 `--dry-run`；带时间戳的佩戴/解锁真机闭环证据属于需用户在场的验收项（R3），记录表见 5.5。

---

## 一、全链路认证架构总览

整套工作流的本质是把 **已通过手腕检测解锁的 Apple Watch** 作为合法的近距物理存在令牌（Hardware Presence Token），承接 macOS、1Password 与可选 `sudo` 的交互式授权；同时仅在检测到 **PICO Space Pro 正在头上佩戴且唤醒** 期间维持 Mac 防休眠，摘下头显立刻恢复常规离席锁屏。

```mermaid
flowchart TB
    Watch["Apple Watch\n(手腕检测已解锁 · 近距双击侧边键)"]
    Headset["PICO Space Pro (B3110)\ndumpsys power:\nmWakefulness=Awake + mProximityPositive=true"]
    Mac["macOS Host (PICO Connect 多屏)"]
    Op["1Password Desktop + CLI (op) + SSH Agent\n(Secure Enclave / 10min 空闲 / 12h 上限)"]
    Sudo["/etc/pam.d/sudo_local\npam_tid.so + 可选 pam_watchid.so"]
    Mirror["macOS iPhone Mirroring\n(实体 iPhone 保持锁屏)"]

    Watch -->|"官方解锁与系统授权"| Mac
    Watch -->|"官方生物/手表授权"| Op
    Watch -.->|"可选 LocalAuthentication"| Sudo
    Headset -->|"仅佩戴期间维持 caffeinate -diu\n摘头显立即释放"| Mac
    Mac -->|"同账号无线镜像 · 零绕过"| Mirror
```

---

## 二、macOS 官方配置：使用 Apple Watch 解锁 Mac 与批准请求

Apple Watch 在早晨戴上手腕输入一次密码后，只要持续开启**手腕检测（Wrist Detection）**，全天佩戴期间都会保持可信解锁状态，不受头显遮脸影响。

### 1. 官方前提条件
- Mac 与 Apple Watch 登录同一个 **Apple 账户（Apple Account）**，且账户已开启**双重认证（2FA）**；
- 两台设备同时开启 **Wi-Fi** 与 **蓝牙（Bluetooth）**；
- Apple Watch 已设置密码并开启 **手腕检测（Watch App → 密码 → 手腕检测）**；
- Mac 未处于「互联网共享（Internet Sharing）」状态（该功能会与手表近距测距解锁冲突）。

### 2. 开启路径
打开 **系统设置（System Settings）→ 触控 ID 与密码（Touch ID & Password）→ Apple Watch**，打开你当前佩戴手表的开关：**「使用 Apple Watch 解锁你的 App 和 Mac」**。

### 3. 覆盖范围与硬性安全边界

| 场景 | Apple Watch 可直接完成 | 必须输入登录密码（Apple 硬边界，不可绕过） |
| :--- | :--- | :--- |
| **日常休眠唤醒 / 屏保解锁** | 自动近距解锁（无需按键） | 重启 / 冷开机（FileVault 磁盘解密前） |
| **系统设置解锁 / 查看密码 / 安装 App** | 手表端震动提示，**双击侧边按钮**批准 | 退出登录后的首次重新登录 |
| **支持 `LAContext` 的第三方安全 App（含 1Password）** | 手表端双击侧边按钮批准 | 长时间未输入密码后的定期安全复验 |

> 只读审计 `spacepro mac watch-check` 会解析 `com.apple.sharingd` 的 `AutoUnlockWatchCurrentlyInList` 与 `AutoUnlockLastSeenWatchDate`。在部分 macOS 版本上主开关 `AutoUnlockEnabled` 键不可由 `defaults read` 读取，此时报告状态为 `pairing_present_needs_toggle_confirm`：它证明手表已在自动解锁列表中，但**开关 ON 状态与一次真实解锁仍需用户目视确认**（见 5.5 验收表第 6 行）。

---

## 三、1Password：Apple Watch 解锁 + CLI (`op`) + SSH Agent（Secure Enclave）

在头显多屏终端工作流里，将 1Password 桌面端、CLI（`op`）与 SSH Agent 打通，可让所有 API 凭据读取、SSH 登录和 Git Commit 签名都无需触碰明文私钥，也无需摘头显输主密码。

### 1. 桌面端核心开关
1. **安全与手表解锁**：打开 **1Password → Settings（设置）→ Security（安全性）**：
   - 勾选 **Unlock using Apple Watch**（同时保留 Touch ID 作为桌面键盘备用）；
   - 按个人安全习惯调整自动锁定策略（例如配合下述佩戴期 `caffeinate` 保活，避免正在看虚拟屏时因系统休眠被锁）。
2. **开发者集成**：打开 **1Password → Settings → Developer（开发者）**：
   - 开启 **Integrate with 1Password CLI**（与 `op` 通过本地加密 IPC 联动，磁盘不落明文 Session Token）；
   - 开启 **Use the SSH Agent**（私钥始终留在 1Password / Secure Enclave 保护范围内，永不导出为 `~/.ssh/id_*` 明文文件）。

### 2. 1Password CLI (`op`) 官方会话生命周期（务必牢记）

开启桌面端集成后，终端运行 `op` 命令时会自动弹出授权（可用 Apple Watch 双击或 Touch ID 批准），其官方会话策略具有三条硬约束：

| 机制 | 官方行为规则 | 对 Space Pro 开发的直接影响 |
| :--- | :--- | :--- |
| **10 分钟空闲超时** | 单个终端窗口/标签页内，连续 **10 分钟无 `op` 活动** 会话自动过期；持续调用则会顺延 | 保持活跃脚本或交互时不会反复打断；间歇超过 10 分钟后双击手表即可重新续期 |
| **12 小时硬上限** | 即使持续活跃，单次 CLI 授权在满 **12 小时** 后仍会强制失效 | 每天只需完整授权一到两次；**切勿试图破解或绕过此上限** |
| **强绑定桌面端锁定态** | 一旦 1Password 桌面端因锁屏、休眠或退出而被锁定，**所有已授权 CLI 会话立即全部吊销** | 这正是第 5 节“佩戴期 `caffeinate -diu` 防误休眠”能显著降低反复认证的关键原因 |

- **作用域说明**：在 macOS 上，授权按当前终端会话及其派生子 Shell 生效。
- **无人值守自动化建议**：若是长期后台任务或 CI 流水线，**不要依赖个人交互式桌面授权**，应按官方规范使用最小权限的 **1Password Service Accounts**（限定只读特定 Vault）。Agent 取密的具体安全约定见 [5.6](#56-agent-取密安全约定ai-agent--mcp-必读)。

### 3. 1Password SSH Agent 与 Git 签名配置

在 `~/.ssh/config` 中指定 1Password 官方 Unix Domain Socket（无需把私钥写入磁盘）：

```sshconfig
Host *
  IdentityAgent "~/Library/Group Containers/2BUA8C4S2C.com.1password/t/agent.sock"
```

若某些工具读取环境变量 `SSH_AUTH_SOCK`，可在 `~/.zshrc` 中追加：

```zsh
export SSH_AUTH_SOCK="$HOME/Library/Group Containers/2BUA8C4S2C.com.1password/t/agent.sock"
```

按仓库/主机精准暴露特定 Vault 中的密钥（`~/.config/1Password/ssh/agent.toml`）：

```toml
[[ssh-keys]]
vault = "Personal"
```

验证 SSH Agent 与公钥枚举是否生效（输出公钥列表且不触碰磁盘私钥）：

```bash
ssh-add -l
```

- **Git Commit SSH 签名**：在 1Password 开发者设置中可一键生成 `~/.gitconfig` 的 `gpg.format = ssh` 与 `gpg.ssh.program = /Applications/1Password.app/Contents/MacOS/op-ssh-sign`，提交代码时直接通过 Apple Watch 双击确认签名。
- **已知边界与排障**：macOS 上偶发出现 Apple Watch 通信瞬断导致 SSH Agent 报 `BiometryUnavailable`。此时无需改配置——先解锁一次 1Password 桌面端（或将手表略微贴紧手腕/改按桌面 Magic Keyboard Touch ID）即可立即恢复。

---

## 四、防系统升级覆盖的 `sudo` 认证：`/etc/pam.d/sudo_local`

自 **macOS 14 Sonoma** 起，Apple 在 `/etc/pam.d/sudo` 内置了 `auth include sudo_local`，并提供官方模板 `/etc/pam.d/sudo_local.template`。把自定义配置写在 **`/etc/pam.d/sudo_local`** 中，**跨越 macOS 小版本与大版本系统升级均不会被覆盖清空**。

> **PAM 操作黄金安全铁律**：修改 `/etc/pam.d/*` 前，**务必在另一个独立终端窗口先执行 `sudo -s` 保持一个活跃的 root Shell 作为紧急回滚通道**；改完后在新标签页测试 `sudo -k && sudo -v`，确认无误后再关闭备用窗口。

### 1. 方案 A（零第三方组件，推荐首选）：启用 Apple 原生 Touch ID (`pam_tid.so`)

适合搭配带 Touch ID 的 MacBook 或外接 Magic Keyboard with Touch ID（戴着 Space Pro 盲摸右上角 Touch ID 键极快且 100% 为 Apple 系统签名模块）：

```bash
# 从官方模板生成 sudo_local
sudo cp /etc/pam.d/sudo_local.template /etc/pam.d/sudo_local

# 取消 `auth sufficient pam_tid.so` 前的注释符号
sudo sed -i '' 's/^#auth/auth/' /etc/pam.d/sudo_local

# 核验文件内容与权限（应为 root:wheel 0644 或 0444）
ls -l /etc/pam.d/sudo_local
cat /etc/pam.d/sudo_local
```

验证生效内容包含：

```text
# sudo_local: local config file which survives system update and is included for sudo
auth       sufficient     pam_tid.so
```

### 2. 方案 B（可选进阶）：无 Touch ID 键盘/主机增加 `pam-watchid`

若你的开发机是 Mac mini / Mac Studio 且使用无 Touch ID 的机械键盘，可自行审查源码并编译开源 PAM 模块 **`pam-watchid`**（通过 Apple 标准 `LocalAuthentication` 框架向已配对的 Apple Watch 发起 `sudo` 双击批准）：

1. **源码审查与本地编译**（不要盲目下载未知二进制）：
   - 检出社区维护的源码仓库（如 `mostpinkest/pam-watchid` 或已适配当前 macOS/Apple Silicon SDK 的维护分支），逐行确认其仅调用 `LAContext` / `LAPolicyDeviceOwnerAuthenticationWithBiometricsOrWatch` 且无网络外联；
   - 按仓库 `Makefile` 本地编译安装至 `/usr/local/lib/pam/pam_watchid.so`（检查 `file` 确认包含 `arm64` 架构，属主 `root:wheel`，权限 `0444` 且不可被普通用户写入，防止本地提权风险）。
2. **写入 `/etc/pam.d/sudo_local`**（可与 `pam_tid.so` 共存，二者任意通过其一即放行；均失败则自动回退到标准密码输入）：

   ```text
   auth       sufficient     pam_tid.so
   auth       sufficient     /usr/local/lib/pam/pam_watchid.so
   ```

3. **新终端标签验证**：

   ```bash
   sudo -k && sudo -v
   ```

### 3. `tmux` / `screen` 与 SSH 会话注意事项
- **SSH 远程登录的终端**：`pam_tid.so` / `pam_watchid.so` 会安全跳过并直接回退到常规密码校验，不会锁死远程访问；
- **`tmux` / `screen` 内跑 `sudo`**：因为会话脱离了当前 GUI Mach bootstrap namespace，默认无法弹出 Touch ID / Watch 提示框。若重度依赖 `tmux`，可按需配合 Homebrew 安装并在 `sudo_local` 首行引入 `pam_reattach.so`（`auth optional /opt/homebrew/lib/pam/pam_reattach.so`），同样务必在保留备用 root 终端的前提下测试。

---

## 五、与 Space Pro 佩戴状态联动的 `caffeinate -diu` 防误锁屏守护（CLI 三步交付）

### 5.1 为什么要做“佩戴联动”而不是永久关掉锁屏？

直接把 macOS 息屏锁屏设成“永不”会带来严重的物理安全隐患——摘下头显离开工位时 Mac 仍处于解锁态。
正确的工程做法是**把 Mac 保活严格绑定在 Space Pro 真实的佩戴状态上**：

- 真机 `adb shell dumpsys power` 已验证暴露权威只读状态 `mProximityPositive`（头显距离传感器检测到佩戴在头上，而非摆在桌面上）；CLI 直接复用 `internal/adb` 的 `Client.ProximityPositive` 解析 `mProximityPositive=true/false`，不另写解析。
- 仅当判定为 **worn** 时，Mac 侧刷新一次短 TTL 的 **`caffeinate -diu -t 45`**（`-d` 阻止显示器休眠、`-i` 阻止系统空闲休眠、`-u` 声明用户活跃；TTL 45s 略大于默认 20s 轮询）。
- 一旦用户**摘下头显**（`doffed`）、连接/探测失败（`offline`）或守护进程退出，控制器立即 `Kill` 当前 caffeinate 并停止续期（`defer Release`），Mac 按原本配置的安全策略自动锁屏并锁定 1Password。
- 状态机（worn→hold、doffed→immediate release、worn、offline→release、退出释放）由 `internal/mac/mac_test.go` 的 fake runner 序列单测覆盖；安装固化逻辑由 `internal/mac/keepawake_service_test.go` 覆盖。

> **历史上两个“表面已安装、实则永远 offline”的静默失效缺陷已在本分支修复**（缺陷登记见 [`docs/PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) 2.6 节）：
> 1. **LaunchAgent 最小 PATH**：launchd 启动的用户代理继承不到交互 Shell 的 PATH，裸 `adb` 解析失败 → 每个 tick 判 `offline`。修复：生成的 plist 写入 `EnvironmentVariables.PATH=/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin`；Go adb 解析器在 PATH 找不到 `adb` 时依次回退 `/opt/homebrew/bin/adb`、`/usr/local/bin/adb`，仍失败则返回 `ADB_NOT_FOUND`（exit 3）并给出安装/重装修复提示。
> 2. **多 transport 无 serial**：同一头显同时挂 USB 与多个网络 transport 时，不带 `-s` 的裸 `adb shell` 报 “more than one device”。修复：`install` 时按 `--device` → `ADB_SERIAL` → `adb devices -l` 自动选择（单在线设备；USB 与 Wi-Fi 同机多 transport 时确定性优先唯一 USB；多台不同设备报 `MULTIPLE_DEVICES` exit 2 要求显式 `--device`），并把 serial 同时固化进 `ProgramArguments` 的 `--device <serial>` 与 plist 的 `EnvironmentVariables.ADB_SERIAL`。
> 3. **固化 USB serial 后拔线即永久 offline（transport 移除变体）**：标准日常流程在无线引导后拔掉 USB，USB serial 从 `adb devices` 消失，而旧循环只在启动时构造一次 pinned client。修复：运行期 `wearPoller` 在固化 serial 消失时重列 `adb devices -l` 并按 回环桥 `127.0.0.1:15555` → Wi-Fi → USB 的耐久优先级故障转移重试（事件新增 `serial/transport/rerouted`）；安装结果新增 `warnings`，对 USB 形态固化给出拔线影响与 `--device 127.0.0.1:15555` 免线建议；`scripts/one-click-setup.sh --with-wear-guard` 在 Stage 5 重新探测并默认固化 Stage 1/3 选中的无线 target。详见 5.2「USB 固化与拔线」与 `docs/PITFALLS_AND_HARDWARE_BUGS.md` 2.6 缺陷三。

### 5.2 三步 CLI 交付路径（推荐主线）

先构建 CLI（或使用已安装的 `spacepro`；下文用 `spacepro`，仓库内可替换为 `./bin/spacepro`）：

```bash
make build
```

**第 1 步：只读基线审计（不触碰设备写、不写本机配置）**

```bash
spacepro mac watch-check --json
```

重点看 `data.apple_watch_auto_unlock` 与 `data.checks`：

| 取值 | 含义 | 下一步 |
| :--- | :--- | :--- |
| `enabled` | 读到 `AutoUnlockEnabled=1` | 继续第 2 步 |
| `pairing_present_needs_toggle_confirm` | sharingd 显示手表在自动解锁列表（`apple_watch_paired_in_list=true`、`apple_watch_last_seen_date` 有值），但主开关键在当前 macOS 不可只读确证 | 先去 **系统设置 → 触控 ID 与密码 → Apple Watch** 目视确认开关 ON，并做一次真实 Watch 解锁（验收表第 6 行） |
| `bluetooth_off` | 无配对证据且 `defaults read ... com.apple.Bluetooth ControllerPowerState=0`（蓝牙关闭）；顶层枚举与 `checks` 中 `apple_watch_auto_unlock` 告警项一致 | 先打开蓝牙（并确认 Wi-Fi），再按该 check 项的 `remediation` 核对系统设置中的 Apple Watch 解锁开关 |
| `check_system_settings` | 未拿到配对证据且蓝牙状态为开启/未知（非关闭） | 按 remediation 去系统设置核对开关；若 `data.checks` 中 `apple_watch_auto_unlock` 项给出更具体的修复建议（如蓝牙），以该项为准 |
| `unavailable` | 非 macOS 主机 | 该流程仅适用于 macOS |

> 只按顶层枚举路由的 Agent 也必须同时读 `data.checks`：蓝牙关闭子情形现在由独立的 `bluetooth_off` 枚举精确表达；旧版本 CLI 在该子情形下返回 `check_system_settings`，此时以 `checks` 里 `apple_watch_auto_unlock` 项的 `remediation`（启用蓝牙）为准。

该命令全部为只读探测：`sw_vers`、`defaults read`（Bluetooth / sharingd）、文件存在性、`op --version`、读取 `/etc/pam.d/sudo_local`；不访问 Vault、不修改任何状态。

**第 2 步：预览安装计划（`--dry-run` 不写 plist、不调 launchctl、不需要确认）**

```bash
# 自动解析 serial（当前选择规则：单在线设备；同一头显 USB + 网络 transport 并存时
# 确定性优先唯一 USB；多台不同设备报 MULTIPLE_DEVICES）
spacepro mac keepawake install --dry-run --json

# 多台设备或要固化指定 transport 时，显式指定（serial 可用 `adb devices -l` 查看；
# JSON 输出默认脱敏为 <REDACTED_SERIAL>，加 --no-redact 可查看原值）
spacepro mac keepawake install --device <serial> --dry-run --json
```

Dry-run 的 `data` 包含完整计划，可逐项核对：

- `serial` / `serial_source`：`device_flag`（`--device/-s`）、`adb_serial_env`（`ADB_SERIAL`）或 `adb_devices`（实时选择）；
- `environment`：`PATH` 与 `ADB_SERIAL`（将写入 plist）；
- `program_arguments`：服务实际 argv，末尾固定带 `--device <serial>`；
- `warnings`：transport 耐久性告警（见下“USB 固化与拔线”），无告警时字段省略；
- `plist_path`（`~/Library/LaunchAgents/local.spacepro.wear-guard.plist`）、`log_path`（`~/Library/Logs/spacepro-wear-guard.log`）；
- `commands`：`launchctl bootout`（旧实例，可忽略失败）→ `bootstrap gui/$(id -u) <plist>` → `kickstart -k`。

**USB 固化与拔线（长驻 Agent 的 transport 耐久性）**：仓库的日常流程在无线桥接完成后会拔掉 USB-C（README Quick Start 第 5 步、zero-to-hero Phase 2 第 3 步、`docs/PITFALLS_AND_HARDWARE_BUGS.md` 2.1）。真机 `adb devices -l` 上同一头显常同时出现三条 transport：USB 序列号（如 `PB3110…`）、回环桥 `127.0.0.1:15555`（tailcat/WireGuard 回环，拔 USB 后仍在）、局域网 Wi-Fi `192.168.<x>.<y>:5555`。若安装时固化的是 USB serial，拔线后该条目从 `adb devices` 消失：

- 运行中的 `keepawake --follow-wear` 每个 tick 用固化 serial 探测；探测失败且重新 `adb devices -l` 发现固化 serial 已不在在线列表时，**轮询器会自动重解析并故障转移到最耐久的存活 transport**（优先级：`127.0.0.1:<port>` 回环桥 → 其他 Wi-Fi `host:port`/mDNS → USB），随后用新 serial 继续 `dumpsys power`；NDJSON/JSON 事件新增 `serial`、`transport`、`rerouted` 字段记录实际使用的 transport 与本次切换。
- 若拔线后没有任何网络 transport 存活（例如尚未搭建无线桥），状态机仍按既有安全设计判 `offline` 并立即释放 caffeinate（Mac 按策略锁屏），不会持有过期断言。
- 安装计划对 USB 形态的固化 serial（自动选中 USB，或显式 `--device <usb-serial>`）输出 `warnings`，说明拔线影响并给出免线推荐命令。**追求从安装起就免拔线的用户应显式固化耐久 target**（先按 Phase 2 / 一键脚本 Stage 3 搭好回环桥）：

```bash
spacepro mac keepawake install --device 127.0.0.1:15555 --dry-run --json
# 或直连 Wi-Fi ADB（IP 以 `adb devices -l` 为准）：
spacepro mac keepawake install --device <headset-ip>:5555 --dry-run --json
```

> 说明：`--device` / `ADB_SERIAL` 显式指定时安装阶段不额外探测设备列表（优先级最高、跳过 adb 解析）；USB 形态的显式 serial 同样会得到耐久性告警。运行期故障转移只在“固化 serial 已从 `adb devices -l` 在线列表消失”时触发；serial 仍在但单次 `dumpsys` 瞬时失败不会切换，仍走 `offline` → 安全释放路径。

`data.spacepro_bin` 是将写入 plist 的服务二进制：默认优先取 PATH 上的 `spacepro`，其次取当前正在运行的可执行文件。若你在克隆工作树里用 `./bin/spacepro` 运行、但 PATH 上还存在旧版 `spacepro`（例如指向另一个 checkout 的符号链接），请显式指定本次构建的二进制，避免守护进程跑到旧代码：

```bash
spacepro mac keepawake install --dry-run --json --spacepro-bin "$PWD/bin/spacepro"
```

> 也可以先跑一次单次只读判定确认当前佩戴状态（不会持有 caffeinate 锁）：
> `spacepro mac keepawake --once --dry-run --json --device <serial>`，预期事件 `state` 为 `worn` 或 `doffed` 且 `raw_proximity` 含 `mProximityPositive=true/false`；若为 `offline`，先按第七节排障。

**第 3 步：确认安装并核验服务**

```bash
# 写 plist + bootstrap + kickstart（高风险写操作，必须显式 --confirm；
# 非 TTY / Agent 环境不带 --confirm 会立即 exit 4 CONFIRMATION_REQUIRED，不会挂起）
spacepro mac keepawake install --confirm --json

# 核验 LaunchAgent 已注册、进程在跑
launchctl list | grep spacepro.wear
spacepro mac keepawake status --json

# 观察轮询日志（每 20s 一个 tick；佩戴时 HOLD/worn，摘下时 release/doffed）
tail -f ~/Library/Logs/spacepro-wear-guard.log
```

安装命令按固定顺序执行：解析 serial（读现状）→ 生成含 `dry_run`、`commands` 计划列表（以及 `serial`/`serial_source`/`environment`/`program_arguments`/`warnings`）的结果 → `--dry-run` 只渲染计划 → `RequireConfirm` 闸门 → 建目录/写 plist → `bootout` 旧实例 → `bootstrap` → `kickstart -k` → 回读 `launchctl print` 状态写入 `installed/running`。卸载用 `spacepro mac keepawake uninstall --confirm`（同样先 `--dry-run` 可预览）。

### 5.3 生成的 plist 形状（供审阅；实际由 CLI 生成）

`spacepro mac keepawake install` 写出的 `~/Library/LaunchAgents/local.spacepro.wear-guard.plist` 等价于（`<serial>` 为安装时固化的目标序列号占位符）：

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>local.spacepro.wear-guard</string>
  <key>ProgramArguments</key>
  <array>
    <string>/path/to/spacepro</string>
    <string>mac</string>
    <string>keepawake</string>
    <string>--follow-wear</string>
    <string>--interval=20s</string>
    <string>--hold=45s</string>
    <string>--device</string>
    <string>&lt;serial&gt;</string>
  </array>
  <key>EnvironmentVariables</key>
  <dict>
    <key>ADB_SERIAL</key>
    <string>&lt;serial&gt;</string>
    <key>PATH</key>
    <string>/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin</string>
  </dict>
  <key>RunAtLoad</key>
  <true/>
  <key>KeepAlive</key>
  <true/>
  <key>ThrottleInterval</key>
  <integer>5</integer>
  <key>StandardOutPath</key>
  <string>/Users/&lt;your-username&gt;/Library/Logs/spacepro-wear-guard.log</string>
  <key>StandardErrorPath</key>
  <string>/Users/&lt;your-username&gt;/Library/Logs/spacepro-wear-guard.log</string>
</dict>
</plist>
```

### 5.4 无 CLI 回退：手工脚本 + LaunchAgent（仅当无法使用 `spacepro` 时）

仓库自带等价 Shell 原型 [`scripts/spacepro-stay-awake.sh`](../scripts/spacepro-stay-awake.sh)（已含 `ADB_SERIAL` 与 adb 路径回退，支持 `--once/--dry-run/--serial`）。也可保存下面的最小脚本为 `~/.local/bin/spacepro-wear-guard.sh`（`chmod 700`），通过 `ADB_SERIAL` 传入 USB `<serial>` 或无线 `<headset-ip>:5555`：

```bash
#!/usr/bin/env bash
set -euo pipefail

POLL_INTERVAL="${POLL_INTERVAL:-20}"
ASSERT_TTL="${ASSERT_TTL:-45}"

# Resolve adb like the Go client: PATH first, then the two well-known install locations.
ADB_BIN="${ADB_BIN:-}"
if [[ -z "$ADB_BIN" ]]; then
  if command -v adb >/dev/null 2>&1; then
    ADB_BIN="$(command -v adb)"
  elif [[ -x /opt/homebrew/bin/adb ]]; then
    ADB_BIN="/opt/homebrew/bin/adb"
  elif [[ -x /usr/local/bin/adb ]]; then
    ADB_BIN="/usr/local/bin/adb"
  else
    echo "adb not found (install android-platform-tools or set ADB_BIN)" >&2
    exit 1
  fi
fi

adb_args=()
if [[ -n "${ADB_SERIAL:-}" ]]; then
  adb_args=(-s "$ADB_SERIAL")
fi

is_headset_worn() {
  local dump
  dump="$("$ADB_BIN" "${adb_args[@]}" shell "dumpsys power 2>/dev/null | grep -m1 'mProximityPositive='" 2>/dev/null | tr -d '\r' || true)"
  [[ "$dump" == *"mProximityPositive=true"* ]]
}

echo "[wear-guard] started (poll=${POLL_INTERVAL}s, ttl=${ASSERT_TTL}s, adb=$ADB_BIN)"
while true; do
  if is_headset_worn; then
    # Bounded assertion that expires on its own if this loop exits or the headset is removed.
    caffeinate -diu -t "$ASSERT_TTL" >/dev/null 2>&1 &
  fi
  sleep "$POLL_INTERVAL"
done
```

手工 LaunchAgent 示例（注意 `EnvironmentVariables` 必须同时包含 `PATH` 与 `ADB_SERIAL`，否则会复现 5.1 的两个静默失效）：

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>local.spacepro.wear-guard</string>
  <key>ProgramArguments</key>
  <array>
    <string>/bin/bash</string>
    <string>/Users/&lt;your-username&gt;/.local/bin/spacepro-wear-guard.sh</string>
  </array>
  <key>EnvironmentVariables</key>
  <dict>
    <key>PATH</key>
    <string>/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin</string>
    <key>ADB_SERIAL</key>
    <string>&lt;serial&gt;</string>
  </dict>
  <key>RunAtLoad</key>
  <true/>
  <key>KeepAlive</key>
  <true/>
</dict>
</plist>
```

加载并验证电源断言随佩戴/摘下出现与消失：

```bash
launchctl bootstrap "gui/$(id -u)" ~/Library/LaunchAgents/local.spacepro.wear-guard.plist

# 戴上 Space Pro 等待 <=45s 后检查：应看到 caffeinate 持有 PreventUserIdleDisplaySleep / PreventUserIdleSystemSleep
pmset -g assertions | grep -i caffeinate

# 摘下 Space Pro 等待 <=45s 后再次检查：断言自动清空，恢复正常锁屏策略
pmset -g assertions | grep -i caffeinate || echo "Released cleanly"
```

### 5.5 真机验收记录表（需用户在场；R3）

> 本表是带时间戳的闭环验收模板。**安装 LaunchAgent、佩戴触发、Watch 解锁与 `op` 批准属于需要用户在场配合的 R3 步骤**，本分支（R1+R2）只交付代码、单测、`--dry-run` 与只读核验，不执行任何 `keepawake install` 实装或本机 LaunchAgent 变更。证据统一归档到 `docs/media/mac-watch-unlock/` 并新写 `docs/MAC_WATCH_UNLOCK_FIELD_REPORT.md`，提交前必须过 `./scripts/zero-leak-audit.sh`；序列号、IP、邮箱一律用 `<serial>` / `<headset-ip>` / 占位符脱敏（CLI `--json` 默认已脱敏）。

**R1 已完成的只读/离线核验（2026-12-04，修复后二进制）**

| 核验项 | 命令 | 结果摘要（脱敏） |
| :--- | :--- | :--- |
| Watch/sharingd 证据解析 | `spacepro mac watch-check --json` | `apple_watch_auto_unlock=pairing_present_needs_toggle_confirm`，`apple_watch_paired_in_list=true`，`apple_watch_last_seen_date=2026-11-30`（完整时间戳由 JSON 输出），macOS 27.0.1 |
| 最小 PATH 下安装计划 | `env -i PATH=/usr/bin:/bin:/usr/sbin:/sbin HOME=~ spacepro mac keepawake install --dry-run --json` | `ok=true`，`serial_source=adb_devices`（USB 优先于两个网络 transport），plan 含 `PATH=/opt/homebrew/bin:/usr/local/bin:...`、`ADB_SERIAL` 与 `--device <serial>`；adb 经 `/opt/homebrew/bin/adb` 回退解析成功 |
| 最小 PATH 下佩戴判定 | 同上环境加 `keepawake --once --dry-run --json --device <serial>` | `state=doffed`、`proximity_positive=false`、`raw_proximity=mProximityPositive=false`（修复前同环境判 `offline`） |
| 单元测试 | `go test ./internal/mac/... ./internal/adb/...` | 全部通过（plist env、serial 优先级/多设备、确认闸门、fake runner worn→doffed→worn→offline 序列、adb 回退与 ADB_NOT_FOUND 提示） |

**R3 待执行验收记录（用户佩戴与批准）**

| # | 步骤 | 命令 / 操作 | 预期结果 | 实测时间 | 证据路径 |
| :-: | :--- | :--- | :--- | :--- | :--- |
| 1 | 实装守护 | `spacepro mac keepawake install --confirm --json` | `installed=true`、`running=true`；plist 含 PATH/ADB_SERIAL/`--device` | 待填写 | `docs/media/mac-watch-unlock/01-install.json` |
| 2 | launchd 回读 | `launchctl print gui/$(id -u)/local.spacepro.wear-guard`；`launchctl list \| grep spacepro.wear` | state running、有 pid；日志文件开始 tick | 待填写 | `docs/media/mac-watch-unlock/02-launchctl.txt` |
| 3 | 佩戴 HOLD | 用户戴上并唤醒头显；≤45s 内 `pmset -g assertions \| grep -i caffeinate`；`tail` 日志 | 出现 wear-guard 的有界 `caffeinate -diu -t 45` 断言；日志 `state=worn action=hold` | 待填写 | `docs/media/mac-watch-unlock/03-worn-assertions.txt`、截图 |
| 4 | 摘下 RELEASE | 摘下头显；≤45s 再查断言与日志 | caffeinate 断言清空；日志 `state=doffed action=release` | 待填写 | `docs/media/mac-watch-unlock/04-doffed-released.txt` |
| 5 | 第二循环 | 重复步骤 3–4 一次并记录时间 | 行为与 3/4 一致 | 待填写 | `docs/media/mac-watch-unlock/05-second-cycle.*` |
| 6 | Watch 解锁总开关与真机解锁 | 系统设置目视确认「使用 Apple Watch 解锁 Mac」ON；锁屏后用 Watch 近距解锁一次 | 开关确认为 ON；一次解锁成功 | 待填写 | `docs/media/mac-watch-unlock/06-watch-unlock.png` |
| 7 | 1Password / `op` Watch 批准 | 1Password 桌面解锁态下运行 `op item list` 或非敏感测试条目读取，Watch 双击批准 | 授权成功并返回非敏感列表/字段；记录时间 | 待填写 | `docs/media/mac-watch-unlock/07-op-watch.json`（脱敏） |
| 8 | SSH Agent 复核 | `ssh-add -l`；`ssh -G github.com \| grep -i identityagent` | 枚举到既有 ED25519 公钥；IdentityAgent 指向 1Password socket | 待填写 | `docs/media/mac-watch-unlock/08-ssh-agent.txt` |
| 9 | 归档与审计 | 写 `docs/MAC_WATCH_UNLOCK_FIELD_REPORT.md`；`./scripts/zero-leak-audit.sh`；`go test ./...` | 审计通过、测试全绿 | 待填写 | `docs/MAC_WATCH_UNLOCK_FIELD_REPORT.md` |

### 5.6 Agent 取密安全约定（AI Agent / MCP 必读）

任何 AI Agent（Claude Code、Codex、Antigravity、Cursor 等）在本工作流中读取或使用 1Password 凭据时，必须遵守：

1. **只走官方 `op` 通道**：读取单个字段用 `op read op://<vault>/<item>/<field>`；把凭据注入子进程用 `op run -- <command>`（或 `op run --env-file=<file> -- <command>`），让密钥以环境变量进入进程，**避免把密钥放在命令行参数里**（argv 可能被 `ps`、shell 历史或日志记录）。
2. **不打印、不落盘、不提交**：`op read` 的输出不得 `echo` 到对话、重定向进日志/截图/报告或写入仓库文件；确需临时落盘时使用临时文件、用完立即删除。仓库文档、测试、提交与 field report 中只允许出现占位符；提交前运行 `./scripts/zero-leak-audit.sh`。
3. **不破解会话边界**：尊重 `op` 的 10 分钟空闲超时、12 小时硬上限与「1Password 桌面锁定即吊销 CLI 会话」；需要授权时请用户用 Apple Watch 双击或 Touch ID 批准，不尝试绕过。
4. **无人值守用 Service Account**：后台/CI/长任务使用 1Password Service Account，仅授予最小 Vault 的只读权限；`OP_SERVICE_ACCOUNT_TOKEN` 本身是秘密，只通过钥匙串/环境注入，不得写入脚本、仓库或对话。
5. **SSH 私钥不出 1Password**：Git/SSH 一律经 1Password SSH Agent socket（`~/.ssh/config.d/10-1password.conf` 的 `IdentityAgent`）；`ssh-add -l` 只枚举公钥，不得导出私钥文件。
6. **Agent 调用 spacepro 的边界**：优先 `--json`（Envelope 默认脱敏 serial/IP/token）；MCP 默认 `--readonly` 隐藏全部写工具，`spacepro_mac_keepawake_install` 属 `high_risk`，只有在 MCP `--allow-write` 且调用参数显式 `confirm:true`、并已向用户展示 `--dry-run` 计划与取得明确授权时才可调用。任何 LaunchAgent 安装/卸载、本机 LaunchAgents 目录变更都属于需要用户在场/明确授权的操作；Agent 不得自行执行 R3 实装步骤。

---

## 六、macOS iPhone Mirroring 与 iOS Secure Enclave Face ID 硬边界

### 1. 用 macOS iPhone Mirroring 把“看手机”收进 Space Pro 虚拟屏
- **工作方式**：通过 macOS 原生 **iPhone 镜像（iPhone Mirroring）**，可在已经投进 PICO Space Pro 的 Mac 空间屏里直接查看 iPhone 通知、读取银行/短信/Authenticator 验证码、回复手机专属 App 消息与跨设备剪贴板粘贴——**实体 iPhone 全程保持锁屏平放桌面，不需要摘头显，也不需要刷 Face ID**。
- **连接与安全前提**：
  - Mac 与 iPhone 登录同一 Apple Account（开启 2FA）、打开 Wi-Fi 与蓝牙且处于近距范围；
  - 在 Mac 端可通过 **Touch ID 或 Apple Watch / Mac 认证**批准启动镜像会话（可在 iPhone Mirroring 设置中按需选择每次验证或自动验证）；
  - **物理互斥保护**：一旦你亲手拿起并解锁实体 iPhone，Mac 端镜像会自动断开；反之镜像期间物理 iPhone 屏幕维持锁定，防止旁人窥屏。

### 2. iOS Secure Enclave & Face ID 的不可逾越边界（明确声明）

> **零绕过声明**：iOS 锁屏认证与生物特征密钥受硬件 **Secure Enclave** 保护。任何第三方 App、蓝牙外设、局域网脚本或头显桥接程序都**无法也绝不应该**绕过 iOS 锁屏或 Face ID 校验。

在佩戴 PICO Space Pro 的真实场景下，必须清晰区分以下行为边界：

| iOS 操作场景 | 系统真实行为 | 正确应对方式 |
| :--- | :--- | :--- |
| **解锁 iPhone 锁屏（开启「使用 Apple Watch 解锁 iPhone」）** | Apple 官方设计支持口罩、太阳镜与滑雪镜场景，前提是 Face ID 识别到受支持的遮挡特征且手表已解锁并贴近。**由于全包裹式 XR 头显同时遮挡双眼与鼻梁，实测在多数角度/光线下触发不稳定或直接失败。** | 日常查收消息与验证码直接走 **macOS iPhone Mirroring**，不必频繁拿起实体手机 |
| **Apple Pay 支付 / App Store 购买** | **Apple 官方明确禁止**通过「Apple Watch 解锁」批准（即便滑雪镜成功解锁了锁屏也不例外） | 必须摘/掀头显刷 Face ID，或手动输入 iPhone 密码，或直接用 **Apple Watch 自身 Apple Pay** 支付 |
| **iCloud 钥匙串 / Apple 密码 App / 受 Face ID 保护的 App（银行、iOS 端 1Password、企业验证器）** | **受 Secure Enclave 强制保护，严禁手表代签** | 密码与 2FA 尽量在 **Mac 端 1Password（支持 Watch 解锁）** 或 Passkey 流程中完成；确实需在手机端核验的敏感金融操作，乖乖输入密码或摘头显刷脸 |

---

## 七、快速排障与上线核验表

| 现象 | 常见根因 | 快速验证与修复 |
| :--- | :--- | :--- |
| `spacepro mac keepawake install --dry-run` 报 `ADB_NOT_FOUND`（exit 3） | 最小 PATH 下找不到裸 `adb`，且 `/opt/homebrew/bin/adb`、`/usr/local/bin/adb` 均不存在 | 新版 CLI 会自动回退两个标准路径；仍失败则 `brew install android-platform-tools`，或把 adb 软链到 `/opt/homebrew/bin/adb`；随后重新 `install --confirm` 让 plist 固化 PATH |
| 服务“已安装”但日志每个 tick 都是 `state=offline`，或 adb 报 `more than one device/emulator` | 旧版 install 未透传 `--device`、plist 无 `ADB_SERIAL`；本机同时挂 USB + 多个网络 transport | 重新执行 `spacepro mac keepawake install --dry-run --json` 核对 `serial_source/program_arguments`，再 `install --confirm`；或手工 `keepawake --device <serial>` 验证 |
| 拔掉 USB-C 后 wear-guard 出现 `offline`（或事件带 `rerouted=true`/`serial` 切到网络 target） | 安装时固化的是 USB serial，拔线后该 transport 消失；新版轮询器会在一个 interval 内重解析并故障转移到 `127.0.0.1:15555`/`<ip>:5555`；若无线桥未搭建则无存活 transport，安全释放 caffeinate | 先 `adb devices -l` 确认网络 transport；搭好 Phase 2 无线桥后用 `spacepro mac keepawake install --device 127.0.0.1:15555 --confirm` 重固化耐久 target；看日志事件 `serial/transport/rerouted` 确认切换 |
| `watch-check` 的 `apple_watch_auto_unlock=bluetooth_off` | 蓝牙关闭（`ControllerPowerState=0`）且无 sharingd 配对证据 | 打开蓝牙与 Wi-Fi，按 `data.checks` 中 `apple_watch_auto_unlock` 项的 remediation 核对系统设置开关，再重跑 `watch-check --json` |
| `watch-check` 显示 `pairing_present_needs_toggle_confirm` | sharingd 有手表配对证据，但主开关键在当前 macOS 不可只读确证 | 这是预期的保守降级：到系统设置目视确认 Apple Watch 解锁开关 ON，并完成一次真实 Watch 解锁（验收表第 6 行） |
| Mac 唤醒时不触发 Apple Watch 自动解锁 | 蓝牙/Wi-Fi 瞬断、手表未开启手腕检测、Mac 处于冷开机后首次登录，或开启了 Internet Sharing | 确认系统设置开关已开；重启后先输入一次 Mac 密码建立初始会话；`watch-check --json` 看 sharingd 证据 |
| `op` 突然报超时或未认证 | 超过 **10 分钟空闲**、满 **12 小时上限**，或 Mac 休眠触发 1Password 桌面端锁定 | 确认 1Password 桌面端处于打开并解锁态；部署第 5 节 `wear-guard` 防止佩戴期误休眠；Agent 取密遵守 5.6 |
| SSH 提示 `BiometryUnavailable` 或回退问密码 | `SSH_AUTH_SOCK` 未指向 1Password Socket，或 Watch 生物授权通道临时抖动 | 运行 `ssh-add -l` 检查 Socket；轻触 1Password 桌面端解锁一次或切换 Touch ID |
| `sudo` 不弹 Touch ID / Watch（尤其在 `tmux` 内） | 未创建 `/etc/pam.d/sudo_local`，或在 `tmux` 脱离了 GUI bootstrap namespace | 核查 `cat /etc/pam.d/sudo_local`；先在原生 Terminal.app 跑 `sudo -k && sudo -v` 排除 `tmux` 影响 |
| 摘下头显后 Mac 依然不休眠 | 其他 App（如 OBS/视频会议）持有了电源断言，或 `caffeinate` 设了过长 TTL | 运行 `pmset -g assertions` 排查具体进程；确保 `wear-guard` 使用短 TTL（默认 `45s`，略大于 `20s` 轮询）而非无期限后台常驻；`spacepro mac keepawake uninstall --confirm` 可彻底移除 |

---

## 相关仓库文档

- 探索备忘与可行性来源：[`docs/IDEAS.md`](IDEAS.md)
- 无线 ADB / SSH / `tailcat` 持久化（为 `wear-guard` 提供免线 `dumpsys power` 通道）：[`docs/WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md)
- `PICO Connect` 多屏、OBS 投屏与工具链规则：[`docs/TOOLCHAIN_AND_WORKFLOWS.md`](TOOLCHAIN_AND_WORKFLOWS.md)
- 佩戴守护两个安装静默失效缺陷的登记与修复：[`docs/PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) 2.6 节
