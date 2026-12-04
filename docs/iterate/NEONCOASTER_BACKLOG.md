# NEONCOASTER_BACKLOG — Neon Coaster XR 可直接开工待办清单

- 生成日期：2026-12-04。合并来源：同次只读侦察四份报告 `arch.md`（架构与构建现状，结论 1–19）、`ux.md`（界面交互评审 20 条建议 + 空间特性速查）、`parity.md`（功能对齐 A1–A15 缺口 + B1–B8 空间能力建议）、`release.md`（发布就绪 23 条结论 + U1–U9 本人事项）。
- 目标仓库：`neon-coaster-xr`（下称 NC 仓），基线分支 `feat/station-boarding`，HEAD `a82d811`（与远端同名分支一致 = PR #1 head，状态 OPEN/MERGEABLE，工作树干净）；`main` 停在 `65be2f8`，分支领先 11 个提交。
- 本清单位于 kit 协调仓 `pico-space-pro-kit-claude` 的 `docs/iterate/`；六个工作分区的代码改动全部在 NC 仓各自的 git worktree 内进行（见第三节），本文件不属于 NC 仓。
- 本文为公开可发布工作文档：不含 IP 地址、设备序列号、签名指纹、内部主机名或群名、人名、令牌/密钥；代码路径一律使用 NC 仓相对路径；本机验收材料目录与私有意图地图的内部细节只写「见私有笔记」。
- 编号规则：T01 起顺序编号；P0 = 阻断参赛/发布窗口或已知硬失败，先做；P1 = 核心体验与赛规对齐；P2 = 增强、探索与打磨。工作量 S（≤0.5 天）/ M（1–2 天）/ L（3 天以上或跨多文件/依赖真机）。
- 需求编号列引用侦察条目号（`arch13`、`ux8`、`parityA7`、`parityB2`、`release17`、`releaseU6` 等）与私有意图地图编号（C2/C3/C4、R3/R7/R8、DoD3/DoD8、H1、X1/X9；原文在私有笔记）。
- 时间窗口（公开赛事信息，侦察时点 2026-12-04）：Space Program 报名+交件截止 2026-12-19 09:00（UTC+8）；线下真机测试期 2026-12-04 至 12-18。

## 一、现状一页纸

### 1. 已经做到的（底座可复用，勿重造）

1. **双形态单仓架构干净、Android 侧零原生 XR SDK**：`game/` 是 TypeScript 5.8 + Vite 6 + Three.js r174 + Vitest 3 的纯 WebXR 游戏（TS 源码约 1.2 万行，四个测试文件共 1,337 行）；`android/` 是 Kotlin 2.1.20 + AGP 8.13.2 + Gradle 8.13 的 WebView 壳 + 自研回环静态服务器，依赖仅 androidx core-ktx/appcompat 与 JUnit。分层清晰：`game/src/core/`（引擎/输入/音频/HUD/i18n/舒适）约 3.25k 行、`game/src/worlds/` 约 6.9k 行、`game/src/audio/` 约 1.29k、`game/src/modes/` 781；Android 主代码 519 行加测试 61 行。
2. **本机最快检查与 CI 全绿**：`npm run typecheck`（tsc --noEmit）退出 0；`npm test` 4 文件 44 用例全过（物理能量守恒/G 力边界、舒适、路线几何与 draw-call 预算、样条）；Android `LocalGameHttpServerTest` 3 用例离线 BUILD SUCCESSFUL（需显式 JDK 21 与本机缓存 SDK 35）。PR #1 head 的 CI 三作业（Web typecheck/test/build 并上传 game-dist；Android testDebugUnitTest+lintDebug+assembleDebug 及 APK 内离线包/arm64/16KB ELF 对齐/R1001 三层 1024 图标校验；零泄漏密钥与禁带二进制审计）全部 SUCCESS；两个外部自动检查通过，两个 AI 评审跳过。
3. **回环服务与 WebView 安全边界基本正确且有单测**：回环服务仅绑回环地址、首选端口被占退化为随机端口；`sanitizePath` 拒绝 `..`/`.`/空段/反斜杠/NUL 并把目录映射 index.html（有单测）；accept/worker 均为 daemon 线程、客户端 5s soTimeout、`Connection: close`、`stop()` 关 ServerSocket 并 shutdownNow。WebView 对非回环 host 拦截、权限请求仅对回环 origin 授予；网络安全配置全局禁明文、仅回环与 localhost 放行；WebView 设 `MIXED_CONTENT_NEVER_ALLOW`、`LOAD_NO_CACHE`。
4. **前端生命周期与资源清理成体系**：主循环 `renderer.setAnimationLoop` 且 dt 钳制 0.001–0.05s；XR session 的 visibilitychange/end 监听在 end 时移除并校验 session 身份；换线挂载前 `activeWorld.dispose()`；`engine.dispose()` 级联 input/HUD/vignette/audio/world/beam geometry/material/renderer；fxPool、音乐合成器、音频引擎均有 dispose 与 disposed 标志；XR 指针 DOM/window 监听在 dispose 移除。
5. **长稳与遮挡修复有受控证据**：独立无头窗口连续 365.9s、21,765 个绘制间隔合计 362.7s、平均 60.00FPS、最慢 16.8ms、>50ms 与 >100ms 间隔均 0、WebGL 上下文丢失 0、页面异常 0；四次重入潮汐路线后几何/纹理/程序资源计数稳定。XR 被 `visible-blurred`/`hidden` 遮挡时 VR 与 AR 均立即暂停并静音、遮挡时输入无效、重新可见仍停在原处；48kHz 离线音频图四段峰值 0.2275/0/0/0.2272 复验通过；遮挡修复新增 107+36 行舒适测试且本机 9 例全过。
6. **内容与功能底座已成型**：三条路线（雨线城/Rainline City、魔导城堡、潮汐邮路/Tidepost Run）+ 4 玩法模式 + localStorage 排行榜 + 9 个解锁称号 + 中英 i18n；VR 双目渲染、MR 透视透明背景、深度测试与磁吸瞄准；转弯收窄视野、舒适暗角、`prefers-reduced-motion`；按钮 min 56px、focus-visible、forced-colors；键盘/手柄/触摸/头部中心凝视兜底多输入均有工程化。潮汐线的扫描岩材+法线、蓝潮洞、车头明信片三戳与集齐 toast 是全项目完成度最高、最接近大厂独立游戏的片段。
7. **发布工程与授权底座已有一半**：CI 断言 APK 含离线 web 包、arm64、16KB 页对齐、R1001 三层 1024 图标；Three.js MIT 许可已入 `game/public/licenses/three.txt` 与离线包 licenses 目录；CC0 海岸素材（Blender+Pillow+Poly Haven 钉版脚本 `scripts/build-coaster-world.py`）与 Lucide 图标许可逐项复核，外部素材缺失时可降级运行。
8. **真机历史证据与 PR 说明存在**：含回站声音修复的构建曾在实体头显后台原位更新并整包读回：哈希匹配、签名身份一致（同为 debug 证书）、启动入口解析、焦点/热状态保持、未授运行时权限；旧包回滚 APK 留存。PR #1 描述满足「详细说明+截图+视频」，覆盖三路线、改名存档兼容、遮挡暂停静音、APK 哈希读回、测试数与头显截图/演示视频，并显式列出未测项；README 性能口径诚实（明确 72–90FPS 仅设计目标、头显持续帧时未测）。

### 2. 哪里不行（按阻断程度排序）

