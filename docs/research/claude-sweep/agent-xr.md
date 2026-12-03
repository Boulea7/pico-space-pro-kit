# AI 编程 Agent × XR：头显里的 Claude Code/Codex、语音编程与 Agent 仪表盘调研

> 调研日期：2026-12-04（CST）。主题：AI 编程 Agent 与 XR 的结合——在头显里使用 Claude Code/Codex/MCP、语音编程、visionOS/Quest 上的终端与 Agent 仪表盘应用、社区有趣实践，以及 Persona/Buffin 的 PICO 客户端如何自动发现并接入本机 Agent 会话。
>
> 方法：通过 WebSearch（本会话共享搜索额度被并行泳道耗尽，仅 1 次查询成功）、WebFetch 深读 16 个来源、HN Algolia API 检索 20+ 组关键词、GitHub API/`gh` 核验 20+ 仓库元数据、iTunes Lookup API 核验 App Store 价格与版本，并通读本仓 `docs/` 已有相关文档与 Persona/Buffin 公开仓库文档。所有事实附编号来源，来源表见文末。证据分级：【官方】= 厂商/项目官方文档或仓库；【媒体】= 媒体/博客评测；【用户经验】= 个人实践文章或社区帖子；【API 核验】= 2026-12-04 实时 API 返回的元数据。
>
> **2026-12-04 事实核查泳道复核**：对来源表中 49 个 URL 经 iTunes Lookup、HN Algolia、GitHub 认证 API/GraphQL、npm registry、B 站 API 与 curl 全文抽查，重点核对价格、日期、star/commit 数与引用原话；JarVS/Multiplex/DashVox 的 App Store 价格与版本、8 个 HN 帖子的分数与日期（含 39403935 的 361 分/454 评论逐项复核）、20+ 仓库元数据与 5 个仓库 commit 总数（461/1348/1160/377/52）、PICO 插件 Skill 数（18/18/17）、pico-cli npm 描述及大量逐字引语均复核一致。已修正：glas.sh 推送日期（原误把仓库 updated_at 2026-12-03 当作推送日，实际最后推送 2026-09-05）、Typia 作者署名（页面为 Jeongho Nam）、B 站视频时间戳（API 为 2026-12-04 00:39 CST）、cccodroid 与 Multiplex 的推送日期；Buffin 两条引用的 `main` 文档路径实测 404（私有仓库，文档在 `feat/pico-space-pro-spatial-client` 分支），已改指正确分支并标注核验方式，结论内容经本机检出与源码逐项核对后保留。未发现完全虚构的来源或需删除的结论；全文无手机号、住址、密码、凭据或用户身份/雇主信息。
>
> 与同目录其他报告的分工：PICO 官方开发者账号/上架/比赛见 `pico-dev-account.md`、`pico-official-dev.md`、`pico-contests.md`；PICO 官方 Agent 工具链（`pico-cli`、`PICO-Intelligent-Plugins`）与 XR 开源仓库全景见 `github-xr-repos.md`；visionOS 商店模式与 Immersed 定价见 `avp-store-patterns.md`；B 站 Vibe Lab 案例见 `bili-space-pro.md`。本报告只补充"XR 终端/Agent 驾驶舱/语音编程/会话发现协议"这条新主线，不重复参数与账号流程。

## 结论速览

1. **"在头显里编排多个 AI 编程 Agent"在 2026 年下半年已经是一个有完整产品谱系的品类，而不是概念。** Apple Vision Pro 侧至少有四款可参考产品：JarVS（空间 VSCode 多 Agent 窗口，App Store 买断 **$8.99 / 中国区 ¥58**，2026-03-09 上架，v1.5）[1][2][3]；Multiplex（Apache-2.0 开源的 SSH/tmux/herdr 空间终端，免费+Pro，2026-07-24 上架，原生识别 Claude Code/Codex/Pi/Grok Build/Antigravity CLI/Hermes）[4][5][6]；glas.sh（MIT 预发布，多扇悬浮"玻璃"SSH 终端 + 端侧 Apple Foundation Models 命令助手）[7]；Desklings（MIT，把每个 Claude Code 会话变成 Vision Pro 桌面上的小机器人，hook+tmux 驱动，可在头显里审批权限、操作终端）[8]。
2. **Quest/Android 侧的主流现实路径仍是"头显当空间显示器，Agent 跑在 PC/Mac 上"。** 开发者 Jeongho Nam 用二手 Quest 3（约 $300）+ Immersed/Overay Desk 在一个视场内同时监看 4–5 个 Codex/Claude Code 窗口，持续 3–4 小时，核心价值是"危险 diff 早发现"而非替代物理键盘【用户经验】[9]。Immersed 官网支持 Pico 4、Quest 2/Pro/3、Apple Vision Pro，但**尚未列出 PICO Space Pro**[10]；第三方评测（2026-01-28，3.8/5）记录其免费 1 屏、付费 $9.99/月起最多 5 屏，且 Vision Pro 手势不能直接操作虚拟窗、主要靠物理键鼠透传【媒体】[11]。Quest 原生终端有 `neyham/moshvr`（GPL-3.0，原生 mosh/SSH + 空间工作区 + 可选云端语音输入，2026-11-20 仍在推送）[12]。
3. **语音编程在 2026 年长成了独立的"语音 Agent 控制层"，且共识是"语音不是听写，而是更高带宽的提示词通道"。** 代表性开源/商业项目：Dictare（MIT，100% 本地 Whisper/Parakeet 识别，经开放协议 OpenVIP/SSE 把转写投递给后台 Agent，无需窗口焦点）[13][14]；AgentWire（Apache-2.0，自托管"Claude Code 舰队驾驶舱"浏览器，带语音、tmux、worktree、调度器）[15][16]；DashVox（免费 iOS App，CarPlay/Apple Watch/Wear OS 语音遥控 Mac 上的 Claude Code/Codex，SSH 或自托管 Java 后端，2026-05-16 上架）[17][18]；Luke 已 308 重定向到 Vespin（ReviewStage/vespin，Apache-2.0，任务/inbox 协作 + Voice mode + MCP/CLI + 自有主机或云）[19][20]。一篇实测文章给出关键论据：打字会迫使用户压缩上下文，口述能把"上周 token 刷新改动导致重连竞态"这类跨文件假设完整表达给 Agent，结果更好；但需要安静反思的洞察类问题仍应打字【用户经验】[21]。
4. **"Agent 状态上空间视图"的技术基石已经收敛为三件套：Claude Code 官方 Hooks（30+ 生命周期事件、支持 HTTP hook、输入 JSON 含 `session_id`/`transcript_path`/`cwd`）、`~/.claude/projects/**/*.jsonl` 会话转录、tmux `capture-pane`/`send-keys`。** Desklings、Vibeview（MIT Go CLI，实时读 `~/.claude` 出 SSE 看板）[22]、claude-code-race（MIT，hook 事件驱动办公室大屏赛车榜）[23]、AgentWire 全部建立在这三块之上。官方 hooks 文档还确认了 `Notification`（permission_prompt/idle_prompt/agent_completed）、`PermissionRequest`、`Stop`、`SubagentStart/Stop` 等事件与 HTTP 投递、异步 hook、`terminalSequence` 桌面通知等机制【官方】[24]。
5. **Android 端"原生跑 AI 编程 Agent"的生态在 2026 年 11–12 月集中爆发，对 PICO Space Pro（Android 16、arm64、16GB RAM）有直接参考价值。** `greyoak111/cccodroid`（Apache-2.0，112★）免 root/proot 直接运行官方 linux-arm64 Claude Code（校验 Anthropic 签名清单），自带 WebView 聊天 GUI、xterm.js 真终端、约 250 个 Termux 包、MCP/插件/Skill 支持[25]；`nokryong/mobile-codex`（GPL-3.0，93★）APK 内打包 Codex app-server JSON-RPC 运行时 + Live 语音（25 音色、前台服务）+ 邀请 Claude/Gemini 同会话[26]；`scarif-labs/horus`（MIT，165★）在真实 Alpine Linux 工作区跑 Claude Code/Codex/OpenCode，免 root/Termux[27]；`SantoshKurmi/antigem`（539★）是包裹四家 CLI 的移动 IDE[28]。但这些项目均未声明 XR/头显适配，PICO OS 6 的后台执行、数据目录与 seccomp 限制必须真机验证。
6. **PICO 官方已把"AI Agent 开发"提升为一等入口，且 XR Agent 驾驶舱是明确的供给空白。** 本仓 `pico-official-dev.md` 已核验：`@picoxr/pico-cli@1.0.0`（2026-12-02）自述为 "AI toolchain and multi-agent orchestration framework for spatial computing"；`Pico-Developer/PICO-Intelligent-Plugins`（Apache-2.0，2026-12-02 推送，GitHub API 核验描述为 "AI development tools"）为 Claude Code 等 13 种 CLI Agent 宿主提供 MCP/Skill 插件市场[29][30]；`Pico-Developer/Unity-MCP-Extensions` 提供 "PICO XR feature construction APIs for Unity MCP agents"[31]。媒体报道 PICO 构建了可对接 Claude/Codex/Copilot 的 Agent 生态与 **Vibe Lab**——"the first XR store for vibecoded apps"，与官方 PICO Store 分离【媒体】[32]；本仓 `bili-space-pro.md` 已记录 UP「XR老关」全程 vibe coding 两个月做出 MR 游戏《平面事务局》上线 Vibe Lab 的一手案例[33]。
7. **对 Persona/Buffin 的核心架构建议：头显端不重写 Agent 运行时，而是做"空间 Agent 驾驶舱 + 本机会话发现桥"。** Persona hub（`github.com/nwverse/persona`，504★）已有跨机会话编排、Claude Code 进程环境变量扫描、`sessions/<pid>.json` 映射、launcher 推断、herdr pane 读取与转录增量确认等深机制[34][35]；Buffin（`github.com/buffin-ai/buffin`）已有 daemon(tRPC/WS) + `buffin pair` 一次性链接 + PICO APK（WebView + Kotlin 原生桥 + 证书固定加密隧道 + Android Keystore）+ 会话/审批/diff/终端接管的完整闭环[36][37]。缺的不是管道，而是**统一的"本机 Agent 会话发现与事件协议"和**空间化的多会话状态墙/语音审批/浮动终端**——Desklings 的参考实现把这条链路（hook→本地 daemon→PSK/TLS WebSocket→Bonjour 发现→头显）完整开源了[8]。
8. **变现与比赛路径清晰且时间窗口紧。** 可对标 JarVS 的 ¥58 买断 + Multiplex 的免费核心/Pro 增强，做 PICO 平台首个"Agent Deck"类应用，吃 PICO Space Program（中国区截止 2026-12-19，见本仓 `pico-contests.md` 与官方 `spaceprogram-cn.picoxr.com`）的 Agentic Workflow 叙事与 Vibe Lab 极速通道；开源核放在 `pico-space-pro-kit` 的 `spacepro agent` 命令/MCP 工具，商业层做头显空间 UI 与语音包。

## 详细发现

### 1. visionOS 上的空间编程与 Agent 产品谱系

#### 1.1 JarVS：空间 VSCode + 多 Agent 窗口（最直接的商业对标）

