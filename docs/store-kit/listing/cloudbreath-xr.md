# 云息 Cloudbreath · 商店上架文案包（中英）

> 用途：云息 Cloudbreath（PICO Space Pro / PICO OS 6 完全离线空间呼吸练习应用，版本 0.1.0）在 PICO Vibe Lab / PICO 商店提交所需的全套文案，中文、英文各一份。
> 证据基线日期：2026-12-04（与云息仓库 `vibelab.yaml`、`store/README.md` 标注的证据日期一致）。
> 事实来源：任务指定的 `~/Developer/Personal/cloudbreath-xr/` 下 `README.md`、`vibelab.yaml`、`store/README.md`，并补充同仓 `PRIVACY.md`、`ASSET_CREDITS.md`、`i18n/CloudbreathStrings.kt`、`tools/make_poster.py`、`docs/VIBELAB_RULES.md`。关键结论后以〔源：…〕标注；完整来源清单见第 4 节。
> 占位符：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 为只有用户本人掌握的信息，提交前替换；本包不编造主体、邮箱或网址。
> 字数口径（Vibe Lab 网页表单 / CLI 0.1.16）：应用名 ≤50 字符；一句话简介 ≤80；应用简介与版本说明各 ≤1000 字符（Markdown 仅允许 H1–H3、加粗、有序/无序列表、超链接、代码块）；审核备注 ≤1000 Unicode 码点；网页表单自定义标签每个 ≤10 字符、标签最多 10 个；CLI yaml 路线标签数组去重后必须恰好 1 个官方预设键。〔源：cloudbreath-xr/docs/VIBELAB_RULES.md 第 20、180–200、351–360 行；官方发布指南 https://developer-cn.picoxr.com/document/distribute/upload-to-vibelab/ 〕
> 渠道差异：PICO **Store** 正式提审口径与 Vibe Lab 不同（转引：详情截图 4–7 张、视频 ≤100 MB、一句话 ≤60 字符、更新日志 ≤8000 字符、安装包 ≤4 GB），本包副标题另给 ≤60 字符变体；Store 字段上限以官方《应用信息审核标准》当期页面为准（待核）：https://developer-cn.picoxr.com/document/distribute/app-information-review/ 〔源：cloudbreath-xr/docs/VIBELAB_RULES.md 第 364 行〕

## 1. 中文文案（简体中文，应用默认语言）

### 1.1 应用名

- **Vibe Lab / 中国区商店名称（推荐，与现行清单一致，实测 14 字符）**：

```text
云息 Cloudbreath
```

- 满足名称 ≤50 字符限制。〔源：cloudbreath-xr/vibelab.yaml `app.name`（第 22 行）；长度规则 cloudbreath-xr/docs/VIBELAB_RULES.md 第 180、351 行〕
- 命名口径：团队 SOP 为「品牌名 + 品类钩子」，**赛事前缀 `【PICO Space Program 参赛作品】` 不放名称、放简介首行**；该前缀位置在官方赛规 PDF/表单中尚未逐字证实，提交前以当期表单/FAQ 为准（待核，见第 3 节）。〔源：cloudbreath-xr/vibelab.yaml 第 26–27 行注释；cloudbreath-xr/docs/VIBELAB_RULES.md 第 502、535 行〕
- 备选纯中文品类名：`云息 · 空间呼吸练习`（实测 11 字符，按本文第 5 节 Python `len()` 码点口径，含两个空格与间隔号；仍满足 ≤50）。应用内英文品牌名为 `Cloudbreath`、中文副标为 `云息`。〔源：cloudbreath-xr/app/src/main/kotlin/io/github/boulea7/cloudbreath/i18n/CloudbreathStrings.kt 第 146–147、285–286 行〕

### 1.2 副标题 / 一句话简介（Slogan）

**Vibe Lab 主用版（现行清单原文，实测 44 字符，≤80）：**

```text
注视云团捏合开始：三种精确呼吸节律、CC0 音景混音与打卡日历，完全离线的空间呼吸练习。
```

该句覆盖「谁 + 什么场景 + 空间独有能力 + 结果」：PICO Space Pro 空间内注视云团捏合、三种节律、CC0 混音、打卡、完全离线。〔源：cloudbreath-xr/vibelab.yaml 第 24 行 `app.slogan`；cloudbreath-xr/README.md 第 13–29 行〕

**PICO Store 一句话 ≤60 字符变体（实测 31 字符）：**

```text
注视云团捏合呼吸：三种节律、CC0 音景与打卡日历，完全离线。
```

### 1.3 短描述（商店短介绍 / 搜索摘要位）

```text
云息是一款面向 PICO Space Pro 的完全离线空间呼吸练习应用。注视原创柔白云团并捏合，即可跟随 4-7-8、方块 4-4-4-4 与共振（约 5.5 次/分）三种经逐毫秒核验的节律练习；另有睡前放松、快速重置两个自动换节律序列，三套可任意混音的 CC0 自然音景，以及自动打卡日历、连续天数与趋势统计。无账号、无数据收集、不申请网络权限。
```

- 实测 175 字符。用途：商店「短描述 / 简介摘要」字段；若目标表单只有 slogan + 长描述（Vibe Lab 即如此），可将本段作为长描述开头或审核沟通补充。各商店短描述字段长度上限以提交表单为准（待核）。
- 事实依据：三种节律参数与默认共振模式〔源：cloudbreath-xr/README.md 第 15–17 行〕；两个序列时长与半开边界自动切换〔源：README.md 第 18 行；CloudbreathStrings.kt 第 159–167 行〕；离线 / 无账号 / 无权限〔源：README.md 第 31 行；cloudbreath-xr/PRIVACY.md 第 8–19 行〕。

