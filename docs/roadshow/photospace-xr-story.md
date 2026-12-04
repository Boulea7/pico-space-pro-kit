# PhotoSpace 空间相册 — PICO Space Program 决赛 3 分钟故事驱动路演套件

> 交付物：`docs/roadshow/photospace-xr-story.md`（本文件）
> 叙事角度：**用户故事驱动——从一个真实人的一天切入**，用虚构人物「林小满」的一天串起全部真机演示节拍。
> 事实口径：只描述 `/Users/ln/Developer/Personal/photospace-xr` 仓库 **v0.1.0（2026-12-04 快照，HEAD `7cccef7`）** 中真实存在、有测试或渲染证据的能力。所有 `store/screens/real-*.png` 与 `store/detail-*.jpg` 都是 Roborazzi/Robolectric 在 JVM 上渲染的**真实 Compose 界面树**（生产控制器 + 确定性夹具），不是真机实拍；本套件的主路径是 **Space Pro 真机实时操作**，JVM 帧与成品详情图是稳定兜底。
> 配套文件：功能/证据版套件 `/Users/ln/Developer/Personal/photospace-xr/docs/ROADSHOW.md`；规格 `/Users/ln/Developer/Personal/photospace-xr/docs/SPEC.md`；真机 30 分钟协议 `/Users/ln/Developer/Personal/photospace-xr/docs/SOAK_CHECKLIST.md`；物料台账 `/Users/ln/Developer/Personal/photospace-xr/store/README.md`。
> 路径约定：下文 `$PS` = `/Users/ln/Developer/Personal/photospace-xr`。
> 合规红线：脚本、幻灯片、问答中**不出现任何第三方作品 IP 名或对标产品名**；人物与机构均为原创虚构或样片资产的通用场景名；「PICO Space Program」仅作赛事名称的描述性使用。

---

## 0. 上台前 30 秒速览

- **一句话故事**：摄影师林小满的一天——上午拍 360° 全景、中午看雕塑展、傍晚拍日落桥与外滩、老立体相机的 SBS 照片和手机普通照片——晚上戴上 PICO，PhotoSpace 把这一天重新展开成可走进的空间，最后挂上暖木相框墙轮播。
- **3 分钟九拍**（总时长严格 180 秒）：

| 拍 | 时间 | 故事时刻 | 真机动作 | 幻灯片 |
| --- | --- | --- | --- | --- |
| 1 | 0:00–0:11 | 开场：一个人的一天 | 主讲已佩戴头显，W1 停在首屏 | S1 封面海报 |
| 2 | 0:11–0:28 | 林小满的一天（四类素材） | 头显内待命 | S2 故事时间轴（原始样片拼图） |
| 3 | 0:28–0:52 | 照片不再是一排缩略图 | 大屏切头显投屏；W1 网格/侧栏/角标 | 真机镜像（S3 备用） |
| 4 | 0:52–1:05 | 客户在海外 | 顶栏 English ↔ 中文 即时切换 | 真机镜像 |
| 5 | 1:05–1:35 | 老立体相机的 SBS | 打开「原创 SBS 立体对」→ W2 分眼 → X 换眼 → V 并排 | 真机镜像（S4 备用） |
| 6 | 1:35–2:05 | 手机普通照片变 3D | 打开「原创层次样片 1」→ 原图 → 快速估深 → 拖强度/视差 | 真机镜像（S5 备用） |
| 7 | 2:05–2:27 | 回到外滩现场 | 打开「外滩夜景天际线」→ 全景拖拽/FOV/慢转 | 真机镜像（S6 备用） |
| 8 | 2:27–2:47 | 晚上九点的家庭影展 | W1 切「相册墙」→ Space 轮播 → 捏合开框 | 真机镜像（S7 备用） |
| 9 | 2:47–3:00 | 把照片的一天还给主人 | 收势 | S8 完成度/门禁/诚实边界 |

- **三条铁律**：
  1. 不演示 W2 控制条「挂到墙上」并期待 Full Space MR Stage——该入口当前只推进阶段状态，Stage 运行时未实现；MR 叙事只用**真实可演示的 W1 窗内相册墙**。
  2. 设备一旦异常，**15 秒内切换兜底轨道**（蓝牙键盘 → 重启 App → 幻灯片/真实帧），绝不和设备较劲；每一级都有现成桥接词（见 §5）。
  3. 所有数字只说仓库已验证口径：229 个 JVM 测试 0 失败、spatial-lint 135 文件 0/0、vibelab FAIL 0；真机 30 分钟 soak 是提交前闭环项，不谎称已完成。

---

## 1. 叙事设定：林小满的一天

### 1.1 主角卡（原创虚构，仅作叙事容器）

- **林小满，26 岁，自由空间摄影师**，接展厅布展、城市全景和旅行立体摄影的活。她的素材有三种：工作用的 **equirect 360° 全景**、一台老立体相机拍的 **SBS 左右分眼照片**、手机里大量**有前后层次的普通照片**。
- 她的痛点（也是产品要解决的）：这些照片在手机/电脑里只是一排缩略图；全景要拖到专门网站看；SBS 在普通相册里被压成一张奇怪的并排图；普通照片想找回当时的空间感，只能靠云服务——而她的未发布作品和客户照片**不能上传**。
- 晚上九点，她戴上 PICO Space Pro 打开 PhotoSpace：一天的照片在两个液态玻璃窗口里重新有了空间、深度和墙面。
- **真实性声明（评委问起时主动说）**：林小满是叙事虚构人物；她「一天」里出现的照片全部是 PhotoSpace 随包的 14 张样片——6 张 CC0 全景来自 Poly Haven（经 `$PS/tools/prepare_samples.py` 转换，来源/SHA-256/许可见 `$PS/ASSET_CREDITS.md`），7 张原创层次图与 1 张原创 SBS 由仓内确定性脚本生成，3 个 UI 音效由 `tools/gen_cues.py` 合成；`python3 $PS/tools/check_assets.py` 核对 18 条资产台账一致。故事是真的产品能力，素材是干净可审计的。

### 1.2 一天时间线 → 产品能力 → 真实素材 → 脚本节拍

| 故事时刻 | 林小满在做什么 | 对应产品能力（已建成） | 台上使用的真实素材（仓库路径） | 节拍 |
| --- | --- | --- | --- | --- |
| 09:00 上午 | 在明亮摄影棚布展，拍 360° 全景 | equirect 全景导入/球面查看 | `$PS/app/src/main/assets/samples/cc0_pano_photo_studio_loft_hall.jpg`（2048×1024，显示名「明亮摄影棚大厅」） | B2/B3 |
| 12:30 中午 | 在雕塑展厅拍全景、看展 | 全景 yaw/pitch/FOV/自动慢转 | `$PS/app/src/main/assets/samples/cc0_pano_sculpture_exhibition.jpg`（「雕塑展厅」） | B2/S2 |
| 18:40 傍晚 | 日落桥上、外滩天际线前拍全景 | GLES2 球面渲染 + Canvas 降级；FOV 60–120° | `cc0_pano_cedar_bridge_sunset_1.jpg`（「日落桥梁」）、`cc0_pano_shanghai_bund.jpg`（「外滩夜景天际线」，B7 主用） | B2/B7/S6 |
| 旅行旧照 | 老立体相机的 SBS 左右分眼 | SBS/JPS/MPO 结构识别 + MPO 解析 + 左右帧直出分眼，不经 DIBR；眼序交换并按照片记忆；并排预览 | `$PS/app/src/main/assets/samples/orig_sbs_pair.jpg`（2048×1024，即两张 1024×1024 半幅；显示名「原创 SBS 立体对」） | B5/S4 |
| 白天随手拍 | 手机里有前景/中景/远景层次的普通照片 | 确定性 CPU 快速估深 + DIBR 2D→3D；可选 MiDaS/LiteRT 回退；强度 0–1、视差 0.5–1.5；帧版本取消 | `$PS/app/src/main/assets/samples/orig_layer_01.png`（1600×1200，「原创层次样片 1」，catalog 默认 quick/0.45） | B6/S5 |
| 21:00 晚上 | 回到温暖木质客厅，把一天挂上墙 | W1 原创暖木相框相册墙 + 3/5/10s 轮播 + hover 高亮 + 捏合开 W2；同一 LibraryStore | `$PS/store/screens/real-w1-wall-zh.png` 与 `$PS/store/detail-4.jpg`（墙英雄帧）；氛围图 `cc0_pano_lythwood_lounge.jpg`（「温暖木质客厅」） | B8/S7 |
| 贯穿全天 | 客户在海外、照片保密 | 中英即时切换持久化；全离线、Manifest 无 INTERNET、无账号/分析 SDK；SAF 逐次授权导入 | `$PS/store/screens/real-w1-grid-en.png`、`real-w2-depth-controls-en.png`；`$PS/app/src/main/AndroidManifest.xml` | B4/B3/B9/S8 |

### 1.3 评分项 → 故事落点对齐（评委打分视角自检）

