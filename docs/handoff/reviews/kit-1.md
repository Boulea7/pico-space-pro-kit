# PR Boulea7/pico-space-pro-kit#1 四份评审汇总（head `564f960`）

- PR：https://github.com/Boulea7/pico-space-pro-kit/pull/1 ，标题 `feat(examples): simplify spatial starters and compare frosted materials`
- Head sha：`564f960658dfb8496219bfaf56e196412d5e2b40`（分支 `feat/white-spatial-starters` → `main`，merge-base `2cb3e38e05b939e5c0e97cfdee1531f7469e8f7f`；365 个文件，+25,888/−2,108；状态 OPEN/MERGEABLE）
- 汇总来源：正确性评审（初查 head `d297b75d54aad8f44e5b57c598bfdea10911e670`，其后 `564f960` 仅多 2 行文档、代码相同）、UI/UX 评审（`564f960`）、安全评审（`d297b75`→`564f960`）、意图/验收评审（`564f960`）。
- 复核方式：`gh pr diff 1` 因 PR 超过 300 文件被 GitHub 拒绝（HTTP 406 too_large）；改为在本 worktree 用 `git show 564f960:<path>`、`git diff 2cb3e38e 564f960 -- <path>` 逐条核对 Top 主张，并以 `gh pr view`、`gh pr checks` 核对元数据与 CI；另从 `564f960` 归档干净构建 CLI，实测 MCP 工具 68 项/只读 39 项且 `spacepro_cast_flv_check` 在只读集内。`gh pr checks 1` 显示 head 上 Go race、Spatial Lint、文档/零泄漏三个 workflow 及 GitGuardian、cubic 均 pass（CodeRabbit/Sourcery 为 skipping）。
- 标记约定：**【已核实】**＝本次在 `564f960` 代码、资源或 CI 中直接确认；**【待核实】**＝仅来自评审证据、本次未独立复核（多为设备运行时表现或无障碍树确认）。评审自述的本地测试复跑（Go `-race`、Node 35 项、Playwright、`tsc`）本次未重跑，但对应 Go/Node 部分有绿色 CI。
- 脱敏：文中不出现真实设备序列号、人员姓名与非回环 IP；回环地址 `127.0.0.1` 作为代码常量保留。

## 一句话结论

**需修改后合并**：Go/CLI 与安全姿态扎实、CI 全绿、无密钥泄露、无安全阻断项；但存在 1 个对照所有者验收标准的阻断项（PR 没有任何实机截图/视频，新视觉全部是渲染图或桌面浏览器截图）、8 个主要问题（其中 Stereo Viewer 音频错误后 Play 不可恢复、Echo Garden 无参数进 XR 清零存档是两个真实功能缺陷；默认中文在三个旗舰原生应用不一致；Compose 重置无确认；Tracing 间距违反自家标准；主截图过期裁切；玻璃 token 近不透明与契约矛盾；CI 不覆盖 Android 与 React 浏览器套件）。按文末顺序修复并补齐实机证据后可合并，不需要重做。

计数：阻断 1；主要 8；次要/细节 38 条（合并去重后按文件分组，见下）。

---

## 阻断项

### B1. PR 缺少实机截图与交互视频，视觉验收证据不成立【已核实】

- head 树中 `docs/media/` 的 13 张新 WebP、`examples/orbit-courier/preview.webp`、`examples/perspective-postcards/media/saffron-quay.jpg` 全部是 Compose 离屏渲染或桌面/Chromium 截图（已核对文件清单，并直接查看 `docs/media/parallax-studio-adjustments.webp`）。PR diff 中仅有的两个视频文件是应用自带测试素材 `examples/stereo-viewer/app/src/main/res/raw/sample_motion.webm`、`sample_sync.mp4`，不是验收录像。
- PR 正文自己如实标注：Parallax/Point Ruler 图是 "renders of the production Android Compose screens"，Tracing 图是 "offscreen render of the production Android Compose window"，三个游戏图是 "a real desktop browser"；验证节写了在 PICO Space Pro 安装两个 APK、tracker harness 24 关节视图、Parallax 9 项后台测试、12 月 4 日 cast 会话等，但没有附任何实机画面或录像。
- 与验收要求的差距：所有者明确要求默认中文加"完整使用截图和交互视频（尽量有 VR 实机感）"，并多次质疑是否做过真正的视觉验收（此验收线由意图评审引用）。当前材料只能证明代码与离屏渲染，不能证明 Compose 屏在头显上的实际观感——M7 的近不透明玻璃、D3 的轨道溢出、M4 的相邻按钮误触都只有实机终验。
- 处理要求：用套件自带命令（`spacepro xr capture-shot --spatial`、`spacepro xr capture-video`，或 `adb exec-out screencap -p`/screenrecord）补 Point Ruler 权限披露流、Tracing 纸面三点标定与瞄准、Parallax 立体输出/三样片轨道/音频、Orbit/Echo/Postcards 头显 WebView 与 XR 交接、Compose starter 主窗加右侧窗各至少一组截图和一段短交互视频；渲染图保留但在 PR 描述中分"实机证据"与"渲染/桌面证据"两区。若本轮确实无法上设备，应在 PR 描述明确声明"代码与测试交付，视觉验收待补"，不得让媒体表暗示实机已验。

---

## 主要问题

### M1. Stereo Viewer：播放期 MediaPlayer 解码器错误后音频永久死亡，"重新播放"无法恢复【已核实（代码链路）；设备实际触发待实机复现】

来源：正确性评审 Major 1。位置与行号已逐条对上 `564f960`。

- `examples/stereo-viewer/app/src/main/kotlin/dev/spacepro/stereoviewer/MovieAudio.kt:111-114` 的 `OnErrorListener` 在播放期错误时调用 `playerFailed()`；`playerFailed()`（`:307-311`）调 `discardSource()`（`:316` 起）释放 MediaPlayer、置 `ready=false`、`player=null`。此时 `readyCallback` 已在 prepare 成功时由 `finishPrepare()` 清空，所以错误路径只触发 `onInterrupted`。
- `ViewerController.kt` 中该回调接到 `audioInterrupted()`（`:416-425`）：置 `playing=false`、`interruptedAudio=true`，显示"声音已被中断。可重新播放，或静音继续"；但 controller 的 `audio` 实例仍存活，`audioReady=true`、`failedAudio=false`。
- 再点 Play：`togglePlay()`（`:300-313`）→ 帧回调 `render()` 主程回调在 `:508-509` 调 `startAudioIfReady()`（`:383-411`）→ `audio.play(anchorMs)`；`LocalMovieAudio.play()` 首行守卫 `if (!ready || closed) return false`（`MovieAudio.kt:186`）。未静音分支随即再次 `audioInterrupted(anchorMs)`（`ViewerController.kt:395`），每次点 Play 只多产出一帧精确帧并重复中断提示。
- 死掉的 player 不会重建：`openCurrentAudio()` 在 `audio != null` 时直接 return（`ViewerController.kt:354-355`）。现有恢复只有两条：点静音（`startAudioIfReady` 的 muted 分支 `:387-394` 置 `failedAudio=true`、`closeAudio()`，改走静默时钟）；或 Activity pause/resume（`leavePlayback()` `:99-102` → `closeAudio()`，`enterPlayback()` `:85-90` → `openCurrentAudio()`，因 `failedAudio` 仍为 false 才重建）。
- 影响：PR 正文自己写明可听音频路径 "needs a separate test"。头显上音频解码器一旦在播放期报错，用户按"重新播放"无效，视频每点一次只走一帧。
- 修复方向：把"永久播放失败"与"焦点/瞬时中断"分开——播放错误路径走 controller 永久失败处理（置 `failedAudio=true`、`closeAudio()` 置空死实例、重锚时钟，让 `startAudioIfReady()` 进入与静音相同的静默视频路径）；或下次 Play 时重建 `MovieAudio`/MediaPlayer。补一个用 fake `MovieAudioFactory`（prepare 成功后 play 失败）的 controller/JVM 测试。

