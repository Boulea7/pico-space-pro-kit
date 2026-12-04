# FocusSpace 专注舱 · 白色液态玻璃视觉评审（uiux_r3 · glass 视角）

- 评审日期：2026-12-04
- 评审对象：FocusSpace 专注舱（仓库根 `/Users/ln/Developer/Personal/focusspace-xr`；PICO Space Pro / PICO OS 6 / PICO Spatial SDK 6.3.4 Spatial Compose；包名 `io.github.boulea7.focusspace`；公开仓库 <https://github.com/Boulea7/focusspace-xr>）
- 输出文件：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/reviews/uiux_r3/focusspace-xr-glass.md`
- 评审视角：白色液态玻璃合规性——材质一致、阴影高光、层级、间距、对比度（估算）、图标统一、中文排版；专项核查计时环、木鱼插图、锁定摘要条、底部渐隐
- 设计基准：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/design/GLASS_DESIGN_SYSTEM.md`（Glass v1 暖纸白 + 陶土 `#C05F3C` 规范，下称《玻璃规范》）；被评作品令牌注释自述「落地白色液态玻璃 Glass v1 配方……替换为暖奶白玻璃底、专注蓝主色 `#2E5BFF`、原创暖木木鱼色」（`app/src/main/kotlin/io/github/boulea7/focusspace/tokens/FocusTokens.kt:20-30`）
- 核查方法：用 Read 逐张查看 `store/screens/real-*.png` 中本报告帧表所列 12 张（目录实有 13 张，另 1 张 `real-settings-demo-seed-zh.png` 为设置子窗演示数据确认卡，见 `store/README.md:208`，复核时已目检且无新问题）与 `store/poster-2560x1440.jpg`；用 Pillow 做像素取色、WCAG 对比度核算、环弧角度/滑块位置/按钮几何测量与局部放大裁切；用 grep/Read 对照 Compose 源码、截图测试与海报脚本。未运行 app、未运行 adb、未修改被评仓库任何文件、未推送；裁切产物仅写 `/tmp/fs_crops/`、分析脚本仅写 `/tmp`
- 事实约定：关键结论标注来源（截图文件名或源码路径+行号）；JVM 渲染不能证明的真机材质项标「待核」。同轮姊妹报告 `docs/reviews/uiux_r3/focusspace-xr-interaction.md`（交互视角，11/15）与 `focusspace-xr-onboarding.md`（文案/首用，7.0/10）已覆盖输入链路与文案，本报告只在视觉/材质维度互证，不重复其结论

---

## 一、总体评分：12 / 15

**一句话结论：这是一套「令牌层高度忠实于白色液态玻璃配方、品牌改编自洽、像素级几何与数据自洽」的成熟视觉系统**——暖奶白四层玻璃、1.5dp 138° 渐变反光边、暖棕三层阴影、同心圆角、60dp 热区、暖墨文字色板几乎逐项 1:1 移植《玻璃规范》（`FocusTokens.kt:37-174,247-270`），计时环弧度与 `20:48/25:00` 数据精确吻合，关键文字对比度全部过 WCAG AA，原创暖木木鱼是本轮评审中记忆点最强的角色美术之一。扣分集中在三处可见硬伤：**五轨声景「棕噪」图标因整数除法 bug 在商店帧里退化成一条横杠**（`FocusIcons.kt:163`，并被 detail-7 使用）、休息帧底部渐隐带切出半透明卡片残字、统计首屏月历行被图像底边硬切；以及「专注蓝」冷色世界与基准规范暖纸+陶土流派的口径温差、图标语言不统一、海报画框蓝色装饰边。均为 S/M 工作量的局部修正，不涉及风格返工；修完 P1 并补真机玻璃证据后可达 13.5/15。

| 评审维度（各 3 分） | 得分 | 主要依据（可复核） |
| --- | ---: | --- |
| 白色液态玻璃合规与材质语言 | 2.6 | 玻璃 ARGB 色值、`RimLight` 138° 停止序列、`FaceLight` 打光、暖影 tint、发丝线、圆角阶与《玻璃规范》§2.3-2.6 同源（`FocusTokens.kt:37-84,140-174`；对照 `GLASS_DESIGN_SYSTEM.md:71-135`）；全工程无黑色描边（`focusGlassSurface` 仅 rim 渐变 + 暖发丝线，`FocusTokens.kt:262-269`）；扣分：JVM 帧无 backdrop blur/折射，图上玻璃偏「暖白卡片」；品牌蓝替换陶土属有据改编但与规范禁忌 8 的暖纸口径有温差 |
| 材质一致、阴影高光与层级 | 2.4 | 12 帧共用同一令牌与 `focusGlassSurface/focusCardSurface`；按钮/顶栏钮像素实测高 59.5dp、边距 36dp、2:1 权重精确（`real-desk-overview-zh.png` 蓝色主钮 bbox 72,1248-1447,1367 @2x）；扣分：内卡（72% 白）与窗面（86% 奶白）色差小，材质分层偏靠字重；KPI 四数字三色、月历灰格+硬蓝选中边与 rim 语言不统一；两处极淡白色胶囊残痕（P2-12） |
| 四项专项（计时环/木鱼/锁定条/底部渐隐） | 2.5 | 计时环弧实测 68.0° ≈ 预期已过 16.8%（60.5°）+ 圆头补偿，数据自洽（`TimerRing.kt:80-95`）；木鱼为原创 Canvas 暖木造型且与图标/启动器同源（`WoodfishPad.kt:423-504`；`ASSET_CREDITS.md:57,70-77`）；锁定条 chip 对比 6.18:1；渐隐机制正确（`FocusDesk.kt:837-849`）但休息帧渐隐带压出残字、统计帧无渐隐且硬裁 |
| 对比度估算与中文排版 | 2.4 | 令牌色对实测/核算：主文字 15.98:1、弱文字 `#6B6354` on 纸白 5.84:1、蓝 `#2E5BFF` on 纸白 5.09:1、蓝底白字 5.18:1、危险钮 5.98:1、连击徽章约 6.7:1，全部达 AA；海报页脚实测 4.80:1；字阶 sp→px 与 2x 捕获密度互证；扣分：13sp 说明字承担关键标签、周一「一」蓝短横、棕噪横杠、App 未打包中文字体 |
| 图标统一与营销物料管线 | 2.1 | 五轨图标为原创 26dp Canvas 圆头笔画、tint 随开关态变化（`FocusIcons.kt:26-43`；`SoundscapePanel.kt:103-107`）；截图管线为真实 Compose 渲染 + IHDR 尺寸断言 + 文档化帧映射（`StoreScreenScreenshotTest.kt:510-560`；`store/README.md:135-205`）；扣分：棕噪图标 bug 致语义退化为减号、林鸟过抽象、自绘图标与 PicoIcons 混用、`fish-controls` 帧与当前宽栏路径漂移（README 已自述）、海报合成框加品牌蓝内边 |
| **合计** | **12 / 15** | 无 P0 红线（黑边、核心文字对比、证据诚实度均通过）；最高严重度为 P1（商店物料中的图标退化与裁切残字） |

评分口径：15 = 商店门面级无可见瑕疵且真机材质证据完整；12 = 体系成熟、存在少量应修可见缺陷。本评分仅基于本机文件与公开规范；JVM 渲染与真机差异见第六节。

---

## 二、评审素材与测量基线

### 2.1 逐张查看的图像（均在被评仓库内）

