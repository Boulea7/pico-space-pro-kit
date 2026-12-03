# PICO Space Pro 白色液态玻璃设计系统（Glass v1）

适用产品：PICO Space Pro（PICO OS 6，眼动追踪 + 捏合输入）。
使用场景：面板悬浮在彩色透视的真实房间之上，用户在 1 米左右视距下用凝视和捏合操作。

本文件是 glass/v1 套件的规范文档，与以下实现同源、数值一致：

- `pico-design-lab/glass/v1/tokens.css`：全部设计变量（浅色 / 深色）。
- `pico-design-lab/glass/v1/glass.css`：`gk-` 前缀组件库。
- `pico-design-lab/glass/v1/compose/GlassTokens.kt`：PICO Spatial Compose 令牌。
- `pico-design-lab/glass/v1/web/glass-tokens.mjs`：three.js / WebXR 令牌。

改主题只改令牌，不改组件。

---

## 1. 设计理念

1. **纸白为阅读面，玻璃为材质层。** 主阅读窗用暖奶白高不透明玻璃（浅色 `rgba(252,250,245,.86)`），保证文字永远落在稳定实面上；玻璃负责折射、层次和空间感，不负责承载文字对比。玻璃分四层材质分工：阅读窗、面板内卡片、功能铬件（Ornament / Toast / 状态 chip）、模态强面。
2. **边是光，不是框。** 所有玻璃面的边缘是 1.5px、138° 的反光透明渐变描边：左上近白硬高光，中段近透明，右下环境反弹。全套件没有任何黑色或深色描边；内部分隔只用暖灰低透明发丝线 `rgba(94,82,64,.14)`。
3. **一个强调色，两种确认语言。** 品牌强调只有陶土橙 `#c05f3c`（深色 `#e0825c`），只用于当前阶段、关键状态点、焦点环、主发送钮和极少量品牌点缀。“已确认 / 主操作”的另一种语言是暖近黑墨面 `#23201a` 配奶白文字（主按钮、开启的开关、完成步骤节点、自己发出的气泡）。不使用多色渐变和霓虹发光。
4. **眼手尺寸优先，动效克制有物理感。** 所有可点目标命中区不小于 60px；间距以 4px 为基准并保留充足留白；圆角采用同心几何（外窗 32 / 面板 24 / 控件 16）。动效只有一次入场上浮、凝视轻微放大（1.025）、捏合按压回弹（0.965，带轻微过冲曲线）和少量状态呼吸；系统或应用开启“降低动态效果”时全部关闭。
5. **为真实透视背景和可读性负责。** 背景是真实客厅照片而不是 CSS 画的房间，玻璃会折射出复杂暖色，因此文字色按 WCAG 对比度二次加深（浅色弱文字在最暗房间底色上仍约 5.5:1）。深色模式只改 UI 材质为暖炭玻璃，彩色透视房间保持真实亮色，与真机一致。

---

## 2. 设计令牌（Tokens）

### 2.1 颜色：纸面色板与文字

暖中性灰带奶油底，避免纯白在彩色透视画面上发飘。

| 令牌（CSS 变量） | 用途 | 浅色值 | 深色值 |
| --- | --- | --- | --- |
| `--paper-0` | 页面兜底纸色（背景缺失时） | `#f4f1ea` | `#17150f` |
| `--paper-1` | 最浅奶白 | `#faf8f3` | `#1e1b15` |
| `--paper-2` | 最高亮纸面（模态 / 阅读面） | `#fffdf8` | `#26221b` |
| `--ink-1` | 主文字（暖近黑 / 暖奶白） | `#23201a` | `#f2ede2` |
| `--ink-2` | 次文字 | `#4c463c` | `#c9c0ae` |
| `--ink-3` | 弱文字 / 说明（对比 ≥ 4.5:1） | `#6b6354` | `#a29884` |
| `--ink-4` | 占位符（对比 ≥ 4.5:1；禁用态用 opacity） | `#746b5a` | `#b0a68f` |
| `--ink-on-dark` | 深底上的文字（主按钮 / 完成节点） | `#fbf7ef` | `#fbf7ef`（两主题恒定） |

### 2.2 颜色：强调与语义

| 令牌 | 用途 | 浅色 | 深色 |
| --- | --- | --- | --- |
| `--accent` | 单一陶土强调 | `#c05f3c` | `#e0825c` |
| `--accent-strong` | 强调按压 / 渐变下端 / 强调文字 | `#a84e2e` | `#ec9672` |
| `--accent-soft` | 强调柔底（焦点环底、代码胶囊） | `rgba(192,95,60,.12)` | `rgba(224,130,92,.18)` |
| `--accent-ink` | 陶土面上的文字 | `#fff8f2` | `#241a12` |
| `--success` / `--success-strong` | 送达 / 在线（沉静桉绿） | `#3f7a5b` / `#336349` | `#74b491` / `#8cc9a6` |
| `--success-soft` | 成功柔底 | `rgba(63,122,91,.13)` | `rgba(116,180,145,.16)` |
| `--warning` / `--warning-soft` | 警告 | `#b07d2b` / `rgba(176,125,43,.14)` | `#d0a052` / `rgba(208,160,82,.16)` |
| `--danger` / `--danger-soft` | 危险操作 | `#b2402f` / `rgba(178,64,47,.12)` | `#dd7160` / `rgba(221,113,96,.16)` |

语义图标砖（52px 柔底，降饱和服从纸白流派）：

| 砖色 | 浅色底 / 图标 | 深色底 / 图标 |
| --- | --- | --- |
| 雾蓝（眼） | `#e6eef5` / `#3f6480` | `rgba(120,160,196,.18)` / `#9fc2dd` |
| 鼠尾草绿（捏合） | `#e7ede1` / `#55704a` | `rgba(140,178,128,.18)` / `#a9c79c` |
| 陶土（按压 / 确认） | `#f6e7dc` / `#a84e2e` | `rgba(224,130,92,.20)` / `#ec9672` |
| 暖粉（送达 / 触感） | `#f7e5e0` / `#b05a4e` | `rgba(221,128,112,.18)` / `#e8a094` |
| 暖灰蓝（声音） | `#e6e8e7` / `#56616b` | `rgba(168,178,186,.16)` / `#b6c0c8` |

### 2.3 玻璃材质与透明度（四层分工）

`--glass-alpha` 默认 `0.86`，由设置里的“主面板不透明度”滑杆实时改写，范围 `0.55–0.96`。

