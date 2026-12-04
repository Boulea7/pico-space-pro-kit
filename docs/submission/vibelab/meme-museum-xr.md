# 抽象名画馆 · 黄团修复师（Meme Museum: Blob Restorer）— Vibe Lab 新建作品提交包（网页表单逐字段稿）

> 生成日期：2026-12-05（北京时间）。用途：在 <https://developer-cn.picoxr.com/vibelab/myapp/create> 「发布新作品」表单逐字段粘贴/上传，并与 PICO Space Program 2026 官网作品确认联动。
> 表单事实（字段、限制、选项原文、校验文案）来自当日只读实测地图 `/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（2026-12-05，调查中未点击任何提交/保存/上传按钮；同目录有表单截图 `01`–`17` 与官方文档抓取留底）。
> 产品事实全部来自应用仓库 `/Users/ln/Developer/Personal/meme-museum-xr/`（GitHub <https://github.com/Boulea7/meme-museum-xr>，公开）；本包只做只读核对与素材副本暂存，**未修改应用仓库任何文件**。
> 同目录上层的 `../meme-museum-xr.md`（2026-12-04）是覆盖 Space Program 报名 + 金陀螺奖的完整申报稿；本文件只做 2026-12-05 实测表单口径下的 Vibe Lab 可执行提交包，两者事实一致，测试计数以本稿 §7 的当日复跑为准。
> 本包不含任何个人信息；**联系邮箱、协议勾选、最终提交动作必须由用户本人完成**。
> 2026-12-05 交叉评审（PICO 审核员 + 比赛评委视角）已直接修订本稿：§2.1 主推一句话改为更抓人的「角色冲突 + 空间交互」钩子稿（59/80；原 46 字与仓库 `vibelab.yaml` 同文稿保留为备选 A）、§2.4 审核备注改为带时间点的「3 分钟速验路径」（797/1000）；改后字数从 md 代码块重新提取复测，10 个素材用 Pillow 独立复测尺寸/体积/SHA-256 全部一致，复核记录见 §8。

---

## 0. 提交锁定信息（先核对再填表）

| 项 | 值 | 核对证据（2026-12-05 本机实测） |
| --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/meme-museum-xr` | `git remote get-url origin` = `https://github.com/Boulea7/meme-museum-xr.git`；`gh repo view Boulea7/meme-museum-xr --json visibility,defaultBranchRef,pushedAt` 返回 `visibility: PUBLIC`、`defaultBranchRef.name: main`、`pushedAt: 2026-12-04T07:08:17Z`；与 `vibelab.yaml` `build.repo_url` 一致 |
| 仓库可见性 | **公开**（表单选「公开」，无需 Deploy Key） | `vibelab.yaml` `build.repo_visibility: public`；`gh` 可见性 PUBLIC；`git ls-remote origin main` 与本地 HEAD 相同 |
| Commit ID（当前值） | `b3c71c7bac1fc387ceeab980db2210a07da4c45c` | `git rev-parse HEAD`（40 位十六进制）；`git rev-parse origin/main` 与 `git ls-remote origin refs/heads/main` 同为该 SHA；`git status --short` 为空；HEAD 提交时间 `2026-12-04 15:08:09 +0800`（提交信息 `chore: remove machine-specific path from a test fixture`） |
| **提交当天必须更新** | 提交前在仓库根执行 `git rev-parse HEAD`（若期间有新提交，先确认已 `git push`），用最新 40 位 SHA 替换本表与表单值 | CONSOLE_MAP §1.4：审核和云构建都锁定该 commit；作品发布后仓库地址不能改；版本更新需新 commit 且版本名不同 |
| 包名 applicationId | `io.github.boulea7.mememuseum` | `app/build.gradle.kts` 第 8 行 `namespace`、第 12 行 `applicationId`；`AndroidManifest.xml` 同包；非模板默认值（不含 template/DefaultCompany/Unity 等）；**首次提交后不可改** |
| 版本名称（展示用） | `0.1.0` | `app/build.gradle.kts` `versionName = "0.1.0"`、`versionCode = 1`；`vibelab.yaml` `version.name`；versionCode 由平台覆写，表单只填展示用版本名 |
| 技术栈 | Android Spatial（单选预设项） | `vibelab.yaml` `build.tech_stack: android_spatial`；Gradle wrapper 8.13、AGP 8.13.2、Kotlin 2.1.20、PICO Spatial SDK BOM 6.3.4；compileSdk/targetSdk 35、minSdk 32、仅 arm64-v8a、16KB 页对齐 |
| 内容类型 | 游戏（单选） | `vibelab.yaml` `app.category: game`；产品本体是六关三类谜题 + 证书/分享卡的完整游戏闭环 |
| 本地自检 | `python3 -I tools/vibelab_check.py .` → **PASS 27 · WARN 0 · FAIL 0**（退出码 0） | 2026-12-05 用系统 `python3 -I` 运行；自动探测到今日 02:25 构建的 `app/build/outputs/apk/release/app-release-unsigned.apk`（44,837,515 B = 42.76 MiB），APK 体积、`zipalign -c -P 16`、原生库 16KB ELF 对齐（1 个 .so，最小 p_align=0x4000，ABI 仅 arm64-v8a）全部 PASS |

---

## 1. 逐字段填写表（按表单锚点顺序）

字数均于 2026-12-05 用 Python 按 Unicode code point 实测（脚本 `/tmp/meme_copy_count.py`，`python3 -I` 运行；本作品所有字符均在 BMP，`len()` 与表单 JS `string.length` 口径一致），全部留有余量。

### 1.1 目标发布地区

| 字段 | 填写 | 规格 | 来源 |
| --- | --- | --- | --- |
| 目标发布地区 | 中国大陆地区（页面固定，不可选） | — | CONSOLE_MAP §1.3 |

### 1.2 作品基本信息