1. **发布描述文件与云打包结构是已知硬失败**：`android/vibelab.yaml` 是自由形态草稿，工作流预检已知 16 个枚举/格式 FAIL（`category: Games`、8 个自由 `tags`、`version.name: "V0.1.0"`、`tech_stack`、`ai_tool`、`ai_model` 等）；仓内无校验器，16 条明细尚未用官方校验器复跑。Vibe Lab Android Spatial 云打包要求仓库根可运行 `./gradlew assembleRelease`、一个应用模块出一个 APK、提交完整 40 位 commit、云端统一 JDK17/Gradle 8.13/AGP 8.13.x 签名；本仓 Gradle 工程在 `android/` 子目录、仓库根无 gradlew，且 `game/dist` 与 `android/app/src/main/assets/web/` 均被 gitignore，云端构建拿不到离线游戏资产。
2. **release 挂 debug 签名、无长期 keystore**：`android/app/build.gradle.kts` release 块硬编码 `signingConfig = signingConfigs.getByName("debug")` 且 `isMinifyEnabled = false`；头显现装包均为 debug 签名。商店/云打包虽由平台统一签名，但自有长期 release keystore 与升级签名链尚未配置，需用户本人生成并离线保管。
3. **「2077」IP 收口只完成用户可见文案层**：可见名已改雨线城/Rainline City 并保留旧称号存档映射，但公开仓仍跟踪改名前带 2077 品牌的媒体（`docs/media/neon-coaster-xr-poster.png` 等 5 张旧媒体，直接看图确认含「霓虹夜城 2077」标题与旧版密集按钮 HUD）；GitHub 仓库公开描述、v0.1.0 Release 正文与附件（旧两路线旧名包，与当前仓库横幅字节不同）、`android/vibelab.yaml` 的 `Cyberpunk` 标签、初始提交信息、内部 track id `nightCity2077`（类型联合、深链示例、scheme 白名单与桥接兜底默认值、世界文件名、随机种子与存档）均未收口；雨线城实机仍有赛博梗招牌。未获第三方商业授权、未做商标检索；赛事要求创作者 IP 权利保证，私有意图地图 R8/C4 要求参赛/上架前替换旧媒体并评估内部 id 与历史。
4. **比赛硬门槛的同版真机验收缺口**：桌面/无头证据充分但不能替代头显；设备已读回的安装包是 12-04 凌晨的旧构建（含回站声音修复的中间包），与当前 HEAD `a82d811` 的本地产物及 QA 复验构建哈希均不相同；HEAD 虽 CI 全绿，其精确产物尚未完成赛规要求的连续 30 分钟无崩溃/卡死/数据丢失同版验收；双目帧时/GPU 完成时间、实体扬声器听感、高速转弯佩戴舒适度、PICO 系统遮挡事件时序、眼手交互均标注待佩戴验证。真机测试期 12-04 至 12-18，交件截止 12-19 09:00。
5. **赛道归属与参赛合规未确认**：作品实际技术形态是 WebXR/Three.js 游戏 + Android WebView 壳，沉浸会话由外部 PICO 浏览器承载，app 模块不依赖任何 PICO SDK；赛规三赛道（PICO Spatial Kotlin / Unity Spatial / OpenXR 兼容沉浸内容）要求技术栈交叉时由主办方在正式评审前确认归属，且多窗口是否为强制口径随赛道不同。报名/领奖/商店收费前还须完成雇主利益冲突与外部参赛合规核查（内部细节见私有笔记）。
6. **视觉与交互品质距 3A 对标有明显落差**：玻璃是扁平 CSS 近似（半透明白渐变 + `blur(15px)` + 1px 遮罩渐变边），缺厚折射边、镜面高光轮廓与打光，多数截图里卡片呈扁平灰板；玻璃透背景的对角光带切过设置行与开关、文字对比不稳；菜单高保真 ImageGen 插画与实机低模落差大，三路线选卡前两张是精致插画、第三张是朴素游戏帧；公开仓仍挂旧深色臃肿 UI 海报；XR 内只有 1024×420 密集中文 Canvas 面板、暂停时 8 个按钮在高速晃动下难命中；3px 粗蓝焦点环抢眼并会进入截图；400×300 矮窗下设置入口滚出视口；320px 英文长路线名折行拥挤；另有一张当前源码与最终构建 CSS 均无法复现的异常深色截图待归因。
7. **赛规评分维度的能力缺口**：多窗口（赛规交互维度明文「真正的空间应用，多窗口是基本要求」）当前只有单个空间窗容器元数据、无第一方第二面板；「空间音频」实为 StereoPannerNode 左右摆位、无 PannerNode/HRTF/随头位更新的 Listener，且音效与音乐 100% 合成、无成熟音效素材库；Manifest 声明 EYE_TRACKING/HAND_TRACKING/SPATIAL_DATA 自定义权限，但代码只监听两个 XRController 的 select/squeeze 加头部中心凝视兜底，无眼动输入源、无手部模型/捏合光标，注释却称 hand-tracking pinch rays；手柄触觉调用为 0；邮戳明信片核心收集物不能导出/分享；排行榜仅 localStorage、无挑战码/幽灵回放/好友对比；无第二种游戏循环，复玩评审结论为内容数量与长期复玩动力不足。
8. **PR 评审债与前端工程化缺口**：PR #1 仍 OPEN 且无人工批准；实时 33 个 review thread、32 未解决，均为 bot 线程（早前回扫时点为 21 条未解决）；前端脚本只有 dev/build/typecheck/test，无 ESLint/Prettier；Android lint 在 CI 以 abortOnError=true 执行但 `checkReleaseBuilds=false`、`warningsAsErrors=false`（0 error/23 warning）；MainActivity 与浏览器交接无测试；无 E2E/真机自动化。

### 3. 用户明确不满意或点名的点（对应意图地图编号）

- **C2 / X1（素材体量与「太简陋」）**：意图地图 C2 要求复用成熟建模/贴图/音效/动画/icon 而非全部自制；用户曾直接评价「确实很屌，但是太简陋了」。现状仅 1 个 Blender 车厢 GLB 加 2 个低面数 CC0 扫描岩，塔楼/金蜡烛/无人机/幽灵均为程序化低模，站台插画与实机落差大 → T17。
- **C2（点名热梗「奶蛙」未落地）**：C2 明确要求融入网络热梗（奶蛙等）；`game/src` 全量检索「蛙/frog」0 命中，最接近的是原创白色奶瓶状「奶泡邮差」角色，并非奶蛙 → T18（须原创化、规避特定 IP）。
- **C3（「更多游戏」）**：C3 要求不局限过山车、多找新灵感；本仓只有 3 条路线加 4 模式、无第二种游戏循环；同生态 kit 内另有 4 个独立游戏但不在本仓 → T42（范围裁决）。
- **C4 / R8（IP 收口）**：第三方 IP 元素仅限非商用学习，参赛/上架前必须替换旧媒体并评估内部 id 与公开历史 → T04、T05、T27、U8。
- **DoD3 / X9（首用引导）**：交付 DoD 第 3 条要求交互式新手教程，反面清单 X9 指向首用引导薄弱；现状操作提示只在设置面板内且固定为桌面射击教学 → T10、T36。
- **DoD8 / 赛规交互维度（多窗口）**：多窗口是赛规明文基本要求与 DoD 第 8 条；当前单 Canvas 面板 → T22，并随 T06/U5 的赛道口径决定是否升级为原生多窗口。
- **H1 / C4（同版真机验收）**：比赛硬门槛要求同版连续 30 分钟无崩溃；桌面 365.9s 不能替代头显 → T07、U6。
- **J7 / DoD9（PR 说明与媒体）**：PR 说明已达标，但公开媒体仍是旧名旧 UI、商店成套图/视频缺失 → T25、T28。
- **R3 / R7（授权与合规）**：外部提交逐项授权；报名/领奖/收费前完成雇主利益冲突与外部参赛合规核查 → T06、第四节 U4/U7/U10（内部细节见私有笔记）。

## 二、待办表

> 「分区」列对应第三节 A–F；跨区任务标主责区与接缝（接缝文件归所属分区，契约先定、并行改各自文件）；标「集成」的任务在六区并行后由集成代理执行。「需真机」列：是 = 必须佩戴实体头显留证；随 T07 = 代码/截图先行、真机证据并入 T07 验收战役；否 = 单测/浏览器截图/构建即可。表中路径均为 NC 仓相对路径；本清单自身与过程清单在 kit 协调仓 `docs/iterate/`。

