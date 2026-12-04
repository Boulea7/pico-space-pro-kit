# PhotoSpace 空间相册 — PICO Space Program 决赛路演套件（技术与生态线）

> **交付文件**：`docs/roadshow/photospace-xr-tech.md`（pico-space-pro-kit-claude 工作树）
> **作品仓库**：<https://github.com/Boulea7/photospace-xr>（PUBLIC，Apache-2.0；比赛提交当天以 `git rev-parse main` 的最新提交为准，首次发布头 `7cccef720512d7416dbca46a5f8ba596fd2a61ee`，台账见 `docs/PUBLISHED_REPOS.md`）
> **叙事角度（本套件专属）**：**技术与生态驱动 —— PICO Space Pro 独有能力 × 开源生态飞轮**。
> 与作品仓内 `docs/ROADSHOW.md`（通用分镜 + 10 问）互补：本文件面向**决赛现场真机演示**，强化「为什么只有 Space Pro 能承载」「为什么这套东西是开源生态的一环而不是一次性 Demo」两条主线，并给出逐秒脚本、8 页幻灯片、真机 SOP 与故障兜底、10 个刁钻问答。
>
> **证据口径（上台前必须内化）**：
> 1. 所有 `store/screens/real-*.png` 与 `store/detail-*.jpg` 是 **Roborazzi/Robolectric 在 JVM 上渲染的真实 Compose 界面树**（生产控制器 + 确定性夹具），不是 Space Pro 实拍；脚本中凡展示这些帧，口径统一为「真实界面渲染帧」。
> 2. 工程已在本机通过 `testDebugUnitTest assembleRelease`：**41 个测试类、229 个测试 0 失败**；spatial-lint strict 135 文件 0 error/0 warning；Vibe Lab checker FAIL 0。
> 3. **MR Full Space 真实平面锚定挂墙（Stage）本快照未实现**；窗内相册墙、墙框持久化与 `WallLayoutPolicy` 已实现并测试。台上不演示不存在的入口，被问到时按 Q3 诚实回答。
> 4. 真机立体融合主观质量、MiDaS 真机时延/热、GLES 90Hz 生命周期、30 分钟 soak 是**赛前在 Space Pro 上的验收项**（协议见作品仓 `docs/SOAK_CHECKLIST.md`）；本套件的真机 SOP 与兜底即围绕闭环这些项设计。
> 5. **合规红线**：讲稿、幻灯片、问答、演示素材中**不得出现任何第三方虚构 IP 名或对标产品名**（任务书列明的赛博风格网络术语、科幻作品角色/组织名、虚构城市名等一律不写、不念、不上屏；完整替换表见 kit 仓 `docs/IP_RENAME_MAP.md`）；样片全部为 CC0（Poly Haven）或仓内脚本确定性原创，素材 SHA-256 台账见 `ASSET_CREDITS.md`。

---

## 0. 一页总览

- **一句话故事**：PhotoSpace 把普通照片、原生 SBS/JPS/MPO 立体照片与 equirect 360° 全景，放进 PICO Space Pro 两个可同屏的白色液态玻璃窗口；核心立体/深度/全景管线全部在端侧、全离线、零网络权限，产品代码 Apache-2.0 开源，并生长在作者 16 款 XR 开源应用共享的设计令牌、测试截图与质量门禁基建之上。
- **技术主线三支柱**：
  1. **Space Pro 独有能力的深度使用**：双 4K 90Hz Micro-OLED 双眼分屏 → 原生立体直出；SM8850P（3nm Oryon + Adreno 840 + Hexagon NPU）+ PICO Luna 协处理器 → 端侧深度与 GLES2 球面；PICO OS 6 Shared Space + Spatial SDK 6.3.4 Spatial Compose → 双 `WindowContainer` + Subwindow + Augment 胶囊；注视捏合 / 6DoF 手柄 / 物理键盘三通道等价；国行 GMS-Free 固件 → 全栈自包含、无 Google 依赖。
  2. **可验证的硬核管线**：MPO/MPF 结构解析 + 双管线严格分离（原生不二次转换）；确定性 CPU QuickDepth + DIBR（视差上限单眼宽 2%）+ 可选 MiDaS/LiteRT 自动回退；纯 Kotlin 球面数学 + GLES2 渲染器 + Compose Canvas 三级全景路径；帧版本取消 + `FrameLedger` 台账保证过期结果 0 发布。
  3. **开源生态飞轮**：Apache-2.0 产品代码 + MIT vendored 立体内核；GitHub 公开仓 + 完整提交史 + CI 三 job；与 OpenStereo 共用立体内核、与 WordSpace/FocusSpace/SpatialFiles 共用 Glass v1 语言与 i18n/截图/checker 管线、vibelab-starter 开放检查器、TraceSpace 的 Apache-2.0 Stage 桥是 MR 挂墙的现成下一步。
- **3 分钟时间分配**：开场与定位 32s（0:00–0:32）→ 生态宣言 18s（0:32–0:50）→ 真机演示三段 94s（0:50–2:24：W1 库 22s / W2 原生立体 26s / 深度与全景 28s / 视觉交互墙 18s）→ 工程与生态闭环 22s（2:24–2:46）→ 收尾 14s（2:46–3:00）。
- **兜底原则**：真机为主、键盘/手柄降级输入为辅、真实渲染帧大图为最后防线；任何故障 **15 秒内**切换，切的时候有现成转场话术，绝不冷场。
- **评分映射一句话**：创新靠双管线立体 + 三类全景 + 帧调度；视觉靠白色液态玻璃与 12 帧真实渲染；交互靠双窗口 + 三通道等价 + 无障碍；功能靠导入/格式/持久化/双语完整闭环；完成度靠 229 测试 + 门禁 + 9 张物料 + CI；路演靠本套件的秒级脚本与三级兜底。

---

## 1. 叙事策略：技术与生态驱动

### 1.1 为什么选这条叙事线

决赛评委一天看大量作品，「又一个照片相册」是最容易被归类的第一印象。本套件用两个反差点建立记忆：

1. **技术反差**：多数参赛作品在 PICO 上只做单窗口 2D 面板；PhotoSpace 把 Space Pro 的**双眼显示、空间多窗、端侧算力、三通道输入**四项独有能力全部用在照片这一个高频场景上，并且每条技术路径都有测试或构建证据，不是 PPT 架构。
2. **生态反差**：多数参赛作品是比赛期临时仓；PhotoSpace 是一个**公开开源 XR 产品矩阵**中的成熟节点——共享设计系统、共享测试截图管线、共享静态检查器、共享立体内核、共享 MR Stage 桥。评委看到的不是一个孤立 Demo，而是一套可复用、可审计、可持续演进的开源空间计算工程体系。

叙事节奏遵循「**设备能力 → 产品落点 → 真机证据 → 工程与生态背书 → 愿景收束**」，每 30 秒至少给评委一个可记录的硬事实（数字、路径、现场操作）。

### 1.2 评分项 → 技术/生态证据映射

| 评分项（分值） | 本线主打证据（只声明已存在） | 台上展示点 | 诚实边界（被追问时主动口径） |
| --- | --- | --- | --- |
| 创新（25） | 双管线立体：`StereoFormatDetector`+`MpoParser` 识别 SBS/JPS/MPO，native 左右帧直出分眼、不经 DIBR（`ViewPipelinePolicyTest` 锁定）；普通图 QuickDepth 确定性 CPU 估深 + DIBR 重投影 + 可选 MiDaS/LiteRT 回退；全景三路径（`PanoramaMath` 纯 Kotlin 契约 / `PanoramaRenderer` GLES2 48×24 球面 / `PanoramaHost` Canvas 降级）；`VersionGate`+`FrameLedger` 帧令牌台账 | 脚本 S5/S6；Slide 5/6；可口头报「视差上限锁单眼宽 2%」「过期帧 0 发布」 | MR 平面锚定墙 Stage 未实现；MiDaS 权重不入库、真机效果未验 |
| 界面视觉（15） | PICO 白色液态玻璃令牌 `tokens/PhotoTokens.kt`：暖奶白四层玻璃、1.5dp 白/金渐变反光边、暖墨文字浅面对比 ≥4.5:1、专注蓝 `#2E5BFF`（白字 5.2:1）、暖金 `#8A6418` 品牌身份 + 原创暖木相框；全工程无黑边/近黑整窗底；12 帧真实 Compose 渲染逐张目检；R1001 三层 1024 图标 + SDF | 脚本 S7；Slide 7；`store/detail-5.jpg`、`real-w1-settings-zh.png` | 截图为 JVM 渲染非真机；玻璃折射/阴影的真机观感待头显复验 |
| 交互体验（15） | 两个真实 Spatial `WindowContainer`（W1 1280×820dp、W2 1180×860dp）+ 两个 380dp Subwindow + Augment 胶囊，共享进程级 `PhotoSpaceController` StateFlow；三通道等价键位表（`platform/KeyBindings.kt`，`KeyBindingsTest` 等锁定）；热区 ≥60dp + semantics；三档字号/实底高对比/减少动效/触觉音效开关；分层返回 `BackPriorityResolver` | 脚本 S4–S7 全程真机操作；现场可切 English | 凝视捏合/手柄的真机自然度、空间音频真机表现属 soak 验收；`vibelab.yaml` 只勾 `controller_support` |
| 功能设计（25） | SAF 多选持久授权 + VIEW/SEND + GazeDrop 收件；串行 `ImportQueue` 状态机 + 坏文件报告；320px 缩略图 LRU（磁盘约 200MB 上限）；三 JSON 原子写（tmp+fsync+.bak+损坏隔离）；每照片偏好合并写；格式矩阵 + 手动覆盖记忆；全景 yaw/pitch/FOV 60–120/5°/s 自动转；相册墙 + 3/5/10s 轮播；中英全键表 + `I18nCompletenessTest`；14 条随包样片（6 CC0 equirect + 7 原创层次 + 1 原创 SBS）+ 3 原创音效 | 脚本 S4/S7；Slide 4/7；Q5/Q7 可要求看测试 | 视频/空间视频 v1.1 不入口；中文 IME 真机未验（演示不现场搜索输入） |
| 完成度（10） | Release APK 约 32.8MiB、仅 arm64-v8a、zipalign `-P 16` 与 ELF `p_align≥0x4000` 通过（对齐 Android 16/Space Pro 强校验）；229 测试 0 失败（含 `PhotoSoakSimulationTest` 1800 虚拟秒 4 项、12 Roborazzi 截图）；spatial-lint 0/0；vibelab PASS 26/FAIL 0；Python 工具 63 测试；`check_assets.py` 18 条台账；CI 三 job；商店 9 图 + R1001 资源齐备；README/SPEC/PRIVACY/vibelab 口径一致；仓库公开 | 脚本 S8；Slide 8；Q1/Q8/Q10 | 无真机 instrumented/soak 报告；Release 默认未签名（本机用 debug 签名或 `-Pvibelab.localDebugSigning=true`）；法律主体占位按提交表单要求由用户填写 |
| 路演（10） | 本套件：180 秒逐秒脚本 + 8 页大纲 + 真机 SOP + 三级兜底 + 10 问；所有画面来自真实代码路径或真实渲染帧；赛前按 `SOAK_CHECKLIST.md` 完成至少一轮真机彩排并录制备用视频 | 全程按表走场 | 赛前必须完成真机彩排与兜底视频录制（见 §8） |

### 1.3 与作品仓 `docs/ROADSHOW.md` 的分工

