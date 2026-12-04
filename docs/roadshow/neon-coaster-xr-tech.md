# 霓虹过山车 Neon Coaster XR — 决赛 3 分钟路演套件（技术与生态线）

> 用途：PICO Space Program 决赛路演（3 分钟、现场真机演示）。叙事主线按任务指定为
> **「技术与生态驱动：PICO Space Pro 独有能力 + 开源生态」**：不堆功能清单，而是用
> 一条 143 米俯冲的真实物理轨道，把「平台契约、工程深度、内容完成度、开源可复现」
> 串成一条评委能跟着画面验证的论证链。
>
> 事实基准（全部可核对，核对日期 2026-12-05）：
> - 作品仓库（公开）：<https://github.com/Boulea7/neon-coaster-xr>，代码 MIT；
>   潮汐邮路海岸岩面为 Poly Haven 扫描素材（CC0），署名随包 `game/public/assets/coaster-world/CREDITS.md`。
> - 本套件写作时实读的集成 worktree：`/Users/ln/Developer/Personal/_wt/neoncoaster/integrate`
>   （主检出 `/Users/ln/Developer/Personal/neon-coaster-xr` 的 worktree），HEAD
>   `629cef2aebea0922eca006c1d22c4e2c8b760f11`（`chore(android): refresh committed offline web bundle for Rainline rename`），工作树干净。
> - 该仓**没有**顶层 `docs/ROADSHOW.md` 或 `docs/SPEC.md`；等价权威来源为：
>   `README.md`（中英双语文档与部署手册）、`docs/CONTEST_SUBMISSION_KIT.md`（含
>   02:35 真机镜头单与评分对齐表）、`docs/iterate/PR_DESCRIPTION.zh-en.md`（A–E 五区
>   合流记录与「已知限制 / 真机待验」）、`docs/iterate/shots/README.md`（19 张集成
>   截图与 9 套视觉基线台账）、`docs/iterate/contracts/`（16 份分区契约）、
>   `android/vibelab.yaml`（Vibe Lab 提交契约）。
> - 2026-12-05 03:16 在集成树实跑 `cd game && npx vitest run`：**20 个测试文件、
>   200 个用例全部通过**；测试 stdout 实测路线数据：雨线城 1162.6 m / 落差 143.4 m /
>   圈速 59.9 s / 车速 31–137 km/h / Full VR drawCalls=149、InstancedMesh=13；
>   魔导城堡 1066.2 m / 圈速 58.7 s / 30–121 km/h / drawCalls=126、InstancedMesh=17。
> - 目标设备：PICO Space Pro（2026-12-02 发布，骁龙至尊空间计算处理器 / Adreno 840，
>   PICO OS 6，Android 16）；APK 包名 `dev.neoncoaster.xr`，入口
>   `dev.neoncoaster.xr/.MainActivity`，应用内回环服务 `http://127.0.0.1:18477/`。
> - 合规红线：全文与 deck 不出现任何第三方作品专有名称（虚构作品、影视、游戏角色、
>   地名与旧品牌字面量，含改名前旧路线 id）；不把无头 Chromium / SwiftShader 渲染帧
>   称为 PICO 真机截图；不把 72–90 FPS 设计目标说成已测帧率；不声称眼动追踪 / 裸手
>   捏合已实现（代码能力表中二者恒为 false，属 T31 实验项）；不编造真机 30 分钟
>   soak 数据。
>
> 路径约定：下文 `$NC` = `/Users/ln/Developer/Personal/_wt/neoncoaster/integrate`；
> `$KIT` = `/Users/ln/Developer/Personal/pico-space-pro-kit-claude`（本套件所在仓，
> 工作树 `pico-space-pro-kit-claude`）。幻灯片配图优先使用已归集到
> `$KIT/docs/roadshow/assets/neon-coaster/` 的 30 个图片文件（11 张主图 + `shots/` 19 张
> 集成截图），同时给出 `$NC` 原始路径供溯源。

---

## 0. 叙事策略：为什么这条线能拿分

评分权重：创新 25 / 视觉 15 / 交互 15 / 功能 25 / 完成度 10 / 路演 10。
路演最大的风险是把 3 分钟讲成「三条路线宣传片 + 功能念表」。技术与生态线把 180 秒
组织成一条**可被画面当场验证的论证链**：

1. **平台独有性（打创新 25 + 交互 15）**：Neon Coaster XR 不是「把 Three.js 网页
   塞进一个 APK」的粗糙壳——它在 PICO OS 6 上有具体的平台契约：Manifest 声明单一
   Planar 空间窗容器 `NeonCoasterStage`（`style=1`、默认 1360×820 dp、
   `worldscaletype=1`、`materialbackground=1`、`pico.spatial.use_experimental_api=1`）；
   PXRC-Package-R1001 三层 1024×1024 视差图标 + SDF 掩码六资源；arm64-v8a 与
   Android 16 的 16 KB ELF 页对齐（`zipalign -c -P 16 4`，CI 校验）；沉浸 VR /
   透视 MR 走 PICO 浏览器的 WebXR `immersive-vr` / `immersive-ar` 会话，APK 内
   `HostJsBridge` + `NeonDeepLink` 把路线、模式、语言一次交接（Kotlin 侧 9 个
   JVM 测试）；手柄经 WebXR Gamepad `hapticActuators` 输出七类触觉模式；MR 座舱
   自动隐藏天空盒 / 地面 / 远雾，让原创车厢与轨道漂浮在真实透视画面中。
2. **技术深度与架构可信度（打功能 25 + 完成度 10）**：车速不是预设动画，而是
   720 点闭合 Catmull-Rom 样条查找表上的能量守恒解
   `v = clamp(√(v₀² + 2gΔh), v_min, v_max)`，配闭合平行输运标架与
   `arctan(v²k/g)` 高斯平滑侧倾，实时输出 km/h 与 G 值并限幅在 VR 舒适区间；
   200 个 Vitest 用例锁物理、模式、i18n、音频、输入、存档迁移；9 套无头视觉基线
   （CDP 状态断言合计 200+ 条）锁布局与回归；CI 三个作业跑 typecheck / test /
   build / Gradle 测试 lint APK / 16 KB / R1001 / Vibe Lab 契约。
3. **内容与视觉的完成度（打视觉 15 + 功能 25）**：三条路线是三套完整玩法闭环——
   雨线城 1163 m 霓虹都市射击（失控无人机、加速门、Breach 子弹时间、×8 连击）、
   魔导城堡 1066 m 月夜施法（漂浮金蜡烛大厅、暗影幽灵、星辉加速环、Blender 原创
   墨绿车厢）、潮汐邮路 598 m 海岸集邮（三枚邮戳、明信片集齐 +600、码头投递、
   奶泡邮差与原创奶蛙彩蛋）；外加 4 模式、本地排行榜、9 枚双语称号、1920×1080
   拍照模式、1600×1000 明信片导出与系统分享、三页 XR 空间面板、中英双语、
   forced-colors 高对比与 320 px 极窄屏回归。音频零 MP3，WebAudio 实时合成两条
   风格化配乐与全部音效。
4. **开源生态（打创新 25 + 路演 10，并回应可持续性质疑）**：MIT 仓库公开全部
   代码、测试、CI、视觉基线与素材台账；随仓发布 `skills/neon-coaster/SKILL.md`
   Agent Skill（Claude Code / Codex / Antigravity 可一键构建、安装、验证）；
   `android/tools/check-vibelab.mjs` 把赛事提交契约做成可跑检查器；作品属于同一
   作者 Boulea7 的十余个原创 PICO 空间应用矩阵，并复用 `pico-space-pro-kit` 的
   CLI / MCP / `spatial-cast` 投屏 / `spatial-lint` 规则底座。
5. **诚实边界本身是路演分**：主动说明「72–90 FPS 是设计目标、头显持续帧率与
   30 分钟 soak 待 T07 真机验收」「眼动 / 捏合未实现，实际输入是双手柄 + 中心
   凝视兜底 + 鼠标 / 触屏 / 键盘」「集成截图是无头渲染基线，不是真机照片」，
   并用第 3 节三级兜底保证现场永不冷场。评委对独立团队的信任，来自这种口径一致。

现场角色建议：**演讲者**（佩戴 Space Pro 或手持头显、操作键盘 / 手柄、口播）+
**场控**（Mac 上切换 8 页 deck 与投屏信号、维护 scrcpy / spatial-cast 链路、
必要时切彩排视频与离线帧包）。单人作战时，赛前把 deck 设为手动翻页，所有兜底
物料放在一个离线目录，键盘操作提前编排成肌肉记忆；本脚本的主路径以**窗口模式 +
键盘**为确定性锚点，沉浸 VR / MR 作为已彩排的高光段，任何一环失败都有 10 秒
切换动作。

---

## 1. 逐秒脚本（0:00–3:00，讲稿 + 同步画面/操作）

### 1.1 大屏信号约定

- **`[S]` 幻灯片**：第 2 节的 8 页 deck（16:9，建议 2560×1440 导出；配图取
  `$KIT/docs/roadshow/assets/neon-coaster/`）。
- **`[C-W]` 真机投屏 · APK 窗口主路径**：Space Pro 上 `dev.neoncoaster.xr`
  的 PICO 空间窗（`NeonCoasterStage`，1360×820 dp）实时画面，经 USB ADB +
  scrcpy 或 `spatial-cast` 上大屏（链路见 §3.1）。窗口模式接收蓝牙键盘与手柄
  射线指针，是全脚本的确定性 backbone。
- **`[C-XR]` 真机投屏 · WebXR 沉浸高光**：PICO 浏览器内 `immersive-vr` /
  `immersive-ar` 会话的头显画面（双手柄操作）。仅在 T-1 彩排已验证交接与投屏
  时作为 live 段；否则该段直接用 `[F-B]` 彩排真机视频补位。
- **`[F]` 离线真实帧**：`assets/neon-coaster/` 内三张已核验申报 JPG（其中
  `neon-2` 为 Space Pro 窗口实游捕获，`neon-1` / `neon-3` 为正式版桌面 WebGL
  实游）与 `shots/` 19 张无头渲染基线（口播必须称「集成测试渲染帧」，不得称
  真机截图）。
- **`[F-B]` 彩排真机视频**：T-1 用 scrcpy / OBS 在**同一台 Space Pro** 上录制的
  3 分钟完整走查（含 MR 段）与 60 秒精华版，是 Tier B 兜底。
- **`[T]` 终端证据**：Mac 上预存的 Vitest 200/200 与 CI / 台账输出截图
  `assets/neon-coaster/evidence-test.png`，Q&A 或 Slide 7 可插 3–5 秒。

### 1.2 时间码脚本表（总时长 180 秒；讲稿合计约 800 字，按 4.5–5 字/秒 +
操作留白校准；数字、英文 id 与路径放慢，射击 / 交接段允许无台词）

