# 2026-12-05 选题发散 · games：小而精的空间游戏 10 案

> 任务来源：`/tmp/claude-takeover/write_task_data.json` 中 `idea-tournament` 工作流的 `games` 作业（只写本文档）。
> 日期：2026-12-05。下游：`judge` 作业通读 `docs/ideas/20261205/brainstorm-*.md` 全部 12 份，用 `docs/clones/RANKING.md` 的七维加权模型打分、去重、选前 8 并写 SPEC。
> 格式：沿用本批 `avp-paid` 作业确立的发散格式（名称、对标、核心功能、PICO 缺口、眼手输入、可复用素材、工期 S/M/L、12-19 前能否 MVP），并按 games 作业要求，每案固定写出**核心循环、眼手玩法、可复用素材包名、手感要点**四项。
> 事实口径：素材包名与路径已于 2026-12-05 对照本机素材库 `pico-asset-library/` 目录与 `CATALOG.md` 逐项核对（全部为 CC0-1.0，除特别标注的 CC-BY 音频）；已有游戏覆盖核对自 `docs/GAME_MATRIX.md`、`docs/clones/RANKING.md` 与各应用仓 README；商店缺口判断引用 `docs/research/claude-sweep/pico-store-clones.md`（2026-12-04 商店数据）。本文是选题文档，不含真机验证；所有工期为单人粗估。
> 硬约束自查：每个点子的眼手输入都是**默认且完整**的一等路径（注视 + 捏合/射线点选，纯眼手可通关），手柄与键鼠只作等价兜底；素材全部来自已入库 CC0/宽松许可包，使用后在各应用仓 `ASSET_CREDITS.md`/`CREDITS.json` 留台账；产品名全部原创，不把第三方 IP 名放进产品文案。

---

## 0. 十案总表

| # | 暂定名（建议仓名） | 品类 | 眼手核心语法 | 主力素材包（`pico-asset-library/` 下） | 工期 | 12-19 MVP 切片 |
|---:|---|---|---|---|---|---|
| 01 | 月洞高尔夫 `moonhole-golf-xr` | 迷你高尔夫 / 技巧体育 | 注视选方向 + 捏合前甩击球 | `polyhaven/hdri/moonless_golf`、`quaternius/stylized-nature-megakit`、`kenney/mini-skate`、`kenney/impact-sounds` | M（10–15 人日） | 能：3 洞 + 计时/杆数结算 |
| 02 | 霓虹全中 `neon-bowl-xr` | 保龄球 / 物理体育 | 注视箭头瞄准 + 捏合抓球前推 | Blender 自建瓶/球脚本、`polyhaven/textures/dark_wood`、`quaternius/cyberpunk-game-kit`、`kenney/impact-sounds` | M（10–15 人日） | 能：1 道 5 瓶 3 帧快速局 |
| 03 | 弹珠工坊 `marble-forge-xr` | 轨道建造 + 滚球收集 | 注视槽位 + 捏合放置/旋转轨道件 | `kenney/marble-kit`（162 GLB）、`quaternius/fantasy-props-megakit`（金币/宝箱）、`audio/.../sfx-loops/rolling.ogg` | M（12–18 人日） | 能：8 条手工赛道 + 固定槽位改道 |
| 04 | 桌面防线 `tabletop-td-xr` | 桌面 3D 塔防 | 注视建造台选塔 + 注视敌人标记集火 | `kenney/tower-defense-kit`（160 GLB）、`kenney/tower-defense-top-down`、`kenney/game-icons`、`kenney/sci-fi-sounds` | M（12–18 人日） | 能：1 图 3 塔 6 波 2+1 敌种 |
| 05 | 眼拍节拍 `eye-beat-xr` | 节奏音游（生成音乐） | 注视锁定来音 + 捏合/裸手点垫判定 | `quaternius/cyberpunk-game-kit`、`kenney/crosshair-pack`、`kenney/digital-audio`、Web Audio 合成曲 | M（10–15 人日） | 能：2 首合成曲 × 1 难度、4–6 垫 |
| 06 | 切果园 `slice-orchard-xr` | 切水果 / 动作街机 | 捏合拖出刀光丝带划过水果 | `quaternius/stylized-nature-megakit`、`quaternius/fantasy-props-megakit`、`khronos/Avocado`、`audio/freesound/cute-sfx` | S–M（8–12 人日） | 能：3 水果 + 炸弹 + 60 秒局 + 码 |
| 07 | 凝视方块 `gaze-blocks-xr` | 方块下落 / 街机解谜 | 注视列映射移动 + 捏合点转/长按硬降 | 程序化果冻块、`kenney/ui-pack`、`kenney/digital-audio`、`fonts-icons/fonts/noto-sans-sc` | S（5–8 人日） | 能：经典马拉松 + 40 行冲刺 + 每日种子 |
| 08 | 一桌五子棋 `gaze-gomoku-xr` | 抽象棋 / 双人热座 | 注视交叉点落子（看哪下哪） | 程序化棋盘棋子、`polyhaven/textures/marble_01`、`kenney/interface-sounds`、`audio/freesound/gentle-notification` | S（6–10 人日） | 能：三档 AI + 热座 + 悔棋提示 + 棋谱码 |
| 09 | 湖畔钓集 `gaze-fishing-xr` | 钓鱼 / 休闲收集图鉴 | 注视水面选点 + 捏合抛竿/刺鱼/收线 | `quaternius/lowpoly-animated-fish`（7 动画鱼）、`quaternius/stylized-nature-megakit`、`audio/freesound/garden-birds`、`sfx-loops/water_flowing.ogg` | M（10–15 人日） | 能：1 湖 4 鱼 + 完整钓循环 + 图鉴骨架 |
| 10 | 折光工坊 `prism-table-xr` | 光路折射解谜 | 注视选中元件 + 捏合旋转/移动，光束实时重算 | `polyhaven/textures/marble_01`/`dark_wood`、`quaternius/sci-fi-essentials-kit`、`kenney/ui-pack-sci-fi`、`kenney/sci-fi-sounds` | S–M（8–12 人日） | 能：8 关 + 镜/棱镜/分光/滤色四类件 |

**给 judge 的一句话取向**：12-19 窗口内确定性最高的是 07 凝视方块、08 一桌五子棋（S 级、眼手语法即卖点、纯 Kotlin Spatial Compose 可复用 `gaze-repel-xr` 的注视状态机与挑战码/每日种子纯函数）；传播与素材杠杆最强的是 06 切果园、03 弹珠工坊、09 湖畔钓集；品类缺口有商店数据支撑的是 09（PICO 游戏畅销榜有《实况钓鱼》¥48.9，见 `docs/research/claude-sweep/pico-store-clones.md:121`）与 08（同文档提及《桌游宇宙》¥59.9）。

---

## 1. 共同设计前提（十案通用，写 SPEC 时直接继承）

1. **眼手一等输入三路径等价**。每案都实现：① PICO 眼动注视 + 捏合（Spatial SDK Spatial Compose 的 hover/click 命中层，或 WebXR 的 gaze/hand 指针层）；② 手柄射线 + 扳机；③ 键盘/鼠标（桌面浏览器与 `adb input` 兜底）。裸手关节点按作为增强而非必需。任何核心流程不得出现"没有手柄/没有眼动就卡住"。注视目标加 100–150ms 锁定防抖与稳定环；首次游玩用真实事件驱动的三态凝视教练（模式直接搬 `gaze-repel-xr` 的 `CoachGuide`：盯住目标 → 蓄力/可操作 → 首次成功，完成后写存档不再弹）。
2. **空间与舒适红线**。优先坐姿、固定视点、茶几/身前微缩舞台（舞台中心在眼前 1.4–2.0 m、尺寸 0.8–2.4 m）；不做平滑 locomotion、不强制现实走动；换场用 0.25 s 淡入或瞬间；提供降低动态/减少粒子/暗角开关；XR 遮挡或系统面板打开时自动暂停并停音（`neon-coaster-xr` 已有提交级实现）。
3. **多窗口是参赛硬要求**（PICO Space Program 2026 中国区：多窗口为基本要求、须过 30 分钟无崩溃、开源加分；提交截止 2026-12-19 09:00 UTC+8，见 `docs/CONTESTS_AND_AWARDS.md`）。每案至少"主舞台 + 一个常驻副窗（记分/图鉴/排行/设置）"，副窗用 Spatial Compose Planar Window 或 WebXR 内独立面板；所有可点热区 ≥ 60 dp（棋类交叉点用吸附+放大补偿角尺寸）。
4. **反馈三件套**：触觉（`Vibrator`/Spatial SDK Haptic，按事件强度分层 10–40 ms，同帧限频）、空间音频（Web Audio `PannerNode` HRTF 或 Kotlin `SoundPool` + 等功率声像，模式见 `gaze-repel-xr/audio/StereoPan.kt`）、视觉 juice（粒子、顿帧 ≤ 50 ms、弹性缩放、结算卡）。音效全部取素材库 CC0；CC-BY 音频（如 Gregor Quendel 人群欢呼）只在愿意加署名台账时使用，MVP 默认选 CC0 同类。
5. **离线与隐私**：优先零权限、无 INTERNET（参照 `gaze-repel-xr`/`fitcounter-xr`/`spatialpuzzle-xr`）；存档走应用私有目录 + JSON；中英双语键表；中文用 `fonts-icons/fonts/noto-sans-sc/`（SIL OFL），数字/标题可用 Kenney Future（CC0，随 Kenney UI 包）或 Orbitron/Rajdhani（OFL，随附许可证）。
6. **可复用的自有工程资产**（MIT/Apache，各仓内已验证）：
   - `gaze-repel-xr`：`ChallengeCode`（`XX-XXXX-XXXX` 式带 6bit 校验和的种子码）、`DailyChallenge`（日期 → FNV-1a + SplitMix 确定性种子）、`WaveDirector` 确定性波次、`StereoPan`、`CoachGuide`、Roborazzi 截图管线。街机类（06/07）直接移植为 TS/Kotlin 双版本纯函数 + 单测。
   - `neon-coaster-xr`：WebXR（Three r174 vendored + TS/Vite）+ Android WebView 回环宿主（回环 origin 限定、JS 桥白名单、按浏览器包名移交）、多源输入层、舒适暗角、soak 经验。3D 类（01–06、09、10）默认走这条已装机验证的壳。
   - `echo-garden-xr`：Web Audio 六音色合成器与 HRTF 音位更新、裸手指尖敲击虚拟垫（5.5 cm 阈值）、静音可通关的轮廓/编号提示——05 音游直接继承。
   - `spatialpuzzle-xr` 与 kit `examples/tracing-table`：纯 Kotlin 平面分类/Frame 构造/跟踪恢复状态机、`PlaneTrackingManager` 平面三角形 + 头部射线、三点标定、锚点漂移失效——MR 真实桌面锚定（02/03/04/08 的 P1）复用，MVP 先做虚拟舞台不阻塞 12-19。
7. **避重清单**（已做或在做，本案 10 案均不重复其核心机制）：Neon Coaster（过山车轨道射击）、Orbit Courier 引力邮差（引力弹弓航线）、Echo Garden 回声花园（音乐记忆合奏）、Perspective Postcards 借景邮票（视差拼景摄影）、Meme Museum 黄团修复师（名画修复解谜）、Gaze Repel 眼神退退退（注视蓄力+捏合弹飞波次）、Laser Party 激光派对（MR 躲激光+手机 PWA）、SpatialPuzzle 空间拼图（照片切块拖拽）、MusicSpace（MIDI 琴键练习）、FitCounter（动作计数）、WordSpace（单词卡）、Lamp Letters（写信）、TraceSpace/FocusSpace/SpatialFiles/PhotoSpace 等 RANKING 前 15 候选。旧 brainstorm（`docs/research/claude-brainstorm/mr-games.md`、`vr-games-memes.md`）提过的 DrawSpace 你画我猜、Spatial Card Night 手机牌桌、Tabletop Shanhai Defense 山海塔防、摇光舞池、Neon Slash 节奏斩击等，本案要么换了完全不同的眼手语法与素材落点（04 塔防给的是 Kenney TD 包 + 注视集火的可执行切片，不是山海题材），要么是旧案未覆盖的经典品类（高尔夫/保龄/方块/五子棋/钓鱼/光路/弹珠）。

---

