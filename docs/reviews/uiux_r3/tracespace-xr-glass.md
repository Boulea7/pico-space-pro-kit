# TraceSpace 临摹台 视觉评审（uiux_r3 · glass 视角）

- 评审日期：2026-12-04
- 评审对象：`~/Developer/Personal/tracespace-xr`（TraceSpace 临摹台 v0.1.0，Kotlin + PICO Spatial Compose；包名 `io.github.boulea7.tracespace`；公开仓 `https://github.com/Boulea7/tracespace-xr`，本次 `curl` 核验返回 HTTP 200、`gh repo view` 显示 PUBLIC、最近推送 2026-12-04T05:04:13Z）
- 输出文件：`docs/reviews/uiux_r3/tracespace-xr-glass.md`（看板仓 `~/Developer/Personal/pico-space-pro-kit-claude`）
- 任务指定视角：① 白色液态玻璃合规性；② MR 合成示意与真实界面的区分；③ 线稿叠加的可读性；④ 控制台第二窗口的层次
- 实际打开的图像（Read 逐张）：`store/screens/real-library-zh.png`、`real-library-en.png`（均 2240×1640）、`real-calibration-step-zh.png`（2240×1640）、`real-console-adjusted-zh.png`、`real-console-ink-zh.png`、`real-console-locked-zh.png`（均 1240×1440）共 6 张；`store/poster-2560x1440.jpg`、`store/square-poster-1024.jpg`、`store/icon-1024.jpg`；`store/detail-1.jpg` 至 `detail-7.jpg` 全部 7 张及 `store/detail-mr-tracing.jpg`
- 设计基准：`~/Developer/Personal/pico-space-pro-kit-claude/docs/design/GLASS_DESIGN_SYSTEM.md`（Glass v1 白色液态玻璃规范）；被评项目令牌 `app/src/main/kotlin/io/github/boulea7/tracespace/tokens/TraceTokens.kt`（文件头 20-36 行注明四层材质/1.5dp 反光边/暖调阴影移植自 `pico-design-lab/glass/v1/compose/GlassTokens.kt`，色板按 `docs/SPEC.md` §4 冻结为「宣纸暖白 + 墨绿 Jade」语言）；物料管线文档 `store/README.md`、提交清单 `vibelab.yaml`
- 取证方式：逐张 Read 看图；用 Pillow 做尺寸/alpha/外框黑像素扫描与令牌色 WCAG 对比度核算；用带文件名标签的接触表核对多图归属（并行 Read 的图像结果曾出现呈现顺序错位，最终以烘焙标签的接触表与像素裁剪为准）；grep/Read 定位源码与截图测试；只读比对 `app/build/store-screens/` 中 2026-12-04 12:58 全量测试产出的 8 帧。未运行 adb、未重跑 Gradle、未修改 tracespace-xr 仓库任何文件、未推送
- 证据边界：JVM Roborazzi 帧只渲染内部 Compose 内容树（`StoreScreenScreenshotTest.kt:69-79`），Spatial 窗口宿主、Stage 3D 场景与真机透视下的玻璃折射不在帧内；真机 MR 叠加、彩色透视准星与 W1+W2 双窗同屏效果本次无法从本机静态材料验证，标「待核」

---

## 一、总体评分：12 / 15

**一句话结论：这是一套物料工业化程度与标注诚实度都属本轮第一梯队的作品——Glass v1 材质配方在令牌层被忠实移植并换皮为「描图纸 + Jade 墨绿」，六张真实 Compose 帧无文字裁切、关键对比全部达标、锁定态禁用配色经过专门修复，detail-1 的「示意·合成演示，非真机截图」双语徽标是合成图合规标注的范本；失分集中在三处：交付的标定帧与当前源码/测试已不同步、detail-4 在「真实应用界面」标签下使用测试渐变充当透视背景且旧帧含非真实 2D 准星、核心 MR 叠加与双窗同屏仍只有合成图与分窗帧而无真机证据，加上 JVM 帧里玻璃的「液态折射」辨识度偏弱。均为 S/M 级物料与取景修补，不涉及风格返工。**

