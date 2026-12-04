# Neon Coaster XR（霓虹过山车 XR）— Vibe Lab 提交包（PICO Space Program 2026）

> 生成日期：2026-12-05。用途：把本文件各字段直接粘贴进 PICO Vibe Lab「发布新作品」表单
> （`https://developer-cn.picoxr.com/vibelab/myapp/create`，表单实测地图见
> `/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`，2026-12-05 只读实测），并按第 2 节清单上传素材。
> 产品事实全部来自应用仓库 `/Users/ln/Developer/Personal/neon-coaster-xr`
> （GitHub <https://github.com/Boulea7/neon-coaster-xr>，`gh` 核实 `visibility=PUBLIC`、默认分支 `main`、
> PR #1 `feat/station-boarding` OPEN/MERGEABLE）：`README.md`、`android/vibelab.yaml`、
> `android/app/build.gradle.kts`、`AndroidManifest.xml`、`docs/CONTEST_SUBMISSION_KIT.md`、
> `docs/media/`、`game/src/core/xrInput.ts`、`.github/workflows/ci.yml`，以及 kit 协调仓的
> `docs/handoff/reviews/neon-1.md`（PR #1 四份评审合并报告）与 `docs/iterate/NEONCOASTER_BACKLOG.md`。
> 字数全部用 `/tmp/lamp-assets-venv/bin/python -I` 以 Python `len()` 计算（含标点与换行），
> 自检脚本 `/tmp/neon-vibelab/count_fields.py`（输出 `ALL WITHIN LIMITS: True`，留底 `/tmp/neon-vibelab/counts.txt`）；
> 素材尺寸/体积用 `/tmp/lamp-assets-venv/bin/python -I` + Pillow 实测，合成脚本 `/tmp/neon-vibelab/make_assets.py`。
> 本任务只新建本文件与 `/Users/ln/Developer/Personal/_assets/vibelab/neon-coaster-xr/` 暂存副本，
> **未改动 neon-coaster-xr 仓库任何文件，未在 Vibe Lab 点击任何提交/保存按钮**。
> 诚实口径与仓库一致：头显持续帧率、眼动/捏合命中率、30 分钟浸泡尚未由 Agent 真机验收，见第 5 节 R4。
> 同作品另有金陀螺奖申报稿 `docs/submission/jty-2026/neon-coaster-xr.md`（素材为 1280×720 旧规格，本包为 Vibe Lab 2560×1440 规格）。

---

## 0. 提交总览（提交前先核对这张表）

| 项 | 值 | 核实方式 / 来源 |
| --- | --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/neon-coaster-xr` | `git remote get-url origin`（原始带 `.git`，表单用不带 `.git` 的干净 URL，42 字符）；与 `android/vibelab.yaml` `build.repo_url` 一致；`gh repo view` 核实 PUBLIC |
| 仓库可见性 | **公开** | `gh repo view Boulea7/neon-coaster-xr --json visibility` → `PUBLIC`；表单选「公开」，**不需要** Deploy Key |
| GitHub Commit ID（当前可直接填） | `a82d811bd22b63f72555ad215fd8a1a83d63ce51` | 40 位十六进制；`git ls-remote` 确认在 `origin/feat/station-boarding`（= PR #1 head，含三路线/改名/站台流程的最新**已推送**提交） |
| 备料时本地 HEAD（**未推送，勿直接填**） | `7d99807a422cceeaf121b553d95ea067cfa281df` | 2026-12-05 03:28 CST `git rev-parse HEAD`；本地领先远端 3 个 Tidepost 提交（`31eaca1`/`88993df`/`7d99807`），且有并行任务正在该仓持续提交 |
| `origin/main`（旧内容，不建议） | `65be2f85d91849354c5a3b7f7684ca2bb85441be` | 停在 PR #1 合并前：只有两条路线与改名前品牌；tag `v0.1.0` = `ab339df` |
| 包名 applicationId | `dev.neoncoaster.xr` | `android/app/build.gradle.kts` `namespace`/`applicationId`；中文启动器标签 `霓虹过山车 XR`（`values-zh-rCN/strings.xml`）；非模板默认值；**首次提交后不可改**（改了即另一个应用） |
| 版本名称 | `V0.1.0` | `android/app/build.gradle.kts` `versionName="0.1.0"`、`versionCode=1`（versionCode 由平台覆写）；`android/vibelab.yaml` `version.name: "V0.1.0"` |
| 技术栈 | **其他**，自定义手填 `WebXR`（5 字符） | 产品是 Three.js/WebXR 游戏 + 薄 Kotlin 离线壳，不依赖 PICO Spatial SDK（依赖仅 androidx core/appcompat）；页面四预设均不匹配。改选「Android Spatial」的条件与风险见 R1 |
| 内容类型 | **游戏** | `android/vibelab.yaml` `app.category: Games`；有模式/连击/排行榜/称号 |
| 特性标签 | 推荐勾 **手柄、视线追踪、手势追踪、混合现实** 4 项；若提交前来不及真机验证眼动/捏合，保守只勾 **手柄 + 混合现实** | 页面枚举；代码与 Manifest 证据见 §1.6、R4/R9 |
| 目标发布地区 | 中国大陆地区（页面固定，不可选） | CONSOLE_MAP §1.3 |
| AI IDE | 下拉选 **Claude Code**（11 字符） | 本提交内容所在 PR 分支线由 Claude Code 多分支工作流建造（`claude/nc-xr-*`）；仓库旧 manifest 另声称 Antigravity，见 §1.9/R7 |
| 主要 AI 模型 | 自定义 `Claude Haiku/Opus`（17/20 字符）；或下拉搜索 `Claude Haiku` 系列 | 同批申报稿统一口径（haiku 扇出 / sonnet / opus 关键步骤）；备选 `Gemini 4 Neon XHigh`（19 字符）见 §1.10/R7 |
| 队友 | **留空** | 仓库作者为 Boulea7 个人；如要署名最多 3 人、每个 ≤20 字符 |
| 作品名称 | `霓虹过山车 XR`（8/50 字符） | 中文启动器标签；**Space Program 官网作品提交的作品名必须与此完全一致** |
| 一句话简介 | 53/80 字符（§1.13） | 本稿新写，覆盖三路线与输入/形态 |
| 作品简介 | 897/1000 字符，首行 `【PICO Space Program 参赛作品】` | §1.14，可直接粘贴纯文本段落 |
| 内容标签 | 5 个：`动作射击`/`竞技娱乐`/`过山车`/`VR游戏`/`MR透视`（每个 ≤10 字符） | §1.15 |
| 素材 | 图标 1 + 海报 1（另备无文字电影帧海报 1）+ 详情截图 7，全部 2560×1440 或 1024×1024 且体积合规 | 暂存目录 `/Users/ln/Developer/Personal/_assets/vibelab/neon-coaster-xr/`，清单见第 2 节 |
| 联系邮箱 | **留空，由用户本人填写** | 无红星但提示务必填写；可选 GitHub noreply 见 §1.20 |
| 赛事联动截止 | **2026-12-19 09:00（北京时间）** Space Program 报名与作品提交同时截止 | CONSOLE_MAP §2.1；Vibe Lab 审核需要时间，建议 12-12 前完成首次提交 |

> **提交当天必做（SHA 是本包最大变量）**：本仓在备料期间有并行 Agent 持续提交（03:11 与 03:28 两次看到 HEAD 变化）。
> 提交前请由仓库单一写入者把最终提交推到 GitHub（或合并 PR #1 到 main），然后在仓库目录执行
> `git rev-parse HEAD` 取新的 40 位 SHA，并用 `git ls-remote origin` 确认该 SHA 已在远端，再替换 §1.3 的值。
> 表单锁定所填 commit；填了本地未推送 SHA 会导致平台拉取失败。

---

## 1. 表单逐字段内容（按页面顺序）

### 1.1 GitHub 仓库地址（必填）

```text
https://github.com/Boulea7/neon-coaster-xr
```

- 字数：42 字符；格式符合 `https://github.com/{用户名}/{仓库名}`。
- 来源：`git remote get-url origin` = `https://github.com/Boulea7/neon-coaster-xr.git`；`gh repo view` 核实 PUBLIC。
- 注意：作品发布后仓库地址不能改；一个仓库只放一个应用。本仓是「游戏工程 `game/` + Android 壳工程 `android/`」的单应用 monorepo（Gradle 根在 `android/`），技术栈选「其他」时不触发 Android Spatial 云打包结构校验，见 R1。

