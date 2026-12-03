# 《山海经·异兽巡游》PICO Story 180° 双目沉浸系列制作手册

> 适用平台：PICO Story 头显应用与 Story Studio 网页端（底层 Seedance Space，180° 双目沉浸生成）。
> 系列规模：共 **5 期**，每期 4 个镜头、单镜 7–8 秒，成片约 29–32 秒；先 480p 草稿多轮迭代，定稿只出 1–2 条原生高规格母版。
> 内容基调：东方上古神话、工笔重彩与宋代山水意境、温和祥瑞、壁纸级收藏画面、可模板化「做同款」。
> 核查日期：2026-12-04。平台规则、创作点价目、活动细则以本人账号内产品页面与 PICO 社区当期公告为准。
> 操作边界：登录账号、生成扣费、发布、同步 PICO TV、抖音授权、模板发布、活动投稿与奖金领取均由**本人操作**；本手册只提供可复制的提示词、清单与文案，不代登录、不代发布。

---

## 一、系列定位与目标观众

### 1.1 一句话定位

让《山海经》谱系里的上古异兽当观众的「180° 巡游向导」：观众以人眼高度站在东方山水之间，异兽从云雾、江海、月夜、昆仑、丹火中缓缓现身，在 1.5–2.5 米的舒适视距内与观众相遇，再匀速巡游远去。每集一只异兽、一种山水母题、一套主色，五集合起来是一座可以走进去的「上古异兽馆」。

- 系列中文名：**《山海经·异兽巡游》**
- 系列英文名：**`Shanhai Jing: Mythic Beasts — A VR180 Tour`**
- 固定命名前缀：`山海经异兽巡游0X｜集名`（发布标题均 ≤20 字，见各期）。
- 更新节奏建议：每周固定一天晚间发布（工作日 19:00–23:00 或周末 10:00–12:00 加发），固定前缀培养追更；五期顺序即本手册顺序，第 01 期鲲鹏做传播钩子，第 05 期帝江做亲子与收藏收口。

### 1.2 为什么是这五只

| 期 | 异兽 | 视觉母题 | 选它的理由 |
| --- | --- | --- | --- |
| 01 | 鲲鹏 | 北冥深海 → 金色云海，鱼鸟化形 | 「鲲→鹏」是国民度最高的上古奇观，前后反差天然适合短视频前三秒钩子；化形用硬切+云雾表现，规避 AI 融变瑕疵 |
| 02 | 九尾狐 | 青丘月夜竹林，九尾如月 | 山海经搜索量最高的异兽之一；汉代祥瑞九尾路线温和仙气，适合女性向、国风与收藏人群 |
| 03 | 应龙 | 雷泽雨幕，有翼行雨之龙 | 命中国风龙与「行雨」母题；有翼龙区别于西方恶龙与常见现代龙造型，雨幕是 180° 纵深的最佳载体 |
| 04 | 白泽 | 昆仑玉台云海，知万物的瑞兽 | 「能言、知万物」承接图鉴/知识感，金色线描万物剪影是独有的视觉记忆点；玉白松石色与前四期拉开色板 |
| 05 | 帝江 | 天山丹霞黄昏，六足四翼无面歌舞 | 原文画面感极强（黄囊、丹火、六足四翼、无面目、识歌舞），圆润温暖最适合亲子与壁纸收藏；无面目设计反而规避恐怖谷与肖像风险 |

五期覆盖冷蓝（鲲鹏）、月白青（九尾）、雨青墨（应龙）、玉白金（白泽）、丹火暖（帝江）五套主色，场景与光线互不重复，但共用同一套镜头、距离与风格锁定块，保证系列一眼可辨。

### 1.3 目标观众

1. **PICO / VR 沉浸内容早期用户**：PICO Story 随 Space Pro 于 2026-12-02 发布，站内原生作品极少，用户渴求「真正适合头显」的 180° 内容；本系列严格执行水平机位、舒适距离、慢运镜与头显验收，主打不晕、可反复观看。
2. **国风与传统文化受众**：抖音/B 站「山海经」相关内容已被反复验证为亿级播放品类（AI 山海经短片单条点赞数百万、话题播放破亿），公版文本零版权风险，且与 PICO TV 首发片单中的国风神话短剧同赛道。
3. **收藏与氛围陪伴型用户**：壁纸级对称构图、自然声与空间音频、无台词跨语言，适合循环播放与截图收藏；情绪氛围类内容在工具/教程之外是收藏率最高的品类。
4. **亲子家庭**：五期全部走祥瑞、温和、可爱路线，无惊悚、无危险模仿；第 05 期帝江尤其适合家长陪同观看，可延伸「给孩子讲山海经」的小红书/视频号内容。
5. **创作者与「做同款」用户**：每期沉淀一个预填模板，观众可替换异兽名、上传自己拍的山水/材质参考图生成自己的异兽巡游；模板使用量与拍同款数是 Story 站内权重与涨粉的核心指标。

### 1.4 出处考据与版权口径（重要）

- **九尾狐**出自《山海经·南山经》青丘之山；汉代画像石与祥瑞传统中九尾狐为祥瑞形象（常与西王母、白兔、蟾蜍同框），本系列取汉代祥瑞路线，不做妖媚恐怖路线。
- **应龙**出自《山海经·大荒东经》《大荒北经》，是「有翼曰应龙」、主行雨的龙。
- **帝江**出自《山海经·西山经》天山：「其状如黄囊，赤如丹火，六足四翼，浑敦无面目，是识歌舞，实惟帝江也。」
- **鲲鹏**出自《庄子·逍遥游》，**并非今本《山海经》原文**；因「北冥—化鹏」与山海异兽同属先秦上古神话谱系、大众认知中与山海经强关联，纳入本系列，并在发布文案与资料中如实标注出处。
- **白泽**不见于今本《山海经》，出自上古祥瑞传说与《抱朴子》等文献、敦煌《白泽精怪图》残卷及后世《白泽图》传统，特征是「能言、知万物之情」。
- 以上古籍文本均已进入公有领域。系列以「山海经」为品牌母题，**每期文案标注真实出处**；所有异兽造型均为依据文字描述与汉代画像石、帛画、敦煌残卷、宋代山水的原创设计，不复制任何现代影视、动画、游戏中的具体角色形象。

### 1.5 系列成功指标（运营口径）

- 单期：完播率、点赞/收藏比（氛围奇观类重点看收藏）、评论中「下一只想看谁」点单数、做同款使用数。
- 系列：固定前缀带来的主页追更与关注转化、五个模板的累计使用量、PICO TV「本周上新」/精选收录。
- 外溢：抖音/B 站/小红书/视频号 30 日播放与 PICO 社区月度投稿阶梯数据；用系列样片邮件申请 PICO 视频创作者激励计划（长期收 VR180/互动叙事内容）。
- 站内无分成，所有收益预期放在外站平台激励、PICO 社区现金活动与创作者计划上，不为单条高规格母版做超预算投入。

---

## 二、视觉一致性锁定（全系列每集复用）

> 纪律：以下前缀与约束块在**每一期、每一镜**的提示词开头原样粘贴；角色锚点文字每期重复；定妆参考图全系列复用同一组。单变量迭代时只改一处，不重写风格块。

### 2.1 全局风格前缀（中文，直接粘贴）

```text
180度 VR180 双目立体沉浸式视频，东方上古神话美学：宋代山水构图与工笔重彩矿物颜料质感融合，带绢本肌理与汉代壁画颗粒，云气线条取汉代画像石；色板以绢黄、墨色、石青、赭石为主，金箔色仅用于光边与纹饰点缀。相机为观众眼高约1.6米，绝对水平，双镜头平行，地平线平稳位于画面下三分之一；固定机位或极缓慢匀速向前推进，无旋转、无横摇、无快速横移、无加速冲刺。主兴趣主体位于前方中央安全区，关键锚点（兽首、眼睛、前爪或光核）距镜头1.5–2.5米；异兽的巨大尺度通过远山、云雾、水面与环境层次表现，焦点平面稳定在1.25–2.5米，深焦、少换焦；前景—中景—后景三层景深，道路、小径、云桥、岩壁层理等引导线指向画面中央；关键动作与主体避开180度左右边缘接缝带。单一连续无缝的180度场景，左右边缘无接缝、无重复纹理、无拉伸畸变。左右眼画面完全一致：同一场景、同一光照、同一物体位置，仅保留自然双目视差，无单眼物体缺失、无光影材质差异、无逐帧闪烁。异兽解剖结构稳定、比例自然，动作低缓连续，一镜只做一个主动作、只用一种运镜。无字幕、无文字、无水印、无logo，无闪烁、无跳帧、无变形、无融变。
```

### 2.2 Global style prefix (English, paste as the opening block)

```text
180-degree VR180 stereoscopic immersive video, ancient Chinese mythology aesthetic: Song-dynasty landscape composition fused with gongbi heavy-color mineral-pigment painting, silk texture and Han-dynasty mural grain, cloud lines inspired by Han stone-relief carvings; palette dominated by silk yellow, ink black, azurite blue and ochre, with gold-leaf color only on light edges and ornament. Camera at standing eye height about 1.6 m, perfectly level, parallel dual lenses, horizon steady in the lower third of the frame; locked-off camera or extremely slow steady forward dolly only; no rotation, no pan, no fast lateral move, no acceleration. The hero subject stays in the central front safe zone, with the key anchor (head, eye, forepaw or light core) 1.5-2.5 m from camera; colossal scale is conveyed through layered distant mountains, clouds and water; stable focal plane at 1.25-2.5 m, deep focus, no focus pulls; foreground-midground-background depth with leading lines (paths, trails, cloud bridges, rock strata) converging on center; key action and subject kept away from the left/right 180-degree seam band. One continuous seamless 180-degree scene with no seam, repeated texture or stretch at the edges. Left and right eye views are perfectly consistent: identical scene, lighting and object placement, natural binocular disparity only; no missing element in either eye, no lighting or material mismatch, no frame flicker. Stable creature anatomy and natural proportions; slow continuous motion; one main action and one camera move per shot. No subtitles, text, watermark or logo; no flicker, frame jumps, distortion or morphing.
```

### 2.3 全系列色板

| 色名 | HEX | 用途 |
| --- | --- | --- |
| 绢黄 | `#E8DCC0` | 绢本底色、高光层次、后期系列印章卡底色 |
| 墨色 | `#1C1A17` | 轮廓线、岩壁与暗部 |
| 石青/青金 | `#2E5A88` | 全系列主冷色：夜空、深水、龙鳞、远山 |
| 赭石 | `#A85A32` | 暖色岩土、腹甲、漆器、建筑木色 |
| 朱砂 | `#B5341F` | 丹火、印章、少量强调点 |
| 金箔 | `#C9A24B` | 轮廓光、纹饰、云隙光、封面标题字 |

各期主导色（在母版中明确写出）：

- 01 鲲鹏：玄青 `#16263B` + 北冥蓝 `#2E5A88` + 晨曦金 `#C9A24B` + 赭石 `#A85A32`。
- 02 九尾狐：月白 `#EDE8DC` + 银青 `#9FB4C4` + 竹青 `#5E7F6E` + 墨 `#20241F` + 尾尖狐火淡青 `#8FD8D2`。
- 03 应龙：墨云 `#232A33` + 雨青灰 `#6E8494` + 泽水 `#33505E` + 龙鳞青金 `#3E7C8C` + 金 `#C9A24B` + 腹甲赭 `#9C5A38`。
- 04 白泽：玉白 `#F2EFE6` + 松石绿 `#7FA6A0` + 远山黛 `#46606B` + 晨光金 `#D8B36A` + 玉角透青 `#CFE6E2`。
- 05 帝江：黄囊暖黄 `#E8B84B` + 丹火赤 `#D9532B` + 朱砂 `#B5341F` + 丹霞红 `#A8442C` + 暮色紫褐 `#4A2E33` + 光尘金 `#F2C76B`。

### 2.4 光线锁定

- 全系列统一「一个主光源 + 柔和体积光 + 低对比补光」，主光方向固定在**左前方 45°**（每期可随场景改变光源性质，但方向与软硬一致），避免跨镜光影跳变。
- 每期一个光源母题：01 黎明晨曦侧逆；02 低悬月光+尾尖冷青光；03 云隙冷白光+雨幕散射；04 昆仑日出金白漫射；05 丹霞黄昏暖红+帝江体内丹火。
- 所有自发光（狐火、丹火、玉角、光尘）必须**缓慢呼吸式明暗**，周期 ≥2–3 秒；**禁止频闪、闪电连续闪光、快速明暗切换**（光敏与晕动双重风险）。雷雨期只允许远处云内柔和光。
- 避免硬阴影与高反差死黑；暗部保留矿物颜料颗粒与层次。

### 2.5 镜头高度与主体距离预算