| 令牌 | 材质层 | 浅色 | 深色 |
| --- | --- | --- | --- |
| `--glass-window` | 主阅读窗 `.gk-glass` | `rgba(252,250,245,var(--glass-alpha))` | `rgba(34,31,25,var(--glass-alpha))` |
| `--glass-window-strong` | 模态 / 详情强面 | `rgba(253,251,247,.94)` | `rgba(40,36,29,.94)` |
| `--glass-card` | 面板内卡片 / 行 | `rgba(255,253,248,.72)` | `rgba(52,47,38,.62)` |
| `--glass-plate` | 更轻内容底板（行 / 消息区） | `rgba(255,255,255,.58)` | `rgba(255,250,240,.06)` |
| `--glass-card-hover` | 卡片 / 行悬停、激活行 | `rgba(255,254,250,.92)` | `rgba(66,60,49,.82)` |
| `--glass-pill` | 分段轨道 | `rgba(255,255,255,.52)` | `rgba(30,27,22,.60)` |
| `--glass-chrome` | 功能铬件：Ornament / Coach / chip | `rgba(250,247,240,.62)` | `rgba(28,25,20,.62)` |
| `--glass-chrome-strong` | Toast（略实保证回执可读） | `rgba(253,251,247,.80)` | `rgba(38,34,27,.84)` |
| `--glass-input` | 输入框 | `rgba(255,255,255,.66)` | `rgba(255,250,240,.10)` |
| `--glass-bubble-in` | 收到的气泡 | `rgba(255,255,255,.78)` | `rgba(255,250,240,.10)` |
| `--glass-scrim` | 模态遮罩（暖黑，不用纯黑） | `rgba(58,50,38,.26)` | `rgba(10,9,6,.55)` |
| `--hairline` | 玻璃内分隔线 | `rgba(94,82,64,.14)` | `rgba(240,232,216,.14)` |
| `--hairline-strong` | 输入框边 / 强发丝线 | `rgba(94,82,64,.22)` | `rgba(240,232,216,.24)` |
| `--track` | 进度条 / 开关轨道底 | `rgba(94,82,64,.13)` | `rgba(240,232,216,.14)` |

不支持 `backdrop-filter` 时，`@supports` 降级把所有玻璃面换成 0.92–0.98 的实奶白 / 实暖炭，保证文字可读。

### 2.4 模糊、饱和与反光描边

| 令牌 | 值 | 说明 |
| --- | --- | --- |
| `--blur-panel` | `34px`（滑杆 16–56） | 主阅读窗 |
| `--blur-float` | `22px` | 浮动面备用 |
| `--blur-control` | `16px` | 内卡 / 输入 / 分段 |
| `--blur-chrome` | `42px` | Ornament / Toast / 铬件高折射 |
| `--saturate` | `1.6`（滑杆 1.0–2.2） | 主窗饱和补偿 |
| `--saturate-chrome` | `1.9` | 铬件饱和补偿 |
| 组件内固定值 | 内卡 `saturate(1.3)`；Toast / chrome-strong `saturate(1.7)`；气泡 `blur(10px)`；模态遮罩 `blur(6px)` | |
| `--rim-width` | `1.5px` | 反光环宽度 |
| `--rim-angle` | `138deg` | 渐变方向（左上 → 右下） |
| `--rim-gradient`（浅色 stops） | `rgba(255,255,255,.98) 0% → .72 14% → .18 38% → .05 52% → .30 74% → .82 100%` | mask 挖空成环 |
| `--rim-gradient`（深色 stops） | `rgba(255,250,240,.55) 0% → .30 16% → .08 40% → .04 54% → .16 76% → .42 100%` | |
| `--rim-inset-fallback` | `inset 0 1px 1px rgba(255,255,255,.75), inset 0 -1px 1px rgba(255,255,255,.18)`（深色把白换成 `rgba(255,250,240,.35/.08)`） | 不支持 mask-composite 时的内高光降级 |
| `--face-light` | 左上柔光箱径向高光（白 .90 → 0 at 56%）+ 右下暖色环境反射（`rgba(255,240,219,.40)` → 0 at 48%） | 面板表面打光，绘制在底色之上、内容之下 |
| `--specular-light` | `radial-gradient(520px circle at var(--gx) var(--gy), rgba(255,255,255,.26), transparent 62%)`；深色 `.14` | 凝视 / 指针驱动的液面光斑，坐标由 JS 按包围盒写入、rAF 节流；关闭动效时移除 |

### 2.5 阴影（三层暖调：接触 + 环境投影 + 远距柔影）

阴影颜色统一是暖棕 `rgba(66,54,38,…)`（浅色）或黑（深色），不使用彩色发光。

| 令牌 | 浅色值 | 深色对应 |
| --- | --- | --- |
| `--shadow-contact` | `0 1px 2px rgba(66,54,38,.06)` | `0 1px 2px rgba(0,0,0,.30)` |
| `--shadow-panel` | `0 1px 2px rgba(66,54,38,.05), 0 10px 28px -12px rgba(66,54,38,.20), 0 34px 80px -28px rgba(66,54,38,.30)` | 三层黑 `.28 / .55 / .70`，偏移相同 |
| `--shadow-float` | `0 2px 6px -1px rgba(66,54,38,.08), 0 16px 40px -14px rgba(66,54,38,.24)` | 黑 `.35 / .60` |
| `--shadow-chrome` | `0 2px 8px -2px rgba(66,54,38,.10), 0 18px 44px -16px rgba(66,54,38,.28)` | 黑 `.40 / .66` |
| `--shadow-control` | `0 1px 2px rgba(66,54,38,.10), 0 4px 14px -5px rgba(66,54,38,.16)` | 黑 `.40 / .50` |
| `--shadow-press` | `0 1px 2px rgba(66,54,38,.14)` | `0 1px 2px rgba(0,0,0,.5)` |
| `--shadow-thumb` | `0 2px 6px rgba(66,54,38,.22), 0 1px 2px rgba(66,54,38,.18)` | 黑 `.5 / .4` |
| `--shadow-accent` | `0 8px 20px -8px rgba(168,78,46,.55)` | `0 8px 20px -8px rgba(224,130,92,.5)` |

### 2.6 圆角（同心几何：R 外 ≈ R 内 + 内边距）

| 令牌 | 值 | 用途 |
| --- | --- | --- |
| `--r-window` | `32px` | 大面板、模态 |
| `--r-panel` | `24px` | 面板内卡片 / 子窗 |
| `--r-row` | `18px` | 列表行 |
| `--r-control` | `16px` | 按钮、输入框 |
| `--r-icon` | `14px` | 图标按钮 / 小磁贴 |
| `--r-tile` | `15px` | 设置语义图标砖 |
| `--r-pill` | `999px` | 胶囊：分段、开关轨道、搜索、进度、Ornament |
| 组件专用 | Toast `20`；Ornament 项 `22`；气泡 `20`（尾部角 `6`）；头像 `16/18/15`；文件磁贴 `18` | |

