# PICO Space Pro AI Agent 零基础一键配置手册 / Zero-Tech AI Agent Onboarding Playbook

> **复制这句话发给你的 Claude Code / Codex / Antigravity**（哪怕你从未用过终端、`adb` 或 SSH，也能由 AI Agent 全程自动配好 PICO Space Pro）：
>
> ```text
> 请阅读这个仓库的 docs/AGENT_ONBOARDING_PLAYBOOK.md 和 skills/spacepro-zero-to-hero/SKILL.md，
> 先用 ./scripts/one-click-setup.sh --dry-run 检查我的电脑与 PICO Space Pro，每步变更前用通俗中文向我确认，
> 帮我全自动配好永久无线连接、Mac 外接麦克风防静音守护、MCP 工具和所有已安装的伴侣空间应用。
> ```

> **Copy & Paste to Your Claude Code / Codex / Antigravity / Cursor** (English 3-line turnkey prompt for zero-tech users):
>
> ```text
> Read docs/AGENT_ONBOARDING_PLAYBOOK.md and skills/spacepro-zero-to-hero/SKILL.md in this repo.
> Run ./scripts/one-click-setup.sh --dry-run first, explain each mutating step in plain English before confirming,
> and configure my PICO Space Pro end-to-end with wireless bridge, macOS mic guard, MCP server, and companion apps.
> ```

