# GazeDrop XR · PICO Space Program 决赛路演套件（技术与生态叙事版）

> 用途：2026-12-26（周六）北京 · PICO Space Program 2026 中国区决赛路演，**3 分钟、现场真机演示**。
> 叙事角度（本套件唯一主线）：**技术与生态驱动 —— PICO Space Pro 独有空间能力 × 开源生态**。
> 评分口径（官方六维 100 分）：创新 25 · 功能设计 25 · 界面视觉 15 · 交互体验 15 · 完成度 10 · 路演表现 10。
> 成稿日期：2026-12-05。所有产品事实来自 GazeDrop XR 集成工作树 `/Users/ln/Developer/Personal/_wt/gazedrop/integrate`（README、`docs/CONTEST_SUBMISSION_KIT.md`、`docs/PROTOCOL.md`（协议 SPEC v1）、`docs/iterate/gazedrop-device-acceptance.md`（T12 真机验收）、`docs/iterate/gazedrop-t48-integration.md`（最终门禁）、`android/vibelab.yaml`（商店素材清单）、`brand/`、`docs/media/`、`docs/iterate/shots/`）与看板仓 `docs/submission/jty-2026/gazedrop-xr.md` 及其 `assets/`。
> 说明：集成仓内不存在 `docs/ROADSHOW.md`；路演脚本的直接母本是 `docs/CONTEST_SUBMISSION_KIT.md` 的「2 分 45 秒演示脚本」，本套件在其上扩写为 180 秒技术与生态版。
> 合规口径：本套件全文不使用任何第三方作品专有名称；上台素材只使用改名后的原创品牌「GazeDrop / 光鉴 OptiScan / 接力 Relay 上下文胶囊 / Cyber-Sigil 四符号」干净资产（见附录 B）。

---

## 0. 路演总策略：一个动作，三层技术壁垒，打满六维评分

### 0.1 一句话故事

> **戴着 PICO Space Pro，把一张照片「看」向空间里真实位置上的 Mac，四个符号核对身份，接收方点一下同意，文件以 SHA-256 可校验地落盘——全程零账号、零云、零第三方服务器；而这整套协议是 MIT 开源的，还长着六个 MCP 工具，能把 Agent 任务上下文在设备之间接力。**

评委在 3 分钟内要记住三件事，对应三条技术壁垒：

| 层 | 壁垒 | 现场证据节拍 | 主打分维度 |
| --- | --- | --- | --- |
| 第一层：**PICO Space Pro 独有能力** | 眼动追踪 + 空间锚定标记 + 6DoF 手柄 A 键，把「选接收设备」从平面列表变成「看向房间里那台设备」；原生 PICO Spatial Compose 三容器（主窗 / 独立胶囊副窗 / mixed Stage） | 0:34–0:58 注视落点选中 Mac；P3 与 `g13` 示意图 | 创新 25、交互 15、视觉 15 |
| 第二层：**协议级可信闭环** | 临时 X25519 + 原创 16 瓦片符号池派生四符号 Cyber-Sigil 人机核对；SHA-256 逐文件校验；接收方逐件同意门；字节级进度；送达/保存/拒绝三态回执；24h 待决恢复 | 0:58–2:12 配对→发送→Mac 同意→打开照片→哈希回执 | 功能 25、创新 25 |
| 第三层：**开源生态** | MIT 仓库四层实现（Kotlin Spatial Compose / React 网页伴侣 / Go gazedropd+CLI+MCP / protobuf 规范）；6 个 MCP 工具对接 Claude Code、Codex 等 Agent；`.agctx.json` 上下文胶囊双侧脱敏；协议、CLI、深链、多伴侣实例全部可二次开发 | 2:34–2:56 P6/P7 幻灯片 + 可选终端证据 | 完成度 10、创新（开源加分）、路演 10 |

### 0.2 180 秒节奏分配（无空档）

| 时段 | 内容 | 形态 | 大屏主信号 |
| --- | --- | --- | --- |
| 0:00–0:15 | 痛点钩子 + 一句话方案 | 主讲口述 | P1 封面 |
| 0:15–0:34 | 产品定位 + 四层开源架构 | 幻灯片 | P2 |
| 0:34–0:58 | **PICO 独有：空间注视选设备** | 真机直播（头显镜像） | scrcpy 头显画面 |
| 0:58–1:18 | 四符号配对核对 | 真机直播 | scrcpy 头显配对页 |
| 1:18–1:42 | 选照片 → 预览 → 带名发送 → 字节进度 | 真机直播 | scrcpy 头显发送页 |
| 1:42–2:12 | **接收方同意 → 保存 → 打开 → SHA-256 回执** | 真机直播（Mac 伴侣） | Mac Chrome 全屏 |
| 2:12–2:34 | 文字摘录 + 密钥遮盖（B 拍，可砍） | 真机直播（Mac 收件箱） | Mac Chrome |
| 2:34–2:48 | 开源生态：MCP 六工具 + Agent 胶囊 | 幻灯片（+可选终端） | P6 |
| 2:48–2:55 | 完成度证据：测试/CI/打包/真机验收计划 | 幻灯片 | P7 |
| 2:55–3:00 | 金句收尾（仓库邀请在 P8 画面） | 幻灯片 | P8 |

### 0.3 三条诚实口径（主讲与副手必须一致）

1. **证据分层不夸大**：`g02/g03` 是 PICO 真机截屏；`g04/g05/g11/g12` 是真实传输证据（其中 `g11` 7.6 秒实录为两个桌面伴侣经本机回环传输 14.9 MB，含保存回执与 SHA-256 一致）；`g06–g10` 是当前版本真实 React/Vite 前端由无头 Chromium 驱动、合成夹具数据生成的界面帧（T48 记录）；`g13` 是本套件原创示意图。现场 0:34–2:34 是同一当前构建的真机实时操作。
2. **真机验收状态如实说**：代码门禁在集成 head `efefa00` 全绿（2026-12-04 21:02），但正式签名包的 T12 真机端到端与 30 分钟 soak 安排在 12 月真机窗口（12-04 至 12-18 周末）由机主执行；**赛前必须完成一轮全流程真机彩排并录制 `g14` 备份视频**，路演时方可把「30 分钟无崩溃」作为已验证口径（见 §3.3、§4-Q8）。
3. **IP 与素材干净**：上台、投屏、备份包、幻灯片只使用 `docs/roadshow/assets/gazedrop/` 的 `g01–g13` 与赛前新录 `g14/g15`；旧品牌海报、旧展示视频、旧 Release 资产一律不出现、不链接、不口头引用其名称（映射与扫净验收见看板仓 `docs/IP_RENAME_MAP.md`）。

---

## 1. 逐秒脚本（0:00–3:00：讲稿 + 同步画面/操作）

### 1.1 大屏信号与角色约定

- **角色**：`主讲`（佩戴 PICO Space Pro，负责头显侧全部操作与口述）；`副手`（守演示 Mac：大屏切信号、Mac 伴侣收件决定、终端证据、兜底切换）；`计时`（可由副手兼任，手机设 150 秒举牌、170 秒提醒）。
- **大屏只有一个输入源：场控 Mac（HDMI/USB-C 接会场投影）**。Mac 桌面赛前固定三个全屏状态，用 `Cmd-Tab` / 预设快捷键切换，顺序与下表一致：
  - `[S]` 幻灯片 PDF（8 页，Preview/Keynote 全屏，停在当前页）；
  - `[M]` Chrome 全屏打开 `http://127.0.0.1:9499/`（GazeDrop 网页伴侣，中文，停在发送/收件箱）；
  - `[H]` scrcpy 头显镜像窗口全屏（`scrcpy --no-audio --max-size=1920`，USB ADB）。
- **切换暗号**：主讲说「我们切到接收端」即副手切 `[M]`；说「看头显里」即切 `[H]`；说「架构和生态」即切 `[S]`。任何切换 5 秒内完成，超时保持当前信号并口述推进。
- 讲稿总字数约 790 字，按 4.6–5 字/秒约 160 秒，其余约 20 秒留给操作、进度与停顿；**宁可少讲一句，不可抢操作节拍**。

### 1.2 时间码脚本表（180 秒连续覆盖）

