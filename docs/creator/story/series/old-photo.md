# 《老照片走进来》PICO Story 系列制作手册

> 系列形态：PICO Story（头显 App `com.ss.android.dreams`）/ Story Studio（<https://story.picoxr.com/>）180° 双目沉浸视频系列，底层为 Seedance Space（Seedance 2.5 沉浸模型，180° 画幅、双目独立成像、FW-EAC 投影）。
> 文档核查日期：2026-12-04。平台档位、创作点价目、活动规则与协议条款可能更新，发布前以 PICO Story App / Story Studio 页面与官方协议当期文本为准。
> 本手册只含公开创作方法与合规清单，不含任何个人信息。所有登录、授权、生成付费、发布与模板发布动作均由本人操作。

---

## 1. 系列定位与目标观众

### 1.1 一句话定位

**上传一张老照片（或本人拍摄的同机位街景空镜），AI 把照片里的年代城市变成可以戴上 PICO 环顾、走进去的 180° 双目世界。**

本系列不是「2D 老照片动起来」的修复视频，而是用 180° 双目沉浸形态复刻照片的透视与年代空间：观众站在照片的机位上，看晨雾、自行车、夜市灯光在左右眼之间产生真实视差。

### 1.2 三期示范的取材边界（合规设计）

首批三期示范**不使用任何私人家庭照片作为公开发布样片**，全部采用两类低风险素材：

1. **公版历史影像**：明确标注 Public Domain / CC0 或「无已知版权限制」的年代城市街景照片（如 Wikimedia Commons、美国国会图书馆数字馆藏等公开来源），且优先选择人物为小比例远景、背影或不可辨认的版本；
2. **本人自拍街景空镜**：创作者本人拍摄的当下城市老街/夜市街口，作为透视与光线结构参考，画面不含可识别路人正脸、车牌或未授权真实商号。

系列面向观众开放「上传自家老照片做同款」时，再由上传者本人承担照片权属与肖像授权责任（见第 5 节）。示范片先把管线、提示词、镜头表和模板跑通，避免在公开样片里暴露私人影像。

### 1.3 目标观众

| 观众层 | 他们要什么 | 本系列的对应设计 |
| --- | --- | --- |
| 25–45 岁怀旧内容受众（抖音/小红书/B 站） | 老照片活化、亲情与年代情绪、可转发给家人 | 强情绪钩子 + 固定片尾「评论区发你最想走进的照片」点单 |
| 35–60 岁年代记忆人群 | 1980s/1990s 街景、供销社、自行车、夜市的集体记忆 | 三期分别覆盖 1930s 水乡码头、1986 小城巷口、1995 霓虹夜市 |
| 亲子/家庭用户 | 带孩子看「爸妈小时候的街道」 | 街景无惊悚元素、无台词门槛；涉及儿童肖像必须监护人授权 |
| AI 创作 / VR180 爱好者 | 可复用的提示词、镜头表与模板 | 每期公开中英提示词、负面块与参数流程，模板开放做同款 |

老照片活化是被反复验证的高情绪、高收藏品类（B 站「AI 复活老照片」教程类视频单条播放可达数十万；PICO Story 官方发布会也演示过「回到那一刻」老照片/旧照生成场景）。180°「走进去」是 2D 平台无法复制的独占形态，早期站内同类供给极少，容易进入 feed 与 PICO TV 推荐池。

### 1.4 互动与更新设计

- **固定片尾钩子**：成片最后 2–3 秒用剪辑软件后期加文字卡「评论区发你最想走进的照片」（文字后期加，不交给模型生成）；发布简介重复同一 CTA，把评论区变成选题池。
- **系列化追更**：作品标题统一 `老照片走进来 NN｜输入物 → 年代结果 180°` 公式；在 Story 内建专辑/分集收纳；固定每周更新 1 期（建议周六 10:00–12:00 或工作日 19:00–23:00 发布）。
- **模板裂变**：每期对应一个「做同款」模板，观众用自己的照片/街景照复刻；模板使用量与拍同款数是站内内容池权重与涨粉指标。站内无分成，收益走外站平台与 PICO 社区月度激励、PICO 视频创作者计划等通道。
- **三期排期建议**：第 1 周 EP01（公版照路线，先跑通「选图→草稿→高规格→发布→模板」全链路）；第 2 周 EP02（自拍白天街景路线）；第 3 周 EP03（夜景高难度，草稿轮次加倍）。三期稳定后按评论点单做城市/年代主题。

---

## 2. 视觉一致性锁定（三期共用）

三期必须像同一个「老照片宇宙」：观众不看标题也能认出是本系列。以下锁定项每期、每镜都要在提示词中重复锚点。

### 2.1 色板：统一胶片暖调基底 + 每期年代色偏移

**全局基底（三期不变）**：低饱和复古胶片色、轻微褪色、35mm 颗粒、柔和高光、轻微暗角；阴影偏暖褐而非纯黑；禁止现代数码锐化、HDR 过饱和与塑料感。

| 色角色 | 参考 HEX | 用途 |
| --- | --- | --- |
| 老纸米黄 | `#E9E0CC` | 高光、白墙、老照片边框感 |
| 暖纸棕 | `#D8C3A0` | 中间调、皮肤与木质反光 |
| 暖褐阴影 | `#6E5638` | 阴影、瓦影、胶片暗部 |
| 颗粒暗角 | `#2B2118` | 暗角与最暗部（保留细节，不死黑） |

**EP01 · 1930s 江南水乡（青灰 + 暖金晨雾）**：青灰瓦 `#5C6660`、河水墨绿 `#2F4A44`、白墙 `#E4E0D2`、晨光暖金 `#E8B96A`、灯笼/点缀朱红 `#A8442C`。整体偏青褐的 sepia，雾让对比降低。

**EP02 · 1986 小城盛夏（梧桐绿 + 搪瓷红 + 柯达金暖黄）**：梧桐荫绿 `#7A8B5C`、白灰墙 `#EDE6D6`、搪瓷/标语红 `#C8442C`、夏日天蓝 `#6E93B8`、阳光暖黄 `#F2D488`。比 EP01 略亮、略饱和，像 1980s 彩色胶片。

**EP03 · 1995 霓虹夜市（夜蓝 + 霓虹粉青 + 钨丝橙）**：夜空蓝黑 `#101826`、霓虹粉 `#FF5D8F`、霓虹青 `#37E0D6`、摊灯钨丝橙 `#FFB347`、湿地反光 `#8A6A4F`。高对比但暗部保留胶片颗粒细节；霓虹光源必须稳定不闪烁。

### 2.2 光线锁定

- 每期在参考图阶段就记录主光方向与色温，提示词里写死同一方向，跨镜不跳光。
- 优先自然光：清晨薄雾/黄金时刻斜射光、阴天散射光、蓝调时刻 + 有出处的人工光（灯笼、摊灯、手写霓虹、灯泡串）。
- 禁止：现代冷白 LED 大面积照明、无来源的轮廓光、强逆光死黑、频繁明暗变化、闪烁霓虹（闪烁既是瑕疵也是晕动诱因）。
- 夜景尤其要约束「左右眼光影一致、亮度一致」，这是双目立体不一致的高发区。

### 2.3 镜头高度、机位与运动