| 评分项（分值） | 故事中的得分点 | 脚本节拍 | 可出示证据 |
| --- | --- | --- | --- |
| 创新（25） | 「原生立体直出」与「端侧 2D→3D」严格分离的双管线；全景纯数学+GLES+Canvas 三条腿；帧版本取消/FrameLedger；零网络权限的空间相册 | B5、B6、B7、B3 | `core/policy/ViewPipelinePolicy.kt`、`media/StereoConverter.kt`、`media/QuickDepthEstimator.kt`、`panorama/PanoramaRenderer.kt`、`core/panorama/PanoramaMath.kt`、`app/FrameLedger.kt`；对应测试全绿 |
| 界面视觉（15） | PICO 白色液态玻璃主题（暖奶白四层玻璃、1.5dp 白/金渐变反光边、暖墨文字 ≥4.5:1、专注蓝 `#2E5BFF`、暖金 `#8A6418` 品牌身份）；原创暖木相框；9 张商店物料 + 12 帧真实渲染全部逐张目检 | B3、B5、B8、S1/S3–S8 | `tokens/PhotoTokens.kt`；`$PS/store/poster-2560x1440.jpg`、`detail-1..6.jpg`、`screens/real-*.png`；`tools/make_store_assets.py` |
| 交互体验（15） | 两个真实 Spatial WindowContainer 同屏 + Subwindow + Augment 胶囊；注视捏合/手柄射线/物理键盘三通道等价；≥60dp 热区与 semantics；三档字号/高对比/减动效/触觉音效开关；分层返回 | B4–B8 全程，B5 明示键位 | `PhotoSpaceApp.kt`、`platform/KeyBindings.kt`、`ui/viewer/ViewerKeyRouting.kt`、`ui/settings/SettingsSubwindow.kt`；`KeyBindingsTest`、`BackPriorityTest`、`I18nCompletenessTest` |
| 功能设计（25） | 库闭环（SAF 多选持久授权/分享/GazeDrop/串行导入队列/坏文件报告/缩略图 LRU/三 JSON 原子写）；格式矩阵；全景完整交互；墙+轮播；中英双语；14 张随包样片 | B3、B4、B5–B8 | `data/ImportQueue.kt`、`data/PhotoImporter.kt`、`core/format/`、`core/carousel/CarouselEngine.kt`、`data/WallFrameStore.kt`；229 测试 |
| 完成度（10） | 可构建（Release APK 32.8MiB arm64-v8a、16KB 对齐；Debug APK 可直装）、229 测试 0 失败、spatial-lint strict 0/0、vibelab FAIL 0、Python 63 测试、CI 三 job、物料与台账齐备；诚实标注 MR Stage 与真机 soak 待闭环 | B9、Q1/Q2/Q7 | `docs/SPEC.md` §4/§6、`docs/SOAK_CHECKLIST.md`、`.github/workflows/ci.yml`、`vibelab.yaml` |
| 路演（10） | 用户故事叙事、逐秒脚本、8 页大纲、真机动线、分级兜底、10 问 10 答、双轨画面（真机 + 成品帧） | 全片 | 本文件；`$PS/docs/ROADSHOW.md` |

---

## 2. 逐秒脚本（0:00–3:00，讲稿 + 同步画面/操作）

### 2.1 演出配置（开演前固定）

- **主讲 1 人**：佩戴 PICO Space Pro，双手柄电量 ≥80%；舞台大屏通过 **PICO Connect 串流或现场采集方案镜像头显画面**（彩排必须实测会场网络/转接）。主讲身上带翻页笔或由**队友 1 人在 Mac 上控制幻灯片**：B1/B2/B9 切幻灯片，B3–B8 大屏保持头显镜像；队友同时负责计时（3:00 举牌）与兜底切图。
- **旁路 Mac**：打开本套件 §3 的 8 页 deck（建议导出 PDF + Keynote/PPT 双份），并把 `$PS/store/` 整个目录复制到 Mac 桌面与 U 盘；Preview 可全屏顺序播放 `detail-1..6.jpg` 作为一键兜底。
- **键盘兜底**：蓝牙键盘（Magic Keyboard 或同类）已与头显配对、放在主讲可及的讲台；焦点在窗口内时键位见 §4.3。
- **头显内预置状态**：PhotoSpace 已冷启动到 W1 网格、语言=简体中文、首屏 14 张样片可见；控制条自动淡出时间保持默认（4s 无操作淡出，操作即唤醒）；环境光避免强光直射头显。
- **语速预算**：全片台词约 730 字，按 4.3–4.8 字/秒（路演偏快但咬字清晰），操作与台词重叠进行；每个节拍都留了操作静默。彩排用秒表卡总时长，超时按 §2.4 删句。

### 2.2 逐节拍脚本表（时间码连续覆盖 0:00–3:00）

> 表中「操作 cue」的子时间为该拍内的秒级触发点；`【键】` 表示键盘等价操作。

#### 拍 1 ｜ 0:00–0:11（11s）｜ 开场：一个人的一天

- **大屏/幻灯片**：S1 封面 `$PS/store/poster-2560x1440.jpg` 全屏（金色「PICO SPACE PROGRAM · 参赛作品」徽标 + 大字「空间相册 PhotoSpace」+ 能力胶囊 + 相册墙英雄帧）。头显内 PhotoSpace W1 已在首屏但不投出。
- **操作 cue**：0:00 主讲站定、环视评委；0:03 队友确认大屏是 S1；主讲不操作设备。
- **讲稿（逐字）**：
  > 「各位评委老师好。我们的作品，叫 PhotoSpace 空间相册。今天我不先讲功能——我想先讲一个人的一天。她叫林小满，是一名摄影师。」

#### 拍 2 ｜ 0:11–0:28（17s）｜ 林小满的一天

- **大屏/幻灯片**：队友切 **S2 故事时间轴**（§3 第 2 页，四张全景 + SBS + 层次图原始素材拼图，按 09:00/12:30/18:40/21:00 排列）。
- **操作 cue**：0:12–0:26 主讲随讲述用手势轻点空气（不操作 App）；0:27 给队友「准备切镜像」手势。
- **讲稿（逐字）**：
  > 「上午，她在摄影棚和雕塑展厅拍 360 度全景；傍晚，在日落桥和外滩天际线前再转一圈。她还有老立体相机拍的左右分眼照片，和手机里一堆有层次的普通日常。」

#### 拍 3 ｜ 0:28–0:52（24s）｜ 照片不再是一排缩略图（W1 主窗）

- **大屏/幻灯片**：0:28 队友把大屏输入从 Mac 幻灯片切到**头显镜像**——观众第一次看到真机 W1 白色液态玻璃网格。S3（`detail-1.jpg`）作为备用画面待命。
- **操作 cue（真机主路径：手柄射线 + 扳机；裸手注视捏合同样有效）**：
  - 0:29 右手柄射线指向 W1 左侧栏「全部照片」（蓝色选中态，计数 14），轻扣扳机确认（通常已选中）。
  - 0:34 射线缓慢扫过网格第一行卡片：卡片上浮、格式角标可见——`360`（青底文字角标）、`3D`、星标；主讲同步指向大屏。
  - 0:41 射线点侧栏「全景」→ 网格只剩 6 张 equirect（角标 360）；0:46 点回「全部照片」。**若现场节奏紧，跳过筛选，只扫网格。**
  - 0:50 射线移到顶栏语言按钮（地球图标 + `English`），为拍 4 做准备。
  - 【键】键盘路径：Tab 把焦点移到网格/侧栏，`Enter` 打开；侧栏用方向键移动。
- **讲稿（逐字）**：
  > 「这些照片，以前只是手机里一排缩略图。现在它们在 PhotoSpace：一个全离线、没有网络权限的空间相册。首屏 14 张随包样片——6 张全景、7 张原创层次图、1 张原生立体对。侧栏按来源和格式筛选；360、3D、星标都是文字加图形角标，不只靠颜色；热区全部不小于 60dp。」

#### 拍 4 ｜ 0:52–1:05（13s）｜ 客户在海外：中英即时切换

- **大屏/幻灯片**：真机镜像；W1 顶栏与网格即时变英文（`real-w1-grid-en.png` 的真机同款界面）。
- **操作 cue**：
  - 0:52 扳机点顶栏 `English` 按钮（或【键】Tab 聚焦该按钮后 `Enter`）。
  - 0:54–0:58 界面全量切英文：侧栏 `CC0 samples / Original works / Favorites / Panoramas / Stereo / All photos`，卡片名变 `Bund night skyline` 等；**不重建 Activity、无闪烁加载**。
  - 0:59 再点语言按钮切回「中文」（为拍 5 的中文控制条对齐）；选择已持久化。
  - 1:03 射线落到网格中带 `3D` 角标的青绿色「原创 SBS 立体对」卡片上，卡片高亮。
- **讲稿（逐字）**：
  > 「她的客户在海外。顶栏一键切 English：即时生效、不重启页面，选择会记住；中英键表有完整性测试，锁死两边字段一致。」

#### 拍 5 ｜ 1:05–1:35（30s）｜ 老立体相机的 SBS：第二窗口原生分眼（全片第一个高潮）

- **大屏/幻灯片**：真机镜像；W2 `photo_viewer`（1180×860dp）在 W1 旁幂等打开，两个白色玻璃窗口同屏；底部 Augment 胶囊显示照片名/序号/格式。S4（`$PS/store/detail-2.jpg`）为兜底帧。
- **操作 cue**：
  - 1:05 对「原创 SBS 立体对」卡片**注视高亮 → 裸手捏合**（或手柄射线 + 扳机；【键】焦点在卡片时 `Enter`）。
  - 1:07 W2 打开：画面是山月 SBS 左右两半直接分眼（左半/右半几何一致、视差正确），**没有深度转换过程**；控制条模式分段停在「原图」且提示「原生立体直接分眼，无需调节强度」。
  - 1:12 主讲面向评委：「这是原生 SBS，MPO/MPF 结构被解析，左右帧直接分眼。」
  - 1:16 按【键】`X`（或扳机点控制条「交换眼序」双向箭头钮）→ 左右半幅交换；1:20 再按 `X` 恢复（该照片眼序偏好已写入 `photo-prefs.json`）。
  - 1:22 按【键】`V`（或点并排预览钮）→ W2 用普通图像显示完整 SBS 对图与中缝，评委在大屏/平板上可核对；1:26 再按 `V` 退出并排。
  - 1:28 射线扫过控制条：上一张/播放/下一张、`原图/快速/MiDaS/深度图` 分段、交换眼序、并排、全景、挂墙、收藏、信息、调整；控制条底部有完整键位提示。
  - 1:32 按【键】`→` 翻到下一张再 `←` 回来（可选，证明翻页）。
