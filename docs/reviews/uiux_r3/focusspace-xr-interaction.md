# FocusSpace 专注舱 · 空间交互评审（uiux_r3）

- 评审日期：2026-12-04
- 评审对象：FocusSpace 专注舱（本机 `~/Developer/Personal/focusspace-xr`；PICO Space Pro / PICO OS 6 / PICO Spatial SDK 6.3.4 Spatial Compose；包名 `io.github.boulea7.focusspace`；公开仓库 <https://github.com/Boulea7/focusspace-xr>）
- 任务范围：W1 专注舱 / W2 统计窗多窗口是否有意义；木鱼「注视+捏合」与手柄、键盘兜底；音频反馈与独立音效开关；目标尺寸；长时间使用疲劳风险。产出总体评分（满分 15）、最多 20 条问题、5 个低成本空间升级点。
- 证据来源（均为本机文件或本次实跑）：`README.md`、`docs/SPEC.md`、`docs/ROADSHOW.md`、`docs/SOAK_CHECKLIST.md`（工作树未提交）、`app/src/main/kotlin/io/github/boulea7/focusspace/` 下 `ui/`（FocusDesk、WoodfishPad、StatsWindow、StatsCharts、FocusComponents、FocusTokens、SettingsSubwindow、SoundscapePanel、ConfigPanel、TimerRing、FocusTheme、FocusFeedback、FocusIcons）、`state/FocusController.kt`、`Main.kt`、`platform/LaunchActivity.kt`、`AndroidManifest.xml`、`audio/WoodfishPlayer.kt`、`spatial/SpatialHapticFeedback.kt`、`spatial/SpatialAudioCuePlayer.kt`、`i18n/FocusStrings.kt`；`store/screens/` 12 张 PNG；`.github/workflows/ci.yml`；git 提交历史；矩阵仓 `tools/spatial-lint` 本次实跑；本机姊妹仓 `wordspace-xr/docs/dev/SPATIAL_API_NOTES.md`（仅作 PICO 6.3.4 API 用法佐证）。
- 证据边界：只读评审，未运行应用、未执行 adb、未做真机验证。12 张截图按 README「截图」节自述均为 Roborazzi/Robolectric + NATIVE Skia 的 JVM Compose 真实渲染帧，**不是头显真机截图**（`README.md:39-44,77-81`）。布局与尺寸结论由源码常量与截图互证；凡依赖头显输入链、角大小、触觉/音频硬件的结论标「待核」。评审基于 2026-12-04 工作树：`README.md`、`docs/ROADSHOW.md`、`FocusController.kt`、`SoundscapeMixer.kt` 有未提交修改，另有未跟踪的 `core/StatsSnapshotCache.kt`、3 个测试文件与 `docs/SOAK_CHECKLIST.md`（`git status` 核实）。【核对代理补记 2026-12-04】上述未提交/未跟踪内容已于当日 13:36 由提交 `1306b93` 全部入库（含 README/ROADSHOW/FocusController/SoundscapeMixer 改动、`core/StatsSnapshotCache.kt`、3 个测试文件与 `docs/SOAK_CHECKLIST.md`），复核时该批文件在 `git status` 中已干净；问题 18 中计数漂移与「测试尚未提交」的表述以该提交为准已消解，而 lint 为红、CI 不跑测试/lint 两项经本次复核仍属实。

## 总体评分：11 / 15

一句话结论：**这是一个交互架构明显高于参赛平均水准的作品**——单一 `StateFlow` 驱动四表面、木鱼五反馈链路完整且三通道等价、60 dp 热区/16 dp 间距/返回栈/无障碍档位都落到了代码与静态门禁；但在比赛默认的 1120×720 双栏首屏里，**招牌木鱼被压到 216 dp 命中盒、三音色与缩放控件被移出木鱼卡（藏进设置）**，且全部空间交互尚无一次真机验收、一张商店帧与当前 head 布局路径不一致、`spatial-lint --strict` 当前为红。修好下列 P1 并跑完 SPEC §11.4 真机矩阵后，可达 13/15。

| 评审维度（满分） | 得分 | 主要依据 |
| --- | --- | --- |
| 木鱼核心敲击与三通道等价（5） | 4 | 注视 hover+捏合走 PICO 标准链（`WoodfishPad.kt:202-214`），声/回弹/光环粒子/触觉/计数 combo 五反馈与 `fishTapSeq` 重启动画齐备（`WoodfishPad.kt:134-152`、`FocusController.kt:306-318`）；K 全局、点击聚焦 Space、手柄扳机等价。扣分：特效锚中心非落点、触觉硬编码右手、K 不受模态守卫、Space 双触发风险待核 |
| 多窗口信息架构（4） | 3 | W2 是真实独立 `WindowContainer(id="focus_stats")` 单例、与 W1 同进程同 `FocusController`（`Main.kt:62-104`），新增 streak/7 日图/月历/记录等纵向内容，窗口拆分有意义；扣分：与 W1/Augment 数字重叠、W2 首屏月历被裁且无滚动提示、未来日历格语义错误、无空间布局协同、S 关闭未在 W2 接线 |
| 目标尺寸/人体工学/长时疲劳（3） | 2 | 全控件 ≥60 dp、间距令牌化、零 hover 震动、减动效/大字号/实底档位齐全（`FocusTokens.kt:179-196`、`Main.kt:52-54`）；扣分：默认宽栏招牌鱼 216 dp 低于自家 SPEC ≥240/260 红线、13 sp 说明文字低于自家 ≥15 sp 基线、首启引导在折叠下方、高密度双滚动列与 5 Hz 全量重组的长时影响无真机数据 |
| 音频反馈与独立开关/无障碍（3） | 2 | 木鱼音效独立持久化开关且静音不影响计数/连击/触觉（`FocusController.kt:314-316,429-430`；`WoodfishPad.kt:254-276`；`SettingsSubwindow.kt:177-184`），阶段提示音另有开关+音量，触觉独立开关；扣分：木鱼音量固定 0.95 不可调、木鱼声非空间化、`SpatialAudioCuePlayer` 死代码与未登记资产、对比度/真机走查未做 |
| **合计** | **11/15** | 代码与文档的诚实度（明确声明无真机证据）是加分项；空间交互的「最后一公里」（真机命中/手感/布局）与默认首屏的名场面可达性是主要扣分项 |

