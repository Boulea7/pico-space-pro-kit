# IoT Hack 领域头脑风暴：智能家居、IoT 与 2077 式设备 hack 的 PICO Space Pro 机会清单

> 领域：**智能家居 / IoT / 赛博朋克式设备 hack —— Home Assistant、米家、Matter、摄像头、电视与显示器、「看一眼即控制」**
> 目标设备：**PICO Space Pro（B3110 / Qualcomm SM8850P / PICO OS 6 / Android 16；计算单元 + 眼镜分体；眼手交互为主，手柄与腰带配件）**
> 成文日期：2026-12-04
> 资料边界：仅基于公开仓库（`Boulea7/pico-space-pro-kit`、`Boulea7/netsight-mr`、`Boulea7/holovoice-xr`、`Boulea7/gazedrop-xr`）、PICO 官方公开开发者文档与各协议/开源项目的公开资料；不含任何个人信息、内网地址、设备序列号或凭据。
> 评分来源：25 个候选经 14 类角色（visionOS 设计师、PICO 系统工程师、B 站科技区 UP 主、硬核极客、打工人、Claude Code 程序员、产品经理、影视发烧友、智能家居发烧友、大赛评委、应用商店编辑、开源维护者、安全研究员、教师）加权评审后的融合排序。

---

## 0. 领域洞察：为什么「看一眼即控制」在这个领域成立，而且现在能做

**智能家居的交互史是一部「入口迁移史」**：墙上开关 → 手机 App 列表 → 音箱语音 → 自动化规则。每一次迁移都在降低「找到设备」的成本，但始终没有解决三个结构性问题：

1. **设备与位置脱钩**。App 里的「客厅灯-2」「摄像头-3」是抽象 entity，用户站在真实房间里要在几十个图标中反查它对应哪台物理设备；米家、Home Assistant、Matter、厂商云各有一套命名，同一台设备在四个系统里有四个 ID。
2. **状态与空间脱钩**。摄像头视锥扫到哪里、Wi-Fi/Zigbee 信号被哪堵墙截断、扫地机地图和真实地板如何对齐、烟感的声音来自哪个角落——这些信息本质是**空间几何**，却被压缩成列表、曲线和数字。
3. **控制与信任脱钩**。ADB、ONVIF、miIO、HA Token 这些「黑客能力」一旦能从头显直接触达真实执行器（关阀、断电、禁广告、改网络），演示越爽，安全边界越重要。

PICO Space Pro 恰好是第一个把这三件事同时变成原生能力的消费级设备：

- **感知与坐标**：彩色透视（VST 延迟 <10ms 级）、dToF 深度、Spatial Mesh / Plane / Depth、WorldTracking 与持久 Spatial Anchor、170+ OpenXR 扩展、ETAF 约 1ms 注视焦点；Full Space 下可用 AR Foundation 6.0 的 Anchor/Mesh/Plane。
- **眼手交互**：凝视射线 + Pinch 捏合 + 长按确认（Hold-to-Breach 1.5s 模式已在 NetSight 落地），视线落点可与任意空间四边形/深度网格求交。
- **计算与模型**：SM8850P 端侧 NPU 经 SpatialML（`com.pico.spatial.ml:securemr` / `readback`）与 LiteRT（`.tflite` 走 QNN/NPU JIT）跑检测、OCR、音频事件模型；离线栈已有 sherpa-onnx v2.0.3（TEN-VAD + SenseVoiceSmall + CAM++）与 HY-MT 翻译。
- **全栈连接**：ADB（USB + Android 11 无线调试 TLS/mDNS `_adb-tls-connect._tcp` + 5555）、侧载 APK、USB-C OTG 与官坞 DP/HDMI/全功能 USB-C 视频输入（HDMI 4K30 已现场验证）、免驱 MS2130 UVC、PICO Connect 最多 3 块 4K90 Mac/Windows 虚拟屏、局域网与 `spacepro-sshd`/Tailscale 回环。
- **现成开源资产把「想法」压缩成「胶水」**：
  - `pico-space-pro-kit`：Go 静态 CLI `spacepro` + 64 项 MCP 工具（命名 `spacepro_<group>_<subcmd>`，`mcp serve --readonly/--allow-write`）；`internal/adb` 覆盖 mDNS 发现/connect/shell/input/push/install；`internal/cast` 封装 scrcpy 参数与 `--no-audio` 安全守卫、4K HTTP-FLV `:3342`；四层无线桥（127.0.0.1:15555 ADB、`spacepro-sshd :2222` 支持 `ssh -R`、USB 反向、NCM/双千兆）；`offline sideload` 带 16KB ELF 预检。
  - `netsight-mr` 的 `netdeck-bridge`（`:9477`，mDNS `_netsight._tcp`，协议 v0.2.0，zero-fake live 模式）：**五个发现引擎**（ARP 探测、mDNS/DNS-SD 浏览、ONVIF 发现、SSDP/UPnP、带 OUI 的扫描器）与**协议适配器**（ONVIF、RTSP/HLS/WHEP 流、Home Assistant、Matter、miIO、webOS、Tizen、Chromecast/CastV2、AirPlay、macOS Host、AVFoundation 采集）；已有锚点 API（`GET/POST /api/v1/anchors`）、设备遥测 WS、MJPEG 中继与快照、WHEP 协商、YAML allowlist、6 位配对码/loopback 一键配对、分级 scope 与 Tier-3 `confirm_token`（`hold_ms: 1500`）。
  - `holovoice-xr`（`:9488`）：真机验证的前台麦克风守护（Oboe/AudioRecord 16kHz PCM16）、VAD 门控流式 ASR、说话人锚定字幕 WS、双语翻译与空间音频 cue。
  - `gazedrop-xr`（`:9499`）：凝视锁定的文件/Agent 上下文胶囊投递，`gazedrop://beam?peer=...&host=...&port=...` 深链。

**因此本领域的机会排序遵循三条判据**：

- **复用度决定赛期生死**：Top 10 中 9 个能直接挂靠上述四个仓库的既有包/协议栈，3 天内可做出「30 分钟无崩溃完整闭环」；纯新硬件依赖（红外反光、多通道麦克风阵列、SLAM 配准）只作为切片内的加分项或后置里程碑。
- **第一帧奇观 + 30 秒可懂闭环决定传播**：光锥扫进床面变红、客厅变成红色 ctOS 攻击链、声音钉成脉动球、地板手绘变成扫地机地图——都是「一眼看懂、捏合即改、改完回验」的演示。
- **安全模型决定能否上架与开源**：所有写操作走命令白名单、审计日志、allowlist、Hold-to-Breach 与执行后截图/读回校验；攻击类功能只对 allowlist 靶场生效，摄像头/针孔类功能必须处理隐私合规与告知。

一个贯穿性判断：**`GeoBind`（anchor↔entity 空间注册表）是其余十几个候选的公共地图底座**，而 **`GhostHand` 是复用度最高、演示最稳、最能同时满足「多窗口/真实设备闭环」硬门槛的冲奖王牌**；`LensWard` 与 `HomeBreach` 是传播上限最高的两张牌，但分别背负硬件长尾与商店审核风险。

---

## 1. 评分方法

每个点子按三个维度各打 0–10 分，**总分 = 三项之和（满分 30）**：

| 维度 | 含义 |
| :--- | :--- |
| **wow（奇观/传播）** | 第一帧视觉冲击、短视频可信度、跨圈传播力、评委记忆点 |
| **feasible（3 天可行性）** | 对现有四个公开仓库栈的复用度、API/SDK 成熟度、硬件依赖、真机验证状态 |
| **value（用户/生态价值）** | 真实人群频次与痛点强度、比赛创新分、开源生态杠杆、付费/上架前景 |

下文 Top 10 按总分降序；每个点子给出评分明细、卖点、用户、眼手体验流程、技术方案、1–3 天 MVP、惊艳点、风险对策与挂靠/新仓建议。

---

## 2. Top 10 点子详案

### Top 1 · GhostHand 隔屏之手：ADB/scrcpy 接管任意安卓大屏的空间调试台

**编号 c7 ｜ 总分 27.2/30（wow 8.9 · feasible 9.0 · value 9.3）**

- **一句话卖点**：看向三米外的小米电视，它的真实桌面浮在机身旁；视线落点变成光环，捏合就是点击、拖拽就是滑动，还能同时看 UI 树、logcat 和应用清单，一键禁广告、侧载 Kodi/HA、抓崩溃。
- **目标用户**：智能家居发烧友、安卓/电视盒子折腾党、硬核极客与安全研究员、给父母修电视的子女、B 站科技区 UP 主、PICO 开发者大赛评委与应用商店编辑。

**核心体验流程（眼手交互）**

1. **发现**：戴上头显走进客厅，GhostHand 经 mDNS `_adb-tls-connect._tcp` 与 `adb mdns services` 列出局域网内安卓 TV/盒子/投影/旧手机；未配对设备用 Android 11 无线调试配对码流程，USB-C OTG 直连无网设备。设备以小卡片锚在真实电视/盒子旁，卡片显示型号、Android 版本、IP 与 ADB 状态。
2. **挂屏**：凝视真实电视屏幕四角（或用 dToF + WorldAnchor 拟合的屏幕四边形），捏合确认「把这块屏挂到机身旁」；一个与真实屏幕等比的空间四边形窗口在电视侧边展开，H.264/H.265 画面经 Media3/HardwareBuffer 低延迟渲染，窗口可抓取、缩放、贴锚。
3. **凝视操控**：Gaze/Pinch Ray 与屏面求交，交点按视频真实分辨率归一化；凝视处出现跟随的光环，**捏合=tap、捏起拖动=swipe、长按 1.5s=Hold-to-Breach 确认写操作**；手柄/手势均可，键盘输入走 HoloVoice 离线 ASR（「搜 流浪地球」→ `adb shell input text`）或空间键盘。
4. **全息诊断层**：在屏幕窗周围展开三层可开关的全息面板——`uiautomator dump`/Accessibility 树生成的凝视热区（可点控件高亮）、`logcat` 实时流（崩溃行红色脉冲）、`pm list packages`/`dumpsys` 应用与服务清单。
5. **修复闭环**：在应用清单里凝视广告组件 → 捏合选中 → Hold-to-Breach 后执行 `pm disable-user --user 0 <pkg>`；或把 GazeDrop/本地 APK 拖入屏窗触发 `pm install`（含 split APK 与 16KB ELF 预检）；可设置第三方 Launcher、重启、抓 bugreport。
6. **回验与审计**：每条写命令执行后自动 `screencap` 截图 + 重新 dump UI 树，空间回执卡显示「广告组件已禁用 / 桌面已切换」；全部命令进审计日志，MCP 暴露 `tv.diagnose` / `tv.fix` 给 Persona/Buffin 等 Agent 看屏操作后截图校验。

