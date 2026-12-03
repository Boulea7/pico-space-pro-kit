# Codex 作品的提交就绪度（kit 示例、Neon Coaster、Buffin）

> 本文是 2026-12-04 的只读核查重写版，覆盖工作流 journal 核查的 8 个 Codex 作品：描图台、点尺、视差放映室、引力邮差、回声花园、借景邮票、Neon Coaster、Buffin。事实以工作流 journal 中 8 份 result（含 name 与 blockers 字段）为准，长字段按 350 字截断使用；旧版文档因提示词截断只写了 4 个作品，本次补齐为 8 个。
>
> 这些代码由 Codex 维护，本文只给提交就绪度判断和建议，不替 Codex 改代码，也不替本人做账号、签名、真机和提交动作。本次写作只重写本文件，未修改其他文件，未提交、未推送。
>
> Persona、GazeDrop、NetSight、HoloVoice 四个作品见同目录 `SUBMISSION_READINESS.md`，本文不重复。
>
> OpenLark 空间版是飞书客户端形态，涉及公司产品与账号，不建议参赛或上架，本文不展开。
>
> 描图台与 Claude 泳道临摹台（TraceSpace）的取舍见 `docs/reviews/TRACING_APPS_COMPARE.md`，结论明确：**以描图台 Tracing Table 为唯一参赛与国区上架底版**，TraceSpace 停止独立参赛，转为产品功能与素材供体；本文的拆仓与推荐按这个结论写。
>
> 赛事硬截止：2026-12-19 09:00（北京时间），截止前最后一次有效提交进入评审。
>
> 文中不写 IP 地址、设备序列号、个人姓名与凭据；本机回环服务统一写作「回环地址」。所有 checker 均为只读运行，未构建、未 adb、未操作头显。

## 一句话结论

8 款作品的可玩主体都已完成且各有测试或真机证据，但没有一款今天就能直接提交。最接近线的是**描图台**（对比文档建议的参赛底版，待你决定、国区素材台账最齐、被审目录 checker 唯一 FAIL 是缺根 `vibelab.yaml`，同族拆仓路线已被验证）和 **Neon Coaster**（公开独立仓、三条路线完整、`android/vibelab.yaml` 的 16 个 FAIL 全是枚举/字段格式问题，小时级可修），两款列为「差 1~2 步」。**点尺、视差放映室、回声花园、引力邮差、借景邮票**五款仍是 kit monorepo 的 examples 子目录，拆仓、根清单、规格素材、隐私政策、正式签名、佩戴真机验收六件事都要做，列为「差较多」；其中点尺的实物精度复测、四款 WebView/WebXR 混合栈的赛道归属是硬闸门。**Buffin** 是真实产品的 PICO 配套客户端，PR #569 仍 OPEN、客户端不是独立应用仓、协议版本与设备上日用包存在错配、隐私与素材全缺，列为「不建议本次提交」，应走产品发布与 PR 修复轨道。建议本届主攻描图台，点尺与 Neon 达线后作为第二、第三报名项；其余四款先拆仓上 Vibe Lab 或商店验证；Buffin 暂缓。

## 总表（事实基准 2026-12-04）

状态四档：可提交 / 差 1~2 步 / 差较多 / 不建议本次提交。checker 为 v1.2.0 只读结果；同一作品存在两个检查口径时（仓根 vs Gradle 根）在表内注明。

| 作品 | 技术栈 | 作品类型/赛道 | 是否独立仓库 | 商店素材 | 真机验收 | IP 风险 | 状态 |
|---|---|---|---|---|---|---|---|
| 描图台 Tracing Table（`examples/tracing-table`，0.1.1/2，包 `dev.spacepro.tracing`） | 原生 Kotlin + Compose + PICO Spatial SDK 6.3.4（平面检测、头姿、透明 AttachmentPanel 三点标定）；AGP 8.13.2/Gradle 8.13/SDK 35/仅 arm64 | Android 空间应用；Spatial 空间应用创作 | 否。kit 仓子目录（40 个跟踪文件、路径工作树干净），无根 `vibelab.yaml`；取舍文档已定它为底版 | 较齐：5 张 2560×1440 详情图、方/宽海报、1024 图标三层源、3 份文案与 SHA256 清单在 Downloads 备料目录；未入仓、命名不符约定 | 有安装读回（包哈希与冻结包一致、签名验证通过）和 JVM/字节码像素证据；缺佩戴态纸面三点标定、卷尺比对与实体纸实拍 | 低。侵权关键词零命中；银杏线稿、纸笔图层、铅笔模型原创、MIT | 差 1~2 步 |
| 点尺 · Point Ruler（`examples/spatial-measure`，0.1.0/1，包 `dev.spacepro.measure`） | 原生 Kotlin + Spatial Compose + PICO Spatial SDK 6.3.4（PlaneTracking 三角面、头姿射线、手柄 A/X、Mixed 全空间）；同构建链 | Android 空间应用；Spatial 空间应用创作 | 否。kit 子目录（34 个跟踪文件），Gradle 根在子目录、无根清单；`Geometry.kt` 在本工程内，拆仓无跨目录坑 | 几乎为零：备料目录无点尺任何素材（grep 零命中）；仓内只有原创 SVG 与 1024 图标三层源 | 1 例真机插桩通过（合成 1m/0.50m）加安装读回；佩戴实物精度「暂未测定」，复测协议已写好 | 低。SVG 与图标原创、MIT；README 仅外链参考官方算法 | 差较多（精度过关可升第一梯队） |
| 视差放映室 Parallax Studio（`examples/stereo-viewer`，0.3.0/4，包 `dev.spacepro.stereoviewer`） | 原生 Kotlin 2.1.20 + Compose + PICO Spatial SDK 6.3.4；端侧 MiDaS v2.1 small（LiteRT，GPU/CPU 回退）估深、逐像素双眼重投影、StereoImage 送显；debug APK 约 68.8MiB | Android 空间应用；Spatial 空间应用创作 | 否。kit 子目录（同仓 15 个示例），本机无 Parallax 独立仓；checker 11P/3W/1F（唯一 FAIL 缺 yaml） | 基本未备：备料目录只有描图台与 GazeDrop 两套；仓内仅两张 README webp 配图 | 23 个 JVM 单测全绿、14 项插桩在 Android 15 模拟器全过；0.3.0 包实体头显读回一致但仅后台（UIStarted=false）；佩戴双眼融合与声画同步未验 | 低。关键词零命中；NPS 公共领域照片、MiDaS MIT、EfficientNet Apache-2.0 署名随包 | 差较多 |
| 引力邮差 Orbit Courier（`examples/orbit-courier`，包 `dev.spacepro.orbitcourier`） | Kotlin 传统 Activity + 系统 WebView 薄壳 + 回环 HTTP 托管原生 JS/WebGL/WebXR；零 npm 依赖；APK 约 2.96MiB；120Hz 软化引力积分 | Android 壳 + WebView + WebXR 交叉形态；按赛规四类字面不吻合，赛道需主办方确认（更可能沉浸内容创作） | 否。kit 子目录，`Boulea7/orbit-courier` 不存在；Gradle 根在 `android/` 且构建引用 `../web`，checker 7P/1W/3F | 无：备料与 QA 素材目录均无本作品；仓内仅 `preview.webp`；QA 截图 1360×770 不达 2560×1440 | v1.0 真机 Runner 跑通安全源加载/投递/暂停；v1.1 逐包读回 13/13；佩戴前台、浏览器 WebXR 交接、连续 30 分钟未验 | 低。关键词零命中；月面图集取自 NASA SVS/LROC 公有领域影像并署名 | 差较多 |
| 回声花园 Echo Garden（`examples/echo-garden`，1.1.2，包 `dev.picospace.echogarden`） | Android 传统 Activity + WebView 宿主 + 回环 HTTP + Three.js 0.174 WebXR；Android 侧仅 3 个 Kotlin 文件；九句 42 音音乐游戏；APK 2.53MiB | 空间窗口宿主 + WebXR 沉浸交叉形态；赛道需确认（清单拟 category=game） | 否。kit 子目录无 .git；最新提交 cf2cc56 只在特性分支；目录内 `smoke/` 是第二个 application 模块，checker 11P/2W/2F | 无：备料目录无回声花园任何素材；仓内仅 1280×800 webp；QA 图与录像均不达商店规格 | 多版本后台安装读回一致；本次复跑 Node 测试 9/9 通过、CI 已纳门禁；佩戴九句完整流程、WebXR 射线与 HRTF 未验 | 低。植物/曲谱/音色/图标全原创；Three.js 等 MIT 许可随包 | 差较多 |
| 借景邮票 Perspective Postcards（`examples/perspective-postcards`，v1.0，包 `dev.picospace.postcards`） | Kotlin 传统 Activity + WebView 回环壳；前端零第三方依赖（Canvas 2D + 原生 WebGL/WebXR ES Module）；视差拼图解谜 + 1600×1000 明信片导出；APK 2.34MiB | WebView 壳 + 纯 WebXR 交叉形态；按赛规四类严格比对不直接吻合，需主办方裁定 | 否。kit 子目录；唯一相关提交 d73a49b；checker 12P/2W/1F（唯一 FAIL 缺 yaml） | 基本未备：仓内图最大 960×600、web 图标最大 512；导出明信片 1600×1000；备料目录无本作品 | 首次安装读回（哈希一致、签名验证、UIStarted=false）；设备 SmokeRunner 因头显热状态暂缓未跑；佩戴取景/拍摄/系统导出未验 | 低。关键词零命中、源码无外部 URL 资源；美术代码全原创 | 差较多 |
| Neon Coaster XR / 霓虹过山车 XR（`/Users/ln/Developer/Personal/neon-coaster-xr`，0.1.0/1，包 `dev.neoncoaster.xr`） | TypeScript + Vite + Three.js r174 WebXR 三路线过山车 + Kotlin AppCompat WebView 壳 + 回环 HTTP；Gradle 根在 `android/`；无 native so | 不用 PICO Spatial/Unity SDK 的 WebXR 沉浸游戏；更接近「沉浸内容创作」，赛道须先确认 | 是。公开独立仓 `github.com/Boulea7/neon-coaster-xr`、工作树干净；仓根检查 2P/4W/5F（根非 Gradle 根）；`android/` 检查 16P/5W/16F（清单枚举/字段） | 仓内有 1024 图标、1024 方海报、2560×1440 宽海报（PNG，宽海报由 1280×720 放大）；详情图规格不足；yaml 未引用海报路径 | 设备包与本地 debug APK 哈希一致；桌面生产构建 21,765 帧平均 60FPS；佩戴完整流程、FPS/热电、30 分钟稳定性未确认 | 低到中。代码美术原创 MIT，CC0 Poly Haven 海岸扫描须保留 CREDITS；`Cyberpunk/2077` 命名体系命中关键词（内部 ID、主题键），需改名或评估 | 差 1~2 步 |
| Buffin Spatial（`buffin-pico-v32-20261203/apps/pico-apk`，包 `dev.buffin.spatial`） | Buffin monorepo（Bun/TS：Mac daemon/桌面壳/CLI + React 工作台）中的 Kotlin + PICO Spatial SDK Spatial Compose 配对客户端（OkHttp、E2EE、WebView、2 个 .so）；SDK 35/仅 arm64 | Android 空间应用（Shared Space 多窗口配套客户端）；Spatial 赛道；核心功能依赖 Mac 端 Buffin daemon | 否。是私有仓 `buffin-ai/buffin` PR #569（OPEN，head 4dad1a83）的 git worktree 子目录；仓根检查 0P/5W/6F；`apps/pico-apk` 检查 16P/3W/2F（缺宽海报与详情图） | 无 store 体系与 Buffin 文案/隐私材料；仅 1024 平面图标可直接用 | 安装/回滚读回与签名一致，E2EE 配对、真实 Agent 应答与终端接管有 JSON 回执；但同版 v32 最终包缺佩戴全流程与 30 分钟验收，设备回执对应日用 v7 包与独立 QA 包，协议版本强校验存在错配 | 低（IP 关键词零命中、品牌自有、Apache-2.0）；主要风险在产品成熟度、协议同版、真实工作数据敏感度与合规材料 | 不建议本次提交 |