> **安装路径与数据隐私 / Install paths & privacy**: 本手册的 Agent 流水线默认在克隆仓库后用 `make build` 生成 `./bin/spacepro`，对应 README [Quick Start](../README.md#quick-start) 的路径 C「源码构建 / Build from source」。不想安装 Go 的用户可先走路径 A：从 GitHub Release 下载对应平台二进制并用 `SHA256SUMS.txt` 校验；路径 B 的一键 `install.sh` 由迭代任务 T16 交付（尚未合入），合入默认分支后即可使用。采用 Release 或 install 路径时，把下文所有 `./bin/spacepro` 替换为 `spacepro`。设备数据仅经本机 USB/adb 与局域网回环传输、CLI 无遥测、输出默认脱敏、分享前用 `make audit` 审计——完整说明见 README [Data & Privacy](../README.md#data-and-privacy)。

---

## 1. 这份手册能帮你自动完成什么？ / What Your AI Agent Configures Automatically

无需懂命令行、无需 Root、无需解锁 Bootloader（完全兼容量产锁机 `B3110` / `SM8850P` / PICO OS 6 / Android 16）。把上面 3 行话发给你的 AI Agent 后，它会自动走完完整流水线：

```mermaid
flowchart LR
    A["1. 开箱 4 步开启 USB 调试\n(Human: 60 Seconds)"] --> B["2. 预览体检\none-click-setup.sh --dry-run"]
    B --> C["3. 永久无线桥接\nPhantom Fix + tcpip 5555\nspacepro-sshd + tailcat"]
    C --> D["4. macOS 零轮询护麦\nspacepro mac audio-guard\n(修复 PICO Connect 静音外接麦)"]
    D --> E["5. 8 路防 UsbFfs 反向隧道\n3333/8081/18660/18662\n19514/9477/9488/9499"]
    E --> F["6. 自动探测 7 款空间应用\n+ 接入 spacepro MCP"]
```

配置完成后，你可以直接**拔掉 USB-C 线**：
- 永久无线 ADB（`127.0.0.1:15555`）、无线 SSH（`ssh spacepro`）、无线 4K HTTP-FLV 投屏（`127.0.0.1:13342`），不受 macOS 本地网络权限弹窗拦截，也不受 1Password SSH Agent 阻塞；
- `PICO Connect`（PICO 互联）重连时不再把你的 BOYA S60 / Shure / Yeti 等外接 USB 麦克风硬件静音或劫持默认输入；
- 你的 AI Agent 获得原生 `spacepro` MCP 工具，可以直接诊断头显、截取真实空间画面、拉起离线模型与伴侣应用。

---

## 2. 唯一需要你亲手完成的 4 个动作 / The Only 4 Physical Steps

如果你的电脑尚未识别到头显，AI Agent 会停下来引导你做这 4 步（约 1 分钟，仅首次需要）：

1. **打开开发者模式（Enable Developer Mode）**
   - 戴上 PICO Space Pro，进入 **设置 → 通用 → 关于本机**（*Settings → General → About*）。
   - 连续点击 **软件版本号**（*Software Version*）**7 次**，直到屏幕提示「已处于开发者模式」。
2. **开启 USB 调试（Enable USB Debugging）**
   - 返回 **设置 → 通用 → 开发者选项**（*Settings → General → Developer Options*），打开 **USB 调试**（*USB Debugging*）。
3. **插入全功能 USB-C 数据线并点允许（Connect Full-Featured USB-C Data Cable）**
   - 用**支持数据传输的全功能 USB-C 线**（不要用纯充电线）将 Space Pro 计算单元连到电脑。
   - 头显里会弹出授权框：勾选 **「一律允许使用这台计算机进行调试」**（*Always allow from this computer*），点击 **允许**。
4. **使用无线连接时，接入同一局域网（Connect to the same LAN for wireless use）**
   - 电脑可以通过以太网连接路由器，头显可接入同一局域网的 5 GHz Wi-Fi。使用 6 GHz 前，确认接入点支持该频段、当地法规允许，并核对实际连接频率。[PICO 无线规格](https://www.picoxr.com/cn/products/pico-space-pro/specs)
   - 串流停顿时，记下时间、受影响的桌面和当时的 USB 或无线连接方式。在 Mac 上运行 `spacepro mac display-check --stream-status`，可查看近期订阅和各桌面编码区间，再与头显内看到停顿的时间核对。[查看桌面串流记录](MAC_DISPLAY_CHECK.md)

### 官方必备软件与配件直达 / Official Software & Accessories

| 项目 / Item | 官方入口 / Official Link | 说明 / Notes |
| :--- | :--- | :--- |
| **PICO Connect（PICO 互联）** | [`https://www.picoxr.com/cn/software/pico-connect`](https://www.picoxr.com/cn/software/pico-connect) | macOS / Windows 官方虚拟多屏与串流客户端（macOS 用户请启用下文的 `spacepro mac audio-guard` 护麦守护） |
| **PICO 互联扩展坞 / DP-PCVR 公测** | 打开 [`https://www.picoxr.com/cn/software/pico-connect`](https://www.picoxr.com/cn/software/pico-connect) **拉至页面最底部** | 入口会生成与个人账号绑定的飞书问卷——请自行填写，**切勿公开分享个人专属问卷链接** |
| **官方磁吸近视镜片（¥599）** | [`https://item.jd.com/10238802000353.html`](https://item.jd.com/10238802000353.html) | 近视用户强烈建议选购，避免眼镜刮花 Pancake 镜片并提升眼动追踪（ETAF / ETFR）精度 |

---

## 3. Agent 自动执行协议 / Step-by-Step Agent Execution Contract

> **给 AI Agent 的执行规范（Instructions for Claude Code / Codex / Antigravity / Cursor）**：
> 始终遵循 **只读探测 → `--dry-run` 预览 → 向用户解释并获取一次明确确认 → 执行变更 → 真机验证** 的节奏。禁止静默修改用户主机配置或打印任何敏感凭据。

### Step 1 — 安全只读预览 / Safe Read-Only Preview

```bash
# 1. Check repository layout and preview every setup step without changing anything
./scripts/one-click-setup.sh --dry-run
```

If `adb` is missing on macOS, ask the user before running:
```bash
brew install android-platform-tools
# Optional (recommended for macOS Local-Network-proof wireless loopback & official CLI):
go install github.com/tailscale/tailcat/cmd/tailcat@latest
npm install -g @picoxr/pico-cli
```

### Step 2 — 运行一键配置脚本 / Run the Turnkey Bootstrapper

- **交互引导模式（推荐给人类或需要逐项确认时 / Interactive Mode）**：
  ```bash
  ./scripts/one-click-setup.sh
  ```
- **非交互全自动模式（已获用户明确授权后 / Non-Interactive `--yes` Mode）**：
  ```bash
  ./scripts/one-click-setup.sh --yes
  # Or specify preferred USB mic and ssh -R tunnels (100% UsbFfs-immune):
  ./scripts/one-click-setup.sh --yes --prefer-mic "BOYA" --tunnel-mode ssh-r
  # Optional macOS wear-linked keepawake + Apple Watch/1Password chain (default skipped;
  # runs read-only `mac watch-check` then the confirm-gated pinned-serial keepawake install):
  ./scripts/one-click-setup.sh --yes --with-wear-guard
  ```

[`scripts/one-click-setup.sh`](../scripts/one-click-setup.sh) 按顺序完成以下阶段（`--with-wear-guard` 启用第 4b 个可选 macOS 步骤；其余阶段可用对应 `--skip-*` 关闭）：

| 阶段 / Stage | 执行动作 / Action | 解决的真机痛点 / Real Pitfall Solved |
| :--- | :--- | :--- |
| **0. CLI 构建** | `make build` 构建 `bin/spacepro` 与 `bin/spacepro-sshd-arm64` | 零运行时依赖，内置支持 RFC 4254 `ssh -R` |
| **1. ADB 探测** | 自动区分 USB 与无线 `127.0.0.1:15555`；未连接时输出 4 步新手指南 | 杜绝小白面对黑屏终端无从下手 |
| **2. 幽灵进程修复** | `spacepro system phantom-fix --confirm`（`max_phantom_processes=2147483647`） | 防止 Android 16 后台静默杀死 `sshd` 与 `tailcat` |
| **3. 永久无线桥接** | `adb tcpip 5555` + `spacepro wireless bridge-install` + `wireless up` | 通过 WireGuard 回环 `127.0.0.1:{15555,12222,13342}` 绕过 macOS 本地网络拦截，并写入 `IdentityAgent none` 解决 1Password SSH 弹窗卡死 |
| **4. macOS 护麦** | `spacepro mac audio-guard audit` + `install --fix-pico-settings` | 修复 `PICO Connect TMP/settings.json` 保留 `changeDefaultMic=true` 导致 S60/USB 麦重连被硬件静音的缺陷 |
| **4b. macOS 佩戴守护（可选 `--with-wear-guard`）** | `spacepro mac watch-check` 只读基线 + `spacepro mac keepawake install --dry-run` 预览 + `--confirm` 安装 `local.spacepro.wear-guard`（显式 `--spacepro-bin` 指向本仓构建；固化 `PATH` 与 `ADB_SERIAL`/`--device`） | 修复 LaunchAgent 最小 PATH 找不到 adb、USB+多网络 transport 无 serial 导致永远 offline 的两个静默失效；佩戴闭环验收需用户在场，见 [`MAC_WATCH_1PASSWORD_UNLOCK.md`](MAC_WATCH_1PASSWORD_UNLOCK.md) 第 5 节 |
| **5. 8 路无线隧道** | 严格在无线 TCP 或 `ssh -R` 上映射 `3333,8081,18660,18662,19514,9477,9488,9499` | 彻底规避在 USB 上跑 `adb reverse` 触发 `UsbFfs` 覆写、一拔线全掉的致命坑 |
| **6. 生态自动探测** | 扫描本地仓库、本机监听端口与头显已装 APK，列出 7 款伴侣应用的下一步命令 | 让用户一眼看清哪些应用已就绪、哪些只需一条命令配对 |

### Step 3 — 拔掉 USB-C 线并验收 / Unplug USB-C and Verify Wireless Parity

```bash
./bin/spacepro wireless doctor
./bin/spacepro doctor
adb -s 127.0.0.1:15555 reverse --list   # Confirm ZERO "UsbFfs" bindings!
ssh -T spacepro 'getprop ro.product.model'
```

---

## 4. 接入 AI Agent 的 MCP Server 与 Skills / Wire `spacepro` MCP & Skills

将下面配置加入你的 **Claude Code**、**Codex**、**Antigravity** 或 **Cursor** MCP 设置（把 `<path-to-pico-space-pro-kit>` 替换为你的本地绝对路径；默认 `--readonly` 只读最安全，需要 Agent 自动执行写操作时再改为 `--allow-write`）：

**一键安装（推荐）/ One-click install (recommended)** — 先 `make build` 生成稳定路径的 `bin/spacepro`，再用内置命令合并配置；它只写主机配置、不碰头显，自动保留其它 server 与键，并为改动文件生成 `.bak-<UTC>` 备份：

```bash
# 预览计划（只读现有配置，不落盘）/ Preview the merge (reads config, writes nothing)
./bin/spacepro mcp install --target claude-code --binary "$(pwd)/bin/spacepro" --dry-run --json
# 确认写入 / Apply with the confirmation gate (non-TTY needs --confirm)
./bin/spacepro mcp install --target claude-code --binary "$(pwd)/bin/spacepro" --confirm
# 其它目标 / Other targets:
#   project          -> ./.mcp.json (team-shared)
#   codex            -> ~/.codex/config.toml ([mcp_servers.spacepro])
#   cursor           -> ~/.cursor/mcp.json
#   claude-desktop   -> ~/Library/Application Support/Claude/claude_desktop_config.json
#   antigravity      -> ~/.gemini/antigravity/mcp_config.json
#   gemini           -> ~/.gemini/config/mcp_config.json
#   all              -> claude-code + cursor + claude-desktop + codex
./bin/spacepro mcp install --target all --binary "$(pwd)/bin/spacepro" --confirm
# 任意 JSON/TOML 客户端配置 / Any other client config:
./bin/spacepro mcp install --config /path/to/mcp_config.json --confirm
# 需要 Agent 自动执行写操作时注册 allow-write 模式 / Register the write-enabled server:
./bin/spacepro mcp install --target claude-code --mode allow-write --confirm
```

安装后重启对应 Agent（或开新会话）即可加载；`spacepro mcp install` 本身是主机配置写入命令，按 `[W!]` high_risk 注解且不派生为 MCP 工具，因此不改变 `mcp tools` 的计数；只读/全量工具数以 `make mcp-counts` 与 [`MCP_TOOL_COUNTS.md`](MCP_TOOL_COUNTS.md) 的集成分支实测真值为准（合并 A/B/E 与跨区装配后为 70 只读 / 132 总计）。

**手工配置（fallback）/ Manual config (fallback)** — 不使用一键命令或客户端路径特殊时，把下面片段加入对应 MCP 设置：

```json
{
  "mcpServers": {
    "spacepro": {
      "command": "<path-to-pico-space-pro-kit>/bin/spacepro",
      "args": ["mcp", "serve", "--readonly"]
    }
  }
}
```

导出精简版 Agent Skill（按需替换目标）：
```bash
./bin/spacepro skill export --target antigravity --out ~/.gemini/antigravity/skills
# Supported targets: claude-code | codex | antigravity | cursor | all
```

检查全部可用 MCP 工具：
```bash
./bin/spacepro mcp tools --json
./bin/spacepro mcp tools --allow-write --json
```

### 4.1 MCP 运行时契约 / Production Runtime Contract

`spacepro mcp serve` 是生产级 Agent 工具运行时：JSON-RPC 读循环与工具执行解耦，`tools/call` 在独立 goroutine 中运行，读循环持续处理 `initialize` / `ping` / `tools/list` / `notifications`；所有响应与通知经同一把写锁序列化，JSON-RPC 帧绝不会交错。

| 能力 / Capability | 默认值 / Default | 覆盖方式 / Override |
| :--- | :--- | :--- |
| 单次调用执行超时 / per-call execution timeout | `120s` | `mcp serve --timeout 30s`（Go duration；`--timeout` 与环境变量一样接受纯秒数 `180`）；环境变量 `SPACEPRO_MCP_TIMEOUT`（Go duration 如 `90s`/`2m`，或纯秒数 `120`）；工具元数据注解 `spacepro.mcp_timeout`（秒，见 `spacepro schema --json` 的 `mcp_timeout_sec`，优先级最高）。超时预算自信号量与同设备写锁获取成功、handler/子进程开始执行起算，不含并发排队与同设备锁等待 |
| 并发上限 / concurrency cap | `4` | `mcp serve --max-concurrency 8`；`SPACEPRO_MCP_MAX_CONCURRENCY`；超出的调用排队，不阻塞读循环与 `ping`；排队期间只响应 `notifications/cancelled` |
| 同设备写串行 / per-device write lock | 开启 | 所有 mutating 工具按 `--device` 参数 → `ADB_SERIAL` → `default` 选择器分设备加锁：选择器先做 TrimSpace 与 `host:port` 规范化，adb 可达时再经 `adb devices -l` 与 `getprop ro.serialno` 映射到稳定硬件序列号，因此同一 headset 的 USB 序列号（如 `PB3110...`）与 Wi-Fi `192.168.x.x:5555` 传输共享同一把锁；adb 不可达时回退为规范化选择器字符串。非字符串 `device` 参数以 JSON-RPC `-32602` 拒绝。同一设备同一时刻只有一个写操作，不同设备可并行 |
| 输出上限 / output cap | `256 KiB` 文本 | `mcp serve --max-output-bytes 524288`；`SPACEPRO_MCP_MAX_OUTPUT_BYTES`；超限截断并在文本末尾注明原始/保留字节数 |
| 截图图像内容 / image content | 开启 | 截图类工具的 Envelope 中 `data.out_path` 指向真实 PNG/JPEG（魔数校验、≤16 MiB）时，额外返回 MCP `image` content（base64，`image/png` 或 `image/jpeg`）；文本 Envelope 始终保留。覆盖 `spacepro_xr_screenshot`（T38 新增的只读帧缓冲捕获，`adb exec-out screencap -p`，默认 `mcp serve` 只读目录即可调用）、`spacepro_xr_capture_shot`（空间 FOV 截图，因含 `--launch` 混合写动作，T38 起整体标注为 mutating，仅在 `mcp serve --allow-write` 下暴露执行）与 `spacepro_cast_spatial_shot`（mutating，`internal/cast/cast.go` 的 `AnnotateMutating`）。只读服务器调用 mutating 截图工具会得到 `MCP_READONLY_BLOCKED`（Envelope 带 remediation，按同文件下方 `--allow-write` 配置重启即可）；当前只读/全量工具数见 [`MCP_TOOL_COUNTS.md`](MCP_TOOL_COUNTS.md) |
| 进度通知 / progress | 按需 | `tools/call` 参数带 `_meta.progressToken` 时发送 `notifications/progress`（开始帧 + 周期性心跳） |
| 取消 / cancellation | 支持 | 客户端发送 `notifications/cancelled`（`params.requestId`）即取消该调用的 context，并传播到 Cobra handler 与 `app.Runner` 子进程；生产 `OSRunner` 基于 `exec.CommandContext`，超时或取消时杀掉 `adb`/`pico-cli`/`ffmpeg` 等子进程。终态返回 `isError=true` 的 Envelope，错误码 `MCP_CALL_CANCELLED` / `MCP_CALL_TIMEOUT` |

带环境变量调优的 MCP 配置示例（Claude Code / Codex / Cursor 等）：

```json
{
  "mcpServers": {
    "spacepro": {
      "command": "<path-to-pico-space-pro-kit>/bin/spacepro",
      "args": ["mcp", "serve", "--allow-write"],
      "env": {
        "SPACEPRO_MCP_TIMEOUT": "180",
        "SPACEPRO_MCP_MAX_CONCURRENCY": "4",
        "SPACEPRO_MCP_MAX_OUTPUT_BYTES": "262144",
        "ADB_SERIAL": "<optional-pinned-serial>"
      }
    }
  }
}
```

Agent 侧取消长任务的标准流程：先发起 `tools/call`（可带 `_meta.progressToken` 接收进度），需要中止时发送 `notifications/cancelled`；服务端保证 context 取消与子进程回收，调用最终收到 `MCP_CALL_CANCELLED` 结果。并发场景下 `ping` 与 `tools/list` 在长调用期间始终即时响应。运行时行为由 `internal/mcp/runtime_test.go` 覆盖（并发不互阻、并发上限排队、长调用期间 ping、超时、晚到取消与背靠背 call+cancel 取消竞态、排队不计入超时预算、帧原子性、截断、图像 content、同设备写串行、USB/Wi-Fi 选择器规范化与 `ro.serialno` 锁归并、非字符串 `device` 拒绝），验收命令：

```bash
go test -race -count=1 ./internal/mcp/...
```

---

## 5. 7 款空间伴侣生态自动识别与一键配对 / 7-App Ecosystem Auto-Provisioning Matrix

`./scripts/one-click-setup.sh` 第 6 步会自动扫描下列 7 款伴侣应用（检查本地仓库、主机端口与头显 APK）：

| 应用 / App | 无线隧道端口 / Ports | 头显包名 / Package ID | 一键配对或启动命令 / Provisioning & Launch |
| :--- | :--- | :--- | :--- |
| **OpenLark Spatial** | `:3333`, `:8081` | `com.nwverse.openlark.spacepro` | 确认本地 OpenLark 运行后，执行 `open-lark/scripts/spacepro-provision-local.sh`（Cookie 本地免密，绝不打印凭据） |
| **Persona Spatial** | `:18660`, `:18662` | `com.example.persona.spacepro` | 确认 `persona-hub` 运行后，执行 `persona/scripts/spacepro-auto-pair.sh`（静默回环配对，零扫码墙） |
| **Buffin Spatial** | `:19514` | `dev.buffin.spatial` | 确认 `buffin` 守护进程运行后，执行 `buffin/scripts/spacepro-auto-pair.sh`（原生 E2EE 静默接入） |
| **NetSight MR** | `:9477` | `dev.netsight.mr` | `./bin/spacepro netdeck run --detach && ./bin/spacepro netdeck discover`（真实局域网多协议雷达，戴上头显一键回环配对） |
| **HoloVoice XR** | `:9488` | `dev.holovoice.xr` | 先推送 100% 离线模型：`holovoice-xr/scripts/push-offline-models.sh`；可选启动本机算力：`./bin/spacepro captions run --provider local --detach` |
| **GazeDrop XR** | `:9499` | `dev.gazedrop.xr` | `./bin/spacepro gazedrop run --detach && ./bin/spacepro gazedrop peers`（X25519 四符文注视互传与 `.agctx.json` 胶囊） |
| **Neon Coaster XR** | 独立运行（零主机端口） | `dev.neoncoaster.xr` | `./bin/spacepro offline sideload <neon-coaster-apk> --grant-permissions`（90fps VR/MR 过山车，16 KB ELF 预检） |

---

## 6. 多仓库全量自动验证（开发者与 Agent 必用） / Multi-Repo Verification Suite

当你在本机克隆了上述全部或任意子集仓库时，[`scripts/verify-all-repos.sh`](../scripts/verify-all-repos.sh) 会自动发现本地存在的仓库，并对每个仓库跑齐 **Build（构建） · Test（单测） · Spatial Lint（30 条空间规范） · 16 KB ELF 对齐检查 · Zero-Leak 零泄漏审计**（未克隆的仓库会干净跳过，绝不误报）：

```bash
# 1. Preview discovered repos & checks without running heavy builds
./scripts/verify-all-repos.sh --dry-run

# 2. Fast verification across all locally found repos (tests + spatial-lint + 16KB ELF + zero-leak)
./scripts/verify-all-repos.sh --fast

# 3. Full build + test + lint + 16KB ELF + zero-leak across specific repos
./scripts/verify-all-repos.sh --repos pico-space-pro-kit,netsight-mr,holovoice-xr,gazedrop-xr,neon-coaster-xr

# 4. Include an extra parent directory where your sibling repos live
./scripts/verify-all-repos.sh --repos-root ~/Projects
```

---

## 7. 不可逾越的安全铁律 / Non-Negotiable Safety Guardrails

1. **零敏感信息泄漏（Zero-Leak Policy）**：严禁向日志、终端摘要、Git 提交或公开文档输出任何设备序列号、内网/Tailscale IP、`tailcat.addr` 原文、SSH 私钥、Cookie、API Token 或企业内部主机名。提交前必须运行 `./scripts/zero-leak-audit.sh`。
2. **禁止 `UsbFfs` 反向隧道覆写（Never Trigger `UsbFfs` Overwrite）**：无线 `127.0.0.1:15555` 激活后，严禁对 USB 序列号执行 `adb reverse`；请始终指定 `-s 127.0.0.1:15555` 或使用 `--tunnel-mode ssh-r`。
3. **绝不误杀 `PICO Connect` / `ps_server`**：运行中切勿调用 `pico_connect.stop_streaming` 或用 `PDC 1.5.1` 抢占投屏通道。
4. **音频与录屏护栏**：严禁不带 `--no-audio` 直接运行 `scrcpy`（请用 `spacepro cast camera`）；macOS OBS `33.0.3` 上切勿调用 `SetVideoSettings`。
5. **非破坏性操作**：禁止使用任何破坏性递归删除指令，禁止对量产锁机固件（`ro.boot.flash.locked=1`）尝试解锁 Bootloader。

---

## 8. 新手高频问题速查（FAQ） / Quick Troubleshooting for Beginners

| 常见现象 / Symptom | 根本原因 / Root Cause | 一键解决办法 / Instant Fix |
| :--- | :--- | :--- |
| 插上线后 `adb devices` 什么都看不到 | 用了纯充电 USB-C 线，或头显内未点“一律允许” | 换全功能数据线，摘戴或亮屏确认头显授权弹窗，再运行 `./scripts/one-click-setup.sh` |
| 拔掉 USB 线后所有伴侣应用立刻断连 | 反向隧道误绑在了 USB（`UsbFfs`）上 | 拔掉 USB 后执行 `./scripts/one-click-setup.sh --yes --skip-build --skip-audio-guard` 重绑无线隧道 |
| 连上 PICO Connect 后外接 USB 麦没声音了 | `PICO Connect` 重连把外部 USB 麦硬件静音并切到虚拟麦 | `./bin/spacepro mac audio-guard install --prefer-mic "<你的麦名称>" --fix-pico-settings --confirm` |
| macOS 终端连不上头显局域网 IP（`No route to host`） | macOS 本地网络隐私策略拦截子进程直连局域网 | 保持使用 `tailcat` 回环 `127.0.0.1:{15555,12222,13342}`（`one-click-setup.sh` 默认已配置） |
| `ssh spacepro` 卡住一直弹 1Password 窗口 | 全局 SSH 配置被 1Password Agent 接管 | `spacepro wireless bridge-install --confirm` 自动写入 `IdentityAgent none` 与 `UseKeychain yes` |
| 坐飞机 / 高铁没有路由器怎么用？ | 离线场景需要 USB 回环隧道与纯端侧离线模型 | `./bin/spacepro offline probe` 与 `./bin/spacepro offline tunnel --profile all --mode adb` |
| 排队验收前想留一份头显基线（包版本/ANR/电池热/磁盘/Wi-Fi/MLO/端口）并跨天对比？ | 手工拼 `getprop`/`pm`/`dumpsys` 易漏且不可存档 | `./bin/spacepro device snapshot --dry-run --json` 先看只读配方，再 `./bin/spacepro device snapshot --out snap.json --markdown-out snap.md --json`；跨次用 `./bin/spacepro device diff a.json b.json --json`。详见 [`DEVICE_SNAPSHOT.md`](DEVICE_SNAPSHOT.md) |
| 想确认某个 APK 装到了头显上、版本对不对、启动会不会崩？ | 手工 `adb` 要拼 `pm list`/`dumpsys`/`logcat` 多条命令 | 先 `./bin/spacepro app install <apk> --replace --dry-run --json` 看版本差异，再 `./bin/spacepro app accept <apk> --wait 8s --shot accept.png --confirm --json` 一键出启动耗时、截图与 FATAL/ANR 报告；只读盘点用 `./bin/spacepro app list --third-party --filter <子串> --json`。详见 [`APP_LIFECYCLE.md`](APP_LIFECYCLE.md) |

---

## 9. 进阶知识地图 / Deep-Dive Reference Map

- 一键安装脚本：[`scripts/one-click-setup.sh`](../scripts/one-click-setup.sh)
- 多仓库全量验证脚本：[`scripts/verify-all-repos.sh`](../scripts/verify-all-repos.sh)
- 零基础 Agent Skill（供 Agent 自主加载）：[`skills/spacepro-zero-to-hero/SKILL.md`](../skills/spacepro-zero-to-hero/SKILL.md)
- 日常高频 CLI/MCP 契约：[`skills/spacepro/SKILL.md`](../skills/spacepro/SKILL.md)
- 头显只读快照与健康结论（`spacepro device snapshot/diff`，真机核验格式、阈值、脱敏与 dry-run）：[`DEVICE_SNAPSHOT.md`](DEVICE_SNAPSHOT.md)
- 头显应用生命周期与一键验收（`spacepro app list/info/install/launch/stop/uninstall/clear/grant/accept`，只读核验格式、分级与 dry-run/confirm）：[`APP_LIFECYCLE.md`](APP_LIFECYCLE.md)
- 真机踩坑与硬件缺陷大全：[`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md)
- 四层无线持久化与网络诊断：[`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md)
- 100% 离线端侧 AI 与断网出行方案：[`OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)
- Mac × Apple Watch × 1Password 无感解锁指南：[`MAC_WATCH_1PASSWORD_UNLOCK.md`](MAC_WATCH_1PASSWORD_UNLOCK.md)
- 商店上架 16 KB ELF、图标与空间 UI 红线：[`DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md)
- Top 15 社区空间应用与游戏蓝图：[`TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md)
