# 系列创作手册：《一句话把我家变成另一个世界》（Room-to-World 180）

- 文档版本：v1.0（2026-12-04）
- 适用产品：PICO Story 头显应用（`com.ss.android.dreams`）与网页端 PICO Story Studio（story.picoxr.com），底层为 Seedance Space 180° 双目沉浸生成
- 内容形态：180° VR180 双目立体沉浸视频，单期 4 个拆段镜头、成片约 24–28 秒；每期配套「做同款」模板与四平台外发切片
- 系列规模：**5 期**（魔法学院塔楼 / 深海观景舱 / 赛博夜市 / 云上茶室 / 雪夜木屋）
- 边界约定：本手册只提供选题、文案、提示词、镜头表与操作清单。**登录账号、抖音授权、故事发布、模板发布、论坛投稿与奖金申报均由本人操作**，任何代理不代登录、不代发布。平台档位名称、创作点价格、模板入口、官方话题与活动规则以本人操作时 App / 官网 / 活动帖实际页面为准。

---

## 0. 一页看懂这个系列

| 期数 | 世界主题 | 真实房间锚点 | 主色板 | 发布标题（≤20 字） | 模板名 |
| --- | --- | --- | --- | --- | --- |
| 01 | 英伦魔法学院塔楼（通用幻想，不用任何具体 IP 名） | 出租屋客厅：沙发 + 右侧书架 + 左前窗 | 胡桃棕 / 羊皮金 / 烛橙 / 午夜蓝 | 把我家变成另一个世界01｜魔法学院塔楼 | 把我家变成世界01·魔法学院塔楼 |
| 02 | 深海观景舱 | 书房：书桌 + 窗 + 墙面柜体 | 深海蓝 / 青蓝 / 荧光青 / 仪表琥珀 | 把我家变成另一个世界02｜深海观景舱 | 把我家变成世界02·深海观景舱 |
| 03 | 赛博夜市 | 客厅：茶几 + 右侧摊档位 + 左前窗 | 霓虹品红 / 电光青 / 紫外紫 / 摊灯橙 | 把我家变成另一个世界03｜赛博夜市 | 把我家变成世界03·赛博夜市 |
| 04 | 云上茶室 | 窗边小房间 / 阳台改茶室 | 宣纸米白 / 原木棕 / 青瓷绿 / 晨光金 | 把我家变成另一个世界04｜云上茶室 | 把我家变成世界04·云上茶室 |
| 05 | 雪夜木屋 | 卧室 / 客厅暖灯角：壁炉位 + 木窗 | 深木棕 / 壁炉橙 / 羊毛米 / 雪夜蓝 | 把我家变成另一个世界05｜雪夜木屋 | 把我家变成世界05·雪夜木屋 |

**核心钩子结构（每期不变）**：真实房间 1.5–2 秒（观众认出"这是我家"）→ 一句话 + 三张参考图驱动的连续改造（同一机位、同一透视）→ 180° 世界名场面（中央安全区、可环顾）→ 片尾引导"拍你家的 3 张照片，用模板做同款"。2D 外站切片用"现实 0.5 秒 vs 沉浸世界 3 秒"的前后对比结构；头显内成片用生成的连续变身镜头，不插入平面照片。

---

## 1. 系列定位与目标观众

### 1.1 系列定位

- **一句话定位**：教每个人用手机拍 3 张自家房间照片、用一句话把熟悉的出租屋/书房/客厅变成可以走进去的 180° 异世界；我们先做出 5 个风格各异的样板期，并把每期提示词与参数固化成「做同款」模板。
- **品类位置**：Room-to-World（真实房间 → 异世界前后对比）是 PICO Story 发布会主打的"结合透视摄像头拍到的现实场景进行创作"能力，纯文生视频竞品无法复制；"真实房间 0.5 秒 vs AI 沉浸世界 3 秒"是短视频已被反复验证的最稳爆款结构，模板 + 话题挑战天然驱动 UGC 裂变。
- **系列人格**：不是炫技片，而是"可复制的改造魔法"。每条片子都让观众产生三个动作：**收藏**（提示词/模板/拍法）、**做同款**（上传自己房间）、**评论点单**（"下期把我家变成 XX"）。
- **差异化纪律**：五期共用同一套镜头语法与风格前缀（见第 2 节），让 feed 流里一眼认出系列；每期只换"世界主题 + 色板 + 声音"，不换机位规则、不换叙事结构、不换模板结构。

### 1.2 目标观众与内容设计

| 观众群 | 规模与行为依据 | 他们要什么 | 本系列对应设计 |
| --- | --- | --- | --- |
| 租房 / 小户型年轻人（22–35 岁） | 出租屋改造、"爆改老破小"笔记在小红书长期高收藏；前后对比是抖音强钩子 | "我的小房间也能变"的代入感与改造灵感 | 参考图就用普通出租屋，不挑装修；模板三图法零门槛；标题埋"出租屋/我家"搜索词 |
| AI 创作爱好者 / 教程观众 | B 站 AI 视频教程数十万播放；PICO 测评高赞评论集中追问"积分门槛、怎么创作" | 可复制的提示词、参数、避坑 | 手册级提示词 + 镜头表 + 低清迭代流程；评论区/简介引导模板；后续可剪 B 站教程 |
| 治愈 / 白噪音 / 氛围内容受众 | 雨声、助眠、自然沉浸是全平台高完播高收藏品类；PICO TV 本周上新明显偏情绪向 | 可循环、可收藏、"住进去"的氛围 | 02 深海、04 云上茶、05 雪夜均为慢节奏氛围场；空间音频设计；镜头极缓 |
| 幻想 / 国风 / 科幻类型受众 | 山海经 AI 短片单条点赞超 370 万；赛博、魔法、深海题材在 B 站/抖音有稳定受众 | 壁纸级画面、世界观奇观、追更 | 01 魔法学院、03 赛博夜市、04 国风茶室覆盖三类审美；固定系列前缀利于追更 |
| PICO Space Pro 早期用户 / 数码尝鲜者 | 设备 2026-12-02 随 Story 发布，站内样本极小、供给稀缺；社区有现金激励活动 | 验证设备能力、找好玩的内容、参与活动 | 每期头显验收录屏；同步 BBS 帖参与月度激励；制作过程可剪 Space Pro 相关视频 |
| 亲子家庭（次级受众） | 亲子、情绪疗愈是 2026 内容趋势高增方向 | 和孩子一起把家变成故事世界 | 01/04/05 适合亲子共看；严格遵守未成年人与肖像规则（见第 9 节），不出现可识别人脸 |

### 1.3 平台分发与收益路径（均为本人操作）

1. **PICO Story 站内**：发布故事即自动同步 PICO TV（协议与 App 发布文案一致，发布即视为同意双端展示）；站内互动为点赞、收藏、做同款、关注、分享。
2. **抖音**：本人在 PICO Story App 内走「关联抖音账号」链路（按 PICO 绑定手机号查找抖音账号并授权），授权后可一键发布；外发抖音须按平台规则标注 AI 生成内容。
3. **B 站 / 小红书 / 微信视频号**：每期剪 15–45 秒竖版前后对比切片 + 1 条制作过程/教程向长视频（可选）；标题与标签按各平台搜索习惯改写。
4. **PICO 社区论坛（BBS）**：每期在 PICO 视频相关版块发同步帖（含成片、制作方法、头显验收录屏），带当期官方话题；参与「社区优质内容投稿新机制」（2026-12-01 启用）：须 Space Pro 相关原创视频 + 论坛同步帖，参与奖 ¥10/稿、每人每月 ≤2 次，抖音/B 站/小红书/视频号按 30 日播放各给 ¥30–5000 阶梯，每月 1–7 日交数据，奖金发抖音钱包。**活动规则、版块与话题以本人登录 BBS 核对的当期活动帖为准**（固定帖：bbs.picoxr.com/post/7713739497896607744）。
5. **模板资产与长期通道**：每期发布后存为「拍同款」预填模板 / Story Studio 工作流模板；模板使用量与做同款数是涨粉和内容池权重指标。数据成熟后可由本人邮件申请 PICO 视频创作者激励计划（creator@PICOXR.com，长期收 VR180 / 互动叙事内容）。**Story 站内无分成**，不要在文案中承诺收益。

### 1.4 排期与更新节奏建议

- 五期样片建议 2026-12-06 起隔日更新（12/06、12/08、12/10、12/12、12/14），固定发布时段工作日 12:00–13:00 或 19:00–23:00；新账号期用固定节奏培养追更。
- 每期生产顺序：先做第 01 期跑通全链路（拍图 → 低清迭代 → 高规格 → 头显验收 → 发布 → 存模板 → 外发 → BBS 帖），链路验证后第 02–05 期复用同一参数骨架，单期制作量可压缩到 1–2 个工作日。
- 每月 1–7 日由本人汇总上月各平台链接与 30 日数据截图，申报 BBS 月度激励；建立自建数据表（平台、链接、发布时间、播放、赞藏、做同款数、模板使用数、截图路径）。

### 1.5 成功指标与系列飞轮

- **每期必看**：Story 内收藏数 / 点赞比（教程与氛围类收藏比天然高）、「做同款」次数、模板使用次数、新增关注、PICO TV 推荐位情况。
- **外站**：四平台 30 日播放与互动（用于 BBS 阶梯申报）、评论区"点单"主题数。
- **飞轮**：五期覆盖五种审美 → 评论点单选出第 6 期主题 → 模板降低参与门槛 → UGC 同款反哺模板使用量与账号权重 → 官方精选 / PICO TV「本周上新」/ 创作者计划邀约。
- 五期结束后做一次合集帖与"同一房间五连变"混剪（同一示范房间出五版世界的素材可直接剪）。

---

## 2. 视觉一致性锁定（五期共用 DNA）

> 以下规则是系列的"固定机位与调色宪法"。每期提示词、每镜生成、封面与切片都必须复用；单期可以换主题色与光源性质，但不得违反不变量。

### 2.1 不变量清单

1. **机位高度**：虚拟观众相机 = 观众眼高。站立体验统一镜头中心高 **1.50–1.60 m**；若主打坐姿/躺卧睡前场景（02/04/05 可兼顾），全系列统一改用 **1.15–1.25 m**，两套高度不混用。参考图拍摄高度必须与成片机位一致。
2. **水平与平行**：相机绝对水平，地平线、墙线、窗框、书架横层平直；双镜头平行（由 180° 双目模型流程保证，提示词显式声明）。倾斜会造成双眼垂直错位并立即致晕。
3. **运镜白名单**：默认 **locked-off 固定机位**；需要运动时只允许**匀速、直线、极缓前推**，全套件统一微位移口径——单镜位移 ≤0.3 m（全套件上限 0.3–0.4 m）、时长 5–7 秒（速度约 0.04–0.06 m/s 量级，慢到几乎不可察）。**禁止**加速、旋转、横移、摇镜（摇镜是 VR180 晕动头号诱因）、变焦、升降。运动交给画面内元素（鲸游过、雨落下、烛火跳动、云翻涌）。
4. **主体距离预算**：每期改造锚点主体（星盘桌 / 控制台 / 摊台 / 茶桌 / 壁炉）位于相机前方 **1.2–2.0 m，优选约 1.5 m**；任何兴趣内容不得近于 1.0 m（微软舒适度指南焦平面 1.25–2.5 m）；0.5 m 是绝对底线且只用于刻意冲击，本系列不用。前景家具边缘可入画但不贴脸、不遮挡中央。
5. **构图安全区**：关键动作与主体放在前方中央 **±35°** 水平范围内；主内容落在视线水平以下 **0–35°**（休息视线低 10–20°），茶桌、壁炉、摊台天然在下方中央。重要信息避开 180° 边界左右各约 15° 的接缝/畸变带；用前-中-后三层景深与门窗、书架、巷道等引导线把视线引向中央。
6. **光线方位一致**：以参考图真实窗光方位为每期主光方向。样片统一约定**主窗在画面左前方**（参考图拍摄时固定），改造后该方位成为每期主光源（01 尖拱窗月光 + 烛火、02 弧形舷窗冷蓝光束、03 左前青色霓虹、04 前方/左前晨光、05 左前雪光）；新增暖光源（烛/摊灯/壁炉）作为主光或辅助光，光比柔和、暗部保留细节。
7. **运动与帧率预期**：单段生成 5–8 秒最稳（一个动作闭环）；成片节奏靠硬切，单镜 5–7 秒、一期 4 镜；生成档位优先高帧率/流畅档（目标 ≥60 fps 观感），验收时重点看逐帧闪烁与运动平滑度。
8. **质感前缀**：全系列统一"电影级柔和光影、自然色彩、深焦、细腻胶片颗粒、高光不过曝"；封面后期字版统一字体与位置（见各期封面节）。
9. **无人物原则（样片默认）**：五期样片均不出现清晰人物与正脸，把"主角位"留给戴上头显的观众；需要生命感时用远景剪影、背影、虚化人影或原创动物/机械元素（动作单一缓慢）。这同时规避 AI 人脸恐怖谷与肖像风险。