## 一、多窗口（W1 专注舱 + W2 统计窗）是否有意义

**结论：拆分成立，且满足赛事多窗口要求；但 W2 的信息增量与 W1 现有表面有重叠，空间编排尚未设计。**

| 表面 | 代码事实 | 空间交互评价 | 来源 |
| --- | --- | --- | --- |
| W1 主控制台 `MainPlanarWindow` | Manifest 默认 1120×720 dp、Planar、`materialbackground=1`；DSL 约束最小 880×600 | 配置/计时环/木鱼/声景/主 CTA 单屏 + bounded 滚动；≥900 dp 内容宽走左右双独立滚动列，<900 回退单栏 | `AndroidManifest.xml:44-62`；`Main.kt:39-60`；`FocusDesk.kt:306,449-683` |
| W2 统计窗 `focus_stats` | 独立 `WindowContainer`，720×820 dp、`resizeType=Automatic`、最小 640×720、`enableMaterialBackground=true`；不自动打开，由 W1 `LocalSpatialNavigator.openWindowContainer(id,tag,Bundle())` 按需开 | 四大 KPI + 7 日柱图 + 42 格月历 + 最近 20 条，全部 collect 同一 StateFlow；固定 id 单例、关闭走 `closeWindowContainer` + `onStatsClosed`，DisposableEffect 兜底系统关闭 | `Main.kt:62-104`；`FocusDesk.kt:101-133`；`StatsWindow.kt:72-293`；`FocusController.kt:659-660` |
| 设置 Subwindow | `Subwindow(Placement.Right, 360.dp)`，`followViewpoints={Front,Left}`，内容高 max 860 可滚动 | 语言/无障碍/触觉/提示音/木鱼音色缩放/呼吸默认/清空统计；有显式关闭按钮 + Esc 优先级链 | `FocusDesk.kt:227-235`；`SettingsSubwindow.kt:52-66`；`FocusController.kt:526-571` |
| Augment 胶囊 | `Augment(anchor=Bottom, offset y=-20/z=24)`，含阶段+mm:ss+今日番茄/木鱼文案与一个可交互语言按钮 | 状态常驻视野下方；路演 Runbook 把「点胶囊 EN 切英文」列为演示动作，证明胶囊内放 Button 是本仓已用模式 | `FocusDesk.kt:238-287`；`docs/ROADSHOW.md:29` |

意义判断：W1 是「操作与陪伴」表面（计时、敲鱼、混音），W2 是「回顾与激励」表面（连续天数、月历打卡、历史记录），后者内容量与阅读姿态不适合塞进 W1；双窗共享单一 `FocusController` StateFlow、无第二份状态（`docs/SPEC.md:191-207` 的架构承诺在 `FocusController.kt:50-123` 与两个 Content 的 `collectAsState()` 中落实），W2 打开时 W1 敲击会同帧刷新（`FocusController.tapWoodfish` 每次 `publish`）。这是真实的多窗信息架构，不是为赛题硬开的第二个窗。

但有三个削弱点：① 今日分钟/番茄/木鱼数在 W1 宽栏 `TodayFocusSummary`（`FocusDesk.kt:921-955`）、木鱼卡计数行（`WoodfishPad.kt:163-184`）和 Augment 胶囊（`FocusDesk.kt:1267-1296`）已各出现一次，W2 四瓦片里三个是重复信息，W2 独有价值只有 streak/7 日图/月历/记录；② W2 副标题「与主窗口共享同一状态，实时同步」是架构说明而非用户收益（`i18n/FocusStrings.kt:309,480`，渲染于 `StatsWindow.kt:160-165`）；③ 两窗 + 右侧 Subwindow + 底部胶囊在 Shared Space 的相对位置、视野占用与遮挡没有任何布局策略或真机记录（详见问题 11）。

## 二、木鱼敲击链路核查（任务重点）

代码层面，一次敲击的五条反馈与兜底均有实现，且所有输入通道汇聚到同一个 `FocusController.tapWoodfish()`：