JarVS 是 Apple Vision Pro 上的空间开发产品，采用"Mac/Linux 主机 App + visionOS 瘦客户端"两段式架构：主机端运行与 vscode.dev 同源的 VSCode Server（macOS 14+ 菜单栏 App；Linux 为脚本安装的 systemd 用户服务，`jarvs pair` 生成配对码），头显端只渲染 VSCode 窗口与终端；代码、终端、扩展、Agent 进程全部留在主机[1][2]。

关键产品设计（官网原文要点）：

- **一个 Git worktree 对应一个项目窗口**："Each worktree appears as its own project"，每个 worktree 开一个独立浮动 VSCode 窗口与终端，可在其中启动 Claude Code、Codex、OpenCode、Aider、GitHub Copilot 或任何能在 VSCode 终端/扩展里运行的工具；FAQ 对"能同时跑多少 Agent"的回答是 "As many as you want."[1]
- **空间布局哲学**："No tabs, no splitting, just arrange them in space." 窗口按仓库分组并颜色编码，可聚焦某项目的 Agent 窗口或隐藏其他项目；Agent 在摘下头显后继续在主机运行[1][2]。
- **发现与网络**：自动发现本机主机（"Auto-discovery finds your host on the local network instantly"，无 IP、无配置文件），首次需同一 Wi-Fi 配对，之后 "Pair once locally, then connect from anywhere"；所有连接（含局域网）走 TLS；无需公网 IP/端口转发；支持离线本地使用（官网称适合飞机）；厂商声称局域网个位数毫秒延迟（厂商说法，未独立验证）[2]。
- **输入**：Siri 语音命令 + visionOS 原生眼手交互（look/tap/pinch/drag 管理 Agent 窗口）；实际编码仍依赖主机侧键盘/VSCode 输入[1][2]。
- **商业事实【API 核验】**：App Store ID `6759111444`，名称 JarVS，卖家 Julien Fouilhe，美国区 **$8.99**、中国区 **¥58.00**，版本 1.5，首次发布 2026-03-09，最低系统 visionOS 26.2，评分样本为 0；官网明确主机免费、头显端一次性买断、无订阅、无账号、含未来更新[3][2]。

对 PICO 的含义：JarVS 证明了"空间多窗口 + 每窗口一个 Agent"的付费意愿（¥58 价位与本仓 `avp-store-patterns.md` 建议的 ¥68–128 买断区间吻合），但它**只支持 visionOS 客户端 + Mac/Linux 主机，没有 PICO/Android 路线的任何公开信息**（官网与 App Store 均未提及，列入待验证）。PICO Space Pro 的眼手交互 + PICO OS 6 多窗 + 更轻的 264g 头显，是做同品类 PICO 原生版的窗口。

#### 1.2 Multiplex：开源的"舰队监控墙"终端（架构与 Agent 检测最值得抄）

`multiplex-term/Multiplex`（Apache-2.0，Swift 原生，GitHub API 2026-12-04 复核最新推送为 2026-12-01（最新提交为 bump vendored SwiftTerm 1.99.4）；抓取时 17★、461 commits（commit 总数经 GraphQL 复核一致））自我定位为 "An SSH / tmux / herdr terminal for Vision Pro, iPad and iPhone"，visionOS 优先、兼容 iPadOS（Stage Manager）与 iOS 17+[4]。App Store（ID `6790074057`，卖家 Jhen Jie Hong）显示免费、v1.5.2、2026-07-24 首发、评分 5（1 人），部分高级功能需 Multiplex Pro【API 核验】[5]；2026-08-13 曾上 Show HN（帖子 49284717）[6]。

与普通 SSH 终端的差异点：

- **Deck（舰队墙）**：不是一次一个 shell，而是并发探测多台主机，每个 tmux/herdr 会话基于远端 `capture-pane` 输出渲染成一张实时瓦片；打开瓦片即在独立空间窗口 attach；标签可在窗口间移动/合并而不断开会话[4]。
- **Agent 感知**：README 明确 "detects Claude Code, Codex, Pi, Grok Build, Antigravity CLI, and Hermes"，并能从终端画面解释出**待回答问题、权限请求、完成的回合、通知与 deck 级状态指示灯**；内置 Agent Bar 提供快捷动作与消息键；演示覆盖在 Vision Pro 的 herdr 与 iPad 的 tmux 中跑 Claude Code、打开文件查看器/内嵌浏览器、审 diff、发"开 PR/提交分支"指令[4]。
- **免手输接入**：`mpx bind` 配套 `mpx-cli` 在远端主机登记 App 的 SSH 公钥、首次连接固定主机指纹；入网邀请可通过二维码、**局域网发现+PIN**、`mpx --copy` 剪贴板三种方式到达 App；主机设置经 iCloud Keychain 跨设备同步[4]。
- **移动/空间输入系统**：键盘焦点仲裁、可定制 key rail、长按出 CTRL 组合、保存和弦与文本宏、IME、**带 RNNoise 降噪的听写**、远端滚动、tmux Copy Mode、文本选择；链接/远端路径可在终端旁浮动面板打开；SFTP 上传、自研干净室 Mosh 客户端、主屏 Widget、Shortcuts/Action Button、deep link、主题[4]。
- 技术栈：SwiftTerm 1.99.4（vendored）、Citadel 0.12.0 精确钉版（因 0.12.1 切换到未审计 fork）、swift-nio-ssh、RNNoise C 库（模型按需从 xiph.org 下载并 SHA-256 校验）；仓库含完整 App、单测/UI 测试、Fastlane、XcodeGen 与 `AGENTS.md`/`CLAUDE.md`/`DESIGN.md`[4]。

对我们的价值：Multiplex 的"capture-pane 瓦片墙 + Agent 状态语义解析 + 局域网 PIN 绑定 + 降噪听写"几乎就是 Persona/Buffin PICO 客户端应有的终端层产品形态；其 Apache-2.0 许可证允许借鉴代码与协议设计（Swift 代码不能直接用于 Kotlin/Android，但交互与状态模型可复刻）。注意它深度绑定 tmux/herdr——而 Persona 的引擎矩阵恰好包含 herdr/Orca，Buffin 自带 daemon 会话，两边都有等价的"持久会话 + 屏幕可读"基础。

#### 1.3 glas.sh：原生玻璃终端 + 端侧 AI 命令助手

`msitarzewski/glas.sh`（MIT，GitHub API 核验最后推送 2026-09-05，37★/52 commits，作者 Michael Sitarzewski；仓库 updated_at 为 2026-12-03，并非推送日期）是"为 Vision Pro 量身打造"的原生空间 SSH 终端（非 iPad 移植），预发布、尚未上 App Store[7]。核心体验是多扇可独立调透明度/玻璃密度/色调的悬浮终端窗，每窗连一台远端 Linux；支持 Immersive Focus Mode（压暗透视、Digital Crown 调深度）、空间 Widget（`glassh://` deep link 直连）、连接通知横幅[7]。

工程与能力：Swift 6 单 target 同时出 macOS/iOS/iPadOS/visionOS（部署底线 26）；SwiftTerm + Citadel + vendored swift-nio-ssh 做完整 PTY/ANSI/真彩；Tailscale API key/OAuth 自动发现 tailnet 设备（过滤 iOS/Android）；本地/远程/SOCKS5 端口转发、多跳 jump host、SFTP 浏览/批量传输、Asciicast v2 会话录制（输入录制需单独同意、512MiB 上限）、Secure Enclave P-256 密钥 + 用户在场认证、主机指纹追踪、指数退避重连[7]。

两个与本主题直接相关的点：① 内置 **Apple Foundation Models 端侧 AI**：Command Assistant 把自然语言转 shell 命令并按安全/中等/破坏性分级要求确认，Error Explainer 浮动诊断终端错误，官方宣称数据不出设备（项目说法）；② README 坦承 visionOS 不提供自定义透视模糊 API、短音频无法空间化等平台限制——这对我们在 PICO 上做玻璃材质/空间音频是同类预期管理[7]。

#### 1.4 Desklings：Claude Code 会话的空间"机器人剧场"（架构蓝图，重点）

`mthomas100/desklings`（代码 MIT、机器人/家具资产 CC0，抓取时仅 2 commits/0★，但文档与完成度极高）实现了 "One little robot per Claude Code session, on your real table in Apple Vision Pro"[8]。它是本报告找到的与"Persona/Buffin PICO 客户端自动发现并接入本机 Agent 会话"最同构的参考架构：

```
Claude Code (tmux 内)
  → hooks/desklings-hook（14 个事件，async/silent/exit 0，daemon 不在也不影响会话）
  → POST http://127.0.0.1:47811/hook（loopback 仅本机）
  → deskd（Swift Mac daemon）HookIntake / Hub / AgentBook（乱序事件去抖）
  → Tmux capture-pane -p -e（8Hz 轮询被看 pane，预览 1Hz；不 attach、不改变窗口尺寸）
  → MirrorServer :47812（TLS 1.2 ECDHE-PSK + ChaCha20-Poly1305 over WebSocket，
     32 字节 PSK 由 make pair 生成并嵌入 App 配置；"No key, no handshake."）
  → Bonjour _desklings._tcp 广播 + .local/LAN IP/Tailscale 回退发现
  → Vision Pro（Swift 6 / RealityKit / SwiftUI）：Shared Space 里的桌面 Volume，
     每个会话一个 Pod（Kenney 家具 + Quaternius RobotExpressive CC0）
```

状态→动画映射非常值得直接借鉴为我们的空间状态语言：`idle`（机器人休息/张望/跳舞，显示器暗）、`thinking/reading/browsing`（坐姿蓝灯；Read/Grep/Glob/LS/LSP/ToolSearch 与 WebFetch/WebSearch 归类）、`typing/running`（Edit/Write/Bash 等，蓝灯打字）、`delegating`（机器人打字 + 最多 3 个小机器人跑圈，由 Agent/Task 事件与 subagent 数驱动）、`waiting`（**橙灯 + 提示音，机器人站起转向用户挥手**——对应权限请求/提问/plan 审批）、`done`（绿灯、竖拇指、跳舞）、`failed`（红灯摇头）、`offline`（挥手淡出）[8]。

交互闭环：点机器人打开 `TerminalWindow`，内容是 tmux `capture-pane` 的 SwiftUI 24-bit 彩色文本；按键条可发 `1/2/3/方向/Return/Esc/Tab/Shift-Tab`，文本框经 `tmux send-keys` 注入，**可从头显完成权限应答**。安全声明一针见血："Sending keys to a Claude session is code execution on your Mac, so the link is the security boundary"[8]。

工程细节与坑：`make hooks` 修改 `~/.claude/settings.json` 安装 14 个事件钩子并备份；事件日志滚动保留每会话 60 条于 `~/.local/state/desklings/agents.json`（未加密）；内置 `DESKLINGS_DEMO=1` 三假会话演示模式与 `deskprobe`  Mac 侧测试桩；已在 Mac + visionOS 27 模拟器端到端验证（含目录信任与权限弹窗），但**物理 Vision Pro 全链路尚未验证**；作者建议 deskd 从终端/tmux 运行而非 LaunchAgent，因为 macOS 本地网络权限行为（Apple TN3179）；屏幕解析针对 Claude Code 2.1.x 调优[8]。

#### 1.5 其他 visionOS/远程桌面信号