## 01 · 月洞高尔夫 Moonhole Golf（建议仓 `moonhole-golf-xr`）

**一句话钩子**：在月光下的迷你果岭上，用眼睛选好路线，捏合向前一甩把球送过风车、弹跳 bumper 和洞杯——9 洞（MVP 3 洞）每洞 30–60 秒，杆数 vs 标准杆评三星。

**对标与品类**：品类标杆是 Walkabout Mini Golf（Quest/PSVR 上口碑最长青的 VR 迷你高尔夫，证明"微缩球场 + 精确推杆"的重复可玩性与社交约战）；PICO 国区 2026-12-04 商店盘点的 23 个深度对象与游戏畅销榜中未见眼手原生迷你高尔夫（`docs/research/claude-sweep/pico-store-clones.md`）。我们不做其球场/IP，只做原创 9 洞与开源眼手语法。

**核心循环**：
1. 选洞进入微缩球场（淡入，球在发球点，镜头固定在球后上方 1.6 m 的舒适视点）。
2. 注视果岭/球道上的目标方向，出现方向箭头与坡度提示；捏合并向前甩动完成推杆（甩动速度 → 杆速/力度）。
3. 球按摩擦/坡度/障碍滚动：过坡、撞 bumper、过水/沙坑、穿风车；入洞或停稳后判定杆数。
4. 进洞 → 慢动作 + 钟声 + 粒子 + 本洞结算（杆数/标准杆/星）；未进 → 继续推；落水/出界罚 1 杆回上一落点。
5. 9 洞完 → 总分卡、称号、本地最佳、课程挑战码（种子 + 每洞杆数），可输码约战；每日一个固定课程布局。

**眼手玩法（默认完整输入）**：
- 瞄准：眼动射线与地面求交，取"球 → 注视点"方向；注视点在 120 ms 防抖后把方向箭头由虚变实；箭头只显示前 1.2 m 方向与坡度颜色，**不显示完整落点轨迹**（保留高尔夫的距离判断）。
- 击球：捏合按下进入"挥杆"态，记录捏合后 120 ms 内手部/射线的前向位移峰值，经指数曲线映射力度（0–100%），力度经过 25/50/75/100% 四档时给递增触觉刻度；松手瞬间击球。纯眼手（眼动 + 捏合）可完成全部操作。
- 兜底：手柄射线指向 + 扳机甩动等价；桌面鼠标移动瞄准、按住左键蓄力/松开击球、方向键微调；键盘 `Space` 蓄力。
- 菜单/记分/选洞全部 gaze + pinch 或射线点选，热区 ≥ 60 dp。

**核心功能 5 条**：
1. 原创 9 洞球场（MVP 3 洞），每洞含至少一种机关：风车旋转臂、弹跳 bumper、S 弯、水障、沙坑、双层果岭、传送门洞（Kenney 轨道件/滑板件改造）。
2. 滚动物理：球-地面摩擦分果岭/球道/沙坑/水四档，坡度加速度，洞杯"咬洞"判定（入射速度低于阈值才落杯，高速 lip-out 弹出）。
3. 眼手推杆输入（注视方向 + 甩杆力度）+ 力度触觉刻度 + 可选" dwell 蓄力"无障碍模式（注视力度环填满自动击出）。
4. 杆数/标准杆/三星结算、本地 Top 10、`MG-XXXX` 课程挑战码与每日课程（移植 `gaze-repel-xr` 的码/种子纯函数）。
5. 多窗口：主球场 Stage + 记分卡副窗（实时每洞杆数）+ 设置窗（力度曲线灵敏度、减少动态、静音）。

**为什么 PICO 上缺**：迷你高尔夫是 VR 最被验证的社交休闲品类之一，但 PICO 中国区商店盘点未见高质量、眼手优先、开源的迷你高尔夫；现有体育类多为手柄移植或大场地运动（需站立空间），不适合 Space Pro 的坐姿眼手场景与大赛评审的固定机位体验。微缩球场形态天然适配"眼前一张球桌"。

**可复用素材包名**（均 CC0-1.0，路径相对素材库根）：
- `polyhaven/hdri/moonless_golf/`：2K 等距柱状 HDRI，内容正是无月夜空下的高尔夫球场与银河（作者 Greg Zaal，CC0）——直接做第 1 洞"月夜果岭"的环境光照与天空，素材与主题精确命中。
- `quaternius/stylized-nature-megakit/`：68 套风格化植被/岩石 glTF（树、灌木、石头），球场装饰与边界。
- `kenney/mini-skate/`：42 GLB 滑板场坡道/栏杆/碗池，改造为球道起伏、斜坡与障碍模块。
- `kenney/marble-kit/`：`ramp-*`、`curve-*`、`bump-*`、`helix-*` 等 162 轨道件可借作机关/坡道视觉与碰撞参考。
- `polyhaven/textures/`：`green` 类草地若库内无专用草皮，用 `smooth_concrete_floor`/`granite_tile` 调色 + 程序化草纹；沙坑用 `beige_wall_001` 或 `terrazzo_tiles` 改色；果岭可用 `marble_01` 低粗糙度? 不——果岭用程序化纯色 + 法线噪点。
- 音频：`kenney/impact-sounds/`（130 OGG，选木质/硬物击球与碰撞）、`audio/freesound/cute-sfx/`（boing 做 bumper）、`audio/freesound/gentle-notification/619840_cogfirestudios_achievement-accomplish-jingle-app-ui_hq.ogg` 与 `717771_1bob_victory-chime`（进洞 stinger，CC0）、`kenney/music-jingles/`（结算短句）、`audio/opengameart/ambient-atmosphere/sfx-loops/rolling.ogg`（滚动循环，按球速调音量/音高）。
- 自建（Blender 5.3 无头脚本放新仓 `tools/blender/` 可复现）：高尔夫球（带凹点法线的小球）、推杆（杆身+杆头）、洞杯与旗；球与杆体积极小，脚本生成比找包更快。
- UI/字体：`kenney/ui-pack/`、`kenney/game-icons/`（flag/target/star）、`fonts-icons/fonts/noto-sans-sc/`。

**手感要点**（决定"像成熟游戏"还是"玩具"）：
- 击球瞬间 30 ms 顿帧 + 杆头脆响 + 触觉一击；力度曲线指数 1.6，让轻推细腻、满力不失控；四档触觉刻度让玩家不看 UI 也知道力度档。
- 滚动音随球速连续变调/变音量，球速归零有轻微"停稳"音；进洞判定要做"擦杯而出"的 lip-out（高速弹出 + 短促金属碰杯声），这是高尔夫手感的灵魂，不能做成碰到洞就吸进去。
- 进洞演出：timeScale 0.35 持续 0.5 s 慢镜、球落入杯口、旗帜轻摆、钟声 + 金色粒子环、触觉双脉冲；结算卡数字滚动。
- 瞄准稳定：注视环 120 ms 锁定防抖，头部轻微抖动不导致方向跳变；提供灵敏度三档。
- 物理步长固定 120 Hz（沿用 Orbit Courier 预报/实飞同积分的教训：瞄准辅助与实际物理必须同一积分器），桌面端用同一套纯 TS 物理 + 单测钉死典型球路。
- 每洞换场淡入 0.25 s，不做镜头飞行；全场坐姿可玩，球场尺度按 1.6 m 视距标定，洞杯与球在双目下有合理视差。

**技术路线与 MVP**：WebXR（Three r174 vendored + TS）+ `neon-coaster-xr` 式 Android WebView 回环壳；GLB 用 GLTFLoader 本地加载；物理自研轻量滚动模型（球 vs 高度场/碰撞体）。MVP（12-19 切片，约 10–15 人日）：3 洞（教学直道、S 弯 + bumper、水障 + 洞杯）、完整眼手推杆、杆数结算、本地最佳、中英、CC0 台账、30 分钟 soak。9 洞 + 挑战码/每日 + MR 真实桌面球场列赛后。工期总评 **M**；**12-19 前能交可演示 MVP：是**。

**风险与对策**：滚动物理调参耗时 → MVP 只做平面 + 四档摩擦 + 简单坡度，不做复杂草纹；眼动甩杆的"前向位移"在不同坐姿下阈值漂移 → 用相对捏合点的速度归一化 + 设置里一次"挥杆标定"；`moonless_golf` HDRI 是夜景，果岭可读性靠补光与高饱和球/旗保证。

---

## 02 · 霓虹全中 Neon Strike（建议仓 `neon-bowl-xr`）

**一句话钩子**：在一条霓虹小保龄道上，用眼睛盯住目标箭头，捏合抓起球、后拉、前推——10 个瓶子连锁飞散，全中瞬间灯光扫过、人群欢呼。

**对标与品类**：ForeVR Bowl 等 VR 保龄球验证了"坐姿/站姿均可的轻体育 + 物理瓶阵"品类；PICO 国区盘点未见眼手原生保龄。差异化在眼动瞄准箭头 + 捏合前推的投球语法与赛博霓虹小馆美术（全部 CC0 素材拼搭，不用任何商业保龄品牌）。

**核心循环**：
1. 进入霓虹球馆（1 条道、10 瓶三角阵；MVP 快速局 5 瓶）。
2. 注视球道远端 7 个瞄准箭头之一（吸附最近箭头 + 注视微调），设定方向与弧线。
3. 捏合抓起身前悬浮的球，后拉蓄力（力度环 + 触觉刻度），前推松手投出；前推速度定球速，后拉横向偏移定 hook。
4. 球沿木板道滚动（油区/干区摩擦差产生弧线），撞击瓶阵；瓶子按冲量倾倒、连锁碰撞。
5. 结算本帧倒瓶数；全中/补中触发庆祝；3 帧快速局（MVP）或 10 帧标准局（正式版）后出总分卡。

**眼手玩法**：
- 瞄准完全靠眼：注视箭头时箭头发光并显示预测弧线的前 2 m；眼动射线在球道平面的交点用于微调，离开箭头吸附区则自由瞄准。
- 投球靠捏合手势三段（抓-拉-推），与 01 高尔夫的"甩杆"不同：保龄是**后拉蓄力 + 前推释放**，力度看拉距、球速看推速，两个量分离，手感更像真实投球。
- 纯眼手路径：眼选箭头 → 捏合抓球 → 后拉到力度档（触觉刻度）→ 前推松手；也提供"dwell 蓄力"无障碍模式（注视力度环自动来回，捏合在目标档释放）。
- 手柄：射线瞄准 + 扳机抓/放；键盘：方向键选箭头、`Space` 按住蓄力松开投球、`A/D` 调弧线。

**核心功能 5 条**：
1. 瓶阵物理：球-瓶与瓶-瓶冲量碰撞 + 胶囊体倾倒（自研轻量物理或引入 MIT 的 cannon-es  vendored），连锁延迟与碰撞音分层。
2. 球道摩擦模型：木板（`polyhaven/textures/dark_wood` 2K PBR）+ 中段油区低摩擦、末端干区高摩擦，支持 hook 弧线；新手"护栏"开关防止沟球。
3. 三帧快速局（5 瓶）与十帧标准计分（10 瓶、补中/全中计分规则）两套规则。
4. 霓虹球馆场景：`quaternius/cyberpunk-game-kit` 的霓虹标识/平台/拾取物 + `kenney/ui-pack-sci-fi` 记分牌 + `ambientcg/` 金属/地毯材质；空间音频瓶撞声像。
5. 结算卡 + 本地最高分 + `NS-` 挑战码（道型/瓶阵种子）+ 热座双人（同一头显轮流投，副窗显示双方分数）。

**为什么 PICO 上缺**：保龄球是家庭聚会/亲子最易理解的体育品类之一，PICO 商店体育游戏以大空间运动和手柄操作为主，缺少坐姿、眼手、60–90 秒一局的精致保龄；大赛评审现场也需要"戴上就能玩、30 秒出效果"的体育切片。

