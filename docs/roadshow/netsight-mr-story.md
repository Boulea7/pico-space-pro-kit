# NetSight MR · PICO Space Program 决赛 3 分钟路演套件（用户故事版）

> 赛事：PICO Space Program 2026 中国区开发者大赛线下决赛路演暨颁奖，**2026-12-26（周六）北京大钟寺 F3 Lecture Room**；3 分钟、现场真机演示；评分六维 100：创新 25 · 功能 25 · 界面视觉 15 · 交互体验 15 · 完成度 10 · 路演 10。官方规则另要求多窗口能力、过 30 分钟无崩溃运行，开源/可二次开发有加分（见 `docs/CONTESTS_AND_AWARDS.md`、`docs/CONTEST_LEDGER.md`）。
> 叙事角度：**从一个真实开发者「林屿」的一天切入**，把 v0.3.2 当前产品主线——PICO Space Pro 共享空间里的「配对电脑只读指标小窗」——演成一个人的上午、下午与傍晚。
> 成稿日期：2026-12-05。事实口径来自 NetSight 集成分支 `/Users/ln/Developer/Personal/_wt/netsight/integrate`（HEAD `6621330`，versionName 0.3.2 / versionCode 5）的 `README.md`、`docs/STORE_SUBMISSION_PACK.md`、`docs/CONTEST_SUBMISSION_KIT.md`、`docs/STORE_ASSETS_MANIFEST.md`、`android/app/src/main/res/values-zh-rCN/host_panel.xml`、`headset_network.xml`、`android/.../ui/ComputerPanel.kt`、`PanelNavigation.kt`、`HeadsetNetworkPanel.kt`、`skills/netsight/SKILL.md`、`docs/iterate/shots/`，以及 2026-12-05 在本机对 v0.3.2 桥接的真实运行与加压验证（见 §4.2 与 §6 证据表）。
> 配套图片已复制到本套件目录 `docs/roadshow/assets/netsight/`（15 张，来源与证据性质见 §7）。
> 合规口径：全套脚本、幻灯片与问答**只使用原创产品名 NetSight MR 与原创 R1001 图标**，不出现任何第三方游戏 / 影视 / 小说 / 动漫的专有名称、角色、地名、系统名或派生品牌词；不使用 v0.2 旧深色战术 HUD 的任何截图与视频（旧素材含已废弃的派生命名烤字）。命名清理政策见看板仓 `docs/IP_RENAME_MAP.md`。

---

## 0. 三分钟节奏总览

| 时间 | 幕（林屿的一天） | 现场主画面 | 性质 |
| --- | --- | --- | --- |
| 0:00–0:20 | 清晨 08:50：戴上头显，电脑的心跳已在空间里 | 商店宽海报 → 真机 Home 三指标 | 钩子 |
| 0:20–0:42 | 一天三个时刻 + 旧办法的四个痛点 → NetSight 的第四个答案 | 幻灯片 P2–P3 | 故事与主张 |
| 0:42–1:06 | 上午：USB 通道 + 一键配对，三指标出现 | **真机 live**：连接页 →「连接此电脑」→ Home | 必演节拍 1 |
| 1:06–1:34 | 上午 10:40：跑构建，现场加压看 CPU 爬升；GPU 诚实缺测 | **真机 live**：Home 指标 + 电脑终端负载 | 必演节拍 2 |
| 1:34–1:56 | 回看最近 12 次采样，确认构建峰值已过 | **真机 live**：最近采样页 + Windows 真实回放帧 | 必演节拍 3 |
| 1:56–2:18 | 下午 14:00：会场 Wi-Fi 拥挤，头显网络诊断分项定位 | 真机诊断页 live 或彩排留存结果 | 选演节拍 4 |
| 2:18–2:38 | 傍晚 18:20：合电脑断线，读数保留；恢复自动续记 | 真机 live（停/启桥接）或断线夹具帧 | 选演节拍 5 |
| 2:38–3:00 | 安全、开源、三步复现、金句收尾 | 幻灯片 P7–P8 / 宽海报 | 收尾 |

**必保核心**：0:42–1:56 的连接 → 实时指标 + 加压 → 最近采样（约 74 秒）。这一段只要真机 + USB 环回通道成立就必须 live 演完。节拍 4、5 若现场时间或网络不稳，按 §4.6 的删减/替代方案处理，口播不断。

**人员建议**：主讲 1 人戴头显、持手柄（或用凝视+捏合）；设备助手 1 人负责笔记本终端（桥接、加压、断线/恢复）、投屏切换与兜底素材。两人提前对过 §4.7 彩排表。

---

## 1. 故事设定：林屿的一天（叙事底稿）

> 林屿是**典型用户画像的叙事化人物**（由真实 QA 场景合成，不是某个可识别真人）：28 岁，独立 XR 开发者，在自家书房用一台 Windows 工作站跑 Android/Gradle 构建与本地模型，手边还有一台 macOS 笔记本。他每天长时间戴着 PICO Space Pro 在共享空间里看文档、写代码、测自己的 XR 应用。

他的一天与产品能力逐拍对应：

| 林屿的时刻 | 他的真实处境 | NetSight MR 对应能力 | 路演节拍 |
| --- | --- | --- | --- |
| 08:50 开工 | 昨夜挂的构建/渲染还在工作站跑；不想摘头显、不想开重远程桌面 | 打开应用即恢复已有配对；共享空间浅色小窗常驻，CPU/内存/GPU 每 5 秒刷新 | 开场 + 节拍 1 |
| 10:40 跑构建 | 想知道 CPU 是否被拉满、构建是在跑还是卡死 | 三指标 + 分段进度条；现场加压数字真实跳动；一位小数、内存 GiB | 节拍 2 |
| 11:10 回看 | 单个快照不够，想看到刚才的峰值与回落 | 「最近采样」保留本次连接最近 12 次，最新在上、HH:mm:ss、细进度条 | 节拍 3 |
| 14:00 换网络/到会场 | Wi-Fi 拥挤，商店与下载变慢，分不清是网络还是通道问题 | 头显网络诊断：默认网络、VPN/Wi-Fi 关联与协商速率、商店 DNS/HTTPS 应答、1 MiB 下载测速、Wi-Fi 7 MLO 分链 | 节拍 4 |
| 18:20 收工 | 合上电脑/拔线离开，不想让监控报错刷屏或丢配对 | 断线保留上次读数与更新时间、状态标「连接中断」、历史记「未收到采样」；恢复后 10 秒重试自动续记；401 才重配、403 保留会话 | 节拍 5 |
| 全天 | 他在意自己的机器数据不被上传、不要账号、不要广告 | 无云服务/账号/广告/分析 SDK；不用相机麦克风；令牌 AES256-GCM 加密存储；桥凭据 0600；默认环回 + 只读 `host:read`；MIT 开源 | 收尾问答 |

**叙事红线**：林屿的故事只讲「看自己电脑的读数」这一件当前产品真正交付的事；仓内桥接的多协议局域网发现 / 智能家居 / 视频窗是同一座 Go 桥的能力底座（见 Q6、Q7），在 3 分钟路演里只作一句工程纵深，不现场演示，避免「宣传的和装到的不是一个产品」。

---

## 2. 逐秒脚本（0:00–3:00，讲稿 + 同步画面/操作）

> 用法：「讲稿」列为可直接朗读的逐字口播（正常演讲语速约 4–5 字/秒，留白处由画面与操作填充）；「画面/操作」列为秒级 cue。时间码精确到秒区间；每个节拍结束前留 2–4 秒缓冲。**加粗**的操作是现场必须被投屏拍到的动作。

### 第一幕 · 清晨的钩子（0:00–0:20）

| 时间（秒） | 段落 | 口播逐字稿 | 同步画面 / 现场操作 |
| --- | --- | --- | --- |
| 0:00–0:06 | 开场 | 「各位评委好。今天我不想先讲功能，我想先讲一个人的一天。」 | 大屏停在幻灯片 P1（宽海报 `assets/netsight/05-store-landscape-2560x1440.jpg`）；主讲已戴好 PICO，投屏切到 PICO 画面，头显里 NetSight 停在已连接 Home（若上台时是连接页，见 §4.3 状态 A/B）。全场灯光保持，不要先放视频。 |
| 0:06–0:14 | 人物出场 | 「他叫林屿，二十八岁，是一名独立 XR 开发者。每天早上八点五十，他戴上 PICO Space Pro，在共享空间里开始一天的工作。」 | 大屏切 P2 故事页（人物一天时间线）；主讲侧身让评委看到头显与投屏同框。 |
| 0:14–0:20 | 产品登场 | 「他桌下的工作站跑了一夜构建。他不用摘下头显——一个安静的小窗，已经把电脑的心跳，放在了他眼前。这就是 NetSight MR。」 | 投屏切头显 Home：三指标与「上次更新」可见，数字在 5 秒周期上轻微变化；备用静态帧 `assets/netsight/02-system-status-strip.webp`（真实面板状态条 43% / 62% / 0%）。 |

### 第二幕 · 一天的痛点与主张（0:20–0:42）

| 时间（秒） | 段落 | 口播逐字稿 | 同步画面 / 现场操作 |
| --- | --- | --- | --- |
| 0:20–0:28 | 三个时刻 | 「林屿的一天里，有三个瞬间特别想知道电脑的状态：早上，昨夜的任务跑完没有；上午，编译构建有没有把处理器拉满、是不是卡住；傍晚，导出和训练还要等多久。」 | P2 时间线依次高亮三个时刻（08:50 / 10:40 / 18:20）。 |
| 0:28–0:36 | 旧办法 | 「过去他只有三个办法：摘下头显去看显示器；在 VR 里开远程桌面，画面重、还要吃串流带宽；或者在手机上装监控 App，注册账号，把自己机器的数据交给云端。」 | P2 下半页四个痛点图标：摘头显 / 远程桌面重 / 手机 App 要账号 / 数据上云。 |
| 0:36–0:42 | 第四个答案 | 「NetSight MR 给了第四个答案：头显共享空间里的一个只读小窗，加上跑在他自己电脑上的一个开源桥接程序。数据，只在他的头显和他自己的电脑之间流动。」 | 切 P3：左侧连接页真实画面 `assets/netsight/01-connect-screen-headset.webp`，右侧状态条 `02-system-status-strip.webp`；底部一行架构：`PICO 面板 ⇄ 通道（USB / SSH / LAN）⇄ netdeck-bridge（你的电脑，:9477）`。设备助手在此时确认终端桥接健康（§4.4 步骤 3）。 |