- `illixion/Longwave`（MIT，11★，2026-11-19 推送）：Vision Pro 原生 Mac 串流/VNC/系统音频/**SSH 终端**/RTSP 广播/基于 CloudXR 的注视驱动 foveated PCVR[37a]。
- HN 上 2024-02 的 "Coding in Vision Pro" 讨论（帖子 39403935，361 分、454 评论）是品类起点；原始博客链接（willem.com）在 2026-12-04 已返回 404，讨论串本身仍可访问[38]。本仓 `TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md` 记录的社区共识痛点（重量、SSH 休眠 Broken pipe、小字眼疲劳）与 2026 年的新产品方向一致。
- Show HN "Throttle – Local Claude Cockpit for macOS, now with remote control"（帖子 48928918，2026-07-16）代表"Mac 本地 Claude 驾驶舱 + 远程控制"的桌面侧形态[39]；`teito-dev/claudecode-pushover-integration`（11★，2025-12）用 Pushover 把 Claude Code 通知推到 iPhone/Android/iPad，是最轻量的"离开屏幕也能审批"模式[40]。

### 2. Quest/Android 侧：串流监看实践与原生终端萌芽

#### 2.1 一个开发者的五 Agent VR 监看工作流（最具体的用户经验）

Typia 作者 Jeongho Nam 的长文（2026-05-04）描述了他在 AI 编程时代用 VR 监控 5 个 Agent 的日常【用户经验，非对照研究】[9]：

- **动机**：多个 Agent 并行时各自在思考/构建/测试/失败间等待；Agent 可能产出自信但危险的 diff。他的硬性要求是 "All 5 VSCode windows have to fit inside one field of view."——VR 在这里是"可调节的超大显示器层"，不替代笔记本与物理键盘。
- **硬件/串流**：Quest 3（二手 $300，单机约 515g；加后置电池绑带约 1.3kg）；笔记本跑串流端、头显跑客户端；他能余光瞥见物理键盘。
- **软件**：Immersed 提供可重复的五屏吸附布局（位置固定利于监控，免费层可测，高分辨率五屏需付费）；Overay Desk（文章强调拼写为 Overay）支持最多 6 屏，可细调宽高/分辨率/比例/距离/角度/曲率，他用四屏矩形放活跃 Agent + 旁屏放日志/低优先级任务，代价是手工排布时间。
- **Agent 编排**：同时开 4–5 个 Agent，通常在不同仓库（文中点名 typia、nestia、autobe、ttsc）；每个 VSCode 窗口左右分屏——一侧终端跑 Codex 或 Claude Code CLI，另一侧看被改源码/diff；每个虚拟工作区聚合 transcript、改动文件、diff、终端与测试输出。
- **监控/干预循环**：用周边视觉捕捉运动与异常大改动；重点排查测试文件被改、新依赖、快照重写、fixture 删除、与任务无关的大 diff、"为过测试而改测试"；发现可疑即停 Agent、对照 transcript 与真实文件、亲自读 diff、跑窄测试、不安全就丢弃。深度 Review 仍逐个进行，VR 只提供早期预警。
- **成本与结论**：佩戴+启动串流+配对约 1–2 分钟；摘机打断、压头发/眼镜印、颈肩负担真实；常连续 3–4 小时；他的总结是 "The annoying part is also what keeps me there."（戴上后摘机成本高，反而把人留在编码循环里）。文章还引用了他此前的事故复盘《AI deleted my tests and said all tests pass》与"8-billion-token incident"，说明**空间监控的价值恰恰在于 Agent 不可信时的人类把关**[9]。

这条实践对我们的产品定义极重要：XR Agent 应用的第一性需求不是"在头显里敲代码"，而是**多会话的态势感知 + 快速审批/叫停 + diff 审阅**；物理键盘仍是主要输入，头显负责"墙面"。

#### 2.2 串流/虚拟屏生态对 PICO 的覆盖现状

- Immersed 官网设备矩阵列出 Pico 4、Pico 3（链接指向 Pico 4 产品页）、Meta Quest 2/Pro/3、Apple Vision Pro、Visor；主机端提供 macOS 11+ / Windows 10 64 位 / Linux x86_64 AppImage；官方称 solo 模式最多从电脑 spawn 5 块虚拟显示器，协作也可共享 5 屏；**页面未出现 PICO Space Pro、Pico Neo，也没有任何 AI/Agent/终端功能描述**[10]。结合 SpatialAppHub 评测的价格与交互批评[11]，可以判断：Space Pro 首发期（2026-12）主流虚拟屏软件尚未适配新设备，这正是本仓 `avp-store-patterns.md` 点子 4「Space Desk 空间工作台」的时间窗。
- 本仓 `bili-space-pro.md` 已记录 Virtual Desktop 内测期出现 Space Pro 专属档位、PICO Connect 多虚拟屏等串流进展[41]，此处不重复。

#### 2.3 Quest 原生终端：moshvr

`neyham/moshvr`（GPL-3.0，GitHub API 核验 2026-11-20 推送）一句话描述即产品定位："A native mosh and SSH terminal for Meta Quest, with a spatial workspace and optional cloud speech input."[12] 它验证了"头显原生终端 + mosh 抗断连 + 空间工作区 + 语音"在 Quest 上的可行性，且与本仓 `TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md` 已列出的 `moshVR + tmux` 路线一致。注意 GPL-3.0 传染性：若参考其代码需以同许可证开源；我们更适合用独立实现 + 宽松许可的 mosh/SSH 库（Multiplex 的干净室 Mosh 与 Citadel 路线可参考）。

#### 2.4 Android 原生 Agent 运行时浪潮（PICO 同构平台的预演）

PICO Space Pro 是 Android 16 / arm64 / 16GB RAM，下列 2026 年底集中出现的 Android Agent 项目证明"Android 设备本地跑 Agent CLI + 图形/语音客户端"已无不可逾越的技术障碍：

| 项目 | 许可证/热度（API 核验 2026-12-04） | 架构要点 | 对 PICO 的参考点 |
|---|---|---|---|
| `greyoak111/cccodroid` [25] | Apache-2.0，112★，2026-12-02 推送（API 核验） | 不 root/proot/VM：直接运行官方 linux-arm64 Claude Code（首启下载约 290MB 并校验 Anthropic 签名 SHA-256 清单）；利用包名 `cc.codroid` 与 `com.termux` 同为 10 字符做路径重定位修复 RUNPATH/shebang；自带 glibc loader；67 行 seccomp 预加载把 Android 14 拦截的 `epoll_pwait2` 等转 ENOSYS；SDK28/SDK36 双 APK；可选 Shizuku；Java 外壳 + Node 网关（127.0.0.2 HTTP/SSE、256-bit token、HMAC）驱动未修改的 Claude stream-json；WebView 聊天 GUI + xterm.js 多标签真终端 + 约 250 个 Termux 包（clang/Node26/JDK21/Git/ffmpeg 等）；支持插件/Skill/MCP、会话导出、llama.cpp 端侧模型；**不申请 RECORD_AUDIO** | 在 PICO OS 6 上验证同一套兼容层（尤其 16KB ELF 对齐、SDK36 变体、后台保活）；其网关鉴权与"网关拥有 Agent 进程、WebView 重载不中断回合"的架构可直接用于我们的头显端 |
| `nokryong/mobile-codex` [26] | GPL-3.0-only，93★，v0.4.7 | ARM64 Android 10+ APK 内打包补丁版 `@mmmbuto/codex-cli-termux` 与 Codex app-server JSON-RPC；无需 Termux/PC；Agent 进程与文件/命令工具在设备上，模型推理走云端账号；+Invite agents 可同会话邀请 Claude/Gemini（可选 152MB Arch ARM rootfs）；MCP 配置/OAuth；**Codex Live 语音**（25 音色、波形按钮、前台服务+Android 12 通话通知、锁屏运行、结束语音不取消任务）；系统听写；APK 校验签名后自更新；GitHub Releases 分发 | "语音通话式 Agent 交互 + 前台服务保活"是 PICO 语音编程的现成 UX 与权限模式；GPL 注意隔离 |
| `scarif-labs/horus` [27] | MIT，165★，2026-12-01 推送 | 在真实 Alpine Linux 工作区跑 Claude Code/Codex/OpenCode，免 root、免 Termux | 轻量 Linux 工作区方案比 cccodroid 的二进制魔改更干净，适合做 PICO 端"离线 Agent 沙箱"评估 |
| `SantoshKurmi/antigem` [28] | 539★，2026-12-03 推送 | 包裹 antigravity CLI/opencode/codex/claude CLI 的移动 IDE | 多 CLI 统一 UI 的产品形态参考 |
| `Eslamasabry/opencode-mobile-next` | 201★，2026-12-03 推送 | Android 上跑 Claude Code/OpenCode，无需电脑 | 同上 |

必须强调：这些都是手机/平板项目，**没有任何一个声明在 XR 头显或 PICO 上验证过**；PICO OS 6 基于 Android 16 但使用 PICO 自有空间运行时与权限/后台策略，侧载 APK 的执行目录、seccomp、16KB 页对齐、电池/厂商冻结、麦克风与前台服务行为均需真机实测（见待验证）。因此本报告把"头显内原生跑 Agent"列为观察/实验项，把"头显做客户端、Mac 做 Agent 主机"列为主路线。

### 3. 语音编程与语音 Agent 控制层

#### 3.1 为什么语音对 Agent 编程特别有效（证据与边界）

Nima Sadri 的文章《Voice Can Make Coding Agents Better (In Some Cases!)》（个人博客，页面未标注日期；HN 讨论 2026-03-03）记录他在基于 OpenAI Codex CLI 的开源 Agent `ata`（`Agents2AgentsAI/ata`，`npm i -g @a2a-ai/ata`）中加入语音输入/输出后，模型与工具不变而结果改善[21]。其解释与引用研究：

- 打字同时占用规划、运动控制、错字监控与编辑，竞争工作记忆；说话的运动控制近乎自动化，留出更多工作记忆给推理（引用 Kellogg 工作记忆研究，PubMed 11430147）。
- 一项 2025 年学习日志研究发现口述日志长度约为书面的 4 倍且含更多推理而非填充词（DOI 10.1016/j.learninstruc.2025.102250）。
- 实例：简短打字提示 "fix the reconnect logic in ws_client" 只让 Agent 看重连函数；口述版本讲清了"上周 token 刷新改动后，重连在新 token 返回前触发，失败只在过期后可见"的时序假设，Agent 独立定位到竞态。
- 边界：需要安静反思的洞察类问题，强制言语化可能损害表现（引用 1993 年 insight problem 研究），他在这些时刻改用打字；语音输出最初让他走神，改为逐词高亮（卡拉 OK 式，引用 2015 SLATE 研究称语义记忆提升约 11 个百分点）后可跟随；按住 Space 可打断 TTS 并开始说话[21]。

对 XR 的特殊意义：头显内物理打字成本高（即使有虚拟键盘/外接键盘），眼手交互适合选择与审批，**语音是 XR 里向 Agent 传递长上下文的最高带宽通道**；但产品应保留"打字/外接键盘"与"语音"双模式，并把语音转写做成可编辑、可撤回的草稿（DashVox/Dictare 都有 instant review 或提交手势）。

#### 3.2 工具谱系与可复用模式

