# GAME_MATRIX · 游戏矩阵与新游戏生产流水线

> 成文日期：2026-12-04。写入分支：`claude/takeover-board`（Claude 工作树 `pico-space-pro-kit-claude`）。
> 本文落实 `docs/handoff/GAPS_games-clones.md:183`（M06 第 4 项：建 `docs/GAME_MATRIX.md` 逐游戏状态卡）与 `docs/handoff/GAPS_games-clones.md:505` 的矩阵验收要求。
> 口径：每条事实尽量带出处（来源键 + 行号，或命令/URL）；2026-12-04 由本任务复跑的测试标注「本文复跑」；没有真机证据的项一律标 **待实测**。
> 脱敏：全文不含设备序列号、局域网 IP、个人姓名/联系方式、凭据，也不写用户主目录下的绝对路径；路径一律用仓库相对路径或同级仓名。

---

## 0. 引用约定

行内引用用「来源键:行号」。来源键对应路径如下（均为本机只读来源；本文只写本文件）：

| 键 | 路径（相对各自仓库根或同级目录） |
| :--- | :--- |
| `PORTFOLIO` | `docs/research/claude-brainstorm/PORTFOLIO.md`（本仓） |
| `MRG` | `docs/research/claude-brainstorm/mr-games.md`（本仓） |
| `VRG` | `docs/research/claude-brainstorm/vr-games-memes.md`（本仓） |
| `LEDGER` | `docs/CONTEST_LEDGER.md`（本仓） |
| `BOARD` | `docs/BOARD.md`（本仓） |
| `BACKLOG` | `docs/handoff/MASTER_BACKLOG.md`（本仓） |
| `GAPS-O` | `docs/handoff/GAPS_own-apps.md`（本仓） |
| `GAPS-G` | `docs/handoff/GAPS_games-clones.md`（本仓） |
| `LINT` | `tools/spatial-lint/src/rules.mjs`（本仓，30 条规则） |
| `DIGEST` | `/tmp/claude-takeover/understand/DIGEST_repos.md`（审计合并 Digest） |
| `N-README` | `neon-coaster-xr/README.md`（同级应用仓） |
| `N-YAML` | `neon-coaster-xr/android/vibelab.yaml`（同级应用仓） |
| `N-CK` | `neon-coaster-xr/docs/CONTEST_SUBMISSION_KIT.md`（同级应用仓） |
| `OC-README` | `pico-space-pro-kit/examples/orbit-courier/README.md`（**只读 Codex 检出**） |
| `EG-README` | `pico-space-pro-kit/examples/echo-garden/README.md`（只读 Codex 检出） |
| `PP-README` | `pico-space-pro-kit/examples/perspective-postcards/README.md`（只读 Codex 检出） |
| `MM-README` | `meme-museum-xr/README.md`（同级应用仓） |
| `MM-GDD` | `meme-museum-xr/docs/GDD.md`（同级应用仓） |
| `MM-NOTES` | `meme-museum-xr/docs/TECH_NOTES.md`（同级应用仓） |
| `MM-CREDITS` | `meme-museum-xr/ASSET_CREDITS.md`（同级应用仓） |
| `CATALOG` | `pico-asset-library/CATALOG.md`（同级本地 CC0 资产库） |
| `VS-YAML` | `vibelab-starter/vibelab.yaml`（同级 Vibe Lab 模板仓） |

路径前缀说明：`docs/`、`tools/`、`scripts/` 指本仓（Claude 工作树）根；`pico-space-pro-kit/...` 指同级的 Codex 只读检出（echo-garden、perspective-postcards 目前只存在于该检出的 `feat/white-spatial-starters` 分支，本工作树无此两目录，已用 `git ls-files` 核对）；`neon-coaster-xr/`、`meme-museum-xr/` 等指与两个 kit 检出同级的应用仓目录。

状态词：**可装机**＝有 APK 且有设备安装记录；**逻辑达标**＝测试/夹具复跑通过但缺头戴前台证据；**切片**＝Web 核心已落地、Android 未建；**提案**＝只有调研/计划。

---

## 1. 游戏矩阵总表（在册 5 个对象）

> 列按任务要求设置。单元格内为压缩证据，详细状态卡见第 2 节。设备证据基线为 2026-12-04 02:44 只读设备快照（`DIGEST:303-336`）、03:49 哈希对账装机批次（`GAPS-G:174-175`）与 04:20 台账 adb 复核（`LEDGER:7,208`）；本核查任务未再跑 adb，当前连接状态 **待实测**。

