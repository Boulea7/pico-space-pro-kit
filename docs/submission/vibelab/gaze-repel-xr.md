# 眼神退退退 Gaze Repel · Vibe Lab 提交包（gaze-repel-xr）

- 生成日期：2026-12-05
- 目标表单：PICO Vibe Lab「发布新作品」`https://developer-cn.picoxr.com/vibelab/myapp/create`（中国大陆地区；云打包统一签名，只收 GitHub 仓库地址 + 40 位 Commit ID，不收 APK）
- 表单事实基准：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（2026-12-05 只读实测，含逐字段限制与选项）
- 应用仓库（只读核对，未改动）：`/Users/ln/Developer/Personal/gaze-repel-xr`
- 套件侧相关旧稿：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/gaze-repel-xr.md`（2026-12-04 全赛事稿，含金陀螺/路演）、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/store-kit/listing/gaze-repel-xr.md`（中英文商店文案包）
- 本包用途：把网页表单每个字段的填写内容、字数实测、素材路径与目检结论一次备齐；**不代提交**。联系邮箱与协议勾选必须由用户本人完成。

---

## 0. 提交身份与锁定项（填表前先确认）

| 项 | 值 | 证据（2026-12-05 实测） |
| --- | --- | --- |
| GitHub 仓库地址（表单用，无 `.git` 后缀） | `https://github.com/Boulea7/gaze-repel-xr` | `vibelab.yaml` `build.repo_url`；`gh repo view Boulea7/gaze-repel-xr` 返回 `visibility=PUBLIC`、`defaultBranchRef=main` |
| `git remote get-url origin` | `https://github.com/Boulea7/gaze-repel-xr.git` | 本机仓库实测 |
| 仓库可见性 | **公开（Public）**，表单选「公开」，不需要 Deploy Key | `gh repo view`；`git ls-remote origin` 可直接读取 |
| 最新提交 SHA（当前可填） | `823e8aafe9beedcb1eab47d86b3a55485ff8ca20` | 本机 `git rev-parse HEAD`；`git ls-remote origin` 的 `HEAD`/`refs/heads/main` 同为该 40 位；工作区 `git status` 干净 |
| SHA 时效性 | **最终提交日必须重跑 `git rev-parse HEAD`**；若期间有新提交，先 `git push` 再用新 SHA。平台锁定该 commit 构建 | `docs/PUBLISHED_REPOS.md` 迭代记录：gaze-repel-xr 12-04 15:05 推送头即 `823e8aafe9be` |
| 包名 / applicationId | `io.github.boulea7.gazerepel` | `app/build.gradle.kts` `defaultConfig.applicationId`；自检器 PASS「非模板默认值」。**首次提交后不可改** |
| 版本名称（展示字符串） | `0.1.0`（5/50 字符） | `app/build.gradle.kts` `versionName="0.1.0"`；`vibelab.yaml` `version.name` |
| versionCode | 工程内为 1；**Vibe Lab 平台覆写**，无需关心 | CONSOLE_MAP §1.4 |
| 技术栈 | **Android Spatial**（页面单选精确选项） | `vibelab.yaml` `build.tech_stack: android_spatial`；Kotlin + PICO Spatial SDK BOM 6.3.4 Spatial Compose |
| 内容类型 | **游戏**（页面单选） | `vibelab.yaml` `category: game` |
| 本地构建/自检证据 | `app/build/outputs/apk/release/app-release-unsigned.apk`，26,767,059 字节（25.53 MiB，2026-12-05 02:25 构建）；`python3 -I tools/vibelab_check.py --apk <apk>` 实测 **PASS 26 · WARN 0 · FAIL 0**；zipalign `-P 16` 与 arm64 16KB ELF 对齐通过 | 本次会话实跑 |
| 云构建合规 | Gradle wrapper 8.13、AGP 8.13.2、compile/targetSdk 35、minSdk 32、JDK 17 字节码目标、仅 arm64-v8a、依赖仅公开 Maven；release 不挂签名配置（平台统一签名）；无 `local.properties`/密钥入库 | `app/build.gradle.kts`、`vibelab.yaml`、`tools/vibelab_rules.json` |
| Space Program 关联 | 作品简介首行已含 `【PICO Space Program 参赛作品】`（826 字稿第一行即此前缀，自检器 PASS） | `vibelab.yaml` `app.description`；CONSOLE_MAP §2.3 |

---

## 1. 表单字段表（按页面从上到下）

字数均用 `/tmp/lamp-assets-venv/bin/python -I` 按 Python `len()`（与页面 JS 字符计数同口径，全部为 BMP 字符）实测；素材尺寸用 Pillow 实测。