| 工具 | 形态/许可证 | 语音架构与 Agent 接入 | 对 PICO 客户端的启发 |
|---|---|---|---|
| Dictare [13][14] | macOS/Linux 后台服务 + CLI，MIT，18★/1348 commits；dictare.io、openvip.dev | 本地 STT：Whisper(MLX/CTranslate2) 或 Parakeet(ONNX)，模型预载零冷启动；识别结果经**开放协议 OpenVIP over HTTP/SSE** 投递，Agent 经 SSE 监听，**无需窗口焦点**；默认热键右 ⌘/Scroll Lock，单击监听、双击提交；语音命令 "ok submit/mute/listen/agent coding/agent review"（英德西意法）；TTS 支持 espeak/`say`/piper/kokoro；`~/.config/dictare/config.toml` 定义 codex/claude/gemini/aider/pi  profile（Claude 用 `claude --max-turns 10000`、`-c` 续会话）；HN 47397427（2026-03-16） | "免焦点 SSE 投递"正是头显语音→Mac 上后台 Agent 需要的协议；我们可在 `spacepro agent bridge` 内实现 OpenVIP 兼容端点，或让 HoloVoice 输出直接走同一事件总线 |
| AgentWire [15][16] | Python 包 `agentwire-dev`，Apache-2.0，23★/1160 commits；自托管门户 127.0.0.1:8765 | 浏览器内可拖拽会话窗 + F3 网格/Tab/Cmd+K；tmux + Claude Code hooks；worktree、leader/worker、调度器、council 多人格；语音默认浏览器 Chrome STT + Kokoro-82M CPU TTS（约 200MB，32 音色 8 语言），可换 Moonshine ONNX/Chatterbox/Zonos shim（HTTP 契约 + `/capabilities`，能力注入 Agent 的 `say` 工具）；手机/LAN 访问需 TLS+bearer+QR 配对；SSH 管理远端 GPU 机；安全警告：默认 bypass 姿态、不要把门户暴露公网，建议 Cloudflare Tunnel+Zero Trust；HN 46974968 | 浏览器驾驶舱 + 语音 shim 契约可直接作为 WebSpatial 面板的后端参考；其"语音能力注入 Agent 工具定义"的做法与 Persona 的 MCP 工具注入同构 |
| DashVox [17][18] | iOS App（ID 6762529006，免费，v1.15.1，2026-05-16 首发，评分 4/3）；Android 即将公测；自托管 Java21/Spring Boot/H2 后端免费 | "voice-first IDE for AI coding agents"：经 SSH 连用户真机上的 Claude Code/Codex（或 Cloud Ultimate 托管 VM）；手机语音→后端→SSH 会话，回复 TTS 摘要；**CarPlay**（主按钮录音/发送/取消，免 CarPlay 的驾驶模式也可用）、**Apple Watch** 语音回复（镜像通知）、**Wear OS**；会话活在后端而非 App，后台不掉线（对比普通 iOS SSH App 后台约 30 秒断连）；幂等消息 + 指数退避 + 自动 resume；HN 48356768（2026-06-01，7 分） | Persona 已有 Watch/Siri/CarPlay 叙事（见其 README 与 `docs/apple/`），DashVox 证明"语音遥控 + 通知镜像 + 会话在服务端"是跨设备标配；PICO 客户端应把"头显语音"定位为同一后端的又一个语音终端，而非独立系统 |
| Luke → Vespin [19][20] | tryluke.dev 308 跳转 vespin.dev；Stage Inc.；`ReviewStage/vespin` Apache-2.0；Mac dmg(macOS14+) + Web | 原 Luke 主打 "Voice planning for coding agents"（HN 49994442，2026-10-07）；现 Vespin 是"团队与 Agent 的统一工作区"：任务/子任务/状态、**Inbox 作为注意力队列**（Agent 只在需要人时发帖：批准迁移、选阈值、给 webhook secret）、Agent 间 handoff 与 @mention、Slack/终端/自动化（定时、GitHub/Sentry 事件、webhook）启动、Voice mode "Call an agent and talk a task through out loud"、Goal mode、Computer use、**MCP and CLI**、用 Codex/Claude 套餐或自带 key、自有 Mac/Linux 或云主机 | "Inbox=注意力队列"与 Persona Inbox/Buffin 任务审批同构；空间客户端应把"需要你"做成头显里的强提示层（Desklings 橙灯/挥手、Persona Vision 的 Needs You ornament 都是同一设计） |
| Multiplex 听写 [4] | 见 1.2 | 终端内听写 + RNNoise 降噪 + IME | 头显麦克风在开放空间的降噪是刚需，HoloVoice 已有离线模型栈可复用 |
| mobile-codex Live voice [26] | 见 2.4 | Codex Live 语音通话式交互、25 音色、前台服务 | PICO 上可做"与 Agent 语音通话"的沉浸模式（HoloVoice 可承担 STT/TTS） |
| Wispr Flow | 语音听写工具，HN 帖 41696153（2024-09-30，10 分）[42] | 通用语音 dictation 体验 | 本仓 `TOP_COMMUNITY_IDEAS` 已把 Wispr Flow 范式列为空间语音输入参照 |

归纳出的 XR 语音编程交互范式（供设计评审）：

1. **按住说话 / 单击切换**，转写在空间输入框内实时出现、可编辑；双击或说 "submit/send" 提交（Dictare 手势）。
2. **语音命令与自然语言混合**："让三号会话跑测试""批准第一个权限""把这个 diff 发给 Persona"——命令路由到具体空间面板/会话。
3. **Agent 回复语音化但默认摘要**，关键 diff/错误仍以空间文本呈现；TTS 可逐词高亮（借鉴 ata）。
4. **打断即接管**：说话打断 TTS/Agent 回合（对应 Claude Code 的 Esc/中断）。
5. **审批语音化**：权限请求出现时，"批准/拒绝/总是允许"语音 + 凝视按钮双通路；高风险操作仍要求眼动+手动确认（安全红线）。
6. **隐私分层**：本地 STT（HoloVoice/sherpa-onnx/Parakeet）优先；云端 STT 需显式开关并提示（mobile-codex 的系统听写会联系外部服务并明确告知）。

### 4. Agent 状态可视化：hooks/transcript/tmux 共识与四种视图形态

#### 4.1 Claude Code Hooks 官方机制（我们桥接层的契约基础）

官方文档（2026-12-04 抓取）确认 hooks 是"在生命周期点自动触发的 shell 命令、HTTP 端点、MCP 工具调用、LLM prompt 或子代理"，同一事件在终端、IDE 扩展、Desktop App 与云会话中都会触发【官方】[24]。与 XR 仪表盘最相关的事件：

- 会话：`SessionStart`（source: startup/resume/clear/compact/fork）、`SessionEnd`。
- 提示与回合：`UserPromptSubmit`（stdout 可作为上下文注入）、`Stop`（exit 2 或 `decision:block` 可让 Agent 继续干活）、`StopFailure`（matcher 含 rate_limit/auth_failed/billing_error 等）。
- 工具循环：`PreToolUse`（可 allow/deny/ask/rewrite）、`PermissionRequest`（可用 `hookSpecificOutput.decision.behavior` 直接代答）、`PermissionDenied`（可 `retry:true`）、`PostToolUse`/`PostToolUseFailure`、`PostToolBatch`。
- 子代理/任务：`SubagentStart`/`SubagentStop`（带 `agent_id`/`agent_type`）、`TaskCreated`/`TaskCompleted`、`TeammateIdle`。
- 通知与流式：`Notification`（matcher: `permission_prompt`/`idle_prompt`/`auth_success`/`agent_completed` 等）、`MessageDisplay`（助手消息流式时触发，超时 10s，仅展示）。
- 其他：`CwdChanged`、`FileChanged`、`WorktreeCreate/Remove`、`PreCompact/PostCompact`、`Elicitation/ElicitationResult`（MCP 请求用户输入）等。

配置与载荷要点：`~/.claude/settings.json`（用户级）/`.claude/settings.json`（项目级可提交）/`settings.local.json`/托管策略/插件 `hooks/hooks.json` 多层合并；事件→matcher→handler 三级；handler 类型有 `command`/`http`（POST JSON 到 URL，headers 支持环境变量插值）/`mcp_tool`/`prompt`/`agent`；命令 hook 经 stdin 收到 JSON，通用字段包括 `session_id`、`prompt_id`、`transcript_path`、`cwd`、`permission_mode`、`hook_event_name`、`tool_name`、`tool_input`、`tool_use_id`，子代理事件带 `agent_id/agent_type`[24]。

对 XR 桥接最有用的三个机制：① **HTTP hook** 可把事件直接 POST 到本机 `spacepro agent bridge`（或 Persona/Buffin 守护进程），无需轮询；② `Notification` + `PermissionRequest` 是头显"需要你"提示与远程审批的官方挂点；③ hook JSON 的 `transcript_path` 让桥接层能增量读 JSONL 获得完整消息/diff/成本，而不只靠终端截屏。文档还给出桌面通知 hook 示例（返回 OSC 777 `terminalSequence`），并说明 tmux 需 `set -g allow-passthrough on`——这对我们在 Mac 侧把通知桥接到头显而非终端转义很重要[24]。

#### 4.2 四种已被验证的视图形态

1. **只读会话看板（Vibeview）**：`driangle/vibeview`（MIT，Go CLI + Web，默认 :4880，377 commits）监听 `~/.claude` 目录实时发现 JSONL 会话，SSE 实时更新；提供消息/工具调用/ diff/思考块/token 与成本、触碰文件、工具/技能/子代理/错误侧栏、按项目分组与全文搜索、贡献图与小时分布、`vibeview web/inspect/search/stats/show/export` 命令、导出离线自包含 HTML、`--lan` + token + TLS 的可信局域网访问、Claude Code 插件 `/vibeview`[22]。**它证明"读 transcript 做看板"不需要 hook、不侵入会话**——适合作为我们 `spacepro agent sessions` 数据模型的参照（Go 技术栈甚至可直接借鉴其 SDK 思路）。
2. **游戏化/大屏状态墙（claude-code-race）**：`sembsa/claude-code-race`（MIT，13★）用 `UserPromptSubmit +10`、`PreToolUse +1`、`Stop` 关思考态、`SessionStart` 上线的 hook 评分，Node Express+ws 服务端 + 原生 JS 大屏，每个开发者一条车道、思考时小车加速+黄色笑脸、日/周榜、30 分钟不活跃消失；专为办公室全屏 TV 开机自启设计[23]。它的价值是证明**同一事件流可以驱动任意空间化/游戏化视图**——我们的"Agent 状态拓扑/星球墙"是同一模式的 XR 版本，也可做比赛演示与团队客厅屏。
3. **空间角色剧场（Desklings）**：见 1.4，状态→动画/颜色/声音的映射与可交互终端[8]。
4. **浏览器舰队驾驶舱（AgentWire）**：见 3.2，多会话可拖拽窗口 + 命令面板 + 调度 + 语音[15]。

