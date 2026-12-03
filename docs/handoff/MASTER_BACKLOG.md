# 主待办总册（66 项）

> 来源：两段会话深读 + 15 个仓库只读审计 + 设备状态（2026-12-04 03:35 CST 快照）。Codex 正在写的仓库由 Codex 执行，Claude 泳道交付评审与方案文档。隐私相关条目只保留在本机私有笔记。

| ID | 优先级 | 类别 | 项目 | 任务 | 需设备 | 需用户 | 验收标准 |
|---|---|---|---|---|---|---|---|
| T01 | P0 | review | Claude 泳道协调 / pico-space-pro-kit | 接手前实时状态对账与单一写入者看板 |  |  | 在新分支产出 docs/handoff/TAKEOVER_STATE_20261204.md：实时 git/gh 列出 8 仓+3 PR head/CI/脏树、Codex 进程、adb 三 transport、LaunchAgent/端口、BOARD W1-W26 与四个 cli worktree 归属；结论带命令时间戳；不写 Codex 树。 |
| T02 | P0 | review | 全部 8 个 PR | 七个在途 PR 最新 head 独立多视角评审 |  |  | 对 8 个 PR 各出钉 head SHA 的五视角评审（正确性/安全/CI/真机证据/UI，P0-P1+文件:行+补丁建议）落 Claude 分支 docs/handoff/reviews/；不发评论不 push。 |
| T03 | P1 | review | 五 Boulea7 仓 + 外部 PR | 121 条未解决评论线程 triage 与修复路由 |  |  | gh api 拉全部 PR 线程产出处置表（thread id/文件:行/最新 commit/分类：真缺陷/已修未 resolve/误报/需决策/建议回复），121+ 条逐条有去向。 |
| T04 | P1 | docs-knowledge | Claude 泳道知识体系 | 审计/调研/摘要合并为可执行缺口总册 |  |  | 产出 MASTER_GAP_REGISTER.md：合并两份 DIGEST+15 审计+20 篇 sweep+BOARD，映射 32+32 请求、60 坑、P0-P2 与 T01-T66；每条带证据路径/复核命令/verified-as-of；无凭据 PII。 |
| T05 | P0 | research | nwverse/open-lark | OpenLark 主分支能力 1:1 只读矩阵 |  |  | 用 mcp__open-lark__* 与 olk 只读 + /Users/ln/Developer/open-lark 源码产出能力矩阵：20+ 能力域逐项标 PR#4304 WebView 可达性/原生 API 覆盖/缺口/只读验收用例；不调 write 工具。 |
| T06 | P0 | device-qa | nwverse/open-lark PICO | OpenLark 真实鉴权可重复 E2E 门禁（S2788） | 是 | 是 | 用户在场授权后用 spacepro-provision-local.sh --cookie-stdin 注入真实 Owner 会话到头显 OpenLark APK（基于 483a1ea5a），跑通消息/群聊/搜索/文档/日历 5 条真实只读链路并脱敏录屏；新增可重复 e2e 脚本+JSON 报告到 docs/device-evidence/openlark-real-auth/；验证凭据未落日志/仓库。 |
| T07 | P1 | app-polish | nwverse/open-lark 主线 CI | OpenLark 主线 21 项 CI 红独立修复 PR |  |  | 新 worktree 基于 origin/main 7040700450 修 run 47155712746 基线失败：补 #4303 十四语言键、zh-HK 包预算、sessionStorage SecurityError 与时序用例；相关测试绿；按 issue/claim 门禁提独立 main PR。 |
| T08 | P1 | app-polish | nwverse/open-lark PICO 模块 | :3399 总线安全硬化 + Android CI + 文件选择缺口 |  |  | 独立分支补丁：:3399 bus 每安装 token 存 AndroidKeyStore+Bearer 校验+Origin 不反射+审批显示来源；加 android-spacepro.yml（JDK21 跑 JVM/lint/assemble+16KB 断言）；补 OpenLarkWebEngine.kt onShowFileChooser(L254)；44+13 测试绿。 |
| T09 | P0 | review | Persona + Buffin | Agent 杀手闭环现状审计与收口方案 |  |  | 产出闭环八环节状态图（发现/配对/工程选择/runtime 品牌化/建会话/回执/终端/审批），每环节标 Persona#21972 e8c195298、Codex 24 脏、Buffin 73dc4750/a9d26773、auto-pair 脚本的证据与缺口；给收口顺序与 Claude 可并行切片。 |
| T10 | P0 | device-qa | Persona + Buffin 真机 | 头显直连三 runtime 建会话端到端录屏验收 | 是 |  | Codex 收口后排窗用 worker qa-killer-loop-claude 经 15555 装最新 debug（先记录包轨道不覆盖 qa32），Persona/Buffin 各完成选工程→三 runtime 之一→建会话→真实流→测试指令→回执；三 runtime 各≥1 次（Antigravity 未实测）；产 2560×1440 录屏+关键帧+脱敏 JSON。 |
| T11 | P1 | app-polish | nwverse/persona#21972 | Persona #21972 rebase 冲突解决包与 CI 准备 |  |  | 新建 persona-claude-rebase worktree（e8c195298+最新 main）产出 #21972 rebase 分支或冲突 patch；本地跑 android/spacepro 168 JVM 与 web 测试；给 CI 触发命令；不 force-push PR 分支。 |
| T12 | P0 | research | buffin-ai/buffin | Buffin protocol 7/32 双轨兼容设计 |  |  | 产出 protocol 兼容设计：7（常驻 daemon 93ec8932/a9d26773）vs 32（PR 硬校验）hello 矩阵、协商/升级引导、Mac 一键升级 daemon、多 applicationId 轨道与 APK 哈希清单、mismatch 复现、推荐单轨+协商方案。 |
| T13 | P1 | app-polish | Persona/Buffin 配对层 | 正式免配对路径原型（NSD+扫码+持久信任+Mac 入口） |  |  | 交付原型：Android NsdManager 发现 _persona-hub/_buffin._tcp、首次扫码/四符号后 AndroidKeyStore 持久可撤销信任（release 可用）、Mac 短码+QR+推送；协议单测/headless 测试；在 Claude 独立分支附与 Codex 发现流合并建议。 |
| T14 | P0 | assets | pico-design-lab / 跨仓设计 | 纯白 liquid-glass 设计系统 v1 评审与嫁接 |  |  | 评审 pico-design-lab/glass 三候选与 Codex 像素整改证据、SpatialTokens.kt、webspatial styles.css，产出 GLASS_DESIGN_SYSTEM.md+CSS/Kotlin 单一 token 生成+Blender 材质灯光/glTF 规范；明确近白阅读面 vs 玻璃 pill、mask 渐变反光边、无黑边/圆角/打光/zh 默认。 |
| T15 | P1 | assets | gazedrop-xr 图标 | GazeDrop 图标六候选定稿与 R1001 导出 |  |  | 评审 gazedrop-icon d1-d6 在 16/24/32/48px 辨识度与 R1001 三层+SDF；选定一套导出 1024 三层/SDF/PWA/favicon，过 LauncherIconTest 与 test_icon.py 像素断言，产新旧 32px 对照。 |
| T16 | P1 | cli-tool | pico-space-pro-kit / 跨仓 | 抽取共享 PXRC 图标/令牌 CI 工具 |  |  | 抽 tools/pxrc-icon（零依赖 Node CLI/Action）统一 R1001 三层+SDF+像素断言与 token 校验；至少 2 仓 Claude 分支接入跑绿；写迁移指南。 |
| T17 | P0 | device-qa | 9 示例 + 7 APK | 示例与 APK 头显内视觉证据批量采集 | 是 |  | 用 ego-qa --worker qa-visual-claude（无头 mock-keychain）+spatial 截图/FLV 录屏对 9 示例+7 APK 各产 15-30s 头显视频与成品态关键帧；过隐私 contact sheet；产 docs/device-evidence/INDEX.md（命令/时间/包 SHA）。 |
| T18 | P1 | cli-tool | pico-space-pro-kit | PR 证据模板与 device-smoke 门禁脚本 |  |  | 新增 PR 模板（截图/视频/测试/16KB/R1001/零泄漏/隐私清单）与 scripts/device-smoke.sh（doctor→audio-doctor→SHA 对账→截图→60s 录→脱敏 JSON）；bash -n/--dry-run 过、非 TTY 不挂起；写明与 W23 app accept 分工。 |
| T19 | P2 | assets | pico-asset-library | Blender 源资产入库与素材许可台账 |  |  | 把 Downloads/PICO-XR-UI-2026-12-03/Blender 与各仓 build/optics 的 .blend 复制到 pico-asset-library/blender-sources（不动原文件），建 LICENSE_LEDGER（CC0/ISC/MIT/私有 AffectUI 禁分发/cyber-fan 待核）；提供 3-5 个材质 .blend→glTF/USDZ 导出脚本并验证加载。 |
| T20 | P0 | cli-tool | pico-space-pro-kit CLI | 收口 W23：app 生命周期与 app accept 流水线 | 是 |  | 在 pico-kit-claude-app-lifecycle 实现 app list/install/launch/stop/uninstall/grant/version 与 app accept（16KB 校验→SHA 对账→启动 ResumedActivity→截图→30-300s soak→报告+证据包）；vet+race 绿、MCP 注解正确；头显对 1 APK 跑通。 |
| T21 | P1 | cli-tool | pico-space-pro-kit MCP | 收口 W24：mcp install/status 四家注册 |  |  | 在 pico-kit-claude-mcp-install 实现 mcp install --target 四家（备份/dry-run/幂等/合并/工具策略）与 mcp status 握手；合并单测；真实配置只 dry-run。 |
| T22 | P1 | cli-tool | pico-space-pro-kit CLI | 收口 W25：device snapshot 只读巡检 | 是 |  | 在 pico-kit-claude-device-snapshot 实现 device snapshot（transport/getprop/包版本 ANR 端口/wifi MLO/电池热/磁盘/LaunchAgent 端口健康→脱敏 JSON+Markdown 结论）；当前三 transport 实测；与 doctor 分工入文档。 |
| T23 | P0 | cli-tool | pico-space-pro-kit MCP | 收口 W26：MCP 并发/超时/取消/进度/上限 |  |  | 在 pico-kit-claude-mcp-concurrency 改并发 goroutine+设备写锁、per-call 超时（只读60s/长任务 job）、取消/progress、输出上限落文件；回归测试证明 1800s soak 不阻塞 tools/list、并发不串扰；race 绿。 |
| T24 | P1 | cli-tool | pico-space-pro-kit 安全 | MCP 安全注解动作级下沉与只读拦截测试 |  |  | 把 interact --mode act/emulator start/spatialml setup/capture-shot --launch 等写动作注解下沉动作级；readonly 下返回 MCP_READONLY_BLOCKED 并有测试；补危险操作确认矩阵。 |
| T25 | P1 | cli-tool | pico-space-pro-kit 分发 | Kit release 流水线、install.sh 与签名校验 |  |  | 新增 release.yml（tag 矩阵交叉编译+sshd+spatial-cast+tailcat 钉 SHA+SHA256SUMS+签名公证占位+Homebrew 草案）与 install.sh（校验 SHA/装 ~/.local/bin）；workflow 校验过；记录 ad-hoc 签名风险；不建 Release。 |
| T26 | P1 | docs-knowledge | pico-space-pro-kit 文档 | 文档漂移/断链/计数校准与链接门禁 |  |  | 新 worktree 修 5 处断链（改为真实 URL/标注兄弟仓）、spatial-lint README 27→30、MCP 计数自动生成、IDEAS 勾选、CONTROLLERS 日期、README 三 NoMCP 标注、TOP 蓝图加成熟度标签；CI 覆盖反引号路径；make audit 绿。 |
| T27 | P2 | cli-tool | pico-space-pro-kit 投屏/脚本 | stream doctor/bench、verify-all-repos 修复、CLI i18n 预留 |  |  | 新增 stream doctor/bench（Mac 模式→MLO→forward→FLV 指标→OBS→ps_server 日志聚合评分+60s JSON）；修 verify-all-repos 目录布局/NOT_FOUND/空扫描误报；预留 SPACEPRO_LANG（schema 英文稳定）；测试绿。 |
| T28 | P0 | device-qa | PS/Switch/Xbox 手柄+Tracker | 手柄与腰部追踪器 Day-1 真机验收 | 是 | 是 | 按 CONTROLLERS 四里程碑实测 DualSense 054c:0ce6/Switch Pro 057e:2009/Xbox 045e:02ea 蓝牙/OTG 配对；trackerharness 读到 6DoF/按键/摇杆/触觉 75-450Hz；Motion Tracker 24 关节+5 秒校准；记录延迟断连；视频+JSON 回写文档。 |
| T29 | P1 | connectivity | 投屏 60fps | PDC SwanHubService 60fps 路线试验 | 是 | 是 | 授权窗口退出 PICO Connect/串流助手（保留两 LaunchAgent），用 PDC HubService:27183/SwanDllLib 调 60fps profile，ffprobe/OBS 实测帧率码率延迟并与 4K30 对照；失败记协议阻塞；后恢复服务并验证 ssh/15555/13342。 |
| T30 | P1 | device-qa | 官方拓展坞 | 拓展坞 DP/HDMI/全功能 C 结构化验收 | 是 | 是 | 坞到位后按 MAC_THREE 方法测 DP 4K90 HDR10/P3（EDID/链路训练/FrameTimeline）、HDMI 4K60（对照现仅 4K25/30）、全功能 C 10Gbps+供电、插线保留 VST；留证；跟踪问卷 Dock。 |
| T31 | P2 | connectivity | WiFi7 6GHz 串流 | WiFi7 6GHz 串流基准与网络方案 | 是 |  | 只读核实 6GHz AP（现 BE10000 Pro 无 6G、ch149 零吞吐）；具备环境则锁 6GHz 测 MLO/持续码率（对照 600Mbps 口径）/90fps 帧时间/热；网络改动方案待授权。 |
| T32 | P1 | device-qa | 第三虚拟屏 bug | 第三虚拟屏证据包与工单跟进 | 是 |  | 重跑 motioncounter/display-cadence 采第四屏 -1、Display0 停后只订 1/2、编码器 67.8fps/144 丢帧 vs 2.51fps 证据包；核查售后邮件工单；新增 docs/BUG_REPORTS.md 跟踪第三屏与抢麦反馈。 |
| T33 | P1 | connectivity | 飞书会议/B 站 | 飞书第二账号真人验收与 B 站推流 | 是 | 是 | 4K FLV→Projector 共享开真实飞书会，第二账号确认细字/无回声（电平+远端）/方向；留双方截图与电平；B 站给 RTMP 码后 OBS 推 10 分钟（码只经环境变量）。 |
| T34 | P2 | device-qa | S60 麦克风守护 | 抢麦守护长稳与真人通话验收 | 是 | 是 | 汇总 mic-guard 日志自愈次数/恢复时延分布，20 次重连抢占演练测 p50/p95+电平；真人通话 10 分钟远端确认；合并双份 Swift 源到 spacepro mac audio-guard。 |
| T35 | P1 | connectivity | FlClash/Tailscale | FlClash 分流与 Tailscale 激活验收 | 是 | 是 | 先交 W14 只读分析：核对 e8c926d FlClash 签名文档选择器流程与已推 YAML；授权窗口完成导入/TUN/83 规则分流验证、Tailscale 登录、单 VpnService 互斥与 tailcat 并存；回写网络文档。 |
| T36 | P0 | app-polish | holovoice-xr | HoloVoice 锚定字幕接渲染与多人绑定 |  |  | 独立 worktree 基于 eea776e：Full Stage 遍历所有 in-FOV speaker 各渲染卡并消费 projectSpeaker smoothed XYZ（胸部偏移/距离映射）+spring；卡片绑 WorldAnchor；coordinator 多对多绑脸；新增测试；JVM 绿；开独立 PR。 |
| T37 | P0 | research | holovoice-xr 评测 | 真人多说话人 WER/延迟/热功耗评测 | 是 |  | 建 eval_captions.py+3 段真实多人录音（中英交替/走动/离轴），输出分说话人 WER/CER、CAM++ 混淆、翻译 p50/p95（ASR 与 +MT 两档）、帧时间/热/电（2-4h）；写 docs/EVALUATION.md；拍 VST 真人演示替换旧物料。 |
| T38 | P1 | app-polish | holovoice-xr 分发 | 模型 provisioning 与版本/缺陷收口 |  |  | 实现应用内模型下载/校验/断点/首启 provisioning 与模型管理页；版本号对齐 v0.2.0；修 4 个 PR 小缺陷；triage 20 线程。 |
| T39 | P1 | review | holovoice-xr 感知 | 人脸源真实性核实与宣传对齐 | 是 |  | 真机验证 Camera2 FACES 对第三方可用性/精度；可用则接 SpatialML SecureMR 人脸，否则把 README/vibelab/比赛宣传改为诚实 Camera2+LipMotion；出报告与补丁。 |
| T40 | P0 | review | netsight-mr 方向 | NetSight 主线决策：恢复 MR 旗舰或诚实收敛 |  |  | 出决策备忘录：A 双入口恢复三容器/Back/权限/统一产品定义的文件级 patch 计划；B 收敛电脑面板并归档 MR 死代码与夸大材料；含工作量与比赛影响，交决策。 |
| T41 | P0 | app-polish | netsight-mr 闭环 | 真实看设备检测与世界锚定视频闭环 | 是 |  | 从 main 67267ef 开 claude/mr-gaze-real：实现真实 DetectorHook（Camera2/SpatialML 输出世界坐标）替换空 stub；检测与发现设备按类型+IP+确认绑定；Stage 渲染世界标记与锚定视频；凝视改眼动/射线；真机录屏复现看电视→锁定→出画→控制。 |
| T42 | P1 | app-polish | netsight-mr 协议 | DLNA/AirPlay/Matter/米家补齐与 home-lab E2E | 是 | 是 | 新增 dlna.go SOAP AVTransport/RenderingControl；AirPlay2 HAP 或文档走 HA；docker-compose（HA+matter-server+模拟 ONVIF/RTSP/DLNA/Cast）+E2E；米家 token 工具；授权真实 HA/米家跑通并录屏。 |
| T43 | P1 | app-polish | netsight-mr 安全 | 令牌撤销/scope/监听面安全批次 |  |  | 安全补丁：sessions/revoke 接线 RevokeToken；配对校验 scopes；401/403 分开；裸地址 http 修正；bridge 默认 127.0.0.1、LAN 显式监听+警告；测试。 |
| T44 | P0 | app-polish | gazedrop-xr 旗舰 | Agent 上下文/扫描入口恢复或营销收敛 | 是 |  | 评审 2693df6 后二选一：A 独立 worktree 重新接线扫描控制器/Shader/capsule editor/Agent chips/dispatch/Kiroshi 入口+测试+真机录屏；B 把 vibelab/套件/poster/Release/README 收敛为文件投送并删死代码/双 i18n；按编排执行。 |
| T45 | P1 | app-polish | gazedrop-xr 安全/产品化 | 载荷加密、持久信任与 Mac 伴侣打包 |  |  | 文件载荷 ECDH 加密；NSD 发现+持久可撤销信任；仓库外三 LaunchAgent 产品化为 packaging/macos（install-companion、去硬编码路径/序列号哈希）；闭环 8 项小修与 38 线程。 |
| T46 | P2 | device-qa | gazedrop-xr 双人 | 双人对视真实传输端到端 | 是 | 是 | 有第二设备则完成两机符号配对→21MB 传输→SHA 一致→.agctx 派发回执录屏；无则用手机 companion/双 Mac daemon 模拟并记录缺口。 |
| T47 | P0 | game | neon-coaster-xr IP | Rainline 改名扫净验收与发布物重建 |  |  | 验证 a82d811 后全仓扫净 2077/Night City/Quickhack/Netrunner/Arcane/Hogwarts/Lumos（含内部 ID/深链/白名单/测试/i18n/PR 正文）；tsc+38 测试+CI 绿；重建 bundle/APK/物料/Release；给历史与旧 Release 商标处置建议。 |
| T48 | P1 | game | neon-coaster-xr 画质 | 3A 画质升级（阴影/Bloom/IBL）与自适应性能 | 是 |  | claude/cinematic 分支加 Bloom/PCFSoft 阴影/PMREM IBL/ emissive 升级；PerfGovernor 调分辨率/foveation/粒子；三路线双目 90Hz 各 3 分钟 p50/p95/GPU/温度报告；draw call 守预算；前后对比视频。 |
| T49 | P1 | game | neon-coaster-xr 玩法 | 排行榜接线、计分统一与缺陷修复 |  |  | 接通排行榜/称号 UI 与统一计分；设置持久化；修 8 个已核实缺陷（暂停快捷键/GLB prow/慢动作临界/XR 抢先/浏览器提示/forced-colors/测试预算/导出顺序）；加手柄震动与三档舒适；补 Playwright。 |
| T50 | P1 | game | neon-coaster-xr 真机 | 双目 90fps/晕动/手柄/长稳真人验收 | 是 | 是 | ≤3 测试者完成三路线档位：SSQ 晕动评分、90fps 帧时间、手柄命中震动、30 分钟无崩溃；视频+报告；问题回流。 |
| T51 | P0 | store-clone | depthray-open 新仓 | Depthray 复刻立项与干净室分析 | 是 | 是 | 整合 pico-store-clones 调研、OS6_APP_EXPLORATIONS（Depthray 1.1.6 ¥59.90 已装机）与 Codex catalogue 产物（先读引用不重复）；adb 拉 APK 到 /tmp 静态分析+ego 无头梳理功能；以 stereo-viewer 为内核写立项/架构/里程碑；授权后建 Boulea7/depthray-open MIT 与 v0.1 骨架（玻璃 starter+lint+CI）。 |
| T52 | P1 | research | 商店复刻管线 | 复刻候选 Top10 评分与首批选择 |  | 是 | 基于 pico-store 调研与 249 包清单产 Top10 候选评分（功能/价格/官方能力/可行性/IP 风险/工作量/比赛契合）+干净室边界；与用户确认首批。 |
| T53 | P1 | new-app | 示例游戏产品化 | 成熟示例独立成可发布仓（首选 Orbit Courier） | 是 |  | 从 kit v0.3.0 tag（或 #1 合并后）抽 orbit-courier/echo/postcards 选一独立仓：保留许可台账、独立 applicationId/签名占位、中英 i18n、真机 90fps 证据、Android CI+Playwright、隐私草稿、vibelab；发 v0.1 Release。 |
| T54 | P2 | game | 新空间小游戏 | CC0 素材新游戏垂直切片 | 是 |  | 从 brainstorm/TOP_IDEAS 选 1 个 72h 切片玩法，用 pico-asset-library CC0 素材做 10 分钟可玩垂直切片：白玻璃 UI、zh 默认、五输入降级、lint 0 警、CI 绿、真机录屏；新仓需授权。 |
| T55 | P2 | cli-tool | pico-space-pro-kit Apple 联动 | Apple Watch/Mac 解锁联动原型 |  | 是 | kit internal/mac 加 unlock-watch：检查/引导 Watch 解锁 Mac、pam sudo_local、1Password agent 冲突、佩戴轮询+caffeinate；PICO 佩戴与 Mac 唤醒安全联动（不绕 Secure Enclave/不存凭据）；单测+文档+Mac 真机核对。 |
| T56 | P0 | docs-knowledge | Space Program CN | 12-19 提交作战包与报名执行 |  | 是 | 产 12-19 倒排计划：选 1-2 作品（GazeDrop 证据最全；T10 闭环后 Persona/Buffin 最强）、核对赛规（多窗口/30min soak/开源前缀/测试窗口/rubric）、把 SpaceProgram 投稿素材与四套 kit 收敛为提交清单（账号/实名/认证标需本人）、备齐上传物料与英文 TL;DR。 |
| T57 | P0 | device-qa | 参赛稳定性 | 参赛版 30 分钟 soak 矩阵 | 是 |  | 入选作品跑 30min soak（30s PSS/FATAL/ANR+每 5min 核心交互），产 Passed/内存/热/电报告录屏；Persona 三 ANR 与新崩溃建 issue 修复复验。 |
| T58 | P1 | docs-knowledge | PICO 上架合规 | 隐私政策/备案/软著/分级/签名合规包 |  | 是 | 产每应用中文隐私政策模板（相机/麦/眼动/手势/SPATIAL_DATA/LAN 权限用途）、数据安全表单、IARC、软著/备案口径、keystore 保管流程、Actions 签名方案；列只能本人办的资质/实名/结算。 |
| T59 | P1 | app-polish | 七产品发布工程 | Release 签名/版本/崩溃基线 | 是 | 是 | 7 仓补 release 签名 workflow（Secrets/不入库 keystore）、版本与 applicationId 后缀策略、R8、release WebView 调试开关复查、崩溃/反馈或 support-bundle；≥2 仓产 signed APK 真机验证共存升级。 |
| T60 | P1 | review | 跨产品质量验收 | 多视角评审总报告与用户验收闭环 | 是 | 是 | 完成 W6 VISUAL_REVIEW.md：94 组媒体+7 PR 七视角评分与 P0-P2 清单（媒体路径+时间码）；建交付验收闭环模板；编排用户佩戴 30 分钟走查并记录确认/驳回。 |
| T61 | P1 | docs-knowledge | pico-space-pro-kit 知识同步 | 结论回灌文档宝典与跨仓契约矩阵 |  |  | 把 digest/审计/sweep 已核实公开结论回灌 kit docs 并加 verified-as-of/证据命令；新增 CONTRACT_MATRIX.md 记录 3399/9488/9477/9499/18660/19514/3333 端口协议鉴权与契约测试清单。 |
| T62 | P1 | cli-tool | 跨仓看板 | 生成式 PROGRESS 看板替代未版本化看板 |  |  | 写 scripts/sync-progress-board（或 spacepro progress）从 gh/git/dumpsys/launchctl 生成 docs/PROGRESS.md（9 PR 状态/CI/head/设备包 SHA/owner/截止/T-ID）；可选刷新 agent 默认不装；不改 Codex Downloads 看板。 |
| T63 | P1 | cli-tool | 资源/Worktree 治理 | Worktree/QA 资源收口脚本与清理方案 |  | 是 | 产 scripts/qa-clean.sh（默认 dry-run、白名单清 build/profile/tmp 探针/转码、禁 rm -rf）与 worktree 治理报告：8 Buffin guidance 树逐分支 diff 73dc4750 列遗漏、persona pairing 陈旧回退树处置、各副本体积清单；标注 pico-xr-qa 锚点与 Codex QA 禁动；删除逐项等授权。 |
| T64 | P1 | review | 安全/凭据治理 | Wi-Fi 口令轮换、tailcat key 轮换与脱敏扫描 |  | 是 | 授权后：提醒/协助轮换 Wi-Fi 口令（不复述）；轮换 tailcat key 清日志并验证 15555/ssh/13342 恢复；对 QA 树/brain/private-notes 跑扩展脱敏扫描并给保留/归档建议；落地 T08/T43/T45 补丁。 |
| T65 | P2 | connectivity | fleet 多机协同 | 多机 PICO QA 协同规范与边界文档 |  |  | 读 fleet-access 并只读核对 Codex 跨机隧道用途；写 docs/FLEET_PICO_QA.md（qa-<topic>/claude 服务名约定、跨机 ego-browser 流程、公司机隔离边界）；不含公司机主机名/IP/仓库。 |
| T66 | P2 | assets | 传播素材 | 比赛与社区传播素材终版包 |  | 是 | 复用 make_vr_showcase.sh/render_vr_overlay.swift 产 12-19 交件版（≤3min/2560×1440 封面/1080p/<1.8MB WebP/poster）与中英社区版，过隐私 contact sheet；基于已核查调研整理 B 站/YT/Reddit/知乎文案；发布等授权。 |