**可复用素材包名**：
- `polyhaven/textures/dark_wood/`、`wood_floor/`、`herringbone_parquet/`（球道木板，CC0 2K PBR 五图）；`ambientcg/Carpet012`、`Carpet013`、`Carpet016`（球馆地毯）；`ambientcg/MetalPlates017A`（科幻面板）。
- `quaternius/cyberpunk-game-kit/`（71 套 glTF：霓虹标识、平台、道具，CC0）做球馆霓虹装饰与回球机。
- `quaternius/modular-sci-fi-megakit/Modular SciFi MegaKit[Standard]/`（FBX 道具/栏杆/灯）补充球馆结构。
- 瓶与球：Blender 无头脚本生成（瓶 = 旋转剖面 lathe + 两圈色带；球 = 球体 + 三个指孔用布尔或贴图凹点），脚本入仓可复现；瓶的碰撞体用胶囊。
- 音频：`kenney/impact-sounds/`（130 OGG，按冲击速度选木质/塑料撞击）、`kenney/interface-sounds/`（UI）、`kenney/music-jingles/`（全中短句）、`audio/opengameart/roller-coaster/crowd/crowd-shouting.ogg` 与 `crowd-oooo.ogg`（CC0 人群）；若用 `audio/opengameart/roller-coaster/crowd/free-crowd-cheering/` 的 Gregor Quendel 11 个欢呼（CC-BY-4.0），必须在 CREDITS 写署名文本。
- UI：`kenney/ui-pack-sci-fi/`、`kenney/game-icons-expansion/`；字体 Rajdhani/Noto Sans SC（OFL）。

**手感要点**：
- 瓶倒的"连锁感"靠 80–150 ms 的碰撞传播延迟与逐瓶音效/触觉，而不是 10 瓶同时飞；每次有效瓶撞触发 8–20 ms 触觉（强度∝冲量，同帧最多合并 2 个）。
- 球滚动有持续低频滚动声 + 球道木板共鸣；撞瓶瞬间音乐/环境音短暂压低（ducking 120 ms）突出撞击。
- 全中演出：0.6 s 慢镜（timeScale 0.4）扫过倒瓶阵 → 灯光依次扫过球道 → 人群欢呼 + jingle + 双脉冲强触觉 + 液态玻璃"全中"大字；补中用较小一档庆祝。
- 投球力度与球速映射要"重球感"：球有质量惯性，后拉时球轻微下沉、松手有跟手延迟 30 ms；沟球时球沿沟滚远、音效变闷，不给挫败弹窗。
- 弧线可见但克制：hook 偏移在 MVP 内最大约 1.5 块板，避免变成弹道游戏。

**技术路线与 MVP**：WebXR/Three + 回环壳；物理优先自研"球 + 胶囊瓶"冲量近似（瓶数少，不需要完整刚体引擎），若调参成本高再 vendored cannon-es（MIT）。MVP（约 10–15 人日）：1 条道、5 瓶、3 帧、眼手投球、护栏开关、结算、中英。**12-19 能交 MVP：是**；10 瓶标准计分、双人热座、多球馆主题列赛后。工期 **M**。

**风险与对策**：瓶阵物理最容易"假"或穿模 → MVP 瓶数降到 5 且用确定性冲量脚本 + 夹具测试；眼动瞄准箭头在眼追抖动下跳动 → 箭头吸附 + 注视稳定环；霓虹场景过暗影响透视/截图 → 保证球道区域均匀打光，霓虹只做装饰与轮廓光。

---

## 03 · 弹珠工坊 Marble Forge（建议仓 `marble-forge-xr`）

**一句话钩子**：用 Kenney 162 件现成弹珠轨道件，在眼前的工作台上拼出螺旋、波浪、分叉与弹跳机关，放下一颗玻璃弹珠看它跑完你设计的路线、吃光金币、撞开宝箱。

**对标与品类**：玩法参照 Marble It Up! / 经典 Marble Run 玩具与《人类一败涂地》式建造乐趣；核心差异是"空间轨道建造 + 一键试跑 + 赛道码分享"，且素材库中 `kenney/marble-kit` 就是为这种玩法准备的成套轨道件（库内已核对 162 GLB，含 `helix-large-half-right`、`split-left`、`wave-solid-*`、`fan-standing-*`、`bump-*`、`tree` 等），我们不生产素材、只生产玩法与连接规则。

**核心循环**：
1. 建造态：工作台网格上有若干槽位；注视槽位显示可放件的半透明预览（绿=可放、红=冲突）。
2. 捏合从件库（副窗或身侧零件架）取件放到槽位，松手吸附（网格 15 cm、旋转 90° 步进、端点自动磁吸连接）；可选中已放件旋转/拆除。
3. 点"试跑"（注视大按钮 + 捏合）→ 弹珠从起点释放，沿轨道滚动，沿途吃 `Coin`、过机关、到终点 `Chest_Wood`。
4. 试跑中实时反馈：速度、金币数、经过件名；脱轨/卡住则在断点处红色提示并可一键回建造。
5. 完成赛道 → 星级（金币/用时/件数）+ 赛道码（件序列编码）；输入朋友的码载入其赛道；每日一条官方精选赛道。

**眼手玩法**：
- 建造是纯注视 + 捏合的空间 manipulation：注视槽位/零件 → 捏合抓取 → 移动（件跟随射线与手之间的插值点）→ 松手 snap；旋转用"捏合后手部水平位移"或选中件旁的旋转环按钮（gaze + pinch 步进 90°，每步触觉 tick + 咔声）；拆除用选中后的拆除按钮或捏合拖到回收区。
- 试跑态以观看 + 少量操作（视角固定，可注视"加速"按钮给弹珠轻微助推? MVP 不做）为主；结算/分享/下一关全部眼手可达。
- 兜底：手柄射线拖拽 + 扳机；桌面鼠标拖拽件、`R` 旋转、`Delete` 拆除、空格试跑；键盘可在零件列表用方向键 + Enter 选择（保证无眼动/无手时完整可玩）。

**核心功能 5 条**：
1. 8 条手工赛道（用 Marble Kit GLB 在 Blender/脚本里拼好并导出关卡 JSON），每条 30–60 秒路线、含 3–6 种机关与金币。
2. 固定槽位"改道"模式（MVP 建造）：每个槽位提供 2–3 种件替换，玩家改路线分叉；自由沙盒（20+ 槽位、12 种件自由放置）列 P1。
3. 弹珠滚动与轨道约束物理：球体沿轨道碰撞/样条约束运动，重力、速度、碰撞 bump；`rolling.ogg` 随速变调。
4. 收集与终点：`quaternius/fantasy-props-megakit` 的 `Coin`/`Coin_Pile`/`Chest_Wood`/`Barrel_Apples` 作为金币与终点宝箱；金币旋转 + 叮声 + 粒子。
5. 赛道码分享（件布局 → 紧凑字符串 + 校验和，复用 ChallengeCode 思路）+ 每日赛道（日期种子选官方布局）+ 本地最佳/星级。

**为什么 PICO 上缺**：建造 + 物理玩具是 VR/MR 最适合"眼前工作台"的品类之一（家长陪孩子拼轨道、玩家分享关卡），PICO 商店有大量粗制 3D 玩具但没有用成套 CC0 轨道件、眼手建造、带分享码的精致弹珠工坊；本案的素材确定性是十案中最高的（核心包已在库且专为该玩法制作）。

**可复用素材包名**：
- `kenney/marble-kit/`（核心，CC0，`Models/GLB format/` 下 162 个 GLB：直道/弯道/斜坡/螺旋/波浪/分叉/漏斗/风扇/bump/支架/树/横幅）。
- `quaternius/fantasy-props-megakit/Exports/glTF/`：`Coin.gltf`、`Coin_Pile.gltf`、`Chest_Wood.gltf`、`FarmCrate_Apple.gltf`、`Barrel_Apples.gltf`、`Crate_Wooden.gltf`（金币、终点宝箱、主题装饰，CC0）。
- `quaternius/stylized-nature-megakit/`：赛道周边自然装饰。
- `polyhaven/textures/marble_01/`：弹珠材质（大理石纹 + 清漆感）；`polyhaven/textures/dark_wood/`：工作台面。
- 音频：`audio/opengameart/ambient-atmosphere/sfx-loops/rolling.ogg`（滚动循环）、`kenney/impact-sounds/`（件拼接/弹珠碰撞）、`kenney/interface-sounds/`（UI/吸附）、`audio/freesound/gentle-notification/`（金币/通关钟）、`audio/freesound/cute-sfx/`（boing 机关）、`kenney/music-jingles/`（通关短句）。
- UI：`kenney/ui-pack/`、`kenney/game-icons/`（coin/star/wrench）；字体 Kenney Future + Noto Sans SC。

**手感要点**：
- 放置吸附的"咔哒"三件套：snap 时 15 ms 触觉 + 短促 click 音 + 件缩放 1.08→1 的回弹；端点连接成功时有光点沿接缝流过 + 上行小音，让"连上了"一目了然。
- 建造容错：冲突件红色半透明且不能松手放置（或松手弹回零件架 + 温和提示）；缺口在试跑前用红色虚线标出，避免玩家跑完才发现断了。
- 弹珠手感：滚动有惯性与轻微左右摆动；过螺旋件时有离心贴轨感（相机固定但可给弹珠轻微速度线）；吃金币是"叮 + 金币翻转 + 粒子 + 触觉 8 ms"；宝箱打开有盖子动画 + jingle + 金币喷涌粒子。
- 失败不惩罚：脱轨后弹珠 0.5 s 内淡出回到起点，镜头不移动，提示"第 4 段断开，回去改改"，一键回建造且保留布局。
- 试跑节奏：每条赛道设计 2–3 个"爽点段"（大螺旋/连续 bump/分叉选路），官方赛道先用物理夹具验证可通关（沿用 Orbit Courier 预报/实飞一致性测试的做法）。

**技术路线与 MVP**：WebXR/Three + 回环壳；关卡用 JSON 描述件 ID + 变换，GLB 按 ID 实例化；弹珠物理用自研轨道约束 + 球碰撞（或 cannon-es）。MVP（约 12–18 人日）：8 条官方赛道（先手工拼 3 条精品 + 脚本批量拼 5 条）、固定槽位改道、试跑物理、金币/宝箱、结算星级、中英。**12-19 能交 MVP：是**（建造自由度收窄为改道，保证物理与内容质量）；自由沙盒 + 赛道码 UGC + MR 真实桌面锚定列赛后。工期 **M**。

**风险与对策**：轨道件拼接的物理对齐最费工 → 不做通用任意拼接物理，MVP 用"槽位 + 预置连接关系"，件的碰撞用简化沿轨样条；GLB 数量多（162）→ 只打包选用的 30–40 件并 Draco/meshopt 压缩，包体控制在 30 MB 内；眼手拖拽 3D 件的深度判断 → 拖拽时件始终保持在注视射线与工作台平面的交点高度，并加投影阴影。

---

## 04 · 桌面防线 Tabletop Defense（建议仓 `tabletop-td-xr`）

**一句话钩子**：把 Kenney 塔防包里的 160 个塔与敌人摆上眼前的微缩战场：注视建造台选塔、捏合布阵，更关键的是——**盯住哪个敌人，所有塔就优先打哪个**，眼睛本身就是集火指挥。

**对标与品类**：玩法标杆是《王国保卫战》式路径塔防（深度与波次节奏）；旧 brainstorm `mr-games.md` Top7《Tabletop Shanhai Defense 桌面山海塔防》提过"眼神调兵、捏合布阵"，本案是它的可执行落地版：不做山海题材与大而全，直接用库内成套 `kenney/tower-defense-kit` 3D 资产做 1 图 3 塔 6 波的参赛切片，并把"注视标记集火"做成区别于所有平板塔防的眼手核心。

**核心循环**：
1. 主舞台是一张 2.4 m × 1.6 m 微缩战场（固定视点俯视约 45°），敌人沿固定路径从入口走向基地水晶。
2. 建造期：注视发光建造台 → 径向塔菜单（箭塔/炮塔/冰塔）→ 捏合选中 → 塔在台上弹性长出；捏合已建塔可升级/出售。
3. 波次期：敌人沿路径行进；塔自动攻击；玩家可随时**注视敌人 0.5 s 打红色集火标记**（全塔优先目标）、开 2× 速度、在波间补塔。
4. 漏怪扣基地水晶生命；生命归零失败；撑过 6 波（MVP）/ 12 波（正式）胜利，结算星级与防御评分。
5. 局外：地图解锁、塔图鉴、本地最佳波次/评分、每日种子地图。