| 对象 | 品类 | 技术（WebXR 安卓宿主 / Spatial Compose / Unity） | 输入（凝视/手/手柄） | 单局/会话时长 | 内容量 | 舒适 | 资产与许可 | Vibe Lab 就绪（单应用仓？vibelab.yaml？） | 设备证据 | 状态 | 下一步 |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **Neon Coaster XR 霓虹过山车**（`neon-coaster-xr`，公开仓 Boulea7/neon-coaster-xr） | VR/MR 过山车街机：轨道射击、施法、集邮 + 4 模式 | **WebXR（Three.js r174 + TS/Vite）+ Android WebView 回环宿主**（包名 `dev.neoncoaster.xr`，回环 `127.0.0.1:18477`）；沉浸 VR/MR 可移交 PICO 浏览器；`tech_stack: webxr_android_hybrid`（`N-YAML:32`；`N-README:45,91-93`）。非 Compose/Unity | 6DoF 手柄射线+扳机/侧握；凝视+捏合（有 gaze 回退层，真眼动扩展未验）；桌面鼠标/触屏/键盘（`N-README:85,194-202`） | 单圈实测约 39–60 秒（雨线 59.9s/城堡 58.7s/邮路≈39s，`DIGEST:175`，本核查复跑 vitest 控制台输出同值）；含选线结算一局约 3–8 分钟（按圈速推算的估算，**待实测**）；展会精华圈设计 90 秒（`MRG:132`） | 3 条轨道 1163/1066/598 m、落差 143 m；4 挑战模式；本地排行榜 + 9 称号（`N-README:60-82`）；但排行榜/称号 UI 未接线（`GAPS-O:361`） | 动态防晕暗角可关、MR 坐姿透视座舱（`N-README:72-75`）、速度/G 遥测与上限（`N-README:71,86`）、XR 遮挡自动暂停静音（提交 `9c0630c`，`git log` 实测）；72–90fps 仅设计目标，**无头显持续帧率**（`N-README:73`） | 代码 MIT；Poly Haven CC0 海岸扫描有逐项 CREDITS 与重建脚本；Blender 自建车头；Three MIT、Lucide ISC 入包（`N-README:304-308`）；两张路线封面为无出处 AI 图被审计标红线（`GAPS-O:361`）；IP 改名未扫净（内部 ID `nightCity2077`、yaml tags 含 Cyberpunk）（`GAPS-O:361`；`BACKLOG:53`） | **是单一公开应用仓；`android/vibelab.yaml` 已存在且内容实**（V0.1.0 见 `N-YAML:23`、category Games 见 `N-YAML:18`、R1001/16KB 声明见 `N-YAML:40`，R1001/16KB CI 徽章见 `N-README:9-10`）；但 `videos: []`（`N-YAML:20`）、IP 词待清、Release 为 debug 签名（`GAPS-O:98`；`LEDGER:249`）；WebXR/混合壳能否走中国区赛道**待官方书面口径**（`PORTFOLIO:33,131`） | 机上 `dev.neoncoaster.xr` 0.1.0（02:23 快照映射 @`406e6be`，`DIGEST:323`）；03:46 三路线包 `9a0dff6e` 哈希装机但无启动记录（`GAPS-O:361`）；Release v0.1.0 展示片仅 10.3s 窗口面板、无沉浸双目；12-03 探针 `sessionEntered:false`（`GAPS-O:361`） | **最成熟游戏，可装机**；分支 `feat/station-boarding` HEAD `a82d811`（本文 `git log` 实测），改名提交 `b38d093` 已在分支；PR#1 OPEN（`LEDGER:209`）；本文复跑 `vitest run` = **44/44 通过** | T47 IP 扫净并合 main → T49 结算/排行榜接线与 8 项缺陷 → T48 画质/Perfetto → T50 用户窗口 90fps+SSQ+1800s soak → 补 Vibe 物料与非 debug 签名后由用户提交（`BACKLOG:53-56`；`LEDGER:249`）；眼锁竞速/梗巡游增量见 §3 P1 |
| **Orbit Courier 引力邮差**（kit 示例；Codex 检出 `examples/orbit-courier`，本工作树有同名旧副本） | 引力弹弓物理解谜 / 瞄准休闲 | **WebXR（零依赖原生 JS + Canvas 2D + 自研双眼立体星图）+ Android WebView 回环宿主**（包名 `dev.spacepro.orbitcourier`，SDK35/JDK17，`OC-README:43-51`） | 鼠标/触屏反向拖拽弹弓；XR 内手柄射线或捏合拖动；键盘滑杆/方向键；丢跟踪/断连/取消链有受控夹具覆盖（`OC-README:17-23,67`） | 单飞 5–10 秒/航线（`GAPS-G:176`）；首封约 5 秒签收（`OC-README:3`）；含回放/挑战一轮约 2–5 分钟（按单飞时长推算的估算，**待实测**） | 3 条邮路（潮汐港/双星潮汐/晨昏接力）；每线最近 3 回执 + 最快纪录，全档 ≤12 回执、32 KiB；OC1 好友挑战码带校验和并载入重仿真；URL 深链（`OC-README:27-33`） | 全程坐姿；星图固定眼前略低、桌面约 96 cm；无自动相机移动；碰撞/错过有文本预报（`OC-README:15,21`） | 代码与星图/声音原创随 Kit MIT；月面用 NASA LROC 颜色图 + LOLA 高程、本机 Blender 烘焙 116 KiB WebP；`ASSET_CREDITS.md` 是全矩阵许可台账范本（`OC-README:71`；`pico-space-pro-kit/examples/orbit-courier/ASSET_CREDITS.md`） | **否**：kit monorepo 内 example，无独立仓、目录内无 `vibelab.yaml`（本文 `find` 实测）；T53 首选抽取为独立公开仓（`BACKLOG:59,128`；`GAPS-O:353`） | 机上 `dev.spacepro.orbitcourier` 1.1 vc2 映射 `5e46f3f`（`DIGEST:327`）；03:49 哈希批次更新装机（`GAPS-G:174-175`，orbit 旧包 02:19→批次更新见 `GAPS-G:175`）；`OrbitSmokeRunner` 离屏 pass（`GAPS-G:174`）；受控 `xr-fixture.html` 复现 WebXR 两眼位姿（`OC-README:67`）；**无头戴前台实拍/头显视频**（`GAPS-O:448`；`GAPS-G:175`） | **逻辑达标**（DW-5，`GAPS-O:448,466`）；本文复跑 `node --test test/*.test.cjs` = **19/19 通过**；困在未合并 PR#1 的 examples 中 | T53 从 v0.3.0 tag/PR 合并后抽独立仓（不从 Codex 工作树拷贝）→ 中英 i18n、一键 build.sh、扩 6–8 航线/段位/轨迹卡（`GAPS-G:180`）→ 设备前台验收 + soak → 建 `vibelab.yaml` |
| **Echo Garden 回声花园**（kit 示例；仅 Codex 检出 `examples/echo-garden`，在 `feat/white-spatial-starters` 分支） | 记忆音乐 / 空间合奏（休闲、亲子、无障碍） | **WebXR（Three.js 0.174 ESM vendored + Web Audio HRTF 六合成音色 + WebXR Hand Input 可选）+ Android WebView 壳**（包名 `dev.picospace.echogarden`，SDK35/JDK21）+ 独立 smoke 模块；WebView 无完整 WebXR 时移交系统浏览器（`EG-README:31-44`；`DIGEST:95`） | 触屏点植物/演奏键；桌面点击或数字键 1–6；沉浸中手柄/手势射线选花 + 裸手指尖敲击身体前方两排虚拟琴键（5.5 cm 阈值）（`EG-README:13-16`；`GAPS-G:196`） | 9 句乐谱分初绽/潮起/合鸣三章、共 42 音（首句 2、1、3）（`EG-README:3`）；单句数十秒，完整九句约 5–10 分钟（估算，**待实测**） | 6 株固定位置植物（名称/编号/剪影/音色）；每句末自动编和声；自由演奏存最近 8 音；EG1 花谱码交换；localStorage + SharedPreferences 双存档（`EG-README:3,18`） | 可坐姿、场景固定无自动相机；开系统面板/离窗/结束会话即暂停乐句并停余音；静音时轮廓/编号/音序完整提示（静音通关已实测）；有 reduced-motion/quiet 开关（`EG-README:20`；`DIGEST:95`；`GAPS-G:196`） | 六植物/曲谱/六种合成音色/图标/远山水面原创随 MIT；Three r174 附 MIT；离线宿主沿用 Neon Coaster MIT 实现并附版权声明；无录音权限（`EG-README:39-44`） | **否**：monorepo example、无独立仓/yaml（本文 `find` 实测）；PORTFOLIO k22 建议新仓 `Boulea7/echo-garden-xr` + `stem-room-xr`（`PORTFOLIO:65`） | 机上 `dev.picospace.echogarden` 1.1 vc2（+ `.smoke` 1.0）（`DIGEST:325`）；1.1.2 包 03:49 装机、SHA `f6025b7a`（`GAPS-G:174`）；**`EchoGardenSmoke` 从未运行**（应输出 `ECHO_GARDEN_WEBVIEW_OK`）（`GAPS-O:448`；`GAPS-G:175`）；桌面 Ego 录像 15s（`GAPS-G:175`）；本文复跑 `node --test test/*.test.mjs` = **9/9 通过** | **逻辑达标**（DW-5）；应用内与 README 基本仅中文、无英文资源（`GAPS-O:389,392`）；无触觉、无帧率功耗数据（`DIGEST:95`） | 设备窗口跑 smoke + 真机九句通关/杀进程续档/谱码；补英文与语言切换；产品化为 `echo-garden-xr` 并按 §3 P5 加手机声部合奏；内容扩 18–24 句（`GAPS-G:180`） |
| **Perspective Postcards 借景邮票**（kit 示例；仅 Codex 检出 `examples/perspective-postcards`，同 feat 分支） | 视差解谜 / 摄影创作（文创、传播） | **WebXR（零依赖原生 JS + 自写 WebGL 每眼独立离轴投影）+ PWA（manifest + Service Worker 缓存）+ Android WebView 壳**（包名 `dev.picospace.postcards`）+ `PostcardSmokeRunner` androidTest（`PP-README:9-30`） | 单指/鼠标拖动取景、方向键+Shift 大步、空格拍照；WebXR 中头部移动视差 + 手柄扳机/浏览器捏合拍摄（`PP-README:15,21`） | 3 景（鲸落湾/橘帆港/苔原谷），每景约 2–4 分钟（估算，**待实测**）；三景 + 相册导出约 10–15 分钟（按单景估算累加，**待实测**） | 三座多深度纸雕景台拼图案；提示/撤销/重置；相册回看导出 **1600×1000** 带日期明信片 PNG；localStorage 严格校验（`PP-README:3,17`） | 核心机制是小幅头部移动；支持拖动整景与键盘坐姿解；无强制镜头运动；无音频（`PP-README:15,21`；`MRG:456`） | 三景/图标/纸雕轮廓/程序绘图/邮戳/代码原创随 Kit MIT；Android 回环服务器沿用 Neon Coaster MIT；Gradle Wrapper Apache-2.0；Kit/Neon 许可文本随 APK（`PP-README:34`） | **否**：example 形态、无独立仓/yaml；PORTFOLIO k29 计划抽成 `Boulea7/diorama-xr` 并补 `vibelab.yaml`/R1001/海报（`PORTFOLIO:51,177-185`） | 03:49 首装 `dev.picospace.postcards`（APK 2.3 MB）（`GAPS-G:174`）；受控 WebXR 夹具三组头姿、6 次立体绘制 `glError=0`（`GAPS-G:174`）；**`PostcardSmokeRunner` 未装/未运行**（`GAPS-O:448`）；桌面 Ego 录像 8.5s（`GAPS-G:175`）；本文复跑 `node --test tests/model.test.mjs` = **7/7 通过** | **逻辑达标**；Web 样式为示例最精致一档（`DIGEST:96`）；零真机交互验收；仅中文（`GAPS-O:389`） | 运行 PostcardSmokeRunner + 真机三景合拢→导出→回读 PNG；抽 `diorama-xr` 独立仓并补 Vibe 物料；接 `dibr-core` 任意图三层深度与茶几三点标定（§3 P3） |
| **Meme Museum 抽象名画馆 · 黄团修复师**（`meme-museum-xr`，独立仓，main 提交 `ecc4a46`） | 平静空间解谜：名画修复 + 原创梗萌物 | **Web 核心 M1**：原生 ES modules + vendored Three.js r174（MIT）+ `node:test` 纯逻辑；`python3 -m http.server` 静态运行（`MM-README:18-23,45-68`）；规划沿用 Echo Garden 式 Android WebView 回环宿主（Kotlin + Gradle 8.13/AGP 8.13.2/compileSdk35/minSdk32）（`MM-NOTES:55,624`）；**当前无 android/gradle/vibelab**（本文实测） | 统一指针+键盘+凝视 dwell 状态机（默认 600 ms，可调 400/600/800/1000）；设计目标纯 gaze-dwell 可通关；捏合/扳机/鼠标等价；手柄可选（`MM-README:25-28`；`MM-GDD:308-309,594`） | 每幅画 2–4 分钟完整循环；单次 1–2 幅约 3–8 分钟；六幅首通 18–25 分钟，可分 2–3 次（`MM-GDD:42-45`） | 6 幅公有领域名画 + 三类谜题（找黄团/拖拽碎片/顺序点亮）+ 画廊地图/证书墙/三星；M1 已含六画 catalog、三谜题核心、状态存档迁移、zh-CN/en-US i18n、CC0 音频 + 合成黄团叫声（`MM-README:8-14`；`MM-CREDITS:13`） | 默认坐姿眼高 1.50 m（`MM-GDD:561`）、画前 2.4 m 固定视点（`MM-GDD:99`）；站点传送 0.25 s 淡入、瞬间转向（`MM-GDD:570`）；无平滑移动/强制镜头（`MM-GDD:19`）；无失败/倒计时/惩罚（`MM-GDD:393`）；目标 72fps（`MM-GDD:21,580`） | 代码 MIT；6 画为 PD-Art 并逐 Commons 文件页核验（`MM-CREDITS:13,24-37`）；环境 HDRI/GLB/贴图/音频 CC0（Poly Haven/Kenney/OGA/Freesound）；`web/art/CREDITS.json` 44 条 + `tools/` 可复现抓取/处理/记账管线；黄团为原创角色（`MM-CREDITS:4,14-16,108`） | **部分**：独立单应用仓已建（2026-12-04 04:28 首个提交，本核查 `git log` 实测）；`LEDGER:211` 同日只读列目录复核尚记「无 git 仓」；但**无 APK、无 `vibelab.yaml`、无签名**（本核查列目录实测）；GDD 里程碑 M1–M3 排 7 周（`MM-GDD:1062-1068`）；台账定位 2027 届、不赶 12-19（`LEDGER:211,239`；`PORTFOLIO:205,274`）；`BOARD:42` W35 标「实现中」 | 无设备证据；仅有桌面 QA 截图 `docs/media/core-desktop.png`；本文复跑 `npm test` = **43/43 通过**（state/i18n/dwell/puzzle/catalog/audio 六套件） | **Web 核心切片**（M1 范围比 GDD 原 M1 更广）；谜题演出层与 Android/WebXR 打包待续（`MM-README:12-14`） | 按 `MM-NOTES` §9 搭 Echo 式 Android 宿主与 WebXR 接缝 → M2 六画修复演出/证书 → 桌面 Ego 多视角 QA → 用户窗口佩戴验收；作为 k24 旗舰瞄准 2027 届，赛期只复用其许可流程与梗内容库（`PORTFOLIO:205`） |