- **讲稿（逐字）**：
  > 「现在打开她那台老立体相机拍的『原创 SBS 立体对』。PhotoSpace 先识别文件名标记和 MPO/MPF 结构，认出这是原生立体——左右帧直接分眼，不做二次深度转换。第二个窗口和相册库同屏，共享同一个状态。按 X 交换眼序，每张照片的眼序和参数都会记住；按 V 并排预览，可以核对中缝。注视捏合、手柄扳机、键盘，三条通道完全等价。」

#### 拍 6 ｜ 1:35–2:05（30s）｜ 手机普通照片：端侧 2D→3D（技术亮点）

- **大屏/幻灯片**：真机镜像；W2 切换到棕色层次山月样片，强度滑块拖动时双眼画面产生视差。S5（`$PS/store/detail-3.jpg`，英文深度控制帧）为兜底。
- **操作 cue**：
  - 1:35 按【键】`S` 关闭 W2（或点 W2 窗口关闭钮）回到 W1。
  - 1:38 点「原创层次样片 1」（棕色暖调山月卡，普通照片，无 3D/360 角标）→ W2 打开。
  - 1:42 点模式分段「原图」：两眼完全相同（若该样片按 catalog 默认已在「快速 0.45」，这一步先把它归零展示平图）。
  - 1:46 点「快速」：确定性 CPU 快速估深 + DIBR 重投影立即出帧（纯本地、无模型下载）；山与月出现前后位移。
  - 1:50 射线拖「立体强度」滑块到约 60%（【键】聚焦滑块后按 `→` 六次，每次 +0.05；按住 `Shift` 步长加倍）；再把「视差缩放」拖到约 1.10。
  - 1:56 快速来回拖两次强度：画面只更新最新结果（旧帧被 VersionGate 取消、FrameLedger 回收），无卡顿/残影。
  - 2:01 点一下「MiDaS」分段位置说明可选路径（**不要等待模型**：权重不随包，会自动回退快速估深；现场若未放权重，界面安全回退，不报错）。
- **讲稿（逐字）**：
  > 「再看她手机里的普通照片：默认原图、两眼相同，绝不硬转。选『快速估深』——这是仓里自带的确定性 CPU 深度算法加 DIBR 重投影，零模型、离线必可用；强度和视差实时可调，拖动时旧帧自动取消，只发布最新结果。MiDaS 是可选的端侧模型，权重不在包里就自动回退。整个 APK 没有网络权限。」

#### 拍 7 ｜ 2:05–2:27（22s）｜ 360° 全景：回到外滩现场

- **大屏/幻灯片**：真机镜像；equirect 球面画面随拖拽转动，FOV 变化。S6（§3 第 6 页，用原始全景图拼）为兜底。
- **操作 cue**：
  - 2:05 按【键】`S` 关 W2 → W1；点侧栏「全景」→ 点「外滩夜景天际线」（蓝调夜景山月 equirect，2048×1024）→ W2 打开。
  - 2:09 按【键】`P` 或点控制条全景钮进入全景模式：`PanoramaHost` 优先 GLES2 球面渲染（48×24 网格）。
  - 2:12 手柄射线在画面内拖拽（或裸手面板拖拽；【键】`↑/↓/←/→`，`Shift` 加倍）转 yaw/pitch：评委看到视角在外滩场景内转动。
  - 2:16 拖 FOV 滑块从 90° 到 120°（【键】聚焦后方向键每次 5°、Shift 10°），视野拉宽。
  - 2:20 开启自动慢转（约 5°/s），画面缓慢自转 3–4 秒；拖拽会暂停自动转。
  - 2:24 主讲收一句情绪落点，手离开控制器让画面慢转。
- **讲稿（逐字）**：
  > 「最后是她的 360 全景。打开『外滩夜景天际线』，拖拽就能转头：俯仰、视场 60 到 120 度、自动慢转。球面数学是纯 Kotlin 写的，渲染走 GLES2；万一 GL 初始化失败，自动降级到 Compose Canvas，功能不缺。这一刻，她重新站回了外滩的风里。」

#### 拍 8 ｜ 2:27–2:47（20s）｜ 晚上九点：暖木相册墙与轮播（情感收尾演示）

- **大屏/幻灯片**：真机镜像；W1 切到相册墙，原创暖木/金边相框错落挂墙，轮播自动换片。S7（`$PS/store/detail-4.jpg` 或 `real-w1-wall-zh.png`）为兜底。
- **操作 cue**：
  - 2:27 按【键】`S` 关 W2 回 W1。
  - 2:29 射线点顶栏「相册墙」分段按钮（与「网格」并列；【键】Tab 聚焦后 `Enter`）→ `WallGalleryView` 把当前库渲染成原创暖木相框错落墙（轻微 Z 层与暖调投影）。
  - 2:33 点顶栏播放钮或按【键】`Space` 启动轮播（默认 5 秒/张；设置内可选 3/5/10s）。
  - 2:37 射线悬停一个相框：上浮高亮（hover 零震动零音效是红线）；2:40 捏合/扳机点该相框 → W2 打开同一张照片，证明墙与网格是同一个 LibraryStore、状态实时一致。
  - 2:44 按【键】`S` 关 W2 回到相册墙；2:46 给队友切 S8 手势。
- **讲稿（逐字）**：
  > 「晚上九点，她把这一天挂上墙。原创暖木相框把照片错落挂成一面墙，3、5、10 秒轮播，注视高亮、捏合打开——墙和网格是同一个库，收藏、筛选实时一致。这就是她给自己办的一场小型影展。」

#### 拍 9 ｜ 2:47–3:00（13s）｜ 收尾：可信的完成度

- **大屏/幻灯片**：队友切 **S8**（`$PS/store/detail-5.jpg` 设置/双语/无障碍 + 证据行；可叠 `detail-6.jpg` 导入/离线要点与 `icon-1024.jpg`）。若真机墙画面状态极佳，也可保持镜像到最后一句再切。
- **操作 cue**：2:47 主讲放下手柄/双手自然；2:57 说「谢谢评委」时鞠躬；3:00 队友停表。
- **讲稿（逐字）**：
  > 「229 个测试全绿，含 1800 虚拟秒的 30 分钟浸泡模拟；静态检查零错误；全离线、Apache-2.0 开源。PhotoSpace，把照片的一天，还给照片的主人。谢谢评委！」

### 2.3 连贯提词稿（纯台词版，可导入提词器）

```
[0:00] 各位评委老师好。我们的作品，叫 PhotoSpace 空间相册。今天我不先讲功能——我想先讲一个人的一天。她叫林小满，是一名摄影师。
[0:11] 上午，她在摄影棚和雕塑展厅拍 360 度全景；傍晚，在日落桥和外滩天际线前再转一圈。她还有老立体相机拍的左右分眼照片，和手机里一堆有层次的普通日常。
[0:28] 这些照片，以前只是手机里一排缩略图。现在它们在 PhotoSpace：一个全离线、没有网络权限的空间相册。首屏 14 张随包样片——6 张全景、7 张原创层次图、1 张原生立体对。侧栏按来源和格式筛选；360、3D、星标都是文字加图形角标，不只靠颜色；热区全部不小于 60dp。
[0:52] 她的客户在海外。顶栏一键切 English：即时生效、不重启页面，选择会记住；中英键表有完整性测试，锁死两边字段一致。
[1:05] 现在打开她那台老立体相机拍的「原创 SBS 立体对」。PhotoSpace 先识别文件名标记和 MPO/MPF 结构，认出这是原生立体——左右帧直接分眼，不做二次深度转换。第二个窗口和相册库同屏，共享同一个状态。按 X 交换眼序，每张照片的眼序和参数都会记住；按 V 并排预览，可以核对中缝。注视捏合、手柄扳机、键盘，三条通道完全等价。
[1:35] 再看她手机里的普通照片：默认原图、两眼相同，绝不硬转。选「快速估深」——这是仓里自带的确定性 CPU 深度算法加 DIBR 重投影，零模型、离线必可用；强度和视差实时可调，拖动时旧帧自动取消，只发布最新结果。MiDaS 是可选的端侧模型，权重不在包里就自动回退。整个 APK 没有网络权限。
[2:05] 最后是她的 360 全景。打开「外滩夜景天际线」，拖拽就能转头：俯仰、视场 60 到 120 度、自动慢转。球面数学是纯 Kotlin 写的，渲染走 GLES2；万一 GL 初始化失败，自动降级到 Compose Canvas，功能不缺。这一刻，她重新站回了外滩的风里。
[2:27] 晚上九点，她把这一天挂上墙。原创暖木相框把照片错落挂成一面墙，3、5、10 秒轮播，注视高亮、捏合打开——墙和网格是同一个库，收藏、筛选实时一致。这就是她给自己办的一场小型影展。
[2:47] 229 个测试全绿，含 1800 虚拟秒的 30 分钟浸泡模拟；静态检查零错误；全离线、Apache-2.0 开源。PhotoSpace，把照片的一天，还给照片的主人。谢谢评委！
```

### 2.4 超时压缩方案（彩排若 >3:05）

按优先级删句（删后仍完整）：① 拍 4 末句「中英键表有完整性测试……」（移到 Q&A）；② 拍 7 末句 Canvas 降级（移到 Q3/Q7）；③ 拍 3「热区全部不小于 60dp」（移到 S8 要点）；④ 拍 5「按 V 并排预览，可以核对中缝」的操作保留、台词缩短为「按 X 换眼、按 V 并排」。**不可删**：故事人物开场、SBS 双管线一句、离线无权限一句、收尾测试与开源。

---

## 3. 8 页以内幻灯片大纲（每页标题 / 要点 / 配图来源路径）

> 成品捷径：`$PS/store/detail-1.jpg` … `detail-6.jpg` 与 `poster-2560x1440.jpg` 本身就是 **2560×1440、带标题/要点/真实界面帧的成品 16:9 幻灯片**（Pillow 合成，精确像素、≤5MB）。建议 deck 直接采用 S1/S3/S4/S5/S7/S8 六张成品页，只新做 S2 故事页与 S6 全景页两页拼图，总页数正好 8。所有图片路径均为本机绝对路径；拷到演讲 Mac 时保持目录或连同 `store/`、`samples/` 一起复制。