| 编号 | 标题 | 优先级 | 工作量 | 需求编号 | 涉及目录或文件 | 分区 | 验收方式（测试或截图） | 需真机 |
|---|---|---|---|---|---|---|---|---|
| T01 | 按官方契约重写 `android/vibelab.yaml` 并清零 16 个枚举/格式 FAIL | P0 | M | release17；arch13；parityA13；赛规交件 | `android/vibelab.yaml`（category、tags、version.name、tech_stack、ai_tool、ai_model、videos、宽海报/详情图/参赛前缀字段）；新增 `android/tools/check-vibelab.mjs` 本地预检；`.github/workflows/ci.yml` 加预检步骤 | A | 用官方发布指南/校验器与 kit spatial-lint 的 Manifest↔描述一致性规则复跑，16 条 FAIL 清零并留存输出；YAML 可解析、枚举与契约一致；CI 预检绿 | 否 |
| T02 | 修复云打包入口与离线游戏资产链路（仓库根 Gradle 入口或单应用导出） | P0 | L | arch13；releaseG；parityA13 | `android/build.gradle.kts`、`android/settings.gradle.kts`、`android/app/build.gradle.kts`、`android/gradle/wrapper/**`；仓库根新增 Gradle 入口/包装器或导出单应用包（A 区新增根文件）；根 `.gitignore`；`.github/workflows/ci.yml` 增 assembleRelease | A | 干净 clone 按新入口以 JDK21 跑通 release 构建；APK 内 `assets/web` 含完整 game-dist（routes/models/licenses）；arm64、16KB 对齐、三层图标断言保持；产出云打包入口说明；云端 JDK17 与 Node 可用性试构建核实（第五节） | 否（安装回归并入 T07） |
| T03 | 配置正式 release 签名模板与签名 CI 链路 | P0 | M | arch14；release15；parityA13；U2 | `android/app/build.gradle.kts`（signingConfig 改读环境变量或不入库 `keystore.properties`，本地缺省回退 debug）；新增 `android/keystore.properties.example`；`.github/workflows/ci.yml` release 作业接签名 Secrets；复核根 `.gitignore` | A | 用临时 keystore 构建 release 并 `apksigner verify` 通过；密钥扫描零命中；CI release 作业绿；正式 keystore 由 U2 本人离线生成，代理不接触密钥 | 是（签名包安装/更新链并入 T07） |
| T04 | 内部 track id `nightCity2077` 改名雨线城并永久兼容旧深链与存档 | P0 | L | arch15；ux19；parityA14；release20；意图地图 C4/R8 | 新增 `game/src/core/trackIds.ts`（规范 id `rainlineCity` 加旧别名解析）与 `game/src/__tests__/trackIds.test.ts`；`game/src/core/worldTypes.ts`；`game/src/worlds/nightCity2077.ts` 重命名为 `rainlineCity.ts`（D 区）；`game/src/modes/leaderboard.ts` 存档迁移（E）；`game/src/core/main.ts` 深链参数解析（C）；`android/app/src/main/kotlin/dev/neoncoaster/xr/MainActivity.kt` 兜底默认值（A）；`README.md`、`skills/neon-coaster/SKILL.md` 示例（F） | B（跨区契约，各区只改本区文件内字面量） | 别名解析/存档迁移/深链兼容单测全过；typecheck 与全部既有测试绿；受版本控制源码中旧 id 仅存在于别名兼容表；旧 scheme 深链与旧存档可进入雨线城 | 随 T07 |
| T05 | 撤换公开仓旧 2077 媒体并产出仓库描述/Release 收口草稿 | P0 | M | arch15；ux5；parityA14；release20；U8 | `docs/media/` 撤换 `neon-coaster-xr-poster.png`、`neon-coaster-xr-preview.webp`、`neon-coaster-xr-arcane-poster.png`、`coaster-station-headset.webp`、`city-ride-headset.webp` 等改名前媒体，新图从已验收新名画面遴选入库；`README.md` 引用与描述；新增 `docs/store/public-surface-cleanup.md`（仓库描述、v0.1.0 Release 正文/附件、标签更新草稿与执行清单）；`android/assets/` 横幅若含旧名一并替换 | F | 受版本控制公开媒体与文档经品牌词扫描无「2077/霓虹夜城/Night City 2077」残留（公开历史提交除外，见第五节）；README 引用图均可打开且为新名画面；替换图授权记录齐备；GitHub 描述与 Release 实际编辑需 U8 授权 | 否 |
| T06 | 参赛报名/交件备料与赛道归属问询包 | P0 | M | arch16；parityA12；release23；意图地图 C3/H1；U5/U7 | kit 仓 `docs/iterate/neoncoaster-contest-checklist.md`（新建）；NC 仓 `docs/CONTEST_SUBMISSION_KIT.md` 更新（交件清单、完整 commit、APK/介绍/说明/仓库项）；新增 `docs/store/track-classification-inquiry.md`（实际形态说明与主办方问询：WebXR 归属、多窗口口径）；`android/vibelab.yaml` 随 T01 补字段 | F | 交件清单逐项有材料/责任人/状态；问询事实与仓内代码一致（不把 WebXR 填成 Unity）；报名表单字段草稿齐备；报名与提交动作由 U7 本人执行 | 否 |
| T07 | 同版候选包真机验收战役：30 分钟 soak、双目帧时与佩戴走查 | P0 | L | arch17；ux20；parityA10；release22；赛规准入；意图地图 H1/C4/DoD8 | kit 仓 `docs/iterate/neoncoaster-device-acceptance-checklist.md`（新建清单与记录表）；性能采样脚本由 T41（B）提供；缺陷按分区开修复任务；脱敏证据摘要由 F 回写 `docs/` 与 PR | 集成（F 出清单，A–E 修缺陷，U6 让出设备） | 同一 HEAD 精确产物在实体头显留证：安装/启动/退出、三路线各完整圈、连续 30 分钟无崩溃/卡死/数据丢失、双目帧时与刷新率达成率/GPU 时间、实体扬声器听感、真实系统遮挡时序与恢复、手柄/凝视/眼手、高速转弯晕动、MR 透视、T22 后多面板；截图视频脱敏归档 | 是（必须，需 U6 预约） |
| T08 | 纯白液态玻璃材质体系重做与亮暗背景对比回归 | P1 | M | ux1/2；意图地图 I1/I2/I5 | `game/src/core/style.css`（玻璃底色、内高光描边、顶部 specular 渐变、分层投影 token；HUD blur 体系统一；恒定白色雾化层与文字区 scrim）；新增 `game/tests/visual/glass-baseline.mjs` 与基线图目录 | C | 320/390/1280 宽 × 亮/暗背景前后对比截图；对角光带不再切文字；正文对比度按 WCAG AA 抽查；reduced-motion 与 forced-colors 不回归；真机玻璃观感并入 T07 | 是（随 T07） |
| T09 | 小屏/矮窗响应式、统一 select 控件与中英截图基线 | P1 | M | ux12/14；parityA15 | `game/src/core/style.css`（select `appearance:none` 加 chevron；紧凑高度查询去掉 `min-width:500px` 门槛或补 `(max-width:500px)` 分支；sheet 头部 sticky）；`game/index.html`（select 结构）；新增 `game/tests/visual/responsive-baseline.mjs` | C | 320/375/390 × zh/en 与 400×300 矮窗截图基线；400×300 下设置入口 `inViewport=true` 且可点（布局断言）；英文长路线名不拥挤；typecheck/test 绿 | 否 |
| T10 | 操作提示随玩法模式联动并补站台首用引导 | P1 | M | ux7/9；parityA15；DoD3；X9 | `game/src/core/main.ts`（提示选择、首登引导状态）；`game/index.html`（引导层 DOM）；`game/src/core/i18n.ts`（scenic 与引导文案键）；新增 `game/src/__tests__/onboarding.test.ts` | C | 静谧观光态提示变为环顾/暂停而非射击教学（状态测试）；首登可关闭三步引导（选线→开始→瞄准）且 localStorage 记忆；邮戳提示时机正确；中英键齐全 | 否 |
| T11 | 「慢动作」按钮可感知性与充能状态表达 | P1 | S | ux8 | `game/index.html`（`#btn-breach` 结构与图标位）；`game/src/core/main.ts`（按钮注入与状态）；`game/src/core/style.css`（图标、充能条/环、可点主题底、禁用「充能中」态）；图标复用 `game/public/lucide/` SVG 或内联 SVG | C | 截图覆盖充能中禁用/可点等状态；按钮有图标与充能比例可视化；新增状态渲染测试；trigger squeeze 慢动作路径与 xrComfort 测试保持绿 | 随 T07 |
| T12 | 收敛粗蓝焦点环为主题色柔和焦点 | P1 | S | ux13 | `game/src/core/style.css`（`:focus-visible` 的 3px `#1265b3` outline 改 2px 主题色加柔光/玻璃内描边） | C | 路线卡列、开始按钮、设置控件键盘焦点截图；焦点在亮/暗背景均可见且不抢眼；forced-colors 下保留系统焦点指示 | 否 |
| T13 | 技术能力诊断文案改为场景化行动引导 | P1 | S | ux10 | `game/src/core/i18n.ts`（恒显「仅窗口模式」文案改为「在头显浏览器打开可进入 VR/MR」引导）；`game/src/core/main.ts`（诊断区渲染与出口） | C | 桌面窗口态显示行动引导而非无出口文案；错误态仍用 launchFailed 文案；中英键对齐测试 | 否 |
| T14 | XR 座舱面板减负与空间化交互 | P1 | L | ux15；ux 空间特性速查 | `game/src/core/cockpitHud3d.ts`（1024×420 贴图重排：暂停仅留 继续/重开/回站 三大按钮、设置收二级；悬停放大/高亮与捏合反馈；按视角保证最小角尺寸）；`game/src/core/gameEngine.ts` 面板挂载/射线命中接缝由 B 提供接口 | C | 面板按钮数、最小命中尺寸、悬停态单测；桌面模拟 XR 面板截图；xrComfort 9 例不回归；高速晃动可命中并入 T07 | 是（随 T07） |
| T15 | 消除 APK WebView 到外部 PICO 浏览器的二次点击断点 | P1 | M | ux11；arch3 | `game/src/core/main.ts`（选 VR/MR 后先弹 Web 确认卡；读取 URL 的 track/mode/lang/display/challenge/muted 参数自动进入并自动请求 session）；`game/index.html`（确认卡）；`game/src/core/i18n.ts`；新增 URL 参数解析测试；Android 侧 `MainActivity.kt` 传参已存在，仅只读核对，缺参数走 A 接缝 | C | 带参 URL 自动选线/模式并发起 XR session 的单测；无参维持原流程；浏览器走查截图；真机一次点击交接并入 T07 | 是（随 T07） |
| T16 | 建立视觉截图基线并归因异常深色截图 | P1 | S | ux20 | 新增 `game/tests/visual/` 截图基线脚本与基线图（C 区）；异常图归因说明写入 kit 仓 `docs/iterate/neoncoaster-visual-anomaly.md`（F 区） | C | 320×568 英文强制等档位可重复基线；异常纯黑卡片加青环在当前 HEAD 复现，或给出「旧构建产物/设置图标丢失」结论并归档；脚本可重复运行 | 否 |
| T17 | 旧两线美术升级与三路线选卡/站台品质统一 | P1 | L | ★C2；X1；ux3/4；parityA1 | `game/src/worlds/arcaneCastle.ts`、`game/src/worlds/nightCity2077.ts`（T04 后为 `rainlineCity.ts`）、`game/src/worlds/coasterGeology.ts`、`game/src/worlds/shared/shaders.ts`、`game/src/worlds/shared/fxPool.ts`；`game/public/routes/*.webp` 选卡/站台帧替换与 `game/public/assets/**` 新增 CC0/自制资产；`scripts/build-coaster-world.py` 扩展；`game/src/worlds/worlds.test.ts` draw-call 预算 | D | 三路线选卡缩略图全部来自实机/渲染帧且调色统一；城市/城堡光照贴图密度升级前后截图对比；worlds 测试几何与 draw-call 预算不超（现 Full VR 114/123 量级）；新资产授权记入 CREDITS | 是（真机观感随 T07） |
| T18 | 落地用户点名热梗「奶蛙」原创角色/彩蛋 | P1 | M | ★C2；parityA2 | `game/src/worlds/nightCity2077.ts`（改名后雨线城）或 `game/src/worlds/tidepostMail.ts` 新增原创奶蛙形象、招牌与互动彩蛋；`scripts/build-coaster-world.py` 或 `game/public/models/**` 新增自制低模；`game/src/worlds/worlds.test.ts` 增断言 | D | 「蛙/frog」检索有实现且为原创形象、不复制特定 IP 造型；彩蛋路线中可触发并有截图；原创/授权说明记录 | 否（真机随 T07） |
| T19 | 手柄触觉反馈闭环（命中/盖章/加速门/俯冲） | P1 | M | parityA7；parityB5；赛规交互维度 | `game/src/core/xrInput.ts`（gamepad hapticActuators 封装与能力探测）；`game/src/core/gameEngine.ts`（命中充能、盖章、boost、俯冲事件触发）；新增 `game/src/__tests__/haptics.test.ts`（mock gamepad） | B | 关键事件调用对应 actuator 且强度/时长有测试；无手柄或不支持时静默降级；typecheck/test 绿；真机震动随 T07 | 是（随 T07） |
| T20 | 立体声像升级为 PannerNode+HRTF 空间音频 | P1 | L | ux17；parityA8/B6；赛规空间音频评分 | `game/src/core/audioEngine.ts`（PannerNode/AudioListener 随相机头位更新）；`game/src/audio/rideSoundscape.ts`、`tidepostAudio.ts`、`musicComposer.ts`（邮戳牌、灯塔、海拱、城堡蜡烛等点源）；新增空间音频回归测试（离线 AudioContext 图断言方位/距离） | B | 点源方位随车厢位置变化有单测或离线渲染证据；音乐音效不回归；HRTF 不可用回退 StereoPanner；真机听感随 T07 | 是（随 T07） |
| T21 | 眼手输入与权限/宣称一致性收口（实验能力见 T31） | P1 | M | ux16；arch12；parityA11；release20 | `game/src/core/xrInput.ts`（修正 hand-tracking pinch 误导注释、凝视兜底状态显式化、输入能力枚举）；`android/app/src/main/AndroidManifest.xml` 权限与 meta 按实际能力核对（A 区文件）；`README.md`、`docs/CONTEST_SUBMISSION_KIT.md` 能力宣称与实现对齐（F 区） | B（A/F 接缝） | 代码注释、文档、Manifest 三处能力声明一致；权限授予状态与 vibelab 能力声明核对结论并入 T01；xrComfort 与输入测试绿 | 随 T07 |
| T22 | XR 内多块空间面板：排行榜/称号墙/路线地图可摆放 | P1 | L | parityA9/B1；DoD8；赛规多窗口；口径依赖 T06/U5 | 新增 `game/src/core/spatialPanels.ts`（Three/Canvas 空间面板、射线交互、悬停反馈）；`game/src/core/cockpitHud3d.ts`（面板注册布局）；`game/src/core/gameEngine.ts`（挂载/切换接缝，B 接口）；数据只读 `game/src/modes/leaderboard.ts`（E 数据契约）；新增面板测试与截图 | C（E 供数据接口；原生第二窗如需 A 另开接缝） | 浏览器模拟 XR 下三块面板可打开/切换/射线点击的单测与截图；骑行/暂停显隐正确；draw-call 预算不超限；真机多面板并入 T07；若 U5 确认强制 OS6 多窗口则升 P0 并评估原生 SDK 路线 | 是（随 T07） |
| T23 | 邮戳明信片导出 PNG 并接入系统分享 | P1 | M | parityA6/B7；核心收集闭环 | 新增 `game/src/features/collect/postcardExport.ts`（canvas 合成 1600×1000 PNG、toBlob/下载、`navigator.share` 降级）；读取 `game/src/modes/leaderboard.ts` 收集状态（E）；`game/src/core/main.ts` 导出按钮接线（C 接缝）；`android/app/src/main/kotlin/dev/neoncoaster/xr/MainActivity.kt` 新增 `@JavascriptInterface` 分享方法（A 接缝）；新增 `game/src/__tests__/postcardExport.test.ts` | E（A 桥、C 按钮接缝） | 导出尺寸/内容/文件名单测（canvas mock）；Web 下载与分享降级路径；Android 分享桥编译通过并尽量 JVM/手工验证；真机系统分享随 T07 | 是（Android 分享随 T07） |
| T24 | 车厢拍照模式与截图导出 | P1 | M | parityB7；release18 视频素材 | 新增 `game/src/features/collect/photoMode.ts`（取景、构图、隐藏 HUD 选项）；`game/src/core/gameEngine.ts` 新增 `captureFrame()` 渲染后取帧（B 接缝）；`game/src/core/main.ts` 与 `game/index.html` 拍照按钮（C 接缝）；导出复用 T23 管线 | E（B/C 接缝） | 拍照状态与取帧单测（mock renderer）；导出 PNG 可打开；样张可供给 T25 商店图与视频 | 否（真机样张随 T07） |
| T25 | 成套商店详情图、带 Logo 横幅与 3 分钟内真机视频 | P1 | L | ux6；release18；parityB7/A12 | 重制 `android/assets/banner-wide-2560x1440.png`、`banner-square-1024x1024.png`（统一玻璃标题条、三路线名、4 模式/VR+MR/集邮卖点、Logo）；新增 `docs/store/detail-*.png`（4–7 张 2560×1440 中文详情图）与 `docs/store/video-shotlist.md`；成片与脱敏素材归档（私有 QA 目录，入库清单由 F 维护）；`android/vibelab.yaml` videos 位随 T01 | F（截图依赖 T08/T17/T22/T24 与 T07 真机素材） | 规格核对尺寸/数量/文案/中英；无旧名旧 UI、无异常截图；视频小于 3 分钟、含三路线与 MR 真机画面；授权与泄漏扫描通过；商店提交由 U7 执行 | 是（视频依赖 T07） |
| T26 | 中英隐私政策与商店字段草案 | P1 | M | release5/6；国区上架要求；U3 | 新增 `docs/legal/privacy-policy.zh.md`、`privacy-policy.en.md`；新增 `docs/store/listing-zh.md`、`listing-en.md`、`review-notes.md`；事实依据：源码无外部请求/统计、回环仅服务离线包、Manifest 权限清单、成绩仅本地 | F | 中英条款对齐；权限/数据去向与 `AndroidManifest.xml` 实际权限逐条一致；发行主体与客服邮箱留占位待 U3；不虚构第三方 SDK | 否 |
| T27 | 素材授权清单与赛事 IP 权利保证材料 | P1 | S | release20/23；parityA1；赛规 IP 保证 | 新增 `docs/compliance/asset-licenses.md`（Three MIT、Lucide、CC0 海岸素材与 Poly Haven 钉版、自制资产清单）；新增 `docs/store/ip-rights-statement.md`（参赛权利保证草稿）；复核 `game/public/assets/coaster-world/CREDITS.md` 与 `game/public/licenses/` | F | 每个入库媒体/模型有来源与许可记录；第三方 IP 元素清单与 T04/T05 收口状态一致；权利保证草稿可供 U7 提交 | 否 |
| T28 | PR #1 自动评论线程逐条 triage 与修复闭环 | P1 | M | release1/3；arch18；parityA14 | kit 仓 `docs/iterate/neoncoaster-pr-threads.md`（线程清单与结论）；可修问题按分区落入 A–E 文件；修复后跑各分区测试与 CI；PR 描述补充更新草稿 | 集成（各分区改本区文件） | 开工实时拉取线程（侦察时点 33 线程/32 未解决）；每个线程有「已修复（提交号）/不改（理由）/转后续」结论；修复分支 CI 全绿；回复、resolve 与合并需 U10 授权 | 否 |
| T29 | 合流全量门禁与发布前审计复跑 | P1 | M | arch4/5/18；release7-9 | 集成运行 `npm run typecheck`、`npm test`、（T38 后）`npm run lint`、`npm run build`；Android `testDebugUnitTest`、`lintDebug`、`assembleDebug`、（T02/T03 后）`assembleRelease`；`.github/workflows/ci.yml` 全作业；零泄漏/禁带二进制审计；spatial-lint 预检 | 集成（A 拥有 CI 文件） | 全量结果留档（命令、退出码、用例数）；CI 对合流 head 全绿；红灯有归因；侦察时点数字（Web 44、Android 3）开工重跑确认 | 否 |
| T30 | Manifest 权限最小化与 PICO 空间元数据核对 | P1 | S | arch12；release6；parityA11 | `android/app/src/main/AndroidManifest.xml`（INTERNET/ACCESS_NETWORK_STATE 用途说明；`SPATIAL_DATA`/`EYE_TRACKING`/`HAND_TRACKING` 按 T21/T31 结论保留或移除；`pico.spatial.windowcontainer.*` 与实际单窗/面板形态一致）；`android/app/src/main/res/xml/network_security_config.xml` 复核 | A | 权限-代码-文档-vibelab 能力四处一致表；无未使用敏感权限；Android 构建与 lint 绿；侧载/云打包授权状态随 T01/U7 后台核对 | 否 |
| T31 | WebXR 眼动与裸手捏合实验性接入（或明确不做并降级） | P2 | L | parityB4/B5；ux16；赛规鼓励视线/手势 | `game/src/core/xrInput.ts`（eye/hand 特性探测与适配）；新增 `game/src/core/gazeInteraction.ts`（凝视锁定、dwell、眼控开火/盖章/子弹时间）；`game/src/core/cockpitHud3d.ts` 捏合反馈；新增输入测试 | B | 特性不可用回退手柄加凝视兜底并有测试；API 支持以 T07 真机与官方文档核实（第五节）；设备/浏览器不支持则交付「探测+降级+文档如实」 | 是（必须真机） |
| T32 | MR 座舱锚定真实房间与环境深度遮挡 | P2 | L | parityB2；arch 空间能力 | `game/src/core/gameEngine.ts`（MR 平面/网格锚定、环境深度扩展接入与降级）；新增 MR 锚定逻辑测试（mock XR 帧） | B | mock 会话下锚定/深度路径单测；扩展不支持时维持现有轨道漂浮加透视 MR；真机 MR 截图与家具遮挡并入 T07 | 是 |
| T33 | dToF 房间扫描定制赛道玩法原型 | P2 | L | parityB3；赛规创新维度 | `game/src/core/gameEngine.ts`（深度图与坐标融合适配层、特性探测）；`game/src/worlds/` 新增房间尺度轨道生成器（D）；新增 `game/src/features/roomTrack/` | B+D（B 适配层、D 生成器） | 无深度设备时用模拟深度跑通生成与碰撞；坐标变换单测；工期不足可只交技术验证记录与设计稿 | 是（真机 dToF） |
| T34 | 解锁进度结构、同轨多难度变体与路线地图 | P2 | L | parityA4；复玩评审 | `game/src/modes/challengeModes.ts`、`game/src/modes/leaderboard.ts`（进度/解锁）；新增 `game/src/features/progression/`；`game/src/worlds/shared/trackGeometry.ts` 与各世界导出难度参数接缝（D）；新增进度测试 | E（D 接缝） | 三路线难度变体与解锁条件单测；进度持久化与旧存档兼容；路线地图数据可被 T22 面板消费 | 否（随 T07 走查） |
| T35 | 社交复玩：离线挑战码、幽灵回放、每日同轨 | P2 | L | parityA5/B8；生态先例 | 新增 `game/src/features/social/challengeCode.ts`（track/mode/seed/score 编解码）与 `ghostReplay.ts`；`game/src/modes/leaderboard.ts` 挂钩；新增测试；不引入后端或网络请求 | E | 挑战码编解码往返与幽灵回放确定性单测；不新增 fetch/WebSocket（隐私扫描保持零外部请求）；每日同轨种子测试 | 否 |
| T36 | 无障碍深化：左手模式、瞄准辅助/色弱、音量分级、字幕、坐站校准 | P2 | M | parityA15；DoD 无障碍 | `game/src/core/i18n.ts`、`game/index.html`、`game/src/core/style.css`（设置项与字幕样式）；`game/src/core/xrInput.ts` 左右手映射（B 接缝）；`game/src/core/gameEngine.ts` 瞄准辅助/音量总线/校准偏移（B 接缝）；新增无障碍测试 | C（B 接口接缝） | 新设置持久化与生效单测；色弱模式关键信息不只靠颜色；字幕渲染断言；320px 设置页不溢出截图 | 随 T07 |
| T37 | i18n 键对齐与用户可见串扫描测试 | P2 | S | ux12；release 文档 | `game/src/core/i18n.ts`；新增 `game/src/__tests__/i18n.test.ts`（zh/en 键集合对齐、裸串扫描） | C | 键对齐测试绿；新增可见串全部经 i18n；与 T10/T13/T36 同区顺序完成避免冲突 | 否 |
| T38 | 前端 ESLint+Prettier 基线与 lint 脚本 | P2 | M | arch18；release9 | `game/package.json`（lint/format 脚本与 devDeps）；新增 `game/eslint.config.js`、`game/.prettierrc.json`；`game/src` 首次告警清零或建基线；`.github/workflows/ci.yml` 加 lint 步骤（A 区文件，集成时合入） | B（A CI 接缝） | `npm run lint` 退出 0 或显式基线豁免；typecheck/test/build 全绿；CI lint 作业接入后绿 | 否 |
| T39 | Android lint 警告收敛与 release lint 策略 | P2 | S | arch18；release8 | `android/app/build.gradle.kts`（lint 配置）；`android/app/src/main/kotlin/**` 警告修复；`android/app/src/main/res/**` | A | lintDebug 0 error 且 warning 下降或有基线；评估开启 checkReleaseBuilds；CI 保持 abortOnError | 否 |
| T40 | 回环服务与 WebView 安全面加固 | P2 | S | arch8/9 | `android/app/src/main/kotlin/dev/neoncoaster/xr/LocalGameHttpServer.kt`（CORS 不再固定 `*`、校验 Host 为回环）；`MainActivity.kt` 权限请求按资源类型收紧；`android/app/src/test/kotlin/dev/neoncoaster/xr/LocalGameHttpServerTest.kt` 增用例 | A | 新增 Host 校验/CORS/路径用例全过；既有 3 测试不回归；非回环 Host 请求被拒 | 否 |
| T41 | 无头长稳与资源计数自动化脚本 | P2 | M | arch11；parityB8；release22 | 新增 `game/scripts/soak-headless.mjs`（无头采样 FPS/帧时/上下文丢失/资源计数并输出 JSON）；`game/package.json` 加 `soak` 脚本；可选 CI 短冒烟 | B | 脚本本机跑通并产出与侦察同格式摘要；四次重入资源计数稳定断言；CI 冒烟不超时 | 否（30 分钟真机归 T07） |
| T42 | 第二种游戏循环/长期复玩范围裁决与原型 | P2 | L | ★C3；parityA3；复玩评审 | 新增 `game/src/features/newloop/` 原型，或在 `docs/store/` 写生态合集/跨作品导航方案；`game/src/modes/**` 扩展点（E）；是否纳入本仓由用户裁决 | E（D 内容接缝按需） | 若做原型：一个可玩最小循环加测试加截图；若不做：产出「本仓聚焦三路线、生态其他作品另仓」的范围说明与报名叙事，不夸大 | 否 |
| T43 | 上手 Skill 与本机工具链验证命令固化 | P2 | S | arch19；arch12 | `skills/neon-coaster/SKILL.md`（Node 22+、显式 JDK21 的 JAVA_HOME、SDK 35、Gradle 8.13；深链新 id 随 T04；最快检查命令）；`README.md` 开发段核对 | F | 按 SKILL 在干净 shell 走一遍 typecheck/test 与 Android 单测；命令与实际脚本/版本一致；无绝对本机路径 | 否 |