| 评审维度（各 3 分） | 得分 | 核心依据（可复核） |
| --- | --- | --- |
| 白色液态玻璃合规与材质表达 | 2.6 | 四层 alpha 材质、`EdgeLight` 1.5dp 渐变边、`FaceLight` 左上柔光、暖墨绿阴影 tint、同心圆角 32/24/18/16/14、60dp 热区均在 `TraceTokens.kt:42-87,137-201,246-267` 落地，数值与 `GLASS_DESIGN_SYSTEM.md` §2.3-2.8 同源；像素扫描六张 PNG 外框无黑边；扣分在 Compose 层无 backdrop 模糊/折射、截图背景是低对比渐变，光边与内卡色差在缩略尺度几乎不可见（见 2.1、P2-9） |
| MR 合成示意与真实界面的区分 | 2.3 | `detail-1.jpg`/`detail-mr-tracing.jpg` 常驻中英「示意」徽标且 `store/source/PAPER_SOURCES.md` 登记来源，合规处理优秀；但上传序列的 `detail-4.jpg`（标定 HUD）右上角挂「真实应用界面 · Real Compose UI」标签，画面背景却是测试专用三段渐变（`StoreScreenScreenshotTest.kt:261-280` 注释自述 test-only），且其源帧 `real-calibration-step-zh.png` 带一个当前测试已不再渲染的 2D 准星与旧两按钮 HUD（P1-1、P1-2）；全套物料无真机 MR 截图（`store/README.md:241-245` 自列待拍） |
| 线稿叠加可读性 | 2.7 | 合成 hook 图中银杏线稿粗实、Jade/暖墨双色 + 暖白 halo 的 L 角与开口准星在米色纸面上对比强、层次清楚（`detail-mr-tracing.jpg`）；控制台五色板/增强强度/不透明度 72% 等真实控件帧完整，令牌色对比核算全部达标；扣分在真实「线稿叠在纸面」效果无任何真实/高复杂背景帧佐证，且合成图双色银杏与应用单色着色模型不一致（P2-7、P2-8） |
| 控制台第二窗口层次 | 2.6 | W2 独立 620×720dp 窗口（`TraceTokens.kt:68-70`、`ConsoleWindow.kt:83-110`）与 W1 共享同一控制器；窗面 86% 暖纸玻璃 → 状态卡/图层卡 72% 内卡 → 琥珀锁定横幅实底的三级层次清晰；锁定态标签/数值/轨道/步进钮同步变灰（`TraceKit.kt:318-326`）；扣分在三张 W2 帧从未与 W1 同框、detail-7 锁定帧未含「解锁」操作行（P2-5、P2-6） |
| 物料体系、可复现与排版细节 | 1.8 | 尺寸/体积全部合规（PIL 实测：海报 2560×1440/306KB、方海报 1024×1024/55KB、detail 均 2560×1440 且 263-334KB、icon 1024×1024/53KB，均远低于 5MB/4MB 上限）；Python 管线 + 66 个工具测试 + `vibelab_check.py` + R1001 图标校验成体系；扣分在交付帧停留在 06:29/08:17 旧版本而测试源码 08:21 后已变（8 个截图测试 vs 6 张提交帧）、若干取景与密度 nit（P1-1、P2-3/4/11、P3 系列） |
| **合计** | **12.0 / 15** | 良好偏上、接近可提交水准；修掉两条 P1 物料同步/标注问题并补一张真机或高保真 MR 帧后，预计可达 13.5 |

**为什么没有 P0**：未发现黑边红线、文字不可读、把合成图冒充真机截图（唯一全合成的 detail-1 有明确徽标）、规格超限或双语缺漏等阻断性问题；核心视觉契约在令牌与真实渲染帧中一致。最高严重度为 P1，且两条 P1 都属于「物料与源码版本对齐 + 图上标注」的 S/M 级修补，不需要改设计方向。

---

## 二、四个评审视角的逐项核查

### 2.1 白色液态玻璃合规性：配方忠实、换皮有据，材质表现力偏克制

**合规且做得好的部分**