**矩阵读数**：五个对象覆盖三种技术形态（4 个 WebXR+Android 混合壳、1 个纯 Web 核心）和五类品类（过山车街机、物理解谜、音乐记忆、视差创作、名画解谜）；输入全部按「凝视/手/手柄/桌面」多源降级设计，但**没有一个对象完成头戴前台 + 双目帧率 + 30 分钟 soak 的完整设备验收**（`GAPS-O:448,452`；`LEDGER:116`）。

---

## 2. 逐游戏状态卡（钩子、关键证据、缺口）

### 2.1 Neon Coaster XR —— 矩阵中唯一「单仓 + yaml + Release + 真机安装」的游戏

- **30 秒钩子**：143 m 霓虹垂直俯冲中瞄准击爆巡逻无人机、叠 ×8 连击；或在月光城堡挥魔弹驱散幽灵；或在蓝潮洞盖满三枚邮戳（分镜已写好 02:35 实机片单，`N-CK:34-42`）。
- **已验证**：三路线几何与物理由审计控制台实测（`DIGEST:175`）；44/44 Vitest 本文复跑；CI 含 Node typecheck/test/build 与 Gradle test/lint/APK/16KB/R1001 断言（`N-README:292`；`GAPS-O:461`）；R1001 三层图标与 16 KB 对齐有 CI 与徽章（`N-README:9-10,93`）；CC0 素材闭环（`N-README:51,306`）。
- **硬缺口（按优先级）**：① IP 公开面未扫净（T47，`BACKLOG:53`；`GAPS-O:364`）；② 结算/排行榜数据层完整但 UI 零引用（T49，`GAPS-O:361`）；③ 真机 90fps/SSQ/soak 全缺（T50，`BACKLOG:55`）；④ 沉浸 VR/MR 无成功会话证据（`GAPS-O:452`）；⑤ Release 签名为 debug 证书（`GAPS-O:98`）；⑥ 画质被所有者评「确实很屌，但是太简陋了」（`GAPS-O:361`）。
- **赛事定位**：金陀螺「年度最佳 VR/AR 新游」12-06 截止需用户本人决定（`LEDGER:145`）；中国区 12-19 包的赛道形态（WebXR/混合壳是否被接受）待官方书面口径（`LEDGER:209`；`PORTFOLIO:131`）。

### 2.2 Orbit Courier 引力邮差 —— 工程严谨度第一的示例，最快独立成仓

- **30 秒钩子**：反向拉得越远初速度越大，虚线预报航线；第一封邮件已瞄准好，点投递约 5 秒签收；第三站沿轨道巡航、挑战码可发给朋友复现（`OC-README:3,31`）。
- **已验证**：预报与飞行共用每秒 120 步软化引力积分，三条通关航线分别在第 573/742/743 步抵达且预报/实飞样点逐点一致，被测试钉死（`OC-README:69`；`GAPS-O:466`）；挑战码带校验和（`OC-README:31`）；19/19 node 测试本文复跑；APK 约 3.0 MB、OrbitSmokeRunner 离屏 pass（`GAPS-G:174`）。
- **硬缺口**：内容量小（3 关、单飞 5–10 秒，`GAPS-G:176`）；无音乐；XR 内 Canvas 手绘按钮精致度弱（`DIGEST:94`）；无真机 WebXR 验收；无英文；无独立仓/Release/yaml。
- **定位**：T53 首选抽取对象（完成度最高，`BACKLOG:59`）；也是 k27 赛博快递的物理母体（`VRG:366,390`）。

### 2.3 Echo Garden 回声花园 —— 无障碍与空间音频最实的示例

- **30 秒钩子**：六株花在水上乐园围成一圈，先听花开顺序再按同序回奏；第一句「月莲、铃兰、蓝晶（2、1、3）」，静音也能靠轮廓和编号通关（`EG-README:3`）。
- **已验证**：9 句 42 音、EG1 谱码、双存档、错音保留前缀（`GAPS-O:466`）；HRTF 音位随 XR 相机更新、裸手指尖敲击 + 控制器双路（`GAPS-G:196`）；WebGL 失败有 `installFlat()` SVG 降级（`DIGEST:95`）；Android 壳 93 行、回环 origin 限定、JS 桥参数正则白名单、按浏览器包名移交（`DIGEST:95`）；9/9 测试本文复跑；机上 1.1 vc2 包在（`DIGEST:325`）。
- **硬缺口**：smoke 从未运行（`GAPS-O:448`）；仅中文；无触觉；Three 场景无帧率/功耗；Playwright 未覆盖（`DIGEST:95`）；内容量 9 句偏小。
- **定位**：k22 合奏/分轨乐队的母体（`PORTFOLIO:65`）；其 Android 宿主是 Meme Museum 指定的移植模板（`MM-NOTES:13,624`）。

### 2.4 Perspective Postcards 借景邮票 —— 传播相最强的示例，k29 的母体

- **30 秒钩子**：移动视点让鲸落湾的三件纸雕拼成鲸尾、橘帆港拼成帆船、苔原谷拼成狐狸；拍好后转到侧面看它们原来相隔多远；导出 1600×1000 明信片（`PP-README:3,17`）。
- **已验证**：三景深度投影与重投影误差判合拢、PNG 导出校验（`GAPS-O:466`）；受控 WebXR 双眼夹具无 glError（`GAPS-G:174`）；PWA + Service Worker 离线缓存、零权限（无账户/远程素材/摄像头/录音，`PP-README:23`）；样式为 Web 示例最精致一档（`DIGEST:96`）；7/7 测试本文复跑；03:49 已首装（`GAPS-G:174`）。
- **硬缺口**：androidTest 未运行、零真机交互；无音频/触觉；仅中文；SW 缓存手工维护（`DIGEST:96`）；三景内容量小。
- **定位**：PORTFOLIO Top6 之 k29「借景微缩与破屏摘物剧场」的直接母体，计划抽独立仓 `Boulea7/diorama-xr`（`PORTFOLIO:177`）。

### 2.5 Meme Museum 黄团修复师 —— 规格最完整、工程刚起步的 2027 候选