### 1.4 长描述（应用简介，≤1000 字符，Markdown 白名单）

以下为现行 `vibelab.yaml` 的 `app.description` 原文（清单字段实测 979 字符，满足 ≤1000）。代码块内即粘贴原文，列表语法为表单支持的 Markdown；若不参赛或当期表单不要求前缀，删除第一行 `【PICO Space Program 参赛作品】` 即可。〔源：cloudbreath-xr/vibelab.yaml 第 28–37 行；字数规则 cloudbreath-xr/docs/VIBELAB_RULES.md 第 182 行〕

```markdown
【PICO Space Program 参赛作品】
云息 Cloudbreath 是一款面向 PICO Space Pro 的完全离线空间呼吸练习应用（Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose），无账号、无数据收集、不申请 INTERNET 权限。
- 一朵原创 Canvas 柔白云团悬浮主窗口，按 4-7-8（4-7-8 秒）、方块呼吸（4-4-4-4）、共振呼吸（吸 5.5s 呼 5.4s，约 5.5 次/分）三种经单测逐毫秒核验的节律缩放与明暗变化，配相位文字与 44sp 倒计时；另设「睡前放松」（共振 3 分→4-7-8 5 分）与「快速重置」（方块 3 分→4-7-8 3 分）两个无语音练习序列，按半开时间边界自动切换节律并显示「序列 i/n」胶囊
- 注视云团捏合即可开始/暂停/继续，等价支持手柄扳机与 Space/Enter、数字键 1/2/3、C/S/Esc；3/5/10 分钟计时，暂停不计活跃时间
- 三套 CC0 空间音景（雨、森林鸟鸣、风）独立开关与音量、可任意混音，另有相位轻柔钟声与完成轻音；全部音频随 APK 分发并在 ASSET_CREDITS.md 逐条登记
- 完成自动打卡；独立第二窗口 cloudbreath_journal（默认 760×980dp）含近 7 天趋势柱、五档月历粗对勾与今天标记、连续天数/累计分钟/次数/本月打卡与最近记录，与主窗口共享单例状态实时同步；窗口顶部「实时呼吸伴侣条」与主窗口共用同一控制器状态，镜像吸/停/呼相位、剩余秒数与相位进度（脉冲云点），无会话时隐藏
- 白色液态玻璃主题令牌化，支持减少透明度实底、三档字号、减少动效、关闭触觉/提示音；1120×680 首屏提示音开关与音量为配置面板底部固定紧凑行，scroll=0 可见，滚动区带底部淡入；所有可点区域 ≥60dp，无黑边、无 emoji 图标；Android 13+ 返回优先级完整
- 商店物料含 6 张 2560×1440 真实 Compose 详情图：呼吸舞台、音景混音、打卡日历、日历实时呼吸伴侣条、完成闭环面板、无障碍设置顶部
- 打卡数据以 org.json 原子写存于应用私有目录，含 .bak 备份与损坏隔离恢复；设置与统计杀进程重启保留
```

关键事实核对：PICO Spatial SDK 版本 6.3.4〔源：vibelab.yaml 第 94 行；README.md 第 4 行〕；5 个 CC0 音频文件逐条登记来源与校验〔源：cloudbreath-xr/ASSET_CREDITS.md 音频清单表〕；125 个测试与 spatial-lint 结论见 1.6/1.7。

### 1.5 关键词与内容标签

**CLI yaml 路线（数组去重后恰好 1 个官方预设键，即现行配置）：**

```text
vibelab_server_vibe_app_tag_social_lifestyle
```

该键在 CLI 0.1.16 内置字典中的中文标签为「社交生活」。〔源：cloudbreath-xr/vibelab.yaml 第 40–42 行；cloudbreath-xr/docs/VIBELAB_RULES.md 第 232 行〕

**网页表单路线**：字典大类最多多选 10 个，可在现行「社交生活」之外按工具属性加选「实用工具」；自定义标签每个 ≤10 字符，建议选以下 10 个（均已核对长度）：〔源：VIBELAB_RULES.md 第 20、229、232、356 行〕

```text
呼吸练习
4-7-8呼吸
方块呼吸
共振呼吸
睡前放松
白噪音
音景混音
打卡日历
习惯打卡
无障碍
```

**商店关键词池（供 Store 关键词字段 / 搜索优化；字段数量与长度上限以提交表单为准，待核）：**

`呼吸、冥想、正念、放松、减压、舒缓、睡前、助眠、4-7-8、方块呼吸、共振呼吸、白噪音、自然音景、雨声、鸟鸣、风声、打卡、日历、连续天数、习惯养成、无障碍、大字体、离线、无广告、无账号、PICO、空间呼吸、VR 放松`

关键词不使用任何第三方游戏或影视 IP 名称、角色与美术；「助眠」仅作场景词，产品定位为放松练习工具而非医疗，见 1.8 非医疗声明。

### 1.6 首发版本说明（version.notes，版本 0.1.0，≤1000 字符）

以下为现行清单原文（清单字段实测 740 字符）：

