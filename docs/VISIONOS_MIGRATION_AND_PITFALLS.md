# 从 visionOS 1–27 到 PICO Space Pro：空间应用迁移拆解、审美体系与 12 项实战避坑指南

> **文档定位**：本文面向在 **PICO Space Pro**（`B3110` / `SM8850P` + `PICO Luna` / Android 16 / PICO OS `6.3`）上构建原生空间应用（Spatial Compose `6.3.4`、Unity `6.3.2` + Spatial Adapter `6.3.0`、WebSpatial Chromium `M138`、OpenXR）的团队。  
> **参考基线**：综合 Apple **visionOS 1 → 2 → 26 → 27**（2024–2026）的真实用户与开发者反馈、12 款代表性应用界面拆解，以及 PICO OS 6 **Cloud Crystal** 设计体系与真机能力实测。

---

## 一、visionOS 1–27 演进脉络：空间 UI 是如何“做减法”的？

2024 年初 Apple Vision Pro 上市后，空间应用经历了从“把 iPad 浮在空中”到“真正为空间注意力与人体工学重塑”的四代演进：

| 阶段 | 核心特征与平台能力变化 | 对空间应用设计范式的决定性影响 |
| :--- | :--- | :--- |
| **visionOS 1（2024）** | Glass 玻璃窗口、Leading 侧边 TabBar Ornament、眼动注视 + 捏合、`60pt` 命中热区、Window / Volume / Immersive Space 三分模型 | 确立“视线只负责瞄准、捏合负责提交”的交互基石；但也暴露了虚拟键盘折磨、悬停噪音（Hover Spam）、窗口杂乱与重头显 30–45 分钟疲劳等首波痛点 |
| **visionOS 2（2024–2025）** | 新增轻扫手势（翻掌看主屏/电量）、TabletopKit 桌面锚定框架、超宽 Mac Virtual Display、改进 Safari 空间媒体播放 | 应用从“孤立浮窗”走向“贴合桌面与真实物理工作流”，并倒逼效率应用收敛常驻控件 |
| **visionOS 26（2025–2026）** | **Liquid Glass** 统一功能层材质、**3D Spatial Widgets**（贴墙/贴桌持久锚定，`.glass` / `.paper` 纹理、远近距离自适应可读性）、房间级窗口持久化、PSVR2 Sense 6DoF 手柄支持 | 明确区分**功能层（玻璃折射/高光）**与**内容层（克制底板/高对比文字）**；空间持久化从“锦上添花”变成默认预期 |
| **visionOS 27（2026+）** | 进一步强化多窗口空间布局回忆、语音/意图优先操作与低视觉噪音的共享空间协作 | 生态彻底达成共识：**空间计算最稀缺的不是像素或算力，而是用户的眼部耐力、颈部舒适度与瞬时注意力** |

**对 PICO Space Pro 开发者的直接启示**：不必重走 Apple 生态 2024–2025 年的试错弯路。PICO OS 6 在起步阶段就已经原生提供 **Shared Space / Full Space 架构**、**Cloud Crystal** 材质系统、**WebSpatial Chromium M138 零壳运行时**、**ETAF 眼动跟焦**、**`<10ms` VST 彩透** 与 **294 项系统 App Functions**——把 visionOS 三年沉淀下来的设计定论直接落成工程规范，就能做出第一梯队的空间体验。

---

## 二、12 款 visionOS 标杆与反面案例迁移拆解

以下按“第一方效率 → 独立精品 → 企业沟通 → 扁平 SaaS 反面教材 → 空间原生 3D 标杆”五类拆解代表性应用，并提炼可直接复用到 PICO OS 6 的架构动作：

