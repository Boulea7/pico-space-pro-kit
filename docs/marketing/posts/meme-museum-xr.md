# 抽象名画馆 · 黄团修复师 · 社媒与短视频内容包

> 交付内容：B 站动态 3 条、小红书笔记 2 篇（标题备选/正文/标签/配图）、X 英文帖 3 条、30 秒短视频分镜表（含旁白与制作备注）、封面文案（竖版 9:16 / 小红书 3:4 / B 站 16:9）、发布节奏与发布前检查。
> 事实基线日期：2026-12-04。产品事实只取自源仓库 `/Users/ln/Developer/Personal/meme-museum-xr` 的 README.md（下称 [README]）、docs/GDD.md（[GDD]）、store/README.md（[STORE]），并交叉核对同看板 `docs/store-kit/listing/meme-museum-xr.md` 与 `vibelab.yaml`（[YAML]）。
> 公开仓库已核验：`https://github.com/Boulea7/meme-museum-xr` 于 2026-12-04 经 `gh repo view` 核验 visibility=PUBLIC、默认分支 main、远端最新提交 `37cbcab`；`gh release list` 与 tags 为空（尚无 Release/标签）；PICO 商店是否已上架待核（[YAML] `app.id: null`）。
> 占位符：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 由发行方填写；`{{PICO 商店链接}}` 待商店草稿/上架后替换；社媒成稿中的仓库链接可直接使用上面的公开 URL。
> 诚实口径：当前里程碑是 PICO Spatial Compose 平面面板内的离线 WebView 宿主（默认 1280×720dp）加同一份 Web 核心（桌面/移动浏览器可运行），清单只声明 `controller_support`；沉浸式 WebXR 谜题层、手势/眼动、真机手柄震动验收均未完成（[README] 路线图；[YAML] `features`；[README] 提交状态段）。对外不宣称「全沉浸 VR / 手势 / 眼动 / 已上架 / 有评分下载量」。
> 合规：黄团为项目原创角色（[GDD] §8.1 明令不得使用、改名或影射任何现有卡通角色）；六幅画名与作者是公有领域史实信息；全包不出现任何第三方梗图、游戏、影视 IP 的名称、角色或美术；不含姓名、手机号、住址、邮箱、IP、序列号、内部群名与人名。

## 0. 事实弹药库（文案只能引用这些）

