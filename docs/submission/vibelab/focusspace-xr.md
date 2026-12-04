# FocusSpace 专注舱 — Vibe Lab 新建作品提交包（网页表单逐字段）

> 用途：PICO Vibe Lab 创作者控制台「发布新作品」表单
> （`https://developer-cn.picoxr.com/vibelab/myapp/create`）的逐字段填写包，
> 同时满足 PICO Space Program 2026 与 Vibe Lab 的关联要求（同一 GitHub 仓库 + 作品名 + 简介首行前缀）。
> 表单字段、选项与限制以 2026-12-05 只读实测地图为准：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`
> （本轮未点击任何提交/保存/上传按钮）。
> 本包核对日期：**2026-12-05**。所有事实来自应用仓库 `/Users/ln/Developer/Personal/focusspace-xr`
> （GitHub `https://github.com/Boulea7/focusspace-xr`，公开）与本仓既有申报稿
> `../focusspace-xr.md`（Space Program + 金陀螺全稿）。
> 本文件只写在 pico-space-pro-kit-claude 文档目录；**未改动 focusspace-xr 仓库任何文件**。
> 提交动作（登录、勾选协议、点「提交审核」、填联系邮箱）由用户本人完成。

---

## 0. 提交前仓库快照（2026-12-05 实测）

| 项 | 值 | 核对方式 |
| --- | --- | --- |
| 应用仓库本机路径 | `/Users/ln/Developer/Personal/focusspace-xr` | `ls` |
| GitHub 地址 | `https://github.com/Boulea7/focusspace-xr.git` | `git remote get-url origin` |
| 仓库可见性 | **公开**（表单选「公开」，无需 Deploy Key） | `vibelab.yaml` `build.repo_visibility: public`；远端可匿名 `git ls-remote` |
| 当前分支 | `main`，工作树干净 | `git status --short` 无输出 |
| 当前 Commit ID（40 位） | `20d40068d983aeffcf4222d92cb78dc37a31a03c` | `git rev-parse HEAD` |
| 该 SHA 是否已在 GitHub | **是**：`git ls-remote origin refs/heads/main` 返回同一 SHA；本地 `origin/main` 与 HEAD 为 0/0 | `git ls-remote` / `git rev-list --left-right --count` |
| HEAD 提交 | `20d4006` 2026-12-04 14:46 +0800「chore: remove machine-specific paths from the soak checklist and a test fixture」 | `git log` |
| applicationId（包名） | `io.github.boulea7.focusspace`（非模板默认值；**首次提交后不可改**） | `app/build.gradle.kts` `defaultConfig.applicationId` |
| versionName / versionCode | `0.1.0` / `1`（versionCode 由 Vibe Lab 平台覆写，无需关心） | `app/build.gradle.kts` |
| 技术栈 | Android Spatial（Kotlin + Spatial Compose，PICO Spatial BOM 6.3.4，AGP 8.13.2，compile/target SDK 35，minSdk 32，仅 arm64-v8a） | `vibelab.yaml`、`app/build.gradle.kts` |
| 仓库自检 | `python3 -I tools/vibelab_check.py .` → **PASS 27 · WARN 0 · FAIL 0**（含物料尺寸、前缀、AI 字段、APK 体积 26.05 MiB、zipalign -P 16、ELF 16KB 对齐、仅 arm64-v8a、APK 与 HEAD 同步） | 2026-12-05 实跑，退出码 0 |
| 现成 release 产物 | `app/build/outputs/apk/release/app-release-unsigned.apk`（27,313,551 B ≈ 26.05 MiB，2026-12-05 02:25 构建；Vibe Lab 云端按锁定 Commit 自行 `./gradlew assembleRelease` 并统一签名，此 APK 仅本地验证用） | `ls` + checker |

> **Commit ID 口径**：下表填的是 2026-12-05 实测 SHA，且已确认 push 到 GitHub。
> 若正式提交当天仓库又有新提交（或为真机验收补了素材/修复），必须重新运行
> `git -C /Users/ln/Developer/Personal/focusspace-xr rev-parse HEAD` 取最新 40 位 SHA、
> 确认已 `git push`，再替换表单与本文件中的 Commit ID；Vibe Lab 锁定的是填写的那个 Commit。

---

## 1. 表单字段逐字段填写表

字数均用 `/tmp/lamp-assets-venv/bin/python -I` 按 Unicode 码点 `len()` 实测（2026-12-05 初测；交叉评审改写后同日复测，最终值见 §6）。
「粘贴文本」块内为可直接复制的最终文案；富文本字段建议整段粘贴后用编辑器工具栏把 `- ` 行转为列表（若粘贴未自动转换）。

### 1.1 目标发布地区

| 字段 | 填写内容 | 规格 | 来源 |
| --- | --- | --- | --- |
| 目标发布地区 | **中国大陆地区**（页面固定、不可选） | — | CONSOLE_MAP §1.3 |

### 1.2 作品基本信息

