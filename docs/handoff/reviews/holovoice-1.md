# PR Boulea7/holovoice-xr#1 四份独立评审合并报告（head `4b3400c1f9f05d9ec51714b1c4216bfbba0c5abb`）

- PR：`Boulea7/holovoice-xr#1`《feat(android): simplify live captions and add headset-local translation》
- Head：`4b3400c1f9f05d9ec51714b1c4216bfbba0c5abb`（分支 `feat/headset-caption-controls`，短 sha `4b3400c`）
- Base：`d0f5fce4ca41abafedc4682724575c990349aac`（`main`）
- 合并来源：正确性、UI/UX、安全、意图与真机证据四份独立评审（均以 `4b3400c` 为评审 head；意图评审另覆盖中间头 `eea776e`，其追加 delta 已复核）
- CI 现状（本次用 `gh pr checks 1 -R Boulea7/holovoice-xr` 复核）：Go Daemon & Python Local ASR、PICO OS 6 Spatial Compose APK、WebSpatial React、Zero-Leak/Binary Hygiene/Docs Audit、GitGuardian、cubic 均 pass；CodeRabbit/Sourcery 为 skipping。四份评审各自跑过 Android JVM 测试（head 上 44 个）与 Go 包测试，全绿
- 抽查方法：已下载 `gh pr diff 1`（53 文件、+3515/−2168），并在本地干净检出（HEAD 恰为 `4b3400c`、工作树 0 改动）逐行核对 Top 主张。每条保留项标注【已核实】（本次直接读码/读 PR 元数据确认）或【待核实】（源自评审、本次未逐行复核，修时对照行号）
- 脱敏：不写真实局域网 IP、设备序列号、个人姓名；场景中的主机地址一律作 `<private-ip>`；`127.0.0.1`/`localhost` 是代码里的回环常量，保留以定位问题

## 一句话结论

**需修改后再合并：不建议直接 merge，但不需要重做。** 工程底子是生产级的——无 mock 假字幕链路、CI 全绿、导出字节级测试真实、离线翻译脚本供应链校验严谨、diff 无密钥泄漏。但有 2 个阻断项必须先关门：默认部署形态下 daemon 的本地信任边界可被同机任意恶意网页跨域读取和控制（安全），以及干净 APK 首装没有零电脑可用路径、PR 缺少 PICO 真机端到端验收证据（交付）。另有 10 组主要问题，其中 M1–M3 是核心字幕链路的真实功能缺陷。问题大多是局部逻辑与文案/加固，按文末顺序修复即可。

合并后计数：**阻断 2 项；主要问题 10 组；次要/细节 53 条（按文件分组）；复核剔除 1 条、降级 1 条、确认误报 6 类**。

---

## 阻断项

### B1. daemon 本地边界对浏览器流量全开：CORS `*` + 回环免 token + WS Origin 不校验【已核实】

这是安全评审的 Blocker 1，也是正确性 M5 的 CORS 部分。本次逐行确认：

- `engine/internal/api/server.go:602-613` `corsMiddleware` 对所有响应设置 `Access-Control-Allow-Origin: *`、`Access-Control-Allow-Methods: GET, POST, PATCH, DELETE, OPTIONS`、`Access-Control-Allow-Headers: Content-Type, Authorization`，OPTIONS 直接返回 204；该中间件在 `Handler()` 最外层包裹整个 mux（`server.go:588`）。
- `engine/internal/auth/pairing.go:168-177` `AuthorizeRequest`：默认 `ModeLAN` 下，请求没有 Bearer token 时，只要 `IsLoopbackRemoteAddr(r.RemoteAddr)` 为真（即 TCP 对端是 `127.0.0.1`/`::1`）就放行。
- `engine/internal/api/server.go:201` WebSocket upgrader `CheckOrigin: func(r *http.Request) bool { return true }`。
- 路由接线（`server.go:571-588`）：公开路由为 `/companion`、`/api/v1/health`、`/api/v1/pair/start`、`/api/v1/pair/claim`；`/api/v1/transcript`（全量字幕读取/DELETE 清空）、`/api/v1/config`（PATCH 可改 `translate_url`，之后全部字幕会被转发到攻击者端点）、`/ws/captions`、`/ws/companion` 都挂 `requireAuth`，但回环信任使这些保护对本机浏览器流量形同虚设。
- 全仓没有 Host 白名单，DNS rebinding 可把域名解析到回环地址后以同源身份访问。

**利用场景**：用户在跑 daemon 的 Mac 上开着浏览器处理敏感会议，随后访问一个恶意网页。页面 `fetch("http://127.0.0.1:9488/api/v1/transcript?format=json")` 属于简单请求，响应带 `ACAO: *`，JS 可直接读取全部字幕与说话人；带 JSON 的 PATCH/DELETE 经 OPTIONS 预检（被全局 CORS 放行）后同样可达；页面还能直接开 `ws://127.0.0.1:9488/ws/captions` 收实时流。无需配对码、token 或用户交互。

**归因说明（重要）**：CORS、回环信任、`CheckOrigin` 这些核心行**不是本 PR 新增**——`engine/internal/auth/pairing.go` 不在本 PR 的 53 个改动文件中，diff 里也搜不到 `Access-Control-Allow-Origin`/`CheckOrigin` 的增删行。但本 PR 把零安装 `/companion?code=` 配对页做成了头条路径、新增页内 claim 客户端（`companion_page.go` 的 JS 在 diff 中），且修改了 `server.go`；README 还文档化了 `--listen 0.0.0.0:9488` 的部署方式。因此这条边界是本 PR 主打功能的实际安全边界，应在合并前做最小加固（修复顺序阶段 1），或由维护者明确书面接受 LAN 威胁模型并在 README/UI 显著声明。

### B2. 首装没有零电脑可用路径，且 PR 缺 PICO 真机端到端证据【已核实】

合并 UI/UX 评审 Blocker B1 与意图评审 Major M1。两部分均经本次核实：

**产品路径断裂（代码与资源事实）**

- `android/app/src/main/assets` 目录不存在，APK 不打包任何模型；`OfflineModelRegistry.candidateModelDirs()`（`models/OfflineModelRegistry.kt:51-60`）只查 `getExternalFilesDir/models`、`filesDir/models`、`/sdcard/Android/data/dev.holovoice.xr/files/models`、debug 包目录和 `/data/local/tmp/holovoice-models`，即模型只能靠 `scripts/push-offline-models.sh` 经 ADB 推送。
- 默认 tier 是 `ON_DEVICE_OFFLINE`。模型缺失时欢迎页（`ui/SpatialMrCaptionsView.kt:349-366,399-402`）把主按钮换成「语音与翻译」+「重新检查」，详情文案直接是 `spatial_models_missing_hint`（`res/values-zh-rCN/strings.xml:67`）：「在电脑运行 scripts/push-offline-models.sh 安装模型，再点『重新检查』。也可以选择其他语音来源。」持久横幅 `status_models_missing`（strings.xml:29）同样要求推送脚本或切换 Mac 算力。
- 其余逃生路径都需要专家配置：Mac daemon URL+配对 token、云 API key、或手机伴侣（而手机伴侣在默认配置下也给不出可用 QR，见 M8）。

**真机证据缺口（PR 作者自述 + 媒体目录事实）**

- PR body 验证章节明确写道：文档选择器测试在 Android 15 ARM64 模拟器进行，「used a standard Android activity to host the picker in place of the PICO spatial activity」；并自述「Recording, stopping and using the document picker while wearing the headset remain untested on this build」。
- PR 附带的头显图片只有 `docs/media/caption-controls-headset.png`（2480×1520，内容是空闲欢迎页、一个开始按钮）；`phone-companion-pairing.png` 是 390px 手机页，PR body 注明其取自 `d986556` 时期、早于 reconnect/export 更新；PR 没有视频。`docs/media/` 里其余三张是 v0.2.0 旧深色素材。
- SAF `ACTION_CREATE_DOCUMENT` 选择器从 PICO 空间 Activity 宿主启动在 PICO OS 6（GMS-free、DocumentsUI 可用性不确定）上是否成立，正是最需要真机验证的集成点；失败时有 `export_failed` 兜底（不会崩溃），但 advertised 的 SRT/VTT/MD 保存可能在头显上不可用。

**影响**：比赛评委或早期用户装 release APK、授权麦克风、点「开始字幕」后，会被引导去跑 ADB 脚本，核心承诺开箱不可用；同时本工作流对 PICO 交付的验收标准是真机截图/视频与实际功能回读，当前 PR 证据停留在模拟器 + 合成音频 + 预配置真机。

**合并门槛**：(a) 合并前在 head 精确 OID 的 APK 上补真机录屏/截图（开始→真实双语字幕→设置/翻译→纪要抽屉→选格式→系统选择器→文件回读，含 enrollment 与本地翻译状态），素材入 `docs/media/` 并贴进 PR；若选择器无法在空间 Activity 内启动，改为普通 Activity 宿主并真机验证。(b) 本轮先消除用户死路：把裸脚本路径文案换成通俗的「安装离线模型」引导（步骤+文档链接/二维码），缺失态主行动打开语音与翻译并展示 Mac/手机替代路径的准备状态；模型打包或应用内下载可开后续任务，但至少要有 `docs/CONTEST_SUBMISSION_KIT.md` 式的演示机 provisioning 与 30 秒重置 runbook。

