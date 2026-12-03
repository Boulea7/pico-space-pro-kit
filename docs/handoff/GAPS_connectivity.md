# 未完成与待补做清单 · 连接、网络与系统配置（GAPS_connectivity）

> 文档性质：Workflow 缺口核查汇总（handoff），供后续实现泳道与用户排期使用。
> 日期：2026-12-04（CST）。范围：PICO Space Pro（机型代号 B3110 / swan / SM8850P，PICO OS 6.3.0，Android 16 SDK 36，内核 6.12.58）的连接、网络、投屏/会议、显示拓展、系统配置主题，共 29 条需求核查对象。
> 证据基础：本轮多泳道只读核查包（每条含实现/提交/GitHub/真机只读复测），其中 5 条经独立怀疑论对抗复核（refute）。核查时间窗 2026-12-04 03:05–04:05 CST；所有设备操作均为只读（adb shell 查询、ssh 只读命令、nc、ffprobe/sips、git/gh/grep），未执行 install/push/am start/settings put/reboot/screencap，未改设备或主工作树。
> 隐私边界：本文为公开仓库内容，不含设备序列号、RFC1918 完整 IP、WiFi SSID/密码、订阅地址、节点凭据、Token、私钥、个人邮箱或家庭拓扑细节；设备与地址一律占位（`<SERIAL>`、`192.168.31.x`、`<TAILCAT_PEER>`）。机型代号、固件版本、公开官方渠道邮箱属可公开事实。
> 关联文档：同目录 `FLCLASH_SYNC_ANALYSIS.md`（P14 深度方案）、`MASTER_BACKLOG.md`（T22/T27/T29–T32/T34/T35/T64 台账）、`BOARD.md`（W14–W20）；主仓 `docs/PITFALLS_AND_HARDWARE_BUGS.md`、`docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`、`docs/WIRELESS_AND_NETWORKING.md`、`docs/CAST_SAMPLE_CHECK.md`（仅 PR #1 分支）。

---

## 0. 统计与读法

### 0.1 状态数量（29 条需求对象）

| 归档桶 | 数量 | 编号 |
|---|---:|---|
| 必须补做 · 审计裁决 partial | 10 | P13、P14、P15、P17、P18、P19、P20、P21、P22、P23 |
| 必须补做 · done_well 被怀疑论推翻 | 1 | P12 |
| 必须补做 · 本轮无独立核查包、经交叉证据 + 落文档前仓库只读核对确认仍开放 | 14 | P01–P11、P16、P24、P25 |
| 做了但不够好（done_weak，缺口经复核属实） | 4 | W01–W04 |
| 需求级「done_well 且未被推翻」 | 0 | — |
| 已独立复证为真的能力底座（非需求签收） | 12 | OK-1–OK-12（第 3 节） |
| 需用户窗口 / 硬件 / 外部条件才能核实的验收格 | 16 | U-1–U-16（第 4 节） |

合计：必须补做 25 条（P01–P25，按对用户重要性排序）＋ done_weak 4 条（W01–W04）＝ 29 条全覆盖。

### 0.2 状态定义

- **partial**：核心能力真实存在且部分经真机复现，但验收标准要求的交付物（对照矩阵、留档、工具闭环、双模式签收、文档章节、跟踪）未齐。
- **被推翻的 done**：原自评 done_well 经怀疑论独立复测不成立；主路径可能为真，但触及明文验收缺口，按必须补做处理。
- **done_weak**：业务结果真实且已被使用，但指定 CLI/文档/闭环与验收口径不一致，需收口产品化。
- **无法核实格（U）**：不是需求不存在，而是本轮只读约束、设备被三屏/Codex 并行占用、硬件不在场或外部依赖（PICO 工单、官方解锁政策、账号授权）导致最后一格证据无法取得。

### 0.3 写入边界与执行分工（重要）

- 主仓检出 `pico-space-pro-kit` 当前在 `feat/white-spatial-starters`（HEAD 564f960），Codex 会话 03:10–04:00 仍在高频提交 wireless/flclash/cast 并推送 OPEN PR #1（365+ 文件、未合并）。**共享文件单一写入者归 Codex 主会话**；Claude 泳道检出 `pico-space-pro-kit-claude`（分支 `claude/takeover-board`，HEAD 232b806）以新文件/独立分支/PR 交付，本文件即该泳道产物，不写主树。
- 符合用户「多多使用 Haiku」的要求：文档起草、5.8GB QA 证据目录脱敏 manifest、探针/测试脚手架、六要素逐条审校可扇出 Haiku 子代理，Sonnet 做事实与验收复核。
- 凡对正在使用的头显/Mac 做 mutating 操作（安装、导入、settings put、重启、root/flash、改路由器、发邮件、切 OBS 场景、入会）均需用户当次授权与时间窗；Agent 不得代填账号凭据。

---

## 1. 必须补做（P01–P25，按对用户的重要性排序）

### P01 麦克风被 PICO 互联抢占 / 硬件静音外部 USB 麦，S60 稳定性与重启保持

- **出处**：AGY#58、#59、#64、#65、#70、#71；INTENT_MAP E2.3、Top15#8、X24；关联 MASTER_BACKLOG T34。
- **证据（已核实）**：`docs/PITFALLS_AND_HARDWARE_BUGS.md` §1.1（第 28–81 行）是官方级缺陷专条：`PICO Connect TMP/settings.json` 中 `audio.mic=false` 但残留 `changeDefaultMic=true`，`ps_server` 重连时把 CoreAudio 默认输入切到「PICO 虚拟麦克风」并对外部 USB 麦（BOYA CastMic S60）写 `kAudioDevicePropertyMute=1`；含英文 Official Fix Request 三条建议与一次受控恢复数据（S60 回默认、mute=0、录音峰值 0.013605）。CLI 已有 `spacepro mac audio-guard audit|install|status|uninstall`（`internal/mac/audio_guard_test.go` 含嵌入 Swift 源码 typecheck、劫持检测、install/uninstall 流程测试，`--prefer-mic "BOYA CastMic S60" --fix-pico-settings`）；另有 `scripts/spacepro-audio-doctor.sh`。
- **缺口**：① 守护长稳无数据——日志自愈次数/恢复时延分布、20 次重连抢占演练的 p50/p95 与前后电平未做（T34 未完成）；② 重启 Mac/Hub/头显后配置保持未验收；③ 双份 Swift 守护源（仓库嵌入版与仓库外实际 LaunchAgent 版）未合并；④ 真人会议 10 分钟远端确认未做；⑤ 该缺陷的中英文反馈成稿虽在 PITFALLS 内，但无独立反馈包、无发送回执（见 P16/P17）。
- **补做方案**：1) 合并双份 audio-guard Swift 源为单一嵌入实现，补 LaunchAgent 安装/卸载与开机自启测试；2) 授权窗口做 20 次 PICO Connect 重连/拔插抢占演练，记录每次恢复时延与 CoreAudio 电平，产出 `docs/media/mic-guard/` 脱敏前后波形；3) 重启 Mac 与头显后跑 `spacepro mac audio-guard status --json` 断言默认输入=S60、mute=0；4) 约一次 10 分钟真人飞书会议由远端确认收音；5) 结果回填 PITFALLS §1.1 状态列与 T34。
- **建议执行者**：Codex 主会话（持有 Mac/设备上下文与实际守护部署）执行设备/Mac 演练；Claude 泳道补 Go 测试、文档与波形归档 PR；用户提供会议窗口与 S60 在场确认。

### P02 投屏/会议音频链路正确：对方听到头显与麦克风、不卡顿，且本机不外放自己人声形成回声

- **出处**：AGY#14、#22、#26、#28、#37、#45；INTENT_MAP E2.1、E2.2。
- **证据（交叉核查）**：数值音频验收工具已成型——`spacepro cast sample-check --require-audio --json`（提交 37fa0dc「measure audio gaps at their actual sample boundaries」、9c03fb6 运动/时间戳/音频校验，CI 已装 FFmpeg）；`docs/CAST_SAMPLE_CHECK.md` 定义音频间隙与运动帧率阈值；QA 目录有 8 秒 1080p60 受控运动+测试音标定片与 `投屏-只读样片验收.json`（sample-check 全达标，但自标 `synthetic_only=true、meeting_observed=false`）。历史投诉含多次回声（用户自己说话声从 Mac/头显扬声器外放）。
- **缺口**：① 没有一次真实双方会议的音频签收（另一参会端确认可懂、无卡顿、无回声）；② 音频路由图（头显采集→FLV/AAC→OBS→虚拟相机/窗口→飞书；Mac 麦克风 S60→飞书；扬声器路由与 AEC）未成文；③ 回声消除/监听路由的正确设置（飞书扬声器/麦克风选择、OBS 音频源是否混入头显声、避免 Mac 扬声器返听）无排查章节；④ 测试音三点（源/OBS 录制/会议端）波形对比未做。
- **补做方案**：1) 写 `docs/CAST_AUDIO_ROUTING.md`：路由图、推荐设备矩阵（S60 输入、Mac 扬声器或耳机输出、OBS 音频源只取需要的通道）、回声排查清单；2) 授权会议窗口用受控测试音 + 真人语音，在 FLV 录制、OBS 录制、会议第二端录音三处做波形/间隙/响度对比，跑 `sample-check --require-audio`；3) 验证「本机扬声器不外放用户自己麦克风」的路由/AEC 设置并留前后对照；4) 归档脱敏音频摘要（不存私人语音内容，只存指标与测试音）。
- **建议执行者**：Codex 主会话采集（与 P03 同一会话窗口）；Claude/Haiku 起草路由文档与检查清单，Sonnet 复核；用户约会议并安排第二参会端。

### P03 头显视野实时投屏飞书会议并可用于 B 站直播：选定一条稳定生产方案并端到端签收

- **出处**：AGY#4、#6、#7、#8、#10、#11、#12、#15、#17、#20、#22、#29、#39、#41、#42、#43、#56；INTENT_MAP E1.1、E1.7。
- **证据（交叉核查）**：定型方案为 PICO 原生 4K HTTP-FLV（头显 `com.pvr.picocast` 1.7.1 / `com.picoxr.mirrorcast` 11.0.0，端口 3342）经 tailcat 环回 `127.0.0.1:13342` 入 OBS 33.0.3（场景集合「PICO Space Pro 投屏直播」、profile「PICO Space Pro 1080p60」、虚拟相机常驻），AGY#56（12-02 18:01）曾明确认可「可以，现在挺好的，走这个方案就对了」；v0.3.0 Release 资产含 6 个 showcase MP4 且被多个应用 PR 实际使用。但 2026-12-04 凌晨两轮 QA 中原生 PicoCast 媒体端点 HTTP 404 / DEVICE_BUSY(-2) / ALREADY_ERROR(-4)（三屏/PICO Connect 会话互斥占用），scrcpy 对照收到静帧；并行 QA 文档明确「本轮没有入会」「独立接收者核对左右……仍待核实」；B 站直播/推流链路无一次完成验证。
- **缺口**：① 验收明文要求的「新建飞书会议→共享头显画面→另一账号/参会者确认看到实时画面（截图/录像）」本轮未取得；② B 站直播或推流至少一次验证缺失；③ 软件版本/授权/配置/会议与直播操作/故障排查的新人可复现文档分散；④ AGY#56 认可方案在当前 Hub 20.6.7/固件 6.3.0/OBS 33.0.3 下的回归可用性未复签（且 live OBS 场景漂移，见 P04/W04）。
- **补做方案**：1) 约 30–45 分钟头显空闲窗口，先按 P04 复位 OBS 场景并确认无 PICO Connect 三屏互斥会话；2) 走定型链路：建立投屏握手→`spacepro cast flv-start`→OBS 投影/窗口共享（推荐会议共享 OBS 投影窗口而非虚拟相机，绕开镜像与摄像头压缩）→新建飞书会议→第二账号入会，留存源/OBS/会议端三点截图与录像；3) B 站直播用 OBS 推流到 B 站开播（用户账号/授权）做一次最短验证并记录推流参数；4) 产出 `docs/CAST_MEETING_LIVE_RUNBOOK.md`（版本矩阵、授权、步骤、互斥说明、故障排查），README/SKILL 索引。
- **建议执行者**：用户给窗口并提供第二账号/直播授权；Codex 主会话执行设备与 OBS 操作（单一写入者）；Claude 泳道写 runbook 与归档脱敏证据。

### P04 彻底解决 OBS 链路问题（版本/虚拟相机/静止/卡顿/崩溃）或固化无 OBS 路径，至少一条生产可用；含 live 场景复位

