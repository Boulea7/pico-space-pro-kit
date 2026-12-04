# 空间课件 SlideSpace — 决赛 3 分钟路演套件（技术与生态线）

> 用途：PICO Space Program 决赛路演（3 分钟、现场真机演示）。本套件是
> `/Users/ln/Developer/Personal/slidespace-xr/docs/ROADSHOW.md`（产品功能线
> 10 节拍故事板）的**技术与生态变体**：叙事主线为「**技术与生态驱动：
> PICO Space Pro 独有能力 + 开源生态**」，脚本切得更紧、证据更硬、兜底更细。
> 两份套件事实口径完全一致，可按现场评委构成混用。
>
> 事实基准（全部可核对，核对日期 2026-12-05）：
> - 作品仓库：`/Users/ln/Developer/Personal/slidespace-xr`
>   （公开地址 https://github.com/Boulea7/slidespace-xr ，MIT，
>   Copyright (c) 2026 Boulea7），HEAD `44d16e2e2021d3f06d8cb3d0fc725fbdf9283811`
> - 核心依据：`README.md`、`docs/ROADSHOW.md`、`docs/SPEC.md`、
>   `docs/KEY_MAPPING.md`、`docs/SOAK_CHECKLIST.md`、`vibelab.yaml`、`store/` 物料。
> - 目标设备：PICO Space Pro（B3110 / Qualcomm SM8850P / PICO OS 6 / Android 16），
>   PICO Spatial SDK BOM 6.3.4（Spatial Compose，`use_experimental_api=1`）。
> - 合规红线：全文不使用任何第三方 IP 名称（虚构作品、影视、游戏角色与地名等）；
>   不把 JVM Roborazzi 渲染帧称为真机截图；不声称 PPTX 已支持；不把未执行的
>   真机 soak 数据说成已完成。
>
> 路径约定：下文 `$SS` = `/Users/ln/Developer/Personal/slidespace-xr`；
> 本套件所在仓为 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude`
> （工作分支 `claude/takeover-board`）。幻灯片配图一律从 `$SS/store/` 取原图。

---

## 0. 叙事策略：为什么这条线能拿分

评分权重：创新 25 / 视觉 15 / 交互 15 / 功能 25 / 完成度 10 / 路演 10；
准入门槛是连续 30 分钟无崩溃、卡死、数据丢失。产品功能线容易讲成「功能清单」，
技术与生态线把 3 分钟组织成一个论证链：

1. **平台独有性（打创新 25 + 交互 15）**：SlideSpace 不是「把 PDF 投屏到 VR」，
   而是把 PICO Space Pro 的空间能力用到产品深处——三个真实空间表面
   （Planar 观众窗 `MainPlanarWindow` 1280×720dp、`WindowContainer("presenter")`
   演讲者窗 1000×760dp、`Subwindow(Placement.Right)` 380dp 设置子窗）、
   系统注视捏合输入链（零运行时权限）、手柄射线的 `LayoutCoordinates` 逆映射、
   PICO 空间触觉桥、R1001 三层图标契约、arm64-v8a / 16 KB 对齐。
2. **架构可信度（打功能 25 + 完成度 10）**：四个输入通道汇入同一个封闭
   `SlideIntent` + 纯 Kotlin `reduce` 状态机；三个窗口 collect 同一 `StateFlow`；
   271 个 JVM 测试 / 51 个测试类、45 分钟双种子确定性浸泡、56 张真实 Compose
   帧像素门、spatial-lint 148 文件 0/0、CI 四门 Gradle 任务。
3. **开源生态（打创新 25 + 路演 10，并回应可持续性质疑）**：MIT 公开仓库与 CI；
   `spatial-lint`、Vibe Lab 检查器、Pillow 资产管线、IP/泄漏/许可门禁全部开源；
   与同一作者十余个原创空间应用共享工程底座；与现有办公生态（PowerPoint /
   WPS / Keynote 导出 PDF、系统 SAF、系统分享）互操作，中英双语。
4. **诚实边界本身是路演分**：主动说明「商店帧是真实 Compose 树的 JVM 渲染、
   非设备截图」「真机 30 分钟 R1–R6 soak 清单已备好、由机主执行归档」，
   并用三级兜底保证现场永不冷场（第 3 节）。

现场角色建议：**演讲者**（佩戴 Space Pro、操作蓝牙键盘、口播）+ **场控**
（Mac 上切换大屏信号源与 8 页幻灯片、维护投屏链路、必要时切兜底视频/帧）。
单人作战时，赛前把幻灯片设为手动翻页并把所有兜底物料放在一个离线目录，
键盘操作全部提前编排成肌肉记忆。

---

## 1. 逐秒脚本（0:00–3:00，讲稿 + 同步画面/操作）

### 1.1 大屏信号约定

- **`[S]` 幻灯片**：第 2 节的 8 页 deck（16:9，建议从 `$SS/store/` 原图排版导出）。
- **`[C]` 真机投屏**：Space Pro → Mac 的实时空间画面（链路见 §3.1，首选 USB +
  scrcpy / `tools/spatial-cast`）。彩排必须确认投屏能看到 W1/W2 多窗布局；
  若投屏只出单窗，W2 节拍由场控切 `[F]` 帧补位。
- **`[F]` 离线真实帧/视频**：`$SS/store/screens/real-*.png` 与彩排录制的
  3 分钟真机走查视频（§3.5）。所有 `[F]` 都是真实 Compose 内层树渲染帧或
  真机录制，口播不得说成「实时画面」。

### 1.2 时间码脚本表（总时长 180 秒，讲稿合计约 790 字，按 4.5–5 字/秒 +
操作留白校准；数字与路径放慢，操作段允许无台词）

| 时间码 | 时长 | 同步画面 / 操作（秒级 cue） | 逐字讲稿（提词用） | 技术/生态锚点（备查，不念） |
| --- | --- | --- | --- | --- |
| 0:00–0:03 | 3s | `[S]` 场控切到 Slide 1（`poster-2560x1440.jpg` 全屏）。演讲者戴机站定，蓝牙键盘在手边；头显内赛前已停在 W1 首页书架态。场控确认大屏信号与音量。 | （0:02 开口）「各位评委好。」 | Slide 1 配图 `$SS/store/poster-2560x1440.jpg` |
| 0:03–0:18 | 15s | `[S]` Slide 1 保持：海报左侧「空间课件 双窗开讲」与三枚能力胶囊（PDF/SAF·SHA-256；W1+W2·备注计时；三色激光·聚光·中英双语·零权限）。 | 「我带来的是 SlideSpace 空间课件——为 PICO Space Pro 原生打造的双窗课件播放器：完全离线、零权限、MIT 开源。三分钟，两条主线：Space Pro 的独有空间能力，和它背后的开源生态。」 | 包名 `io.github.boulea7.slidespace`；`vibelab.yaml`；MIT LICENSE；HEAD `44d16e2` |
| 0:18–0:20 | 2s | 场控把大屏从 `[S]` 切到 `[C]` 真机投屏；画面出现头显 W1 首页（书架态）。 | （停顿，让画面被看清） | 投屏链路 §3.1；W1 首页同态帧 `real-audience-home-library-zh.png` |
| 0:20–0:24 | 4s | 演讲者按 `Tab` 把焦点移到「打开原创样片《10 分钟学会空间课件》」卡（大屏可见焦点框 ≥60dp 目标）。 | 「先看架构。」 | 样片为代码生成的 11 页中英双语确定性 PDF，`SampleDeckContentTest` 锁页数与内容哈希 |
| 0:24–0:27 | 3s | 按 `Enter` 打开样片；W1 纯白 16:9 画布出现第 1/11 页，无黑边。 | 「它有三个真实空间表面。」 | W1 = Manifest `MainPlanarWindow`，Planar，默认 1280×720dp；`SPEC.md` §3 |
| 0:27–0:31 | 4s | 连按 `→` 两次：页码 1→2→3，页面位图即时切换。 | 「W1 观众窗，1280×720dp 纯白画布；」 | 页位图 48 MiB 字节有界 LRU；竖版渲染宽封顶 1440px |
| 0:31–0:35 | 4s | 按 `P`：W2 演讲者窗在空间中展开（1000×760dp），当前页与 W1 同为第 3 页。若投屏看不到 W2，场控此刻切 `[F] real-window-presenter-zh.png`。 | 「W2 演讲者窗，1000×760dp，放当前页、下一页、备注、计时和缩略图；」 | `WindowContainer("presenter")`；三表面 collect 同一进程级 `SlideController` 的 `StateFlow` |
| 0:35–0:42 | 7s | 演讲者视线/手势示意 W2 各区域；大屏 `[C]` 保持（或 `[S]` Slide 2 三窗架构图）。 | 「还有 380dp 设置子窗。三个窗口共享同一个 Kotlin 状态流，操作全部走封闭意图加纯 reduce——我翻页，两个窗口的页码永远一致。」 | 单一 `SlideIntent` 封闭集合 + 纯 `reduce`；`DomainPurityTest` 禁 `domain/` 依赖 Android；`SlideControllerTest` 30 例 |
| 0:42–0:44 | 2s | 场控切 `[S]` Slide 3（四通道 + 零权限）。 | 「翻页有四条等价通道：」 | Slide 3 配图 `detail-1.jpg` / `real-leaf-uikit-zh.png` |
| 0:44–0:50 | 6s | 回到 `[C]`：键盘连按 `→` 五次（页码 3→8）；按 `Home` 回第 1 页；按 `End` 到第 11 页；再 `Home` 回第 1。页码单调。 | 「注视捏合走 PICO 系统空间输入链，零运行时权限；手柄射线加扳机；触屏；以及我手上的蓝牙键盘。」 | 四通道分发同一 `SlideIntent`；`SlideKeyRouterTest` 15 例、19 条冻结路由；`PointerMathTest` 11 例 |
| 0:50–0:56 | 6s | （彩排已验手柄时）拿起手柄，射线点 W1 右侧 12% 翻页热区扣扳机翻一页；未彩排则跳过，保持键盘。 | 「四条路分发同一个状态机，所有可点目标不小于 60dp。」 | 手柄逆映射 `ControllerRayMapping`（`LayoutCoordinates.localPositionOf` + inset 补偿），`ControllerRayMappingTest` 4 例 |
| 0:56–1:06 | 10s | 大屏切 `[S]` Slide 3 零权限要点；演讲者可举起 Mac 上的 `PRIVACY.md`/仓库 Manifest 页面（或场控切 `[F] real-legal-privacy-zh.png`）。 | 「再看隐私：Manifest 零权限、无 INTERNET、无账号无统计 SDK——飞行模式下，导入、放映、备注、书签全部照常。PDF 经系统文件选择器或分享获得一次性访问，导入即按 SHA-256 复制进私有目录去重。」 | `ManifestContractTest` 源码锁零权限；`DeckImporterTest` 9 例；`PRIVACY.md` 中英；仅 `uses-feature vr.headtracking required=false` |
| 1:06–1:08 | 2s | 场控切 `[S]` Slide 4（激光聚光，`detail-4.jpg`）。 | 「空间注意力工具，是为这块画布重做的。」 | Slide 4 配色与像素门脚注直接来自 `detail-4.jpg` |
| 1:08–1:16 | 8s | 回 `[C]`：按住 `L` 不放，连按 `→` 三次、`↑` 两次、`←` 一次——青色激光点在画布上移动（步长 0.02）；松开 `L`，光点保留并在 3 秒内淡出。 | 「按住 L 加方向键移动激光，坐标归一化、步长精确到 0.02；三色锁定为品牌青、暖红、琥珀，12dp 柔光晕加 2dp 实芯，松手三秒淡出。」 | 色值 `#12B5AC`/`#D24B5E`/`#B97E1F`；`LaserCanvasScreenshotTest` 5 位置×3 色共 15 帧精确颜色断言 |
| 1:16–1:22 | 6s | （手柄已彩排）按住扳机拖动展示激光；或场控切 `[F]` 三连帧 `real-laser-center-cyan.png` / `-red.png` / `-amber.png`。 | 「聚光半径是画布宽的 8% 到 25%，圈外用浅白玻璃 EvenOdd 挖空压暗——绝不用黑纱、没有黑边。」 | `SpotlightCanvasScreenshotTest` ρ=0.14/0.25；全帧近黑像素 <1% 门；默认 14% |
| 1:22–1:36 | 14s | 大屏保持 Slide 4；演讲者在头显中可按 `O` 切换工具示意；场控在 1:28 切 `[F] real-spotlight-r014.png` 停留 4 秒再回 `[S]`。 | 「手柄射线经坐标逆映射落到画布，纯数学内核有 11 个单测；翻页、激光锁定、超时、导入完成有四档触觉，平台不支持就静默降级。三色 15 个角点帧，全部过像素断言。」 | 触觉 cue 32/220/12ms 等四档，`SlideSpatialHapticsTest` 5 例，不用 `Vibrator`、不申请权限；`SPEC.md` §4 |
| 1:36–1:38 | 2s | 场控切 `[C]`；W2 应在前台（若已关，按 `P` 重开）。 | 「回到演讲者窗。」 | W2 状态独立于开关，`presenterOpen=false` 不杀控制器 |
| 1:38–1:48 | 10s | `Tab` 进备注编辑器，输入一行：「路演三分钟：架构、能力、生态。」按 `Ctrl/Cmd+S`，备注卡出现「已保存 · 时间」。 | 「备注是中英多行编辑器，停笔 500 毫秒防抖写入原子 JSON，Ctrl+S 立即保存，onStop 强制 flush，还有 .bak 备份——force-stop 也不丢。」 | `NotesStoreTest` 7 例、`JsonAtomicStoreTest`；tmp+fsync+rename；`.corrupt-<epoch>` 隔离；`real-notes-saved-zh.png` |
| 1:48–1:52 | 4s | 焦点移到计时卡：按 `T` 暂停（数字冻结），再按 `T` 继续；指目标 60s。 | 「单页计时 30 到 300 秒可调，超时变红、显示超时秒数，还给触觉节拍。」 | `DwellTimerTest` 7 例；超时帧 `real-leaf-timer-overtime-zh.png` |
| 1:52–1:56 | 4s | 按 `K`：W2 标题栏书签按钮变为 BrandInk 实底白 glyph（当前页已在赛前预置书签的页上则展示选中态）。 | 「按 K 给当前页加书签。」 | `SlideKeyRouterTest.kKeyTogglesBookmarkRoute`；第 19 条路由；文本焦点时 K 归编辑器 |
| 1:56–2:04 | 8s | `Tab` 到书签列表按钮 `Enter`：380dp 玻璃面板列出赛前预置的第 2/5/8 页三行（计数角标 3）；`Tab` 到一行 `Enter` → W1 跳到该页并关面板；按 `Esc` 验证只关面板/返回链。 | 「书签面板里可以跳页、删除，缩略图上有品牌墨圆角标；Esc 先关面板。每次改动原子落盘，当前页码不会被面板操作带走。」 | `BookmarkPanelScreenshotTest`（`real-leaf-bookmark-panel-zh.png` 840×1120）；`real-window-presenter-bookmarks-zh.png` 2000×1520；`ToggleBookmarkAt` 越界忽略 |
| 2:04–2:06 | 2s | 回到 W1 画布（`Esc`/点击）；场控切 `[S]` Slide 6（白纱/书架/删除）。 | 「还有三个为真实演讲现场做的空间管理。」 | Slide 6 配图为 S10/S11/S13 像素门帧 |
| 2:06–2:12 | 6s | 按 `B`：全屏纯白纱，底层文字洗到不可读；白纱中连按 `→` 两次，页码仍单调前进；再按 `B` 恢复。（赛前已确认首次风险卡并持久化，故不弹卡；风险卡作为 Q&A 亮点。） | 「按 B 开白纱：纯白玻璃而不是黑幕，遮罩层不接收事件，遮屏中照样翻页。」 | `BlankVeil.kt` 根节点无 clickable/pointerInput；`flipWhileVeilActiveStillAdvancesAndRenders`；`real-window-audience-veil-zh.png` |
| 2:12–2:17 | 5s | （手柄已彩排）射线点 W1 顶栏左上角原创 Home 按钮 → 回到「选择最近的课件继续」书架；若手柄不稳，场控切 `[F] real-audience-home-library-zh.png`（2560×1440 三行书架）。 | 「顶栏 Home 回到最近课件书架，后台课件会话、页码、书签和渲染器全部保留；首页翻页键被门控，不会偷翻后台课件。」 | `GoHome` 纯 reduce 只置 phase=HOME；`deckActive` 门控四路由；`goHomeReturnsToHomePhaseButKeepsDeckSession` |
| 2:17–2:22 | 5s | 书架上指真机真实行（赛前至少导入样片 + 2 份自有 PDF；口播只说真实页数与相对时间）；`Tab` 到一行 `Enter` 重开；行尾 Trash 可展示确认卡后按 `Esc`/「取消」（现场不真删）。 | 「删除走统一二次确认，课件名出现两次，只删应用私有副本，设备原文件不动。」 | `RecentDeckShelf.kt`；`RelativeTimeFormatTest` 6 例；`real-audience-delete-deck-confirm-zh.png`；`ConfirmCardScreenshotTest` |
| 2:22–2:24 | 2s | 场控切 `[S]` Slide 7（工程证据）；演讲者停止操作，面向评委。 | 「这些能力不是演示原型。」 | Slide 7 证据清单见 §2 第 7 页 |
| 2:24–2:40 | 16s | `[S]` Slide 7 保持：271/51、45min 双种子、56 帧像素门、lint 148/0/0、CI 四门、24.6MiB/16KB/R1001。场控可在 2:30 切 5 秒 Mac 终端证据（赛前预存的测试摘要或现场跑 `check_assets.py` 的台账输出），再切回 Slide 7。 | 「271 个 JVM 测试、51 个测试类全绿；45 分钟双种子确定性浸泡，双跑动作日志哈希一致；56 张真实 Compose 帧过尺寸、方差和近黑像素门；spatial-lint 148 个文件零错误，CI 四门任务全过。Release 包约 24.6 MiB，arm64-v8a、16KB 对齐，R1001 三层图标过官方校验。」 | `README.md` 第四节；`SPEC.md` §8；`SoakSimulationTest`（2700 tick/种子 `20261204L`）；`.github/workflows/ci.yml`；`tools/check_assets.py`（台账 22/22） |
| 2:40–2:42 | 2s | 场控切 `[S]` Slide 8（开源生态 + 收尾，含仓库地址与二维码位）。 | 「最后是生态。」 | Slide 8 配图 `real-legal-privacy-zh.png` / `square-poster-1024.jpg` |
| 2:42–2:52 | 10s | `[S]` Slide 8：MIT 仓库、CI、开源工具链、矩阵复用、办公互操作、双语。 | 「项目以 MIT 开源在 GitHub：仓库、CI、空间 lint、Vibe Lab 检查器和素材管线全部公开，并与同一作者十余个原创空间应用共享工程底座。老师把课件从 PowerPoint、WPS、Keynote 导出 PDF 就能用，中英双语，欢迎 Issue 和 PR。」 | `THIRD_PARTY_NOTICES.md`；`ASSET_CREDITS.md`；`tools/spatial-lint/`、`tools/vibelab_check.py`、`tools/make_store_assets.py`；矩阵规格见本仓 `docs/clones/*-SPEC.md` |
| 2:52–3:00 | 8s | Slide 8 末页定格（仓库地址 + 二维码 + 「谢谢评委」）；演讲者站直、点头；场控保持画面不切。 | 「真机 30 分钟浸泡协议已经备好，我会在 Space Pro 上执行并归档。SlideSpace——空间课件，双窗开讲。谢谢评委！」 | 诚实边界见 `docs/SOAK_CHECKLIST.md` 与 `docs/soak-slidespace-template.md`；二维码赛前生成 `docs/roadshow/assets/repo-qr.png` |