| 表单字段 | 填写内容 | 字数/规格实测 | 来源文件 / 依据 |
| --- | --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/focusspace-xr` | URL 合法；发布后仓库地址不能改 | `vibelab.yaml` `build.repo_url`；`git remote get-url origin` |
| 仓库可见性 | **公开** | 选「公开」后不出现 Deploy Key 流程 | `vibelab.yaml` `build.repo_visibility: public`；`git ls-remote` 匿名可读 |
| GitHub Commit ID | `20d40068d983aeffcf4222d92cb78dc37a31a03c` | 40 位十六进制，实测 40/40；**提交当天如有新提交需更新**（见 §0） | `git rev-parse HEAD`（2026-12-05） |
| 技术栈 | 下拉选 **Android Spatial** | 单选 | `vibelab.yaml` `build.tech_stack: android_spatial`；工程为 Gradle + Spatial SDK |
| 内容类型 | 下拉选 **应用** | 单选（非游戏） | `vibelab.yaml` `category: application`；产品是专注工具 |
| 特性标签 | 勾选 **视线追踪**、**手势追踪**、**手柄** 三项（至少 1 项） | 多选；页面选项原文：体感追踪 / 手势追踪 / 视线追踪 / 表情模拟 / Avatar / 混合现实 / 混合现实捕捉 / 手柄 / 不支持上述任何特性 | 交互事实见 `README.md`「三通道操作」、`app/src/main/kotlin/io/github/boulea7/focusspace/ui/WoodfishPad.kt` 第 93 行注释「Gaze hover + pinch (the PICO spatial chain drives…)」、`i18n/FocusStrings.kt` 首启文案「Look at the button until it highlights, then pinch」；手柄等价见 `spatial/SpatialHapticFeedback.kt` `commitPinch()`。**保守口径与真机验证条件见 §4 风险 R2** |
| 版本名称 | `0.1.0` | 5/50 字符 | `app/build.gradle.kts` `versionName = "0.1.0"`；`vibelab.yaml` `version.name` |
| 版本说明 | 见下方「版本说明（粘贴文本）」 | **543/1000 字符**（不含换行 536） | 基于 `vibelab.yaml` `version.notes` 改写为面向审核/用户的最终版 |
| AI IDE | 下拉选预设 **Claude Code**（不要选「其他」） | 预设项，无需自定义 | `vibelab.yaml` `build.ai_tool: "Claude Code"`；本仓 `skills/vibelab-publish/SKILL.md` 工作流即 Claude Code 执行 |
| 主要 AI 模型 | 用搜索框/自定义输入：`Claude Haiku/Opus` | 自定义 **17/20 字符** | `vibelab.yaml` `build.ai_model: "Claude（haiku 与 opus 混合）"` 及注释（大扇出以 haiku 为主力、关键步骤与终审由 opus 完成）；网页自定义上限 20 字符，故用缩短写法。若下拉搜索 `Claude` 出现更贴切的预设（如 Claude Haiku / Opus 系列），可选最接近的一项；**真实性由用户本人确认** |
| 队友 | **留空**（选填；如用户要署名，最多 3 人、每个名字 ≤20 字符、不可重名，纯文本） | — | `vibelab.yaml` `teammates: []`；既有申报稿按单人项目口径 |

**版本说明（粘贴文本，543 字符）：**

```text
v0.1.0 首个公开版本：
1. 番茄钟：25/5、50/10 预设与 1–120 分钟自定义专注，1–30 分钟短休、5–60 分钟长休，每 4 个专注块一次长休（轮次 2/4/6 可配）；暂停、切后台、回前台不丢计时状态。
2. 原创暖木电子木鱼：注视木鱼捏合即敲，三种程序合成音色（清亮/低沉/引磬）、180ms 回弹、暖金光环粒子、短触觉、今日计数与 2 秒连击；音效可独立开关并持久化，静音不影响计数与触觉。
3. 五轨声景混音：雨、林鸟、风（CC0 音频）与白噪、棕噪（固定种子程序合成），五轨独立开关与音量、800ms 淡入淡出，可任意叠加。
4. 休息呼吸引导：方块 4-4-4-4、4-7-8、共振 5.5 次/分三种模式，相位切换带轻铃。
5. 第二窗口专注统计：今日分钟/番茄数/连续天数/木鱼数四大数字、近 7 天柱状图、可翻月历打卡、最近 20 条记录与 12 枚成就徽章；设置内可一键载入确定性演示数据体验。
6. 中英双语即时切换；60dp 注视/捏合热区、1.15× 大字号、高对比实底、减少动效，手柄 B 或 Esc 逐层返回。
7. 完全离线、零权限、无账号、无数据收集；基于 PICO Spatial SDK 6.3.4，仅 arm64-v8a。
```

### 1.3 素材物料

| 表单字段 | 填写 / 上传内容 | 字数/规格实测 | 来源 / 暂存路径 |
| --- | --- | --- | --- |
| 作品名称 | `FocusSpace 专注舱` | **14/50 字符** | `vibelab.yaml` `app.name`；与 Space Program 提交名、既有申报稿完全一致 |
| 一句话简介 | `PICO Space Pro 空间专注舱：注视木鱼捏合即敲，番茄钟、五轨声景与呼吸引导，完全离线零权限。` | **52/80 字符**（交叉评审定稿，Python 复测） | 评审改写：把最有空间辨识度的「注视+捏合」差异点前置；原句「五轨白噪音」口径不准（雨/林鸟/风是自然声景，仅白噪/棕噪是噪声），改为「五轨声景」；补「呼吸引导」与「零权限」。在 `vibelab.yaml` `app.slogan` 基础上改写；仓库 `vibelab.yaml` 仍为旧句，**网页以本表这句为准**，仓库同步见 §6 修订记录 |
| 作品简介 | 见下方「作品简介（粘贴文本）」；**第一行必须原样是 `【PICO Space Program 参赛作品】`** | **857/1000 字符**（不含换行 844）；首行前缀已脚本校验，交叉评审同日复测 | 基于 `vibelab.yaml` `app.description` 扩写眼动+捏合用法；前缀是 Space Program 关联标识（CONSOLE_MAP §2.3/§4）；评审仅把首段「五轨可混音白噪音」改为准确的「五轨可混音声景」 |
| 内容标签 | 共 **5 个**（页面上限 5、单个 ≤10 字符）：`办公效率`、`实用工具`（从下拉中文字典选，勿选混入的 `vibelab_server_vibe_app_tag_*` 未翻译 key）；自定义输入 `番茄钟`、`白噪音`、`电子木鱼` | 4/4/3/3/4 字符，全部 ≤10 | 字典项对应 `vibelab.yaml` 已声明的 productivity 预设键；自定义标签覆盖核心品类 |
| 作品图标 | 上传暂存文件 `01-icon-1024x1024.jpg`（源 `store/icon-1024.jpg`） | 1024×1024 JPEG，55,356 B（0.053 MiB），≤4 MB | `vibelab.yaml` `app.icon`；`tools/make_icon.py` 原创暖木木鱼+品牌蓝玻璃卡 |
| 宣传海报（横版，必填） | 上传暂存文件 `02-poster-2560x1440-brand.jpg`（源 `store/poster-2560x1440.jpg`，品牌主海报：大标题「专注舱 FocusSpace」+ W1 双栏同框 + 特性标签 + 仓库地址） | 2560×1440 JPEG，338,339 B（0.323 MiB），≤5 MB | `vibelab.yaml` `app.landscape`；`tools/make_poster.py` 由 `real-desk-overview-zh.png` 合成 |
| 详情页截图（必填 1–7 张） | 按顺序上传暂存 `03`→`09` 共 **7 张**（槽位叙事顺序见 §2 清单；其中 `03`、`07` 为 2026-12-05 交叉评审重新导出的增强图，其余 5 张与仓库 `store/detail-*.jpg` 逐字节一致） | 均 2560×1440 JPEG，197,547–353,616 B（0.188–0.337 MiB），单张 ≤5 MB（Pillow 复测） | 原图由 `tools/make_poster.py --detail-set` 从真实 Compose 渲染帧合成、`tools/test_detail_manifest.py` 锁定；`03`/`07` 仅在仓库外暂存目录重导出，**未改 focusspace-xr 仓库任何文件** |
| 详情页视频 | **不上传**（选填；仓库无 MP4）。若后续录制：mp4 ≤500 MB、1080p/1440p，每个配 2560×1440 封面 ≤5 MB | — | `vibelab.yaml` `videos: []`；录制协议见 `docs/ROADSHOW.md` §1–2、`docs/SPEC.md` §11.4 |

**作品简介（粘贴文本，857 字符；首行前缀不可删改）：**

```text
【PICO Space Program 参赛作品】
FocusSpace 专注舱是面向 PICO Space Pro（PICO OS 6 / PICO Spatial SDK 6.3.4）原生打造的空间专注工具，把番茄钟、五轨可混音声景与原创暖木电子木鱼收进同一扇白色液态玻璃窗口；完全离线、无账号、无数据收集、不申请网络权限。