### 第三幕 · 节拍 1：一键连接（0:42–1:06）【必演】

| 时间（秒） | 段落 | 口播逐字稿 | 同步画面 / 现场操作 |
| --- | --- | --- | --- |
| 0:42–0:48 | 环境交代 | 「我们现在就重演林屿的上午。这台笔记本上，NetSight 伴侣桥接 0.3.2 已经在本机环回的 9477 端口运行；这根 USB 线连着 PICO，adb 反向转发已经建好。」 | 大屏短暂切笔记本终端：`curl http://127.0.0.1:9477/api/v1/health` 返回 `"version":"0.3.2"`（助手提前把该输出停在屏幕上）；随后切回 PICO 投屏。头显停在「连接电脑」页（真实画面同 `01-connect-screen-headset.webp`：深绿主 CTA「连接此电脑」、次级「使用配对码」、「如何连接」）。 |
| 0:48–0:56 | 点击连接 | 「在头显上，我只点这一个按钮——连接此电脑。它会先探测头显到电脑的通道，再走环回一键配对。请大家注意安全设计：这个自动配对只接受本机环回通道，默认只授予只读的 host:read 权限。」 | **主讲用手柄射线（或凝视+捏合）点「连接此电脑」**；CTA 变为「正在连接…」并带进度态；通道状态行显示检测/就绪。若头显当前直接是 Home（已恢复配对），改走 §4.3 状态 B：右上角「设置」→「更换电脑」→ 回到表单后点同一 CTA。 |
| 0:56–1:06 | 配对成功 | 「配对成功。电脑的名字、系统、处理器、内存、图形处理器三项读数立刻出现，之后每五秒读取一次。而且打开应用就会恢复已有配对——第二天林屿戴上头显，这个窗口还在。」 | Home 出现：电脑名（彩排机为 `HomeStudio` / `Mac17,14`，或故事机 Windows 主机名）、绿点「已连接」、「上次更新 HH:mm:ss」、三指标大数字与分段轨道条；停留至少两个 5 秒刷新周期，让投屏拍到数字/时间变化。 |

### 第四幕 · 节拍 2：真实负载与诚实读数（1:06–1:34）【必演】

| 时间（秒） | 段落 | 口播逐字稿 | 同步画面 / 现场操作 |
| --- | --- | --- | --- |
| 1:06–1:14 | 现场加压 | 「现在，我让这台电脑真的忙起来——助手在终端启动一组处理器负载，就像林屿按下了构建。请评委看处理器这一栏。」 | 助手在笔记本执行 §4.5 的加压命令（macOS 四个 `yes`；Windows 跑真实 `go test -race ./...` 或 Gradle 构建）；大屏保持 PICO 投屏 Home，不要切终端。 |
| 1:14–1:24 | 数字跳动 | 「处理器读数被真实负载拉了起来，从六十多一路爬到九十以上；分段进度条同步增长。这些数字是伴侣从操作系统读到的真实计数器，百分比保留伴侣提供的一位小数；内存用 GiB 显示，已用和总量都在。」 | 投屏特写 CPU 大数字与轨道（本机 2026-12-05 彩排实测四次采样 CPU 67.3% → 89.2% → 89.5% → 92.1%，内存 69.5% → 70.7%，88.9 → 90.5 GiB / 128 GiB）；主讲可在两个刷新周期之间用手柄轻微移动窗口位置，展示它是空间中的真实面板。 |
| 1:24–1:34 | 诚实缺测 | 「再看图形处理器。如果伴侣读不到 GPU 传感器，这里会明确显示『暂无读数』——我们绝不把缺测伪装成 0 或者 100；只有系统真的上报 0 的时候，才显示 0。不伪造数据，是这个工具的第一原则。」 | 舞台 Mac 桥接实测 GPU 有读数（约 24–27%），直接展示跳动；若现场演示机 GPU 为缺测态（或切到故事里的 Windows 回放帧 `03-recent-samples-decimal.webp` 中 GPU 列「暂无读数」），停顿 2 秒让评委看清四个字。助手在本拍结束后停止加压（`pkill -x yes` 或等构建自然结束）。 |

### 第五幕 · 节拍 3：最近 12 次采样（1:34–1:56）【必演】

| 时间（秒） | 段落 | 口播逐字稿 | 同步画面 / 现场操作 |
| --- | --- | --- | --- |
| 1:34–1:42 | 进入历史 | 「单个快照看不出趋势。点『最近采样』——它保留本次连接最近十二次读取，最新的在最上面，每行有读取时间、CPU、内存、GPU 和细进度条。」 | **主讲点 Home 上的「最近采样」**（系统状态区右侧文字钮或下方同名按钮）；头显进入历史页，现场累积的采样行逐行增加（每 5 秒一行，彩排时可提前累积 6–12 行）。 |
| 1:42–1:50 | 真实 Windows 回放 | 「这张是我们在一台真实 Windows 工作站上的三次采样回放：CPU 7.4%、4.8%、4.6%，内存都是 59.4%，GPU 一栏如实写着『暂无读数』。林屿就是靠这几行，判断刚才的构建峰值已经过去。」 | 大屏切素材 `assets/netsight/03-recent-samples-decimal.webp`（348×440，仓内脱敏真实采样画面，README 有原始值说明）；或保持头显历史页由主讲口播同构字段。备用宽条 `04-recent-samples-strip.webp`（5% / 5% / 7%、内存 59%）。 |
| 1:50–1:56 | 数据边界 | 「这些采样只在头显和桥接的当前会话内存里保留，断线期间记『未收到采样』，恢复后继续；它们不进云端、不进账号。」 | 主讲点「返回系统状态」回到 Home；投屏回到实时三指标。 |

### 第六幕 · 节拍 4：头显网络诊断（1:56–2:18）【选演，可降级为留存结果】

| 时间（秒） | 段落 | 口播逐字稿 | 同步画面 / 现场操作 |
| --- | --- | --- | --- |
| 1:56–2:04 | 故事过渡 | 「下午两点，林屿换到客厅——或者说，就是现在这个决赛会场，Wi-Fi 很挤。头显商店打不开、下载变慢，到底是网络的问题，还是电脑通道的问题？NetSight 有一个不需要电脑的网络诊断。」 | 主讲在 Home 点「头显网络诊断」→ 诊断页点「开始检测」（文案 `net_start`）。若决定用彩排留存结果：进入页面即展示上次完成结果（面板保留 `lastNetworkCheck`，可点「重新检测」）。 |
| 2:04–2:12 | 分项结果 | 「它沿着 Android 分配的默认网络，先解析 PICO 国区商店域名、校验 HTTPS 业务应答，再从 PICO 互联下载服务读满 1 MiB，给出包含建连时间的下载速度；系统报告的 VPN、Wi-Fi 协商接收速率也逐项列出。Wi-Fi 7 多链路还会逐链显示信道、状态和收发速率，系统没上报就写『未报告』。」 | 投屏拍诊断结果逐项落定：默认网络类型（Wi-Fi/以太网/VPN 标记）、`商店域名解析 · N 毫秒`、`商店 HTTPS · 200 · 收到商店应答 · N 毫秒`、`互联下载实测 · N Mbps · 1 MiB / N 毫秒`、MLO 链路表（信道/活动/速率/未报告）。无真机诊断截图入库（T33 槽位 pending），**不要用夹具图冒充**；本拍以现场真机结果为准。 |
| 2:12–2:18 | 隐私边界 | 「整个检测不需要电脑、不需要位置权限、不需要登录，也不记录网络名称、地址和应用流量。」 | 主讲点「返回」回 Home；助手确认会场网络/热点状态备用。 |

### 第七幕 · 节拍 5：断线与恢复（2:18–2:38）【选演，可降级为截图讲解】

| 时间（秒） | 段落 | 口播逐字稿 | 同步画面 / 现场操作 |
| --- | --- | --- | --- |
| 2:18–2:26 | 断线 | 「傍晚六点二十，林屿合上电脑去吃饭。请看面板：状态立刻变成『连接中断』，但上一次读数和更新时间仍然保留在屏幕上——它不清空、不假装还在刷新；最近采样里这一段会写『未收到采样』。」 | 助手在笔记本停掉 v0.3.2 桥接进程（`pkill -f netsight-bridge` 或 Ctrl-C 前台进程；若用拔 USB 方式则拔掉数据线，注意 adb reverse 随之失效）。头显 Home 绿点变灰、出现警示卡「连接中断 / 无法连接……」与「重试」按钮，旧三指标仍在并附「以下为上次读取的状态」。备用帧 `assets/netsight/11-fixture-offline.png`（生产 Web 面板断线态夹具渲染）。 |
| 2:26–2:34 | 恢复 | 「通道恢复后，它按十秒一次的重试节奏自动接上，新的采样继续追加，配对始终都在。只有令牌失效的 401 才会清除配对、回到连接页；如果是伴侣版本和权限不匹配的 403，它会保留会话、明确提示升级伴侣——不会误清用户的配对。」 | 助手重新启动桥接（§4.4 步骤 4 的同一命令）；头显在 10 秒内自动恢复绿点「已连接」与新时间戳（或主讲点一次「重试」）。可切 `12-fixture-scope-mismatch.png` 展示 403 独立状态卡（夹具帧，口播注明是状态设计帧）。 |
| 2:34–2:38 | 韧性主张 | 「出问题时说清楚，恢复时不折腾人——这是一个监控工具该有的韧性。」 | Home 恢复实时刷新；主讲把手柄放回身侧或自然持握，进入收尾。 |