| 时间码 | 时长 | 同步画面 / 操作（秒级 cue） | 逐字讲稿（提词用） | 技术/生态锚点（备查，不念） |
| --- | --- | --- | --- | --- |
| 0:00–0:12 | 12s | `[S]` 场控切 Slide 1（`neon-1-rainline-city-1280x720.jpg` 全屏铺底 + 标题压字）。演讲者戴机站定，蓝牙键盘在手边；头显内 APK 已停在站台、雨线城卡为选中态（T-30 预置）；场控确认大屏信号、音量与投屏链路。 | （0:02 开口）「各位评委好，我们是 Boulea7 团队。Neon Coaster XR 霓虹过山车，为 PICO Space Pro 打造：三条路线，窗口、沉浸 VR、透视 MR 三种模式，完全离线、MIT 开源。」 | 包名 `dev.neoncoaster.xr`；HEAD `629cef2`；MIT；Slide 1 图 `assets/neon-coaster/neon-1-rainline-city-1280x720.jpg` |
| 0:12–0:26 | 14s | 场控切 `[C-W]`：大屏出现头显空间窗内站台，三张路线卡（缩略图为 `route-card-*.webp` 实机渲染帧）。演讲者用手柄射线依次扫过三张卡（或键盘 `1/2/3` 切换选中），最后停在雨线城；射线点「开始乘坐」（或 Tab/回车 + 鼠标点击）。画面进入链条爬升，车头仪表出现时速。 | 「打开应用先到站台。三条闭合轨道：雨线城一千一百六十三米、一百四十三米垂直俯冲；魔导城堡一千零六十六米；潮汐邮路五百九十八米。三条路线，三套玩法——射击、施法、集邮。」 | 路线实测长度来自 `worlds.test.ts` stdout；站台同态帧 `shots/01-station-rainline-zh-1280x720.png`；键位 `1/2/3` 见 `main.ts` 键路由 |
| 0:26–0:50 | 24s | `[C-W]` 保持：链条到顶 → 143 m 俯冲，HUD 时速冲至约 137 km/h、G 值跳动、舒适暗角开始收窄。0:32 鼠标 / 手柄射线瞄准红色巡逻无人机，左键 / 扳机 / `Space` 开火，命中爆点与连击数；0:40 穿过青色 Signal Boost 加速门（画面拉速、触觉长震）；0:45 按 `B` / 握持键触发 Breach 子弹时间（画面变慢、音频低通），再击一架无人机，连击叠高。 | 「先看雨线城。车速不是动画脚本：七百二十点样条查找表按能量守恒，用高差实时算速度，平行输运标架算侧倾，仪表上的时速和 G 值是真的。一百四十三米俯冲，时速最高一百三十七。瞄准无人机开火，穿加速门，按 B 进入子弹时间——连击最高八倍。高速时周边暗角自动收窄，这是防晕系统。」 | `splinePhysics.ts`；`splinePhysics.test.ts` 5 例；`physicsAndModes.test.ts` 20 例；`comfortVignette.ts` + `xrComfort.test.ts` 9 例；HUD 帧 `shots/18-ride-hud-breach-zh-390.png`；触觉七模式 `xrInput.ts HAPTIC_PATTERNS` |
| 0:50–1:08 | 18s | 0:50 按 `P` 暂停（暂停主页三大按钮：继续乘坐 / 重新开始 / 返回站台）；0:52 场控切 `[S]` Slide 2（三路线矩阵，三张 hero 图）。演讲者面向评委，头显画面停在暂停面板作背景。 | 「三条路线共用一个引擎、三套世界插件。雨线城是十三个实例化网格批次加自定义 GLSL 窗格和霓虹雨；城堡是十七批实例化哥特尖塔与数百根火焰 shader 金蜡烛，车厢在 Blender 原创建模；潮汐邮路用 CC0 扫描岩面，玩法是给三枚邮戳盖章、集齐明信片奖六百分，再把邮袋投进码头网兜。」 | 批次 / drawCall 为 `worlds.test.ts` 预算断言实测（13/149、17/126）；Slide 2 图 `neon-1/2/3` + `route-card-*`；素材台账 `game/public/assets/coaster-world/CREDITS.md` |
| 1:08–1:28 | 20s | 场控切回 `[C-W]`：射线 / 点击「返回站台」→ 选魔导城堡卡（或按 `2`）→「开始乘坐」。月夜拱桥与漂浮金蜡烛大厅出现；1:20 起移动鼠标 / 射线对准暗影幽灵与金色星辉环，`Space` / 扳机释放金色法术弹，命中驱散、星环点亮。 | 「换一条线只要暂停、回站、选卡。魔导城堡星夜快线：月光、哥特拱桥、几百根漂浮的金蜡烛。我挥动魔杖释放星光弹，驱散暗影幽灵、点亮加速星环。注意声音——整条配乐和音效都是 WebAudio 实时合成的，没有一个 MP3，断网也永远响。」 | `arcaneCastle.ts`；`audioEngine.ts` / `musicComposer.ts` / `spatialAudio.ts`（HRTF 点源，12 测试）；城堡实游帧 `neon-2-arcane-castle-1280x772.jpg` |
| 1:28–1:46 | 18s | 1:28 按 `P` 暂停在蜡烛大厅；场控切 `[S]` Slide 3（动力学与舒适，公式 + 实测数字 + 暗角 / 模式车速）。演讲者可举起 Mac 上终端或指 Slide 数字。 | 「这是技术线的核心：物理内核有二十五个测试锁死能量、G 值边界和圈速；舒适是一套组合——绑定双目的动态暗角、G 值限幅、四种模式车速分级：观光零点八二倍关掉战斗，MR 座舱零点九六倍。晕动因人而异，所以每个舒适选项都能关。」 | `v = clamp(√(v₀²+2gΔh)…)`；模式倍率 1.0/1.22/0.82/0.96（`challengeModes.ts`）；测试总数 200/20 文件 |
| 1:46–2:08 | 22s | **MR 高光段（live 或 Tier B）**：`[C-W]` 暂停面板 →「返回站台」→ 站台显示方式选「透视 MR」→ 出现「准备进入透视 MR」确认卡（`shots/06` 同态）→ 点「进入透视 MR」；APK 经桥接转交 PICO 浏览器，浏览器页出现同一确认卡（`shots/15` 英文同态）→ 点「进入透视 MR」授权 `immersive-ar`。大屏切 `[C-XR]`：天空盒 / 湖面 / 远雾淡出，墨绿车厢、双轨、金蜡烛与目标漂浮在真实房间透视画面中；演讲者轻微转头展示透视。**若 10 秒内交接未完成，场控立即切 `[F-B]` 彩排 MR 视频并继续口播，演讲者不台上调试。** | 「现在是 PICO Space Pro 独有的时刻：透视 MR 座舱。系统请求 immersive-ar 会话后，游戏自动隐藏天空盒和远景雾，只把车厢、轨道、蜡烛和目标留在你的真实房间里——它不是录屏，是 WebXR 实时透视合成。这个交接由安卓壳一次点击转给 PICO 浏览器，路线、模式、语言全部带过去。」 | Manifest 空间窗元数据；`MainActivity.HostJsBridge.openPicoBrowserWithSettings`；`NeonDeepLink.kt`（9 JVM 测试）；`launchParams.ts`（9 测试）；MR 切换逻辑在 `gameEngine`（worlds 测试断言 MR passthrough toggling）；交接帧 `shots/06-launch-confirm-mr-zh-390x844.png`、`shots/15-launch-confirm-en-vr.png` |
| 2:08–2:20 | 12s | 场控切 `[S]` Slide 4（渲染与音频工程）；演讲者退出 XR 会话（头显系统键 / 「退出沉浸」），回到窗口或直接面向评委。 | 「渲染上，城市与城堡全部程序化：实例化合批、自定义 GLSL 窗格与火焰、全息巨幕、霓虹雨；音频是多声部实时合成，子弹时间自动加低通、变慢。整条游戏零外部媒体依赖，这也是它能塞进离线 APK 的原因。」 | 依赖仅 `three@0.174`；`game/package.json`；CI `npm run typecheck/test/build`；`spatialAudio.test.ts` 12 例 |
| 2:20–2:32 | 12s | `[S]` Slide 5（PICO 独有能力与交付契约：空间窗 / 16 KB / R1001 / WebXR 交接 / 触觉 / Vibe Lab）。场控可在 2:26 切 2 秒 `[T]` 图标校验或 CI 截图再回 Slide。 | 「交付形态是严格对齐 PICO OS 6 的：单个 1360×820 dp 平面空间窗；arm64-v8a、Android 16 的 16 KB 页对齐过 zipalign；R1001 三层 1024 空间图标；七类手柄触觉；Vibe Lab 清单用官方契约做本地预检。APK 内置回环服务器，飞行模式也能完整玩。」 | `AndroidManifest.xml`；`android/app/build.gradle.kts`；`res/drawable/icon_3d_{layer,sdf}_0..2.png`；`android/vibelab.yaml` + `android/tools/check-vibelab.mjs`；CI android 作业 |
| 2:32–2:42 | 10s | `[S]` Slide 6（多通道交互与无障碍：手柄 / 中心凝视 / 键鼠；HUD 与空间面板；双语；高对比 / 320 px）。 | 「交互有三条等价通道：双手柄射线扳机加握持慢动作，没有手柄时中心凝视兜底，桌面鼠标触屏键盘全流程可演。中英双语、高对比和极窄屏都有基线回归。」 | 能力事实表 `IMPLEMENTED_XR_INPUT_CAPABILITIES`（捏合 / 眼动恒 false，T31 不虚标）；`xrInput.test.ts` 6 例 + 文案守卫；`shots/07–11` 空间面板、`shots/16/17/19` 无障碍基线 |
| 2:42–2:52 | 10s | `[S]` Slide 7（完成度证据：200 测试 / 20 文件、9 套视觉基线、CI 三作业、APK 契约、许可台账；诚实边界一行）。 | 「完成度靠流水线说话：今天我刚实跑，二十个测试文件、两百个用例全绿；九套无头视觉基线、两百多条 CDP 断言；CI 覆盖网页与安卓两条线。真机帧率和三十分钟浸泡协议已备好，由我在设备上执行归档——我们不把设计目标说成实测。」 | 本套件写作时实跑输出（200 passed）；`docs/iterate/shots/README.md` 台账；`.github/workflows/ci.yml`；证据图 `assets/neon-coaster/evidence-test.png`（赛前生成，命令 §3.7） |
| 2:52–3:00 | 8s | `[S]` Slide 8（开源生态 + 仓库地址 + 二维码 + 「谢谢评委」）定格；演讲者站直、点头；场控保持画面不切。 | 「项目以 MIT 开源，仓库、测试、CI、Agent Skill 和素材台账全部公开，也属于我们十余个原创空间应用的开源矩阵。Neon Coaster XR——三条轨道，一个开放的空间生态。谢谢评委！」 | 二维码赛前生成 `assets/neon-coaster/repo-qr.png`（编码仓库 URL）；`skills/neon-coaster/SKILL.md`；矩阵见 `$KIT/docs/PUBLISHED_REPOS.md` |

### 1.3 提词连读版（打印成 A5 手卡，按时间码标记；括号内为动作提示）

> **0:02** 各位评委好，我们是 Boulea7 团队。Neon Coaster XR 霓虹过山车，为 PICO Space Pro 打造：三条路线，窗口、沉浸 VR、透视 MR 三种模式，完全离线、MIT 开源。
>
> **0:12**（切投屏，站台三卡，射线扫卡，点开始乘坐）打开应用先到站台。三条闭合轨道：雨线城一千一百六十三米、一百四十三米垂直俯冲；魔导城堡一千零六十六米；潮汐邮路五百九十八米。三条路线，三套玩法——射击、施法、集邮。
>
> **0:26**（俯冲；开火无人机；穿加速门；B 慢动作再开火）先看雨线城。车速不是动画脚本：七百二十点样条查找表按能量守恒，用高差实时算速度，平行输运标架算侧倾，仪表上的时速和 G 值是真的。一百四十三米俯冲，时速最高一百三十七。瞄准无人机开火，穿加速门，按 B 进入子弹时间——连击最高八倍。高速时周边暗角自动收窄，这是防晕系统。
>
> **0:50**（P 暂停；切 Slide 2）三条路线共用一个引擎、三套世界插件。雨线城是十三个实例化网格批次加自定义 GLSL 窗格和霓虹雨；城堡是十七批实例化哥特尖塔与数百根火焰 shader 金蜡烛，车厢在 Blender 原创建模；潮汐邮路用 CC0 扫描岩面，玩法是给三枚邮戳盖章、集齐明信片奖六百分，再把邮袋投进码头网兜。
>
> **1:08**（回站选城堡发车；蜡烛大厅；Space 施法）换一条线只要暂停、回站、选卡。魔导城堡星夜快线：月光、哥特拱桥、几百根漂浮的金蜡烛。我挥动魔杖释放星光弹，驱散暗影幽灵、点亮加速星环。注意声音——整条配乐和音效都是 WebAudio 实时合成的，没有一个 MP3，断网也永远响。
>
> **1:28**（P 暂停；切 Slide 3）这是技术线的核心：物理内核有二十五个测试锁死能量、G 值边界和圈速；舒适是一套组合——绑定双目的动态暗角、G 值限幅、四种模式车速分级：观光零点八二倍关掉战斗，MR 座舱零点九六倍。晕动因人而异，所以每个舒适选项都能关。
>
> **1:46**（回站选透视 MR；两次确认；MR 画面）现在是 PICO Space Pro 独有的时刻：透视 MR 座舱。系统请求 immersive-ar 会话后，游戏自动隐藏天空盒和远景雾，只把车厢、轨道、蜡烛和目标留在你的真实房间里——它不是录屏，是 WebXR 实时透视合成。这个交接由安卓壳一次点击转给 PICO 浏览器，路线、模式、语言全部带过去。
>
> **2:08**（切 Slide 4）渲染上，城市与城堡全部程序化：实例化合批、自定义 GLSL 窗格与火焰、全息巨幕、霓虹雨；音频是多声部实时合成，子弹时间自动加低通、变慢。整条游戏零外部媒体依赖，这也是它能塞进离线 APK 的原因。
>
> **2:20**（切 Slide 5）交付形态是严格对齐 PICO OS 6 的：单个 1360×820 dp 平面空间窗；arm64-v8a、Android 16 的 16 KB 页对齐过 zipalign；R1001 三层 1024 空间图标；七类手柄触觉；Vibe Lab 清单用官方契约做本地预检。APK 内置回环服务器，飞行模式也能完整玩。
>
> **2:32**（切 Slide 6）交互有三条等价通道：双手柄射线扳机加握持慢动作，没有手柄时中心凝视兜底，桌面鼠标触屏键盘全流程可演。中英双语、高对比和极窄屏都有基线回归。
>
> **2:42**（切 Slide 7）完成度靠流水线说话：今天我刚实跑，二十个测试文件、两百个用例全绿；九套无头视觉基线、两百多条 CDP 断言；CI 覆盖网页与安卓两条线。真机帧率和三十分钟浸泡协议已备好，由我在设备上执行归档——我们不把设计目标说成实测。
>
> **2:52**（切 Slide 8 定格）项目以 MIT 开源，仓库、测试、CI、Agent Skill 和素材台账全部公开，也属于我们十余个原创空间应用的开源矩阵。Neon Coaster XR——三条轨道，一个开放的空间生态。谢谢评委！