### 任务与来源覆盖对照

- `ux.md` 20 条：1→T08；2→T08；3→T17；4→T17；5→T05；6→T25；7→T10；8→T11；9→T10；10→T13；11→T15；12→T09/T37；13→T12；14→T09；15→T14；16→T21/T31；17→T20；18→T22；19→T04/T05；20→T07/T16。
- `parity.md` A1–A15：A1→T17；A2→T18；A3→T42；A4→T34；A5→T35；A6→T23；A7→T19；A8→T20；A9→T22；A10→T07；A11→T21/T31；A12→T06/T25；A13→T01/T02/T03；A14→T04/T05/T28；A15→T10/T36。B1–B8：B1→T22；B2→T32；B3→T33；B4→T31；B5→T19/T31；B6→T20；B7→T23/T24/T25；B8→T35/T07/T41。
- `release.md` 23 条结论：PR/线程→T28；README/隐私→T26；测试缺口→T29/T38/T15；真机记录→T07；签名→T03/U2；包名→U2；vibelab→T01；商店物料→T25；版权/备案→T27/U9；IP 收口→T04/T05/U8；赛道归属→T06/U5；30 分钟门槛→T07/U6；报名合规→T06/U4/U7。U1–U9 全部进入第四节。
- `arch.md` 19 条：架构/测试/CI 现状→第一节；回环与 WebView 安全→T40/T30；生命周期清理→T41 回归；PICO 权限错配→T21/T30；vibelab 与云打包→T01/T02；debug 签名→T03；2077 收口→T04/T05；赛道合规→T06；真机缺口→T07；PR 债与无 lint→T28/T38/T39；JDK21 工具链→T43。