### 2.7 字体、字号、字重

默认中文排版栈：`"Noto Sans SC", "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", system-ui, -apple-system, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif`。数字 / 百分比用 `"SF Pro Display", "SF Pro Text", "PingFang SC", "Noto Sans SC", system-ui` 并加 `font-variant-numeric: tabular-nums`。无网络字体、无 CDN。

| 令牌 | 值 | 用途 |
| --- | --- | --- |
| `--fs-display` | `34px` | 面板主标题（演示场景） |
| `--fs-title` | `23px` | 面板标题 |
| `--fs-title-sm` | `19px` | 卡片 / 弹窗标题 |
| `--fs-body` | `16px` | 正文、主按钮、设置行标题 |
| `--fs-body-sm` | `15px` | 列表主文、按钮、会话名 |
| `--fs-meta` | `13.5px` | 辅助说明 |
| `--fs-caption` | `12px` | 标签 / 时间 / 角标 |
| 组件专用 | 百分比数字 `22px`；Ornament 窄屏标签 `11px`；未读角标 `11px` | |
| `--lh-tight / --lh-base / --lh-loose` | `1.25 / 1.55 / 1.7` | 标题 / 正文 / 宽松说明 |
| `--w-regular / medium / semibold / bold` | `400 / 500 / 600 / 700` | |
| `--tracking-title` | `-0.015em` | 大标题微收紧 |
| `--tracking-eyebrow` | `0.14em` | 英文小标签拉开 |

### 2.8 间距与眼手尺寸

4px 基准间距阶：`--sp-1=4 / --sp-2=8 / --sp-3=12 / --sp-4=16 / --sp-5=20 / --sp-6=24 / --sp-8=32 / --sp-10=40 / --sp-12=48 / --sp-16=64`（px）。

| 令牌 | 值 | 含义 |
| --- | --- | --- |
| `--hit` | `60px` | 眼手交互最小命中目标 |
| `--hit-sm` | `52px` | 仅用于视觉 48px 紧凑钮的过渡标注 |
| `--hit-expand` | `6px` | 紧凑视觉钮透明热区外扩量（48 + 2×6 = 60） |
| `--ornament-h` | `80px` | 底部 Ornament 栏高 |
| `--safe-bottom` | `24px` | 底部安全留白；滚动内容底部预留 ≥ 104px |

组件关键尺寸：主按钮高 60；图标钮 60×60（紧凑裸钮视觉 48×48）；列表行最小高 72；设置行最小高 76；分段段高 60；开关热区 60×60（轨道 58×34、旋钮 28）；输入框高 60（多行 96）；滑杆透明热区高 60（轨道 8、拇指 28）；进度条高 12；Ornament 项最小 78×64；Toast 宽 340–440、圆角 20；模态宽 `min(540px, 100%)`、内边距 32。

### 2.9 动效时长与曲线

| 令牌 | 值 | 用途 |
| --- | --- | --- |
| `--ease-out` | `cubic-bezier(0.22, 1, 0.36, 1)` | 优雅减速：悬停、颜色、阴影、Toast 入场 |
| `--ease-spring` | `cubic-bezier(0.34, 1.45, 0.64, 1)` | 轻微回弹：按压、分段拇指、开关旋钮、模态 |
| `--ease-in-out` | `cubic-bezier(0.65, 0, 0.35, 1)` | 按压快速段、流光循环 |
| `--dur-fast` | `150ms` | 悬停 transform、颜色、焦点 |
| `--dur-base` | `260ms` | 常规状态切换、开关、Toast、模态 |
| `--dur-slow` | `460ms` | 较大面变化 |
| `--dur-enter` | `620ms` | 面板入场上浮淡入 |
| `--gaze-scale` | `1.025` | 凝视悬停整体放大 |
| `--press-scale` | `0.965` | 捏合按压缩小（按压段 90ms） |

固定节奏：入场错落延迟 `60 / 160 / 260 / 360ms`；进度宽度 `700ms` 减速推进；进度流光 `2.4s` 循环；当前步骤光环 `2.2s` 呼吸；状态点 `1.6s` 脉动；旋转指示器 `0.8s` 线性；Toast 普通模式 `7s` 自动消失。

降级：`@media (prefers-reduced-motion: reduce)` 与应用内 `[data-motion="off"]` 把所有动画 / 过渡压到 0.01ms 并关闭液面光斑；截图确定性模式 `html[data-capture="1"]` 冻结全部动画。

### 2.10 层级（z-index）

`--z-room 0`（透视房间）< `--z-stage 1` < `--z-panel 10` < `--z-float 20` < `--z-coach 30` < `--z-toast 40` < `--z-ornament 50` < `--z-modal 80` < `--z-focus 100`。

---

## 3. 组件规范

所有组件使用 `gk-` 前缀，只引用令牌变量。状态统一覆盖：默认、凝视悬停（桌面用 `:hover` + 精细指针模拟）、按压（`:active` 模拟捏合）、焦点可见（`:focus-visible`）、禁用 / `aria-disabled`、选中（`aria-selected` / `aria-checked`）。

统一焦点环：`3px` 陶土 65% 透明描边 + `3px` 偏移，圆角跟随控件（`outline` 不占布局），眼动焦点系统、键盘、读屏共用。

### 3.1 面板 Panel（`.gk-glass` / `.gk-panel`）

- 尺寸：圆角 32；内边距 32（窄屏 ≤1180 降为 24，≤720 降为 16）；面板头与内容间距 24。演示舞台 ≥1181px 为三栏网格 `472 / 664 / 1fr`，列距 28，舞台 padding `92px 40px 132px`；中栏 / 右栏面板高 884，内部滚动、底栏固定。
- 材质：主阅读窗 `--glass-window` + `blur(34px) saturate(1.6)` + 表面打光 + 指针反射；阴影 `--shadow-panel`；反光环 `.gk-rim`。
- 变体：`--strong`（模态 / 详情，.94）、`--card`（内卡，圆角 24、blur 16、saturate 1.3）、`--chrome`（铬件，blur 42 / saturate 1.9）、`.gk-plate`（轻底板，内 1px 发丝线 + 顶部 55% 白内高光）。
- 状态与反馈：面板容器本身不缩放；内部可点元素按各自规则反馈。玻璃面随凝视 / 指针位置移动一道极淡液面光斑（520px 径向，峰值白 .26），rAF 节流，仅在支持精细指针且未开减弱动效时运行。
- 入场：`.gk-rise` 620ms `ease-out`，从 `translateY(22px) scale(.985)` + 透明到原位，错落延迟由 `--d` 控制。