### 1.3 提词连读版（打印成 A5 手卡，按时间码标记；括号内为动作提示）

> **0:03** 各位评委好。我带来的是 SlideSpace 空间课件——为 PICO Space Pro 原生打造的双窗课件播放器：完全离线、零权限、MIT 开源。三分钟，两条主线：Space Pro 的独有空间能力，和它背后的开源生态。
>
> **0:18**（切投屏，Tab+Enter 开样片）先看架构。它有三个真实空间表面。W1 观众窗，1280×720dp 纯白画布；W2 演讲者窗，1000×760dp，放当前页、下一页、备注、计时和缩略图；还有 380dp 设置子窗。三个窗口共享同一个 Kotlin 状态流，操作全部走封闭意图加纯 reduce——我翻页，两个窗口的页码永远一致。
>
> **0:42**（键盘连翻 Home/End）翻页有四条等价通道：注视捏合走 PICO 系统空间输入链，零运行时权限；手柄射线加扳机；触屏；以及我手上的蓝牙键盘。四条路分发同一个状态机，所有可点目标不小于 60dp。（切 Slide 3）再看隐私：Manifest 零权限、无 INTERNET、无账号无统计 SDK——飞行模式下，导入、放映、备注、书签全部照常。PDF 经系统文件选择器或分享获得一次性访问，导入即按 SHA-256 复制进私有目录去重。
>
> **1:06**（L+方向键移动激光）空间注意力工具是为这块画布重做的。按住 L 加方向键移动激光，坐标归一化、步长精确到 0.02；三色锁定为品牌青、暖红、琥珀，12dp 柔光晕加 2dp 实芯，松手三秒淡出。聚光半径是画布宽的 8% 到 25%，圈外用浅白玻璃 EvenOdd 挖空压暗——绝不用黑纱、没有黑边。手柄射线经坐标逆映射落到画布，纯数学内核有 11 个单测；翻页、激光锁定、超时、导入完成有四档触觉，平台不支持就静默降级。三色 15 个角点帧，全部过像素断言。
>
> **1:36**（P 开 W2，输入备注，Ctrl+S；T；K；书签面板跳页）回到演讲者窗。备注是中英多行编辑器，停笔 500 毫秒防抖写入原子 JSON，Ctrl+S 立即保存，onStop 强制 flush，还有 .bak 备份——force-stop 也不丢。单页计时 30 到 300 秒可调，超时变红、显示超时秒数，还给触觉节拍。按 K 给当前页加书签，面板里可以跳页、删除，缩略图上有品牌墨圆角标；Esc 先关面板。每次改动原子落盘，当前页码不会被面板操作带走。
>
> **2:04**（B 白纱+遮屏翻页；B 恢复；Home 书架；确认卡取消）还有三个为真实演讲现场做的空间管理。按 B 开白纱：纯白玻璃而不是黑幕，遮罩层不接收事件，遮屏中照样翻页。顶栏 Home 回到最近课件书架，后台课件会话、页码、书签和渲染器全部保留；首页翻页键被门控，不会偷翻后台课件。删除走统一二次确认，课件名出现两次，只删应用私有副本，设备原文件不动。
>
> **2:22**（切 Slide 7）这些能力不是演示原型。271 个 JVM 测试、51 个测试类全绿；45 分钟双种子确定性浸泡，双跑动作日志哈希一致；56 张真实 Compose 帧过尺寸、方差和近黑像素门；spatial-lint 148 个文件零错误，CI 四门任务全过。Release 包约 24.6 MiB，arm64-v8a、16KB 对齐，R1001 三层图标过官方校验。
>
> **2:40**（切 Slide 8）最后是生态。项目以 MIT 开源在 GitHub：仓库、CI、空间 lint、Vibe Lab 检查器和素材管线全部公开，并与同一作者十余个原创空间应用共享工程底座。老师把课件从 PowerPoint、WPS、Keynote 导出 PDF 就能用，中英双语，欢迎 Issue 和 PR。
>
> **2:52** 真机 30 分钟浸泡协议已经备好，我会在 Space Pro 上执行并归档。SlideSpace——空间课件，双窗开讲。谢谢评委！

