# HoloVoice XR · PICO Space Program 决赛路演套件（技术与生态驱动版）

> **用途**：PICO Space Program 2026 决赛路演（3 分钟、现场真机演示）的完整执行手册。
> **叙事角度**：技术与生态驱动 —— 先证明「只有 PICO Space Pro 能把这件事做稳」（平台深度适配 + 端侧语音/空间锚定工程），再证明「它不是一个孤立 Demo，而是 MIT 开源、可一键复现、可二次开发的语音空间栈」。
> **事实基线**：HoloVoice XR 集成分支 `claude/hv-xr-iterate`（本机 worktree `/Users/ln/Developer/Personal/_wt/holovoice/integrate`，2026-12-04 合流 A–E 五分区）与公开仓库 <https://github.com/Boulea7/holovoice-xr>（MIT，Release `v0.2.0`）。所有功能、数字、路径均来自该仓 README、`docs/CONTEST_SUBMISSION_KIT.md`、`docs/OFFLINE_MODELS_AND_LATENCY.md`、`docs/PROTOCOL_AND_PROVIDERS.md`、`store/` 与 `docs/iterate/`。
> **配套图片**：本文件引用的幻灯片配图已归集到 `docs/roadshow/assets/holovoice/`（与源文件逐字节一致，已校验尺寸），文中路径为相对于本文件的路径。
> **诚实边界**：截至 2026-12-05，T06 真机 30 分钟浸泡与 6 张 `2560×1440` 真机详情图仍标记「真机待验」；`docs/iterate/shots/` 四张图是仓库自带 Playwright 脚本对 **WebSpatial 生产构建**的无头渲染（空态/就绪态，无麦克风、无会话数据），不是真机字幕画面；`backup-v020-real-capture-poster-1920x1080.png` 与 p1/p8 横幅来自 Release v0.2.0 **真实头显实录**（旧深色 UI 时代，QR/IP/码已脱敏）。路演现场的真机实时演示就是核心证据，本套件的准备清单把 T06 的关键项压缩为赛前彩排闭环。
> **IP 合规**：全文不使用任何第三方作品专有名称（赛事 IP 词表所列的影视/游戏/科幻体系专名一律不出现）；生态项目只使用团队自有原创名称与功能描述。交付前用仓库 `docs/IP_RENAME_MAP.md` 的词表对本文件与幻灯片文案复扫一次。

---

## 0. 总策略：3 分钟讲一个「平台 × 开源」的技术故事

### 0.1 一句话定位

**HoloVoice XR 把房间里的真实谈话，变成锚定在说话人身上的中英双语字幕——识别、声纹、翻译、空间投影尽可能全部在 PICO Space Pro 端侧完成，并且整套栈以 MIT 开源、一条命令复现、被 `spacepro` CLI/MCP 与多个空间作品共用。**

### 0.2 三幕结构（对应评分权重）

| 幕 | 时间 | 任务 | 主攻评分项 |
| --- | --- | --- | --- |
| 第一幕：空间奇观 + 真机名场面 | 0:00–0:26 | 双人中英真实对话，双语字幕贴人；飞行模式可见 | 创新 25、视觉 15、交互 15、路演 10 |
| 第二幕：PICO Space Pro 独有能力与硬工程 | 0:26–2:26 | 平台适配（SIGILL/16KB）、端侧模型栈、CAM++ 声纹、空间锚定数学、多窗导出、四级算力 | 功能 25、完成度 10、创新 25 |
| 第三幕：开源生态与可复现闭环 | 2:26–3:00 | MIT 全栈、一键脚本、spacepro CLI/MCP、Agent Skill、生态兄弟项目、公开证据 | 完成度 10、路演 10、创新 25（开源二次开发加分） |

### 0.3 评分权重与本场打法

| 评分项 | 分值 | 本场最硬的证据 | 打法 |
| --- | --- | --- | --- |
| 创新 | 25 | 「字幕属于房间里的某个人」的空间分人锚定；192 维 CAM++ 端侧声纹；四级算力路由；Android 16/骁龙 8 至尊版 SIGILL 修复 | 前 26 秒直接演出来，不先讲概念 |
| 视觉 | 15 | 浅色 Cloud Crystal 白玻璃体系；真实头显 VST 画面；8 页统一浅色 deck | 投屏画面与幻灯片同色系；p1 真实捕获压阵 |
| 交互 | 15 | 点「开始字幕」即听；四种定位切换；独立纪要窗；手柄/凝视/键盘等价；≥60dp 热区 | 每个功能都有一个手上动作，不做纯口播 |
| 功能 | 25 | 离线中英 ASR + 声纹分人 + 双语翻译 + 锚定 + 搜索/重命名/合并 + SRT/VTT/MD 导出 + 手机伴侣 | 按「识别→分人→锚定→翻译→导出→扩展」闭环演全 |
| 完成度 | 10 | 全量测试与 CI、Release APK/二进制/展示片、双语商店字段、隐私政策、素材校验器、验收清单 | 2:26 后用终端/仓库画面给可核对证据 |
| 路演 | 10 | 本套件：逐秒脚本、8 页大纲、真机步骤、L0–L6 兜底、10 问 | 严格计时彩排 3 轮；兜底物料离线就位 |

### 0.4 人员与设备分工（建议 3 人）

- **主讲人（1 人）**：佩戴/操作 Space Pro 或站在投屏旁操作；负责口播与关键点击。
- **配合者 A（中文母语，1 人）**：站舞台左前方约 1.5 m，说中文预设台词，可临场加句。
- **配合者 B（英文/双语，1 人）**：站右前方约 1.5 m，说英文预设台词；兼管笔记本 B 计划与投屏切换（或由第 3 人负责）。
- **保障人（1 人，可由 B 兼任）**：负责 adb/笔记本/投屏/计时/兜底切换，坐在侧台，不进入镜头。

---

## 1. 逐秒脚本（0:00–3:00，讲稿 + 同步画面/操作）

> 时间码精确到秒，10 个 cue 连续覆盖 180 秒无空档。`【讲】` 为主讲逐字稿；配合者台词见 §1.3。
> 语速按 4.8–5.2 字/秒排练；每 cue 预留 2–3 秒弹性。**超时压缩顺序**：C9 生态细节 → C8 云端三家列举 → C7 导出操作描述；C2 名场面与 C6 锚定不可压缩。

### 1.1 秒级分镜总表