---

## 主要问题

### M1. PHONE_COMPANION 下可选 daemon 链路断开，会杀掉仍健康的 :9490 直连手机会话【已核实】

来源：正确性 M1。完整调用链本次已走读确认。

- `HoloVoiceController.kt:559-600` `startPhoneCompanionSession()` 先无条件启动 `PhoneCompanionReceiver`（头显 `:9490`），其 `onAudio`（:572-586）在端侧引擎就绪时走 `onDeviceEngine.acceptAudio(...)` 本地识别——这条路径不依赖 Mac。
- 随后 `:602-613` 探测 daemon 健康，成功才 `startDaemonSession(config, ComputeTier.PHONE_COMPANION)` 开第二条 WS（`:607`）。
- 该 daemon WS 的 `onDisconnected`（`:538-543`）在代际匹配且会话仍请求时无条件调用 `handleRemoteTierDisconnect`。
- `handleRemoteTierDisconnect`（`:660-689`）的故障转移分支条件是 `config.provider != ProviderKind.PHONE_COMPANION && config.autoRouteComputeTier && onDeviceEngine.isReady`；手机档落入 `else`：`stopSession(userRequested = false)` + ERROR 横幅「reconnecting need offline models」。
- `stopSession(false)` → `closeSessionInputs(null)`（`:870-888`）：`onDeviceEngine.resetSession()`（:875）且 `phoneCompanionReceiver.stop()`（:884），`:9490` 服务关闭。

**后果场景**：手机直连 `<private-ip>:9490`、端侧识别正常；Mac daemon 重启、Mac 睡眠或 Wi-Fi 漫游导致可选的 `:9488` WS 断开 → 头显翻 ERROR、`:9490` 被关、手机字幕中断，而零 Mac 直连路径本来完全可用。浏览器 QR 流程中头显自身 daemon WS 断开也会结束头显事件订阅（手机页镜像独立继续）。

**修复**：在 `PHONE_COMPANION` tier 的 daemon 断开回调里只置非致命横幅（如「daemon 中继不可用，手机直连正常」），不调用 `stopSession`；只有 `PhoneCompanionReceiver` 自身错误/停止或用户按 Stop 才拆除；把 daemon 连接状态与 receiver 会话状态分成两个状态字段。补一个控制器测试：daemon WS 断开后 receiver 仍在、`sessionRequested` 仍为 true。

### M2. 空间卡片 `take(3)` 只按方位角排序，会永久遮蔽右侧当前说话人【已核实】

来源：正确性 M2。

- `ui/SpatialMrCaptionsView.kt:261`：`sortedVisible = inFovSpeakers.sortedBy { state.projections[it.id]?.relativeAzimuthDeg ?: 0f }`，只按投影方位排序。
- `:289` 内嵌平面 Row 与 Peripheral HUD 分支都渲染 `sortedVisible.take(3)`；而全舞台分支 `:274-283` 正确地用 `sortedVisible.maxByOrNull { it.lastSpokeMs }` 只显示当前说话人。
- `CaptionStateMachine.kt:910-916` 自动座位方位按序号取模：`0°, -30°, +30°, -52°, +52°`。前五个 interlocutor 升序为 `-52, -30, 0, +30, +52`，`take(3)` 恒保留最左三个；`+30°` 的第三位说话人即使正在发言也在集合外。投影缺失时可见性默认 `IN_FOV`（`SpatialMrCaptionsView.kt:108-110`），所以不会出现离屏箭头。
- 结果：四人以上会议中，右侧活跃说话人的实时卡片从空间/主窗口/HUD 消失（飞书/剧情视图仍有）；第四个说话人的新字幕永远挤不掉左侧陈旧卡片。

**修复**：先按 `lastSpokeMs`/`active` 选活跃集合（如 `sortedVisible.sortedByDescending { it.lastSpokeMs }.take(3)`），再对入选卡片按方位布局；或保证 `state.latestSpeakerId` 必入渲染集。Peripheral HUD 行用同一规则。加排序/选卡单元测试。

### M3. 定稿字幕在 utteranceId 不一致时不再清除说话人 live partial（回归）【已核实】

来源：正确性 M3。已与 `main` 基线对比确认行为变化。

- Head `CaptionStateMachine.kt:459-462` 定稿分支只移除 `it.value.utteranceId == segment.utteranceId` 的 partial；`main` 基线同一位置是 `nextPartials.remove(segment.speakerId)`——无条件清掉该说话人的 live partial（翻译携带仍要求 ID 匹配）。
- `HoloVoiceUiState`/`CaptionStateMachine.kt:99-100` `latestCaptionForSpeaker` 优先返回 `activePartialBySpeaker[speakerId]`，所以残留 partial 会一直作为该说话人的「最新字幕」渲染（带「…」临时态）。
- ID 不一致是现实路径：Go 本地 worker 桥在消息缺 `utterance_id` 时每条生成新 ID（`engine/internal/providers/local.go:751-754`，`local-utt-<seq>`）；第三方 OpenAI 兼容/whisper 桥不保证 partial/final 共享 ID。自带端侧引擎和自带 Python worker 每 VAD 段复用一个 `_utt_id`，所以作者自测路径不触发。
- 连带：Stop 时 `retainStoppedPartials`（`CaptionStateMachine.kt:676-687`）会把陈旧 partial 写成 `[Unconfirmed at stop]` 保留行，与已定稿 final 重复进入导出 transcript。

**修复**：定稿分支恢复按 `speakerId` 清除 live partial（或移除该说话人下被本次定稿取代的 partial），保留现有翻译携带逻辑；新增「partial U1 / final U2 同说话人」reducer 测试，断言 partial 被清、不产生重复保留行。

### M4. Stop 排空期迟到 partial 覆盖已保留行并丢失翻译；引擎监听回调缺代际防护【已核实（覆盖机制）；代际问题见下注】

来源：正确性 M4。

- 用户 Stop 时 `stopSession` 先调一次 `retainStoppedPartials` 并清空 `activePartialBySpeaker`（`HoloVoiceController.kt:861-867`）；随后 `closeSessionInputs(drain)` 走 `onDeviceEngine.finishSession { drain.complete() }`（`:877-879`），已在单 sherpa worker 队列里的音频/识别结果仍会在排空窗口回调。
- 每个迟到 partial 在监听里执行（`HoloVoiceController.kt:163-166`）：`ingestCaption` 后若 `!it.sessionRequested && stopDrain != null` 再调 `retainStoppedPartials(next)`。
- `retainStoppedPartials`（`CaptionStateMachine.kt:676-687`）以 utteranceId 为键建 rows，然后 `rows[partial.utteranceId] = partial.copy(text=未确认前缀, retainedAtStop=true)` **覆盖**同 ID 的上一条保留行；新 partial 的 `translation` 为 null。而 partial 分支的翻译携带（`:479-489`）只从 `activePartialBySpeaker` 里的上一条 partial 取，每次 retain 后 map 已空，无法从已保留行继承翻译。
- 导出入口 `exportTranscript`（`:1032-1048`）在 drain 未完成时置 `PREPARING` 并 `withTimeoutOrNull(1500) { drain.await() }`；用户若在异步 `ClausePrefixTranslator` 回填翻译之前点导出，SRT/VTT/MD 最后一条缺翻译，且未确认前缀被重新套到更新文本上。

**注**：评审还称 `sessionGeneration` 是非 volatile `Long`（正确性 m10）——本次复核在 head `HoloVoiceController.kt:106` 看到的是 `@Volatile private var sessionGeneration = 0L`，该条不成立，已剔除（见附录）。但 `OnDeviceSpeechEngine` 的 `onPartial/onFinal` 监听体本身确实没有 controller 代际判断（手机 receiver 回调有 `generation` 守卫，引擎监听没有，只靠引擎内部 `workerGeneration` 门），快速重启场景下的纵深防护缺口仍在。

**修复**：`retainStoppedPartials` 覆盖前合并旧行翻译（新行 translation 为空时沿用 `rows[id].translation`），或让 partial 分支从 `retainedAtStop` 段携带翻译；给引擎 `onPartial/onFinal` 回调加当前 `sessionGeneration` 校验（注册监听时捕获代际或回调内比对）；加 controller 级 drain 测试：Stop 后注入带翻译的迟到 partial，断言保留行翻译不丢、导出内容正确。

### M5. 配对码可在线爆破且无失败限制；所有设备共用一个永久主 token【已核实】

合并安全 Major 2/4、正确性 M5 前半、意图 m9。