- **机位高度**：成年人眼高约 1.55–1.65 m（提示词统一写 eye-level camera at about 1.6 m）；相机绝对水平，地平线平稳，禁止俯仰倾斜（双眼垂直错位会立即致晕）。
- **构图分区**：关键动作与主体放在前方中央安全区（头显单眼 FoV 约 90–110°，观众先看正中）；重要信息避开 180° 左右边缘接缝带（边缘约 15–20° 内不放关键主体/文字）。主内容安排在地平线以下 0–35° 的休息视线区。
- **运动语法**：以固定机位（locked-off）为主；允许极缓、匀速、单向的向前推进，全套件统一微位移口径：单镜位移 ≤0.3–0.4 m、8 秒内推进感不超过小半步（等效约 0.04–0.06 m/s，慢到几乎不可察）。**禁止摇镜、旋转、横移机位、变焦、加速、手持晃动**；主体可以在中景慢速横向移动，但不得直冲镜头或沿深度来回移动。
- **节奏**：单镜 8 秒左右（AI 单段 5–10 秒最稳，8 秒足够完成一个动作闭环）；成片 4 镜约 32–40 秒；镜间默认硬切，最多一处 0.5 秒叠化；不使用花哨转场。
- **帧率**：生成参数选最高可用帧率（目标 ≥60 fps）；平台高规格母版按其档位输出。

### 2.4 主体距离与景深

- 主主体（关键人物/招牌/动作）距镜头 **1–2 m 为优选区间**；0.5 m 是硬底线，40 cm 以内禁止出现兴趣物体；微软舒适度指南建议沉浸焦平面 1.25–2.5 m、兴趣内容不小于 1 m。
- 用前-中-后三层景深组织画面：前景可放门框、树叶、糖葫芦草靶、灯泡串（0.6–1.2 m，小比例、不贴脸）；中景放主动作（1–2 m）；背景放街道纵深与人群（3–7 m）。
- 全程深焦（deep focus），少换焦点、不做焦点跳变。

### 2.5 风格前缀（每期每镜置于主提示词最前面，中英两版）

**中文全局前缀（直接粘贴）：**

```text
【《老照片走进来》系列风格锁】180° VR180 双目立体沉浸视频，成人眼高机位约1.6米，相机绝对水平、地平线平稳；统一复古胶片质感：低饱和暖调、轻微褪色、35mm胶片颗粒、柔和高光、轻微暗角；主主体位于前方中央安全区、距镜头1–2米；深焦，前中后三层景深；固定机位或极缓匀速向前推进，无摇镜、无旋转、无机位横移、无变焦、无晃动；单一连续无缝180°场景，边缘无接缝、无重复纹理、无畸变；左右眼画面完全一致，仅保留自然双目视差，无单眼差异、无物体缺失、无光影材质不对称、无闪烁、无逐帧变形；人物以中远景、背影、侧影或光影剪影呈现，不出现可辨认正脸特写，肢体解剖正常、比例自然；画面无字幕、无水印、无logo，招牌文字为模糊年代字样或最多1–3个逐字给出的清晰大字；无现代物品穿帮。
```

**English global prefix (paste first):**

```text
[Old Photos Walk In — series style lock] 180-degree VR180 stereoscopic immersive video, eye-level camera at about 1.6 m, perfectly level horizon; consistent vintage film look: desaturated warm tones, gentle fading, 35mm film grain, soft highlights, subtle vignette; main subject in the central front safe zone at 1–2 m distance; deep focus with foreground/midground/background layers; locked-off camera or extremely slow steady forward dolly only — no pan, no roll, no lateral camera move, no zoom, no shake; one continuous seamless 180-degree scene with no edge seam, no repeated texture, no distortion; perfectly consistent left and right eye views with natural binocular disparity only — no inter-eye mismatch, no missing objects, no lighting or material asymmetry, no flicker, no frame-to-frame morphing; people shown in medium-long shots, backs, side profiles or light-and-shadow silhouettes, no identifiable close-up faces, stable anatomy and natural proportions; no subtitles, no watermark, no logo; shop signs use blurred period lettering or at most 1–3 legible characters given verbatim; no modern anachronisms.
```

**通用负面基底（每期负面描述都包含这一段，再追加本期对症词）：**

```text
左右眼不一致, 单眼物体缺失, 光影不对称, 闪烁, 跳帧, 变形, 融化, 接缝, 边缘重复纹理, 过度鱼眼畸变, 可辨认人脸特写, 多余手指, 畸形手脚, 多余肢体, 融合手指, 重复人物分身, 字幕, 水印, logo, 乱码文字, 快速摇镜, 旋转, 镜头晃动, 快速运动, 过饱和, HDR塑料感, 现代物品穿帮
```

> 抽卡纪律：负面词不是越多越好。每轮迭代只在通用基底上追加 3–5 个当前最突出的对症词，单变量迭代（先保场景结构与双目一致，再保动作，最后调光线质感）。

---

## 3. 三期示范分镜与提示词

> 使用方法：每个镜头生成时，先粘贴第 2.5 节对应语言的全局前缀，再接本集「主提示词」中的素材绑定与时间轴（按镜头表截取对应段落，其余锚点句保留）。参考图按上传顺序编号，并在提示词首句文本绑定「图1=……」。
>
> **时间轴时钟口径（拆段重置，重要）**：三期主提示词里的「连续时间轴（约 12/12/14 秒）」是整片世界设定源与节拍顺序，**不是一条「单段生成」任务**。逐镜生产一律以各期镜头表每行为准：把对应时间块改写为该镜自己的 0–N 秒时间轴，累计时钟（如 8–12 秒、9–14 秒）必须重置为从 0 开始；单段时长遵守 §2.3（AI 单段 5–10 秒最稳、单镜不超过 10 秒，动作最密的长镜必须拆成两条 ≤7 秒段硬切）。

### 第 01 期：1930 年代江南码头（公版老照片路线）

**标题（Story 作品标题 / 专辑分集名）**：`老照片走进来 01｜一张1930年代江南码头公版照 → 可走入的清晨水乡 180°`

**30 字简介**：一张公版码头老照片，变成可走入的 1930 江南：晨雾、乌篷船、挑担人。

**参考图准备清单（选图 + 补拍）**

| 编号 | 素材 | 拍什么 / 选什么 | 角度 | 光线 |
| --- | --- | --- | --- | --- |
| 图1（主基底，必需） | 1920s–1940s 江南水乡码头/河街公版老照片 1 张 | 从 Wikimedia Commons（Public Domain/CC0 分类）、美国国会图书馆 Prints & Photographs（No known restrictions）等公开来源选；要求有石阶河埠头、乌篷船、临河屋檐等明确透视引导；人物为小比例远景/背影、无可辨人脸、无现代水印；长边 ≥2000 px；保存来源页与许可声明截图备查 | 相机视角接近人眼高度（约 1.5 m）、横向构图、顺河道/石阶方向有消失点 | 优先清晨薄雾或阴天散射光；避开正午硬阴影与褪色到结构模糊的照片 |
| 图2（空间补拍，推荐） | 本人在今天的江南水乡或本地河埠头/石阶公园自拍的空景 1 张 | 只拍石阶、河道、对岸建筑的纵深结构；等人流间隙或只取空景，避开游客正脸 | 站立眼高、手机网格线对齐水平、镜头沿河道方向、绝对水平 | 清晨或阴天柔光，与图1氛围一致 |
| 图3–图4（细节参考，可选） | 乌篷船、竹篙、木格窗、青瓦、蓝印花布等年代细节各 1 张 | 每张一个主体、清晰、光线稳定；多视角拆成多张分别上传，不要拼宫格 | 平视或 45° 中景 | 自然光 |

