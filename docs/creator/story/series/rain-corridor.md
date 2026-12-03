# 《雨廊》系列制作手册：三期 180° 双目雨声白噪音

> 适用平台：PICO Story（头显应用 com.ss.android.dreams）与 Story Studio（https://story.picoxr.com/ ），底层为 Seedance Space / Seedance 2.5 的 180° 双目沉浸生成能力。
> 文档核查日期：2026-12-04。平台协议、活动规则与积分价格可能调整，发布前以官方页面与 BBS 原帖为准。
> 本手册是可直接执行的创作与模板手册：所有提示词可复制使用；登录、抖音授权、作品发布、模板发布、活动投稿均须由本人操作，本文件不包含也不替代任何登录或发布动作。
> 本系列为公开仓库内容，全文不含个人信息、内网地址与设备序列号。

---

## 一、系列定位与目标观众

### 1.1 一句话定位

《雨廊》是一套"可以住进去的雨天"180° 双目白噪音短片系列：用一张自己拍摄的透视参考图加一段导演式提示词，把**江南雨廊、东京小巷、雨夜书店**三个雨景做成安静、缓慢、可循环的沉浸式场景，并把每期验证过的提示词与参考图打包成"做同款"模板，让观众用自己的廊、巷、窗照片生成属于自己的雨廊。

系列主打三个 2D 视频无法复制的独占点：

1. **双目临场感**：雨在脸前、檐滴在近侧、暖光在前方 1–2 米，头显内有真实视差与空间包围感；
2. **透视实拍改造**：以本人实拍的一点透视照片为空间基底，保留真实建筑透视，再由 AI 替换天气、光线与氛围；
3. **收藏与模板裂变**：雨声白噪音是全平台高完播、高收藏、可循环品类，模板化后"上传我的照片→生成我的雨廊"形成持续做同款入口。

### 1.2 目标观众

| 观众层 | 他们要什么 | 本系列对应设计 |
| --- | --- | --- |
| 白噪音 / 助眠 / 专注人群 | 稳定雨声、无台词、无刺激、可长时间循环 | 纯环境音、无对白无音乐、4 镜硬切、可铺长雨声床 |
| PICO / VR 早期用户与沉浸内容爱好者 | 真正的 180° 双目画面、舒适不晕、接缝干净 | 眼平机位、水平地平线、固定/极缓运动、头显验收流程 |
| AI 创作新手与"做同款"用户 | 低门槛、有参考图就能复刻、提示词可直接用 | 每期给拍摄清单、整段提示词、负面词与模板说明 |
| 国风 / 日系治愈审美受众 | 江南黛瓦红灯笼、东京雨夜小巷、暖光书店的情绪符号 | 统一色板与风格前缀，三期同一套视觉语言 |
| 内容创作者 / 模板使用者 | 可复用的系列结构与命名公式 | 固定系列前缀、编号命名、三层模板机制（拍同款 / AIGC 模板 / 工作流模板） |

### 1.3 内容规格

- 形态：180° VR180 双目立体（左右眼独立帧 + FW-EAC/平台投影），写实电影感。
- 单期结构：4 个镜头，每镜生成 8 秒动作闭环段，成片硬切约 32 秒为模板标准时长；另用候选段/续写扩展 60–90 秒长版，铺循环雨声床，供睡前/专注场景使用。
- 技术底线：眼高约 1.6 m、地平线绝对水平；帧率选最高可选（目标 ≥60 fps，高端目标 90 fps）；关键主体在前方中央 1–2 m；关键信息避开 180° 边缘接缝带。
- 声音：仅自然雨声与少量环境锚点声，无人声、无对白、无歌词、无 BGM（后期可另加极低音量氛围垫，但模板默认纯雨声）。
- 标识：保留平台自动添加的 AI 生成标识，不遮挡、不涂抹、不删除；外发抖音/B 站/小红书/视频号时按各平台规则另行标注 AI 生成。

### 1.4 制作流水线总览（三期通用）

1. **拍参考图**：按每期清单拍 3–5 张自有照片（主透视 + 材质 + 光源 + 前景 + 系列猫锚点）。
2. **低清草稿选镜**：480p / Draft 模式，每镜 3–4 条抽卡，先查透视、构图、接缝、左右眼一致性。
3. **单变量迭代**：先修结构与双目，再修动作与瑕疵，最后调光线与声音；同一问题修补两次仍失败就改设计（手/动物动作出画、改远景），不耗点数硬抽。
4. **高规格母版**：选定 Draft 任务后用 Draft ID 发起原生高规格重渲染（复用提示词、参考图、seed、画幅、时长），每镜只出 1–2 条母版。
5. **剪辑与声音**：4 段硬切；铺自录或 CC0 授权雨声床；需要长版时用候选段或续写拼接（续写拼接点前段删 6 帧、后段删 1 帧）。
6. **头显验收**：在 PICO 头显内检查左右眼、接缝、水平、晕动与循环点；2D 屏幕预览不能替代。
7. **本人发布与模板上线**：按第六节清单由本人登录、发布、授权抖音、创建模板。

---

## 二、视觉一致性锁定（三期共用）

三期必须像同一部短片的三个章节：同一套色板、同一机位高度、同一距离预算、同一风格前缀、同一只橘白系列猫与同一套雨声语法。每期提示词都原样复用本节前缀与约束块，只替换场景与时间轴。

### 2.1 一致性锁定表

| 维度 | 锁定值 |
| --- | --- |
| 格式 | 180° VR180 双目立体沉浸式视频；投影与双目帧由 Seedance Space / Story 链路处理，提示词只声明"双目一致 + 无缝 180°" |
| 机位高度 | 观众眼高约 1.6 m（允许 1.55–1.65 m），每镜写明 eye-level camera |
| 水平 | 相机绝对水平、双镜头平行、地平线平直；禁止俯仰、倾斜、滚转 |
| 运镜 | 默认锁定机位；需要运动时仅允许匀速、极缓向前推（全套件统一微位移口径：单镜位移约 0.3–0.4 m、用时 8 秒，等效约 0.04 m/s，速度慢到几乎不可察）；禁止摇镜、横移、旋转、加速、变焦跳变、手持晃动 |
| 主体距离 | 兴趣主体（灯笼、猫、贩卖机、台灯、书与茶）距镜头 1.2–2.0 m，优先 1.5 m 左右；舒适焦平面 1.25–2.5 m；最近前景（檐滴、雨帘、窗沿）不小于 0.5 m；任何内容不得近于 0.4 m |
| 视区 | 关键动作与主体放在前方中央安全区（头显单眼 FoV 约 90–110°，中央 ±35° 为主视区）；180° 左右边缘各约 15° 为接缝安全带，不放主体、文字、光源 |
| 构图 | 前-中-后三层景深；用廊柱、巷道、书架、窗棂等引导线把视线引向中央暖光主体；深焦、少换焦点 |
| 色板 | 主色雨灰蓝 `#6E7F8D`（约 60%）；青灰瓦/湿木 `#4A5560` 与墨绿 `#3E5641`（约 20%）；米白墙/纸页 `#EDE6D6`（约 10%）；暖点缀琥珀 `#E8A24B`（约 8%）；第一期额外低饱和朱红 `#B4452F`（约 2%，仅灯笼） |
| 光线 | 江南期以阴天散射光为主；东京期为蓝调时刻（天空冷青）+ 人工暖光混合；书店期为室内暖钨丝光 + 窗外阴冷蓝；光源方向每镜固定；柔和无硬阴影；所有湿表面有柔和反射；雨丝细密、可见但不遮挡主体 |
| 质感 | 电影级写实、真实材质（瓦、石板、湿沥青、旧木、纸、玻璃、毛）；极轻电影颗粒；不要卡通/动漫/插画感、不要过度 HDR 与饱和 |
| 运动节奏 | 每镜一个主动作、一个主运镜；动作低缓连续（灯笼轻晃、雨落、猫抬眼、热气上升、暖帘轻拂）；单镜 8 秒完成一个动作闭环 |
| 系列隐性主角 | 同一只橘白短毛猫（橘色背部与尾巴、白色胸口与爪、琥珀色眼睛），三期各出现一次，均为中景、距镜头 1.4–1.7 m；须用同 2–3 张定妆参考图绑定，保证跨期身份一致 |
| 声音语法 | 三层雨声床：近层（雨打檐/窗/铁皮、水滴）、中层（雨打瓦/石板/沥青）、远层（巷弄混响、极远环境声）；每期一个标志性锚点声；无音乐、无人声 |
| 文字策略 | 画面内不出现可读文字、招牌、书名、logo；招牌与书脊一律处理为模糊色块/抽象线条；如必须有字，限 1–3 个词并在提示词中逐字给出，否则后期加字 |

### 2.2 统一风格前缀（中文，每期主提示词开头原样复用）

```text
180° VR180 双目立体沉浸式写实短片，电影级实拍质感；观众机位为站立眼高约1.6米，相机绝对水平、双镜头平行，地平线平直；深焦，前后景清晰；统一色板：雨灰蓝#6E7F8D、青灰瓦#4A5560、米白墙与纸页#EDE6D6，暖光点缀琥珀#E8A24B，江南期另用低饱和朱红#B4452F；光线为阴天散射光或蓝调时刻混合暖人工光，光源方向稳定，湿润表面有柔和反射，雨丝细密可见；画面安静、缓慢、可循环；单一连续无缝180°场景，180°边缘无接缝、无重复纹理、无畸变；左右眼画面完全一致，仅保留自然双目视差，无单眼物体缺失、无光影材质差异、无逐帧闪烁；动物与物体解剖结构稳定、比例自然；无字幕、无文字、无水印、无logo；无音乐、无人声对白，仅自然雨声环境音。
```