| 应用 | 类别 | 核心空间化策略与亮点 | 暴露的摩擦或反面教训 | PICO Space Pro 直接复用策略 |
| :--- | :--- | :--- | :--- | :--- |
| **Safari** | 系统浏览器 | 地址栏与导航彻底外挂为顶部/底部轻量 Ornament；网页内容退为单一干净主画布；支持全景/视频一键升格沉浸观看 | 传统 2D 密集网页小链接在眼动下仍极易误点；多标签横向堆砌易造成眼球高频扫视疲劳 | 使用 **Space Web App Runtime (`M138`) + `app.webmanifest`** 将核心高频站点升级为无框 WebSpatial 应用（`baseplate_visibility: "hidden"`），主窗只留单一底部胶囊控制条 |
| **Mail** | 系统邮件 | 经典三栏（收件箱/列表/正文）拉开列宽与行距，采用玻璃背板与清晰亮度层次区分选中态，而非生硬分隔线 | 写长邮件时虚拟键盘输入体验断层，回复动线过长 | 保留“列表 + 正文”双栏或折叠侧栏；把回复收敛为 **语音听写 + 3 枚情境快捷芯片（1-Tap）**，重编辑交给物理键盘透视或 `PICO Connect` |
| **Notes** | 系统笔记 | 左侧文件夹列表可收起，画布留白克制，单窗聚焦单一文档，避免工具栏喧宾夺主 | 富文本格式栏在密集排版时按钮间距容易逼近眼动误触边缘 | 格式工具收进**单枚紧凑底部胶囊 Ornament**（默认只暴露 3–5 项高频动作，高级项折叠至二级弹出面板） |
| **Things 3** | 独立效率标杆 | **公认的“静穏（Calm）空间效率”天花板**：摒弃 iPad 原样放大，重做超大行高与 `>=60pt` 勾选热区，子视图通过清晰层级深度与轻量玻璃展开，视线扫过零视觉跳动 | 极度克制意味着新用户初次需要习惯用“看 + 捏合”代替复杂拖拽 | 效率类/清单类应用直接对标 Things 3：**去边框、去分割线、加大勾选热区与留白、一次只聚焦 1 个当前任务流** |
| **Fantastical** | 独立日历标杆 | 善用空间宽画布提供月/周/日舒展视图，侧边垂直导航栏外置，自然语言输入与多窗日程看板可以“挂在墙上/桌旁”常驻 | 视图元素过多时若不分级，远距离余光容易显得信息过载 | 在 Space Pro 上用 `Form.Planar` + `WorldTrackingManager` 空间锚点做“可远观亦可近读”的日程/看板，远距离突出大号字重指标，近看再展开明细 |
| **Slack** | 企业沟通 | 把多频道/线程拆成并排空间窗，视线轻扫即可多线巡检，窗口圆角与系统玻璃材质一致 | 保持了较多桌面端窄侧栏与密按钮图标（表情/线程操作区偏小），长对话回复重度依赖键盘 | 在 PICO OS 6 聊天/协作客户端（如飞书/社区工具）中**强制折叠左侧窄轨**、把消息高频反应做成大号胶囊浮层、提供语音转文字 + 一键确认发送 |
| **Microsoft 365** (`Word`/`Excel`/`PPT`/`Teams`) | 办公套件 | 依托超宽视野呈现文档与表格；PPT 支持空间演讲排练；Teams 结合空间音视频与共享画布 | 早期版本把桌面 Ribbon（功能区）密排按钮搬进空间，导致眼动选中困难、工具栏占用过多有效视野 | **严禁移植桌面 Ribbon**：把 80% 低频格式功能折叠进按需呼出的 Inspector 子面板，主视野留给文档与画布本身 |
| **Zoom** | 视频会议 | 参会画面独立悬浮且可自由摆位，与资料窗并行互不遮挡，空间音频按窗口方位发声，3D Persona 提供自然眼神交流 | 会议控制栏常驻底部遮挡画面，且系统音频路由配置不当易引入回声 | 控制条采用**单条自动淡出胶囊 Ornament**；投屏/上会严格遵守静音回环规则（人声独立麦克风、视频源静音、严禁抢占 `STREAM_MUSIC`） |
| **Notion / Linear** *(扁平移植反面剖析)* | 现代 Web/SaaS | 桌面端以极致键盘快捷键与极高信息密度闻名 | **直接搬上头显的三大灾难**：<br>1. **微缩热区与悬停地狱**：Notion 左侧 `⋮⋮` / `+` 拖拽柄仅 ~20px 且重度依赖 `:hover` 显隐，眼动扫视导致整页不断闪烁（Hover Spam）且几乎无法准确捏合；<br>2. **黑灰实心块压迫**：深色不透明多级侧边栏 + 密集细线表格在透视视野里像一块“沉重的黑色砖块”，破坏 VST 空间通透感；<br>3. **快捷键失效**：依赖 `Cmd+K` / `C` / `L` 的交互在无实体键盘时效率雪崩 | 重构为**阅读态 / 轻操作态分离**：<br>• 取消悬停显隐微手柄，改用选中条目后的**底部单一上下文胶囊**；<br>• 去掉多层深色不透明背景，改用单层 Cloud Crystal 玻璃；<br>• 把 `Cmd+K` 替换为**单按钮语音命令 + Top 5 快捷动作芯片** |
| **JigSpace** | 空间原生 3D 标杆 | 把复杂机械/产品（如 F1 赛车、引擎）以 1:1 或微缩模型摆进真实房间，双手捏拉直接爆炸拆解，标注浮签贴合零件而非堆在 2D 框里 | 3D 场景复杂时若缺少清晰步骤引导，用户容易迷失在自由操作中 | 用 Space Pro `Form.Volumetric` + `SpatialView` + `AttachmentPanel`（或 Unity Spatial Adapter）实现“实体 3D 主角 + 贴体轻标注 + 底部单一步进胶囊” |
| **djay** (`Algoriddim`) | 空间原生交互标杆 | 直接在面前生成具有真实实体纵深的 3D 唱盘与混音台，支持近距离直接触碰搓盘/推子，并可渐进切入沉浸舞池环境 | 纯空中悬臂操作超过 10 分钟容易出现“大猩猩手臂”疲劳 | 近距交互严格限制在舒适工作桌面高度（可依托真实桌面），并同步提供**眼动+捏合 / 6DoF 手柄**低疲劳替代模式 |
| **Sky Guide** | 空间沉浸标杆 | 让天花板与房间自然溶解进满天星图，UI 控件极致透明克制、仅在需要检索时浮现，把 95% 视野留给内容与空间本身 | 全空间沉浸下若缺少清晰“退出/回透视”入口，新手容易产生方向迷失 | 遵循 **Mixed → Progressive → Full** 渐进沉浸阶梯，永远保留一键回透视/退出按钮，且利用 Space Pro `<10ms` VST 保证现实世界随时平滑融入 |