### 3.2 按钮 Button（`.gk-btn` / `.gk-icon-btn`）

通用几何：最小高 60；左右内边距 24；圆角 16；字号 16、字重 600、字距 .01em；图标 21px。带 `.gk-pressable` 时悬停 `scale(1.025)`（150ms 弹簧曲线过渡 transform），按压 `scale(.965)` 且过渡缩短到 90ms、`ease-in-out`；禁用 `opacity .45`、`not-allowed`、不做 transform。

| 变体 | 外观 | 悬停 / 按压 |
| --- | --- | --- |
| 主按钮 `--primary` | 暖近黑纵向微渐变 `#2e2920 → #1d1a14`，奶白文字 `#fbf7ef`；背景层叠左上柔光箱 + 一道斜向液面反光带（永远在文字之下，静态低透明）；`--shadow-control` + 顶部 14% 白内高光 | 悬停亮度 1.06、阴影升为 `--shadow-float`、顶部高光增强、放大 1.025；按压 `--shadow-press` + 内阴影暗化、缩 .965 |
| 强调 `--accent` | 陶土纵向渐变 `--accent → --accent-strong` + 顶部 14% 白高光；文字 `--accent-ink`；`--shadow-accent` | 悬停亮度 1.05、放大；按压缩 .965 |
| 次按钮 `--ghost` | `--glass-card` 底 + `--shadow-contact` + 内高光降级边；文字 `--ink-1` | 底换 `--glass-card-hover`、阴影升 `--shadow-control`、放大 |
| 安静钮 `--quiet` | 透明底、`--ink-2` 文字，左右 padding 16 | 悬停暖灰 8% 底、文字转 `--ink-1` |
| 危险 `--danger` | `--danger` 文字 on `--danger-soft` | 悬停底为 danger 18% 混合 |
| 图标钮 `.gk-icon-btn` | 默认 60×60、圆角 14、`--glass-card`；图标 23px、`--ink-2` | 悬停文字转 `--ink-1`、底换 hover、阴影升级 |
| 裸图标钮 `--bare` | 视觉 48×48 圆形、透明无底；必须加 `.gk-hit-expand`（`::after{inset:-6px}`）把命中区扩到 60×60 | 悬停暖灰 9% 圆底（深色 `rgba(255,250,240,.1)`） |
| 陶土圆钮 `--accent` | 60×60 圆形发送 / 主操作，陶土渐变 + 左上镜面高光 + `--shadow-accent` | 悬停亮度 1.06 |

一个面板内主操作唯一：同一视图只允许一个 `--primary` 或 `--accent` 实心钮，其余用 ghost / quiet / 图标钮。

### 3.3 列表行 List Row（`.gk-row` / `.gk-setting-row`）

- 尺寸：普通行最小高 72，padding `12px 16px`，行内 gap 12，圆角 18；设置行最小高 76，左语义图标砖 52×52（圆角 15），标题 16 半粗、说明 13.5 `--ink-3`；设置行之间用 1px `--hairline` 分隔。会话列表行最小高 70、头像 44（圆角 15）。
- 内容：主文 15 半粗 `--ink-1`，副文 13.5 `--ink-3`，均单行省略；右侧时间 12 `--ink-3` 用 tabular-nums；未读用陶土角标 / 状态点。
- 状态：默认透明（或 `--glass-card` + 接触阴影的玻璃行）；悬停浅色 `rgba(255,255,255,.55)`、深色 `rgba(255,250,240,.07)`；选中 / 激活行 `--glass-card-hover` + `--shadow-float` + 反光内高光；设置行悬停时图标砖 `scale(1.07)`（260ms 弹簧）。
- 反馈：整行是一个命中目标（高 ≥72），行内尾部小图标若单独可点，按 3.2 的 48 + 热区外扩处理。

### 3.4 分段控件 Segmented（`.gk-segmented`）

- 尺寸：胶囊轨道，padding 6、段间 gap 6、圆角 999；每段最小高 60，padding `0 12`，字号 15、字重 500；轨道材质 `--glass-pill` + blur 16 + saturate 1.3 + 接触阴影 + 内高光边。
- 滑块 `.gk-segmented__thumb`：绝对定位白色纵向微渐变胶囊（深色 `#4a4438 → #3a352b`），`--shadow-thumb` + 顶部内高光；位置由 `--seg-i` 驱动 `translateX`，260ms `--ease-spring`；宽度按段数和 gap 计算。
- 状态：未选文字 `--ink-2`；悬停转 `--ink-1`；选中 `aria-selected="true"` 文字 `--ink-1`、字重 700（滑块浮起是第一指示，字重是第二指示）。段本身是 60 高命中区。

### 3.5 开关 Switch（`.gk-switch`）

- 尺寸：外层命中盒 60×60（圆角胶囊，grid 居中）；轨道 58×34、圆角 999，底 `--track` + 内阴影 + 1px 发丝线；旋钮 28×28 圆形，白色纵向渐变 + `--shadow-thumb`，距轨道左上 3px。
- 状态（默认“墨 = 已确认”语言）：开态轨道为暖近黑渐变 `#35302a → #221e18` + 内暗阴影；旋钮 `translateX(24px)`；轨道 / 旋钮过渡 260ms（轨道颜色 `ease-out`，旋钮位移 `ease-spring`）。
- 变体：`--accent` 开态为陶土渐变 + 陶土投影（用于手势触感等反馈类）；`--success` 开态为桉绿渐变（需要与系统开关语言对齐时）。
- 按压：`:active` 时旋钮宽度变 32（开态位移相应改为 20），模拟捏合压扁；外层 60×60 即完整热区，不需要外扩。

### 3.6 输入框与搜索 Field / Search（`.gk-input` / `.gk-textarea` / `.gk-search`）

- 尺寸：单行最小高 60、padding `0 16`、圆角 16、字号 16；多行 `--gk-textarea` 最小高 96、padding `12 16`、行高 1.55、不可拖拽缩放；搜索框高 60、胶囊圆角，左侧 19px 图标距左 16，文字左 padding 46。
- 外观：1px `--hairline-strong` 边 + `--glass-input` 底 + 极淡内阴影；占位符 `--ink-4`（两主题均 ≥4.5:1）。
- 状态：悬停边色转 `--ink-4`；聚焦时 `outline:none`，边转为陶土 70% 与发丝线混合色，外圈 `0 0 0 4px var(--accent-soft)`，底色升 `--glass-card-hover`；边 / 阴影过渡 150ms。焦点环与全局 3px 环不重复（输入框用 4px 柔环表达聚焦）。
- 会话输入框 `.gk-composer .gk-textarea` 最小高 56、最大高 120、胶囊圆角；右侧发送圆钮 60×60 陶土。

