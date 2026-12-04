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
| 物料体系、可复现与排版细节 | 1.8 | 尺寸/体积全部合规（PIL 实测：海报 2560×1440/306KB、方海报 1024×1024/55KB、detail 均 2560×1440 且 244-334KB（detail-4 实测 243,962 字节为最小）、icon 1024×1024/53KB，均远低于 5MB/4MB 上限）；Python 管线 + 76 个工具测试（核对代理复跑 `python -I -m unittest discover -s tools`：Pillow venv 下 76 用例全 OK；`vibelab.yaml` 06:32 review_notes 记 66，当时为 test_make_icon 22 + test_vibelab_check 44，08:18 `3a66992` 新增 test_cjk_wrap 10 例后为 76）+ `vibelab_check.py` + R1001 图标校验成体系；扣分在交付帧停留在 06:29/08:17 旧版本而测试源码 08:21 后已变（8 个截图测试 vs 6 张提交帧）、若干取景与密度 nit（P1-1、P2-3/4/11、P3 系列） |
| **合计** | **12.0 / 15** | 良好偏上、接近可提交水准；修掉两条 P1 物料同步/标注问题并补一张真机或高保真 MR 帧后，预计可达 13.5 |

**为什么没有 P0**：未发现黑边红线、文字不可读、把合成图冒充真机截图（唯一全合成的 detail-1 有明确徽标）、规格超限或双语缺漏等阻断性问题；核心视觉契约在令牌与真实渲染帧中一致。最高严重度为 P1，且两条 P1 都属于「物料与源码版本对齐 + 图上标注」的 S/M 级修补，不需要改设计方向。

---

## 二、四个评审视角的逐项核查

### 2.1 白色液态玻璃合规性：配方忠实、换皮有据，材质表现力偏克制

**合规且做得好的部分**

1. **材质令牌与 Glass v1 同源、数值对齐**：主窗 `GlassWindow = 0xDBF7F4EC`（86% 宣纸暖白，`TraceTokens.kt:137`）、强面 `GlassWindowStrong = 0xF0FBF8F1`（94%，:138）、内卡 `GlassCard = 0xB8FFFDF8`（72%，:139）、铬件 `GlassPill = 0xCCDFEAE5`（雾绿，:142），与 `GLASS_DESIGN_SYSTEM.md` §2.3 的四层分工和 alpha 档位一致；`EdgeLight` 六个停止点（白 .98→.72→.18→.05→.30→.82，`TraceTokens.kt:186-193`）与规范 §2.4 的 rim 渐变序列同构；圆角同心阶 32/24/18/16/14/999（:79-86）与规范 §2.6 一致；`HitMin = 60.dp`、`IconButtonSize = 60.dp`、`ButtonMinHeight = 60.dp`（:58-61）落到 `traceHitTarget()` 与全部按钮（`TraceKit.kt:103,159`；开关处另见 `:280`）。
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