### 2.2 系列风格前缀（中文，每条提示词固定头部复用）

```text
《一句话把我家变成另一个世界》Room-to-World 系列：以我上传的 3 张真实房间照片为唯一空间结构锚点，生成 180° VR180 双目立体沉浸视频；保留原房间的机位、眼高、透视、门窗位置与家具比例，让同一空间在镜头前连续改造为指定世界；眼高机位、绝对水平、地平线平直，固定机位或仅极缓匀速直线前推；核心主体在相机前方 1–2 米的中央安全区；单一连续无缝的 180° 场景，边缘无接缝、无重复纹理、无拉伸；左右眼画面完全一致，仅保留自然双目视差；电影级柔和光影、深焦、细腻质感、稳定无闪烁。
```

### 2.3 Series style prefix（English，for English prompts）

```text
Room-to-World series: use the three uploaded photos of a real room as the sole spatial anchor and generate a 180-degree VR180 stereoscopic immersive video. Preserve the original camera position, eye height, perspective, window and door layout, and furniture proportions, then continuously transform the same room into the target world in front of the viewer. Eye-level camera, perfectly level horizon and straight wall lines; locked-off, or only an extremely slow, steady, straight forward push. The key subject sits 1–2 meters ahead in the central safe zone. One continuous seamless 180-degree scene with no edge seam, no repeated texture and no stretching; perfectly consistent left and right eye views with natural binocular disparity only. Cinematic soft lighting, deep focus, refined texture, stable and flicker-free.
```

### 2.4 通用 180 约束块（可直接追加到任意提示词末尾）

中文块：

```text
180° VR180 双目立体沉浸格式；眼高相机、绝对水平；固定或极缓匀速前推；主体距镜头 1–2 米、位于中央；深焦；单一连续无缝 180° 场景，边界无接缝/重复/畸变；左右眼完全一致、仅自然双目视差；结构稳定、比例自然；无乱码文字、无字幕水印、无闪烁、无变形。
```

English block:

```text
180-degree VR180 stereoscopic immersive video, eye-level camera, perfectly level horizon, locked-off or slow steady forward motion only, main subject 1-2 meters from camera in central view, deep focus, seamless continuous scene with no edge seam, perfectly consistent left and right eye views with natural binocular disparity only, stable anatomy and natural proportions, no garbled text, no subtitles or watermark, no flicker, no morphing.
```

### 2.5 通用负面词基线（每期固定携带，再追加 3–5 个对症词）

中文基线：

```text
字幕，水印，logo，乱码文字，随机字符，错别字，闪烁，跳帧，抖动，变形，换脸，多余手指，畸形手，多余肢体，重复分身，180 边缘接缝，重复纹理，左右眼不一致，单眼物体缺失，光影矛盾，快速运动，摇镜，横移，旋转镜头，变焦，过曝，死黑，重度噪点
```

English baseline:

```text
subtitles, watermark, logo, garbled text, random glyphs, illegible letters, flicker, frame jumps, jitter, warping, face swap, extra fingers, deformed hands, extra limbs, duplicated characters, seam at the 180 edge, repeated texture, mismatched left/right eye views, missing objects in one eye, inconsistent lighting, fast motion, camera pan, lateral tracking, rotating camera, zoom, overexposure, crushed blacks, heavy noise
```

> 负面词纪律：以正向导演描述为主，否定句只针对高概率故障；每期追加词不超过 5 个；同一问题修补两次仍失败就改设计（手出画、改远景、删文字），不继续耗点数。

### 2.6 五期色板与光线总表

| 期 | 主题色（建议提示词中显式给出） | 主光（沿用左前窗方位） | 辅助光 / 氛围 | 情绪关键词 |
| --- | --- | --- | --- | --- |
| 01 魔法学院塔楼 | 深胡桃棕 `#3E2A1E`、羊皮纸金 `#D9B36C`、烛火橙 `#FF9E4A`、午夜蓝 `#16233F`、黄铜 `#B08D4E` | 左前哥特高窗的冷蓝月光 | 逐层暖烛 + 黄铜星盘反光 | 温暖、神秘、学院感、可信赖的奇幻 |
| 02 深海观景舱 | 深海蓝 `#0A2A43`、青蓝 `#1E6F8C`、荧光青 `#5FE3D6`、仪表琥珀 `#FFB454`、金属灰 `#8FA3AD` | 左前弧形舷窗的冷蓝水下光束（缓慢焦散） | 仪表暖琥珀光点、生物荧光 | 宁静、辽阔、被温柔包裹 |
| 03 赛博夜市 | 深夜蓝黑 `#0B0E1A`、霓虹品红 `#FF2E88`、电光青 `#00E5FF`、紫外紫 `#7B2FFF`、摊灯橙 `#FF9E3D` | 左前青色霓虹（原窗位） | 右侧品红招牌 + 摊档暖橙 + 湿地反射 | 热闹、潮湿、烟火气、酷 |
| 04 云上茶室 | 宣纸米白 `#F2EADB`、原木棕 `#B08968`、深木 `#8C6A4F`、青瓷绿 `#7FA99B`、晨光金 `#E9C46A` | 前方/左前落地窗的清晨暖金阳光（茶烟中可见光束） | 云海反射柔光、青瓷高光 | 松弛、清雅、呼吸感 |
| 05 雪夜木屋 | 深木棕 `#4A2F1D`、原木 `#7A5230`、壁炉橙 `#FF7A29`、暖金 `#FFB347`、羊毛米 `#E8DCC8`、雪夜蓝 `#1B2A41` | 左前木窗的冷蓝雪光 | 中央偏右石壁壁炉暖橙（柔和跳动不频闪） | 温暖、安全、冬日安眠 |

---

## 3. 标准生产流程（每期照此执行）

### 3.1 参考图拍摄三图法（本人用手机或 Space Pro 透视画面完成）

每期固定拍 3 张，按顺序编号上传，提示词中逐张绑定用途：

1. **图 1 · 全景透视照（空间锚点）**：手机主摄 1×（不用超广角，避免边缘拉伸），横持；镜头高度与成片机位一致（站立约 1.5 m）；站在房间中央偏后的"观众位"，让画面容纳主墙、左前窗、中央家具与一侧书架/柜体；打开网格，让墙线、门框、地板缝水平/垂直；白天拍摄，优先靠窗自然光，不开滤镜、不用美颜、不做调色，保留真实透视。
2. **图 2 · 核心家具中景照（改造锚点）**：距将被改造的核心家具（沙发+茶几 / 书桌 / 摊档位 / 茶桌位 / 壁炉位）约 1.2–1.8 m，横拍，家具完整入画、轮廓清晰、光线均匀；这张图锁定"改造后主体仍在原位、体量不变"。
3. **图 3 · 光线材质特写（质感锚点）**：拍窗光方向 + 地板/墙面/桌面材质（木纹、织物、金属、墙面），近距但不贴脸；用于锁定光源方位、色温与材质真实感。

补充：用 PICO Space Pro 透视摄像头看到的真实房间画面可录屏/截图作为第 4 张补充素材或外站"实拍对比"素材；具体导出方式以本人设备与 App 实际功能为准。**参考图中不要出现可识别人脸、他人肖像、二维码、真实门牌号、快递单、屏幕隐私内容。**

### 3.2 提示词与拆段纪律

- 每条主提示词采用"素材绑定 → 一句话概述 → 连续时间轴 → 声音设计 → 全局约束"结构（见各期 4.2 等小节）。
- **一期 = 1 条主提示词（定义世界与变身）+ 4 个单镜生成任务**。每个单镜复制主提示词的【素材绑定】与【全局约束】作为固定头部，时间轴只写该镜 5–7 秒的一个主动作、一种运镜；镜头表（各期 4.5）给出每镜的动作句。
- 每镜只写一种运镜；动作低缓连续；避免"快速主体 + 快速运镜"叠加。
- 跨镜一致性：同一期 4 镜复用同一组参考图、同一风格前缀、同一色板词与同一组锚点（家具位置、光源方位）；如平台支持 seed 固定，定稿重渲染时复用草稿 seed。
- 系列跨期一致性：五期复用第 2 节前缀与约束块；可把第 01 期定稿成片作为第 02 期之后的"风格参考视频"（若平台支持参考视频），只参考镜头质感与节奏，不继承主题元素。

### 3.3 低清迭代 → 高规格的点数策略

1. **开工前本人操作**：登录 Story / Story Studio，在生成页查看当前档位名称与"预计消耗 N 创作点"，核对账号余额与会员权益；社区实测高规格 8K 档单条可达 5000+ 创作点（2026-12 口径，**以页面实时报价为准**），因此全系列一律"低清试错、定稿母版"。
2. **草稿轮次**：每镜先用最低清 / 草稿档（如 480p 样片模式，若界面提供 Draft）生成 3–5 轮，单变量迭代：第 1–2 轮只验证空间结构与改造映射（房间是否保留、透视是否一致）；第 3 轮验证主体动作与运镜；第 4–5 轮验证光影、色板、双目与接缝。
3. **草稿验收**：低清阶段就要查四边与 180° 接缝、左右眼是否一致、地平线水平、有无乱码文字与闪烁；问题在草稿阶段修完，不把问题带进高规格。
4. **定稿重渲染**：选定草稿后，用同一提示词、参考素材、seed、时长发起高规格原生重渲染（草稿模式是原生重渲染而非放大；若有 Draft ID，有效期以页面说明为准）。每镜出 1 条母版；每期只给最强的 1–2 个镜头加出最高档备选（建议优先 S1 变身全景与封面帧所在镜头），其余用标准高规格档。
5. **预算记账**：按 5 期 × 4 镜 = 20 个镜头规划草稿轮次与母版数量；生成失败任务点数自动返还，仍在自建表记录每次消耗与结果。

### 3.4 头显验收清单（定稿后、发布前，本人戴机逐项过）

- [ ] 相机水平：地平线/墙线无倾斜，双眼无垂直错位感。
- [ ] 双目一致：左右眼对比无物体缺失、光影/材质差异、视角不对称、逐帧闪烁。
- [ ] 接缝与边缘：180° 边界无接缝、重复纹理、拉伸；关键主体不在边缘带。
- [ ] 距离舒适：主体在 1–2 m 区间，无 <1 m 的兴趣物体，无焦点远近跳变。
- [ ] 晕动自测：连续观看整片 + 环顾 2–3 分钟，无眩晕、恶心、眼胀；运动镜头匀速缓慢。
- [ ] 瑕疵：无乱码文字、无多余手指/畸形肢体（本系列无人物，重点查动物/机械元素）、无闪烁/跳帧/变形。
- [ ] 规格：时长与镜头表一致、播放流畅（目标 ≥60 fps 观感）、音频无版权问题、无平台外水印。
- [ ] 封面帧在头显双列 feed 缩略图与手机端均清晰可辨。
- [ ] 验收通过后再进入发布；不通过则回草稿阶段单变量修复，同一问题修两次失败改设计。

### 3.5 发布与运营本人操作清单

- [ ] 本人在头显 PICO Story App 或 story.picoxr.com 登录（豆包/手机号账号），确认账号实名与 AI 内容标识设置正常。
- [ ] 上传定稿成片与封面（封面取各期指定帧；如需后期加字，先在剪辑软件做好再导出，注意封面安全区）。
- [ ] 填写标题（用各期发布标题，≤20 字）、简介（用各期文案）、5 个话题标签（发布页内核对当期官方推荐话题后可替换等价词）、可见性选公开。
- [ ] 发布故事：提交后状态为"审核中"；审核拒绝原因固定为违法、违背公序良俗、有害未成年人、自残、性内容、令人不适 6 类；若被拒，按拒绝原因整改后重发，被拒故事仅能设为仅自己可见。
- [ ] 确认"发布后自动同步 PICO TV"提示已知悉（发布即同步，无需额外操作）。
- [ ] 抖音：本人在 App 内「关联抖音账号」完成授权后，选择同步/发布抖音；发布时按抖音规则勾选 AI 生成内容标识；不替用户输入账号密码。
- [ ] 模板：本人在作品页选择「拍同款 / 存为模板」（带提示词与参考图说明预填），或在 Story Studio 画布把本期节点链保存为工作流模板并发布；模板说明用各期 4.9 文案；发布模板即默认开放他人按模板二次创作（协议约定声音/对话/生成内容可供拍同款、参考图、AI 生成使用并二次发布）。
- [ ] 外站：本人发布 B 站 / 小红书 / 视频号切片与教程；各平台按其规则标注 AI 内容；音乐只用平台曲库、CC0/公版或自制授权素材。
- [ ] BBS：本人登录 bbs.picoxr.com，在当期活动指定版块发同步帖（成片 + 制作方法 + 头显验收/透视拍摄素材），带活动指定话题；活动规则与截止时间以活动帖为准。
- [ ] 数据：发布即登记链接与时间；第 30 日截图四平台播放/互动；每月 1–7 日本人提交上月 BBS 激励数据。