**节奏校准**：彩排用秒表跑满 3 遍；若超时，按以下顺序砍操作（台词不砍证据数字）：
① 1:08–1:28 城堡段压缩为「选卡 + 蜡烛大厅 + 一次施法」，删掉第二次命中；
② 1:46–2:08 MR live 若链路不稳，整段换 `[F-B]` 60 秒 MR 精华视频（口播不变）；
③ 2:26 的 `[T]` 证据切窗取消，只留 Slide 5/7 内嵌证据图；
④ 0:32–0:45 射击段从三次开火减为两次（无人机 + 加速门即可，Breach 保留）；
⑤ 2:32–2:42 Slide 6 口播并入 Slide 7 一句。砍完应稳定在 2:55–2:59。

---

## 2. 幻灯片大纲（8 页，每页标题 / 要点 / 配图来源路径）

> 制作规格：16:9，建议 2560×1440 导出；主色令牌取自产品画面：深空底
> `#070B14`、霓虹青 `#00F0FF`、品红 `#FF3D8A`、鎏金 `#F2C14E`、城堡墨绿
> `#0E3B34`、潮汐青 `#177E89`、正文白 `#F2F7FF`；字体用系统无衬线
> （营销脚本仅作者机调用系统字体，不入库、不打包）。所有配图均为自有原创
> 画面、正式版实游捕获或本仓测试基线帧，无第三方美术 / 字体 / IP 素材。
> 每页标注对应脚本时间码。配图路径同时给出**套件内归集副本**（deck 制作直接
> 用）与 `$NC` 原始路径（溯源 / 替换高清）。

### Slide 1 — 封面：为 PICO Space Pro 打造的开源三路线过山车（0:00–0:12）

- 标题：**Neon Coaster XR · 霓虹过山车**
- 副标题：Three open-source WebXR routes for PICO Space Pro · 窗口 / 沉浸 VR / 透视 MR · 完全离线 · MIT
- 要点（三枚能力胶囊）：
  - 三条原创轨道：雨线城 1163 m / 143 m 俯冲 · 魔导城堡 1066 m · 潮汐邮路 598 m
  - 真实样条物理 + 防晕暗角 + MR 透视座舱；4 模式 / 本地排行榜 / 9 双语称号
  - PICO OS 6 离线 APK `dev.neoncoaster.xr`（16 KB 对齐 · R1001 三层图标）+ WebXR 双启动
  - 页脚：`github.com/Boulea7/neon-coaster-xr` · PICO Space Program 决赛路演 · Boulea7
- 配图来源（绝对路径）：
  - 主视觉整图（雨线城峡谷 + 原创「雨线城 RAINLINE CITY」霓虹招牌 + 无人机目标，1280×720，已逐张核验无旧 IP 文字）：
    `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/neon-coaster/neon-1-rainline-city-1280x720.jpg`
    （源：`$KIT/docs/submission/jty-2026/assets/neon-coaster-1-rainline-city.jpg` ← `$NC/docs/media/rainline-city-desktop.webp`）
  - 角标图标（R1001 三层图标正本，1024×1024 启动图标等比源）：
    `$NC/android/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png`
    （三层视差资源：`$NC/android/app/src/main/res/drawable/icon_3d_layer_0.png` 等 6 张）

### Slide 2 — 三条路线，三套玩法闭环（0:50–1:08）

- 标题：**一个引擎，三个世界：射击 · 施法 · 集邮**
- 要点（三列卡片，每列一张 hero + 三个数字 + 一个玩法动词）：
  - **雨线城 Rainline City**：约 1163 m 闭合样条，143.4 m 垂直俯冲，360° 霓虹螺旋隧道；13 个 InstancedMesh 批次 / 149 draw calls（测试预算断言）；玩法：击爆巡逻无人机、穿 Signal Boost 加速门、Breach 子弹时间、×8 连击。
  - **魔导城堡 Arcane Castle Express**：约 1066 m，月夜拱桥 + 数百根漂浮金蜡烛大厅 + 晶洞龙焰隧道 + 星夜湖面；17 批实例化 / 126 draw calls；Blender 原创墨绿黄铜车厢；玩法：金色星光 / 以太魔弹驱散暗影幽灵、点亮星辉加速环。
  - **潮汐邮路 Tidepost Run**：598 m 海港铁路，53 m 爬升、砂岩海拱、蓝潮洞双天窗；CC0 Poly Haven 扫描岩面 + 原创邮车 / 奶泡邮差；玩法：三枚邮戳盖章 → 车头明信片集齐 +600（每戳 +100）→ 码头红白接收环投递邮袋 → 回执牌；另有原创奶蛙彩蛋。
  - 底部一条：三路线均支持观景模式（关战斗、保留风景与三段声音、舒适视野锁定相机 FOV）。
- 配图来源：
  - 雨线城：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/neon-coaster/neon-1-rainline-city-1280x720.jpg`
  - 城堡（PICO Space Pro 窗口实游：墨绿车厢 + 金蜡烛 + 哥特拱桥 + 金色加速箭头，1280×772）：
    `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/neon-coaster/neon-2-arcane-castle-1280x772.jpg`
  - 潮汐邮路（蓝潮洞 HUD：94 km/h、得分 1,320、邮戳 3/3、「三枚邮戳集齐 · +600」，960×540）：
    `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/neon-coaster/neon-3-tidepost-postmarks-960x540.jpg`
  - 站台路线卡当前正本（实机渲染帧统一调色）：
    `.../assets/neon-coaster/route-card-rainline-city.webp`、`route-card-arcane-castle.webp`、`route-card-tidepost.webp`
    （源：`$NC/game/public/routes/`）
  - 商店宽 / 方横幅备选：`.../assets/neon-coaster/store-banner-wide-tidepost-arch-2560x1440.png`（2560×1440 海拱）、`store-banner-square-harbor-postman-1024x1024.png`（1024×1024 归帆港奶泡邮差）

### Slide 3 — 真实过山车动力学与防晕舒适系统（1:28–1:46）

- 标题：**速度由重力算出来，侧倾由曲率算出来**
- 要点：
  - 720 点 O(1) 闭合 3D Catmull-Rom 样条查找表；链条爬升电机段；能量守恒
    `v = clamp(√(v₀² + 2gΔh), v_min, v_max)`。
  - 闭合平行输运标架（无万向节锁）+ 高斯平滑侧倾 `roll = arctan(v²·k / g)`；实时 km/h 与过载 G 值遥测，G 值严格限幅在 VR 舒适区间。
  - 测试实测（`worlds.test.ts` stdout，2026-12-05 复跑）：雨线城 1162.6 m / 高差 143.4 m / 圈速 59.9 s / 31–137 km/h；城堡 1066.2 m / 58.7 s / 30–121 km/h。
  - 舒适组合：相机绑定双目安全 GLSL 动态暗角（俯冲 / 高 G 收窄外围，可关）；四模式车速分级（街机 1.0×、竞速 1.22×、观光 0.82× 关战斗、MR 座舱 0.96×）；窗口舒适视野保持相机 FOV 稳定；设置内转弯视野 / 声音 / 语言。
  - 诚实脚注：72–90 FPS 为设计目标；头显持续帧率、双目帧时与 30 分钟 soak 属 T07 真机验收，仓库不提前报数。
- 配图来源：
  - 骑行 HUD 慢动作充能态（390 px 中文基线帧，含时速 / 慢动作按钮）：
    `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/neon-coaster/shots/18-ride-hud-breach-zh-390.png`
  - 潮汐 HUD 实游（仪表布局最完整的一张）：`.../assets/neon-coaster/neon-3-tidepost-postmarks-960x540.jpg`
  - 座舱暂停三大按钮 + 标题：`.../assets/neon-coaster/shots/12-cockpit-paused-three-actions-zh.png`
  - 座舱设置二级页（舒适 / 玩法 / 路线 / 声音 / 语言）：`.../assets/neon-coaster/shots/13-cockpit-settings-level-zh.png`
  - 公式与测试出处（文字，非配图）：`$NC/game/src/core/splinePhysics.ts`、`$NC/game/src/core/__tests__/splinePhysics.test.ts`、`$NC/game/src/core/comfortVignette.ts`、`$NC/game/src/core/__tests__/xrComfort.test.ts`

### Slide 4 — 程序化渲染与多声部空间音频（2:08–2:20）

- 标题：**零外部媒体：城市、城堡与配乐全部实时生成**
- 要点：
  - 渲染：`InstancedMesh` 合批（雨线城 13 批 / 城堡 17 批，测试断言 90 fps draw-call 预算）；自定义 GLSL 发光窗格、动态摇曳火焰、霓虹雨粒子、双管能量轨道；程序化全息巨幕（原创中文 / 霓虹文字，无第三方 IP）；PBR CanvasTextures；城堡墨绿车厢 Blender 建模随包离线安装。
  - MR 渲染切换：`immersive-ar` 时自动隐藏天空盒、地面 / 湖面与远景雾，只保留发光车厢 / 轨道 / 目标。
  - 音频：零 MP3 / 零外部音频依赖；WebAudio 实时合成风速、链条棘轮、立体声激光 / 魔咒 / 命中 / 加速音效；`MusicComposer` 双配乐——雨线城 D 小调暗黑合成波（贝斯 + 16 分琶音 + 门控鼓），城堡 6/8 拍钢片琴 + 拨弦竖琴 + 双共振峰合唱；Breach 触发 460 Hz 低通 + 0.56× 变慢；HRTF 点源（射击 / 命中 / 邮戳 / 奶蛙）随相机跟随。
  - 工程：运行时依赖仅 `three@^0.174`；TypeScript + Vite + Vitest；生产构建产物同步进 Android 离线包。
- 配图来源：
  - 雨线城渲染密度主图：`.../assets/neon-coaster/neon-1-rainline-city-1280x720.jpg`
  - 城堡金蜡烛 / 拱桥：`.../assets/neon-coaster/neon-2-arcane-castle-1280x772.jpg`
  - 商店宽横幅（潮汐海拱，展示扫描岩面 + 实时水面）：`.../assets/neon-coaster/store-banner-wide-tidepost-arch-2560x1440.png`
  - 玻璃体系 / 高对比适配帧（可选）：`.../assets/neon-coaster/shots/19-forced-colors-glass-zh-390.png`
  - 代码出处：`$NC/game/src/worlds/rainlineCity.ts`、`arcaneCastle.ts`、`shared/`、`$NC/game/src/core/audioEngine.ts`、`spatialAudio.ts`、`$NC/game/src/audio/`

### Slide 5 — PICO Space Pro 独有能力与 PICO OS 6 交付契约（2:20–2:32）

- 标题：**为 Space Pro 的平台契约逐项交付**
- 要点（左「能力」右「证据」）：
  - **PICO OS 6 空间窗**：Manifest 声明 `pico.spatial.windowcontainer.id=NeonCoasterStage`、`style=1` Planar、默认 `1360×820 dp`、`worldscaletype=1`、`materialbackground=1`、`use_experimental_api=1`；单 Activity `singleTask` + 配置变更不重建。
  - **Android 16 / 新设备二进制契约**：`arm64-v8a`、`useLegacyPackaging=false`、`zipalign -c -P 16 4` 16 KB 页对齐；CI Gradle 作业校验。
  - **PXRC-Package-R1001**：三层 1024×1024 空间视差图标 `icon_3d_layer_0/1/2.png` + 三层 SDF `icon_3d_sdf_0/1/2.png`，`icon.3d.list` / `icon.sdf.list` 元数据注册；启动图标 `ic_spatial_launcher.png` 由 v0.1.0 已发布 1024 图标等比生成。
  - **WebXR VR/MR 双会话与一次交接**：APK WebView 窗口全功能离线（回环 `127.0.0.1:18477`，网络安全配置限定 loopback）；选沉浸 VR / 透视 MR 时 `HostJsBridge` 携 track/mode/lang 跳转 PICO 浏览器（`com.picoxr.browser` / `com.pico.browser` queries），深链 `neoncoaster://ride?track=...` 与 Intent extras 可直接指定路线 / 模式 / 语言；`NeonDeepLink` Kotlin 归一 + 9 个 JVM 测试。
  - **6DoF 手柄触觉**：WebXR Gamepad `hapticActuators` / `vibrationActuator` 运行时探测，七类事件模式（命中 55 ms 脆 tick、盖章双震、加速门 240 ms 长震、俯冲 170 ms、投递三震等），不支持则静默降级。
  - **赛事工程契约**：`android/vibelab.yaml` 按官方 `@picoxr/pico-release-cli` zod 契约编写，`node android/tools/check-vibelab.mjs` + `node --test android/tools/` 进 CI；能力声明只写真实实现且有降级的 `controller_support`、`mixed_reality`，不虚标眼动 / 裸手。
  - 权限最小化：仅 `INTERNET`（Android 上 loopback socket 必需，服务器只绑 127.0.0.1）；无 `ACCESS_NETWORK_STATE`、无 PICO 空间数据 / 眼动 / 手部权限；`allowBackup=false`；无账号 / 统计 / 广告 SDK。