1. **detail-4 的源帧是旧版本，与当前源码不一致（P1-1）**。交付的 `store/screens/real-calibration-step-zh.png`（文件时间 2026-12-04 06:29，git 已提交）画面中央有一个 Jade+暖白 halo 的四段开口 2D 准星，底部 HUD 只有「调整控制台 / 退出舞台」两个按钮；而当前 `StoreScreenScreenshotTest.kt` 的 `StageCaptureHost`（:217-237）只把 `StageCalibrationContent` 卡片放在底部，KDoc（:49-52）明确「The 3D reticle and paper entities live in StageScene (Spatial host, not rendered on the JVM); this frame renders the exact StageCalibrationContent card tree」，测试目录中也没有任何 2D 准星绘制代码。当前 `StageCalibrationContent` 在 CALIBRATING 态渲染的是「倒计时取点 / 立即取点 / 重新取点 / 调整控制台 / 退出舞台」多行操作组加键盘提示（`PaperStageScreen.kt:390-440`）。只读比对 `app/build/store-screens/real-calibration-step-zh.png`（12:58 全量测试产出，当前源码渲染）：中央准星已消失，HUD 变为更高的两行按钮（第一行「倒计时取点 / 立即取点」、第二行「重新取点 / 调整控制台 / 退出舞台」共 5 个操作）加底部快捷键提示，与提交帧差异显著（同尺寸 2240×1640，缩图平均像素差 19.6/765）。时间线可互证：六张提交帧生成于 06:29、detail 系列生成于 08:17，而 Stage 运行时接线的 6 个提交（`0ef3d96`…`7ccce7c`）时间戳为 08:21，HEAD `c9bacca` 为 12:59；`store/README.md:148-155` 的帧表仍按旧帧描述「the open Jade/white reticle and the real bottom HUD card … 调整控制台 / 退出舞台 actions」。即：**按 README 文档重跑 `:app:recordStoreScreens` 会得到与已上传 detail-4 不同的标定帧**，物料可复现性承诺在该帧上不成立。
2. **detail-4 在「Real Compose UI」标签下把测试渐变背板呈现为 MR 透视环境（P1-2）**。该帧的 sage→米三段渐变来自测试专用 `StoreBackdrop`（`StoreScreenScreenshotTest.kt:261-280`，注释「Soft jade-mist -> rice-paper -> jade-mist vertical backdrop standing in for the Spatial window material / color-passthrough environment … Test-only decoration」），不是头显彩色透视画面；旧帧中央的 2D 准星也是测试期构图元素，而非生产代码中头部射线驱动的 3D 开口准星（生产准星在 `spatial/stage/StageScene`，SPEC §5.4 第 84 行定义为头前向射线与平面交点、0.12m 面板内 8mm 目标）。detail-4 没有像 detail-1 那样的「背景为示意」限定语，普通评审者在 2560×1440 详情图里会把渐变 + 准星读成真实 MR 取景。内部文档（`vibelab.yaml` review_notes「勿把合成图当真机截图」、README 里程碑清单）是诚实的，但上传图片本身的标注层级不足以区分。
3. **全套上传物料没有一张真机 MR 画面**：`store/README.md:241-245` 与 `vibelab.yaml` 头部注释都把「live MR tracing hook frame with the metric overlay」「W1+W2 dual-window Shared Space view with real passthrough」列为冻结前待拍；看板仓 `docs/BOARD.md` W53 记录 MR 运行时接线在独立分支完成、真机标定精度与 30 分钟 soak 未验收。因此「真实 MR 合成」这一产品核心卖点在商店物料中目前只有程序合成图与 JVM HUD 两类证据。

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

### P2-7 detail-1 合成银杏是双色线稿，与应用五色单色着色模型不一致

- 位置：`store/detail-1.jpg` / `store/detail-mr-tracing.jpg` 纸面银杏（外轮廓深暖墨、放射叶脉 Jade 两色）；着色模型 `app/src/main/kotlin/io/github/boulea7/tracespace/ui/console/ConsoleWindow.kt:386-395` 与 `core/LineArt.kt` ColorMatrix 单色染色（SPEC §5.5 第 4 条：「把线条染成所选色、保留抗锯齿与透明通道」）；五色令牌 `TraceTokens.kt:128-132`；合成脚本 `tools/make_mr_composite.py`（移植同源 ginkgo paths 但配色为脚本常量）。
- 问题：合成图是标注过的示意，不构成虚假宣传；但它是商店第一槽位的核心 hook，双色银杏的精致度高于真实输出（真实叠加为单一墨色或单一 Jade 的半透明线），可能抬高评审对实际投影效果的预期。
- 建议：把合成图银杏改为单一 InkBlack `#1F2A28`（或单一 Jade `#1B6458`）描线、靠透明度与纸纹表现层次，与 App 实际着色一致；若保留双色艺术处理，在徽标或底部胶囊补「配色为示意」。重跑 `make_mr_composite.py` 与 `make_detail_series.py`。
- 工作量：S。

### P2-8 核心「线稿叠在真实纸面」可读性缺真实/高复杂背景证据