- `photospace-xr/docs/ROADSHOW.md`：仓库自带的通用 3 分钟套件，以「JVM 真实帧 + 键盘路径」为推荐主路径，含完整评分映射与 10 问。
- 本文件（`pico-space-pro-kit-claude/docs/roadshow/photospace-xr-tech.md`）：**决赛现场真机演示版**，叙事切到技术与生态线，脚本按秒编排真机操作与投屏切换，兜底细化到「设备没反应」的 12 种症状决策表，问答更尖锐并加入生态/设备独有性维度。两份文件口径一致、数字一致；彩排时两份都打开，本文件为主脚本。

---

## 2. 逐秒脚本（0:00–3:00）

### 2.1 时间预算总表（合计 180 秒）

| 段 | 时间码 | 时长 | 环节 | 主画面 | 演示强度 |
| --- | --- | --- | --- | --- | --- |
| S1 | 0:00–0:12 | 12s | 开场钩子 + 作品定位 | Slide 1 / `poster-2560x1440.jpg` | 纯讲 |
| S2 | 0:12–0:32 | 20s | 问题：三类照片被平面压扁；Space Pro 四项独有能力 | Slide 2 + W1 真机投屏待命 | 纯讲 + 手势示意 |
| S3 | 0:32–0:50 | 18s | 生态宣言：公开仓、许可、矩阵、共享基建 | Slide 3（仓库页/方海报） | 纯讲 |
| S4 | 0:50–1:12 | 22s | 真机演示 W1：库窗、样片网格、角标、三通道 | 头显投屏 W1 | 真机操作 |
| S5 | 1:12–1:38 | 26s | 真机演示 W2：原生 SBS 直出分眼、换眼、并排 | 头显投屏 W2 | 真机操作（核心） |
| S6 | 1:38–2:06 | 28s | 端侧 2D→3D 深度 + 360° 全景 | W2 调整面板 / 全景 | 真机操作（核心） |
| S7 | 2:06–2:24 | 18s | 白色液态玻璃、中英切换、无障碍、相册墙 | W1 墙视图 / 设置 | 真机快操作 |
| S8 | 2:24–2:46 | 22s | 工程门禁与开源生态闭环、MR 诚实路线 | Slide 8 + 测试/CI 证据 | 纯讲 + 可选切终端 |
| S9 | 2:46–3:00 | 14s | 收尾：愿景 + 仓库地址 + 致谢 | Slide 1/8 锁版 | 纯讲 |

> 语速校准：中文路演清晰语速约 4–4.5 字/秒；下表讲稿按此密度编写，括号内为建议停顿。彩排用手机秒表卡每段到达时间；**硬检查点：0:50 必须进入 W1 真机画面，1:12 必须打开 W2，2:24 必须回到讲解页**。落后超过 10 秒时按 §4.8 压缩方案砍 S7 的设置细节与 S8 的部分数字。

### 2.2 逐秒分镜脚本（讲稿 + 同步画面/操作）

> 列含义：**时间码**为该 beat 的起止秒；**讲稿**为可直接念的逐字稿（`/` 表示短停顿）；**画面/操作**中「大屏」指赛场投屏，「真机」指讲者佩戴/手持的 Space Pro。所有操作同时有键盘等价键（见 §4.3）。

#### S1 开场（0:00–0:12）

| 时间码 | 讲稿（逐字） | 同步画面 / 操作 |
| --- | --- | --- |
| 0:00–0:06 | 「各位评委老师好，我是 Boulea7。/ 今天带来的作品叫 **PhotoSpace 空间相册**。」 | 大屏停在 Slide 1：`store/poster-2560x1440.jpg` 全屏（标题「空间相册 PhotoSpace」+ 能力胶囊 + W1 墙帧）。讲者站定，手持手柄或蓝牙键盘，不戴头显也可开场（若赛场要求全程佩戴，则开场前已戴好、投屏已通）。 |
| 0:06–0:12 | 「它是为 **PICO Space Pro** 原生打造的空间照片引擎：/ 全离线、无账号、主程序不声明网络权限，/ 产品代码 Apache-2.0 完全开源。」 | 大屏右下角或 Slide 1 底部可见 `github.com/Boulea7/photospace-xr · v0.1.0`。讲者可抬手示意身后大屏。 |

#### S2 问题与设备独有能力（0:12–0:32）

| 时间码 | 讲稿（逐字） | 同步画面 / 操作 |
| --- | --- | --- |
| 0:12–0:20 | 「每个人手机里都有三类照片：/ 普通照片、左右格式的原生立体照片、还有 360 度全景。/ 在平面相册里，它们要么被压扁，要么根本没有正确的观看方式。」 | 切 Slide 2：左侧三类照片图标要点；右侧配图 `store/screens/real-w1-grid-zh.png`（网格中 360/3D 文字角标清晰可见）。讲者手势：双手比出双眼分屏。 |
| 0:20–0:32 | 「而 Space Pro 给了这三类照片唯一正确的画布：/ 双 4K、90Hz 的 Micro-OLED 直接驱动双眼分屏；/ SM8850P 的 Oryon 八核加 Adreno 840，跑得动端侧深度估计和 GLES 球面渲染；/ PICO Luna 协处理器分担空间追踪，OS 6 的 Shared Space 让两个真实窗口同屏。/ 加上国行固件没有 GMS，我们的整条技术栈必须百分之百自包含——这正是 PhotoSpace 的设计起点。」 | Slide 2 要点逐条高亮（建议幻灯片做 4 条逐条出现动画）：①双 4K 90Hz Micro-OLED ②SM8850P + Adreno 840 + Hexagon NPU / PICO Luna ③Shared Space 双 WindowContainer ④GMS-Free 全离线。硬件数字来源：`pico-space-pro-kit-claude/docs/SM8850P_OFFLINE_BENCHMARKS.md`（量产 B3110 只读实测）。0:30 保障人员确认头显 W1 已在首屏（随包样片网格）。 |

#### S3 生态宣言（0:32–0:50）

| 时间码 | 讲稿（逐字） | 同步画面 / 操作 |
| --- | --- | --- |
| 0:32–0:41 | 「先交代生态背景：PhotoSpace 不是比赛期的临时仓库。/ 它的代码在 GitHub 公开，Apache-2.0 许可，有完整提交史和三个 CI 作业；/ 它是我在 PICO 方向公开的 16 款 XR 应用之一。」 | 切 Slide 3：左半放 GitHub 仓库页截图（赛前用浏览器打开 <https://github.com/Boulea7/photospace-xr> 截图，存 `docs/roadshow/assets/photospace-github.png`；若未备截图则用 `store/square-poster-1024.jpg` 品牌锁版）；右半列生态矩阵 logo/名称文字。 |
| 0:41–0:50 | 「这些作品共享同一套白色液态玻璃设计令牌、同一套中英双语键表完整性测试、同一套 Compose 截图管线和开源的 Vibe Lab 检查器；/ PhotoSpace 的立体内核还和开源工具 OpenStereo 共用。/ 也就是说，今天台上的每一个能力，背后都是一条被十几个仓库反复验证的工程流水线。」 | Slide 3 生态飞轮图（文字版即可）：`vibelab-starter`（检查器/模板）→ Glass v1 令牌（WordSpace/FocusSpace/SpatialFiles/PhotoSpace）→ Roborazzi 截图 + spatial-lint + CI → 立体内核（PhotoSpace ↔ OpenStereo）→ Stage 桥（TraceSpace）。路径证据：`docs/PUBLISHED_REPOS.md`、`photospace-xr/THIRD_PARTY_NOTICES.md`。 |

#### S4 真机演示 W1 相册库（0:50–1:12）

> 从这里开始大屏切**头显实时投屏**（若投屏未就绪，立即按 §4.5 切 `store/detail-1.jpg` 并使用兜底话术）。

| 时间码 | 讲稿（逐字） | 同步画面 / 操作 |
| --- | --- | --- |
| 0:50–0:56 | 「现在是真机画面。/ 启动没有任何权限弹窗，首屏就是 14 张随包样片：/ 6 张来自 Poly Haven 的 CC0 全景、7 张仓内脚本生成的原创层次图、1 张原创 SBS。」 | 大屏：W1 `MainPlanarWindow`（1280×820dp）。**操作 D1**：头显冷启/已在 W1；讲者注视网格第一张卡片，卡片 hover 高亮（或手柄射线指向）。保障人员盯投屏。 |
| 0:56–1:03 | 「左侧来源栏按 CC0 样片、原创习作、GazeDrop 收件、收藏、全景、立体过滤，带数量；/ 卡片角标用文字写着 360、3D 和星标，不只靠颜色——这是无障碍要求。」 | **操作 D2**：手柄射线（或键盘 `Tab` 聚焦 + 方向键）依次扫过侧栏「全景」「立体」，网格过滤；再回到「全部照片」。若用键盘：`Tab` 到侧栏，`↑/↓` 移动。 |
| 1:03–1:08 | 「所有可点区域热区不小于 60dp；/ 注视加裸手捏合、手柄射线加扳机、物理键盘，三条通道对每个动作等价。」 | **操作 D3**：演示一次注视捏合（注视一张卡片 → 捏合）；若现场手势不稳，立即改键盘 `Enter` 打开，口中不停：「我们也可以用键盘，Enter 打开。」 |
| 1:08–1:12 | 「打开一张立体样片——第二个空间窗口 W2 同步出现。」 | **操作 D4**：`Enter`/扳机打开 `orig_sbs_pair` 卡片；W2 `photo_viewer`（1180×860dp）幂等打开，Augment 胶囊显示文件名与「第 n/N 张」。**硬检查点 1:12 W2 必须在屏**；若未出现，按 §4.6 症状 6 处置。 |

#### S5 W2 原生立体双管线（1:12–1:38）

| 时间码 | 讲稿（逐字） | 同步画面 / 操作 |
| --- | --- | --- |
| 1:12–1:20 | 「这是一张原生 SBS 立体照片。/ 注意我们的管线策略：文件名标记加上 MPO 的 APP2/MPF 目录结构解析，确认它是原生立体后，左右帧直接组成双眼画面分眼输出，**不做第二次深度转换**——原生的精度不被算法破坏。」 | 大屏 W2：`real-w2-native-sbs-zh.png` 同款画面（青绿色山峦 + 双太阳的原创 SBS 夹具），左右半幅清晰可见。**操作 D5**：让画面停留 2s 给评委看分眼；可按 `V` 切并排预览（普通图像显示完整 SBS 对图与中缝），大屏最适合展示。 |
| 1:20–1:27 | 「如果左右眼顺序反了，按 X 一键交换眼序；/ 每张照片的模式、强度、眼序、视角都会单独记忆，下次打开还是你的设置。」 | **操作 D6**：按 `X`（或点控制条眼序按钮）交换 LR/RL，再按一次恢复；Augment 胶囊/控制条状态变化。讲者可补一句：「这个偏好写在 `photo-prefs.json`，300 毫秒合并落盘，杀进程也不丢。」 |
| 1:27–1:33 | 「控制条是 PICO design 原生控件：/ 左右方向键翻页、空格轮播、F 收藏；/ 底部这行键位提示，在英文界面里同样完整。」 | **操作 D7**：按 `→` 翻到下一张（可翻到原创层次图 `orig_layer_01`），按 `Space` 启动/暂停轮播，按 `F` 收藏（星标填充）。动作节奏与台词对齐。 |
| 1:33–1:38 | 「立体内核是我们 vendored 的 MIT 开源内核，/ DIBR 重投影带遮挡补洞，视差上限锁在单眼宽度的 2%，从几何上压住出屏过度导致的眩晕。」 | 画面停在控制条；可切 `store/detail-2.jpg` 作为该段的高清佐证（若真机画面小/投屏压缩）。技术锚点：`media/StereoConverter.kt`、`ViewPipelinePolicyTest`、`StereoConverterTest`。 |

#### S6 端侧 2D→3D 与 360° 全景（1:38–2:06）