| 环节 | 实现事实 | 来源 |
| --- | --- | --- |
| 注视+捏合 | 木鱼容器 `Modifier.spatialHoverEffect().clickable(role=Role.Button, onClick={ controller.tapWoodfish() })` + `semantics { contentDescription = fishTapDesc(todayTaps) }`；这是 PICO 标准空间输入链（姊妹仓已验证用法：`spatialHoverEffect()` 须在 `clickable` 前） | `WoodfishPad.kt:199-216`；`wordspace-xr/docs/dev/SPATIAL_API_NOTES.md` §6.3 |
| 手柄/键盘兜底 | 手柄射线扳机走同一 `clickable`；根级 `onKeyEvent` 处理 `K`（忽略 `repeatCount!=0` 长按重复）；木鱼聚焦时 Space/Enter 由 `clickable` 自身激活；`[`/`]` 与 A−/A+ 调缩放 | `FocusDesk.kt:139-196`；`WoodfishPad.kt:307-331` |
| 声音 | 单个 `SoundPool`（`maxStreams=16`）加载 3 个合成 WAV，`play` 音量 0.95；加载/播放失败只 Log.w 不崩；木鱼开关关闭时不播音但计数照常 | `audio/WoodfishPlayer.kt:19-79`；`FocusController.kt:314-316` |
| 回弹 | `LaunchedEffect(state.fishTapSeq)` 每次新敲击取消旧动画并重启：正常 180 ms 两段 tween 到 0.94；减动效 80 ms 线性到 0.96 | `WoodfishPad.kt:134-152`；令牌 `FocusTokens.kt:218-220` |
| 光环粒子 | 每击一个 `FishBurst`（上限 14 个），Canvas 画扩散扫光圆环 + 7 颗粒子，约 500 ms 消亡；combo≥5 增强 1.35×；减动效降级为一次 alpha 圆闪 | `WoodfishPad.kt:67,123-131,370-416` |
| 触觉 | 经 `LocalHandControllerHaptic` 发 custom 脉冲（木鱼 45 级/180 Hz/18 ms），受 `hapticsEnabled` 门控；进程级 `ZeroHoverBuzzHapticConfiguration` 把 hover/press/step 震动全置 None | `ui/FocusFeedback.kt:15-40`；`spatial/SpatialHapticFeedback.kt:16-61`；`Main.kt:52-54,82-84` |
| 计数/combo | `FishStats.tap(now)` 纯函数聚合，2000 ms 连击窗；`fishTapSeq` 驱动 UI 动画；每次敲击合并落盘（300 ms 合并 + onStop 强制 flush）；W2 同 StateFlow 同帧刷新 | `FocusController.kt:306-318,612-657`；`docs/SPEC.md:240` |
| 异常兜底 | SoundPool 失败有光效/触觉/计数；触觉 `try/catch Throwable` 静默；设置与统计持久化有原子写/.bak/损坏隔离与单测 | `WoodfishPlayer.kt:41-43,59-61`；`SpatialHapticFeedback.kt:56-60`；`docs/SPEC.md:241` |

音频开关体系评价：**木鱼音效开关与阶段提示音开关是两套独立持久化设置**——木鱼开关在木鱼卡与设置 Subwindow 各有一个同一键 `woodfishSoundEnabled`（`WoodfishPad.kt:266-275`、`SettingsSubwindow.kt:177-184`），提示音 `cueSoundEnabled` + `cueVolume` 只控制完成铃/相位铃（`FocusController.kt:178-180,190,203`），触觉另有总开关。静音木鱼不影响计数/连击/触觉/动画，符合任务要求与 SPEC §5.5。缺口是木鱼本身没有音量档（见问题 13）。

## 三、问题清单（共 20 条）

严重度口径：P1 = 影响核心空间体验或物料真实性，建议路演/提交前处理；P2 = 影响效率、一致性或长时舒适，建议本轮修；P3 = 打磨与卫生。标注【已核实】= 本次读码/读图/实跑/git 历史可证；【待核】= 需真机或运行时确认。

### P1 · 核心体验与证据

**1.【已核实事实 + 待核结论】全部空间交互尚无真机验收，关键链路只有代码与 JVM 帧证据。** README 明确「仓库目前没有 `docs/screenshots/` 目录，也没有任何真机验收记录」（`README.md:77-81`）；新增的 `docs/SOAK_CHECKLIST.md` 也写明「仓库当前没有真机 soak 记录，本文不把 JVM 仿真结果冒充真机结论」。因此注视命中率、捏合是否触发 `clickable`、裸手双手张合是否映射 Compose 多指针（SPEC §5.7 自己列为 Day6 真机 spike 回写项，`docs/SPEC.md:131`）、触觉在裸手/左手下是否生效、W1+W2 同屏几何，均未闭环。这是空间交互评审最大的不确定性来源，需按 `docs/SPEC.md:327` 与 `SOAK_CHECKLIST.md` §2 由使用者本人执行。

**2.【已核实】默认生产双栏首屏里，招牌木鱼的命中盒只有 216 dp、可见鱼体约 186 dp，低于项目自己的人体工学红线。** 宽栏传 `fishBaseSize = 216.dp`（`FocusDesk.kt:318,565`），`fishSize = (baseSize * scale).coerceIn(216.dp, 460.dp)` 且默认 scale=1.0（`WoodfishPad.kt:193-197`）；鱼体椭圆只占盒宽 0.86（`WoodfishPad.kt:428`），即视觉宽约 186 dp。而 SPEC §5.5.1 要求木鱼「视觉直径约 300–420 dp……最小 260 dp；组件整体 ≥240 dp 热区」（`docs/SPEC.md:116`）。216 dp 仍远高于平台 60 dp 最低目标（`FocusTokens.HitMin`），但作为「W1 最大可交互件/名场面」在 SPEC 假设的 1.5–2 m 观看距离（`docs/SPEC.md:30`）下偏小；代码注释说明 216 是为让卡片在 1120×720 scroll=0 避开底部淡出而设的「store-framing floor」（`WoodfishPad.kt:194-196`、提交 `5a60366`），即布局为商店帧让步。用户把缩放调到 1.4× 可达约 302 dp，但宽栏的 A−/A+ 与滑块恰好被隐藏（见问题 3），放大入口只剩设置 Subwindow 或键盘 `[`/`]`。