- **30 秒钩子**：原创黄色萌物黄团把六幅名画恶搞（蒙娜丽莎肩上探出大黄团、星月夜漩涡被打乱、呐喊者被贴涂鸦），玩家用凝视/捏合把画修回原样，集齐六张证书（`MM-README:4-6`；`MM-GDD:91-176`）。
- **已验证（本文复跑 + 仓内证据）**：43/43 node 测试通过；六画 PD 许可逐文件页核验并留元数据（`MM-CREDITS:24-37`）；44 条素材清单经脚本断言字段与路径（`MM-CREDITS:108`）；GDD 含 20 节（§10 相机与舒适度、§17 30 分钟 Soak、§18 验收清单、§19 法律与资产合规）与可调参数表（`MM-GDD:308-334,557-581`）；TECH_NOTES 含 WebXR 接缝、持久化、Android 宿主移植方案（`MM-NOTES:13-17,622-648`）。
- **硬缺口**：无 Android 工程/APK/yaml；M1 之后的谜题演出、六画完整内容、真机表现均未做；无任何设备证据；仓库刚初始化（单提交）。
- **定位**：`BOARD:42` W35 在途；台账明确不进 12-19、瞄准 2027 届（`LEDGER:211,239`；`PORTFOLIO:274`）；赛期让 k23/k29 复用其 `ASSET_CREDITS.md` 许可流程与梗内容库（`PORTFOLIO:135,205`）。

---

## 3. 拟议新游戏矩阵（来自 PORTFOLIO 45 方向簇中的游戏簇）

> 排名/分数取自 `PORTFOLIO:44-90` 总排名表（赛事/影响/杠杆各 0–9，总分 27）；玩法与 MVP 取自领域详案。所有拟议对象当前**均无独立仓、无 APK、无设备证据**，时长/帧率/判定全部 **待实测**。

| # | 方向（PORTFOLIO rank / 分） | 品类 | 技术路线 | 输入 | 单局时长 | 12-19 砍后内容范围 | 舒适要点 | 资产与许可 | Vibe Lab 就绪 | 状态与下一步 |
| :-- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| P1 | **霓虹过山车家族扩展**：Neon Gaze Rally 眼锁竞速 + 梗界巡游 + Coaster Comfort（rank 2，26；k23） | 眼锁街机/梗巡游 | 同 `neon-coaster-xr` WebXR 混合壳；真眼动先做 Day0 探针，不通则头瞄基线（`MRG:130,147`） | 凝视 0.15s 锁定 + 捏合/扳机开火或挥手；手柄射线完整回退；手势门判定（`MRG:122-123`；`VRG:126-127`） | 单圈 1–2 分钟（`MRG:124`；`VRG:128`）；90 秒精华圈 | 眼锁最短赛道 1 条 + 第一条原创中文梗轨道；beat map 数据驱动（`PORTFOLIO:105,129`） | 舒适学院分级、暗角三档、速度/G 上限记忆、5/15/30 分钟提醒（`MRG:121,132`）；真机 A/B 待实测 | Kenney `coaster-kit`/`racing-kit` CC0 + Quaternius + 原创黄团；音乐原创/CC0，不采样真实梗原声（`VRG:134,137,152`） | 复用 neon 单仓与现有 yaml，增量后更新；IP 词先清 | **Top6 赛事线第 2 位**；第一周 B1–B4（`PORTFOLIO:129-133`）；先合分支出 Release、眼锁切片可玩、舒适三项真机 A/B、问官方 WebXR 口径 |
| P2 | **Laser Grid Party 激光穿越 + PhonePads 指挥台**（rank 4，24；k19） | MR 派对/身体穿越 | WebXR `immersive-ar` 优先（复用 neon 包装/脚本）或 Spatial Compose + Sense Mesh；Go 房间中继 + 扫码手机 PWA（`MRG:176,200`；`PORTFOLIO:155`） | 裸手 26 关节碰撞（头位主判）+ 凝视摆节点 + 捏合；手柄射线降级；手机零安装指挥台（`MRG:169,177`） | 60 秒学会、单局计时冲三星；热座接力（`MRG:162`） | 只做 Laser Grid 单玩法 + PhonePads；2–6 层激光、三档难度、热座计分、固定 2 米平面锚定（`PORTFOLIO:153`；`MRG:184-186`） | 建议 3×4 m 安全区与边界提示、碰撞体 ±8 cm 膨胀 + 100 ms 确认窗、茶几缩小坐姿模式（`MRG:167,178,194-195`） | 激光/音效程序化为主；CC0 音频；中文关卡原创；机制不受版权保护、美术原创（`MRG:197`） | 无仓无 yaml；建议新仓 `laser-party-xr` + `phone-companion`（`MRG:200`；`PORTFOLIO:149-159`） | **Top6 第 4**；设备/多人依赖最重，排两个周末窗口；12/13 前裸手不稳则降级手柄+手机按键版（`PORTFOLIO:153,159`） |
| P3 | **Diorama 借景微缩与破屏摘物剧场**（rank 6，24；k29） | MR 创意/视差剧场 | 母体 postcards 的 WebGL/PWA + Android 壳；独立仓 `Boulea7/diorama-xr`；原生 Spatial 多窗 + tracing-table 三点标定 + `dibr-core` 深度分层（`PORTFOLIO:177-179`） | 现有拖动/拍照；新增 GazeDrop 式凝视选主体 + 捏合摘物（`PORTFOLIO:179`） | 单景 2–4 分钟；三景过 30 分钟 soak（`PORTFOLIO:181`） | 三景纸雕产品化 + 5 张 CC0/自有图深度分层 + 明信片/9:16 短片导出 + 15 秒摘物原型（`PORTFOLIO:181`） | 坐姿可拖台；茶几锚定需真实桌面标定，稳定性 **待实测**（`PORTFOLIO:183`） | 现有原创素材 + CC0/自有照片；`dibr-core` 带 MiDaS（MIT/Apache）许可与模型预置（`PORTFOLIO:221`） | 母体有 APK 与装机记录但无独立仓/yaml；F1 补 yaml/R1001/海报/签名 | **Top6 第 6**；第一周 F1–F5（`PORTFOLIO:179-183`）；WebView/离线形态赛道口径与 P1 合并问询 |
| P4 | **DrawSpace 空间画猜 + WallTag 墙绘大战**（rank 15，22；k20） | MR 派对创作/你画我猜 | Spatial Compose 6.3.4 + Sense `PlaneTrackingManager`/三点标定；Go `mrplayd`（建议 `:9600`）+ 手机抢答 PWA；`spacepro cast` 投屏（`MRG:82-84,407`） | 捏合按住喷涂（One-Euro 平滑 + 射线-平面求交）、凝视选词/换色、手柄高精度；手机抢答投票（`MRG:75-76,400`） | 每轮 60–90 秒；五局一局（`MRG:77,393`） | v1 单墙画布 + 五类词库各 60–100 词；WallTag 4 色 3 笔刷 + 90 秒对战/协作（`MRG:85,90-92,415-417`） | 单轮 ≤90 秒防抬手疲劳；提供茶几桌面画布模式；笔刷大不可细（`MRG:104,426`） | 笔画/词库原创；CC0 图标音效；虚拟颜料无真实破坏（`MRG:430`） | 无仓；建议 `Boulea7/drawspace-xr` + 公共层 `mrplay-kit`（`MRG:107`；`PORTFOLIO:60`） | 不在 Top6 首批；`mrplay-kit` 第二周随 k19/k20 抽取（`PORTFOLIO:223`）；赛期可做薄切片 |
| P5 | **Echo Garden Ensemble 回声合奏 / Stem Room 分轨乐队**（rank 20，21；k22） | 空间音乐/多人合奏 | WebXR + Web Audio 精确调度 + 回合制 `mrplayd` 手机声部；可演进 Spatial Compose（`MRG:315-318`） | 凝视植物 dwell + 捏合/扳机发音；裸手指尖；手机各认领一株（`MRG:306-309`） | 定位 15 分钟派对/亲子局（`MRG:334`）；乐句 3–5 音 | 6 株→加音生长；五声音阶保证和谐；一首歌拆四轨光雕塑（`MRG:310`；`PORTFOLIO:65`） | 坐姿、回合应答规避多设备时钟同步；静音凭脉冲可玩（`MRG:307,327,333`） | 程序化五声音阶 + Kenney CC0 击音；**不用版权曲/梗曲**（`MRG:337`；`PORTFOLIO:245`） | 母体 echo 有机上包；无独立仓/yaml；建议 `Boulea7/echo-garden-xr`、`stem-room-xr`（`PORTFOLIO:65`） | 提案；echo 产品化（§2.3）后的多人增量；手机伴侣层与 P2 共用 |
| P6 | **Meme Beat 摇光舞池 + Neon Slash 霓虹斩击**（rank 23，20；k25） | 裸手节奏音游/斩击 | WebXR/Three + `AudioContext` 时钟 + 共享 `rhythm-core`；若冲 Unity 赛道再做 Unity 6 + PICO XR 移植（`VRG:180,228,231`） | 裸手 26 关节速度/方向判定；手柄双光刃完整回退；凝视仅菜单与精英过载锁定（`VRG:173,222`） | 单局 60–90 秒（`VRG:185`）；Neon Slash 短曲 2–3 分钟（`VRG:250`） | MVP 各 3 首原创曲/三难度；三轨方向音符；眼锁过载 + 4 符号黑客门（`VRG:171,236-238`） | 坐姿手部模式、强闪 <3Hz 或低闪烁开关、1.5 m 挥臂空间提示、休息提醒（`VRG:175,185,203`） | 音乐全部程序化或 Kenney `music-jingles`/`digital-audio`/`sci-fi-sounds` CC0；「科目三」只作通用舞步词汇、不做商品名/不采样（`VRG:183,201`） | 无仓；建议 `meme-beat-xr`、`neon-slash-xr`（`VRG:206,252`） | 不在 12-19 Top6；台账储备候选（`LEDGER:217`）；裸手快速挥动漏判风险 **待实测**（`VRG:199`） |
| P7 | **Neon Courier 赛博快递 + Night City Protocol 黑客解谜**（rank 36，18；k27） | 反重力飞行配送/凝视解谜 | WebXR/Three；复用 orbit 120Hz 扫掠碰撞与 neon 样条压弯（`VRG:366`） | 头/视线控向、捏合加速、头位 roll 压弯；手柄摇杆；凝视锁端口（`VRG:358`；`PORTFOLIO:81`） | 短单 3–5 分钟（`VRG:353,369`） | MVP 三单（拉面/芯片/黄团玩偶彩蛋）+ 岔路抉择 + 四类逻辑门（`VRG:357`；`PORTFOLIO:81`） | 第三人称尾随骑手稳定参照、暗角、速度档、FOV 不突变、坐姿可玩（`VRG:369,384`） | Quaternius `cyberpunk-game-kit` 等 CC0 + cyber-fan 素材；城市/角色/音乐全原创；**必须去除 Night City/2077 商标**（`VRG:367,387`；`PORTFOLIO:241`） | 无仓；建议 `neon-courier-xr`、`night-city-protocol`（`VRG:390`） | PORTFOLIO §5.1 要求改名去 IP 后只保留窄切片；载具驾驶代码可并入 k23 家族（`PORTFOLIO:241`） |
| P8 | **雾堡魔法学院（画咒解谜单切片）**（rank 40，17；k26） | 骑扫帚飞行 + 空中画符 | WebXR/Three 复用 neon 样条/能量物理/暗角；`$1` 手势识别或自写方向特征（`VRG:274-275`） | 头向领航 + 身体倾侧压弯、捏合/扳机加速；裸手画圆/Z/三角符，手柄法杖等价（`VRG:267-268`） | 三节课各数分钟；MVP 一条航线 6 环门（`VRG:269,282,295`） | 三部曲砍除；最多做彻底原创命名的「画咒解谜」单切片（`PORTFOLIO:240`） | 扫帚柄/前掠视角静止参照、坐姿默认、三档速度暗角、5 名新手量表（`VRG:278,293`） | Quaternius 奇幻包 CC0 + 程序化哥特；**禁用霍格沃茨/哈利波特名称、学院名、咒语与标志性美术**（`VRG:292`；`PORTFOLIO:240`） | 无仓；`broom-academy-xr` 仅提案（`VRG:298`） | 本届不立参赛包（`PORTFOLIO:240,276`）；赛后种子 |
| P9 | **山海经桌面塔防 + 手影洞窟**（rank 27，19；k21；含 `MRG` Top5 g05） | MR 茶几塔防 / 手影光影解谜 | 塔防：Spatial Compose + Stage/多 Subwindow + Sense 桌面锚定、Kotlin 固定步长（`MRG:361-362`）；手影：原生手部关节 + 墙面投影 IoU 匹配，WebXR 先原型（`MRG:268,293`） | 凝视选塔 + 捏合放置（格位吸附/落点预览）；手影用 26 关节；手柄「拼影」降级（`MRG:353-356,271`） | 塔防 10 波约 10–15 分钟（`MRG:357,379`）；手影每幅稳定保持 1.5s（`MRG:262`） | 塔防 MVP 1 图 3 塔 10 波（`MRG:369`）；手影 MVP 3 关（九尾狐/烛龙/精卫）（`MRG:277`） | 茶几锚定坐姿；InstancedMesh/对象池控同屏；手影走风格化发光剪影规避 VST 融合问题（`MRG:381,269`） | Kenney 基础包 CC0 + 原创山海经形象/线描，不临摹文物（`MRG:362,270,289`） | 无仓；建议 `shanhai-defense-xr`、`handshadow-cave-xr`（`MRG:385,293`） | PORTFOLIO 只保留茶几塔防 + 凝视选塔窄切片（`PORTFOLIO:276`）；`GAPS-G:182` 把《手影洞窟》列为新品流水线首选 |