此外，Persona 自身的会话发现深度已超过上述多数项目：其公开集成文档记录了每 30 秒扫描运行中 Claude 进程环境变量（含 `CLAUDE_CONFIG_DIR`）、记录 `ANTHROPIC_BASE_URL/ANTHROPIC_MODEL` 并通过 `sessions/<pid>.json` 映射会话、按 launcher 函数/别名推断手动启动会话的启动器与模型、通过 herdr `pane read --source visible` 读屏、对首条消息做 transcript 增量字节偏移确认以防重复粘贴等[34]；Persona visionOS 客户端则把"Needs You"做成主窗口底部 ornament（汇总 Agents 与 Inbox 角标，一键跳到等待最久的会话），并因 **visionOS 不给 App 相机权限**而采用粘贴配对链接而非扫码[35]。Buffin PICO 客户端的现状（私有仓库 `buffin-ai/buffin` 的 PICO 文档与代码，2026-12-04 经本机检出分支与认证 GitHub API 逐项核验；PICO 文档位于 `feat/pico-space-pro-spatial-client` 分支，`main` 暂无）：APK 内 WebView 加载打包前端，经 loopback 进程级 token 与 `BuffinPicoChannel` WebMessage 桥（Kotlin `addWebMessageListener` 仅向 `https://appassets.androidplatform.net` 注册，只接受主 frame `/assets/spatial-web/index.html` 握手），原生宿主用头显 enrolled 设备凭据（Android Keystore 加密落盘）建立 SPKI 证书固定 TLS 1.3 加密隧道；`buffin pair` 链接一次性、数分钟过期，Mac 仅本地监听时可注册 Buffin relay；头显端已有任务/会话列表、3D 项目地图（按任务分组项目/任务/会话）、diff 阅读、独立终端窗与 "Take over terminal"（同一 shell 同时只一个接管者）、语音听写（需麦克风权限与头显上的语音识别服务）[36][37]。

**差距分析（机会点）**：Buffin/Persona 的 PICO/vision 客户端已经有"会话列表 + 对话 + 审批 + diff + 终端"，但都还是**平面工作台范式**；缺少 JarVS/Multiplex/Desklings 证明的三件空间化能力：① 多会话**同屏空间状态墙**（一会话一持久空间节点，状态/颜色/动画/声音的环境感知）；② **零输入自动发现**局域网内/本机所有 Agent 会话（含用户在终端手动启动、未经过客户端的会话）；③ 面向眼手+语音的**审批与快速干预**（凝视定位 + 语音批准 + 浮动终端）。这正是本报告点子的来源。

### 5. PICO 平台侧的官方 Agent 生态与渠道

- **官方工具链已把 Agent 作为空间开发的一等公民**：本仓 `pico-official-dev.md` 基于官方文档与 npm/GitHub 实时核验记录：PICO Spatial SDK（Kotlin/Compose，BOM 6.3.4）、`@picoxr/pico-cli@1.0.0`（npm 描述 "AI toolchain and multi-agent orchestration framework for spatial computing"，含 `interact query/act/batch/route` 语义化真机 UI 操作、`scene-inspector`、`workflow`、`spatial-quality-review` 等）、PICO Emulator 完整 OS 6 镜像；`PICO-Intelligent-Plugins` 内含 `pico-general-agentic-tools`（`pico-dev-knowledge`、`pico-spatial-editor`、`unity-mcp` 等 MCP/知识服务与 18 个通用 Skill）、`pico-spatial-agentic-tools`（18 个 Spatial Skill）、`pico-unity-agentic-tools`（17 个 Unity Skill），可经 `pico-cli setup --agent-tool claude-code ...` 为 Claude Code 注册；官方支持 13 种 CLI Agent 宿主[29]。我在本次调研中用 GitHub API 独立核验了 `Pico-Developer/PICO-Intelligent-Plugins`（Apache-2.0，2026-12-02 推送，描述 "AI development tools"）与 `Pico-Developer/Unity-MCP-Extensions`（2026-11-04 推送，"PICO XR feature construction APIs for Unity MCP agents. Idempotent, non-destructive."）的存在与元数据[30][31]。
- **Vibe Lab 与 Agent 生态叙事**：The Ghost Howls 2026-12-02 报道（【媒体】）称 PICO 内置 "an agent ecosystem that can integrate with Claude, Codex, Copilot, and similar software"，目标是让不擅长编程的人也能做 Space Pro 应用，vibe-coded 应用发布到专门的 **Vibe Lab**（图片说明称 "the first XR store for vibecoded apps"），与官方 PICO Store 分离；作者推测未来可能有 Vibe Lab→PICO Store 的晋升通道但未找到官方说明[32]。本仓 `bili-space-pro.md` 的 B 站一手案例（XR老关《平面事务局》，B 站 API 时间戳 2026-12-04 00:39 CST（UTC 2026-12-03 16:39；同仓表格按 UTC 记为 12-03），Vibe Lab 上线，全程 Agent vibe coding + 生成式 3D/素材，Vision Pro 版同步开发）与 Vibe Lab 内大量免费 MR 小游戏的实拍，说明该渠道已有真实供给与流量[33]。
- **硬件/系统相关事实**（细节与价格以本仓 `pico-official-dev.md`、`bili-space-pro.md` 及官方规格页为准）：Space Pro 中国 2026-12-02 发售，PICO OS 6 的 PICO Spatial Engine 支持 2D/3D 应用同环境共存与持久 3D Widget；官方 Connect Dock 提供 DP/HDMI/全功能 USB-C（本仓内核文档已验证 USB Video Class/MIDI/HID）；头显与计算单元间为定制光纤 + DP 连接器；16GB LPDDR5X、Android 16 基线[32][43]。对 Agent 客户端而言，"计算单元+眼镜分体 + 拓展坞"意味着未来可把 Agent 主机角色部分放到计算单元/坞接设备，但近期主路线仍是 Mac/PC 主机 + 无线/USB 隧道。
- **空白判断**：截至 2026-12-04，公开渠道未发现 PICO 平台上的 JarVS/Multiplex/Desklings 类"Agent 驾驶舱/空间终端"应用；Immersed 未适配 Space Pro；官方 Agent 工具链面向"开发者用 Agent 做 PICO 应用"，而我们要做的是"在 PICO 里使用/监看任意本机编程 Agent"的**终端用户产品**——两者互补，且我们的产品本身就可以用官方 `pico-cli` + Skills 来开发和做自动化 Review。

### 6. 安全、配对与网络架构的行业共识

综合 JarVS[2]、Multiplex[4]、Desklings[8]、AgentWire[15]、DashVox[17]、Buffin[36][37] 的公开设计，可提炼出 XR Agent 客户端的安全基线：

- **瘦客户端 + 主机执行**：代码、凭据、Agent 进程留在开发机；头显只做渲染/输入/审批，避免在头显上存放密钥与代码。
- **发现与配对分离**：局域网 mDNS/Bonjour 自动发现（JarVS 自动发现、Desklings `_desklings._tcp`、Multiplex LAN+PIN、glas.sh Tailscale 发现）；首次配对用一次性码/链接/PSK（Multiplex `mpx bind`、Desklings `make pair` 32 字节 PSK、Buffin `buffin pair` 一次性链接、Persona 粘贴 Hub 链接）；配对后证书/PSK 固定，后续自动重连。
- **链路加密**：JarVS 全链路 TLS（含局域网）；Desklings TLS-PSK + ChaCha20-Poly1305 WebSocket；Buffin 证书固定加密隧道 + Android Keystore 保管设备凭据 + loopback 进程级 token；AgentWire 非 loopback 强制 TLS+bearer+QR。
- **最小权限与审批边界**：hook intake 只绑 loopback；"发送按键=代码执行"被明确视为安全边界[8]；AgentWire 默认 bypass 姿态被作者警告并提供 prompted/auto 审批与破坏性命令筛选 hook；DashVox 云模式在服务端存 SSH 密钥且加密仍标注 "planned"——我们应坚持本地/自托管优先，不做云端代持密钥。
- **远程访问不暴露端口**：推荐 Tailscale（Desklings/glas.sh/Multiplex 均支持或提及）、中继（Buffin relay）或 Cloudflare Tunnel+Zero Trust（AgentWire 建议）；本仓已有 `tailcat` 回环与四层无线隧道 playbook（`docs/WIRELESS_AND_NETWORKING.md`、`AGENT_ONBOARDING_PLAYBOOK.md`）。
- **隐私与零泄漏**：公开报告/商店素材不得含主机名、IP、会话内容；本仓 `scripts/zero-leak-audit.sh` 与既有 Zero-Leak 政策继续适用。

## 来源表

> 访问日期均为 2026-12-04（除特别标注）。API 类来源给出可复现的查询端点。