| # | 真实事实 | 依据 |
| --- | --- | --- |
| 1 | 中文名《抽象名画馆 · 黄团修复师》、英文名 Meme Museum: Blob Restorer；版本 0.1.0；PICO Space Program / Vibe Lab 参赛候选 | [README] 第 1-3 行；[YAML] `app.name`、`version.name` |
| 2 | 原创黄色团子「黄团」：圆身布丁/麻薯形、主体黄 `#FFD23F`、暖近黑圆点眼带白高光、一根向右弯小卷毛、暖粉腮红、短圆手；squash-and-stretch 动画；无任何现有角色标志性元素 | [GDD] §8.1-8.3；[README] 首段 |
| 3 | 六幅公有领域名画：蒙娜丽莎（达·芬奇）、星月夜（梵高）、呐喊（蒙克 1893）、戴珍珠耳环的少女（维米尔）、神奈川冲浪里（葛饰北斋）、维纳斯的诞生（波提切利）；PD/PD-Art 扫描叠加运行时程序化黄团涂鸦层 | [README]「这是什么」；[GDD] §4.1-4.6、§19 |
| 4 | 三类谜题与数量：找黄团（P1 共 5 只＝肩后大团+4 迷你；P6 共 4 只）；顺序点亮（P2 星夜 5 步沿螺旋向外、P4 珍珠 3 步按光泽明暗）；碎片拼图（P3 呐喊 2×3=6 块、P5 冲浪里 3×3=9 块，近槽自动吸附） | [GDD] §4.7 总览表、§5 |
| 5 | 核心交互：悬停/凝视 600ms dwell 环或点击/扳机确认；拼图拖到正确槽位 0.12m（桌面兜底 80px）内 120ms 吸附；完整键盘协议（Tab 聚焦、Enter/Space 拾起放下、方向键移动、Esc 取消），键盘-only 可通关 | [README]「怎么玩」；[GDD] §5.1-5.3 |
| 6 | 无失败设计：无倒计时/生命/惩罚；序列按错、拼图放错只记录 wrongAttempts，不重置进度不扣星；闲置 20 秒黄团探头提示；提示使用只影响 1-3 星；六张证书人人有份 | [GDD] §1 支柱 7、§6-7；[README] 星级提示节 |
| 7 | 节奏：每幅画 2-4 分钟；首次通关六幅约 18-25 分钟，可分 2-3 次会话；进度自动存档（浏览器 localStorage 键 `meme-museum:v1` 含损坏备份；Android 桥写应用私有 SharedPreferences） | [GDD] §2.2；[README] 存档节 |
| 8 | 修复闭环：修复电影（交叉淡化/涟漪/光扫 4-8 秒）→ 证书卡（画名/作者/年份/星级/用时/日期）→ 六格证书图鉴 → 终章仪式与 1080×1350 分享卡；六画满星 18/18 | [README]「这是什么」；[STORE] detail-6/7 行 |
| 9 | 环形 3D 画廊：圆形展厅内径 12m、6 站沿圆周每 60° 一个；暖白墙 `#F6F1E7`、浅橡木框 `#C9A876`、白色液态玻璃 UI、交互青 `#2E7D7B`；three.js r174 vendored（MIT）、PBR 材质/HDRI/聚光 | [GDD] §9.2-9.5；[README] 目录结构 |
| 10 | 双语与无障碍：zh-CN 默认、一键 en-US，各 233 个 i18n 键；黄团字幕默认开；字号 1.0/1.15/1.3；减少动态效果；高对比高亮；凝视确认 400-1000ms 可调；可交互命中区 ≥60px；状态同时用图标/形状/声音/文字表达 | [README] 测试节；[GDD] §15；商店文案包 §4 |
| 11 | 隐私离线：全程离线、Manifest 不申请 INTERNET（有 `ManifestPermissionTest` 断言）；无账号/广告/分析/崩溃上报 SDK；不收集个人信息；仅 VIBRATE 普通权限（本地短触觉、可在设置关闭、桥钳制 0-100ms）；支持 JSON 存档导出/导入、分享卡保存到 `Download/MemeMuseum/` | [README]「隐私与离线」；`PRIVACY.md`；[YAML] `review_notes` |
| 12 | 现成宣传物料（均为本作原创素材与真实截图，2026-12-04 再生）：`store/icon-1024.jpg`、`poster-2560x1440.jpg`、`square-poster-1024.jpg`、`detail-1..7.jpg`（2560×1440，由 1280×720@DSF2 真实玩法捕获导出；叙事顺序：标题/画廊/找团/序列/拼图/证书/终章 18-18）；`docs/media/` 另有 certificate-p1、collection-certs、finale-share、share-card-full、puzzle-find-in-progress、vandalised-mona-lisa 等 PNG | [STORE] 内容表与捕获说明；源仓库 `docs/media/` 目录 |
| 13 | 工程基线（2026-12-04 文档记载全绿）：Web 109 个 node:test；Kotlin 24 个 JVM 单测；Python 66 个（检查器 44+图标管线 22）；vibelab_check v1.2.0 PASS、0 WARN；代码 MIT；素材台账 46 条（`web/art/CREDITS.json`、`ASSET_CREDITS.md`） | [README] 测试与素材许可节；[STORE] 校验节 |
| 14 | 赛事时间窗：PICO Space Program 报名与提交截止 2026-12-19 09:00（看板记载主线程已核对赛事官网与规则 PDF）；12-04 至 12-18 每周五至周日北京/上海/广州字节办公室开放线下真机调试（每天 3 时段、每时段最多 3 组，官网预约） | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/BOARD.md` 第 118 行；规则 PDF URL 见 `docs/research/claude-sweep/quest-homebrew.md` 第 27 行；发布前以官网为准（待核） |

---

## 1. B 站动态（3 条，按发布顺序选用）

> 平台口径：B 站动态适合「独立开发 + 实机画面」口吻；每条配 3-9 张图，优先用源仓库 `store/detail-1..7.jpg` 真实截图与宽海报。动态正文字数上限、话题标签数量与活动规则以发布时 B 站后台为准（待核）。

### 1.1 首发亮相动态（配 6-9 图，建议内容包首发日）

**正文（可直接复制）：**

> 一只原创小黄团，把六幅世界名画涂成了它的恶作剧现场——而我的工作，是把画一幅一幅修回来。
>
> 我们做了一款平静系空间解谜游戏《抽象名画馆 · 黄团修复师》（Meme Museum: Blob Restorer），正在参加 PICO Space Program。
>
> 🟡 主角「黄团」是完全原创的黄色团子：圆点眼、一根小卷毛、软乎乎的挤压拉伸动画，会偷笑、会小跑、会在你卡住时从画框边探头。
> 🖼️ 六幅画都是公有领域名作：蒙娜丽莎、星月夜、呐喊、戴珍珠耳环的少女、神奈川冲浪里、维纳斯的诞生，用的是 PD / PD-Art 扫描件。
> 🧩 三种很轻的谜题：
> 　· 找黄团：在画里找出躲藏的黄团，凝视停留 0.6 秒或点一下确认（蒙娜丽莎关藏了 5 只）；
> 　· 点亮序列：顺着星夜漩涡的笔触从中心向外点亮 5 个光点，按错只轻晃一下、免费给提示，不重置不扣星；
> 　· 碎片拼图：把画片拖到淡淡的剪影槽位，靠近自动吸附（呐喊 6 块、冲浪里 9 块）。
>
> 每修好一幅，涂鸦层会在光扫里淡回原画，然后颁发一张带画名、作者、年份、星级、用时的修复证书；六张集齐解锁终章仪式和 1080×1350 分享卡，满星 18/18。
>
> 没有倒计时、没有失败、没有惩罚；每幅 2-4 分钟，进度自动保存。简体中文默认、一键 English；全程离线、不申请网络权限、无账号无广告无分析 SDK，只有一个可关闭的震动反馈。手柄、鼠标、键盘（键盘-only 可通关）都能玩。
>
> 开源仓库（代码 MIT，含 README、GDD 与全部素材台账）：
> https://github.com/Boulea7/meme-museum-xr
>
> PICO 商店链接确定后会在评论区置顶；真机头显验收还在排队，后续会发实机录屏。欢迎 star、提 Issue，也欢迎蹲一个上线提醒！
>
> #抽象名画馆# #黄团修复师# #MemeMuseum# #PICO# #PICOSpacePro# #独立游戏# #解谜游戏# #名画# #治愈游戏#

**配图顺序（文件均在 `/Users/ln/Developer/Personal/meme-museum-xr/store/`）：**
1. `poster-2560x1440.jpg`（双语主海报 + 真实找黄团画面）
2. `detail-1.jpg`（标题画面：黄团 + 馆名 + 开始修复）
3. `detail-2.jpg`（环形画廊六展厅）
4. `detail-3.jpg`（蒙娜丽莎找黄团，60px 热区）
5. `detail-4.jpg`（星月夜光序序列）
6. `detail-5.jpg`（呐喊 2×3 碎片拼图）
7. `detail-6.jpg`（修复证书卡）
8. `detail-7.jpg`（终章分享卡 18/18）
9. `icon-1024.jpg`（原创黄团图标）

**事实依据：** 定位与三类谜题 [README] 首段与「这是什么」；目标数与时长 [GDD] §4.7、§2.2；无失败与提示 [GDD] §1、§6-7；证书/分享卡 [README] 修复闭环条、[STORE] 内容表；离线隐私 [README]「隐私与离线」；仓库公开状态 2026-12-04 经 `gh repo view` 核验；参赛与截止时间见本文件 §0 第 14 条。

**评论区置顶（发布后立即自发）：**

> 上手只要一个动作：盯住发光的黄团（或点它）。三种谜题都有键盘等价操作：Tab 聚焦、回车拾起、方向键移动、回车放下、Esc 取消。仓库里 `npm test` 有 109 个 Web 测试，欢迎开发者看代码、提 Issue。PICO 商店页和真机录屏出来后第一时间更新在这里。

**事实依据：** 键盘协议 [README]「谜题内键盘操作」；测试数量 [README] 测试节（2026-12-04 基线）。

### 1.2 玩法细节动态（配 detail-3/4/5 三张玩法图 + 30 秒视频）

**正文（可直接复制）：**

> 做《抽象名画馆》时，我们坚持一件事：谜题的答案就藏在画本身里。
>
> 🔍 蒙娜丽莎关是「找黄团」：大黄团挤在她左肩后面举双手比耶，背景的石桥桥洞、河面反光、蜿蜒小路、山顶岩石里还藏了 4 只迷你黄团，一共 5 只。恶作剧只发生在背景和画框边缘，不挡她的脸。
> ✨ 星月夜关是「顺序点亮」：正确顺序就是梵高漩涡的走向——从最中间的旋眼开始，顺着旋转方向一圈圈向外，最后点亮最大的月亮；修复模式下有淡淡的螺旋轨迹，当前目标会呼吸脉冲。
> 🧩 呐喊关是「碎片拼图」：黄团模仿捧脸呐喊，声波把画震成 2×3 共 6 块；到第五站神奈川冲浪里升级成 3×3 共 9 块，已拼好的邻缝会显示淡线帮忙判断。
>
> 所有「答错」都很温柔：序列按错，光点琥珀色轻晃 300ms + 一声软音，已完成的进度不重置，还会免费高亮下一个目标；拼图放错就停在原地，不吸附、不惩罚。卡住 20 秒，黄团会从画框边探出头给具体提示。
>
> 截图全部是 1280×720 真实玩法捕获导出的 2560×1440 画面，不是概念图。30 秒剪辑见同条视频。六幅画里你最想先修哪一幅？评论区点名，我们可以先剪那关的完整演示。

**配图：** `store/detail-3.jpg`、`store/detail-4.jpg`、`store/detail-5.jpg` 三张玩法详情图；视频用本文件 §4 分镜成片。

**事实依据：** 各关恶作剧与参数 [GDD] §4.1-4.5；错误反馈与提示 [GDD] §5.4、§6；截图捕获管线 [STORE] 第 103-114 行。

### 1.3 开发幕后 / 原创与合规动态（配 icon + 证书图 + 素材台账截图）

**正文（可直接复制）：**

> 一个独立开发的美术馆，开张前想认真交代三件事：
>
> 1）黄团是原创角色。设计文档里写死了：无角无翅膀无龙兽特征，严禁使用、改名或影射任何现有黄色卡通角色的名称、造型与梗。它的签名是头顶一根向右弯的小卷毛和麻薯形波浪底边；通关时会戴上一顶迷你白色修复师小帽。
> 2）六幅画全部走公有领域路径：达·芬奇、梵高、维米尔、葛饰北斋、波提切利逝世都超过 100 年；《呐喊》作者蒙克 1944 年逝世，我们按更保守的口径，上线前会由创作者按发行地区复核具体扫描件的 PD 许可标签，优先用 PD-Art 明确标注 Public Domain 的版本。每个素材的作者、来源 URL、许可都登记在 `web/art/CREDITS.json`（46 条）和 `ASSET_CREDITS.md`。
> 3）技术上不堆东西：Web 核心是原生 ES Modules + vendored three.js r174，无打包器、无 npm 运行时依赖；Android 宿主是 PICO Spatial Compose 平面面板里的 WebView，经 WebViewAssetLoader 只加载离线 `appassets` 域名，不申请网络权限；JS 桥只有 getLocale / saveGet / savePut / vibrate 四个方法。
>
> 基线日的验证：Web 109 个 node:test、Kotlin 24 个 JVM 单测、Python 66 个素材/检查器用例全部通过，Vibe Lab 自检器 v1.2.0 零 WARN。代码 MIT。
>
> 还差最后一步：在真实 PICO 头显上做安装与手柄震动验收（开发期间头显一直在用，没有跑 adb），以及按 12 月 19 日的赛事截止完成提交。进展会继续发动态。

**配图：** `store/icon-1024.jpg`、`store/detail-6.jpg`（证书）、`docs/media/collection-certs.png`（证书图鉴）、`ASSET_CREDITS.md` 或 CREDITS 台账的本地截图（截图中不得含任何个人路径/用户名，发布前裁切）。

**事实依据：** 原创红线 [GDD] §8.1、§19；《呐喊》合规注记 [GDD] §4.3、§19；素材台账数量 [README] 素材与许可节；架构与桥 [README] Android 宿主节；测试与检查器 [README] 测试节、[STORE] 校验节；真机验收缺口 [README] 路线图、[STORE] 末段。

---

## 2. 小红书笔记（2 篇，建议分别用创作者账号与亲子/治愈角度发布）

> 发布口吻说明：本包成稿以项目第一人称「我们」撰写，符合小红书对真实创作者内容的偏好；不伪装成普通家长测评（本机舆情调研 `docs/research/claude-sweep/cn-social.md` 记录了平台对营销号/AI 内容的信任风险）。图片比例建议 3:4（1080×1440 为平台常用竖图规格，当期规格待核）；游戏自带 1080×1350（4:5）分享卡可直接使用。

### 2.1 笔记 A · 亲子艺术启蒙向

**标题备选（5 选 1）：**

1. 带娃「修名画」的小游戏，玩完记住了六幅世界名画
2. 一只黄团子大闹美术馆，孩子主动要把画修好
3. 亲子共玩｜没有失败的名画解谜，2-4 分钟一局
4. 蒙娜丽莎身后藏了 5 只小黄团？这个艺术启蒙游戏太会了
5. 不用出门的美术馆：六幅公有领域名画 + 三类温和谜题

**正文（可直接发布）：**

🎨 我们做了一款适合亲子一起玩的解谜小游戏：《抽象名画馆 · 黄团修复师》（Meme Museum: Blob Restorer），正在参加 PICO Space Program。

故事是这样的：一只完全原创的黄色小团子「黄团」太调皮，把六幅世界名画涂鸦成了它的恶作剧现场——
🖼️ 蒙娜丽莎肩膀后探出一只比耶的大黄团，背景里还藏了 4 只迷你黄团；
✨ 星月夜的星星被换成了一张张圆脸，漩涡的光序乱了；
😱 呐喊被它的「声波」震成了 6 块碎片；
🦪 维纳斯的贝壳里也趴着一只大黄团……

孩子的任务不是打怪，而是当「修复师」，用三种很轻的操作把画复原：
🔍 找黄团：在画里点出躲藏的团子，或者盯住它 0.6 秒；
✨ 亮灯序：顺着梵高漩涡的笔触，从中心向外按顺序点亮；
🧩 拼碎片：把画片拖到淡淡的影子上，靠近就会「咔」地吸住。

为什么适合家长陪玩：
✅ 没有倒计时、没有生命、没有失败惩罚，按错只轻轻晃一下还免费给提示，不会有孩子急哭；
✅ 每修好一幅就发一张「修复证书」，上面有画名、作者、年份——玩六幅下来，蒙娜丽莎、星月夜、呐喊这些名字自然就记住了；
✅ 六幅画都是公有领域博物馆名作的高清扫描，修复后原画完整、庄重地「活过来」，笑点只来自原创黄团，不糟蹋原作；
✅ 一局一幅画 2-4 分钟，一次玩一两幅刚好；六幅全通关约 18-25 分钟，可以分好几天；
✅ 简体中文默认、可切 English；有字幕、三档大字号、减少动效；全程离线、无广告无账号、不收集个人信息，只有可关闭的震动反馈。

平台是 PICO 空间面板（手柄/鼠标/键盘都能玩，键盘也能全程通关）；同一个 Web 核心在桌面和移动浏览器也能跑。开源仓库在这里：
https://github.com/Boulea7/meme-museum-xr
PICO 商店链接和真机录屏会在评论区更新～

你家孩子会先被哪幅画吸引？评论区聊聊～

**标签（直接复制）：**
#亲子游戏 #儿童益智 #艺术启蒙 #名画 #世界名画 #博物馆 #解谜游戏 #找物游戏 #拼图 #PICO #PICOSpacePro #VR游戏 #亲子时光 #周末遛娃 #治愈系游戏 #独立游戏 #国产独立游戏 #离线游戏

**配图顺序（9 图）：**
- 封面：`store/square-poster-1024.jpg`（方图，信息流稳）或 `store/poster-2560x1440.jpg` 裁切 3:4（裁切时保留左侧标题与黄团，裁掉右侧截图边缘，发布前目视检查）
- 图 2：`store/detail-2.jpg`（环形画廊六展厅）
- 图 3：`store/detail-3.jpg`（蒙娜丽莎找 5 只黄团）
- 图 4：`docs/media/vandalised-mona-lisa.png`（涂鸦后的蒙娜丽莎，黄团肩后探头）
- 图 5：`store/detail-4.jpg`（星夜光序）
- 图 6：`store/detail-5.jpg`（呐喊拼图）
- 图 7：`store/detail-6.jpg`（修复证书，含作者年份）
- 图 8：`docs/media/collection-certs.png`（六格证书图鉴）
- 图 9：`store/detail-7.jpg`（终章 18/18 分享卡）

**事实依据：** 亲子定位与目标玩家 [GDD] §2.1；各画恶作剧与目标数 [GDD] §4；无失败/证书/时长 [GDD] §1、§2.2、§7；离线隐私 [README]「隐私与离线」；配图文件存在性已核对 `store/` 与 `docs/media/` 目录。

### 2.2 笔记 B · 打工人治愈解压向

**标题备选（5 选 1）：**

1. 下班玩 3 分钟，我把六幅名画修好了
2. 没有失败的解谜游戏，专治下班脑子转不动
3. 被一只原创黄团子治愈：在环形美术馆里修名画
4. 不卷分数不计时，这款「修画」游戏我能玩一晚上
5. 黄团把名画涂了，而我是来善后的修复师

**正文（可直接发布）：**

🌿 最近在做一款「零压力」解谜游戏，自己加班后也会玩两局：《抽象名画馆 · 黄团修复师》。

设定一句话：一只原创黄团子「黄团」把六幅公有领域名画涂成了抽象现场，而你是被美术馆请来的修复师。

它的「轻」是认真设计过的：
· 每幅画一个 2-4 分钟的完整小仪式：被恶作剧 → 动手修 → 画活过来 → 拿证书，随时能摘设备/关页面，进度自动存；
· 没有倒计时、没有生命值、没有失败。序列按错，光点晃一下、软音「哎呀」一声，进度不重置还白送提示；拼图放错就停在原地；
· 卡住 20 秒，黄团会从画框边探出头，用字幕告诉你线索（它没有真人配音，只有 Web Audio 合成的啾鸣，五声音阶，很软）；
· 想刷三星就少用提示，想放松就跟着提示走——证书人人有份，六张集齐还有金色终章和 18/18 分享卡。

画面是白天的美术馆白盒子：暖白墙、浅木画框、水磨石地面、柔和射灯、白色液态玻璃卡片；所有搞笑都集中在黄团和涂鸦层，画廊本体始终安安静静、很博物馆。配色是暖白 + 交互青 `#2E7D7B` + 黄团黄 `#FFD23F`，截图随便截都干净。

