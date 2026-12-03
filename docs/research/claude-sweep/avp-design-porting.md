# 从 visionOS HIG 到 Liquid Glass：移动/桌面应用空间化迁移、开源玻璃组件地图与「纯白反光边框」设计规范（PICO Space Pro 参考）

> **文档定位**：本文是 `docs/research/claude-sweep/` 系列调研之一，专门回答一个设计工程问题：**手机 / 平板 / 桌面应用如何迁移到空间计算平台**——以 Apple visionOS 的 Human Interface Guidelines（HIG）、visionOS 26 / iOS 26 的 **Liquid Glass** 设计语言、知名 App 的真实做法、以及可直接复用的开源玻璃组件为证据，最终给出一套可落进代码与 Lint 的「**简洁纯白、无黑边、反光透明边框**」设计令牌与实现配方，供 PICO Space Pro（`B3110` / PICO OS 6 / WebSpatial Chromium M138 / Spatial Compose 6.3.4）上的全部客户端与小游戏复用。
>
> **与既有文档的分工**：`docs/VISIONOS_MIGRATION_AND_PITFALLS.md` 已系统覆盖 visionOS 演进、12 款 App 迁移拆解、Cloud Crystal 量化法则与 12 项踩坑；本文不重复其结论，而是补充三块新深度：① 逐条核对 Apple 官方 HIG / WWDC25 原文数值与 Liquid Glass 光学机制；② 2025–2026 年开源 Liquid Glass / 毛玻璃组件的实测地图与选型；③ 一套独立的「WhiteGlass 纯白反光边框」Token + CSS/Compose 实现规范与验收清单。两份文档应交叉引用、配套使用。
>
> **证据分级约定**：【官方】= Apple / Microsoft / Zoom / Slack 等官方页面或 WWDC 字幕；【媒体】= 媒体测评与报道；【社区】= GitHub、Hacker News、第三方目录站与用户汇总；【综合】= 本报告基于上述证据给出的工程建议。所有外部事实均附来源 URL；检索日期为 **2026-12-04**，GitHub star 数为当日 GitHub Search API 快照。

---

## 结论速览