```text
云息 Cloudbreath 首个参赛实现：主窗口呼吸舞台（原创 Canvas 柔白云团、4-7-8 / 方块 / 共振三种逐毫秒核验节律、相位文字与倒计时、3/5/10 分钟计时、暂停/继续/结束确认、完成面板与自动打卡）；无语音「练习序列」：睡前放松（共振 3 分→4-7-8 5 分）与快速重置（方块 3 分→4-7-8 3 分），半开分段边界自动切换节律并显示「序列 i/n」胶囊，CheckIn 携带 programId（schemaVersion 仍为 1，旧 journal 兼容）。独立 cloudbreath_journal 第二窗口（760×980dp）含近 7 天趋势柱卡、六周日历五档强度格、粗对勾与最近记录；新增顶部 slim「实时呼吸伴侣条」，与主窗口共享 CloudbreathController 状态，镜像吸/停/呼相位、剩余秒数与相位进度（含 7 个相位映射单测），无会话时隐藏。主窗口 1120×680 首屏版式重排：提示音开关与音量合并为配置面板底部固定紧凑行，scroll=0 即可见，滚动区加 subtle 底部淡入。设置 Subwindow（中英切换、减少透明度、三档字号、减少动效、触觉、提示音、三通道 CC0 音景混音与音量、清空数据、关于）；Android 13+ 返回优先级与 Space/1/2/3/C/S/Esc 键盘等价路径；商店含 11 张真实 Compose 截图与 6 张详情图（新增 detail-6 日历伴侣条）。全量 125 个测试全绿（114 纯 JVM + 11 Roborazzi/Robolectric 截图，XML 实测 0 失败/错误/跳过），spatial-lint strict 0 问题。
```

〔源：cloudbreath-xr/vibelab.yaml 第 54–57 行；测试构成另见 cloudbreath-xr/README.md 第 121–127 行、cloudbreath-xr/store/README.md 第 111–160 行〕

### 1.7 审核员备注（review_notes，≤1000 Unicode 码点）

以下为文案包新拟的精简评审路径（实测 738 码点；与现行 `vibelab.yaml` 第 59 行 855 字符版本事实一致，去掉了本机 checker 路径，便于直接粘贴；两版任选其一）：

```text
评审路径（均可复现）：主窗口默认 1120×680，左侧配置面板底部固定紧凑行即「提示音」开关与音量，scroll=0 可见。在「练习序列」组点选「睡前放松」（共振 3 分→4-7-8 5 分）或「快速重置」（方块 3 分→4-7-8 3 分），也可直接选三种节律卡与 3/5/10 分钟。注视云团捏合或按 Space 开始：云随相位缩放、44sp 倒计时；序列在 180 秒边界自动换节律并显示「序列 2/2 · 4-7-8 呼吸」胶囊；可暂停冻结/继续。结束确认或自然完成弹出完成面板（连续天数/累计分钟/本月打卡，「再来一次」重放同一序列）。按 C 或点「打卡日历」打开 cloudbreath_journal 第二窗口：顶部实时呼吸伴侣条与主窗口共享同一控制器，镜像吸/停/呼相位、剩余秒数与相位进度（暂停冻结、会话结束隐藏）；下方近 7 天趋势柱、六周日历五档强度格与粗对勾、四指标和最近记录实时同步。按 S 或齿轮打开设置，可验中英切换、三档字号、减少透明度实底与减少动效。兜底输入：手柄扳机、Enter、数字键 1/2/3、Esc。复现命令：JAVA_HOME=$HOME/.local/share/mise/installs/java/temurin-21 ANDROID_HOME=$HOME/Library/Android/sdk ./gradlew --offline testDebugUnitTest（125 个测试全绿）。应用 AndroidManifest 不声明任何 uses-permission、无 INTERNET，全程离线；音景为随 APK 分发的 CC0 音频。3 分钟路演分镜与头显操作手册见仓库 docs/ROADSHOW.md。
```

- 依据：交互路径与返回链〔源：cloudbreath-xr/README.md 第 92–102 行〕；现行审核备注与复现命令〔源：cloudbreath-xr/vibelab.yaml 第 59 行〕；测试数量〔源：README.md 第 121–127 行〕；权限事实〔源：cloudbreath-xr/PRIVACY.md 第 15–19、43–51 行〕。
- 注意：审核备注字段在 Vibe Lab CLI 中按 Unicode 码点计 ≤1000；上面代码块内文本已用 Python `len()` 实测 738。

### 1.8 年龄分级要点（含非医疗声明）

**A. 分级问卷事实清单（建议逐项按事实作答）**

| 问卷维度 | 本应用事实 | 来源 |
| --- | --- | --- |
| 应用类型 | 工具类（呼吸练习 / 放松），清单 `category: application`，非游戏 | cloudbreath-xr/vibelab.yaml 第 42 行 |
| 暴力 / 恐怖 / 血腥 | 无；画面为原创柔白云团、玻璃面板与日历图形 | README.md 第 35–38、182–185 行 |
| 色情 / 裸露 / 性暗示 | 无 | 全仓功能与物料清单（README.md、store/README.md） |
| 毒品 / 烟酒 / 赌博 | 无 | 同上 |
| 第三方 IP / 角色 / 美术 | 无；云标、图标、详情图均为仓库原创矢量 / Pillow 绘制 / 真实 Compose 渲染；音频为 CC0 自然声 | README.md 第 42–46、182–185 行；ASSET_CREDITS.md |
| 用户生成内容 / 社交 / 聊天 | 无；无账号、无社区、无消息、无分享 | README.md 第 31 行；PRIVACY.md 第 10–13 行 |
| 广告 / 内购 / 付费 | 无广告 SDK、无统计 / 崩溃 / 推送 / 分析 SDK；清单无内购或付费配置 | PRIVACY.md 第 13–19 行 |
| 网络与数据收集 | 不声明 INTERNET 或任何 `uses-permission`；无数据收集；数据仅存应用私有目录 | PRIVACY.md 第 8–19、21–35 行；README.md 第 156–171 行 |
| 敏感设备能力 | 不申请相机 / 麦克风 / 位置 / 通讯录 / 存储 / 身体 / 手部 / 眼动追踪权限；注视捏合与手柄输入由 PICO OS 系统输入链提供 | PRIVACY.md 第 43–49 行 |
| 未成年人 | 定位为一般用户放松工具，不针对未成年人设计，不收集年龄信息；平台侧 PICO 账号实名 / 防沉迷 / 家长控制与客户端年龄拦截由 PICO OS 提供 | PRIVACY.md 第 78–80 行；cloudbreath-xr/docs/VIBELAB_RULES.md 第 45 行（[本地调研] 转引） |

