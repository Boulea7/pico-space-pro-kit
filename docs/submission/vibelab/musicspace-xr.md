# 空间音乐 MusicSpace — Vibe Lab 新建作品提交包（网页表单逐字段）

> 用途：PICO Vibe Lab 创作者控制台「发布新作品」表单
> （`https://developer-cn.picoxr.com/vibelab/myapp/create`）的逐字段填写包，
> 同时满足 PICO Space Program 2026 与 Vibe Lab 的关联要求（同一 GitHub 仓库 + 同一作品名 + 简介首行前缀）。
> 表单字段、选项与限制以 2026-12-05 只读实测地图为准：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`
> （调查轮未点击任何提交/保存/上传按钮）。
> 本包核对日期：**2026-12-05**。所有事实来自应用仓库 `/Users/ln/Developer/Personal/musicspace-xr`
> （GitHub `https://github.com/Boulea7/musicspace-xr`，**公开**）与仓内 `vibelab.yaml`、
> `README.md`、`docs/`、`store/`、`app/build.gradle.kts`、`AndroidManifest.xml`。
> 本文件只写在 pico-space-pro-kit-claude 文档目录与仓库外 `_assets` 暂存目录；
> **未改动 musicspace-xr 仓库任何文件**（未在该仓提交、未 push、未改素材；当前 HEAD 已在 GitHub）。
> 提交动作（PICO SSO 登录、勾选协议、填联系邮箱、点「提交审核」）由用户本人完成。

---

## 0. 提交前仓库快照（2026-12-05 实测）

| 项 | 值 | 核对方式 |
| --- | --- | --- |
| 应用仓库本机路径 | `/Users/ln/Developer/Personal/musicspace-xr` | `ls` |
| GitHub 地址 | `https://github.com/Boulea7/musicspace-xr.git`（表单填不带 `.git` 的 `https://github.com/Boulea7/musicspace-xr`） | `git remote get-url origin` |
| 仓库可见性 | **公开**（表单选「公开」，无需 Deploy Key） | `gh repo view Boulea7/musicspace-xr --json visibility,isPrivate` → `visibility: PUBLIC, isPrivate: false`；`git ls-remote` 可读 |
| 当前分支 / 工作树 | `main`，`git status --short` 无输出（干净） | `git status` |
| 当前 Commit ID（40 位） | `15e7779e8316efea7207dd2adb86e39d6f3ec85b` | `git rev-parse HEAD`，实测 40/40 位十六进制 |
| 该 SHA 是否已在 GitHub | **是**：`git ls-remote origin refs/heads/main` 与 `gh api repos/Boulea7/musicspace-xr/commits/main --jq .sha` 均返回同一 SHA | 2026-12-05 实测 |
| HEAD 提交 | `15e7779` 2026-12-04 20:36:08 +0800「fix(ui): wrap-free note strip, teal primary buttons, GitHub contact in in-app privacy」；其前为 `af33fa9` docs: ship actual-build SPEC, 3-minute roadshow kit and final bilingual privacy、`11fb4c7` test(screenshot): add dedicated bilingual onboarding bar frames | `git log`、`gh api`（远端提交时间 `2026-12-04T12:36:08Z` 一致） |
| applicationId（包名） | `io.github.boulea7.musicspace`（非模板默认值；与矩阵内 tracespace/focusspace/wordspace/cloudbreath 等 13 个兄弟包名均不重复；**首次提交后不可改**） | `app/build.gradle.kts` `defaultConfig.applicationId` |
| versionName / versionCode | `1.0` / `1`（versionCode 由 Vibe Lab 平台覆写，表单「版本名称」只是展示字符串） | `app/build.gradle.kts`；`vibelab.yaml` `version.name` |
| 技术栈 | Android Spatial（Kotlin 2.1.20 + AGP 8.13.2 + Gradle 8.13 + PICO Spatial BOM 6.3.4 Spatial Compose；compile/target SDK 35、minSdk 32；仅 arm64-v8a；Java 17 目标、本机 JDK21 构建；16 KB ELF 对齐） | `vibelab.yaml`、`app/build.gradle.kts`、`README.md` |
| 权限 / 网络 | `AndroidManifest.xml` **零 `<uses-permission>`**：无 INTERNET、无录音/相机/存储/通知/眼动/手势权限；`vr.headtracking`、`usb.host` 均 `required="false"` | `app/src/main/AndroidManifest.xml` |
| 仓库自检 | `/tmp/lamp-assets-venv/bin/python -I tools/vibelab_check.py .` → **汇总 PASS 28 · WARN 1 · FAIL 0，退出码 0**（清单 Schema/长度/枚举、9 张图尺寸体积、方海报、首行前缀、占位扫描、AI 字段、APK 时效与 32.64 MiB 体积、zipalign -P 16、ELF 16KB 对齐、仅 arm64-v8a） | 2026-12-05 本包实跑 |
| 唯一 WARN | 根目录存在 `local.properties`（本机 SDK 路径），但**未被 git 跟踪且 `.gitignore` 已忽略**；云构建环境自行提供 ANDROID_HOME，无阻断 | checker 输出；`git ls-files local.properties` 无结果 |
| 现成 release 产物 | `app/build/outputs/apk/release/app-release-unsigned.apk`（34,226,445 B ≈ 32.64 MiB，2026-12-05 02:26 构建；release 不配置签名，Vibe Lab 云端按锁定 Commit 自行 `./gradlew assembleRelease` 并统一签名，此 APK 仅本地验证用） | `ls -la` + checker |
| 最近测试记录（仓库文档口径） | JVM 34 个测试类 / 223 个用例 0 失败 0 错误（含 28 帧 Roborazzi 真实 Compose 截图与 45 分钟/2700 tick 确定性 soak，两轮动作哈希 `ffbdf1783646e938` 一致）；Python 工具 67 项 OK；`gen_instruments.py --check` 59 WAV 哈希复现；spatial-lint strict 0 error/0 warning；IP 门禁/零泄漏/许可脚本退出 0 | `README.md` 构建与测试段、`vibelab.yaml` `version.notes` |