| 时间码 | 同步画面 / 操作（投屏 + 头显 + 舞台） | 逐字讲稿 / 现场声音 | 导演提示与兜底 |
| --- | --- | --- | --- |
| **0:00–0:08** C1 开场 | 大屏停在 **S1 封面**（`assets/holovoice/p1-cover-banner-wide-2560x1440.png`）；投屏链路已切到头显实时画面并停在 HoloVoice XR 起点屏（`assets/holovoice/p3-native-start-light-2480x1520.png` 同款）。主讲人站定，A、B 在台前左右位。保障人举计时牌。 | 【讲】「各位评委好，我们是 Boulea7 团队。今天三分钟只演示一件事：让身边的谈话，变成落在说话人身上的中英双语字幕。」 | 开场不要自我介绍超过一句。若投屏未切到头显，先用 S1 封面讲完 C1，0:08 前必须切好；切不过去直接走 §4.4 B 计划。 |
| **0:08–0:12** C2-a 启动 | 主讲人用手柄射线（或凝视+捏合）点深色主钮 **「开始字幕」**；若弹麦克风权限（彩排机已授权则不弹），点「允许」。头显进入主字幕窗，中央出现绿点 + **「正在聆听周围真实人声」**；底部胶囊显示 `sherpa-onnx · 双语实时 · 收音中`。投屏给头显画面全屏。 | 【讲】「请看投屏——头显开着飞行模式，没有任何网络。」 | 赛前已开飞行模式并确认状态行「离线端侧」。若点按钮无反应，按 §4.2 L1/L2 处置，保障人同步开始 60 秒计时。 |
| **0:12–0:18** C2-b 中文说话人 | A（左位，距头显 1.2–1.8 m，面向头显）清晰说：「你好，我是第一位发言者。我们现在在 PICO Space Pro 的全空间里。」头显中 A 胸前上方浮出浅色双语锚定卡：中文流式出字→定稿，下方英文译文；说话人色徽与标签（彩排注册后为 `Speaker 1`/可改名「阿明」）。 | **A 现场真声**（台词见 §1.3）。主讲不说话，让现场听到真实人声与识别结果。 | 这是全场第一记忆点，A 语速放慢、句尾收清楚。若 3 秒内无字幕，保障人检查电平胶囊；主讲可自然补一句「它正在做端点检测」。 |
| **0:18–0:24** C2-c 英文说话人 | B（右位）接："Hi, I'm the second speaker. The bilingual captions are anchored right below me." 右侧锚定卡以另一色徽出现英文原句 + 中文译文；两张卡同屏、位置不串。主讲用手柄轻轻指向两张卡。 | **B 现场真声**。 | 两人间距 ≥1 m，避免重叠。若锚定卡位置不理想，主讲立刻点底部 **「底部跟随」** 模式保底（字幕仍在视野下缘且分人色徽正确）。 |
| **0:24–0:26** C2-d 点题 | 投屏特写两张锚定卡；主讲面向评委。 | 【讲】「识别、翻译、分人、锚定，全部在这台头显本地完成。」 | 此句是第一幕落点，语气加重。 |
| **0:26–0:42** C3 平台底座 | 大屏切 **S3**（`assets/holovoice/backup-v020-real-capture-poster-1920x1080.png`，真实头显 VST 画面）；主讲可轻转头显让评委看到彩色透视环境。屏幕要点：PICO Space Pro / 骁龙 8 至尊版 SM8850P / Android 16 / PICO OS 6 / Spatial Compose 6.3.4 / 16 GB。 | 【讲】「这不是把手机字幕搬进头显。HoloVoice XR 深度使用 Space Pro 的独有能力：骁龙 8 至尊版和 Android 16、PICO OS 6 空间 Compose、彩色透视，以及 Camera2 人脸、SpatialML 下颌开合和 6DoF 头部位姿追踪。」 | 不念参数表，只念「独有能力」四个词。若评委看投屏的真实 VST 画面不够清楚，S3 同时备 `p1` 宽幅横幅。 |
| **0:42–1:02** C4 离线技术栈 | 头显内打开 **选项 → 语音与翻译/引擎设置**（或大屏切 **S5** `assets/holovoice/p4-web-stage-ready-2880x1720.png`，底部 `sherpa-onnx` 就绪胶囊）；手指/射线点状态行「端侧 ARM64 离线引擎就绪：TEN-VAD + X-ASR-480ms + SenseVoice + CAM++」。保障人在笔记本终端展示 `push-offline-models.sh` 与模型校验输出（可选画中画）。 | 【讲】「状态行显示：离线端侧、引擎就绪。我们固定 sherpa-onnx 2.0.3 静态运行时：TEN-VAD 做端点检测，X-ASR 480 毫秒做中英流式识别，SenseVoiceSmall 做二遍精修。它在 Android 16 加骁龙 8 至尊版上的原生库 SIGILL 崩溃已经修复，APK 通过 16KB 内存页对齐；约 315 兆模型由一条脚本下载、SHA-256 校验后推送到机头。」 | 「SIGILL」「16KB」是技术评委加分词，念清楚。终端画面若来不及切，用 S5 幻灯片口播即可。模型缺失态是红线——赛前必须见「就绪」。 |
| **1:02–1:20** C5 声纹分人 | 头显打开 **「我的声纹」** 面板：展示已录入的 192 维声纹状态（彩排已注册主讲「我」）；若现场想增强可信度，主讲对着麦克风清晰朗读 3 秒注册句，注册环随真实音量填满。随后让 A 再说一句，卡片标签稳定为对话者而非「我」。 | 【讲】「区分说话人靠 192 维 CAM++ 声纹。注册要求至少 2.5 秒真实语音、取三个窗口的 L2 归一化质心；再加 1 秒干净语音门控和 400 毫秒抗抖动——『嗯』『yeah』这类短词不会制造假说话人。声纹只存在头显私有目录，不参与备份。」 | 现场补录有失败概率（环境噪声），**默认展示彩排已注册状态**，补录作为「可选加演」；注册环动画本身是真实能量驱动，不是假进度条。 |
| **1:20–1:46** C6 空间锚定（核心技术名场面） | 进入 **全空间 MR** 视图：A、B 分别说话；主讲用射线依次点四个定位按钮，每点一个停留 3–4 秒：**人脸追踪 → 注视钉选 → 径向座次 → 底部跟随**。指令 A 向前走半步再回头、B 侧头；展示卡片跟随稳定、不串人。大屏切 **S4**（`assets/holovoice/p4-dialogue-vn-view-2880x1720.png`）作为机制示意（与真机画面交替）。 | 【讲】「空间锚定是核心。相机估计面部位置，我们把字幕卡放在颅顶下方 0.32 米，用 90 赫兹头显位姿历史做 One-Euro 三维滤波和 2 厘米死区，转头、走近都不抖；再在 1.8 秒滑动窗口里把语音能量和下颌开合做互相关，确认这句话属于谁。四种定位：人脸追踪、注视钉选、径向座次、底部跟随；说话人走出视野，有离屏箭头。投影计算小于 2 毫秒，和识别延迟完全解耦。」 | 这是创新 25 与交互 15 的主证据，给足 26 秒。若相机追踪在舞台灯光下不稳，立刻停在「径向座次」或「底部跟随」——功能仍完整，口播已说明降级路径。 |
| **1:46–2:06** C7 多窗口纪要与导出 | 点 **「独立纪要窗」**：右侧浮出 `实时会议纪要` 窗（搜索框、全部/仅自己/仅他人过滤、说话人色点、底部 `导出 SRT / 导出 VTT / 导出 Markdown`）。主讲点搜索框输入彩排对话中的关键词（如「空间」），列表过滤；点导出 → 系统文档选择器 → 选 Download/下载目录 → 保存成功。保障人同步在笔记本 `adb pull` 彩排已导出的 SRT 并在大屏打开内容（时间轴+双语+说话人）。大屏可切 **S7**（`assets/holovoice/p6-transcript-export-2880x1720.png`）。 | 【讲】「所有发言同时进入独立纪要窗：可以搜索原文、译文或说话人，按自己/他人过滤，重命名、合并说话人。一键导出 SRT、WebVTT 或 Markdown，走 Android 系统文档选择器。大家现在看到的这份，是我们赛前用同一流程导出的真实文件，时间轴、双语和说话人都在。」 | 现场导出依赖系统选择器操作熟练度；**保底**是直接展示赛前导出并 `adb pull` 的文件内容，现场只点到导出按钮即可。SRT 历史修复点「末句定稿前等待」保证字节非 0。 |
| **2:06–2:26** C8 四级算力与手机伴侣 | 头显打开引擎设置（或大屏切 **S6**：左 `p5-engine-voiceprint-settings-2880x1720.png` 右 `p7-phone-companion-390x844.png`）。主讲指设置中四家后端卡片；保障人举起已打开伴侣页的手机（或投屏手机画面），展示六位配对码/连接态；若时间允许，扫头显 QR 配对（QR 为一次性测试码/已脱敏），把手机放桌面，A 对着手机说一句。 | 【讲】「算力是弹性的四级路由：第一级，头显全离线；第二级，同一局域网的 Mac 守护加 Python worker，可以跑更大的 Whisper 模型；第三级，手机扫码成为零安装伴侣麦，往桌上一放，专门拾取对面的人；第四级，可选 OpenAI Realtime、豆包 SAUC v3、Deepgram Nova-3，密钥只从环境变量读取。今天会场网络不确定，所以我们的主路径永远是端侧第一级。」 | 手机扫码/HTTPS 是最容易出意外的节拍：**默认展示赛前已配对的手机页面**（`开始收音` 可用态），不现场扫码。手机浏览器麦克风需受信任 HTTPS；局域网 HTTP 只用于配对和读字幕。 |
| **2:26–2:46** C9 开源生态 | 大屏切 **S8**（`assets/holovoice/p8-icon-banner-square-1024x1024.png` + 终端画面）。保障人在笔记本终端依次展示（提前开好，命令可直接回车）：`git clone` 后的仓库结构、`./scripts/push-offline-models.sh`、`spacepro captions status`（或 `spacepro --version`）、CI 绿勾页面 <https://github.com/Boulea7/holovoice-xr/actions>。主讲指向大屏。 | 【讲】「HoloVoice XR 以 MIT 协议全量开源：Kotlin 头显应用、Go 守护、Python 识别 worker、React 空间网页端。一条命令完成模型下载、校验和推送；配套的 pico-space-pro-kit 提供 spacepro 命令行和 MCP 服务，AI Agent 按内置 Skill 就能一键部署。同一个工具链上还有 NetSight 空间 MR 网络应用和 GazeDrop 眼动互传。它不是一个孤立 Demo，而是一套可以二次开发的开源语音空间栈。」 | 终端只展示**预先准备好的输出**（命令历史/截图/已运行状态），不要现场跑长下载。若 GitHub 页面加载慢，用本地终端 + S8 幻灯片。 |
| **2:46–3:00** C10 收尾 | 大屏切回头显实时画面（A/B 可再说一句总结句）或 **S1 封面**；主讲走到台前中央。最后 3 秒定格 p1 主视觉与仓库地址。 | 【讲】「听障辅助、跨语言会议、国际展会、涉密环境——当语言成为距离，HoloVoice XR 让字幕在空间里，准确地属于每一个正在说话的人。代码、模型脚本和三分钟实录全部公开。谢谢各位评委。」 | 鞠躬/停顿；保障人立即停止计时并保留投屏画面 10 秒供评委拍照。若时间富余，引导评委体验：「欢迎评委现在说任意一句话测试。」 |

### 1.2 连读讲稿（排练计时版，约 860 字）

> 排练时用手机录音计时；目标 2:50–2:58 讲完（含配合者台词与操作停顿）。括号内为动作停顿，不读。

各位评委好，我们是 Boulea7 团队。今天三分钟只演示一件事：让身边的谈话，变成落在说话人身上的中英双语字幕。（点「开始字幕」）请看投屏——头显开着飞行模式，没有任何网络。

（A 说中文台词；B 说英文台词）

识别、翻译、分人、锚定，全部在这台头显本地完成。

这不是把手机字幕搬进头显。HoloVoice XR 深度使用 Space Pro 的独有能力：骁龙 8 至尊版和 Android 16、PICO OS 6 空间 Compose、彩色透视，以及 Camera2 人脸、SpatialML 下颌开合和 6DoF 头部位姿追踪。

状态行显示：离线端侧、引擎就绪。我们固定 sherpa-onnx 2.0.3 静态运行时：TEN-VAD 做端点检测，X-ASR 480 毫秒做中英流式识别，SenseVoiceSmall 做二遍精修。它在 Android 16 加骁龙 8 至尊版上的原生库 SIGILL 崩溃已经修复，APK 通过 16KB 内存页对齐；约 315 兆模型由一条脚本下载、SHA-256 校验后推送到机头。