**眼手玩法**：
- 建造全眼手：gaze 建造台（高亮 + 台座呼吸光）→ 径向菜单的塔图标是 ≥ 60 dp 的空间按钮，注视 300 ms 或捏合选中 → 再捏合建造台确认放置（或选中塔后直接 gaze 空台 + pinch）。
- 集火标记是眼动独占的战略层：视线落在敌人身上时敌人头顶出现眼形标记进度环，0.5 s 填满即标记（红色菱形 + `lucide/eye` 图标），标记持续 3 s 或敌人死亡；同一时间 1 个标记，注视新敌人切换。这让眼动从"点菜单的指针"升级为"指挥器官"，是本案的 X 差异化。
- 升级/出售：注视塔 → 塔脚弹出两个大按钮（升级/出售，显示费用），捏合操作；速度/暂停按钮在 HUD 角。
- 兜底：手柄射线 + 扳机全套；桌面鼠标点选 + 快捷键 `1/2/3` 选塔、`空格` 开波/暂停、`F` 2×；键盘 Tab 循环建造台。

**核心功能 5 条**：
1. 1 张手工路径地图（MVP）+ 3 种塔（箭塔速射单体、炮塔范围溅射、冰塔减速），每塔 2 级升级。
2. 3 种敌人（普通、快速、高血）+ 1 个 Boss（用 `quaternius/lowpoly-animated-monsters` 或 `animated-easy-enemies` 动画模型），6 波确定性编排（波次表纯数据 + 单测验证经济与可达性）。
3. 注视集火标记机制 + 塔自动索敌（最近/最强/标记优先三策略）。
4. 经济系统（击杀金币、建造/升级/出售返还 70%）、基地生命、波间建造期、1×/2× 速度、暂停。
5. 多窗口：主 Stage + 副窗"塔图鉴与经济/波次预告"；结算卡 + 本地 Top10 + 每日挑战种子。

**为什么 PICO 上缺**：PICO 商店游戏畅销榜被大作/移植占据（`pico-store-clones.md:121`：¥43.9–124.9 价格带），小而精的桌面塔防 + 眼手指挥未见开源作品；塔防的"规划-布阵-看波次"节奏天然适合坐姿、固定视点与评审现场演示（一局 8–12 分钟，切片可只演示 2 波）。

**可复用素材包名**：
- `kenney/tower-defense-kit/`（核心，160 GLB/FBX/OBJ，812 文件 15.9 MiB：塔、敌人、地块、道具，CC0）。
- `kenney/tower-defense-top-down/`（603 PNG + 1 SVG 俯视角 2D 塔防素材）：作为副窗图鉴/图标与桌面端 2D 降级渲染备选。
- `kenney/game-icons/` + `kenney/game-icons-expansion/`（1200+ 图标：塔类型/金币/生命/波次）、`kenney/ui-pack/`（HUD/按钮/面板）、`kenney/crosshair-pack/`（标记准星风格）。
- `quaternius/lowpoly-animated-monsters/`、`quaternius/animated-easy-enemies/`（动画敌人补充）、`quaternius/bestiary-dungeon-monsters-kit/`（Boss 候选）。
- 音频：`kenney/sci-fi-sounds/`（激光/机械塔射击 73 OGG）、`kenney/impact-sounds/`（爆炸/命中）、`audio/opengameart/ambient-atmosphere/sfx-loops/alarm_01..03.ogg`（波次警报）、`kenney/interface-sounds/`（建造/UI）、`kenney/music-jingles/`（胜利）。
- 材质：`ambientcg/` 金属/地砖/混凝土；字体 Orbitron/Rajdhani + Noto Sans SC。

**手感要点**：
- 放置塔的"长出"动画（scale 0→1，back-out 弹性 0.25 s）+ 放置音 + 触觉 15 ms + 台座光效收敛；塔射击要有枪口闪光与弹道（箭/炮弹用简单抛物线或直线拖尾），命中有粒子与伤害数字（数字滚动而非跳变）。
- 击杀反馈分层：普通敌人缩小旋转消失 + 轻音 + 金币飘字；Boss 死亡有慢镜 0.5 s + 爆炸粒子 + 强触觉。
- 漏怪时基地水晶闪烁、低频触觉脉冲、HUD 生命数字变红（用冷红/珊瑚色，不用近黑）；屏幕边缘用柔和红色渐晕而非黑边。
- 波次节奏：每波开始警报 + 路径入口光门；波间 15 s 建造期有倒计时环；2× 速度下音效保持原调（或轻微变调可关），避免刺耳。
- 注视标记的确认感：标记环填满时"锁定音" + 敌人头顶菱形标记 + 所有塔索敌切换的轻微转向；标记切换有 100 ms 过渡，不闪烁。
- 经济反馈：金币增加用数字滚动 + 金币图标弹跳；建造费用不足时按钮抖动 + 温和低音，不弹错误弹窗。

**技术路线与 MVP**：WebXR/Three + 回环壳；塔防逻辑（波次、索敌、弹道、经济）写成纯 TS 核心 + vitest 单测（与渲染分离，沿用 Neon Coaster 测试纪律）；GLB 按塔/敌 ID 加载。MVP（约 12–18 人日）：1 图、3 塔（各 1 级即可）、3+1 敌种、6 波、注视标记、结算、中英。**12-19 能交 MVP：是**（内容量克制，逻辑是成熟品类）；升级树、12 波、多地图、MR 真实桌面锚定、手机副窗观战列赛后。工期 **M**。

**风险与对策**：3D 塔防在 WebXR 内的性能（同屏 30+ 敌人 + 弹道）→ 敌人用低模 GLB + 实例化/合批，粒子用 Points，目标 72/90 fps 并在真机 Perfetto 验证；眼动标记与"注视建造台"的意图冲突（看敌人时不应误触建造）→ 建造只在建造态/建造台 hover 时响应，波次中建造台不接收放置；塔防内容调平衡耗时 → 波次表与经济用脚本模拟 + 单测，先保证"能赢也能输"的曲线。

---

## 05 · 眼拍节拍 Eye Beat（建议仓 `eye-beat-xr`）

**一句话钩子**：六块发光打击垫在身前排成半弧，音符沿弧线飞向判定环；眼睛锁住来音、捏合或指尖在节拍上敲下——连击越高，合成器里叠加的声部越多，音乐是游戏自己实时生成的。

**对标与品类**：节奏品类标杆是 Beat Saber（斩击）与移动端节奏大师；旧 brainstorm `vr-games-memes.md` Top3《摇光舞池》（裸手手势舞）与 Top4《Neon Slash》（节奏斩击）已占"舞蹈/斩击"语法，本案刻意做**判定型音游**：不斩、不跳，核心是"注视锁定 + 精准敲击"，且音乐全部由 Web Audio 程序化生成，从根上避开曲库许可与包体问题。

**核心循环**：
1. 选曲（3 首内置生成曲：Lo-fi 花园、8-bit 芯片、Synthwave 夜城，各 60–90 s）与难度（简单 4 垫 / 标准 6 垫 / 困难含双音）。
2. 音符从远处沿 3D 弧线飞向对应打击垫的判定环，提前约 1.2 s 出现；玩家注视来音时判定环变亮（gaze assist，不参与判定）。
3. 音符到达环的瞬间：裸手食指尖点垫 / 射线指向垫 + 捏合 / 手柄扳机 / 键盘键，触发判定。
4. 判定 Perfect（±60 ms）/ Good（±120 ms）/ Miss；连击增长，每 8 连击在合成音乐中叠加一层声部（玩家的表现直接改变编曲）。
5. 曲终结算评级（S/A/B/C）、准确率、最大连击、本地纪录；谱面种子码可约战同一谱面。

**眼手玩法**：
- 眼的角色是"锁定与预告"：注视即将到达的音符/垫时，该垫环放大 1.1 倍并显示倒计时收缩环，帮助玩家分配注意；菜单选曲/选难度全部 gaze + pinch。
- 手的角色是"节拍敲击"，三条等价路径：① 裸手追踪的食指尖触碰虚拟垫（继承 Echo Garden 已验证的指尖位置 + 5.5 cm 阈值方案）；② 手/射线指向垫 + 捏合（WebXR hand/transient-pointer，PICO 浏览器可用路径，MVP 主路径）；③ 手柄射线 + 扳机。桌面键盘 `D F J K L ;` 对应六垫。
- 纯眼手（眼 + 捏合）可通关：六垫中左右各三，双手捏合（或单手快速切换射线目标）均可；MVP 难度 4 垫（左右各二）保证单手捏合也能玩。
- 音频延迟校准：设置内提供 ±150 ms 偏移与"听节拍点按"校准小游戏；判定时钟用 `AudioContext.currentTime`，输入事件带时间戳。

**核心功能 5 条**：
1. 3 首程序化曲目：Web Audio 步进音序器 + 合成音色（鼓/贝斯/和弦/琶音），谱面事件与音序同源生成，音符必在节拍上；每首 3 难度谱面（JSON 事件表 + 生成器）。
2. 六垫半弧 3D 判定场 + 弧线音符飞行 + 判定环收缩；Perfect/Good/Miss 判定与连击。
3. 连击驱动的编曲层叠加（8/16/32 连击加层，Miss 掉层），让"打得好"听得见。
4. 完整反馈：命中粒子环、垫面脉冲回弹、触觉 12 ms、判定文字（中文"完美/不错/漏"）、空间声像（左垫左声）；结算评级卡 + 本地 Top + `EB-` 谱面码。
5. 首曲 30 秒事件驱动教练（"音符到环时捏合"）、延迟校准、减少动态/色弱模式（垫用颜色 + 形状 + 编号三重区分）、中英。

**为什么 PICO 上缺**：PICO 商店音游多为 Beat Saber 类移植或需要自有歌曲导入的工具（VR 单词斩的节奏砍击被差评"判定差、节奏过快、需手动导歌"，见 `pico-store-clones.md:140-143`）；没有一款眼手优先、自带许可干净音乐、判定严谨且把"连击改变编曲"做出来的空间音游。生成音乐方案同时解决曲库许可、包体与"无歌可玩"三个问题。

**可复用素材包名**：
- `quaternius/cyberpunk-game-kit/`（霓虹平台/标识/发光道具做打击垫与场景）；`quaternius/modular-sci-fi-megakit/`（结构件）。
- `kenney/crosshair-pack/`（判定环/准星风格，1609 PNG + 400 SVG）、`kenney/ui-pack-sci-fi/`（结算/菜单）、`kenney/game-icons/`（音符/星星/评级图标）。
- 音频（全部 CC0）：`kenney/digital-audio/`（63 OGG 电子音，做命中/UI）、`kenney/sci-fi-sounds/`（73 OGG）、`kenney/ui-audio/`、`kenney/music-jingles/`（结算）；背景音乐不用外部曲目，用 Echo Garden 式自研 Web Audio 合成（代码 MIT）。
- 字体：Orbitron（OFL，节奏游戏数字感）+ Noto Sans SC。
- 可选 P1：用户经 GazeDrop/SAF 导入自己的音乐，端侧 onset/节拍检测生成谱面（检测算法与误差需单独验证，不进 12-19 MVP）。

**手感要点**：
- 音游手感第一是判定准：判定以音频时钟为准、输入时间戳取事件最早时刻；提供延迟校准并把校准值持久化；Perfect 窗口 ±60 ms 在 72/90 fps 下约 4–5 帧，视觉判定环与音乐节拍严格对齐（环收缩到重合的时刻 = 节拍时刻）。
- 命中反馈不做顿帧（顿帧会破坏节奏预期），改用：垫面 scale 1.15→1 回弹（120 ms）、粒子环扩散、12 ms 触觉、命中音高随连击微升；Miss 时垫面变暗灰 + 低沉短音 + 轻触觉，不打断音乐。
- 音符飞行速度按 BPM 与提前量固定（1.2 s 到达），困难曲靠密度而非加快飞行（避免视觉跟不上）；同屏音符上限保证可读性。
- 连击加层的编曲变化要平滑（加声部用 8 小节过渡，不突兀）；结算时播放完整"满编"版本片段作为奖励。
- 裸手点垫的判定区域比视觉垫大 15%（容错），指尖位置用手部关节数据；捏合路径用射线与垫的相交。

**技术路线与 MVP**：WebXR/Three + Web Audio + 回环壳（Echo Garden 的音频/手部方案可直接参考）；谱面纯数据 + 判定纯函数 + vitest（用固定时间戳夹具测判定窗口）。MVP（约 10–15 人日）：2 首曲（Lo-fi + Chiptune）、标准难度 4–6 垫、捏合/键盘两路径（裸手列为尽力增强）、判定 + 连击加层 + 结算 + 校准 + 中英。**12-19 能交 MVP：是**；第三首曲、困难双音、裸手打磨、用户音乐导入列赛后。工期 **M**。

