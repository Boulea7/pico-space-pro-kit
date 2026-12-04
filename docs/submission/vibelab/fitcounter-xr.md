# FitCounter 健身计数 — PICO Vibe Lab 新建作品提交包（逐字段可粘贴）

> 用途：在 <https://developer-cn.picoxr.com/vibelab/myapp/create>「发布新作品」表单中逐字段填写、上传素材。
> 表单实测地图（2026-12-05 只读实测，含字段限制、选项、上传控件与截图索引）：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`。
> 事实来源仓库：`/Users/ln/Developer/Personal/fitcounter-xr`（GitHub：<https://github.com/Boulea7/fitcounter-xr>，`gh` 实测 visibility=PUBLIC）。
> 核对日期：2026-12-05。所有字数均用 `/tmp/lamp-assets-venv/bin/python -I`（Python + Pillow 13.0.0）实测；中文字符均在 BMP，Python `len` 等同网页 JS `string.length`。
> 本稿不含姓名、手机号、邮箱等个人信息；登录、勾选协议、上传与「提交审核」均由用户本人完成。**本次准备未修改 `fitcounter-xr` 仓库内任何文件**，只在本 kit 仓库新增本稿。
>
> **2026-12-05 交叉评审修订（PICO 审核员 / 比赛评委视角，Python + Pillow 复测，记录见 §8）**：一句话简介升级为 65/80 字钩子版（原 yaml 47 字版保留为 CLI 底稿）；§1.4 审核备注扩写为 853/1000 字，显式给出凝视悬停捏合与手柄射线的 3 分钟测试动作；全部字数、10 张素材尺寸/体积/SHA-256 前缀、Git SHA 复测与本稿表内数字逐项一致；在 `/Users/ln/Developer/Personal/_assets/vibelab/fitcounter-xr/` 建立 10 个有序暂存副本（与仓库 `store/` 逐字节相同）并新增 1 张眼手交互标注增强图 `detail-6-interaction-annotated-2560x1440.jpg`（2560×1440，376,815 B，sha12 `17633ddc7620`），用于补齐「截图未见眼手交互」的唯一证据缺口。

---

## 0. 一页速填（按表单从上到下顺序）

| 表单字段 | 直接填入 / 选择 |
| --- | --- |
| GitHub 仓库地址 | `https://github.com/Boulea7/fitcounter-xr` |
| 仓库可见性 | **公开** |
| GitHub Commit ID | `44353c1a2fb6eb1ebf462040b7d750e5c0e25680`（提交当天按 §5-R1 复核更新） |
| 技术栈 | **Android Spatial**（单选） |
| 内容类型 | **应用**（单选） |
| 特性标签 | 勾选 **手柄**（页面选项原文即「手柄」，见 CONSOLE_MAP §1.3）；其余暂不勾，口径见 §1.5 |
| 版本名称 | `1.0` |
| 版本说明 | 粘贴 §1.3 整块（883 字） |
| AI IDE | **Claude Code**（下拉预设项，单选） |
| 主要 AI 模型 | 下拉搜索 `Claude` 选 Claude 系列条目；自定义兜底 `Claude Haiku/Sonnet`（19 字） |
| 队友 | 留空（选填） |
| 作品名称 | `FitCounter 健身计数` |
| 一句话简介 | `动一下，就数到：离线开源的 PICO 空间健身计数器，头与双手柄 6DoF 自动计数，覆盖 16 个动作，中英双语，数据全在本机。`（**65/80**，交叉评审钩子版；yaml 原 47 字版见 §1.1-13） |
| 作品简介 | 粘贴 §1.2 整块（925 字，首行已是 `【PICO Space Program 参赛作品】`） |
| 内容标签 | 预设 **实用工具** + 自定义 **健康生活 / 健身计数 / 运动健身 / 居家锻炼**（共 5 个） |
| 作品图标 | 上传暂存目录 `01-icon-1024x1024.jpg`（= 仓库 `store/icon-1024.jpg`，1024×1024，60,298 B） |
| 宣传海报 | 上传暂存目录 `02-poster-2560x1440.jpg`（= 仓库 `store/poster-2560x1440.jpg`，2560×1440，259,658 B） |
| 详情页视频 | 不上传（选填，仓库无视频） |
| 详情页截图 | 按序多选暂存目录 `03-detail-1-…jpg` … `09-detail-7-…jpg`（7 张，均 2560×1440，与仓库 `store/detail-1..7.jpg` 逐字节相同）；**若要让截图直接体现眼手交互，第 6 张改传同目录 `detail-6-interaction-annotated-2560x1440.jpg`**（见 §2.3） |
| 联系邮箱 | **用户本人填写**（本稿留空，见 §4-1） |
| 审核备注 | 粘贴 §1.4 整块（**853 字**，交叉评审扩写版） |
| 提交须知 | 本人勾选《创作者平台用户协议》《创作者平台隐私政策》两个复选框后提交 |

---

## 1. 逐字段内容、字数与来源

### 1.1 字段总表

