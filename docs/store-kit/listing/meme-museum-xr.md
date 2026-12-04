# 抽象名画馆 · 黄团修复师 — PICO 商店上架文案包（中英）

- 用途：PICO Vibe Lab / PICO Space Program 提交与 PICO 商店上架文案底稿，覆盖应用名、副标题、短描述、长描述、关键词、首发版本说明、审核员备注、年龄分级要点、权限说明、详情图标题，中英各一份。
- 事实基线日期：2026-12-04（与源仓库 vibelab.yaml、store/README.md、docs/GDD.md 记载的物料再生与验收基线一致）。
- 写入范围：仅本文件；未修改仓库内其他文件；未运行 adb、未推送。
- 合规口径：角色「黄团 / Blob」为项目原创；六幅画均为公有领域博物馆名作（作品名、作者、年代为史实信息）；全文不使用任何第三方梗图、游戏或影视 IP 的名称、角色与美术。
- 占位符（需创作者本人填写，本机文件未提供）：
  - {{发行主体}}：商店表单的发行 / 开发者主体名称。
  - {{联系邮箱}}：提交表单使用的联系邮箱；源仓库 vibelab.yaml 第 59 行注明 contact_email 暂不填写。
  - {{隐私政策网址}}：商店表单要求的公开隐私政策 URL；应用内已内置中英双语 PRIVACY.md，源仓库公开地址为 https://github.com/Boulea7/meme-museum-xr （PRIVACY.md 第 6 行导语说明其可作为表单隐私政策链接内容，最终商店 URL 待创作者确认）。
- 待核事项汇总见文末「来源与待核」。

---

# 一、简体中文文案（CN）

## 1. 应用名

- 主名称（与 vibelab.yaml `app.name`、GDD 抬头一致）：**抽象名画馆 · 黄团修复师**
- 英文名称（与 vibelab.yaml、store/README.md、GDD 一致）：**Meme Museum: Blob Restorer**
- 表单填写提示：若商店名称字段不接受间隔号「·」，按表单校验规则调整（去间隔号或换写法），具体字符限制待核当期表单。
- 命名依据：「抽象名画馆」为原创馆名；「黄团」是原创黄色团子吉祥物（GDD §8.1：无角、无翅膀、无现有卡通角色标志性元素，严禁使用任何已有角色名称、造型与梗）；名称不含第三方 IP。

## 2. 副标题

- 官方副标题（直接采用 vibelab.yaml `app.slogan`）：

  > 在 PICO 空间面板修复六幅被黄团涂鸦的世界名画：三类谜题、中英双语、全程离线的坐姿解谜。

- 短副标题备选（采用 GDD §14 字符串表 `app.subtitle`）：

  > 六幅名画，等你修复

- 英文对应短副标题：Six masterpieces waiting to be restored.

## 3. 短描述

- 标准版（核对实测：73 个汉字，含标点与「PICO」共 88 字符）：

  > 原创小黄团把六幅公有领域世界名画涂成了抽象画。在 PICO 空间面板里用找黄团、光序序列、碎片拼图三类温和谜题逐一修复，收集星级证书；中英双语、全程离线、无失败惩罚，全家可玩。

- 精简版（核对实测：41 个汉字，含标点共 47 字符，适配更短字段）：

  > 小黄团涂鸦了六幅世界名画，用三类轻松谜题把它们逐一修复。中英双语、全程离线、无失败，适合全家。

- 依据：/Users/ln/Developer/Personal/meme-museum-xr/vibelab.yaml 第 26-37 行；/Users/ln/Developer/Personal/meme-museum-xr/README.md「这是什么」；/Users/ln/Developer/Personal/meme-museum-xr/docs/GDD.md §1、§7。

## 4. 长描述

> 以下为可直接粘贴的长描述正文；vibelab.yaml 的 CLI description 字段限制 1–1000 字符且仅允许 H1–H3、加粗、列表、超链接、代码块，本稿按纯文本 + 列表组织，粘贴到支持富文本的商店后台时可保留加粗与列表。

**《抽象名画馆 · 黄团修复师》（Meme Museum: Blob Restorer）是一款面向 PICO 空间面板的原创、平静系坐姿解谜游戏。**

调皮的原创黄色团子「黄团」把六幅公有领域世界名画——《蒙娜丽莎》《星月夜》《呐喊》《戴珍珠耳环的少女》《神奈川冲浪里》《维纳斯的诞生》——涂鸦成了抽象名画。你将走进暖白的环形 3D 画廊，在每幅画的「修复台」上用三类谜题把画作逐一复原：

- **找黄团**：在画中找出躲藏的黄团涂鸦，支持悬停停留（600ms 进度环）或点击确认；
- **光序序列**：按画作本身暗示的路线与明暗顺序点亮灯光，带序号徽章、路线淡入与音效；按错只记录次数并免费给出提示脉冲，不重置进度、不扣星；
- **碎片拼图**：把托盘里的画片拖到淡淡的剪影槽位，靠近正确位置自动吸附，放对后涂鸦层渐变为原画；支持完整键盘协议，键盘-only 可通关。

每修复一幅画，都会播放交叉淡化 / 涟漪 / 光扫修复演出，并颁发含画名、作者、年份、星级、用时与日期的修复证书；证书自动收入六格图鉴。集齐六张证书解锁终章仪式与 1080×1350 分享卡，六画满星为 18/18。

**没有失败，只有帮助。** 游戏无倒计时、无生命、无分数惩罚；每幅画约 2–4 分钟，首次通关六幅约 18–25 分钟，可分多次完成，进度自动保存。卡住 20 秒黄团会探头给出提示；提示次数只影响 1–3 星评价，证书人人有份，任何玩家都能通关。

