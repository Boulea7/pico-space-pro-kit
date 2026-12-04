# TraceSpace 临摹台 · 社媒与短视频内容包

> 内容：B 站动态 3 条、小红书笔记 2 篇、X 英文帖 3 条（含线程版）、30 秒短视频分镜表、封面文案，以及与 PICO 商店公开付费描图应用的对比口径。
> 成稿日期：2026-12-04。事实仅来自本机项目文件与当日公开网页调研；关键结论后标注来源（文件路径或 URL），拿不准的标「待核」。
> 输出文件：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/marketing/posts/tracespace-xr.md`

## 0. 发布口径与红线（发布前必读）

**可以说（均有来源）**

- TraceSpace 临摹台是面向 PICO Space Pro 与 Vibe Lab 的离线 MR 空间临摹 / 墙绘起型投影台，版本 0.1.0，包名 `io.github.boulea7.tracespace`；技术栈 Kotlin 2.1.20 + PICO Spatial SDK BOM 6.3.4（Spatial Compose），`arm64-v8a`，minSdk 32 / target 35。来源：`/Users/ln/Developer/Personal/tracespace-xr/README.md` 第 1–8 行、`/Users/ln/Developer/Personal/tracespace-xr/vibelab.yaml`。
- 产品代码与 16 张内置原创线稿以 Apache-2.0 许可开源（根 `LICENSE` 为 Apache-2.0 全文，含第三方 MIT 说明）；公开仓库 `https://github.com/Boulea7/tracespace-xr` 于 2026-12-04 经 `gh api` 核实为 PUBLIC，远端 HEAD `c9bacca` 与本地 main 一致，根目录含 `PRIVACY.md`。
- 完全离线、无账号、不申请 `INTERNET` 权限，不集成分析 / 崩溃上报 / 广告 SDK；仅声明 `com.picovr.permission.SPATIAL_DATA`，彩色透视由 PICO 系统 VST 合成、应用不读取相机帧。来源：`/Users/ln/Developer/Personal/tracespace-xr/docs/PRIVACY.md`（最后更新 2026-12-04）。
- 已实现能力：16 张程序化原创线稿（植物 / 传统纹样 / 动物三类，含银杏纹样等）；SAF 相册（含 U 盘）、系统分享、GazeDrop 收件目录选图并复制私有副本；A4 100 mm 校准格（300 dpi 本地渲染、FileProvider 分享，测试锁定 100 mm = 1181 px）；三点标定状态机（3 秒倒计时、扳机 / Space / 裸手取点路径）；透明度（默认 0.62）、大小 25–200%、旋转 ±180° 1° 步进（键盘 ±1°、Shift ±5°）、五色线稿着色、Sobel 边缘增强、隐藏（H）、锁定（L）、3 秒二次确认重标（R）；标定 profile 原子落盘与跨会话恢复、表面移动 1 mm / 姿态 300 ms 新鲜度 / 10 s 中断宽限等失效裁决；W1 图库台（1120×820 dp）与 W2 调整控制台（620×720 dp）双窗经共享 Controller + reducer 实时同步；默认简体中文、一键切 English；可点区域 ≥ 60 dp。来源：TraceSpace `README.md`「当前进度 / 窗口与界面结构 / 领域核心」、`docs/RUNTIME_WIRING.md`、`store/README.md`。
- 质量证据：JVM 单元测试 25 个测试类 / 185 用例，0 failures / 0 errors / 0 skipped（2026-12-04 XML 汇总）；JDK 21 离线 `testDebugUnitTest assembleRelease` BUILD SUCCESSFUL，release APK 24.44 MiB；官方 `vibelab_check.py` 汇总 PASS 27 · WARN 1 · FAIL 0；商店 7 张详情图中 detail-2..7 来自 Roborazzi + Robolectric 在 JVM 渲染的真实 Compose 帧。来源：TraceSpace `README.md` 第 37、60、76 行；`store/README.md`。
  - 核对代理复跑注记（2026-12-04）：25 类 / 185 用例 / 0 failures·errors·skipped 已经 `app/build/test-results/testDebugUnitTest/TEST-*.xml` 重新汇总核实（25 个 XML、185 tests）；但现存 `app/build/outputs/apk/release/app-release-unsigned.apk` 为 24.29 MiB（25,466,907 字节，07:09，早于 12:59 发布提交 `c9bacca`），仓内 `tools/vibelab_check.py` 与 `~/Developer/Personal/vibelab-starter/tools/vibelab_check.py` 当前均汇总 **PASS 26 · WARN 1（APK 构建时效）· FAIL 0**，README 所记 **24.44 MiB / PASS 27 · WARN 1** 是 MR 接线轮当时快照（其所述唯一 WARN `local.properties` 已随发布前清理删除）。B-3、X-3、X-4 引用这两个数字前必须按 §7 重跑 release 构建与自检并替换；在重跑结果出来前，帖中 `24.44 MiB`、`PASS 27` 口径标「待核」。