**技术方案**

- **连接层**：复用 `pico-space-pro-kit/internal/adb`（已封装 mDNS services、connect、shell、input、push、install）与四层无线桥；头显或 Mac 桥运行静态 arm64 `adb`；Android 11 配对走 `adb pair <ip>:<port>` + 配对码；远程经 `spacepro-sshd` `ssh -R` 或 Tailscale。
- **视频层**：v1 直接用 `adb exec-out screencap` 轮询或 `scrcpy` 视频流（复用 `internal/cast` 的 scrcpy 参数构造与 `--no-audio` 守卫），`scrcpy-server` 推 H.264/H.265，PICO 端 Media3 `MediaCodec` + `HardwareBuffer` 渲染到 Spatial Compose 的 Surface/Texture；v1 注入用 `adb shell input tap/swipe/keyevent/text` 保证零依赖可用，v2 切 scrcpy control socket 降延迟。
- **几何映射**：OpenXR dToF/Scene Mesh 取电视平面，两点/四点标定屏幕四边形；射线-四边形求交 + 分辨率归一化；窗口与真实屏共享 WorldAnchor，重启恢复。
- **语义层**：`uiautomator dump` XML 解析控件 bounds/text/resource-id → 生成凝视热区与「控件名」标签；`logcat -v time`、`dumpsys window/activity`、`pm list packages -f` 经 Go 桥流式转发；端侧 LiteRT OCR（PP-OCR 类）兜底无 Accessibility 的 SurfaceView/视频画面。
- **语音**：复用 HoloVoice 的 sherpa-onnx 离线 ASR 通道，识别结果经 `input text` 注入搜索框。
- **安全与 Agent**：Go 桥实现命令白名单（只读命令默认放行；`pm disable-user`/`pm install`/`settings put`/`reboot` 等写命令需 Tier-3 `confirm_token` + 1.5s hold）、YAML allowlist 目标设备、JSONL 审计（时间、目标、命令、操作者、回验截图哈希）；MCP 工具 `spacepro_tv_diagnose`（聚合发现/截图/UI 树/logcat）与 `spacepro_tv_fix`（白名单修复剧本）。

**MVP 范围（1–3 天）**

- Day 1：Go 桥新增 `internal/tv`（或 `ghosthand`）包：mDNS/5555 发现列表 + 对一台安卓 TV/盒子的 `screencap` 轮询或 scrcpy 拉流 + `input tap/swipe` 注入；PICO Spatial Compose 单屏窗 + 射线-平面映射 + 凝视光环与捏合点击。
- Day 2：UI 树热区叠加 + logcat/应用清单两个诊断面板 + Hold-to-Breach 写操作（先做 `pm disable-user` 与 `reboot` 两个剧本）+ 执行后截图回验卡。
- Day 3：MCP `tv.diagnose/tv.fix` 两个工具 + 审计日志 + 录制 60 秒演示脚本（看向电视→光环点击→禁广告→截图回验），跑通 30 分钟无崩溃。

**惊艳点**：把「任意安卓大屏的真实桌面」变成机身旁可凝视操控的空间窗口，再叠加 UI 树/logcat/应用清单的全息诊断层——「看一眼、捏一下，广告没了」是人人秒懂的演示；与现有 spacepro ADB/scrcpy/MCP 栈重合度全案最高，短视频可信度极强。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| scrcpy 延迟/兼容性（部分 TV 阉割 MediaCodec、scrcpy-server 版本不匹配） | v1 用 `input` + screencap 保证凝视点按可用；scrcpy 作为增强；桥端自动协商 H.264 并降级 MJPEG |
| 射线映射在曲面/超宽屏/透视畸变下偏移 | 四点标定 + 每设备保存校准；热区以 UI 树 bounds 为准做吸附，容忍 ±20px |
| 商店把 ADB 控制/禁广告判定为恶意工具 | PICO 商店版只做「本机已授权设备 + 只读诊断 + 用户逐次确认」；完整能力以开源 CLI/侧载 APK 分发，README 明确授权与审计 |
| 误操作影响家人电视 | 写命令白名单 + Hold-to-Breach + 执行前快照 + 一键撤销（`pm enable`）；默认目标仅 allowlist |
| 无线 ADB 与 kit 四层桥端口冲突 | 严格复用 `127.0.0.1:15555` 无线通道，不在 USB 串口上绑 reverse（遵循 SKILL 铁律） |

**挂靠项目 / 新仓库名建议**：桥接与 MCP 能力直接并入 **`pico-space-pro-kit`**（新增 `internal/tv` 与 `spacepro tv ...` 命令组、`spacepro_tv_*` MCP 工具）；PICO 空间端做成与 NetSight/HoloVoice/GazeDrop 同构的伴侣 App，新仓建议 **`ghosthand-xr`**（`Boulea7/ghosthand-xr`，端口建议 `:9501`，mDNS `_ghosthand._tcp`），复用 kit 的隧道/profile 体系（`offline tunnel --profile ghosthand`）。

---

### Top 2 · 瞳阵 LensWard：摄像头视锥地图、针孔对账与一键隐私结界

**编号 c6 ｜ 总分 25.9/30（wow 9.8 · feasible 7.0 · value 9.1）**

- **一句话卖点**：全屋摄像头的真实视线变成钉在机身上的半透明光锥，正扫进卧室床面的锥区红色报警；头显相机加红外反光扫描还能找出不在网络清单里的针孔镜头，一句「隐私模式」让所有镜头转开、遮蔽、断流并回读验证全黑。
- **目标用户**：租房/酒店住客、给父母家部署摄像头的子女、主播/虚拟主播（开播前结界）、智能家居发烧友、安全研究员、注重隐私的大众用户；跨科技圈与大众平台的传播人群。

**核心体验流程（眼手交互）**

1. **建账与标定**：首次进入房间，LensWard 引导用户凝视每台摄像头本体并确认，结合 dToF 地面、Spatial Mesh 与 ArUco 标记（或 ONVIF `GetProfiles` 返回的 FOV/安装参数）求相机位姿与视锥；台账按「物理锚点 ↔ ONVIF/HA/miIO 设备 ↔ 流快照」三重对账，未知镜头红色脉冲。
2. **视锥显形**：每路摄像头渲染与深度网格求交的半透明视锥、覆盖热力与盲区；床、浴室、更衣区被标记为「隐私体积」，任何视锥与隐私体积相交即红色脉冲 + 空间告警音（HoloVoice 空间 cue）。
3. **异常核查**：凝视某路摄像头可看实时流小窗与参数卡；引导用户在镜头前挥手，App 将 VST 透视帧与实时流时间对齐，识别循环录像/机位被挪；可选 USB-C 850/940nm 补光灯或 UVC IR 相机做 retroreflection 猫眼检测，ETAF 近焦识别针孔外形；VST 帧经 SpatialML/LiteRT 跑镜头外形、镜片反光与型号 OCR。
4. **目光云台**：凝视视频窗的 UV 坐标映射 ONVIF PTZ 速度，视线移动即控制云台转向（带死区与限速）。
5. **一键结界**：说出/凝视「隐私模式」→ 对所有在册摄像头执行隐私动作适配器：ONVIF `SetVideoSourceMode`/PTZ 转开、Home Assistant camera privacy/`camera.turn_off`、miIO 镜头快门、ADB 权限撤销或路由器 ACL 断流；Hold-to-Breach 后逐路抓帧回验，画面全黑/转向到位才显示绿色「结界完成」。
6. **报告与投递**：生成审计报告（视锥图、台账、结界前后截图），经 GazeDrop 投给手机/Mac 或另一台 PICO；支持「开播前一键结界」预设。

**技术方案**

- **几何**：OpenXR `XR_FB_scene`/Spatial Mesh + dToF 深度；视锥 = 位姿 + 水平/垂直 FOV（ONVIF Profile S `VideoSourceConfiguration` 或标定值），与 Mesh/隐私体积做三角形求交；Spatial Compose 自定义 shader 画半透明锥与热力。
- **设备台账与控制**：扩展 `netsight-mr` 现有 `onvif.go`（GetProfiles/StreamUri/PTZ）、`homeassistant.go`（camera entity、服务调用、WS 状态）、`miio.go`（摄像头快门/状态）适配器；新增 `lensward` 模块存 anchor↔camera 绑定与隐私体积（复用 `~/.config/netsight-bridge` 的 0600 state 与 anchors API 模式）。
- **视觉模型**：VST 帧经 SpatialML securemr/readback 或 LiteRT `.tflite` 跑镜头检测/反光分类/铭牌 OCR（PP-OCR 移动端）；红外 retroreflection 用 UVC IR 帧 + OpenCV 亮斑检测（`findContours`/圆形度）；时间对齐用 NTP/PTS 与挥手事件互相关。
- **执行与安全**：所有隐私动作走 NetSight actions 框架（allowlist + `confirm_token` 1500ms + 审计）；路由器 ACL 经 OpenWrt/UniFi 适配器（后续）；回验用 `snapshot.jpg`/RTSP 抓帧做亮度与画面差异校验。
- **报告**：Go 桥生成 Markdown/PDF 审计报告 + 空间截图；`gazedrop://beam` 投递。

**MVP 范围（1–3 天）**