### 2.3 Unified Style Prefix (English, for the English prompt counterpart)

```text
180-degree VR180 stereoscopic immersive photorealistic cinematic short; camera at standing eye level about 1.6 m, perfectly level, twin lenses parallel, straight horizon; deep focus with crisp foreground, midground and background; unified palette of rain blue-grey #6E7F8D, blue-grey roof tiles #4A5560, deep moss green #3E5641, warm off-white walls and paper #EDE6D6, with amber #E8A24B accents and muted vermilion #B4452F for the Jiangnan episode only; soft overcast diffused light or blue-hour ambient mixed with warm practical lights, stable light direction, gentle reflections on wet surfaces, fine visible rain; quiet, slow, loopable mood; one continuous seamless 180-degree scene with no seam, no repeated texture and no distortion at the 180-degree edge; perfectly consistent left and right eye views with natural binocular disparity only, no missing objects in either eye, no lighting or material mismatch, no frame flicker; stable anatomy and natural proportions for animals and objects; no subtitles, no readable text, no watermark, no logo; no music, no dialogue, only natural rain ambience.
```

### 2.4 180° 专用全局约束块（可追加在每条提示词末尾）

```text
180-degree VR180 stereoscopic immersive video, eye-level camera, perfectly level horizon, locked-off or slow steady forward motion, main subject 1-2 meters from camera in central view, deep focus, seamless continuous scene with no edge seam, perfectly consistent left and right eye views with natural binocular disparity only, stable anatomy and natural proportions, no garbled text, no subtitles or watermark, no flicker, no morphing
```

### 2.5 参考图与角色锚点纪律

- 每期参考图按上传顺序编号，并在提示词中显式绑定："图1=空间透视主参考，图2=材质与色板，图3=光源氛围，图4=前景雨层，图5=橘猫定妆"；只参考一部分时写明"参考什么、不继承什么"（如"不继承图1中的人物、招牌与水印"）。
- 橘猫定妆图建议 2–3 张：清晰正脸或 45°、全身、光线稳定；多视角拆成多张图，不用拼图宫格。三期复用同一组图，身份描述（橘白分布、白胸口、琥珀眼）每期重复。
- 系列风格锚定图 2–3 张（雨景色板、湿润材质、暖光）可作为每期额外风格参考，保证跨期色调统一。
- 参考图只使用本人拍摄、自有素材或 CC0/已授权图片；不下载带水印、带版权的网络图片；参考图中出现的路人正脸、他人肖像须避开或取得授权。

---

## 三、第一期《雨廊 01 · 江南雨廊》

### 3.1 标题与简介

- **标题**：雨廊 01 · 江南雨廊（系列编号名）
- **发布标题（≤20 字，15 字）**：`雨廊01｜江南雨廊180°听雨`
- **30 字简介**：梅雨打在江南廊棚瓦上，红灯笼映进水洼，你站在廊下听一巷雨声。

### 3.2 参考图拍摄清单

优先在本地古镇、园林廊架、老城区沿河长廊或带瓦顶的老街拍摄"江南感"透视基底；不必真的到江南，建筑透视与材质交给提示词强化。雨后或阴天最佳，地面有水洼更好。

| 图号 | 拍什么 | 角度与机位 | 光线 | 用途 |
| --- | --- | --- | --- | --- |
| 图1（主透视） | 沿河廊棚/长廊中央，两侧木柱与黛瓦屋檐形成一点透视，尽头可见河面或巷口 | 手机主摄 1x（慎用 0.5x 广角以免边缘畸变），横持，镜头高 1.5–1.6 m 与眼平，开水平仪确保绝对水平，站通道中轴 | 阴天散射光或雨后柔光 | 空间结构与透视主参考；绑定为图1 |
| 图2（材质色板） | 黛瓦瓦当、青石板路、积水水洼、旧木柱纹理 | 平视或微俯，靠近 0.5–1 m | 雨后柔和漫射，避免硬阴影 | 材质与青灰/雨灰色板 |
| 图3（暖光锚点） | 廊下红灯笼或暖色廊灯，灯笼完整入画、位于画面中央附近 | 眼平，灯笼距镜头 1.5–2 m | 傍晚蓝调时刻，灯笼点亮，与冷天空形成冷暖对比 | 琥珀/朱红暖光锚点 |
| 图4（前景雨层） | 瓦檐口成串滴水、雨帘、檐下雨丝 | 近距 0.6–0.8 m，对焦水滴或雨丝 | 阴天逆光/侧光让雨丝可见 | 前景雨层与景深 |
| 图5（系列猫） | 橘白短毛猫正脸/45°/全身各一张，可在廊柱边竹篮或石阶上 | 与猫眼同高，中景 | 稳定柔和光线，避免强光斑 | 跨期橘猫身份锚点 |

拍摄纪律：避开路人正脸、现代空调外机、塑料棚、现代招牌与车牌；如画面 unavoidable，后期裁切或在提示词中声明不继承。

### 3.3 主提示词（中文，整段复制后按镜头表拆段生成）

```text
【任务与素材绑定】基于图1（江南廊棚透视主参考）、图2（黛瓦、青石板与水洼材质参考）、图3（红灯笼暖光与蓝调雨雾氛围参考）、图4（檐口滴水与雨帘前景参考）、图5（橘白短毛猫定妆参考），生成《雨廊01·江南雨廊》180° VR180 双目立体雨声短片。图1只绑定廊棚空间结构与一点透视，图2绑定材质与青灰色板，图3绑定灯笼暖光方向与色温，图4绑定前景雨层，图5绑定橘猫外观；不继承任何参考图中的人物、现代招牌、水印与文字。

【一句话概述】梅雨傍晚，观众站在江南水乡沿河廊棚中央眼平位置，看细密雨丝落在黛瓦与石板水洼上，一盏低饱和朱红灯笼在前方约1.5米处轻轻摆动，暖光在水洼里拉长倒影，同一只橘白猫蜷在右侧廊柱边的旧竹篮里。

【全局设定】180° VR180 双目立体沉浸式写实短片，电影级实拍质感；机位眼高约1.6米、绝对水平、双镜头平行、地平线平直；深焦；色板为雨灰蓝#6E7F8D、青灰瓦#4A5560、米白墙#EDE6D6，点缀低饱和朱红#B4452F与琥珀#E8A24B；阴天散射光为主，灯笼暖光为唯一暖色主光源，方向稳定；雨丝细密，瓦面与石板湿润，水洼有柔和倒影；安静、缓慢、可循环；单一连续无缝180°场景，边缘无接缝、无重复纹理、无畸变；左右眼完全一致，仅自然双目视差；猫解剖结构稳定、比例自然；无字幕、无可读文字、无水印、无logo；无人声、无对白、无音乐，只有雨声、檐滴与远处隐约水声。

【连续时间轴】
0–8秒（镜头S1 廊棚纵深）：中远景，镜头锁定在廊棚中轴，廊柱与屋檐形成一点透视引导线伸向画面深处；雨从两侧瓦檐成串落下，前方约2米处一盏朱红灯笼静止微晃，尽头河面雨雾弥漫、隐约一艘系泊的乌篷船剪影；视线沿廊柱引导线落到中央灯笼与河雾。
8–16秒（镜头S2 灯笼水洼）：中景，镜头以几乎不可察的速度匀速向前缓推约0.3米；前方1.5米的灯笼随微风轻摆，暖光在脚下水洼中拉长晃动的倒影；前景0.8米处檐滴落入水洼，激起细小同心圆涟漪；视线被中央偏下的灯笼倒影接住。
16–24秒（镜头S3 橘猫竹篮）：中景，镜头锁定；右侧廊柱边距镜头约1.6米的旧竹篮里，橘白猫先抬眼望向雨幕，再缓慢眯眼趴下、尾巴轻绕前爪，全程只有这一个动作；前景雨帘在画面左侧虚化，灯笼暖光落在猫背；视线引导到猫的眼睛。
24–32秒（镜头S4 廊尽河雾）：中远景，镜头锁定，廊柱在前景形成框景；画面深处河面雨雾流动，乌篷船静静系泊，雨打水面泛起细密涟漪；一盏远处廊灯在雾中化成柔和暖光斑；画面停在最安静、最适合循环的一帧。

【贯穿约束】每个时间块只有一个主动作、一种运镜；动作低缓连续，无快速主体叠加快速运镜；关键主体始终在前方中央±35°安全区，远离180°边缘接缝带；每镜重复同一组色板、光线方向与橘猫锚点；左右眼的物体位置、光影、材质、雨丝分布完全一致；不出现正脸人物、可读文字、现代建筑与品牌标识。
```