在头显里怎么用：戴上 PICO Space Pro 后，用眼睛注视控件，控件高亮即表示已聚焦，此时捏合手指（或按手柄扳机）即可点击。注视右侧木鱼本体捏合就敲一下木鱼；注视底部「开始专注」捏合即启动番茄钟。所有操作都有手柄射线+扳机与物理键盘等价路径，三条输入通道完全等价。

主要功能：
- 番茄钟：25/5、50/10 预设与 1–120 分钟自定义，短休 1–30 分钟、长休 5–60 分钟，每 4 个专注块一次长休（轮次 2/4/6 可配）；时间戳计时，暂停、后台、回前台不丢状态。
- 原创电子木鱼：注视捏合或按 K 敲击，三种合成音色（清亮/低沉/引磬）、180ms 回弹、暖金光环粒子、短触觉、今日计数与 2 秒连击；音效可独立开关并持久化，静音不影响计数；木鱼可 0.8–1.4 倍缩放。
- 五轨声景混音：雨、林鸟、风（CC0）与白噪、棕噪（固定种子合成），独立开关与音量、800ms 淡入淡出，可任意叠加。
- 休息呼吸引导：方块 4-4-4-4、4-7-8、共振 5.5 次/分，相位切换轻铃。
- 第二窗口专注统计：四大数字、近 7 天柱状图、月历打卡、最近 20 条记录与 12 枚成就徽章墙；可一键载入演示数据，也可全部清空。
- 中英双语一键切换；60dp 热区、1.15× 大字号、高对比、减少动效与逐层返回，适合长时间佩戴。