| # | 页面字段 | 必填 | 填写内容（本包推荐值） | 字数 / 规格实测 | 来源文件 |
| --- | --- | --- | --- | --- | --- |
| 1 | 目标发布地区 | 固定 | 中国大陆地区（不可选） | — | CONSOLE_MAP §1.3 |
| 2 | GitHub 仓库地址 | 是 | `https://github.com/Boulea7/gaze-repel-xr` | 合法 URL；发布后仓库地址不能改 | `vibelab.yaml`；`gh repo view` |
| 3 | 仓库可见性 | 是（输入 URL 后出现） | 公开 | — | `gh repo view` = PUBLIC |
| 4 | GitHub Commit ID | 是 | `823e8aafe9beedcb1eab47d86b3a55485ff8ca20`（提交当天刷新） | 40 位十六进制，校验通过 | `git rev-parse HEAD` / `git ls-remote` |
| 5 | 技术栈 | 是，单选 | **Android Spatial** | 页面预设项 | `vibelab.yaml` `build.tech_stack` |
| 6 | 内容类型 | 是，单选 | **游戏** | 页面预设项 | `vibelab.yaml` `category: game` |
| 7 | 特性标签 | 是，多选 ≥1 | 默认勾 **「手柄」**（枚举 `controller_support`，platform_code 8，规则字典中文「支持手柄」）。若提交前完成真机眼动走查（见 §5-R1），加勾 **「视线追踪」**（`eye_tracking`/3）与 **「手势追踪」**（`hand_tracking`/2） | 至少 1 项；选项以页面为准 | `vibelab.yaml` `build.features: [controller_support]` 及注释策略；`docs/SPEC.md` 提交前纪律 |
| 8 | 版本名称 | 是 | `0.1.0` | 5/50 字符 | `app/build.gradle.kts`；`vibelab.yaml` |
| 9 | 版本说明 | 是 | 用 §2.3 粘贴稿 C（网页推荐新稿） | **486/1000 字符** | 本包据 `README.md`/`vibelab.yaml` 重写；CLI 路线可用 yaml 原 notes（776/1000，见 §2.3 注） |
| 10 | AI IDE | 是，单选 | **Claude Code**（下拉精确选项） | 预设项 | `vibelab.yaml` `build.ai_tool: "Claude Code"`（注释如实记录 Haiku+Opus 混合、全程经 Claude Code 驱动） |
| 11 | 主要 AI 模型 | 是，可搜索/自定义 | 自定义输入 **`Claude（Haiku+Opus）`** | **18/20 字符**（页面自定义上限 20） | `vibelab.yaml` `build.ai_model` 原意（原句 23 字符超自定义上限，故压缩） |
| 12 | 队友 | 否 | 留空 | 最多 3 人、每人 ≤20 字符；纯文本 | `vibelab.yaml` `teammates: []`（本人项目 + AI Agent，AI 不计队友） |
| 13 | 作品名称 | 是 | `眼神退退退 Gaze Repel` | **16/50 字符** | `vibelab.yaml` `app.name`；`app/src/main/res/values/strings.xml` `app_name` |
| 14 | 一句话简介 | 是 | 用 §2.1 粘贴稿 A（交叉评审强化版，**57/80 字符**；yaml 原 44 字稿逐字保留在 §2.1 注，CLI 路线可用） | **57/80 字符** | 本包 2026-12-05 评审改写；原句 = `vibelab.yaml` `app.slogan`（44） |
| 15 | 作品简介 | 是，富文本 | 用 §2.2 粘贴稿 B（yaml `app.description` 全文，首行必须是参赛前缀） | **826/1000 字符**（含 Markdown 标记与换行；首行 `【PICO Space Program 参赛作品】`） | `vibelab.yaml` `app.description`；自检器前缀 PASS |
| 16 | 内容标签 | 是，多选/自定义，≤5 个、每个 ≤10 字 | 下拉字典选 3 个：**休闲益智、动作射击、竞技娱乐**；自定义输入 2 个：**眼动解压、离线单机** | 共 5 个；每个 4 字符 | 页面字典（CONSOLE_MAP §1.3）；`tools/vibelab_rules.json` 标签枚举（`casual_puzzle`/`action_shooter`/`competitive`） |
| 17 | 作品图标 | 是 | 上传 `/Users/ln/Developer/Personal/_assets/vibelab/gaze-repel-xr/icon-1024.jpg`（仓库 `store/icon-1024.jpg` 字节副本）；备选 `icon-1024.png` | 1024×1024 JPEG，55,496 字节（54.2 KiB）≤4MB；PNG 备选 195,782 字节 | `store/icon-1024.jpg`（`tools/make_icon.py` 生成，R1001 同源） |
| 18 | 宣传海报（横版） | 是 | 上传 `.../_assets/vibelab/gaze-repel-xr/poster-2560x1440.jpg` | 2560×1440（16:9）JPEG，291,121 字节（284.3 KiB）≤5MB | `store/poster-2560x1440.jpg` |
| 19 | 详情页截图 | 是，1–7 张 | 按 §3 顺序上传 `detail-1.jpg` … `detail-7.jpg`（staging 目录同名文件），**7 张全传** | 均 2560×1440 JPEG，197–359 KiB，单张 ≤5MB | `store/detail-1..7.jpg` |
| 20 | 详情页视频 | 否 | 不上传（仓库无 MP4；`vibelab.yaml` `videos: []`） | 选填；若录制约 1–3 分钟实机视频，需 mp4 ≤500MB + 2560×1440 封面 | `docs/ROADSHOW.md` §1 分镜可作录制脚本 |
| 21 | 联系邮箱 | 无星号但平台提示务必填写 | **【用户本人填写】**（接收审核与平台通知；≤50 字符邮箱格式）。仓库刻意不含个人邮箱 | — | 任务要求留空；`vibelab.yaml` 注释「contact_email intentionally omitted」 |
| 22 | 审核备注 | 否，≤1000 | 用 §2.4 粘贴稿 D（交叉评审改为带时间序的 3 分钟编号脚本，修正 Hall 按钮真实文案） | **751/1000 字符** | 本包撰写，覆盖限时体验路径/多窗口入口/无需电脑伴侣/无需网络/无测试账号/兜底输入/挑战码 |
| 23 | 提交须知复选框 | 是 | 用户本人勾选同意《创作者平台用户协议》《创作者平台隐私政策》 | 必勾 | CONSOLE_MAP §1.3（注意页面两个链接文字互换，是站点笔误） |

> 页面下拉里混入 4 个未翻译 i18n key（`vibelab_server_vibe_app_tag_productivity` 等），内容标签只选上面的中文字典项或自定义，不要选 key 项。

---

## 2. 可直接粘贴的文案（字数已用 Python 复核）

### 2.1 一句话简介（网页推荐粘贴稿 A：57/80 字符，2026-12-05 交叉评审强化版）

```text
加班、催更、未读消息化成烦恼团子：注视蓄力，捏合「退退退」弹飞；60–90 秒眼手解压，双窗口榜单成就，全程离线。
```

改写理由（PICO 审核员 + 比赛评委视角）：原 44 字稿「注视烦恼团子蓄力，捏合『退退退』弹飞；60–90 秒眼手解压，双窗口榜单成就，全程离线。」机制准确但偏功能罗列，列表页里情绪钩子不足。新稿把游戏内真实团子阵容中最有共鸣的三个压力源（加班、催更、未读消息，见 §2.2 与 detail 图道具）提到句首，先给「把烦恼弹飞」的情绪与创新点，再落眼手机制、时长、双窗口与离线；57 字符仍有 23 字余量，所有事实与 §2.2/截图一致，未新增任何承诺。

与 yaml 的关系：原 44 字稿仍是 `vibelab.yaml` 的 `app.slogan` 原文（本评审已用脚本逐字比对一致）。**网页表单直接粘上面的新稿即可**；若走官方 CLI 路线并要求 yaml 与网页同稿，需在 `/Users/ln/Developer/Personal/gaze-repel-xr` 把 `app.slogan` 同步为新稿、提交新 commit 并按 §4-3 刷新 SHA（当前锁定的 `823e8aa…` 不受影响，网页粘贴内容不经过 yaml）。