拆段生成时：每条 8 秒任务只保留"全局设定 + 对应时间轴段落 + 2.4 全局约束块 + 负面描述"，并在开头重复素材绑定与橘猫锚点。**时间戳重置口径（三期通用）**：上面的 0–8 / 8–16 / 16–24 / 24–32 秒是主提示词的累计主时钟，只定义整片节拍；拆成单镜任务时每镜时间戳一律从 0 重新计（如 S2 任务内写「0–8 秒、第 1 秒起极缓前推约 0.3 m」，不要把「8–16 秒」原样粘成单段时间轴）。EP02、EP03 的主提示词同为 0–32 秒累计时钟，按各自 §3.6/§4.6/§5.6 镜头表逐镜拆段、同样重置。

### 3.4 English Prompt (full counterpart)

```text
[TASK AND REFERENCE BINDING] Using image 1 (perspective master of a Jiangnan covered riverside corridor), image 2 (materials: dark grey tile, bluestone slabs, puddles), image 3 (red lantern warm light and blue-hour rainy mist mood), image 4 (eaves dripping and rain-curtain foreground), image 5 (orange-and-white shorthair cat identity), generate the 180-degree VR180 stereoscopic rain ambience short "Rain Corridor 01 · Jiangnan". Image 1 binds only the corridor structure and one-point perspective; image 2 binds materials and the blue-grey palette; image 3 binds lantern light direction and warmth; image 4 binds the foreground rain layer; image 5 binds the cat's appearance. Do not inherit people, modern signs, watermarks or text from any reference.

[LOGLINE] On a plum-rain evening, the viewer stands at eye level in the center of a covered Jiangnan riverside corridor, watching fine rain fall on dark tiles and bluestone puddles; a muted vermilion lantern about 1.5 m ahead sways gently, its warm reflection stretching in the water, while the same orange-and-white cat curls in an old bamboo basket beside a pillar on the right.

[GLOBAL SETTING] 180-degree VR180 stereoscopic immersive photorealistic cinematic short; eye-level camera about 1.6 m high, perfectly level, parallel twin lenses, straight horizon; deep focus; palette rain blue-grey #6E7F8D, blue-grey tiles #4A5560, off-white walls #EDE6D6, accents muted vermilion #B4452F and amber #E8A24B; soft overcast diffused light with the lantern as the only warm key, stable direction; fine rain, wet tiles and stone, soft puddle reflections; quiet, slow, loopable; one continuous seamless 180-degree scene with no edge seam, repeated texture or distortion; perfectly consistent left and right eye views with natural binocular disparity only; stable cat anatomy and proportions; no subtitles, no readable text, no watermark, no logo; no voice, no dialogue, no music, only rain, eaves drips and faint distant water.

[TIMELINE]
0-8s (S1 corridor depth): medium-wide, locked camera on the corridor axis; pillars and eaves form one-point perspective leading deep into frame; rain falls in strings from both tile eaves; a vermilion lantern about 2 m ahead sways faintly; at the far end the river is veiled in rain mist with the silhouette of a moored black-awning boat; gaze follows the pillar lines to the central lantern and mist.
8-16s (S2 lantern and puddle): medium shot, camera pushes forward extremely slowly and steadily by about 0.3 m; the lantern 1.5 m ahead sways in a light breeze and its warm reflection stretches and wavers in the puddle below; an eave drip 0.8 m in the foreground falls into the puddle making tiny concentric ripples; gaze lands on the lantern reflection near lower center.
16-24s (S3 cat in bamboo basket): medium shot, locked camera; in an old bamboo basket beside the right pillar about 1.6 m away, the orange-and-white cat first lifts its eyes toward the rain, then slowly squints and lies down, tail curling around its paws; this is the only action; a blurred rain curtain sits at the left foreground and lantern warmth falls on the cat's back; gaze is guided to the cat's eyes.
24-32s (S4 misty river at corridor end): medium-wide, locked camera; pillars frame the view in the foreground; deep in frame river mist drifts and the black-awning boat rests moored while rain dimples the water; a distant corridor lamp dissolves into a soft warm bokeh in the mist; end on the calmest, most loop-friendly frame.

[CROSS-CUT CONSTRAINTS] One action and one camera move per block; slow continuous motion, no fast subject combined with fast camera; key subjects stay in the central +/-35 degree safe zone away from the 180-degree seam; repeat the same palette, light direction and cat anchors in every shot; left and right eyes match exactly in object positions, lighting, materials and rain distribution; no visible faces, no readable text, no modern buildings or brand marks.
```

### 3.5 负面描述

固定核心块（每期每条提示词末尾都带）：

```text
garbled text, random glyphs, illegible letters, subtitles, captions, watermark, logo, brand names,
180-degree edge seam, stitching artifact, duplicated texture at boundary, distorted fisheye boundary,
left-right eye mismatch, object missing in one eye, asymmetric lighting, inconsistent shadows, frame flicker, morphing,
deformed animal anatomy, extra legs, fused limbs, distorted cat face,
fast camera movement, pan, tilt, roll, rotation, shake, handheld wobble, zoom jump, speed ramp,
cartoon, anime, cel shading, illustration, oversaturated colors, harsh HDR halo,
music, BGM, singing, dialogue, narration, human voice
```

本期追加（只在对应镜头需要时加 3–5 个对症词）：

```text
modern buildings, air-conditioner outdoor units, plastic tarps, tourist crowds, visible human faces, cars, license plates
```

### 3.6 镜头表

| 镜号 | 时长 | 画面与动作 | 运镜 | 主体距离 | 视线引导 |
| --- | --- | --- | --- | --- | --- |
| S1 廊棚纵深 | 8 s（草稿可 5 s） | 一点透视廊棚，瓦檐雨帘，中央朱红灯笼，尽头河雾与乌篷船剪影 | 锁定机位 | 灯笼约 2 m；前景檐口约 0.8 m；船影 6–8 m | 廊柱引导线 → 中央灯笼 → 河雾 |
| S2 灯笼水洼 | 8 s | 灯笼轻摆，暖光倒影晃动，檐滴入水激起涟漪 | 匀速极缓前推约 0.3 m | 灯笼 1.6→1.3 m；滴水点约 0.8 m | 画面中下中央的灯笼倒影 |
| S3 橘猫竹篮 | 8 s | 橘猫抬眼望雨 → 眯眼趴下、尾巴绕爪（单一动作闭环） | 锁定 | 猫约 1.6 m（中央偏右） | 猫眼睛与背部暖光 |
| S4 廊尽河雾 | 8–10 s | 廊柱框景，河面雨雾流动，乌篷船静泊，远处暖灯化光斑 | 锁定 | 前景廊柱约 1.2 m 框景；船 6–8 m | 框中框 → 雾中船影与暖光斑 |

### 3.7 生成参数建议

- 先用 480p / Draft 样片模式：S1–S4 各跑 3–4 条草稿，每镜固定同一组参考图与风格前缀；5 秒草稿用于快速验证构图，选定方向后再用 8 秒完整时间轴。
- 迭代顺序单变量：第一轮只看透视/构图/四边接缝；第二轮查左右眼一致性与地平线；第三轮针对猫解剖、雨丝与倒影补对症负面词。同一瑕疵修两次仍失败，就把猫改为远景剪影或让猫出画，不继续消耗点数。
- 草稿选定后凭 Draft 任务 ID 发起原生高规格重渲染（自动复用提示词、参考图、seed、宽高比、时长；是重新推理而非放大），每镜只出 1–2 条高规格母版；社区实测高规格（尤其 8K）一条可达数千创作点，严禁直接高规格抽卡。Draft ID 通常有 7–14 天有效期，及时定稿。
- 帧率/清晰度参数选 Story 链路提供的最高档与 ≥60 fps；若有 seed 字段，同镜迭代固定 seed、换提示词单变量。
- 剪辑：四镜默认硬切；若用"续写/延长"拼接，拼接点前段删 6 帧、后段删 1 帧；铺一条自录或 CC0 的江南雨声床（雨打瓦 + 檐滴 + 远水），长版可用 S1/S4 的第二条候选段循环扩展到 60–90 秒。
- 验收：低清草稿先查 180° 四边与接缝；高规格母版必须在 PICO 头显内做左右眼对比与舒适度检查（水平、视差、晕动），并确认循环点无跳变。

### 3.8 封面构图

取 S2 或 S3 的高规格候选帧：画面中央偏下为朱红灯笼与水洼对称倒影，两侧廊柱形成向心引导线，雨丝在暖光中可见；暖红/琥珀占画面约 10%，其余为雨灰青；主体落在中央安全区、距边缘足够远。封面不烧录生成文字；如需系列名，在平台封面或后期用小字置于上方安全区，不遮挡灯笼与猫。模板封面建议用"参考图 → 成片"对比帧（左/上为本人廊棚参考照，右/下为生成成片）。

### 3.9 发布文案（本人在 Story Studio / App 填写）

- **标题（15 字）**：`雨廊01｜江南雨廊180°听雨`
- **简介**：梅雨、瓦檐、红灯笼和一整条巷子的雨声。戴上头显站进廊棚，听 30 秒雨；建议坐姿、音量适中。模板已开放，上传你拍的廊或老街照片，就能做一条自己的雨廊。AI 生成内容，已按平台规则标识。
- **话题标签（5 个）**：`#雨廊系列` `#江南雨廊` `#180度沉浸` `#VR180` `#雨声白噪音`
- 可选置顶评论（本人发布后自行添加）："下一期想去哪条雨巷？评论区点单。"

### 3.10 做同款模板