**节奏校准**：彩排用秒表跑满 3 遍；若超时，按以下顺序砍操作（台词不砍证据数字）：
① 1:56–2:04 书签面板跳页/删除改为只开面板展示三行；② 2:12–2:17 Home 点击改为直接切书架帧 `[F]`；
③ 2:30 终端证据切窗取消，只留 Slide 7；④ 0:50–0:56 手柄翻页取消。砍完应稳定在 2:55–2:59。

---

## 2. 幻灯片大纲（8 页，每页标题 / 要点 / 配图来源路径）

> 制作规格：16:9，建议 2560×1440 导出；主色令牌取自产品：品牌深青墨
> `#0B534D`、激光青 `#12B5AC`、Paper1 `#F8FCFC`、暖红 `#D24B5E`、琥珀
> `#B97E1F`；字体用系统无衬线（营销脚本仅作者机调用系统字体，不入库、不打包）。
> 所有配图均为自有原创资产或真实 Compose 渲染帧，无第三方美术/图标/字体。
> 每页标注对应脚本时间码。

### Slide 1 — 封面：为 PICO Space Pro 原生打造的开源双窗课件系统（0:00–0:18）

- 标题：**空间课件 SlideSpace**
- 副标题：Spatial dual-window PDF lecturer · 纯白液态玻璃双窗 · 完全离线 · 零权限 · MIT 开源
- 要点（三枚胶囊，直接用海报已有文案）：
  - PDF/SAF 导入 · SHA-256 哈希去重 · 私有库
  - W1 观众窗 1280×720dp + W2 演讲者窗 1000×760dp · 备注/计时/书签
  - 三色激光 · 聚光半径 8–25% · 中英双语 · 零权限
  - 页脚：`github.com/Boulea7/slidespace-xr` · PICO Space Program 决赛路演
- 配图来源（绝对路径）：
  - 主视觉整图：`/Users/ln/Developer/Personal/slidespace-xr/store/poster-2560x1440.jpg`（2560×1440，含双窗合成、三胶囊、仓库地址）
  - 角标图标：`/Users/ln/Developer/Personal/slidespace-xr/store/icon-1024.png`（1024×1024，R1001 三层图标正本）

### Slide 2 — 架构：一个状态流，驱动三个空间表面（0:18–0:42）

- 标题：**三个空间表面，同一状态流**
- 要点：
  - 教学痛点：传统讲法一只手翻页、一只手在投影与讲稿间切换；SlideSpace 把「给全场看的」与「只给演讲者看的」分成两个空间窗口。
  - W1 观众窗：Manifest `pico.spatial.windowcontainer.id=MainPlanarWindow`，`style=1` Planar，默认 1280×720dp，纯白 16:9 无黑边。
  - W2 演讲者窗：`WindowContainer("presenter")`，1000×760dp，当前页大图 / 下一页预览 / 多行备注 / dwell 计时 / 缩略图条同次重组。
  - 设置子窗：原生 `Subwindow(Placement.Right)`，380dp；另有 380dp 法律页。
  - 工程内核：进程级单 `StateFlow<SlideState>` + 封闭 `SlideIntent` + 纯 `reduce`；关 W2 只置 `presenterOpen=false`，控制器、PDF 渲染器、位图缓存与 W1 全部存活。
- 配图来源：
  - 海报中部「三个空间表面协同」架构合成区：`/Users/ln/Developer/Personal/slidespace-xr/store/poster-2560x1440.jpg`
  - W1 真机同构帧：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-window-audience-zh.png`（2560×1440，左上角含 S13 Home 按钮）
  - W2 帧：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-window-presenter-zh.png`（2000×1520）
  - 翻页详情合成：`/Users/ln/Developer/Personal/slidespace-xr/store/detail-2.jpg`（2560×1440）

### Slide 3 — PICO 独有能力①：四通道等价输入 + 零权限全离线（0:42–1:06）

- 标题：**四条输入通道，一个状态机；零权限，全离线**
- 要点：
  - 注视+捏合：走 PICO 系统空间输入链，注视高亮 ≥60dp 目标后捏合；**不声明 hand/eye tracking 特性、无运行时权限**。
  - 手柄：射线指向控件 + 扳机；画布左右 12% 热区翻页、摇杆翻页；激光/聚光按住扳机拖动；分级触觉。
  - 触屏指针；物理键盘（完整 19 条冻结路由，见 `docs/KEY_MAPPING.md`）。
  - 等价性是架构承诺：四通道都产生同一 `SlideIntent`；每个 gaze/pinch 动作都有键盘/手柄兜底。
  - 隐私：Manifest 零 `<uses-permission>`、无 `INTERNET`（`ManifestContractTest` 源码锁定）；`allowBackup=false`；无账号/统计/广告/崩溃 SDK；SAF 与 VIEW/SEND 仅 `application/pdf`，导入即复制到 `filesDir/slidespace/decks/<sha256>.pdf`，之后不再访问原 URI。
- 配图来源：
  - 首页书架 + 「零权限·全离线」说明卡（图内自带诚实徽章「真实 Compose JVM 渲染 · 非设备截图」）：`/Users/ln/Developer/Personal/slidespace-xr/store/detail-1.jpg`
  - 组件/控件帧：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-leaf-uikit-zh.png`
  - W1 外壳帧：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/shell-audience-zh.png`
  - 键位表（排版成小表，非图片）：`/Users/ln/Developer/Personal/slidespace-xr/docs/KEY_MAPPING.md`

### Slide 4 — PICO 独有能力②：空间注意力工具的数学与像素工程（1:06–1:36）

- 标题：**激光与聚光：把注意力带到一页**
- 要点：
  - 三色激光：品牌青 `#12B5AC`（默认）、暖红 `#D24B5E`、琥珀 `#B97E1F`；12dp 柔光晕 + 2dp 实芯；瞄准 40% 强度、按住全亮；释放后 3000ms 线性淡出；系统「减少动效」时静止。
  - 聚光灯：半径 = 画布宽 8%–25%（默认 14%，步长 1%）；EvenOdd 路径挖空，圈外叠 `#F4F6FA` 系浅白玻璃压暗、圈内全亮 + 1dp 光环；**全帧无纯黑通道**（近黑像素门 <1%）。
  - 空间定位：手柄射线经 `LayoutCoordinates.localPositionOf` 逆映射为画布归一化坐标（含 inset 补偿）；纯 Kotlin `PointerMath` 覆盖四角/中心/越界/null 射线。
  - 触觉四档 cue（翻页 32/220/12ms、激光锁定 40/180/18ms、超时 60/120/24ms、导入完成 32/220/14ms），设置可关、平台异常静默 no-op。
  - 验证：15 帧激光角点×三色精确颜色断言 + 聚光 ρ=0.14/0.25 像素门。
- 配图来源：
  - 详情页合成（色值/半径/像素门脚注齐全）：`/Users/ln/Developer/Personal/slidespace-xr/store/detail-4.jpg`
  - 三色中心帧：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-laser-center-cyan.png`、`real-laser-center-red.png`、`real-laser-center-amber.png`
  - 聚光帧：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-spotlight-r014.png`、`real-spotlight-r025.png`
  - 角点帧可选：`real-laser-topleft-cyan.png` 等 12 张（`store/screens/real-laser-*.png` 共 15 张）

### Slide 5 — 演讲者工作台：备注、计时、书签（1:36–2:04）