- `engine/internal/auth/pairing.go:135-155` `ClaimPairing` 只做过期检查与 `subtle.ConstantTimeCompare`；错误码返回 401 但不计数、不锁定、不节流；只有成功才 `m.activeCode = ""` 烧码。全 `engine/` Go 代码 grep 不到任何 rate limiter（`companion_page.go` 里的 `pairAttempt` 只是浏览器端防过期响应串扰）。
- 码空间 6 位（100 万）、有效期 5 分钟；Go HTTP 服务在 LAN 上每秒可处理数千 POST，300 秒内枚举约 50 万候选在高速 LAN 上可行。
- 成功 claim 返回 `m.token`（`pairing.go:154`）——这是单个持久主 Bearer token（SQLite meta `pairing_bearer_token`），也是 `HOLOVOICE_AUTH_TOKEN`/`--auth-token` 与回环主凭据；所有手机和头显共用同一值，没有设备列表、标签、最后使用时间或吊销端点；轮换只能删 DB meta 或改环境变量，会同时踢掉所有已配对设备。
- Android 侧把 `pairing_token`、`translation_api_key`、`cloud_api_key`、`cloud_app_key` 明文写入 `MODE_PRIVATE` SharedPreferences（`HoloVoiceDaemonClient.kt:343-356,396`，配置类就在该文件内；UI/UX 评审引用的 `network/HoloVoiceConfigStore.kt` 路径不存在，类实际在 `HoloVoiceDaemonClient.kt`）。`allowBackup="false"` 与 release 非 debuggable 是好的，但共享/工程机或 adb/root/恶意应用仍可读取。

**后果**：同 Wi-Fi 攻击者或 LAN 设备上的恶意网页可在码有效期内爆破，成功即获永久 token，读取全部历史与未来字幕、改配置（含翻译 URL）、删 transcript、注入 WS 音频；手机丢失或 token 泄漏后无法单设备吊销。

**修复**：claim 端点加每 IP + 每码失败计数（如 5 次/分钟或连续 5–10 次）→ 指数退避/429/临时锁定，失败 N 次作废当前码并要求重新 `pair/start`，记安全事件计数；考虑 8 位码或延长 TTL、QR 投递为主。中期：每次 claim 签发独立随机 token，只存 SHA-256 + 设备标签 + 创建/最近使用 + 吊销标志，加认证后的设备列表/吊销 UI 与「全部轮换」；主 token 仅留给回环 CLI/adb。Android 敏感字段改用 EncryptedSharedPreferences/Keystore 包裹。

### M6. 头显 :9490 Phone Companion WebSocket 完全无认证、绑定所有网卡、缺资源限制【已核实】

合并安全 Major 3、意图 m10、正确性 n6 相关。

- `network/PhoneCompanionReceiver.kt:68` `ServerSocket(listenPort).apply { reuseAddress = true }` 未指定绑定地址，即监听 `0.0.0.0:9490`；accept 循环无连接数上限。
- `handleClient`（`:107-179`）RFC 6455 握手只要求 `sec-websocket-key`，不校验 token/配对码/Origin；query 参数只解析 `source_role`/`speaker_id`/`speaker_name`。任何 LAN 主机连上后可推二进制 PCM 或 `audio.chunk` JSON，进入同一套字幕/声纹/翻译管线（`HoloVoiceController.kt:572-586`），可注入假说话人字幕与导出记录、消耗云端翻译配额；多开连接 + 1MiB 帧（帧上限存在）可造成头显 CPU/内存压力。
- 对照：Go `:9488` 路径至少有 6 位 claim + Bearer；头显直连路径没有任何认证。该 receiver 仅在 Phone Companion 会话期间启动、Stop 时停止（`HoloVoiceController.kt:884`）。
- 资源限制同样缺失：`engine/cmd/holovoice-daemon/main.go:144-148` 的 `http.Server` 只设 `ReadHeaderTimeout: 10s`，无 Read/Write/IdleTimeout；全 engine grep 不到 `SetReadLimit`，Go WS 帧无大小上限与读 deadline。

**修复**：`:9490` 握手要求同一配对密钥（`?token=` 或 `Sec-WebSocket-Protocol` 校验每会话码/持久 token，码在 sheet 展示），校验 Origin；限制每 peer 并发连接与入帧速率；Go WS 调 `conn.SetReadLimit(1<<20)` 并设读 deadline，HTTP server 补超时（WS 路径注意）；receiver 加并发客户端集合计数（见 m16）。至少在文档与 sheet 明示 `:9490` 是无认证 LAN 信任边界。

### M7. 硬编码英文说话人名泄漏到 zh-CN UI 与导出；中文默认资源不完整【已核实】

来源：UI/UX Major 1、Minor 5，意图 n3。

- `diarize/SpeakerClusteringEngine.kt:46` `defaultSelfSpeaker()` 的 `name = "Me"`；`HoloVoiceController.kt:145` 兜底 `if (speakerId == SELF_SPEAKER_ID) "Me" else "Speaker 1"`；聚类新建说话人的回退名（`SpeakerClusteringEngine.kt:166-172,254-265`）也是英文字面量，无 locale 分支；`RuntimeStrings.isChinese()` 只用于横幅文案。
- 渲染与导出全链路使用该名：`SpatialMrCaptionsView.kt:681` 出现「Me · 我 · 底部停靠」式混排；`FeishuCalmTranscriptView.kt:160` 名册「Me ✓」、`:428` 纪要行；`TranscriptFormatter` 把 `speakerName` 写进 SRT/VTT/MD。`VoiceprintStore` 持久化的默认 profile 会把 `"Me"` 跨启动保留。
- Web 端已正确本地化（`web/src/i18n.ts:175` `selfName: '我'`），可直接参照。
- 资源侧：`android/app/src/main/res/values/strings.xml:143` 默认是英文（`caption_start` = "Start captions"），简体中文只在 `values-zh-rCN`（163 键与默认 parity）；App 内无语言切换（无 `setApplicationLocales`）。目标机系统是 zh-CN 所以截图正常，但英文系统或非 `zh-rCN` 中文配置的头显/评委看到全英文。Web 侧 `web/index.html:2` 硬编码 `<html lang="en">`，React 初始 locale 为 `zh-CN`（`App.tsx:54`），语言切换只改 state，不同步 `documentElement.lang`、不持久化。

**修复**：新增 `speaker_self`（我 / Me）与 `speaker_fallback_n`（说话人 %1$d / Speaker %1$d）字符串；在段创建与渲染两处按 locale 解析保留 id `me` 与数字回退（dock、卡片、筛选 chips、formatter 统一走一个 `localizedSpeakerName(speaker)`）；`VoiceprintStore.loadSpeakers()` 迁移存量默认 `"Me"`。产品默认面向中文，建议把 `values/strings.xml` 改为简体中文、英文移到 `values-en`，或接 Android 13 per-app locale；Web 同步 `document.documentElement.lang` 并持久化选择。

### M8. 手机伴侣 sheet 在默认/HTTP 流程下没有可用 QR 与目标，主按钮不关 sheet；HTTP 手机收音限制未在应用内说明【机制已核实；真实手机 HTTPS 端到端证据缺口属实】

合并 UI/UX Major 2/3、意图 Major 2/m5、正确性 m2/m3。

- `network/HoloVoiceDaemonClient.kt:252-256` `phoneBrowserPage()` 仅当 URL `isHttps` 且 `reachableByPhone`（排除 localhost/127./0.0.0.0/:: 等）才返回 `/companion` URL；默认 daemon 地址是 `http://127.0.0.1:9488`（`HoloVoiceDaemonClient.kt:356`），明文 LAN HTTP 同样不满足。于是 `HoloVoiceController.kt:384-398` 取不到 page 就不调 `/pair/start`、`phoneCompanionPairingUrl = null`；`VoiceprintAndProviderModals.kt:580-600` sheet 显示 `companion_no_web` 文案加裸 `ws://<private-ip>:9490/ws/companion`——而 `PhoneCompanionReceiver` 是 WS-only（握手要求 `sec-websocket-key`），浏览器 GET 拿不到页面，仓库里也没有头显侧 HTML 页。
- `ui/HoloVoiceMainWindow.kt:260-265` 的 `onSwitchToCompanionTier` lambda 只做 `setComputeTier(PHONE_COMPANION)` + `startCaptions()`，**不调用** `spatial.closeCompanionModal()`；关闭回调只接在小「关闭」按钮（`VoiceprintAndProviderModals.kt:578`）和返回手势上。点主按钮后 receiver 在近不透明遮罩后启动，sheet 无「等待手机」反馈，再点因 `sessionRequested` 已 true 而 no-op。
- 安全上下文限制：`engine/internal/api/companion_page.go:162,254-264` 在非安全上下文禁用麦克风并显示明确提示；daemon 无 TLS 监听（`main.go:154` 只有 `ListenAndServe`，无 TLS flag）；头显副标题 `values-zh-rCN/strings.xml:136` 承诺「同一局域网手机扫码打开网页，3 秒变身桌面麦克风」，未提 HTTPS 条件。
- 文档侧本次复核有降级：`README.md:212-216` 已写明「You can pair and read subtitles over plain LAN HTTP. To use a phone microphone, open the same page through an existing HTTPS address trusted by that phone」，中文段同样说明，并指出 ADB reverse 回环地址下头显 QR 需要 phone-reachable HTTPS。所以 README 并非完全误导；真正缺口是应用内 sheet 文案/引导、仓库不提供 TLS/隧道一键路径，以及 PR 验证只用合成 PCM、没有真实手机经可信 HTTPS 的 `getUserMedia` 端到端证据。