- 项目以【PICO Space Program 参赛作品】为商店描述首行口径（`vibelab.yaml` description）；调研记录中国区大赛作品提交截止 **2026-12-19 09:00（UTC+8）**，开源 / 可二次开发额外加分；全球 Devpost 赛区截止 2027-02-01。来源：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/pico-store-clones.md` 结论 9、§四.4、来源表（其引仓内 `docs/CONTESTS_AND_AWARDS.md`）。

**不能说 / 需等证据**

- 不得宣称「真机实测误差 ≤3 mm」「已通过 30 分钟 soak」：这些是 `README.md` 第 38 行与 `docs/RUNTIME_WIRING.md` §6 列明的**待真机验收项**（打印 100 mm 格尺误差 ≤3 mm、偏差 ≤5 mm；W2 开关 30 次；30 分钟 soak；force-stop 恢复），本轮明确不运行 adb、不勾验收。
- `store/detail-1.jpg`（母版 `store/detail-mr-tracing.jpg`）是 `tools/make_mr_composite.py` 产出的**程序合成 MR 示意图**，常驻「示意 / Illustration」徽标；视频与封面使用该图必须保留徽标，不得冒充真机截图。来源：TraceSpace `store/README.md` 第 14–19、246–249 行。
- 截至成稿，`vibelab.yaml` 的 `app.id: null`（首次提交尚未创建云端草稿），即**尚未提交 Vibe Lab / PICO 商店**；各帖 CTA 以 GitHub 开源仓库为主，商店链接用 `{{PICO商店链接}}`，不得写「已上架 / 可在商店下载」。
- 竞品价格、评分、评论为 2026-12-04 商店详情页与公开评论接口抓取口径（调研文件标注当日抓取）；发布前需按来源 URL 复核价格与版本。对比只引用商店公开信息，不使用对方截图、美术、图标或任何第三方游戏 / 影视 IP 名称与素材，不对开发者做人身评价。
- TraceSpace 本地 `README.md`「当前进度」最后一条仍写「全部仅在本地、无 remote，推送需用户授权」，与 2026-12-04 已核实的公开远端（PUBLIC、HEAD 一致）不一致；该文档更新属于 tracespace-xr 仓维护事项，本内容包不代改其他文件。

**占位符（发布时替换）**：`{{发行主体}}`、`{{联系邮箱}}`（项目 `vibelab.yaml` 注释明确 contact_email 故意不填、统一走 GitHub Issues）、`{{隐私政策网址}}`（可直接用已核实存在的 `https://github.com/Boulea7/tracespace-xr/blob/main/PRIVACY.md`）、`{{B站账号}}`、`{{小红书账号}}`、`{{X账号}}`、`{{PICO商店链接}}`、`{{发布日期}}`。

---

## 1. 公开付费描图应用对比（事实口径）

数据来源：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/pico-store-clones.md`（2026-12-04 抓取中国区 PICO Store `store.picoxr.com/cn` 详情页 `_ROUTER_DATA` 与公开评论接口；以下三条见该文件第二节全景表与第三节候选 1）。价格为人民币买断价，发布前请按商店页复核。

| 应用（商店页） | 商店署名开发者 | 收费 / 价格 | 版本与上架 | 评分（2026-12-04） | 商店公开功能要点 |
| --- | --- | --- | --- | --- | --- |
| 金冉画板 [链接](https://store.picoxr.com/cn/detail/1/7675608038585221166) | 沈阳金冉科技 | 买断 **¥69.9** | v0.2.0，2026-09-10，89.8 MB，标注仅 Space Pro / 4 Ultra | **0 评分**（新上架） | 参考图叠加真实画板，缩放 / 旋转 / 透明度 |
| 墙绘投影 [链接](https://store.picoxr.com/cn/detail/1/7704997488868081706) | 成都帧库传媒 | 买断 **¥29.9** | v1.0.2，2026-11-12，46 MB，标注仅 Space Pro / 4 Ultra | **0 评分** | 真实墙面 MR 画布 |
| 铅笔-学习画画 [链接](https://store.picoxr.com/cn/detail/1/7683944882641092661) | Lead Head Studio | 买断 **¥34.9** | v1.0.0，2026-12-01，**1.71 GB**，标注仅 Space Pro | **0 评分** | 真实纸笔素描教学，含大体量教学内容 |

三款合计 **¥134.7**，均为 2026 年 9–12 月新上架、抓取时 0 公开评分、暂无公开评论；调研文件「待验证」第 5 条同时注明：六个 0 评分新付费工具的实际质量需真机购买 / 试用验证，本内容包不替它们下「薄包装」结论。

**同店开源免费范式（可引用的生态事实）**：PICO 中国区商店已有社区开源移植工具获得口碑——写意画笔（Open Brush 的 PICO 移植，Apache-2.0，免费，97 评分 / 95% 推荐）、写意建模（Open Blocks 移植，免费，17 评分 / 76%）、UVC 快传（EasyUVCStreamer，AGPL-3.0，免费）。来源：同调研文件第二节表与结论 7，商店链接与上游仓库 URL 见其来源表。

**TraceSpace 对照（只列本机文件可证的差异点）**

| 维度 | 三款付费描图应用的公开口径 | TraceSpace 临摹台 |
| --- | --- | --- |
| 价格 | 买断 ¥29.9 / ¥34.9 / ¥69.9，合计 ¥134.7 | **免费 + 开源（Apache-2.0）**，仓库 `https://github.com/Boulea7/tracespace-xr` |
| 对齐方法 | 商店描述为贴图 + 缩放 / 旋转 / 透明度（金冉）；真实墙面画布（墙绘投影）；纸笔教学内容（铅笔） | 三点标定状态机 + 可打印 A4 100 mm 校准格；米制尺寸拟合（边限 2 cm–3 m、1 mm 漂移裁决、0.42° 直角容差），目标验收精度 100 mm 格尺 ≤3 mm（**待真机验收**） |
| 图层调整 | 缩放 / 旋转 / 透明度为公开共有项 | 另有五色线稿着色、Sobel 边缘增强与强度缓存、隐藏参考看笔迹、锁定防误触、重标二次确认、旋转保比例 |
| 持久化 | 调研未记录其锚点 / profile 能力（待核） | 标定 profile（锚点 basis + 三点局部坐标 + 全部调整）原子落盘、跨会话按锚点恢复，表面移动 / 失效落盘标记，`.bak` 轮转 |
| 选图入口 | 商店描述未展开（待核） | 内置 16 张原创线稿；SAF 相册含 U 盘；系统分享；GazeDrop 收件目录；导入解码长边 ≤2048 采样与坏图回滚 |
| 窗口与语言 | 调研归类为「手机 / 平板 UI 搬进 VR」的行业普遍形态（结论 10，非针对三款的实测） | 原生 Spatial Compose 双窗：W1 图库台 + W2 独立 620×720 dp 控制台实时同步；中英即时切换 |
| 隐私 | 未取得三款隐私政策正文（待核） | 无 INTERNET 权限、无账号、无遥测；仅 SPATIAL_DATA；双语隐私政策随仓与应用内 |
| 工程可信度 | 0 评分、无口碑数据 | 185 个 JVM 用例 + Roborazzi 真实 Compose 帧；release 构建与官方自检通过；MR 跟踪闭环移植自 MIT 参考内核并逐文件标注 Adapted 来源 |