- **作品级拍同款名**：`雨廊01｜江南雨廊 180° 听雨`（作品发布后开启"拍同款"，带本手册提示词预填）。
- **AIGC / 工作流模板名**：`雨廊01｜一张廊棚老街照 → 江南梅雨180°`
- **模板说明（发布模板时填写）**：上传 1 张本人拍摄的平视纵深廊棚/长廊/老街照片（手机主摄、横持、眼高水平、阴天或雨后最佳），可加 1 张材质图与 1 张暖光图；模板按"江南雨廊"风格生成 4 个 8 秒镜头（廊棚纵深、灯笼水洼、橘猫竹篮、廊尽河雾），输出 180° 双目立体、约 32 秒、纯雨声白噪音；建议先用 480p 草稿选镜再出高规格；画面无文字、无人物正脸、无品牌。模板默认开放他人按"拍同款/参考图/AI 生成"使用与二次发布。
- **模板封面**：参考图与成片对比帧 + 系列名小字。

### 3.11 本期风险提示

- **IP**：江南水乡、黛瓦红灯笼、乌篷船均为公有领域地域母题，安全；不要在提示词或文案中出现具体影视、动漫、游戏、品牌名（如某动画工作室风格、某 IP 角色），"江南风"用通用写实描述即可；灯笼与建筑不做任何知名景区专属标识的复刻。
- **肖像**：参考图与生成画面均不出现可识别路人正脸；若参考照中有家人或路人，先取得授权或裁切/避开；橘猫若为他人宠物，使用照片前取得同意。
- **晕动与舒适**：本期以锁定机位为主、仅 S2 一次 0.3 m 匀速前推；若头显验收发现任何垂直错位或接缝拉扯，重出该镜而非剪辑掩盖；发布简介提示"建议坐姿观看"。

---

## 四、第二期《雨廊 02 · 东京小巷》

### 4.1 标题与简介

- **标题**：雨廊 02 · 东京小巷（系列编号名）
- **发布标题（≤20 字，15 字）**：`雨廊02｜东京小巷雨夜180°`
- **30 字简介**：东京雨夜窄巷，贩卖机亮着暖光，雨丝掠过霓虹，橘猫缩在屋檐下。

### 4.2 参考图拍摄清单

不必赴东京：用本地老弄堂、夜市后巷、旧城窄街或便利店外拍"雨夜窄巷"透视基底；场景的日式细节（暖帘、纸灯、贩卖机）由提示词生成。若有本人东京旅行照片且无他人肖像/品牌问题，也可作为图1，但须确认照片版权与肖像合规。

| 图号 | 拍什么 | 角度与机位 | 光线 | 用途 |
| --- | --- | --- | --- | --- |
| 图1（主透视） | 窄巷/老弄堂中轴，两侧低层建筑、管线、屋檐夹出纵深，地面湿亮 | 眼高 1.5–1.6 m、横持、水平仪对齐，站巷道中轴；雨后或先洒水制造湿地面 | 蓝调时刻（日落后 20–30 分钟），天空冷青 | 巷道一点透视与空间结构 |
| 图2（反光材质） | 湿沥青/石板水洼反射灯光、路面纹理 | 可低角度近拍（成片机位仍眼平） | 人工光源在湿面的拉长反射 | 湿润反光材质锚点 |
| 图3（暖光源） | 无品牌自动贩卖机或便利店暖光橱窗；拍摄时避开品牌 logo 与招牌文字，或让招牌处于虚化 | 眼平，光源位于画面左中、距镜头 1.8–2.2 m | 蓝调环境 + 贩卖机暖白/琥珀光 | 暖光块与色温对比 |
| 图4（前景雨层） | 屋檐、排水管口、雨丝与雨帘 | 近距 0.6–0.9 m | 逆光/侧光勾出雨丝 | 前景雨层与檐口 |
| 图5（系列猫） | 同一只橘白猫在屋檐/纸箱/软垫上的定妆照 | 猫眼同高，中景 | 稳定暖光或柔光 | 跨期橘猫身份锚点 |

拍摄纪律：不拍可识别的连锁品牌招牌、日文店名特写、车牌与路人正脸；参考图中的文字区域在绑定声明中要求"不继承文字"。

### 4.3 主提示词（中文）

```text
【任务与素材绑定】基于图1（雨夜窄巷透视主参考）、图2（湿路面与水洼反光材质参考）、图3（无品牌自动贩卖机暖光参考）、图4（屋檐雨帘与排水管前景参考）、图5（橘白短毛猫定妆参考），生成《雨廊02·东京小巷》180° VR180 双目立体雨声短片。图1绑定窄巷结构与一点透视，图2绑定湿沥青/石板反光，图3绑定贩卖机暖光位置与色温（只取光块与氛围，不继承任何品牌、logo与文字），图4绑定前景雨层，图5绑定橘猫外观；不继承参考图中的招牌文字、人物、车牌与水印。

【一句话概述】蓝调雨夜，观众站在一条日式窄巷中央眼平位置，湿沥青把两侧灯光拉成反光；左前方约1.8米的无品牌自动贩卖机亮着暖白光，饮料罐只是模糊色块；右侧屋檐下，同一只橘白猫缩在旧纸箱软垫上看雨；巷尾冷青色霓虹光块在雨雾中柔和晕开，全程只有雨声与极远的城市低响。

【全局设定】180° VR180 双目立体沉浸式写实短片，电影级实拍质感；机位眼高约1.6米、绝对水平、双镜头平行、地平线平直；深焦；色板以雨灰蓝#6E7F8D与青灰#4A5560为主，冷青霓虹作小面积冷点缀，暖光为琥珀#E8A24B与贩卖机暖白，橘猫毛色为画面中唯一高饱和暖色；蓝调时刻混合稳定人工光，光源方向固定；湿地面与水洼反射清晰柔和，雨丝细密；安静、缓慢、可循环；单一连续无缝180°场景，边缘无接缝、无重复纹理、无畸变；左右眼完全一致，仅自然双目视差；猫解剖稳定；所有招牌、贩卖机面板、书与海报均无可读文字，只有模糊光块与抽象色块；无字幕、无水印、无logo；无人声、无对白、无音乐，只有雨打沥青与铁皮檐、贩卖机低频嗡鸣、极远自行车铃。

【连续时间轴】
0–8秒（镜头S1 巷口纵深）：中远景，镜头锁定巷中轴；两侧低层日式巷屋、交错电线与屋檐形成夹景引导线，湿地面把灯光反射成两条向远处汇聚的光带；左前方贩卖机暖光、巷尾冷青光块；雨丝在灯光中斜落但方向垂直自然；视线沿地面反光引导线落到巷尾冷光。
8–16秒（镜头S2 贩卖机暖光）：中景，镜头匀速极缓前推约0.3米；无品牌贩卖机占左中安全区、距镜头约1.8米，玻璃上雨珠缓慢滑落，内部饮料罐为不可读的柔和色块，暖光在湿地面投出拉长倒影；前景0.9米处檐滴落入水洼；视线中央为贩卖机暖光与雨珠。
16–24秒（镜头S3 屋檐橘猫）：中景，镜头锁定；右侧屋檐下距镜头约1.5米的旧纸箱软垫上，橘白猫抬头看雨、耳朵微动，随后把下巴收回爪子上，尾巴轻摆一下；檐口雨帘在前景0.8米处成串落下，雨打铁皮棚发出近层雨声；暖光从左侧照亮猫背；视线引导到猫脸。
24–32秒（镜头S4 暖帘与巷尾）：中景，镜头锁定；右侧小店门口的素色暖帘被微风轻轻拂起又落下（单一动作），旁边一盏无文字纸灯笼轻晃；巷尾冷青与暖光在雨雾中交融成柔和光斑，一辆远处自行车的灯光缓慢经过巷口（只出现虚化光点，不出现人物与车体细节）；画面停在雨雾最浓、最安静的一帧。

【贯穿约束】每镜一个主动作、一种运镜；不做赛博朋克式霓虹过载，霓虹仅为小面积冷光；不出现任何真实品牌、连锁标识、可读日文/中文文字与知名地标；关键主体在中央±35°安全区并远离180°边缘；三期共用同一色板前缀与同一只橘猫；左右眼严格一致、无闪烁。
```

> 拆段口径同 §3.3 末注：0–32 秒为累计主时钟，按 §4.6 镜头表 S1–S4 逐镜生成，每镜时间戳从 0 重置。

### 4.4 English Prompt (full counterpart)