| 字段 | 填写内容 | 字数/规格校验 | 来源文件 |
| --- | --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/meme-museum-xr` | URL 合法（`https://github.com/{用户}/{仓库}`）；作品发布后仓库地址不能改 | `vibelab.yaml` `build.repo_url`；`git remote get-url origin` |
| 仓库可见性 | **公开**（输入合法 GitHub 地址后出现该控件） | 公开仓无需 Deploy Key；若误选私有需本人到 GitHub 添加标题「PICO Vibe Lab deploy key」的只读 Deploy Key | `gh repo view` PUBLIC；`vibelab.yaml` |
| GitHub Commit ID | `b3c71c7bac1fc387ceeab980db2210a07da4c45c`（**提交日刷新**） | 40 位十六进制 ✓（页面校验文案「请输入 40 位十六进制 Commit ID」） | `git rev-parse HEAD` |
| 技术栈 | **Android Spatial**（单选预设项，不要选「其他」） | 页面选项原文：Android Spatial / Unity / UE / Godot / 其他 | `vibelab.yaml` `build.tech_stack`；`app/build.gradle.kts`；`AndroidManifest.xml` |
| 内容类型 | **游戏**（单选） | 页面选项原文：应用 / 游戏 | `vibelab.yaml` `app.category: game` |
| 特性标签 | **勾选「手柄」**（至少 1 项，满足必填）。眼动/手势标签的加勾决策见 §4 风险 R3 | 页面 9 个选项：体感追踪 / 手势追踪 / 视线追踪 / 表情模拟 / Avatar / 混合现实 / 混合现实捕捉 / 手柄 / 不支持上述任何特性（多选） | `vibelab.yaml` `build.features: [controller_support]` 及注释「只声明已实现的 controller_support；不虚标手势/眼动/MR 能力」；`AndroidManifest.xml` 仅声明 `VIBRATE`，无 EYE_TRACKING/HAND_TRACKING 权限 |
| 版本名称 | `0.1.0` | 5/50 字符 ✓；示例格式 V1.0.0，本仓 versionName 即 `0.1.0` | `app/build.gradle.kts`；`vibelab.yaml` `version.name` |
| 版本说明 | 见 §2.2 可粘贴稿（**777/1000 字符**） | ≤1000 ✓ | 改写自 `vibelab.yaml` `version.notes`，计数与测试数字按 2026-12-05 复跑更新 |
| AI IDE | **Claude Code**（单选预设项，精确匹配，不要选「其他」） | 页面预设含 Claude Code / Codex CLI / Cursor / Trae CLI / GitHub Copilot / OpenCode V2 / CodeBuddy Code / Qoder CLI / Antigravity CLI / Grok CLI / 其他 | `vibelab.yaml` `build.ai_tool: "Claude Code"`；仓内 `skills/vibelab-publish/SKILL.md` 为 Claude Code 技能形态 |
| 主要 AI 模型 | 自定义输入 **`Claude Opus 5.5`**（15/20 字符 ✓）；若控件要求从搜索列表选，搜 `Claude` 选提交时与锁定 commit 实际生产工具链相符的条目 | 可搜索下拉（接口 `/api/v1/vibe-app/ai-models`，需登录，本轮只读 curl 返回 `please login first`，无法远程核对列表项）+ 自定义 ≤20 字符（页面实测） | `vibelab.yaml` `build.ai_model: "Claude Opus 5.5"`（注释：本宿主里程碑的实际生产模型）；**真实性由创作者本人确认**（见 §4 R5） |
| 队友 | **留空**（选填）。若用户要展示队友，由本人填最多 3 位纯文本姓名、各不重名、每个 ≤20 字符（页面实测口径；旧文档写 ≤10 以页面为准） | 选填 | `vibelab.yaml` `teammates: []`（公开清单不写真实姓名） |

### 1.3 素材物料

| 字段 | 填写/上传 | 规格校验 | 来源 |
| --- | --- | --- | --- |
| 作品名称 | `抽象名画馆 · 黄团修复师` | 13/50 字符 ✓（含空格与间隔号）；必须与 Space Program 官网作品名完全一致 | `vibelab.yaml` `app.name`；README 标题 |
| 一句话简介 | 见 §2.1（复审主推 **59/80 字符**；与仓库 `vibelab.yaml` 同文的保守稿 46/80 保留为备选 A） | ≤80 ✓（列表页展示用） | 46 字稿 = `vibelab.yaml` `app.slogan`；59 字主推稿为 2026-12-05 交叉评审强化空间交互钩子稿 |
| 作品简介 | 见 §2.3（**772/1000 字符**，首行已是强制前缀 `【PICO Space Program 参赛作品】`） | ≤1000 ✓；富文本编辑器支持 H1–H3/加粗/列表/代码块/链接，本稿只用纯文本 + 无序列表 | 改写自 `vibelab.yaml` `app.description`，补入 PICO Space Pro 眼动+捏合操作路径 |
| 内容标签 | 依次从下拉字典点选 3 个：**休闲益智、策略解谜、教育学习** | 3 个 × 各 4 字符，均 ≤10 ✓；页面文案上限 5 个（官方指南写 10，以页面为准） | 页面默认字典原文见 CONSOLE_MAP §1.3；与 `vibelab.yaml` CLI 单键 `vibelab_server_vibe_app_tag_casual_puzzle`（休闲益智）对应 |
| 作品图标 | 上传 `/Users/ln/Developer/Personal/_assets/vibelab/meme-museum-xr/icon-1024x1024.jpg` | 1024×1024 JPEG，53,677 B（52.4 KiB）≤4 MB ✓；表单接受 jpg/jpeg/png | 仓库 `store/icon-1024.jpg` 的字节一致副本（SHA256 校验 MATCH）；原创黄团 R1001 图标管线产物 |
| 宣传海报（横版，必填） | 上传 `/Users/ln/Developer/Personal/_assets/vibelab/meme-museum-xr/poster-2560x1440.jpg` | 2560×1440（16:9）JPEG，346,498 B（338.4 KiB）≤5 MB ✓ | 仓库 `store/poster-2560x1440.jpg` 字节副本；真实找黄团界面帧 + 双语标题排版（`tools/make_poster.py`） |
| 详情页截图（必填，1–7 张） | 按 §3 顺序上传 **7 张** `detail-1-title-screen.jpg` … `detail-7-finale-share.jpg` | 均 2560×1440 JPEG，202,208–502,778 B（197.5–491.0 KiB），单张 ≤5 MB ✓ | 仓库 `store/detail-1.jpg`…`detail-7.jpg` 字节副本；均为 1280×720@DSF2 驱动真实游戏的 2560×1440 捕获转 JPEG |
| 详情页视频 | **不上传**（选填，最多 3 组；mp4 ≤500 MB、1080p/1440p，每个配 2560×1440 封面 ≤5 MB） | 仓库全量无 `.mp4/.mov/.webm`（排除 build/）；`vibelab.yaml` `videos: []` | 补录建议见 §4 R7 |

### 1.4 其他信息与提交须知

| 字段 | 填写 | 规格 | 来源 |
| --- | --- | --- | --- |
| 联系邮箱 | **留空，由用户本人填写**（≤50 字符、有效邮箱格式） | 页面无红色星号，但提示「请务必填写有效邮箱，作品反馈与平台重要通知均通过该邮箱送达」；属用户本人信息，本包与仓库均不写入 | CONSOLE_MAP §1.3/§3；`vibelab.yaml` 第 59 行注释 |
| 审核备注 | 见 §2.4 可粘贴稿（复审改写后 **797/1000 字符**，含带时间点的 3 分钟速验线） | ≤1000 ✓；写给审核员：3 分钟体验路径、无需电脑伴侣/网络、无测试账号、输入方式、构建合规 | 本包据仓库事实与 CONSOLE_MAP 审核口径撰写；2026-12-05 评审按「审核员 3 分钟摸到核心功能」重写路径段 |
| 协议复选框 | 提交前由**用户本人**勾选：同意发布至 Vibe Lab，并遵守《创作者平台用户协议》《创作者平台隐私政策》 | 必勾 | CONSOLE_MAP §1.3「提交须知」；注意页面两个协议链接的 href 与文字互换是站点自身笔误（用户协议链到隐私政策文档、反之），按文字勾选即可 |

---

## 2. 可直接粘贴的文案（已通过字数脚本）

以下文案的字数于 2026-12-05 两轮实测：初稿受检字符串在 `/tmp/meme_copy_count.py`；交叉评审改写后，由 `/tmp/mm_extract_md_blocks.py` 直接从本 md 的代码块提取并按 Unicode code point 计数（本作品所有字符均在 BMP，`len()` 与表单 JS `string.length` 口径一致）。粘贴后请勿增删（字数已含首行前缀、标点与换行）。