## 三、工作分区说明（A–F，文件范围互不重叠）

六个分区对应六个可并行的 git worktree，都从 NC 仓基线 `feat/station-boarding` @ `a82d811`（CI 全绿、工作树干净）切 `iterate/<zone>-<topic>` 分支。每个代理只改本区清单内文件；新功能一律放在本区新目录（`game/src/features/<name>/` 等），自带实现、测试与文案键。跨区契约（track id 解析、面板数据接口、引擎取帧/触觉接口、Android 分享桥、i18n 键）先以接口签名加测试固定，再并行实现；需要改他区文件的字面量接缝（如 T04 的 id 替换）由各区在自己文件内按契约执行，不跨区编辑。

### A 区｜Android 壳 · 桥接 · 发布工程（任务 T01、T02、T03、T30、T39、T40；T15/T21/T23 的 A 接缝）

目录与文件范围（NC 仓）：

- `android/app/build.gradle.kts`、`android/app/proguard-rules.pro`、`android/build.gradle.kts`、`android/gradle.properties`、`android/settings.gradle.kts`、`android/gradle/libs.versions.toml`、`android/gradle/wrapper/**`、`android/gradlew`、`android/gradlew.bat`、`android/vibelab.yaml`、新增 `android/tools/**`、`android/keystore.properties.example`。
- `android/app/src/main/AndroidManifest.xml`；`android/app/src/main/kotlin/dev/neoncoaster/xr/` 全部 Kotlin（`MainActivity.kt`、`LocalGameHttpServer.kt`、`NeonCoasterApp.kt`）；`android/app/src/main/res/**`（drawable 图标、mipmap、values、values-zh-rCN、xml 网络安全配置）；`android/app/src/test/kotlin/**`。
- 仓库根 `.gitignore`；`.github/workflows/ci.yml`；T02 若在仓库根新增 Gradle 入口/包装器，新增根 `settings.gradle.kts`、`gradlew`、`gradle/wrapper/**` 归 A。