> **Commit ID 口径**：下表填的是 2026-12-05 实测 SHA，且已独立确认 push 到公开 GitHub、工作树干净。
> 若正式提交当天仓库又有新提交（例如真机验收后补修复、替换真机截图物料），必须重新运行
> `git -C /Users/ln/Developer/Personal/musicspace-xr rev-parse HEAD` 取最新 40 位 SHA、
> 确认已 `git push`，再替换表单与本文件中的 Commit ID；Vibe Lab 锁定的是填写的那个 Commit，
> 且版本名称在「更新版本」时必须与前序不同（如 `1.0.1`）。
> 另注：仓内 `vibelab.yaml` 头部注释仍写着「本地不配置 remote、不 push、待用户建仓回填」，
> 那是 2026-12-04 建仓前的旧状态；2026-12-05 实测 remote、公开仓与 SHA 均已就位
> （kit 仓 `docs/PUBLISHED_REPOS.md` 第 21 行也登记了同一 SHA）。网页表单直接用本表 SHA 即可，
> 无需改 `vibelab.yaml`；若日后走 pico-cli 路线再回填 yaml 的 `build.commit_sha` / `app.id`。

---

## 1. 表单字段逐字段填写表

字数均用 `/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0 环境）按 Unicode 码点 `len()` 实测（2026-12-05）。
「粘贴文本」块内为可直接复制的最终文案；作品简介为富文本，建议整段粘贴后用编辑器工具栏把编号行转为列表（若粘贴未自动转换）。

### 1.1 目标发布地区

| 字段 | 填写内容 | 规格 | 来源 |
| --- | --- | --- | --- |
| 目标发布地区 | **中国大陆地区**（页面固定、不可选） | — | CONSOLE_MAP §1.3 |

### 1.2 作品基本信息

| 表单字段 | 填写内容 | 字数/规格实测 | 来源文件 / 依据 |
| --- | --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/musicspace-xr` | URL 合法；作品发布后仓库地址不能改；一仓一应用、仓库根即 Gradle 根 | `vibelab.yaml` `build.repo_url`；`git remote get-url origin` |
| 仓库可见性 | **公开** | 选「公开」后不出现 Deploy Key 流程 | `vibelab.yaml` `build.repo_visibility: public`；`gh repo view` 确认 PUBLIC |
| GitHub Commit ID | `15e7779e8316efea7207dd2adb86e39d6f3ec85b` | 40 位十六进制，实测 40/40；**提交当天如有新提交需更新**（见 §0） | `git rev-parse HEAD`（2026-12-05），与 `origin/main`、GitHub API 一致 |
| 技术栈 | 下拉单选 **Android Spatial** | 选项原文：Android Spatial / Unity / UE / Godot / 其他（其他可手填 ≤20 字符） | `vibelab.yaml` `build.tech_stack: android_spatial`；工程为 Gradle + PICO Spatial SDK |
| 内容类型 | 下拉单选 **应用** | 选项：应用 / 游戏 | `vibelab.yaml` `category: application`；产品是音乐练习器/空间乐器工具，含练习判定但不是游戏 |
| 特性标签 | 默认只勾 **手柄** 一项（至少 1 项已满足） | 多选；页面选项原文：体感追踪 / 手势追踪 / 视线追踪 / 表情模拟 / Avatar / 混合现实 / 混合现实捕捉 / 手柄 / 不支持上述任何特性 | `vibelab.yaml` `build.features: [controller_support]` 及注释（`ControllerTriggerBridge` 按 InteractionKind 标记 CONTROLLER 通道）。眼动悬停+裸手捏合由 PICO 系统 Spatial 输入链投递到 Compose 面板（Manifest 不申请眼动/手势权限），但真机输入矩阵与 30 分钟 soak 尚未由机主执行，**是否增勾见 §4.1 第 4 项 / R2 决策点** |
| 版本名称 | `1.0` | **3/50 字符** | `app/build.gradle.kts` `versionName = "1.0"`；`vibelab.yaml` `version.name` |
| 版本说明 | 见下方「版本说明（粘贴文本）」 | **768/1000 字符**（含换行；不含换行 763） | 基于 `vibelab.yaml` `version.notes` 改写为面向审核/用户的编号发布说明，只写已落地并通过本机门禁的能力 |
| AI IDE | 下拉选预设 **Claude Code**（不要选「其他」） | 预设项，无需自定义 | `vibelab.yaml` `build.ai_tool: "Claude Code"`；本仓 Spatial Compose / Gradle / 223 项测试 / 物料管线 / WP1–WP10 均在本机 Claude Code 工作流完成（README 构建段、提交历史、工具链） |
| 主要 AI 模型 | 自定义输入 `Claude Haiku/Opus`；或在可搜索下拉搜 `Claude` 选最接近的 Haiku/Opus 系列预设 | 自定义 **17/20 字符** | `vibelab.yaml` `build.ai_model` 记录「Claude Code multi-agent workflow: Haiku fan-out for logic/scripts, lead review and build verification」；本机协作惯例为 Haiku 大扇出、关键设计与终审用 Opus（与同批 tracespace/focusspace/spatialfiles 等申报稿同口径）。**真实性由用户本人确认**（见 §4.1 第 3 项；若实际主力是 Sonnet，可改填 `Claude Haiku/Sonnet`，19 字符） |
| 队友 | **留空**（选填；如用户要署名，最多 3 位、每个名字 ≤20 字符、不可重名，纯文本不绑定账号） | — | `vibelab.yaml` `build.teammates: []`；当前按单人项目口径 |

**版本说明（粘贴文本，768 字符）：**

```text
空间音乐 MusicSpace 1.0 首个公开版本，是面向 PICO Space Pro 的全离线空间音乐练习器与空间乐器（Android Spatial / Kotlin Spatial Compose，仅 arm64-v8a，由平台云端构建并统一签名）。
1. 空间钢琴：25/37/49 键三种视图与八度移位，Canvas 自绘琴键支持多点和弦、音名/简谱标签；眼睛注视琴键至高亮，裸手捏合按下发声，手柄射线扳机、电脑键盘 Z–M/Q–I、USB MIDI 键盘四条通道等价。
2. 练习闭环：内置 7 首自整理曲谱（小星星、欢乐颂、致爱丽丝开头动机、茉莉花、康康主题与 2 首原创练习），自由演奏/跟练等待/节奏跟弹三模式，BPM 40–200、0.5/0.75/1.0 倍速、A-B 循环、Perfect/Good/Miss 三档判定、连击与错音统计。
3. 鼓垫与回奏：2×4 八个品牌色鼓垫（底鼓/军鼓/踩镲/通鼓/拍手/木鱼/镲/合成拨弦）配 3 套原创鼓谱与瀑布跟打；五键 Echo 听句回奏，固定种子动机逐句加长、可重听。
4. 统计与录音：独立 760×900dp 统计窗含当前曲卡、判定五砖、错音 Top5、近 7 日柱图与最近 20 会话；录音可时间轴回放、删除需二次确认；设置含中英即时切换、音量、判定窗、键位、三档字号、高对比、减动效与触觉开关；随包可读 MIT 许可证、第三方声明与中英隐私政策。
5. 音频与隐私：59 个乐器音全部为仓内固定种子原创加法合成 WAV（约 7.8 MiB），SoundPool 32 流预载、AudioTrack 低延迟兜底，带音频焦点暂停恢复与 HyperSense 触觉；Manifest 零权限、无 INTERNET、无账号，数据只存应用私有目录，MIT 开源。
```