产品代码以 MIT 发布；音频为 CC0 或固定种子合成，图标、海报与界面美术均为原创脚本生成，来源与许可见仓库 ASSET_CREDITS.md、THIRD_PARTY_NOTICES.md 与 PRIVACY.md。
```

### 1.4 其他信息

| 表单字段 | 填写内容 | 规格 | 来源 / 说明 |
| --- | --- | --- | --- |
| 联系邮箱 | **〈待用户本人填写：接收审核反馈与平台通知的有效邮箱，≤50 字符〉** | 邮箱格式；页面无红星但提示「请务必填写有效邮箱」 | 属用户本人信息，本包不代填（CONSOLE_MAP §3） |
| 审核备注 | 见下方「审核备注（粘贴文本）」 | **890/1000 字符**（不含换行 879） | 交叉评审改写：新增显式「3 分钟最短路径」与「跳过引导」按钮真实位置（引导卡底部），保留离线/零权限/无账号/三通道等价与测试事实 |
| 提交须知复选框 | 由用户本人勾选同意《创作者平台用户协议》《创作者平台隐私政策》 | 必勾 | 注意页面两个协议链接文字与 URL 互换是站点笔误（CONSOLE_MAP §1.3），不影响勾选；表单**没有**隐私政策 URL 输入项 |

**审核备注（粘贴文本，890 字符）：**

```text
审核员您好，FocusSpace 专注舱是纯头显端运行的 PICO Space Pro 空间专注应用（Android Spatial / Spatial Compose，单 Application module，由平台云端构建签名）。

体验路径：安装后在应用列表打开「专注舱」，首启有 5 步引导，在引导卡底部点「跳过引导」即可直接进入主界面。W1 主窗口左侧是番茄钟计时环与配置（25/5、50/10 或自定义 1–120 分钟），右侧是原创电子木鱼与五轨声景，底部常驻开始/暂停/结束。

若只有 3 分钟，走这条最短路径即可体验全部核心：① 点「跳过引导」；② 眼睛注视木鱼，待高亮后捏合 2–3 次（或手柄射线扣扳机、按 K），听合成音、看 180ms 回弹、暖金光效与连击计数；③ 点顶栏「统计」打开独立 W2 窗口，再到设置 → 数据区点「载入演示数据」（确定性近 28 天记录），查看四大数字、近 7 日柱状图、月历与 12 枚徽章，体验后可「清空全部统计」；④ 回 W1 注视底部「开始专注」捏合（或 Space/Enter）启动计时。

完整路径补充：
1. 木鱼卡可切三种音色（清亮/低沉/引磬）、A-/A+ 或滑块 0.8–1.4 倍缩放、独立开关音效；短触觉与今日计数同步。
2. 专注自然到点出现完成面板并自动进入休息，呼吸环按 4-4-4-4（或 4-7-8、共振 5.5 次/分）显示相位并播放轻铃，可捏合「跳过休息」。
3. 声景面板可叠加雨/林鸟/风/白噪/棕噪五轨并拖动音量、800ms 淡入淡出；顶栏可切换 English；设置内有大字号、高对比、减少动效；手柄 B 或 Esc 逐层返回。

环境说明：应用完全离线，AndroidManifest 不申请任何权限（无 INTERNET），不需要电脑伴侣、网络、注册账号或测试账号，数据仅存本机私有目录。若眼动捏合受佩戴、瞳距或环境光影响，手柄射线+扳机与物理键盘可完成全部流程。仓库 README.md 与 PRIVACY.md 含构建、隐私与测试说明（31 个测试类、173 个用例）。
```

---

## 2. 素材清单（路径 / 尺寸 / 体积 / 看图核验）

所有规格用 `/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0）实测；仓库自检 `tools/vibelab_check.py` 对仓库内同一批源文件全部 PASS（27 · 0 · 0，2026-12-05 复跑退出码 0）。
合规副本已按表单上传顺序暂存到（仓库外）：
**`/Users/ln/Developer/Personal/_assets/vibelab/focusspace-xr/`**（9 个文件，文件名即上传顺序与字段角色；全部为 1024² 或 2560×1440 JPEG、单张 ≤5 MB，尺寸体积经 Python+Pillow 复测）。其中 `01`、`02`、`04`、`05`、`06`、`08`、`09` 共 7 个与仓库 `store/` 源件**逐字节一致**；`03` 与 `07` 是 2026-12-05 交叉评审为补足「眼手交互可见」「双窗口同屏」两条评审证据而在仓库外**重新导出的增强合成图**——只使用 `store/screens/real-*.png` 真实 Compose 渲染帧与全套一致的品牌版式/标注，未改 focusspace-xr 仓库任何文件；被替换的原月历槽位图 `07-detail-5-calendar.jpg` 仍原样保留在仓库 `store/detail-5.jpg`，暂存旧件备份在 `/tmp/review_focusspace/backup/`。

