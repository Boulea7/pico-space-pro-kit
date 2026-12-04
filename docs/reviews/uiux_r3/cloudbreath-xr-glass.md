# 云息 Cloudbreath XR · 白色液态玻璃与视觉评审（uiux_r3）

- 评审日期：2026-12-04
- 评审对象：`/Users/ln/Developer/Personal/cloudbreath-xr`（云息 Cloudbreath v0.1.0，`vibelab.yaml:54-55`；PICO Space Pro / PICO OS 6，Kotlin + PICO Spatial Compose）
- 本任务视角：① 白色液态玻璃合规性；② 云团 3D 质感（是否还有硬边阴影）；③ 节律卡片与时长选择的层次；④ 固定提示音行；⑤ 打卡窗趋势图与日历；⑥ 商店海报/详情图
- 证据来源（均为本机文件）：`store/screens/real-*.png` 11 张全部用 Read 打开（含中英就绪屏、吸气/暂停/程序/完成、日历三态、设置两屏）、`store/poster-2560x1440.jpg`、`store/square-poster-1024.jpg`、`store/detail-1/3/5/6.jpg`；源码 `app/src/main/kotlin/io/github/boulea7/cloudbreath/` 下 `tokens/CloudbreathTokens.kt`、`ui/CloudCanvas.kt`、`ui/CloudControls.kt`、`ui/BreathStageScreen.kt`、`ui/JournalWindow.kt`、`ui/BreathCompanionBar.kt`、`i18n/CloudbreathStrings.kt`；截图测试 `app/src/test/kotlin/.../screenshot/StoreScreenScreenshotTest.kt`；物料脚本 `tools/make_poster.py`；`store/README.md`、`ASSET_CREDITS.md`、`docs/SPEC.md`；玻璃套件 `/Users/ln/Developer/Personal/pico-design-lab/glass/v1/compose/GlassTokens.kt`
- 取证方式：关键区域用项目 `.venv` 的 Pillow 裁剪放大与像素采样，结论与源码行号互证；未运行应用、未执行 adb、未重跑截图任务（避免改写仓库内截图）
- 证据边界：截图是 Roborazzi/Robolectric 在 JVM 渲染的真实 Compose 树（`store/README.md`「Regenerate the JVM-rendered real Compose screens」一节；`StoreScreenScreenshotTest.kt:199-213` 的渐变背景是测试专用背板，非应用代码）；动画流畅度、真机玻璃模糊/透视效果无法从静态图判定，标「待核」
- 同目录姊妹评审 `cloudbreath-xr-onboarding.md` 覆盖首次使用路径、文案与非医疗声明；本文只取其与视觉层次交叉的发现并补充像素级证据，不重复文案评审

## 总体评分：11.5 / 15

一句话结论：**这套界面的设计语言完成度明显高于一般参赛作品**——暖奶白液态玻璃令牌与官方玻璃套件色值逐字对齐、同心圆角与 60dp 命中规范执行到位、云团旧版硬边「托盘阴影」已在代码与最新截图中确认消除、日历五档强度与统计架构扎实；但 R3 截图里有一个必须修的布局缺陷：配置列底部的 22dp 渐隐遮罩会在默认 1120×680 首屏直接洗白选中的时长按钮、把进行中锁定提示和 Soundscape 分段器压成残字/蓝斑，且这些帧已进入海报与 detail 营销图；云团仍停留在「渐变矢量+描边」的 2D 质感，距离图标里那颗更立体的品牌云还有一档差距；趋势图缺数值刻度、日历禁用翻页箭头渲染近不可见。修掉 V01–V04 并重做云团光影后，预计可达 13/15。

| 评审视角 | 评分（/3） | 核心判断 |
| --- | --- | --- |
| 白色液态玻璃合规性 | 2.3 | 色值/圆角/渐变边/无黑描边高度合规；缺背景模糊折射层，实色卡偏多，减少透明度模式丢边，1dp rim 在缩略尺度偏弱 |
| 云团 3D 质感 | 2.0 | 硬边阴影已消除（本轮最重要的正向确认）；但体积建模弱、puff 弧边与轮廓描边明显、蓝影偏色、与图标云不统一 |
| 节律卡片与时长层次 | 2.3 | 选中语言统一、分组清楚；折叠渐隐洗白选中 chip（实证）、序列选中态矛盾、云下副行是静态全节律清单、CTA 轴偏移 |
| 固定提示音行 | 2.6 | 钉底工程决策正确、一行五元素平衡、品牌色与对比度处理细致；大字号拥挤待核、卡中卡材质权重略重 |
| 打卡窗趋势图与日历 | 2.3 | 信息架构完整、五档强度/今天环/语义描述扎实；趋势无单位数值、禁用箭头像素级过淡、空态贴折、今天标记被高强度格抢焦 |
| **合计** | **11.5 / 15** | 良好偏上、接近商店上架水准；P1 缺陷集中在「折叠渐隐与内容碰撞」这一个根因 |

## 评审素材清单（均为本次实际打开的文件）

| 文件（`store/` 下） | 尺寸/性质 | 本次看到的关键视觉事实 |
| --- | --- | --- |
| `screens/real-stage-ready-zh.png` | 2240×1360（1120×680dp@2x） | 默认共振+5 分钟；云团、左栏四组、固定提示音行；云下静态三节律副行；底部 fold 处「音景」残字 |
| `screens/real-stage-ready-en.png` | 2240×1360 | 英文无溢出；语言钮显示「中文」；Soundscape 分段器被渐隐洗成蓝斑 |
| `screens/real-stage-program-zh.png` | 2240×1360（13:15 重渲染） | 睡前放松序列运行中（序列 2/2·4-7-8）；三组蓝色选中态并存；5 分钟选中 chip 底部被渐变洗白 |
| `screens/real-stage-inhale-zh.png` | 2240×1360 | 4-7-8 吸气 2；锁定提示淡灰压在 fold；进度条与剩余时间一致 |
| `screens/real-stage-paused-zh.png` | 2240×1360 | 「已暂停」玻璃胶囊压在云体中下；「继续」CTA；锁定提示同样偏淡 |
| `screens/real-completion-zh.png` | 2240×1360 | 完成模态：绿勾、三指标、再来一次/查看日历/返回；scrim 为暖灰非纯黑 |
| `screens/real-journal-calendar-zh.png` | 1520×1960（760×980dp@2x，13:15） | 四指标 12/137/22/4；近 7 天柱图；2026-12 日历 1–4 打卡；右翻页箭头极淡；最近记录「自然完成」绿签 |
| `screens/real-journal-empty-zh.png` | 1520×1960（13:15） | 全 0 指标；零值占位灰线；今天 12/4 蓝环；空记录文案贴近折叠线 |
| `screens/real-journal-companion-zh.png` | 1520×2080（760×1040dp@2x） | 顶部伴侣条「吸气 2 秒」+相位进度条约 70%（与夹具 2.8s/4s 一致） |
| `screens/real-settings-top-zh.png` | 720×1360（360×680dp@2x） | 语言/字号/四个开关；减少透明度为开；底缘切掉下一行（图标尖+文字顶+35% 顶） |
| `screens/real-settings-soundscape-zh.png` | 720×1360 | 雨 45%/森林鸟鸣 60%/风 35% 三通道开关+粗滑块+蓝色线性图标 |
| `poster-2560x1440.jpg` | 2560×1440 | 左标题+卖点 chips+右真实舞台 mockup；同心蓝环；mockup 带白+淡蓝双层框 |
| `square-poster-1024.jpg` | 1024×1024 | 玻璃 squircle 图标+蓝卡白云+云息/Cloudbreath 字标；云的体积感强于舞台云 |
| `detail-1.jpg` | 2560×1440 | 舞台大图合成；嵌入帧中锁定提示 ghost 可见 |
| `detail-5.jpg` | 2560×1440 | 无障碍合成，使用 settings-top 帧；底部切行在 mockup 下缘可见 |
| `detail-3/6.jpg` | 2560×1440 | 日历/伴侣日历合成；趋势图与日历在营销尺度下的可读性 |