**修复（产品上二选一或都做）**：(1) 为明文 HTTP 的 `/companion?code=` 也生成 QR 并 mint 配对码——页面已正确降级为配对/阅读 + 麦克风不安全提示，QR 旁加一行「配对与字幕可走局域网 HTTP；手机收音需 HTTPS」；(2) 给 daemon 加 `--tls-cert/--tls-key`（配 mkcert/自签 + QR 指纹固定）或文档化受支持隧道，并在 sheet 给出入口。同时修 sheet 交互：CTA 后关闭 modal 露出「等待手机音频」 surface，或观察 `phoneCompanionConnected` 把按钮变成「完成」/首次连接自动关闭并在 sheet 内显示 receiver 状态；`phoneCompanionPairingUrl == null` 时把裸 ws 地址换成引导卡（先在「语音与翻译」填电脑 LAN daemon URL 或启动 companion），主按钮在无目标时禁用或改文案。补真实手机 HTTPS 收音验收。

### M9. 麦克风权限永久拒绝后首跑 CTA 被 Toast 卡住，缺持久恢复入口【拒绝路径已核实；状态覆盖交互待核实】

来源：UI/UX Major 4。

- `platform/LaunchActivity.kt:91-106` `onRequestPermissionsResult` 对任何拒绝都只 `Toast.makeText(..., R.string.perm_access_disabled_hint, Toast.LENGTH_LONG)`；没有 `shouldShowRequestPermissionRationale` 分支。
- `LaunchActivity.kt:182-184` `requestMicrophonePermission()` 只请求 `RECORD_AUDIO`；`openAppSettings()`（:191-199）存在但只从 Options 面板（`HoloVoiceMainWindow.kt:149` 一带）可达，欢迎页没有设置入口。
- 永久拒绝（「不再询问」）后重复点「启用麦克风」会立即返回 denied，主按钮看起来仍可点，只有空间合成器里很弱的长 Toast。
- 评审另称模型就绪更新会把 `PERMISSION_REQUIRED` 覆盖成 `ON_DEVICE_READY`（`CaptionStateMachine.kt:193-197` 与 `HoloVoiceController.kt:314-326` 的状态归并），导致已授权/未授权状态在欢迎页显示错乱——这一处本次未逐行复核，标【待核实】。
- 富权限文案 `perm_title`/`perm_subtitle`/`perm_camera_optional_hint` 等在 Kotlin 中零引用（本次抽查 4 个键均为 0 引用，见 m25）。

**修复**：denied 结果写入持久的权限状态与专用横幅（不再只靠 Toast）；`CaptionWelcome` 在 `!state.micPermissionGranted` 时显示「打开应用权限设置」次按钮，直接调 `LaunchActivity.openAppSettings()`；首次拒绝后展示 rationale；修 reducer 中模型状态对权限状态的覆盖；把闲置的权限引导字符串接进来或删除。与 m13（请求 POST_NOTIFICATIONS）一起做。

### M10. 配对码、token、字幕、音频全程明文 LAN HTTP，仓库无 TLS 选项【已核实】

来源：安全 Major 5。

- `engine/cmd/holovoice-daemon/main.go:25` 默认 `--listen :9488`（绑定全部接口），`:144-154` 只有 `http.Server.ListenAndServe()`，没有 `ListenAndServeTLS` 或证书 flag。
- 手机页在 HTTP 源下用 `ws://location.host/...`（`companion_page.go:439` 一带）、claim POST 与 transcript fetch 都走明文；配对码、Bearer token、全部字幕、WS 音频可被同 Wi-Fi 攻击者/ rogue AP/ARP 欺骗嗅探；同源内联脚本（页面是大段内联 JS）在明文 HTTP 下可被 MITM 篡改。
- README 明确让用户在明文 LAN HTTP 上配对/阅读，并让用户「bring your own existing HTTPS address」，但仓库只提供 `adb reverse`（USB），没有 TLS/隧道辅助。
- 这与 M5（爆破/主 token）、M6（:9490 无认证）共同构成该产品最敏感的会议数据边界。

**修复**：daemon 内建可选 TLS（`--tls-cert/--tls-key`，文档给自签/mkcert 与 QR 指纹固定或 mDNS 广播 HTTPS 端口）；或提供受支持的隧道/中继脚本；README 与 sheet 写明 LAN HTTP 威胁模型（仅可信网络），敏感会议用 TLS；配合 m1 安全头/CSP。

---

## 次要问题与细节（合并去重，按文件分组）

状态标签同前；下列条目均来自四份评审并经本次抽查大部分直接确认。

### `engine/internal/api/server.go`

- **m1 无安全响应头**【已核实】：`/companion` 只设 `Content-Type` 与 `Cache-Control: no-store`（`server.go:615-624`），全 engine  grep 不到 `Content-Security-Policy`/`X-Frame-Options`/`X-Content-Type-Options`。页面处理配对码与 token 且含大段内联脚本，建议加 CSP（`default-src 'self'; script-src 'unsafe-inline'` 或 nonce/hash；`connect-src 'self' ws: wss:`）、`nosniff`、`frame-ancestors 'none'`。
- **m2 公开 health 泄露拓扑**【已核实】：`/api/v1/health` 公开注册（`server.go:575`），handler（`:674-723`）返回版本、当前 provider、段/说话人计数、`local_worker.URL` 与探测错误、翻译状态、`auth.mode`/`loopback_trusted`、mDNS 状态。建议匿名只返回 `{"ok":true}`+版本，详细载荷移到 `requireAuth` 后（Android 客户端已带 auth）。
- **m3 HTTP/WS 资源限制缺失**【已核实】：HTTP server 仅 `ReadHeaderTimeout`（`main.go:144-148`）；Go WS 无 `SetReadLimit`/读 deadline（全仓无调用）。补 `ReadTimeout/WriteTimeout/IdleTimeout`（WS 升级路径豁免写超时或单独处理）、WS `SetReadLimit(1<<20)` 与读 deadline、按 peer 限连接数。
- **m4 mDNS 广播可识别实例名**【待核实】：`server.go:281-294` `discovery.Start` 的实例名默认取主机名（`main.go:42` `--mdns-name` 默认空），TXT 带 provider/auth 模式，可能把所有者姓名广播给 LAN。建议默认通用名 `HoloVoice XR`，自定义名 opt-in，TXT 去标识。

### `engine/internal/api/companion_page.go`（手机伴侣页）

- **m5 「旧连接已恢复」提示常驻**【已核实】：`restoring` 只在链接恢复 catch 中置真（`:379`），新 claim 开始时重置（`:351`），但 `socket.onopen`（`:439-444`）只重置 `reconnectCount`/`connection` 并 `renderConnection()`，不清 `restoring`；`renderConnection`（`:247-248`）因此在之后每次健康连接都显示「旧配对码已失效，已恢复上一次连接。」。新增的 `web/src/test/companionPairing.test.mjs:79-83` 只断言 onopen 后出现该提示、未断言清除，等于把 bug 锁定。修法：onopen 确认 `connection="paired"` 后 `restoring=false` 并重渲染，同时补断言。
- **m6 配对中按钮仍呈深色可点样式**【已核实】：`:66` `#pairBtn,.mic-idle,.recording { background: var(--ink); color:#fff }` 的 ID 特异性高于 `:64` `button:disabled { background:#e0e5e5; ... }`，disabled 期间连接按钮保持近黑填充；回车在输入框可重复提交 claim（`pairAttempt` 只丢弃过期响应，仍发请求）。加 `#pairBtn:disabled { ... }` 或把深色规则改为 `#pairBtn:not(:disabled)`，并在提交中禁用表单回车。
- **m7 48kHz 降采样无抗混叠**【已核实】：`downsampleTo16kPCM16`（`:472-483`）按 `floor(i*ratio)` 最近邻抽点；手机 AudioContext 常为 48kHz，3:1 抽点会把高频混叠进 16k ASR。PR 的麦克风传输测试用合成 PCM，真实房间准确率未测。建议优先 `new AudioContext({ sampleRate: 16000 })`（不支持再回退），回退路径改线性插值+简单低通。
- **m8 触控目标与安全区不足**【已核实主体】：按钮 `min-height:44px`、输入高 46px（`:54,59`），`#langToggle` 约 30px（`:65`）；`main` padding 只预留 `env(safe-area-inset-bottom)`（`:29` 与 ≤670px 块 `:86-87`），尽管 viewport 设了 `viewport-fit=cover`（`:10`）。建议主控件 ≥52–56px、语言切换命中区 ≥44px，padding 补 `safe-area-inset-top/left/right`。
- **m9 空闲 meter 轨道像分隔线**【已核实】：`.meter-wrap`（`:132`）始终渲染在禁用的「开始收音」按钮下，4px 灰轨（`:69-70`）在 PR 手机截图里就是按钮下那条细线。建议录音前隐藏或 `meter` 宽度为 0 时透明度 0（已有 `aria-hidden`）。
- **m10 WS token 走 query string**【已核实】：页面 `:428-436` 用 `params.set("token", bearerToken)` 拼 WS URL；服务端已支持 `Sec-WebSocket-Protocol: holovoice-token.<token>`（`pairing.go:205-211` 一带 `ExtractBearerToken`）。改为子协议传 token（服务端升级前读取、无需回显），并加「WS URL 不含 token」的回归测试。