**双语与无障碍**：简体中文为默认语言，可一键切换 English，两套文案完整对等（各 233 个 i18n 键，见 README 测试说明）；提供黄团字幕（默认开）、三档文字缩放（1.0 / 1.15 / 1.3）、减少动态效果、高对比高亮、四档凝视确认时间（400–1000ms）；全部可交互控件命中区不小于 60px，状态同时用图标、形状、声音与文字表达，不只依赖颜色。

**离线与隐私**：游戏全程离线，不申请网络权限，无账号、无广告、无分析 / 崩溃上报 SDK，不收集个人信息；进度与设置只保存在应用私有存储，支持导出 / 导入 JSON 存档、把终章分享卡保存到「下载 / MemeMuseum」目录。唯一权限是普通权限「震动」，用于谜题成功时的本地短触觉反馈，可在设置中关闭。

**参赛前缀（可选，提交前复核）**：团队既定口径在长描述首行保留「【PICO Space Program 参赛作品】」前缀（vibelab.yaml 第 29-31 行）；提交前以当期 PICO Space Program 赛事表单 / FAQ 复核是否仍要求该前缀及措辞。

- 长描述正文字数（核对代理 2026-12-04 实测）：636 个汉字；含标点、列表符号与 Markdown 标记共 977 字符（含换行；去换行与 `**` 标记约 935 字符）；若 Vibe Lab CLI 的 1000 字符上限按 Unicode 字符严格计数，提交时以 vibelab.yaml 内现有 description 底稿（实测约 580 字符）为准，本稿用于商店网页后台。
- 依据：/Users/ln/Developer/Personal/meme-museum-xr/vibelab.yaml 第 30-37 行；/Users/ln/Developer/Personal/meme-museum-xr/README.md 第 17-37、212-222 行；/Users/ln/Developer/Personal/meme-museum-xr/docs/GDD.md §1-§7、§15、§19；/Users/ln/Developer/Personal/meme-museum-xr/PRIVACY.md 简体中文部分。

## 5. 关键词

- 主推关键词（建议按商店后台关键词字段长度上限取舍，逗号分隔）：

  名画, 美术馆, 解谜, 找物, 隐藏物品, 拼图, 序列点亮, 休闲游戏, 治愈, 亲子, 儿童益智, 艺术教育, 博物馆, 公有领域, 中英双语, 离线游戏, 坐姿游戏, PICO, 空间面板, 黄团, 修复, 证书, 无障碍

- 扩展词（若字段容量允许）：抽象名画馆, Meme Museum, Blob Restorer, 蒙娜丽莎, 星月夜, 呐喊, 戴珍珠耳环的少女, 神奈川冲浪里, 维纳斯的诞生, 放松, 无失败, 家庭游戏, 艺术科普, 手柄, 触觉反馈, 存档导出
- 注意：六幅画名是公有领域作品的史实名称，可作为内容关键词；不得加入任何第三方梗图 / 游戏 / 影视角色名或 IP 词（GDD §8.1、§19；任务合规要求）。
- 平台标签（vibelab.yaml `tags` 已选官方预设键）：`vibelab_server_vibe_app_tag_casual_puzzle`（休闲解谜）；`category: game`。其他商店分类 / 标签以当期后台枚举为准（待核）。
- 依据：/Users/ln/Developer/Personal/meme-museum-xr/vibelab.yaml 第 39-41 行；/Users/ln/Developer/Personal/meme-museum-xr/docs/GDD.md §2.1、§19。

## 6. 首发版本说明（版本 0.1.0，用户可见「新功能」文案）

> 首个版本上线内容：
>
> - 六幅公有领域名画的完整修复旅程：找黄团（5+4 个躲藏目标）、光序序列（5 步与 3 步两关）、碎片拼图（2×3 六块与 3×3 九块）三类谜题；
> - 环形 3D 画廊、修复演出、六张星级修复证书与证书图鉴，集齐后解锁终章仪式和 1080×1350 分享卡（满星 18/18）；
> - 简体中文默认、English 一键切换，双语字符串完整对等，切换后计数与界面实时刷新；
> - 自动存档（损坏备份与迁移）、存档 JSON 导出 / 导入、分享卡图片保存到设备「下载 / MemeMuseum」；
> - 字幕、三档文字缩放、减少动态效果、高对比高亮、可调凝视确认时间、手柄震动开关等无障碍与舒适设置；
> - 全程离线运行，不申请网络权限；仅声明震动权限提供本地短反馈。
>
> 版本号 0.1.0 与 vibelab.yaml `version.name` 一致。

- 工程侧首发说明（供提交表单的版本备注 / 内部记录，不必展示给玩家）：首个 Vibe Lab Android 宿主版本，Web 核心为无构建依赖 ES modules + vendored three.js r174（MIT），经 PICO Spatial Compose 平面面板（默认 1280×720dp）内 WebView 与 WebViewAssetLoader 以 https://appassets.androidplatform.net/ 离线加载；安全桥仅四方法（getLocale / saveGet / savePut / vibrate）；工具链 Gradle 8.13、AGP 8.13.2、compile/target SDK 35、minSdk 32、仅 arm64-v8a、16KB 页对齐。
- 依据：/Users/ln/Developer/Personal/meme-museum-xr/vibelab.yaml 第 54-58 行；/Users/ln/Developer/Personal/meme-museum-xr/README.md 第 132-181 行。

## 7. 审核员备注（Reviewer Notes，中文稿）