## 一、白色液态玻璃合规性：令牌层高度忠实，材质层只做到「半透明奶白卡片」

项目在 `docs/SPEC.md:44` 明确声明视觉取白色液态玻璃套件 `~/Developer/Personal/pico-design-lab/glass/v1` 的四层材质、渐变反光边与对比度核算，品牌强调色改为柔雾云蓝。逐项核对结果：

**合规且做得好的部分（可直接作为后续轮次的基准）**

1. 色值 1:1 移植。`CloudbreathTokens.kt:77-91` 的 `GlassWindow=0xDBFCFAF5`（86% 暖奶白）、`GlassElevated=0xF0FDFBF7`（94%）、`GlassCard=0xB8FFFDF8`（72%）与套件 `GlassTokens.kt:117-119` 的 GlassWindow/Strong/Card ARGB 完全一致；暖墨文字 `TextPrimary=0xFF23201A`、`TextSecondary=0xFF4C463C`、`TextMuted=0xFF6B6354`（`CloudbreathTokens.kt:127-129`）也与套件 Ink1/2/3（`GlassTokens.kt:62-64`）相同。品牌蓝 `AccentSurface=#4A63E8` 是对套件黏土橙 `#C05F3C`（`GlassTokens.kt:68`）的有意替换，且代码注释给出白字对比约 5:1（`CloudbreathTokens.kt:135` 注释为 ~5:1、`BreathStageScreen.kt:1145` 注释为 ~4.95:1）。
2. 同心圆角体系完整：窗口 32dp → 面板 22dp → 卡片 20dp → 控件 16dp → 单元格 14dp → 胶囊 999dp（`CloudbreathTokens.kt:66-71`），截图中外窗、左栏、节律卡、时长 chip、提示音行、按钮的圆角层级与该序列一致。
3. 全仓没有黑色/深灰实线描边：玻璃边统一走 `EdgeLight` 1dp 渐变刷（左上白高光→中段近透明→右下 `0x90B9C8FF` 冷蓝反弹，`CloudbreathTokens.kt:108-115`），分隔线与轨道用暖低 alpha 发丝色（`:162-165`）；模态 scrim 是暖棕低 alpha `0x423A3226` 而非纯黑（`:93`），完成页截图的压暗层呈暖灰，符合套件「never pure black」。
4. 人体工学硬指标落到修饰符：`spatialHitTarget()` 强制 60dp 最小命中（`:41,237-239`），相邻控件 ≥16dp、破坏性组 24dp（`:42-43`）；开关/滑块均挂该修饰符（`CloudControls.kt:113-116,168-173,294-307`）。
5. 对比度有工程化补救：日历强度格早期半透明蓝填充导致白字仅 1.8–2.5:1，现改为在奶卡上预混的五档不透明色阶，深色对勾/数字在最强档仍 ≥6:1（`CloudbreathTokens.kt:168-191`；`JournalWindow.kt:651-653` 注释）。截图 `real-journal-calendar-zh.png` 中 1–4 日的蓝格+深色对勾清晰可读。

**与套件规范的差距（视觉层面）**

- **G1 没有模糊/折射层，「液态玻璃」的材质特征缺失一半。** 套件对四层材质的核心定义是透明度+背景模糊+饱和度（`GlassTokens.kt:38-41` 材质说明与 `:246-250` 模糊令牌：Window blur 34/saturate 1.6、Card blur 16、Chrome blur 42/1.9、Strong 94%）。应用的玻璃修饰符 `cloudGlassSurface`（`CloudbreathTokens.kt:246-259`）实际只做：2dp 冷色阴影 → clip → alpha 填充 → `FaceLight` 线性柔光叠层（`:96-101`）→ 1dp 渐变 border；没有任何 backdrop blur / 折射。JVM 截图里卡片背后只有测试渐变背板（`StoreScreenScreenshotTest.kt:199-213`），所以静态图观感是「暖白卡片+细边+轻影」，玻璃的通透与折射感主要靠 86%/72% 两档 alpha 叠色暗示。真机 PICO 窗口材质是否自带背景模糊、Compose 层能否加 RenderEffect 模糊，**待核**；建议在真机或带模糊背板的截图宿主上复验。
- **G2 卡内控件大面积使用不透明米色，层级从「玻璃叠玻璃」变成「实色卡叠实色卡」。** 未选中的序列 chip、节律卡、时长 chip 与固定提示音行的填充都是 `GlassSurface=0xFFF4F1EA`（完全不透明，`CloudbreathTokens.kt:83`；使用点 `CloudControls.kt:338`、`BreathStageScreen.kt:1051,1107`、`CloudControls.kt:270`）。在 `real-stage-ready-zh.png` 放大图中，左栏 72% 半透明面板上的三张节律卡、三个时长钮、提示音行都是均匀米色实面，彼此靠 1dp 边和极轻阴影区分；这保证了可读性，但让「白色液态玻璃」的材质叙事在最常被看到的左栏失效。套件本身也提供 Paper 实色兜底（`GlassTokens.kt:54-60`，Paper0Light=`0xFFF4F1EA`），所以这是设计取舍而非错误，建议至少让提示音钉底行与未选中节律卡改用 `GlassCard`/`GlassPlate` 半透明档，恢复一层通透。
- **G3 「减少透明度」模式直接删掉玻璃边与阴影。** `CloudbreathTokens.kt:252`：`if (opaque) return this.clip(shape).background(fill.copy(alpha = 1f))`——opaque 路径不画 shadow、FaceLight、rim。`real-settings-top-zh.png` 的夹具恰好打开了「减少透明度」（开关蓝色 ON），整页是近纯色 `#FDFBF7` 暖白 sheet，只有圆角外露出测试蓝紫背板，卡片边界几乎只剩圆角轮廓；该图又被 `detail-5.jpg` 用作无障碍卖点（detail-5 卖点条目明确写「减少透明度切换纯白实底玻璃」，见 `tools/make_poster.py:394` 的 `DETAIL5_BULLETS`；标题文案在 `:389`）。作为无障碍模式这是合理取舍，但建议 opaque 模式保留 1dp 暖发丝边（`HairlineStrong`）与更轻的阴影，避免控件群在实底上失去分组边界。
- **G4 rim 比套件细一档，在商店缩略尺度几乎消失。** 套件规定 1.5dp 反射渐变 rim（`GlassTokens.kt:43-46` 说明、`:258` `RimWidth=1.5.dp`），应用玻璃边是 1dp（`CloudbreathTokens.kt:258`），云团描边 1.4dp（`CloudCanvas.kt:170`）；1dp@xhdpi 仅 2px 且渐变中段 alpha 低至 0.12/透明（`:108-115`）。在 2240px 原图上外窗边缘尚可辨，缩到 detail/poster 里约 900px 宽的 mockup 后基本看不见；而海报合成脚本反而给截图加了 4px 白边+2px 品牌蓝内框（`tools/make_poster.py:298-302`），营销框的边比应用内任何玻璃边都重（见第六节 V18）。