三种玩法换着来不累：找藏起来的黄团（蒙娜丽莎 5 只、维纳斯 4 只）、按画里的路线点亮光点（星夜 5 步、珍珠 3 步）、拖拽吸附碎片（呐喊 6 块、冲浪里 9 块）。

六幅画是蒙娜丽莎、星月夜、呐喊、戴珍珠耳环的少女、神奈川冲浪里、维纳斯的诞生，全部公有领域扫描；黄团是我们自己画的原创角色，没有蹭任何现成梗图 IP。

默认简体中文、一键 English；全程离线、无广告无账号无数据收集，唯一权限是可关闭的震动。PICO 空间面板版正在参加 PICO Space Program（12 月 19 日截止提交），开源仓库在这：
https://github.com/Boulea7/meme-museum-xr
商店链接和真机录屏后续评论区补。

你下班之后靠什么回血？解谜、拼东西还是单纯发呆？评论区见～

**标签（直接复制）：**
#治愈游戏 #解压游戏 #休闲游戏 #解谜游戏 #找物 #拼图 #名画 #博物馆 #艺术 #PICO #VR游戏 #独立游戏 #国产独立游戏 #离线游戏 #电子榨菜 #睡前玩什么 #打工人日常

**配图顺序（9 图）：**
- 封面：`store/detail-1.jpg`（标题画面黄团挥手，暖白画廊虚化）或 `store/poster-2560x1440.jpg`
- 图 2：`store/detail-2.jpg`（环形画廊氛围）
- 图 3：`docs/media/puzzle-find-in-progress.png`（找黄团进行中，dwell 环）
- 图 4：`store/detail-4.jpg`（星夜序列 + 螺旋路线）
- 图 5：`store/detail-5.jpg`（拼图托盘与剪影槽）
- 图 6：`docs/media/certificate-p1.png`（证书特写）
- 图 7：`docs/media/finale-share.png`（终章分享卡）
- 图 8：`store/square-poster-1024.jpg`（图标 + 双语标题）
- 图 9：`store/icon-1024.jpg`（黄团图标）