1. **材质令牌与 Glass v1 同源、数值对齐**：主窗 `GlassWindow = 0xDBF7F4EC`（86% 宣纸暖白，`TraceTokens.kt:137`）、强面 `GlassWindowStrong = 0xF0FBF8F1`（94%，:138）、内卡 `GlassCard = 0xB8FFFDF8`（72%，:139）、铬件 `GlassPill = 0xCCDFEAE5`（雾绿，:142），与 `GLASS_DESIGN_SYSTEM.md` §2.3 的四层分工和 alpha 档位一致；`EdgeLight` 六个停止点（白 .98→.72→.18→.05→.30→.82，`TraceTokens.kt:186-193`）与规范 §2.4 的 rim 渐变序列同构；圆角同心阶 32/24/18/16/14/999（:79-86）与规范 §2.6 一致；`HitMin = 60.dp`、`IconButtonSize = 60.dp`、`ButtonMinHeight = 60.dp`（:58-61）落到 `traceHitTarget()` 与全部按钮（`TraceKit.kt:103,159,235`）。
2. **色板换皮是文档化的流派选择，不是随手改色**：规范基准流派是「暖纸白 + 陶土橙 `#c05f3c` + 暖近黑 `#23201a`」；TraceSpace 按 `docs/SPEC.md:51` 冻结为「宣纸 `#F7F4EC` + 深墨绿文字 `#203632` + Jade `#1B6458` + 雾绿 `#CCDFEAE5`」，`TraceTokens.kt:20-36` 注释明确记录移植来源与换皮理由。这与同轮 WordSpace 采用 v1 暖纸流派、Cloudbreath 换雾蓝同属「材质配方不变、强调色按产品语义重落」，判定为合规偏离。
3. **无黑边红线通过像素与源码双核查**：Pillow 扫描六张 PNG 最外 60px 边框带近黑像素（RGB 均 <60）计数：calibration/ink/locked 为 0，library-zh/en 为 206/140、adjusted 为 129（占比 <0.04%，来自窗口圆角外缘的深 Jade 文字/描边像素，非黑色框线）；六张 PNG 均为不透明 RGBA（alpha 极值 255），四角为测试背板 sage 色 `(210,222,216)` 一类，说明 32dp 圆角外露出的是 `StoreBackdrop` 而非黑边。源码中玻璃边只走 `EdgeLight` 渐变笔刷或 `HairlineStrong` 暖墨低透明发丝（`TraceTokens.kt:172-173,255-266`），全仓未发现 `Color.Black`/`#000` 实色描边；画面中的深墨绿大面积元素（Jade 主钮、选中段、开关开态、朱红选中环）都是填充面。
4. **对比度工程达标**：按令牌 hex 做 WCAG 相对亮度核算（本次脚本 `/tmp/ts_analyze2.py`）：

| 文字/图形对（令牌值） | 对比度 | 判定 |
| --- | --- | --- |
| 主文字 Ink1 `#203632` on Paper `#F7F4EC` | 11.68:1 | 超 AAA |
| 次文字 Ink2 `#455E58` on Paper | 6.38:1 | 通过 AA |
| 弱文字 Ink3 `#5C6B66` on Paper / Paper2 | 5.10 / 5.51:1 | 通过 AA |
| Jade 面 `#1B6458` 上暖白 `#F7F4EC` / 纯白 | 6.35 / 6.98:1 | 通过 AA |
| Jade 读数 `#1B6458` on 卡片 `#FFFDF8` | 6.86:1 | 通过 AA（控制台 72%/115%/-12° 读数） |
| 琥珀横幅文字 Warning `#8A6116` on `#F6ECD6` | 4.70:1 | 刚过 AA（15sp SemiBold） |
| 锁定语义文字 DangerStrong `#8E2A22` on `#F6E2DE` | 6.73:1 | 通过 |
| JadeMist 底 `#DCEAE4` 上 JadeStrong `#145047` | 7.47:1 | 通过（「内置原创」类徽标） |
| 朱红线 `#B3342A` / 靛蓝线 `#1F3A8A` on Paper | 5.55 / 9.41:1 | 线稿与色板可读 |
| 纸白线 `#F5F2E9` on Paper | 1.02:1 | 色板第 5 圆靠 1px 灰环界定（`real-console-ink-zh.png` 可见细边）；该色用于深色透视面，面板上不可单独成字 |

   另核查 `Ink4 #7A857F`（3.48:1，低于正文 AA）在 `app/src/main/kotlin` 中除令牌定义外无任何引用（grep `TextPlaceholder|Ink4` 仅命中 `TraceTokens.kt`），属预留死令牌，不构成现网对比问题。
5. **禁用态配色是本轮少见的细致处理**：锁定后滑块标签与数值统一退到 `TextMuted`（`TraceKit.kt:316,324`，注释明确「否则满饱和 Jade 读数会让用户以为仍可拖动修改（评审 Finding）」），轨道由 Jade 进度退为 `FrostTrack #C4D4CE`，步进钮经 PICO `Button(enabled=false)` 降权；`real-console-locked-zh.png` 实测数值呈灰绿、轨道去饱和，与琥珀横幅形成「原因 + 状态」双重表达。

**与规范的差距**