| 时间 | 讲稿（逐字，可直接念） | 大屏/画面 | 主讲操作 | 副手/场控操作 |
| --- | --- | --- | --- | --- |
| **0:00–0:15** | 「评委老师好。头显里的照片要传给旁边的电脑，通常得拔线、登云、加好友，还担心文件去了哪。GazeDrop XR 把它做成：注视选设备、四符号配对、接收方同意、哈希校验，全程零账号、零云。」 | `[S]` P1 封面：`g02` 真机发送页作主视觉，`g01` 原创收件槽图标，标题「GazeDrop XR · 对视锁定、同意优先的空间文件接力」 | 已戴好头显、调妥瞳距；手持手柄自然站立；不操作 | 大屏停 P1；确认 `[M]` 伴侣页与 `[H]` scrcpy 已在后台连通；计时开始 |
| **0:15–0:34** | 「它是 MIT 开源项目：头显端是 PICO Spatial Compose 原生 Kotlin，电脑端是 React 网页伴侣加 Go 写的 gazedropd 守护进程，协议有 protobuf 规范，还内置标准 MCP 服务。今天先看真机闭环，最后看生态。」 | `[S]` 切 P2：痛点四连 vs 方案四连 + 四层架构条 + `g04` 进度小图 | 抬手示意头显方向 | 切 P2；确认 Mac 伴侣健康（绿点「本机已连接」） |
| **0:34–0:58** | 「先看 PICO Space Pro 独有的能力。在空间视图里，我用手柄把这台 Mac 标记在它真实的位置；完成眼动校准后，注视这个落点，环形进度走完，按 A 就选中接收方。眼动不可用或没授权时，按名称选择是同一条协议的降级路径。」 | `[H]` scrcpy 全屏：MR 透视中 Mac 旁的空间标记光环/标签 → dwell 环 → 选中态。若镜像异常，立即切 `[S]` P3（`g13` 四步示意图） | 打开「空间视图 → 空间选设备」；**主路径**：注视赛前已用 A 标记的「Mac 工作台」落点，等 140ms 环满，按 A；**兜底**：5 秒无 dwell 则手柄射线点「按名称选择」→ 选「Mac 工作台」 | 切 `[H]` 并确认镜像流畅；在计时卡上记 R3 实际耗时；手放 `[M]` 切换键 |
| **0:58–1:18** | 「现在配对。两端用临时 X25519 协商，派生出这四个原创符号：实心菱形、指令符、三角、六边形。形状和顺序是核对依据，颜色只是第二通道。两边一致，我在发送端点『配对码一致』。」 | `[H]` 头显配对页：四符号（深色实心菱形、紫色指令符、琥珀三角、青色六边形）与「配对码一致」按钮；（可选 6 秒）切 `[S]` P4 `g09` 16 符号契约图再切回 | 逐符号念出顺序（可只念「菱形、符、三角、六边形」）；确认与 Mac 端一致后，手柄/凝视点「配对码一致」；留意配对成功轻音效与轻震 | 看 `[M]` 伴侣页同步变为已连接；若副屏可见同一组符号，低声向主讲报「Mac 端一致」；准备 R5 |
| **1:18–1:42** | 「我从系统文件选择器选一张公有领域的沙丘照片，先预览，核对文件名和 21.3 MB。点这个带接收设备名字的发送按钮，传输才开始。进度条按真实字节更新，不是假动画；接收端会做 SHA-256 校验。」 | `[H]`：系统选择器 → 发送页图片预览（`g03` 同款）→ 点带「Mac 工作台」名的发送按钮 → 字节进度（如 7.4 MB / 21.3 MB、34%）→「已送达」 | 点「选择文件」→ 选预置 `dune-deathvalley-21.3mb.png` → 预览核对 → 点带设备名发送；进度页停留 3–5 秒让大屏拍到字节跳动 | 盯 Mac Chrome 收件箱出现待决请求；确认网络链路（USB 回环或同网）无重连 |
| **1:42–2:12** | 「大屏切到 Mac 接收端。收件箱写着：谁发来的、文件名、大小、同一组配对码。同意权在接收方手里——请副手点『接受并保存』。文件落盘到 Downloads/GazeDrop，现在打开：和原图一致，SHA-256 核对通过。头显上，回执变成『对方已保存』。」 | 切 `[M]` Chrome 全屏：收件箱请求卡（设备/文件名/大小/配对码/「确认保存」）→ 副手点击 → `Cmd-Tab` 到 Preview 打开刚保存的沙丘照片（大屏可见真实照片）→ 切回 Chrome「传输记录」页：「已接收 · SHA-256 已核对」（`g05` 同款） | 佩戴头显看发送页回执由「已送达」变「对方已保存」；面向评委点头确认；不摘机 | 执行「确认保存」；立即用 Preview 打开 `~/Downloads/GazeDrop/dune-deathvalley-21.3mb.png`；切「传输记录」刷新出哈希行；若保存目录是打包版路径则用 `~/Library/Application Support/GazeDrop/downloads`（赛前已确认实际目录） |
| **2:12–2:34**（B 拍，时间紧可整段砍） | 「不止文件。我在头显点『分享摘录』，发一段会话交接文字：最多 4 KiB，预览里疑似密钥已经自动遮盖；接收方保存成 UTF-8 文本，可以重读。开发者场景里，同一道同意门后面是 Agent 上下文胶囊——脱敏的仓库、分支和 diff 摘要。」 | 保持 `[M]`：Mac 收件箱出现「文本摘录」卡（遮盖预览 + 配对码 +「保存摘录」）→ 副手点保存；若现场未发胶囊，末句切 `[S]` P6 用 `g08` 顶部 Agent 胶囊卡讲 | 头显发送页点「分享摘录」→ 展示全文预览（含一行明显假密钥，应被遮盖）→ 核对后点发送 | 点「保存摘录」；可在 Finder `⌘⇧G` 打开 `~/.gazedrop/inbox/` 示意文本落盘；若 R6 超时，举「砍 B」牌并直接切 P6 |
| **2:34–2:48** | 「同一个协议内置六个 MCP 工具：列设备、发文件、发上下文、查收件箱、批准派发、光学扫描。Claude Code、Codex 这类 Agent 能接力脱敏的任务胶囊，每一次派发都必须人工批准。」 | `[S]` P6：四层架构图 + 六工具名 + `g08` 胶囊卡（密钥命中/个人信息命中/二次脱敏徽章）；可选 5 秒终端：`gazedrop status` | 主讲退后一步，让大屏与副手终端成为焦点 | 切 P6；可选切终端跑 `curl -s 127.0.0.1:9499/api/v1/self | jq .` 或 `gazedrop status` 后立即切回 |
| **2:48–2:55** | 「工程完成度：Go 259、Android 133、Web 81 个测试用例全绿；CI 四个作业覆盖三端构建、16KB 对齐与签名链；MIT 开源，协议带规范和测试向量。」 | `[S]` P7：测试/CI/打包计数卡 + `g05` SHA-256 记录 + `g12` 实录帧缩略 | 主讲面向评委，语速放慢 | 切 P7；准备 P8 |
| **2:55–3:00** | 「GazeDrop XR：让空间设备之间的交接，像对视一样自然，像协议一样可信。谢谢评委！」（仓库地址与「欢迎出题」在 P8 画面上，进入问答时再补一句） | `[S]` P8：仓库地址 `github.com/Boulea7/gazedrop-xr` + 仓库 QR（赛前生成 `repo-qr-gazedrop.png`）+ `g01` 图标 + slogan；大屏停 P8 进入问答 | 面向评委致意；保持头显佩戴或按现场习惯摘下；进入 Q&A 站位 | 大屏停 P8；副手把 Mac 伴侣页/终端证据备好，供问答环节现场复跑 |

> 弹性规则：R3 注视链路若超过 10 秒未选中，立即走名称选择并把降级讲成设计亮点；R7 是唯一可整段删除的节拍（删除后省 22 秒，可还给 R6 的照片打开与回执停留）；任何节拍失败按 §3.5 矩阵处置，**台上调试不超过 10 秒**。

### 1.3 连贯逐字讲稿（带时间锚，可直接排练；约 790 字）

- **[0:00]** 评委老师好。头显里的照片要传给旁边的电脑，通常得拔线、登云、加好友，还担心文件去了哪。GazeDrop XR 把它做成：注视选设备、四符号配对、接收方同意、哈希校验，全程零账号、零云。
- **[0:15]** 它是 MIT 开源项目：头显端是 PICO Spatial Compose 原生 Kotlin，电脑端是 React 网页伴侣加 Go 写的 gazedropd 守护进程，协议有 protobuf 规范，还内置标准 MCP 服务。今天先看真机闭环，最后看生态。
- **[0:34]** 先看 PICO Space Pro 独有的能力。在空间视图里，我用手柄把这台 Mac 标记在它真实的位置；完成眼动校准后，注视这个落点，环形进度走完，按 A 就选中接收方。眼动不可用或没授权时，按名称选择是同一条协议的降级路径。
- **[0:58]** 现在配对。两端用临时 X25519 协商，派生出这四个原创符号：实心菱形、指令符、三角、六边形。形状和顺序是核对依据，颜色只是第二通道。两边一致，我在发送端点「配对码一致」。
- **[1:18]** 我从系统文件选择器选一张公有领域的沙丘照片，先预览，核对文件名和 21.3 MB。点这个带接收设备名字的发送按钮，传输才开始。进度条按真实字节更新，不是假动画；接收端会做 SHA-256 校验。
- **[1:42]** 大屏切到 Mac 接收端。收件箱写着：谁发来的、文件名、大小、同一组配对码。同意权在接收方手里——请副手点「接受并保存」。文件落盘到 Downloads/GazeDrop，现在打开：和原图一致，SHA-256 核对通过。头显上，回执变成「对方已保存」。
- **[2:12]** 不止文件。我在头显点「分享摘录」，发一段会话交接文字：最多 4 KiB，预览里疑似密钥已经自动遮盖；接收方保存成 UTF-8 文本，可以重读。开发者场景里，同一道同意门后面是 Agent 上下文胶囊——脱敏的仓库、分支和 diff 摘要。
- **[2:34]** 同一个协议内置六个 MCP 工具：列设备、发文件、发上下文、查收件箱、批准派发、光学扫描。Claude Code、Codex 这类 Agent 能接力脱敏的任务胶囊，每一次派发都必须人工批准。
- **[2:48]** 工程完成度：Go 259、Android 133、Web 81 个测试用例全绿；CI 四个作业覆盖 Go、Web、Android 构建、16KB 对齐与签名链；项目 MIT 开源，协议带规范和测试向量。
- **[2:55]** GazeDrop XR：让空间设备之间的交接，像对视一样自然，像协议一样可信。谢谢评委！

> 末段「代码开源在 GitHub、欢迎现场出题」放在 P8 画面上，进入问答后由主讲补一句，不占用 3:00 计时。

### 1.4 主讲 A5 提词卡（打印，只留关键词）

```
0:00  痛点：拔线/云/好友 → 零账号零云四件事
0:15  MIT 四层：Kotlin Spatial Compose / React / Go gazedropd / protobuf + MCP
0:34  空间选设备：标记(A) → 校准 → 注视 dwell 环 → A；不行就「按名称选择」
0:58  X25519 → 四符号：◆ 指令符 △ ⬡；形状顺序为准；点「配对码一致」
1:18  选沙丘 21.3MB → 预览 → 带名发送；字节进度；SHA-256
1:42  Mac 收件箱核对 → 副手保存 → Preview 打开 → 记录「SHA-256 已核对」→ 头显「已保存」
2:12  （砍）分享摘录 ≤4KiB 遮盖密钥 → 保存文本；胶囊=脱敏仓库/分支/diff
2:34  MCP 六工具；Agent 接力；派发必须人工批准
2:48  259+133+81 测试全绿；CI 四作业；MIT；协议测试向量
2:55  金句 + github.com/Boulea7/gazedrop-xr + 谢谢
```

---

## 2. 幻灯片大纲（8 页，每页标题 / 要点 / 配图来源路径）