### S1 ｜ 封面：空间相册 PhotoSpace（对应 0:00–0:11）

- **标题**：空间相册 PhotoSpace —— 照片的空间相册（PICO SPACE PROGRAM · 参赛作品）
- **要点（图上已有胶囊）**：原生 SBS/JPS/MPO 分眼 · 360° 全景 · 端侧 2D→3D · 双窗口 · 中英双语 · 全离线 · Apache-2.0
- **配图来源（整页直接使用）**：`/Users/ln/Developer/Personal/photospace-xr/store/poster-2560x1440.jpg`（2560×1440，真实相册墙帧合成，含 `github.com/Boulea7/photospace-xr · v0.1.0` 页脚）
- **备用**：`/Users/ln/Developer/Personal/photospace-xr/store/square-poster-1024.jpg`（1024×1024 方海报）；`/Users/ln/Developer/Personal/photospace-xr/store/icon-1024.jpg`（1024×1024 白玻璃金框品牌图标）

### S2 ｜ 故事页：林小满的一天（对应 0:11–0:28，需新拼）

- **标题**：林小满的一天 —— 一个摄影师的三类照片
- **要点（时间轴四站 + 一句口径）**：
  - 09:00 明亮摄影棚大厅：360° 工作全景
  - 12:30 雕塑展厅：360° 看展记录
  - 18:40 日落桥梁 / 外滩夜景天际线：傍晚全景
  - 12:00 旧立体相机：原创 SBS 左右分眼；随手拍：原创层次普通照片
  - 页脚口径：「人物为原创叙事；画面全部来自随包 14 张样片（6 张 Poly Haven CC0 + 8 张仓内原创），素材台账与 SHA-256 可审计」
- **配图来源（原始素材，按时间轴裁切/圆角排版）**：
  - `/Users/ln/Developer/Personal/photospace-xr/app/src/main/assets/samples/cc0_pano_photo_studio_loft_hall.jpg`（2048×1024）
  - `/Users/ln/Developer/Personal/photospace-xr/app/src/main/assets/samples/cc0_pano_sculpture_exhibition.jpg`（2048×1024）
  - `/Users/ln/Developer/Personal/photospace-xr/app/src/main/assets/samples/cc0_pano_cedar_bridge_sunset_1.jpg`（2048×1024）
  - `/Users/ln/Developer/Personal/photospace-xr/app/src/main/assets/samples/cc0_pano_shanghai_bund.jpg`（2048×1024）
  - `/Users/ln/Developer/Personal/photospace-xr/app/src/main/assets/samples/orig_sbs_pair.jpg`（2048×1024，可裁左右半幅做「双眼」示意）
  - `/Users/ln/Developer/Personal/photospace-xr/app/src/main/assets/samples/orig_layer_01.png`（1600×1200）
  - 夜归氛围备用：`/Users/ln/Developer/Personal/photospace-xr/app/src/main/assets/samples/cc0_pano_lythwood_lounge.jpg`
- **制作备注**：沿用海报暖奶白 + 暖金 + 专注蓝 `#2E5BFF` 版式；四张全景建议各取 equirect 中央 2:1 条带或做球面弯曲示意；不要给样片加任何第三方 IP 字样。

### S3 ｜ 主窗口 W1：一个库装下三类照片（对应 0:28–0:52）

- **标题**：01 主窗口 W1 · 相册库（Main window · library desk）
- **要点（成品页已含四张说明卡）**：来源侧栏 + 筛选搜索（CC0 样片/原创习作/GazeDrop 收件/收藏/全景/立体，数量实时统计）；自适应网格 3–6 列；`360°/3D/收藏` 文字+图形双编码角标；空态双 CTA 与可关闭首启引导；收藏即时持久化、移除记录绝不删原文件。
- **配图来源（整页直接使用）**：`/Users/ln/Developer/Personal/photospace-xr/store/detail-1.jpg`（2560×1440，W1 简体中文真实渲染合成）
- **备用真实帧**：`/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w1-grid-zh.png`、`real-w1-grid-en.png`；导入/空态要点见附录页 `detail-6.jpg`。

### S4 ｜ 第二窗口 W2：原生立体直出（对应 1:05–1:35）

- **标题**：02 第二窗口 W2 · 原生立体（native SBS / JPS / MPO）
- **要点**：三类原生立体直出（文件名标记 + MPO/MPF 结构解析，左右帧直接分眼，不做二次深度转换）；眼序交换并按照片持久化；并排预览可核对中缝；手柄/键盘等价（←/→ 翻页、X 换眼、V 并排、Space 轮播）。
- **配图来源（整页直接使用）**：`/Users/ln/Developer/Personal/photospace-xr/store/detail-2.jpg`（2560×1440，W2 原生 SBS 中文帧 + 控制条）
- **备用真实帧**：`/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w2-native-sbs-zh.png`（423KB 原始渲染帧）；胶囊帧 `real-w2-augment-capsule-zh.png`。

### S5 ｜ 端侧 2D→3D 深度合成（对应 1:35–2:05）

- **标题**：03 端侧 2D → 3D 深度合成（On-device 2D-to-3D depth pipeline）
- **要点**：快速估深·零模型（色彩/纹理/位置线索的确定性 CPU 深度 + DIBR 重投影，JVM 测试锁定，离线必可用）；MiDaS Small 256 FP16 可选（LiteRT，GPU→XNNPACK→CPU 回退，权重不入库自动回退）；强度 0–1（默认 0.45）、视差 0.5–1.5，拖动经版本取消只发布最新帧；控制条底部完整键位表。
- **配图来源（整页直接使用）**：`/Users/ln/Developer/Personal/photospace-xr/store/detail-3.jpg`（2560×1440，英文 UI · Quick 60% · Parallax 1.10，含键位提示）
- **备用真实帧**：`/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w2-depth-controls-en.png`

### S6 ｜ 360° 全景：回到现场（对应 2:05–2:27，需新拼）

- **标题**：360° 全景 · 纯 Kotlin 球面数学 + GLES2 渲染
- **要点**：equirect 拖拽/手柄/键盘改 yaw/pitch（pitch ±85°）；FOV 60–120°（样片默认 90°）；5°/s 自动慢转、拖拽暂停；48×24 球面网格 + mipmap 回退 + 资源 dispose；GLES2 初始化失败自动降级 Compose Canvas（`PanoramaHost` 降级日志可查），功能完整。
- **配图来源**：
  - 主图：`/Users/ln/Developer/Personal/photospace-xr/app/src/main/assets/samples/cc0_pano_shanghai_bund.jpg`（2048×1024，建议做「等距柱状展开图 + 球面内视角」双框）
  - 辅图：`cc0_pano_cedar_bridge_sunset_1.jpg`、`cc0_pano_sculpture_exhibition.jpg`（同目录）
  - 代码证据（可做页脚等宽字体行）：`/Users/ln/Developer/Personal/photospace-xr/app/src/main/kotlin/io/github/boulea7/photospace/core/panorama/PanoramaMath.kt`、`.../panorama/PanoramaRenderer.kt`、`.../ui/viewer/PanoramaHost.kt`；测试 `PanoramaControllerTest`、`PanoramaShaderContractTest`
- **可选增强**：彩排时在真机全景画面截屏一张（或用模拟器），存为 `$PS/store/screens/real-w2-panorama-zh.png` 后用 `python3 -I $PS/tools/make_store_assets.py` 同款版式合成 `detail-7`（不阻塞路演）。

### S7 ｜ 窗内相册墙与轮播（对应 2:27–2:47）

- **标题**：04 窗内相册墙与轮播（In-window framed wall & carousel）
- **要点**：原创暖木色/金边相框按宽高比装入、错落两排带轻微 Z 层与暖调投影；轮播 3/5/10 秒（纯 Kotlin `CarouselEngine` + 注入时钟，循环/暂停/手动翻页重置）；hover 上浮高亮（零音效零震动），捏合/扳机/Enter 打开 W2；墙视图与网格是同一 `LibraryStore`，收藏/筛选/导入实时一致。
- **配图来源（整页直接使用）**：`/Users/ln/Developer/Personal/photospace-xr/store/detail-4.jpg`（2560×1440）
- **备用真实帧**：`/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w1-wall-zh.png`（705KB）；海报英雄帧同源 `poster-2560x1440.jpg`。

### S8 ｜ 可信的完成度：门禁、隐私与诚实边界（对应 2:47–3:00）

- **标题**：229 个测试全绿 · 全离线开源 · 最后一公里已列清单
- **要点（建议三栏）**：
  - 质量门禁：41 类 **229 JVM 测试 0 失败/0 错误/3 跳过**（含 `PhotoSoakSimulationTest` 1800 虚拟秒 4 项、12 个 Roborazzi 真实 Compose 截图测试）；spatial-lint strict 135 文件 0 error/0 warning；Vibe Lab checker PASS 26 · FAIL 0；Python 工具 63 测试；CI 三 job。
  - 隐私与许可：主 Manifest **不声明 INTERNET**；无账号/云/分析/广告/崩溃 SDK；三 JSON 原子写 + `.bak` + 损坏隔离；`allowBackup=false`；产品 Apache-2.0、vendored 立体内核 MIT、CC0/原创素材 SHA 台账。
  - 诚实边界：Full Space MR 平面锚定挂墙 Stage（SPEC P13/P14）本快照未实现，墙框持久化与 ≤6 框策略已就绪并测试；Space Pro 真机立体融合/MiDaS 性能热/GLES 生命周期/30 分钟 soak 按 `docs/SOAK_CHECKLIST.md` 闭环；路演主路径即真机演示，兜底为 JVM 真实帧。