---

## 三、如何实现“简洁、优雅、大气”：Cloud Crystal 量化设计法则

所有顶流空间应用之所以看起来**简洁（无视觉噪音）、优雅（物理材质与比例自洽）、大气（视野舒展有呼吸感）**，背后不是玄学，而是可写进代码审查与自动化 Linter 的硬性工程规范：

```mermaid
flowchart LR
    Rail["Leading Vertical Rail\n(Collapsed by default, <=3-5 views)\nTabBarPlacement.Left + followViewpoints"]
    Canvas["Primary Content Canvas\n(Single-Layer Cloud Crystal Glass)\nConcentric Radii + >=17dp Medium+ Type"]
    Pill["Single Compact Bottom Pill Ornament\n(3-5 Contextual Primary Actions)\n>=60dp Hit Targets · >=16dp Gaps"]
    Rail --- Canvas
    Canvas --- Pill
```

### 1. 控件退场（Chrome Evacuation）
- **左轨外置导航**：主导航离开窗口内部，放入**前导垂直导航轨（Leading Vertical Rail）**——在 Spatial Compose 中使用 `TabBarPlacement.Left` 配合 `followViewpoints`；顶层视图严格控制在 **3–5 个以内**，默认收起为简洁图标，仅在需要时平滑展开文字标签。
- **底部单一紧凑胶囊（Single Compact Bottom Pill Ornament）**：将当前语境最核心的 3–5 个操作收纳进一条悬停于窗体下沿的胶囊 Ornament。
- **反例红线（对应官方 `CE-004` / `CE-012`）**：禁止在同一视图同时出现双标题栏、顶部常驻多排工具栏、或重复的层级导航条。