### 2.2 作品简介（826/1000 字符，= `vibelab.yaml` `app.description` 原文；首行前缀不可删、不可移）

```text
【PICO Space Program 参赛作品】
**眼神退退退 / Gaze Repel** 是一款面向 PICO Space Pro 的眼手解压小游戏：圆润可爱的原创「烦恼团子」（加班、未读消息、催更、闹钟、周一例会）成波从远处飘来，注视团子约 0.6 秒填满蓄力环，捏合或扣动扳机释放「退退退」把它弹飞；视线连串可叠连击，能量满时点按大招按钮 / 手柄扳机 / 键盘 E 即可清屏。
- 60/75/90 秒三档难度，确定性波次、伪纵深 Canvas 动画与粒子反馈
- 主窗口完整游戏循环 + 独立第二窗口「排行榜与成就墙」，同进程状态实时同步
- 结算卡含称号梗、六项数据与 12 个本地成就，可渲染 1080×1350 分享图经 MediaStore 保存到相册
- 挑战码同种子约战：结算卡与分享图带 GR-XXXX-XXXX 码（难度+确定性波次种子+校验和），主菜单输码即复现同一波团子，纯本地离线社交闭环
- 每日挑战：主菜单「每日挑战」按本地日历日期派生确定性种子（固定标准难度，同日同波、跨设备一致），每日期最佳分存本机 Profile，菜单瓦片/结算条/分享卡胶囊显示日期与今日最佳
- 团子位置立体声像：击退 boing 与漏接 drop 按团子在游戏区的水平位置走等功率声像（左=cosθ、右=sinθ），主音量与静音设置照常生效
- 首局上下文凝视教练：真实事件驱动的三态气泡（盯住→蓄力满捏合→首次击退成功），完成或跳过一次即写入 profile 永久关闭
- 白色液态玻璃主题令牌、中英双语即时切换、降低透明度 / 大字号 / 减弱动态 / 音量 / 触觉开关
- 眼动 + 捏合、手柄射线 + 扳机、键盘（方向键 / Space / E）三条等价输入路径；无眼动也可完整游玩
- 纯离线：不申请 INTERNET 权限，无统计 / 广告 / 账号；音效全部为 CC0 并在 ASSET_CREDITS.md 登记
```

粘贴提示：该字段是富文本编辑器（支持 Markdown 子集：H1–H3、加粗、列表、链接、代码块）。若自动化填充后 `**` 原样显示，改用编辑器工具栏把首段产品名设为加粗、把 10 条特性转为无序列表；**第一行 `【PICO Space Program 参赛作品】` 必须保持为正文第一行**（Space Program 提交靠同一 GitHub 链接 + 此前缀关联，见 CONSOLE_MAP §2.3）。

### 2.3 版本说明（网页表单推荐稿，486/1000 字符）

```text
首个可玩版本 V0.1.0。核心体验：在 PICO Space Pro 上注视飘来的原创「烦恼团子」（加班、未读消息、催更、闹钟、周一例会）约 0.6 秒填满蓄力环，捏合或扣动扳机把它「退退退」弹飞；视线连串击退叠连击，能量满后点底部大招按钮或按手柄扳机清屏。
- 轻松 60 秒 / 标准 75 秒 / 硬核 90 秒三档难度，3-2-1 倒计时、精神值、暂停与结算卡
- 结算卡含分数、击退数、最高连击、满蓄完美、漏接、用时六项数据、趣味称号与新成就
- 独立第二窗口「排行榜与成就墙」：三档难度各 Top10、12 个本地成就墙与累计统计，同进程实时同步
- 结算卡与 1080×1350 分享图带 GR-XXXX-XXXX 挑战码，主菜单输码复现同一波；每日挑战按日期派生种子，同日同波
- 首局三态凝视教练；中英双语、大字号、降低透明度、减弱动态、音量与触觉开关
- 眼动+捏合、手柄射线+扳机、键盘（Space 击退 / E 大招）三条等价路径，无眼动也能完整游玩
- 纯离线：不申请网络权限，无账号、统计与广告；音效全部 CC0，美术原创，代码 MIT 开源
```

注：若走官方 CLI（`@picoxr/pico-release-cli-cn`）路线，版本说明直接用 `vibelab.yaml` 的 `version.notes` 原文（实测 776/1000，合规）；但该段是内部 changelog 口径，其中「全量 153 个 JVM 测试」为 2026-12-04 早些时候计数（`README.md` 最新口径为 172 个用例），网页表单建议用上面的 486 字玩家向新稿，不写易过期的测试数字。

### 2.4 审核备注（751/1000 字符，2026-12-05 交叉评审改为 3 分钟编号体验脚本）

```text
审核员您好，本作为 PICO Space Pro 原生 Android Spatial 应用（Kotlin + PICO Spatial SDK 6.3.4），由 Vibe Lab 云端构建统一签名，安装后在头显应用库打开即可体验；无需电脑伴侣、无需网络、无需注册账号，也没有测试账号。
3 分钟体验路径：① 主菜单选「标准 75s」→ 点「开始一局」，等 3-2-1 倒计时；② 注视任意烦恼团子约 0.6 秒，团子外圈蓄力环与底部目标条填满（detail-2 的 68% 是蓄力中途状态），随即捏合手指或扣动扳机，把它「退退退」弹飞——这是核心眼手循环；③ 连续击退叠连击，能量满后点底部「退！退！退！」按钮或扣扳机释放清屏大招。
再用约 1 分钟验证多窗口：④ 首局结算卡点底部 Hall 按钮（有新成就时显示「查看成就墙」，无新成就时显示「查看排行榜」），或回主菜单点「排行榜与成就」、对局中点右上角九宫格图标，打开独立第二窗口「排行榜与成就墙」：三难度 Top10 与 12 个本地成就同进程实时同步（detail-4/5）；⑤ 主菜单「挑战码约战」输入 GR-JBGW-WXKQ（已校验有效：标准难度、种子 20261204），可开出与 detail-1/6 相同的波次；「每日挑战」按本地日期同日同波（detail-7 所印 GR-KXPW-XGX8 同样校验有效）。
兜底：若眼动未校准，全程可用手柄射线+扳机完整游玩；连接键盘时 Tab/方向键选目标、Space 击退、E 放大招。首局三态凝视教练可一键跳过。
说明：详情图与海报是仓库真实生产 Compose 界面经 JVM/Roborazzi 渲染后合成的商店图，非头显实拍；应用不申请 INTERNET 权限，所有成绩仅存本机。
```