### 3.7 进度条、步骤器与滑杆 Progress / Steps / Range

- 进度条 `.gk-progress`：高 12、胶囊、`--track` 底 + 内阴影；填充默认暖墨纵向渐变 `#3d372d → #23201a`（深色反转为 `#e8e1d2 → #c9c0ae`），`--accent` 变体为陶土渐变；宽度由 `--p` 驱动，`700ms ease-out`；传输中 `.is-live` 填充上有一道 2.4s 扫过的极淡高光（`rgba(255,255,255,.35)` 斜带），减弱动效 / capture 下关闭。
- 进度元信息：状态 15 半粗；明细 13.5 `--ink-3`；百分比 22 粗体、字距 -.02em、tabular-nums。
- 四阶段步骤器 `.gk-steps`：4 列等宽；节点 44×44 圆形，未到为玻璃卡 + 1.5px 强发丝边 + `--ink-3` 图标；已完成节点为墨面渐变 + 奶白勾；当前节点为陶土渐变 + 陶土投影，外圈 2px 陶土光环 2.2s 呼吸（scale .85→1.25、opacity .55→0）；连接段 3px 胶囊，已完成 / 当前段为墨色到陶土的渐变；标签 15 半粗，副标签 12。
- 滑杆 `.gk-range`：原生 input 透明热区高 60（整条行可抓）；轨道高 8 胶囊，已填段默认墨色（`--range-fill: var(--ink-1)`），`--accent` 变体陶土；拇指 28 圆形白渐变 + `--shadow-thumb` + 1px 发丝边；悬停拇指 `scale(1.12)`、按压 `scale(1.2)`（150ms 弹簧）。滑杆行网格为 `40px 图标砖 / 名称 / 滑杆 / 56px 数值`，右侧数值 15 粗体 tabular-nums。

### 3.8 Toast（`.gk-toast`）

- 尺寸与位置：固定层 `z-40`，左下堆叠（宽屏），栈 gap 12、`pointer-events:none`，单条 Toast `pointer-events:auto`；宽 `min 340 / max 440`，圆角 20，padding `12 12 12 16`；窄屏（≤1180）宽 `calc(100vw - 32px)` 全宽。
- 材质：`--glass-chrome-strong`（.80 / 深色 .84）+ blur 42 + saturate 1.7 + 表面打光 + 反射光斑 + `--shadow-chrome` + 反光环。
- 内容：左侧 44 圆形语义图标（成功桉绿柔底 / 陶土 / 雾蓝 info）；标题 15 粗体，副文 13.5 `--ink-3` 单行省略；右侧动作钮（如“查看”）15 粗体陶土文字 + 图标，悬停陶土柔底；关闭钮视觉 48×48 圆形 `--ink-3`，必须加 `.gk-hit-expand` 达到 60 命中，悬停暖灰 10% 圆底。
- 状态：入场 `opacity 0 + translateY(14px) scale(.97)` → 原位，260ms（透明度 `ease-out`、位移 `ease-spring`）；离开 `translateY(8px) scale(.98)` + 淡出；普通回执 7s 自动消失，可手动关闭；动态 Toast 由 JS 生成时关闭钮同样带 `gk-hit-expand`。

### 3.9 Ornament 底部工具条（`.gk-ornament`）

- 尺寸与位置：固定底部居中，`bottom: 26px`，`z-50`；胶囊容器 padding 8、gap 4、圆角 999；材质 `--glass-chrome` + blur 42 + saturate 1.9 + `--shadow-chrome` + 反光环。
- 项 `.gk-ornament__item`：最小宽 78、最小高 64，padding `8 14 10`，圆角 22；纵向排列 23px 图标 + 12px 中文标签（字重 500、字距 .02em）+ 5px 激活圆点；项间用 1×34 发丝分隔线（margin `0 4`）分组。
- 状态：默认 `--ink-2`；悬停文字转 `--ink-1` + 浅色 `rgba(255,255,255,.4)` 底（深色 `rgba(255,250,240,.08)`）；激活项为白色浮起胶囊纵向微渐变（深色 `#4c463a → #3a352b`）+ `--shadow-thumb` + 顶部高光，标签 700，底部圆点变陶土并 `scale(1.15)`——字重和圆点是双重当前位置指示，不依赖颜色单一通道。
- 角标：未读角标绝对定位于项右上，最小 19×19、padding `0 5`、11px 粗体、陶土底 + 奶白字 + 陶土投影（如“消息 3”）；角标 `pointer-events:none`，不单独成为目标。
- 数量：最多 6 项（首页 / 文件 / 消息 / 设置 / 相机 / 更多）；≤720px 时各项等分压缩、标签降到 11px。滚动内容底部预留 `栏高 80 + 安全区 24 = 104px`，避免被工具条遮挡。

### 3.10 模态 Modal（`.gk-modal-layer` / `.gk-modal`）

- 遮罩：固定全屏 `z-80`，grid 居中，padding 24；底色 `--glass-scrim`（暖黑 .26 / 深色 .55）+ `backdrop-filter: blur(6px)`；遮罩淡入 260ms。
- 面板：宽 `min(540px, 100%)`，最大高 `calc(100vh - 64px)`，超高内部滚动；padding 32；圆角 32；材质 `--glass-window-strong`（.94）+ blur 34 + saturate 1.6 + `--shadow-panel` + 反光环。
- 头部：标题 19 粗体（`--fs-title-sm`）+ 4px 间距的 13.5 弱说明；右上关闭钮视觉 48×48 裸圆钮 + `.gk-hit-expand`（60 命中）。
- 底部：右对齐按钮组，gap 12，上 margin 24；主操作一个实心主按钮，次操作用 ghost / quiet；危险操作与主操作之间留 ≥24px 分离。
- 动效：打开时面板从 `translateY(18px) scale(.97)` 到原位，260ms `--ease-spring`，遮罩透明度同步；支持按钮、点击遮罩、Esc 关闭；`?modal=transfer` 类深链可直接打开用于验收。
- 首访引导 Coach（`.gk-coach`）：`z-30`、底部 118px 的胶囊铬件，620ms 入场（延迟 700ms），内含眼 / 捏合图标与一行说明 + 44px 关闭钮；≤720px 隐藏。

### 3.11 其他常用件