| # | 字段（页面顺序） | 内容 | 字数 / 规格实测 | 来源文件 / 命令 |
| --- | --- | --- | --- | --- |
| 1 | GitHub 仓库地址（必填，发布后不可改） | `https://github.com/Boulea7/fitcounter-xr` | 匹配 `^https://github\.com/[A-Za-z0-9-]+/[A-Za-z0-9._-]+$` | `vibelab.yaml` `build.repo_url`；`git remote get-url origin` |
| 2 | 仓库可见性（输入合法地址后出现） | 公开 | `gh repo view Boulea7/fitcounter-xr --json visibility` → `PUBLIC`，pushedAt 2026-12-04T10:49:38Z | GitHub 实测 |
| 3 | GitHub Commit ID（必填，40 位十六进制） | `44353c1a2fb6eb1ebf462040b7d750e5c0e25680` | 40 位；`git rev-parse HEAD`；与 `origin/main` 完全一致；提交时间 2026-12-04 18:46:15 +0800；工作树 0 改动；与 `pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md` 首次发布台账同 SHA | `git rev-parse HEAD`、`git ls-remote origin refs/heads/main` |
| 4 | 技术栈（必填单选） | Android Spatial | 页面选项原值：Android Spatial / Unity / UE / Godot / 其他 | `vibelab.yaml` `build.tech_stack: android_spatial`；工程为 Kotlin + Compose + PICO Spatial BOM 6.3.4 |
| 5 | 内容类型（必填单选） | 应用 | 非游戏：健身工具/训练记录 | `vibelab.yaml` `category: application` |
| 6 | 特性标签（必填多选，至少 1 项） | 勾选「手柄」 | 1 项，满足下限 | `vibelab.yaml` `build.features: [controller_support]`；理由与增勾条件见 §1.5、§5-R4 |
| 7 | 版本名称（必填 ≤50 字符） | `1.0` | 3/50 | `app/build.gradle.kts` 第 16 行 `versionName = "1.0"`；`vibelab.yaml` `version.name: "1.0"`。`versionCode = 1` 由平台覆写，无需填写 |
| 8 | 版本说明（必填 ≤1000 字符） | 见 §1.3 粘贴块 | **883/1000**（含换行；去换行 878） | `vibelab.yaml` `version.notes`（WP1–WP9 完整功能包说明） |
| 9 | AI IDE（必填单选） | Claude Code | 下拉预设项，无需走「其他」自定义（自定义上限页面实测 20 字符） | `vibelab.yaml` `build.ai_tool: "Claude Code"`；本仓库由 Claude Code 工作流生产（11 个提交作者均为 Boulea7；仓内 docs/README/yaml 无 Codex 使用记录） |
| 10 | 主要 AI 模型（必填单选，可搜索/自定义 ≤20 字符） | 优先在下拉搜索 `Claude` 选择与实际链路一致的 Claude 条目；自定义填 `Claude Haiku/Sonnet` | 自定义值 **19/20** 字符 | 实际生产链路：工作流脚本扇出子代理（haiku 为主力）+ Claude Code 主会话集成与门禁验证（sonnet/opus 用于关键步骤）；`vibelab.yaml` `build.ai_model` 长句是团队/CLI 记录（约 40 字），**不能**直接粘进网页自定义框 |
| 11 | 队友（选填，最多 3 人，每人 ≤20 字符，纯文本不绑账号） | 留空 | — | `vibelab.yaml` `teammates: []`；若 Space Program 队有真人队友，由用户本人决定是否填写（AI 代理不属于队友） |
| 12 | 作品名称（必填 ≤50 字符） | `FitCounter 健身计数` | **15/50** | `vibelab.yaml` `app.name`；须与 Space Program 官网作品确认、飞书预约表完全同名 |
| 13 | 一句话简介（必填 ≤80 字符） | 网页用交叉评审钩子版：`动一下，就数到：离线开源的 PICO 空间健身计数器，头与双手柄 6DoF 自动计数，覆盖 16 个动作，中英双语，数据全在本机。`；CLI / `vibelab.yaml` 原句：`离线开源的 PICO 空间健身计数器：头与双手柄 6DoF 自动计数，中英双语，数据全在本机。` | 新版 **65/80**；yaml 原句 **47/80** | 新版由 §8 评审把海报主标题「动一下，就数到」前置为钩子，事实与 `vibelab.yaml` `app.slogan` 一致；「覆盖 16 个动作」对应 A/B/C 三级共 16 模板，不宣称 16 个全部自动计数 |
| 14 | 作品简介（必填 ≤1000 字符，富文本/Markdown 子集，首行必须为参赛前缀） | 见 §1.2 粘贴块（网页收紧版） | **925/1000**（含换行；去换行 916）；首行逐字等于 `【PICO Space Program 参赛作品】` | 据 `vibelab.yaml` `app.description`（原文 994/1000，CLI 路线用）收紧，事实无增减 |
| 15 | 内容标签（必填，页面实测最多 5 个、单个 ≤10 字符） | 预设 `实用工具`；自定义 `健康生活`、`健身计数`、`运动健身`、`居家锻炼` | 共 **5** 个；每个 **4/10** 字 | 页面默认字典（办公效率/实用工具/教育学习/社交生活/影音娱乐/策略解谜/角色扮演/休闲益智/动作射击/竞技娱乐/其他）+ 自定义；注意不要选下拉里混入的 `vibelab_server_vibe_app_tag_*` 未翻译 key（见 §1.5） |
| 16 | 作品图标（必填，1:1 1024×1024，jpg/jpeg/png，≤4MB） | `store/icon-1024.jpg` | 1024×1024 JPEG RGB，**60,298 B（58.9 KiB）** | `vibelab.yaml` `app.icon`；`store/README.md`；Pillow 实测 |
| 17 | 宣传海报（必填，横版 16:9 2560×1440，jpg/jpeg/png，≤5MB） | `store/poster-2560x1440.jpg` | 2560×1440 JPEG RGB，**259,658 B（253.6 KiB）** | `vibelab.yaml` `app.landscape`；Pillow 实测 |
| 18 | 详情页视频（选填，最多 3 组；mp4 ≤500MB 1080p/1440p，每组配 2560×1440 封面） | 不添加 | 全仓无 .mp4/.mov/.webm；`videos: []` | `vibelab.yaml` `app.videos: []`；真机实录待用户按 `docs/SOAK_CHECKLIST.md` 录制 |
| 19 | 详情页截图（必填 1–7 张，16:9 2560×1440，jpg/jpeg/png，单张 ≤5MB） | 按序上传 `store/detail-1.jpg` → `detail-7.jpg` | 7 张全部 2560×1440 JPEG，189,731–293,974 B（185–287 KiB） | `vibelab.yaml` `app.detail_images`；清单见 §2 |
| 20 | 联系邮箱（无红星但提示务必填写，≤50 字符邮箱格式） | **【用户本人填写】** | 待补 | 任务要求留空；用于作品反馈与平台通知 |
| 21 | 审核备注（选填 ≤1000 字符，写给审核员） | 见 §1.4 粘贴块（2026-12-05 交叉评审扩写版） | **853/1000**（含换行；去换行 847）；旧版 767/761 | 本包新拟并经 §8 评审扩写：步骤 1/2 增加凝视悬停高亮→捏合与手柄射线的具体测试动作；事实依据 `README.md`、`docs/ROADSHOW.md`、`vibelab.yaml` `review_notes` |
| 22 | 提交须知 | 本人勾选两个协议复选框 | 必勾 | `CONSOLE_MAP.md` §1.3；页面两个协议链接文字互换是站点笔误，不影响勾选 |

### 1.2 作品简介 — 网页表单粘贴块（925 字，含首行参赛前缀）

> 粘贴到「作品简介」富文本编辑器。首行前缀是 Space Program 把 Vibe Lab 作品与官网参赛提交关联的唯一标识，必须保留在最前面。若编辑器把 Markdown 列表转成富文本列表属正常；字符数按粘贴文本实测 925。

```text
【PICO Space Program 参赛作品】
FitCounter 健身计数是面向 PICO Space Pro（PICO OS 6 / Spatial SDK 6.3.4）的离线、无账号、MIT 开源空间运动计数与训练记录应用。计数只消费头部 HMD 与双手柄 6DoF 位姿流，不用相机、裸手关节或身体追踪器；Manifest 零权限、无网络、无蓝牙，数据全在本机。

- 16 个通用动作分三级：A 自动 8 个（深蹲、开合跳、高抬腿、弯举、肩推、侧平举、直拳、平板），按幅度/时长/滞回检测完整周期，16 条黄金轨迹逐次命中；B 校准 6 个（俯卧撑、卷腹、跳绳、弓步、硬拉划船、波比），三步个人校准；C 手动/计时 2 个（臀桥、拉伸）。
- 完整闭环：次数 1–100、组数 1–10、组间休息 15–300 秒自动倒计时与跳过；逐次计数带置信度，支持每组 +/- 有界修正、标记不确定、手动 +1；7 个固定种子合成提示音与 HyperSense 短触觉均可关闭，低置信不脉冲且降音量；按 MET 与体重估算卡路里并明确标注估算，含健康免责声明。
- 四个空间表面：W1 主控制台 1180×760dp、W2 统计窗 760×860dp（近 7 日柱、42 周日历、动作分布、波形、20 条会话）、设置子窗、Stage HUD 与底部胶囊；凝视+捏合、手柄射线、物理键盘三通道等价，热区≥60dp，中英双语即时切换。
- 原子 JSON 存储加 .bak 与损坏隔离，支持系统 SAF 导出 CSV/JSON 与一键清空；内置合成轨迹演示模式，无手柄或模拟器也能走通完整计数闭环。
- 质量：Kotlin 2.1.20 + Compose + PICO Spatial BOM 6.3.4；236 个 JVM/Robolectric 测试全绿（含 17 帧真实 Compose 截图与 45 分钟确定性浸泡），spatial-lint strict 0 error，仓内 Vibe Lab 自检 FAIL 0。

仓库：https://github.com/Boulea7/fitcounter-xr （MIT License）。
```