**3.【已核实】三种音色与缩放控件在默认宽栏木鱼卡上被整体移除，核心卖点在首屏不可达，且音色没有键盘等价路径。** 宽栏调用 `WoodfishPad(..., showTuningControls = false)`（`FocusDesk.kt:560-582`），该参数为 false 时音色 `FocusSegmented` 与 A−/百分比/A+/滑块行不组合（`WoodfishPad.kt:282-341`）；同一控件只存在于设置 Subwindow（`SettingsSubwindow.kt:176-229`，需点齿轮或按 G 打开）与 880×600 窄栏/独立截图宿主。SPEC §5.5.4 明确「音色切换：木鱼旁三个分段」（`docs/SPEC.md:119`），README 功能段也把「程序合成的三种木鱼音色」列为 W1 主件能力（`README.md:20-23`）。键盘映射里 `[`/`]` 可缩放，但没有任何键切换音色（`FocusDesk.kt:152-195`）。提交 `5a60366` 隐藏该行的直接原因是旧帧中选中蓝 chip 戳进 24 dp 底部淡出并被 CTA 硬切——这是布局裁切问题，不应以移除控件解决（右栏本身可滚动且有淡出）。

**4.【已核实】商店帧 `real-desk-fish-controls-zh.png` 与当前 head 的宽栏代码路径不一致，属于「旧布局帧充当现布局证据」。** 该 PNG 最后一次随提交 `fd76d47` 更新；引入 `showTuningControls` 的 `5a60366`（2026-12-04 08:59）在提交说明中写明：宽栏不再渲染音色/缩放行后，「`real-desk-fish-controls-zh.png`……remain byte-identical to HEAD (the fish-controls evidence frame is restored after re-recording)」，即重新录制后又把旧帧恢复入库。当前测试 `realDeskFishControlsChinese()` 仍以 `DeskCaptureHost(anchorSection=FISH_CONTROLS)` 渲染 `FocusDeskContent`（`app/src/test/kotlin/.../screenshot/StoreScreenScreenshotTest.kt:289-304`），而宽栏下锚点所挂的音色行不组合、`anchorCoords` 恒为 null（`WoodfishPad.kt:291` 的 `controlsAnchorModifier` 只在 `showTuningControls` 分支使用），重录将得到与 overview 近似的无控件帧。但 README 截图表仍把该图描述为「宽右栏 FISH_CONTROLS 锚定，清亮/低沉/引磬轻叮与 A−/100%/A+ 缩放行」（`README.md:56-59`），未注明它是旧布局保留帧。评审者若按图在默认首屏找控件会找不到。

**5.【已核实】首启引导条在默认宽栏布局位于左栏配置卡之后，scroll=0 不可见，与 SPEC「首屏显示引导」不符。** `coachVisible` 首启为 true（`FocusController.kt:100`，`FocusSettingsStore.isCoachDismissed()` 默认 false），引导文案是「注视按钮会高亮，捏合即可操作；敲一敲下面的木鱼试试」（`i18n/FocusStrings.kt:221`）。但宽栏左栏顺序为 计时环卡 → ConfigPanel（READY 态）→ CoachHint（`FocusDesk.kt:496-524`）；1120×720 下左滚动视口约 480 dp，计时环卡约 280 dp、ConfigPanel 约 300+ dp，引导条在首屏折叠以下。窄栏顺序同样是 ConfigPanel → CoachHint → TimerSection（`FocusDesk.kt:629-633`）。文案引导用户去右栏木鱼，自身却藏在左栏滚动区下方；商店 overview 帧（运行态夹具）中也看不到该条。

### P2 · 效率、一致性与长时舒适

**6.【已核实】敲击光环与粒子固定从木鱼 Canvas 中心扩散，不是 SPEC 承诺的「敲击点」。** `drawFishEffects` 中 `val c = center`（`WoodfishPad.kt:375`），所有 burst 的环心与粒子角度都以画布中心计算；`FishBurst` 只存 id/时间/enhanced（`WoodfishPad.kt:67`），不存落点。注视捏合时用户视线/射线落在鱼身任意位置，反馈却始终从鱼心炸开，鱼体越大错位越明显；SPEC §5.5.2 原文为「敲击点扩散一圈暖金光环 + 6–8 个光粒」（`docs/SPEC.md:117`）。

**7.【已核实代码 / 待核设备】触觉脉冲硬编码右手控制器。** `SpatialHapticFeedback.commitPinch/confirmSelection/destructiveConfirm` 全部传 `HandController.Right`，`pulse` 默认参数也是 `HandController.Right`（`spatial/SpatialHapticFeedback.kt:33-48`）。PICO API 支持 `HandController.Left/Right/Unknown`（本机 `wordspace-xr/docs/dev/SPATIAL_API_NOTES.md` §8.1 记录的 `SpatialHandControllerHaptic.feedback(type, hand)`）。纯裸手捏合（任务指定的主路径）下 `LocalHandControllerHaptic` 对应哪个手、是否有触觉通道，代码无适配且调用被 `catch (_: Throwable)` 静默（`SpatialHapticFeedback.kt:56-60`）；左手手柄用户的敲击触觉固定出现在右手。