- **配图来源**：`/Users/ln/Developer/Personal/photospace-xr/store/detail-5.jpg`（2560×1440，设置/双语/无障碍：语言即时切换、三档字号、实底高对比、减少动效、触觉音效、缓存与法律入口）；`/Users/ln/Developer/Personal/photospace-xr/store/detail-6.jpg`（首启引导/空态双 CTA/SAF 多选/分享/GazeDrop/14 张离线样片）；右下角 `/Users/ln/Developer/Personal/photospace-xr/store/icon-1024.jpg`。

### 附录：不计入 8 页的备用物料

- `/Users/ln/Developer/Personal/photospace-xr/store/detail-6.jpg`（导入与首启，Q5/Q9 或评委问导入时切出）
- `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w1-onboarding-zh.png`、`real-w1-empty-zh.png`、`real-w2-error-state-zh.png`、`real-w2-augment-capsule-zh.png`
- R1001 三层图标：`/Users/ln/Developer/Personal/photospace-xr/app/src/main/res/drawable-nodpi/icon_3d_layer_{0,1,2}.png`、`icon_3d_sdf_{0,1,2}.png`
- 本套件与 `$PS/docs/ROADSHOW.md` 可作为评委追问时的屏幕共享/纸质附录。

---

## 4. 真机演示步骤（彩排与上台动线）

### 4.1 设备与安装（赛前 1–2 天由机主执行；Agent 不运行 adb）

- 设备：PICO Space Pro（序列号前缀 `PB3110`，B3110 / SM8850P / 16GB），PICO OS 6；确认电量 >80% 或全程接电；关闭无关后台与系统自动更新；头显时间/时区正确。
- 构建当前 HEAD 的可安装包（不要直接用 12-04 的旧产物，除非与 HEAD 一致）：

```sh
# 在 /Users/ln/Developer/Personal/photospace-xr 下
export JAVA_HOME=$HOME/.local/share/mise/installs/java/temurin-21
export ANDROID_HOME=$HOME/Library/Android/sdk
# 方案 A（推荐，最快）：Debug 包，debug 签名可直接 adb 安装
./gradlew --offline assembleDebug
# 产物：app/build/outputs/apk/debug/app-debug.apk（12-04 旧包约 39MiB）
# 方案 B：本机头显签名 Release
./gradlew assembleRelease -Pvibelab.localDebugSigning=true
```

- 安装与启动（Mac 终端；若 `adb devices` 同时出现 USB、`127.0.0.1:15555`、`<headset-ip>:5555` 多条 transport，所有命令显式 `-s <serial>`）：

```sh
adb devices -l
adb install -r /Users/ln/Developer/Personal/photospace-xr/app/build/outputs/apk/debug/app-debug.apk
adb shell am start -W -n io.github.boulea7.photospace/.platform.LaunchActivity
# 记录候选 SHA 与 APK 哈希存档：
git -C /Users/ln/Developer/Personal/photospace-xr rev-parse HEAD
shasum -a 256 /Users/ln/Developer/Personal/photospace-xr/app/build/outputs/apk/debug/app-debug.apk
```

- 安装后首次启动：**不应出现任何运行时权限弹窗**；首屏直接显示 14 张随包样片。若出现异常弹窗，截图并按 §5 处理。
- 配对并测试：左右手柄（射线 + 扳机 + B/Y）；蓝牙键盘（重点测 `Enter / ← → / Space / F / P / X / V / S / G / Esc` 与 Tab 焦点）；投屏链路（PICO Connect 到 Mac → 大屏，或现场采集方案），确认大屏镜像、分辨率、音频（UI 音效默认开但音量 30%，路演建议在设置里把界面音效关掉或调最低，避免现场杂音；触觉可开）。
- 飞行模式验证（可选但加分）：头显开飞行模式后走一遍 B3–B8——应用本就无 INTERNET 权限，全流程应可用；这也是 Q4 的现场证据。

### 4.2 赛前检查单

**T-48h**
- [ ] 从当前 HEAD 重新构建并安装 debug（或本地签名 release）到 Space Pro；记录 SHA/APK 哈希。
- [ ] 按 §2 完整彩排 ≥3 次并计时；目标 2:50–2:58，留 2–10s 余量。
- [ ] 按 `$PS/docs/SOAK_CHECKLIST.md` 跑至少一轮精简真机循环（冷启动、开 SBS、深度滑块、全景拖拽、墙轮播、语言切换、W2 开关 10 次），记录 logcat 无 FATAL/ANR、全景无 GL 降级异常（若出现 Canvas 降级属设计内，确认功能完整）。
- [ ] 用头显录屏录一条**完整 3 分钟主路径兜底视频**（前 3 秒无片头、前 15 秒钩子；当前仓库 `vibelab.yaml videos: []`，这条视频同时是提交物料），导出到 Mac 桌面 + U 盘。
- [ ] 制作 8 页 deck（PDF + PPT/Keynote），用 §3 路径核对每张图存在、无裁切/半行字/黑边；`$PS/store/` 与 `samples/` 复制到 U 盘。

**T-1h（会场）**
- [ ] 头显电量 >80% 或接电；手柄电量；蓝牙键盘电量与配对；翻页笔电量。
- [ ] 大屏输入源、投屏镜像、音量、录屏/直播机位全部实测；队友 Mac 上 deck 与兜底图片就位。
- [ ] 头显内：启动 PhotoSpace → 确认 W1 14 张样片 → 语言中文 → 轮播间隔默认 5s（设置内可确认）→ 控制条无遮挡；把「原创 SBS 立体对」「原创层次样片 1」「外滩夜景天际线」「相册墙」四个目标位置各打开一次确认可达，然后冷启动回首屏。
- [ ] 关闭头显无关通知/勿扰；调亮大屏/投影对比度；主讲试戴校准瞳距与佩戴。
- [ ] 手机/计时器就位；队友持有 §5 兜底卡（打印本文件 §5 表格一页）。

**T-5min**
- [ ] 主讲佩戴头显、手柄在手、键盘在讲台；队友切到 S1；大屏音量确认。
- [ ] 深呼吸；确认开场第一句与 0:00 触发信号（队友点头/计时开始）。

### 4.3 上台主路径操作动线（与 §2 节拍一一对应）

| 步 | 时间锚 | 真机操作（注视捏合 / 手柄） | 键盘等价（兜底） | 预期画面 | 成功判据 |
| --- | --- | --- | --- | --- | --- |
| 1 | 0:00–0:28 | 不操作；头显停 W1 首屏 | — | 大屏放 S1/S2 幻灯片 | 幻灯片清晰、计时启动 |
| 2 | 0:28 | 大屏切头显镜像；射线确认 W1「全部照片」 | Tab 到网格 | 白色玻璃 W1 + 14 卡 | 大屏看到真机 UI，非幻灯片 |
| 3 | 0:34–0:46 | 扫卡片角标；点「全景」筛选再回「全部」 | 方向键 + Enter | 角标 360/3D/星；筛选计数变化 | 观众能读到文字角标 |
| 4 | 0:52–1:00 | 点顶栏 English 再点回中文 | Tab+Enter 语言钮 | 全 UI 即时英/中切换 | 无重启、无加载屏 |
| 5 | 1:05–1:32 | 开「原创 SBS 立体对」；X 换眼两次；V 并排两次；扫控制条 | Enter 开；`X`/`V`/`→` | W2 分眼 SBS + 双窗同屏 | 左右分眼可见；并排中缝可见 |
| 6 | 1:35–2:01 | S 关 W2；开「原创层次样片 1」；点「原图」→「快速」；拖强度到 60%、视差 1.10；连拖 | `S`/Enter；模式用射线；滑块聚焦后方向键（Shift 加倍） | 平图 → 深度视差；拖动手感跟手 | 双眼视差随滑块变化；无卡顿 |
| 7 | 2:05–2:24 | S 关 W2；开「外滩夜景天际线」；P 全景；拖拽转视角；FOV 到 120；开慢转 | `S`/Enter；`P`；方向键；Shift | 球面全景随动；FOV 变化；自动慢转 | 画面转动无黑屏（若降级 Canvas 仍可转） |
| 8 | 2:27–2:46 | S 关 W2；点顶栏「相册墙」；Space 轮播；悬停高亮；捏合开一框；S 回墙 | Tab+Enter 相册墙；`Space`；Enter 开框；`S` | 暖木相框墙 + 轮播 + W2 联动 | 墙出现、轮播换片、开框一致 |
| 9 | 2:47–3:00 | 收势；队友切 S8 | — | S8 证据页 | 3:00 前说完收尾 |

**输入通道说明（被问到时）**：PICO design 控件自带 gaze-hover 与捏合/手柄射线；`KeyBindings.kt` 是纯函数键位表并有测试锁定；所有主流程三通道等价，滑块在聚焦后用方向键 ±步长（强度 0.05、FOV 5°、框宽 0.05m，Shift 加倍）；`Esc`/手柄 B 走 `BackPriorityResolver` 的「设置 → 确认卡 → 导入报告 → W2 → W1 墙轮播 → 退出」优先级，快速连按不跳层。

---

## 5. 失败兜底：设备没反应怎么办

### 5.1 兜底总原则

1. **时间盒**：任何故障处置最多占用 20–30 秒；超过就切轨道，绝不在台上调试。3 分钟路演的信息密度由幻灯片 + 真实帧 + 兜底视频保证，**演示失败不等于路演失败**。
2. **三级轨道**（按代价从低到高，逐级升级）：
   - 轨道 A（真机交互）：Space Pro 实时操作 + 大屏镜像——首选。
   - 轨道 B（键盘/重启 App）：蓝牙键盘等价操作；App 卡死则 force-stop 后冷启动（样片与偏好持久化，30 秒内回到 W1）。
   - 轨道 C（预渲染物料）：Mac 全屏播放 8 页 deck / `detail-1..6.jpg` / 12 帧 `real-*.png`，或播放赛前录好的 3 分钟真机兜底视频；这些画面全部来自真实代码路径或真实 Compose 渲染，讲解词不变。