| 时间码 | 讲稿（逐字） | 同步画面 / 操作 |
| --- | --- | --- |
| 1:38–1:46 | 「那普通照片怎么办？默认原图双眼相同，绝不强行转 3D。/ 选择『快速』模式，是我们自己的确定性 CPU 估深加 DIBR 重投影——零模型、零网络、离线必可用，而且每一步都有 JVM 测试锁定。」 | **操作 D8**：打开一张 `orig_layer_01..07` 层次图（或任意普通图）；点模式分段「快速」（键盘可 `Tab` 到模式段或用鼠标? 现场用手柄点；键盘等价：聚焦控制条后方向键）。画面出现浅景深立体效果（投屏可见视差）。 |
| 1:46–1:53 | 「拖动强度滑块，0 到 1；视差缩放 0.5 到 1.5。/ 拖动时旧帧会被版本取消，只有最新结果发布——我们用帧令牌台账保证过期结果零发布，1800 虚拟秒的浸泡测试里台账始终平衡。」 | **操作 D9**：拖「立体强度」滑块从 45% 到 80% 再回 45%（手柄拖拽或聚焦后 `←/→`，`Shift` 加倍）；画面随动。大屏若看不清滑块，切 `store/detail-3.jpg`（英文深度控制帧，滑块数值清晰）。 |
| 1:53–1:58 | 「想要更高质量，可以选 MiDaS 端侧模型，经 LiteRT 推理，GPU 委托失败自动回退 XNNPACK 和 CPU；/ 但 33.5MB 权重按许可不进仓库，没有权重时自动回到快速估深——所以这个 App 永远可用，APK 只有 33MB。」 | 操作上不切 MiDaS（避免现场加载/发热不确定性）；口播即可。可展示 `app/src/main/assets/models/README.md`（说明权重放置约定）或 Slide 6 要点。 |
| 1:58–2:06 | 「最后是 360 全景：这张上海外滩的 equirect 样片，/ 拖拽改 yaw、pitch，FOV 60 到 120 度，还能 5 度每秒自动慢转。/ 渲染走纯 Kotlin 球面数学加 GLES2 球面器；万一 GL 生命周期失败，自动回退 Compose Canvas 视窗——三条腿走路。」 | **操作 D10**：打开 `cc0_pano_shanghai_bund.jpg`（侧栏「全景」或按 `P` 进全景模式）；在画面内拖拽转视角（或方向键，`Shift` 加倍）；拖 FOV 滑块到 120 再回 90；点自动慢转。观察投屏全景环绕。若 GL 降级，logcat 有 `PanoramaHost: panorama GL degraded to Canvas`，画面仍可拖——不解释、继续。 |

#### S7 视觉、交互无障碍与相册墙（2:06–2:24）

| 时间码 | 讲稿（逐字） | 同步画面 / 操作 |
| --- | --- | --- |
| 2:06–2:12 | 「视觉上我们按赛事视觉 rubric 做了 PICO 白色液态玻璃语言：/ 暖奶白四层半透玻璃、白金渐变反光边、暖墨文字在浅面上对比度超过 4.5 比 1，主强调是专注蓝；/ PhotoSpace 自己的身份，是画廊金品牌字标和原创暖木相框。」 | **操作 D11a**：按 `W` 或点控制条「挂墙/相册墙」? 注意：`W` 是「挂到墙上」（当前只推进阶段状态，**不要在台上按 W 期待 MR**）。切相册墙用 W1 顶栏「相册墙」切换按钮（手柄点或 `Tab`）。大屏显示 `WallGalleryView` 暖木相框错落墙（即 `store/detail-4.jpg` / `real-w1-wall-zh.png` 同款）。 |
| 2:12–2:18 | 「这是窗内相册墙：原创木框把照片挂上一面虚拟墙，3、5、10 秒轮播，hover 或捏合任意相框直接打开 W2——和网格是同一个库、同一套状态。」 | **操作 D11b**：点顶栏播放钮启动墙轮播（或 `Space`）；让墙轮播 2–3 帧；捏合/扳机一个相框打开 W2，再 `Esc`/`S` 回到墙。 |
| 2:18–2:24 | 「一键中英即时切换、不重建 Activity；三档字号、实底高对比、减少动效、触觉和音效开关齐全。/ 每个主流程都有键盘等价路径——这既是无障碍，也是我们今天的演示保险。」 | **操作 D12**：回 W1，点顶栏「English」按钮（或键盘 `Tab` 聚焦后 `Enter`），界面即时切英文（对应 `real-w1-grid-en.png`）；再点回「中文」。若时间紧，只切一次英文即回。**硬检查点 2:24 切回 Slide 8 讲解页**。 |

#### S8 工程完成度与生态闭环（2:24–2:46）

| 时间码 | 讲稿（逐字） | 同步画面 / 操作 |
| --- | --- | --- |
| 2:24–2:33 | 「为什么敢说完成度？这是今天的质量账本：/ 229 个 JVM 测试全部通过，其中包括压缩 1800 虚拟秒的 30 分钟浸泡模拟和 12 张真实 Compose 截图测试；/ 严格模式 spatial-lint 扫描 135 个文件零错误，官方 Vibe Lab 检查器 FAIL 为 0，Python 工具 63 个测试，素材台账 18 条 SHA-256 全部一致。」 | 切 Slide 8（质量门禁页）：数字大字号排版。保障人员可在笔记本备好终端，若评委要求可现场跑 `./gradlew --offline testDebugUnitTest`（增量约 10–60 秒；Q&A 环节执行，不占脚本时间）。 |
| 2:33–2:40 | 「交付物本身也过了平台硬门槛：Release 包 32.8 MiB、仅 arm64-v8a，zipalign 16KB 对齐和 ELF 16KB 页对齐都校验通过——这正是 Android 16 和 Space Pro 商店的强校验项；/ 9 张商店图和 R1001 三层 3D 图标全部由脚本从真实渲染帧再生。」 | Slide 8 右侧放 `store/detail-6.jpg`（首启/空态/导入）或 CI 配置截图；可口头补充「CI 三个作业：JVM 测试与 APK、spatial-lint、Python 检查」。 |
| 2:40–2:46 | 「我们也清楚最大的未闭环项：Full Space 的真实平面锚定挂墙还在开发中，/ 墙框持久化和每墙不超过 6 框的布局策略已经测试就绪，TraceSpace 仓库里有 Apache-2.0 的 Stage 桥可以复用——这是提交后在 Space Pro 上的第一优先项，清单和判据已经写好。」 | 语气坦诚、不回避；Slide 8 路线图条：v0.1 面板双窗（已交付）→ v0.2 Stage 锚定墙（复用 TraceSpace 桥）→ 真机 soak 与实录视频。**不要**在台上点 W2「挂到墙上」。 |

#### S9 收尾（2:46–3:00）

| 时间码 | 讲稿（逐字） | 同步画面 / 操作 |
| --- | --- | --- |
| 2:46–2:54 | 「PhotoSpace 想证明一件事：/ 在 PICO Space Pro 上，一个离线、隐私可审计、开源的空间照片体验，完全可以达到商业级的完成度；/ 而它的每一行代码、每一张素材、每一个测试，都在 GitHub 上接受检验。」 | 切回 Slide 1 或 Slide 8 锁版（仓库地址 + 二维码可选）。讲者放慢语速。 |
| 2:54–3:00 | 「空间相册 PhotoSpace，谢谢各位评委，欢迎现场体验，也欢迎给我们提 Issue。」 | 鞠躬/示意；大屏停在 `poster-2560x1440.jpg`；讲者把设备/手柄交给体验区或进入 Q&A。计时员举牌 3:00。 |

### 2.3 真机演示段秒级操作 cue 表（0:50–2:24，供讲者与保障人员对表）

| 秒点 | 谁 | 动作 / 预期 | 失败信号 | 即时兜底 |
| --- | --- | --- | --- | --- |
| 0:50 | 讲者 | 确认大屏是 W1 网格（14 样片、侧栏可见） | 大屏仍是幻灯片/黑屏 | 保障切投屏源；讲者念 S4 第一句争取 10s；仍不行切 `detail-1.jpg` |
| 0:56 | 讲者 | 射线/键盘扫侧栏「全景」→ 网格过滤为 6 张 equirect | 侧栏无响应 | 改用 `Tab`+方向键；或直接口播过滤逻辑配 `real-w1-grid-zh.png` |
| 1:03 | 讲者 | 注视卡片高亮 → 捏合（或 `Enter`） | 捏合无反应 | 立即 `Enter`；话术「键盘是完整等价路径」 |
| 1:08 | 讲者 | 打开 `orig_sbs_pair`；W2 出现 | W2 未开 | 再按一次 `Enter`；保障 `adb shell am start` 兜底? 不——W2 是应用内窗口；若控制器状态异常，`Esc` 回根再 `Enter`；15s 不成切 `detail-2.jpg` |
| 1:12 | 讲者 | （硬检查点）W2 原生 SBS 分眼画面在屏 | 停在 W1 | 按 `S` 切换 W2 开关；或点卡片更多菜单 |
| 1:20 | 讲者 | `V` 并排预览 → 大屏可见完整 SBS 对图与中缝 | 无变化 | 点控制条并排按钮；口播结构解析 |
| 1:24 | 讲者 | `X` 换眼两次 | 眼序不变 | 点眼序按钮；不纠缠 |
| 1:27 | 讲者 | `→` 翻页、`Space` 轮播、`F` 收藏 | 键位无效（焦点不在窗口） | 鼠标? 现场无鼠标；点一下 W2 画面区获取焦点再按；或用手柄 |
| 1:38 | 讲者 | 打开原创层次图；模式切「快速」 | 模式切换无反应 | 手柄点分段控件；切 `detail-3.jpg` 讲深度管线 |
| 1:46 | 讲者 | 拖强度滑块 45%→80%→45% | 滑块不动/画面卡 | 聚焦滑块后 `→/←`（Shift 加倍）；若帧率明显卡顿，停拖，口播版本取消机制 |
| 1:58 | 讲者 | 打开外滩全景；拖拽转视角；FOV 拉 120；自动转 | 全景黑屏/不动 | 等 2s（GL 初始化）；若降级 Canvas 仍可拖；若全黑切 `real-w2-error-state-zh.png`? 不——切 `detail-3`/`detail-1` 并转 Q&A 式讲解 |
| 2:06 | 讲者 | 回 W1 切「相册墙」；墙帧出现 | 墙视图空白 | 确认筛选为「全部照片」；重启? 不台上重启；切 `detail-4.jpg` |
| 2:12 | 讲者 | 墙轮播 + 捏合相框开 W2 + `Esc` 回墙 | 开 W2 失败 | 用网格路径重开；或直接展示 `detail-4.jpg` |
| 2:18 | 讲者 | 点 English → 界面英文；点回中文 | 语言按钮无反应 | 键盘 `Tab` 到顶栏语言钮 `Enter`；该 beat 可跳过 |
| 2:24 | 讲者 | （硬检查点）大屏切 Slide 8 | — | 保障人员负责切页；讲者开始 S8 |

### 2.4 讲稿全文（连读提词版，约 820 字，正常语速约 3 分钟含操作停顿）

> 用法：彩排时用手机录音卡时长；正式上场可把本段打印成大字提词卡或放在提词器。`【操作】` 标记处为动作间隙，不必念。

各位评委老师好，我是 Boulea7。今天带来的作品叫 PhotoSpace 空间相册——它是为 PICO Space Pro 原生打造的空间照片引擎：全离线、无账号、主程序不声明网络权限，产品代码 Apache-2.0 完全开源。

