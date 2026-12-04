# Vibe Lab 提交包 · 云息 Cloudbreath（cloudbreath-xr）

> 用途：PICO Vibe Lab「发布新作品」表单（`https://developer-cn.picoxr.com/vibelab/myapp/create`）逐字段填写底稿，同时对应 PICO Space Program 2026 的作品关联要求（作品简介首行前缀）。
> 准备时间：2026-12-05 02:35（CST）。字段规格以 2026-12-05 凌晨对登录态表单的实测地图为准：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（若 `/tmp` 被清理，本文件第 2 节已固化全部字段限制）。
> 数据来源仓库：`/Users/ln/Developer/Personal/cloudbreath-xr`（公开仓 `https://github.com/Boulea7/cloudbreath-xr`）。本包撰写过程**未修改该仓库任何文件**（仅运行只读校验器与图片检查）；上传用素材副本放在仓库外 `/Users/ln/Developer/Personal/_assets/vibelab/cloudbreath-xr/`。
> 同项目完整申报稿（Space Program 报名表 + 金陀螺奖 + 路演手册索引）见 `../cloudbreath-xr.md`。注意：那份稿子写于 2026-12-04 13:15，其中登记的 Commit `ece59be…` 与旧素材体积已过时；**Vibe Lab 字段、SHA、素材尺寸体积一律以本文件（2026-12-05 实测）为准**。

---

## 1. 仓库与版本事实（2026-12-05 实测）