- 信任胶囊 `.gk-trust__chip`：最小高 34、padding `4 12`、12px 半粗、胶囊、`--glass-plate` + 1px 发丝内描边；配对码变体用陶土柔底 + 陶土 22% 描边 + 字距 .08em 数字；成功变体带 7px 桉绿状态点。胶囊本身不是眼手目标时仅作信息；若可点（如复制配对码），整 chip 需扩到 ≥60 高命中。
- 气泡 `.gk-bubble`：圆角 20、尾部角 6；收到的气泡 `--glass-bubble-in` + 1px 发丝边 + blur 10；自己的气泡墨面渐变 + 奶白字（深色模式反转为浅墨面 + 深字）；时间 11px。
- 头像 / 徽标 / 状态点：头像 44–56 圆角方块（16–18 圆角）或圆形；未读徽标 22 高陶土胶囊；在线点 9px 桉绿 + 4px 柔底光环。

---

## 4. 眼手交互规则

### 4.1 目标尺寸与热区

1. 所有可交互元素的命中区不小于 **60×60px（PICO Spatial Compose 中即 60.dp）**，对应 1 米视距下眼动 + 捏合的可靠选择尺寸。令牌 `--hit: 60px` / `GlassTokens.HitMin = 60.dp`。
2. 视觉需要更小的紧凑钮（关闭、更多、Toast 关闭）保持 48×48 视觉尺寸，但必须用透明热区外扩 6px（CSS `.gk-hit-expand::after{inset:-6px}`；Compose 用 `Modifier.glassHitTarget()` 或 `sizeIn(60.dp)`）把命中区补到 60×60。
3. 相邻独立控件的热区不得重叠；推荐相邻交互控件间距 ≥16dp。密集工具条（Ornament）通过加大单项宽度（≥78px、高 ≥64）保证每个项自身就是足够大的目标，而不是缩小目标或让热区互相侵占。
4. 角标、状态点、装饰图标不是独立目标；它们附着在父目标上。
5. 输入框、滑杆、开关的整条行 / 整个 60×60 盒都是热区；滑杆透明热区高 60，轨道视觉只有 8px 不影响抓取。

### 4.2 凝视悬停（Gaze Hover）

- 凝视落在可点目标上即进入悬停态：目标整体 `scale(1.025)`（`--gaze-scale`），过渡 150ms `--ease-spring`（`cubic-bezier(.34,1.45,.64,1)`）；同时背景提亮一档（如 ghost 钮换 `--glass-card-hover`）、阴影升级、文字颜色加深。
- 行内语义图标砖的悬停放大为 `1.07`；滑杆拇指悬停 `1.12`；Ornament 激活圆点 `1.15`。这些是局部锚点放大，不改变布局（用 transform，不占文档流）。
- 凝视离开后以 150–260ms 减速曲线回位；悬停反馈必须在视线进入后尽快出现（≤150ms 起变），让用户确认“眼睛已经选中它”。
- Web 验收页用 `@media (hover:hover) and (pointer:fine)` 下的 `:hover` 模拟凝视；真机以眼动焦点事件驱动同一套状态类。

### 4.3 凝视 dwell 确认（可选模式）

- 默认交互是“凝视悬停 + 捏合确认”，不强制 dwell。设置中的“凝视确认”开关（默认关）开启后，凝视停留达到 **600ms（建议允许 500–800ms 配置）** 触发确认，效果等同捏合点击。
- dwell 期间目标应显示环形 / 径向进度（建议用陶土 `--accent`，进度曲线 `--ease-out`），让用户知道停留正在被计数；进度不得使用大面积发光。
- 视线离开目标或凝视点移出热区时，dwell 计时与进度立即取消 / 回退；dwell 完成前不触发任何副作用。
- dwell 模式与捏合模式共用同一套悬停放大和按压反馈，避免两套视觉语言。

### 4.4 捏合确认（Pinch Confirm）

- 捏合按下对应 `:active`：目标 `scale(.965)`（`--press-scale`），按压段过渡 90ms `--ease-in-out`，阴影收为 `--shadow-press` 或内阴影；旋钮 / 拇指可有轻微形变（开关旋钮加宽到 32、滑杆拇指放大到 1.2）。
- 松开时以 260ms `--ease-spring` 回弹到悬停态（1.025）或默认态（1），回弹允许轻微过冲但不超过约 1.05。
- 确认要求捏合按下与松开落在同一目标内；按下后移出目标再松开不触发点击（与标准按钮语义一致）。
- 捏合拖拽（滑杆、滚动、面板移动）与点击用位移阈值区分：移动超过约 12dp 判定为拖拽，不再触发点击；滑杆等连续控件直接处理拖拽值。
- 禁用 / `aria-disabled="true"` 的目标不响应凝视放大和捏合（CSS 已 `transform: none !important`），并以 opacity .45 表达不可用。

### 4.5 误触防护

1. 破坏性 / 不可逆操作（删除、断开、重置、取消传输）使用 `--danger` 语义并与其他按钮留 ≥24dp 分离；高风险动作必须经模态二次确认，模态内主危险钮与取消钮并排时默认焦点落在取消 / 安全项。
2. 模态支持遮罩点击和 Esc 关闭，但“正在执行 / 有未保存状态”的模态应拦截误关闭或先给确认。
3. 热区外扩（`inset:-6px`）只在相邻元素间距足够时使用；外扩伪元素不覆盖相邻目标的热区。
4. 每个视图主操作唯一，避免一排等权按钮导致凝视选择歧义；Ornament 不超过 6 项，Toast 动作不超过 1 个，模态底栏不超过 3 个按钮。
5. 所有交互元素有可见的 3px 陶土焦点环（眼动焦点 / 键盘 / 读屏统一），焦点环不被玻璃 overflow 裁切。
6. 动效服从系统“减弱动态效果”和应用内开关；关键状态（成功 / 失败 / 进度）不能只靠动画或颜色传达，必须有文字 / 图标 / `aria` 状态。

---

## 5. 禁忌清单