### 第八幕 · 收尾：安全、开源与邀请（2:38–3:00）

| 时间（秒） | 段落 | 口播逐字稿 | 同步画面 / 现场操作 |
| --- | --- | --- | --- |
| 2:38–2:46 | 工程与安全 | 「NetSight MR 不运营云服务，没有账号，没有广告和数据分析 SDK，也不使用头显的相机和麦克风。配对令牌存在 Android 加密存储里；电脑端桥的凭据文件权限是 0600、状态目录 0700，Windows 上还有账户级 DACL；新伴侣只授予只读权限。工程上，Go 桥全部包带竞态检测测试通过，Android 73 个单元测试、Web 62 个测试全绿。」 | 切 P7（工程与安全页）：左侧 `assets/netsight/14-fixture-settings.png`（设置页：液态玻璃开关、完成、更换电脑、降级样式的解除配对），右侧测试/门禁数字卡。 |
| 2:46–2:54 | 开源复现 | 「整个项目以 MIT 协议开源，仓库在 GitHub：Boulea7/netsight-mr。电脑上一条命令构建桥接，头显侧载 APK，再用 USB 反向转发——任何人三分钟就能在自己的 PICO 上复刻今天的演示。」 | 切 P8 收尾页：宽海报 `docs/roadshow/assets/netsight/05-store-landscape-2560x1440.jpg` 或方海报 `docs/roadshow/assets/netsight/06-store-square-1024.jpg` + 图标 `docs/roadshow/assets/netsight/15-icon-512.png`；屏幕上只留仓库地址与「MIT · 无账号 · 无广告 · 无云服务」。 |
| 2:54–3:00 | 金句收束 | 「林屿的一天还在继续。我们想做的，是让每一个在 MR 里工作的人，都不必为了看一眼自己的电脑，而回到现实。NetSight MR——谢谢各位评委。」 | 画面停在 P8 / 真机 Home；主讲鞠躬/致意；助手保持桥接与投屏不断，便于评委上前体验或追问时直接操作。 |

**超时压缩顺序**（若彩排超时或现场被压缩）：① 节拍 4 改为展示彩排留存诊断结果（省 10–15 秒操作）；② 节拍 5 改为口播 + `11-fixture-offline.png` 截图（省 20 秒）；③ P7 工程数字压缩为一句口播；**绝不压缩**节拍 1–3 的 live 连接与读数。

**秒级操作锚点（彩排对表用）**：`T+0:48` 点「连接此电脑」→ `T+0:56` Home 三指标出现 → `T+1:08` 加压启动 → `T+1:16` CPU 越过 80% → `T+1:36` 进最近采样 → `T+1:58` 进网络诊断 → `T+2:20` 停桥断线 → `T+2:28` 重启恢复 → `T+2:54` 金句。

---

## 3. 幻灯片大纲（8 页，每页含标题 / 要点 / 配图来源）

> 幻灯片建议 16:9、浅色 sage/森林绿 + 近黑墨字，与产品面板同一视觉语言（白底 `#FAFBF9` 类、主色森林绿 `#2F5D50` 类、强调琥珀仅用于图标）；字号标题 ≥40pt、正文 ≥20pt，后排可读。所有图片副本在 `docs/roadshow/assets/netsight/`；下表「源路径」为 NetSight 仓内原始位置，便于核对与替换为 T33 真机详情图。

### P1 · 封面：NetSight MR —— 不必回到现实，也能看见电脑

- 标题：**NetSight MR**
- 副标题：在 PICO Space Pro 的共享空间里，安静查看配对电脑的 CPU / 内存 / GPU 实时读数
- 角标：PICO Space Pro · PICO OS 6 · Spatial Compose 6.3.4 · MIT 开源 · 2026 PICO Space Program 决赛
- 配图（主视觉，铺满右半版或整版背景）：
  - 套件副本：`docs/roadshow/assets/netsight/05-store-landscape-2560x1440.jpg`（2560×1440，T28 商店宽海报：原创图标 + 产品名 + 中文主标语 + 连接页/状态条合成 + 三个卖点胶囊）
  - 源路径：`/Users/ln/Developer/Personal/_wt/netsight/integrate/android/assets/store/landscape-2560x1440.jpg`
  - 证据性质：商店营销素材，由仓内 OCR 审计通过的当前面板真实画面与 R1001 图标合成（来源 SHA 见 `docs/STORE_ASSETS_MANIFEST.md`）
  - 备用图标：`docs/roadshow/assets/netsight/15-icon-512.png`（源：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/jty-2026/assets/netsight-2-icon-512.png`，源自 NetSight `web/public/icons/app-512.png`）
- 对应脚本：0:00–0:06、2:46–3:00（首尾复用）

### P2 · 一个人的一天：林屿为什么需要这扇「空间小窗」

- 标题：**从一个真实开发者的一天开始**
- 要点（时间线）：
  - 08:50 开工：昨夜构建还在跑，不想摘头显
  - 10:40 构建：CPU 拉满还是卡死？需要趋势
  - 14:00 换网络：会场 Wi-Fi 拥挤，网络还是通道问题？
  - 18:20 收工：电脑合上，状态要诚实、配对不丢
- 旧办法四痛点：摘头显看屏 / VR 远程桌面重且吃带宽 / 手机监控 App 要账号 / 数据上云
- 主张一句：**不是又一个监控仪表盘，而是 MR 工作流里「余光可及」的只读一眼**
- 配图（小图或角落）：`docs/roadshow/assets/netsight/01-connect-screen-headset.webp`（1400×924，当前连接页脱敏画面；画面右上角在该素材帧中为「连接设置」，当前 0.3.2 代码文案为「设置」，同一入口）
  - 源路径：`/Users/ln/Developer/Personal/_wt/netsight/integrate/docs/media/paired-computer-headset.webp`
  - 证据性质：仓内脱敏当前面板画面（README「Current entry screenshots」表首图）

### P3 · 产品形态：头显小窗 + 你自己电脑上的开源桥

- 标题：**一个面板，一座桥，三条通道**
- 要点：
  - 头显端：原生 Kotlin + PICO Spatial Compose 6.3.4（arm64-v8a，16 KB ELF 对齐）；浅色森林绿面板，中英双语
  - 电脑端：`netdeck-bridge`（Go，单二进制，Windows/macOS/Linux），默认仅监听 `127.0.0.1:9477`
  - 通道 A（推荐）：USB `adb reverse tcp:9477 tcp:9477` → 面板「连接此电脑」环回一键配对
  - 通道 B：SSH 反向隧道 `ssh -N -R 9477:127.0.0.1:9477 <电脑>`
  - 通道 C：同一局域网直连，桥显式 `-listen :9477`，面板「使用配对码」输入地址 + 六位码（失败按源 IP 限流）
  - 节奏：成功后 5 秒一读；临时失败 10 秒重试；断线保留上次读数与时间
- 配图：
  - `docs/roadshow/assets/netsight/01-connect-screen-headset.webp`（连接页）
  - `docs/roadshow/assets/netsight/02-system-status-strip.webp`（1404×347，系统状态三指标条：处理器 43% / 内存 62% / 图形处理器 0% 与分段轨道）
  - 源路径：`.../netsight/integrate/docs/media/paired-computer-headset.webp`、`.../docs/media/host-metrics-headset.webp`

### P4 · 现场演示 1：真实读数，现场加压，绝不伪造

- 标题：**数字是真的：请评委现场给电脑加压**
- 要点：
  - CPU / 内存 / GPU 三指标，百分比保留伴侣提供的一位小数，内存以 GiB 显示（已用 / 总量）
  - 2026-12-05 本机彩排实测（v0.3.2 桥，HomeStudio / Mac17,14 / 128 GiB）：加压期间 CPU 67.3% → 89.2% → 89.5% → 92.1%；内存 69.5% → 70.7%（88.9 → 90.5 GiB）；GPU 24–27%
  - 诚实缺测：传感器无数据显示「暂无读数」；系统上报 0 才显示 0（对照 Wi-Fi 口径：上报 0 显示 0，缺测显示「未报告」）
  - 读数来自操作系统真实计数器，Windows QA 三笔读数曾与系统独立计数器吻合
- 配图：
  - `docs/roadshow/assets/netsight/02-system-status-strip.webp`（真机面板状态条）
  - `docs/roadshow/assets/netsight/09-fixture-home.png`（1880×1784，生产 Web 面板 Home 的无头渲染：`Fixture Office PC / Fixture Laptop 14 · Windows · x64`、已连接、上次更新、7.4% / 59.4%（18.9/31.8 GiB）/ 12%）
  - 源路径：`.../docs/media/host-metrics-headset.webp`；`.../docs/iterate/shots/panel-home-zh-940.png`
  - **图注必须写明**：`09` 为测试夹具虚构数据的生产界面渲染，不是真机截图；舞台数字以现场真机为准

### P5 · 现场演示 2：最近 12 次采样，看见构建的峰值与回落

- 标题：**12 个时间点，就是林屿的构建日志**
- 要点：
  - 本次连接最近 12 次记录，最新在上方；列：读取时间 / CPU / 内存 / GPU + 带轨道细进度条
  - 真实 Windows 伴侣三次采样回放：CPU 7.4% / 4.8% / 4.6%，内存均 59.4%，GPU「暂无读数」（348×440 浏览器回放画面，时间为收到样本的本地时间）
  - 断线期间历史段显示「未收到采样」，恢复后继续；读数仅存两端当前会话内存
  - 与 Android 端同构的 Web 面板有 62 个 Vitest 用例与 4 个测试文件守护同一状态机
- 配图：
  - `docs/roadshow/assets/netsight/03-recent-samples-decimal.webp`（主图，真实采样回放）
  - `docs/roadshow/assets/netsight/10-fixture-history.png`（1880×2024，夹具历史页）
  - `docs/roadshow/assets/netsight/04-recent-samples-strip.webp`（1330×388，三行宽条）
  - 源路径：`.../docs/media/windows-samples-decimal.webp`、`.../docs/iterate/shots/panel-history-zh-940.png`、`.../docs/media/windows-recent-samples.webp`

### P6 · 韧性与网络诊断：出问题说清楚，恢复不折腾

- 标题：**断线不丢读数，网络问题自己会说话**
- 要点（左：断线状态机）：
  - 临时失败 10 秒重试；断线保留上次读数 + 更新时间，状态「连接中断」+ 具体下一步 +「重试」
  - 仅 401 `unauthorized` 清除配对回连接页；403 `insufficient_scope` 保留会话并显示「版本/权限不匹配」，提示升级伴侣
  - 解除配对先 best-effort 调 `POST /api/v1/pair/revoke` 撤销会话，再清本地凭据
- 要点（右：头显网络诊断）：
  - 沿 Android 默认网络测 PICO 国区商店 DNS/HTTPS 业务应答 + PICO 互联下载 1 MiB（含建连计时）
  - 报告系统 VPN/网络类型、Wi-Fi 关联与协商接收速率、Wi-Fi 7 MLO 各链路信道/状态/收发速率；缺测「未报告」
  - 不需要电脑、位置权限或登录；不记录网络名称/地址/流量
- 配图：
  - `docs/roadshow/assets/netsight/11-fixture-offline.png`（断线警示卡 + 重试，夹具帧）
  - `docs/roadshow/assets/netsight/12-fixture-scope-mismatch.png`（403 版本/权限不匹配卡，夹具帧）
  - `docs/roadshow/assets/netsight/13-fixture-help-tunnels.png`（360 宽「如何连接」三条隧道命令，夹具帧）
  - 源路径：`.../docs/iterate/shots/panel-offline-zh-940.png`、`panel-scope-mismatch-zh-940.png`、`panel-help-zh-360.png`
  - 注：网络诊断结果页暂无入库截图（商店真机详情图 T33 `pending-t33`），本页用分项文案 + 现场真机结果，不使用渲染图冒充

### P7 · 创新与完成度：一座真实的桥，一套过门禁的工程

- 标题：**小窗背后，是真实协议栈与全绿测试**
- 要点（创新 / 功能纵深，一句带过不现场演）：
  - 同一 `netdeck-bridge` 内置真实局域网发现（mDNS/DNS-SD、SSDP/UPnP、ONVIF WS-Discovery、ARP/OUI 指纹、有界 TCP 探测）与 12 个协议适配器（Home Assistant、Matter、米家 miIO、ONVIF/RTSP、LG webOS、三星 Tizen、Chromecast、AirPlay、主机指标/DDC/CI、SSH、ADB、Wake-on-LAN），全部真实网络帧、无模拟桩；v0.3 面板是其中最克制的只读 `host:read` 入口
  - 空间与交互：PICO Spatial Compose 原生面板、标准 Compose 点击 + 凝视高亮/手柄射线同回调、手柄 Y/B 经 `OnBackInvokedCallback` + 纯函数 `PanelNavigation` 逐级返回（历史/诊断→Home，设置→来源页，换电脑表单→Home）
  - 无障碍与本地化：中英双语键对齐门禁（Android 70/70、Web 68/68、76 条映射）、≥56dp 命中、减少透明度/高对比/强制颜色
  - 质量门禁（2026-12-04 集成分支复跑）：Go `vet` 干净 + `go test -race` 11 个测试包全 ok；Web Vitest 62/62、`tsc` 0 错、构建成功；Android 13 个测试类 73/73、lint 无 error、Debug/Release APK 构建成功；`zero_leak_audit`（248 文件）、`ip_word_audit` 产品树 0 命中、`asset_audit`、i18n 9 个单测、`.github/scripts` 20 个 unittest 全过；15 张无头夹具截图 0 pageerror；`vibelab_check` PASS 20 / FAIL 3（剩余 3 项为 T33 真机详情图）
- 配图：`docs/roadshow/assets/netsight/14-fixture-settings.png`（设置页）；图标 `docs/roadshow/assets/netsight/08-icon-1024.jpg`
  - 源路径：`.../docs/iterate/shots/panel-settings-zh-940.png`；`.../android/assets/store/icon-1024.jpg`

### P8 · 收尾：MIT 开源，三分钟复刻

- 标题：**NetSight MR —— 让 MR 里的人，不必回到现实看电脑**
- 要点：
  - 仓库：`https://github.com/Boulea7/netsight-mr`（MIT，独立团队 Boulea7，无版号）
  - 三步复现：① 电脑 `cd bridge && go build -o netdeck-bridge ./cmd/netdeck-bridge` 并运行（默认环回 9477）；② `adb reverse tcp:9477 tcp:9477`（或 SSH/LAN）；③ 头显安装 APK，打开 NetSight MR，点「连接此电脑」
  - 隐私承诺：无云服务 / 无账号 / 无广告 / 无分析 SDK / 不用相机麦克风；数据不出你的头显、电脑与局域网
  - 邀请：「欢迎评委现在拿手柄试一下，也欢迎赛后在仓库提 issue」