- 位置：交付物料中唯一叠加画面是程序合成 `detail-1.jpg`（程序纸面 + 程序纹理，无相机噪点/真实光照）；六张 `real-*.png` 无 Stage 叠加帧（`StoreScreenScreenshotTest.kt:49-52` 说明 3D reticle/paper entities 在 StageScene，JVM 不渲染）；待办见 `store/README.md:241-245`、`vibelab.yaml` 头部冻结清单；看板仓 `docs/BOARD.md` W53 记录真机精度/30 分钟 soak 未验收。
- 问题：本任务四个视角中「线稿叠加的可读性」最终要在彩色透视 + 真实纸面上成立；现有证据只能证明控件与合成构图，62%/72% 透明度、墨黑/朱红/纸白在真实纸张与复杂墙面背景上的对比度、准星 halo 在彩色透视上的稳定性均无法从本机材料确认（待核）。
- 建议：冻结前在 PICO Space Pro 补一组确定性实拍/录屏：① A4 校准格 + 银杏叠加（墨黑 62% 与 Jade 72% 各一）；② 朱红增强 64% 叠加；③ 三点标定 1/3 与 3/3 的 HUD + 准星；④ W1+W2 Shared Space 双窗同屏。按 README 清单替换 detail-1 或新增 detail 槽位（1-7 上限内调整），并在评审记录关闭待核项。
- 工作量：L（真机会话 + 选片 + 物料重排）。

### P2-9 JVM 帧的玻璃「液态感」偏弱：无折射模糊、光边不可见、内卡色差小

- 位置：材质实现 `TraceTokens.kt:246-267`（无 blur/refraction）；测试背板 `StoreScreenScreenshotTest.kt:268-280`（低对比三段渐变）；像素实测控制台窗面 `(253,252,251)` 与卡面近白差 <5 级；规范要求 `GLASS_DESIGN_SYSTEM.md` §2.4（blur 34/saturate 1.6、rim 渐变环）与禁忌 7（不得退回平板材质）。
- 问题：源码配方忠实，但交付 PNG 在商店尺度更像「暖白精致卡片」而非「白色液态玻璃」；半透 alpha 叠在同色渐变上不产生可辨折射，1.5dp 光边与 FaceLight 缩到详情图设备框后消失。真机 PICO 窗口材质（Manifest `materialbackground` 一类）是否提供模糊/折射无法从本机确认（待核）。
- 建议：① 截图宿主背景换成高色彩复杂度场景（授权室内照片或手工 SVG 书桌/墙面，复用同轮 WordSpace 评审建议的 `pico-design-lab/glass/v1/room.jpg` 思路，注意素材授权与离线），让 86% 玻璃产生色彩聚拢；② 给 `TraceGlassCard` 内卡补 1dp `Hairline` 或极轻接触影，拉开窗/卡层级；③ 营销合成脚本对屏内 rim 做轻微增益；④ 真机拍一段面板悬浮录屏作为商店视频。
- 工作量：M。

### P2-10 银杏与几何标定两个品牌 mark 并存，物料未说明分工

- 位置：应用内 W1 顶栏 logo 与选中线稿为银杏（`TraceDeskRoot.kt:300-317` 用 `BundledArt("leaf-ginkgo")`；`real-library-zh.png` 左上）；商店图标 `store/icon-1024.jpg`、`store/square-poster-1024.jpg` 与 R1001 三层图标为「Jade 玻璃卡 + 白色描图纸 + 圆内三角 + 三校准点」几何 mark（`tools/draw_icon_source.py`、`store/README.md:44-52`、`app/src/main/res/.../icon_3d_layer_*.png`）；`store/source/tracespace-ginkgo-1024.png` 是旧品牌 mark 备选。
- 问题：两个 mark 都原创且各有语义（银杏=16 张线稿之首/临摹内容；几何=三点标定工具），但商店列表图标与海报内嵌应用顶栏 logo 不是同一图形，缺少一句话分工说明时，评审可能感知为品牌不统一。
- 建议：在 `store/README.md` 品牌段补「图标用标定几何、窗内品牌用银杏内容 mark」的映射；海报或方海报可让两 mark 同框一次（如几何图标旁小字「临摹台 · 银杏线稿」）；长期评估启动器图标改用「银杏 + L 角」组合或在几何 mark 中融入银杏叶脉。
- 工作量：S（文档/合成）/ M（图标重设计 + R1001 重跑校验）。