| 素材 | 尺寸（sips 核实） | 画面 / 用途 |
| --- | --- | --- |
| `store/screens/real-desk-overview-zh.png` | 2240×1440 | W1 1120×720dp 生产默认几何（无锚点、滚动 0）：计时环+锁定条+完成条在左，木鱼卡+音效开关在右，底部暂停/结束 |
| `store/screens/real-desk-running-zh.png` | 2240×1440 | 与 overview **MD5 完全相同**（`47beb1f2…80b2d`）：TIMER_CARD 锚点在首子卡时滚动量被钳为 0，故两帧同字节；README 帧表亦如此说明 |
| `store/screens/real-desk-running-en.png` | 2240×1440 | 同状态英文 locale（Focusing / Round 1/4 / Stats / 中 钮 / Pause / End），几何与中文帧一致 |
| `store/screens/real-break-breath-zh.png` | 2240×1440 | 休息态：双环呼吸引导（吸气 2 / 04:58 / 短休）+ 呼吸开关 + 三模式分段；底部渐隐带压到下方两张卡 |
| `store/screens/real-desk-narrow-zh.png` | 1760×1200 | W1 最小窗 880×600dp 单栏回退：286dp 大计时环 + 暂停/结束 |
| `store/screens/real-config-locked-zh.png` | 1120×920 | 560×460dp 宿主内 524dp 宽 ConfigPanel 锁定态：预设/轮次芯片禁用配色、长休开关与 15 分钟滑块、锁定说明 |
| `store/screens/real-desk-fish-strike-zh.png` | 2240×1440 | 木鱼独立特写（340dp 基准卡 + 三段音色 + A−/100%/A+ 缩放行），detail-1 源帧；静止帧无敲击特效（测试注释说明光环为 500ms 一次性动画，`StoreScreenScreenshotTest.kt:81-94`） |
| `store/screens/real-desk-fish-sound-zh.png` | 1280×1560 | 640×780dp 独立木鱼卡（`WoodfishSoundToggleScreenshotTest.kt`）：音效开关 + 音色/缩放控件 |
| `store/screens/real-desk-fish-controls-zh.png` | 2240×1440 | 宽右栏 FISH_CONTROLS 锚定帧：音色行+缩放滑块在右栏顶部，其下为声景混音卡（雨/林鸟可见） |
| `store/screens/real-soundscape-mix-zh.png` | 2192×1320 | 1048dp 真实卡宽五轨混音面板（雨 40%、林鸟 50% 开；风/白噪/棕噪关），detail-7 源帧 |
| `store/screens/real-stats-top-zh.png` | 1440×1640 | W2 720×820dp 统计窗 scroll=0：四 KPI + 近 7 日柱图 + 月历卡顶部（第 5 行被底边裁切），detail-4 源帧 |
| `store/screens/real-stats-week-zh.png` | 1440×1640 | W2 月历锚定帧：完整 2026-12 六周日历（今日 28 选中）+ 图例 + 最近记录，detail-5 源帧 |
| `store/poster-2560x1440.jpg` | 2560×1440 | 宽海报：左文案 + 右侧嵌入 overview 真实帧的脚本玻璃画框 + 黑色胶囊说明 |

> 计数复核（核对代理 2026-12-04，sips/ls 实测）：`store/screens/` 下 `real-*.png` 实有 13 个文件；上表 12 行为本报告逐帧核查的商店主帧（overview 与 running-zh 字节相同）。第 13 张 `real-settings-demo-seed-zh.png`（800×1040，设置子窗「载入演示数据？」确认卡，帧表见 `store/README.md:208`，由 `SettingsDemoSeedScreenshotTest` 渲染）属设置流程证据帧，未纳入本玻璃评审逐帧表；复核目检其材质语言与主帧一致，无个人信息或第三方 IP 内容。

测量基线：截图测试统一 `xhdpi` 限定符（密度 2.0，px/2 = dp），尺寸由 IHDR 断言（`StoreScreenScreenshotTest.kt:514-543,359-389`）；帧外淡蓝-暖米-淡蓝三段渐变是测试宿主自绘占位背景 `#E4ECFF→#F7F2E8→#E8EDFB`，「站在半透明玻璃后的空间环境」（`StoreScreenScreenshotTest.kt:411-430`），**不是 App 真实背景，也不是真机透视**。

### 2.2 白色液态玻璃合规核对（对照《玻璃规范》）

| 规范条目 | FocusSpace 落实（来源） | 核对 |
| --- | --- | --- |
| 主阅读窗暖奶白高不透明玻璃 `rgba(252,250,245,.86)`、内卡 `.72`、强面 `.94` | `GlassWindow=0xDBFCFAF5`、`GlassCard=0xB8FFFDF8`、`GlassWindowStrong=0xF0FDFBF7` 与 CSS 值 ARGB 1:1（`FocusTokens.kt:36-43`） | 合规 |
| 边是 1.5px、138° 反光渐变环，无黑/深色描边 | `RimLight` 六段停止色（6 个色标，alpha/位置与规范逐值一致）与规范同序列（`FocusTokens.kt:148-154` vs `GLASS_DESIGN_SYSTEM.md:103`）；`focusGlassSurface` 先 `border(1.5dp, brush=rim)` 再叠 1dp 暖发丝线（`FocusTokens.kt:267-269`）；全 `ui/` grep 无 `Color.Black` 描边 | 合规 |
| 内分隔只用暖灰低透明发丝线 `rgba(94,82,64,.14)` | `Hairline=0x245E5240`、`HairlineStrong=0x385E5240`、`Track=0x215E5240`（`FocusTokens.kt:63-67`）；声景行分隔实测为浅暖灰横线（`SoundscapePanel.kt:56-62`） | 合规 |
| 暖调三层阴影、不用彩色发光 | `ShadowTint=0x4D423626`（暖棕），面板/卡/铬 elevation 12/4/10dp（`FocusTokens.kt:160-164`）；帧上卡片下缘可见柔和暖影，无霓虹 glow | 合规（Compose elevation 为单层映射，三层阴影未逐字复刻，观感接近） |
| 同心圆角 外 32 / 面板 24 / 控件 16 / 胶囊 999 | `RadiusWindow=32 / RadiusPanel=22 / RadiusControl=16 / RadiusPill=999`（`FocusTokens.kt:169-174`）；主窗角实测约 60px≈30dp、按钮角约 28-32px≈14-16dp | 基本合规（面板 22 对规范 24 为 2dp 流派差，注释自陈「窗 32/面板 22」） |
| 可点目标 ≥60dp、紧凑钮热区外扩 | `HitMin=60.dp` + `Modifier.focusHitTarget()`（`FocusTokens.kt:179,239-240`）；主钮高实测 59.5dp、顶栏 EN/统计/齿轮钮 119px=59.5dp；开关/滑块均挂 `focusHitTarget()`（`SoundscapePanel.kt:123-125`；`WoodfishPad.kt:272-274`） | 合规（视觉开关轨道仅约 31.5×19.5dp，见 P2-7） |
| 文字色按 WCAG 加深、弱文字 ≥4.5:1 | `TextPrimary #23201A / Secondary #4C463C / Muted #6B6354` 与规范令牌同值（`FocusTokens.kt:58-60`）；实测对比见第四节 | 合规 |
| 单一强调色 + 墨面确认语言，不用多色渐变/霓虹 | 强调替换为品牌蓝 `#2E5BFF`（`FocusTokens.kt:88`）；主 CTA 为纯蓝实底白字（非规范的暖墨渐变），危险钮为 `#F7E7E3` 柔底 + `#96392F` 字；语义绿/木棕仅用于状态与木鱼 | 改编成立但偏离基准流派（见 P1-5、P2-10） |
| 玻璃需模糊/饱和/折射材质层 | `focusGlassSurface` 只有 shadow+alpha 填充+FaceLight+rim+border，无 `blur/RenderEffect/backdrop`（`FocusTokens.kt:247-270`；全 `ui` 无 blur 调用）；JVM 宿主背景为自绘渐变 | 部分合规：配方绘制正确，液态折射在截图中不可证，真机依赖 PICO 窗口材质（Manifest `materialbackground=1`，姊妹交互评审引 `AndroidManifest.xml:44-62`）→ 待核 |
| 降低透明度时退化为不透明暖纸 | `opaque` 分支用 `SolidSurface #FCFAF5` + `HairlineStrong`（`FocusTokens.kt:52,256-261`），各屏透传 `settings.reduceTransparency` | 合规（无截图证据，待核） |
| 离线、无网络字体/CDN | App 内无打包字体文件（`find app/src/main -iname '*.ttf/*.otf'` 为空），走 PICO/系统字体栈；海报脚本用本地 `tools/fonts/NotoSansSC-VF.ttf`（`store/README.md:126-128`）；无 CDN | 合规（字体统一见 P2-14） |