- 配图来源：
  - MR 启动确认卡（中文，标题含「MR」）：`.../assets/neon-coaster/shots/06-launch-confirm-mr-zh-390x844.png`
  - VR 交接确认卡（英文）：`.../assets/neon-coaster/shots/15-launch-confirm-en-vr.png`
  - 站台中文宽屏（空间窗内首屏）：`.../assets/neon-coaster/shots/01-station-rainline-zh-1280x720.png`
  - 图标正本：`$NC/android/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png` 与 `$NC/android/app/src/main/res/drawable/icon_3d_layer_0.png`
  - 契约文件（Q&A 可打开）：`$NC/android/app/src/main/AndroidManifest.xml`、`$NC/android/app/build.gradle.kts`、`$NC/android/vibelab.yaml`、`$NC/android/app/src/main/kotlin/dev/neoncoaster/xr/MainActivity.kt`、`NeonDeepLink.kt`、`LocalGameHttpServer.kt`

### Slide 6 — 多通道交互与无障碍（2:32–2:42）

- 标题：**三条等价输入通道，每个动作都有非空间兜底**
- 要点：
  - PICO 6DoF 手柄：射线瞄准 + 扳机 `Select` 射击 / 施法 / 点面板；侧握键 `Squeeze` 触发 Breach；摇杆 / 射线操作座舱两级暂停页与三页空间面板（排行榜 / 称号墙 / 路线地图，250 ms 节流喂真实存档数据）。
  - 无手柄兜底：HMD 中心凝视瞄准（`xrInput` 初始即 gaze 态，最后一个手柄断连自动回退，6 个测试锁定）。
  - 桌面 / 移动：鼠标移动瞄准 + 左键 / `Space` 开火；触屏；蓝牙 / 物理键盘全键位（`1/2/3` 换线、`Space` 开火 / 盖章、`B` 慢动作、`P` 暂停、`R` 重开、`L` 中英、`M` 舒适、`C` 模式、`Esc` 逐级返回；输入框焦点让位）。
  - 无障碍与韧性：中英全量 i18n parity；`forced-colors: active` 高对比回归（27 条 anomaly 断言，含 320×568 档位归因）；320 px 极窄屏站台回归（45 条 responsive 断言）；玻璃体系对比度检查；减少动效与触觉开关；所有关键控件有双语文案与大目标。
  - 新增创作闭环：拍照模式（1920×1080 合成 + 主题色条 + caption，隐藏 HUD）、邮戳明信片导出（1600×1000 → Android 系统分享桥 / Web Share / 下载三级投递）。
  - 诚实口径：眼动追踪瞄准与裸手捏合为 T31 实验项，本版本不消费；代码能力表恒 `false`，应用内提示文案经守卫测试禁止出现未实现的捏合宣称。
- 配图来源：
  - XR 空间排行榜（中文真实数据面板）：`.../assets/neon-coaster/shots/07-spatial-leaderboard-zh.png`；称号墙 `08-spatial-titles-zh.png`；路线地图 `09-spatial-routes-zh.png`；英文榜 `10-spatial-leaderboard-en.png`；空态 `11-spatial-empty-board-zh.png`
  - 拍照模式底栏：`.../assets/neon-coaster/shots/04-photo-mode-bar-zh-390x844.png`
  - 潮汐暂停 + 明信片 / 拍照入口：`.../assets/neon-coaster/shots/03-pause-tidepost-collect-zh-390x844.png`
  - 高对比 / 极窄屏：`.../assets/neon-coaster/shots/16-forced-colors-high-contrast-en.png`、`17-station-320-zh.png`
  - 键位事实出处：`$NC/README.md`「操作方式对照表」、`$NC/game/src/core/main.ts` 键路由、`$NC/game/src/__tests__/xrInput.test.ts`

### Slide 7 — 完成度证据：测试、视觉基线、CI 与资产台账（2:42–2:52）

- 标题：**不是演示原型：200 个测试与一条可复现流水线**
- 要点（每条都可在仓库复跑）：
  - **Vitest 200 / 20 文件全绿**（2026-12-05 03:16 集成树实跑）：物理与模式 20、新手引导 30、触觉 15、空间音频 12、轨道 id 契约 10、Breach 按钮 10、诊断文案 9、启动参数 9、明信片导出 9、XR 舒适 9、排行榜迁移 8、空间面板 7、面板布局 8、输入 6、收集 6、拍照 6、物理样条 5、世界挂载 / 预算 15、奶蛙 3、面板数据 3。
  - **9 套无头视觉基线 + 6 场景集成截图**（本机无头 Chromium + SwiftShader，`game/tests/visual/*.mjs`）：0 失败；CDP 断言合计 responsive 45 / focus 12 / onboarding 22 / launch 31 / breach 25 / anomaly 27 / cockpit 25 / spatial 26 加玻璃对比度检查；19 张 curated 截图与基线逐字节一致。
  - **CI 三作业**（`.github/workflows/ci.yml`）：① Web：Node 22 `npm ci` → typecheck → Vitest → Vite build → 校验 dist → 上传 `game-dist`；② Vibe Lab：契约预检 + `node --test android/tools/`；③ Android：JDK 21 + SDK 35，`testDebugUnitTest` / `lintDebug` / `assembleDebug` + 16 KB ELF / R1001 / 离线包校验，依赖 Web 作业产物。
  - **平台契约**：APK 仅 arm64-v8a、16 KB 对齐、R1001 三层图标；离线包 `android/app/src/main/assets/web/` 随仓提交（合流后最终 `game/dist`），CI 核对。
  - **版权干净**：零商业盗版模型 / 贴图 / 音频；原创插画与 Blender 车厢；CC0 扫描素材附 `CREDITS.md`；Lucide 0.468 图标随包附 LICENSE；全部音频程序合成。
  - **诚实边界**：视觉基线是 SwiftShader 软件渲染，色彩 / 帧时不代表头显 GPU；T07 同版真机验收（30 分钟 0 崩溃 / 0 ANR、双目帧时、HRTF 听感、手柄触觉、MR 透视遮挡、分享 / 导出全链路）由机主按 `docs/iterate/PR_DESCRIPTION.zh-en.md` 第 4 节清单执行归档；本套件不预填数据。
- 配图来源：
  - 赛前生成的终端证据截图（建议路径，内容为 §3.7 命令尾部输出 + `git rev-parse HEAD`）：
    `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/neon-coaster/evidence-test.png`
  - 视觉基线代表帧（拼图或单张）：`.../assets/neon-coaster/shots/07-spatial-leaderboard-zh.png`、`12-cockpit-paused-three-actions-zh.png`、`16-forced-colors-high-contrast-en.png`
  - 流水线出处：`$NC/.github/workflows/ci.yml`、`$NC/docs/iterate/shots/README.md`、`$NC/docs/iterate/PR_DESCRIPTION.zh-en.md`

### Slide 8 — 开源生态与邀请（2:52–3:00）

- 标题：**MIT 开源：一个作品，也是一套空间 XR 工程底座**
- 要点：
  - 仓库 `https://github.com/Boulea7/neon-coaster-xr`：代码 MIT、中英 README、CI、测试与视觉基线、素材台账、16 份分区契约与集成 PR 描述全部公开；任何人克隆后 `npm install && npm run typecheck && npm test && npm run build` 与 Gradle 打包即可复现。
  - **Agent 原生工程**：随仓 `skills/neon-coaster/SKILL.md` 是可被 Claude Code / Codex / Antigravity 加载的技能，覆盖构建、测试、无线 ADB 安装（`127.0.0.1:15555`）、深链启动与 WebXR 验证；赛事 Vibe Lab 清单有 `check-vibelab.mjs` 契约检查器。
  - **矩阵复用**：同一作者 Boulea7 的十余个原创 PICO 空间应用（空间课件、专注舱、空间文件、临摹台、空间相册、健身计数、空间拼图、空间音乐、OpenStereo、激光派对、词空间、云息、眼神退退退、灯下回信、轨迹等，清单与提交 ID 见 `$KIT/docs/PUBLISHED_REPOS.md`）共享令牌、测试 / 像素门、资产台账与 CI 门禁；`$KIT` 仓还提供 `spacepro` CLI / MCP、`tools/spatial-cast` 投屏、`tools/spatial-lint` 空间 UI 规则等开源工具。
  - **开放标准**：基于 Three.js + WebXR 标准（`immersive-vr` / `immersive-ar`），不绑定专有引擎；PICO OS 6 的 Chromium 浏览器与 Web App Runtime 原生支持 WebXR / PWA，作品同时可在桌面浏览器与任意 WebXR 设备运行。
  - 收尾 CTA：仓库地址 + 二维码 + 「欢迎 Issue / PR / 现场试乘」；赛后 T07 真机验收报告与 v0.2.0 干净展示片将回灌仓库。
- 配图来源：
  - 方形商店横幅（二维码旁）：`.../assets/neon-coaster/store-banner-square-harbor-postman-1024x1024.png`
  - 宽横幅：`.../assets/neon-coaster/store-banner-wide-tidepost-arch-2560x1440.png`
  - 二维码（赛前生成，编码 `https://github.com/Boulea7/neon-coaster-xr`）：
    `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/neon-coaster/repo-qr.png`
  - 生态矩阵证据（文字 / 规格）：`$KIT/docs/PUBLISHED_REPOS.md`、`$KIT/docs/clones/`（14 份 SPEC）、`$NC/README.md`「PICO Space Pro Open-Source XR Suite」节

---

## 3. 真机演示步骤与失败兜底（设备没反应时怎么办）

### 3.1 现场投屏链路（让评委看到头显画面）

按可靠性排序，赛前全部试通并明确切换动作；场控 Mac 与演讲者头显之间优先有线：