| 事实 | 值 | 核验方式 / 来源 |
| --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/cloudbreath-xr` | `git remote get-url origin`；`gh repo view` 返回 `visibility: PUBLIC` |
| 仓库可见性（表单选项） | **公开** | `gh repo view Boulea7/cloudbreath-xr --json visibility` → `PUBLIC`；`pushedAt 2026-12-04T11:22:19Z` |
| 分支 | `main` | `git branch --show-current` |
| 当前 HEAD（40 位 Commit ID） | `a132f5a639aa9db0c70f3a9a628ecb49bf0b5d9e` | `git rev-parse HEAD`；提交 `fix: untruncated large-text journal frame, no placeholders in the store listing, refresh README test counts`（2026-12-04 19:22:06 +0800） |
| 远端同步 | 本地 HEAD = `origin/main` = `ls-remote origin main` = `a132f5a6…b5d9e`，**该 Commit 已推送** | `git rev-parse origin/main`、`git ls-remote origin main` |
| 工作树 | 干净（`git status --porcelain` 无输出；运行 `tools/vibelab_check.py` 后复查仍干净） | git |
| 包名 applicationId（首次提交后不可改） | `io.github.boulea7.cloudbreath` | `app/build.gradle.kts:12`，`namespace` 同值；非模板默认值，校验器 PASS |
| 版本名称 / versionCode | `0.1.0` / `1`（versionCode 由 Vibe Lab 平台覆写，创作者填的版本名仅展示） | `app/build.gradle.kts:17-18`；CONSOLE_MAP §1.4 |
| 技术栈 | **Android Spatial**（Kotlin 2.1.20 + Jetpack Compose + PICO Spatial SDK `com.pico.spatial:bom:6.3.4` Spatial Compose） | `gradle/libs.versions.toml`；`vibelab.yaml` `build.tech_stack: android_spatial` |
| 构建口径 | Gradle 8.13 wrapper、AGP 8.13.2、CI Temurin JDK 17；compile/targetSdk 35、minSdk 32；仅 `arm64-v8a`；默认 release 不挂签名（产出 unsigned APK，平台统一签名）；无 keystore/`local.properties`/密钥入仓（`git ls-files` 扫描为空）；仓库源仅 google/mavenCentral/gradlePluginPortal 与公开 Maven `artifact.bytedance.com/repository/Volcengine`，无 mavenLocal | `gradle/wrapper/gradle-wrapper.properties`、`app/build.gradle.kts`、`settings.gradle.kts`、`.github/workflows/ci.yml` |
| 权限 / 联网 | `AndroidManifest.xml` 无任何 `uses-permission`（无 INTERNET）；无统计/广告/崩溃 SDK | `grep uses-permission` 无命中；`README.md` 隐私节；`PRIVACY.md` |
| AI IDE（表单单选） | **Claude Code** | `vibelab.yaml` `build.ai_tool: "Claude Code"`（文件头要求按真实生产工具链填写）；本包即由 Claude Code 工作流产出。仓库内 `Codex` 字样仅出现在规则枚举文档中，不是本仓工具链声明 |
| 主要 AI 模型（表单单选/自定义 ≤20 字符） | 推荐自定义 **`Claude Haiku/Opus`**（17 字符）；或在登录后的下拉搜索 `Claude` 选实际预设（接口需登录，未取到预设列表） | `vibelab.yaml` `build.ai_model: "Claude（haiku 与 opus 混合）"`（23 字符，**超过网页自定义 20 字符上限，不能原样粘贴**）；团队口径：Haiku 主力扇出、Opus 用于关键步骤 |
| 队友（选填，最多 3 人，每个 ≤20 字符） | **留空**（`vibelab.yaml` `teammates: []`，个人开源作品 Boulea7） | `vibelab.yaml:76`；若用户有队友由本人在表单添加 |
| 内容类型 | **应用**（非游戏） | `vibelab.yaml` `category: application` |
| 特性标签（多选至少 1 项） | 必选 **`手柄`**；`视线追踪`/`手势追踪` 为可选追加（见 §5 风险 R3） | `vibelab.yaml` `build.features: [controller_support]` 及注释 |
| 联系邮箱 | **留空，待用户本人填写**（无红星但平台通知依赖它，≤50 字符邮箱格式） | CONSOLE_MAP §1.3；`vibelab.yaml:56` 仍为注释占位 |
| 视频 | 不填（仓库无 mp4/mov/webm，`vibelab.yaml` `videos: []`；视频选填） | 全仓 find |

---

## 2. Vibe Lab 新建作品表单 · 字段总表

表单为单页长表单，右侧锚点：目标发布地区 / 作品基本信息 / 素材物料 / 其他信息 / 提交须知。下列「内容」列即填写值；长文案的可粘贴全文在 §3。字数均用 `/tmp/lamp-assets-venv/bin/python -I` 以 `len()` 实测（文本均为 BMP 字符，Python 长度与浏览器 JS 字符串长度一致）。

| # | 表单字段（必填） | 填写内容 | 字数 / 规格自检 | 来源文件 |
| --- | --- | --- | --- | --- |
| 1 | 目标发布地区 | 中国大陆地区（页面固定，不可选） | — | CONSOLE_MAP §1.3 |
| 2 | GitHub 仓库地址（必填，发布后不可改） | `https://github.com/Boulea7/cloudbreath-xr` | 41 字符；格式 `https://github.com/{用户}/{仓库}` | `git remote get-url origin`；`vibelab.yaml:61` |
| 3 | 仓库可见性（输入合法地址后出现） | **公开** | 仓库实测 PUBLIC；若改选私有须本人完成 Deploy Key | `gh repo view`；CONSOLE_MAP §1.3/§1.4 |
| 4 | GitHub Commit ID（必填，40 位十六进制） | `a132f5a639aa9db0c70f3a9a628ecb49bf0b5d9e` | 40 位 hex ✓；已推送；**提交当天须按 §5 R1 复核更新** | `git rev-parse HEAD`（2026-12-05 02:33） |
| 5 | 技术栈（必填单选） | **Android Spatial** | 页面选项原值；「其他」手填 ≤20 字符，不需要 | CONSOLE_MAP §1.3 选项；`vibelab.yaml:66` |
| 6 | 内容类型（必填单选） | **应用** | 选项：应用 / 游戏 | `vibelab.yaml:40` |
| 7 | 特性标签（必填多选，≥1） | 勾选 **`手柄`**；真机确认眼动+捏合后可加 `视线追踪`、`手势追踪`（见 R3） | 至少 1 项 ✓；不可与「不支持上述任何特性」同选 | `vibelab.yaml:74-75` |
| 8 | 版本名称（必填 ≤50 字符） | `0.1.0` | 5 字符 ✓；示例 V1.0.0 格式；平台只作展示 | `app/build.gradle.kts:18`；`vibelab.yaml:53` |
| 9 | 版本说明（必填 ≤1000 字符） | 见 **§3-F1**（v0.1.0 功能与交互说明） | **525 字符** ✓ | 据 `vibelab.yaml:54-55` notes 与 README 事实重写精简 |
| 10 | AI IDE（必填单选） | **Claude Code** | 页面预设项原值（截图 `05-dropdown-aiide.png`） | `vibelab.yaml:68` |
| 11 | 主要 AI 模型（必填，可搜索/自定义 ≤20） | 自定义输入 **`Claude Haiku/Opus`**；或下拉搜 `Claude` 选预设 | 17 字符 ✓（≤20） | `vibelab.yaml:70`（原 23 字符值超限，见 R4） |
| 12 | 队友（选填） | 不填 | 最多 3 人、每名 ≤20 字符、不可重名 | `vibelab.yaml:76` |
| 13 | 作品名称（必填 ≤50 字符） | `云息 Cloudbreath` | 14 字符 ✓；须与 Space Program 官网提交的作品名完全一致 | `vibelab.yaml:22`；`app` 内中英名 |
| 14 | 一句话简介（必填 ≤80 字符） | 见 **§3-F2**（推荐含眼动+捏合路径的版本，53 字符） | **53 字符** ✓（备选 yaml slogan 39 字符） | 新拟；`vibelab.yaml:24` |
| 15 | 作品简介（必填富文本 ≤1000 字符，首行必须是参赛前缀） | 见 **§3-F3**（首行 `【PICO Space Program 参赛作品】`） | **742 字符**（含 6 个换行；纯文本 736）✓ | 据 `vibelab.yaml:28-35` description 微调 |
| 16 | 内容标签（必填，最多 5 个、每个 ≤10 字符） | 字典选 **`实用工具`**；自定义加 **`呼吸练习`**、**`放松助眠`**、**`习惯打卡`**（共 4 个） | 每个 4 字符 ✓；总数 4 ≤ 5 | 页面字典（CONSOLE_MAP §1.3）；前端 i18n 原文 `contentTagsLimit`「最多选择 5 个标签，单个标签不超过 10 个字符」、`contentTagsHint`「请选择或自定义符合作品内容的标签」（`/tmp/claude-takeover/vibelab/_vl_js/starling_zh.json`）；旧稿建议同口径 |
| 17 | 作品图标（必填，jpg/jpeg/png，1:1，1024×1024，≤4MB） | 上传 `…/_assets/vibelab/cloudbreath-xr/01-icon-1024x1024.jpg` | 1024×1024，49,301 B（48 KiB）✓ | 源 `store/icon-1024.jpg`（`tools/make_icon.py` 生成） |
| 18 | 宣传海报（必填，仅横版，16:9 2560×1440，≤5MB） | 上传 `…/02-poster-2560x1440.jpg` | 2560×1440，295,132 B（288 KiB）✓ | 源 `store/poster-2560x1440.jpg` |
| 19 | 详情页视频（选填，最多 3 组；mp4 ≤500MB + 2560×1440 封面） | 不上传（仓库无视频） | — | `vibelab.yaml:50` |
| 20 | 详情页截图（必填 1–7 张，2560×1440，单张 ≤5MB） | 按文件名序号选 **7 张**：`03-detail-1-2560x1440.jpg`（交叉评审增强标注版）→ `03-detail-2`…`03-detail-6-2560x1440.jpg` → `03-detail-7-eyehand-multiwindow-2560x1440.jpg`（评审新增眼手+双窗口总览） | 均 2560×1440，206,561–358,241 B（201.7–349.8 KiB，≤0.35 MiB）✓ | 底图源 `store/detail-1.jpg`…`detail-6.jpg`；第 7 张由 `store/screens/real-stage-ready-zh.png` + `real-journal-companion-zh.png` 合成；增强脚本见 §4.5 |
| 21 | 联系邮箱（无星号但务必有效，≤50） | **【待用户本人填写】** | — | CONSOLE_MAP §1.3 第 73 行 |
| 22 | 审核备注（选填 ≤1000 字符，写给审核员） | 见 **§3-F4**（显式 5 步「3 分钟速验路线」、无伴侣/网络/账号、构建与测试口径、标注素材披露） | **754 字符** ✓ | 新拟并经交叉评审改写；事实据 README/ROADSHOW/vibelab.yaml 与源码交互字符串 |
| 23 | 提交须知复选框 | 由用户本人阅读后勾选「同意发布至 Vibe Lab 并遵守两份协议」 | 必勾 | CONSOLE_MAP §1.5；页面两个协议链接互换是站点笔误 |