**拟议线的取舍**：12-19 赛事交付线（Top6，`PORTFOLIO:98,189-198`）中，游戏相关为三个簇：P1（k23）、P3（k29）与 k19 派对线（即 P2 的 Laser Grid + PhonePads，`PORTFOLIO:149,153`）；其余 k32/k16/k28 为非游戏项。P4–P9 进入赛后路线图或 2027 届。所有拟议游戏共用同一套底座（CC0 库、Web 测试、Android 壳、spatial-lint、soak、Vibe 模板），见第 5 节。

**IP/内容红线（立项即遵守）**：不使用 2077/Night City/Netrunner、霍格沃茨/哈利波特、奶蛙/奶龙等现成 IP 名称与美术；梗曲/商业音乐不内置，只用原创/程序化/CC0 音频（`PORTFOLIO:239-248`；`VRG:559-597`）；名画用 PD-Art 并按发行地区复核（`MM-GDD:165`）。

---

## 4. 横向判断：成熟度、共性缺口与可复用底座

### 4.1 成熟度排序（按「可提交包」距离）

1. **Neon Coaster**：唯一有独立公开仓、`vibelab.yaml`、Release、CI 全绿、44 测试与真机安装记录的游戏；距离参赛包差 IP 扫净、结算 UI、签名、真机帧率/soak 与成片（`GAPS-O:358-370`；`LEDGER:249`）。
2. **Orbit Courier**：逻辑与测试最严谨（19/19 本文复跑）、机上有 1.1 vc2 包；差独立仓化、英文、内容加深与前台验收；T53 是扩充游戏矩阵最快路径（`BACKLOG:128`）。
3. **Echo Garden**：交互与无障碍设计最实（HRTF + 裸手 + 静音通关 + 双存档），机上有包；差 smoke 运行、英文、前台验收与独立仓。
4. **Perspective Postcards**：完成度与传播相高、PWA/导出闭环完整、03:49 已首装；差 androidTest 运行、真机交互与独立仓（k29 已给产品化路径）。
5. **Meme Museum**：GDD/资产/测试/许可流程最规范且 43 测试本文复跑，但代码只到 Web M1、无 Android；按台账走 2027 届（`LEDGER:239`）。

### 4.2 五个对象的共性缺口

- **设备验收层全空**：全机无任何 1800 秒 soak 报告（`LEDGER:116`）；EchoGardenSmoke 从未运行、PostcardSmokeRunner 未装/未运行，OrbitSmokeRunner 仅审计时离屏/后台 pass、未在当前包复跑（`GAPS-O:448`；`GAPS-G:174-175`；DoD 表第 7 行同口径）；无一款有头戴原生分辨率前台实拍或双目帧率数据（`GAPS-O:347,452`）。
- **签名与发布工程弱**：已核查的公开应用仓中 GazeDrop/NetSight/Neon 的 release `build.gradle.kts` 显式 `signingConfig = signingConfigs.getByName("debug")`（Neon 实测 `neon-coaster-xr/android/app/build.gradle.kts:43`），HoloVoice Release 资产为 unsigned；各仓无自有 keystore、无 release workflow、发版靠手工（`GAPS-O:98`；`LEDGER:228,249`）。
- **i18n 不对等**：echo/postcards/tracing 应用内与 README 基本仅中文，六个旗舰示例 README 无英文版（`GAPS-O:389`）。
- **赛道口径未定**：WebXR/混合壳能否投中国区 Spatial Kotlin/Unity/OpenXR 赛道需主办方书面答复；Vibe Lab 只收 Android Spatial/Unity GitHub 仓库（`PORTFOLIO:33`）。
- **内容量偏短**：三件套均为 3–9 关/句/景的短局小品，M06 关闭标准要求除 Neon 外至少 3 款游戏各有 ≥10 分钟可玩闭环 + 真机视频 + Release APK（`GAPS-G:186`）。
- **硬件输入未齐**：审计快照时无独立物理 6DoF 手柄节点、tracker-harness 回执手柄未配对（`GAPS-G:199`）；裸手/眼动精度均待佩戴调参。