### `android/app/src/main/kotlin/dev/holovoice/xr/platform/LaunchActivity.kt` 与 `AndroidManifest.xml`

- **m11 `POST_NOTIFICATIONS` 从不请求**【已核实】：权限在 `AndroidManifest.xml:11` 声明，但整个 `android/app/src/main/kotlin` grep 不到任何 `POST_NOTIFICATIONS` 运行时请求；删除的首启引导 `syncPermissionStateAndPromptOnFirstLaunch` 是唯一请求点。`targetSdk=35`、目标机 Android 16，全新安装该权限默认拒绝，前台 `microphone` 服务的持续通知（`audio/HoloVoiceAudioService.kt:95-103`）被抑制（测试机当前 granted 是因为 `adb install -g`）。建议在会话启动请求 `RECORD_AUDIO` 时一并请求，拒绝则优雅降级。
- **m12 自定义深链可预填攻击者 daemon 与 token**【已核实】：`AndroidManifest.xml:71-77` 导出的 `LaunchActivity` 带 `holovoice` scheme 的 BROWSABLE intent-filter，无 host 限制；`LaunchActivity.kt:149-157` 处理 `ConnectDaemon` 时执行 `draftDaemonUrl = cmd.daemonUrl`、`draftPairingToken = cmd.token ?: ...`。任意网页/App 可发 `holovoice://connect?url=https://<attacker-host>:9488&token=evil`，用户在 provider 页点一次应用（外加 Android 外部应用确认）就会把佩戴者音频/字幕发往攻击者端点并保存其 token；intent URI 中的 token 还可能进 intent/活动日志。建议深链绝不接受 token（只允许应用内 claim 写入），应用前弹确认框显示目标 host，校验 url 为 http(s) 且无 userinfo，中期改用 Android App Links 验证域名。

### `android/.../state/HoloVoiceController.kt`

- **m13 多手机客户端折叠成一个布尔**【已核实】：`PhoneCompanionReceiver` 内部已有 `ConcurrentHashMap.newKeySet<Socket>()` 客户端集合并在 stop 时全部关闭（`PhoneCompanionReceiver.kt:74,82-94`），但控制器的 `onClientDisconnected`（`:587-595`）对每个 socket 回调都直接置 `phoneCompanionConnected=false`；一台手机断开而另一台仍在推流时 UI 误显断开。建议 receiver 暴露客户端计数，控制器按计数派生连接态。
- **m14 导出静默尊重当前筛选**【已核实】：`CaptionStateMachine.kt:662-667` `generateExportPreview` 用 `state.filteredTranscript`；筛选逻辑（`:118-130`）包含搜索词、仅自己、指定说话人。用户在抽屉里筛了一个说话人或留着搜索词时点 SRT/VTT/MD，导出文件只含匹配行且无提示。建议默认导出全量 `segments`（定稿+保留行），或在预览标题/导出确认里明示「仅导出筛选结果 N 条」并提供「导出全部」。

### `android/.../state/CaptionStateMachine.kt`

- **m15 模型状态可能覆盖权限状态**【待核实】：见 M9。修权限状态归并时一并处理，加 reducer 测试。

### `android/.../ui/FeishuCalmTranscriptView.kt`

- **m16 唯一未样式化的 Button**【已核实】：`:375-377` 导出保存按钮 `Button(onClick = onSaveExport, modifier = Modifier.heightIn(min = HitMin))` 没有 `size`/`colors`；同视图其他按钮（如 `:347-362` 关闭预览）都用 `ButtonDefaults.Regular` + 显式 `buttonColors`。该按钮在 PICO 主题下继承库默认样式，与 app 深色药丸 CTA 语言不一致。改用 `CaptionButton(..., primary = true)` 或补 `size = ButtonDefaults.Regular` + `PrimaryCtaContainer/PrimaryCtaContent`。
- **m17 导出状态不可见且无 live region**【已核实】：状态 `Text`（`:373`）无 `Modifier.semantics { liveRegion = LiveRegionMode.Polite }`；且 `message`/按钮整块位于 `if (state.exportPreviewFormat != null && state.exportPreviewContent != null)`（`:330` 起）分支内，而 `PREPARING` 在 `beginExport` 建预览之前由控制器设置（`HoloVoiceController.kt:1038`）。Stop 后立刻导出的最多 1.5s drain 窗口里三个格式按钮因 `busy` 禁用，但「正在处理最后一句字幕…」无处渲染，点击像没反应。建议把状态行提升到预览分支外（导出工具栏/抽屉头部），加 Polite live region（参照 `HoloVoiceMainWindow.kt:211`）。
- **m18 说话人筛选行不滚动**【已核实】：`:255-277` 的 `Row`（全部/仅自己 + 最多 4 个命名 chips）是普通 Row；整个文件 grep 不到 `horizontalScroll`/`FlowRow`。detached transcript 窗口最小 760×520（`HoloVoiceSpatialApp.kt:47-61`）或长说话人名时 chips 溢出被裁剪。改 `FlowRow` 换行或 `horizontalScroll`。

### `android/.../ui/VoiceprintAndProviderModals.kt`

- **m19 多组选择行不滚动、长标签溢出**【已核实（无滚动容器）】：算力四选一（`:311-320`）、翻译语言五选一（`:347-358`）、翻译后端每行 3 个且标签含「本地模型 (HY-MT / Ollama / MLX)」（`:409-420`，文案在 `model/HoloVoiceModels.kt:141`）；文件内无 `horizontalScroll`/`FlowRow`。最小窗口 + 长本地化标签下尾部选项被挤出触控区。统一改 `FlowRow` 或横向滚动。
- **m20 刷新按钮文案歧义**【已核实】：手机伴侣 sheet 的刷新 QR 按钮（`:598`）复用 `R.string.caption_recheck`（「重新检查」，本义是模型重新检查，见 `SpatialMrCaptionsView.kt:401`），实际动作是重新拉配对 URL/码（`HoloVoiceController.kt:384-398`）。新增 `companion_refresh_qr`（刷新二维码 / Refresh QR）。
- **m21 一批权限/引导字符串是死资源**【已核实（抽查）】：`perm_title`、`perm_subtitle`、`status_idle`、`feishu_title` 在 `android/app/src/main/kotlin` 下引用数均为 0；评审另列 `perm_mic_granted`、`perm_camera_granted`、`perm_camera_optional_hint`、`action_mic_live`、`action_mic_muted`、`spatial_exit_stage` 同样无引用。M9 的权限恢复流程正好可以复用 `perm_*` 文案；不用的键删除以防翻译漂移。

### `android/.../ui/SpatialMrCaptionsView.kt`

- **m22 横向滚动 Row 内的 weight spacer 无效**【已核实】：座位预设 Row（`:194` 起 `horizontalScroll`）内 `:217` 放 `Spacer(Modifier.weight(1f))`；可滚动 Row 中权重不产生预期弹性空间，座位 chips 后紧跟其余控件而不是贴右。去掉 spacer，改用 `Arrangement.SpaceBetween`/固定宽度，或该行不滚动。

### `android/.../ui/HoloVoiceMainWindow.kt`、`ui/GalgameNovelModeView.kt`

- **m23 翻译目标显示原始语言码**【已核实】：`HoloVoiceMainWindow.kt:363` `stringResource(R.string.caption_translate_to, state.providerConfig.targetLang.uppercase())` 渲染「译为 EN」；`GalgameNovelModeView.kt:320-323` 拼 `lang.uppercase() → targetLang.uppercase()` 显示「ZH → EN」。对中文受众是调试式 notation。`translate/ClausePrefixTranslator.kt:474-481` 已有 `languageDisplayName` 映射（当前返回英文/本地名），扩展为中文显示名（英语/日语/韩语/中文）并在两处复用，原始码只放折叠的技术元数据。

### `android/.../asr/OnDeviceSpeechEngine.kt`

- **m24 enrollment VAD 释放无异常保护**【已核实】：`clearEnrollment()`（`:310-319`）第一行 `enrollmentVad?.detector?.release()` 是裸调用，之后才置空 `enrollmentVad` 并清 `onEnrollProgress/Complete/Failed`；对比 `releaseInternal()`（`:447-461`）每个 native release 都包 `runCatching`。若 `Vad.release()` 因 JNI/拆卸竞态抛异常，清理中断，后续 enrollment 帧仍可能喂给已释放 detector（`acceptEnrollmentAudio` → `input.detect`）或旧回调继续触发。把 release 包 `runCatching`，字段/回调清理放 `finally`。