### 1.3 素材物料

| 表单字段 | 填写 / 上传内容 | 字数/规格实测 | 来源 / 暂存路径 |
| --- | --- | --- | --- |
| 作品名称 | `空间音乐 MusicSpace` | **15/50 字符**（空间音乐 4 + 空格 1 + MusicSpace 10） | `vibelab.yaml` `app.name: "空间音乐"` + 品牌英文名；`app/src/main/res/values/strings.xml` `app_name=空间音乐`、`values-en` `MusicSpace`；与 Space Program 提交名须完全一致 |
| 一句话简介 | `PICO Space Pro 离线空间音乐练习器：注视琴键高亮后捏合弹奏，25/37/49 键钢琴、八垫鼓组与跟练瀑布，中英双语、零权限、MIT 开源。` | **76/80 字符** | 在 `vibelab.yaml` `app.slogan` 基础上补入眼动+捏合主交互与核心品类 |
| 作品简介 | 见下方「作品简介（粘贴文本）」；**第一行必须原样是 `【PICO Space Program 参赛作品】`** | **785/1000 字符**（含换行；不含换行 778）；首行前缀已脚本校验 | 基于 `vibelab.yaml` `app.description` 扩写「在头显里怎么用」眼动+捏合路径；前缀是 Space Program 关联标识（CONSOLE_MAP §2.3/§4） |
| 内容标签 | 共 **5 个**（页面上限 5、单个 ≤10 字符）：下拉中文字典选 `影音娱乐`、`教育学习`（**不要选下拉里混入的 `vibelab_server_vibe_app_tag_*` 未翻译 key**；yaml 声明的 CLI 键 `vibelab_server_vibe_app_tag_media_entertainment` 正对应「影音娱乐」）；自定义输入 `空间钢琴`、`音乐练习`、`节奏鼓垫` | 5 个标签各 4 字符，全部 ≤10 | 影音娱乐覆盖音乐乐器品类、教育学习覆盖曲谱跟练教学；三个自定义标签覆盖空间钢琴/练习/鼓节奏核心卖点 |
| 作品图标 | 上传暂存文件 `01-icon-1024x1024.jpg`（源 `store/icon-1024.jpg`） | 1024×1024 JPEG RGB，62,296 B（0.059 MiB），≤4 MB；表单接受 jpg/jpeg/png | `vibelab.yaml` `app.icon`；`tools/make_app_icons.py` 原创矢量生成（白玻璃卡 + 琴键 + 青紫波形 + 原创音符），R1001 三层图标通过 vibelab-starter `make_icon.py --check`（FAIL=0 WARN=0，四边留白 ≥12.5%） |
| 宣传海报（横版，必填） | 上传暂存文件 `02-poster-2560x1440-hero.jpg`（源 `store/poster-2560x1440.jpg`，英雄海报：品牌名 + 「在空间里，弹响第一首曲子」大标题 + 四卖点胶囊 + 真实演奏台 Compose 帧 + 非截图标注 + 仓库页脚） | 2560×1440 JPEG RGB，352,522 B（0.336 MiB），≤5 MB | `vibelab.yaml` `app.landscape`；`tools/make_store_assets.py` 以 `store/screens/real-desk-zh.png` 真实 JVM Compose 渲染帧 contain 合成 |
| 详情页截图（必填 1–7 张） | 按顺序上传暂存 `03`→`09` 共 **7 张**（对应 `store/detail-1.jpg`…`detail-7.jpg`，图内徽标 01→07 与文件名同序，叙事顺序见 §2 清单） | 均 2560×1440 JPEG RGB，281,159–386,489 B（0.268–0.369 MiB），单张 ≤5 MB | `vibelab.yaml` `app.detail_images`（已列满 7 项）；`tools/make_store_assets.py` 把 28 帧 Roborazzi 真实 Compose 渲染合成为 7 张详情图 |
| 详情页视频 | **不上传**（选填；已 `find` 全仓无 mp4/mov/webm/m4v）。若后续录制：mp4 ≤500 MB、1080p 或 1440p，每个配 2560×1440 封面 ≤5 MB | — | `vibelab.yaml` `videos: []`；3 分钟路演分镜与真机演示手册见 `docs/ROADSHOW.md`、`docs/SOAK_CHECKLIST.md` |

**作品简介（粘贴文本，785 字符；首行前缀不可删改）：**

```text
【PICO Space Program 参赛作品】
空间音乐 MusicSpace 是面向 PICO Space Pro 的开源（MIT）、全离线空间音乐练习器与空间乐器：一面纯白液态玻璃空间钢琴加 2×4 鼓垫，配独立统计窗与设置子窗，中英双语即时切换；Manifest 不声明任何权限、无 INTERNET、无账号，练习数据只写应用私有目录。

在头显里怎么用：从应用列表打开「空间音乐」，首启有一条引导说明操作方式。眼睛注视任意琴键或按钮，控件高亮即聚焦，此时裸手捏合即可按下、松开释放，多点同时捏合就是和弦；也可以用手柄射线指向琴键扣扳机，或用电脑键盘 Z–M / Q–I 两行键弹奏、数字 1–8 敲鼓垫，插入 USB MIDI 键盘会自动识别并带力度。所有输入走同一个演奏与判定内核。

选一首内置曲（《小星星》《欢乐颂》《茉莉花》等 7 首公版旋律的自行编排加 2 首原创练习），在自由演奏、跟练等待（弹对才推进）、节奏跟弹（按拍点三档判定）之间切换，可调 BPM、倍速与 A-B 循环；下落瀑布提示目标键，Perfect/Good/Miss 与连击实时反馈，弹错只计数不中断。顶部分段还可切到八垫鼓组（3 套鼓谱跟打）和五键听句回奏 Echo。点「统计窗」打开第二空间窗，查看判定五砖、错音 Top5、近 7 日练习柱图与最近 20 条录音会话，会话可回放或删除。

声音是固定种子原创加法合成的 59 个 WAV（49 钢琴音 + 8 鼓 + 2 节拍器音），经 SoundPool 预载、AudioTrack 兜底，配合节拍器与 HyperSense 触觉；设置里可切英文、调音量、字号、高对比、减动效与触觉。代码、曲谱编排与全部美术物料均为项目原创，以 MIT 开源：https://github.com/Boulea7/musicspace-xr
```