授权核对：确认来源许可为 Public Domain/CC0 或明确无版权限制，并记录来源 URL 与许可；优先选人物不可辨认的版本；公版照片的扫描件若来源站点另有使用条款，按其条款执行；不使用任何仍在版权保护期内的知名摄影作品或电影截图。

**主提示词（中文，与中文全局前缀一起提交）**

```text
素材绑定：图1是一张1930年代江南水乡码头的公版老照片，作为场景布局、建筑位置、河道走向与年代质感的唯一基底，严格沿用图1的透视关系、消失点与主要物体位置；图2是我在同类河埠头自拍的眼高平视照片，只用于补充石阶与河道的立体纵深，不继承其中任何现代物体、服装与色彩；图3、图4是乌篷船、木格窗与青瓦的年代细节参考，只参考材质与形制。

一句话概述：清晨薄雾中的1930年代江南码头，观众站在河埠头石阶上，看一艘乌篷船缓缓靠岸，一名挑担人沿石板路走到中央停步，晨雾在水面缓慢流动。

全局设定：1930年代中国江南水乡；青灰瓦顶、白墙斑驳、木质排门、湿滑石阶、乌篷船、竹篙、木桶、扁担、蓝印花布；褪色暖棕与青灰色调；晨光从左前方斜照，暖金色勾边，雾中柔光；35mm胶片颗粒；环境音为水声、橹声、远处叫卖与鸟鸣。

连续时间轴（主时钟约12秒，仅作世界设定与节拍源；实际按下方镜头表 S1–S4 分 4 段生成，每段时间戳从 0 重置为该镜时长）：
0–3秒：老照片的静态质感轻微活化，胶片颗粒保留，晨雾开始沿水面流动，远处乌篷船从雾中浮现；机位静止。
3–8秒：乌篷船以极慢匀速向码头靠近（只有物体运动，机位不动），船工背影戴斗笠持竹篙轻点水面，涟漪扩散；右侧石阶上一名挑担人（中远景、背影）缓步下行。
8–12秒：船身轻靠石阶，挑担人在中央安全区停步、微微侧身，只见侧影与斗笠；一缕晨光穿过雾照在石阶水痕上；画面安静定格，留出环顾时间。

贯穿约束：严格保持图1的场景结构与年代感；所有人物为小比例、背影或侧影，不出现可辨认正脸；同画面不超过4人且无重复分身；动作低缓连续，每个时间块只有一个主动作；无塑料、空调、电线、汽车、现代招牌等现代物品；无字幕文字；左右眼完全一致；结尾不黑场、不转场。
```

**English prompt (submit together with the English global prefix)**

```text
Material binding: Image 1 is a public-domain photograph of a Jiangnan water-town wharf in the 1930s; it is the sole anchor for layout, building placement, river course and period texture — strictly preserve its perspective, vanishing point and object positions. Image 2 is a self-shot eye-level photo of a similar stone river landing today; use it only for stone-step and river depth, never inherit modern objects, clothing or colors. Images 3 and 4 are period detail references (black-awning boats, lattice windows, grey tiles); reference only materials and forms.

One-line overview: A misty early morning at a 1930s Jiangnan wharf. The viewer stands on the stone steps of the river landing as a black-awning boat drifts slowly to the dock and a shoulder-pole carrier walks down the stone path and stops at center; mist flows over the water.

Global setting: Jiangnan water town, 1930s China; grey tiled roofs, weathered white walls, wooden plank shopfronts, wet stone steps, black-awning boats, bamboo poles, wooden buckets, shoulder poles, blue-print cloth; faded warm sepia with blue-grey tones; early sunlight rakes from front-left with warm-gold rim light through soft fog; 35mm film grain; ambient sound of water, oar creaks, distant vendor calls and birds.

Continuous master timeline (about 12s, world/beat reference only; generate S1–S4 as four separate segments per the shot table, resetting each segment's timestamps to start at 0):
0-3s: The static old-photo texture gently comes alive while film grain remains; morning mist begins to drift over the river and a black-awning boat emerges from the fog; camera locked.
3-8s: The boat approaches the dock at an extremely slow constant speed (objects move only, camera fixed); the boatman's back in a bamboo hat dips a pole into the water and ripples spread; on the right steps a shoulder-pole carrier in medium-long back view descends slowly.
8-12s: The boat lightly touches the steps; the carrier stops in the central safe zone and turns slightly, showing only a side profile and bamboo hat; a beam of morning light crosses the mist onto wet stone reflections; the scene settles into a quiet hold for looking around.

Persistent constraints: keep Image 1's structure and period feel; all people are small-scale back/side views or silhouettes with no identifiable faces; at most four people per frame and no duplicate clones; slow continuous motion with one main action per time block; no plastic, air conditioners, power lines, cars or modern signs; no on-screen text; perfectly consistent left/right eye views; no fade to black or transition at the end.
```

**负面描述（完整推荐串；每轮抽卡只追加其中 3–5 个对症词）**

```text
[通用负面基底] + 现代塑料物品, 空调外机, 架空电线杂乱, 汽车, 霓虹灯, 现代服装, 清晰可辨的历史人物面容, 人物正脸特写, 乌篷船形制错误, 石阶透视扭曲, 雾浓度过高遮挡主体, 水面反射与双眼不一致
```

**镜头表（成片 4 镜，约 34 秒，硬切）**

| 镜号 | 时长 | 画面与动作 | 机位与运动 | 主体距离 | 视线引导 |
| --- | --- | --- | --- | --- | --- |
| S1 | 8 s | 老照片活化：晨雾码头全景，乌篷船从雾中浮现 | 固定机位，眼高 1.6 m，水平 | 码头建筑 3–6 m；船 4–5 m | 石阶—河道的中央透视线把视线引向画面中心的船 |
| S2 | 8 s | 乌篷船靠岸，船工背影撑篙，涟漪扩散 | 固定（或 8 s 内极缓推进半步） | 船与船工 1.5–2 m | 竹篙入水点位于中央偏左，涟漪向外引导 |
| S3 | 8 s | 挑担人沿右侧石阶下行至中央停步，斗笠侧影 | 固定 | 人物 1.2–1.8 m | 石阶引导线与扁担轮廓汇聚到中央人物 |
| S4 | 10 s | 晨光穿雾照亮石阶水痕，船与人静场，留环顾时间 | 固定或极缓推近 | 前景水痕 0.8–1 m（小比例）；中景人物约 2 m | 左前方暖光光斑与水面反光形成视觉落点 |

**生成参数建议**

- 模式：参考生视频，图1 为主参考（若 Story 入口支持首尾帧，可把图1 作为首帧锁定基底透视；以 App 实际入口为准）；画幅选 180° 沉浸/VR180 档位；时长按镜 8 s；帧率选最高可用档（≥60 fps）。
- 草稿迭代：先用最低分辨率/草稿类档位（若版本提供 Draft 样片模式则用 Draft：480p 选镜头、凭 Draft ID 原生重渲染高规格，而非放大），每镜抽 3–5 条 5–8 s 草稿；逐条检查四边与 180° 接缝、左右眼对比（导出左右眼帧或头显内看）、年代穿帮、人物是否出现可辨脸。
- 高规格：每镜只选定 1 条草稿方向，出 1–2 条高规格母版（最高分辨率档）；社区实测高规格 8K 级单条可达 5000+ 创作点，**开工前由本人在生成页查看「预计消耗 N 创作点」与账号余额/价目**（失败任务自动返还），预算按 4 镜 × 1–2 条母版计。
- 后期：4 镜硬切拼接；仅在 S3→S4 可加 0.5 s 叠化；如使用「续写承接」拼接，按前段删 6 帧、后段删 1 帧处理；字幕与片尾文字卡一律剪辑期添加；超分工具只对选定母版使用，避免二次接缝伪影。
- 验收：本人戴 PICO 头显完整看一遍，确认水平、接缝、双目一致与无晕动后再发布。