- 配图：`docs/roadshow/assets/netsight/05-store-landscape-2560x1440.jpg` 或 `06-store-square-1024.jpg`（1024×1024）+ `15-icon-512.png`
  - 源路径：`.../android/assets/store/landscape-2560x1440.jpg`、`square-poster-1024x1024.jpg`、`.../docs/submission/jty-2026/assets/netsight-2-icon-512.png`

---

## 4. 真机演示运行手册

### 4.1 设备与物料清单（上台前逐项打勾）

| 类别 | 物料 | 要求 / 备注 |
| --- | --- | --- |
| 头显 | PICO Space Pro（PICO OS 6） | 电量 ≥80%，开启开发者模式与 USB 调试；预装 0.3.2 候选包（`dev.netsight.mr`）；两个手柄电量充足，至少一个已配对 |
| 演示电脑 | macOS 笔记本（本机已验证 arm64）或 Windows 工作站 | 与头显同场；macOS 用已构建的 `/Users/ln/Developer/Personal/_wt/netsight/integrate/bridge/bin/netdeck-bridge`（2026-12-05 构建，gitignored）；Windows 用 T29 `netdeck-bridge-0.3.2-windows-amd64.exe` 或 `go build` |
| 连接线 | USB-C 数据线（**必须支持数据**，非纯充电线） | 备一根；现场换口/换线是最高频救场动作 |
| 投屏 | 现场大屏 + PICO 投屏方式（系统投屏/采集卡） | 提前 30 分钟验证；另备笔记本浏览器投屏作为第二画面源 |
| 网络 | 会场 Wi-Fi 密码 + 手机热点 | 网络诊断走头显默认网络；会场网络差时切热点 |
| 兜底电脑/U盘 | 另一台笔记本或 U 盘 | 复制整个 `docs/roadshow/assets/netsight/`（15 张）与本文件；兜底 Web 面板依赖 `netsight/integrate/web/node_modules`（本机已存在） |
| 负载工具 | macOS 自带 `yes`；Windows 用 Go 构建或 PowerShell | 见 §4.5 |
| 录制 | 手机/相机全程录屏录像 | 既防现场争议，也是 T33 真机证据窗口的素材 |

### 4.2 赛前环境实测记录（2026-12-05，本机 HomeStudio）

以下为编写本套件时在主讲 Mac 上的**真实核查结果**，彩排时应复跑并以当天输出为准：

1. v0.3.2 桥接可构建：`cd /Users/ln/Developer/Personal/_wt/netsight/integrate/bridge && go build -trimpath -ldflags="-s -w" -o bin/netdeck-bridge ./cmd/netdeck-bridge` 成功（Go 1.27.4 darwin/arm64），`--help` 确认 `-listen` 默认 `127.0.0.1:9477`。
2. 以 `-listen 127.0.0.1:9477 -discovery=false -mdns=false` 启动后，`GET /api/v1/health` 返回 `version:"0.3.2"`、`mode:"live"`、`auto_pair_available:true`；环回 `POST /api/v1/pair/auto` 签发 47 字符 token；`GET /api/v1/host` 返回真实读数：`hostname=HomeStudio, model=Mac17,14, os=darwin/arm64, ram_total_gb=128`，首次采样 CPU 75.6% / GPU 27% / 内存 68.2%（87.4 GiB）。
3. 加压验证：4 个 `yes` 忙等期间连续四次 `/api/v1/host`：CPU 67.3 / 89.2 / 89.5 / 92.1%，内存 69.5 / 70.2 / 70.7 / 70.7%（88.9 → 90.5 GiB），GPU 27 / 27 / 27 / 24%。**节拍 2 的「数字现场跳动」在本机已验证可行。**
4. **端口冲突预警（重要）**：核查时 9477 上已有一个用户级旧守护进程在跑——PID 97175，二进制 `/Users/ln/Developer/Personal/netsight-mr/bridge/bin/netdeck-bridge -listen :9477`，`health` 报告 **version 0.2.0**、`bridge_id=netsight-homestudio`、监听 `*:9477`（LAN 模式、发现 11 台设备），由 `spacepro netdeck`（CLI v0.3.0，`/Users/ln/.local/bin/spacepro`）体系管理。v0.3.2 环回实例曾因更具体的 `127.0.0.1` 绑定优先而正常服务，但舞台上必须消除歧义：**赛前按 §4.4 步骤 2 确认 9477 由 0.3.2 环回实例应答**（停旧守护是可逆的本机操作，由使用者本人在彩排窗口执行；本套件编写过程中未停止该用户服务）。
5. adb 现状：`adb devices` 中无线传输 `127.0.0.1:15555` 为 `offline`（疑似此前 PICO 无线 ADB 残留），USB 未连接头显。赛前用 USB 线连接并在头显上允许调试；必要时 `adb disconnect 127.0.0.1:15555` 清理残留传输。
6. Web 兜底依赖就绪：`/Users/ln/Developer/Personal/_wt/netsight/integrate/web/node_modules` 存在，可直接 `npm run dev`（Vite 5173）或 `npm run build && npm run preview`（4173）。