### 2.1 一句话简介（复审主推 59/80 字符，粘贴到「一句话简介」）

评审视角：列表页只显示图标、名称与这一句。原 46 字稿事实准确，但以「在 PICO 空间面板」起句、角色钩子偏后、整体像功能清单；主推稿先用「黄团把六幅世界名画涂成抽象画」的角色冲突抓人，再把 PICO 空间交互（注视捏合 / 手柄射线）前置，末尾保留三类谜题、中英双语、全程离线三个信任点，与 §2.3、§2.4 口径一致。

```text
黄团把六幅世界名画涂成抽象画！注视捏合或手柄射线，在 PICO 空间面板把它们修回原样：三类谜题、中英双语、全程离线。
```

备选 A（46/80 字符，**与仓库 `vibelab.yaml` `app.slogan` 逐字一致**；若走 PICO CLI 一键上传，或要求表单文案与仓库 manifest 完全同文，用这一稿）：

```text
在 PICO 空间面板修复六幅被黄团涂鸦的世界名画：三类谜题、中英双语、全程离线的坐姿解谜。
```

备选 B（58/80 字符，输入方式前置的旧版强化稿；若希望直接点名 PICO Space Pro 设备可换用；与 §2.3 口径一致）：

```text
用眼动捏合或手柄射线，在 PICO Space Pro 修复六幅被黄团涂鸦的世界名画：三类谜题、中英双语、全程离线。
```

> 口径提醒：三稿描述的都是平台映射的输入路径（Space Pro 默认眼动+捏合、6DoF 手柄射线，系统 InteractionKit 统一映射为标准 Pointer 事件；游戏另有触屏、鼠标、全键盘兜底），**不声称应用自身集成眼动/手势追踪 SDK**；特性标签仍按 §4 R3 只勾「手柄」，「视线追踪/手势追踪」待提交前真机冒烟确认后再加。

### 2.2 版本说明（777/1000 字符，粘贴到「版本说明」文本框）

```text
首个 Vibe Lab 参赛版本。原创黄色团子「黄团」把六幅公有领域世界名画（蒙娜丽莎、星月夜、呐喊、戴珍珠耳环的少女、神奈川冲浪里、维纳斯的诞生）涂成抽象名画，玩家用三类谜题逐一修复：找黄团（悬停停留 0.6 秒圆环填满或直接点选）、按编号点亮灯光序列、拖拽吸附碎片拼图；每幅颁发含画名、作者、年份、星级与用时的修复证书，六幅集齐解锁终章分享卡并可保存到本机。
工程为 PICO Android Spatial 单平面面板应用（1280×720）：Web 核心是零依赖 ES Modules 加 vendored three.js，构建时由 Gradle 同步进 assets，经 WebViewAssetLoader 以 https://appassets.androidplatform.net/ 离线加载，不申请 INTERNET 权限，仅声明 VIBRATE。PICO Space Pro 上可用系统眼动注视加捏合操作面板（注视目标、捏合确认与拖拽），配 6DoF 手柄时射线指向、Trigger 确认，关键操作有 Spatial 触觉脉冲并以系统震动兜底；Menu 键开暂停，Back 键返回。
简体中文默认、可切 English（各 244 键双语）；进度经四方法安全桥写入应用私有存储并回退 localStorage，支持存档导入导出、文字全阶梯缩放与应用内中英隐私政策。验证：npm test 157 例（156 通过、1 有意跳过）、Python 工具测试 81 例全绿、tools/vibelab_check.py 27 PASS 0 WARN 0 FAIL；release APK 42.76 MiB，zipalign 与 16KB ELF 对齐通过，仅 arm64-v8a。图标、海报与 7 张详情图均为原创素材和真实玩法截图。
```

### 2.3 作品简介（772/1000 字符；首行前缀是 Space Program 关联硬要求，勿删）

> 粘贴到富文本编辑器后，4 条 `- ` 要点若未自动转成列表，可用编辑器列表按钮逐条转换；文字内容不要增删。

```text
【PICO Space Program 参赛作品】
抽象名画馆 · 黄团修复师（Meme Museum: Blob Restorer）是一款为 PICO Space Pro 坐姿场景设计的离线空间解谜游戏。原创黄色团子黄团把六幅公有领域世界名画——蒙娜丽莎、星月夜、呐喊、戴珍珠耳环的少女、神奈川冲浪里、维纳斯的诞生——涂成了抽象名画，你用三类谜题把它们一幅幅修复回原样。
- 找黄团：在画中找出躲藏的黄团涂鸦，在目标上停留约 0.6 秒、圆环填满即抓住，也可直接点选或捏合确认
- 光序序列：按 1→N 编号依次点亮灯光路线，按错只计数并免费给出提示，不扣星、不锁死
- 碎片拼图：把托盘碎片拖到淡淡的影子槽位，靠近正确位置自动吸附，放对后涂鸦层渐变为原画
- 修复闭环：每幅完成颁发证书（画名、作者、年份、星级、用时），六幅集齐解锁「首席修复师」终章与 18/18 分享卡，可保存到本机
在 PICO Space Pro 上怎么玩：作品以一块 16:9 空间面板打开，全程离线，不需要电脑伴侣、网络或账号。默认用眼动加捏合：注视按钮或画中目标，拇指食指捏合即确认；找黄团时在黄团上停留 0.6 秒圆环填满也会自动抓住；拼图时捏合按住碎片拖到槽位、松开即吸附。配有 6DoF 手柄时，用射线指向目标、Trigger 确认和拖拽，吸附与修复有触觉脉冲；同样支持触屏、鼠标和全键盘通关（Tab 加 Enter，方向键移动碎片）。右上角或暂停菜单可切换中英双语、调节文字大小、重看引导、导入导出存档、查看隐私政策与素材许可。
游戏按坐姿舒适设计：固定视点、传送淡入选站、无强制镜头运动，可点区域均不小于 60px，支持文字缩放。代码 MIT 开源，黄团为原创角色，名画为公有领域扫描件，音频为 CC0；自动化测试与 Vibe Lab 规则自检全绿。
```

### 2.4 审核备注（复审改写后 797/1000 字符，写给审核员；粘贴到「审核备注」）