1. **首选：USB-C 数据线 + scrcpy（USB ADB，不依赖现场网络）**
   - Mac 上 `adb devices` 能看到 Space Pro（开发者模式与 USB 调试由机主赛前开启）；当前本机记录的无线桥接 `127.0.0.1:15555` 在写作时为 `offline`，T-1 必须重连或直接用 USB：
     ```sh
     adb disconnect 127.0.0.1:15555 2>/dev/null
     adb connect <头显局域网IP>:15555     # 或插 USB 后直接用 USB 序列号
     adb devices
     ```
   - 启动镜像并同时彩排录制：
     ```sh
     scrcpy --no-audio --max-size=1920 --record \
       /Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/neon-coaster/rehearsal-3min.mp4
     ```
   - Mac 画面经 HDMI / 采集卡或会场投屏器输出到大屏；大屏输入源固定为该 Mac。
   - 注意：scrcpy 镜像的是 Android 合成画面；**窗口模式**下能稳定看到 `NeonCoasterStage` 空间窗内容；**WebXR 沉浸会话**的镜像表现必须在 T-1 实测确认（若只出黑屏 / 单目畸变，沉浸段改用下面第 2 条或 Tier B 视频）。
2. **空间帧专用链路（能取 `screencap --spatial` 空间帧）**：
   ```sh
   swift /Users/ln/Developer/Personal/pico-space-pro-kit-claude/tools/spatial-cast/spatial_cast.swift \
     --size 1280x720 --port 18999
   # 浏览器开 http://127.0.0.1:18999/ （MJPEG），健康检查 /health；可挂 OBS Browser Source
   ```
   或用本仓 CLI：`spacepro cast flv-start`（4K HTTP-FLV，默认 `:3342`，VLC/OBS 可接）、`spacepro cast spatial-shot`（单张空间截图）、`spacepro cast obs-doctor`（链路诊断）、`spacepro cast flv-check`。
3. **PICO 系统原生投屏**到会场显示设备：仅在现场网络 / 投屏器可控时使用；无线不稳定立即回退 USB。MR 透视段优先验证系统投屏是否携带透视合成画面。
4. **终极兜底**：Mac 离线图片查看器打开 `assets/neon-coaster/` 帧目录 + 彩排视频 + 8 页 deck（§3.5）。

> 飞行模式实证提醒：若要在台上开飞行模式证明离线，必须先确认 **USB ADB 投屏与蓝牙键盘在飞行模式下仍工作**（蓝牙可在飞行模式下重新开启）；未验证就不开飞行模式，改为口播 + Slide 5 的 Manifest / 回环证据。

### 3.2 赛前准备清单

**T-1 日（彩排，不上台）**

- [ ] 由机主在 Space Pro 上完成 T07 同版真机验收至少一轮（理想完整 30 分钟）：0 崩溃 / 0 ANR、双目帧时与 GPU 完成时间、热 / PSS / fd 基线、PICO 浏览器 HRTF 听感、手柄射线 / 扳机 / 握持与触觉、无手柄中心凝视、空间面板射线稳定性、MR 透视与遮挡、分享桥 PNG 与明信片 / 拍照导出全链路；记录归档（Agent 不代跑 adb、不编造数据）。
- [ ] 安装候选包（机主本人执行；APK 以提交当天最新 `main` / 集成树构建）：
  ```sh
  # 构建 Web 产物
  cd /Users/ln/Developer/Personal/_wt/neoncoaster/integrate/game
  export PATH="$HOME/.local/share/mise/installs/node/v26.13.1/bin:$PATH"
  npm install && npm run typecheck && npx vitest run && npm run build
  # 构建 APK（需 JDK 21 + Android SDK 35；可在 android/ 目录或仓库根 gradlew）
  cd ../android
  ./gradlew :app:testDebugUnitTest :app:lintDebug :app:assembleDebug
  # 安装（无线桥接在线时显式 -s，避免覆盖 USB 端口）
  adb -s 127.0.0.1:15555 install -r -g app/build/outputs/apk/debug/app-debug.apk
  adb -s 127.0.0.1:15555 shell am start -n dev.neoncoaster.xr/.MainActivity
  ```
  记录 APK 的 `shasum -a 256` 与构建来源 HEAD `629cef2…`（若用更新提交，以当天 `git rev-parse HEAD` 为准）。
- [ ] 冷启动验证：首屏为站台 + 首次引导卡（若清过数据）；点过一次引导「知道了 / 开始」使其持久化（localStorage 键 `neon_coaster_xr_onboarding_v1=done`），现场不再弹引导。
- [ ] 用深链预置 / 验证三条路线直达（Q&A 与救场可用）：
  ```sh
  adb -s 127.0.0.1:15555 shell am start -n dev.neoncoaster.xr/.MainActivity \
    --es track rainlineCity --es lang zh-CN
  adb -s 127.0.0.1:15555 shell am start -a android.intent.action.VIEW \
    -d "neoncoaster://ride?track=arcaneCastle&mode=mr_passthrough&lang=zh-CN"
  ```
  规范轨道 id 为 `rainlineCity` / `arcaneCastle` / `tidepost`；改名前旧 id 仅作永久兼容别名，路演材料与口播不出现旧字面量。
- [ ] 配对蓝牙键盘（或 PICO Smartype 折叠键盘）并逐键验证：`1/2/3`、`Space`、`B`、`P`、`R`、`L`、`M`、`C`、`Esc`；另备一把键盘或 USB-C 有线键盘 / 官方 Smartype。
- [ ] 手柄电量 ≥80%、完成配对与射线校准；头显电量 ≥80% 或全程接电；准备 USB-C 线与转接头。
- [ ] 跑通 §1 全脚本至少 3 遍并计时；用 scrcpy 录一条完整 3 分钟真机走查（**必须包含 1:46–2:08 的 MR 交接段**）与一条 60 秒精华（俯冲射击 + 城堡施法 + MR 透视），存为 Tier B。
- [ ] 验证 WebXR 交接链路两种走法至少一种：① APK 内选 VR/MR → 确认卡 → 自动开 PICO 浏览器 → 浏览器内确认卡 → 沉浸会话；② Mac 跑 `npm run dev`（:5173）+ `adb reverse tcp:5173 tcp:5173`，PICO 浏览器开 `http://127.0.0.1:5173/`。记录哪种在现场网络 / 账号下更稳。
- [ ] 制作 8 页 deck 并在会场同款比例大屏检查字号 / 对比度；导出 PDF 与 PPTX 双份放 Mac 桌面 + U 盘。
- [ ] 生成 `assets/neon-coaster/repo-qr.png`（仓库 URL 二维码）与 `evidence-test.png`（§3.7 输出截图）。
- [ ] 把 §3.5 兜底物料包复制到 Mac 本地目录与 U 盘各一份，全部离线可开；过一遍 IP 自查（deck / 手卡 / 帧目录无禁用旧品牌素材）。

**T-30 分钟（现场 staging，演讲者与场控并行）**

- [ ] 头显接电 / 电量确认；清理通知；系统亮度调高、音量确认（WebAudio 需首次点击后出声——赛前已点过一次「开始乘坐」解锁音频）；擦镜片、调瞳距与佩戴。
- [ ] 启动 Neon Coaster XR，完成**演示预置**：
  1. 语言中文（`L` 或设置）；首次引导已确认不再弹；
  2. 站台选中雨线城卡（开场 `[C-W]` 定格画面）；
  3. 舒适模式保持「舒适视野」（动态暗角开）；挑战模式保持街机连击；
  4. 若计划 live MR 段，提前把 PICO 浏览器的 WebXR 权限 / 会话授权走一遍（系统权限弹窗点允许），避免台上首次授权；
  5. 手柄、键盘各试一次开火 / 暂停；确认大屏能看到 `[C-W]` 窗口画面与音量。
- [ ] Mac 侧：投屏链路试通；大屏输入源切 Mac；deck 停在 Slide 1；兜底图片目录、`rehearsal-3min.mp4`、60 秒精华、`evidence-test.png`、终端窗口各就各位；U 盘插好。
- [ ] 场控与演讲者对一遍暗号：切 `[S]` / `[C-W]` / `[C-XR]` / `[F-B]` 的口令或举手信号；明确谁负责切屏、谁负责 10 秒计时。
- [ ] 手机秒表就位；打印 §1.3 提词手卡与 `$NC/README.md` 操作对照表关键页。

### 3.3 正式演示主路径（与 §1 脚本一一对应；窗口 + 键盘为锚，手柄 / XR 为高光）

1. **开场定格（0:00）**：大屏 Slide 1；头显停在站台雨线城选中态；演讲者 0:02 开口。
2. **站台三路线（0:12）**：切 `[C-W]`；手柄射线扫三张卡或按 `1/2/3`；点「开始乘坐」（键盘流：鼠标点按钮，或 Tab 聚焦后回车；`Space` 在按钮焦点上会让位给按钮，不会误开火）。
3. **雨线城高潮（0:26）**：等链条爬升进入俯冲；鼠标移动瞄准 + 左键 / `Space` 打无人机；穿加速门；按 `B` 开 Breach 再打一架。若用手柄：射线瞄准 + 扳机，握持键慢动作。
4. **架构 Slide 2（0:50）**：按 `P` 暂停 → 场控切 Slide 2；口播三路线工程数据。
5. **城堡换线（1:08）**：暂停面板点「返回站台」→ 点魔导城堡卡（或按 `2`）→「开始乘坐」；蜡烛大厅处 `Space` / 扳机施法一到两次。
6. **物理 Slide 3（1:28）**：`P` 暂停 → 切 Slide 3；口播公式与实测数字。
7. **MR 高光（1:46）**：回站 → 选「透视 MR」→ 确认卡「进入透视 MR」→ 浏览器确认卡 → MR 会话；转头展示透视；场控盯 10 秒交接计时，超时切 Tier B 视频。
8. **工程与生态（2:08–3:00）**：依次切 Slide 4→5→6→7→8；Slide 7 可插 3–5 秒 `[T]` 证据图；2:52 Slide 8 定格收尾。
9. **Q&A 衔接**：保持应用在站台 / 暂停态；评委要求时可现场用键盘 / 手柄自由操作，或在 Mac 打开仓库、跑 §3.7 命令、展示 `evidence-test.png`。

### 3.4 失败兜底决策表（任一异常 10 秒内进入对应处置；不得在台上调试超过 10 秒）