---

## 三、四个指定专项的视觉核查

### 3.1 计时环：数据自洽、工艺到位，呼吸态信息偏挤（强项）

- **几何与数据一致性（像素实测）**：`real-desk-overview-zh.png` 中灰轨环心约 `(598,520)`、外半径约 239px（@2x 即 240dp 环盒，与 README 帧表「240 dp timer card」一致）；蓝色弧像素角跨度实测 **68.0°（18.9%）**。帧内时间 `20:48` 对应 25:00 会话已过 4:12 = 252/1500 = **16.8% = 60.5°**；弧两端为 `StrokeCap.Round`（`TimerRing.kt:76,93`，描边 14dp），圆头在中心线端点外各补约 3.6°，可见跨度 60.5+7.2 ≈ **67.7°，与实测 68.0° 精确吻合**。结论：环不是装饰，弧长是引擎 `frame.elapsedProgress` 的真实函数（`TimerRing.kt:80-95`）。
- **材质语言**：轨道用 `Track = rgba(94,82,64,.13)` 暖灰（`FocusTokens.kt:67`），在奶白卡上合成约 `#E9E6DF`，是「浅发灰的暖轨」而非灰黑圈；进度弧为 `Accent→AccentPressed→Accent` 的 sweep 渐变（`TimerRing.kt:82-85`），实测主色 `#2854F1/#2E5BFF`；圆头端点干净，无发光。
- **休息双环**：`real-break-breath-zh.png` 外层计时环顶部只有一小段蓝帽（连通域 bbox `(582,280)-(623,308)`，41×28px），对应 05:00 短休仅过 2 秒（`04:58`），同样自洽；内层呼吸环为 Accent 按 `0.28+0.5*glowAlpha` 透明的整圆（`TimerRing.kt:104-109`），实测色约 `#6C8BFD`（蓝 alpha 叠白），环 bbox 314×315px，与代码半径 `radius*0.60` 乘呼吸缩放相符。
- **问题**：呼吸态环内叠了外轨、内呼吸环、四行文字（「吸气 2」19sp、`04:58` 38sp、「短休」15sp、「第 1/4 轮」15sp，`TimerRing.kt:130-164,172-173`），「吸气 2」压在内环弧线上方，两个倒计时（相位秒 2 与休息 04:58）同为蓝色竞争注意；窄/大字号档会更挤（详见 P2-11）。另：近 7 日图今天（夹具为周一 2026-12-28）的星期标签是加粗「一」并染 `AccentPressed`（`StatsCharts.kt:92-99`），在 `real-stats-top-zh.png` 中呈一条蓝色短横，与柱基线/负号难以区分（P2-6）。

### 3.2 木鱼插图：原创美术完成度高，是品牌视觉资产（强项）

- **造型与工艺**：木鱼为 Compose Canvas 原创绘制——竖向暖木渐变 `#D9A066→#C98A4B→#8F5E33`（`FocusTokens.kt:105-120`；`WoodfishPad.kt:442-446`）、4 条低透明木纹弧（`WoodfishPad.kt:449-461`）、左上 50% 白柔光弧（`:464-472`）、深木刻缝 `#5E3A1E` 加暖边与两端刻圆（`:478-503`）、底部 `rgba(110,69,37,.20)` 椭圆接触影（`:435-439`）。放大裁切可见渐变、刻线与投影层次完整，无第三方 IP 痕迹；`ASSET_CREDITS.md:57,70-77` 明确其与 `tools/make_woodfish_source.py` 源图、启动器 R1001 图标同一造型语言。
- **连击徽章**：`ComboBadge` 为全胶囊 + `Gold` 28% 柔底（combo≥5 增强态）+ `WoodDeep #6E4525` 粗体字（`WoodfishPad.kt:346-366`）；x5 帧实测徽章合成底约 `#F8E4C7`、文字令牌 `#6E4525`，核算对比约 **6.7:1**；入场 1.25→1 回弹 180ms（`:347-351`）。徽章为无描边柔色块，与玻璃卡的白 rim 语言不同但属于「状态徽章」合理变体。
- **一致性**：顶栏 34dp 品牌小标 `BrandWoodfishMark` 是同一鱼形的简化（木渐变+高光+刻缝，`FocusIcons.kt:47-76`），与大木鱼、图标、海报画框内画面同源；英文帧 `Combo x5 / 36 taps today / Look at the fish and pinch, or press K` 排版与中文帧几何一致。
- **问题**：默认宽栏首屏木鱼基准只有 **216dp**（`FocusDesk.kt:318` `WIDE_FISH_BASE_DP=216`；`WoodfishPad.kt:197` 视觉鱼体约占盒宽 0.86 ≈ 186dp），在 1120×720 帧中鱼体仍约 300px 宽、商店缩略图可辨，但相对其「第一主角」定位和项目 SPEC 自定 260–420dp 红线偏小（同轮交互评审 P1-2 已从人体工学角度详述，本报告从构图角度认同：overview 右卡中鱼周围留白偏多，视觉重量被右上角徽章和底部开关行分摊）。静止帧不含敲击光环/粒子/浮字（设计如此，`StoreScreenScreenshotTest.kt:90-94`），商店主视觉因此少了「敲击瞬间」的动势证据，detail-1 用的是静止特写。

### 3.3 锁定摘要条：信息完整、对比达标，是锁定语义的好设计（强项 + 微瑕）

- **结构**：运行态宽栏用一行 `LockedConfigSummary` 替换整面 ConfigPanel（`FocusDesk.kt:851-910`；替换条件 `configEditable = status==READY`，`FocusDesk.kt:461`）：20dp 蓝色锁图标（`PicoIcons.Filled.Lock`，tint `AccentPressed #1F47D6`）+ 15sp SemiBold 主文「番茄配置 · 25 / 5 · 4 轮」（`TextPrimary`，weight(1f) 单行省略）+ 胶囊 chip「进行中锁定」（13sp Medium，`AccentPressed` 字 on `AccentSoft #E8EEFF` 底，圆角 999、padding 12/6）。
- **对比度实测/核算**：chip 文字 `#1F47D6` on `#E8EEFF` = **6.18:1**；锁图标同色 on 卡面 ≈ 7.0:1；主文 `#23201A` on 卡面 ≈ 16:1。英文帧 `real-desk-running-en.png` 同位置「Pomodoro setup · 25 / 5 · 4 rounds」+「Locked while active」chip 无溢出、几何对齐。
- **与配置帧的关系**：`real-config-locked-zh.png` 展示完整 ConfigPanel 的锁定态——选中芯片用「深蓝字 on 浅蓝底」（25/5、4），未选用 `TextSecondary #4C463C` on 玻璃 chip；代码通过 `CompositionLocalProvider(LocalDisableAlpha provides 1f)` 抵消 PICO Button 默认 0.3 禁用 alpha（`FocusComponents.kt:159-198`），README 帧表称该配色约 6:1，与本报告核算一致。锁定说明「计时进行中不可改，新配置下次专注生效」用 `TextMuted #6B6354`（`ConfigPanel.kt:161-168`），on 暖卡约 5.5:1。
- **问题**：① 锁定态芯片视觉上与可点芯片等权（白卡+柔影、无禁用降透明），仅靠底部一句说明表达不可改；好在真实产品宽栏运行时根本不显示 ConfigPanel（只显示摘要条），该帧是证据帧而非生产首屏路径，风险低。② overview 与 fish-controls 两帧的锁定条文字右侧空白处，各有一处极淡白色胶囊状残痕（P2-12）。③ 「25 / 5 · 4 轮」对新用户缺少单位图例（同轮 onboarding 评审已记）。