### `android/.../network/HoloVoiceDaemonClient.kt`

- **m25 重命名手写 JSON 转义不全**【已核实】：`patchSpeakerName`（`:219-227`）载荷为 `"""{"name":"${name.replace("\"", "\\\"")}"}"""`，只转义双引号；名字含反斜杠或控制字符（如 `a\b"c`）会产出非法 JSON，daemon 严格解码返回 400，而 `syncSpeakerRename`（`HoloVoiceController.kt:1018-1026`）忽略 `patchSpeakerName` 布尔结果，重命名静默失败（WS 改名走协议编码器不受影响）。改用 `kotlinx.serialization`/`JSONObject`。
- **m26 Android WS URL 带 query token**【已核实】：`:322` `params.add("token=${URLEncoder.encode(token...)}")`，同一客户端的 HTTP 请求已用 `applyAuth` 发 `Authorization: Bearer`（`:65-67` 一带）；query token 会进入代理/网关/诊断日志，属纯暴露。去掉 WS URL 的 token，依赖 OkHttp 头（OkHttp WebSocket 支持加头）；Web 客户端 `web/src/engine/daemonClient.ts:38` 同模式，一并改子协议或头。
- **m27 无 scheme 地址在 QR/凭据辅助函数里被判无效**【待核实】：评审称 `asHttpUrl`（`:276-284`）直接把 `host:port` 交给 `toHttpUrlOrNull()`（要求 scheme，返回 null），而 `toHttpUrl`/`toWebSocketUrl`（`:286-306`）默认补 `http://`/`ws://`；导致 `phoneBrowserPage`、`phoneReceiverAddress`、`credentialOrigin`、`sameCredentialOrigin` 对无 scheme 地址返回 null（无 QR、无按来源 token 记忆、mDNS 选中已存 token 时不复用），但实际 HTTP/WS 调用成功。mDNS/深链通常带 scheme，影响边缘。修法：`asHttpUrl` 对无 scheme 输入同样补 `http://`。
- **m28 密钥明文 SharedPreferences**【已核实】：见 M5。敏感四键改 EncryptedSharedPreferences。

### `android/.../export/TranscriptDocument.kt`

- **m29 导出草稿 restore 忽略 24h 截止**【已核实】：`ExportDraftCache.remember`（`:46-55`）会删除 `lastModified() < now-24h` 的旧文件，但 `restore`（`:61-65`）只要文件名匹配正则且文件存在就读取。SAF picker 可跨进程/跨很久，控制器在内存草稿丢失时回退 `cache.restore(name)`（`HoloVoiceController.onExportDestination` 一带），超期票据可能保存陈旧快照。`restore` 中对超 24h 文件拒绝并删除。
- **m30 草稿明文缓存全文且成功后未立即删**【已核实机制】：草稿在 `cacheDir/pending-transcript-exports` 明文保存会议文本最长 24h（app-private、文件名严格校验，风险有限）。建议 SAF 写入成功回调后立即 `forget` 草稿，会话清除/登出时清目录，并在导出流程说明缓存。

### `android/.../export/TranscriptFormatter.kt`

- **m31 VTT voice 标签未转义说话人名**【已核实】：`:40` `append("<v ").append(speaker(segment)).append('>')`，`speaker()`（`:70-72`）直接返回 `speakerName`；改名含 `>` 或换行时破坏 VTT 标签结构。对标签内名字转义/剔除 `<>` 与控制换行（SRT/MD 侧也做基本清洗）。

### `android/.../translate/ClausePrefixTranslator.kt`

- **m32 翻译探针强依赖 `/v1/models` 列表**【已核实】：`:197-217` 对 LOCAL_LLM/CUSTOM 先 GET `$base/v1/models`，要求 2xx 且 JSON `data` 中存在匹配模型 id（已支持 `:latest` 别名，有测试）；可达的 OpenAI 兼容服务若对 `/v1/models` 返回 404/非 JSON（但 `/v1/chat/completions` 正常）会被报离线，翻译本身不受影响。建议把 404 models 视为「可达、模型未知」，或用一次轻量 chat 探针兜底。
- **m33 局域网地址子串误分类**【已核实】：`isLoopbackOrLan`（`:482-489`）用 `lower.contains("10.")`、`contains("192.168.")`、`contains(".local")` 等；`https://gateway10.example.com/v1/chat/completions` 含 `10.` 会被误判 LOCAL_LLM，影响 AUTO 选路与探针行为（数据仍发往用户配置 URL，无泄漏）。改用 `toHttpUrlOrNull()` 解析 host，按 `isLoopbackAddress()`/精确私网段/`.local` 后缀判断，与 `HoloVoiceDaemonClient.reachableByPhone`（`:264-268`）的严格写法对齐。

### `android/.../audio/`

- **m34 前台服务通知用系统通用图标**【已核实】：`HoloVoiceAudioService.kt:99` `setSmallIcon(android.R.drawable.ic_btn_speak_now)`，是唯一没用项目品牌图标的持久系统表面。换成 HoloVoice 声波/蓝环 mark（注意状态栏小图标需单色透明）。
- **m35 HeadsetMicrophone 语义与测试命名误导**【已核实】：`audio/HeadsetMicrophone.kt:12-23` 是单槽 token：`acquire(enrollmentOnly=true)` 在已有活跃捕获时返回 null（`startRealAudioCapture` 静默 return，`HoloVoiceController.kt:686` 一带），非 enrollment acquire 直接覆盖当前捕获、无引用计数；enrollment 实际靠搭车运行中字幕流的 chunk 回调。`HeadsetMicrophoneTest` 的用例名（`phoneInputLeavesHeadsetAvailableForTemporaryEnrollment`、`enrollmentSharesHeadsetCaptureWhileItIsStillStartingAndDoesNotStopIt`）断言的是拒绝/null 行为而非共享。建议要么实现真正的 ref-counted 共享，要么把测试/KDoc 改成「搭车语义」并对被拒绝的 acquire 记日志。

### `android/app/build.gradle.kts`

- **m36 版本号仍为 0.1.0/versionCode 1**【已核实】：`:16-17` `versionCode = 1`、`versionName = "0.1.0"`（debug 带 `-debug` 后缀，已装包报告 `0.1.0-debug`），而项目对外已发布 v0.2.0、本 PR 是下一功能大版本。合并/发版前 bump，保证升级追踪与产物身份诚实。

### `android/app/src/main/res/`

- **m37 默认资源为英文、无应用内语言切换**【已核实】：见 M7。
- **m38 三端术语不统一**【已核实】：原生中文 tab 为「字幕 / 对话 / 会议纪要」（`values-zh-rCN/strings.xml:6-8`），Web 导航为「空间字幕 / 剧情视图 / 会议纪要」（`web/src/i18n.ts:112-114`）；手机功能在三处分别叫「手机麦克风」（`companion_page.go:112`、strings.xml:23）、「手机伴侣」（strings.xml:13 tier 名）、「手机伴侣麦（零安装桌面拾音）」（strings.xml:135）。建议锁定一份术语表（推荐「字幕 / 对话 / 会议纪要」与「手机麦克风」），Android/Web/手机页共用。

### `web/src/styles/app.css` 与 `web/public/`

- **m39 窄屏展开导航栏覆盖舞台**【已核实】：`.hv-rail.expanded { width: 224px }`（`:49-51`，特异性 0,2,0）在 `@media (max-width:680px)` 块（`:1446-1456`）里没有被覆盖——媒体块只写 `.hv-rail { width: 54px }`（特异性更低），且把 `.hv-stage-main, .hv-stage-main.rail-expanded { inset: 12px 8px 86px 68px; padding: 0 }`（`:1449`）。390px 视口展开 rail 后 224px 栏盖在只预留 68px 的舞台上，遮住约 165px 卡片。修法：窄屏块内加 `.hv-rail.expanded { width: min(224px, calc(100vw - 18px)) }` 并同步 stage inset，或把展开态做成带 scrim 的 overlay drawer/全宽 sheet。
- **m40 说话态高亮被移除、hv-ring 是死代码**【已核实】：`.hv-speaker-anchor.speaking .hv-caption-card` 在 `:393-395` 与 `:1388-1390` 两处都只重设 `box-shadow: var(--sp-glass-shadow), var(--sp-glass-highlight)`，与 resting 的 `hv-glass-elevated` 相同；`@keyframes hv-ring`（`:358-367`）全仓无任何 `animation` 消费者，`SpatialStage.tsx:486-489` 也不渲染 ring 元素。新浅色主题下当前说话卡与 idle 卡视觉无差（仅 z-index/小圆点变色）。恢复说话态：1.5–2px `var(--speaker-color)` 边框/柔和光晕，或给头像加 `hv-ring` 脉冲（含 peripheral 卡 `.speaking` 规则）；不用就删 keyframes。
- **m41 高对比规则 targeting 不存在的 `.hv-input`**【已核实】：`:1429-1432` `prefers-contrast: more` 加强 `.hv-pill-btn, .hv-rail-btn, .hv-provider-card, .hv-input`；`grep -r 'hv-input' web/src --include=*.tsx` 零使用，真实输入是 `.hv-search-input`（`:902-912`，边框仍是深色主题残留 `rgba(215,232,255,0.2)`）与 `.hv-rename-input`（`:961-970`）。把选择器换成真实类并给搜索框浅色主题边框 token。
- **m42 窄屏触控目标低于设计 token**【已核实】：媒体块把 rail/底部按钮设为 `min-height:44/48px`（`:1448,1455`），而 `web/src/styles/tokens.css:13` 声明 `--sp-hit-min: 60px`。空间/触屏场景尽量回到 ≥56–60px，至少主 CTA 达标。
- **m43 Web manifest 仅 SVG 图标且 theme_color 仍是深色**【已核实】：`web/public/app.webmanifest:4-8` 只引用 `/favicon.svg`（`sizes:"any"`），`web/public` 无 192/512 PNG；`theme_color: "#0b101b"` 与浅色玻璃新设计及 `color-scheme: light`（tokens.css）不匹配（`web/index.html:6` 同样有深色 theme-color）。补 192/512 PNG 图标，theme_color 改浅色表面色。