| 表单位 | 仓库源路径（`/Users/ln/Developer/Personal/focusspace-xr/` 下） | 暂存路径（`/Users/ln/Developer/Personal/_assets/vibelab/focusspace-xr/` 下） | 尺寸 | 体积 | 限额 | Read 看图核验结论（2026-12-05 逐张看过） |
| --- | --- | --- | --- | --- | --- | --- |
| 作品图标 | `store/icon-1024.jpg` | `01-icon-1024x1024.jpg` | 1024×1024 JPEG RGB | 55,356 B（0.053 MiB） | 1024²，≤4 MB | 原创暖木木鱼 + 品牌蓝玻璃卡，浅蓝白径向底；无文字、无第三方 IP、无近黑大面积底、无真人/房间 |
| 宣传海报 | `store/poster-2560x1440.jpg` | `02-poster-2560x1440-brand.jpg` | 2560×1440 JPEG | 338,339 B（0.323 MiB） | 16:9，≤5 MB | 品牌主海报：「专注舱 / FocusSpace」标题、功能段、4 个特性胶囊、W1 双栏完整窗口、底部 github 与离线说明均完整无截断；浅蓝紫渐变底；无 IP/隐私画面 |
| 详情 1 | 源帧 `store/screens/real-desk-fish-strike-zh.png`（原合成件 `store/detail-1.jpg`） | `03-detail-1-woodfish-gaze-pinch.jpg`（交叉评审重导出） | 2560×1440 JPEG | 337,428 B（0.322 MiB） | 每张 ≤5 MB | 新标题「眼手交互 · 注视木鱼高亮，捏合即敲」；在真实木鱼帧上按木鱼主体定位叠加蓝色虚线注视环与「注视聚焦 · 交互示意」标注（明确为示意，非伪造截图状态），右侧 ① 眼睛注视木鱼（高亮即聚焦）② 捏合手指即敲（手柄扳机/键盘 K 等价）两张步骤卡 + 反馈面板（三音色/180ms 回弹/暖金光环粒子/短触觉/2 秒连击）+ 全等价路径行；木鱼卡、今日 36 击、连击 x5、音效开关、三音色、A-/100%/A+ 缩放行仍完整可读 |
| 详情 2 | `store/detail-2.jpg`（首屏双栏） | `04-detail-2-dual-console.jpg` | 2560×1440 JPEG | 237,700 B（0.227 MiB） | 同上 | 「首屏双栏 · 计时环与木鱼同框」；20:48 计时环、配置锁定条、今日完成条、木鱼卡、暂停/结束底栏完整；右栏音色行标签完整（缩放行按生产滚动设计不在此帧，非截断） |
| 详情 3 | `store/detail-3.jpg`（成就徽章墙） | `05-detail-3-achievements.jpg` | 2560×1440 JPEG | 235,126 B（0.224 MiB） | 同上 | 12 枚 Canvas 自绘徽章与「已解锁 8/12」、最近记录两行完整；窗口底边在第二张记录卡之后，无半截文字 |
| 详情 4 | `store/detail-4.jpg`（W2 KPI/7 日图） | `06-detail-4-stats-kpi-chart.jpg` | 2560×1440 JPEG | 223,771 B（0.213 MiB） | 同上 | 四大数字 128/6/28/36、近 7 日柱图与星期标签清晰；月历 1–20 完整；窗口内月历下一行为应用自身滚动渐隐（21–27 浅色整字、非图片裁切半截字），低风险，见 R4 |
| 详情 5 | 新合成：`store/screens/real-desk-overview-zh.png`（W1）+ `real-stats-top-zh.png`（W2）；原月历图 `store/detail-5.jpg` 保留在仓库 | `07-detail-5-multi-window.jpg`（交叉评审新增双窗口图，替换原月历槽位） | 2560×1440 JPEG | 353,616 B（0.337 MiB） | 同上 | 一张图同框呈现两个真实空间窗口：左 W1 完整专注舱（20:48 计时环、番茄配置、今日 128 分钟、木鱼、暂停/结束），右 W2 统计（128/6/28/36 四大数字、近 7 日柱图、月历），中间蓝色「+」连接徽标，底部「W1 主窗口 · 番茄钟/木鱼/五轨声景」「W2 统计窗口 · KPI/7 日图/月历/徽章」胶囊；直接证明多窗口空间能力。完整六行月历图仍在仓库 `store/detail-5.jpg`，可按 R4 换回 |
| 详情 6 | `store/detail-6.jpg`（呼吸引导） | `08-detail-6-breath.jpg` | 2560×1440 JPEG | 223,433 B（0.213 MiB） | 同上 | 方块 4-4-4-4 相位环（吸气·2 / 04:58 / 短休）、三模式分段、呼吸开关、木鱼卡与「暂停/跳过休息」底栏完整 |
| 详情 7 | `store/detail-7.jpg`（五轨声景） | `09-detail-7-soundscape.jpg` | 2560×1440 JPEG | 197,547 B（0.188 MiB） | 同上 | 雨 40%/林鸟 50% 开启、风/白噪/棕噪关闭，五行图标、开关、滑块、百分比与说明句全部完整 |

补充素材（本次表单不需要，留作 Space Program 规则 PDF 的 1:1 海报与后续替换）：

- `store/square-poster-1024.jpg`：1024×1024 JPEG，62,868 B（0.060 MiB），合规。
- `store/source/icon-source-1024.png`：1024×1024 RGBA 原创木鱼透明源，53,440 B。
- `store/screens/real-*.png` 共 20 张：是应用 Compose UI 经 Roborazzi + Robolectric NATIVE Skia 的 **JVM 真实渲染帧，不是 Space Pro 头显真机截图**；尺寸不一（2240×1440、1440×1640、2192×1320、1280×1560 等），不直接满足 2560×1440 上传规格，已由 `make_poster.py` 合成为上表 7 张详情图。
- 全仓无 MP4/MOV/WebM，无演示视频。

**上传操作映射**：图标 input 选 `01-icon-1024x1024.jpg`；海报 input 选 `02-poster-2560x1440-brand.jpg`；详情截图 multiple input 按文件名前缀顺序多选 `03`～`09` 共 7 张：`03-detail-1-woodfish-gaze-pinch.jpg`、`04-detail-2-dual-console.jpg`、`05-detail-3-achievements.jpg`、`06-detail-4-stats-kpi-chart.jpg`、`07-detail-5-multi-window.jpg`、`08-detail-6-breath.jpg`、`09-detail-7-soundscape.jpg`（若控件按选择顺序排列，逐张按此顺序选；暂存目录只有这 9 个待传文件，备份在 `/tmp` 不在上传目录）。