### 2. Cloud Crystal 材质取代描边与实心块
- **单层通透玻璃**：主窗口采用系统原生 **Cloud Crystal** 半透明材质（Spatial Compose：`Modifier.backgroundMaterial(...)`；WebSpatial：`--xr-background-material: thin | translucent` 且在 `app.webmanifest` 设置 `baseplate_visibility: "hidden"`），让环境光线与真实透视自然参与层次构建。
- **用亮度与 Z 轴深度替代 `1px` 分割线**：不要在玻璃表面到处画高对比实线边框或叠加多层不透明深色背板（反例 `CE-001`）。卡片分组靠**微弱亮度阶梯（Tonal Surface）**、**留白间距**和适度 **Z 轴抬升（`--xr-back`）**建立清晰纵深。
- **同心圆角（Concentric Radii）**：严格遵循 `R_inner = max(8dp, R_outer - padding)`。例如外窗圆角 `28dp`、内边距 `12dp` 时，内部卡片圆角应为 `16dp`，胶囊按钮用全圆角（`50%`）。嵌套圆角不同心是空间 UI 显得“廉价拼凑”的最常见元凶。

### 3. 人体工学硬指标（可直接写入 Lint 规则）

| 设计维度 | 最低硬门槛（Space Pro / OS 6） | 推荐值（旗舰体验） | 工程原因 |
| :--- | :--- | :--- | :--- |
| **交互热区（Hit Target）** | **`>= 60 × 60 dp`**（含不可见响应扩展区） | `64 × 64 dp`（主操作胶囊高度 `56–64 dp`） | 抵消人眼微扫视（Micro-saccade）与追踪抖动，避免反复误捏 |
| **常规控件间距** | **`>= 16 dp`** | `16–20 dp` | 防止视线落点在相邻按钮边界来回跳变 |
| **破坏性操作隔离** | **`>= 24 dp`** + 二次确认或长按确认环 | 独立分区 + `1.0–1.2s` 长按确认 | 避免一眼误看 + 习惯性轻捏造成不可逆删除/断连 |
| **正文字号与字重** | **`>= 17 dp`，`Medium`（500）及以上** | 标题 `22–28 dp SemiBold`，正文 `17–19 dp Medium`，行高 `1.4×` | Micro-OLED 亚像素与 Pancake 镜片边缘色散会让 `12–14dp Regular/Light` 细笔画发虚闪烁 |
| **默认生成视距与仰角** | `1.5 m – 2.0 m`（Planar 默认 `1.75 m`） | 略低于视线水平 **`-5° ~ -10°`** | 保持颈椎自然放松，避免仰头看天花板式窗口 |
| **窗口信息密度** | 单窗聚焦 1 个核心任务 | 留白率 `>= 30%`，单行宽度 `45–65` 字符 | 防止在 `105° × 85°` 视场内产生眼球高频大幅折返 |

### 4. 零悬停噪音（Zero Hover-Spam）与声触克制
- **眼动 ≠ 鼠标光标**：人眼阅读页面时会自然扫描每个标题与按钮。若每次视线掠过都触发弹窗 Tooltip、按钮大幅缩放、列表抖动或“嘀嗒”音效，不出 3 分钟用户就会产生强烈焦躁。
- **PICO OS 6 机制对齐**：WebSpatial 在底层已严格执行注视隐私保护——未捏合确认前**不派发** `:hover` 与 JS `pointerenter`，仅在捏合瞬间同步触发 `pointerover/enter/down`；在 Spatial Compose / Unity 原生开发中同样应只使用系统级轻量亮度微抬反馈，**音效与手柄震动仅在明确的锁定（Lock）或提交（Commit）瞬时触发**，并始终提供显眼静音开关。

