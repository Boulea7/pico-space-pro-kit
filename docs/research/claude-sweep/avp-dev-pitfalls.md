# visionOS 开发者踩坑全景与 PICO Space Pro 开发前置规避清单：性能、热、内存、眼动隐私、文本可读性、舒适、输入、调试与分发

> **文档定位**：本文是 `docs/research/claude-sweep/` 系列调研之一，主题是**visionOS（Apple Vision Pro）开发者在真实开发、 profiling、提审与长期运营中踩过的工程坑**，证据来自 Apple 官方文档/HIG/WWDC、Apple Developer Forums 高回复线程与工程师回复、Unity 官方移植案例与 PolySpatial FAQ、一线开发者复盘博客与 QA 实践。目标不是再写一遍"空间设计美学"（那部分见 [`../../VISIONOS_MIGRATION_AND_PITFALLS.md`](../../VISIONOS_MIGRATION_AND_PITFALLS.md) 与同目录 [`avp-design-porting.md`](avp-design-porting.md)），而是产出一份**PICO Space Pro（`B3110` / SM8850P / PICO OS 6 / Android 16）开工前就能逐条对照的工程规避清单**。
>
> **证据分级**：【官方】= Apple/Unity 官方文档、HIG、WWDC、官方新闻；【论坛一手】= Apple Developer Forums 开发者报告与 Apple 工程师（`Vision Pro Engineer`）回复；【开发者复盘】= 具名/署名技术博客与厂商案例；【第三方实践】= QA/设计机构博客；【本仓】= `pico-space-pro-kit` 仓库已有的真机记录与文档。所有外部事实附来源 URL；检索与阅读日期为 **2026-12-04**。
>
> **检索方法与覆盖**：本轮执行 14 次 WebSearch、3 组 HN Algolia API 查询、4 份 Apple 文档 JSON 原文抓取、20+ 个不同来源全文阅读（详见文末来源表）。`r/visionosdev` 的 Reddit JSON/RSS/镜像在本研究环境被 403/429 拦截（详见「待验证」），Reddit 社区经验通过引用该社区的开发者指南与搜索索引间接取证，未编造任何 Reddit 帖文。

---

## 结论速览