改写要点：旧稿是两段密集说明，且把结算卡入口写成「查看排行榜」——实际 `GazeCopy.kt` 中 `viewHallButton="查看排行榜"` 与 `viewAchievementsButton="查看成就墙"` 是两个文案，结算卡仅在本局有新成就时（首局必解锁若干）显示「查看成就墙」（`SettlementCard.kt` `onViewHall`），旧稿文案可能让审核员在结算卡上找不到同名按钮。新稿按时间序编号，把「眼手核心循环（约 90 秒）」与「独立第二窗口（再约 1 分钟）」两个评分关键体验显式排进 3 分钟，并给出三条可达入口与截图对照。

其中测试挑战码 `GR-JBGW-WXKQ` 经 `ChallengeCode.parse` 单测断言有效（种子 20261204 / 标准难度；`app/src/test/kotlin/.../i18n/GazeCopyStringsTest.kt` 第 165–169 行），审核员输入后可开出与详情图一致的波次。本次交叉评审另用独立 Python 按 `core/ChallengeCode.kt` 的 40-bit 布局（8 个 5-bit 字母表索引 + 6-bit 校验和）重写编解码实测：`GR-JBGW-WXKQ` 解码为 ordinal=1（标准）、seed=20261204、校验和自洽，且 `encode(标准, 20261204)` 逐字符复现该码；detail-7 所印每日码 `GR-KXPW-XGX8` 亦解码有效（标准、seed=896346730、校验通过）。

### 2.5 选项对照（防选错）

- 特性标签页面选项 ↔ 仓库枚举：`手柄`=`controller_support`(8)；`视线追踪`=`eye_tracking`(3)；`手势追踪`=`hand_tracking`(2)；`体感追踪`=`body_tracking`(1)；`表情模拟`=`expression_simulation`(4)；`Avatar`=`avatar`(5)；`混合现实`=`mixed_reality`(6)；`混合现实捕捉`=`mixed_reality_capture`(7)；`不支持上述任何特性`=`none`(9，互斥)。
- 内容标签字典 ↔ CLI 预设键：休闲益智=`vibelab_server_vibe_app_tag_casual_puzzle`（yaml 现用键）；动作射击=`..._action_shooter`；竞技娱乐=`..._competitive`。网页可直接点中文项；CLI yaml 路线只允许恰好 1 个预设键，故 yaml 保留 `casual_puzzle` 不变。
- AI IDE 页面预设含 `Claude Code`（精确匹配，不要选成「其他」）。

---

## 3. 素材清单与逐张目检结论