### 1.2 仓库可见性（输入合法 URL 后出现，必填）

选 **公开 / Public**。仓库已核实为 PUBLIC，无需配置 Deploy Key。

### 1.3 GitHub Commit ID（必填）

当前（2026-12-05 03:28 备料）**已推送、可直接填**的最新提交是 PR #1 head：

```text
a82d811bd22b63f72555ad215fd8a1a83d63ce51
```

- 40 位十六进制，正则校验通过；`git ls-remote origin refs/heads/feat/station-boarding` 返回同一 SHA。
- 该提交包含：三条路线（雨线城/魔导城堡/潮汐邮路）、改名后品牌与存档兼容、站台选线流程、遮挡暂停静音、CI 与 Vibe Lab 材料；与本包全部文案、素材内容一致。
- **最终提交日会更新**：若提交前并行任务的 3 个本地提交（或 PR #1 合并后的 main 提交）已推送，改用当天 `git rev-parse HEAD` 的新 SHA（见第 0 节提示与 R2）。
- 不要填备料时的本地 HEAD `7d99807a422cceeaf121b553d95ea067cfa281df`——它在备料时点尚未推送到 GitHub。

### 1.4 技术栈（必填，单选）

选页面最后一项 **其他**，在自定义输入框手填：

```text
WebXR
```

- 自定义值 5 字符，同时满足页面实测上限 20（CONSOLE_MAP §1.3）与官方发布指南旧文上限 10（`/tmp/claude-takeover/vibelab/_publish_guide.txt:212`）。
- 依据：游戏本体是 TypeScript + Three.js r174 + WebXR（`game/`，Vite/Vitest），Android 侧是 Kotlin 2.1.20 + AGP 8.13.2 + Gradle 8.13 的 WebView/回环服务器壳（`android/app` 仅依赖 androidx.core-ktx、appcompat、junit，**无 PICO Spatial SDK / `artifact.bytedance.com` 依赖**）；VR/MR 沉浸会话由 PICO 浏览器的 WebXR 运行时承载。四个预设（Android Spatial / Unity / UE / Godot）都不描述真实技术形态；`android/vibelab.yaml` 自报 `tech_stack: webxr_android_hybrid`，规则库 `vibelab_rules.json` 也把本仓归为自定义 WebXR 类。
- 后果与备选：按官方指南，UE/Godot/其他类型只做人工审核、不走云端打包器、不支持 Vibe Lab 用户直接体验，「建议将安装包获取方式上传至 GitHub」（`_publish_guide.txt:266-269`；CONSOLE_MAP §1.4）。若决定改选 **Android Spatial** 走云打包直装路线，必须先完成 R1 的两项仓库改造并推送新 commit，然后把本字段改为预设项 `Android Spatial`；其余字段不变。

### 1.5 内容类型（必填，单选）

选 **游戏**。

- 依据：`android/vibelab.yaml` `app.category: Games`；作品是有计分、连击、竞速计时、排行榜与称号的过山车游戏，三条路线均含射击/施法/集邮玩法，也可纯观光乘坐。

### 1.6 特性标签（必填，多选，至少 1 项）

**推荐勾选 4 项**（页面选项顺序）：

| 勾选 | 页面选项 | 证据与口径 |
| --- | --- | --- |
| ☑ | **手柄** | `game/src/core/xrInput.ts` 监听两个 `THREE.XRTargetRaySpace` 控制器的 `selectstart`（射线扳机发射）与 `squeezestart`（侧握键子弹时间），射线/磁吸瞄准与 3D 座舱面板命中测试完整；README 操作对照表与 CI 测试覆盖 |
| ☑ | **视线追踪** | 产品文档（README「多模态互动操控」、操作对照表、`android/vibelab.yaml` features）声明「眼动/凝视 + 手势捏合」通道；`xrInput.ts` 有 `source: 'gaze'` 的头部/凝视瞄准回退与世界空间锁定环；`AndroidManifest.xml` 声明 `com.picovr.permission.EYE_TRACKING`。注意：代码无独立眼动数据源，凝视走 WebXR/头部中心射线，真机眼动命中率未验收（R4/R9） |
| ☑ | **手势追踪** | README 与 manifest 声明 HAND_TRACKING；WebXR 运行时若提供手部捏合射线，会经同一 `selectstart` 输入链触发；代码无手部模型/专用捏合光标（评审报告已指出该落差），真机捏合命中率未验收 |
| ☑ | **混合现实** | 实现 `immersive-ar` MR 透视座舱：`gameEngine.ts` 在 AR 会话下隐藏天空盒/地面/远景雾，轨道车厢与目标漂浮在透视画面中；站台与设置提供 MR 显示方式；旧真机窗口截图可见透视背景 |

**保守方案（若提交前未做真机眼手冒烟）**：只勾 **手柄 + 混合现实** 两项。这两项有明确代码路径与模式支撑；「视线追踪/手势追踪」可在用户本人于 PICO Space Pro 上实测「凝视锁定 + 捏合命中」后，于首次提交或后续版本更新时加勾（标签修改属于信息修改，不影响包名）。

不勾：体感追踪（无身体追踪）、表情模拟、Avatar、混合现实捕捉（均无对应功能）、「不支持上述任何特性」（与事实不符）。

### 1.7 版本名称（必填，≤50 字符）

```text
V0.1.0
```

- 6/50 字符；与 `android/app/build.gradle.kts` `versionName = "0.1.0"`、`android/vibelab.yaml` `version.name: "V0.1.0"` 一致。页面示例 `V1.0.0` 风格，`V0.1.0` 合法。
- 首次提交无版本名唯一性约束；若仓库维护者在提交前把 versionName 升到 `0.2.0`（金陀螺稿曾预期合并后出 v0.2.0），以所填 commit 内 Gradle 实际值替换本字段。

### 1.8 版本说明（必填，≤1000 字符）

粘贴下面围栏内全部文本（本稿实测 **755/1000** 字符，含 5 个换行）：

```text
V0.1.0 首个 Vibe Lab 提交版本：为 PICO Space Pro（PICO OS 6）打造的开源三路线 WebXR 过山车，Three.js + TypeScript + WebXR，MIT 协议，包名 dev.neoncoaster.xr。Android 壳为 Kotlin 工程（Gradle 8.13 / AGP 8.13.2，compileSdk 35，仅 arm64-v8a，16KB ELF 页对齐，PXRC-R1001 三层 1024 空间图标），内置 127.0.0.1 回环服务器离线提供完整游戏；沉浸 VR/MR 经 PICO 浏览器 WebXR 运行。
三条原创路线：雨线城约 1163 米，链条爬升、143 米俯冲、360° 霓虹螺旋隧道，射击失控无人机、穿过加速门、触发子弹时间，最高 ×8 连击；魔导城堡约 1066 米，漂浮金蜡烛大厅与哥特拱桥，施法驱散幽灵、点亮星环；潮汐邮路 598 米，为三枚邮戳盖章、集齐明信片 +600 分并在码头投递邮袋。
真实动力学：720 点闭合样条查找表按能量守恒算车速，平行输运标架加侧倾公式，实时时速/G 值并限制在舒适区间；动态暗角在俯冲时收窄外围视野；MR 座舱自动隐藏天空盒，让轨道车厢漂浮在真实透视画面中。
操控与内容：PICO 6DoF 手柄射线扳机/侧握键、眼动凝视加捏合、桌面鼠标触屏键盘三通道等价；街机连击/极速竞速/静谧观光/MR 座舱四模式，每路线每模式本地排行榜与 9 枚双语称号；WebAudio 实时合成风噪、链条声与两套程序化配乐；中英双语。
质量：CI 跑类型检查、46 个 Vitest 用例与 Gradle 构建；CC0 海岸扫描素材附署名，美术音频原创或可核验许可，无第三方专有名称与素材。
```

- 事实点对应 `README.md`（路线长度/落差/模式/操作表）、`android/app/build.gradle.kts`（SDK/ABI/对齐）、`docs/CONTEST_SUBMISSION_KIT.md`、今日实跑测试数（金陀螺稿记录 2026-12-05 4 个测试文件 46 例全过）。