**B. 建议申报口径**：各内容维度均为「无」，建议按平台评级问卷最低档申报（IARC 类问卷通常对应全年龄 / 3+；中国区应用分类与年龄提示以 PICO 审核为准）。**最终分级结果待核**——以 PICO / Vibe Lab 年龄分级问卷与审核结论为准；若表单要求填写分级描述，可直接使用下方非医疗声明。

**C. 非医疗声明（建议放入商店详情、隐私政策与设置「关于」；可直接粘贴，实测 143 字符）：**

```text
云息是一款呼吸练习与放松辅助工具，不是医疗器械，不用于诊断、治疗、缓解或预防任何疾病，也不能替代医生或专业人士的医疗建议。本应用提供的呼吸节律与音景仅用于日常放松与专注力练习。若你有呼吸系统、心血管或其他健康问题，或在练习过程中感到头晕、气短、不适，请立即停止并咨询合格的医疗专业人士。
```

该声明为本包按合规口径新拟（产品事实依据：PRIVACY.md 第 78 行「面向一般用户的放松与呼吸练习工具」；README.md 第 15–17 行三种通用呼吸节律参数）；提交前建议由 `{{发行主体}}` 负责人或法务复核（待核）。

### 1.9 权限说明

**A. 商店「权限」字段面向用户文案（可直接粘贴，实测 178 字符）：**

```text
云息不申请任何设备权限：应用不声明网络权限，完全离线运行；不使用相机、麦克风、位置、通讯录、存储，也不申请身体追踪、手部追踪或眼动追踪权限。头部追踪、注视、捏合与手柄输入由 PICO OS 系统输入链提供，云息只接收操作事件，不读取、不记录或上传任何追踪数据。你的练习记录仅保存在头显应用私有目录，可在「设置 → 数据与隐私」中清空，或卸载应用时一并删除。
```

**B. 审核员技术口径**：`AndroidManifest.xml` 不包含任何 `<uses-permission>`；唯一相关声明为 `<uses-feature android:name="android.hardware.vr.headtracking" android:required="false" />`（非强制、不涉及数据采集）；`android:allowBackup="false"`，数据不进入系统云备份；运行时依赖仅 AndroidX 基础库与 PICO Spatial SDK 平台库。〔源：cloudbreath-xr/PRIVACY.md 第 15–16、36、48–49 行；cloudbreath-xr/README.md 第 158–171 行〕

### 1.10 详情图标题（6 张 2560×1440，与已提交物料逐字对应）

图上主标题已由 `tools/make_poster.py` 渲染进 JPG；下表中英文标题为脚本常量逐字摘录，「建议商店图注」为列表 / 无障碍替代文案。〔源：cloudbreath-xr/tools/make_poster.py 第 360–405 行；cloudbreath-xr/store/README.md 第 19–20、78–86 行；cloudbreath-xr/vibelab.yaml 第 45–51 行〕

| 顺序 | 文件 | 图上中文标题（已渲染） | On-image English title | 建议商店图注（中） |
| --- | --- | --- | --- | --- |
| 1 | `store/detail-1.jpg` | 空间呼吸舞台 · 三种节律与 CC0 音景混音 | Spatial breathing stage · rhythms and CC0 soundscapes | 注视云团捏合开始，云随 4-7-8 / 方块 / 共振节律缩放，相位文字与倒计时实时引导 |
| 2 | `store/detail-2.jpg` | 音景混音 · 三通道 CC0 自然声 | Soundscape mixer · three CC0 ambient channels | 雨、森林鸟鸣、风三路 CC0 音景独立开关、独立音量、任意混音，全部离线打包 |
| 3 | `store/detail-3.jpg` | 打卡日历 · 连续天数与练习统计 | Check-in journal · streak and practice stats | 近 7 天趋势、六周日历五档强度、连续天数 / 累计分钟 / 次数 / 本月打卡一屏汇总 |
| 4 | `store/detail-4.jpg` | 完成闭环 · 练习完成自动打卡与成长统计 | Completion loop · auto check-in and progress | 自然完成自动打卡，完成面板展示本次节律时长与连续统计，可「再来一次」 |
| 5 | `store/detail-5.jpg` | 无障碍 · 中英切换 / 三档字号 / 减少透明度与动效 | Accessibility · locale, text size, transparency and motion | 简体中文 / English 即时切换，标准 / 大 / 特大字号，实底玻璃与减少动效，点按区 ≥60dp |
| 6 | `store/detail-6.jpg` | 多窗口呼吸伴侣 · 日历窗实时镜像当前相位 | Multi-window breath companion · live phase in the journal | 日历窗顶部伴侣条与主窗口共享控制器，镜像吸 / 停 / 呼、剩余秒数与相位进度 |