## 二、云团 3D 质感：硬边阴影确认已消除，但「体积云」尚未成立

这是本轮任务的重点核查项，结论分两层：

**已修复并经截图+源码互证的部分（应在评审中明确肯定）**

- 旧版云底是 `drawOval` 硬边椭圆，会在云下形成突发的 `#DEE6FB`「托盘」色带；现实现改为把径向渐变圆 `scale(scaleY=0.32)` 压成扁椭圆，三色标 `CloudShade 22% → 8% → 透明`，每一侧都羽化到透明（`CloudCanvas.kt:136-155`，注释完整记录了替换原因）。该修复随提交 `bd7eddf`（feat: … and soft cloud shadow）进入，`CloudCanvas.kt` 文件 mtime 08:35 早于 09:38 截图批次。
- 对 `real-stage-ready-zh.png` 云区裁剪放大（`/tmp/cb-review-crops/cloud-ready.png`，源区域 (1150,330)-(2000,800)）与 `real-stage-paused-zh.png` 云区（`cloud-paused.png`）检查：云底蓝色阴影是连续径向羽化的椭圆，**没有硬边、没有托盘状色带**；暂停胶囊压在云体上时阴影也未出现新的硬边。任务问的「是否还有硬边阴影」——答案是：静态截图中已无硬边阴影。

**仍然存在的 3D 质感问题**

- **C1 云体是「单路径渐变+三个白色径向光斑」的 2D 画法，体积明暗跨度太小。** 身体填充是 `#FFFFFF → #E9F0FC` 的纵向渐变（`CloudCanvas.kt:110-117`；令牌 `CloudWhiteTop/CloudWhiteBottom` 见 `CloudbreathTokens.kt:196-197`），底部只比顶部冷 11 个色阶；三个「puff 高光」是 White 0.85→透明的径向圆（`:119-134`），白叠在近白身体上，高光与身体的明度差很弱。放大图里三个顶 puff 的分界主要靠轮廓路径在谷点的 rim 弧线表达，云团整体像一块柔和的矢量贴纸，而不是有受光面/背光面的体积云。
- **C2 1.4dp 渐变 rim 沿整段轮廓描边，强化了「描边插画」感。** `CloudCanvas.kt:157-174` 的描边刷从白 0.95 过渡到 `CloudRim=#DCE8FF` 0.85；在放大裁剪中，云底有一条连续可见的浅蓝弧线、左右 lobe 外缘有清晰浅蓝轮廓，顶部三个 puff 的轮廓弧也因云体与背板明度接近而成为主要边缘线索。真实 3D 云的边缘是散射羽化的，不会有均匀描边线；建议把 rim 改为不对称光边（左上仅保留极弱高光、右下冷反弹再降 alpha），或直接去掉整圈描边、改用边缘羽化的浅色外发光。
- **C3 云底蓝色椭圆的色饱和与位置仍像「蓝色水洼」而非接触阴影。** 阴影核心实际色是品牌蓝 `#4A63E8` 以 22% alpha 绘制（`CloudbreathTokens.kt:198` 的 `CloudShade=0x144A63E8` 在 `CloudCanvas.kt:147` 被 `copy(alpha=0.22f)` 替换 alpha），且椭圆中心在路径基线 y(68)、纵向覆盖云体下沿内部（坐标换算见 `CloudCanvas.kt:74-75,141`）。裁剪图中云底中央有一团可辨的紫蓝晕（约源图 (1560-1620, 740-790)），在暖白面板上偏「彩色光斑」。建议阴影改用中性暖灰（如 `#5E5240` 低 alpha）做接触阴影、另加一层极淡品牌蓝反光并进一步扩大羽化半径。
- **C4 舞台云与品牌图标云是两套绘制、立体度不一致。** 舞台 hero 云是 `CloudCanvas.kt` 的自绘三 puff 路径；左上角标与伴侣条用的是 `CloudIcons.kt:20` 的 `CloudBrand` ImageVector（实心品牌蓝，34dp/20dp）；商店图标云则由 `tools/make_cloud_source.py` 把 CloudBrand 矢量栅格化为「glowing soft-white cloud with a faint #4A63E8 base shade and soft white/blue halos」（`store/README.md`「Regenerate the cloud source and the icon set」），再经 `tools/make_icon.py` 放进蓝色玻璃卡。`store/square-poster-1024.jpg` 与 `store/icon-1024.jpg` 中蓝卡内的白云有明显的底部灰蓝明暗与球面高光，体积感强于舞台上的大白云；评审者在商店图标与应用首屏之间会感到「同一朵云两种质感」。建议以图标云的光影语言反哺 `CloudCanvas`（或让舞台直接使用带光影的云源/3D 层）。
- **C5 静态姿态与动效待核。** READY/COMPLETED 时云固定在 `READY_SCALE≈0.92` 待机姿态、无独立动画时钟（`CloudCanvas.kt:29-30,42-47`）；呼吸缩放由引擎帧驱动（`BreathMotion.scaleFor`），静态截图无法判断胀缩曲线与光影是否随呼吸变化。建议补一段录屏或在真机核验「吸气云胀、呼气云缩」的幅度与高光联动（`docs/ROADSHOW.md:11` 还写了主窗口云自行呼吸的演示分镜，与 READY 静态实现的一致性由姊妹评审跟踪）。

## 三、节律卡片与时长选择的层次：选择语言统一，但折叠区与序列状态破坏了层次

**做得好的层次设计**

- 三组选择用同一套 `CloudChoiceChip`/`ModeCard` 语言：未选=暖米实面+`EdgeLight` 渐变边+暖墨文字；选中=品牌蓝实底 `#4A63E8`+`SelectedRim` 白到浅蓝渐变边+白色文字，节律卡右侧加 24dp 对勾圆图标（`CloudControls.kt:325-386`；`BreathStageScreen.kt:1148-1155`）。选中态在 1.5–2m 空间距离下仍醒目，且代码特意规定锁定时「选中 chip 保持 alpha=1、未选退到 0.6」（`CloudControls.kt:354-358`；`BreathStageScreen.kt:1117-1120`），`real-stage-inhale-zh.png` 中 4-7-8 蓝卡确实是左栏最亮元素。
- 信息层级有明确字号阶梯：分区标题 18sp SemiBold（`CloudbreathTokens.kt:208`）、卡名 17sp Strong、卡内参数 15sp Medium muted；时长用 `compact=true` 的 15sp 单行 chip（`CloudControls.kt:376-379`；`BreathStageScreen.kt:794`），视觉权重低于节律大卡，符合「节律是主决策、时长是次参数」的关系。
- 练习序列卡采用双行（名称 17sp + 总分钟 15sp）左对齐，选中蓝底；选中后在卡下出现一行构成说明「共振 3 分钟 → 4-7-8 5 分钟」（`BreathStageScreen.kt:742-753`），`real-stage-program-zh.png` 中该行清晰可读。
- 舞台侧的当前状态层次完整：序列段胶囊（蓝底浅玻璃 pill，`BreathStageScreen.kt:1237-1256`）→ 相位词 22sp + 44sp 蓝色倒计时（`:1282-1307`）→ 10dp 进度条+剩余 mm:ss+周期数（`:1319-1349`）→ 主 CTA。`real-stage-inhale-zh.png` 中进度条左端仅约 1% 细蓝条，与「剩余 04:58」（5 分钟场已过 2 秒）一致；`real-stage-program-zh.png` 进度条填充约 38%（像素核对：轨 x≈1009–1800、渐变填充止于约 x=1308），与 8 分钟序列已过约 3 分钟、处于第 2 段一致（夹具 `StoreScreenFixtures.kt:341,344`：首段 180s + 第二段 2.8s，占 480s 约 38%）。