### 4.3 可直接复用的底座（不要重复造）

| 底座 | 已有证据 | 游戏复用点 |
| :--- | :--- | :--- |
| 回环 WebView 宿主 + smoke/androidTest 模式 | orbit/echo/postcards/neon 四套同构；Echo 壳被 MM-NOTES 指定为模板（`MM-NOTES:624`；`DIGEST:453`） | 所有 Web 核心游戏的 Android 宿主 |
| 本地 CC0 资产库 | `pico-asset-library` 3.8 G、8 份 manifest 共 23,791 条记录、CC0 家族占 97.2%，含过山车/赛博/奇幻/博物馆/音频/图标专题（`CATALOG:7-9,25`） | 第 5 节阶段 1 的唯一首选来源 |
| 许可台账管线 | Meme Museum `tools/build_credits.py` + `CREDITS.json` + `ASSET_CREDITS.md`（`MM-CREDITS:4,108`）；orbit `ASSET_CREDITS.md` 范本（`GAPS-O:245`） | 每款游戏的素材合规交付物 |
| `spacepro xr` QA 命令 | `soak-test`、`capture-shot/capture-video`、`perfetto`、`openxr-probe`（`LEDGER:266`；`DIGEST:78`） | 阶段 4 设备验收 |
| `spatial-lint` 30 条规则 | 含 Manifest/A11y/人体工学/Android/R1001/VibeLab/16KB/WebSpatial 规则（`LINT:22-341`；`GAPS-O:469`） | 阶段 3/5 门禁 |
| `scripts/zero-leak-audit.sh`、`scripts/verify-all-repos.sh` | zero-leak 58 行；verify-all-repos 876 行跨 8 仓 build/test/lint/16kb/审计（`DIGEST:106`） | 提交前脱敏与跨仓回归 |
| `vibelab-starter` 模板 | JDK17/Gradle 8.13/AGP 8.13、SDK35/min32、arm64-v8a、16KB、R1001、多窗；含 `make_icon.py`/`make_poster.py`/`rename_package.py`/`vibelab_check.py`（`VS-YAML:31,82-97`；`vibelab-starter/tools/`） | 原生 Spatial Compose 新仓与 Vibe 物料 |
| GazeDrop 眼锁/dwell/同意流 | 1.0s 对视锁定、dwell、+40dp Z 门禁已合入（`PORTFOLIO:220`） | P1/P3/P4 的凝视交互与 `gaze-kit` 抽取母体 |
| kit 深度/标定示例 | stereo-viewer MiDaS+DIBR 真机 22.75fps 切片（`GAPS-O:446,464`）；tracing-table 三点标定 14 测试（`GAPS-O:447,465`） | P3 `dibr-core`、P4/P9 桌面标定 |

---

## 5. 推荐生产流水线（新游戏六阶段）

总流程：

```text
阶段0 设计文档(GDD) → 阶段1 本地 CC0 库选料+许可台账 → 阶段2 Web 核心+node 测试
→ 阶段3 Android 宿主(WebXR 混合壳 / Spatial Compose / Unity) → 阶段4 设备验收
→ 阶段5 Vibe Lab 提审 → 证据回写本矩阵与 CONTEST_LEDGER
```

原则（来自组合决策）：平台件只在第二个使用方出现时才抽包；每个库必须有第一个真实使用方（`PORTFOLIO:214`）；不做无主底座。大量廉价代理做扇出编码与自测，关键渲染/协议/评审用强模型（`PORTFOLIO:36`）。

### 阶段 0 · 立项与设计文档（0.5–1 天）

- **产出**：一份 GDD，至少含：一句话钩子与 30/60 秒成片脚本、核心循环、单局时长与内容量、输入三源（凝视/手/手柄）与降级链、舒适度方案（坐姿/传送/暗角/速度档/闪烁）、资产清单与许可、验收 DoD（含 30 分钟 soak）、里程碑。结构可直接参照 `meme-museum-xr/docs/GDD.md`（20 节，参数表 `MM-GDD:308-334`、舒适度 `MM-GDD:557-581`、里程碑 `MM-GDD:1062-1068`）。
- **立项闸门**：入 `docs/BOARD.md` 与 `docs/handoff/MASTER_BACKLOG.md`（T54 已定义「CC0 素材新游戏 72h 垂直切片」标准：10 分钟可玩、白玻璃 UI、zh 默认、五输入降级、lint 0 警、CI 绿、真机录屏；新仓需用户授权，`BACKLOG:60`）。
- **产品底线**：中文默认、生产质量、真实数据（无后端时用本地真实协议数据或明确标注的合成语料）、每个方向必须能产出可传播成片（`PORTFOLIO:34`）。
- **IP 预审**：命名与美术先过第 3 节红线表；商标性词汇只进非商用学习分支（`GAPS-G:151,163`）。

### 阶段 1 · 资产 sourcing：本地 CC0 库优先（0.5–1 天）

- **首选来源**：同级 `pico-asset-library`（3.8 G、23,791 条 manifest 记录、97.2% CC0 家族，`CATALOG:7-9,25`）。按品类直接取：
  - 过山车/竞速/载具：`kenney/coaster-kit`（6 系 183 GLB）、`kenney/train-kit`、`kenney/racing-kit`、`kenney/marble-kit` 与过山车音效专题 `audio/freesound/roller-coaster/`（`CATALOG` §1）。
  - 赛博/霓虹：`quaternius/cyberpunk-game-kit`（CC0）、Poly Haven 夜景 HDRI/材质、`cyber-fan/` 霓虹 SVG 与照片（注意其中 CC-BY/Pexels/Unsplash 各有义务，`CATALOG:25` 与 §2.1 表）。
  - 奇幻/魔法/山海经：`quaternius/` 奇幻包（Fantasy Props、Characters Fantasy Races、Animated Knight 等已在库，`GAPS-G:143`）；山海经形象坚持原创矢量/低模（`MRG:270`）。
  - 博物馆/画廊：`polyhaven/` §11 博物馆专题（6 套 HDRI、墙面地面材质、画框/雕塑/家具）与 `audio/` 博物馆画廊主题（`CATALOG:3,21,108-112`）。
  - 音乐/节奏：`kenney/music-jingles`、`kenney/digital-audio`、`kenney/impact-sounds` 与 `audio/` 中 175 个 CC0 音频；43 个 CC-BY 文件必须署名（`CATALOG:21,25`）。
  - UI/图标/字体：`fonts-icons/`（Lucide ISC、Phosphor/Tabler MIT、Material Symbols Apache-2.0、6 个 SIL OFL 字体族，`CATALOG:22,25`）。
- **许可动作（强制）**：只取 manifest 中许可明确的文件；CC0 自愿致谢、CC-BY/OGA-BY 必须按 `LICENSE_NOTES.md` 文本署名；逐资产登记到仓内 `ASSET_CREDITS.md` + 机器可读 `CREDITS.json`（字段 path/title/author/source_url/license/modifications/size_bytes，范本 `MM-CREDITS:4`）；优先用脚本化管线（抓取/处理/记账可复现，`meme-museum-xr/tools/` 六个脚本）。
- **红线**：不下载来源不明的写实 AI 封面（Neon 两张无出处 webp 的教训，`GAPS-O:361,365`）；不内置版权音乐/梗原声；私有已购组件未审计前不引用（`GAPS-O:240`）。
- **脱敏**：资产入库前过 `bash scripts/zero-leak-audit.sh`（`DIGEST:106`）。

### 阶段 2 · Web 核心 + node 测试（2–4 天，Haiku 扇出主力）

- **架构 seam**：纯逻辑模块（状态/存档/规则/谱面/dwell 状态机/i18n）不 import DOM/three，可直接 `node --test`；渲染层（Three/Canvas/WebGL）与输入层薄封装。范本：Meme Museum `web/state.mjs`、`puzzle.mjs`、`dwell.mjs`、`i18n.mjs` 与 `test/` 六套件（`MM-README:32-41,45-68`）；Orbit 的积分器与预报同模型、数值被测试钉死（`OC-README:69`）。
- **测试命令（零依赖优先）**：
  - `node --test test/*.test.mjs`（meme/echo 形态；本文复跑 meme 43/43、echo 9/9）；
  - `node --test test/*.test.cjs`（orbit 形态；本文复跑 19/19）；
  - TS + Three 项目用 `npm run typecheck && npm test && npm run build`（neon `game/package.json`；本文复跑 44/44）。