区分说话人靠 192 维 CAM++ 声纹。注册要求至少 2.5 秒真实语音、取三个窗口的 L2 归一化质心；再加 1 秒干净语音门控和 400 毫秒抗抖动——短语气词不会制造假说话人。声纹只存在头显私有目录，不参与备份。

空间锚定是核心。相机估计面部位置，我们把字幕卡放在颅顶下方 0.32 米，用 90 赫兹头显位姿历史做 One-Euro 三维滤波和 2 厘米死区，转头、走近都不抖；再在 1.8 秒滑动窗口里把语音能量和下颌开合做互相关，确认这句话属于谁。四种定位：人脸追踪、注视钉选、径向座次、底部跟随；说话人走出视野，有离屏箭头。投影计算小于 2 毫秒，和识别延迟完全解耦。

所有发言同时进入独立纪要窗：可以搜索原文、译文或说话人，按自己/他人过滤，重命名、合并说话人。一键导出 SRT、WebVTT 或 Markdown，走 Android 系统文档选择器。这份是我们赛前用同一流程导出的真实文件，时间轴、双语和说话人都在。

算力是弹性的四级路由：第一级头显全离线；第二级同一局域网的 Mac 守护加 Python worker，可以跑更大的 Whisper 模型；第三级手机扫码成为零安装伴侣麦，往桌上一放，专门拾取对面的人；第四级可选 OpenAI Realtime、豆包 SAUC v3、Deepgram Nova-3，密钥只从环境变量读取。今天会场网络不确定，所以我们的主路径永远是端侧第一级。

HoloVoice XR 以 MIT 协议全量开源：Kotlin 头显应用、Go 守护、Python 识别 worker、React 空间网页端。一条命令完成模型下载、校验和推送；配套的 pico-space-pro-kit 提供 spacepro 命令行和 MCP 服务，AI Agent 按内置 Skill 就能一键部署。同一个工具链上还有 NetSight 空间 MR 网络应用和 GazeDrop 眼动互传。它不是一个孤立 Demo，而是一套可以二次开发的开源语音空间栈。

听障辅助、跨语言会议、国际展会、涉密环境——当语言成为距离，HoloVoice XR 让字幕在空间里，准确地属于每一个正在说话的人。代码、模型脚本和三分钟实录全部公开。谢谢各位评委。

### 1.3 配合者台词卡（真实人声，提前排练 3 轮）

**A（中文，左位，1.2–1.8 m）—— C2 主台词（约 6 秒）：**
> 「你好，我是第一位发言者。我们现在在 PICO Space Pro 的全空间里。」

**A 备用加句（C6 锚定移动时，任选）：**
> 「我走到左边，字幕应该还跟着我。」 / 「这个房间里有中文，也有英文。」

**B（英文，右位）—— C2 主台词（约 5 秒）：**
> "Hi, I'm the second speaker. The bilingual captions are anchored right below me."

**B 备用加句：**
> "Even with the airplane mode on, the captions keep working." / "This is a real on-device model, not a pre-recorded video."

**纪律**：全部为现场真实人声；禁止播放合成语音冒充识别输入（产品 CI 本身禁止 demo provider 与合成夹具）。若现场没有第二位配合者，启用备用方案：保障人用手机播放**赛前由真实队友录制的中英句子录音**（普通语音备忘录、非合成、内容与上述台词一致），手机放在对应方位——这是真实声学输入，可在问答中如实说明。

---

## 2. 幻灯片大纲（8 页，16:9）

> 统一规范：1920×1080（或 2560×1440）；浅色 Cloud Crystal 主题（底 `#F2F6F7` 类浅灰白、白玻璃卡 + 1dp 浅描边、深色主钮 `#16232E`、强调蓝 `#38BDF8`、就绪绿 `#10B981`）；标题 ≥40 pt、正文 ≥24 pt；每页一个核心信息；图片直接用下列归集文件；任何 QR/六位码/局域网地址必须使用已脱敏素材或一次性测试码。

### S1 · 封面：HoloVoice XR —— 落在说话人身上的双语字幕