**事实依据：** 节奏/无失败/提示 [GDD] §1、§2.2、§6；美术与色板 [GDD] §9；合成音效无配音 [GDD] §8.5；六画与原创口径 [GDD] §4、§19；权限隐私 [README]「隐私与离线」；截止时间 [BOARD.md] 第 118 行。

---

## 3. X（Twitter）英文帖（3 条，单条均按 ≤280 字符撰写，发布前用平台计数器复核）

> 用法：第 1 条作首发帖（附 `store/poster-2560x1440.jpg` 或 30 秒视频）；第 2 条作玩法帖（附 detail-3/4/5）；第 3 条作原创/合规帖（附 icon + detail-6 证书）。建议首发后用 3.4 的跟帖串补发时长、无障碍与六画名单。X 字符计数对 emoji 与部分字符按加权计算，粘贴前用平台计数器复核。

### 3.1 Post 1 · Announcement

```text
Meet Meme Museum: Blob Restorer — an original yellow blob doodled over six public-domain masterpieces. Restore the paintings with 3 gentle puzzles (find blobs, light sequences, snap tiles). No fail states, offline, bilingual. PICO Space Program entry.
https://github.com/Boulea7/meme-museum-xr
```

- 配图：`store/poster-2560x1440.jpg`（16:9，X 时间线友好）或 §4 的 30 秒成片。
- 事实依据：定位与六画 [README] 首段、[GDD] §4；无失败/离线/双语 [GDD] §1、[README] 隐私节；参赛状态 [YAML] 与本文件 §0-14；仓库 URL 已核验 PUBLIC。