### P2-11 截图测试数量与帧清单文档过期，build 库帧出现待核渲染异常

- 位置：`StoreScreenScreenshotTest.kt` 现有 8 个 `@Test`（:84-150，含 `real-calibration-step-en.png` :105-110 与 `real-calibrated-en.png` :112-117）；`store/screens/` 只提交 6 张（`git ls-files` 确认）；`vibelab.yaml` review_notes 写「14 测试类 102 用例…含 6 个 Roborazzi…截图测试」，`store/README.md:145-155` 表标题为「The six committed frames」；`app/build/store-screens/` 有 12:58 产出的 8 帧。
- 问题：计数与帧映射在源码新增两个英文 Stage 用例后未同步；另本次接触表发现 12:58 全量测试产出的 `app/build/store-screens/real-library-zh.png` 与 `real-library-en.png` 出现头部品牌名竖排、网格卡片缺失、语言钮被拉成整宽胶囊的布局塌陷（控制台/标定帧同次产出正常）。该 build 帧不是交付物，可能是 Robolectric 全量运行下的捕获时序/配置问题，也可能预示 record 任务在当前源码下重拍库帧会复现；标「待核」。
- 建议：重跑 record 任务时先单独跑 `realLibraryChinese/English` 并 Read 复核库帧；若塌陷复现，排查 Roborazzi 捕获时机/qualifiers（`StoreScreenFixtures.MAIN_QUALIFIERS`）与 LazyGrid 首帧组合；把两个英文 Stage 帧纳入 `store/screens/` 或在 README 说明只提交 6 帧的选择；更新 yaml/README 测试计数。
- 工作量：S/M。

### P2-12 `icon-1024.jpg` 是满版渐变 JPG，与 PICO 分层图标上传口径需区分

- 位置：`store/icon-1024.jpg`（1024×1024 JPG 52KB，PIL 目检为满幅 sage 渐变 + 居中 Jade 玻璃卡 mark，非 R1001 圆底分层）；`store/README.md:25-42` 说明 R1001 三层 PNG 与 SDF 在 `app/src/main/res/`、由 `tools/make_icon.py` 生成并通过 redline 校验；官方控制台分层图标要求 2-3 层 1024 PNG（同仓 `docs/reviews/CODEX_STORE_PREP_REVIEW.md` 引 PICO 开发者文档页面 1 第 2 条，抓取核验日期 2026-12-04）。
- 问题：`vibelab.yaml` 的 `app.icon: store/icon-1024.jpg` 供 CLI/Vibe Lab 表单使用；若在 PICO 控制台 Swan 设备分层图标字段误传这张满版 JPG，将得不到三层视差效果且与包内 R1001 图标不一致。README 已有区分，但提交操作清单里值得再显式提示。
- 建议：提交清单中写明「Vibe Lab icon 字段用 `store/icon-1024.jpg`；PICO 控制台分层图标上传 `app/src/main/res/` 的 `icon_3d_layer_0/1/2.png`（或 `make_icon.py` 输出目录）」；冻结前跑 `make_icon.py --check` 确认 FAIL=0/WARN=0（README:250-252 已列）。
- 工作量：S（文档/操作核对）。

### P3-13 语言钮显示「目标语言」且 FROST 底偏重，缺当前语言状态