- **G1 没有模糊/折射层，液态特征缺一半**：`traceGlassSurface()`（`TraceTokens.kt:246-267`）只做阴影 → clip → alpha 填充 → `FaceLight` 叠层 → 1.5dp 渐变 border，没有 backdrop blur/饱和度/折射；这与 WordSpace、Cloudbreath 的 JVM 帧限制同型（Spatial 真机窗口材质是否提供模糊待核）。截图宿主背景是 `StoreBackdrop` 三段低对比渐变 `#D4E0DA→#F0E9D9→#CEDBD5`（`StoreScreenScreenshotTest.kt:268-280`），与 86% 暖纸窗面色相接近，半透玻璃压上去几乎没有色彩聚拢，实测控制台窗面 `(253,252,251)` 与内卡面明度差仅个位数。
- **G2 1.5dp 光边在商店缩略尺度消失**：2240px 帧上 1.5dp=3px 的渐变环在 detail 图被 contain 进约 1100px 设备框、再经 JPEG 压缩与列表缩略后基本不可见；营销图的玻璃轮廓主要靠 `make_detail_series.py` 另绘的白色 5px + Jade 64 alpha 双描边设备框（`tools/make_detail_series.py:183-186`）和投影支撑，屏内材质光边没有被营销管线放大。
- **G3 材质层级偏「同色浮块」**：W1 图库卡片是 Sage 艺术砖 `#DCEAE4` + 暖白卡身，卡与窗面之间主要靠圆角与极轻阴影；W2 状态卡/图层卡同为 72% 白玻璃且无发丝边，在浅色渐变宿主上边界柔和。信息层级（字重/字号/留白）很强，但材质分层不如 Glass v1 验收帧在真实客厅背景上那样「看得见玻璃」。

### 2.2 MR 合成示意与真实界面的区分：detail-1 是范本，detail-4 边界含糊且帧版本漂移

**做得好的（应作为同轮模板）**

- 唯一的全合成 MR hook 图 `store/detail-1.jpg`（与 `store/detail-mr-tracing.jpg` 同内容，`tools/make_mr_composite.py` 产出）左上角有常驻双语徽标「示意 · 合成演示，非真机截图 / Illustration · synthetic composite, not a device capture」，徽标为白底 Jade 描边胶囊 + Jade「示」字方块；画面内程序生成的米色纸面、透视、L 角与准星均为绘制，`store/README.md:15-19,200-208` 与 `vibelab.yaml` 注释反复声明「never relabel it as a capture」，纸张/纹理来源登记在 `store/source/PAPER_SOURCES.md`。这满足商店物料对合成演示的诚实标注要求，也与本任务「MR 合成示意与真实界面区分」的核心关切一致。
- 「真实应用界面」系列（detail-2..7）右上角统一挂「真实应用界面 · Real Compose UI」胶囊标签（`tools/make_detail_series.py` 的 `draw_real_ui_tag`），且整帧 contain-fit 不裁切（`store/README.md:13-15`）；源帧确为 Roborazzi 渲染的真实 Compose 内容树，状态由 `StoreScreenFixtures` 经真实 `TraceSessionController` 公共 intent 构造（`store/README.md:107-111`）。

**问题所在（本次评审最重要的发现之一）**

1. **detail-4 的源帧是旧版本，与当前源码不一致（P1-1）**。交付的 `store/screens/real-calibration-step-zh.png`（文件时间 2026-12-04 06:29，git 已提交）画面中央有一个 Jade+暖白 halo 的四段开口 2D 准星，底部 HUD 只有「调整控制台 / 退出舞台」两个按钮；而当前 `StoreScreenScreenshotTest.kt` 的 `StageCaptureHost`（:217-237）只把 `StageCalibrationContent` 卡片放在底部，KDoc（:49-52）明确「The 3D reticle and paper entities live in StageScene (Spatial host, not rendered on the JVM); this frame renders the exact StageCalibrationContent card tree」，测试目录中也没有任何 2D 准星绘制代码。当前 `StageCalibrationContent` 在 CALIBRATING 态渲染的是「倒计时取点 / 立即取点 / 重新取点 / 调整控制台 / 退出舞台」多行操作组加键盘提示（`PaperStageScreen.kt:390-440`）。只读比对 `app/build/store-screens/real-calibration-step-zh.png`（12:58 全量测试产出，当前源码渲染）：中央准星已消失，HUD 变为更高的三行按钮 + 底部快捷键提示，与提交帧差异显著（同尺寸 2240×1640，缩图平均像素差 19.6/765）。时间线可互证：六张提交帧生成于 06:29、detail 系列生成于 08:17，而 Stage 运行时接线的 6 个提交（`0ef3d96`…`7ccce7c`）时间戳为 08:21，HEAD `c9bacca` 为 12:59；`store/README.md:148-155` 的帧表仍按旧帧描述「the open Jade/white reticle and the real bottom HUD card … 调整控制台 / 退出舞台 actions」。即：**按 README 文档重跑 `:app:recordStoreScreens` 会得到与已上传 detail-4 不同的标定帧**，物料可复现性承诺在该帧上不成立。
2. **detail-4 在「Real Compose UI」标签下把测试渐变背板呈现为 MR 透视环境（P1-2）**。该帧的 sage→米三段渐变来自测试专用 `StoreBackdrop`（`StoreScreenScreenshotTest.kt:261-280`，注释「Soft jade-mist -> rice-paper -> jade-mist vertical backdrop standing in for the Spatial window material / color-passthrough environment … Test-only decoration」），不是头显彩色透视画面；旧帧中央的 2D 准星也是测试期构图元素，而非生产代码中头部射线驱动的 3D 开口准星（生产准星在 `spatial/stage/StageScene`，SPEC §5.4 第 84 行定义为头前向射线与平面交点、0.12m 面板内 8mm 目标）。detail-4 没有像 detail-1 那样的「背景为示意」限定语，普通评审者在 2560×1440 详情图里会把渐变 + 准星读成真实 MR 取景。内部文档（`vibelab.yaml` review_notes「勿把合成图当真机截图」、README 里程碑清单）是诚实的，但上传图片本身的标注层级不足以区分。
3. **全套上传物料没有一张真机 MR 画面**：`store/README.md:241-245` 与 `vibelab.yaml` 头部注释都把「live MR tracing hook frame with the metric overlay」「W1+W2 dual-window Shared Space view with real passthrough」列为冻结前待拍；BOARD.md W53 记录 MR 运行时接线在独立分支完成、真机标定精度与 30 分钟 soak 未验收。因此「真实 MR 合成」这一产品核心卖点在商店物料中目前只有程序合成图与 JVM HUD 两类证据。