> 制作规格：16:9，正文 ≥24 px（会场大屏可读），主色取产品白 `#f7fafc` + 品牌青 `#0e8a86` + 深墨 `#1f2933`，符号色仅作点缀；每页一个核心信息，截图加 12 px 圆角与浅描边。导出 PDF + PPTX 双份，放演示 Mac 桌面与 U 盘。
> 配图路径中「套件路径」相对看板仓根 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/`；「上游源路径」在 GazeDrop 集成仓 `/Users/ln/Developer/Personal/_wt/gazedrop/integrate/`。

### P1 · 封面：GazeDrop XR —— 对视锁定、同意优先的空间文件接力（锚点 0:00–0:15）

- 标题：**GazeDrop XR**；副标题：**PICO Space Pro 原生 · 注视选设备 · 四符号配对 · 接收方同意 · MIT 开源**。
- 一行定位：在 PICO Space Pro 与附近 Mac / 另一台头显之间互传文件，不拔线、不登云、不加好友。
- 角标：【PICO Space Program 参赛作品】· 团队 Boulea7 · 2026 北京决赛。
- 配图：
  - 主视觉（右侧大图）：套件路径 `docs/roadshow/assets/gazedrop/g02-headset-send-page-2480x1520.png`（真机头显发送页「文件投送」，2480×1520）；上游源 `docs/media/paired-file-headset.png`（同文件，MD5 一致）。
  - 品牌图标（左上/标题旁）：套件路径 `docs/roadshow/assets/gazedrop/g01-brand-inbox-slot.svg`；上游源 `brand/gazedrop.svg`（原创「收件槽」：带折角蓝色文件滑入浅蓝槽口，MIT）。
- 制作备注：封面不要用旧海报（`docs/media/gazedrop-xr-poster.png`、`gazedrop-xr-locked-poster.png`、`gazedrop-xr-preview.webp` 为改名前旧品牌资产，禁用）。

### P2 · 问题与方案：空间设备之间，最基础的交接还停留在拔线时代（锚点 0:15–0:34）

- 左列「现状四痛」：① 头显截图/相册取到电脑要拔线或装套件；② 云盘/IM 要登录账号、文件经过第三方服务器；③ 加好友/配对流程重，且不知道对方是谁；④ 收到文件没有逐件同意与完整性凭证。
- 右列「GazeDrop 四答」：① 系统分享/文件选择器直接进发送页；② 同一受信局域网或授权隧道直连，零账号零云；③ X25519 + 四符号人机核对，设备身份可验证；④ 接收方逐件同意，SHA-256 校验，三态回执可查。
- 底部架构条：`PICO Space Pro（Kotlin · PICO Spatial Compose 6.3.4）` ↔ `protobuf v1 协议 / mDNS _gazedrop._tcp.local.` ↔ `gazedropd（Go：握手/传输/收件决策/MCP）` ↔ `React 网页伴侣（:9499）`；全仓 MIT。
- 配图：套件路径 `docs/roadshow/assets/gazedrop/g04-transfer-byte-progress-1280x780.png`（真实传输进度：死亡谷沙丘.png 21.3 MB、34%、7.4 MB/21.3 MB，按字节更新）；上游源 `docs/media/transfer-progress.png`。图注写明「真实传输截图（旧版瞄准图标构建 `64842fc`，界面主线一致）」。

### P3 · PICO Space Pro 独有能力：把接收设备标记在空间里，用眼睛选中它（锚点 0:34–0:58，与直播同拍）

- 要点：
  - 入口：头显「空间视图 → 空间选设备」（发送页右上角「空间视图」按钮，见 `g02` 右上）。
  - 标记：右手柄把接收设备的实际位置标记为空间落点，按 **A** 确认；标记带光环、名称标签与落点（T32）。
  - 校准与核对：完成系统眼动校准后，「核对注视位置」看向光点按 A；仅申请 `com.picovr.permission.EYE_TRACKING` 运行时权限。
  - 选中：注视已标记落点，**140 ms 稳定 dwell** 显示环形进度，按 A 选中；选中后仍须在发送页按带设备名的发送按钮——选中不等于发送。
  - 无障碍降级：位置不可用、眼动权限未授、标记过近时，直接「按名称选择」，手柄射线/扳机或凝视捏合同样走通；`vibelab.yaml` 声明 `eye_tracking / hand_tracking / mixed_reality / controller_support`。
- 配图（主图）：套件路径 `docs/roadshow/assets/gazedrop/g13-gaze-spatial-flow.png`（1920×1104，本套件原创四步示意图；可编辑源 `g13-gaze-spatial-flow.svg`）。
- 辅助图：`g02-headset-send-page-2480x1520.png`（「空间视图」入口真实位置）。
- 赛前补拍（建议）：真机空间标记画面 → 存 `docs/roadshow/assets/gazedrop/g15-spatial-mark-real.png`（用 `adb shell screencap` 或 scrcpy 截帧；T12 真机窗口采集），替换/并列 `g13`。

### P4 · 安全契约：四个符号，是人和协议共同核对的指纹（锚点 0:58–1:18）

- 要点：
  - 配对建立临时 **X25519 ECDH**（RFC 7748，`docs/PROTOCOL.md` §3 附规范公式与测试向量 Appendix A）；
  - 从共享秘密派生原创 **Cyber-Sigil** 验证印记：跨 Go / Android(T16) / Web(T17) 同一契约的 **16 瓦片符号池**，每符号有名称、字形与稳定色值；
  - 路演黄金四码：`solid_diamond ◆ #33414f · command ⌘ #7350c2 · triangle △ #9a6b14 · hex ⬡ #0e8a86`；
  - **形状与顺序是核对依据，稳定颜色仅为第二通道**（色弱友好）；两端逐码一致并由发送端点「配对码一致」后才建立会话；
  - 传输安全边界：连接前校验私有目标地址、传输期固定地址；文件 SHA-256 完整性校验；协议 v1 为 HTTP + 临时配对，链路机密性由可信局域网或已授权加密隧道（USB 回环 / WireGuard 等）提供，威胁模型见 PROTOCOL §10（问答不夸大加密）。
- 配图 1：套件路径 `docs/roadshow/assets/gazedrop/g07-pairing-four-sigils-1280x900.png`（网页伴侣配对核对页：Demo Mac Peer + 黄金四码 +「配对码一致/取消」）；上游源 `docs/iterate/shots/05-pairing-symbols-zh-1280.png`（当前前端真实渲染、合成夹具）。
- 配图 2：套件路径 `docs/roadshow/assets/gazedrop/g09-sigil-pool-16-1280x917.png`（16 符号池契约总表，含名称/字形/色值与「黄金四码」说明）；上游源 `docs/iterate/shots/06-symbol-pool-16-1280.png`。

### P5 · 同意优先闭环：每一个文件，都有一道接收方独立的同意门（锚点 1:18–2:12）

- 闭环九拍（现场逐拍可见）：系统选择器/系统分享（相册、文件管理器「分享 → GazeDrop」，支持多选队列）→ 图片预览 → 选接收设备 → 四符号配对 → 点带设备名的发送按钮 → 按字节进度（PREPARING/VERIFYING 阶段反馈）→ 送达 → 收件箱核对设备/文件名/大小/配对码 → **接受并保存 / 拒绝（可填原因）** → 落盘 `Downloads/GazeDrop`（Mac 伴侣 `~/.gazedrop/inbox` 存摘录；打包版下载目录以实际配置为准）→ 回执「对方已保存 / 已拒绝」，传输记录区分已送达、已保存、已拒绝。
- 韧性：Mac 自接收起保留待收文件与决定 **24 小时**，伴侣重启后可按原配对码决定；配对有效期内断线继续查询、短时每 5 秒重试；传输中可取消并回到可重试态。
- 配图（主图）：套件路径 `docs/roadshow/assets/gazedrop/g08-inbox-consent-cards-1280x1718.png`（收件箱同屏三类待决卡：Agent 上下文 Bundle（含「密钥命中·2 / 个人信息命中·1 / 接收端已二次脱敏」徽章与文件清单）、21.3 MB 照片、文本摘录；每卡独立配对码与「保存/拒绝」）；上游源 `docs/iterate/shots/02-inbox-zh-1280.png`。
- 辅助图：`g05-companion-records-sha256-2464x1054.png`（传输记录：沙丘共享-1204.webp 来自 PICO Space Pro · 41.6 KB ·「已接收 / SHA-256 已核对」）；上游源 `docs/media/paired-file-companion.png`。
- 英文版备用：`g10-inbox-english-1280x1746.png`（上游 `docs/iterate/shots/03-inbox-en-1280.png`），评委有外籍或要求英文时切。

### P6 · 多形态内容与开源生态：一个协议，三种内容，六个 MCP 工具（锚点 2:34–2:48；2:12–2:34 摘录拍末句铺垫胶囊）

- 三种内容：
  1. **文件**：任意类型，图片可预览；中文文件名、含空格文件名、约 15–21 MB 文件均有验收用例；
  2. **会话摘录**：≤ 4 KiB 中英文纯文本，发送前预览全文并自动遮盖疑似密钥，接受后 UTF-8 落盘、「已存摘录」可重读、重开应用仍在；
  3. **Agent 上下文胶囊 `.agctx.json`（Schema 1.0）**：打包脱敏的仓库名、分支、变更摘要、diff 统计、任务意图与关键摘录；收发双侧密钥脱敏与敏感文件过滤；以 `0600` 权限写入收件目录。
- MCP（`gazedrop mcp`，stdio JSON-RPC 2.0）六工具：`gazedrop_list_peers`、`gazedrop_send_file`、`gazedrop_send_context`、`gazedrop_inbox_list`、`gazedrop_approve_dispatch`（需显式人工批准）、`gazedrop_scan_analyze`（光鉴 OptiScan 现实物体光学分析，走本地/配置 VLM 或图像/EXIF/QR 检查）。
- 生态接入：一条 `claude mcp add gazedrop -- <repo>/daemon/bin/gazedrop mcp` 或 Codex/Antigravity 的 `mcp_config.json`（`GAZEDROP_URL=http://127.0.0.1:9499`）即可让本机 Agent 发现对端、投递胶囊并在批准后派发给 `claude-code / codex / antigravity` 等目标，带回执跟踪；另有 `gazedrop://beam?peer=&host=&port=` 深链、CLI（`status/peers/lock/pack/send/beam-context/inbox`）、多伴侣实例与独立状态目录。
- 配图：`g08-inbox-consent-cards-1280x1718.png`（顶部 Bundle 卡即胶囊真实渲染）；`g01-brand-inbox-slot.svg`；可在本页放一张四层架构示意图（用 P2 架构条放大重绘）。

### P7 · 完成度与可信度：门禁全绿、证据可复现、真机验收有清单（锚点 2:48–2:56）

- 最终合流门禁（T48，集成 head `efefa00`，2026-12-04 21:02 `run-all-checks.sh --keep-going` 退出 0）：
  - Go：`go vet` 无输出；`go test -race -count=1 ./...` 10 个包全 ok；**259 个测试/子测试用例、126 个顶层 Test 函数、0 失败**；
  - Android：`testDebugUnitTest lintDebug assembleDebug` 成功，JUnit **38 测试类 / 133 tests / 0 failures / 0 errors / 0 skipped**；图标导出测试 3 项 OK；release 签名链状态 BUILD SUCCESSFUL；
  - Web：typecheck 通过；vitest **9 文件 / 81 用例全过**；`npm run build` 成功；
  - 脚本与卫生：Python 脚本测试 **43 tests OK**；零泄漏审计 **333 files scanned, 0 leaks**；
  - CI（`.github/workflows/ci.yml`，四个作业）：`daemon`（Python 登记脚本测试 + Go `vet`/`-race` + gazedropd/gazedrop 交叉编译 darwin-arm64、linux-arm64、linux-amd64）、`web`（Node 22 typecheck/test/build）、`android`（JDK 21/SDK 35 工具链校验 + `testDebugUnitTest lintDebug assembleDebug` + arm64-v8a 与 16KB ELF 页对齐核验 + 启动器图标验证）、`android-release`（runner 临时 ephemeral keystore 签名链）。
- 真实证据：README 内嵌 7.6 秒真机/真实传输实录（14.9 MB，进度→送达→保存→SHA-256 一致，资产已备 `g11/g12`）；21.3 MB 公开测试照片进度截图（照片来源美国国家公园管理局公开图库，链接见附录 A）。
- 赛前必做（诚实列出）：按 `docs/iterate/gazedrop-device-acceptance.md` AC-01–AC-18 在正式签名包上完成真机端到端与 30 分钟 soak（crash-buffer/logcat 零 FATAL/ANR、PID 稳定、PSS/fd 曲线、gfxinfo 帧时），签字记录归档；录制 3 分钟真机彩排视频 `g14`。
- 配图：`g05-companion-records-sha256-2464x1054.png`（哈希回执）；`g12-backup-video-frame-3s.png`（实录 66% 帧，1056×704）；可放终端测试计数截图（赛前跑 `./scripts/run-all-checks.sh` 截一张 `g16-gates.png`）。

### P8 · 开源生态与邀请：一个 MIT 仓库，是空间设备协作的协议节点（锚点 2:56–3:00）

- 大字金句：**「让空间设备之间的交接，像对视一样自然，像协议一样可信。」**
- 仓库：`https://github.com/Boulea7/gazedrop-xr`（MIT，公开；含 README 双语、`docs/PROTOCOL.md` 规范、`skills/gazedrop/SKILL.md` Agent 技能、CI、Release 与 macOS 伴侣包）。
- 二次开发入口：协议规范 + 测试向量、MCP 服务、CLI、protobuf、深链、多实例；欢迎开发者复用协议做第二台头显互传、更多接收端与 Agent 适配器。
- 现场邀请：「问答环节可以现场跑 `gazedrop status`、看仓库代码与测试；也欢迎评委用自己的设备出题。」
- 配图：仓库 QR（赛前生成 `docs/roadshow/assets/gazedrop/repo-qr-gazedrop.png`，编码仓库 URL，白底黑码加 `g01` 图标角标）；`g01-brand-inbox-slot.svg`；背景可用 `g02` 低透明度铺底。