### `web/src/i18n.ts`、`web/src/App.tsx`、`web/src/engine/daemonClient.ts`

- **m44 Web 设置卡命令缺 ASR worker**【已核实】：`i18n.ts:150`（中文）与 `:274`（英文）`setupStep1Cmd` 只有 `cd engine && go run ./cmd/holovoice-daemon --listen 127.0.0.1:9488`；本地 provider 默认连 WS `127.0.0.1:9490` + HTTP 健康 `:9489`（`engine/internal/providers/local.go:29-32`），Python worker 必须按 `README.md:196-206` 单独启动。照卡操作会连上 daemon 但停在 `waiting_worker`、无字幕。在 setupStep2/详情里补 worker 启动命令与端口（或一行组合脚本），注明 `--local-asr-url ws://127.0.0.1:9490/ws/asr`。
- **m45 Web `<html lang>` 不随 locale 同步/持久化**【已核实】：见 M7。
- **m46 Web WS token 入 query**【已核实】：`web/src/engine/daemonClient.ts:38` 拼 `token=${encodeURIComponent(...)}`；与 m10/m26 一起改子协议或头。

### `README.md` 与 `docs/media/`

- **m47 README 主视觉仍是旧深色 UI**【已核实】：`README.md:35` 嵌 `holovoice-xr-preview.webp`（深色 navy 旧界面），`:42` 表格用 `holovoice-xr-poster.png`/`holovoice-xr-qr-poster.png`（深色金边旧手机伴侣 modal，含 loopback 地址图）；本 PR 新增的浅色 `caption-controls-headset.png`、`phone-companion-pairing.png` 只在 PR 描述引用、未进 README。GitHub/比赛访客先看到的视觉身份与实际浅色重设计不一致。把 README hero/表格换成新浅色截图 + 新真机 MR 捕获（或明确标注 v0.2.0 历史素材）；旧 QR poster 的 QR/IP/码已模糊，处理得当。
- **m48 README QR/HTTP 表述需与应用内对齐**【已核实原文，降级处理】：README LAN 段已声明 HTTP 仅配对/阅读、收音需 HTTPS（见 M8）；但「enter the code, or scan the pairing QR on the headset」与 HTTPS 限制不在同一句，读者容易以为默认 HTTP 部署就有头显 QR。随 M8 的产品决策同步改写该段与 sheet 文案。

### `scripts/spacepro-offline-translator.py`

- **m49 头显本地 llama-server 无 API key**【已核实】：`:205` 启动参数含 `--offline --host 127.0.0.1 --port 8080 ... --no-webui`，无 `--api-key`。Android loopback TCP 不按应用隔离，PICO 上任何已装应用都能连 `127.0.0.1:8080` 调 chat/models，消耗 2.3GiB 模型内存/CPU。建议启动时生成随机 `--api-key`（或用支持的 Unix socket），把 key 写入 app 翻译 key 字段/安装文档，`ClausePrefixTranslator` 已支持带 Bearer（`:202,350-352`）。该脚本其余供应链措施（固定 SHA-256、下载校验、tar 成员 basename 白名单无 extractall、staging 路径正则、adb `-s` 串行、license 闸门）经安全评审确认扎实。

### 测试与验收缺口（跨文件）

- **m50 核心修复缺回归测试**：M3 的 utterance-ID 不匹配 reducer 用例；M4 的 controller 级 drain 迟到 partial（带翻译）用例；M1 的 PHONE_COMPANION daemon 断开不拆 receiver 用例；m13 的多客户端计数用例；m5 的 `restoring` 在 onopen 清除断言（现有 `companionPairing.test.mjs` 反向锁定了旧行为）。
- **m51 真机验收用例缺失**：见 B2。建议把真机录屏脚本化（开始→字幕→导出选择器→回读→手机 HTTPS 收音→enrollment→本地翻译状态），产物入 `docs/media/`。
- **m52 安全测试**：为 CORS 白名单/Origin 校验/Host 白名单、claim 限流锁定、`:9490` 无 token 拒绝、WS URL 不含 token 加测试；`engine/internal/api/server_test.go` 已在本 PR 改动，可扩展。
- **m53 版本与发布元数据**：见 m36；发版前同步 versionCode/Name、manifest theme_color/图标（m43）与 README 媒体（m47）。

---

## 与用户要求的差距

1. **真机证据标准未达到。** 本项目（pico-space-pro-kit）与用户既定协作规则要求「用当前证据验收」、PICO QA 默认无头/真机核验并留存截图。PR 的代码与 CI 可信，但 PR 自身的验收证据停在 Android 15 模拟器、合成音频和一台预先 ADB 推送过模型的零售机；最关键的 SAF 文档选择器在 PICO 空间 Activity 上未验证，佩戴中的录制/停止/导出作者明确标注未测。差距是「证据」而非仅代码。
2. **核心承诺的开箱路径断裂。** PR 标题与 README 承诺的「戴上 PICO 开始字幕」在干净 APK 上依赖开发者 ADB 推模型；「手机扫码当桌面麦克风」在默认 LAN/回环配置下头显 sheet 给不出 QR/码，明文 HTTP 不能收音且应用内文案没有 HTTPS 条件，真实手机链路无验证。比赛/评委场景下这是最直接的失分点。
3. **中文产品完成度不一致。** 目标 zh-CN 设备上主流程可用，但默认资源是英文、说话人名硬编码 `Me`/`Speaker 1` 并进入导出文件、翻译目标裸露 `EN/ZH` 码、三端导航与手机功能术语不统一、无应用内语言切换。与「简体中文产品」的要求有可见差距。
4. **敏感会议数据的安全边界需要关门。** 产品处理实时字幕、说话人声纹、会议导出和云端/本地翻译密钥；用户规则对设备与网络信任边界、零泄漏审计有明确要求。当前 head 上：同机恶意网页可借 CORS `*`+回环信任+Origin 全开读取/控制 daemon（B1）；配对码可爆破且 token 永久共用（M5）；头显 `:9490` 无认证全网卡监听（M6）；全链路明文 HTTP 无 TLS（M10）；密钥明文 prefs（m28）。零泄漏 CI 只保证 diff 不含秘密，不代表运行时边界安全。
5. **工作流交付要求本身。** 本次任务要求把四份评审合并为唯一文件 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/reviews/holovoice-1.md`，抽查 Top 主张、标注核实状态、脱敏并给出 Codex 修复顺序——即本文件；未在目标目录创建其他文件。

---

## 建议的修复顺序（给执行者 Codex）

按「先证据与门槛、再核心正确性、再产品路径与本地化、最后清理」推进；每阶段跑完对应测试再进下一阶段。当前仓库检出在 `/Users/ln/Developer/Personal/holovoice-xr`（head `4b3400c`，干净），目标报告在 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/handoff/reviews/holovoice-1.md`。

**阶段 0：补真机证据（不阻塞代码修复，但合并前必须完成）**

1. 在 `4b3400c` 精确 OID 构建的 APK 上，用 PICO Space Pro 真机走完整链路并录屏/截图：授权→开始字幕→真实或生产链路合成双语字幕→选项/语音与翻译→声纹 enrollment→本地翻译状态→纪要抽屉→SRT/VTT/MD→系统文档选择器→保存后文件回读。素材提交 `docs/media/` 并更新 PR body 验证段。
2. 重点验证 SAF 选择器能否从空间 Activity 启动；不能则把导出宿主改为普通 `Activity`（`LaunchActivity.chooseExportDestination` 已封装）并复测 detached 窗口。
3. 用真实手机经可信 HTTPS（临时 mkcert 或隧道）验证 companion 麦克风 `getUserMedia`→16k 上传→头显字幕；同时记录明文 HTTP 的配对/阅读降级表现。
4. 写 `docs/CONTEST_SUBMISSION_KIT.md`：演示机模型 provisioning（`scripts/push-offline-models.sh` 实际步骤）、配对/TLS 准备、30 秒重置 runbook。