- 机位统一观众眼高 **约 1.6 米**（站立观看口径；坐姿头显约 1.2 米时由头显自身高度适配，提示词不写坐姿）。
- 地平线保持画面下三分之一；主内容落在地平线下 0–35° 区域；需要出现月亮/落日时，压在远处山脊线上、仰角 ≤10°，不引导观众长时间仰视。
- 异兽的「兴趣锚点」（兽首/眼睛/前爪/光核）距镜头 **1.5–2.5 米**为核心舒适区；建立镜头可放到 5–10 米用环境表现尺度，但每个镜头都要有一个清晰的中近景锚点。
- 任何物体不得近于 0.4 米；前景枝叶/光尘最近控制在 0.8 米以外且不遮挡中央主体。
- 避免物体沿深度来回移动；单向匀速接近或远去即可，接近后必须停稳或切镜。

### 2.6 运镜与节奏纪律

- 首选固定机位；需要运动时只用慢速口径，并在提示词中写明 `slow steady forward dolly`：
  - **微位移前推（默认）**：单镜位移 ≤0.3–0.4 m、用时 7–8 秒（等效约 0.04–0.06 m/s，慢到几乎不可察）；各期逐镜句中的「极缓匀速前推约 0.3 m」即此口径，9 秒镜次位移仍 ≤0.4 m；
  - **同向跟随（仅明确设计的跟随镜，如第 02 期镜3）**：相机与主体保持约 2 m 恒定距离，速度与异兽在片中的极慢步速一致、不得快于主体，只沿小径同向直线，不横移、不摇镜；若跟随镜出现竹林边缘接缝或横移感，改固定机位让主体自行走远。
- 禁止：摇镜/甩镜、旋转、横移跟拍、加速冲刺、手持抖动、变焦推拉、快速环绕。
- 单镜 7–8 秒只完成一个动作闭环（现身 → 停步对视 → 转身巡游 → 收尾致意，按各期镜头表）；动作低缓，主体运动与镜头运动不同时加速。
- 镜间默认**硬切**；鲲→鹏的化形用硬切+云雾/光隙过渡，不写 morph。若用平台续写拼接，拼接点前段删约 6 帧、后段删约 1 帧（Seedance 官方指南口径）。
- 帧率优先 60fps，档位支持时选 90fps；每集成片在头显内完整看一遍做晕动验收。

### 2.7 异兽一致性资产（先定妆、后成片）

每只异兽在正式分镜前，先用 §2.1 前缀 + 该期母版生成 **2–3 张定妆锚点图**（正面 45°、侧面全身、局部细节），低清即可，选定后：

1. 作为 `图1–图3` 在该期全部镜头中按编号绑定上传，文本写明「图1=主角外观，全程一致」；
2. 角色身份用 5–7 项文字锚点在每镜提示词中重复（如九尾狐：月白长毛、恰好九条尾巴、尾尖淡青狐火、琥珀色眼、耳尖银灰、体型如成年狐、无服饰）；
3. 系列共用一套山水/云气/绢本质感参考图，保证五期同属一个世界；
4. 跨集不串角色：同一画面只有本期一只异兽，明确写「同一画面仅一个对应神兽，无分身、无重复个体」。

### 2.8 IP 隔离禁区（提示词、模板名、封面字均遵守）

- 只使用古籍文字描述与公有领域古画/拓片/壁画的气质，**不把任何现代影视、动画、游戏、短视频中的神话角色造型作为参考图或提示词参照**；不点名任何在世导演、工作室或作品。
- 风格用通用词表达：「东方工笔重彩」「宋代山水意境」「汉代画像石线条」「敦煌壁画色彩」「矿物颜料质感」；不写「某某风」「某作品同款」。
- 排除现代类型化造型：日式动漫大眼萌系、美式写实怪兽、西方恶龙（蝙蝠膜翼+喷火+恶魔角）、Q 版盲盒塑料感、现代卡通吉祥物（尤其无面圆身的帝江要主动排除任何知名黄色胶囊/圆胖卡通角色的相似感）。
- 标题、模板名、提示词中不出现 PICO/Story/picoxr/picovr 商标与第三方 IP 专名；社媒话题标签按发布时官方活动帖要求使用官方话题。

---

## 三、通用制作流程与生成参数纪律

### 3.1 七步流水线（每期重复）

1. **考据与清单**：按该期「参考图拍摄清单」拍本人实拍参考或取公有领域数字资源；整理 1–4 张绑定图并编号。
2. **定妆锚点**：用全局前缀+本期母版低清生成 2–3 张异兽定妆图，选定一组（造型、色板、数量锚点一次锁死）。
3. **低清草稿抽卡**：每镜先用 480p/5 秒出 3–4 条草稿，按 3.3 验收表筛镜头；全期草稿控制在每镜 6–10 条以内。
4. **单变量迭代**：第一轮只验主体造型与肢体/尾巴数量；第二轮验运镜平稳、接缝与左右眼一致；第三轮验光线、动作节奏与氛围。同一问题修补两次仍失败就改设计（如让翼/爪出画、改中远景、简化动作），不继续耗点。
5. **高规格母版**：草稿方向选定后，用样片/Draft 任务 ID 发起原生高规格重渲染（复用提示词、参考图、seed、画幅、时长；是重新推理而非放大），每镜只出 1–2 条母版。
6. **剪辑与声音**：4 镜硬切组接（必要时按删帧口径拼接）；加空间音频与环境声；音乐只用原创、CC0 或平台授权曲库，AI 生成音乐按平台规则标识；片尾可在剪辑阶段加 1.5 秒系列印章式标题卡（用自写字体或开源书法字体，**不在 AI 画面内生成文字**）。
7. **头显验收 + 发布**：本人戴头显完成 3.3 验收，选封面帧，按第五章清单本人发布并存模板。

### 3.2 参数建议总表

| 环节 | 建议档位/参数 | 说明 |
| --- | --- | --- |
| 画幅模式 | 180° 双目沉浸 / VR180 模式（以 Story App 与 Studio 实际档位名称为准） | 不选普通平面 16:9；确认产物为双目立体 |
| 单段时长 | 草稿 5 秒；母版每镜 7–8 秒 | 一镜一个动作闭环；平台单段上限以产品页为准（Seedance 2.5 口径直出最长 30 秒，长片仍建议拆段） |
| 分辨率 | 草稿 480p；定稿原生 1080p 或 Story 最高规格档 | 官方样片模式口径：480p 选镜头、凭 Draft ID 原生出 1080p；Draft ID 有效期约 7–14 天 |
| 帧率 | 优先 60fps，支持时选 90fps | 高帧率显著降低 VR 晕动 |
| seed | 选定方向后固定 seed，单变量改提示词 | 跨镜复用定妆参考图与同一风格块 |
| 参考素材 | 每段绑定 1–4 张图，按上传顺序编号并文本绑定 | 写清「参考什么、不继承什么」；参考图清晰、光线稳定优于反复写「保持一致」 |
| 运镜强度 | 最低档/缓慢；主体动作慢 | 避免快速主体+快速运镜叠加 |
| 创作点预算 | 生成前核对「预计消耗 N 创作点」；失败任务自动返还 | 社区实测一条 8K 级视频约 5000+ 创作点，**一切价目以本人账号价目页为准**；五期高规格预算先做总额规划 |

### 3.3 草稿与母版验收表（头显内逐项过）

- [ ] 180° 左右边缘带：无接缝、无重复纹理、无拉伸、无异常模糊。
- [ ] 左右眼对比：无物体只在一只眼出现、无光影/材质/颜色差异、无逐帧闪烁。
- [ ] 地平线水平、双视口无垂直错位；无摇镜/旋转/抖动。
- [ ] 主体锚点距离舒适（约 1.5–2.5 米，无 <0.4 米物体）；自己连续观看 2 分钟无眩晕、无眼胀。
- [ ] 异兽数量锚点正确（九尾恰好九条、应龙四足双翼、白泽单角狮身无翼、帝江六足四翼无面目等），无多肢/并肢/融肢。
- [ ] 无乱码文字、无意外字幕/水印/logo、无现代物件穿帮。
- [ ] 光线无频闪；自发光呼吸平缓。
- [ ] 封面帧在中央 1:1 安全裁切内主体完整、对比清晰。

---

## 四、五期执行卡

> 每张执行卡的使用方法：生成任一镜头时，提示词 = **§2.1 中文全局前缀**（英文版用 §2.2）+ 本卡「主提示词母版」+ 该镜「逐镜追加句」；负面描述直接粘贴本卡代码块。镜头表与逐镜句一一对应。

### 第 01 期｜《北冥鲲鹏》

**出处**：《庄子·逍遥游》（先秦公版，非今本《山海经》；系列品牌母题下的上古神物）。
**发布标题（13 字）**：`山海经异兽巡游01｜北冥鲲鹏`
**30 字简介**：北冥之鱼化而为鹏，翼若垂天之云。立于海岸晨雾中，看鲲鹏缓缓巡游过眼前。

#### 参考图拍摄清单

| 参考用途 | 拍什么 | 角度/机位 | 光线与要点 |
| --- | --- | --- | --- |
| 北冥海岸场景 | 清晨海边礁石、浪涛、海平线、潮间带 | 三脚架，机位约眼高 1.5–1.6 米，开网格保持水平，用 1× 主摄避免广角畸变；另拍一组贴水面 0.3 米低机位浪丝（仅作材质参考） | 日出前 20 分钟蓝调 + 日出后侧逆光；拍 3–5 张不同潮位；关闪光灯 |
| 云海与翼状云 | 高处俯拍云海；海边仰拍被朝阳镶边的云带；长焦压缩的长条云 | 俯拍机位高于云面；仰拍时地平线入画且水平 | 黄金时刻侧光，云边金、云底蓝灰；可录 10 秒云流视频作运动参考 |
| 鳞纹/水纹/羽毛材质 | 水面长曝光浪丝；博物馆青铜器、漆器上的云雷纹（展陈自拍、遵守馆规）；鸟类羽毛微距 | 纹样正面平视、无反光；羽毛用微距或 2× 长焦 | 阴天散射光或柔光；拍展柜纹样时镜头贴玻璃避反光 |
| 公版风格参考 | 宋代山水（如《千里江山图》《潇湘奇观图》一类）、汉代画像石大鸟/鱼纹拓片的开放数字高清图 | 数字图存档编号，不翻拍屏幕 | 优先博物馆/图书馆公有领域或 CC0 资源；只作风格绑定，不直接当首帧 |

#### 主提示词（中文母版）

```text
【素材绑定】图1=鲲鹏原创定妆锚点（先按本提示词单独生成2–3张定妆图并选定：鲲为青黑色巨鱼，鳞甲带先秦青铜器云雷纹，鳍如流云、尾宽缓；鹏为玄青色巨鸟，羽翼边缘金褐，羽片有工笔重彩层次；鲲与鹏共享同一组云纹与金褐配色）；图2=北冥海岸礁石参考（本人实拍，只取地形、海雾与光线）；图3=宋代山水与汉画像石云气风格参考（公有领域）；图4=羽毛与水纹材质参考。只参考构图、材质与气质，不继承任何现代影视、动画、游戏中的鲲鹏造型。
【一句话概述】180°双目沉浸短片《北冥鲲鹏》：观众站在先秦气象的北冥海岸，黎明蓝调海雾中，巨鲲如移动的青黑岛屿缓缓游近；硬切至金色云海，化而为鹏的巨鸟展翼滑翔而来，翼若垂天之云，最终没入晨曦云隙。
【场景与美学】东方上古神话美学，宋代山水构图＋工笔重彩矿物颜料质感＋汉代画像石云气线条，绢本肌理与壁画颗粒；色板：玄青#16263B、北冥蓝#2E5A88、赭石#A85A32、绢黄#E8DCC0、晨曦金#C9A24B；冷蓝黎明过渡到金色日出，主光为左前45°晨曦侧逆光，体积光穿过海雾与云层，柔和无硬阴影。
【角色一致性锚点】全片只有一只鲲鹏、同一角色；鲲阶段：青黑鳞身、青铜云雷纹、宽鳍长尾、眼神温和；鹏阶段：玄青羽翼、金褐羽缘、翼面云纹与鲲鳞纹同源、头颈有力但不凶猛；鲲到鹏用硬切加云雾光隙表现，不做鱼鸟融变。
【节奏】全片4镜、每镜7–8秒；每镜一个主动作、一种运镜（固定或极缓匀速前推）；动作低缓连续；镜间硬切。
【声音（如平台支持音频提示）】低频海浪、远处风声、悠长的鹤鸣般鹏鸣（原创音色，不模仿任何影视音效）；无歌词、无对白、无现成音乐。
```

**逐镜追加句**（接在母版后，每镜单独生成）：