| # | 标题 | URL | 日期 | 要点 |
|---|---|---|---|---|
| 1 | JarVS — Parallel AI Coding Agents on Apple Vision Pro（用例页） | https://jarvs.space/use-cases/ai | 页面 ©2026，检索 2026-12-04 | 主机+Vision Pro 瘦客户端；VSCode Server；worktree 多窗；Claude Code/Codex/OpenCode/Aider/Copilot；Agent 数量不限；Siri+手势；TLS；离线可用 |
| 2 | JarVS 官网首页 | https://jarvs.space/ | 检索 2026-12-04 | 主机免费（macOS14+/Linux）、头显一次性买断无订阅无账号；自动发现无 IP/配置；本地配对后远程；单位数毫秒（厂商说法）；八特性列表 |
| 3 | iTunes Lookup API — JarVS (id 6759111444) | https://itunes.apple.com/lookup?id=6759111444&country=us （及 `&country=cn`） | API 实时返回 | 卖家 Julien Fouilhe；美区 $8.99、中国区 ¥58；v1.5；首发 2026-03-09；最低 visionOS 26.2 |
| 4 | multiplex-term/Multiplex（GitHub README） | https://github.com/multiplex-term/Multiplex | 最新推送 2026-12-01（API 复核；调研当时记录 2026-11-19 仍活跃）；抓取 2026-12-04 | Apache-2.0；Swift/SwiftTerm/Citadel；visionOS/iPadOS/iOS；tmux/herdr 舰队瓦片墙；识别 6 种 Agent CLI 与权限/提问状态；mpx bind（QR/LAN PIN/剪贴板）；RNNoise 听写；Mosh；Pro 功能 |
| 5 | iTunes Lookup — Multiplex: SSH tmux terminal (id 6790074057) | https://itunes.apple.com/lookup?id=6790074057&country=us | API 实时返回 | 卖家 Jhen Jie Hong；免费；v1.5.2；首发 2026-07-24；最低 iOS 17；评分 5（1 人） |
| 6 | Show HN: Multiplex – Open-source SSH/tmux/herdr terminal for Vision Pro and iPad | https://news.ycombinator.com/item?id=49284717 | 2026-08-13 | 社区首发帖（1 分，早期） |
| 7 | msitarzewski/glas.sh（GitHub README） | https://github.com/msitarzewski/glas.sh | 最后推送 2026-09-05（API 2026-12-04 复核；2026-12-03 为仓库 updated_at）；52 commits 经 GraphQL 复核 | MIT；预发布未上 App Store；Swift 6 多平台；多玻璃 SSH 窗；Tailscale 发现；端口转发/jump/SFTP/Asciicast；Secure Enclave；端侧 Foundation Models 命令助手 |
| 8 | mthomas100/desklings（GitHub README） | https://github.com/mthomas100/desklings | 2026 年项目（抓取时 2 commits） | MIT 代码/CC0 资产；Claude Code 14 事件 hooks→loopback:47811→deskd→TLS-PSK WS:47812→Vision Pro 机器人剧场；tmux capture-pane 8Hz/send-keys；Bonjour+Tailscale；模拟器验证、真机未验；TN3179 坑 |
| 9 | Typia Blog — VR Coding for the AI Coding Era: Monitoring 5 AI Agents at Once（Jeongho Nam） | https://typia.io/blog/vr-coding-in-ai-coding-era/ | 页面署名 5/4/2026（2026-05-04），2026-12-04 全文复核 | Quest 3 $300；Immersed 五屏/Overay 六屏；4–5 个 Codex/Claude 并行；分屏终端+diff；周边视觉监控与人工审 diff；3–4 小时；1–2 分钟佩戴成本 |
| 10 | Immersed 官网（设备矩阵/下载/屏数） | https://immersed.com/ | 检索 2026-12-04 | 支持 Pico 4/Pico 3  tile/Quest 2/Pro/3/Vision Pro/Visor；主机 macOS11+/Win10/Linux；最多 5 虚拟屏；未列 Space Pro；无 Agent 功能 |
| 11 | SpatialAppHub — Immersed on Apple Vision Pro Review | https://spatialapphub.com/reviews/vision-pro-immersed/ | 2026-01-28 | 评分 3.8/5；免费 1 屏、$9.99/月起最多 5 屏；QR 配对 companion agent；掉线/防火墙/网络依赖；手势不能操作虚拟窗、靠物理键鼠透传；主机须常亮 |
| 12 | neyham/moshvr（GitHub 仓库元数据） | https://github.com/neyham/moshvr | 2026-11-20 推送（API） | GPL-3.0；"A native mosh and SSH terminal for Meta Quest, with a spatial workspace and optional cloud speech input." |
| 13 | dragfly/dictare（GitHub README） | https://github.com/dragfly/dictare | 抓取 2026-12-04（18★/1348 commits） | MIT；100% 本地 Whisper MLX/CT2/Parakeet ONNX；OpenVIP HTTP/SSE 免焦点投递；launchd/systemd；Claude/Codex/Gemini/Aider/pi profiles；热键与多语语音命令；TTS |
| 14 | Show HN: Dictare – Open-source voice layer for AI coding agents (100% local) | https://news.ycombinator.com/item?id=47397427 | 2026-03-16 | 社区首发 |
| 15 | dotdevdotdev/agentwire-dev（GitHub README） | https://github.com/dotdevdotdev/agentwire-dev | 抓取 2026-12-04（Apache-2.0，23★） | 自托管 Claude Code 舰队驾驶舱；浏览器拖拽窗/F3/Cmd+K；tmux+hooks；worktree/调度/council；语音 Chrome STT+Kokoro；语音 shim 契约；LAN TLS+token+QR；SSH 远端；安全警告 |
| 16 | Show HN: AgentWire – Talk to your AI coding agents by voice, across machines | https://news.ycombinator.com/item?id=46974968 | 2026-02-11 | 社区首发 |
| 17 | DashVox 官网 | https://dashvox.ai | 检索 2026-12-04（©2026） | voice-first IDE for Claude Code/Codex over SSH/云 VM；iOS/CarPlay/Watch/Wear OS；自托管 Java 后端免费；会话在服务端；幂等/重连；Android 即将 |
| 18 | iTunes Lookup — DashVox (id 6762529006) | https://itunes.apple.com/lookup?id=6762529006&country=us | API 实时返回 | 免费；v1.15.1；首发 2026-05-16；卖家 JACK ZANTE HAYS；评分 4（3） |
| 19 | Luke 官网（308 跳转 Vespin） | https://tryluke.dev/ → https://vespin.dev/ | 检索 2026-12-04 | Luke 定位 voice planning；现 Vespin（Stage Inc.，ReviewStage/vespin Apache-2.0）：任务/Inbox 注意力队列、Agent handoff、Slack/自动化、Voice mode、MCP/CLI、自有主机或云、Mac+Web |
| 20 | Show HN: Luke – Voice planning for coding agents | https://news.ycombinator.com/item?id=49994442 | 2026-10-07 | 社区首发（5 分） |
| 21 | Nima Sadri — Voice Can Make Coding Agents Better (In Some Cases!) | https://nima.sadri.ai/random/voice-input-agents.html （原 github.io 301） | 页面无日期；HN 讨论 2026-03-03 | 语音提升 Agent 提示上下文的个人实测；ata（Codex CLI 系）；工作记忆/口述日志研究引用；洞察问题反例；逐词高亮 |
| 22 | driangle/vibeview（GitHub README） | https://github.com/driangle/vibeview | 抓取 2026-12-04（MIT，4★/377 commits） | Go CLI+Web :4880；监听 ~/.claude JSONL；SSE 实时；成本/工具/diff/统计；全文搜索；HTML 导出；LAN token/TLS；Claude 插件 |
| 23 | sembsa/claude-code-race（GitHub README） | https://github.com/sembsa/claude-code-race | README 样例日期 2026-05-28；HN 同日 3 分 | MIT；hooks 评分（PromptSubmit+10/PreToolUse+1/Stop）→ Express+ws → 办公室大屏赛车榜；JSON 存储；安装器改 settings.json |
| 24 | Anthropic Claude Code 官方文档 — Hooks | https://code.claude.com/docs/en/hooks （旧 docs.claude.com 301） | 官方文档，抓取 2026-12-04 | 全部 hook 事件、settings 配置层级、stdin JSON 字段、退出码/JSON 决策、HTTP hook、async、terminalSequence 通知与 tmux passthrough |
| 25 | greyoak111/cccodroid（GitHub README） | https://github.com/greyoak111/cccodroid | 2026-12-02 推送（API 2026-12-04 复核）；Apache-2.0，112★；AndroidManifest 无 RECORD_AUDIO | Android 免 root/proot 跑官方 Claude Code；签名清单校验；路径重定位/glibc loader/seccomp 预加载；双 SDK APK；Node 网关 SSE 鉴权；xterm 终端+250 包；MCP/插件；无 RECORD_AUDIO |
| 26 | nokryong/mobile-codex（GitHub README） | https://github.com/nokryong/mobile-codex | 抓取 2026-12-04；GPL-3.0，93★，v0.4.7 | APK 内 Codex app-server；本地执行+远端推理；邀请 Claude/Gemini；Arch rootfs；MCP/OAuth；Live 语音 25 音色+前台服务；GitHub Releases |
| 27 | scarif-labs/horus（GitHub 元数据+README） | https://github.com/scarif-labs/horus | 2026-12-01 推送；MIT，165★ | Android 真实 Alpine 工作区跑 Claude Code/Codex/OpenCode，免 root/Termux |
| 28 | SantoshKurmi/antigem（GitHub 元数据） | https://github.com/SantoshKurmi/antigem | 2026-12-03 推送；539★ | 包裹 antigravity/opencode/codex/claude CLI 的 Android 移动 IDE |
| 29 | 本仓报告 pico-official-dev.md（已核验官方工具链） | 仓库内 `docs/research/claude-sweep/pico-official-dev.md`；官方入口 https://developer.picoxr.com/document/pico-cli/quickstart-common/ 与 https://developer.picoxr.com/document/spatial-sdk/release-notes/ | 2026-12-04 整理 | pico-cli 1.0.0 多 Agent 编排框架；PICO-Intelligent-Plugins 市场；13 种 Agent 宿主；llms.txt 语料；Space Program 与 Vibe Lab 通道 |
| 30 | Pico-Developer/PICO-Intelligent-Plugins | https://github.com/Pico-Developer/PICO-Intelligent-Plugins | 2026-12-02 推送（API）；Apache-2.0 | 官方 AI 开发工具插件容器（MCP/Skill 市场） |
| 31 | Pico-Developer/Unity-MCP-Extensions | https://github.com/Pico-Developer/Unity-MCP-Extensions | 2026-11-04 推送（API） | 面向 Unity MCP agent 的 PICO XR 特性构造 API，幂等非破坏 |
| 32 | The Ghost Howls — Pico unveils the Space Pro: a great headset for a $2000+ price（Skarredghost） | https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/ | 2026-12-02 | 中国发售/价格；PICO OS 6 多窗与 3D Widget；Agent 生态对接 Claude/Codex/Copilot；Vibe Lab="first XR store for vibecoded apps"；Doubao；Connect Dock/光纤 DP；硬件规格 |
| 33 | 本仓报告 bili-space-pro.md（B 站调研） | 仓库内 `docs/research/claude-sweep/bili-space-pro.md`；案例视频 https://www.bilibili.com/video/BV1Tik1zeEy6 | B 站 API pubdate 2026-12-04 00:39 CST（UTC 12-03 16:39）；UP XR老关 | XR老关两个月 vibe coding 首款 MR 游戏《平面事务局》上线 Vibe Lab；Vibe Lab 大量免费 MR 作品 |
| 34 | nwverse/persona — Driving Claude Code in herdr（公开文档） | https://github.com/nwverse/persona/blob/main/docs/integrations/claude-integration.md （仓库 https://github.com/nwverse/persona ，504★） | 文档测试基线 Claude Code 2.1.310/2.1.308、herdr 0.8.0；检索 2026-12-04 | 会话启动/就绪判定/弹窗处理；进程 env 扫描与 sessions/<pid>.json 映射；launcher 推断；transcript 增量确认；权限模式与模型变量 |
| 35 | nwverse/persona — visionOS App 文档 | https://github.com/nwverse/persona/blob/main/docs/apple/vision.md | 检索 2026-12-04 | PersonaVision 共享 iOS 逻辑；Needs You ornament；Vision Pro 无相机→粘贴配对链接；多窗 chat；Widget/通知扩展；visionOS 26/27 构建 |
| 36 | buffin-ai/buffin — PICO Space Pro 用户指南 | https://github.com/buffin-ai/buffin/blob/feat/pico-space-pro-spatial-client/docs/user/pico-space-pro.md （私有仓库 https://github.com/buffin-ai/buffin ，13★；2026-12-04 认证 API 实测 `main` 路径 404；内容经本机 buffin-pico-integrate-20261203 检出核验） | 文档截图为协议 7 构建（分支最新为协议 32）；2026-12-04 核验 | Buffin Spatial APK；`buffin pair` 一次性链接/relay；头显启动 Agent、续会话、审批、diff、3D 项目地图、终端接管；语音听写需 RECORD_AUDIO 权限与头显 STT 服务；`buffin pair` 链接一次性、数分钟过期，daemon 仅 loopback 时自动注册 relay.buffin.ai |
| 37 | buffin-ai/buffin — Spatial client 内部文档 | https://github.com/buffin-ai/buffin/blob/feat/pico-space-pro-spatial-client/docs/internals/spatial-client.md （私有仓库，分支同 [36]；`BuffinPicoChannel` 细节另经本机 buffin-pico-v32-20261203 检出与 BuffinSpatialWebView.kt 源码核验） | 2026-12-04 核验 | WebView 打包前端（WebViewAssetLoader 域 appassets.androidplatform.net）+ loopback token + BuffinPicoChannel WebMessage 桥（仅主 frame 握手）；Android Keystore 凭据 + SPKI 证书固定 TLS 1.3 隧道；panels 注册 inline/detached scene（BuffinMainCockpit/BuffinDiffWindow/BuffinTopologyVolume）；16KB 对齐构建要求 |
| 37a | illixion/Longwave | https://github.com/illixion/Longwave | 2026-11-19 推送（API）；MIT，11★ | Vision Pro 原生 Mac 串流/VNC/音频/SSH 终端/RTSP/CloudXR 注视 foveated |
| 38 | Ask/讨论 HN — Coding in Vision Pro | https://news.ycombinator.com/item?id=39403935 | 2024-02-16；361 分/454 评论（Algolia） | 早期 AVP 编程体验大讨论；原始博客 willem.com 链接 2026-12-04 实测 404 |
| 39 | Show HN: Throttle – Local Claude Cockpit for macOS, now with remote control | https://news.ycombinator.com/item?id=48928918 ；产品页 https://lorislab.fr/throttle/ | 2026-07-16 | Mac 本地 Claude 驾驶舱 + 远程控制信号（仅标题级核验，未深读） |
| 40 | teito-dev/claudecode-pushover-integration | https://github.com/teito-dev/claudecode-pushover-integration | 2025-12-21；11★（API） | Claude Code 事件经 Pushover 推送到 iPhone/Android/iPad |
| 41 | 本仓报告 bili-space-pro.md（串流章节） | 仓库内 `docs/research/claude-sweep/bili-space-pro.md` | 2026-12-04 | VD Space Pro 专属档位、PICO Connect 多屏、无线串流实测 |
| 42 | Show HN: Wispr Flow – A new voice dictation experience | https://news.ycombinator.com/item?id=41696153 | 2024-09-30；10 分 | 语音听写范式的社区关注度 |
| 43 | Road to VR — PICO Space Pro launch date/specs/price（经本仓 github-xr-repos.md 引述） | https://roadtovr.com/pico-space-pro-launch-date-specs-price/ | 2026-12-02 | 完整规格/价格表（媒体） |