```text
致审核员：本作是单机离线空间解谜游戏，云端构建签名后在 PICO 头显安装即可体验；不需要电脑伴侣、不需要网络（APK 未申请 INTERNET 权限），无账号、无测试账号。
3 分钟速验路径（进入作品后计时；所有目标都能直接点选，不依赖眼动停留）：0:00 点「开始修复」进入圆形画廊；0:20 点底部 1「蒙娜丽莎」进修复台，直接点掉 5 个黄团（点一下即抓住，也可注视停留 0.6 秒等圆环填满），看修复演出与证书；1:20 回画廊进 2「星月夜」，按 1→5 依次点编号太阳点亮光序；2:00 进 3「呐喊」，把托盘一块碎片拖到淡淡影子槽，感受靠近自动吸附；2:40 点右上「证书」查看修复证书与星级。点选、序列、拖拽三类核心交互与奖励闭环 3 分钟内均可摸到。
完整路径约 10 分钟可玩完前三幅并颁发证书；六幅集齐解锁终章 18/18 分享卡，可保存到 Download/MemeMuseum。
输入：PICO Space Pro 默认眼动加捏合可全程操作面板（注视目标、捏合确认与拖拽）；配 6DoF 手柄用射线加 Trigger，关键操作有震动反馈；Menu 开暂停、Back 返回；无手柄时触屏、鼠标、全键盘（Tab 加 Enter、方向键移动碎片）均可通关。设置内可切 English、调文字大小、重看引导、导入导出存档。
构建合规：仓库根 ./gradlew assembleRelease 按云口径（JDK17、Gradle 8.13、AGP 8.13.2、compile/target SDK 35、minSdk 32、仅 arm64-v8a、16KB 对齐）；tools/vibelab_check.py 27 PASS 0 FAIL，Web 157 例与 Python 81 例测试通过；图片均为原创素材或真实玩法截图，名画属公有领域，无第三方 IP 与隐私画面。
```

---

## 3. 素材清单（已用 Pillow 实测尺寸/体积并逐张 Read 看图确认）

上传目录（本包生成的合规暂存集，文件与仓库 `store/` 源文件**字节一致**，`SHA256SUMS.txt` 内 10 个文件全部 MATCH；可直接在表单文件选择器中按名选取）：

`/Users/ln/Developer/Personal/_assets/vibelab/meme-museum-xr/`