- **出处**：AGY#5、#7、#9、#13、#16、#17、#40、#45、#46、#54、#55；INTENT_MAP E1.6。
- **证据（怀疑论新发现，regressed）**：OBS 33.0.3 进程自 12-03 00:59 运行且 `--startvirtualcam`，但 2026-12-04 01:14:03 节目场景被 GUI 切到旧的「头显视野 · Space Pro 空间直连（实时）」，经只读 obs-websocket 实测当前节目场景即该旧场景：其视频项是 browser_source 指向 `http://127.0.0.1:18999/`（已下线的光流时代 direct-JPEG/FRC 流），源 active/showing=true 但日志报 chrome-error，18999 无监听——**活动虚拟相机当前输出死源错误页/黑场**。磁盘保存的推荐场景 `PICO_Space_Pro_Cast.json` 中两个 FLV 源变换干净（scale=1、rot=0、无 flip，仅 sharpness 0.12），但当前 live 节目场景不是它。`spacepro cast obs-doctor` 只查 sentinel 锁/崩溃 guard/网络可达/PDC 互斥，不审计节目场景与源 URL 有效性；OBS 连续 30 分钟不崩溃的稳定性验收无记录。无 OBS 路径（HTTP-FLV 直连浏览器/会议窗口、spatial-cast MJPEG、scrcpy）有工具但今日媒体 404/静帧，未会议实测。
- **缺口**：① live OBS 场景需在用户同意时机切回推荐 FLV 场景并验证虚拟相机/投影出画；② 旧 18999 场景/源应删除或改指 `tools/spatial-cast`，防误点；③ OBS 版本冲突矩阵（33.0.3 与虚拟相机授权、macOS 权限）与 30 分钟稳定性证据缺；④ obs-doctor 应增加场景/源审计（死 URL、负 scale、rot/flip 滤镜）；⑤ 无 OBS 生产路径需一次会议实测兜底。
- **补做方案**：1) 获用户同意后经 obs-websocket/GUI 把节目场景切回「头显视野 · 网页投屏（推荐）」，主源设为 `http://127.0.0.1:13342/test.flv?abr_pts=-800`（tailcat 环回），Wi-Fi 直连源备用；2) 跑 `spacepro cast obs-doctor --strict` 并增强其场景审计（读场景 JSON/websocket，发现 18999 死源、flip、异常变换即报 conflict）；3) 连续运行 30 分钟采样 OBS 日志/帧率/崩溃；4) 文档给版本矩阵与虚拟相机 macOS 授权步骤；5) 若 OBS 仍不稳，固化「FLV→浏览器/VLC→会议共享窗口」无 OBS 路径并实测。
- **建议执行者**：Codex 主会话（OBS 与 cast 代码当前单一写入者，obs-doctor 增强在 PR #1 分支续做）；Claude 可出 obs-doctor 场景审计 patch 规格/独立 PR 交叉评审；场景切换影响用户会议链路，须用户确认时机。

### P05 投屏/会议帧率至少 30、争取 60；定位「OBS 里卡、原生投屏丝滑」的链路差异并优化验证

- **出处**：AGY#19、#44、#45、#46、#49；INTENT_MAP E1.2、DoD#13；关联 T29。
- **证据（交叉核查）**：面板上限 90Hz（见 P19）；原生 FLV 有一次设备编码器 3840×2160@约29.94fps/15.1Mbps 心跳（`DEVELOPER_FIELD_NOTES.md`）；三屏 Mac 编码回调有动态一路 67.8fps/2.599Mbps（主动丢帧 144）与静态一路 2.51fps；OBS profile 为 3840×2160 分数 30fps、ScaleType=bicubic；`ro.media.recorder-max-base-layer-fps=60`；MASTER_BACKLOG T29 已列「PDC SwanHubService:27183/SwanDllLib 调 60fps profile」试验但未做（DEX 有 60 符号未产品化，且与 ps_server/三屏互斥）。`examples/display-cadence/index.html` 动态计数卡与 `cast sample-check --min-motion-fps` 已备，无一轮合格的源端-OBS-接收端三点同测产物。
- **缺口**：① 会议/直播实际投递帧率无带时间戳证据（至少 30/目标 60）；② OBS 卡顿 vs 原生丝滑的根因结论缺失（采集方式 FLV 拉流 vs PDC 直连、编码/缩放/bicubic、码率、USB 环回、场景死源等因素未 A/B）；③ 优化措施（硬件编码、码率、HTTP-FLV 直连、USB 环回、60fps profile）无前后对比；④ 复杂场景不低于 30fps 未验证。
- **补做方案**：1) 授权窗口用 display-cadence 全屏动态卡，在 FLV 源（ffmpeg 抓流）、OBS 录制、会议第二端三点各采 60–90s，用 sample-check/帧时间戳对齐出帧率与丢帧；2) 做 A/B：OBS 编码器（VideoToolbox H.264/HEVC）、画布/输出 1080p60 vs 4K30、缩放算法、FLV 环回 13342 vs LAN 3342；3) T29 在退出 PICO Connect 三屏的窗口试验 PDC 60fps profile，失败则记录协议阻塞并恢复服务；4) 结论与推荐设置写入 `docs/CAST_SAMPLE_CHECK.md`/WIRELESS 第五节。
- **建议执行者**：Codex 主会话（cast 测量工具与设备上下文）；Claude 泳道可实现 `spacepro cast parity-fps` 聚合与基线文档；用户给窗口。

### P06 投屏清晰度至少 1080P、争取 4K；修复码率异常（曾低于 480p、UI 不可读）与画质发烂，保证文字可读

- **出处**：AGY#51、#52、#53、#46、#49；INTENT_MAP E1.3。
- **证据（交叉核查）**：历史投诉码率异常低、UI 基本不可读；现有配置口径：OBS 输出 3840×2160@30、三屏报告记录 Mac 编码器 H.265 主屏 49152 kb/s@30、两块虚拟屏各 147456 kb/s@90（静态实际产出仅 2.10/0.24/0.30 Mbps）；官方口径 PICO Connect 无线 H.264 最高 600Mbps、USB 有线最高 1000Mbps；一次 4K FLV 裁剪帧曾确认中文 UI 标签清晰（该 /tmp 帧已灭失）；今日标定片 sample-check 只验运动/音频，不验文字可读性；仓库无当前链路的分辨率+码率+可读截图三重证据归档。
- **缺口**：① 当前链路实际投递分辨率/码率/编码参数无成套记录；② 「1080p 以上且文字可读」缺样本截图（验收要求附样本）；③ 若宣称 4K 需分辨率+码率+截图三重证据，否则须写明上限与瓶颈（采集/编码/网络/Hub）；④ 码率异常根因（静态降帧/ABR `abr_pts=-800`/编码器按需出包/互斥降质）未定位。
- **补做方案**：1) 用固定小字/视力表/UI 测试卡（可扩展 display-cadence 为文字卡）在同条件下采集 FLV 原始流、OBS 输出、会议端三档样本；2) ffprobe 记录分辨率/编码/码率/帧率，OBS 日志记录编码器与码率控制；3) 对文字区域做裁剪放大与 OCR/人工可读性评级，脱敏截图入 `docs/media/cast-quality/`；4) 给出推荐档（如 1080p60 高码率保文字 vs 4K30）与瓶颈结论，写入 runbook。
- **建议执行者**：Codex 采集；Claude/Haiku 做样本脱敏 manifest 与质量文档；用户窗口。

### P07 官方拓展坞跑通 4K60 及以上（目标 4K60/4K90）并保持三块虚拟屏；查清 HDMI 仅 30Hz 与 1–2 秒卡死根因

- **出处**：CODEX#14、#15、#16、#19、#20、#22、#23；INTENT_MAP E4.1、E4.2、Top15#5、X26、DoD#13；关联 T30。
- **证据（交叉核查，数据扎实）**：`docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`（12-04 02:18）实测：HDMI 档 Mac 读到 3840×2160@29.999，EDID CTA 4K 仅 VIC94/95=25/30Hz、TMDS 340MHz、FRL=0（HDMI 1.4 画像）；60 秒显示时钟 1794 回调、中位 33.334ms、无 >100ms 间隔（但现场有未定位的 1–2 秒停顿史）；切 USB-C 后三块 PICO Streaming Display 均 3840×2160@90，但 USB 仅协商 10Gb/s、Mac 无物理 DP EDID/HPD、活动通道 0——即该档走 USB 数据 + PICO Connect 虚拟屏，**不是原生 DP Alt Mode 视频**；Mac Studio 经雷电5/USB-C 直连前一天曾至少 60/可能 90。坞 DP 输入用 Mac 源未测；Windows DP 线已插未选用。
- **缺口**：① 接线×坞输入档（C-to-C 连头显 / DP_IN / HDMI / 全功能 C）×macOS 刷新率的实测矩阵未完成；② HDMI 锁 4K25/30 的根因（坞 HDMI 口版本/EDID 透传/TMDS 带宽/线缆/ macOS 刷新率设置）未闭环；③ 1–2 秒周期性冻结未与头显画面对时定位；④ 「雷电5 直连 ≥60 vs 坞 HDMI 30」差异（线材、接口、坞输入档、EDID/带宽）无对照实验；⑤ 4K60 稳定无冻结的验收格未取得。
- **补做方案**：1) 按 T30 设计矩阵：Mac 雷雳5→坞 DP_IN（DP 线）、Mac→坞全功能 C、Mac→HDMI、Mac 雷雳直连头显四线，各采 `system_profiler SPDisplaysDataType`/EDID/链路速率、macOS 刷新率枚举、60–120s 显示回调与停顿、头显内呈现；2) HDMI 侧试 2560×1440@60 与 4K@30 对照，换线/换口/坞固件；3) 停顿用 Mac 显示时钟 + 头显 SurfaceFlinger/录屏对时；4) 产出 `docs/DOCK_DISPLAY_MATRIX.md` 与根因结论，更新 FIELD_REPORT 复测表；诊断只读，切换分辨率/输入源需用户当次授权。
- **建议执行者**：用户配合实体接线/切换与授权；Codex 主会话或 Claude QA 泳道执行采集（设备只读可先行）；Claude 成文。

### P08 第三块虚拟屏开不出：根因判定与 PICO 官方反馈跟进

- **出处**：CODEX#26、#27、#28；INTENT_MAP E4.3；关联 T32。
- **证据（交叉核查）**：已真实外发一封第三屏反馈邮件（2026-12-03 01:55 CST，经个人 Gmail 发 PICO 官方售后 `service@picoxr.com`，纯文本无 PII，有发送回执 JSON 与防重标记；`officialTicketNumberReceived=false`，至今无客服回复/工单编号）。现场证据：Mac 侧曾枚举三块 3840×2160@90 PICO Streaming Display，头显 SurfaceFlinger 对两个 RemoteDisplay 任务返回约 90Hz 周期但无三列逐帧时间戳；核查期间 Mac `display-check` 一度只枚举 1 块 1080p60、stream_status 仅一路（会话被并行活动改变）。CODEX#27 用户明确「感觉这是一个 bug，你可以向 pico 官方反馈一下」。
- **缺口**：① 「添加屏幕」调用的返回与系统提示、当时连接方式/Hub 版本未做一次带留证的重跑（第四屏 -1、Display0 停后只订阅 1/2 的证据包需重建，T32）；② 系统上限 vs 连接方式 vs Hub/固件 bug 的根因判定未下；③ workaround（换连接/重排窗口/更新 Hub）未验证；④ 已发邮件无跟进、无工单；⑤ 反馈材料未并入统一反馈包（P17），`docs/BUG_REPORTS.md` 未建。
- **补做方案**：1) 授权窗口重跑 PICO 互联「添加屏幕」并记录调用返回/系统提示/头显订阅图层/编码器统计（用 display-cadence 三屏各放独立递增编号）；2) 对照 USB 直连 vs 坞 vs 无线三种连接；3) 查 Gmail 已发邮件回复与工单；4) 建 `docs/BUG_REPORTS.md` 统一登记第三屏与抢麦等缺陷及工单状态；5) 若需补发/升级反馈，草稿经用户预览确认后发送，禁止重复发送第三屏邮件。
- **建议执行者**：Claude 建 BUG_REPORTS 与脱敏证据包；Codex 复采设备证据；用户授权任何外发并可本人查收邮件。

### P09 Windows（RTX 4070 Ti）经拓展坞接入后，头显「外接显示器」看到 Windows 真实桌面