### M2. Echo Garden：无 `?stage=` 直接进入 XR 会把存档 checkpoint 覆盖为 0【已核实】

来源：正确性评审 Major 2。

- `examples/echo-garden/web/app.mjs:14-15` 从原生 bridge 或 `localStorage('garden.stage.v1')` 读 checkpoint 并 clamp；欢迎页"继续第 N 句"按钮正确调用 `begin(checkpoint)`（`app.mjs:103`）；原生 WebView→PICO 浏览器交接也带 `stage=Math.min(checkpoint, SCORE.length-1)`（`app.mjs:169`）。
- 但玩家在头显浏览器直接打开游戏 URL（独立 web/XR 路径、无查询参数）点"进入头显"，XR sessionstart 触发 `onXR`（`app.mjs:162`）：`game.phase==='welcome'` 且非 free 时执行 `begin(Number(params.get('stage')||0))`。参数为 null 时表达式得 0 → `begin(0)`（`:71`）→ `game.start(0)`（`score.mjs:29-33` 会 clamp）+ `markRound(game.round)`（`app.mjs:19-21`），把 localStorage 与 bridge 的 checkpoint 写成 `0`。
- 影响：完成过 5/9 句的回头玩家直接开回环地址 `http://127.0.0.1:18742/` 进 XR，进度丢失，"继续第 6 句"消失。
- 修复方向：参数缺失/非法时回退到已加载 checkpoint 并 clamp：
  `const stageParam = params.get('stage'); const stage = stageParam === null ? checkpoint : (Number(stageParam) || 0); begin(Math.max(0, Math.min(SCORE.length - 1, stage)));`
  补 app.mjs 级测试：已有 checkpoint 且无 stage 参数时进入 `begin(checkpoint)`，且不写 `garden.stage.v1=0`。

### M3. "默认简体中文"在三个旗舰原生应用上不一致【已核实；含一处对原评审的更正】

来源：UI/UX M1 + 意图 M2 合并。

- `examples/spatial-measure`：默认 `app/src/main/res/values/strings.xml` 全英文（`app_name="Point Ruler"` 及全部跟踪/权限文案），中文只在 `values-zh/strings.xml`，无 `values-en`、无应用内切换。英文系统语言（评审机/CI 模拟器常见）下首次打开即全英文，权限说明也是英文。
- `examples/tracing-table`：默认 `values/strings.xml` 只有 `app_name="Tracing Table"`；Kotlin 中硬编码中文 57 处（`git grep` 计数），没有英文 UI 资源或切换——英文系统下启动器名英文、界面全中文。
- `examples/stereo-viewer`（Parallax Studio）：默认资源同样只有 `app_name="Parallax Studio"`；UI 文案是 Kotlin 内双语 `zh.label(zh, en)`，由 `ViewerScreen.kt:58` 按系统 locale `locales[0].language == "zh"` 选择、否则英文回退。**更正意图评审 M2 的一处说法**：Parallax 不是"纯中文无英文"，它有内联英文回退；真实问题是无应用内语言切换、默认策略随系统。
- 达标范式：`examples/spatial-compose-kotlin` 默认 `values/strings.xml` 为中文且 `SpatialStarterController.kt:22` 默认 `ZH_CN` 并带实时切换；`examples/webspatial-react/src/i18n/messages.ts` 默认 `zh-CN` 且持久化；三个 web 游戏 `lang="zh-CN"` 中文优先。
- 修复方向：Point Ruler 把 `values-zh` 内容提为默认 `values/`（简体）并新增 `values-en/`；Tracing 把硬编码文案外置为中文默认 + 英文资源，或加 Compose starter 同款 zh/en 切换；Parallax 加应用内语言选择或无匹配时默认中文；加 locale 解析测试断言默认/回退为中文且每个 UI 串有英文对照。PR 媒体按出货默认语言重渲染（见 M6）。

### M4. Compose starter"重置计数"一键无确认，且立即关闭侧窗【已核实】

来源：UI/UX M2。

- `examples/spatial-compose-kotlin/app/src/main/kotlin/com/example/spacepro/Main.kt:341-345` 的 `onReset` 直接执行 `haptic.destructiveConfirm(); audioCue.playCloseCue(); controller.resetSession()`；`state/SpatialStarterController.kt:88-93` `resetSession()` 清零 `commitCount/audioCueCount` 并置 `inspectorOpen=false`，没有任何确认态。
- 侧窗底部危险色"重置计数"与主色"关闭"是两个 60dp 命中按钮，同 Row 间距用 `SpatialTokens.DestructiveGap`（24dp，`tokens/SpatialTokens.kt:35`；按钮区 `Main.kt:547-579`），唯一文字防护是提示"重置会清空计数和试听次数。"（`i18n/StarterStrings.kt:66`）。PR 自己承认 gaze/pinch 精度仍需真人验证。
- 对照 React 版有完整两步确认对话框（`examples/webspatial-react/src/App.tsx:233-241`，标题"将计数归零？"，取消/重置）。
- 影响：视线/捏合误触相邻按钮或 gaze 误差会瞬间清零会话计数并关闭侧窗，无撤销；该 starter 是示范正确眼手交互的教学面，这是 PR 中风险最高的交互。
- 修复方向：加确认步骤（确认小窗/对话框，或"再点一次确认"的数秒 armed 态并自动解除），确认后才触发危险触觉与 `resetSession()`，与 React 流程对齐。

### M5. Tracing Table 操作行间距 10dp/8dp，违反套件自定的 ≥16dp 眼手间距标准【已核实】

来源：UI/UX M3。

- `examples/tracing-table/app/src/main/kotlin/dev/spacepro/tracing/TraceControls.kt:249-250` 的 `Actions` FlowRow 为 `horizontalArrangement = Arrangement.spacedBy(10.dp)`、`verticalArrangement = Arrangement.spacedBy(8.dp)`；该容器用于欢迎按钮（`:90-93`）、角点标定 HUD（`:158-163`）、标定后 HUD（`:166-170`）、调整选择行（`:223-227`）。
- 套件自己的标准是相邻控件 ≥16dp、破坏性动作前 ≥24dp：`spatial-compose-kotlin/.../tokens/SpatialTokens.kt:34-35`（`GapMin=16.dp`、`DestructiveGap=24.dp`）、`webspatial-react/src/tokens/spatial-tokens.css` 与 React 规格页"按钮间距 16 px"；Point Ruler 的 FlowRow 用 16dp（`RulerApp.kt:122,258`）。`TraceButton` 本身满足 60dp 最小热区（`TraceControls.kt:270-272`）。
- 影响：默认 680×480dp 窗内，相邻 60dp 胶囊仅隔 10dp（如"倒计时取点/重新取点/退出"、"选择图片/标定纸面"），gaze+pinch 误触可触发错误动作；标定中途误触"退出"会关闭阶段并丢弃三点注册（标记仅在内存，`TracingApp.kt:158-165` lifecycle stop 即重置）。
- 修复方向：`Actions` 改用共享间距 token（水平 ≥16dp、垂直 ≥12-16dp），"退出"按 24dp 破坏性间距分离；长期把三个旗舰 app 的 token 抽成共享模块，避免标准随示例漂移。