---

## 3. 可直接粘贴的长文案（字数已用 Python 实测）

### F1 · 版本说明（表单字段 9，上限 1000；实测 525 字符）

```text
云息 Cloudbreath v0.1.0 首个参赛版本，为 PICO Space Pro（PICO OS 6）原生打造的完全离线空间呼吸练习应用（Kotlin + PICO Spatial Compose，MIT 开源）。
- 呼吸舞台：原创柔白云团随 4-7-8（吸4屏7呼8）、方块（4-4-4-4）、共振（约5.5次/分）三种节律逐毫秒缩放明暗，配相位文字与倒计时；3/5/10/15/20 分钟五档时长。
- 五个无语音练习序列（睡前放松8分、快速重置6分、深度睡眠15分、考前镇定5分、专注准备5分）自动切换节律，舞台显示序列进度。
- 交互：注视云团悬停后捏合即可开始/暂停/继续，也支持手柄扳机、屏幕按钮与键盘 Space/Enter、1/2/3、C、S、Esc；暂停冻结、结束二次确认。
- 声音与记录：雨/森林鸟鸣/风三套 CC0 音景可独立混音，另有相位钟声与完成轻音；完成自动打卡，独立打卡日历窗含近7天趋势、五档月历、连续天数与累计统计，顶部实时伴侣条可跨窗暂停/继续。
- 无障碍与隐私：中英双语即时切换、三档字号、减少透明度/动效、触觉与提示音开关，可点区域≥60dp；零权限、无账号、无网络、无数据收集，记录仅存本机。
```

### F2 · 一句话简介（表单字段 14，上限 80；推荐版实测 53 字符）

```text
注视云团、捏合开始：跟着柔云练习 4-7-8 等三种呼吸节律，CC0 音景混音、打卡日历，完全离线无账号。
```

备选（仓库 `vibelab.yaml` 既有 slogan，39 字符，偏品牌陈述、不含操作路径；走 PICO CLI 时用它）：

```text
跟着云的胀缩完成一次呼吸：三种经典节律、离线音景与自动打卡，完全离线、无账号。
```

### F3 · 作品简介（表单字段 15，上限 1000；实测 742 字符；**首行前缀一字不能改**）

```text
【PICO Space Program 参赛作品】
戴上 PICO Space Pro，一朵柔软的云会随呼吸缓缓胀缩：视线注视云团、捏合开始，跟着「吸气 / 屏息 / 呼气」文字与倒计时，用 3、5、10、15 或 20 分钟完成一次放松；结束自动打卡，连续天数、月历与近 7 天趋势只保存在本机。云息完全离线、无账号、不收集数据、不申请任何权限。
- 原创 Canvas 云团按 4-7-8（吸4屏7呼8）、方块 4-4-4-4、共振约 5.5 次/分逐毫秒缩放；五个无语音序列（睡前放松 8 分、快速重置 6 分、深度睡眠 15 分、考前镇定 5 分、专注准备 5 分）自动换节律并显示「序列 i/n」
- 注视云团捏合或点「开始」，等价支持手柄扳机、Space / Enter 与数字键 1 / 2 / 3；暂停冻结、结束二次确认
- 三套 CC0 音景（雨/森林鸟鸣/风）独立混音，另有相位钟声与完成轻音；完成自动打卡，独立第二窗口含趋势柱、五档月历、四指标与最近记录，伴侣条可跨窗暂停/继续
- 白色液态玻璃主题，支持减少透明度、三档字号、减少动效、关闭触觉/提示音；可点区域 ≥60dp；18 张真实 Compose 渲染截图与 6 张 2560×1440 详情图随仓
温馨提示：云息是日常放松与呼吸练习工具，不是医疗设备，不提供诊断或治疗建议，不能替代专业医疗帮助；练习中如出现头晕、胸闷或其他不适请立即停止。开源作者 Boulea7；代码 MIT：https://github.com/Boulea7/cloudbreath-xr ；隐私政策：https://github.com/Boulea7/cloudbreath-xr/blob/main/PRIVACY.md
```

粘贴提示：富文本编辑器支持 H1–H3/加粗/列表/链接/代码块；上面的 `- ` 行粘贴后可用编辑器列表按钮转为列表，或直接保留纯文本（限制按字符计，742 < 1000）。两个 URL 可选中后点「链接」按钮或直接粘贴自动识别。

### F4 · 审核备注（表单字段 22，上限 1000；交叉评审改写后实测 754 字符）