### 2.3 线稿叠加的可读性：合成帧表现优秀，真实叠加与五色表现缺帧

- **合成 hook 图的可读性是强资产**：`detail-mr-tracing.jpg` 中银杏线稿描边粗实（约 12-18px/2560 画布）、外轮廓用深暖墨、放射叶脉用 Jade，与米色程序纸面（采样约 `(239,231,214)`）明度差大；三个 L 角标与开口准星均带暖白描边 halo，在浅灰绿背景上仍有清晰轮廓；画面叙事（三点 L 角 → 线稿按真实尺寸对齐纸面）与 SPEC §5.4/§5.5 的标定语义一致。
- **应用内可调参数在真实控件帧中可读、可信**：`real-console-ink-zh.png` 完整呈现五色板（墨黑 `#1F2A28`、靛蓝 `#1F3A8A`、朱红 `#B3342A` 选中带 Jade 圆环 + 白对勾、Jade `#1B6458`、纸白 `#F5F2E9` 带细灰环）、「线稿增强（边缘提取）」开关开态、增强强度 64% 滑块与「后台处理为墨色线条 + 透明底；切换颜色只改着色，不重新处理」说明，与 `ConsoleWindow.kt:384-421` 和 SPEC §5.5 第 4 条（ColorMatrix 着色 + 边缘提取缓存）一一对应；`real-library-zh.png` 底部参考卡摘要「不透明度 62% · 大小 100% · 旋转 0° · 线稿色 墨黑」与初始夹具默认值（SPEC §5.5 默认 opacity 0.62）一致。
- **可读性证据缺口**：① 真实 Stage 中半透明线稿叠在真实纸面/墙面上的效果没有任何帧（JVM 测试不渲染 `StageScene` 实体），62%/72% 透明度在真实相机透视、纸张纹理与光照下的对比度无法从本机验证（待核）；② detail-1 的银杏是**双色**绘制（深墨轮廓 + Jade 叶脉，本次裁剪目检），而应用内线稿着色是整幅单色 ColorMatrix（`ConsoleWindow.kt:386-395`、SPEC §5.5 第 4 条），用户选任何一色都得不到双色效果，合成图略高于真实输出（P2-7）；③ 卖点文案称开口准星「在彩色透视背景上稳定、易辨认」（`tools/make_detail_series.py` detail-4 notes 第 2 条），但现有帧背景全是低饱和浅色渐变，准星在复杂彩色透视上的表现只有带 halo 的设计承诺，需真机帧关闭待核项。

### 2.4 控制台第二窗口的层次：架构与状态语言扎实，缺「双窗同框」与锁定闭环帧

