# 佩戴 PICO Space Pro 时的 Mac × Apple Watch × 1Password 无感安全工作流

> **核心安全原则（Zero Bypass）**：本文档所有方案均严格基于 **Apple 官方安全机制**、**1Password 官方桌面/CLI/SSH 集成**与 **macOS 标准 PAM 认证接口**。**严禁且绝不提供任何绕过 FileVault、macOS 锁屏、SIP 或 iOS Secure Enclave / Face ID 的黑客手段或降级方案。**

佩戴 **PICO Space Pro** 通过 `PICO Connect` 在空间多屏上写代码、看文档或开会时，最打断心流的日常摩擦来自四件事：
1. 面部被头显遮挡，iPhone Face ID 屡屡失效；
2. 专注看屏幕或语音交互几分钟未碰键鼠，Mac 自动息屏锁屏，连带断开串流与凭据会话；
3. 终端跑 `sudo`、Git SSH 签名或 `op` 取凭据时频繁弹窗打断；
4. 手机收到验证码或通知，不得不反复摘下头显解锁实体 iPhone。

下面是一套经实测验证、**在不削弱任何安全强度的前提下把认证摩擦降到最低**的完整配置方案。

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
- **无人值守自动化建议**：若是长期后台任务或 CI 流水线，**不要依赖个人交互式桌面授权**，应按官方规范使用最小权限的 **1Password Service Accounts**（限定只读特定 Vault）。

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

## 五、与 Space Pro 佩戴状态联动的 `caffeinate -diu` 防误锁屏守护

### 1. 为什么要做“佩戴联动”而不是永久关掉锁屏？
直接把 macOS 息屏锁屏设成“永不”会带来严重的物理安全隐患——摘下头显离开工位时 Mac 仍处于解锁态。  
正确的工程做法是**把 Mac 保活严格绑定在 Space Pro 真实的佩戴状态上**：
- 真机 `adb shell dumpsys power` 已验证暴露两项权威只读状态：
  - `mWakefulness=Awake`（头显处于唤醒使用状态，非休眠/待机）；
  - `mProximityPositive=true`（头显距离传感器检测到佩戴在头上，而非摆在桌面上）。
- 仅当**两者同时为真**时，Mac 侧刷新一次短 TTL 的 **`caffeinate -diu -t <ttl>`**（`-d` 阻止显示器休眠、`-i` 阻止系统空闲休眠、`-u` 声明用户活跃）；
- 一旦用户**摘下头显**（`mProximityPositive=false`）、头显休眠（`mWakefulness!=Awake`）或断开连接，脚本立刻不再续期，Mac 按你原本配置的安全策略自动锁屏并锁定 1Password。

### 2. 参考守护脚本（零硬编码、纯只读探测）

可将以下脚本保存为本机个人工具（例如 `~/.local/bin/spacepro-wear-guard.sh`，权限 `chmod 700`），通过环境变量传入 `ADB_SERIAL`（支持 USB `<serial>` 或无线 `<headset-ip>:5555`）：

```bash
#!/usr/bin/env bash
set -euo pipefail

# Poll interval (seconds) and short caffeinate assertion TTL (seconds).
# Keep TTL slightly larger than POLL_INTERVAL so removal releases quickly.
POLL_INTERVAL="${POLL_INTERVAL:-20}"
ASSERT_TTL="${ASSERT_TTL:-35}"
ADB_BIN="${ADB_BIN:-$(command -v adb || echo /opt/homebrew/bin/adb)}"

adb_args=()
if [[ -n "${ADB_SERIAL:-}" ]]; then
  adb_args=(-s "$ADB_SERIAL")
fi

is_headset_worn_and_awake() {
  local dump
  dump="$("$ADB_BIN" "${adb_args[@]}" shell dumpsys power 2>/dev/null | tr -d '\r' || true)"
  [[ -n "$dump" ]] || return 1
  grep -q 'mWakefulness=Awake' <<<"$dump" || return 1
  grep -q 'mProximityPositive=true' <<<"$dump" || return 1
  return 0
}

echo "[wear-guard] started (poll=${POLL_INTERVAL}s, ttl=${ASSERT_TTL}s)"
while true; do
  if is_headset_worn_and_awake; then
    # Fire a bounded assertion that expires automatically if this loop exits or headset is removed.
    caffeinate -diu -t "$ASSERT_TTL" >/dev/null 2>&1 &
  fi
  sleep "$POLL_INTERVAL"
done
```

### 3. 用户级 `LaunchAgent` 托管与核验

在 macOS 上优先以**当前登录用户级 `LaunchAgent`**（`~/Library/LaunchAgents/local.spacepro.wear-guard.plist`）托管，无需提权，注销即自动停止：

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
    <string>/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin</string>
  </dict>
  <key>RunAtLoad</key>
  <true/>
  <key>KeepAlive</key>
  <true/>
</dict>
</plist>
```

加载并验证 `caffeinate` 电源断言是否随佩戴/摘下实时出现与消失：

```bash
launchctl bootstrap "gui/$(id -u)" ~/Library/LaunchAgents/local.spacepro.wear-guard.plist

# 戴上 Space Pro 等待 20s 后检查：应看到 caffeinate 持有 PreventUserIdleDisplaySleep / PreventUserIdleSystemSleep
pmset -g assertions | grep -i caffeinate

# 摘下 Space Pro 等待 ~35s 后再次检查：断言自动清空，恢复正常锁屏策略
pmset -g assertions | grep -i caffeinate || echo "Released cleanly"
```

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
| Mac 唤醒时不触发 Apple Watch 自动解锁 | 蓝牙/Wi-Fi 瞬断、手表未开启手腕检测、Mac 处于冷开机后首次登录，或开启了 Internet Sharing | 确认系统设置开关已开；重启后先输入一次 Mac 密码建立初始会话 |
| `op` 突然报超时或未认证 | 超过 **10 分钟空闲**、满 **12 小时上限**，或 Mac 休眠触发 1Password 桌面端锁定 | 确认 1Password 桌面端处于打开并解锁态；部署第 5 节 `wear-guard` 防止佩戴期误休眠 |
| SSH 提示 `BiometryUnavailable` 或回退问密码 | `SSH_AUTH_SOCK` 未指向 1Password Socket，或 Watch 生物授权通道临时抖动 | 运行 `ssh-add -l` 检查 Socket；轻触 1Password 桌面端解锁一次或切换 Touch ID |
| `sudo` 不弹 Touch ID / Watch（尤其在 `tmux` 内） | 未创建 `/etc/pam.d/sudo_local`，或在 `tmux` 脱离了 GUI bootstrap namespace | 核查 `cat /etc/pam.d/sudo_local`；先在原生 Terminal.app 跑 `sudo -k && sudo -v` 排除 `tmux` 影响 |
| 摘下头显后 Mac 依然不休眠 | 其他 App（如 OBS/视频会议）持有了电源断言，或 `caffeinate` 设了过长 TTL | 运行 `pmset -g assertions` 排查具体进程；确保 `wear-guard` 使用短 TTL（如 `35s`）而非无期限后台常驻 |

---

## 相关仓库文档

- 探索备忘与可行性来源：[`docs/IDEAS.md`](IDEAS.md)
- 无线 ADB / SSH / `tailcat` 持久化（为 `wear-guard` 提供免线 `dumpsys power` 通道）：[`docs/WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md)
- `PICO Connect` 多屏、OBS 投屏与工具链规则：[`docs/TOOLCHAIN_AND_WORKFLOWS.md`](TOOLCHAIN_AND_WORKFLOWS.md)