### 1.4 其他信息

| 表单字段 | 填写内容 | 规格 | 来源 / 说明 |
| --- | --- | --- | --- |
| 联系邮箱 | **〈待用户本人填写：接收审核反馈与平台重要通知的有效邮箱，≤50 字符、邮箱格式〉** | 页面无红星但提示「请务必填写有效邮箱」 | 属用户本人信息，本包不代填、不写入仓库（CONSOLE_MAP §3）；仓库 `PRIVACY.md` 联系渠道为公开仓库 Issues，`vibelab.yaml` 刻意不写邮箱 |
| 审核备注 | 见下方「审核备注（粘贴文本）」 | **931/1000 字符**（含换行；不含换行 923） | 按任务要求写清体验路径、无需电脑伴侣/网络、无测试账号，并如实说明物料性质与输入兜底 |
| 提交须知复选框 | 由用户本人勾选同意发布至 Vibe Lab，并遵守《创作者平台用户协议》《创作者平台隐私政策》 | 必勾 | 页面两个协议链接文字与 URL 互换是站点自身笔误（CONSOLE_MAP §1.3），不影响勾选；表单**没有**隐私政策 URL 输入项（应用内有中英双语 `PRIVACY.md` 与 设置→法律与声明→隐私政策 阅读器） |

**审核备注（粘贴文本，931 字符）：**

```text
审核员您好，空间音乐 MusicSpace 是纯头显端运行的 PICO Space Pro 空间音乐应用（Android Spatial / Kotlin Spatial Compose，单 Application module，由平台按填写的 Commit 在云端执行 ./gradlew assembleRelease 并统一签名）。

体验路径（约 5 分钟，无需任何外设）：应用列表打开「空间音乐」，首启引导条可直接点「开始演奏」。默认 W1 演奏台为 25 键 C3–C5 钢琴、曲目《小星星》、跟练等待模式、96 BPM。眼睛注视琴键至高亮后捏合即可发声（多点捏合为和弦）；若眼动捏合受佩戴、瞳距或环境光影响，手柄射线+扳机、电脑键盘（Z–M / Q–I 弹琴、1–8 鼓垫、Space 开始暂停）可完成全部流程。
1. 跟练：按顶部「当前音/接下来」芯片弹 C C G G A A G，弹对推进、弹错有柔和提示并计入错音但不中断；结束后完成面板显示正确率、错/漏音、最佳连击与错音 Top3。
2. 节奏瀑布：切「节奏跟弹」，可改 0.5/0.75/1.0 倍速与 A-B 循环，观察下落音符与 Perfect/Good/Miss 判定。
3. 鼓垫与 Echo：顶栏切「鼓垫」点 8 个彩色大垫（或按 1–8），再切「听句回奏」听一句五音动机后按编号回奏。
4. 统计与设置：点「统计窗」（或 F4）打开第二窗口看图表与会话回放；齿轮设置（F6）可切 English、调音量/字号/高对比/减动效/触觉，并在「法律与声明」内阅读 MIT、第三方声明与隐私政策。

环境说明：无需电脑伴侣、无需网络（Manifest 零 uses-permission、无 INTERNET）、无需注册账号或测试账号；数据仅存本机私有目录。图标与 7 张详情图、海报均为仓内 Pillow 管线原创合成，其中界面帧是 Roborazzi 在 JVM 渲染的真实 Compose 界面树（海报与详情图内已标注「真实 Compose JVM 渲染 · 非设备截图」），与云端构建 APK 的界面一致；曲目为公有领域旋律的自行编排，音频为原创合成，无第三方 IP 素材。
```

---

## 2. 素材清单（路径 / 尺寸 / 体积 / 看图核验）

所有规格用 `/tmp/lamp-assets-venv/bin/python -I`（Pillow）实测；仓库自检 `tools/vibelab_check.py` 对同一批文件全部 PASS（汇总 PASS 28 · WARN 1 · FAIL 0，2026-12-05 实跑）。
本批素材**本就全部合规**（尺寸精确、体积远低于上限、JPEG RGB），无需缩放/补边/转码；9 个上传文件已按表单上传顺序逐字节复制到仓库外暂存目录，`cmp` 与源文件逐一比对全部一致：

**`/Users/ln/Developer/Personal/_assets/vibelab/musicspace-xr/`**（9 个文件，文件名前缀即上传顺序与字段角色）。