- 镜1（7 秒）：`第1镜：黎明蓝调北冥海岸，固定机位、地平线水平；海雾漫过水面，画面中央地平线下，巨大鲲背如青黑色岛屿缓缓隆起并匀速向镜头游近，本镜兴趣锚点鲲背距镜头3–5米；前景礁石、中景雾海、远景山影三层景深，视线集中在中央鲲背与雾中微光。`
- 镜2（7 秒）：`第2镜：鲲首从海雾中浮出，青黑鳞面与云纹须鳍清晰，鲲眼温和位于中央安全区、地平线下约10°，锚点距镜头约2.5米；鲲匀速缓慢下潜，水面旋起薄雾与云气向上蒸腾；镜头极缓匀速前推约0.3米，不仰拍。`
- 镜3（8 秒）：`第3镜：硬切到云层之上的金色晨曦，玄青大鹏自前方云海中匀速滑翔而来，鹏首居中，双翼舒展如垂天之云、翼缘金褐逆光透亮；鹏首与最近翼缘锚点距镜头2–3米，翼身向远处延伸，关键头部与羽纹全部在中央±60°内、不碰左右边缘；固定机位。`
- 镜4（7 秒）：`第4镜：大鹏滑翔远去，没入画面中央的金色云隙，翼影在云面投下缓慢移动的云纹；金光铺满云海，中央留明亮云门；固定机位，地平线保持下三分之一，不引导仰视。`

#### English prompt (master + shot lines)

```text
[Asset binding] Image 1 = original Kunpeng anchor sheet (first generate 2-3 turnaround images and lock one: Kun is a blue-black giant fish with bronze-age cloud-thunder scale patterns, cloud-like broad fins and a slow wide tail; Peng is a deep azure giant bird with gold-brown feather edges and gongbi mineral-pigment layering; both stages share the same cloud motifs and gold-brown palette). Image 2 = my photographed northern-sea coast and rocks (terrain, mist and light only). Image 3 = public-domain Song landscape and Han stone-relief cloud-line references. Image 4 = feather and water-texture references. Borrow composition, material and mood only; never inherit any modern film, animation or game Kunpeng design.
[Premise] A 180-degree stereoscopic immersive short "Kunpeng of the Northern Darkness": the viewer stands on a pre-Qin-style northern sea coast at blue-hour dawn; through sea mist the giant Kun rises like a moving blue-black island and glides closer; a hard cut to a golden cloud sea reveals the transformed Peng gliding toward camera with wings like hanging clouds, finally vanishing into the dawn light gap.
[Look] Ancient Chinese mythology aesthetic; Song landscape composition with gongbi heavy-color mineral pigment, silk texture and Han mural grain; palette deep azure #16263B, northern-sea blue #2E5A88, ochre #A85A32, silk yellow #E8DCC0, dawn gold #C9A24B; cold blue pre-dawn shifting to golden sunrise; key light from front-left 45 degrees as soft dawn side-back light with volumetric rays through mist; no harsh shadows.
[Character anchors] One single Kunpeng in the whole film; Kun: blue-black scaled body, bronze cloud-thunder patterns, broad fins, long tail, gentle eye; Peng: deep azure wings, gold-brown edges, wing cloud patterns matching Kun's scales, strong but not ferocious head; the transformation is shown by hard cut plus cloud/light gap, never a fish-to-bird morph.
[Pacing] Four shots of 7-8 seconds; one main action and one camera move per shot (locked-off or extremely slow steady push-in); slow continuous motion; hard cuts.
[Audio] Low ocean waves, distant wind, a long crane-like Peng call with original timbre; no lyrics, no dialogue, no existing music.
[Shot lines]
S1 (7s): Blue-hour northern coast, locked level camera; through sea mist the Kun's back rises in the central lower frame like a blue-black island and glides slowly toward camera, anchor 3-5 m away; reef foreground, misty sea midground, mountain silhouettes background; gaze on the central back.
S2 (7s): Kun's head emerges from mist, blue-black scales and cloud-pattern barbels clear, gentle eye in the central safe zone about 10 degrees below horizon, anchor about 2.5 m; Kun dives slowly at constant speed while mist and cloud vapor rise; camera pushes in only about 0.3 m at a very slow steady pace; no tilt up.
S3 (8s): Hard cut to golden dawn above the cloud sea; the deep azure Peng glides toward camera at constant speed, head centered, wings spread like hanging clouds with glowing gold-brown edges; head and nearest wing edge 2-3 m away; all key detail within the central 120 degrees, away from edge seams; locked camera.
S4 (7s): Peng glides away into the central golden light gap, its shadow moving slowly across cloud surfaces; golden light fills the cloud sea with a bright central gate; locked camera, horizon stays in the lower third.
```

#### 负面描述（每镜直接粘贴）

```text
接缝、180度边缘重复纹理、边缘拉伸畸变、左右眼不一致、单眼物体缺失、光影材质矛盾、逐帧闪烁、跳帧、变形、融变、鱼鸟半融的混合怪物、鲲与鹏同时作为两个独立生物同框、多余肢体、畸形鳍翼、融合羽毛、重复角色、分身、两个头、快速摇镜、手持抖动、旋转、快速推进、急加速、频闪、强光闪烁、乱码文字、随机字符、字幕、水印、logo、现代建筑、现代服饰、电线车辆、塑料玩具感、Q版盲盒感、日式动漫大眼、美式写实怪兽、机械翼、与现有影视/动画/游戏鲲鹏造型相似。
negative: seam at 180 edge, repeated texture, stretched edge, mismatched left/right eye, missing element in one eye, inconsistent lighting, flicker, frame jump, distortion, morphing, half-fish half-bird fused monster, Kun and Peng as two separate creatures in one frame, extra limbs, deformed fins or wings, fused feathers, duplicate creature, two heads, fast pan, camera shake, rotation, zoom rush, acceleration, strobing light, garbled text, random glyphs, subtitles, watermark, logo, modern objects, chibi toy look, anime big eyes, photorealistic monster, mechanical wings, resemblance to existing film or game Kunpeng designs.
```

#### 镜头表

| 镜 | 时长 | 画面与动作（一个主动作） | 运镜 | 主体距离 | 视线引导 |
| --- | --- | --- | --- | --- | --- |
| 1 | 7s | 蓝调海岸雾起，鲲背如岛缓缓隆起、匀速游近 | 固定，水平 | 鲲背锚点 3–5m（由远及近） | 中央地平线下鲲背 + 雾中微光 |
| 2 | 7s | 鲲首浮出、温和对视后缓慢下潜，云气升腾 | 极缓匀速前推约 0.3m | 鲲首 2.5→2m | 鲲眼居中、地平线下约 10° |
| 3 | 8s | 硬切金色云海，大鹏展翼滑翔而来 | 固定 | 鹏首/翼缘 2–3→2m | 鹏首居中，翼线收在中央 ±60°，云隙金光 |
| 4 | 7s | 鹏远去没入中央云隙，翼影扫过云面 | 固定 | 鹏影 3m 渐远至 10m+ | 中央金色云门与云纹 |

#### 生成参数建议

- 模式选 180° 双目沉浸；4 镜分别生成，草稿先 480p/5s，每镜抽 3–4 条。
- 迭代重点：第 1 轮锁「鲲/鹏同一云纹配色」与鱼鸟造型原创性；第 2 轮查镜 3 大展翼是否触发边缘接缝与翼膜畸变；第 3 轮查蓝调→金色的跨镜光线连续性（靠固定色板与主光方向）。
- 镜 3 翼展最大，若高规格草稿出现翼尖贴边/接缝伪影，改为「翼尖收在画面内、翼身向画外延伸」或把鹏整体推远半档。
- 选定后凭 Draft ID 出原生高规格，每镜母版 ≤2 条；生成前核对创作点消耗，五期统一做点数预算。
- 帧率优先 60fps；成片头显验收重点看镜 2 双眼一致性与镜 3 边缘。

#### 封面构图

选镜 3 高规格关键帧：金色云隙中鹏鸟正面滑翔、鹏首位于画面正中略偏上，双翼形成对称大弧线但翼尖不贴 180 边缘；画面下方保留一小块北冥深蓝与鲲背云纹剪影，形成「鱼→鸟」呼应。后期在封面上方或左下加单行集名「北冥鲲鹏」（大字、单行、≤4 字主体，金箔色开源书法字 + 绢黄底印章式系列标），同时导出中央 1:1 安全裁切版。

#### 发布文案（本人在 Story App / Studio 填写）

- 标题（≤20 字）：`山海经异兽巡游01｜北冥鲲鹏`
- 简介：`北冥之鱼化而为鹏，翼若垂天之云。立于海岸晨雾中，看鲲鹏缓缓巡游过眼前。你最想让下一只哪只异兽当向导？`
- 话题标签（5 个）：`#山海经异兽巡游` `#鲲鹏` `#北冥` `#VR180沉浸` `#国风治愈`

#### 做同款模板

- **模板名**：`山海经·鲲鹏巡游（180°国风）`
- **模板说明**：预填 §2 全局 180 风格块、鲲鹏四段式母版与 4 镜分镜时间轴、通用负面块；使用者上传 1–3 张自己拍的海岸/云海/水纹参考图（或公有领域古画），可把主角替换为任意上古神兽并改色板；输出 4 段 7–8 秒 180° 双目片段，建议先 480p 草稿再高规格。模板发布即按平台协议开放他人「拍同款/参考生成」与二次发布，模板内只含自有或公版/授权素材，不含任何现代 IP 形象。

#### 风险提示

- **IP**：鲲鹏文本出自《庄子》属公版，但现代鲲鹏题材影视/动画/游戏造型众多；定妆与提示词以先秦青铜器云纹、汉画像石、宋画为考据源，明确排除现代造型相似性；不使用任何现成鲲鹏立绘作参考图。
- **肖像/素材**：本集无人物；博物馆展陈自拍参考图避免摄入可识别人脸与禁止拍摄展品；公版数字图确认开放授权条款；音乐原创或授权。
- **晕动/审核**：全片无摇镜、无快速运动；镜 3 大翼展是接缝高风险点，必须头显验收；整体庄重奇观、无惊悚元素，规避「令人不适」拒审类别；AI 标识保留不遮挡。

---

### 第 02 期｜《青丘九尾》

**出处**：《山海经·南山经》青丘之山；造型取汉代祥瑞九尾狐传统。
**发布标题（13 字）**：`山海经异兽巡游02｜青丘九尾`
**30 字简介**：青丘之山有狐，九尾如月。月夜竹林里，它缓步走到你面前，九尾铺开一片银白。

#### 参考图拍摄清单

| 参考用途 | 拍什么 | 角度/机位 | 光线与要点 |
| --- | --- | --- | --- |
| 月夜竹林小径 | 夜晚竹林/竹径纵深、竹叶框景、月光下的小路 | 三脚架眼高 1.5 米水平，小径居中透视线；另拍前景竹叶在画面两侧的框景 | 月夜或蓝调时刻，冷白平衡；可用低亮度柔光补光从左前 45° 模拟月光；控制 ISO |
| 狐狸解剖与动作 | 动物园狐馆的赤狐/白狐：正面、45°、行走、转头、尾巴姿态，照片+短视频 | 与狐眼齐平的低角度仅作解剖参考（成片机位仍为眼高 1.6 米） | 不使用闪光灯、不敲击玻璃；拍 10–20 秒步态与转头 |
| 白毛/尾毛材质 | 白色长毛动物毛发特写、毛笔锋毫、月光下白绢/丝绸 | 微距或 2× 长焦，侧光 | 柔和侧逆光勾毛丝；保留白毛灰阶，避免过曝死白 |
| 古图与矿物色 | 汉代画像石九尾狐拓片（祥瑞九尾常与西王母同框）开放数字图；青色矿物颜料/青岩石；桃花枝 | 拓片正面或开放数字资源；矿物微距 | 均匀柔光；桃花用清晨柔光 |

#### 主提示词（中文母版）

```text
【素材绑定】图1=九尾狐原创定妆锚点（先生成2–3张定妆图选定：成年白狐体型，月白长毛带银灰毛尖，琥珀色温和眼睛，耳尖银灰；恰好九条尾巴，尾长如白绢、展开如扇，尾尖带淡青色狐火微光；无服饰、无拟人化）；图2=月夜竹林小径实拍（只取路径、竹丛与月光方向）；图3=汉代画像石九尾狐拓片与工笔白描参考（公有领域，只取线条与祥瑞气质）；图4=白毛与白绢材质参考。不参考任何现代狐妖/狐娘影视动漫游戏形象。
【一句话概述】180°双目沉浸短片《青丘九尾》：青丘山月夜竹林，低悬圆月压在远山脊上；一只九尾白狐沿中央小径缓步走来，在观众面前停步、温和对视，九尾如月光白绢般展开，尾尖青火缓缓上浮，随后转身巡游入竹林深处，回身时九尾齐展。
【场景与美学】东方上古神话祥瑞美学，工笔重彩＋宋代花鸟构图＋汉画像石线描；色板：月白#EDE8DC、银青#9FB4C4、竹青#5E7F6E、墨#20241F、狐火淡青#8FD8D2；月夜冷调，月光为主光、左前45°，竹叶间有柔和体积光柱，狐火为极淡冷青点缀。
【角色一致性锚点】全片唯一一只九尾狐；数量锚点「恰好九条尾巴」在每镜重复，尾巴数量不随镜头变化、不并尾、不融尾；狐为真实狐狸解剖（四足、狐首、尖耳），不直立、不拟人、无五官拟人化；眼神温和聪慧，不凶猛。
【节奏】4镜×7–8秒；动作：走来→停步转头对视→转身沿径离去→回身展尾；每镜一个主动作；运镜固定或极缓前推/同向匀速跟随。
【声音】夜风穿竹、轻微虫鸣、狐爪踏落叶的细碎声、一声轻柔狐鸣（原创）；无对白、无歌词、无现成音乐。
```