- 主海报 `store/poster-2560x1440.jpg`：主标题「云息 / Cloudbreath」；副标题「三种精确呼吸节律（4-7-8 / 方块 / 共振）· 三套 CC0 空间音景可混音 · 完成自动打卡与连续天数统计，完全离线、无账号、无数据收集。」；四个特性 chips 为 `4-7-8 · 方块 · 共振`、`三套 CC0 音景混音`、`打卡日历 · 连续天数`、`离线 · 无账号`。〔源：make_poster.py 第 346–358 行〕
- 上传顺序：按 `vibelab.yaml` 现有 detail-1…6 顺序即可；`store/README.md`「Before submission」建议的叙事顺序为舞台钩子 → 音景 / 无障碍 → 日历 → 伴侣条 → 完成闭环，若表单支持拖拽排序，可按 detail-1 → detail-2 → detail-5 → detail-3 → detail-6 → detail-4 调整（表单是否支持排序待核）。〔源：store/README.md 第 225–232 行〕

---

## 2. English Copy

### 2.1 App name

- **China-region Vibe Lab name (current manifest value, 14 characters including the Chinese brand):**

```text
云息 Cloudbreath
```

- **English-locale / international name (the in-app English brand title; Chinese brand subtitle is `云息`):**

```text
Cloudbreath
```

- Optional category-hook variant if the form requires a longer name: `Cloudbreath — Spatial Breathing`. The contest prefix stays in the description first line, not in the name (position to be confirmed against the current contest form / FAQ — 待核). 〔Source: cloudbreath-xr/vibelab.yaml `app.name`; cloudbreath-xr/app/src/main/kotlin/io/github/boulea7/cloudbreath/i18n/CloudbreathStrings.kt lines 146–147, 285–286; cloudbreath-xr/docs/VIBELAB_RULES.md lines 351, 502, 535〕

### 2.2 Subtitle / slogan (Vibe Lab limit 80 characters)

**Primary (74 code points, self-checked):**

```text
Pinch the cloud to breathe: 3 rhythms, CC0 sounds, journal, fully offline.
```

**PICO Store one-line variant (≤60 characters; 56 code points):**

```text
Offline spatial breathing: rhythms, CC0 sounds, journal.
```

### 2.3 Short description (382 code points; the short-description field limit is set by the target form — 待核)

The Chinese short description in 1.3 is 175 code points. Use this English paragraph for the English-locale short pitch / search summary; if the target form only offers slogan + long description (as Vibe Lab does), fold it into the opening of the English long description.

```text
Cloudbreath is a fully offline spatial breathing app for PICO Space Pro. Watch an original soft-white cloud respond to three precision rhythms — 4-7-8, Box 4-4-4-4 and Resonant (~5.5 breaths/min) — with two voice-free guided sequences, three mixable CC0 nature soundscapes, and an automatic check-in journal with streaks and calendar. No account, no tracking, no network permission.
```

### 2.4 Long description (≤1000 characters; Markdown whitelist; final draft 991 code points)

```markdown
Fully offline spatial breathing for PICO Space Pro: no account, no data collection, no network permission.

- An original cloud scales with three verified rhythms — 4-7-8, Box (4-4-4-4), Resonant (~5.5 breaths/min) — with phase text and countdown. Two voice-free sequences auto-switch: Wind-down (Resonant 3m→4-7-8 5m) and Quick reset (Box 3m→4-7-8 3m), with a Sequence i/n capsule.
- Gaze the cloud and pinch (or controller/Space/1/2/3/C/S/Esc) to start, pause, resume. 3/5/10-minute sessions; paused time excluded.
- Three mixable CC0 soundscapes (Rain, Forest birds, Wind) with per-channel volume, plus bell cue and completion chime, all offline.
- Auto check-in feeds a Journal window: 7-day trend, five-tier calendar, streak/totals/recent records and a live companion bar mirroring phase and countdown.
- Bilingual 中文/English; three text sizes; reduce-transparency/motion, haptic/cue options; ≥60dp targets. Six 2560x1440 real Compose detail images; atomic storage with backup/recovery.
```

### 2.5 Keywords and tags

**CLI yaml route (exactly one official preset key; current manifest):**

```text
vibelab_server_vibe_app_tag_social_lifestyle
```

Official CLI 0.1.16 dictionary label: 「社交生活 / Social lifestyle」 (the web-form dictionary categories are Chinese, e.g. `社交生活` / `实用工具`; see 1.5). For an English-locale form, short custom tags that each stay within the same ≤10-code-point custom-tag rule are:

```text
breathing
4-7-8
box
calm
sleep
meditate
relax
journal
streak
offline
PICO
wellness
```

Multi-word phrases such as `box breathing` and `white noise` are kept in the keyword pool below rather than used as ≤10-character custom tags.

**Keyword pool for the Store keyword field / search optimization (count and length limits per the submission form — 待核):**

`breathing exercise, 4-7-8 breathing, box breathing, resonant breathing, mindfulness, meditation, relaxation, stress relief, calm, wind-down, sleep, white noise, ambient soundscape, rain, birds, wind, breath journal, check-in, streak, habit tracker, accessibility, large text, offline, no ads, no account, VR wellness, PICO Space Pro`

