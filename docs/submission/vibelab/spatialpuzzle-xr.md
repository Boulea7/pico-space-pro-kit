# 空间拼图 SpatialPuzzle — Vibe Lab 新建作品提交包（网页表单逐字段稿）

> 生成日期：2026-12-05。用途：在 <https://developer-cn.picoxr.com/vibelab/myapp/create> 「发布新作品」表单逐字段粘贴/上传，并与 PICO Space Program 2026 官网作品确认联动。
> 表单事实（字段、限制、选项、校验文案）来自当日匿名只读实测地图 `/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（2026-12-05，未点击任何提交/保存/上传）。
> 产品事实全部来自应用仓库 `/Users/ln/Developer/Personal/spatialpuzzle-xr`（GitHub <https://github.com/Boulea7/spatialpuzzle-xr>，公开，MIT）。
> 本仓 `docs/submission/` 下此前没有 spatialpuzzle 同名申报稿（上层 `../` 仅有其他作品的 2026-12-04 稿）；本文件是空间拼图的第一份 Vibe Lab 可执行提交包，口径与应用仓 `vibelab.yaml`、`README.md`、`store/README.md` 一致。
> 本包不含任何个人信息；**联系邮箱、协议勾选、最终提交动作必须由用户本人完成**。本准备任务未在应用仓库内修改任何文件（`git status` 干净），未点击表单任何按钮。

---

## 0. 提交锁定信息（先核对再填表）

| 项 | 值 | 核对证据（2026-12-05 本机实测） |
| --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/spatialpuzzle-xr` | `git -C /Users/ln/Developer/Personal/spatialpuzzle-xr remote get-url origin` = `https://github.com/Boulea7/spatialpuzzle-xr.git`；`gh repo view Boulea7/spatialpuzzle-xr` 返回 `visibility: PUBLIC`、`defaultBranchRef.name: main` |
| 仓库可见性 | **公开**（表单选「公开」，无需 Deploy Key） | `vibelab.yaml` `build.repo_visibility: public`；`gh` 可见性 PUBLIC；`git ls-remote` 可匿名读取 |
| Commit ID（当前值） | `456b2f8748cb9a46782041911817547577ba385a` | `git rev-parse HEAD`（40 位十六进制）；`gh api repos/Boulea7/spatialpuzzle-xr/commits/main --jq .sha` 同为该 SHA，提交时间 2026-12-04T11:51:58Z，信息 `docs(privacy): use GitHub publisher, Issues contact and public privacy URL`；`git fetch origin main` 后 `origin/main` 同为该 SHA；`gh` pushedAt 2026-12-04T11:52:20Z；工作区干净 |
| **提交当天必须更新** | 提交前在仓库根执行 `git rev-parse HEAD`（若期间有新提交先 `git push`），并用 `gh api repos/Boulea7/spatialpuzzle-xr/commits/main` 复核远端 SHA，替换上表与表单值 | CONSOLE_MAP §1.4：审核和云构建都锁定该 commit；更新版本需新 commit 且版本名称变化 |
| 并行工作树提示 | 同仓另有工作树 `/Users/ln/Developer/Personal/_wt/apps/spatialpuzzle-xr-eyehand`，分支 `claude/eyehand-20261205`，当前也停在 `456b2f8`（尚无新提交） | `git worktree list`；若该会话在提交日前推送眼动/手势相关新 commit，需决定锁哪个 commit（见 §4-R1） |
| 包名 applicationId | `io.github.boulea7.spatialpuzzle` | `app/build.gradle.kts` 第 8 行 `namespace`、第 12 行 `applicationId`；非模板默认值；**首次提交后不可改** |
| 版本名称（展示用） | `0.1.0` | `app/build.gradle.kts` 第 18 行 `versionName = "0.1.0"`；第 17 行 `versionCode = 1` 但**由平台覆写**，表单无需填 versionCode |
| 技术栈 | Android Spatial（单选预设项） | `vibelab.yaml` `build.tech_stack: android_spatial`；Kotlin 2.1.20 + AGP 8.13.2 + Gradle wrapper 8.13 + PICO Spatial SDK BOM 6.3.4（Spatial Compose）；`compileSdk/targetSdk = 35`、`minSdk = 32`、仅 `arm64-v8a` |
| 内容类型 | **游戏**（单选） | `vibelab.yaml` `app.category: game`；产品是拼图游戏（3×3/4×4/5×5 对局、计时步数、纪录） |
| 特性标签 | 默认只勾 **「手柄」**（满足至少 1 项）；真机验收后可追加「视线追踪」「手势追踪」 | `vibelab.yaml` `build.features: [controller_support]` 及注释；决策与口径见 §1.2 与 §4-R3 |
| 本地自检 | `/tmp/lamp-assets-venv/bin/python -I tools/vibelab_check.py <repo> --apk app/build/outputs/apk/release/app-release-unsigned.apk` → **PASS 24 · WARN 1 · FAIL 0** | 2026-12-05 运行；唯一 WARN 是根目录 `local.properties`（本机 SDK 路径，已被 `.gitignore` 忽略、未被 git 跟踪）；APK 27.46 MiB、zipalign `-P 16` 通过、原生库 16KB ELF 对齐、ABI `arm64-v8a`；APK（2026-12-05 02:26）不早于最新构建输入 |
| 素材暂存目录 | `/Users/ln/Developer/Personal/_assets/vibelab/spatialpuzzle-xr/`（10 个文件：图标 2 格式 + 海报 1 + 详情图 7） | 全部用 `/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0）实测尺寸/体积，并逐张 Read 目视确认；清单见 §3 |

---

## 1. 逐字段填写表（按表单锚点顺序）

字数均用 `/tmp/lamp-assets-venv/bin/python -I /tmp/vibelab-sp/count_fields.py` 按 Unicode code point 实测（本批文案全部为 BMP 字符，code point 数等于浏览器 `JS string.length` 的 UTF-16 单元数），全部留有余量；脚本同时把最终字符串写入 `/tmp/vibelab-sp/fields.json`。

### 1.1 目标发布地区

| 字段 | 填写 | 规格 | 来源 |
| --- | --- | --- | --- |
| 目标发布地区 | 中国大陆地区（页面固定，不可选） | — | CONSOLE_MAP §1.3 |

### 1.2 作品基本信息

| 字段 | 填写内容 | 字数/规格校验 | 来源文件 |
| --- | --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/spatialpuzzle-xr` | URL 合法；作品发布后仓库地址不能改 | `vibelab.yaml` `build.repo_url`；`git remote get-url origin` |
| 仓库可见性 | 公开 | 公开仓无需 Deploy Key；若改私有需用户本人到 GitHub 添加平台 Deploy Key（不勾写入权限） | `gh repo view`；`vibelab.yaml` |
| GitHub Commit ID | `456b2f8748cb9a46782041911817547577ba385a`（**提交日刷新**） | 40 位十六进制 ✓ | `git rev-parse HEAD`；`gh api .../commits/main` 复核 |
| 技术栈 | **Android Spatial**（单选预设项，不要选「其他」） | 页面预设精确匹配 | `vibelab.yaml` `build.tech_stack`；`app/build.gradle.kts` |
| 内容类型 | **游戏**（单选） | 页面预设项 | `vibelab.yaml` `app.category: game` |
| 特性标签 | 默认勾选 **「手柄」** 一项（至少 1 项，满足必填）。**不要**勾「不支持上述任何特性」（与其他项互斥） | 9 选多；本仓 `features: [controller_support]` | `vibelab.yaml` 第 63–64 行及注释；口径见 §4-R3 |
| 版本名称 | `0.1.0` | 5/50 字符 ✓；与 `build.gradle.kts` `versionName` 一致 | `app/build.gradle.kts:18` |
| 版本说明 | 见 §2.2 可粘贴稿（895 字符） | 895/1000 ✓ | 改写自 `vibelab.yaml` `version.notes` 与 README 已交付功能清单 |
| AI IDE | **Claude Code**（单选预设项，不要选「其他」） | 页面预设精确匹配 | `vibelab.yaml:55` `ai_tool: "Claude Code"`；本仓由 Claude Code 多代理工作流按工作包实现 |
| 主要 AI 模型 | 自定义输入 **`Claude Haiku/Opus`**（17/20 字符 ✓）；若该控件强制从数百项搜索列表选，则搜 `Claude` 选提交时列表中与实际主力相符的 Claude 条目（大扇出/测试/物料以 Haiku 为主力，关键架构、评审与收尾由 Opus 完成） | 可搜索下拉 + 自定义 ≤20 字符（页面实测） | `vibelab.yaml:58` `ai_model` 是工作流描述句（超长，不能原样粘贴）；团队同批作品统一短写口径 |
| 队友 | **留空**（选填）。若 Space Program 报名已有队友且用户希望展示，可由本人填最多 3 个真实姓名、每个 ≤20 字符、不重名（纯文本，不绑定账号） | 选填 | `vibelab.yaml` `teammates: []`（公开清单不写真实姓名） |