> 备选（CLI 路线 / `vibelab.yaml` 原文，994 字）：`vibelab.yaml` 的 `app.description` 与上块事实一致、多了每条能力的展开与 Markdown 链接 `[FitCounter on GitHub](https://github.com/Boulea7/fitcounter-xr)`；若走 `@picoxr/pico-release-cli-cn` 一键上传则用 yaml 原文（CLI zod 上限也是 1000，实测 994 通过仓内校验器）。网页表单建议用上面的 925 字收紧版，给富文本计数口径留余量。

### 1.3 版本说明 — 粘贴块（883 字，与 `vibelab.yaml` `version.notes` 一致）

```text
FitCounter 1.0（WP1-WP9 完整功能包）：
- 工程基线：Gradle 8.13/AGP 8.13.2/Kotlin 2.1.20/Compose Compiler 2.1.20/PICO Spatial BOM 6.3.4 七模块，minSdk32/target35、arm64-v8a、16KB 对齐；离线 testDebugUnitTest 236 测试全绿、assembleDebug/Release/AndroidTest 通过。
- 计数内核：零 Android 依赖纯 Kotlin 状态机 + 6DoF 重采样/滤波/通道选择，16 模板 A/B/C 分级，16 黄金+10 对抗确定性轨迹夹具与合成演示驱动；三步校准、置信度、有界修正、MET 卡路里。
- 会话与数据：组/休息/暂停/跳过/提前结束/结算状态机；FitLogStore 原子写+.bak+损坏隔离、DebouncedSaver、CSV/JSON 经 SAF 导出、SharedPreferences；FitStats 近 7 日/42 周历/分布/波形/列表。
- 界面与空间：纯白液态玻璃 FitTokens（对比 >=4.5:1、命中 >=60dp）、完整中英双语键表与字面量守卫；W1 1180x760、W2 fit_stats 760x860、设置子窗、Stage fit_session_stage、Augment；Roborazzi 17 帧真实 Compose 截图。
- WP9 反馈与品牌：gen_cues.py 固定种子 7 个 WAV + SHA 清单与 CueSchedule/CuePlayer；SpatialFitHaptics HyperSense 事件表与 ZeroHover 注入四容器；make_app_icons/make_store_assets 生成 R1001 七层与 10 张商店 JPG；三份法律文档与 check-ip-gate/zero-leak-audit/verify-licenses 三门禁接入 CI。
```

### 1.4 审核备注 — 粘贴块（853 字，交叉评审扩写版，写给审核员：怎么体验、是否需要伴侣/网络、测试账号）

```text
审核员您好，FitCounter 健身计数是 PICO Space Pro 原生 Android Spatial 应用，平台按所填 Commit 云端构建并统一签名。应用完全离线：Manifest 零权限、无网络、无账号、无测试账号，不需要电脑伴侣或网络，头显独立运行。

体验路径（约 3 分钟）：1）应用列表打开「FitCounter 健身计数」，首次进入显示健康免责声明——戴上头显把视线停在「同意」按钮上，控件出现系统悬停高亮后捏合即可（手柄射线扣扳机、键盘 Enter 等价）；2）W1 主控制台默认选中「深蹲 12 次×3 组」，用凝视捏合或手柄射线点选 16 个动作模板（卡面标注 A 自动 8 / B 校准 6 / C 手动 2），并调整次数、组数与组间休息；3）打开「合成轨迹演示」开关（键盘按 D）后点开始，无需手柄或追踪即可走通完整闭环：Stage 大计数环逐次递增，伴随升调提示音与短触觉，组完成自动进入休息倒计时（可跳过），3 组后进入结算页，可 +/- 修正并保存；4）点顶栏「统计」打开 W2，查看近 7 日柱状、42 周打卡日历、动作分布与最近会话，可经系统 SAF 导出 CSV/JSON；5）右上角 English 即时切换中英；设置内可调三档字号、高对比实底、音效与触觉开关。

真机正常路径：佩戴头显并开启双手柄，A 级 8 个动作（深蹲、开合跳、高抬腿、弯举、肩推、侧平举、直拳、平板）可直接开始，计数来自头部与双手柄 6DoF 位姿的周期信号；B 级 6 个动作先做约 10 秒三步校准；所有操作均有凝视+捏合、手柄射线、物理键盘三条等价通道，命中目标≥60dp。

如实说明：详情图是应用真实 Compose 界面在 JVM 上的渲染帧而非头显实拍；计数引擎由 236 个单元测试与 26 条固定种子轨迹夹具锁定，真机 30 分钟浸泡与准确率标定按仓库 docs/SOAK_CHECKLIST.md 由开发者在 Space Pro 执行，README 已标注。
```

> 末段「如实说明」建议保留（与仓库 README/ROADSHOW 诚实口径一致，避免审核员把渲染帧误认成真机照片）；若用户希望审核备注只讲体验，可删掉最后一段（新版删后 704 字含换行 / 700 字不含，仍 ≤1000；旧版删后为 618 字）。扩写只在步骤 1、2 增加了审核员可当场执行的凝视悬停捏合与手柄射线动作，事实口径与 §3、§1.5 一致，未新增任何未实现能力。

### 1.5 特性标签与内容标签的勾选口径

**特性标签（页面 9 个选项，至少 1 项）**：`体感追踪 / 手势追踪 / 视线追踪 / 表情模拟 / Avatar / 混合现实 / 混合现实捕捉 / 手柄 / 不支持上述任何特性`。

- **本次推荐只勾「手柄」**：计数内核消费头部 HMD + 双手柄 6DoF 位姿，手柄射线是三条等价输入通道之一，`vibelab.yaml` 已声明 `controller_support`，证据最硬。
- **「视线追踪」「手势追踪」暂不勾**：W1/W2/设置/Stage 的凝视高亮 + 捏合经由 PICO Spatial 标准 Compose 控件链（`spatialHoverEffect()` + `clickable`）由系统承载，物料与 detail-6 英文副标题已写明 `gaze-pinch` 可达每个动作；但眼动/捏合成功率与滑块拖拽尚未在 Space Pro 真机完成输入矩阵验收（README「真机状态」、`docs/SOAK_CHECKLIST.md` 均列为待办）。若用户提交前已在真机验证凝视+捏合全流程，可增勾这两项——应用本身不申请眼动/手部权限、不读取关节数据，增勾属于「支持的交互方式」申报，不改变计数边界。
- **不要勾**：体感追踪（无身体追踪器，计数明确不用）、混合现实/混合现实捕捉（纯 Planar 窗口 + Stage 面板，无透视 MR/空间捕捉特性）、表情模拟、Avatar；更不能勾「不支持上述任何特性」（手柄确定支持）。
- 这与 kit 内 focusspace、tracing-table 等兄弟申报稿的保守口径一致（真机验收后再增勾）。