**逐镜追加句**：

- 镜1（8 秒）：`第1镜：青丘月夜竹林，固定水平机位；低悬圆月压在中央远处山脊（仰角不超过10°），前景竹枝与桃花枝在画面两侧框景、最近枝叶距镜头约1米且不遮中央；银白九尾狐从中央小径尽头缓步走来，九尾在身后如扇展开、尾尖淡青微光；狐首初始约5米、段末约3米；小径透视线与月光光斑引导视线到狐身。`
- 镜2（7 秒）：`第2镜：九尾狐行至距镜头约1.8米处停步，缓慢转头与观众温和对视（全镜唯一动作），九条尾巴依次轻摆一次，尾尖青色光点以2–3秒周期缓慢上浮；镜头极缓前推约0.3米；狐眼位于中央安全区、地平线下约15°，有柔和眼神光。`
- 镜3（7 秒）：`第3镜：狐狸转身沿小径向月夜深处缓步走去，九尾随步伐轻摆、数量始终九条；镜头沿小径同向匀速缓慢前推跟随，保持狐在中央、距离约2米；竹林前中后三层，月光在竹叶间形成柔和光柱；无横移、无摇镜。`
- 镜4（7 秒）：`第4镜：月光空地，狐狸停步回身，九尾完全舒展如白绢扇面，月光穿透尾毛呈半透明银白；低悬圆月在狐首后方形成柔和圆光；固定机位，狐首锚点约2.5米；九尾弧线包围中央但尾尖不触及180边缘。`

#### English prompt (master + shot lines)

```text
[Asset binding] Image 1 = original nine-tailed fox anchor sheet (generate 2-3 sheets first and lock: adult white fox, moon-white long fur with silver-grey tips, gentle amber eyes, silver-grey ear tips; exactly nine tails, long as white silk and fanned like a screen, with faint pale-cyan fox-fire at the tips; no clothing, no anthropomorphism). Image 2 = my photographed moonlit bamboo path (path, bamboo and moonlight direction only). Image 3 = public-domain Han stone-relief nine-tailed fox rubbing and gongbi line drawing (line language and auspicious mood only). Image 4 = white fur and silk texture references. Do not reference any modern fox-spirit film, anime or game character.
[Premise] A 180-degree stereoscopic immersive short "Qingqiu Nine-Tailed Fox": on a moonlit bamboo path of Qingqiu Mountain with a low full moon over the far ridge, a white nine-tailed fox walks slowly down the central path, stops before the viewer and meets the gaze gently, its nine tails spread like moonlit silk while pale-cyan fox-fire rises slowly; it then turns and tours into the bamboo depths, turning back with all nine tails fully spread.
[Look] Auspicious ancient Chinese mythology aesthetic; gongbi heavy color with Song bird-and-flower composition and Han stone-relief line; palette moon white #EDE8DC, silver cyan #9FB4C4, bamboo green #5E7F6E, ink #20241F, fox-fire pale cyan #8FD8D2; cold moonlit tone, key moonlight from front-left 45 degrees, soft volumetric shafts through bamboo, faint cyan accents only.
[Character anchors] One single nine-tailed fox; the count "exactly nine tails" repeats in every shot and never changes, merges or fuses; real fox anatomy (four legs, fox head, pointed ears), never standing upright, never anthropomorphic; gentle intelligent eyes, not ferocious.
[Pacing] Four shots of 7-8 seconds: approach; stop and slow head turn with eye contact; turn and walk away along the path; turn back and spread tails. One main action per shot; locked camera or extremely slow push-in / same-direction steady follow.
[Audio] Night wind in bamboo, faint insects, soft paws on fallen leaves, one gentle original fox call; no dialogue, no lyrics, no existing music.
[Shot lines]
S1 (8s): Moonlit bamboo path, locked level camera; low full moon over the central far ridge (elevation under 10 degrees); foreground bamboo and peach branches frame both sides at about 1 m, never covering center; the silver-white fox walks slowly from the central path end, nine tails fanned behind with faint cyan tips; head from about 5 m to 3 m; path perspective and moon patches lead to the fox.
S2 (7s): The fox stops about 1.8 m away and slowly turns its head for gentle eye contact (the only action); nine tails sway once in sequence and cyan light motes rise in a 2-3 second breathing cycle; camera pushes in about 0.3 m very slowly; fox eyes in the central safe zone about 15 degrees below horizon with soft catchlight.
S3 (7s): The fox turns and walks slowly deeper along the path, nine tails swaying with each step and always exactly nine; camera follows with a slow steady same-direction forward dolly, keeping the fox centered at about 2 m; three bamboo layers and soft moon shafts; no lateral move, no pan.
S4 (7s): In a moonlit clearing the fox stops and turns back, all nine tails fully spread like a silk fan with moonlight through the fur; the low moon forms a soft halo behind its head; locked camera, head anchor about 2.5 m; the tail arc frames center but tips stay inside the seam band.
```

#### 负面描述（每镜直接粘贴）

```text
接缝、边缘重复纹理、边缘拉伸、左右眼不一致、单眼缺失、光影矛盾、闪烁、跳帧、变形、融变、尾巴数量错误、多于九条尾巴、少于九条尾巴、尾巴并在一起、尾巴数量逐帧变化、狐首人身、狐娘、拟人化角色、直立行走、动漫大眼、性感姿态、恐怖獠牙、血腥、惊悚、jump scare、发光凶眼、现代服饰、多余肢体、畸形爪、重复角色、分身、快速摇镜、抖动、旋转、快速推进、频闪、乱码文字、字幕、水印、logo、塑料玩具感、Q版盲盒感、与现有影视/动漫/游戏九尾狐形象相似。
negative: seam, repeated edge texture, stretched edge, eye mismatch, missing element in one eye, lighting mismatch, flicker, frame jump, distortion, morphing, wrong tail count, more than nine tails, fewer than nine tails, fused tails, tail count changing between frames, fox-human hybrid, fox girl, anthropomorphic character, upright walking, anime big eyes, sexy pose, scary fangs, blood, horror, jump scare, menacing glowing eyes, modern clothing, extra limbs, deformed paws, duplicate character, fast pan, shake, rotation, zoom rush, strobing, garbled text, subtitles, watermark, logo, chibi toy look, resemblance to existing fox-spirit film, anime or game designs.
```

#### 镜头表

| 镜 | 时长 | 画面与动作（一个主动作） | 运镜 | 主体距离 | 视线引导 |
| --- | --- | --- | --- | --- | --- |
| 1 | 8s | 月夜竹径，九尾狐从深处缓步走来，九尾如扇 | 固定 | 狐首 5→3m | 小径透视线 + 中央白色狐身 + 低悬圆月 |
| 2 | 7s | 停步、缓慢转头与观众对视，九尾轻摆、青火上浮 | 极缓前推 0.3m | 狐首 1.8→1.5m | 狐眼居中、地平线下约 15°、眼神光 |
| 3 | 7s | 转身沿竹径离去，九尾随步摆动 | 同向匀速缓慢前推跟随 | 恒定约 2m | 小径汇聚线指向狐 |
| 4 | 7s | 回身，九尾齐展如白绢扇，圆月成 halo | 固定 | 狐首约 2.5m | 中央对称：圆月+狐首，尾弧不触边 |

#### 生成参数建议

- 180° 双目模式；4 镜分开生成；草稿 480p/5s，每镜 3–4 条。
- 本集第一优先级是**尾巴数量稳定性**：草稿阶段逐帧数尾巴，优先选「九条且不并」的条目；可在提示词中把「九条」在母版与逐镜句各重复一次，并在负面块保留数量排除。
- 镜 2 对视是情绪核心，若 AI 出现双眼不对称或眼神诡异，改用「狐狸侧头 45° 看向镜头方向、眼睛柔和」并降低特写程度（锚点回到 2m）。
- 镜 3 跟随运镜若出现竹林边缘接缝/横移感，改为固定机位让狐狸自己走远。
- 高规格只出镜 2 与镜 4 各 1–2 条（情绪封面与收藏帧），镜 1/3 选最稳一条；头显验收双眼与尾尖光。

#### 封面构图

用镜 4 关键帧：狐狸正面回身居中，九尾呈对称扇形铺满画面中下部，低悬圆月在狐首正后方形成圆形光晕，两侧竹枝轻框；整体对称、留白在上方月色。后期加单行标题「青丘九尾」（银白/金箔字 + 朱砂小印章「山海经」），并出 1:1 裁切版。

#### 发布文案（本人填写）

- 标题（13 字）：`山海经异兽巡游02｜青丘九尾`
- 简介：`青丘之山有狐，九尾如月。月夜竹林里，它缓步走到你面前，九尾铺开一片银白。想让它带你去看哪座山？`
- 话题标签（5 个）：`#山海经异兽巡游` `#九尾狐` `#青丘` `#VR180沉浸` `#国风`

#### 做同款模板

- **模板名**：`青丘九尾｜上传月夜竹林照生成九尾狐180°`
- **模板说明**：预填九尾数量锁定块、真实狐狸解剖约束与月夜竹林 4 镜分镜；使用者上传自己拍的夜路/竹林/月光照片作为场景绑定，可把神兽替换为其他多尾/祥瑞兽（如自己的宠物幻想化）；模板内附「尾巴数量」校验清单与低清迭代建议；他人做同款后默认开放 remix，模板素材须自有或公版。

#### 风险提示

- **IP**：九尾狐是公版母题，但现代「狐妖/狐娘」影视、动漫、游戏形象极多；本集明确走汉代祥瑞、真实狐解剖、非拟人路线，提示词与定妆图不喂任何现代立绘。
- **肖像/素材**：无人物；动物园拍摄遵守场馆规定、不使用闪光灯；古图使用开放数字资源。
- **晕动/审核**：转头动作必须慢；不做惊悚獠牙与 jump scare（原文「能食人」的凶险一面不采用），避免触发「令人不适/有害未成年人」审核类别；亲子可共看。

---

### 第 03 期｜《雷泽应龙》

**出处**：《山海经·大荒东经》《大荒北经》：应龙有翼、杀蚩尤夸父后处南方、主行雨。
**发布标题（13 字）**：`山海经异兽巡游03｜雷泽应龙`
**30 字简介**：有翼曰应龙，行雨大泽。雨幕散开，它展流云之翼，从雷泽深处缓缓游到眼前。

#### 参考图拍摄清单

| 参考用途 | 拍什么 | 角度/机位 | 光线与要点 |
| --- | --- | --- | --- |
| 雨幕与水面 | 雨天湖面/河面/池塘：中央雨幕、雨打涟漪、水面反光；手机慢动作录雨丝 | 伞下三脚架眼高水平；拍中央纵深；设备防水 | 阴天散射光；逆光拍雨丝；注意设备与本人防滑 |
| 云隙光与彩虹 | 暴雨前层积云、云隙光、雨后彩虹、湿地倒影 | 眼高水平，云隙光置于画面中央方向 | 高对比柔光；彩虹朝太阳反方向拍 |
| 应龙考据 | 汉代画像石有翼应龙拓片、青铜器龙纹、公版宋画龙图（如陈容《九龙图》开放数字资源） | 正面/局部存档编号；展陈自拍避反光 | 开放获取资源优先 |
| 鳞甲与翼动 | 鱼鳞/蛇鳞纹理特写（市场/水族馆）、湿润岩石、青铜器锈色；鹭或鹰展翅滑翔短视频 | 纹理微距；鸟类长焦 | 湿润表面注意反光；鸟类拍黄金时刻，只参考翼部慢动作 |

#### 主提示词（中文母版）