### 1.9 AI IDE（必填，单选）

选下拉精确选项 **Claude Code**（页面选项含 `Claude Code`；11 字符，也在自定义 ≤20 内）。

- 依据：本次提交的三路线/改名/站台/评审修复主线在本机由 Claude Code 多代理工作流建造，仓库有 `claude/nc-xr-A`…`claude/nc-xr-E`、`claude/nc-xr-iterate` 等分支（部分已推送 `origin/claude/nc-xr-iterate`），kit 协调仓的 PR 评审、backlog 与本提交包均出自该工作流。
- 参与方如实记录：另有 `codex/nc-eyehand` 分支与 `/tmp/claude-takeover/codex/neon.log` 证明 Codex CLI 参与眼手交互探索；仓库 `android/vibelab.yaml:33` 与 README 徽章（`Engineered by Gemini 4 Neon XHigh`）把初始 v0.1.0 线归因于 **Antigravity CLI**（页面下拉有精确选项 `Antigravity CLI`）。若用户认为首次发布的主要建造工具应按仓库 manifest 填报，可改选 **Antigravity CLI**；该字段面向用户展示，真实性由创作者本人最终核对（R7）。

### 1.10 主要 AI 模型（必填，单选可搜索，可自定义 ≤20 字符）

两个等价填法，二选一：

1. **推荐（下拉）**：搜索框输入 `Claude Haiku`，从 `/api/v1/vibe-app/ai-models` 返回的数百项列表中选提交当天实际存在的 Claude Haiku 系列条目（需登录；以页面实际选项为准）。
2. **自定义粘贴值**：

```text
Claude Haiku/Opus
```

   - 17/20 字符。口径：大扇出实现/测试/物料以 Haiku 为主力，关键架构、集成与终审用 Sonnet/Opus（与同批 cloudbreath/focusspace/openstereo 等申报稿同一口径；用户全局记忆亦记录 haiku 免费不限量为主力、sonnet 限流、opus 仅关键步骤）。
   - 若按仓库旧 manifest 口径，自定义备选值 `Gemini 4 Neon XHigh` 为 19/20 字符（与 `android/vibelab.yaml:34` `ai_model` 原文一致；该名称为项目徽章使用的模型署名，提交前请用户确认其为真实可用的模型名）。
   - Codex 线若需体现，可在队友/备注之外不单独填（本字段单选）；不要超过 20 字符。

### 1.11 队友（选填）

**留空**。仓库提交身份与 GitHub 账号均为 Boulea7 个人（`Boulea7 <145515129+Boulea7@users.noreply.github.com>`），`android/vibelab.yaml` 无 teammates 字段。

如用户要署名团队成员：最多 3 位、每个名字 ≤20 字符、不可重名、纯文本不绑定账号；Space Program 报名表的团队名可用 `Boulea7`。

### 1.12 作品名称（必填，≤50 字符）

```text
霓虹过山车 XR
```

- 8/50 字符；与 Android 中文启动器标签 `android/app/src/main/res/values-zh-rCN/strings.xml` 的 `app_name` 完全一致；英文标签为 `Neon Coaster XR`。
- **Space Program 官网作品提交弹窗的「作品名称」必须与此完全一致**（官网字段 ≤80 字符，本值 8）。
- 不要把参赛前缀放进作品名称——前缀只要求在作品简介最前面（§1.14）。

### 1.13 一句话简介（必填，≤80 字符）

```text
三条原创过山车路线：雨线城霓虹俯冲、魔导城堡施法、潮汐邮路集邮；凝视捏合或手柄操控，VR/MR 全程离线。
```

- 实测 **53/80** 字符（Python `len()`）。覆盖三条路线、核心输入与 VR/MR/离线卖点。

### 1.14 作品简介（必填，富文本，≤1000 字符；首行必须是参赛前缀）

粘贴下面围栏内全部文本（实测 **897/1000** 字符，含 7 个换行；首行已是
`【PICO Space Program 参赛作品】`，满足 Space Program 靠「同一 GitHub 链接 + 作品名 + 简介首行前缀」
关联 Vibe Lab 作品的要求；直接粘贴为纯文本段落即可，不需要用富文本工具栏加格式）：

```text
【PICO Space Program 参赛作品】
霓虹过山车 XR 是为 PICO Space Pro（PICO OS 6）开发的开源三路线过山车游戏，基于 Three.js 与 WebXR，MIT 协议，仓库 https://github.com/Boulea7/neon-coaster-xr，包名 dev.neoncoaster.xr。
戴上头显打开应用，先停在站台：用视线或手柄射线点选雨线城、魔导城堡或潮汐邮路，再点「开始乘坐」，可选择窗口、全沉浸 VR 或透视 MR。不拿手柄时，用视线/头部凝视目标（屏幕中心有磁吸锁定环），捏合或点击即可射击、施法；手柄用射线瞄准、扳机发射、侧握键触发子弹时间；桌面可用鼠标、触屏或键盘。
三条路线都是完整可玩内容：雨线城（约 1163 米）有 143 米霓虹俯冲、360° 螺旋隧道和赛博摩天楼，击爆巡逻无人机、穿过加速门叠 ×8 连击；魔导城堡（约 1066 米）有数百根漂浮金蜡烛与哥特拱桥，释放魔法弹驱散暗影幽灵、点亮星辉环；潮汐邮路（598 米）沿海港、砂岩海拱与蓝潮洞行驶，为三块邮戳牌盖章，车头明信片集齐三枚奖励 600 分，返港投递邮袋再得分数。
游戏用真实过山车动力学：闭合 Catmull-Rom 样条按重力能量守恒计算车速，平行输运标架与侧倾公式生成平滑压弯，车厢全息仪表实时显示时速、G 值、得分与圈数；高速俯冲时有绑定相机的动态暗角收窄外围视野，MR 座舱模式隐藏天空盒，让发光轨道与车厢漂浮在你的真实房间中。
四种模式（街机连击、1.22 倍速极速竞速、0.82 倍静谧观光、0.96 倍 MR 座舱）各有本地排行榜与 9 枚中英双语称号；风噪、链条声、激光与两套配乐全部由 WebAudio 实时合成，子弹时间自动低通变慢；一键切换简体中文/English。
应用可完全离线运行：Android 包通过本机 127.0.0.1 服务内置游戏，无需电脑伴侣、无需网络、无测试账号；CI 执行类型检查、46 个测试与 Gradle 构建。名称、美术与音频均为原创或 CC0/MIT 可核验许可，不含第三方作品专有名称。
```

- 文案已按 IP 清理要求处理：不出现任何第三方作品专有名称（旧城市名/年份字样仅存在于仓库历史旧媒体中，见 R3，本稿与上传素材均未使用）。

### 1.15 内容标签（必填，最多 5 个，每个 ≤10 字符）

推荐组合（第 1、2 个从下拉字典选中文预设项，后 3 个用「添加内容标签」自定义输入）：

| 顺序 | 标签 | 字数 | 类型 | 依据 |
| --- | --- | --- | --- | --- |
| 1 | `动作射击` | 4 | 下拉预设 | 雨线城射击无人机/加速门、城堡施法打幽灵 |
| 2 | `竞技娱乐` | 4 | 下拉预设 | 四模式、计时竞速、连击倍率、本地排行榜与称号 |
| 3 | `过山车` | 3 | 自定义 | 品类核心 |
| 4 | `VR游戏` | 4 | 自定义 | WebXR 沉浸式 VR |
| 5 | `MR透视` | 4 | 自定义 | MR 透视座舱差异化卖点 |

- 5 个标签全部 ≤10 字符，满足页面「最多 5 个、单个 ≤10 字符」。
- 保守备选：只选预设 `动作射击` + `竞技娱乐`；或把 `MR透视` 换成 `开源免费`（4 字符，MIT）。
- 不要选下拉里疑似未翻译的 i18n key 项（CONSOLE_MAP §1.3 记录下拉混入 4 个 key 文案），选中文项即可。
- 注意：`android/vibelab.yaml` 里的自由标签（`WebXR`/`Roller Coaster`/`Cyberpunk` 等）是 CLI profile 草稿口径，规则库已标注其中多个超过网页端 10 字符限制且 `Cyberpunk` 有 IP 联想风险；**网页表单以本表为准，不要照抄 yaml 标签**。