```text
审核员您好，云息 Cloudbreath 是 PICO Space Pro / PICO OS 6 上的完全离线空间呼吸练习应用（Android Spatial，Kotlin + PICO Spatial Compose，MIT 开源，提交 Commit 与仓库 main 头一致）。
3 分钟速验路线（全程无需网络、账号或电脑伴侣）：① 头显启动「云息」，在主窗口左侧选节律（默认共振；可选 4-7-8、方块）或顶部五个练习序列之一，时长选 3/5/10/15/20 分钟；② 视线注视中央柔白云团，出现悬停高亮后捏合（也可用手柄射线扣扳机、点蓝色「开始」按钮或按 Space），云团随「吸气/屏息/呼气」文字与倒计时逐毫秒缩放，再次捏合或按 Space 暂停/继续；③ 点顶部「打卡日历」或按 C 打开第二窗口：近 7 天趋势、五档月历、连续天数与累计统计实时更新，顶部伴侣条镜像同一练习相位并可直接暂停/继续；④ 点「设置」或按 S 切换 English、三档字号与三通道音景音量；⑤ 点「结束」并在「结束本次练习？」确认框确认，立即弹出完成面板并自动打卡，不必等满所选时长。
应用不声明任何权限（无 INTERNET），不联网、无账号、无统计或广告 SDK，三套音景与提示音均为随包 CC0 素材；APK 由平台按本 Commit 云端构建并统一签名。仓库本地 ./gradlew assembleRelease 可构建，163 个 JVM 与截图测试全部通过；详情图由同一套真实 Compose 树经 JVM 渲染合成，首图与第 7 张的注视环和步骤标注是后期叠加的说明层，不是真机实拍。若注视捏合受佩戴、瞳距或环境光影响，手柄射线与键盘可完成全部操作。云息是日常放松与呼吸练习工具，不是医疗设备。
```

---

## 4. 素材清单与视觉核验

### 4.1 上传用文件（已暂存到仓库外目录，尺寸/体积 2026-12-05 用 `/tmp/lamp-assets-venv/bin/python -I` + Pillow 13.0.0 实测）

暂存目录：`/Users/ln/Developer/Personal/_assets/vibelab/cloudbreath-xr/`（交叉评审后共 **9 个上传图片**：图标 1 + 海报 1 + 详情截图 7；另有生成脚本 `_build_review_assets.py`）。其中图标、海报、详情 2–6 共 **7 个文件与仓库 `store/` 源文件逐字节相同**；`03-detail-1` 是在原 canonical 合成图上叠加眼手标注的**评审增强重导出**（底图不变），`03-detail-7-eyehand-multiwindow-…` 是评审新增的双窗口总览合成。仓库内素材本就全部合规，原始 6 张详情无需缩放、补边或转码；增强图同样精确 2560×1440、JPEG ≤5MB。

| 表单项 | 仓库源路径（`/Users/ln/Developer/Personal/cloudbreath-xr/` 下） | 上传暂存路径 | 尺寸 | 体积（字节 / KiB） | 平台规格 | 结论 |
| --- | --- | --- | --- | --- | --- | --- |
| 作品图标 | `store/icon-1024.jpg` | `/Users/ln/Developer/Personal/_assets/vibelab/cloudbreath-xr/01-icon-1024x1024.jpg` | 1024×1024 RGB | 49,301 / 48.1 | 1:1 1024×1024，jpg/png ≤4MB | PASS |
| 横版海报 | `store/poster-2560x1440.jpg` | `…/02-poster-2560x1440.jpg` | 2560×1440 RGB | 295,132 / 288.2 | 16:9 2560×1440，≤5MB | PASS |
| 详情图 1 呼吸舞台（眼手标注增强版） | `store/detail-1.jpg`（同一合成底图） | `…/03-detail-1-2560x1440.jpg` | 2560×1440 | 319,106 / 311.6 | 2560×1440，≤5MB | PASS（叠加注视环+①②标注，见 §4.2/§4.5） |
| 详情图 2 音景混音 | `store/detail-2.jpg` | `…/03-detail-2-2560x1440.jpg` | 2560×1440 | 206,561 / 201.7 | 同上 | PASS |
| 详情图 3 打卡日历 | `store/detail-3.jpg` | `…/03-detail-3-2560x1440.jpg` | 2560×1440 | 232,767 / 227.3 | 同上 | PASS |
| 详情图 4 完成闭环 | `store/detail-4.jpg` | `…/03-detail-4-2560x1440.jpg` | 2560×1440 | 272,093 / 265.7 | 同上 | PASS |
| 详情图 5 无障碍设置 | `store/detail-5.jpg` | `…/03-detail-5-2560x1440.jpg` | 2560×1440 | 242,486 / 236.8 | 同上 | PASS |
| 详情图 6 日历伴侣条 | `store/detail-6.jpg` | `…/03-detail-6-2560x1440.jpg` | 2560×1440 | 302,518 / 295.4 | 同上 | PASS |
| 详情图 7 眼手交互+双窗口总览（交叉评审新增） | `store/screens/real-stage-ready-zh.png` + `real-journal-companion-zh.png` | `…/03-detail-7-eyehand-multiwindow-2560x1440.jpg` | 2560×1440 | 358,241 / 349.8 | 2560×1440，≤5MB | PASS（评审脚本 `_build_review_assets.py` 合成，见 §4.5） |

上传详情截图时在多文件选择框中按文件名顺序 `03-detail-1` → `03-detail-2` → … → `03-detail-6` → `03-detail-7-eyehand-multiwindow` 依次选择（可在文件框中按名称排序后 Ctrl/⌘ 点选或全选 7 张），保证叙事顺序为：**眼手交互呼吸舞台（标注版）** → 音景混音 → 打卡日历 → 完成闭环 → 无障碍 → 伴侣条 → **眼手+双窗口总览**。前 6 张与 `tools/make_poster.py` 的 DETAIL1–6 文案映射、`store/README.md` 第 78–83/229–251 行一致（原已用带文件名标签的联系表 `/tmp/cloudbreath-contact-sheet.jpg` 逐张核对）；第 1 张标注层与第 7 张总览由评审脚本 `_build_review_assets.py` 生成，2026-12-05 03:12 已 Read 全尺寸复验布局与文字。

### 4.2 逐张人工看图核验（Read 全尺寸查看 9 张上传图 + 原联系表；评审增强的 2 张已二次复验）

核验口径：无旧第三方 IP 文字、无近黑大面积底、无半截文字、无真实房间/他人隐私画面。结论：