```text
【素材绑定】图1=应龙原创定妆锚点（先生成2–3张定妆图选定：中国上古有翼龙，蛇身蜿蜒、四足、鹿角、长须、金目；双翼宽大，翼形由流云与水纹构成、半透明青金色、边缘如雨丝，是东方云翼而非西方蝙蝠膜翼；龙鳞青金#3E7C8C、腹甲赭石#9C5A38、鳞缘金箔色）；图2=雨天大泽实拍（雨幕、水面、云色）；图3=汉画像石应龙与青铜器龙纹/公版宋画龙图（公有领域，只取结构与线条）；图4=鳞甲材质与飞鸟翼动参考。不参考任何现代影视游戏龙造型与西方恶龙。
【一句话概述】180°双目沉浸短片《雷泽应龙》：乌云低垂的雷泽，雨幕从中央远方落下；一道青金有翼龙影在云雨中穿行，随后应龙自雨幕中匀速游出，展流云之翼行至观众前方，缓慢扇翼、翼尖洒雨，最后低首点水，云隙金光与彩虹升起，龙身没入雨云。
【场景与美学】东方上古神话庄重美学，汉代画像石构图＋工笔重彩＋宋代水墨云气；色板：墨云#232A33、雨青灰#6E8494、泽水#33505E、龙鳞青金#3E7C8C、金#C9A24B、腹甲赭#9C5A38、云隙冷白#DCE6EC；整体冷青灰，龙鳞与云隙光为暖色焦点；主光为云隙左前45°冷白光，雨幕中有柔和体积光。
【角色一致性锚点】全片唯一应龙；结构锚点「蛇身、四足、双翼、鹿角、长须」每镜重复，肢体数量正确；翼为流云水纹的东方云翼；神态庄严温和，不咆哮、不喷火、不露獠牙特写；雨是缓慢连续的雨丝与涟漪，不是静止白点。
【节奏】4镜×7–8秒：雨幕龙影→游出接近→前方缓游扇翼→低首点水收尾；每镜一个主动作；固定机位为主，镜3极缓前推。
【声音】持续雨声、远雷（低沉绵长、无炸雷）、水面涟漪、一声悠远龙吟（原创、低频温和）；无对白、无歌词、无现成音乐。
```

**逐镜追加句**：

- 镜1（7 秒）：`第1镜：雷泽大泽，固定水平机位；墨云低垂，雨幕从画面中央远方落下，水面涟漪密集；远处云幕中一道青金色蜿蜒龙影穿行、若隐若现，龙影距镜头约10–15米以环境尺度表现；云隙冷白光在中央，引导视线进入雨幕。`
- 镜2（8 秒）：`第2镜：应龙自雨幕中匀速游出，蛇身、四足、流云双翼、鹿角长须清晰；龙首居中向镜头方向游近，龙鳞青金、腹甲赭石被云隙光照亮；龙首锚点由约6米至2.5米；固定机位；长须曲线引导视线到下方水面。`
- 镜3（7 秒）：`第3镜：应龙在前方约2米处缓游，双翼缓慢扇动一次（全镜唯一动作，翼速慢而沉稳），翼尖洒落细雨与金色光点；镜头极缓匀速前推；龙首/前爪锚点2.2→1.8米，龙目温和居中；雨丝在180空间中有前后层次。`
- 镜4（7 秒）：`第4镜：应龙龙首低俯向水面（视线向下、不抬头仰视），长须点水，水面升起雨雾；云隙金光洒在泽面，中央远方雨幕中浮现一道柔和彩虹；龙身缓缓没入雨云；固定机位，龙首锚点约2.5米；视线收在水面中央金色反光与彩虹弧线。`

#### English prompt (master + shot lines)

```text
[Asset binding] Image 1 = original Yinglong anchor sheet (generate 2-3 sheets first and lock: an ancient Chinese winged dragon with a sinuous serpent body, four legs, deer antlers, long whiskers and golden eyes; broad wings formed of flowing cloud and water patterns, semi-transparent cyan-gold with rain-thread edges — Eastern cloud-wings, not Western bat membranes; scales cyan-gold #3E7C8C, belly plates ochre #9C5A38, scale rims gold #C9A24B). Image 2 = my photographed rainy lake (rain curtain, water, cloud tones). Image 3 = public-domain Han stone-relief Yinglong, bronze dragon patterns and Song dragon paintings (structure and line only). Image 4 = scale texture and bird wing-motion references. No modern film/game dragon design and no Western dragon.
[Premise] A 180-degree stereoscopic immersive short "Yinglong of Thunder Marsh": under low ink clouds over the marsh, rain falls from the central distance; a cyan-gold winged dragon shadow moves through the rain clouds; Yinglong swims out of the curtain at constant speed, spreads its cloud-wings before the viewer, beats them once slowly with rain and gold motes falling from the tips, then lowers its head to touch the water as golden light and a soft rainbow rise and the dragon dissolves back into the rain clouds.
[Look] Solemn ancient Chinese mythology aesthetic; Han stone-relief composition with gongbi color and Song ink cloud; palette ink cloud #232A33, rain grey-cyan #6E8494, marsh water #33505E, scale cyan-gold #3E7C8C, gold #C9A24B, belly ochre #9C5A38, cloud-gap cold white #DCE6EC; overall cold cyan-grey with warm focal accents on scales and light; key light is cold white cloud-gap light from front-left 45 degrees with soft volumetric rain shafts.
[Character anchors] One single Yinglong; the anatomy anchors "serpent body, four legs, two wings, deer antlers, long whiskers" repeat every shot with correct limb counts; Eastern cloud-pattern wings; solemn and gentle, no roaring, no fire, no fang close-up; rain is slow continuous streaks and ripples, not static dots.
[Pacing] Four shots of 7-8 seconds: dragon shadow in rain; swims out and approaches; hovers slowly with one wing beat; lowers head to water and closes. One main action per shot; mostly locked camera, very slow push-in in S3.
[Audio] Continuous rain, long low distant thunder without cracks, rippling water, one distant gentle original dragon call; no dialogue, no lyrics, no existing music.
[Shot lines]
S1 (7s): Thunder Marsh, locked level camera; low ink clouds, rain curtain falling from the central distance, dense ripples; a cyan-gold sinuous dragon shadow moves faintly inside the far cloud curtain at 10-15 m for scale; cold white cloud-gap light at center guides the eye into the rain.
S2 (8s): Yinglong swims out of the rain curtain at constant speed, serpent body, four legs, cloud-wings, antlers and whiskers clear; head centered and approaching from about 6 m to 2.5 m; scales lit by cloud-gap light; locked camera; whisker curves lead down to the water.
S3 (7s): Yinglong glides slowly about 2 m ahead and beats its broad wings once, slowly and steadily (the only action); fine rain and gold motes fall from wing tips; camera pushes in very slowly; head/forepaw anchor 2.2 to 1.8 m, gentle eyes centered; rain streaks show depth across the 180 space.
S4 (7s): Yinglong lowers its head toward the water (gaze downward, no upward tilt), whiskers touch the surface and raise mist; golden cloud-gap light spreads on the marsh and a soft rainbow forms in the central far rain curtain; the dragon slowly merges into the rain clouds; locked camera, head anchor about 2.5 m; gaze settles on the central golden water reflection and rainbow arc.
```

#### 负面描述（每镜直接粘贴）

```text
接缝、边缘重复纹理、边缘拉伸、雨幕边缘伪影、左右眼不一致、单眼缺失、光影矛盾、闪烁、跳帧、变形、融变、西方恶龙、蝙蝠状膜翼、喷火、恶魔角、咆哮、露獠牙特写、闪电、雷击、连续闪电、频闪、强光闪烁、应龙无翼、翅膀数量错误、多于四足、少于四足、多余肢体、六足、肢体融合、鳞片闪烁不稳、雨是静止白点、重复角色、分身、快速摇镜、抖动、旋转、快速推进、乱码文字、字幕、水印、logo、现代建筑、现代服饰、电线、塑料玩具感、Q版、日式动漫龙、与现有影视游戏龙造型相似。
negative: seam, repeated edge texture, stretched edge, rain-curtain edge artifacts, eye mismatch, missing element in one eye, lighting mismatch, flicker, frame jump, distortion, morphing, Western dragon, bat-like leather wings, fire breath, devil horns, roaring, fangs close-up, lightning bolts, thunder strikes, repeated lightning flashes, strobing, Yinglong without wings, wrong wing count, more or fewer than four legs, extra limbs, six legs, fused limbs, unstable scales, rain as static dots, duplicate creature, fast pan, shake, rotation, zoom rush, garbled text, subtitles, watermark, logo, modern objects, chibi style, anime dragon, resemblance to existing film or game dragon designs.
```

#### 镜头表

| 镜 | 时长 | 画面与动作（一个主动作） | 运镜 | 主体距离 | 视线引导 |
| --- | --- | --- | --- | --- | --- |
| 1 | 7s | 雨幕大泽，远处云中青金龙影穿行 | 固定 | 龙影 10–15m | 中央雨幕最亮云隙光 |
| 2 | 8s | 应龙游出雨幕、匀速接近，结构清晰 | 固定 | 龙首 6→2.5m | 龙首居中，长须引向水面 |
| 3 | 7s | 前方缓游，双翼缓慢扇动一次，翼尖洒雨 | 极缓前推 | 锚点 2.2→1.8m | 龙目中央 + 翼动对称 |
| 4 | 7s | 低首点水，雨雾金光彩虹，龙没入云 | 固定 | 龙首约 2.5m | 水面中央金光 + 彩虹弧线 |

#### 生成参数建议

- 180° 双目模式；4 镜分生成；草稿 480p/5s 每镜 3–4 条。
- 迭代重点：第 1 轮锁「东方云翼+四足+蛇身」结构，重点排除西方蝙蝠翼与多肢；第 2 轮验雨幕在 180 边缘是否产生重复纹理/接缝（雨丝密度过高时边缘易糊，可在提示词加「雨丝密度均匀、边缘无重复」）；第 3 轮验远雷音频与画面节奏。
- 雷雨题材**不生成闪电画面**；若草稿自带闪光，直接弃用该条而非后期修补。
- 高规格优先镜 2（角色亮相封面）与镜 4（彩虹收尾收藏帧）；镜 3 扇翼动作若不稳，改为「翼保持舒展、仅翼尖微光洒落」的静态奇观。
- 本人实拍雨景参考时注意防雷、不在开阔高地、设备防水；参考素材仅作场景绑定。

#### 封面构图

用镜 2 关键帧：雨幕中央应龙正面游来，龙首与展开的流云双翼居中，青金鳞片被云隙冷光照亮、鳞缘金箔勾边，下方泽面有龙影与雨涟漪倒影；构图纵向对称、雨丝形成天然纵深。后期加「雷泽应龙」四字（金箔色书法 + 朱砂印章），出 1:1 裁切。

#### 发布文案（本人填写）

- 标题（13 字）：`山海经异兽巡游03｜雷泽应龙`
- 简介：`有翼曰应龙，行雨大泽。雨幕散开，它展流云之翼，从雷泽深处缓缓游到眼前。你那边下雨时，会不会想起它？`
- 话题标签（5 个）：`#山海经异兽巡游` `#应龙` `#中国龙` `#VR180沉浸` `#国风`

#### 做同款模板

- **模板名**：`雷泽应龙｜上传雨景水面照生成行雨神兽180°`
- **模板说明**：预填有翼应龙解剖锚点（四足双翼、东方云翼、排除西方恶龙）与雨幕光线/无频闪约束、4 镜分镜；使用者上传自己拍的雨天、水面、云隙光照片作为场景，可替换为其他司雨/水泽神兽；模板附「闪电/频闪排除」与边缘雨幕校验项；发布模板即开放 remix，素材限自有/公版/授权。

#### 风险提示

- **IP**：龙与应龙形象为公版母题，但现代国风动画/游戏龙设计众多；以汉画像石有翼龙、青铜器龙纹、宋画龙图为造型源，明确排除西方恶龙与现代造型。
- **肖像/素材**：无人物；实拍雷雨注意人身与设备安全；古画数字资源确认版权状态。
- **晕动/审核**：雨幕与龙的运动都要慢；严禁频闪闪电（光敏+晕动+审核风险）；整体庄重祥瑞，不做咆哮惊悚；头显验收雨幕边缘与双眼一致性。

---

### 第 04 期｜《昆仑白泽》

**出处**：上古祥瑞文献与《白泽精怪图》传统（《抱朴子》等及敦煌残卷、后世《白泽图》），不见于今本《山海经》；系列山海经母题下的祥瑞智者。
**发布标题（13 字）**：`山海经异兽巡游04｜昆仑白泽`
**30 字简介**：白泽知万物，能言祥瑞。昆仑玉台之上，它踏云而来，周身浮起山川鸟兽的金线。

#### 参考图拍摄清单

| 参考用途 | 拍什么 | 角度/机位 | 光线与要点 |
| --- | --- | --- | --- |
| 昆仑云海玉峰 | 高山云海、雪峰、松石色山脊；无出行则拍城市晨雾/高处云海替代，配公版昆仑山水图 | 高机位俯拍云海 + 眼高平视峰线各一组，水平 | 日出后 1 小时清透侧光；雪面加曝光补偿防灰 |
| 白色瑞兽解剖 | 动物园白狮、白羊、白色牦牛或白猫：站姿、步态、鬃毛、温和正面注视 | 与动物眼齐平的参考角度（仅参考解剖；成片 1.6 米眼高） | 阴天/柔光；白毛保留层次 |
| 玉与松石材质 | 和田玉/翡翠/松石小件或展柜玉器微距，表现玉角通透感；青色湖水、松石色岩石 | 微距，侧光/逆光显通透 | 窗光或柔光箱；避免高光死白与展柜反光 |
| 祥瑞古图与线描 | 敦煌《白泽精怪图》残卷、后世《白泽图》/类书白泽图、汉代瑞兽画像石、工笔白描线稿、金箔材质 | 开放数字图存档；展陈自拍正面 | 均匀柔光；金箔拍侧光反光 |