- **出处**：CODEX#8、#12、#13、#20；INTENT_MAP E4.4。
- **证据（交叉核查）**：Windows 主机（RTX 4070 Ti）与坞的 DP 线已插但坞输入档不确定、缺确认可用的 DP 线/切换操作；本轮所有核查均在 Mac 侧与头显只读进行，无 Windows 侧枚举与头显画面证据。MASTER_BACKLOG T30 把坞结构化验收列为 P1 需硬件窗口。已知旁证：Windows 高通 FC7800 无线 MLO 与本主题无关；坞 HDMI 档在 Mac 上仅 4K30。
- **缺口**：① 头显中实际看到 Windows 桌面的截图/视频缺失（验收核心）；② Windows 侧枚举分辨率/刷新率（如 LG 显示器 HDMI 2560×1440@60）与头显读到的输入未记录；③ 坞实体输入切换键/DP/HDMI/全功能 C 组合的正确操作未走通；④ 若硬件条件不具备，需明确列出所需线材/操作与已做只读诊断（验收允许此降级）。
- **补做方案**：1) 先产出 Windows 接线就绪清单（DP 线优先接坞 DP_IN 与 RTX DP 口；或 HDMI；全功能 C 需显卡/主板支持 DP Alt）；2) 用户在 Windows 侧与坞实体键切换输入，Windows `dxdiag`/显示设置记录枚举；3) 头显进入外接显示/投屏模式确认看到 Windows 桌面，截图/录屏拉回脱敏归档；4) 记录分辨率/刷新率与卡顿；5) 若缺线，列采购/替代方案与只读诊断结论。
- **建议执行者**：用户操作 Windows 硬件与坞切换（Agent 无法触达该主机）；Claude/Haiku 写 runbook 与清单；Codex 或 Claude 经头显只读核验画面。

### P10 官方拓展坞完整接口与实测用法沉淀为仓库专章

- **出处**：CODEX#8、#18、#20、#22；AGY#21、#61、#79；INTENT_MAP E4.5、F7、R1。
- **证据（仓库只读核对）**：素材已分散存在——`PITFALLS_AND_HARDWARE_BUGS.md` §3.4 拓展坞 USB-C/DP_IN/HDMI 避坑、`MAC_THREE_DISPLAY_FIELD_REPORT.md` 接线与刷新率数据、`MAC_DISPLAY_CHECK.md` 诊断命令；但 `docs/` 下无拓展坞专章（无接口标注图、无完整接线矩阵、无切换步骤、无各口带宽/刷新率上限表）。任务明确要求内容来自本机实测与公开官方资料，不搬运内部知识库原文/链接/同事聊天（R1 红线）。
- **缺口**：专章交付物缺失；3 个 C 口（C-to-C 连头显主机、充电、全功能 Type-C 显示）、DP、HDMI、实体输入切换键的标注与 Mac/Windows 推荐组合未系统化；与三屏报告/显示检查文档的交叉链接未建。
- **补做方案**：1) Claude/Haiku 起草 `docs/DOCK_AND_DISPLAY_GUIDE.md`：接口标注（用文字/自制示意图，不用内部截图）、接口表（用途/带宽/实测刷新率上限/供电）、Mac 与 Windows 推荐接线组合、实体切换步骤、实测矩阵（引用 P07/P09 结果，未测标待测）、避坑与排障；2) 与 MAC_THREE_DISPLAY_FIELD_REPORT、MAC_DISPLAY_CHECK、PITFALLS §3.4 双向链接；3) 过 zero-leak 与事实审校后开 docs-only PR。
- **建议执行者**：Claude 泳道（Haiku 起草 + Sonnet 事实复核），无需设备授权即可先成稿，实测格待 P07/P09 窗口回填。

### P11 Mac 经雷电5/USB-C 直连（或经官方坞）稳定识别为 PICO Space Pro，PICO 互联保持最新；仓库写明拓扑与「识别不到」排障

- **出处**：AGY#1、#2、#3、#9、#10、#68、#79；INTENT_MAP E6.1、F7。
- **证据（交叉核查，现状稳定）**：本轮多次核查中 Mac 上 PICO 互联（PICO Connect）Mac 版与头显端 `com.picovr.picostreamassistant` 均为 20.6.7，USB 传输稳定枚举 `<SERIAL>`（USB 5Gbps），`system_profiler`/adb 均可识别；SKILL Phase 1 与 `docs/AGENT_ONBOARDING_PLAYBOOK.md` 第 45–49 行有开发者模式/ADB 开启步骤；公开仓 `Boulea7/pico-space-pro-kit` PUBLIC、v0.3.0。但仓库无完整接线拓扑图（Mac→计算节点→眼镜、Mac→坞→头显两种）与「识别不到」的分步排障（换线/换口/重装 Hub/拔插恢复/系统报告核对），验收要求的「按文档操作在多次拔插后可重新识别」无留证。
- **缺口**：① 拓扑文档与排障 runbook 缺；② PICO 互联版本/头显固件/核验日期的基线记录散落在三屏报告；③ 多次拔插/重启后恢复的结构化验证未归档；④ 「计算节点」（用户拓扑中的中间计算设备）角色与接线需按实际拓扑如实画清。
- **补做方案**：1) 新增 `docs/CONNECTION_TOPOLOGY_AND_TROUBLESHOOTING.md`：两种拓扑图（文字/Mermaid 或自制示意图）、线缆要求（全功能数据线/雷电）、PICO 互联安装与版本核对、识别不到的决策树（系统报告→adb devices→换线换口→重装/重启 Hub→头显授权→macOS 本地网络权限）；2) 做 3 次拔插/重启恢复演练并记录；3) 文档标注版本与核验日期，不写序列号。
- **建议执行者**：Claude 泳道写文档 PR（Haiku 整理、Sonnet 复核）；Codex 复核版本与命令事实；拔插演练需用户配合或授权。

### P12 无「无线调试」开关固件上打通无线 ADB 并封装一键 CLI：收尾验收留档、断线保活、Layer-2 降级与代码缺陷

- **出处**：AGY#5、#23、#60、#61、#69、#71；CODEX#9；INTENT_MAP E3.2、A1.9、A1.2。
- **裁决**：原自评 done_well 经怀疑论复核 **upheld=false**；主路径真实但验收未闭环，列必须补做。
- **证据（独立复真部分）**：`adb tcpip 5555` 后 LAN `<HEADSET_LAN>:5555` 与 tailcat 环回 `127.0.0.1:15555` 双无线传输在线；经两路 `adb pull` 同一 pid 文件 md5 一致；`spacepro wireless status/doctor --json` 全 ok（8 项）；`go test ./internal/wireless/...` 通过；UsbFfs reverse 防护属实；根因现象复现：`WIRELESS_DEBUGGING_SETTINGS` Action → No activity found，`adb_wifi_enabled=0`、`service.adb.tls.port` 空、`adb mdns services` 空。
- **缺口（反驳成立项）**：① 验收明文「留存命令与输出」的仓库内验收 transcript 不存在（证据散在 /tmp 与 Codex 会话日志）；② 需求点名的 Layer-2 TLS/mDNS/`adb pair` 从未在本机闭环（tls-enable 的写设置从未执行，配对码需头显 UI），但 WIRELESS 文档矩阵把 Layer 2 写成可用层；③ 「断线重连」只有手动 `up`，无常驻 `adb connect`/reverse 保活——核查中误杀 adb server 后 8 条 companion reverse 未自动恢复（仅 GazeDrop 自建 9499→24997）；doctor 不检查 reverse 齐全性；④ 新发现真机缺陷：`tls_status.go` 用 gawk 专有 `strtonum` 解析 /proc/net/tcp，设备 toybox awk 报 undefined function 且错误被吞，`listening_ports` 恒 null；⑤ 文档组件名错误：`Settings$DevelopmentSettingsDashboardActivity` 实测 No activity，应为 `Settings$DevelopmentSettingsActivity`；⑥ 物理拔线终验无仓库留证；⑦ 最新加固只在 OPEN PR #1 分支，CI 曾 pending。
- **补做方案**：1) 修 `tls_status.go` awk 可移植性（改用 `ss` 或十六进制转换）并加单测；2) 新增 `spacepro wireless up --watch` 或用户级 LaunchAgent 保活循环（10–15s 检查 15555/LAN transport，缺失则 connect 并按期望集合重绑 reverse，严格只对无线传输），doctor 增加 reverse 端口齐全性与传输归属校验；3) 文档勘误组件名并把 Layer 2 明确降级为「本固件未闭环备选」，补 2026-12-04 否定探针结论；4) 新增 `docs/WIRELESS_BOOTSTRAP_ACCEPTANCE.md` 归档脱敏命令+完整输出（含双路 pull 哈希、doctor/status JSON、拔线后 devices/shell/pull）；5) 授权窗口闭环 Layer 2（probe --launch 需用户同意打断前台、头显点配对、adb pair）或正式放弃并写根因；6) 等 PR #1 CI 绿、重建 bin、拆分无线相关提交经人工评审合并。
- **建议执行者**：Codex 主会话续做（持有上下文与 PR 分支，是该文件单一写入者）；Claude 可在独立分支提保活/awk 修复与验收模板 PR 交叉评审；Layer-2 配对与物理拔线需用户在场。

### P13 无线各项能力对齐有线（ADB/SSH/文件/安装/投屏/截图录屏）：六能力对比表、CODEX#26 三选一结论与双模式成套验收

- **出处**：AGY#56、#57、#60、#69、#71；CODEX#9、#26；INTENT_MAP E3.1、E3.3、E3.4、DoD#8。
- **证据（交叉核查）**：无线栈此刻全链路在线并经实测（双 transport ADB 同输出、`ssh spacepro` 密钥登录、13342 投屏端口、tailcat/sshd 常驻、无线通道 `pm list packages` 280 包）；文件传输有 GazeDrop 双身份 14.9MB ZIP/2.9MB PNG 双向 SHA-256 一致的强证据（偏应用层）；但仓库无「有线 vs 无线」六行×两列对比表与选型推荐，CODEX#26 三问（无线还是有线好、有线走坞全功能 USB-C 还是 HDMI）无书面回答；同一组六操作双模式各跑通留证未成套（install.jsonl 无 transport 字段，12-04 装机走 USB；截图录屏无无线 Agent 采集验收）；弱网/断连演练与冷启动恢复未做；5.8GB QA 证据在仓库外未脱敏入库。
- **缺口**：① `docs/WIRED_VS_WIRELESS_PARITY.md`（矩阵+延迟/帧率/稳定性/带宽/场景+明确推荐）缺失；② 双模式 parity 验收（同文件 push+sha256 回读、smoke APK 安装、动态卡 90s 采样、截图录屏拉回）未执行；③ 弱网（断 Wi-Fi/切 AP/限速丢包）恢复时间与冷重启恢复无记录；④ 证据未按 DoD#11/F5 入库；⑤ Mac 缺 `pico-cli`（见 W01）、Mac→头显 9499 TCP 不通原因未定位。
- **补做方案**：1) Claude 立即在独立 worktree 写对比文档，数据只引用已实测证据并标证据等级，缺测标「待测」，给出有条件推荐（日常 Agent/ADB/SSH/三屏办公以无线 tailcat 桥为主线；高码率 PCVR/比赛级/弱网用 USB；坞 HDMI 不满足 4K60，USB-C 档为三虚拟 4K90 办公形态，原生 DP 待 P07）；2) Haiku 对 QA 目录做脱敏 manifest（路径/时间/结论/哈希，不搬大文件），关键 JSON 摘要入 `docs/evidence/`；3) 授权 30–45 分钟窗口由 Codex 跑 `spacepro wireless parity-check --json`（待实现）双 transport 六能力探针；4) 弱网/冷恢复演练并记录；5) 排查 9499 监听但 Mac 不可达（绑定接口/AP 隔离）。
- **建议执行者**：Claude 成文与证据索引（现在即可）；Codex 实现 parity-check 并执行设备验收；用户给窗口。

### P14 头显 FlClash 安装与 Mac 分流规则/节点配置同步：可复现生成链路、端到端验证、回滚与卫生收尾