**对比话术原则**：用「商店公开标价 / 抓取时 0 评分」这类可复核事实制造反差，不写「吊打 / 抄袭 / 割韭菜」；把落点放在「同样的核心交互，我们选择开源免费 + 把标定精度和双窗体验做扎实」。若评论区有人追问竞品体验，统一回复口径：「我们只核对了商店公开信息，欢迎真机对比；TraceSpace 的真机精度验收报告出来后会公开」。

---

## 2. B 站动态（3 条，可按发布节奏选用）

> 配图统一从 `/Users/ln/Developer/Personal/tracespace-xr/store/` 取：首图建议 `poster-2560x1440.jpg`（宽海报）或 `square-poster-1024.jpg`；九宫格可用 `detail-1.jpg`…`detail-7.jpg`（注意 `detail-1.jpg` 是带「示意」徽标的程序合成 MR 图，`detail-2..7` 是真实 JVM Compose 帧）。来源：`store/README.md`。

### B-1 开源发布主动态（首发用，配宽海报 + 3–6 张详情图）

**正文（可直接粘贴）：**

做了一个给 PICO Space Pro 用的 MR 临摹台——「TraceSpace 临摹台」，现在开源免费。

它解决的事情很直接：选一张图（内置 16 张原创线稿，或相册 / U 盘 / 系统分享 / 手机投过来的自己的图），在彩色透视里把它变成半透明图层，用三点标定对齐到真实纸面或墙面，按真实米制尺寸投影，然后照着描。

完整流程：选图 →（可选）在应用里渲染并分享一张 A4 100 mm 校准格打印出来 → MR 里用开口准星对准三个角点（3 秒倒计时，扳机 / 手柄 / 空格都能取点）→ 在独立调整窗调透明度、大小、旋转、五种线稿色、边缘增强 → 锁定后开描。标定档案会保存在头显里，下次戴上可恢复；纸面被移动超过 1 mm、三点脱离平面或头姿超时，都会给中英双语提示，不会让你对着错位的图白描。

为什么选择开源免费：我核对了 2026-12-04 的 PICO 中国区商店公开数据，同类「把参考图贴到真实平面」的付费应用有三款——金冉画板 ¥69.9、墙绘投影 ¥29.9、铅笔-学习画画 ¥34.9，合计 ¥134.7，且抓取时三款都是 0 评分的新上架应用。核心交互并不神秘，真正的门槛在标定精度、锚点稳定性、双窗体验和隐私边界。TraceSpace 以 Apache-2.0 许可完全开源：不收钱、无账号、不申请联网权限，图片和标定数据只留在头显本地。

项目正在参加 PICO Space Program。如实说明：MR 跟踪闭环已完成接线并通过 185 个 JVM 测试与 release 构建，但 PICO Space Pro 真机精度验收（目标：100 mm 格尺误差 ≤3 mm、偏差 ≤5 mm）和 30 分钟稳定性测试还在设备里程碑里，结果出来会公开。

开源仓库：https://github.com/Boulea7/tracespace-xr
欢迎 star、提 issue、贡献线稿；有 PICO Space Pro 的朋友尤其欢迎帮忙做真机验收。

**标签**：#PICO #PICOSpacePro #MR混合现实 #VR绘画 #临摹 #开源软件 #独立开发 #空间计算

**事实依据**：功能与许可见 `/Users/ln/Developer/Personal/tracespace-xr/README.md`；竞品价格 / 评分见 `docs/research/claude-sweep/pico-store-clones.md` 第二节表（商店 URL 见 §1 表）；真机验收口径见 README 第 38 行。

### B-2 流程科普动态（配合 30 秒短视频发布，视频见 §5）

**正文（可直接粘贴）：**

30 秒讲清「在 PICO 里把线稿投到纸上描」怎么用：

第一步选图：W1 图库内置 16 张程序化原创线稿（植物、传统纹样、动物三类），也可以通过系统相册 SAF（含 U 盘）、系统分享或 GazeDrop 收件目录导入自己的图，导入时会做解码校验。

第二步标定：可以先在「校准页」渲染一张 A4 300 dpi 的 100 mm 校准格并分享打印；进入 MR 舞台后，用头部 3D 开口准星依次对准纸面三个角，3 秒倒计时到点自动取点，也可以扳机 / A / 空格立即取。标定状态机会拒绝不共面、边距越界、姿态过期等情况并给出具体原因。

第三步调整与描图：W2 独立控制台实时同步——透明度（默认 62%）、大小 25–200%、旋转 ±180°（1° 步进，键盘 Shift 加速）、五色线稿着色、边缘增强强度；按 H 隐藏参考图看自己的笔迹，按 L 锁定防止误触，按 R 三秒确认重标。

两个安心细节：标定 profile 保存后可跨会话恢复，锚点位移超过 1 mm 会判定失效并引导重标；全程离线，不联网、无账号。

视频中 MR 描图画面是带「示意」徽标的程序合成图，不是真机截图；真机画面等设备验收后补拍替换。

开源地址：https://github.com/Boulea7/tracespace-xr （账号 {{B站账号}}）

**标签**：#PICO #MR绘画教程 #临摹台 #开源 #VR教程

**事实依据**：流程与参数见 TraceSpace `README.md`「窗口与界面结构」、`vibelab.yaml` description、`store/README.md` 六帧说明；合成图口径见 `store/README.md` 第 14–19 行。

### B-3 技术向动态（面向开发者 / 开源社区，可配仓库截图或测试输出图）

**正文（可直接粘贴）：**

TraceSpace 临摹台开源了（Apache-2.0，https://github.com/Boulea7/tracespace-xr ），记一下它的工程取舍：