#### 主提示词（中文母版）

```text
【素材绑定】图1=白泽原创定妆锚点（先生成2–3张定妆图选定：端庄温和的瑞兽，狮身而非马身，玉白色长毛带浅金鬃毛，额心生一支通透温润的玉角（单角、青玉色透光），金目温和聪慧，颌下有短须，尾毛如云；无翼、无多首、无服饰）；图2=高山云海玉峰实拍或公版昆仑山水（场景与色板）；图3=白泽古图/瑞兽画像石/工笔白描（公有领域，只取端庄比例与线描气质）；图4=玉石与金箔材质参考。不参考任何现代游戏动漫中的白泽形象。
【一句话概述】180°双目沉浸短片《昆仑白泽》：昆仑云海之上的玉色石台，晨光金白；白泽沿玉阶踏云而来，在观众面前站定温和注视，玉角泛柔光，身周浮起淡金线描的山川、草木、鸟兽剪影（万物图谱的视觉化，只有图形没有文字）；随后它沿云桥巡游，最后回身颔首，身后日出金光铺开，万物金线环成圆环。
【场景与美学】东方上古祥瑞美学，宋代山水留白构图＋工笔重彩＋壁画线描；色板：玉白#F2EFE6、松石绿#7FA6A0、远山黛#46606B、晨光金#D8B36A、玉角透青#CFE6E2、墨线#2B2A26；高明度、低饱和、空气感强；主光为日出后左前45°金白漫射，玉角与金线有柔和自发光。
【角色一致性锚点】全片唯一白泽；锚点「狮身、单支玉角、玉白长毛、金目、无翼」每镜重复；它「知万物」用漂浮的线描图形剪影表现（山、水、草、木、鸟、兽的极简金线轮廓），**绝不出现文字、字符、图鉴标签**；线描缓慢上升流转，不快速旋转。
【节奏】4镜×7–8秒：玉阶远来→台前站定对视、金线浮现→沿云桥巡游→回身颔首、金环收尾；每镜一个主动作；固定或极缓前推/同向跟随。
【声音】高山风声、云海低频氛围、玉磬般的清越单音、轻柔弦乐铺底（原创/授权）；无对白、无歌词。
```

**逐镜追加句**：

- 镜1（8 秒）：`第1镜：昆仑云海之上的玉色石台与玉阶，固定水平机位；远处玉峰浮于云海、晨光金白；白泽沿玉阶从远处缓步而来，玉白身影在青绿山影中清晰；白泽锚点由约8米至5米，靠玉峰与云海表现尺度；玉阶透视线与中央玉峰引导视线。`
- 镜2（8 秒）：`第2镜：白泽行至玉台中央、距镜头约2米站定，温和注视镜头；玉角泛柔和透光；它身周浮起淡金色线描的山川、草木、鸟兽剪影，缓慢上升流转（纯图形、无任何文字字符）；镜头极缓前推；白泽首锚点2→1.6米，金目与玉角居中。`
- 镜3（7 秒）：`第3镜：白泽侧身沿云桥玉阶缓步巡游，鬃毛与尾毛随山风慢摆；镜头同向匀速缓慢前推跟随，保持主体中央约2米；两侧云海、玉峰、松石色山脊构成三层景深；云桥引导线汇聚于白泽；无横移无摇镜。`
- 镜4（7 秒）：`第4镜：白泽在玉台边缘停步回身，向镜头缓慢颔首一次（全镜唯一动作）；身后云海日出金光铺开，淡金万物线描在它周围缓缓环成一个不触及180边缘的圆环；固定机位，白泽首锚点约2.2米；中央对称构图，视线落在白泽与日出金光。`

#### English prompt (master + shot lines)

```text
[Asset binding] Image 1 = original Baize anchor sheet (generate 2-3 sheets first and lock: a dignified gentle auspicious beast with a lion body, not a horse body; jade-white long fur with pale-gold mane; one translucent warm jade horn at the center of the forehead, pale cyan and glowing; gentle wise golden eyes; short beard; cloud-like tail; no wings, no multiple heads, no clothing). Image 2 = photographed high-mountain cloud sea and jade peaks or public-domain Kunlun landscape (scene and palette). Image 3 = public-domain Baize ancient illustrations, auspicious-beast stone reliefs and gongbi line drawings (dignified proportions and line language only). Image 4 = jade and gold-leaf texture references. No modern game or anime Baize design.
[Premise] A 180-degree stereoscopic immersive short "Baize of Kunlun": on a jade terrace above the Kunlun cloud sea in golden-white dawn, Baize walks down the jade steps through clouds, stops before the viewer with a gentle gaze, its jade horn glowing softly while pale-gold line drawings of mountains, rivers, plants, birds and beasts rise around it (a visual encyclopedia of all creatures — shapes only, no text); it then tours along a cloud bridge and finally turns back with a slow nod as sunrise gold spreads and the golden outlines form a ring.
[Look] Auspicious ancient Chinese mythology aesthetic; Song landscape negative-space composition with gongbi color and mural line; palette jade white #F2EFE6, turquoise green #7FA6A0, distant-mountain dark #46606B, dawn gold #D8B36A, translucent jade cyan #CFE6E2, ink line #2B2A26; high-key, low-saturation, airy; key light is golden-white diffused dawn light from front-left 45 degrees; jade horn and gold lines carry soft self-glow.
[Character anchors] One single Baize; anchors "lion body, one jade horn, jade-white fur, golden eyes, no wings" repeat every shot; its knowledge of all creatures is shown as floating minimal gold line silhouettes of mountains, water, plants, birds and beasts; absolutely no text, letters or encyclopedia labels; outlines rise and drift slowly, never spin fast.
[Pacing] Four shots of 7-8 seconds: approaching down jade steps; stopping with gaze as gold lines appear; touring the cloud bridge; turning back with a slow nod and gold ring. One main action per shot; locked or extremely slow push-in / same-direction follow.
[Audio] High-mountain wind, low cloud-sea ambience, clear jade-chime tones, soft original/licensed string pad; no dialogue, no lyrics.
[Shot lines]
S1 (8s): Jade terrace and steps above the Kunlun cloud sea, locked level camera; jade peaks float in clouds under golden-white dawn; Baize walks slowly down the steps from far away, jade-white figure clear against turquoise ridges; anchor from about 8 m to 5 m with peaks and clouds for scale; step perspective and central peak guide the eye.
S2 (8s): Baize stops at the terrace center about 2 m away and gazes gently at camera; the jade horn glows translucently; pale-gold line silhouettes of mountains, plants, birds and beasts rise and drift around it (pure shapes, no text); camera pushes in very slowly; head anchor 2 to 1.6 m, golden eyes and horn centered.
S3 (7s): Baize turns sideways and tours slowly along a cloud-bridge jade path, mane and tail fur swaying in mountain wind; camera follows with a slow steady same-direction forward dolly, subject centered at about 2 m; cloud sea, jade peaks and turquoise ridges form three depth layers; bridge leading lines converge on Baize; no lateral move or pan.
S4 (7s): Baize stops at the terrace edge, turns back and gives one slow nod (the only action); sunrise gold spreads behind and the pale-gold creature outlines slowly form a ring that stays inside the seam band; locked camera, head anchor about 2.2 m; symmetric central composition on Baize and dawn light.
```

#### 负面描述（每镜直接粘贴）

```text
接缝、边缘重复纹理、边缘拉伸、左右眼不一致、单眼缺失、光影矛盾、闪烁、跳帧、变形、融变、凶猛狮兽、咆哮、露獠牙、多个头、九个头（那是其他神兽）、马身、独角兽式马身、翅膀、角数量错误、断角、多角、多余肢体、畸形爪、重复角色、分身、漂浮线描中出现文字、可读字符、图鉴标签、乱码、随机 glyph、快速旋转的线描、快速摇镜、抖动、旋转、快速推进、频闪、字幕、水印、logo、现代建筑、现代服饰、塑料玩具感、毛绒公仔感、Q版盲盒、日式动漫、与现有游戏动漫白泽形象相似。
negative: seam, repeated edge texture, stretched edge, eye mismatch, missing element in one eye, lighting mismatch, flicker, frame jump, distortion, morphing, fierce lion predator, roaring, bared fangs, multiple heads, nine heads, horse body, unicorn horse, wings, wrong horn count, broken horn, extra horns, extra limbs, deformed paws, duplicate character, text inside floating diagrams, readable letters, encyclopedia labels, garbled glyphs, fast-spinning outlines, fast pan, shake, rotation, zoom rush, strobing, subtitles, watermark, logo, modern objects, plush-toy look, chibi, anime style, resemblance to existing game or anime Baize designs.
```

#### 镜头表

| 镜 | 时长 | 画面与动作（一个主动作） | 运镜 | 主体距离 | 视线引导 |
| --- | --- | --- | --- | --- | --- |
| 1 | 8s | 昆仑云海玉阶，白泽从远处踏云而来 | 固定 | 白泽 8→5m | 玉阶透视线 + 中央玉峰 |
| 2 | 8s | 台前站定温和对视，玉角发光，金线万物浮现 | 极缓前推 | 首锚点 2→1.6m | 金目玉角居中 + 金线中景环 |
| 3 | 7s | 侧身沿云桥巡游，鬃毛慢摆 | 同向匀速前推跟随 | 恒定约 2m | 云桥引导线汇聚 |
| 4 | 7s | 回身缓慢颔首，日出金光，金线成环 | 固定 | 首约 2.2m | 中央对称：白泽+日出+金环 |

#### 生成参数建议

- 180° 双目模式；4 镜分生成；草稿 480p/5s 每镜 3–4 条。
- 迭代重点：第 1 轮锁「狮身单角无翼」与玉白/松石色板，防止模型滑向独角兽或普通狮子；第 2 轮专门检查漂浮金线是否被模型画成文字/乱码——一旦出现字符，加强「纯图形剪影、无文字」并重抽，必要时把金线改为「光尘组成的鸟兽轮廓」；第 3 轮验镜 4 金环不触接缝。
- 本集画面明亮低饱和，草稿阶段注意高规格重渲染不要自动加浓对比；提示词保留「高明度、低饱和、空气感」。
- 高规格优先镜 2（角色+金线记忆点）与镜 4（封面/收藏）；可额外出一条镜 2 的竖版中心裁切用于小红书/抖音封面。
- 音乐选玉磬+轻柔弦乐的原创/授权曲，避免使用任何现成国风影视配乐。

#### 封面构图

镜 4 或镜 2 关键帧：白泽正面居中，玉角与金目在画面上三分之一中心，身后云海日出呈柔和金白放射光，淡金鸟兽线描环在中景围成不贴边的圆环；大面积玉白留白适合压标题。后期加「昆仑白泽」四字（墨色或金箔书法 + 朱砂系列印章）。

#### 发布文案（本人填写）

- 标题（13 字）：`山海经异兽巡游04｜昆仑白泽`
- 简介：`白泽知万物，能言祥瑞。昆仑玉台之上，它踏云而来，周身浮起山川鸟兽的金线。你想让它先告诉你哪只神兽的故事？`
- 话题标签（5 个）：`#山海经异兽巡游` `#白泽` `#昆仑` `#VR180沉浸` `#国风美学`

#### 做同款模板

- **模板名**：`昆仑白泽｜上传雪山白玉照生成知万物瑞兽180°`
- **模板说明**：预填白泽狮身玉角锚点、「万物金线纯图形无文字」约束与昆仑 4 镜分镜；使用者上传高山云海、玉石、白色动物参考图，可替换为自己的「知识型瑞兽」（如自定义神兽+专属符号环）；模板内置乱码文字排查项与低清迭代流程；发布即开放 remix，素材限自有/公版/授权。

#### 风险提示

- **IP**：白泽古文献与敦煌残卷属公版，但现代游戏/动漫中白泽形象常见且各有设计；定妆以古图比例+原创玉角狮身为准，不搜索、不喂现代立绘。
- **肖像/素材**：无人物；博物馆玉器/古图拍摄遵守馆规；古画数字资源用开放获取版本。
- **晕动/审核**：线描环只缓慢漂移不旋转；画面明亮柔和，无惊悚元素；若平台对「神兽/迷信」类文案有审核口径，文案保持「古籍想象/东方美学」表述，不宣扬迷信。

---

### 第 05 期｜《丹火帝江》

**出处**：《山海经·西山经》天山：「状如黄囊，赤如丹火，六足四翼，浑敦无面目，是识歌舞，实惟帝江也。」
**发布标题（13 字）**：`山海经异兽巡游05｜丹火帝江`
**30 字简介**：帝江如黄囊、赤如丹火，六足四翼，无面目却识歌舞。丹霞黄昏里，它跳起上古之舞。

#### 参考图拍摄清单