**8.【已核实代码 / 待核运行时】键盘模态守卫不完整，且全局 Space/Enter 与聚焦控件激活存在双触发风险。** 根键处理器对 `S/G/Space/Enter` 有 `modalOpen` 守卫（`FocusDesk.kt:148-152,158-192`），但 `K` 分支无守卫（`FocusDesk.kt:153-156`）、`[`/`]` 也无守卫（`:177-185`）：结束确认卡/完成面板/设置/清空确认打开时，空间输入被全屏 `OverlayScrim` 拦截（`FocusDesk.kt:1255-1265`），键盘 K 仍会计数、发声、出光效。另外根处理器在 ACTION_DOWN 对 Space/Enter 无条件调 `primaryAction` 且不检查 `event.isConsumed`（`FocusDesk.kt:187-192`），而木鱼/CTA 聚焦时 Space 的激活依赖子级 `clickable` 在按键链中的消费顺序；README 映射表同时承诺「木鱼聚焦时 Space = 敲击」与全局「Space = 开始/暂停」（`README.md:161-170`、`docs/SPEC.md:151`）。全仓 `app/src/test` 无任何 KeyEvent 模拟测试（grep 核实），该路径只能靠手工矩阵确认。

**9.【已核实】W2 月历把未来日期与过去零记录日渲染成同一种暖灰格，语义误导。** `MonthCalendar` 对所有 `tier==0` 的月内格统一用 `FocusTokens.Track.copy(alpha=0.35f)` 填充（`ui/StatsCharts.kt:158-162`），不区分 `cell` 日期是否晚于今天。截图夹具今日为 2026-12-28，`real-stats-week-zh.png` 中 29/30/31 三个未来格呈明显灰褐实心块，与 12 月内无记录的过去日同色，视觉上像「漏打卡」；图例只说「颜色越深当日专注越多，对勾表示当天有 ≥1 分钟有效专注」（`StatsCharts.kt:140-146`；文案键 `calendarLegend`），没有「未来日期」说明。翻月按钮已禁止翻到当前月之后（`StatsWindow.kt:93-94,231-243`），但当月内未来格仍在。

**10.【已核实】W2 首屏月历下半与最近记录被裁、缺少滚动提示；键盘 `S` 关闭 W2 未接线。** W2 是 720×820 dp 单 `LazyColumn`（`StatsWindow.kt:173-290`），按令牌尺寸估算 KPI 行约 110 dp、7 日图卡约 230 dp、月历卡约 390 dp，而列表视口约 660 dp；`real-stats-top-zh.png`（scroll=0 锚定帧）底部正好裁在 12 月第 5 行（21–27），月历图例与 20 条记录完全在折叠下方。W1 两栏都有 24 dp `ScrollBottomFade` 渐变提示可滚动（`FocusDesk.kt:837-849`），W2 没有任何同类 affordance。键盘方面 W2 根节点只处理 Esc（`StatsWindow.kt:125-135`），README 映射表与 SPEC §5.10 承诺「`S` 开 / `Esc` 关」（`README.md:165`、`docs/SPEC.md:154`），但 `S` 的处理器只存在于 W1 的 `FocusDesk` 根（`FocusDesk.kt:158-161`）；W2 获焦时物理键是否到达 W1 窗口【待核】，代码层面 W2 内没有 `S` 关闭等价路径。

**11.【已核实代码 / 待核设备】四个空间表面没有布局协同，同屏编排与 Subwindow 跟随参数存疑。** W2 打开调用 `openWindowContainer(id, tag, Bundle())`，Bundle 为空、无位置/锚点参数（`FocusDesk.kt:123-133`），落点与层级由系统决定；W1 默认 1120×720 dp 是大窗，设置 Subwindow 固定右侧 360 dp（`FocusDesk.kt:228-234`、`SettingsSubwindow.kt:54`），Augment 锚底部。SPEC 只验收「W1/W2 可同时在 Shared Space 可见并操作」（`docs/SPEC.md:207`），没有规定相对布局。另 `FocusDesk` 中 `isRtl=false` 时 `followPoints = setOf(ViewPoint.Front, ViewPoint.Left)`（`FocusDesk.kt:97-98`），却把同一集合传给 `placement = SubwindowPlacement.Right` 的设置窗（`:229-230`）；本机已验证 API 笔记的模板用法是 Right 配 `Front + Right`（`wordspace-xr/docs/dev/SPATIAL_API_NOTES.md` §3.4）。该组合在真机上的跟随/停靠表现需走查。

**12.【已核实】13 sp 的 `CaptionSize` 被大量用作元信息正文，低于项目自定字号基线。** 令牌规定「正文 ≥17 sp Medium、元信息 ≥15 sp」（`tokens/FocusTokens.kt:199-208`；`docs/SPEC.md:64`），但 `CaptionSize=13.sp` 用于：W2 柱顶数值与星期（`StatsCharts.kt:53,94`）、月历星期/日期/图例（`:122,142,182`）、记录日期（`StatsWindow.kt:403`）、W1 键盘提示（`FocusDesk.kt:588`）、锁定提示 chip（`FocusDesk.kt:900`）、设置底部提示（`SettingsSubwindow.kt:304`）。矩阵仓 spatial-lint 的 CE-002 口径是元信息 `<14.sp` 报警（`tools/spatial-lint/src/analyzers/kotlin.mjs:151-163`、`tools/spatial-lint/README.md` CE-002 行）；本次实跑 lint 未报 CE-002，是因为检查器只识别字面量 `fontSize = 13.sp`，解析不到 `FocusTokens.CaptionSize` 常量。头显微 OLED 在 1.5–2 m 下 13 sp 的实际可读性【待核】，但与自家 SPEC 冲突是确定的。