### 1.3 素材物料

| 字段 | 填写/上传 | 规格校验 | 来源 |
| --- | --- | --- | --- |
| 作品名称 | `空间拼图 SpatialPuzzle` | 18/50 字符 ✓；须与 Space Program 官网作品名完全一致 | `vibelab.yaml` `app.name`；启动标签「空间拼图」（README 首段） |
| 一句话简介 | 见 §2.1（63 字符） | 63/80 ✓ | 据 `vibelab.yaml` `app.slogan` 改写，补入眼动+捏合用法 |
| 作品简介 | 见 §2.3（954 字符，首行已是强制前缀） | 954/1000 ✓；首行 `【PICO Space Program 参赛作品】` ✓ | 改写自 `vibelab.yaml` `app.description`，按网页富文本限制收紧 |
| 内容标签 | 依次添加 5 个：**休闲益智**（从下拉中文字典点选，对应仓内 `casual_puzzle` 键）；自定义输入 **拼图**、**空间解谜**、**照片拼图**、**离线单机** | 5 个 × 2–4 字符，均 ≤10 ✓；页面上限 5 个 | 页面字典见 CONSOLE_MAP §1.3；标签策略见 §3 后说明与 §4-R8 |
| 作品图标 | 上传 `/Users/ln/Developer/Personal/_assets/vibelab/spatialpuzzle-xr/spatialpuzzle-icon-1024x1024.jpg`（首选，仓内 `store/icon-1024.jpg` 字节副本，48,305 B） | 1024×1024 JPEG，47.2 KiB ≤4 MB ✓；表单 `accept=".jpg,.jpeg,.png"` 实测接受 JPG | `tools/make_icon.py` 原创三层图标：蓝色拼图块 + 松绿对勾角标 + 完成金圆点，暖纸底，无文字 |
| 作品图标（PNG 备选） | 若执行者/用户坚持 PNG：同目录 `spatialpuzzle-icon-1024x1024.png`（1024×1024 PNG，175,209 B / 171.1 KiB ≤4 MB，同一图标无损转码） | 合规 ✓ | 本包生成；**两个图标只传一个，建议传 JPG** |
| 宣传海报（横版，必填） | 上传 `/Users/ln/Developer/Personal/_assets/vibelab/spatialpuzzle-xr/spatialpuzzle-poster-2560x1440.jpg` | 2560×1440 JPEG（16:9），365,784 B（357.2 KiB）≤5 MB ✓ | 仓内 `store/poster-2560x1440.jpg` 字节副本；主标题「把照片拼回房间」+ 中英价值文案 + 4 特性胶囊 + 真实对局台帧 + 仓库 URL；左上「PICO SPACE PROGRAM · 开源参赛」徽章为赛事标识，保留 |
| 详情页截图 | 按 §3 顺序上传 **7 张**（`spatialpuzzle-detail-1` … `spatialpuzzle-detail-7`，均 2560×1440 JPEG，279–376 KiB） | 1–7 张、每张 ≤5 MB ✓；正好 7 张用满上限 | detail-1..4 为仓内管线产物（真实 Compose 帧合成）；detail-5..7 为本包从 `store/screens/real-*.png` 新合成的合规卡片 |
| 详情页视频 | **不上传**（选填；仓库无 mp4/mov，`vibelab.yaml` `videos: []`） | — | 如提交前补真机实录（mp4 ≤500 MB、1080p/1440p，每个配 2560×1440 封面 JPG ≤5 MB），见 §4-R6 |