| 参考用途 | 拍什么 | 角度/机位 | 光线与要点 |
| --- | --- | --- | --- |
| 丹霞红层 | 丹霞地貌/红色砂岩峡谷、红土岩壁层理、黄昏红岩与低悬落日 | 眼高 1.5 米水平拍层理，中央预留石台/空地；另拍岩壁纹理微距 | 黄昏黄金时刻侧光，红层最饱和；落日压山脊、仰角 ≤10° |
| 圆胖体态与节拍 | 圆胖鸟类（企鹅/鸭子/猫头鹰）走路踏步短视频、猫的弹性起身 | 平视或略低，录 10–20 秒步态节奏 | 日间柔光；只参考重心与节拍，不参考物种外观 |
| 黄囊/丹火材质 | 传统布囊、灯笼、皮囊、圆腹陶罐的造型与透光；朱砂/丹砂矿物颜料；稳定暖光 | 中景拍圆腹轮廓，微距拍矿物颗粒 | 用稳定暖光，不拍闪烁烛火；暖白平衡 |
| 壁画乐舞线条 | 敦煌壁画乐舞/飞天开放数字图（参考舞姿节拍与飘带线条，不复制人物）、汉代百戏画像石 | 数字资源存档编号 | 开放获取资源优先；本集画面不出现人物 |

#### 主提示词（中文母版）

```text
【素材绑定】图1=帝江原创定妆锚点（先生成2–3张定妆图选定：圆滚滚如饱满黄囊/布袋的神物，身体暖黄#E8B84B、体内丹火赤#D9532B如呼吸流转，皮肤有矿物颜料与壁画颗粒质感；恰好六只短足、恰好四只翅膀（两对，赤金渐变、柔软如帛）；浑敦无面目——身体正面没有眼睛、嘴巴、鼻子或任何五官，只有一个柔和的丹火光核；造型是东方上古壁画式的抽象祥瑞，不是现代卡通吉祥物）；图2=丹霞红层黄昏实拍（场景与色板）；图3=传统囊袋/灯笼/陶罐材质与朱砂质感参考；图4=敦煌乐舞线条与汉代百戏画像石（公有领域，只取节拍与线条）。明确排除任何现代黄色圆胖卡通角色、护目镜形象与塑料玩具感。
【一句话概述】180°双目沉浸短片《丹火帝江》：天山丹霞黄昏，红色层理岩壁环抱中央石台；圆滚滚的帝江端坐台上，体内丹火随呼吸明灭；它展开四只翅膀、六足踏点，跳起一支缓慢有节拍的上古之舞，向观众轻快小跳两步后停在舒适距离，最后以一个圆身鞠躬收尾，丹火光核稳定如暖灯。
【场景与美学】东方上古神话、敦煌壁画色彩与汉代百戏舞姿融合的温暖祥瑞美学，矿物颜料颗粒、绢本与岩壁质感；色板：黄囊暖黄#E8B84B、丹火赤#D9532B、朱砂#B5341F、丹霞红#A8442C、暮色紫褐#4A2E33、光尘金#F2C76B；黄昏暖调，主光为低角度落日暖光（左前45°）＋帝江体内丹火自光；所有光以2–4秒周期缓慢呼吸，绝不频闪。
【角色一致性锚点】全片唯一帝江；数量锚点「六足、四翼（两对）、无面目」每镜重复并逐镜校验；无五官，情绪完全靠体态（翼的节拍、足的踏点、圆身起伏与鞠躬）和光核明暗表达；动作慢而有节拍，跳跃幅度小、单向、落地稳。
【节奏】4镜×7–8秒：端坐呼吸→展翼踏点起舞→小跳两步接近→鞠躬收尾；每镜一个主动作；固定机位，不环绕不旋转镜头。
【声音】无词的空灵吟唱（原创人声哼鸣）、远古鼓点与埙声、丹霞谷风；节拍缓慢（约60–72 BPM）；无歌词、无对白、不使用现成音乐。
```

**逐镜追加句**：

- 镜1（7 秒）：`第1镜：天山丹霞黄昏，固定水平机位；红色层理岩壁分列两侧且关键纹理不贴180边缘，中央丹霞石台上，圆滚滚黄囊形帝江收拢六足四翼端坐，体内丹火以3–4秒周期缓慢明灭，暖色光尘浮动；帝江主体锚点距镜头约2.5–3米、居中对称；视线集中在中央暖光核。`
- 镜2（8 秒）：`第2镜：帝江开始歌舞（全镜主动作）：四只赤金翅膀随缓慢节拍展开、轻柔扇动，六只短足交替踏点，圆身弹性起伏；丹火光随节拍柔和明暗；无面目、无五官；固定机位，主体锚点约2米居中；四翼对称节拍形成视线节奏。`
- 镜3（7 秒）：`第3镜：帝江向镜头方向轻快小跳两步，跳跃幅度低、速度匀速、方向单向，四翼张开保持平衡，暖色光尘随动作散开；两步后稳稳停在距镜头约1.5米处；固定机位不跟摇；落点始终在中央安全区。`
- 镜4（7 秒）：`第4镜：帝江做一个缓慢的圆身鞠躬（圆身前倾再回正，一次完成），四翼收拢，体内丹火光核稳定亮起如一盏暖灯，随后四翼轻展、六足踏定；身后丹霞落日低悬山脊（仰角≤10°）；固定机位，主体锚点1.5–2米；画面停在中央温暖光晕。`

#### English prompt (master + shot lines)

```text
[Asset binding] Image 1 = original Dijiang anchor sheet (generate 2-3 sheets first and lock: a round, plump divine being shaped like a full yellow sack or cloth pouch, warm yellow body #E8B84B with cinnabar-red inner fire #D9532B flowing like breath, mineral-pigment and mural grain texture; exactly six short legs and exactly four wings in two pairs, red-gold gradient and soft as silk; hun-dun and faceless — no eyes, mouth, nose or any facial features on the body, only a soft cinnabar light core; an abstract auspicious figure in ancient Eastern mural style, not a modern cartoon mascot). Image 2 = my photographed Danxia red-rock dusk (scene and palette). Image 3 = traditional pouch, lantern, pottery and cinnabar pigment textures. Image 4 = public-domain Dunhuang dance lines and Han acrobatics reliefs (rhythm and line only). Explicitly avoid any modern yellow round cartoon character, goggled mascot or plastic toy look.
[Premise] A 180-degree stereoscopic immersive short "Dijiang of the Cinnabar Fire": at dusk in the Tianshan Danxia valley, red stratified cliffs frame a central stone platform; the round Dijiang sits with inner fire breathing slowly; it spreads four wings and taps six feet in a slow rhythmic ancient dance, takes two light small hops toward the viewer and stops at a comfortable distance, then closes with a round-body bow as its light core glows steady like a warm lamp.
[Look] Warm auspicious ancient Chinese mythology aesthetic blending Dunhuang mural color with Han dance rhythm; mineral pigment grain on silk and rock; palette sack yellow #E8B84B, cinnabar fire #D9532B, vermilion #B5341F, Danxia red #A8442C, dusk purple-brown #4A2E33, dust gold #F2C76B; warm dusk key light from low sunset at front-left 45 degrees plus Dijiang's inner fire; all glow breathes on a 2-4 second cycle, never strobes.
[Character anchors] One single Dijiang; count anchors "six legs, four wings in two pairs, faceless" repeat every shot and are checked frame by frame; no facial features — emotion is carried entirely by wing rhythm, foot taps, round-body bounce and light-core brightness; slow rhythmic motion, small single-direction hops with stable landings.
[Pacing] Four shots of 7-8 seconds: seated breathing; wings and foot-tap dance; two small hops closer; bow finale. One main action per shot; locked camera, no orbit and no camera spin.
[Audio] Wordless ethereal vocal hum (original), ancient drum and xun flute, Danxia valley wind; slow tempo about 60-72 BPM; no lyrics, no dialogue, no existing music.
[Shot lines]
S1 (7s): Tianshan Danxia at dusk, locked level camera; red stratified cliffs on both sides with key texture away from 180 edges; on the central stone platform the round yellow-sack Dijiang sits with six legs and four wings folded, inner cinnabar fire breathing on a 3-4 second cycle, warm dust motes floating; body anchor 2.5-3 m, centered and symmetric; gaze on the central warm core.
S2 (8s): Dijiang begins its dance (the only action): four red-gold wings unfold and beat gently to a slow rhythm, six short feet tap alternately, the round body bounces elastically; inner fire brightens and softens with the beat; faceless; locked camera, body anchor about 2 m centered; symmetric wing rhythm guides the eye.
S3 (7s): Dijiang takes two light small hops toward camera — low amplitude, constant speed, single direction — wings spread for balance and warm dust scattering; it lands steadily about 1.5 m away; locked camera with no follow pan; landing points stay in the central safe zone.
S4 (7s): Dijiang performs one slow round-body bow (lean forward and return, one complete motion), wings fold and the inner light core steadies like a warm lamp; then wings part slightly and six feet settle; behind it the low Danxia sunset rests on the ridge (elevation under 10 degrees); locked camera, anchor 1.5-2 m; the frame rests on the central warm glow.
```

#### 负面描述（每镜直接粘贴）

```text
接缝、边缘重复纹理、边缘拉伸、左右眼不一致、单眼缺失、光影矛盾、闪烁、跳帧、变形、融变、身体上出现脸、眼睛、嘴巴、鼻子、任何五官或表情、肢体数量错误、多于六足、少于六足、多于四翼、少于四翼、翅膀长错位置、肢体融合、现代卡通角色、黄色胶囊吉祥物、护目镜、类似知名黄色小人的造型、塑料玩具、毛绒公仔、Q版盲盒、恐怖混沌怪物、尖牙、惊悚、快速旋转、快速跳跃、连续蹦跳、火光频闪、强光闪烁、重复角色、分身、快速摇镜、抖动、旋转镜头、快速推进、乱码文字、字幕、水印、logo、现代建筑、现代服饰、与现有卡通/游戏角色相似。
negative: seam, repeated edge texture, stretched edge, eye mismatch, missing element in one eye, lighting mismatch, flicker, frame jump, distortion, morphing, face on body, eyes, mouth, nose, any facial features or expression, wrong limb count, more than six legs, fewer than six legs, more than four wings, fewer than four wings, wings in wrong positions, fused limbs, modern cartoon character, yellow capsule mascot, goggles, minion-like figure, plastic toy, plush mascot, chibi, scary chaos monster, fangs, horror, rapid spinning, fast jumping, continuous hopping, flickering fire, strobing glow, duplicate character, fast pan, shake, rotating camera, zoom rush, garbled text, subtitles, watermark, logo, modern objects, resemblance to existing cartoon or game characters.
```

#### 镜头表

| 镜 | 时长 | 画面与动作（一个主动作） | 运镜 | 主体距离 | 视线引导 |
| --- | --- | --- | --- | --- | --- |
| 1 | 7s | 丹霞石台，帝江端坐，丹火呼吸明灭、光尘浮动 | 固定 | 主体 2.5–3m | 中央暖光核 + 对称石台 |
| 2 | 8s | 四翼展开慢扇、六足交替踏点、圆身起伏起舞 | 固定 | 主体约 2m | 圆身居中 + 四翼对称节拍 |
| 3 | 7s | 向镜头小跳两步（低幅单向），停在 1.5m | 固定 | 2→1.5m | 光核居中，落点在中央安全区 |
| 4 | 7s | 圆身缓慢鞠躬，光核稳定如暖灯，落日低悬 | 固定 | 1.5–2m | 中央暖光晕 + 身后低落日 |

#### 生成参数建议

- 180° 双目模式；4 镜分生成；草稿 480p/5s 每镜 3–4 条。
- 本集校验最严：**六足四翼数量与无面目**。草稿逐帧检查肢体计数与身体是否偷偷长出眼睛/脸；若模型反复加五官，在提示词首句重复「faceless, no facial features」并把光核描述为唯一视觉中心；肢体计数不稳时把镜 2 改为「四翼为主、六足在石台阴影中踏点（部分被圆身遮挡）」。
- 歌舞节奏靠剪辑与音频强化：画面动作保持慢，音乐 60–72 BPM；不要在提示词里写「欢快快速跳舞」，以免模型加速导致晕动与肢体崩坏。
- 丹火自光严禁频闪；若草稿火光闪烁，直接重抽；AI 片段不做逐帧修补。
- 高规格优先镜 2（舞蹈名场面，适合做短视频钩子）与镜 4（温暖收尾封面）；镜 3 接近到 1.5m 需头显确认无压迫感，不适则退回 2m。
- 本集是亲子向主推，可同步剪 30 秒竖版切片配「给孩子讲山海经：帝江」文案发小红书/视频号；外发版本同样标注 AI 生成。

#### 封面构图

镜 2 关键帧：帝江圆身居中、四翼对称展开如赤金花瓣、六足踏在丹霞石台，体内丹火透亮，暖色光尘环绕；背景红色层理岩壁与黄昏金紫天空，构图圆润对称、主体占画面约 40%。后期加「丹火帝江」四字（暖金书法 + 朱砂印章），封面气质要像博物馆壁画海报而非卡通玩具包装。