每个人手机里都有三类照片：普通照片、左右格式的原生立体照片、还有 360 度全景。在平面相册里，它们要么被压扁，要么根本没有正确的观看方式。而 Space Pro 给了这三类照片唯一正确的画布：双 4K、90Hz 的 Micro-OLED 直接驱动双眼分屏；SM8850P 的 Oryon 八核加 Adreno 840，跑得动端侧深度估计和 GLES 球面渲染；PICO Luna 协处理器分担空间追踪，OS 6 的 Shared Space 让两个真实窗口同屏。加上国行固件没有 GMS，我们的整条技术栈必须百分之百自包含——这正是 PhotoSpace 的设计起点。

先交代生态背景：PhotoSpace 不是比赛期的临时仓库。它的代码在 GitHub 公开，Apache-2.0 许可，有完整提交史和三个 CI 作业；它是我在 PICO 方向公开的 16 款 XR 应用之一。这些作品共享同一套白色液态玻璃设计令牌、同一套中英双语键表完整性测试、同一套 Compose 截图管线和开源的 Vibe Lab 检查器；PhotoSpace 的立体内核还和开源工具 OpenStereo 共用。也就是说，今天台上的每一个能力，背后都是一条被十几个仓库反复验证的工程流水线。

【操作：进入 W1】现在是真机画面。启动没有任何权限弹窗，首屏就是 14 张随包样片：6 张来自 Poly Haven 的 CC0 全景、7 张仓内脚本生成的原创层次图、1 张原创 SBS。左侧来源栏按来源、收藏、全景、立体过滤，带数量；卡片角标用文字写着 360、3D 和星标，不只靠颜色。所有可点区域热区不小于 60dp；注视加裸手捏合、手柄射线加扳机、物理键盘，三条通道对每个动作等价。

【操作：打开 SBS → V → X → 翻页】这是一张原生 SBS 立体照片。我们的管线策略是：文件名标记加上 MPO 的 APP2/MPF 目录结构解析，确认原生立体后，左右帧直接组成双眼画面分眼输出，不做第二次深度转换——原生精度不被算法破坏。眼序反了按 X 一键交换，每张照片的模式、强度、眼序、视角都单独记忆。控制条是 PICO design 原生控件，方向键翻页、空格轮播、F 收藏。立体内核是 vendored 的 MIT 开源内核，DIBR 带遮挡补洞，视差上限锁在单眼宽度的 2%，从几何上压住过度出屏的眩晕风险。

【操作：快速深度拖滑块 → 全景拖拽】普通照片默认原图双眼相同，绝不强行转 3D。选「快速」是我们自己的确定性 CPU 估深加 DIBR，零模型、零网络、离线必可用，每一步都有测试锁定。拖强度滑块时，旧帧被版本取消，只有最新结果发布；帧令牌台账保证过期结果零发布。更高质量可选 MiDaS 端侧模型，权重不进仓库、缺失时自动回退，所以 APK 只有 33MB 且永远可用。全景用纯 Kotlin 球面数学加 GLES2 球面器，FOV 60 到 120 度、自动慢转，GL 失败自动回退 Canvas。

【操作：相册墙 → 中英切换】视觉上我们做了 PICO 白色液态玻璃语言：暖奶白四层半透玻璃、白金渐变反光边、暖墨文字对比度超过 4.5 比 1，PhotoSpace 的身份是画廊金字标和原创暖木相框。窗内相册墙用原创木框挂照片、支持轮播，捏合任意相框直接打开 W2。一键中英即时切换，三档字号、高对比、减少动效、触觉音效开关齐全；每个主流程都有键盘等价路径——这既是无障碍，也是今天的演示保险。

最后是质量账本：229 个 JVM 测试全绿，含 1800 虚拟秒的 30 分钟浸泡模拟和 12 张真实 Compose 截图；spatial-lint 135 文件零错误，Vibe Lab 检查 FAIL 0；Release 包 32.8MiB，通过 16KB 对齐校验；9 张商店图和 R1001 三层图标全部脚本再生。我们也清楚最大的未闭环项：Full Space 真实平面锚定挂墙还在开发，墙框持久化和每墙 6 框策略已测试就绪，TraceSpace 的 Apache-2.0 Stage 桥是现成复用路径。

PhotoSpace 想证明：在 PICO Space Pro 上，一个离线、隐私可审计、开源的空间照片体验，可以达到商业级完成度；它的每一行代码、每一张素材、每一个测试，都在 GitHub 上接受检验。空间相册 PhotoSpace，谢谢各位评委，欢迎现场体验，也欢迎提 Issue。

---

## 3. 幻灯片大纲（8 页以内，建议 16:9，与脚本 S1–S9 对应）

> 统一版式建议：沿用商店物料的白色液态玻璃语言（暖奶白底 `#FBF8F2`、暖墨字 `#23201A`、专注蓝 `#2E5BFF` 序号胶囊、画廊金 `#8A6418` 标题点缀）；每页右下角放 `github.com/Boulea7/photospace-xr` 小字；字号标题 ≥40pt、正文 ≥20pt（赛场大屏可读）。所有配图**直接从作品仓取真实文件**，不要用手绘 mock 或网图。
> 路径前缀：`PS=/Users/ln/Developer/Personal/photospace-xr`（另一台机器/云端取图用 `https://github.com/Boulea7/photospace-xr/blob/main/<仓内路径>?raw=true`）。

### Slide 1 — 封面：空间相册 PhotoSpace（技术与生态驱动）

- **标题**：空间相册 PhotoSpace —— 为 PICO Space Pro 原生打造的离线开源空间照片引擎
- **要点（副标题三胶囊）**：原生 SBS/JPS/MPO 分眼 · 端侧 2D→3D · 360° 全景双窗口 ｜ 全离线零 INTERNET · Apache-2.0 ｜ PICO Space Program 参赛作品 · Boulea7
- **配图来源路径**：`/Users/ln/Developer/Personal/photospace-xr/store/poster-2560x1440.jpg`（2560×1440，真实 W1 相册墙帧合成的官方海报，含标题与能力胶囊）；备选锁版 `/Users/ln/Developer/Personal/photospace-xr/store/square-poster-1024.jpg`
- **对应脚本**：S1（0:00–0:12）；**口播 12s**；**备注**：海报本身已含全部核心卖点，开场不要逐字念海报，只报定位与开源口径。

### Slide 2 — 为什么是 PICO Space Pro：三类照片 × 四项独有能力

- **标题**：平面相册装不下的三类照片，需要 Space Pro 的四项独有能力
- **要点**：
  1. 三类内容：普通照片 / 原生立体（SBS·JPS·MPO）/ equirect 360° 全景——平面管线只能压扁或错放；
  2. 双 4K 90Hz Micro-OLED → 双眼分屏是立体照片的正确画布；
  3. SM8850P（3nm Oryon 八核 + Adreno 840 + Hexagon NPU）+ PICO Luna 协处理器 → 端侧深度推理与 GLES2 球面；
  4. PICO OS 6 Shared Space + Spatial SDK 6.3.4 → 两个真实 WindowContainer 同屏；注视捏合 / 6DoF 手柄 / 键盘三通道；国行 GMS-Free → 全栈自包含。
- **配图来源路径**：主图 `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w1-grid-zh.png`（网格与 360/3D 文字角标）；硬件数字来源（幻灯片备注或页脚）`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/SM8850P_OFFLINE_BENCHMARKS.md` §1（量产 B3110 只读实测表）
- **对应脚本**：S2（0:12–0:32）；**口播 20s**；**备注**：硬件数字只报已实测项，不杜撰跑分；可加一行小字「设备基线：B3110 / Android 16 / PICO OS 6.3.0」。

### Slide 3 — 开源生态：一个仓库，一个矩阵，一套基建

- **标题**：不是比赛临时 Demo：16 款 XR 开源应用共享的工程体系
- **要点**：
  1. `github.com/Boulea7/photospace-xr` 公开仓，Apache-2.0（产品代码）+ MIT（vendored 立体内核），完整提交史 + CI 三 job；
  2. 同批次 16 款 XR 应用/工具公开仓（WordSpace、FocusSpace、SpatialFiles、TraceSpace、OpenStereo、SlideSpace、MusicSpace 等）+ 开源起手模板 `Boulea7/vibelab-starter`；
  3. 共享基建：Glass v1 白色液态玻璃令牌、中英键表完整性测试、Roborazzi 真实 Compose 截图管线、spatial-lint strict、Vibe Lab checker；
  4. 能力复用：立体内核 PhotoSpace ↔ OpenStereo 共用；MR Stage 桥复用 TraceSpace（Apache-2.0）。
- **配图来源路径**：首选赛前截取的 GitHub 仓库页（建议存 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/photospace-github.png`，截 `photospace-xr` 仓库首页含 Public 标识、提交数、Actions 绿勾、License）；无截图时用 `/Users/ln/Developer/Personal/photospace-xr/store/square-poster-1024.jpg` 与 `/Users/ln/Developer/Personal/photospace-xr/store/icon-1024.jpg`；矩阵台账 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md`
- **对应脚本**：S3（0:32–0:50）；**口播 18s**；**备注**：这一页是技术与生态线的题眼，讲「流水线被反复验证」而非罗列仓库名。

### Slide 4 — 双窗口空间拓扑：W1 库 × W2 查看器

- **标题**：两个真实空间窗口，一个进程级状态源
- **要点**：
  1. W1 `MainPlanarWindow` 1280×820dp Planar：懒加载网格、320px 缩略图 LRU、来源/格式/收藏侧栏与搜索、收藏、相册墙、3/5/10s 轮播、空态双 CTA、首启引导、设置 Subwindow；
  2. W2 `photo_viewer` 1180×860dp（固定 id、幂等打开）：双管线查看、控制条、380dp 调整 Subwindow、Augment 状态胶囊；
  3. W1/W2/Subwindow/胶囊收集同一 `PhotoSpaceController.state`（StateFlow），收藏/语言/偏好跨表面同次重组一致；
  4. 三通道等价：注视+捏合 / 手柄射线+扳机 / 物理键盘（`KeyBindings.kt` 全键位 + 测试锁定）。
- **配图来源路径**：`/Users/ln/Developer/Personal/photospace-xr/store/detail-1.jpg`（W1 网格合成详情图）+ `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w2-augment-capsule-zh.png`（W2 胶囊真实帧）；架构代码证据 `app/src/main/kotlin/io/github/boulea7/photospace/PhotoSpaceApp.kt`、`app/PhotoSpaceController.kt`
- **对应脚本**：S4（0:50–1:12）；**口播 22s（与真机操作重叠，幻灯片仅作大屏兜底/评委回看）**；**备注**：真机投屏为主，本页在投屏故障时作为主画面。

### Slide 5 — 核心技术 A：原生立体双管线

- **标题**：原生 SBS/JPS/MPO 直出分眼，绝不二次转换
- **要点**：
  1. 格式识别双保险：文件名标记（SBS/LR/RL/JPS/3D）+ 尺寸宽高比启发 + `MpoParser` 解析 JPEG APP2/MPF 目录与双帧偏移；
  2. `ViewPipelinePolicy` 严格分流：native → `StereoImage` SideBySide 直接分眼（测试断言不经 DIBR）；普通图 → depth/flat；
  3. LR/RL 一键交换并按照片持久化；并排预览（V）可在大屏核对中缝与视差；
  4. MIT 立体内核：DIBR 重投影 + 遮挡补洞 + 视差上限单眼宽 2%；每照片记忆模式/强度/视差/眼序。