1. 原生空间应用：Kotlin 2.1.20 + AGP 8.13.2 + PICO Spatial SDK BOM 6.3.4 的 Spatial Compose；W1 主窗口 1120×820 dp、W2 独立 `WindowContainer` 620×720 dp、`TracePaperStage` 为 Mixed 风格 Stage，两个窗口与 Stage 共用一个 `TraceSessionController`（StateFlow + 纯 Kotlin reducer）。
2. 领域核心零 Android 依赖：几何（三点成框、Möller–Trumbore 三角形覆盖、2 cm–3 m 边限、1 mm 漂移、0.42° 直角容差）、标定状态机五类拒绝、可注入时钟的倒计时 / 宽限计时、JSON 原子存储（tmp→fsync→rename + .bak 轮转 + 损坏隔离）全部 JVM 可测；当前 25 个测试类 185 用例 0 失败。
3. MR 跟踪闭环：PlaneTracking 订阅 + 3.5 s 锚点快照竞争 + 进程级 Mutex、50 ms HMD 头姿循环与新鲜度、索引三角形展开与 8 m 有界头部射线、四段双色开口准星、SpatialView 三面板米制纸面叠加（法线抬 1 mm、scale=frame/0.5 m、旋转保比例）。这部分逐段移植自 MIT 许可的 `pico-space-pro-kit/examples/tracing-table` 冻结快照（上游 commit `564f960`），每个移植文件头注明 Adapted 来源，`THIRD_PARTY_NOTICES.md` 完整登记。
4. 物料流水线也是代码：图标 / 海报 / 详情图由 Pillow 脚本生成，商店界面帧用 Roborazzi + Robolectric 在 JVM 渲染真实 Compose（无需头显和 adb），官方 `vibelab_check.py` 自检 PASS 27 / WARN 1 / FAIL 0。
5. 隐私默认值：不申请 INTERNET、无账号、无分析 SDK；唯一运行时权限 `SPATIAL_DATA` 只用于本机平面与头姿。

欢迎 review、提 issue、补真机测试。已知待办：PICO Space Pro 真机精度与 30 分钟 soak 验收、真机 MR 截图替换合成示意槽位、16 张线稿母版齐备。

**标签**：#Kotlin #JetpackCompose #PICOSpatialSDK #开源项目 #MR开发 #Android

**事实依据**：技术细节全部来自 `/Users/ln/Developer/Personal/tracespace-xr/docs/RUNTIME_WIRING.md` 与 `README.md`；测试 / 构建数字为 2026-12-04 本机实测汇总（README 第 76 行）。

---

## 3. 小红书笔记（2 篇，标题各给候选）

> 配图建议：小红书首图用 `store/square-poster-1024.jpg`（1024×1024 方图）或把 `poster-2560x1440.jpg` / `detail-*.jpg` 裁成 3:4（1080×1440）；图序建议：封面字卡 → `detail-1.jpg`（MR 示意，保留「示意」角标）→ `real-library-zh` 库帧 → `real-calibration-step-zh` 标定帧 → `real-console-adjusted-zh` 调整帧 → 价格对比自制字卡（数据见 §1，标注「2026-12-04 商店公开数据」）。不要使用竞品截图。

### XHS-1 反差对比向（主打「付费三件套 vs 开源免费」）

**标题候选（任选其一，均按 ≤20 字精简；发布前再按小红书标题上限复核）：**

1. PICO 描图三件套 134.7，我开源了
2. 在VR里照着画，为什么我选择开源不收钱
3. 金冉画板 69.9？这台 MR 临摹台开源了

**正文（可直接粘贴）：**

玩 PICO Space Pro 的画画人可能搜过「描图 / 画板 / 墙绘投影」。我查了 2026 年 12 月 4 日的 PICO 中国区商店，同类把参考图贴到真实纸面 / 墙面的应用有三款：

· 金冉画板：买断 69.9 元，2026 年 9 月上架，0 评分
· 墙绘投影：买断 29.9 元，2026 年 11 月上架，0 评分
· 铅笔-学习画画：买断 34.9 元，2026 年 12 月刚上架，包体 1.71 GB，0 评分

三个加起来 134.7 元，而且都还没有公开评价（数据来自商店详情页，价格可能变动，发布前我会再核对）。

于是我把自己在做的 TraceSpace 临摹台直接开源了，Apache-2.0 许可，免费，源码在 GitHub（搜 TraceSpace 临摹台）。

它和这些应用做的是同一件事，但把几个我在意的点做全了：

1. 准：不是随便把图浮在眼前。打印一张 A4 100mm 校准格，或者直接三点标定纸面三个角，图层按真实米制尺寸对齐；纸面移动超过 1mm 会判定失效，提示重新标定。
2. 可调：透明度、大小（25%–200%）、旋转（1° 步进）、五种线稿颜色、边缘提取增强；有锁定键，描的时候不怕误触；还能一键隐藏参考图，只看自己的笔迹。
3. 图从哪来都行：内置 16 张原创线稿（银杏、莲花、锦鲤、新芽这些，都是程序绘制的原创纹样），也支持相册选图、U 盘、系统分享、手机投送到 GazeDrop 目录。
4. 双窗：头显里一个图库主窗 + 一个独立调整控制台，拖滑块两边实时同步，中文 / English 一键切换。
5. 隐私干净：完全离线，连联网权限都不申请，没有账号、没有统计 SDK，图片只复制到应用私有目录。

坦白说进度：代码和 185 个单元测试、release 包都已通过构建，但 PICO Space Pro 真机上的精度实测和长时间稳定性还在验收清单里，目标是 100mm 格子误差不超过 3mm，验完会把报告公开。商店上架也在走 Vibe Lab / 参赛流程（PICO Space Program，中国区 12 月 19 日截止）。

如果你有 PICO Space Pro，欢迎去 GitHub 领源码帮忙测；普通画画爱好者可以先收藏，等上架后直接装。

#PICO #PICOSpacePro #MR绘画 #VR画画 #临摹 #墙绘 #开源软件 #免费App #数字绘画 #空间计算

**事实依据**：竞品价格与评分来自 `docs/research/claude-sweep/pico-store-clones.md` §二表（2026-12-04 抓取）；功能 / 隐私 / 测试来自 TraceSpace `README.md` 与 `docs/PRIVACY.md`；截止日期来自调研文件结论 9。

### XHS-2 场景教程向（主打「学画画 / 墙绘起型」使用场景）