### 1.16 作品图标（必填，1024×1024，jpg/jpeg/png，≤4MB）

上传暂存文件（推荐直接用这个目录）：

```text
/Users/ln/Developer/Personal/_assets/vibelab/neon-coaster-xr/neon-coaster-icon-1024x1024.png
```

- 规格实测：PNG 1024×1024，1,089,498 字节（1.04 MiB），远低于 4MB；与仓库
  `/Users/ln/Developer/Personal/neon-coaster-xr/android/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png`
  **字节一致**（SHA-256 前缀 `a7c26d67a04d`，`identical=True`），即 APK 实际使用的 PXRC-R1001 1024 启动图标。
- 内容（已 Read 看图核验）：原创品牌图标——深蓝紫夜空与青色网格地面，左侧雨线城霓虹楼群、右侧魔导城堡尖塔，彩虹霓虹轨道环与北极星，中央墨绿车厢正面（青/黄车灯、渐变车鼻）；无文字、无第三方 IP、无真实房间/人物、无透明异常。
- 包内另有 `android/app/src/main/res/drawable/icon_3d_layer_0/1/2.png` 与 `icon_3d_sdf_0/1/2.png` 三层空间图标（均 1024×1024），那是打进 APK 的 R1001 分层素材；表单上传的商店图标用上面这张合成主图标。

### 1.17 宣传海报（必填，横版 2560×1440，16:9，≤5MB）

推荐上传（本任务合成的品牌海报）：

```text
/Users/ln/Developer/Personal/_assets/vibelab/neon-coaster-xr/neon-coaster-poster-2560x1440.jpg
```

- 规格实测：JPEG 2560×1440，452,708 字节（0.43 MiB），低于 5MB；脚本 `/tmp/neon-vibelab/make_assets.py` 生成。
- 内容（已 Read 看图核验）：满版雨线城实游帧（1280×720 等比 2 倍放大到 2560×1440，主招牌为原创「雨线城 RAINLINE CITY / ELEVATED LINE 09」），左侧品牌深蓝渐变压暗保证文字可读；左上参赛徽章 `【PICO Space Program 参赛作品】`，主标题「霓虹过山车 XR」（白色粗体+青色辉光）、英文 `NEON COASTER XR`（青色宽字距）、副标题「三条原创路线 · 真实过山车物理 · VR / MR 沉浸乘坐」，5 个特性胶囊（眼动凝视+捏合 / 6DoF 手柄 / MR 透视座舱 / 4 种挑战模式 / 全程离线），底栏规格行（PICO Space Pro PICO OS 6 · Three.js/WebXR · 包名 · MIT · 中英双语）。
- 所有文字完整无半切、无豆腐块（使用 Hiragino Sans GB W6/W3）、无黑边、无近黑空底（深蓝品牌渐变 + 游戏画面）、无第三方 IP 名；背景全息招牌为原创通用赛博文案（深夜拉面/电脑神经/云端快线等），不含被清理的旧城市名与年份字样。
- **备选无文字电影帧海报**（若希望海报纯画面）：

```text
/Users/ln/Developer/Personal/_assets/vibelab/neon-coaster-xr/neon-coaster-poster-alt-tidepost-frame-2560x1440.png
```

  - PNG 2560×1440，2,963,472 字节（2.83 MiB），与仓库 `android/assets/banner-wide-2560x1440.png` 字节一致（SHA `08aa3aca2309`）；内容为潮汐邮路砂岩海拱第一视角实游帧（CC0 扫描岩面），无文字、无 IP、无黑边。注意它没有作品名与参赛徽章，建议仍用推荐合成海报。

### 1.18 详情页截图（必填，1–7 张，2560×1440，jpg/jpeg/png，单张 ≤5MB）

按下列顺序在多文件 input 一次选入 7 张（暂存文件名已带序号；上传后核对顺序与预览）：

| 上传顺序 | 暂存路径（`/Users/ln/Developer/Personal/_assets/vibelab/neon-coaster-xr/` 下） | 画面内容 | 源文件（事实来源） | 尺寸 | 体积 / SHA12 |
| --- | --- | --- | --- | --- | --- |
| 1 | `neon-coaster-detail-1-route-station-2560x1440.jpg` | 站台选线：原创黄昏城镇插画背景 + 「霓虹过山车」路线卡（雨线城 1.16 km 选中 / 魔导城堡 1.07 km / 潮汐邮路 0.60 km）+「开始乘坐」 | 1600×965 CDP 实机构建 UI 捕获 `…/pr-media/Boulea7_neon-coaster-xr_1/head-verification/cdp-station-zh-1600x965.png`（对应仓库当前站台流程；仓库 `captures/qa/station-zh.png` 是改名前旧两路线帧，已弃用） | 2560×1440 | 476,027 B / 0.45 MiB / `ded6b1c8bd71` |
| 2 | `neon-coaster-detail-2-rainline-city-2560x1440.jpg` | 雨线城第一视角：巨型「雨线城 RAINLINE CITY」原创招牌、霓虹楼群、轨道与锁定目标 | 1280×720 `docs/media/rainline-city-desktop.webp`（PR 媒体包 PNG 同源 `png/rainline-city-desktop.png`） | 2560×1440 | 448,969 B / 0.43 MiB / `1b735fb445c8` |
| 3 | `neon-coaster-detail-3-ride-hud-2560x1440.jpg` | 乘坐 HUD：左上「雨线城 37 km/h 得分 0」，左下「暂停 / 慢动作 45%」 | 1600×965 `head-verification/cdp-ride-hud-zh.png` | 2560×1440 | 413,614 B / 0.39 MiB / `24e25af9ba78` |
| 4 | `neon-coaster-detail-4-pause-menu-2560x1440.jpg` | 暂停菜单：「已暂停 · 雨线城 · 得分 0 · 圈数 1」+ 继续乘坐 / 重新开始 / 返回站台 + 设置入口 | 1600×965 `head-verification/cdp-pause-zh.png` | 2560×1440 | 421,366 B / 0.40 MiB / `4448c8e8fc9b` |
| 5 | `neon-coaster-detail-5-settings-2560x1440.jpg` | 设置面板：玩法（街机连击）、转弯时收窄视野开关、声音开关、语言（简体中文）、操作提示 | 1280×720 `head-verification/cdp-settings-zh.png` | 2560×1440 | 494,836 B / 0.47 MiB / `5456fcbeaa31` |
| 6 | `neon-coaster-detail-6-arcane-castle-2560x1440.jpg` | 魔导城堡星夜快线：哥特尖塔、数百漂浮金蜡烛、墨绿 Blender 车厢与金色加速星环 | 1280×772 `docs/media/castle-lanterns-headset.webp`（README 标注为 PICO Space Pro 窗口实游帧；PR 媒体包 PNG 同源） | 2560×1440 | 318,812 B / 0.30 MiB / `83d999a3850e` |
| 7 | `neon-coaster-detail-7-tidepost-postmarks-2560x1440.jpg` | 潮汐邮路蓝潮洞：HUD「潮汐邮路 蓝潮洞 94 km/h 得分 1,320 邮戳 3/3」+「三枚邮戳集齐 · +600」+ 暂停/开启慢动作 | 960×540 `docs/media/tidepost-postmarks-desktop.webp`（PR 媒体包 PNG 同源） | 2560×1440 | 379,503 B / 0.36 MiB / `740af9b3e76f` |