### 3.6 2D 切片与封面衍生

- 每期出 1 条 15–45 秒竖版（1080×1920）前后对比切片：真实参考图/实拍房间 0.5–1 秒 → 成片变身高光 3–5 个镜头快切 → 模板引导卡（"拍 3 张照片，PICO Story 搜模板名"）；前 3 秒必须出反差钩子，前 12 字标题出钩子。
- 封面两版：**站内封面**取 180° 成片名场面帧（各期指定构图，不加硬字或仅系列角标）；**外站封面**用前后分屏对比 + 6–8 字大标题，字号 ≥ 画面高度 6%，右下角留平台 UI 安全区，sRGB、去 EXIF。
- 所有切片与封面中的 AI 画面按平台要求标注；不使用未授权音乐。

---

## 4. 第 01 期｜魔法学院塔楼（Magic Academy Tower）

- **期标题**：把我家变成另一个世界01｜魔法学院塔楼
- **30 字简介**：三张客厅照锁透视，一句话把出租屋变成英伦魔法学院塔楼，烛火漂浮、藏书满墙。
- **本期卖点**：系列开山之作，"普通出租屋 → 温暖魔法高塔"的反差最大、最易被识别为系列样板；通用英伦魔法学院母题，不碰任何具体 IP。
- **主题色板**：深胡桃棕 `#3E2A1E`、羊皮纸金 `#D9B36C`、烛火橙 `#FF9E4A`、午夜蓝 `#16233F`、黄铜 `#B08D4E`。
- **光线方案**：主光为左前尖拱高窗的冷蓝月光（沿用参考图左前窗方位），暖金烛火沿右侧书架逐层点亮作为节奏光；冷暖对比，暗部保留木纹与书脊细节，烛火柔和不频闪。

### 4.1 参考图拍摄清单（3 张）

| 图号 | 拍什么 | 角度 / 机位 | 光线 | 改造映射（真实 → 世界） |
| --- | --- | --- | --- | --- |
| 图 1 | 客厅全景：沙发、茶几、右侧整墙书架、左前窗、地板与墙线全部入画 | 手机横拍主摄 1×；镜头高 1.5 m；站房间中央偏后，机位正对沙发与书架之间；网格水平 | 白天左前窗自然光，避免开灯造成混合色温；不逆光 | 同一机位透视保留；整间客厅 → 魔法学院塔楼内部 |
| 图 2 | 沙发 + 右侧书架中景 | 距沙发/书架 1.5–1.8 m，横拍，家具完整、轮廓清晰 | 均匀窗光，避免书架内部死黑 | 沙发 → 深棕皮面高背长椅；书架 → 环形通天藏书塔 + 旋转木梯 |
| 图 3 | 茶几桌面 + 木地板 + 窗光特写 | 距茶几 1 m 左右俯角不超过 15°（保持相机基本水平），拍木纹与光线方向 | 保留窗光在地板上的光斑方向 | 茶几 → 橡木星盘桌 + 黄铜星盘；地板 → 旧橡木拼花；窗 → 哥特尖拱高窗 |

拍摄前清理茶几与书架上的杂物、快递、带品牌 logo 的物品；书架上的书脊文字尽量朝内或虚化，避免参考图带入乱码/商标。

### 4.2 主提示词（中文，可直接粘贴到 Story / Story Studio）

```text
【任务】生成一条 180° VR180 双目立体沉浸视频，系列《一句话把我家变成另一个世界》第 01 期：把我上传的真实客厅改造成一座原创的"英伦魔法学院塔楼"内部（通用奇幻风格，不对应任何现有影视、小说或游戏）。

【素材绑定】
图1：我家客厅全景横拍照片，是唯一空间结构锚点——锁定长方形房间、镜头站位与 1.5 米眼高、左前方的窗户、画面中央的沙发与茶几、右侧整墙书架、地板与墙线透视；成片必须保留同一机位、同一透视与门窗位置。
图2：沙发与右侧书架中景照片，锁定核心家具的位置、比例与轮廓；改造后它们仍在原位、体量不变。
图3：窗边光线、木地板与墙面材质特写，锁定主光方向（左前方窗光）、色温基调与真实材质质感。

【一句话概述】
以图1–3 的真实客厅为唯一基底，同一机位、同一透视下，普通出租屋在 10 秒内连续"生长"为灯火温暖的英伦魔法学院塔楼：右侧书架长成直通穹顶的环形藏书塔与旋转木梯，沙发变为深棕皮面高背长椅，茶几变为摆着缓慢旋转黄铜星盘的橡木桌，左前窗变为哥特式尖拱高窗，窗外是午夜蓝夜空、远处原创尖塔群与一颗缓慢划过的流星；镜头始终眼高水平、几乎静止，只有烛火、浮尘与星盘缓慢运动；画面中不出现人物。

【连续时间轴】
0–2 秒：真实客厅原样呈现，左前窗柔和自然光，空气安静，镜头完全固定。
2–5 秒：右侧书架沿原有轮廓向上生长为深色木环形书架与回廊，木护墙板沿墙面蔓延，暖金色烛火沿书架逐层柔和亮起，不闪烁。
5–8 秒：中央沙发化为深棕皮面高背长椅；茶几化为橡木星盘桌，桌上黄铜星盘开始缓慢匀速旋转，金色星轨光点绕盘流动；原台灯位置升起三盏漂浮暖烛。
8–10 秒：左前窗化为哥特尖拱高窗，窗外午夜蓝天空展开，远处尖塔群与一颗缓慢划过的流星显现；金色尘埃在光束中缓慢上浮；最后 2 秒镜头极缓匀速前推约 0.2 米后停住。

【声音设计】（如平台支持音频生成）
温暖低频室内环境声：蜡烛轻微噼啪、远处书页翻动、极轻的弦乐长音；无对白、无人声、无歌词；音乐须原创或已授权。

【全局约束】
180° VR180 双目立体沉浸格式；观众相机位于站立眼高约 1.5 米，绝对水平，地平线与墙线平直，左右眼平行；默认固定机位，仅结尾允许极缓直线前推；核心主体星盘桌距相机 1.2–2 米、位于前方中央安全区；深焦，前后景清晰；单一连续无缝的 180° 场景，边界无接缝、无重复纹理、无拉伸畸变；左右眼完全一致——同一场景、同一光照、同一物体位置，仅保留自然双目视差，无单眼物体缺失、无光影差异、无逐帧闪烁；物体结构稳定、比例自然；画面无文字、无字幕、无水印、无 logo；无快速运动、无摇镜、无横移、无旋转；电影级质感、柔和胶片颗粒、暖金与午夜蓝对比、暗部有细节。
```

### 4.3 English master prompt

```text
[Task] Generate a 180-degree VR180 stereoscopic immersive video for "One Sentence, My Room Becomes Another World", Episode 01: transform the real living room in my uploaded photos into the interior of an original British-style magic academy tower — a generic fantasy setting that does not correspond to any existing film, novel or game.

[Reference binding]
Image 1: wide horizontal photo of my real living room, the sole spatial anchor — rectangular room, camera position and 1.5 m eye height, the front-left window, the central sofa and coffee table, the full-wall bookshelf on the right, floor and wall perspective. The result must keep the same camera, perspective and window/door positions.
Image 2: medium shot of the sofa and right bookshelf, locking the position, scale and silhouette of the key furniture; after transformation they stay in place with the same volume.
Image 3: close-up of window light, wooden floor and wall texture, locking the key-light direction (front-left window), color temperature and realistic materials.

[One-line premise]
Using images 1–3 as the only base, the ordinary rental living room continuously "grows" into a warmly lit British magic academy tower in 10 seconds from the same camera and perspective: the right bookshelf becomes a ring-shaped library tower reaching a vaulted ceiling with a spiral wooden ladder; the sofa becomes a dark-brown leather high-back bench; the coffee table becomes an oak table holding a slowly rotating brass astrolabe; the front-left window becomes a Gothic pointed-arch window onto a midnight-blue sky, original distant spires and one slow shooting star. The camera stays at eye level and nearly still; only candle flames, dust and the astrolabe move slowly. No people appear.

[Timeline]
0–2s: the real living room as-is, soft natural light from the front-left window, quiet, camera fully locked.
2–5s: the right bookshelf grows along its original outline into dark wooden ring shelves and a gallery; wood wainscoting spreads along the walls; warm-gold candles light layer by layer along the shelves, softly and without flicker.
5–8s: the central sofa becomes a dark-brown leather high-back bench; the coffee table becomes an oak astrolabe table; a brass astrolabe begins slow steady rotation with golden star-trail dots orbiting it; three floating warm candles rise from the lamp position.
8–10s: the front-left window becomes a Gothic pointed-arch window; a midnight-blue sky opens outside with distant spires and one slow shooting star; golden dust floats upward in the light beam; in the last 2 seconds the camera pushes forward extremely slowly and steadily by about 0.2 m and stops.

[Audio] (if audio generation is available)
Warm low indoor ambience: soft candle crackle, distant page turns, a very faint sustained string pad; no dialogue, no vocals, no lyrics; music must be original or licensed.

[Global constraints]
180-degree VR180 stereoscopic immersive video; viewer camera at standing eye height about 1.5 m, perfectly level, horizon and wall lines straight, parallel eyes; locked-off by default with only an extremely slow straight push at the end; key subject (astrolabe table) 1.2–2 m from camera in the central safe zone; deep focus; one continuous seamless 180-degree scene with no edge seam, repeated texture or stretching; perfectly consistent left and right eye views with natural binocular disparity only; stable structures and natural proportions; no text, subtitles, watermark or logo; no fast motion, panning, lateral tracking or rotation; cinematic quality, soft film grain, warm-gold versus midnight-blue contrast, detailed shadows.
```

### 4.4 负面描述

- 固定基线：复用 §2.5 中文 / English 基线全部词条。
- 本期追加（中文）：`特定影视小说角色与标志性道具，现成校徽/纹章文字，招牌式城堡轮廓，人物正脸，旋转楼梯上的快速运动，火焰频闪，暖光过曝`
- Episode extras (EN): `recognizable franchise characters or iconic props, existing school crests or readable heraldic text, trademark castle silhouettes, human faces, fast motion along the spiral staircase, flickering flames, blown-out warm highlights`

### 4.5 镜头表（4 镜，拆段生成后硬切）

| 镜号 | 时长 | 单镜内容要点（复制主提示词头部 + 本句时间轴） | 运镜 | 主体距离 | 视线引导 |
| --- | --- | --- | --- | --- | --- |
| S1 变身全景 | 6 s | 真实客厅在 6 秒内连续变身：书架生长为环形藏书塔、护墙板蔓延、烛火逐层亮起、星盘桌成型；含开头 1.5 s 真实房间 | 完全固定 locked-off | 星盘桌/茶几约 1.5–2 m | 左前窗光先变化 → 右侧烛火序列形成由左向右的引导 → 落回中央星盘 |
| S2 环形书塔 | 6 s | 环形书架与旋转木梯占据右侧至上方纵深，一本古书在中央层板缓缓翻开，漂浮烛火上升，金色尘埃浮动 | 极缓匀速前推 ≤0.3 m，保持水平 | 最近层板前景约 1.2 m；中央通道 2 m | 旋转楼梯螺旋线引向画面上方中央；烛火光点沿环架运动 |
| S3 星盘特写 | 5 s | 黄铜星盘在橡木桌上缓慢匀速旋转，金色星轨光点绕转，烛火在金属表面流动反光；背景环形书架保持深焦、纹理可辨 | 固定 | 星盘约 1.0–1.2 m（不低于 1 m 舒适线） | 旋转中心严格位于画面正中安全区 |
| S4 尖拱窗夜 | 7 s | 哥特尖拱高窗外午夜蓝天空、原创尖塔群剪影、一颗流星缓慢划过；窗内漂浮烛火与尘埃，窗框形成对称构图 | 固定或结尾极缓前推 0.2 m | 窗框约 1.5 m；窗外远景不限 | 窗格竖线汇聚至中央尖塔；流星轨迹在中央上方缓慢移动 |

剪辑：S1→S2→S3→S4 全部硬切；S3 与 S4 之间可加一次 3–5 帧的淡入淡出（全片仅此一处柔转场）；总时长约 24 s。

### 4.6 生成参数建议

- 参考素材：3 张图按图 1/2/3 顺序上传并绑定；如平台支持，可追加 1 段通用"电影感室内运镜"参考视频（不绑定任何 IP 画面）。
- 单镜规格：180° 双目沉浸档；单段 5–7 s（S1/S2/S4 用 6–7 s，S3 用 5 s）；不手动套普通 16:9 画幅。
- 迭代：每镜 480p/草稿档 3–5 轮；S1 是全系列模板的"定调镜"，优先把空间映射与水平透视修稳；低清阶段重点查书架生长是否沿真实轮廓、四边接缝与双眼一致。
- 高规格：定稿后同参数原生重渲染；4 镜各出 1 条母版；S1 与 S4 各加 1 条最高档备选（封面候选）；8K/双眼 16K 档仅在点数预算允许时给 S1。
- 点数：开工前本人查价目与余额；失败返还仍记账。