**标题候选：**

1. 用 MR 把线稿投到纸上，新手描图终于不歪了
2. 墙绘起型新玩法：PICO 里三点标定，按真实尺寸投影
3. 画画人的 VR 工具：一张校准格 + 三个角点

**正文（可直接粘贴）：**

分享一个我自己做的 MR 临摹工具 TraceSpace 临摹台（开源免费，GitHub 同名），适合想学素描控形的人、做墙绘 / 手绘起型的人，以及喜欢把线稿放大到真实墙面的手作玩家。

使用就三步：

第一步，选图。打开就是图库，内置 16 张原创线稿，植物 / 传统纹样 / 动物都有；想描自己的图，从相册选（U 盘里的也行），或者用系统分享、手机投送进来。

第二步，对齐。两种方式：怕不准就先在应用的「校准页」把 A4 100mm 校准格渲染出来，分享到手机打印；然后戴上 PICO Space Pro 进入 MR 舞台，用头部的开口准星对准纸面三个角，倒计时 3 秒自动取点。标定过程中如果点到了空中、三点不共面、边距超出 2cm–3m 范围，会直接告诉你哪一步错了，不会将错就错。

第三步，调图开描。半透明图层按真实尺寸贴在纸上：透明度默认 62%，太淡就拉高；大小和旋转可以细调到 1°；线稿可以染成五种墨色之一，或者开「线稿增强」把淡线提出来。描到一半按 H 隐藏参考，检查自己的线条；按 L 锁定所有调整，手柄 / 手势误碰也不怕。

几个我觉得对画画人很重要的设计：标定好的位置会存下来，下次戴上直接恢复，不用每次重新对；纸面被碰动超过 1mm 会提示失效；整个过程离线可用，飞行模式也行，图片不会上传任何地方。

素材说明：笔记里的 MR 效果图是程序合成的示意图（图上有「示意」标），界面截图是应用在 JVM 里渲染的真实界面帧；真机拍摄画面等设备验收后补。

工具是 Apache-2.0 开源的，免费、无广告、无内购。{{发行主体}} 出品，问题反馈走 GitHub Issues：https://github.com/Boulea7/tracespace-xr ；隐私政策：{{隐私政策网址}} ；联系：{{联系邮箱}}。

#画画工具 #素描入门 #墙绘 #手绘起型 #PICO #MR #VR #临摹练习 #开源

**事实依据**：操作流程与参数来自 TraceSpace `README.md`、`docs/RUNTIME_WIRING.md` §3、`store/README.md` 六帧表；合成图标注要求来自 `store/README.md`；占位符规则来自本任务公共规则。

---

## 4. X / Twitter 英文帖（3 条 + 1 条线程版）

> 语气：直接、工程可信、不攻击竞品。每条配 1–4 张图（建议 `poster-2560x1440.jpg`、`detail-2.jpg`、`detail-4.jpg`、`detail-5.jpg`；`detail-1.jpg` 带 Illustration 徽标可发但勿称 device capture）。账号占位 `{{X账号}}`。

### X-1 Launch post（首发主帖）

**Copy:**

Introducing TraceSpace — a free, open-source MR tracing desk for PICO Space Pro.

Pick any image (16 bundled original line arts, or your own from SAF/USB, system share, or GazeDrop). Calibrate it onto real paper or a wall with a printed A4 100 mm grid or a 3-point mark. The semi-transparent layer lands at real metric scale — adjust opacity, scale (25–200%), rotation (1° steps), five ink colors and line-art enhancement, then trace.

Apache-2.0. Fully offline. No account. No INTERNET permission. Your images never leave the headset.

Repo: https://github.com/Boulea7/tracespace-xr

We're submitting to the PICO Space Program. The MR tracking runtime is wired and covered by 185 JVM tests; real-device 100 mm accuracy and 30-min soak checks are the next milestone and we'll publish the results.

#PICO #PICOSpacePro #MR #XR #OpenSource #Drawing

**Source notes:** features/license/privacy from `/Users/ln/Developer/Personal/tracespace-xr/README.md` and `docs/PRIVACY.md`; repo visibility verified via `gh api repos/Boulea7/tracespace-xr` on 2026-12-04 (PUBLIC).

### X-2 Comparison / value post（对比向，可挂商店链接）

**Copy:**

On the PICO Store China region (data captured 2026-12-04 from public store pages), three tracing apps that overlay a reference image on a real plane charge:

- 金冉画板 (Jinran Drawing Board): CNY 69.9, buyout, listed 2026-09-10, 0 ratings
- 墙绘投影 (Wall Mural Projection): CNY 29.9, buyout, listed 2026-11-12, 0 ratings
- 铅笔-学习画画 (Pencil Learn to Draw): CNY 34.9, buyout, listed 2026-12-01, 0 ratings, 1.71 GB

Combined: CNY 134.7 — all brand-new with no public reviews yet.

TraceSpace does the same core job and is free + Apache-2.0: 3-point calibration with a printable 100 mm sheet, metric fitting, anchor save/restore, dual Spatial Compose windows, ZH/EN, offline by design.

Prices change; we'll re-check before any post that quotes them. Store links and the full audit are in our research notes.

https://github.com/Boulea7/tracespace-xr

**Source notes:** `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/pico-store-clones.md` §2 table and §3 candidate 1, with per-app store URLs; figures are store-interface snapshots dated 2026-12-04. Do not attach competitor screenshots or use their artwork.

### X-3 Engineering / open-source post（开发者向）

**Copy:**

TraceSpace is open source (Apache-2.0) — an MR tracing app built with Kotlin 2.1.20 + PICO Spatial SDK 6.3.4 Spatial Compose.

Engineering notes:
- Pure-Kotlin domain core (geometry, 3-point calibration state machine, timing, atomic JSON store) with zero Android dependencies: 25 test classes, 185 JVM cases, 0 failures.
- MR stage ports a MIT-licensed tracing kernel snapshot (PlaneTracking snapshot race, 50 ms HMD loop, indexed-triangle raycast, four-segment reticle, metric paper overlay); every ported file carries an Adapted header and THIRD_PARTY_NOTICES tracks provenance.
- Real Compose UI frames are rendered on JVM with Roborazzi/Robolectric for store assets and screenshot regression — no headset or adb needed.
- Privacy by construction: no INTERNET permission, no accounts, no analytics SDK; only SPATIAL_DATA, used on-device.