**风险与对策**：PICO 浏览器 WebXR 手追踪/捏合时序与音频延迟需真机实测（GAME_MATRIX 记录所有 WebXR 游戏都缺头戴前台验收）→ MVP 把手柄/键盘/捏合射线作为确定路径，裸手与眼动增强标注待实测；生成音乐的"好听度"风险 → 先用 Kenney Music Jingles/CC0 循环做备选音轨，合成器只做节拍与声部；评审现场环境嘈杂 → 支持头显扬声器/耳机与视觉完整判定（静音可玩，继承 Echo Garden 静音通关经验）。

---

## 06 · 切果园 Slice Orchard（建议仓 `slice-orchard-xr`）

**一句话钩子**：水果从果园上空抛起，你捏合划出一道发光刀光把它们切成两半，果汁四溅、连击升调；小心混在果堆里的炸弹——60 秒一局，每日同一种果波，带码约战。

**对标与品类**：《水果忍者》定义了"划切抛射物 + 连击 + 炸弹"的街机循环，是全球认知度最高的体感小游戏之一；PICO 商店有同类移植但多依赖手柄挥动、无眼手捏合刀光语法、无开源版本。本案把"划"从手柄挥动改成**捏合拖出的空间刀光丝带**（眼手射线轨迹），并复用 `gaze-repel-xr` 已验证的波次导演/挑战码/每日种子/立体声像全套模式。

**核心循环**：
1. 60 秒限时局（轻松 60 s / 标准 75 s / 硬核 90 s，沿用 Gaze Repel 三档节奏设计）。
2. 水果按确定性波次从场景下方/远处抛起（抛物线），每次 1–3 个，波次间隔与行程经重叠调优，出现"满屏果"时刻。
3. 玩家捏合按住产生刀光丝带，划过水果即切开；连续切中累积连击倍率；切到炸弹扣 5 秒 + 震屏。
4. 切中表现：两半果体 + 果汁粒子 + 顿帧 + 触觉 + 升调音效；漏切只断连击不扣命（休闲友好）。
5. 时间到 → 结算卡（切果数、最大连击、命中率、称号、1080×1350 分享图）+ `SO-` 挑战码 + 每日挑战（日期种子同波）+ 本地 Top10。

**眼手玩法**：
- 核心动作是"捏合 + 移动"：捏合按下后，射线/手部轨迹最近 120 ms 的采样点生成发光带状刀光（带宽度随速度变化、余晖 150 ms）；刀光段与水果球体做线段-球相交判定。注视用于菜单与结算，游戏中视线自然跟随水果（不强制 gaze 判定，避免眼疲劳）。
- 三条等价路径：① 捏合 + 射线移动（MVP 主路径，眼手合一：视线方向即射线）；② 裸手挥动（手部关节指尖轨迹生成刀光，增强体感）；③ 手柄挥动（手柄速度轨迹）；桌面鼠标按住拖动。
- 纯眼手（注视 + 捏合拖动）完整可玩；无手柄、无裸手追踪时不影响核心循环。
- 炸弹与特殊果有明确视觉/形状区分（炸弹黑色 + 红色引信闪烁 + 低沉提示音），首次出现有教练气泡"别切炸弹"。

**核心功能 5 条**：
1. 3 种原创低多边形水果（苹果/橙子/西瓜，Blender 脚本生成 + 程序贴图）+ 1 个彩蛋牛油果（`khronos/Avocado/`，CC0，Microsoft 2017 Public）+ 炸弹。
2. 刀光丝带渲染与线段-球切割判定；切分表现（预建两半模型弹出 + 果汁粒子，MVP 不做实时网格切割）。
3. 确定性波次导演（种子驱动）、三档难度、连击倍率、炸弹惩罚、漏切断连。
4. 结算卡 + 分享图（MediaStore/SAF 保存）+ `SO-` 挑战码（难度 + 种子 + 校验）+ 每日挑战 + 成就墙（移植 Gaze Repel 模式，TS 重写纯函数 + 单测）。
5. 果园场景（`stylized-nature-megakit` 树木/草地 + 木箱苹果桶道具）+ 空间音频（切割声按水果 x 位置声像，Web Audio Panner）+ 触觉分层 + 中英 + 首局教练。

**为什么 PICO 上缺**：切水果是"30 秒看懂、60 秒上瘾、适合录屏传播"的品类，天然契合 B 站/社区短视频与大赛路演；PICO 现有同类多为商业移植、手柄中心、画质与反馈粗糙；开源 + 眼手刀光 + 每日同波约战是明确空位。`gaze-repel-xr` 已证明这套"60–90 秒眼手街机 + 码 + 每日"的产品形态在 Space Pro 上成立且工程风险低。

**可复用素材包名**：
- `quaternius/stylized-nature-megakit/`（果园树木、灌木、岩石、草地，68 glTF，CC0）。
- `quaternius/fantasy-props-megakit/Exports/glTF/`：`FarmCrate_Apple.gltf`、`Barrel_Apples.gltf`、`FarmCrate_Carrot.gltf`、`Crate_Wooden.gltf`（果园道具与出生点装饰）。
- `khronos/Avocado/`（牛油果 GLB + 3 张 2048 贴图，CC0，Microsoft 2017）做彩蛋水果。
- `kenney/game-icons/`（水果/星星/炸弹类图标用于 UI 与成就）、`kenney/ui-pack/`。
- 音频：`audio/freesound/cute-sfx/`（3 个 CC0 boing：`576056_d4xx_cartoon-poing`、`878316_qvantor_8-bit-spring-boing`、`731262_sdroliasnick_cartoon-single-boing`，连击升调复用）、`kenney/impact-sounds/`（切开脆响/碰撞）、`audio/opengameart/roller-coaster/wind/`（`wind-woosh-loop.ogg`/`whoosh2.wav` 做刀光挥砍）、`kenney/digital-audio/`（炸弹/UI）、`audio/freesound/gentle-notification/`（结算）。
- 字体：Kenney Future（CC0）+ Noto Sans SC。

**手感要点**（本案成败全在 juice）：
- 刀光要有"刃"的质感：带状网格 +  additive 发光 + 宽度随挥动速度、尾部余晖淡出；快速挥动时刀光连续不断（采样插值 + 最小段长）。
- 切中反馈组合拳：40 ms hit-stop（timeScale 0.25 后恢复）+ 两半果沿切割法线弹开并旋转 + 12–18 粒果汁粒子（重力 + 颜色按果）+ 20 ms 触觉 + 脆响；三连切以上每连击音高半阶上升、触觉略增强。
- 抛射手感：水果抛物线初速与重力按舞台尺度标定，上升段略慢、下落加速；同波水果错开 120–250 ms 抛出，保证可逐个切；满屏波给大招/清屏? MVP 不做大招，靠连击倍率。
- 切炸弹：0.3 s 震屏（幅度衰减）+ 低频轰鸣 + 触觉 60 ms + 红色边缘渐晕 + 时间扣减大字；炸弹爆炸粒子用橙红但场景不出现近黑。
- 漏切：水果落地有"啪"的果汁痕 + 轻音，连击清零但不扣命，保持休闲；结算分享图沿用 Gaze Repel 的 1080×1350 版式与挑战码印码。
- 声像：切割音按水果在舞台的水平位置做等功率声像（Web Audio StereoPanner 或 PannerNode），与 Gaze Repel 的 `StereoPan` 同口径。

**技术路线与 MVP**：WebXR/Three + 回环壳；波次/码/每日为纯 TS 核心 + vitest（直接对照 `gaze-repel-xr` 的 Kotlin 纯函数行为移植）；刀光与粒子用 Three  BufferGeometry/Points。MVP（约 8–12 人日）：3 水果 + 炸弹、60 秒标准局、刀光判定、连击、结算卡 + 挑战码 + 每日、中英、CC0 台账。**12-19 能交 MVP：是**（十案中 E 分最高之一）；更多水果/特殊果、裸手轨迹打磨、MR 透视果园、成就墙扩列赛后。工期 **S–M**。

**风险与对策**：刀光-水果相交判定在快速挥动时穿透（隧穿）→ 用相邻采样点的线段扫掠 + 子步长；实时切半网格成本高 → MVP 用预制作两半模型 + 粒子，视觉上足够；WebXR 捏合轨迹在 PICO 浏览器的采样率待真机测 → 同时支持手柄/鼠标轨迹，判定用事件 + 帧采样双路。

---

## 07 · 凝视方块 Gaze Blocks（建议仓 `gaze-blocks-xr`）

**一句话钩子**：方块井就在眼前，你不用找方向键——**眼睛看哪一列，方块就滑到哪一列**；捏合点一下旋转，长按硬降。经典方块规则 + 眼动列映射，把最熟的街机做成 Space Pro 上最顺手的眼手游戏。

**对标与品类**：俄罗斯方块是全球认知度最高的街机规则（规则本身不受版权保护，但产品名与特定视觉/音效不使用任何商业 IP）；VR/空间方块游戏多为手柄操作或 2D 面板移植。本案的核心差异是**注视列映射**这一原生眼手语法：眼动射线与井面交点的 x 坐标直接决定横向位置，配合捏合时长区分旋转/硬降，纯眼手即可高速游玩。

**核心循环**：
1. 主窗是 10×20 方块井（竖幅大窗或空间 Stage），7 种原创圆角果冻四格骨牌按 7-bag 随机序列下落。
2. 眼睛注视井内某列 → 幽灵块显示落点，当前块以 120 ms 快速插值滑向目标列（带挤压拉伸）。
3. 捏合单击 = 顺时针旋转（带墙踢简化）；捏合长按 ≥ 250 ms（进度环提示）= 硬降。
4. 满行消除：白光闪 + 粒子 + 琶音；一次消 4 行触发慢镜与称号；每 10 行提速一级。
5. 模式：经典马拉松（无尽冲分）、40 行冲刺（计时）、每日挑战（日期种子的 7-bag 序列，同日同开局）；本地 Top10。

**眼手玩法**：
- 注视映射：眼动射线与方块井平面（或井底部）求交，x 归一化到 10 列并吸附；120 ms 防抖 + 列滞回（视线在列边界附近不抖动）；丢眼跟踪时保持当前列并显示"视线丢失"温和提示。
- 捏合时长双动作：短捏（<250 ms 松开）= 旋转；长捏（≥250 ms，捏合点旁出现环形进度）= 硬降。这是从 `gaze-repel-xr` 的 600 ms 满蓄状态机迁移的交互模式，首局教练用真实事件教一次"点一下转、按住落"。
- 兜底按钮与多输入：井侧有旋转/硬降/暂存三个 ≥ 60 dp 大按钮，可 gaze-dwell 或 pinch 点按；手柄摇杆移动 + A 旋转 + RT 硬降 + Y 暂存；键盘 `←→` 移动、`↑/X` 旋转、`Space` 硬降、`C` 暂存、`P` 暂停。
- 纯眼手完整可玩：眼控列移动 + 短捏旋转 + 长捏硬降 + gaze 按钮暂存/暂停。

**核心功能 5 条**：
1. 完整方块规则：7-bag 随机、旋转 + 简化墙踢、幽灵块、暂存（hold）、下 3 个预览、硬降/软降计分、消行/四消、等级提速、游戏结束与重开。
2. 眼动列映射输入 + 捏合时长手势 + 凝视防抖/丢失保持；三档眼动灵敏度。
3. 三种模式（马拉松/40 行冲刺/每日种子）+ 本地 Top10 + 成就（首消、四消、10 级等 12 个，模式参照 Gaze Repel 成就墙）。
4. 白色液态玻璃 UI + 马卡龙果冻块（圆角 + 渐变 + 轻微清漆高光）、消行粒子/震屏/触觉、合成或 CC0 音效。
5. 多窗口：主井窗 + 副窗（下 3/暂存/分数/等级/时间）+ 设置窗（灵敏度、音效、减少动态、色盲模式）；中英双语。