- 7 张全部为 JPEG 2560×1440、单张 ≤0.47 MiB（限 5MB）；合成方式：源帧等比缩放 contain 进 2384×1200 画框，圆角 + 青色描边 + 投影，外围用与图标同色系的深蓝紫品牌渐变 + 青/品红辉光补边（**绝无黑边**），顶部加序号徽章与中文图题；未拉伸、未裁切关键内容。
- 本任务已用 Read 逐张查看 7 张成品 + 海报 + 图标源 + 备选海报源（共 10 个上传文件对应的画面）：无改名前旧城市名/年份字样等第三方 IP 文字；无近黑大面积底（补边为品牌深蓝紫，画面为游戏实机内容）；无半截文字/重叠/豆腐块；无真实房间、真实人物或他人隐私画面（旧版 MR 海报里的真实草地房间背景帧已排除）。
- 来源诚实说明：第 1/3/4/5 张的源帧是 2026-12-04 用 CDP 无头浏览器对 PR #1 构建的真实 UI 捕获（不是 mock、不是设计稿），其中第 5 张设置面板底部有「此浏览器仅支持窗口模式」字样（桌面无头环境无 WebXR 设备所致），审核备注 §1.21 已说明头显上可选 VR/MR；第 7 张源分辨率 960×540，放大后略软但 HUD 文字清晰。若后续补到真机截图，可按同模板替换（R5）。
- 弃用素材记录（不要上传）：`docs/media/neon-coaster-xr-poster.png`、`neon-coaster-xr-arcane-poster.png`（改名前合成海报，烤入旧城市名+年份字样、旧版密集 HUD，且主图右侧含真实透视房间背景）、`docs/media/city-ride-headset.webp`（画面招牌为旧「新夜城 207X」）、`docs/media/coaster-station-headset.webp`、`desktop-escape-station.webp`、`desktop-escape-pause.webp`、`neon-coaster-xr-preview.webp`、仓库 `captures/qa/station-zh.png`/`station-castle-zh.png`（旧两路线 UI）、GitHub Release v0.1.0 的 `neon-coaster-xr-showcase.mp4` 与旧 APK（同为改名前资产）。

### 1.19 详情页视频（选填，最多 3 组）

**本次不填**。原因：

- GitHub Release v0.1.0 的展示片 `neon-coaster-xr-showcase.mp4`（7.98 MB）是改名前旧品牌画面，按 IP 清理要求不使用。
- PR 媒体包内 `tidepost-recording.mp4`（8.26 MB，1280×720，2026-12-04 潮汐邮路实游录制，画面干净）分辨率为 720p，不满足表单「1080p 或 1440p」要求；如需视频，建议用当前提交重新录 1920×1080/2560×1440 片段并配 2560×1440、≤5MB 封面（可直接用本包海报或 detail 帧），mp4 ≤500MB。

### 1.20 联系邮箱（无红星但提示务必填写，≤50 字符邮箱格式）

**留空，由用户本人填写** `{{联系邮箱}}`（接收审核反馈与平台重要通知）。

可选便利项：仓库公开提交身份使用 GitHub noreply 地址 `145515129+Boulea7@users.noreply.github.com`（非真实个人邮箱，已随公开仓库与 git 历史发布）；用户可直接用它填本字段，或填写常用邮箱。最终由用户决定。

### 1.21 审核备注（选填，≤1000 字符，写给审核员）

粘贴下面围栏内全部文本（实测 **771/1000** 字符；已显式回答「怎么体验、是否需要电脑伴侣/网络、测试账号无」，并写明真机验收边界与构建失败重试路径）：

```text
审核员您好。Neon Coaster XR（霓虹过山车 XR）是面向 PICO Space Pro（PICO OS 6）的三路线 WebXR 过山车游戏，Three.js + WebXR，包名 dev.neoncoaster.xr，MIT 开源；Android 壳内置 127.0.0.1 回环服务器离线提供完整游戏，沉浸 VR/MR 由 PICO 浏览器 WebXR 运行。作品在头显内独立体验，无需电脑伴侣、无需外网（仅本机回环）、无测试账号。
约 5 分钟体验路径：1）打开应用停在站台，在「选择路线」卡片中点选雨线城（1.16 km，霓虹城市俯冲射击）、魔导城堡（1.07 km，城堡施法）或潮汐邮路（0.60 km，海岸集邮），点「开始乘坐」。2）在站台或设置中选择显示方式：窗口、全沉浸 VR 或 MR 透视座舱（MR 下天空盒隐藏，轨道车厢漂浮在真实透视画面中）。3）操控三通道等价：PICO 6DoF 手柄射线瞄准 + 扳机射击/施法、侧握键开子弹时间；无手柄时用视线/头部凝视目标（中心锁定环磁吸）后捏合/点击发射；桌面浏览器用鼠标或空格。4）乘坐中点暂停可继续、重新开始或返回站台；设置里可切四种玩法模式、开关转弯收窄视野（防晕暗角）、声音与中英语言。5）每条路线都有互动目标：雨线城打无人机/穿加速门叠连击，城堡打幽灵/点星环，潮汐邮路盖三枚邮戳（集齐 +600）并在码头投袋；只想观景可选静谧观光模式。
诚实边界：72–90 FPS 为设计目标，头显持续帧率与眼动捏合命中率尚未由开发 Agent 完成真机测量，README 已如实标注；46 个 Vitest 用例与 CI 可在 GitHub 复核。若平台按 commit 云打包，构建日志如有问题可在作品页拒绝原因中查看，我们会修复后推新 commit 重新提交。
```

- 若最终技术栈选「其他」且平台不云打包，建议在本备注末尾或提交后站内补充当前三路线 APK 的 GitHub Release 链接（见 R1/R3：现有 v0.1.0 Release APK 是旧内容，需先发布新包）。

### 1.22 提交须知复选框

提交审核前必须勾选同意发布至 Vibe Lab 并遵守《创作者平台用户协议》《创作者平台隐私政策》——**必须由用户本人阅读后勾选**，Agent 不代勾、不点「提交审核」。
（站点自身笔误：表单里两个协议链接互换，以文档标题为准即可，见 CONSOLE_MAP §1.3。）

---

## 2. 素材清单（规格 + 实测 + 核验结论）

上传暂存目录（本任务生成，10 个文件）：

```text
/Users/ln/Developer/Personal/_assets/vibelab/neon-coaster-xr/
```

| 角色 | 暂存文件 | 尺寸 | 格式/体积 | 平台限制 | 来源与核验 |
| --- | --- | --- | --- | --- | --- |
| 作品图标 | `neon-coaster-icon-1024x1024.png` | 1024×1024 | PNG 1,089,498 B / 1.04 MiB | 1:1 1024×1024，≤4MB | 与仓库 `android/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png` 字节一致（SHA `a7c26d67a04d`）；Read 核验原创品牌图标、无 IP/文字问题 |
| 横版海报（推荐） | `neon-coaster-poster-2560x1440.jpg` | 2560×1440 | JPEG 452,708 B / 0.43 MiB | 16:9 2560×1440，≤5MB | 本任务合成（雨线城干净实游帧 + 品牌版式/标题/徽章/胶囊）；Read 核验文字完整、无黑边、无旧 IP |
| 海报备选（纯画面） | `neon-coaster-poster-alt-tidepost-frame-2560x1440.png` | 2560×1440 | PNG 2,963,472 B / 2.83 MiB | 同上 | 与仓库 `android/assets/banner-wide-2560x1440.png` 字节一致（SHA `08aa3aca2309`）；潮汐邮路海拱实游帧，Read 核验干净 |
| 详情图 1 | `neon-coaster-detail-1-route-station-2560x1440.jpg` | 2560×1440 | JPEG 476,027 B / 0.45 MiB | 16:9，单张 ≤5MB，1–7 张 | 站台三路线 UI（CDP 真实构建帧）合成；SHA `ded6b1c8bd71`；Read 核验 |
| 详情图 2 | `neon-coaster-detail-2-rainline-city-2560x1440.jpg` | 2560×1440 | JPEG 448,969 B / 0.43 MiB | 同上 | `docs/media/rainline-city-desktop.webp` 干净改名帧合成；SHA `1b735fb445c8`；Read 核验 |
| 详情图 3 | `neon-coaster-detail-3-ride-hud-2560x1440.jpg` | 2560×1440 | JPEG 413,614 B / 0.39 MiB | 同上 | 雨线城乘坐 HUD（CDP 帧）合成；SHA `24e25af9ba78`；Read 核验 |
| 详情图 4 | `neon-coaster-detail-4-pause-menu-2560x1440.jpg` | 2560×1440 | JPEG 421,366 B / 0.40 MiB | 同上 | 暂停菜单（CDP 帧）合成；SHA `4448c8e8fc9b`；Read 核验 |
| 详情图 5 | `neon-coaster-detail-5-settings-2560x1440.jpg` | 2560×1440 | JPEG 494,836 B / 0.47 MiB | 同上 | 设置面板（CDP 帧，含「仅窗口模式」诚实文案）合成；SHA `5456fcbeaa31`；Read 核验 |
| 详情图 6 | `neon-coaster-detail-6-arcane-castle-2560x1440.jpg` | 2560×1440 | JPEG 318,812 B / 0.30 MiB | 同上 | `docs/media/castle-lanterns-headset.webp`（PICO 窗口实游帧）合成；SHA `83d999a3850e`；Read 核验 |
| 详情图 7 | `neon-coaster-detail-7-tidepost-postmarks-2560x1440.jpg` | 2560×1440 | JPEG 379,503 B / 0.36 MiB | 同上 | `docs/media/tidepost-postmarks-desktop.webp` 邮戳 HUD 合成；SHA `740af9b3e76f`；Read 核验 |