- Day 1：NetSight 侧加 lensward 台账（anchor、位姿、FOV、隐私体积 CRUD）+ PICO 端视锥渲染与 Mesh 求交，用 1–2 路已知 ONVIF/HA 摄像头手动标定，做出「光锥扫进床面变红」切片。
- Day 2：隐私动作适配器（ONVIF 转开/HA camera off/miIO 快门任选已有的一路）+ Hold-to-Breach + 抓帧回验全黑卡 + 一键结界编排。
- Day 3：凝视视频窗 + 目光 PTZ（ONVIF ContinuousMove）+ 审计报告导出/GazeDrop 投递；红外针孔扫描只做「UVC/补光灯 + 亮斑检测」的实验开关，不进主流程承诺。

**惊艳点**：摄像头视锥扫向床面即红警的画面是全案最强传播帧之一（wow 9.8）；红外反光揪出清单外针孔、一句隐私模式让全屋镜头转开遮蔽并回读全黑，精准命中偷拍焦虑，天然适合短视频与安全社区。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 视锥几何不准（FOV/位姿误差导致误报/漏报） | 标定流程引导 + 视锥带误差膨胀带；红色报警分级（「可能覆盖」vs「确认相交」） |
| 针孔红外检测依赖额外硬件且误报高 | 明确列为实验模式；核心价值不依赖它；UVC IR 相机/补光灯作为可选配件文档化 |
| 扫描/检测他人摄像头涉及法律与隐私 | 仅对用户自有/已授权空间；报告含授权声明；不做主动入侵，只做物理视觉与自有台账对账 |
| 厂商隐私 API 碎片化（miIO 快门、HA 集成差异） | 适配器模式 + 每设备能力探测；无快门的设备用「转开 + 断流 + 物理遮挡提醒」组合 |
| 商店对「反监控/针孔检测」敏感 | 定位为家庭隐私管理与自有设备审计；不提供任何绕过他人设备的能力 |

**挂靠项目 / 新仓库名建议**：几何/台账/动作链路扩展 **`netsight-mr`**（新增 `bridge/internal/lensward` 与 `/api/v1/lensward/*`）；PICO 空间端新仓 **`lensward-xr`**（Spatial Compose，端口 `:9502`）；红外检测模型与报告可独立为 `lensward-scan` 工具包。

---

### Top 3 · Breach Home / HomeBreach：授权 IoT 红队空间攻击链、Breach Protocol 与班级攻防沙盘

**编号 c21 ｜ 总分 25.7/30（wow 9.5 · feasible 8.0 · value 8.2）**

- **一句话卖点**：扫描后客厅变成红色 ctOS 地图：免密摄像头、开放 ADB、UPnP 映射和弱 HA Token 被连成从摄像头到门锁的真实攻击链；玩一局 2077 码表即可授权复现漏洞，随后一键加固并重扫，红点逐个变绿；课堂里则是全班组队的 IoT 攻防战情室。
- **目标用户**：硬核极客/安全研究员、开源维护者、独立游戏开发者、老师/教育工作者（网络安全课程）、影视发烧友、主播；黑客文化受众与大赛评委。

**核心体验流程（眼手交互）**

1. **扫描成图**：启动授权巡检，NetSight 五引擎 + 12 协议适配器只读采集；客厅锚点舞台上设备按真实位置亮起，Kiroshi/ctOS 风格 shader 让数据包沿设备锚点间的链路跳跃。
2. **攻击链生长**：Go redteam 模块把发现组合成有向攻击路径（如「RTSP 无认证摄像头 → 同网段 ADB 5555 → UPnP 端口映射 → HA Long-Lived Token → 门锁 entity」），每个节点附 CVSS、证据（响应片段/端口 banner，脱敏）与置信度；选中节点展开证据卡。
3. **Breach Protocol 小游戏**：选中一条链进入复刻《赛博朋克 2077》Breach Protocol 的眼动/手柄码表小游戏（矩阵码序列 + 12-RAM 计时）；通关后仅对 allowlist 靶标执行**演示性利用**（如读取无认证 RTSP 的快照、证明 ADB 可连），不做破坏性操作。
4. **修复剧本**：每个漏洞挂修复剧本，经 `spacepro` MCP/Persona 半自动执行：OpenWrt/UniFi VLAN 分段、关闭 ADB/UPnP/WAN 管理面、吊销重建 HA Token、轮换密码、固件更新；凭据类步骤引导用户在官方界面完成，Agent 不接触明文密码。
5. **重扫闭环**：每步修复后自动重扫对应检查项，链路上红点逐个变绿、攻击路径断裂消散；生成加固评分与报告，GazeDrop 投递。
6. **教育沙盘（独立服务）**：cyber-range 编排服务提供关卡/队伍/flag/评分/审计与隔离 VLAN；老师视角俯瞰全班攻击图，学生在各自 PICO/浏览器中组队闯关，GazeDrop 下发提示。

**技术方案**

- **只读检查项**：扩展 NetSight 适配器与 discovery：RTSP/ONVIF 无认证与默认凭据探测（仅尝试公开默认/空口令的授权靶标）、Telnet/HTTP 管理面、ADB 5555 未授权（`adb connect` 后 `get-state`）、UPnP/NAT-PMP 映射枚举、WAN 管理面暴露、HA Long-Lived Token 有效性（经 HA API 只读验证）、miIO/Matter 状态暴露、固件 CVE（本地漏洞库 + 可选 Agent 查询，附 CVE/CVSS）。
- **攻击图**：Go 图结构（节点=设备/服务/凭据，边=可达/信任/利用），规则引擎生成路径；空间端用 Spatial Compose + 自定义 shader 渲染链路与数据包动画（复用 NetSight 现有 Kiroshi 着色器与锚点舞台）。
- **小游戏**：码表矩阵是自包含 Spatial Compose 小游戏（团队已有多款空间游戏与 `neon-coaster-xr` 的交互/计时经验），眼动凝视选码 + Pinch 确认 + 手柄备选。
- **利用与修复**：利用动作复用 NetSight actions 的 `confirm_token`/allowlist/审计；修复剧本调用 `spacepro` CLI/MCP（网络配置走 Mac 桥/路由器 API），密码轮换走官方 UI 引导；重扫复用 discovery scan API。
- **教育版**：独立 Go 服务（`homebreach-range`）+ 隔离 VLAN/容器靶场（如 docker 化的 HA、模拟 ONVIF/ADB 设备），REST/WS + 队伍/flag/评分；PICO 端为观战/作战客户端。

**MVP 范围（1–3 天）**

- Day 1：redteam 只读检查器 4–6 项（RTSP 无认证、ADB 5555、UPnP、HA Token、HTTP 管理面、miIO 状态）+ 攻击图 JSON 与空间 ctOS 地图（设备锚点 + 链路动画）。
- Day 2：Breach Protocol 码表小游戏切片（单关、凝视/Pinch）+ 通关后对本机 allowlist 靶标的一个演示利用（RTSP 快照或 ADB 状态）+ 证据卡。
- Day 3：2–3 个修复剧本（关 UPnP/ADB、重扫验证）+ 评分与报告；教育 cyber-range 只写架构说明与一个静态全班俯视图原型，不进 MVP 代码承诺。

**惊艳点**：扫描后真实客厅变成红色 ctOS 攻击链、码表小游戏授权复现、一键加固后红点变绿——黑客叙事与「攻防闭环」兼具记忆点和教育价值；直接放大 NetSight 扫描器与 Kiroshi shader，开源后易获 star 与安全社区二次创作。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 商店/平台把攻击工具判为恶意 | 产品定位「授权自检 + 教育」；利用仅对 allowlist/隔离靶场；PICO 商店版去掉利用执行，只保留巡检图谱与小游戏；完整工具开源 + 侧载 |
| 对真实设备的探测被视为未授权扫描 | 首次启动强制授权范围确认（仅本机 LAN/指定靶标）；速率限制；所有探测只读、低频；文档与 README 写明合法使用 |
| 默认凭据尝试可能触发账户锁定/日志告警 | 仅检查空口令与极少数公开默认组合，单次尝试；提供靶场模式 |
| 修复剧本改动网络可能断网 | 网络变更遵循用户全局规则：先备份配置、最小修改、可回滚；不在正在使用的远程通道上改路由；每步重扫 |
| 教育版工程量大 | 3 天版只做单机巡检 + 小游戏；cyber-range 作为独立仓库与后续里程碑 |

**挂靠项目 / 新仓库名建议**：巡检/图谱/修复扩展 **`netsight-mr`**（`bridge/internal/redteam`）；空间端与游戏新仓 **`homebreach-xr`**；课堂编排服务新仓 **`homebreach-range`**（可独立于 PICO，Web 控制台 + PICO 观战端）。

---

### Top 4 · EyeCut 空间直播台：眼神导播、MR 借景演播室与弹幕指令防火墙

**编号 c25 ｜ 总分 24.9/30（wow 9.6 · feasible 8.0 · value 7.3）**

- **一句话卖点**：直播时看一眼门口摄像头，画面 0.2 秒切到门口；真实客厅经深度遮挡变成 VTuber 的赛博布景，皮套与真实灯、电视、家具同框，4K 合成画面直推 OBS；弹幕刷「开灯」时设备上方浮出观众指令包，你凝视审批、捏合放行，几万人一起参与你的家。
- **目标用户**：主播/虚拟主播（核心 3 类 persona 重合）、直播技术爱好者、智能家居发烧友、B 站/抖音内容创作者；赛事的社媒传播奖受众。

**核心体验流程（眼手交互）**