### 4.7 封面构图

- **站内封面（取 S3 或 S1 结尾帧）**：黄铜星盘在画面下方中央（占画面高度约 35–40%），暖金高光为第一视觉点；背景环形书架烛火形成对称引导线，上方尖拱窗冷蓝压住画面；四周保留暗部，主体不贴 180° 边缘。
- **外站竖版封面**：上下/左右分屏——上半真实客厅参考图、下半魔法学院成片帧，中间加"变身"闪切分隔；压 8 字大标题「客厅秒变魔法学院」，字号 ≥ 画面高度 6%，右下角留平台 UI 安全区。

### 4.8 发布文案（本人操作发布）

- **标题（19 字）**：`把我家变成另一个世界01｜魔法学院塔楼`
- **简介**：`第 01 期。拍 3 张我家客厅照片，一句话让出租屋长成英伦魔法学院塔楼：烛火自己亮，星盘慢慢转，窗外有流星。戴上 PICO 用 180° 走进去环顾一圈。你家想变成什么？用同款模板拍 3 张照片试试。`
- **话题标签（5 个）**：`#PICOStory` `#PICOSpacePro` `#把我家变成世界` `#180度沉浸` `#魔法学院`
- 发布页内若有当期官方活动话题，由本人核对后替换第 5 个标签；外站切片另加 `#AI视频` `#出租屋改造` `#VR` 等平台搜索词。

### 4.9 做同款模板

- **模板名**：`把我家变成世界01·魔法学院塔楼`
- **模板说明（可直接填入模板介绍）**：`上传 3 张你自己房间的照片：①横拍全景（手机主摄、镜头与眼同高约 1.5 米、墙线水平）；②核心家具中景（沙发/书架，距镜头 1–2 米）；③窗光与材质特写。模板已内置"真实房间→英伦魔法学院塔楼"的素材绑定、四段式提示词、180° 双目与接缝约束、4 镜镜头表。建议先用 480p 草稿每镜抽 3–5 轮选镜头，再出高规格母版。想换主题时，只替换世界名称、色板与光源词，保留机位与约束块。请确保上传素材与生成内容原创或已授权，AI 内容按平台要求标识。`
- **模板预填内容**：§4.2 主提示词（主题词可一键替换为其他幻想学院变体，但不得填入具体 IP 名）、§2.4 约束块、§4.5 镜头表骨架、推荐时长与档位说明。
- **发布动作（本人）**：作品发布后在作品页选择「拍同款」预填并存为模板；或在 Story Studio 画布把本提示词链保存为工作流模板并发布。

### 4.10 本期风险提示

- **IP / 商标**：严禁出现《哈利·波特》/霍格沃茨及任何具体魔法影视、小说、游戏的名称、校徽、标志性道具与标志性建筑轮廓；提示词与模板只用"英伦魔法学院、塔楼、星盘、漂浮烛火、环形藏书塔"等通用母题；不点名在世导演或工作室风格。
- **肖像 / 隐私**：样片无人物；参考图清理书脊、相框、屏幕与品牌物；若用户在同款中上传含家人的照片，须自行取得肖像授权，未成年人须监护人同意。
- **晕动 / 舒适**：不做沿旋转楼梯的运动镜头、不摇镜；楼梯与旋转只作为画面内静态/缓慢元素；星盘旋转速度慢且居中；发布前本人戴机完整验收。
- **审核**：魔法题材不得加入恐怖、惊悚、宗教仪式化元素或"令人不适"画面；保持温暖治愈基调。

---

## 5. 第 02 期｜深海观景舱（Deep Sea Observation Cabin）

- **期标题**：把我家变成另一个世界02｜深海观景舱
- **30 字简介**：三张房间照锁窗位，一句话把出租屋沉入深海观景舱：鲸群掠过，蓝光漫过墙面。
- **本期卖点**：全系列最"收藏向"的氛围场；鲸群 + 水下光束是壁纸级 180° 独占画面，慢节奏天然适配白噪音/助眠与 PICO TV 情绪向排片。
- **主题色板**：深海蓝 `#0A2A43`、青蓝 `#1E6F8C`、荧光青 `#5FE3D6`、仪表琥珀 `#FFB454`、金属灰 `#8FA3AD`。
- **光线方案**：主光为左前弧形舷窗涌入的冷蓝水下光束，带缓慢移动的焦散纹理；墙面与地板有流动水光；仪器柜暖琥珀仪表灯作小面积点缀；低照度但暗部保留金属与织物细节。

### 5.1 参考图拍摄清单（3 张）

| 图号 | 拍什么 | 角度 / 机位 | 光线 | 改造映射 |
| --- | --- | --- | --- | --- |
| 图 1 | 书房/房间全景：书桌、左前窗、一侧墙面柜体、地板透视 | 横拍主摄 1×；镜头高 1.5 m；机位在书桌后方观众位，书桌在画面下方中央、窗在左前 | 白天窗光为主，色温自然 | 房间 → 深海观测舱；左前窗 → 弧形观景舷窗 |
| 图 2 | 书桌 + 窗中景 | 距书桌 1.2–1.8 m；桌面与窗同框 | 窗光柔和，避免窗外过曝成死白 | 书桌 → 圆形金属控制台 + 蓝色海图光纹；座椅/沙发 → 弧形深灰观景长椅 |
| 图 3 | 墙面柜体 + 桌面材质特写 | 拍书架/柜体木纹或金属感、桌面、窗光光斑 | 保留光源方向 | 右侧柜体 → 金属仪器柜与管道（抽象发光仪表，无文字刻度）；地板 → 防滑金属格栅 + 水光反射 |

### 5.2 主提示词（中文）

```text
【任务】生成一条 180° VR180 双目立体沉浸视频，系列《一句话把我家变成另一个世界》第 02 期：把我上传的真实书房改造成一座安静的"深海观景舱"内部。

【素材绑定】
图1：书房全景横拍照片，唯一空间结构锚点——锁定房间长方形结构、1.5 米眼高机位、左前方窗户、画面下方中央的书桌、右侧墙面柜体与地板透视；成片保留同一机位、透视与窗位。
图2：书桌与窗户中景，锁定书桌、座椅与窗的位置比例；改造后控制台与观景长椅仍在原位。
图3：柜体、桌面与窗光材质特写，锁定左前方主光方向、冷调基调与材质质感。

【一句话概述】
以图1–3 的真实书房为唯一基底，同一机位下，房间在 10 秒内化为深海观景舱：左前窗扩大为带金属铆钉框的巨大弧形舷窗，冷蓝海水与缓慢移动的光束涌入；书桌变为圆形金属控制台，台面浮起抽象蓝色海图光纹；座椅变为面向舷窗的弧形深灰皮面长椅；右侧柜体变为带柔和琥珀仪表灯的金属仪器柜与管道；墙面是深青灰舱壁，地板反射流动水光；窗外一头温和的原创巨型鲸缓慢游过，鱼群随行，水母在远处发光上浮；镜头固定或极缓前推，画面无人物。

【连续时间轴】
0–2 秒：真实书房原样，左前窗自然光，镜头固定。
2–5 秒：墙面化为深青灰金属舱壁，左前窗沿原窗位扩大为弧形舷窗，冷蓝光与水下光束缓慢涌入，地板出现流动水光反射。
5–8 秒：书桌化为圆形金属控制台，蓝色抽象海图光纹在台面缓慢旋转流动（只有光纹，无文字数字）；座椅化为弧形观景长椅；右侧柜体变为仪器柜，琥珀色仪表光点柔和亮起。
8–10 秒：舷窗外一头温和的深灰蓝色原创巨鲸从左向右缓慢游过，尾鳍轻摆，小鱼群随行；远处水母群发出荧光缓慢上浮；水中微粒在光束中漂浮；镜头极缓前推约 0.2 米。

【声音设计】（如平台支持）
低频鲸歌与水流声、舱体轻微低鸣、柔和电子氛围 pad；无对白、无人声；音乐原创或已授权，可作白噪音循环。

【全局约束】
180° VR180 双目立体沉浸格式；眼高约 1.5 米、绝对水平；固定机位为主，仅极缓匀速直线前推；控制台主体距相机 1.2–2 米、位于下方中央安全区；深焦；单一连续无缝 180° 场景，边界无接缝/重复/畸变；左右眼完全一致仅自然双目视差；鲸与水母结构稳定、动作缓慢自然；无文字、无字幕、无水印、无 logo（仪表与海图只用抽象光点光纹）；无闪烁、无快速运动、无摇镜横移旋转；电影级水下光影、蓝青主调加琥珀点缀、暗部有细节、宁静不惊悚。
```

### 5.3 English master prompt

```text
[Task] Generate a 180-degree VR180 stereoscopic immersive video for "One Sentence, My Room Becomes Another World", Episode 02: transform my real study in the uploaded photos into the interior of a quiet deep-sea observation cabin.

[Reference binding]
Image 1: wide horizontal photo of my study, the sole spatial anchor — rectangular room, 1.5 m eye-height camera, front-left window, the desk in the lower center, the wall cabinet on the right and floor perspective. Keep the same camera, perspective and window position.
Image 2: medium shot of the desk and window, locking the positions and proportions of desk, chair and window; the control console and viewing bench stay in place after transformation.
Image 3: close-up of cabinet, desk surface and window light, locking the front-left key-light direction, cool tone and materials.

[One-line premise]
Using images 1–3 as the only base, the study becomes a deep-sea observation cabin in 10 seconds from the same camera: the front-left window expands into a huge curved porthole with a riveted metal frame as cold-blue seawater and slowly moving light shafts pour in; the desk becomes a round metal control console with abstract blue chart-light patterns; the chair becomes a curved dark-grey leather bench facing the porthole; the right cabinet becomes a metal instrument rack with soft amber indicator lights and pipes; walls are deep teal-grey cabin panels and the floor reflects moving caustics. Outside the porthole, a gentle original giant whale swims slowly across with a school of fish, while glowing jellyfish rise in the distance. The camera is locked or pushes extremely slowly; no people.

[Timeline]
0–2s: the real study as-is, natural front-left window light, camera locked.
2–5s: walls become deep teal-grey metal panels; the front-left window expands along its original position into a curved porthole; cold-blue light and underwater shafts flow in; moving water reflections appear on the floor.
5–8s: the desk becomes a round metal console; abstract blue chart light patterns rotate and flow on its surface (light patterns only, no text or numbers); the chair becomes a curved viewing bench; the right cabinet becomes an instrument rack whose amber indicator dots light softly.
8–10s: outside the porthole a gentle original deep blue-grey giant whale swims slowly left to right with a small fish school; glowing jellyfish rise in the distance; particles drift in the light shafts; the camera pushes forward about 0.2 m extremely slowly.

[Audio] (if available)
Low whale song and water flow, a faint cabin hum, soft ambient pad; no dialogue or vocals; original or licensed music suitable for looping as white noise.

[Global constraints]
180-degree VR180 stereoscopic immersive video; eye height about 1.5 m, perfectly level; locked-off with only an extremely slow steady straight push; the console 1.2–2 m away in the lower central safe zone; deep focus; one continuous seamless 180-degree scene with no edge seam, repetition or distortion; perfectly consistent eyes with natural disparity only; stable, natural whale and jellyfish anatomy and slow motion; no text, subtitles, watermark or logo (instruments and charts are abstract light only); no flicker, fast motion, pan, lateral move or rotation; cinematic underwater lighting, blue-teal palette with amber accents, detailed shadows, calm and non-threatening.
```

### 5.4 负面描述

- 固定基线：复用 §2.5。
- 本期追加（中文）：`深海怪物，尖牙，惊悚压迫，黑暗幽闭，快速下潜，镜头随鲸横摇，气泡贴脸，仪表数字乱码，水母触手畸变`
- Episode extras (EN): `sea monsters, fangs, horror or claustrophobic mood, fast diving, camera panning with the whale, bubbles too close to the lens, garbled instrument digits, deformed jellyfish tentacles`

### 5.5 镜头表

| 镜号 | 时长 | 单镜内容要点 | 运镜 | 主体距离 | 视线引导 |
| --- | --- | --- | --- | --- | --- |
| S1 舱室变身 | 6 s | 书房连续化为观景舱：舱壁成型、窗扩为弧形舷窗、蓝光涌入、控制台与长椅就位 | 固定 | 控制台/书桌约 1.5 m | 左前舷窗蓝光先亮 → 光束扫过墙面 → 落回下方中央控制台 |
| S2 鲸群掠窗 | 7 s | 原创温和巨鲸从舷窗外左向右缓慢游过，尾鳍轻摆，鱼群随行；玻璃框与铆钉清晰 | 固定（**不随鲸摇镜**，让鲸在画面内运动） | 舷窗框约 1.5 m；鲸在窗外数米 | 鲸的缓慢横向动线穿过中央窗面，观众视线自然跟随但头部不需转动 |
| S3 海图控制台 | 5 s | 圆形控制台上蓝色抽象海图光纹缓慢流动旋转，琥珀仪表灯呼吸般微亮 | 固定 | 控制台约 1.1–1.3 m | 中央发光光纹为唯一焦点 |
| S4 水母光束 | 6 s | 舷窗深处水母群荧光上浮，顶部光束中微粒漂浮，焦散在舱壁缓慢移动 | 极缓前推 ≤0.2 m | 舷窗 1.5 m；水母在窗外 2–5 m | 水母上浮动线居中；光束从左上引向中央 |