### 4.3 上台时头显的两种起始状态与对应走法

- **状态 A（推荐，脚本默认）：停在「连接电脑」页**。若头显里没有有效配对（例如使用专用 roadshow 状态目录的新桥 + 新 APK），打开应用即连接页：标题「连接电脑」、提示「在电脑上打开 NetSight 伴侣，然后通过已有的 USB 或无线通道连接。」、深绿主 CTA「连接此电脑」、次级「使用配对码」、「如何连接」、「头显网络诊断」。直接按脚本 0:48 点击。
- **状态 B：打开直接进 Home（已恢复配对）**。这本身是「打开即恢复配对」卖点，开场 0:14 可直接用。到节拍 1 时演示重连闭环：右上角「设置」（素材帧中旧文案为「连接设置」，同一入口）→「更换电脑」（表单自动切到配对模式）→ 点「连接此电脑」→ 回到 Home。若想更彻底，可在「设置 → 解除配对」（有确认对话框「要移除这台电脑的配对吗？」）后回到连接页再演；解除配对会先通知桥撤销会话，安全可逆。

### 4.4 赛前 30 分钟操作步骤（设备助手执行，主讲熟悉）

```bash
# 1) 清理可能残留的无线 adb 传输，插上 USB-C 数据线后确认头显在线
adb disconnect 127.0.0.1:15555 2>/dev/null || true
adb devices -l                 # 期望看到 PICO 序列号状态为 device（首次需在头显内允许 USB 调试）

# 2) 确认 9477 上的桥版本；必须是 0.3.2
curl -fsS http://127.0.0.1:9477/api/v1/health | python3 -m json.tool
#    若 version 为 0.2.0（本机核查到的旧 spacepro 守护 PID 97175）：
#    由使用者确认后停止旧进程（可逆；它是用户自己的开发守护）：
#    kill 97175            # 或 pkill -f '/Users/ln/Developer/Personal/netsight-mr/bridge/bin/netdeck-bridge'

# 3) 启动路演专用 v0.3.2 环回桥（专用状态目录，避免与日常守护混淆；日志留 /tmp）
cd /Users/ln/Developer/Personal/_wt/netsight/integrate
nohup ./bridge/bin/netdeck-bridge \
  -listen 127.0.0.1:9477 -discovery=false -mdns=false \
  -state-dir "$HOME/.config/netsight-bridge-roadshow" \
  > /tmp/netsight-roadshow.log 2>&1 &
sleep 1
curl -fsS http://127.0.0.1:9477/api/v1/health | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d["version"], d["mode"], d["auto_pair_available"])'
#    期望输出：0.3.2 live True

# 4) 建立 USB 反向通道并核对
adb reverse tcp:9477 tcp:9477
adb reverse --list             # 期望：<serial> tcp:9477 tcp:9477

# 5) 安装/确认 APK（本地 debug 签名 release 包；路径以实际构建产物为准）
adb install -r android/app/build/outputs/apk/release/app-release.apk
#    若只有 debug 包：adb install -r android/app/build/outputs/apk/debug/app-debug.apk
adb shell am start -n dev.netsight.mr/.platform.LaunchActivity

# 6) （可选）命令行预检 host 读数，确认桥数据正常
TOKEN=$(curl -fsS -X POST http://127.0.0.1:9477/api/v1/pair/auto \
  -H 'Content-Type: application/json' -d '{"client_name":"roadshow-stage","platform":"macos"}' \
  | python3 -c 'import json,sys;print(json.load(sys.stdin)["token"])')
curl -fsS http://127.0.0.1:9477/api/v1/host -H "Authorization: Bearer $TOKEN" | python3 -m json.tool
```

Windows 演示机等价流程：运行 `netdeck-bridge-0.3.2-windows-amd64.exe -listen 127.0.0.1:9477 -discovery=false -mdns=false`（启动日志打印掩码六位码，环回一键配对不需要码）；USB 通道同样 `adb reverse tcp:9477 tcp:9477`。

### 4.5 现场加压命令（节拍 2 用）

- macOS（已验证，4 个忙等进程约把 CPU 推到 90%+）：
  ```bash
  for i in 1 2 3 4; do yes >/dev/null & done
  # 节拍结束后清理：
  pkill -x yes
  ```
  注意 `yes` 会占满单核；Apple Silicon 多核机器上 4 个进程足够让总 CPU 百分比显著上行，且不影响桥与投屏。
- 更贴故事的真实负载（推荐有时间时用）：在 `bridge/` 目录跑 `go test -race -count=1 ./...`（约 30–90 秒，CPU 真实升高且与「跑构建」叙事一致），或在 `android/` 跑 `./gradlew :app:assembleDebug --offline --max-workers=2`。
- Windows：在桥仓执行 `go test -race ./...`；或 PowerShell 启动若干忙等作业（`1..4 | ForEach-Object { Start-Job { while ($true) { } } }`，结束 `Get-Job | Stop-Job; Get-Job | Remove-Job`）。
- 加压时机：脚本 T+1:06 启动，T+1:24 前停止；助手用手机计时，避免负载持续到问答环节影响机器。

### 4.6 正式演示分步操作表（主路径）

| # | 谁 | 操作 | 预期画面 | 代码/事实依据 |
| --- | --- | --- | --- | --- |
| 1 | 主讲 | 应用库启动 NetSight MR（或 `adb shell am start`） | 连接页或已连接 Home；冷启动短暂加载 | `dev.netsight.mr/.platform.LaunchActivity`；`ComputerPanel.kt` 根挂载 |
| 2 | 主讲 | 若在连接页：注视/射线指向「连接此电脑」，捏合/扳机 | CTA 变「正在连接…」；通道状态行 | `ComputerPanel.kt#connectLocalWithProbe`；`panel_local`/`panel_loading` 文案 |
| 3 | 系统 | 面板探测 `http://127.0.0.1:9477/api/v1/health` → 环回 auto-pair（默认 `host_only=true`） | 进入 Home：电脑名/型号、绿点「已连接」、「上次更新」 | `POST /api/v1/pair/auto` 仅接受环回对端与环回/空 Origin；README 快速开始 §2 |
| 4 | 主讲/评委 | 停留观察两个刷新周期 | 每 5 秒读数与时间更新；三指标轨道条 | README：成功响应后 5 秒发起下一次读取 |
| 5 | 助手 | 启动 §4.5 加压 | 投屏中 CPU 百分比/轨道上行 | 本机实测 67→92%（§4.2-3） |
| 6 | 主讲 | 指向 GPU 栏并讲解缺测语义 | 有读数则展示；缺测显示「暂无读数」 | `panel_unavailable`；README「缺失的传感器显示暂无读数」 |
| 7 | 主讲 | 点「最近采样」 | 历史表：时间/CPU/内存/GPU + 细条；本次连接最多 12 行 | `SampleHistory`；`panel_history_scope`；`ComputerPanel.kt:473` |
| 8 | 主讲 | （可选）大屏切 `03-recent-samples-decimal.webp` 讲真实 Windows 回放 | 7.4/4.8/4.6%、59.4%、暂无读数 | README 媒体说明 |
| 9 | 主讲 | 点「返回系统状态」（或手柄 B/Y） | 回 Home；返回链：History→Home | `PanelNavigation.backTarget`（T04） |
| 10 | 主讲 | Home 点「头显网络诊断」→「开始检测」 | 逐项出 DNS/HTTPS/下载/Wi-Fi/MLO 结果 | `HeadsetNetworkPanel.kt`；`headset_network.xml` 全量文案 |
| 11 | 助手 | （选演）停桥 → 主讲展示断线态 → 助手重启桥 | 「连接中断」卡 + 旧读数保留；恢复后自动续 | README 轮询/断线语义；`panel_offline`/`panel_stale`/`panel_retry` |
| 12 | 主讲 | 右上角「设置」展示玻璃开关/更换电脑/解除配对（不真的解除，除非走状态 B） | 设置页与降级样式危险操作 | `ComputerPanel.kt:479-549` |
| 13 | 主讲 | 收尾停在 Home 或 P8 海报；保持桥接运行供评委体验 | — | — |

### 4.7 失败兜底决策树（「设备没反应」怎么办）

**总原则**：任何故障先给现场 30 秒自救；超过 60 秒未恢复就切兜底画面，口播继续（故事不中断）。所有兜底素材都在 `docs/roadshow/assets/netsight/`，兜底 Web 面板与真机同构。

**第一层 · 头显与应用**
1. 头显画面卡住/应用无响应：助手 `adb shell am force-stop dev.netsight.mr && adb shell am start -n dev.netsight.mr/.platform.LaunchActivity`；主讲重新点 CTA。
2. 凝视+捏合无反应（现场光照/眼动）：立即改用**手柄射线 + 扳机**——所有控件都是标准 Compose `clickable`，与凝视捏合同一回调；手柄 Y/B 是系统返回（`PanelNavigation` 逐级返回）。
3. 应用列表找不到/闪退：用备用 APK 重装（§4.4 步骤 5）；仍失败则头显重启一次（让助手在台下操作，主讲切 P2/P3 继续讲故事 60 秒）。