边界说明：`android/assets/**`（商店横幅源图）归 F；`android/app/src/main/assets/web/**` 与 `game/dist/**` 是 gitignored 构建同步产物，任何代理不得手改，由构建从 `game/dist` 同步。A 负责所有 Kotlin、Manifest、Gradle、CI 与发布签名；C/E 需要的 JS Bridge 新方法（T23 分享）与参数核对（T15）在任务卡中列接口，由 A 同批提供。

### B 区｜核心引擎 · 物理 · XR 输入 · 音频 · 舒适 · 前端工程基线（任务 T04 主责、T19、T20、T21 主责、T31、T32、T33 适配层、T38、T41；T14/T22/T24/T36 的引擎接缝）

目录与文件范围（NC 仓 `game/`）：

- `game/src/core/gameEngine.ts`、`splinePhysics.ts`、`xrInput.ts`、`audioEngine.ts`、`comfortVignette.ts`、`worldTypes.ts`、新增 `trackIds.ts`、`gazeInteraction.ts`；`game/src/audio/**`（`musicComposer.ts`、`rideSoundscape.ts`、`tidepostAudio.ts`）。
- 测试：`game/src/core/__tests__/splinePhysics.test.ts`、`xrComfort.test.ts`、`game/src/__tests__/physicsAndModes.test.ts`；新增 `haptics.test.ts`、`trackIds.test.ts`、空间音频/MR 锚定测试。
- 工程基线：`game/package.json`、`game/tsconfig*.json`、`game/vite.config.*`、新增 `game/eslint.config.js`、`game/.prettierrc.json`、新增 `game/scripts/soak-headless.mjs`。