> 表中 checker 数字全部来自 journal 记录的只读运行；本次重写未重新运行检查器。

## 一、描图台 Tracing Table（kit `examples/tracing-table`）

- 是什么：运行在 PICO Space Pro（PICO OS 6）上的原生 Android 空间应用。用 PICO Spatial SDK 6.3.4 的平面检测与头姿，把自选图片或原创银杏线稿按三点标定、以米制尺寸半透明叠加到真实纸面；支持透明度、大小、1° 旋转、原比例调节和隐藏对照笔迹；跟踪失效自动撤层。被审目录 `/Users/ln/Developer/Personal/pico-space-pro-kit/examples/tracing-table`。
- 核查口径：checker v1.2.0 对该目录结果 **PASS 12 · WARN 2 · FAIL 1**，唯一 FAIL 是找不到根 `vibelab.yaml`；两条 WARN 分别是缺 1024 方海报（素材在备料目录但未入仓、命名不符）和 APK 时效口径（monorepo HEAD 比模块末提交新，APK 实际晚于本模块源码）。

### 阻塞项（按处理顺序）

1. **按取舍结论完成拆仓。** 该目录是公开 kit monorepo `github.com/Boulea7/pico-space-pro-kit` 的 `examples/tracing-table` 子目录，git 根在 kit 根、40 个跟踪文件、该路径工作树干净；kit 根是含 Go 工具和 15 个示例的综合仓，根与应用根都没有 `vibelab.yaml`，不满足 Vibe Lab「一仓一应用 + 根清单」。`docs/reviews/TRACING_APPS_COMPARE.md` 已拍板以本作品为参赛与上架底版，因此走「拆出 tracing-table」路线，而不是改用 TraceSpace 独立仓。拆仓有一个具体坑：`app/build.gradle.kts:43-50` 的 `collectPlaneGeometry` 任务在构建时从相邻 `../spatial-measure/app/src/main/kotlin/dev/spacepro/measure/Geometry.kt` 同步几何源码；拆出后该相对路径不存在，必须把 `Geometry.kt` 固化进新仓源码（调整 package/import 或保留原包路径）并改写同步任务，拆完先跑 `./gradlew testDebugUnitTest`。
2. **在新仓根放 `vibelab.yaml` 并把检查跑到无 FAIL。** 从 `/Users/ln/Developer/Personal/vibelab-starter/vibelab.yaml` 复制，按规则文档填写 repo_url、推送后的完整 commit SHA、中英 name/slogan/description、category=application、恰好 1 个官方 tags 预设键、features 只勾真机已验证项（可保守勾 `controller_support`；核心 SPATIAL_DATA 平面/头姿在枚举里没有对应项，不要自造）、store 图片路径与 ai 工具字段。
3. **产出正式签名 release 包并重跑检查。** 现有 debug APK（SHA 前缀 8016ee61b5bd）是本地调试签名；备料目录的审核待填文档明确要求建立长期发行签名。用 JDK 21 + Android SDK 35 执行 `./gradlew assembleRelease`，生成 unsigned 包后用长期 keystore 签名（强密码、离线备份、密钥不入库）；若走 Vibe Lab 云签名，则让默认 release 产物为 unsigned，不在脚本里挂 debug 签名。
4. **补齐隐私政策真实内容与公开 HTTPS URL。** kit 工程内无隐私文件；备料目录的隐私草案中运营主体法定名称、隐私邮箱、生效日、适龄说明仍是占位。TraceSpace 仓已有双语、无占位、声明完全离线的 `PRIVACY.md`，可作为供体迁入并核对与最终签名包权限一致（本作品 APK 仅声明 SPATIAL_DATA 一个业务权限，无网络/相机/麦克风），部署到公开 HTTPS 地址后把 URL 填入商店与 Vibe Lab 表单；主体信息只能本人填。
5. **完成佩戴态真机纸面端到端验收。** 现有头显证据是 2026-12-04 凌晨的后台逐包读回（包名、SHA、签名验证、启动器解析正常，但 UIStarted=false、运行时权限未授予）；准星与纸角证据全部是 JVM 离屏/字节码/像素复核。需在本人授权的 PICO Space Pro 上授予空间数据权限，用最终包按 README 用 100mm 银杏校准格做三点标定，记录卷尺比对的对齐误差与漂移，另补一张清空身份标识的实体纸取点实拍，替换或补充标注「合成」的详情图。
6. **素材入仓、报名与主体资质。** 备料目录已有 5 张 2560×1440 详情图、方/宽海报、1024 图标加三层源、3 份文案和 SHA256 清单，需复制为新仓 `store/icon-1024.jpg`、`store/square-poster-1024.jpg`、`store/poster-2560x1440.jpg`、`store/detail-1..5.jpg` 并在 yaml 引用（TraceSpace 的 `store/` 结构可作样板，但按取舍结论它只作供体）。本人用实名开发者组织核对国区设备项与发行权，在 PICO Space Program 官网报「Spatial 空间应用创作 / Android 空间应用」，12-19 09:00 前提交；保留原创来源台账，版权字段声明 MIT。

### 亮点