**层次问题（按严重度）**

- **H1（P1，像素实证）折叠渐隐遮罩直接洗白选中的时长按钮。** 配置滚动列底部叠了一个 22dp 高的 `ConfigScrollBottomFade`，渐变在最后 40% 才 ramp 到不透明奶白 `GlassWindowOpaque`（`BreathStageScreen.kt:947-960`）。程序页因选中序列多出一行构成文案，时长行整体下移约 45px，选中的「5 分钟」chip 底部约 20dp 落进 fade 区：对 `real-stage-program-zh.png` 的像素剖面（x=600 列）显示 chip 实蓝 `(74,99,232)` 只维持到 y≈1090，随后 y1102→1132 依次为 `(102,123,234)/(126,143,236)/(151,164,238)/(199,205,242)/(223,225,244)`，到 y1138 回到面板底色 `(247,246,246)`；放大裁剪 `/tmp/cb-review-crops/prog-chip-zoom.png` 中按钮下三分之一像溶解在白光里、底圆角消失。对照 `real-stage-ready-zh.png` 与 `real-stage-inhale-zh.png` 同一 chip 剖面在 y1096 后即正常 rim/底色。一个代表「当前选择」的主蓝色控件呈现出故障感，是本轮最刺眼的缺陷。
- **H2（P1）同一 fade 在其余主屏帧吃掉真实文字。** 运行态时长组下方的锁定提示「练习进行中，模式与时长将在下次练习生效」（`CloudbreathStrings.kt:179`；渲染 `BreathStageScreen.kt:798-805`）在 inhale/paused/program 三帧中都位于 fade 带内，呈极浅灰、近乎残字（裁剪 `panel-bottom-inhale.png`）；READY 态没有锁定提示，紧随时长组的 Soundscape 分区标题「音景」/「Soundscape」与四个分段 chip 被 fade 截断——`real-stage-ready-en.png` 中 "Soundscape" 标题尚可读，其下分段器只剩顶部，选中的 Rain 蓝 chip 被洗成一块蓝色弧斑；中文 ready 帧同位置是「音景」二字的残顶（裁剪 `panel-bottom-ready.png`）。fade 的设计意图是「让到达视口边缘的行溶解而非硬切」（`BreathStageScreen.kt:912-914` 与 `:939-948` 注释），但默认 1120×680 下内容密度使 fade 恰好压在有意义的控件/提示上，而不是空白区。该缺陷已随 `detail-1.jpg`（用 inhale 帧）和 `poster-2560x1440.jpg`（用 inhale 帧合成，`store/README.md` 物料映射）进入商店物料，营销图里 ghost 提示可见。
- **H3（P1，视觉层次角度）序列运行时三个分组同时亮蓝，真实当前段反而在右侧小胶囊里。** `real-stage-program-zh.png` 中「睡前放松」序列卡蓝底、节律卡「共振呼吸」蓝勾、时长「5 分钟」蓝底三处选中态并存；但该序列实际是「共振 3 分钟 → 4-7-8 5 分钟」，截图时刻已在第 2 段 4-7-8（舞台胶囊「序列 2/2 · 4-7-8 呼吸」）。根因是点序列只写 `lastProgramId`、不改 `lastMode/lastDurationMinutes`（姊妹评审已引 `state/CloudbreathController.kt:215-218`），而三组勾选分别读这三个字段（`BreathStageScreen.kt:730,763,785`）。从视觉层次看，左栏三个等权重蓝色面争夺视线，用户无法从「选中态」读出当前节律；建议序列激活时把节律/时长组切换为只读的「序列编排轴」（高亮当前段、淡化未到段），或至少让手动组在序列模式下不显示勾选。
- **H4（P1）READY 云下副行是与选择无关的静态全节律清单。** `hintReadyModes` 恒为「4-7-8 · 方块 4-4-4-4 · 共振约 5.5 次/分」（`CloudbreathStrings.kt:190`，英文 `:329`），在 READY 态无条件渲染于手势提示下方（`BreathStageScreen.kt:1275-1280`）。`real-stage-ready-zh.png` 当前选中的是「共振呼吸/5 分钟」，副行却把三种节律并列，且其字号/颜色（15sp muted）紧贴主提示「注视云团，捏合开始」（17sp Strong），视觉上像本次会话的参数摘要，实际是功能罗列；信息与卡片区重复，还会让用户误以为三者都会练。建议改为动态摘要，如「共振呼吸 · 约 5.5 次/分 · 5 分钟」，随选中项更新。
- **H5（P3）顶栏语言钮形状与同排不一致、蓝色权重过高。** 「打卡日历」「设置」是米色胶囊（`TopBarAction` 默认 `GlassControl` 容器，`BreathStageScreen.kt:582-600`），语言钮 `accent=true` 用品牌蓝 Button，在截图中呈正圆（约 56dp）白字「EN/中文」（`BreathStageScreen.kt:556-560`；`real-stage-ready-zh.png` 右上、`real-stage-ready-en.png` 右上）。圆形与胶囊两种形状语言并排，且蓝圆是顶栏唯一实心蓝，与左栏选中卡、底部主 CTA 形成多处同色焦点；建议语言钮改为米色胶囊+蓝色文字/地球图标，或把圆形语言钮纳入统一的圆形图标钮体系。
- **H6（P3）舞台主控制行左对齐，偏离云团中轴。** 云团与「吸气 2」、手势提示都在舞台列居中（hero Box `contentAlignment=Center`、底部 Column `align(BottomCenter)`，`BreathStageScreen.kt:1189,1227-1231`），但「开始/暂停/继续 + 结束」控制 Row 是 `fillMaxWidth` 且按钮 wrap 内容、从左起排（`BreathStageScreen.kt:1352-1396`）；截图中 CTA 左缘约在源图 x=1010（舞台列左缘 x≈1008），而云团中心约 x=1580。进度条 Row 同样通栏左起（`:1319-1330`），所以控制行与进度条共享左轴、与云团共享中轴，形成两条构图轴。鉴于主要交互是注视云团捏合、按钮只是兜底，影响不大；建议控制行在舞台列内居中或设最大宽度与进度条对齐。

## 四、固定提示音行：本轮完成度最高的组件，钉底策略正确