Release APK builds green (24.44 MiB, arm64-v8a) and the official Vibe Lab checker reports PASS 27 / WARN 1 / FAIL 0.

PRs, issues and real-device test help welcome: https://github.com/Boulea7/tracespace-xr

**Source notes:** `/Users/ln/Developer/Personal/tracespace-xr/docs/RUNTIME_WIRING.md` §1–§7; README lines 37, 60, 76; `store/README.md` screenshot pipeline section.

### X-4 Thread version（首发线程，6 条）

1/6 We built TraceSpace 临摹台 — a free, open-source MR tracing desk for PICO Space Pro. You pick an image, calibrate it onto real paper or a wall at true metric size, and trace in passthrough. Apache-2.0, offline, no account. Repo: https://github.com/Boulea7/tracespace-xr
2/6 The flow: pick from 16 bundled original line arts or import your own (SAF gallery incl. USB, system share, GazeDrop inbox) → print an A4 100 mm calibration sheet or do a 3-point mark → tune opacity/scale/rotation/ink color/enhancement → lock and trace.
3/6 Calibration is a real state machine: valid hit → fresh pose (300 ms) → same plane → edge limits (2 cm–3 m) → skew/height checks, with bilingual rejection messages. Profiles save anchor basis + marks and restore across sessions; >1 mm surface drift invalidates them.
4/6 Why open source? Public PICO CN store data on 2026-12-04 shows three paid tracing apps at CNY 69.9 / 29.9 / 34.9 (CNY 134.7 total), all 0 ratings at capture. The core interaction is simple; calibration rigor, dual-window UX and privacy are where the work is.
5/6 Honest status: MR runtime is wired and the JVM gate is green (185 tests, release build, official store-material checker PASS 27). Real-device accuracy (target ≤3 mm on a 100 mm grid) and a 30-min soak are pending device time — we'll publish the report. The labelled "Illustration" MR composite in our store assets is procedural, not a headset capture.
6/6 If you have a PICO Space Pro, help with device acceptance; if you draw or do mural work, star the repo and watch for the Vibe Lab / store release. Questions and issues welcome. {{X账号}}

**Source notes:** same as X-1/X-2; the honest-status wording follows README line 38 and `store/README.md` device-milestone checklist.

---

## 5. 30 秒短视频分镜表

**规格建议**：主版 1920×1080（16:9，B 站 / X / YouTube  Shorts 横版或二剪）；同步剪 1080×1920 竖版（小红书 / 抖音 / B 站竖屏），关键字幕居中安全区。总时长 30.0 s，共 8 镜（时间轴首尾相接）。画面素材全部来自 `/Users/ln/Developer/Personal/tracespace-xr/store/` 与 `store/screens/`（真实 JVM Compose 帧）；镜 5 的 MR 合成图必须保留「示意 / Illustration」徽标，真机素材到位后替换该镜并去掉示意标注（替换前不得去标）。BGM 用自有 / CC0 或已授权曲库，音量压在旁白之下；提示音可用仓内 CC0 合成音（见 `ASSET_CREDITS.md`）。

| 镜号 | 时间 | 画面（素材 / 制作） | 屏幕字幕（中文） | 旁白 / 声音 |
| --- | --- | --- | --- | --- |
| 1 | 0.0–3.0 s | 深色背景上三张自制价格卡依次弹入：¥69.9 / ¥29.9 / ¥34.9，底部小字「PICO 中国区商店公开数据 · 2026-12-04 · 均 0 评分」；卡片为自制文字卡，不用竞品截图 | 「在 PICO 里描图，三个 App 要花 134.7 元」 | 旁白：在 PICO 里把图投到纸上描，同类应用三个加起来一百三十四块七。 / 轻鼓点起 |
| 2 | 3.0–6.0 s | `store/icon-1024.jpg` 放大落位 + `poster-2560x1440.jpg` 快速推近；品牌色 Jade `#1B6458` 扫光 | 「TraceSpace 临摹台 · 开源免费 · Apache-2.0」「无账号 · 不联网 · 数据不出头显」 | 旁白：我们把它做成了开源免费的 TraceSpace 临摹台。 / 品牌音（CC0 提示音风格） |
| 3 | 6.0–11.0 s | `store/screens/real-library-zh.png`（2240×1640 真实库帧）缓慢推近网格，高亮银杏等原创线稿；侧边弹出三个入口小标：内置 16 张原创线稿 / 相册·U 盘 / 分享·GazeDrop | 「第一步 选图：16 张原创线稿，或导入你自己的图」 | 旁白：先选图，十六张原创线稿内置，自己的照片、U 盘里的图也能导。 / 界面点击音 |
| 4 | 11.0–17.0 s | 左：校准页 A4 100 mm 格（可用 `CalibrationScreen` 真实帧或 `real-calibration-step-zh.png` 局部）；右：`real-calibration-step-zh.png` 三点标定 HUD（角点 1/3、开口准星），角点依次点亮 1→2→3 | 「第二步 三点标定：打印 100 mm 校准格，对准纸面三个角」「真实米制尺寸 · 错位会被拒绝」 | 旁白：打印一张一百毫米校准格，或者直接对准纸面三个角，三点标定，图层就是真实尺寸。 / 取点确认音 ×3 |
| 5 | 17.0–23.0 s | `store/detail-1.jpg`（MR 合成示意，**保留常驻「示意」徽标**）：半透明银杏线稿投在纸面，一支笔沿线条描过（后期加描边动画）；可叠 `detail-mr-tracing.jpg` 母版 | 「第三步 照着描：半透明投影，描完就是你的线稿」 | 旁白：半透明图层贴在纸上，照着描就行。 / 纸笔沙沙声（自有音效或授权素材） |
| 6 | 23.0–26.5 s | `store/screens/real-console-adjusted-zh.png` 与 `real-console-ink-zh.png` 快切：透明度 72% / 大小 115% / 旋转 -12° 读数、五色板朱红选中、增强强度 64%、锁定琥珀横幅 | 「透明度 · 大小 · 旋转 · 五色线稿 · 边缘增强 · 锁定防误触」 | 旁白：透明度、大小、旋转、线稿颜色和边缘增强都能实时调，还能锁定防误触。 / 滑块音 |
| 7 | 26.5–28.5 s | 双窗同框示意（W1 库帧 + W2 控制台帧并排，可用 `make_detail_series.py` 同款玻璃框）；角落中英切换「中 ⇄ EN」 | 「双窗实时同步 · 中英双语 · 锚点保存下次恢复」 | 旁白：双窗同步、中英双语，标定位置下次还在。 |
| 8 | 28.5–30.0 s | 收尾卡：图标 + 仓库地址 `github.com/Boulea7/tracespace-xr` + 「Apache-2.0 开源免费」+ 「PICO Space Program 参赛作品」；底部 `{{发行主体}}` / `{{联系邮箱}}` 占位行 | 「开源免费，仓库见评论区 / 简介」「欢迎真机验收与贡献」 | 旁白：开源免费，地址在简介，有 Space Pro 的朋友欢迎一起测。 / 收尾音 |