1. **源就位**：EyeCut 后端经 NetSight 十二协议适配器接入摄像头（RTSP/ONVIF）、电视/投屏、Mac 虚拟屏、官坞 HDMI/MS2130 UVC 源；每个源窗口用锚点钉在真实设备旁，显示实时缩略与延迟。
2. **眼神导播**：导播台以空间阵列排列 Program/Preview 源；**凝视某源 0.3s（或语音「切门口摄像头」经 HoloVoice 离线 ASR）即把该源送上 Program**；Pinch 拖拽调整画中画布局，转场（硬切/淡入/滑动）与时长在空间面板选择。
3. **MR 借景合成**：彩色 VST + 深度/Spatial Mesh 做实时遮挡与平面锚定，Unity/Spatial SDK 合成 VTuber 角色（接 VMC/OSC 动捕）；HA/米家/Matter 状态双向同步真实灯效与虚拟场景光照；RTSP/Cast 画面成为虚拟纹理；GazeDrop 投放素材/贴片。
4. **推流**：PICO 原生 4K HTTP-FLV（复用 kit `cast flv-start` `:3342`）进 Mac 上的 OBS；Go 桥用 OBS WebSocket v5 管理 Program/Preview、场景、转场与录制；`spacepro cast obs-doctor` 做链路诊断。
5. **弹幕指令防火墙**：接入 B 站/抖音弹幕与投票，本地 Agent/端侧小模型把自然语言解析为设备意图（「开灯」→ `light.turn_on` 客厅灯）；目标锚点上方生成带昵称的全息入侵包，**凝视高亮 + Pinch 批准/拒绝**；复用分级预算、关键词白名单、速率限制、1.5s Hold-to-Breach 与急停；执行结果回推弹幕并在设备旁显示空间回执。
6. **复盘**：录制导播操作与弹幕审批日志，导出高光片段；GazeDrop 投递素材包。

**技术方案**

- **导播**：Go 桥新增 OBS WebSocket 客户端（`github.com/.../obs-websocket` 协议 v5，`GetProgramScene`/`SetCurrentProgramScene`/`TriggerStudioModeTransition`/`StartRecord`）；源管理复用 NetSight stream 包（MJPEG/WHEP/RTSP）与 kit FLV；PICO 端 Spatial Compose 导播 UI + 凝视 dwell 切换 + 射线拖拽。
- **语音口令**：复用 HoloVoice ASR WS（`:9488`）与自定义口令热词（「切到门口」「上字幕」），端侧 VAD 门控。
- **MR 借景**：Unity + PICO Spatial SDK（或 Spatial Compose + 原生渲染互通）；Depth/Mesh 遮挡用 PICO MR 深度 API；VTuber 接 VMC 协议（OSC/UDP，如 VSeeFace/Warudo 输出）；灯光同步走 HA WS + miIO/Matter；虚拟纹理采样 RTSP。
- **弹幕**：B 站直播弹幕 WebSocket（公开弹幕协议，匿名只读接入）；指令解析用端侧小模型（LiteRT 意图分类）或 Mac 桥本地 LLM（llama.cpp/Ollama）+ 规则兜底；审批与限流复用 NetSight actions 安全框架。
- **推流链路**：头显 4K FLV → Mac OBS（`--flv-url` 既有中继模式）→ OBS 推 B 站/抖音；EyeCut 桥同时是 OBS 控制端。

**MVP 范围（1–3 天）**

- Day 1：OBS WebSocket 桥 + Spatial 导播台（4 个源窗：2 路 NetSight RTSP、1 路 FLV/UVC、1 个静态素材），凝视 dwell 切 Program + 转场 + 录制控制。
- Day 2：HoloVoice 语音切镜口令 + 源窗锚定真实设备 + OBS 状态回显（Program/Preview 同步）。
- Day 3：B 站弹幕接入 + 「开灯/关灯」单意图指令包 + 凝视审批/Hold-to-Breach + 执行回执弹幕；MR 借景 VTuber 合成只做一个深度遮挡的虚拟角色贴片 demo，VMC/抖音弹幕后置。

**惊艳点**：眼神 0.2 秒切镜、真实客厅经深度遮挡变成 VTuber 赛博布景并直推 OBS、弹幕指令包锚到真实设备由主播凝视审批——本身就是直播传播闭环，「几万人一起参与你的家」的互动梗极具引爆力。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 三个子系统（导播/借景/弹幕控家）都重，3 天摊薄 | MVP 只做导播 + 单意图弹幕审批；借景与 VMC 列为 v2；文档给出分期 |
| 弹幕指令误判/恶意刷屏 | 关键词白名单 + 意图置信度阈值 + 每用户/全局速率 + 分级预算（每分钟最多 N 条写操作）+ 主播凝视审批 + 物理急停 |
| 直播平台对弹幕自动化/推流工具的条款 | 只读弹幕 + 人工审批执行；不做自动回复刷屏；OBS 推流走官方标准 RTMP |
| PICO 与主播人群重叠小、弹幕控家偏噱头 | 核心价值锚定「眼神导播 + OBS 控制」这一真实直播工作流；弹幕互动是传播钩子而非日常依赖 |
| 4K 合成与推流的头显热/延迟 | 复用已验证 4K HTTP-FLV `:3342` 与 `obs-doctor`；合成在 Mac OBS 侧完成，头显只做导播 UI 与源预览 |

**挂靠项目 / 新仓库名建议**：新仓 **`eyecut-xr`**（PICO 导播 App + Go `eyecut-bridge`，端口 `:9503`）；OBS 控制与 FLV 诊断复用 `pico-space-pro-kit` 的 cast 包；源/协议复用 `netsight-mr`；语音复用 `holovoice-xr`；素材投递复用 `gazedrop-xr`。

---

### Top 5 · FlickDeck 甩屏交换台：统一 Mac 虚拟屏、HDMI 信源、电视路由与一眼校色

**编号 c9 ｜ 总分 24.8/30（wow 8.6 · feasible 8.0 · value 8.2）**

- **一句话卖点**：Mac 三块虚拟屏、拓展坞 HDMI 里的 PS5/Switch、MS2130 采集的 DVR 和家里 LG/三星/安卓电视被统一成可抓取的空间屏幕总线；捏起窗口一甩就落到物理电视，把 HDMI 信号剥成私人巨幕，还能离线翻译字幕、圈出报错并给屏幕测色准。
- **目标用户**：影视发烧友、主机玩家（PS5/Switch）、大厂产品经理（多屏办公）、给父母处理电视信号的子女、独立开发者；硬件区与数码区受众。

**核心体验流程（眼手交互）**

1. **源汇聚**：FlickDeck 把四类源统一为空间屏幕卡片/窗口：PICO Connect 的最多 3 块 4K90 Mac/Windows 虚拟屏、官坞 DP/HDMI/USB-C 视频输入（已验证 4K30）、MS2130 UVC 采集（DVR/机顶盒/老设备）、NetSight 已接入的 webOS/Tizen/CastV2/AirPlay/ADB 电视。
2. **空间排布**：所有屏幕窗以 dToF/锚点定位悬浮在房间中，凝视锁定后捏起，窗口带惯性跟随射线；松手时按落点与朝向吸附到「目标屏幕槽」（真实电视四边形、墙面巨幕位、头显私人巨幕）。
3. **甩屏路由**：把窗口甩向真实电视 → `netdeck-bridge` 经对应适配器路由：webOS/Tizen 走其本地 API 拉起/投屏，CastV2/AirPlay 走投屏协议，ADB 电视走 amstart/scrcpy；HDMI 源经 HDMI 分配器同源分路或私有剥屏（采集卡进头显、原信号同时进电视）。
4. **私人巨幕**：HDMI/UVC 源在头显内渲染为超大曲面屏（Media3/TextureView 低延迟），PS5/Switch 经官坞直入或 MS2130 采集，配合手柄/Chiaki/Moonlight 生态。
5. **一眼增强**：UVC/HDMI 帧接 PP-OCR + 离线 HY-MT 翻译生成双语字幕；YOLO/规则检测报错弹窗并在画面上圈出、联动搜索解法；校色模式依次显示灰阶/色卡/棋盘，Camera2 锁曝光后 OpenCV 算 ΔE2000、均匀性、坏点、残影与伽马，dToF 量尺寸/视距，经 ddcutil/m1ddc 或电视 API/ADB 回写参数并建立烧屏趋势档案。
6. **交接**：`gazedrop://` 把某个屏幕会话/源配置交接给另一台 PICO 或 Mac。

**技术方案**

- **源采集**：PICO Connect 虚拟屏为官方链路（文档已有三屏现场报告 `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`）；官坞 HDMI-in 走 PICO USB-C 视频输入能力；MS2130 走 Android UVC（`USB_VIDEO_CLASS` 内核已验证）+ Media3/UVCCamera；Mac 侧 AVFoundation 采集 → FLV/MJPEG 中继（netdeck 既有 `--capture-input`/`--flv-url`）。
- **路由**：复用 `netsight-mr` 的 `webos.go`/`tizen.go`/`chromecast.go`/`airplay.go` 与 `internal/stream`；新增「屏幕总线」编排层：源 ID ↔ 渲染窗 ↔ 目标设备的路由表与甩动手势状态机（Spatial Compose 拖拽 + 惯性 + 落点射线求交）。
- **OCR/翻译/校色**：PP-OCRncnn/TFLite 端侧或 Mac 桥跑 OCR；HY-MT1.5-1.8B 离线翻译（HoloVoice 已验证部署路径）；校色用 OpenCV（ΔE2000、均匀性矩阵、棋盘角点）+ Camera2 `CONTROL_AE_MODE_OFF`/锁曝光；回写用 `ddcutil`（Mac/Linux 经桥）、`m1ddc`（Mac）、webOS/Tizen API 或 ADB `settings`。
- **测量**：dToF/Depth 给屏幕四角距离与尺寸，换算视距/PPD。

**MVP 范围（1–3 天）**

- Day 1：屏幕总线 UI——至少 3 个源（1 个 Mac FLV 虚拟屏、1 个 MS2130/UVC 或 RTSP、1 个 webOS/ADB 电视）渲染为可抓取空间窗，捏起惯性 + 落点吸附。
- Day 2：甩屏路由到一台真实电视（先做 CastV2 或 ADB amstart 一条链路）+ 路由状态回执；HDMI/UVC 私人巨幕模式（全屏曲面 + 低延迟）。
- Day 3：OCR 双语字幕叠加（PP-OCR + HY-MT 或先接 HoloVoice 翻译通道）或校色切片二选一（建议校色：灰阶 + ΔE 报告卡更差异化）；GazeDrop 交接源配置。