- 尺寸/体积用 `/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0）实测；所有文件均在平台限制内，无需转码压缩到 5MB 以下（JPEG 成品最大 0.47 MiB；PNG 备选海报 2.83 MiB 亦 <5MB）。
- 合规处理：源帧多为 1280×720 / 1600×965 / 1280×772 / 960×540，不满足 2560×1440 上传规格；成品统一按等比缩放 + 品牌深蓝紫渐变补边（圆角画框 + 青色描边）生成精确 2560×1440，**没有黑边、没有拉伸变形、没有裁切关键 UI**。
- 逐张 Read 目视核验结论（10 个文件对应画面全部看过）：无旧 IP 文字/形象（旧城市名+年份、旧海报、旧 QA 截图均已排除）；无近黑大面积底（补边为品牌色渐变，游戏夜景为有内容的实机画面）；无半截文字/重叠/乱码；无真实房间、真实人物或他人隐私画面。
- 素材授权台账（参赛条款要求第三方素材列明来源）：图标、海报版式与标题字为本次/项目原创（Hiragino/STHeiti 为 macOS 系统字体，仅用于合成图文字）；站台插画与雨线城/城堡封面为项目原创 ImageGen 插画（README 第 51、308 行）；游戏画面为本项目 MIT 代码的实时渲染；潮汐海岸岩面/巨石/砂岩裂纹为 Poly Haven CC0 扫描素材，来源与 CC0 条款见 `game/public/assets/coaster-world/CREDITS.md`；车厢为 Blender 原创建模；界面图标用 Lucide 0.468.0（许可随 `game/public/lucide/LICENSE.txt` 打包）；Three.js 为 MIT（`game/public/licenses/three.txt`）。

---

## 3. 建议的填表/上传顺序（执行 Agent 或用户）

1. 用已登录 PICO SSO 的 Ego 实例打开 `https://developer-cn.picoxr.com/vibelab/myapp/create`
   （CONSOLE_MAP 记录用户默认 Ego 实例 TaskSpace id=2 已登录；多 Agent 并行时按全局规则用
   `--ego-server-name=qa-neon-coaster` 隔离）。
2. 先填 §1.1–1.3：URL → 可见性选公开 → 粘贴**提交当天复核过的** 40 位 Commit（当前备料值 `a82d811…`，若已推送新提交则换新 SHA），等表单校验通过。
3. 填基本信息：技术栈选「其他」+ `WebXR`（或按 R1 决策改 Android Spatial）、内容类型游戏、特性标签按 §1.6、版本名称 `V0.1.0`、粘贴 §1.8 版本说明、AI IDE 选 Claude Code、AI 模型按 §1.10、队友留空。
4. 填作品信息：作品名称 `霓虹过山车 XR`、一句话 §1.13、作品简介 §1.14（首行前缀勿删）、内容标签 §1.15。
5. 上传素材：图标单文件 input 选 `neon-coaster-icon-1024x1024.png`；海报选 `neon-coaster-poster-2560x1440.jpg`；详情截图 multiple 一次选 `detail-1..7` 共 7 张；上传后逐张确认预览无裁切、顺序正确、文字清晰。
6. 其他信息：联系邮箱填用户提供的邮箱（§1.20）；视频留空（§1.19）；审核备注粘贴 §1.21。
7. 勾选协议复选框；**先点「保存草稿」或停在提交前，把整表回读/截图交用户确认**；「提交审核」由用户本人或经用户明确授权后执行（本任务不代提交）。
8. 提交后在「我的作品」记录作品 ID 与状态；若走 Android Spatial 云打包失败，在「拒绝原因」看构建日志，优先核对 R1；选「其他」则等待人工审核。

---

## 4. 待用户本人补充 / 确认的项

1. **Vibe Lab 联系邮箱**（§1.20）：用户本人填写，或确认使用 GitHub noreply `145515129+Boulea7@users.noreply.github.com`。
2. **协议勾选与最终提交**：两处平台协议/内容规范复选框须本人确认；「提交审核」按钮需用户授权。
3. **提交当天 Commit SHA**：确认并行工作流的 3 个未推送提交（及后续提交）是否推送/合并 PR #1；用当天 `git rev-parse HEAD` 替换 §1.3，并确认 `git ls-remote` 已同步。
4. **技术栈路线决策（影响审核路径）**：
   - 方案 A（本包默认）：「其他」+ `WebXR`，人工审核；需把**当前三路线、改名后**的 APK 发布到 GitHub Release（现有 v0.1.0 Release 附件是旧两路线旧品牌包，不能作为体验包），并可在审核备注补充 Release 链接。
   - 方案 B：改选「Android Spatial」走云端打包+统一签名直装；需先完成 R1 两项仓库改造（Gradle 根/子目录契约、提交预构建 `game/dist`）并本地/JDK17 干净构建通过，再推新 commit。
   请用户与正在做 cloudcheck/仓库修复的并行任务确认走哪条；本包文案对两条路线通用（仅 §1.4 与 §1.21 末句略有差异）。
5. **包名最终确认**：`dev.neoncoaster.xr` 首次提交后不可改，请用户确认（当前非模板默认、与项目文档/CI/深链一致）。
6. **Space Program 报名状态与官网联动**（CONSOLE_MAP §2）：Space Program 站无登录态，无法查是否已用报名手机号报名；需用户提供报名手机号并在 `https://spaceprogram-cn.picoxr.com/` 完成/确认报名（组长真实姓名、手机号、微信、邮箱、团队人数 1–4、团队名可用 `Boulea7`、创意简介 ≤100 字可用 §1.13 扩展）。官网作品提交表只需手机号 + 作品名（**必须填 `霓虹过山车 XR`**）+ GitHub 链接 + 「是否均已提交 Vibe Lab=是」，截止 **2026-12-19 09:00**。
7. **赛道归属**：本作是 WebXR/Three.js + 薄 Android 壳，与 Space Program 三条赛道（Android Kotlin Compose + Spatial SDK / Unity Spatial / Unity·Unreal OpenXR）的技术口径不完全对应；报名意向赛道与是否接受 WebXR 形态，建议按 `docs/iterate/NEONCOASTER_BACKLOG.md` 第 1 节第 5 条向主办方书面确认（线下真机调试期 12-04~12-18 是咨询窗口）。
8. **队友署名**（可选）：是否有队友要填（最多 3 人）。
9. **AI 字段最终核对**：在页面下拉核对 Claude Haiku 系列实际条目，或确认用自定义 `Claude Haiku/Opus`；并决定是否按仓库旧 manifest 改填 Antigravity CLI + `Gemini 4 Neon XHigh`（R7）。
10. **特性标签加勾条件**：用户在 PICO Space Pro 上做一次眼动凝视 + 捏合冒烟（或确认既有真机证据）后，决定是否加勾「视线追踪」「手势追踪」。
11. **合规口径**：仓库所有者的雇主参赛/利益冲突政策需本人按 HR/合规渠道确认（金陀螺稿第 4 节第 5 条已记录同一事项）；参赛条款要求第三方素材合法授权并列明来源，本包第 2 节台账已备齐。

---

## 5. 风险项（按严重度排序）

### R1（高，决定审核路径）：技术栈分类与 Android Spatial 云打包结构缺口