### 1.4 其他信息与提交须知

| 字段 | 填写 | 规格 | 来源 |
| --- | --- | --- | --- |
| 联系邮箱 | **留空，由用户本人填写**（≤50 字符有效邮箱；平台提示作品反馈与重要通知均经此邮箱，虽无红星但务必填） | 用户本人信息 | CONSOLE_MAP §1.3/§3；应用仓 `PRIVACY.md` 的联系方式只有 GitHub Issues（<https://github.com/Boulea7/spatialpuzzle-xr/issues>），仓内无邮箱 |
| 审核备注 | 见 §2.4 可粘贴稿（883 字符） | 883/1000 ✓ | 本包据 README/SPEC/vibelab.yaml 操作口径撰写，含体验路径、无电脑伴侣/网络、无测试账号 |
| 协议复选框 | 提交前由**用户本人**勾选同意《创作者平台用户协议》《创作者平台隐私政策》 | 必勾 | CONSOLE_MAP §1.5；注意页面两个协议链接文字与 href 互换是站点笔误（§4-R12），按文字勾选即可 |

---

## 2. 可直接粘贴的文案（已通过字数脚本）

### 2.1 一句话简介（63/80 字符，原样粘贴）

```text
PICO Space Pro 空间拼图：凝视+捏合抓起碎片，拖拽吸附、对位锁定；拼自己的照片或 14 张原创场景，离线零权限。
```

### 2.2 版本说明（895/1000 字符，粘贴到「版本说明」文本框）

```text
0.1.0 首个公开版本：完整可玩的 PICO 空间拼图面板玩法。
- 核心对局：3×3/4×4/5×5 三档；纯 Kotlin 状态机驱动确定性种子洗牌、0.42 格吸附、内容对位才锁定（绝不相邻自动合并）、撤销≤50、3 秒提示、活跃计时（暂停不计）、同种子/换种子重开
- W1 拼图桌：Canvas 拖拽（touch slop 后抓起）、Jigsaw 齿边裁剪、锁定弹簧金边脉冲、完成卡（新纪录徽章、保存整图到系统相册）、暂停层、正方形裁剪、参考图四档、状态胶囊
- W2 图库战绩窗：14 张原创 Pillow 场景加用户导入图；每图三难度最佳用时/步数、最近 20 局；Photo Picker/SAF/分享/GazeDrop 四通道导入与失败横幅
- 设置子窗：中英即时切换、浅色/深色/高对比三主题、三档字号、减动效、音效音量与触觉开关、齿边/方片偏好、法律文本、清除数据
- 三通道等价输入：凝视高亮+捏合、手柄射线扳机（含触觉配置）、键盘焦点环与快捷键（H/U/P/R/T/G、方向键+Enter、Esc/手柄 B 逐层返回）；热区≥60dp 带 contentDescription
- 音频触觉：8 条 Kenney CC0 OGG 加原创合成琶音，SoundPool 七类 cue 固定增益；抓取/吸附/锁定/完成触觉预设，hover 零噪音配置
- 数据可靠：原子 JSON 存档（fsync+bak+损坏隔离）与战绩存储，杀进程/损坏可恢复续局
- 门禁：268 个 JVM 测试 0 失败、assembleRelease 成功（APK 27.46 MiB、arm64-v8a、16KB 对齐）；spatial-lint strict 0、IP/隐私/许可门禁与 58 个 Python 工具测试全绿；vibelab_check PASS 24 / WARN 1（gitignored local.properties）/ FAIL 0
- 如实边界：MR Stage 真机运行时为后续包（纯内核 58 测试已交付），文案素材不声明 mixed_reality
```

### 2.3 作品简介（954/1000 字符；首行前缀为 Space Program 关联硬要求，勿删）