### 3.4 底部渐隐：机制正确、首屏干净，休息帧与统计帧暴露裁切问题

- **实现**：每个滚动列底部叠 `ScrollBottomFade`：`fillMaxWidth().height(24dp)` + 纵向渐变 `Transparent → FocusTokens.SolidSurface (#FCFAF5)`，无指针输入（`FocusDesk.kt:309,831-849`）；三个列（左宽栏/右宽栏/窄栏）分别在 `FocusDesk.kt:526,594,674` 挂载。方向正确：内容向面板底色溶解而非硬切，并提示可滚动。
- **overview/narrow 帧表现良好**：overview 左栏锁定条+完成条、右栏木鱼卡底边均在渐隐带之上，README 帧表记录了「木鱼卡完整底边距 fade 约 12dp + 20dp 卡后间隙把声景卡推到视口外」的几何调校（`store/README.md` 帧表 overview 行）；像素核查底部按钮区 y1248-1367 完整、面板底圆角在 y≈1400，无控件被 fade 或 CTA 裁切。窄帧按钮同样完整。
- **休息帧问题（P1-2）**：`real-break-breath-zh.png` 用 TIMER_CARD + 4dp 紧锚点（`StoreScreenScreenshotTest.kt:320-322`），左栏滚动后，渐隐带（列底 y≈1200-1248）上方正好压着两张下延卡片的顶部：放大裁切（`/tmp/fs_crops/break_fade.png`）可见左栏一张卡的圆角顶边与右栏「声景混音」卡标题（约 y1190）被渐变洗成半透残字，卡片圆角碎片浮在渐隐带里，「可滚动」提示变成「内容被切一半」的观感；渐隐高度仅 24dp（48px），对「卡片+标题」这种大构件的溶解不够。
- **统计窗无渐隐（P1-3）**：W2 是单个 `LazyColumn`（`StatsWindow.kt:173-290`，同轮交互评审引），没有 `ScrollBottomFade` 等价物；`real-stats-top-zh.png` 底边（y=1640）正好硬切在月历第 5 行 21–27 格上，单元格被图像边缘截断；该帧经 `make_poster.py --detail-set` 以竖版框裁入 detail-4（`tools/make_poster.py:56,744-760`），裁切后月历行仍可能被二次压缩。`real-stats-week-zh.png` 锚定帧底部第二条记录行也贴近底边。

---

## 四、对比度估算（Pillow 像素采样 + 令牌色核算，2026-12-04）

方法：对 PNG 关键点取 5×5 均值色，按 WCAG 相对亮度公式计算；令牌色对为源码常量与合成卡面（近 `#FEFDFB`）的理论值。JPEG 海报为采样均值，误差约 ±0.3。

| 文字/图形对 | 对比度 | 判定 | 证据 |
| --- | ---: | --- | --- |
| 主文字 `#23201A` on 卡面 `#FEFDFB` | 15.98:1 | 远超 AAA | `FocusTokens.kt:58`；overview 计时数字/标题 |
| 次文字 `#4C463C` on 卡面 | 9.19:1 | AAA | `FocusTokens.kt:59`；轮次/标签 |
| 弱文字 `#6B6354` on 卡面 | 5.84:1 | 过 AA（正文 ≥4.5） | `FocusTokens.kt:60`；木鱼提示、副标题、图例 |
| 深蓝文字 `#1F47D6` on 卡面 | 7.05:1 | AAA | `FocusTokens.kt:91`；「专注中」、百分比、chip 字 |
| 品牌蓝 `#2E5BFF` on 卡面 | 5.09:1 | 过 AA | `FocusTokens.kt:88`；蓝色图标/柱/弧（图形为主） |
| 白字 on 品牌蓝 `#2E5BFF` | 5.18:1 | 过 AA | 暂停/EN/选中分段 |
| 锁定 chip 深蓝字 on `#E8EEFF` 柔底 | 6.18:1 | AAA | `FocusTokens.kt:90-91`；`real-desk-overview-zh.png` 锁定条 |
| 危险文字 `#96392F` on `#F7E7E3` 柔底 | 5.98:1 | 过 AA | `FocusTokens.kt:98-100`；结束/跳过休息钮 |
| 成功文字 `#2F6B45` on `#E3F2E8` 柔底 | 5.48:1 | 过 AA | `FocusTokens.kt:94-95`；「自然完成」chip、完成勾 |
| 连击徽章 `#6E4525` on 金 28% 合成底 `#F8E4C7` | ≈6.7:1 | 过 AA | `WoodfishPad.kt:356,364`；overview 右上徽章 |
| 月历深蓝格 `#7E9CF7` 上墨字 `#23201A` | 6.18:1 | 过 AA | `StatsCharts.kt:184-190` 注释刻意用墨字 |
| 月历浅蓝格上蓝勾 `#1F47D6`（tier<3） | ≈6:1 | 过 AA | `StatsCharts.kt:196` |
| 海报页脚灰字（实测均值 `#6B6964`）on 浅蓝底 `#EAF0FE` | 4.80:1 | 过 AA（且字号属大字） | `poster-2560x1440.jpg` 底部署名行 |
| 海报蓝色大标题（实测均值 `#365FF7`）on 浅蓝背景 | 3.90:1 | 大字 ≥3:1 达标 | 海报「FocusSpace」词标（约 130px Bold） |
| 关态开关轨道 `#E9E7E1` on 卡面 `#FDFBF7` | ≈1.2:1 | 非文字控件边界偏弱 | 令牌 Track 13% 配方；靠白旋钮+阴影+位置表达状态（P2-7） |

结论：**未发现正文文字对比度不达标的问题**，对比工程是刻意做过的（语义文字普遍使用加深 strong 档，月历格还按 tier 切换勾色与字色）。主要对比风险不在文字而在关态控件边界与 JVM/真机差异。

---

## 五、问题清单（共 18 条，按严重度排序）

严重度口径：**P0** = 红线/阻断上架或方向性错误（本轮无）；**P1** = 商店物料中肉眼可见、建议提交/下一轮前修复；**P2** = 一致性、打磨与待核项。工作量：S ≈ 0.5 人日内、M ≈ 1–2 人日、L ≈ 3 人日以上。

### P1-1 ｜五轨「棕噪」图标因整数除法退化为一条横杠（真实代码缺陷，进入 detail-7）

- 位置：`app/src/main/kotlin/io/github/boulea7/focusspace/ui/FocusIcons.kt:156-169`（`drawBrownNoise`，第 163-165 行 `val y = h / 2 + sin(i / steps * …) * h * 0.26f + …`）；商店帧 `store/screens/real-soundscape-mix-zh.png` 末行图标（原图约 x88-140 / y1161-1164）；该帧是 `store/detail-7.jpg` 源帧（`store/README.md` detail 矩阵）
- 描述：循环变量 `i` 与 `steps` 均为 `Int`，`i / steps` 是整数除法——i=0..39 时恒为 0、i=40 时为 1，两个 `sin` 项因此恒为 0，40 点路径全部落在 `y = h/2`，正弦波被画成一条带圆头的水平直线。像素逐列核查：棕噪图标在 x=88..140 每一列的深色像素都只在 y=1161-1164（核心 3-4px），8× 最近邻放大呈标准横杠；同帧雨（云+三雨滴）、风（三条弧线）、白噪（11 根柱）图标形态正常，排除渲染管线问题。源码在截图提交 `a2b1988` 的树中已是该写法（`git show a2b1988:…/FocusIcons.kt:156-169` 核实），故不是帧陈旧，而是 bug 一直存在、此前读码评审把「正弦波」当成了预期效果（同轮 `focusspace-xr-interaction.md` 问题 19 仅据源码称其「接近横线」）。
- 影响：五轨图标系统的最后一枚在商店详情图里读作「减号/分隔线」，与声景行的发丝分隔线、柱图今日「一」标签三处横线语义撞车；棕噪是五轨之一，图标退化直接削弱「五轨可混音」卖点的视觉完成度。
- 建议：第 163-164 行改为 `val t = i.toFloat() / steps`，波形用 `sin(t * 2π) * h*0.26 + sin(t * 5π) * h*0.06`；顺手把振幅在 26dp 盒内提到 ±0.30h 并加第二谐波层次；重跑 `:app:recordStoreScreens` 重录 `real-soundscape-mix-zh.png` 并重生成 detail-7；可在截图测试加一条图标像素振幅断言防回归。
- 工作量：S（一行类型修正 + 重录/重出物料）