- 位置：`real-library-zh.png` 顶栏语言胶囊显示 globe +「EN」（中文界面下点击切英文，`TraceDeskRoot.kt:333-339` 用 `copy.languageButton`；SPEC §5.2 第 74 行描述顶部「EN / 中」）；英文帧对应显示「中」；按钮 tone=FROST（`TraceKit.kt:61` 用 `FrostGlass #CCDFEAE5`），视觉权重高于右侧白色 SECONDARY「调整窗」。
- 问题：目标语言标签是常见模式且 contentDescription 完整，但按钮不表达「当前是中文」；FROST 雾绿实底让这个切换钮看起来像次级主操作。
- 建议：改为「中 | EN」双段小控件（当前段用 Jade 文字/白浮块），或降为 SECONDARY 白底仅保留 globe + 目标语言；切换后的 Toast 已有（`TraceDeskRoot.kt:230-267`），保持。
- 工作量：S。

### P3-14 百分比与角度读数未使用等宽数字

- 位置：`TraceKit.kt:318-326` 数值 Text 用 `TitleSmSize=19sp` SemiBold 默认字体；控制台 72%/115%/-12°/64% 与图库摘要 62%/100%/0° 均为动态值；规范建议数字 tabular-nums（`GLASS_DESIGN_SYSTEM.md` §2.7）。
- 问题：拖动滑块或旋转时位数/负号变化（如 -12°↔0°、100%↔72%）会引起读数宽度微跳；静态帧不可见，属数据型界面排版素养。
- 建议：定义 `TraceNumber` 样式加 `fontFeatureSettings = "tnum"`（或 `FontFamily` 等宽数字栈），所有滑块值、角点进度「角点 1/3」、统计数字统一使用。
- 工作量：S。

### P3-15 detail 系列编号叙事在 04→05 间状态回退

- 位置：`detail-4.jpg`（04 · 标定）内嵌帧为「角点 1/3 · 请对准右上角」；`detail-5.jpg`（05 · 调整）内嵌控制台状态卡为「角点 0/3 · 请对准左上角」（`real-console-adjusted-zh.png` 夹具从三点流程起点构造，`StoreScreenFixtures.kt`）。
- 问题：系列按 02-07 编号讲完整流程，细心读者会注意到进度从 1/3 退回 0/3；各图本是独立状态展示且 detail-5 胶囊已标「调整示例」，影响很小。
- 建议：把 adjusted 夹具的标定状态改为 CALIBRATED/角点 3（或让控制台状态卡使用与 detail-4 连续的 1/3 状态），重拍 W2 调整帧与 detail-5；或在系列文案中弱化严格时序（如把步骤名改为功能名而非流程序号）。
- 工作量：S。

### P3-16 海报内嵌 UI 在列表缩略尺度不可读，建议加缩略自检

- 位置：`store/poster-2560x1440.jpg` 设备框内 W1 截图 contain 后宽约 1066px/2560，卡片标题在全尺寸约 20px 高；商店列表缩略到约 300px 宽时内嵌界面文字不可读（主标题「临摹台」与四个卖点 chip 在缩略图仍清晰，已具备海报主信息）。
- 问题：含截图海报的通病，可读任务由 detail 系列承担；但 workflow 验收常以缩略图首屏判断海报质量。
- 建议：把海报缩到 320×180 与 600×338 两档目检，确认主标题/chip/CTA 轮廓可辨；若想增强缩略可读性，可把设备框内截图改为只保留首行卡片 + 底部参考卡的放大裁切（contain 改 cover 焦点裁切），或在框外增加一个「16 张原创线稿」的线稿 strip。
- 工作量：S。

### P3-17 控制台滚动帧底边「线稿颜色」标签贴边，取景下边距过紧

- 位置：`real-console-adjusted-zh.png`（initialScroll=0）与 `real-console-locked-zh.png`（scroll=132）帧底均恰好停在「线稿颜色」标签，标签字形距 1240×1440 帧下沿约 10-20px（2x 下 5-10dp），圆角窗下缘与标签接近；`store/README.md:155` 称 locked 帧「ends cleanly at the label」。
- 问题：标签完整未裁切，但在 detail 设备框缩小后底边显得拥挤，且与 W1 帧底部状态胶囊的充足下边距节奏不一致。
- 建议：两个取景 seam 各上移/下调约 24-48px 让「线稿颜色」标签下方留 16-24dp 呼吸（locked 帧同时服务 P2-6 的操作行入框，可一并重定 seam）。
- 工作量：S。