- **配图来源路径**：`/Users/ln/Developer/Personal/photospace-xr/store/detail-2.jpg`（W2 原生 SBS 详情图，含四条要点版式与控制条）+ `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w2-native-sbs-zh.png`（原始真实帧）；代码 `core/format/MpoParser.kt`、`core/policy/ViewPipelinePolicy.kt`、`media/StereoConverter.kt`
- **对应脚本**：S5（1:12–1:38）；**口播 26s**；**备注**：`detail-2.jpg` 本身就是合格的单页幻灯片，可直接整页使用。

### Slide 6 — 核心技术 B：端侧 2D→3D 与 360° 全景

- **标题**：零模型必可用的深度兜底，与三条腿的全景渲染
- **要点**：
  1. 深度三档：确定性 CPU `QuickDepthEstimator`（零模型、JVM 锁定、离线必用）→ 可选 MiDaS Small 256 FP16（LiteRT 1.4.2，GPU→XNNPACK→CPU 回退；33.5MB 权重不入库，`tools/prepare_model.py` 固定修订 + SHA-256 复现）→ 用户自备灰度深度图；默认强度保守 0.45；
  2. 帧调度：`VersionGate` 双版本取消 + `FrameLedger` allocate/retain/recycle 不变量，soak 验证过期结果 0 发布；
  3. 全景：`PanoramaMath` 纯 Kotlin（yaw/pitch↔UV、pitch ±85°、FOV 60–120、48×24 网格）+ `PanoramaRenderer` GLES2（mipmap 回退、资源 dispose）+ `PanoramaHost` 失败自动降级 Compose Canvas；
  4. 硬件适配：arm64-v8a、16KB ELF 对齐、Adreno 840 GLES 3.2/Vulkan 1.4 基线；为 90Hz 合成器留核心与内存余量。
- **配图来源路径**：`/Users/ln/Developer/Personal/photospace-xr/store/detail-3.jpg`（英文深度控制 + 键位表详情图）+ `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w2-depth-controls-en.png`；全景证据 `core/panorama/PanoramaMath.kt`、`panorama/PanoramaRenderer.kt`、`ui/viewer/PanoramaHost.kt`、`app/src/test/.../panorama/PanoramaShaderContractTest.kt`
- **对应脚本**：S6（1:38–2:06）；**口播 28s**；**备注**：现场只演示 QuickDepth 与全景，不切 MiDaS。

### Slide 7 — 视觉语言与无障碍：白色液态玻璃 + 三通道等价

- **标题**：按赛事视觉 rubric 交付的 PICO 白色液态玻璃
- **要点**：
  1. 令牌集中 `tokens/PhotoTokens.kt`：暖奶白四层玻璃（`#DBFCFAF5` 等）、1.5dp 白/金渐变 EdgeLight + FaceLight 柔光 + 暖棕柔影；全工程无黑色/近黑边框或整窗底；
  2. 对比度：暖墨 `#23201A` 系文字浅面 ≥4.5:1；专注蓝 `#2E5BFF` 白字 5.2:1；画廊金 `#8A6418` 品牌字标 + 原创暖木相框身份；
  3. 无障碍：中英全键表即时切换（`I18nCompletenessTest` 锁 zh/en 一致）、三档字号、实底高对比、减少动效、触觉/音效开关；热区 ≥60dp + contentDescription；
  4. 反馈红线：hover 零震动零音效；原创合成 UI 音效 3 个（SHA 入台账），触觉走 PICO SDK 适配器。
- **配图来源路径**：`/Users/ln/Developer/Personal/photospace-xr/store/detail-5.jpg`（设置/双语/无障碍详情图）+ `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w1-settings-zh.png` + `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w1-grid-en.png`
- **对应脚本**：S7（2:06–2:24）；**口播 18s**；**备注**：若现场已真机切过英文，本页可快速带过。

### Slide 8 — 质量账本、开源闭环与路线图

- **标题**：229 个测试 + 全门禁 + 公开仓库：完成度可复现
- **要点（左：账本）**：
  - `testDebugUnitTest`：41 类 / 229 测试 / 0 失败（含 1800 虚拟秒 `PhotoSoakSimulationTest` 4 项、12 Roborazzi 截图、双语完整性、MPO/管线/全景契约）；
  - spatial-lint strict 135 文件 0 error/0 warning；vibelab_check PASS 26 · FAIL 0；Python 工具 63 测试；`check_assets.py` 18 条 SHA 台账；CI 三 job 全绿；
  - 交付：APK ≈32.8MiB arm64-v8a，zipalign `-P 16` + ELF 16KB 对齐；9 张商店图 + R1001 三层/SDF 图标脚本再生。
- **要点（右：路线图与生态）**：
  - v0.1（已交付）：双窗库/查看、双管线立体、深度与全景、导入与持久化、双语无障碍、商店物料；
  - v0.2（赛前/提交后第一优先）：Space Pro 真机 30 分钟 soak（`docs/SOAK_CHECKLIST.md` 协议）+ <3 分钟实录视频 + Full Space Stage 平面锚定挂墙（复用 TraceSpace Apache-2.0 Stage 桥；`WallFrameStore`/`WallLayoutPolicy` ≤6 框已就绪测试）；
  - 邀请：GitHub Issues / 现场体验 / 开源共建。
- **配图来源路径**：`/Users/ln/Developer/Personal/photospace-xr/store/detail-4.jpg`（相册墙英雄帧，作路线图「窗内墙已交付」配图）+ `/Users/ln/Developer/Personal/photospace-xr/store/detail-6.jpg`（首启/空态/导入闭环）；证据路径 `/Users/ln/Developer/Personal/photospace-xr/.github/workflows/ci.yml`、`/Users/ln/Developer/Personal/photospace-xr/docs/SOAK_CHECKLIST.md`、`/Users/ln/Developer/Personal/photospace-xr/vibelab.yaml`
- **对应脚本**：S8–S9（2:24–3:00）；**口播 36s**；**备注**：MR 缺口主动讲，把评委可能的追问变成加分的诚实与工程规划。

> 幻灯片制作检查：8 页整；每页配图均为仓内真实文件（先把上述图片拷到幻灯片工程或直接链接绝对路径）；导出 PDF + PPTX 双份放 U 盘与笔记本；字体嵌入或转曲；现场分辨率按 1920×1080 与 2560×1440 各试一次。

---

## 4. 真机演示步骤与失败兜底（决赛现场 SOP）

### 4.1 人员与物料分工

| 角色 | 职责 |
| --- | --- |
| 讲者（1 人） | 佩戴/操作 Space Pro、念脚本、控制节奏；双手优先用手柄或蓝牙键盘，不负责敲命令 |
| 保障（1 人，可由队友担任） | 赛前安装与签名、adb 与投屏、幻灯片切换、计时举牌、故障时执行 force-stop/重启/切兜底画面；持有本文件 §4.6 决策表 |
| 设备 | PICO Space Pro（B3110，电量 >80% 或接电）、左右手柄（满电/配对）、蓝牙键盘（已配对、电量足）、笔记本（装 adb、PICO 投屏/Connect、幻灯片与图片包）、U 盘（PDF/PPTX + 全部素材 + 备用 APK）、可选 USB-C 采集卡 |

### 4.2 赛前准备清单（T-60 分钟 → T-2 分钟）

**T-60～T-30（构建与安装，由保障在彩排机完成）**

```sh
# 1) 构建本机可安装包（二选一；在作品仓根目录执行）
cd /Users/ln/Developer/Personal/photospace-xr
export JAVA_HOME=$HOME/.local/share/mise/installs/java/temurin-21
export ANDROID_HOME=$HOME/Library/Android/sdk
./gradlew --offline assembleDebug                 # debug 已用 debug keystore 签名，最稳
# 或出本机签名 release：
./gradlew assembleRelease -Pvibelab.localDebugSigning=true

# 2) 核对设备（多 transport 时必须带 -s，避免 Multiple online devices）
adb devices -l
# 期望看到 model:B3110；USB / 127.0.0.1:15555 回环 / 局域网 :5555 任一在线即可

# 3) 安装（用实际 APK 路径；release 未签名包 app-release-unsigned.apk 不能直接装）
adb -s <transport> install -r app/build/outputs/apk/debug/app-debug.apk
# 记录候选版本证据（比赛提交当天还要以最新 main 重新构建签名）：
git rev-parse HEAD
shasum -a 256 app/build/outputs/apk/debug/app-debug.apk
```

**T-30～T-10（真机彩排一轮，按 §2.3 cue 表全程走）**

- [ ] 冷启计时：`adb shell am start -W -n io.github.boulea7.photospace/.platform.LaunchActivity`，目标 ≤3s 到 W1 可交互；`adb shell pidof io.github.boulea7.photospace` 有 PID。
- [ ] 按 §2.2 S4–S7 完整操作一遍：W1 过滤 → 开 SBS → V/X → 翻页收藏 → QuickDepth 滑块 → 全景拖拽/FOV/自动转 → 相册墙 → 中英切换。
- [ ] 用 `docs/SOAK_CHECKLIST.md` 的采样命令留一次基线（meminfo/gfxinfo/thermal/logcat）；确认无 `FATAL EXCEPTION`、无 `PanoramaHost degraded` 之外的异常。
- [ ] **录制 90–180 秒兜底实录视频**（彩排时用投屏录制或 `adb` 采集），内容覆盖 W1→SBS→深度→全景→墙；存笔记本与 U 盘。这是「设备彻底不可用」时的最高质量兜底。
- [ ] 准备真机样本：随包 14 样片足够主路径；若要用自有照片，赛前经 SAF/分享/GazeDrop 导入并确认在库（台上不做导入操作）。
- [ ] 配对蓝牙键盘并实测键位（`Enter/←/→/Space/F/X/V/P/W/S/G/Esc` 与滑块方向键）；手柄电量与配对确认。

**T-10～T-2（会场就位）**

- [ ] 头显电量 >80% 或接电；开启「勿扰/专注」，关闭无关后台与自动更新；确认时间与亮度。
- [ ] 投屏链路连通并在大屏看到头显画面（三条路径任选，见 §4.4）；幻灯片在笔记本全屏待命，Slide 1 与 Slide 8 可一键切换。
- [ ] 兜底图片包在笔记本打开为全屏图片浏览器（按顺序：`poster-2560x1440.jpg` → `detail-1.jpg` … `detail-6.jpg` → `screens/real-w2-native-sbs-zh.png` → `real-w2-depth-controls-en.png` → `real-w1-wall-zh.png`），U 盘另有一份。
- [ ] 笔记本终端备好（不现场跑构建）：`adb` 可用、日志命令可粘贴；`photospace-xr` 仓与 `docs/ROADSHOW.md`、本文件在编辑器打开。
- [ ] 讲者过一遍 §2.4 提词稿与 §4.7 转场话术；计时员就位（建议 2:30 举黄牌、2:50 举红牌、3:00 结束）。

### 4.3 上台真机主路径（D1–D12，与脚本秒点对应）