- **标题**：HoloVoice XR
- **副标题**：PICO Space Pro 专属 · 100% 端侧离线空间分人实时字幕与中英双语翻译
- **要点（页脚三枚徽章）**：MIT 开源 · sherpa-onnx v2.0.3 + CAM++ 192 维 · PICO Space Pro / PICO OS 6
- **配图来源**：
  - 主图（横版主视觉，含真实头显空间画面与原创蓝色声波图标）：`docs/roadshow/assets/holovoice/p1-cover-banner-wide-2560x1440.png`（2560×1440）
  - 图标备选：`docs/roadshow/assets/holovoice/p8-icon-banner-square-1024x1024.png`（1024×1024）
  - 上游源路径：`/Users/ln/Developer/Personal/_wt/holovoice/integrate/android/assets/archive/banner-wide-v0.2.0-dark-2560x1440.png`；套件副本 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/jty-2026/assets/holovoice-1-banner-wide.png`
- **讲述提示**：C1 使用；0:00–0:08 停留，0:08 切真机投屏。

### S2 · 问题与主张：谈话被看见，但没有被「放在空间里」

- **标题**：跨语言的房间里，字幕不该只是屏幕底部的一行字
- **要点**：
  - 现场痛点：跨语言会议、国际展会、嘈杂围桌、听障辅助、涉密/飞行环境
  - 现有方案三缺口：云端依赖与隐私顾虑；手机/平板 2D 字幕没有说话人空间归属；闭源栈不可审计、不可二次开发
  - HoloVoice XR 的回答：**端侧离线识别 + 192 维声纹分人 + 3D 锚定双语卡 + MIT 全栈开源**
- **配图来源**：
  - 当前浅色起点屏（字幕/对话/会议纪要三页签 + 深色「开始字幕」主钮）：`docs/roadshow/assets/holovoice/p3-native-start-light-2480x1520.png`（2480×1520，仓库入库真实 UI 帧，非佩戴实拍）
  - 同内容提交清洁版 JPG：`docs/roadshow/assets/holovoice/p3-caption-start-2480x1520.jpg`
  - 上游源路径：`/Users/ln/Developer/Personal/_wt/holovoice/integrate/docs/media/caption-controls-headset.png`
- **讲述提示**：C1–C2 之间若需要垫画面可用；正式脚本中此页内容由口播在 C3 前带过，不单独占时间。

### S3 · 平台独有能力：为 PICO Space Pro 的硬平台做深度适配

- **标题**：为什么这件事只有 Space Pro 能做稳
- **要点（左列硬件/系统，右列我们的适配）**：
  - 骁龙 8 至尊版 `SM8850P`（3 nm Oryon + Adreno 840 + Hexagon HTP）+ 16 GB LPDDR5X
  - Android 16（SDK 36）/ PICO OS 6.3.x / Spatial Compose 6.3.4 / 国区 GMS-free
  - 彩色 VST 透视 + Camera2 + SpatialML（颅顶 Cranium、下颌 jawOpen）+ HMD/手柄 6DoF
  - Shared Space 多窗口与约 4.25 GB 可用内存纪律
  - 我们的适配：固定 sherpa-onnx v2.0.3 静态 AAR（捆绑 ONNX Runtime ≥1.24.4）修复 Android 16 + 8 Elite 的 `SIGILL` 崩溃（k2-fsa/sherpa-onnx#3490）；arm64-v8a only；APK 通过 16 KB（0x4000）ELF 页对齐；`AudioSource.UNPROCESSED` 避开通信波束消掉正前方说话人
- **配图来源**：
  - 真实头显 VST 空间捕获帧（旧深色 UI 时代实录，MR 草地/岩石环境 + 空间字幕面板，敏感区已模糊）：`docs/roadshow/assets/holovoice/backup-v020-real-capture-poster-1920x1080.png`（1920×1080，抽帧自 Release v0.2.0 展示片）
  - 视频源：<https://github.com/Boulea7/holovoice-xr/releases/download/v0.2.0/holovoice-xr-showcase.mp4>
- **讲述提示**：C3（0:26–0:42）；这页是「技术驱动」叙事的第一根支柱。

### S4 · 核心名场面：空间分人锚定 × 双语对话演出

- **标题**：字幕贴在说话人胸前上方，而不是贴在屏幕上
- **要点**：
  - Camera2 面部位置 × 语音/VAD × 下颌开合（`jawOpen`）关联；颅顶下 0.32 m 锚点
  - One-Euro 3D 滤波 + 2 cm 死区 + 90 Hz 位姿历史（`StagePoseHistory`），转头走近不跳
  - 四种定位：人脸追踪 / 注视钉选（WorldAnchor）/ 径向座次 / 底部跟随；离屏箭头；卡片上限 3–4 按活跃度淘汰
  - 对话视图：流式逐字 + 定稿打字机、说话人色名牌、中文原文 + 英文译文双行、金句收藏、历史回看
- **配图来源**：
  - WebSpatial 对话/galgame 模式无头渲染（锚定名牌卡「我·仅自己」+ 打字机对话框 + 收藏金句/历史回看）：`docs/roadshow/assets/holovoice/p4-dialogue-vn-view-2880x1720.png`（2880×1720，Playwright 对生产构建渲染，空态/就绪态）
  - 上游源路径：`/Users/ln/Developer/Personal/_wt/holovoice/integrate/docs/iterate/shots/02-galgame-vn-mode.png`
  - 真机详情图槽位（待 T06 拍摄，勿用 mock 冒充）：`android/assets/store/detail-02-multi-speaker-anchors-2560x1440.png`、`detail-03-bilingual-galgame-2560x1440.png`（清单见 `store/ASSET_MANIFEST.md`）
- **讲述提示**：C6（1:20–1:46）与真机画面交替；明确告诉评委幻灯片是界面渲染帧、此刻头显里是实时真识别。

### S5 · 100% 端侧离线语音栈：模型、延迟与内存都是工程指标

- **标题**：飞行模式下，识别、声纹、字幕照常工作
- **要点（流水线一行）**：
  `16 kHz PCM16 (UNPROCESSED, 64 ms 块) → TEN-VAD/Silero V5 端点 → X-ASR 480ms 中英流式（首包 180–480 ms）→ SenseVoiceSmall 二遍定稿 → CAM++ 192 维声纹（2.5 s 注册 / 1 s 门控 / 400 ms 防抖）→ ClausePrefix 双语翻译（本地 HY-MT1.5-1.8B 约 120–320 ms）→ 空间投影（<2 ms）`
- **硬数字**：模型核心约 417 MiB 磁盘、语音核心 RSS 约 520–680 MB（占 4.25 GB 余量 12–16%）；加本地 1.8B 翻译模型 RSS 约 2.0–2.5 GB，仍低于 3.5 GB lmkd 红线；模型 URL/字节数/SHA-256 全部登记在 `docs/OFFLINE_MODELS_AND_LATENCY.md`
- **配图来源**：
  - WebSpatial 空间舞台就绪态（左侧模式导航 +「已连接·Mac 算力 / 引擎已就绪，正在等待真实人声」+ 底部 `sherpa-onnx / 双语实时 / 开启收音 / EN` 胶囊）：`docs/roadshow/assets/holovoice/p4-web-stage-ready-2880x1720.png`
  - 上游源路径：`/Users/ln/Developer/Personal/_wt/holovoice/integrate/docs/iterate/shots/01-spatial-mr-stage.png`
  - 架构图：`/Users/ln/Developer/Personal/_wt/holovoice/integrate/README.md` 第 56–98 行 Mermaid（可重绘为幻灯片流程图）
- **讲述提示**：C4（0:42–1:02）；数字只念 480ms、192 维、315MB、<2ms 四个。

### S6 · 四级算力路由：端侧为主，局域网/手机/云按需扩展

- **标题**：一套协议，四级算力，现场网络再差也有主路径
- **要点（四列）**：
  - **Tier 1 端侧离线**：零网络，sherpa-onnx + CAM++，航班/涉密/即时启动
  - **Tier 2 Mac/PC 局域网**：Go daemon `:9488`（mDNS `_holovoice._tcp`、6 位 Bearer、SQLite）+ Python worker（sherpa/mlx-whisper/faster-whisper/whisper.cpp），可跑 large-v3-turbo
  - **Tier 3 手机伴侣麦**：扫码零安装 `/companion`，手机放桌面拾取对面说话人，手机端双语镜像
  - **Tier 4 云端实时**：OpenAI Realtime GA（gpt-4o-transcribe）/ 豆包 SAUC v3 / Deepgram Nova-3；密钥仅环境变量
  - 翻译器与 ASR 解耦：`auto|local|ollama|mlx|openai|doubao|deepl|none`；1 秒 PCM 缓冲环应对短暂断连
- **配图来源**：
  - 引擎与声纹设置弹窗（本地/Mac sherpa-onnx「就绪」、OpenAI/豆包/Deepgram 卡片、daemon 地址、3 秒录入声纹、ZH/EN/JA/KO）：`docs/roadshow/assets/holovoice/p5-engine-voiceprint-settings-2880x1720.png`
  - 手机伴侣配对页（390 px 浅色：手机麦克风、发言人、六位配对码、连接、开始收音、实时字幕）：`docs/roadshow/assets/holovoice/p7-phone-companion-390x844.png`
  - 上游源路径：`docs/iterate/shots/04-provider-voiceprint-modal.png`、`docs/media/phone-companion-pairing.png`（均在 `/Users/ln/Developer/Personal/_wt/holovoice/integrate/` 下）
- **讲述提示**：C8（2:06–2:26）；两张图左右排版。

### S7 · 多窗口会议纪要：可搜索、可分人、可导出

- **标题**：演示结束，会议纪要已经是一份带时间轴的双语文件
- **要点**：
  - 独立 `HoloVoiceTranscriptWindow` 与主 HUD / Full Space Stage 多窗同屏（PICO OS 6 多窗口底线）
  - 搜索原文/译文/说话人；全部/仅自己/仅他人过滤；说话人重命名、改色、两人合并
  - 导出 **SRT / WebVTT / Markdown**，经 Android 系统文档选择器保存；历史持久化、杀进程可恢复
  - 对话视图金句收藏与历史回看；中英双语界面随系统语言
- **配图来源**：
  - 实时会议纪要抽屉（搜索框、过滤胶囊、说话人色点、空态、底部三导出按钮 + 主界面纪要卡）：`docs/roadshow/assets/holovoice/p6-transcript-export-2880x1720.png`（2880×1720）
  - 上游源路径：`/Users/ln/Developer/Personal/_wt/holovoice/integrate/docs/iterate/shots/03-feishu-transcript-drawer.png`
  - 导出验收依据：`release/DEVICE_ACCEPTANCE_CHECKLIST.md` AC-05（模拟器已完成保存/取消/失败回读与 SRT 0→51 字节修复对照）
- **讲述提示**：C7（1:46–2:06）；这页直接对应「功能 25」与「多窗口是基本要求」红线。

### S8 · 开源生态与工程可信度：不是比赛一次性作品

- **标题**：MIT 全栈 + 一条命令复现 + 一个持续生长的 Space Pro 生态
- **要点**：
  - **全栈开源**（MIT）：`android/` Kotlin Spatial Compose 6.3.4 · `engine/` Go 1.24 daemon（含纯 Go SQLite、手机伴侣页）· `engine/local_asr/` Python worker · `web/` WebSpatial React 19
  - **可复现**：`scripts/push-offline-models.sh --with-aar` 一键下载核验模型并 ADB 推送；Release v0.2.0 提供双 APK 与 darwin/linux 多架构 daemon、1920×1080 展示片
  - **工具与 Agent 生态**：`Boulea7/pico-space-pro-kit` 的 `spacepro` CLI + 薄 MCP（`captions run/status/speakers/enroll/stream`、`doctor`、`cast`、`xr capture-shot`、`offline` 16KB 侧载）；`skills/holovoice/SKILL.md` 让 AI Agent 一键部署
  - **兄弟作品共用工具链**：NetSight MR（空间 MR 网络与智能家居面板，原创「赛博光学 / Metro Frost」视觉主题）、GazeDrop XR（眼动锁定近距互传与 Agent 上下文胶囊）
  - **工程门禁**：Go `-race`、Python 单测、Web 24 例 Vitest + `tsc` 0 错、Android 48 例 JVM（8 测试类）全绿；CI 覆盖 16KB ELF、PXRC-R1001 三层图标像素、Zero-Leak / Zero-Demo 审计；商店素材校验器 + 18 单测
  - 仓库地址：<https://github.com/Boulea7/holovoice-xr>
- **配图来源**：
  - 方形品牌横幅（原创蓝色声波/字幕气泡图标 + 能力文案 + 真实 HUD）：`docs/roadshow/assets/holovoice/p8-icon-banner-square-1024x1024.png`
  - 宽幅主视觉（同 S1）：`docs/roadshow/assets/holovoice/p1-cover-banner-wide-2560x1440.png`
  - 终端/CI 截图：赛前自行截取 `spacepro captions status` 输出与 GitHub Actions 绿勾（脱敏设备序列号/IP），存 `docs/roadshow/assets/holovoice/` 后引用
- **讲述提示**：C9–C10（2:26–3:00）；最后一屏停留仓库二维码（用 GitHub 仓库地址生成的普通 QR，不含任何局域网信息）。

### 2.1 幻灯片制作与合规检查

- [ ] 8 页以内（本大纲正好 8 页）；每页标题 + ≤5 条要点；字号后排可读。
- [ ] 所有配图来自 `docs/roadshow/assets/holovoice/` 或赛前新截的脱敏终端图；不使用网络搜图、不使用第三方影视/游戏 IP 素材。
- [ ] 图注如实：无头渲染图标注「Web 生产构建渲染帧」；v0.2.0 横幅/抽帧标注「Release v0.2.0 真机实录（旧界面）」；当前浅色真机详情图在 T06 拍摄前保持 `pending`，不上 mock。
- [ ] 全文跑仓库 IP 词表检查（`docs/IP_RENAME_MAP.md` §1 核心词表，含各异体字与英文标识符）；本套件正文已规避，幻灯片文案与图注同样规避，扫描命中仅限治理文档自身的词表引用。
- [ ] 导出 PDF + PPTX 双版本拷入演示笔记本与 U 盘；另存每页 PNG 到 `deck-png/` 作为无字体/无 PowerPoint 兜底。

---

## 3. 真机演示步骤

### 3.1 赛前准备（T-1 日与上台前 30 分钟）

**T-1 日（在彩排场地或同网络环境完成）**

1. 头显：PICO Space Pro 电量 ≥80% 或接电；系统更新停在当前 PICO OS 6.3.x；记录序列号用于 adb（私有，不写入任何公开材料）。
2. 安装同版浅色合流包（集成分支构建或 Release APK）：
   ```bash
   # 在 holovoice 仓库根（本机路径 /Users/ln/Developer/Personal/_wt/holovoice/integrate 或主检出 /Users/ln/Developer/Personal/holovoice-xr）
   cd android && ./gradlew :app:assembleDebug --no-daemon
   adb -s <serial> install -r -g app/build/outputs/apk/debug/app-debug.apk
   # 或用 kit 的 16KB 校验侧载：spacepro offline --device <serial> sideload <apk>
   ```
3. 推送离线模型（约 315 MiB，无线 ADB 用 `127.0.0.1:15555` 或 USB）：
   ```bash
   ./scripts/push-offline-models.sh --with-aar --serial <serial>
   # 校验机头文件：
   adb -s <serial> shell ls -l /sdcard/Android/data/dev.holovoice.xr/files/models/
   ```
   应用内模型管理（合流 T23）也可在首启引导的「在头显内下载模型」完成，二选一；决赛机建议脚本路径（可核验 SHA-256）。
4. **锁定翻译链路并做飞行模式双语验证**（三选一，彩排必须跑通一次完整中英双语）：
   - 方案 A（最稳，推荐）：演示笔记本启动 Mac 本地翻译（Ollama/MLX 的 HY-MT 或同类），`adb -s <serial> reverse tcp:8080 tcp:8080`，头显设置中翻译地址 `http://127.0.0.1:8080/v1/chat/completions`、模型 `HY-MT1.5-1.8B`；该链路走 ADB 环回，不依赖会场网络。
   - 方案 B（最纯粹）：头显本机运行 `python3 scripts/spacepro-offline-translator.py setup && python3 scripts/spacepro-offline-translator.py start`（ARM64 llama-server，`127.0.0.1:8080`），确认内存与启动时间；HY 模型许可排除欧盟/英国/韩国，国内决赛场景可用，首启许可确认流程保留。
   - 方案 C（备用）：Mac daemon `:9488` + Python worker（Tier 2）或云端密钥（Tier 4，手机热点）。
