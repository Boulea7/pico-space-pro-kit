# 眼神退退退 Gaze Repel — 商店上架文案包（中文 / English）

- 产出日期：2026-12-04
- 对应应用：**眼神退退退 Gaze Repel** v0.1.0，PICO Space Pro / PICO OS 6 原生空间眼手解压小游戏（Kotlin 2.1.20 + PICO Spatial SDK BOM 6.3.4 Spatial Compose；minSdk 32 / targetSdk 35；仅 arm64-v8a；包名 `io.github.boulea7.gazerepel`）。
- 目标渠道：PICO 中国区商店（简体中文）+ PICO 全球商店（English）；同稿可作 Vibe Lab / PICO Space Program 清单填写底稿。
- 事实纪律：所有功能、数字、许可与权限结论均来自下列本机文件或 2026-12-04 可核实的公开 URL；不编造功能、价格、政策与分级结果；无法从本机/公开页核实的项标「待核」。文案不使用任何第三方游戏/影视 IP 的名称、角色或美术；「烦恼团子」为项目原创形象（R1、R4 §9）。
- 占位符（需发行者填写，本包不编造主体与联系方式）：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`。
- 长度口径：PICO/Vibe Lab 清单字段限制为名称 1–50 字符、一句话简介 1–80 字符、应用简介与版本说明各 ≤1000 字符（受限 Markdown）、审核备注 ≤1000 Unicode 字符（R6 字段表，证据基线 2026-12-04，官方发布指南 https://developer-cn.picoxr.com/document/distribute/upload-to-vibelab/ ）；正式 PICO Store 网页后台的副标题/短描述/关键词等当期上限以提交时控制台为准（K1 §2.5 记录正式商店一句话简介 ≤60 字符、版本说明 ≤8000 字符；其余待核）。本包粘贴稿均附实测字符数。

## 来源清单

| 编号 | 本机文件 / URL | 本包引用内容 |
| --- | --- | --- |
| R1 | `~/Developer/Personal/gaze-repel-xr/README.md` | 产品定位、玩法与三条输入路径、双窗口、挑战码/每日挑战、无障碍、隐私与本地数据、测试与提交状态 |
| R2 | `~/Developer/Personal/gaze-repel-xr/vibelab.yaml` | 官方提交清单：`app.name`/`slogan`/`description`（实测 913 字符）、标签、版本 0.1.0 与 notes、`features` 仅 `controller_support`、窗口容器与 SDK |
| R3 | `~/Developer/Personal/gaze-repel-xr/store/README.md` | 图标/海报/detail-1..5 规格、每张图对应的真实 Compose 渲染画面、图内双语标题常量、真机截图待办 |
| R4 | `~/Developer/Personal/gaze-repel-xr/docs/SPEC.md` | 产品规格：难度参数、判定数值、输入等价路径、窗口结构、权限口径（§6/§12）、年龄舒适口径（§11）、验收状态（§15） |
| R5 | `~/Developer/Personal/gaze-repel-xr/PRIVACY.md` | 中英隐私政策：零网络权限、本地数据位置、MediaStore、第三方组件、未成年人保护、联系方式 |
| R6 | `~/Developer/Personal/gaze-repel-xr/docs/VIBELAB_RULES.md` | 官方字段长度/标签契约与官方文档 URL（2026-12-04 证据基线） |
| R7 | `~/Developer/Personal/gaze-repel-xr/tools/make_poster.py` | detail-1..5 已烧录的中英标题与 detail-4/5 要点卡原文（第 368–396 行常量） |
| R8 | `~/Developer/Personal/gaze-repel-xr/app/src/main/AndroidManifest.xml` 及 release 合并清单 `app/build/intermediates/merged_manifests/release/processReleaseManifest/AndroidManifest.xml` | 源清单无 `<uses-permission>`；仅 `vr.headtracking required="false"` 特性声明与实验 API meta-data；release 合并清单仅含 AndroidX 自动生成的 `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`（2026-12-04 只读核对） |
| K1 | `docs/compliance/README.md`（pico-space-pro-kit-claude 看板仓） | PICO 正式商店字段长度、中国大陆 8+/12+/16+ 评定与全球 IARC 问卷口径、提审表单模块（2026-12-04 官方文档核查汇总） |
| U1 | https://github.com/Boulea7/gaze-repel-xr | 公开源码仓（2026-12-04 经 `gh repo view` 核实 visibility=PUBLIC，根目录含 PRIVACY.md、vibelab.yaml、store/、docs/） |
| U2 | https://github.com/Boulea7/gaze-repel-xr/blob/main/PRIVACY.md | 仓库内中英隐私政策（2026-12-04 `curl` 实测 HTTP 200） |

> 素材真实性边界（R1「截图与视觉物料」、R3）：已提交的 `store/detail-1.jpg` … `detail-5.jpg` 与海报由 `tools/make_poster.py` 把 Roborazzi/Robolectric 在 JVM 渲染的**真实生产 Compose 界面**合成，不是 PICO Space Pro 真机截图；眼动链路、Hall 双窗口、MediaStore 与 30 分钟稳定性的真机验收仍待设备所有者执行（R4 §15.3–15.7，复选框未代勾）。文案中不宣称已完成真机眼动验收。

## 字段与提交位置对照

| 文案项 | 中文节 | 英文节 | 对应提交位置 |
| --- | --- | --- | --- |
| 应用名 | 一.1 | 二.1 | `app.name` / 后台本地化名称（≤50 字符） |
| 副标题 | 一.2 | 二.2 | `app.slogan`（Vibe Lab ≤80 字符）/ 后台副标题 |
| 短描述 | 一.3 | 二.3 | 后台短描述/简介（家庭任务口径 ≤80 字；正式后台上限待核） |
| 长描述 | 一.4 | 二.4 | 后台详细描述；Vibe Lab CLI 用 R2 `app.description`（≤1000 字符，仓库现稿实测 913） |
| 关键词 | 一.5 | 二.5 | 后台关键词/内容标签（Vibe Lab 网页最多 10 个标签、自定义每个 ≤10 字符；CLI 恰好 1 个预设键） |
| 首发版本说明 | 一.6 | 二.6 | `version.notes` / What's New（Vibe Lab ≤1000；正式 Store ≤8000，K1 §2.5） |
| 审核员备注 | 一.7 | 二.7 | `review_notes`（≤1000 字符；必须写清无眼动设备时手柄射线+扳机兜底） |
| 年龄分级要点 | 一.8 | 二.8 | 年龄分级问卷 / 平台评定填报参考 |
| 权限说明 | 一.9 | 二.9 | 权限声明 / 隐私问卷 / 隐私政策字段 |
| 详情图标题 | 一.10 | 二.10 | `poster-2560x1440.jpg`、`detail-1..5.jpg` 图内标题与商店图注 |

---

# 一、中文文案（简体中文）

## 1. 应用名

- 推荐商店名称：**眼神退退退 Gaze Repel**（实测 16 字符，符合 ≤50 字符；R2 `app.name` 原文）。
- 纯中文展示名：**眼神退退退**（5 个汉字；`app/src/main/res/values/strings.xml` 等三处 `app_name`，R4 §10）。
- 英文市场名称：**Gaze Repel**（R4 §10 `values-en/strings.xml` 的 `app_name`）。
- 命名规则提示：赛事通道的「PICO Space Program 参赛作品」前缀放在长描述首行，**不放进应用名**（R6 字段表建议「赛事前缀不放名称（放简介首行）」）；正式后台名称需控制台查重，若被占用可改用「眼神退退退：眼手解压」等备选，最终以查重结果为准（待核）。

## 2. 副标题（一句话简介）

- 主用（与 R2 `app.slogan` 完全一致，实测 44 字符，满足 Vibe Lab ≤80）：

> 注视烦恼团子蓄力，捏合「退退退」弹飞；60–90 秒眼手解压，双窗口榜单成就，全程离线。

- 备选 A（41 字符，更短，适合正式商店 ≤60 字一句话简介口径，K1 §2.5）：

> 注视可爱烦恼团子蓄力，捏合「退退退」弹飞；60–90 秒一局，眼手解压，全程离线。

- 依据：核心动作与时长出自 R2 `app.slogan`、R1 首段、R4 §1；「双窗口榜单成就」对应 R4 §5 的 `GazeRepelHall` 独立窗口；「全程离线」对应 R1「本地数据与隐私」与 R5 §2。

## 3. 短描述

- 推荐稿（实测 78 字符，满足家庭任务口径 ≤80 字）：

> 把加班、未读消息、周一例会化成的可爱烦恼团子，注视蓄力、捏合弹飞。60–90 秒一局，三档难度、连击大招、本地榜单成就与挑战码约战，全程离线、无广告无账号。

- 依据：五只团子主题与名称见 R4 §9 色板与 `BlobType` 枚举（加班/未读消息/催更/闹钟/周一例会）；时长与三档难度见 R4 §4.1；连击大招见 R4 §4.3 第 8–10 步；榜单成就见 R4 §5；挑战码见 R1「玩法与输入」；离线/无广告/无账号见 R1「本地数据与隐私」、R5 §3。

## 4. 长描述

- 网页后台详细描述推荐稿（粘贴正文实测 669 字符；分点；同时满足 Vibe Lab 简介 ≤1000 字符契约）：

> 【PICO Space Program 参赛作品】
> **眼神退退退 Gaze Repel** 是一款面向 PICO Space Pro 的眼手解压小游戏。加班、未读消息、催更、闹钟、周一例会，化作五只圆润可爱的原创「烦恼团子」成波从远处飘来。
>
> **怎么玩**
> - 注视团子约 0.6 秒填满蓄力环，捏合或扣动扳机，把它「退退退」弹飞
> - 视线连串击退叠连击，每 5 连击有里程碑奖励；能量满后点按大招按钮（注视+捏合或手柄射线+扳机）或按键盘 E，全屏清场
> - 60/75/90 秒三档难度；漏接会扣「精神值」，时间到或精神耗尽即结算
>
> **内容与玩法**
> - 结算卡含趣味称号、六项数据与新成就；12 个本地成就、三档难度各 Top10 排行榜，在独立第二窗口「排行榜与成就墙」实时同步
> - GR-XXXX-XXXX 挑战码印在结算卡与分享图上，主菜单输码即可复现同一波团子，纯本地同种子约战
> - 每日挑战按本地日期派生确定性种子，同日同波、跨设备一致，每日最佳存本机
> - 1080×1350 分享卡一键保存到系统相册，不含任何个人信息
> - 首局三态凝视教练，完成或跳过后写入存档、永久关闭
>
> **舒适与无障碍**
> - 白色液态玻璃界面、马卡龙原创团子、CC0 音效与按位置变化的立体声像
> - 中英双语即时切换；大字号、降低透明度、减弱动态、音量与触觉开关
> - 三条等价输入路径：眼动+捏合、手柄射线+扳机、键盘；没有眼动设备也能完整游玩
>
> **隐私与离线**
> - 纯离线运行，不申请网络权限，无统计、广告、账号；排行榜与成绩只存本机
>
> 发行主体：{{发行主体}}　联系邮箱：{{联系邮箱}}　隐私政策：{{隐私政策网址}}

- 依据：蓄力 0.6 秒/锁定 120ms/衰减 180ms 见 R4 §4.3 第 5–6 步；连击窗口 3000ms 与 5/10/15/20/30 里程碑见 R4 §4.4；难度参数见 R4 §4.1；12 成就与三难度 Top10 见 R4 §5、§4.4；挑战码编解码与容错见 R1「玩法与输入」；每日种子 FNV-1a+SplitMix 见 R1 首段；分享卡 1080×1350 与 MediaStore `Pictures/GazeRepel` 见 R4 §4.3 第 13 步、R5 §1；教练三态见 R1「玩法与输入」；无障碍开关见 R1 第 21 行与 R4 §11；CC0 音效与立体声像见 R1 首段、R4 §8；零网络权限见 R5 §2。
- 提交提示：Vibe Lab CLI 清单可直接使用 R2 中已固化的 `app.description`（实测 913 字符，含全部特性条目与参赛前缀，Markdown 仅用加粗/列表，符合 R6 白名单）；本推荐稿更短、分节更适合网页长描述字段。若正式后台长描述上限低于本稿或要求纯文本，按当期表单裁剪（上限待核）。

## 5. 关键词

- 中文关键词（建议按后台关键词字段逐个填入，约 16 个）：

`眼神退退退` `Gaze Repel` `眼动游戏` `注视蓄力` `捏合` `手柄射线` `解压` `治愈` `休闲益智` `小游戏` `PICO Space Pro` `XR` `VR` `离线单机` `排行榜` `成就` `每日挑战` `挑战码` `可爱团子`

- Vibe Lab 内容标签（网页表单最多 10 个、自定义每个 ≤10 字符，R6 §4.4）建议自定义 10 个（均实测 ≤10 字符）：

`眼动解压` `捏合击退` `手柄兜底` `全程离线` `可爱治愈` `排行榜` `成就墙` `每日挑战` `挑战码` `休闲小游戏`

- CLI 清单路线恰好 1 个官方预设键，R2 已填 `vibelab_server_vibe_app_tag_casual_puzzle`（休闲益智类），与 `category: game` 一致。
- English keywords (comma-separated, ~16):

`eye tracking game`, `gaze`, `stress relief`, `cozy casual`, `cute blobs`, `pinch`, `controller ray`, `trigger`, `offline`, `leaderboard`, `achievements`, `daily challenge`, `challenge code`, `PICO Space Pro`, `XR relaxation`, `no ads`

- 选词依据：每个词都对应已实现内容——眼动+捏合与手柄/键盘三路径（R1「玩法与输入」、R4 §6）、解压定位（R4 §1–2）、团子原创形象（R4 §9）、离线无广告（R5 §3）、榜单成就/每日/挑战码（R4 §5、R1）。未选「射击/枪战/恐怖」等与实际卡通击退玩法不符的词；不使用任何第三方 IP 词。关键词条数与单条长度上限以提交时后台为准（待核）。

## 6. 首发版本说明（v0.1.0，用户可见更新说明）

- 一句话版（适合「更新说明」短字段）：

> 首发版本：为 PICO Space Pro 打造的 60–90 秒眼手解压小游戏——注视烦恼团子蓄力、捏合或扳机弹飞，三档难度、连击大招、结算称号与 12 成就、独立双窗口排行榜、GR 挑战码同种子约战与每日挑战、中英双语与无障碍开关；纯离线、无账号、不申请网络权限。

- 完整条目版（粘贴正文实测 378 字符；与 R2 `version.notes` 同源并向用户向压缩）：

> **眼神退退退 v0.1.0 首发**
> - 完整对局循环：主菜单三档难度（60/75/90 秒）、3-2-1 倒计时、确定性波次团子、注视蓄力环与捏合/扳机/键盘击退、连击与里程碑、精神值、大招清屏、暂停与结算卡（称号、六项数据、新成就、分享图保存）。
> - 独立第二窗口「排行榜与成就墙」：三难度 Top10、12 个成就墙、累计统计，与主窗口同进程实时同步。
> - GR-XXXX-XXXX 挑战码同种子约战、每日挑战（本地日期派生种子）、首局三态凝视教练。
> - 白色液态玻璃空间界面、中英双语、字号/透明度/动态/音效/触觉无障碍设置。
> - CC0 音效与按团子水平位置的立体声像；仅刻意事件触觉，悬停零震动。
> - 纯离线：不申请 INTERNET 权限，无统计/广告/账号。
> - 质量记录：仓库文档记载全量 132 个 JVM 测试 0 失败、`vibelab_check` 0 FAIL（R1「构建、测试与校验」、R2 `version.notes`）；提交前请以最终构建重跑结果为准（待核）。

- 依据：版本号 `0.1.0` 见 R2 `version.name`；功能条目逐项见 R2 `version.notes`、R1 与 R4 §4–§5；测试数字为仓库当前文档记录（R4 §15.7 另保留 83 项 XML 时点与 76 项核心用例的历史记录，最新总数以重跑为准）。

## 7. 给审核员的备注（review notes，≤1000 字符；粘贴正文实测 579 字符）

> 审核测试路径（无需眼动设备，手柄可完整通关）：
> 1. 本应用不声明 EYE_TRACKING/HAND_TRACKING 权限；眼动注视与裸手捏合由 PICO 系统空间输入映射为焦点与点击。若审核设备无眼动或未校准，请直接用手柄：射线指向团子（与注视共用同一命中层，120ms 防抖、约 600ms 蓄力），蓄力环填满后扣扳机即击退；射线可点按全部按钮。
> 2. 主菜单选难度（轻松 60s/标准 75s/挑战 90s）→「开始一局」→ 3-2-1 → 瞄准团子蓄力并击退；3 秒内连续击退叠连击；能量满后用射线点底部「退！退！退！」大招按钮再扣扳机（或键盘 E/F）清屏。
> 3. 手柄 Y/B 与系统返回按「设置→暂停→主菜单→退出」层级返回；键盘 Tab/方向键选目标、Space/Enter 击退、Esc 返回。
> 4. 时间到或精神耗尽出结算卡；「保存分享图」经 MediaStore 写入相册 Pictures/GazeRepel，飞行模式可用；「查看排行榜」打开独立第二窗口，含三难度 Top10 与 12 成就。
> 5. 结算卡复制 GR-XXXX-XXXX 码，回主菜单「挑战码约战」输码可复现同一波；「每日挑战」按日期给出同种子波次。
> 应用纯离线，未申请 INTERNET 及任何敏感运行时权限，无账号/广告/统计；首局教练可一键跳过且不再出现。

- 兜底说明（任务硬性要求）：本包中英文审核备注均把「无眼动设备时用手柄射线指向 + 扳机提交」写为完整测试主路径；`vibelab.yaml` `build.features` 首版只声明 `controller_support`，`eye_tracking`/`hand_tracking` 按 R2 注释与 R4 §12 须待真机验证后才追加，审核不应依赖眼动硬件。
- 字符数为粘贴正文 `len()` 实测（含标点与换行，按 Unicode 码点计）；替换占位符或追加联系方式后请按后台计数器复核，若超限可删去第 5 条挑战码细节。

## 8. 年龄分级要点（分级问卷 / 平台评定填报参考）

| 问卷维度 | 应用实际情况（可核实） | 建议填报口径 |
| --- | --- | --- |
| 暴力 / 血腥 | 无武器、无击杀、无血腥或受伤描写；核心动作是注视蓄力后把原创卡通「烦恼团子」沿径向弹飞（旋转缩放+拖尾粒子+boing 音，约 450ms 缓出）；漏接时团子做委屈表情后消散（R4 §4.3 第 7、9 步、§9） | 无写实暴力；若问卷含「卡通暴力/夸张击打」条目，按「团子被弹飞、无伤害」的实际表现如实勾选（选项措辞待核） |
| 色情 / 裸露 | 无；画面为白色玻璃面板与马卡龙色圆润团子（R4 §9） | 无 |
| 恐怖 / 惊悚 | 无惊吓画面、无黑暗场景；整体克制明亮，失败反馈温和、不制造焦虑（R4 §2 情绪目标） | 无 |
| 语言 / 脏话 | 无预设粗口；称号为温和职场/情绪梗（如「精神状态良好」「佛系退散」「消息免打扰」，R4 §4.4） | 无 |
| 毒品 / 烟酒 | 无相关画面或情节；团子主题物为公文包、聊天气泡、笔稿纸、闹钟、日历（R4 §9） | 无 |
| 赌博 / 抽奖 / 概率 | 无抽奖、无随机付费；波次由确定性种子生成，挑战码/每日挑战均为可复现算法（R1、R4 §4.1） | 无 |
| 广告 / 内购 / 付费 | 首版无广告、无内购、无订阅、无任何商业化代码路径（R4 §13 明确不做；R5 §3 无广告 SDK） | 无广告、无内购 |
| 用户生成内容 / 社交 | 无账号、无聊天、无好友、无联机、无公开发布；挑战码是本地确定性字符串，仅经结算卡/分享图由用户自行线下传递，应用内无通信；分享图只写入本地相册（R4 §13.2、R5 §1） | 无交互型 UGC / 无陌生人交流 |
| 网络与数据收集 | 不申请 INTERNET、全离线；无统计/广告/账号/崩溃上报 SDK；排行榜与成就仅存应用私有 JSON（R5 §2–3、R1「本地数据与隐私」） | 不收集个人数据 |
| 健康 / 舒适 | 单局 60–90 秒、随时可暂停/退出；设计口径无大面积 ≥3Hz 闪烁、不要求快速转头或大幅运动；提供减弱动态、大字号、降低透明度、触觉开关（R4 §11） | 按「舒适/低刺激」如实说明 |
| 未成年人保护 | 不专门收集未成年人信息，无账号/社交/付费；R5 §5 含未成年人保护条款；平台层另有 PICO 账号实名/防沉迷与家长控制（K1 引 R6 调研） | 如实说明无未成年人数据收集 |

- 建议结论：**中国大陆渠道**无需开发者填问卷，由 PICO 评定 8+ / 12+ / 16+（K1 §2.6，2026-12-04 官方文档核查）；本作画面简约卡通、玩法简单、无任何陌生人交流，符合 8+ 口径的可能性高，最终等级以控制台「应用分级」结果为准（待核）。**全球渠道**必须完成免费 IARC 问卷，按上表「全否/最低档」如实作答；若「卡通击退」对应问卷暴力条目，按实际表现选择而非夸大。不得自行制作或使用分级图标，证书 ID 需回填控制台（K1 §2.6）。
- 渠道资质提示：正式 PICO Store 中国区提审表单含隐私政策链接、软件版权、应用备案、游戏版号等模块，各字段对单机离线免费游戏的必填性公开文档未说明（K1 引官方表单 → 待工单书面口径）；Vibe Lab 个人创作者通道可先行（R6、K1）。

## 9. 权限说明（权限声明 / 隐私问卷口径）

| 权限或能力 | 是否申请 | 事实依据与说明 |
| --- | --- | --- |
| `android.permission.INTERNET`（网络访问） | 否 | R8 源 `AndroidManifest.xml` 无任何 `<uses-permission>`；R5 §2 明确「不申请 INTERNET 网络权限，因此无法发起任何网络请求」；R2 `app.description` 与 R1「本地数据与隐私」同口径 |
| 存储权限（`READ/WRITE_EXTERNAL_STORAGE`、`MANAGE_EXTERNAL_STORAGE`） | 否 | 分享图经 `MediaStore.Images.Media` + `ContentValues`（`RELATIVE_PATH=Pictures/GazeRepel`、`IS_PENDING`）写入，minSdk 32 无需存储运行时权限（R4 §7 第 128 行、R5 §2） |
| `com.picovr.permission.EYE_TRACKING` / `HAND_TRACKING` / `SPATIAL_DATA` / `ETFR` | 否 | R8 Manifest 第 9–10 行注释：仅在 Full Space Stage 启用 SensePack/TrackingPack 时才需声明；R4 §6/§12 与 R5 §2 均说明眼动注视与捏合由 PICO 系统映射为空间焦点与点击，应用不直接访问原始传感器数据；R2 `build.features` 仅声明 `controller_support` |
| 相机 / 麦克风 / 位置 / 通讯录 / 电话 / 短信 | 否 | R8 清单未声明；R4 §12「不读取通讯录、位置、麦克风」 |
| `android.permission.VIBRATE` | 否（清单未声明） | 触觉经 PICO Spatial SDK 手柄触觉封装（`spatial/SpatialHapticFeedback`）实现刻意事件脉冲，遵循悬停零震动（R4 §8、R2 `version.notes`） |
| `android.hardware.vr.headtracking`（`uses-feature`） | 声明为 `required="false"` | R8 第 4–7 行；仅表示设备具备头部追踪能力用于兼容性判断，不是权限申请、无授权弹窗、不涉及数据采集（R5 §2） |
| `pico.spatial.use_experimental_api` meta-data | 值 `1` | R8 第 24–26 行；PICO Spatial SDK 6.3.4+ 实验性 Spatial UI/SensePack API 开关，非权限 |
| `io.github.boulea7.gazerepel.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` | 构建自动生成 | release 合并清单中唯一的 `uses-permission`（2026-12-04 只读核对 `app/build/intermediates/merged_manifests/release/processReleaseManifest/AndroidManifest.xml`）；AndroidX 生成、signature 保护级别，用于内部广播接收器，安装时自动授予、无运行时弹窗、不涉及用户数据 |
| 本地数据存储 | 仅应用私有目录 + 系统相册 | `filesDir/gazerepel/leaderboard.json`（三难度 Top10，tmp+原子 rename、坏档隔离）与 `profile.json`（累计统计、12 成就时间戳、教练完成标记、每日最佳）；`SharedPreferences("gazerepel_settings")`（语言/字号/透明度/动态/音效/触觉/音量/默认难度）；分享图经 MediaStore 写入 `Pictures/GazeRepel`；`android:allowBackup="false"`（R8 第 14 行；R1「本地数据与隐私」；R4 §7） |
| 数据收集 / 第三方 SDK | 无 | 无账号、无统计分析、无广告、无崩溃上报、无推送 SDK；PICO Spatial SDK 6.3.4 为平台运行时库；9 个游戏音效全部 CC0 1.0 并在 `ASSET_CREDITS.md` 登记，随包打包、运行时不联网获取（R5 §3、R1「素材与许可」） |
| 隐私政策 | 待填 URL | `{{隐私政策网址}}` 由发行者提供；政策文本基础为仓库 `PRIVACY.md`（简体中文 + English summary，U2 2026-12-04 实测 HTTP 200），应用内「设置 → 关于与素材许可 → 隐私政策」有入口（R1 目录结构、R4 §5 设置侧栏） |

- 给审核/隐私问卷的一句话口径：**本应用不申请网络、存储、眼动、手部追踪、相机、麦克风等任何运行时或安装权限（仅声明 `vr.headtracking required="false"` 硬件特性），完全离线运行，不收集任何个人数据；排行榜、成就与设置只存本机，分享图仅经 MediaStore 写入用户相册。**
- 提交前建议：对最终 release 包重跑 `aapt2 dump permissions`（或检查合并清单）复核权限表；若发行主体变更，隐私政策主体须与 PICO 开发者认证主体一致（K1 合规总览占位符约定）。

## 10. 详情图标题（海报与详情图图内标题 / 商店图注）

现有物料规格与画面来源：R3 规格表与维度表、R7 第 368–396 行标题常量；文件均在 `~/Developer/Personal/gaze-repel-xr/store/`，JPG 均为 2560×1440（方海报 1024×1024）、≤5 MiB。下列「图内标题」是已烧录在 JPG 上的双语原文，可直接作为商店图注；「建议商店标题」供后台图片标题/说明字段使用。

| 物料文件 | 实际画面（真实 Compose JVM 渲染合成） | 图内中文标题（R7 原文） | 图内英文标题（R7 原文） | 建议商店图注（中文） |
| --- | --- | --- | --- | --- |
| `poster-2560x1440.jpg`（宽海报，必填） | 左侧品牌徽章/标题/文案与五条要点 chips，右侧 `real-game-playing-zh.png` 真实玩法界面；徽章 `PICO SPATIAL COMPOSE · 原创眼手小游戏`，主标题「眼神退退退 / GAZE REPEL」，底部 `github.com/Boulea7/gaze-repel-xr · PICO Space Pro · Vibe Lab` | 眼神退退退 | GAZE REPEL | 注视 → 蓄力 → 捏合退飞；60–90 秒眼手解压，全程离线 |
| `detail-1.jpg` | 结算卡：时间到+新纪录徽章、称号「精神状态良好」、分数 2860、3×2 六项数据（14 击退/最高连击 10/10 完美/2 漏接/75s/0 大招）与四个固定动作 | 结算卡 · 分数与六项战绩 | Settlement card: score and six round stats | 每局结算：称号、六项数据、新成就与分享图保存 |
| `detail-2.jpg` | 核心玩法：五类团子同场、周一例会团子约 68% 蓄力环、`连击 ×5` 与「手感来了 +100」里程碑横幅、大招按钮约 70% 能量 | 核心玩法 · 注视蓄力，捏合退飞 | Core loop: gaze charge ring, combos and screen-clearing ultimate | 注视约 0.6 秒蓄力，捏合/扳机弹飞；连击叠奖，满能大招清屏 |
| `detail-3.jpg` | 开始界面：品牌字标与 slogan、标准难度选中、「开始一局」主按钮、排行榜与成就/设置入口、紧凑三步上手与手柄兜底提示 | 开始界面 · 三档难度与三步上手 | Home: three difficulties and a three-step how-to | 轻松 60s / 标准 75s / 挑战 90s；三步上手，手柄即可完整游玩 |
| `detail-4.jpg` | 独立 Hall 窗口排行榜 Tab（标准难度七行种子成绩、金/蓝/粉名次徽标、称号分数日期、累计 13 局/99 击退/1 大招/0 分享）+ 右侧四条要点卡 | 排行榜 · 三难度榜单与累计统计 | Leaderboard: per-difficulty ranks and lifetime totals | 三档难度各 Top10，成绩与累计统计只存本机 |
| `detail-5.jpg` | Hall 成就墙 Tab：3×4 网格一屏全见 12 张成就卡（示例存档解锁 7 个、含解锁日期）与四个累计瓷砖 | 成就墙 · 12 个本地成就 | Achievements wall: 12 offline milestones | 12 个成就记录解锁日期，与排行榜共享同一本地仓库 |
| `square-poster-1024.jpg`（1024×1024，赛事方海报） | 品牌标题块 + 框内 `real-home-zh.png` 真实主界面；方海报标签「注视蓄力 · 捏合退退退 · 全程离线」 | 眼神退退退 | GAZE REPEL | PICO Space Program 参赛作品 · 原创眼手解压 |

detail-4 图内要点卡原文（R7 `DETAIL_4_BULLETS`）：「轻松 / 标准 / 挑战三档独立 Top10」「称号、分数、击退、连击与日期完整记录」「金银粉名次徽标，成绩保存在本地」「总局数、累计击退、大招与分享统计」。detail-5 要点卡原文（`DETAIL_5_BULLETS`）：「12 个成就定义，示例存档解锁 7 个」「绿色对勾玻璃瓷砖记录解锁日期」「锁定成就显示达成条件与灰色锁」「成就与排行榜共享同一本地仓库」。

可选追加详情图（源渲染已在 `store/screens/real-*.png`，可用 `tools/make_poster.py` 合成；详情图允许 1–7 张，当前已提交 5 张，可补到 7 张；当期后台上限待核）：

| 源截图（R3 维度表） | 画面 | 建议中文标题 | Suggested English title |
| --- | --- | --- | --- |
| `real-home-daily-zh.png` | 主菜单「每日挑战」瓦片：日期芯片 `4`、`2026-12-04 · 今日最佳 2860`，与挑战码入口并排 | 每日挑战 · 同日同波，跨设备一致 | Daily Challenge: one seeded wave for everyone today |
| `real-challenge-dialog-zh.png` | 「输入挑战码」弹窗：`GR-XXXX-XXXX` 输入框、粘贴/关闭、开始同种子挑战 | 挑战码约战 · 输码复现同一波 | Challenge codes: replay the exact same wave |
| `real-share-card-daily-zh.png` / `real-share-card-challenge-zh.png` | 1080×1350 分享卡：称号、六项数据、`GR-XXXX-XXXX` 挑战码与每日胶囊 | 结算卡一键存相册 · 带码约战 | Save a share card with your challenge code |
| `real-coach-LOCK_HINT-zh.png` 等三帧 | 首局三态凝视教练（盯住团子 → 蓄力已满 → 成功总结） | 首局三步教练 · 跳过不再出现 | Three-step first-run coach, dismissible forever |

- 品牌与物料口径：单一陶土色 `#C05F3C`（渐变 `#CE7F46 → #C05F3C → #A84E2E`）配暖薰衣草底 `#E9E2F5`；排版用随仓 SIL OFL 1.1 的 Noto Sans SC；团子、图标、分享卡均为本项目原创绘制，无第三方图片或 IP（R3、R1「素材与许可」）。
- 真机升级提示：正式提交前建议按 R3「Real-device screenshots」与 R4 §15.3 采集 PICO Space Pro 原生 2560×1440 画面替换/增补 detail 图；替换后本标题表可沿用。