### P3-18 海报页脚仓库 URL 用弱化灰字，小尺寸对比偏弱

- 位置：`store/poster-2560x1440.jpg` 左下 `github.com/Boulea7/tracespace-xr · 离线 MR 空间描图台 · Offline MR tracing`，脚本常量 `FOOTER_TEXT` 用 `INK_MUTED`（`tools/make_poster.py:566`）；该 URL 已核验公开可访问（HTTP 200）。
- 问题：页脚是信任与引流信息，`INK_MUTED` 一类灰在浅渐变底上对比约 3.5-4.5:1（本次未逐像素取到字形，标「待核」），缩到海报缩略后几乎消失；不影响合规，仅损失引流。
- 建议：页脚改用 `Ink2 #455E58` 或 JadeDeep 一档（对比 ≥6:1），或给 URL 加一个极小的代码/链接图标；重出海报。
- 工作量：S。

### 问题统计与修复优先级

- P1 两条建议在提交商店前闭环：P1-1 是「重跑截图管线 + 重生成 detail」的一次批量操作（S/M），P1-2 的图上限定语是脚本级 S；两者同批完成后，detail-4 的证据链即与源码一致。
- P2 中 P2-3、P2-6、P2-7、P2-11、P2-12 为 S 级取景/文案/管线修补，可与 P1 同批；P2-4、P2-5、P2-9 为 M 级视觉升级，建议进入下一迭代或本轮收尾；P2-8 依赖真机，是冻结前必验项但不阻塞物料文本提交。
- P3 均为 S 级打磨，可在重拍批次中顺手处理。
- 已确认的优点（不在问题清单）：合成图标注纪律与来源台账；真实 Compose 帧 + 真实控制器夹具 + IHDR 尺寸断言的可复现管线；双语文案完整无溢出（`real-library-en.png` 全帧标签/分类/状态句完整，且有 `TraceCopyCompletenessTest` 锁键）；无黑边红线；关键对比达标且禁用态专门降对比；锁定/重标二次确认/快捷键/60dp 热区/减少透明度降级（`traceGlassSurface(opaque=true)` 实底 + HairlineStrong）等无障碍与防误触契约在源码与帧中互证；物料规格全部合规且体积余量充足；GitHub 公开仓与海报 URL 一致且可访问。

---

## 四、五个「一眼惊艳」的升级点

1. **补一张真机「线稿落纸」英雄帧 + 一支 15 秒演示视频，把核心卖点从合成图变成证据（对应 P1-2、P2-8，工作量 L）。**
   按 `store/README.md:241-245` 的待拍清单，在 PICO Space Pro 上拍：A4 校准格上银杏以墨黑 62% 半透明对齐、三点 L 角标定中的开口准星、标定成功后线稿「落」到纸面的瞬间、隐藏参考图后纸上真实笔迹。选一张 2560×1440 真机帧替换或新增为 detail-1（保留现有合成图作为「示意」槽位并继续带徽标），再剪 15 秒「选图 → 三点标定 → 滑块微调 → 照着描 → 隐藏检查」竖/横版视频作为商店视频。这是临摹品类最有说服力的第一眼证据，也能一次性关闭准星彩色透视可读性、真机玻璃折射、100mm 精度三个「待核」项。

2. **做一张 W1+W2 双窗同框的 Shared Space 主视觉，让「双窗」文案有画面（对应 P2-5、2.4，工作量 M）。**
   用现有六张真实帧在 Pillow/设计工具里合成：暖调真实书桌或墙面透视背景（高色彩复杂度，同时解决 P2-9 的玻璃折射观感），W1 图库大窗在左、W2 控制台 620×720 竖窗悬浮在右前方，两窗带统一的 EdgeLight 光边与暖影，W2 滑块停在 72%/115%/-12°、W1 底部参考卡摘要与之联动（可把两夹具状态统一）。这张图同时用于宽海报右侧设备位（替换单 W1 帧）和一张新 detail 图；若能再录一段「拖 W2 滑块 → W1 参考卡摘要与 Stage 纸面同步」的 3 秒动图/短视频，双窗实时同步就从 `vibelab.yaml` 的文字声明变成可看的交互。