剪辑：硬切为主；S2 鲸过窗后可接 S4 水母，形成"大生命 → 小生命"节奏；总时长约 24 s。

### 5.6 生成参数建议

- 素材：3 张参考图；可加 1 段 CC0/授权的水下光影参考视频（只参考光束与焦散，不参考具体影片画面）。
- 单镜：180° 双目档；S2 用 7 s 给鲸完整游过；其余 5–6 s。
- 迭代：草稿 3–5 轮；重点轮次：①窗位与房间透视保留；②鲸的解剖与运动（鲸体比例、鳍尾自然，不出现多余鳍）；③蓝光不过曝、暗部不死黑；④双目一致性（鲸在两眼中视差自然）。
- 高规格：4 镜各 1 条母版；S2 鲸群帧是封面与外站主切片，加 1 条最高档备选；若做 3 分钟白噪音长版，可用 S2/S4 定稿片段在剪辑中循环 + 空间音频延展（氛围循环点用交叉淡化、不用黑场；注意平台时长与档位）。
- 点数：同 §3.3 预算法；长循环版优先用已生成母版剪辑，不重新生成。

### 5.7 封面构图

- **站内封面（S2 帧）**：弧形舷窗居中占画面约 70%，巨鲸剪影位于窗面中央偏下、占窗面约 1/3，冷蓝光束从左上洒下；下方控制台琥珀光点压角；整体蓝调中一点暖。
- **外站封面**：分屏对比"真实书房窗 → 深海舷窗"，大标题「我家沉进了深海」（7 字）；竖版切片前 3 秒直接放鲸掠窗高光 + 0.5 秒真实房间闪回。

### 5.8 发布文案

- **标题（18 字）**：`把我家变成另一个世界02｜深海观景舱`
- **简介**：`第 02 期。三张书房照片，一句话把房间沉到深海：弧形舷窗外，鲸慢慢游过，水母提着光上浮。没有雨声，只有鲸歌和水流——戴上 PICO，把这间观景舱当成睡前的深海。你家的窗外面想是什么？模板已备好。`
- **话题标签（5 个）**：`#PICOStory` `#PICOSpacePro` `#把我家变成世界` `#180度沉浸` `#深海治愈`

### 5.9 做同款模板

- **模板名**：`把我家变成世界02·深海观景舱`
- **模板说明**：`上传 3 张房间照片（全景透视 / 书桌或核心家具中景 / 窗光材质特写），模板把你的房间变成深海观景舱：弧形舷窗、缓慢游过的原创巨鲸、荧光水母与蓝色海图控制台。已内置 180° 双目一致、水平机位、固定/极缓推镜与防晕动约束。先 480p 草稿选镜头，再出高规格；可把定稿片段循环成白噪音长视频。素材与音乐请确保授权，AI 内容请标识。`
- **模板预填**：§5.2 主提示词、§2.4 约束块、§5.5 镜头表；主题替换提示（深海 → 太空舱/火山口湖等需另行评估舒适与审核）。

### 5.10 本期风险提示

- **IP / 版权**：鲸与水母用原创通用形象，不参考特定纪录片、动画或游戏画面；鲸歌/水流音效使用平台曲库、CC0 或 AI 原创并留存授权记录。
- **审核 / 情绪**：深海题材最容易滑向"深海恐惧、怪物、幽闭、令人不适"——提示词与验收坚持"温和、明亮、被包裹的安全感"，不出现尖牙、怪物、压迫性黑影；这是平台 6 类拒绝原因中"令人不适"的高风险区。
- **晕动**：禁止快速下潜、旋转、随鲸摇镜；鲸的横向运动速度要慢且在画面内；本人戴机验收 ≥3 分钟。
- **肖像**：无人物；参考图避免窗外拍到邻居建筑内的可识别人影。

---

## 6. 第 03 期｜赛博夜市（Cyber Night Market）

- **期标题**：把我家变成另一个世界03｜赛博夜市
- **30 字简介**：三张客厅照定机位，一句话把出租屋变成赛博夜市：霓虹、蒸汽摊与雨夜反光。
- **本期卖点**：五期中视觉刺激最强、最适合短视频前 3 秒钩子；"雨夜 + 霓虹 + 蒸汽小吃"同时命中赛博审美与烟火气，湿地反光是 180° 双目立体感的放大器。
- **主题色板**：深夜蓝黑 `#0B0E1A`、霓虹品红 `#FF2E88`、电光青 `#00E5FF`、紫外紫 `#7B2FFF`、摊灯橙 `#FF9E3D`。
- **光线方案**：多色霓虹点光源但保持方位纪律——左前原窗位是电光青主霓虹，右侧摊档是品红招牌 + 暖橙摊灯；雨后湿地把光源反射到画面下半部，形成双倍引导；所有霓虹"柔和亮起/呼吸"，严禁频闪。

### 6.1 参考图拍摄清单（3 张）

| 图号 | 拍什么 | 角度 / 机位 | 光线 | 改造映射 |
| --- | --- | --- | --- | --- |
| 图 1 | 客厅全景：茶几在中央、左侧窗、右侧可作摊档的墙面/书架、房间纵深 | 横拍主摄 1×；镜头高 1.5 m；机位在房间一端沿纵深方向拍，让透视线指向中央 | 傍晚/白天均可，优先白天结构照；另可补拍 1 张夜间开灯照作光线参考（可选第 4 张） | 房间纵深延展为夜市巷道；墙面向两侧退为摊档立面 |
| 图 2 | 茶几 + 右侧墙面中景 | 距茶几/右墙 1.5 m 左右 | 均匀光 | 茶几 → 蒸汽小吃摊台；右侧书架/墙 → 一排霓虹摊档与货架 |
| 图 3 | 地板材质 + 左前窗/灯具特写 | 拍地板纹理（瓷砖/木地板）与现有灯具位置 | 保留光源方位 | 地板 → 雨后湿地面（反射霓虹）；左前窗位 → 青色霓虹招牌位 |

### 6.2 主提示词（中文）

```text
【任务】生成一条 180° VR180 双目立体沉浸视频，系列《一句话把我家变成另一个世界》第 03 期：把我上传的真实客厅改造成一条热闹但安全的"赛博霓虹夜市"巷道。

【素材绑定】
图1：客厅全景横拍照片，唯一空间结构锚点——锁定房间纵深透视、1.5 米眼高机位、中央茶几、左前方窗位、右侧墙面与地板透视线；改造后巷道沿同一透视向画面深处延展，机位不变。
图2：茶几与右侧墙面中景，锁定摊台与右侧摊档的位置比例。
图3：地板材质与左前窗/灯具特写，锁定主光方位（左前）与材质。

【一句话概述】
以图1–3 的真实客厅为唯一基底，同一机位下，客厅在 10 秒内化为雨夜赛博夜市：两侧墙面退为霓虹摊档立面，左前窗位变成一块电光青色的图形霓虹招牌（碗与箭头图形，不含文字），右侧书架位变成蒸汽升腾的小吃摊，铜锅与暖橙摊灯清晰；茶几化为摊台；地面变成雨后湿地，倒映品红、青、紫霓虹；细雨缓慢落下，远处有模糊的撑伞人影与灯笼（背影、虚化、不可辨认）；镜头固定或沿巷道中线极缓匀速前推，不横移不摇镜；画面无清晰人物正脸、无真实品牌。

【连续时间轴】
0–2 秒：真实客厅原样，镜头固定。
2–5 秒：两侧墙面沿透视退为夜市摊档立面，霓虹招牌沿巷道纵深逐块柔和亮起（无频闪），颜色以品红、电光青、紫外紫为主；地面变为湿面并开始反射霓虹。
5–8 秒：右侧摊档蒸汽从铜锅缓缓升腾，暖橙摊灯照亮摊台与一碗热气腾腾的面（食物特写、无人物手部）；茶几化为摊台；细雨在灯光中缓慢落下。
8–10 秒：镜头沿巷道中线极缓前推约 0.3 米；湿地面霓虹倒影随雨纹轻微晃动；远处模糊伞影与灯笼缓慢移动，一只造型简洁的原创橘色机械猫蹲在摊边、尾巴轻摆；画面收在巷道纵深的霓虹光晕中。

【声音设计】（如平台支持）
雨夜环境声：细雨、远处夜市人声（模糊不可辨词句）、蒸汽嘶嘶、轻微霓虹电流声、低频城市氛围；无清晰对白、无歌词；音乐原创或已授权。

【全局约束】
180° VR180 双目立体沉浸格式；眼高约 1.5 米、绝对水平；固定或沿中线极缓匀速直线前推，禁止横移、摇镜、旋转；摊台主体距相机 1.2–2 米、位于中央安全区；深焦；单一连续无缝 180° 场景，边界无接缝/重复/畸变；左右眼完全一致仅自然双目视差；霓虹与灯光稳定不闪烁；招牌以图形为主，不出现可读文字、品牌名、二维码、电话号码；机械猫结构稳定、动作简单；无字幕水印 logo；电影级赛博霓虹光影、高饱和但不过曝、湿地反射自然、热闹而不杂乱。
```

### 6.3 English master prompt

```text
[Task] Generate a 180-degree VR180 stereoscopic immersive video for "One Sentence, My Room Becomes Another World", Episode 03: transform my real living room in the uploaded photos into a lively but safe cyber-neon night-market alley.

[Reference binding]
Image 1: wide horizontal photo of my living room, the sole spatial anchor — the room's depth perspective, 1.5 m eye-height camera, central coffee table, front-left window position, right wall and floor lines. The alley extends along the same perspective into depth with the camera unchanged.
Image 2: medium shot of the coffee table and right wall, locking the positions and proportions of the stall counter and right-side stalls.
Image 3: close-up of floor material and the front-left window/lamp, locking the front-left key-light direction and materials.

[One-line premise]
Using images 1–3 as the only base, the living room becomes a rainy cyber-neon night market in 10 seconds from the same camera: both walls recede into neon stall facades; the front-left window becomes an electric-cyan graphic neon sign (a bowl and arrow pictogram, no text); the right bookshelf becomes a steaming food stall with a copper pot and warm-orange lamp; the coffee table becomes the stall counter; the floor becomes rain-wet and reflects magenta, cyan and violet neon; light rain falls slowly; distant blurred umbrella silhouettes and lanterns move in the background (back views, out of focus, unrecognizable). The camera is locked or pushes extremely slowly along the alley centerline — no lateral move, no pan. No clear human faces, no real brands.

[Timeline]
0–2s: the real living room as-is, camera locked.
2–5s: both walls recede along the perspective into stall facades; neon signs light up softly one by one along the alley depth (no flicker) in magenta, electric cyan and ultraviolet; the floor becomes wet and begins reflecting neon.
5–8s: steam rises slowly from a copper pot at the right stall; a warm-orange lamp lights the counter and a steaming bowl of noodles (food close-up, no hands or people); the coffee table becomes the counter; light rain falls slowly through the light.
8–10s: the camera pushes forward about 0.3 m along the centerline; neon reflections on the wet floor shimmer with rain ripples; blurred umbrella shapes and lanterns move slowly in the distance; a simple original orange robotic cat sits by the stall with its tail swaying gently; the shot ends in the neon glow at the alley's depth.

[Audio] (if available)
Rainy night ambience: light rain, distant indistinct market chatter with no intelligible words, steam hiss, faint neon hum, low city bed; no clear dialogue or lyrics; original or licensed music.

[Global constraints]
180-degree VR180 stereoscopic immersive video; eye height about 1.5 m, perfectly level; locked-off or an extremely slow steady straight push along the centerline; no lateral move, pan or rotation; the stall counter 1.2–2 m away in the central safe zone; deep focus; one continuous seamless 180-degree scene with no edge seam, repetition or distortion; perfectly consistent eyes with natural disparity only; stable non-flickering neon; signs are pictograms only — no readable text, brand names, QR codes or phone numbers; the robotic cat has stable anatomy and simple motion; no subtitles, watermark or logo; cinematic cyber-neon lighting, saturated but not clipped, natural wet-floor reflections, busy but orderly.
```

### 6.4 负面描述

- 固定基线：复用 §2.5。
- 本期追加（中文）：`真实品牌招牌，可读中文乱码，二维码，电话号码，霓虹频闪，强光爆闪，快速横移，镜头摇晃，拥挤人群正脸，机械猫多肢畸形，雨水贴镜头`
- Episode extras (EN): `real brand signs, garbled readable Chinese characters, QR codes, phone numbers, flickering neon, strobing lights, fast lateral motion, shaky camera, clear crowd faces, deformed robotic cat limbs, rain on the lens`