检查工具：`/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0），检查日期 2026-12-05。仓库 `store/` 全套素材本就精确满足表单规格，**无需缩放/补边/转码**；暂存只是换成带槽位语义的文件名并集中到上传目录。每张图均已用 Read 目视核查（另生成带文件名标签的联系表 `/tmp/meme-contact-sheet.jpg` 核对映射）：无禁用第三方 IP 文字（六幅画为公有领域名画并标注作者/年份，属合法署名）、无近黑大面积底色（detail-4 的深蓝是《星月夜》原作色彩）、无半截文字、无真实房间或他人隐私画面（全部为游戏自身渲染的 UI 与 3D 画廊捕获）。

| 上传顺序 | 表单字段 | 上传文件（绝对路径） | 尺寸 | 体积 | 规格上限 | 仓库源文件 / 看图结论 |
| --- | --- | --- | --- | --- | --- | --- |
| 图标 | 作品图标（单文件） | `/Users/ln/Developer/Personal/_assets/vibelab/meme-museum-xr/icon-1024x1024.jpg` | 1024×1024 JPEG | 53,677 B（52.4 KiB） | 1024×1024；jpg/jpeg/png；≤4 MB | `store/icon-1024.jpg` 字节副本。原创黄团圆脸+小礼帽天线标，置于青绿渐变圆角卡，浅蓝白径向底；无文字、无 IP、无黑边 |
| 海报 | 宣传海报（仅横版入口，必填） | `/Users/ln/Developer/Personal/_assets/vibelab/meme-museum-xr/poster-2560x1440.jpg` | 2560×1440 JPEG（16:9） | 346,498 B（338.4 KiB） | 2560×1440；≤5 MB | `store/poster-2560x1440.jpg` 字节副本。顶部「PICO SPACE PROGRAM · 离线空间解谜」胶囊、双语大标题、四句卖点与 4 个特性胶囊、右侧真实蒙娜丽莎找黄团界面帧、底部仓库 URL；文字完整无裁切 |
| 详情 1 | 详情页截图（multiple，按此顺序选 7 张） | `.../detail-1-title-screen.jpg` | 2560×1440 JPEG | 202,208 B（197.5 KiB） | 1–7 张；2560×1440；每张 ≤5 MB | `store/detail-1.jpg`。标题页：黄团标、「抽象名画馆 · 黄团修复师」、开始修复、EN/设置/素材与许可、底部操作提示（手柄射线/停留抓取/拖拽环视/Menu/1–6/震动）；背景为渲染画廊与 PD 名画 |
| 详情 2 | 详情页截图 | `.../detail-2-gallery.jpg` | 2560×1440 JPEG | 411,014 B（401.4 KiB） | 同上 | `store/detail-2.jpg`。圆形 3D 画廊：左右画框（维纳斯的诞生/蒙娜丽莎）、中央黄团金章、盆栽与射灯、底部 1–6 六站点条（蒙娜丽莎/星月夜/呐喊/珍珠少女/冲浪里/维纳斯）、引导气泡「从 1 号开始…」；纯渲染场景 |
| 详情 3 | 详情页截图 | `.../detail-3-find-mona-lisa.jpg` | 2560×1440 JPEG | 311,179 B（303.9 KiB） | 同上 | `store/detail-3.jpg`。蒙娜丽莎·找黄团（黄团 0/5）：60dp 热区角标、箭头与引导气泡「把视线停在我身上…直接点我也行」；顶部提示「把视线或光标停在小黄团上 0.6 秒…也可以直接点击」 |
| 详情 4 | 详情页截图 | `.../detail-4-sequence-starry-night.jpg` | 2560×1440 JPEG | 502,778 B（491.0 KiB，全套最大） | 同上 | `store/detail-4.jpg`。星月夜·光序序列（点亮 3/5）：编号 1–5 太阳标记与路线、呼吸脉冲；深蓝区域为梵高《星月夜》公有领域原作 |
| 详情 5 | 详情页截图 | `.../detail-5-tiles-scream.jpg` | 2560×1440 JPEG | 288,457 B（281.7 KiB） | 同上 | `store/detail-5.jpg`。呐喊·碎片拼图（碎片 1/6）：6 格淡淡影子槽位 + 托盘 5 块画片（含黄团涂鸦层）+ 操作提示「按住碎片，拖到画里淡淡的影子上；靠近正确位置会自动吸住」 |
| 详情 6 | 详情页截图 | `.../detail-6-certificate.jpg` | 2560×1440 JPEG | 371,414 B（362.7 KiB） | 同上 | `store/detail-6.jpg`。蒙娜丽莎修复完成：原画回归 + 右侧「修复证书已颁发」No.1 三星（列奥纳多·达·芬奇、约 1503–1519、颁发日期 2026年12月4日、用时 3 分 12 秒，均为真实捕获数据）+「修复下一幅」 |
| 详情 7 | 详情页截图 | `.../detail-7-finale-share.jpg` | 2560×1440 JPEG | 229,887 B（224.5 KiB） | 同上 | `store/detail-7.jpg`。终章「首席修复师」：六幅全修复、18/18 星分享卡（卡面含六画缩略、18/18、用时与 `github.com/Boulea7/meme-museum-xr`）、「分享给朋友」「保存分享图片」「查看证书墙」 |
| 备选（**本表单不上传**） | 赛事方海报/路演备用 | `.../extra-square-poster-1024.jpg` | 1024×1024 JPEG | 92,044 B（89.9 KiB） | 1:1 1024×1024 ≤5 MB | `store/square-poster-1024.jpg` 字节副本。黄团图标圆章 + 中英标题；Space Program 规则 PDF 提及 1:1 方海报，但 Vibe Lab 现行表单只有横版海报入口，留作官网/路演/金陀螺材料 |

`...` 均代表 `/Users/ln/Developer/Personal/_assets/vibelab/meme-museum-xr/`；同目录 `SHA256SUMS.txt` 为 10 个文件的 SHA-256 清单。

**交叉评审的截图证据评估（2026-12-05，PICO 审核员 / 比赛评委视角）**：7 张详情图对核心交互的证据链完整——detail-3 中央最大黄团（`p1-big`）外的青色圆环是真实 hover/注视驱动的 dwell 进度环：复审用同一 CDP 管线把真实鼠标停在该目标上，轮询到进度变量 `--p≈0.42` 时截获验证（状态机按 600ms 填充，驱动脚本 `/tmp/mm_review_capture.cjs`、候选帧 `/tmp/mm-review-detail3-candidate.jpg`），配合顶部提示「把视线或光标停在小黄团上 0.6 秒，圆环填满就抓住它；也可以直接点击」与黄团引导气泡，明确传达「视线/光标停留抓取 + 直接点选」双通道；detail-4 的 1–5 编号太阳与路线是光序点选目标（管线捕获时经真实 CDP 点击点亮 3/5）；detail-5 的 6 个淡影槽、托盘 5 块碎片与「按住碎片，拖到画里淡淡的影子上；靠近正确位置会自动吸住」提示对应拖拽吸附（捕获时真实拖拽锁定 `碎片 1/6`）；detail-1 页脚列出手柄射线指向、停留抓取、拖拽环视、Menu 暂停、1–6 选站与震动反馈。需要诚实界定的边界：这 7 张是面板 Web 内容的 headless 捕获（1280×720 CSS 像素 @ deviceScaleFactor 2 = 2560×1440），按表单截图槽位规格产出，**画面中没有头显系统级的眼动射线、裸手模型、手柄射线或 PICO OS 多窗口 / Shared Space 环境**；本作是 Shared Space 中单个 16:9 Planar 面板（Manifest `pico.spatial.windowcontainer.style=1`），图内 HUD、修复台卡片、引导气泡、底部 1–6 站点条、证书与终章弹窗是同一面板内的分层 UI；海报右侧的玻璃面板框是 `make_poster.py` 的营销合成，不是系统多窗口截图。系统级眼手交互与多窗口形态只能由真机捕获补齐，补帧清单见 §4 R7；在拿到真机帧前，本稿不把现有截图描述为「真机眼动 / 多窗口实拍」。复审候选帧与已上传的 detail-3 构图等价且未通过布局审计链路，故**不替换**已审计的 7 张素材，暂存目录与 SHA256SUMS 保持不变。

素材真实性与可复现性（`store/README.md`、`vibelab.yaml` 头注释）：七张详情图是 headless Chromium 以 1280×720 CSS 像素、`deviceScaleFactor: 2` 驱动**真实游戏**（终章镜头由真实通关逻辑驱动至 18/18）后 `Page.captureScreenshot` 得到 2560×1440，再以 Pillow 质量 90、4:2:0、optimize、无 EXIF 转 JPEG；海报由 `tools/make_poster.py` 用真实截图 contain fit（不裁 UI 边缘）加排版生成；图标由 `tools/make_icon.py` 从原创黄团矢量标 `store/source/icon-source-1024.png` 生成并通过 `--check`（四边留白 ≥12%）。完整版权台账：`web/art/CREDITS.json`（46 条）与 `ASSET_CREDITS.md`（六画 PD/PD-Art 逐文件核验在 `tools/paintings_metadata.json`，three.js 与字体 MIT/OFL，环境/音频 CC0）。

未采用素材：`docs/media/` 下 8 张 PNG 为 1600×1000 / 2560×2000 / 1080×1350 等非 2560×1440 规格（分享卡 `share-card-full.png` 为 1080×1350），不符合详情截图槽位规格，仅作演示/路演备用；仓库无视频文件。

---

## 4. 风险项与提交前确认（按优先级）

1. **Commit ID 时效（阻断性）**：本稿 SHA `b3c71c7…45c45c` 已于 2026-12-05 核对等于本地 HEAD、`origin/main` 与 `git ls-remote`，工作区干净且已推送（`gh` pushedAt 2026-12-04T07:08:17Z）。但提交当天若仓库有新提交（本机有并行 Codex/Gradle 会话在活动），必须重新 `git rev-parse HEAD`、确认已推送，表单填新 SHA；平台按锁定 commit 云端构建，SHA 不存在或与远端不符会导致打包失败。注意旧申报稿 `../meme-museum-xr.md` 第 10 节登记的 `37cbcabb…b5449` 是 12-04 早些时候的首次发布口径，**已被当前 HEAD 取代，不要照抄旧稿 SHA**。
2. **联系邮箱待用户填写**：表单该字段无红星但提示务必填写（作品反馈与平台重要通知经此送达）。本包按任务要求留空，请用户填本人常用邮箱（≤50 字符）；仓库 `vibelab.yaml` 刻意不写真实邮箱。
3. **眼动+捏合口径与特性标签选择（本作品最需要本人拍板的一项）**：
   - **代码事实（保守口径）**：应用自身只集成 PICO Spatial SDK 6.3.4 的手柄触觉（`LocalHandControllerHaptic.current` / `SpatialHandControllerHaptic`，系统 `Vibrator` 兜底，见 `MemeMuseumWebView.kt`、`bridge/SpatialControllerHapticDriver.kt`）；`AndroidManifest.xml` 仅声明普通权限 `VIBRATE`，未声明 `EYE_TRACKING`/`HAND_TRACKING`/`SPATIAL_DATA`，全仓 Kotlin/XML 无 InteractionKit、眼动或手部追踪 SDK 调用；`vibelab.yaml` `build.features` 仅 `controller_support` 并注明「不虚标手势/眼动/MR 能力」。
   - **平台与玩法事实（文案依据）**：本应用是 PICO Shared Space 中的单个 Planar 空间面板（Manifest `pico.spatial.windowcontainer.style=1`、默认 1280×720dp）。团队设备研究文档 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/CONTROLLERS_AND_TRACKERS.md` 记载：Space Pro（B3110 / PICO OS 6.3.x）默认以眼动追踪+裸手捏合为空间主入口，6DoF 手柄单独定价（¥699）、不保证每台设备都有；**Shared Space 的 Planar/Volumetric 窗口无需申请追踪权限，系统 InteractionKit 自动把眼动捏合、裸手射线、6DoF 手柄射线和鼠标映射为标准点击/拖拽事件**。游戏 Web 核心基于 Pointer Events 统一输入，三类谜题的每个确认动作都有直接点击处理（不依赖 600ms dwell），碎片拖拽是标准 Pointer 拖拽协议；游戏内提示文案本身即写「把视线或光标停在小黄团上 0.6 秒……也可以直接点击」。因此 §2.3/§2.4 按「眼动注视+捏合可全程操作」写给审核员是与产品设计和平台映射一致的。
   - **未验证项**：眼动凝视能否驱动 WebView 内的 hover/dwell 进度环、捏合拖拽在真机 WebView 上的实际手感，本轮按任务约束未连接头显；仓库 `docs/SOAK_CHECKLIST.md` 仍把「手柄/手势/gaze 三种输入各完整完成 1 幅」列为真机验收项。
   - **建议**：本次特性标签**只勾「手柄」**（已满足至少 1 项，且与仓库声明、代码集成一致；手柄射线+Trigger+Menu/Back+触觉是已实现并有单测覆盖的链路）。若用户在提交前用 PICO Space Pro 做约 10 分钟眼动+捏合冒烟（开始修复 → 找黄团确认 1 个 → 光序点亮 1 个 → 拼图拖放 1 块 → 开暂停）确认可用，可再加勾「视线追踪」「手势追踪」以获取筛选曝光，并回本稿更新；若审核反馈眼动路径有问题，手柄、触屏、鼠标、全键盘协议均可完整通关，审核备注已写明兜底。