- 标题：**W2 演讲者窗：备注、计时与书签，同次重组**
- 要点：
  - 备注：中英多行；停笔 500ms 防抖写原子 JSON（临时文件 + fsync + rename）；`Ctrl/Cmd+S` 立即存；`onStop` 强制 flush；`.bak` 备份、主备双坏隔离为 `.corrupt-<epoch>` 并空数据启动不崩。
  - 计时：单页目标 30–300s；暂停/重置；超时数字转 `OvertimeRed`、显示「已超时 N 秒」+ 触觉；逐页停留统计落盘。
  - 书签 S11：`K` 或 W2 标题栏按钮切当前页；380dp `BookmarkPanel` 按页序列出、整行 ≥60dp 跳转、行尾独立删除与双语无障碍描述；书签计数角标；缩略图 20dp BrandInk 圆底 + 12dp 白书签角标；`Esc` 先关面板。
  - 缩略图条焦点链支持 Tab/方向/Enter；当前页 rim + 页码双标记。
- 配图来源：
  - W2 详情合成（含备注样例「开场先用 30 秒说明今天的三个问题……」、计时 00:42/目标 60s、第 2/5 页书签角标、计数 3）：`/Users/ln/Developer/Personal/slidespace-xr/store/detail-3.jpg`
  - 书签面板窗口帧：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-window-presenter-bookmarks-zh.png`（2000×1520）
  - 书签面板 leaf：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-leaf-bookmark-panel-zh.png`（840×1120；英文版 `real-leaf-bookmark-panel-en.png`）
  - 超时帧：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-leaf-timer-overtime-zh.png`
  - 已保存备注帧：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-notes-saved-zh.png`
  - 缩略条角标：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-thumb-strip-zh.png`

### Slide 6 — 现场韧性：白纱遮屏、最近书架、删除确认（2:04–2:22）

- 标题：**为真实演讲现场做的空间管理**
- 要点：
  - S10 白纱（`B`）：`#D1FFFFFF` 纯白纱 + 左上软渐变 + 1dp `EdgeLight` 圆角边框；覆盖层根节点无 `clickable`/`pointerInput`，事件穿透，左右 12% 翻页热区照常工作（有控制器测试锁定「遮屏中翻页仍前进」）；首次强光风险卡确认后持久化（`veilRiskAcknowledged`，schemaVersion 仍 1，旧配置向前兼容）。
  - S13 最近书架：`GoHome` 纯 reduce 只切 `Phase.HOME`，保留 deck 会话/当前页/书签/渲染器；`RecentDeckShelf` 全宽玻璃行 ≥60dp、56dp 类型 tile、页数 + 纯 JVM 相对时间（刚刚/分钟/小时/天/日期，6 例固定时钟测试）；行尾 Trash 与整行打开独立。
  - 删除确认宿主：`DeleteDeck` → 全局 `ConfirmCard`（宽 0.55f，BrandInk 10% 冷压 scrim 非黑，课件名出现两次）；`Esc` 经确认优先链取消；只删 `filesDir/slidespace/` 内副本与索引，原始文件永不修改。
  - 续播卡「回到第 N 页？」与损坏/加密 PDF 中文引导卡，保证异常路径不崩溃。
- 配图来源：
  - 白纱已确认帧：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-window-audience-veil-zh.png`（2560×1440，提示胶囊 + 白纱按钮选中态）
  - 白纱首次风险卡：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-audience-veil-risk-zh.png`
  - 书架帧：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-audience-home-library-zh.png`（2560×1440；英文版 `real-audience-home-library-en.png`）
  - W1 删除确认：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-audience-delete-deck-confirm-zh.png`
  - leaf 确认卡：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-confirm-delete-deck-zh.png`（1120×920）
  - 续播/错误帧：`real-audience-resume-zh.png`、`real-audience-error-zh.png`（同目录）

### Slide 7 — 完成度证据：测试、浸泡、像素门、CI、包体（2:22–2:40）

- 标题：**不是演示原型：271 个测试与一条可复现的工程流水线**
- 要点（每条都可在仓库复跑）：
  - **271 个 JVM 测试 / 51 个测试类，0 failures**（2026-12-05 S13 增量后实测）：纯 Kotlin 内核、键位路由 15 例、控制器 30 例、存储原子性、SHA-256 导入、缓存预算、i18n parity、Manifest 契约、法律资产。
  - **确定性 45 分钟浸泡**：`SoakSimulationTest` 2700 tick × 双种子，生产控制器 + 真实 stores + 夹具；翻页 ≥240、指针 ≥200、备注 ≥40、书签 ≥20、W2 开关 ≥30、语言切换 ≥9、三次 force-stop 重建、`.bak` 恢复与双坏隔离、48/16 MiB 缓存账本恒不超；双跑动作日志 SHA-256 一致。
  - **视觉像素门**：17 个 Roborazzi/Robolectric 截图测试类；`store/screens/` 56 张 `real-*.png` 全部可解码，逐帧过尺寸/非空方差/近黑 <1% 门；新帧 nearBlack=0。
  - **静态与门禁**：`node tools/spatial-lint/cli.mjs --strict` 148 文件 0 error/0 warning；Python 工具 53 测试（1 跳过）；`check_assets.py` 台账 22/22；`vibelab_check.py` PASS 25 / WARN 1（gitignored `local.properties`）/ FAIL 0；R1001 官方 `make_icon.py --check` FAIL=0 WARN=0（前标留白 15.0%）。
  - **CI**：`.github/workflows/ci.yml`（ubuntu-24.04 + JDK21）跑四门 Gradle 任务（testDebugUnitTest / assembleDebug / assembleRelease / assembleDebugAndroidTest）+ lint + Python + 资产/IP/泄漏/许可门禁 + 占位符扫描。
  - **包体与平台契约**：release 未签名 APK 约 24.6 MiB（<100 MiB 门禁），仅 arm64-v8a，zipalign `-P 16` 通过，唯一 `.so` PT_LOAD `p_align ≥ 0x4000`（16 KB 页对齐）；Kotlin 2.1.20 / AGP 8.13.2 / JDK 21 / compile·target SDK 35 / minSdk 32 / PICO Spatial BOM 6.3.4。
  - **诚实边界**：真机凝视/捏合手感、SAF 提供者行为、复杂 PDF 渲染耗时/内存/热/帧率、30 分钟 R1–R6 真机 soak（0 崩溃/0 ANR 门槛）由机主按 `docs/SOAK_CHECKLIST.md` 执行归档；仓库不含真机报告，不把 JVM 验证说成真机验证。
- 配图来源：
  - 设计令牌/UI 体系帧：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-leaf-tokens.png`
  - R1001 图标：`/Users/ln/Developer/Personal/slidespace-xr/store/icon-1024.png`
  - 赛前彩排生成（建议路径，非现有资产）：终端证据截图 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/evidence-test.png`
    （内容：`./gradlew --offline testDebugUnitTest` 尾部 `BUILD SUCCESSFUL` 与测试计数、`python3 -I tools/check_assets.py` 的 `22/22`、`node tools/spatial-lint/cli.mjs --strict` 的 `0 error / 0 warning`；生成命令见 §3.7）
  - 流水线事实出处（可在 Q&A 时打开）：`/Users/ln/Developer/Personal/slidespace-xr/.github/workflows/ci.yml`、`/Users/ln/Developer/Personal/slidespace-xr/docs/SPEC.md` §8

### Slide 8 — 开源生态与邀请（2:40–3:00）

- 标题：**MIT 开源：一个作品，也是一套空间工程底座**
- 要点：
  - 仓库 `https://github.com/Boulea7/slidespace-xr`：MIT（Copyright (c) 2026 Boulea7），中英双语 README/隐私政策/应用内法律三件套；conventional commits、无尾注；Issues 欢迎反馈，贡献即按 MIT 授权。
  - 开源工具链随仓发布：`tools/spatial-lint`（零依赖 Node 静态分析器，编码官方 CE-001–CE-016 空间 UI 反例与空间 ergonomics/打包规则，strict 扫描 148 文件 0/0）、`tools/vibelab_check.py`（Vibe Lab 清单检查，规则 JSON 化）、`tools/make_app_icons.py` + `tools/make_store_assets.py`（原创 Pillow 资产管线）、`scripts/check-ip-gate.sh` / `zero-leak-audit.sh` / `verify-licenses.sh` 三道门禁。
  - 生态矩阵：同一作者的十余个原创 PICO 空间应用（如云息、专注舱、眼神退退退、灯下回信、空间文件、空间终端、轨迹、词空间等，规格见本仓 `docs/clones/`）复用同一套令牌、触觉桥、截图像素门、资产台账与 CI 门禁；复用的 MIT helper 在 `THIRD_PARTY_NOTICES.md` 保留声明；PICO Spatial SDK 为专有构建依赖、不随仓分发二进制；APK 内无 GPL/AGPL 代码、无第三方美术/字体。
  - 办公生态互操作：输入是老师已有的 PDF（PowerPoint / WPS / Keynote「导出为 PDF」），经 SAF 或系统分享进入；输出是空间里的双窗讲台；中英全量 parity 面向双语课堂。
  - 路线：P1 剩余三项（图片多选/文件夹导入 S02、三步引导 S15、字幕条 S17）整组隐藏、无死键（`C` 路由 `NONE`），排期与同一套测试/soak 门禁；PPTX 原生解析、云同步、在线分享明确不做或仅二期评估。
  - 收尾 CTA：仓库地址 + 二维码 + 「欢迎 Issue / PR / 现场试用」。