| 表单位 | 仓库源路径（`/Users/ln/Developer/Personal/musicspace-xr/` 下） | 暂存路径（`/Users/ln/Developer/Personal/_assets/vibelab/musicspace-xr/` 下） | 尺寸 / 格式 | 体积 | 限额 | Read 看图核验结论（2026-12-05 逐张看过） |
| --- | --- | --- | --- | --- | --- | --- |
| 作品图标 | `store/icon-1024.jpg` | `01-icon-1024x1024.jpg` | 1024×1024 JPEG RGB | 62,296 B（0.059 MiB） | 1024²，≤4 MB | 纯白液态玻璃圆角卡：底部一排米白琴键（黑键小面积近黑），中部青/紫双波形托着黑色八分音符与紫色旗，散落金/橙/紫圆点；浅青→米→淡紫浅色渐变底，无黑边。无文字/emoji、无第三方 IP、无近黑大面积底、无真人/房间；R1001 边距检查 FAIL=0 |
| 宣传海报 | `store/poster-2560x1440.jpg` | `02-poster-2560x1440-hero.jpg` | 2560×1440 JPEG RGB | 352,522 B（0.336 MiB） | 16:9，≤5 MB | 左上图标 +「空间音乐 / MusicSpace」；主标题「在空间里，弹响第一首曲子」、英文副题 `Spatial piano · waterfall · practice`、中文副题「纯白液态玻璃双窗 · 全离线空间音乐练习器」；四个卖点胶囊（25/37/49 键·四通道 / 跟练瀑布·三档判定·错音统计 / 原创合成音频·SoundPool·触觉 / 中英双语·MIT·零权限）；右侧演奏台真实 Compose 帧所有控件文字完整；右下诚实标注「真实 Compose JVM 渲染 · 非设备截图」；页脚品牌与 `github.com/Boulea7/musicspace-xr` 完整；无半切文字 |
| 详情 1（图内徽标 01） | `store/detail-1.jpg` | `03-detail-1-first-tune.jpg` | 2560×1440 JPEG RGB | 386,489 B（0.369 MiB） | 每张 ≤5 MB | 「01 在空间里弹奏第一首曲子」：左大窗为 `real-desk-zh` 演奏台（首启引导条全文「注视琴键会高亮，捏合或按电脑键盘 Z–M/Q–I 即可弹奏；接上 USB MIDI 键盘会自动识别」、「开始演奏」、25 键 C3–C5、C4 当前音与接下来 4 音芯片、全部音名）；右三卡「25/37/49 键空间键盘」「瀑布流与实时判定」「零权限·全离线」；右下紫色 pill「真实 Compose JVM 渲染 · 非 mock」；标题、卡片、页脚无截断 |
| 详情 2（图内徽标 02） | `store/detail-2.jpg` | `04-detail-2-three-modes.jpg` | 2560×1440 JPEG RGB | 377,161 B（0.360 MiB） | 同上 | 「02 三种练习模式，瀑布陪练」：左窗跟练等待态（A4 当前音、A4/G4/F4 接下来芯片、连击 x4、Perfect 徽章、Perfect 0/Good 0/Miss 0、96 BPM、0.5/0.75/1.0×、A-B 1–16、开始/重开/录音/节拍器关/统计窗）；右三卡「自由/跟练/节奏（RUNNING 中锁定模式并提示先暂停）」「BPM、倍速与 A-B 循环（40–200、0.5/0.75/1.0）」「完成面板与统计闭环」；底部青 pill「中英双语键表 · 即时切换」完整 |
| 详情 3（图内徽标 03） | `store/detail-3.jpg` | `05-detail-3-drums.jpg` | 2560×1440 JPEG RGB | 330,661 B（0.315 MiB） | 同上 | 「03 八垫鼓组与原创节奏鼓谱」：左窗上半 8 轨鼓谱瀑布（编号 1–8 彩色音符条、判定线、粒子），下半 2×4 身份鼓垫（底鼓/军鼓/踩镲/通鼓/拍手/木鱼/镲/合成拨弦，品牌色 + 原创自绘 glyph + 键 1–8 徽章 + 中文名）；右三卡「8 个身份鼓垫」「3 套原创鼓谱（Basic Rock 4/4、Waltz 3/4、Original Groove，1 小节节拍器数拍）」「同一套输入链（触摸/手柄射线/数字行/USB MIDI 统一映射 8 轨）」；底部紫 pill「垫面 ≥180dp · 热区 ≥60dp」 |
| 详情 4（图内徽标 04） | `store/detail-4.jpg` | `06-detail-4-echo.jpg` | 2560×1440 JPEG RGB | 281,159 B（0.268 MiB） | 同上 | 「04 听句回奏：五键 Echo 模式」：左窗（标题「听句回奏」、轮次圆点、右上「轮到你了：按编号回奏」、5 个大号脉冲键 1–5 分别标注 C5/D5/E5/G5/A5 与键 1–5、第 3 键紫色高亮、左下「重听本句」、右下「第 1 句」）；右三卡「5 个大号脉冲键（MIDI 72/74/76/79/81，编号 64sp、音名与键位齐全）」「固定种子乐句 Random(20261204) 生成四音动机」「逐句加长与重听（答对 +1 音上限 8、答错重听同句）」；底部青 pill「确定性测试锁定首动机」 |
| 详情 5（图内徽标 05） | `store/detail-5.jpg` | `07-detail-5-stats.jpg` | 2560×1440 JPEG RGB | 321,768 B（0.307 MiB） | 同上 | 「05 统计窗：每一次练习都看得见」：左 W2 760×900 统计窗完整可读——当前曲卡「小星星 / 传统民歌 / 速度 96 / 第 4/16 小节」、横向序列芯片（G4·5·拍 3 等、当前音高亮）、判定五砖（23 Perfect / 8 Good / 3 Miss / 91% 正确率 / 14 最佳连击）、错音 Top5 比例条与条尾次数（E4×18、D4×13、G4×10、C4×5、F4×4）、近 7 天分钟柱（0/12/25/8/30/18/42，周六至周五、今日紫色）、最近 20 会话两条（12月4日·126 事件·184 秒、12月3日·210 事件·245 秒）带播放/删除；右四张说明卡文字完整，无裁切 |
| 详情 6（图内徽标 06） | `store/detail-6.jpg` | `08-detail-6-settings-legal.jpg` | 2560×1440 JPEG RGB | 302,629 B（0.289 MiB） | 同上 | 「06 完整设置与应用内法律闭环」：左两窗——设置子窗（语言 中文/English、音色「钢琴（原创合成）」、主音量 80%、「音频引擎就绪」、节拍器开、节拍器音量 55%）与法律与声明窗（版本 1.0、MIT 许可证、第三方声明、隐私政策、项目仓库 `github.com/Boulea7/musicspace-xr`）；右三卡「全项设置（判定三档 120/240、80/160、50/100；八度 ±2）」「无障碍（高对比不透明玻璃、1.0/1.15/1.3 三档字号经 LocalDensity、减少动效、触觉开关、≥60dp 热区）」「数据与法律（MIDI 设备列表、清空全部走 24dp 间距破坏性确认、MIT/第三方/隐私随包可读）」 |
| 详情 7（图内徽标 07） | `store/detail-7.jpg` | `09-detail-7-picker-complete-en.jpg` | 2560×1440 JPEG RGB | 351,198 B（0.335 MiB） | 同上 | 「07 选曲、完成面板与英文界面」：三帧 contain 完整不裁边——左选曲浮层（选择练习曲目；小星星/欢乐颂/致爱丽丝开头动机/茉莉花卡片含来源、BPM、16 小节、难度点与「自行编排 MIT 练习表、不含第三方 MIDI」说明）；中练习完成面板（小星星 86%、正确 42、错误 5、漏音 3、最佳连击 18、错音 Top3 G4/F4/D4、「再练一次 / 下一首 / 查看统计」；灰色圆角为合成背板，非近黑大面积底）；右真实英文界面（MusicSpace、Twinkle Twinkle Little Star / Traditional folk、Piano/Drums/Echo call-and-response、Note names/Numbers/Off、25 keys C3-C5、Free play/Follow-along/Rhythm、Perfect/Good/Miss、Combo x4、96 BPM、0.5x/0.75x/1.0x、A-B loop、Start/Restart/Record/Metronome off/Stats window、Switch to 中文）；下方三说明卡完整 |