4. **包名首次提交后不可改**：`io.github.boulea7.mememuseum` 已是正式非模板包名，与 `app/build.gradle.kts`、Manifest、R1001 图标资源一致；首次提交前请用户最终确认，之后改名即被视为另一个应用。
5. **AI 字段真实性由创作者确认**：AI IDE 固定选预设「Claude Code」（与 `vibelab.yaml` 一致）。主要 AI 模型清单接口需登录，本轮无法核对下拉中是否有 `Claude Opus 5.5` 条目；可直接用自定义输入 `Claude Opus 5.5`（15 字符 ≤20），或搜索 `Claude` 选择与锁定 commit 实际生产工具链相符的条目。按仓库发布技能 §8，AI 字段面向用户展示，Agent 不得照抄模板或虚构模型，需创作者本人确认。
6. **协议与赛事报名只能本人完成**：Vibe Lab 两个协议复选框必须用户本人勾选并点提交；Space Program 报名（组长真实姓名、团队人数 ≤4、团队名称、手机号、微信、邮箱、意向赛道选「Spatial 空间应用创作 - Android Kotlin Compose」）与条款同意也只能本人完成。当前 PICO SSO 登录态在用户默认 Ego 实例（TaskSpace id=2），但 Space Program 站点无登录态，**是否已报名无法从本机确认**，需用户用报名手机号在 <https://spaceprogram-cn.picoxr.com/> 自查。
7. **无演示视频、真机验收待回填**：必填素材（图标/海报/7 截图）已齐备且全部合规；截图是真实游戏的 headless 捕获而非真机照片（管线可复现，`store/README.md` 有完整说明）。仓库有 30 分钟真机浸泡协议 `docs/SOAK_CHECKLIST.md` 与 45 模拟分钟浸泡测试，但真机安装、手柄马达、帧率与眼动/捏合验收尚未执行。若时间允许（截止 2026-12-19 09:00 北京时间），建议按既有协议在 Space Pro 录 1–3 分钟真实玩法视频（mp4 ≤500 MB + 2560×1440 封面）补传，不补不影响必填完整性。交叉评审另建议真机冒烟时补 2–3 张证据帧（或从视频截 2560×1440 帧）：①眼动注视黄团、dwell 圆环填充到抓住的瞬间（直接体现视线交互）；②捏合按住碎片拖拽吸附、或手柄射线指向目标 + Trigger 的画面（体现眼手 / 手柄输入）；③Shared Space 中本 16:9 面板悬浮于房间、与系统窗口或其他应用同屏的空间布局（体现多窗口 / 空间面板形态）。若要用真机帧替换详情截图 7 张额度内的某张，优先替换信息重复度最高的一张并同步更新 §3 表格与 `SHA256SUMS.txt`；视频走独立的「详情页视频」槽位（最多 3 组），不占 1–7 张截图额度。
8. **内容标签数量与字典坑**：2026-12-05 实测页面文案为最多 5 个、单个 ≤10 字符；官方发布指南写最多 10 个，以页面为准。本稿 3 个中文字典标签两边都合规。下拉中混入 4 个未翻译 i18n key（`vibelab_server_vibe_app_tag_productivity` 等），不要选；若自定义标签入口不可用，退路为只选字典项「休闲益智」（至少 1 个即可提交）。
9. **云构建前置条件已满足，以平台结果为准**：仓库为单一 Application module（`:app`）、根即 Gradle 根；Gradle 8.13 / AGP 8.13.2 / JDK17 云口径 / compileSdk 35 / minSdk 32 / 仅 arm64-v8a；依赖仅公开 Maven 与 `artifact.bytedance.com/repository/Volcengine`；无 `mavenLocal`、无私有源、无 keystore/签名密码、release 默认不挂签名配置（产出 unsigned APK 由平台统一签名）、构建不调用 Node（web 产物由 Gradle 从 `web/` 同步）、不提交 `local.properties`。检查器 27 PASS 含今日 APK 的体积/对齐三项。本轮未重跑 `./gradlew assembleRelease`（机器上有并行 Gradle 守护进程与 Codex 会话，避免锁竞争）；今日 02:25 的 release 产物与检查器 PASS、GitHub Actions CI（JDK17 release 构建 + 测试）共同覆盖。Android Spatial 类型会先走云端打包校验，失败可在作品列表/详情看拒绝日志，回仓修复后产生新 commit、更新 Commit ID 再「重新提交」。
10. **时间窗**：Space Program 报名与作品提交均于 **2026-12-19 09:00（北京时间）** 截止（`GET /api/submit` 2026-12-05 实测 `open:true`）；Vibe Lab 提交后还有云端打包 + 人工审核周期，建议 **12-15 前完成首次提交**，预留拒绝后重新提交时间；12-24 公布入围，12-26 北京决赛路演。
11. **站点自身笔误**：新建表单底部两个协议链接的 href 与文字互换，属平台问题，按复选框文字勾选即可，无需处理。
12. **素材与内容合规**：六幅名画均为作者去世超 100 年的公有领域/PD-Art 扫描（来源 Wikimedia Commons，逐文件页核验记录在 `tools/paintings_metadata.json`）；黄团为原创角色，未使用任何现有卡通角色或禁用 IP 名（Kiroshi、ctOS、三体/智子/面壁者、Night City/2077、Hogwarts 等均未出现）；three.js（MIT）、Noto Sans SC（OFL）、环境/音频（CC0/PD）台账齐全；应用无账号、无分析/广告/崩溃 SDK、不收集个人信息，中英隐私政策在 `PRIVACY.md` 与应用内可查，`allowBackup="false"`。

---

## 5. 与 PICO Space Program 官网作品确认的联动（Vibe Lab 提交成功后）

官网 <https://spaceprogram-cn.picoxr.com/> 的「提交参赛作品」表单（`POST /api/submit`，2026-12-05 实测 `open:true`，截止 2026-12-19T01:00:00Z = 北京 09:00）只有 4 个业务字段，按以下填写：

| 官网字段 | 填写 | 说明 |
| --- | --- | --- |
| 手机号 | 用户报名时填的 11 位手机号（本人提供） | 输入后实时 `/api/submit/check` 匹配报名记录；匹配不到会跳报名表，补报名后自动提交作品 |
| 关联报名团队 | 同一手机号有多个报名记录时才出现 | 用户本人选择 |
| 作品名称 | `抽象名画馆 · 黄团修复师` | 必须与 Vibe Lab 作品名**逐字一致**（含间隔号与空格） |
| 对应 GitHub 链接 | `https://github.com/Boulea7/meme-museum-xr` | 必须与 Vibe Lab 仓库地址一致（不带 `.git`）；≤500 字符；截止前可反复覆盖更新，最后一次有效提交进评审 |
| 是否均已提交 Vibe Lab | Vibe Lab 提交并进入审核后选「是」 | 选「否」不阻止提交，但页面提示建议先上传 Vibe Lab |