### 5. 语音 + 一键优先（Voice + 1-Tap First）
- **永远不要在打开界面时自动弹键盘（禁止 `autoFocus`）**：虚拟键盘遮挡半数视野，是空间应用的头号体验杀手。
- **输入优先级金字塔**：`1-Tap 情境快捷芯片 / 系统状态切换` > `语音输入 / App Functions 意图触发` > `物理蓝牙/桌面键盘透视（PICOKeyboardTrackingManager）` > `空间虚拟键盘（最后兜底）`。

---

## 四、Apple Vision Pro 上市后 12 项真实踩坑（2024–2026）与 PICO Space Pro 工程解法

以下 12 项均来自 2024–2026 年 Apple Vision Pro 真实上线后的开发者复盘与长期佩戴痛点，并给出在 **PICO Space Pro** 硬件与 PICO OS 6 技术栈上的精确落地解法：

### 坑 1：前置重压导致的 30–45 分钟佩戴疲劳与颈部酸痛
- **Vision Pro 真实痛点**：600–650g 重量集中于面部前额与颧骨，大量用户 30–45 分钟后即产生压痕与颈椎不适，导致应用单次停留时长被物理天花板锁死。
- **Space Pro 硬件底座 + 工程解法**：
  - 硬件端采用 **264g 分体式头显**（镁铝合金+碳纤维+凯夫拉）+ **390g 外置计算主机**（7000mAh / 54.32Wh，10 芯 100Gbps 4.2mm 聚合光纤直连），从物理重心大幅延长舒适佩戴时长；
  - 软件端仍需遵守舒适区摆放：Planar 窗口遵循默认 **`1.75m`** 视距、内容视觉重心置于水平视线偏下 `-5° ~ -10°`，高频操作不要求大幅转头（控制在水平 `±30°` 舒适视野内）。

### 坑 2：视疲劳、睫状肌酸胀与近距透视对焦模糊（VAC / 定焦局限）
- **Vision Pro 真实痛点**：固定焦平面光学与持续高对比纯白画面叠加，易引发眼干与视觉辐辏调节冲突（VAC）；同时定焦 VST 相机在近距离看手机屏幕、电路板或纸质小字时容易虚焦。
- **Space Pro 硬件底座 + 工程解法**：
  - 充分利用 Space Pro 双 `1.35"` `3840×3552` Micro-OLED（**40 PPD / 中心 >45 PPD**）与 **ETAF 眼动对焦透视**（`TLens` 压电镜片，单次对焦响应 `~1ms`、全链路 `<40ms`），近看物理桌面/设备细节依然清晰；
  - UI 禁用大面积刺眼 `#FFFFFF` 纯白底板和极端黑底纯白高反差文字，统一使用 Cloud Crystal 柔光透底 + **`>=17dp Medium+`** 字重，并避免让用户频繁在极近（`<0.5m`）与极远（`>4m`）两个焦点之间快速切换。

### 坑 3：点石成金误触（Midas Touch）、眼动漂移与 Hover-Spam 焦虑
- **Vision Pro 真实痛点**：窄按钮、密列表和过于激进的 `:hover` 预览让用户“看一眼就乱跳、一捏就点歪”，误删或误关窗口屡见不鲜。
- **Space Pro 工程解法**：
  - 强制执行 **`>=60dp` 热区 + `>=16dp` 间距**；破坏性动作（删除/断开/重置）**`>=24dp` 隔离 + 长按确认环（Hold-to-Confirm）**；
  - WebSpatial 遵循原生捏合派发机制，不依赖鼠标 `:hover` 显示必需操作；Compose/Unity 禁止在 gaze-enter 上挂音效、Toast 或弹出菜单。

### 坑 4：空中戳虚拟键盘折磨与启动 `autoFocus` 陷阱
- **Vision Pro 真实痛点**：无触觉反馈的空中虚拟键盘输入极慢且累手；许多移植来的 Web/Android 表单一打开就自动聚焦输入框，直接炸出半屏虚拟键盘挡死视野。
- **Space Pro 工程解法**：
  - 明确禁用启动时和切换 Tab 时的 `autoFocus`；
  - 优先采用 **语音输入 + 预设芯片 + PICO OS 6 `294` 项 App Functions**（如 `clipboard` / `input` / 语义快捷执行）减少敲字；
  - 对重度编码/写作场景，接入 `PICOKeyboardTrackingManager` 与 OpenXR **`XR_PICO_keyboard_passthrough_state`** 实现物理键盘局部透视，或通过 `PICO Connect` 复用桌面键鼠。