```text
[TASK AND REFERENCE BINDING] Using image 1 (perspective master of a rainy narrow alley at blue hour), image 2 (wet asphalt and puddle reflections), image 3 (warm light of an unbranded vending machine), image 4 (eaves rain curtain and drainpipe foreground), image 5 (orange-and-white shorthair cat identity), generate the 180-degree VR180 stereoscopic rain ambience short "Rain Corridor 02 · Tokyo Alley". Image 1 binds the alley structure and one-point perspective; image 2 binds wet-road reflections; image 3 binds the vending machine's warm light position and color temperature as light blocks and mood only, with no brand, logo or text inherited; image 4 binds the foreground rain layer; image 5 binds the cat. Do not inherit sign text, people, license plates or watermarks.

[LOGLINE] At blue hour on a rainy night, the viewer stands at eye level in the center of a narrow Japanese alley; wet asphalt stretches the lights into reflections; an unbranded vending machine about 1.8 m ahead on the left glows warm white with drink cans reduced to soft color blocks; under the right eaves the same orange-and-white cat curls on an old cardboard cushion watching the rain; a cold cyan neon glow at the alley end softens in the rain mist; the only sound is rain and a faint distant city hum.

[GLOBAL SETTING] 180-degree VR180 stereoscopic immersive photorealistic cinematic short; eye-level camera about 1.6 m, perfectly level, parallel twin lenses, straight horizon; deep focus; palette dominated by rain blue-grey #6E7F8D and blue-grey #4A5560 with small cold-cyan neon accents and amber #E8A24B / warm-white vending light; the cat's orange fur is the only strong warm saturation; blue-hour ambient mixed with stable practical lights; clear soft reflections on wet surfaces; fine rain; quiet, slow, loopable; one continuous seamless 180-degree scene with no edge seam, repeated texture or distortion; perfectly consistent left/right eye views with natural disparity only; stable cat anatomy; all signs, vending panels, posters and books carry no readable text, only blurred light blocks and abstract color; no subtitles, no watermark, no logo; no voice, no dialogue, no music; rain on asphalt and metal awning, low vending-machine hum, a faint distant bicycle bell.

[TIMELINE]
0-8s (S1 alley depth): medium-wide, locked on the alley axis; low Japanese-style buildings, overhead wires and eaves form a converging frame; the wet road reflects lights into two bands converging into depth; warm vending glow on the left-front and cold cyan glow at the far end; rain falls naturally through the light; gaze follows the reflected light lines to the cold glow at the alley end.
8-16s (S2 vending machine glow): medium shot, slow steady push of about 0.3 m; the unbranded vending machine sits in the left-center safe zone about 1.8 m away; raindrops slide slowly down its glass and the drink cans inside are unreadable soft color blocks; its warm light casts a long reflection on the wet ground; an eave drip 0.9 m in the foreground falls into a puddle; gaze rests on the warm machine light and rain beads.
16-24s (S3 cat under the eaves): medium shot, locked; on an old cardboard cushion under the right eaves about 1.5 m away, the orange-and-white cat lifts its head to watch the rain, ears twitch slightly, then tucks its chin onto its paws with one slow tail flick; the eave rain curtain strings down 0.8 m in the foreground and rain hits the metal awning as a close sound layer; warm light from the left lights the cat's back; gaze is guided to the cat's face.
24-32s (S4 noren and alley end): medium shot, locked; a plain cloth noren at a small shop entrance on the right is gently lifted by a breeze and falls back (single action); a text-free paper lantern sways once; at the alley end cold cyan and warm light merge into soft bokeh in rain mist; the light of a distant bicycle passes slowly across the alley mouth as a blurred glow only, with no rider or vehicle detail; end on the mistiest, quietest frame.

[CROSS-CUT CONSTRAINTS] One action and one camera move per shot; no cyberpunk neon overload, neon stays a small cold accent; no real brands, chain marks, readable Japanese or Chinese text, or famous landmarks; key subjects stay in the central +/-35 degree safe zone away from the seam; reuse the series palette prefix and the same cat; left and right eyes match exactly with no flicker.
```

### 4.5 负面描述

固定核心块同 3.5（整段复用）。本期追加对症词：

```text
readable Japanese text, readable signboard letters, brand logos, recognizable chain store, vending machine brand,
famous Tokyo landmark, Shibuya crossing, Tokyo Tower, anime style, anime character, cosplay,
neon overload, cyberpunk excess, crowds, traffic jam, car close-up, license plate,
human face, hands close-up
```

### 4.6 镜头表

| 镜号 | 时长 | 画面与动作 | 运镜 | 主体距离 | 视线引导 |
| --- | --- | --- | --- | --- | --- |
| S1 巷口纵深 | 8 s | 窄巷夹景与电线，湿地面双光带汇聚，贩卖机暖光与巷尾冷光 | 锁定 | 贩卖机约 2 m（左中）；巷尾光 8–10 m | 地面反光引导线 → 巷尾冷光 |
| S2 贩卖机暖光 | 8 s | 雨珠沿玻璃滑落，罐身色块不可读，地面倒影，檐滴涟漪 | 匀速极缓前推约 0.3 m | 贩卖机 1.8→1.5 m；前景水滴 0.9 m | 左中暖光块与雨珠 |
| S3 屋檐橘猫 | 8 s | 猫抬头看雨、耳动、收下巴、尾巴轻摆（单一闭环） | 锁定 | 猫约 1.5 m（中央偏右）；雨帘 0.8 m | 猫脸与暖光背部 |
| S4 暖帘巷尾 | 8–10 s | 素色暖帘轻拂起落，无文字纸灯轻晃，远处自行车虚化光点经过 | 锁定 | 暖帘/纸灯约 1.6–1.8 m；巷尾 8 m+ | 暖帘 → 纸灯 → 巷尾光斑 |

### 4.7 生成参数建议

- 与第一期同一流水线：480p/Draft 每镜 3–4 条 → 单变量迭代 → Draft ID 原生高规格每镜 1–2 条。
- 本期重点抽卡项：**文字与品牌**（贩卖机面板、招牌、海报最易出乱码或伪 logo）。草稿阶段放大检查所有平面区域；一旦出现可读字符或近似品牌标识，优先在提示词中把该物体改为"纯色光块/模糊色块/无文字面板"并重抽，而不是靠负面词硬压。
- 重点检查**霓虹与雨丝的左右眼一致性**：冷光块在两眼中位置必须一致；若出现单眼霓虹闪烁或雨丝分布差异，重抽该镜。
- 运动仍只允许 S2 的 0.3 m 缓推；S4 远处自行车光点只允许缓慢平移的虚化光，不生成车体与人，规避肢体与交通复杂度。
- 声音建议后期铺"雨打沥青 + 雨打铁皮棚"双层床，叠加极轻贩卖机嗡鸣与一声远处自行车铃（自录或 CC0）；不要使用任何含版权的日系环境音乐或影视原声。
- 头显验收额外关注：窄巷夹景的垂直线条是否笔直（倾斜会立即致晕）、湿地面反光是否造成焦点跳变；深焦设定下反光不应吸引视线来回跳。

### 4.8 封面构图

取 S1 或 S2 帧：湿巷一点透视，下半幅为灯光拉长倒影，左中贩卖机暖光为视觉锚点，中轴尽头冷青光块收束视线，雨丝在光中可见；冷暖对比但整体仍服从系列灰青主调。封面避免出现任何可辨认招牌文字；模板封面同样用"本人小巷参考图 → 雨夜成片"对比帧。

### 4.9 发布文案（本人填写）

- **标题（15 字）**：`雨廊02｜东京小巷雨夜180°`
- **简介**：蓝调时刻的窄巷，贩卖机暖光、湿地面反光、屋檐下的橘猫，还有一整条街的雨声。无台词、可循环，适合睡前和专注时放。模板已开放：上传一张你拍的小巷或弄堂照片，生成同款雨夜。AI 生成内容，已按平台规则标识。
- **话题标签（5 个）**：`#雨廊系列` `#东京小巷` `#180度沉浸` `#VR180` `#雨夜白噪音`
- 可选置顶评论："你家楼下那条巷子，雨夜是什么颜色？"

### 4.10 做同款模板

- **作品级拍同款名**：`雨廊02｜东京小巷雨夜 180°`
- **AIGC / 工作流模板名**：`雨廊02｜一张小巷照片 → 雨夜霓虹小巷180°`
- **模板说明**：上传 1 张本人拍摄的窄巷/老弄堂/夜市后巷照片（眼平、横持、水平、雨后或蓝调最佳），可选湿路面材质图与暖光源图；模板生成 4 个 8 秒镜头（巷口纵深、贩卖机暖光、屋檐橘猫、暖帘巷尾），180° 双目、约 32 秒、纯雨声；场景为通用日式雨夜巷弄，不包含任何真实品牌、招牌文字或知名地标；建议低清草稿选镜后出高规格；默认开放拍同款与二次发布。
- **模板封面**：小巷参考图与成片对比帧。

### 4.11 本期风险提示

- **IP 与商标**："东京小巷"是通用地域场景，安全；但严禁点名或复刻具体动漫/影视场景（如某动画中的巷弄、某导演的标志性镜头）、真实连锁品牌（便利店、饮料品牌）与真实地标（涩谷十字路口、东京塔等）；提示词与模板名只用"日式窄巷/雨夜小巷"等通用词。
- **肖像**：S4 自行车光点不出现人物；参考拍摄避开路人；若使用本人旅行照片，确认照片中无可识别他人或已授权。
- **晕动**：窄巷垂直线条多，地平线/建筑垂直度是验收重点；霓虹与反光不得闪烁或造成焦点跳变；保持锁定机位为主。

---

## 五、第三期《雨廊 03 · 雨夜书店》

### 5.1 标题与简介

- **标题**：雨廊 03 · 雨夜书店（系列编号名）
- **发布标题（≤20 字，15 字）**：`雨廊03｜雨夜书店180°暖光`
- **30 字简介**：雨夜书店窗蒙着雾气，台灯照亮摊开的书，雨打玻璃，热茶冒白气。

### 5.2 参考图拍摄清单

书店、独立咖啡馆、图书馆阅览室或家中书架角落均可作为实拍基底；重点拍"书架引导线 + 窗雨 + 桌面暖光"三组关系。