> 粘贴到富文本编辑器后，7 条 `- ` 要点若未自动转成列表，可用编辑器列表按钮逐条转换；文字内容不要增删。脚本计数 954（含换行与前缀），距上限 46 字符，请勿再自行加长。

```text
【PICO Space Program 参赛作品】
空间拼图 SpatialPuzzle 是面向 PICO Space Pro / PICO OS 6 的原生空间拼图游戏，Kotlin + PICO Spatial SDK 6.3.4 构建，MIT 开源、全程离线、无账号、无数据收集。
- 眼动+捏合直接玩：凝视碎片至高亮后捏合抓起，拖到格位附近松手，0.42 格半径内自动吸附；只有画面与目标格内容对位才松绿描边、逐片锁定。手柄射线扳机与键盘（Tab/Enter/方向键、H/U/P/R/T/G）全动作等价，热区≥60dp 带无障碍描述
- 真拼图机制：3×3/4×4/5×5 三档，Jigsaw 齿边几何裁剪，固定种子洗牌；吸附不等于正确，绝不相邻自动合并；锁定有弹簧金边动效、CC0 音效与触觉预设，hover 不触发马达噪音
- 拼自己的照片：系统照片选择器、SAF 文件、系统分享、GazeDrop 收件箱四入口，导入副本只存应用私有目录，可裁剪正方形区域再开拼；内置 14 张固定种子原创手绘场景（日落群山、灯塔、狐狸、锦鲤、热气球、橘猫、机器人等）
- 完整对局战绩：活跃计时（暂停不计）、步数、3 秒提示、撤销≤50、暂停/恢复、同种子/换种子重开、参考图四档透明度；按图按难度存最佳用时与最少步数、最近 20 局，原子存档带 bak 与损坏隔离，杀进程可续局
- 双窗与个性化：W1 拼图桌 1280×860dp 与 W2 图库战绩窗 760×880dp 同屏；360dp 设置子窗支持中英即时切换、浅色/深色/高对比三主题、三档字号、减动效、音量与触觉开关、法律文档与清除数据
- 质量与隐私：Manifest 零 uses-permission、无 INTERNET，飞行模式可完整游玩；268 个 JVM 测试 0 失败，20 万意图猴子与 45 分钟浸泡通过，spatial-lint strict 0、IP/隐私/许可门禁全绿；商店图由生产 Compose 代码 JVM 真实渲染
- 如实说明：MR 房间平面分类/Frame 构造/跟踪恢复/坐标桥纯 Kotlin 内核与 58 个几何测试已在仓内，Stage 真机运行时待 Space Pro 验收，本版本不宣称混合现实玩法
```

### 2.4 审核备注（883/1000 字符，写给审核员；粘贴到「审核备注」）

```text
审核员您好，空间拼图是纯本地、无账号、无数据收集的 PICO Space Pro 原生拼图游戏，体验不需要电脑伴侣、不需要网络（Manifest 无 INTERNET 权限、面板零运行时权限，飞行模式可完整游玩），也没有测试账号。
体验路径：1）启动后进入三步引导（选图与难度→操作方式→开始），可随时「跳过引导」，引导结束即到 W1 暖纸白拼图桌。2）主桌 W1：凝视任意碎片至高亮后捏合抓起（或手柄射线指向碎片扣扳机），拖到棋盘格位附近松手，0.42 格半径内自动吸附；只有碎片画面与目标格内容一致才出现松绿描边与对勾并锁定（金边脉冲、音效、触觉），放错只吸附不锁定，可继续拖或按 U 撤销。3）底部按钮或键盘：H 提示（橙色标记 3 秒）、U 撤销、P 暂停、R 同种子重开、T 循环参考图透明度、G 打开图库；Tab+Enter+方向键可完成全部抓取移动。4）点右上「图库」打开 W2 战绩窗（两窗同屏）：选 14 张原创场景（默认日落群山），或经系统照片选择器/SAF/系统分享/GazeDrop 导入自己的照片，选 3×3/4×4/5×5 后开始；导入照片先在裁剪框选正方形区域。5）全部碎片对位锁定后弹出完成卡：显示用时/步数/提示次数与新纪录徽章，可保存完成图到系统相册、再拼一张、换张图或查看战绩；齿轮设置内可切 English、三主题、三档字号、开关音效与触觉。
说明：海报与详情图由仓库同一套生产 Compose 代码经 Roborazzi/Robolectric 在 JVM 真实渲染后合成（新合成卡片角标已注明「真实界面 · JVM 渲染」），不是概念图；MR 混合现实房间模式仅交付纯 Kotlin 几何内核与 58 个测试，真机 Stage 待 Space Pro 验收，故特性标签只勾「手柄」（手柄射线+扳机+键盘可完成全部主流程；眼动捏合走 PICO 系统标准输入链，待真机验收后可追加视线/手势标签）。仓库 MIT 开源，云端构建锁定所填 Commit ID，包名 io.github.boulea7.spatialpuzzle。
```

---

## 3. 素材清单（已全部用 Pillow 实测尺寸/体积并逐张 Read 看图确认）

上传目录（本包生成，可直接在表单文件选择器中按名选取）：
`/Users/ln/Developer/Personal/_assets/vibelab/spatialpuzzle-xr/`