5. 彩排完整走 3 轮 §1 脚本；每轮计时；确认：起点屏 → 开始字幕 → 「正在聆听」→ A/B 台词出双语锚定卡 → 四定位切换 → 纪要窗搜索/导出 → 设置页 → 手机伴侣已配对页。
6. 制造并保留演示状态：主讲完成一次 3 秒声纹注册（「我的声纹」显示已录入）；用 A/B 台词产生一段含多说话人的会话并导出 SRT/Markdown 到下载目录，`adb pull` 一份到笔记本 `~/roadshow-backup/`；不要在赛前「清除数据」。
7. 媒体兜底包（全部放演示笔记本 `~/roadshow-backup/` 与 U 盘）：
   - 8 页 deck（PPTX/PDF/PNG）；
   - 归集图片目录 `docs/roadshow/assets/holovoice/`（10 张）；
   - 预下载实录视频：`curl -L -o ~/roadshow-backup/holovoice-xr-showcase.mp4 https://github.com/Boulea7/holovoice-xr/releases/download/v0.2.0/holovoice-xr-showcase.mp4`（1920×1080@30fps，约数 MB；已抽帧核验无第三方 IP 文字、QR/IP 脱敏）；
   - 本文件打印一份给保障人。
8. 投屏链路：优先 PICO 官方投屏/`spacepro cast`（4K HTTP-FLV）或场地投屏器；提前测 10 分钟；备用 `adb exec-out screencap` / scrcpy 到笔记本再 HDMI 上大屏。头显与笔记本的 ADB 连接（USB 或无线）全程保持，既是投屏备份也是救援通道。
9. 手机伴侣备用机：充满电、打开赛前已配对的 `/companion` 页面（六位码已输入、显示待配对/已连接）；若用手机收音，确认浏览器麦克风权限已允许（需受信任 HTTPS；环回测试可用 `http://127.0.0.1:9488/companion`）。
10. 环境：确认舞台灯光不直射头显相机（锚定依赖人脸追踪）；A/B 站位贴地标胶带（左/右 1.5 m、间距 ≥1 m）；准备两把椅子或桌位供手机伴侣节拍；会场 Wi-Fi 密码与手机热点就绪但**关键路径不依赖网络**。

**上台前 30 分钟**

- [ ] 头显重启一次（或至少退出所有后台应用），电量/接电确认；飞行模式开启（C2 的卖点画面）。
- [ ] `adb devices` 看到设备；`spacepro doctor -s <serial>` 无红色项；投屏画面在大屏正常。
- [ ] 打开 HoloVoice XR 停在起点屏；确认状态行「离线端侧引擎就绪」；麦克风权限已授予（必要时 `adb shell pm grant dev.holovoice.xr android.permission.RECORD_AUDIO`，相机 `android.permission.CAMERA`）。
- [ ] 翻译链路按锁定方案启动并自测一句；Mac 侧终端窗口预先开好（模型脚本/`spacepro captions status`/CI 页面）。
- [ ] A/B 对台词一遍（不戴头显也可）；计时表/手机秒表就位；保障人熟悉 §4 决策表与命令。
- [ ] 笔记本关闭通知/休眠；浏览器打开 S8 所需 GitHub/CI 页面；B 计划视频与 deck 可一键全屏。
- [ ] 头显媒体音量调到可闻（应用本身不外放采集声，但系统提示/触觉无关；投屏音频若有需要确认大屏音量）。

### 3.2 现场主路径分步操作（与脚本 cue 一一对应）

| 步 | 时间 | 操作者 | 操作 | 预期画面 |
| --- | --- | --- | --- | --- |
| 1 | 0:00 | 主讲 | 站定，大屏 S1；投屏切头显起点屏 | HoloVoice XR 浅色起点屏，「开始字幕」深色主钮 |
| 2 | 0:08 | 主讲 | 手柄射线/凝视捏合点「开始字幕」；权限弹窗点允许 | 主字幕窗 + 绿点「正在聆听周围真实人声」+ 底部 `sherpa-onnx 双语实时 收音中` |
| 3 | 0:12 | A | 左位说中文主台词 | 左位锚定卡流式中文 → 定稿 + 英文译文 + 说话人色徽 |
| 4 | 0:18 | B | 右位说英文主台词 | 右位锚定卡英文原句 + 中文译文；双卡同屏 |
| 5 | 0:26 | 保障人 | 大屏切 S3 | 真实 VST 捕获帧 + 平台参数 |
| 6 | 0:42 | 主讲 | 打开选项/引擎状态，指「离线端侧就绪」行 | TEN-VAD + X-ASR-480ms + SenseVoice + CAM++ 状态 |
| 7 | 1:02 | 主讲 | 打开「我的声纹」展示已录入；可选 3 秒补录 | 声纹已录入状态/注册环随语音填满 |
| 8 | 1:20 | 主讲 + A/B | 进全空间 MR；依次点四种定位；A/B 移动说话 | 字幕卡随人锚定/切换模式/离屏箭头 |
| 9 | 1:46 | 主讲 | 打开独立纪要窗；搜索「空间」；点导出 SRT → 系统选择器保存 | 过滤列表；保存成功；保障人大屏展示赛前 SRT 内容 |
| 10 | 2:06 | 主讲/保障人 | 打开引擎设置指四家后端；举起已配对手机伴侣页 | S6 画面；手机页连接态 |
| 11 | 2:26 | 保障人 | 大屏切 S8 + 终端/CI | 仓库结构、脚本、spacepro、CI 绿勾 |
| 12 | 2:46 | 主讲 | 切回头显实时画面/S1，收尾 | 实时字幕或主视觉 + 仓库地址 |

### 3.3 投屏与录制链路（双链路）

- **主链路**：PICO Space Pro 系统投屏 / `spacepro cast`（4K HTTP-FLV，见 `spacepro cast --help`）→ 场地大屏或演示笔记本 → HDMI。
- **备份链路**：USB/无线 ADB 保持连接，`adb -s <serial> exec-out screencap -p > shot.png` 可随时取证；实时画面可用 scrcpy 或 `spacepro cast` 的 scrcpy VST 通道；空间截图用 `spacepro xr capture-shot --out <path> --spatial`。
- **记录**：保障人用另一台手机/相机录外部机位（主讲 + A/B + 头显关系），头显内录屏同时开（PICO 控制中心录屏），赛后即得真实实录素材，可补 T08/T06 证据。

---

## 4. 失败兜底：设备没反应怎么办

> 总原则：**每个救援动作有时间预算；60 秒内应用级自救，2 分钟内链路级恢复，超过 2 分钟或设备硬件无响应立即切 B 计划，主讲不停口**（技术叙事本身可以垫场：讲架构、讲生态、请评委看幻灯片）。任何兜底画面都如实说明是预录真机实录或界面渲染帧，不冒充此刻直播。

### 4.1 兜底分级

| 级别 | 触发症状 | 首动作（≤30 s） | 升级动作（≤90 s） | 放弃直播的切换点 |
| --- | --- | --- | --- | --- |
| L0 | 有聆听态但字幕慢/偶发错 | 看底部电平胶囊；配合者靠近到 1.5 m、放慢、说预设句；主讲口播「端点检测需要句尾静音」 | 暂停收音再点开始；设置里确认后端为本地 sherpa-onnx、目标语言正确 | 30 s 无任何字 → L1 |
| L1 | 点按钮无反应/界面卡死/黑屏 | 手柄 Home 回主界面，重新进入 HoloVoice XR | 保障人 `adb shell am force-stop dev.holovoice.xr` 后用 monkey 拉起；必要时 `adb reboot`（由设备持有人确认） | 重启后仍无法启动 → L5 |
| L2 | 麦克风/相机权限弹窗或权限丢失 | 弹窗点允许；或头显设置 → 应用 → HoloVoice XR → 权限 | `adb shell pm grant dev.holovoice.xr android.permission.RECORD_AUDIO`（CAMERA 同理）后重进 | 权限系统异常 → L5 |
| L3 | 提示模型缺失/引擎加载失败/SIGILL 闪退 | 进设置看「离线模型」行状态；确认装的是合流浅色包/Release 包 | 重跑 `./scripts/push-offline-models.sh --serial <serial>`；或切 Tier 2：Mac 起 daemon+worker 并 `adb reverse tcp:9488 tcp:9488`，头显选 Mac 算力 | 模型重推失败且 Mac 链路不通 → L4 |
| L4 | 投屏断/大屏无画面（头显正常） | 重连投屏/切换输入源；保障人用 scrcpy/`spacepro cast` 拉到笔记本再上屏 | 改为「评委传看头显 + 外部机位手机直播」；或笔记本直接播 deck/视频 | 投屏 2 分钟不恢复 → 用笔记本 B 计划（视频+deck），头显仍可在主讲手中演示 |
| L5 | 头显完全无响应/没电/死机 | 长按电源键 10–15 s 强制重启；接电 | 换备用 Space Pro（若团队有第二台并已预装，赛前同样备好） | 设备不可用 → 立即 B 计划 |
| L6 | 网络/Wi-Fi/云服务异常 | 不处理——主路径是 Tier 1 离线；现场开飞行模式反而成为演示点 | 翻译切 ADB 环回 Mac 本地翻译（方案 A）；云节拍改为展示设置页截图 | 翻译链路全断 → 用赛前导出的双语 SRT 文件 + p5/p6 截图讲解 |