**为什么 PICO 上缺**：方块类是长尾常青品类，但 PICO 上的方块游戏要么是普通 2D 安卓窗口（眼手优势为零），要么是手柄 3D 变体；"注视选列"把眼追这一 Space Pro 核心能力变成核心玩法而非菜单指针，且 S 级工作量、规则零风险、评审与用户都能立刻上手，是 12-19 确定性最高的游戏候选之一。

**可复用素材包名**：
- 视觉主体程序化（Compose Canvas 绘制圆角果冻块或 Three 圆角盒），不需要模型包；UI 用 `kenney/ui-pack/`（870 PNG + 434 SVG + Kenney Future 字体，CC0）与 `kenney/game-icons/`。
- 音频：`kenney/digital-audio/`（63 OGG 电子音：移动/旋转/消行）、`kenney/interface-sounds/`（UI）、`kenney/impact-sounds/`（硬降低音 thud）、`kenney/music-jingles/`（四消/升级短句）；消行琶音也可用 WebAudio 合成（与 05 共用合成器思路）。
- 字体：`fonts-icons/fonts/noto-sans-sc/`（中文）+ Kenney Future（数字/标题，CC0）。
- 图标：`fonts-icons/icons/lucide/`（ISC，保留 LICENSE）的 pause/rotate/trophy/clock 等。

**手感要点**：
- 块的"果冻感"：移动时 squash（横向压缩 0.92）+ 到位回弹；旋转用 80 ms 弹性插值而非瞬切；硬降有拖影（最近 3 帧残影）+ 落地尘粒 + 15 ms 触觉 + 低频 thud。
- 消行：满行先白闪 60 ms → 行块向两侧粒子化消散 → 上行琶音（消 1–4 行音高/层数递增）+ 触觉（单行 10 ms，四消 40 ms 双脉冲 + 0.2 s 慢镜）；分数数字滚动 + 连击提示。
- 眼控跟手：列切换延迟目标 ≤ 100 ms（眼动采样 + 防抖后），块的横向插值 120 ms 跟手但不晕；幽灵块始终清晰显示落点，降低眼控不确定性。
- 速度曲线：每 10 行一级，下落间隔从 0.8 s 降到 0.08 s（经典曲线），但眼控列移动速度不受等级影响（插值恒定），保证高速时眼手仍可控。
- 暂停/失焦自动暂停（系统面板打开、佩戴传感器? 用 lifecycle/XR 遮挡事件）；游戏结束有液态玻璃结算卡 + 再来一局大按钮（gaze + pinch 一键）。

**技术路线与 MVP**：Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose（与 `gaze-repel-xr` 同栈，注视 hover/click 命中层、SoundPool、Vibrator、Roborazzi 截图均可直接复用）；游戏核心（棋盘、7-bag、消行、计分、每日种子）为纯 Kotlin + JUnit 单测。MVP（约 5–8 人日）：经典马拉松完整规则 + 眼控列 + 捏合双动作 + 键盘兜底 + 结算/本地榜 + 中英。**12-19 能交 MVP：是（把握最大）**；40 行冲刺、每日挑战、成就墙、分享图列 P1。工期 **S**。

**风险与对策**：Spatial Compose 中眼动 hover 坐标到棋盘列的映射需真机标定（Gaze Repel 的 StageGeometry 同源方案可复用）→ 先在桌面 Roborazzi/鼠标模拟 + 真机尽早验证；长捏与系统捏合手势/返回冲突 → 捏合事件在游戏 Stage 内消费，长按阈值与取消链有夹具测试；眼动疲劳 → 提供键盘/手柄完整路径与"减少眼动模式"（方向键/摇杆移动为主）。

---

## 08 · 一桌五子棋 Gaze Gomoku（建议仓 `gaze-gomoku-xr`）

**一句话钩子**：真实感木纹棋盘浮在眼前，目光扫到哪个交叉点，半透明棋子就落在哪个点——"看哪下哪"是眼追最自然的棋类表达；三档 AI、本地双人、悔棋提示、棋谱码复盘。

**对标与品类**：五子棋/围棋是零授权风险的传统棋类；PICO 国区盘点提到《桌游宇宙》¥59.9（多桌游合集，`pico-store-clones.md:213` 价格带举例），但未见眼手原生、AI 扎实、可分享棋谱的五子棋。国际 VR 棋类（如 Chess Club 类）验证桌面棋类在头显中的持久玩法。本案聚焦五子棋（规则与 AI 工作量可控），围棋列远期。

**核心循环**：
1. 主窗为 15×15 棋盘（MVP 用 Spatial Compose 大窗或空间 Stage 中 0.9 m 棋盘），选择模式：人机（三档 AI）/ 双人热座。
2. 注视交叉点 → 幽灵棋子（执子方颜色半透明）+ 坐标读数（如 `H8`）+ 吸附环；捏合落子（棋子弹入 + 木石音效 + 触觉）。
3. 交替行棋；AI 档在玩家落子后 0.3–1.2 s 思考（显示"对手思考中"，不卡死 UI）并落子。
4. 五连判定 → 胜利连线发光 + 钟声 + 结算卡（步数/用时/难度/胜率）；可悔棋、看提示（AI 推荐点闪烁）、认输、重开。
5. 对局可导出棋谱码（落子序列编码 + 校验），朋友输入码载入复盘（逐步回看）；本地保存最近对局。

**眼手玩法**：
- 落子是唯一核心动作，做到极致顺滑：眼动射线与棋盘平面求交 → 最近交叉点吸附（格距在 0.9 m 棋盘上约 6 cm，角尺寸约 3.8°，眼追精度足够；同时提供"局部放大"开关与坐标读数辅助）。
- 捏合落子；也支持注视交叉点停留 600 ms 自动落子（dwell 模式，给眼动不便用户，进度环可见可取消）。
- 菜单/模式/悔棋/提示/重开全部 gaze + pinch，按钮 ≥ 60 dp；手柄射线 + 扳机等价；键盘方向键移动光标 + Enter 落子。
- 双人热座：同一头显轮流，落子后屏幕提示"请黑方/白方"，副窗可显示当前执子与计时；不需要第二台设备。

**核心功能 5 条**：
1. 完整五子棋规则（15×15、任意方向五连即胜、平局判定；MVP 不做禁手，文案写明"无禁手规则"）。
2. 三档 AI：新手（候选点随机 + 基础棋型）、标准（Alpha-Beta 深度 2–4 + 棋型评分）、高手（深度 6 + 候选剪枝 + 攻防权重）；纯 Kotlin 纯函数 + 固定棋局单测。
3. 悔棋（人机回退两步、热座回退一步）、提示（AI 给出推荐点 + 理由棋型）、认输/重开、对局存档与续局。
4. 棋谱码（`GM-` + base32 落子序列 + 校验和）导出/输入复盘；最近 20 局本地记录。
5. 精致棋盘视觉：`polyhaven/textures/dark_wood`/`herringbone_parquet` 木纹棋盘、`marble_01` 或 `brown_leather` 质感棋子/棋罐、落子动画、胜利连线、空间音效与触觉；中英 + 无障碍（色盲友好：黑白子加边框/高光区分、热区放大、字号可调）。

**为什么 PICO 上缺**：棋类是家长愿意给孩子用、评委愿意现场试、生命周期极长的品类；PICO 上的棋类多为 2D 平板窗口或手柄光标，没有把眼动落点做成核心交互的作品。Space Pro 的眼追 + 彩色透视 + 大空间正好支撑"眼前一张棋盘"的安静高质量体验，且与大赛"多窗口、眼手、完成度"评分取向高度契合。

**可复用素材包名**：
- `polyhaven/textures/dark_wood/`、`wood_floor/`、`herringbone_parquet/`（棋盘木纹，CC0 2K PBR）；`polyhaven/textures/marble_01/`（白子/大理石质感）、`polyhaven/textures/brown_leather/`（棋罐/垫）。
- `polyhaven/models/` 可选 `WoodenChair_01`、`potted_plant_01` 做书房环境点缀（P1）。
- 音频：`kenney/impact-sounds/`（选短促木质敲击做落子"嗒"）、`kenney/interface-sounds/`（UI）、`audio/freesound/gentle-notification/`（胜利钟 `619840...jingle`/`717771...victory-chime`，CC0）、`audio/opengameart/gentle-notification/`（`pwl/bell-ding`、`railkill/kalimba-two-notes`）。
- UI/图标：`kenney/ui-pack/`、`kenney/game-icons/`；Lucide `undo-2`/`lightbulb`/`rotate-ccw`（ISC，留 LICENSE）；字体 Noto Serif SC（`fonts-icons/fonts/noto-serif-sc/`，OFL）做棋谱/结算的衬线中文，Noto Sans SC 做 UI。

**手感要点**：
- 落子是棋类手感的全部：棋子从棋盘上方 8 cm 处快速落下（120 ms ease-in）+ 触盘瞬间 10 ms 触觉 + 木质"嗒"声（音量随落子速度微变）+ 棋子轻微回弹缩放；AI 落子同样有动画但思考期间棋盘可交互（悔棋等）。
- 注视吸附要"准而不粘"：幽灵子跟随最近交叉点，移动到相邻点有 60 ms 过渡；坐标读数实时更新；dwell 落子的进度环在视线移开时取消。
- 胜利演出：五连棋子依次发光连线（沿五子顺序点亮金线）+ 钟声和弦 + 棋子微光脉冲 + 结算卡淡入；不做夸张粒子，保持安静棋馆气质。
- AI 思考不阻塞：用协程/后台线程跑搜索，思考时显示三点动画；高手档思考上限 1.5 s（超时返回当前最佳），避免等待焦虑。
- 声音克制：落子声是主反馈，BGM 可选极低音量的环境（`audio/freesound/museum-gallery/` 安静环境音 CC0）或默认关闭；提供音效/触觉独立开关。

**技术路线与 MVP**：Kotlin + Spatial Compose（棋盘用 Canvas 绘制或 Compose 网格 + 纹理）；AI/规则/棋谱码为纯 Kotlin + JUnit（棋型评分、五连判定、码编解码带向量测试）。MVP（约 6–10 人日）：15×15、三档 AI（标准/高手可先两档）、热座、悔棋、提示、结算、棋谱码复盘、中英。**12-19 能交 MVP：是**；MR 真实茶几锚定（复用 spatialpuzzle 平面内核）、围棋、在线/异步对局列赛后（在线需服务端，与离线优先原则冲突，可走挑战码异步）。工期 **S**。

**风险与对策**：眼动在棋盘边缘的精度与疲劳 → 吸附 + 放大模式 + 键盘完整路径；AI 强度难调 → 三档用搜索深度 + 随机扰动区分，并用固定棋局测试"新手会漏防、高手能赢简单布局"；木纹 PBR 在 Compose Canvas 里的呈现 → MVP 可用预渲染棋盘图（Pillow/Blender 出图）或直接 Canvas 渐变 + 木纹贴图，真机再调。

---

## 09 · 湖畔钓集 Gaze Fishing（建议仓 `gaze-fishing-xr`）

**一句话钩子**：坐在晨湖边，目光点选水面涟漪，捏合挥竿抛线；浮标猛地一沉——在收缩环重合的瞬间捏合刺鱼，溜鱼、收线，把 7 种会动的 CC0 低模鱼一条条收进空间图鉴。

**对标与品类**：Real VR Fishing（Quest 标杆，图鉴 + 多钓点 + 放松循环）验证钓鱼品类在 VR 的长线留存；PICO 中国区游戏畅销榜 2026-12-04 有《实况钓鱼》¥48.9（`pico-store-clones.md:121`），说明国区付费需求真实存在。我们做开源、眼手优先、图鉴收集驱动的版本，素材库恰好有 `quaternius/lowpoly-animated-fish/` 的 7 种带动画鱼，主题与资产精确匹配。

**核心循环**：
1. 选择钓点/时段（MVP 1 个晨湖；正式 3 湖 × 晨/昏/夜），进入固定坐姿湖岸视点。
2. 注视水面选择钓点（涟漪区高亮 + 落点圈）→ 捏合挥竿抛投（甩动速度定距离，落点圈显示）。
3. 等待咬钩：浮标随波起伏，环境鸟鸣/水声；可看到水下鱼影游过（提示鱼群）。
4. 咬钩瞬间：浮标猛沉 + 提示音 + 双脉冲触觉 + 收缩判定环；在环与目标环重合窗口内捏合刺鱼（Perfect/Good）。
5. 溜鱼：张力环随鱼挣扎摆动，捏合按住收线、张力进红区时松开（简化张力玩法）；鱼体力耗尽 → 出水动画 + 物种卡（名称/稀有度/体重/长度）。
6. 入图鉴（7 种鱼 + 重复鱼折算金币/经验），解锁钓竿升级与新钓点；会话可连续垂钓，单条循环 20–40 秒。