### P1-2 ｜休息帧底部渐隐带切出卡片残字与圆角碎片

- 位置：`store/screens/real-break-breath-zh.png` 底部 y≈1080-1240 区域（放大裁切核查）；机制 `ui/FocusDesk.kt:837-849`（24dp 渐变）+ 该帧锚点 `StoreScreenScreenshotTest.kt:308-324`（TIMER_CARD，inset=4）
- 描述：紧锚点使左栏呼吸卡（环+开关+模式分段）占满视口上部，其下一张卡的圆角顶边与右栏「声景混音」卡标题落入 24dp 渐隐带；渐变只到 `SolidSurface` 不透明端但高度仅 48px，卡片标题在 y≈1190 处被洗成半透灰字（「声景混音」四字约一半明度），两侧卡片圆角碎片悬浮，静态帧呈「内容被刀切」而非「柔和淡出」。该帧是 detail-6 源帧。
- 建议：三选一或组合——① 把 `SCROLL_FADE_HEIGHT_DP` 从 24 提到 40-48dp 并让渐变终点 alpha 分两段（0→.55→1），使标题级构件完全溶解；② 休息帧锚点 inset 从 4dp 调到 12-16dp 或改用「呼吸卡完整可见」的锚定，让渐隐带只压空白；③ 截图夹具在休息态把右栏声景卡推得更靠下（加大卡后间隙）。修后重录 break 帧并重出 detail-6，目检渐隐带内无完整字形。
- 工作量：S-M（渐变参数/锚点调整 + 重录）

### P1-3 ｜统计首屏帧月历行被底边硬切，W2 缺滚动渐隐

- 位置：`store/screens/real-stats-top-zh.png`（1440×1640）底部 y≈1560-1640，月历第 5 行 21-27 格被图像下边缘截断；产品侧 `ui/StatsWindow.kt:173-290` 单 `LazyColumn` 无 fade；该帧经 `tools/make_poster.py` 竖版框用于 detail-4
- 描述：scroll=0 帧本应展示 KPI+柱图（已完整），月历卡刚露头是合理的滚动叙事，但商店 PNG 底边正好切在一排日期格中间，单元格下半与对勾缺失，放大看像渲染裁切事故；detail-4 用 `PORTRAIT_DETAIL_FRAME_AREA=(760,280,1800,1380)` 二次框取（`make_poster.py:56`），裁切关系需一并复核。对比 W1 两栏都有 `ScrollBottomFade`，W2 的滚动 affordance 与物料处理都缺一层。
- 建议：物料侧为 stats-top 增加底部渐变蒙版（或截图测试在 StatsCaptureHost 包一层与 W1 同款 fade），让月历露头以淡出结束；产品侧给 W2 LazyColumn 底部加同款 24dp fade 与底部安全留白；重录 stats-top 并重出 detail-4，确认底边无半格。
- 工作量：S（物料蒙版/重录）；M（产品 W2 fade + 回归）

### P1-4 ｜月历翻页钮左右处理不对称：左钮白色浮起、右钮裸灰禁用

- 位置：`real-stats-week-zh.png` 月历卡右上（裁切 `/tmp/fs_crops/week_nav.png`，原图约 x820-1400/y280-460 @2x 放大 2×）与 `real-stats-top-zh.png` 同位置；代码 `ui/StatsWindow.kt:93-94`（`canGoNext = viewedYear < today.year || …`）、`:231-243`（右 chevron 按钮 `enabled = canGoNext`）
- 描述：夹具今日为 2026-12-28、视图停在 2026 年 12 月，故「下一月」钮禁用：左「‹」是带柔影的白色圆角方钮 + 近黑 chevron（启用态），右「›」是无容器的浅灰 chevron（禁用态，PICO Button 禁用 alpha）。在两张商店帧里同一导航组出现两种构件语言，缩略图下右侧像「缺失/未渲染」；禁用本身合理（不允许翻到当前月之后），但禁用态的容器与启用态不对齐。
- 建议：两个翻页钮统一为同一 60dp 命中、48dp 视觉的玻璃方钮（`FocusSquareButton` 或图标钮），禁用态用 `TextMuted` + 容器 `GlassInput` 并保留 0.45 透明度语义（《玻璃规范》§3.2 禁用规则），而不是让 PICO Button 把整个钮压成裸灰图标；或两钮都用裸 chevron + 60dp 热区，禁用仅降图标 alpha。修后重录两张 stats 帧。
- 工作量：S

### P1-5 ｜「专注蓝」品牌改编与基准暖纸玻璃流派的口径温差，海报冷蓝世界放大了偏离

- 位置：令牌改编声明 `FocusTokens.kt:20-30`；强调色 `FocusTokens.kt:88` `Accent=#2E5BFF`；海报背景/环纹/画框 `tools/make_poster.py:118-123`（`ACCENT=(46,91,255)`、`BG_BOTTOM=(233,240,255)`）、`:307`（同心环用 ACCENT alpha）、`:369-371`（画框 4px 白 rim + 2px `ACCENT+(60,)` 蓝内边）、`:732`（detail 背景白→`(228,238,255)` 冷蓝渐变）
- 描述：FocusSpace 在材质结构上忠实移植 Glass v1，但把唯一陶土强调换成高饱和皇家蓝，且测试宿主背景与营销海报都采用冷蓝-暖米-冷蓝渐变和蓝色同心环；交付物的整体色温因此是「冷蓝玻璃 + 暖白纸卡」，与《玻璃规范》§1.3「一个强调色陶土橙」、禁忌 8「禁止冷蓝玻璃基调」（`GLASS_DESIGN_SYSTEM.md:21,343`）所代表的评审冠军流派存在可感知温差。需要强调：这是**有意识的品牌选择**（README 明确 `#2E5BFF` 为 FocusSpace focus blue，图标管线 `make_icon.py --accent '#2E5BFF'`），App 内蓝与暖奶白的搭配本身和谐、对比达标；问题在于本轮评审口径若严格按「白色液态玻璃（暖纸流派）」打分，营销层的冷蓝环境与蓝色画框边会被视为合规偏离，且海报画框的蓝色内边是《玻璃规范》「边是光不是框、无彩色描边」之外的营销破例。
- 建议：① 在提交说明/评审记录中显式写明「Glass v1 材质配方 + 专注蓝品牌色」的改编映射（令牌注释已有，可提升到 `docs/SPEC.md` 视觉契约），把流派选择变成可辩护的决策；② 海报/detail 背景渐变降低冷蓝饱和（如底端 `#E9EEFB`→`#EEF1FA`）、同心环 alpha 再降一档，让暖纸画框成为色温主体；③ 画框保留 4px 白反光边，2px 蓝内边 alpha 从 60 降到 24-32 或改为暖灰发丝边；④ 若赛事视觉口径要求严格暖纸陶土，可出一套陶土强调的备选商店帧（令牌只需改 `Accent/AccentPressed/AccentSoft` 三处）。
- 工作量：S（海报参数/文档）；M（备选陶土主题帧）

### P2-6 ｜五轨图标视觉权重与语义不统一，三处「横线」撞车