**第二层 · 投屏（大屏没画面不等于演示失败）**
4. PICO 投屏中断：主讲继续在头显内完成操作，助手把大屏切到**笔记本浏览器 Web 面板**（`cd /Users/ln/Developer/Personal/_wt/netsight/integrate/web && npm run dev`，开 `http://127.0.0.1:5173`，自动探测 9477 并可一键环回配对；Web 与 Android 同构文案/状态机，62 个测试守护），或直接打开 `assets/netsight/` 图片按节拍讲。
5. 采集卡/投屏线故障：换备用投屏方式（PICO 系统投屏到现场大屏）；手机录制的画面可作为事后证据，不影响现场。

**第三层 · 通道（最高频）**
6. 点「连接此电脑」后提示「未检测到头显到电脑的通道」（`panel_channel_missing`）：
   - 助手 `adb devices -l`：若头显 `offline`/不存在 → 拔插 USB-C 线、换数据线/换口、头显上重新允许调试；清理残留 `adb disconnect 127.0.0.1:15555`。
   - 重建反向转发：`adb reverse tcp:9477 tcp:9477` 并 `adb reverse --list` 核对；或用 `spacepro netdeck tunnel --port 9477`（本机 spacepro v0.3.0 已装）。
   - 无线备选：`ssh -fN -R 9477:127.0.0.1:9477 <电脑别名>`（首跑帮助卡 `13-fixture-help-tunnels.png` 有三条可复制命令）。
7. USB 通道整体不可用：切 **LAN 配对码路径**——桥以 `-listen :9477` 显式监听（启动日志有醒目警告），头显与电脑同一 Wi-Fi；面板点「使用配对码」，地址填 `电脑局域网IP:9477`（远程默认 HTTPS 口径按表单提示；局域网明文仅在用户显式选择时使用，`network_security_config` 仅放行环回明文，故 LAN 明文场景以现场实测的版本策略为准，优先用 USB/SSH），六位码从桥启动日志（掩码）或环回 `curl -s http://127.0.0.1:9477/api/v1/pair/code` 获取。配对失败按源 IP 限流，连续失败后换新码或重启桥。

**第四层 · 桥接与版本**
8. 连接一直「正在连接…」：助手在笔记本 `curl -fsS http://127.0.0.1:9477/api/v1/health`；不通则重启桥（§4.4 步骤 3）；通但版本是 0.2.0（本机核查到的旧守护）→ 停旧进程、起 0.3.2 环回实例（§4.2-4），头显侧重试。
9. 出现「版本/权限不匹配」卡（403 `insufficient_scope`，`panel_error_scope`）：这是设计内状态——会话保留；换 0.3.2 桥后点卡内「重新配对」；若现场无法换桥，本拍直接用 `12-fixture-scope-mismatch.png` 讲状态机，不纠缠。
10. 出现配对失效（401）：应用自动回连接页，再点「连接此电脑」即可（环回不需要码）。

**第五层 · 数据与诊断**
11. 已连接但 CPU 缺测/首次无值：CPU 利用率需要两个采样点，等 5–10 秒两个周期；Windows 多处理器组主机可能持续报 CPU 缺测（README 已如实说明）——把讲解重心移到内存/GPU，或改用已验证三指标齐全的 macOS 演示机。
12. GPU 显示「暂无读数」：**不是故障**，按脚本节拍 2 的诚实设计讲；需要画面时切 `03-recent-samples-decimal.webp`。
13. 数字长时间不刷新：确认桥进程存活、`curl /api/v1/host` 有新时间；面板失败后 10 秒重试，最多等 20 秒；仍不行点 Home 警示卡「重试」。
14. 网络诊断超时/分项失败：诊断页对 DNS/TLS/HTTP/下载各有独立诚实状态（超时可「重新检测」）；让它跑完并照结果讲「诊断本身就是用来定位问题的」；若会场网络完全不可用，展示彩排时留存的完成结果（面板返回后可重看本次结果），或切 P6 文案页。

**第六层 · 彻底无设备（Plan C）**
15. 头显无法在台上恢复：启用「图片 + 同构 Web」降级路演——主讲按 §2 脚本逐拍讲解，大屏依次放：`01` 连接页 → `09` Home → `02` 状态条 → `03` 采样表 → `11` 断线态 → `05` 海报；明确告知评委「这些是仓内脱敏真机画面与生产界面渲染帧，现场真机演示因设备故障改用画面走查，代码与测试可在仓库核对」。**诚实说明降级原因，不把夹具帧说成真机录屏。**
16. 时间被压缩到 90 秒：只演 0:42–1:56 核心三连（连接 → 加压读数 → 采样），收尾用 P8 一句话 + 海报。

### 4.8 彩排检查表（正式演出前一天与当天各走一遍）

- [ ] 完整走一遍 §2 脚本并计时，核心段 ≤ 78 秒，全程 ≤ 2:55（留 5 秒缓冲）
- [ ] 真机五节拍全部成功至少 2 次；连接/断线/恢复各演练 3 次
- [ ] 加压命令验证过数字明显上行；清理命令验证过
- [ ] `health` 版本 = 0.3.2；`adb reverse --list` 有映射；头显内应用版本正确
- [ ] 投屏链路（含备用 Web 浏览器画面）在现场环境验证
- [ ] 网络诊断在会场网络（或手机热点）跑通一次并留存结果页
- [ ] `assets/netsight/` 15 张图在演示电脑/U盘上能打开；幻灯片内嵌图片路径有效
- [ ] 手柄电量、头显电量、USB 数据线（数据）、备用线、热点就绪
- [ ] 手机录像机位与存储就绪
- [ ] 主讲能脱稿讲完 §5 的 Q1–Q10 要点；设备助手熟悉 §4.7 决策树
- [ ] **官方规则对齐**：彩排日让 NetSight 面板连续运行 ≥30 分钟无崩溃（期间经历多轮 5 秒轮询与至少一次断线/恢复），留存运行时长与现象记录（对应 T06 真机验收与「30 分钟无崩溃」规则）
- [ ] **多窗口同场**：在 PICO 共享空间里让 NetSight 面板与 PICO 浏览器/文档等至少一个其他空间窗口同屏共存、可移动/不互相遮挡，开场或节拍 1 顺带展示「它是共享空间里的一个常驻窗」（官方将多窗口列为基本要求；当前入口为单面板，旧 v0.2 三容器在 Git 历史中，不现场演旧栈）
- [ ] 确认路演口径不包含任何第三方 IP 名称、不展示旧 v0.2 HUD 素材

---

## 5. 评委 10 个刁钻问题与回答

> 回答原则：先给结论，再给证据/边界；不知道的不编，把未完成项（T33 真机详情图、正式签名、隐私主体占位）如实说成计划。每个回答控制在 30–45 秒口播。

**Q1：不就是一个 CPU 监控小窗吗？和活动监视器、任务管理器、手机监控 App 有什么本质区别？创新分在哪？**
答：区别在「场景位置」和「数据契约」。任务管理器是你要主动切过去的全屏工具；NetSight 把电脑的三项心跳放进 PICO 共享空间，在 MR 工作流里余光可及、不用摘头显、不用开远程桌面。它不是把任务管理器搬进 VR，而是一个刻意只读、5 秒一拍的空间面板：断线保留时间戳、缺测写「暂无读数」、12 次采样可回看。背后是真实的 Go 桥协议栈和严格的 scope/配对安全模型。创新不是界面花哨，而是「MR 原生的设备在场感 + 诚实数据状态机」，这在现有 PICO 商店里没有同类克制做法。

**Q2：现场这些数字是真的吗？会不会是预录视频或 mock 数据？**
答：是真机、真桥、真读数，而且评委可以当场验证。第一，我现在可以请助手在电脑上启动负载，CPU 会在两个刷新周期内真实爬升——我们今天彩排实测从 67% 升到 92%。第二，仓库公开，`GET /api/v1/host` 返回的字段和操作系统计数器一致；仓内 `docs/media/windows-samples-decimal.webp` 是 Windows 伴侣三次真实采样（7.4/4.8/4.6%、内存 59.4%）的回放。第三，我们的测试夹具截图（`docs/iterate/shots/`）全部明确标注虚构数据，商店真机详情图槽位仍标 `pending-t33`，我们从不把渲染图冒充真机截图。今天台上这台 PICO 跑的就是当前 0.3.2 构建。

**Q3：为什么 GPU 有时显示「暂无读数」、有时显示 0%？这是不是 bug 或者数据造假？**
答：这是刻意的三态语义，不是 bug：伴侣成功读到传感器并上报数值时显示数值（包括系统真的上报 0，就显示 0）；伴侣没有该传感器或被系统限制读取时，显示「暂无读数」；网络诊断里 Wi-Fi 链路同理——系统上报 0 Mbps 显示 0，系统未提供显示「未报告」。我们在 README 和商店文案里都写明「不伪造 0 或 100」。原因是不同平台/硬件的 GPU 遥测可得性不同（例如部分 Windows 多处理器组主机 CPU 也会缺测，CPU 首次采样需要两个采样点）。把缺测如实暴露，比给一个看起来完整的假仪表盘更符合工具的可信度。

**Q4：你的数据安全和隐私模型到底是什么？同局域网的人能不能偷到我的配对令牌或读数？**
答：四层。① 通道默认安全：v0.3 桥默认只监听 `127.0.0.1:9477`，USB `adb reverse` 和 SSH 隧道都把端口收在头显/电脑的环回；环回一键自动配对严格校验对端是 loopback 且 Origin 为空/环回，非环回来源直接拒绝，且默认只授予 `host:read` 只读 scope。② 配对码路径：局域网直连必须输入桥日志里的六位码，认领接口按源 IP 限流，码会轮换。③ 存储：Android 侧令牌在 EncryptedSharedPreferences（AES256-GCM），`allowBackup=false`，网络安全配置全局禁明文、仅放行环回主机名；电脑侧状态目录 0700、凭据文件 0600，Windows 上用受保护 DACL 限定当前账户。④ 产品面：无云服务、无账号、无广告/分析 SDK，不申请相机麦克风，数据只在头显、自己的电脑和局域网之间；解除配对会先调 revoke 撤销会话。我们也在 PRIVACY.md 提供中英双语全文。