补充素材（本次 Vibe Lab 表单不需要上传，留作 Space Program 规则 PDF 的 1:1 海报与后续替换）：

- `store/icon-1024.png`：1024×1024 PNG，124,107 B（0.118 MiB），同一图标 PNG 母版，合规（表单也接受 PNG；本包按 `vibelab.yaml` 登记用 JPG）。
- `store/square-poster-1024.jpg` / `.png`：1024×1024，96.6 KiB / 95.4 KiB，合规（赛事方 1:1 海报：R1001 卡面艺术 + 产品名 + 参赛/MIT 胶囊）；Vibe Lab 现行表单只有横版海报入口。
- `store/poster-2560x1440.png`（132.6 KiB）与 `store/detail-1-2560x1440.png`（103.3 KiB）：WP1 纯矢量早期兜底物料，保留不用。
- `store/screens/real-*.png` 共 28 帧：是应用 Compose UI 经 Roborazzi + Robolectric（NATIVE Skia）的 **JVM 真实渲染帧，不是 PICO Space Pro 头显真机截图**；主窗帧 2560×1640、统计窗 1520×1800、设置帧 760×1640、引导条 2200×400 等，不直接满足 2560×1440 上传规格，已由 `tools/make_store_assets.py` contain 取景合成为上表海报与 7 张详情图（整帧不裁切、白色高光框而非黑边）。
- 全仓无 MP4/MOV/WebM，无演示视频；真机 30 分钟 soak 报告与 Gate A 音频延迟 / Gate B MIDI 硬件记录待机主按 `docs/SOAK_CHECKLIST.md` 执行（Agent 不运行 adb）。

**上传操作映射**：图标 input（`accept=".jpg,.jpeg,.png"` 单文件）选 `01-icon-1024x1024.jpg`；海报 input 选 `02-poster-2560x1440-hero.jpg`；详情截图 multiple input 按文件名顺序多选 `03`～`09`（若控件按选择顺序排列，逐张按 03→09 选，保证叙事顺序；注意暂存文件名 `03` 对应源 `detail-1.jpg`、图内徽标 01，`09` 对应 `detail-7.jpg`、徽标 07）；视频控件留空。

---

## 3. 与 PICO Space Program 2026 的关联（同一提交包的一部分）

- Vibe Lab 作品简介首行 `【PICO Space Program 参赛作品】` 已在本包粘贴文案与仓库 `vibelab.yaml` `app.description` 中保留并脚本校验；Space Program 作品提交表（`https://spaceprogram-cn.picoxr.com/`，`POST /api/submit`）靠**同一 GitHub 仓库链接 `https://github.com/Boulea7/musicspace-xr` + 同一作品名 `空间音乐 MusicSpace`** 关联，并要求填写报名时的 11 位手机号（实时 `/api/submit/check` 匹配报名记录，匹配不到会跳报名表）。
- 时间窗：Space Program 报名与作品提交均 **2026-12-19 09:00（北京时间）截止**；2026-12-05 实测 `GET /api/submit` 返回 `open:true`。建议尽早提交 Vibe Lab——Android Spatial 类型先过云端打包校验（锁定 Commit、JDK17、`./gradlew assembleRelease`）再进人工审核，失败可看拒绝日志、回仓修复产生新 Commit 后重新提交，需要留出至少一轮返工周期（建议 12-15 前完成首次 Vibe Lab 提交）。
- 赛道映射：Space Program 报名意向赛道选 **Spatial 空间应用创作（Android Kotlin Compose + Spatial SDK）**，与本工程完全对应。
- Space Program 报名弹窗所需组长真实姓名、团队人数（1–4 含组长）、开发者/团队名称、11 位手机号、微信、联系邮箱等均为用户本人信息，不在本包范围；产品侧 3 分钟路演分镜、10 个评委问答与现场必演清单已在应用仓 `docs/ROADSHOW.md` 备好（含「空间里弹《小星星》」15 秒钩子与输入兜底顺序）。
- 「当前账号是否已报名 Space Program」站点无登录态可查，需用户用报名手机号自查；Vibe Lab 账号已登录（2026-12-05 只读调查用默认 Ego 实例 TaskSpace 2），但报名与 Vibe Lab 是两套体系。

---

## 4. 待用户本人补的项与风险项

### 4.1 必须由用户填写 / 确认

1. **联系邮箱**（Vibe Lab「其他信息」）：填入本人有效邮箱（≤50 字符），接收审核反馈与平台重要通知。
2. **提交当天 Commit ID 复核**：本包 SHA `15e7779e…f3ec85b` 已确认在公开 GitHub 且工作树干净；若 2026-12-05 之后 `musicspace-xr` 有新提交（真机验收修复、真机截图替换物料、i18n 调整等），重新取 `git rev-parse HEAD`、确认已 push，替换表单与本文件 §0/§1.2 的 SHA；保证 Vibe Lab 锁定 Commit、云端构建 Commit、截止前最后有效提交三者一致。
3. **AI 字段真实性确认**：AI IDE = Claude Code、主要 AI 模型 = `Claude Haiku/Opus`（或下拉中最接近的 Claude 预设；备选短写 `Claude Haiku/Sonnet` 19 字符）需用户按实际生产工具链确认；若 Codex CLI / Antigravity 等对本仓库有实质性代码参与，按页面单选口径改选最主要的 AI IDE 与模型（AI IDE 预设含 Codex CLI、Antigravity CLI）。
4. **特性标签勾选决策（R2）**：默认按仓库 `vibelab.yaml` 只勾「手柄」；是否增勾眼动/手势标签由用户按真机冒烟结果决定。
5. **队友**：如需署名，填 1–3 个名字（每个 ≤20 字符、不可重名）；否则留空。
6. **两处协议勾选与最终「提交审核」点击**：Vibe Lab《创作者平台用户协议》《隐私政策》必勾；Space Program 报名/提交的条款勾选与手机号由用户本人完成。PICO SSO 登录、验证码、若提交时强制实名/开发者认证均由用户操作。
7. **Space Program 侧**：用报名手机号在 `spaceprogram-cn.picoxr.com` 完成作品确认（仓库链接与作品名 `空间音乐 MusicSpace` 与本包一致、「是否均已提交 Vibe Lab」选是）；若尚未报名，先完成报名（组长姓名/手机/微信/邮箱/团队名/人数/赛道）。