检查工具：`/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0），检查日期 2026-12-05；生成脚本 `/tmp/vibelab-sp/stage_assets.py`（可重复运行，幂等覆盖）。每张图均已用 Read 目视核查：无第三方游戏/影视 IP 名称或角色文字（14 张场景均为仓内 `tools/gen_puzzle_art.py` 固定种子原创 Pillow 插画；入选图片中出现的场景名仅为通用中文「日落群山 / 夜城灯火 / 海港灯塔 / 林间狐狸」，无 Night City/2077、三体、Hogwarts 等标记；`scripts/check-ip-gate.sh` 2026-12-05 运行退出 0）；无近黑大面积底色（深紫仅为拼图原画的夜空区域，卡片外底全部为暖纸浅色补边）；焦点内容无半截文字；无真实房间与他人隐私画面（全部为确定性夹具的 Compose/Robolectric 渲染与合成）。

| 上传顺序 | 表单字段 | 上传文件（绝对路径） | 尺寸 | 体积 | 规格上限 | 仓库源文件 / 说明 |
| --- | --- | --- | --- | --- | --- | --- |
| 图标 | 作品图标（单文件，首选） | `/Users/ln/Developer/Personal/_assets/vibelab/spatialpuzzle-xr/spatialpuzzle-icon-1024x1024.jpg` | 1024×1024 JPEG | 48,305 B（47.2 KiB） | 1024×1024，≤4 MB | `spatialpuzzle-xr/store/icon-1024.jpg` 字节副本；原创蓝拼图块+松绿对勾+金圆点，暖纸底，无文字 |
| 图标备选 | 作品图标（仅当要求 PNG 时） | `/Users/ln/Developer/Personal/_assets/vibelab/spatialpuzzle-xr/spatialpuzzle-icon-1024x1024.png` | 1024×1024 PNG | 175,209 B（171.1 KiB） | 1024×1024，≤4 MB | 同一图标无损转码；与 JPG 二选一，不要都传 |
| 海报 | 宣传海报（横版，必填） | `/Users/ln/Developer/Personal/_assets/vibelab/spatialpuzzle-xr/spatialpuzzle-poster-2560x1440.jpg` | 2560×1440 JPEG（16:9） | 365,784 B（357.2 KiB） | 2560×1440，≤5 MB | `store/poster-2560x1440.jpg` 字节副本；标题「把照片拼回房间」+ 卖点 + 4 胶囊 + 真实 4×4 对局台 + 仓库 URL |
| 详情 1 | 详情截图（multiple） | `/Users/ln/Developer/Personal/_assets/vibelab/spatialpuzzle-xr/spatialpuzzle-detail-1-desk-drag-snap-2560x1440.jpg` | 2560×1440 JPEG | 362,909 B（354.4 KiB） | 1–7 张，每张 ≤5 MB | `store/detail-1.jpg`；01 真实对局台：拖拽吸附/对位锁定/齿边提示/完成保存四要点（源 `real-desk-zh.png`） |
| 详情 2 | 详情截图 | `.../spatialpuzzle-detail-2-gallery-records-2560x1440.jpg` | 2560×1440 JPEG | 375,894 B（367.1 KiB） | 同上 | `store/detail-2.jpg`；02 图库与战绩：14 原创场景、每图三难度最佳、四导入入口、战绩与错误恢复（源 `real-gallery-zh.png`） |
| 详情 3 | 详情截图 | `.../spatialpuzzle-detail-3-settings-a11y-2560x1440.jpg` | 2560×1440 JPEG | 318,947 B（311.5 KiB） | 同上 | `store/detail-3.jpg`；03 设置与无障碍：语言/三主题/三字号/动效反馈/拼图偏好/法律台账/清数据（源 `real-settings-zh.png` 干净顶部组） |
| 详情 4 | 详情截图 | `.../spatialpuzzle-detail-4-desk-en-2560x1440.jpg` | 2560×1440 JPEG | 384,638 B（375.6 KiB） | 同上 | `store/detail-4.jpg`；04 英文对局台 + 英文卖点（Drag & snap / Lock only on match / Jigsaw edges & hints / Finish & save，源 `real-desk-en.png`） |
| 详情 5 | 详情截图（建议加传） | `.../spatialpuzzle-detail-5-complete-record-2560x1440.jpg` | 2560×1440 JPEG | 320,406 B（312.9 KiB） | 同上 | **本包新合成**：源 `store/screens/real-complete-zh.png`（2560×1720 完成卡：拼图完成！/日落群山/00:16·16 步/三项新纪录徽章/保存完成图·再拼一张·换张图·查看战绩），等比 contain 后用品牌暖纸渐变补边 + 圆角卡片柔影 + 同风格 05 标题与「真实界面 · JVM 渲染」角标；脚本 `/tmp/vibelab-sp/stage_assets.py` |
| 详情 6 | 详情截图（建议加传） | `.../spatialpuzzle-detail-6-grid-5x5-2560x1440.jpg` | 2560×1440 JPEG | 343,078 B（335.0 KiB） | 同上 | **本包新合成**：源 `store/screens/real-desk-n5-zh.png`（5×5 共 25 片、已拼 4/25、托盘 5 列与棋盘成组居中），同管线；展示三档难度深度 |
| 详情 7 | 详情截图（建议加传） | `.../spatialpuzzle-detail-7-photo-crop-2560x1440.jpg` | 2560×1440 JPEG | 285,247 B（278.6 KiB） | 同上 | **本包新合成**：源 `store/screens/real-crop-zh.png`（调整裁剪框、72% 滑块、取消/开始拼图），同管线；展示「自己的照片」差异化流程 |

`...` 均代表 `/Users/ln/Developer/Personal/_assets/vibelab/spatialpuzzle-xr/`。

内容标签策略：页面字典选中文项 `休闲益智`（与仓内 `vibelab_server_vibe_app_tag_casual_puzzle` 语义对应；不要选下拉里混入的 4 个未翻译 `vibelab_server_vibe_app_tag_*` key 项），其余 4 个为自定义标签。若自定义标签入口不可用，退路为只选字典项 `休闲益智`（或再加字典项 `策略解谜`），至少 1 个即可提交。

备选/未采用素材：

- `store/square-poster-1024.jpg`（1024×1024 JPEG，56,956 B）：Space Program 规则 PDF 提及的 1:1 方海报，但 Vibe Lab 现行表单只有横版海报入口，**本表单不上传**；留作赛事/金陀螺材料。
- `store/screens/real-onboarding-zh.png`（2560×1720，三步引导第 1 步「选图与难度」）：内容合规但整帧是灰色遮罩上的居中卡片，合成进 16:9 卡片观感不如 05–07；引导流程已在 §2.4 审核备注第 1 步写清，未占用第 8 张名额（表单上限 7 张，已用满）。
- `store/screens/real-settings-zh.png` 完整 720×3000 滚动列：比例过窄，仓内 `make_store_assets.py` 已裁剪干净顶部组用于 detail-3；`real-theme-glass-*.png`（1800×1240 主题令牌帧）、`real-*-skeleton-*.png`（WP1 脚手架快照，含「后续工作包」历史文案）、`real-capsule-zh.png`（840×280 胶囊）为测试证据/历史帧，不用于商店详情。
- 视频：仓库内无 mp4/mov；如提交前补录真机视频，需 mp4 ≤500 MB、1080p 或 1440p，并为每个视频配 2560×1440 封面 JPG ≤5 MB。

---

## 4. 风险项与提交前确认（按优先级）

1. **Commit ID 时效与并行工作树（阻断性）**：本稿 SHA `456b2f87…ba385a` 已于 2026-12-05 经 `git rev-parse HEAD`、`gh api commits/main`、`git fetch` 后 `origin/main`、`git ls-remote` 四个通道交叉确认与 GitHub `main` 一致且已推送、仓库公开。调查中首次 `git ls-remote` 曾返回一个本地不存在的 `2cb3e38e…`，重试与 fetch/gh api 均回到 `456b2f8`，判定为瞬时网络/缓存异常；提交日仍须以当时 `git rev-parse HEAD` 与 `gh api` 复核为准。另：同仓并行工作树 `_wt/apps/spatialpuzzle-xr-eyehand`（分支 `claude/eyehand-20261205`）当前与 main 同 SHA；若该会话在提交前产生并推送眼动/手势相关新提交，需由用户/编排方决定最终锁定哪个 commit——平台按所填 40 位 SHA 拉源码云构建，SHA 必须存在于 GitHub。
2. **联系邮箱待用户填写**：表单该字段无红星但提示「请务必填写有效邮箱，作品反馈与平台重要通知均通过该邮箱送达」；本包按任务要求留空。应用仓 `PRIVACY.md` 的联系渠道只有 GitHub Issues，没有邮箱；请用户填本人常用邮箱（≤50 字符）。
3. **特性标签口径（真实性）**：仓库 `vibelab.yaml` 与本批多数兄弟作品的保守口径是只正式声明「手柄」（`controller_support`）。本应用的凝视高亮 + 捏合走 PICO Spatial SDK 系统眼手输入链（标准 Compose hover/click 与焦点语义），应用自身不申请眼动/手部/空间数据权限（面板 Manifest 零 `uses-permission`）、不直接读取眼动或关节数据；全部 `store/real-*` 与详情图是 JVM/Robolectric 渲染帧，**尚无 Space Pro 真机验收记录**（`docs/SOAK_CHECKLIST.md` 有 30 分钟真机协议与模拟结果）。建议本次只勾「手柄」（已满足至少 1 项；手柄射线+扳机+键盘可完成全部主流程且有测试钉死）；若用户已在 Space Pro 上实测眼动+捏合主路径可用并希望获得筛选曝光，可再加勾「视线追踪」「手势追踪」，未验证则不勾。文案中眼动+捏合作为平台标准交互如实描述，审核员在真机上可自然使用。
4. **包名首次提交后不可改**：`io.github.boulea7.spatialpuzzle` 已是正式非模板包名，与 `app/build.gradle.kts` `namespace/applicationId`、R1001 三层图标资源、README/PRIVACY 一致；首次提交前请用户最终确认，之后改名即被视为另一个应用。
5. **协议与赛事报名需本人确认**：Vibe Lab 两个协议复选框必须用户本人勾选；Space Program 报名（组长真实姓名、团队人数、团队/开发者名称、手机号、微信、邮箱、意向赛道等）与《参赛条款》《隐私政策》同意也只能本人完成。本代理未点击任何提交/保存/报名按钮，未产生草稿。
6. **无真机视频 / 真机验收缺口**：当前 7 张详情图均为生产 Compose 代码的 JVM（Robolectric NATIVE + Roborazzi）真实渲染合成，05–07 卡片角标如实标注「真实界面 · JVM 渲染」，不是真机照片；仓库已有 268 个 JVM 测试、45 虚拟分钟浸泡与 20 万意图猴子结果，但真机 30 分钟浸泡、眼动/捏合/手柄人体工学、音频触觉硬件输出尚未回填。若时间允许（截止 2026-12-19 09:00 北京时间），建议按 `docs/SOAK_CHECKLIST.md` 在 PICO Space Pro 录 1–3 分钟实录并补传视频（含 2560×1440 封面）；不补也不影响必填项完整性。
7. **MR 能力边界一致性**：MR 房间模式只有纯 Kotlin 内核（平面分类/BoardFrame/跟踪恢复/坐标桥 + vendored 几何，58 个测试），Stage/SpatialView 运行时与 `SPATIAL_DATA` 权限接入是 deferred 包；本稿全部文案、7 张素材与标签均不宣称混合现实/空间追踪玩法，审核备注已主动说明，避免审核员寻找不存在的功能。
8. **内容标签数量页面与文档不一致**：2026-12-05 实测表单文案为最多 5 个、单个 ≤10 字符；官方发布指南写最多 10 个。本稿 5 个标签两边都合规。下拉中混入的 4 个 `vibelab_server_vibe_app_tag_*` 未翻译 key 不要选；若自定义标签入口不可用，退路为字典项 `休闲益智`（可再加 `策略解谜`）。
9. **AI 模型字段长度与列表**：自定义串 `Claude Haiku/Opus` 为 17 字符，满足页面自定义 ≤20；若实际控件要求从数百项搜索列表选择（接口需登录，匿名未取到列表），则搜 `Claude` 选与实际主力模型相符的条目。AI IDE 固定选预设 `Claude Code`。真实性由创作者负责（`vibelab.yaml` 注释与团队协作记录如实反映 Haiku 大扇出 + Opus 关键收尾）。
10. **云构建前置条件已满足但以平台为准**：仓库为单一 Application module、Gradle wrapper 8.13 / AGP 8.13.2 / compileSdk·targetSdk 35 / minSdk 32 / 依赖仅公开 Maven（PICO Spatial SDK 来自 `artifact.bytedance.com/repository/Volcengine`）/ 无 `local.properties` 入库、无 keystore 与签名密码、release 默认无签名配置（仅 `-Pvibelab.localDebugSigning=true` 本地调试开关条件启用）/ 构建中不调用 Node；`tools/vibelab_check.py` 2026-12-05 结果 PASS 24 · WARN 1（gitignored local.properties）· FAIL 0，APK 27.46 MiB < 100 MiB、arm64-v8a、16KB 对齐。Android Spatial 类型会先走云端打包校验，失败可在作品列表看拒绝日志后回仓修复、产生新 commit、更新 Commit ID 后重新提交。
11. **时间窗**：Space Program 报名与作品提交均于 **2026-12-19 09:00（北京时间）** 截止；Vibe Lab 提交后还有云端打包 + 人工审核周期，建议 12-15 前完成首次提交，预留拒绝后重新提交的时间。
12. **站点自身笔误与文档小不一致**：新建表单底部两个协议链接的 href 与文字互换（用户协议链到隐私政策文档、反之），属平台问题，按文字勾选即可；作品图标页面必填且支持 png/jpg（旧文档写选填仅 jpg），本包 JPG/PNG 双备；队友/AI IDE 自定义上限页面实测 20 字符（旧文档写 10），本稿队友留空、AI 模型 17 字符均合规。

---

## 5. 与 PICO Space Program 官网作品确认的联动（Vibe Lab 提交成功后）

官网 <https://spaceprogram-cn.picoxr.com/> 的「提交参赛作品」表单（`POST /api/submit`，2026-12-05 实测 `open:true`，截止 2026-12-19T01:00:00Z）只有 4 个业务字段，按以下填写：

| 官网字段 | 填写 | 说明 |
| --- | --- | --- |
| 手机号 | 用户报名时填的 11 位手机号（本人提供） | 实时 `/api/submit/check` 匹配报名记录；匹配不到会跳报名表，补报名后自动提交作品 |
| 关联报名团队 | 同一手机号有多个报名记录时才出现 | 用户本人选择 |
| 作品名称 | `空间拼图 SpatialPuzzle` | 必须与 Vibe Lab 作品名完全一致（本稿 §1.2） |
| 对应 GitHub 链接 | `https://github.com/Boulea7/spatialpuzzle-xr` | 必须与 Vibe Lab 仓库地址一致；截止前可反复覆盖更新 |
| 是否均已提交 Vibe Lab | 提交 Vibe Lab 并进入审核后选「是」 | 选「否」不阻止提交但会提示先传 Vibe Lab |