3. **把玻璃材质放回彩色背景，并把分段控件升级为玻璃浮 thumb 语言（对应 P2-4、P2-9，工作量 M）。**
   截图宿主从三段渐变换成授权室内场景或手工 SVG 书桌/墙面，重拍六帧：86% 暖纸玻璃压在复杂暖色背景上，`EdgeLight` 反光环、`FaceLight` 左上柔光与三层暖影会像 `pico-design-lab/glass/v1/shot-wide.png` 一样产生材质层次；内卡补 1dp 暖发丝或极轻接触影。同时把 W1 导航/筛选两组实心 Jade 段改为 GlassPill 轨道 + 白色浮起 thumb（选中段 Jade 文字 + 字重 700 + 轻阴影），Jade 实心只留给每屏一个主动作。重拍后产出一张「玻璃材质特写」detail 图（窗缘光边、色板、滑块 thumb 阴影局部放大），把「白色液态玻璃合规」从令牌承诺变成评审第一眼可见的质感。

4. **做「五色墨线 × 三种纸面」可读性对照资产，把线稿叠加做成可感知的专业能力（对应 P2-7、2.3，工作量 S/M）。**
   用同一套原创银杏路径（与 `BundledArt`/`make_mr_composite.py` 同源）在米白纸、白墙、深色桌面三种背景上渲染五色线稿 + 25/62/72/100% 透明度与增强 0/64/100% 的对照矩阵，明确标注纸白色仅适用于深色面、开启增强后透明底的效果；合成 hook 图改为与 App 一致的单色着色。产出一张 detail 图或一张可交互的「配色可读性」长图，既补齐 P2-7 的预期一致性，又把「边缘提取增强 + 五色」从功能列表升级为品类里少见的可读性工程展示。

5. **把「三点标定成功」做成品牌记忆时刻，并统一双 mark 叙事（对应 P2-10、P1-1，工作量 S/M）。**
   利用已有动效令牌（`TraceTokens.kt:224-230` 的 150/220ms 与 `contentSpring`、SPEC 的减少动效降级）设计一个确定性的「第三点落定 → CornerGuide 三点变 Jade 实心 → 银杏线稿按米制尺寸淡入纸面（620ms 上浮 + 轻微缩放）→ 琥珀状态卡转绿色『纸面已定位』」的标定成功序列，导出为商店视频中的 2-3 秒高光或一张分镜 detail 图；视觉上让几何标定 mark（图标）与银杏内容 mark（窗内/合成）在同一镜头里完成「几何框 → 银杏落纸」的语义接力，并在 `store/README.md` 写明双 mark 分工。配合 P1-1 的管线重跑，让所有商店帧与当前源码、当前品牌资产严格同版。

---

## 五、证据来源与复核入口