**Q5：为什么必须在电脑上跑一个桥接程序？普通商店用户不会用 Go 编译，这个门槛怎么解决？**
答：产品形态是「头显面板 + 你自己电脑上的伴侣」，这是数据不出局域网的前提——头显不直接读你的电脑，而是通过你授权的桥。门槛我们已经压到最低：桥是无界面单二进制，T29 产出 Windows/macOS/Linux 四平台二进制，`go build` 一条命令；首跑页有三步引导和三条可复制命令（`spacepro netdeck tunnel`、`adb reverse`、`ssh -R`），主 CTA 会先探测通道并在缺失时给出具体下一步；PICO 商店审核备注里写了审核员四步复现路径。面向决赛和开发者/XR 玩家群体，这个门槛是可接受的；后续我们计划提供带安装向导的桌面伴侣和自动隧道，把 USB 通道做成插上即连。

**Q6：你们参赛材料里还写了五引擎局域网雷达、智能家居控制、RTSP 视频窗、三套容器，为什么 3 分钟只演一个 CPU 面板？是不是「宣传一套、装上另一套」？**
答：这是我们主动做的路线收敛，我如实说明。早期 v0.2 我们探索过完整的深色 MR 战术 HUD：真实局域网发现、12 个协议适配器、视频窗和高危动作确认，代码、测试和 GitHub Release 历史都在。但评审和真机走查发现，入口里那个大而全的 HUD 体验粗糙、叙事分裂，而最可靠、最诚实、最能立刻交付价值的是「配对电脑只读指标小窗」。所以集成分支按路线 B 把旧 HUD 从打包入口移除/归档（Git 历史可回退），把当前浅色 ComputerPanel 作为唯一启动入口，商店素材、README、参赛口径全部统一到 v0.3.2；桥的发现与协议能力保留在同一座 Go 服务里作为底座和后续扩展（`SignalAdapter` 插件接口）。今天路演只演我们敢在真机上保证每一拍都成立的产品；材料中描述的纵深在仓库代码与测试中可核对，但我们不拿不可达的旧界面做现场演示。

**Q7：PICO 是空间计算设备，你这个面板本质是个平面小窗，空间交互体现在哪里？会不会只是把手机监控页搬到头显里？**
答：空间价值不在于把界面做成 3D 特效，而在于它占据共享空间中的一个稳定位置，成为 MR 工作流的常驻「环境仪表」：你在头显里同时开文档、代码和其他空间窗口，NetSight 小窗在余光里持续刷新，不需要切换应用、不需要低头看手机。按赛事多窗口要求，彩排会让它与浏览器/文档窗口在共享空间同场共存。工程上它是原生 PICO Spatial Compose 面板，支持透明/不透明材质跟随系统设置、凝视高亮与手柄射线同一点击入口、手柄 Y/B 经统一返回链逐级导航、≥56dp 命中区和无障碍颜色/动效设置。网络诊断还直接使用 Android 默认网络与 Wi-Fi 7 MLO 系统 API，这是头显独有、手机监控 App 拿不到的视角。更重的空间锚定/多窗口能力在桥的 anchors 协议和旧栈中已有验证，会按当前面板节奏逐步接回，而不是为了演示硬加。

**Q8：你们的测试和真机验收到底到什么程度？决赛现场设备万一和彩排环境不一样怎么办？**
答：工程门禁是实的：Go 桥 `go vet` 干净、`go test -race` 11 个包全过；Web 62/62 测试、tsc 0 错；Android 13 个测试类 73/73、lint 无 error、Debug 与 Release APK 都构建成功；还有密钥泄露、第三方词表、i18n 键对齐、素材规格等 Python 门禁和 20 个脚本单测；15 张生产界面无头截图 0 pageerror。我今天还在本机把 0.3.2 桥真实跑起来并做了加压验证。诚实的边界是：4–7 张 2560×1440 真机详情图和 ≤3 分钟商店视频仍在 T33 设备窗口拍摄（素材审计明确标 pending，vibelab 检查剩 3 个 FAIL 都是这一项），正式签名与隐私主体信息是发布事项；官方要求的 30 分钟无崩溃运行已排入 12-04–12-18 真机测期的 T06 验收，彩排当天会让面板连续跑满并记录。决赛演示我们选择最稳的 USB 环回通道，并准备了 LAN 配对码、SSH 隧道、同构 Web 面板和脱敏截图四级兜底（手册 §4.7）；现场这台 PICO 的 live 演示本身就是最新的真机验收。

**Q9：你们的图标和视觉是不是借鉴了某个知名科幻作品？项目命名和素材有没有第三方 IP 风险？**
答：没有。NetSight 的图标是按 PICO R1001 三层图标规范原创绘制的准星/菱形扫描标识（青与琥珀、四角取景框），1024 分层资产在仓并通过像素闸门；路演使用的界面是我们自己的浅色森林绿面板，所有截图都经过 OCR 与隐私双检，不含真实设备名。项目早期探索阶段曾使用过第三方派生风格的候选命名和深色主题，我们已经按仓内 `IP_RENAME_MAP` 做全量原创化清理，旧品牌素材（含烤字海报和 v0.2 展示视频）一律不用于参赛与路演，需要替换的公开 Release 资产走用户授权流程。今天这份路演套件的脚本、幻灯片和问答不包含任何第三方作品专有名称；代码侧 `ip_word_audit` 对产品树扫描 0 命中。

**Q10：PICO 官方有「PICO 互联」串流，可以把电脑画面投到头显，为什么还要 NetSight？评委现在想复现，给我三步。**
答：两者是互补而不是替代。官方互联/串流解决的是「在头显里远程使用整台电脑」：它编码整个桌面、依赖带宽、有延迟和编码开销；NetSight 解决的是「不进入远程桌面，只余光知道电脑忙不忙」：每 5 秒一次几 KB 的 JSON 指标，不串流、不占 GPU 编码、断线有诚实状态、数据面更小，还附带头显自身的网络诊断。复现三步：① 电脑上构建并运行桥（`cd bridge && go build -o netdeck-bridge ./cmd/netdeck-bridge && ./netdeck-bridge`，默认环回 9477）；② `adb reverse tcp:9477 tcp:9477`（或 SSH `-R` / 同 LAN 配对码）；③ PICO 上安装 APK、打开 NetSight MR、点「连接此电脑」。全程不需要账号、不需要云、不需要位置权限，MIT 协议，仓库 `github.com/Boulea7/netsight-mr`，欢迎评委赛后照着跑。

**备用快问快答（可能被追问）**
- *商业化/可持续？* 免费、MIT、无内购无广告；团队独立维护，桥的适配器与 Kotlin `SignalAdapter` 插件接口让社区可扩展；参赛与商店阶段不设商业门槛。
- *支持几台电脑？* 当前面板一次配对一台电脑（设置里可「更换电脑」/解除配对）；桥本身可服务多主机与多设备发现，多电脑面板在路线图上。
- *为什么叫 NetSight？* 网络 + 视野（sight）：在空间里看见你网络中自己设备的状态；图标是原创准星。
- *会收集数据吗？* 不收集个人数据；配对令牌只在设备加密存储与电脑本地状态目录；网络诊断不记录网络名称/地址/流量；完整条款见仓内 `PRIVACY.md`。
- *iOS/Quest 呢？* 当前交付 PICO Space Pro 原生 APK + 同构 Web 面板（React 19 + WebSpatial）；桥跨平台；其他 XR 平台取决于 Spatial 运行时适配，是后续事项。

---

## 6. 评分项 → 路演证据映射（创新 25 / 视觉 15 / 交互 15 / 功能 25 / 完成度 10 / 路演 10）

| 评分项（分值） | 评委关注点 | 路演中的兑现 | 可出示的仓库/实测证据 |
| --- | --- | --- | --- |
| 创新（25） | 空间原生价值、差异化、技术亮点 | 「MR 工作流余光监控」定位；诚实三态数据；头显网络诊断（默认网络 + Wi-Fi 7 MLO）；环回自动配对 + host:read 最小权限；同一 Go 桥真实协议底座 | README 第 3–13 行；`docs/PROTOCOL.md`；`HeadsetNetworkPanel.kt` + `headset_network.xml`；`skills/netsight/SKILL.md`；Q1/Q6/Q7 |
| 视觉（15） | 美术完成度、品牌一致、排版材质 | 浅色 sage/森林绿面板、大数字 + 分段轨道、玻璃工具栏；T28 商店海报/方海报/图标全套统一；8 页幻灯片沿用同一视觉语言 | `assets/netsight/01,02,05,06,08`；`docs/STORE_ASSETS_MANIFEST.md`（SHA/规格/OCR）；R1001 三层图标 `docs/APP_ICON.md` |
| 交互（15） | 输入模态、反馈、导航、无障碍 | 手柄射线/凝视捏合同一点击入口；Y/B 与返回键纯函数逐级导航；56dp 命中；中英切换；减少透明度/高对比/强制颜色；连接页内联校验与通道状态 | `ComputerPanel.kt`（`PanelButton`/`ChannelStatus`/`PanelField`）；`PanelNavigation.kt`；`PanelPairValidation.kt` + 测试；`host_panel.xml` |
| 功能（25） | 功能完整、数据真实、闭环 | 配对三通道 + 安全状态机；三指标 5 秒轮询；最近 12 采样；断线保留/恢复；401/403 分流；revoke；网络诊断全分项；双语 | README 快速开始；`STORE_SUBMISSION_PACK.md` §2 文案；本机 live 验证 §4.2；Q2/Q3/Q4/Q10 |
| 完成度（10） | 可构建、可测试、门禁、物料、诚实边界 | 三端测试与 CI 数字；双 APK 构建；素材门禁；路演手册与兜底；如实标注 T33 pending 与发布占位项 | README「构建与测试」基线；`Makefile`；`docs/release-v0.3.2-checklist.md`；`docs/STORE_ASSETS_MANIFEST.md`；Q8 |
| 路演（10） | 叙事、稳定性、问答 | 用户故事贯穿 180 秒逐秒脚本；8 页幻灯片；五步真机演示 + 六级兜底；10 问 10 答；评分映射（本表） | 本文件 §2–§5；`assets/netsight/` 15 张配图；§4.8 彩排表 |