**完整旁白稿（约 110 字，语速适中约 28–30 s）：**

> 在 PICO 里把参考图投到真实纸面描图，商店里三个同类应用合计要 134.7 元，而且都是零评分新应用。我们做了 TraceSpace 临摹台，Apache-2.0 开源免费：选一张内置原创线稿或自己的图，用 A4 校准格加三点标定把图层对齐到真实尺寸，再调透明度、旋转和线稿颜色，照着描。全程离线、无账号。仓库地址在简介，欢迎 Star 和真机验收。

**字幕与制作备注**

- 镜 1 价格卡必须带「数据日期 2026-12-04、来源 PICO 商店公开页面」小字；发布前若复核价格有变化，同步改卡与旁白数字。
- 镜 5 在真机素材完成前只使用带「示意」徽标的合成图；任何剪辑不得裁切徽标、不得在文案中称其为真机画面（红线见 §0）。
- 所有界面帧为真实 Compose JVM 渲染（`store/screens/real-*.png`，2240×1640 / 1240×1440），放大裁切时注意不要拉伸；竖版二剪优先取画面中部安全区。
- 片尾与简介中的仓库链接使用已核实公开的 `https://github.com/Boulea7/tracespace-xr`；商店链接待上架后替换 `{{PICO商店链接}}`。
- 分镜事实依据：流程与参数来自 TraceSpace `README.md`、`store/README.md`；价格来自 `docs/research/claude-sweep/pico-store-clones.md`。

---

## 6. 封面文案（按平台）

> 视觉资产：主视觉用 `store/poster-2560x1440.jpg`（2560×1440，已含真实库帧与卖点 chip）或 `store/square-poster-1024.jpg`（1024×1024，含图标与「临摹台」标题）；图标 `store/icon-1024.jpg`；品牌色 Jade `#1B6458` + 暖纸 `#FCFAF5/#F7F4EC`。封面字建议用仓内捆绑的 Noto Sans SC（SIL OFL 1.1，`/Users/ln/Developer/Personal/tracespace-xr/tools/fonts/NotoSansSC-VF.ttf`），英文可用同族字重。封面不得出现竞品名称 / 截图 / 商标，不得把「示意」合成图裁成无标注。

**6.1 视频封面（16:9，B 站 / X / YouTube）**

- 主选封面大字（两行，≤14 字 / 行）：
  - 主标题：`PICO 里照着画`
  - 副标题：`开源免费的 MR 临摹台 TraceSpace`
  - 角标 chip：`Apache-2.0 开源` ｜ `三点标定 · 真实尺寸`
- 备选 A（对比钩子）：主字 `描图三件套 134.7 元`，副字 `这个开源免费`，角标 `数据：PICO 商店 2026-12-04`。
- 备选 B（功能钩子）：主字 `把线稿投到纸上描`，副字 `三点标定 · 1:1 米制对齐 · 离线`。
- B 站视频标题建议：`【开源】我给 PICO Space Pro 做了个免费 MR 临摹台：三点标定，把线稿按真实尺寸投到纸上`（标题含「开源」「PICO」「MR 临摹」关键词；若真机素材未出，标题与简介不写「真机实测」）。

**6.2 小红书封面（3:4，1080×1440）**

- 封面大字候选（每行 ≤10 字，字号占宽 80%）：
  1. `PICO 描图` / `开源免费！`（配方海报或图标 + 价格对比小卡）
  2. `线稿投到纸上` / `三点标定不歪`（配 `detail-1.jpg` 裁切，保留「示意」角标）
  3. `画画人的 MR 工具` / `16 张线稿 + 自己的图`
- 封面角标统一：`Apache-2.0`、`离线无账号`；底部小字 `TraceSpace 临摹台 · GitHub 开源`。

**6.3 B 站动态配图 / 专栏头图**：直接用 `poster-2560x1440.jpg`（宽幅海报本身即为 Vibe Lab 必填横图，标题「临摹台」+ 英文 TraceSpace + 副标「离线 MR 空间临摹 / 墙绘起型投影台：选图、三点标定，把线稿按真实尺寸对齐到纸面或墙面，照着描。」+ 流程 caption「选图 → 校准格 → 三点标定 → 描图」）。来源：`store/README.md` 第 164–179 行再生命令与文案。

**6.4 X 图卡（16:9 或 1:1）**：首图用 `poster-2560x1440.jpg`；对比帖可自制一张三行价格卡（`CNY 69.9 / 29.9 / 34.9 — 0 ratings each, 2026-12-04`）+ 一行 `TraceSpace: Free · Apache-2.0`，卡面底部标注 `Source: PICO Store CN public pages`。

**6.5 片尾 / 简介固定信息块**