- **决策与实现可核验。** 提示音（相位 cue）开关+音量被抽成 `CueSoundCompactRow`，作为配置面板滚动 Box 之外的钉底 footer 直接挂在 `ConfigPanel` Column 末尾（`CloudControls.kt:240-317`；挂载 `BreathStageScreen.kt:908-929`；修复提交 `81ff964 fix: keep cue sound switch and volume above the main-window fold`）。在全部 6 张主屏截图中该行都完整可见于默认 1120×680 首屏，没有被折叠——这正是该组件的设计目标（`CloudControls.kt:241-248` 注释）。
- **一行五元素的节奏平衡好。** 20dp 蓝色喇叭图标（启用时 `AccentInk`）→ 15sp Strong「提示音」→ 品牌蓝 Switch（白 thumb，关闭轨用暖发丝色而非系统 Azure，`CloudControls.kt:59-64`）→ `weight(1f)` 粗滑块（蓝填充 `#4A63E8`、暖灰轨道 `HairlineStrong`、白圆 thumb 带蓝环，`:74-81`）→ 15sp Strong「35%」。`real-stage-ready-zh.png` 中滑块填充位置与 35% 一致；开关 ON 时图标与标签转深色（`:280,287`），关闭时整体转 muted 且滑块 `enabled=checked`（`:301`），状态反馈完整。
- **材质与层次**：该行自带 `cloudGlassSurface`（16dp 圆角、`GlassSurface` 米实底、渐变 rim、轻影，`CloudControls.kt:268-272`），在 72% 半透明配置面板内形成一个清晰的「工具条」容器，视觉上像固定底栏；与上方滚动区之间有 6dp 面板间距（`BreathStageScreen.kt:696`）。它是左栏视觉权重第二高的元素（仅次于蓝色选中卡），对一个次级音频设置而言权重略高，但因为它承载「练习中也能随时调提示音」的高频需求，合理。
- **可改进点**：① 该行与未选中节律卡同为不透明 `GlassSurface`，材质上没有「钉底工具条」的差异化（见 G2）；② 五元素同行在 `textScale=1.3`（特大）时，标签与百分比 `maxLines=1` 不缩、Switch 挂 60dp 命中修饰、滑块 `weight(1f)` 被压缩，440dp 面板（内容宽约 408dp、行内 padding 后约 384dp）下滑块可能窄于舒适值——现有截图全部为默认字号，设置顶屏虽显示「大」选中但那是 360dp 设置窗，**主屏大字号组合待核**（建议补截图矩阵，见 V20）；③ 提示音与设置子窗口的「相位提示音」开关/音量是同一状态的两处入口（`SettingsSubwindow.kt`），两处数值在截图中分别为 35%（主屏 cue 行）与设置顶屏底缘被切的 35%，一致，但设置顶屏把该行切在 fold（V13）。

## 五、打卡窗的趋势图与日历：架构扎实、语义完整，图表的「可读数据」与禁用态细节不足

**信息架构与合规亮点**

- 打卡窗是独立第二窗口（760×980dp，`CloudbreathTokens.kt:56-57`；`Main.kt` WindowContainer 尺寸由测试注释引用，`StoreScreenScreenshotTest.kt:296-300`），根容器用 86% 玻璃+32dp 圆角（`JournalWindow.kt:157-162`），内部自上而下：可选伴侣条 → 标题+蓝色「< 关闭」 → 四指标卡 → 近 7 天趋势卡 → 月历卡 → 最近记录。`real-journal-calendar-zh.png` 在一屏内完整呈现除第二条记录外的全部模块，密度控制好。
- 四指标 `MetricTile` 用 30sp `AccentInk=#3D55D6` 数字+15sp muted 标签（`JournalWindow.kt:570-604`），蓝数字在 72% 玻璃卡上对比充足；12 连续天数 / 137 累计分钟 / 22 练习次数 / 4 本月打卡与月历 1–4 日四个打卡格、最近记录「12月4日 4-7-8 呼吸·5 分钟 · 自然完成」互相印证（截图内数据自洽；完成模态的 3/13/3 是另一套夹具状态，见下「数据口径」）。
- 趋势图代码语义清楚：最右柱=今天用品牌实蓝，其余正值日用 35% 品牌蓝，零值日渲染 3dp 暖灰占位柱保持七列稳定；柱高 4–44dp 按周最大值归一（`JournalWindow.kt:488-542`）；每根柱有 `trendBarDescription(label, minutes)` 语义描述（`:553-555`），星期标签由真实日期反推（`JournalWindow.kt:285-289`），与 2026-12-04 为周五、标签序列「六日一二三四五」正确对应。空态 `real-journal-empty-zh.png` 的七根等长灰线即零值占位，不是渲染错误。
- 月历是周一开头的固定 6 行网格（`JournalWindow.kt:400-413`），跨月溢出日期（11/30、次年 1/1–1/10）用 35% muted（`:651-655`）；打卡格用五档预混蓝阶+深色对勾（`CloudbreathTokens.kt:178-191`；`JournalWindow.kt:628-664`）；今天有 1.5dp `TodayRing` 渐变环+数字加粗（`JournalWindow.kt:632-638,646`）；月份导航左箭头始终可用、右箭头在当前月禁用并钳制到当月（`JournalWindow.kt:310-311,342-351`），逻辑正确。
- 最近记录行的「自然完成」绿签用 `OkSurface=#E3F2E8`+`OkInk=#2F6B45`（`CloudbreathTokens.kt:156-157`；`RecordTag` 定义于 `JournalWindow.kt:717`、最近记录行 `RecentRecordRow` 起于 `:673`），语义色与品牌蓝分工清楚；列表用 150dp 高 `LazyColumn`+底部 36dp 渐隐提示可滚动（`:441-460,471-486`），`real-journal-companion-zh.png` 底部可见第二条记录的绿签被渐隐溶解，滚动 affordance 成立。
- 伴侣条与主窗共享同一 `BreathFrame`/Controller（`BreathCompanionBar.kt:37-83`），`real-journal-companion-zh.png` 顶部条「吸气 2 秒」+进度条填充约 70%，与夹具「2.8s 进入 4s 吸气、倒计时 2」（`StoreScreenFixtures.kt:343` 附近常量）一致：条上进度是相位内已进行比例、秒数是向上取整剩余，二者口径不同但各自正确，不算缺陷。

**问题**