### 坑 5：“大猩猩手臂（Gorilla Arm）”与强迫空中直触
- **Vision Pro 真实痛点**：部分从移动端/VR 迁移的应用把面板放得太近或要求用户长时间抬手在空中直接点按、拖拽，几分钟就手臂酸麻。
- **Space Pro 工程解法**：
  - 默认以**远场间接眼动 + 垂手轻捏**为主交互（双手可自然搭在腿上或桌面）；
  - 为高频精准操控提供无缝多模态降级：**眼手自然交互 → PICO Space 6DoF 空间手柄 → 蓝牙/USB 鼠标键盘（`XR_ANDROID_mouse_interaction`）**；
  - 仅在 `<0.6m` 桌面级立体道具（如 3D 混音台、零件拆解）上启用直接手触，且始终保留远场操作等效入口。

### 坑 6：多窗雪崩、顶栏臃肿与“空间失忆症（Spatial Amnesia）”
- **Vision Pro 真实痛点**：用户打开 6–8 个应用窗后整个房间变得凌乱不堪，走动或重启后原本摆好的工作台布局丢失，每次都要重新手摆一遍。
- **Space Pro 工程解法**：
  - 单应用克制子窗数量，核心工具走“左轨 + 底部胶囊”收束，不乱弹独立弹窗；
  - 利用 SensePack **`WorldTrackingManager`**（本地单应用支持最多 **1024 个持久空间锚点**，对应 `XR_EXT_spatial_anchor` / `XR_EXT_spatial_persistence`）记住工作区物理锚位；
  - 利用系统 `com.picoxr.worldspace` App Functions（`set_window_*` 系列）提供一键工作区预设（如编码 / 会议 / 专注模式）。

### 坑 7：实心不透明“黑砖窗口”撕裂混合现实临场感
- **Vision Pro 真实痛点**：直接沿用深色模式不透明卡片或叠加多层背板的应用，把周围真实环境割裂成杂乱的黑块，不仅压抑，还容易让用户忘记周围真人与桌角。
- **Space Pro 工程解法**：
  - Space Pro 的 **PICO Luna 五大引擎**实现了 **`<10ms` 光子到光子 VST 低延迟彩透**，应用应顺势融入真实环境而非对抗它；
  - 严格遵守 `CE-001`（单一 Cloud Crystal 玻璃承载面，禁止多层实心背板叠罗汉）；Full Space MR 场景合理结合 **`XR_BD_composition_layer_vst_mask`**、**`XR_PICO_arm_seethrough_effect`** 与 **`XR_PICO_human_awareness_setting_state`**，保证真实双手与靠近的同事自然可见。

### 坑 8：Shared Space 与 Full Space 生硬切换导致晕动与失控
- **Vision Pro 真实痛点**：明明只需要一个小 3D 预览，应用却粗暴独占整个 Immersive Space，瞬间把用户正在看的文档、聊天和桌面全踢没了，引发强烈打断感。
- **Space Pro 工程解法**：
  - 遵循**“默认 Shared Space，必要才进 Full Space”**铁律：信息界面用 `Form.Planar`，局部 3D 对象用 `Form.Volumetric`（或 WebSpatial `<Model>` / `<Reality>`），让用户与多窗口和谐共存；
  - 仅在确实需要 SensePack / TrackingPack（`SPATIAL_DATA`、`HAND_TRACKING`、`EYE_TRACKING`）或全沉浸场景时切换 `DefaultStage`，且优先从 `Mixed`（style `1`）→ `Progressive`（style `2`）平滑过渡，永远提供一键退回入口（`CE-011`）。