### 3.2 Post 2 · Gameplay hook

```text
Three gentle puzzles, zero pressure:
🔍 Find 5 hidden blobs in the Mona Lisa
✨ Light the Starry Night swirl in order (5 steps)
🧩 Drag 6-9 tiles onto ghost slots — they snap
Wrong taps never reset progress; idle 20s brings a hint.
#indiegame #PICO #puzzlegame
```

- 配图：`store/detail-3.jpg`、`detail-4.jpg`、`detail-5.jpg` 三张（或合成一张三格图，合成时不得添加第三方素材）。
- 事实依据：谜题参数与目标数 [GDD] §4.7、§5；错误不惩罚与 20 秒提示 [GDD] §5.4、§6；证书字段 [README] 修复闭环条。

### 3.3 Post 3 · Originality & respect for the art

```text
Our rule: every joke in Meme Museum comes from our ORIGINAL yellow blob — never third-party meme IP. The six paintings are public-domain masterpieces; the real art returns after each puzzle. MIT code, offline, no ads or trackers.
https://github.com/Boulea7/meme-museum-xr
```

- 配图：`store/icon-1024.jpg` + `store/detail-6.jpg`（证书）或 `docs/media/collection-certs.png`。
- 事实依据：原创角色红线 [GDD] §8.1、§19；六画 PD 来源 [README] 素材与许可节；MIT/离线/无 SDK [README] LICENSE 与隐私节。

### 3.4 可选跟帖（Thread replies，接在 Post 1 下）

```text
How long to beat? Each painting is a 2-4 minute restoration ritual; all six take about 18-25 minutes on a first run, split across sessions with autosave. Three star ratings only depend on hints used — every player gets all six certificates.
```

```text
Accessibility first: full keyboard play (Tab/Enter/arrows/Esc), subtitles on by default, three text sizes, reduced motion, high-contrast highlights, adjustable dwell time (400-1000ms), 60px hit areas. zh-CN default with full English parity (233 i18n keys each).
```

```text
The six restored works: Mona Lisa, The Starry Night, The Scream, Girl with a Pearl Earring, The Great Wave off Kanagawa and The Birth of Venus — all public-domain scans; the original artwork returns after every restoration.
```

- 事实依据：时长 [GDD] §2.2；星级与证书 [GDD] §7；无障碍参数 [GDD] §15、[README] 测试节；六画目录 [GDD] §4.7。

**发布备注：** 英文帖不使用任何第三方梗图/影视/游戏 IP 词；`PICO` 为目标平台事实性提及。三条主帖与跟帖均已按 X 加权计数规则（URL 按 t.co 23 字符、emoji 计 2）核验 ≤280；粘贴时仍以平台计数器为准。若 X 当期链接卡片需要 `{{PICO 商店链接}}`，商店上线后把仓库链接替换或并列；发帖时间与频率由运营按账号受众决定（本包不编造最佳发布时间数据）。