## 可落地的点子（按价值排序）

### 点子 1（最高价值，M）：`spacepro agent bridge` + 「Agent Deck for PICO」空间多 Agent 驾驶舱

**做法**：

1. 在 `pico-space-pro-kit` 新增 `spacepro agent` 命令组与 MCP 工具域（与现有 `spacepro mcp serve` 同一鉴权/只读-写开关体系）：
   - `spacepro agent discover [--json]`：统一发现本机全部编程 Agent 会话——① 监听/扫描 `~/.claude/projects/**/*.jsonl`（参照 Vibeview [22]）与 Claude 进程环境变量映射（参照 Persona [34]）；② `~/.codex/sessions` 与 Codex app-server；③ tmux/herdr 会话列表 + `capture-pane` 首屏；④ 读取桥接 hook 事件缓存。输出会话 ID、运行时（claude/codex/opencode/…）、cwd/项目、启动方式（客户端启动/手动）、状态（idle/thinking/waiting/done/failed）、最近事件时间、是否在 tmux、可审批项。
   - `spacepro agent bridge serve`：本地守护（loopback HTTP + SSE/WS），接收 Claude Code `http` hook（在 `~/.claude/settings.json` 幂等安装，参照 Desklings `make hooks` 备份策略 [8][24]），聚合事件流；提供 `sessions`、`events`(SSE)、`prompt`（经 transcript/CLI 或 tmux send-keys）、`approve/deny`（优先用 `PermissionRequest` hook 决策或 tmux 按键）、`interrupt`、`capture-pane`、`send-keys` RPC；鉴权用启动时生成的 PSK/token + 可选 TLS；Bonjour 广播 `_spacepro-agent._tcp`（参照 Desklings/JarVS [8][2]），并复用本仓 `tailcat`/无线隧道供跨网。
   - `spacepro agent pair --qr`：生成一次性配对码/链接（QR 内容含 host、端口、PSK、指纹），PICO 端扫码或手动粘贴；支持 Tailscale 地址回退。
2. 头显端先做 **WebSpatial/打包 WebView 版**（复用 Buffin 已验证的 APK + WebMessage 桥模式 [37] 与本仓 WebSpatial 路线），后做 Kotlin/Compose Spatial 原生版：主界面是"Agent 舰队墙"——每个会话一个空间面板/节点，状态色与动画语言直接采用 Desklings 映射表 [8]；`waiting` 会话在 Shared Space 边缘生成凝视可达的橙色审批 ornament + 提示音；点开是浮动终端（xterm.js + SSE 帧或原生终端）与 diff 侧栏。
3. 语音层接 HoloVoice 离线 STT（sherpa-onnx/Parakeet 路线）做 PTT 转写，经 bridge 投递到选中会话（实现 Dictare OpenVIP 式 SSE 语义 [13]）；语音命令路由与"批准/拒绝"词表；高风险写操作仍需眼动+触控二次确认。
4. 打包为独立应用 **Agent Deck for PICO**（包名建议 `dev.agentdeck.spacepro` 或并入 Persona/Buffin Spatial 的新场景），免费核心（发现+状态墙+只读终端）+ Pro（多浮动终端、语音审批、拓扑剧场、跨机），定价对标 JarVS ¥58 买断或 ¥12–18/月（本仓 monetization 报告的价格区间）。

**所需能力**：Go CLI/MCP 开发（本仓已有）、Claude Code hooks/JSONL 协议、tmux/herdr 自动化、WebSocket/SSE 与 mDNS/Bonjour、Android Kotlin + PICO Spatial SDK 或 WebSpatial、xterm.js/终端渲染、离线 STT 集成、真机眼手/语音/权限调试。**effort：M**（桥接层 S–M，头显 UI M–L；可先出 Web 版 2–3 周 MVP）。**target_project**：`pico-space-pro-kit`（新 `internal/agentbridge` + `cmd/spacepro agent`）+ 新 PICO 客户端（或 Persona/Buffin 仓库的 `apps/spatial` 新场景）。

**为什么排第一**：需求被 JarVS/Multiplex/Desklings/typia 四个独立来源从商业、开源、架构、用户实践四个角度验证；PICO 平台供给空白；与现有七款伴侣矩阵和 CLI/MCP 叙事完全同构；可同时服务比赛（Agentic Workflow）、商店（Vibe Lab/PICO Store）、自有产品（Persona/Buffin 差异化）三个目标。

### 点子 2（S）：把 `spacepro agent discover` 做成所有客户端的共享会话事实源

**做法**：先只做只读发现 CLI + JSON 输出与一个 MCP 工具 `agent_list_sessions`/`agent_session_events`，不做头显 UI；让 Persona/Buffin/OpenLark 客户端与 Claude Code 自身都能调用。数据模型对齐 Vibeview 的会话字段（项目、工具、成本、错误）[22] 与 Persona 的进程映射经验 [34]；在本仓 `skills/spacepro/SKILL.md` 中增加"XR Agent 驾驶舱"工作流，让任意 Agent 能查询"头显现在该显示什么"。

**所需能力**：Go、JSONL 解析、进程扫描（macOS/Linux）、tmux 命令。**effort：S**（1 周内出可用版）。**target_project**：`pico-space-pro-kit` CLI/MCP。

### 点子 3（S–M）：PICO 语音编程通道（HoloVoice × Agent Bridge）

**做法**：在 HoloVoice XR 中增加"Agent 语音模式"：PTT → 离线 STT → 可编辑转写气泡 → 选择目标会话 → bridge 投递；TTS 摘要回复（复用 HoloVoice 离线 TTS 栈），支持打断；内置审批词表与多语言（中/英/日，对齐 Persona 三语）。先在 Mac 浏览器/WebSpatial 面板验证协议，再上 APK。参考 Dictare 的免焦点 SSE 与 ata 的打断/高亮 [13][21]。

**所需能力**：sherpa-onnx/Parakeet 移动端部署、音频会话管理、WebSocket、UX 文案与交互评审。**effort：S–M**。**target_project**：`holovoice-xr` + `pico-space-pro-kit` bridge。

### 点子 4（M）：「空间 Agent 拓扑剧场」——Desklings 模式的 PICO 原生实现

**做法**：在 Agent Deck 中提供一个 Full Space/Volume 场景：每个会话是一个空间节点（光球/小机器人/终端塔，资产用 CC0 的 Quaternius/Kenney，与 Desklings 同许可策略 [8]），状态驱动颜色/动画/音效；子 Agent 用环绕小节点表示（SubagentStart/Stop 事件 [24]）；`waiting` 节点主动转向用户并发声，凝视+pinch 或语音进入审批；与 Buffin 的 `BuffinTopologyVolume`（本仓文档已提及）和 Persona 的 Fleet 视觉合并为统一拓扑。可做"演示模式"（假会话数据，参照 Desklings `DESKLINGS_DEMO=1`）用于比赛视频与商店截图。

**所需能力**：PICO Spatial SDK Compose/Reality 式 3D、动画状态机、空间音频、眼动交互、CC0 资产管线。**effort：M–L**。**target_project**：Agent Deck PICO / Persona Spatial / Buffin Spatial。

### 点子 5（M–L）：PICO 舰队终端墙（Multiplex 式）

**做法**：头显端多瓦片终端墙，瓦片来自 bridge 的 `capture-pane` 帧或直接 SSH（复用本仓 `spacepro-sshd`/`tailcat` 与现有无线隧道）；支持 tmux/herdr 会话枚举、Agent 状态条、key rail/宏/和弦、降噪听写、Mosh 抗断连（独立实现或宽松许可库，避开 moshvr GPL [12] 与 Multiplex 中 Citadel 钉版的供应链教训 [4]）；浮动终端窗与 diff/文件侧栏并排（Buffin 已有 detached terminal 与 Take over 语义可复用 [36]）。

**所需能力**：终端仿真（xterm.js 或原生）、SSH/Mosh、tmux 协议、Android 键盘/IME、PICO 多窗。**effort：M–L**。**target_project**：Agent Deck PICO / `pico-space-pro-kit`。

### 点子 6（S，变现/比赛包装）：Vibe Lab + PICO Space Program 首发与内容营销

**做法**：用点子 1 的 MVP（哪怕先 WebSpatial 版 + 演示数据）以 "Agent Deck — your AI coding fleet in spatial view" 为名提交 Vibe Lab 与 PICO Space Program（中国区截止 2026-12-19，规则以官方页与本仓 `pico-contests.md` 为准）；准备 60 秒演示视频（5 个 Agent 并行、橙色审批提醒、语音批准、diff 审阅）与中英双语文档；在 B 站/知乎/V2EX/Reddit r/PicoXR、r/VisionPro、HN Show HN 发"我们在 PICO Space Pro 上做了 JarVS 没有的自动发现"叙事；开源 bridge 核（Apache-2.0/MIT）攒 star，商业头显层买断。注意 Vibe Lab 是否接受开发者工具类、分成与审核规则需在 developer.picoxr.com 复核（待验证）。

**所需能力**：产品包装、视频/截图、多语言文案、提交合规（16KB 对齐、权限清单、隐私政策）。**effort：S**（与开发并行）。**target_project**：全部矩阵 + 本仓 docs。

### 点子 7（S）：团队/客厅 Agent 状态大屏（claude-code-race 模式）与 OpenLark 联动

**做法**：bridge 同时输出一个 Web 大屏视图（hook 事件→WS→全屏看板），可放在工作室/客厅的 PICO 或任意浏览器；Agent 完成/待审批事件经 OpenLark 只读回扫之外的**用户授权写**通道推送到指定 Lark 群/消息（写入前 dry-run 并取得授权，遵循本机 OpenLark 规则）；PICO 头显与手机/手表收到同一"Needs You"。