**惊艳点**：三类已真机验证的源被统一成可抓取甩动的「空间屏幕总线」，「捏起窗口一甩落到物理电视」与 PS5/Switch 私人巨幕演示极强，硬件区可信度高。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 功能包过满（聚合/路由/翻译/校色五个支线）稀释爆点 | MVP 聚焦「屏幕总线 + 甩屏路由」；翻译与校色作为独立模式开关，赛后再深化 |
| 与官方 PICO Connect 虚拟屏功能部分重叠 | 差异化在「跨源统一 + 甩向任意电视 + HDMI/UVC 聚合」，不重复做 Mac 串流本身 |
| HDMI-in 延迟/兼容性因 dock/采集卡而异 | 以已验证官坞 4K30 与 MS2130 为基线；提供延迟读数与降级（MJPEG/降分辨率） |
| 校色回写参数有误伤显示风险 | 校色只生成建议值与报告；回写需 Hold-to-Breach + 可恢复预设；先支持 ddcutil 读、写默认关闭 |
| AirPlay/Cast 路由的协议兼容与鉴权 | 复用 NetSight 已实现适配器；不做 DRM 内容捕获（HDCP 信号不入采集） |

**挂靠项目 / 新仓库名建议**：路由与采集编排挂靠 **`netsight-mr`**（netdeck-bridge 新增 `screenbus` 路由表）与 **`pico-space-pro-kit`** cast 包；PICO 端新仓 **`flickdeck-xr`**（`:9504`）；校色模块可独立为 `screen-calibrator` 小工具。

---

### Top 6 · EarHouse / SoundSight：听见设备的声音并把声源钉在真实坐标

**编号 c16 ｜ 总分 24.8/30（wow 9.3 · feasible 7.0 · value 8.5）**

- **一句话卖点**：烟感低电的「嘀——」、洗衣机完成蜂鸣、水壶沸腾、玻璃破碎和异常水流不再只靠耳朵；头显用离线声音模型识别事件，阵列波束 + 头部位姿 + HA 事件把声纹球钉到具体设备，在声源下方浮出大字标签并联动摄像头、阀门或子女通知。
- **目标用户**：听障人士与老人家庭（无障碍）、给父母买设备的子女、智能家居发烧友、硬核极客、开源维护者、应用商店编辑；安全/无障碍情感传播人群。

**核心体验流程（眼手交互）**

1. **聆听建图**：戴上头显在屋内走动，EarHouse 复用 HoloVoice 的前台麦克风守护与 16kHz PCM 采集；端侧 TinyAudioNet/YAMNet（LiteRT/ORT）持续分类声音事件，每个事件带时间戳与置信度。
2. **声源定位**：多通道 TDOA/波束形成给方位仰角（v1 可先用头显双麦/多麦通道 + 头部转动），融合 6DoF 位姿把方向射线变换进世界坐标并与 dToF Mesh 求交；周期声音（烟感 chirp、压缩机）三角化收敛到固定点。
3. **权威校验**：HA/米家确定性事件（门铃、烟感报警、水浸、插座功率归零/骤变、洗衣机状态）作为权威位置与双路校验；事件命中时在对应设备锚点生成脉动声纹球/频谱环与空间字幕。
4. **凝视详情**：凝视声纹球展开事件卡（类型、置信度、首次/最近时间、音频波形/频谱、关联设备）；视野外事件给克制的边缘箭头提示。
5. **声音日记与基线**：事件写入本地声音日记；支持「固定路线声学基线巡检」（沿路线录制正常声场，偏离即报）与声源标定（凝视某设备说「这是洗衣机」）。
6. **联动处置**：烟感/燃气/水浸事件 → 联动摄像头自动弹出（NetSight）、关阀（HA/智能阀门）、录像与通知（GazeDrop/HA notify 到子女手机）；听障场景把字幕推到旧平板/电视常驻（复用 HoloVoice 字幕 WS）。

**技术方案**

- **音频栈**：直接复用 `holovoice-xr` 已真机验证的 `HoloVoiceAudioService`（FGS Mic、Oboe/AudioRecord、`UNPROCESSED` 16kHz PCM16、麦克风守护对抗系统抢占）、VAD 与 sherpa-onnx 运行时；新增 `sound-event` 引擎模块。
- **事件模型**：YAMNet（TensorFlow Hub 预训练，521 类含 alarm/siren/glass break/water/door bell 等）转 LiteRT/TFLite 或 ONNX Runtime 跑 NPU/CPU；或用自训 Int8 TinyAudioNet（针对中文家庭 12 类：门铃、烟感 chirp、继电器咔哒、压缩机、PTZ 电机、洗衣机/微波炉提示音、沸腾、玻璃碎、水流、咳嗽、猫叫）；模型经 `scripts/push-offline-models.sh` 同路径推送。
- **定位**：多通道 PCM → GCC-PHAT TDOA → 方位/仰角；与 `StagePoseHistory`（HoloVoice 已有 One-Euro 3D + 死区）的 6DoF 融合；射线-Mesh 求交；多帧三角化 + 置信度收敛。v1 降级方案：单通道分类 + HA 事件锚定设备坐标。
- **联动**：HA WS/REST（自动化触发、`notify`、阀门 switch）、miIO 状态、NetSight 摄像头弹窗与录制；字幕分发复用 HoloVoice `:9488` WS 到平板/电视 Web 页。
- **隐私**：全部音频端侧处理，不上传；声音日记本地 SQLite（与 HoloVoice vault 同策略）。

**MVP 范围（1–3 天）**

- Day 1：在 HoloVoice 引擎旁加 YAMNet/TinyAudioNet 分类循环（CPU/NPU 延迟实测），输出 12 类事件；Spatial Compose 声纹球 + 空间字幕（单麦，位置先用 HA 事件/手动锚点）。
- Day 2：接 HA/米家事件做权威锚定（门铃/烟感/洗衣机/插座功率至少 2 路）+ 事件卡与声音日记列表。
- Day 3：6DoF 射线-Mesh 粗定位（头部转动 + 单事件方向，不做完整 TDOA）+ 一个联动剧本（烟感→摄像头弹窗 + 通知）+ 字幕推送到浏览器/旧平板。

**惊艳点**：「看见声音」——烟感低电、洗衣机蜂鸣、玻璃碎、异常水流被离线识别并钉成真实坐标上的脉动球，兼具《看门狗》式奇观与听障/老人安全的情感深度（wow 9.3）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 多通道 TDOA 依赖麦克风阵列通道几何，PICO 录音通道数/同步未知 | v1 不承诺波束定位，用「分类 + HA 事件锚点 + 头部位姿射线」交付；TDOA 作为实验分支先做通道能力探测（`audio-doctor`） |
| YAMNet 对中文家庭特定提示音（烟感 chirp 频率、国产洗衣机旋律）识别率不足 | 自训/蒸馏 Int8 小模型 + 现场标定（用户教一次）；HA 确定性事件兜底 |
| 端侧模型与 ASR 抢 NPU/CPU/内存 | 复用 HoloVoice 内存预算与模型调度；事件模型 Int8 小尺寸，与 ASR 分时或同 ORT 会话 |
| 误报引发恐慌（烟感/玻璃碎） | 多帧确认 + 置信度阈值 + 与 HA 烟感/水浸事件双路校验后才升级告警 |
| 音频隐私敏感 | 全离线、本地存储、可一键关闭；明确不做云端音频 |

**挂靠项目 / 新仓库名建议**：音频引擎与守护**深度复用 `holovoice-xr`**（新增 `engine/soundevent/` 与 `:9488` 的事件 WS 通道）；空间端可作为 HoloVoice 的「空间声音模式」或新仓 **`earhouse-xr`**（`:9505`）；联动走 NetSight/HA 适配器。

---

### Top 7 · 时光回廊 Braindance：多路摄像头与 HA 事件的空间时间机器

**编号 c5 ｜ 总分 24.7/30（wow 9.4 · feasible 7.0 · value 8.3）**

- **一句话卖点**：拖动一条共享时间轴，门口、走廊、客厅的录像在它们真实注视的墙面上同步重演；AI 把同一个快递员跨三镜连成穿过房间的金色轨迹，门磁、功耗和包裹事件在真实坐标荡开涟漪，问一句「下午谁在门口」即可得到摘要。
- **目标用户**：智能家居发烧友、有多个摄像头的家庭/小店、PICO 开发者大赛评委、开源项目维护者、程序员与产品经理、教育/安防场景；电影感与评委共情人群。

**核心体验流程（眼手交互）**

1. **机位登记**：复用 NetSight 的 ONVIF/RTSP/HLS/WHEP 与 HA camera proxy、Frigate/go2rtc/NVR 索引；首次用凝视摄像头本体 + 视野中心 + dToF 地面/ArUco/ONVIF 参数标定每路机位与 FOV；老 DVR 经官坞 HDMI 或 MS2130 UVC 转成虚拟 RTSP。
2. **空间重演**：每路录像在其真实注视的墙面四边形上播放（Media3 硬解 + 持久锚点）；底部一条共享空间时间轴，凝视拖动 scrub，多路同步、书签、倍速；可「走进单路」全屏。
3. **事件涟漪**：HA 门磁/能耗/门锁/包裹事件按时间戳投影到真实坐标，触发涟漪/光柱；时间轴上事件刻度与画面联动。
4. **跨镜轨迹**：端侧 NPU 或 Mac Go 桥跑 YOLO/ReID，检测框反投影到世界坐标并跨机位关联，生成金色轨迹胶囊；轨迹可生长回放。
5. **Agent 叙述**：Persona/Buffin 经 MCP 查询时间线与事件，生成「下午 2:13 快递员在门口停留 40 秒，经走廊到客厅放下包裹」的叙述；语音提问（HoloVoice ASR）。
6. **导出分享**：片段与轨迹胶囊经 GazeDrop 投递，支持导出 SpatialMP4/空间截图与报告。

**技术方案**