- **出处**：AGY#38、#57、#60；INTENT_MAP A2.2；W14；关联 T35 与同目录 `FLCLASH_SYNC_ANALYSIS.md`。
- **证据（已核实，状态较核查包有更新）**：头显 `com.follow.clash` 0.9.5 已装；设备 `/sdcard/Download/FlClash-Sync/HomeStudio-SpacePro.yaml`（28,787B）与 Mac 运行配置经 yq 逐段比对：83 条 rules、rule-providers、proxy-groups 完全一致，节点内联；03:20–03:29 实测 VPN TUN 上线（tun0 198.18.0.1/30、fake-ip、DoH），头显 curl 国内出口北京联通直连、cloudflare trace loc=US/LAX，google/youtube 200，`spacepro wireless flclash probe` 返回 200+TLS 验证；FlClash TUN 与 spacepro-sshd:2222/tailcat 三隧道实时共存（唯一活跃 VpnService 是 FlClash，Tailscale App 停止）。**本泳道 `docs/handoff/FLCLASH_SYNC_ANALYSIS.md` 已于 03:57 落库**，给出失败根因（SAF 无法浏览 Android/data 私有暂存 + Android 三次首次人工触点：免责声明/导入确认/VPN 授权）、最少点击路径（adb reverse 环回一次性 HTTP + `clash://install-config` deeplink）与 `spacepro net flclash sync/status/rollback` 设计。
- **缺口**：① 主仓无 `scripts/sync-flclash-profile.sh` 编译/parity 校验链路（83/83 一致性目前靠手工 yq）；② CLI stage 私有目录路径未实际使用（`private_staging=none`），Codex 03:29 提交的签名 picker 辅助包 `dev.spacepro.privateprofile.qa` 未安装、端到端未验证；③ 三次人工触点后的正式导入/规则命中逐条核对（rule_selection 仍 unobserved）、DNS 泄露多解析器测试、重启 always-on 持久性未做；④ 无授权/回滚 runbook（无 uninstall 对应、`always_on_vpn_app=null`）；⑤ 含真实节点密钥的 YAML 明文留在头显共享 Download（有存储权限应用可及），验收后应删除或迁私有路径；⑥ 安装脚本源指向 `concord-net/FlClash` 镜像而非上游 `chen08209/FlClash`，签名/来源链虽核查为同构建镜像但流程上应补校验；⑦ 分析文档目前只在 Claude 泳道，未进主仓/PR。
- **补做方案**：1) 按 FLCLASH_SYNC_ANALYSIS 实现 `spacepro net flclash sync`（导出 Mac homestudio 策略区→编译自包含 YAML、剥离桌面路径、`mihomo -t` 校验、yq 断言 parity→备份→环回 deeplink/SAF/picker 投递→等待人工触点→probe+curl 矩阵）与 `rollback`（停 VPN、清 always-on、恢复备份、可选卸载）；2) 授权窗口由用户在头显完成三次点击并复跑分流/DNS 矩阵；3) 验收后删除共享 Download 明文 YAML；4) 补 APK 签名/SHA 校验与来源说明；5) 把分析文档与脚本经 PR 合入主线（与 Codex 的 `wireless flclash` 子命令收敛复用，避免两套）。
- **建议执行者**：Claude 泳道实现脚本/CLI 与文档 PR（Haiku 扇出）；Codex 协调设备窗口与主树 flclash 代码边界；用户完成头显人工触点并授权清理/回滚。

### P15 Tailscale 与 Tailcat 双栈收口：官方 Tailscale 登录决策、设备端守护保活、主机 doctor 自愈、fleet 原生集成

- **出处**：AGY#25、#37、#57、#60、#73；INTENT_MAP A2.1；关联 T35、T64。
- **证据（已核实）**：Tailcat 是实际主通路且双侧一致——设备 `tailcat`（PID 14873，PPID=1）以 `serve ... ssh,files,perf,2222,5555,3342` 运行，`--allow` 仅授权 Mac 客户端单个 nodekey；设备 tailcat 二进制 sha256 与仓库 `bin/tailcat-linux-arm64` 完全一致；Mac LaunchAgent `com.boulea7.spacepro-wireless` KeepAlive 托管 `tailcat forward` 监听 127.0.0.1:{15555,12222,13342}；`ssh spacepro` 端到端成功；fleet 链路实测可经同伴 Mac 手工三级跳转（fleet→Homestudio 体系→`ssh spacepro`）。Android16 幽灵进程上限已解除（`max_phantom_processes=2147483647`）。官方 Tailscale APK 1.104.7 已装、VPN 授权过一次，但进程不在线、无 tailscale0、未出现在 Mac tailnet 对端；Doze 白名单仅商店/PicoCast 与 system 段 `com.android.shell`；无设备端 guard、无 Mac 定时 doctor/repair；`ssh-smart-connect` 无 spacepro peer；`bin/SHA256SUMS.txt` 漏收 tailcat；设备运行的 spacepro-sshd 哈希与仓库当前产物不一致（旧 v0.2.0 dirty 构建，尺寸同）。
- **缺口**：① A2.1 字面要求的 Tailscale 入 tailnet 未完成（需用户账号授权，且与 FlClash 争单一 VpnService）；② 重启/查杀后设备端 sshd/tailcat 不自启（无 init.rc、无 guard），冷启动恢复未演练；③ 无指数退避守护与 Mac 侧周期 doctor+幂等 up 的 LaunchAgent；④ Doze/phantom 监控开关未完全落地（`settings_enable_monitor_phantom_procs=null`）、白名单未显式覆盖；⑤ fleet 集成是手工三级跳，无 `ssh-smart-connect` peer/ProxyJump 文档与多 fleet key 授权；⑥ 部署台账（版本/哈希/日期/链路结果）与 SHA256 清单不全。
- **补做方案**：1) 请用户拍板 Tailscale 主备：方案 A 授权登录同一 tailnet 并验收 `tailscale status`/`tailscale ping`/经 100.x 的 adb+ssh（注意与 FlClash 互斥）；方案 B 正式选定 tailcat 为无 root 主通道，文档把 Tailscale 标为可选互斥备用并如实记「已装未登录」；2) 新增 `scripts/spacepro-guard.sh`/`spacepro wireless guard`（设备端 setsid，30–60s 检查进程/端口，指数退避拉起，日志轮转）与 Mac `com.boulea7.spacepro-wireless-doctor` StartInterval=300（doctor+幂等 up，USB 全量/环回恢复/Layer2 兜底）；3) 补 phantom 监控设置与 Doze 白名单核验；4) fleet：备份后给 `ssh-smart-connect` 增 spacepro peer 或 peers.conf 覆盖，SSH 经 ProxyJump 到 Homestudio 的 12222，为每台 fleet Mac 生成独立 key 并加入头显 `--allow`（多 allow，不放宽任意 peer），在同伴机只读复验；5) SHA256SUMS 补 tailcat、重新部署与仓库一致的 sshd 或记录构建对应；6) 写部署验收台账与重启恢复 SOP。
- **建议执行者**：Claude 做 fleet 集成、guard 脚本与文档 PR（低冲突、可离线开发+go test）；Codex 在主树 wireless 工作流内承接设备 guard/doctor 代码；Tailscale 登录与重启演练需用户授权窗口；T64 密钥轮换另需授权。

### P16 麦克风抢麦/静音外部麦的中英文官方反馈材料：成稿、脱敏、提交状态与授权链

- **出处**：AGY#71；INTENT_MAP E2.4、F2、R3。
- **证据（仓库核对）**：最高质量的反馈条目已在 `docs/PITFALLS_AND_HARDWARE_BUGS.md` §1.1（现象/机理/复现/版本/英文 Official Fix Request 三条/缓解与一次恢复数据），但它是工程缺陷库条目，不是可直接提交的中英文反馈包；无独立草稿文件、无发送回执、无工单跟踪。唯一实际外发的是第三屏邮件（P08），且其发送前预览确认在 trace 中无记录（与 R3/C7「发出前给用户看预览」自设条件有程序瑕疵）。
- **缺口**：① 中英文反馈草稿（复现步骤、版本矩阵、日志/证据清单、期望修复）未从 PITFALLS 抽成可提交件；② 证据附件（settings.json 脱敏片段、CoreAudio 状态、恢复波形）未打包；③ 提交渠道与状态（service@picoxr.com / pico_connect 开发者渠道 / developer 工单 / Lark 企业渠道边界）未登记；④ 外发授权链与预览流程未闭环。
- **补做方案**：1) 在 P17 反馈包内产出 `02_麦克风抢麦_中英反馈.md`（中文正文+英文摘要，含六要素与脱敏证据索引）；2) 跑扩展脱敏扫描（手机号/个人邮箱/序列号/IP/密钥/内部链接）；3) 呈用户预览，明确渠道与收件人，获明确授权后由用户本人或 Agent 发送，发送后写回执与防重标记、登记工单；4) 不触碰公司内部材料（R1）。
- **建议执行者**：Claude/Haiku 起草、Sonnet 六要素审校；用户预览并授权/本人发送；Codex 可提供设备侧日志补充。

### P17 把连接/网络/串流/拓展坞/三屏/麦克风问题整理成成套 PICO 官方反馈包 + 体验报告 + QA 复测文档

- **出处**：CODEX#18、#27；AGY#71；INTENT_MAP E5.3、F4、R1、R3。
- **证据（交叉核查）**：素材扎实但交付物未成型：无 `docs/feedback/` 或同类包目录、无三份成稿、无提交清单；问题素材分散在 PITFALLS（§1.1 麦、§2.1 UsbFfs、§2.2 本地网络墙、§2.5 WiFi 坑、§3.4 坞、§3.5 光流禁令）、MAC_THREE_DISPLAY_FIELD_REPORT（三屏/HDMI/MLO+4 条官方问题+8 用例 QA 表）、WIRELESS、CAST_SAMPLE_CHECK 与仓库外 QA 评审稿；8GB 证据目录含家庭 WiFi 密码片段、个人邮箱、会话日志，组装时只能取脱敏摘要；含最新文档的内容只在未合并 PR #1 分支，origin/main 缺三份关键文档；GitHub 仓 0 issue。
- **缺口**：① 统一问题登记表（约 12 条，每条六要素：编号/域/现象/复现/版本环境/证据/官方建议/状态）；② 官方反馈文档、第一人称体验报告、统一编号 QA 复测文档三份成稿；③ submissions/ 草稿（全部标 DRAFT-待授权）与已发邮件登记/防重；④ evidence-index（只索引脱敏 JSON/截图/视频清单，媒体不入库）；⑤ 包级脱敏签核；⑥ 开源落地与 PR #1 拆分合并。
- **补做方案**：1) Claude 泳道新建 `docs/feedback/pico-official-2026-12/`（README 索引+01 反馈文档+02 体验报告+03 QA 复测+submissions/+evidence-index）；2) Haiku 按五个问题域并行起草条目，Sonnet 对照 INTENT_MAP 逐条验收六要素；3) 跑 zero-leak + 扩展正则扫描；4) 可公开通用经验以 `docs/PICO_FEEDBACK_PACKAGE.md` 落仓开 docs-only PR；5) 整包呈用户预览后再决定发送（优先麦克风一条，网络/HDMI 可合并第二封）；6) 推动 PR #1 拆分评审使 main 拥有三屏/QA 文档。
- **建议执行者**：Claude 工作流主责（Haiku 大扇出）；Codex 提供事实复核与 PR 合并；用户预览与外发授权。

### P18 收口单一《实测能力清单》：ADB/权限/内置 Linux CLI/SSH/数据边界/可装软件范围，逐条带版本日期三态标注

- **出处**：AGY#3、#5、#23、#30；INTENT_MAP E6.2、A2.3；关联 W15–W20。
- **证据（核查包评 partial，接近 done）**：知识主体质量高且今日逐条复现一致——`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`（固件基线、权限保护级矩阵、8 个厂商诊断二进制、AVF/Gunyah 边界与 Microdroid 重启负例）、`WIRELESS_AND_NETWORKING.md`（SSH/tailcat）、`APP_FUNCTIONS_CATALOG.md`（14 包 294 项）、`OS6_APP_EXPLORATIONS.md`（国区 395 商品）、`docs/research/claude-sweep/pico-official-dev.md`（证据分级）；今日实测 `/system/bin` 439 条目、toybox 210 applet、279/280 包、47 三方、3 禁用；shell 组与数据边界（logcat/sdcard 可读、Android/data 67 项可列举、/data/data 拒绝、run-as 仅限 debuggable 自装）；SSH 端到端 OK；zero-leak 通过。
- **缺口**：① 缺验收要求的单一 `docs/CAPABILITY_INVENTORY.md` 统一入口（知识散在 9+ 处）；② 无逐条「固件/Hub 版本+实测日期+已实测/仅文档/未验证」三态标注与统一图例；③ CLI 工具盘点不全（缺基础 Android/Linux CLI 面 OK/NO 矩阵；需澄清「内置 Linux」实为 Android+Toybox，SSH 是自部署静态 Go 而非系统自带）；④ 缺带日期的 pm/ip/工具盘点探针产物；⑤ 数据边界矩阵未成文；⑥ 原生无线调试否定结论未回写（见 P12）；⑦ SKILL Knowledge Deep-Dive Map 未链四篇核心文档；⑧ 固件串号小不一致（incremental 20261128140327 vs 文档另一串 202611281415）需注明属性来源。
- **补做方案**：1) 新建 `docs/CAPABILITY_INVENTORY.md`（基线表+主矩阵：能力域/入口命令/输出摘要/三态/版本/日期/证据链接，覆盖 ADB 开启、shell 身份、tcpip、tailcat、L2 否定、CLI 矩阵、AVF 边界、静态载荷、SSH、数据边界、XR 权限、包与关键版本、开发栈、侧载实证、root 边界、脱敏规则）；2) 扩展 `scripts/spacepro-probe.sh` 为纯只读能力探针并落 `docs/probes/2026-12-04-capability-probe.txt`；3) README 索引与 SKILL Deep-Dive Map 补链；4) 回写 WIRELESS Layer 2 否定结论与 INTENT_MAP 状态；5) 跑 zero-leak 与自检后开 PR。
- **建议执行者**：Claude 泳道直接接手（证据已采齐，Haiku 批量整理+Sonnet 复核即可，不需重新探索/设备操作）。