- 建议测试路径：启动应用 → 标题页点「开始修复」（有存档时可测「继续」）→ 环形画廊选站（点击画框 / 地面环 / 键盘 1–6 / 地图）→ 三类谜题各完整玩一关（找黄团悬停或点击；序列按编号点亮并故意按错一次验证温和提示；拼图拖拽吸附并用键盘 Tab+方向键通关一块）→ 返回键 / 菜单键打开暂停菜单 → 设置内切换 English、文字特大（1.3）、重看引导、开关震动 → 设置内导出存档（确认文件写入 Download/MemeMuseum）与导入 JSON → 终章生成并保存分享图片。
- 自动化验证基线（2026-12-04，本机已执行并全绿）：`JAVA_HOME=temurin-21 ./gradlew --offline assembleDebug testDebugUnitTest`（24 个 Kotlin JVM 单测）；`npm test`（109 个 Web node:test 用例）；`python3 -I tools/vibelab_check.py`（自检器 v1.2.0，PASS、0 WARN）；`python3 -I -m unittest discover -s tools`（66 个 Python 用例：检查器 44 + 图标管线 22）；1280×720 @DSF2 的 CDP 审计显示全部可见控件 getBoundingClientRect 不小于 60px、`--text-scale=1.3` 字号精确 1.3 倍且无横向溢出。
- 物料说明：图标（1024×1024）、R1001 三层 launcher 图标、2560×1440 海报与 detail-1..7 均为本作原创黄团素材与真实玩法截图（2560×1440），无第三方模板残留；详情图顺序为标题 / 画廊 / 找黄团 / 序列 / 拼图 / 证书 / 终章 18/18。
- 权限与网络：Manifest 仅声明 `android.permission.VIBRATE`，并由 `ManifestPermissionTest` 断言无 `INTERNET`；WebView 禁用文件 / 内容访问与多窗口，`shouldOverrideUrlLoading` 只放行 appassets 离线域名，其余导航拦截。
- 如实声明的未覆盖项：真机 PICO 头显上的安装运行与手柄马达震动验收尚未执行（该阶段任务约束不运行 adb，且创作者正在使用头显）；震动代码按 PICO Spatial SDK 6.3.4 的 `LocalHandControllerHaptic` 官方 API 接入并带系统 Vibrator 兜底，桥震动时长钳制 0–100ms。请审核侧如遇手柄震动异常，可先在设置关闭震动或依赖视觉 / 音效反馈，全部谜题不依赖震动。
- 提交前待创作者本人核对：GitHub 仓库 URL 与完整 Commit SHA、AI 工具 / 模型字段、{{联系邮箱}}、{{隐私政策网址}}、当期 Space Program 赛事规则。
- 依据：/Users/ln/Developer/Personal/meme-museum-xr/vibelab.yaml 第 60 行 `review_notes`；/Users/ln/Developer/Personal/meme-museum-xr/README.md 第 103-130、201-210 行；/Users/ln/Developer/Personal/meme-museum-xr/store/README.md 第 120-140 行。

## 8. 年龄分级要点（自评底稿，最终分级以平台问卷 / 审核为准）

- 总体判断：全年龄 / 家庭向的温和解谜游戏；无失败惩罚、无惊吓、无对抗。建议在 PICO / IARC 类分级问卷中按以下事实逐项如实作答，预期落在 Everyone / 3+ 一类区间；**官方分级结果待核**（以商店后台分级问卷与审核结论为准）。
- 暴力 / 血腥 / 武器：无。谜题反馈为柔和动画、五声音阶音效与短震动；错误操作只有琥珀色轻晃与软音（GDD §5.4、§12.2）。
- 恐怖 / 惊悚：无恐怖元素。《呐喊》为 1893 年公有领域表现主义名画，画面含焦虑人物形象，但游戏将其幽默化为黄团涂鸦与碎片修复对象，不做惊吓演出、无突脸 / 高频闪烁（闪烁频率 < 3Hz，GDD §15 第 8 条）。
- 色情 / 裸露：《维纳斯的诞生》为博物馆公有领域古典名画，含艺术史语境下的裸体形象，游戏呈现的是经 PD 扫描的原画与原创涂鸦叠加层，无色情、挑逗或性暗示内容；分级问卷若设「裸体 / 艺术」项，应按实际画面勾选并备注「公有领域古典艺术名作」。
- 语言 / 烟酒毒品 / 赌博：无脏话、无烟酒、无毒品、无赌博或抽奖机制；黄团台词为童趣口语（GDD §14 字符串表）。
- 政治 / 宗教：不涉及政治、宗教嘲讽；GDD §19 明确恶作剧为温和 meme 拼贴，不涉及政治、宗教嘲讽、暴力、低俗，对原作保持尊重。
- 商业与社交：无广告、无内购、无付费 DLC、无开箱 / 抽奖；无账号、无 UGC、无聊天 / 社交 / 排行榜、无外部浏览器跳转（宿主 WebView 仅放行离线 appassets 域名，其余导航拦截）。
- 数据与隐私：不收集个人信息，无第三方数据 SDK；详见第 9 节权限说明与 {{隐私政策网址}}。
- 合规待办（上线前）：《呐喊》扫描件的公有领域许可标签需由创作者 / 法务按发行地区复核（GDD §4.3、§19 已标注蒙克 1944 年卒的保守 heuristic 与美 / 欧 / 中保护期分析）；六幅画逐文件许可记录在 /Users/ln/Developer/Personal/meme-museum-xr/tools/paintings_metadata.json 与 web/art/CREDITS.json。
- 依据：/Users/ln/Developer/Personal/meme-museum-xr/docs/GDD.md §2.1、§15、§19；/Users/ln/Developer/Personal/meme-museum-xr/PRIVACY.md；/Users/ln/Developer/Personal/meme-museum-xr/store/README.md 物料表。

## 9. 权限说明（商店权限声明 / 隐私问卷用）