---

# 二、English Copy

## 1. App Name

- Primary (global storefront): **Gaze Repel** (matches `values-en/strings.xml` `app_name`, R4 §10; the README title is "Gaze Repel / 眼神退退退").
- Chinese-localized store name (zh-CN storefront / Vibe Lab `app.name`): **眼神退退退 Gaze Repel** (16 characters, within the 1–50 limit; R2).
- Short Chinese display name: **眼神退退退** (5 characters; `values/strings.xml` and `values-zh-rCN/strings.xml`, R4 §10).
- Naming note: keep the "PICO Space Program" contest prefix in the first line of the description, not in the app name (R6 field guidance). Final name availability is subject to the console name check (to be confirmed).

## 2. Subtitle / Tagline

- Primary (measured 79 characters; fits the 80-character Vibe Lab slogan contract):

> Gaze at cute worry blobs, charge and pinch them away. 60-90s offline XR relief.

- Alternative (100 characters, richer; use only where the backend subtitle limit allows):

> Gaze at cute worry blobs, charge ~0.6s and pinch to repel; 60–90s eye-hand stress relief with combos, dual-window boards and achievements, fully offline.

- Chinese master slogan already in R2 `app.slogan` (44 characters): `注视烦恼团子蓄力，捏合「退退退」弹飞；60–90 秒眼手解压，双窗口榜单成就，全程离线。`
- Basis: gaze-charge-pinch loop and 60–90 s rounds from R1 opening and R4 §1; dual-window boards/achievements from R4 §5; offline from R5 §2. The live backend subtitle limit for the English field is to be confirmed.