上传暂存目录（本包实际上传源，已建好）：`/Users/ln/Developer/Personal/_assets/vibelab/gaze-repel-xr/`
其中 9 个必填/主用文件与仓库 `store/` 原文件 **sha256 逐一比对一致（字节副本）**；`icon-1024.png` 为同像素无损转码备选。所有尺寸/体积用 `/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0）实测。

| 表单上传位 | 仓库源路径（根 `/Users/ln/Developer/Personal/gaze-repel-xr/`） | 暂存文件 | 尺寸 | 格式 | 体积 | 画面内容与 2026-12-05 Read 目检结论 |
| --- | --- | --- | --- | --- | --- | --- |
| 作品图标 | `store/icon-1024.jpg` | `icon-1024.jpg` | 1024×1024 | JPEG | 55,496 B（54.2 KiB） | 赤陶色玻璃圆角卡 + 原创紫色加班团子笑脸，暖色浅底；无文字、无第三方 IP、无近黑大底；合规（≤4MB）。另备 `icon-1024.png`（1024×1024 PNG，195,782 B / 0.187 MiB） |
| 横版宣传海报（必填） | `store/poster-2560x1440.jpg` | `poster-2560x1440.jpg` | 2560×1440 | JPEG | 291,121 B（284.3 KiB） | 左：技术栈/品类徽章（原文「PICO SPATIAL COMPOSE · 原创眼手小游戏」，**无 Space Program 赛事 logo**——赛事关联靠简介首行前缀 + 同一 GitHub 链接，不靠海报徽章）、「眼神退退退 / GAZE REPEL」、玩法文案、6 个特性胶囊、仓库地址；右：真实对局帧（蓄力环 68%、连击×5、大招 70%、目标「周一例会团子」）。文字完整无裁切；仅一个小面积黑色胶囊「注视→蓄力→捏合退飞」，非大面积近黑底；无 IP 名、无真人/房间 |
| 详情图 1 | `store/detail-1.jpg` | `detail-1.jpg` | 2560×1440 | JPEG | 246,576 B（240.8 KiB） | **结算卡**：标题「结算卡 · 分数与六项战绩」；称号「精神状态良好」、挑战码 GR-JBGW-WXKQ、分数 2860、六项数据、5 个新成就、保存分享图/再来一局/查看成就墙/返回主页按钮。卡后为中灰遮罩（非近黑）；文字完整 |
| 详情图 2 | `store/detail-2.jpg` | `detail-2.jpg` | 2560×1440 | JPEG | 201,741 B（197.0 KiB） | **核心玩法**：「核心玩法 · 注视蓄力，捏合退飞」；对局中五只原创团子、目标团子紫色蓄力环约 68%、「手感来了 +100」横幅、HUD（1:02/550/连击×5/精神 100/大招 70）、底部大招按钮与目标条 |
| 详情图 3 | `store/detail-3.jpg` | `detail-3.jpg` | 2560×1440 | JPEG | 287,614 B（280.9 KiB） | **开始界面**：品牌名、三档难度（轻松/标准/硬核，标准选中）、开始一局、排行榜与成就/设置、每日挑战（2026-12-04 日期芯片）与挑战码约战瓦片、三步上手、手柄/键盘兜底绿条；无裁切 |
| 详情图 4 | `store/detail-4.jpg` | `detail-4.jpg` | 2560×1440 | JPEG | 261,845 B（255.7 KiB） | **Hall 排行榜**：独立窗口「排行榜与成就墙」标准难度 Top 榜（称号/分数/击退/连击/日期、金银粉名次徽标）、「用标准开一局」CTA、累计统计 13/99/1/0；右侧 4 条要点卡。数据为截图测试种子样例，非真实个人数据 |
| 详情图 5 | `store/detail-5.jpg` | `detail-5.jpg` | 2560×1440 | JPEG | 304,101 B（297.0 KiB） | **Hall 成就墙**：12 成就 3×4 网格（7 解锁带日期/5 灰色锁）、解锁条件文案、累计统计；文字完整 |
| 详情图 6 | `store/detail-6.jpg` | `detail-6.jpg` | 2560×1440 | JPEG | 367,200 B（358.6 KiB） | **挑战码闭环**：左侧 4 条要点 + 主菜单输码弹窗（占位「例如 GR-JBGW-WXKQ」、粘贴/关闭/开始按钮），右侧 1080×1350 分享卡（同码、2860 分、五只团子）；小面积黑色「主菜单输码弹窗」胶囊 |
| 详情图 7 | `store/detail-7.jpg` | `detail-7.jpg` | 2560×1440 | JPEG | 301,556 B（294.5 KiB） | **每日挑战闭环**：主菜单每日瓦片（日期 2026-12-04 · 今日最佳 2860）+ 每日结算帧（每日条、码 GR-KXPW-XGX8、3240 分）+ 右侧 4 条要点；文字完整 |
| （选备，不传 Vibe Lab 表单） | `store/square-poster-1024.jpg` | `square-poster-1024.jpg` | 1024×1024 | JPEG | 119,545 B（116.7 KiB） | 方形主视觉，供 Space Program 规则 PDF 提到的 1:1 海报材料/路演使用；Vibe Lab 现行表单只有横版海报入口 |

补充素材源（不直接上传，供替换/再合成）：`store/screens/real-*.png` 共 18 帧真实 Compose JVM 渲染（主窗口 2240×1360、Hall 1920×1440、分享卡 1080×1350，含中英、教练三态、XL 大字号、每日/挑战）；再生成命令见 `store/README.md`（`:app:recordStoreScreens` + `/tmp/lamp-assets-venv/bin/python tools/make_poster.py`）。仓库内无视频文件。

目检合规结论：全部 9 张上传图均为项目原创界面/美术，**未出现**任务点名的第三方 IP 文字或形象（Kiroshi、ctOS、三体/智子/面壁者、Night City/2077、Hogwarts 等均无）；无真实房间、真人或他人隐私画面；无半截/裁切文字；无大面积近黑底色（黑色仅用于小胶囊标签与图标内深色五官）；所有文件远低于 4MB/5MB 上限，**无需缩放/补边/转码合规处理**（PNG 图标仅为格式备选）。

---

## 4. 待用户本人补 / 确认的项

1. **Vibe Lab 联系邮箱**（字段 21）：由用户填写本人有效邮箱（≤50 字符、邮箱格式），用于作品反馈与平台通知；本包与仓库均不含该邮箱。
2. **提交须知协议勾选**（字段 23）：《创作者平台用户协议》《创作者平台隐私政策》复选框必须本人阅读后勾选；提交审核按钮也由本人或在本人明确授权后由代理点击。
3. **提交当天刷新 Commit SHA**：在 `/Users/ln/Developer/Personal/gaze-repel-xr` 执行 `git rev-parse HEAD`；若有新提交先 `git push origin main`，并用该 HEAD 跑 `./gradlew --offline assembleRelease` 与 `python3 -I tools/vibelab_check.py --apk app/build/outputs/apk/release/app-release-unsigned.apk`（目标 0 FAIL），再把新 40 位 SHA 填入表单与 Space Program 作品确认。
4. **特性标签最终口径**：是否在提交前完成 PICO Space Pro 真机眼动+捏合走查（清单见 `docs/SPEC.md` §15.3/§15.4 与 `store/README.md`「Real-device screenshots」，约 10–30 分钟；另有 `docs/SOAK_CHECKLIST.md` 30 分钟浸泡协议）。完成并回填后可加勾「视线追踪」「手势追踪」；未完成则保持仅「手柄」（与 `vibelab.yaml` 机器清单一致）。
5. **Space Program 侧动作**（Vibe Lab 之外但同包关联）：确认报名手机号与报名状态（站点无登录态，需用户提供报名手机号，见 CONSOLE_MAP §3）；在 `https://spaceprogram-cn.picoxr.com/`「提交参赛作品」填报名手机号、作品名 `眼神退退退 Gaze Repel`、仓库 URL `https://github.com/Boulea7/gaze-repel-xr`、「是否均已提交 Vibe Lab」选是。截止 **2026-12-19 09:00（北京时间）**，建议 Vibe Lab 尽早提交以预留自动化打包+人工审核与驳回重提时间。
6. **素材授权确认**：团子美术/图标/海报为原创（MIT 代码仓库内）、9 个音效 CC0 1.0（台账 `ASSET_CREDITS.md`）、Noto Sans SC 为 SIL OFL 1.1；提交即表示创作者对第三方素材授权负责（参赛条款同样要求列明来源，台账已齐）。
7. 若用户希望队友署名：在「队友」字段填纯文本姓名（≤20 字符、最多 3 人、不重名）；当前默认留空。

---

## 5. 风险项