- 配图来源：
  - 应用内法律/隐私长帧（MIT/隐私/第三方/仓库行）：`/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-legal-privacy-zh.png`
  - 方形海报（适合二维码旁）：`/Users/ln/Developer/Personal/slidespace-xr/store/square-poster-1024.jpg`（1024×1024）
  - 图标：`/Users/ln/Developer/Personal/slidespace-xr/store/icon-1024.png`
  - 二维码（赛前生成，编码 `https://github.com/Boulea7/slidespace-xr`）：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/repo-qr.png`
  - 生态矩阵证据（文字/规格，非配图）：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/clones/`（11 份 `*-SPEC.md`，另有 `DEPTHRAY_COMPARISON.md`、`RANKING.md`）、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md`

---

## 3. 真机演示步骤与失败兜底（设备没反应时怎么办）

### 3.1 现场投屏链路（让评委看到头显画面）

按可靠性排序，赛前全部试通并准备好切换动作：

1. **首选：USB-C 数据线 + scrcpy（USB ADB，不依赖现场网络）**
   - Mac 上确认 `adb devices` 能看到 Space Pro（开发者模式与 USB 调试由机主赛前开启；本套件不代跑安装）。
   - 启动镜像并同时彩排录制：`scrcpy --no-audio --max-size=1920 --record /Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/rehearsal-3min.mp4`
   - Mac 画面经 HDMI/采集卡或会场投屏器输出到大屏；大屏输入源固定为该 Mac。
2. **空间帧专用链路（能取 `screencap --spatial` 空间帧）**：
   - `swift /Users/ln/Developer/Personal/pico-space-pro-kit-claude/tools/spatial-cast/spatial_cast.swift --size 1280x720 --port 18999`
   - 浏览器开 `http://127.0.0.1:18999/`（MJPEG），健康检查 `/health`；可挂 OBS Browser Source。
   - 或用本仓 CLI：`spacepro cast flv-start`（4K HTTP-FLV，默认 `:3342`，VLC/OBS 可接）、`spacepro cast spatial-shot`（单张空间截图）、`spacepro cast obs-doctor`（链路诊断）、`spacepro cast flv-check`。
3. **PICO 系统原生投屏**到会场显示设备：仅在现场网络/投屏器可控时使用；无线链路不稳定时立即回退 USB。
4. **终极兜底**：Mac 离线图片查看器打开 `$SS/store/` 帧目录 + 彩排视频 + 8 页幻灯片（§3.5）。

> 注意：若演示时开启头显飞行模式以实证离线，必须先确认 **USB ADB 投屏与蓝牙键盘在飞行模式下仍工作**（蓝牙通常可在飞行模式下重新开启）；未验证就不要开飞行模式，改为口播 + Slide 3 的 Manifest 证据。

### 3.2 赛前准备清单

**T-1 日（彩排，不上台）**

- [ ] 在 Space Pro 上按 `$SS/docs/SOAK_CHECKLIST.md` 完成至少一轮 R1–R6（理想是完整 30 分钟）；记录 0 崩溃/0 ANR、PSS、热、fd 基线；报告按模板存 `$SS/docs/soak-slidespace-<日期>.md`（由机主执行，Agent 不跑 adb、不编造数据）。
- [ ] 安装候选包（机主本人执行）：
  ```sh
  adb devices
  adb install -r /Users/ln/Developer/Personal/slidespace-xr/app/build/outputs/apk/debug/app-debug.apk
  # 或云签名后的 release；记录 SHA-256 与 git HEAD 44d16e2
  shasum -a 256 /Users/ln/Developer/Personal/slidespace-xr/app/build/outputs/apk/debug/app-debug.apk
  ```
- [ ] 冷启动验证：`adb shell am start -W -n io.github.boulea7.slidespace/.platform.SlideActivity`，首屏为 HOME 书架/样片卡，无权限弹窗、无黑边。
- [ ] 配对蓝牙键盘并逐键验证：`→/←/Home/End`、`P`、`S`、`T`、`R`、`O`、`B`、`K`、`Esc`、按住 `L`+方向键、`Ctrl/Cmd+S`；另备一把键盘或 USB-C 有线键盘。
- [ ] 手柄电量 ≥80%、完成配对与射线校准；头显电量 ≥80% 或全程接电。
- [ ] 跑通 §1 全脚本至少 3 遍并计时；用 scrcpy/spatial-cast 录一条完整 3 分钟走查视频作为 Tier B 兜底。
- [ ] 制作 8 页 deck 并在会场同款比例大屏上检查字号/对比度；导出 PDF 与 PPTX 双份放 Mac 桌面 + U 盘。
- [ ] 生成 `docs/roadshow/assets/repo-qr.png`（编码仓库 URL）与 `evidence-test.png`（§3.7）。
- [ ] 把 §3.5 兜底物料包复制到 Mac 本地目录与 U 盘各一份，全部离线可开。

**T-30 分钟（现场 staging，演讲者与场控并行）**

- [ ] 头显接电/电量确认；清理通知；系统亮度调高、音量确认；擦镜片、调瞳距与佩戴。
- [ ] 启动 SlideSpace 并完成**演示数据预置**（让现场动作全部命中预期状态）：
  1. 打开原创样片一次（触发代码生成与入库），停在第 1 页；
  2. 用 SAF 导入 2 份自有 PDF：一份 ≥12 页常规、一份竖版 A4（赛前准备好，放 Mac/U盘或头显存储）；
  3. 在样片第 2、5、8 页分别按 `K` 预置书签（面板三行 + 计数角标 3 + 缩略角标）；
  4. 在第 6 页备注编辑器输入演示备注并 `Ctrl+S`（看到「已保存」）；
  5. 设置中把计时目标设为 60s、激光色保持品牌青、聚光默认 14%、语言中文；
  6. 按一次 `B` 走完白纱首次风险卡并点「知道了，不再提示」（持久化后现场 `B` 直接出白纱）；
  7. 用 `P` 打开 W2，把 W1/W2 在空间中摆到舒适且投屏可见的位置，W2 停在第 6 页附近；
  8. 回 W1，按 Home 回到书架态（大屏开场定格画面）。
- [ ] Mac 侧：投屏链路试通并看到头显画面；大屏输入源切到 Mac；deck 停在 Slide 1；兜底图片目录、彩排视频、终端证据窗口各就各位；U 盘插好。
- [ ] 场控与演讲者对一遍手势暗号：切 `[S]`/`[C]`/`[F]` 的口令或举手信号；明确谁负责切屏。
- [ ] 手机计时/秒表就位；打印 §1.3 提词手卡与 `$SS/docs/KEY_MAPPING.md` 关键页。

### 3.3 正式演示主路径（与 §1 脚本一一对应，键盘为主、真机手柄/凝视为加分）

1. **开场定格**：大屏 Slide 1（海报）；头显停在 W1 书架态；演讲者开口 0:03。
2. **进样片**：`Tab` 到样片卡 → `Enter`；确认 W1 第 1/11 页纯白画布。
3. **三窗架构**：`→` 翻两页；`P` 开 W2；口播状态流一致性；必要时场控切 Slide 2。
4. **四通道翻页**：键盘 `→×5`、`Home`、`End`、`Home`；若手柄已彩排，射线点右热区 + 扳机一次；口播零权限与 SHA-256。
5. **激光聚光**：按住 `L` + 方向键移动青色激光，松开看 3 秒淡出；`O` 切工具；手柄拖动或切激光三色帧；口播像素门与触觉。
6. **W2 演讲台**：`Tab` 进备注 → 输入一行 → `Ctrl+S` 看「已保存」；`T` 暂停/继续计时；`K` 切书签；打开书签面板 → 点行跳页 → `Esc` 关面板。
7. **空间管理**：`B` 白纱 → 白纱中 `→×2` 验证页码前进 → `B` 恢复；手柄点 Home（或切书架帧）→ 展示真实书架行 → `Tab`+`Enter` 重开；Trash → 确认卡 → `Esc`/取消。
8. **证据与生态**：场控切 Slide 7（可插 5 秒终端台账）→ Slide 8；演讲者收尾 2:52。
9. **Q&A 衔接**：保持应用在 W1/W2 状态；评委若要求，可现场用手柄/键盘自由操作，或打开仓库/测试输出（§3.7）。

### 3.4 失败兜底决策表（任一异常 10 秒内进入对应处置；不得在台上调试超过 10 秒）

| 故障现象 | 0–10 秒处置（演讲者/场控） | 兜底层级 |
| --- | --- | --- |
| 头显黑屏、休眠、无反应 | 按电源键唤醒；检查佩戴/ proximity；短按电源亮屏；场控同时把大屏切到 Slide 1 保持讲解 | A 恢复；30s 不恢复 → B |
| 头显没电/关机 | 立即接 USB-C 电源；若无法开机，场控切彩排视频并继续口播 | B |
| 启动器找不到「空间课件 SlideSpace」 | 头显应用库搜索「空间课件」；Mac 上 `adb shell am start -W -n io.github.boulea7.slidespace/.platform.SlideActivity`（USB 连着时）；`adb devices` 查连接 | A；失败 → C |
| App 闪退/卡死/ANR | 从头显最近任务或启动器重开（数据有原子存储与续播，重开可回到第 N 页提示）；连续两次异常 → 场控切 Tier B 视频，口播「我们看彩排时在同一台设备上录制的完整真实操作」；事后 `adb logcat -d -t 500` 取日志，不在台上排查 | B |
| 蓝牙键盘完全无输入 | 检查键盘电源/电量、重新配对；换备用键盘或 USB-C 有线键盘；改用手柄射线；再不行用头显注视捏合（四通道等价是产品承诺） | A 换通道；全失效 → B |
| 键盘部分键失效（如 `L` 激光） | 激光改用手柄按住扳机拖动；书签/白纱改用 W2 标题栏按钮与控制条白纱按钮（射线点）；翻页用手柄摇杆/热区 | A 换通道 |
| 手柄断连/射线不动 | 手柄按 Home 唤醒、检查电量、重新配对；主路径本来就以键盘为锚，直接继续键盘流程 | A |
| 注视捏合不响应/漂移 | 重新摆正头显、擦镜片、调瞳距；用系统校准；直接用键盘，不影响脚本 | A |
| 大屏无投屏画面 | 场控检查 Mac 投屏窗口/大屏输入源/HDMI；重插 USB；重启 scrcpy 或 `spatial_cast.swift`；切 PICO 原生投屏；60s 内未恢复 → 大屏用 Mac 本地 deck + 帧（Tier C），演讲者继续戴机操作（评委可围看头显或看场控副屏） | C |
| 投屏卡顿/花屏/分辨率异常 | scrcpy 降 `--max-size=1280`、关其他占用；改用 `spatial-cast` 的 1280×720 MJPEG；或大屏切 `[S]`/`[F]`，头显操作继续 | A/C |
| W2 没出现 | 确认键盘焦点不在备注编辑器（在则先 `Esc`），再按 `P`；或用 W1 顶栏「演讲者窗」按钮射线点击；仍无 → 场控切 `real-window-presenter-zh.png` 并说明这是真实 Compose 帧 | F |
| 激光移动无反应 | 确认是「按住 `L` 不放 + 方向键」（不是单按方向键）；按 `O` 确认工具态；改用手柄；或切 `real-laser-center-*.png` 三色帧讲解 | F |
| 白纱首次弹出风险卡（说明预置未生效/全新安装） | 这是**设计内的安全确认**，直接点「知道了，不再提示」（射线/`Tab`+`Enter`），并把它当亮点讲：「强光白纱首次使用有风险确认，选择持久化」 | A（转为演示点） |
| 书签面板为空/角标不见 | 赛前预置丢失则现场在当前页按 `K` 现加；或切 `real-window-presenter-bookmarks-zh.png` / `real-leaf-bookmark-panel-zh.png` | F |
| 书架行与脚本描述不一致（真机数据不同） | 只讲真机真实的页数与相对时间，不背帧里的「评审稿-v3」等夹具文件名；需要三行整齐效果时切 `real-audience-home-library-zh.png`（该帧本就是三行夹具数据的真实渲染） | F |
| PDF 打不开/样片异常 | 不现场导入新文件；用书架已有样片（赛前已生成入库）；损坏 PDF 引导卡本身是功能点，可切 `real-audience-error-zh.png` | A/F |
| 现场无 Wi-Fi/网络受限 | 无影响：App 零权限无 INTERNET，全部流程离线；投屏走 USB；把「现场断网」变成卖点 | — |
| 时间落后/节奏失控 | 按 §1.3 节奏校准的砍单顺序执行；保核心四拍：架构双窗 → 四通道翻页 → 激光 → W2 备注/书签；证据与生态压缩为 Slide 7/8 各一句 | 脚本裁剪 |
| 评委要求现场看测试/代码/仓库 | 场控 Mac 已备：仓库本地副本 `/Users/ln/Developer/Personal/slidespace-xr`（可 `git log`/打开 `docs/SPEC.md`）、`evidence-test.png`、可 30 秒内跑 `python3 -I tools/check_assets.py`（台账输出）与 `node tools/spatial-lint/cli.mjs --strict --ignore tools/spatial-lint/test .`；Gradle 全量测试分钟级，只在 Q&A 且时间允许时后台跑，不在 3 分钟内跑 | 证据包 |
| 设备被其他队伍占用/无法用真机 | 直接启用 Tier B（彩排视频）+ Tier C（8 页 deck + 56 帧），口播明确「这是同一台 Space Pro 上的彩排真实录制」与「这些是真实 Compose 树渲染帧」，不冒充实拍 | B/C |