### 4.2 症状 → 处置决策表（保障人速查）

| 现场看到的现象 | 最可能原因 | 一句话处置 |
| --- | --- | --- |
| 点「开始字幕」后一直停在起点屏 | 麦克风权限未授予/弹窗被遮挡 | `adb shell pm grant dev.holovoice.xr android.permission.RECORD_AUDIO`，重进应用 |
| 显示「正在聆听」但电平不动 | 麦克风被其他应用占用（AudioFocus）或音源回退失败 | 关掉头显上其他麦克风应用/会议应用；暂停再开始；查 logcat `AudioRecord` |
| 有中文出字但没有英文译文 | 翻译后端未配置/本地翻译服务未起 | 设置选「双语实时」+ 目标 EN；启动 Mac Ollama 并 `adb reverse tcp:8080 tcp:8080`；或展示赛前导出的双语 SRT |
| 状态行不是「离线端侧就绪」 | 模型未推送/路径不对/包是旧深色包 | `adb shell ls /sdcard/Android/data/dev.holovoice.xr/files/models/`；重跑推送脚本；核对 `dumpsys package` versionName=0.2.0 |
| 应用启动即闪退（尤其原生库） | 旧 AAR 在 Android 16/8 Elite 触发 SIGILL 或非 16KB 包 | 安装固定 sherpa-onnx 2.0.3 的当前包；`zipalign -c -P 16 4 app-debug.apk` 验证；用 Release APK |
| 字幕标签在「我/Speaker N」间乱跳 | 短语音/噪声导致聚类抖动 | 这是已知防抖设计（1 s 门控 + 400 ms 迟滞）；让说话人说完整句；可在说话人管理里手动改名/合并 |
| 锚定卡漂移/串人 | 舞台灯光/角度致人脸追踪不稳 | 切「径向座次」或「底部跟随」；请配合者面向头显、站地标位；口播说明四种降级模式 |
| 导出按钮无响应/选择器不出现 | 系统文档选择器在空间宿主中的焦点问题 | 用手柄射线重点一次；保底展示赛前导出文件并 `adb pull` 内容 |
| 手机扫码打不开伴侣页 | 二维码基址是回环/私网不可达、手机不同网 | 不现场扫码；举起赛前已配对的手机页面；或展示 `p7-phone-companion-390x844.png` |
| 大屏投屏黑屏/延迟高 | 投屏协议/带宽 | 切 `spacepro cast`/scrcpy 备份链路；或笔记本直接放 B 计划视频 |
| 头显发热/卡顿（长时间演示） | 内存/热预算 | 退出其他空间应用；翻译若用本机 1.8B 可停掉改用 Mac 环回；演示间隙让头显休眠 30 s |
| 评委要求看代码/仓库 | 网络慢或现场无网 | 笔记本开本地仓库（`/Users/ln/Developer/Personal/_wt/holovoice/integrate`）与本套件；离线展示 README 架构图、测试输出、CI 截图 |

### 4.3 关键命令速查（保障人笔记本，adb 已在 PATH）

```bash
# 设备与诊断
adb devices                                  # 期望看到 Space Pro（USB 序列号或 127.0.0.1:15555）
spacepro doctor -s <serial>                  # 连接/Wi-Fi/工具链/冲突综合诊断
adb -s <serial> shell getprop ro.product.model
adb -s <serial> shell dumpsys package dev.holovoice.xr | grep -E versionName

# 应用恢复
adb -s <serial> shell am force-stop dev.holovoice.xr
adb -s <serial> shell monkey -p dev.holovoice.xr -c android.intent.category.LAUNCHER 1
adb -s <serial> shell pm grant dev.holovoice.xr android.permission.RECORD_AUDIO
adb -s <serial> shell pm grant dev.holovoice.xr android.permission.CAMERA

# 模型核查与重推
adb -s <serial> shell ls -l /sdcard/Android/data/dev.holovoice.xr/files/models/
cd /Users/ln/Developer/Personal/_wt/holovoice/integrate && ./scripts/push-offline-models.sh --serial <serial>

# 日志（救援时抓 60 秒）
adb -s <serial> logcat -c
adb -s <serial> logcat -d -t 2000 | grep -iE "holovoice|sherpa|onnx|SIGILL|AudioRecord|SpatialAnchor" > ~/roadshow-backup/rescue-log.txt

# Tier 2 / 翻译环回（不依赖会场网络）
adb -s <serial> reverse tcp:9488 tcp:9488    # Mac daemon
adb -s <serial> reverse tcp:8080 tcp:8080    # Mac Ollama/MLX 翻译

# 投屏与取证
spacepro cast --help
spacepro xr capture-shot --out ~/roadshow-backup/shot.png --spatial
adb -s <serial> exec-out screencap -p > ~/roadshow-backup/screen.png
```

### 4.4 B 计划：设备不可用或投屏彻底失败时的 3 分钟媒体播放脚本

**触发后 10 秒内**，保障人把大屏切到笔记本全屏播放器/ deck；主讲用以下话术无缝接管：

> 「现场设备刚刚进入保护状态，没关系——HoloVoice XR 的每一个画面都有公开的真机实录和可复现仓库。请大家看这段 Release v0.2.0 的 1920×1080 真机演示片，它记录的就是同一套端侧字幕与空间锚定流程；我同时用这 8 页幻灯片讲技术与开源生态。」

**B 计划播放顺序（与正式脚本同节奏，总时长仍 3 分钟）**：

1. `~/roadshow-backup/holovoice-xr-showcase.mp4`（Release v0.2.0 真机实录，约 5.7 秒核心片段含空间字幕 HUD 与手机伴侣 QR 弹窗，已脱敏）——循环播放或从关键帧开始；若视频太短，用 `docs/roadshow/assets/holovoice/backup-v020-real-capture-poster-1920x1080.png` 与 p1 讲 C1–C3。
2. 按 S2→S8 顺序翻页（`docs/roadshow/assets/holovoice/p3-native-start-light-2480x1520.png`、`p4-dialogue-vn-view-2880x1720.png`、`p4-web-stage-ready-2880x1720.png`、`p5-engine-voiceprint-settings-2880x1720.png`、`p7-phone-companion-390x844.png`、`p6-transcript-export-2880x1720.png`、`p8-icon-banner-square-1024x1024.png`），口播直接用 §1.2 讲稿对应段落。
3. 终端展示本地仓库与测试/CI 证据（`cd /Users/ln/Developer/Personal/_wt/holovoice/integrate && git log --oneline -5`、`make audit` 输出、README 架构图）。
4. 若设备在 B 计划期间恢复，保障人在 C6/C7 附近切回真机，主讲说「设备恢复了，我们直接看实时画面」——反而成为韧性展示。

**B 计划纪律**：明确说「这是公开 Release 的真机实录 / 这是生产界面的渲染帧」，绝不把渲染帧说成现场直播；评委若要求验证，邀请赛后到展位用备用机体验或提供仓库与 APK 链接。

### 4.5 救场话术库（任何等待间隙都能说）

- 「我们的设计原则是默认端侧、零网络依赖，所以现场网络状况不影响核心演示。」
- 「这个项目的所有失败路径都有测试和验收清单覆盖，比如导出的系统选择器我们在模拟器上做过保存、取消、失败回读三种验收。」
- 「大家可以扫码看仓库，MIT 协议，今天演示的每一条命令都在 README 里。」
- 「空间锚定的精度我们不做夸大承诺：多人连续交谈的实测数据在 T06 真机验收清单里逐项测量，今天现场就是第一次公开实测。」

---

## 5. 官方评分项 → 证据映射（只声明仓库中存在的能力）