- **必测项**：存档 schema/迁移与损坏恢复、i18n key 对等、输入降级（丢跟踪/断连/取消）、核心数值（步点/判定窗/难度）、素材清单完整性。
- **桌面自测**：静态服务 + 浏览器/Ego Lite 无头 QA（用 `pico-ego-qa` 技能无头运行、独立 QA 目录与 mock-keychain；PICO 浏览器 QA 约定写在 Codex 只读检出根 `pico-space-pro-kit/AGENTS.md`，入口为其 `skills/pico-ego-qa/SKILL.md`，本工作树无 `AGENTS.md`）；WebXR 用受控 fixture（参照 `examples/orbit-courier/test/xr-fixture.html`，`OC-README:67`）。
- **i18n**：默认简体中文且英文 key 全覆盖、可切换并记忆；CI 加 key 集合比对（`GAPS-O:392-394`）。
- **设计系统**：白液态玻璃 token（60dp 注视/捏合热区、16dp 间距、≥17sp、reduced-motion/低闪烁开关），对齐 `vibelab-starter` 与 spatial-lint 的 SP-ERG/SP-A11Y 规则（`VS-YAML:34`；`LINT:220-263`）。

### 阶段 3 · Android 宿主：先选路线再写壳（1–3 天）

| 路线 | 适用判断 | 现成母体/模板 | 关键约束与出处 |
| :--- | :--- | :--- | :--- |
| **WebXR in Android host**（WebView 回环 HTTP + JS Bridge；沉浸 VR/MR 移交 PICO 浏览器） | Web 核心已用 Three/Canvas 且测试在 node/浏览器；追求跨桌面快速迭代 | Echo Garden 三文件壳（`MM-NOTES:624` 推荐）、Orbit/Postcards 壳、Neon 较完整壳（`MM-NOTES:13-14`） | 回环 `http://127.0.0.1` 保证 ES module/fetch/WebXR 安全上下文/localStorage 可靠（`MM-NOTES:648`）；WebView 缺完整 WebXR 时按浏览器包名移交（`EG-README:37`）；权限最小化（postcards 零权限，`PP-README:23`）；构建 `./gradlew :app:testDebugUnitTest :app:lintDebug :app:assembleDebug`（`N-README:154`）；16 KB 对齐 + R1001 三层图标进 CI（`N-README:93`）；`node tools/spatial-lint/cli.mjs --strict .` 0 警（`OC-README:63`；30 规则 `LINT`） |
| **Spatial Compose 原生** | 多窗口是产品本体、需要原生眼手/Sense 能力、冲 PICO Spatial Kotlin 赛道（¥60,000） | Fork `vibelab-starter`（JDK17/AGP 8.13/Gradle 8.13、compile/target SDK35、minSdk32、仅 arm64-v8a、16KB、R1001、主窗+第二窗+Subwindow 示例，`VS-YAML:31,77-97`）；标定参考 `examples/tracing-table` | 云构建规则与 `vibelab.yaml` 字段以模板 `tools/vibelab_rules.json` + `docs/VIBELAB_RULES.md` 为准（`VS-YAML:5-6`）；改包名/图标/海报用 `tools/rename_package.py`、`make_icon.py`、`make_poster.py` |
| **Unity** | 重 3D/已有 Unity 资产或明确投 Unity 赛道 | `examples/unity-spatial` 目前仅 5 个骨架文件、无 ProjectSettings（`GAPS-O:347`）；设想 Unity 6 + `com.bytedance.pico.xr` 6.3.x + Spatial Adapter（`VRG:231`） | 赛规/Vibe Lab 收 Unity 仓（`PORTFOLIO:33`；`VS-YAML:63` 枚举含 `unity`）；本轮矩阵无 Unity 游戏在产，**路线成熟度最低，待实测** |

- 无论哪条路线：独立 `applicationId`、独立签名配置（Release keystore 由用户提供或确认本机既有签名，凭据不入库；当前各仓 debug 签名是待修项，`GAPS-O:98`；`PORTFOLIO:121`）、CI 跑 test/lint/assembleRelease + spatial-lint + 16KB/R1001 检查。
- 多窗口是参赛基本要求：游戏窗 + 计分/房间/排行榜/证书副窗（`PORTFOLIO:33`；P2/P3/P9 均按双窗设计）。

### 阶段 4 · 设备验收（Agent 可做只读/装包，佩戴必须用户窗口）

按 `GAPS-G:206` 的批量 accept 流程与 `LEDGER:259-267` 排期：

1. **装包与哈希对账**：构建 APK → 无线/USB adb 安装（安装需用户确认；命令形态见 `N-README:156-159`）；核对 APK 与源码构建、装机 `base.apk` 三方 SHA（先例 `GAPS-O:464`）；`dumpsys package <pkg>` 记录 versionName/versionCode/lastUpdateTime（只读命令集 `DIGEST:542`）。
2. **宿主 smoke**：运行各仓 smoke/androidTest，留存成功标记（Echo 的 `ECHO_GARDEN_WEBVIEW_OK`、Postcard `PostcardSmokeRunner`、Orbit `OrbitSmokeRunner`；`GAPS-O:350`）。
3. **长稳**：`spacepro xr soak-test --package <pkg> --duration 1800 --interval 20`，每 5 分钟操作一次核心闭环，JSON 存各仓 `docs/soak/`；准入线是连续 30 分钟无崩溃/卡死/数据丢失（`LEDGER:111,266`）。当前全机 soak 报告为零（`LEDGER:116`），新游戏必须产出。
4. **性能与舒适**：`spacepro xr perfetto` 采双目 72/90Hz 帧时间 p50/p95、GPU/温度；三档舒适设置做 SSQ 晕动量表 A/B（T50 标准为 ≤3 测试者，`BACKLOG:56`；`PORTFOLIO:133` 另提「有条件找 5 名新手」）；记录手柄震动与命中。
5. **核心循环取证**：`spacepro xr capture-shot/capture-video` 采核心循环（含多窗口同屏），脱敏后入仓 `docs/media/device-acceptance-<date>/` 并回填本矩阵「设备证据」列（`GAPS-O:350`；`GAPS-G:206`）。
6. **输入与降级**：手柄/裸手/凝视三源各跑一遍核心操作；人为遮挡/断连/丢跟踪验证安全降级（M07/M08，`GAPS-G:188-208`）；物理手柄/追踪器到货配对前，手柄路径以现有 OpenXR 虚拟输入与射线为准，物理硬件项 **待实测**（`GAPS-G:199`）。
7. **佩戴排期**：每个参赛包至少两个佩戴时段；12/4–12/6 优先 k32/k23/k29，12/11–12/13 给 k16/k28/k19，12/18 最终回归（`PORTFOLIO:200`）。佩戴测试、安装写入确认与报名提交都需要用户本人（`PORTFOLIO:32`；`LEDGER:11`）。

### 阶段 5 · Vibe Lab 提审（材料齐备后由用户本人提交）

- **仓库形态**：单一公开 GitHub 应用仓（Vibe Lab 只收 Android Spatial/Unity GitHub 仓库，`PORTFOLIO:33`）；根或 `android/` 放 `vibelab.yaml`，官方 CLI `@picoxr/pico-release-cli-cn` 读取（`VS-YAML:4`）。
- **manifest 真实性**：`app.name/slogan/description` 填真实信息；`ai_tool/ai_model` 按实际工具链填写、不得照抄模板（`VS-YAML:9-11,64-68`）；`category: game`（`VS-YAML:41`）；`tech_stack` 用枚举 `android_spatial|unity|ue|godot` 或自定义 ≤20 字符（neon 用 `webxr_android_hybrid`，`VS-YAML:63`；`N-YAML:32`）；`features` 只勾真机已验证且有降级的能力（`VS-YAML:69-73`）。
- **素材双轨**：包体合规用 PXRC-Package-R1001 三层 1024×1024 立体 PNG（内切圆 alpha=255、无烘焙阴影）；上传素材用 1024×1024 JPG ≤4 MB 图标、2560×1440 JPG ≤5 MB 海报（另备 1024² 方图）、1–7 张 2560×1440 详情图、最多 3 个 MP4（`LEDGER:98-105`；`VS-YAML:42-46`）。Neon 现有宽/方海报由桌面截图放大，台账建议改用实机截图重制（`LEDGER:99`）。
- **版本与签名**：锁参赛 Commit + `contest-cn-2026` 类 tag + Release APK + SHA256SUMS；非 debug 签名（`LEDGER:228,244`）；过 `vibelab_check.py` 与 `verify-all-repos.sh`。
- **参赛前缀与时间**：描述首行带 `【PICO Space Program 参赛作品】`（前缀在官方表单的精确位置尚未逐字证实，提交前以当期表单/FAQ 为准，`VS-YAML:28`；Neon 提审包已用该前缀，`N-CK:3`）；中国区截止 **2026-12-19 09:00 CST**（`LEDGER:3,29`）；金陀螺 2026-12-06 截止（`LEDGER:3`）；全球 Devpost 2027-02-01（`LEDGER:3`）。
- **权限闸门**：报名、表单、Vibe Lab 发布、公开 Release、社媒发布、真实推流均由用户本人执行或逐项授权；COI（PICO/字节关联在职参赛资格与奖金口径）书面结论落地前提交节点冻结（`LEDGER:11,58-60`；`PORTFOLIO:35`）。Agent 的交付终点是「可提交包 + 材料清单 + 证据」。