- **J1（P2）趋势图是「相对柱形」而非可读图表。** 卡标题仅「近 7 天趋势」，无「分钟」单位；柱上无数值、无纵轴/基线/网格，柱高只对本周最大值归一（`JournalWindow.kt:504,541`）。截图中最高的周三柱与最矮的今日蓝柱都无法读出分钟数；视障用户有 contentDescription，但 sighted 商店评审者只能看到形状。`detail-3/6.jpg` 把该图放进营销图后更小，「趋势」说服力打折。建议加单位（标题改「近 7 天练习分钟」）、在最高柱或今日柱标数值、或提供点按/悬停值；至少加一条基线。
- **J2（P2，像素实证）禁用的右翻页箭头渲染近不可见，代码补偿未生效。** 代码已特意把禁用 chevron 设为 `TextMuted.copy(alpha=0.65f)` 并注释「LocalContentColor rendered too faint」（`JournalWindow.kt:362-369`），但 `IconButton(enabled=false)` 经 `ButtonDefaults.buttonColors` 的禁用容器 alpha（容器 `GlassControl` 在禁用态被降到约 12%，实测右钮底色 `(250,247,241)` 对左钮 `(241,237,227)`）与禁用内容 alpha 叠加后，右箭头最暗像素仅 `(224,220,213)`（对底色对比约 1.1:1），而左箭头为 `(35,32,26)`（#23201A）。裁剪 `cal-nav.png` 中右 `>` 像一个浅灰残影，容易被当成「缺失的按钮」。建议禁用态不要依赖 Button 默认 alpha：给禁用 IconButton 显式 `disabledContainerColor=GlassControl`（不透明）并把 chevron 固定为 `TextMuted` 全不透明（或 0.8），用整钮 0.5 透明度表达禁用。
- **J3（P2）设置顶屏素材底部切行并进入 detail-5。** `real-settings-top-zh.png` 底缘（y≈1300–1360）只露出下一行的蓝色图标尖、「提示音…」文字顶部（最暗像素 `(76,70,60)` 即 #4C463C 的字形顶）与右侧「35%」数字顶部（裁剪 `settings-top-clip.png`）；该图以 `initialScrollPx=0` 渲染（`StoreScreenScreenshotTest.kt:146-155`），并被 `detail-5.jpg` 用作无障碍主图（`store/README.md` 物料映射），合成 mockup 下缘同样有这排残字。作为商店素材，建议改截滚动到「相位提示音/提示音音量」分组边界的位置，或让测试宿主在底部留足 padding 使最后一行完整。
- **J4（P2）空状态文案贴折叠线、空卡下半被裁。** `real-journal-empty-zh.png` 底部像素剖面显示提示文字深色像素集中在 y≈1840–1879（PNG 高 1960）；空记录卡代码是 `heightIn(min=160dp)`+`Alignment.Center`（`JournalWindow.kt:424-435`），但它位于可滚动列末尾（`:189-194`），滚动视口底约在 y≈1880（外窗 24dp 边距+16dp 内边距换算），卡片顶部圆角在 y≈1700 可见、卡底与居中文字落在折叠/渐隐区。裁剪 `empty-card.png` 中文字明显偏卡片下部。建议给滚动列底部加 16–24dp padding、空卡改用固定高度并把文案与一个线性图标垂直居中，或让空态时隐藏底部 fade。
- **J5（P3）「今天」标记与最强强度格竞争注意力。** 今天 12/4 有 1.5dp 渐变环+加粗数字（实现到位），但 12/2 是 tier4 最深蓝 `#92A1EE`（≥20 分钟档，`CloudbreathTokens.kt:183`），在整月网格中最深色块比细环更抓眼；缩略图里容易把 12/2 误读为今天。建议今天格在环外加一个 6dp 小圆点或「今」字角标，并在趋势卡/日历附近补五档色阶图例（detail-3 卖点文案声称「月历以五档强度格呈现」，见 `tools/make_poster.py:380` 的 `DETAIL3_BULLETS`；detail-6 文案只讲伴侣条，但其帧内同样含日历格；界面内均无图例）。
- **J6（P3）打卡窗「关闭」用实心品牌蓝大钮，视觉权重像主行动。** `JournalWindow.kt:217-235` 的关闭按钮是 `AccentSurface` 实心+60dp 命中，是该窗唯一蓝色大按钮；而窗口内没有需要蓝色主 CTA 的任务。建议关闭改为米色玻璃胶囊（与主屏「设置/打卡日历」同语言），把品牌蓝留给真正的完成/开始动作。
- **数据口径备注（待核，非视觉缺陷）**：`real-completion-zh.png` 模态指标为连续 3/累计 13 分钟/本月 3，而日历三屏为 12/137/22/4；这是截图夹具分别构造的不同种子状态（`StoreScreenFixtures.kt` 中 completion 与 journal 各自的 controller），不代表运行时矛盾，但商店物料并排出现时评审可能疑惑，建议物料说明或统一夹具种子。

## 六、海报与商店物料：构图成熟、事实可核，但把主屏折叠缺陷一并放大

- `poster-2560x1440.jpg` 的版式（蓝色徽章 →「云息」超大黑字 → Cloudbreath 蓝 → 三行功能文案 → 四个白色卖点 chips → 右下真实舞台 mockup → 底部仓库/项目行）层级清楚、留白克制；文案「三种精确呼吸节律（4-7-8/方块/共振）· 三套 CC0 空间音景可混音 · 完成自动打卡与连续天数统计，完全离线、无账号、无数据收集」均可在本机核实：节律参数见 `core/BreathPatterns.kt`（姊妹评审已逐毫秒核对），三套音景与 cue/jingle 音频均为 CC0 并逐文件记录来源（`ASSET_CREDITS.md:3-7,35-39`），离线/无账号见 `PRIVACY.md` 与 `README.md`。
- `square-poster-1024.jpg` 与 `icon-1024.jpg` 的玻璃 squircle（白→浅蓝渐变、细白内高光、柔投影）+ 品牌蓝玻璃卡+立体白云，是全套物料中「白色液态玻璃+云 3D」表达最到位的一张；`detail-2/4` 等其余合成图按 `store/README.md` 映射分别使用音景设置、完成模态等真实帧，合成脚本 `tools/make_poster.py` 用 Noto Sans SC OFL 字体离线排版（`store/README.md` 再生章节），不存在模板残留 UI。
- 物料层面的视觉问题：① poster 与 detail-1 嵌入的 inhale 帧带有 H2 的 ghost 锁定提示，detail-5 带有 J3 的切行，**建议在 V01/V02/V13 修复并重新 `recordStoreScreens` 后重跑 `tools/make_poster.py` 再提交**；② 海报背景的同心圆弧环（`make_poster.py:246` 用 ACCENT 色描边画椭圆）与 mockup 的白+淡蓝双层框（`:298-302`）使物料整体偏「蓝色科技发布会」，而应用内是暖奶白玻璃+克制云蓝，两套气质有温差（V18）；③ 全部 6 张 detail 与海报都是静态图，云团呼吸这一核心卖点没有动图/短视频物料（升级点 U5）。

## 七、问题清单（20 条，按严重度排序）

严重度：P1=提交商店/下一轮前应修；P2=明显视觉质量问题；P3=打磨项。每条证据均可在上述文件/裁剪图复核。

**P1（4 条，同一根因：折叠渐隐与内容碰撞 + 选择状态表达）**