- **android.permission.VIBRATE（震动）**：普通权限（normal permission），安装时自动授予，不弹运行时授权框、不涉及数据访问。用途：三类谜题的本地触觉反馈（收集、吸附、序列正确等短脉冲；JS 桥震动时长钳制 0–100ms，生产链路优先 PICO LocalHandControllerHaptic 自定义脉冲、系统 Vibrator 兜底）。可在游戏设置中关闭手柄震动；关闭后所有反馈仍有视觉与音效等价表达。
- **不申请 android.permission.INTERNET（网络）**：六幅画作、3D 模型、环境贴图、音频、字体、脚本全部随 APK 内置，经 WebViewAssetLoader 以 https://appassets.androidplatform.net/ 离线加载；运行时零网络访问。ManifestPermissionTest 断言 VIBRATE 已声明且无 INTERNET（README 第 121-125 行）。
- **不申请存储权限**：导出存档 JSON 与保存终章分享卡 PNG 经 MediaStore.Downloads 写入公共目录 `Download/MemeMuseum/`（minSdk 32，无需 WRITE_EXTERNAL_STORAGE）；导入存档仅通过系统文件选择器读取用户主动选择的 JSON（WebChromeClient.onShowFileChooser）。
- **不申请**相机、麦克风、位置、通讯录、电话、短信、日历、身体传感器等任何其他权限；无手部追踪 / 眼动 / MR 能力声明（本里程碑仅实现 controller_support，vibelab.yaml 第 73-74 行）。
- **数据存储**：进度、设置、语言、证书仅存应用私有 SharedPreferences（Android）或 localStorage（浏览器）；`android:allowBackup="false"` 关闭系统备份；存档键限 `meme-museum:` 前缀、键长 ≤128、载荷 ≤256KiB。
- **数据收集与第三方共享**：无账号、无统计分析、无广告、无崩溃上报 SDK；不收集、不上传任何个人信息，不与第三方共享数据。
- **用户控制**：设置内「清除全部进度」需二次确认；卸载应用即删除全部私有数据；支持存档导出 / 导入自行备份迁移。
- **联系方式与政策**：发行主体 {{发行主体}}；联系邮箱 {{联系邮箱}}；隐私政策 {{隐私政策网址}}（应用内「素材与许可 → 隐私政策」内置中英双语全文；公开仓库 https://github.com/Boulea7/meme-museum-xr 含 PRIVACY.md 与 Issues 反馈渠道）。
- 依据：/Users/ln/Developer/Personal/meme-museum-xr/PRIVACY.md 全文；/Users/ln/Developer/Personal/meme-museum-xr/README.md 第 145-175、212-222 行；/Users/ln/Developer/Personal/meme-museum-xr/vibelab.yaml 第 57-60 行。

## 10. 详情图标题与图上文案建议（对应 store/ 物料）

> 物料规格与内容以 /Users/ln/Developer/Personal/meme-museum-xr/store/README.md 为准：图标 1024×1024 JPG；海报与 detail-1..7 均为 2560×1440 JPG（≤5 MiB），detail 由 1280×720 CSS 像素、deviceScaleFactor 2 的真实玩法捕获直接导出为 2560×1440。以下标题可用于商店截图标题位、图上排版或图片 alt 文本；图中已含的中文标题排版以 store/poster-2560x1440.jpg 为准。

| 物料文件 | 详情图标题（中文） | 建议图上短文案 / 说明 |
| --- | --- | --- |
| icon-1024.jpg | 应用图标：黄团 | 原创黄色团子「黄团」置于青色玻璃卡与 R1001 圆底上；无文字或仅馆名缩写（以已生成图标为准） |
| poster-2560x1440.jpg | 抽象名画馆 · 黄团修复师 | 主海报双语标题 + 特性 chips + 真实「蒙娜丽莎·找黄团」截图；副标「六幅名画，等你修复」 |
| square-poster-1024.jpg | 方形宣传图 | Space Program 方形海报：图标 + 中英双语标题 |
| detail-1.jpg | 第 1 张：开场——黄团在标题画面等你 | 标题页：黄团 + 馆内名画背景；主按钮「开始修复」 |
| detail-2.jpg | 第 2 张：环形画廊，六座展厅任选 | 六展厅画廊与引导；地图 / 证书入口；进度「修复进度 0/6」 |
| detail-3.jpg | 第 3 张：蒙娜丽莎 · 找出 5 只黄团 | 找物玩法：60px 热区标记、悬停 dwell 环、进度「黄团 1/5」 |
| detail-4.jpg | 第 4 张：星月夜 · 顺着漩涡点亮光序 | 序列玩法：编号光点、螺旋路线、呼吸引导与五声音阶反馈 |
| detail-5.jpg | 第 5 张：呐喊 · 把 6 块碎片拖回家 | 拼图玩法：2×3 碎片托盘、25% 透明剪影槽位、靠近吸附 |
| detail-6.jpg | 第 6 张：修复证书，每幅一张 | 证书卡：画名 / 作者 / 年份 / 三星 / 用时 / 日期，自动收入证书墙 |
| detail-7.jpg | 第 7 张：终章——六画全修复 18/18 | 终章分享卡（1080×1350）：六证集齐、满星 18/18、可保存分享 |

- 截图顺序与叙事一致：标题 → 画廊 → 找黄团（P1）→ 光序（P2）→ 拼图（P3）→ 证书 → 终章（detail-7 由真实通关逻辑驱动，分享卡读数 18/18）。
- 标题撰写口径：只描述本作原创内容与公有领域画名，不出现任何第三方梗图 IP 名称；不承诺当前宿主未实现的手势 / 眼动 / 沉浸式 XR 能力（本里程碑为空间平面面板 + 手柄射线 / 指针，vibelab.yaml 第 71-74 行）。
- 依据：/Users/ln/Developer/Personal/meme-museum-xr/store/README.md 第 11-23、103-114 行；/Users/ln/Developer/Personal/meme-museum-xr/vibelab.yaml 第 42-51 行。