- 事实链：
  - 本作真实技术形态是 WebXR/Three.js 游戏 + 薄 Kotlin 壳，`android/app` 不依赖 PICO Spatial SDK；官方表单四预设不含 WebXR，本包默认选「其他」+ `WebXR`，对应规则库 `manual_only_tech_stacks: ["ue","godot","custom"]`——只人工审核、无云端打包直装，官方建议把安装包放 GitHub。
  - 若改选「Android Spatial」，云打包契约（`/tmp/claude-takeover/vibelab/_requirements_doc.txt:47-67`）要求「工程根目录就是仓库根目录」、根目录有 `settings.gradle(.kts)` 与 `gradlew`、`./gradlew assembleRelease` 成功、构建中不能调用 Node、Node 构建的网页产物要先构建好提交进工程。本仓现状：Gradle 工程在 `android/` 子目录（根目录无 gradlew/settings）；`game/dist/` 与 `android/app/src/main/assets/web/` 均被 `.gitignore`，`syncWebGameDist` 任务在 `game/dist/index.html` 不存在时 `onlyIf` 跳过——全新克隆云端构建出的 APK 将不含游戏产物。
  - 已验证的有利条件：`android/` 工程本身满足 wrapper 8.13、AGP 8.13.2、compile/targetSdk 35、minSdk 32、JVM 目标 11、仅 arm64-v8a、`useLegacyPackaging=false` 16KB 对齐、依赖全公开 Maven、无 mavenLocal/密钥/Node 钩子；`android/` 内 `assembleRelease` 日志 `BUILD SUCCESSFUL`（`/tmp/claude-takeover/cloudcheck/neon-coaster-assembleRelease.log`）；release 引用 debug 签名配置，AGP 可自动生成 debug 签名，满足「签名文件不存在时构建仍能成功」，平台统一签名会覆写。
  - 规则库 `/Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_rules.json:333` 记录 CLI profile 支持 `build.working_dir`（`.` 或 `android` monorepo 布局）；若走 PICO CLI 上传（用户原始需求提到的 pico-cli quickstart 路线），`android/vibelab.yaml` 可补 `working_dir: android` 并把预构建 `game/dist` 固化到仓库（或提交 `android/app/src/main/assets/web/`）。
  - 2026-12-05 凌晨有并行工作流在 `/tmp/claude-takeover/cloudcheck/` 对本仓做 vibelab_check 与 JDK17 干净构建（`neon-check-root.json` 因检查路径指向仓库根而报 repo_shape FAIL，指向 `android/` 时各项 PASS/构建成功）。
- 建议：提交前由仓库单一写入者与该并行任务对齐——要么按方案 A 走「其他」并发布新 APK Release（本包已就绪），要么按方案 B 做根目录桥接/产物提交后选 Android Spatial。**本任务按约束未改仓库**。

### R2（高，流程）：Commit SHA 是移动靶且最新提交未推送

- 备料窗口内 HEAD 至少变化 3 次（`31eaca1` → `88993df` → `7d99807`），截至 03:28 本地 `feat/station-boarding` @ `7d99807` 领先 `origin/feat/station-boarding` @ `a82d811` 三个提交（潮汐码头投递、风纹/码头阴影、路线画廊回归港画面 + 新媒体 `docs/media/tidepost-return-harbor-desktop.webp`），工作树干净；并行 Agent 仍在写入。
- 表单只接受 GitHub 上存在的 40 位 SHA 并锁定审核内容；当前可填的最新远端 SHA 是 `a82d811…`（PR #1 head，内容与本包素材/文案一致）。提交当天必须重新取 SHA 并核对远端；若并行提交在本包定稿后才推送，新提交若改了 UI/素材，建议同步复核本包图片是否仍代表最新版本（差异主要是潮汐线码头收尾，不影响已选 7 张）。
- PR #1 仍 OPEN、32 个未解决 review thread（多为 bot 线程），未合并；`main` 停在旧内容。Vibe Lab 不要求 PR 合并，填特性分支上的已推送 SHA 即可被平台拉取。

### R3（中高，IP 收口与旧发布物）：仓库历史、旧媒体与 v0.1.0 Release 仍含改名前品牌

- 可见产品文案已完成改名（雨线城/Rainline City，存档兼容），但公开仓库仍跟踪改名前媒体：`docs/media/neon-coaster-xr-poster.png`、`neon-coaster-xr-arcane-poster.png`、`city-ride-headset.webp`、`coaster-station-headset.webp`、`desktop-escape-station.webp`、`desktop-escape-pause.webp`、`neon-coaster-xr-preview.webp`（本任务逐张看图确认含旧城市名+年份字样、旧版密集 HUD，其中旧海报右侧还烤入真实透视房间背景）；GitHub Release `v0.1.0`（tag `ab339df`，2026-12-03）附件 `neon-coaster-xr-v0.1.0.apk`（12.4 MB，旧两路线旧名 debug 签名包）、`neon-coaster-xr-showcase.mp4`、旧版 banner 仍公开；初始提交信息与代码内部 track id/深链示例/桥接兜底默认值（`nightCity2077` 字样）、`android/vibelab.yaml` 的 `Cyberpunk` 标签仍在。
- 本提交包的全部粘贴文案与 10 个上传素材均已避开这些元素（§1.14/§2 核验）；但审核员若浏览仓库文件列表或 Release 页可能看到旧内容。赛事条款要求创作者对第三方 IP 权利作保证。
- 建议（属仓库改动，本任务未做）：提交前删除或替换 `docs/media/` 旧媒体（git 历史中的残留可在 PR 说明中声明已改名、旧素材不再使用）；发布当前三路线新 APK 为新 Release（如 v0.2.0）并把旧 Release 标记/说明为历史版本；评估内部 id 是否需要收口（不影响表单字段）。

### R4（中，质量与真机证据）：真机验收缺口与 PR 评审已核实回归

- kit 评审报告 `docs/handoff/reviews/neon-1.md` 针对 `a82d811` 记录 3 个已核实 Major 回归：B1 键盘快捷键在站台/暂停被 paused 守卫吞掉（鼠标/触摸正常）；B2 XR 沉浸模式内奖励/结算横幅只进 DOM toast 而 overlay 在 XR 下隐藏；B3 `mr_cockpit` 模式不再保证驱动 `immersive-ar`（手动显示选择器路径可走通，冷启动/XR 内循环/无 AR 环境路径断裂）。另有 B4 同版真机 30 分钟验收闸门（双目帧时、眼手交互、舒适度）。
- 缓解与现状：CI 三作业全绿（Web typecheck/test/build、Android test/lint/assembleDebug、16KB/R1001/零泄漏）；今日实跑测试增至 46 例；并行工作流正在修 Tidepost 收尾与云构建（新提交），B1–B3 可能在其他 worktree/提交中修复——提交前请确认所填 SHA 包含修复且 `npm test` 全绿；本包审核备注已主动披露帧率/眼手未实测的诚实边界，避免把设计目标当性能承诺。
- 主体验路径有手柄射线+扳机与鼠标/触屏完整通道，不依赖未验收的眼手通道即可完整体验三条路线。

### R5（低-中，素材来源与分辨率）：部分详情图为 CDP 捕获、第 7 张源较小

- detail 1/3/4/5 来自 CDP 无头浏览器对真实构建的截图（非真机），detail 5 含「此浏览器仅支持窗口模式」字样；detail 7 源 960×540 放大到 2560×1440。均为真实 UI/实机渲染、非 mock，规格合规且文字可读；若用户在真机补拍 2560×1440（或 16:9 高分辨率）截图，可按 `make_assets.py` 同模板替换暂存文件并更新本清单。

### R6（流程，不可逆）：包名首次提交后锁定

- `dev.neoncoaster.xr` 一旦首次提交即不能改（CONSOLE_MAP §1.4）。提交前请用户确认；本包所有文案、海报底栏、审核备注均使用该包名。

### R7（口径）：AI IDE/模型归因存在仓库内两套说法

- 仓库 `android/vibelab.yaml` 与 README 徽章、CONTEST_SUBMISSION_KIT 把初始线归因 Antigravity CLI + `Gemini 4 Neon XHigh`；PR #1 三路线/改名/站台线与本提交包由 Claude Code（多分支工作流）+ Codex（`codex/nc-eyehand`）参与完成。本包按任务口径推荐 Claude Code + `Claude Haiku/Opus`，并给出 Antigravity/Gemini 备选值；AI 字段会公开展示，最终选择与真实性由用户负责。