- **图标**：品牌蓝玻璃圆角卡片 + 居中发光柔白云团（与应用内 `CloudbreathIcons.CloudBrand` 同一条贝塞尔路径），浅蓝渐变底；无文字、无 IP、无黑底。
- **海报**：浅暖奶白/云蓝渐变底，左侧「PICO SPATIAL COMPOSE · CLOUDBREATH」徽章、作品名「云息 Cloudbreath」、功能要点与四枚标签、底部 `github.com/Boulea7/cloudbreath-xr · Offline spatial breathing · PICO Space Program`；右侧为真实 Compose 主界面合成框，所有文字完整无裁切；无第三方 IP 名。
- **detail-1 舞台（评审增强标注版）**：标题「空间呼吸舞台 · 三种节律与 CC0 音景混音」完整；界面显示五序列卡、4-7-8 选中、吸气倒计时 2、剩余 04:58、第 1 个周期、暂停/结束按钮，文字均完整。评审在云团核心叠加蓝色注视环（光环+准星刻度+中心注视点）与两枚编号胶囊标注：「1 视线注视云团 · 悬停高亮」（位于舞台右上空白区，与「打卡日历/EN/设置」按钮留有余量、不重叠）、「2 捏合手指 / 手柄扳机即开始 · 暂停」（位于云团下方与「吸气 2」之间的空白带），各带引导线连到注视环；标注层不遮挡任何界面文字，底图与原 `store/detail-1.jpg` 同一像素合成。
- **detail-2 音景**：设置子窗口雨 45% / 森林鸟鸣 60% / 风 35% 三通道开关与滑块完整，左侧四条说明完整。
- **detail-3 日历**：四指标 12/137/22/4、近 7 天趋势、2026 年 12 月六周日历（1–4 日打卡对勾）完整；「最近记录」标题完整。日历内数字为截图测试夹具的种子演示数据，不是真实用户数据。
- **detail-4 完成闭环**：模态「本次练习完成 / 4-7-8 呼吸 · 5 分钟 / 3 连续天数 / 13 累计分钟 / 3 本月打卡 / 再来一次 / 查看打卡日历 / 返回」与底部医疗提示完整；背景遮罩为浅暖灰而非近黑。
- **detail-5 无障碍**：语言（简体中文/English）、减少透明度、字号（标准/大/特大，选中「大」）、减少动效、触觉反馈、重新查看首次引导、相位提示音与音量 35% 完整；左侧四条说明完整。
- **detail-6 伴侣条**：日历窗顶部伴侣条「云点 吸气 2 秒 + 相位进度 + 蓝色暂停按钮」、日历与「最近记录」首条 `12月4日 / 4-7-8 呼吸 · 5 分钟 / 自然完成` 完整；底部第二条记录按设计做柔和渐隐（`store/README.md:204` 明确「next row under the soft bottom fade」），无可见半截文字。
- **detail-7 眼手+双窗口总览（评审新增）**：标题「眼手交互 · 双窗口空间协同 / Gaze + pinch · two spatial windows sharing one controller」完整。左侧主窗口用 READY 真实帧：默认选中「共振呼吸」（与 F4「默认共振」、`BreathPatterns.kt` `DEFAULT = RESONANT` 一致）、5 分钟档、应用内自带提示「注视云团捏合开始，也可以点『开始』」与蓝色「▶ 开始」按钮，云团上叠加同款注视环；右侧为日历第二窗口真实帧，顶部伴侣条（吸气 2 秒+进度+暂停钮）、四指标 12/137/22/4、近 7 天趋势、2026 年 12 月六周日历、最近记录首条均完整。两窗之间是「同一 Controller / 相位同步 · 跨窗暂停」同步桥（循环箭头图标+连线），窗下蓝色标签分别标注 `主窗口 · 呼吸舞台（1120×680）` 与 `第二窗口 · 打卡日历 + 伴侣条（760×980）`；底部三步图例「1 视线注视云团，悬停高亮 / 2 捏合 / 手柄扳机 / Space 开始暂停 / 3 日历第二窗口：趋势月历、伴侣条跨窗控制」。经脚本几何复测（Pillow + 随仓 Noto Sans SC 字体度量，按 `_build_review_assets.py` 同一布局计算）标签居中于各窗、右标签胶囊右缘 **2446 < 2560**（距画布右缘 114 px），底部三步图例与两枚编号胶囊的文字宽度均小于可用区，无重叠、无裁切。真实性口径补充：本图是能力总览合成，左窗 READY 待机帧（含应用自带「注视云团捏合开始」提示与默认共振选中态）与右窗练习中伴侣条帧来自两次独立的 JVM 渲染、**不是同一时刻的截屏**；应用真实行为是会话开始后日历窗顶部伴侣条才出现并与主窗共享同一 `controller.frame`、可跨窗暂停/继续（`JournalWindow.kt` 中伴侣条 `companion?.let` 无会话不渲染）。审核员按 F4 路线先在步骤②开始练习、再在步骤③打开日历，实际看到的即两窗同为练习中、相位一致的状态。
- 全部素材为原创矢量/Pillow 绘制 + Roborazzi/Robolectric 在 JVM 上渲染的**真实 Compose 界面**（与真机同一套 Compose 树、颜色令牌、圆角与文案），不含任何实拍房间、人物或隐私画面；海报字体为随仓 OFL Noto Sans SC。

### 4.3 补充素材（本表单不上传，留作 Space Program / 复核 / 后续替换）