---

# 二、English Listing Copy（EN）

## 1. App Name

- Primary English name (matches vibelab.yaml, store/README.md, GDD): **Meme Museum: Blob Restorer**
- Chinese name (for the Simplified-Chinese store locale): **抽象名画馆 · 黄团修复师**
- Naming note: "Blob" (黄团) is the project's original yellow blob mascot; the name and artwork contain no third-party meme, game, film or cartoon IP. The six paintings are public-domain masterpieces and their titles are historical fact.

## 2. Subtitle / Tagline

- Official bilingual-manifest slogan (Chinese source: vibelab.yaml `app.slogan`; English rendering for the store):

  > Restore six world-famous paintings doodled over by an original yellow blob — three puzzle types, full Simplified-Chinese / English bilingual support, and a fully offline seated puzzle experience on the PICO spatial panel.

- Short tagline (from GDD §14 `app.subtitle`):

  > Six masterpieces waiting to be restored.

- Alternate shorter tagline: A calm, family-friendly art-restoration puzzle in your PICO spatial panel.

## 3. Short Description

- Standard version (measured 315 characters including spaces):

  > An original yellow blob has doodled all over six public-domain masterpieces. Restore them in a warm circular gallery with three gentle puzzle types — hidden-blob hunt, ordered light sequences and drag-and-snap tiles. Bilingual (Simplified Chinese / English), fully offline, no fail states, fun for the whole family.

- Compact version (measured 209 characters including spaces):

  > A mischievous original yellow blob scribbled on six classic paintings. Fix them with three cozy puzzle types: find hidden blobs, light sequences and snap tiles. Bilingual, offline, no penalties — for all ages.

- Source: /Users/ln/Developer/Personal/meme-museum-xr/vibelab.yaml lines 26-37; /Users/ln/Developer/Personal/meme-museum-xr/README.md "What is this"; /Users/ln/Developer/Personal/meme-museum-xr/docs/GDD.md §1, §7.

## 4. Long Description

**Meme Museum: Blob Restorer is an original, calm seated puzzle game built for the PICO spatial panel.**

A mischievous original yellow blob named Blob (黄团) has turned six public-domain masterpieces — the Mona Lisa, The Starry Night, The Scream, Girl with a Pearl Earring, The Great Wave off Kanagawa and The Birth of Venus — into abstract "meme" paintings. Step into a warm, circular 3D gallery and restore each work at its restoration bench with three tested puzzle types:

- **Find the Blobs**: hunt down the hidden yellow doodles inside each painting. Hover-and-dwell (a 600 ms progress ring) or click / tap to confirm.
- **Light Sequences**: light the painting's markers in the order hinted by its brushwork and light — numbered badges, a fading route line and musical cues guide you. A wrong press only records the mistake and offers a free hint pulse; progress is never reset and stars are never lost.
- **Tile Puzzles**: drag shuffled painting crops onto faint ghost slots; tiles snap when close and the doodle layer fades back into the original artwork. A full keyboard protocol lets you complete every puzzle without a pointer.

After each restoration, a cinematic cross-fade / ripple / light-sweep plays and you receive a Restoration Certificate showing the painting title, artist, year, star rating, time and date. Certificates fill a six-slot archive. Restoring all six unlocks the finale ceremony and a 1080×1350 share card — up to 18/18 stars.

**There is no failure, only help.** No countdown, no lives, no score penalties. Each painting takes about 2–4 minutes; a first full playthrough is roughly 18–25 minutes and can be split across sessions, with automatic saves. After 20 seconds of idleness Blob peeks out with a hint; hint use only affects the 1–3 star rating, and every player earns all six certificates.

**Bilingual and accessible**: Simplified Chinese is the default with a one-tap switch to English and full key parity (233 i18n keys per locale). Options include Blob subtitles (on by default), three text-size steps (1.0 / 1.15 / 1.3), reduced motion, high-contrast highlights and four dwell-time settings (400–1000 ms). Every interactive control has a hit area of at least 60 px, and state is always conveyed by icon, shape, sound and text — never color alone.

**Offline and private**: the game runs entirely offline. It requests no network permission, has no account, no ads and no analytics / crash-reporting SDK, and collects no personal information. Progress and settings live only in app-private storage; you can export / import a JSON save and save the finale share card to `Download/MemeMuseum`. The only declared permission is VIBRATE, used for short local haptic cues and toggleable in settings.

**Contest prefix (optional, verify before submission)**: the team's standing convention keeps a first-line prefix "【PICO Space Program 参赛作品】 / PICO Space Program entry" in the manifest description; confirm the current contest form / FAQ wording before submitting (noted in vibelab.yaml lines 29-31).

- Source: /Users/ln/Developer/Personal/meme-museum-xr/vibelab.yaml lines 30-37; /Users/ln/Developer/Personal/meme-museum-xr/README.md lines 17-37, 212-222; /Users/ln/Developer/Personal/meme-museum-xr/docs/GDD.md §1-§7, §15, §19; /Users/ln/Developer/Personal/meme-museum-xr/PRIVACY.md (English section).

## 5. Keywords