No third-party game or film IP names, characters or artwork are used. Wellness wording stays non-medical (see 2.8). 〔Sources: cloudbreath-xr/README.md lines 15–29, 35–38; cloudbreath-xr/docs/VIBELAB_RULES.md lines 20, 229–238, 356〕

### 2.6 First-release notes (version 0.1.0; ≤1000 characters; final draft 983 code points)

```text
First release of Cloudbreath: fully offline spatial breathing for PICO Space Pro.
- Breathing stage: original Canvas cloud, three verified rhythms (4-7-8, Box 4-4-4-4, Resonant ~5.5/min), phase labels, 44sp countdown, 3/5/10 min timers, pause/resume, completion panel and auto check-in.
- Two voice-free sequences auto-switch with a "Sequence i/n" capsule: Wind-down (Resonant 3m → 4-7-8 5m) and Quick reset (Box 3m → 4-7-8 3m); check-ins carry programId.
- New Journal window (760x980dp): 7-day trend, five-tier six-week calendar with bold ticks, streak/totals/month stats, recent records; live companion bar mirrors phase/seconds/progress from the shared controller.
- Settings: 中文/English, three text sizes, reduce transparency/motion, haptics, cue tone, three-channel CC0 mix, clear data, About (MIT / CC0).
- Inputs: gaze+pinch, controller, Space/Enter, 1/2/3, C/S/Esc; Android 13+ back. 11 Compose screenshots + 6 detail images (2560x1440); 125 tests green; spatial-lint clean.
```

〔Facts: cloudbreath-xr/vibelab.yaml `version.notes` (line 57, Chinese canonical 740 chars); test breakdown cloudbreath-xr/README.md lines 121–127; store renders cloudbreath-xr/store/README.md lines 111–160〕

### 2.7 Reviewer notes (≤1000 Unicode code points; final draft 998)

```text
Review path: main window 1120x680; cue switch + volume are a fixed bottom row in the left panel, visible at scroll 0. In Guided sequences pick Wind-down (Resonant 3m→4-7-8 5m) or Quick reset (Box 3m→4-7-8 3m), or a rhythm + 3/5/10 min. Gaze the cloud and pinch or press Space; the cloud follows the phase with a 44sp countdown. At 180s it switches with a "Sequence 2/2 · 4-7-8 Breathing" capsule; pause freezes it. Completion panel shows streak/total minutes/month check-ins; Play again replays. Press C or tap Journal for the second window: its top companion bar shares the controller and mirrors phase, seconds and progress (frozen paused, hidden idle); trend, calendar, metrics and records sync live. Settings (S/gear): EN/中文, 3 text sizes, opaque transparency, reduce motion. Fallback inputs: controller/Enter/1/2/3/Esc. Run ./gradlew --offline testDebugUnitTest (JDK21/Android SDK; 125 green; see README). No uses-permission/INTERNET declared; audio bundled CC0. Demo script: docs/ROADSHOW.md.
```

- The Chinese reviewer note in 1.7 carries the full machine-specific reproduction command (`JAVA_HOME=$HOME/.local/share/mise/...`); the English version trims the env prefix to stay within 1000 code points and points to `README.md` for the exact environment. Both describe the same reproducible path as the canonical `vibelab.yaml` review_notes (line 59, 855 chars).
- 〔Sources: cloudbreath-xr/README.md lines 92–102, 130–151; cloudbreath-xr/PRIVACY.md lines 21–31〕

### 2.8 Age-rating points (with non-medical statement)

**A. Questionnaire facts (English summary; the full dimension-by-dimension table is in 1.8-A):**

- Type: wellness / relaxation tool, `category: application` (not a game).
- No violence, horror, blood, sexual content, drugs, alcohol, tobacco or gambling.
- No third-party game/film IP, characters or artwork: the cloud mark, icons and detail images are original vector / Pillow / real Compose renders; audio is CC0 natural sound.
- No user-generated content, social features, chat, accounts or sharing.
- No ads, in-app purchases, payments, analytics, crash reporting or push SDKs.
- No INTERNET permission and no `uses-permission` at all; no data collection; records stay in app-private storage.
- No camera, microphone, location, contacts, storage, body/hand/eye-tracking permissions; gaze/pinch/controller input is delivered by the PICO OS input stack.
- Not designed specifically for minors and collects no age information; platform-level PICO account real-name / anti-addiction / parental controls and client age gates are provided by PICO OS. 〔Sources: cloudbreath-xr/PRIVACY.md sections 1–3, 6; cloudbreath-xr/vibelab.yaml line 42; cloudbreath-xr/docs/VIBELAB_RULES.md line 45〕

**B. Recommended rating posture:** every content dimension is "none"; declare the lowest tier in the platform rating questionnaire (IARC-style questionnaires commonly map this to Everyone / 3+). The final rating is **pending (待核)** — it is set by the PICO/Vibe Lab questionnaire and review result.

**C. Non-medical statement (paste-ready; 500 code points):**

```text
Cloudbreath is a breathing-exercise and relaxation aid, not a medical device. It is not intended to diagnose, treat, relieve, or prevent any disease and does not replace advice from a qualified medical professional. The breathing rhythms and soundscapes are for everyday relaxation and focus practice only. If you have respiratory, cardiovascular, or other health conditions, or feel dizzy, short of breath, or unwell during practice, stop immediately and consult a qualified healthcare professional.
```

This statement was drafted for this package against the product's documented positioning as a general-user relaxation and breathing tool (PRIVACY.md line 78; README.md lines 15–17); have `{{发行主体}}` review it before submission (待核).