边界说明：`main.ts`、`style.css`、`index.html`、`i18n.ts`、`cockpitHud3d.ts` 归 C；`worlds/**` 归 D；`modes/**` 与 `features/**` 归 E。B 拥有引擎循环、输入设备、音频图与全部构建/测试工具配置；C/E 需要的 `captureFrame()`、触觉事件、面板挂载接口、左右手/瞄准辅助钩子由 B 以小接口提供。`physicsAndModes.test.ts` 虽含模式用例，文件归 B，E 的新模式测试放新文件。

### C 区｜界面 · 交互 · 视觉 · XR 面板 · i18n（任务 T08、T09、T10、T11、T12、T13、T14、T15、T16、T22 主责、T36 主责、T37）

目录与文件范围（NC 仓 `game/`）：

- `game/index.html`；`game/src/core/style.css`、`main.ts`、`i18n.ts`、`cockpitHud3d.ts`；新增 `game/src/core/spatialPanels.ts`。
- 新增 `game/tests/visual/**`（截图基线脚本与基线图）；新增 `game/src/__tests__/onboarding.test.ts`、`i18n.test.ts` 及面板/按钮状态测试。

边界说明：C 是唯一改全局样式、DOM 结构、用户可见文案与座舱/空间面板的分区；各功能区专属样式随功能代码放各自新目录（如 `game/src/features/collect/*.css`），不写 `style.css`。C 的新文案键统一加到 `i18n.ts`（C 拥有该文件），其他区在任务卡中给出中英键清单由 C 顺序合入，避免并行改同一文件。

### D 区｜世界 · 路线美术 · 资产管线（任务 T17、T18；T04 世界文件重命名接缝；T33 赛道生成器、T34 难度参数接缝）

目录与文件范围（NC 仓）：

- `game/src/worlds/**` 全部：`arcaneCastle.ts`、`nightCity2077.ts`（T04 重命名为 `rainlineCity.ts`，重命名动作在 D 区 worktree 执行并与 B 的 `trackIds.ts` 契约对齐）、`tidepost.ts`、`tidepostRoute.ts`、`tidepostHarbor.ts`、`tidepostCoast.ts`、`tidepostMail.ts`、`coasterGeology.ts`、`worlds/index.ts`、`worlds/worlds.test.ts`、`worlds/shared/**`（`shaders.ts`、`fxPool.ts`、`trackGeometry.ts`）。
- `game/public/**` 全部运行时资产：`routes/*.webp` 选卡/站台帧、`models/**`（车厢 GLB）、`assets/coaster-world/**`（扫描贴图/GLB/CREDITS）、`lucide/**`、`licenses/**`、`favicon.ico`。
- 仓根 `scripts/build-coaster-world.py`（资产可复现管线）。

边界说明：D 拥有所有世界构建代码与运行时二进制资产；商店营销图（`docs/media/**`、`android/assets/**`）归 F，D 只提供实机/渲染帧源文件与渲染脚本。D 的美术升级不得使 `worlds.test.ts` 的几何与 draw-call 预算断言超限；新增资产必须带许可记录。

### E 区｜玩法模式 · 社交收集 · 进度（任务 T23 主责、T24 主责、T34、T35、T42；T04 存档迁移接缝）

目录与文件范围（NC 仓）：

- `game/src/modes/**`（`leaderboard.ts`、`challengeModes.ts`、`index.ts`）。
- 新增功能目录：`game/src/features/collect/**`（明信片导出、拍照模式）、`game/src/features/social/**`（挑战码、幽灵回放）、`game/src/features/progression/**`（进度/难度/路线地图数据）、`game/src/features/newloop/**`（T42 原型，若裁决不做则不建）、`game/src/features/roomTrack/**`（T33 与 B 协作的生成器，D 拥有世界生成部分时文件放 D）。
- 新增测试：`game/src/__tests__/postcardExport.test.ts`、`leaderboardShare.test.ts`、`challengeCode.test.ts`、`progression.test.ts` 等本区新文件。

边界说明：E 是模式、成绩、收集与社交数据的 owner；`leaderboard.ts` 的数据接口供 C 的 T22 面板只读消费。E 需要引擎能力（取帧、触觉、输入事件）走 B 的接口；需要 Android 分享桥走 A 的 `NeonCoasterHost` 新方法；按钮/DOM 挂载由 C 在 `main.ts` 接线，E 只导出功能模块与状态。

### F 区｜文档 · 品牌收口 · 商店素材 · 合规备料 · kit 协调（任务 T05、T06、T25、T26、T27、T43；T04/T21 文档接缝；T07/T28 过程清单）

目录与文件范围（跨两个仓库，与 A–E 零重叠）：

- NC 仓：`README.md`；`docs/**` 全部（`CONTEST_SUBMISSION_KIT.md`、`media/**`、新增 `legal/**`、`store/**`、`compliance/**`）；`skills/neon-coaster/SKILL.md`；`android/assets/**`（两张商店横幅源图）。
- kit 协调仓（当前仓库 `pico-space-pro-kit-claude`）：`docs/iterate/NEONCOASTER_BACKLOG.md`（本清单，由协调者维护）与新增 `docs/iterate/neoncoaster-*.md` 过程文档（设备验收清单、交件清单、PR 线程清单、异常截图归因）。

边界说明：F 是唯一改 NC 仓文档/营销媒体与 kit 仓过程文档的分区；F 不写 `game/src` 与 `android/app` 代码。所有对外写操作（GitHub 描述/Release/PR 回复与合并、赛事与商店提交、隐私 URL 上线）只准备草稿，执行归第四节本人事项并需明确授权。

### 集成阶段（不由六个并行代理承担）

- T07 真机验收战役（需 U6 设备时间）、T28 PR 线程闭环、T29 全量门禁；T04 跨区契约的合并核对。
- 建议合并顺序：先合 B 的 `trackIds` 契约与工程基线（T04 骨架/T38）→ A 的发布工程（T01/T02/T03）→ D 的世界重命名与美术（T04 字面量/T17/T18）→ E 功能模块与 C 界面接线（T10/T14/T15/T22/T23/T24）→ B 的音频/触觉/XR 深化（T19/T20/T31/T32）→ F 素材文档（T05/T25/T26）→ T29 全量门禁 → T07 真机。
- worktree 建立示意（在 NC 仓 gitdir 下，基线为 `a82d811`）：