| 评分项（分值） | 路演中的对应展示 | 可核对证据（仓库路径 / 命令 / 物料） | 现场状态 |
| --- | --- | --- | --- |
| 创新（25） | 双人中英真实对话 + 字幕贴人锚定；CAM++ 端侧分人；四级算力路由；Android 16 SIGILL 修复与 16KB 对齐 | `android/.../spatial/SpatialAnchorEngine.kt`、`CameraFaceTrackSession.kt`、`LipMotionVadCorrelator`；`docs/OFFLINE_MODELS_AND_LATENCY.md` §3–§4；`docs/CONTEST_SUBMISSION_KIT.md` §2；README 架构 Mermaid | 真机主路径现场演示；锚定精度以现场实测为准 |
| 界面视觉（15） | 浅色 Cloud Crystal 白玻璃 UI；8 页同色系 deck；真实 VST 捕获帧 | `docs/media/caption-controls-headset.png`（ready）；`docs/iterate/shots/01–04`（生产构建渲染）；`store/ASSET_MANIFEST.md`；p1/p8 真机横幅（归档源 `android/assets/archive/`） | 当前浅色 UI 有真实帧；6 张 2560×1440 详情图 T06 待拍，不以 mock 充数 |
| 交互体验（15） | 一键开始字幕；四定位切换；独立纪要窗；搜索/过滤/导出；手柄/凝视/键盘等价；≥60dp 热区与触觉 | `android/.../ui/`（HoloVoiceSpatialApp、GalgameNovelModeView、HoloVoiceTranscriptWindow）；`docs/PRIVACY.md` 权限说明；Web 截图脚本门禁（≥60px、无 autofocus、无控制台错误） | 交互在彩排机逐项走通；人体工学自然度现场核对 |
| 功能设计（25） | 离线中英 ASR（VAD+X-ASR+SenseVoice）、CAM++ 192 维声纹、双语翻译、空间锚定四模式、纪要搜索/重命名/合并、SRT/VTT/MD 导出、手机伴侣、云三 provider | `engine/`（Go，`go test -race`）、`engine/local_asr/`（Python worker）、`android/.../OnDeviceSpeechEngine.kt`、`ClausePrefixTranslator.kt`；`docs/PROTOCOL_AND_PROVIDERS.md`；`release/DEVICE_ACCEPTANCE_CHECKLIST.md` AC-01–AC-14 | 代码与 JVM/Go/Python/Web 测试全绿；真机 AC 用例按清单彩排 |
| 完成度（10） | 完整四进程三前端工程；CI 四 job；测试计数；Release 资产；双语商店字段与隐私政策；素材校验器；验收/runbook/签名文档 | `.github/workflows/ci.yml`；`store/validate_store.py`（18 单测）；`release/RELEASE_RUNBOOK.md`、`SIGNING.md`；GitHub Release v0.2.0（APK + daemon + mp4）；集成 PR 说明 `docs/iterate/PR_DESCRIPTION.zh-en.md` | 工程与物料完成；T06 真机浸泡报告是唯一标注未闭合项，赛前彩排 + 决赛现场闭环 |
| 路演（10） | 本套件：180 秒逐秒脚本、8 页大纲、分步操作、L0–L6 兜底、10+3 问答、勾选清单 | 本文件 `docs/roadshow/holovoice-xr-tech.md`；配图 `docs/roadshow/assets/holovoice/` | 由团队现场执行；建议赛前 3 轮计时彩排 |

**准入门槛自查**（`docs/SUBMISSION_READINESS.md` 引规则）：可正常安装/启动/退出（Release/调试包 + 彩排机验证）；核心功能真实可用（本脚本主路径）；连续 30 分钟无崩溃/卡死/数据丢失（按 `release/DEVICE_ACCEPTANCE_CHECKLIST.md` AC-07 执行彩排浸泡，采样脚本 `release/scripts/device-acceptance-sample.sh`）；无侵权与明显隐私风险（MIT 依赖、IP 词表扫描、`make audit` 零泄漏）。

---

## 6. 评委 10 个刁钻问题与回答

**Q1：你刚才演示的是实时识别，还是提前录好的视频？评委能不能当场出题？**
是实时的。v0.2.0 起代码里所有 demo/mock provider 和合成音频回退都已移除，CI 的 Zero-Demo 审计禁止演示参数、演示人名和夹具句；识别输入是 `HoloVoiceAudioService` 里真实的 `AudioRecord`。欢迎评委现场说任意中文或英文句子，也可以用手机外放测试。我们准备的两句台词只用于控制 3 分钟节奏，不是脚本对话。诚实补充：多人长会话的锚定精度我们按 T06 清单做 1/3/5 米可懂度测量，今天现场就是公开实测；如果某句识别错了，屏幕会显示真实结果，我们不会让它「假装正确」。

**Q2：315 MB 模型不打进 APK，用户安装后不能立刻用，这是不是完成度缺口？**
这是刻意的工程与合规取舍：大模型二进制不适合随 APK 分发，且我们对每个模型登记 URL、字节数和 SHA-256，推送脚本校验大小与哈希、支持断点续传。v0.2.0 的支持路径是 `scripts/push-offline-models.sh --with-aar` 一条命令完成 AAR + 5 个模型的下载与 ADB 推送；集成分支还交付了应用内 `ModelSetupScreen`（纯 Kotlin bzip2/tar、下载/校验/断点/解压，25 个模型包测试），首启引导在模型缺失时给出「在头显内下载模型」主按钮。决赛演示机赛前已推送并显示「引擎就绪」。Release 同时提供预编译 APK 和三平台 daemon，普通开发者按 README quickstart 十分钟内可复现。

**Q3：PICO 系统字幕、讯飞听见、飞书妙记这类成熟产品已经很强，HoloVoice 的不可替代性在哪？**
三个本质差异。第一，**空间归属**：成熟字幕是 2D 列表或底部单行，我们把双语卡按说话人 3D 位置锚定在其胸前上方，并随头位稳定，这是 PICO Space Pro 空间能力才支持的形态。第二，**端侧与隐私**：默认路径下 ASR、192 维声纹、字幕全部在头显本地，飞行模式可用，无账号、无分析/广告 SDK、`allowBackup=false`，相机帧不出设备；会议产品默认云端。第三，**开放与可路由**：MIT 全栈可审计、可二次开发，四级算力让用户按场景选端侧/Mac/手机/云，翻译器与 ASR 解耦可换 8 种后端；我们还输出 SRT/VTT/Markdown，本身可以成为会议工具的上游字幕引擎。

**Q4：空间锚定是不是为了迎合 MR 评分的视觉噱头？去掉 3D，产品还剩什么？**
评分规则明确把「空间原生价值 + 多窗口」列为红线，要求遮掉 3D/多窗/锚定后卖点不能坍塌——我们的锚定背后是可测试的工程，不是特效：面部观测与当前 HMD 位姿做时间对齐（相机帧滞后 20–50 ms，不对齐会在转头时把字幕 smear 到错误位置）；1800 ms 窗口内语音能量与 `jawOpen` 做 |dt|≤160 ms 的互相关；One-Euro 三维滤波加 2 cm 死区；并有四种定位降级——相机不可用或灯光差时，注视钉选、径向座次、底部 HUD 都能完整工作。即使去掉 3D 锚定，离线中英 ASR、CAM++ 分人、双语翻译、纪要搜索与导出仍是完整生产力闭环；锚定是把这些能力变成「空间里的对话」的关键一层。

**Q5：端侧模型的准确率和延迟有实测数据吗？跟云端大模型差多少？**
我们只报工程基准和测量协议，不编精度百分比。延迟表（`docs/OFFLINE_MODELS_AND_LATENCY.md` §4）：音频块 64 ms；TEN-VAD 门控 16 ms；X-ASR 480 ms 流式首包约 180–480 ms；端点静音 380 ms 后 SenseVoice + CAM++ 定稿约 160–320 ms；本地子句前缀翻译约 120–320 ms；锚定投影 <2 ms 且与识别解耦。内存：语音核心 RSS 约 520–680 MB，占 Shared Space 约 4.25 GB 可用余量的 12–16%；加 HY-MT1.5-1.8B 约 2.0–2.5 GB，仍在 3.5 GB lmkd 红线内。准确率上，1 米近场中英日常句达到日常可用，远场/强口音/混响会下降——所以我们保留 Tier 2 的 whisper-large-v3-turbo 和 Tier 4 三家云实时；1/3/5 米固定句可懂度表是 T06 AC-03 的实测项，赛后会把脱敏结论归档。

**Q6：麦克风和相机权限会不会被滥用？你们说隐私优先，证据是什么？**
默认 Tier 1 没有任何网络依赖：音频 PCM、字幕、声纹向量都在头显私有目录；相机帧仅用于本地人脸追踪，不保存、不上传；没有账号体系，没有统计/广告/崩溃 SDK，`android:allowBackup="false"`；声纹是 192 维向量、存 `holovoice_voiceprints.json`，应用内可清除、卸载即删。可选 Mac 守护把字幕和声纹存在用户自己的 SQLite；云 provider 只有用户自配密钥时才联系，密钥只从环境变量或设备私有存储读取，我们没有运营后端、不经过我们的服务器。`docs/PRIVACY.md` 是中英双语隐私政策草案，逐项列数据类别/权限/路径；`make audit` 用正则扫描序列号、私网地址、令牌、私钥泄漏，CI 有 Zero-Leak job；代码 MIT，任何人可审计。

**Q7：一个比赛作品为什么用 Kotlin、Go、Python、React 四套栈？维护成本和可复现性怎么保证？**
每层用最合适的运行时，且层间是版本化契约而非随意耦合：头显必须 Kotlin + Spatial Compose 6.3.4 才能调用 PICO 空间 API、Camera2/SpatialML 和 Android 16 原生库；Go daemon 编译为单二进制、`go test -race`、跨平台发布 darwin/linux arm64/amd64，承担 mDNS 发现、6 位 Bearer 配对、纯 Go SQLite、WS/SSE；Python worker 直接复用 sherpa-onnx、mlx-whisper、faster-whisper、whisper.cpp 生态与 CAM++；React 19 + WebSpatial 2.0 覆盖空间网页端和手机伴侣。协议规范在 `docs/PROTOCOL_AND_PROVIDERS.md`（REST/WS/SSE/NDJSON + 16 kHz PCM16 二进制）。每个进程有独立测试和 CI job（Go、Python、Vitest 24 例 + tsc、Android 48 例 JVM + lint），README 有分步 quickstart，Release 给预编译产物，`skills/holovoice/SKILL.md` 让 Agent 一条命令完成部署——复现成本是可控的。