- 赛道与栈高度对口：正是赛规定义的「使用 Android Spatial SDK 开发的 PICO 空间应用」；平面检测 + 头姿 + 透明 AttachmentPanel 的米制三点标定闭环在代码里真实连通，并有失效语义（300ms 头姿新鲜度、1mm 锚点变动、边界不覆盖即撤层）。
- 证据链扎实：14 个 JVM 单测全绿（9+3+2，0 失败），另有实体头显插桩通过记录和像素级独立复核（准星中心直径 3.6mm 全透明、亮/暗纸角像素全保留、刻线对比度约 14.55:1）。
- 体验完整且隐私干净：三点倒计时取点、透明度/大小/1° 旋转/原比例、隐藏对照笔迹、权限拒绝引导；完全离线、无账号、无内购，APK 仅一个 SPATIAL_DATA 业务权限，aapt 实测无 INTERNET/相机/麦克风/存储。
- 备料成熟：国区中英商店字段、隐私草案、审核复现文档、13 个媒体文件加 SHA256 台账齐备；取舍评审确认它是唯一核心 MR 闭环在今天可演示的对象，拆仓路线在同作者其他作品上已跑通。

### 建议

描图台是 8 款里的第一提交候选，也是对比文档建议的主攻底版（另一选项是临摹台接入同一跟踪内核，见看板 W53；由你决定）。本周先由 Codex 完成拆仓副本、Geometry 固化、根 yaml 初稿、素材入仓和 release 脚本；本人并行办实名开发者组织、长期签名密钥、隐私主体信息和真机纸面验收（建议 12-06 至 12-08 第一批）。TraceSpace 的 16 张线稿、中英双语、独立控制台等增强按取舍文档的迁移清单由 Codex 线增量迁入，不影响 0.1.1 内核证据链；若迁移来不及，先以现有银杏单稿冻结提交，增强进商店版本。12-18 完成冻结与提交，不留到截止当天上午。

## 二、点尺 · Point Ruler（kit `examples/spatial-measure`）

- 是什么：纯 Kotlin 原生 PICO Spatial SDK 6.3.4 空间测距应用。共享空间里是中英双语 Compose 启动窗，点击后打开 Mixed 透视全空间 Stage；用 PlaneTracking 三角面与 HMD 头姿前向射线取两点算欧氏距离（米/厘米），支持手柄 A/X 定时取点、三秒倒计时、跟踪中断恢复。被审目录 `/Users/ln/Developer/Personal/pico-space-pro-kit/examples/spatial-measure`，包 `dev.spacepro.measure` 0.1.0/1。
- 核查口径：checker 结果 **PASS 12 · WARN 2 · FAIL 1**，唯一 FAIL 是缺根 `vibelab.yaml`；WARN 为缺 1024 方海报和 APK 时效口径（debug APK 与本模块末提交同步，WARN 来自 monorepo HEAD 是无关 docs 提交）。

### 阻塞项

1. **拆出独立单应用仓并补根清单。** 目录下无 `.git`，是 kit 仓 `examples/spatial-measure` 子目录（34 个跟踪文件；定时取点修复提交 a2131d4 配有回归测试）；kit 根没有 gradlew/settings/yaml，Gradle 根在子目录。照 GazeDrop 先例（`/Users/ln/Downloads/PICO-XR-QA-2026-12-04/SpaceProgram/导出单应用.py` 与 `github.com/Boulea7/gazedrop-xr`）把整个 Gradle 工程（gradlew、app/、artwork/、README、LICENSE）导出为新 GitHub 仓根，填好 yaml 后重跑 checker 到无 FAIL。点尺的 `Geometry.kt` 就在本工程内，不像描图台依赖相邻目录，拆仓没有同步坑。
2. **从零制作商店与赛事素材。** 备料目录只有描图台和 GazeDrop 两套，点尺 grep 零命中、SHA 清单计数为 0。需做 2560×1440 宽海报 1 张、1–7 张同尺寸详情图（可把 QA 目录里四张正式 Compose 入口截图与 MeasureScene 离屏测量画面扩到 2560×1440）、1024×1024 方海报 JPG（≤5MiB）、1024 商店图标（仓内三层 1024 PNG 源加 `artwork/render_icon.py` 可导出），全部入 `store/` 并在 yaml 引用，另写中英商店字段。
3. **撰写并托管简体中文隐私政策。** 仓内与备料目录均无点尺隐私文件。按大陆审核要求写明：仅申请 SPATIAL_DATA（平面/头姿），无 INTERNET/相机/录音/存储；坐标与距离只存当前会话内存，退出、暂挂、失锚即清除；无网络请求、无第三方分析 SDK；`allowBackup=false`；并写清处理目的、共享、查询更正删除撤回与投诉渠道。落成仓内文件并给可访问 HTTPS URL，主体名称与邮箱由本人填实。
4. **完成佩戴真机实物精度复测——核心证据闸门。** 现有证据只到后台安装读回（UIStarted=false）和 02:06 对旧包的 QuietTestRunner 插桩（1 用例通过、合成 1m 命中、0.3×0.4m 标靶对角输出 0.50m）；复测协议文档明确「房间实物精度暂未测定」。需在本人授权设备上佩戴进入混合全空间、授权后，对实体 0.50m 与 1.00m 标尺各记 5 组厘米读数，统计误差中位数/最大值，覆盖手柄 A/X、三秒倒计时与中断恢复，证据落盘 JSON/照片。测距精度是评审实机调试的关键。
5. **独立仓根验证 release 并重跑检查。** 现有 APK/测试均为 debug（APK SHA 前缀 a4114831 与设备读回一致）；在新仓根跑 `./gradlew assembleRelease`（云构建基线 JDK 17/Gradle 8.13/AGP 8.13.2），确认依赖可匿名解析与 16KB 对齐；商店渠道配长期签名，Vibe Lab 云签名则保持 unsigned 契约；以新产物重跑 checker。
6. **本人完成账号与提交。** 实名开发者账号、长期签名待本人办理；现有参赛草稿与移交包只覆盖 GazeDrop，需为点尺新建报名表与 Vibe Lab 作品，赛道确认为 Spatial 空间应用创作，AI 工具/模型字段如实填写，12-19 前提交。

### 亮点

- 赛道判定无争议：Spatial SDK 6.3.4 的 PlaneTracking/HMDTracking 是核心感知路径，Mixed 全空间 Stage 加 Shared Space 平面窗，不是 WebXR/Unity/Go 栈。
- 权限面极小且与功能严格匹配：仅 SPATIAL_DATA 一个业务权限且运行时按需请求、拒绝可跳设置；代码中无相机/录音/WebView/网络 API。
- 测试与分层证据完整：4 个测试文件、21 个 @Test（20 个 JVM 用例全绿 + 1 个真机插桩通过）；针对定时取点写错对象的真实竞争缺陷，修复提交配有回归测试与六组行为对照。
- 素材与代码原创、IP 风险低：`point-ruler.svg` 与三层图标为原创矢量源和 MIT 许可，指定关键词全量 grep 零命中。

### 建议

点尺是「精度说话」的工具型作品，获奖关键在佩戴实测误差数字。建议把真机复测排在本人在场第一批（12-06 至 12-08），Codex 同步拆仓、yaml、隐私政策和离屏扩图。若 12-12 前拿不出 0.50m/1.00m 各 5 组读数与误差统计，建议把点尺作为 Vibe Lab 展示作品而非本届主推参赛项，避免评审实机调试时精度落空；若数据漂亮，它是描图台之外最稳的第二报名项。

## 三、视差放映室 Parallax Studio（kit `examples/stereo-viewer`）

- 是什么：离线原生 PICO Spatial 共享空间应用。打开本地照片/视频（系统文件选择器或「打开方式」content URI），用端侧 MiDaS v2.1 small 单目估深、快速色彩估深或自选灰度深度图，把 2D 媒体逐像素重投影为左右眼立体画面，经 Spatial SDK 的 StereoImage(SideBySide) 送显；支持立体强度、交换双眼、并排检查、视频自适应分辨率帧率、暂停跳转与音画同步校验。被审目录 `/Users/ln/Developer/Personal/pico-space-pro-kit/examples/stereo-viewer`，包 `dev.spacepro.stereoviewer` 0.3.0/4。
- 核查口径：checker **PASS 11 · WARN 3 · FAIL 1**，唯一 FAIL 是缺根 yaml；WARN 含缺 1024 方海报等。Manifest 零权限（无 INTERNET/相机/录音/存储），仅有非必需 headtracking feature 与可选 `libOpenCL.so`。

### 阻塞项