### M6. PR 主 Parallax 截图是旧两一样片 UI 且底部裁切，与 head 代码不符【已核实】

来源：UI/UX M4；已直接查看图片。

- `docs/media/parallax-studio-adjustments.webp`（1000×715；git blob `4d88f40acae5bcdd7d12cf971614da6db31ceb83` 在当前 HEAD 与 `564f960` 相同）中"内置样片"组只有"照片"和被图像底边切掉一半的"视频"胶囊。
- head 代码 `examples/stereo-viewer/.../ViewerScreen.kt:276-283` 已是三个样片动作：`照片`（`useSample(false)`）、`光影习作`（`useSample(true)`）、`声画同步`（`useSoundSample`）。
- 该图被 PR 正文表格用作 Parallax 主图（正文第 31 行 raw 链接钉在 `564f960`），而正文声称这些图是生产 Compose 屏的渲染；v0.3.0 音频/声画同步这一头条功能在主图中缺席，只有另一张英文 locale 的 `parallax-studio-sound.webp` 覆盖。同一张裁切图也实证了 D3 的轨道溢出。
- 修复方向：按当前三样片与出货默认窗口（`examples/stereo-viewer/app/src/main/AndroidManifest.xml:60-63`，1040×740dp）重渲染中文生产屏，滚动到样片组完整可见后替换资产；考虑加一个轻量检查防止 PR 正文媒体文件名与当前屏脱节。

### M7. Compose starter"云晶玻璃"token 实际近不透明，与 token 契约和材料叙事矛盾【已核实代码；头显实际观感待实机】

来源：意图 M3（此前 cubic 评审提过同一 P1，head 未改）。

- `examples/spatial-compose-kotlin/.../tokens/SpatialTokens.kt:48-51`：`GlassWindow = Color(0xF4FEFEFD)`（alpha 0xF4≈96%）、`GlassSurface = Color(0xFFF1F2EF)`（alpha 0xFF 完全不透明）、`GlassElevated = Color(0xF3FCFCFB)`（≈95%）、`GlassPill = Color(0xB5E8EEEB)`（≈71%）。
- `spatialGlassSurface()`（`:100-111`）默认 `fill = SpatialTokens.GlassSurface`，`opaque=false` 分支直接 `.background(fill)` 再叠 `FaceLight` 渐变；`opaque=true` 分支的 `fill.copy(alpha=1f)` 对本就不透明的 `GlassSurface` 是空操作。`Main.kt:297、407` 等处容器直接用 `GlassSurface`，主卡片用 `GlassWindow`。
- 同文件 KDoc（`:27`）保证"Single-layer Cloud Crystal translucent glass (zero opaque #fff/#000 slabs, CE-001)"，调色板注释（`:47`）写 "never opaque #fff/#000 slabs"——代码与契约直接冲突。
- 影响：passthrough 下旗舰 starter 可能呈现近实心白卡，正是所有者反复否定的"AI 味/太丑"失败模式；而 PR 的 React 材料页有真实 backdrop blur 与 frosted/solid 对比。因 B1 没有该屏实机截图，实际观感只能待设备确认。
- 修复方向（二选一，需明确决策）：给玻璃填充真正透明度（如 alpha `0xCC`–`0xE6`）并使用 Spatial SDK 的模糊/Scrim 能力，加 token 测试断言玻璃 token alpha<1；或明确该 starter 用"不透明浅色阅读面"，把 token/修饰符改名为 `SolidSurface`、删除"zero opaque slabs"保证并对齐 README（`README.md:5` 已更接近"浅色阅读面"说法）。无论哪条路都要用实机截图验收（喂给 B1）。

### M8. CI 不构建/不测试 Android/Kotlin，也不跑 React 浏览器回归套件【已核实；CI 当前为绿】

来源：正确性 #9 + 意图 M1 合并。

- `.github/workflows/ci.yml` 只有三个 job：Go vet/race/交叉构建（`:13-43`）；spatial-lint（`:45-65`，仅 `tools/spatial-lint` 单测、三个游戏的 Node 逻辑测试 `:60-62`、`spatial-lint --strict examples/`）；文档链接/脚本语法/zero-leak（`:67` 起）。没有 JDK/Gradle/Android SDK，没有 `npm ci` 或 Playwright 步骤。
- PR 新增约 2,400 行 Kotlin（五个 Gradle 应用加 `tools/flclash-picker`），含 HandlerThread/MediaCodec/MediaPlayer/ServerSocket 生命周期；评审称本地手工跑过 spatial-measure 20 个、tracing-table 14 个、stereo-viewer 23 个 JVM + 14 个 androidTest，以及 `webspatial-react` 四组 Playwright（60 增量跨窗并发、IDB 故障注入、WebXR 生命周期、像素采样 ≥4.5:1 对比）。这些都不在绿色检查内。
- 影响：后续提交引入 Kotlin 编译回归、资源引用错误或 IndexedDB 同步回归，PR 检查仍绿；并行的兄弟分支合并时同样没有这层保护。
- 修复方向：加 Gradle job（JDK 17/21）对 `spatial-measure`、`tracing-table`、`stereo-viewer`、`echo-garden`、`perspective-postcards`、`orbit-courier/android` 跑 `./gradlew testDebugUnitTest` 并对含测试模块与 `tools/flclash-picker` 跑 `assembleDebug`；加 Node job 在 `examples/webspatial-react` 执行 `npm ci`、安装 Playwright Chromium 后跑 `npm run test:browser`（脚本已含 build 与 serve）；instrumented 测试保留手动/模拟器并在文档标注。

---

## 次要问题与细节（合并去重，按文件/模块分组）

### A. `internal/wireless/`（FlClash 交付链）