**内容标签（页面实测最多 5 个、每个 ≤10 字）**：选 1 个中文预设「实用工具」，再加 4 个自定义中文标签 `健康生活`、`健身计数`、`运动健身`、`居家锻炼`（均 4 字）。下拉虚拟列表里混有未翻译的 `vibelab_server_vibe_app_tag_productivity`、`vibelab_server_vibe_app_tag_social_lifestyle` 等 i18n key 条目，**选中文显示项，不要选原始 key**。`vibelab.yaml` CLI 路线的 `tags: [vibelab_server_vibe_app_tag_social_lifestyle]` 是 CLI 枚举键（对应「社交生活/生活方式」语义），与网页手填的中文标签不冲突；网页以本稿 5 个为准。

---

## 2. 素材清单（2026-12-05 用 Pillow 逐项实测 + 逐张 Read 目视核验）

所有素材的事实源在仓库 `/Users/ln/Developer/Personal/fitcounter-xr/store/`（下表路径与 SHA 均对该目录复测）。2026-12-05 交叉评审已按 kit 兄弟申报稿（focusspace、tracing-table 等）的统一约定，在 `/Users/ln/Developer/Personal/_assets/vibelab/fitcounter-xr/` 建立**上传暂存目录**：`01`–`10` 为仓库素材的逐字节有序副本（文件名前缀即上传顺序，SHA 与源文件一致），另有 1 张交叉评审新增的眼手交互标注增强图（见 §2.3）。上传时直接在文件选择器进入暂存目录按文件名顺序选取即可；也可仍按下列仓库路径选取，两者内容相同（增强图除外）。**9 个必传素材尺寸/格式/体积全部合规，无需转码**。

| 用途 | 仓库相对路径（绝对路径前缀 `/Users/ln/Developer/Personal/fitcounter-xr/`） | 实测尺寸 | 格式 | 体积（字节 / KiB / MiB） | 平台上限 | 自检 |
| --- | --- | --- | --- | --- | --- | --- |
| 作品图标 | `store/icon-1024.jpg` | 1024×1024（1:1） | JPEG RGB，无 EXIF | 60,298 / 58.9 / 0.06 | 1024×1024；jpg/png；≤4 MB | PASS |
| 横版宣传海报（必传） | `store/poster-2560x1440.jpg` | 2560×1440（16:9） | JPEG RGB | 259,658 / 253.6 / 0.25 | 2560×1440；≤5 MB | PASS |
| 详情图 1（深蹲 Stage 英雄帧） | `store/detail-1.jpg` | 2560×1440 | JPEG RGB | 193,346 / 188.8 / 0.18 | 1–7 张；2560×1440；单张 ≤5 MB | PASS |
| 详情图 2（W1 16 模板网格+配置） | `store/detail-2.jpg` | 2560×1440 | JPEG RGB | 254,705 / 248.7 / 0.24 | 同上 | PASS |
| 详情图 3（三步校准） | `store/detail-3.jpg` | 2560×1440 | JPEG RGB | 189,731 / 185.3 / 0.18 | 同上 | PASS |
| 详情图 4（组间休息+结算修正双卡） | `store/detail-4.jpg` | 2560×1440 | JPEG RGB | 208,153 / 203.3 / 0.20 | 同上 | PASS |
| 详情图 5（W2 统计窗图表/日历） | `store/detail-5.jpg` | 2560×1440 | JPEG RGB | 225,379 / 220.1 / 0.21 | 同上 | PASS |
| 详情图 6（中英双语双窗） | `store/detail-6.jpg` | 2560×1440 | JPEG RGB | 293,974 / 287.1 / 0.28 | 同上 | PASS |
| 详情图 7（设置/无障碍/合成演示） | `store/detail-7.jpg` | 2560×1440 | JPEG RGB | 272,362 / 266.0 / 0.26 | 同上 | PASS |
| 方形海报（Vibe Lab 表单无入口；赛事规则 PDF 要求 1:1，留作 Space Program/路演/其他渠道） | `store/square-poster-1024.jpg` | 1024×1024 | JPEG RGB | 82,421 / 80.5 / 0.08 | 1024×1024；≤5 MB | PASS（额外备用） |

SHA-256 前 12 位（完整性留底）：icon `1c438f6d30ac`；poster `20081d7268b5`；detail-1 `507d0afd4c6b`；detail-2 `07b8d4f055b8`；detail-3 `b4b1e1d0d1ff`；detail-4 `6b8cc1c8ee33`；detail-5 `f5ddbe97af93`；detail-6 `66baa2c535f4`；detail-7 `1341852599c0`；square `187465655f7a`。

**逐张 Read 目视核验结论（任务要求的四项排查全部通过）**：

1. **无旧第三方 IP 文字**：全部画面只有自有品牌 `FitCounter 健身计数`、通用动作名（深蹲/开合跳/俯卧撑等）与功能文案；无 Kiroshi、ctOS、三体/智子/面壁者、Night City/2077、Hogwarts 等任何对标 IP 名。仓内 `bash scripts/check-ip-gate.sh` 同步通过（`IP gate passed`，退出 0）。
2. **无近黑大面积底**：9 张图均为纯白液态玻璃版式 + 极淡暖/冷渐变边角 + 能量橙/青点缀；深色仅用于正文文字和图表小条（如动作分布里 20% 的一根深色条），不存在大面积近黑背景。
3. **无半截文字/半切标签**：逐张全图检查并对 detail-2/5/6 的裁剪边缘做了 1:1 裁剪放大复查——detail-2 底部「训练参数 / 目标次数」完整；detail-5 日历第二行单元格为完整圆角；detail-6 底部 `8/12/15/20 reps` 分段四项完整；detail-7 设置裁剪由生成器限定 crop 0.238–0.44 避开半切标签。detail-3 卡内「保持起始姿势 1 秒…」的省略号是应用倒计时自身文案，不是合成截断。
4. **无真实房间与他人隐私画面**：所有画面是应用自身 Compose UI 的渲染帧与矢量图标/图表，没有任何实拍环境、人物、屏幕反光或个人信息。

**素材来源性质（重要，避免误传）**：`store/detail-*.jpg` 与海报由 `tools/make_store_assets.py`（Pillow 确定性管线，字体 `tools/fonts/NotoSansSC-VF.ttf`，SIL OFL 1.1）把 `store/screens/real-fit-*.png` 合成到 2560×1440 版式。`real-fit-*.png` 的 `real` 指「Roborazzi/Robolectric 在 JVM 上渲染**真实 Compose 树**」，**不是 PICO 头显真机截图**；且原始帧尺寸不是 16:9 2560×1440（如 `real-settings-a11y-zh.png` 840×6400、`real-stats-populated-zh.png` 1520×4600、`real-fit-desk-zh.png` 2360×1520、`real-fit-calibration-zh.png` 2560×1800），**不要直接把 `store/screens/` 里的 PNG 传进表单**（尺寸/比例不合规）；表单只传 §2 表中的 `store/*.jpg`。真机 soak 完成后按 `docs/SOAK_CHECKLIST.md` 补拍真机 2560×1440 帧与实录视频，再以「更新版本」替换素材（届时版本名称必须换新）。

**上传操作提示**：图标、海报各是单文件 `input[type=file]`；详情截图是 multiple 控件，可一次多选（在暂存目录按 `03`→`09` 的文件名顺序点选，或在仓库 `store/` 选 `detail-1.jpg`…`detail-7.jpg`；注意选择顺序即展示顺序，按叙事 1→7）。表单有前端裁剪/压缩但源图已精确合规，无需依赖裁剪。