### 4.2 风险与注意事项

- **R1 包名与云端构建硬要求（低风险，已自检）**：`io.github.boulea7.musicspace` 不是模板默认值、与团队矩阵 13 个兄弟应用包名不重复，首次提交后不可改。工程仅一个 Application module、根目录即 Gradle 根、release 不配置签名（云端统一签名，keystore 不入库）、Gradle wrapper 8.13 / AGP 8.13.2 / Kotlin 2.1.20 / compileSdk 35 / targetSdk 35 / minSdk 32 / Java 17 目标（云端 JDK17 兼容）、依赖仅公开 Maven（PICO Spatial SDK 来自 `artifact.bytedance.com/repository/Volcengine`）、不提交 `local.properties` 与密钥、构建不调用 Node；仓内 `tools/vibelab_check.py` 2026-12-05 实跑 **PASS 28 · WARN 1 · FAIL 0**（唯一 WARN 为已被 gitignore 的本机 `local.properties`，符合预期）；本地 release APK 32.64 MiB（< GitHub 100 MB 单文件限制与 checker 100 MiB 阈值）、arm64-v8a、zipalign -P 16 与 16 KB ELF 对齐通过。云端环境差异（依赖拉取、SDK 协议、Maven Central 限流——CI 首跑曾遇 429 重跑通过，见 kit 仓 `docs/PUBLISHED_REPOS.md`）仍可能报错，按 R6 回路处理。
- **R2 特性标签口径与真机验证缺口（最重要的内容口径风险）**：本包默认只勾 **手柄**，与仓库 `vibelab.yaml` `build.features` 的锁定口径、README「诚实未完成项」一致。原因：凝视高亮+裸手捏合全流程、手柄射线/扳机端到端、30 分钟六轮真机 soak、Gate A 真机音频延迟（SoundPool/AudioTrack 端到端，目标主观 ≥7/10）、Gate B USB MIDI 键盘枚举/力度/热插拔截至 2026-12-05 **尚未在 PICO Space Pro 真机执行**（`docs/SOAK_CHECKLIST.md` 为机主手册，Agent 不运行 adb；`AudioAssetsInstrumentedTest`、`MidiServiceInstrumentedTest` 已编译待设备跑）；已完成的是运行时接线、34 类 223 JVM 用例、28 帧 Roborazzi 回归、45 分钟确定性 soak、JDK21 离线 release 构建与官方 checker。眼动悬停+捏合是 PICO Spatial 设计组件/系统输入链承载的平台标准路径（应用内首启引导条与双语提示逐字写明「注视琴键会高亮，捏合…即可弹奏」，Manifest 无 EYE_TRACKING/HAND_TRACKING 权限、不读关节数据），审核员在真机上自然会用，且审核备注已写明手柄+键盘可完成全部流程，不影响审核体验。两个可选口径：
  - 保守（本包默认，推荐在来不及真机验收时使用）：只勾「手柄」；文案中眼动+捏合作为平台标准交互如实描述；真机矩阵通过后在「版本更新/信息修改」中补勾「视线追踪」「手势追踪」。
  - 积极（提交前若能在 Space Pro 上花约 15 分钟冒烟）：按 `docs/ROADSHOW.md` §2.2 的 14 步演示手册走「启动→引导条→注视高亮→捏合弹 C C G G A A G→跟练推进→节奏瀑布→八垫→Echo→统计窗回放→设置/法律」，确认眼动捏合与音频正常后，勾 **视线追踪 + 手势追踪 + 手柄**；「体感追踪」（全身/身体追踪）、Avatar、表情模拟、混合现实等与本应用无关，不要勾。
- **R3 物料非真机截图（已如实标注，合规）**：海报与 7 张详情图全部是仓内 Pillow 管线的原创合成：界面帧来自 Roborazzi/Robolectric 在 JVM 渲染的**真实 Compose 界面树**（与云端构建 APK 同一套 UI 代码），不是头显实拍；海报右下角与 detail-1 右下角有「真实 Compose JVM 渲染 · 非设备截图 / 非 mock」标注。全套 9 张上传图已逐张 Read 目检：无旧 IP 文字/形象、无近黑大面积底（黑色仅琴键/音符小面积）、无图片边界半截文字（detail-7 三帧为 contain 完整取景，灰色背板是合成底色）、无真实房间或他人隐私画面（无任何照片/人像）。若截止前完成真机 2560×1440 截图（演奏台/瀑布/鼓垫/Echo/统计窗/英文界面），可用 `tools/make_store_assets.py` 重生成并替换暂存件后再上传；替换时不得把 JVM 渲染帧改标为实拍。
- **R4 叙事编号与上传顺序（低风险，已核对）**：`store/detail-1.jpg`…`detail-7.jpg` 图内徽标正是 01…07、标题叙事从「弹响第一首曲子」到「选曲/完成/英文」；暂存目录用 `03`–`09` 前缀仅为保证表单多文件选择顺序（01 图标、02 海报、03=detail-1 … 09=detail-7）。上传时按暂存文件名顺序多选即可；若文件选择器不保留多选顺序，逐张按 `03→09` 顺序添加。
- **R5 表单与文档的小不一致（以 2026-12-05 实测页面为准）**：内容标签页面文案上限 5 个（官方发布指南写 10），本包按 5 个准备；队友/AI IDE「其他」自定义上限页面实测 20 字符（旧文档记 10），队友留空、AI 模型用 17 字符短写；作品图标页面必填且接受 jpg/png（旧文档写选填仅 jpg），本包 JPG 合规；AI 模型下拉是登录后动态数百项列表，自定义值可直接输入；协议链接文字与 URL 互换是站点笔误；内容标签下拉混入 4 个未翻译 `vibelab_server_vibe_app_tag_*` key，只选中文字典项或自定义。
- **R6 审核/构建失败回路**：Android Spatial 提交后先云端打包校验。若失败，作品详情页可看「拒绝原因」与构建日志；回到仓库修复 → 新 Commit → push → 表单填新 SHA 并把版本名称改为不同值（如 `1.0.1`）→ 重新提交。Space Program 截止 12-19 09:00，建议 12-15 前完成首次 Vibe Lab 提交以留返工窗口；云端若因 Maven 限流等环境问题失败，重跑/新 commit 即可（本仓 CI 曾遇 Maven Central 429，重跑通过）。
- **R7 合规与 IP（已脚本+逐图核查）**：全套四个粘贴文本已用脚本扫描任务点名的第三方 IP 词表（Kiroshi、ctOS、三体/智子/面壁者、Night City/2077、Hogwarts 等）与占位符，**零命中**。曲目中的《小星星》（法国传统民歌）、《欢乐颂》（贝多芬）、《致爱丽丝》开头动机（贝多芬）、《茉莉花》（中国传统民歌）、《康康》主题（奥芬巴赫）均为公有领域旋律的**事实性标题**，音符表全部为本项目按公开旋律自行编写的 MIT 编排，不使用任何第三方 MIDI/录音/现代编曲；2 首练习曲为原创。59 个 WAV 全部由 `tools/gen_instruments.py` 固定种子 20261204 加法合成，逐文件 SHA-256/时长/峰值台账在 `ASSET_CREDITS.md`，`--check` 可复现；Kenney CC0 鼓包仅为未下载候选，当前无任何第三方采样；无 GPL/LGPL/AGPL 依赖；图标/海报/版式为代码原创绘制，合成字体走系统 CJK 字体候选；许可与来源见 `LICENSE`（MIT, Copyright (c) 2026 Boulea7）、`THIRD_PARTY_NOTICES.md`、`INSTRUMENT_LICENSE_AUDIT.md`、`PRIVACY.md`（中英正式版）。参赛条款要求第三方素材授权列明来源，上述台账已满足。
- **R8 流程边界**：不要把联系邮箱/手机号/姓名写进仓库或本文件；不要在 musicspace-xr 仓库内改文件、提交或 push（本包只在 pico-space-pro-kit-claude 文档目录与 `_assets` 暂存目录落盘；当前 HEAD 已推送，无需为提交包再 push）；不要代点提交、不要配置 Deploy Key（公开仓不需要）；不要把 JVM 渲染图当作真机截图向审核员/赛事方陈述。本工作树中 `onepagers/dev-env.md` 的既有改动来自其他会话，本包未触碰、未做任何 git 提交。