| 步 | 操作（首选输入） | 预期画面 | 对应时间码 | 键盘等价 |
| --- | --- | --- | --- | --- |
| D1 | 头显已在 W1；注视网格或手柄射线 | 14 样片网格、侧栏计数、顶栏按钮 | 0:50 | 启动后即此画面 |
| D2 | 射线/注视扫侧栏「全景」「立体」再回「全部照片」 | 网格过滤、角标 | 0:56 | `Tab` 聚焦侧栏 + `↑/↓` |
| D3 | 注视卡片高亮后裸手捏合 | 卡片打开流程 | 1:03 | `Tab` 到卡片 + `Enter` |
| D4 | 打开 `orig_sbs_pair` | W2 1180×860 窗口 + 胶囊 | 1:08 | `Enter` |
| D5 | 停留展示分眼；按并排预览 | SBS 左右半幅 / 完整对图中缝 | 1:12 | `V` |
| D6 | 交换眼序两次 | 左右半幅互换后恢复 | 1:20 | `X` |
| D7 | 翻页、轮播、收藏 | 换图、播放态、星标 | 1:27 | `←/→`、`Space`、`F` |
| D8 | 打开原创层次图；模式选「快速」 | 深度立体效果 | 1:38 | 聚焦控制条后方向键/`Tab` |
| D9 | 拖强度滑块 45%→80%→45% | 视差随动 | 1:46 | 聚焦滑块 `←/→`（`Shift` 加倍） |
| D10 | 打开外滩全景；拖拽；FOV 120；自动转 | 360 环绕、FOV 变化、慢转 | 1:58 | `P` 进全景；方向键（`Shift` 加倍） |
| D11 | 回 W1 切「相册墙」；轮播；捏合相框开 W2；返回 | 暖木相框墙 + 轮播 + 开图 | 2:06–2:18 | 顶栏切换；`Space`；`Enter`；`Esc` |
| D12 | 顶栏语言切 English 再切回 | 全界面即时双语 | 2:18 | `Tab` 到语言钮 + `Enter` |

返回优先级（`Esc`）：设置确认卡 → 导入报告 → W2 → W1 墙轮播 → 根退出；台上用 `Esc`/手柄 B/Y 逐层返回，不要连按。

### 4.4 投屏与录制路径（按赛场条件选一条主用 + 一条备用）

1. **赛场官方投屏/录屏**（首选）：按赛事现场提供的 PICO 投屏/采集方式接入；提前 10 分钟与技术台确认分辨率与音频。
2. **PICO 投屏 / PICO Connect → 笔记本**：头显与笔记本同网段（或 USB 网络），用 PICO 官方投屏到 Mac；kit 实测经验：无线回环 `127.0.0.1:15555` 与局域网 `:5555` 可作 adb 通道。
3. **adb 空间截图/采集（保障人员备用取证）**：
   ```sh
   # 空间截图（普通 screencap 可能失败，优先 --spatial）
   adb -s <transport> exec-out screencap --spatial --size 1280x720 -j > /tmp/photospace-shot.jpg
   # 若本机有 spacepro CLI：spacepro capture screenshot --spatial
   # HTTP-FLV 采集路径（设备 :13342）可出 3840x2160@约30fps（合成器对该路径封顶约30fps，是投屏上限而非原生上限）
   ```
   注意：屏幕录制/虚拟显示曾产出 0 字节文件，任何录制文件必须抽帧/`ffprobe` 核验后才能当兜底视频。

### 4.5 三级兜底体系

- **A 级 — 真机 live（主路径）**：Space Pro + 手柄/手势，大屏实时投屏。
- **B 级 — 真机 + 输入降级**：设备与 App 正常但手柄/手势/投屏任一异常时，改用**蓝牙键盘全等价操作**（键位是产品契约且有测试），或改用手柄；投屏异常时保障切 adb 截图/采集或让评委看头显内（仅小场合适配）。
- **C 级 — 真实渲染帧/实录视频（画面兜底）**：设备或 App 不可在 15–30 秒内恢复时，大屏切笔记本图片包（`store/detail-1..6.jpg` + `screens/real-*.png`，均为真实 Compose 渲染帧，口径如实说明）或播放彩排录制的 90–180 秒真机实录；讲者继续按脚本讲技术与生态，节奏不中断。Q&A 环节可现场重跑单测/截图测试作为代码证据。

### 4.6 故障决策表（「设备没反应」怎么办）

> 总纪律：**台上不调试超过 15 秒**；任何处置由保障人员在侧位执行，讲者用 §4.7 话术覆盖；同一故障第二次出现立即升一级兜底。所有 adb 命令带 `-s <transport>`。

| # | 症状 | 0–15s 处置（讲者/保障） | 升级与兜底 |
| --- | --- | --- | --- |
| 1 | 头显黑屏、唤醒无反应 | 讲者继续开场/讲解段（S1–S3 本就是纯讲）；保障按电源键唤醒、确认电量、摘戴距离传感器 | 仍无反应：长按电源 10s 重启；同时大屏切 Slide 1/3 与图片包；重启后用 `am start` 拉起；若有备用机/备用已装包则换设备 |
| 2 | 头显亮但大屏投屏没画面 | 保障检查投屏源/线缆/技术台输入；讲者不停，继续 S2/S3 | 30s 不成：大屏切笔记本图片包（C 级），话术 F1；讲者可继续描述操作，保障尝试 `screencap --spatial` 推图 |
| 3 | App 图标找不到/启动后停在加载 | 保障 `adb shell am start -W -n io.github.boulea7.photospace/.platform.LaunchActivity`；`adb shell pidof io.github.boulea7.photospace` | PID 无：`adb install -r` 重装 U 盘/笔记本内已签名 APK（约 30s）；仍失败切 C 级视频 |
| 4 | App 在前台但点击/捏合无响应 | 讲者改用键盘：先点一下窗口区获取焦点，`Esc` 一次再 `Enter`；保障看 logcat | 15s 无改善：保障 `adb shell am force-stop io.github.boulea7.photospace` 后 `am start`（样片在 assets，库 JSON 原子写，重启不丢）；讲者切 Slide 4 讲 20s 架构覆盖重启 |
| 5 | 手柄无射线/扳机无反应/断连 | 改用裸手注视捏合；或改用已配对蓝牙键盘（D1–D12 全部有键位） | 保障检查手柄电量与重连；本场后续全程键盘；话术 F2 |
| 6 | W2 第二窗口打不开 | 键盘 `Enter` 打开卡片；或按 `S` 切换 W2；`Esc` 回 W1 后重开 | 仍失败：大屏切 `store/detail-2.jpg`，按 S5 讲双管线（图中就是 W2 真实帧）；Q&A 可补代码路径 |
| 7 | 立体画面方向不对/评委反映不适 | 立即按 `X` 换眼；按 `V` 切并排预览让大屏展示 SBS 对图 | 不纠缠主观融合；转讲 MPO 解析与 2% 视差上限；如实说明融合质量是真机验收项 |
| 8 | 深度滑块卡顿/画面掉帧 | 停止连拖；模式切回「快速」（QuickDepth 轻量 CPU）；确认未选 MiDaS | 若选了 MiDaS 且慢：切「快速」；仍卡则翻页离开 W2，切全景或墙；logcat 留证赛后分析 |
| 9 | 全景黑屏/不渲染 | 等 2s（GLES 初始化）；拖拽试试（可能已降级 Canvas，logcat 有 `PanoramaHost ... degraded to Canvas`） | Canvas 也异常：按 `P` 退出全景，切 `detail-3.jpg` 讲三级渲染；不现场修 GL |
| 10 | 相册墙空白/切不过去 | 确认筛选在「全部照片」；用顶栏「相册墙」按钮（不是 W2 的 `W` 挂墙键） | 切 `store/detail-4.jpg`（相册墙合成详情图）讲墙策略与轮播 |
| 11 | 中英切换/搜索等输入异常 | 语言切换用键盘 `Tab`+`Enter`；演示不使用搜索框（避免中文 IME 变量） | 跳过 D12 英文现场切换，改用 `real-w1-grid-en.png` 佐证双语 |
| 12 | 设备被其他应用/多窗占用、画面混乱 | 保障 `am force-stop` 无关应用；回 PICO 主页后重新拉起 PhotoSpace；Shared Space 只保留本应用窗口 | 重启 App 主路径；时间不够则直接 C 级图片包走完 S4–S7 |
| 13 | 现场网络/Wi-Fi 异常 | 无需处置：PhotoSpace 主 Manifest 无 INTERNET，飞行模式下功能完整 | 可作为加分口播：「我们现在甚至可以开飞行模式」（若保障敢操作，可在 Q&A 演示；脚本中不安排） |
| 14 | 时间超时（计时员提示） | 按 §4.8 压缩；讲者跳到 S8 收尾句 | 若设备段严重超时：S7 整段跳过，S8 只报 229 测试与开源，S9 完整收尾 |

**崩溃/ANR 取证（保障，赛后用）**：`adb logcat -d | grep -E "FATAL EXCEPTION|ANR in|E AndroidRuntime|PanoramaHost|Stereo|LiteRT" | tail -100`；`adb shell dumpsys meminfo io.github.boulea7.photospace`；`adb shell dumpsys gfxinfo io.github.boulea7.photospace`。台上不分析、不道歉过度，一句「这个现象我们有完整日志和浸泡协议，赛后可以复盘」即可。

### 4.7 冷场急救转场话术（背熟）

- **F1 投屏故障切图**：「为了让各位评委看得更清楚，我们切到这组画面——它们是 PhotoSpace 真实 Compose 界面在测试管线里逐帧渲染的高清帧，和头显里运行的是同一套界面代码。」
- **F2 手柄故障切键盘**：「我们的三条输入通道是完全等价的，现在我用键盘完成同样的操作——方向键翻页、空格轮播、X 换眼。这也是我们无障碍设计的一部分。」
- **F3 App 重启覆盖**：「空间应用的状态都在单一控制器和原子写入的 JSON 里，重启后库、偏好、墙框都会恢复——这正是我们做损坏隔离和浸泡测试要保证的。」
- **F4 切兜底视频**：「现场设备的投屏链路有点状况，我们播放一段彩排时在 Space Pro 上录制的真实操作片段。」（仅当确有彩排实录视频；否则用图片包，不说「真机视频」。）
- **F5 被问住/未闭环项**：「这是个好问题，也是我们诚实列出的边界：当前快照里这项还没闭环，我们的实现/测试/复用路径是……，赛前清单和判据已经备好。」
- **F6 时间不够**：「核心演示就到这里，最后用 20 秒汇报工程账本和开源地址。」

### 4.8 超时压缩方案

- **标准版 3:00**：按 §2 全量。
- **压缩版 2:30（砍 30s）**：S2 硬件四点只报两点（双眼分屏 + 双窗口）；S3 生态压到 12s（只报公开仓 + 16 款矩阵 + 共享管线）；S7 只做相册墙 8s，跳过中英现场切换（用英文帧带过）；S8 数字只报 229 测试与 FAIL 0。
- **极限版 2:00（设备段只保两个名场面）**：S1+S2 合并 20s；S3 10s；S4 W1 15s（网格+Enter 开图）；S5 SBS 分眼 + V 并排 25s（最高优先级视觉名场面）；S6 深度滑块 15s + 全景一句带过配 `detail-3`；S8 15s；S9 10s。**必保**：SBS 双眼分屏画面、开源仓地址、229 测试口径、MR 诚实边界。

---

## 5. 评委 10 个刁钻问题与回答（技术与生态线）

> 回答原则：先给结论，再给证据路径，最后主动划边界。数字与仓库状态以比赛当天为准；不使用任何第三方 IP 名或对标产品名。

**Q1：GitHub 仓库是真的公开、有真实开发历史，还是为比赛临时生成的？**
是公开仓库，任何人可访问 `github.com/Boulea7/photospace-xr`（当前 visibility=PUBLIC，默认分支 main）。仓库有完整的 feat/fix/docs/chore 提交历史、`.github/workflows/ci.yml` 三个作业（Ubuntu + Temurin 21 跑测试与 APK、Node 22 跑 spatial-lint strict、Python 3.12 跑 checker 与工具测试），README/SPEC/PRIVACY/THIRD_PARTY_NOTICES/ASSET_CREDITS 与代码口径一致。首次发布提交 ID `7cccef720512d7416dbca46a5f8ba596fd2a61ee` 记录在套件台账 `docs/PUBLISHED_REPOS.md`；按赛事要求，提交表单填比赛当天最新 `git rev-parse main` 与当天构建签名的 APK。我们欢迎评委现在就用手机或电脑打开仓库看测试报告与提交记录。