- **R1（最重要，证据口径）真机验收尚未回填**：眼动注视蓄力/裸手捏合链路、独立 Hall 窗口真机表现、MediaStore 保存相册、设置持久化与 30 分钟稳定性仍待设备所有者在 PICO Space Pro 上按 `docs/SPEC.md` §15 亲自走查，相关复选框保持未勾选（Agent 不代勾）。代码链路已实现并有 172 个 JVM 测试 + Roborazzi 真实界面截图覆盖，但 JVM 不能替代头显验收。影响：(a) 特性标签按仓库纪律默认只勾「手柄」；(b) 简介/审核备注如实描述眼动+捏合玩法（这是真实代码路径，平台 Spatial Compose hover/click 由系统眼动+捏合/手柄路由），审核员云端打包后会在真机上体验，若眼动链路有问题会在人工审核暴露——建议提交前先做 §4-4 的短走查。
- **R2 商店图非头显实拍**：`store/*.jpg` 是 Robolectric+Roborazzi 在 JVM/NATIVE Skia 下渲染的**真实生产 Compose 界面**合成图（非插画、非模板图），但不是 PICO Space Pro 原生截图。审核备注 D 已主动如实说明；不影响云端构建（平台构建的是 GitHub 源码）。若走查时采集到 2560×1440 真机帧，可按 `store/README.md` 清单替换 detail 或增补（总数 ≤7），并重新跑 `tools/make_poster.py` 与自检器。**优先级最高的两张真机帧**：① SharedSpace 中主对局窗口与 GazeRepelHall 第二窗口同框（直接对应 Space Program 评分「交互体验 15 分：多窗口是基本要求」，现有 detail-4/5 只分别展示 Hall 内容、无两窗同框）；② 眼动蓄力环满环 + 裸手捏合/手柄射线的真机交互帧（现有 detail-2 只有蓄力环 UI、detail-3 用图标表达捏合）。拿到后可替换 detail-2/detail-4 或在 7 张额度内重排。
- **R3 Commit 锁定与时效性**：表单审核/构建锁定所填 commit；当前 SHA 已在公开 GitHub main 上可拉取。提交日若仓库前进，必须更新 SHA（见 §4-3）；不要填本地未推送的 SHA（云端拉不到）。
- **R4 包名不可变**：`io.github.boulea7.gazerepel` 不是模板默认包名、与套件其他仓库 applicationId 不重复；首次提交后改包名等于另一个应用。提交前请用户最终确认。
- **R5 字段长度与富文本**：全部文案经 Python `len()` 复测在限内，余量分别为 AI 模型 18/20（仅余 2，最紧）、一句话简介新稿 57/80（余 23；yaml 原 44 字稿余 36）、版本说明 486/1000、审核备注新稿 751/1000（余 249）、作品简介 826/1000（余 174，含 Markdown 符号）。若页面按渲染后纯文本计数更宽松；若编辑器粘贴吞掉格式需手动重建列表/加粗；参赛前缀必须在正文第一行。
- **R6 AI 模型控件**：页面模型字段是可搜索下拉（数百项目录）+ 自定义（≤20 字符）。`Claude（Haiku+Opus）` 18 字符可走自定义；若实际控件不接受自定义或校验口径不同，改为搜索选择目录中实际使用的 Claude 型号（由用户按真实使用确认，真实性由创作者负责；`vibelab.yaml` 注释已声明 Haiku 批量扇出 + Opus 关键集成/评审）。
- **R7 标签数量口径不一致**：今天实测页面文案为内容标签最多 5 个（本包按 5 个备齐）；官方发布指南文档写最多 10 个。以页面为准。特性标签为多选且至少 1 项，「不支持上述任何特性」与其他项互斥，不要误勾。
- **R8 无视频**：详情视频选填，缺视频不影响提交；7 张详情截图已满足必填。若要录视频，按 `docs/ROADSHOW.md` §1 的 3 分钟分镜（钩子→注视蓄力捏合→连击大招→结算/分享→Hall 双窗口→挑战码/每日→开源）录制，mp4 ≤500MB、1080p/1440p，并配 2560×1440 封面（可用 `poster-2560x1440.jpg`）。
- **R9 时间窗**：Space Program 报名与作品提交 2026-12-19 09:00（北京）截止；Vibe Lab 提交后走「云端打包校验（Android Spatial 自动）→ 人工审核」，拒绝后可按日志重新提交。建议 12-12 前完成 Vibe Lab 提交，留出驳回修复窗口；12-04~12-18 北京/上海/广州有线下真机调试预约。
- **R10 云端构建红线**：不要在提交前给 `app` release 加 Custom Keystore/签名文件、不要提交 `local.properties` 或任何密钥、不要引入 mavenLocal/私有源或构建期 Node 调用；当前仓库全部满足且自检 26 PASS。平台统一签名，仓库里的 unsigned APK 仅用于本地自检，不随表单上传。
- **R11 表单站点自身瑕疵**：提交须知两个协议链接文字互换（用户协议链到隐私政策文档）；字段限制以页面实测（CONSOLE_MAP）为准，文档与页面冲突处已在本包标注。

---

## 6. 网页提交操作顺序（供本人或获授权代理执行）

1. 用已登录 PICO SSO 的浏览器（按全局规则优先 Ego Lite；本任务调查实例为用户默认实例 TaskSpace id=2）打开 `https://developer-cn.picoxr.com/vibelab/myapp/create`。
2. 按 §1 字段表顺序填写：先填 GitHub URL → 等「仓库可见性」出现选「公开」→ 填 40 位 Commit（提交当天刷新）→ 技术栈 Android Spatial → 内容类型 游戏 → 特性标签（默认仅「手柄」，按 R1 决定是否加眼动/手势）→ 版本名称 `0.1.0` → 版本说明粘贴 §2.3 → AI IDE 选 Claude Code → AI 模型自定义 `Claude（Haiku+Opus）` → 队友留空。
3. 素材区：作品图标上传 `_assets/vibelab/gaze-repel-xr/icon-1024.jpg`（若控件只接受 PNG 则用同目录 `icon-1024.png`）；海报上传 `poster-2560x1440.jpg`；详情截图按 detail-1→detail-7 顺序多选上传（多文件 input，顺序即展示顺序）；视频留空。
4. 文案区：作品名称 `眼神退退退 Gaze Repel`；一句话简介粘贴 §2.1；作品简介粘贴 §2.2 并确认首行前缀与列表格式；内容标签按 §1-16 选/输 5 个。
5. 其他信息：联系邮箱由用户本人填入；审核备注粘贴 §2.4。
6. 通读一遍（重点：前缀首行、SHA 40 位、包名未在表单出现但仓库 applicationId 已锁定、图片 7 张顺序），勾选协议；**「保存草稿」或「提交审核」均为有副作用动作，须用户明确授权后执行**。提交后在「我的作品」查看状态；若自动化打包失败，读拒绝原因日志，在仓库修复、提交新 commit、用新 SHA 重新提交。
7. 同步完成 Space Program 官网作品确认（§4-5）。

CLI 备选（不与网页冲突）：官方 `@picoxr/pico-cli` / `@picoxr/pico-release-cli-cn` 读取仓库根 `vibelab.yaml`（CLI 会剥离团队扩展键；`commit_sha` 省略时用本地 Git HEAD；标签路线只接受 1 个预设键 `casual_puzzle`，与网页 5 标签不冲突——网页标签是表单侧独立填写）。

---