- 被评作品源码与物料（均在 `~/Developer/Personal/tracespace-xr/`）：
  - 设计令牌与玻璃材质：`app/src/main/kotlin/io/github/boulea7/tracespace/tokens/TraceTokens.kt`（色板 92-132 行、四层玻璃 137-156 行、光学画笔 179-193 行、阴影 198-201 行、`traceGlassSurface` 246-267 行）
  - 组件库：`app/src/main/kotlin/io/github/boulea7/tracespace/ui/components/TraceKit.kt`（按钮/图标钮/徽标/滑块行/开关/确认模态）、`ui/components/InkSwatchRow.kt`、`ui/components/TraceIcons.kt`
  - 页面与窗口：`ui/desk/TraceDeskRoot.kt`（W1 脚手架与顶栏 288-354 行、语言 Toast 230-267 行）、`ui/desk/LibraryScreen.kt`（网格 193-196 行、参考卡摘要 444-479 行）、`ui/console/ConsoleWindow.kt`（W2 全文 114-497 行）、`ui/stage/PaperStageScreen.kt`（HUD 卡 233-460 行）
  - 截图测试与夹具：`app/src/test/kotlin/io/github/boulea7/tracespace/screenshot/StoreScreenScreenshotTest.kt`（8 个用例 84-150 行、三个 CaptureHost 196-259 行、`StoreBackdrop` 267-280 行）、`StoreScreenFixtures.kt`
  - 物料管线：`store/README.md`（帧映射表 148-155 行、detail 叙事顺序 210-217 行、重拍命令 113-128 行、真机待办 234-249 行）、`tools/make_detail_series.py`（SERIES 203-278 行、设备框 180-186 行）、`tools/make_poster.py`（海报框与胶囊 104、571-586 行、方海报 612-634 行）、`tools/make_mr_composite.py`、`tools/draw_icon_source.py`
  - 项目契约与提交清单：`docs/SPEC.md` §4 设计基调（49-56 行）、§5.4 标定准星（82-95 行）、§5.5 调整（97-108 行）、§6 窗口结构（123-134 行）；`vibelab.yaml`（素材清单、review_notes、`app.id: null`）；`store/source/PAPER_SOURCES.md`
  - 评审图像：`store/screens/real-*.png` 6 张全读、`store/poster-2560x1440.jpg`、`store/square-poster-1024.jpg`、`store/icon-1024.jpg`、`store/detail-1..7.jpg` 与 `store/detail-mr-tracing.jpg` 全读；构建产物比对：`app/build/store-screens/real-calibration-step-zh.png` 等 8 帧（只读）
- 设计基准：`~/Developer/Personal/pico-space-pro-kit-claude/docs/design/GLASS_DESIGN_SYSTEM.md`（§2 材质令牌、§2.4 光边、§3.2/3.4 按钮与分段、§4 热区、§5 禁忌清单）；同轮姊妹评审 `docs/reviews/uiux_r3/wordspace-xr-glass.md`、`cloudbreath-xr-glass.md`、`gaze-repel-xr-glass.md` 的评分口径
- 公开网页核验：`https://github.com/Boulea7/tracespace-xr`（`curl -o /dev/null -w "%{http_code}"` = 200；`gh repo view` = PUBLIC，pushedAt 2026-12-04T05:04:13Z）
- 本次像素核查：Pillow 脚本 `/tmp/ts_analyze2.py`（尺寸/alpha/外框黑像素扫描、令牌色 WCAG 对比）、标签接触表 `/tmp/ts_crops/contact_screens.png`、`contact_details.png`、`contact_build.png` 与关键裁剪 `/tmp/ts_crops/`（均在仓库外，未写入被评仓库）
- 待核项：① 真机 PICO Space Pro 彩色透视下玻璃材质/折射与准星 halo 表现；② 真实 MR 线稿叠加的对比度与 100mm 标定精度、30 分钟 soak（项目自身列为冻结前必验）；③ W1+W2 双窗在 Shared Space 的真实几何与同屏行为（SPEC §6 注记以 SDK 6.3.4 真机联调为准）；④ 12:58 build 库帧布局塌陷是否在 record 任务复现（P2-11）；⑤ 海报页脚灰字实际对比（P3-18）

## 六、提交前仍需用户提供的非视觉信息（按公共规则以占位符保留）

- 发行主体/开发者名称：`{{发行主体}}`；联系邮箱（PICO 控制台必填并需验证码绑定，`vibelab.yaml` 当前故意不填、以 GitHub Issues 联系）：`{{联系邮箱}}`；公开 HTTPS 隐私政策 URL（仓库已有 `PRIVACY.md`/`docs/PRIVACY.md` 与应用内隐私页，但需可访问的公开地址）：`{{隐私政策网址}}`。
- 上述信息不属于本次视觉评审可从本机文件核实的范围，未编造；提交表单与 `vibelab.yaml` 冻结时由用户补齐。

*本评审仅基于本机文件与已渲染图片及一次公开 URL 可达性核验；未运行 adb、未重跑构建或截图任务、未修改 tracespace-xr 仓库任何文件、未推送；输出仅为本文件。*