- **A1.【已核实】picker 轮询中 Shell 被 deadline 取消时误报"耳机离线"**：`internal/wireless/flclash_picker.go:150-153`，`client.Shell(waitCtx, check)` 返回 err 后无条件返回 `FLCLASH_PICKER_STATUS_UNAVAILABLE`（offline/transport 处置文案）；若 2 分钟超时恰在 Shell 在途时触发，应返回 `FLCLASH_PICKER_TIMEOUT`。现有测试只覆盖 tick 之间 deadline 触发（`flclash_picker_test.go:84`）。修复：err 分支先判 `waitCtx.Err() != nil`。
- **A2.【已核实】`findAPKSigner` 可相对 CWD 解析 SDK 根并可能直接执行 `apksigner.bat`**：函数实际在 `internal/wireless/flclash_picker.go:22-44`（正确性评审误标为 `flclash.go:22-44`）。`home, _ := os.UserHomeDir()` 忽略错误，home 为空时 `filepath.Join(home, "Library", "Android", "sdk")` 成为相对路径，glob `build-tools/*/apksigner*` 可能命中仓库内可执行文件；`runner.LookPath(path)` 对含分隔符路径直接判定可执行，随后 `flclash_picker.go:72` 用 `app.Runner.Run` 直接执行；循环接受 `apksigner.bat`，在 macOS/Linux 直接 exec 会 format error（作者机上 .bat 无执行位被跳过，属纵深防御）。修复：home 出错则跳过 home 派生根；优先无扩展名 `apksigner`；Windows 下 .bat 经 `cmd.exe /c` 或给出明确诊断。
- **A3.【已核实】picker 清理失败会把已成功的交付变成命令错误**：`flclash_picker.go:110-126` 的 deferred 清理在 3 秒清理 shell 失败时给命名返回 `resultErr` 赋 `FLCLASH_PICKER_CLEANUP_UNCONFIRMED`（`:118`），即使轮询已返回 `read_to_end`/`opened_and_closed`；调用方 `internal/wireless/flclash.go:96-102` 据此返回失败。修复：交付结果与清理警告分开（报告加 cleanup warning，不覆盖退出码）。
- **A4.【已核实】文档化的 picker helper 只有 debug 可调试变体**：`tools/flclash-picker/build.gradle.kts:12` 唯一 buildType 是 `getByName("debug") { isDebuggable = true }`，README 文档产物是 `assembleDebug`；交接依赖 `run-as dev.spacepro.privateprofile.qa`（`flclash_picker.go:91`），`pending.yaml` 可能含代理凭据。现有缓解充分（零权限、`allowBackup=false`、`usesCleartextTraffic=false`、umask 077/chmod 600、摘要校验后发布、Provider 侧 FlClash UID + 签名证书 SHA-256 钉扎、3 分钟净化、README 要求卸载）；残留风险是有 ADB 授权者在 2 分钟窗口 run-as/JDWP 读取。建议：出非调试 release 变体与专用 keystore，或在 README 明确"仅 ADB 临时 QA 工具"并保留自动净化。
- **A5.【已核实】picker 运行后谎报 `private_staging: "cleared"`**：`internal/wireless/flclash.go:97` picker 分支无条件 `state.PrivateStaging = "cleared"`；但 picker 用 helper 私有 `files/pending.yaml` 槽位，而 `readFlClashState`（`flclash.go:157-167`）检查的是 FlClash 外部目录 `/sdcard/Android/data/com.follow.clash/files/spacepro-import/profile-*.yaml`。此前跑过 `flclash stage`（无 `--picker-apk`）留下的旧文件仍在，新 picker 报告却称已清。修复：保留观测值 `state.PrivateStaging`，picker 结果用已有独立字段 `state.Picker`（结构体 `:17` 有 `Picker omitempty`）报告，或在 picker 流程显式列出/清理旧 staging。
- **A6.【已核实】`flClashDeviceError` 丢弃真实 ADB 失败原因与 remediation**：`internal/wireless/flclash.go:149-152` 把所有解析错误重建成固定文案"Select one online, authorized headset using an existing ADB transport."加 `--device` 提示，只保留 code；`ADB_NOT_FOUND`（应提示安装 platform-tools）、`DEVICE_OFFLINE` 也被说成多设备选择问题。修复：返回 `cli.AsCLIError(err)` 或包装原错，仅在 code 为 `MULTIPLE_DEVICES`/`FLCLASH_SELECT_DEVICE` 时追加选择提示。
- **A7.【已核实，安全 M4】遗留 `bootstrap --flclash-profile` 把含凭据 YAML 原样推入共享 Downloads 且称 "sanitized"**：`internal/wireless/bootstrap.go:244-254` push 到 `/sdcard/Download/FlClash-Sync/<basename>` 并回显路径，步骤详情写 "Staged a sanitized file in shared Downloads"（`:254`），flag help（`:272`）同样称 sanitized；而 `internal/wireless/wireless.go:54-75` 的 `validateFlClashProfile` 只拒绝 `/Users/`、`/home/`、`C:\Users\` 路径串和 PEM 私钥块，不检查/剥离 `password`、`uuid`、`cipher` 等代理认证字段。共享 Download 可被其他应用经 MediaStore/SAF 读取且文件残留。该路径早于本 PR，但 PR 改了其措辞并引入更安全的私有路径。修复：废弃/移除该 flag 或改走私有 staging/picker；若保留，解析 YAML 拒绝或脱敏已知密钥键，并在导入确认后删除副本；未真正脱敏前把 "sanitized" 改为如实描述。
- **A8.【已核实，安全 M3/意图 m2】`cast flv-check --idle-url` 接受任意主机且位于默认只读 MCP 集，构成 agent 可诱导的盲 SSRF 面**：`internal/cast/flv_check.go:46-49` URL 校验仅要求 http/https 与主机名非空；`:81` `cli.AnnotateReadOnly(cmd)`。本次从 head 干净构建实测 `spacepro mcp tools --json`（默认只读 39 项）包含 `spacepro_cast_flv_check`。请求本身有界（单次 GET、`CheckRedirect` 返回 `ErrUseLastResponse`、4s、2 MiB `LimitedReader`、TLS 校验、body 不回显），结果只暴露状态/字节/FLV 有效性，是低影响内网探测 oracle；对照 `internal/gaming/demo.go:89` 同类本地服务器命令显式 `AnnotateNoMCP`。修复：host 限制为回环/RFC1918/链路本地或当前 ADB 设备 wlan0 地址，任意主机需显式 `--allow-any-host`；或改为 NoMCP/写权限层；加拒绝公网主机的测试。

### B. `internal/cast`、`internal/xr`、`internal/mac`、`internal/gaming`

- **B1.【已核实，意图 m7】`cast flv-start --dry-run` 会被 `adb forward --list` 瞬时失败硬阻断**：`internal/cast/cast.go:390-393` 中 `active, err := check()` 先执行，随后 `if err != nil || active || dryRun { return active, err }`；`check()` 内 `ForwardList` 失败返回 `ADB_FORWARD_LIST_FAILED`（`:371-376`）。dry-run 本应是无副作用预览，ADB server 短暂不可用时规划命令直接失败。修复：dryRun 下把 list 错误视为 `active=false` 加 warning 并返回规划规则，冲突/属主检查只在真实运行执行。
- **B2.【已核实，安全 N3】cast JSON 仍序列化原始唤醒响应体**：`internal/cast/cast.go:137` `WakeResponse string \`json:"wake_response,omitempty"\``（最多 4096 字节）；默认 JSON 深度脱敏，但 `--no-redact` 会原样输出，分享现场报告可能带出会话细节/设备地址。修复：不再序列化原始 body（保留 `wake_status_code` 与解析后的业务 `code`），或仅内存持有。
- **B3.【已核实，意图 m1】`xr dock-status` 丢弃 SensorTest 出错时的 stdout**：`internal/xr/dev_perf_workspace.go:429-432` `camInfo, camErr := client.Shell(ctx, /system_ext/bin/SensorTest getcaminfo); if camErr != nil { camInfo = "" }`；`Client.Shell` 出错仍返回 stdout，兄弟命令 `internal/system/root_sensors.go:190` 用 `2>/dev/null || true` 保输出。固件非零退出但打印 `info:` 行时，dock 报告会误报 HAL ENUMERATION UNKNOWN、两个 DP 通道 NOT LISTED；`xr_test.go` FakeRunner 均 stub err=nil，未覆盖该路径。修复：使用返回 stdout（命令包 `2>/dev/null || true`），加 `CmdResult{Stdout: info 行, ExitCode: 1}` 表测试断言空名 DP 模式仍被分类。
- **B4.【已核实，意图 m5】SensorTest 行解析正则与夹具在两个包重复**：`internal/system/root_sensors.go:169` `reSensorLine` 与 `internal/xr/dev_perf_workspace.go:413` `reCamInfoLine` 当前完全相同（空第六字段用 `([^,]*)`），三处夹具行重复；两处角色分类逻辑不同（system 有完整 `classifySensorRole`，xr 硬编码模块 ID 2097152/4194304）。固件字段再变需改两处且可能漂移。修复：抽共享解析器（如 `internal/adb.ParseCamInfoLines` + DP 模块常量），两边与测试共用。
- **B5.【已核实，意图 m8】`mac display-check --stream-status` 把 osascript/JSON 失败塌缩成"无模式列表"**：`internal/mac/display_check.go:249-252` `res, err := runner.Run(ctx, "/usr/bin/osascript", ...); if err != nil || json.Unmarshal(...) != nil { return nil }`；报告随后显示 `mode_list_available: false`，与显示器真的没有模式列表不可区分，命令状态仍 ok/partial（MDM 拦截 osascript 或自动化权限拒绝场景）。修复：返回结构化 `mode_probe_error`/warning 并渲染提示，system_profiler 数据保留。
- **B6.【已核实，正确性 #12 + 安全 M2】`gaming demo` 监听失败丢失原因且 remediation 恒为 `--port 0`**：`internal/gaming/demo.go:169-172` `net.Listen("tcp4", net.JoinHostPort("127.0.0.1", port))` 失败返回固定 `DEMO_LISTEN_FAILED` 与 "Use --port 0…"，不带原始 err；用户已传 `--port 0` 时提示仍错误。同文件 `:182` `http.Server{Handler: http.FileServerFS(web.FS()), ReadHeaderTimeout: 5*time.Second}` 无 Host 白名单与安全响应头。修复：`.WithCause(err)` 并按 `port != 0` 定制提示；补 Host 校验与 `X-Content-Type-Options`/CSP 等头（与 H2 一并处理）。