---

## 3. 与 PICO Space Program 2026 的关联（同一提交包的一部分）

- Vibe Lab 作品简介首行 `【PICO Space Program 参赛作品】` 已在本包文案与仓库 `vibelab.yaml` 中保留；Space Program 作品提交表（`https://spaceprogram-cn.picoxr.com/`，`POST /api/submit`）靠**同一 GitHub 仓库链接 + 同一作品名**关联，并要求填写报名时的 11 位手机号（匹配报名记录）。
- 时间窗：Space Program 报名与作品提交均 **2026-12-19 09:00（北京时间）截止**；当前 `GET /api/submit` 返回 `open:true`（2026-12-05 实测）。建议尽早提交 Vibe Lab，给云端打包校验失败→看日志→改→重新提交留出周期（Android Spatial 走自动打包校验 + 人工审核）。
- Space Program 报名弹窗所需组长真实姓名、手机号、微信、联系邮箱、团队名/人数等均为用户本人信息，不在本包范围；既有全稿 `../focusspace-xr.md` 第一部分已备好 200 字创意简介与 300–500 字介绍。

---

## 4. 待用户本人补的项与风险项

### 4.1 必须由用户填写 / 确认

1. **联系邮箱**（表单「其他信息」）：填入本人有效邮箱，用于审核反馈与平台通知（≤50 字符）。
2. **提交当天 Commit ID 复核**：若 `focusspace-xr` 在 2026-12-05 之后有新提交（真机验收修复、素材替换等），重新取 `git rev-parse HEAD` 并确认已 push，替换表单中的 `20d40068…a03c` 与本文件 §0/§1.2。
3. **AI 字段真实性确认**：AI IDE = Claude Code、主要 AI 模型 = `Claude Haiku/Opus`（或下拉中最接近的 Claude 预设）需用户按实际生产工具链确认；若本作品另有 Codex CLI / 其他模型实质性参与，按页面单选口径改选最主要的一项（AI IDE 预设里有 Codex CLI）。
4. **特性标签勾选决策（R2）**：见下。
5. **队友**：如需署名，填 1–3 个名字（≤20 字符/个）；否则留空。
6. **两处协议勾选与最终「提交审核」点击**：Vibe Lab《创作者平台用户协议》《隐私政策》必勾；Space Program 报名/提交的条款勾选与手机号由用户本人完成。登录、验证码、实名/开发者认证（若提交时强制）均由用户操作。
7. **Space Program 侧**：用报名手机号在 `spaceprogram-cn.picoxr.com` 提交作品确认（仓库链接与作品名与本包一致）；是否已报名需用户用报名手机号自查（站点无登录态可查）。

### 4.2 风险与注意事项

- **R1 包名不可变**：`io.github.boulea7.focusspace` 不是模板默认值、与团队其他应用不重复；首次提交后包名不能改（改了即另一个应用）。仓库一仓一应用、根目录即 Gradle 根、release 默认不挂签名（云端统一签名），均符合 Vibe Lab Android Spatial 硬要求；本地 checker 27 PASS / 0 WARN / 0 FAIL，云端口径 JDK 17 构建已在仓库文档与 CI 中验证。
- **R2 眼动/捏合标签与真机验证缺口（最重要的内容口径风险）**：本包建议特性标签勾「视线追踪 + 手势追踪 + 手柄」，因为注视高亮+捏合是应用经 PICO Spatial 标准输入链实现的主交互（首启引导文案逐字教用户「Look at the button until it highlights, then pinch」，木鱼卡注释明确 Gaze hover + pinch 链），且手柄/键盘全等价。但仓库自己的 `skills/vibelab-publish/SKILL.md` 铁律是「只声明真机已实现并验证、且有降级路径的能力」，而目前 `store/real-*` 与全部物料是 JVM Compose 渲染帧，**尚无 Space Pro 真机验收记录**（`README.md` 截图节、既有申报稿风险 1/2 已诚实声明）。两个可选口径：
  - 推荐：提交前由用户在 Space Pro 上花约 10 分钟按 `README.md`「安装到 Space Pro」与真机验收建议走一遍（注视高亮→捏合开始/敲木鱼→统计窗→返回），确认眼动捏合可用后，按本包勾三项；
  - 保守：若提交前来不及真机验证，特性标签只勾 **手柄**（与 `vibelab.yaml` `build.features: [controller_support]` 一致），文案中眼动捏合作为平台标准交互描述保留（审核员在真机上仍会自然使用），待真机矩阵确认后在「版本更新/信息修改」中补标签。
  - 无论哪种口径，审核备注已写明手柄+键盘可完成全部流程，不影响审核体验。
  - 交叉评审补强：详情 1（`03`）已重导出为带「注视环 + ①注视/②捏合」标注的眼手交互图，审核备注新增 3 分钟最短路径；物料与文案层面的眼手证据已明显增强，但「Space Pro 真机注视高亮 + 捏合」仍无验收记录，标签三选/一选的决策仍按上面两口径由用户在提交前定（推荐先花约 10 分钟真机走一遍）。