1. **拆出独立仓并推送。** stereo-viewer 是 kit 公开 monorepo 的 `examples/stereo-viewer` 子目录（同仓 15 个示例加 Go 工具），子目录无 `.git`；本机与 GitHub 名下均无 Parallax 独立仓。需把整个 Gradle 工程导出为根含 settings/gradlew/app 的新公开仓并推送。
2. **补根 `vibelab.yaml` 并转 PASS。** 从 starter 复制，如实填 name=视差放映室 Parallax Studio、中英描述、category=application、tags 预设键、features（按真机已验证能力保守勾选）、repo_url 与 commit_sha、ai 字段；重跑 checker。
3. **备齐物料并写隐私政策。** 备料目录只有描图台/GazeDrop 两套，投稿素材也全是 GazeDrop；Parallax 缺 1024 方海报（checker WARN）、2560×1440 横海报与 1–7 张详情图、1024 图标 JPG、中英商店字段；仓内只有两张 README webp 和 QA 目录小图。项目无任何隐私文件，需写简体中文隐私政策并给可访问 URL——零权限、全离线、只经系统选择器读用户授权媒体、模型权重内置且推理无需联网，是起草的核心事实；MiDaS（MIT）、EfficientNet-Lite3（Apache-2.0）、LiteRT 与 NPS 公共领域照片的署名要在商店/仓内许可文件中保留。
4. **出 release 长期签名包。** 现被检 APK 为 debug 签名（SHA 前缀 f1b457fb，约 68.8MiB），体积超 50MiB 警告线但低于 100MiB 硬限；需 assembleRelease + 长期签名（或 Vibe 云签名 unsigned 契约），重跑 checker 并复核对齐与权限。
5. **补齐 0.3.0 真机佩戴验收闭环。** 14 项音画/播放测试只在 Android 15 静音模拟器通过；0.3.0 APK 虽在实体 PICO Space Pro 读回且 SHA/签名一致，但回执 UIStarted=false。需在真机跑 androidTest 14 项或手动验收佩戴双眼融合、实体扬声器声画同步、手柄、系统文件选择器与「打开方式」、退出续播，留存新回执。
6. **报名并锁定赛道口径。** 现有参赛草稿的七款选择表未列入视差放映室；需本人在 Space Program 官网报名、Vibe Lab 建作品并提交独立仓地址+Commit，按主要技术栈报 Spatial 空间应用创作/Android 空间应用，提交说明如实写第三方模型与素材许可。

### 亮点

- 技术深度与完成度在 8 款中突出：完整「2D 媒体 → 端侧单目深度（GPU+CPU 回退）→ 逐像素双眼重投影 → SideBySide 送显」管线，三种深度来源、2% 视差上限、Alpha 保留、按帧成本自适应分辨率、音频时钟同步（README 数据 22.75fps、音钟 P95 33ms）。
- 验证链扎实：10 个测试文件 38 个方法，5 个 JVM 套件 23 项全绿，5 个 androidTest 14 项模拟器全过；另有桌面真实模型推理校验和十余份 QA 交叉核对，且诚实标注未验项。
- 合规姿态好：Manifest 零权限、全离线、allowBackup=false、仅 arm64、原生库 16KB 对齐；IP 关键词零命中，素材与模型许可链清晰。

### 建议

视差放映室是「技术分」最高的 kit 原生作品之一，但它的缺口是全套发行物料加真机音画验收，且 APK 体积大、模型许可要在提交材料里讲清，15 天内与描图台并行主推会分散 Codex 和本人的真机时间。建议本届先完成拆仓、yaml、隐私与素材，作为 Vibe Lab 重点展示作品和商店候选；若 12-12 前真机 14 项与佩戴音画验收顺利，可升级为本届第三报名项（与 Neon 视真机档期决定是否都报）。

## 四、引力邮差 Orbit Courier（kit `examples/orbit-courier`）

- 是什么：全离线引力弹弓投递游戏。固定星图上反向拖拽蓄力，把邮船沿每秒 120 步软化引力积分轨迹送进三条邮路的接收绿环；提供逐样点一致的轨迹预报、真实航迹回放、32KiB 本机存档、离线好友挑战码和 WebXR 双眼空间桌面。Android 包是 Kotlin 传统 Activity + WebView 薄壳，由回环 HTTP 服务托管同一份本地 web 资源，沉浸模式经 PICO 浏览器 WebXR 启动。被审目录 `/Users/ln/Developer/Personal/pico-space-pro-kit/examples/orbit-courier`。
- 核查口径：checker **PASS 7 · WARN 1 · FAIL 3**：示例根缺 `settings.gradle` 等 Gradle 根文件（Gradle 根实际在 `android/`）、根缺 `vibelab.yaml` 等结构问题；Manifest 仅 INTERNET 一项权限（供回环服务）。

### 阻塞项

1. **拆出独立仓并修正跨目录构建引用。** 把 `orbit-courier`（`web/`、`android/`、README、ASSET_CREDITS、preview.webp）导出为新 GitHub 仓（如 `Boulea7/orbit-courier`，journal 核查时该仓不存在），使仓库根即 Gradle 根；必须修正 `android/app/build.gradle.kts` 中 `rootProject.file("../web")` 等指向 `../web`、上层目录的路径——要么把 `web/` 放到新仓与 `android/` 的对应相对位置并按 Vibe Lab 构建根约定配置，要么把 android 工程提升到仓根、web 放仓内子目录并改写资源路径，保证云构建能找到 web 资源。
2. **在 Gradle 根补 `vibelab.yaml` 并重跑至 FAIL=0。** category=game；tech_stack 可用团队已验证的自定义串 `webxr_android_hybrid`（CLI 自定义值 ≤20 字符；网页表单「其他」限 10 字符需另选）；features 只勾真机已验证项；ai 字段按实际填。
3. **备齐规格素材入 `store/`。** 现有 QA 截图多为 1360×770、预览视频 820×480，均不达标；需 1024×1024 JPG 图标（≤4MB）、2560×1440 宽海报与 1024 方海报（JPG ≤5MB）、至少 1 张 2560×1440 详情图，可用 `vibelab-starter/tools/make_poster.py` 从现有画面重制；视频若要交需重导 1080p H.264。
4. **补简体中文隐私政策。** 全树无隐私文件；事实面很小：进度/回执/挑战仅存浏览器 localStorage 与 WebView DOM Storage（档案上限 32KiB、按来源隔离），web 源码零外部请求，INTERNET 仅用于回环服务，无相机/麦克风/位置；据此起草并部署 URL。
5. **解决签名与构建时效。** 现交付 APK 为 Android Debug 签名且 debuggable；应走 Vibe Lab 云打包（平台签名、release unsigned）或本人配长期 release 签名，并用当前源码重建 APK（checker WARN 现有 debug APK 时间早于 orbit 末提交），重建后重跑 checker、Node 测试与 Kotlin 单测。
6. **真机验收与赛道书面确认。** 需在实体 PICO Space Pro 对最终版做佩戴前台验收：跳转 PICO 浏览器带 WebXR 交接、真实手柄/手势射线、持续双眼帧率与晕动舒适度、赛规准入要求的连续 30 分钟无崩溃（目前 1.1 仅后台读回）；同时就「WebView 薄壳 + 空间窗口元数据 + 浏览器 WebXR、未使用 Android Spatial SDK」能否按 Android 空间应用/Spatial 赛道参赛，向主办方书面确认。

### 亮点

- 玩法闭环与工程质量扎实：三条可通关轨道，预报与飞行共用同一 120Hz 积分并逐样点比对；本次复跑 Node 测试 19/19 通过，Kotlin 服务测试 2/2 通过，`spatial-lint --strict` 19 文件 0 错误 0 警告。
- 极轻量、全离线、隐私姿态好：零 npm/Three.js 依赖，APK 仅 2.96MiB；CSP 严格、WebView 禁文件/内容访问并拦截非本源请求；唯一第三方月图有 NASA 公有领域署名与哈希核验。
- 已有真机插桩回执（v1.0 Runner 在系统 WebView 跑通安全源→投递→暂停）和受控 WebXR 眼视图 0 GL 错误记录；拆仓/云打包/素材流水线有 GazeDrop、Neon 两个同架构先例。

### 建议

引力邮差的玩法和代码质量够格参赛，真正的前置是赛道口径：它与 Neon、回声、借景同属「WebView 壳 + 浏览器 WebXR」交叉形态，在主办方书面确认前不要按 Spatial 赛道报名。建议 Codex 先做拆仓与路径修复、yaml、隐私和素材（机械工作约 1–2 天），本人同步发工单问赛道；若确认可归「沉浸内容创作」且真机 30 分钟验收通过，可加入本届报名序列；否则作为 Vibe Lab 游戏作品先上线，不压 12-19 主推。

## 五、回声花园 Echo Garden（kit `examples/echo-garden`）

- 是什么：原创听辨-记忆-演奏音乐空间游戏。六株固定位置植物各有名称/编号/剪影/合成音色，玩家先听花开顺序（首句月莲-铃兰-蓝晶=2-1-3）再按序回奏；九句 42 音分三章并自动编和声，支持键盘 1-6、触摸、PICO Browser WebXR 手柄/手势射线与手边琴键、花谱码跨端交换。被审目录 `/Users/ln/Developer/Personal/pico-space-pro-kit/examples/echo-garden`，包 `dev.picospace.echogarden` 1.1.2。
- 核查口径：checker **PASS 11 · WARN 2 · FAIL 2**：①仓库结构发现 2 个 `com.android.application` 模块（`smoke` 与 `app`），Vibe Lab 要求恰好一个；②根缺 `vibelab.yaml`。Manifest 仅 INTERNET 权限（回环服务）。

### 阻塞项