---

## 4. 30 秒短视频分镜表

**成片规格建议：** 主版本 9:16、1080×1920、30fps、总时长 29.5-30.0 秒，供抖音 / 小红书 / 视频号 / B 站竖屏 / YouTube Shorts / X 视频；另剪 16:9、1920×1080 的 B 站横版（detail 帧满幅 + 上下字幕条）。所有画面均来自源仓库现成真实截图与物料（路径见表），不使用任何第三方 IP 画面；字幕烧录（多数用户静音刷视频）。

| 镜号 | 时间 | 画面 / 镜头（素材） | 烧录字幕（中文） | 旁白 / 音效 | 剪辑备注 |
| --- | --- | --- | --- | --- | --- |
| 1 | 0.0-2.5s | 涂鸦后的蒙娜丽莎特写缓推：黄团从左肩后探头比耶（`docs/media/vandalised-mona-lisa.png`，1600×1000） | 主标题：六幅名画，被一只黄团涂了／副行：原创解谜《抽象名画馆》 | 黄团偷笑合成音（giggle）+ 轻快起拍 | 竖版用 contain 完整放入，上下以同图模糊放大填充；主字居中偏上 |
| 2 | 2.5-5.0s | 标题画面：黄团在馆名旁挥手、暖白画廊虚化（`store/detail-1.jpg`），可叠 `store/poster-2560x1440.jpg` 标题排版 | 抽象名画馆 · 黄团修复师／Meme Museum: Blob Restorer | 收集「啵」音 + 标题轻铃 | 0.3s 淡入；中英双行，中文用衬线感大字 |
| 3 | 5.0-8.0s | 环形画廊六站全景缓慢横移（`store/detail-2.jpg`） | 一座环形画廊，六幅公有领域名画 | 柔和环境底噪 + 黄团小跑脚步声 | Ken Burns 横移 ≤6%；地灯环可加青色微亮 |
| 4 | 8.0-12.0s | 找黄团玩法：`store/detail-3.jpg` 与 `docs/media/puzzle-find-in-progress.png` 交叉淡化；后期叠加 600ms dwell 进度环动画 | ① 找黄团：盯住 0.6 秒，找出 5 只 | 收集音（音高随数量递增） | 进度环用交互青 `#2E7D7B` 描边；圆点进度 1/5→5/5 可做数字跳动 |
| 5 | 12.0-16.0s | 星月夜序列：`store/detail-4.jpg`，沿螺旋路线做依次点亮的光效动画 | ② 点亮序列：顺着漩涡，从中心向外 | 五声音阶 C-D-E-G-A 递增音 | 光点依次亮起与音效对齐；错误轻晃镜头不出现（只展示正确路径） |
| 6 | 16.0-20.0s | 碎片拼图：`store/detail-5.jpg`，用平移/缩放模拟拖片入槽，槽位闪光 | ③ 碎片拼图：拖回剪影，靠近自动吸住 | 柔和「咔嗒」吸附音 | 可做两次快切（6 块关与 9 块关各 1s）；吸附瞬间加 120ms 轻微缩放 |
| 7 | 20.0-23.5s | 暖金光扫转场 → 修复证书卡（`store/detail-6.jpg` 2560×1440；`docs/media/certificate-p1.png` 1600×1000） | 修好一幅，领一张修复证书（画名·作者·年份·星级） | 修复琶音 + 光扫 whoosh | 光扫用暖金 `#F5A623` 从左到右；证书卡上浮 180ms |
| 8 | 23.5-26.5s | 终章：`store/detail-7.jpg` 与 1080×1350 的 `docs/media/share-card-full.png` 交替，六证墙 `docs/media/collection-certs.png` | 六画全修复 · 满星 18/18 | 庆祝琶音 C5-E5-G5-C6 + 星屑音 | 分享卡 4:5 竖版可直接占主画面；数字 18/18 放大强调 |
| 9 | 26.5-29.0s | 卖点卡：`store/icon-1024.jpg` 黄团图标居中，三条 chips 依次弹入（青底白字胶囊） | 无失败·2-4 分钟一局／中英双语·全程离线／手柄·鼠标·键盘 | 三个轻 blip 对应 chips | 背景用暖白 `#F6F1E7` + 青色 `#2E7D7B`；chips 文案与事实卡一致 |
| 10 | 29.0-30.0s | 尾板：青色底 + 图标 + 馆名 + 赛事与链接行 | PICO Space Program 参赛作品／{{PICO 商店链接}} 或 github.com/Boulea7/meme-museum-xr／评论区蹲上线 | 黄团挥手音（peek_boop）收尾 | 链接文字停留满 1s；若平台不允许外链，尾板只留「评论区见」 |

**旁白全文（可选配音，约 130 字，轻快语速约 4.5 字/秒，可按成片节奏删句）：**

> 一只原创小黄团，把六幅世界名画涂成了恶作剧现场。走进环形画廊，用三种轻谜题把画修回来：找出藏起来的黄团，顺着漩涡点亮星光，把碎片拖回原位。没有失败，只有提示；每修好一幅，都有一张修复证书。六幅全修复，集齐十八颗星。抽象名画馆·黄团修复师，PICO Space Program 参赛作品，等你来当修复师。