**13.【已核实】木鱼敲击音量固定 0.95，没有独立音量档，也不受「提示音音量」控制。** `WoodfishPlayer` 以 `TAP_VOLUME = 0.95f` 双声道满幅播放（`audio/WoodfishPlayer.kt:51-54,72`）；设置里的 `cueVolume`（默认 0.35）只传给 `StageCuePlayer.playBell/playJingle`（`FocusController.kt:179,190,203`；`SettingsSubwindow.kt:159-173`）。木鱼有独立开关（满足「独立音效开关」要求），但连续 50 次敲击或长时间减压使用时，用户无法把木鱼声调小，只能整体静音；三种音色 WAV 本身电平差异也未在代码中归一。

**14.【已核实代码 / 待核真机】200 ms 节拍无条件发布新状态，四个表面以 5 Hz 全量重组；长时功耗/热与稳定性只有 JVM 仿真。** `tickRunnable` 每 200 ms 调 `tick()` → `publish(now)` → `_state.value = buildState(now)`（`FocusController.kt:84-93,156-162,608-657`），即使状态无变化也产生新 `FocusUiState`，W1/W2/设置/Augment 的 `collectAsState()` 都会重组（统计聚合有 `StatsSnapshotCache` 缓存，但 UI 重组不跳过）。SPEC 预算要求 90 Hz 稳态 ≥80 fps、30 分钟 soak 无热节流（`docs/SPEC.md:325-329`）；工作树新增的 `SoakSimulationTest` 只覆盖纯 JVM 状态机 45 模拟分钟（`docs/SOAK_CHECKLIST.md:1-20`），不含 Compose 渲染、真实音频与 PICO 输入/热。长时间佩戴的疲劳风险还包括：白色 86% 暖玻璃是唯一视觉基调、无深色/自适应模式（`docs/SPEC.md:9` 明确不做深靛提案，但未提供暗色替代），暗环境下亮面板眩光与眼疲劳无实测；连续捏合 50 次需持续注视 216 dp 小鱼（见问题 2）。

### P3 · 打磨与卫生

**15.【已核实】W2 标题下副标题是开发者视角文案。** 「与主窗口共享同一状态，实时同步」/「Shares one state with the main window, live」（`FocusStrings.kt:309,480`）对用户不传达任何可行动信息，且在商店截图 `real-stats-top-zh.png` 中与大标题同框，容易被评委视为「实现说明外露」。建议改为用户收益句（如「专注、番茄与木鱼记录，按天回顾」）或直接删除。

**16.【已核实】W2 图表柱与月历格缺少语义节点。** `WeekBarChart` 的柱 `Box` 无 `semantics/contentDescription`（`StatsCharts.kt:72-87`），`CalendarCell` 整格只有视觉文字与 13 dp 对勾图标且 `contentDescription=null`（`StatsCharts.kt:192-198`、`StatsWindow` 调用处）；柱顶数值与月历数字虽肉眼可读（非颜色编码，这是优点），但焦点遍历与无障碍播报拿不到「12 月 4 日专注 128 分钟」这类聚合描述。W1 木鱼与所有 PICO 控件都有 semantics，W2 是明显短板。

**17.【已核实】未接线的空间音频播放器与未登记资产。** `spatial/SpatialAudioCuePlayer.kt` 封装了 PICO Core ECS `AudioResource.load(... FROM_ASSETS ...)` 与 `LocalAudioEffectPlayer.playSystem(...)`，但全 `app/src/main` 与 `app/src/test` grep 无任何引用（仅文件自身）；其引用的 `app/src/main/assets/audio/spatial_commit_cue.wav`（23 KB，文件存在）未出现在 `docs/SPEC.md:251-258` 资产表，也未在 `ASSET_CREDITS.md`/`THIRD_PARTY_NOTICES.md` 登记（grep 无命中）。要么接线为控件提交音，要么移除并补台账，避免「死代码 + 账外资产」进入提交包。

**18.【已核实】静态门禁当前为红且 CI 不跑测试/lint，文档计数漂移。** 本次实跑 `node tools/spatial-lint/cli.mjs ~/Developer/Personal/focusspace-xr --strict`（2026-12-04）结果：67 文件、`FAIL 0 error(s), 2 warning(s)`、进程退出码 1——`CE-011`（`FocusDesk.kt:228` 的 `Subwindow` 缺 `onDismissRequest`；实际已有内容关闭按钮与 Esc 链，但静态检查看不到）与 `CE-010`（`FocusDesk.kt:1256` `OverlayScrim` 裸 `Box.clickable` 无 Role.Button）。README 把该命令列为提交前自检（`README.md:138-141`），SPEC §11.1 要求「strict 0 error」（`docs/SPEC.md:296`）；而 `.github/workflows/ci.yml` 只跑 `assembleRelease` + `vibelab_check.py` + Python 工具测试，不跑 `testDebugUnitTest` 也不跑 spatial-lint。测试计数三处不一致：已提交 README 为 15 类/116 例，工作树 README 已改为 18 类/125 例（`README.md:115`），`docs/ROADSHOW.md:27,121,131` 仍写 15 类/117 例；新增 3 个测试文件尚未提交。【核对补记】该漂移已由提交 `1306b93`（2026-12-04 13:36）消解：README `:115,:241` 与 ROADSHOW `:30,:124,:134` 均为 18 类/125 例，3 个新测试文件（`SoakSimulationTest`、`StatsSnapshotCacheTest`、`SoundscapeMixerLifecycleTest`）与 `docs/SOAK_CHECKLIST.md` 已入库；本次复核重跑 lint 仍为 67 文件、`FAIL 0 error(s), 2 warning(s)`、`--strict` 退出码 1（CE-010/CE-011 行号不变），`.github/workflows/ci.yml` 仍只跑 `assembleRelease` + `vibelab_check.py` + Python 工具测试，未纳入 `testDebugUnitTest` 与 spatial-lint。