关联识别靠「同一 GitHub 仓库链接 + 作品名」以及 Vibe Lab 作品简介首行的 `【PICO Space Program 参赛作品】`（本包 §2.3 已包含，且应用仓 `vibelab.yaml` 的 description 首行同样带此前缀）。Space Program 报名表本身的组长姓名/团队人数/团队名/电话/微信/邮箱/创意简介（≤100 字）等只能由用户本人填写；三条赛道中本作品对应 **Spatial 空间应用创作（Android Kotlin Compose + Spatial SDK）**。规则 PDF 提到的 1:1 方海报可用仓内 `store/square-poster-1024.jpg`（已在 §3 备选列出）。

---

## 6. 建议的填表操作顺序（供执行代理/用户照做）

1. 用用户已登录 PICO SSO 的浏览器（2026-12-05 实测默认 Ego 实例 TaskSpace id=2 已登录）打开 `/vibelab/myapp/create`。
2. 填 GitHub 地址 `https://github.com/Boulea7/spatialpuzzle-xr` → 等「仓库可见性」出现 → 选「公开」；填 Commit ID（先按 §0 当前值 `456b2f87…ba385a`，**提交日先刷新**）。
3. 选技术栈 **Android Spatial**、内容类型 **游戏**、特性标签勾 **手柄**（真机验收后再决定是否加视线/手势）；填版本名称 `0.1.0` 与 §2.2 版本说明。
4. AI IDE 选 **Claude Code**；主要 AI 模型自定义填 `Claude Haiku/Opus`（或搜索选 Claude 系列预设）；队友留空。
5. 素材区：作品名 `空间拼图 SpatialPuzzle`、一句话粘 §2.1、简介粘 §2.3（确认首行前缀在）；内容标签加 5 个（休闲益智 + 拼图/空间解谜/照片拼图/离线单机）；依次上传 §3 的图标 JPG、海报、7 张详情图（文件选择器直接选 `/Users/ln/Developer/Personal/_assets/vibelab/spatialpuzzle-xr/` 内对应文件，按 detail-1→7 顺序多选）；视频留空。
6. 其他信息：联系邮箱交用户填本人邮箱；审核备注粘 §2.4。
7. 全部字段核对字数与图片预览后，**由用户本人**勾选协议并点「提交审核」（或先「保存草稿」复核；本准备任务不执行任何提交/保存）。提交后记录作品列表状态与回执；若云端打包失败，按拒绝日志回到仓库修复并产生新 commit、推送、更新 Commit ID 后「重新提交」。
8. Vibe Lab 提交后，再到 Space Program 官网完成 §5 的作品确认（手机号 + 作品名 + 同一 GitHub 链接）。