- `store/square-poster-1024.jpg`：1024×1024，51,430 B——Space Program 规则 PDF 提到 1:1 方海报，但 Vibe Lab 现行表单只有横版海报入口（CONSOLE_MAP §1.3/§2.4）。
- `store/screens/real-*.png` 共 18 张真实 Compose 渲染源图（2026-12-04 19:21 重新录制）：宽幅舞台/完成/引导/暂停/序列/英文/特大字号 9 张为 2240×1360（1.647:1，非 2560×1440）；日历/空日历/伴侣条/日下钻 6 张为 1520×1960 或 1520×2320（竖幅）；设置 3 张为 720×1360/720×1660。它们是 detail 合成图的来源，**不是真机截屏**（仓库无 `docs/screenshots/` 真机补拍目录）。若要把某张原始帧直接作为详情图，需先用等比缩放 + 浅色/品牌色补边到 2560×1440（禁止黑边）或走 `tools/make_poster.py` 合成管线。
- 视频：仓库当前无任何 MP4/MOV/WebM；如录制 1–3 分钟真机演示（分镜见 `docs/ROADSHOW.md` §1），需导出 mp4（1080p/1440p，≤500MB）并配 2560×1440 封面（≤5MB）后才可填视频字段。

### 4.4 仓库自检结果（2026-12-05 02:32 运行）

`cd /Users/ln/Developer/Personal/cloudbreath-xr && /tmp/lamp-assets-venv/bin/python -I tools/vibelab_check.py` → **汇总: PASS 25 · WARN 0 · FAIL 0，退出码 0**。覆盖：ABI 仅 arm64-v8a、`useLegacyPackaging` 对齐、applicationId 非模板默认、vibelab.yaml Schema/枚举/长度、8 张物料尺寸体积、方海报、参赛前缀、占位符残留、AI 字段、已有 APK 25.52 MiB < 100 MiB、`zipalign -c -P 16` 通过、原生库 16KB ELF `p_align ≥ 0x4000`。

### 4.5 交叉评审素材增强（2026-12-05 03:12，审核员/评委视角）

交叉评审发现原 6 张详情图叙事完整，但**没有任何一张让审核员/评委一眼看到本应用的招牌眼手路径**（注视云团→悬停高亮→捏合），也没有单帧呈现两个空间窗口同屏（多窗口能力此前只靠 detail-2/3/6 的分窗截图与标题文字表达）。据此在**仓库外暂存目录**做了两项增强，未改动 cloudbreath-xr 仓库任何文件：

- 生成脚本（可复跑、复用仓库 `tools/make_poster.py` 的调色板/字体/玻璃框函数与随仓 OFL Noto Sans SC）：`/Users/ln/Developer/Personal/_assets/vibelab/cloudbreath-xr/_build_review_assets.py`；运行：`/tmp/lamp-assets-venv/bin/python -I /Users/ln/Developer/Personal/_assets/vibelab/cloudbreath-xr/_build_review_assets.py`。
- 重导出 `03-detail-1-2560x1440.jpg`（319,106 B）：与原 `store/detail-1.jpg` 完全相同的 `make_detail_wide` 合成底图（同一 `real-stage-inhale-zh.png`、同一标题），仅叠加注视环与①②标注。
- 新增 `03-detail-7-eyehand-multiwindow-2560x1440.jpg`（358,241 B）：由 `real-stage-ready-zh.png`（READY 帧自带应用内「注视云团捏合开始」提示与默认共振选中态）与 `real-journal-companion-zh.png` 两张真实 Compose 渲染帧合成双窗口总览。
- 真实性边界：叠加层是与既有标题/要点卡同性质的**营销标注**（注视环/编号胶囊/同步桥/图例），底层 100% 是真实 Compose 树的 JVM 渲染，不是头显实拍、未伪造手势/眼动硬件画面；F4 审核备注已向审核员明示「首图与第 7 张的注视环和步骤标注是后期叠加的说明层，不是真机实拍」。
- 影响面：网页表单详情截图由 6 张增至 **7 张（达上限 1–7 的上限）**；仓库 `vibelab.yaml` 的 CLI 路线 `detail_images` 仍为原 6 张 canonical 图，`tools/vibelab_check.py` 与仓库自检结论不受影响；若后续真机补拍，可按 §5 第 7 项替换。

---

## 5. 待用户本人补 / 确认的项

1. **联系邮箱（字段 21）**：本包一律留空。请填入本人有效邮箱（≤50 字符），用于审核结果与平台通知；该邮箱属于个人信息，不写入本稿。
2. **提交当天复核 Commit ID（字段 4）**：本包 SHA `a132f5a6…b5d9e` 是 2026-12-05 02:33 的 main 头且已推送。正式点提交前，在 `/Users/ln/Developer/Personal/cloudbreath-xr` 执行 `git rev-parse HEAD`：若期间有新提交，改用新的 40 位 SHA 并确认 `git ls-remote origin main` 一致；若新提交改动了 `store/` 素材，需重新运行素材检查并刷新 `_assets/vibelab/cloudbreath-xr/` 暂存副本。
3. **登录与提交动作**：用已登录 PICO SSO 的浏览器（实测默认 Ego 实例 TaskSpace id=2 已登录）打开新建表单；逐项粘贴 §2/§3 内容、上传 §4.1 的 **9 个文件**（图标 1 + 横版海报 1 + 详情截图 7）；联系邮箱填好；由用户本人阅读并勾选提交须知复选框、点击「提交审核」（本任务未点击任何提交/保存按钮，未产生草稿）。
4. **Space Program 侧关联（截止同为 2026-12-19 09:00 北京时间）**：官网 `https://spaceprogram-cn.picoxr.com/` 的作品提交表需用**报名时的 11 位手机号**匹配报名记录，作品名填 `云息 Cloudbreath`、GitHub 链接填同一仓库 URL，并确认「是否均已提交 Vibe Lab」选是；是否已报名需用户用报名手机号自查（站点无登录态，CONSOLE_MAP §2.1/§3）。报名所需组长姓名、手机号、微信、邮箱、团队人数等由用户本人填写，不在本包范围。
5. **特性标签追加（可选，需真机证据）**：若用户已在 PICO Space Pro 上实测「视线注视云团悬停 + 捏合」主路径可用（本应用通过 PICO 系统眼手输入链 + `spatialHoverEffect()`/标准 `clickable` 接收，代码不调用专属眼动 API、不申请眼动/手势权限），可在「手柄」之外加勾 `视线追踪`、`手势追踪`；若尚未真机验证，保持只勾 `手柄`（手柄射线扳机可完成全部操作，是已在代码与 JVM 测试中覆盖的兜底路径）。
6. **队友（可选）**：如有队友，由用户在表单「队友」处添加纯文本姓名（最多 3 人、每个 ≤20 字符、不重名）；`vibelab.yaml` 当前为空。
7. **真机素材/视频（可选增强）**：若 12.4–12.18 北京/上海/广州真机调试期间补拍 2560×1440 截图或演示视频，可替换/追加详情图与视频字段；替换后需重新过尺寸体积与内容核验。