### C. CI、供应链与文档

- **C1.【已核实，安全 N1】CI action 钉可变主标签；React starter 无 lockfile**：`.github/workflows/ci.yml:17,49,71` `actions/checkout@v4`、`:19` `actions/setup-go@v5`、`:51` `actions/setup-node@v4`；`examples/webspatial-react` tree 中无 `package-lock.json`，依赖用 caret。workflow 已设 `permissions: contents: read` 且无 secret，影响有限。修复：action 钉完整 commit SHA；提交 lockfile 并在 CI 用 `npm ci`。
- **C2.【已核实，安全 N4】零泄漏门禁不覆盖图片像素/元数据**：`scripts/zero-leak-audit.sh:37,43` 用 `grep -HnE -I`/`git grep -nE -I`，`-I` 跳过二进制。本次 15 张新图经安全评审人工目检干净（合成渲染、桌面截图、公有领域 NPS 照片与生成插图），但未来截图可能在像素/EXIF/XMP 泄露 PII 而门禁不拦；Mac 测试夹具已用 TEST-NET 文档段与 `fixture-serial-omitted`。修复：加图片元数据扫描（`sips`/`exiftool`/`strings` 查 `/Users/`、GPS、作者）或 OCR，或在 PR 模板加截图 PII 清单。
- **C3.【已核实，意图 m4】README 中文工具数与代码/英文说明矛盾**：`README.md:5` 中文介绍写"Go 静态 CLI 与 **64 项工具**的 MCP 服务"，而同文件 `:19`、`:117` 写 68 MCP tools / 39 read-only。本次从 `564f960` 干净构建实测 `mcp tools --allow-write` count=68、默认只读 count=39。修复：中文句改为 68/39 或去掉硬编码数字；加一个 README 计数与 `spacepro mcp tools` 输出对齐的小 CI 检查。
- **C4.【已核实，意图 m6】空间开发指南的任务双窗行错链 Compose starter，且 WebView 渲染表述过满**：`docs/SPATIAL_DEV_ROUTES.md:87` 表格行"APK 由原生宿主注册第二个 `WindowContainer`，携带当前任务标识打开…"链接到 `examples/spatial-compose-kotlin/.../Main.kt`，但该 starter 第二窗是固定计数/检视侧窗，无任务 ID/session 参数；同段 `:80` 称 Web App Runtime、PICO Browser、应用内 WebView"共享 Chromium，并支持系统统一渲染、自然输入和手柄输入"，虽后句补充 WebSpatial API 仅由 Web App Runtime 提供，仍会误导开发者在普通 WebView/Browser 里调 WebSpatial。修复：给 starter 第二窗加 task-id extra/query 并在标题显示，或把该行改写为"链接演示固定 id 多窗机制，任务携带需自行实现"；限定"Chromium 共享不等于 Browser/WebView 提供 WebSpatial 系统窗"。
- **C5.【已核实，UIUX n1】en-US 文案用英式拼写**：`examples/webspatial-react/src/i18n/messages.ts:36` 的 en-US 块中 `sceneHint: 'Choose a colour for the sphere and cube.'` 与 `spatial: 'Spatial shapes · Unlit colour'` 用 "colour"（键名已是 color）。改为 "color"。

### D. `examples/stereo-viewer/`（Parallax Studio，Kotlin）

- **D1.【已核实，正确性 #10】中断后快速恢复可能用旧 `positionMs` 造成回跳**：`ViewerController.kt:302` `togglePlay` 的 `from = if (playing && audioActive) mediaTime() else positionMs`；`audioInterrupted` 已把准确时钟存入 `anchorMs` 并请求精确帧，若用户在 worker 帧落地前快速点 Play，会读较旧的 `positionMs`。修复：`interruptedAudio` 置位时用 `anchorMs`。
- **D2.【已核实，正确性 #11】`PlaybackSize` 单个 `promotionCost` 槽会在跨级降级后丢失按级重试闸门**：`PlaybackSize.kt:15-16` `promotionCost=0.0` 单槽、`retryBelow` 初始全 `Double.POSITIVE_INFINITY`；降级时 `retryBelow[level-1] = promotionCost*0.82` 后立即 `promotionCost=0`（`:51-53`），升级时 `promotionCost = mean` 覆盖上一级成本（`:63-64`）。序列 3→4 升级、4→3 降级后再 3→2 降级，因槽已清零，`retryBelow[2]` 不更新（保持 +Inf），2→3 升级的"必须明显更快"闸门失效。修复：改为 `promotionCostByLevel[level]` 按目标级保存。
- **D3.【已核实，UIUX m1】设置轨道在默认窗内溢出且无滚动提示，最新样片组在折叠下方**：`ViewerScreen.kt:114-115` 分屏时面板宽 316dp 且 `verticalScroll` 无滚动条/渐隐；`Adjustments` 内各组间距仅 8dp（`:230`），四个组加滑块/按钮在 1040×740dp 默认窗内超高；`parallax-studio-adjustments.webp` 底边裁切样片行即为实证。修复：统一 16-24dp 组节奏、样片按钮压缩换行、加底部渐隐/滚动指示或把"内置样片"上移；真机验证 gaze 滚动长轨道。
- **D4.【待核实，UIUX n4】TabBar 标签可能被无障碍双重播报**：`examples/spatial-compose-kotlin/.../Main.kt:215-260` 每个 PICO `TabBar` 项同时设置 `Icon(contentDescription = copy.tabLabels[…])` 并渲染 `Text(copy.tabLabels[…])`；若 SDK 不合并项语义，TalkBack/无障碍会念两次标签。需在无障碍树确认；若重复，图标去掉 contentDescription（保留支撑 Text）。