---

## 3. 真机演示步骤与失败兜底（设备没反应时怎么办）

### 3.1 现场链路、舞台布局与信号流（赛前全部试通）

```
[PICO Space Pro 主讲佩戴]
   │  USB-C 数据线（同时供电 + ADB）
   ├── adb reverse tcp:9499 tcp:24997  →  Mac 上 gazedrop 头显入口 :24997 → 主伴侣 :9499
   └── scrcpy 镜像（--max-size=1920）   →  场控 Mac 窗口 [H] → HDMI → 会场大屏
[场控 Mac]
   ├── Chrome 全屏 http://127.0.0.1:9499/  （GazeDrop 网页伴侣 [M]，大屏原生可见）
   ├── Preview/Keynote 全屏 8 页 PDF        （幻灯片 [S]）
   ├── scrcpy 窗口全屏                       （头显镜像 [H]）
   └── 兜底目录 docs/roadshow/assets/gazedrop/（g11 视频、g02–g10 帧、g13 图、PDF）
```

- **主链路推荐 USB 隧道**：不依赖会场 Wi-Fi、mDNS 不被拥挤网络/客户端隔离影响；投屏与传输共用一根 USB（ADB 多路复用，scrcpy 与 reverse 可并存）。
- **无线主路径（备选/问答展示）**：头显与 Mac 同一受信局域网，Mac 用 `./scripts/gazedrop-up.sh`（默认 `:9499` 并广播 `_gazedrop._tcp.local.`），头显设备列表选 Mac；赛前在与会场类似的网络下彩排一次。
- 投屏可靠性排序：① scrcpy USB 镜像（本机已装 `/opt/homebrew/bin/scrcpy`、`/opt/homebrew/bin/adb`）；② 看板仓自带空间帧链路 `swift tools/spatial-cast/spatial_cast.swift --size 1280x720 --port 18999`（浏览器 `http://127.0.0.1:18999/` MJPEG）或 `spacepro cast flv-start` / `spacepro cast spatial-shot`；③ PICO 系统原生投屏到会场显示设备；④ 大屏切幻灯片 + 离线帧 + 预录视频。
- 注意：不要在未验证前开启头显飞行模式；USB ADB 与 scrcpy 在飞行模式下通常仍工作，但必须赛前实测。

### 3.2 设备、物料与角色清单（赛前一天备齐）

- [ ] **PICO Space Pro 主力机 1 台**：电量 ≥80% 或全程接 USB-C 供电；PICO OS 6；开发者模式与 USB 调试已由机主开启；`adb devices -l` 可见；已安装**改名合入后的当前候选 APK**（建议正式签名 release；至少与彩排同一 debug 包），启动器可见原创「收件槽」图标。
- [ ] **备用 PICO Space Pro 1 台（强烈建议）**：同版本 APK、同预置文件、同隧道脚本，充好电并完成一次启动验证。
- [ ] **演示 Mac 1 台**（场控机，接大屏）：macOS；已构建 `daemon/bin/gazedropd` 与 `web/dist`（或已解压 `gazedrop-macos-0.1.0-universal.tar.gz` 并跑过 `install.sh`）；Chrome；`adb`、`scrcpy`、`jq`；幻灯片 PDF/PPTX；本套件与 `gazedrop/` 资产目录；仓库离线副本（见 §3.3）。
- [ ] **USB-C 数据线 2 根**（一根主力、一根备用；确认是数据线不是纯充电线）；USB-C 扩展坞/HDMI 转接头按会场接口备齐。
- [ ] **PICO 手柄一对**：电量 ≥80%、已配对、射线正常；备用电池或充电线。
- [ ] **演示文件（预置在头显系统相册/文件管理器）**：
  - `dune-deathvalley-21.3mb.png`（21.3 MB 沙丘公开测试照片，即证据截图同款；来源美国国家公园管理局公开图库 `https://npgallery.nps.gov/AssetDetail/F44FF828-155D-4519-3E8CDA6F43338416`）；
  - `dune-mesquite-40kb.webp`（40.6 KB 梅斯基特沙丘 webp，即 `g02/g03` 预览同款，用于快速链路验证）；
  - 头显「分享摘录」编辑器内预置一段约 300 字中文交接文本，含一行**明显假密钥**（如 `示例令牌 sk-DEMO-仅用于遮盖演示-0000`），彩排确认预览中被遮盖；若该串不触发遮盖，改用测试夹具同款形态并以 P6 幻灯片的脱敏徽章讲点。
- [ ] **Mac 侧**：`~/Downloads/GazeDrop/` 可写（首次保存自动创建）；Preview 可打开 PNG；Finder 可 `⌘⇧G` 到 `~/.gazedrop/inbox/`；关闭通知、屏保、自动更新；Chrome 关闭无关标签。
- [ ] **备份介质**：U 盘一份（8 页 PDF、`gazedrop/` 全部资产含 `g11/g14` 视频、仓库 tarball、本 md 与打印提词卡）；Mac 本地一份。
- [ ] 计时手机/秒表；A5 提词卡打印 2 份；纸笔（副手记录实际时间与异常）。

### 3.3 赛前准备时间表（不计入 3 分钟）

**T-2 日（完整彩排 + 真机验收窗口）**

1. 机主在 Space Pro 上按 `docs/iterate/gazedrop-device-acceptance.md` 跑 AC-01–AC-18 与 30 分钟 soak（代理不代跑 adb/安装；由机主执行并记录），重点：AC-04 四符号跨端一致、AC-05/06 21.3 MB 发送+保存+SHA-256、AC-12 空间标记与注视选择、AC-13 冷启恢复。
2. 用 scrcpy 完整录一条 §1 全脚本真机视频，存 `docs/roadshow/assets/gazedrop/g14-rehearsal-headset-3min.mp4`（1080p、≤500 MB），并抽 3 帧存 `g15-spatial-mark-real.png` 等；这条视频是 L2 兜底，也是路演视频素材。
3. 制作 8 页 deck 并在会场同款比例大屏/投影上检查字号与对比度；导出 PDF。
4. 生成仓库 QR `repo-qr-gazedrop.png`；跑一次门禁截 `g16-gates.png`（可选）。
5. 确认上台 APK 来自改名后的干净分支（全文无第三方专有名称、界面为白色新 UI）；旧包不要装在主力机上。

**T-40 分钟（链路与服务）**

```sh
# 演示 Mac 上的仓库副本（本机开发路径即集成工作树；演示机请提前同步同一提交）
REPO=/Users/ln/Developer/Personal/_wt/gazedrop/integrate   # 若演示机是另一台 Mac，改为 ~/Developer/gazedrop-xr
cd "$REPO"
make build-daemon
(cd web && npm ci && npm run build)          # 若 node_modules 已就绪可跳过 ci

# 主伴侣（终端 A，保持运行）：网页 + API + WS 同端口
./daemon/bin/gazedropd --listen 127.0.0.1:9499 \
  --peer-id roadshow-mac --no-mdns --no-agent-scan \
  --web-dir "$PWD/web/dist"

# 头显专用入口（终端 B，保持运行）
./daemon/bin/gazedropd --listen 127.0.0.1:24997 --peer-forward 127.0.0.1:9499

# 健康检查
curl -sf http://127.0.0.1:9499/api/v1/health && echo
curl -s http://127.0.0.1:9499/api/v1/self | jq .
```

```sh
# 另开终端：确认设备并建立 USB 回环
adb devices -l
SERIAL=<主力头显序列号，勿写入任何文档>
adb -s "$SERIAL" reverse --no-rebind tcp:9499 tcp:24997
adb -s "$SERIAL" shell am start -n dev.gazedrop.xr/.platform.LaunchActivity

# 头显镜像（场控 Mac，彩排时加 --record 录 g14；正式场不加 record）
scrcpy -s "$SERIAL" --no-audio --max-size=1920
```

- 若走 USB 登记脚本备选路径：先 `adb -s "$SERIAL" forward --no-rebind tcp:24998 tcp:9498`，头显打开 GazeDrop 后运行 `./scripts/renew-usb-peer.sh`（每 30 秒登记、断线 5 秒重试；保持终端运行；登记 90 秒到期）。
- 若用打包版伴侣：解压 `gazedrop-macos-0.1.0-universal.tar.gz` → `./install.sh`（或 `./install.sh --launchd`）→ 运行 `~/.gazedrop/current/gazedrop-up.sh`；首次被 Gatekeeper 拦截时右键「打开」或 `xattr -dr com.apple.quarantine "GazeDrop Companion.app"`。日志：`~/Library/Logs/gazedrop-xr/gazedropd.log`。

**T-20 分钟（数据与空间预置）**

1. 戴好头显、擦镜片、调瞳距；完成系统眼动校准（若现场环境光差，提前校准并记住「按名称选择」兜底）。
2. 进入「空间视图 → 空间选设备」，把 Mac 标记在演示 Mac 旁的实际位置（手柄指向 Mac、按 A）；做一次「核对注视位置」；注视标记点确认 dwell 环与 A 选中可用；**标记保留在应用会话内**，若重启应用需重新标记（所以 T-5 不要再杀应用）。
3. 在系统相册/文件管理器确认两个沙丘文件可见、可分享；在 GazeDrop「分享摘录」里预置好文本。
4. Chrome 打开 `http://127.0.0.1:9499/`，语言中文，停在发送页；确认顶部绿点「Mac 工作台 / 本机已连接」；把 Chrome 设为全屏。
5. 用 40 KB webp 快速走一次「头显→Mac→拒绝」空跑（不保存，避免污染收件箱），验证隧道与配对；随后在 Mac 收件箱把测试项拒绝/清理。
6. 大屏依次试 `[S]` PDF P1、`[M]` Chrome、`[H]` scrcpy 三个信号，确认分辨率与切换；用秒表完整走一遍 §1，确认 3 分钟内可到 R10。

**T-5 分钟（复位与待命）**

1. 头显回到 GazeDrop 发送页首屏（不要停在配对/传输中途）；确认语言中文；关闭系统通知与免打扰之外的弹窗；电量/接电确认。
2. Mac 端：Chrome 停 `[M]` 伴侣页但大屏先切 `[S]` P1；Preview 关闭或停在桌面；终端证据窗口最小化；U 盘插好。
3. 副手与主讲对暗号（切屏口令、举牌时机、砍 B 拍手势）；计时就位；主讲戴机在台侧等候。

### 3.4 正式演示步骤卡（与 §1 节拍一一对应）