- 配音口径：游戏内黄团无真人配音、只有合成啾鸣（[GDD] §8.5）；本旁白是营销视频旁白，可用真人配音或纯字幕 + 游戏音效，二者不冲突。
- 音乐与音效：优先录制/使用游戏内 CC0 音频与 Web Audio 合成团子音效（台账 `web/art/CREDITS.json`、`ASSET_CREDITS.md`）；若另加 BGM，只选 CC0/已授权轻快曲目并留存许可记录；不使用未授权流行歌曲。
- 竖版重构纪律：16:9 截图一律 contain 进 1080×1920，上下用同图模糊放大填充（与 `tools/make_poster.py` 的 letterbox 做法一致，[STORE] 第 96-101 行），不要硬裁画面边缘——海报管线曾因 cover 裁剪切掉「蒙娜丽莎」「回到中央」文字（[STORE] 第 98-100 行）。字幕避开平台右侧互动按钮与底部文案区（安全边距为经验值，发布前按各平台当期模板核对，待核）。
- 字体与字幕样式：中文烧录可用仓库自带 `tools/fonts/NotoSansSC-VF.ttf`（Noto Sans SC，SIL OFL 1.1，[STORE] 第 116-118 行）；1080 宽下主字幕 ≥64px，白字 + 深暖灰 `#2E2A24` 半透明底条或柔描边，正文对比度 ≥4.5:1（[GDD] §9.6）。
- 素材口径：本镜表画面均为 2D Web 核心在 1280×720@DSF2 的真实玩法捕获与官方物料，**不是 PICO 头显真机实拍**；真机验收完成后可补拍手柄操作/头显画面替换镜 3-6 的部分镜头，并在文案中如实说明。
- 导出与提交：社媒版按各平台当期规格导出（分辨率/码率/时长限制以平台后台为准，待核）；若作为 PICO Vibe Lab 清单视频，[YAML] `videos` 注释要求 MP4、1080p/1440p、≤500 MiB、最多 3 个（选填）。

---

## 5. 封面文案

> 通用规范：主标题在手机信息流缩略图下仍可读（1080 宽画布主字 ≥96px、≤14 个汉字）；白字配深暖灰 `#2E2A24` 柔影或青色 `#2E7D7B` 底条；关键词可用黄 `#F0B429` 强调；关键信息避开平台右侧按钮区与底部文案区；字体用 OFL 的 Noto Sans SC / 思源宋体或平台授权字体。

### 5.1 竖版短视频封面（9:16，1080×1920；抖音 / 小红书 / 视频号 / Shorts）

- 底图：镜 1 钩子帧 `docs/media/vandalised-mona-lisa.png` 或 `store/detail-3.jpg`，contain 入竖版画布 + 同图模糊填充；黄团在蒙娜丽莎肩后探头是最强视觉钩子。
- 主标题（3 选 1，均 ≤12 字）：
  - A（冲突钩子）：**名画被黄团涂了**
  - B（价值钩子）：**六幅名画，等你修复**
  - C（玩法钩子）：**找出藏起来的黄团**
- 副标题（≤16 字）：原创解谜 · 三类温和谜题 · 没有失败
- 角标：左上青底白字胶囊「PICO Space Program 参赛作品」；右下圆形 `store/icon-1024.jpg` 黄团图标。
- A/B 建议：首发用 A 测点击；亲子向分发用 B 或「带娃修名画」。

### 5.2 小红书笔记封面（3:4，1080×1440）

- 底图方案：`store/square-poster-1024.jpg`（1:1）上下补暖白 `#F6F1E7` 边到 3:4；或用 `store/poster-2560x1440.jpg` 重构左文右图。
- 封面主标题候选（≤14 字）：
  1. **一只黄团，涂了六幅名画**
  2. **没有失败的名画修复游戏**
  3. **亲子艺术启蒙：边玩边记名画**
  4. **下班 3 分钟，修好一幅名画**
- 排版：主标题用衬线（Noto Serif SC / 宋体气质，呼应证书卡）深暖灰；「黄团」「修复」用黄/青色块；底部一行小字 `Meme Museum: Blob Restorer · 中英双语 · 全程离线`。
- 合规：封面只出现原创黄团与公有领域画作，不出现任何第三方 IP 形象或梗图。

### 5.3 B 站视频封面与视频标题（16:9，1920×1080 / 2560×1440）

- 现成方案：`store/poster-2560x1440.jpg` 已是双语标题 + 特性 chips + 真实找黄团帧的宽海报，可直接作封面；视频专属封面在其基础上加一行大字钩子（≤16 字）：
  - 「我把六幅世界名画修好了」
  - 「黄团大闹美术馆，三种谜题修复名画」
  - 「独立开发：一款没有失败的名画解谜」
- 排版注意：主标题放左侧约 60% 区域，避开右下角时长/播放角标；主字 ≥90px（1080p）。
- 视频标题备选（长度以 B 站当期上限为准，待核）：
  1. 【独立游戏】一只原创黄团涂了六幅名画，我用三种谜题把它们修好
  2. 蒙娜丽莎身后藏了 5 只黄团？这款温柔的名画解谜游戏太适合放松了
  3. 我做了一款「修复名画」的 PICO 空间解谜游戏｜开发与玩法实录

### 5.4 X / 海外封面（16:9）

- 直接用 `store/poster-2560x1440.jpg`（已含英文标题）；视频帖用分镜镜 1 首帧。
- 图上英文短文案候选（≤6 词）：
  - "Six masterpieces. One mischievous blob."
  - "Restore the art. No fail state."
  - "Find the blob. Fix the painting."

**封面事实依据：** 色板与字体规范 [GDD] §8.3、§9.3、§9.6；现成封面/海报物料规格 [STORE] 内容表；标题中的玩法数字 [GDD] §4.7；赛事口径 [YAML] 与 [BOARD.md] 第 118 行。

---

## 6. 发布节奏与发布前检查

### 6.1 建议排期（围绕 2026-12-19 09:00 赛事截止；日期为运营建议，非产品事实）

| 建议时间 | 动作 | 使用本包内容 |
| --- | --- | --- |
| 12-05（周六） | 首发：B 站动态 1.1（9 图）+ 小红书笔记 A（亲子）+ X Post 1；各平台发完立即发置顶评论 | §1.1、§2.1、§3.1 |
| 12-06（周日） | 发布 30 秒竖版视频（抖音/小红书/视频号/Shorts）与 B 站 16:9 横版；B 站动态 1.2 配视频 | §4、§1.2、§5.1/5.3 |
| 12-09（周三） | 小红书笔记 B（治愈向）+ X Post 2 与跟帖串（3.4） | §2.2、§3.2/3.4 |
| 12-12（周六） | B 站动态 1.3 开发幕后/合规 + X Post 3；若真机验收完成，补发头显实拍片段动态 | §1.3、§3.3 |
| 12-15 至 12-18 | 评论区维护、收集「最想先修哪幅画」反馈；如预约到北京/上海/广州线下真机调试，补拍素材 | §0-14（赛事窗口） |
| 12-19 截止前 | 提交实际完成后再发「已提交 PICO Space Program」动态；未提交前不提前宣称 | 本文件全部 CTA 口径 |