### P19 提升头显原始物理帧率：面板/应用渲染/投屏采集三层基线与可验证优化

- **出处**：AGY#27；INTENT_MAP E1.8。
- **证据（partial）**：面板层实测最完整：内置屏模式表 7104×3840@72（唯一全分辨率）与 8320×2176/4160×2176 @72–90 1Hz 步进，supportedRefreshRates=[72…90]，DFPS 在 72/90 间动态切换（两次观测分别 72 与 90），硬件/固件封顶 90Hz 无 100/120；`XR_FB_display_refresh_rate` 扩展实机存在；核查现场 Thermal Status=3(SEVERE)、CPU7 98.9°C、loadavg 30+、MemAvailable 约 714MB、swap 用 7.1GB，高压下回落 72。渲染层基本空白：旗舰 neon-coaster-xr README 自认「Sustained headset frame rates have yet to be measured」，无 Perfetto trace 归档（`spacepro xr perfetto` 从未跑出产物）；采集层只有 Mac 编码端零散数据，无头显逐屏呈现帧率。优化 A/B（锁 90、性能模式、ETFR/自适应分辨率、编码 30/60）完全未做。
- **缺口**：① 无 `docs/FRAME_RATE_BASELINE.md` 三层基线与 E1.8 跟踪；② 典型应用渲染 FPS/帧时间/jank/GPU 降频基线缺；③ 三屏 RemoteDisplay 逐屏呈现时间戳缺；④ 优化前后对比与「硬件上限 90」结论未入库；⑤ 现场非干净基线（三屏+高热+并行）。
- **补做方案**：1) Claude 实现 `spacepro xr display-fps --watch <秒> --json`（循环解析 dumpsys display/SurfaceFlinger FPS 与 missed 差分 + thermals/load/mem）并写测量协议文档；2) 用户给 15–30 分钟窗口，在桌面空闲/display-cadence 三屏/neon-coaster 高速段三场景各采 60–120s；3) 对 neon-coaster/echo-garden/orbitcourier 跑 Perfetto FrameTimeline（需授权 trace 写入）或加 rAF FPS HUD 构建；4) A/B：XR_FB 请求 90、ETFR 比例 1.0/0.8/0.6、热状态对比、采集 30→60；5) 结论入库并把「手动锁帧/性能模式入口/逐屏计数器」追加官方反馈（P17）。
- **建议执行者**：Claude 做工具与文档（只读为主）；Codex 承接应用侧 FPS 日志/锁帧代码与设备窗口；用户给测试窗口并授权 Perfetto/装 HUD 构建。

### P20 家庭 WiFi 握手仅约 1200Mbps 的优化：根因、前后对比与头显实测吞吐

- **出处**：CODEX#18、#22；INTENT_MAP E5.2、R2；关联 T31。
- **证据（partial，未执行优化）**：家庭为小米 Mesh 三节点（国行 CN、无 6GHz 射频；头显关联书房 BE10000 Pro RP04，2.4+5.2+5.8 三射频、MLO 启用、有线 Mesh 回传）；头显 17 样本 ch44(5220) ACTIVE RSSI -19~-23、rx PHY 1441–2401/tx 1297–2593 波动，ch149(5745) ACTIVE 但 rx/tx 恒 0；顶层 WifiInfo 仍报 2412MHz/154–286Mbps 的 2.4G 摘要歧义；`spacepro wireless status --wifi-only` 分链解析可用。同 AP 旁证：M1 Max 80MHz 恰 1200 档（对应用户「约 1200」印象）、Mac Studio ch44 160 为 1921–2401、Windows MLO 4323.6 PHY 但 LAN 四流实测仅 1007–1042Mbps/重传 14.6%；Mac 自带 iperf3 3.8.1，头显无 iperf；无任何路由器写配置/备份/回滚记录，Codex 明确「不改网络」。
- **缺口**：① 优化未执行（拆 SSID/锁信道频宽/MLO 双 5G 策略），无前后快照；② 头显从未做受控吞吐（唯一性能数据是 5 个 ICMP 包 avg 3.44ms）；③ 「1200」根因未定性（早期 80MHz 单链 1201 档 vs 顶层 2.4G 摘要）；④ ch149 零速率原因、DFS 雷达事件、Mesh 回跳速未查；⑤ 无采样/bench 工具与专项报告；⑥ 中国 160MHz 块 ch36–64 含 DFS 52–64 的约束未写入本机 runbook；⑦ 私有提示/会话日志中的 WiFi 密码明文建议清理（T64）。
- **补做方案**：阶段 A（Claude 零副作用）：把 `urgent-wireless-mlo.py` 产品化为 `spacepro wifi sample`（60–120s 分链时间序列脱敏）+ `spacepro wireless throughput`（Mac iperf3 服务端 + 头显静态 Go netbench/iperf3 部署，TCP 单/四流+600Mbps UDP，输出 JSON 数据卡，写操作 --confirm）；路由器只读快照复用小米 LAN API 与 `~/home/current/network-check` 工具。阶段 B（授权窗口，建议 Codex 或用户后台操作+Agent 核验）：先导出路由器配置备份；拆 2.4/5G SSID（关闭双频合一），5.2+5.8 保留 MLO；争取 ch44 稳定 160（DFS 退避则锁非 DFS 80MHz ch44 或 ch149）并让 ch149 实际承载；每步采样+iperf 前后对照，目标 MLO 聚合稳定 ≥3000、ch149 非零；异常按备份回滚。阶段 C：新增 `docs/WIFI_RATE_OPTIMIZATION_REPORT.md`（脱敏）并更新 PITFALLS §2.5。
- **建议执行者**：Claude 做工具/报告骨架（现在）；Codex 主会话持小米 API 上下文执行授权网络变更（共享网络单一写入者，避免与 FlClash 同时改网络）；用户授权窗口、本人在头显 UI 重连输密码、决定 SSID 策略。

### P21 6GHz（WiFi 7）无线串流实测：当前环境硬件/法规限制结论与海外合规验证路径

- **出处**：CODEX#18、#22；INTENT_MAP E5.1；关联 T31。
- **证据（partial，限制已查实）**：三重限制独立证实——头显为 CN 工厂变体（`ro.pxr.factory.config.countryCode=CN`，`dumpsys wifi` 驱动 `SupportedChannelListIn6g[]` 为空、`mCountryCodeFromDriverCN`）；国行小米 BE10000 Pro 无 6GHz 射频（2.4+双 5G）；大陆 Wi-Fi7 型号核准信道仅 2.4/5GHz，6425–7125 划分 IMT/5G-6G。PICO 官方群口径：国行 WiFi6E 不支持 6GHz、出国也不可用，海外版支持。Claude 泳道 `docs/research/claude-sweep/bili-space-pro.md`（已在 `claude/takeover-board` 分支）普查 260+ 视频纠偏：用户记忆中的「6GHz/600Mbps」案例实为官方无线 H.264 600 上限口径与 B 站 Lousik 5GHz/160MHz、H.264 补丁解限 1950Mbps 案例的混合；无 Space Pro 6GHz 专项实测；第三方基线 300Mbps HEVC 无线总延迟约 22ms。当前 ch44 160MHz PHY 2401 已对应官方 600 档目标，同 AP 其他客户端可持续 1.0–1.1Gbps。
- **缺口**：① 头显 600Mbps 受控负载与串流码率/帧率/延迟/清晰度 A/B 未做（与 P13/P20 共用窗口）；② 6GHz 真实验证的前置条件与 step-by-step 方案未入库（海外版头显+6GHz AP+合规地区）；③ 「用户路由器支持 6GHz」是把 WiFi7 与 6GHz 混为一谈的纠偏未进主文档结论；④ bili 调研在 Claude 分支未合流 PR #1/main；⑤ 国行 6GHz 是射频缺失还是 CN 地区码隐藏，空信道表不能单独区分，需官方书面确认。
- **补做方案**：1) Claude 新增 `docs/WIFI7_STREAMING_VERIFICATION.md`（三路线：A 现环境 5GHz WiFi7 冲 600 档可立即验证；B 1950 第三方解限仅风险实验并注明 PicoStreamingSet 仓库 404/延迟发热条款风险；C 真 6GHz 前置条件与法规），cherry-pick bili-space-pro 结论开 PR；2) 实现 stream-doctor/throughput（同 P20）；3) 授权窗口做 5GHz 600 档有线/无线 A/B 对照表；4) 把「国行 6GHz 射频/地区码」列入给 PICO 反馈工单（P17）要求书面确认；5) 真 6GHz 待用户决策海外设备/AP/地区。
- **建议执行者**：Claude 文档合流与工具；Codex 设备 A/B；用户决策 6GHz 硬件路径与授权。

### P22 无网/离线模式能力边界：三场景实测矩阵、离线入口、路径勘误与冷测

- **出处**：AGY#71；INTENT_MAP G12；关联 `docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`、`docs/SM8850P_OFFLINE_BENCHMARKS.md`。
- **证据（partial）**：两篇离线文档已在 origin/main（v0.3.0），`internal/offline` 有只读 probe/tunnel/sideload 与测试，`scripts/offline-llm-pack.sh`（796 行 SHA 校验）与 HoloVoice 离线翻译脚本可运行；端侧离线 AI 有真实历史验收（2026-12-03 `mt-verified.json` 中译英 895ms、`asr-verified.json` errors=0/9 段 partial/术语 3/4 命中；2026-12-04 断网签收 JSON）；今日实测 llama-server（HY-MT1.5-1.8B Q4，1.13GB 模型 SHA 吻合）127.0.0.1:8080 health ok、HoloVoice 五件套模型齐全；`spacepro offline probe --json` airgap_ready=true（含内核 NCM/RNDIS/AX88179/EXFAT/UVC、OpenCL/Vulkan、GMS=false）。但三场景矩阵不存在；OFFLINE 文档 5.4 冷测清单全空 checkbox；SM8850P llama-bench 性能表全「待真机实测」；文档主推 `/sdcard/Models/` 路径实际不存在，真实模型在 HoloVoice Android/data 与 `/data/local/tmp/holovoice-offline-mt-b12939`；飞行/旅行模式确切入口未文档化；系统应用（浏览器/文件/相册/播放器/商店/投屏）断网可用性未盘点。
- **缺口**：① `docs/OFFLINE_SCENARIO_MATRIX.md`（S1 断外网留 LAN / S2 飞行模式断 LAN / S3 仅 USB × 六类能力）缺失；② 三场景真机切换+每场景冒烟+S2/S3 重启冷测未执行；③ 矩阵采集脚本缺失；④ llama-bench 真实 tok/s/RSS 未补；⑤ 散落 QA 证据未脱敏入库；⑥ 模型部署路径两套工具分工未说明；⑦ 重启后 sshd/tailcat/llama 自启情况未记录。
- **补做方案**：1) Claude 在基于 origin/main 的独立分支写矩阵文档与 `scripts/offline-scenario-matrix.sh`（只读采集：adb/ip/connectivity/settings/包版本/ss/设备内 curl health/Mac 端口/forward/offline probe，输出 JSON+MD）；2) 脱敏归档 Dec3/Dec4 离线验收 JSON 摘要；3) 修正模型路径章节与离线模式入口（实测设置路径）；4) 约 30–45 分钟窗口由授权方逐场景切换跑矩阵+冒烟（USB shell、USB 环回 SSH、头显浏览器开隧道端口、HoloVoice 一句字幕/翻译、投屏一帧），S2/S3 各重启一次记录自启与一行恢复；5) 补跑 llama-bench CPU/Vulkan 填表；6) 开新 PR（不并入 Codex PR #1）。
- **建议执行者**：Claude 现在做文档/脚本/证据整理；设备三场景切换与重启需用户窗口，由 Codex 设备会话执行或 Claude QA 泳道在授权下执行，Claude 复核证据。