### 2.3 交叉评审暂存目录与眼手交互增强图（2026-12-05 新增）

交叉评审以 PICO 审核员/评委视角逐张 Read 了 9 张正式素材，结论：**多窗口证据充分**（detail-4 休息+结算双卡、detail-6 W1+W2 双窗、detail-7 设置窗+W1、海报多窗口胶囊），但**眼手交互此前只有文字证据**（海报胶囊「凝视捏合 / 手柄 / 键盘等价」、detail-6 英文副标题 `Keyboard, controller ray and gaze-pinch reach every action.`、detail-1「双柄信号 · 60 Hz」状态），7 张图里没有任何凝视悬停环、手柄射线或捏合指向的视觉表达。为此在暂存目录补齐有序副本并新制 1 张交互标注图：

| 暂存文件（目录 `/Users/ln/Developer/Personal/_assets/vibelab/fitcounter-xr/`） | 对应仓库源 / 说明 | 实测规格 | 体积 | SHA-256 前 12 |
| --- | --- | --- | --- | --- |
| `01-icon-1024x1024.jpg` | `store/icon-1024.jpg` 逐字节副本 | 1024×1024 JPEG | 60,298 B | `1c438f6d30ac` |
| `02-poster-2560x1440.jpg` | `store/poster-2560x1440.jpg` 逐字节副本 | 2560×1440 JPEG | 259,658 B | `20081d7268b5` |
| `03-detail-1-stage-squat-hero.jpg` | `store/detail-1.jpg` 逐字节副本 | 2560×1440 JPEG | 193,346 B | `507d0afd4c6b` |
| `04-detail-2-w1-templates-config.jpg` | `store/detail-2.jpg` 逐字节副本 | 2560×1440 JPEG | 254,705 B | `07b8d4f055b8` |
| `05-detail-3-calibration-3step.jpg` | `store/detail-3.jpg` 逐字节副本 | 2560×1440 JPEG | 189,731 B | `b4b1e1d0d1ff` |
| `06-detail-4-rest-summary-correction.jpg` | `store/detail-4.jpg` 逐字节副本 | 2560×1440 JPEG | 208,153 B | `6b8cc1c8ee33` |
| `07-detail-5-w2-stats-calendar.jpg` | `store/detail-5.jpg` 逐字节副本 | 2560×1440 JPEG | 225,379 B | `f5ddbe97af93` |
| `08-detail-6-bilingual-dual-window.jpg` | `store/detail-6.jpg` 逐字节副本（双语双窗原版） | 2560×1440 JPEG | 293,974 B | `66baa2c535f4` |
| `09-detail-7-settings-a11y-demo.jpg` | `store/detail-7.jpg` 逐字节副本 | 2560×1440 JPEG | 272,362 B | `1341852599c0` |
| `10-square-poster-1024.jpg` | `store/square-poster-1024.jpg` 逐字节副本（Space Program 1:1 备用） | 1024×1024 JPEG | 82,421 B | `187465655f7a` |
| `detail-6-interaction-annotated-2560x1440.jpg` | **交叉评审增强图（可选替换第 6 张）**：底图与 detail-6 同源（`store/screens/real-fit-desk-en.png` + `real-stats-en.png` 顶部裁剪，均为真实 Compose 渲染帧，像素未改），叠加①凝视悬停环（自动检测真实选中的深蹲卡橙色边框）、②手柄射线+箭头指向 W1 顶栏统计图标与手柄线稿、③键盘标记落在真实选中的 12 reps 分段，底部三通道图例与诚实脚注 | 2560×1440 JPEG RGB，无 EXIF | 376,815 B（0.36 MiB，≤5 MB） | `17633ddc7620` |

增强图由 `/tmp/fitcounter_review/make_asset.py` 生成（以 `python -I` 运行，复用仓库 `tools/make_store_assets.py` 的背景/字体/卡片/药丸/存盘助手与 `tools/fonts/NotoSansSC-VF.ttf`，Pillow 13.0.0；脚本只只读仓库、只写暂存目录，未改动 `fitcounter-xr` 仓库任何文件），生成后已逐张 Read 目视复查（编号不遮正文、射线指向正确、无半切文字）。

**上传口径（二选一，均合规）**：

- **默认（与锁定 Commit 物料逐字节一致）**：详情图按序传暂存 `03`–`09`（即仓库 detail-1..7 原版）；眼手交互由 §1.4 扩写备注引导审核员在真机当场验证，海报/detail-6 的文字声明保留。
- **强化视觉证据（推荐用于比赛评委浏览列表）**：第 6 张不传 `08-detail-6-bilingual-dual-window.jpg`，改传 `detail-6-interaction-annotated-2560x1440.jpg` 并放在第 6 个选择位；该图同时保留 W1+W2 双窗与中英界面，多窗口证据不丢失，且图内脚注已声明「彩色编号、虚线与图标为交互通道标注，非头显实拍」，与 §1.4 末段诚实口径一致。若用户后续在 Space Pro 完成真机输入矩阵验收（§1.5/R4），最优解仍是按 `docs/SOAK_CHECKLIST.md` 补拍真机凝视/射线帧走版本更新替换。

---

## 3. 「眼动 + 捏合」在本应用里到底怎么用（文案事实底稿）

审核备注与简介已概括；供用户在表单 AI 润色、飞书文档或现场演示时保持同一口径。事实依据：`README.md`「输入对照表」、`docs/ROADSHOW.md` §1–2、`app/src/main/kotlin/io/github/boulea7/fitcounter/ui/` 与 `spatial/`。

- **凝视 + 捏合路径**：佩戴 PICO Space Pro 后，视线落在任意可点控件（模板卡、次数/组数/休息分段、滑块、开始/暂停/+/−/统计/设置等）上，控件出现 Spatial 标准 hover 高亮，捏合（系统手势）即激活；与手柄射线扣扳机、物理键盘是**同一批控制器意图**，三条通道等价，每个 gaze/pinch 动作都有键盘与手柄兜底。所有可点目标 ≥ 60 dp、间距 ≥ 16 dp。
- **计数不靠眼动/手势数据**：计数引擎只消费头部 HMD 与双手柄的 6DoF 位姿周期信号（幅度+时长+滞回）；应用 Manifest 零 `<uses-permission>`，不声明也不读取相机、裸手关节、眼动或身体追踪数据。凝视捏合只是 UI 输入通道，由 PICO 系统输入链承载。
- **没有手柄/追踪或评审环境**：W1 打开「合成轨迹演示」（开关或键盘 `D`），用 26 条固定种子合成轨迹驱动同一个 `RepDetector`/`SessionEngine`，可走通配置→计数环→音/触觉→休息→结算修正→保存→W2 统计全闭环；C 级模板（臀桥手动、拉伸计时）与所有修正按钮也可纯键盘/凝视操作（`K` 手动 +1、`Space/Enter` 主操作、`+/-` 修正、`N` 标记不确定、`Esc` 返回）。
- **反馈**：每次有效计数有升调 WAV tick（速率随组内次数微升、低置信以 70% 音量）与 HyperSense 16 ms 短触觉（低置信不脉冲）；组完成双音琶音 + 双脉冲；音效/触觉均可在设置关闭，桥接在设备不可用时静默降级。