### 坑 9：单虚拟屏桌面天花板与封闭外设接口限制
- **Vision Pro 真实痛点**：Mac Virtual Display 长期受限于单块虚拟屏，且消费版机身无开放数据口，即便购买 $299 Developer Strap 仍对通用 UVC 采集卡、USB MIDI、有线手柄和外置设备重重设限。
- **Space Pro 工程解法**：
  - 桌面协作应用与工作流可直接围绕 **`PICO Connect` 多虚拟屏（`pico_connect.add_screen`）**、**全功能 USB-C Host**（内核已验证 `CONFIG_USB_VIDEO_CLASS=y`、`android.software.midi`、`CONFIG_HID_PLAYSTATION=y`）以及外部扩展坞 **`DP_IN0` / `DP_IN1`** 设计“多屏编码 + 零延迟外设/主机屏混排”体验，不要把自身能力人为缩窄到 Vision Pro 的单屏假设里。

### 坑 10：透视相机与原始深度完全封锁，AI 空间应用变成“睁眼瞎”
- **Vision Pro 真实痛点**：消费级 App Store 严格封锁主摄透视帧与原始 LiDAR 深度图（仅企业私有授权可触达部分相机能力），大量空间 AI 助手只能靠手工截图或纯假设编造场景理解。
- **Space Pro 工程解法**：
  - 利用 Space Pro 实机已暴露的 **170 项 OpenXR 扩展**（含 `XR_META_environment_depth` 对应 Sony `IMX611` dToF、`XR_EXT_spatial_mesh_tracking`、`XR_EXT_spatial_plane_tracking`、`XR_PICO_secure_mixed_reality`、`XR_PICO_readback_tensor_{opengles,vulkan}`）；
  - 通过 **SpatialML（LiteRT `.tflite` on Qualcomm Hexagon NPU）** 按隐私等级分流：零泄密端侧视觉走 **SecureMR** 沙箱，需要向应用回传结构化检测框/特征张量时经用户显式授权使用 **Readback（`readbackContentSuspend()`）**，同时在无传感器环境的 Emulator 上保留清晰 Mock 降级。

### 坑 11：轻量空间工具被迫背负沉重原生壳与签名成本
- **Vision Pro 真实痛点**：哪怕只是做一个轻量化空间仪表盘或 Web 协作界面，也必须用 `@webspatial/builder` 打包进 Xcode 工程编译 `.ipa`、配签名证书并过 App Store 审核，迭代周期冗长。
- **Space Pro 工程解法**：
  - PICO OS 6 内置 **Space Web App Runtime（Chromium M138）**，原生支持 `app.webmanifest`（`snake_case` 字段 `xr_main_scene`）**零 APK 直拉运行**；
  - 开发期用 `@webspatial/react-sdk@2.0.0` + `pico-cli url launch --manifest-url ...` 1 秒在头显内拉起多窗 + 3D 空间应用，并用桌面 Chrome `chrome://inspect` 实时热调试；普通 2D 浏览器打开同一 URL 还能通过 `<SpatialBoot>` 自动优雅降级。

### 坑 12：高刷掉帧、音频劫持与“有开无闭”的残缺弹窗流
- **Vision Pro 真实痛点**：复杂 3D 场景无节制堆多边形导致掉帧晕眩；背景提示音或采集工具劫持系统音频路由；子面板打开后缺少明确反馈、取消或错误恢复状态（卡死在半透明空框里）。
- **Space Pro 工程解法**：
  - **帧率与热耗守护**：开启眼动注视点渲染 **ETFR**（`XR_META_foveation_eye_tracked` / `com.pico.xrpermission.ETFR`），目标稳跑 **`72–90 Hz`**；发版前必跑 `pico-cli perf trace record`（Perfetto）与 `pico-cli scene-inspector` 排查过绘与节点泄漏；
  - **音频卫生**：绝不劫持系统 `STREAM_MUSIC`（调试用 `scrcpy` 强制加 `--no-audio`），空间提示音可随时一键静音；
  - **闭环完整（`CE-011`）**：每个独立面板/弹窗必须完整覆盖 `打开 → 执行 → 清晰成功反馈 → 取消/关闭 → 失败可重试恢复` 五态，并为无硬件依赖场景提供 `<10s` 可体验的离线 Demo 模式。