**阶段 1：阻断安全加固（小改动、高收益，先做并补测试）**

5. B1：改 `engine/internal/auth/pairing.go`/`server.go`——无 token 的回环信任仅放行非浏览器客户端（请求带 `Origin`/`Sec-Fetch-*` 时拒绝或要求 token）；`corsMiddleware` 改为显式允许列表（同源 `/companion` + 配置的 WebSpatial origin），不再全局 `*`，OPTIONS 按白名单应答；WS `CheckOrigin` 校验 Origin 与 Host/允许列表；加 Host 白名单防 DNS rebinding。补 Go 测试：跨域回环读 transcript 被拒/被 CORS 拦截、白名单 origin 放行、未知 Host 拒绝。
6. M5：`ClaimPairing` 加每 IP/每码失败计数与锁定/退避（失败 N 次作废码），claim 端点加最小限流；补测试。
7. M6/m3：`PhoneCompanionReceiver` 握手加配对密钥/Origin 校验与客户端上限；Go HTTP server 补超时、WS `SetReadLimit`+读 deadline。
8. m1/m2/m10/m12/m26/m49：加安全头；health 详细载荷移到鉴权后；手机页与 Android/Web 的 WS token 改 `Sec-WebSocket-Protocol`；深链移除 token 接受并加目标确认；llama-server 加随机 `--api-key`。
9. M10/m28：daemon 加 `--tls-cert/--tls-key`；Android 敏感 prefs 改 EncryptedSharedPreferences；设备级 token 吊销可作为紧随的后续 PR（先在代码里留 token 表接口）。

**阶段 2：核心字幕正确性（每项配回归测试）**

10. M3：`CaptionStateMachine.kt` 定稿分支恢复按 `speakerId` 清 partial；加 ID 不匹配测试。
11. M2：`SpatialMrCaptionsView.kt` 选卡改为按 recency/active 选 3 再按方位布局，active speaker 必入；HUD 同步；加选卡测试。
12. M1：`HoloVoiceController.kt` 中 PHONE_COMPANION 的 daemon `onDisconnected` 走非致命横幅分支，不调 `stopSession`；拆分 daemon/receiver 连接状态；加测试。
13. M4：`retainStoppedPartials` 合并旧行翻译（或 ingest 从 retained 行携带）；引擎监听回调加 generation 校验；加 drain 迟到 partial 测试。
14. m5：`companion_page.go` `socket.onopen` 清 `restoring`；修正 `companionPairing.test.mjs` 断言。
15. m13：receiver 暴露客户端计数，控制器按计数置 `phoneCompanionConnected`。

**阶段 3：首跑体验、中文与手机路径**

16. B2/M9/m11/m21：缺失模型态改为通俗引导 sheet（步骤+文档链接），去掉用户可见的裸脚本路径；权限拒绝持久横幅 + 欢迎页「打开应用权限设置」按钮 + rationale；会话启动时一并请求 `POST_NOTIFICATIONS`；接活或删除 `perm_*` 死字符串；修权限状态被模型状态覆盖（m15）。
17. M8/m20/m48：修 sheet CTA 关闭/连接后完成态；无 QR 目标时显示引导卡；落地 HTTP QR（带麦克风 HTTPS 提示）或 daemon TLS 一条命令路径；新增 `companion_refresh_qr` 文案；同步 README 与 strings。
18. M7/m23/m37/m38/m45：实现 locale 感知说话人名并迁移存量 `"Me"`；默认 strings 改中文或加 per-app locale；语言码改中文显示名；Web 同步 `lang` 并持久化；统一三端术语表。

**阶段 4：次要清理与发布准备**

19. Android UI 批量：m16 导出按钮样式、m17 状态行提升+liveRegion、m18/m19 滚动/FlowRow、m22 weight spacer、m24 VAD release finally、m25 JSON 转义、m29 draft cutoff、m31 VTT 转义、m32 探针、m33 URL 分类、m34 通知图标、m35 mic 语义/测试命名、m36 版本号。
20. Web/页面批量：m39 rail 窄屏、m40 speaking 高亮+ring、m41 高对比选择器、m42 触控尺寸、m43 manifest 图标/theme、m44 setup 命令补 worker、m6 配对按钮 disabled 样式、m7 降采样、m8 安全区/目标、m9 meter 轨道。
21. 文档/素材：m47 换 README 新图；m4/m47 mDNS 通用名；m30 草稿成功后删除。
22. 全量验证：`go test ./...`（含 engine 新安全测试）、Android `./gradlew test`（当前 44 个测试应全绿并新增用例）、`web` vitest、`make audit`/Zero-Leak；推到 PR 分支确认全部 CI 绿；请评审复核 B1/B2 与 M1–M4 后再合并。

---

## 附录 A：本次抽查中剔除或降级的条目

- **剔除：正确性 m10「`HoloVoiceController.sessionGeneration` 是非 volatile `Long`」。** Head `4b3400c` 的 `HoloVoiceController.kt:106` 实际为 `@Volatile private var sessionGeneration = 0L`（同区 `enrollmentGeneration`、`daemonConnected` 也有 `@Volatile`）。该问题在当前 head 不成立，无需修改；M4 中「引擎监听回调缺代际判断」作为纵深防御建议保留。
- **降级：正确性 m2 / UI/UX M3 中「README 仍承诺明文 HTTP 可扫码收音」的指责。** 本次通读 `README.md:212-216`，文档已明确 HTTP 仅用于配对和阅读字幕、手机收音必须走手机信任的 HTTPS，并说明头显 QR 要求 phone-reachable HTTPS 地址。真实缺口收敛为：应用内 sheet 副标题/文案未声明 HTTPS 条件、默认 loopback/HTTP 配置下 sheet 无 QR 且显示不可用的裸 ws 地址、仓库无 TLS 一键路径、真实手机 HTTPS 链路未验证（即 M8）。
- **B1 归因修正**：CORS 通配、回环信任、WS Origin 全开的核心代码早于本 PR（`pairing.go` 不在 diff；CORS/CheckOrigin 行无 diff 变更）；但本 PR 新增/改写了依赖该边界的 `/companion` 页与 claim 客户端并修改 `server.go`，故仍列为合并前门槛，修复时可按「本 PR 引入的新攻击面」而非「回归」处理。

## 附录 B：四份评审已确认的误报/已修复项（不要重复修）

- Cubic P1「`scripts/spacepro-offline-translator.py` 的 `toybox mv -T` 在目标机不支持」为误报：目标 PICO Space Pro（Android 16/arm64）自带 Toybox 0.8.12，`mv` 用法含 `-T`，评审实测 `toybox mv -Tn` rc=0；设备上 pinned 安装目录完整、`llama-server` 健康且模型 id 与探针匹配。
- 径向座位面板不可达（`SpatialMrCaptionsView.kt:164` 一带）在当前 head 已修：tap 处理按 `mode == RADIAL_SEAT_MAP` 保持面板可见。
- Web partial 字幕对比度 P1 已在 `ee7bd65` 修复：`.hv-caption-text.partial` 使用 `var(--sp-text-secondary)`（浅色玻璃上 `#43545b` 一档），深色残留色已移除。
- 「拒绝麦克风后无测试覆盖」不成立：`CaptionStateMachineTest.kt:69-82` `startingCaptionsWithDeniedPermissionRequestsItAndLeavesTheMicrophoneClosed` 覆盖拒绝路径并断言 `PERMISSION_REQUIRED`/`sessionRequested=false`。
- IPv6/回环 QR 字面量（长格式 `[0:0:…:1]`、`[::]`、`localhost.`）被 `OnDeviceAndTranslationTest.phonePairingRequiresASecurePageReachableByThePhone` 钉死拒绝。
- 早期 enrollment 麦克风归属问题已重构为 `audio/HeadsetMicrophone.kt` 的 acquire/release 模型并有 `HeadsetMicrophoneTest`（语义命名问题见 m35，是文档/命名层面）。
- PR diff 与两张新增截图无密钥、token、真实 IP、序列号或个人数据；GitGuardian 与 Zero-Leak CI 通过；README 旧 QR poster 的 QR/IP/码已模糊。
- 正向确认：原生控件命中目标普遍 ≥60dp（`HoloVoiceTokens.HitMin`）；焦点/高对比轮廓存在；手机页有配对退避、token 恢复、麦克风中断释放、不安全上下文/拒绝/离线文案、aria-live、reduced-motion/contrast 媒体查询；导出取消/失败/已存/另存与 SAF 草稿恢复设计完整；zh 与默认字符串键 parity 163/163；Go SQLite 目录 0700/文件 0600；Android `allowBackup="false"`、服务 `exported="false"` + `foregroundServiceType="microphone"`、app 源码无 `Log.*` 字幕泄漏、动态文本均走 `textContent`。