**19.【已核实】单横笔画图标/标签在小尺寸下像破折号。** 近 7 日图今天（夹具为周一）的星期标签是加粗「一」，在 `real-stats-top-zh.png` 中呈现为一条蓝色短横，与柱图基线/负号难以区分（`StatsCharts.kt:89-100`）；五轨声景的「棕噪」自绘图标是一条正弦波（`ui/FocusIcons.kt:156-168`），在 26 dp、13 sp 行内视觉上也接近一条横线（见 `real-soundscape-mix-zh.png` 末行）。建议周一标签改用「周一」或给今日列加圆点/底色，棕噪图标增加低频波形振幅层次。

**20.【已核实】休息呼吸环信息密度偏高。** 240 dp 紧凑环内同时叠外计时环（14 dp 描边）、内呼吸环（半径 0.60、9 dp 描边 + 径向辉光）和四行文字（相位+秒 19 sp、倒计时 38 sp、阶段 15 sp、轮次 15 sp）（`TimerRing.kt:53-165`）；`real-break-breath-zh.png` 中「吸气 2」压在内呼吸环弧线上方，两个倒计时（呼吸相位秒 vs 休息 04:58）同环竞争注意。减动效/大字号档下拥挤会加剧，建议呼吸态把「第 n/4 轮」移出环或把相位秒并入相位行样式区分。

## 四、5 个低成本空间升级点（给出 API/组件名与仓库依据）

**U1. 让木鱼光环从真实敲击点扩散（修问题 6，成本最低、名场面收益最直接）。**
做法：给 `FishBurst` 增加 `origin: Offset` 字段（`WoodfishPad.kt:67`）；在木鱼容器现有 `pointerInput(Unit){ detectTransformGestures(...) }`（`WoodfishPad.kt:202-206`）旁用 `detectTapGestures(onTap = { offset -> ... })` 或在同一 `pointerInput` 的 `awaitPointerEventScope` 中记录按下位置，把落点经 `fishTapSeq` 对应的 burst 带入；`drawFishEffects` 把 `val c = center`（`:375`）改为 `burst.origin`（粒子角度与环半径公式不变）。注意与 `clickable` 的敲击路径共用 `controller.tapWoodfish()`，落点只影响视觉。
API/组件：`androidx.compose.foundation.gestures.detectTapGestures`、`PointerInputScope`、现有 `DrawScope.drawCircle`/`drawArc`。
仓库依据：`FishBurst`/`drawFishEffects` 已是「每击独立 burst」结构，改动局限于 `WoodfishPad.kt` 一个文件；SPEC §5.5.2 本就要求「敲击点扩散」（`docs/SPEC.md:117`）。

**U2. 把音色/缩放行以紧凑形式放回宽栏木鱼卡，并补音色键盘键（修问题 3/5，直接恢复卖点可达性）。**
做法：宽栏调用不再传 `showTuningControls=false`，而是给 `WoodfishPad` 增加一个 `compactTuning: Boolean` 变体：音色三 chips 用现有 `FocusSegmented`（`ui/FocusComponents.kt:188-238`，每项已 ≥60 dp 命中、语义选中态）压成单行、缩放只保留 A−/百分比/A+ 与细滑块（`FocusSlider`，`FocusComponents.kt:276-314`），沿用 `WIDE_FISH_VERTICAL_SPACING_DP=10` 节奏；若 scroll=0 仍超高，依赖已有的右栏 `verticalScroll(rightScrollState)` + `ScrollBottomFade`（`FocusDesk.kt:545-595,837-849`），不再用「整行移除」解决裁切。根键映射新增 `T` 循环 `WoodfishTimbre.entries` 并调用已有 `controller.setTimbre(...)`（`FocusController.kt:336-344`，自带试敲一声）。同时重新录制 `real-desk-fish-controls-zh.png` 使帧与 head 路径一致。
API/组件：`FocusSegmented`、`FocusSlider`、`FocusSquareButton`（`FocusComponents.kt:348-372`）、`onKeyEvent`（`FocusDesk.kt:139`）。
仓库依据：控件、锚点机制（`DeskScrollAnchor.FISH_CONTROLS`）、设置页同一控件与持久化键全部已存在；`5a60366` 的裁切问题在提交说明中有明确几何数据，紧凑行 + 滚动兜底可解。

**U3. 触觉按触发手分发，补齐裸手/左手等价（修问题 7）。**
做法：把 `SpatialHapticFeedback` 三个固定 `HandController.Right` 的方法改为接收 `hand: HandController` 参数（或新增 `fishTap(hand)` 重载），调用链 `FocusHaptics.fishTap(enabled)`（`ui/FocusFeedback.kt:17-19`）从敲击事件来源取手别：手柄射线点击可由 PICO 输入事件/`HandController` 扩展取得（API 笔记记录 `com.pico.spatial.ui.input.pointer` 有 `HandController.toHandController(InteractionKindExtra)`，`wordspace-xr/docs/dev/SPATIAL_API_NOTES.md` §6.3）；裸手捏合与键盘/K 路径用 `HandController.Unknown`（SDK 支持的枚举值，同笔记 §8.1），由系统路由到当前活跃控制器或静默。保留现有 `try/catch` 与设置门控。
API/组件：`com.pico.spatial.ui.platform.SpatialHandControllerHaptic.feedback(HandControllerHapticType, HandController)`、`HandController.{Left,Right,Unknown}`、`HandControllerHapticType.custom(level,frequency,duration)`。
仓库依据：该类就是从云息 vendored 的同一封装（`docs/SPEC.md:262,337`），API 调用方式已在本仓编译通过；改动不涉及 UI 布局。