- **双窗架构是真实的产品级设计**：W1 `MainPlanarWindow` 1120×820dp（`TraceTokens.kt:66-67`，Manifest 默认尺寸同步）承载图库/校准页/设置；W2 固定 id `tracespace_console`、620×720dp、内容最小宽 480dp（:68-70；`ConsoleWindow.kt:184-201` 用 `widthIn(min=480.dp)` 兼容 SDK 约束）；两窗与 Stage HUD 共用 `TraceApplication` 单例 `TraceSessionController`（`docs/SPEC.md:123-134`），W1 顶栏「调整窗」按钮按固定 id 路由打开、反复开关幂等（`TraceDeskRoot.kt:340-346`；`ConsoleWindow.kt:89-109` 销毁时回写 `consoleOpen=false`）。三张 W2 帧与 W1 帧的令牌、字阶、圆角、图标线宽完全一致，「同一套玻璃语言的两个窗口」在静态素材层面成立。
- **W2 内部层级清晰且有纪律**：整窗是 86% 暖纸玻璃面（`ConsoleWindow.kt:195-199`）→ 标题栏（22sp SemiBold 标题 + 15sp 副题 + 60dp 关闭钮，:223-234）→ 标定状态卡（72% 内卡 + 86×62dp 三点 CornerGuide 画布 + 琥珀/绿色状态徽标 + 角点进度右对齐，:255-287、470-497）→ 全宽 64dp Jade 主 CTA「进入 MR 舞台」（:289-296，一屏唯一 Jade 实心大钮）→「图层调整」内卡（:299-464）内含琥珀锁定横幅、三行滑块、五色板、增强开关与强度、FlowRow 操作组、键盘提示。视觉权重顺序与任务流一致：先看标定状态，再进舞台，再微调图层。
- **状态叙事的细节处理成熟**：锁定态把完整动作提示收敛到琥珀横幅唯一承载，状态卡只留「参考图已锁定」短消息（`ConsoleWindow.kt:176-182` 注释说明避免同句重复）；CornerGuide 用 Jade 实心点表示已完成角、白环 + Jade 心表示当前角、HairlineStrong 小点表示未到角（:482-494），进度不只靠颜色；操作行中「隐藏参考图」用 FROST 雾绿玻璃调、「锁定/重新标定」用白色 SECONDARY，重新标定武装态转 DANGER（:424-460），危险/确认语义与 `GLASS_DESIGN_SYSTEM.md` §3.2/§4.5 一致；H/L/R/Esc 快捷键在买家卡与帧内 hint 中均有交代。
- **层次证据的两个缺口**：① 商店素材里 W1 与 W2 从未同框——海报只嵌 W1（`tools/make_poster.py:571-579` 的 frame 用 `real-library-zh.png`），detail-2/3 是 W1、detail-5/6/7 是 W2，「第二窗口」的空间关系（Shared Space 中可拖到 W1 右侧，SPEC §6）只能靠文字想象；海报底部胶囊却写「图库 + 调整控制台双窗」（`tools/make_poster.py:104,581-586`），画面无 W2（P2-5）。② detail-7 锁定帧取景（`CONSOLE_LOCKED_SCROLL_PX=132`，`StoreScreenScreenshotTest.kt:140-149`）为容纳横幅与三行禁用滑块，帧底恰好停在「线稿颜色」标签，操作 FlowRow（含锁定后变为「解锁」的中键）在视口外；detail-7 买家卡第 2 条却写「隐藏参考图与解锁始终可用」（`tools/make_detail_series.py` SERIES detail-7 notes），图中只有横幅文字提及可解锁、看不到解锁控件（P2-6）。
- **W1 侧的层次 nit**：W1 同一屏有两组三选一大实心 Jade 段（顶部导航「图库/校准页/设置」与筛选「全部/内置线稿/我的导入」，`real-library-zh.png` y≈200-280 与 y≈490-560 显示区），加上右上「选择图片」与底部「开始标定」两个 Jade CTA、选中勾圆与卡片 Jade 描边，单帧 Jade 实面达 7 处；对照规范 §3.4 分段控件应为「玻璃胶囊轨道 + 白色浮起 thumb + 字重/颜色双指示」、§3.2「一个面板内主操作唯一」，当前写法品牌感强但控件语义偏「两排实心按钮」（P2-4）。

---

## 三、具体问题清单（共 18 条：P0 × 0，P1 × 2，P2 × 10，P3 × 6）

> 路径均相对于 `~/Developer/Personal/tracespace-xr/`；画面名对应 `store/screens/`、`store/` 下 JPG 或 `app/build/store-screens/` 构建产物。工作量：S ≈ 半天内（改常量/取景/标注/重跑脚本），M ≈ 1–3 天（组件/管线调整 + 回归），L ≈ 一周以上（真机拍摄/新能力）。

### P1-1 交付的标定帧与当前截图源码不同步，detail-4 依赖旧版准星/HUD