- **R3 物料非真机截图**：海报与 7 张详情图是应用真实 Compose UI 的 JVM 渲染合成（Roborazzi/Robolectric Skia），不是头显实拍；内容与云端构建出的 APK 界面一致，规格与内容核验全部通过。若用户在截止前完成 Space Pro 真机截图（2560×1440），可用 `tools/make_poster.py --screenshot <capture>` 重合成并替换暂存件后再上传；不替换不影响本次提交合规性。
- **R4 详情图取舍与滚动渐隐**：`06-detail-4-stats-kpi-chart.jpg` 内嵌统计窗底部月历第二行（21–27）为应用自身滚动渐隐的浅色整字，不是海报裁切造成的半截文字。交叉评审已把原详情 5 的「完整月历」槽位（暂存名 `07-detail-5-calendar.jpg`，即仓库 `store/detail-5.jpg`，源件未动、旧暂存件备份在 `/tmp/review_focusspace/backup/`）替换为 `07-detail-5-multi-window.jpg` 双窗口同屏图，以补足评审要点中的「多窗口」证据；月历内容在 `06` 与新 `07` 的 W2 卡中仍可见。若用户更看重完整六行月历，可把仓库 `store/detail-5.jpg` 复制为 `07-detail-5-calendar.jpg` 换回该槽（表单允许 1–7 张，也可在 7 张上限内做其他取舍；建议保持 7 张叙事完整）。
- **R5 表单与文档的小不一致（以实测页面为准）**：内容标签页面文案上限 5 个（官方指南写 10），本包按 5 个准备；队友名字页面上限 20 字符（技能文档记网页 ≤10），留空不受影响；作品图标页面接受 jpg/png 且必填（旧文档写选填仅 jpg），本包 JPG 合规；AI 模型自定义上限 20 字符，故模型用 `Claude Haiku/Opus` 短写；AI IDE 直接选预设 `Claude Code` 无自定义长度问题。
- **R6 审核/构建失败回路**：Android Spatial 提交后先云端打包校验（锁定 Commit、JDK17、`./gradlew assembleRelease`），失败可在作品详情页看拒绝原因与构建日志；本仓 checker 与本地 release 构建已绿，但云端环境差异（依赖拉取、SDK 协议）仍可能报错，拿到日志后可回到仓库修复并产生新 Commit 重新提交（版本名称需与前序不同，如 `0.1.1`）。
- **R7 合规与 IP**：全套文案与素材无第三方 IP 名称/形象（无 Kiroshi、ctOS、三体、Night City、Hogwarts 等）；木鱼、图标、徽章、海报均为原创脚本/Canvas 生成；音频 CC0 台账与 MIT 许可齐备（`ASSET_CREDITS.md`、`THIRD_PARTY_NOTICES.md`、`LICENSE`）；无真实房间、他人肖像或隐私画面。
- **R8 不要在本流程中做的事**：不要把联系邮箱/手机号/姓名写进仓库或本文件；不要在 focusspace-xr 仓库内改文件或提交（本包只在 pico-space-pro-kit-claude 文档目录与 `_assets` 暂存目录落盘）；不要代点提交、不要配置 Deploy Key（公开仓不需要）。

---

## 5. 建议的填写顺序（给执行上传的人/Agent）

1. 浏览器打开 `https://developer-cn.picoxr.com/vibelab/myapp/create`（用户已登录 PICO SSO 的默认 Ego 实例 TaskSpace 2 可复用；若用新实例需用户登录）。
2. 填 GitHub 地址 → 等「仓库可见性」出现 → 选「公开」→ 填 40 位 Commit ID（先按 §0 SHA，提交当天复核）。
3. 技术栈 Android Spatial；内容类型 应用；特性标签按 R2 决策勾选；版本名称 `0.1.0`；粘贴版本说明。
4. AI IDE 选 Claude Code；AI 模型搜索/自定义 `Claude Haiku/Opus`；队友留空。
5. 作品名称、一句话简介、作品简介（首行前缀）、5 个内容标签。
6. 上传图标 `01`、海报 `02`、详情图 `03`–`09`（路径见 §2 暂存目录）；视频跳过。
7. 填联系邮箱（用户）；粘贴审核备注；勾选协议。
8. 全页对照本文件 §1 逐项复核字数与选项；**由用户本人点「提交审核」**（或先「保存草稿」由用户检查后再提交）。
9. 提交后到 `spaceprogram-cn.picoxr.com` 用报名手机号完成作品确认（仓库链接 `https://github.com/Boulea7/focusspace-xr`、作品名 `FocusSpace 专注舱`）。

---

## 6. 交叉评审修订记录（PICO 审核员 + Space Program 评委视角，2026-12-05）