| 图号 | 拍什么 | 角度与机位 | 光线 | 用途 |
| --- | --- | --- | --- | --- |
| 图1（主透视） | 书架通道或书店纵深，两侧高书架形成引导线，尽头有窗或阅读区 | 站通道一端，眼高 1.5–1.6 m，横持、水平；手机主摄 | 室内暖灯为主，避免顶灯过曝 | 书架空间透视与结构 |
| 图2（窗雨） | 临街玻璃窗，玻璃上有雨水或雾气，窗外街灯虚化成光斑 | 眼平贴近窗 1–1.5 m 拍摄（成片窗距约 1.2 m） | 傍晚/夜间，室内暖、室外冷蓝 | 窗雨层与冷暖对比 |
| 图3（桌面道具） | 阅读桌、台灯、摊开的书、一杯热茶；书页避开可识别书名与封面 | 45° 或眼平，道具距镜头 1–1.5 m | 台灯暖光为主光，方向明确 | 桌面主体与暖光锚点 |
| 图4（材质蒸汽） | 旧木书架纹理、书脊色块、茶杯热气、玻璃水雾 | 近距特写 0.5–0.8 m | 暖侧光勾出蒸汽与木纹 | 材质与动态元素参考 |
| 图5（系列猫） | 同一只橘白猫趴在窗台/书架下/桌角的定妆照 | 猫眼同高，中景 | 暖台灯光或稳定柔光 | 跨期橘猫身份锚点 |

拍摄纪律：不拍入可识别的书名、封面、海报、品牌杯具与连锁书店标识；书页在参考图中可故意拍虚或翻到空白页。

### 5.3 主提示词（中文）

```text
【任务与素材绑定】基于图1（书店书架通道透视主参考）、图2（雨夜玻璃窗与雾气参考）、图3（台灯、摊开的书与热茶桌面参考）、图4（旧木、书脊色块与热茶蒸汽材质参考）、图5（橘白短毛猫定妆参考），生成《雨廊03·雨夜书店》180° VR180 双目立体雨声短片。图1绑定书架通道结构与引导线，图2绑定窗雨与冷暖对比，图3绑定桌面道具布局与台灯暖光方向，图4绑定木纹、纸页与蒸汽质感，图5绑定橘猫外观；不继承任何可读书名、封面文字、品牌标识、人物与水印。

【一句话概述】雨夜，观众坐在/站在一间独立小书店里眼平位置：前方1.2米的玻璃窗蒙着薄雾，雨水成痕滑落，窗外街灯化成冷蓝散景；身后与两侧深木书架延伸成引导线，前方桌上一盏暖黄台灯照亮一本摊开的无字书，一杯热茶升起缓慢白气，同一只橘白猫趴在窗边软垫上望向雨。

【全局设定】180° VR180 双目立体沉浸式写实短片，电影级实拍质感；机位眼高约1.6米、绝对水平、双镜头平行、地平线（窗沿与书架层板）平直；深焦；色板以旧木暖棕与米白纸页#EDE6D6为主，雨灰蓝#6E7F8D来自窗外阴冷夜色，台灯琥珀#E8A24B为核心暖光，墨绿#3E5641来自书架阴影；室内暖光与窗外冷蓝稳定对比，光源方向固定；玻璃雨痕、木纹、纸纤维、蒸汽与猫毛质感真实；安静、缓慢、可循环；单一连续无缝180°场景，边缘无接缝、无重复纹理、无畸变；左右眼完全一致，仅自然双目视差；书脊与书页只有抽象色块和模糊线条、无可读文字；猫与道具解剖稳定；无字幕、无水印、无logo；无人声、无对白、无音乐，只有雨打玻璃窗、偶发翻书声、轻微挂钟滴答与室内安静底噪。

【连续时间轴】
0–8秒（镜头S1 窗雨暖店）：中景，镜头锁定在店内靠窗位置，前方约1.2米的蒙雾玻璃窗占画面中央，雨水沿玻璃成痕缓慢滑落，窗外街灯与车灯化成冷蓝与琥珀散景；画面右侧暖黄书架与台灯渗入暖光，形成冷暖交界；视线先被玻璃上的雨痕与窗外光斑接住。
8–16秒（镜头S2 书架长廊）：中远景，镜头沿书架通道以几乎不可察的速度匀速前推约0.4米；两侧深木书架形成强烈引导线，书脊为不可读的暖棕、墨绿、米白色块，通道尽头一盏阅读灯亮着；最近书架边缘距镜头约0.8米作前景；视线沿书架引导线落到尽头台灯。
16–24秒（镜头S3 台灯书桌）：中近景，镜头锁定；前方约1.3米的木桌上，暖黄台灯照亮一本摊开的书（页面只有柔和抽象线条、无可读字），右侧一杯热茶的白气缓慢上升、形状自然变化；橘白猫趴在桌角距镜头约1.4米，尾巴轻搭桌沿；一个主动作：蒸汽持续上升、猫缓慢眨眼；视线在热茶白气、书页与猫之间由光线引导。
24–32秒（镜头S4 窗边猫望雨）：中景，镜头锁定；橘白猫趴在窗台软垫上、侧背对着镜头望向窗外雨幕，距镜头约1.4米；窗玻璃上雨痕与雾气在猫前方，室内暖光勾出猫的橘色轮廓，窗外冷蓝雨景包围；猫偶尔轻轻动耳；画面停在猫与雨窗同框、最适合循环的一帧。

【贯穿约束】每镜一个主动作、一种运镜；蒸汽与雨是唯一持续动态，速度低缓；不出现翻书的手、人物脸部与任何可读文字；关键主体在中央±35°安全区；三期统一色板前缀与同一只橘猫；左右眼在蒸汽、雨痕、猫毛与光影上完全一致、无闪烁变形。
```

> 拆段口径同 §3.3 末注：0–32 秒为累计主时钟，按 §5.6 镜头表 S1–S4 逐镜生成，每镜时间戳从 0 重置；S2 前推位移 0.4 m 是三期上限，仍须匀速。

### 5.4 English Prompt (full counterpart)

```text
[TASK AND REFERENCE BINDING] Using image 1 (perspective master of a bookstore aisle between bookshelves), image 2 (rainy fogged window glass), image 3 (desk with desk lamp, open book and hot tea), image 4 (materials: old wood, abstract book-spine color blocks, tea steam), image 5 (orange-and-white shorthair cat identity), generate the 180-degree VR180 stereoscopic rain ambience short "Rain Corridor 03 · Rainy Night Bookstore". Image 1 binds the shelf aisle structure and leading lines; image 2 binds window rain and warm-cold contrast; image 3 binds the desk prop layout and lamp direction; image 4 binds wood grain, paper and steam texture; image 5 binds the cat. Do not inherit readable titles, cover text, brand marks, people or watermarks.

[LOGLINE] On a rainy night, the viewer is at eye level inside a small independent bookstore: a fogged window about 1.2 m ahead carries slow rain streaks while street lamps outside dissolve into cold-blue bokeh; dark wooden shelves extend behind and beside into leading lines; on a front desk a warm amber lamp lights an open book with no readable text, a cup of hot tea rises slow white steam, and the same orange-and-white cat lies on a cushion by the window watching the rain.

[GLOBAL SETTING] 180-degree VR180 stereoscopic immersive photorealistic cinematic short; eye-level camera about 1.6 m, perfectly level, parallel twin lenses, straight horizon (window sill and shelf boards level); deep focus; palette of old warm wood brown and off-white paper #EDE6D6, rain blue-grey #6E7F8D from the cold night outside, amber #E8A24B lamp as the core warm light, deep moss green #3E5641 in shelf shadows; stable warm-interior versus cold-exterior contrast with fixed light direction; realistic glass rain streaks, wood grain, paper fibers, steam and cat fur; quiet, slow, loopable; one continuous seamless 180-degree scene with no edge seam, repeated texture or distortion; perfectly consistent left/right views with natural disparity only; book spines and pages show abstract color blocks and soft lines only, no readable text; stable anatomy for cat and props; no subtitles, no watermark, no logo; no voice, no dialogue, no music; rain on window glass, occasional page turn, faint clock ticking and quiet room tone.

[TIMELINE]
0-8s (S1 rainy window into warm shop): medium shot, locked camera near the window; the fogged glass about 1.2 m ahead fills the center as rain streaks slide slowly; outside street and car lights become cold-blue and amber bokeh; on the right the warm bookshelves and lamp bleed into frame creating a warm-cold boundary; gaze catches the rain traces and bokeh on the glass.
8-16s (S2 bookshelf aisle): medium-wide, camera pushes extremely slowly and steadily about 0.4 m down the aisle; tall dark wood shelves form strong leading lines with spines as unreadable warm-brown, moss-green and off-white blocks; a reading lamp glows at the far end; the nearest shelf edge is about 0.8 m away as foreground; gaze follows the shelf lines to the far lamp.
16-24s (S3 lamp desk): medium close shot, locked; on a wooden desk about 1.3 m ahead, a warm lamp lights an open book whose pages carry only soft abstract lines with no readable characters; to the right a cup of hot tea raises slow naturally shaped white steam; the orange-and-white cat lies on the desk corner about 1.4 m away with tail over the desk edge; one action loop: steam rises continuously while the cat blinks slowly; the light guides gaze among steam, pages and cat.
24-32s (S4 cat at the rainy window): medium shot, locked; the orange-and-white cat lies on the windowsill cushion in three-quarter back view looking out at the rain about 1.4 m away; rain streaks and mist on the glass sit in front of the cat; warm interior light outlines its orange fur while the cold blue rainy world surrounds it; the cat's ears move occasionally; end on the frame where cat and rainy window share the composition, ideal for looping.

[CROSS-CUT CONSTRAINTS] One action and one camera move per shot; steam and rain are the only continuous motion, both slow; no hands turning pages, no human faces, no readable text; key subjects stay in the central +/-35 degree safe zone; reuse the series palette prefix and the same cat; left and right eyes match exactly in steam, rain traces, fur and lighting with no flicker or morphing.
```