### 6.5 镜头表

| 镜号 | 时长 | 单镜内容要点 | 运镜 | 主体距离 | 视线引导 |
| --- | --- | --- | --- | --- | --- |
| S1 夜市变身 | 6 s | 客厅沿透视化为夜市巷道：摊档立面退开、霓虹逐块亮起、湿地反射成型 | 固定 | 摊台/茶几约 1.5–2 m | 霓虹点亮顺序沿巷道透视线由近及远，视线被引向中央深处 |
| S2 蒸汽面摊 | 6 s | 右侧摊档铜锅蒸汽升腾，暖橙灯下一碗热面，蒸汽在逆光中可见；无人物手部 | 极缓前推 ≤0.2 m | 面碗/摊台约 1.2–1.5 m | 蒸汽上升动线 + 暖光焦点在画面中央偏下 |
| S3 图形霓虹 | 5 s | 左前电光青图形霓虹招牌（碗+箭头）缓慢呼吸发光，雨丝在招牌前 1 m 外落下 | 固定、水平不仰拍 | 招牌/窗位约 1.5 m | 图形居中；青色与品红对撞锁定中央 |
| S4 雨巷纵深 | 7 s | 沿巷道中线看雨巷：湿地霓虹倒影、远处灯笼与模糊伞影缓移、橘色机械猫尾巴轻摆 | 沿中线极缓匀速前推 ≤0.3 m | 前景摊边约 1.2 m；巷道深处不限 | 地面倒影透视线汇聚于中央远处光晕 |

剪辑：硬切；S2→S3 用"暖摊 → 冷霓虹"的色彩对切制造节奏；总时长约 24 s。

### 6.6 生成参数建议

- 素材：3 张参考图；如补拍夜间灯光参考照可作图 4（只参考灯光氛围）。
- 单镜：180° 双目档；S4 用 7 s 承载纵深运动；其余 5–6 s。
- 迭代：草稿 4–5 轮（本期故障点最多）：①文字/招牌乱码——坚持图形招牌，若模型仍生成乱码，把招牌改为纯几何光带；②霓虹频闪——提示词加"steady glow, no flicker"并在草稿逐帧检查；③湿地反射与双目一致（反射在左右眼中应符合视差，不能是复制贴图）；④机械猫解剖，失败两次即删掉该元素。
- 高规格：4 镜母版；S1 与 S4 出最高档备选（封面与主切片来源）；赛博高饱和画面注意高规格档的色彩与高光保留。
- 点数：本期草稿轮次预算高于其他期，提前在点数表中预留。

### 6.7 封面构图

- **站内封面（S4 或 S1 帧）**：巷道透视中线居中，中央上方一块品红/青色霓虹图形为视觉焦点，湿地面倒影占画面下 1/3，两侧摊档形成框景；最亮处不超过画面面积 15%，避免缩略图糊成光团。
- **外站封面**：分屏"白天真实客厅 → 雨夜赛博夜市"，大标题「出租屋秒变赛博夜市」（9 字，可缩为「我家变赛博夜市」7 字）；竖版切片前 3 秒用霓虹点亮 + 蒸汽的连续变身。

### 6.8 发布文案

- **标题（17 字）**：`把我家变成另一个世界03｜赛博夜市`
- **简介**：`第 03 期。三张客厅照片，一句话把出租屋变成雨夜赛博夜市：霓虹逐块亮起，铜锅冒着蒸汽，地面把整条街的光都倒映出来。没有一个真实品牌，招牌全是原创图形。戴上 PICO 沿巷子慢慢走——记得别让镜头摇太快。你家楼下最想出现什么摊？`
- **话题标签（5 个）**：`#PICOStory` `#PICOSpacePro` `#把我家变成世界` `#180度沉浸` `#赛博夜市`

### 6.9 做同款模板

- **模板名**：`把我家变成世界03·赛博夜市`
- **模板说明**：`上传 3 张房间照片（全景透视 / 茶几或核心家具中景 / 地板与灯光材质），模板把你的房间变成雨夜赛博霓虹夜市：图形霓虹招牌、蒸汽小吃摊、湿地反光与缓慢雨丝。已内置防文字乱码（招牌只用图形）、防频闪、防晕动（固定/中线缓推、不摇不横移）与双目一致约束。先低清草稿多轮抽卡，再出高规格。请勿在提示词中填入真实品牌或 IP 名；AI 内容请标识。`
- **模板预填**：§6.2 主提示词、§2.4 约束块、§6.5 镜头表、对症负面词。

### 6.10 本期风险提示

- **IP / 商标**：不使用《赛博朋克 2077》《攻壳机动队》《银翼杀手》等任何影视游戏名称、标志性视觉与角色；不出现真实连锁品牌、招牌文字、logo、二维码、手机号；"赛博夜市"是通用风格词。
- **内容安全**：夜市题材不得出现酗酒、斗殴、低俗、惊悚元素；人群只用虚化背影；食物画面正常卫生。
- **晕动 / 光敏**：霓虹与灯光严禁频闪（光敏与晕动双重风险）；雨巷推进严格沿中线匀速；本人验收时如感到光刺激立即降低高光或重生成。
- **肖像 / 隐私**：参考图与生成画面不出现可识别人脸；外发切片中的真实房间画面注意遮挡窗外与室内隐私信息。

---

## 7. 第 04 期｜云上茶室（Cloud Tea House）

- **期标题**：把我家变成另一个世界04｜云上茶室
- **30 字简介**：三张窗边照借天光，一句话把小屋变成云上茶室：云海翻涌，茶烟轻扬。
- **本期卖点**：系列中最"国风 + 治愈 + 高收藏"的一期；公有领域山水茶母题零版权风险，高明度晨光画面在 feed 与 PICO TV 情绪片单中辨识度高，适合做呼吸/冥想联动。
- **主题色板**：宣纸米白 `#F2EADB`、原木棕 `#B08968`、深木 `#8C6A4F`、青瓷绿 `#7FA99B`、晨光金 `#E9C46A`。
- **光线方案**：清晨低角度暖金阳光从前方/左前落地窗斜入，茶烟与浮尘中可见柔和光束（丁达尔）；云海反射提供大面积柔和补光；整体高明度、低对比、阴影柔和。

### 7.1 参考图拍摄清单（3 张）

| 图号 | 拍什么 | 角度 / 机位 | 光线 | 改造映射 |
| --- | --- | --- | --- | --- |
| 图 1 | 窗边小房间/阳台全景：窗/落地窗、中央小桌、一侧木架、墙面 | 横拍主摄 1×；镜头高 1.5 m；机位在房间内侧面向窗，窗在画面前方偏左 | 清晨或上午顺光/侧光拍摄，避免正午硬光；可拉薄纱帘柔化 | 房间 → 悬浮云海之上的中式茶室；窗 → 大开间落地窗/月洞式框景 |
| 图 2 | 小桌 + 窗边中景 | 距小桌 1.2–1.5 m；桌面与窗同框 | 柔和窗光 | 小桌 → 原木茶桌（茶壶、两只茶杯）；坐具 → 素色亚麻长榻/蒲团 |
| 图 3 | 木架/墙面 + 茶具或织物材质特写 | 拍木质格栅、宣纸感墙面、青瓷/织物纹理 | 保留柔光方向 | 一侧架子 → 博古架（青瓷、卷轴、小松盆栽）；墙面 → 原木格栅 |

### 7.2 主提示词（中文）

```text
【任务】生成一条 180° VR180 双目立体沉浸视频，系列《一句话把我家变成另一个世界》第 04 期：把我上传的窗边小房间改造成一座悬浮在云海之上的原创中式"云上茶室"。

【素材绑定】
图1：窗边房间全景横拍照片，唯一空间结构锚点——锁定房间结构、1.5 米眼高机位、前方偏左的大窗、中央小桌、一侧木架与墙面透视；成片保留同一机位与窗位。
图2：小桌与窗中景，锁定桌与坐具位置比例；改造后茶桌与长榻仍在原位。
图3：木架、墙面与织物/青瓷材质特写，锁定柔和主光方向与原木、宣纸、青瓷质感。

【一句话概述】
以图1–3 的真实房间为唯一基底，同一机位下，小房间在 10 秒内化为云上茶室：窗户化为整面大开间，外面是清晨金色云海缓慢翻涌，远处几座青绿浮山与一行远景飞鸟；墙面变为原木格栅与宣纸质感，一侧架子变为博古架，陈列青瓷茶壶、空白卷轴与小松盆栽；中央小桌变为原木茶桌，桌上一把紫砂壶与两只青瓷杯，茶烟袅袅上升，茶汤微漾；素色亚麻长榻在桌侧；暖金晨光斜入，茶烟中可见柔和光束；镜头固定或极缓前推，全程无人物、无文字。

【连续时间轴】
0–2 秒：真实窗边房间原样，柔和晨光，镜头固定。
2–5 秒：墙面化为原木格栅，窗户沿原窗位化为大开间，金色云海与晨光涌入，云浪缓慢翻涌。
5–8 秒：小桌化为原木茶桌，紫砂壶与两只青瓷杯成型，茶烟缓缓上升；一侧木架化为博古架，青瓷、空白卷轴与小盆栽依次清晰；亚麻长榻就位。
8–10 秒：窗外云海翻涌，远处青绿浮山显现，一行小鸟以远景 V 字缓慢飞过；茶烟在光束中上升，一片柔和光影扫过博古架；镜头极缓前推约 0.2 米。

【声音设计】（如平台支持）
古琴/箫的极简旋律（公版传统曲调或原创）、远处鸟鸣、微风与云气声、茶水轻响；无对白、无人声；音乐须为公版演奏、CC0 或已授权。

【全局约束】
180° VR180 双目立体沉浸格式；眼高约 1.5 米、绝对水平；固定或极缓匀速直线前推；茶桌主体距相机 1.1–1.5 米、位于画面下方中央安全区；深焦；单一连续无缝 180° 场景，边界无接缝/重复/畸变；左右眼完全一致仅自然双目视差；茶具、植物结构稳定自然；无文字（卷轴留白或纯山水）、无字幕、无水印、无 logo；无闪烁、无快速运动、无摇镜横移旋转；东方美学、宣纸米白与原木暖棕为主、青瓷绿与晨光金点缀、高明度柔和、呼吸感强。
```

### 7.3 English master prompt

```text
[Task] Generate a 180-degree VR180 stereoscopic immersive video for "One Sentence, My Room Becomes Another World", Episode 04: transform my small room by the window in the uploaded photos into an original Chinese-style "Cloud Tea House" floating above a sea of clouds.

[Reference binding]
Image 1: wide horizontal photo of the window-side room, the sole spatial anchor — room structure, 1.5 m eye-height camera, the large window front-left/center, the small central table, the side wooden shelf and wall perspective. Keep the same camera and window position.
Image 2: medium shot of the small table and window, locking table and seating positions; the tea table and linen bench stay in place.
Image 3: close-up of the wooden shelf, walls and fabric/celadon textures, locking the soft key-light direction and wood, rice-paper and celadon materials.

[One-line premise]
Using images 1–3 as the only base, the small room becomes a cloud tea house in 10 seconds from the same camera: the window becomes a full open frontage onto a golden morning sea of clouds slowly rolling, with distant blue-green floating mountains and a line of tiny birds; walls become wooden lattice and rice-paper texture; the side shelf becomes a display rack with a celadon teapot, blank scrolls and a small pine bonsai; the central table becomes a raw-wood tea table with a zisha teapot and two celadon cups, steam rising gently and tea surface shimmering; a plain linen bench sits beside it. Warm golden morning light slants in with soft visible beams through the tea steam. The camera is locked or pushes extremely slowly; no people and no text.

[Timeline]
0–2s: the real window-side room as-is in soft morning light, camera locked.
2–5s: walls become wooden lattice; the window expands along its position into an open frontage; golden cloud sea and morning light pour in; cloud waves roll slowly.
5–8s: the small table becomes a raw-wood tea table; a zisha teapot and two celadon cups form with rising steam; the side shelf becomes a display rack where celadon ware, blank scrolls and a small bonsai become clear in turn; the linen bench appears.
8–10s: outside, the cloud sea rolls, distant blue-green floating mountains appear, a small flock of birds crosses in a distant V formation; tea steam rises in the light beam and a soft shadow sweeps the display rack; the camera pushes forward about 0.2 m extremely slowly.

[Audio] (if available)
Minimal guqin/xiao melody (public-domain traditional tune or original), distant birds, soft wind and cloud ambience, faint tea sounds; no dialogue or vocals; music must be public-domain performance, CC0 or licensed.

[Global constraints]
180-degree VR180 stereoscopic immersive video; eye height about 1.5 m, perfectly level; locked-off or extremely slow steady straight push; the tea table 1.1–1.5 m away in the lower central safe zone; deep focus; one continuous seamless 180-degree scene with no edge seam, repetition or distortion; perfectly consistent eyes with natural disparity only; stable natural teaware and plants; no text (scrolls blank or pure landscape), no subtitles, watermark or logo; no flicker, fast motion, pan, lateral move or rotation; Eastern aesthetic, rice-paper white and warm wood brown dominant with celadon green and morning gold accents, high-key soft light, strong breathing calm.
```