---

## 4. 必须由用户本人补 / 操作的项

1. **联系邮箱（表单「其他信息」）**：填写用户本人有效邮箱（≤50 字符），建议与 PICO 开发者账号/赛事报名邮箱一致；平台作品反馈与审核通知只走该邮箱。本稿按任务要求留空。
2. **登录与提交**：用本人 PICO 账号在 <https://developer-cn.picoxr.com/vibelab/myapp> 完成 SSO（手机号短信或账号密码），打开「发布新作品」，按 §0/§1 填字段、按 §2 传素材；本人勾选两个协议复选框并点「提交审核」。代理不代提交。
3. **提交日 Commit 复核**：若 `fitcounter-xr` 在本稿之后有新提交（如真机修复、物料替换），在该仓库运行 `git rev-parse HEAD` 取新 40 位 SHA、确认 `git push` 到 `origin/main` 后再填入表单与官网确认；没有新提交则直接用 `44353c1a2fb6eb1ebf462040b7d750e5c0e25680`。
4. **Space Program 报名与官网作品确认（赛事关联，独立于 Vibe Lab）**：若尚未在 <https://spaceprogram-cn.picoxr.com/> 报名，需用户本人提供/填写组长真实姓名、11 位手机号、微信、联系邮箱、团队人数（≤4）、团队/开发者名称，意向赛道选 **Spatial 空间应用创作（Android Kotlin Compose）**；报名后在「提交作品」弹窗用**同一手机号**填作品名 `FitCounter 健身计数`、链接 `https://github.com/Boulea7/fitcounter-xr`、「是否均已提交 Vibe Lab」选「是」（建议 Vibe Lab 提交后再做官网确认）。报名「创意简介」≤100 字可用 §6 的 98 字版本。
5. **队友（可选）**：Vibe Lab「队友」为纯文本姓名、最多 3 人；仅当确有真人队友且用户愿意署名时填写。
6. **（建议，非阻断）真机补强**：按 `docs/SOAK_CHECKLIST.md` 在 Space Pro 完成 30 分钟 soak、真人准确率标定与 <3 分钟实录；用真机 2560×1440 帧/视频在审核前或版本更新时替换 JVM 渲染素材。截止节点：**2026-12-19 09:00（北京时间）** 报名与作品提交同时关闭；Vibe Lab 云端打包校验 + 人工审核需要时间，建议 12-17 前提交以留拒绝重提余量。

---

## 5. 风险项与提交前核对

| # | 风险 / 注意点 | 影响 | 处理口径 |
| --- | --- | --- | --- |
| R1 | Commit 锁定云构建与审核；当前 SHA 是 2026-12-04 首次发布基线且已在 `origin/main`（`44353c1`，工作树干净） | 填错/填未推送 SHA 会导致云构建拉不到或构建的不是目标版本 | 提交当天以 `git rev-parse HEAD` 为准并 `git ls-remote origin main` 核对；本稿写在 kit 仓库，不改变 fitcounter SHA |
| R2 | 包名首次提交后不可改，改了即另一个应用；versionCode 平台覆写 | 包名撞模板默认值或与他作重复会被拒/无法更新 | 包名 `io.github.boulea7.fitcounter`（`app/build.gradle.kts:8,12`），非模板默认、与 GitHub 账号 `Boulea7` 一致；首次提交前再核对一次 Manifest 与云构建日志；版本名称用展示串 `1.0`，后续更新必须换不同版本名 |
| R3 | 云端构建环境为 JDK 17 + Gradle 8.13 + AGP 8.13.x；本地验收用 JDK 21 | 本地通过不代表云端一次过 | 工程已满足：wrapper 正是 gradle-8.13；AGP 8.13.2（`gradle/libs.versions.toml`）；compile/targetSdk 35、minSdk 32；Java/Kotlin target 11；单 Application module；**无 release signingConfig**（`app/build.gradle.kts` 全文无 signing 块，release 产物为 `app-release-unsigned.apk`，平台统一签名）；依赖仅 google/mavenCentral/gradlePluginPortal/火山公开 Maven，无 `mavenLocal`、无 Node 构建步骤；`local.properties` 未被 git 跟踪（`git ls-files local.properties` 输出 0），checker 唯一 WARN 即此本机文件，云环境由 `ANDROID_HOME` 提供 SDK。提交前在锁定 SHA 跑 `./gradlew --offline :app:assembleRelease` 与 `python3 -I tools/vibelab_check.py . --apk app/build/outputs/apk/release/app-release-unsigned.apk` |
| R4 | 眼动/捏合/手势标签与真机验收缺口 | 多勾特性标签但真机未验，人工审核或后续评审可能追问 | 本次只勾「手柄」；真机输入矩阵验收后再增勾「视线追踪/手势追踪」（§1.5）。文案中三通道等价是代码事实（标准 Spatial 控件 + 统一意图入口），不依赖标签申报 |
| R5 | 详情图是 JVM Compose 渲染帧而非真机截图；raw `real-*.png` 尺寸不合规 | 误传源 PNG 会被前端尺寸校验拒绝；把渲染帧当真机照片宣传有诚实性风险 | 只传 `store/detail-1..7.jpg` 合规合成帧；审核备注主动说明渲染性质；真机素材完成后走版本更新替换 |
| R6 | 作品简介 yaml 原文 994/1000 余量仅 6 | 网页富文本计数若含 Markdown/HTML 或换行口径差异可能超限 | 网页用 §1.2 的 925 字收紧版；其余字段余量充足（名称 15、网页 slogan 65、版本名 3、版本说明 883、审核备注 853、标签 4×5）；交叉评审后所有粘贴块均用 `/tmp/lamp-assets-venv/bin/python -I` 按网页 `string.length` 同口径复测 |
| R7 | 内容标签数量页面实测 5 个 vs 官方指南/rules JSON 写 10 个；下拉有未翻译 i18n key | 按 10 个准备可能在页面被截；选到 key 条目会显示异常 | 按更严的页面实测准备 5 个中文标签；提交时以实时表单校验为准，若页面允许更多可再加 `教育学习`（4 字）等 |
| R8 | 「主要 AI 模型」网页自定义 ≤20 字符，yaml 的 ai_model 长句约 40 字 | 直接粘贴会被 maxlength 截断或校验失败 | 用下拉搜索 Claude 选条目，或自定义 `Claude Haiku/Sonnet`（19 字）；AI IDE 直接选预设 `Claude Code`。AI 披露须真实：本仓工具链证据指向 Claude Code 工作流，无 Codex 记录 |
| R9 | 联系邮箱为空、协议与提交动作必须本人 | 代理无法完成 SSO 短信验证与协议同意 | §4 清单；本稿刻意不含任何个人信息 |
| R10 | 时间窗与审核周期 | 12-19 09:00 截止；Android Spatial 走云端打包校验→人工审核，失败可看日志重提 | 尽早提交；预留至少一轮「打包失败→修→新 commit→重新提交」时间（版本更新需新 commit 且版本名不同） |
| R11 | 视频缺失 | 视频选填，不影响必填项；但赛事路演/评审偏好真实实录 | 当前 7 张截图满足 1–7 张必填；真机视频按 ROADSHOW §1 分镜录制（<3 分钟、mp4 1080p/1440p、≤500MB、配 2560×1440 封面）后可在版本更新时加 |
| R12 | 仓库单应用约束与 GitHub 100MB 单文件限制 | 一个仓库只能放一个应用；大二进制超限 | `fitcounter-xr` 根即 Gradle 根、仅 `:app` 一个 application 模块；最大跟踪文件为字体/PNG/WAV 与 APK 构建产物（APK 在 `app/build/` 不入库）；release APK 24.75 MiB 仅本地验证用，不上传 GitHub |
| R13 | 第三方素材/IP 授权 | 参赛条款要求第三方素材、代码库、模型有合法授权并列明来源 | 产品代码与原创物料 MIT（Copyright (c) 2026 Boulea7）；Noto Sans SC 为 SIL OFL 1.1（仅 Python 物料管线用）；7 个 WAV 由 `tools/gen_cues.py` 固定种子合成且有 SHA 清单；PICO Spatial SDK 为平台 EULA、AAR 不入库；台账见 `ASSET_CREDITS.md`、`THIRD_PARTY_NOTICES.md`；IP 门禁与零泄漏审计均通过 |
| R14 | 表单自身的站点不一致 | 文档与页面在图标必填性、标签数、自定义长度、协议链接互换等处有出入 | 一律以 2026-12-05 实测 `CONSOLE_MAP.md` 页面为准；提交时若实时页面与本稿冲突，以页面校验提示为准并回写本稿 |