1. **拆出独立单应用仓并处理双 application 模块。** echo-garden 是 kit 公开 monorepo 的 `examples/echo-garden` 子目录、无自己的 `.git`；最新提交 cf2cc56 只在 `origin/feat/white-spatial-starters`，不在 origin/main，导出时要确保包含该提交。目录内 `smoke/` 是第二个 application 模块，拆仓时要么把它改为 `com.android.library`（或测试夹具模块），要么移出应用仓，使 checker 结构项转 PASS；然后仿 GazeDrop 先例推送新公开仓。
2. **在仓根补 `vibelab.yaml`。** 据实填 name=回声花园 Echo Garden、slogan/description、category=game、version 1.1.2/versionCode 4 说明、repo_url 与完整 commit_sha、ai_tool/ai_model 按实际（Codex/Claude Code 工作流）填写；tech_stack 无 WebView/WebXR 预设，CLI 自定义值 ≤20 字符；tags 用官方预设键。
3. **制作并入库全套素材。** 备料目录没有 Echo Garden 任何素材；仓内仅 `docs/media/echo-garden-play.webp`（1280×800），QA 的 8 张 PNG 为 1280×800 或 390×844、录像 1000×640，均不达规格；需导出 1024×1024 JPG 图标（当前只有矢量 `garden_icon.xml`）、2560×1440 宽海报、1024 方海报（checker WARN）、至少 1 张 2560×1440 详情图（XR 演奏镜头需真机），入 `store/` 并引用。
4. **撰写并托管隐私政策。** 全目录无隐私文件；数据面很小：Android 宿主用 SharedPreferences 存阶段与经正则校验的花谱码，Web 端用 localStorage 存九句进度，HTTP 仅绑回环，只有 INTERNET 权限；仍需出中文隐私草案并给公开 URL。
5. **确认赛道归属。** 作品是传统 Activity + 系统 WebView 宿主（Manifest 注释明示未用 Spatial Compose SDK、构建文件无 com.pico.spatial 依赖）加 Three.js WebXR 沉浸模式（跳转 PICO Browser），按赛规四类定义字面均不严格吻合；需向 PICO 官方书面确认归「沉浸内容创作」还是其他口径，报名前定赛道。
6. **发布构建、签名与真机前台验收。** 现 debug APK 为 Android Debug 签名、debuggable；需在独立仓 assembleRelease + 长期签名（或云签名）后重跑 checker；1.1.2 包在实体头显仅后台安装读回（UIStarted=false），需真机前台跑通九句 42 音完整流程，补验窗口触控、WebXR 手柄/手势射线、HRTF 双耳方位、指尖琴键、双眼渲染与舒适度，并做连续 30 分钟稳定性记录。

### 亮点

- 玩法完整、验证链扎实：九句 42 音通关、错音保留正确前缀、静音可凭轮廓/编号/时序通关、进度自动存档、花谱码跨浏览器交换；本次复跑 `node --test test/*.test.mjs` 9/9 通过，kit CI 已把该测试 glob 纳入门禁；1.1.2 APK 与实体头显多版本读回一致，18 个打包 Web 资产与三份 MIT 许可逐字节校验。
- 原创与合规风险极低：植物、曲谱、合成音色、图标、场景全部原创，IP 关键词零命中；Three.js 等许可随源码和 APK 分发；权限仅 INTERNET 且只服务回环。
- 空间/跨端演示性强：同一局覆盖键盘、窗口触摸、PICO Browser WebXR 射线选花与身体前方两排琴台、Web Audio HRTF；可坐姿、场景固定无自动移动、离窗/结束会话自动暂停并停余音；有真实演奏录像、流程截图和独立复玩记录。

### 建议

回声花园是 8 款里「玩法叙事最贴合空间展示」的游戏之一，音乐听辨机制在评审演示中容易出彩，但它和引力邮差、借景邮票共享同一个赛道裁定问题，且双 application 模块是其他作品没有的结构坑。建议 Codex 优先处理双模块与拆仓（这是 checker 两个 FAIL 中唯一的工程结构项），素材用真实演奏录像/截图扩制；本人同步确认赛道。若主办方认可 WebXR 混合形态归沉浸内容创作、且真机完整流程验收通过，可作为本届游戏类报名的有力候选；否则先上 Vibe Lab。

## 六、借景邮票 · Perspective Postcards（kit `examples/perspective-postcards`）

- 是什么：原创「借景」视差解谜小游戏。移动视点让分布在不同深度的三件程序绘制纸雕在特定位置拼成鲸尾/帆船/狐狸，拍摄并导出带日期的 1600×1000 明信片；交付物是零第三方依赖的原生 Web 游戏（Canvas 2D + 原生 WebXR）套 Kotlin 传统 WebView 回环壳的 Android APK。被审目录 `/Users/ln/Developer/Personal/pico-space-pro-kit/examples/perspective-postcards`，包 `dev.picospace.postcards` v1.0。
- 核查口径：checker **PASS 12 · WARN 2 · FAIL 1**，唯一 FAIL 是缺根 `vibelab.yaml`；WARN 含缺 1024 方海报。Manifest 仅 INTERNET 权限（回环服务显式绑定本机回环），另有非必需 headtracking feature。

### 阻塞项

1. **拆出独立单应用仓。** 目录是公开 kit monorepo 的 `examples/perspective-postcards` 子目录、无 `.git`；kit 根是 Go CLI 工程（go.mod，无 settings.gradle），云打包无法从根构建。仿导出脚本与 gazedrop-xr 先例把目录导出为新 GitHub 仓根（根即 settings.gradle.kts + gradlew + app），推送并取得完整 commit SHA。本作品结构干净（`app/`、`web/`、`tests/`，app 构建文件无 dependencies 块），拆仓没有跨目录依赖坑。
2. **在新仓根补 `vibelab.yaml`。** 复制 starter 并据实填写 name/slogan/description（首行赛事前缀以当期官方表单为准）、category=game、tags 预设键、icon/landscape/detail_images 路径、version.notes、repo_url/commit_sha/tech_stack/ai 字段/features。
3. **制作规格素材。** 现有文件均不达标：仓内 `media/saffron-quay.jpg` 仅 960×600、web 图标最大 512 PNG、QA 截图 1280×820、导出明信片 1600×1000；需 1024×1024 JPG 图标（≤4MB）、2560×1440 宽海报与 1024 方海报 JPG（≤5MB）、至少 1 张 2560×1440 详情图。可从 QA 目录的试玩复核截图与明信片成品重制/放大，用 starter 的 make_icon.py/make_poster.py 管线导出。
4. **撰写并公开简体中文隐私政策。** 仓库无任何隐私文件；隐私姿态极简可核验：无账号、无远程素材/遥测/第三方请求（唯一 socket 是回环）、仅 INTERNET 权限、无摄像头/录音/存储运行时权限；玩家数据仅存 localStorage 与应用私有缓存，明信片由用户经系统文件保存器主动写出，allowBackup=false。按此起草并部署 URL。
5. **真机佩戴验收与稳定性。** 现 APK 为 Debug 签名（debuggable），需换长期发布签名或走云签名；在实体 PICO Space Pro 装最终包，实测佩戴 WebXR 双目取景（沉浸模式由系统浏览器承担）、手柄扳机/捏合拍摄、侧面视点、系统文件保存器导出；设备上已构建的 PostcardSmokeRunner 因头显热状态暂缓未跑（回执注明 UI 未启动、佩戴交互未验），需补跑并补赛规要求的连续 30 分钟无崩溃记录。
6. **赛前书面确认赛道并由本人提交。** 本作品是传统 Activity + WebView 壳且未依赖 Android Spatial SDK，核心空间体验是系统浏览器内的纯 WebXR，按 rules.txt 四种作品类型严格比对均不直接吻合，规则规定交叉形态由主办方确认；kit 文档也注明 WebXR 原型参赛归属需另行确认。需向 PICO Space Program 书面确认赛道后，由本人完成官网报名与 Vibe Lab 提交。

### 亮点

- 创意与空间契合度高：「移动视点让不同深度纸雕在特定位置拼成图案、转到侧面看间距」是为双目视差和头部运动量身设计的空间原生玩法，且有真实几何判定（测试校验目标轮廓前顶点对齐、普通键盘步长可解），不是静态展示；三景（鲸落湾/橘帆港/苔原谷）成辑，闭环含误拍提示、撤销、续玩、相册、重拍和可带走的带日期明信片，差异化明显。
- 工程轻量且证据完整：零第三方运行时依赖，APK 仅 2.34MiB，zipalign -P16 与 16KB 页对齐通过、单 arm64；本次复跑前端测试 7/7 通过，spatial-lint --strict 13 文件 0 错误 0 警告，CI 三个 job 全 success。
- IP 与隐私风险低、发行管线成熟：美术代码全原创、许可随包，12 个 IP 关键词零命中、源码无外部 URL；同作者 GazeDrop 已走完「导出单应用仓 → 根 yaml → 云构建 → 商店素材 + 隐私草案 + 参赛移交包」全流程，可直接复用。

### 建议