### P23 一键 root 工具：补备份/回滚/Go 命令树/完整指南/授权记录与离线测试；真机执行待当次授权且受官方解锁外部阻塞

- **出处**：AGY#29、#56、#61；INTENT_MAP E6.3、A1.2、R6。
- **证据（partial，工具骨架真实在 main）**：`scripts/spacepro-root-helper.sh`（189 行，check/flash dry-run，锁定态与 green 状态强制 ABORT，Magisk 选 init_boot 槽位）随 975d6e2 进 origin/main；`spacepro system root-check`（`internal/system/root_sensors.go`，ReadOnly+JSON+`--require-unlocked` exit 6）有 FakeRunner 单测且 CI 绿；真机只读裁决 LOCKED/locked_retail（flash.locked=1、verifiedbootstate=green、debuggable=0、Enforcing、slot _b、Gunyah Protected VM）；锁定态跑 `flash --execute` 实测在 reboot/fastboot 前 ABORT；无任何 root 痕迹（无 Magisk/KernelSU/su），符合 R6。文档明确截至 2026-12 无 B3110 公开解锁工具/Token（社区工具仅旧 Neo 3/PICO 4）。
- **缺口**：① 无 backup 子命令（stock boot/init_boot/vbmeta/vendor_boot 提取+SHA256 manifest）；② 无 rollback/restore/A-B 切槽/EDL 救砖流程（验收明确要求回滚）；③ 固件检测不含 display.id/fingerprint/安全补丁/incremental 与镜像版本匹配；④ 无 `docs/ROOT_GUIDE.md`（适用版本/前置/备份/补丁制作/刷写/首启验证/回滚/保修变砖风险/授权记录）；⑤ Go CLI 无 root backup/plan/flash/rollback 编排与 RequireConfirm 门槛/MCP 只读拦截/授权审计 jsonl；⑥ shell 无 fake adb/fastboot 表驱动测试，CI 只 bash -n；⑦ 质量隐患：KernelSU 分支固定目标 `boot${slot}` 而本机有 init_boot_a/b，GKI 现代补丁可能落 init_boot，刷错有变砖风险；多 transport 下 `make root-check` 直接 more than one device 失败；⑧ 工具随巨型混合提交直接进 main 无 PR/评审；⑨ 端到端 root 的解锁环节依赖 PICO 官方工程通道，仓库无法独立交付。
- **补做方案**：1) Claude 在新 worktree/分支 `feat/root-lifecycle`（基于最新 origin/main）实现 `internal/system/root.go` 命令树（inspect/backup/plan/flash/rollback），flash 前强制备份 manifest+固件匹配+RequireConfirm 风险文案（非 TTY 无 --confirm exit 4）+写 `~/.local/share/spacepro/root-actions.jsonl`；2) root-helper 收敛为薄封装并修 KernelSU init_boot 选择、多设备 ResolveClient；3) 新增 `docs/ROOT_GUIDE.md`（中英摘要）与授权模板；4) Go 表驱动测试 + `tests/root-helper/` fake 工具离线模拟接入 CI；5) 开 PR 经 code-review 多视角审查；6) 真机任何 flash/rollback 等用户当次授权；解锁政策由用户向 PICO 官方/开发者渠道确认（注意 R1 公司材料边界）。
- **建议执行者**：Claude 泳道主责（离线可完整交付，Haiku 写测试/文档）；Codex/主会话评审合并；用户决定是否推进解锁并给当次授权。

### P24 AGY#41/42 头显自动重启归因：建立崩溃/重启日志只读采集与归因方法

- **出处**：AGY#41、#42；INTENT_MAP E1.9。
- **证据（交叉线索，证据不足）**：已确认一次重启与 Microdroid 实验强相关——`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md` 记录 `vm run-microdroid` 触发看门狗重启的负例；设备当前 uptime 约 27 小时、`ro.boot.bootreason=autoboot,charger`，开机时间窗（约 12-03 00:06–00:10）与该看门狗事件吻合；但 AGY#41/42 原始两次自动重启（12-02 会话期间）的 logcat/last_kmsg/重启原因未做系统归档，历史环形日志可能已轮转；排查与投屏/OBS/供电/线缆/拓展坞的关联无对时证据。
- **缺口**：① 无重启归因结论（或「证据不足」正式结论）与复现条件；② 无持久化崩溃采集方法（`/sys/fs/pstore`、`dumpsys dropbox`、`logcat -b crash`、`getprop sys.boot.reason`/`ro.boot.bootreason`、PICO dload/logcatch 目录的只读采集脚本）；③ 重启与供电/坞/投屏负载的关联未分析；④ 结论未写入缺陷库。
- **补做方案**：1) Claude 新增 `scripts/spacepro-reboot-forensics.sh`（纯只读：boot reason 属性、pstore/last_kmsg 列举与拉取、dropbox 崩溃条目、logcat crash/main 尾部、tombstones、PICO dload/logcatch 清单、uptime/热/电池），输出脱敏报告；2) 下次重启后第一时间在授权下采集；3) 对已有线索（Microdroid 看门狗）在文档中写明「已确认的一次重启原因」与 AGY#41/42 待采；4) 结论入 PITFALLS/BUG_REPORTS（P08/P17）。
- **建议执行者**：Claude 写脚本与方法文档（现在）；设备采集在下次重启窗口由 Codex/Claude 只读执行；不需用户主动操作，但重启本身需自然发生或授权。

### P25 头显「本地网络」列表看不到哈基米与 Antigravity 两个 Mac 端软件：局域网发现/mDNS/隐私权限/防火墙/监听排查

- **出处**：AGY#67；INTENT_MAP B8.1；关联 T45（GazeDrop NSD 发现）。
- **证据（交叉线索）**：同类局域网发现问题已有旁证——设备 `*:9499`（GazeDrop daemon）LISTEN 但 Mac 经 LAN `192.168.31.x:9499` TCP 连不通（同网段 ping/其他端口正常），原因未定位（绑定接口/AP 隔离/防火墙）；仓库文档已记录 macOS 本地网络隐私权限会对 Agent 静默造成 No route to host，并以 127.0.0.1 tailcat 桥规避；GazeDrop 正在做 NSD 发现+持久信任（T45）；Mac 伴随栈实际在跑（多个伴侣端口与 LaunchAgent）。哈基米/Antigravity 两个具体 Mac 软件的监听地址、mDNS 广播、macOS 防火墙/本地网络授权状态本轮未逐项核查。
- **缺口**：① 两个服务在 Mac 的监听（`lsof -i`/绑定 127.0.0.1 vs 0.0.0.0）、mDNS/DNS-SD 广播、防火墙与本地网络权限状态未盘点；② 头显侧发现列表的机制（mDNS/SSDP/手动 IP）与失败点未定位；③ 修复步骤（监听所有接口、mDNS 注册、macOS 本地网络授权、AP 隔离例外、改用 tailcat/ADB 环回）未文档化；④ 重启后复测与截图/连接记录缺失。
- **补做方案**：1) 只读盘点两个 Mac 软件进程/端口/监听地址/LaunchAgent/防火墙状态与 `dns-sd` 广播；2) 头显侧用 `adb shell` 查 mDNS/网络与 nc 探测各端口；3) 定位后给出修复（优先复用 tailcat 环回/ADB forward 做可达性，mDNS 作为局域网原生发现）；4) 写 `docs/LAN_DISCOVERY_TROUBLESHOOTING.md` 并与 GazeDrop NSD（T45）、Agent 客户端自动接入衔接；5) 重启复测留证。
- **建议执行者**：Claude 泳道做 Mac 侧只读盘点与文档（可立即）；头显探测经只读 adb；任何防火墙/监听/授权变更需用户授权；与 T45 GazeDrop 发现改造协调。

---

## 2. 做了但不够好（done_weak，缺口经怀疑论复核属实）

### W01 无线截图与录屏工具/CLI：业务产出真实且已用于 PR/Release，但指定 CLI 零真实端到端、主后端漂移、闭环脚本未入库

- **出处**：AGY#60、#73；INTENT_MAP F6。
- **已做好的部分（不否认）**：`internal/xr/inspect_capture.go` 实现 `spacepro xr capture-shot`（优先 `pico-cli capture screenshot --spatial --size 1920x1080`，失败回退 `adb exec-out screencap -p` 二进制安全写盘）与 `capture-video`（ffmpeg 拉 `127.0.0.1:13342/test.flv`，duration 1–300/CRF 校验，支持 gif/scale）；注册 MCP 工具与测试；v0.3.0 Release 资产含 darwin-arm64 二进制与 6 个 showcase MP4（字节数与 Antigravity 成片一致）；真实采集产物丰富——7 个应用 1920×1080 PNG、8 个 2560×1440@30 VR mp4（ffprobe 实测），并被 neon-coaster/gazedrop/holovoice/netsight/buffin/persona 等 PR 媒体与 Release 使用；历史闭环脚本 `record_buffin_vr4.mjs` 实现「系统录屏 App Function→CDP 驱动→拉取→删设备副本→ffprobe」全流程。
- **不够好的缺口**：① 全会话日志无一次真实（非 dry-run/桩）执行 `spacepro xr capture-shot/capture-video`，CLI 自身未完成端到端；② 实际产出 37 次空间截图所用的 `@picoxr/pico-cli`（mise shim）当前已不存在，此刻 capture-shot 会静默回退裸 screencap 4160×2176 整帧且忽略 `--spatial/--size`，文档承诺的 spatial FOV 不可复现；③ 视频 CLI 的 FLV 主路径今日媒体 404/无视频包，capture-video 不建立投屏会话；真正跑通的 screenrecord+pull+清理闭环只在仓库外一次性 .mjs/.sh，未入库、未被文档引用；④ 文档缺分辨率/时长限制表与清理章节（设备残留 12-02 两个录屏约 31MB、3 张截图）；⑤ 双传输在线时 ResolveDevice 优先 USB，而示例不带显式 `-s 127.0.0.1:15555`，与 UsbFfs 风险并存；⑥ 授权窗口的干净 CLI 验收采集未做。
- **补做方案**：1) 新增 `spacepro xr record`（或给 capture-video 加 `--backend screenrecord|system-recorder|flv`）：默认显式无线 serial 提示、`--out/--duration`（screenrecord 单段≤180s 自动分段）、默认 2560×1440、`--keep-device` 默认 pull+ffprobe 校验后删除设备副本、`--verify`（moov/duration）、`--preview-gif`；system-recorder 后端吸收 record_buffin_vr4.mjs 的 App Function 配方；走 Cobra/JSON/MCP 三层并补 FakeRunner 序列测试；2) 新增 `docs/CAPTURE_AND_EVIDENCE.md`（前置、一条命令、分辨率/时长表、两侧清理、PR/GAPS 标准流程、零泄漏）；3) 重装锁定 `@picoxr/pico-cli@1.0.0` 或让 adb 回退显式裁剪/标注 `backend=adb-screencap-raw`，不得冒充 spatial；4) 用户授权窗口用 CLI 本身完成 1 图+15–30s 录屏闭环并归档；5) 经授权清理设备旧媒体。
- **建议执行者**：Claude 泳道在独立分支做命令/文档/测试（不碰正在被 Codex 使用的头显）；设备端验收与清理等用户窗口并与 Codex 协调单一写入者。

### W02 SSH 通道一键自动化：通道现在可用且经实测，但卸载回滚缺失、IdentityAgent 修复假绿、自动化入口裸 ssh、授权门与版本一致性有缺陷