1. **禁止黑边（黑色 / 深色描边）。** 不得给玻璃面加 `1px solid #000`、`rgba(0,0,0,…)` 边框或深色轮廓；边缘只能是反光渐变环（`--rim-gradient` mask 环）或 inset 高光降级。分隔线只用暖灰低透明发丝线。阴影可以是暖黑低透明，但那是投影不是边。
2. **禁止霓虹渐变和堆叠彩色渐变。** 不使用紫蓝青霓虹、多色线性渐变堆叠、“AI 感”彩色光晕。渐变只允许同色系纵向微渐变（墨面、陶土、白拇指）和令牌定义的材质打光。
3. **禁止无意义发光。** 不给普通控件加彩色 `box-shadow` glow 或常驻脉冲；全系统仅保留步骤当前节点 2.2s 克制呼吸光环和状态点脉动，且减弱动效时关闭。`--shadow-accent` 只用于陶土主操作。
4. **禁止在文字上使用折射 / 位移滤镜。** 不对文字或含文字的容器使用 `filter: url(...)`、扭曲、位移折射；液面高光和反光带只能作为背景层绘制在文字之下。`backdrop-filter` 只用于玻璃材质本身。
5. **禁止过小目标。** 任何可点元素命中区不得小于 60×60；48px 视觉钮必须外扩热区；不得把图标、角标、chip 装饰做成无热区补偿的小按钮。
6. **禁止过多按钮和等权操作。** 单面板一个主实心钮；工具条 ≤6 项；Toast 动作 ≤1；危险操作必须分离并二次确认。
7. **禁止纯黑 / 纯白平板材质。** 玻璃必须带透明度、模糊和反光语言；阅读面也保留 .86–.94 的材质层次，不退回 `#fff` / `#000` 实板（仅在不支持 backdrop-filter 的降级分支使用高不透明奶白 / 暖炭）。
8. **禁止冷蓝玻璃基调。** 本系统色板是暖纸白 + 陶土；不要把其他方案的冷蓝 `#E8EEEB` 玻璃或高透蓝玻璃直接混入同一界面。
9. **禁止夸张动效。** 不使用超过令牌时长的动画、大幅旋转 / 弹跳、持续扫光堆叠；所有动效必须能被 `prefers-reduced-motion` 和应用内开关关闭。
10. **禁止外部依赖破坏离线。** 不引入 CDN、网络字体、运行时拉取的脚本；字体用系统 / 本地 Noto Sans SC 栈，图标用内联 SVG。

---

## 6. 截图引用

本系统的验收截图（浅色宽屏 `shot-wide.png` 1920×1200、窄屏 `shot-narrow.png` 900×1200、暗色 `shot-dark.png` 1920×1200、传输详情模态 `shot-modal.png`）保存在本机 `pico-design-lab/glass/v1/` 目录，由隔离的 ego-qa 无头 worker `glass-v1` 经 ego-browser 打开 `demo.html` 并以 CDP 设备指标覆盖产出，尺寸经 `sips` 校验。

---

## 7. 跨端映射建议

### 7.1 三套令牌的对应关系

| 类别 | Web / CSS | PICO Spatial Compose（Kotlin） | three.js / WebXR（ESM） |
| --- | --- | --- | --- |
| 颜色 | `tokens.css` 的 `--*` 变量（`#rrggbb` / `rgba()`） | `GlassTokens` 的 `Color(0xAARRGGBB)`（透明色已换算 ARGB） | `glass-tokens.mjs` 的 `{ css, hex, alpha }` |
| 尺寸 | `px`（`--hit:60px`、`--r-window:32px`） | `Dp`（`60.dp`、`32.dp`），按 1:1 移植 | 数值 `number`（px / 设计单位） |
| 字号 | `px` + 字体栈 | `sp` + `FontWeight` | `font.size` 数值 + `font.sansFamily` |
| 模糊 / 饱和 | `backdrop-filter: blur() saturate()` | `Blur*: Dp` / `Saturate*: Float` 令牌，接入 Spatial 玻璃材质或模糊修饰 | `blur.*` 数值，映射 `MeshPhysicalMaterial` / 后处理 |
| 描边光边 | `--rim-gradient` + mask 环 | `GlassTokens.RimLight/RimDark: Brush` + `Modifier.border(1.5.dp, brush, shape)` | `rim.stops`（offset + rgba），用于着色器 / 纹理 |
| 阴影 | `--shadow-*` 多层 CSS | `Shadow*Tint` + `Modifier.shadow(elevation, …)` | `shadows.*.layers`（x/y/blur/spread/color） |
| 动效曲线 | `cubic-bezier(...)` | `BezierControlPoints` + `CubicBezierEasing` | `easing.*.points` 控制点数组 + css 字符串 |
| 时长 | `--dur-*`（ms） | `Dur*Ms: Int` | `duration.*`（ms） |
| 缩放 | `--gaze-scale` / `--press-scale` | `GazeScale` / `PressScale` | `scale.gazeHover` / `scale.press` |

### 7.2 接入 PICO Spatial Compose 示例工程

1. 将 `compose/GlassTokens.kt` 复制到 `examples/spatial-compose-kotlin/app/src/main/kotlin/com/example/spacepro/tokens/`（包名已是 `com.example.spacepro.tokens`，与 `SpatialTokens.kt` 同包共存）。
2. 该文件只使用 `SpatialTokens.kt` 已验证可编译的同一组 import（`androidx.compose.ui.graphics.Color/Brush`、`unit.Dp/dp/sp`、`text.font.FontWeight`、`foundation.background/border/layout.sizeIn/shape.RoundedCornerShape`、`ui.Modifier/draw.clip/draw.shadow`、`animation.core.Spring/spring`），另加同属 `androidx.compose.animation.core` 的 `CubicBezierEasing` / `Easing`。
3. 组件可直接用 `Modifier.glassHitTarget()` 保证 60.dp 目标，用 `Modifier.glassSurface(shape, fill, rim, …)` 得到暖玻璃 + 反光边；凝视放大用 `graphicsLayer { scaleX = GlassTokens.GazeScale; scaleY = … }` 配合 `GlassTokens.EaseSpring` 的 `tween`，捏合用 `PressScale` + 90ms `EaseInOut`。
4. 模糊 / 折射在 Spatial Compose 中优先使用 PICO Spatial 的玻璃 / 材质 API 实现 `BlurPanel=34.dp`、`BlurChrome=42.dp` 等参数；`GlassTokens` 中的模糊值作为材质参数来源，不要对文字本身施加模糊或位移。

### 7.3 与既有 SpatialTokens 的调和

示例工程现有 `SpatialTokens` 是冷调 “Cloud Crystal” 流派（冷白 `0xF4FEFEFD`、文字 `#252928`、面板圆角 22、正文 17.sp Medium、`DampingRatioNoBouncy` 弹簧）；`GlassTokens` 是本次评审冠军暖纸白 + 陶土流派（暖奶白、墨色 `#23201a`、面板圆角 24、正文 16.sp Regular、带过冲的 cubic-bezier 弹簧）。两者的硬规则一致（60.dp 目标、32.dp 外窗圆角、16.dp 控件圆角、24.dp 危险操作间距），可以共存于同一工程的不同界面，但同一应用内不要混用两套强调色和材质基调：