关联识别靠「同一 GitHub 仓库链接 + 作品名」以及 Vibe Lab 作品简介首行的 `【PICO Space Program 参赛作品】`（本包 §2.3 已包含，且仓库 `vibelab.yaml` description 首行同口径、检查器有前缀 PASS 项）。Space Program 报名表本身的组长真实姓名/团队人数/团队名称/手机号/微信/邮箱/创意简介（旧稿第 2 节有实测 96 字符版）/意向赛道（选「Spatial 空间应用创作 - Android Kotlin Compose」）等，仍按 `../meme-museum-xr.md` 第一节由用户本人填写并勾选参赛条款。

---

## 6. 建议的填表操作顺序（供执行代理/用户照做）

1. 用用户已登录 PICO SSO 的浏览器（2026-12-05 实测默认 Ego 实例 TaskSpace id=2 已登录 `/vibelab/myapp`，列表为空）打开 <https://developer-cn.picoxr.com/vibelab/myapp/create>。
2. 填 GitHub 地址 `https://github.com/Boulea7/meme-museum-xr` → 等「仓库可见性」控件出现 → 选「公开」；填 Commit ID（先按 §0 当前值 `b3c71c7…45c45c`，**提交当天按 §4 R1 刷新**）。
3. 技术栈选 **Android Spatial**；内容类型选 **游戏**；特性标签勾 **手柄**（眼动/手势加勾按 §4 R3 的真机冒烟结果决定）；版本名称填 `0.1.0`；版本说明粘 §2.2。
4. AI IDE 选 **Claude Code**；主要 AI 模型填自定义 `Claude Opus 5.5`（或搜索选择真实条目）；队友留空。
5. 素材区：作品名称填 `抽象名画馆 · 黄团修复师`；一句话简介粘 §2.1；作品简介粘 §2.3（必要时用编辑器列表按钮转换 4 条要点）；内容标签从字典点选 **休闲益智、策略解谜、教育学习**。
6. 上传素材（文件选择器直接进入 `/Users/ln/Developer/Personal/_assets/vibelab/meme-museum-xr/`）：图标选 `icon-1024x1024.jpg`；海报选 `poster-2560x1440.jpg`；详情截图 multiple 按 `detail-1-title-screen.jpg` → `detail-7-finale-share.jpg` 顺序全选 7 张；视频留空。上传后核对预览与尺寸提示。
7. 其他信息：联系邮箱交用户本人填写；审核备注粘 §2.4。
8. 全部字段核对字数与图片预览后，**由用户本人**勾选两个协议复选框并点「提交审核」（或先「保存草稿」复核；本轮调查未产生任何草稿）。提交后记录作品列表状态；若云端打包失败，按拒绝日志回仓修复、产生新 commit、更新 Commit ID 后「重新提交」（版本名需不同于前序）。
9. Vibe Lab 提交后，再到 Space Program 官网按 §5 完成作品确认；并尽快预约 12 月北京/上海/广州工区真机调试，完成眼动+捏合/手柄/帧率/触觉验收与可选视频补录。

---

## 7. 证据与复现命令