---

## 5. 建议的填写顺序（给执行上传的人/Agent）

1. 浏览器打开 `https://developer-cn.picoxr.com/vibelab/myapp/create`（用户已登录 PICO SSO 的默认 Ego 实例 TaskSpace 2 可复用；若用新 Ego 实例需用户登录）。
2. 填 GitHub 地址 `https://github.com/Boulea7/musicspace-xr` → 等「仓库可见性」出现 → 选「公开」→ 填 40 位 Commit ID `15e7779e8316efea7207dd2adb86e39d6f3ec85b`（先按 §0 SHA，提交当天复核）。
3. 技术栈选 **Android Spatial**；内容类型选 **应用**；特性标签按 R2 决策勾（默认仅 **手柄**）；版本名称 `1.0`；粘贴 §1.2 版本说明（768 字符块）。
4. AI IDE 选 **Claude Code**；主要 AI 模型自定义 `Claude Haiku/Opus`（或搜索选最接近的 Claude 预设）；队友留空。
5. 作品名称 `空间音乐 MusicSpace`；一句话简介粘贴 76 字版本；作品简介粘贴 785 字版本（确认首行前缀）；内容标签选 `影音娱乐`、`教育学习` + 自定义 `空间钢琴`、`音乐练习`、`节奏鼓垫`（每个自定义词确认添加成功）。
6. 上传图标 `01`、海报 `02`、详情图 `03`–`09`（路径见 §2 暂存目录）；视频跳过。
7. 填联系邮箱（用户本人）；粘贴 §1.4 审核备注（931 字符块）；勾选两个协议复选框。
8. 全页对照本文件 §1 逐项复核字数与选项；可先「保存草稿」由用户检查，再**由用户本人点「提交审核」**。
9. 提交后到 `spaceprogram-cn.picoxr.com` 用报名手机号完成作品确认（仓库链接 `https://github.com/Boulea7/musicspace-xr`、作品名 `空间音乐 MusicSpace`、「是否均已提交 Vibe Lab」选是）；保存提交回执。
10. 若云端打包失败，按 R6 取日志修复并出新 Commit；若完成真机验收，按 R2/R3 补标签与真机截图后走「版本更新/信息修改」。

---

## 附：本包引用的关键文件

- 表单实测地图：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（2026-12-05，含截图索引与表单源码快照）
- 应用清单与文案源：`/Users/ln/Developer/Personal/musicspace-xr/vibelab.yaml`
- 应用说明与交互/构建事实：`/Users/ln/Developer/Personal/musicspace-xr/README.md`
- 路演与真机演示手册：`/Users/ln/Developer/Personal/musicspace-xr/docs/ROADSHOW.md`、`docs/SOAK_CHECKLIST.md`、`docs/SPEC.md`、`docs/KEY_MAPPING.md`
- 物料台账与再生命令：`/Users/ln/Developer/Personal/musicspace-xr/store/README.md`、`ASSET_CREDITS.md`、`THIRD_PARTY_NOTICES.md`、`INSTRUMENT_LICENSE_AUDIT.md`、`PRIVACY.md`
- 工程配置与权限：`/Users/ln/Developer/Personal/musicspace-xr/app/build.gradle.kts`、`app/src/main/AndroidManifest.xml`、`app/src/main/res/values/strings.xml`、`gradle/wrapper/gradle-wrapper.properties`
- 交互文案与输入链：`app/src/main/kotlin/io/github/boulea7/musicspace/i18n/MusicStrings.kt`、`ui/piano/PianoKeyboard.kt`、`app/input/PhysicalKeyMap.kt`、`app/input/ControllerTriggerBridge.kt`、`midi/MidiController.kt`、`spatial/SpatialHapticFeedback.kt`
- 规则与自检：`/Users/ln/Developer/Personal/musicspace-xr/tools/vibelab_check.py`、`tools/vibelab_rules.json`、`tools/make_store_assets.py`、`tools/make_app_icons.py`、`tools/gen_instruments.py`
- 矩阵内上游规格与发布登记：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/clones/musicspace-SPEC.md`、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md`
- 合规暂存素材：`/Users/ln/Developer/Personal/_assets/vibelab/musicspace-xr/`（`01`–`09` 共 9 个文件，与仓库 `store/` 源文件逐字节一致，`cmp` 已验证）