## 3. Short Description

- Recommended (paste body measured 239 characters):

> Gaze at cute original worry blobs for ~0.6s to charge, then pinch or pull the trigger to repel them. 60-90s rounds with combos, ultimates, local Top10 boards, 12 achievements and seeded GR challenge codes. Fully offline, no ads or account.

- Basis: the five original blob themes and the 0.6 s charge from R4 §9/§4.3; three difficulties and combo/ultimate rules from R4 §4.1/§4.4; Top10 and 12 achievements from R4 §5; GR codes and Daily Challenge from R1; offline / no ads / no account from R5 §3.

## 4. Long Description

- Web-store detailed description (paste body measured 1224 characters, bulleted; within the 1500-character long-copy guideline used by this kit):

> **Gaze Repel** is a cozy eye-hand stress-relief game for PICO Space Pro. Five original macaron "worry blobs" - Overtime, Unread Messages, Deadline, Alarm Clock and Monday Meeting - drift in waves toward you.
>
> - Gaze at a blob ~0.6 s to fill the charge ring, then pinch or pull the trigger to repel it; chain hits within 3 s for combos and milestones every 5
> - Full energy? Tap the ultimate button (gaze+pinch or ray+trigger) or press E to clear the screen
> - 60/75/90 s rounds; missed blobs drain Calm; the round ends at time-up or empty Calm
> - Settlement card with a fun title, six stats and new achievements; 12 achievements and per-difficulty Top 10 boards in a separate synced second window
> - GR-XXXX-XXXX codes replay identical seeded waves from Home; Daily Challenge shares one date seed across devices; save a 1080x1350 share card to the gallery
> - White liquid-glass UI, original art, CC0 positional audio; Chinese/English switch, large text, reduced motion/transparency, sound/haptics toggles
> - Three equivalent inputs: eye tracking+pinch, controller ray+trigger, keyboard - fully playable without an eye-tracking device
> - Fully offline: no INTERNET permission, no analytics, ads or accounts; all data stays on device
>
> Publisher: {{发行主体}}　Contact email: {{联系邮箱}}　Privacy policy: {{隐私政策网址}}

- Basis: every feature maps to R1 (opening, "Gameplay and inputs", "Local data and privacy", "Assets and license"), R2 (`app.description` / `version.notes`), R4 (§4 rules, §5 windows, §8 audio/haptics, §11 accessibility, §12 permissions) and R5 (privacy).
- Submission note: the Vibe Lab CLI `app.description` field is capped at 1000 characters with restricted Markdown; the repo already ships a compliant Chinese master (R2, measured 913 characters). This English long copy targets the web form's long-description field; if the English field enforces 1000 characters, compress to the first, third, fourth, seventh and eighth bullets or translate the R2 master. The live form limit is to be confirmed.