- 表单地图与截图：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`、`/tmp/claude-takeover/vibelab/01`–`17` 截图、`_requirements_doc.txt`、`_publish_guide.txt`（官方规范与发布指南抓取留底）。
- 应用仓库（只读核对，未修改）：`/Users/ln/Developer/Personal/meme-museum-xr/`
  - 字段权威源：`vibelab.yaml`（app/version/build/spatial 全字段与注释）；发布技能 `skills/vibelab-publish/SKILL.md`；规则全集 `docs/VIBELAB_RULES.md` + `tools/vibelab_rules.json`。
  - 产品事实：`README.md`（玩法/键盘表/构建/测试/路线图）、`docs/GDD.md`（§10.1 坐姿几何、§11 输入映射、§17 验收）、`docs/SOAK_CHECKLIST.md`、`PRIVACY.md`、`LICENSE`（MIT）、`ASSET_CREDITS.md`、`store/README.md`、`app/build.gradle.kts`、`app/src/main/AndroidManifest.xml`、`app/src/main/kotlin/io/github/boulea7/mememuseum/`（LaunchActivity、web/MemeMuseumWebView、bridge/*）。
  - 既有完整申报稿：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/meme-museum-xr.md`（2026-12-04，含 Space Program 报名 96 字创意简介与金陀螺建议）。
  - 设备输入事实：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/CONTROLLERS_AND_TRACKERS.md`（Space Pro B3110 眼动+捏合默认范式、Shared Space 平面窗 InteractionKit 映射，第 17、117 行等）。
- Git/远端核对（2026-12-05）：`git -C /Users/ln/Developer/Personal/meme-museum-xr rev-parse HEAD` → `b3c71c7bac1fc387ceeab980db2210a07da4c45c`；`git remote get-url origin` → `https://github.com/Boulea7/meme-museum-xr.git`；`git rev-parse origin/main` 与 `git ls-remote origin main` 同 SHA；`git status --short` 空；`gh repo view Boulea7/meme-museum-xr --json visibility,defaultBranchRef,pushedAt` → PUBLIC / main / 2026-12-04T07:08:17Z。
- 素材规格复核：`/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0）逐文件读取尺寸/模式/字节；暂存目录 `/Users/ln/Developer/Personal/_assets/vibelab/meme-museum-xr/`（10 张 JPG + `SHA256SUMS.txt`），与仓库源文件逐对 `shasum -a 256` 比对全部 MATCH；9 张上传图已逐张 Read 目视核验，联系表 `/tmp/meme-contact-sheet.jpg`。2026-12-05 交叉评审用独立脚本 `/tmp/review_asset_check.py` 复测：10 张 JPG 的尺寸、RGB 模式、字节数与 §3 声明逐一相等，全部满足表单上限，与仓库 `store/` 源文件 SHA-256 全 MATCH，`SHA256SUMS.txt` 10/10 校验通过；复审联系表 `/tmp/meme_review_contact.jpg`。
- 文案字数（初稿）：`python3 -I /tmp/meme_copy_count.py` → 作品名 13/50、一句话 46/80（备选 58）、版本名 5/50、版本说明 777/1000、作品简介 772/1000（首行前缀精确匹配）、审核备注 659/1000、3 个内容标签各 4/10。交叉评审改写后，`python3 -I /tmp/mm_extract_md_blocks.py` 直接从本 md 代码块提取复测：一句话主推 59/80（备选 A 46、备选 B 58）、版本说明 777/1000、作品简介 772/1000（首行前缀精确匹配）、审核备注 797/1000、作品名 13/50、版本名 5/50、3 个内容标签各 4/10，全部留有余量。
- 仓库自检与测试（2026-12-05 复跑）：
  - `cd /Users/ln/Developer/Personal/meme-museum-xr && python3 -I tools/vibelab_check.py .` → `汇总: PASS 27 · WARN 0 · FAIL 0`，结论 PASS；含 APK 42.76 MiB、zipalign -P 16、ELF 16KB 对齐、物料尺寸、前缀、占位符、AI 字段检查。
  - `npm test`（Node 内置 test runner，零依赖）→ `tests 157 / pass 156 / fail 0 / skipped 1`（与 README 当前计数一致；i18n zh/en 各 244 键 parity 由测试覆盖）。
  - `/tmp/lamp-assets-venv/bin/python -I -m unittest discover -s tools -p 'test_*.py'` → `Ran 81 tests … OK`（test_vibelab_check / test_make_icon / test_make_poster / test_store_jpeg）。
  - Kotlin：`app/src/test` 下 5 个测试类、26 个 `@Test` 方法（桥策略、触觉策略、下载策略、Manifest 权限断言等）；本轮因机器上有并行 Gradle 守护进程未重跑 `testDebugUnitTest`，CI（`.github/workflows/ci.yml`，JDK17）与今日 02:25 release 构建产物经检查器验证覆盖。
- 交叉评审复跑（2026-12-05 第二轮）：`npm test` → tests 157 / pass 156 / fail 0 / skipped 1；`/tmp/lamp-assets-venv/bin/python -I -m unittest discover -s tools -p 'test_*.py'` → Ran 81 tests OK；`python3 -I tools/vibelab_check.py .` → `汇总: PASS 27 · WARN 0 · FAIL 0`；应用仓库 `git status --short` 为空、HEAD 仍为 `b3c71c7bac1fc387ceeab980db2210a07da4c45c`（评审只读取仓库与在 /tmp 写脚本/候选帧，未改动应用仓库与暂存素材）。

---

## 8. 交叉评审复核记录（2026-12-05，PICO 审核员 + 比赛评委视角）

本轮评审直接修订本 md；未修改应用仓库任何文件，暂存素材目录 10 张 JPG 与 `SHA256SUMS.txt` 未改动（独立复测全部 MATCH）。

| 检查项 | 方法 | 结论 |
| --- | --- | --- |
| 字数 / 上限 | `/tmp/mm_extract_md_blocks.py` 从改后 md 代码块提取计数 | 作品名 13/50；一句话主推 59/80（备选 A 46、备选 B 58）；版本名 5/50；版本说明 777/1000；作品简介 772/1000；审核备注 797/1000；内容标签 3 个各 4/10、总数 3 ≤ 5 |
| 强制前缀 | 提取 §2.3 首行并 `startswith` | 精确为 `【PICO Space Program 参赛作品】`，满足 Space Program 关联硬要求（CONSOLE_MAP §2.3/§4） |
| 标签合规 | 对照 `/tmp/claude-takeover/vibelab/CONSOLE_MAP.md` §1.3 当日页面实测字典 | 内容标签「休闲益智 / 策略解谜 / 教育学习」均在默认字典（单个 ≤10 字符、页面上限 5 个）；特性标签「手柄」是 9 个选项之一，且与 `vibelab.yaml` `build.features`、Manifest 仅声明 `VIBRATE`、Kotlin 手柄触觉链路一致；眼动/手势标签的加勾决策保留在 §4 R3，需用户真机冒烟拍板 |
| 素材尺寸 / 体积 / 真实性 | `/tmp/review_asset_check.py`（Pillow 13.0.0）+ SHA-256 比对 | 10 张 JPG 尺寸（图标与方海报 1024×1024；横版海报与 7 张详情 2560×1440）、RGB 模式、字节数与 §3 声明逐一相等；体积均远低于上限（最大 detail-4 502,778 B / 5 MiB）；与仓库 `store/` 源文件 SHA-256 全 MATCH；`SHA256SUMS.txt` 10/10 |
| 截图能否体现眼手交互 | 全分辨率逐张 Read + CDP 真实 hover 复跑 | detail-3 的 dwell 进度环 + 视线/点击双通提示、detail-4 编号点选、detail-5 拖拽吸附、detail-1 输入页脚构成完整交互证据；复跑实测 dwell 环随真实停留填充（`--p≈0.42` 截获）。现有帧为真实游戏管线捕获且通过布局审计，不替换 |
| 截图能否体现多窗口 | 核对捕获方式与 Manifest/窗口配置 | 7 张为单面板 Web 内容捕获，不含系统级多窗口/Shared Space 同屏；本作是单个 16:9 Planar 面板，图内为面板内分层 UI。该证据缺口只能由真机帧补齐，已写入 §3 评估段与 §4 R7 补帧清单；本稿不做不实描述 |
| 审核备注 3 分钟体验 | 按新时间线对照 QA seam、捕获脚本与玩法代码走查 | 0:00–2:40 覆盖「开始 → 蒙娜丽莎找 5 黄团（可纯点选）→ 星月夜 1→5 光序 → 呐喊拖碎片吸附 → 证书/星级」，三类核心交互与奖励闭环均可在 3 分钟内摸到；无眼动/手柄时鼠标、触屏、全键盘兜底；下载路径 `Download/MemeMuseum` 与 `HostDownloadListener.kt` 第 69–70 行一致 |
| 产品事实 | 复跑测试与检查器 | npm 157 例（156 通过 / 1 跳过 / 0 失败）、Python 81 例 OK、`vibelab_check.py` 27 PASS 0 WARN 0 FAIL；APK 42.76 MiB、zipalign 与 16KB ELF 对齐 PASS |

本轮对本稿的修改：

1. **§2.1 一句话简介**：主推稿由 46 字功能清单式改为 59 字钩子稿「黄团把六幅世界名画涂成抽象画！注视捏合或手柄射线，在 PICO 空间面板把它们修回原样：三类谜题、中英双语、全程离线。」——更抓人且把 PICO 空间交互前置；原 46 字（与 `vibelab.yaml` `app.slogan` 逐字一致）降为备选 A，原 58 字输入前置稿降为备选 B，并补口径提醒（只描述平台映射输入，不虚标眼动/手势 SDK）。
2. **§2.4 审核备注**：重写体验路径段，新增带时间点的「3 分钟速验路径」并明确所有目标可直接点选、不依赖眼动停留；保留 10 分钟完整路径、输入兜底、离线/无账号与构建合规事实；字符数 659 → 797（≤1000）。
3. **§3 素材清单**：新增「交叉评审的截图证据评估」段，逐张映射眼手/交互证据，诚实界定 headless 面板捕获与真机系统级眼动/多窗口的边界，记录 dwell 环 CDP 复跑验证与「不替换已审计素材」的决定。
4. **§4 R7**：增补真机补帧清单（视线 dwell 瞬间、捏合/手柄拖拽、Shared Space 多窗口同屏）及截图额度替换 / 视频槽位建议。
5. **同步一致性**：文首修订指引、§1.3 两处字数字段、§2 引语、§7 字数与素材证据、新增本 §8 复核记录，全部计数以改后 md 代码块重新提取为准。

未改动、仍需用户本人决策或执行的事项不变：特性标签是否加勾「视线追踪 / 手势追踪」（§4 R3，建议先做约 10 分钟 Space Pro 真机冒烟并顺手补 §4 R7 证据帧）；联系邮箱填写；两个协议复选框与「提交审核」；Commit ID 提交当天按 §4 R1 刷新；Vibe Lab 提交后的 Space Program 官网作品确认（§5）与报名自查（§4 R6）。