3. **边处置边说话**：每一级都有现成桥接词（§5.4），让评委听到的是连贯叙事而不是沉默。
4. **不现场做的事**：不现场 `adb` 调试超过 30 秒、不现场装包、不现场下载模型/照片、不点 MR 挂墙入口。

### 5.2 「设备没反应」五级处置梯（核心预案）

| 级别 | 现象 | 0–15s 动作 | 15–30s 升级 | 切换后的画面 |
| --- | --- | --- | --- | --- |
| L1 焦点/输入 | 头显画面正常，但射线/捏合/扳机无响应 | ① 说桥接词 A；② 放下手柄，改用**蓝牙键盘**：`Enter` 打开高亮卡片、`←/→` 翻页、`Space` 轮播、`X/V/P/S` 等（§4.3）；③ 检查手柄是否休眠（按一下 Home 唤醒）、换另一只手柄 | 键盘也无响应 → L2 | 键盘操作真机画面；大屏镜像保持 |
| L2 App 卡死/无响应 | 画面冻结、操作无反馈、窗口不切换 | 头显内按手柄 Home 回系统主页 → 最近任务/任务管理划掉「空间相册」→ 从启动器点「空间相册」重开（首屏样片随包、语言/偏好已持久化，约 5–10s 回 W1） | 仍打不开 → 操作员在 Mac 执行 `adb shell am force-stop io.github.boulea7.photospace` 后 `adb shell am start -W -n io.github.boulea7.photospace/.platform.LaunchActivity`（多设备加 `-s <serial>`） | 冷启动 W1；从拍 3 或拍 5 重新接入（用桥接词 B 跳过已讲段落） |
| L3 头显整机无响应 | 头显黑屏/冻结、Home 无反应、投屏卡住 | 长按电源键 **10–15 秒**强制重启 PICO（以现场设备说明书为准）；同时队友把大屏切到 **S2/S3 幻灯片**继续叙事 | 重启后 App 不在 → 启动器打开 PhotoSpace；若时间已过 2:00，直接进轨道 C | 幻灯片 deck 继续；重启完成后若剩余时间足够可回到真机拍 8 墙 |
| L4 投屏/大屏断 | 头显内正常但大屏黑屏/无信号/串流断开 | 队友立即把大屏输入切到 **Mac 本地 deck**（S1–S8）；主讲继续佩戴操作头显（评委可看头显内/或请评委看副屏），主讲用语言描述画面 | 投屏 1 分钟内无法恢复 → 全程轨道 C：Mac 全屏 `detail-1..6.jpg` 按节拍翻页，主讲按 §2 讲稿走 | 成品详情图（本身就是带要点的幻灯片） |
| L5 内容/渲染异常 | 全景黑屏、W2 立体不显示、GL 报错 | 全景：按 `P` 退出再进（`PanoramaHost` 会自动降级 Canvas，logcat 有 `PanoramaHost: panorama GL degraded to Canvas`）；W2 异常：按 `S` 关 W2 重开同一照片；立体方向不对：按 `X` 换眼 | 同一画面两次异常 → 该节拍改用对应 `detail-*.jpg`/`real-*.png` 讲解，台词照走 | S4/S5/S6/S7 成品帧 |

### 5.3 其他高频故障速查

| 故障 | 处置 |
| --- | --- |
| `adb devices` 为空 / `unauthorized` / `offline` | `adb kill-server && adb start-server`；头显内重新允许 USB 调试；换数据线/口；`offline` 拔插或重启头显。参考 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/MAC_CONNECTION_TROUBLESHOOTING.md` §5 |
| adb 报 `more than one device/emulator` | 三条 transport 同机（USB + `127.0.0.1:15555` + LAN `:5555`），命令加 `-s <serial>`（`adb devices -l` 第一列，本机序列号 `PB3110` 开头） |
| 装包失败 `INSTALL_PARSE_FAILED_NO_CERTIFICATES` | 不要装 `app-release-unsigned.apk`；改用 `app/build/outputs/apk/debug/app-debug.apk` 或 `./gradlew assembleRelease -Pvibelab.localDebugSigning=true` 的签名包 |
| 蓝牙键盘连不上/按键无效 | 检查键盘电量与配对；确认焦点在 PhotoSpace 窗口（点一下窗口内区域）；滑块上方向键需先聚焦滑块；Tab 可在控件间移动 |
| 手柄射线漂移/丢失 | 重新校准/回中；换手柄；直接用键盘；舞台灯光避免红外干扰 |
| 现场 Wi-Fi/网络差 | 无影响——App 无 INTERNET 权限、样片随包；投屏若走无线串流受影响则改轨道 C 或有线/采集方案 |
| 音效/触觉异常 | 设置内关闭界面音效与触觉；`PhotoCuePlayer` 播放异常本就静默不阻断 |
| 时间不够（被主持人压缩到 2 分钟） | 走 §5.5 压缩动线：S1(5s) → S2(10s) → detail-1(15s) → detail-2(25s) → detail-3(20s) → detail-4(15s) → S8(10s)，台词用 §2.4 删句版 |
| 评委要求看代码/跑测试 | 见 §5.6 即时验证菜单；不要在台上翻整个仓库，直接打开指定文件或跑单个测试类 |

### 5.4 故障桥接词（现成，边恢复边说）

- **桥接词 A（输入切换，约 15s）**：「现场设备的手势通道偶尔会休眠，这正好说明我们做了三通道等价设计——我现在用物理键盘完成同一个操作：方向键翻页、空格轮播、X 换眼。所有主流程都有键盘等价路径，这也是我们的无障碍底线。」
- **桥接词 B（App 重启后接回，约 20s）**：「刚才的重启也顺带验证了我们的数据设计：库索引、每张照片的强度/眼序/全景角度、语言设置都在三个原子 JSON 里，tmp+fsync+备份+损坏隔离，重启后原样恢复——这正是 229 个测试里浸泡模拟三次杀进程重建所覆盖的。我们回到林小满的故事……」（然后从最近的节拍继续）
- **桥接词 C（切幻灯片/帧，约 20s）**：「为了让各位看清细节，我把这一帧切到我们的商店物料——这些不是手绘 mock，是真实 Compose 界面树在 JVM 上的渲染，用的是生产控制器和确定性数据；我们的截图测试会断言每张 PNG 的尺寸。真机上的同一套界面刚刚各位已经看到了实时操作。」
- **桥接词 D（头显重启的 30–60s 空窗）**：「趁设备重启，我补充一个架构点：PhotoSpace 两个窗口和所有设置面板收集同一个进程级控制器的 StateFlow，所以收藏、语言、偏好跨表面一致；立体管线严格分离——原生 SBS 直出分眼，普通图才走深度合成，策略选择有测试锁定。」

### 5.5 轨道 C 幻灯片快讲动线（真机全程不可用时的完整 3 分钟）

按 §3 顺序翻页，每页台词取 §2 对应拍：S1（B1 全词）→ S2（B2）→ S3=`detail-1`（B3）→ 语言一句可切 `real-w1-grid-en.png`（B4）→ S4=`detail-2`（B5）→ S5=`detail-3`（B6）→ S6 全景拼图（B7）→ S7=`detail-4`（B8）→ S8=`detail-5`+`detail-6`（B9）。若有赛前录屏，在 B5/B6/B7 三个技术高潮段插入兜底视频对应片段（每段 15–25s），其余用幻灯片。

### 5.6 评委要求即时验证时的菜单（操作员在 Mac 执行，主讲继续讲）

```sh
# 1) 现场重跑浸泡模拟（增量约 10–60s；在 photospace-xr 仓）
JAVA_HOME=$HOME/.local/share/mise/installs/java/temurin-21 \
ANDROID_HOME=$HOME/Library/Android/sdk \
  ./gradlew --offline testDebugUnitTest --tests "io.github.boulea7.photospace.soak.PhotoSoakSimulationTest"