1. **V01｜P1｜布局缺陷｜选中时长按钮被底部渐隐洗白。** `real-stage-program-zh.png` 的「5 分钟」chip 底部约 20dp 被 `ConfigScrollBottomFade`（`BreathStageScreen.kt:947-960`）的奶白渐变溶解，底圆角消失；像素剖面见第三节 H1。建议：fade 高度/ ramp 缩短或改为只覆盖滚动列底部空白；给滚动内容末尾留足 padding；程序页多出的序列行不应把选中控件推入 fade 带。
2. **V02｜P1｜布局缺陷｜fold 渐隐吃掉锁定提示与 Soundscape 分段器，并进入营销图。** inhale/paused/program 三帧的「练习进行中…」提示被压成残字；ready 中英帧的 Soundscape 分段 chip 被截断、选中 Rain 成蓝斑（`BreathStageScreen.kt:798-805,817-851`）；`detail-1.jpg`、`poster-2560x1440.jpg` 可见 ghost 文案。建议：锁定提示移出滚动流（固定在时长组下方或钉底行上方），Soundscape 组在默认首屏要么完整可见要么不渲染半截；修复后重渲染全部截图与物料。
3. **V03｜P1｜信息层次｜序列运行时三组选中态矛盾、蓝色焦点竞争。** `real-stage-program-zh.png` 同时蓝显序列「睡前放松」、节律「共振呼吸」勾、时长「5 分钟」，真实段是右侧胶囊的「序列 2/2·4-7-8」；根因 `selectProgram` 不改 mode/duration（`CloudbreathController.kt:215-218` 转引自姊妹评审）。建议序列模式下左栏切换为分段编排只读轴，当前段高亮、其余弱化。
4. **V04｜P1｜视觉语义｜READY 云下副行恒显三种节律清单。** `hintReadyModes`（`CloudbreathStrings.kt:190,329`；渲染 `BreathStageScreen.kt:1275-1280`）与当前选中（共振/5 分钟）无关，却像当前会话摘要。建议改为随 `lastMode/lastDurationMinutes` 动态生成的一行摘要。

**P2（10 条）**

5. **V05｜P2｜云材质｜云团 2D 矢量感、puff 弧边与整圈描边明显。** 弱对比纵向渐变+白叠白高光（`CloudCanvas.kt:109-134`）+1.4dp 轮廓 rim（`:157-174`）；放大裁剪可见顶部 puff 轮廓弧与云底连续浅蓝线。建议重做受光/背光层次、把整圈描边改为不对称边缘光。
6. **V06｜P2｜云阴影｜硬边已消除，但蓝影核心过饱和且压入云体。** `CloudCanvas.kt:141-155` 以 #4A63E8 22% 为椭圆核心、中心在云基线；云底呈「蓝色水洼」。建议改中性暖灰接触阴影+极淡蓝反光、扩大羽化。
7. **V07｜P2｜品牌一致性｜舞台云与图标云两套绘制、立体度不一。** `CloudCanvas.kt` 自绘路径 vs `CloudIcons.kt:20` CloudBrand + `tools/make_cloud_source.py` 栅格光影；`square-poster-1024.jpg` 图标云明显更立体。建议统一光影语言或复用带光影云源。
8. **V08｜P2｜玻璃合规｜缺套件的背景模糊/饱和/折射层。** `cloudGlassSurface`（`CloudbreathTokens.kt:246-259`）只有 alpha 填充+柔光渐变+1dp 边+2dp 影，对照 `pico-design-lab/glass/v1/compose/GlassTokens.kt:38-41,246-250` 的 blur 34/16/42 规范；真机模糊能力待核。建议在真机验证或引入 RenderEffect/窗口材质模糊。
9. **V09｜P2｜玻璃层次｜未选中卡与提示音行用不透明 `GlassSurface=#FFF4F1EA`。** 见 `CloudbreathTokens.kt:83`、`CloudControls.kt:338,270`、`BreathStageScreen.kt:1051,1107`；左栏呈实色卡堆叠。建议关键卡改用 72% 玻璃档或增加层间光影。
10. **V10｜P2｜无障碍模式｜减少透明度开启后 rim/阴影/柔光全丢。** `CloudbreathTokens.kt:252` 的 opaque 早返回；`real-settings-top-zh.png`（该开关 ON）呈无边界平涂且用于 detail-5。建议 opaque 保留暖发丝边与轻影。
11. **V11｜P2｜数据可视化｜近 7 天趋势无单位、无数值、无基线。** `JournalWindow.kt:488-542`；商店尺度下读不出分钟。建议标题加「分钟」、标最高/今日值、加基线或可点按。
12. **V12｜P2｜控件状态｜日历右翻页禁用箭头近不可见。** 实测最暗像素 `(224,220,213)` 对底 `(250,247,241)`≈1.1:1，左箭头 `(35,32,26)`；代码 65% muted 补偿（`JournalWindow.kt:362-369`）被禁用态 alpha 叠加抵消。建议禁用钮容器不透明、箭头固定 muted 全色。
13. **V13｜P2｜商店素材｜settings-top 截图底缘切行并进入 detail-5。** `real-settings-top-zh.png` y1300+ 仅露图标尖/文字顶/35% 顶；测试 `initialScrollPx=0`（`StoreScreenScreenshotTest.kt:146-155`）。建议改截分组边界或加底部留白后重渲染。
14. **V14｜P2｜空状态构图｜空记录文案贴折叠线、空卡下半被裁。** 文字像素集中 y1840–1879（PNG 高 1960）；空卡 minHeight160dp+Center（`JournalWindow.kt:424-435`）位于滚动列末。建议滚动列底部 padding、空卡固定高度+图标居中。

**P3（6 条）**

15. **V15｜P3｜日历标记｜今天细环被 tier4 深蓝格抢焦。** 12/2 为 `#92A1EE` 最深档（`CloudbreathTokens.kt:183`），今天 12/4 仅 1.5dp 环（`JournalWindow.kt:632-638`）。建议加「今」角标/圆点与五档图例。
16. **V16｜P3｜形状语言｜顶栏语言钮为实心蓝正圆，与米色胶囊不一致且蓝色权重高。** `BreathStageScreen.kt:556-580`。建议统一为胶囊或统一圆形图标钮体系。
17. **V17｜P3｜对齐｜舞台 CTA 行左对齐偏离云团中轴。** `BreathStageScreen.kt:1352-1396`；CTA 左缘 x≈1010 vs 云心 x≈1580。建议控制行居中或限宽对齐进度条。
18. **V18｜P3｜物料一致性｜海报/detail 的蓝框+同心环偏蓝色科技风。** `tools/make_poster.py:246,298-302`；与应用暖奶玻璃气质有温差，且放大了 V02/V13 缺陷帧。建议营销框改用应用内 EdgeLight 细边、弱化环色。
19. **V19｜P3｜图表语义｜今日柱用品牌蓝但为低数值柱，颜色含义无图例。** 蓝色在趋势图中表「今天」、在日历中表强度、在控件中表选中/主行动，三套蓝色语义并存；建议趋势图加「今日」标注或图例。
20. **V20｜P3｜响应式验证｜大字号/减少透明度组合的主屏视觉无截图覆盖。** 缩放上限 1.3（`CloudbreathTokens.kt:220-221`），提示音五元素同行（`CloudControls.kt:264-316`）在特大字号下滑块宽度待核。建议补 textScale=大/特大 × reduceTransparency 的 Roborazzi 矩阵与真机目检。

## 八、五个升级点（从「合规」到「出彩」）