### 2.9 Permissions

**A. User-facing permission copy (paste-ready; 559 code points):**

```text
Cloudbreath requests no device permissions: it declares no network permission and runs fully offline; it does not use the camera, microphone, location, contacts or storage, and it requests no body, hand or eye tracking. Head tracking, gaze, pinch and controller input are provided by the PICO OS input stack; Cloudbreath only receives interaction events and never reads, records or uploads tracking data. Your practice records stay in the app's private storage on the headset and can be erased in Settings > Data & privacy, or removed by uninstalling the app.
```

**B. Reviewer technical note:** the manifest declares no `<uses-permission>`; the only related feature declaration is `<uses-feature android:name="android.hardware.vr.headtracking" android:required="false" />` (optional, no data collection); `android:allowBackup="false"`; runtime dependencies are AndroidX and the PICO Spatial SDK platform libraries only. 〔Source: cloudbreath-xr/PRIVACY.md lines 15–16, 36, 48–49; cloudbreath-xr/README.md lines 158–171〕

### 2.10 Detail image titles (English)

The English caption line is already rendered into each JPG by `tools/make_poster.py` (constants below verbatim); the suggested alt text is new copy for store accessibility / image captions. 〔Source: cloudbreath-xr/tools/make_poster.py lines 360–405〕

| File | On-image English caption (rendered) | Suggested store alt / caption (EN) |
| --- | --- | --- |
| `store/detail-1.jpg` | Spatial breathing stage · rhythms and CC0 soundscapes | An original soft cloud breathes with the 4-7-8 rhythm; phase labels and a countdown guide the spatial stage |
| `store/detail-2.jpg` | Soundscape mixer · three CC0 ambient channels | Rain, Forest birds and Wind channels with independent toggles and volume sliders, mixed fully offline |
| `store/detail-3.jpg` | Check-in journal · streak and practice stats | Journal window with 7-day trend bars, five-tier six-week calendar, streak and totals |
| `store/detail-4.jpg` | Completion loop · auto check-in and progress | Completion panel after a session: rhythm and duration, streak, total minutes and month check-ins, with Play again |
| `store/detail-5.jpg` | Accessibility · locale, text size, transparency and motion | Accessibility settings: English/中文 switch, three text sizes, opaque reduced-transparency and reduced motion |
| `store/detail-6.jpg` | Multi-window breath companion · live phase in the journal | The journal's live companion bar mirrors inhale/hold/exhale phase, seconds left and progress from the shared controller |

- Main poster `store/poster-2560x1440.jpg` renders the English brand title `Cloudbreath` (Chinese title `云息`) and the footer string `github.com/Boulea7/cloudbreath-xr  ·  Offline spatial breathing  ·  PICO Space Program`; the poster subtitle and feature chips are Chinese-only in the current pipeline, so an English-locale poster would need a localized subtitle pass (待核 / optional). 〔Source: make_poster.py lines 346–358, 654–657〕

---

## 3. 提交前占位符与待核清单

**必须由用户填写的占位符（本包不编造）：**

1. `{{发行主体}}`：商店后台的发行主体 / 开发者名称。仓库公开身份为 GitHub 账号 `Boulea7`、代码 `Copyright (c) 2026 Boulea7`，仓库地址 https://github.com/Boulea7/cloudbreath-xr （〔源：cloudbreath-xr/vibelab.yaml 第 63 行；cloudbreath-xr/README.md 第 177 行〕）；以个人还是主体名义发行、后台如何填写，由用户决定。
2. `{{联系邮箱}}`：`vibelab.yaml` 第 58 行 `contact_email` 仍是注释模板 `you@example.com`，未填写；需提供合法邮箱（CLI 校验合法邮箱、UTF-8 ≤155 字节）。〔源：vibelab.yaml 第 58 行；VIBELAB_RULES.md 第 199 行〕
3. `{{隐私政策网址}}`：仓内已有简体中文 `PRIVACY.md`（生效日期 2026-12-04），但商店要求可正常打开的隐私政策 URL（〔源：VIBELAB_RULES.md 第 436 行〕）；需用户把 `PRIVACY.md` 发布到公开地址（如公开仓库页面）后填入，本包不臆造网址。

**提交前需核对的待核事项：**

1. 赛事前缀 `【PICO Space Program 参赛作品】` 的位置（简介首行 vs 名称前缀）：团队四份参赛 kit 与 SOP 一致要求放简介首行，但本次核对的 8 页赛规 PDF 全文与赛事首页静态文本未检出该字符串，列为待复核 #1；提交前以当期 Space Program 报名 / 提交表单或 FAQ 为准。〔源：cloudbreath-xr/docs/VIBELAB_RULES.md 第 502、535 行〕
2. 最终年龄分级以 PICO / Vibe Lab 评级问卷与审核结论为准；本包 1.8/2.8 建议按「无不良内容」最低档申报。
3. PICO Store 正式口径（一句话 ≤60 字符、更新日志 ≤8000 字符、详情截图 4–7 张、视频 ≤100 MB、安装包 ≤4 GB）为本地规则文档转引官方审核标准页；提交前打开 https://developer-cn.picoxr.com/document/distribute/app-information-review/ 核对当期数值。〔源：VIBELAB_RULES.md 第 364 行〕
4. 英文区商店名称是否单用 `Cloudbreath`；当前海报管线的副标题与特性 chips 仅中文（`tools/make_poster.py` 第 346–356 行），若需要英文主海报副标题需补一次本地化。
5. 网页表单标签数量 / 自定义标签 maxlength、短描述字段上限以实际表单为准（规则文档口径：标签最多 10 个、自定义每个 ≤10 字符）。
6. 1.8-C / 2.8-C 非医疗声明为新拟合规文案，建议经 `{{发行主体}}` 负责人或法务复核后再上架。
7. 现行 `vibelab.yaml` 的 `app.id` 为 null、`commit_sha` 省略（CLI 用本地 Git HEAD）；网页表单路线需手填完整 40 位 SHA。所有提交、推送、adb 与头显操作由用户本人执行，本任务只产出本文档。