### R8（站点与规则）：表单/文档不一致与枚举口径

- 内容标签数量页面文案为最多 5 个（本包按 5 个准备），官方发布指南写 10 个，以页面为准；技术栈/AI IDE 自定义上限页面实测 20、旧文档写 10（本包自定义值 `WebXR` 5 字符、`Claude Haiku/Opus` 17 字符，两边都安全）；协议链接互换为站点笔误；AI 模型下拉为登录后动态虚拟列表，自定义值可直接粘贴；特性标签必须用页面复选框枚举，不能照抄 yaml 自由文本（规则库已记录 neon yaml 的 features/tags 不符合 CLI 枚举契约）。

### R9（时间窗）：截止与重试余量

- Space Program 报名与作品提交 2026-12-19 09:00（北京）截止；Vibe Lab 首次提交后若云打包/人工审核出问题需要改 commit 重提，建议 12-12 前完成首次提交。线下真机调试期 12-04~12-18（北京/上海/广州，需预约），可用于闭环 R4 真机验收。

---

## 6. 字数/规格自检汇总（Python `len()`，2026-12-05）

| 字段 | 实测长度 | 上限 | 结果 |
| --- | --- | --- | --- |
| GitHub URL | 42 | 格式校验 | OK |
| Commit ID（当前可填 `a82d811…`） | 40（纯十六进制） | 40 | OK（提交当天换 SHA） |
| 版本名称 `V0.1.0` | 6 | 50 | OK |
| 技术栈自定义 `WebXR` | 5 | 页面 20 / 文档 10 | OK |
| 作品名称 `霓虹过山车 XR` | 8 | 50 | OK |
| 一句话简介 | 53 | 80 | OK |
| 作品简介（含首行前缀、含换行） | 897 | 1000 | OK |
| 版本说明（含换行） | 755 | 1000 | OK |
| 审核备注（含换行） | 771 | 1000 | OK |
| AI IDE `Claude Code` | 11 | 下拉选项 | OK |
| AI 模型自定义 `Claude Haiku/Opus` | 17 | 20 | OK |
| AI 模型备选 `Gemini 4 Neon XHigh` | 19 | 20 | OK |
| 内容标签 ×5 | 4 / 4 / 3 / 4 / 4 | 每个 10、最多 5 | OK |
| 图标 | 1024×1024 PNG 1.04 MiB | 1024²、≤4MB | OK |
| 海报（推荐） | 2560×1440 JPG 0.43 MiB | 2560×1440、≤5MB | OK |
| 海报备选 | 2560×1440 PNG 2.83 MiB | 同上 | OK |
| 详情图 ×7 | 2560×1440 JPG 0.30–0.47 MiB | 2560×1440、≤5MB、1–7 张 | OK |

复算命令：`/tmp/lamp-assets-venv/bin/python -I /tmp/neon-vibelab/count_fields.py`
（输出 `ALL WITHIN LIMITS: True`，明细 `/tmp/neon-vibelab/counts.txt`）；
素材规格：`/tmp/lamp-assets-venv/bin/python -I /tmp/neon-vibelab/make_assets.py`（重新生成）与第 2 节实测表。

---

## 7. Space Program 2026 官网联动（Vibe Lab 之外的另一个表单）

- 站点：`https://spaceprogram-cn.picoxr.com/`；作品提交 `GET/POST /api/submit`，
  2026-12-05 实测 `open:true`，截止 `2026-12-19T01:00:00Z`（北京 09:00）。
- 作品提交表字段：报名手机号（须与报名表匹配）、关联报名团队（同手机号多记录时）、
  作品名称（≤80，填 **`霓虹过山车 XR`**，与 Vibe Lab 完全一致）、
  对应 GitHub 链接（`https://github.com/Boulea7/neon-coaster-xr`）、
  「是否均已提交 Vibe Lab」选 **是**。
- 关联标识：Vibe Lab 作品简介首行 `【PICO Space Program 参赛作品】` 已在 §1.14 就位；
  官网提交说明的复制按钮文案与该前缀要求一致（CONSOLE_MAP §2.3）。
- 报名（如尚未完成）需用户本人信息：组长真实姓名、团队人数（1–4）、开发者/团队名称（可用 `Boulea7`）、
  联系电话（11 位）、微信、联系邮箱、创意简介（≤100 字，可用 §1.13 的 53 字简介）、
  意向赛道（本作技术形态跨 WebXR/Android，建议先按第 4 节第 7 条向主办方确认归属）；
  并本人勾选《参赛条款》《隐私政策》。本包不代填、不代提交。
- 规则 PDF 提到宣传海报含 16:9 宽幅 + 1:1 方形两种；Vibe Lab 现行表单只有宽幅入口。
  本包图标为 1024×1024 方形可兼作方形物料；仓库另有 `android/assets/banner-square-1024x1024.png`
  （1024×1024，854.6 KB，潮汐邮路回归港帧）可作赛事方海报备用。

---

## 附：本稿引用的来源文件

- 应用仓库（只读，未修改）：
  - `/Users/ln/Developer/Personal/neon-coaster-xr/README.md`（能力、路线数据、操作对照表、部署、许可台账）
  - `/Users/ln/Developer/Personal/neon-coaster-xr/android/vibelab.yaml`（字段母本与旧 AI/标签口径）
  - `/Users/ln/Developer/Personal/neon-coaster-xr/android/app/build.gradle.kts`（applicationId、version、SDK、签名、同步任务）
  - `/Users/ln/Developer/Personal/neon-coaster-xr/android/app/src/main/AndroidManifest.xml`（权限、PICO 窗口/图标元数据、浏览器 queries）
  - `/Users/ln/Developer/Personal/neon-coaster-xr/android/app/src/main/res/values{,-zh-rCN}/strings.xml`（作品名）
  - `/Users/ln/Developer/Personal/neon-coaster-xr/android/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png`（图标源）
  - `/Users/ln/Developer/Personal/neon-coaster-xr/android/assets/banner-wide-2560x1440.png`、`banner-square-1024x1024.png`（海报/方图源）
  - `/Users/ln/Developer/Personal/neon-coaster-xr/docs/CONTEST_SUBMISSION_KIT.md`、`docs/media/*`（素材与核验清单）
  - `/Users/ln/Developer/Personal/neon-coaster-xr/game/src/core/xrInput.ts`（手柄/凝视/捏合输入链）
  - `/Users/ln/Developer/Personal/neon-coaster-xr/.github/workflows/ci.yml`（CI 事实）
- 评审与协调文档（kit 仓）：
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/reviews/neon-1.md`（PR #1 四份评审合并报告，B1–B4）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/iterate/NEONCOASTER_BACKLOG.md`（现状/阻断/IP 收口清单）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/compliance/neon-coaster.md`（上架合规与签名/资质口径）
  - `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/jty-2026/neon-coaster-xr.md`（金陀螺稿与旧素材核验结论）
- 平台实测留底：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`、`_requirements_doc.txt`、`_publish_guide.txt`；
  规则库 `/Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_rules.json`；
  干净帧来源包 `/tmp/claude-takeover/pr-media/Boulea7_neon-coaster-xr_1/`（`png/`、`head-verification/`、`frames/`）；
  云构建检查留底 `/tmp/claude-takeover/cloudcheck/neon-check-root.json`、`neon-coaster-assembleRelease.log`。
- 同组合集 Vibe Lab 申报稿格式参考：
  `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/vibelab/{openstereo,focusspace,cloudbreath,meme-museum,gaze-repel,spatialfiles,slidespace,photospace,fitcounter,tracing-table}-xr.md`。
- 本包产物：
  - 本文件：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/vibelab/neon-coaster-xr.md`
  - 上传素材暂存：`/Users/ln/Developer/Personal/_assets/vibelab/neon-coaster-xr/`（10 个文件）
  - 字数脚本与输出：`/tmp/neon-vibelab/count_fields.py`、`/tmp/neon-vibelab/counts.txt`
  - 素材合成脚本：`/tmp/neon-vibelab/make_assets.py`（源帧接触印样 `/tmp/neon-vibelab/source-contact-sheet.jpg`）