## 7. 事实来源与本次核验记录

- 仓库：`/Users/ln/Developer/Personal/gaze-repel-xr/` —— `README.md`、`vibelab.yaml`、`app/build.gradle.kts`、`store/README.md`、`docs/SPEC.md`（§4/§5/§12/§15）、`docs/ROADSHOW.md`、`docs/SOAK_CHECKLIST.md`、`PRIVACY.md`、`ASSET_CREDITS.md`、`tools/make_poster.py`（detail 映射与标题常量）、`tools/vibelab_check.py` + `tools/vibelab_rules.json`、`app/src/test/kotlin/.../i18n/GazeCopyStringsTest.kt`、`core/ChallengeCode.kt`。
- 套件侧：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/gaze-repel-xr.md`（2026-12-04 旧全稿）、`docs/store-kit/listing/gaze-repel-xr.md`（文案字数底稿）、`docs/PUBLISHED_REPOS.md`（发布与推送记录）。
- 表单实测地图：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（2026-12-05）及其截图 `01..17-*.png`。
- 本次会话执行的核验（2026-12-05）：
  - `git rev-parse HEAD` = `823e8aafe9beedcb1eab47d86b3a55485ff8ca20`；`git remote get-url origin` = `https://github.com/Boulea7/gaze-repel-xr.git`；`git ls-remote origin` 确认远端 main/HEAD 同 SHA；工作区干净。
  - `gh repo view Boulea7/gaze-repel-xr` = PUBLIC / main / pushedAt 2026-12-04T07:05:58Z。
  - `/tmp/lamp-assets-venv/bin/python -I` + Pillow 13.0.0 实测全部图片尺寸/体积；9 张上传图逐张 Read 目检。
  - 文案字数 Python 实测：名称 16、slogan 44、简介 826、版本名 5、网页版本说明 486、审核备注 552、AI 模型候选 18、标签各 4。
  - `python3 -I tools/vibelab_check.py --apk app/build/outputs/apk/release/app-release-unsigned.apk` → `PASS 26 · WARN 0 · FAIL 0`，退出码 0。
  - 素材暂存目录 `/Users/ln/Developer/Personal/_assets/vibelab/gaze-repel-xr/`：9 个仓库文件字节副本 sha256 全部一致，另生成 `icon-1024.png` 备选。
- 本文件为申报准备稿，不含任何个人邮箱/手机号/凭据；所有提交动作与个人信息由申报本人完成。

---

## 8. 交叉评审复核（2026-12-05，PICO 审核员 + 比赛评委视角）

本节为独立交叉评审（Python 复测 + 9 张上传图逐张 Read 目检 + 仓库源码/测试核对）的结论与改动记录，不改变 §0–§7 的填表事实。

### 8.1 机械项复测（全部与上文标注一致）

- 字数（`/tmp/lamp-assets-venv/bin/python -I`，Python `len()`，与页面 JS 字符计数同口径）：作品名 16/50；一句话简介旧稿 44/80、**本包推荐新稿 57/80**；作品简介 826/1000 且首行严格等于 `【PICO Space Program 参赛作品】`；版本说明 486/1000；审核备注旧稿 552、**新稿 751/1000**；AI 模型自定义候选 `Claude（Haiku+Opus）` 18/20（yaml 原句 `Claude（Haiku 与 Opus 混合）` 实测 23，确超自定义 20 上限）；5 个内容标签各 4 字、共 5 个（页面文案上限 5、单标签 ≤10 字）。
- 素材（Pillow 13.0.0 实测）：`icon-1024.jpg` 1024×1024 / 55,496 B、`icon-1024.png` 1024×1024 / 195,782 B、`poster-2560x1440.jpg` 2560×1440 / 291,121 B；`detail-1..7.jpg` 均 2560×1440，字节数 246,576 / 201,741 / 287,614 / 261,845 / 304,101 / 367,200 / 301,556，与 §3 表逐一相符；全部远低于图标 4MB、海报/截图 5MB 上限。
- 完整性：暂存目录 10 个图片（9 个上传主用 + `square-poster-1024.jpg` 选备）与仓库 `store/` 同名文件 `sha256` 全部逐一相同；§2.1 旧 slogan 与 §2.2 简介和 `vibelab.yaml` 逐字一致（脚本比对 EXACT MATCH）。
- 关键事实抽查：`GR-JBGW-WXKQ` 用独立 Python 按 `core/ChallengeCode.kt` 的 40-bit 布局（8 个 5-bit 字母表索引 + 6-bit 校验和）重写解码，得 ordinal=1（标准/NORMAL）、seed=20261204、校验和 46 自洽，且 `encode(标准, 20261204)` 逐字符复现该码；detail-7 所印每日码 `GR-KXPW-XGX8` 同样解码有效（标准、seed=896346730、校验通过）。`app/src/main/AndroidManifest.xml` 无 INTERNET 权限；仓库 HEAD 仍为 `823e8aafe9beedcb1eab47d86b3a55485ff8ca20`、工作区干净；`README.md` 最新 JVM 用例口径为 172（yaml `version.notes` 里的 153 确为旧计数，§2.3 网页稿已不写易过期的测试数字）。

### 8.2 截图对两个评分关键点的目检结论

- **眼手交互可被截图传达**：detail-2 对局帧中目标「周一例会团子」外圈蓄力环约 68%、底部目标条同步 68%，HUD 含 1:02 / 分数 550 / 连击×5 / 精神 100 / 大招 70；detail-3 主菜单「三步上手」用眼睛图标 +「盯住团子，蓄力环约 0.6 秒填满」、捏合手型图标 +「捏合或扣扳机，把团子弹飞」、闪电图标 +「连击攒能量，能量满放大招清场」，底部绿条明示手柄射线/键盘兜底；poster 右侧为同一对局帧并配黑色胶囊「注视 → 蓄力 → 捏合退飞」。眼动蓄力这一最差异化链路在静态图中可读；捏合/裸手是瞬时动作，图中以图标 + 文案 + 蓄力结果表达，真正的「捏合弹飞」由 §2.4 新脚本引导审核员在真机约 90 秒内亲自完成。
- **多窗口可被截图传达**：detail-4（排行榜）/detail-5（成就墙）是独立窗口「排行榜与成就墙」的完整内容，含窗口标题、「关闭窗口」按钮、排行榜/成就墙 Tab、轻松/标准/硬核切换、Top 榜与 12 成就 3×4 网格、共享累计统计（13/99/1/0）；入口在 detail-2 HUD 右上角九宫格、detail-3 主菜单「排行榜与成就」、detail-1 结算卡 Hall 按钮。源码侧 `GameScreen.openHallFromGame` 经 `openGazeHall` 打开独立 OS 窗口并冻结主局，`GazeCopy.kt` 实有 `hallButton="排行榜与成就"`、`viewHallButton="查看排行榜"`、`viewAchievementsButton="查看成就墙"`。不足：7 张图没有「主窗口 + Hall 窗口在 SharedSpace 同框」的画面（现有均为 JVM 单窗合成），已在 R2 列为真机走查后最高优先级补帧。
- 合规目检：9 张上传图均为项目原创界面/美术，未出现任务点名的第三方 IP 文字或形象，无真实房间/真人/他人隐私，无半截或裁切文字，无大面积近黑底色（detail-1 卡后为中灰遮罩，黑色仅用于小胶囊标签与图标深色五官）。