### 流水线 DoD（每款游戏收口检查表）

| # | 门禁 | 标准 | 证据/命令 | 当前基线 |
|--:| :--- | :--- | :--- | :--- |
| 1 | 设计文档 | GDD 含循环/时长/输入降级/舒适/许可/DoD | 参照 `MM-GDD` | 仅 meme 有完整 GDD |
| 2 | 许可台账 | 每素材有来源/许可/署名；CC-BY 义务落实 | `ASSET_CREDITS.md` + `CREDITS.json`；`zero-leak-audit.sh` | neon/orbit/meme 达标；echo/postcards 有许可段无根台账 |
| 3 | Web 测试 | 纯逻辑 node 测试或 Vitest 全绿，核心数值钉死 | `node --test` / `npm test` | 五对象测试均绿（本文复跑 44+19+9+7+43） |
| 4 | 静态门禁 | spatial-lint strict 0 警；typecheck/lint 绿 | `tools/spatial-lint/cli.mjs --strict .` | neon CI 绿；示例曾过 strict（`N-CK:51`；`OC-README:63`） |
| 5 | APK 工程 | 独立包名、arm64-v8a、16KB 对齐、R1001 三层图标、CI | Gradle + CI 断言 | neon 完整；三示例有 APK 与图标；meme 无 |
| 6 | 多窗口 | 游戏窗 + 至少一个副窗（计分/地图/证书） | Manifest/windowcontainer + 真机截图 | neon 仅暂停内面板；三示例单窗；新游戏按设计补 |
| 7 | 设备 smoke | 宿主 smoke/androidTest 通过并留标记 | `ECHO_GARDEN_WEBVIEW_OK` 等 | 仅 orbit 离屏 pass；echo/postcards smoke 未跑 |
| 8 | 30 分钟 soak | 1800s JSON：Passed、PID 稳定、FATAL/ANR=0、PSS 无单调泄漏 | `spacepro xr soak-test --duration 1800` | **全机为零（待实测）** |
| 9 | 帧率/舒适 | 双目 72/90Hz 帧时间报告 + SSQ 记录 + 舒适开关 | Perfetto + 问卷 | 全部待实测 |
| 10 | 成片与物料 | ≥60s 钩子片（含头显视角/多窗）；1024 图标 + 2560×1440 海报 + 4–7 详情图 | `capture-video`；`make_poster.py` | neon 有 10.3s 窗口片；其余仅桌面 Ego 短片 |
| 11 | 发布工程 | 单一公开仓、`vibelab.yaml` 无占位符、非 debug 签名、tag + SHA | `vibelab_check.py`；`verify-all-repos.sh` | 仅 neon 有 yaml（签名 debug、IP 词待清） |
| 12 | 中英对等 | 默认 zh-CN + en 全覆盖；README 双语 | i18n key 比对 CI | neon 双语；其余仅中文 |

---

## 6. 待实测清单（汇总）

1. 五对象在 PICO Space Pro（审计快照型号代号 B3110、SM8850P、PICO OS 6.3.0/Android 16，`DIGEST:499-502`）上的双目 72/90Hz 帧时间、GPU/温度与降频；Neon README 自承 72–90fps 仅设计目标（`N-README:73`）。
2. 全部参赛候选的 1800 秒 soak 报告（`LEDGER:116`）。
3. EchoGardenSmoke、PostcardSmokeRunner、OrbitSmokeRunner 在当前包上的运行结果（`GAPS-O:448`）。
4. 三方眼动 API（`XR_EXT_eye_gaze_interaction` / `XR_PICO_eye_tracking`）在目标固件的权限、暴露路径、频率与精度；不通则全部降级头部指向 + 手柄射线（`PORTFOLIO:267`；`MRG:130`）。
5. 裸手 26 关节在快速挥动/手脸交叉时的追踪与判定鲁棒性（`MRG:194,288`；`VRG:199`）。
6. WebXR/Android 混合壳与 WebView 离线应用形态的中国区参赛赛道资格（`PORTFOLIO:33`；`PP-README:30` 亦自列佩戴/手势/文件选择需分别体验）。
7. 物理 6DoF 手柄与 PICO Motion Tracker 的配对与震动/腰带数据通路（`GAPS-G:199`）。
8. P3 茶几三点标定稳定性与深度分层质量、P2 多手机联调与多人标定、P4/P9 墙面/桌面锚定精度（各拟议卡风险列）。
9. Meme Museum Android 宿主、WebXR 接缝与真机 72fps（仓内尚无 Android 工程）。
10. 本文写作时的 adb 设备连接与机上包版本（本任务按「只读 adb 仅在真正需要时」原则未执行；引用的设备证据截止 2026-12-04 04:20 前后快照）。

---

## 7. 与台账的双向链接

- 本文是 `docs/handoff/GAPS_games-clones.md` M06（`GAPS-G:169-186,505`）指定交付物；M06 的关闭标准（除 Neon 外至少 3 款游戏 ≥10 分钟闭环 + 真机视频 + Release APK + 矩阵页公开）是本矩阵后续更新的验收线。
- 赛事选品与提交状态以 `docs/CONTEST_LEDGER.md` 为准（第 7 节就绪矩阵 `LEDGER:206-231`、第 8 节逐日计划 `LEDGER:259-267`）；组合排序与开工顺序以 `docs/research/claude-brainstorm/PORTFOLIO.md` 为准。
- 任务号（T47–T54 等）以 `docs/handoff/MASTER_BACKLOG.md:53-60,124-129` 为准；看板状态以 `docs/BOARD.md` 为准（W35 Meme Museum 在 `BOARD:42`；Codex 拥有 kit examples 主树单一写入的分工约定在 `BOARD:86-88`，与 `GAPS-G:180` 一致）。
- 后续若建矩阵展示页（建议仓 `Boulea7/pico-game-matrix` + GitHub Pages，`GAPS-G:178,183`），本文为其数据源；状态变化时同步更新本文件第 1/3 节与 DoD 表，不保留「进行中」假象（`GAPS-G:425`）。

> 复跑记录（2026-12-04，本任务在本机只读执行测试，未改任何源码）：`meme-museum-xr` `npm test` 43/43；Codex 检出 orbit-courier `node --test test/*.test.cjs` 19/19；echo-garden `node --test test/*.test.mjs` 9/9；perspective-postcards `node --test tests/model.test.mjs` 7/7；`neon-coaster-xr/game` `npx vitest run` 44/44。

> 事实核查记录（2026-12-04，独立核查任务，只改本文件）：上述五套测试由核查方在同一批仓库/检出原样复跑，计数全部一致（43/43、19/19、9/9、7/7、44/44；Neon vitest 控制台另输出路线几何 1162.6/1066.2/598 m、圈速 59.9/58.7/≈39 s，与 `DIGEST:175` 一致）；`gh pr checks 1 --repo Boulea7/neon-coaster-xr` 显示 PR#1 的 WebXR/Android/Zero-Leak 三项 CI 均 pass；`git log` 实测 Neon 在 `feat/station-boarding` HEAD `a82d811`、改名提交 `b38d093` 在分支，Meme 仅单个提交 `ecc4a46`（2026-12-04 04:28 +0800）。核查修正了错位/失准引用：`GAPS-G:177`→`GAPS-G:176`（orbit 5–10 秒在第 176 行）、`DIGEST:13`→`DIGEST:78`（`spacepro xr` 命令清单）、`BACKLOG:55`→`BACKLOG:56`（≤3 测试者在 T50 行）、`BOARD:79`→`BOARD:86-88`（Codex 分工约定）、`CATALOG:24`→`CATALOG:22,25`（字体图标行与许可分布）、`LEDGER:208` 补 `LEDGER:7`（04:20 复核总述）、删除 `LEDGER:211` 无出处的「04:23」时刻；并收窄两处过度概括（Orbit smoke 仅离屏 pass 而非三个 smoke 全未跑；debug 签名明确到 GazeDrop/NetSight/Neon 三仓与 Neon `build.gradle.kts:43` 实证，HoloVoice 为 unsigned）。三处由圈速/单景时长累加的会话估算补标 **待实测**。本文无 Markdown 超链接，全部来源键路径与行号已逐一打开核对；`bash scripts/zero-leak-audit.sh` 核查后复跑通过。