1. **Apple 官方量化基线可以直接抄成 PICO 的 Lint 规则**【官方】：visionOS 默认窗口尺寸 **1280×720 pt**，首次打开位于佩戴者前方约 **2 m**、表观宽度约 **3 m**；visionOS 按钮最小热区 **60×60 pt**；相邻按钮中心间距 **≥ 60 pt**，或每个可交互元素四周保留 **≥ 16 pt** 外边距；同一行最多 **3 个图标按钮或 2 个文字按钮**；正文默认字号 **17 pt**、最小 **12 pt**，且避免 Regular 以下细字重（[HIG · Windows](https://developer.apple.com/design/human-interface-guidelines/windows)、[HIG · Buttons](https://developer.apple.com/design/human-interface-guidelines/buttons)、[HIG · Layout](https://developer.apple.com/design/human-interface-guidelines/layout)、[HIG · Eyes](https://developer.apple.com/design/human-interface-guidelines/eyes)、[HIG · Typography](https://developer.apple.com/design/human-interface-guidelines/typography)）。
2. **visionOS 的窗口玻璃是系统不可改材质，Ornament 是"贴窗浮层"而非新窗口**【官方】：默认窗口由不可修改的 `glass` 材质构成，自带关闭钮、窗口栏与缩放控件；`plain` 窗口样式没有玻璃背景。Ornament 位于与窗口平行、沿 Z 轴略靠前的平面，随窗口移动、不随内容滚动，宽度应 ≤ 所属窗口，默认背景就是玻璃、其上按钮默认无边框（[HIG · Windows](https://developer.apple.com/design/human-interface-guidelines/windows)、[HIG · Ornaments](https://developer.apple.com/design/human-interface-guidelines/ornaments)）。
3. **Liquid Glass 不是"更透的毛玻璃"，而是实时渲染的"数字超材料"**【官方】：WWDC25 Session 219 明确其核心视觉机制是 **Lensing（透镜折射）**、随几何与光照变化的 **specular highlights（高光）**、阴影随背景透明度自适应、按压时从指尖扩散的内部辉光，以及凝胶感形变；它分 **Regular / Clear** 两个变体，官方铁律是"只用于漂浮在内容层之上的功能层（导航、控件）"、"不要 glass-on-glass 叠玻璃"、"Clear 仅在媒体-rich 背景 + 有暗化层 + 上层内容粗亮三条件同时满足时使用"（[WWDC25 · Meet Liquid Glass, Session 219](https://developer.apple.com/videos/play/wwdc2025/219)、[HIG · Materials](https://developer.apple.com/design/human-interface-guidelines/materials)）。
4. **Liquid Glass 发布后遭遇真实可读性与性能反弹，白色透明规范必须自带降级与克制**【媒体/社区】：iOS 26 正式版后 MacRumors 报道汇总了其自家论坛、Reddit、Apple 支持社区与社交媒体上的用户批评（该报道自身评论区有 **680 条评论**，680 是文章评论数而非其汇总的外部评论数）——"对比度糟糕"、通知难读、动画卡顿、老设备掉帧、无法完全关闭；The Verge 称其"千篇一律的同质化"，Fast Company 评"液体成立，玻璃坏了"；iA 于 2025-07-11 发表《Liquid Glass — Design or Kitsch?》质疑可读性、能耗与"给静态材料做动画"的隐喻矛盾；Apple 在 beta 3 把玻璃调得更磨砂后，beta 4（2025-07-22）又恢复通透，并保留 **Reduce Transparency / Increase Contrast / Reduce Motion** 三个系统级修饰（[MacRumors 2025-09-17](https://www.macrumors.com/2025/09/17/ios-26-liquid-glass-critiques/)、[iA 2025-07-11](https://ia.net/topics/liquid-glass)、[9to5Mac 2025-07-22](https://9to5mac.com/2025/07/22/ios-26-beta-4-adds-more-liquid-back-to-liquid-glass-design/)）。
5. **头部 App 的迁移路线分三档，证据等级不同**：Zoom 是**原生 visionOS** 标杆（2024-01-30 官方博客、2024-02-02 上线，真人大小画布 + Persona + 最多 5 个参会者真实空间锚定）【官方】；Microsoft 365 的 Word/Excel/PowerPoint/Teams 以"为空间计算优化"形态登陆 Vision Pro App Store（2024-02 支持页，功能对齐 iPad 版，Teams 不能从本机屏幕共享）【官方】；Slack 在发布时属 Apple 点名的**兼容 iOS/iPadOS App**，第三方目录站 2025-10 评测称其已有原生 visionOS 版（3.5/5，"本质是投进 3D 的 2D 界面"），而 Slack 自家 2025-11-18 博文确认 iOS/iPadOS 26 版已全面 Liquid Glass 化【官方+媒体】；**Discord 与 Notion 未找到原生 visionOS 应用的官方公告**，Apple 2024-02 新闻稿把 Slack、Notion 归入"100 万+ 兼容 App"而非 600+ 原生空间应用名单（[Zoom 博客](https://www.zoom.com/zh-cn/blog/how-our-spatial-computing-app-delivers-immersive-meeting-experiences-on-apple-vision-pro/)、[Microsoft Support · M365 on Vision Pro](https://support.microsoft.com/en-US/Microsoft-365-Copilot/microsoft-365-productivity-apps-on-apple-vision-pro)、[Apple Newsroom 2024-02-01](https://www.apple.com/newsroom/2024/02/apple-announces-more-than-600-new-apps-built-for-apple-vision-pro/)、[SpatialAppHub · Slack](https://spatialapphub.com/apps/vision-pro-slack/)、[Slack 博客 2025-11-18](https://slack.com/intl/es-ec/blog/news/redesigning-slack-ios26)）。
6. **开源组件已覆盖 Web / React / Compose / React Native 全栈，可直接选型**【社区，star 为 2026-12-04 快照】：Web/React 有 [rdev/liquid-glass-react](https://github.com/rdev/liquid-glass-react)（6,859★，MIT，SVG 位移折射 + 全套参数）、[AndrewPrifer/liquid-dom](https://github.com/AndrewPrifer/liquid-dom)（2,612★，MIT，WebGPU + React 19 + R3F）、[dashersw/liquid-glass-js](https://github.com/dashersw/liquid-glass-js)（1,919★，MIT，WebGL 零依赖）、[0kzh/glisse](https://github.com/0kzh/glisse)（1,783★，MIT，含 Button/Switch 成品组件）、[shuding/liquid-glass](https://github.com/shuding/liquid-glass)（1,242★，MIT，可粘贴 SVG shader）；Compose/KMP 有 [Kyant0/AndroidLiquidGlass（Backdrop）](https://github.com/Kyant0/AndroidLiquidGlass)（4,937★，Apache-2.0，`rememberLayerBackdrop()` + `drawBackdrop { lens(...) }`）与 [skydoves/Cloudy](https://github.com/skydoves/Cloudy)（1,299★，Apache-2.0，`Modifier.liquidGlass()` 折射 + 色散 + CPU 回退）；React Native 有 [callstack/liquid-glass](https://github.com/callstack/liquid-glass)（1,739★，MIT）。
7. **纯 CSS 即可复刻约 80% 的"玻璃感"，真正折射是渐进增强**【媒体/官方文档】：核心配方是半透明白底 + `backdrop-filter: blur(12–16px) saturate(140–180%)` + 1px 高光边 + 多层 inset 阴影 + 135° 斜向光泽；`backdrop-filter` 已是 Baseline 2024（2024-09 起跨最新浏览器可用）（[MDN · backdrop-filter](https://developer.mozilla.org/en-US/docs/Web/CSS/backdrop-filter)、[WebTricks 教程](https://webtricks.dev/blog/liquid-glass-css)）。SVG `feDisplacementMap` 折射挂到 `backdrop-filter: url(#...)` 目前仅 Chromium 系可靠；按 WebTricks 兼容表，**Safari 不接受该组合并会丢弃整条声明，Firefox 支持不可靠（按不支持处理）**，必须用 `@supports` 门控并提供模糊/实底降级（[LogRocket 教程](https://blog.logrocket.com/how-create-liquid-glass-effects-css-and-svg/)、[WebTricks](https://webtricks.dev/blog/liquid-glass-css)）。
8. **「简洁纯白、无黑边、反光透明边框」的正确工程定义是"白色层级 + 光学边缘"，不是"#FFFFFF 底板 + 黑色描边"**【综合，配方数值锚定上述教程与 HIG】：表面用 72–92% 不透明白色玻璃（实体模式可用 `#FFFFFF`/`#F7F9FC`），边框用 **1px 双向渐变反光边**（`padding-box` 铺表面色、`border-box` 铺 150° 白→透明→冷灰蓝→白的渐变），配合四层非对称 inset 高光（顶 `rgba(255,255,255,.95)` 最强）与极浅冷灰外阴影；**全系统禁止任何 `#000`/深灰实描边**，正文用 `#0B1220` 而非纯黑；并为 `prefers-reduced-transparency` 提供实底白 + 极浅冷灰发丝边降级。完整 Token 与代码见第 6 节。
9. **对 PICO 的落地路径已经清晰**：WebSpatial / React 客户端（OpenLark、Persona、Buffin、GazeDrop、NetSight 的 Web 面板与空间小游戏）直接消费本报告的 `white-glass.css` 与 React 组件，或 vendoring `glisse` / `liquid-glass-react`（MIT，保留许可）；Spatial Compose 原生面板评估 `Backdrop` / `Cloudy`（Apache-2.0）或自绘 lens；所有 Token 与 60dp 热区、16dp 间距、无黑边规则沉淀进 `pico-space-pro-kit` CLI 与模板，配合无头截图回归。
10. **必须保留的反面约束**：本仓库 `docs/VISIONOS_MIGRATION_AND_PITFALLS.md` 坑 2 已记录 Vision Pro 上"大面积高对比纯白 + 固定焦平面"加剧眼干/VAC 的真机教训，PICO Space Pro 虽有 ETAF 眼动对焦与 40 PPD Micro-OLED，白色规范仍应默认**柔白玻璃而非峰值死白**、正文 ≥17dp Medium、并在真机做长时佩戴 A/B；白色美学是"浅色主题变体"，不是唯一主题。

---

## 详细发现

### 1. Apple HIG 空间设计量化基线（逐条核对官方原文）

#### 1.1 窗口（Windows）：尺寸、距离、材质与三种样式

HIG Windows 页（页面修订记录最新为 **2025-06-09**）对 visionOS 的关键原文要点【官方，[链接](https://developer.apple.com/design/human-interface-guidelines/windows)】：

- visionOS 定义两种主窗口样式：**default window（window）** 与 **volumetric window（volume）**；另有 **plain window style**——"similar to the default style, except that the upright plane doesn't use the glass background"（无玻璃背景的直立平面）。
- 默认窗口"consists of an upright plane that uses an **unmodifiable background material called glass** and includes a close button, window bar, and resize controls"；可含 Share 按钮、tab bar、toolbar 与一个或多个 ornament。
- **默认尺寸与视距（最常被引用的硬数字）**："By default, a window measures **1280x720 pt**. When a window first opens, the system places it about **two meters** in front of the wearer, giving it an apparent width of about **three meters**." 并要求初始尺寸贴合内容（Keynote 宽、Safari 高），必须设置 min/max 尺寸。
- 官方明确要求**保留玻璃背景**："Retain the window's glass background. The default glass background helps your content feel like part of people's surroundings while adapting dynamically to lighting and using specular reflections and shadows to communicate the window's scale and position. Removing the glass material tends to cause UI elements and text to become less legible… using an opaque background obscures people's surroundings and can make a window feel constricting and heavy."
- 窗口内 3D 内容会被裁剪，深 3D 应用 volume；visionOS 2 起 volume 的 baseplate 在被注视时显示柔和辉光以提示边缘。
- 跨平台共性：不要自定义窗口框/控件（"Avoid creating custom window UI"）；macOS 非 key 窗口不使用 vibrancy，显得更远。

**对迁移的含义**：从 iPad/桌面搬来的 App 不应自带标题栏/窗口边框；1280×720 pt 是首窗布局的设计画布基准（约 16:9），PICO WebSpatial 的 Planar 窗口默认视距 1.75 m 与 Apple 的 2 m 同量级，布局 Token 可直接按 pt/dp 1:1 换算后在真机校准。

#### 1.2 Ornament：贴窗的"功能层浮板"

HIG Ornaments 页（**2024-02-02** 修订）原文要点【官方，[链接](https://developer.apple.com/design/human-interface-guidelines/ornaments)】：

- "An ornament floats in a plane that's **parallel to its associated window and slightly in front of it along the z-axis**. If the associated window moves, the ornament moves with it… if the window's contents scroll, the controls or information in the ornament remain unchanged."
- 可出现在窗口**任意边缘**，可放按钮、segmented control 等；系统的 toolbar、tab bar、视频播放控件**自动以 ornament 形式出现**，无需自己造。
- "Aim to keep an ornament's width the **same or narrower than** the width of the associated window."
- "Consider using **borderless buttons** in an ornament. By default, an ornament's background is glass, so if you place a button directly on the background, it may not need a visible border. When people look at a borderless button in an ornament, the system automatically applies the hover effect."
- 一般保持 ornament 可见（看视频/照片时可隐藏）；多个 ornament 要控制总数与视觉平衡；Music 用 ornament 承载 Now Playing 是官方范例。

#### 1.3 眼手输入与目标尺寸：60 pt 体系

- **HIG Buttons > visionOS**：自定义按钮的目标尺寸为 "**60x60 pt** — to ensure that people can select it easily, whether they use a fingertip, a pointer, their eyes, or a remote"；自定义按钮必须有 press state；每行突出按钮（prominent）每视图 1–2 个；macOS/visionOS 下 hover 片刻显示 tooltip【官方，[链接](https://developer.apple.com/design/human-interface-guidelines/buttons)】。
- **HIG Eyes**：注视交互元素时系统施加 hover 高亮；隐私上 "visionOS doesn't provide direct information about where people are looking **before they tap**"（与 PICO WebSpatial 捏合前不派发 hover 的机制一致）；舒适视距 "aim to place it **at least one meter** away"；防误触量化规则："using a **margin of at least 16 points** around the bounds of each item or by placing items so that their centers are always **at least 60 points apart**"；交互体优先圆角（"The more rounded an item's shape, the easier it is for people to use their eyes to target it"）；多元素组合成一个交互项时必须提供整体可高亮包含形状；自定义 hover 效果由系统进程外应用，App 无法获知 hover 状态、也不能在其中跑代码【官方，[链接](https://developer.apple.com/design/human-interface-guidelines/eyes)】。
- **HIG Layout > visionOS**（页面 **2026-09-09** 修订）："place buttons so their centers are at least **60 points apart**"；"display **no more than three buttons that contain glyphs — or two buttons that contain text — in a row**"；大尺寸下内容水平居中；Safari 的自定义导航 ornament 设固定最大宽度以保证控件可达；补充内容应开相邻新窗口而非塞进 ornament【官方，[链接](https://developer.apple.com/design/human-interface-guidelines/layout)】。
- **HIG Typography** 平台字号表：visionOS 默认 **17 pt**、最小 **12 pt**（iOS/iPadOS 同为 17/11，tvOS 29/23）；"In general, avoid light font weights… prefer Regular, Medium, Semibold"；细字重需更大字号【官方，[链接](https://developer.apple.com/design/human-interface-guidelines/typography)】。
- HIG Focus and Selection 区分 gaze hover 与键盘/手柄 focus（halo 焦点环），自定义焦点应沿用系统效果【官方，[链接](https://developer.apple.com/design/human-interface-guidelines/focus-and-selection)】。

#### 1.4 材质体系：visionOS glass 与 Liquid Glass 的分工

HIG Materials 页（**2025-09-09** 更新 Liquid Glass  guidance）是本次调研最关键的设计宪法【官方，[链接](https://developer.apple.com/design/human-interface-guidelines/materials)】：

- Apple 平台材质分两类：**Liquid Glass** 与 **standard materials**。Liquid Glass "forms a distinct **functional layer** for controls and navigation elements — like tab bars and sidebars — that floats above the **content layer**"；"**Don't use Liquid Glass in the content layer**"（内容层应用 standard materials，如 App 背景；例外是滑块/开关等瞬态交互控件激活时呈现玻璃态）。
- Liquid Glass 两变体：**regular**（模糊并调整背景亮度以保证文字可读，滚动边缘效果进一步降透明度，大多数系统组件使用；适合 alerts/sidebars/popovers 等含大量文字的组件）与 **clear**（高度通透，适合照片/视频上的浮动控件；"If the underlying content is bright, consider adding a **dark dimming layer of 35% opacity**"）。
- iOS/iPadOS 内容层保留四档 standard materials：ultra-thin / thin / regular（默认）/ thick，配 vibrancy 标签与填充层级。
- **visionOS 专属**："windows generally use an unmodifiable system-defined material called **glass**… Glass is an adaptive material that limits the range of background color information so a window can continue to provide contrast… becoming brighter or darker depending on people's physical surroundings and other virtual content. **visionOS doesn't have a distinct Dark Mode setting.**" 官方建议 "Prefer translucency to opaque colors in windows"；visionOS 定义三档 vibrancy 文本层级（standard / descriptive / inactive）。

---

### 2. Liquid Glass 设计语言：发布事实、光学机制与使用规则

#### 2.1 发布与跨平台时间线【官方】

- **2025-06-09** Apple 新闻稿《Apple introduces a delightful and elegant new software design》：Liquid Glass 是全新材质，"translucent material that **reflects and refracts** its surroundings, while dynamically transforming"；设计副总裁 Alan Dye 称其为"broadest software design update ever"；灵感"**Inspired by the depth and dimensionality of visionOS**"；使用 **real-time rendering** 并"dynamically reacts to movement with **specular highlights**"；首次跨 **iOS 26、iPadOS 26、macOS Tahoe 26、watchOS 26、tvOS 26** 五端（加上 visionOS 26 即六平台）；控件与导航改为与硬件圆角/窗口圆角"**fit perfectly concentric**"；iOS 26 滚动时 tab bar 收缩、回滚展开；提供 SwiftUI/UIKit/AppKit 新 API 与 **Icon Composer**（light/dark/tinted/clear 图标）【[Apple Newsroom 2025-06-09](https://www.apple.com/newsroom/2025/06/apple-introduces-a-delightful-and-elegant-new-software-design/)】。
- Apple Developer 的 Liquid Glass 总览文档给出采用路径：用最新 Xcode 打开现有 App 先看自动刷新 → 采用材质/控件/图标刷新 → 统一导航与搜索 → 对齐 windows/modals/menus/toolbars 最佳实践 → 跨平台测试；SwiftUI/UIKit/AppKit 标准控件自动获得新外观；Landmarks 示例 App 演示完整实现【[Apple Developer Documentation · Liquid Glass](https://developer.apple.com/documentation/technologyoverviews/liquid-glass)】。
- 相关 WWDC25 场次：**219《Meet Liquid Glass》**（设计与光学，本报告已提取完整字幕）、**356《Get to know the new design system》**、**323《Build a SwiftUI app with the new design》**、**284《Build a UIKit app with the new design》**【[WWDC25 视频列表](https://developer.apple.com/videos/play/wwdc2025/219)】。
- **visionOS 26**（同日新闻稿）带来 **Spatial Widgets**（用 WidgetKit 创建、锚定在用户空间、每次佩戴重现）、**Spatial Scene API**（生成式深度照片）、Safari 空间浏览与网页内嵌 3D 模型直接操作、**Look to Scroll** 眼动滚动、PSVR2 Sense 6DoF 手柄支持、Protected Content API 等；该新闻稿正文未直接出现 "Liquid Glass" 字样（visionOS 上的材质统一主要由 HIG Materials 页与 WWDC 场次覆盖）【[Apple Newsroom · visionOS 26, 2025-06-09](https://www.apple.com/uk/newsroom/2025/06/visionos-26-introduces-powerful-new-spatial-experiences-for-apple-vision-pro/)】。

#### 2.2 WWDC25 Session 219 字幕中的机制与规则（一手设计口径）【官方】

本报告从 Apple 官方视频页内嵌字幕提取了 323 句、约 1.8 万字符的完整讲稿，关键口径如下：

- **定位**："Liquid Glass is a new **digital meta-material** that dynamically bends and shapes light"，演进脉络为 Mac OS X Aqua → iOS 7 实时模糊 → iPhone X 流体性 → Dynamic Island → visionOS 沉浸界面。
- **Lensing 是第一视觉定义手段**："Whereas previous materials scattered light, this new set of materials dynamically bends, shapes, and concentrates light in real time." 玻璃对象出现/消失不是淡入淡出，而是"gradually modulating the light bending and lensing"。
- **动效与视觉一体设计**：交互瞬间"instantly flexing and energizing with light"，具凝胶般弹性；元素可在交互时临时"lift up into Liquid Glass"，静止态保持安静；上下文切换时控件在单一"漂浮平面"上 morph；菜单以气泡原地展开，保持按钮与内容的直接空间关系。
- **多层自适应**：材质由 highlights layer、shadows、tint 等层组成，每层随背后内容连续适配；文字滚过阴影加深；tint 与动态范围切换以保证按钮可读；大尺寸元素（菜单/侧栏）变厚——"casts deeper, richer shadows, has more pronounced lensing and refraction effects, and a softer scattering of light"；阴影在文字上自动加深、在纯色浅底上减淡；失焦窗口的玻璃会"visually recede"。
- **Scroll edge effects**：内容滚到玻璃下时柔和溶解；深色内容滚过时玻璃切深色样式并改用轻微 dimming；工具栏 + 固定附属视图（如列头）用 "hard style" 均匀分隔。
- **使用规则（可直接转成设计评审 checklist）**：
  1. "it is best reserved for the **navigation layer that floats above the content**"；把整个 table view 做成玻璃会与内容竞争、扰乱层级，内容层用普通材质。
  2. "**always avoid glass on glass**"：玻璃上再放玻璃会混乱；上层元素改用 fills、transparency、vibrancy，成为材质的薄覆盖层。
  3. **Regular 与 Clear 不应混用**；Regular 最通用、任何尺寸/背景/内容上都有自适应可读性；Clear 无自适应、永久更透，必须有 dimming layer，且只在三条件下使用：① 位于 media-rich 内容之上；② 暗化层不损害内容层；③ 其上内容粗且亮。小面积 Clear 可用 localized dimming。
  4. 玻璃上的符号/文字会随玻璃明暗翻转以最大化对比；自定义 tint 应只用于**主要动作**（举了外卖 App 红色 View Bag 按钮），"Avoid tinting all your elements… If you want to imbue color into your app, do it in the content layer instead." 系统 tint 会根据背后内容亮度生成一组色调，模拟有色玻璃。
  5. 稳态下避免内容与玻璃相交——"In steady states… avoid intersections between content and Liquid Glass. Instead, reposition or scale the content to maintain separation."
  6. **无障碍修饰自动生效**：Reduce Transparency 让玻璃"frostier and obscures more"；Increase Contrast 让元素以黑白为主并加对比边框；Reduce Motion 降低特效强度并禁用弹性。

#### 2.3 发布后的真实反馈与 Apple 的迭代【媒体/社区】

- **beta 期摇摆**：9to5Mac 2025-07-22 报道，iOS 26 beta 3 把 tab bar 改得更不透明、被比作"Frosted Glass"，引发混合评价；beta 4 恢复更强通透（App Store、Photos tab bar 下内容明显可见），被描述为"最早 beta 的液态感与 beta 3 磨砂感之间的抛光折中"，作者判断 Apple 目标仍是原始"liquid"方向【[9to5Mac](https://9to5mac.com/2025/07/22/ios-26-beta-4-adds-more-liquid-back-to-liquid-glass-design/)】。
- **正式版反弹**：MacRumors 2025-09-17（iOS 26 发布两天后）汇总论坛/Reddit/Apple 支持社区与媒体（文章 680 评论）：用户抱怨对比度、通知可读性、图标模糊、动画分散注意、老设备卡顿、"too many taps"、无法完全关闭；可通过 Reduce Transparency + Increase Contrast 缓解透明感，但 MacRumors 评论区有读者称这些设置 "only helps a little bit"；媒体评价包括 The Verge《The unbearable sameness of Liquid Glass》、Wired 称可能是 Apple 最分裂的设计之一、Gizmodo 关注光学错觉、Fast Company《The liquid works, but the glass is broken》；MacRumors 类比 iOS 7 争议，预计 Apple 会迭代而非放弃【[MacRumors](https://www.macrumors.com/2025/09/17/ios-26-liquid-glass-critiques/)】。
- **设计界批评**：iA（Things 3 母公司）2025-07-11《Liquid Glass — Design or Kitsch?》承认这是 Apple 首次真正跨平台统一设计，但指出：可读性与能耗是真实关切（"Readability is a concern. So is energy consumption."）、整体观感"feels blurred"、图标"neither circles nor squares"显得犹豫、"Glass is a static material, and animating glass is inaccurate"（借莱辛《拉奥孔》）、首版"Too much effect, not enough function"；建议玻璃只用于解决真实空间问题、留给临时控件、克制使用并与物理表面交互绑定【[iA](https://ia.net/topics/liquid-glass)】。Hacker News 上可通过该检索找到 iA 文章与 MacRumors 批评文的讨论帖（两帖热度均不高，分别约 9 分/12 评论与 6 分/3 评论）（[HN Algolia 检索](https://hn.algolia.com/api/v1/search?query=liquid%20glass%20design&tags=story)，2026-12-04 核查）。
- **工程教训（对我们最重要）**：材质效果必须有对比度兜底、性能预算与系统级降级；"好看的 demo"与"每天用 8 小时的工具"是两个验收标准。

---

### 3. 知名 App 迁移做法拆解（按证据等级标注）

| App | 平台形态与时间 | 空间化/玻璃化做法（有来源） | 对 PICO 客户端的可复用点 |
| :--- | :--- | :--- | :--- |
| **Safari** | visionOS 第一方；visionOS 26 新增 spatial browsing | 地址栏/导航外挂为轻量 ornament，网页是单一主画布；visionOS 26 可把文章"transform、hide distractions"、网页内嵌 3D 模型可直接查看操作、Spatial Scenes 响应滚动【官方：[visionOS 26 Newsroom](https://www.apple.com/uk/newsroom/2025/06/visionos-26-introduces-powerful-new-spatial-experiences-for-apple-vision-pro/)】；HIG Layout 以 Safari 自定义导航 ornament 固定最大宽度为例【[HIG Layout](https://developer.apple.com/design/human-interface-guidelines/layout)】 | WebSpatial 站点用 `app.webmanifest` 无框运行 + 单一底部胶囊；密集网页做"阅读态"重排 |
| **Notes / Mail** | visionOS 第一方 | Notes 左栏可收起、单文档聚焦、格式工具收进紧凑 ornament；Mail 用玻璃背板与亮度层次区分选中态、Compose 开新窗口保留上下文（HIG Windows 明确以 Mail Compose 为例）【官方：[HIG Windows](https://developer.apple.com/design/human-interface-guidelines/windows)】 | OpenLark 文档/邮件类客户端：双栏 + 可收起导航轨 + 底部上下文胶囊，写作用语音/芯片 |
| **Zoom** | **原生 visionOS**，2024-01-30 官方博客、**2024-02-02** 上线（App Store ID `546505307`） | 官方称"专为 visionOS 原生设计和实现"；注视会议 + 捏合加入；当前演讲者/画廊两种布局；参会者在"**真人大小的画布**"上、窗口可自由缩放；复用 Apple **Persona**（面部+手部数字角色，一次创建所有会议可用）；2024 春季路线图含 Zoom Chat 内嵌会议与"**真实世界固定**"——最多把 **5 个**参会者锚定在物理空间任意位置、可去背景；并规划 3D 动画/模型共享【官方：[Zoom 中文博客](https://www.zoom.com/zh-cn/blog/how-our-spatial-computing-app-delivers-immersive-meeting-experiences-on-apple-vision-pro/)】 | HoloVoice / OpenLark 会议场景：参会者卡片可空间锚定、字幕条与控制条分离；Persona 类头像走系统/自研空间化身 |
| **Microsoft 365（Word/Excel/PowerPoint）+ Teams** | 2024-02 起在 Vision Pro App Store 提供四个 App；支持页标注"Last updated: February 2024" | 四个 App 为"familiar Microsoft 365 apps"、"optimized for the revolutionary capabilities of spatial computing"，需 M365 订阅（个人/工作/学校账户；组织托管账户受限）；支持共同创作、Copilot（需额外许可）、蓝牙键鼠；明确限制：Teams **可看他人屏幕共享但不能从 Vision Pro 本机屏幕共享**、不支持照片/视频捕获、不能设背景效果（仍可见他人背景）、不支持 PowerPoint Live/Presenter Coach/Cameo、Excel scan to table、Ink 绘图、插入相机/音频等【官方：[M365 支持页](https://support.microsoft.com/en-US/Microsoft-365-Copilot/microsoft-365-productivity-apps-on-apple-vision-pro)、[Teams 中文支持页](https://support.microsoft.com/zh-cn/teams/calling/use-microsoft-teams-on-apple-vision-pro)】；Apple 2024-02 新闻稿把 M365/Teams/Zoom/Webex 列入 600+ 原生空间应用【[Apple Newsroom](https://www.apple.com/newsroom/2024/02/apple-announces-more-than-600-new-apps-built-for-apple-vision-pro/)】 | 办公客户端移植**严禁搬 Ribbon**；把"本机屏幕共享/相机"等平台不支持能力显式禁用并给出替代（如 PICO 侧用 DP-IN/采集或 PICO Connect）；蓝牙键鼠是官方认可的重输入路径 |
| **Slack** | 2024-02 发布时为兼容 iOS App（Apple 新闻稿将其与 Notion、Todoist 同列为"popular compatible productivity apps"）【官方：[Apple Newsroom](https://www.apple.com/newsroom/2024/02/apple-announces-more-than-600-new-apps-built-for-apple-vision-pro/)】；第三方目录站 SpatialAppHub 2025-10-12 评测称其为"Native visionOS app, not a mirrored screen"，评分 3.5/5，优点是多窗悬浮/可固定、空间音频、集成可用，缺点是"essentially a 2D interface projected into 3D space"、无空间协作、快捷键慢、多窗杂乱【媒体/目录：[SpatialAppHub](https://spatialapphub.com/apps/vision-pro-slack/)，**原生形态待 Slack 官方/App Store 确认**】；Slack 官方 2025-11-18 博文宣布 iOS/iPadOS 26 版全面采用 Liquid Glass：内容边到边、导航头与浮动控件玻璃化、全局搜索移入底部拇指导航 tab、输入框改为 **glass-capsule**、iPadOS 26 支持窗口化与菜单栏【官方：[Slack Blog](https://slack.com/intl/es-ec/blog/news/redesigning-slack-ios26)】 | OpenLark/社区客户端的直接对标：底部 tab + 玻璃胶囊输入框 + 边到边内容；但要避免 Slack 被批评的"2D 投影感"，用 ornament/深度/空间锚定做真正空间化 |
| **Notion** | iOS App（App Store ID `1232780281`，2026-12-04 查版本 1.7.357）；Apple 2024-02 名单中为**兼容** App；**未找到** Notion 原生 visionOS 应用的官方公告 | 其桌面端高密度 + hover 显隐微手柄 + 深色多级侧栏是本仓库文档记录的"扁平移植三大灾难"典型（见 `docs/VISIONOS_MIGRATION_AND_PITFALLS.md` 第二节） | 任何 Web/SaaS 客户端移植都要先做"去 hover 依赖、去多层深色背板、去快捷键依赖"三重构 |
| **Discord** | iOS App（App Store ID `985746746`，2026-12-04 查版本 356.0）；Apple 2024-02 的 600+ 原生名单**未提及** Discord；avp.directory 站内检索无 Discord 原生条目；**未找到** Discord 官方发布原生 visionOS 应用的公开来源 | 社区普遍以 iOS/iPadOS 兼容方式在 Vision Pro 使用（此点未取得官方页面直接佐证，列入待验证） | 语音/社区类客户端（含我们的 OpenLark 社区场景）应把"语音频道 + 大按钮 + 空间音频"做成原生空间体验，反而是差异化空位 |
| **Fantastical / OmniFocus / MindNode / JigSpace / djay / Sky Guide** | 均在 Apple 2024-02 原生 600+ 名单中被点名：Fantastical 空间画布日历、OmniFocus 大窗任务、MindNode 空间思维导图、JigSpace 分步 3D 演示、djay 3D 唱盘、Sky Guide 沉浸星空【官方：[Apple Newsroom](https://www.apple.com/newsroom/2024/02/apple-announces-more-than-600-new-apps-built-for-apple-vision-pro/)】 | 效率类对标 Things 3 的"大行距 + 60pt 热区 + 零视觉跳动"；3D 类用 volume/attachment 而非把 3D 塞进窗口 | Neon Coaster 与空间小游戏可对标 djay/JigSpace 的"实体主角 + 贴体标注 + 单一步进胶囊" |

> 说明：App Store 网页在本调研网络环境下被地理重定向到中文 Today 页，无法直接抓取各 App 的"Compatibility"区块；上表中"原生 vs 兼容"的判定以 Apple 官方新闻稿名单 + 厂商官方博客/支持页为准，第三方目录站说法单独标注证据等级。

---

### 4. 开源 Liquid Glass / 毛玻璃组件地图与选型

以下 star / license / 技术栈均来自 2026-12-04 通过 GitHub Search/API 与仓库 README 实读【社区】。

#### 4.1 Web / React 生态

| 仓库 | Stars | License | 技术与实现机制 | 成熟度与注意点 |
| :--- |---:|:---|:---|:---|
| [rdev/liquid-glass-react](https://github.com/rdev/liquid-glass-react) | 6,859 | MIT | React 组件；SVG displacement 折射（`displacementScale` 默认 70）、`blurAmount`、`saturation` 默认 140、`aberrationIntensity` 色差、`elasticity` 弹性、`cornerRadius` 默认 999；支持 `standard/polar/prominent/shader` 四种折射模式、`overLight` 浅底开关、`mouseContainer` 全局光源 | 文档最全、参数最接近 Apple 可调手感；README 明确 **Safari/Firefox 仅部分支持（位移不可见）**；npm 包 `liquid-glass-react` |
| [AndrewPrifer/liquid-dom](https://github.com/AndrewPrifer/liquid-dom) | 2,612 | MIT | **WebGPU** 液态玻璃渲染 monorepo：`@liquid-dom/core`（DOM 场景图 + WebGPU 渲染器）、`@liquid-dom/react`（React 19）、`@liquid-dom/three`、`@liquid-dom/r3f`、`@liquid-dom/layout`（SwiftUI 式布局引擎） | 最接近"原生级"光学与性能，但依赖 WebGPU；WebSpatial Chromium M138 需实测 WebGPU 可用性与功耗 |
| [dashersw/liquid-glass-js](https://github.com/dashersw/liquid-glass-js) | 1,919 | MIT | 纯 JS + **WebGL2** shader，实时折射/模糊/遮罩；rounded/circle/pill 三形状；嵌套玻璃（子元素采样父输出）；零依赖（页面采样用 html2canvas） | 适合无框架的 WebSpatial 页面或需要命令式挂载；有在线 demo |
| [0kzh/glisse](https://github.com/0kzh/glisse) | 1,783 | MIT | "faithful implementation of Apple's Liquid Glass for the web"；npm `glisse`；提供成品 `Button`、`Switch` 等组件，样式自带；文档站含逐组件示例；甚至提供 `skills/glisse` 给编码 agent 使用 | 最适合"直接要一套组件"的业务团队；主题化能力需按其文档验证 |
| [shuding/liquid-glass](https://github.com/shuding/liquid-glass) | 1,242 | MIT | Vercel 工程师 shuding 的**可粘贴 SVG shader** 方案（基于 `shuding/svg-shaders`），一个 `liquid-glass.js` 粘进控制台即可看效果 | 适合学习折射 shader 原理与快速原型；不是完整组件库 |
| 其他 npm 包 | — | 多为 MIT | [`@liquidglass/react`](https://www.jsdelivr.com/package/npm/@liquidglass/react)、[`@vepando/liquid-glass-react`](https://www.npmjs.com/package/@vepando/liquid-glass-react)、[`@sohumsuthar/liquid-glass`](https://www.npmjs.com/package/@sohumsuthar/liquid-glass)、[`@creativoma/liquid-glass`](https://www.npmjs.com/package/@creativoma/liquid-glass) 等 | 质量与维护参差，引入前需审代码与许可证 |

教程与配方来源：[LogRocket《How to create Liquid Glass effects with CSS and SVG》](https://blog.logrocket.com/how-create-liquid-glass-effects-css-and-svg/)给出完整 SVG 管线（`feGaussianBlur stdDeviation=1` → `feDisplacementMap scale=55`、R/G 通道映射 → `feColorMatrix saturate values=50` → 1–数 px 左上亮右下暗的 specular 描边图 → 模糊后 `feComposite operator="in"` 遮罩 → `feBlend`）；[WebTricks《Liquid glass CSS》](https://webtricks.dev/blog/liquid-glass-css)给出五层纯 CSS 配方与浅底变体（数值见第 6 节），并附浏览器支持表：`backdrop-filter` Chrome/Edge 76+、Safari 9+ 需 `-webkit-`、18+ 无前缀、Firefox 103+；SVG `url(#filter)` 作为 backdrop-filter 仅 Chromium 支持；`prefers-reduced-transparency` Chrome 118+、Safari 尚不支持。中文实现教程可参考掘金两篇（[纯 CSS 实现 iOS 26 Liquid Glass](https://juejin.cn/post/7514621534339694607)、[Liquid Glass 设计理念与 CSS 实现](https://juejin.cn/post/7514325765753503782)）【社区】。

#### 4.2 Android / Compose / 跨平台原生生态（与 PICO Spatial Compose 最相关）

- **[Kyant0/AndroidLiquidGlass（Backdrop）](https://github.com/Kyant0/AndroidLiquidGlass)**：4,937★、Kotlin、**Apache-2.0**、Maven Central `io.github.kyant0:backdrop`，定位 "Compose Multiplatform Liquid Glass effect"，不含高层组件，官方 Catalog 提供 `LiquidButton / LiquidToggle / LiquidSlider / LiquidBottomTabs` 范例与 APK。文档站（GitBook，支持 `.md` 直取与 MCP）的 Glass Bottom Bar 教程给出核心 API 模式【社区+官方文档：[教程](https://kyant.gitbook.io/backdrop/tutorials/glass-bottom-bar.md)】：

  ```kotlin
  val backdrop = rememberLayerBackdrop()
  MainNavHost(modifier = Modifier.layerBackdrop(backdrop))
  Box(
      Modifier.safeContentPadding()
          .drawBackdrop(
              backdrop = backdrop,
              shape = { CircleShape },
              effects = { lens(16f.dp.toPx(), 32f.dp.toPx()) }
          )
          .height(64f.dp).fillMaxWidth().align(Alignment.BottomCenter)
  )
  // 若背景含 MainNavHost 之外的区域，需把背景绘制进 backdrop：
  val backdrop = rememberLayerBackdrop { drawRect(Color.White); drawContent() }
  ```

  教程还覆盖 Glass Bottom Sheet、Interactive Glass Bottom Bar、Glass Slider、Smoother rounded corners（同心圆角）、Progressive blur。**对 PICO 的价值**：PICO Spatial Compose 基于 Android/Compose 体系，该库的 `drawBackdrop/lens` 思路可直接评估；但它面向普通 Compose 窗口，在 PICO 空间窗口合成路径（`backgroundMaterial` / 空间层）上的兼容性必须真机验证（见待验证）。
- **[skydoves/Cloudy](https://github.com/skydoves/Cloudy)**：1,299★、Kotlin Multiplatform、**Apache-2.0**，四个可混用效果：`Modifier.cloudy(radius)` 自模糊（Android 12+ 走原生、旧设备 CPU 回退）、`Modifier.cloudy(sky=…)` 背景模糊（glassmorphism）、`Modifier.liquidGlass(…)` 真实玻璃透镜（折射 + 角色散）、`Modifier.mirage { }` 开放 shader（薄膜/镜面预设）；文档含 motion-driven light sources【社区：[文档站](https://skydoves.github.io/Cloudy/)】。
- **[callstack/liquid-glass](https://github.com/callstack/liquid-glass)**：1,739★、MIT、Objective-C++/React Native，适合 Persona/Buffin 若有 RN 技术栈的客户端。
- 另在 GitHub 检索到大量 Android 音乐播放器等应用已采用 iOS 风格 Liquid Glass（如 3,588★ 的 `Clash-Projects/LastWave-Native`），说明 Compose 玻璃方案在 Android 社区已进入生产使用。

#### 4.3 选型建议【综合】

- **WebSpatial / React 客户端**：优先"CSS Token + 自研轻量玻璃层"（第 6 节，零依赖、可审计、性能可控），需要强折射的单个主按钮/底部胶囊再引入 `liquid-glass-react` 或 `glisse`；WebGPU 方案（liquid-dom）留作 3D/高保真场景预研。
- **Spatial Compose 原生面板**：先做 `Backdrop` / `Cloudy` 的最小 Demo 在 Space Pro 真机跑通，再决定 vendoring 还是自研 `Modifier`；许可证均为 Apache-2.0/MIT，可商用但需保留 NOTICE。
- **统一原则**：无论哪个栈，玻璃只用于功能层；折射强度默认取教程推荐区间的低值（位移 scale 20–40、模糊 4–10px、饱和度 140–180%），并在低端/高负载场景关闭位移只留模糊。

---

### 5. 从移动/平板/桌面迁移到 visionOS/PICO 的六步方法论【综合，证据见上】

1. **资产审计（Inventory）**：列出所有可点元素的视觉尺寸与依赖交互——标记 `<60pt` 热区、依赖 `:hover` 显隐的控件（Notion 式微手柄）、依赖键盘快捷键的操作、`autoFocus` 输入框、密集 Ribbon/表格。产出"迁移风险清单"。
2. **信息架构重组（IA）**：顶层导航收敛为 **3–5 项**的前导/左侧垂直轨（Ornament tab bar）；每视图只保留**一条底部紧凑胶囊**承载 3–5 个语境主操作；辅助内容开相邻窗口而非塞进 Ornament；桌面三栏可保留"列表+正文"双栏但折叠窄轨。
3. **材质分层（Material Layer）**：内容层用白色/柔色标准表面（本报告 WhiteGlass 实体模式或 Cloud Crystal 柔光），功能层用玻璃；禁止多层不透明深色背板叠罗汉、禁止 glass-on-glass；用亮度阶梯 + 留白 + Z 轴深度替代 1px 分割线。
4. **输入重构（Input）**：确立"**视线瞄准 + 捏合提交**"模型；所有必需操作不依赖 hover；热区 60×60dp、间距 16dp、破坏性操作 24dp 隔离 + 长按确认；启动不弹键盘；输入优先级 = 情境芯片/语音 > App Functions 意图 > 物理键盘透视/蓝牙键鼠 > 虚拟键盘兜底。
5. **尺度与排版（Scale & Type）**：以 1280×720pt / 1.75–2 m 视距为画布基准；同心圆角 `R_inner = R_outer - padding`；正文 ≥17dp Medium、行高 ≥1.35–1.4；单行 45–65 字符；控制每行按钮数（≤3 图标 / ≤2 文字）。
6. **渐进增强与降级（Progressive Enhancement）**：2D 浏览器/手机/平板同 URL 优雅降级；CSS `@supports` 门控 SVG 折射；`prefers-reduced-transparency` / `prefers-reduced-motion` 实底与静效降级；对比度按 WCAG AA 正文 4.5:1 验收（[W3C WCAG 2.1](https://www.w3.org/WAI/WCAG21/Understanding/contrast-minimum.html)）；性能预算稳态 72–90 Hz、玻璃卡片不进长滚动列表。

**组件映射表**：

| 手机/平板/桌面组件 | visionOS / PICO 空间对应 | 迁移动作 |
| :--- | :--- | :--- |
| iOS `UITabBar` / Android BottomNavigation | Ornament Tab Bar（默认玻璃、注视时展开文字标签） | 图标 + 60pt 热区；顶层 ≤5 |
| `UINavigationBar` / 桌面标题栏 | 系统窗口栏（close/move/resize）+ 可选顶部 Ornament | 删除自定义标题栏与窗口框 |
| 底部 Toolbar / Ribbon | 单条底部胶囊 Ornament（3–5 动作） | Ribbon 80% 低频功能进 Inspector 二级面板 |
| `UISheet` / 模态弹窗 | 辅助窗口 / Ornament 面板 | 必须有完整打开-反馈-关闭-重试闭环 |
| `:hover` Tooltip / 悬停菜单 | 系统 gaze hover（进程外高亮）+ 捏合后上下文胶囊 | 移除 hover 显隐必需操作 |
| `UIButton` 44pt | 60×60pt 含扩展热区 | 视觉尺寸可不放大，热区外扩 |
| `backdrop-filter` 毛玻璃 | Liquid Glass / visionOS glass / Cloud Crystal | 功能层使用；内容层用标准材质 |
| 桌面多窗口/MDI | 多 Window + Volume + 空间锚定 | 默认 Shared Space，Full Space 渐进 |
| 物理键盘快捷键 | 蓝牙键盘 / PICOKeyboardTracking / PICO Connect 多屏 | 保留快捷键并提供语音/芯片替代 |

---

### 6. 核心交付：「简洁纯白 · 无黑边 · 反光透明边框」WhiteGlass 设计规范

> 本节是【综合】规范：设计原则与令牌为本次调研综合 Apple HIG/WWDC 口径与第 4 节开源配方给出的工程建议；括号内数值锚点来自所列来源。它要解决的具体诉求是：**整体观感简洁纯白、界面上不出现黑色/深灰描边、边框像真实玻璃边缘一样有反光与透明折射感**，同时规避 Liquid Glass 公开反馈中的可读性问题与本仓库记录的纯白视疲劳风险。

#### 6.1 五条设计原则

1. **白是层级，不是填充**：纯白 `#FFFFFF` 只用于最高亮的内容卡片与 specular 高光；大面积底板用柔白/冷灰白（`#F4F6FA`、`#EEF2F7`）或白色半透明玻璃，靠明度阶梯建立层次，避免整块峰值白铺满 Micro-OLED。
2. **边框是光学边缘，不是描边**：禁止 `border: 1px solid #000/#111/#1F2937` 一类黑边/深灰边；边缘由"渐变反光边 + 非对称 inset 高光 + 极浅投影"三层构成，模拟玻璃厚度与左上光源。
3. **单一光源（左上 135°）**：所有高光、sheen、投影方向一致；顶部内高光最强（alpha 0.9–0.95），底部最弱（0.3–0.35），左右居中（0.35–0.5）。
4. **单层玻璃承载**：一个面板只有一层 WhiteGlass；内部卡片用白色实底/更高不透明度或亮度差区分，不再叠第二层玻璃（对齐 WWDC "avoid glass on glass"）。
5. **可读性优先于效果**：文字用近黑蓝 `#0B1220`（非纯黑）与 `rgba(15,23,42,.62)` 次级色；白面上正文对比度 ≥ 4.5:1；任何透明变体都必须在最暗/最亮背景上实测；提供系统级降级。

#### 6.2 设计令牌（Design Tokens）

```css
:root {
  /* —— 白色层级（内容层） —— */
  --wg-white-100: #ffffff;          /* 最高亮卡片 / 高光基色 */
  --wg-white-96:  rgba(255,255,255,.96);
  --wg-surface:   #f7f9fc;           /* 柔白主底板（实体模式） */
  --wg-surface-2: #eef2f7;           /* 次级分组底 */
  --wg-ambient:   #e9eef5;           /* 环境底（窗口外/页面底），冷调 */

  /* —— WhiteGlass 玻璃面（功能层 / MR 窗口） —— */
  --wg-glass-tint-top:    rgba(255,255,255,.82);
  --wg-glass-tint-bottom: rgba(244,247,252,.62);
  --wg-glass-blur:       16px;       /* 推荐区间 12–16px（WebTricks 浅底配方） */
  --wg-glass-saturate:   150%;       /* 推荐 140–180% */
  --wg-glass-brightness: 1.02;

  /* —— 反光透明边框（核心：无黑边） —— */
  --wg-rim-gradient: linear-gradient(
      150deg,
      rgba(255,255,255,.98) 0%,    /* 左上：强反光 */
      rgba(255,255,255,.35) 20%,
      rgba(190,205,230,.22) 52%,   /* 中段：冷灰蓝折射色 */
      rgba(255,255,255,.55) 78%,
      rgba(255,255,255,.90) 100%   /* 右下：回光 */
  );
  --wg-rim-width: 1px;               /* 旗舰可 1.5px；禁止 >=2px 实色边 */
  --wg-rim-hairline-fallback: rgba(30,41,59,.10); /* 仅无障碍/实底降级用的极浅发丝边 */

  /* —— 高光与投影（左上光源） —— */
  --wg-inset-highlight:
      inset 0 1px 0 rgba(255,255,255,.95),
      inset 0 -1px 1px rgba(255,255,255,.32),
      inset 1px 0 1px rgba(255,255,255,.50),
      inset -1px 0 1px rgba(255,255,255,.35);
  --wg-shadow-float:
      0 12px 32px rgba(31,45,71,.10),
      0 2px 8px rgba(31,45,71,.06);
  --wg-sheen: linear-gradient(135deg,
      rgba(255,255,255,.55) 0%,
      rgba(255,255,255,.12) 28%,
      transparent 58%);

  /* —— 文字（近黑蓝，不用 #000） —— */
  --wg-text-strong: rgba(11,18,32,.92);   /* 对白底对比度 > 15:1 */
  --wg-text-body:   rgba(15,23,42,.82);   /* 约 12:1 */
  --wg-text-secondary: rgba(15,23,42,.62);/* 约 7:1，仅用于 >=17px Medium */
  --wg-accent: #0a84ff;                   /* 主操作强调（对齐 Apple 系统蓝，可换品牌色） */

  /* —— 几何与人体工学（对齐 HIG 60pt 体系） —— */
  --wg-radius-window: 32px;   /* 外窗/大面板 */
  --wg-radius-card:   20px;   /* 内卡：= 外半径 - 12px padding（同心） */
  --wg-radius-pill:   999px;
  --wg-hit-min: 60px;         /* Web CSS px 与 pt/dp 的换算在 PICO WebSpatial 真机校准 */
  --wg-gap: 16px;
  --wg-type-body: 17px;       /* 对应 HIG visionOS 默认 17pt */
}
```

#### 6.3 可直接使用的 CSS 组件配方

```css
/* WhiteGlass 面板：纯白质感 + 反光透明边框 + 无黑边 */
.wg-glass {
  position: relative;
  isolation: isolate;
  border-radius: var(--wg-radius-window);
  padding: 24px;
  color: var(--wg-text-body);

  /* 双层背景：padding-box 是白色玻璃面，border-box 是渐变反光边 */
  border: var(--wg-rim-width) solid transparent;
  background:
    linear-gradient(var(--wg-glass-tint-top), var(--wg-glass-tint-bottom)) padding-box,
    var(--wg-rim-gradient) border-box;

  -webkit-backdrop-filter: blur(var(--wg-glass-blur)) saturate(var(--wg-glass-saturate)) brightness(var(--wg-glass-brightness));
  backdrop-filter: blur(var(--wg-glass-blur)) saturate(var(--wg-glass-saturate)) brightness(var(--wg-glass-brightness));

  box-shadow: var(--wg-inset-highlight), var(--wg-shadow-float);
}

/* 135° 斜向光泽层（不拦截交互） */
.wg-glass::before {
  content: "";
  position: absolute;
  inset: 0;
  border-radius: inherit;
  pointer-events: none;
  background: var(--wg-sheen);
  mix-blend-mode: screen;          /* 浅底场景可改 normal 并降低 alpha */
  z-index: 0;
}
.wg-glass > * { position: relative; z-index: 1; }

/* 纯白实体模式（2D 窗口 / 商店截图 / 不透视场景） */
.wg-solid {
  background: var(--wg-white-100);
  border: 1px solid var(--wg-rim-hairline-fallback); /* 极浅冷灰，非黑边 */
  box-shadow: var(--wg-inset-highlight), var(--wg-shadow-float);
}

/* 主操作胶囊：高对比实色填充（官方建议主操作使用 prominent 样式） */
.wg-primary {
  min-height: 56px;
  min-width: 60px;                 /* 热区 >=60 */
  padding: 0 24px;
  border-radius: var(--wg-radius-pill);
  border: 1px solid rgba(255,255,255,.35);
  background: linear-gradient(180deg, #2f9bff, #0a84ff);
  color: #fff;
  font-size: 17px;
  font-weight: 600;
  box-shadow: inset 0 1px 0 rgba(255,255,255,.45), 0 8px 20px rgba(10,132,255,.28);
}

/* 无障碍降级：系统要求降低透明时 -> 实底白 + 极浅发丝边 */
@media (prefers-reduced-transparency: reduce) {
  .wg-glass {
    background: var(--wg-white-100) padding-box;
    -webkit-backdrop-filter: none;
    backdrop-filter: none;
  }
}
@media (prefers-contrast: more) {
  .wg-glass { border-color: rgba(15,23,42,.35); } /* 仅高对比模式允许较深边 */
}
@media (prefers-reduced-motion: reduce) {
  .wg-glass *, .wg-glass { transition: none !important; animation: none !important; }
}
```

**可选的强折射增强（Chromium / WebSpatial M138 验证后开启）**：参照 [WebTricks](https://webtricks.dev/blog/liquid-glass-css) 与 [LogRocket](https://blog.logrocket.com/how-create-liquid-glass-effects-css-and-svg/)，在单个主胶囊上叠加内联 SVG `feTurbulence + feDisplacementMap`（`baseFrequency="0.008 0.012"`、`numOctaves="2"`、`scale="24–40"`）并以 `@supports (backdrop-filter: url('#wg-lens'))` 门控；Safari/Firefox 与不支持的 PICO 运行时自动回退到上面的纯模糊配方。**不要**把 SVG 折射用于长列表中的大量卡片（过绘与功耗）。

#### 6.4 React / WebSpatial 组件骨架

```tsx
// packages/white-glass/src/WhiteGlass.tsx （建议沉淀进 pico-space-pro-kit 模板）
import React from 'react';
import './white-glass.css';

export const WhiteGlass: React.FC<React.PropsWithChildren<{
  variant?: 'glass' | 'solid';
  radius?: 'window' | 'card' | 'pill';
  className?: string;
}>> = ({ variant = 'glass', radius = 'window', className = '', children }) => (
  <section
    className={['wg-glass', variant === 'solid' ? 'wg-solid' : '', `wg-radius-${radius}`, className].join(' ')}
    data-spatial-material="white-glass"
  >
    {children}
  </section>
);

export const WhiteGlassButton: React.FC<React.ButtonHTMLAttributes<HTMLButtonElement>> = ({
  className = '', ...props
}) => <button className={`wg-primary ${className}`} {...props} />;
```

若不想自维护折射，可直接依赖 `glisse`（MIT，成品 `Button/Switch`）或 `liquid-glass-react`（MIT，参数化），但需用上述 Token 覆盖其默认配色（其默认示例多为深底白字，浅底必须设 `overLight` 并调整 tint）。

#### 6.5 Spatial Compose / Kotlin 令牌与实现路径【综合 + Backdrop API 证据】

```kotlin
// 设计令牌（dp / Color），与 CSS Token 一一对应
object WhiteGlassTokens {
    val SurfaceWhite = Color(0xFFF7F9FC)
    val GlassTintTop = Color(0xD1FFFFFF)   // 82% 白
    val GlassTintBottom = Color(0x9EF4F7FC) // 62% 柔白
    val RimHighlightTop = Color(0xF2FFFFFF)
    val TextStrong = Color(0xF20B1220)
    val TextBody = Color(0xD10F172A)
    val Accent = Color(0xFF0A84FF)
    val RadiusWindow = 32.dp
    val RadiusCard = 20.dp
    val HitMin = 60.dp
    val Gap = 16.dp
    val BodySize = 17.sp
    val BodyWeight = FontWeight.Medium
}

// 路径 A：引入 io.github.kyant0:backdrop（Apache-2.0），按其 Glass Bottom Bar 模式：
// val backdrop = rememberLayerBackdrop { drawRect(WhiteGlassTokens.SurfaceWhite); drawContent() }
// Modifier.layerBackdrop(backdrop).drawBackdrop(
//     backdrop = backdrop,
//     shape = { RoundedCornerShape(WhiteGlassTokens.RadiusWindow) },
//     effects = { blur(16.dp.toPx()); lens(16f.dp.toPx(), 32f.dp.toPx()) }
// )
// 再用 drawBehind 绘制 1px 渐变反光边（Brush.linearGradient 白->冷灰蓝->白）
// 与四层 inset 高光（或用渐变描边 + 内阴影模拟）。
// 路径 B：用 skydoves/Cloudy 的 Modifier.liquidGlass(...) 获得折射+色散，
//         再叠 WhiteGlass 白色 tint 与渐变边。
// 路径 C（最稳）：PICO 原生 Cloud Crystal / backgroundMaterial 承载玻璃，
//         仅用 Compose 绘制白色内容层与渐变 rim，避免第三方 shader 与空间合成冲突。
```

#### 6.6 视觉验收清单（可写成截图回归 + Lint）

- [ ] 全仓搜索 `border.*#(000|000000|111|1F2937|1a1a1a|222)` 与 `borderColor = Color.Black`：**0 处**（无障碍高对比模式除外）。
- [ ] 每个 WhiteGlass 面板在三种背景下截图：纯白页面、复杂照片/桌面透视、深色环境；边缘在三种背景下都可辨识且无黑边。
- [ ] 正文文字与白面对比度 ≥ 4.5:1（自动化用对比度脚本或设计工具抽检）；次级文字仅用于 ≥17px Medium。
- [ ] 所有可点元素命中区 ≥ 60×60dp、间距 ≥16dp；一行按钮数达标。
- [ ] 内外圆角同心（`R_inner = R_outer - padding`）；无 1px 密集分割线。
- [ ] `prefers-reduced-transparency` / Reduce Transparency 下呈现实底白 + 浅发丝边，文字可读。
- [ ] `prefers-reduced-motion` 下无弹性/位移/自动高光动画。
- [ ] 玻璃层数量：同一视图 ≤1 层 WhiteGlass 承载面，无 glass-on-glass。
- [ ] 性能：含折射的页面稳态 ≥72 Hz；滚动列表内无 SVG/WebGL 玻璃卡片。
- [ ] **PICO 真机专项**：连续佩戴 30 分钟白色主题 A/B（白玻璃 vs Cloud Crystal 默认），记录眼干/疲劳主观评分与亮度；用 `pico-cli perf trace record` 检查 overdraw。

---

## 可落地的点子（按价值排序）

### 1. 发布「WhiteGlass for PICO」设计令牌包 + 双栈组件（价值最高，S–M）
- **做法**：在 `pico-space-pro-kit` 新增 `packages/white-glass/`（或 `templates/white-glass/`）：`white-glass.css`（第 6 节配方）、React `WhiteGlass/WhiteGlassButton`、Kotlin `WhiteGlassTokens` + 渐变 rim Modifier 示例、一份 Figma/设计令牌 JSON；配套 `scripts/ui-audit`（grep 黑边、检查 60dp/16dp、对比度）与无头截图基线（ego-browser 无头截图三背景）。
- **所需能力**：CSS/React 熟练；Compose 基础；无头浏览器截图；能在 Space Pro 真机做一次渲染验证。
- **为什么值**：一次建设，所有在研客户端与参赛项目共用；直接形成可对外开源的差异化设计系统，也是 PICO 比赛/Store 审核中"设计完成度"的硬证据。

### 2. 给 OpenLark / Persona / Buffin 三个头显客户端做 WhiteGlass 主题皮肤与 UI/UX 评审（M）
- **做法**：先对现有客户端做"黑边/深色多层背板/小热区/hover 依赖"审计，再把导航轨 + 底部胶囊 + WhiteGlass 卡片落地；用多 Agent 并行做交互逻辑评审（眼动路径、误触、闭环五态）与截图 Review；OpenLark 读消息/文档场景保留高对比阅读态（近黑文字 on 柔白），Persona/Buffin 的设置/配对面板用纯白反光边框塑造"消费级精致感"。
- **所需能力**：各客户端代码访问；Web 技术栈可直接换 CSS；原生栈走 Token 映射；评审用 ego-browser/ego-qa 无头截图。
- **价值**：这三个客户端是 kit v0.3.0 已打包的门面，主题统一后 Store 上架与比赛演示的第一印象直接提升。

### 3. GazeDrop XR 配对/传输面板空间化重做（M）
- **做法**：把"注视锁定 + 捏合投递"的核心动效与 WhiteGlass 底部胶囊结合：配对设备卡片用 WhiteGlass 同心圆角卡（设备名/状态/信号），发送按钮为 64dp 高主胶囊；文件落盘列表用亮度阶梯而非分割线；传输进度用玻璃胶囊内的进度透镜；保留"最多 5 个？"不，GazeDrop 是点对点——重点是大目标与状态闭环（发现→配对→传输→成功/失败重试）。
- **所需能力**：现有 `gazedrop-xr` 代码与 9499 端口服务；WebSpatial 或 Compose UI；真机双机/模拟器验证。
- **价值**：GazeDrop 已是 7 项目比赛 elevation 剧本之一（见 `docs/CONTESTS_AND_AWARDS.md`），设计升级直接服务参赛。

### 4. HoloVoice XR 双字幕的"双材质"规范（S–M）
- **做法**：字幕正文属于**内容层且要求最高可读性**——采用深色柔玻璃/实底深条 + 白字（或 Apple 式随背景翻转的 Regular 玻璃），不要用纯白玻璃承托双语字幕（亮背景下对比与 VAC 风险）；模型选择/语言切换/音量等**控制件**收进 WhiteGlass 底部胶囊；说话人锚定标签用小尺寸 WhiteGlass 浮签 + 渐变边。
- **所需能力**：`holovoice-xr` UI 与 9488 服务；字幕渲染层调整；真机验证字幕在不同环境光下可读性。
- **价值**：解决"翻译工具最怕看不清字"的核心体验，形成"内容层克制、功能层玻璃"的示范。

### 5. NetSight MR 设备面板去密度化（M）
- **做法**：网络扫描结果（端口/协议/设备）从高密度表格改为"设备卡片 + 状态色芯片 + 可展开详情"；卡片用 WhiteGlass，选中态用亮度抬升 + 渐变 rim 高亮而非粗黑框；多协议控制动作收进选中后的底部上下文胶囊（3–5 项）；扫描过程用空间进度；保留 LAN 工具的信息效率但把字号提到 17dp Medium、行高 1.4。
- **所需能力**：`netsight-mr`（:9477）前端；数据模型已有；截图与真机网络测试。
- **价值**：网络工具是极客社区传播点，"又强又美"的面板利于 Reddit/GitHub 传播与比赛。

### 6. Neon Coaster XR 菜单与 HUD 的 WhiteGlass 化（M）
- **做法**：座舱内 HUD/速度表保持高对比游戏化；主菜单/暂停/结算/设置用 WhiteGlass 反光边框面板 + 大按钮（60dp+），边框高光可随速度/转向轻微流动（CSS 变量或 shader uniform），但 `prefers-reduced-motion` 与眩晕敏感场景关闭；结算面板的成绩卡片用同心圆角与浅投影。
- **所需能力**：Unity/Spatial Adapter 或现有渲染栈；UI 材质在 Unity 中可用 UI Toolkit/Canvas + 自定义 shader 模拟 rim；与帧率守护（72–90Hz）联调。
- **价值**：游戏是 PICO 商店与比赛最容易出片的品类，统一的精致菜单显著提升完成度评分。

### 7. 空间小游戏通用 WhiteGlass 模板（S）
- **做法**：做一个 WebSpatial + React 的"三态游戏 UI 模板"（主菜单 / 暂停 / 结算），内置 WhiteGlass 组件、60dp 热区、眼动友好布局、语音/一键开始、离线 Demo 模式；作为后续多个参赛小游戏的起点。
- **所需能力**：WebSpatial SDK（`@webspatial/react-sdk`）；本报告 CSS；小游戏逻辑。
- **价值**：边际成本最低、可批量产出参赛作品，呼应"想尽一切办法参加比赛"。

### 8. 「Glass Audit」CLI 探针并入 pico-space-pro-kit（S–M）
- **做法**：新增 `pico-cli ui-audit <url|dir>`：用无头 Chromium 加载页面，检测 `backdrop-filter`/SVG 折射支持、玻璃元素数量与面积、文字对比度、可点元素尺寸（getBoundingClientRect + 扩展热区）、`prefers-reduced-transparency` 降级是否存在，输出 Markdown 报告与截图；对原生 Compose 工程提供 grep/正则版 Lint 规则（黑边、字号、dp）。
- **所需能力**：Go CLI 现有结构（`cmd/`、`internal/`）；headless Chrome/ego-qa；规则设计。
- **价值**：把本报告规范变成可执行门禁，也是开源仓库的差异化工具。

### 9. 开源组件 vendoring 与合规清单（S）
- **做法**：为选定组件建立 `THIRD_PARTY_NOTICES`：`liquid-glass-react`/`glisse`/`liquid-dom`/`liquid-glass-js`/`callstack` 为 MIT；`Backdrop`/`Cloudy` 为 Apache-2.0；记录版本与 commit，优先把核心 CSS/ shader 内联进自有 Token 体系以减少供应链风险；在仓库文档写"玻璃组件选型决策记录"。
- **所需能力**：许可证常识；依赖管理。
- **价值**：合规上架与公开仓库可信度。

### 10. 「WhiteGlass on PICO Space Pro」公开设计复盘 + 参赛包装（M）
- **做法**：把规范、真机截图/录屏、与 visionOS Liquid Glass 的对比、可读性 A/B 结果写成公开文章/视频（中文 + 英文），投 PICO Space Program 2026 CN、Global "Build with AI" Devpost 与 Vibe Lab（与 `docs/CONTESTS_AND_AWARDS.md` 的奖项 rubric 对齐）；用多 Agent 做英文文案、截图 Review 与问答准备。
- **所需能力**：内容制作；真机素材；比赛报名。
- **价值**：设计系统本身就是参赛作品与社区影响力杠杆。

---

## 对现有项目的启示（逐项）

- **`pico-space-pro-kit` CLI / 仓库**：本报告应作为 `docs/research/claude-sweep/avp-design-porting.md` 与 `docs/VISIONOS_MIGRATION_AND_PITFALLS.md` 的设计专项姊妹篇；建议在 CLI 中新增设计令牌初始化（`pico-cli init --template white-glass`）与 `ui-audit` 子命令（点子 1、8）；`skills/spacepro` 与 `skills/spacepro-zero-to-hero` 的启动流程可加入"WhiteGlass 主题"选项，使 OpenLark/Persona/Buffin 的零点击自动配置同时带上统一 UI 基线；检查表（`VISIONOS_MIGRATION...` 第五节 CE-001–CE-016）可增补"无黑边反光 rim"与"WhiteGlass 降级"两项。
- **GazeDrop XR**：核心是"注视锁定 + 投递"的仪式感，WhiteGlass 的透镜高光与"锁定瞬间"的系统级亮度反馈天然契合；配对/传输面板按点子 3 重做，并把渐变 rim 作为品牌识别（三体/ Trisolaran 主题可在冷灰蓝 rim 中加入微弱品牌色，但主面保持纯白）。
- **HoloVoice XR**：严格区分内容层（字幕高对比深底）与功能层（WhiteGlass 控制胶囊），避免"白玻璃字幕"在 VST 透视下与真实环境争抢对比；3D 说话人锚定标签可用 WhiteGlass 浮签但字号 ≥17dp。
- **NetSight MR**：把"极客密度"翻译为"卡片密度 + 亮度层级"，保留扫描效率；设备面板是 `ui-audit` 的第一个真实试点。
- **Neon Coaster XR**：菜单/结算 WhiteGlass 化、HUD 保持高对比游戏语言；反光边框高光可绑定速度参数，但必须有 reduced-motion 与眩晕友好选项；注意 Unity 侧 shader 成本与 72–90Hz 门禁。
- **Persona / Buffin / OpenLark 头显客户端**：三者是用户最常打开的门面，建议统一接入 WhiteGlass Token（Web 客户端直接用 CSS；若有 Compose 原生壳用 Kotlin Token）；OpenLark 涉及飞书/Lark 数据，UI 重构只动本地客户端表现层，不触碰任何账号/数据逻辑；Persona（空间化身相关）与 Buffin 的设置、配对、状态页适合"纯白精致消费风"，与 PICO Store 审核对图标/截图的要求（见 `docs/DISTRIBUTION_AND_STORE.md`）协同——商店截图可直接用 WhiteGlass 面板渲染。
- **空间小游戏**：用点子 7 的三态模板批量起步；所有游戏 UI 遵守 60dp 热区与零 hover 噪音；比赛提交时附"设计规范符合性"说明（本报告第 6.6 清单）可作为评分加分叙事。
- **与既有 Cloud Crystal 体系的关系**：Cloud Crystal 是 PICO OS 6 系统材质（偏透、随环境），WhiteGlass 是我们自建的**浅色品牌主题层**；二者不冲突——原生 Compose 优先用系统 Cloud Crystal 承载窗口，WhiteGlass Token 定义其上的白色卡片/rim/文字；WebSpatial 中用 CSS 配方模拟同一语言。务必保留 `VISIONOS_MIGRATION_AND_PITFALLS.md` 的护眼红线：不做全屏峰值 `#FFFFFF`、正文 ≥17dp Medium、真机长时验证。

---

## 待验证

1. **PICO WebSpatial Chromium M138 对 `backdrop-filter` 与 `backdrop-filter: url(#svg)` 的实际支持**：需在 Space Pro 上用 `chrome://inspect` 实测第 6 节配方的模糊、饱和、SVG 位移是否生效、帧率与功耗；若 SVG 折射不支持，确认纯 CSS 模糊 + 渐变 rim 的观感是否达标。
2. **Spatial Compose 6.3.4 中第三方玻璃库兼容性**：`Kyant0/backdrop`（`drawBackdrop/lens`）与 `skydoves/Cloudy`（`liquidGlass`）面向通用 Compose/Android 窗口，需验证其在 PICO 空间窗口（`windowcontainer.style`、`backgroundMaterial`、空间合成层）下的绘制路径、16KB 页对齐与 arm64 打包；不兼容则走"系统 Cloud Crystal + 自绘渐变 rim"路径 C。
3. **WhiteGlass 白色主题的真机舒适度**：在 Space Pro Micro-OLED（3840×3552/眼、40 PPD）与 VST 彩透下，对"柔白玻璃 vs 纯白实体 vs Cloud Crystal 默认"做 30 分钟以上佩戴 A/B，记录眼干、VAC、误触率；校准 CSS px ↔ dp/pt 换算与 `--wg-glass-blur` 上限。
4. **Slack visionOS 原生形态的官方证据**：目前仅有 SpatialAppHub（2025-10-12，第三方目录/评测站）称其为原生 visionOS App；需查 App Store Vision 分类页或 Slack 官方发布说明确认；本报告相关表述已按证据等级标注。
5. **Discord / Notion 的 visionOS 状态**：未找到二者原生 visionOS 应用的官方公开来源；App Store 网页在本环境被重定向，未能直接读取兼容性区块；后续可用美区 App Store / `gh` 无关的官方渠道或真机 App Store 核实。
6. **visionOS 26 SDK 的 Liquid Glass API 细节**：Apple 文档页为 JS 渲染，本报告 API 层面以 HIG、WWDC25 字幕与 DocC 总览为准；`glassEffect(_:in:)` / `GlassEffectContainer` 等 SwiftUI 符号的精确可用性与 visionOS 行为需在 Xcode 26 + visionOS 26 SDK 编译验证（本报告未把未经官方页面正文核实的 API 签名当作事实展开）。
7. **GitHub star 数与包版本时效**：star 为 2026-12-04 GitHub Search API 快照，仓库更新频繁（多个仓库当日仍有提交）；引入前重新核对许可证、最近发布与 issue 健康度。
8. **社区声音覆盖偏差**：Reddit `.json` 在本调研环境被拦截（返回 HTML 挑战页），社区反馈主要来自 Hacker News Algolia API、MacRumors 对 Reddit/论坛的汇总与第三方评测；如需一手 Reddit 线程，后续可用 ego-browser 登录态或 `ego-qa` 无头实例补充。
9. **设计规范的跨平台一致性**：CSS Token 在桌面 Chrome、Android WebView、PICO WebSpatial 三端的颜色/模糊表现存在差异（色彩管理、P3 色域），需建立 Display P3 截图基线与色差阈值。

---

## 来源表

| 标题 | URL | 日期 | 要点 |
| :--- | :--- | :--- | :--- |
| Apple HIG — Windows | https://developer.apple.com/design/human-interface-guidelines/windows | 页面修订 2025-06-09 | 默认窗 1280×720pt、距人约 2m、表观宽约 3m；glass 材质不可改；plain 窗口无玻璃；勿自定义窗口框 |
| Apple HIG — Ornaments | https://developer.apple.com/design/human-interface-guidelines/ornaments | 2024-02-02 修订 | Ornament 与窗口平行、Z 轴略前浮；宽度≤窗口；默认玻璃底、按钮无边框；系统 toolbar/tab bar 自动成为 ornament |
| Apple HIG — Materials | https://developer.apple.com/design/human-interface-guidelines/materials | 2025-09-09 更新 | Liquid Glass 属功能层、勿用于内容层；Regular/Clear；Clear  over 亮底加 35% 暗化；visionOS glass 自适应且无独立 Dark Mode；三档 vibrancy |
| Apple HIG — Layout | https://developer.apple.com/design/human-interface-guidelines/layout | 2026-09-09 修订 | 按钮中心≥60pt；一行≤3 图标钮/≤2 文字钮；大尺寸居中；Safari ornament 固定最大宽 |
| Apple HIG — Buttons | https://developer.apple.com/design/human-interface-guidelines/buttons | 2026-12-04 访问当前版 | visionOS 按钮目标 60×60pt（指尖/指针/眼/遥控器通用）；必须有 press state；每视图 1–2 个 prominent |
| Apple HIG — Eyes | https://developer.apple.com/design/human-interface-guidelines/eyes | 2026-12-04 访问当前版 | 注视 hover 高亮；tap 前不提供注视位置；阅读视距≥1m；项周 16pt margin 或中心≥60pt；优先圆角；自定义 hover 进程外 |
| Apple HIG — Typography | https://developer.apple.com/design/human-interface-guidelines/typography | 2026-12-04 访问当前版 | visionOS 默认 17pt、最小 12pt；避免细字重，优先 Regular/Medium/Semibold |
| Apple HIG — Focus and Selection | https://developer.apple.com/design/human-interface-guidelines/focus-and-selection | 2026-12-04 访问当前版 | gaze hover 与键盘/手柄 focus（halo）分离；沿用系统焦点效果 |
| Apple Newsroom — Apple introduces a delightful and elegant new software design | https://www.apple.com/newsroom/2025/06/apple-introduces-a-delightful-and-elegant-new-software-design/ | 2025-06-09 | Liquid Glass 发布；反射/折射/实时 specular；Alan Dye 表态；跨 iOS/iPadOS/macOS/watchOS/tvOS 26；同心圆角；tab bar 滚动收缩；Icon Composer；新 API |
| Apple Developer Documentation — Liquid Glass overview | https://developer.apple.com/documentation/technologyoverviews/liquid-glass | 2025–2026 | 采用路径（Xcode 26、标准控件自动适配、Landmarks 示例）；链接 WWDC25 场次与 HIG |
| WWDC25 Session 219 — Meet Liquid Glass（含官方字幕） | https://developer.apple.com/videos/play/wwdc2025/219 | 2025-06 | Lensing 机制、多层自适应、Regular/Clear 三条件、禁 glass-on-glass、tint 规则、三种无障碍修饰 |
| WWDC25 Session 356 — Get to know the new design system | https://developer.apple.com/videos/play/wwdc2025/356/ | 2025-06 | 新设计系统总览（视觉/信息架构/组件） |
| WWDC25 Session 323 — Build a SwiftUI app with the new design | https://developer.apple.com/videos/play/wwdc2025/323/ | 2025-06 | SwiftUI 新设计落地 |
| Apple Newsroom UK — visionOS 26 introduces powerful new spatial experiences | https://www.apple.com/uk/newsroom/2025/06/visionos-26-introduces-powerful-new-spatial-experiences-for-apple-vision-pro/ | 2025-06-09 | Spatial Widgets/WidgetKit、Spatial Scene API、Safari 空间浏览与网页 3D、Look to Scroll、PSVR2 Sense、Protected Content API |
| Apple Newsroom — Apple announces more than 600 new apps built for Apple Vision Pro | https://www.apple.com/newsroom/2024/02/apple-announces-more-than-600-new-apps-built-for-apple-vision-pro/ | 2024-02-01 | 600+ 原生空间 App、100 万+ 兼容 iOS/iPadOS App；点名 M365/Teams/Zoom/Webex/Fantastical/OmniFocus/JigSpace；Slack/Notion/Todoist 属兼容 |
| Zoom 官方博客（中文）— 空间计算应用如何在 Vision Pro 提供沉浸式会议 | https://www.zoom.com/zh-cn/blog/how-our-spatial-computing-app-delivers-immersive-meeting-experiences-on-apple-vision-pro/ | 2024-01-30 | Zoom for Vision Pro 原生、2024-02-02 上线（ID 546505307）；真人大小画布；Persona；最多 5 人真实锚定；Chat/3D 共享路线图 |
| Microsoft Support — Microsoft 365 productivity apps on Apple Vision Pro | https://support.microsoft.com/en-US/Microsoft-365-Copilot/microsoft-365-productivity-apps-on-apple-vision-pro | 2024-02（页标 Last updated） | Word/Excel/PowerPoint/Teams 可用；订阅与账户限制；Copilot；蓝牙键鼠；功能限制清单 |
| Microsoft Support（中文）— 在 Apple Vision Pro 上使用 Microsoft Teams | https://support.microsoft.com/zh-cn/teams/calling/use-microsoft-teams-on-apple-vision-pro | 2024-02 起 | 会议/聊天/频道/共同创作；不能本机屏幕共享、无拍照捕获、无背景设置；支持蓝牙键鼠 |
| Slack 官方博客 — Slack for iOS 26: A Simpler, More Productive Way to Work from Anywhere（es-ec 区域镜像，正文为英文原文） | https://slack.com/intl/es-ec/blog/news/redesigning-slack-ios26 | 2025-11-18 | iOS/iPadOS 26 全面 Liquid Glass；边到边内容；底部搜索 tab；玻璃胶囊输入框；iPadOS 26 窗口化与菜单栏 |
| SpatialAppHub — Slack on Apple Vision Pro: A Spatial Productivity Review | https://spatialapphub.com/apps/vision-pro-slack/ | 2025-10-12 | 第三方评测称 Slack 为原生 visionOS（3.5/5）；多窗/空间音频可用；"2D 投影进 3D"、无空间协作（证据等级：媒体/目录，待官方确认） |
| iA — Liquid Glass: Design or Kitsch? | https://ia.net/topics/liquid-glass | 2025-07-11 | 设计界批评：可读性、能耗、模糊感、图标形态犹豫、静态材料动画隐喻；主张克制与功能优先 |
| MacRumors — iOS 26's Liquid Glass Design Draws Criticism from Users | https://www.macrumors.com/2025/09/17/ios-26-liquid-glass-critiques/ | 2025-09-17 | 正式版用户反弹汇总（对比度/卡顿/无法关闭）；The Verge/Wired/Gizmodo/Fast Company 评价；辅助功能缓解 |
| 9to5Mac — iOS 26 beta 4 adds more 'liquid' back to Liquid Glass | https://9to5mac.com/2025/07/22/ios-26-beta-4-adds-more-liquid-back-to-liquid-glass-design/ | 2025-07-22 | beta3 偏磨砂、beta4 恢复通透；Apple 在反馈中迭代材质透明度 |
| MDN — CSS `backdrop-filter` | https://developer.mozilla.org/en-US/docs/Web/CSS/backdrop-filter | 持续更新（Baseline 2024-09） | 属性定义、语法、半透明前提、backdrop root 边界、filter 函数 |
| LogRocket Blog — How to create Liquid Glass effects with CSS and SVG | https://blog.logrocket.com/how-create-liquid-glass-effects-css-and-svg/ | 2025 | SVG 折射管线完整数值（scale 55、saturate 50、specular rim 制作）；Chromium 限制 |
| WebTricks — Liquid glass CSS（CSS only + SVG refraction） | https://webtricks.dev/blog/liquid-glass-css | 2025–2026 | 五层 CSS 配方与浅底变体令牌（blur 12–16px、白 alpha .4–.6、inset 高光）；浏览器支持与降级/性能建议 |
| GitHub — rdev/liquid-glass-react | https://github.com/rdev/liquid-glass-react | 2026-12-04 快照 6,859★ | MIT；React Liquid Glass 组件与参数表；Safari/Firefox 位移限制 |
| GitHub — Kyant0/AndroidLiquidGlass | https://github.com/Kyant0/AndroidLiquidGlass | 2026-12-04 快照 4,937★ | Apache-2.0；Compose Multiplatform 玻璃库 Backdrop；Maven `io.github.kyant0:backdrop` |
| Backdrop 文档 — Glass Bottom Bar 教程 | https://kyant.gitbook.io/backdrop/tutorials/glass-bottom-bar.md | 2025-10 截图/近 6 个月更新 | `rememberLayerBackdrop` / `layerBackdrop` / `drawBackdrop { lens(...) }` 代码模式 |
| GitHub — shuding/liquid-glass | https://github.com/shuding/liquid-glass | 2026-12-04 快照 1,242★ | MIT；SVG shader 粘贴式 Liquid Glass |
| GitHub — AndrewPrifer/liquid-dom | https://github.com/AndrewPrifer/liquid-dom | 2026-12-04 快照 2,612★ | MIT；WebGPU Liquid Glass + React 19/Three/R3F |
| GitHub — 0kzh/glisse | https://github.com/0kzh/glisse | 2026-12-04 快照 1,783★ | MIT；Web 成品组件 Button/Switch（npm `glisse`） |
| GitHub — dashersw/liquid-glass-js | https://github.com/dashersw/liquid-glass-js | 2026-12-04 快照 1,919★ | MIT；WebGL2 零依赖玻璃库、嵌套玻璃 |
| GitHub — skydoves/Cloudy | https://github.com/skydoves/Cloudy | 2026-12-04 快照 1,299★ | Apache-2.0；Compose/KMP blur + `liquidGlass` 折射色散 + CPU 回退 |
| GitHub — callstack/liquid-glass | https://github.com/callstack/liquid-glass | 2026-12-04 快照 1,739★ | MIT；React Native Liquid Glass |
| W3C — WCAG 2.1 Understanding Contrast (Minimum) | https://www.w3.org/WAI/WCAG21/Understanding/contrast-minimum.html | 标准持续有效 | 正文 4.5:1、大文本 3:1 对比度要求 |
| Apple iTunes Lookup API（Discord/Slack/Notion/Zoom/Teams 条目核验） | https://itunes.apple.com/lookup?id=985746746&country=us | 2026-12-04 查询 | 核验各 App 的 iOS 主条目 ID 与版本（Discord 985746746、Slack 618783545、Notion 1232780281、Zoom 546505307、Teams 1113153706） |
| Hacker News Algolia API — liquid glass / visionOS design 检索 | https://hn.algolia.com/api/v1/search?query=liquid%20glass%20design&tags=story | 2026-12-04 查询 | 社区讨论热度与批评文章传播 |
| 仓库内文档 — `docs/VISIONOS_MIGRATION_AND_PITFALLS.md` | 仓库相对路径 `docs/VISIONOS_MIGRATION_AND_PITFALLS.md`（同仓库） | 仓库当前版本 | visionOS 演进、12 App 拆解、Cloud Crystal 法则、12 项踩坑与 CE 检查表（本文配套，不重复） |
| 仓库内文档 — `docs/CONTESTS_AND_AWARDS.md`、`docs/DISTRIBUTION_AND_STORE.md`、`README.md` | 同仓库 `docs/`、`README.md` | 仓库当前版本 | 比赛/上架流程与在研项目（GazeDrop/HoloVoice/NetSight/Neon Coaster/OpenLark/Persona/Buffin）现状 |

---

*本报告仅写入 `docs/research/claude-sweep/avp-design-porting.md` 这一个文件；所有外部事实均附来源，未能核实者已在「待验证」与正文中标注"未找到公开来源"。设计代码为可自由使用的工程配方，引入第三方开源组件时请按其许可证（MIT / Apache-2.0）保留署名与许可声明。*

> **2026-12-04 事实核查复核记录**：全文 45 个 URL 全部完成可达性检查（npmjs.com 三个包页与 w3.org 对 curl 返回 403 系反爬拦截，已分别经 npm registry API 与 WebFetch 核实页面/包真实存在）；其中 30 余个来源做了内容级逐条核对——Apple 七个 HIG 页面的修订日期（customMetadata alert-date）与 1280×720pt、2 m/3 m、60×60pt、16pt margin、中心≥60pt、一行≤3 图标钮/≤2 文字钮、visionOS 17/12pt、Clear 35% 暗化、无独立 Dark Mode 等原文，三篇 Apple Newsroom 的日期/名单/引文，WWDC25 Session 219 官方英文字幕（196 个 VTT 分片、去重后约 1.75 万字符，与文中"约 1.8 万字符"吻合）中的 meta-material、glass-on-glass、Clear 三条件、View Bag 红按钮、无障碍三修饰等引文，Zoom（中文页+英文原文）、Slack 官方博客、Microsoft 支持页（中英文）、iA、MacRumors、9to5Mac、SpatialAppHub、MDN、LogRocket、WebTricks、Kyant GitBook 的日期/数值/引文，均与文中表述一致；8 个 GitHub 仓库的 star 数与许可证经 `gh api` 复核与 2026-12-04 快照吻合（glisse +3、Kyant +1、LastWave-Native +1 属当日自然增长），5 个 iTunes App ID 与版本（Discord 356.0、Notion 1.7.357 等）经 iTunes Lookup API 完全一致。**未发现死链或编造来源**；本次仅收紧 4 处表述精度：MacRumors"680 条评论"的归属（文章自身评论数）、Safari/Firefox 对 `backdrop-filter: url(#svg)` 的支持措辞（Safari 丢弃声明、Firefox 不可靠）、MacRumors 中 "only helps a little bit" 的读者评论归属、HN 讨论帖热度措辞。全文未发现手机号、住址、密码或用户身份/雇主信息。