**提交前最后核对清单（用户本人过一遍）**：

- [ ] 用本人 PICO 账号登录，新建表单；仓库地址粘贴 `https://github.com/Boulea7/fitcounter-xr`，可见性选「公开」。
- [ ] Commit ID 用提交当天 `git rev-parse HEAD` 的 40 位值（当前基线 `44353c1a2fb6eb1ebf462040b7d750e5c0e25680`），并确认该 SHA 已在 GitHub。
- [ ] 技术栈 Android Spatial；内容类型 应用；特性标签勾「手柄」（真机验证后可加视线/手势）。
- [ ] 版本名称 `1.0`；版本说明粘 §1.3；AI IDE 选 Claude Code；AI 模型选 Claude 条目或填 `Claude Haiku/Sonnet`；队友留空或填真人队友。
- [ ] 作品名 `FitCounter 健身计数`；一句话简介用 §0/§1.1-13 的 **65 字钩子版**（若走 CLI 则用 yaml 47 字原句）；作品简介粘 §1.2（确认首行前缀）；内容标签 5 个。
- [ ] 上传图标 1 张、海报 1 张、详情图 7 张（优先从 `/Users/ln/Developer/Personal/_assets/vibelab/fitcounter-xr/` 按 `01`–`09` 顺序选；第 6 张可换交互增强图，见 §2.3）；视频留空。
- [ ] 填写本人联系邮箱；审核备注粘 §1.4 的 **853 字扩写版**；勾选两个协议；先「保存草稿」复查一遍素材与字数，再「提交审核」。
- [ ] 提交后在作品列表确认状态进入「审核中」；若自动化打包失败，在拒绝原因看日志，修复后用**新 commit + 不同版本名**重新提交。
- [ ] 回到 Space Program 官网用报名手机号做「提交作品」确认（作品名/链接与 Vibe Lab 一致，Vibe Lab 已提交选「是」）。

---

## 6. 关联 PICO Space Program 官网「提交作品」与报名文案

官网提交弹窗（<https://spaceprogram-cn.picoxr.com/> → 提交作品）只有 4 个字段，手机号必须与报名记录匹配：

| 字段 | 填写 |
| --- | --- |
| 手机号 | 用户报名时的 11 位手机号（本人填写；本稿不含） |
| 作品名称 | `FitCounter 健身计数`（与 Vibe Lab 完全一致，≤80） |
| 对应 GitHub 链接 | `https://github.com/Boulea7/fitcounter-xr`（≤500） |
| 是否均已提交 Vibe Lab | 是（Vibe Lab 提交审核后） |

报名弹窗「创意简介」（≤100 字，Python 实测 **98/100**，可直接用）：

```text
FitCounter 是 PICO Space Pro 上的离线开源健身计数器：用头部与双手柄 6DoF 位姿自动数 16 个动作，眼动捏合/手柄/键盘等价，中英双语，零权限无账号，数据全在本机。
```

意向赛道：**Spatial 空间应用创作（Android Kotlin Compose + PICO Spatial SDK）**，与 Vibe Lab「Android Spatial」映射一致。截止：2026-12-19 09:00（北京时间）。

---

## 7. 本包的自检证据（2026-12-05 本机实测）