#### 发布文案（本人填写）

- 标题（13 字）：`山海经异兽巡游05｜丹火帝江`
- 简介：`帝江如黄囊、赤如丹火，六足四翼，无面目却识歌舞。丹霞黄昏里，它跳起上古之舞。你家小朋友想给它起个什么名字？`
- 话题标签（5 个）：`#山海经异兽巡游` `#帝江` `#上古神兽` `#VR180沉浸` `#亲子国风`

#### 做同款模板

- **模板名**：`丹火帝江｜上传丹霞暖色照生成会跳舞的无面神兽180°`
- **模板说明**：预填「六足四翼、无面目、丹火呼吸光」数量与五官排除锚点、慢节拍歌舞 4 镜分镜和 60–72 BPM 音频提示；使用者上传自己拍的暖色地貌/灯笼/陶罐/红墙照片作为场景与材质，可创造自己的「无面歌舞神兽」（鼓励亲子共创命名）；模板附肢体计数与频闪校验清单；发布即开放 remix，素材限自有/公版/授权。

#### 风险提示

- **IP**：帝江/混沌文本公版，但「圆胖黄色无面生物」是现代卡通高频造型，必须以敦煌壁画+矿物颜料的东方抽象路线与现代吉祥物拉开距离；提示词与负面块显式排除知名黄色胶囊/护目镜形象，不使用任何现代卡通参考图。
- **肖像/素材**：无人物；亲子营销文案不使用真实儿童肖像；若后续拍家人/孩子反应视频，须监护人同意并按平台规则标注。
- **晕动/审核**：舞蹈动作慢、跳跃低幅单向、镜头全固定；火光呼吸周期长；头显验收后再发布；亲子场景建议家长陪同、单期观看；保持温暖可爱，不往「混沌恐怖」方向演绎，避免「令人不适/有害未成年人」拒审。

---

## 五、发布、同步、抖音授权与模板发布（本人操作清单）

> 以下每一步都需要本人账号登录与确认；自动化脚本与协作代理只负责准备文案、提示词与文件，不接触账号密码、不代点发布。

### 5.1 单期发布流程（每期重复）

1. **本人验收成片**：佩戴 PICO 头显在 Story 中查看高规格母版（或在 Story Studio 网页端下载后用头显播放），过 §3.3 验收表；确认封面帧已选好、标题/简介/标签已按本手册复制。
2. **本人登录创作端**：在头显打开 PICO Story（使用本人豆包账号/手机号登录），或电脑浏览器打开 [Story Studio](https://story.picoxr.com/) 登录同一账号；确认账号内创作点余额与当期价目。
3. **新建系列专辑/故事**：创建专辑《山海经·异兽巡游》（如平台支持专辑/分集），按 01→05 顺序建立分集；单期发布时填写：
   - 标题：本卡「发布标题」（≤20 字，保留 `山海经异兽巡游0X｜集名` 前缀）；
   - 描述：本卡「简介」+ 可选互动问句；
   - 封面：本卡「封面构图」选定的高规格帧（必要时用剪辑工具后期加标题字后再上传，标题字不烧录进 AI 母版）；
   - 话题：本卡 5 个标签；发布页内若有当期官方话题位，以 App 内实际可选项为准。
4. **确认 AI 标识**：保留平台依《人工智能生成合成内容标识办法》添加的 AI 生成标识，不遮挡、不涂抹、不删除；若自行外发母版，按抖音/B 站/小红书/视频号各自规则勾选或标注「AI 生成」。
5. **提交审核与发布**：本人点击发布；状态可能为「审核中/已发布/未通过审核」。若未通过，该故事只能设为仅自己可见：对照平台固定 6 类拒绝原因（违法、违背公序良俗、有害未成年人、自残、性内容、令人不适）与本手册风险项整改（常见为边缘畸变、意外文字、惊悚元素），修改后重新发布。
6. **确认 PICO TV 同步**：Story 发布即自动同步分发至 PICO TV（发布确认页有明确提示），无需额外操作；发布后在 PICO TV 侧搜索系列名核对是否可见。
7. **抖音授权与外发（本人操作）**：
   - 在 Story App 内选择「关联抖音账号」，按 PICO 绑定手机号查找抖音账号，本人完成抖音开放平台授权链路后可一键发布；
   - 也可由本人下载母版与竖版切片，自行发布抖音/B 站/小红书/视频号：抖音前 12 字出钩子（如「山海经里的九尾狐，在我眼前展开九条尾巴」），B 站标题带 `PICO`/`VR180`/`山海经`/`AI` 搜索词，小红书埋「国风、亲子、VR、山海经」搜索词；各平台均标注 AI 生成。
8. **发布模板与拍同款**：作品发布且数据稳定后，本人在 Story Studio 用工作流模板节点画布（或在 App 内将作品存为 AIGC 模板/通过「拍同款」预填）发布本期模板，模板名与说明用本卡内容；可再建一个《山海经·异兽巡游》系列总工作流模板，把五期作为预设分支。注意：发布含声音/对话/提示词的模板即默认开放他人按「拍同款、参考图、AI 生成」使用并二次发布，模板内不得含未授权素材。
9. **评论运营（本人或经本人确认后执行）**：置顶一条「下一只想看谁？评论区点单」；记录高赞异兽提名作为后续加更（如饕餮、穷奇、精卫、夸父、西王母等公版候选）。

### 5.2 可选官方活动与收益动作（本人核对当期规则后参加）

- **社区优质内容投稿新机制**（PICO BBS 帖 7713739497896607744，2026-12-01 启用）：要求 Space Pro 相关原创视频 + 论坛同步帖；参与奖 ¥10/稿、每人每月 ≤2 次；抖音/B 站/小红书/视频号按 30 日播放给 ¥30–5000 阶梯；每月 1–7 日交数据，奖金发抖音钱包。本系列每期均可整理一条论坛同步帖与四平台链接，**投稿前本人打开原帖核对最新规则、版块与数据表**。
- **PICO 视频创作者激励计划**（[开发者页](https://developer-cn.picoxr.com/distribute/)，官方邮箱 creator@PICOXR.com）：长期征集互动叙事、6DoF/3DoF/VR180 内容，提供资金、设备、流量与发行支持；五期母版+模板跑通后，由本人用账号/邮箱提交系列样片与创作说明。
- 花样开箱类活动（如第 1 期 2027-01-04 截止）要求 Space Pro 实拍开箱，与本系列内容不直接匹配；若另做「用 Space Pro 做山海经」的幕后/开箱片可单独按活动帖规则投稿。
- 所有活动禁止搬运、刷量、夸大；异常互动会被取消资格并追回奖励。

### 5.3 发布节奏与数据归档

- 建议排期：第 01 期优先（跑通全链路与点数实测），之后每周一期固定日更新；每月 1–7 日本人汇总上月各平台链接与 30 日播放截图，用于 BBS 数据申报。
- 每期归档（本地个人工作目录，不进公开仓库）：提示词版本、参考图来源与授权记录、草稿任务 ID、母版文件、发布链接、审核状态、封面工程、各平台数据截图。

---

## 六、合规自查与风险应急

### 6.1 发布前合规清单

- [ ] 文本与形象：异兽出自公版古籍/古图传统；造型为原创，未参考任何现代影视、动画、游戏、卡通角色的具体形象；提示词与模板名无第三方 IP 专名。
- [ ] 素材授权：参考图为本人实拍、公有领域/CC0 数字资源或已授权素材；音乐/音效为原创、CC0 或平台授权曲库；AI 音乐按平台要求标识。
- [ ] 肖像：本系列无真人出镜；实拍参考图中无可识别第三方人脸；如后续加入家人/儿童画面，已取得监护人/本人同意。
- [ ] 商标：标题、封面、模板名、提示词不使用 PICO/Story/picoxr/picovr 标识与 logo；官方话题标签仅在参加官方活动时按活动帖要求使用。
- [ ] AI 标识：平台标识保留；外发内容按各平台规则显式标注 AI 生成。
- [ ] 内容安全：无违法与 12 类违法内容、无 11 类不良内容；无血腥惊悚、无性暗示、无危险行为诱导、无未成年人不当内容；帝江/九尾等题材保持祥瑞温和。
- [ ] 舒适安全：通过头显晕动验收；无频闪、无摇镜、距离合规；建议敏感观众先看 2D 切片或坐姿短时间观看。
- [ ] 公开仓库与文档：不含个人信息、账号、密钥、内网地址、设备序列号与未公开内部资料。

### 6.2 审核被拒与侵权应急

- **审核未通过**：作品仅可设为仅自己可见；按拒绝原因（6 类固定原因）对照整改——画面类问题（边缘畸变、意外文字、惊悚感）重新生成或剪辑，文案类问题修改标题简介；整改后可重发，不强行公开。
- **侵权投诉**：平台按《侵权投诉及申诉指引》经站内反馈或官方邮箱 service@picoxr.com 受理通知—下架—申诉，材料会转送被投诉人，20 日内未起诉可恢复；若收到投诉，本人备齐古籍出处链接、原创定妆图、提示词版本与生成记录进行申诉；恶意侵权会入失信名单。
- **模板 remix 风险**：模板公开后他人二次创作不可控；模板说明中写明「仅可使用自有/公版/授权素材」，并在模板提示词中保留 IP 排除块；发现他人模板盗用本系列原创定妆图，按平台侵权流程处理。
- **点数与成本异常**：生成前核对预计消耗；失败任务确认自动返还；若出现扣费争议，本人通过站内反馈/客服渠道处理，不在公开文档记录账号与订单信息。

---

## 七、参考资料（规则与工艺依据，核查日期 2026-12-04）

**平台规则与产品**

1. PICO Story 用户服务协议（2026-12-02 生效）：https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/Pico/981271d1-dc82-4825-972f-479153f4fd3d.html
2. PICO Story《AI 功能使用须知》：https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/Pico/5838bf4f-d5aa-4560-8648-0d9c86389197.html
3. PICO《侵权投诉及申诉指引》：https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/Pico/a8aabd48-0d26-410c-b01f-f98ed45365f7.html
4. 模型备案公示说明：https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/Pico/2c103a77-915c-4a86-9908-2dd6a701e70d.html
5. Story Studio 官网：https://story.picoxr.com/
6. PICO BBS 社区优质内容投稿新机制帖：https://bbs.picoxr.com/post/7713739497896607744
7. PICO 视频创作者激励计划：https://developer-cn.picoxr.com/distribute/

**古籍文本（公有领域）**

8. 《山海经》全文（中国哲学书电子化计划）：https://ctext.org/shan-hai-jing/zh
9. 《庄子·逍遥游》（中国哲学书电子化计划）：https://ctext.org/zhuangzi/xiaoyao-you/zh

**Seedance / 提示词工艺**

10. 火山引擎 Seedance 2.0 官方提示词指南：https://docs.volcengine.com/docs/82379/2222480?lang=zh
11. Seedance 2.5 提示词指南（四段式框架与时间轴）：https://docs.seedance.tv/zh/seedance-2-5-prompting-guide
12. Dreamina Seedance 2.5 Prompt Formula & Examples：https://dreamina.capcut.com/seedance/seedance-2-5-prompt
13. Seedance 2.5 Draft 样片模式（480p 选镜头、原生 1080p 成片）：https://dreamina.capcut.com/seedance/seedance-2-5-draft

**VR180 镜头语言与舒适度**

14. Jeff Ewen 3D — Immersive Workflow（水平、匀速前进、禁摇镜、黑场眨眼、60/90fps）：https://www.jeffewen3d.com/workflow/immersive.html
15. Mixed News — 两位 VR180 导演访谈（主体距离、镜长、硬切）：https://mixed-news.com/en/shooting-vr-films-despite-motion-sickness-an-interview-with-two-vr-180-experts/
16. Microsoft Learn — Mixed Reality Comfort（距离预算、视线角度、帧率、晕动规避）：https://learn.microsoft.com/en-us/windows/mixed-reality/design/comfort
17. Apple Developer — Apple Immersive Video 规格：https://developer.apple.com/apple-immersive-video/
18. arXiv — Less Cybersickness, Please（立体不一致与晕动）：https://arxiv.org/html/2406.09313v1

**题材风向佐证（公开网页，2026-12-04 核查）**

19. 腾讯新闻 — AI 短片《穿越山海经》传播数据报道：http://news.qq.com/rain/a/20260712A0864D00
20. B 站 AI 山海经电影《吉量》：https://www.bilibili.com/video/BV1fHPdzJE1f/
21. 网易 — PICO Story/Seedance Space 体验稿（官方片单与「回到那一刻」演示）：https://www.163.com/dy/article/LD7LHLUH051190RS.html

---

*本手册是《山海经·异兽巡游》五期的统一执行底本：提示词块可直接复制，清单需本人逐项验收，发布与授权动作一律本人操作。制作中如平台界面、档位名称、价目或活动规则变化，以本人账号内实际页面与官方公告为准，并回写本文件对应条目。*