**封面构图**

16:9、2560×1440、sRGB JPG、去 EXIF、≤5 MB。采用「原图 + 活化」对比构图：左上安全区放图1 公版老照片小窗（带做旧白边与细框，约占画面 22%），其余铺满 S2/S3 名场面帧（乌篷船 + 挑担人背影 + 晨雾暖光）；中间用一道柔和光缝分隔。封面大字后期叠加 `走进1930`（6 字，字号 ≥ 画面高度 6%，暖白加细暗描边），右下角预留平台 UI 安全区。同时备一版纯名场面封面做 A/B。

**发布文案**

- Story 作品标题：用上方「标题」全名；封面用上述对比图。
- 发布短标题（≤20 字，用于外站/封面文案）：`我走进了1930年的江南码头`（14 字）
- 简介：`用一张公版老照片做参考，AI 把1930年代江南码头变成可以环顾的180°双目世界：晨雾、乌篷船、挑担人。你最想走进哪张老照片？评论区告诉我。本作品为 AI 生成。`
- 话题标签（5 个）：`#PICOStory` `#老照片走进来` `#180度沉浸` `#江南水乡` `#老照片活化`
  （发布时在 App 内核对当期官方话题，可将 `#PICOStory` 替换/追加为当期活动话题如 `#PICOSpacePro`。）

**做同款模板**

- 模板名：`老照片走进来·公版街景活化`
- 模板说明（填入模板介绍）：`上传1张年代街景老照片作为图1（需为公有领域/CC0或本人有权使用），可选2–4张年代细节参考图；模板已预填《老照片走进来》系列180°风格前缀、四镜镜头表与对症负面块；建议先480p草稿每镜抽3–5条，检查接缝与左右眼一致后再出高规格。适合民国/1980s/1990s城市街景与家庭老照片活化。`
- 发布方式：由本人在 Story 内将该配置存为 AIGC 模板，或在 Story Studio 画布把「参考图绑定→风格前缀→四镜时间轴→参数」存为工作流模板并发布；发布模板即默认开放他人按「拍同款/参考图/AI 生成」使用与二次发布（协议明确的 remix 机制），发布前本人确认提示词与素材不含第三方权利内容。

**风险提示（本期）**

- IP/版权：只用 Public Domain/CC0/自有照片；保留来源与许可截图；不使用在版权保护期内的摄影作品、电影截图、博物馆声明权利的数字图像；不出现真实商号与品牌。
- 肖像：公版照片中若有可辨认的近代人物，优先换图或选不可辨版本；生成人物一律背影/侧影/剪影；不复刻真实历史名人面容；若观众上传自家含亲人的照片，权属与肖像授权由上传者负责。
- 晕动/舒适：严格固定机位与慢速运动；头显验收接缝与双眼一致性；观看中出现头晕立即停止。
- 审核：老照片题材不得做成恐怖、亡灵、惊悚方向（平台 6 类拒因含「令人不适」）；平台添加的 AI 标识不得遮挡、涂抹或删除。

---

### 第 02 期：1986 年小城巷口（自拍街景年代重建路线）

**标题**：`老照片走进来 02｜一张自拍老街巷口照 → 1986年小城夏天 180°`

**30 字简介**：自拍的今日巷口空镜，被 AI 变回 1986 夏天：自行车铃、搪瓷缸与梧桐荫。

**参考图拍摄清单**

| 编号 | 素材 | 拍什么 | 角度 | 光线 |
| --- | --- | --- | --- | --- |
| 图1（主基底，必需） | 本人拍摄的本地老城巷口/老街空镜 1 张 | 选两侧建筑形成引导线、巷口在画面中央、有可放置「副食店」招牌的墙面与窗台的巷子；等人流间隙拍摄，画面无清晰路人正脸、无车牌、无可识别真实商号招牌（或后期避开） | 站立眼高 1.55–1.65 m；开网格线，檐口/地平线与网格平行；顺巷子纵深拍摄，绝对水平；用手机主摄 1×，不用超广角强畸变 | 上午 9–11 点或下午 15–17 点斜射阳光（能在墙面/地面留下树叶光斑），或阴天柔光；记录影子方向 |
| 图2（道具参考，2–3 张） | 二八式黑色自行车、搪瓷缸/搪瓷盆、帆布包、旧门牌等 | 家中旧物或二手市场实拍，每张一个主体，自然光、背景干净；自行车只拍形制不拍品牌 logo | 平视或 45° 中景 | 与图1同时段自然光 |
| 图3（色调参考，可选） | 许可清晰的 1980s 中国街景公版/CC0 照片 1 张 | 只用于色调与年代元素密度参考 | — | 暖黄彩色胶片感 |
| 补拍 | 一面空白老墙/可挂招牌的位置 1 张 | 供模型放置虚构店名「副食店」 | 眼平平视 | 同图1 |

授权核对：照片著作权归拍摄者本人；发布前逐张检查是否含可识别人脸、车牌、真实店铺招牌与二维码；如有路人正脸须取得同意或重新拍摄/裁切；不拍摄他人住宅内部与隐私信息。

**主提示词（中文，与中文全局前缀一起提交）**

```text
素材绑定：图1是我本人拍摄的今天的老城巷口眼平照片，是空间透视的唯一基底：严格保留巷口宽度、两侧建筑位置、墙面与窗台位置、纵深消失点和光照方向，只把年代从2026年重建为1986年；图2是二八式黑色自行车与搪瓷缸的道具参考，只参考形制与材质，不出现任何品牌logo；图3只参考1980年代彩色胶片的暖黄色调与颗粒，不继承其构图和人物。

一句话概述：同一巷口回到1986年盛夏午后，梧桐树荫铺满石板路，一辆无品牌标识的黑色二八自行车被白衬衫背影推着缓慢经过，「副食店」木招牌下，店主把搪瓷缸放上窗台。

全局设定：1980年代中国小城；斑驳白灰墙、青灰瓦与红砖、木质窗框、梧桐、电线杆与广播喇叭（少量、形制朴素）、黑色二八自行车、搪瓷缸盆、帆布包、竹椅、冰棍箱；柯达金胶卷式暖黄与梧桐绿配色，阳光从右后方斜射，叶影在墙面与地面缓慢晃动；35mm胶片颗粒；环境音为蝉鸣、自行车铃、远处叫卖与收音机声（无具体歌曲）。

连续时间轴（主时钟约12秒，仅作世界设定与节拍源；实际按下方镜头表 S1–S4 分 4 段生成，每段时间戳从 0 重置为该镜时长）：
0–3秒：图1的现代巷口结构保持不变，表面「褪回」1986年：墙面变为斑驳白灰、现代招牌与空调外机消失、梧桐叶影开始晃动；光照方向与图1完全一致；机位静止。
3–8秒：一辆黑色二八自行车在中景2.5–3米处从画面右侧向左侧匀速缓慢推行，推车人只露白衬衫背影与短发，车把挂帆布包，车铃轻响一声；自行车不冲向镜头。
8–12秒：中央巷口的「副食店」木招牌（招牌上只有清晰三个大字「副食店」）下，一名店主（中远景、侧身）把一只白搪瓷缸放到窗台；阳光光斑移过招牌；画面安静停留。

贯穿约束：严格保持图1透视与光向；年代元素服务于同一空间，不堆砌；人物均为背影/侧影/中远景，无正脸特写，每画面不超过4人；一个时间块一个主动作；禁止现代汽车、电动车、空调外机、不锈钢卷帘门、LED屏、二维码、智能手机、塑料招牌与任何真实品牌标识；除「副食店」外无其他可读文字；左右眼一致、无闪烁。
```