1. **U1｜把云团从「矢量贴纸」升级为有光影的体积云，并让呼吸驱动体积形变。** 以商店图标云（`tools/make_cloud_source.py` 产出的软白云源）的明暗语言为基准，在 `CloudCanvas.kt` 中增加：顶部柔光受光面、底部冷色环境遮蔽、边缘散射羽化（替代整圈 rim 描边）、中性接触阴影+淡蓝反光分层；呼吸缩放时同步让高光位置/阴影浓度/光晕 alpha 联动（引擎已有 `BreathMotion` 帧与 glowAlpha，`CloudCanvas.kt:42-52`），使「吸气云胀、呼气云缩」在静态帧之外有可感知的体积反馈。这是本作品最核心的视觉资产，值得单独做一轮云材质打磨与真机录屏验收。
2. **U2｜补齐液态玻璃的材质层级并建立可复用玻璃组件。** 在 `cloudGlassSurface` 之上评估 Compose `RenderEffect`/PICO 窗口材质的背景模糊与饱和度（真机验证，待核），形成 Window 86%/Panel 72%/Pill 80%/Modal 94% 四级通透层级；把未选中卡与提示音行从不透明 `GlassSurface` 改为半透明玻璃档或增加层间高光；opaque（减少透明度）模式保留暖发丝边与轻影。建议把玻璃修饰符、rim 刷、阴影参数抽成带预览的设计系统组件，并在 Roborazzi 中增加「玻璃 over 复杂背板」的宿主截图（当前测试背板是纯渐变，无法暴露模糊/叠色问题）。
3. **U3｜把打卡窗从「统计展示」升级为「可阅读的数据产品」。** 趋势图加单位、数值标签（最高/今日）、周均参考线与点按详情；日历补五档强度图例、强化今天标记（角标/圆点）；最近记录行增加节律小图标与时长比例条；四指标卡可点按展开明细。数据层已有 `JournalStats` 与语义描述（`JournalWindow.kt:272-283,553-555`），视觉升级成本低、商店说服力提升明显。
4. **U4｜重构配置区的选择层次与「当前状态」表达。** READY 云下副行动态化（当前模式+参数+时长）；序列激活时左栏切换为序列编排时间轴（段名/时长/当前段高亮/自动切换进度），消除三组选中态矛盾；为三种节律增加一句体感/适用场景与「云团胀缩映射」小图示，并给默认共振加「新手推荐」轻标记；顶栏语言钮与舞台 CTA 行做形状/中轴统一。配合姊妹评审建议的首次引导，首屏信息密度可从「平铺 6 组」变为「一条推荐路径+可展开高级配置」。
5. **U5｜建立与修复同步的商店素材流水线与无障碍截图矩阵。** 修复 V01/V02/V13 后，由仓库 owner 运行 `./gradlew :app:recordStoreScreens`（任务说明见 `StoreScreenScreenshotTest.kt:71`，本评审未执行）重渲染 11 张 real 截图，再跑 `.venv/bin/python tools/make_poster.py` 重建 poster/detail；营销框边改用应用内 EdgeLight 语言、弱化同心环蓝色；新增 textScale=大/特大、reduceTransparency=on、reduceMotion=on、英文的截图矩阵并纳入测试断言；补一条 15–30 秒云团呼吸+多窗口伴侣条的演示视频/GIF 作为商店视频素材（当前物料全静态）。

## 九、修复优先级与复验建议

- **第一批（阻断商店物料一致性）**：V01、V02（同一 fade 根因，建议一并改布局）、V12（箭头禁用态）、V13（设置切行）；完成后重渲染截图并人工核对 `real-stage-program-zh.png` 时长 chip、`real-stage-ready-en.png` Soundscape 区、`real-journal-calendar-zh.png` 右箭头、`real-settings-top-zh.png` 底缘。
- **第二批（视觉品质跃升）**：V03、V04（选择状态语义）、V05–V07（云材质）、V11/V15（图表与日历标记）。
- **第三批（打磨与矩阵）**：V08–V10、V14、V16–V20。
- 复验方式建议：静态层用本次同样的 Pillow 像素剖面+裁剪放大比对；动态/材质层（云呼吸、玻璃模糊、大字号）需真机或录屏，本评审标注的「待核」项不得仅凭截图关闭。

## 附：关键证据索引

- 设计令牌与玻璃修饰符：`/Users/ln/Developer/Personal/cloudbreath-xr/app/src/main/kotlin/io/github/boulea7/cloudbreath/tokens/CloudbreathTokens.kt`（色值 77-91、rim 108-122、墨色 127-130、日历色阶 178-191、云色 196-201、`cloudGlassSurface` 246-259）
- 云团绘制：`/Users/ln/Developer/Personal/cloudbreath-xr/app/src/main/kotlin/io/github/boulea7/cloudbreath/ui/CloudCanvas.kt`（阴影修复注释 136-140、阴影 141-155、rim 157-174）
- 主屏布局：`/Users/ln/Developer/Personal/cloudbreath-xr/app/src/main/kotlin/io/github/boulea7/cloudbreath/ui/BreathStageScreen.kt`（面板 391-409、ConfigPanel 678-929、fade 947-960、ModeCard 1091-1158、序列卡 1033-1088、云下文案 1257-1280、控制行 1352-1396）
- 控件：`/Users/ln/Developer/Personal/cloudbreath-xr/app/src/main/kotlin/io/github/boulea7/cloudbreath/ui/CloudControls.kt`（品牌开关/滑块 59-81、`CueSoundCompactRow` 249-317、`CloudChoiceChip` 325-386）
- 打卡窗：`/Users/ln/Developer/Personal/cloudbreath-xr/app/src/main/kotlin/io/github/boulea7/cloudbreath/ui/JournalWindow.kt`（根容器 141-167、趋势卡 488-568、指标卡 570-604、导航 310-372、日历格 606-671、空态 419-436、最近记录行 673-748、RecordTag 717）
- 伴侣条：`/Users/ln/Developer/Personal/cloudbreath-xr/app/src/main/kotlin/io/github/boulea7/cloudbreath/ui/BreathCompanionBar.kt`
- 文案：`/Users/ln/Developer/Personal/cloudbreath-xr/app/src/main/kotlin/io/github/boulea7/cloudbreath/i18n/CloudbreathStrings.kt`（中文 179-195、英文 318-329）
- 截图渲染与夹具：`/Users/ln/Developer/Personal/cloudbreath-xr/app/src/test/kotlin/io/github/boulea7/cloudbreath/screenshot/StoreScreenScreenshotTest.kt`、`StoreScreenFixtures.kt`
- 物料与版权：`/Users/ln/Developer/Personal/cloudbreath-xr/store/README.md`、`/Users/ln/Developer/Personal/cloudbreath-xr/tools/make_poster.py`、`/Users/ln/Developer/Personal/cloudbreath-xr/ASSET_CREDITS.md`
- 玻璃套件基准：`/Users/ln/Developer/Personal/pico-design-lab/glass/v1/compose/GlassTokens.kt`、`/Users/ln/Developer/Personal/pico-design-lab/glass/v1/README.md`
- 本次裁剪取证图（临时目录，非仓库文件）：`/tmp/cb-review-crops/` 下 `cloud-ready.png`、`cloud-paused.png`、`panel-bottom-inhale.png`、`panel-bottom-ready.png`、`prog-chip-zoom.png`、`ready-chip-zoom.png`、`trend-calendar.png`、`cal-nav.png`、`empty-card.png`、`settings-top-clip.png`

（评审完。本文所有结论仅基于上述本机文件与截图像素证据；未运行应用、未使用 adb、未修改 cloudbreath-xr 仓库任何文件。）