- 位置：`store/screens/real-calibration-step-zh.png`（06:29 提交帧，含中央 2D 准星 + 两按钮 HUD）；当前测试 `app/src/test/kotlin/io/github/boulea7/tracespace/screenshot/StoreScreenScreenshotTest.kt:98-103,217-237`（StageCaptureHost 只渲染 HUD 卡）；当前 HUD `app/src/main/kotlin/io/github/boulea7/tracespace/ui/stage/PaperStageScreen.kt:390-440`（CALIBRATING 多行操作组）；传播面 `store/detail-4.jpg`（08:17 合成，内嵌旧帧）；文档 `store/README.md:152` 帧表仍描述旧帧。
- 问题：08:21 的 Stage 运行时评审提交（`7ccce7c` 等 6 个）改变了测试宿主与 HUD 内容，但 `store/screens/` 六帧与 detail 系列未用新源码重渲；只读比对 `app/build/store-screens/real-calibration-step-zh.png`（12:58 测试产出）确认新帧无准星、HUD 多一行按钮与快捷键提示。README 给出的重跑命令现在会产出与已上传 detail-4 不同的源帧，「物料可复现」承诺在该帧断裂；若评审/工作流按 README 重跑并重新合成，detail-4 会静默变成另一张图。
- 建议：① 用当前源码重跑 `:app:recordStoreScreens` 刷新六帧（并决定是否把两个英文 Stage 帧纳入提交，见 P2-11）；② 若希望标定帧保留中央准星这一视觉钩子，在 `StageCaptureHost` 中加一个**明确属于测试构图**的 2D 双色准星层（与生产 3D 准星同路径几何/同色值），或改用真机 Stage 截图（P2-8）；③ 重跑 `make_detail_series.py` 重生成 detail-2..7 并逐张 Read 复核，同步更新 README 帧表与 `vibelab.yaml` review_notes 的帧描述。
- 工作量：M（重跑 + 目检 + 可能的宿主准星层；脚本本身已就绪）。

### P1-2 detail-4「真实应用界面」标签下，透视背景是测试渐变占位且旧帧含非真实准星

- 位置：`store/detail-4.jpg`（右上「真实应用界面 · Real Compose UI」标签）；源帧背景 `StoreScreenScreenshotTest.kt:261-280`（`StoreBackdrop` 三段渐变，注释自述 test-only decoration）；旧帧准星为测试期 2D 绘制（当前源码已无）；对照合规范本 `store/detail-1.jpg` 的「示意 · 合成演示，非真机截图」徽标。
- 问题：detail-4 的 HUD 卡确实是真实 Compose 树，但整张图呈现为「准星 + 标定 HUD 浮在 MR 环境上」的形态，而背景是抽象渐变、准星不是生产的头部射线 3D 准星；图上只有「Real Compose UI」这一容易被读成「真机界面截图」的标签，没有「透视背景为渲染占位」的限定。在本任务「MR 合成示意与真实界面区分」视角下，这是上传序列里标注层级最含糊的一张。
- 建议：S 级先在 `tools/make_detail_series.py` 为标定槽位加一行小字限定（如「HUD 为真实 Compose 界面；透视背景为 JVM 渲染占位，非头显实拍」/ 英文副标），或把右上角标签在该槽位改为「真实 HUD · 渲染背景」；M/L 级用真机 PICO Space Pro 的 Stage 标定帧替换 detail-4（README 里程碑第 1 条已列），届时保留「Real Compose UI」标签才完全名副其实。
- 工作量：S（加标注重生成）/ L（真机补拍）。

### P2-3 W1 图库帧底部第二行卡片只剩空白 Sage 砖顶，像未渲染完的空卡

- 位置：`store/screens/real-library-zh.png` 与 `real-library-en.png` 底部（第一行四张完整卡之下，第二行仅露出约 50px 高的浅绿艺术砖圆角顶，画心在裁切区外）；传播面 `store/detail-2.jpg`、`store/detail-3.jpg` 与 `store/poster-2560x1440.jpg` 内嵌帧同一位置；网格 `app/src/main/kotlin/io/github/boulea7/tracespace/ui/desk/LibraryScreen.kt:193-196`（`LazyVerticalGrid(GridCells.Adaptive(minSize = 220.dp))`）。
- 问题：「露出下一行」本是滚动暗示，但露出的是无任何线稿/文字的砖顶条，静态商店图中与「卡片加载不全」难以区分；该瑕疵经 detail 设备框与海报缩小后仍可辨认。
- 建议：调整截图宿主滚动/取景 seam，让第二行露出卡片标题（如「松枝」类名称的字形顶部）或让第二行完全不出现（帧尾停在第一行卡 + 留白）；或在合成脚本对屏底加 24-40px 渐隐。改后重生成 detail-2/3 与海报。
- 工作量：S。