- **流与录像**：NetSight `internal/stream`（RTSP/HLS/WHEP/MJPEG）+ HA camera proxy；Frigate HTTP API（事件/片段）、go2rtc、NVR/录像索引；统一 NTP/PTS 时钟对齐。
- **空间 UI**：Spatial Compose 时间轴组件（凝视拖拽 + Pinch）、锚定视频窗（复用 NetSight Media3 空间视频窗与射线求交）；事件层用 shader 涟漪。
- **视觉分析**：YOLO（LiteRT/TFLite 或 Mac 桥 ONNX/ORT）+ ReID（OSNet 类小模型）；检测框 + 相机标定（位姿/FOV）反投影地面平面；跨镜关联用匈牙利匹配 + 轨迹平滑。
- **事件与叙述**：HA history/WS 按时间窗拉取；`spacepro` MCP 暴露 `timeline.query`；Persona/Buffin 会话生成摘要（本地模型优先）。
- **导出**：头显录制（`spacepro xr capture-video`）或 Mac 桥 ffmpeg 合成 SpatialMP4（画面 + 轨迹叠加）。

**MVP 范围（1–3 天）**

- Day 1：2 路 RTSP/HA 摄像头 + 手动标定（凝视 + 输入 FOV/位姿粗调）+ 锚定墙面同步回放 + 共享时间轴 scrub/播放暂停。
- Day 2：HA 事件（门磁/门锁至少 1 类）时间戳投影涟漪 + 事件书签跳转；Frigate 事件片段接入（若有）。
- Day 3：单路 YOLO 检测框叠加（不做跨镜 ReID）+ Agent 摘要一个提示词闭环 + GazeDrop 投递片段；金色跨镜轨迹作为技术演示分支（预置一段标注轨迹）。

**惊艳点**：多路录像在各自真实墙面上同步重演、快递员跨三镜连成金色轨迹、门磁功耗事件荡开涟漪——把监控变成可拖动的空间时间机器，电影感与评委记忆点接近顶级（wow 9.4）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| 机位/FOV 标定与时钟同步工程量大 | v1 手动粗标定 + 单/双路；NTP 对齐 + 以事件时间戳校准；自动标定后置 |
| 跨镜 ReID 精度与反投影误差 | 金色轨迹先做「单镜轨迹 + 人工确认关联」；ReID 仅在有重叠视场的机位启用 |
| 依赖已有摄像头阵列与录像源 | 用公开演示 RTSP/本地 Frigate 容器做演示环境；文档给出无摄像头时的模拟源 |
| 录像隐私（家庭/访客） | 本地处理、授权范围、导出加水印与告知；不接云端分析 |
| 多路硬解功耗/热 | Media3 硬解 + 只渲染可见路数（视锥剔除）+ 降分辨率预览 |

**挂靠项目 / 新仓库名建议**：流/锚点/HA 复用 **`netsight-mr`**；Agent 叙述经 **`pico-space-pro-kit` MCP + Persona/Buffin**；投递用 **`gazedrop-xr`**；空间时间轴端新仓 **`braindance-xr`**（`:9506`）。

---

### Top 8 · 全屋 CT · GeoBind：走一圈自动生成实体绑定的空间孪生

**编号 c1 ｜ 总分 24.3/30（wow 8.3 · feasible 7.0 · value 9.0）**

- **一句话卖点**：戴 PICO 在家走十分钟，深度网格长出 1:1 户型，端侧 NPU 认出空调、插座、摄像头和配电箱；网络扫描与 HA/Matter/miIO 自动把 entity_id 对到真实电器，状态从此长在实物位置，重启后锚点原样恢复。
- **目标用户**：重度 Claude Code/Codex 程序员、大学生/极客、智能家居发烧友、开源生态开发者；作为其余空间家居候选的公共底座，对大赛创新分与生态杠杆价值最高。

**核心体验流程（眼手交互）**

1. **走扫建图**：佩戴头显沿房间行走，OpenXR dToF/Spatial Mesh + WorldTracking 持续重建米制网格与户型；进度环显示覆盖区域，未扫区域提示「走过去看看」。
2. **设备识别**：SpatialML/LiteRT 跑设备检测、铭牌 OCR、LED 状态识别；关键帧可送 Mac VLM 复核；识别结果在网格上生成候选设备标记。
3. **多源对账**：Go 桥复用 NetSight 五引擎发现与 HA Area/Device Registry、Matter、miIO 台账，按「房间区域 + OUI + 型号 + IP + 信号」打分融合，给出 entity↔实物候选。
4. **凝视消歧**：歧义项（如三个同型号插座）在物体旁出候选卡，凝视切换候选、Pinch 确认绑定；可手动拖锚点微调。
5. **注册表持久化**：绑定写入扩展后的 `/api/v1/anchors`（anchor↔entity、房间、校准变换），并回写 HA area/标签；WorldAnchor 持久化保证重启恢复。
6. **状态长在实物上**：HA WS 状态驱动带深度遮挡的实时标签（灯亮/功率/温度/在线）；注册表经 spacepro MCP 暴露给 Persona/Buffin，`gazedrop://beam` 投递设备上下文——它是 GhostHand/LensWard/Braindance/RadioMap/FloorInk 等所有候选的地图底座。

**技术方案**

- **空间**：PICO OpenXR Scene/Mesh + Spatial Anchor（持久化）；Spatial Compose 渲染网格与标签（深度测试遮挡）。
- **识别**：LiteRT `.tflite` 检测模型（自采/公开家居设备数据集微调）+ PP-OCR 铭牌；SpatialML securemr/readback 通路；Mac 桥 VLM（本地 llama.cpp 或用户已授权 API）做关键帧复核。
- **融合**：Go 侧打分器（区域包含、OUI 厂商、型号字符串、IP 同网段、mDNS/SSDP 宣告、HA device registry 的 area/型号）；输出 top-k 与置信度；绑定 API：`POST /api/v1/anchors` 扩展 `bindings: [{source:"ha", entity_id:"light.x", ...}]`。
- **回写**：HA REST `POST /api/config/area_registry`/设备标签（需长期 Token，存 0600）；Matter/miIO 侧写位置标签（若 API 支持）或仅本地映射。
- **MCP**：新增 `spacepro_geo_*`（map.list、bind、resolve、context）供 Agent 查询「我凝视的设备是什么、能做什么」。

**MVP 范围（1–3 天）**

- Day 1：锚点↔entity 绑定注册表（扩展 NetSight anchors API + 持久化）+ Spatial Compose 标签按 HA WS 状态渲染在手动放置的锚点上（先不做自动重建）。
- Day 2：走扫 Mesh 可视化 + 手动/凝视放置设备锚点 + HA Area/设备列表候选卡与凝视消歧绑定。
- Day 3：五引擎发现 + HA/Matter/miIO 台账的打分融合（先做 OUI+型号+房间三因子）+ MCP `geo.resolve`/`geo.context` + GazeDrop 投递。端侧自动检测只接一个现成模型（如 COCO 类「tv/laptop」或自训插座/空调）做演示，不承诺 1:1 全自动孪生。

**惊艳点**：十分钟走出 1:1 户型、设备自动绑定为可恢复空间孪生，技术野心与评委好感强；更关键的是它是全领域的「地图操作系统」，生态杠杆最大。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| dToF 1:1 网格重建质量与端侧识别是硬风险（NetSight 检测器仍是 stub） | v1 定位「手动/锚点粗定位的绑定底座」，自动重建与识别作为增强；底座 API 先稳定 |
| 多源融合绑定错误（同型号设备、HA 命名混乱） | 始终保留凝视消歧人工确认；低置信度不自动绑定；绑定可撤销 |
| 回写 HA area/标签属于写操作 | 走 HA Token + 审计 + 可回滚；默认只写本地注册表，回写需开关 |
| 独立成片的消费者付费面偏窄 | 作为平台底座与大赛「创新/生态」分冲奖；对外演示与其他 Top 点子捆绑 |
| 持久锚点跨重启/跨版本兼容性 | 用 PICO 官方 Spatial Anchor 持久化 + 桥侧 JSON 双写；提供锚点导出/导入 |

**挂靠项目 / 新仓库名建议**：注册表与融合器作为 **`netsight-mr`** 的 `geobind` 子系统（anchors API 升级为通用空间实体注册表）；MCP 暴露进 **`pico-space-pro-kit`**；PICO 走扫端新仓 **`geobind-xr`**（`:9507`）。建议本项作为整个领域的**第一块地基**先行。

---

### Top 9 · 信号显形 RadioMap：全屋 Wi-Fi/BLE/Zigbee/Thread 体积场与 mesh 藤蔓

**编号 c3 ｜ 总分 24.3/30（wow 9.7 · feasible 6.0 · value 8.6）**

- **一句话卖点**：戴头显走一圈，无线电信号变成被墙和家具遮挡的发光热雾，Zigbee/Thread/Matter 路由变成光藤；凝视离线灯泡可沿逐跳链路追到被冰箱截断的中继，拖一个虚拟中继即可预测覆盖，陌生 AirTag 跟随你时拉出红色轨迹。
- **目标用户**：硬核极客/黑客、安全研究员、PICO 系统工程师、程序员、苹果 visionOS 设计师、智能家居发烧友；B 站科技区与安全社区二创人群。

**核心体验流程（眼手交互）**

1. **走采**：PICO 端用 `WifiManager`/`BluetoothLeScanner` 连续采集 SSID/BSSID/RSSI/信道与 iBeacon、Mi Beacon、Find My、Tile 载荷，每个样本绑定 6DoF 与 dToF 坐标；可选 USB-C 接 CC2652/EFR32（Zigbee/Thread 嗅探）或 RTL-SDR 做移动嗅探。
2. **成场**：Go 桥融合 HA ZHA/Zigbee2MQTT 拓扑与 LQI、matter-server/OTBR Thread 邻居表、HA BLE 代理与 miIO 信号，做 IDW/Kriging 插值与 AGSL/自定义体积着色，信号强度变成被 Mesh 遮挡的发光热雾。
3. **藤蔓链路**：mesh 链路画成贝塞尔光带，弱链红色脉冲并显示最后一跳/电池/父路由；凝视任一节点看拓扑卡。
4. **追障**：凝视离线灯泡 → 沿逐跳光藤回溯，在被冰箱/承重墙截断的链路处红色高亮；dToF Mesh 与信号衰减联合解释。
5. **预测与反跟踪**：拖一个虚拟中继到任意位置，实时预测覆盖改善；rogue AP 与同名 SSID 指纹告警；未知 BLE 标签（AirTag 类）做反跟踪相关性分析，若持续跟随用户路径则拉出红色轨迹并提示。
6. **配网与锚定**：Matter QR 配网引导（相机读 QR + 光圈圈出复位孔/状态灯），新节点锚点同步 HA Area；复用 NetSight 配对、allowlist、锚点与 Kiroshi 着色器。