---

## 6. 风险与注意事项

- **R1 Commit 锁定与云构建**：平台按填写的 40 位 Commit 拉源码云端构建并统一签名，审核与构建都锁定该 commit；仓库地址发布后不可改。当前 SHA 已在 GitHub main 上且工作树干净，风险低；但提交日若有新 commit 必须换 SHA，否则审核的是旧版本。
- **R2 包名不可逆**：`io.github.boulea7.cloudbreath` 已在 `app/build.gradle.kts` 与 `namespace` 固定，非模板默认值、不与模板冲突；首次提交后不能改（改了即另一个应用）。提交前不要再改 applicationId。
- **R3 特性标签的诚实口径**：仓库 `vibelab.yaml` 刻意只声明 `controller_support`，注释要求「只勾选真机已实现并验证、且有降级路径的能力」。眼动+捏合是 PICO 系统输入链能力而非应用内追踪 API，且真机验证由用户本人执行（仓库无真机截图/ soak 记录，`docs/screenshots/` 不存在）。本包默认只填「手柄」是最稳口径；加勾视线/手势标签属于能力描述增强，建议真机确认后再勾，避免自动化/人工审核时被要求演示专属追踪。
- **R4 AI 模型字段长度**：仓库清单里的 `Claude（haiku 与 opus 混合）` 为 23 字符，超过网页自定义 ≤20 字符（CONSOLE_MAP 实测；仓库 `docs/VIBELAB_RULES.md` 旧记录的网页 ≤10 字符口径已被 2026-12-05 页面实测覆盖，以页面为准）。本包改用 17 字符的 `Claude Haiku/Opus`；若用下拉预设则不受长度限制，但预设的确切名称需在登录表单搜索 `Claude` 后按列表选择（未登录调 `/api/v1/vibe-app/ai-models` 返回 `please login first`，未能离线取列表）。AI IDE 选预设 `Claude Code` 无长度问题。
- **R5 内容标签不要选 i18n key**：`vibelab.yaml` 的 CLI 路线标签是预设键 `vibelab_server_vibe_app_tag_social_lifestyle`（且语义是「社交生活」，与本应用不符）；网页下拉里会混入未翻译的 `vibelab_server_vibe_app_tag_*` 原始 key（CONSOLE_MAP §1.3/§4）。网页表单务必选中文字典项 `实用工具` 再加三个自定义标签，不要选任何 `vibelab_server_...` 项。
- **R6 简介前缀与字符**：Space Program 靠简介首行 `【PICO Space Program 参赛作品】` 关联 Vibe Lab 作品与官网提交；该前缀位置在官方赛规 PDF 未逐字证实，但表单实测地图与官方提交说明均要求如此，本包 F3 已把它放在第一行。F3 共 742 字符，距 1000 上限有余量；若在富文本编辑器里额外加格式/链接，注意编辑器可能按富文本长度计数，粘贴后请再看一次字数提示。
- **R7 素材性质披露**：9 张上传图均以真实 Compose 界面的 JVM（Roborazzi/Robolectric + Skia）渲染为底（图标与全部标题/标注层为 Pillow 原创绘制或叠加），不是头显实拍；它们与真机同一套 Compose 树和设计令牌，仓库有 18 张截图测试与 163 个测试记录支撑，但不等同真机渲染性能/佩戴可读性。审核备注 F4 已如实写明「详情图由同一套真实 Compose 树经 JVM 渲染合成，首图与第 7 张的注视环和步骤标注是后期叠加的说明层，不是真机实拍」，不夸大为真机截图。其中第 7 张是把 READY 待机帧与练习中伴侣条帧两张独立渲染合成的能力总览，两窗并非同一时刻截屏，表达的是应用真实的跨窗状态同步（伴侣条无会话时隐藏，会话开始后才出现并镜像同一 `controller.frame`）。图片内容已逐张核验无 IP/黑底/裁切/隐私问题。
- **R8 云构建兼容性**：仓库满足 CONSOLE_MAP §1.4 的 Android Spatial 口径（Gradle 8.13、AGP 8.13.2、SDK 35、JDK 17 CI、公开 Maven 源、无 Node 构建步骤、无密钥、默认 release 无签名）；校验器还验证了已有本地 release APK（25.52 MiB）的 zipalign -P16 与 16KB ELF 对齐。本任务未重新执行 `./gradlew assembleRelease` 与 163 个测试（耗时且属仓库既有验证边界；README 与 test-results 记录为 0 失败，校验器 PASS）。若云打包失败，按作品列表「拒绝原因」日志在仓库修复后出新 commit 重新提交。
- **R9 时间窗**：Vibe Lab 审核与 Space Program 报名/提交均于 **2026-12-19 09:00（北京时间）** 截止；Vibe Lab 提交后进入审核中，Android Spatial 先走云端打包校验再人工审核，建议尽早提交以留拒绝重提时间。线下真机调试窗口 12.4–12.18（北京/上海/广州，需预约）。
- **R10 表单站点小坑**：提交须知两个协议链接的 href 与文案互换（用户协议链到 privacy 文档、反之），是站点自身笔误，不影响勾选；内容标签页面上限 5 个（官方指南写 10 个），本包按页面 5 个准备 4 个；图标页面要求必填且支持 png（旧文档写选填/jpg），以页面为准，本包图标为 jpg 合规。

---

## 7. 本包的验证记录与边界