**所需能力**：Node/Go 大屏前端、WS、OpenLark write API 授权流程。**effort：S**。**target_project**：`pico-space-pro-kit` + OpenLark 客户端 + Persona/Buffin 通知层。

### 点子 8（L，观察实验）：PICO 端原生 Agent 工作站可行性验证

**做法**：在真机上实验 cccodroid/horus 路线 [25][27]：侧载其 APK 或自建最小 glibc/Alpine 环境，验证 Claude Code/Codex 在 PICO OS 6（Android 16）的执行、16KB 对齐、后台保活、麦克风、网络；若可行，做"计算单元本地跑 Agent + 眼镜做空间仪表盘"的离线/低延迟形态（契合本仓 OFFLINE_AI 路线与 SM8850P 算力）；若不可行，结论写入 `PITFALLS_AND_HARDWARE_BUGS.md` 并强化 host 桥路线。

**所需能力**：Android NDK/系统机制、真机 adb、Termux/Alpine 兼容层、性能采样。**effort：L（实验性质）**。**target_project**：`pico-space-pro-kit` 调研文档 + 实验脚本。

## 对现有项目的启示

### pico-space-pro-kit CLI / MCP（`spacepro`）

- 新增 `spacepro agent discover|bridge|pair` 域（点子 1/2），把"设备管理 CLI"扩展为"Agent 会话平面"；MCP 工具增加 `agent_list_sessions`、`agent_get_events`、`agent_approve`、`agent_send`，并在 `spacepro mcp serve --readonly` 默认只读、`--allow-write` 才开放审批/发送，与现有安全模型一致。
- 提供 `spacepro agent hooks install --runtime claude`（幂等备份 `settings.json`，参照 Desklings [8] 与 claude-code-race 安装器 [23]）与 HTTP hook 接收端点；hook 事件归一化为本仓 schema（复用 `internal/schema` 与 redact 脱敏管线，确保零泄漏）。
- Bonjour 广播与配对码可复用 `internal/wireless`、`internal/mac` 的现有隧道/SSH 能力；`spacepro skill export --target claude-code|codex|...` 增加"XR Agent 驾驶舱"技能，让开发 Agent 自己也能操作这套桥。
- 把 `three-live`/xrblocks 的场景校验（见 `github-xr-repos.md` 点子 7）与 Agent 仪表盘的空间布局 lint 结合：新增 `spacepro xr layout check` 类规则，检查多面板重叠/安全区/字号（40 PPD 下等宽字下限）。

### Persona / Buffin 的 PICO 客户端（本主题核心）

- **不要另起炉灶做 Agent 运行时**：Persona hub 的多机/多运行时编排与 Buffin daemon 的任务-审批-合并闭环已是更深的后端；PICO 客户端应成为它们的"空间视图层 + 语音/眼手输入层"。
- **补齐"手动启动会话"的自动发现**：Persona 已有进程 env 扫描与 transcript 映射 [34]，Buffin 有 daemon 会话但对"用户在 Mac 终端手动开的 Claude/Codex"覆盖可加强；建议把点子 2 的 `spacepro agent discover` 作为可选发现源，或在两个 hub 内实现同一套 hook+JSONL+tmux 发现协议，并通过现有配对隧道把"本机全部会话"推到头显。
- **空间化升级现有平面工作台**：Buffin PICO 已有 3D 项目地图与 detached 终端 [36]，下一步做"会话状态墙 + waiting 强提示 + 一会话一空间窗"；Persona Vision 的 Needs You ornament [35] 在 PICO 上可升级为空间锚定的审批节点（Desklings 模式 [8]）。
- **配对体验**：Persona Vision 因 visionOS 无相机用粘贴链接 [35]；PICO Space Pro 有眼动 RGB 相机与 Android 相机能力，可做扫码配对（仍保留链接/手动地址兜底）；局域网 Bonjour 一键发现对标 JarVS/Multiplex [2][4]。
- **语音**：Buffin 文档已注明语音听写依赖头显上的识别服务 [36]——建议接入 HoloVoice 离线栈作为默认 STT，并实现 Dictare 式"转写→选中会话→可编辑提交"；审批语音与 Persona 的 Siri/Watch/CarPlay 语音体系共用后端意图。
- **安全对齐**：沿用 Buffin 的证书固定隧道 + Keystore 凭据 [37] 与 Persona 的 hub 模型；新增"头显发键/审批=主机代码执行"的显式授权与审计日志；默认只读，写操作分级。
- **差异化叙事**：JarVS/Multiplex 只服务 visionOS 且依赖 VSCode/tmux/herdr 特定形态；Persona/Buffin 的 PICO 版可主打"发现并接入你 Mac 上所有 Agent 会话（含手动启动、多运行时、多引擎）+ 空间审批 + 离线语音 + 与 Lark/邮件/GitHub Inbox 联动"，这是开源单点工具做不到的矩阵优势。

### GazeDrop XR

- 注视交互从"互传文件"扩展到 Agent 面板：凝视会话瓦片 1–2 秒聚焦/展开；凝视橙色审批按钮 + pinch 完成授权（高风险需二次确认）；眼动切换多窗焦点可减少头部转动疲劳（typia 用头部转动扫视五屏 [9]，眼动可更轻）。
- GazeDrop 的 X25519 四符文互传与 `.agctx.json` 胶囊可升级为"Agent 上下文胶囊"：把当前空间面板的会话状态/diff 摘要打包，在头显与 Mac/其他设备间安全传递，与 `spacepro` MCP 的空间上下文协议呼应（`github-xr-repos.md` 中 xrblocks `xb.context` 同思路）。

### HoloVoice XR

- 直接承担 Agent 语音编程的 STT/TTS 后端（点子 3）：离线 sherpa-onnx/Parakeet 中文/英文模型在 SM8850P 上的延迟与准确率需实测；增加"Agent 模式"的唤醒词、PTT、打断（barge-in）与逐词高亮 TTS；语音审批词表与误触发防护（如"批准"需上下文确认）。
- 可把语音事件通过 `spacepro captions` 现有本地算力通道复用，避免重复部署模型服务。

### NetSight MR

- 其局域网多协议雷达（`:9477`、`netdeck discover`）可扩展"Agent host 发现"协议：扫描 Bonjour `_spacepro-agent._tcp`、Persona `:18660/:18662`、Buffin `:19514`、Desklings 式 `:47812` 与常见 SSH，在 3D 设备面板上把"跑着 Agent 的机器"作为一类设备节点；NetSight 的 3D 面板壳可复用于 Agent 节点状态。
- 长期可把"头显眼手→MCP→机器人/设备"链路（`github-xr-repos.md` 已收录 teleoperator-mcp）与 Agent 驾驶舱合并为同一空间控制面。

### Neon Coaster XR 与空间小游戏

- 在游戏的开发者彩蛋/调试 HUD 中接入 `spacepro agent` 状态：例如过山车排队场景旁的"Agent 施工进度牌"实时显示构建/测试 Agent 状态，既是 dogfooding 也是比赛演示的记忆点。
- 用 `three-live`/xrblocks + Agent gym（见 `github-xr-repos.md`）让开发 Agent 自动试玩关卡；Agent Deck 的事件流可把"关卡验证 Agent"的状态投到游戏空间旁的小面板。

### OpenLark 客户端

- Agent 审批/完成/失败事件可经 OpenLark 通道形成"空间-手机-群"三端通知：头显里一键审批的结果同步到 Lark 会话；用户在 Lark 里 @机器人 也能向指定 Agent 会话发指令（写入类操作遵循本机 OpenLark 只读/授权写规则与 dry-run 约定）。
- 调研中 DashVox/Persona 的"通知镜像 + 语音回复"模式 [17][35] 说明 IM 通道是 Agent 控制面的重要入口，OpenLark 是我们在中文工作流里的独特通道。

## 待验证

1. **PICO Space Pro 真机兼容性**：侧载 cccodroid/horus/mobile-codex 类 APK 或自建 Termux/Alpine 环境能否运行（PICO OS 6 对 app 数据目录 exec、seccomp、16KB ELF 对齐、后台冻结、前台服务、麦克风的策略）；这决定"头显内原生 Agent"路线是否成立。
2. **PICO Browser / WebSpatial 运行时能力**：WebSocket/SSE 长连、xterm.js 性能、WebAudio/TTS、WebXR 与 2D 面板共存、后台标签保活；Agent Deck Web MVP 的技术基线需在真机用 `spacepro` 现有 WebSpatial 样例实测。
3. **mDNS/Bonjour 发现成功率**：macOS 本地网络隐私（Desklings 文档引用 Apple TN3179，LaunchAgent 场景可能被拦 [8]）与 PICO OS 6 局域网发现权限；需在家庭路由器、Tailscale、USB 回环三种网络下分别测配对成功率。
4. **JarVS/Multiplex 是否有 PICO/Android 计划**：官网、App Store、GitHub 均未找到；可通过其仓库 issue/邮件或 ego-browser 复核社区帖（本环境 Reddit JSON 与部分搜索被限流/403，r/VisionPro、r/PicoXR、r/OculusQuest 一手帖子未直接读取，建议用 ego-browser 以登录态复核"PICO + Claude Code/终端"的真实用户讨论）。
5. **Vibe Lab 官方规则**：是否接受开发者工具/生产力类应用、审核标准、分成、与 PICO Store/Early Access 的关系、比赛截止与赛道（本报告引用的 2026-12-19 中国区截止来自本仓 `avp-wishlist.md`/`pico-contests.md` 整理，提交前必须以 `https://spaceprogram-cn.picoxr.com/` 与 Devpost 官方 Rules 为准）。
6. **价格与商业细节**：Multiplex Pro 内购价格、JarVS 中国区购买与 visionOS 26.2 最低版本在 Space Pro 之外的参考意义、DashVox 定价页（官网未列数字）需在 App Store/官网复核；iTunes API 价格为 2026-12-04 快照。
7. **语音性能**：HoloVoice 离线 STT 在 SM8850P 上的中文/英文词错率与端到端延迟、PICO 系统听写服务是否可用及是否外传；开放空间降噪（对照 Multiplex RNNoise 方案 [4]）。
8. **开源项目活跃度与许可证细节**：文中 star/提交数为 2026-12-04 通过 GitHub API/页面抓取的快照（Desklings 仅 2 commits、glas.sh 预发布、多个 Android 项目为单人早期项目）；引用其代码前需逐仓库核对 LICENSE 与第三方组件许可证（cccodroid 含 GPL/LGPL 组件、mobile-codex 为 GPL-3.0、moshvr 为 GPL-3.0，复制代码有传染性）。
9. **WebSearch 额度限制**：本次调研 WebSearch 共享额度被并行泳道耗尽，仅 1 次查询成功；检索深度改由 HN Algolia/GitHub API/iTunes API/WebFetch 保证，但通用搜索引擎覆盖的中文社区（知乎/微信公众号/V2EX 原帖）与 X/Twitter 讨论未系统检索，建议后续用 ego-browser 补一轮中文社区与 X 关键词（"PICO Space Pro Claude Code"、"Space Pro 编程"、"Agent 空间 驾驶舱"）。
10. **willem.com 2024 年《Coding in Vision Pro》原博客链接已 404**（2026-12-04 实测），其内容未直接引用；如需历史基线原文，可从 HN 讨论串 39403935 内的存档/转载或 Wayback Machine 获取后再补。