- 仓库自检器：`cd /Users/ln/Developer/Personal/fitcounter-xr && python3 -I tools/vibelab_check.py .` → **汇总 PASS 27 · WARN 1 · FAIL 0，结论 PASS**；唯一 WARN 为根目录存在未跟踪且已 gitignore 的 `local.properties`（云构建由平台提供 SDK，属预期）。
- 带 APK 复检：`python3 -I tools/vibelab_check.py . --apk app/build/outputs/apk/debug/app-debug.apk` → 同样 PASS 27 / WARN 1 / FAIL 0；release 未签名包 `app/build/outputs/apk/release/app-release-unsigned.apk`（25,954,363 B ≈ 24.75 MiB，2026-12-04 18:46）通过 zipalign `-P 16` 与原生库 16 KB ELF 对齐检查（checker 无参运行自动检测该包）。
- IP 门禁：`bash scripts/check-ip-gate.sh` → `IP gate passed: no competitor/IP terms in app/ or release materials.`，退出 0。
- 素材规格：`/tmp/lamp-assets-venv/bin/python -I`（Pillow 13.0.0）逐张测量，结果见 §2 表；并已用 Read 逐张目视核验。
- Git / 远端：`git rev-parse HEAD` = `44353c1a2fb6eb1ebf462040b7d750e5c0e25680`；`git ls-remote origin refs/heads/main` 同 SHA；`git status --short` 为空；`gh repo view Boulea7/fitcounter-xr` → `visibility: PUBLIC`。
- 表单字段限制依据：`/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（2026-12-05 实测地图）与仓库 `tools/vibelab_rules.json`（evidence 2026-12-04）；两者不一致处按 CONSOLE_MAP 页面实测从严处理（见 R7/R14）。
- 相关兄弟申报稿（同 kit，格式参照）：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/focusspace-xr.md`、`tracing-table-xr.md`；发布台账：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md`（第 19、45 行已登记 fitcounter-xr 首次发布 SHA `44353c1…`）。
- 交叉评审复测（2026-12-05，§8）：`/tmp/lamp-assets-venv/bin/python -I /tmp/fitcounter_review/verify.py` 复算 4 个粘贴块字数、5 个标签、10 张素材尺寸/字节/SHA 与 Git 状态，全部与本稿表内数字一致；新增暂存目录与交互增强图见 §2.3，生成脚本 `/tmp/fitcounter_review/make_asset.py`。

---

## 8. 交叉评审记录（2026-12-05，PICO 审核员 + 比赛评委视角）

评审对象：本稿。方法：用 `/tmp/lamp-assets-venv/bin/python -I`（Python 3.13 + Pillow 13.0.0）复测全部字数、素材尺寸/体积/SHA-256；逐张 Read 全部 9 张仓库正式素材与新增增强图（并行 Read 的图片结果曾出现错位，已改为逐张单读复核，结论以单读为准）；对照 `/tmp/claude-takeover/vibelab/CONSOLE_MAP.md`（2026-12-05 页面实测）的字段限制与 `fitcounter-xr` Git 状态。

### 8.1 七项检查结论

| 检查项 | 结论 | 实测证据 |
| --- | --- | --- |
| 字数是否超限 | PASS（修订后仍全部有余量） | §1.2 简介 925 含换行 / 916 不含（限 1000）；§1.3 版本说明 883/878；§1.4 审核备注旧 767/761 → 修订 **853/847**；§6 报名创意简介 98（限 100）；作品名 15（限 50）；一句话简介旧 47 → 新 **65**（限 80）；AI 模型自定义 `Claude Haiku/Sonnet` 19（限 20）；版本名 `1.0` 3/50；内容标签 5 个各 4 字（单个限 10、总数限 5） |
| 一句话简介是否抓人且准确 | 原句事实准确但偏规格表、钩子弱；已改 | 新 65 字版把海报主标题「动一下，就数到」前置为钩子，保留离线开源、头与双手柄 6DoF、中英双语、数据本机全部硬事实；把可能被读成「16 个全部自动计数」的措辞改为「覆盖 16 个动作」（A 自动 8 / B 校准 6 / C 手动 2，见 §1.2）；yaml 47 字原句保留给 CLI 路线 |
| 简介是否以参赛前缀开头 | PASS | 脚本提取 §1.2 粘贴块首行逐字等于 `【PICO Space Program 参赛作品】`；`vibelab.yaml` `app.description` 首行同为该前缀（yaml 原文按块尾口径 994/1000，与本稿 §1.2 注一致） |
| 标签是否合规 | PASS | 特性标签仅勾页面原文选项 `手柄`（必填至少 1 项，与 yaml `build.features: [controller_support]` 一致）；内容标签为预设 `实用工具` + 自定义 `健康生活/健身计数/运动健身/居家锻炼`，共 5 个=页面实测上限、每个 4 字；未选下拉里未翻译的 `vibelab_server_vibe_app_tag_*` key；视线/手势暂不勾的保守口径与真机验收缺口一致（§1.5、R4） |
| 素材尺寸/体积是否真实 | PASS（表内数字逐项复现） | 10 张仓库 JPG 实测尺寸与 §2 表全部一致：icon/square 1024×1024，其余 9 张 2560×1440；均 JPEG RGB、无 EXIF；字节数与 SHA-256 前 12 与表内完全相同（icon 60,298/`1c438f6d30ac`、poster 259,658/`20081d7268b5`、detail-1 193,346/`507d0afd4c6b`、detail-2 254,705/`07b8d4f055b8`、detail-3 189,731/`b4b1e1d0d1ff`、detail-4 208,153/`6b8cc1c8ee33`、detail-5 225,379/`f5ddbe97af93`、detail-6 293,974/`66baa2c535f4`、detail-7 272,362/`1341852599c0`、square 82,421/`187465655f7a`）；单张均 ≤5 MB、图标 ≤4 MB；`git rev-parse HEAD` 与 `git ls-remote origin refs/heads/main` 同为 `44353c1a2fb6eb1ebf462040b7d750e5c0e25680`，`git status --short` 为空 |
| 截图能否体现眼手交互与多窗口 | 多窗口 PASS；眼手交互原仅文字证据，已补资产与文案 | 多窗口：detail-4 休息+结算双卡、detail-6 W1+W2 双窗、detail-7 设置窗+W1、海报「W1+W2+Stage 多窗口」胶囊。眼手：原 7 张无凝视悬停环/手柄射线/捏合指向的视觉，仅有海报与 detail-6 字幕的三通道文字、detail-1「双柄信号 · 60 Hz」状态。处置：新增 §2.3 交互标注增强图（①真实选中深蹲卡的凝视环、②手柄虚线射线+箭头指向 W1 统计图标+手柄线稿、③真实选中 12 reps 分段的键盘标记、底部三通道图例与非实拍脚注；2560×1440、376,815 B、`17633ddc7620`，复测合规并逐张目视）；§1.4 步骤 1/2 同步加入审核员可当场执行的凝视捏合/射线动作 |
| 审核备注能否让审核员 3 分钟体验核心 | PASS（修订后可执行性更强） | 备注含完全离线/零权限/无账号/无测试账号/无伴侣声明；5 步约 3 分钟路径覆盖免责声明接受→W1 选模板调参→`D` 键合成演示走通计数环/音触觉/休息/结算修正→W2 统计与 SAF 导出→双语与设置；无手柄/评审环境有合成演示+全键盘兜底；另给真机 A/B/C 路径与渲染帧诚实声明。修订后 853/1000，删末段 704 字仍合规 |

### 8.2 本次实际改动清单

1. **本 md**：头部加交叉评审修订说明；§0 一页速填更新 slogan（65 字版）、审核备注字数（853）、素材上传路径（暂存目录有序文件名）与第 6 张增强图替换口径、特性标签页面原文；§1.1 第 13 行改为双版本 slogan 与字数、第 21 行更新备注字数与修订说明；§1.4 粘贴块整体替换为 853 字扩写版（步骤 1/2 增加凝视捏合与手柄射线测试动作），块后删段计数更新为 704/700；§2 开头改为暂存目录口径并新增 §2.3（11 个暂存文件映射表、增强图来源/规格/SHA、两种上传口径）；§5-R6 余量数字与提交前最后核对清单同步；§7 加复测证据条目；新增本节 §8。
2. **新增暂存目录** `/Users/ln/Developer/Personal/_assets/vibelab/fitcounter-xr/`：`01`–`10` 共 10 个与 `/Users/ln/Developer/Personal/fitcounter-xr/store/` 逐字节相同的有序副本（SHA-256 全部校验一致），外加 `detail-6-interaction-annotated-2560x1440.jpg`。
3. **留底脚本**（不在仓库内）：`/tmp/fitcounter_review/make_asset.py`（暂存复制 + 增强图生成，复用仓库管线助手与字体）、`/tmp/fitcounter_review/verify.py`（字数/素材/Git 复测）、`/tmp/fitcounter_review/count_drafts.py`（草稿字数）。
4. **边界遵守**：未修改 `/Users/ln/Developer/Personal/fitcounter-xr` 仓库任何文件（HEAD 仍 `44353c1a…`、工作树干净）；未登录、未上传、未点击提交、未向外部服务发送任何信息。

### 8.3 仍需用户本人或后续处理（不阻断本稿）

- 联系邮箱、PICO SSO 登录、两个协议勾选与「提交审核」必须用户本人完成（§4-1/§4-2）。
- 交互增强图是通道标注示意图而非真机截图，图内脚注与 §1.4 末段均已如实声明；若提交前在 Space Pro 完成凝视+捏合/手柄射线输入矩阵验收，可按 §1.5 增勾「视线追踪/手势追踪」，并按 `docs/SOAK_CHECKLIST.md` 补拍真机 2560×1440 帧与 <3 分钟实录，走版本更新替换素材（版本名必须换新）。
- 提交当天按 §4-3 复核 Commit SHA；Space Program 报名与作品提交截止 **2026-12-19 09:00（北京时间）**，建议 12-17 前提交以预留云端打包失败→修复→重提余量。