**U4. W2 改双列自适应 + 滚动渐隐 + 未来日历格区分（修问题 9/10/12，提升长时回看效率）。**
做法：① 仿 W1 已验证的 `BoxWithConstraints` 断点模式（`FocusDesk.kt:449-456`，`WIDE_LAYOUT_MIN_CONTENT_DP=900`），W2 在内容宽 ≥约 820 dp 时把「KPI 四瓦片 + 7 日图」放左列、「月历 + 最近记录」放右列（或把默认 `WindowContainerSize(720,820)` 调到 860×820 并设对应断点），让月历首屏完整；② 给 W2 `LazyColumn` 底部加与 W1 同款 24 dp 渐变淡出（把 `ScrollBottomFade` 从 `FocusDesk.kt:837-849` 提为共享组件）；③ `CalendarCell` 用 `LocalDate` 比较把 `cell` 日期晚于 today 的格渲染为无填充/虚线边（`StatsCharts.kt:151-201`），图例补「灰格为未来日期」；④ 顺手把 `CaptionSize` 在 W2 图表/日历的用途升到 14–15 sp 或新增 `CaptionStrongSize=14.sp`，并让 spatial-lint 能识别令牌常量（或在 lint kotlin 分析器加令牌映射）。
API/组件：`BoxWithConstraints`、`LazyColumn`、`RoundedCornerShape`/`border`、`Modifier.verticalScroll` 同款渐变；窗口尺寸声明 `WindowContainerSize`（`Main.kt:65`）。
仓库依据：双列断点、淡出、月历数据 `MonthCell`/`CalendarMonth` 与 `today` 都已在仓内，纯 UI 重组 + 样式分支，无状态变更。

**U5. 把「敲一下木鱼」放进 Augment 胶囊，形成不转移视线的空间快捷敲击（强化任务核心场景与长时使用）。**
做法：在现有 Augment `Row`（`FocusDesk.kt:246-286`）的语言按钮旁加一个 60 dp 命中的 `IconButton`/`FocusSquareButton`，图标用自绘 `BrandWoodfishMark`（定义于 `ui/FocusIcons.kt:47`，默认 34 dp；顶栏 `FocusDesk.kt:727` 以 `size = 38.dp` 使用）或新增小木鱼 Canvas，`onClick = { haptics.fishTap(state.settings.hapticsEnabled); controller.tapWoodfish() }`，加 `semantics { contentDescription = copy.fishTapDesc(state.stats.todayFishTaps) }`。由于回弹/光环动画挂在 W1 的 `WoodfishPad` 上、由全局 `state.fishTapSeq` 驱动（`WoodfishPad.kt:134`），从胶囊触发同样会让 W1 木鱼播放五反馈，输入表面与动画表面已解耦。
API/组件：`com.pico.spatial.ui.foundation.window.Augment`（本仓已用且内含可交互 `Button`，路演 Runbook 已演示胶囊语言按钮，`docs/ROADSHOW.md:29`）、PICO `IconButton`、`Modifier.focusHitTarget()`。
仓库依据：Augment 内放交互按钮是本仓既有模式而非新 API 冒险；`tapWoodfish` 单一入口保证计数/音效/触觉一致；成本约一个按钮 + 一个 i18n 键。若团队更想做「声音来自木鱼位置」的空间音频，则可改为接线已存在但未用的 `SpatialAudioCuePlayer` + `AudioResource`/ECS 音频实体（`spatial/SpatialAudioCuePlayer.kt:32-51`），但那需要真机空间音频验证，成本高于本项，建议列二期。

## 五、提交/路演前建议的最小验证闭环（只读评审无法替代）

1. 由使用者本人在 Space Pro 上按 `docs/SPEC.md:327` 与 `docs/SOAK_CHECKLIST.md` §2 跑三通道矩阵，重点回填本报告所有【待核】项：宽栏 216 dp 木鱼的注视命中率与捏合成功率、`K`/聚焦 Space 的按键链（问题 8）、裸手与左手触觉（问题 7）、W1+W2+Subwindow 同屏几何（问题 11）、13 sp 文字在 1.5–2 m 的可读性（问题 12）。
2. 先让 `node tools/spatial-lint/cli.mjs <repo> --strict` 退出码为 0（处理 CE-010/CE-011 或在 Subwindow 补 `onDismissRequest`/在 scrim 用带 Role 的语义节点），并把 `testDebugUnitTest` 与 spatial-lint 纳入 `.github/workflows/ci.yml`；统一 README/ROADSHOW 的测试类与用例计数后再锁定提交 SHA。【核对补记：README/ROADSHOW 计数已由提交 `1306b93` 统一为 18 类/125 例；CI 接入 `testDebugUnitTest`/spatial-lint 与 lint 转绿仍待办。】
3. 重新生成与 head 一致的 `real-desk-fish-controls-zh.png`（或在 README 注明该帧来自旧布局、控件现位于设置），避免物料与代码路径不一致（问题 4）。
4. 本报告所有评分与问题均可按给出的仓库相对路径 + 行号复核；截图结论对应 `store/screens/real-*.png` 12 张 JVM 渲染帧，不代表真机表现。

（完）