**技术方案**

- **采集**：Android `WifiManager` scan results（注意 Android 16 扫描节流与定位权限）、`BluetoothLeScanner` + `ScanFilter`；USB 串口接 CC2652（Zigbee  sniff 固件/Z-Stack）或 EFR32（OpenThread RCP）经 kit 的 USB/OTG 与 Go serial；RTL-SDR 经 Mac 桥（rtl-sdr + 自定义解调）。
- **融合与插值**：Go 桥收样本流 + Z2M MQTT（`zigbee2mqtt/bridge/...` topology）、ZHA（HA WS）、OTBR/matter-server  API；IDW 网格或 Kriging（轻量 Go 实现）生成体素场；Spatial Compose/Unity 用体积 raymarch 或粒子 + 深度遮挡着色（AGSL/自定义 shader）。
- **拓扑可视化**：节点锚点（GeoBind 注册表）+ 贝塞尔曲线 + LQI 颜色映射；弱链脉冲 shader。
- **反跟踪**：BLE 广告标识去标识化后的轨迹相关性（同一随机 MAC 轮转需结合载荷/时间），本地规则 + 统计。
- **配网**：Matter commissioning 经 Mac 桥 matter-server / `chip-tool`；QR 用端侧解码（ZXing/ML Kit 类）。

**MVP 范围（1–3 天）**

- Day 1：PICO 端 Wi-Fi/BLE 采样 + 6DoF 坐标绑定，上传 Go 桥；Spatial 端粒子热雾（IDW 粗糙网格 + 深度遮挡）。
- Day 2：接 Z2M/HA 拓扑（或预置拓扑 JSON）画 Zigbee 光藤 + 弱链红脉冲 + 节点凝视卡。
- Day 3：「追障」叙事切片（预置一条被截断链路）+ 虚拟中继覆盖预测（简单衰减模型）+ 未知 BLE 标签红轨演示；CC2652/RTL-SDR 与 AirTag 反跟踪只写接口与实验记录。

**惊艳点**：把 Wi-Fi/BLE/Zigbee/Thread 变成穿墙发光热雾与 mesh 光藤，首帧就是《看门狗》级奇观（wow 9.7，全案最高之一），极客社区裂变潜力最大。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| IDW/Kriging 体积插值 + 体积着色是实打实的图形/数学工作量 | 3 天只交付粒子热雾 + 设备藤蔓的粗糙切片；Kriging/AGSL 后置；用粒子密度代替体渲染 |
| Android Wi-Fi 扫描节流、BLE 后台限制 | 前台服务 + 屏幕亮/头显佩戴时采集；文档说明采样率上限；USB 嗅探器补多协议 |
| 多协议嗅探硬件依赖 | 手机原生 Wi-Fi/BLE 零硬件起步；CC2652/RTL-SDR 为可选增强 |
| 反跟踪功能的隐私与误报 | 只分析本机周边广播、本地处理；提示「可能存在跟踪器」而非定罪；不做定位他人 |
| 日常高频用途有限 | 定位为网络层插件与演示/诊断工具，挂靠 NetSight 生态；传播优先于日常留存 |

**挂靠项目 / 新仓库名建议**：作为 **`netsight-mr`** 的网络层插件（`bridge/internal/radiomap`，复用 discovery/anchors/Kiroshi shader）；新仓 **`radiomap-xr`**（`:9508`）；嗅探固件/脚本可放 `pico-space-pro-kit/scripts` 或独立 `radiomap-sniff`。

---

### Top 10 · FloorInk / RoamGrid：在真实地板上画圈，扫地机 SLAM 地图与 MR 笔迹对齐执行

**编号 c18 ｜ 总分 24.0/30（wow 9.2 · feasible 6.0 · value 8.8）**

- **一句话卖点**：蹲在地上用手画一道红线和一个圈，MR 笔迹经深度投影直接写进扫地机地图：红线变成虚拟墙，圈变成清扫分区；全息机器人沿真实路径移动，看一眼餐桌下的麦片捏合，它就精确开过去清扫。
- **目标用户**：石头/科沃斯/追觅等扫地机用户（家庭用户基数大、付费意愿强）、智能家居发烧友、PICO 系统工程师、大赛评委；「眼手 + dToF + 真实执行器」闭环的最佳教学案例。

**核心体验流程（眼手交互）**

1. **取图对齐**：经 miIO 本地协议或 Valetudo/HA vacuum 拉取 Roborock/石头等 SLAM 栅格地图、分区、禁区与实时位姿；用 2–3 个地面已知点或深度墙线与 SLAM 墙线 ICP/多点配准，把机器人坐标系焊到 WorldTracking/dToF 地板平面（配准误差以厘米级色带显示）。
2. **蹲地作画**：用户蹲下，HandTracking/Pinch 轨迹经 dToF 地板平面投影生成多边形/线条；Spatial Compose 中笔迹以发光墨迹贴在真实地板上，可撤销/擦除/吸附墙线。
3. **编译下发**：笔迹编译为扫地机指令——红线 → no-go/virtual wall，圈 → zone/segment 清扫分区，闭合多边形 → 地毯拖地模式/禁区；经 miIO/Valetudo/HA `vacuum.send_command` 下发，下发前显示将写入的地图元素预览。
4. **全息遥测**：WebSocket 遥测驱动全息机器人在真实地板上移动、发光轨迹与覆盖热力；真实机器人与全息模型位置偏差实时显示。
5. **凝视点扫**：头显相机 + LiteRT 检测地面碎屑/污渍（或融合机器人 AI 视觉），凝视餐桌下麦片/污渍 → 捏合 → 一键 `go_to` 定点清扫；dwell 污渍可生成「污渍点」书签。
6. **状态与多楼层**：卡住/被困/完成在本体锚点弹状态卡；支持多楼层锚点切换（每层一套配准与地图）；可与 LightStroke 联动让灯效沿清扫路径流动。

**技术方案**

- **地图获取**：`python-miio`/miIO 本地协议（Roborock `get_map`/`get_room_mapping`/`get_virtual_walls`）或 Valetudo REST（`/api/v2/robots/...`）；HA vacuum 实体与自定义指令；Go 桥新增 `floorink` 适配器（或 Mac 侧 Python worker，与 HoloVoice worker 同模式）。
- **坐标配准**：SLAM 栅格（像素→米，含地图原点/旋转）与 OpenXR 地板平面（WorldTracking 米制）之间求相似变换（2–3 点手动对应或墙线 ICP）；Spatial Compose 用同一变换渲染地图纹理与笔迹；配准残差可视化。
- **笔迹投影**：HandTracking  pinch 点射线与 dToF/Plane 求交 → 地板 2D 多边形；简化/抽稀（RDP）、闭合检测、面积阈值。
- **指令编译**：多边形 → 厂商地图 API 的虚拟墙/分区坐标（经配准逆变换回 SLAM 坐标）；Valetudo 支持 zone/segment/no-go 的 JSON；miIO 走 Roborock 专有命令。
- **遥测与视觉**：HA/miIO 状态 WS/轮询（位姿、电量、状态）；LiteRT 地面污渍检测（或接机器人摄像头帧）；联动 HA 灯。

**MVP 范围（1–3 天）**

- Day 1：拉取一台石头/Valetudo 地图与实时位姿（无真机则用公开地图样例 + 模拟遥测），做 2–3 点手动配准 + 地图纹理贴地渲染 + 全息机器人移动。
- Day 2：Pinch 地板画多边形 → 投影/简化 → 编译为单个分区清扫指令并下发（先 Valetudo/HA 一条链路），执行后遥测轨迹回显。
- Day 3：红线虚拟墙（一条）+ 凝视污渍点 go-to（用预置检测框或手动凝视点）+ 状态卡；配准精度校准流程与误差显示。

**惊艳点**：蹲地手绘红线和圆圈直接写进扫地机 SLAM 地图成为虚拟墙/分区，再看一眼麦片捏合就让机器人开过去——交互直觉、结果即时、家庭用户一秒懂，是眼手交互与真实执行器闭环最完整的演示之一（wow 9.2）。

**风险与对策**

| 风险 | 对策 |
| :--- | :--- |
| SLAM 坐标系与 WorldTracking/dToF 配准误差（旋转/缩放错位导致笔迹与清扫区对不上） | MVP 用 2–3 点手动对齐 + 残差显示 + 下发前预览；自动 ICP 后置；关键操作（虚拟墙）允许用户在地图预览上微调 |
| 家中确有石头扫地机且本地 API 可用是硬前提 | 演示环境用 Valetudo 支持的机型/公开地图 + 模拟机器人；文档列出兼容机型与云/本地协议边界；科沃斯等走 HA/厂商适配 |
| 厂商地图 API 逆向脆弱、固件更新可能失效 | 优先 Valetudo/HA 等稳定抽象；miIO 命令封装在适配器后，能力探测与降级（只发 `go_to`/分区） |
| 手绘误触导致错误清扫/禁区 | 下发前空间预览 + Hold-to-Breach；笔迹可撤销；虚拟墙写操作可删除回滚 |
| 蹲地交互的人体工学（长时间低头） | 单次作画 < 30s；提供手柄射线作画备选；完成后回到站立视角看遥测 |

**挂靠项目 / 新仓库名建议**：miIO/HA 复用 **`netsight-mr`** 适配器与锚点体系；新仓 **`floorink-xr`**（Spatial Compose + Go/Python `floorink-bridge`，`:9509`）；SLAM 配准与地图编译可沉淀为独立库 `slam-floor-align`。

---

## 3. 其余候选一览表（15 个）