**English prompt (submit together with the English global prefix)**

```text
Material binding: Image 1 is my own eye-level photo of an old-town alley today; it is the sole perspective anchor — strictly preserve the alley width, the positions of both side buildings, walls and windowsills, the depth vanishing point and the light direction, rebuilding only the era from 2026 to 1986. Image 2 is a prop reference for a black 1980s-style step-through bicycle and enamel mugs; reference only form and material, no brand logos. Image 3 references only the warm yellow color and grain of 1980s color film, not its composition or people.

One-line overview: The same alley returns to a summer afternoon in 1986; plane-tree shade covers the stone path, a black unbranded vintage bicycle is slowly pushed across by a white-shirted back view, and under a wooden "GROCERY" sign a shopkeeper sets an enamel mug on the windowsill.

Global setting: a small Chinese town in the 1980s; weathered white-grey walls, grey tiles and red brick, wooden window frames, plane trees, a few plain utility poles and loudspeakers, black step-through bicycles, enamel mugs and basins, canvas bags, bamboo chairs, an ice-lolly box; Kodak-Gold-like warm yellow with plane-tree green; sunlight rakes from back-right and leaf shadows drift slowly on walls and ground; 35mm grain; ambient sound of cicadas, a bicycle bell, distant vendor calls and a radio (no identifiable songs).

Continuous master timeline (about 12s, world/beat reference only; generate S1–S4 as four separate segments per the shot table, resetting each segment's timestamps to start at 0):
0-3s: Image 1's modern alley structure stays while its surfaces "fade back" to 1986: walls become mottled whitewash, modern signs and air-conditioners disappear, plane-leaf shadows begin to move; light direction identical to Image 1; camera locked.
3-8s: A black vintage bicycle is pushed slowly and evenly from right to left at mid-ground 2.5-3 m; the pusher shows only a white-shirted back and short hair; a canvas bag hangs on the handlebar and the bell rings once; the bicycle never rushes toward the camera.
8-12s: Under the central wooden shop sign carrying only three clear characters "副食店" (grocery), a shopkeeper in medium-long side view places a white enamel mug on the windowsill; a sun patch moves across the sign; quiet hold.

Persistent constraints: keep Image 1's perspective and light direction; period elements serve the same space without clutter; people are backs/side views/medium-long shots with no close-up faces and at most four per frame; one main action per block; no modern cars, e-bikes, AC units, stainless roller shutters, LED screens, QR codes, smartphones, plastic signs or real brand marks; no readable text except "副食店"; consistent left/right eyes, no flicker.
```

**负面描述**

```text
[通用负面基底] + 现代汽车, 电动自行车, 共享单车, 空调外机, 不锈钢卷帘门, LED显示屏, 塑料发光招牌, 二维码, 智能手机, 现代校服, 真实品牌logo, 凤凰/永久等真实自行车商标, 政治标语与领袖画像, 招牌文字乱码, 自行车轮变形, 推行人物手脚畸形, 叶影闪烁过快
```

**镜头表（成片 4 镜，约 34 秒，硬切）**

| 镜号 | 时长 | 画面与动作 | 机位与运动 | 主体距离 | 视线引导 |
| --- | --- | --- | --- | --- | --- |
| S1 | 8 s | 巷口空镜年代化：白墙、木窗、「副食店」招牌、梧桐叶影晃动 | 固定 | 两侧建筑立面 3–5 m；前景树叶 0.8–1.2 m（小比例） | 两侧檐口线汇聚到中央巷口消失点 |
| S2 | 8 s | 黑色二八自行车在中景横向缓慢推行经过，车铃一声 | 固定（机位不动，主体横向慢速） | 自行车与推车人 2.5–3 m | 车把金属高光与车铃位置形成移动锚点 |
| S3 | 8 s | 副食店门口，店主侧身把搪瓷缸放上窗台 | 固定 | 店主与窗台 1.5–2 m | 窗台暖光与三字招牌把视线引到中央 |
| S4 | 10 s | 巷深处一个海魂衫小孩背影沿巷子缓慢走远，光斑铺路 | 固定 | 小孩 2 m 起、单向走远至 4 m（不往返） | 巷子消失点与小孩背影构成纵深引导 |

**生成参数建议**

- 模式：参考生视频，图1 作为透视/首帧基底（支持首帧则用首帧锁定）；图2/图3 按编号绑定为道具与色调参考；180° 档位、8 s/镜、最高可用帧率。
- 草稿迭代：每镜 3–5 条 480p/草稿抽卡；本期重点查模型是否残留现代穿帮（空调、电线、招牌、车辆），发现残留就在下一轮把对应物品加入负面词并在正文强调「图1 中现代物体全部替换」；单变量迭代。
- 高规格：结构稳定后每镜出 1–2 条高规格母版；先本人查创作点价目与余额再提交高规格任务。
- 后期：硬切拼接；招牌若生成的三字仍乱码，改用剪辑期叠加虚构店名文字（字体选年代感宋体/手写体），并在发布文案说明「招牌为虚构」；片尾加文字卡 CTA。
- 验收：头显内重点看 S2 自行车横向运动是否舒适、S4 纵深走远是否引发视差不适；不合格的镜头用草稿方向重抽，不硬上母版。

**封面构图**

「同一机位前后对比」是本集主钩子：画面左右分屏（或上下分屏），左侧为图1 自拍现代巷口（角标小字「现在」），右侧为生成的 1986 同机位画面（角标「1986」），分割线做成胶片齿孔；右侧主画面中自行车与梧桐光斑为视觉焦点。封面大字后期叠加 `同一巷口 回到1986`（8 字，占画面高度约 7%，暖黄字 + 深褐描边）。2560×1440、≤5 MB、安全区同上。

**发布文案**

- Story 作品标题：用上方「标题」全名。
- 发布短标题（≤20 字）：`一张自拍巷口照，走回1986年夏天`（17 字）
- 简介：`同一条巷子、同一个机位，我用自拍空镜做参考，让 AI 重建了1986年的小城夏天：二八自行车、搪瓷缸、梧桐荫。你家楼下的老街是哪一年的样子？评论区发照片，下期走进你的回忆。AI 生成，画面人物均为虚构。`
- 话题标签（5 个）：`#PICOStory` `#老照片走进来` `#180度沉浸` `#80年代回忆` `#老街改造`

**做同款模板**