借景邮票是四款 kit 混合栈里创意最锋利、体积最小、拆仓最干净的一款，适合作为 Vibe Lab 的「空间玩法演示」名片；但它的参赛资格同样卡在赛道裁定。建议 Codex 先完成拆仓与素材管线（这款的素材可以直接用明信片成品和三景截图，制作量小于其他几款），本人把赛道确认工单和真机验收排在 12-10 前；若主办方给「沉浸内容创作」口径且 SmokeRunner/30 分钟验收通过，它是性价比很高的本届加报项。

## 七、Neon Coaster XR / 霓虹过山车 XR（独立仓 `neon-coaster-xr`）

- 是什么：完整自研的 WebXR 过山车游戏，三条路线（雨线城约 1162.6m 霓虹俯冲、魔导城堡约 1066.2m 星夜快线、潮汐邮路约 598.4m），含 Catmull-Rom 轨道物理、自定义 GLSL、实例化城市场景、合成音频、计分/连击/邮戳玩法和本地排行榜；Android 包是 Kotlin 壳：回环 HTTP 服务托管内置 `game/dist`（Three.js 0.174 + Vite 6），来源锁定的 WebView 加载，VR/MR 沉浸模式经 JS Bridge 跳转 PICO Browser 的 WebXR 运行时。仓库 `/Users/ln/Developer/Personal/neon-coaster-xr`，公开远端 `github.com/Boulea7/neon-coaster-xr`，包 `dev.neoncoaster.xr` 0.1.0/1。
- 核查口径（两个口径都在 journal）：对**仓库根**运行 checker 为 **PASS 2 · WARN 4 · FAIL 5**，主因是仓根缺 `settings.gradle`/wrapper（Gradle 根在 `android/`）、根无 `vibelab.yaml`；对 **`android/` 子目录**运行 checker 为 **PASS 16 · WARN 5 · FAIL 16**，16 个 FAIL 全部是清单格式问题而非工程缺陷。

### 阻塞项

1. **先裁定赛道归属（头号准入风险）。** 工程无 `com.pico.spatial` 依赖、无 Compose/Spatial Activity，核心沉浸体验是 Three.js WebXR 经 PICO Browser 进入 immersive-vr/AR；按赛规四种作品类型严格比对，它不属于 Android Spatial SDK 应用，也不是 Unity/Unreal，更接近「沉浸内容创作」。报名前应以赛事表单/工单取得书面口径，不要直接报 Spatial。
2. **修 `android/vibelab.yaml` 的 16 个 FAIL（小时级，Codex 可立即做）。** `category: Games` 非法，改为 `game`；7 个自由文本 tags（WebXR、Roller Coaster、VR Game、MR Passthrough、PICO Space Pro、Cyberpunk、Arcane）都不是官方预设键，CLI 路线只保留 1 个最贴切的 `vibelab_server_vibe_app_tag_*` 键，其余卖点放网页表单自定义标签或简介；5 条整句 `build.features` 改为 9 个枚举键且只声明真机已验证能力（按代码输入可保守勾 `controller_support`、`mixed_reality`；手部捏合射线不等同已验证 hand_tracking，眼动未实现不要勾 eye_tracking）；把宽海报、方海报、详情图路径填入 `landscape`/`square_poster`/`detail_images`。
3. **按单应用仓形态处理仓根。** 团队既定做法是把 `android/` 提升为仓库根导出单应用 Git Bundle（GazeDrop 先例与 `Vibe-Lab-独立发布.md` 有记录），或按 Vibe Lab 文档配置构建根；清单随 Gradle 根移动后，对新仓根重跑 checker。
4. **补齐并规范化素材。** 备料目录与投稿素材目录都没有 Neon 物料；仓内 `android/assets/banner-wide-2560x1440.png`（2560×1440 但由 1280×720 放大）、`banner-square-1024x1024.png` 与 1024 图标是 PNG，规则素材口径要求 JPG 且详情图需 2560×1440；现有真机 webp 截图只有 1280–1600px 宽。需新制 5–6 张 2560×1440 详情图（XR/MR 镜头必须真机）、转 JPG、统一放 `store/` 并在 yaml 引用；详情视频选做。
5. **隐私政策与正式签名。** 仓内无隐私文件；应用 100% 离线、资源随包、回环服务只绑本机、无账号/IAP/分析/远程服务器，隐私事实简单，写中英草案填实主体与 URL 即可。现头显包为 Android Debug 签名、debuggable，release 构建还无条件挂 debug signingConfig；需改签名开关、默认产出 unsigned 走云签名，或建长期 keystore 显式 v2/v3。
6. **最终候选包佩戴级真机验收。** 设备读回包与本地 debug APK 逐字节一致，但前台佩戴测试确认字段为否，验收文档自认佩戴舒适度与扬声器输出待验，且被检 APK 早于最后提交两分钟。需用最终候选包在实体头显完成三路线佩戴端到端、VR/MR 切换、手柄/视线输入、音频与舒适度，记录 72/90 FPS、60 分钟热电、冷启动与连续 30 分钟无崩溃。
7. **IP 命名收口。** 素材授权本身干净（Poly Haven CC0 海岸扫描保留 CREDITS、Three.js/Lucide 许可核对、原创插画），但 `Cyberpunk/2077` 命名体系命中关键词（轨道内部 ID `nightCity2077`、主题键 `cyberpunk` 等）。「Cyberpunk」作为风格描述风险可控，`2077` 与 `nightCity2077` 直接关联知名作品命名，建议在参赛包与商店字段中改为原创霓虹主题命名（内部 ID 可保留但对外素材/文案不出现），或由本人评估商标风险后决定。

### 亮点

- 完成度在 8 款中最高之一：三条可玩路线、原创轨道物理与 shader、合成音频、本地排行榜、中英双语、暂停/舒适晕影与 MR 透视座舱；4 个 Vitest 文件在最新 CI 全过（团队验收 44 项 Web 用例），Android 回环服务 3 个 JUnit 用例 0 失败，GitHub Actions 完整。
- 性能证据链突出：桌面生产构建连续 21,765 帧平均 60.00FPS、p95 16.8ms、超 50ms 为 0、WebGL 上下文丢失 0；XR 遮挡暂停与音频 ducking 有离线量化验证。
- 独立公开仓、提交历史活跃、CI 存在；平台物料基础好（图标/方海报/宽海报已在仓且通过物料检查），合规核查文档已把规格、签名、隐私、性能列成核对表；已有 2 分钟真实头显演示分镜和截图录像可剪参赛视频。

### 建议

Neon 不缺产品，缺的是「按赛事契约填表 + 仓根归位 + 补真机证据 + 定赛道」。建议 Codex 当天先修 yaml 16 个 FAIL 和签名开关（这一步能让 `android/` 口径 checker 转 PASS），随后做仓根提升与素材转制；本人并行发赛道确认工单、准备签名与隐私主体、安排 12-08 前真机录制与性能走查。若赛道确认可报沉浸内容创作且真机证据补齐，Neon 是本届游戏类的主力候选之一；若赛道口径不利或真机性能不达标，则把目标定为 Vibe Lab 展示 + 商店上架，不占 12-19 主推名额。IP 命名改名应在提交前由 Codex 完成对外文案与素材层面的收口。

## 八、Buffin Spatial（Buffin for PICO Space Pro，`apps/pico-apk`）

- 是什么：Buffin 是面向软件工程师的 AI 开发工作台（Mac 常驻 daemon、桌面壳、CLI、React 工作台，管理任务、agent 会话、worktree、终端与代码评审）；PICO 客户端是 `buffin-ai/buffin` PR #569 新增的配对头显端：Kotlin + PICO Spatial SDK Spatial Compose 多窗口壳内嵌 React 19/@webspatial 工作台，经固定证书 E2EE 配对连接个人 Mac 上的 Buffin daemon，在头显上读会话、回复 agent、审阅 diff、开终端。集成 worktree `/Users/ln/Developer/Personal/buffin-pico-v32-20261203`（分支 `integrate/spacepro-pico-pr569`，HEAD 4dad1a83），Android 工程在 `apps/pico-apk`，包 `dev.buffin.spatial`。
- 核查口径：对 worktree **仓根**运行 checker 为 **PASS 0 · WARN 5 · FAIL 6**（5 个 FAIL 因仓根不是 Gradle 工程根：缺 settings/wrapper/SDK 识别/根 yaml；另 1 个是禁用项扫描把 `apps/desktop/.env.local.example` 误判为密钥文件）；对 **`apps/pico-apk` Gradle 根**运行则为 **PASS 16 · WARN 3 · FAIL 2**，两个 FAIL 是缺 2560×1440 宽海报与 1–7 张详情图，WARN 为缺 1024 方海报、简介首行缺赛事前缀、AI 字段 19 字符超网页表单「其他」10 字符限制。

### 阻塞项（为什么清单只差两张图也不建议本届提交）