```bash
git worktree add ../neon-wt-A -b iterate/A-android-release a82d811
git worktree add ../neon-wt-B -b iterate/B-core-engine a82d811
git worktree add ../neon-wt-C -b iterate/C-ui-ux-xr a82d811
git worktree add ../neon-wt-D -b iterate/D-worlds-art a82d811
git worktree add ../neon-wt-E -b iterate/E-modes-social a82d811
# F 区在 NC 仓文档分支作业，并在本 kit 仓维护 docs/iterate/neoncoaster-*.md
```

- 各分区本机验证命令：Web 区在 `game/` 跑 `npm run typecheck && npm test && npm run build`（Node 22+）；Android 区在 `android/` 用 JDK 21（显式 `JAVA_HOME` 指向 Temurin 21，勿用 mise 默认 JDK 25）跑 `./gradlew :app:testDebugUnitTest :app:lintDebug :app:assembleDebug`；视觉任务用无头浏览器截图基线；任何 worktree 不得读取或打印 keystore、`.env*`、凭据文件。

## 四、必须由用户本人做的事项

以下事项涉及账号、主体、凭据、设备、对外提交或合规裁决，代理只可起草、备料、陪跑，执行与授权归用户本人（对应 release 侦察 F 节 U1–U9 与私有意图地图 R3/R7）：

- U1 开发者账号与主体：注册/登录 PICO 国区开发者账号，完成个人组织与实名/主体认证，确认 Space Pro 设备项与组织权限；控制台创建产品后名称/类型/包名不可直接修改（对应 T06）。
- U2 包名与长期签名：终拍 applicationId（现 `dev.neoncoaster.xr`，与作者其他项目同构）；本人创建并离线保管长期 release keystore（不得入库、入对话、日志、截图），授权 T03 签名配置与正式包产出；正式签名包在头显重新读回并验证升级更新链（当前设备为 debug 签名包，换签名后不能原位覆盖）。
- U3 隐私与联系方式：确定隐私主体与客服/隐私邮箱，上线可公开访问的中英文隐私政策 URL（T26 起草），并核对与最终签名包权限行为一致。
- U4 参赛合规：完成雇主利益冲突与外部参赛合规核查、赛事办赛/评审/亲属限制自查；参赛/领奖/商店收费前必须有结论（内部细节见私有笔记，T06/T27 备料）。
- U5 赛道口径确认：向主办方书面确认 Neon 的赛道归属（WebXR/Three.js + WebView 壳的实际形态，不填 Unity）与多窗口是否为强制口径；该结论决定 T22 是否升级 P0、是否需要原生 PICO Spatial SDK 路线。
- U6 真机时间：预约并让出实体头显窗口，完成 T07 验收战役（双目帧时/刷新率、90Hz 目标、实体扬声器、真实系统遮挡、眼动/手势、晕动舒适、三路线各完整圈、同版 30 分钟 soak、多面板）；真机测试期 12-04 至 12-18。
- U7 后台提交：本人登录赛事/Vibe Lab/商店后台完成报名、表单、材料上传、交件、Vibe Lab 注册发布与收款/资质字段；代理仅备料，任何外部提交需逐项授权（R3）。
- U8 IP 收口裁决：裁决公开仓库描述、v0.1.0 Release（旧名正文与旧包附件）、公开 git 历史中的旧品牌提交、`Cyberpunk` 标签、商标检索与赛博梗招牌的处理范围；是否改写公开历史需评估对完整 commit 与 PR 引用的影响（见第五节）。
- U9 发行形态与资质：终拍免费/收费/内购；若收费或内购，办理备案、软件著作权/电子版权与收款资料（国区 Android 兼容首发另需版权证明）。
- U10 GitHub 操作授权：授权更新仓库描述、编辑 Release、回复/ resolve PR 线程、推送分支与合并 PR #1；T28 的线程处置与 T05 的公开面修改在授权后执行。

## 五、不确定与待核

1. 意图地图编号（C/R/DoD/H/X/J 等）原文与 DoD 细则在私有笔记，本清单只引用编号；开工前由协调者核对编号与任务映射无偏差，内部细节一律见私有笔记。
2. `vibelab.yaml` 的 16 条枚举 FAIL 明细未能在本机复跑：NC 仓无校验器，侦察时在验收材料目录未找到校验报告原文；T01 开工先用官方发布表单/校验器与本地发布指南复跑，枚举契约以官方后台最新要求为准。
3. 云打包环境细节待 T02 核实：云端 JDK17 与本仓验证路径 JDK21 的兼容、云端是否有 Node 可执行 `game` 构建、gitignored 的 `game/dist` 与 `assets/web` 如何进入云包（提交产物、CI artifact 或 Gradle 调 npm）；备选参照同机其他项目的单应用导出 bundle 先例（见私有笔记）。
4. 头显型号、PICO OS 版本、PICO 浏览器 WebXR 对眼动/手部输入、gamepad hapticActuators、环境深度/MR 扩展的支持程度，需在 T07/T31/T32/T33 用真机与官方文档复核；现有 XR 证据来自桌面/无头与离线音频图。
5. 异常深色截图（320×568 英文强制档，纯黑卡片+白描边+青色圆环、设置图标丢失）在当前源码与最终构建 CSS 均无法复现，验收文档未说明成因；T16 复现或归档为旧构建产物。
6. 赛道归属与多窗口强制口径待主办方确认（U5）；若归入 PICO Spatial 空间应用赛道，T22 多窗口与 T25 物料优先级上调，且可能需要引入 PICO Spatial SDK 原生窗口路线（当前 app 模块零 PICO SDK 依赖）。
7. 赛事截止 2026-12-19 09:00（UTC+8）与真机测试期 12-04 至 12-18 为侦察时点证据；开工时核对官方赛事页面是否变更。
8. PR 线程数（实时 33 线程/32 未解决，早前回扫 21 条）时点为 2026-12-04；T28 开工重新拉取最新 PR 状态与 CI；两个 AI 评审当时为 SKIPPED。
9. 本机默认 `java` 经 mise 指向 JDK 25，Gradle 8.13/AGP 8.13.2 验证路径为 JDK 21；各 Android 分区必须显式 `JAVA_HOME` 指向 Temurin 21（本机已缓存 SDK 35、build-tools 35.0.0、Gradle 8.13 分发包与 Kotlin 2.1.20 插件）；Node 需 22+。
10. 源侦察中的测试与性能数字（Web 44 用例、Android 3 用例、365.9s/60.00FPS、drawCalls 114/123、音频峰值等）为 2026-12-04 时点证据；各分区开工先重跑本区验证命令，以当前结果为准。
11. 公开历史中的旧品牌提交（初始提交信息含旧名）是否改写需 U8 裁决；改写会改变 commit 哈希，影响比赛要求的完整 40 位 commit 与 PR/Release 引用，默认策略是不改写历史、只在公开面（描述/Release/媒体/标签/代码 id）收口并在提交说明中声明。
12. 商店图规格（2560×1440 详情图 4–7 张、1024 图标、横幅）与 Vibe Lab 提交流程以官方后台最新规范为准；`vibelab.yaml` 中应用标识字段依赖 U1 建号后填写。
13. 公开性自检：本文不含 IP 地址、设备序列号、签名指纹、内部主机名或群名、人名、令牌/密钥；本机绝对路径与本地验收材料目录均未写入，代码路径全部为 NC 仓相对路径，内部合规与设备记录只写「见私有笔记」；后续追加内容须再过同一检查。
14. 本清单由只读写作代理合并四份侦察稿生成，未运行 adb、未安装、未推送、未改 NC 仓任何文件；表中「验收方式」是后续执行标准，不是已验证结果。

---

本清单为可直接派工的合并版：T01–T43 共 43 项，其中 P0 7 项（T01–T07）、P1 23 项（T08–T30）、P2 13 项（T31–T43）；A–F 六分区文件范围互斥，可在各自 git worktree 并行开工，跨区契约见第三节；必须由用户本人完成的 10 类事项见第四节，不确定与待核 14 项见第五节。