## 4. 来源清单

**本机文件（根目录 `~/Developer/Personal/cloudbreath-xr/`）：**

- S1 `README.md`（任务指定；产品功能、交互、隐私、许可、测试与物料总览）
- S2 `vibelab.yaml`（任务指定；应用名 / slogan / 描述 / 标签 / 版本说明 / 审核备注 / 构建与空间容器清单）
- S3 `store/README.md`（任务指定；商店物料规格、详情图来源与叙事顺序）
- S4 `PRIVACY.md`（隐私政策全文：权限、本地数据、未成年人保护、联系渠道）
- S5 `ASSET_CREDITS.md`（5 个 CC0 音频文件清单与来源；CC0 无法定署名义务，商店文案不收录作者名）
- S6 `app/src/main/kotlin/io/github/boulea7/cloudbreath/i18n/CloudbreathStrings.kt`（应用内中英双语官方措辞）
- S7 `tools/make_poster.py`（第 346–405 行：海报与 6 张详情图已渲染的中英文标题、副标题、chips、要点常量）
- S8 `docs/VIBELAB_RULES.md`（Vibe Lab 字段限制、标签字典、证据分级与官方 URL 转引，证据基线 2026-12-04）

**公开网页：**

- U1 PICO Vibe Lab 发布指南（字段与 Markdown 限制）：https://developer-cn.picoxr.com/document/distribute/upload-to-vibelab/
- U2 PICO 应用信息审核标准（Store 正式口径，待核当期数值）：https://developer-cn.picoxr.com/document/distribute/app-information-review/
- U3 PICO 开发者分发页：https://developer-cn.picoxr.com/distribute/
- U4 云息 Cloudbreath 公开代码仓库（MIT）：https://github.com/Boulea7/cloudbreath-xr
- U5 CC0 1.0 公有领域 dedication：https://creativecommons.org/publicdomain/zero/1.0/

本包所有产品功能、参数、数字（三种节律秒数、序列时长、760×980dp、1120×680、6 张详情图、11 张截图、125 个测试、SDK 6.3.4、minSdk 32 等）均来自 S1–S8 或 U1–U5；未使用任何第三方游戏 / 影视 IP 的名称、角色或美术；不含个人姓名、手机号、住址、邮箱、IP 地址、设备序列号、令牌或公司内部信息。

## 5. 字数自检记录（2026-12-04 脚本实测，Python `len()` 按 Unicode 码点）

| 字段 | 语言 | 码点数 | 平台限制 | 结论 |
| --- | --- | --- | --- | --- |
| 应用名 `云息 Cloudbreath` | 中 | 14 | ≤50 | 合规 |
| 副标题主用版（1.2） | 中 | 44 | ≤80 | 合规（与 S2 字段实测一致） |
| 副标题 Store 变体（1.2） | 中 | 31 | ≤60 | 合规 |
| 短描述（1.3） | 中 | 175 | 以表单为准（待核） | 可用 |
| 长描述代码块内（1.4） | 中 | 978 | ≤1000 | 合规；S2 清单字段含块尾换行实测 979 |
| 版本说明代码块内（1.6） | 中 | 739 | ≤1000 | 合规；S2 清单字段实测 740 |
| 审核备注新拟版（1.7） | 中 | 738 | ≤1000 | 合规 |
| 非医疗声明（1.8-C） | 中 | 143 | 无硬限制 | 可用 |
| 权限说明（1.9-A） | 中 | 178 | 无硬限制 | 可用 |
| 应用名 `Cloudbreath`（2.1） | 英 | 11 | ≤50 | 合规 |
| 副标题主用版（2.2） | 英 | 74 | ≤80 | 合规 |
| 副标题 Store 变体（2.2） | 英 | 56 | ≤60 | 合规 |
| 短描述（2.3） | 英 | 382 | 以表单为准（待核） | 可用 |
| 长描述（2.4） | 英 | 991 | ≤1000 | 合规 |
| 版本说明（2.6） | 英 | 983 | ≤1000 | 合规 |
| 审核备注（2.7） | 英 | 998 | ≤1000 | 合规（余量 2） |
| 非医疗声明（2.8-C） | 英 | 500 | 无硬限制 | 可用 |
| 权限说明（2.9-A） | 英 | 559 | 无硬限制 | 可用 |
| 中文自定义标签最长项 `4-7-8呼吸` | 中 | 7 | 每个 ≤10 | 合规 |
| 英文自定义标签最长项 `breathing` | 英 | 9 | 每个 ≤10 | 合规 |

> 注：Vibe Lab CLI 的 `review_notes` 按 Unicode code point 计数（S8 第 200、360 行）；网页表单按 JS string length（UTF-16 码元）时，本包文案均为 BMP 字符（中文与常用标点），中文每字 1 码元、无 emoji，两种计数一致。