- 位置：`ui/FocusIcons.kt:78-169`；`real-soundscape-mix-zh.png` 五行（放大联系表核查）
- 描述：雨（描边云+三雨滴，视觉饱满约 36px）、林鸟（两个小弧 `drawBirds`，在 26dp 盒内仅约 18px 高、形似两个「m」，鸟的语义弱）、风（三条长短弧线，好）、白噪（11 根实心圆角柱，好）、棕噪（P1-1 退化为横杠）；笔画粗细虽统一取 `minDimension*0.085`，但实心柱与描边路径混用、各 glyph 实际占盒比例 0.35-0.88 不等，跨屏（声景卡 vs `real-desk-fish-controls-zh.png` 内嵌声景卡）观感温差明显。加上柱图今日「一」蓝短横（P1 专项 3.1）与棕噪横杠，界面里有三个「横线符号」。
- 建议：建立图标契约——五轨统一为 24-26dp 盒内、约 2px 等效圆头描边的线性语言（白噪改为等宽竖线而非实心柱、雨的雨滴与云同描边）；林鸟改为单只侧飞剪影（翼弧+头喙）或两只错落鸟形并放大占盒到 0.7；棕噪修 P1-1 后保留低频波幅；周一标签改「周一」或今日列加圆点底。
- 工作量：M（图标重绘 + 重录声景/统计帧）

### P2-7 ｜PICO Switch 视觉轨道偏小、关态边界对比弱（真机待核）

- 位置：`real-desk-overview-zh.png` 木鱼音效开关蓝色连通域 bbox `(2036,1009)-(2099,1048)` = 63×39px（≈31.5×19.5dp）；`real-soundscape-mix-zh.png` 各行开关同尺寸；代码 `WoodfishPad.kt:266-275`、`SoundscapePanel.kt:120-126` 用 PICO `Switch` + `focusHitTarget()`
- 描述：《玻璃规范》§3.5 的开关轨道为 58×34dp、旋钮 28dp；JVM 帧中 PICO Switch 的视觉轨道约为其 55%，60dp 命中盒由 `focusHitTarget` 保证（交互评审已确认热区），但「看得见的控件」偏小，1 米视距下状态识别依赖蓝/灰颜色与旋钮位置；关态轨道合成色约 `#E9E7E1` 对卡面 `#FDFBF7` 对比仅约 1.2:1，边界几乎融入卡片（规范配方本身如此，但规范同时要求 1px 发丝线+内阴影，JVM 帧中不明显）。PICO Switch 在真机 Spatial 材质下的实际尺寸/样式可能不同。
- 建议：真机截图/布局边界核验开关视觉尺寸；若确为 32×20dp，考虑用自定义玻璃开关（按规范 58×34 轨道 + 28 白旋钮 + 60dp 热区）替换或在主题层放大；给关态轨道补 `HairlineStrong` 边；补一张开关焦点态帧。
- 工作量：S（核验）/ M（自定义开关）

### P2-8 ｜主底栏「暂停/结束」间距 16dp，小于危险操作 24dp 分离规则

- 位置：`ui/FocusDesk.kt:1068-1071`（`Arrangement.spacedBy(FocusTokens.GapMin)`，`GapMin=16.dp`，`FocusTokens.kt:180`）；像素实测两钮间隙 32px=16dp（overview 蓝钮右缘 x1448、粉钮左缘 x1480）；项目自有 `DestructiveGap=24.dp`（`FocusTokens.kt:181`）仅用于结束确认弹窗（`FocusDesk.kt:1165`）
- 描述：《玻璃规范》§4.5.1 要求破坏性操作与主操作留 ≥24dp 分离；主底栏中蓝色「暂停」（weight 2）与粉色「结束/跳过休息」（weight 1）是同排等距两钮，16dp 间距在 1120dp 宽窗中尚可，但眼动+捏合场景下相邻热区（各 60dp 高、宽度数百 dp）虽不重叠，视觉分离度低于自家令牌与规范。
- 建议：底栏 Row 间距改用 `FocusTokens.DestructiveGap`（24dp=48px），或在两钮间加一条 1×34dp 暖灰发丝分隔；改后复核两钮 weight 宽度与像素几何并重录主帧（overview/running-en/break/narrow 共用底栏，一次重录）。
- 工作量：S

### P2-9 ｜月历未来日灰格与蓝色热力格材质语言不一，今日选中是硬蓝边而非玻璃 rim

- 位置：`ui/StatsCharts.kt:151-202`；`real-stats-week-zh.png` 12 月 29/30/31 格（实测填充约 `#C9C3B8`）与 28 今日格（1.5dp `AccentPressed #1F47D6` 实边，`:171-172`）；格圆角 10dp（`:163`）
- 描述：打卡热力用 Accent  alpha 五档蓝（0.12-0.66），而未来/零记录格用 `Track.copy(alpha=0.35)` 暖灰实心（`:160`），灰色块明度低于浅蓝热力格，视觉上像「禁用/漏卡」（语义问题同轮交互评审 P2-9 已述）；今日格的饱和蓝实线描边是 Material 式选中框，与全 App「1.5dp 渐变反光边、无实色描边」的玻璃语言不一致，也不是《玻璃规范》的 3px 陶土焦点环；10dp 格圆角偏离同心阶（控件 16/磁贴 15）。
- 建议：未来日改为透明底 + `TextMuted` 数字（或 1px 虚线暖灰边）并在图例补「灰色为未来日期」；今日选中改用 `AccentSoft` 柔底 + 2dp Accent 环（或复用 `RimLight` 渐变边）+ 格内加粗；格圆角提到 12-14dp 与磁贴阶靠拢。
- 工作量：S-M

### P2-10 ｜W2 四大 KPI 数字使用蓝/绿/木棕三色，强调家族偏多

- 位置：`ui/StatsWindow.kt` StatTiles（`StatsWindow.kt:200-203`；同轮交互评审引 `StatsWindow.kt:160-165` 一带）；`real-stats-top-zh.png` 四瓦片数字像素核心色经 Pillow 取核心众数，与令牌逐一吻合：128 为深蓝 `AccentPressed #1F47D6`（原采样近似值 `#2E5BFF` 实为柱体 `Accent` 色，非数字核心色）、6 为 `SuccessInk #2F6B45`、28 为 `WoodDark #8F5E33`、36 为 `WoodDeep #6E4525`（原报告把 28/36 均记为约 `#8A5A2B`，复核更正）
- 描述：三色分别对应专注/番茄/连续/木鱼，有语义叙事且与 App 色板同源（绿=成功、棕=木鱼品牌），不算失控；但《玻璃规范》§1.3 的纪律是「一个强调色 + 墨面确认语言」，在同一行四个等权大数字上出现三个彩色，缩略图下色彩噪声大于信息层级；木棕同时是木鱼插画主色，跨材质（插画 vs 数据字）复用合理。
- 建议：KPI 大数字统一 `TextPrimary #23201A`，仅「今日专注 128」主指标用 Accent 蓝；语义色降级为数字前 8-10px 状态点或瓦片小图标（绿勾/木鱼标）；或保留三色但把饱和度统一降到令牌色并在设计文档登记「数据色板」。
- 工作量：S

### P2-11 ｜休息呼吸环信息密度偏高，双倒计时同级竞争

- 位置：`ui/TimerRing.kt:98-165`；`real-break-breath-zh.png` 环心（裁切 `/tmp/fs_crops/break_ring.png`）
- 描述：如 3.1 所述，240dp 紧凑环内同时承载外计时环（14dp）、内呼吸环（9dp + 径向辉光）、四行文字；「吸气 2」（19sp 深蓝 SemiBold）压在内环弧线上，`04:58`（38sp 黑粗）与「吸气 2」两个数字都在回答「现在多少秒」；减动效/大字号档下 `compactBreath` 只缩字号不缩环，拥挤会加剧。
- 建议：呼吸态把「第 1/4 轮」移出环（放到环卡标题行或开关行右侧）；相位文案改为「吸气 · 2」并降为 15sp Medium、用 `TextSecondary`，让 `04:58` 成为唯一大数字；内环 alpha 上限从 0.78 降到约 0.55；补 fontScale 1.3 休息帧回归。
- 工作量：S-M