| 步骤 | 时间 | 主路径操作 | 预期画面 | 等价/降级输入 |
| --- | --- | --- | --- | --- |
| S1 开场 | 0:00–0:15 | 主讲口述钩子；大屏 P1 | P1 封面 + `g02` 主视觉 | — |
| S2 架构 | 0:15–0:34 | 副手切 P2；主讲口述四层 | P2 架构条 | 幻灯片 |
| S3 空间选设备 | 0:34–0:58 | 空间视图→空间选设备；注视 Mac 标记→dwell→A | 空间标记光环/标签、dwell 环、选中态 | 手柄射线点「按名称选择」→选 Mac；凝视+捏合 |
| S4 配对 | 0:58–1:18 | 核对四符号顺序；点「配对码一致」 | 两端同四码；成功音效/轻震；Mac 绿点已连接 | 手柄/凝视点按钮；符号不符则取消重配（绝不确认） |
| S5 选文件发送 | 1:18–1:42 | 选择文件→21.3MB 沙丘→预览→点带名发送 | 字节进度→已送达 | 系统分享入口（相册分享→GazeDrop）；手柄操作选择器 |
| S6 Mac 同意保存 | 1:42–2:12 | 副手在 Mac 收件箱核对→确认保存→Preview 打开→传输记录 | 文件落盘、照片打开、「SHA-256 已核对」；头显「对方已保存」 | 打包版下载目录不同则按实际路径打开；Finder ⌘⇧G |
| S7 摘录（B 拍） | 2:12–2:34 | 头显分享摘录→预览遮盖→发送；Mac 保存摘录 | 文本卡遮盖预览、保存成功 | 时间紧砍此拍，用 P6 `g08` 讲 |
| S8 生态 | 2:34–2:48 | 切 P6；可选终端 `gazedrop status` | MCP 六工具 + 胶囊卡 | 副手操作终端 |
| S9 证据 | 2:48–2:56 | 切 P7 | 测试计数/CI/哈希证据 | — |
| S10 收尾 | 2:56–3:00 | 切 P8；金句；致意 | 仓库 QR + 地址 | 进入 Q&A |

### 3.5 失败兜底总矩阵（任一异常 10 秒内进入处置；先保演示不中断）

**通用原则**：主讲先用一句话稳住节奏（例如「现场网络有点波动，正好展示我们的 USB 回环降级路径」），副手在台下 10 秒内处置；**不在台上反复摘戴头显、不沉默调试超过 10 秒**。所有反馈音/触觉均有异常兜底，不影响主流程。

| # | 症状 | 0–10 秒处置（台上可见） | 降级路径 | 配套话术 |
| --- | --- | --- | --- | --- |
| G1 | 头显亮着但 GazeDrop 无响应/卡死/黑屏于应用内 | 副手在 Mac 执行：`adb -s $SERIAL shell am force-stop dev.gazedrop.xr` 再 `adb -s $SERIAL shell am start -n dev.gazedrop.xr/.platform.LaunchActivity`；主讲等待重启（约 10–20 秒） | 重启后从 S4 配对或 S5 继续；Mac 侧待决文件 24h 保留；两次异常→切 `g14` 视频 | 「应用现场重启，待决请求在 Mac 侧保留 24 小时，我们从配对继续。」 |
| G2 | 头显整机没反应/黑屏/不亮 | 见 §3.6 专项 L0–L2 | 电源唤醒→强制重启→备用机→预录视频 | 见 §3.6 标准口径 |
| G3 | 设备列表为空/扫不到 Mac | 副手查 `curl -sf 127.0.0.1:9499/api/v1/health` 与 `gazedrop status`；查终端 A/B 是否存活、`adb devices`；重跑 `adb reverse` | 主路径切 USB 隧道（本就推荐）；或运行 `renew-usb-peer.sh`；已记住设备仍渲染行，可用 `gazedrop://beam?peer=...&host=127.0.0.1&port=...` 深链 | 「发现走的是局域网广播，现场网络隔离时我们用授权 USB 隧道，地址固定、不出连线。」 |
| G4 | Mac 伴侣网页打不开/端口无响应 | 运行 `./scripts/gazedrop-up.sh`（已在运行会报 already running 并返回健康；不健康则看 `~/Library/Logs/gazedrop-xr/gazedropd.log` 尾部）；或双击 `GazeDrop Companion.app` | 重启守护进程（网页/API 同端口）；待决与记录在状态目录保留；大屏先切 P2/P7 口述 | 「伴侣服务重启只要几秒，状态在本地目录。」 |
| G5 | 两端四符号不一致/顺序不同 | 立即点「取消」，不要点一致；重新发起配对；确认两端为同一干净构建 | 重启头显应用与 Mac 守护后重配；仍不一致则跳过现场配对，切 `g07/g09` 幻灯片讲契约，直播改放 `g11` 视频片段 | 「符号不一致时协议要求人工拒绝——这正是配对门的意义，我们重新配对。」 |
| G6 | 点「配对码一致」后发送按钮无设备名/会话失效 | 配对 TTL 到期或握手未完成；重新配对（赛前不要过早配对后久等） | 用「记住本机连接」后从设备列表重选并重新核对；USB 隧道重连 | （自然重配，不解释过多） |
| G7 | 传输进度不动/长时间 PREPARING | 看是否网络切换；副手查隧道与日志；主讲点取消（AC-15 取消立即终止并回可重试态） | 换 40 KB webp 先证链路；重连 `adb reverse`；换 USB 口/线；用 21.3 MB 重试 | 「传输可以随时取消，状态回到可重试——我们换一个小文件先验证链路。」 |
| G8 | Mac 收件箱不出现请求 | 确认 Chrome 在收件箱页且顶部绿点；刷新页面；查 WS 是否断（刷新即重连） | 重启 Mac 伴侣（24h 内待收恢复）；用 `gazedrop inbox --pending` CLI 核对 | 「网页收件箱刷新一下，事件流会重连。」 |
| G9 | 保存后找不到文件 | Finder `⌘⇧G` 输入 `~/Downloads/GazeDrop`；打包版查 `~/Library/Application Support/GazeDrop/downloads`；Spotlight 搜文件名 | 用传输记录里的文件名定位；CLI `gazedrop inbox` 看状态 | （副手直接操作，主讲继续口述哈希机制） |
| G10 | SHA-256 校验失败/文件打不开 | 不展示该文件结论；立即改用预置 40 KB webp 或 `g11` 实录证据 | 完整性机制本身拦截了坏文件；记录日志赛后查 | 「校验没有通过的文件不会被当作成功——这就是哈希门在工作；我们换已验证样本。」 |
| G11 | 眼动无 dwell/注视选不中/权限弹窗 | 重新戴好、擦镜片、调瞳距；按系统提示完成校准；权限弹窗选允许或拒绝均可 | 直接「按名称选择」+ 手柄射线；这是设计内降级，主动讲成无障碍亮点 | 「眼动受佩戴和环境光影响，我们从第一天就提供名称与手柄等价路径。」 |
| G12 | 手柄断连/无射线/扳机无效 | 按 Home 唤醒；查电量；副手递备用手柄（赛前配对） | 头显内凝视+捏合点按；所有控件是标准 Compose `clickable`，与手柄同一点击链 | 「手柄是多条输入通道之一。」 |
| G13 | 大屏无 scrcpy 画面/投屏卡顿 | 重插 USB；重启 scrcpy（降 `--max-size=1280`）；换 `spatial_cast.swift` MJPEG 或 `spacepro cast`；切 PICO 原生投屏 | 大屏切 `[M]` Mac 伴侣（Mac 屏幕本就是投影源，R6 主证据不受影响）；再不行切 `[S]` 幻灯片+`g13` | 「头显镜像链路波动，接收端画面在 Mac 上是原生大屏，闭环不受影响。」 |
| G14 | 大屏完全无信号/投影切换失败 | 副手检查 HDMI/扩展坞/会场输入源；把 Mac 直接接投影；用会场投屏器 | 大屏放 P1–P8 PDF 轮播；主讲继续戴机操作，评委可围看场控 Mac 副屏或头显透视 | 「我们先用幻灯片和真实截图推进，真机操作不停。」 |
| G15 | 现场 Wi-Fi 不可用/拥挤/有客户端隔离 | 无需处置：主链路本就走 USB 回环；产品无云端依赖 | 全程 USB；问答时说明 mDNS 同网与加密隧道两种部署 | 「这个产品不依赖互联网，现场断网反而是它的常态。」 |
| G16 | 时间落后/开场延误/限时收紧 | 计时举牌；按 §3.7 砍单 | 150/120/90 秒三档；保「空间选择→配对→文件同意闭环→生态一句→收尾」 | — |

### 3.6 「设备没反应」专项处置（任务点名场景；目标 90 秒内让评委重新看到内容）

**L0 · 30 秒自检（主讲 + 副手）**

1. 按头显电源键看是否点亮/有休眠画面；确认头带 proximity 传感器未被遮挡（摘下即息屏，重新戴好即亮）。
2. 副手看 Mac 上 `adb devices` 是否列出设备、scrcpy 是否还在；`curl` 健康检查伴侣。
3. 头显亮但应用无响应 → 走 G1（`am force-stop` + `am start`，10–20 秒）。
4. 头显停在启动器 → 应用库点「GazeDrop」，或副手 `adb shell am start -n dev.gazedrop.xr/.platform.LaunchActivity`。

**L1 · 头显整机无响应（60–90 秒）**

1. 长按电源键 10–15 秒强制关机再开机（PICO OS 重启通常 1–2 分钟）；**副手同时把大屏切到 P2/P6/P7 幻灯片并轮播 `g02–g09` 帧**，主讲用口述继续讲架构、安全契约与开源生态，不停场。
2. 重启恢复后：重新启动 GazeDrop；重跑 `adb reverse`（必要时重启两个 gazedropd 入口）；空间标记需重新 A 标记；从 S4 配对或 S5 继续；时间不够走 §3.7 压缩版。
3. 主力机仍异常 → **立即换备用 Space Pro**（T-2 已装同 APK、预置同文件），场务 30 秒内递机；scrcpy 切到备用序列号；从 S3 或 S4 继续。

**L2 · 双机均不可用或现场无法恢复（0 秒切换，不等待）**

启动三级兜底物料包（Mac 本地 + U 盘双份，全部离线可开）：

1. **Tier B 视频**：大屏播放赛前用 scrcpy 在同一台 Space Pro 录制的 3 分钟真机实录 `g14-rehearsal-headset-3min.mp4`，主讲按 §1 脚本同步口述；**明确告知评委「这是赛前在同一台设备上的彩排实录」，不冒充实时直播**。若 `g14` 尚未录制（未完成真机窗口），则播放已入库的真实协议实录 `g11-real-transfer-7s6-backup.mp4`（7.625 秒、1056×704，桌面伴侣回环传 14.9 MB 的真实送达与 SHA-256 回执）+ `g12` 帧，并说明它证明协议闭环、头显画面以 `g02/g03` 真机截图与现场问答补演为准。
2. **Tier C 静态证据**：8 页 deck PDF/PPTX；`g01–g10、g13` 全部图片（真机帧、当前界面帧、契约图、示意图）；`g16-gates.png` 测试门禁截图；仓库离线 tarball/本地克隆（可现场 `git log`、打开 `README.md`、`docs/PROTOCOL.md`）。
3. **标准话术**：「现场设备遇到硬件级问题，我们不赌运气。这是赛前在同一台 Space Pro 上录制的完整实录，加上仓库里可复现的协议、测试和全部证据；设备恢复后，我们非常乐意在问答环节为各位现场再传一张照片、跑一次四符号配对。」