---

## 7. 证据与复现命令

- 表单地图：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（同目录有表单截图 `01`–`17` 与文档抓取留底）。
- 仓库清单（字段权威源）：`/Users/ln/Developer/Personal/spatialpuzzle-xr/vibelab.yaml`；产品事实：`README.md`（含中英摘要、输入方式表、WP1–WP10 交付清单、测试结果）、`docs/SPEC.md`（as-built 规格）、`docs/ROADSHOW.md`（路演脚本）、`docs/SOAK_CHECKLIST.md`（真机协议与模拟结果）、`PRIVACY.md`、`ASSET_CREDITS.md`、`THIRD_PARTY_NOTICES.md`、`store/README.md`、`app/build.gradle.kts`。
- 锁定信息：
  - `git -C /Users/ln/Developer/Personal/spatialpuzzle-xr rev-parse HEAD` → `456b2f8748cb9a46782041911817547577ba385a`
  - `git -C /Users/ln/Developer/Personal/spatialpuzzle-xr remote get-url origin` → `https://github.com/Boulea7/spatialpuzzle-xr.git`
  - `gh repo view Boulea7/spatialpuzzle-xr --json visibility,defaultBranchRef,pushedAt` → PUBLIC / main / 2026-12-04T11:52:20Z
  - `gh api repos/Boulea7/spatialpuzzle-xr/commits/main --jq '.sha'` → `456b2f8748cb9a46782041911817547577ba385a`
  - `git -C /Users/ln/Developer/Personal/spatialpuzzle-xr worktree list` → 主工作树 main@456b2f8；eyehand 工作树 `_wt/apps/spatialpuzzle-xr-eyehand` @456b2f8