### 7.4 负面描述

- 固定基线：复用 §2.5。
- 本期追加（中文）：`卷轴上的乱码书法，现代塑料物品，空调电线，人物手部，倒茶动作畸变，飞鸟畸形，云海快速翻涌，镜头摇移，高饱和艳色，日式神社元素混淆`
- Episode extras (EN): `garbled calligraphy on scrolls, modern plastic objects, air-conditioner wires, human hands, deformed pouring motion, malformed birds, fast churning clouds, camera pan, oversaturated colors, mixed Japanese shrine elements`

### 7.5 镜头表

| 镜号 | 时长 | 单镜内容要点 | 运镜 | 主体距离 | 视线引导 |
| --- | --- | --- | --- | --- | --- |
| S1 茶室变身 | 6 s | 窗边小屋化为云上茶室：木格栅墙、大开间云海晨光、茶桌茶具与博古架依次成型 | 固定 | 茶桌约 1.5 m（下方中央） | 晨光光束从窗位斜入 → 茶烟上升动线 → 中央茶具 |
| S2 茶烟特写 | 5 s | 紫砂壶与两只青瓷杯静置于原木桌，茶烟袅袅、茶汤微漾；不出现手与倒茶动作 | 固定 | 茶具约 1.1–1.2 m | 茶烟上升至画面中央；青瓷高光为焦点 |
| S3 云海浮山 | 7 s | 窗外金色云海缓慢翻涌，青绿浮山层叠，远景飞鸟 V 字缓慢横过；前中后三层纵深 | 极缓前推 ≤0.2 m | 窗框 1.5 m；云海远景 | 云海层次引导至远方中央金光；飞鸟动线在上方 1/3 |
| S4 博古架 | 5 s | 木格博古架上青瓷壶、留白卷轴、小松盆栽；一道柔和光影缓慢扫过格架 | 固定 | 架上器物约 1.3 m | 格架重复韵律 + 中央青瓷壶 |

剪辑：硬切；S2 与 S3 可做一次 1 秒交叉淡化（茶烟 → 云海，烟与云视觉同构）；总时长约 23 s。

### 7.6 生成参数建议

- 素材：3 张参考图；音乐/音效在剪辑阶段另配（优先平台曲库国风纯音乐或 CC0 古琴）。
- 单镜：180° 双目档；S3 用 7 s 让云海运动充分但缓慢；S2/S4 用 5 s。
- 迭代：草稿 3–4 轮；重点：①高明度画面不过曝、云海保留层次；②茶烟形态自然（避免变成烟雾怪物/乱形）；③卷轴保持空白或纯山水，杜绝乱码书法；④国风元素准确（中式木格、紫砂壶、青瓷，不混入日式鸟居/神社）。
- 高规格：4 镜母版；S3 云海帧是封面与收藏向主帧，出最高档备选；可另剪 60–90 秒"茶室呼吸版"（S2/S3/S4 循环 + 呼吸引导字幕，字幕在剪辑期后期添加、不烧进生成画面）用于睡前场景；与《云息 Cloudbreath》类呼吸应用的互相导流仅在该应用于 Vibe Lab 真实在架后按统一闸门执行（见 `cloud-whale.md` §5.2 条件项），当前文案只做泛呼吸引导。
- 点数：氛围镜头运动少、成功率高，草稿轮次可少于 03 期。

### 7.7 封面构图

- **站内封面（S3 或 S2）**：若用 S3——云海占画面约 2/3，云海线在画面上 1/3，下方中央茶桌与茶烟占下 1/3，金色晨光在远方中央；若用 S2——茶具居中、茶烟引向画面上方留白。优先 S3 的奇观感做 feed 封面，S2 做合集内封面备选。
- **外站封面**：分屏"真实窗边小屋 → 云上茶室"，大标题「我家开在云上面」（7 字）；小红书封面可加小字"3 张照片 AI 改造"。

### 7.8 发布文案

- **标题（17 字）**：`把我家变成另一个世界04｜云上茶室`
- **简介**：`第 04 期。三张窗边照片，一句话把小房间变成云海之上的茶室：晨光把茶烟照成金色，云在窗外慢慢翻，远处有山和鸟。没有台词，只有古琴、风和茶水声——适合戴上 PICO 深呼吸一分钟。你家最安静的角落是哪里？`
- **话题标签（5 个）**：`#PICOStory` `#PICOSpacePro` `#把我家变成世界` `#180度沉浸` `#云上茶室`

### 7.9 做同款模板

- **模板名**：`把我家变成世界04·云上茶室`
- **模板说明**：`上传 3 张房间照片（窗边全景 / 小桌中景 / 木架与材质特写），模板把你的房间变成云海之上的中式茶室：原木茶桌、青瓷茶具、茶烟、金色云海与青绿浮山。已内置水平机位、极缓运镜、双目一致与无文字约束；卷轴默认留白以防乱码。先 480p 草稿选镜头再出高规格；可循环成呼吸/白噪音长版。国风母题公有领域，音乐请用公版/CC0/授权；AI 内容请标识。`
- **模板预填**：§7.2 主提示词、§2.4 约束块、§7.5 镜头表。

### 7.10 本期风险提示

- **IP / 文化**：山水、茶、云、古琴为公有领域文化母题；不点名任何国风游戏/动画/导演风格（如具体游戏美术风格词不写入提示词）；传统曲调录音需确认演奏版本授权（公版曲目仍可能有录音版权）。
- **内容安全**：避免宗教化/迷信化表达（不出现法器、仪式、神像）；保持世俗、清雅、放松。
- **晕动**：云海翻涌速度要慢、镜头不随云移动；高明度画面注意不要全白过曝导致头显内刺眼。
- **肖像**：无人物；若做亲子同款，儿童画面与声音须监护人授权。

---

## 8. 第 05 期｜雪夜木屋（Snow Night Cabin）

- **期标题**：把我家变成另一个世界05｜雪夜木屋
- **30 字简介**：三张卧室照留暖灯，一句话把出租屋变成雪夜木屋：窗外大雪，壁炉火光映着木墙。
- **本期卖点**：收官期 + 季节档（12 月发布正逢冬季与年末），冷暖对比的"安全屋"情绪是全球通用的高收藏/高复访母题；与 02/04 共同构成系列的"睡前氛围三件套"，便于做合集与循环长版。
- **主题色板**：深木棕 `#4A2F1D`、原木 `#7A5230`、壁炉橙 `#FF7A29`、暖金 `#FFB347`、羊毛米 `#E8DCC8`、雪夜蓝 `#1B2A41`。
- **光线方案**：双光源冷暖平衡——中央偏右石壁壁炉的暖橙火光为主光（柔和跳动、不频闪、亮度稳定），左前木窗透入冷蓝雪光为补光；木墙与毛毯吸收暖光，雪地反射冷光；整体暗调温馨，暗部保留木纹。

### 8.1 参考图拍摄清单（3 张）

| 图号 | 拍什么 | 角度 / 机位 | 光线 | 改造映射 |
| --- | --- | --- | --- | --- |
| 图 1 | 卧室/客厅暖灯角全景：将作为壁炉的墙面、左前窗、沙发/床尾、地板 | 横拍主摄 1×；镜头高 1.5 m；机位让"壁炉墙"落在画面中央偏右安全区、窗在左前 | 傍晚拍结构 + 可开一盏暖灯作光线参考；避免强闪光灯 | 房间 → 原木雪夜小屋；指定墙面 → 石壁壁炉；窗 → 木框雪窗 |
| 图 2 | 沙发/床尾 + 壁炉墙中景 | 距核心角 1.5–1.8 m | 暖灯 + 窗光混合时记录真实光比 | 沙发 → 披羊毛毯的布艺沙发；原柜体/书架位 → 木柴架与原木柜、煤油灯 |
| 图 3 | 木质墙面/地板 + 暖灯材质特写 | 拍木纹、织物、灯光在木面上的反射 | 保留暖光方位 | 木墙 → 圆木/原木墙板；茶几 → 矮木桌（热可可与书） |

### 8.2 主提示词（中文）

```text
【任务】生成一条 180° VR180 双目立体沉浸视频，系列《一句话把我家变成另一个世界》第 05 期（收官冬季篇）：把我上传的真实房间暖灯角改造成一座大雪之夜的原木小屋。

【素材绑定】
图1：房间暖灯角全景横拍照片，唯一空间结构锚点——锁定房间结构、1.5 米眼高机位、中央偏右的墙面（将变为壁炉）、左前方窗户、沙发与地板透视；成片保留同一机位与透视。
图2：沙发与壁炉墙中景，锁定沙发与墙面位置比例；改造后毛毯沙发与石壁壁炉仍在原位。
图3：木墙、地板与暖灯材质特写，锁定暖光方位与木纹、织物质感。

【一句话概述】
以图1–3 的真实房间为唯一基底，同一机位下，房间在 10 秒内化为雪夜原木小屋：墙面变为厚实圆木墙与木梁（镜头保持水平，不仰拍梁），中央偏右的墙化为石壁壁炉，橙红火焰缓慢跳动、少量火星上升，壁炉台上摆着模糊不可辨的旧相框与小物件；左前窗变为厚木框窗，窗外大雪缓慢飘落，远处雪松与一盏暖黄窗灯；沙发披上羊毛毯与针织靠垫；一侧柜体变为木柴架与原木柜，上置一盏暖光煤油灯；中央矮木桌上放两杯冒热气的热可可与一本翻开的书（书页无清晰文字）；镜头固定或极缓前推，画面无人物。

【连续时间轴】
0–2 秒：真实房间暖灯角原样，镜头固定。
2–5 秒：墙面化为原木墙板，中央偏右石壁壁炉成型，火焰点燃并柔和跳动（亮度稳定不频闪），暖光漫过木墙；左前窗化为木框窗，窗外开始落雪。
5–8 秒：沙发披上羊毛毯与针织靠垫；柜体变为木柴架，煤油灯暖光亮起；矮木桌上两杯热可可冒起热气，翻开的书页微微卷曲。
8–10 秒：窗外大雪在冷蓝光中缓慢飘落，远处雪松与一盏暖窗灯显现；壁炉少量火星缓慢上升；镜头极缓前推约 0.2 米，最终画面在壁炉暖光与窗雪冷蓝的平衡中停住。

【声音设计】（如平台支持）
柴火噼啪、窗外风雪低频、壁炉与木屋的安静氛围、极轻的冬日钢琴/弦乐（原创或授权）；无对白、无人声、无歌词。

【全局约束】
180° VR180 双目立体沉浸格式；眼高约 1.5 米、绝对水平；固定或极缓匀速直线前推；壁炉与矮桌主体距相机 1.2–2 米、位于中央安全区；深焦；单一连续无缝 180° 场景，边界无接缝/重复/畸变；左右眼完全一致仅自然双目视差；火焰、雪花、蒸汽运动缓慢自然且无频闪；相框与书页不出现可辨认人脸或文字；无字幕、水印、logo；无快速运动、摇镜、横移、旋转；电影级冷暖对比、木质感温暖、暗部有细节、安全治愈。
```

### 8.3 English master prompt

```text
[Task] Generate a 180-degree VR180 stereoscopic immersive video for "One Sentence, My Room Becomes Another World", Episode 05 (winter finale): transform the warm-lit corner of my real room in the uploaded photos into a log cabin on a snowy night.

[Reference binding]
Image 1: wide horizontal photo of the warm-lit room corner, the sole spatial anchor — room structure, 1.5 m eye-height camera, the wall center-right (to become the fireplace), the front-left window, sofa and floor perspective. Keep the same camera and perspective.
Image 2: medium shot of the sofa and fireplace wall, locking sofa and wall positions; the wool-blanket sofa and stone fireplace stay in place.
Image 3: close-up of wooden walls, floor and warm lamp materials, locking the warm-light direction and wood-grain and fabric textures.

[One-line premise]
Using images 1–3 as the only base, the room becomes a log cabin on a snowy night in 10 seconds from the same camera: walls become thick log walls with wooden beams (camera stays level, no upward tilt at beams); the center-right wall becomes a stone fireplace with slowly dancing orange-red flames and a few rising sparks; the mantel holds blurred, unrecognizable old photo frames and small objects; the front-left window becomes a thick wood-frame window with slow falling snow, distant snow-laden pines and one warm yellow window light; the sofa gets a wool blanket and knit cushions; the side cabinet becomes a firewood rack and log cabinet with a warm kerosene lamp; the low wooden table holds two steaming mugs of hot cocoa and an open book with no readable text. The camera is locked or pushes extremely slowly; no people.

[Timeline]
0–2s: the real warm-lit room corner as-is, camera locked.
2–5s: walls become log panels; the center-right stone fireplace forms and its fire lights with soft steady dancing (no flicker); warm light spreads over the wood; the front-left window becomes a wood-frame window and snow begins to fall outside.
5–8s: the sofa receives a wool blanket and knit cushions; the cabinet becomes a firewood rack and the kerosene lamp glows; two mugs of hot cocoa on the low table rise with steam; the open book pages curl slightly.
8–10s: outside the window snow falls slowly in cold blue light; distant snow pines and one warm window lamp appear; a few fireplace sparks rise slowly; the camera pushes forward about 0.2 m and settles on the balanced warm fireplace glow and cold blue snow window.

[Audio] (if available)
Crackling firewood, low wind and snow outside, quiet cabin ambience, a very faint winter piano/strings piece (original or licensed); no dialogue, vocals or lyrics.

[Global constraints]
180-degree VR180 stereoscopic immersive video; eye height about 1.5 m, perfectly level; locked-off or extremely slow steady straight push; fireplace and low table 1.2–2 m away in the central safe zone; deep focus; one continuous seamless 180-degree scene with no edge seam, repetition or distortion; perfectly consistent eyes with natural disparity only; flames, snow and steam move slowly and naturally without flicker; photo frames and book pages show no recognizable faces or text; no subtitles, watermark or logo; no fast motion, pan, lateral move or rotation; cinematic warm-cool contrast, rich wood texture, detailed shadows, safe and healing.
```