### 5.5 负面描述

固定核心块同 3.5（整段复用）。本期追加对症词：

```text
readable book titles, legible book covers, garbled book spines, random letters on pages,
floating books, magic glow, fantasy effects, collapsing shelves,
human hands, fingers, human face, close-up of hands,
open flame, candle fire, smoke alarm,
brand cup logo, chain bookstore sign, modern neon sign inside
```

### 5.6 镜头表

| 镜号 | 时长 | 画面与动作 | 运镜 | 主体距离 | 视线引导 |
| --- | --- | --- | --- | --- | --- |
| S1 窗雨暖店 | 8 s | 蒙雾玻璃窗雨痕滑落，窗外冷蓝散景，右侧暖书架渗入 | 锁定 | 窗玻璃约 1.2 m；窗外光斑 5 m+ | 玻璃雨痕 → 窗外散景 → 右侧暖光 |
| S2 书架长廊 | 8 s | 深木书架引导线，书脊色块，尽头阅读灯 | 匀速极缓前推约 0.4 m | 近书架边缘 0.8 m；尽头灯 2.5–3 m | 书架引导线 → 尽头台灯 |
| S3 台灯书桌 | 8 s | 台灯照亮无字摊开书，热茶白气上升，橘猫趴桌角慢眨眼 | 锁定 | 书/茶/猫约 1.3–1.4 m | 暖光下蒸汽 → 书页 → 猫 |
| S4 窗边猫望雨 | 8–10 s | 猫侧背趴窗台望雨，暖轮廓光 vs 窗外冷蓝雨幕，耳微动 | 锁定 | 猫约 1.4 m；窗约 1.2 m | 猫的轮廓 → 窗外雨幕 |

### 5.7 生成参数建议

- 同样先 480p/Draft 每镜 3–4 条；本期最高风险是**书页/书脊乱码**与**蒸汽形态**。草稿先放大检查所有文字平面；坚持"书页只有抽象线条"，若模型仍生成字符，改为合上书或书页焦外不可读，必要时后期加字。
- 蒸汽用低缓持续动态描述（"slow rising steam, natural shape"），避免"大量烟雾/浓烟"导致体积伪影与左右眼不一致；若蒸汽在两眼中形态跳变，降低蒸汽浓度或改为茶杯口一缕细白气。
- S2 前推是三期位移最大的一次（0.4 m），务必匀速且慢；草稿在头显/舒适预览中确认无加速感与书架边缘掠过的不适；书架前景 0.8 m 不得近于 0.5 m 底线。
- 声音建议后期铺"雨打玻璃窗"近层 + 室内安静底噪 + 偶发翻书声（自录）+ 极轻挂钟滴答；翻书声每 20–30 秒一次即可，避免节奏干扰专注。可制作 30/60 分钟循环雨声床作为长版或评论区/模板附加素材（注意只发布自己有权的音频）。
- 高规格母版头显验收重点：台灯是否造成眩光/焦点跳变、蒸汽与雨痕的双目一致性、书架垂直线水平、猫毛与猫脸稳定。

### 5.8 封面构图

取 S3 帧：暖黄台灯为中心光源，摊开的书与冒白气的茶杯在前景中下，橘猫在桌角形成第二视觉点，背景书架虚化为暖棕色块、窗雨冷蓝在侧后方；整体是三期最"暖"的一帧，与前两期的冷雨形成系列节奏。封面文字只放系列名小字；模板封面用"书店/窗边参考图 → 雨夜成片"对比帧。

### 5.9 发布文案（本人填写）

- **标题（15 字）**：`雨廊03｜雨夜书店180°暖光`
- **简介**：雨打在书店玻璃窗上，台灯、摊开的书、热茶和一只橘猫。把这段 180° 雨夜书店当成你的专注与睡前背景，可循环。模板已开放：上传一张书店、咖啡馆或窗边照片，做一间属于你的雨夜书店。AI 生成内容，已按平台规则标识。
- **话题标签（5 个）**：`#雨廊系列` `#雨夜书店` `#180度沉浸` `#VR180` `#助眠专注`
- 可选置顶评论："想要 30 分钟循环雨声版的话，评论区扣 1。"（长版与音频按平台规则另行发布或作为模板说明，不承诺站外导流）

### 5.10 做同款模板

- **作品级拍同款名**：`雨廊03｜雨夜书店 180° 暖光`
- **AIGC / 工作流模板名**：`雨廊03｜书店窗边照 → 雨夜暖光书店180°`
- **模板说明**：上传 1 张本人拍摄的书店/咖啡馆/图书馆/家中书架或窗边照片（眼平、横持、水平、暖光或傍晚最佳），可选桌面道具图与猫图；模板生成 4 个 8 秒镜头（窗雨暖店、书架长廊、台灯书桌、窗边猫望雨），180° 双目、约 32 秒、纯雨声与轻环境音；书页书脊无可读文字、无品牌、无人物；建议低清草稿选镜后出高规格；适合睡前、阅读、专注场景；默认开放拍同款与二次发布。
- **模板封面**：书店参考图与成片对比帧。

### 5.11 本期风险提示

- **IP**：独立书店、台灯、热茶、橘猫均为通用母题；不要复刻真实连锁书店、知名咖啡馆的标识与装修，不使用任何受版权保护的书名/封面作为参考或生成目标；不出现影视动漫中的经典书店场景名。
- **肖像**：本期不出现人物与手，从设计上规避手部畸变与肖像风险；若参考图含店员/顾客，重新拍摄或裁切。
- **晕动**：S2 书架前推 + 强引导线是三期最易产生运动感的镜头，必须匀速极缓并在头显验收；台灯高对比眩光可能引起不适，控制光源不过曝；建议观众坐姿观看。

---

## 六、发布与模板上线清单（全部本人操作）

> 以下每一步都需要账号本人在已登录的设备上完成；自动化流程只负责准备文件与文案，不代登录、不代授权、不代发布。

### 6.1 发布前自检（创作侧）

- [ ] 三期母版均已在 PICO 头显内验收：地平线水平、左右眼一致、180° 接缝干净、无闪烁/变形、无晕动。
- [ ] 画面无第三方 IP、商标、品牌 logo、可读乱码文字、可识别人脸；参考图均为自拍/自有/CC0 或已授权。
- [ ] 音频为自录或 CC0/已授权雨声，无版权音乐、影视原声、他人声音。
- [ ] 平台 AI 生成标识保留未遮挡；准备好外发平台所需的 AI 标注文案。
- [ ] 标题 ≤20 字、简介与 5 个标签按各期 3.9/4.9/5.9 填写；系列前缀与编号一致。
- [ ] 封面按各期构图导出，模板对比封面备好。

### 6.2 在 PICO Story / Story Studio 发布（本人操作）

1. 本人用豆包账号（手机号）登录 Story Studio（https://story.picoxr.com/ ）或 PICO 头显内 Story App；登录与验证码由本人完成。
2. 新建作品：上传高规格 180° 母版（或在 App 内用 Seedance Space 按本手册提示词生成），填写标题、简介、话题标签，选择封面。
3. 确认发布选项：发布 Story 会自动同步 PICO TV（以发布页实际文案与开关为准）；按需确认互动模块（点赞、收藏、做同款、关注）与 `allow_remix`（允许 remix/拍同款）开关为开启。
4. 提交后等待平台审核；若被拒（固定 6 类原因：违法、违背公序良俗、有害未成年人、自残、性内容、令人不适），按拒绝原因整改；被拒故事仅可设为仅自己可见，整改后可重新发布。
5. 发布成功后，本人在 App 内核对 PICO TV 同步状态、作品页标签与封面显示、头显内实际播放效果。

### 6.3 模板与"做同款"上线（本人操作）

1. 作品发布后，在 App 内用该作品的"拍同款"（createSameStyle）入口验证预填提示词与参考图流程，确认模板用户能拿到本手册的四段式提示词与全局约束。
2. 在 Story Studio 的工作流模板发布入口（节点画布）或 App 内 AIGC 模板入口创建模板：模板名用各期 3.10/4.10/5.10 的命名；说明写清参考图类型、建议档位（先 480p 草稿再高规格）、时长（4×8 秒约 32 秒）、输出格式（180° 双目）与声音（纯雨声）。
3. 上传模板封面（参考图→成片对比帧）与模板所需的示例参考图；确认模板中不含他人版权素材。
4. 注意协议机制：发布内容中的声音/对话/提示词等可供他人按"拍同款、参考图、AI 生成"使用并二次发布（协议 §9.6）；发布模板即默认开放 remix，因此只放入愿意开放的提示词与素材。
5. 三期模板命名保持 `雨廊01/02/03｜输入物 → 风格结果` 公式，便于系列聚合与官方"本周上新"类精选检索。