### 3.5 三级兜底物料包（赛前在 Mac 上建一个离线目录，例如
`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/fallback/`）

- **Tier A — 真机直播**：Space Pro + 已装 APK + 预置数据 + 蓝牙键盘 + USB 投屏链路（§3.1–3.2）。
- **Tier B — 真机预录视频**：彩排用 scrcpy 录制的 `rehearsal-3min.mp4`（或 spatial-cast/OBS 录制），内容为 §1 全流程真实操作；同时备一条 60 秒精华版（双窗 + 激光 + 书签 + 白纱）。视频必须是真机录制，文件名与口播口径一致，不得用商店 JVM 帧拼接冒充视频。
- **Tier C — 静态证据包**（全部离线图片/PDF）：
  - 8 页 deck 的 PDF 与 PPTX；
  - `$SS/store/poster-2560x1440.jpg`、`square-poster-1024.jpg`、`icon-1024.png`、`detail-1..5.jpg`；
  - 关键帧：`real-window-audience-zh/en.png`、`real-window-presenter-zh/en.png`、`real-window-presenter-bookmarks-zh.png`、`real-audience-home-library-zh/en.png`、`real-audience-delete-deck-confirm-zh.png`、`real-confirm-delete-deck-zh.png`、`real-window-audience-veil-zh.png`、`real-audience-veil-risk-zh.png`、`real-leaf-bookmark-panel-zh/en.png`、`real-thumb-strip-zh.png`、`real-leaf-timer-overtime-zh.png`、`real-notes-saved-zh.png`、`real-laser-center-{cyan,red,amber}.png`、`real-spotlight-r014.png`、`real-spotlight-r025.png`、`real-leaf-settings-zh/en.png`、`real-legal-privacy-zh.png`；
  - `evidence-test.png` 终端证据截图、`repo-qr.png`；
  - 文档离线副本：`$SS/README.md`、`docs/SPEC.md`、`docs/ROADSHOW.md`、`docs/KEY_MAPPING.md`、`docs/SOAK_CHECKLIST.md`、`PRIVACY.md`、`THIRD_PARTY_NOTICES.md`、`ASSET_CREDITS.md`。
- 备份介质：Mac 本地 + U 盘 + （可选）个人云一份；现场网络不可信时不依赖云端。

### 3.6 三档时长裁剪（若现场临时改时长）

- **180 秒完整版**：§1 全脚本。
- **120 秒版**：保留 0:00–0:42（主张+架构）、0:42–1:06（四通道+零权限）、1:06–1:30（激光聚光压缩）、1:36–2:00（W2 备注+K 书签）、2:22–2:52（证据+生态各一句）、收尾 6 秒；砍白纱/书架现场操作（用 Slide 6 帧带过）。
- **90 秒版**：Slide 1（10s）→ 真机开样片+`P` 双窗+键盘翻页（30s）→ 激光 L+方向（15s）→ W2 备注保存+K 书签面板（20s）→ Slide 7/8 证据生态合并（10s）→ 收尾 5s。

### 3.7 现场可复跑的证据命令（场控 Mac，仓库 `/Users/ln/Developer/Personal/slidespace-xr`）

```sh
# 秒级台账与 lint（路演前后均可跑，输出可截图进 evidence-test.png）
cd /Users/ln/Developer/Personal/slidespace-xr
python3 -I tools/check_assets.py                      # 期望：台账 22/22，real_screens=56
node tools/spatial-lint/cli.mjs --strict --ignore tools/spatial-lint/test .
# 期望：148 files scanned, 0 error / 0 warning
python3 -I -m unittest discover -s tools              # 期望：53 tests, 1 skipped, OK

# 分钟级全量测试（Q&A 或彩排；需 JDK21 + Android SDK，离线缓存齐备）
export JAVA_HOME="$HOME/.local/share/mise/installs/java/temurin-21"
export ANDROID_HOME="$HOME/Library/Android/sdk"
./gradlew --offline testDebugUnitTest                 # 期望：271 tests / 51 classes, 0 failures
./gradlew --offline :app:testDebugUnitTest :app:assembleRelease
```

生成 `evidence-test.png` 时把上述命令尾部输出与 `git rev-parse HEAD`（应为 `44d16e2e…`）同屏截取；截图只作证据展示，不修改仓库。

### 3.8 演示红线（任何兜底都不得突破）

- 不把 `store/screens/real-*.png`（Roborazzi + Robolectric 的真实 Compose 内层树渲染）称为真机截图；`detail-1.jpg` 图内已有「真实 Compose JVM 渲染 · 非设备截图」徽章，主动保留。
- 不播放未录制的「真机视频」冒充实拍；Tier B 视频必须是彩排真机录制。
- 不声称 PPTX/Keynote 导入已支持（口径：导出 PDF 后导入；宿主转换二期评估）。
- 不勾选/宣称 hand/eye tracking 或 body tracking 特性；注视捏合是系统空间输入链，零权限。
- 真机 30 分钟 soak 数据未产生前，只展示 `SoakSimulationTest` 与 `SOAK_CHECKLIST.md` 协议，不编造性能/帧率/温度数字。
- 不使用任何第三方 IP 名称或素材；不展示含第三方 IP 名的其他仓库画面（本套件写作与 deck 制作同样过一遍 §4 之外的 IP 自查）。

---

## 4. 评委 10 个刁钻问题与回答（技术与生态线）

> 回答口径：先给结论，再给可核对的文件/测试/命令；诚实边界主动说。
> 与 `$SS/docs/ROADSHOW.md` 第 4 节的 10 问互补，本组聚焦平台独有性、
> 开源生态、AI 协作可信度与现场韧性。

**Q1（平台独有性）：双窗口、激光、翻页，一个普通 Android 平板 PDF 应用加个 VR 壳也能做。SlideSpace 到底用了哪些 PICO Space Pro 独有能力？换到别的头显还剩什么？**

A：用到的平台独有面是具体的、写在 Manifest 与代码里的：① PICO Spatial SDK 6.3.4 的 Spatial Compose，Manifest 声明 `pico.spatial.windowcontainer.id=MainPlanarWindow` 的 Planar 观众窗（1280×720dp），用 `WindowContainer("presenter")` 开第二个空间窗（1000×760dp），用原生 `Subwindow(Placement.Right)` 开 380dp 设置子窗——这是 OS 级多空间表面，不是一个 Activity 里画两个面板。② 注视+捏合走 PICO 系统空间输入链，不需要运行时权限，也没有声明 hand/eye tracking。③ 手柄射线用 `LayoutCoordinates` 把槽位像素逆映射回画布归一化坐标，驱动激光/聚光。④ PICO 空间触觉桥输出四档控制器 cue，且不使用 `Vibrator`、不申请权限。⑤ 按 R1001 契约做三层 1024 图标 + SDF 掩码并过官方 `make_icon.py --check`；目标机 B3110/SM8850P/PICO OS 6/Android 16，包做 arm64-v8a 与 16 KB 页对齐。可移植的部分是刻意分层的：`domain/` 纯 Kotlin 内核被 `DomainPurityTest` 禁止依赖 Android，状态机与数学可搬到任何 Kotlin/Compose 平台；换平台只需重写空间壳与输入映射。诚实补充：凝视/捏合与手柄手感的真机验收在 `SOAK_CHECKLIST.md` R1 轮，由机主执行。

**Q2（开源可持续性）：比赛作品大多赛后停更。MIT 开源之后谁维护？生态体现在哪，会不会只是把代码公开？**

A：生态不是一句 license，而是三层可复用资产。第一层是仓库本身：MIT、中英 README/隐私、CI 四门 Gradle 任务、conventional commits、Issues 通道，任何人可 `./gradlew --offline testDebugUnitTest` 复现 271 个测试。第二层是随仓开源的工程工具链：`tools/spatial-lint`（空间 UI 规则检查，strict 模式 148 文件 0/0）、`tools/vibelab_check.py`（赛事清单检查器，规则 JSON 化）、`tools/make_app_icons.py` 与 `make_store_assets.py`（原创 Pillow 资产管线）、`scripts/` 下 IP 门禁、零泄漏审计、许可校验三道 shell 门禁。第三层是矩阵复用：同一作者的十余个原创 PICO 空间应用（云息、专注舱、眼神退退退、灯下回信、空间文件、空间终端、轨迹、词空间等，规格在本套件仓 `docs/clones/`）共用令牌体系、触觉桥、Roborazzi 像素门、资产台账与 CI 门禁；复用的 MIT helper 在 `THIRD_PARTY_NOTICES.md` 逐条保留声明。对教育用户，生态还包括办公互操作：老师已有课件从 PowerPoint/WPS/Keynote 导出 PDF 即可进入，不要求改变工作流。后续 P1 三项在 SPEC 排期并沿用同一测试与 soak 门禁，不是赛后口头路线。