- 模板名：`老照片走进来·自拍巷口年代重建`
- 模板说明：`上传1张本人拍摄的水平眼高街景空镜（图1，透视基底，请勿包含未授权路人正脸），可选2–3张年代道具图与1张色调参考；模板预填“同机位年代化”提示词骨架、四镜镜头表、品牌/穿帮负面块与低清→高规格流程；把提示词中的年代替换为1970s/1980s/1990s/民国即可复用。`
- 发布方式：本人在 Story / Story Studio 内保存并发布模板；模板介绍中写明参考图类型、单镜时长与建议档位。

**风险提示（本期）**

- 肖像与隐私：自拍参考图中的路人、车牌、真实店铺必须规避或取得授权；若以家人为原型（如「我爸爸小时候」），需本人确认并取得当事人同意，未成年人需监护人同意。
- IP/商标：不出现凤凰、永久等真实自行车商标与真实老字号店名；不借用具体影视/歌曲名称做宣传（如不写「某电影同款」）；年代招牌一律虚构。
- 内容安全：不出现政治符号、领袖画像、敏感标语；年代生活元素保持中性；避免任何危险行为模仿（如小孩攀爬、马路追逐）。
- 晕动：横向运动的自行车保持中景慢速、不掠镜；S4 人物单向走远；头显验收通过再发布。

---

### 第 03 期：1995 年霓虹夜市（自拍蓝调街口 + 夜景路线）

**标题**：`老照片走进来 03｜一张蓝调夜市街口照 → 1995年霓虹夜市 180°`

**30 字简介**：蓝调时刻自拍的夜市街口，被 AI 点亮成 1995：蒸汽、糖葫芦、霓虹湿地。

**参考图拍摄清单**

| 编号 | 素材 | 拍什么 | 角度 | 光线 |
| --- | --- | --- | --- | --- |
| 图1（主基底，必需） | 本人在蓝调时刻（日落后约 20–30 分钟）拍的城市街口/夜市入口空镜 1 张 | 有路口纵深、两侧招牌位、路面反光（雨后或洒水更佳）；天空保留蓝调、人工灯已亮；选摊位刚出摊、人流少的时段，只取空摊位与街道，人群取远景背影 | 站立眼高、水平、1× 主摄避免鱼眼；网格对齐 | 蓝调天光 + 现场灯光混合；记录主光来源（左招牌/右摊灯）与色温 |
| 图2（道具参考，3 张） | 双卡录音机与磁带、糖葫芦草靶、搪瓷碗、塑料凳、灯泡串、手写价目牌 | 每张一个主体；价目牌留空白或写虚构字；糖葫芦拍红色高光质感 | 平视/45° 中景 | 用现场暖灯或自制暖光，避免冷白 |
| 图3（光影质感参考，可选） | 许可清晰的 1990s 夜景胶片/霓虹街景 CC0 或公版照片 1 张 | 只参考夜景胶片颗粒、霓虹在湿地反光与暗部层次 | — | 高对比混合光 |

授权核对：夜市人群密集，参考图中可识别面孔须避开或取得授权；不拍清他人摊位的独特招牌与经营信息；素材来源许可同上。

**主提示词（中文，与中文全局前缀一起提交）**

```text
素材绑定：图1是我本人在蓝调时刻拍摄的夜市街口照片，是透视与灯光结构的唯一基底：严格保留路口宽度、两侧建筑与招牌位置、路面反光结构、消失点和混合光方向；图2是双卡录音机、磁带、糖葫芦草靶与搪瓷碗的道具参考，只参考形制材质；图3只参考1990年代夜景胶片的颗粒与霓虹色调。

一句话概述：1995年初夏夜晚的小城夜市街口，蓝调天空下暖黄摊灯与粉青霓虹亮起，小吃摊蒸汽升腾，糖葫芦红得发亮，一个花衬衫年轻人的背影推着自行车慢慢穿过路口，灯光在微湿路面拉出反光。

全局设定：1990年代中国小城夜市；手写霓虹与灯泡串招牌（光源稳定不闪烁）、铁皮小吃摊、蒸笼与铁板、糖葫芦草靶、磁带摊与双卡录音机、塑料凳、搪瓷碗、二八自行车、花衬衫与白背心；夜空蓝黑，霓虹粉与青、摊灯钨丝橙，湿地反光；夜景胶片颗粒，暗部有细节；环境音为夜市人声、炒锅声、蒸笼汽声、自行车铃与远处模糊的磁带音乐（无具体歌曲旋律）。

连续时间轴（主时钟约14秒，仅作世界设定与节拍源；实际按下方镜头表 S1–S5 分 5 段生成，每段时间戳从 0 重置；其中 9–14 秒的自行车横穿拆为 S4 入画 7 秒 + S5 出画 6 秒两条硬切）：
0–4秒：图1的蓝调街口结构保持，现代灯光「年代化」：现代LED屏与灯箱变为手写霓虹、灯泡串与纸质招牌，路面反光变为暖橙与粉青；所有霓虹稳定常亮、无闪烁；机位静止。
4–9秒：中央偏右的小吃摊，摊主（中景1.5–2米、侧影背光）掀开蒸笼，白色蒸汽缓慢上升被摊灯照亮；前景左侧1米处糖葫芦草靶静立，红色果串是画面最饱和点。
9–14秒（对应镜头表 S4+S5，两条任务各自重置时钟）：中央路口，一个穿花衬衫的年轻人（背影）推着二八自行车从画面左侧向右侧在中景2.5–3米匀速缓慢走过，车把挂着磁带袋；S4 表现自行车自左侧入画、行至路口中央；S5 表现自行车继续向右出画、背影渐离；蒸汽持续缓升，远处人群以背影缓慢移动；湿地反光随画面安静停留。

贯穿约束：霓虹与灯光全程稳定无频闪、无明暗跳变；夜景暗部保留细节、不过曝不死黑；左右眼亮度与光影完全一致；人物均为背影/侧影/中远景，手部动作简单且在中景，不出现正脸特写；每画面不超过5人且无分身；禁止LED大屏、二维码、外卖箱、外卖电动车、共享单车、智能手机、现代汽车LED大灯、现代连锁招牌与真实烟酒品牌；招牌最多3个清晰大字（如「夜市」「磁带」），其余文字模糊；无字幕水印；无摇镜。
```

**English prompt (submit together with the English global prefix)**