**兜底包清单（赛前在演示 Mac 建 `roadshow-backup-gazedrop/`）**：`gazedrop-live-3min.mp4`（= `g14`）、`g11-real-transfer-7s6-backup.mp4`、`slides-gazedrop-tech.pdf/.pptx`、`assets/gazedrop/g01–g13`、`repo/gazedrop-xr/`（`git clone` 或 tarball，含 LICENSE/README/docs）、本文件 `gazedrop-xr-tech.md` 与打印件、`g16-gates.png`、`repo-qr-gazedrop.png`。

### 3.7 时间压缩预案（现场限时收紧或开场延误）

| 可用时长 | 保留 | 可砍/合并 |
| --- | --- | --- |
| 180 秒（标准） | §1 全部 R1–R10，含 R7 摘录 B 拍 | — |
| 150 秒 | R1 压到 12 秒；R2 只留架构一句；R3 空间选择 20 秒（名称兜底随时切）；R4 配对 15 秒；R5+R6 合并 45 秒（发送→Mac 同意→哈希）；R8 生态 12 秒；R9+R10 合并 12 秒 | R7 现场摘录（改 P6 一帧带过）、P4 符号池闪切、终端命令 |
| 120 秒 | P1+痛点 10s → P2 架构 10s → 空间注视选择 18s（失败即名称）→ 配对 12s → 文件发送+Mac 同意+哈希回执 40s → P6 MCP 生态 15s → P7/P8 证据与收尾 15s | 摘录拍、Preview 打开照片（改切 `g05` 记录帧）、测试计数详列（只说「四百多个测试全绿」） |
| 90 秒（极端） | 空间选择 15s + 配对 10s + 发照片→Mac 保存→哈希 35s + 开源/MCP 一句 15s + 金句 5s；全程头显/Mac 直播，幻灯片只留 P1/P8 | 所有切屏讲解，证据用 `g05/g09` 单帧 |

### 3.8 演示红线（任何兜底都不得突破）

1. 台上调试单次不超过 10 秒；异常先切兜底信号/物料，不在评委面前排障。
2. 只使用 `g01–g16` 干净素材与当前改名构建；不出现、不播放、不链接任何含第三方作品专有名称的旧海报/旧视频/旧 APK/旧 Release。
3. 证据口径分层：合成夹具帧不说是真机截图；`g11` 是桌面回环实录不说是头显实录；`g13` 是示意图；`g14` 是彩排实录不说是直播。
4. T12 真机 30 分钟 soak 与正式签名验收未签字前，不口头宣称「已通过 30 分钟真机稳定性」；可说「代码门禁全绿 + 真实传输证据 + 真机验收已排期/已完成（以记录为准）」。
5. 路演主线不实时依赖 OptiScan 的 VLM 后端（模型/网络不确定），不现场演示真实 Agent 派发写操作；MCP 只做只读 `status/peers` 或幻灯片讲解。
6. 演示文件只用公有领域/自有测试素材；截图与终端不出现真实序列号、局域网 IP、Token、真实姓名；假密钥必须明显是假的。
7. 四符号不一致时绝不点「配对码一致」；同意/拒绝是真实操作，不演「自动保存」。
8. 不提交、不填写任何赛事表单（本套件只备料）；Vibe Lab 提交与账号实名由用户本人完成。

---

## 4. 评委 10 个刁钻问题与回答（技术与生态线）

### Q1（证据真实性 / 现场崩溃）你们的截图和那段视频，到底是头显真机录的还是电脑渲染的？现场演示要是崩了怎么办？

**答**：我们把证据分三层，欢迎逐项复核。第一层是真机证据：`g02` 是 PICO Space Pro 上 GazeDrop 发送页的真机截屏（2480×1520）；README 内嵌的 7.6 秒公开实录（我们已存为 `g11`）记录 14.9 MB 文件在两个隔离伴侣间传输、进度、送达、接收保存与 SHA-256 一致，落盘文件与源文件哈希相同。第二层是当前版本界面帧 `g06–g10`：它们由无头 Chromium 驱动真实的 Vite/React 应用、接合成夹具 API 生成（T48 记录在案），用来展示最新的收件箱 Bundle 卡和 16 符号契约，数据是假的、界面是真的。第三层就是今天现场：同一构建的真机实时操作。兜底有三级：应用无响应时副手用 `adb am force-stop/start`  10–20 秒重启，Mac 侧待决文件 24 小时保留；整机异常走强制重启或备用机；双机不可用就播放赛前在同一台 Space Pro 上用 scrcpy 录制的 3 分钟彩排实录 `g14` 和全套离线帧，我们会明确说这是彩排实录。赛后 T12 验收清单（AC-01–18、30 分钟 soak）的记录也会公开在仓库 docs。

### Q2（独有性 / 存在理由）AirDrop、微信文件传输助手、网盘都能传文件，去掉眼动和空间标记，GazeDrop 还剩什么？为什么必须戴头显？

**答**：三个不可替代的点。第一，场景在 MR 工作流的「最后一米」：头显里的截图、相册照片、系统分享菜单是内容的源头，GazeDrop 作为原生 Spatial Compose 应用接进系统分享，而接收方是房间里一个真实位置的设备——我们用 Space Pro 的眼动追踪和空间锚定，把「在列表里找设备」变成「看向那台 Mac、dwell、按 A」，这是平面设备给不了的交互，也是创新分的核心。第二，信任模型不同：零账号、零云、零第三方服务器，临时 X25519 配对加四符号人机核对，接收方对每个文件独立同意，SHA-256 回执可验证——解决的是「谁发的、文件完不完整、我要不要存」。第三，它是协议节点而不只是 App：六个 MCP 工具和 Agent 上下文胶囊让跨机 Agent 接力任务状态。当然，眼动不是唯一路径：位置不可用或权限被拒时「按名称选择」加手柄/系统分享是完整等价闭环，这是我们刻意做的无障碍与可靠性设计；但去掉空间能力后产品会退化成一个不错的局域网传文件工具，而我们今天展示的正是空间能力带来的增量。

### Q3（安全 / 加密）PROTOCOL 里写明传输用 HTTP，公共 Wi-Fi 上文件岂不是明文？四个符号真能防中间人吗？

**答**：我们把威胁模型写在协议第 10 节，不夸大。协议 v1 的信任边界是「同一受信局域网或已授权隧道」：配对阶段两端用临时 X25519 ECDH 协商，四符号 Cyber-Sigil 是从共享秘密按规范公式派生的核对印记，16 符号池有 Go/Android/Web 同一契约和 RFC 7748 测试向量；用户核对符号的形状与顺序，本质是核对配对指纹，能发现配对到错误设备或主动冒充。文件完整性由 SHA-256 保证，连接前校验私有目标地址并在传输期固定地址。但 HTTP 本身不提供链路机密性，所以现场我们优先用 USB ADB reverse 回环——流量在数据线和本机回环里；无线场景要求同一受信网络，跨网则走已加密隧道（如 WireGuard/Tailscale，本生态工具链有现成引导）。我们不会在路演里说自己是端到端加密；会话 token 与协议结构已为后续 TLS/Noise 传输层预留。把边界讲清楚，比把「配对码」说成「加密」更对评委负责。

### Q4（同意门 / 滥用）局域网里有人恶意配对，能不能自动给头显推文件、弹骚扰？Agent 会不会自己批准收件？

**答**：不能自动接收。所有文件、文字摘录、上下文胶囊都进入收件箱待决，必须接收方显式点「接受并保存」或「拒绝」；拒绝可填原因且不落盘。配对必须双方现场核对四符号并由发送端点确认，配对有 TTL，「记住本机连接」只记住地址，下次发送仍要重新配对。MCP 工具契约里 `gazedrop_approve_dispatch` 明确标注 `[Write — requires explicit user approval]`，Agent 没有自行批准的路径；胶囊派发给 Claude Code/Codex 等目标也是批准之后的动作并带回执。隐私上 mDNS 身份卡只广播 peer_id、显示名、设备类型、活跃 Agent 与仓库分支这类安全在场信息，不含文件内容。同意不变量有专门的 `consent_test.go` 等测试覆盖（Go 侧 259 个用例、Android 133 个测试），T12 的 AC-07 还专门验拒绝路径。

### Q5（开源 / AI 拼装）这么多代码和 MCP，多少是你们自己写的？是不是 AI 生成的拼装？MIT 开源对比赛意味着什么？

**答**：四层都是我们自研并公开在 GitHub 的：Android 端是 Kotlin + PICO Spatial Compose 原生实现（38 个测试类、133 个 JVM 测试）；网页伴侣是 React + TypeScript（9 个测试文件、81 个 vitest 用例）；守护进程、CLI 与 MCP 是 Go（10 个包、259 个 `-race` 测试用例，交叉编译 darwin/linux 三个目标）；协议是 protobuf + 470 行规范文档，含握手公式、16 符号契约、胶囊 Schema、安全不变量和测试向量。另有 43 个 Python 工具测试和 333 文件零泄漏审计。AI 是开发工具（`vibelab.yaml` 如实声明 AI 辅助工具链），但架构决策、协议设计、安全模型、空间交互和多区合流门禁由团队完成，T48 记录了六个分区的契约接缝与全绿结果。MIT 的直接意义是评委和任何开发者可以 clone 后按 README 一条 `make build-daemon` + `npm run build` 复现，协议、MCP、CLI、深链、多实例都是扩展点——这正对应赛规「开源、可被其他开发者二次开发有额外加分」。我们也如实说明：光鉴 OptiScan 的视觉分析依赖本地或配置的 VLM 后端，不是离线必选链路。

### Q6（Agent 胶囊 / 密钥泄露）胶囊要打包仓库 diff 和会话摘要再发给另一台设备上的 Agent，会不会把代码和密钥泄出去？脱敏谁保证？

**答**：胶囊 Schema 1.0 把脱敏做成强制双端工序。发送侧打包时执行密钥形态正则脱敏和敏感文件过滤（凭据、`.env` 类文件不进胶囊）；接收侧渲染前再做一次二次脱敏。收件卡上直接显示命中徽章和脱敏报告编号——你们在 P6 看到的真实界面帧里，一张 Bundle 卡就标着「密钥命中 · 2」「个人信息命中 · 1」「接收端已二次脱敏」，并列出改动文件清单。文字摘录在预览阶段就遮盖疑似密钥，且上限 4 KiB；胶囊文件以 `0600` 权限写入收件目录。派发目标由接收方批准后选择，`gazedrop_approve_dispatch` 要显式人工确认，派发有状态回执（pending/saved/dispatched/rejected）。今天演示和截图用的是公开 gazedrop-xr 仓库自身的分支元数据与合成夹具，不含任何真实账号、Cookie 或密钥；仓内 `zero-leak-audit.py` 扫 333 个文件零命中，我们也把「不硬编码序列号/IP/Token」作为提交门禁。

### Q7（多窗口 / 空间规范）赛规说多窗口是基本要求。你们主界面看起来就是一块平面面板加一个网页，这算真正的空间应用吗？