```
TraceSpace 临摹台 TraceSpace — 离线 MR 空间临摹 / 墙绘起型投影台
开源仓库（Apache-2.0）：https://github.com/Boulea7/tracespace-xr
发行主体：{{发行主体}}｜联系：{{联系邮箱}}（GitHub Issues 优先）
隐私政策：{{隐私政策网址}}
平台账号：B 站 {{B站账号}} / 小红书 {{小红书账号}} / X {{X账号}}
PICO 商店 / Vibe Lab 链接：{{PICO商店链接}}（上架后替换）
```

---

## 7. 发布节奏与核对清单

**建议节奏（围绕 2026-12-19 09:00 UTC+8 中国区大赛截止；日期来源见 §0）**

1. D0（本包成稿日）：先发 B-1 开源发布动态 + X-1 首发帖 + 小红书 XHS-1 对比向笔记，三端同图不同文案；评论区置顶仓库链接与「真机验收招募」。
2. D+1–2：发布 30 秒视频（§5），B 站配 B-2 流程动态、小红书配 XHS-2 教程笔记、X 发 X-4 线程版。
3. D+3–5：B-3 技术向动态 + X-3 工程帖，面向开发者社区（GitHub README、Issue 模板、相关开源社区），引导代码审查与真机测试。
4. 真机验收轮完成后：补拍 PICO Space Pro 2560×1440 真机 MR 帧，替换 `detail-1` 合成槽位（合成图保留台账与「示意」标注历史），再发一条「真机精度报告」动态 / 帖；在此之前所有物料维持「示意」标注口径。
5. Vibe Lab / 商店提交后：把 `{{PICO商店链接}}` 替换为正式链接，补发上架动态；竞品价格在每条对比内容发布当日复核。

**发布前逐项核对**

- [ ] 替换全部 `{{...}}` 占位符；确认 `{{隐私政策网址}}` 可公开访问（候选 GitHub `PRIVACY.md` 链接已核实存在）。
- [ ] 仓库公开可访问、LICENSE 与 README 许可表述一致；发布文案中的 commit / 版本号与冻结 SHA 一致（如需在帖中写 SHA，先 `git -C /Users/ln/Developer/Personal/tracespace-xr rev-parse HEAD`）。
- [ ] 重跑 TraceSpace 侧 `./gradlew --offline testDebugUnitTest assembleRelease` 与 `python3 -I tools/vibelab_check.py`，以最新 APK 体积和 PASS/WARN/FAIL 替换 B-3（§2）、X-3（§4）、X-4（§4）中的 `24.44 MiB`、`PASS 27 / WARN 1` 口径（核对代理 2026-12-04 复跑现状为 24.29 MiB、PASS 26 · WARN 1（APK 时效）· FAIL 0）；重跑前这些数字在帖中按「待核」处理。
- [ ] 竞品价格 / 评分按 §1 三个商店 URL 当日复核；若有变动，同步修改 §1 表格、B-1、X-2、X-4、镜 1 与封面备选 A。
- [ ] 所有 MR 合成图保留「示意 / Illustration」徽标；未使用任何竞品截图、第三方游戏 / 影视 IP 名称、角色或美术；BGM / 字体许可已确认（Noto Sans SC OFL；提示音 CC0 见 `ASSET_CREDITS.md`）。
- [ ] 文案不含姓名、手机号、住址、邮箱（占位符除外）、IP、设备序列号、令牌、公司内部信息或内部群名 / 人名；不提及任何公司材料。
- [ ] 不出现「已上架商店」「真机精度达标」「30 分钟 soak 通过」等未证实表述；`app.id` 仍为 null 时 CTA 只走 GitHub。
- [ ] 各平台字数 / 标签按平台规则微调；小红书首图 3:4 裁切无关键信息丢失；视频字幕在竖版安全区内。

---

## 8. 来源清单

**本机项目文件（TraceSpace 应用仓 `/Users/ln/Developer/Personal/tracespace-xr/`）**

- `README.md`（产品定位、功能清单、进度、测试与构建数字、隐私与许可；2026-12-04 版本）
- `docs/RUNTIME_WIRING.md`（MR Stage 接线方案、六段映射、降级路径、验证分层与真机验收项）
- `docs/PRIVACY.md`（双语隐私政策，最后更新 2026-12-04）
- `store/README.md`（物料规格、六张真实 Compose 帧清单、合成图「示意」口径、设备里程碑）
- `vibelab.yaml`（商店描述、标签、参赛前缀、`app.id: null`、repo_url、contact_email 留空说明）
- `ASSET_CREDITS.md`、`THIRD_PARTY_NOTICES.md`、根 `LICENSE`（Apache-2.0 与第三方 MIT / OFL / CC0 台账）

**看板仓调研文件**

- `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/pico-store-clones.md`（2026-12-04 抓取：PICO 中国区付费应用全景、三款描图应用价格 / 评分 / 商店链接、开源范式、退款政策、赛事截止、来源表与待验证清单）

**公开网页 / 接口（调研文件已取证，本包成稿日另复核仓库状态）**

- TraceSpace 公开仓库：https://github.com/Boulea7/tracespace-xr （2026-12-04 经 `gh api` 核实 visibility=PUBLIC、HEAD `c9bacca`、含 `PRIVACY.md`）
- 金冉画板：https://store.picoxr.com/cn/detail/1/7675608038585221166
- 墙绘投影：https://store.picoxr.com/cn/detail/1/7704997488868081706
- 铅笔-学习画画：https://store.picoxr.com/cn/detail/1/7683944882641092661
- PICO 商店退款政策（调研来源表）：https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/pico_store/e4f6c8d2-0415-47a7-8a7f-1e95015e7185_zh.html
- PICO Spatial SDK 空间网格文档：https://developer-cn.picoxr.com/document/spatial-sdk/spatial-mesh/

**待核事项汇总**：三款竞品发布当日价格 / 版本 / 评分；TraceSpace 真机精度与 soak 结果；Vibe Lab / PICO 商店上架状态与正式链接；`{{发行主体}}`、`{{联系邮箱}}`、各平台账号；PICO 分成比例（调研文件标注未取到公开正文，与本内容包无关，不在帖中引用）。