```text
Material binding: Image 1 is my own blue-hour photo of a night-market intersection; it is the sole anchor for perspective and lighting structure — strictly preserve the intersection width, the positions of buildings and signboards on both sides, the wet-road reflection structure, the vanishing point and the mixed-light directions. Image 2 is a prop reference for a dual-cassette recorder, cassette tapes, a candied-hawthorn stand and enamel bowls; reference only form and material. Image 3 references only 1990s night-film grain and neon color.

One-line overview: A small-town night-market intersection on an early summer evening in 1995; under a blue dusk sky warm stall lamps and pink-cyan neon light up, steam rises from a food stall, candied hawthorns glow red, and a young man in a floral shirt pushes a bicycle slowly across the intersection in back view while lights reflect on the slightly wet road.

Global setting: a Chinese small-town night market in the 1990s; hand-written neon and string bulbs (stable, no flicker), tin food stalls, steamers and griddles, candied-hawthorn stands, a cassette stall with a dual-cassette recorder, plastic stools, enamel bowls, vintage bicycles, floral shirts and white undershirts; blue-black night sky, neon pink and cyan, tungsten-orange stall lamps, reflections on wet pavement; night-film grain with detailed shadows; ambient sound of market chatter, wok sizzle, steamer hiss, a bicycle bell and muffled cassette music in the distance (no identifiable melody).

Continuous master timeline (about 14s, world/beat reference only; generate S1–S5 as five separate segments per the shot table with timestamps reset to 0; the 9–14s bicycle crossing is split into S4 entering (7s) and S5 exiting (6s), hard cut):
0-4s: Image 1's blue-hour intersection structure stays while modern lights "age" into hand-written neon, bulb strings and paper signs; road reflections shift to warm orange and pink-cyan; all neon stays steady with no flicker; camera locked.
4-9s: At the center-right food stall, the vendor (mid-shot 1.5-2 m, back-lit side profile) lifts a steamer lid and white steam rises slowly, lit by the stall lamp; at front-left 1 m a candied-hawthorn stand stands still, its red skewers the most saturated point.
9-14s (maps to shot-table S4+S5, two tasks each with reset timestamps): At the central intersection a young man in a floral shirt (back view) pushes a vintage bicycle slowly and evenly left-to-right at mid-ground 2.5-3 m with a cassette bag on the handlebar; S4 covers the bicycle entering from the left and reaching the intersection center; S5 covers it continuing right and exiting as the back view recedes; steam keeps rising; distant crowds move slowly as backs; wet-road reflections hold in a quiet ending.

Persistent constraints: all neon and lamps stay steady with no strobe or brightness jumps; shadows retain detail, highlights do not clip; left/right eye brightness and lighting match exactly; people are backs/side views/medium-long shots with simple hand actions in mid-shot and no close-up faces; at most five people per frame and no clones; no LED screens, QR codes, delivery boxes, e-bikes, shared bikes, smartphones, modern car LED headlights, modern chain signs or real tobacco/alcohol brands; signs carry at most three clear characters (e.g. "夜市" / "磁带") with all other lettering blurred; no subtitles or watermark; no camera pan.
```

**负面描述**

```text
[通用负面基底] + 霓虹灯闪烁, 频闪, 灯光忽明忽暗, 高光过曝, 暗部死黑, 噪点过重, 左右眼亮度差, 左右眼光影不一致, 现代LED大屏, 二维码支付牌, 外卖电动车与外卖箱, 共享单车, 智能手机, 现代汽车大灯, 真实烟酒品牌, 招牌错字乱码, 密集人群人脸, 手部畸形, 蒸汽形态融化, 湿地反射与光源不对应
```

**镜头表（成片 5 镜，约 38 秒，硬切；原 13 s 的 S4 自行车横穿按「入画 / 出画」拆为 S4、S5 两条 ≤7 s 段，禁止单段长生成）**

| 镜号 | 时长 | 画面与动作 | 机位与运动 | 主体距离 | 视线引导 |
| --- | --- | --- | --- | --- | --- |
| S1 | 8 s | 蓝调街口全景，现代灯光年代化为稳定霓虹与摊灯 | 固定 | 街口建筑 4–7 m；前景灯泡串 0.8–1.2 m | 两侧光带与招牌线汇聚中央路口 |
| S2 | 9 s | 小吃摊摊主掀蒸笼，蒸汽被暖灯照亮升起 | 固定 | 摊主/蒸笼 1.5–2 m | 中央蒸汽亮柱是第一视觉锚点 |
| S3 | 8 s | 糖葫芦草靶与磁带摊中景静物，一只中景的手拿起一串糖葫芦（动作简单、手可部分出画） | 固定 | 静物与手 1–1.5 m | 红色糖葫芦高饱和点位于中央安全区 |
| S4 | 7 s | 花衬衫年轻人背影推二八自行车自左侧入画，匀速横向行至路口中央，车把挂磁带袋；蒸汽与远处人群在背景缓动 | 固定 | 人物/自行车 2.5–3 m | 地面反光带把视线引向横穿的人物 |
| S5 | 6 s | 自行车继续匀速向右出画，年轻人背影与车渐离路口；湿地反光、稳定霓虹与蒸汽安静收束 | 固定 | 人物/自行车 2.5–3 m 单向移出 | 右侧出画方向 → 湿地反光与霓虹 |

**生成参数建议**

- 模式：参考生视频，图1 锁定夜景透视与光结构；180° 档位；**S4/S5 分两条 6–7 s 任务生成（自行车入画、出画，硬切），不得把 13 s 横穿动作写成单段**；S1–S3 用 8–9 s；帧率最高可用档。
- 草稿迭代：夜景是三期里双目一致性与光影最易崩的题材，**草稿轮次加倍**：每镜 5–8 条 480p 草稿；重点查左右眼亮度/光影差、霓虹闪烁、暗部噪点、湿地反射是否与光源对应；先用草稿把「稳定光源 + 双眼一致」跑出来，再调色彩。
- 高规格：每镜选定 1 个方向后出 1–2 条高规格母版；夜景高规格点数消耗高，严格执行「草稿定方向、母版只出 1–2 条」；本人先查价目与预算。
- 音频：优先用 Story 内音频生成或 CC0/自制环境音（夜市人声、炒锅、蒸汽、车铃）；**不要上传或生成 1990s 流行歌曲/影视原声**（版权风险，且模型可能复刻旋律）；如用平台曲库，确认授权范围覆盖发布与同步 PICO TV。
- 后期：硬切；S2→S3 可硬切（蒸汽接糖葫芦的色彩转场）；S4→S5 为自行车入画 / 出画的硬切接点，切点选在自行车行至路口中央的动作静止帧；封面与片尾文字卡后期添加；可选 Story Studio 超分对选定母版做一次增强，若出现霓虹边缘伪影则放弃超分。
- 验收：头显内暗环境观看，确认无频闪不适、双眼无亮度差、蒸汽与反光无立体撕裂。

**封面构图**

名场面帧取 S2/S4 之间：中央偏右蒸汽小吃摊 + 粉青/暖橙霓虹在湿地的反光，糖葫芦红点作前景锚点；暗背景让霓虹在 feed 缩略图中高跳。封面大字后期叠加 `1995 夜市亮了`（7 字，亮粉或暖白 + 深色描边，字号 ≥ 画面高度 6%）。可做小窗对比版：左下角放图1 蓝调现代街口小窗 + 「现在」角标，主画面为 1995 霓虹。2560×1440、≤5 MB、右下角留 UI 安全区。

**发布文案**

- Story 作品标题：用上方「标题」全名。
- 发布短标题（≤20 字）：`把今晚的夜市街口，变回1995`（15 字）
- 简介：`蓝调时刻拍的普通街口，用 AI 重建1995年夜市：蒸笼蒸汽、糖葫芦、磁带摊和稳定的霓虹。180°双目里，湿地灯光反光是左右眼一起看到的。你记忆里的夜市是什么味道？评论区点单。AI 生成。`
- 话题标签（5 个）：`#PICOStory` `#老照片走进来` `#180度沉浸` `#90年代回忆` `#夜市烟火气`

**做同款模板**

- 模板名：`老照片走进来·夜色街景年代灯`
- 模板说明：`面向黄昏/夜景街景的年代化模板：锁定蓝调混合光源、稳定无闪烁霓虹、夜景胶片颗粒与暗部细节，预填夜景专用负面块（频闪、双眼亮度差、现代光源穿帮）与四镜表；上传蓝调时刻眼平空镜+年代道具参考即可，适用于夜市、火车站、老街夜景等题材。`
- 发布方式：本人在 Story / Story Studio 发布 AIGC 模板或工作流模板；模板同样默认开放 remix。