### 8.3 评委评分维度覆盖（对照 Space Program 规则 PDF 的 100 分 rubric 与 6 条准入门槛）

| 评分维度（权重） | 本包对应证据 |
| --- | --- |
| 创新（25） | 原创「烦恼团子」把加班/未读消息/催更/闹钟/周一例会具象为可击退角色；注视蓄力 + 捏合退飞的眼手循环；GR 挑战码确定性同波约战、日期种子每日同波、12 成就闭环 |
| 界面视觉（15） | 白色液态玻璃主题 + 赤陶/紫品牌令牌，中英双语；7 张详情图版式成套（中文大标题 + 英文副标题 + 右侧要点卡），图标/海报/截图风格统一 |
| 交互体验（15；规则明示「多窗口是基本要求」） | 独立 GazeRepelHall 第二窗口、同进程状态实时同步；眼动+捏合 / 手柄射线+扳机 / 键盘三条等价输入路径；团子位置等功率空间声像；三态凝视教练；降透明度/大字号/减弱动态/音量/触觉开关 |
| 功能设计（25） | 完整主循环：60/75/90 秒三档、3-2-1 倒计时、精神值、确定性波次、连击里程碑、满能量清屏大招、暂停、结算卡六项数据与称号；三难度各 Top10、12 成就墙、累计统计；1080×1350 分享图经 MediaStore 存相册 |
| 完成度（10；开源二次开发有加分） | 172 个 JVM 测试 0 失败 + Robolectric/Roborazzi 真实 Compose 截图回归；`tools/vibelab_check.py` 实测 PASS 26 · WARN 0 · FAIL 0；代码 MIT 开源、`ASSET_CREDITS.md` 登记 9 个 CC0 音效与 OFL 字体 |
| 路演表现（10） | `docs/ROADSHOW.md` 已有 3 分钟分镜与评委问答；R8 给出录视频脚本；`square-poster-1024.jpg` 备规则 PDF 要求的 1:1 方形海报（Vibe Lab 表单无此入口，供材料检查/路演） |
| 准入门槛 1–6 | 云打包基于公开 GitHub 锁定 commit（Gradle/AGP/SDK/对齐自检全过、release 可构建）；核心流程真实可用（测试 + 真实渲染覆盖；头显 30 分钟稳定性与眼动链路待用户按 R1 真机走查）；无侵权/恶意代码/隐私风险（无 INTERNET 权限、原创美术 + 授权台账）；材料齐备（本提交包 + 仓库 + 操作说明 + 审核备注） |

### 8.4 素材处置决定：本轮不重新导出

全部素材的尺寸/体积/格式/哈希真实合规，画面与 §3 描述一致，无必须返工的素材缺陷，故未在 `/Users/ln/Developer/Personal/_assets/vibelab/gaze-repel-xr/` 重新导出任何文件。`icon-1024.jpg` 是仓库 `tools/make_icon.py` 的标准商店图标产物：赤陶色玻璃圆角卡（脚本几何为 584×544、位于 (220,240)–(804,784)；本次像素实测暖色卡 bbox 约 x224–800 / y244–780）居中于 1024 浅径向底，四周留白是该管线的展示式构图而非尺寸错误；Android 启动器实际使用 PXRC-Package-R1001 三层 3D 图标（`app/src/main/res/drawable/icon_3d_layer_0/1/2.png`，layer_0 为内切圆不透明底、spatial-lint 校验），与商店上传图是不同文件。若用户希望列表小缩略图冲击力更强，可作为品牌决策改做满版图标并重跑 `make_icon.py`、提交仓库新 commit（超出本评审直接修改范围，且会改变与仓库 `store/` 的字节副本关系）。

### 8.5 本轮对本 md 的实际改动

1. §2.1 一句话简介替换为 57 字强化稿（真实压力源前置的情绪钩子），原 44 字 yaml 稿逐字保留并写明 CLI 同步路径；§1 字段表第 14 行、R5 字数余量同步更正。
2. §2.4 审核备注由 552 字两段说明重写为 751 字的 3 分钟编号脚本：修正 Hall 入口文案（结算卡按是否有新成就显示「查看成就墙/查看排行榜」，另给主菜单「排行榜与成就」与对局九宫格入口），把「眼手核心循环（约 90 秒）」与「独立第二窗口（再约 1 分钟）」显式排序并对照 detail 图；补充两个挑战码的独立编解码校验结论；§1 第 22 行同步。
3. §3 海报行把不准确的「赛事/技术栈徽章」改为徽章实际原文「PICO SPATIAL COMPOSE · 原创眼手小游戏」，并注明海报无赛事 logo、Space Program 关联靠简介首行前缀 + 同仓库链接。
4. R2 增补真机补帧优先级：SharedSpace 主窗 + Hall 双窗同框、眼动满环/裸手捏合真机帧，直接对应评分维度。
5. 新增本节 §8：复测证据、逐图目检、rubric/准入门槛映射、素材处置决定与改动清单。

仍只能由用户本人完成或决定的项不变：Vibe Lab 联系邮箱、两份协议勾选与「提交审核」动作、提交当天刷新并推送 Commit SHA、是否完成真机眼动+捏合走查后加勾「视线追踪/手势追踪」（R1/§4-4）、Space Program 手机号报名与作品确认（截止 2026-12-19 09:00 北京时间）。