本轮按任务对本包做了独立交叉评审：用 `/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0）复测全部文案码点数与 9 张素材的尺寸/体积/哈希，复跑仓库 `tools/vibelab_check.py`（PASS 27 · WARN 0 · FAIL 0，退出码 0），核对 `git HEAD`（仍为 `20d40068…a03c`、工作树干净）、`AndroidManifest.xml`（无任何权限、无 INTERNET）、测试数（31 个 `*Test.kt` 测试类、173 个 `@Test` 用例，与审核备注一致）、引导跳过文案（`coachSkip = "跳过引导"`，按钮在引导卡底部）与木鱼注视/捏合代码链（`WoodfishPad.kt` 注释与 `tapWoodfish`、180ms 回弹、光环粒子），并逐张 Read 了 9 张暂存图与关键真实源帧。

**七项检查结论与处置：**

1. **字数/限额**：全部合规且复测一致——作品名称 14/50；一句话简介定稿 **52/80**；作品简介 **857/1000**（不含换行 844），首行前缀 `【PICO Space Program 参赛作品】` 逐字正确（Space Program 要求加在**长作品简介**首行，不是 80 字一句话简介，本包位置正确）；版本说明 543/1000；审核备注定稿 **890/1000**（不含换行 879）；AI 模型短写 17/20；5 个内容标签各 ≤10 字符、总数 5/5。
2. **一句话简介**：原句信息准确但把差异点（注视捏合）埋在句中，且「五轨白噪音」把雨/林鸟/风三条自然声景也算作白噪音，口径偏松。已改为 `PICO Space Pro 空间专注舱：注视木鱼捏合即敲，番茄钟、五轨声景与呼吸引导，完全离线零权限。`（52 字）——差异点前置、品类口径准确、保留搜索关键词与离线/零权限信任点。
3. **前缀**：作品简介首行前缀保留并脚本校验通过，未被本次改写触碰。
4. **标签合规**：内容标签 5 个（字典项 `办公效率`/`实用工具` + 自定义 `番茄钟`/`白噪音`/`电子木鱼`）均符合页面「最多 5 个、单个 ≤10 字符」；特性标签（视线/手势/手柄）的真机验证缺口仍按 R2 由用户决策，本轮不替用户改选。
5. **素材尺寸/体积真实性**：原 9 张全部真实合规——尺寸与声明一致、体积逐字节等于仓库 `store/` 源件、均远小于限额（图标 55,356 B；海报 338,339 B；详情 179,658–237,700 B）。本轮重导出的两张新图同样为 2560×1440 JPEG（`03` 337,428 B、`07` 353,616 B）。
6. **截图是否体现眼手交互与多窗口（本轮发现的主要证据缺口，已修复）**：原 7 张详情图是高质量真实 UI 合成，但静态帧里没有注视高亮/捏合/射线等交互视觉，眼手交互只靠标题文字断言；W1 双栏是同一窗口内两列，W2 三张图都只单独出现统计窗，**没有一张图同框呈现两个空间窗口**。处置：
   - 重导出 `03-detail-1-woodfish-gaze-pinch.jpg`：以真实木鱼帧为底，加按木鱼主体定位的蓝色虚线注视环与「注视聚焦 · 交互示意」标注（明确标注为示意），右侧加 ① 注视高亮 / ② 捏合即敲 步骤卡、敲击反馈面板与三通道等价路径；
   - 用真实 W1（`real-desk-overview-zh.png`）+ W2（`real-stats-top-zh.png`）两帧新合成 `07-detail-5-multi-window.jpg`：双窗口同屏 + 连接徽标 + W1/W2 角色胶囊，替换原月历槽位（完整月历图保留在仓库 `store/detail-5.jpg`，可按 R4 换回）。
7. **审核备注 3 分钟可体验性**：原备注路径完整但偏长、缺显式时间盒与跳过按钮位置。已改写为 890 字：开头给出「3 分钟最短路径」四步（跳过引导 → 注视木鱼捏合 2–3 次 → 开 W2 并载入演示数据看图表徽章 → 启动番茄钟），随后保留完整功能补充与离线/零权限/无账号/无伴侣/等价输入/测试事实；审核员按此可在 3 分钟内触达木鱼眼手、番茄钟、W2 数据三大核心。

**本轮改动文件范围**：仅本 md 与仓库外暂存目录 `/Users/ln/Developer/Personal/_assets/vibelab/focusspace-xr/`（`03` 覆盖重导出、`07` 换为新文件名并移除旧 `07-detail-5-calendar.jpg`，旧件备份 `/tmp/review_focusspace/backup/`）；`/Users/ln/Developer/Personal/focusspace-xr` 仓库与 pico-space-pro-kit-claude 其他文件均未改动。

**仍需用户本人处理（不变）**：联系邮箱；提交当天复核并更新 Commit ID；AI 字段真实性确认；R2 特性标签的真机验收/口径决策；两处协议勾选与最终提交；Space Program 侧用报名手机号确认作品。**可选同步**：新一句话简介目前只落在本填写包；若希望仓库 `vibelab.yaml` `app.slogan` 与既有全稿 `../focusspace-xr.md` 保持同句，需在 focusspace-xr 仓库走一次提交（会产生新 Commit，提交时须按 §0 更新 SHA），本轮按 R8 未动该仓库。

---

## 附：本包引用的关键文件

- 表单实测地图：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（2026-12-05，含截图索引）
- 应用清单与文案源：`/Users/ln/Developer/Personal/focusspace-xr/vibelab.yaml`
- 应用说明与交互/构建事实：`/Users/ln/Developer/Personal/focusspace-xr/README.md`
- 物料台账：`/Users/ln/Developer/Personal/focusspace-xr/store/README.md`、`ASSET_CREDITS.md`、`THIRD_PARTY_NOTICES.md`、`PRIVACY.md`
- 工程配置：`/Users/ln/Developer/Personal/focusspace-xr/app/build.gradle.kts`、`gradle/libs.versions.toml`、`settings.gradle.kts`
- 规则与工作流：`/Users/ln/Developer/Personal/focusspace-xr/docs/VIBELAB_RULES.md`、`/Users/ln/Developer/Personal/focusspace-xr/skills/vibelab-publish/SKILL.md`、`tools/vibelab_check.py`
- 既有全稿：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/focusspace-xr.md`
- 合规暂存素材：`/Users/ln/Developer/Personal/_assets/vibelab/focusspace-xr/`（`01`–`09` 共 9 个文件）