- Primary keyword set (comma-separated; trim to the store backend's keyword limit, which is to be verified against the current form):

  puzzle, museum, art, masterpiece, hidden object, find hidden, jigsaw, tile puzzle, light sequence, casual game, cozy, relaxing, family, kids, educational, art history, public domain, bilingual, Chinese, English, offline game, seated game, PICO, spatial panel, blob, restore, certificate, accessibility

- Extended keywords (if capacity allows): Meme Museum, Blob Restorer, Mona Lisa, Starry Night, The Scream, Girl with a Pearl Earring, The Great Wave, Birth of Venus, no fail, stress-free, family game, art education, controller, haptics, save export

- Compliance note: the six painting titles are historical names of public-domain works and may be used as content keywords; do not add any third-party meme / game / film / cartoon IP names (GDD §8.1, §19; task rules).
- Platform tag already selected in the manifest: `vibelab_server_vibe_app_tag_casual_puzzle` (casual puzzle); category `game`. Other store categories / tags follow the current backend enumeration (to be verified).
- Source: /Users/ln/Developer/Personal/meme-museum-xr/vibelab.yaml lines 39-41; /Users/ln/Developer/Personal/meme-museum-xr/docs/GDD.md §2.1, §19.

## 6. What's New — First Release (version 0.1.0, player-facing)

> First release of Meme Museum: Blob Restorer:
>
> - A complete restoration journey across six public-domain masterpieces with three puzzle types: Find the Blobs (5 and 4 hidden targets), Light Sequences (5-step and 3-step levels) and Tile Puzzles (2×3 = 6 and 3×3 = 9 pieces);
> - A circular 3D gallery, restoration cinematics, six star-rated certificates and a certificate archive; completing all six unlocks the finale ceremony and a 1080×1350 share card (18/18 stars);
> - Full Simplified-Chinese default with one-tap English switch and complete bilingual parity, with live counter and UI refresh on language change;
> - Automatic saves with corrupt-save backup and migration, JSON save export / import, and share-card image saving to the device `Download/MemeMuseum` folder;
> - Accessibility and comfort options: subtitles, three text-size steps, reduced motion, high-contrast highlights, adjustable dwell time and a haptics toggle;
> - Fully offline: no network permission requested; only the VIBRATE permission for short local feedback.
>
> Version 0.1.0 matches `version.name` in vibelab.yaml.

- Engineering release note (for the submission form's version notes / internal record, not for players): first Vibe Lab Android host; the dependency-free ES-module web core with vendored three.js r174 (MIT) runs inside a PICO Spatial Compose planar panel (default 1280×720 dp) WebView loaded offline via WebViewAssetLoader at https://appassets.androidplatform.net/; the minimal security bridge exposes only getLocale / saveGet / savePut / vibrate; toolchain Gradle 8.13, AGP 8.13.2, compile/target SDK 35, minSdk 32, arm64-v8a only, 16 KB page alignment.
- Source: /Users/ln/Developer/Personal/meme-museum-xr/vibelab.yaml lines 54-58; /Users/ln/Developer/Personal/meme-museum-xr/README.md lines 132-181.

## 7. Reviewer Notes (English)

- Suggested test path: launch → Start Restoring (also test Continue with an existing save) → choose a station in the circular gallery (click a frame / floor ring, press 1–6, or use the map) → complete one level of each puzzle type (find: hover-dwell or click; sequence: light the numbered order and deliberately press wrong once to verify the gentle hint; tiles: drag-snap and also complete one tile with the keyboard Tab + arrow keys) → open the pause menu with Back / Menu → in Settings switch to English, set text size to Extra Large (1.3), replay the guide, toggle haptics → export a save (verify the file lands in Download/MemeMuseum) and import a JSON → reach the finale and save the share image.
- Automated verification baseline (2026-12-04, run locally and all green): `JAVA_HOME=temurin-21 ./gradlew --offline assembleDebug testDebugUnitTest` (24 Kotlin JVM unit tests); `npm test` (109 web node:test cases); `python3 -I tools/vibelab_check.py` (checker v1.2.0, PASS with 0 warnings); `python3 -I -m unittest discover -s tools` (66 Python cases: 44 checker + 22 icon pipeline); a 1280×720 @DSF2 CDP audit confirmed every visible control has getBoundingClientRect ≥ 60 px, `--text-scale=1.3` scales fonts exactly 1.3× with no horizontal overflow.
- Assets: the 1024×1024 icon, the R1001 three-layer launcher icon, the 2560×1440 poster and detail-1..7 are all original Meme Museum artwork and real 2560×1440 gameplay captures; no third-party template artwork remains; detail order is title / gallery / find / sequence / tiles / certificate / finale 18/18.
- Permissions and network: the Manifest declares only `android.permission.VIBRATE`, and `ManifestPermissionTest` asserts VIBRATE is declared and INTERNET is absent; the WebView disables file/content access and multiple windows, and `shouldOverrideUrlLoading` allows only the offline appassets domain while intercepting all other navigation.
- Honestly disclosed gap: on-device PICO headset acceptance — install/run and controller-motor haptics — has not yet been executed (this phase was constrained not to run adb while the creator was using the headset). Haptics are implemented against the official PICO Spatial SDK 6.3.4 `LocalHandControllerHaptic` API with a system Vibrator fallback; bridge duration is clamped to 0–100 ms. If controller haptics behave unexpectedly, reviewers can disable vibration in Settings; all puzzles remain fully playable with visual and audio feedback alone.
- Before submission the creator must verify: the final GitHub repository URL and full Commit SHA, the AI tool/model fields, {{联系邮箱}}, {{隐私政策网址}}, and the current Space Program contest rules.
- Source: /Users/ln/Developer/Personal/meme-museum-xr/vibelab.yaml line 60 (`review_notes`); /Users/ln/Developer/Personal/meme-museum-xr/README.md lines 103-130, 201-210; /Users/ln/Developer/Personal/meme-museum-xr/store/README.md lines 120-140.

## 8. Age-Rating Points (self-assessment draft; final rating subject to platform questionnaire / review)

- Overall: an all-ages / family-friendly gentle puzzle game with no fail states, no jump scares and no combat. Answer the PICO / IARC-style questionnaire truthfully against the facts below; the expected band is Everyone / 3+, but the **official rating is to be verified** via the store questionnaire and review decision.
- Violence / gore / weapons: none. Feedback is soft animation, pentatonic sound cues and short haptics; wrong inputs produce an amber shake and a gentle blip only (GDD §5.4, §12.2).
- Horror / fear: no horror content. The Scream is a public-domain 1893 Expressionist masterpiece depicting an anxious figure, but in this game it is a humorous Blob-doodle and tile-restoration object with no scare jumps and no high-frequency flashing (flash rates below 3 Hz; GDD §15 item 8).
- Sexual content / nudity: The Birth of Venus is a museum public-domain classical painting containing artistic nudity in an art-historical context; the game shows the PD scan with an original procedural doodle layer and contains no erotic or suggestive content. If the questionnaire has an "nudity / art" item, answer according to the actual image and note "public-domain classical fine art".
- Language / alcohol / drugs / gambling: no profanity, no tobacco, alcohol or drugs, no gambling or loot-box mechanics; Blob's lines are child-friendly colloquial text (GDD §14 string table).
- Politics / religion: no political or religious mockery; GDD §19 defines the pranks as gentle meme collage that does not touch politics, religion, violence or vulgarity and treats the originals with respect.
- Commerce and social: no ads, no in-app purchases, no paid DLC, no loot boxes; no accounts, no UGC, no chat / social / leaderboards, no external browser navigation (the host WebView allows only the offline appassets domain and intercepts the rest).
- Data and privacy: no personal information collected and no third-party data SDKs; see section 9 and {{隐私政策网址}}.
- Pre-launch compliance to-do: the Public-Domain label of the specific The Scream scan must be checked by the creator / legal counsel per distribution region (GDD §4.3, §19); per-file license records live in /Users/ln/Developer/Personal/meme-museum-xr/tools/paintings_metadata.json and web/art/CREDITS.json.
- Source: /Users/ln/Developer/Personal/meme-museum-xr/docs/GDD.md §2.1, §15, §19; /Users/ln/Developer/Personal/meme-museum-xr/PRIVACY.md; /Users/ln/Developer/Personal/meme-museum-xr/store/README.md asset table.

## 9. Permission Notes (store permission declaration / privacy questionnaire)

- **android.permission.VIBRATE**: a normal permission granted automatically at install; no runtime prompt and no data access. It drives short local haptic cues for correct collects / snaps / sequence steps (the JS bridge clamps duration to 0–100 ms; production path prefers the PICO LocalHandControllerHaptic custom pulse with a system Vibrator fallback). Haptics can be switched off in Settings; all feedback has equivalent visual and audio cues.
- **No android.permission.INTERNET**: every painting, 3D model, environment texture, audio file, font and script is bundled in the APK and loaded offline via WebViewAssetLoader at https://appassets.androidplatform.net/; the game never touches the network at runtime. `ManifestPermissionTest` asserts VIBRATE is declared and INTERNET is absent (README lines 121-125).
- **No storage permission**: exporting the save JSON and saving the finale share-card PNG write to the public `Download/MemeMuseum/` folder via MediaStore.Downloads (minSdk 32; no WRITE_EXTERNAL_STORAGE needed); importing a save reads only a JSON file the user explicitly picks through the system file chooser (WebChromeClient.onShowFileChooser).
- **No other permissions**: no camera, microphone, location, contacts, phone, SMS, calendar or body sensors; no hand-tracking / eye-tracking / MR capability is claimed — this milestone implements only `controller_support` (vibelab.yaml lines 73-74).
- **Data storage**: progress, settings, language and certificates are kept only in app-private SharedPreferences (Android) or localStorage (browser); `android:allowBackup="false"` disables system backup; save keys are restricted to the `meme-museum:` prefix with a 128-char key limit and 256 KiB payload cap.
- **Collection and sharing**: no accounts and no analytics, advertising or crash-reporting SDK; no personal information is collected or uploaded and no data is shared with third parties.
- **User control**: Settings → Clear All Progress requires confirmation; uninstalling removes all app-private data; export / import lets users back up or move saves.
- **Contact and policy**: publisher {{发行主体}}; contact email {{联系邮箱}}; privacy policy {{隐私政策网址}} (a bilingual full text is built into the app under Credits & Licenses → Privacy Policy; the public repository https://github.com/Boulea7/meme-museum-xr contains PRIVACY.md and GitHub Issues as the feedback channel).
- Source: /Users/ln/Developer/Personal/meme-museum-xr/PRIVACY.md (full file); /Users/ln/Developer/Personal/meme-museum-xr/README.md lines 145-175, 212-222; /Users/ln/Developer/Personal/meme-museum-xr/vibelab.yaml lines 57-60.

## 10. Detail-Image Titles and On-Image Copy (matching store/ assets)

> Specs and content follow /Users/ln/Developer/Personal/meme-museum-xr/store/README.md: icon 1024×1024 JPG; poster and detail-1..7 are 2560×1440 JPG (≤5 MiB), with details exported from real 1280×720@DSF2 gameplay captures. Use the titles below for screenshot title slots, overlay text or image alt text; the poster already carries the bilingual title typography.

| Asset | Detail-image title (English) | Suggested on-image short copy / note |
| --- | --- | --- |
| icon-1024.jpg | App icon: Blob | Original yellow blob mark on a teal glass card inside the R1001 circle; no wordmark (as generated) |
| poster-2560x1440.jpg | Meme Museum: Blob Restorer | Wide poster: bilingual title, feature chips, real Mona Lisa find-puzzle frame; tagline "Six masterpieces waiting to be restored" |
| square-poster-1024.jpg | Square promo poster | Space Program square poster with icon + bilingual title |
| detail-1.jpg | 1 — Opening: Blob waits on the title screen | Title frame: Blob with gallery masterpieces behind; primary button "Start Restoring" |
| detail-2.jpg | 2 — Circular gallery: six halls to choose from | Six-painting gallery and tutorial; map / certificates entries; progress "Restoration 0/6" |
| detail-3.jpg | 3 — Mona Lisa: find all 5 Blobs | Find puzzle: 60 px hit markers, hover dwell ring, progress "Blobs 1/5" |
| detail-4.jpg | 4 — The Starry Night: light the swirl in order | Sequence puzzle: numbered markers, spiral route, breathing guidance and pentatonic cues |
| detail-5.jpg | 5 — The Scream: drag 6 tiles home | Tile puzzle: 2×3 tray, 25% ghost outline slots, snap-on-near |
| detail-6.jpg | 6 — Restoration certificate, one per painting | Certificate card: title / artist / year / stars / time / date, auto-added to the archive |
| detail-7.jpg | 7 — Finale: all six restored, 18/18 | Finale share card (1080×1350): six certificates, 18/18 stars, save and share |

- Caption order follows the narrative: title → gallery → find (P1) → sequence (P2) → tiles (P3) → certificate → finale (detail-7 is driven through the real completion logic, so the share card reads 18/18).
- Wording rule: describe only original content and public-domain painting names; never name third-party meme IPs; do not promise hand tracking, eye tracking or immersive XR features not implemented in this milestone (the shipped build is a planar spatial panel with controller ray / pointer input; vibelab.yaml lines 71-74).
- Source: /Users/ln/Developer/Personal/meme-museum-xr/store/README.md lines 11-23, 103-114; /Users/ln/Developer/Personal/meme-museum-xr/vibelab.yaml lines 42-51.

---

# 三、来源与待核

## 事实来源（均为本机文件，事实基线 2026-12-04；撰稿任务未访问外网，核对代理仅联网复核了第 6 条公开仓库 URL）

1. /Users/ln/Developer/Personal/meme-museum-xr/README.md — 项目定位、三类谜题、六画目录、双语与测试数量、Android 宿主与权限、隐私离线口径、素材许可、路线图与真机验收缺口。
2. /Users/ln/Developer/Personal/meme-museum-xr/vibelab.yaml — 提交清单权威底稿：app.name / slogan / description / tags / category、version 0.1.0 与 notes、review_notes 测试路径与验证命令、build 工具链与 features（仅 controller_support）、spatial 配置、contact_email 留空说明。
3. /Users/ln/Developer/Personal/meme-museum-xr/store/README.md — 物料清单与规格（icon 1024、poster 与 detail-1..7 为 2560×1440 真实截图 / 原创素材）、详情图叙事顺序、提交前校验命令。
4. /Users/ln/Developer/Personal/meme-museum-xr/docs/GDD.md — 设计基线：设计支柱、六画谜题参数与目标数、星级规则、无障碍、舒适度、内容尺度与法律合规（§19）、双语字符串表（§14）、会话时长。
5. /Users/ln/Developer/Personal/meme-museum-xr/PRIVACY.md — 中英双语隐私政策全文：无 INTERNET、仅 VIBRATE、本地存储、MediaStore 下载、无 SDK、联系渠道。
6. 公开仓库 URL（记录于 vibelab.yaml 第 64 行 `build.repo_url` 与 PRIVACY.md 第 21、32 行）：https://github.com/Boulea7/meme-museum-xr ；核对代理 2026-12-04 实测仓库页 HTTP 200（页面标题含 Meme Museum: Blob Restorer），main 分支 PRIVACY.md raw 亦 HTTP 200 且内容与本机一致；完整 Commit SHA、AI 工具/模型字段与联系邮箱仍需创作者提交前核对。

## 待核 / 需创作者补充清单

- {{发行主体}}、{{联系邮箱}}、{{隐私政策网址}} 三个占位符必须在提交表单前替换；本机仓库按设计不记录真实邮箱与主体信息。
- PICO 商店 / Vibe Lab 当期表单的应用名、副标题、短描述、长描述、关键词字段字符上限与关键词条数、分类 / 标签枚举：本包给出的字数为自估，粘贴前按后台校验复核；vibelab.yaml 已知 CLI description 上限 1–1000 字符且 Markdown 受限。
- 「【PICO Space Program 参赛作品】」前缀是否仍为当期赛事要求及准确措辞，以当期赛事表单 / FAQ 为准（vibelab.yaml 第 29 行已注明提交前复核）。
- 年龄分级最终结论以平台分级问卷与审核为准；《呐喊》具体扫描件的公有领域标签需按发行地区完成法务复核（GDD §4.3、§19）。
- 真机 PICO 头显安装运行与手柄震动验收尚未执行（源文件明确记载未运行 adb）；审核员备注已如实披露，提交前建议补做一次真机验收并更新备注。
- 提交前核对 GitHub 仓库 URL、完整 40 位 Commit SHA、AI 工具 / 模型字段（vibelab.yaml 第 63-70 行）。
- 本包所有测试数量（Web 109、Kotlin 24、Python 66、i18n 每语言 233 键）与检查器版本 v1.2.0 均引自源仓库 2026-12-04 文档；若后续代码变更，以重新运行的测试输出为准。

## 使用说明

- 中文区块（第一部分）用于简体中文商店 locale 与 Vibe Lab 中文表单；English 区块（第二部分）用于英文 locale 与海外 / 英文审核备注。
- 每个字段下的「依据」行供撰稿与审核追溯，粘贴到商店后台时可删除；表格中的详情图标题可直接作为截图命名 / 标题位文案。
- 本文件仅为文案底稿，不代表已提交；未对源仓库或看板仓库的其他文件做任何修改。