### P2-4 Jade 实心选中态密度过高，分段控件未采用玻璃浮 thumb 语言

- 位置：`real-library-zh.png` 顶栏下导航三选一（图库/校准页/设置，选中为全宽 Jade 实块）与筛选三选一（全部/内置线稿/我的导入，选中同为全宽 Jade 实块）；同屏 Jade 实面还有「选择图片」「开始标定」两个 CTA、选中卡右上勾圆与卡片 Jade 描边；规范依据 `GLASS_DESIGN_SYSTEM.md` §3.4（分段 = 玻璃胶囊轨道 + 白色浮起 thumb + 字重 700 双指示）、§3.2（一个面板一个主实心钮）；令牌依据 `TraceTokens.kt:106-110,142`。
- 问题：两组等宽等高的实心 Jade 段使导航与筛选看起来像两排重复主按钮，Jade 作为「每屏唯一 prominent」的品牌纪律（`TraceTokens.kt:29` 注释）在 W1 首屏被稀释；与 Glass v1「边是光、选中是浮起」的材质语言也有偏差。当前视觉统一、不丑，但层次效率低于规范范式。
- 建议：导航/筛选改为玻璃轨道（`GlassPill`/`FrostGlass` 底）+ 选中段白色/奶白浮块（`GlassCardHover` + `ShadowControl`）+ Jade 或 Ink1 加粗文字；Jade 实心只保留给「选择图片」「开始标定」这类真正的主动作（或按场景只留一个）。选中卡的 Jade 描边 + 勾圆可保留（那是卡片选择语义，不是分段）。
- 工作量：M（改 `NavTab` 与筛选段组件 + 重拍六帧 + 重生成物料）。

### P2-5 宽海报「图库 + 调整控制台双窗」胶囊下只有 W1 画面

- 位置：`store/poster-2560x1440.jpg` 右侧设备框（框坐标 `tools/make_poster.py:571` `frame_box=(1230,300,2420,1080)`，contain 的截图来自 `--screenshot store/screens/real-library-zh.png`，见 `store/README.md:170-178`）；胶囊文案 `WIDE_CAPTION = "图库 + 调整控制台双窗"`（`tools/make_poster.py:104,581-586`）；W2 真实帧在 `store/screens/real-console-*.png` 与 detail-5/6/7。
- 问题：海报是商店必填宽幅主视觉，胶囊承诺「双窗」，但画面里只有 W1 图库一个窗；W2 的存在要翻到 detail-5 才看到。评委在列表页只看海报时，「多窗口」这一 Space Program 重点能力没有视觉证据。
- 建议：用 Pillow 把 W1 库帧与 W2 控制台帧按 Shared Space 几何合成双窗主视觉（W1 大窗居左/中、W2 620×720 竖窗叠在右侧并带投影与光边，两窗状态摘要可保持 62%/72% 各自夹具或统一为同一状态），替换海报单帧；若本轮不做合成，至少把胶囊改为「图库 + 控制台 · 状态实时同步」并在设备框内加一个 W2 小窗缩略角标。
- 工作量：M（合成脚本 + 重出海报/方海报复核）。

### P2-6 detail-7 锁定态画面没有「解锁」控件，与买家卡承诺不闭合

- 位置：`store/detail-7.jpg`（内嵌 `real-console-locked-zh.png`，取景 `CONSOLE_LOCKED_SCROLL_PX = 132`，`StoreScreenScreenshotTest.kt:140-149`；README:155 说明帧止于「线稿颜色」标签）；操作组源码 `ConsoleWindow.kt:424-460`（锁定时中键文案变「解锁」、始终可用）；detail-7 买家卡文案在 `tools/make_detail_series.py` SERIES 第 7 项 notes 第 2 条「隐藏参考图与解锁始终可用」。
- 问题：图中能看到琥珀横幅写着「可隐藏参考图或解锁」，但真正的「解锁」按钮在滚动视口外；详情图的文字承诺缺少同帧控件证据，锁定防误触这一卖点的「出口」没有被拍到。
- 建议：把锁定帧滚动偏移下调到约 260-320px（或为锁定态单独取一个停在操作行的 seam），让琥珀横幅 + 至少「隐藏参考图/解锁」操作行同框；若担心三滑块被裁，可做两张锁定帧分工（detail-7 用横幅+禁用滑块，另把操作行特写并入 detail-6 或新增槽位）。重生成 detail-7。
- 工作量：S。