- 文案字数：`/tmp/lamp-assets-venv/bin/python -I /tmp/vibelab-sp/count_fields.py`（输出全部 OK；终值：名称 18、简介句 63、版本名 5、AI 模型 17、标签 4/2/4/4/4、作品简介 954、版本说明 895、审核备注 883；并写 `/tmp/vibelab-sp/fields.json`）。
- 素材暂存：`/tmp/lamp-assets-venv/bin/python -I /tmp/vibelab-sp/stage_assets.py`（复制 6 个合规 canonical 文件 + 图标 PNG 备选 + 合成 detail-5/6/7 三张卡片，幂等）；尺寸体积复核用 Pillow `Image.open` + `os.path.getsize`（本稿 §3 表格数值即该复核输出）；10 个文件均已用 Read 逐张目视。
- 仓库自检（只读）：
  - `/tmp/lamp-assets-venv/bin/python -I /Users/ln/Developer/Personal/spatialpuzzle-xr/tools/vibelab_check.py /Users/ln/Developer/Personal/spatialpuzzle-xr --apk /Users/ln/Developer/Personal/spatialpuzzle-xr/app/build/outputs/apk/release/app-release-unsigned.apk` → **PASS 24 · WARN 1（gitignored local.properties）· FAIL 0**
  - `bash /Users/ln/Developer/Personal/spatialpuzzle-xr/scripts/check-ip-gate.sh` → `IP gate passed ...`，退出 0
  - 任务结束后 `git -C /Users/ln/Developer/Personal/spatialpuzzle-xr status --short` 为空（应用仓库未被本任务修改）。
- 本稿输出位置：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/vibelab/spatialpuzzle-xr.md`（与同目录 `cloudbreath-xr.md`、`focusspace-xr.md`、`slidespace-xr.md`、`spatialfiles-xr.md` 同一提交包体例）。