1. **不是独立应用仓，且源 PR 未合并。** 目标目录的 `.git` 是指向 `/Users/ln/buffin/.git/worktrees/buffin-pico-v32-20261203` 的 worktree 指针，源仓 `github.com/buffin-ai/buffin` 是 PRIVATE，PR #569 状态 OPEN；`apps/pico-apk` 是含 daemon/desktop/cli/spatial 多应用 monorepo 的子目录，其 yaml 写 `repo_visibility: private`。赛事与 Vibe Lab 要求公开可访问仓与锁定 commit、云构建要求 Gradle 根即仓根。若要参赛必须把 pico-apk 拆成独立公开仓（或用 Deploy Key + 明确构建根），并消除跨目录依赖：把 `apps/spatial` 的 Vite 构建产物 dist 随仓或纳入该仓构建，改写 `app/build.gradle.kts` 读取 `../../packages/api/src/hello.ts`（PROTOCOL_VERSION==32 硬校验）与 `packages/build-info` 版本号的逻辑。
2. **协议版本与设备在用包错配，缺一个「确定能工作的同版包」。** 构建期 Gradle 硬校验协议版本必须为 32、运行期严格比对；而设备读回的现有回执对应日用 v7 包（SHA 前缀 fea22806，路径在 protocol-7-private 目录）与独立 applicationId 的 QA32 轨道包；journal 的真机证据显示同版 v32 标准包与仓内 release-unsigned 包没有同版头显读回。在 Mac 常驻栈单轨升到 p32 或客户端加版本协商/不匹配降级卡片之前，提交包能否连上真实 daemon 没有闭环。
3. **佩戴态端到端验收与 30 分钟稳定性缺失。** 已有证据很强：安装/回滚读回、签名一致、E2EE 配对、真实 Agent 约 9 秒返回约定标记、真实 PTY 终端接管、diff 双窗、未授权/撤证拒绝都有 JSON 回执；但这些多为宿主侧/安装级证据，文档自认「头显手柄点选并发起首条消息仍待佩戴验证」。需用最终签名的 4dad1a83/v32 同版 APK 在实体头显完成配对→选目录→启动 Agent→首条消息→会话/审批/diff/终端全流程，并按赛规做连续 30 分钟无崩溃/卡死/数据丢失验收。
4. **权限与数据敏感度高，隐私材料全缺。** Manifest 声明 INTERNET、ACCESS_NETWORK_STATE、RECORD_AUDIO（语音听写，运行时申请），无 CAMERA/存储/位置；配对凭据写入 AndroidKeyStore，网络配置全局禁明文仅回环例外。客户端处理真实开发会话、代码 diff、审批与终端内容，敏感度远高于 kit 本地工具；仓内与备料目录均无 Buffin 隐私政策，需写明数据边界（项目文件/会话/终端留在 Mac，头显仅存配对凭据）、录音用途、E2EE/Keystore、UGC 内容审核与举报机制，并部署公开 URL，主体应与 buffin-ai 组织运营主体一致。
5. **商店素材与提交元数据停在开发态。** 缺宽海报、详情图、方海报与商店字段；`vibelab.yaml` 的 version.name 仍是 `0.0.0-dev`、notes 是开发构建说明；`ai_tool="Antigravity + Codex"`、`ai_model="Gemini, GPT-6"` 需与真实工具链核对；现有头显包均为 Debug 签名，需确定 Vibe 云签名或长期 keystore 与发行主体。
6. **它不是为赛事从零做的作品。** Buffin 的目标是真实产品发布，依赖 Mac 端配套与真实工作数据；参赛只是附带可能性。在 PR 合并、协议单轨、拆仓、隐私素材、同版真机验收全部清零前赶 12-19，风险集中在审核中暴露配对与数据链路问题。

### 亮点

- 生产级工程底子：PICO Spatial SDK 原生空间能力落地完整（1280×780 主窗口容器、独立 Diff 窗口、3D 拓扑布局、三层+SDF 图标、中英双语）；27 项 Android JUnit 全绿、spatial 工作台 v32 93 项通过、Android lint 零错误；PR head 的 GitHub CI 全绿；checker 对 `apps/pico-apk` 工程与 APK 16 项 PASS（约 26.2MiB、2 个 .so 均 16KB 对齐、APK 时效 PASS、图标 PASS）。
- 真实端到端验收证据链可复核：安装 SHA 读回一致并保留 UID/签名/首装时间；E2EE 配对、真实 Codex 应答标记、Bash PTY 接管、设置回读、diff 双窗、拒绝路径均有 JSON 回执与复跑脚本。
- 安全基线与 IP 干净：权限最小化、禁明文、E2EE + Keystore；IP 关键词零命中，海鹦品牌图标为自有、主仓 Apache-2.0，第三方图标隔离在仓外私有 debug 包，许可清单清晰。

### 建议

本届**不把 Buffin 列为参赛作品**，按产品轨道推进：先完成 PR #569 的评审修复与合并 → Mac 常驻栈单轨升级 p32（或落地协议协商）→ 做佩戴态配对/语音/终端/diff 端到端与 30 分钟验收 → 补双语隐私政策、store 全套素材、真实版本元数据与长期签名 → 再决定拆独立公开应用仓走 Vibe Lab/商店。若本人仍坚持赶本届，最低前置是上述 1–3 项全部清零，这不是几天的机械收尾；本文与本次任务均未对 Buffin 仓做任何修改或提交。

## 九、要上 Vibe Lab：从 kit 拆出独立仓库的清单与步骤建议

拆不拆、拆哪个产物、用哪条路线，属于 Codex 与本人的决定；`docs/reviews/TRACING_APPS_COMPARE.md` 已给出描图台的底版结论（以 kit 的 tracing-table 为底，TraceSpace 作供体）。本节把 8 款共用的拆仓契约和各作品的具体坑列成清单。

### 9.1 硬性契约与各作品拆法

Vibe Lab 一仓一应用的硬性前提：一个仓库只对应一个应用；GitHub 仓库根就是 Gradle 根（根目录有 `settings.gradle.kts`、`gradlew`、`app/`）；根目录有填好的 `vibelab.yaml`；仓库公开、`build.commit_sha` 锁定推送后的完整 SHA；store 图片路径全部在仓内。

- **描图台**：导出 `examples/tracing-table`（40 个跟踪文件）。必做：把 `examples/spatial-measure/.../Geometry.kt` 固化进新仓并改掉 `app/build.gradle.kts:43-50` 的跨目录 Sync 任务；素材从 Downloads 备料目录复制为 `store/` 规范命名；隐私可从 TraceSpace 供体迁入双语 PRIVACY；按取舍结论把 TraceSpace 的线稿/双语/控制台等增强交 Codex 增量迁移。
- **点尺**：整体导出 `examples/spatial-measure`（34 个跟踪文件），`Geometry.kt` 本就在工程内，无跨目录坑；素材与隐私从零做。
- **视差放映室**：整体导出 `examples/stereo-viewer`；注意 APK 约 68.8MiB（模型与样片内置），确认体积口径与云构建限制；许可署名（MiDaS/EfficientNet/NPS）随仓。
- **回声花园**：导出 `examples/echo-garden` 前先把 `smoke/` 第二个 application 模块改为 library/夹具或移出；确保包含只在特性分支 cf2cc56 上的最新提交。
- **引力邮差**：目录是 `web/` + `android/` 两层，Gradle 根在 `android/` 且构建引用 `../web`；导出时要么保持 `新仓/android` + `新仓/web` 并按 Vibe Lab 构建根约定配置，要么把 android 工程提升到仓根、web 放仓内子目录并改 `build.gradle.kts` 的资源路径。
- **借景邮票**：直接导出 `examples/perspective-postcards`，结构最简单，无外部模块依赖。
- **Neon Coaster**：已是独立公开仓，无需「从 kit 拆」；要做的是把 Gradle 根从 `android/` 提升到仓根（GazeDrop 导出 Bundle 是样板），或在 Vibe Lab 配置构建根；同时修 `android/vibelab.yaml` 的 16 个枚举 FAIL 并把清单放到新根。
- **Buffin**：本届不拆。未来拆时以 `apps/pico-apk` 为仓根，需带入 `apps/spatial` 构建产物、解除对 `packages/api/src/hello.ts` 协议常量和 `packages/build-info` 的跨目录读取，并先解决 PR 合并与协议单轨；源仓目前私有。

### 9.2 通用步骤（按顺序）