1. **90 FPS 是审核与体验的双重硬门禁，不是"尽量达到"的目标**。Apple 官方明确系统以 90 FPS 为目标渲染、掉帧会破坏空间体验，且掉帧在 Persona、SharePlay、视频播放、滚动场景最易被察觉（【官方】[Analyzing the performance of your visionOS app](https://developer.apple.com/documentation/visionos/analyzing-the-performance-of-your-visionos-app)）；一线开发者复盘称头显里的掉帧"在头显中会被内耳感受到"（【开发者复盘】[Drobinin](https://drobinin.com/consulting/visionos/building-for-visionos-and-vision-pro/)，该比喻出自博客而非 Apple 文档原话）；有开发者指南称 visionOS 审核可能以"Performance below 90fps"为拒绝理由之一（【开发者复盘】[SpatialAppHub](https://spatialapphub.com/guides/vision-pro-developer-getting-started/)，属作者经验转述，非 Apple 公开条文）。PICO Space Pro 应对标同一稳态帧率并把它写进 CI 门禁。
2. **Apple 给了可直接照搬的量化渲染预算**：Shared Space 建议 **<250 draw calls、<25 万顶点、<25 万三角形**；Full Space 放宽到 **<500 draw calls、<50 万顶点/三角形**（【官方】[Reducing the rendering cost of RealityKit content](https://developer.apple.com/documentation/visionos/reducing-the-rendering-cost-of-realitykit-content-on-visionos)）。这组数字应转化为 PICO 侧 `pico-cli perf trace` + 场景检查的阈值与 Lint 规则。
3. **热节流是持续负载问题，且官方把"热"写进了性能方法论**：长时间高功耗或短时极端功耗会触发 thermal mitigation，系统降低 CPU/GPU 后"视觉影响明显且令佩戴者迷失方向"；Instruments 提供 **Thermal State** 仪器；WWDC26（visionOS 27 周期）介绍的 RealityKit 新增 `thermalStateDidChange` 信号，博客转述称应在系统节流前主动降几何/特效（API 签名与可用性待官方文档核验，见「待验证」3）（【官方】[Creating a performance plan](https://developer.apple.com/documentation/visionos/creating-a-performance-plan-for-visionos-app)、[Analyzing performance](https://developer.apple.com/documentation/visionos/analyzing-the-performance-of-your-visionos-app)；【开发者复盘】[Drobinin](https://drobinin.com/consulting/visionos/building-for-visionos-and-vision-pro/)）。
4. **内存/资源生命周期是最隐蔽、最容易在第二轮使用时爆炸的坑**：论坛实测重型 USDZ 公寓场景内存从 ~30 MB 涨到 ~3.3–4 GB，关闭 ImmersiveSpace 后仍残留 ~2.66 GB，加载第二个场景冲到 ~5 GB 被 jetsam 杀掉，Instruments 中持续增长集中在 `VM: IOSurface`；Apple 工程师确认 `UnlitMaterial` 强引用 `TextureResource` 会阻止图像显存释放（Feedback `FB21327973`）（【论坛一手】[Thread 798742](https://developer.apple.com/forums/thread/798742)）。
5. **眼动数据在 Apple 平台是"系统级黑盒"，而 PICO 选择开放**：Apple 官方隐私文档明确系统处理眼/手数据但"不把信息直接传给 App"，App 在用户捏合前**不知道视线落点**；自定义 hover 效果在 App 进程外执行、无法运行代码（【官方】[Adopting best practices for privacy](https://developer.apple.com/documentation/visionos/adopting-best-practices-for-privacy)、[HIG Eyes](https://developer.apple.com/design/human-interface-guidelines/eyes)）。PICO OS 6 则提供 `EYE_TRACKING` 运行时权限与眼动/ETFR 能力（【本仓】[pico-official-dev.md](research/claude-sweep/pico-official-dev.md)）——我们可以做 Apple 上做不到的 gaze 交互（如 GazeDrop 注视配对），但必须主动套用 Apple 的"视线只瞄准、确认才提交"隐私纪律。
6. **文本可读性有官方数值，且与本仓 CE 规则互相印证**：HIG 规定 visionOS 系统字体**默认 17 pt、最小 12 pt**，visionOS 使用更粗的 Dynamic Type 正文/标题样式并新增 Extra Large Title 1/2；要求优先 2D 文本、文字尽量 billboard 面向佩戴者、默认白字配系统材质、不要靠阴影提升对比（空间中没有准确投影面）（【官方】[HIG Typography](https://developer.apple.com/design/human-interface-guidelines/typography)）。本仓既有 `>=17dp Medium` 规则方向正确，应补"最小不得低于 12–14dp 且仅用于装饰性标签"的例外条款。
7. **人体工学间距是硬几何**：HIG Eyes 要求交互项边界周围至少 **16 pt 留白**，或相邻项**中心距至少 60 pt**；长时间阅读内容应放在**至少 1 米**外；progressive/full 沉浸模式系统定义约 **1.5 米边界**，头部接近时体验自动淡出并增强透视（【官方】[HIG Eyes](https://developer.apple.com/design/human-interface-guidelines/eyes)、[HIG Immersive experiences](https://developer.apple.com/design/human-interface-guidelines/immersive-experiences)）。
8. **输入层有一批"文档不写、真机才知道"的坑**：iPad 的 44 pt 触摸目标在臂长眼动+捏合下已接近可靠选择极限；Vision Pro 最多支持 **2 个同时触摸事件**；滚动视图会与头部追踪视口移动打架；复杂网格碰撞体会被 RealityKit **静默忽略**（有开发者为此调试 3 天，结论是只用盒/球/胶囊）；Unity PolySpatial Bounded 模式下连续眼/手位姿不提供，移植团队原话是"We didn't know what people were looking at"（【官方】[visionOS Submit](https://developer.apple.com/visionos/submit/)；【开发者复盘】[SpatialAppHub](https://spatialapphub.com/guides/vision-pro-developer-getting-started/)；【厂商案例】[Unity × Light Brick](https://unity.com/resources/light-brick-studio-visionos)）。
9. **模拟器只能给虚假的安全感**：眼动精度、真实手势、空间音频感知、彩透、深度、热行为、GPU 时序都必须真机；Apple 明确模拟器时序数据不可用于性能结论，profiling 要用真机并先孤立 App 再与其他 App 同跑（【官方】[Analyzing performance](https://developer.apple.com/documentation/visionos/analyzing-the-performance-of-your-visionos-app)；【第三方实践】[HelpMeTest](https://helpmetest.com/blog/spatial-computing-qa-guide/)；【Unity FAQ](https://docs.unity3d.com/Packages/com.unity.polyspatial.visionos@3.3/manual/FAQ.html)）。
10. **分发审核的坑集中在"材料、隐私申报、运动申报、模糊拒绝"**：所有 visionOS 上传包必须以 **visionOS 2 SDK** 构建；截图/视频必须在设置中开启高质量录制，否则录到的是 foveated 低清画面；App Store Connect 强制填写 **App motion information**，隐私标签新增 **Surroundings（环境扫描）** 与 **Body（Hands/Head）** 数据分组；一线开发者遭遇过同代码 iOS/macOS 通过而 visionOS 以 Guideline 2.1 模糊拒绝、申诉 42 小时后无解释通过的案例，以及 TestFlight 外部测试因浏览器登录认证反复被拒的案例（【官方】[Submit apps](https://developer.apple.com/visionos/submit/)；【开发者复盘】[Lapcat Software](http://www.lapcatsoftware.com/articles/2024/10/3.html)；【论坛一手】[Thread 762413](https://developer.apple.com/forums/thread/762413)）。对 PICO 的直接映射是 PXRC 三审 + 双区合规 + 权限用途说明 + 高质量审核素材流水线。

---

## 详细发现

### 1. 性能预算：Apple 把"多少算够"写成了数字

visionOS 的渲染模型与手机/桌面不同：系统为维持沉浸感，**持续以恒定速率向两块显示屏提交新帧**，且内容随头部位置持续变化；任何 choppiness 或响应延迟都会直接破坏空间感（【官方】[Analyzing the performance of your visionOS app](https://developer.apple.com/documentation/visionos/analyzing-the-performance-of-your-visionos-app)）。

Apple 在《Reducing the rendering cost of RealityKit content on visionOS》中给出了本轮调研中最有工程价值的一组阈值（【官方】来源同上文档）：

| 指标 | Shared Space（多窗共存，资源更保守） | Full Space（独占） |
| :--- | ---: | ---: |
| Draw calls（3D Mesh Draw calls） | **< 250** | **< 500** |
| 顶点数 | **< 250,000** | **< 500,000** |
| 三角形数 | **< 250,000** | **< 500,000** |

配套的官方优化手法（均可直接转成 PICO 侧检查项）：

- **合并共享材质的网格**以降低 render server 的 CPU draw-call 设置开销；但不要合并场景中相距很远、或合并后过大的部件——系统对"部分在视野内"的部件仍会渲染整个网格。
- 降低顶点/三角形数并**优化 overdraw**（透明多层、粒子是重灾区）；用 RealityKit Metrics 的 `3D Render Encoding (CPU)` / `3D Render GPU` / `GPU Work Stall` 定位瓶颈。
- 大尺寸/透明内容慎用 PBR 环境光照（昂贵），可改用 unlit 自定义材质 + 烘焙光照纹理；系统在 App 场景与其他 App/环境重叠时会自动叠加视觉效果，必要时在 Reality Composer Pro 关闭 grounding shadows。
- 资产经 Reality Composer Pro 导出以获得快速加载与低内存；自动纹理压缩；**预编译含自定义材质的 shader**（避免运行时编译卡顿）；用异步加载 API，不阻塞主线程；共享资源只加载一次并复用实例。
- **减少每帧 entity 创建/销毁**（尤其 Attachment）：预先创建、用显隐切换；自定义 System 只在需要时工作；扁平化 mesh 层级；代码动画与显示刷新率同步；**不要每帧生成新材质**，应复用单个材质并动画其参数。
- 物理：移除不必要的 collider/动态刚体；用盒/球/胶囊等简单碰撞形状；避免对大量 collider 用 `generateCollisionShapes`（递归生成的形状可能低效）；把 200 个刚体分散到 4 个独立盒子比挤在一个盒子里碰撞计算便宜得多。

**真机案例的量化教训**——Unity 团队把《LEGO Builder's Journey》（80 关、60,353 块砖）移植到 Vision Pro，6 人专职团队、不到 100 天，目标 **90 FPS（约 11.1 ms/帧）**（【厂商案例】[Unity / Light Brick Studio](https://unity.com/resources/light-brick-studio-visionos)）：

- 早期 PolySpatial 把每个 GameObject/transform 镜像到 RealityKit，连不需要的 UI canvas、animator、particle 都同步；团队手动删冗余，后来才有 layer 过滤。
- 为压缩 Unity↔RealityKit 同步开销，**每块砖限制最多 2 个 GameObject**（其他平台 3+）。
- 跨数百 GameObject 交换网格的瀑布动画最初很慢，改为**跨流错峰、隔帧更新**。
- 软阴影用 Unity 渲染 64×64 shadow/depth map，把 mipmap 打包进 RGBA 四通道，RealityKit 一次采样得到距离相关软阴影。
- Shader Graph → MaterialX 自动翻译结果"优化很差"，团队写脚本批量修补、合并重复代码；Vision Pro 不支持原游戏的 3D volume texture，改为 2D 纹理 + 手动采样。

一线原生开发者的补充经验（【开发者复盘】[Drobinin, 2026-06](https://drobinin.com/consulting/visionos/building-for-visionos-and-vision-pro/)）：90 Hz 不是一次性配置结果，场景变大、设备变暖后必须持续防守；用 `LevelOfDetailComponent` 按相机距离/屏幕面积切换廉价表示（其星图应用把 20 米外约 100 个实体聚合成 1 个 cluster node）；高风险负载是密集场景、透明 overdraw、每个物体的实时阴影；热/帧问题的用户反馈往往是"app 感觉很 cheap"，然后用户直接摘下头显而不提交精确 bug。

**映射到 PICO Space Pro**：SM8850P 是手机级 SoC（本仓 [`SM8850P_OFFLINE_BENCHMARKS.md`](../../SM8850P_OFFLINE_BENCHMARKS.md) 有离线基准），双眼渲染压力与 Vision Pro 同构；本仓工具链已提供 `pico-cli scene-inspector start ... --format json` 与 `pico-cli perf trace record --package <pkg> --duration 30 --output ./trace.perfetto-trace`（【本仓】[`TOOLCHAIN_AND_WORKFLOWS.md`](../../TOOLCHAIN_AND_WORKFLOWS.md)）。建议把 Apple 的 250/500 draw call 与 25 万/50 万三角面预算作为**初版保守阈值**写入 `spacepro` CLI 的新 `perf-gate` 子命令（解析 scene-inspector JSON / Perfetto），在 CI 与发版前对每个项目跑 30 秒采样；Neon Coaster 这类 90 fps 游戏必须以真机稳态（而非模拟器）为验收。

### 2. 热与功耗：从"温度警告"前移到"热状态自适应"

Apple 的性能计划文档把热放在与帧率同等的位置（【官方】[Creating a performance plan for your visionOS app](https://developer.apple.com/documentation/visionos/creating-a-performance-plan-for-visionos-app)）：

- "Apps that consume too many resources can push the device beyond thermal limits. When this occurs, the system takes steps to cool down… This can have a noticeable visual impact and be disorienting for the wearer."
- 建议开发早期就设定可量化目标、**自动化采集性能指标并看趋势**，性能显著下降时立即修正；手段包括优先/分散工作、限制同时维护的线程数、不需要时关闭硬件相关特性；长时使用场景要把持续负载纳入目标。
- Instruments 的 RealityKit Trace 模板可附加 **Thermal State** 仪器记录设备热状态，判断是否正在被节流；profiling 应先在隔离状态下测自己的 App，再在其他 App 运行时复测真实共存体验（【官方】[Analyzing performance](https://developer.apple.com/documentation/visionos/analyzing-the-performance-of-your-visionos-app)）。

开发者侧的对应实践：Drobinin 记录 M5 级 Vision Pro 会在热负载下节流，RealityKit 提供 `thermalStateDidChange` 信号（WWDC26 Session 279 转述），正确做法是监听热状态并**在系统节流之前**降级 LOD、关闭后处理与阴影（【开发者复盘】[Drobinin](https://drobinin.com/consulting/visionos/building-for-visionos-and-vision-pro/)）。QA 机构建议对 RC 版本做 5 分钟自动化持续性能测试（`XCTCPUMetric`/`XCTMemoryMetric` 等）并人工进行 30–60 分钟真机会话观察热状态（【第三方实践】[HelpMeTest, 2026-10](https://helpmetest.com/blog/spatial-computing-qa-guide/)；其"Vision Pro 16 GB 统一内存、90/96 Hz"说法需以 Apple 规格核验，见待验证）。

**映射到 PICO Space Pro**：Space Pro 的计算单元是外置分体主机（约 390 g、7000 mAh / 54.32 Wh，100Gbps 聚合光纤连接，【本仓】[`VISIONOS_MIGRATION_AND_PITFALLS.md`](../../VISIONOS_MIGRATION_AND_PITFALLS.md) 坑 1），头显端不积热是相对 Vision Pro 的结构性优势，但**计算主机内的 SM8850P 仍会热节流**，且持续负载（端侧 NPU 推理、游戏、网络扫描）都在主机上。Android 侧应监听 `PowerManager`/`ThermalManager` 热状态回调与 OpenXR 性能级别，实现与 Apple `thermalStateDidChange` 同构的降级链。重点项目：

- **HoloVoice XR**：`sherpa-onnx`/LiteRT 离线语音模型跑在 Hexagon NPU/CPU 上是典型持续负载（本仓 [`PITFALLS_AND_HARDWARE_BUGS.md`](../../PITFALLS_AND_HARDWARE_BUGS.md) 3.2 还记录了 `sherpa-onnx` 在 SM8850P + Android 16 上的 `SIGILL` 崩溃），必须做模型档位（量化/小模型）、字幕刷新率、推理批处理的热自适应，并在 `spacepro captions run` 编排里加 soak 模式。
- **Neon Coaster XR**：90 fps 过山车 + 可能的 MR 混合，需 30 分钟以上 soak 验证帧率不随温度衰减。
- **NetSight MR**：局域网多协议扫描 + 实时雷达可视化，网络突发与渲染叠加，注意线程数与唤醒锁。

### 3. 内存与资源生命周期：5 GB 被杀的真实路径

Apple 论坛高热度线程 798742（2025-08 起，9 回复、约 3.5k 浏览）完整记录了一类"重型 3D 场景 + ImmersiveSpace 反复进出"的内存灾难（【论坛一手】[Thread 798742](https://developer.apple.com/forums/thread/798742)）：

- 开发者 `giovanniR2U` 的公寓展示 App：主菜单 ~30 MB → 加载多个数十万三角形 USDZ + 高分辨率纹理后 ~3.3 GB → 加载天空盒动态纹理后接近 ~4 GB → 关闭 ImmersiveSpace 并做了激进清理后仍有 **~2.66 GB** → 加载第二个公寓冲到 **~5 GB**，因内存压力崩溃；Instruments 中增长一致出现在 **`VM: IOSurface`**，Leaks 工具无泄漏报告。
- 另一位开发者 `bvsdev` 在 visionOS 26 / Xcode 26.1.1 下用 **16K 天空盒**，反复切换房间后内存到 ~5 GB 被系统终止，并出现 `IOSurface creation failed: e00002c2 ... IOSurfaceName = CMPhoto` 日志；其反馈单 **`FB21327973`** 被 Apple 复现。
- Apple 工程师的关键结论：Swift ARC 下只要没有强引用就应回收，**逐个 `removeFromParent()` + 把纹理置 nil 通常不必要**，真正要查的是"是否还有变量/集合持有对象"；对第二个案例，Apple 明确指出 **`UnlitMaterial` 实例仍强引用 `TextureResource` 加载的图像数据**，导致显存/IOSurface 内存无法释放；推荐做法是整棵房间实体用 `removeFromParent(preservingWorldTransform:)` 移除并丢弃对 room/material/texture 的全部引用。
- 原报告者的临时有效解法是：把**根实体本身从父节点移除**（此前只删了子实体）、清空持有实体的数组/字典、释放纹理/`EnvironmentResources`/collider；但他报告同一代码在升级 visionOS 26 后失效，Apple 否认 ARC 行为变更并要求最小复现 + Feedback。

Unity 侧的对应机制：PolySpatial 为支持运行时修改，会**额外保留纹理/网格副本**；对不可变资源应调用 `PolySpatialObjectUtils.MarkFinal` 让 Unity 释放额外拷贝以降低内存（【官方文档】[PolySpatial FAQ 3.3.1](https://docs.unity3d.com/Packages/com.unity.polyspatial.visionos@3.3/manual/FAQ.html)）。

**映射到 PICO Space Pro**：Android 16 有自己的内存杀手与后台限制——本仓已记录 **Android 16 Phantom Process Killer（幽灵进程强杀）** 与 16 KB ELF 对齐要求（【本仓】[`PITFALLS_AND_HARDWARE_BUGS.md`](../../PITFALLS_AND_HARDWARE_BUGS.md) 2.3/3.3）。对我们的启示：

1. 所有 Full Stage / 沉浸式场景退出时，执行"**根容器移除 + 材质/纹理/模型引用清空 + 集合清空**"的完整释放，并在代码评审中把"只删子节点不删根"列为高频错误。
2. 大纹理（天空盒、全景、PDF 页图、视频帧）设尺寸上限与按需加载；GazeDrop 接收的图片/PDF 预览、NetSight 的拓扑图、Persona 的 3D 形象都要避免 16K 级资源。
3. CLI 增加内存基线采集：`adb shell dumpsys meminfo <pkg>`、Android Studio Profiler/Perfetto memory、反复进出场景 10 次的内存曲线与 `am kill`/LMK 观察；长驻守护进程（`buffin`、`spacepro netdeck`、`holovoice captions`）要单独测泄漏与 Phantom Killer 存活。
4. Unity 路线（Neon Coaster 若用 Unity Spatial Adapter）对不可变资源调用等价 `MarkFinal` 的释放手段，并关注 `com.bytedance.pico.xr@6.3.2` + Spatial Adapter 6.3.0 的资源镜像开销（【本仓】[pico-official-dev.md](research/claude-sweep/pico-official-dev.md)）。

### 4. 眼动隐私与输入模型：Apple 的"黑盒"与 PICO 的"开放"

这是两个平台差异最大、最值得提前建立纪律的领域。

**Apple 侧的事实链**：

- 官方隐私文档：系统代为处理相机与传感器输入，"without passing the information to apps directly"；系统处理检测交互所需的眼/手位置数据，并能在用户注视时自动改变视图外观，"without your app ever knowing what the user is looking at"。采用标准 UIKit/SwiftUI 事件机制即自动获得眼手交互；**只有需要手位置（如把 3D 内容绑在手上）时才用 ARKit**，且必须：在 Info.plist 提供 usage description、首次请求时弹窗、**必须呈现 ImmersiveSpace 才能访问手部数据**（打开时系统隐藏其他 App）、并准备用户拒绝/数据不可用的降级（【官方】[Adopting best practices for privacy and user preferences](https://developer.apple.com/documentation/visionos/adopting-best-practices-for-privacy)）。
- HIG Eyes 明确："To help preserve people's privacy, visionOS doesn't provide direct information about where people are looking before they tap." 自定义 hover 效果由系统在**你的进程之外**应用，你不知道效果何时生效、元素处于什么状态，因此 **hover 效果不能触发任何需要知道"用户正在看"的代码**（例如不能在 hover 时执行收藏）（【官方】[HIG Eyes](https://developer.apple.com/design/human-interface-guidelines/eyes)）。
- 一线指南的总结更直白："You don't get raw eye tracking data. Period." 任何 gaze 依赖交互都必须走系统输入路径（【开发者复盘】[SpatialAppHub](https://spatialapphub.com/guides/vision-pro-developer-getting-started/)）。
- 移植案例的反直觉发现：Unity PolySpatial 的 **Bounded 模式不持续提供头/眼/手变换**，只在 pinch 手势期间提供手位置与选中对象，pinch 结束即结束；LEGO 团队原本依赖"看砖块选中"，结果是"We didn't know what people were looking at"，最终把选择重做为基于 pinch/事件模型（【厂商案例】[Unity LEGO 案例](https://unity.com/resources/light-brick-studio-visionos)）。
- 版本级 bug 也真实存在：visionOS 26 Beta 2 上 `ManipulationComponent` 设 `allowedInputTypes: .all` 时间接输入（眼+捏合）只旋转不平移，只有直接手触平移正常（【论坛一手】[Thread 790041](https://developer.apple.com/forums/thread/790041)）。

**输入几何与手势的其他坑**：

- Apple 提交页写明 **Apple Vision Pro 最多支持两个同时触摸事件（如 taps）**；依赖手柄的游戏应设 `GCRequiresControllerUserInteraction` 以显示"需要游戏控制器"徽章（【官方】[Submit apps](https://developer.apple.com/visionos/submit/)）。
- iPad 的 44 pt 最小触摸目标是为指尖设计的；在臂长距离的眼动+捏合下，44 pt 已接近可靠选择极限，iPad 上能用的目标在 Vision Pro 上会误触（【开发者复盘】[Drobinin](https://drobinin.com/consulting/visionos/building-for-visionos-and-vision-pro/)）。
- 滚动冲突：头部追踪视口会因头动移动内容，App 的滚动手势识别器又移动同一内容，两者打架（同前 Drobinin）。
- 坐标系：visionOS/RealityKit 为右手系、Y 朝上、Z 朝向观察者；Unity 常用左手系，导入模型可能出现"地板变墙"；复杂网格碰撞体可能被静默忽略导致手势不触发（SpatialAppHub 作者为此花 3 天，建议"Just use simple shapes. Seriously."）。
- 测试盲区：截至 visionOS 2，XCTest 没有眼动模拟 API（不存在 `XCUIElement.gaze(at:)`），自动化只能走 accessibility 激活路径；相邻工具栏按钮、列表尾行操作、重叠窗口的 gaze 归属必须真机验证（【第三方实践】[HelpMeTest](https://helpmetest.com/blog/spatial-computing-qa-guide/)）。

**映射到 PICO Space Pro**：PICO OS 6 对开发者开放 `EYE_TRACKING`（运行时权限、Full Space 语境）、26 关节双手手势、ETAF 眼动跟焦与注视点渲染（【本仓】[pico-official-dev.md](research/claude-sweep/pico-official-dev.md)、[`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](../../BUILTIN_TOOLS_AND_ARCHITECTURE.md)）。这意味着我们能做 Apple 生态做不了的 gaze 原生交互——**GazeDrop 的"四符文注视互传"正是典型**：用注视选择对端、用捏合/语音提交传输。但工程纪律必须前置：

1. **权限与说明**：眼动/手势/空间数据按 PICO 审核要求声明用途（对照 Apple usage description 与 PICO 权限文档，具体键名待核验，见待验证），首次请求给清晰解释，拒绝后功能降级到手柄/键鼠/触摸。
2. **交互语义对齐 Apple 沉淀的共识**：gaze 只负责瞄准与系统级轻反馈，**提交动作必须由 pinch/按键/语音完成**；禁止在 gaze-enter 上触发传输、删除、音效、Toast、弹窗（本仓 [`VISIONOS_MIGRATION_AND_PITFALLS.md`](../../VISIONOS_MIGRATION_AND_PITFALLS.md) 坑 3 与 CE 规则已立此规矩）。
3. **利用开放能力但不依赖原始 gaze 的连续性**：即使 PICO 给眼位，也要为追踪漂移/校准丢失/ETAF 重对焦留容错；关键操作提供非 gaze 等效路径。
4. **碰撞与手势规则**：原生/Unity 3D 交互一律简单碰撞体 + `InputTargetComponent`；坐标转换写跨引擎测试；滚动容器避免与头部/视口跟随逻辑抢手势。
5. **测试矩阵**：把"相邻控件 gaze 归属、列表尾按钮、多窗重叠、手出视场、双手互遮"列为真机必测用例；CLI QA 脚本预留眼动用例的人工/自动化标记。

### 5. 文本可读性：官方字号表与空间排版红线

HIG Typography 给出跨平台默认/最小字号表，其中 **visionOS 默认 17 pt、最小 12 pt**（iOS 17/11、macOS 13/10、tvOS 29/23、watchOS 16/12）；并明确：细字重（Ultralight/Thin/Light）在小字下尤其难读，系统字体优先 Regular/Medium/Semibold/Bold；visionOS 的 Dynamic Type body 与 title 采用**更粗的版本**，并为宽幅编辑式布局引入 **Extra Large Title 1 / Extra Large Title 2**（【官方】[HIG Typography](https://developer.apple.com/design/human-interface-guidelines/typography)，本轮通过 Apple HIG 内容镜像逐字核对数值）。

visionOS 专属排版规则（同文档 Platform considerations）：

- **"In general, prefer 2D text."** 文字的视觉深度越大越难读；少量 3D 文字可作视觉元素，但需要阅读理解的内容应用几乎无深度的文本。
- 最大化文字与其容器背景的对比；系统默认白字，因为白色与默认系统材质背景对比强；改用其他颜色必须在多种环境下测试。
- 文字不在背景上时，考虑**加粗**提升可读性，而**不要加阴影**——当前空间可能没有可投影的真实表面，且无法预测环境中阴影的大小与密度。
- 与 3D 点绑定的标签应使用 **billboarding**（绕 Y 轴旋转始终面向佩戴者），否则用户绕到侧面时文字不可读。
- 必须支持 Dynamic Type 全档位（含无障碍最大字号）：验证无截断/重叠；大字号下减少多列、把横向内联项改为堆叠布局；SF Symbols 随字号缩放；Unity 游戏用 Apple Unity 插件支持 Dynamic Type。

HIG Eyes 的距离规则补充：为长时间阅读舒适，内容应放在**至少 1 米**外；避免让眼睛在大面积区域或多个深度层级间快速反复调整（【官方】[HIG Eyes](https://developer.apple.com/design/human-interface-guidelines/eyes)）。第三方 Web 迁移经验给出更保守的玻璃表面文字下限：直接压在 `backdrop-filter` 玻璃上的文字建议 ≥15 px、Medium 字重、必要时加双层柔和文字阴影（【第三方实践】[Empire UI, 2026-08](https://empire-ui.com/blog/apple-vision-os-ui-patterns)；该文的玻璃 token/圆角数值为第三方设计主张，非 Apple 官方规范；核查发现其自带代码示例里的 caption token 仍用 12px（Tailwind `text-xs`）Regular 字重，低于它自己提出的 15px/Medium 下限且文中未作说明，引用时只取其规则主张、不把示例当规范；设计令牌深度核对见同目录 [`avp-design-porting.md`](avp-design-porting.md)）。

无障碍测试侧的可操作项：用 XCTest 注入 `.extraSmall` 到 `.accessibilityExtraExtraExtraLarge` 各档断言文字不裁切；Voice Control 要求按钮标签唯一（重复标签导致语音指令歧义，可写 `Set(labels).count == labels.count` 断言）；沉浸式内容 30 秒扫描闪烁频率 >3 Hz 即不合格；支持 Reduce Motion、单声道音频（【第三方实践】[HelpMeTest](https://helpmetest.com/blog/spatial-computing-qa-guide/)）。

**映射到 PICO Space Pro**：Space Pro 双 1.35" 3840×3552 Micro-OLED（40 PPD、中心 >45 PPD）+ Pancake 边缘色散（【本仓】[`VISIONOS_MIGRATION_AND_PITFALLS.md`](../../VISIONOS_MIGRATION_AND_PITFALLS.md) 坑 2），Apple 在 Vision Pro 上总结的字号/字重/2D 文本规则对 PICO 同样成立且应更保守。建议：

- 把本仓 CE 规则的 `>=17dp Medium` 与 HIG 的 `17pt 默认 / 12pt 绝对下限`合并为组件库 Token：正文 17–19dp Medium、标题 22–28dp SemiBold、12–14dp 仅限非关键装饰标签且不得用于可操作/可读信息。
- **HoloVoice 字幕**是全仓对文本可读性最敏感的项目：字幕必须是 2D 平面、高对比（白字 + 单层深色/玻璃胶囊底）、字号随系统字体缩放、位置稳定在视野下方舒适区、不使用细字重与投影依赖；提供字幕大小/背景透明度设置。
- **OpenLark/飞书客户端**的消息列表、文档、日历是密文本重灾区：强制行高 1.4×、单行宽度 45–65 字符、大字号档位下折叠侧栏/减列；参照 Notion/Linear 扁平移植反例（本仓 VISIONOS 文档第二节）。
- **GazeDrop** 的传输状态/对端名称、**NetSight** 的协议标签与拓扑节点文字、**Persona/Buffin** 的对话气泡，全部走同一 Text Token 与 billboard 规则；3D 场景标注默认 billboard。
- **Neon Coaster** 的速度 HUD/计分文字要更大更少，并在高速运动下保持静止参考帧。

### 6. 舒适度、晕动与沉浸阶梯：系统已经替开发者划了边界

HIG《Designing for visionOS》与《Immersive experiences》给出的舒适规则（【官方】[Designing for visionOS](https://developer.apple.com/design/human-interface-guidelines/designing-for-visionos)、[Immersive experiences](https://developer.apple.com/design/human-interface-guidelines/immersive-experiences)）：

- 系统自动把内容相对佩戴者头部摆放（与身高、坐/站/躺无关），"visionOS brings content to people — instead of making people move to reach the content"；开发者应把内容放在视野内、避免要求大幅转头或变位；避免压倒性、过快、缺少静止参考帧的运动；支持手放腿上/身侧的间接手势；直接手势内容不能太远且不能要求长时间操作；不要鼓励 Full Space 中过多移动。
- 默认从 **Shared Space** 启动；沉浸分 `mixed`（彩透混合、无边界，靠近实物时系统自动把前方内容变半透明）、`progressive`（自定义环境部分替代彩透，Digital Crown 可在默认 120°–360° 范围或自定义范围调节沉浸度）、`full`（360° 全虚拟）。
- **progressive/full 下系统定义约 1.5 米边界**：头部接近边界时整个体验淡出、彩透增强；越过边界后沉浸画面被 App 图标替代，回到原位或长按 Digital Crown recenter 后恢复。因此若体验可能让用户移动超过 1.5 米，应改用/退回 mixed。
- 过渡要平滑可预测，避免突然进入沉浸；进入/退出沉浸必须由用户明确动作触发；退出按钮要说明语义（返回上一层 vs 退出 App），若退出即退出 App，应提供暂停/保存进度。
- 虚拟手：数据中断时淡出虚拟手并显示真实手，恢复后淡回；虚拟手不要显著大于真实手。
- 环境设计：始终提供地面网格防止"漂浮感"；避免用扁平 360° 图做环境（无尺度感）；避免视野边缘大量运动与高对比细节；环境动画要 subtle；空间音景避免重复循环，用户播放其他音频时降低或停止环境声。
- 安全与年龄：设备不应在驾驶车辆/重型机械、阳台/街道/楼梯等不安全环境使用；设计仅面向 13 岁以上。

泛 XR 开发者博客给出的晕动工程阈值（刷新率 ≥90 Hz、motion-to-photon <20 ms、瞬移/快速转向/周边暗角）与上述官方规则方向一致，但属第三方经验（【开发者复盘】[Sandeep Kumar Chaudhary, 2026-07](https://sandeepkumarchaudhary.com/blog/visionos-3-app-development-in-production-lessons-and)，该文较泛，仅取与官方互证的部分）。

**映射到 PICO Space Pro**：PICO OS 6 的 Shared/Full Stage 与 Mixed→Progressive→Full 阶梯、`<10ms` 光子到光子 VST 彩透、ETAF 对焦（【本仓】[`VISIONOS_MIGRATION_AND_PITFALLS.md`](../../VISIONOS_MIGRATION_AND_PITFALLS.md) 坑 8）提供了同构甚至更强的基础。落地动作：

- **Neon Coaster** 必须内置舒适套件：默认瞬移/平滑移动可选、 snap turn、周边 vignette、可调 FOV/运动强度、静止参考（座舱/车头）、晕动即时退出；这既是体验也是比赛评审的加分项。
- 所有工具类项目（GazeDrop/NetSight/HoloVoice/OpenLark/Persona）默认 Shared Space + Planar 窗口，局部 3D 用 Volumetric；只有游戏/沉浸演示进 Full Stage，且永远保留显眼的一键回透视/退出。
- 利用 PICO 的边界/安全机制（若有对应系统能力）并在应用内做"移动范围提示"；测试坐/站两种姿态（SpatialAppHub 把"未同时支持坐姿和站姿"列为常见审核拒绝风险之一；该作者称自己曾两次被拒但未逐一说明拒绝理由，此条为开发者经验转述，非 Apple 公开条文）。
- 审核素材与商店描述如实申报运动强度（PICO 侧对应字段待核验），避免夸大沉浸导致差评与退款。

### 7. 调试、Profiling 与测试策略：模拟器负责逻辑，真机负责一切"感觉"

**Apple 官方工具链**（【官方】[Spotlight on developer tools](https://developer.apple.com/news/?id=765ce4l3)、[Analyzing performance](https://developer.apple.com/documentation/visionos/analyzing-the-performance-of-your-visionos-app)）：

- Xcode 15+ 的 visionOS Simulator 用**光标模拟眼焦点、点击模拟捏合**，支持 Simulated Scenes（不同背景/光照），可运行 visionOS SDK 工程与未修改的 iPad/iPhone App；Xcode Previews 支持 visionOS；Reality Composer Pro 负责资产/材质/粒子并与 Xcode 紧耦合。
- **RealityKit Trace** Instruments 模板包含：Frame Times（render server 帧生命周期、错过 deadline、平均 CPU/GPU 渲染率）、RealityKit Frames（渲染/提交/动画/物理/空间系统全管线时序与中高功耗区）、RealityKit Metrics（Runloop、3D mesh draw calls/三角/顶点、Entity Commits、动画、物理）、Runloops、Time Profiler（主线程无响应/Hangs）、Metal Application；可加 Thermal State。
- 官方明确：模拟器与真机的软硬件差异使**时序信息不可靠**，"to get the most accurate and actionable information, use a real device"；模拟器适合快速迭代与非时序类优化。

**工具链/构建坑（论坛与 Unity FAQ 一手汇总）**：

- Unity 构建 visionOS 必须用 **Apple Silicon 版 Unity 编辑器**，标题栏不能含 `<Rosetta>`；模拟器无运行选项时把 Build Profiles 的 Target SDK 设为 Simulator SDK；`xcrun: error: unable to find utility "actool"` 要在 Xcode Settings > Locations > Command Line Tools 选对版本；Xcode 升级后 "Failed to find a suitable device" 通常重启解决；`ARM64 branch out of range` 开 IL2CPP Large Exe Workaround（【官方文档】[PolySpatial FAQ](https://docs.unity3d.com/Packages/com.unity.polyspatial.visionos@3.3/manual/FAQ.html)）。
- Metal API Validation 警告在 Unity 与 Xcode Metal 对齐完成前常见，可在 scheme 关闭 Metal API Validation Layer；TextMeshPro 粉色块/模糊要 Reimport `visionOS/Resources/Shaders` 下的 shader graph；透明物/Canvas 闪烁用 `VisionOSSortingGroup` 显式排序；Skinned Mesh 不动要设 Animator Culling Mode = Always Animate 并关闭 Optimize Game Objects，且 RealityKit 骨骼层级不允许骨节点之间夹非骨 GameObject。
- Play to Device 需同 LAN、防火墙放行、macOS 本地网络权限（Unity Hub 继承）——这与本仓记录的 **macOS Local Network 隐私墙静默拦截 `No route to host`**（【本仓】[`PITFALLS_AND_HARDWARE_BUGS.md`](../../PITFALLS_AND_HARDWARE_BUGS.md) 2.2）完全同构，NetSight 的局域网发现尤其要先过这一关。
- 论坛还记录了一批版本/工具链级故障：`RKAssetsCompiler.RKAssetsCompilerError error 3`（Xcode 16 + macOS 15 构建 Spaceship 模板失败，Thread 757062）、Xcode Preview 生成 `CustomComponentUSDInitializers.usda` 时 `Segmentation fault: 11`（Thread 765086）、`entity.write(to:)` 在 visionOS 26 beta 触发 `RealityFileBundleZippingTmp_*` 保护错误（Thread 791046）、SharePlay 启动 FaceTime 会在 TestFlight 包中解散 ImmersiveSpace 而本地运行正常（Thread 804103）。这类"只在特定版本/分发构建出现"的问题要求我们**保留版本矩阵与分发构建冒烟**。

**测试分层实践**（【第三方实践】[HelpMeTest](https://helpmetest.com/blog/spatial-computing-qa-guide/)）：

- 模拟器/CI 可做：SwiftUI 布局、Dynamic Type、实体配置逻辑、XCTest 断言 60×60 pt 热区、多窗口计数与关闭、空间音频组件挂载；
- 真机 RC 必做：眼动精度与相邻控件归属、真实手势（含手出视场/双手遮挡）、空间音频方位感知（在开放/瓷砖/玻璃等不同房间）、彩透与深度、热与 30–60 分钟持续负载、显示校准与舒适度；
- 每个 RC 跑 5 分钟持续性能测试 + 人工长会话；为每个发布候选保留真机视频与 Perfetto/RealityKit Trace 存档。
- SpatialAppHub 的经验比例：模拟器覆盖约 80% 开发工作，但剩余 20%（空间交互、眼动、手势）必须硬件；作者建议"Test on device as early and as often as possible"，且 Apple Silicon M1 是跑模拟器的底线、M2 Pro 以上更从容（【开发者复盘】[SpatialAppHub](https://spatialapphub.com/guides/vision-pro-developer-getting-started/)）。

**映射到 PICO Space Pro**：我们的工具链对应物已经齐备——PICO Emulator `v6.3.0`（完整 PICO OS 6 镜像，2026-12-02 构建）、`pico-cli`、Spatial Editor、`chrome://inspect` 调试 WebSpatial、`scrcpy`、本仓 `./bin/spacepro` 编排（【本仓】[pico-official-dev.md](research/claude-sweep/pico-official-dev.md)、[`AGENT_ONBOARDING_PLAYBOOK.md`](../../AGENT_ONBOARDING_PLAYBOOK.md)）。建议把上述分层固化为仓库脚本：

- `spacepro qa unit`：模拟器/主机侧逻辑与 UI 断言（含热区 dp 检查、文本 Token 检查）；
- `spacepro qa device --pkg ...`：真机冒烟（启动、权限、30 分钟 soak、`perf trace`、`scene-inspector`、meminfo 曲线、截图巡检）；
- 一份**人工真机矩阵 checklist**（眼动/手势/音频房间/坐站/晕动/外设），每次 RC 勾选并把视频存到 `docs/media` 或私有测试目录；
- 对 WebSpatial 项目用桌面 Chrome 远程调试 + 头显真机双端对照；对 Unity 项目固定 Unity 编辑器架构（Apple Silicon 对应物是 ARM64 Unity + 正确 NDK）与 Xcode/Android Studio 版本矩阵。

### 8. 分发、审核与商业预期：visionOS 上架的真实摩擦

**官方提交要求**（【官方】[Submit your apps to the App Store for Apple Vision Pro](https://developer.apple.com/visionos/submit/)）：

- 所有上传 App Store Connect 的 visionOS App **必须以最低 visionOS 2 SDK 构建**；未修改的 iPadOS/iOS App 可自动在 Vision Pro 商店发布并沿用已有元数据，可随时在 App Store Connect 改可用性；支持 universal purchase（一次购买跨 Apple 设备，IAP/订阅可共享），也可建独立 app record 单独售卖 visionOS 版。
- 命名：App 名与副标题各 **最多 30 字符**；App 名中**不得包含 "Apple Vision Pro"**（描述中可以）；营销与商店文案有严格术语规范：`Apple Vision Pro` 三词大小写固定、不可换行、不加冠词 the、**不要泛称为 "headset"**；`visionOS` 首字母小写（即使句首）；把产品称为 "spatial computing app"，**不要描述为 AR/VR/XR/MR**。这些术语纪律对 PICO 商店文案同样有参考价值（PICO 侧有自己的品牌术语与双区合规，见同目录 [`pico-dev-account.md`](pico-dev-account.md)）。
- 截图/预览：必须在 **Settings 开启高质量录制**，否则录制是 foveated 有限分辨率；拍摄时头部固定、双脚平放、手放稳定表面；截图要准确描绘 surroundings（除非全沉浸），环境整洁且无敏感/个人/知识产权内容；可用 Apple Design Templates 或 Simulator 模拟但必须准确；Simulator 截图上传前要按规格裁剪。
- 图标：原生 visionOS 图标是由背景层 + 一到两层组成的**圆形 3D 对象**，注视时可微妙展开；兼容 iPad App 图标仍是圆角方形。这与 PICO 的 `PXRC-Package-R1001` 2–3 层 1024×1024 Display P3 分层图标、背景层 `alpha==255` 纯实底要求（【本仓】[`DISTRIBUTION_AND_STORE.md`](../../DISTRIBUTION_AND_STORE.md)）是同一类"分层图标"审核逻辑。
- **强制申报**：App Store Connect 要求 visionOS App 提供 **App motion information**——含快速转向或镜头突变等运动时必须声明，产品页会显示高运动体验徽章；隐私标签新增数据分组 **Surroundings → Environment Scanning**（mesh、平面、场景分类、图像检测）与 **Body → Hands / Head**（手部结构与运动、头部运动），且必须包含集成的第三方 SDK 数据实践；这些是提交新 App/更新的必填项。

**审核实战案例**：

- Jeff Johnson 的 **StopTheMadness Pro Spatial**（独立原生 visionOS 版，与 iOS/macOS 变体分别审核）2024-10-04 首发；10 月的更新（与已通过的 iOS/macOS 版相同改动）被以 **Guideline 2.1 - Performance - App Completeness** 拒绝，审核员称"after we launch the enable the Safari extension"后测试页功能不可用，但未说明具体失败步骤；作者自测无问题、怀疑审核员误解 Safari 扩展机制；回复申诉 **42 小时后** Apple 批准，回复仅称"Thank you for providing this information. We will continue the review"，无解释（【开发者复盘】[Lapcat Software, 2024-10-31/11-01](http://www.lapcatsoftware.com/articles/2024/10/3.html)）。同一文记录该 App 上线前三周**仅售出 21 份**，作者直言"I regret supporting Vision Pro"。
- Apple Developer Forums Thread 762413（2024-08）：企业应用 **Vuforia Vantage** 在 **TestFlight 外部测试**添加测试者时反复被拒，理由是在 Vision Pro 上使用"外部浏览器"做认证；审核建议用 `SFSafariViewController` 内嵌浏览器，开发者称按建议实现仍被拒、甚至禁用登录改走手机 App 认证也被拒；Apple App Review 介入核查后称"相信已解决"，帖中无开发者最终确认（【论坛一手】[Thread 762413](https://developer.apple.com/forums/thread/762413)）。这提示**登录/ OAuth / WebView 认证流是空间平台审核的高风险点**，我们的 OpenLark/Persona/Buffin 客户端若走 OAuth 登录必须提前准备审核演示账号与完整录屏。
- SpatialAppHub 作者两次被拒后细读 HIG，归纳的拒绝风险包括：要求特定房间尺寸/配置、未同时支持坐姿与站姿、性能低于 90 fps、空间数据隐私违规、缺无障碍功能（【开发者复盘】[SpatialAppHub](https://spatialapphub.com/guides/vision-pro-developer-getting-started/)；该条为作者经验转述，具体审核口径以 Apple 现行指南为准）。
- 商业预期：该指南直言 Vision Pro 装机量很小，$4.99 面向几十万用户的 App 收入有限，当前收入机会主要是企业定制、Apple Design Award 级精选与早期平台专家优势；"If you need revenue this quarter, build for Quest instead."（同前）。

**映射到 PICO Space Pro**：我们面对的是**更早、补贴与比赛密度更高的窗口期**——PICO 开发者账号免费、双区注册、PICO Store 的 Early Access 支持付费买断/IAP/搜索/上新榜/编辑推荐，2026 中国区 Space Program 提交截止 2026-12-19 且允许同团队多作品（【本仓】[`DISTRIBUTION_AND_STORE.md`](../../DISTRIBUTION_AND_STORE.md)、[`CONTESTS_AND_AWARDS.md`](../../CONTESTS_AND_AWARDS.md)、同目录 [`pico-dev-account.md`](pico-dev-account.md)、[`pico-contests.md`](pico-contests.md)）。把 Apple 的审核教训转成 PICO 上架流水线：

1. **素材工厂**：写一个录制/截图脚本规范——用真机高质量合成画面（本仓 `tools/spatial-cast/spatial_cast.swift` 的 `screencap --spatial` 或系统录屏），避免 scrcpy 低清/光流伪影；截图展示真实环境与核心手势；准备中/英双语文案、30 字符级标题约束（PICO 字段长度以平台为准）、分层图标与隐私政策 URL。
2. **申报清单前置**：权限用途说明（眼动/手势/空间数据/相机/麦克风/网络）、运动强度声明、隐私标签（含第三方 SDK：如 `sherpa-onnx`、LiteRT、X25519 相关库、OpenLark 后端）、年龄分级、双区内容合规差异。
3. **审核可复现性**：每个提审包附 3–5 分钟操作视频 + 测试账号 + 离线 Demo 模式（本仓 CE-011 要求 `<10s` 可体验）；登录流准备审核专用账号与录屏，避免重蹈浏览器认证纠纷。
4. **多产物分别审核**：原生 APK（Spatial Compose/Unity）、WebSpatial manifest 应用、CLI/脚本工具不进商店但作为开发者工具分发；每个商店产物独立过 PXRC 三审与 Entitlement Check（付费/版权应用必须启用 PICO Entitlement Check）。
5. **被拒应对 SOP**：保留审核包版本、真机日志、Perfetto 与录屏；先按 PXRC 三项定位（信息/内容/功能），功能类拒绝附复现步骤与设备/OS 版本；通过开发者工单/赛事/官方社群渠道申诉（Apple 案例证明清晰举证 + 等待 42 小时级复核是常态）。
6. **商业组合**：不要把收入预期押在单一付费 App 的自然量上；用"Space Program 奖金 + Vibe Lab 开源影响力 + Early Access 付费/IAP + 企业/定制（Persona/Buffin/OpenLark 类）+ 仓库 CLI 生态"组合，与用户"想尽办法赚钱和参加比赛"的目标一致。

### 9. 架构与流程：最贵的错误是第一天的路线选择

两个一线复盘在架构决策上高度一致：

- SpatialAppHub 作者的首个 visionOS 项目耗时约为预估 3 倍、空间 UI 重写两次；他一开始选 Full Space，**花了两周与框架缠斗**而不是做产品功能；核心建议是先用简单 Window App 走通工作流，再碰 Immersive Space（【开发者复盘】[SpatialAppHub](https://spatialapphub.com/guides/vision-pro-developer-getting-started/)）。
- Drobinin 总结 visionOS 27 的三条交付路径：Compatibility（App Store Connect 一键让未修改 iOS App 运行，无任何空间翻译层——不会把 UITableView 变成 gaze 友好 UI、不推断深度、不加遮挡）、Native（SwiftUI + RealityKit + RCP 3）、基于 Spatial Preview 框架的 Mac/PC bridge；他的判据是"去掉空间性后产品是否仍是人们想要的同一个产品"——若是，就发兼容版；若价值依赖 3D 摆放/房间尺度/走动，必须从第一行代码原生架构（【开发者复盘】[Drobinin](https://drobinin.com/consulting/visionos/building-for-visionos-and-vision-pro/)）。
- 跨厂商视角建议以 OpenXR/WebXR 为标准、先 WebXR 原型（迭代快、分发是 URL、免审核周期），与我们 WebSpatial 零壳运行时 + `pico-cli url launch` 的路线一致（【开发者复盘】[Sandeep](https://sandeepkumarchaudhary.com/blog/visionos-3-app-development-in-production-lessons-and)；PICO 侧 170 项 OpenXR 扩展见【本仓】[`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](../../BUILTIN_TOOLS_AND_ARCHITECTURE.md)）。
- LEGO 案例的流程经验：频繁出包、大量真机佩戴（"You have to wear the glasses to understand it"）、善用引擎官方支持渠道（PolySpatial Slack/论坛响应快）。

**映射到我们的组合栈**：信息/协作/工具类（OpenLark 客户端、GazeDrop 收件页、NetSight 面板、HoloVoice 字幕面板、Persona/Buffin 对话）优先 **Spatial Compose Planar + WebSpatial**，快速迭代与免壳分发；3D 主角/游戏（Neon Coaster、空间小游戏、Persona 3D 形象）再上 **Unity Spatial Adapter 或 OpenXR native**；`pico-space-pro-kit` CLI 作为统一编排与门禁层，把 Apple 用三年踩出的性能/内存/测试/审核纪律固化成脚本与 Skill，让后续上千个并行 Agent 的产出都过同一套门禁。

---

## PICO Space Pro 开发前置规避清单（开工前逐条勾选）

> 用法：每个新项目（或现有项目大改前）过一遍；"门禁"列对应本仓可落地的脚本/检查或平台工具。证据列编号对应文末来源表。

| # | 领域 | visionOS 血泪教训（证据） | PICO Space Pro 前置动作 | 门禁/工具 |
|---:| :--- | :--- | :--- | :--- |
| 1 | 帧率 | 90 fps 目标、掉帧内耳可感、审核可能卡 90fps（S1,S2,S10） | 设定稳态 72/90 Hz 目标（按项目），双眼预算先行 | `pico-cli perf trace record` + `scene-inspector`；`spacepro perf-gate`（待建） |
| 2 | Draw call/几何 | Shared <250 DC/<25 万顶点三角；Full <500/<50 万（S2） | 把阈值写入场景检查；合并同材质网格；简单碰撞体 | scene-inspector JSON 阈值脚本；Unity Stats/Profiler |
| 3 | Overdraw/透明 | 透明多层、粒子、每物实时阴影是高风险（S2,S11） | 限制透明层数；阴影只给关键物体；ETFR 开启 | Perfetto GPU；ETFR 扩展 `XR_META_foveation_eye_tracked`/`com.pico.xrpermission.ETFR`（本仓） |
| 4 | 热 | 热节流降频致迷失；Thermal State 仪器；`thermalStateDidChange`（S1,S3,S11） | 监听 Android ThermalManager/OpenXR 热级；预置 LOD/特效/模型档位降级链 | 30–60 min soak；`spacepro qa device --soak`（待建） |
| 5 | 内存 | USDZ 场景 30MB→5GB；IOSurface 残留；Material 强引用 Texture（S15） | 场景退出移除根实体+材质+纹理+集合；纹理尺寸上限；禁 16K 天空盒 | `dumpsys meminfo` 曲线；反复进出 10 次；Android Profiler |
| 6 | 后台存活 | Android 16 Phantom Process Killer（本仓 PITFALLS 2.3） | 长驻守护用用户级服务/前台服务正确类型；重连与状态恢复 | 本仓 phantom-killer 核查脚本；真机杀后台回归 |
| 7 | 眼动隐私 | Apple 不开放 gaze；捏合前无注视信息；hover 进程外不能跑代码（S4,S7） | PICO 开放 EYE_TRACKING 但按"gaze 瞄准、确认提交"设计；权限用途说明+拒绝降级 | 权限清单评审；真机眼动用例矩阵 |
| 8 | 热区/间距 | ≥60pt 中心距或 16pt 边距；44pt 在眼手模式临界（S7,S11,S12） | 可点元素含扩展热区 ≥60×60dp；间距 ≥16dp；破坏操作 ≥24dp+长按 | UI Lint（本仓 CE-001–016）；XCTest 式尺寸断言的 Compose 等价测试 |
| 9 | Hover 噪音 | 视线扫过触发副作用=焦躁；自定义 hover 不能执行代码（S7） | gaze-enter 不挂音效/Toast/弹窗/网络；反馈仅锁定/提交瞬时 | 代码审查规则；WebSpatial 依赖系统捏合派发（本仓） |
| 10 | 文本 | visionOS 默认 17pt/最小 12pt；粗字重；优先 2D；billboard；忌阴影（S6） | Text Token 17–19dp Medium 正文；12–14dp 仅装饰；3D 标签 billboard；Dynamic Type 全档 | Compose 预览各字号；截图巡检；`spacepro qa` 字号矩阵 |
| 11 | 阅读距离/深度 | 阅读内容 ≥1m；避免多深度快速切换（S7） | Planar 默认视距 1.75m、重心 -5°~-10°；字幕/面板位置规范 | 真机佩戴验收；场景坐标审查 |
| 12 | 键盘 | 自动弹键盘是头号杀手；虚拟键盘累（S10 及本仓坑 4） | 禁 `autoFocus`；语音+快捷芯片优先；物理键盘透视/PICO Connect 兜底 | 启动录屏检查；表单走查 |
| 13 | 舒适/晕动 | 1.5m 边界淡出；平滑过渡；退出语义清晰；地面参考（S8,S9） | 游戏提供瞬移/snap turn/vignette/强度调节；所有模式一键回透视 | Neon Coaster 舒适套件；坐/站双姿态测试 |
| 14 | 输入多模态 | 最多 2 同时触摸；碰撞体静默忽略；坐标系手性（S5,S10,S13） | 眼手→手势→6DoF 手柄→键鼠降级；简单碰撞；坐标转换单测 | 真机输入矩阵；`XR_ANDROID_mouse_interaction` 验证 |
| 15 | 滚动冲突 | 头部追踪移动视口与滚动手势打架（S11） | 滚动容器与视口跟随逻辑解耦；长列表用分页/锚点 | 真机滚动走查（含头部微动） |
| 16 | 模拟器边界 | 时序/眼动/手势/音频/热/彩透模拟器不可信（S1,S12,S14） | 模拟器跑逻辑/CI；每个 RC 真机 targeted pass | `spacepro qa unit/device` 分层；RC 视频存档 |
| 17 | 工具链 | Unity 需 ARM 编辑器；actool/CLT；LAN 权限；版本升级设备丢失（S14） | 固定 NDK/AGP 8.5+/JDK/Unity 版本；macOS 本地网络权限预授权 | 本仓 TOOLCHAIN 文档；环境自检脚本 |
| 18 | 16KB 对齐 | Android 16 要求 16KB ELF 页对齐（本仓 PITFALLS 3.3） | 所有 arm64-v8a `.so` 过 `0x4000` 对齐；AGP 8.5+/NDK r27+ | `Validate-VibeLabApk.py`；`scripts/zero-leak-audit.sh` |
| 19 | 审核材料 | 低清 foveated 截图被拒风险；运动申报必填；隐私分组（S5） | 高质量真机录制；中英双语文案；运动声明；隐私标签含三方 SDK | 素材工厂脚本；提审清单（DISTRIBUTION 文档） |
| 20 | 登录/认证 | TestFlight 外部测试因浏览器 OAuth 反复被拒（S16） | OAuth 用系统/内嵌安全流；准备审核账号+录屏+离线模式 | 提审包附演示账号与视频 |
| 21 | 拒绝应对 | 模糊 2.1 拒绝；同代码跨平台分别审核；申诉可通过（S17） | 多产物分别提审；拒绝后举证（日志/视频/复现）；工单 SOP | 审核状态轮询（pico-release-cli）；申诉模板 |
| 22 | 长稳/泄漏 | 30 分钟零闪退是 PICO 审核功能项（本仓 DISTRIBUTION） | 30 分钟连续运行 + 反复进出场景 + 内存曲线 | `spacepro qa device --duration 1800`；崩溃日志收集 |

---

## 可落地的点子（按价值排序）

### 1. `spacepro perf-gate`：把 visionOS 三年性能预算变成 PICO CI 门禁（价值最高、通用性最强）

- **做法**：在 `pico-space-pro-kit` CLI 新增子命令，封装 `pico-cli scene-inspector start --format json` 与 `pico-cli perf trace record`，解析 draw call / 三角面 / 顶点 / 帧率 / 帧 deadline 错过率 / 内存 / 热状态曲线；内置本表第 1–6、22 行阈值（Shared 保守档与 Full 游戏档两套），输出 Markdown/JSON 报告并在超阈值时非零退出；支持 `--soak 1800` 长稳模式与"反复进出场景 N 次"内存回归。
- **所需能力**：Shell/Node CLI 开发、Perfetto trace 解析（`trace_processor`）、ADB 与 pico-cli 编排；本仓已有 `bin/spacepro` 插件式结构与真机，工程量 M。
- **对标证据**：Apple 官方量化预算（S2）、RealityKit Trace 方法论（S1,S19）、论坛 5GB 内存事故（S15）。

### 2. `spacepro qa-matrix`：空间应用真机 QA 矩阵 + 热区/文本静态 Lint

- **做法**：① 静态检查 Spatial Compose/XML 与 WebSpatial 代码中的点击元素尺寸（≥60dp）、间距（≥16dp）、`autoFocus`、gaze-enter 副作用、字号 Token；② 生成人工真机矩阵 checklist（眼动相邻归属、手势、空间音频房间、坐站、晕动、外设、30/60 分钟热）；③ 自动采集截图并做字号档位对比。可参考 HelpMeTest 的 XCTest 断言思路写 Compose UI Test / Web 端 Playwright。
- **所需能力**：Android UI Automator/Compose Test、Playwright、Markdown 模板；工程量 M；可直接服务所有项目与比赛提交。
- **对标证据**：S12（QA 实践）、S7（HIG 间距）、S6（排版）。

### 3. GazeDrop 的"Apple 不能做、PICO 能做"差异化：隐私优先的注视传输

- **做法**：在现有 X25519 四符文注视互传基础上，补齐 Apple 式交互纪律与 PICO 权限合规：注视只高亮对端（系统级反馈），**传输确认必须捏合/语音/物理键**；首次使用展示眼动权限用途与"gaze 数据不出设备"说明；传输全程端到端加密、大文件分片、接收侧落盘回执（已有 `.agctx.json` 胶囊与 Android 系统分享链路）；增加眼动丢失/漂移时的手柄/键鼠配对降级；把"注视配对 + 捏合确认"做成可演示的 30 秒比赛视频。
- **所需能力**：PICO Eye Tracking API/权限、现有 GazeDrop 双端代码（`github.com/Boulea7/gazedrop-xr`）、UX 评审；工程量 S–M。
- **对标证据**：Apple 不开放 gaze（S4,S7）反衬 PICO 开放能力的差异化；LEGO"Bounded 不知道看什么"教训要求我们不把连续性押在 gaze 上（S13）。

### 4. HoloVoice 热自适应字幕管线与可读性套件

- **做法**：监听 Android 热状态与 NPU 负载，自动切换离线模型档位（如 `sherpa-onnx` 量化小模型 ↔ 大模型）、字幕刷新频率与翻译批大小；字幕 UI 严格执行 2D/≥17dp Medium/高对比胶囊/billboard/字号设置；增加"长会议 60 分钟 soak + 内存曲线 + `SIGILL` 崩溃回归"（本仓已知 #3490）。
- **所需能力**：Android Thermal API、现有 `holovoice-xr` 模型推送脚本与 `spacepro captions` 编排；工程量 M。
- **对标证据**：热降级最佳实践（S3,S11）、HIG 排版（S6）、本仓硬件坑 3.2。

### 5. Neon Coaster 舒适套件 + 比赛级性能包

- **做法**：实现舒适选项（平滑/瞬移移动、snap turn、vignette、速度与 FOV 调节、座舱静止参考、一键退出）；按 `perf-gate` 跑 90 fps 稳态与 30 分钟热 soak；完成 16KB 对齐与分层图标；准备 Space Program 提交包（截止 2026-12-19，见 [`pico-contests.md`](research/claude-sweep/pico-contests.md)）与高质量截图/视频。
- **所需能力**：Unity Spatial Adapter 6.3.0 或 OpenXR、游戏设计、真机；工程量 M（功能）+ S（门禁接入）。
- **对标证据**：晕动阈值与 HIG 舒适规则（S8,S9）、90fps 审核门禁（S10）、LEGO 90fps 优化手法（S13）。

### 6. "空间审核素材工厂 + 申诉 SOP"

- **做法**：一个脚本/目录规范产出：真机高质量截图（含环境与手势）、3 分钟演示视频（含离线 Demo）、中英双语文案、隐私标签草稿（权限 + 三方 SDK 清单）、运动声明、审核账号说明；模板化拒绝申诉信（附日志/视频/复现步骤）。可被所有项目与未来参赛团队复用，本身也可作为仓库的社区贡献点。
- **所需能力**：录屏/截图工具链（`spatial_cast.swift`、pico-cli）、文案与合规知识（同目录 `pico-dev-account.md`）；工程量 S。
- **对标证据**：Apple 截图/申报要求（S5）、两起审核纠纷（S16,S17）。

### 7. NetSight / Persona / Buffin / OpenLark 的长稳与内存专项

- **做法**：为每个长驻客户端建立"启动→持续运行→反复进出空间→退出"的内存/崩溃/热基线；修复根实体/材质引用释放；核查 Phantom Process Killer 下守护进程保活与重连；OpenLark 客户端做密文本可读性重构（折叠窄轨、大字号减列、语音+快捷芯片输入、OAuth 审核流）；Persona/Buffin 的 3D 形象与空间音频做资源预算。
- **所需能力**：各项目代码库、ADB/Profiler、UI 重构；工程量 M–L（按项目）。
- **对标证据**：内存事故（S15）、PolySpatial 资源副本（S14）、文本规则（S6）、审核认证坑（S16）。

### 8. 把本报告做成 `pico-cli` Agentic Skill / 评审规则包

- **做法**：将清单 22 条与来源表结构化为 `pico-spatial-agentic-tools` 可安装的 Skill 或仓库 `skills/avp-pitfalls-review/`，供多 Agent 在写代码、Review、提审前自动调用；与官方 `pico-dev-knowledge` MCP 互补（【本仓】[pico-official-dev.md](research/claude-sweep/pico-official-dev.md)）。这直接服务用户"多 Agent、深度、多角度 Review"的要求。
- **所需能力**：Skill 编写、CLI 插件约定；工程量 S。

### 9. 空间小游戏的"AVP 避坑模板"

- **做法**：沉淀一个最小空间游戏模板（Shared 启动 + 可选 Full、简单碰撞、60dp 热区、舒适移动、90fps 预算、热降级、完整五态弹窗、离线可玩 `<10s`），后续上千个头脑风暴出的小游戏都从模板派生并自动过门禁，用于比赛多作品组合（规则允许同团队多份作品，见 [`pico-contests.md`](research/claude-sweep/pico-contests.md)）。
- **所需能力**：Unity/Compose/WebSpatial 三选一模板 + CI；工程量 M。

---

## 对现有项目的启示（逐项）

- **pico-space-pro-kit CLI（`./bin/spacepro`）**：最大受益者。建议新增 `perf-gate`、`qa-matrix`、`audit-release`（聚合 16KB 校验、零泄漏审计、权限清单、素材完整性）三个子命令，把本清单变成可执行门禁；在 `AGENT_ONBOARDING_PLAYBOOK.md` 的服务表（GazeDrop :9499、HoloVoice :9488、NetSight :9477、Buffin :19514、Neon Coaster 独立）基础上为每个服务挂"性能/内存/热"基线采集；多 Agent 并行开发时用同一套阈值避免各项目质量参差。
- **GazeDrop XR（`dev.gazedrop.xr`）**：把 PICO 开放眼动转化为差异化核心交互，但严格执行"gaze 瞄准 + 捏合/语音提交"与权限透明；传输突发（大文件）做内存分片与热观察；配对/接收流程补齐五态闭环与眼动丢失降级；其双端收发证据（`gazedrop-xr` PR #1）可作为审核演示视频素材。
- **HoloVoice XR（`dev.holovoice.xr`）**：字幕可读性按 HIG 数值重做 Token（2D、≥17dp Medium、高对比胶囊、字号设置）；离线模型管线加热自适应档位与 60 分钟 soak；优先回归 `sherpa-onnx SIGILL`（本仓 #3490）在当前系统镜像的状态；字幕场景是"文本可读性 + 热持续负载 + 音频卫生（不劫持 STREAM_MUSIC）"三重坑的交汇点。
- **NetSight MR（`dev.netsight.mr`）**：先过 macOS/Android 本地网络权限与 ADB Reverse 稳定性（本仓 PITFALLS 2.1/2.2）；雷达可视化控制 draw call/粒子/透明 overdraw 预算；长时扫描的线程与唤醒锁、热与内存曲线纳入 `perf-gate`；拓扑节点文字走 billboard/字号 Token；多协议结果面板遵循单窗聚焦 + 底部胶囊。
- **Neon Coaster XR（`dev.neoncoaster.xr`）**：作为比赛主攻作品，优先落地舒适套件（晕动是空间游戏差评/审核风险首因）、90fps 稳态与热 soak、简单碰撞与输入多模态、16KB 对齐与分层图标；可直接复用 LEGO 案例的"错峰更新、合并网格、压缩阴影/贴图"手法；提交节奏对齐 Space Program 2026-12-19 截止与线下真机调试开放日（见 [`pico-contests.md`](research/claude-sweep/pico-contests.md)）。
- **Persona / Buffin Spatial（`dev.buffin.spatial`，:19514）**：长驻守护 + E2EE 自动配对要验证 Phantom Process Killer 下的存活与重连；3D Persona/虚拟形象注意材质→纹理引用释放与骨骼层级约束（PolySpatial 骨骼坑同样适用于 Unity 路线）；对话 UI 走密文本可读性规范；若含账号登录，提前准备 OAuth 审核流与演示账号（Apple 认证拒绝教训）。
- **OpenLark / 飞书客户端**：这是把桌面高密度协作软件空间化的最高风险项目，直接对照 Notion/Slack/Microsoft 365 反面案例（本仓 VISIONOS 文档第二节）：折叠左侧窄轨、取消 hover 显隐微手柄、底部单一上下文胶囊、语音听写 + 快捷芯片替代键盘、消息/文档文本 ≥17dp Medium 与 Dynamic Type；会议场景遵守音频回环卫生与控制条自动淡出；登录/权限流按审核高风险项准备。
- **空间小游戏（Neon Coaster 之外的 brainstorm 产物）**：统一从"避坑模板"派生——Shared 启动、最小沉浸、舒适选项、60dp 热区、简单碰撞、90fps 预算、热降级、完整弹窗闭环、离线 Demo；比赛允许同团队多作品，用模板把"上千个想法"的边际质量成本压到最低，同时每个作品都过 `perf-gate` 与审核素材工厂。

---

## 待验证

1. **Reddit 一手帖文未取得**：本环境对 `www.reddit.com` 的 JSON/RSS/旧版镜像返回 403/429，WebFetch 域名级不可用，Redlib 公共实例 429/403/超时。建议后续用 `ego-qa --worker avp-pitfalls` 无头实例或已登录 Ego Lite 实例补采 `r/visionosdev` 高赞帖（关键词：performance、thermal、memory、review rejection、simulator vs device），并把帖文 URL/评分/日期补入来源表。
2. **硬件规格代际（部分已核验）**：HelpMeTest 博客称 Vision Pro 为 16 GB 统一内存、90/96 Hz 显示——经 Apple 官方技术规格页（[apple.com/apple-vision-pro/specs](https://www.apple.com/apple-vision-pro/specs/)，2026-12-04 核验）确认：当前在售 M5 款为 **16 GB 统一内存**，显示屏支持刷新率 **90/96/100/120 Hz**，故该博客的 16 GB、90/96 Hz 说法与官方规格一致；Drobinin 文章称 M5 级 Vision Pro 兼容窗以 4K/90Hz 渲染并会热节流，其中"4K/90Hz 兼容窗渲染"为作者转述 WWDC26 的说法，仍需以 Apple 文档与真机核验。M2 首发款与 M5 新款的热设计/持续性能差异仍建议以官方规格与支持页为准后再写入对外材料。
3. **visionOS 26/27 新 API 细节**：`thermalStateDidChange`、`LevelOfDetailComponent`、`SurroundingsLight`、`GaussianSplatResource`、Reality Composer Pro 3 Script Graph 均为博客转述 WWDC26 Session 279/282/287/252，API 签名、可用性与行为需在 developer.apple.com 文档与 Xcode 26 SDK 中核对。
4. **Apple 审核口径的时效性**：SpatialAppHub 归纳的"90fps 审核门槛、必须支持坐/站、拒绝特定房间尺寸"为开发者经验，非 Apple 公开条文；应以现行 App Review Guidelines 与 visionOS 审核实际反馈复核。Thread 798742 的 visionOS 26 内存回归与 `FB21327973` 尚无公开最终修复结论，需跟踪 Feedback/Release Notes。
5. **PICO 侧对应机制待真机/官方文档核验**：眼动权限在 Spatial Compose/Unity/WebSpatial 三栈的确切 Manifest/权限键与审核用途说明模板；PICO Store 是否有显式"运动舒适度/晕动申报"字段；`pico-cli perf-gate` 所需 scene-inspector JSON 字段在当前 `@picoxr/pico-cli@1.0.0` 的完整 schema；Android ThermalManager 回调在 PICO OS 6 的实际暴露程度。
6. **本仓各项目当前基线未测**：GazeDrop/HoloVoice/NetSight/Neon Coaster/Persona-Buffin/OpenLark 客户端的真机帧率、内存、热曲线、30 分钟稳定性本轮未采集；清单阈值（250/500 draw call 等）是 Apple 平台数字，迁移到 SM8850P + PICO 渲染栈后应先用本仓基准项目标定 PICO 自己的保守阈值。
7. **商业数据为单方陈述**：StopTheMadness Pro Spatial 前三周 21 份销量、SpatialAppHub 的收入判断均为作者个人经验，不代表平台整体销量；PICO Space Pro 装机量与商店流量暂无公开数据。
8. 本报告所有 2026 年日期的博客/论坛内容来自研究环境检索索引（检索日 2026-12-04），引用时已标注来源页面自署日期；若对外发布，建议再次打开 URL 确认内容未变更。
9. **事实核查记录（2026-12-04，本轮 QA）**：已打开并逐条比对来源表全部 24 个外部 URL——Apple 文档/HIG 以 `tutorials/data` JSON 原文核对数值与原话，Apple 论坛线程（798742/762413/790041/757062 及板块排序列表）经可渲染会话核对，第三方博客与 Unity 案例全文检索关键数字、日期与引语。结果：**24 个 URL 全部可访问，无死链**；核心参数与引语（250/500 draw calls 与 25 万/50 万顶点三角、visionOS 字号 17/12 pt 全平台表、16 pt/60 pt/1 m/1.5 m 边界、visionOS 2 SDK、名称 30 字符与术语规则、最多 2 触摸事件、隐私分组、Thread 798742 的 30 MB→5 GB/2.66 GB/`VM: IOSurface`/`FB21327973`/`UnlitMaterial` 强引用、Lapcat 21 份与 42 小时、LEGO 6 人/<100 天/80 关/60,353 砖/每砖 ≤2 GameObject/64×64 阴影/"We didn't know what people were looking at"、各博客自署日期）均与来源一致。已就地修正 6 处：① 结论 1"内耳感受到"改归 Drobinin 复盘（Apple《Analyzing performance》原文无此比喻，该文档有的是 90 FPS 目标与 Persona/SharePlay/视频/滚动场景清单）；② 结论 3 `thermalStateDidChange` 的版本语境由"visionOS 26 时代"改为 WWDC26/visionOS 27 周期并保留待核验标注；③ 删除 Empire UI 文中并不存在的"自嘲 12px caption 违反规则"细节，改写为对其示例 token 自相矛盾的如实指出；④ 第 6 节 SpatialAppHub"坐/站拒绝"改为"常见风险转述"并说明作者未逐一说明自身被拒理由；⑤ 来源表 HIG《Designing for visionOS》更新日期由无据的 2025-07-01 更正为变更记录最新条目 2024-02-02；⑥ 待验证 2 的 16 GB/90-96 Hz 经 Apple 官方规格页确认。全文复查无手机号、住址、密码、凭据、公司内部信息或对用户身份/雇主的提及；论坛公开帖中的他人 Apple ID 等标识未引入本文。

---

## 来源表

| 标题 | URL | 日期 | 要点 |
| :--- | :--- | :--- | :--- |
| Analyzing the performance of your visionOS app（Apple 官方文档） | https://developer.apple.com/documentation/visionos/analyzing-the-performance-of-your-visionos-app | 访问 2026-12-04 | 90 FPS 目标与掉帧感知；RealityKit Trace 模板各仪器；Thermal State；真机 profiling 才可信；先孤立再共存 profiling |
| Reducing the rendering cost of RealityKit content on visionOS（Apple 官方文档） | https://developer.apple.com/documentation/visionos/reducing-the-rendering-cost-of-realitykit-content-on-visionos | 访问 2026-12-04 | Shared <250 DC/<25 万顶点三角、Full <500/<50 万；合并网格、overdraw、纹理压缩、shader 预编译、减少 entity 提交与物理碰撞成本 |
| Creating a performance plan for your visionOS app（Apple 官方文档） | https://developer.apple.com/documentation/visionos/creating-a-performance-plan-for-visionos-app | 访问 2026-12-04 | 热限触发降频与迷失感；早期设量化目标、自动化指标；限制线程；内存与关键操作分配 |
| Adopting best practices for privacy and user preferences（Apple 官方文档） | https://developer.apple.com/documentation/visionos/adopting-best-practices-for-privacy | 访问 2026-12-04 | 系统不直接传眼/手数据；标准事件自动交互；ARKit 手数据需 usage description + ImmersiveSpace + 授权降级 |
| HIG — Eyes（Apple 官方设计指南） | https://developer.apple.com/design/human-interface-guidelines/eyes | 页面更新 2024-06-10 | 捏合前不提供注视位置；自定义 hover 进程外不能跑代码；16pt 边距/60pt 中心距；阅读 ≥1m；圆角目标；避免重复纹理 |
| HIG — Typography（Apple 官方设计指南） | https://developer.apple.com/design/human-interface-guidelines/typography | 页面更新 2025-03-07 | visionOS 默认 17pt/最小 12pt；忌细字重；更粗 Dynamic Type 与 Extra Large Title；优先 2D 文本；白字对比；billboard；忌阴影 |
| HIG — Immersive experiences（Apple 官方设计指南） | https://developer.apple.com/design/human-interface-guidelines/immersive-experiences | 页面更新 2025-06-09 | Shared/mixed/progressive/full；1.5m 边界自动淡出；Digital Crown 行为；过渡与退出语义；虚拟手中断处理；地面平面；边缘运动克制 |
| HIG — Designing for visionOS（Apple 官方设计指南） | https://developer.apple.com/design/human-interface-guidelines/designing-for-visionos | 变更记录最新条目 2024-02-02（2026-12-04 经 JSON 原文核验） | 内容相对头部摆放；舒适 fundamentals；间接手势优先；安全与 13+ 年龄；最低沉浸原则 |
| Submit your apps to the App Store for Apple Vision Pro（Apple 官方） | https://developer.apple.com/visionos/submit/ | 访问 2026-12-04 | 最低 visionOS 2 SDK；命名 30 字符与术语规范；高质量录制截图；三层图标；App motion 申报；隐私标签 Surroundings/Body；最多 2 同时触摸 |
| Spotlight on: Developer tools for visionOS（Apple Developer News） | https://developer.apple.com/news/?id=765ce4l3 | 2023-06-21 | Xcode 15/模拟器光标模拟眼+点击模拟捏合/Simulated Scenes/Previews/RCP/RealityKit Trace 发布 |
| Optimize app power and performance for spatial computing（WWDC23 Session 10100） | https://developer.apple.com/videos/play/wwdc2023/10100/ | 2023 | 空间计算功耗与性能优化官方讲座 |
| Meet RealityKit Trace（WWDC23 Session 10099） | https://developer.apple.com/videos/play/wwdc2023/10099/ | 2023 | RealityKit Trace 工具与指标官方讲解 |
| Getting Started as a Vision Pro Developer: What I Wish Someone Told Me（SpatialAppHub） | https://spatialapphub.com/guides/vision-pro-developer-getting-started/ | 2026-05-07 | 项目延期 3 倍/UI 重写两次/Full Space 缠斗两周；无原始眼动数据；复杂碰撞体静默忽略致 3 天调试；模拟器约 80%；审核拒绝风险；$99 账号；商业建议 |
| Why does my iPad app feel broken when I run it on Vision Pro?（Vadim Drobinin） | https://drobinin.com/consulting/visionos/building-for-visionos-and-vision-pro/ | 2026-06-16 | 兼容模式无空间翻译；44pt 临界；滚动与头追冲突；90Hz 与 M5 热节流；LODComponent/thermalStateDidChange；三交付路径；架构决策最贵 |
| visionOS 3 App Development in Production: Lessons and Pitfalls（Sandeep Kumar Chaudhary） | https://sandeepkumarchaudhary.com/blog/visionos-3-app-development-in-production-lessons-and | 2026-07-25 | OpenXR/WebXR 跨厂商；90Hz 与 <20ms MTP；瞬移/snap/暗角防晕；双手/手柄取舍（泛 XR 综述，仅取互证部分） |
| How a team of six ported LEGO Builder's Journey to Apple Vision Pro in three months（Unity 官方案例） | https://unity.com/resources/light-brick-studio-visionos | 页面署期 2024-03-13（PolySpatial 早期） | 6 人/<100 天/80 关/60353 砖；90FPS；Bounded 模式"不知道看什么"；每砖 ≤2 GameObject；64×64 打包阴影；Shader→MaterialX 修补；3D 纹理改 2D；真机优先 |
| PolySpatial visionOS FAQ 3.3.1（Unity 官方文档） | https://docs.unity3d.com/Packages/com.unity.polyspatial.visionos@3.3/manual/FAQ.html | 3.3.1 版 | VolumeCamera/PolySpatial Root；MarkFinal 释放副本；TMP 粉块；SortingGroup；ARM Unity 编辑器；actool/CLT；IL2CPP 大工程；骨骼层级限制；LAN 权限 |
| Apple Developer Forums Thread 798742：Memory not released after dismissing ImmersiveSpace with USDZ | https://developer.apple.com/forums/thread/798742 | 2025-08 至 2026-01 | 30MB→5GB 内存曲线；VM: IOSurface；UnlitMaterial 强引用 TextureResource；FB21327973；根实体移除；visionOS 26 回归报告 |
| Apple Developer Forums Thread 762413：Vision Pro TestFlight external… | https://developer.apple.com/forums/thread/762413 | 2024-08 | TestFlight 外部测试因浏览器认证被拒；SFSafariViewController 争议；Apple 介入称解决 |
| Apple Developer Forums — Spatial Computing General（按回复排序列表） | https://developer.apple.com/forums/topics/spatial-computing/spatial-computing-general?sortBy=replies&sortOrder=desc | 访问 2026-12-04（线程至 2026-04） | 20 个高信号线程：ManipulationComponent 间接输入 bug、RKAssetsCompiler error 3、write(to:) 崩溃、物理能量损失、Xcode segfault、SharePlay/TestFlight 生命周期等 |
| Apple rejected my Vision Pro app update（Jeff Johnson / Lapcat Software） | http://www.lapcatsoftware.com/articles/2024/10/3.html | 2024-10-31（11-01 补记） | StopTheMadness Pro Spatial 被 Guideline 2.1 模糊拒绝；同代码 iOS/macOS 通过；申诉 42 小时后通过无解释；前三周 21 份销量 |
| Spatial Computing QA: Testing Apple Vision Pro Apps（HelpMeTest） | https://helpmetest.com/blog/spatial-computing-qa-guide/ | 2026-10-07 | 模拟器/真机测试矩阵；60pt 断言；无 gaze XCTest API；Dynamic Type/Voice Control/3Hz 闪烁；5 分钟持续性能测试；空间音频房间测试；16GB 内存说法（待核验） |
| Apple visionOS UI Patterns: What Web Developers Can Steal（Empire UI） | https://empire-ui.com/blog/apple-vision-os-ui-patterns | 2026-08-04 | 玻璃材质层级 token；22px 窗口圆角（第三方主张）；玻璃文字 ≥15px/Medium；模糊层 ≤3 个/移动端 ≤20px；spring 克制与 reduced-motion |

### 本仓相关文档（内部来源，公开仓库路径）

- [`docs/VISIONOS_MIGRATION_AND_PITFALLS.md`](../../VISIONOS_MIGRATION_AND_PITFALLS.md)：visionOS 演进、12 款 App 拆解、Cloud Crystal 量化法则与 12 项 UX 踩坑（本文的设计侧母文档）。
- [`docs/research/claude-sweep/avp-design-porting.md`](avp-design-porting.md)：HIG/Liquid Glass 设计令牌与开源玻璃组件地图（同批并行报告）。
- [`docs/research/claude-sweep/pico-dev-account.md`](pico-dev-account.md)、[`pico-official-dev.md`](pico-official-dev.md)、[`pico-contests.md`](pico-contests.md)：PICO 账号/上架/官方工具链/比赛的同批调研。
- [`docs/DISTRIBUTION_AND_STORE.md`](../../DISTRIBUTION_AND_STORE.md)：Vibe Lab、PICO Store Early Access、PXRC 三审、16KB 对齐、分层图标、Entitlement Check。
- [`docs/TOOLCHAIN_AND_WORKFLOWS.md`](../../TOOLCHAIN_AND_WORKFLOWS.md)：`pico-cli scene-inspector`/`perf trace`、scrcpy、spatial-cast 等真机工具。
- [`docs/PITFALLS_AND_HARDWARE_BUGS.md`](../../PITFALLS_AND_HARDWARE_BUGS.md)：PICO 侧音频、ADB Reverse、Local Network 权限、Phantom Process Killer、16KB、`sherpa-onnx SIGILL`、WebSpatial 深坑。
- [`docs/AGENT_ONBOARDING_PLAYBOOK.md`](../../AGENT_ONBOARDING_PLAYBOOK.md)：GazeDrop/HoloVoice/NetSight/Buffin/Neon Coaster 服务名、端口与启动命令。

> 本文为公开仓库调研文档，不含任何个人信息、凭据或公司内部材料；所有外部事实以来源表 URL 为准，未能核验者已移入「待验证」。