---

## 7. 配图素材索引（本套件副本 → 源路径 → 证据性质 → 用途）

副本目录：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/roadshow/assets/netsight/`

| 套件文件 | 尺寸 | 源路径（NetSight integrate 仓） | 证据性质 | 用于 |
| --- | --- | --- | --- | --- |
| `01-connect-screen-headset.webp` | 1400×924 | `docs/media/paired-computer-headset.webp` | 仓内脱敏当前面板真机/当前画面（README 入口截图表） | P2/P3、脚本 0:42、兜底 Plan C |
| `02-system-status-strip.webp` | 1404×347 | `docs/media/host-metrics-headset.webp` | 真实面板系统状态条（43/62/0） | P3/P4、开场 |
| `03-recent-samples-decimal.webp` | 348×440 | `docs/media/windows-samples-decimal.webp` | Windows 伴侣三次真实采样的浏览器回放（7.4/4.8/4.6、59.4、暂无读数） | P5、节拍 3 |
| `04-recent-samples-strip.webp` | 1330×388 | `docs/media/windows-recent-samples.webp` | 真实采样三行宽条（5%/5%/7%、59%） | P5 备用 |
| `05-store-landscape-2560x1440.jpg` | 2560×1440 | `android/assets/store/landscape-2560x1440.jpg` | T28 商店宽海报（真实面板画面 + R1001 图标合成，OCR/审计通过） | P1/P8、开场/收尾大屏 |
| `06-store-square-1024.jpg` | 1024×1024 | `android/assets/store/square-poster-1024x1024.jpg` | T28 Space Program 方海报 | P8 备用 |
| `07-video-cover-2560x1440.jpg` | 2560×1440 | `android/assets/store/video-cover-2560x1440.jpg` | 演示视频封面候选（≤3 分钟视频本身仍待 T33） | 备用 |
| `08-icon-1024.jpg` | 1024×1024 | `android/assets/store/icon-1024.jpg` | R1001 原创图标商店 JPG | P7/P8 |
| `09-fixture-home.png` | 1880×1784 | `docs/iterate/shots/panel-home-zh-940.png` | 无头 Chromium 对 Web 生产构建的夹具渲染（虚构主机/数据，0 pageerror） | P4（须标注夹具） |
| `10-fixture-history.png` | 1880×2024 | `docs/iterate/shots/panel-history-zh-940.png` | 夹具历史页渲染 | P5（须标注夹具） |
| `11-fixture-offline.png` | 1880×1704 | `docs/iterate/shots/panel-offline-zh-940.png` | 夹具断线态渲染 | P6、节拍 5 兜底 |
| `12-fixture-scope-mismatch.png` | 1880×860 | `docs/iterate/shots/panel-scope-mismatch-zh-940.png` | 夹具 403 不匹配态渲染 | P6、Q4/Q8 |
| `13-fixture-help-tunnels.png` | 360×1040 | `docs/iterate/shots/panel-help-zh-360.png` | 夹具「如何连接」三命令窄窗渲染 | P3/P6、通道兜底 |
| `14-fixture-settings.png` | 1880×1800 | `docs/iterate/shots/panel-settings-zh-940.png` | 夹具设置页渲染 | P7 |
| `15-icon-512.png` | 512×512 | `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/jty-2026/assets/netsight-2-icon-512.png`（源 `web/public/icons/app-512.png`） | 原创图标 PNG | P1/P8 |

**不得使用的素材**：`docs/media/preview.webp`（960×540，旧 v0.2 深色 HUD 动图，首帧曾含真实设备名、已打码但仍是旧栈画面）、`docs/media/optics-hud.png`、`docs/media/onboarding-stage0.png`、`android/assets/banner-wide-2560x1440.png`、`banner-square-1024x1024.png`、Release v0.2.0 的 banner 与展示视频——均烤入旧派生命名/旧品牌标题，按 T08/T09 口径不进入路演。T33 的 4–7 张 2560×1440 真机详情图与 ≤3 分钟演示视频入库后，应替换 P4–P6 的夹具帧与本套件兜底图，并把 §2 节拍 4 的诊断结果页换成真机截图。

---

## 8. 口径与合规红线（主讲、幻灯片、问答共同遵守）

1. **IP 清洁**：不使用任务书与 `docs/IP_RENAME_MAP.md` 词表中的任何第三方作品专有名称（游戏角色/公司/系统名、影视与小说名、地名、智能体名等），不使用旧派生品牌词；产品只称 **NetSight MR**，团队署名 **Boulea7**。
2. **产品口径统一到 v0.3.2 当前入口**：现场只演浅色 ComputerPanel 五节拍；多协议雷达/视频窗/旧 HUD 只在 Q6/Q7 作为「同一桥的底座与历史收敛」口头说明，不展示旧画面、不现场操作旧栈。
3. **证据分级诚实**：真机 live ＞ 仓内脱敏真机画面（`docs/media`）＞ 商店合成素材（T28）＞ 无头夹具渲染（`iterate/shots`，必须口头/图注说明是夹具）；不声称 T33 真机详情图/演示视频已完成；不声称正式签名、隐私主体已就绪。
4. **数字口径**：版本 0.3.2（versionCode 5）；测试数引用 README 2026-12-04 基线（Go 11 包 `-race` 全 ok；Web 62/62；Android 13 类 73/73；门禁数字见 P7）；本机加压数字标注「2026-12-05 彩排实测」。
5. **安全表述不夸大**：LAN 明文 HTTP 是显式选择的权衡（默认环回、全局禁明文仅放行环回）；舞台优先 USB/SSH 环回；不承诺「绝对安全」，讲具体机制。
6. **不涉及内部事项**：雇主 COI、账号认证、发布提交等是使用者本人流程，路演与问答不展开、不提及。
7. 本文件所有命令均为只读核查或本机可逆操作；赛前停止旧桥守护、安装 APK 等动作由使用者本人在彩排窗口授权执行。

---

## 9. 一页纸上台卡（打印 A5，主讲手持 / 助手台本）

**时间锚点（对表用）**

| 秒 | 动作锚点 | 必说一句 |
| --- | --- | --- |
| 0:00 | 海报 P1，开场 | 「先不讲功能，讲一个人的一天。」 |
| 0:48 | 点「连接此电脑」 | 「只点这一个按钮；环回自动配对，默认只读。」 |
| 0:56 | Home 三指标出现 | 「每 5 秒一次，打开即恢复配对。」 |
| 1:08 | 助手加压 | 「请评委看处理器——数字是真的。」 |
| 1:24 | GPU 缺测/读数 | 「读不到就写『暂无读数』，绝不伪造 0 或 100。」 |
| 1:36 | 进「最近采样」 | 「最近 12 次，看见构建峰值过去。」 |
| 1:58 | 网络诊断 | 「不需要电脑、位置、登录；测商店应答和 1 MiB 下载。」 |
| 2:20 | 停桥断线 | 「读数和时间保留，状态说清楚。」 |
| 2:28 | 重启恢复 | 「10 秒重试，配对不丢；401 才重配。」 |
| 2:54 | 金句 | 「不必为了看一眼电脑，而回到现实。NetSight MR，谢谢。」 |

**故障第一动作（30 秒）**：① 头显卡 → 手柄射线替代凝视；② 连接失败 → 助手 `adb devices` + `adb reverse tcp:9477 tcp:9477` + `curl health` 看版本必须 0.3.2；③ 投屏断 → 大屏切笔记本 Web 面板或 `assets/netsight/` 图片；④ 60 秒修不好 → 切 Plan C 图片走查，口播不停。

**切换兜底时的垫场话术（每句 5–10 秒，自然过渡）**

- 切 Web 面板：「为了让大屏看得更清楚，我把同一套面板的 Web 同构客户端投出来——它和头显端共用同一套状态机和文案，测试也是同一批契约。」
- 切截图走查：「现场设备通道有点波动，我先用仓库里脱敏的真机画面把这一拍讲完；这些画面都来自公开仓库，代码和测试评委可以随时核对。」
- 诊断超时：「诊断本身就是用来定位问题的——大家看，DNS、HTTPS、下载每一项都有独立的诚实状态，超时可以重测，这正是它的设计。」
- 断线节拍没演成：「断线恢复的状态机在这张夹具帧里可以看到：旧读数保留、警示卡带重试；真机上它会在十秒内自动接上。」
- 被问住时：「这是个好问题，准确的边界是……（按 §5 回答）；完整证据在仓库 `docs/` 和测试里，赛后我可以把链接发到交流群。」

**Q&A 关键词速记**：真数据可加压验证（67→92%）｜三态诚实（数值/0/暂无读数）｜安全四层（环回+host:read、六位码限流、AES-GCM/0600、无云无相机麦）｜桥是单二进制+三通道+三步引导｜路线收敛（当前只演面板，旧 HUD 在 Git 历史，桥协议底座仍在）｜空间价值=共享空间常驻余光仪表+多窗口共存+返回链/无障碍｜完成度（Go race 11 包、Web 62、Android 73；T33 真机图 pending 如实说；30 分钟 soak 已排期）｜IP 全原创+词表扫描 0 命中｜与 PICO 互联互补（轻量指标 vs 整屏串流）+ 三步复现。

---

*本套件为路演备料，不打开、不填写、不提交任何比赛/商店表单。配套申报材料见 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/jty-2026/netsight-mr.md`；NetSight 仓内商店字段包见 `/Users/ln/Developer/Personal/_wt/netsight/integrate/docs/STORE_SUBMISSION_PACK.md`。*