| 标题 | 总分 | 一句话 |
| :--- | ---: | :--- |
| 隔空回家 HomeTwin/PhoneGhost：异地子女走进父母家并代操作手机 | 24.0 | 你在出租屋戴上 PICO 走进等比例复刻的父母家，凝视燃气阀捏合关阀；父母手机弹窗不敢点时，他们的安卓屏直接浮在你面前，你伸手帮他们关掉。 |
| 旧机军团 Phantom Fleet：无线 ADB 收编抽屉里的安卓手机为空间节点 | 23.8 | 抽屉里三台吃灰旧手机经无线调试配对，十分钟变成玄关摄像头、墙面 HA 面板、presence 雷达和分布式麦克风/BLE 网关，每台锚在真实位置还能隔空点按配置。 |
| 因果织机 Threadweaver：画、说、演三种方式编排全屋自动化并全息彩排 | 23.4 | 不写 YAML：凝视真实设备捏出贝塞尔因果线，或把回家/睡前仪式演一遍，也可对 Agent 说一句话；图编译成 HA/Matter/米家规则，用昨天真实数据彩排冲突，断链在肇事设备上红闪并给修复。 |
| 电流血脉 CurrentRivers：抄表 OCR、配电箱回路对账与全屋功率光河 | 23.2 | 低头看一眼机械燃气表或配电箱自动抄表读空开标签；HA Energy、智能插座、PZEM 瓦数汇成从配电箱沿墙分叉到电器的光河，深夜 12W 暗红细流当场指认待机偷电的游戏机。 |
| GazeBus 瞳感总线：把眼睛、头位和佩戴状态变成 HA 传感器 | 23.1 | 侧载常驻服务把你正凝视的设备、房间、6DoF 位姿、困意和佩戴状态经 MQTT Discovery 发给 HA，房子第一次知道你在看哪台掉线设备、是否刚摘下眼镜，从而主动调灯空调电视布防。 |
| 开关罗盘 SwitchMapper/按键重写器：按一遍开关生成电路图，再给旧开关刷自定义行为 | 23.0 | 挨个按墙上开关，头显用透视相机和 dToF 记住哪盏灯响应、在什么位置，走一圈生成 1:1「开关→灯具→回路」发光图；再盯着物理按键把单击改影院、双击改离家、长按唤起 Agent，手感保留。 |
| 凝视即接口 GazeTag/PanelEye：端侧读面板，红外网关让哑巴电器闭环入网 | 22.9 | 看一眼 2015 年红外空调，NPU 把数码管读成「26°C 制冷」全息卡；捏合拖到 24，ESP32/BroadLink 发射红外，再看一眼面板确认数字真的变了，空调从此成为 HA 实体。 |
| 指尖光绘 LightStroke：在墙上画一笔，真正照亮那面墙的灯跟着笔迹变色 | 22.3 | 伸手在墙上一抹，dToF 网格把笔画钉在真实墙面，真正照射该区域的米家/Matter 灯带沿笔迹点亮变色流动；相机发现颜色偏粉还闭环校到目标色。 |
| 情境场务 ContextStage：会议或健身状态自动编排整个家 | 22.0 | 头显知道日历 10 点的会、Mac 会议软件在跑、你正在发言，灯光窗帘空调扫地机 soundbar 电视自动进入会议片场；健身时心率破阈值，空调灯光音乐 BPM 同步换挡，汗手只需眼神和离线语音。 |
| 借壳师 ShellGhost/GhostAdapter：把厂商 App 本身翻译成 HA/Matter 实体 | 21.9 | HA 搜不到、只剩三年未更新 App 的杂牌浴霸，把它的安卓 App 侧载进 PICO 或驱动闲置安卓机；无障碍树加端侧小模型给无标签控件命名，教一次操作就注册成 HA 开关、数值和按钮。 |
| 巡房义眼 RoomPatrol/HouseEye：会走路的物理传感器与有眼睛的运维 Agent | 21.9 | 戴头显走过厨房，地面积水、灶台干烧、冒烟、忘关熨斗或门口快递被端侧 NPU 当场锚定；凝视确认后智能插座断电、手机收带图告警、最近摄像头自动弹出，授权后经 HA/ADB/SSH 修复再看一眼确认。 |
| 空间音乐工作室 MusicSpace：MIDI↔全屋 IoT、旋钮幽灵、声学 X 光、跨房间混音与灯光谱 | 21.7 | MIDI 键盘插进计算盒，C 和弦同时点亮全屋灯带、让厨房音箱加入和声、按序给功放插座上电，门磁把房间状态变成音符；排练前 AR 把效果器旋钮目标刻度叠在真机上，驻波与副歌灯光秀同工作台闭环。 |
| 家的神经图 HomeNerve：真实流量河流、云端脐带与本地自治率 | 21.6 | 每台设备与云、HA、NAS 的通信变成锚在真实设备上的发光河流；旧插座每 30 秒向陌生 IP 心跳被一眼锁定，捏合后经路由器/DNS/本地协议切断，红线崩成设备到 HA 的青色本地链路。 |
| 空气的形状 AirShape：把温湿度、CO2、PM2.5 和空调气流画成体积场 | 20.5 | 放几个 ESP32 空气节点后，戴上头显看见热气沿天花板堆积、CO2 在角落凝成青雾、新风像蓝色河流穿堂；伸手搅散热雾，凝视任意体积点看数值归因并调节空调/新风。 |
| 一眼收编 Gaze Enlist/Midwife：扫码读型号，90 秒完成 Matter/米家入网并钉位 | 20.2 | 拆箱新灯只需被头显看一眼：QR/Matter 码和型号自动读出，复位孔与状态灯在真机身上被光圈圈出，相机盯着灯效判断配网步骤；Mac 桥跑完 Matter 或米家接入，真灯亮起时全息节点已钉在安装位。 |

> 备注：`FloorInk/RoamGrid`（Top 10 第 10）与「隔空回家 HomeTwin/PhoneGhost」同分 24.0；融合评审按「现有栈复用度 + 3 天闭环确定性」把 FloorInk 列入 Top 10，HomeTwin 因依赖异地双端复刻与父母设备配合列为候选首位。`Phantom Fleet`（23.8）与 Top 1 GhostHand 共享 ADB 收编底座，可作为 GhostHand 的「多节点编队」扩展包。

---

## 4. 组合与落地路线建议（赛期视角）

1. **先打地基（Day 0，半天）**：把 NetSight `/api/v1/anchors` 升级为 `anchor ↔ entity` 通用注册表（GeoBind 的绑定 API），所有新点子共用锚点、配对、allowlist、Hold-to-Breach 与审计五件套——这是本领域所有项目的公共契约。
2. **王牌主攻（3 天）**：**GhostHand** 做完整闭环并录制主演示视频；它同时满足多窗口、真实设备控制、Agent MCP 三个硬门槛，且对 kit 栈复用度最高，是冲奖与开源影响力最稳的选择。
3. **传播双弹（各 1 天切片，可并行由不同成员/Agent 推进）**：**LensWard** 的「视锥扫床变红 + 一键结界回验」切片与 **HomeBreach** 的「ctOS 攻击链 + 码表小游戏」切片；两者共用 NetSight 图谱/着色器与安全框架，演示素材可互相导流。
4. **差异化储备**：**EarHouse**（声音新模态 + 无障碍情感）与 **FloorInk**（手绘扫地机闭环）作为评委体验环节的「上手玩」项目；**Braindance** 作为视频叙事王牌；**RadioMap** 作为极客社区二创钩子。
5. **统一安全与合规叙事**：所有写操作统一「白名单 + 审计 + 1.5s Hold-to-Breach + 执行后回验」；攻击/摄像头/弹幕类功能在商店版与开源版之间做能力分级；演示环境优先使用自建靶场（模拟 ONVIF/ADB/HA、公开 RTSP 源、Valetudo 样例地图），避免在评审现场触碰真实家人设备。

---

## 5. 主要公开依据（仓库与协议）

- `Boulea7/pico-space-pro-kit`：README、`skills/spacepro/SKILL.md`（CLI/MCP 契约与安全铁律）、`internal/adb`、`internal/cast`、`internal/mcp/server.go`、`docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`、`docs/SPATIAL_DEV_ROUTES.md`、`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`。
- `Boulea7/netsight-mr`：`docs/PROTOCOL.md`（netdeck-bridge v0.2.0：配对/scope/anchors/actions/流）、`bridge/internal/discovery`（arp/mdns/onvif/ssdp/scanner 五引擎）、`bridge/internal/adapters`（onvif、homeassistant、matter、miio、webos、tizen、chromecast、airplay、macos_host、compute）。
- `Boulea7/holovoice-xr`：README 与 `engine/`（sherpa-onnx v2.0.3 静态 AAR、TEN-VAD/Silero、SenseVoiceSmall、CAM++、HY-MT1.5-1.8B、AudioRecord 前台服务、字幕 WS）。
- `Boulea7/gazedrop-xr`：README 与 `gazedrop://beam` 深链、凝视投递与上下文胶囊协议。
- PICO 官方公开资料：PICO Space Pro / PICO OS 6、OpenXR 扩展（眼/手追踪、Passthrough、Scene/Mesh/Anchor、Depth）、PICO Spatial SDK / Spatial Compose 6.3.x、SpatialML（`com.pico.spatial.ml:securemr`、`readback`）与 LiteRT/QNN 端侧推理、PICO Connect 多虚拟屏、官方拓展坞视频输入。
- 公开协议与开源项目：Android Debug Bridge（`_adb-tls-connect._tcp`、无线调试配对、`uiautomator`、`pm`/`dumpsys`/`logcat`）、scrcpy、Home Assistant WebSocket/REST 与 Long-Lived Token、Matter / matter-server / OpenThread Border Router、Zigbee2MQTT / ZHA、miIO / python-miio、Valetudo、Roborock 地图协议、ONVIF Profile S/T、RTSP/RTP、HLS、WHEP/WebRTC、go2rtc、Frigate、OBS WebSocket v5、YAMNet、PP-OCR/PaddleOCR、OpenCV（ΔE2000/ICP/ArUco）、ddcutil/m1ddc、webOS/Tizen/CastV2/AirPlay、B 站直播弹幕公开协议、VMC/OSC。