# 2) 全量门禁（约 1–3 分钟，视机器）：./gradlew --offline testDebugUnitTest assembleRelease
# 3) 静态门禁：node tools/spatial-lint/cli.mjs --strict --ignore tools/spatial-lint/test .
# 4) 权限自证（设备在线时）：adb shell dumpsys package io.github.boulea7.photospace | grep -i INTERNET   # 应无输出
# 5) 关键代码直接打开：
#    $PS/app/src/main/AndroidManifest.xml（无 INTERNET）
#    $PS/app/src/main/kotlin/io/github/boulea7/photospace/core/policy/ViewPipelinePolicy.kt（双管线）
#    $PS/app/src/main/kotlin/io/github/boulea7/photospace/app/PhotoSoakSimulationTest.kt（1800s 浸泡）
```

### 5.7 演示红线（上台前全员对齐）

- 不点 W2「挂到墙上」按钮并期待 MR 墙面出现（它只推进 `WallPlacementPhase` 状态；Stage 未实现）。需要 MR 叙事时只展示 W1 相册墙 + 讲 `WallFrameStore`/`WallLayoutPolicy` 与 Stage 计划（Q2）。
- 不把 JVM 渲染帧说成真机截图；统一口径「真实 Compose 界面的 JVM 渲染，非 mock；今天大屏主路径是真机实时操作」。
- 不现场导入评委照片作为主流程（可作为 Q5 的互动彩蛋，且必须赛前用自备照片彩排过 SAF 多选与中文输入法）。
- 不现场启用/下载 MiDaS 权重、不演示联网（应用也无网络权限）；MiDaS 只讲可选路径与自动回退。
- 不使用任何第三方 IP/产品名；不贬低具体竞品，差异化用「我们的做法是……」表述。
- 若决赛前已由机主完成 `SOAK_CHECKLIST.md` 真机 30 分钟并留存记录，可把完成度口径升级为「真机 soak 已通过」并出示脱敏记录；否则维持本套件诚实口径。

---

## 6. 评委 10 个刁钻问题与回答

> 用法：每题先给「刁钻问法」（评委可能的原话），再给 **30 秒口播版**（可直接背），最后给**证据弹药/追问应对**。回答全部与 v0.1.0 事实一致，不夸大。

### Q1. 「大屏上这些精致界面是真机跑的，还是你们提前录好的视频？我怎么确认不是放录像？」

**口播**：「今天主路径就是这台 PICO Space Pro 上的真实 APK，包名 `io.github.boulea7.photospace`，刚才所有翻页、换眼、拖滑块、切语言都是实时输入。我们商店里的 12 张界面图确实不是真机截图，而是 Roborazzi 在 JVM 上渲染的真实 Compose 界面树，用的是生产控制器和确定性数据，每张 PNG 还断言了尺寸——我们在图上明确标了『JVM 渲染 · 非 mock』。如果各位愿意，现在可以请一位评委用手柄或讲台的键盘操作；我也可以让同事现场重跑截图测试。」

**弹药**：`$PS/store/README.md` 的帧→物料映射；`PhotoDeskScreenshotTest`/`ViewerScreenshotTest`（12 帧）；§5.6 命令；debug APK 已在设备上、`adb shell am start -W` 可看启动耗时。**追问「那真机验证过吗」**：安装、启动与三通道交互由机主按 `docs/SOAK_CHECKLIST.md` 执行；本快照的构建/JVM 证据与真机协议都在仓库里，我们不把 JVM 证据冒充真机证据。

### Q2. 「PICO Space Program 考的是空间计算和 MR，你们这不就是两个 2D 窗口贴在空间里吗？MR 相册墙在哪？」

**口播**：「我诚实说明边界：Full Space 里基于平面检测和锚点的真实 MR 挂墙 Stage，在 v0.1.0 快照里还没实现，所以我们没有在校验清单里勾 mixed_reality，也不用概念视频冒充。今天各位看到的是两个真实的 PICO Spatial WindowContainer——1280×820 的库窗和 1180×860 的查看窗，加两个 Subwindow 和状态胶囊，共享一个进程级控制器；窗内的暖木相框相册墙、轮播、捏合开图是完整可演示的。墙的数据层已经就位：`WallFrame` 模型、`wall-frames.json` 原子持久化、`WallLayoutPolicy` 每墙 ≤6 框、0.3–1.2 米尺度和按宽高比定高，都有测试，浸泡模拟里跑了 12 组墙操作和第 7 框拒绝。Stage 桥我们计划复用矩阵仓里 Apache-2.0 的 tracespace Stage 实现，这是提交前在 Space Pro 上的第一优先闭环，清单和风险表已经备好。」

**弹药**：`docs/SPEC.md` §2 表面表与 §6 第 1 条；`core/wall/WallLayoutPolicy.kt` + `WallLayoutPolicyTest`；`data/WallFrameStore.kt`；`PhotoSoakSimulationTest` 墙轮断言；`vibelab.yaml` 只勾 `controller_support`。**应对**：不辩解、不演示「挂到墙上」假入口；可主动翻 `SOAK_CHECKLIST.md` 第 7 节 MR 墙轮协议。

### Q3. 「普通照片一键转 3D，深度是猜的吧？会不会很假、戴久了晕？」

**口播**：「我们把两条管线严格分开：原生 SBS/JPS/MPO 经结构识别和 MPO 解析后左右帧直接分眼，**绝不经过深度转换**，这条策略有测试断言。普通照片默认强度 0，也就是两眼相同，用户不主动开就不会被『强行转 3D』。深度有三档：默认的快速估深是我们仓里的确定性 CPU 算法，用色彩、纹理和位置线索估深再做 DIBR 重投影加遮挡补洞，零模型、离线、有 JVM 测试；可选 MiDaS Small 256 FP16 走 LiteRT，GPU 委托失败回退 XNNPACK/CPU；还支持用户自备灰度深度图。视差上限在立体内核里锁死单眼宽的 2%，默认强度保守 0.45。佩戴融合的主观质量必须在真机上验收，我们的 soak 清单把分眼方向和眩晕主诉列为判据；现在欢迎评委戴上头显，我把强度实时归零给各位看平图。」

**弹药**：`ViewPipelinePolicyTest`（native 不经转换器）；`QuickDepthEstimatorTest`、`StereoConverterTest`、`DepthPipelineFallbackTest`；`media/StereoConverter.kt` 视差上限；`SOAK_CHECKLIST.md` §4 立体判据（R1/R2 风险）。

### Q4. 「现在都讲端侧 AI，你这 APK 才 33MB、还没有网络权限，AI 在哪？是不是没有智能？」

**口播**：「深度合成本身就是端侧视觉管线：确定性快速估深是零模型的本地深度算法，保证任何设备、飞行模式下都可用且结果可复现；更高质量的 MiDaS 是可选权重，33.5MB 的 tflite 不进 git，由 `tools/prepare_model.py` 按固定 HuggingFace 修订和 SHA-256 复现，经 LiteRT 运行，权重缺失时自动回退快速估深——所以 APK 小、无网络权限是架构选择，不是功能残缺。更重要的是，照片是用户最敏感的数据：我们主 Manifest 不声明 INTERNET，应用技术上无法联网，没有账号、云同步、分析或广告 SDK。对摄影师和家庭相册场景，『照片不出设备』本身就是核心功能，而不是隐私口号。」

**弹药**：`app/src/main/AndroidManifest.xml`；`PRIVACY.md`（中英）；`THIRD_PARTY_NOTICES.md`（MiDaS MIT / Intel ISL）；`app/src/main/assets/models/README.md`；SOAK 判据含飞行模式全流程。

### Q5. 「林小满和这些照片是你们编的吧？这会不会只是一个套了相册皮的 demo？」

**口播**：「林小满确实是我们为路演设计的叙事人物，用来把三类真实格式串成一天；但她看到的照片没有一张是网图或 mock：6 张全景是 Poly Haven 的 CC0 HDRI，经我们的脚本转成 2048×1024 equirect，来源、SHA-256、许可都在 `ASSET_CREDITS.md`，`check_assets.py` 核对 18 条台账一致；7 张层次图和 SBS 是仓内确定性脚本生成的原创素材，连 3 个 UI 音效都是固定种子合成的。代码层面它不是壳：MPO/MPF 解析、双管线策略、DIBR、GLES2 球面渲染、串行导入队列、三 JSON 原子持久化、229 个测试都在仓库里。我们甚至可以现场请一位评委用手机分享一张照片到 PhotoSpace——走系统分享或 SAF，不需要任何存储权限。」

**弹药**：`ASSET_CREDITS.md`、`tools/prepare_samples.py`、`tools/gen_samples.py`、`tools/gen_cues.py`；`store/README.md` 素材许可节。**互动彩蛋**（赛前彩排过才做）：评委照片经 `ACTION_SEND` 进入，展示导入队列与坏文件报告。

### Q6. 「你刚才很多操作像在用键盘，是不是裸手手势和手柄根本没做好？」

**口播**：「键盘是我们的一等公民通道，不是降级方案：赛事现场设备可能被多人使用、手柄可能没电，而无障碍场景下物理键盘和焦点导航是刚需。我们的设计是三条通道对每条主流程等价——PICO design 控件本身同时接注视 hover、裸手捏合和手柄射线扳机；`KeyBindings` 是一张纯函数键位表，有 `KeyBindingsTest` 锁定，控制条底部还印着完整键位提示。所有可点元素热区 ≥60dp 并有 contentDescription；设置里有三档字号、实底高对比、减少动效、触觉和音效开关。刚才拍 5 我用了 X/V 键，现在可以用手柄再完整做一遍换眼和拖拽。真机上凝视捏合的自然度我们列为 soak 验收项，不提前打包票。」

**弹药**：README「三种输入通道等价」表；`PhotoTokens.HitMin=60dp`；`InteractionFocusGuardTest`、`UiContractGuardTest`；`vibelab.yaml` 勾 `controller_support` 而不勾 hand/eye。

### Q7. 「3 分钟演示谁都能打磨，连续跑 30 分钟不崩、不丢数据吗？229 个测试是不是只测了自己写的东西？」

**口播**：「稳定性我们有两层证据。第一层是 CI 可跑的主机浸泡模拟：`PhotoSoakSimulationTest` 用假时钟压缩 1800 虚拟秒，注入 180 次导入含 9 个坏文件、约 225 次开图和 1100 多次强度增量、300 步全景拖拽、W2 开关 30 次、设置 20 次、语言 10 次、12 组墙操作含第 7 框被拒，还在三个时间点杀进程重建；断言队列排空、帧台账 allocated 等于 retained、墙框恒 ≤6、重建后记录数一致——4 个测试全绿。第二层是 Space Pro 真机 30 分钟协议，在 `SOAK_CHECKLIST.md` 里：adb 采样 PSS、gfxinfo、thermal、logcat，6 轮业务循环和明确通过判据（0 崩溃 0 ANR、末 10 分钟内存增长 <20%、90Hz 下帧预算、无热节流），由机主执行。测试不是自嗨：12 个是真实 Compose 树截图并断言尺寸，双语键表完整性测试会扫描源码用户可见字面量，还有损坏 JSON 从 `.bak` 恢复的测试。」

**弹药**：`app/src/test/.../soak/PhotoSoakSimulationTest.kt`；SOAK §3 采样命令与 §4 判据；CI 三 job。

### Q8. 「PICO 系统自带相册，也有成熟的立体播放器，用户为什么要装 PhotoSpace？」

**口播**：「我们不点名任何对标产品，做的是 clean-room。差异在三个具体决策：第一，把『原生立体格式直出』和『端侧 2D 转 3D』做成严格分离的双管线，并按照片记住模式、强度、眼序和视角——避免了所有播放器最容易踩的坑：把普通图一律强行转 3D。第二，全景有三条腿：纯 Kotlin 球面数学带契约测试、GLES2 球面渲染器、以及 GL 失败时的 Compose Canvas 降级，任何设备状态下功能不缺。第三，全离线、零网络权限、Apache-2.0 开源、素材哈希台账，隐私和可审计性是系统相册和闭源播放器不会给的。再加上中英双语、三通道等价和无障碍，以及库—查看器—相册墙的完整数据闭环。它不是播放器皮肤，是一个完整的空间相册产品。」

**弹药**：`docs/ROADSHOW.md` Q9；矩阵工程复用同一套 Glass v1 令牌/i18n/截图/校验管线（wordspace/focusspace/spatialfiles 同语言）；`LICENSE`。

### Q9. 「这是几个人做的？现在能提交商店吗？APK 为什么是 unsigned？隐私政策里的主体是谁？」

**口播**：「这是我个人的参赛作品，Copyright 2026 Boulea7，v0.1.0 快照在 2026-12-04 完成：`testDebugUnitTest assembleRelease` 本机全绿，产出约 32.8MiB、仅 arm64-v8a、通过 zipalign 16KB 与 ELF 16KB 页对齐的 Release 包；另外有 debug 签名包用于真机安装。未签名的 release 是构建产物默认状态，商店提交走 Vibe Lab/云端统一签名，我们也提供 `-Pvibelab.localDebugSigning=true` 的本机签名路径。隐私政策有完整中英双语，已用 GitHub 作者页与公开 Issues 作为发行方和联系渠道，不收集任何个人数据；商店问卷若要求公司主体或邮箱，由我本人在提交时填写。代码按 feat/fix/docs/chore 分逻辑提交在本地，GitHub 仓库公开和 Vibe Lab 提交按赛事流程由我本人完成。」

**弹药**：`PRIVACY.md`（HEAD `7cccef7` 已完成无占位的英文联系段）；`vibelab.yaml`；README「构建与测试」；`.github/workflows/ci.yml`。**注意**：若评委追问仓库地址，可给 `github.com/Boulea7/photospace-xr`（物料页脚已印），但不声称已公开（以用户实际 push 状态为准）。

### Q10. 「如果再给你两周，你最想补的一件事是什么？这个项目下一步怎么走？」

**口播**：「第一件事是把真机闭环跑完：按 SOAK 清单在 Space Pro 上完成 30 分钟浸泡，重点核对三类原生立体的分眼方向和佩戴融合、MiDaS 的后端/时延/热、GLES 全景在 Spatial Compose 里的 90Hz 生命周期，同时录出那条 3 分钟实录视频。第二件事是实现 Full Space MR 相册墙 Stage：把已经测试过的 `WallFrameStore` 和 `WallLayoutPolicy` 接到平面检测、锚点和 AttachmentPanel 相框上，复用我们矩阵仓里 Apache-2.0 的 Stage 桥，让『把照片挂上真实的墙』从窗内墙升级为房间里的墙。之后 v1.1 再考虑空间视频入口和更多导入来源。今天的路演本身已经用真机主路径加全套真实帧兜底，保证这 3 分钟无论设备状态如何都能完整呈现。」

**弹药**：`docs/SPEC.md` §6 任务清单；`docs/SOAK_CHECKLIST.md`；`docs/ROADSHOW.md` §5 兜底清单。

---

## 7. 本套件引用的全部物料路径（绝对路径索引）

**路演交付物**
- 本文件：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/photospace-xr-story.md`
- 同目录并行套件资源目录（其他项目使用，勿改动）：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/`

**PhotoSpace 仓库文档**
- `/Users/ln/Developer/Personal/photospace-xr/README.md`
- `/Users/ln/Developer/Personal/photospace-xr/docs/ROADSHOW.md`（功能/证据版 3 分钟套件 + 原 10 问）
- `/Users/ln/Developer/Personal/photospace-xr/docs/SPEC.md`（实际实现规格与诚实边界）
- `/Users/ln/Developer/Personal/photospace-xr/docs/SOAK_CHECKLIST.md`（真机 30 分钟协议与风险表）
- `/Users/ln/Developer/Personal/photospace-xr/store/README.md`（帧→物料映射）
- `/Users/ln/Developer/Personal/photospace-xr/PRIVACY.md`、`LICENSE`、`THIRD_PARTY_NOTICES.md`、`ASSET_CREDITS.md`、`vibelab.yaml`

**成品幻灯片/商店物料（9 张）**
- `/Users/ln/Developer/Personal/photospace-xr/store/poster-2560x1440.jpg`（S1）
- `/Users/ln/Developer/Personal/photospace-xr/store/square-poster-1024.jpg`
- `/Users/ln/Developer/Personal/photospace-xr/store/icon-1024.jpg`
- `/Users/ln/Developer/Personal/photospace-xr/store/detail-1.jpg`（S3 W1 网格）
- `/Users/ln/Developer/Personal/photospace-xr/store/detail-2.jpg`（S4 原生 SBS）
- `/Users/ln/Developer/Personal/photospace-xr/store/detail-3.jpg`（S5 深度控制 EN）
- `/Users/ln/Developer/Personal/photospace-xr/store/detail-4.jpg`（S7 相册墙）
- `/Users/ln/Developer/Personal/photospace-xr/store/detail-5.jpg`（S8 设置/无障碍）
- `/Users/ln/Developer/Personal/photospace-xr/store/detail-6.jpg`（附录 引导/空态/导入）

**12 帧真实 Compose 渲染**
- `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w1-grid-zh.png`
- `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w1-grid-en.png`
- `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w1-empty-zh.png`
- `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w1-settings-zh.png`
- `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w1-wall-zh.png`
- `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w1-onboarding-zh.png`
- `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w1-onboarding-en.png`
- `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w2-native-sbs-zh.png`
- `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w2-depth-controls-en.png`
- `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w2-error-state-zh.png`
- `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w2-augment-capsule-zh.png`
- `/Users/ln/Developer/Personal/photospace-xr/store/screens/real-w2-augment-capsule-en.png`

**故事页原始素材（S2/S6）**
- `/Users/ln/Developer/Personal/photospace-xr/app/src/main/assets/samples/catalog.json`（14 条样片台账与默认偏好）
- `.../samples/cc0_pano_photo_studio_loft_hall.jpg`、`cc0_pano_sculpture_exhibition.jpg`、`cc0_pano_lythwood_lounge.jpg`、`cc0_pano_shanghai_bund.jpg`、`cc0_pano_cedar_bridge_sunset_1.jpg`、`cc0_pano_moonless_golf.jpg`（均 2048×1024）
- `.../samples/orig_sbs_pair.jpg`（2048×1024）、`orig_layer_01.png` … `orig_layer_07.png`（1600×1200）
- `.../assets/audio/cue_click.wav`、`cue_confirm.wav`、`cue_back.wav`（原创合成音效）

**构建产物**
- `/Users/ln/Developer/Personal/photospace-xr/app/build/outputs/apk/debug/app-debug.apk`（约 39MiB，debug 签名可直装；赛前建议按 §4.1 从 HEAD 重建）
- `/Users/ln/Developer/Personal/photospace-xr/app/build/outputs/apk/release/app-release-unsigned.apk`（约 33MiB，未签名，勿直接 adb install）

**关键代码证据（评委要看代码时）**
- `/Users/ln/Developer/Personal/photospace-xr/app/src/main/AndroidManifest.xml`
- `/Users/ln/Developer/Personal/photospace-xr/app/src/main/kotlin/io/github/boulea7/photospace/PhotoSpaceApp.kt`（双 WindowContainer）
- `.../app/PhotoSpaceController.kt`、`.../app/VersionGate.kt`、`.../app/FrameLedger.kt`
- `.../core/policy/ViewPipelinePolicy.kt`、`.../core/format/StereoFormatDetector.kt`、`.../core/format/MpoParser.kt`
- `.../media/StereoConverter.kt`、`.../media/QuickDepthEstimator.kt`、`.../media/MonocularDepth.kt`
- `.../core/panorama/PanoramaMath.kt`、`.../panorama/PanoramaRenderer.kt`、`.../ui/viewer/PanoramaHost.kt`
- `.../ui/desk/WallGalleryView.kt`、`.../core/wall/WallLayoutPolicy.kt`、`.../data/WallFrameStore.kt`
- `.../platform/KeyBindings.kt`、`.../platform/BackPriority.kt`、`.../i18n/PhotoStrings.kt`、`.../tokens/PhotoTokens.kt`
- `/Users/ln/Developer/Personal/photospace-xr/app/src/test/kotlin/io/github/boulea7/photospace/soak/PhotoSoakSimulationTest.kt`

**设备排障参考（本套件 §5 命令依据）**
- `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/MAC_CONNECTION_TROUBLESHOOTING.md`（adb 多 transport、授权、重启序列）
- `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/PITFALLS_AND_HARDWARE_BUGS.md`

---

## 8. 一页纸执行卡（可打印带上台）

```
0:00 S1 海报 ── 「林小满，摄影师的一天」
0:11 S2 故事轴 ── 棚拍/雕塑/桥/外滩/SBS/普通图
0:28 切真机镜像 ── W1 网格：14 样片、角标、侧栏筛选（热区≥60dp）
0:52 English 切一下再切回（Tab+Enter 兜底）
1:05 开原创 SBS 立体对 → W2 分眼 → X 换眼 → V 并排
1:35 S 关 W2 → 原创层次样片1 → 原图→快速 → 强度60%/视差1.10（连拖）
2:05 S → 外滩天际线 → P 全景 → 拖拽/FOV120/慢转
2:27 S → 顶栏相册墙 → Space 轮播 → 捏合开框 → S 回墙
2:47 S8 证据页 ── 229 测试/0 门禁/无 INTERNET/Apache-2.0
3:00 「把照片的一天，还给照片的主人。谢谢！」

故障梯：键盘等价 → Home 划掉重开（adb force-stop+start）→ 长按电源10-15s →
        队友切 Mac deck/detail 图 → 放赛前录屏。桥接词见 §5.4。
红线：不点 MR 挂墙入口；不称截图为真机；不现场下模型/导评委照片；不用第三方 IP 名。
```