**眼手玩法**：
- 选点用注视射线与水面求交（水面是大平面 + 波浪 shader，交点取平均高度）；抛竿用捏合甩动（与 01 高尔夫甩杆同构但语义是挥竿，力度映射抛距 + 抛投弧线）。
- 咬钩判定是"眼 + 手"的节奏窗口：眼睛看浮标/收缩环，捏合时机判定；刺鱼窗口 0.8 s，过早/过晚都脱钩（过早惊鱼、过晚吐钩）。
- 溜鱼阶段用捏合状态（按住收线/松开泄力）+ 张力环视觉 + 间歇触觉；也提供"自动溜鱼"无障碍开关（只做刺鱼时机）。
- 全流程眼手可达；手柄射线 + 扳机等价；键盘 `Space` 抛/刺/收（长按收线）。

**核心功能 5 条**：
1. 完整钓鱼循环（选点→抛→等→咬→刺→溜→上岸→图鉴）与张力/体力模型。
2. 7 种鱼图鉴：转换 `lowpoly-animated-fish` 的 FBX 动画为 GLB（Blender 脚本可复现），每种鱼有独立咬钩率/挣扎参数/稀有度/体重区间；MVP 先 4 种。
3. 1 个晨湖场景（MVP）：`stylized-nature-megakit` 岸树/岩石/芦苇 + 程序化水面 shader（反射/波纹）+ 鸟鸣水声环境；正式版 3 钓点。
4. 图鉴/收集系统：物种卡、收集进度、重量纪录、钓竿升级（线强度/判定窗加宽）、本地存档。
5. 反馈与表现：抛竿 whoosh/入水扑通/涟漪粒子、咬钩多通道提示（音/触觉/视觉，静音可玩）、鱼出水甩尾动画、稀有鱼金光 + jingle、结算卡与每日"今日鱼讯"种子。

**为什么 PICO 上缺**：钓鱼是"放松 + 收集"双驱动的常青品类，PICO 国区已有付费《实况钓鱼》在畅销榜但未见开源眼手版；Space Pro 的彩色透视/MR 与眼追适合"安静湖畔 + 注视浮标"的低刺激体验，也契合大赛健康/休闲取向与亲子用户；素材匹配度是十案中最巧的（动画鱼包 + 鸟鸣 + 水声全在库）。

**可复用素材包名**：
- `quaternius/lowpoly-animated-fish/`（7 种鱼/海洋生物 FBX 动画，29 文件 4.9 MB，CC0；用 `/opt/homebrew/bin/blender -b --python` 脚本批量转 GLB 并保留动画，脚本入仓 `tools/blender/`）。
- `quaternius/stylized-nature-megakit/`（湖岸植被/岩石）；`quaternius/lowpoly-animated-animals/` 或 `ultimate-animated-animals-glb/`（湖边鹿/狐点缀，12 个自包含 GLB 含动画）。
- `polyhaven/models/potted_plant_01/` 等不直接相关；水面用自研 shader + `ambientcg/`? 无水体材质包，用程序化法线波纹。
- 音频：`audio/freesound/garden-birds/`（6 个 CC0 鸟鸣 × ogg+mp3，文件名含作者 ID）、`audio/opengameart/garden-birds/`（`birds-isaiah658.ogg`、`bird-chirping.wav`、`choco-birds-forest/run/naptime`、`park-ambience-birds.wav` 449 s）、`audio/opengameart/ambient-atmosphere/sfx-loops/water_flowing.ogg`（水流循环）、`audio/opengameart/roller-coaster/wind/`（微风 whoosh）、`kenney/impact-sounds/`（入水低频/水花）、`audio/freesound/gentle-notification/`（咬钩提示/收获钟）、`audio/freesound/cute-sfx/`（稀有鱼 boing）。
- UI：`kenney/ui-pack/`、`kenney/game-icons/`（fish? 若没有用 `kenney/game-icons-expansion` 或 Lucide `fish` 图标，`fonts-icons/icons/lucide/` ISC）；字体 Noto Sans SC + Kenney Future。

**手感要点**：
- 等待期不能无聊：浮标随波 2–3 cm 起伏 + 水面涟漪缓慢扩散 + 远处鱼影游过 + 鸟鸣方位感（空间音频）；咬钩前 1–2 s 给轻微"鱼碰饵"信号（浮标小抖 + 轻音），让高手有预判。
- 咬钩瞬间是全案最强反馈点：浮标猛沉 15 cm + 水花粒子 + 清脆提示音 + 触觉双脉冲（30 ms + 20 ms 间隔 120 ms）+ 判定环弹出；判定环收缩速度按鱼种难度。
- 溜鱼张力要"可读"：张力条颜色绿→黄→红 + 鱼线振动视觉（线抖动幅度随张力）+ 触觉间歇脉冲频率随张力；玩家在绿区捏合收线、红区松开，鱼挣扎有周期性（纯函数状态机 + 单测）。
- 鱼上岸：鱼从水面划出带水花粒子 + 播放甩尾动画 + 慢镜 0.4 s（稀有鱼更长）+ 物种卡翻入图鉴（卡片 3D 翻转 + 稀有度光效 + jingle）。
- 抛竿手感：挥竿有竿梢弯曲（简单骨骼/缩放）+ whoosh 声像随挥动；入水"扑通"用低频 impact + 涟漪环；落点圈在水面持续显示到浮标落定。
- 节奏尊重放松定位：无倒计时压迫（刺鱼窗口除外）、无失败惩罚（脱钩只是鱼走了）、可随时收竿结算。

**技术路线与 MVP**：WebXR/Three + Web Audio + 回环壳；鱼动画 GLB 转换脚本先行验证；钓鱼状态机（等待/咬钩/判定/张力）为纯 TS + vitest。MVP（约 10–15 人日）：1 湖晨景、4 鱼（转换 4 个 GLB）、完整循环、图鉴骨架（4 卡 + 进度）、三档输入、中英。**12-19 能交 MVP：是**；7 鱼全图鉴、3 钓点时段、钓竿升级、每日鱼讯、MR 真实桌面/房间水边?（MR 水面不现实，保持 VR 湖景）列赛后。工期 **M**。

**风险与对策**：FBX 动画转 GLB 的兼容性（库内鱼包是 FBX+OBJ/Blend）→ 先写 Blender 无头转换脚本并核验动画片段，失败则用 `quaternius/ultimate-animated-animals-glb` 式已有 GLB 镜像思路或程序化摆尾；水面 shader 在 SM8850P 上的帧率 → 简单波纹 + 反射探针? MVP 用假反射（天空色渐变 + 高光）；钓鱼节奏在评审演示时等待过长 → 提供"演示模式"缩短等待（5 s 内必咬）与快速档。

---

## 10 · 折光工坊 Prism Table（建议仓 `prism-table-xr`）

**一句话钩子**：一张暗色光台上，光源射出光束；你转动镜子、摆上棱镜与分光器，让光拐过弯、穿过滤色片，点亮每一颗水晶——光路每一次改动都实时重算，解谜的爽点是"看见光按你的设计走通"。

**对标与品类**：光学折射/反射解谜是成熟的小而精品类（PC/手机上的 Optica、Laser 类谜题与《The Room》式桌面机关的空间感）；旧 brainstorm 中魔法符文/黑客解谜是题材化复杂机关，本案做**纯光学规则 + 茶几光台**的极简解谜，规则可单测、关卡可数据化、视觉天然适合截图与路演。

**核心循环**：
1. 每关给定光源（固定方向光束）、若干元件（平面镜/棱镜/分光镜/滤色片/阻挡墙）与目标水晶（需特定颜色/数量的光）。
2. 观察光路现状（光束实时渲染，被墙吸收处有红点）；注视选中元件 → 高亮 + 角度/位置读数。
3. 捏合拖动移动（网格吸附 5 cm）或旋转（手部水平位移或旋转环，15° 吸附步进 + 触觉 tick）。
4. 每次变更立即重算光路（反射/折射/分光/滤色的射线追踪），光束视觉同步更新。
5. 所有水晶被正确颜色的光点亮 → 通关仪式（光束沿路径依次充能、水晶脉冲、和弦钟声、星级按元件数/步数）→ 下一关；可撤销/重置/提示。

**眼手玩法**：
- 选中：注视元件 200 ms 或捏合射线点中 → 元件描边发光 + 弹出角度环与操作按钮。
- 旋转：选中后捏合元件并左右移动手，元件按手部水平位移旋转、每 15° 吸附（带刻度音 + 10 ms 触觉）；也可注视角度环上的 ±15° 大按钮捏合步进（纯眼手最稳路径）。
- 移动：捏合拖动到光台网格槽位，松手吸附；拆除/放回零件架用按钮。
- 全局按钮（撤销/重置/提示/选关）为空间大按钮，gaze + pinch；手柄射线 + 扳机等价；桌面鼠标拖拽 + `R` 旋转 15°、`Z` 撤销、`H` 提示。
- 纯眼手完整通关：注视选件 → 角度按钮/捏合旋转 → 捏合移动 → 看光束反馈 → 通关。

**核心功能 5 条**：
1. 光路求解器（纯 TS/Kotlin 纯函数 + 单测）：线段与平面反射、棱镜固定偏折、分光（一束变两束各半强度）、滤色（RGB 通道）、阻挡吸收、多水晶目标判定；支持最多 6 次反射的递归/迭代追踪。
2. 8 个教学曲线关卡（MVP）：1–3 单镜反射、4 双镜接力、5 棱镜偏折、6 分光双目标、7 颜色滤片、8 综合；关卡 JSON 数据驱动 + 每关提示文本。
3. 元件交互与吸附（15°/5 cm）、撤销栈、重置、提示（高亮一个正确元件位）、星级（最少操作）。
4. 光束渲染：发光带状/圆柱光束 + 辉光（additive +  bloom 可选）、反射点光斑、水晶充能动画、通关和弦；`quaternius/sci-fi-essentials-kit` 的 emissive 道具做光源/水晶外壳。
5. 多窗口：主光台 Stage + 副窗关卡列表/进度/星级 + 设置（亮度、减少动态、音效）；本地进度存档 + 中英。

**为什么 PICO 上缺**：空间解谜是大赛与商店的常青评分品类（Puzzling Places 式拼图在 PICO 有 1520 评分、91%，见 `pico-store-clones.md:99`，证明解谜用户付费与口碑），但光学光路这种"规则清晰、眼手 manipulation 为核心、零内容依赖"的小解谜未见开源眼手作品；它与 SpatialPuzzle（切块拼合）、Meme Museum（修复）机制完全不同，且开发风险集中在可单测的光路数学。

**可复用素材包名**：
- 台面/材质：`polyhaven/textures/marble_01/`（光台大理石）、`polyhaven/textures/dark_wood/`（木框）、`polyhaven/textures/metal_plate_02/`（金属元件底座）、`ambientcg/MetalPlates017A`（scifi 面板）。
- 模型：`quaternius/sci-fi-essentials-kit/`（37 glTF + 4096 PBR/emissive，光源/接收器/科幻道具外壳）、`quaternius/modular-sci-fi-megakit/`（栏杆/管道/平台）；镜子/棱镜用程序化几何 + 高金属/透射材质（参考 Khronos glTF 样例的材质用法，不拷资产；`khronos/TransmissionTest/` 为 CC0 材质回归参考）。
- UI：`kenney/ui-pack-sci-fi/`、`kenney/crosshair-pack/`、`kenney/game-icons/`；Lucide `sun`/`zap`/`rotate-cw`/`undo-2`/`lightbulb`（ISC，留 LICENSE）；字体 Orbitron + Noto Sans SC。
- 音频：`kenney/sci-fi-sounds/`（激光 hum/切换 73 OGG）、`kenney/digital-audio/`（旋转刻度/UI）、`kenney/interface-sounds/`、`audio/freesound/gentle-notification/`（通关和弦钟）、`kenney/music-jingles/`（关卡完成短句）；环境用 `audio/freesound/ambient-atmosphere/221570_alaskarodriguez_spacecraft-hum`（CC0 低嗡，低音量）。