**Q2：这套应用用普通 Android 平板或其他 XR 头显也能跑，凭什么说是 PICO Space Pro 独有能力驱动？**
核心业务逻辑确实写成纯 Kotlin（格式解析、管线策略、球面数学、轮播、 codec、墙策略都在 JVM 测试里），这是可移植性；但产品体验是**锚定 Space Pro 与 PICO OS 6 原生能力**构建的：① 使用 PICO Spatial SDK 6.3.4 Spatial Compose 的两个真实 `WindowContainer`（Manifest 声明 `MainPlanarWindow` 1280×820dp Planar 与 `photo_viewer` 1180×860dp）、两个 380dp Subwindow 与 Augment 胶囊，依赖 `pico.spatial.use_experimental_api=1`；② W2 立体输出走 PICO `StereoImage`/SideBySide 表面与 vendored 内核的 `StereoSurface`；③ 图标按 PXRC-R1001 交付三层 1024 + SDF 深度掩码；④ 全景 GLES2 路径针对 Adreno 840（GLES 3.2）与 90Hz 合成器设计，APK 做了 Android 16 要求的 16KB ELF 对齐；⑤ 输入完整接入 PICO design 控件的 gaze-hover/捏合与 6DoF 手柄，并为 PICO Spatial Audio/触觉留了适配器。我们在 `vibelab.yaml` 只声明代码与输入链已存在的 `controller_support`，没有夸大眼动/手势/MR 能力——这本身就是对平台能力边界的尊重。

**Q3：评分很看重 MR，你海报上的「相册墙」只是窗口里的 2D 相框列表，真正的空间挂墙在哪？这算不算误导？**
不算误导，但我要把边界讲清楚：今天演示的窗内相册墙（`WallGalleryView`，原创暖木相框错落布局、轮播、捏合打开 W2）是**完整可运行、可演示**的功能，12 帧真实渲染截图里有它，`WallLayoutPolicy`（每墙 ≤6 框、框距 0.3–1.2m、按宽高比定高）与 `WallFrameStore`（`wall-frames.json` 原子持久化）都有单测，浸泡模拟包含 12 组墙操作与第 7 框拒绝。但 Full Space 的 Stage 平面检测、锚点、AttachmentPanel 真实挂框（SPEC P13/P14）**这个快照确实没有实现**，W2「挂到墙上」目前只推进放置阶段状态；我们没有在 manifest 之外声称 MR，`vibelab.yaml` 也没有勾选 `mixed_reality`，商店文案与本套件都明确标注它是头显验收/开发项。下一步不是从零开始：同作者的 TraceSpace 仓库已有 Apache-2.0 的 PICO Stage 桥与标定经验，PhotoSpace 会复用它接上 `WallFrame` 模型；赛前 30 分钟 soak 协议（`docs/SOAK_CHECKLIST.md`）已把 MR 墙轮列为第 7 轮。我们宁可在台上承认这一项未闭环，也不用概念视频冒充成品。

**Q4：普通照片用 AI 转 3D，会不会是伪立体、反而引起眩晕？你的深度质量怎么验证？**
我们用架构而不是承诺来控制风险。第一，双管线严格分离：原生 SBS/JPS/MPO 经结构识别后直接分眼，**不经过任何深度转换**，有测试断言 `ViewPipelinePolicy` 对 native 文件选择 native 路径。第二，普通图默认 flat（强度 0 时两眼相同），用户主动选深度才合成；快速估深是本仓确定性 CPU 算法，结果可复现、有 `QuickDepthEstimatorTest`/`DepthPipelineFallbackTest` 锁定；MiDaS 是可选增强，权重缺失自动回退。第三，几何安全钳制：DIBR 重投影带遮挡补洞，视差上限在内核锁为单眼宽度的 2%，强度默认保守 0.45、视差缩放区间 0.5–1.5，且参数按照片记忆。第四，我们不提前承诺佩戴融合的主观质量——分眼方向、融合舒适度是 Space Pro 真机验收项（soak 风险表 R1/R2），彩排会用 ≥3 张 SBS、≥3 张 JPS、≥1 个 MPO 逐张核对。对「伪 3D」的批评，我们的回答是：把原生立体和合成立体做成用户可辨、可回退、可微调的两条明确路径，而不是对所有照片强制一种处理。

**Q5：双窗口 + GLES 全景 + 端侧深度同时跑，在 Space Pro 上的帧率、内存和发热怎么保证？30 分钟会不会被系统杀掉？**
我们有两层证据。主机层：`PhotoSoakSimulationTest` 注入假时钟压缩 1800 虚拟秒，跑 180 次导入（含 9 坏文件）、约 225 次开图、1100+ 强度增量、300 步全景拖拽、W2 开关 30 次、设置 20 次、语言 10 次、12 组墙操作和三个时间点杀进程重建，断言无异常、队列排空、`FrameLedger` allocated=retained、墙框 ≤6、重建后记录一致，4 个测试全绿。工程层：默认 QuickDepth 是轻量 CPU 确定性算法，不常驻大模型；MiDaS 权重不随包、按需加载且有后端回退；APK 仅 32.8MiB、arm64-only、16KB 对齐，减少加载与页错误。我们也清楚 Space Pro 在 Shared Space 多窗下实时 `MemAvailable` 约 4.25GB（kit 的 `SM8850P_OFFLINE_BENCHMARKS.md` 实测），所以不做重型常驻模型。真机层：`SOAK_CHECKLIST.md` 规定每 5 分钟采样 `dumpsys meminfo/gfxinfo/thermalservice` 与 logcat，判据是 90Hz 下 App 帧 ≥80fps、Janky <5%、P90 ≤11.1ms、无 THROTTLING、末 10 分钟内存均值增长 <20%、PID 不变。这份协议由机主在赛前执行——目前真机数据是待采集项，我们不编造帧率数字。

**Q6：你说没有网络权限，那 MiDaS 模型怎么来？照片会不会上传？隐私怎么审计？**
主源集 `AndroidManifest.xml` 刻意不声明 `INTERNET`，应用在系统层面就无法发起网络连接；没有账号、没有云同步、没有分析/广告/崩溃 SDK、没有远程字体图片音频。照片只通过 SAF 逐次授权或系统分享进入，库索引、偏好、墙框、缩略图全部在 `filesDir/photospace/` 与应用私有 SharedPreferences；三类 JSON 用 tmp→fsync→`.bak`→rename 原子写，主备皆坏会隔离为 `*.corrupt-<epoch>` 而不是崩溃；`allowBackup=false`，卸载即清；「移除记录」只删索引和私有副本，绝不删 SAF 原文件（有契约测试）。MiDaS 权重（约 33.5MB，MIT，Intel ISL）按 SPEC 不入库，`.gitignore` 排除 `*.tflite`，`tools/prepare_model.py` 用固定 HuggingFace 修订与 SHA-256 复现；没有权重时应用全部功能照常（QuickDepth 兜底），云构建也不需要访问 HuggingFace。完整中英隐私政策在 `PRIVACY.md`，素材与依赖许可在 `THIRD_PARTY_NOTICES.md` 和 `ASSET_CREDITS.md`（18 条路径/字节/SHA 台账，`check_assets.py` 校验）。发行主体/邮箱若赛事表单要求，由提交人按 `PRIVACY.md` 占位替换；当前联系渠道是 GitHub 作者与公开 Issues。

**Q7：一个人做了十几个 XR 应用、每个都两三百个测试，是不是 AI 批量生成的刷量作品？PhotoSpace 的独特性在哪？**
这些仓库解决的是不同垂直场景（单词卡、专注舱、文件管理、描图、音乐、课件、健身计数、拼图……），不是同一模板换皮；它们公开在同一账号下，提交史、CI 记录、测试数和商店物料都可核验。我们确实用 AI 辅助编码，但架构决策、测试契约、素材台账和诚实边界由人负责——例如 PhotoSpace 的双管线策略、帧版本取消、JSON 损坏恢复、返回优先级、双语键表完整性都是先写契约测试再实现。测试数量不是覆盖率表演：229 个测试里真正有分量的是浸泡模拟、MPO 解析夹具、管线策略断言、着色器契约、截图尺寸断言和损坏恢复。PhotoSpace 的独特性是四个能力的组合且彼此咬合：原生立体格式直出与端侧合成严格分离、全景的数学/GLES/Canvas 三级路径、双空间窗口共享单一状态源、以及零网络权限的隐私模型；它还反向沉淀了可被 OpenStereo 复用的立体内核。对「批量」的质疑最好的回答是请评委看代码与测试，而不是看我们的陈述。

**Q8：路演里你大量用键盘，是不是说明手势和眼动没做好？评委现场只用手柄或裸手能完整操作吗？**
键盘不是主输入，而是三条等价通道之一，这是产品需求而非补救：PICO design 控件本身同时接收 gaze-hover/捏合与手柄射线/扳机，我们在其上做了完整的键盘路由（`ViewerKeyRouting`/`KeyBindings`）和焦点守卫测试（`InteractionFocusGuardTest`、`UiContractGuardTest`），保证键盘操作不会绕过状态机。所有可点元素热区 ≥60dp 并有 semantics/contentDescription；滑块在聚焦后支持方向键 ±步长、Shift 加倍；设置里有三档字号、实底高对比、减少动效。现场主路径我会优先用手柄/手势；键盘出现在脚本里是因为它在投屏和彩排中最稳定、对评委最可验证。诚实补充：凝视 dwell 与裸手捏合在 Space Pro 上的自然度、以及空间音频真机表现，属于 `SOAK_CHECKLIST` 的真机验收项；`vibelab.yaml` 只勾选 `controller_support`，没有替手势/眼动能力背书。

**Q9：幻灯片和大屏上的界面图是 JVM 渲染的，不是头显实拍；白色玻璃在 Micro-OLED 上会不会过曝、发灰？**
这些 PNG 是 Roborazzi/Robolectric 在 JVM 上渲染的**真实 Compose 内容树**：用的是生产 `PhotoSpaceController` 和确定性夹具状态，测试还断言了每张 PNG 的 IHDR 尺寸等于 qualifiers × density 2；商店 9 张 JPG 是 `tools/make_store_assets.py` 把这些真实帧合成进版式，脚本不绘制 mock UI。它们不是真机照片，我们在所有物料和本套件里都标注「JVM 渲染」。视觉改版是按赛事界面 rubric 主动从暗房色板切到 PICO 白色液态玻璃：令牌集中管理，暖墨文字在浅面上对比 ≥4.5:1、蓝按钮白字 5.2:1，玻璃用四层半透 + 渐变反光边 + 暖棕柔影而非纯白平涂，12 帧与 9 张物料全部逐张目检过裁切、半行字、黑边与低对比。Micro-OLED 上玻璃折射、通透感和高光的真实表现确实需要头显复验，这在 SPEC §1 与 soak 清单里列为验收项；而今天的现场真机演示就是最好的检验——评委可以直接看头显里的实际效果。

**Q10：PICO 官方或成熟相册工具随时可能做同样的功能，你的护城河是什么？比赛之后这个项目怎么持续？**
我们不与平台官方比资源，而是做三件官方通用相册不会优先做的事：① **格式深度**——MPO/MPF 结构解析、SBS/JPS/RL 眼序记忆、原生直出与 DIBR 合成的严格分流、2% 视差几何钳制，这是立体摄影小众但高价值人群的硬需求；② **可审计的离线与开源**——零 INTERNET 权限、Apache-2.0、素材 SHA 台账、229 测试与公开 CI，对隐私敏感用户和开发者是可验证的承诺；③ **生态位**——PhotoSpace 是作者空间开源矩阵的照片节点，立体内核已被 OpenStereo 复用，Stage 桥将复用 TraceSpace，设计/截图/checker 管线被 16 个仓库共享，社区可以沿 `tools/` 与 `docs/SPEC.md` 参与。赛后路线明确：先完成真机 soak 与实录视频、补齐 MR Stage 挂墙（v0.2），再做视频/空间视频入口与更多格式；仓库接受 Issue 与 PR，Vibe Lab 页面与 GitHub 双轨发布。对比赛而言，我们交付的是一个今天就能在 Space Pro 上跑主路径、且每个声明都有证据的完整作品，而不是一个等平台赋能的概念。