- **出处**：AGY#23、#25、#37、#56、#60、#71、#73；INTENT_MAP A2.1、A1.2、E1.9、R5。
- **已做好的部分**：`ssh -o BatchMode=yes spacepro` 实测成功（SSH_READY、uid=2000、同一内核串），清环境后仍成功（Keychain 供口令）；静态服务端 `cmd/spacepro-sshd/main.go`（710 行，纯公钥、持久主机密钥、PTY 回退、direct-tcpip/tcpip-forward）有测试；一键链（one-click-setup.sh 746 行带 confirm/dry-run、bootstrap-ssh.sh、bootstrap-wireless-kit.sh、Go bootstrap/bridge/doctor）、文档（WIRELESS Layer3/4、PITFALLS §2.4、两个 SKILL）、v0.3.0 Release 资产齐备；zero-leak 通过；密钥卫生良好。
- **不够好的缺口（怀疑论新增两项更严重）**：① 验收明文「文档含卸载/回滚」与 R5 回滚要求未满足：11 个 wireless 子命令无 uninstall/rollback，全仓无 SSH 桥卸载章节，部署直接覆盖 sshd 不备份（设备 .bak 是手工旧件无恢复步骤）；② `spacepro.conf` 写 `IdentityAgent none` 实际不生效——`config.d/10-1password.conf` 的 `Host *` IdentityAgent 按字典序先匹配、OpenSSH first-value-wins，`ssh -G spacepro` 生效值仍是 1Password socket；doctor 的 guard 只做文件子串匹配报假绿；今天能用靠 1Password agent 恰好持有授权密钥；③ 多个自动化入口不走别名且不带抗坑选项：`bootstrap-ssh.sh` 验证步与 `connect.go wireless ssh` 裸 `ssh -i … -p … shell@127.0.0.1`，实测在全局 agent 配置下复现 `too many authentication failures`（加 IdentitiesOnly/IdentityAgent=none/UseKeychain 后成功）；bootstrap-wireless-kit 在 `set -e` 下会因验证步失败而中断后续 tailcat 部署；④ 全新 Mac 默认密钥探测找不到本机实际使用的非默认命名主 Mac 专用 Ed25519 私钥（当前部署靠显式指定），bridge-install 可能写入不存在的 IdentityFile；⑤ `bridge-install/bootstrap/up` 标注非 mutating、无 RequireConfirm 门（MCP/Agent 可无同意改系统服务），与 one-click 脚本的 confirm 不一致；⑥ 设备运行 sshd 是 v0.2.0 dirty 构建（哈希与 v0.3.0 资产不同），部署无 SHA 钉扎/推送后校验，Go bootstrap 启动后不做 ssh -T 验证；⑦ 重启持久性未闭环（设备进程 nohup/setsid 无自启，E1.9 已记录）；tailcat.log 9MB 无轮转；仓库根有未跟踪 Mach-O `spacepro-sshd` 有误提交风险。
- **补做方案**：1) 新增 `wireless bridge-uninstall`（默认 dry-run、--confirm 门控；Mac bootout LaunchAgent/删 plist/wrapper/config 片段/addr，设备 kill pid 并把部署物 mv 到带时间戳 rollback 目录而非 rm，移除 forward）+ `scripts/uninstall-ssh-bridge.sh` + `docs/SSH_UNINSTALL_ROLLBACK.md`（含回滚到 .bak/v0.3.0 资产重跑 bootstrap）；2) 配置改 `00-spacepro.conf` 前缀或主 config 前置 Host 块，doctor 改用 `ssh -G` 校验 effective identityagent 并以真实 `ssh -T` 为准；3) 所有裸 ssh 统一加 `-o IdentitiesOnly=yes -o IdentityAgent=none -o UseKeychain=yes` 或走别名；验证失败只告警不中断 kit；4) 扩展默认密钥探测：枚举 `~/.ssh/*.pub` 同名私钥并识别本机实际使用的非默认命名密钥，写入前校验密钥可用与 Keychain 口令状态；5) 给安装三件套接 RequireConfirm（非 TTY exit 4）与 MCP 只读拦截；6) 部署后强制 ssh -T、校验推送二进制 SHA256 与 release 一致并升级真机；7) 加配置顺序/卸载/选项回归测试与 shellcheck；8) 重启恢复窗口复验。
- **建议执行者**：Claude 泳道独立分支开发+测试（可跑 go test/shellcheck/dry-run/只读 doctor）；Codex 协调主树 WIP 与真机重部署；卸载/重启/重部署需用户授权窗口。

### W03 投屏画面方向/镜像：源端配置干净、历史归因可信，但端到端三点签收、前后对比、文档开关与回归清单缺失

- **出处**：AGY#47；INTENT_MAP E1.5、X25。
- **已做好的部分**：原始投诉唯一且属实（AGY#47「投上去的内容是镜像的……左右方向是反的」）；历史帧级诊断结论可信——OBS 三场景 scaleX=1/rot=0、直抓 OBS Virtual Camera 帧文字正向，归因飞书会议本地自视「镜像我的视频」（仅本地自视，接收端正向），并指导取消勾选、禁止在 OBS 水平翻转；现行 OBS 推荐场景 JSON 经审计无 flip/mirror/负 scale/旋转，仅锐化滤镜；AGY#56 总体认可后用户未再投诉；窗口共享路径架构上绕开摄像头自视镜像。
- **不够好的缺口（怀疑论 upheld=false）**：① 无当前链路「头显真实视野→FLV→OBS→会议接收端」三点 L/R 目视签收（核查时头显 Asleep、抓流全黑 YAVG=16；两轮 QA 未入会，`physical_view_observed=false、meeting_observed=false`）；② 修复前后对比帧已随 /tmp 清理灭失，仓库无留存；唯一 L/R 夹具是合成标定片且未走过真实链路；③ 飞书「镜像我的视频」正确设置路径与「切勿 OBS 翻转」警告在文档重写（0781887）中丢失，全仓 grep「镜像我的视频」零命中（回退）；④ 无正式方向回归 checklist，sample-check 不判方向、obs-doctor 不审计变换、cast_test 无方向用例、未入 CI；⑤ CAST_SAMPLE_CHECK 等新工具只在 PR #1 分支未合 main；⑥ 多路径方向不变量未统一登记（VST camera-id=0 需 180° 翻转但当前场景未应用；scrcpy 左右目裁剪无断言）。
- **补做方案**：1) 授权窗口用全屏大字 L/R 非对称标定卡（升级 motioncounter 或 display-cadence）走完整链路，在 FLV/OBS/会议第二端各存 5–10s 样本与四宫格对比（含飞书镜像开/关对照），脱敏入 `docs/media/cast-orientation/`；2) 恢复并补写方向小节（链路不变量、飞书开关路径与作用域、窗口共享零镜像、禁止 OBS 翻转、VST 180° 例外）；3) 新增 `docs/CAST_ORIENTATION_CHECKLIST.md`（三点签收表/通过标准/日期/签收人）；4) 给 sample-check 加 `--require-orientation`（L/R 模板/OCR 断言）或 `cast orientation-check`，obs-doctor 加场景变换审计，补合成正反测试；5) 推动 PR #1 合并并把 E1.5 状态改「部分：功能大概率已规避，端到端签收/归档/回归待补」。
- **建议执行者**：Claude 立即做文档恢复、checklist 与测试规格（独立 PR）；Codex 在 PR #1 实现 orientation-check/obs-doctor 增强；真机三点签收需用户窗口与第二参会端。

### W04 关闭光流补帧：技术实质为真且有强禁止条款，但 live OBS 仍停在光流时代旧场景死源，验收清单缺独立勾验，PR 分支有条款回退

- **出处**：AGY#24；INTENT_MAP E1.4、X23。
- **已做好的部分（怀疑论确认）**：被否决的光流是 AGY 自加的 Mac 侧 `pico_m5_frc.swift`（Apple VTFrameProcessor 低延迟光流，每两真实帧合成 15 中间帧）；用户否决后约 4 分钟即切 `off_direct_jpeg` 直出，12-03 00:24 `pkill` 停止并定型原生 4K FLV；现存 scratch 源码/二进制已无光流符号（otool/strings 证实），无进程/端口 18999/LaunchAgent 复活；入库的 `tools/spatial-cast/spatial_cast.swift` 纯直出 JPEG/MJPEG 无插帧；全项目扩大词表横扫零光流实现（仅禁止性文档）；OBS 插件无 interpolation 类、滤镜仅锐化/RNNoise/限幅；PICO Connect settings `game.asw=false、video.asw=false、superResolution=false`；main 版 PITFALLS §3.5 有强禁止条款（用户原话、畸变机理、关闭任何光流滤镜）。
- **不够好的缺口（决定性反驳）**：① **live OBS 节目场景仍是 01:14 切到的旧「空间直连（实时）」场景，其浏览器源指向已下线的 18999 光流时代管线且当前为死源错误页**——活动虚拟相机输出不干净（光流本身未启用，但「最终配置」在 live 状态未满足验收）；② 验收清单未把 E1.4/X23 做成独立可勾验项，`frc_mode:off_direct_jpeg` health 回执、PICO_M5_FRC_STOPPED 记录、前后对比截图未入库（截图含 PII 需脱敏）；③ PR #1 分支提交 0781887 把 main 上更强的 §3.5 禁止段落改弱（若合并将明确度下降）；④ 缺「禁止复活光流」的仓库守卫/测试与 PR 模板勾选项；⑤ 头显原生投屏 App 是否有厂商插帧开关无法只读证实（shared_prefs 拒绝），需佩戴者肉眼终验小字/滚动无果冻拖影。
- **补做方案**：1) 与 P04 同一窗口把 OBS 切回推荐 FLV 场景、删除/改名 18999 旧源场景；2) 新增 `docs/CAST_ACCEPTANCE_CHECKLIST.md`，首项即「光流/插帧=关」，固定命令证据（spatial-cast health 模式、flv-check、sample-check、OBS 滤镜/插件审计）并归档脱敏时间线与对比图；3) 合并 PR #1 时保留 main 强禁止条款，在 PR 模板加「投屏/采集变更默认无插帧」；4) 加 Go/spatial-lint 守卫断言不引用 VTFrameProcessor/光流符号；5) 用户佩戴终验无拖影并让第二端核对。
- **建议执行者**：Claude 做清单/守卫/证据归档（仓库内可逆）；Codex 负责 OBS 场景切换与 PR 条款（OBS 单一操作者，需用户同意时机）；用户终验。

---

## 3. 确认做好（需求级无全绿；以下 12 项能力底座经独立复证为真，可作为补做的可靠基础）

> 说明：29 条需求中没有一条满足「验收标准全部闭环且未经反驳」的 done_well。但下列能力在本轮（含怀疑论 agent）独立只读复测中被反复证实，补做时不需要重新探索或怀疑其可用性。

| # | 已复证为真的能力底座 | 关键证据（2026-12-04） |
|---|---|---|
| OK-1 | 无线 ADB 主路径（USB 引导 `adb tcpip 5555` + LAN 直连 + tailcat 环回 15555） | 三 transport 同机；两路 pull pid 文件 md5 一致；shell 返回 B3110/Android16；两次独立复核 |
| OK-2 | Mac→头显 SSH 密钥免密 | `ssh -o BatchMode=yes spacepro` 退出 0 并执行命令；清环境仍成功；verbose 见公钥接受+Keychain 供口令；sshd 支持 ssh -R |
| OK-3 | Tailcat 无 root WireGuard 隧道与 Mac 常驻桥 | 设备/Mac 双侧进程 PPID=1/LaunchAgent；三端口 127.0.0.1:{15555,12222,13342} 监听；设备二进制 sha256 与仓库一致；单 nodekey 授权 |
| OK-4 | FlClash 规则同步与分流/共存 | 83/83 规则与 Mac 配置逐段一致；国内直连（北京联通）/海外代理（LAX）实测；fake-ip+DoH；TUN 在线时 SSH/tailcat 可用 |
| OK-5 | 光流插帧在所有入库代码/工具/运行态中不存在，且 main 文档有强禁止 | 源码/二进制/进程/端口/LaunchAgent/词表横扫/ OBS 插件/PICO Connect ASW 开关均为关；旧 FRC 已停 |
| OK-6 | OBS 推荐场景源端变换干净、镜像历史诊断可信 | 场景 JSON scale=1/rot=0/无 flip，仅 sharpness 0.12；历史帧级诊断归因飞书本地自视镜像 |
| OK-7 | 头显面板刷新率能力与上限 | dumpsys display 模式表：最高 90Hz（72–90 步进），全分辨率 7104×3840@72；DFPS 动态；XR_FB_display_refresh_rate 扩展存在 |
| OK-8 | root 只读审计与锁定安全闸门 | root-check 裁决 LOCKED/green/debuggable=0；锁定态 flash --execute 任何写前 ABORT；Go 单测与 CI 绿；真机无 root 痕迹 |
| OK-9 | 实测型能力文档主体与零泄漏门禁 | BUILTIN_TOOLS 等 9+ 篇关键命令今日逐条复现一致；`zero-leak-audit.sh` 通过；仓库 PUBLIC、v0.3.0 Release 资产与 SHA 校验齐备 |
| OK-10 | 端侧离线 AI（ASR/MT）真实可用 | 2026-12-03 验收 JSON：翻译 895ms、ASR errors=0；今日 llama-server health ok、1.13GB 模型 SHA 吻合；HoloVoice 五件套模型齐全 |
| OK-11 | 第三屏问题反馈已真实外发且可防重 | 2026-12-03 01:55 CST 发官方售后，已发送按主题精确复核，回执/防重标记在 QA 目录；无 PII |
| OK-12 | 自研 XR 应用生态真机侧载与真实媒体产出 | 15+ dev 包在机（含今日构建 motioncounter）；多个 Boulea7/合作仓 PR 与 v0.3.0 showcase 媒体来自真实无线采集；GazeDrop 双向文件 SHA-256 一致 |