**答**：我们是按 PICO Spatial 原生形态设计的，`vibelab.yaml` 声明了三个空间容器：`GazeDropRadarDeck` 是主操作平面（发送/收件箱/传输记录）；`GazeDropCapsuleWindow` 是独立的胶囊审阅副窗，可以和主窗同屏并排看上下文 Bundle 的摘要、改动文件与 diff；`GazeDropRelayStage` 是 mixed 风格的全景 Stage，承载对视舞台与光束/空间标记。技术栈是 Kotlin + PICO Spatial Compose BOM 6.3.4 原生，不是 WebView 套壳——Mac 上的 React 网页是对等的桌面伴侣，通过同一 protobuf/HTTP 协议与头显通信，这恰好覆盖「头显 ↔ 电脑」的真实双端场景。空间交互还有眼动 dwell 环、手柄 A 标记真实落点、空间标签与方位音效/触觉。我们刻意让传输主流程保持单焦点、大字号、浅色 Cloud Crystal 风格，因为「选文件—核对—同意」需要低认知负担；多窗口用在真正需要并排审阅的胶囊场景，而不是为了凑窗口数量。现场如果时间允许，问答环节可以打开 CapsuleWindow 给各位看双窗协同。

### Q8（稳定性 / 完成度）30 分钟无崩溃是准入红线。你们真机 soak 数据呢？帧率、内存、ANR？

**答**：我给各位精确的状态，不预填数据。代码级门禁在 12 月 4 日晚的集成 head 全绿：Go `-race` 10 包、Android 133 测试 0 失败且 lint/构建/签名链成功、Web 81 用例、CI 三作业；真实传输有公开视频和 SHA-256 证据。但正式签名包在 Space Pro 上的 AC-01–AC-18 端到端与 30 分钟 soak（`crash-buffer`/logcat 无 FATAL EXCEPTION 与 ANR、PID 不变化、PSS 与 fd 曲线、gfxinfo 帧时）按 T12 验收清单排在 12 月真机窗口（12-04 至 12-18 的周末）由机主执行，记录模板在 `docs/iterate/gazedrop-device-acceptance.md`，结果会签字归档；我们计划把采样曲线和结论带进决赛。今天的 3 分钟真机流程本身就是一次公开的端到端验证，而且我们准备了应用级重启、备用机和彩排视频三级兜底。对评委来说，一个把「哪些证据已拿到、哪些待真机窗口执行」写得清清楚楚的团队，比口头保证「完全稳定」更可核查。

### Q9（现场网络）决赛现场几百支队伍、Wi-Fi 拥挤，mDNS 发现和传输会不会翻车？

**答**：我们的主演示链路刻意不依赖会场 Wi-Fi：Mac 与头显之间走 USB-C 数据线的 ADB reverse 回环（Mac 上 9499 主伴侣加 24997 头显入口 `--peer-forward`，头显侧 `adb reverse tcp:9499 tcp:24997`），投屏走 scrcpy USB，传输和镜像共用一根线。仓库还提供 `scripts/renew-usb-peer.sh`：每 30 秒向 Mac 登记同一头显、短暂断线每 5 秒重试、遇到另一台设备立即停止、连续四次失败退出、登记 90 秒到期。mDNS 同局域网发现是产品的无线主路径（`_gazedrop._tcp.local.` 带 TXT 身份卡），我们会在与会场类似的拥挤网络彩排；即使发现失败，离线但已记住的设备仍渲染行，还能用 `gazedrop://beam` 深链直接指定 host/port。整个产品没有任何云端依赖，现场断网对核心闭环无影响——这一点我们在彩排时会故意关一次 Wi-Fi 验证给团队自己看。

### Q10（价值 / 可持续 / 合规）这是开发者向工具，普通用户为什么戴头显用？赛后怎么持续？你们早期素材有风格化命名，参赛合规怎么处理？

**答**：价值分两层。普通用户场景非常具体：在 PICO 里截图或在相册看到一张照片，系统分享菜单选 GazeDrop，发给旁边的 Mac，Mac 上核对后保存到下载目录——默认中文、一键英文、零注册、零权限滥用（眼动权限按需申请且可拒绝）。开发者场景是多机协作和 Agent 接力：上下文胶囊 + MCP 让 Claude Code/Codex 等会话在头显、Mac、另一台头显之间交接任务状态。赛后路线：完成 T12 真机验收后发干净品牌 v0.2 Release 与重建素材；Vibe Lab/PICO Store 上架材料（`vibelab.yaml`、1024 图标、2560×1440 海报规格、arm64/16KB 对齐）已备；macOS 伴侣 universal2 包已通过隔离安装与双实例回环验证（`PACKAGING VERIFY OK`），再补 Apple 签名公证；协议与 MCP 文档社区化，下一步做双头显互传（AC-17）。合规上我们做了彻底的原创化：产品名 GazeDrop、原创「收件槽」三层图标（启动器底板/文件/槽面分层 + 距离场）、原创符号契约与界面；我们维护了一份逐文件的 IP 改名映射与扫净验收命令，参赛和路演只使用改名后的白色新界面资产——也就是本套件 `g01–g16` 这一套；早期含风格化命名的海报、展示视频和旧 Release 资产不上台、不链接、不引用。MIT 许可只覆盖我们自有代码，不授权任何第三方商标或素材。

---

## 5. 评分六维 → 本套件证据与节拍映射

| 维度（权重） | 本套件主打节拍 | 可核查证据 |
| --- | --- | --- |
| 创新（25） | 0:34–1:18 注视空间选设备 + 四符号 Cyber-Sigil 配对；2:34–2:48 MCP/Agent 胶囊生态 | `g13` 四步图、`g09` 16 符号契约、`g07` 配对页；`docs/PROTOCOL.md` §3/§5/§9 与 Appendix A 测试向量；`vibelab.yaml` 三空间容器与 eye_tracking 特性 |
| 功能设计（25） | 1:18–2:34 文件闭环 + 摘录脱敏；P5 九拍闭环 | `g02/g03` 真机发送/预览、`g04` 字节进度、`g08` 三类收件卡、`g05` 哈希记录、`g11/g12` 真实视频；README 操作五步法；AC-05/06/08/10 |
| 界面视觉（15） | 全程白色克制 UI、原创图标与符号色彩系统；P1/P4/P5 截图 | `g01` SVG 图标与 `brand/README.md` 三层导出；`g09` 色值契约；Cloud Crystal 风格大字号；彩排大屏字号检查 |
| 交互体验（15） | 眼动 dwell + 手柄 A 标记/确认；名称/射线/捏合降级；系统分享；克制音效触觉 | §1 R3/R4、§3.4 S3/S4；AC-02/09/12/18；`vibelab.yaml` features；T13 140ms dwell、T32 空间标记 |
| 完成度（10） | 2:48–2:56 门禁计数 + CI + 打包验证 + T12 计划；§3 兜底体系 | T48 §8.3 计数；`.github/workflows/ci.yml`；`gazedrop-review-notes.md`（`PACKAGING VERIFY OK`）；133+259+81+43 测试；零泄漏 333 文件 |
| 路演表现（10） | 180 秒逐秒脚本 + 连贯讲稿 + A5 卡；8 页 deck；10 问；三级兜底 | 本文件 §1–§4；彩排签字表 §7；`g14` 彩排视频（赛前录） |
| 硬门槛 | 可安装启动退出、核心功能真实、30 分钟无崩溃、无侵权/隐私风险、多窗口 | T12 AC-01/16 待真机签字；三容器满足多窗口；IP 扫净与干净素材；零泄漏审计；隐私口径（零账号、本地协议、脱敏） |
| 开源加分 | MIT + 清晰构建指南 + 协议规范 + MCP/CLI/深链扩展点 | `LICENSE`、README 双语构建段、PROTOCOL、`skills/gazedrop/SKILL.md`、CI、Release 与 macOS 包 |

---

## 6. 配图与物料路径总表（2026-12-05 已逐一核对存在）

套件资产目录（看板仓内，随路演材料提交）：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/gazedrop/`

| 套件路径（相对看板仓根） | 规格/内容 | 来源（集成仓绝对路径） | 证据性质 | 用于幻灯片 |
| --- | --- | --- | --- | --- |
| `docs/roadshow/assets/gazedrop/g01-brand-inbox-slot.svg` | 原创收件槽图标 SVG | `/Users/ln/Developer/Personal/_wt/gazedrop/integrate/brand/gazedrop.svg` | 原创品牌源文件（MIT） | P1/P6/P8 |
| `docs/roadshow/assets/gazedrop/g02-headset-send-page-2480x1520.png` | 真机头显发送页「文件投送」、沙丘 webp 预览、附近设备、「空间视图」 | `…/integrate/docs/media/paired-file-headset.png` | **真机截屏** | P1/P3/P8 |
| `docs/roadshow/assets/gazedrop/g03-headset-file-preview-2480x1520.png` | 头显文件预览页 | `…/integrate/docs/media/file-preview-headset.png` | 真机界面截图 | P5（备用） |
| `docs/roadshow/assets/gazedrop/g04-transfer-byte-progress-1280x780.png` | 21.3 MB 沙丘 34%（7.4/21.3 MB）字节进度 | `…/integrate/docs/media/transfer-progress.png` | 真实传输截图（旧瞄准图标构建） | P2/P5 |
| `docs/roadshow/assets/gazedrop/g05-companion-records-sha256-2464x1054.png` | 传输记录：沙丘共享-1204.webp 来自 PICO Space Pro · 41.6 KB · 已接收/SHA-256 已核对 | `…/integrate/docs/media/paired-file-companion.png` | 真实传输记录截图 | P5/P7 |
| `docs/roadshow/assets/gazedrop/g06-web-nearby-devices-1280x900.png` | 网页伴侣发送首页/附近设备 | `…/integrate/docs/iterate/shots/01-send-home-zh-1280.png` | 当前前端真实渲染 + 合成夹具 | P2/P6（备用） |
| `docs/roadshow/assets/gazedrop/g07-pairing-four-sigils-1280x900.png` | 配对核对页 + 黄金四码 + 配对码一致 | `…/integrate/docs/iterate/shots/05-pairing-symbols-zh-1280.png` | 当前前端真实渲染 + 合成夹具 | P4 |
| `docs/roadshow/assets/gazedrop/g08-inbox-consent-cards-1280x1718.png` | 收件箱三卡：Agent Bundle（脱敏徽章）/照片/文本摘录 | `…/integrate/docs/iterate/shots/02-inbox-zh-1280.png` | 当前前端真实渲染 + 合成夹具 | P5/P6 |
| `docs/roadshow/assets/gazedrop/g09-sigil-pool-16-1280x917.png` | 16 符号池契约表（名称/字形/色值/黄金四码） | `…/integrate/docs/iterate/shots/06-symbol-pool-16-1280.png` | 契约规格图（T16/T17 同源） | P4 |
| `docs/roadshow/assets/gazedrop/g10-inbox-english-1280x1746.png` | 英文收件箱 | `…/integrate/docs/iterate/shots/03-inbox-en-1280.png` | 当前前端真实渲染 + 合成夹具 | 问答/外籍评委备用 |
| `docs/roadshow/assets/gazedrop/g11-real-transfer-7s6-backup.mp4` | 7.625 秒、1056×704 真实传输实录（14.9 MB zip，桌面双伴侣回环，送达+保存+哈希） | 来源为 README 内嵌 GitHub user-attachment 视频，已由并行备料下载入资产目录 | **真实实录视频**（桌面回环，非头显） | P7/兜底 Tier B |
| `docs/roadshow/assets/gazedrop/g12-backup-video-frame-3s.png` | g11 第 3 秒帧：66%（10/14.9 MB） | g11 抽帧 | 真实视频帧 | P7 |
| `docs/roadshow/assets/gazedrop/g13-gaze-spatial-flow.svg` / `.png`（1920×1104） | 注视选设备四步链路 + 主/降级路径原创示意图 | 本套件原创（依据 README 与 T12 AC-02/AC-12 绘制） | 原创示意图 | P3 |
| `docs/roadshow/assets/gazedrop/g14-rehearsal-headset-3min.mp4` | **赛前待录**：scrcpy 录制的 §1 全脚本真机 3 分钟 | 录制命令见 §3.3 | 彩排真机实录（L2 主备份） | 兜底/路演视频 |
| `docs/roadshow/assets/gazedrop/g15-spatial-mark-real.png` | **赛前待拍**：真机空间标记/注视选择帧 | `adb shell screencap` 或 scrcpy 截帧 | 真机证据 | P3 替换图 |
| `docs/roadshow/assets/gazedrop/repo-qr-gazedrop.png` | **赛前生成**：编码 `https://github.com/Boulea7/gazedrop-xr` | 任意 QR 生成器 + `g01` 角标 | 物料 | P8 |
| `docs/roadshow/assets/gazedrop/g16-gates.png` | **可选**：`./scripts/run-all-checks.sh` 全绿终端截图 | 集成仓根运行 | 工程证据 | P7 |