### E. `examples/spatial-compose-kotlin/`（Compose starter）

- **E1.【已核实，UIUX m5】语言切换仅会话内、状态文案不像切换确认**：`SpatialStarterController.kt:22` locale 恒从 `ZH_CN` 起；`toggleLocale`（`:95-98`）只改内存并把 `statusText` 设为 `copy.statusLocaleSwitched`（中文块为"简体中文"、英文块为"English"，即新语言自身名称）；`restoreAppearance`（`:41-44`）只恢复 `opaqueSurfaces` 并持久化（`:32-35`）。切 English 重启回到中文，而启动器名 `@string/app_name` 随系统 locale；React 版则持久化 locale 并同步 detached 窗。修复：locale 存入同一 SharedPreferences 并在 restore 时恢复；状态文案改为"已切换为英语/已切换为简体中文"；若要启动器名跟随应用内语言，接 Android 每应用 locale API，或在 README 说明开关只覆盖应用内文案。
- **E2.【已核实，UIUX m6】旧"云晶/Cloud Crystal"模板字符串无引用仍打包**：`app/src/main/res/values/strings.xml`、`values-zh-rCN/strings.xml`、`values-en/strings.xml` 仍含 `heading_workspace="云晶空间工作台"`、`subtitle_spec`（含 "PICO Spatial Compose 6.3.4 · … · 零悬停震动"）、`inspector_title="Subwindow 空间检视侧窗"`、`volumetric_title="Volumetric 立体伴随容器"`、`status_ready="共享空间已就绪 · 云晶玻璃"` 等；`git grep R.string` 在 `app/src/main/kotlin` 零引用，仅 manifest 用 `@string/app_name`（本 PR 对这三个文件只改 app_name 行）。APK 内并存两套中文词汇，未来通知/系统面接线会暴露内部模板术语。修复：删除无引用键，或改写为新简化文案供系统面使用。
- **E3.【已核实，UIUX m7】注册的 Volumetric 立体窗没有可达入口**：`Main.kt:66` 定义 `VOLUMETRIC_BOX_ID = "SpaceProVolumetricDemo"`，`:82` 注册 `WindowContainer(id=…, form=Form.Volumetric, …)` 渲染"立体窗/这是可单独打开的辅助窗口。"（`StarterStrings.kt:69-70`）；全模块该 id 仅出现在声明与注册两处，没有任何 opener；README 与 `docs/SPATIAL_DEV_ROUTES.md:87` 却把第二窗/立体窗作为教学模式介绍，README 还称减少透明开关会 restyle 立体窗。修复：在 MULTIWIN tab 加入口经 SDK 窗口路由打开该容器，或移除容器与文案；若为 host/pico-cli 路由，在 README 写明确切启动命令。
- **E4.【已核实，UIUX n2】检视器指标用双空格在非等宽字体伪造列对齐**：`i18n/StarterStrings.kt:63-65` `"计数  $commits\n试听次数  $cues\n声音文件  ${…}"`。改用 `Row`/`Column` 布局或 tabular-nums（React 版已用 `font-variant-numeric: tabular-nums`）。
- **E5.【已核实，UIUX n3】两个 web manifest 字节相同且一个无引用**：`examples/webspatial-react/public/app.webmanifest` 与 `public/manifest.webmanifest` 的 git blob sha 均为 `9127671bd474b91db0e220ef937147770073ddb4`；`index.html:8` 只 `<link rel="manifest" href="/app.webmanifest" />`。若运行时自动发现 `/manifest.webmanifest`，在 README 注明；否则删除重复文件防漂移。
- **E6.【已核实，UIUX n5（降级为可选打磨）】强制不透明样例禁用态对比度**：`examples/webspatial-react/src/styles.css:406-414` 为 `color:#5d6861; background:#e4e9e5`。按 WCAG 相对亮度核算对比度约 4.7:1，对 15px 正文已过 AA（4.5:1）；原评审"约 4.5:1、临界"略保守。可选加深文字到 `#4d5750` 留余量，不阻断合并。
- **E7.【已核实，UIUX n1】旗舰 Compose 应用强调色/token 各自为政**：starter `AccentSurface=#303C37`（`SpatialTokens.kt:53`）、Point Ruler `Teal=#14645D`（`RulerApp.kt:72`）、Tracing `Jade=#1B6458`（`TraceControls.kt:57`）、Parallax `Selected=#31586A`（`ViewerScreen.kt:50`），各带私有玻璃/墨色值。白色液态玻璃材料语言一致，但"kit"应有共享 token 模块加每 app accent 槽位，防止规范漂移（与 M5 同一修复方向）。

### F. `examples/tracing-table/`（Tracing Table）

- **F1.【已核实，UIUX m2】错误与权限失败用中性灰色 Polite 文本，无错误色/断言播报；看漏倒计时无 miss 反馈**：`TraceControls.kt:254-256` `Feedback` 统一 `color = MutedInk (#455E58)`、17sp、`LiveRegionMode.Polite`；失败串如 `TracingApp.kt:109`"需要空间数据权限。再次点「标定纸面」可打开系统应用设置。"与普通状态同样式；`TraceTracking.kt:65` `val hit = target ?: return false` 在未对准纸面时静默。对照 Parallax 有 danger 色（`ViewerScreen.kt:173-175` `#863F39`）、Point Ruler 权限错误换正文并给"应用设置"按钮（`RulerApp.kt:121-135`）。明亮 passthrough 房间里低对比灰句可能被当成按钮无反应。修复：错误样式（danger ink/图标、`LiveRegionMode.Assertive`/`role=alert`）、权限拒绝给直达设置动作、补"未对准有效纸面，请重新瞄准"miss 文案。

### G. `examples/perspective-postcards/`（Perspective Postcards）

- **G1.【已核实，正确性 #7】原生导出在 PNG 被拒时静默失败，且数 MB 写盘在主线程**：`app/src/main/kotlin/dev/picospace/postcards/MainActivity.kt:53-56` `@JavascriptInterface fun savePostcard(encoded, level)` 中 `PostcardPng.decode(encoded) ?: return` 无任何回调/Toast；`PostcardPng.kt:9-17` 硬门限（长度 16..7,000,000、必须 1600×1000、`image/png`）。JS 侧 `web/game.mjs:204-206` 调用桥后拿不到成功/失败信号。快乐路径尺寸与导出器一致（`web/scenery.mjs:337-339` 为 1600×1000），但任何解码/边界拒绝或未来画布尺寸变化都会让"导出"无反馈。另 `onActivityResult` 在主线程同步 `contentResolver.openOutputStream(uri).use { it.write(bytes) }`（`MainActivity.kt:82`），可卡保存回调（保存成功/失败已有 Toast，`:84`）。修复：加 `@JavascriptInterface` 结果回调或 decode 失败 Toast；写盘放后台 executor 再回主线程 Toast。