---

## 4. 无法核实 / 需窗口、硬件或外部条件的验收格

| # | 未闭合的核实格 | 阻塞条件 | 关联条目 |
|---|---|---|---|
| U-1 | 真实飞书会议第二参会端看到头显画面、听到声音、确认方向 | 需用户约会议窗口 + 第二账号/参会者 | P02、P03、W03 |
| U-2 | B 站直播/推流至少一次端到端验证 | 需用户直播账号与开播授权 | P03 |
| U-3 | 会议音频回声/返听的双方波形与 AEC 验证 | 需会议窗口与受控音频 | P02 |
| U-4 | 头显开发者选项 UI 是否真无「无线调试」开关、`adb pair` 配对闭环 | 需用户在头显 UI 操作或授权 computer-use 引导 | P12 |
| U-5 | 物理拔掉 USB 后的纯无线终验与归档 | 需用户选择不影响三屏的时机 | P12、P13 |
| U-6 | 拓展坞 DP_IN（Mac 雷雳→DP）与 HDMI 切 4K60/1440p60 实测 | 需用户实体切换接线并授权改分辨率 | P07、P10 |
| U-7 | Windows 经坞看到真实桌面并截图 | 需 Windows 主机、DP/HDMI 线与坞输入切换 | P09 |
| U-8 | 三屏逐屏呈现帧率与 1–2 秒停顿对时 | 需头显空闲窗口 + 动态卡 + 三屏布局 | P05、P07、P19、P08 |
| U-9 | PICO 对第三屏邮件的回复/工单编号 | 外部等待；需查 Gmail/客服渠道 | P08、P17 |
| U-10 | 官方 Tailscale 登录同一 tailnet 并验证 | 需用户账号授权与 VPN 弹窗 | P15 |
| U-11 | FlClash 三次首次人工触点后的正式导入/规则命中/DNS 泄露/重启持久 | 需用户在头显点击与授权 | P14 |
| U-12 | 三离线场景切换 + S2/S3 重启冷测 + llama-bench 真机性能 | 需 30–45 分钟专用 QA 窗口与重启授权 | P22 |
| U-13 | 真机 root/flash/rollback 与 B3110 官方解锁路径 | 需用户当次授权 + PICO 解锁政策/Token 外部前置 | P23 |
| U-14 | AGY#41/42 两次历史重启的归因（pstore/dropbox 可能已轮转） | 需下次重启后采集或官方日志 | P24 |
| U-15 | 6GHz 真机串流（海外版头显 + 6GHz AP + 合规地区） | 当前国行硬件/固件/法规三重限制，环境不具备 | P21 |
| U-16 | S60 守护 20 次抢占演练长稳、重启保持与真人通话；OBS 场景切换后 30 分钟稳定 | 需用户会议/设备窗口与 OBS 操作同意 | P01、P04、W04 |

---

## 5. 执行编排建议（给 workflow 主代理与用户）

1. **立即并行（无需设备/用户，Claude 泳道 + Haiku 扇出）**：P18 能力清单、P10 坞专章、P11 拓扑排障、P13 对比文档、P17 反馈包初稿、P22 离线矩阵与脚本、P23 root 生命周期工具与指南、P20/P21 网络报告与 bench 工具、P24 重启取证脚本、P25 发现排查文档、W01 capture CLI 收口、W02 SSH 卸载/配置修复、W03/W04 清单与守卫。全部走 `pico-space-pro-kit-claude` 独立分支/新文件 PR，不写 Codex 主工作树。
2. **交给 Codex 主会话（它是主树 wireless/cast/flclash 单一写入者且上下文最新）**：P12 保活/awk/验收留档、P04 obs-doctor 增强与 OBS 复位、P05/P06 帧率画质采集工具、P14 `net flclash sync` 与主树收敛、P15 设备 guard/doctor、P01 audio-guard 合并与演练、PR #1 拆分评审合并与 CI 收尾。建议 workflow 把本文件与 `FLCLASH_SYNC_ANALYSIS.md`、`MASTER_BACKLOG.md` T 项作为任务投递，遵守不停 Codex 会话、不并发写同一文件。
3. **需用户一次性排期的窗口（建议合并为 1–2 个 45–60 分钟 QA 窗）**：头显空闲、退出三屏/PICO Connect 互斥会话后，按 P01/P02/P03/P04/P05/P06/P12/P13/W01/W03/W04 顺序做投屏会议与采集签收；另安排坞/Windows 硬件切换窗（P07/P09/U-6/U-7）；网络变更窗（P20/P21）与离线冷测窗（P22）可独立；Tailscale/FlClash 人工触点随设备窗完成。
4. **授权与外发**：反馈包（P17/P16）、第三屏跟进（P08）、网络/路由器变更（P20）、root（P23）、服务重部署/重启（W02/P15）、OBS 场景切换（P04/W04）、设备媒体清理（W01）均需用户当次明确授权；任何对外邮件先预览。
5. **卫生收尾**：所有新文档/证据过 `bash scripts/zero-leak-audit.sh` 与扩展正则（手机号、个人邮箱、`<SERIAL>`、完整 IP、WiFi 密码片段、密钥、内部链接）；QA 大目录只做脱敏 manifest 不搬媒体；T64 安排 WiFi 口令/tailcat key 轮换与会话日志明文清理。
6. **状态回流**：本文件结论应回写私有 `INTENT_MAP.md`（E1.x/E2.x/E4.x/E5.x/E6.x/A1.x/A2.x/B8.1/G12 各状态）与 Claude 泳道 `docs/BOARD.md`、`MASTER_BACKLOG.md` T 项；已被兄弟 handoff 覆盖的 P14 以 `FLCLASH_SYNC_ANALYSIS.md` 为深度依据，避免重复核查。

---

## 6. 附：必须补做 Top 15（编排返回行，格式：需求｜状态｜补做方案｜执行者）

1. 麦克风被 PICO 互联抢占并硬件静音外部 USB 麦（S60）｜partial：audio-guard 与 PITFALLS §1.1 已成稿，长稳/重启/真人通话未验收｜合并双份守护源码进 CLI，做 20 次重连抢占演练采恢复时延与电平，重启 Mac/Hub/头显断言 S60 保持，约 10 分钟真人会议远端确认｜Codex 主会话执行、Claude 补测试文档、用户给会议窗口
2. 会议音频路由与回声（对方听到头显/麦克风且不卡顿、本机不外放自己人声）｜未闭环：无双方录音/波形验收｜写音频路由图与排查章，用测试音+真人语音做源/OBS/会议端三点波形与间隙验证，核对路由与 AEC｜Codex 采集、Claude/Haiku 起草文档、用户约会议与第二参会端
3. 头显视野投屏飞书会议并用于 B 站直播｜partial：方案与媒体素材齐备，本轮无第二方入会签收、直播未验证｜约 30–45 分钟窗口走 4K FLV→OBS 投影窗口→飞书共享，第二账号确认画面/声音/方向并留证，B 站推流至少一次｜用户给窗口与第二账号/直播授权、Codex 执行、Claude 归档
4. OBS 链路卡顿/冻结/虚拟相机失效与生产可用路径｜regressed：live OBS 节目场景停在已否决光流时代的 18999 死源场景｜经同意切回推荐 4K FLV 场景并删旧源，增强 obs-doctor 场景/死源审计，跑 30 分钟稳定性，固化无 OBS 兜底路径｜Codex 主会话（OBS 单一操作者）、用户确认切换时机
5. 投屏帧率至少 30 争取 60 并定位 OBS 卡/原生丝滑差异｜partial：仅有编码端零散帧率，无三点同测｜用 display-cadence 动态卡与 sample-check 做 FLV/OBS/会议四点帧率时间戳对齐，A/B 编码器/码率/缩放并试验 T29 PDC 60fps｜Codex 实现采集、Claude 写基线、用户给窗口
6. 投屏清晰度 1080p+ 争取 4K、修复码率异常与文字发烂｜partial：有 4K29.94/15.1Mbps 心跳，缺当前链路文字可读三重证据｜固定小字卡同条件采 FLV/OBS/会议样本，记录分辨率码率参数，文字区域评级截图脱敏入库并定推荐档｜Codex 采集、Claude 归档文档、用户窗口
7. 拓展坞 4K60/4K90 与 HDMI 仅 30Hz、1–2 秒冻结根因｜partial：HDMI EDID 锁 4K25/30 属 HDMI1.4 画像，USB-C 档实为 USB10G+三虚拟 4K90 无原生 DP，DP 输入未测｜按 T30 做接线×坞输入档×刷新率矩阵，补 Mac→坞 DP/HDMI 对照与停顿对时取证，出根因结论｜用户配合实体切换授权、Codex/Claude 采集成文
8. 第三块虚拟屏开不出与官方反馈｜partial：第三屏邮件已发官方售后但无工单/回复，根因未定｜重跑添加屏幕与第四屏证据包，建 docs/BUG_REPORTS.md 跟踪工单，草稿经预览后补发中英反馈，禁止重复发信｜Claude 建台账证据包、Codex 复采、用户授权外发
9. Windows（RTX 4070 Ti）经坞看到头显外接桌面｜not_done：从未实测，DP 线/输入档不确定｜先交接线就绪清单，用户切换坞输入与 Windows 显示后采枚举分辨率/刷新率与头显画面截图｜用户操作 Windows 硬件、Claude 出 runbook、Codex/Claude 只读核验
10. 官方拓展坞接口与实测用法沉淀｜partial：素材散在 PITFALLS §3.4 与三屏报告，无专章｜Claude/Haiku 起草 docs/DOCK_AND_DISPLAY_GUIDE.md（接口标注图、Mac/Windows 接线矩阵、带宽刷新率上限、切换与避坑）并交叉链接｜Claude 泳道（Haiku 起草+Sonnet 审）开 PR
11. Mac 经雷电5/USB-C/官坞稳定识别头显与 PICO 互联最新版｜partial：20.6.7 多轮稳定枚举已复证，缺拓扑图与识别不到排障｜写两种接线拓扑与分步决策树（系统报告/换线换口/重装 Hub/拔插恢复/本地网络权限），做拔插恢复演练并记录版本日期｜Claude 写文档 PR、Codex 复核、用户配合拔插
12. 无无线调试开关固件的无线 ADB 一键化｜被推翻 done_well：主路径真通但验收留档/L2/保活/awk 缺陷未闭｜修 awk strtonum 兼容，加 adb connect+reverse 保活与 doctor 齐全性检查，补验收 transcript，勘误组件名并把 L2 标未闭环，PR #1 评审合并｜Codex 主树续做、Claude 独立 PR 交叉评审、用户在场配对/拔线
13. 无线六能力对齐有线与选型结论｜partial：无线栈全链路在线但无对比表/三选一结论/双模式成套签收｜Claude 先出 WIRED_VS_WIRELESS_PARITY.md 矩阵与 CODEX#26 有条件推荐，Haiku 做证据 manifest，窗口跑 parity-check 双 transport 验收与拔线终验｜Claude 成文与命令、Codex 设备执行、用户 30–45 分钟窗口
14. FlClash 规则同步到头显｜partial：83/83 规则与国内外分流已实测，分析文档已落 Claude 泳道，同步脚本/端到端导入/回滚未闭环｜按 FLCLASH_SYNC_ANALYSIS 实现 `spacepro net flclash sync/rollback`（编译净化+parity 校验+环回 deeplink+人工触点清单），窗口完成导入验证并清理共享目录明文 YAML｜Claude 实现 PR、Codex 协调窗口、用户完成头显点击授权
15. Tailscale/Tailcat 与 fleet 可达｜partial：tailcat 主通路实测可用，官方 Tailscale 已装未登录、无设备守护、fleet 仅手工三级跳｜用户决策 Tailscale 主备并授权登录；新增设备 guard 与 Mac 5 分钟 doctor/repair LaunchAgent；ssh-smart-connect 增 spacepro peer 与 ProxyJump；补 SHA256SUMS 并重部署一致 sshd｜Claude 做 fleet/guard 文档 PR、Codex 主树代码、用户授权账号与重启窗口