**Q8：开源生态会不会只是 README 里互相加链接？这些项目之间有真实技术关系吗？**
是真实的工具与协议关系。`pico-space-pro-kit` 的 `spacepro` 是统一超级 CLI + 薄 MCP：HoloVoice 的字幕能力就是它的 `captions run/status/speakers/enroll/stream` 子命令，还提供 `doctor` 连接诊断、`cast` 投屏、`xr capture-shot` 空间截图、`offline` 的 16KB ELF 校验 APK 侧载；HoloVoice 仓库自带 Agent Skill，Claude Code/Codex 等按它即可完成模型 provisioning、构建安装和排障。NetSight MR（空间 MR 网络与智能家居面板）和 GazeDrop XR（眼动锁定的近距发现与 X25519 互传、Agent 上下文胶囊）都构建在同一 kit、同一 PICO 工程规范和空间协议之上，共享 `spacepro` 的隧道/投屏/验收能力。所有仓库 MIT、CI 公开、文档互引的是具体命令和契约，不是营销链接。

**Q9：如果现场设备死机、没声音、投屏断掉，你们怎么办？**
我们有写进套件的分级兜底和时间预算：L0 识别异常先查电平、靠近重说；L1 应用卡死 30 秒内 Home 重进，保障人用 `adb shell am force-stop` + monkey 拉起，必要时重启头显；L2 权限丢失用 `pm grant` 或系统设置恢复；L3 模型/引擎失败重跑推送脚本或切 Mac 局域网环回；L4 投屏失败切 scrcpy/`spacepro cast` 备份链路或改为评委传看头显；L5 设备硬件无响应就换备用机或切 B 计划——笔记本播放 Release v0.2.0 公开真机实录和 8 页素材 deck，所有素材标注来源，不用 AI 概念片。关键设计是主演示路径全离线，会场断网反而可以现场开飞行模式验证；救援期间主讲用架构与生态内容垫场，不会冷场。

**Q10：这是比赛一次性作品，还是会持续维护？完成度的真实边界在哪？**
工程完成度有可核对证据：集成分支把 A–E 五个分区 26 项任务合流、五次合并零冲突标记；Go `-race`、Python、Web 24 例 Vitest、Android 48 例 JVM 全绿；CI 覆盖双 APK、16KB ELF 对齐、PXRC-R1001 三层 1024 图标六密度像素校验、零泄漏与零演示审计；商店中英字段、隐私政策、素材尺寸校验器（18 个单测）、T06 真机验收清单与只读采样脚本、签名与发布 runbook 齐备；Release v0.2.0 有 APK、三平台 daemon 和展示片。我们明确标注唯一未闭合项：实体 Space Pro 上的 30 分钟浸泡与 6 张真机详情图需要真机窗口——这份路演套件的赛前彩排清单和今天的现场演示就是该闭环的执行。可持续性上，MIT + 可插拔 ASR/翻译 provider 接口 + Agent Skill + CLI/MCP 让社区能接新模型；团队已有六个以上 Space Pro 作品共享同一工具链，HoloVoice 会随模型与系统版本持续迭代。

### 6.1 追加备用快问（3 个，防追问）

- **Q11（IP/素材）：你们的视觉和命名有没有侵权风险？** 产品名 HoloVoice XR、蓝色声波图标、Cloud Crystal 视觉、NetSight 的「赛博光学/Metro Frost」与 GazeDrop 的「Cyber-Sigil/上下文胶囊」均为团队原创；仓库有 IP 词表扫描与 `docs/IP_RENAME_MAP.md` 改名台账，商店素材全部自有或开源许可，展示片已抽帧核验无第三方 IP 文字、QR/地址/码脱敏。
- **Q12（无障碍）：真的服务听障用户吗？有没有用户验证？** 功能层面向听障场景：实时字幕、高对比/大字号/减弱动效设置、≥60dp 热区与语义描述、中英双语、可导出存档；我们诚实说明尚未做真实听障用户访谈与可用性测试，这是赛后与公益组织/高校聋人社团合作的第一优先级，T06 验收也包含远场可懂度证据。
- **Q13（商业化）：免费开源怎么持续？** 当前无内购无订阅；可持续路径是：工具链/Agent 生态带动套件采用、面向企业/涉密场景的本地部署与模型定制（HY-MT/私有 ASR）、会议/展会机构的现场部署服务、PICO 商店免费分发获客；代码与协议保持 MIT，商业化在服务与集成层。

---

## 7. 上台前最终勾选清单与物料路径索引

### 7.1 物料路径（本仓库内，相对 `docs/roadshow/`）

| 用途 | 路径 | 规格/状态 |
| --- | --- | --- |
| 本套件 | `docs/roadshow/holovoice-xr-tech.md` | 本文件 |
| S1/S8 主视觉横幅 | `docs/roadshow/assets/holovoice/p1-cover-banner-wide-2560x1440.png` | 2560×1440，v0.2.0 真机捕获合成横幅（旧深色 UI，已脱敏） |
| S8 方形图标横幅 | `docs/roadshow/assets/holovoice/p8-icon-banner-square-1024x1024.png` | 1024×1024 |
| S2 起点屏 | `docs/roadshow/assets/holovoice/p3-native-start-light-2480x1520.png` / `p3-caption-start-2480x1520.jpg` | 2480×1520，当前浅色真实 UI 帧（非佩戴实拍） |
| S4 对话演出渲染帧 | `docs/roadshow/assets/holovoice/p4-dialogue-vn-view-2880x1720.png` | 2880×1720，Web 生产构建无头渲染 |
| S5 舞台就绪渲染帧 | `docs/roadshow/assets/holovoice/p4-web-stage-ready-2880x1720.png` | 2880×1720 |
| S6 引擎/声纹设置 | `docs/roadshow/assets/holovoice/p5-engine-voiceprint-settings-2880x1720.png` | 2880×1720 |
| S6 手机伴侣页 | `docs/roadshow/assets/holovoice/p7-phone-companion-390x844.png` | 390×844，隔离视口验收页 |
| S7 纪要导出 | `docs/roadshow/assets/holovoice/p6-transcript-export-2880x1720.png` | 2880×1720 |
| S3 真机 VST 抽帧 | `docs/roadshow/assets/holovoice/backup-v020-real-capture-poster-1920x1080.png` | 1920×1080，Release 展示片抽帧 |
| 上游源码仓 | `/Users/ln/Developer/Personal/_wt/holovoice/integrate/`（README、`docs/CONTEST_SUBMISSION_KIT.md`、`docs/OFFLINE_MODELS_AND_LATENCY.md`、`docs/PROTOCOL_AND_PROVIDERS.md`、`store/`、`scripts/`、`skills/holovoice/SKILL.md`） | 集成分支工作树 |
| 公开仓库/Release | <https://github.com/Boulea7/holovoice-xr>；展示片 `releases/download/v0.2.0/holovoice-xr-showcase.mp4` | MIT |
| 工具链仓 | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/`（本工作树）；`spacepro` 已安装于 `/Users/ln/.local/bin/spacepro` | CLI + MCP |

### 7.2 上台前勾选（打印给保障人）

**设备与软件**
- [ ] Space Pro 电量 ≥80%/接电，飞行模式开启，PICO OS 6.3.x
- [ ] 当前浅色合流包已安装，`dumpsys package` 版本核对一致，图标为原创三层蓝声波
- [ ] 五个离线模型在 `/sdcard/Android/data/dev.holovoice.xr/files/models/`，状态行「离线端侧引擎就绪」
- [ ] 麦克风/相机权限已授予；声纹已注册；翻译链路（A/B/C 之一）验证通过
- [ ] 赛前会话与 SRT/MD 导出已生成并 `adb pull` 到 `~/roadshow-backup/`
- [ ] A/B 站位胶带、台词卡、备用手机录音（真实队友声）就位

**链路与物料**
- [ ] 投屏主链路 + ADB/scrcpy 备份链路各测一次；大屏音量正常
- [ ] 演示笔记本 `~/roadshow-backup/`：deck（PPTX/PDF/PNG）、10 张配图、`holovoice-xr-showcase.mp4` 已离线下载
- [ ] 终端预开：仓库目录、`spacepro captions status`、CI 页面（离线可用本地 git/测试输出替代）
- [ ] U 盘备份 deck 与视频；本文件打印一份
- [ ] 手机伴侣备用机已配对页面打开、麦克风权限正常

**彩排**
- [ ] 完整计时彩排 ≥3 轮，最快/最慢时间记录在案（目标 2:50–2:58）
- [ ] C2 双人名场面在舞台灯光下验证锚定；C6 四定位切换各一次
- [ ] 兜底演练一次：模拟「点开始无反应」走 L1；模拟「投屏断」走 L4；B 计划视频能 10 秒内全屏播放
- [ ] 主讲能脱稿讲 §1.2；保障人熟悉 §4 决策表与命令；A/B 熟悉 §1.3 台词

**赛后归档**
- [ ] 收集头显内录屏 + 外部机位录像 + 保障人日志，按 T06/T08 清单拍摄 6 张详情图候选
- [ ] 执行 30 分钟 AC-07 浸泡并归档脱敏报告；回填 `store/ASSET_MANIFEST.md` 状态并跑 `python3 store/validate_store.py --strict` 与 `make audit`
- [ ] 把现场评委问题与真机发现回流 `docs/iterate/HOLOVOICE_BACKLOG.md` 与缺陷台账

---

*本套件由路演工作流生成，事实陈述与 `/Users/ln/Developer/Personal/_wt/holovoice/integrate` 集成分支及公开 Release v0.2.0 对齐；凡标注「真机待验/渲染帧」之处均未冒充真机证据。祝决赛顺利。*