---

## 五、PICO Space Pro 空间应用发版前检查表（Pre-Ship Checklist）

在提交 **PICO Vibe Lab** 或 **PICO Store**（或合并 PR）前，逐项勾选验证：

### A. 视觉美学与 Cloud Crystal 合规（`CE-001`–`CE-016`）
- [ ] **控件退场**：主导航收敛在折叠态前导垂直轨（`<=5` 项），操作收纳进**单条底部紧凑胶囊**；无双标题栏、无常驻顶部多排工具栏（`CE-004` / `CE-012`）。
- [ ] **单层玻璃材质**：采用系统 Cloud Crystal 材质（WebSpatial 声明 `baseplate_visibility: "hidden"`），无多层不透明黑灰背板叠压（`CE-001`）。
- [ ] **同心圆角与视觉呼吸**：内外圆角严格满足 `R_inner = R_outer - padding`，无 `1dp` 密集网格分割线，留白充足，主操作使用高对比实色填充（`CE-010` / `CE-014`）。
- [ ] **清晰文字排版**：所有可读正文 **`>=17dp` 且字重 `>=Medium (500)`**，行高 `>=1.35×`，无刺眼纯白高光块。

### B. 空间人体工学与交互卫生
- [ ] **热区与间距达标**：所有可点击元素含扩展热区 **`>=60×60dp`**，常规间距 **`>=16dp`**，破坏性操作间隔 **`>=24dp`** 并配长按/二次确认。
- [ ] **零悬停噪音**：视线扫过不触发音效、Tooltip 弹窗、布局跳动或 JS 副作用；音效与震动仅在锁定/提交时轻触发，且有显眼静音开关。
- [ ] **无键盘陷阱**：启动与切页不 `autoFocus` 弹虚拟键盘；核心操作支持 **语音 / 1-Tap 快捷芯片**，重输入兼容实体键盘透视。
- [ ] **多模态与闭环**：兼容 `眼动+捏合 → 手势 → 6DoF 手柄 → 键鼠`；每个子面板满足 `CE-011` 完整闭环，无不可滚动区域误报滚动条（`CE-008`）。

### C. Space Pro 平台与二进制工程门禁
- [ ] **原生 APK 合规**：仅打 `arm64-v8a` 64 位架构；全部 `.so` 通过 **16 KB ELF 页对齐（`0x4000`）**校验；包含 `PXRC-Package-R1001` **2–3 层 `1024×1024` Display P3 分层图标**（背景层内切圆内严禁任何透明/半透明像素，须 `alpha == 255` 纯实底且无手工烘焙阴影/高光）。
- [ ] **Manifest 完整**：Spatial Compose 6.3.4+ 使用实验 API 已配 `pico.spatial.use_experimental_api=1`、`configChanges` 完整声明及正确的 `windowcontainer.style`；WebSpatial `app.webmanifest` 键名全为 `snake_case`。
- [ ] **性能、长稳与零泄漏**：实机/模拟器满足冷热启动无崩溃、**30 分钟连续运行零闪退**、无控制台报错、稳态 `72–90 Hz`（已通过 `pico-cli perf trace record` 抽检）；执行 `scripts/zero-leak-audit.sh` 确认零硬编码内网 IP、设备序列号、Token 或内部链接。

---

## 相关仓库文档

- 架构与开发栈选型：[`docs/SPATIAL_DEV_ROUTES.md`](SPATIAL_DEV_ROUTES.md)
- 打包合规、Vibe Lab 与 `CE-001`–`CE-016` 详解：[`docs/DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md)
- 170 项 OpenXR 扩展与硬件传感器实测：[`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md)
- 294 项 PICO OS 6 系统 App Functions 清单：[`docs/APP_FUNCTIONS_CATALOG.md`](APP_FUNCTIONS_CATALOG.md)