**Q3（AI 生成与测试可信度）：提交清单写明用 Claude Code 多 agent 工作流生成。AI 写的 271 个测试是不是「自己考自己」？你怎么证明代码不是演示花架子？**

A：测试的价值在于它们是外部可复现的行为契约，而不是作者自述：① 关键不变量用源码级/契约测试锁死，例如 `ManifestContractTest` 锁零权限与无 INTERNET、`I18nParityTest` 锁中英键集合与占位符、`SlideKeyRouterTest` 冻结 19 条路由（含 `K` 书签、`B` 白纱、`C` 仍 `NONE`）、`SampleDeckContentTest` 锁 11 页与内容哈希。② 视觉测试是像素门：Roborazzi 渲染真实 Compose 内层树，断言尺寸、非空方差、近黑占比 <1%，激光 15 帧断言精确颜色值，白纱帧断言全帧明亮且底层文字洗不可读。③ 浸泡测试用固定双种子 + 假时钟驱动生产控制器与真实存储，双跑动作日志 SHA-256 一致，覆盖 force-stop 重建与存储损坏恢复。④ CI 在干净 ubuntu + JDK21 跑全部门禁，另有 IP/泄漏/许可扫描。AI 是实现工具，架构决策、验收口径与事实核对由人完成（本套件仓的 BOARD/LEDGER/handoff 文档与提交历史可查）。我们也明确边界：JVM 测试不能替代头显实测，所以真机 R1–R6 协议与判据已经写好、待机主执行，不把模拟说成真机。

**Q4（零权限与文件访问）：零权限怎么读 PDF？没有网络怎么收反馈、怎么更新？空间系统的文件选择器靠谱吗？**

A：Android 的 SAF（`ACTION_OPEN_DOCUMENT`）与系统分享（`ACTION_VIEW`/`ACTION_SEND`，仅 `application/pdf`）授予的是系统中介的一次性/ URI 级只读访问，不需要 `READ_EXTERNAL_STORAGE` 之类权限。应用拿到流后立即以 64 KB 缓冲边复制边算 SHA-256，原子写入 `filesDir/slidespace/decks/<sha256>.pdf`，复制完成后不再访问原 URI；重复导入同字节命中同一副本。Manifest 没有任何 `<uses-permission>`，合并清单无 `INTERNET`，这一点由 `ManifestContractTest` 在源码层锁定；唯一的清单特性是 `android.hardware.vr.headtracking required=false`，不是权限。没有网络代码意味着没有更新/遥测/崩溃上报通道：更新走 Vibe Lab/商店或 adb 安装新包，反馈由用户在浏览器打开 GitHub Issues，隐私政策中英双语且随包内置。SAF 各提供者在 Space Pro 上的实际行为、损坏/加密 PDF 的引导路径属于真机验收项（R2 轮），我们在清单里要求用 ≥12 页、36/50 页大 PDF、竖版 A4 和损坏/加密文件各跑一遍。

**Q5（性能与多窗一致性）：三个窗口加 PDF 位图加激光 Canvas，在 Space Pro 上会不会卡？多窗口状态怎么保证不串？**

A：一致性靠架构而不是约定：三个表面 collect 同一个进程级 `SlideController` 的单一 `StateFlow`，所有变更走封闭 `SlideIntent` 经纯 `reduce` 产生新状态，W1 画布、W2 当前页/备注/计时/缩略条在同一次重组更新；关闭 W2 只改 `presenterOpen`，控制器、PDF 单线程渲染 executor、缓存与 W1 都存活。性能上做了有界预算：页位图 48 MiB、缩略图 16 MiB 的 LRU（按 `allocationByteCount` 计，in-use 不回收），竖版页渲染宽封顶 1440px、16:9 页宽上限 1920，缩略图用 RGB_565；APK 仅约 24.6 MiB、arm64-v8a、16 KB 对齐。`SoakSimulationTest` 在 2700 tick 里持续断言缓存账本永不超预算、W2 开关 ≥30 次后状态恒定。但真机的 PdfRenderer p50/p95 耗时、PSS 稳态、热节流、帧率与 fd 泄漏必须按 `SOAK_CHECKLIST.md` 每 5 分钟采样、跑满 30 分钟 R1–R6（门槛 0 崩溃/0 ANR、PSS 稳态增长 <20%、热不节流、fd 回基线）——这是待执行项，我们不提前报数。

**Q6（创新性）：PDF 播放器是成熟品类，双窗演讲也不新鲜，你的创新点到底是什么？**

A：创新不在「PDF」，而在为空间计算重写的演讲交互闭环与可信度工程：① 角色分离的双空间表面——观众窗是投影画布、演讲者窗是私人讲台，同一状态流保证页码/备注/计时严格同步，解决的是真实课堂「一台设备在投影和讲稿间切换」的痛点，而不是把手机 PDF 界面搬进头显。② 四通道等价意图架构：注视捏合、手柄、触屏、键盘汇入同一状态机，每个空间动作都有非空间兜底，这在现场可靠性和无障碍上是硬设计。③ 空间注意力工具的确定性实现：三色激光与浅白玻璃聚光有坐标数学和像素级锁定，白纱遮罩做到事件穿透、遮屏可翻页。④ 内容寻址私有库 + 原子存储损坏恢复 + 双种子确定性浸泡，把「30 分钟不崩不丢数据」的准入门槛变成可复现测试。⑤ 零权限全离线的教育信任模型。评分表创新 25 分对应的正是这组「空间原生 + 架构 + 工程方法」，而不是某个单点特效。

**Q7（素材真实性）：商店图和路演画面是真机拍的吗？如果现场真机表现和图片不一致怎么办？**

A：`store/screens/real-*.png` 是 Roborazzi + Robolectric 在 JVM 上渲染的**真实 Compose 界面内层树**，喂的是生产控制器状态与确定性样例数据，并用与随包样片 PDF 完全相同的 `SampleSlideArtRenderer` 栅格化 11 页原创课件；`detail-*.jpg` 是把这些真实帧用自有 Pillow 管线加标题/卡片合成，`detail-1.jpg` 上直接标注「真实 Compose JVM 渲染 · 非设备截图」。它们不是手绘 mock，也不是设备照片；我们在 README、SPEC、ROADSHOW 和本套件里统一这个口径。现场主路径跑的是真实 APK 与真实 Space Pro（键盘为主、手柄/凝视为彩排加分），赛前按 soak 清单彩排并录 Tier B 视频；若设备异常，兜底顺序是换输入通道 → 切彩排真机视频 → 切真实帧/deck，任何一级都不会把渲染帧说成实拍。R1001 图标与全部物料过 `check_assets.py` 22 项台账和官方图标检查。

**Q8（无障碍与输入冗余）：如果评委不适应头显、或者现场手柄/眼动出问题，你的产品对不同用户和输入习惯友好吗？**

A：友好性是架构级的：所有动作都有物理键盘等价路径，完整键位表 19 条路由由测试冻结，且处理了文本焦点让位（在备注里按 `S`/`B`/`K` 是输入字母，不会触发设置/白纱/书签）、长按重复抑制、Space 在按钮焦点时让位、`Esc` 优先关闭书签面板/设置/确认卡。所有可点目标经 `slideHitTarget` 保证 ≥60dp，按钮有 `Role.Button` 与中文 contentDescription（如删除课件「{name}」、移除第 N 页书签）。视觉无障碍有三档字号（经 `LocalDensity` 全局生效）、高对比玻璃、减少动效（激光淡出静止）、触觉开关与静默降级。界面中英全量 parity 且切换不重建 Activity。路演本身就以蓝牙键盘为主操作通道，所以即使现场完全不用手柄和凝视，3 分钟演示的全部关键节拍（翻页、激光移动、备注保存、计时、书签、白纱、书架）都能完整完成——这是我们敢把键盘放主路径的原因。

**Q9（范围与完成度）：为什么不做 PPTX、云同步、字幕、3D？是不是没做完所以挑容易的讲？**

A：这是面向「30 分钟稳定性」准入门槛的刻意切片，不是缺项掩饰。P0 十二项全部交付且有测试；原 P1 六项中的 S10 白纱、S11 书签、S13 最近书架/GoHome/删除确认已在 2026-12-05 提前交付并各带像素门帧；剩余 S02 图片/文件夹导入、S15 三步引导、S17 字幕条在包里整组隐藏——无入口、无按钮、无死键（字幕键 `C` 路由 `NONE`）。PPTX 不做原生解析，是因为第三方库（如 POI-Android 系）的体积、方法数与保真度未验证，会威胁稳定性；我们指引老师用 PowerPoint/WPS/Keynote 导出 PDF，Android 系统 `PdfRenderer` 无第三方原生库、离线、许可干净；宿主端转换只列二期评估，绝不把外部进程捆进 APK。云同步/在线分享与「零权限、无 INTERNET、数据只在私有目录」的隐私承诺直接冲突，明确不做。完成度证据是 271 测试/51 类、CI 全矩阵、lint 0/0、资产台账、vibelab 0 FAIL、APK 对齐与 R1001 过检；未完成的真机 soak 与 P1 三项同样白纸黑字列出。

**Q10（现场失败与落地）：3 分钟路演如果设备没反应，你的方案是什么？这个作品怎么真正进入学校课堂？**

A：现场韧性是本套件第 3 节的三级兜底：A 真机直播（USB scrcpy/spatial-cast 投屏 + 蓝牙键盘主路径 + 赛前预置全部演示数据）；B 彩排时在同一台 Space Pro 上录制的 3 分钟真实走查视频；C 8 页 deck + 56 张真实帧 + 终端证据的离线包。决策表覆盖 18 种故障，每种 10 秒内切换，例如键盘失效换手柄/凝视、投屏断切 Mac 本地 deck、App 闪退重开（原子存储 + 续播不丢位置）、连续异常切视频并自然说明。落地路径也具体：① 分发走 PICO Vibe Lab/商店物料（icon、2560×1440 海报、5 张 detail、双语元数据、R1001 图标齐备，`vibelab.yaml` 可直接提交）；② 使用门槛低——老师沿用现有 Office 导出 PDF 的习惯，11 页原创双语样片本身就是《10 分钟学会空间课件》教程；③ 教育场景看重的离线、零权限、无账号、数据不出设备与中英双语，正好对应学校网络与隐私要求；④ 开源让学校/开发者可审计、可自建、可提 PR，矩阵工具链降低后续空间应用的开发成本。决赛现场我们演示的是已经被测试和流水线锁定的真实产品，而不是一段不可复现的表演。