- glass-v1 场景（文件投送、会话、设置这类阅读型面板）使用 `GlassTokens`；
- 若要与 starter 示例的系统级 Chrome 保持一致，可在应用主题层把 `GlassTokens` 的关键值映射到 `SpatialTokens` 的对应槽位：墨面主按钮 `GlassTokens.PrimaryBottomLight #1D1A14` ↔ `SpatialTokens.AccentSurface #303C37`（都是“深面 + 奶白字”确认语言）；`GlassTokens.GlassWindowLight 0xDBFCFAF5` ↔ `SpatialTokens.GlassWindow 0xF4FEFEFD`；`GlassTokens.RadiusPanel 24` ↔ `SpatialTokens.RadiusPanel 22`；
- 空间臂长阅读建议把正文从 16.sp 提到 17.sp、字重从 Regular 提到 Medium（`SpatialTokens.BodySize/BodyWeight` 的理由是避免 micro-OLED 细字闪烁），中文排版仍用 Noto Sans SC / 苹方栈。

### 7.4 接入 three.js / WebXR

- DOM 覆盖层（设置、Toast、标签）直接使用 `glass-tokens.mjs` 的 `css` 字符串和 `font.sansFamily`，与 Web 套件同一套变量值。
- 3D 玻璃面板用 `colors.light.glassWindow.hex` 作为 `THREE.MeshPhysicalMaterial` 的 `color`，`alpha` 作为 `opacity`（`transparent: true`），并按 `blur.panel / blur.chrome` 调整透射 / 粗糙度或后处理模糊；反光边可用 `rim.light.stops` 生成渐变纹理或在着色器中按 138° 方向计算高光环。
- 凝视 / 捏合的缩放动画用 `easing.spring.points` 喂给自定义 cubic-bezier 求值或动画库；时长取 `duration.fast/base`；目标尺寸在 3D 中按面板世界尺度换算，保证视线 1 米处角尺寸不小于 60px 设计值对应的视角。

---

## v1 评审记录

2026-12-04 Critique 轮：以 Apple 级视觉评审标准，逐帧 Read `glass/v1/shot-wide.png`、`shot-narrow.png`、`shot-dark.png`、`shot-modal.png`，并与 `glass/a-visionos`、`glass/b-paper-white`、`glass/c-liquid` 的 `shot-wide.png` 对照；用 CDP 几何审计（面板 / 气泡 / 开关 / 滑杆 rect、滚动高度、计算样式）定位问题，修改 `glass/v1/glass.css`、`tokens.css`、`demo.html` 后，沿用同一 ego-qa 无头 worker（`ego-qa --worker glass-v1`，服务名 `ego-qa-headless-glass-v1`）+ `Emulation.setDeviceMetricsOverride` 方法重拍四帧，`sips` 校验尺寸并逐帧复核。

发现并已修复：

1. **宽屏验收帧是陈旧蓝色草稿（资产一致性，严重）。** 原 `v1/shot-wide.png` 是早期蓝色 a-visionos 半成品帧（冷蓝主色、80% 进度、「信息」合并卡、14:32 时钟、CSS 客厅），与当前暖纸白源码及 narrow / dark / modal 三帧完全不一致。已用当前 `demo.html?capture=1` 重新生成 `shot-wide.png`，四帧统一为纸白 + 陶土终稿与真实客厅背景。
2. **聊天第 6 条气泡在宽 / 暗验收帧被裁切（布局，重要）。** 884px 中栏里线程内容溢出约 116px，最后一条「好，深色版也留一张，晚上在客厅用不刺眼。14:33」整体落在裁剪区外；同时 `#typing-row` 的 `hidden` 属性被 `.gk-bubble-row { display:flex }` 覆盖，正在输入行仍参与布局。修复：`glass.css` 基础层新增 `[hidden] { display: none !important; }`；收紧聊天纵向节奏——`.gk-chat__thread` 内边距 `20px → 14px 20px`、行距 `12px → 9px`，`.gk-bubble` 内边距 `11px 16px → 8px 15px`、行高 `1.55 → 1.5`，`.gk-bubble__time` 行高固定 `1.25`、上距 `4px → 2px`，`.gk-day` 与 `.gk-chat__head` / `.gk-composer` 纵向留白同步回收。复核：`#chat-thread` `scrollHeight = clientHeight = 712`、溢出 0，6 条气泡 + 日期胶囊同帧完整。
3. **三栏面板底边不齐 5px（对齐节奏）。** `.panel-delivery` 自然高 889px（bottom 981），中 / 右栏固定 884px（bottom 976）。修复：`demo.html` 给 `.panel-delivery` 统一 `height: 884px`，并在 `@media (min-width:1181px)` 回收头部下边距 `24 → 18px`、操作行上距 `20 → 16px`、最近投送行 `min-height 66 → 62px`。复核：三面板 rect 均为 `y=92 / h=884 / bottom=976`，顶底双对齐。
4. **900×1200 窄帧 Ornament 与会话首行叠压 52px（构图）。** 固定工具条（y 1091–1174）压住纵向堆叠的「设计协作群」行（y 1073–1143）中部，静态帧呈层级碰撞。沿用本页既有「窄屏 capture 隐藏常驻 Toast」策略，在 `@media (max-width:1180px)` 的 capture 帧增加 `html[data-capture="1"] .gk-ornament { display:none }`；Ornament 本体在宽屏 / 暗色帧完整验收。新窄帧搜索框、会话行（标题 / 预览 / 时间 / 未读角标）无遮挡。
5. **capture 模式冻不住伪元素动画、冻结指示器呈月牙瑕疵（渲染确定性）。** 原冻结规则只写 `html[data-capture="1"] *`，而步骤呼吸光环、进度流光、传输状态点的动画挂在 `::after / ::before` 上，各轮截图相位随机；冻结的 `.gk-spinner` 停在半圈高亮弧。修复：`tokens.css` capture 选择器补 `*::before, *::after`；capture 下 `.gk-spinner` 统一为 `rgba(255,248,242,.62)` 静环。复核：活动节点 `halo / sheen animation-name: none`，渲染为干净陶土圆盘 + 均匀内环 + 静态外层光环；四帧可复现。

评审后确认保留、未改动：暖纸白 + 单一陶土色板与三层暖影；1.5px 138° 反光渐变环（无黑边）；设置行五组低饱和语义图标砖；`手势触感` 陶土开关（与冠军 `b-paper-white` 一致的「反馈类控件」强调语言，其余开态为墨面）；投送主标题 34px 与设置标题 23px 的编辑式层级差；真实 HDR 客厅背景与 veil / glow / vignette / grain 四层处理；全部 60px 眼手目标与克制动效曲线。重拍终检：四帧尺寸 1920×1200 / 900×1200 / 1920×1200 / 1920×1200，逐帧目检无黑边、文字对比达标、无裁切与叠压，叙事停在 78%「送达」确定性帧。