| 故障现象 | 0–10 秒处置（演讲者 / 场控） | 兜底层级 |
| --- | --- | --- |
| 头显黑屏、休眠、无反应 | 按电源键唤醒；检查佩戴 proximity 与瞳距；短按电源亮屏；场控同时保持 Slide 1 讲解不停 | A 恢复；30 s 不恢复 → B |
| 头显没电 / 关机 | 立即接 USB-C 电源；无法开机则场控切彩排视频，演讲者继续口播 | B |
| 启动器找不到「霓虹过山车 / Neon Coaster XR」 | 应用库搜索「霓虹」；USB 连着时 Mac 执行 `adb shell am start -n dev.neoncoaster.xr/.MainActivity`；`adb devices` 查连接（offline 则 `adb reconnect` 或重插 USB） | A；失败 → C |
| `adb devices` 显示 `127.0.0.1:15555 offline` | 换 USB 线直连（最稳）；或 `adb disconnect 127.0.0.1:15555 && adb connect <IP>:15555`；投屏与安装都改走 USB 序列号 | A |
| App 闪退 / 卡死 / ANR | 从头显最近任务或启动器重开（排行榜 / 称号在 localStorage 持久，旧存档有迁移测试）；连续两次异常 → 场控切 Tier B 视频并说明「这是彩排时在同一台 Space Pro 上录制的完整真实操作」；事后 `adb logcat -d -t 500` 取日志，不在台上排查 | B |
| APK 窗口白屏 / 3D 不渲染（`graphicsError` 文案） | 确认系统 WebView 硬件加速；杀掉重开；改用 PICO 浏览器直连 Mac dev 服务（`adb reverse tcp:5173 tcp:5173` + 浏览器开 `127.0.0.1:5173`）；或切 `neon-1/2/3` 帧讲解 | A/F |
| 窗口里点「开始乘坐」无反应 | 确认音频 / 手势未被系统弹窗遮挡；用键盘 `Tab` + 回车；换手柄射线点；检查是否首次引导卡未关（点掉引导） | A 换输入 |
| 蓝牙键盘完全无输入 | 检查键盘电源 / 电量、重新配对；换备用键盘或 USB-C 有线；改用手柄射线 + 鼠标；主路径本就支持鼠标点击，不影响脚本 | A 换通道 |
| 键盘部分键失效（如 `B` / `P`） | 慢动作改用 HUD「开启慢动作」按钮（鼠标 / 射线点）；暂停用左下角「暂停」按钮；换手柄 | A 换通道 |
| 手柄断连 / 射线不动 | 手柄按 Home 唤醒、查电量、重新配对；窗口主路径以键盘 / 鼠标为锚，直接继续；XR 段则切 Tier B | A |
| 瞄准打不中无人机 / 施法落空 | 用 `Space` 的中心射击（`fireCenterShot`，沿屏幕中心准星），把目标保持在准星附近；或改用鼠标移动瞄准；不追求连击数，命中一次即讲「命中反馈 + 触觉」 | A |
| 没有声音 | 确认媒体音量与静音开关；WebAudio 需用户手势——点一次「开始乘坐」即解锁；检查头显蓝牙音频路由；无声不影响画面与讲解，口播「音频为实时合成」即可，Q&A 再演示 | A |
| 选 VR/MR 后跳到 PICO 浏览器但页面停在站台 | 这是设计内二次确认：在浏览器页再点「开始乘坐」/「进入沉浸 VR（MR）」授权会话（README 已写明）；场控给 10 秒；超时切 Tier B 的 MR 视频 | A（转为讲解交接设计） |
| WebXR 会话请求失败 / 黑屏 / 提示只能窗口 | 点「重试」或选「窗口模式」回 APK；改用 Mac dev + `adb reverse` 的浏览器链路；MR 段切 `[F-B]` 视频；口播如实说明「WebXR 会话依赖浏览器运行时，我们的窗口模式永远可用」 | B/F |
| MR 透视画面全黑 / 透视未开启 | 确认头显透视权限与环境光；重新选择「透视 MR」；回退 VR 舒适暗角段；MR 高光改放彩排视频（该视频为真机 MR 录制） | B |
| 大屏无投屏画面 | 场控检查 Mac 投屏窗口 / 大屏输入源 / HDMI；重插 USB；重启 scrcpy 或 `spatial_cast.swift`；试 `spacepro cast obs-doctor`；60 s 未恢复 → 大屏用 Mac 本地 deck + 帧包（Tier C），演讲者继续戴机操作，评委可围看头显或场控副屏 | C |
| 投屏卡顿 / 花屏 | scrcpy 降 `--max-size=1280`、关其他占用；改用 spatial-cast 1280×720 MJPEG；或大屏切 `[S]` / `[F]`，头显操作继续 | A/C |
| 投屏是立体畸变 / 只出一只眼 | 沉浸 XR 会话的 scrcpy 镜像不适用时，大屏改切 `[F-B]` 视频或 Slide；窗口段 `[C-W]` 不受影响 | B/C |
| 语言变成英文 / 路线卡名不符 | 按 `L` 切回中文，或设置里选语言；深链可带 `--es lang zh-CN` 重启；只讲屏幕真实文案 | A |
| 现场无 Wi-Fi / 网络受限 | 无影响：APK 与全部资源离线（回环服务），投屏走 USB；把「现场断网」变成卖点；仅 Mac dev 兜底链路需要 `adb reverse`（USB 即可，不需 Wi-Fi） | — |
| 时间落后 / 节奏失控 | 按 §1.3 砍单顺序执行；保核心四拍：雨线城俯冲射击 → 三路线 Slide 2 → 城堡施法 → MR 高光；证据 / 生态压缩为 Slide 7/8 各一句 | 脚本裁剪 |
| 评委要求现场看测试 / 代码 / 仓库 | 场控 Mac 已备：集成仓 `/Users/ln/Developer/Personal/_wt/neoncoaster/integrate`（可 `git log`、打开 README / vibelab.yaml / 契约）、`evidence-test.png`；可 30 秒内重跑 `npx vitest run`（约 2 秒 + 启动）；Gradle 全量分钟级，只在 Q&A 且时间允许时后台跑，不在 3 分钟内跑 | 证据包 |
| 设备被其他队伍占用 / 无法用真机 | 直接启用 Tier B（彩排同机 3 分钟视频）+ Tier C（8 页 deck + 30 张图），口播明确「这是同一台 Space Pro 上的彩排真实录制」与「这些是正式版实游帧 / 测试基线帧」，不冒充实拍 | B/C |

### 3.5 三级兜底物料包（赛前在 Mac 上建离线目录
`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/neon-coaster/fallback/`）

- **Tier A — 真机直播**：Space Pro + 已装 APK（含最新离线 Web 包）+ 预置站台状态 + 蓝牙键盘 / 手柄 + USB 投屏链路（§3.1–3.2）。
- **Tier B — 真机预录视频**：`rehearsal-3min.mp4`（§3.2 录制，含全脚本与 MR 段）+ `rehearsal-60s-highlight.mp4`（俯冲射击 + 城堡施法 + MR 透视）。必须是彩排真机录制；不得用无头渲染帧或商店图拼接冒充视频；文件名与口播口径一致。
- **Tier C — 静态证据包**（全部离线）：
  - 8 页 deck 的 PDF 与 PPTX；
  - `../` 归集目录全部 30 张图（三张申报 JPG、两张商店横幅、三张媒体 webp、三张路线卡、`shots/` 19 张基线）；
  - `evidence-test.png`、`repo-qr.png`；
  - 文档离线副本：`$NC/README.md`、`$NC/docs/CONTEST_SUBMISSION_KIT.md`、`$NC/docs/iterate/PR_DESCRIPTION.zh-en.md`、`$NC/docs/iterate/shots/README.md`、`$NC/android/vibelab.yaml`、`$NC/LICENSE`、`$NC/game/public/assets/coaster-world/CREDITS.md`。
- 备份介质：Mac 本地 + U 盘 +（可选）个人云一份；现场网络不可信时不依赖云端。

### 3.6 三档时长裁剪（若现场临时改时长）

- **180 秒完整版**：§1 全脚本。
- **120 秒版**：保留 0:00–0:12（S1 主张）、0:12–0:50（站台 + 雨线城俯冲射击，压缩讲解）、0:50–1:08（S2 三路线）、1:08–1:28（城堡施法）、1:46–2:08（MR 高光，不稳则视频）、2:42–3:00（S7 证据 + S8 生态合并收尾）；砍 S3/S4/S5/S6 现场翻页，把公式 / 契约压成 Slide 2 与收尾各一句。
- **90 秒版**：S1（8 s）→ 真机雨线城：选线 + 俯冲 + 一次开火 + Breach（35 s）→ 城堡选卡 + 一次施法（15 s）→ MR 段或视频（15 s）→ S7/S8 证据生态合并（12 s）→ 收尾 5 s。

### 3.7 现场可复跑的证据命令（场控 Mac，集成仓 `$NC`）

```sh
# 网页侧：类型检查 + 全量测试 + 生产构建（2026-12-05 实跑 200/200 通过）
cd /Users/ln/Developer/Personal/_wt/neoncoaster/integrate/game
export PATH="$HOME/.local/share/mise/installs/node/v26.13.1/bin:$PATH"
npm run typecheck
npx vitest run          # 期望：Test Files 20 passed (20)，Tests 200 passed (200)
npm run build           # 期望：dist/index.html 与 dist/assets 产物齐全

# 视觉基线（需先 build；无头 Chromium + SwiftShader，集成轮 9 套件 0 失败）
node tests/visual/integration-shots.mjs --no-build
node tests/visual/spatial-panels-baseline.mjs
node tests/visual/cockpit-baseline.mjs
node tests/visual/launch-handoff-baseline.mjs
node tests/visual/anomaly-baseline.mjs
node tests/visual/responsive-baseline.mjs
node tests/visual/breach-baseline.mjs
node tests/visual/glass-baseline.mjs
node tests/visual/focus-baseline.mjs
node tests/visual/onboarding-baseline.mjs

# Vibe Lab 契约预检
cd /Users/ln/Developer/Personal/_wt/neoncoaster/integrate
node android/tools/check-vibelab.mjs
node --test android/tools/

# 安卓侧（Q&A 或彩排；需 JDK21 + Android SDK 35，分钟级）
export JAVA_HOME="$HOME/.local/share/mise/installs/java/temurin-21"
export ANDROID_HOME="$HOME/Library/Android/sdk"
cd android
./gradlew :app:testDebugUnitTest :app:lintDebug :app:assembleDebug
# 16KB 对齐与 R1001 校验由 CI 同构步骤执行；本地可查：
zipalign -c -P 16 4 app/build/outputs/apk/debug/app-debug.apk

# 版本口径
git -C /Users/ln/Developer/Personal/_wt/neoncoaster/integrate rev-parse HEAD
# 写作时为 629cef2aebea0922eca006c1d22c4e2c8b760f11；比赛提交以当天最新提交为准
```

生成 `evidence-test.png` 时把 `npx vitest run` 尾部（`Test Files 20 passed` /
`Tests 200 passed`）与 `git rev-parse HEAD` 同屏截取；截图只作证据展示，不修改
仓库。Q&A 中若评委要求看物理实测，可直接打开 `game/src/worlds/worlds.test.ts`
中打印 `length=` / `drop=` / `speed=` 的用例，或现场重跑该单文件：
`npx vitest run src/worlds/worlds.test.ts`（约 1 秒，输出三条路线几何与
drawCall 预算）。

### 3.8 演示红线（任何兜底都不得突破）

- 不使用任务点名的任何第三方 IP 名称、角色、地名与旧品牌字面量；deck、手卡、
  口播、二维码旁文案全部过一遍 IP 自查；已烤入旧品牌的历史海报 / 预览 / 旧
  Release 视频与含旧路线名的证据图一律不进兜底包（禁用清单见 §6）。
- 不把 `shots/` 无头渲染基线或 SwiftShader 帧称为 PICO 真机截图；三张申报 JPG
  的来源口径要分清：`neon-2` 是 Space Pro 窗口实游，`neon-1` / `neon-3` 是正式版
  桌面 WebGL 实游；Tier B 视频必须是彩排真机录制。
- 不声称眼动追踪 / 裸手捏合已支持；统一口径：双手柄 + 中心凝视兜底 + 鼠标 /
  触屏 / 键盘；T31 为实验项。若评委追问 README 早期措辞与代码能力表的差异，
  按 Q4 回答（以代码与应用内文案为准，文档刷新在 F 区台账）。
- 不把 72–90 FPS 设计目标说成实测帧率；真机 T07 soak 数据未产生前只展示协议与
  测试预算（drawCalls / InstancedMesh 断言），不编造帧时、温度、PSS。
- 不声称已取得游戏版号（申报按「无版号」）；不替申报人填写任何表单 / 提交。
- 不在台上跑 Gradle 全量构建或现场调试超过 10 秒；证据命令只在 Q&A 或彩排跑。
- 不展示含其他队伍 / 公司敏感信息的画面；投屏前清理头显通知与个人内容。

---

## 4. 评委 10 个刁钻问题与回答（技术与生态线）

> 回答口径：先给结论，再给可核对的文件 / 测试 / 命令；诚实边界主动说。
> 本组聚焦平台独有性、物理可信度、性能与晕动、输入宣称一致性、开源可持续性、
> IP 合规、离线权限、无障碍、范围完成度与现场韧性。

**Q1（平台独有性）：这本质是一个 Three.js 网页游戏套了个 Android WebView 壳。PICO Space Pro 的独有能力到底用了哪些？换到 Quest 或其他 WebXR 头显还剩什么？**