- 看板仓另有金陀螺申报副本三张（内容与 g02/g04/g05 同源）：`docs/submission/jty-2026/assets/gazedrop-1-file-send.png`、`gazedrop-2-transfer-progress.png`、`gazedrop-3-transfer-records.png`（申报包 `docs/submission/jty-2026/gazedrop-xr.md` 已逐张目视核验）。
- 禁用素材（不得进入 deck/备份/投屏）：集成仓 `docs/media/gazedrop-xr-poster.png`、`gazedrop-xr-locked-poster.png`、`gazedrop-xr-preview.webp`、`android/assets/banner-*.png`、Release v0.1.0 旧 APK/banner/showcase——均为改名前含旧主题烤字的历史资产；合规映射见 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/IP_RENAME_MAP.md` 第 3.2 节。

---

## 7. 彩排与当天验收签字表

### 7.1 路演前 48 小时（T-2）

- [ ] T12 真机 AC-01–AC-18 至少主链路项通过并记录；30 分钟 soak 完成或明确遗留项与期限。
- [ ] 上台 APK 为改名后干净构建；机上应用内中英文案无第三方专有名称；图标为收件槽。
- [ ] §1 全脚本完整彩排 ≥3 遍并计时（目标 175 秒内留余量）；每遍记录 R3 注视选择成功率与耗时。
- [ ] 录成 `g14` 3 分钟真机视频；抽帧 `g15`；视频在演示 Mac 与 U 盘各一份且离线可播。
- [ ] 8 页 deck 在会场比例屏幕检查；PDF/PPTX 双份；QR 可扫；所有图片路径在 deck 内嵌入（不依赖外链）。
- [ ] 兜底包 `roadshow-backup-gazedrop/` 双介质就位；`g11` 视频可正常播放。
- [ ] 两个沙丘文件在头显系统相册可见；摘录预置文本的假密钥遮盖效果已确认。
- [ ] 备用头显同版本、同文件、同隧道验证一次。

### 7.2 当天开场前 30 分钟

- [ ] `adb devices` 见主力机；USB 线/扩展坞/HDMI 通路确认；scrcpy 出画。
- [ ] 终端 A/B 守护进程健康；`/api/v1/health` 返回；Chrome 伴侣页绿点。
- [ ] `adb reverse` 建立；头显启动 GazeDrop 到发送页。
- [ ] 空间标记已落位、眼动校准有效、dwell+A 成功一次（随后复位到发送首屏）。
- [ ] 大屏三信号 `[S]/[M]/[H]` 切换试通；音量/亮度/镜片/瞳距。
- [ ] Mac 通知/屏保/更新关闭；Preview 与 Finder 路径确认；U 盘插入。
- [ ] 提词卡、计时牌、纸笔、备用手柄/电池/线材就位；角色与暗号对齐。

### 7.3 问答环节可现场调用的证据动作（30 秒内）

1. 终端：`curl -s http://127.0.0.1:9499/api/v1/self | jq .`（peer-id、版本、能力）。
2. 终端：`gazedrop status` / `gazedrop peers`（若 CLI 已链接 PATH）。
3. 浏览器：打开仓库本地副本 `README.md` 与 `docs/PROTOCOL.md`（或 GitHub 页，若网络可信）。
4. 大屏：播放 `g11` 7.6 秒实录或展示 `g09` 符号契约、`g08` 收件卡。
5. 若设备仍在状态：现场再发一张 40 KB webp 并走同意闭环（问答时间允许时）。

---

## 附录 A · 关键事实速查（全部可在仓库复核）

**项目与身份**

- 名称：GazeDrop XR；包名 `dev.gazedrop.xr`；仓库 `https://github.com/Boulea7/gazedrop-xr`（公开，MIT，团队 Boulea7）。
- 技术栈：Android 原生 Kotlin + PICO Spatial Compose `com.pico.spatial:bom:6.3.4`（minSdk 32 / compile·target 35 / arm64-v8a / 16 KB 页对齐 / `pico.spatial.use_experimental_api=1`）；桌面 `gazedropd` + `gazedrop` CLI（Go）；网页伴侣 React + TypeScript + Vite；协议 protobuf v1。
- 空间容器（`android/vibelab.yaml`）：`GazeDropRadarDeck`（planar 主窗）、`GazeDropCapsuleWindow`（planar 独立胶囊副窗）、`GazeDropRelayStage`（stage / mixed）；features：`hand_tracking, eye_tracking, mixed_reality, controller_support`。
- 原创命名：产品 GazeDrop；扫描功能「光鉴 OptiScan」（端点 `/api/v1/scan/analyze`、MCP `gazedrop_scan_analyze`）；Agent 接力「接力 Relay / Agent Context Capsule（`.agctx.json` Schema 1.0）」；配对印记「Cyber-Sigil 四符号」（16 瓦片池；黄金四码 solid_diamond `#33414f` · command `#7350c2` · triangle `#9a6b14` · hex `#0e8a86`）；图标「收件槽」。

**端口与命令**

- 主伴侣：`127.0.0.1:9499`（网页 + REST + WebSocket `/ws` + 健康 `/api/v1/health`）；头显入口：`127.0.0.1:24997`（`--peer-forward 127.0.0.1:9499`）；USB forward 备选：主机 `24998 → 设备 9498`。
- 构建：`make build-daemon`；`(cd web && npm ci && npm run build)`；`(cd android && ./gradlew assembleDebug)`；一键启动 `./scripts/gazedrop-up.sh`（日志 `~/Library/Logs/gazedrop-xr/gazedropd.log`）。
- 隧道：`adb -s SERIAL reverse --no-rebind tcp:9499 tcp:24997`；启动 `adb -s SERIAL shell am start -n dev.gazedrop.xr/.platform.LaunchActivity`；镜像 `scrcpy --no-audio --max-size=1920`。
- USB 登记：`./scripts/renew-usb-peer.sh`（30s 登记 / 5s 重试 / 90s 到期）。
- MCP 注册：`claude mcp add gazedrop -- <repo>/daemon/bin/gazedrop mcp`；六工具见 P6。
- 排障日志（打包版）：`~/Library/Application Support/GazeDrop/logs/gazedropd.log`；Mac 摘录目录 `~/.gazedrop/inbox/`（Finder ⌘⇧G）；普通文件 `Downloads/GazeDrop`（打包版下载目录以安装配置为准）。

**数字证据（备料时统计，以仓库当前提交为准）**

- 门禁（T48 head `efefa00`，2026-12-04 21:02 全绿）：Go 259 测试/子测试（126 顶层 Test 函数、10 包 `-race`）；Android 38 类 / 133 tests / 0 失败；Web 9 文件 / 81 用例；Python 43 tests；零泄漏 333 文件 0 命中。
- 真实传输：21.3 MB 沙丘照片进度 34%（7.4/21.3 MB，`g04`）；7.625 秒实录 14.9 MB `海面·样张合集.zip`（`g11/g12`，帧尺寸 1056×704，第 3 秒 66% = 10/14.9 MB）；记录帧 `沙丘共享-1204.webp` 41.6 KB 来自 PICO Space Pro、SHA-256 已核对（`g05`）。
- 产品参数：摘录上限 4 KiB；Mac 待决保留 24 小时；配对 TTL 约 15 分钟边界（决定回执独立保留）；断线查询重试 5 秒；USB 登记周期 30 秒、到期 90 秒。
- 赛事：中国区决赛路演 2026-12-26 北京；作品提交截止 2026-12-19 09:00；真机测期 12-04–12-18；评分六维 25/25/15/15/10/10；多窗口基本要求、30 分钟无崩溃红线、开源二次开发加分。

**链接**

- 仓库：<https://github.com/Boulea7/gazedrop-xr>
- README 7.6 秒实录：<https://github.com/user-attachments/assets/be9afbbd-8eff-472c-ba15-baa624133d00>
- 公开测试照片来源（美国国家公园管理局）：<https://npgallery.nps.gov/AssetDetail/F44FF828-155D-4519-3E8CDA6F43338416>
- 赛事官网：<https://spaceprogram-cn.picoxr.com/>

**本机关键路径**

- 产品集成仓：`/Users/ln/Developer/Personal/_wt/gazedrop/integrate`
- 本套件：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/gazedrop-xr-tech.md`
- 资产目录：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/gazedrop/`
- 申报包：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/jty-2026/gazedrop-xr.md`
- IP 改名映射：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/IP_RENAME_MAP.md`
- 真机验收清单：`/Users/ln/Developer/Personal/_wt/gazedrop/integrate/docs/iterate/gazedrop-device-acceptance.md`

---

## 附录 B · 口径红线（主讲、副手、幻灯片作者必读）

1. **命名红线**：本项目对外只使用 GazeDrop XR、光鉴 OptiScan、接力 Relay / Agent Context Capsule、Cyber-Sigil 四符号、收件槽图标等原创名称；任何第三方作品的专有名称（风格化品牌、城市、角色、组织、梗体系等）一律不出现在讲稿、幻灯片、字幕、投屏画面、备份包文件名与口头回答中；需要说明合规清理时，只引用看板仓 `docs/IP_RENAME_MAP.md` 的存在与方法，不复述旧词。
2. **素材红线**：上台与备份只用 `g01–g16` 这套已核对资产；旧品牌海报/视频/APK/Release 不选、不链、不投屏；幻灯片截图不得裁切出旧标识。
3. **事实红线**：测试计数、门禁结果、视频与截图性质、T12 验收状态按本文件 §0.3 与 Q1/Q8 的分层口径陈述；未发生的真机验收不预填、不夸口。
4. **安全红线**：不展示真实序列号、局域网/公网 IP、Token、Cookie、密钥、真实个人/组织信息；演示密钥必须是显式假串；不在现场执行任何外部写操作（提交表单、发 Release、改仓库设置、真实 Agent 派发）。
5. **演示伦理**：兜底视频明确标注彩排实录；合成夹具帧不冒充实拍；设备故障不掩饰，按三级兜底切换并把降级路径讲成产品设计。
6. **分工边界**：adb 安装、真机验收、表单提交、GitHub 写操作由用户本人/机主执行；本套件只提供脚本、命令与清单，不代跑设备操作、不提交任何材料。