- 字段字数：`/tmp/lamp-assets-venv/bin/python -I`（Python 3.13、Pillow 13.0.0）对 §3 全部文案 `len()` 实测，结果见 §2 表与 §3 各标题；所有字段均在限制内。
- 素材尺寸/体积：同一解释器 + Pillow 实测仓库 `store/*.jpg` 与 `store/screens/*.png` 全部 27 个文件；**9 个上传文件**（图标 1 + 海报 1 + 详情 7）全部满足目标规格，§4.1 表的尺寸/字节数与复测逐值一致（第二轮交叉复审 2026-12-05 03:58 复测：9 张均为目标像素、RGB，体积 49,301–358,241 B；图标、海报、详情 2–6 共 7 张与仓库 `store/` 源逐字节相同，detail-1/detail-7 为评审脚本重导出/新合成）。
- 图片内容：9 张上传图均经 Read 全尺寸目视；图标、海报与详情 1–6 原始底图另经带文件名联系表 `/tmp/cloudbreath-contact-sheet.jpg` 核对（联系表中 detail-1 为未标注 canonical 底图），评审增强的 detail-1 与新增 detail-7 经全尺寸二次复验 + 脚本几何复测（标注/图例文字宽度均小于可用区；detail-7 右标签胶囊右缘 2446 < 2560，无重叠裁切）。
- Git/GitHub：SHA、remote、origin 同步、工作树干净、仓库 PUBLIC 均为 2026-12-05 02:33 本机实测。
- 仓库合规器：`tools/vibelab_check.py` 25 PASS / 0 WARN / 0 FAIL（2026-12-05 02:32）。
- 未做的事：未打开/操作 Vibe Lab 提交表单（CONSOLE_MAP 调查轮已只读实测表单结构）；未点击保存草稿/提交审核；未上传文件；未填写联系邮箱；未修改 cloudbreath-xr 仓库任何文件；未在头显上执行任何 adb 写操作或真机验证；未重新跑 Gradle 构建与测试。
- 第二轮交叉复审记录（2026-12-05 03:58 起，以 PICO 审核员 + 比赛评委视角独立复核本包）：① 用 Python 重新提取 §3 全部 5 个文案块、按粘贴语义（行以 `\n` 连接）复测长度为 F1=525、F2 推荐=53、F2 备选=39、F3=742（纯文本 736）、F4=754，与各标题/§2 声称值逐一相符，全部低于上限，且无 BMP 外字符（Python `len()` 与浏览器 JS 字符串长度一致）；作品名 14、AI 模型自定义值 17、仓库 URL 41、4 个内容标签各 4 字符均复核无误，F3 首行逐字等于 `【PICO Space Program 参赛作品】`。② Pillow 13.0.0 复测暂存目录 9 张图：像素/模式/字节数与 §4.1 表逐值一致，全部合规；7 张与仓库源 MD5 相同。③ 重跑 `tools/vibelab_check.py` 仍为 **PASS 25 · WARN 0 · FAIL 0**；统计 `app/build/test-results/testDebugUnitTest/TEST-*.xml` 20 个文件共 **163 测试、0 失败/0 错误/0 跳过**（未重跑 Gradle，以既有 XML 为准）。④ 逐条比对 F4「3 分钟速验路线」涉及的源码事实：`CloudbreathStrings.kt` 中 `endConfirmTitle="结束本次练习？"`、`hintReady="注视云团捏合开始，也可以点「开始」"`、`openJournal="打卡日历"`；`BreathPatterns.kt` `DEFAULT=RESONANT`（约 5.5 次/分）、`DURATION_OPTIONS_MINUTES=[3,5,10,15,20]`；`BreathStageScreen.kt` 处理 KEYCODE_SPACE/ENTER/1/2/3/C/S/ESCAPE；主窗默认 1120×680 dp、日历窗 `Main.kt` 默认 760×980 dp；日历为五档云蓝强度格（`JournalWindow.kt` 注释与 `calendarTierFill`）；五个序列名称/时长与 `SessionProgram.kt` 一致。⑤ `git rev-parse HEAD` 仍为 `a132f5a639aa9db0c70f3a9a628ecb49bf0b5d9e`，仓库工作树干净。⑥ 本轮结论：七项检查（字数、一句话简介、前缀、标签、素材实测、眼手/多窗口截图、3 分钟审核路线）均通过；发现并修复的唯一一类一致性问题是第 7 张图加入后正文残留的「8 个/8 张」旧计数与 §8 素材清单漏列 detail-7（已统一改为 9 并补齐），另把 detail-7 右标签缘测量值由约数 2440 更正为脚本实测 2446、补充第 7 张两帧不同状态合成的真实性口径。**未重新导出任何素材**（尺寸/体积/内容无缺陷），未改动 cloudbreath-xr 仓库与暂存图片。

## 8. 关联文件（绝对路径）

- 本包：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/vibelab/cloudbreath-xr.md`
- 上传素材暂存目录：`/Users/ln/Developer/Personal/_assets/vibelab/cloudbreath-xr/`（**9 张上传图**：`01-icon-1024x1024.jpg`、`02-poster-2560x1440.jpg`、`03-detail-1-2560x1440.jpg`（眼手标注增强版）、`03-detail-2-2560x1440.jpg` … `03-detail-6-2560x1440.jpg`、`03-detail-7-eyehand-multiwindow-2560x1440.jpg`；另有可复跑生成脚本 `_build_review_assets.py`）
- 同项目完整申报稿：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/cloudbreath-xr.md`
- 表单实测地图：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（同目录有表单截图 `01-*.png`…`17-*.png` 与官方文档提取文本）
- 应用仓库关键依据：`/Users/ln/Developer/Personal/cloudbreath-xr/README.md`、`vibelab.yaml`、`PRIVACY.md`、`ASSET_CREDITS.md`、`store/README.md`、`docs/ROADSHOW.md`、`docs/SPEC.md`、`docs/VIBELAB_RULES.md`、`app/build.gradle.kts`、`settings.gradle.kts`