- 排期依据：赛事截止与线下调试窗口来自 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/BOARD.md` 第 118 行（看板记载主线程已核对官网与规则 PDF）；各平台具体流量高峰时段本机无可靠数据，不编造，由运营按账号后台数据决定。

### 6.2 发布前检查清单

- [ ] 替换占位符：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`（商店表单）、`{{PICO 商店链接}}`；社媒中的 GitHub 链接发布当日再确认可访问（2026-12-04 已核验 PUBLIC）。
- [ ] 状态口径：商店未上架前不写「已上线 / 可下载 / 价格 / 评分 / 销量」；「已提交参赛」只能在提交动作实际完成后发布。
- [ ] 素材口径：视频与配图均为 2D Web 核心真实捕获与官方物料，不冒充头显真机实拍；真机验收后补拍替换。
- [ ] 合规扫描：全文与图中无第三方梗图/游戏/影视/卡通 IP 名称、角色、美术；无个人信息（发布截图前裁切本地用户名路径、邮箱等）；《呐喊》扫描件 PD 标签按发行地区完成法务复核。
- [ ] 平台规格：各平台字数、图片比例、视频码率/时长、标签数量、外链规则以发布当日后台为准（待核）；X 三条主帖粘贴前用平台计数器复核 ≤280。
- [ ] 版权台账：BGM、音效、字体许可与 `web/art/CREDITS.json` / `ASSET_CREDITS.md` 一致；不使用未授权流行音乐。
- [ ] 互动口径：置顶评论与常见问题（如何运行、设备要求、离线隐私、双语切换）答复与 §0 事实卡一致；不承诺未实现的沉浸式 XR / 手势 / 眼动能力。

---

## 7. 来源与待核

### 7.1 事实来源（本机文件 + 2026-12-04 公开核验）

1. `/Users/ln/Developer/Personal/meme-museum-xr/README.md` — 项目定位、三类谜题与操作、六画目录、双语与测试数量、Android 宿主与安全桥、隐私离线、素材许可、路线图与真机验收缺口。
2. `/Users/ln/Developer/Personal/meme-museum-xr/docs/GDD.md` — 设计支柱（§1）、目标玩家与会话时长（§2）、首 60 秒脚本（§3.2）、六画详设与总览表（§4）、谜题参数（§5）、提示与星级（§6-7）、黄团设计与色板（§8）、美术方向（§9）、无障碍（§15）、法律合规（§19）。
3. `/Users/ln/Developer/Personal/meme-museum-xr/store/README.md` — 物料清单与规格、detail-1..7 叙事顺序、2560×1440 捕获管线、海报 contain 裁切修复、Noto Sans SC 字体许可、提交前校验命令。
4. `/Users/ln/Developer/Personal/meme-museum-xr/vibelab.yaml` — 应用名/口号/描述/标签、version 0.1.0、`app.id: null`、`features: [controller_support]`、`videos` 规格注释、repo_url。
5. `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/store-kit/listing/meme-museum-xr.md` — 同项目中英商店文案包，用于口径交叉核对。
6. `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/BOARD.md` 第 118 行 — PICO Space Program 赛道、2026-12-19 09:00 截止、12-04 至 12-18 线下真机调试窗口。
7. 公开核验（2026-12-04，本机 `gh` CLI，账号 Boulea7）：`https://github.com/Boulea7/meme-museum-xr` visibility=PUBLIC、默认分支 main、最新提交 `37cbcabb4f8d`（2026-12-04）；`gh release list` 与 tags 为空；raw README 关键事实（109 Web 测试、24 Kotlin 测试、英文名）与本地一致。
8. 平台环境参考：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/cn-social.md`（中文社媒平台生态与营销信任风险调研，2026-12-04）。

### 7.2 待核 / 需创作者补充

- `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`、`{{PICO 商店链接}}` 必须在对应发布/表单场景替换；本机仓库按设计不记录真实邮箱与主体。
- PICO 商店 / Vibe Lab 当期页面与表单状态：清单 `app.id` 仍为 null、公开仓库无 Release；上架时间、价格、年龄分级结论以平台后台与审核为准。
- 赛事规则当期措辞、「参赛作品」前缀要求与 12-19 09:00 截止时间，以官网规则 PDF（链接记录于 `docs/research/claude-sweep/quest-homebrew.md` 第 27 行：`https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf`）为准；本任务未联网打开该 PDF。
- B 站 / 小红书 / X / 抖音等平台当期字数、图片比例、视频规格、标签与外链规则；X 字符以发布时计数器为准。
- 《呐喊》具体扫描件的公有领域许可标签需按发行地区完成法务复核（[GDD] §4.3、§19）。
- 真实 PICO 头显安装运行与手柄马达震动验收尚未执行（源文件明确记载未运行 adb）；本包所有视频/配图为 2D Web 核心真实捕获与商店物料，非头显实拍。
- 测试数量（Web 109 / Kotlin 24 / Python 66 / i18n 每语言 233 键）与检查器 v1.2.0 均引自源仓库 2026-12-04 文档；若代码变更，以重新运行的测试输出为准。

### 7.3 使用边界

- 本文件是社媒与短视频文案底稿，不代表任何内容已发布；本任务只新建本文件，未运行 adb、未推送、未修改源仓库或看板仓库的其他文件。
- 各成稿后的「事实依据」行与本章供撰稿与审核追溯，正式粘贴发布时可删除；引用块与代码块内为可直接复制的文本。