### H. 三个回环静态服务器与 Go 预览服务器（安全/正确性合并簇）

- **H1.【已核实，安全 M1 + 正确性 #14】Echo Garden/Postcards 服务器头部读取无上限、线程队列无界、关闭竞态泄漏 socket（本地 DoS）**：
  - `examples/echo-garden/app/src/main/kotlin/dev/picospace/echogarden/LocalGameHttpServer.kt`（首选端口 18742，`:195`）与 `examples/perspective-postcards/app/src/main/kotlin/dev/picospace/postcards/LocalGameHttpServer.kt`（18746）都绑定回环（好），但：请求头循环用无上限 `BufferedReader.readLine()` 读到空行（echo `:97-105`），对端每 <5s 发一字节可长期占住 worker；线程池分别为 `newFixedThreadPool(3)`（echo `:56`）与 `newFixedThreadPool(1)`（postcards `:56`），均为无界队列；只有读 `soTimeout=5000`（echo `:86`）无写超时；`acceptLoop`（echo `:82-92`）中 `workerPool?.execute { handleClient(client) }` 在 `stop()` 把 pool 置 null 后不关闭已 accept 的 client，execute 抛 `RejectedExecutionException` 时 catch 也不关闭 socket。
  - Android 与所有已装应用共享回环网络命名空间、端口固定可预测；Postcards 单 worker 遇到慢/不读客户端会队头阻塞全部资源请求，WebView 永久白屏直到 force-stop。属本地可用性问题（服务器仅 GET/HEAD 静态资源且有遍历检查）。
  - 修复：照搬 orbit 模式（见 H2），加头部硬上限、有界线程池与拒绝策略、拒绝时关 socket、连接数/总 deadline。
- **H2.【已核实，安全 M2】两 Kotlin 服务器与 Go demo 不校验 Host、不发安全头（DNS-rebinding/iframe 边界缺口）**：echo/postcards 的 `writeResponse` 只发 `Content-Type/Content-Length/Cache-Control/Connection`（echo `:169-176`），`handleClient` 不检查 Host；`internal/gaming/demo.go:182` 的 `http.FileServerFS` 同样无 Host 白名单/安全头。当前跨源读受同源策略阻挡、JS 桥只在应用 WebView 的回环源内，直接影响限于公开资源与游戏源 storage/iframe 嵌套；但 DNS-rebinding 或未来新增端点会放大。同仓 `examples/orbit-courier/android/app/src/main/kotlin/dev/spacepro/orbitcourier/LocalGameServer.kt` 已是加固范式：8192 字节头部上限逐字节累积（`:48-56`）、`ThreadPoolExecutor(2,4,…,ArrayBlockingQueue(12))` 且拒绝时 `client.close()`（`:26-27,:38-40`）、`soTimeout=2500`（`:45`）、Host 必须等于 `127.0.0.1:$port`（`:63,:66`）、响应含 `X-Content-Type-Options: nosniff` 与严格 CSP（`frame-ancestors 'none'` 等，`:74-77`）。修复：三个服务器统一移植该模式，Go demo 加 Host 校验与基础头；可选给 WebView URL 加每会话随机 token。
- **H3.【已核实，正确性 #13】两个游戏服务器路径消毒把 `+` 解码为空格，且消毒器无直接单测**：echo（`LocalGameHttpServer.kt:199`）与 postcards（同位置）都用 `URLDecoder.decode(rawPath, "UTF-8")`，`+`→空格；遍历/NUL/反斜杠/空段/`.` 检查健全，捆绑资源名不含 `+`，当前无实际突破。orbit 版 `LocalGameServer.kt:95` 已在解码前 `.replace("+", "%2B")`。修复：两副本对齐 orbit 写法，并补编码 `..`/`%00`/`+` 消毒单测（这些 sanitizer 目前无直接测试）。

### I. `examples/webspatial-react/` 与 `examples/webxr-webspatial/`（Web  starter）

- **I1.【已核实，正确性 #6/意图 m3】React 计数 hook 无 IndexedDB `onclose/onversionchange` 回退**：`examples/webspatial-react/src/useCounter.ts` 连接成功置 `mode='shared'`（`:104`），全文件无 `onclose/onversionchange`；连接被外部关闭（WebView 存储回收、他标签删库、运行时驱逐）后所有 transact reject，`changeCounter` 置 `writeFailed=true` 并永久返回 false，不转入 hook 已实现的 `'local'` 模式（`:150-152`），UI 一直显示"更改未保存"，只能刷新。现有 Playwright 只注入单次 `put` abort。修复：注册 `db.onclose/onversionchange`（关句柄、清 `database.current`、`setMode('local')` 或尝试一次重连），local 模式持久化到 localStorage，并加"关闭 IDB 连接后计数仍可用"的浏览器测试。
- **I2.【已核实，UIUX m3】React 文字/静默控件缺 hover 与按压反馈**：`examples/webspatial-react/src/styles.css:48-49` `.sp-quiet, button.sp-link { background: transparent }`、`:135` `.sp-edit { … background: transparent }`、`summary` 仅有 cursor/字形变化；全局 `button:where(:hover:not(:disabled)) { background:#e3e6e1 }`（`:45`）因 `:where()` 零特异性，整体选择器特异性只等于类型选择器，输给类规则。受影响控件：头部语言切换（`App.tsx:133-137`）、编辑名称（`DetachedInspector.tsx:24-27`）、独立查看（`App.tsx:159`）、查看空间几何体（`App.tsx:180-181`）。look+pinch 下 hover/gaze 态是主要预选确认，无反馈会增加误捏合；键盘焦点环（`:415-419`）保留。修复：加 `:hover:not(:disabled)`/`:active` 背景（如 `rgba(35,44,39,.06)`→`.10`）与轻微按压缩放。
- **I3.【已核实，UIUX m4】WebXR probe 页深色描边并重复/漂移共享 token**：`examples/webxr-webspatial/index.html:24` `main { … border: 1px solid rgba(37,41,43,.17); … }`，是 starter 家族唯一黑边（React 窗 `border:0` 加柔影，Compose 用白色 EdgeLight 渐变边）；内联 token（`:12` 墨色 `#252928`、`:33` accent `#303c37`、`:35` 焦点 `#216549`、60px/16px）重复 `webspatial-react/src/tokens/spatial-tokens.css` 且焦点绿已偏离共享 `#164e42`。修复：换柔影/白高光边，web 示例共享一份 token 样式或 CSS 变量。

---

## 已核对无误、无需改动的重点（四份评审的正面结论，摘要）