A：用到的平台面是写在 Manifest、Gradle 和代码里的具体契约，不是「能在头显里跑」：① PICO OS 6 的 Planar 空间窗容器——`AndroidManifest.xml` 里 `pico.spatial.windowcontainer.id=NeonCoasterStage`、`style=1`、默认 1360×820 dp、`worldscaletype=1`、`materialbackground=1`、`use_experimental_api=1`，APK 以单 Activity 作为系统空间窗运行，而不是全屏手机 Activity。② 面向 Android 16 新设备的二进制契约：arm64-v8a、`useLegacyPackaging=false`、`zipalign -P 16` 16 KB 页对齐，CI 校验。③ PXRC-R1001 三层 1024 空间视差图标加 SDF 掩码六资源并注册元数据。④ 沉浸 VR / MR 不是 WebView 硬撑：壳内回环服务器 `127.0.0.1:18477` 提供完整游戏，选 VR/MR 时 `HostJsBridge` 携参数跳转 PICO 浏览器的 WebXR `immersive-vr` / `immersive-ar` 会话，`NeonDeepLink` 做深链归一（9 个 Kotlin 测试）。⑤ 手柄 WebXR Gamepad 触觉总线输出七类模式。⑥ MR 座舱利用透视会话做「隐藏天空盒、只留发光轨道」的空间合成。可移植的是游戏 TS 内核（样条物理、世界、音频、模式、200 个测试），它只依赖 Three.js 与标准 WebXR；换平台只需重写壳与交接层——这正是开源 WebXR 栈的优势。诚实补充：真机双目帧时、MR 透视遮挡与手柄手感的 T07 验收待机主执行。

**Q2（物理真实性）：过山车的速度和倾斜会不会只是预设动画？你怎么证明物理是真的？**

A：不是关键帧动画，是实时求解。轨道是 720 点闭合 3D Catmull-Rom 样条查找表（O(1) 采样）；爬升段有链条电机动力，下坡速度按能量守恒 `v = clamp(√(v₀² + 2gΔh), v_min, v_max)` 由当前高差计算；朝向用闭合平行输运标架传播，避免闭合环处万向节翻转；侧倾由曲率与速度算 `arctan(v²k/g)` 再高斯平滑；HUD 的 km/h 与 G 值来自同一遥测并做舒适限幅。证据是可复跑的测试：`splinePhysics.test.ts` 5 例锁能量与边界，`physicsAndModes.test.ts` 20 例锁模式倍率与 G 值，`worlds.test.ts` 挂载真实世界打印几何——今天我实跑的输出是雨线城全长 1162.6 m、最低 16.0 m / 最高 159.4 m、俯冲落差 143.4 m、圈速 59.9 s、车速 31–137 km/h；城堡 1066.2 m、58.7 s、30–121 km/h。评委可以在 Q&A 让我现场重跑 `npx vitest run src/worlds/worlds.test.ts`，两秒出这些数字。轨道曲线决定倾角、高差决定速度，所以换一条轨道参数，整车动力学自动成立。

**Q3（性能与晕动）：137 km/h、双目 VR、72–90 FPS，在 Space Pro 上到底跑多少帧？这么快会不会把人晃吐？**

A：先给诚实口径：72–90 FPS 是设计目标，README 和提交材料都明确写了「尚无头显持续帧率测量」，我不会在决赛报一个没测过的数字。我们有的是工程预算证据：世界挂载测试断言雨线城 Full VR drawCalls=149、InstancedMesh=13，城堡 126 / 17，并带 90 fps draw-call 预算断言；渲染靠实例化合批、自定义 shader 与零外部媒体。真机 T07 清单要求测双目帧时、GPU 完成时间、热节流与 30 分钟 soak，由机主执行归档。防晕是多层设计而非一句「可关闭」：① 绑定相机的双目舒适暗角 GLSL，在高速俯冲和高 G 侧倾时逐渐收窄外围视野，减少外周运动 cues；② G 值实时限幅在安全区间；③ 四种模式车速分级，观光 0.82× 且关闭战斗与鼓点，MR 座舱 0.96× 并自动启用透视；④ 窗口舒适视野保持相机 FOV 稳定；⑤ 设置里转弯视野可调、暗角可关、支持减少动效。晕动有个体差异，所以我们把舒适选项全部暴露，路演主路径也可以用窗口模式（稳定平面画面）完成全部节拍。

**Q4（输入宣称一致性）：你们 README 写了「眼动 / 凝视 + 手势捏合」，但代码能力表写眼动和捏合都是 false，应用内文案也改成只有手柄和中心凝视。现场到底支持什么？是不是宣传注水？**

A：以代码和应用内文案为准，我把差异主动讲清楚。当前构建真实消费的输入是：最多两个 PICO 6DoF 手柄（射线瞄准、扳机 Select、侧握键 Squeeze 慢动作、Gamepad 触觉）、无手柄时的 HMD 中心凝视兜底（`xrInput.test.ts` 锁定初始即为 gaze 态、最后一个手柄断连自动回退）、桌面鼠标 / 触屏 / 键盘。`IMPLEMENTED_XR_INPUT_CAPABILITIES` 里 `handTrackingPinch` 与 `eyeTrackingAim` 恒为 `false`——眼动追踪和裸手捏合是 T31 实验项，API 可用性只做探测、不消费。集成轮 T21 专门做了文案收口：中英 `controlsHintXr` 只写手柄射线 + 握持 + 中心凝视，并有守卫测试禁止文案出现未实现的 pinch / 捏合宣称、必须包含手柄与凝视。README / SKILL 里早期措辞的刷新属于 F 区文档台账，是已知待办；本路演套件与 deck 全部采用代码口径，现场演示也只用已实现通道。这恰恰是我们的可信度原则：能力声明必须有实现和降级路径，`vibelab.yaml` 的 features 也只勾 `controller_support` 与 `mixed_reality`。

**Q5（开源与 AI 协作可信度）：比赛作品大多赛后停更，而且这个项目明显是多 Agent 生成的。200 个测试是不是 AI 自己考自己？开源生态体现在哪？**

A：测试的价值在于它们是外部可复现的行为契约，不是作者自述：物理数值、G 值边界、轨道 id 单一事实源与旧存档迁移（`leaderboardMigration.test.ts` 8 例）、i18n 键集合、启动参数解析、输入能力表与文案守卫、触觉模式、音频合成、明信片导出、拍照状态机都有独立断言；视觉侧是 9 套基线 + CDP 状态断言（启动交接 31 条、异常归因 27 条、座舱 25 条等），在干净 CI 的 Node 22 + JDK 21 环境跑。AI 是实现工具：集成记录显示 A–E 五个分区由多代理并行合流，16 份契约与 8 个 `contract:` 提交承载跨区接线，唯一冲突（音频导入）有明确解决记录；架构决策、事实核对与提交由人完成。生态不是「把代码公开」一句话：① MIT 仓库 + CI + 素材台账 + 16 份契约文档；② 随仓 Agent Skill 让任何 AI 工具都能按同一手册构建 / 安装 / 验证；③ Vibe Lab 契约检查器开源；④ 它属于 Boulea7 十余个原创空间应用矩阵，共享工程底座，`pico-space-pro-kit` 还提供 CLI / MCP / 投屏 / lint 工具。任何人克隆后两条命令链就能复现 200 测试与 APK 构建。

**Q6（IP 与素材合规）：赛博都市、魔法城堡、海岸邮路这些题材，会不会和知名作品撞设定？美术、音乐、模型都是哪来的？**

A：三条路线的名称、视觉与叙事都是原创或可核验许可：雨线城 / Rainline City 是程序化生成的原创霓虹都市，站台封面是原创插画，画面里的全息巨幕文字是我们自己写的中文霓虹文案；魔导城堡的尖塔、金蜡烛、符文环与墨绿黄铜车厢是原创程序化几何加 Blender 原创建模；潮汐邮路的岩面、巨石与砂岩裂纹使用经优化的 Poly Haven 扫描素材，CC0 许可，来源与条款在随包 `CREDITS.md`；全部音乐与音效由 WebAudio 实时合成，没有任何第三方音频文件；图标用 Lucide 0.468 并随包附 LICENSE。我们做过系统的 IP 收口：改名前烤入旧品牌与第三方作品年份字样的历史海报、预览图、旧展示视频和部分早期捕获一律不用于申报与路演——本套件配图只选改名后的新画面、无文字 gameplay 或已核验基线帧；旧路线 id 仅保留为永久兼容别名（保证老存档 / 老链接不失效），所有对外材料不出现旧字面量。作品无游戏版号，按赛事要求以「无版号」如实申报。

**Q7（离线与权限）：Manifest 里有 INTERNET 权限，你说 100% 离线是不是矛盾？没有网络怎么更新和反馈？**

A：不矛盾，这是 Android 的机制：任何 socket——包括绑定 `127.0.0.1` 的回环 socket——都需要 `INTERNET` 权限。我们的 `LocalGameHttpServer` 只绑定回环地址、端口 18477，`network_security_config.xml` 把 WebView 限制在 loopback 源；游戏的 Three.js、模型、贴图、路由卡、字体图标全部打包在 APK 的 `assets/web/` 里，运行时零外部请求。Manifest 刻意最小化：没有 `ACCESS_NETWORK_STATE`（不做联网状态检测）、没有 PICO 空间数据 / 眼动 / 手部权限、没有账号 / 统计 / 广告 / 崩溃 SDK，`allowBackup=false`；唯一的 uses-feature 是 `vr.headtracking required=false`。沉浸 VR/MR 会话运行在 PICO 浏览器进程，WebXR 运行时与相关权限由浏览器拥有。更新走 Vibe Lab / 商店或 adb 安装新包；反馈走公开 GitHub Issues；隐私与许可文档随仓。现场如果断网，站台、三条路线、拍照、明信片导出（走系统分享 / 下载，不依赖我们的服务器）全部照常。

**Q8（无障碍与用户适配）：如果评委不适应 VR、现场手柄或眼动出问题，或者有色觉 / 运动敏感的观众，你的产品怎么办？**

A：友好性是架构级的，而且路演主路径就建立在非 VR 通道上：① 所有关键动作都有键盘 / 鼠标等价路径，键位由代码路由与测试覆盖，`Space` 在按钮焦点时让位、输入框内按键不触发游戏快捷键、`Esc` 优先关设置 / 面板。② 输入三通道等价：手柄、中心凝视、键鼠；手柄断连自动回退凝视。③ 视觉无障碍有 `forced-colors: active` 高对比基线（含黑卡片 / 白描边 / 青色选中环四特征归因与 27 条断言）、320 px 极窄屏布局回归、玻璃体系对比度检查、中英双语与大目标控件。④ 晕动舒适见 Q3 的暗角 / 车速分级 / FOV 稳定 / 可关闭项；观光模式本身就是无战斗、0.82× 的「专心看风景」档。⑤ 触觉反馈有设置开关且运行时探测、不支持就静默降级。我们甚至为 320×568 英文高对比档位做了异常归因脚本，能区分「真回归」与「软件渲染启发式误报」。

**Q9（范围与完成度）：为什么只有三条路线，没有多人联机、云存档、商城？是不是没做完才挑这些讲？**

A：这是围绕决赛「3 分钟真机 + 30 分钟稳定」准入门槛的刻意完整切片，不是缺项掩饰。三条路线各自有完整玩法闭环（射击连击 + 子弹时间 / 施法驱散 + 星环 / 邮戳收集 + 明信片 + 码头投递），加上 4 模式、本地排行榜与旧版迁移、9 枚双语称号、三页 XR 空间面板、新手引导、启动诊断、拍照模式、明信片导出分享、深链 / Intent 启动、中英双语、设置全项——这些都有测试或基线。完成度证据是今天实跑的 200/200 Vitest、9 套视觉基线 0 失败、CI 三作业、APK 16 KB / R1001 契约与资产台账。未做项我们白纸黑字列在集成 PR 的「已知限制」：T07 真机验收、T31 眼动 / 裸手捏合、T32 MR 平面锚定与深度遮挡、F 区商店媒体 / 法律文案 / 历史品牌清理。多人 / 云存档 / 账号体系与「完全离线、无账号、数据不出设备」的产品承诺直接冲突，明确不做；路线扩展采用插件式 `WorldTrackPlugin` 结构，第四条路线可以在同一物理 / 输入 / 音频内核上新增，而不是重做引擎。

**Q10（现场失败与落地）：3 分钟路演如果设备没反应、投屏断了、浏览器交接失败，你怎么收场？这个作品赛后怎么持续？**