1. 先做路线决策并只保留一个提交对象：一个赛事作品对应一个公开仓和一个锁定 commit，不要让 kit 子目录、拆出仓、演进仓同时作为提交对象。
2. 优先用已验证的导出脚本 `/Users/ln/Downloads/PICO-XR-QA-2026-12-04/SpaceProgram/导出单应用.py`（GazeDrop 先例 `github.com/Boulea7/gazedrop-xr`，附 Git bundle 与单应用构建回执）保留提交历史；手工复制时带齐 `gradlew`、`gradle/wrapper/`、`build.gradle.kts`、`settings.gradle.kts`、`gradle.properties`、`app/`、`artwork/`、`web/`、`calibration/`、`README.md`、`LICENSE` 与许可/素材来源文件。
3. 建公开仓并推送：`gh repo create Boulea7/<repo-name> --public --source=<新仓路径> --push`；先核对 `gh` 登录主机与账号是本人身份；推送后记录完整 SHA 回填 yaml。不用 GitHub 云打包时可按 vibelab-starter 文档配 PICO Deploy Key，密钥不得入仓。
4. 从 `/Users/ln/Developer/Personal/vibelab-starter/vibelab.yaml` 复制根清单，按 `docs/VIBELAB_RULES.md` 填写：repo_url 与实际仓一致；commit_sha 锁定；中英 name/slogan/description 与商店字段一致；category 工具用 `application`、游戏用 `game`；tags 走 CLI 恰好 1 个官方 `vibelab_server_vibe_app_tag_*` 预设键；features 只用 9 个枚举且只声明真机已验证能力；tech_stack 自定义串注意 CLI ≤20 字符、网页表单「其他」≤10 字符；ai_tool/ai_model 与真实工具链一致。
5. 素材入仓按约定命名：`store/icon-1024.jpg`（1024×1024、≤4MB）、`store/square-poster-1024.jpg`（1024×1024 JPG ≤5MiB）、`store/poster-2560x1440.jpg`（2560×1440）、`store/detail-1..7.jpg`（2560×1440、单张 ≤5MiB，表单口径建议 ≤2MB）；PNG 源转 JPG，放大图要重制而非拉伸。
6. 隐私政策落地：仓内放 `PRIVACY.md`（简中必备、建议中英双语），部署到公开 HTTPS（GitHub Pages 或等价托管），确认浏览器可直接打开、无占位；主体法定名称、隐私邮箱、生效日、适龄说明由本人填实；政策声明权限与最终 APK 的 aapt 实测一致。
7. 签名与 release：商店正式渠道建长期 keystore（强密码、离线备份、建议有效期 ≥25 年），`keystore.properties` 不入库，release 显式 v2/v3；走 Vibe Lab 云签名则保持默认产出 `app-release-unsigned.apk`，不要像 Neon 现配置那样把 release 无条件挂 debug signingConfig。
8. 重跑检查与测试：新仓根执行 `python3 -I /Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_check.py <新仓根>`，目标 FAIL=0、WARN 逐条确认；同时跑 `./gradlew testDebugUnitTest` 与各 web 作品的 `node --test`，保留 JUnit/Node 结果；release 包用 aapt 权限、apksigner、zipalign -c -P 16 复核。
9. 真机验收后再冻结：用最终签名包在本人授权的 PICO Space Pro 上完成各作品的纸面/精度/音画/交互/30 分钟验收，证据 JSON、照片、录屏存入 QA 目录并在 README/验收文档引用；真机后代码若改动，重新出包、重跑 checker、更新 commit_sha。
10. 报名提交：在 PICO Space Program 官网用本人实名开发者组织报名，Vibe Lab 建作品填清单/素材/隐私 URL；建议 12-18 完成冻结与提交，不留到 12-19 上午；提交后保留最后一次有效提交的 SHA 与回执。

### 9.3 分工边界

- Codex（代码维护方）可做：拆仓与导出脚本、修 yaml 枚举与字段、固化跨目录源码、处理双模块与构建路径、release 构建脚本与签名开关、素材格式转换与离屏扩图、隐私政策初稿、重跑 checker 与测试、整理验收脚本、TraceSpace 功能迁移。
- 只能本人做：PICO 开发者账号实名/手机号与组织资质、长期 keystore 生成与备份、隐私主体名称与联系邮箱、赛道工单与企业资质决策、官网报名与最终提交点击、授权设备上的佩戴真机验收与实拍/录像、GitHub 建仓推送的账号授权确认。
- 任何推送、建仓、提交、签名、对外发布动作都需要本人明确授权；本次写作与 journal 核查均未执行这些动作。

## 十、推荐：8 款怎么排

按「距 2026-12-19 09:00 截止的可达性」分四档：

**第一档：本届主攻（1 款）——描图台。** 它是取舍文档选定的唯一参赛与国区上架底版，核心 MR 闭环真实连通、测试与像素证据最细、国区素材台账最齐，checker 只差根清单这一个 FAIL。按第九节拆仓（记得固化 Geometry.kt）、补签名/隐私 URL/真机纸面验收，12-18 冻结完全来得及。它是 8 款里唯一「材料已经按候选包 SHA 建账」的作品。

**第二档：达线即报（2 款）——点尺、Neon Coaster。**

- 点尺：原生 Spatial 赛道无歧义、权限最干净、测试扎实；闸门是 12-12 前拿到 0.50m/1.00m 各 5 组佩戴读数与误差统计。数据达标就作为描图台之外的第二报名项；不达标则转 Vibe Lab 展示。
- Neon Coaster：完成度最高的独立仓游戏，yaml 16 个 FAIL 是小时级机械修复，仓根归位与素材转制是 1–2 天工作量；前置是主办方确认赛道（大概率「沉浸内容创作」）和真机性能/佩戴证据。建议 Codex 12-05 先修清单，本人并行赛道工单与真机录制；IP 命名中的 `2077/nightCity2077` 对外收口后再提交。

**第三档：先拆仓上 Vibe Lab/商店，赛道确认后可加报（4 款）——视差放映室、回声花园、引力邮差、借景邮票。**

- 视差放映室技术深度最高（端侧 MiDaS 立体重投影、23 个 JVM + 14 个模拟器插桩全绿、零权限），但素材、隐私、约 68.8MiB release 包和真机音画验收工作量最大，适合作为 Vibe Lab 重点展示与商店候选；本届若真机验收提前顺利可升级。
- 回声花园（音乐听辨、Node 测试 9/9、需先消双 application 模块）、引力邮差（引力物理、Node 测试 19/19、需修 `../web` 构建路径）、借景邮票（视差解谜创意最贴合空间机制、APK 仅 2.34MiB、测试 7/7、拆仓最干净）三款都是轻量 WebView+WebXR 混合形态，共同前置是赛道书面裁定；裁定为「沉浸内容创作」且真机 30 分钟验收通过后，可按本人真机档期在 12-18 前加报 1–2 款，建议优先级 借景邮票 > 回声花园 > 引力邮差（按创意差异化与拆仓成本）。

**第四档：暂缓（1 款）——Buffin。** 它是真实产品的 XR 客户端而非为本届赛事从零制作：PR #569 未合并、源仓私有、协议 v7/v32 同版错配未闭环、佩戴全流程与 30 分钟验收缺失、隐私与素材全缺。本届不报名、不上架冲刺；按产品轨道修 PR、统一协议、拆独立仓、补合规与真机后，再走 Vibe Lab 或商店发布。

### 建议节奏（倒排 12-19 09:00）

- 12-04/05：本人确认描图台底版与各档取舍；Codex 修 Neon yaml 16 FAIL、生成描图台/点尺/借景拆仓副本与 yaml 初稿、处理回声双模块与邮差路径；本人发赛道确认工单（Neon/回声/邮差/借景）。
- 12-06 至 12-08：新仓推送、锁 SHA；隐私政策填实部署；素材入 store 并过 checker（FAIL=0）；本人真机第一批——描图台纸面标定+卷尺+实拍、点尺精度五组读数、Neon 镜头/FPS/热电。
- 12-09 至 12-12：按真机结果修问题、重出包、重跑检查与测试；点尺精度闸门判定；赛道口径回收后定第二/第三报名名单；视差真机音画验收。
- 12-16：报名表、Vibe Lab 草稿、审核备注、AI 字段全部核对；需要时预约官方实机调试。
- 12-18：描图台（及达线的点尺/Neon）最终冻结 commit、签名包、checker 与证据归档并完成提交；其余作品保持 Vibe Lab 草稿或商店准备状态。

## 十一、核查边界

- 本文事实全部来自 2026-12-04 工作流 journal 的 8 份核查 result（name、blockers、checker、stack、store_assets、device_verified、ip_risk、privacy、standalone_repo、strengths、tests、work_type_track、permissions、path、one_liner 字段，长字段按 350 字截断使用），并参考旧版文档的写法与 `docs/reviews/TRACING_APPS_COMPARE.md` 的取舍结论；未引入 journal 之外的新核查事实。
- checker 数字为 journal 记录的只读运行结果（检查器 v1.2.0、规则基线 schema 1.0.0、证据基准 2026-12-04）；Codex 仍在活跃提交的仓库（尤其 Neon 仓与 Buffin PR 分支）落地前，应以 `git log -1` 和重跑 checker 复核。
- 本次任务只重写本文件，未修改其他文件，未提交、未推送；未运行 Gradle 构建、未 adb、未操作头显、未联系外部服务。
- 本文是建议清单，不是提交决定；账号、签名、主体、真机与最终提交的责任在本人，代码修改与清单维护由 Codex 按本人授权执行。