**风险提示（本期）**

- IP/音乐：不使用 1990s 流行歌、影视原声、真实品牌（烟酒、饮料、连锁招牌）；磁带摊只出现无标签磁带与虚构封面。
- 肖像/隐私：夜市人群密集，参考图与成片人物均以背影/侧影/远景处理；不做「复活逝者」式惊悚或过度刺激表达，情感克制，避免触碰「令人不适」拒因。
- 晕动与视觉舒适：霓虹严禁闪烁/频闪；避免快速灯光变化与高对比频闪；暗场观看建议中途休息；头显验收双眼亮度一致。
- 内容安全：不出现赌博、低俗、危险行为与烟酒品牌特写；夜市烟火气以食物与日常器物表达。

---

## 4. 发布、模板与同步：本人操作清单

以下每一步都需要账号本人操作；AI 协作方不代登录、不代授权、不代发布。建议每期按顺序勾选。

**生成与制作**

- [ ] 本人用豆包/PICO 账号登录 PICO Story 头显 App 或 <https://story.picoxr.com/>（登录、扫码、手机号验证均本人完成）。
- [ ] 本人在生成页查看创作点价目、余额与「预计消耗 N 创作点」，确认本期点数预算；高规格母版每镜只出 1–2 条。
- [ ] 本人确认参考图权属与授权（公版来源截图 / 自拍原图 / 家人授权记录）。
- [ ] 本人按本手册流程完成低清草稿抽卡、选定方向、高规格重渲染与剪辑。
- [ ] 本人戴 PICO 头显完成成片验收：水平地平线、180° 接缝、左右眼一致、无闪烁、无晕动。

**发布与分发**

- [ ] 本人在 Story 内新建/选择专辑《老照片走进来》与分集，填写作品标题（系列全名）、简介、封面，选择公开可见。
- [ ] 本人确认平台自动添加的 AI 生成标识完好、未遮挡；如在剪辑中自行加了 AI 说明，保留。
- [ ] 本人点击「发布故事」并等待审核结果；若被拒（6 类原因：违法、违背公序良俗、有害未成年人、自残、性内容、令人不适），按驳回原因整改后重发；被拒作品仅可设为仅自己可见。
- [ ] 本人知悉：Story 发布后自动同步分发至 PICO TV（发布确认文案与用户协议一致）。
- [ ] 本人在 App 内走「关联抖音账号」链路（按 PICO 绑定手机号查找抖音账号）并完成抖音开放平台授权；抖音/B 站/小红书/视频号的外站发布均由本人操作，并按各平台规则标注「AI 生成」。
- [ ] 本人将本期提示词、参考图绑定与镜头表保存为「做同款」配置 / AIGC 模板 / Story Studio 工作流模板，核对模板说明后由本人发布；知悉发布模板中的声音、对话等可供他人拍同款与二次发布。
- [ ] （可选，对接社区激励）本人在 PICO 社区 BBS 对应版块发论坛同步帖，参与「社区优质内容投稿新机制」等当期活动前，先读活动帖当期规则（如每月 1–7 日提交上月数据、每人每月投稿次数与播放阶梯奖励以帖子为准）；花样开箱等带硬件实拍要求的活动与本系列无关时不强行投稿。

**家庭照片与隐私的额外确认（观众做同款或使用家人影像时）**

- [ ] 本人确认照片为自己所有或已取得权利人授权；照片中可识别的家人/朋友已同意其肖像被用于 AI 生成与公开发布；未成年人肖像须监护人同意。
- [ ] 本人知悉发布即授予平台全球免费、非独占、可再许可的传播与改编授权；输入素材另可能用于模型优化，如不希望输入被用于模型优化，可按《PICO Story 用户服务协议》载明的渠道（service@picoxr.com）申请退出。
- [ ] 本人不在公开样片中上传含个人住址、证件、车牌、联系方式或他人隐私的照片。

---

## 5. 系列通用合规红线（每期过一遍）

1. **内容红线**：不碰违法、违背公序良俗、有害未成年人、自残、性内容、令人不适六类审核拒因；年代题材不做恐怖灵异、不渲染苦难惊悚、不诱导未成年人模仿危险行为。
2. **版权与肖像**：输入与成片中的画面、音乐、声音、台词须原创或已授权；只用原创、公有领域（含公版历史照片、《山海经》等公版母题）、CC0/授权素材；不使用在世明星脸、影视动漫角色与受保护形象（如具体 IP 角色）；他人及未成年人肖像、声音须取得全部授权。
3. **商标与命名**：系列名、集名、模板名、提示词中不使用 PICO/Story/picoxr 标识（未经书面许可）与第三方商标；「XX 风」用通用风格词（民国江南风、80 年代彩色胶片风、90 年代霓虹夜市风），不点名在世导演、工作室或 IP；标题不用「最/第一」等极限词。
4. **AI 标识**：平台依《人工智能生成合成内容标识办法》及强制性国标添加的标识不得遮挡、涂抹、删除；外发抖音/B 站/小红书/视频号时按各平台规则主动标注 AI 生成。
5. **舒适与质量**：固定/缓速运动、水平机位、1–2 m 主体距离、中央安全区构图、双眼一致与无闪烁是本系列的质量底线；低清草稿先查接缝与双目，定稿前必须头显验收。
6. **成本纪律**：一律低清/草稿多轮试错，高规格母版每镜 1–2 条；生成前本人核对创作点价格；失败任务确认自动返还。

---

## 6. 参考依据（公开来源）

- PICO Story 用户服务协议（2026-12-02 生效）：<https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/Pico/981271d1-dc82-4825-972f-479153f4fd3d.html>
- PICO Story《AI 功能使用须知》：<https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/Pico/5838bf4f-d5aa-4560-8648-0d9c86389197.html>
- PICO 侵权投诉及申诉指引：<https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/Pico/a8aabd48-0d26-410c-b01f-f98ed45365f7.html>
- Story Studio 官网：<https://story.picoxr.com/>
- PICO 社区「社区优质内容投稿新机制」帖：<https://bbs.picoxr.com/post/7713739497896607744>
- Microsoft Learn — Mixed Reality Comfort（视差/距离预算、视线角度、帧率与晕动规避）：<https://learn.microsoft.com/en-us/windows/mixed-reality/design/comfort>
- Jeff Ewen 3D — VR180/沉浸式工作流（水平、匀速前进、禁摇镜、60/90 fps）：<https://www.jeffewen3d.com/workflow/immersive.html>
- Mixed News — 两位 VR180 导演访谈（主体 0.5 m 底线/1 m 优选、镜长与硬切）：<https://mixed-news.com/en/shooting-vr-films-despite-motion-sickness-an-interview-with-two-vr-180-experts/>
- 火山引擎 — Seedance 2.0 官方提示词指南（公式、运镜词表、拼接删帧）：<https://docs.volcengine.com/docs/82379/2222480?lang=zh>
- Seedance 2.5 提示词指南（四段式框架、时间轴密度、排除块）：<https://docs.seedance.tv/zh/seedance-2-5-prompting-guide>
- 老照片活化品类佐证：B 站《AI 复活老照片保姆级教程》<https://www.bilibili.com/video/BV17142187cy>；PICO Story 体验报道（官方「回到那一刻」演示）<https://www.163.com/dy/article/LD7LHLUH051190RS.html>