### P2-12 ｜两处极淡白色胶囊状残痕（成因待核，建议重拍核验）

- 位置：`real-desk-overview-zh.png` 锁定条主文右侧空白（约原图 x565-623 / y903-918，6× 放大见 `/tmp/fs_crops/artifact_lock.png`，色约 `#FEFBF7` 对周围 `#FBF8F4`，ΔRGB 3-6）；`real-break-breath-zh.png` 环内「第 1/4 轮」下方（约 x568-625 / y678-697，同类淡白圆角矩形）；锁定条残痕在 `real-desk-fish-controls-zh.png` 同位置确定性复现
- 描述：残痕在正常查看尺寸与商店缩略图中不可见（仅 6× 像素放大可辨），不影响当前物料评级；但它在同一 Composable 树的两次独立渲染中同位置复现，说明不是 JPEG/随机噪声。代码中 `LockedConfigSummary` 与 `TimerRing` 均无对应白色胶囊元素（`FocusDesk.kt:860-910`；`TimerRing.kt:125-165`），疑似 Robolectric NATIVE Skia 对渐变/阴影/文字行盒的离屏渲染残差，或某层半透明白底的布局残留；本报告无法在不重跑渲染的情况下定论，标「待核」。
- 建议：下次重录截图时放大核查这两处；若仍存在，用 `--info` 或最小复现定位（可先尝试关闭 `focusGlassSurface` 的双层 border/faceLight 对比）；真机截图若不复现则可在评审记录中归档为 JVM 渲染已知差异。
- 工作量：S（核验）

### P2-13 ｜13sp CaptionSize 承担关键信息，低于项目自定字号基线

- 位置：`tokens/FocusTokens.kt:199-208`（`CaptionSize=13.sp`，注释自称「正文 ≥17sp、元信息 ≥15sp」）；使用点 `StatsCharts.kt:53,94,122,142,182`（柱顶值/星期/月历表头/图例/日期）、`FocusDesk.kt:900`（锁定 chip）、`ConfigPanel.kt:163`（锁定说明用 Meta 15 但 chip 用 Caption）
- 描述：2x JVM 帧中 13sp≈26px 尚可读，对比度也达标；但令牌注释与 `docs/SPEC.md` 字号契约（同轮交互评审 P2-12 引 `docs/SPEC.md:64`）要求元信息 ≥15sp，矩阵仓 spatial-lint CE-002 口径为元信息 <14sp 报警（检查器因常量间接引用而漏报）。头显 micro-OLED 在 1.5-2m 视距下 13sp 的实际可读性待真机核。
- 建议：柱顶数值/星期/月历日期与图例升到 14-15sp（网格 42dp 格高可容纳）；锁定 chip 文字升 13→14sp 并相应调 padding；给截图测试加字号令牌断言或让 lint 识别 `FocusTokens.CaptionSize` 引用。
- 工作量：S-M

### P2-14 ｜App 未显式打包/声明中文字体族，App 帧与海报字重有温差

- 位置：`app/src/main` 下无任何 ttf/otf（`find` 核实）；主题 `ui/FocusTheme.kt`（28 行）未定义字体栈；海报脚本使用打包可变字体 `tools/fonts/NotoSansSC-VF.ttf`（`store/README.md:126-128`，OFL）
- 描述：JVM 帧中文经 Robolectric 字体回退渲染，字面偏粗（标题接近 Bold/Black 的视觉），真机 PICO OS 6 上回退到系统 Noto/思源系，与海报所用 Noto Sans SC 同族但字重轴/字距不完全一致；《玻璃规范》§2.7 推荐 `"Noto Sans SC","PingFang SC",…` 栈且数字用 tabular-nums（`GLASS_DESIGN_SYSTEM.md:139`），当前计时数字未设置 `fontVariantNumeric`，20:48 等宽性依赖字体。
- 建议：将 Noto Sans SC VF 打包进 `app/src/main/res/font` 并在主题显式声明字体族与 400/500/600/700 字重映射；计时/百分比/滑块数值加 `tabular-nums`；海报脚本与 App 共用同一字体文件；补真机字重目检。
- 工作量：M

### P2-15 ｜`real-desk-fish-controls-zh.png` 与当前宽栏代码路径漂移（README 已自述）

- 位置：`store/screens/real-desk-fish-controls-zh.png`（2240×1440，画面为宽右栏锚定的音色/缩放控件）；测试 `StoreScreenScreenshotTest.kt:289-304` 仍以 `FISH_CONTROLS` 锚点渲染 `FocusDeskContent`；当前宽栏 hero 传 `showTuningControls=false`（`FocusDesk.kt:560-582`；`WoodfishPad.kt:282`），锚点修饰只在控件分支挂载（`WoodfishPad.kt:291`）
- 描述：该帧是提交 `fd76d47` 后保留的「历史证据帧」（README 帧表明确写「kept byte-identical across the W1 fold-slice fix」并说明当前宽栏首屏不渲染该行）；它本身画质合格、也被 `store/screens/` 与评审流程当作素材，但按图在当前默认宽栏首屏找不到音色/缩放行（控件在设置 Subwindow、窄栏与独立木鱼帧）。本报告不重复交互评审 P1-4 的产品路径结论，仅从物料一致性角度建议：要么随 U4 把紧凑控件放回宽栏后重录该帧，要么在 `store/README.md` 帧表与文件旁注记「历史布局帧」，避免评审/评委把它当作现版本首屏证据。
- 工作量：S（文档标注）/ M（控件回归 + 重录）

### P2-16 ｜顶栏语言钮用高饱和蓝实心，权重高于同排玻璃钮

- 位置：`real-desk-overview-zh.png` 顶栏右侧：「统计」白玻璃钮（bbox 约 x1660-1860/y72-191）、「EN」蓝实心方钮 `(1896,72)-(2015,191)` 119×119px、齿轮白玻璃钮（x2050-2170 一带）；代码 `ui/FocusDesk.kt:714-807` TopBar
- 描述：三枚 60dp 顶栏钮中，语言切换是低频设置类操作，却使用与底部主 CTA 同色的 `Accent` 实心蓝（中文帧显示「EN」、英文帧显示「中」，语义是「切换到另一语言」而非当前状态），在画面右上形成第二个高饱和蓝块；它与底部「暂停」蓝钮上下呼应是品牌节奏的一部分，但按《玻璃规范》§3.2「一个面板内主操作唯一」的权重纪律，顶栏铬件应统一为玻璃钮 + 墨色 glyph/文字，强调色留给当前阶段与主操作。
- 建议：语言钮改为 `--glass-card` 底 + `AccentPressed` 文字「EN/中」的玻璃钮（或 `AccentSoft` 柔底），保留 60dp 热区与切换语义；「统计」「齿轮」维持现状；重录全套主帧核对顶栏节奏。
- 工作量：S

### P2-17 ｜JPEG 营销物料小字边缘有压缩振铃（很低）

- 位置：`store/poster-2560x1440.jpg`（314,313 字节≈314 KB）与 `store/detail-1..7.jpg`（164,909–211,756 字节，约 165–212 KB）；`store/screens/*.png` 为无损 PNG 不受影响
- 描述：100% 放大海报/详情图时，小字与 rim 边缘可见轻度 JPEG 振铃（文件体积远低于 5 MiB 上限，质量参数偏保守）；在商店列表缩略图尺寸下不可见，属卫生项。
- 建议：海报/详情导出质量提到 ≥92 或对含大量小字的 detail 改用 PNG（Vibe Lab 规格允许 JPG/PNG，`store/README.md:22-26`，JPG/PNG 条款见 :25）；母版与脚本保留无损中间件。
- 工作量：S

### P2-18 ｜玻璃模糊/折射、焦点环与真机材质零证据（待核）