### 6.4 抖音授权与站外分发（本人操作）

1. 在 PICO App 内进入「关联抖音账号」，按 PICO 绑定手机号查找账号并走抖音开放平台授权链路；授权动作由本人在抖音侧确认。
2. 站外分发使用从母版导出的**平面 2D 版本**（单眼/平面投影或适当裁切），不要直接上传左右拼接画面；抖音/B 站/小红书/视频号发布时按各平台规则标注"AI 生成"。
3. 站外文案可复用各期简介，标签按平台习惯调整（如抖音加 `#AI视频` `#沉浸式` `#白噪音`）；不在文案中使用极限词（最、第一）与第三方 IP 专名。
4. 若参加社区活动需提交数据，由本人在每月 1–7 日按活动帖要求整理各平台 30 日播放截图并提交；奖金发放至本人抖音钱包。

### 6.5 社区活动与投稿（可选，发布前核对原帖当期规则）

以下为 2026-12-04 核查到的固定活动，规则与截止时间可能更新，投稿前本人打开原帖核对：

- **社区优质内容投稿新机制**（2026-12-01 启用，BBS 帖 7713739497896607744）：须 Space Pro 相关原创视频 + 论坛同步帖；参与奖 ¥10/稿、每人每月 ≤2 次；抖音/B 站/小红书/视频号按 30 日播放给 ¥30–5000 阶梯；每月 1–7 日交数据。《雨廊》作为 PICO Story 180° 原创内容可按当期"Space Pro 相关"口径判断是否符合，论坛同步帖由本人发布。
- **花样开箱第 1 期**（BBS 帖 7713832797911334922）：要求 ≥3 分钟、配音字幕、Space Pro 实拍（露产品或 OS6 界面），论坛【硬件区→PICO Space Pro】带话题【PICO Space Pro 花样开箱】，社媒带 `#PICOSpacePro`；投稿截止 2027-01-04 12:00，数据截图截止 2027-02-03；¥100 保底 + 加精 ¥200 + 四平台阶梯。本系列为 AI 生成雨景，**不满足"Space Pro 实拍"要求**；如要参加，需另拍本人 Space Pro 开箱/使用素材，不得用本系列 AI 片冒充实拍。
- 历史同类样本可参考 BBS「山海游漂流瓶挑战赛」帖 7417470175475695656 的评分与互动口径。

### 6.6 数据复盘（本人定期记录）

- 站内：每期播放、完播/循环、点赞、收藏、关注转化、做同款次数、模板使用量；收藏率与模板使用量是本系列核心指标。
- 站外：各平台播放、收藏、评论中的"求模板/求地点/求长版"点单；把高频点单反馈到下一期或新模板。
- 成本：记录每镜草稿条数、高规格条数与创作点消耗，校准"低清迭代轮次"预算。

---

## 七、系列风险总表

| 风险类别 | 具体场景 | 对策 |
| --- | --- | --- |
| 版权 / IP | 提示词或文案点名影视动漫工作室、角色、真实品牌、连锁书店/便利店、地标；使用版权音乐或网络参考图 | 只用公有领域母题与通用风格词；招牌文字全部模糊化；参考图自拍/自有/CC0；音频自录或 CC0；发布前对照协议 §5.1/§9.8 检查，模板名与文案不使用 PICO/Story 标识 |
| 肖像 / 声音 | 参考照含路人或家人正脸；使用他人猫照片、他人声音 | 拍摄避开正脸或取得书面/聊天记录授权；猫锚点用自有猫或授权图；不克隆任何人声；未成年人肖像声音须监护人授权 |
| AI 标识合规 | 删除/遮挡平台 AI 标识；外发未标注 | 保留平台标识；外发按抖音/B 站等规则显式标注；遵守《人工智能生成合成内容标识办法》及强制国标 |
| 晕动 / 舒适 | 地平线倾斜、摇镜、快速前推、双目不一致、接缝拉扯、近距物体 | 眼平 1.6 m + 水平仪；锁定为主、单镜一次 ≤0.4 m 匀速前推；主体 1–2 m、前景 ≥0.5 m；≥60 fps；头显验收；简介提示坐姿观看 |
| 生成瑕疵 | 接缝重复纹理、左右眼物体缺失/光影不一致、猫肢体畸变、文字乱码、蒸汽/雨丝闪烁 | 180 全局约束块 + 每镜锚点重复；低清先查四边与双目；对症负面词每次只加 3–5 个；修两次失败改设计（出画/远景/无字） |
| 成本 | 直接高规格抽卡，8K 一条数千创作点 | 480p/Draft 多轮选镜；Draft ID 原生重渲染；每镜高规格母版 1–2 条；全系列高规格条数预算化 |
| 平台规则 | 内容触红线被拒；模板 remix 开放后素材被二次使用；活动规则过期或口径不符 | 对照协议 12 类违法 + 11 类不良内容自查；只开放愿开放的提示词/素材；活动投稿前核对原帖与截止时间；不刷量、不搬运、不夸大 |
| 账号与发布安全 | 代登录、代发布、授权链路误操作 | 所有登录、抖音授权、发布、模板与活动投稿均由本人操作；代理只提供文案与清单 |

---

## 参考来源（公开资料，2026-12-04 核查）

**PICO Story 平台规则与入口**

- PICO Story 用户服务协议（2026-12-02 生效）：https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/Pico/981271d1-dc82-4825-972f-479153f4fd3d.html
- PICO AI 功能使用须知：https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/Pico/5838bf4f-d5aa-4560-8648-0d9c86389197.html
- PICO 侵权投诉及申诉指引：https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/Pico/a8aabd48-0d26-410c-b01f-f98ed45365f7.html
- 模型备案公示说明：https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/Pico/2c103a77-915c-4a86-9908-2dd6a701e70d.html
- Story Studio 官网：https://story.picoxr.com/
- BBS 社区优质内容投稿新机制帖：https://bbs.picoxr.com/post/7713739497896607744
- BBS 花样开箱活动第 1 期帖：https://bbs.picoxr.com/post/7713832797911334922
- BBS 山海游漂流瓶挑战赛（历史样本）：https://bbs.picoxr.com/post/7417470175475695656

**Seedance / 提示词与样片流程**

- 火山方舟 Seedance 2.5 系列提示词指南（官方）：https://ark.volcengine.com/region:cn-beijing/docs/seedance-2-5-prompt-guide
- 火山引擎 Seedance 2.0 提示词指南（官方）：https://docs.volcengine.com/docs/ark/seedance-2-0-prompt-guide?lang=zh
- Seedance 1.0 pro / pro-fast 提示词指南（官方）：https://www.volcengine.com/docs/82379/1631633
- Dreamina Seedance 2.5 Prompt Formula & Examples：https://dreamina.capcut.com/seedance/seedance-2-5-prompt
- Dreamina Seedance 2.5 Draft（480p 草稿 / 1080p 成片）：https://dreamina.capcut.com/seedance/seedance-2-5-draft
- Seedance 2.5 提示词指南（四段式框架）：https://docs.seedance.tv/zh/seedance-2-5-prompting-guide
- AI 视频生成失败症状与提示词修复：https://videosprompt.org/blogs/zh-CN/ai-video-generation-failures-prompt-fixes

**VR180 镜头语言与舒适度**

- Jeff Ewen 3D — VR180/沉浸式工作流：https://www.jeffewen3d.com/workflow/immersive.html
- Mixed News — 两位 VR180 导演访谈（距离、镜长、运镜）：https://mixed-news.com/en/shooting-vr-films-despite-motion-sickness-an-interview-with-two-vr-180-experts/
- 3DX360 — How to Record VR180 Videos：https://www.3dx360.net/blog/how-to-record-vr180-videos.html
- Insta360 支持 — 3D 视频拍摄教程：https://www.insta360.com/support/supportcourse?post_id=11543
- Microsoft Learn — Mixed Reality Comfort：https://learn.microsoft.com/en-us/windows/mixed-reality/design/comfort
- Apple Developer — Apple Immersive Video 规格：https://developer.apple.com/apple-immersive-video/
- arXiv — Less Cybersickness, Please（立体不一致与晕动）：https://arxiv.org/html/2406.09313v1
- Google — VR180 发布博客：https://blog.google/products-and-platforms/products/google-ar-vr/memory-machines-vr180-cameras-and-capturing-life-you-see-it/

**题材风向佐证（公开网页与 B 站接口快照，2026-12-04）**

- 笔吧评测室《我也要创作吗？》（PICO Story 创作成本与评论诉求）：https://www.bilibili.com/video/BV15Y1izxEHD
- B 站 4K 雨天白噪音矩阵：https://www.bilibili.com/video/BV12ecBzqEyf/
- B 站 8K 3D VR180 金阁寺自然沉浸片：https://www.bilibili.com/video/BV1kHLU6jE1i/
- 映维网/搜狐 — PICO TV 本周上新情绪向片单（含《听见下雨的声音》）：https://news.sohu.com/a/1094785018_213766
- 网易 — PICO Story / Space Pro 体验稿（官方"回到那一刻"演示与首发片单）：https://www.163.com/dy/article/LD7LHLUH051190RS.html