A：本套件第 3 节就是为这个问题写的：三级兜底 + 20 行故障决策表，任一异常 10 秒内切换、不在台上调试超过 10 秒。Tier A 是真机直播——窗口模式 + 蓝牙键盘为确定性主路径（不依赖 WebXR 交接），手柄 / VR / MR 是彩排验证过的高光；Tier B 是 T-1 在同一台 Space Pro 上录制的 3 分钟真实走查（含 MR 段）与 60 秒精华，App 闪退或 XR 交接失败时场控切视频并如实说明；Tier C 是 8 页 deck + 30 张已核验图片 + 终端证据 + 文档离线包。典型故障都有具体动作：ADB 无线 offline 换 USB、键盘失效换手柄 / 鼠标、浏览器二次确认是设计内流程、投屏断切 Mac 本地 deck。赛后落地也具体：① 分发走 PICO Vibe Lab（`vibelab.yaml` 与检查器已就绪，App ID / 签名 / 表单标签由机主按 U1–U10 完成）；② 开源仓库 + Agent Skill 让开发者可克隆复现、提 PR、加路线；③ 矩阵生态与 `pico-space-pro-kit` 工具链持续复用；④ T07 真机报告与 v0.2.0 干净展示片回灌仓库。决赛现场演示的是被测试和流水线锁定的真实产品，不是一段不可复现的表演。

---

## 5. 评分项 → 本套件证据与节拍映射

| 评分项（权重） | 技术/生态线的主打证据 | 脚本 / 幻灯片落点 | 现场可验证动作 |
| --- | --- | --- | --- |
| 创新（25） | 能量守恒样条物理 + 平行输运侧倾的真实动力学；MR 透视座舱「隐藏天空盒只留轨道」合成；三路线三玩法闭环；四通道等价输入与能力诚实表；MIT 开源 + Agent Skill + 契约检查器 + 矩阵底座 | 0:26–0:50 物理射击；1:46–2:08 MR；2:52–3:00 生态；Slide 1/3/5/8 | 现场看 HUD 时速 / G；`B` 慢动作；MR 透视；Q&A 重跑物理测试 |
| 视觉（15） | 原创三路线美术：1163 m 霓虹都市 GLSL 窗格 / 全息巨幕 / 霓虹雨；城堡金蜡烛火焰 shader + Blender 车厢；潮汐 CC0 扫描岩面；三张已核验实游帧 + 2560×1440 商店横幅；R1001 三层图标 | 0:00 Slide 1；0:12 站台卡；1:08 城堡；Slide 2/4 | 大屏看三张 hero 与横幅；头显内实时渲染；展示图标资源 |
| 交互（15） | 手柄射线 / 扳机 / 握持 + 七类触觉；中心凝视兜底；键鼠全键位；座舱两级暂停页 + 三页空间面板；拍照 / 明信片导出；双语、高对比、320 px、减动效 | 0:26–0:50 开火 / Breach；1:08–1:28 施法；2:32–2:42 Slide 6；Slide 6 | `Space` 开火、`B` 慢动作、`P` 暂停、`1/2/3` 换线；手柄（彩排加分） |
| 功能（25） | 三路线完整玩法 + 4 模式 + 本地排行榜 / 迁移 + 9 称号 + 拍照 + 明信片分享 + 空间面板 + 引导 + 设置全项 + 中英双语；离线 APK 与 WebXR 双启动；深链 / Intent | 全程 live；Slide 2/6；§3.3 主路径九步 | 现场真实走查全链路；深链直达；Q&A 打开 vibelab.yaml |
| 完成度（10） | 200/200 Vitest（今日实跑）；9 视觉基线 + 200+ CDP 断言；CI 三作业；APK 16 KB / R1001 / arm64；资产许可台账；诚实列出 T07/T31/F 区待办 | 2:42–2:52 Slide 7；Q3/Q4/Q9 | 展示 `evidence-test.png`；30 秒重跑 vitest；打开 CI / 契约 |
| 路演（10） | 本套件：逐秒脚本 + 提词手卡（§1）、8 页大纲与配图路径（§2）、真机步骤与 20 项兜底决策表（§3）、10 个技术向刁钻 Q&A（§4）、评分映射（本节）、彩排签字表（§7）与三档裁剪 | 全程；彩排 3 遍计时；三级兜底 | 按 §3.2 完成 T-1 / T-30 清单 |
| 准入门槛（连续 30 分钟无崩溃 / 卡死 / 数据丢失） | 持久化排行榜 / 称号 + 存档迁移测试 + 暂停 / 遮挡自动暂停静音（`visibilitychange` → `pauseForSystem`）+ T07 真机 30 分钟协议（0 崩溃 / 0 ANR 判据） | 2:42–2:52 诚实声明；Q9/Q10 | 赛前至少跑一轮 T07 并归档；现场闪退重开不丢存档 |

---

## 6. 配图与物料路径总索引（均已核对存在，2026-12-05）

**套件内归集图（deck 与兜底包直接使用，目录 `$KIT/docs/roadshow/assets/neon-coaster/`）**

| 用途 | 绝对路径 | 规格 / 内容 / 口径 |
| --- | --- | --- |
| Slide 1 主视觉 | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/neon-coaster/neon-1-rainline-city-1280x720.jpg` | 1280×720，雨线城桌面 WebGL 正式版实游；原创霓虹招牌清晰、无旧 IP 文字（申报核验副本） |
| Slide 2 城堡 | `.../neon-coaster/neon-2-arcane-castle-1280x772.jpg` | 1280×772，PICO Space Pro 窗口实游：墨绿车厢、金蜡烛、哥特拱桥、金色加速箭头 |
| Slide 2/3 潮汐 | `.../neon-coaster/neon-3-tidepost-postmarks-960x540.jpg` | 960×540，蓝潮洞 HUD 94 km/h / 1,320 分 / 邮戳 3/3 / +600 |
| Slide 1/8 宽横幅 | `.../neon-coaster/store-banner-wide-tidepost-arch-2560x1440.png` | 2560×1440，潮汐海拱第一人称（Vibe Lab landscape 正本） |
| Slide 8 方横幅 | `.../neon-coaster/store-banner-square-harbor-postman-1024x1024.png` | 1024×1024，归帆港奶泡邮差 / 灯塔 / 码头（square 正本） |
| 媒体原图 webp | `.../neon-coaster/media-rainline-city-desktop-1280x720.webp`、`media-castle-lanterns-headset-1280x772.webp`、`media-tidepost-postmarks-960x540.webp` | 与三张 JPG 同源的仓库原始 webp |
| 路线卡 | `.../neon-coaster/route-card-rainline-city.webp`、`route-card-arcane-castle.webp`、`route-card-tidepost.webp` | 站台卡片 / 背景当前正本（D-T17 实机渲染选卡帧） |
| 集成截图 19 张 | `.../neon-coaster/shots/01-station-rainline-zh-1280x720.png` … `19-forced-colors-glass-zh-390.png` | 无头 Chromium / SwiftShader 测试渲染基线，**非真机照片**；清单与复现命令见 `$NC/docs/iterate/shots/README.md` |

**`shots/` 逐张用途速查**：`01` 中文站台宽屏（雨线城选中）；`02` 英文 390 窄屏站台；`03` 潮汐暂停 + 明信片 / 拍照入口；`04` 拍照模式底栏；`05` 雨线城英文暂停（明信片按钮按轨道隐藏）；`06` 中文 MR 启动确认卡；`07` 中文排行榜空间面板；`08` 中文称号墙；`09` 中文路线地图；`10` 英文排行榜；`11` 空排行榜态；`12` 座舱暂停三大按钮（中文）；`13` 座舱设置二级页；`14` 英文暂停 + Resume 悬停；`15` 英文 VR 交接确认卡；`16` 英文 forced-colors 高对比 320×568；`17` 320 px 中文站台；`18` 骑行 HUD + Breach 充能（390）；`19` 390 中文 forced-colors 玻璃适配。

**源仓库与工程证据**

- 作品集成树：`/Users/ln/Developer/Personal/_wt/neoncoaster/integrate`（HEAD `629cef2aebea0922eca006c1d22c4e2c8b760f11`）
- 主检出：`/Users/ln/Developer/Personal/neon-coaster-xr`
- 文档：`$NC/README.md`、`$NC/docs/CONTEST_SUBMISSION_KIT.md`、`$NC/docs/iterate/PR_DESCRIPTION.zh-en.md`、`$NC/docs/iterate/shots/README.md`、`$NC/docs/iterate/contracts/`（16 份）
- 清单 / CI / 安卓：`$NC/android/vibelab.yaml`、`$NC/android/tools/check-vibelab.mjs`、`$NC/.github/workflows/ci.yml`、`$NC/android/app/src/main/AndroidManifest.xml`、`$NC/android/app/build.gradle.kts`、`$NC/android/app/src/main/kotlin/dev/neoncoaster/xr/`（MainActivity / NeonDeepLink / LocalGameHttpServer / ImageShare）
- 图标：`$NC/android/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png`、`$NC/android/app/src/main/res/drawable/icon_3d_layer_0..2.png`、`icon_3d_sdf_0..2.png`
- 素材署名：`$NC/game/public/assets/coaster-world/CREDITS.md`、`$NC/game/public/lucide/LICENSE.txt`
- Agent Skill：`$NC/skills/neon-coaster/SKILL.md`
- 本仓投屏工具：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/tools/spatial-cast/spatial_cast.swift`、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/internal/cast/cast.go`（`spacepro cast` 子命令）
- 生态矩阵：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PUBLISHED_REPOS.md`、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/clones/`
- 赛前生成（本套件目录下）：`.../assets/neon-coaster/repo-qr.png`、`evidence-test.png`、`rehearsal-3min.mp4`、`rehearsal-60s-highlight.mp4`、`fallback/`

**禁用 / 弃用素材清单（IP 清理，deck 与兜底包一律不得使用）**

- `$NC/docs/media/neon-coaster-xr-poster.png`、`neon-coaster-xr-arcane-poster.png`、`neon-coaster-xr-preview.webp`、`city-ride-headset.webp`、`coaster-station-headset.webp`、`desktop-escape-station.webp`：改名前捕获，画面烤入旧城市名称与路线卡旧名（含第三方作品年份字样）。
- `$NC/docs/iterate/evidence/D-T17/cards-after/` 下含旧路线字面量文件名的卡片帧；Release v0.1.0 的 banner 与 showcase 视频同为改名前资产。
- 任务点名的第三方 IP 名称与旧路线 id 字面量：本套件全文不出现，口播 / deck / 二维码落地页文案同样规避。

---

## 7. 彩排签字表（建议场控逐项打勾并记录时间）

- [ ] §1 全脚本计时 3 遍：第 1 遍 ____:____，第 2 遍 ____:____，第 3 遍 ____:____（目标 2:55–2:59）。
- [ ] 8 页 deck 在会场大屏比例下无溢出、最小字号可读、`assets/neon-coaster/` 配图路径全部可打开；PDF / PPTX 双份就位。
- [ ] 三级兜底各演练一次：A 真机窗口全流程 + MR 交接；B `rehearsal-3min.mp4` 可全屏播放且音画正常（含 MR 段）；C 离线图片包与 deck 在无网络 Mac 可打开。
- [ ] 20 项故障决策表至少演练 4 项：ADB offline 换 USB、键盘断连换鼠标 / 手柄、浏览器二次确认、MR 交接超时切视频。
- [ ] 预置核对：中文；雨线城选中；舒适暗角开；街机模式；首次引导已确认；WebXR 权限已预授权；音频已解锁；手柄 / 键盘电量与配对。
- [ ] 设备：头显电量 ≥80% / 接电、手柄电量、键盘电量与配对、USB 线与转接头、大屏输入源、U 盘备份。
- [ ] 证据命令输出截图与 HEAD `629cef2…`（或比赛当天最新提交）一致；`repo-qr.png` 可扫码打开仓库。
- [ ] 合规自查：deck / 手卡 / 视频 / 兜底帧无第三方 IP 名称与旧品牌素材；无「实测帧率 / 已完成 soak / 支持眼动捏合 / 有版号」类不实表述；`shots/` 帧标注为测试渲染。
- [ ] T07 真机验收至少一轮完成，报告归档（路径由机主按团队台账约定）；APK SHA-256 与构建提交记录在案。

*本套件由技术与生态叙事线生成，事实全部来自 neon-coaster-xr 集成树已交付代码、测试、CI 与物料（2026-12-05 实跑核对）；与 `$NC/docs/CONTEST_SUBMISSION_KIT.md` 的 02:35 产品镜头单互为补充，可按现场评委构成混用。*