## 每项的理由与冲突说明

- **T01 接手前实时状态对账与单一写入者看板**：digest 快照止于 02:44，Codex 03:29 仍提交；Claude 泳道 W1-W26 与 autosync 并行，不对账必双写。　冲突：纯只读；本 worktree docs/ 被 autosync 每5分钟提交，报告写自己新分支或 /tmp。
- **T02 七个在途 PR 最新 head 独立多视角评审**：121 线程未决、外部 PR 零评审 CI 红；需独立于 Codex/swarm 的第二意见，纠正自评 100/100。　冲突：Codex 连续推 head；钉 SHA 标注评审时刻；测试在独立 worktree//tmp；评论 resolve 交授权后单一写入者。
- **T03 121 条未解决评论线程 triage 与修复路由**：Cubic/CodeRabbit/Sourcery 留下 NetSight 回归、GazeDrop 死代码等 P1-P3，不清理阻碍合并与比赛。　冲突：只读取证标注拉取时间；不 resolve 不回复。
- **T04 审计/调研/摘要合并为可执行缺口总册**：知识分散在 /tmp 两份 digest、15 审计、20 sweep、BOARD，接手需单一入口。　冲突：与 W1/W4/W5/W15 重叠；先读已有 handoff 做合并索引，写新分支。
- **T05 OpenLark 主分支能力 1:1 只读矩阵**：用户头号要求；WebView 同构结构性可达但无逐项对照证明无遗漏。　冲突：:3333 是 main 线服务 PID38514，禁重启/碰 data/PG；/Users/ln/open-lark 只读。
- **T06 OpenLark 真实鉴权可重复 E2E 门禁（S2788）**：最后一条用户指令且两次会话头号断点；真机只到登录页，swarm 却记 100/100。　冲突：Codex 同线活跃；编排锁 30-60 分钟窗口；脚本补丁在独立 worktree 基于 483a1ea5a。
- **T07 OpenLark 主线 21 项 CI 红独立修复 PR**：#4304 门禁红多为主线存量；修主线可让 Codex rebase 后变绿，Claude 可独立贡献。　冲突：不碰 #4304 分支；nwverse 仅 push/triage 需守门禁。
- **T08 :3399 总线安全硬化 + Android CI + 文件选择缺口**：总线无 token 可被同设备 App 伪造审批；Android 测试无 CI；附件选择缺口影响真实使用。　冲突：Codex 可能再动同文件；开工 rebase 最新 head 并经编排确认所有权，否则先交补丁。
- **T09 Agent 杀手闭环现状审计与收口方案**：用户 12-03 18:38 最尖锐点名：头显选 Mac 工程直连 Claude/Codex/Antigravity 建会话、免配对；目前仅 debug+ADB 与在途 WIP。　冲突：Codex 第一优先 WIP；Claude 只审计出方案，不碰四个 persona/buffin 树。
- **T10 头显直连三 runtime 建会话端到端录屏验收**：dry-run 发现会话不等于头显内可用；需独立带视频闭环证据与比赛演示。　冲突：头显与 Codex Computer Use/QA 共用；排窗、独立 worker、不并发 install。
- **T11 Persona #21972 rebase 冲突解决包与 CI 准备**：最强 Persona 路线（887 条目 Web 整包、APK 哈希 fe221a8a 已装机）但 CONFLICTING 无 CI，卡住合并。　冲突：PR 分支/集成树归 Codex；Claude 独立 worktree；push 需交接授权。
- **T12 Buffin protocol 7/32 双轨兼容设计**：用户常驻 daemon protocol7 而 PR APK 硬校验 32，直装即 mismatch；杀手闭环直接阻断。　冲突：Codex 03:22 两提交正处理同问题；Claude 独立设计不写 buffin 树。
- **T13 正式免配对路径原型（NSD+扫码+持久信任+Mac 入口）**：auto-pair 仅 debug run-as；正式 APK 无 NSD/相机，2KB buffin:// QR 不可扫；商店产品化必需。　冲突：同主题与 Codex WIP；先交原型/设计，由编排决定移交或独立 PR；避开同 UI 文件。
- **T14 纯白 liquid-glass 设计系统 v1 评审与嫁接**：用户核心审美要求；token 三处漂移、已发布 APK 多深色赛博，是玩具感投诉根源。　冲突：W11 是 Claude 泳道产物，做评委嫁接；token 包独立目录/新仓，不改 Codex PR#1 样式。
- **T15 GazeDrop 图标六候选定稿与 R1001 导出**：现图标 32px 糊成蓝团、配色过近；图标是 PR/商店/比赛第一印象。　冲突：W12 Claude 泳道目录；替换进 gazedrop 走独立 claude/icon PR 或交 Codex。
- **T16 抽取共享 PXRC 图标/令牌 CI 工具**：R1001 校验在 6 仓重复实现；共享工具消除漂移。　冲突：spatial-lint 在 Codex PR#1 演进；在 claude 分支做，#1 合并后 rebase。
- **T17 示例与 APK 头显内视觉证据批量采集**：最新 head/Release 缺对应实机视频，素材多桌面/旧深色态；用户要求 PR 带实机视频。　冲突：头显被 Codex QA 占用；排期、唯一 worker 名；本任务不装包。
- **T18 PR 证据模板与 device-smoke 门禁脚本**：无统一设备证据门禁导致媒体口径漂移与自评假 PASS。　冲突：W23 分支在做 app 生命周期（无进程停 fd3a70a）；先查占用并协作避免重复。
- **T19 Blender 源资产入库与素材许可台账**：无跟踪 .blend 源、3A 材质/模块库缺失，工程散在易清理目录。　冲突：纯素材领域 Codex 未碰；cyber-fan 许可未核不进公开仓。
- **T20 收口 W23：app 生命周期与 app accept 流水线**：缺通用验收流水线，7 APK 安装/哈希/soak 全靠散脚本；是真机验收与比赛 soak 公共底座。　冲突：Claude 自有 worktree 无进程；确认无 agent 占用即继续；禁写 Codex 主 checkout。
- **T21 收口 W24：mcp install/status 四家注册**：MCP 有 36/64 工具但无注册器，Agent 一键接入缺失。　冲突：Claude 自有分支；改活跃 ~/.claude/~/.codex 配置需用户授权。
- **T22 收口 W25：device snapshot 只读巡检**：设备基线散在十多条命令；需可重复快照支撑交接与归因。　冲突：只读设备命令无写入冲突；控制轮询频率。
- **T23 收口 W26：MCP 并发/超时/取消/进度/上限**：串行循环被长工具挂死整个 MCP，Agent 长驻硬伤。　冲突：Claude 自有分支；合并需与 kit PR#1 协调 rebase。
- **T24 MCP 安全注解动作级下沉与只读拦截测试**：只读注解含写动作漏洞，默认只读模式可能被误触发设备写。　冲突：并入 T23 或独立 claude 分支。
- **T25 Kit release 流水线、install.sh 与签名校验**：Release 资产手工上传、二进制 ad-hoc 签名、无安装脚本/Homebrew，不达大厂分发。　冲突：kit PR#1 可能改 CI；claude 分支基于 v0.3.0 做独立 PR，#1 后 rebase；发 Release 需授权。
- **T26 文档漂移/断链/计数校准与链接门禁**：5 处断链损害 Agent 自学承诺；工具计数口径矛盾误导接手。　冲突：claude worktree docs 是 02:33 快照且 autosync 写 research；基于最新 feat 开新 worktree。
- **T27 stream doctor/bench、verify-all-repos 修复、CLI i18n 预留**：60fps/断流归因需端到端指标；验证脚本误报全绿。　冲突：先读 e8c926d 最新 cast/wireless 避免契约重叠；Claude 分支。
- **T28 手柄与腰部追踪器 Day-1 真机验收**：手柄腰带 12-04 到货，内核/脚本就绪但真机零实测，是用户今日等待项。　冲突：Codex 该领域零实测未活跃；排头显窗口；蓝牙配对可能需用户佩戴。
- **T29 PDC SwanHubService 60fps 路线试验**：网页 FLV 固定 30fps，DEX 有 60 符号未产品化；用户要求尽量 60/1080p60。　冲突：与 ps_server 互斥且可能在用三屏；必须用户+编排窗口，禁停活跃通道。
- **T30 拓展坞 DP/HDMI/全功能 C 结构化验收**：4K60 与坞三接口是用户硬件主线；现有 DP 未训练成功、HDMI 仅 4K30。　冲突：官方坞未到则先交 runbook；问卷不得代提交。
- **T31 WiFi7 6GHz 串流基准与网络方案**：设备 WiFi7 但 AP 无 6GHz、主链路落 2.4G；高码率串流前提缺失。　冲突：网络改动需授权；Codex 在搞 FlClash profile，避免同时改网络。
- **T32 第三虚拟屏证据包与工单跟进**：已发售后无工单、缺逐屏证据；用户明确要求反馈。　冲突：只读采集为主；发工单/邮件需用户授权。
- **T33 飞书第二账号真人验收与 B 站推流**：缺第二端主观验收；B 站从未推流；会议是核心场景。　冲突：需第二账号/推流码/在场；olk 写操作 dry-run+授权；禁 SetVideoSettings。
- **T34 抢麦守护长稳与真人通话验收**：守护必要但恢复时延/真人可懂度未闭环，双份源漂移。　冲突：守护 PID21999 在跑；只观测/受控演练。
- **T35 FlClash 分流与 Tailscale 激活验收**：配置推送但未导入验证；Tailscale 未登录；网络组件不闭环影响串流/代理。　冲突：BOARD 定 W14 只读、头显操作归 Codex；Claude 交分析+清单，操作等窗口/授权。
- **T36 HoloVoice 锚定字幕接渲染与多人绑定**：核心承诺的 3D 锚定算出无 UI 消费，Full Stage 只一张 2D 卡；最大能力断层。　冲突：同文件高重叠；经编排确认所有权或先交补丁。
- **T37 真人多说话人 WER/延迟/热功耗评测**：现有证据仅合成语料且误识别；无真人 MR 指标无法判断可用。　冲突：Codex picoaudio QA 可能在用设备；排窗；脚本在 Claude 分支。
- **T38 模型 provisioning 与版本/缺陷收口**：模型只能 ADB 推、版本漂移、PR 小缺陷未修。　冲突：PR#1 归 Codex；独立分支/PR 或补丁。
- **T39 人脸源真实性核实与宣传对齐**：实际 Camera2 而非宣传 SpatialML；夸大有审核/口碑风险。　冲突：与 T36 同仓协调；报告先行。
- **T40 NetSight 主线决策：恢复 MR 旗舰或诚实收敛**：PR#1 合并会使 MR 主界面死代码+Back/权限回归，而材料仍宣传凝视 hack。　冲突：Codex 在面板线 c0b3339；Claude 不写该分支；决策后独立实施。
- **T41 真实看设备检测与世界锚定视频闭环**：2077 时刻物理检测是空 stub、坐标合成；与标杆差距最大。　冲突：Codex 面板线基于 PR 分支；Claude 从 main 开分支，T40 后再合；设备排窗。
- **T42 DLNA/AirPlay/Matter/米家补齐与 home-lab E2E**：用户点名 HA/米家/Matter；DLNA 只能发现不能控、真实闭环未验。　冲突：协议新文件冲突低；独立分支；真实凭据需用户授权。
- **T43 令牌撤销/scope/监听面安全批次**：token 不撤销、scope 越权、默认全网卡无 TLS。　冲突：T40 决策后独立 PR；先出补丁建议避 server.go 冲突。
- **T44 Agent 上下文/扫描入口恢复或营销收敛**：旗舰功能在 PR 中变死代码而比赛材料仍宣传；现状参赛演示会失败。　冲突：Codex 正恢复 capsule consent；Claude 先评审，实施独立树，建议 Codex 守 daemon、Claude 做 UI/图标。
- **T45 载荷加密、持久信任与 Mac 伴侣打包**：载荷明文、信任 TTL 重启失效、Mac 部署在仓库外不可复现。　冲突：线上伴侣 agent 在跑；只加仓库脚本不重启；设备端独立 PR。
- **T46 双人对视真实传输端到端**：核心隔空投送场景仅单机验证。　冲突：仅一台头显；需第二设备/人员。
- **T47 Rainline 改名扫净验收与发布物重建**：2077 商标已入公开历史/Release/视频，比赛可能 IP 驳回。　冲突：改名是 Codex 刚提交；Claude 验证+重建物料，不抢分支；历史改写需授权。
- **T48 3A 画质升级（阴影/Bloom/IBL）与自适应性能**：低模无光影与插画断层是玩具感根源；用户要 3A 质感。　冲突：Codex 做 Tidepost 玩法；图形分支只改渲染文件；设备排窗。
- **T49 排行榜接线、计分统一与缺陷修复**：数据层完整但 UI 零引用、计分两套、多个 HEAD 缺陷影响游玩。　冲突：与 T48 同仓；建议 Claude 游戏分支统一接线/缺陷，Codex 守玩法。
- **T50 双目 90fps/晕动/手柄/长稳真人验收**：只有桌面帧率；激进翻滚无晕动/热数据，不满足 soak。　冲突：设备窗口与 T17/T57 合并；需真人佩戴。
- **T51 Depthray 复刻立项与干净室分析**：用户点名复刻收费官方能力应用并开源；只有 stereo-viewer 切片；Claude 可主导的高价值新线。　冲突：Codex spatial-catalogue-final 正做商店调研；先读其产物；新仓不存在无代码冲突；建仓需授权。
- **T52 复刻候选 Top10 评分与首批选择**：需要系统候选池而非只做 Depthray。　冲突：与 W2/W21/Codex catalogue 重叠；做收敛评分。
- **T53 成熟示例独立成可发布仓（首选 Orbit Courier）**：orbit-courier 工程最严谨但困在 examples；是扩充游戏矩阵最快路径。　冲突：Codex 高频改这些示例；从 tag/合并后抽取，不从其工作树拷贝；新仓无冲突。
- **T54 CC0 素材新游戏垂直切片**：用户要多款小游戏与 3A 质感；Claude 泳道已有点子与 3.2G 素材。　冲突：全新仓 Codex 未碰；只用许可明确素材。
- **T55 Apple Watch/Mac 解锁联动原型**：用户称解锁联动很重要；目前仅文档与 watch-check 命令。　冲突：Codex 未碰；改 PAM/系统设置需授权，默认 dry-run。
- **T56 12-19 提交作战包与报名执行**：截止 15 天、物料齐零提交；员工 COI 需本人；硬窗口。　冲突：素材在 Codex QA 树只读复用；报名/COI 本人决定，不代提交。
- **T57 参赛版 30 分钟 soak 矩阵**：赛规硬性要求；现仅短 QA 且 Persona 有 ANR。　冲突：设备窗口与 T17/T50 合并；独立报告目录/worker。
- **T58 隐私政策/备案/软著/分级/签名合规包**：全 debug 侧载缺合规材料；国区上架与比赛都需要且只能本人主体办理。　冲突：纯合规文档；公司主体信息不入公开仓；衔接 T25/T59。
- **T59 Release 签名/版本/崩溃基线**：全 debug 签名、vc1、版本漂移；商店/Gatekeeper 要求正式签名。　冲突：各 PR 归 Codex；CI 签名走独立 PR；密钥/Secrets 需用户参与。
- **T60 多视角评审总报告与用户验收闭环**：反复出现自评通过而用户不认可；需独立评审+用户确认机制。　冲突：评审对象含 Codex 最新媒体；报告在 Claude 分支；走查需用户时间。
- **T61 结论回灌文档宝典与跨仓契约矩阵**：新知识只在 /tmp/Claude 目录；用户要求沉淀进 kit 供任意 Agent 自学。　冲突：在新 worktree 基于最新 feat 做，避开 autosync docs 与 Codex 文档提交。
- **T62 生成式 PROGRESS 看板替代未版本化看板**：Codex 看板在 Downloads 易失且漂移；多 Agent 需权威单一事实源。　冲突：只读权威源；产出在 Claude 分支。
- **T63 Worktree/QA 资源收口脚本与清理方案**：约 11.7G 副本+5.5G QA 树+多 daemon，并发构建时 CPU/内存/锁先瓶颈。　冲突：清理对象含 Codex 活跃树与存活 QA 会话；只出方案/dry-run。
- **T64 Wi-Fi 口令轮换、tailcat key 轮换与脱敏扫描**：真实凭据/隐私残留在日志与媒体；大规模并行与传播前必须处置。　冲突：tailcat 桥是在用通道；轮换需维护窗口，禁断活跃通道；不读 rollout 敏感行。
- **T65 多机 PICO QA 协同规范与边界文档**：Codex 已跨机跑 remote；需统一服务命名与边界防冲突/事故。　冲突：Codex 正跨机；只文档/只读；守公司隔离。
- **T66 比赛与社区传播素材终版包**：PR 需视频、比赛需交件、社区传播需要多平台物料；流水线已有但口径旧。　冲突：脚本在 Antigravity brain 只读复用；Codex QA 树素材只读；不代发布。