- 位置：本报告核查的 12 张 `real-*.png` 均为 Roborazzi/Robolectric JVM Skia 渲染（目录第 13 张设置演示帧同为 JVM 渲染；`store/README.md:135-141`；`StoreScreenScreenshotTest.kt:36-48`）；被评仓库 README 自述无真机验收记录（同轮交互评审引 `README.md:76-78`，该事实见根 `README.md:80-84`）
- 描述：本报告所有材质结论只能证明「令牌配方与 Compose 绘制正确」；《玻璃规范》§2.4 的 blur(34px)/saturate(1.6)、138° rim 在 PICO Spatial 窗口材质下的真实表现、凝视 1.025 放大、3px 陶土/品牌蓝焦点环、micro-OLED 字重与对比度、1 米视距角尺寸均无本机证据。海报嵌入的也是 JVM 帧而非头显截图（`store/README.md:101-108` 已说明可用真机 capture 替换）。
- 建议：按 `docs/SPEC.md` 真机矩阵补一组 PICO Space Pro 截图/录屏（主窗运行态、统计窗、设置、焦点态），用 `tools/make_poster.py --screenshot` 替换海报画框源或并列发布；在商店材料说明中标注渲染口径；本项需使用者本人在设备上执行。
- 工作量：M（设备走查 + 物料替换）

---

## 六、五个升级点（从「合规的玻璃皮肤」到「可传播的专注品牌」）

**U1. 先修掉棕噪图标一行 bug，并建立五轨图标契约（修 P1-1/P2-6，成本最低、物料收益最直接）。**
把 `FocusIcons.kt:163` 的整数除法改为浮点 `t = i.toFloat()/steps`，让棕噪恢复低频波；随后按统一契约重绘五枚 26dp 图标：同一圆头描边字重、同一占盒比例（0.72-0.88）、林鸟改为可辨侧飞形、白噪改等宽线柱；同步把柱图今日「一」改为「周一」或加今日圆点。在 `StoreScreenScreenshotTest` 增加像素断言（棕噪图标在垂直方向的暗像素跨度 ≥ 图标高 40%）与图标基线图。重录 `real-soundscape-mix-zh.png` 并重生成 detail-7。工作量 S-M；这是本轮唯一「代码与商店图双重可见的缺陷」，修完物料可信度立刻上一档。

**U2. 让白色液态玻璃在图上「可感知」，补齐真机材质证据（修 P2-18，对齐《玻璃规范》最后一块短板）。**
当前 Compose 玻璃只有 alpha 填充+面光+rim+暖影（`FocusTokens.kt:247-270`），JVM 帧里与暖白卡片差异很小。建议：① 在 PICO Spatial 窗口侧优先使用系统玻璃/材质 API 承载 `GlassWindow` 的模糊与饱和参数（《玻璃规范》§7.2 的 Compose 映射建议），或对卡片背后的场景层做预渲染磨砂/`RenderEffect`；② 把 1.5dp rim 在商店帧缩放后的可见度纳入截图目检（不加粗描边、不引入黑边，可微调 rim 左上高光停止色的 alpha）；③ 按 `docs/SPEC.md` 真机矩阵补主窗/统计/设置/焦点态截图，用 `make_poster.py --screenshot` 出一版真机海报。工作量 M；收益是把「令牌合规」变成「一眼液态玻璃」。

**U3. 把「暖纸玻璃 × 专注蓝」做成一页可辩护的改编令牌与营销色温体系（修 P1-5/P2-10/P2-16）。**
在 `docs/SPEC.md` 视觉契约中登记 Glass v1 → FocusSpace 的映射：材质/圆角/阴影/热区/文字色 1:1 沿用，强调色 `#C05F3C 陶土 → #2E5BFF 专注蓝`、语义绿/木棕保留；据此收敛营销层色温——海报/detail 背景冷蓝渐变降饱和、同心环减 alpha、画框以白 rim 为主、蓝内边降到 ~10% alpha（`make_poster.py:369-371`）；App 内把蓝色权重收回到「当前阶段弧/主 CTA/今日数据/选中态」，KPI 大数字改墨色为主（P2-10）、语言钮改玻璃柔底（P2-16）。这样既保留「专注蓝 + 暖木木鱼」的品牌记忆，又通过白色液态玻璃的口径审查。工作量 S-M。

**U4. 重排四个名场面的构图安全区并重拍全套商店帧（修 P1-2/P1-3/P1-4/P2-8/P2-11）。**
以「每个专项一帧干净证据」为目标：计时环呼吸态做信息降噪（轮次移出环、相位行降级、内环减 alpha）；木鱼首屏 hero 基准从 216dp 提到 240-260dp 并把音色/缩放以紧凑行回归右栏（依赖已有 `FocusSegmented/FocusSlider` 与右栏滚动+fade，不必再整行移除，同轮交互评审 U2 已有方案）；锁定条保持现状并可加一枚极细的会话进度发丝线；底部渐隐改为「≥40dp 渐变带 + 内容安全区」公式，W2 补同款 fade，stats-top 月历露头以淡出结束；底栏危险间距改 24dp；月历翻页钮统一玻璃方钮。修后用同一 Roborazzi 套件重录 12 帧、重出 7 张 detail 与海报，并逐帧目检四个专项。工作量 M。

**U5. 把视觉评审结论固化为像素回归与对比度门禁（防回归、支撑 r4 增量评审）。**
扩展 `app/src/test/.../screenshot/`：在现有 IHDR 尺寸断言之外，加关键像素断言——主 CTA 色值等于 `FocusTokens.Accent`、关键文字对背景对比度 ≥4.5（可复用本报告的采样方法）、按钮几何高 ≥58px@2x 且主副钮间隙 ≥32px、棕噪波形振幅、无近黑描边像素；补 fontScale 1.3、英文全套、`reduceTransparency` 实底态、焦点态（3px 焦点环）帧；海报管线加导出后对比度自检与 JPEG 质量参数。本报告 P1-1/P1-2/P1-3/P1-4 都属于「一次重排后容易回归」的类型，基线化后后续轮次只需看增量。工作量 M。

---

## 七、评审边界与未验证项

- 本报告全部视觉判断基于 `store/screens/real-*.png` 帧表所列 12 张（目录共 13 张，另 1 张 `real-settings-demo-seed-zh.png` 未逐帧核查；12 张含 1 组字节重复帧）与 `store/poster-2560x1440.jpg` 的静态帧，以及被评仓库源码、测试与海报脚本；截图是 Roborazzi 1.49.0 + Robolectric 4.18.1（NATIVE Skia）在 JVM 渲染的真实 Compose 树，**不是 PICO Space Pro 真机截图**（`store/README.md:135-141`；`StoreScreenScreenshotTest.kt:36-48`）。
- 标「待核」的项：真机玻璃模糊/折射与 rim 表现、凝视/焦点环、开关与 60dp 热区的真机尺寸、13sp 与字重在 micro-OLED 的可读性、动效帧（木鱼光环/呼吸环/入场）、海报在 PICO 商店退出确认弹窗下的安全区叠加。
- 本次为只读评审：未运行被评 App、未执行 adb、未运行 Gradle、未修改 `/Users/ln/Developer/Personal/focusspace-xr` 中的任何文件；像素裁切与脚本产物仅在 `/tmp/fs_crops/`、`/tmp/fs_analyze.py`、`/tmp/fs_components.py`；本报告是唯一写入看板仓库的文件。
- 商店发行主体、联系邮箱、隐私政策网址、版号/分级等用户才掌握的信息不在本视觉评审范围；如需在物料中出现，使用 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 占位，本报告不编造。
- 同轮互证文档：`docs/reviews/uiux_r3/focusspace-xr-interaction.md`（空间交互，11/15，含真机矩阵与输入链路）、`docs/reviews/uiux_r3/focusspace-xr-onboarding.md`（首用与文案，7.0/10）；本报告的评分仅代表 glass 视觉视角，与上述视角独立。