**手感要点**：
- 光路反馈零延迟是本类游戏的爽点：松手/吸附的同一帧重算并更新光束（求解器是微秒级纯函数），光束变化用 120 ms 的亮度/宽度过渡而非延迟出现。
- 旋转刻度感：每 15° 吸附有轻微触觉 tick + 刻度音 + 角度读数数字跳动；接近正确角度时（与关卡解差 ≤ 15°）刻度音变亮一档（隐性引导，不直接给答案）。
- 光束视觉：光束用细圆柱 + additive 外层辉光 + 反射点小光斑；颜色随滤片变化（白光 → 红/蓝/绿）；强度在分光后衰减（视觉上略细/略暗），让玩家理解分光。
- 错误反馈温和：光打到阻挡墙时接触点红色微光 + 吸收音（短低噪），不报错、不惩罚；水晶未点亮时灰暗，点亮时沿光路依次充能（每段 80 ms 延迟波）。
- 通关仪式：所有水晶点亮后光束整体增亮 + 水晶脉冲 + 三音和弦（WebAudio 或 jingle 裁剪）+ 触觉双脉冲 + 星级弹出；撤销操作有元件回位动画与反向音。
- 关卡节奏：每关 1–3 分钟，8 关 MVP 约 20 分钟；提示按钮分三级（文字提示 → 高亮元件 → 显示正确角度），避免卡关流失。

**技术路线与 MVP**：WebXR/Three（光束用自定义带状几何或 TubeGeometry + 发光材质）+ 回环壳；光路求解器为纯 TS + vitest（反射角、分光、滤色、8 关解的固定断言）。MVP（约 8–12 人日）：8 关、4 类元件、撤销/重置/三级提示、星级/进度、中英。**12-19 能交 MVP：是**；更多关卡（30+）、元件（棱镜色散/光开关）、MR 真实桌面光台（用平面锚定把光台放到真实茶几）、关卡编辑器列赛后。工期 **S–M**。

**风险与对策**：光路追踪在复杂多元件下的性能与正确性 → 限制反射次数与元件数，求解器纯函数 + 关卡解测试；光束渲染在透视/MR 下的可读性 → MVP 用 VR 暗色工坊（光束自发光最清晰），MR 模式等真机调曝光；眼手旋转的精度（15° 步进已吸附，风险低）；关卡设计质量 → 先做 8 关并在桌面用鼠标走查每关可解。

---

## 2. 素材与许可速查（十案引用去重）

| 素材包（`pico-asset-library/` 相对路径） | 许可 | 用于案子 | 入库核对 |
|---|---|---|---|
| `kenney/marble-kit/`（162 GLB 轨道件） | CC0-1.0 | 03（主）、01（机关借用） | 目录 + `Models/GLB format/` 实测 |
| `kenney/tower-defense-kit/`（160 GLB） | CC0-1.0 | 04（主） | CATALOG §10 |
| `kenney/tower-defense-top-down/`（603 PNG） | CC0-1.0 | 04（图鉴/2D 降级） | CATALOG §10 |
| `kenney/mini-skate/`（42 GLB 滑板场） | CC0-1.0 | 01 | CATALOG §1 |
| `kenney/ui-pack/`、`ui-pack-sci-fi/`、`game-icons/`、`game-icons-expansion/`、`crosshair-pack/` | CC0-1.0 | 01–08、10 | 目录实测 |
| `kenney/interface-sounds/`、`ui-audio/`、`impact-sounds/`、`sci-fi-sounds/`、`digital-audio/`、`music-jingles/` | CC0-1.0（OGG） | 全部 | CATALOG §8.1 |
| `quaternius/stylized-nature-megakit/`（68 glTF 自然） | CC0-1.0 | 01、03、06、09 | 目录实测 |
| `quaternius/cyberpunk-game-kit/`（71 套） | CC0-1.0 | 02、05 | CATALOG §2.1 |
| `quaternius/fantasy-props-megakit/`（Coin/Chest/Apple Crate 等 glTF） | CC0-1.0 | 03、06 | `Exports/glTF/` 实测 |
| `quaternius/lowpoly-animated-fish/`（7 动画鱼） | CC0-1.0 | 09（主） | CATALOG §4 |
| `quaternius/lowpoly-animated-monsters/`、`animated-easy-enemies/`、`bestiary-dungeon-monsters-kit/` | CC0-1.0 | 04 | CATALOG §4/§10 |
| `quaternius/sci-fi-essentials-kit/`、`modular-sci-fi-megakit/` | CC0-1.0 | 02、05、10 | 目录实测 |
| `quaternius/lowpoly-animated-animals/`、`ultimate-animated-animals-glb/` | CC0-1.0 | 09（点缀） | CATALOG §4 |
| `polyhaven/hdri/moonless_golf/`（2K 夜景高尔夫 HDRI） | CC0-1.0（Greg Zaal） | 01（主环境） | CATALOG §5 |
| `polyhaven/textures/dark_wood/`、`wood_floor/`、`herringbone_parquet/`、`marble_01/`、`brown_leather/`、`granite_tile/` | CC0-1.0（2K PBR 五图） | 02、08、10 | `polyhaven/textures/` 目录实测 |
| `polyhaven/models/wooden_crate_01/`、`wine_barrel_01/`、`potted_plant_01/` | CC0-1.0 | 03、06、08（P1） | `polyhaven/models/` 实测 |
| `khronos/Avocado/`（GLB + 2K 贴图） | CC0-1.0（Microsoft 2017 Public） | 06（彩蛋） | CATALOG §3/§9 |
| `audio/freesound/cute-sfx/`（boing/giggle ×6） | CC0-1.0 | 01、03、06、09 | CATALOG §6.4/§11.10 |
| `audio/freesound/gentle-notification/`（胜利 stinger ×2 等） | CC0-1.0 | 01、03、08、09、10 | CATALOG §6.4 |
| `audio/freesound/garden-birds/`、`audio/opengameart/garden-birds/` | CC0-1.0（除 `morning-birdsong.flac` CC-BY） | 09 | CATALOG §4 |
| `audio/opengameart/ambient-atmosphere/sfx-loops/`（rolling/water_flowing/alarm 等 30 OGG） | CC0-1.0 | 03、04、09 | CATALOG §5 |
| `audio/opengameart/roller-coaster/crowd/`、`wind/` | CC0-1.0 | 02（欢呼）、06（whoosh）、09（风） | CATALOG §1 |
| `fonts-icons/fonts/noto-sans-sc/`、`noto-serif-sc/` | SIL OFL 1.1（随附 OFL.txt） | 全部中文文案 | CATALOG §7 |
| `fonts-icons/icons/lucide/`（ISC）、`tabler/`（MIT） | 宽松（保留 LICENSE） | 04、07、08、09、10 图标 | CATALOG §6.3 |

许可动作统一要求：每个新仓建 `ASSET_CREDITS.md`（或 `web/art/CREDITS.json` 式机器台账），逐包写名称、作者/来源 URL、许可；Kenney/Quaternius/Poly Haven/ambientCG 为 CC0 无法定署名义务但按库内惯例写建议致谢；任何 CC-BY 音频（如 Gregor Quendel 欢呼、Eric Matyas 音乐、Brylie Oxley 鸟鸣）要么不进 MVP，要么按 `CATALOG.md §12.2` 的署名文本完整署名；字体随包附 OFL；图标集保留 LICENSE。公开仓内容不出现素材库本机绝对路径，文档与代码中用 `pico-asset-library/<包名>` 相对引用或在构建脚本里配置 `ASSET_LIB` 环境变量。

---

## 3. 跨案工程与排期建议（给主线程与 judge）

- **12-19 窗口（今天 2026-12-05，剩 14 天）建议并行 2–3 个 S 级切片**：07 凝视方块（Kotlin Compose，5–8 人日，眼控列映射是新语法但规则零风险）、08 一桌五子棋（Kotlin Compose，6–10 人日，AI 纯函数可测）、06 切果园（WebXR 壳 + 移植 Gaze Repel 码/波次模式，8–12 人日，传播性最强）。这三个都不依赖未验证的 MR 平面锚定与裸手追踪，眼手捏合路径在 `gaze-repel-xr`/`neon-coaster-xr` 已有装机或逻辑证据。
- **M 级中选 1–2 个做切片**：03 弹珠工坊（素材确定性最高、建造+码有长期 UGC 潜力）或 09 湖畔钓集（商店需求证据 + 动画鱼精确匹配）；01 高尔夫与 02 保龄同属"注视瞄准 + 甩/推"体育语法，judge 去重时建议二选一（01 的素材巧合度与画面传播更好，02 的物理风险更高）。
- **04 塔防、05 音游、10 光路**作为第二批：04 资产最成套但内容/平衡工作量大；05 的判定与时延需真机音频验证；10 最适合作为赛后小而精的解谜旗舰（8 关切片 8–12 人日，其实也可挤进窗口，视并行人力）。
- 所有 WebXR 案共用 `neon-coaster-xr` 的 Android 回环壳与构建/CI 模式；所有 Kotlin 案共用 `gaze-repel-xr` 的注视状态机、挑战码、每日种子、声像、教练与 Roborazzi 管线。建议 judge 七维打分时特别核对 F（可行性）：本批每个 MVP 都标注了可复用的自有仓内核与已核对素材包，E（12-19 交付）按 S/M 切片口径评估而非完整版工作量。
- 赛事红线提醒：提交包须多窗口、30 分钟无崩溃、开源加分、标题带 `【PICO Space Program 参赛作品】` 前缀（见 `docs/CONTESTS_AND_AWARDS.md`）；产品名与文案过 `docs/IP_RENAME_MAP.md` 口径，本文出现的商业游戏名仅为内部对标，不进入任何产品文案/商店素材。

## 4. 本文验证与未验证项

**已做验证**：
- 完整读取 `/tmp/claude-takeover/CONTEXT.md` 共享上下文与硬规则；读取 `/tmp/claude-takeover/write_task_data.json` 确认本作业在 12 份 brainstorm 中的格式约定（`avp-paid` 确立的字段 + games 作业四项必写）。
- 素材包名/路径：`ls pico-asset-library/kenney/`（33 项含 31 包）、`pico-asset-library/quaternius/`（28 项含 24 包）、`pico-asset-library/polyhaven/textures/`（22 套）、`pico-asset-library/polyhaven/models/`（20 个）、`pico-asset-library/ambientcg/`（30 包）、`pico-asset-library/audio/opengameart/` 与 `audio/freesound/` 主题目录；关键包内容抽查（`kenney/marble-kit/Models/GLB format/` 轨道件文件名、`quaternius/fantasy-props-megakit/Exports/glTF/` 的 Coin/Chest/Apple Crate、`kenney/game-icons/PNG/` 的 target/star）；许可与数量引用 `pico-asset-library/CATALOG.md` 对应章节（§1/§4/§5/§6/§7/§8/§10）与 `audio/manifest.json` 检索。
- 避重核对：读 `docs/GAME_MATRIX.md`（5 个在册游戏状态卡）、`docs/clones/RANKING.md`（七维模型与前 15 候选）、`docs/research/claude-brainstorm/mr-games.md` 与 `vr-games-memes.md` 标题结构、`docs/research/claude-sweep/pico-store-clones.md` 游戏相关行、六个已有游戏仓 README 头部（gaze-repel/laser-party/spatialpuzzle/lamp-letters/fitcounter）。
- 输出路径 `docs/ideas/20261205/` 由本任务新建；仅写入本文件，未改其他任何文件，未提交 git。

**未做/未验证（如实说明）**：
- 本任务未做 WebSearch 商店实时检索；"PICO 上缺"的判断基于 2026-12-04 商店盘点文档与榜单接口摘录，未逐品类复核 2026-12-05 当日商店；judge 或后续 SPEC 阶段可补迷你高尔夫/保龄/塔防/音游关键词的商店检索。
- 所有工期为文档级粗估，未写代码、未跑构建、未真机验证眼动/捏合/音频时序；各案标注的"可复用内核"来自仓库文档与 README 证据，具体 API 适配在 SPEC/实现阶段验证。
- 并行兄弟作业可能同时写入 `docs/ideas/20261205/brainstorm-*.md`；本文写作时该目录由本任务创建，未读取到其他兄弟文件，judge 作业负责汇总去重。