### 8.4 负面描述

- 固定基线：复用 §2.5。
- 本期追加（中文）：`火焰频闪，火光爆闪，过亮壁炉，可识别人脸照片，书页乱码，雪花贴镜头，快速暴风雪，镜头摇移，圣诞特定影视角色，宗教符号，现代电器穿帮`
- Episode extras (EN): `flickering flames, strobing fire, overexposed fireplace, recognizable faces in photo frames, garbled book text, snow on the lens, fast blizzard, camera pan, specific Christmas movie characters, religious symbols, modern appliances anachronism`

### 8.5 镜头表

| 镜号 | 时长 | 单镜内容要点 | 运镜 | 主体距离 | 视线引导 |
| --- | --- | --- | --- | --- | --- |
| S1 木屋变身 | 6 s | 暖灯房间连续化为雪夜木屋：原木墙、石壁壁炉点燃、木窗落雪、毛毯沙发就位 | 固定 | 壁炉约 1.5–2 m（中央偏右安全区） | 壁炉点燃的暖光为第一锚点 → 左前冷蓝窗光平衡 → 中央沙发/矮桌 |
| S2 壁炉特写 | 6 s | 石壁壁炉火焰缓慢跳动、木柴、少量火星上升；壁炉台相框模糊不可辨 | 固定 | 火焰/壁炉约 1.5 m（不凑近） | 火焰中心居中偏右；火星上升动线 |
| S3 雪窗 | 6 s | 厚木窗外大雪缓慢飘落、雪松与远处一盏暖窗灯；雪花有前后层次 | 极缓前推 ≤0.2 m | 窗框约 1.5 m；雪在窗外 1–3 m 分层 | 窗框框景 → 远处暖灯点（冷色中的暖色锚点） |
| S4 热可可与书 | 6 s | 矮木桌上两杯热可可冒热气，翻开的书书页微卷无文字，羊毛毯边缘入画前景 | 固定 | 桌面主体约 1.1–1.3 m | 杯口热气上升至画面中央；暖金反光引导 |

剪辑：硬切；S2 壁炉 → S4 可可可做"火 → 热饮"的暖调衔接；总时长约 24 s。

### 8.6 生成参数建议

- 素材：3 张参考图；冬季氛围可在剪辑时配柴火/风雪音效与授权钢琴。
- 单镜：180° 双目档；4 镜均 6 s；火焰镜头注意生成档位对动态闪烁的抑制，草稿逐帧检查。
- 迭代：草稿 3–5 轮；重点：①火焰"跳动但不频闪"（若闪烁严重，提示词改为 steady gentle fire glow with slow movement 并降低火焰运动描述）；②冷暖光平衡（壁炉不把整墙烧过曝、雪窗不死蓝）；③相框/书页无脸无字；④雪花层次与双目视差。
- 高规格：4 镜母版；S1 变身全景与 S2 壁炉各出最高档备选；可剪 3–5 分钟"雪夜木屋陪睡版"（S2/S3/S4 循环 + 柴火白噪音），作为系列收官的收藏型长内容，并在简介引导关注系列合集。
- 点数：收官期建议把五期数据最好的主题镜头经验回灌，优先保证 S1 一次定稿率。

### 8.7 封面构图

- **站内封面（S1 或 S2）**：壁炉在中央偏右、火焰为最亮暖焦点（占画面约 15% 面积），左侧木窗冷蓝雪光形成平衡，前景矮桌热可可与毛毯增加层次；整体暗调但木墙纹理可辨。
- **外站封面**：分屏"真实暖灯房间 → 雪夜木屋"，大标题「我家变成雪夜木屋」（8 字）；发布时点临近年末，可加"冬天最想住的房间"类文案，但标题不用"最"字极限词。

### 8.8 发布文案

- **标题（17 字）**：`把我家变成另一个世界05｜雪夜木屋`
- **简介**：`第 05 期，系列收官。三张房间照片，一句话把出租屋变成大雪之夜的原木小屋：壁炉的火慢慢跳，窗外的雪慢慢落，桌上有两杯热可可。五期到这里，你最想住进哪一个？评论区点单下一系列；拍 3 张你家的照片，用模板把它变成世界。`
- **话题标签（5 个）**：`#PICOStory` `#PICOSpacePro` `#把我家变成世界` `#180度沉浸` `#雪夜木屋`

### 8.9 做同款模板

- **模板名**：`把我家变成世界05·雪夜木屋`
- **模板说明**：`上传 3 张房间照片（暖灯角全景 / 沙发与壁炉墙中景 / 木墙织物材质特写），模板把你的房间变成雪夜原木小屋：石壁壁炉、缓慢落雪的木窗、羊毛毯沙发与热可可。已内置冷暖双光平衡、火焰防频闪、水平固定机位与双目一致约束；相框与书页默认无脸无字。先 480p 草稿选镜头再出高规格；可循环成冬日白噪音长版。音乐与素材请确保授权，AI 内容请标识。`
- **模板预填**：§8.2 主提示词、§2.4 约束块、§8.5 镜头表。
- **系列收官动作（本人）**：把五期模板整理为一个"Room-to-World 模板合集"介绍（在各模板说明与评论区互相指引）；发布五期合集混剪；在 BBS 发系列总结帖并申报当月激励。

### 8.10 本期风险提示

- **IP / 节日**：使用通用"雪夜木屋/壁炉/热可可"冬日母题；不出现特定圣诞影视角色、商业圣诞形象与品牌；不使用"圣诞节"相关受保护活动标识做商业暗示（民俗节日元素本身可用，避免特定 IP 形象）。
- **肖像 / 隐私**：壁炉台相框与书页明确要求模糊无脸无字；若用真实家庭照片做参考，须本人及画面中人物授权，未成年人需监护人同意。
- **晕动 / 光敏**：火焰不得频闪；雪花运动缓慢、不做暴风雪快速粒子；本人戴机验收；睡前长版建议在头显内设置合理休息提醒。
- **审核**：温暖安全基调，不加入孤独、悲伤、火灾失控等可能触发"令人不适/有害"的表达。

---

## 9. 系列合规总表（每期发布前过一遍）

| 领域 | 纪律 |
| --- | --- |
| 内容红线 | 避开协议列明的违法与不良内容 12+11 类；头显审核 6 类拒绝原因（违法、违背公序良俗、有害未成年人、自残、性内容、令人不适）；本系列五期均为治愈/奇观向，重点防 02 深海惊悚化、03 霓虹频闪与夜市低俗化、05 火焰/雪夜不适 |
| IP 与商标 | 模板名、标题、提示词、封面、标签一律不出现：哈利·波特/霍格沃茨等魔法 IP；迪士尼、漫威、宝可梦、奶龙等受保护形象；赛博朋克 2077、攻壳机动队、银翼杀手等影视游戏；具体国风游戏/动画名；真实品牌、logo、店名、二维码。风格用通用词：英伦魔法学院风、深海观测舱、赛博霓虹夜市、中式云上茶室、雪夜原木木屋。PICO/Story/picoxr 标识未经书面许可不用于自己的封面或物料 |
| 版权与音乐 | 输入照片与成片（含音乐、音效、台词、视觉）须原创或已授权；优先原创生成音频、平台曲库、CC0、公版曲目（注意公版曲目仍可能有录音版权）；不使用未授权流行歌与影视配乐；被投诉时按平台《侵权投诉及申诉指引》经站内反馈或 service@picoxr.com 处理，留存参考图拍摄原片、提示词、生成记录与授权凭证 |
| 肖像与声音 | 样片无清晰人物；参考图与生成画面避免可识别人脸、邻居、路人、相框照片；使用家人/未成年人肖像声音须全部授权（未成年人须监护人同意）；不模仿真人声音 |
| AI 标识 | 平台依法对 AI 内容添加标识，不得遮挡、涂抹、删除；外发抖音/B 站/小红书/视频号时本人按各平台规则主动勾选/声明 AI 生成；本手册所有文案不声称"实拍"（参考图是实拍，成片是 AI 生成） |
| 未成年人 | Story 主要面向成年人，PICO 设备为 13 岁以上设计；亲子向内容不得诱导未成年人模仿危险行为（如魔法施法、爬高、玩火）；01/05 中火焰与"魔法"均为安全视觉，不提供可模仿的危险动作指引 |
| 广告与文案 | 标题与简介不用"最、第一、顶级"等极限词；不承诺收益、不夸大效果；BBS 活动数据真实，不刷量、不搬运；参与活动作弊可被取消资格并追回奖励 |
| 账号与发布边界 | 登录、实名认证、抖音授权、发布、模板发布、BBS 投稿、奖金申报全部本人操作；代理与自动化脚本不接触账号密码、验证码与授权令牌 |
| 点数与成本 | 创作点价格与档位以生成页实时提示为准；一律低清草稿迭代、定稿只出 1–2 条高规格母版；记录每期点数消耗；失败任务确认自动返还 |
| 数据与隐私 | 公开文档与帖子不写个人信息、内网地址、设备序列号、账号手机号；参考图发布前检查 EXIF 与画面隐私；数据截图打码账号信息后再用于公开帖 |

---

## 10. 参考依据（公开资料，发布前复核时效）

**平台规则与入口**

- PICO Story 用户服务协议（2026-12-02 生效）：https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/Pico/981271d1-dc82-4825-972f-479153f4fd3d.html
- PICO Story《AI 功能使用须知》：https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/Pico/5838bf4f-d5aa-4560-8648-0d9c86389197.html
- PICO《侵权投诉及申诉指引》：https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/Pico/a8aabd48-0d26-410c-b01f-f98ed45365f7.html
- Story Studio 官网：https://story.picoxr.com/
- PICO 社区优质内容投稿新机制帖：https://bbs.picoxr.com/post/7713739497896607744
- PICO Space Pro 花样开箱活动第 1 期帖：https://bbs.picoxr.com/post/7713832797911334922

**提示词与生成方法**

- 火山引擎 Seedance 2.0 官方提示词指南：https://docs.volcengine.com/docs/82379/2222480?lang=zh
- Seedance 2.5 提示词指南（四段式框架）：https://docs.seedance.tv/zh/seedance-2-5-prompting-guide
- Dreamina Seedance 2.5 Prompt Formula & Examples：https://dreamina.capcut.com/seedance/seedance-2-5-prompt
- Dreamina Seedance 2.5 Draft（480p 草稿 → 1080p 成片）：https://dreamina.capcut.com/seedance/seedance-2-5-draft
- AI 视频生成失败症状与提示词修复：https://videosprompt.org/blogs/zh-CN/ai-video-generation-failures-prompt-fixes

**VR180 镜头语言与舒适度**

- Jeff Ewen 3D — VR180/沉浸式工作流：https://www.jeffewen3d.com/workflow/immersive.html
- Mixed News — 两位 VR180 导演访谈（主体距离、镜长、运镜）：https://mixed-news.com/en/shooting-vr-films-despite-motion-sickness-an-interview-with-two-vr-180-experts/
- Insta360 支持 — 3D 视频拍摄教程：https://www.insta360.com/support/supportcourse?post_id=11543
- Microsoft Learn — Mixed Reality Comfort（距离预算、视线角度、帧率）：https://learn.microsoft.com/en-us/windows/mixed-reality/design/comfort
- Apple Developer — Apple Immersive Video 规格：https://developer.apple.com/apple-immersive-video/

> 本手册中的平台机制（发布同步、模板 remix、激励活动、创作点档位）基于 2026-12-04 的公开协议、官网与社区帖核验；平台迭代较快，正式制作与发布时请以本人账号内实际页面和最新活动帖为准。