---

## 5. 评分项 → 本套件证据与节拍映射

| 评分项（权重） | 技术/生态线的主打证据 | 脚本/幻灯片落点 | 现场可验证动作 |
| --- | --- | --- | --- |
| 创新（25） | 空间原生三表面双窗演讲闭环；四通道等价 intent 架构；激光/聚光空间注意力数学与像素门；零权限内容寻址库；确定性双种子浸泡；MIT 开源工具链与矩阵生态 | 0:03–0:18 主张；0:18–0:42 架构；1:06–1:36 激光；2:40–2:52 生态；Slide 1/2/4/8 | 开样片、`P` 双窗、`L`+方向激光、展示仓库与工具链 |
| 视觉（15） | 纯白液态玻璃令牌（`#F8FCFC`/`#0B534D`）、无黑边无近黑填充（像素门 <1%）；原创线性图标与 R1001 三层图标过官方校验；2560×1440 海报/5 张 detail 全部由真实 Compose 帧合成；56 帧台账 | 0:00 海报定格；1:06–1:36 Slide 4；2:06–2:12 白纱；Slide 1/4/6 | 大屏看海报/detail；头显内 W1 纯白画布与白纱；`icon-1024.png` |
| 交互（15） | W1+W2+380dp 设置三子窗；四通道等价且键盘全流程可演；≥60dp 目标与 Role/contentDescription；字号/高对比/减动效/触觉；白纱事件穿透；书签面板与书架焦点链；Esc 优先级 | 0:42–1:06 四通道；1:38–2:04 备注/计时/K 书签；2:06–2:22 B 白纱/ Home 书架；Slide 3/5/6 | 键盘完整走查；`K` 面板跳页；`B` 遮屏翻页；`Tab` 焦点 |
| 功能（25） | P0 十二项全交付 + S10/S11/S13 已交付；PDF SAF/分享、SHA-256 去重、备注原子持久化、dwell 计时、缩略跳转、续播、设置全项、双语、11 页原创样片；错误分级不崩 | 0:20–0:42 打开/翻页；1:38–2:04 W2；2:12–2:22 书架/删除；Slide 2/5/6 | 现场真实操作全链路；可应要求跑 `check_assets.py` |
| 完成度（10） | 271 测试/51 类 0 失败；CI 四 Gradle 任务；lint 148/0/0；Python 53 测试；资产 22/22、56 帧；vibelab PASS 25/FAIL 0；APK 24.6MiB/arm64/16KB/R1001；法律三件套；诚实列出真机 soak 与 P1 剩余三项 | 2:22–2:40 证据段；Slide 7；Q3/Q5/Q9 | 展示 `evidence-test.png`；30 秒跑台账/lint；Q&A 打开仓库 |
| 路演（10） | 本套件：逐秒脚本+提词手卡（§1）、8 页大纲与配图路径（§2）、真机步骤与 18 项兜底决策表（§3）、10 个技术向刁钻 Q&A（§4）、评分映射（本节）、彩排清单与三档裁剪 | 全程；彩排 3 遍计时；三级兜底 | 按 §3.2 完成 T-1/T-30 清单 |
| 准入门槛（30 分钟无崩溃/卡死/数据丢失） | JVM 45 分钟双种子浸泡 + 真机 R1–R6 30 分钟协议（0 崩溃/0 ANR、PSS/热/fd 判据、风险→代码表） | 2:52–3:00 收尾诚实声明；Q5/Q7 | 赛前至少跑一轮 R1–R6 并归档报告 |

---

## 6. 配图与物料路径总索引（均已核对存在，2026-12-05）

**幻灯片主用图（`$SS/store/`）**

| 用途 | 绝对路径 | 规格/内容 |
| --- | --- | --- |
| Slide 1 主视觉 | `/Users/ln/Developer/Personal/slidespace-xr/store/poster-2560x1440.jpg` | 2560×1440 双窗总海报 |
| Slide 1/7/8 图标 | `/Users/ln/Developer/Personal/slidespace-xr/store/icon-1024.png` | 1024×1024 R1001 图标 |
| Slide 8 方图 | `/Users/ln/Developer/Personal/slidespace-xr/store/square-poster-1024.jpg` | 1024×1024 |
| Slide 3 详情 | `/Users/ln/Developer/Personal/slidespace-xr/store/detail-1.jpg` | 2560×1440 导入/书架/零权限 |
| Slide 2 详情 | `/Users/ln/Developer/Personal/slidespace-xr/store/detail-2.jpg` | 2560×1440 W1 翻页 |
| Slide 5 详情 | `/Users/ln/Developer/Personal/slidespace-xr/store/detail-3.jpg` | 2560×1440 W2 备注/计时/书签 |
| Slide 4 详情 | `/Users/ln/Developer/Personal/slidespace-xr/store/detail-4.jpg` | 2560×1440 激光/聚光/像素门 |
| 双语设置详情 | `/Users/ln/Developer/Personal/slidespace-xr/store/detail-5.jpg` | 2560×1440 设置 zh/en |
| W1 帧 | `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-window-audience-zh.png` / `-en.png` | 2560×1440 |
| W2 帧 | `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-window-presenter-zh.png` / `-en.png` | 2000×1520 |
| W2 书签面板 | `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-window-presenter-bookmarks-zh.png` | 2000×1520 |
| 书签 leaf | `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-leaf-bookmark-panel-zh.png` / `-en.png` | 840×1120 |
| 书架 | `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-audience-home-library-zh.png` / `-en.png` | 2560×1440 |
| 删除确认 | `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-audience-delete-deck-confirm-zh.png`；`real-confirm-delete-deck-zh.png` | 2560×1440 / 1120×920 |
| 白纱 | `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-window-audience-veil-zh.png`；`real-audience-veil-risk-zh.png` | 2560×1440 |
| 激光三色 | `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-laser-center-cyan.png`、`real-laser-center-red.png`、`real-laser-center-amber.png`（另有 12 张角点帧） | 像素断言帧 |
| 聚光 | `/Users/ln/Developer/Personal/slidespace-xr/store/screens/real-spotlight-r014.png`、`real-spotlight-r025.png` | ρ=0.14/0.25 |
| 计时/备注/缩略 | `real-leaf-timer-overtime-zh.png`、`real-notes-saved-zh.png`、`real-thumb-strip-zh.png`（同目录） | leaf 帧 |
| 设置/法律/UI | `real-leaf-settings-zh.png`/`-en.png`、`real-settings-zh.png`/`-en.png`、`real-legal-privacy-zh.png`、`real-leaf-uikit-zh.png`、`real-leaf-tokens.png` | 真实 Compose 帧 |
| 外壳帧 | `shell-audience-zh.png`、`shell-presenter-en.png` | WP1 外壳 |

**文档与工程证据**

- 产品规格：`/Users/ln/Developer/Personal/slidespace-xr/docs/SPEC.md`
- 产品线路演套件：`/Users/ln/Developer/Personal/slidespace-xr/docs/ROADSHOW.md`
- 键位表：`/Users/ln/Developer/Personal/slidespace-xr/docs/KEY_MAPPING.md`
- 真机 soak 协议：`/Users/ln/Developer/Personal/slidespace-xr/docs/SOAK_CHECKLIST.md`；报告模板 `docs/soak-slidespace-template.md`
- 隐私/许可/资产：`/Users/ln/Developer/Personal/slidespace-xr/PRIVACY.md`、`LICENSE`、`THIRD_PARTY_NOTICES.md`、`ASSET_CREDITS.md`、`vibelab.yaml`
- CI 与门禁：`/Users/ln/Developer/Personal/slidespace-xr/.github/workflows/ci.yml`、`scripts/check-ip-gate.sh`、`scripts/zero-leak-audit.sh`、`scripts/verify-licenses.sh`
- 工具链：`/Users/ln/Developer/Personal/slidespace-xr/tools/spatial-lint/cli.mjs`、`tools/vibelab_check.py`、`tools/check_assets.py`、`tools/make_store_assets.py`、`tools/make_app_icons.py`
- 本机投屏工具：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/tools/spatial-cast/spatial_cast.swift`、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/internal/cast/cast.go`（`spacepro cast` 子命令）
- 生态矩阵规格：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/clones/`（14 份 SPEC）、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md`
- 赛前生成（本套件目录下）：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/repo-qr.png`、`evidence-test.png`、`rehearsal-3min.mp4`、`fallback/`

---

## 7. 彩排签字表（建议场控逐项打勾并记录时间）

- [ ] §1 全脚本计时 3 遍：第 1 遍 ____:____，第 2 遍 ____:____，第 3 遍 ____:____（目标 2:55–2:59）。
- [ ] 8 页 deck 在会场大屏比例下无溢出、最小字号可读、配图路径全部可打开。
- [ ] 三级兜底各演练一次：A 真机全流程；B 视频可全屏播放且音画正常；C 离线图片包与 deck 可在无网络 Mac 打开。
- [ ] 18 项故障决策表至少演练 4 项：键盘断连、投屏断、App 重开、白纱风险卡。
- [ ] 预置数据核对：样片 11 页、书签第 2/5/8 页、第 6 页备注已保存、计时目标 60s、白纱风险已确认、书架 ≥3 行真实课件。
- [ ] 设备：电量 ≥80%/接电、手柄电量、键盘电量与配对、USB 线与转接头、大屏输入源、U 盘备份。
- [ ] 证据命令输出截图与仓库 HEAD `44d16e2e2021d3f06d8cb3d0fc725fbdf9283811` 一致；二维码可扫码打开仓库。
- [ ] 合规自查：deck 与手卡无第三方 IP 名称；无「真机截图/已完成 soak/支持 PPTX」类不实表述。
- [ ] 真机 R1–R6 至少一轮完成，报告归档路径：`/Users/ln/Developer/Personal/slidespace-xr/docs/soak-slidespace-<YYYYMMDD>.md`。

*本套件由技术与生态叙事线生成，事实全部来自 slidespace-xr 仓库已交付代码、测试与物料；与产品功能线 `docs/ROADSHOW.md` 互为补充。*