- Go 新解析器/防护（FLV 标签扫描、ffmpeg 元数据/RMS 分析、MLO Wi-Fi 解析、display-stream 日志关联、APK 摘要校验、cast 转发属主竞争）防御充分、有 race 测试；评审复跑七个变更包 `-race` 全过。`flv-check` 契约（4s/2MiB/单次请求/不跟随重定向/严格 FLV 边界）与 cast 属主逻辑（USB 设备校验、serial+local+remote 匹配、`--no-rebind` 与竞态复查、唤醒 `code==0` 对齐 12 月 4 日真实记录）经代码与测试核对成立。
- React 多窗计数器的原子 read-modify-write 事务、revision 排序、BroadcastChannel + storage/focus/visibility 刷新设计 sound；60 增量并发与失败/草稿/重载 Playwright 路径真实存在（本次未重跑）。
- 安全姿态整体强：新监听器全部绑回环；路径消毒拒绝 `..`/空段/NUL/反斜杠；生产 Go 无 `InsecureSkipVerify`；FlClash picker 有签名钉扎、调用方 UID/包名校验、nonce、原子发布、摘要校验、延迟清理；CLI JSON 默认深度脱敏；Android `allowBackup=false`、权限最小化、WebView `allowFileAccess=false`/`allowContentAccess=false` 且桥输入正则校验；零泄漏审计与 GitGuardian 通过，全 diff 无密钥/PII（`PrivateProfileProvider.java:23` 的 64-hex 是官方 FlClash 签名证书指纹信任锚）。
- 测试数量声明与树一致（Orbit 19、Echo 9、Point Ruler 20 JVM、Tracing 14 JVM、Parallax 23 JVM+14 androidTest、React 四组 Playwright）；`docs/media` 15 张图经人工目检无泄露；codeload 产物与挑战码等交付物核对一致（细节略）。

## 与用户要求的差距

1. **实机验收证据（阻断 B1）**：验收线要求默认中文加完整截图/交互视频（尽量 VR 实机感）。当前 PR 的新视觉全部是渲染/桌面捕获；正文的实机验证文字没有配套影像，Parallax 可听音频路径明确未测，Compose starter 自身 UI 也无截图/录像。
2. **默认中文/多语言（M3）**：两个 Web/Compose starter 与三个网页游戏达标，但三个旗舰原生 app 未一致达标——Point Ruler 默认英文资源、Tracing 仅中文无英文、Parallax 随系统且无切换；Compose starter 的语言选择不持久（E1）。PR 正文只承诺三个 starter 的中文标签（与代码相符），但 PR 把三个中文渲染的原生 app 作为旗舰交付展示，整体 i18n 要求覆盖它们。
3. **验收自动化（M8）**：Kotlin/Android 测试与 React Playwright 不在 CI，"本地全过"对后续提交和并行分支没有保护；当前绿色 CI 不编译约 2,400 行新 Kotlin。
4. **演示现场风险（M1/M2/M4/M5/M6/D3/F1/G1）**：音频恢复死路、存档清零、一键重置、间距误触、过期主图、轨道折行、错误无反馈、导出静默失败，都是演示或真实使用中可能被直接触发/看到的问题；质量分布明显是 Go/CLI 侧高、Android/web 新子系统弱。
5. **文档与契约漂移（C3/C4/E2/E3/I3/M7）**：README 中文工具数过期、开发指南错链任务双窗范例、Compose APK 残留旧术语资源与不可达立体窗、WebXR token 漂移、玻璃 token 与"半透明"契约矛盾。

## 建议的修复顺序（交给执行者 Codex）

按"先堵真实功能/数据损伤，再补验收与门禁，最后打磨与文档"排序；每步独立可提交、可测试。

1. **M2 Echo Garden checkpoint 回退**（改动最小、数据丢失最直接）：改 `examples/echo-garden/web/app.mjs:162` 参数缺失/非法回退 checkpoint + clamp，补测试。
2. **M1 Stereo 音频永久失败恢复**：区分永久失败与瞬时中断，播放错误走 `failedAudio + closeAudio` 静默时钟或下次 Play 重建；加 fake factory 控制器测试；顺带修 D1（`interruptedAudio` 时用 `anchorMs`）。
3. **M4 Compose 重置二次确认**：对齐 React dialog 或 armed 再点确认态，确认后才 reset/关窗/危险触觉。
4. **M3 i18n 统一 + E1**：Point Ruler 默认中文 + `values-en`；Tracing 文案外置双语或加切换；Parallax 默认策略/应用内切换；Compose locale 持久化与确认文案；加 locale 解析测试。
5. **M5 Tracing 间距与 F1 错误反馈**：`Actions` 换 ≥16dp 共享 token、退出加 24dp 分离；错误样式/Assertive/设置直达/miss 文案；E7 共享 accent token 方向可同步立项。
6. **M8 CI 门禁**：加 Gradle `testDebugUnitTest`/`assembleDebug` job 与 React `test:browser` job；先让现有手工测试进 CI（会先暴露 Kotlin 编译问题）；C1 action SHA 钉扎与 lockfile 可同批。
7. **B1 实机证据 + M6 截图更新 + D3 轨道**：在带 Space Pro 的环境按清单截图/录屏；先修 D3 轨道溢出与三样片布局，再重渲染替换 `parallax-studio-adjustments.webp`；证据按实机/渲染分区写进 PR 描述。无设备则显式声明视觉验收待补。
8. **M7 玻璃 token 决策**：选真透明（alpha 0xCC–0xE6 + SDK 模糊）或改名为 SolidSurface 并修正契约/README；加 token alpha 测试；用第 7 步实机截图验收。
9. **H 回环服务器加固簇**：两个 Kotlin 服务器移植 orbit 范式（头部上限、有界队列+拒绝关 socket、Host 白名单、nosniff/CSP、写超时、`+` 编码与消毒单测）；Go demo 加 Host/安全头（B6 后半）。
10. **Go 侧小修批量**：A1 picker 超时分支、A5 PrivateStaging 独立字段、A6 设备错误透传、B1 cast dry-run 顺序、D2 PlaybackSize 按级成本、B3 dock-status stdout、B5 display-check 错误结构化、A8 flv-check host 限制/MCP 层级、A7 bootstrap 共享 Downloads 处置、A2 signer 路径/.bat、A3 cleanup 警告分离、B2 wake_response 停止序列化、B4 SensorTest 解析器抽共享。
11. **Web/Android 体验批量**：I1 useCounter onclose + localStorage 回退 + 测试、I2 文字控件 hover、I3 WebXR 边框/token、G1 Postcards 导出反馈与后台写、E2 删旧字符串、E3 立体窗入口或移除、E4 指标对齐、E5 manifest 去重、E6 对比度可选、D4 无障碍播报待真机树确认。
12. **文档/审计收尾**：C3 README 计数、C4 routes 措辞、C5 colour 拼写、C2 图片元数据扫描/PR 清单、A4 picker debug 标注或 release 变体。
13. 每批完成后运行对应验证：`go vet ./... && go test -race ./...`；三个游戏 Node 逻辑测试；`npm --prefix tools/spatial-lint test` 与 `node tools/spatial-lint/cli.mjs --strict examples/`；各 Android 模块 `./gradlew testDebugUnitTest`；`examples/webspatial-react` 的 `tsc --noEmit` 与 `npm run test:browser`；最后更新 PR 描述证据分区，并在本文件把对应条目标记为已修复/已复核。