---

## 6. 关键数字与证据速查（台上被问及时直接报）

| 维度 | 数字 / 事实 | 证据位置 |
| --- | --- | --- |
| 平台 | PICO Space Pro 型号 B3110 / 主板 canoe / SM8850P（3nm Oryon 8 核，最高 4.61GHz；Adreno 840；Hexagon HTP NPU）+ PICO Luna；Android 16 SDK 36；PICO OS 6.3.0；双 4K 90Hz Micro-OLED；16GB LPDDR5X（MemTotal 15.0GB）；256GB UFS；国行 GMS-Free | `pico-space-pro-kit-claude/docs/SM8850P_OFFLINE_BENCHMARKS.md` §1 |
| 技术栈 | Kotlin 2.1.20 / AGP 8.13.2 / Gradle 8.13 / JDK 21 构建；PICO Spatial SDK 6.3.4 Spatial Compose；LiteRT 1.4.2 | `photospace-xr/README.md`、`app/build.gradle.kts` |
| 包 | `io.github.boulea7.photospace`；启动器标签「空间相册 / PhotoSpace」；`LaunchActivity`（`.platform.LaunchActivity`，singleTask，MAIN/LAUNCHER + VIEW/SEND image/*） | `app/src/main/AndroidManifest.xml` |
| 窗口 | W1 `MainPlanarWindow` 1280×820dp Planar；W2 `photo_viewer` 1180×860dp Automatic/Dynamic WorldScale；Subwindow 380dp ×2；Augment 胶囊 | `AndroidManifest.xml`、`docs/SPEC.md` §2 |
| 测试 | 41 测试类 / 229 测试 / 0 failures / 0 errors / 3 skipped；含 `PhotoSoakSimulationTest` 4 项（1800 虚拟秒）、12 Roborazzi 截图测试 | `README.md`、`app/src/test/.../soak/PhotoSoakSimulationTest.kt` |
| 门禁 | spatial-lint strict 135 文件 0 error/0 warning；vibelab_check PASS 26 / WARN 1（gitignored local.properties）/ FAIL 0；Python 工具 63 测试；`check_assets.py` 18 条台账 | `README.md`、`tools/` |
| 产物 | `app-release-unsigned.apk` ≈ 32.8 MiB；仅 arm64-v8a；`useLegacyPackaging=false`；`zipalign -c -P 16` 通过；3 个 `.so` ELF `p_align ≥ 0x4000` | `docs/SPEC.md` §4 |
| 样片/素材 | 14 条 catalog：6 equirect CC0（Poly Haven）+ 7 原创层次 PNG + 1 原创 SBS；3 原创合成 cue WAV；9 张商店图 + 12 真实渲染帧 + R1001 三层/SDF 图标 | `app/src/main/assets/samples/catalog.json`、`store/README.md`、`ASSET_CREDITS.md` |
| 立体参数 | 视差上限单眼宽 2%；强度 0–1（默认 0.45）；视差 0.5–1.5；FOV 60–120°；自动转 5°/s；球面网格 48×24；pitch ±85° | `media/StereoConverter.kt`、`core/panorama/PanoramaMath.kt` |
| 墙策略 | 每墙 ≤6 框；框距 0.3–1.2m；按宽高比定高；轮播 3/5/10s | `core/wall/WallLayoutPolicy.kt`、`core/carousel/CarouselEngine.kt` |
| 无障碍 | 热区 ≥60dp；浅面文字对比 ≥4.5:1；蓝按钮白字 5.2:1；三档字号；中英键表完整性测试 | `tokens/PhotoTokens.kt`、`i18n/PhotoStrings.kt`、`I18nCompletenessTest` |
| 隐私 | 主源集无 INTERNET；无账号/分析/广告/崩溃 SDK；`allowBackup=false`；不申请存储全量/相机/麦克风/手眼追踪权限；SPATIAL_DATA 仅声明、当前不发起运行时请求 | `AndroidManifest.xml`、`PRIVACY.md` |
| 开源 | 仓库 PUBLIC `Boulea7/photospace-xr`；产品 Apache-2.0（Copyright 2026 Boulea7）；vendored 内核 MIT；MiDaS MIT（Intel ISL）；LiteRT/AndroidX/Kotlin Apache-2.0；同批次 16 款 XR 仓 + `vibelab-starter` | `LICENSE`、`THIRD_PARTY_NOTICES.md`、`docs/PUBLISHED_REPOS.md` |

---

## 7. 配图与物料路径总表（本套件引用的全部文件）

**作品仓根**：`/Users/ln/Developer/Personal/photospace-xr/`（GitHub：`https://github.com/Boulea7/photospace-xr`）

| 用途 | 绝对路径 |
| --- | --- |
| 封面/主海报 2560×1440 | `/Users/ln/Developer/Personal/photospace-xr/store/poster-2560x1440.jpg` |
| 方海报 1024×1024 | `/Users/ln/Developer/Personal/photospace-xr/store/square-poster-1024.jpg` |
| 商店图标 1024 | `/Users/ln/Developer/Personal/photospace-xr/store/icon-1024.jpg` |
| 详情图 1（W1 网格） | `/Users/ln/Developer/Personal/photospace-xr/store/detail-1.jpg` |
| 详情图 2（W2 原生 SBS） | `/Users/ln/Developer/Personal/photospace-xr/store/detail-2.jpg` |
| 详情图 3（深度控制 EN） | `/Users/ln/Developer/Personal/photospace-xr/store/detail-3.jpg` |
| 详情图 4（相册墙） | `/Users/ln/Developer/Personal/photospace-xr/store/detail-4.jpg` |
| 详情图 5（设置/无障碍） | `/Users/ln/Developer/Personal/photospace-xr/store/detail-5.jpg` |
| 详情图 6（首启/空态/导入） | `/Users/ln/Developer/Personal/photospace-xr/store/detail-6.jpg` |
| W1 网格中/英 | `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w1-grid-zh.png`、`real-w1-grid-en.png` |
| W1 墙/设置/空态/引导 | `.../store/screens/real-w1-wall-zh.png`、`real-w1-settings-zh.png`、`real-w1-empty-zh.png`、`real-w1-onboarding-zh.png`、`real-w1-onboarding-en.png` |
| W2 SBS/深度/错误/胶囊 | `.../store/screens/real-w2-native-sbs-zh.png`、`real-w2-depth-controls-en.png`、`real-w2-error-state-zh.png`、`real-w2-augment-capsule-zh.png`、`real-w2-augment-capsule-en.png` |
| R1001 三层图标/SDF | `/Users/ln/Developer/Personal/photospace-xr/app/src/main/res/drawable-nodpi/icon_3d_layer_{0,1,2}.png`、`icon_3d_sdf_{0,1,2}.png`；`mipmap-xxxhdpi/ic_spatial_launcher.png`；`values/drawables_3d.xml` |
| 脚本与协议 | `/Users/ln/Developer/Personal/photospace-xr/docs/SPEC.md`、`docs/ROADSHOW.md`、`docs/SOAK_CHECKLIST.md`、`PRIVACY.md`、`LICENSE`、`THIRD_PARTY_NOTICES.md`、`ASSET_CREDITS.md`、`vibelab.yaml` |
| 质量门禁 | `/Users/ln/Developer/Personal/photospace-xr/.github/workflows/ci.yml`、`tools/vibelab_check.py`、`tools/spatial-lint/cli.mjs`、`tools/make_store_assets.py`、`tools/make_icon.py`、`tools/prepare_model.py`、`tools/check_assets.py` |
| 本套件引用的 kit 侧证据 | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/SM8850P_OFFLINE_BENCHMARKS.md`（设备实测基线）、`docs/PUBLISHED_REPOS.md`（开源矩阵与提交 ID 台账）、`docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`（生态调研，仅内部参考，不上屏） |
| 建议赛前新截 | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/photospace-github.png`（GitHub 仓库页：Public/提交/Actions/License）；彩排实录视频建议存 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/photospace-rehearsal-90s.mp4` 并抽帧核验 |

素材再生命令（赛前如需刷新帧/图）：

```sh
cd /Users/ln/Developer/Personal/photospace-xr
export JAVA_HOME=$HOME/.local/share/mise/installs/java/temurin-21 ANDROID_HOME=$HOME/Library/Android/sdk
./gradlew --offline :app:recordStoreScreens   # 重渲染 12 帧真实 Compose 帧
python3 -I tools/make_icon.py --check          # R1001 图标红线
python3 -I tools/make_store_assets.py          # 合成 9 张商店图（需 Pillow）
```

---

## 8. 口径纪律与赛前闭环清单

**口径红线（任何 lane/讲者/幻灯片不得违反）**

1. 不出现任何第三方虚构 IP 名或对标产品名（任务书与 `docs/IP_RENAME_MAP.md` 列明的禁用词全部规避，包括赛博风格术语、科幻角色/组织、虚构城市等）；不使用竞品商标做对比页；「PICO Space Program」仅作赛事名称描述性使用。
2. 不把 JVM 渲染帧称为真机截图；不把未实现的 MR Stage 说成已完成；不编造真机帧率/时延/温度数字。
3. 不演示 W2「挂到墙上」并期待 Stage；不现场跑构建/安装；不现场搜索输入（中文 IME 变量）；不现场切换 MiDaS。
4. 所有对外数字与本文件 §6 一致；比赛提交当天以最新 `git rev-parse main` 与当天构建签名 APK 的 SHA 为准更新提交表单。
5. 提交/推送由用户本人按赛事约束执行；本套件只产出文档与彩排 SOP，不代提交、不 push。

**赛前必须闭环（按优先级）**

- [ ] 在 Space Pro（B3110）上按 `docs/SOAK_CHECKLIST.md` 完成至少一轮完整彩排 + 30 分钟 soak（或赛事允许的最短验收轮），留存 meminfo/gfxinfo/thermal/logcat 与脱敏记录。
- [ ] 录制 90–180 秒真机兜底视频并抽帧/ffprobe 核验有效。
- [ ] 用比赛当天最新 main 构建并签名 APK，记录 commit SHA 与 APK SHA-256；更新 `docs/PUBLISHED_REPOS.md` 式台账中的提交 ID。
- [ ] 8 页幻灯片导出 PDF/PPTX，配图全部用仓内真实文件，在赛场分辨率试播；图片包与视频拷入 U 盘 + 笔记本。
- [ ] 蓝牙键盘、手柄、投屏链路、adb 三 transport 在会场实测；保障人员熟背 §4.6 决策表与 §4.7 话术。
- [ ] `PRIVACY.md` 发行主体/邮箱/政策网址占位按提交表单要求替换；确认 Vibe Lab 问卷与 `vibelab.yaml` 口径一致（`videos` 字段在实录视频完成后补上）。
- [ ] 若时间允许，启动 MR Stage 桥接（复用 TraceSpace）作为 v0.2 冲刺；若未完成，台上严格按 Q3 口径。

---

*本套件由 workflow 技术与生态线编写，所有事实取自 `photospace-xr` 仓库 v0.1.0（2026-12-04 快照）与 `pico-space-pro-kit-claude` 台账文档；如仓库后续迭代，以最新代码与测试结果为准并同步修订本文件数字。*
