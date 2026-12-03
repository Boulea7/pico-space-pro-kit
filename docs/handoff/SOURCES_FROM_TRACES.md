# 工作记录中的高价值信息源

本文把既有工作记录中反复使用、已经验证或值得继续核验的信息源去重归档，供后续开发、排障、评审和交接使用。优先引用公开一手资料；本机文件用于定位证据，不代表可以公开原文。

## 使用边界

- 公开网页仍可能更新；版本、价格、赛程、系统行为与命令参数应记录核验日期，并在引用前复查。
- 本机路径统一用 `~` 或仓库相对路径表示。日志、截图、录屏、会话记录和配置可能含个人信息或凭据，只可本地只读分析，入库前必须脱敏；原始媒体不得直接公开。
- 命令中的设备地址、配对码、会话 ID 等均为占位符。涉及写设备、发消息、建会议、部署或修改系统的操作，仍须单独授权；本文不构成执行授权。
- 另有内部资料，见本机私有笔记。

## 1. 官方产品、下载与支持

| 来源 | 类型 | 为何有价值 |
|---|---|---|
| [PICO 互联下载页](https://www.picoxr.com/cn/software/pico-connect) | 官方下载入口 | 同时区分 Space Pro 与旧款客户端轨道，可核对版本、系统要求、功能说明和正确安装包；也是公开支持信息的入口。 |
| [Space Pro macOS 客户端 20.6.7.8](https://lf-streaming-archives.picoxr.com/obj/pico-streaming-public/deploy_artifacts/pico_connect_pc_swan/macOS_universal/20.6.7/20.6.7.8/PICOConnect-v20.6.7.8-darwin-universal-CN.dmg) | 官方安装包直链 | 已实测签名校验通过的通用 DMG；可复现安装、核对字节数与签名，避免误装旧款客户端。 |
| [Mac 自动更新清单](https://lf-streaming-archives.picoxr.com/obj/pico-streaming-public/deploy_artifacts/pico_connect_pc_swan/macOS_universal/20.6.x_update_v2.json) | 官方更新元数据 | 用于比较下载页版本和客户端更新通道，解释“已装旧版却不提示更新”等差异；清单可能滞后，需重新抓取。 |
| [PICO Developer Center 1.5.1 Apple Silicon DMG](https://lf-picodevelopercenter.picoxr.com/obj/tron-demo/7167235739946588453/releases/545237790/1.5.1/darwin-arm64/picodevelopercenter-v1.5.1-darwin-arm64.dmg) | 官方开发工具直链 | 提供 Cast、ADB、性能 HUD 与 SDK 下载；适合核对原生架构、签名及与串流客户端的 USB 独占关系。 |
| [Space Pro 产品页](https://www.picoxr.com/cn/products/pico-space-pro/) 与 [规格页](https://www.picoxr.com/cn/products/pico-space-pro/specs) | 官方产品事实源 | 硬件、显示、无线和系统要求的公开口径；用于纠正二手报道，并识别官方尚未公布、需要实测的端口与显示细节。 |
| [PICO 支持页](https://www.picoxr.com/cn/support) | 官方支持入口 | 用于提交可复现缺陷、查看支持渠道并跟踪工单；反馈应附脱敏日志、版本、复现步骤和实际影响。 |
| [Apple 雷雳/显示器连接说明](https://support.apple.com/zh-cn/148405) 与 [HDMI 兼容配置](https://support.apple.com/zh-cn/108928) | 官方硬件规范 | 判断 Mac 各接口的显示能力、线材与 HDMI 配置的权威依据，避免把物理连接限制误判为头显故障。 |
| [路由器规格](https://www.mi.com/xiaomi-routers/be-10000-pro/specs) 与 [国内无线频段核准说明](https://wap.miit.gov.cn/jgsj/wgj/wjfb/art/2023/art_4dd2b029e32e459e84c4a8e8fd5aa809.html) | 官方规格与监管资料 | 交叉核对频段、MLO 与地区限制，为无线码率上限、Mesh 回程和 6 GHz 可用性提供事实基础。 |
| [磁吸近视镜片商品页](https://item.jd.com/10238802000353.html) | 配件来源 | 配件选型线索；价格、库存和适配信息易变，引用时必须标注日期并重新确认。 |

## 2. 开发文档、空间 API 与设计规范

| 来源 | 类型 | 为何有价值 |
|---|---|---|
| [PICO 开发者文档](https://developer.picoxr.com/document/discover/faqs-for-project-swan-an) | 官方开发文档 | Project Swan / PICO OS 的一手资料；部分页面是 Next.js，应解析页面数据而非依赖搜索摘要，并逐条核验 SDK 版本主张。 |
| [空间设计单位](https://developer.picoxr.com/document/spatial-design/unit/) 与 [按钮规范](https://developer.picoxr.com/document/spatial-design/button/) | 官方 XR 设计规范 | 提供尺寸、热区等可执行验收依据，可把主观“好 click / 好用”转化为明确检查项。 |
| [平面检测](https://developer-cn.picoxr.com/document/spatial-sdk/plane-detection/)、[空间网格](https://developer-cn.picoxr.com/document/spatial-sdk/spatial-mesh/) 与 [视频材质](https://developer-cn.picoxr.com/document/spatial-sdk/use-video-material/) | 官方空间 SDK 指南 | 深度、网格、权限与视频纹理路线的基础文档，适合制定 2D→3D、空间锚定和 MR 功能的实现计划。 |
| [SecureMR 深度图 API](https://developer.picoxr.com/spatial-api/6.3.4/spatialml/securemr/com.pico.spatial.ml.securemr/-pipeline/get-depth-map.html)、[坐标转换](https://developer.picoxr.com/spatial-api/6.3.4/spatialml/securemr/com.pico.spatial.ml.securemr/-pipeline/uv-to3-d-in-camera-space.html) 与 [结果回读流程](https://developer-cn.picoxr.com/document/pico-kotlin-spatialml/workflows-read-back-results/) | 官方 API 参考 | 明确深度张量、相机空间转换和回读时序，是评估端上深度能力与性能边界的关键资料。 |
| [官方 SpatialMesh 示例（固定提交）](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialMesh/tree/c0d7090a7749e765371e55f852327a362ac73201) | 可构建官方示例 | 比孤立 API 片段更接近可运行实现；固定提交便于复现、比对权限与升级差异。 |
| [WebSpatial](https://webspatial.dev/) 与 [WebSpatial SDK](https://github.com/webspatial/webspatial-sdk) | 空间 Web 上游 | 用于核对空间 Web 标准、SDK 能力和浏览器兼容路线；采用前应确认当前版本与许可证。 |
| [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx) | 离线语音上游 | 离线 ASR、说话人相关能力与端侧部署的上游来源；模型许可、体积和真机时延需分别验证。 |
| [Apple Materials](https://developer.apple.com/design/human-interface-guidelines/materials) 与 [WWDC 材质介绍](https://developer.apple.com/videos/play/wwdc2025/219/) | 官方设计准则 | Liquid Glass、材质层级、可读性和减少透明度适配的权威依据，适合制定纯白、克制、可访问的视觉标准。 |
| [Apple Progress Indicators](https://developer.apple.com/design/human-interface-guidelines/progress-indicators) | 官方交互准则 | 用于确定进度、等待和不确定状态的表达，避免只用动画而缺少明确反馈。 |
| [OpenAI 应用 UI 指南](https://developers.openai.com/plugins/concepts/ui-guidelines.md) | 官方产品 UI 指南 | Markdown 可直接抓取；提供主行动、层级、间距和简洁性的可执行规则。 |
| [WCAG Focus Visible](https://www.w3.org/WAI/WCAG22/Understanding/focus-visible.html)、[Non-text Contrast](https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html)、[ARIA progressbar](https://developer.mozilla.org/en-US/docs/Web/Accessibility/ARIA/Reference/Roles/progressbar_role) 与 [范围属性实践](https://www.w3.org/WAI/ARIA/apg/practices/range-related-properties/) | 开放无障碍标准 | 将焦点可见、非文字对比、读屏数值与进度语义纳入自动和人工验收。 |
| [Blender Principled BSDF](https://docs.blender.org/manual/en/latest/render/shader_nodes/shader/principled.html) | 官方渲染文档 | 玻璃、透射、粗糙度和灯光样片的参数依据，可制作可重复渲染的视觉对照素材。 |

## 3. 投屏、采集与串流

| 来源 | 类型 | 为何有价值 |
|---|---|---|
| [PICO 网页投屏](https://touping.picoxr.com/) | 官方投屏入口 | 免安装接收端即可进入头显投屏链路；裸根路径不代表完整流程，应通过正常配对进入，不收录真实配对码。 |
| [网页投屏前端包](https://lf3-statics-cn.picovr.com/obj/pico-fe-cn/pico/pico_cast_web_online/static/js/main.b06d9d9d.js) 与同目录 `57.bcc0bf87.js` | 官方前端产物 | 可只读分析配对、信令与页面状态，解释空 DOM、跳转和连接失败；哈希文件名变化后需重新定位。 |
| `https://touping.picoxr.com/<配对码>` 与 `http://<头显局域网IP>:3342/cast` | 官方设备服务 | 公网入口可跳转到设备侧 Cast 页面；设备侧状态、开始、结束和流地址构成绕过窗口采集的直连路径。 |
| 设备 `:3342` 的 `/api/cast_status`、`/api/cast_initiative`、`/api/cast_termination` 等接口及 `/test.flv?abr_pts=-800` | 已验证的本地协议线索 | 支持通过 `adb forward` 回环访问并接入 OBS `ffmpeg_source`；应先查状态、处理占用与佩戴/proximity 条件，不把黑帧误报为成功。 |
| `/Applications/PICO Developer Center.app/Contents/Resources/app.asar` 与 `app.asar.unpacked/electron/utils/streaming/` | 本机官方实现 | `swan_dll_lib.js`、`stream_service.js`、`stream_process_host.js` 等可用于理解官方协议、命令字和限制；仅阅读，不修改应用。 |
| `/Applications/PICO Connect.app/Contents/Resources/PICOStreamingService.pkg` | 内置服务安装包 | 可用 `pkgutil --check-signature`、`lsbom`、`xar` 和解包 Payload 做只读审计，理解服务、权限工具、音频驱动与启动项。 |
| `PICO_CLI_NO_TELEMETRY=1 pico-cli capture screenshot --spatial --size 1920x1080 --replace -o <输出.png>` | 已验证采集命令 | 在普通 `adb screencap` 失败时提供有效空间截图；是 CLI 封装、真机验收和 PR 媒体采集的基础。 |
| `adb exec-out screencap --spatial --size 1280x720 -j`、`scrcpy --list-displays`、`scrcpy --no-audio` | 设备采集命令 | 覆盖空间 JPEG、显示枚举与禁用音频劫持；`scrcpy` 相机模式可作为低帧率截图之外的备选，但必须实测帧率与画面来源。 |
| `$(xcrun --show-sdk-path)/System/Library/Frameworks/VideoToolbox.framework/Headers/` | Apple SDK 头文件 | `VTFrameProcessor_*` 与帧对象头文件是硬件光流、帧率转换及可用性版本的权威来源；插帧可能带来拖影，需保留无插帧对照。 |
| `ffmpeg -i <视频> -vf "fps=1/4,scale=640:-1,tile=4x4" sheet.jpg` | 媒体审计命令 | 快速生成接触表，首检登录墙、黑帧、标记帧、隐私泄漏和画面变化；适合作为公开视频发布前的固定步骤。 |

## 4. 本机日志、权限与 macOS 诊断

| 来源 | 类型 | 为何有价值 |
|---|---|---|
| `~/Library/Application Support/PICO Connect TMP/settings.json` 与 `detect_results.json` | 本机配置真值 | 查看音频、锐化、剪贴板、反向控制等配置及屏幕录制、辅助功能、麦克风权限实测状态；配置可能含私有值，公开前须裁剪。 |
| `~/Library/Application Support/PICO Connect TMP/logs/pico_connect*.log` | 客户端日志 | 连接状态、TCC 权限、编码、设置变更和更新检查的主证据；提取时间线时过滤令牌、地址和标识符。 |
| `~/Library/Application Support/PICO Streaming Service/swan/ps_server.log` 及轮转日志 | 串流服务日志 | 包含 USB/TCP 握手、RTT、RPC、码率、音频收发与静音事件；日志量大，应按时间窗和关键词过滤。 |
| `~/Library/Application Support/obs-studio/basic/scenes/`、`basic/profiles/` 与 `logs/` | OBS 场景、配置与时序证据 | 可复用窗口、浏览器源、音频滤镜和输出参数，并定位虚拟摄像头、窗口 ID、媒体源断流和崩溃；公开前移除个人场景名与路径。 |
| `~/Library/Application Support/obs-studio/plugin_config/obs-websocket/config.json` | 本机自动化配置 | 提供 WebSocket 端口与鉴权配置位置；脚本只在运行时本地读取，任何日志、截图和仓库都不得出现密码。 |
| `/Applications/OBS.app/Contents/Resources/locale/zh-CN.ini` | 应用内置本地化资源 | 获取中文菜单的准确文案，使用户操作指引可定位且不靠猜译。 |
| `ioreg`、`system_profiler SPThunderboltDataType SPUSBDataType SPDisplaysDataType SPCameraDataType SPAudioDataType` | 标准只读系统命令 | 一手核验 USB 枚举/速率、DP Alt Mode、显示、摄像头和音频状态，可固化为脱敏探测脚本。 |
| `systemextensionsctl list`、`log show --predicate ...`、`codesign -dv/-dr/--verify` | 扩展与签名诊断组合 | 排查 CMIO/系统扩展未激活、签名拒绝和权限状态；可复用到其他摄像头或网络扩展问题。 |
| Swift `AVCaptureDevice.DiscoverySession`、`CGWindowListCopyWindowInfo`、`NSScreen.screens` 与 CoreAudio 属性查询 | 本机 API 探针 | 比仅凭应用 UI 更可靠地确认系统是否看到摄像头、窗口、显示器和默认输入设备，并验证切换后的实际状态。 |
| `~/Library/Logs/DiagnosticReports/` | 崩溃报告 | 与 OBS/串流日志按时间对齐，区分设置调用崩溃、扩展失败和普通断流，避免仅凭最后一条日志归因。 |

## 5. 设备系统、OpenXR 与真机取证

| 来源 | 类型 | 为何有价值 |
|---|---|---|
| `/vendor/etc/openxr/1/active_runtime.json`、`/product/priv-app/XRRuntime/XRRuntime.apk`、`/apex/com.pico.spatial.runtime_service/` | 设备运行时位置 | 确认实际 OpenXR 加载器、运行时组件与库文件；可只读提取扩展和版本证据，不修改系统分区。 |
| `/system/priv-app/PicoCast/PicoCast.apk`、`/system/priv-app/PicoMirrorCast/PicoMirrorCast.apk` 与相关资源 | 设备投屏实现 | APK 内 DEX、资源和 Web 前端可用于核对分辨率档位、ABR 与协议；推荐 `unzip -p ... | strings` 的只读取证模式。 |
| `getprop`、`dumpsys dropbox --print`、`/proc/cmdline`、`dumpsys window windows` | 启动与系统状态证据 | 区分看门狗复位、用户态崩溃和正常重启，确认焦点窗口与启动原因；时间窗必须明确。 |
| `adb shell wm size`、`dumpsys display`、`dumpsys SurfaceFlinger`、`dumpsys media.codec`、`dumpsys audio` | 显示、编码与音频诊断 | 判断真实显示模式、虚拟显示、编码器、remote_submix 和静音状态，是投屏无声、黑帧、低帧率的共同排障底座。 |
| `ss -tlnp`、`/proc/net/tcp`、`lsof -a -nP -p <PID> -i` | 端口与进程核验 | 验证服务实际监听和连接归属；不要仅凭启动日志或脚本退出码判定服务可用。 |
| `/proc/config.gz`、`/sys/bus/hid/drivers`、`/system/usr/keylayout/` | 内核与输入支持证据 | 核查手柄、HID 和按键布局支持，为控制器兼容清单提供一手依据。 |
| `scripts/spacepro-openxr-probe.sh` 与 `docs/APP_FUNCTIONS_CATALOG.md` | 仓库内探测工具与目录 | 已把扩展提取和设备能力整理成可复用入口；新结论应附命令、日期与原始证据位置。 |

## 6. 无线组网与开源工具链

| 来源 | 类型 | 为何有价值 |
|---|---|---|
| [Tailscale 稳定版索引](https://pkgs.tailscale.com/stable/) 与 [机器可读 JSON](https://pkgs.tailscale.com/stable/?mode=json) | 官方发布源 | 脚本应解析最新版本而非硬编码 APK；下载后仍需核对包名、签名和校验值。 |
| [tailcat](https://github.com/tailscale/tailcat) | 官方开源组网工具 | 无控制面的 P2P WireGuard 通道，可映射 ADB、SSH 与 Cast 端口；构建包路径是 `./cmd/tailcat`，密钥只留本机。 |
| [FlClash Releases](https://github.com/concord-net/FlClash/releases) | 开源 Android 客户端发布源 | 侧载脚本的可跟踪上游；仓库曾更名，固定使用当前 canonical 地址并复核校验和，不公开任何节点配置。 |
| [chiaki-ng](https://github.com/streetpea/chiaki-ng/releases)、[Moonlight Android](https://github.com/moonlight-stream/moonlight-android/releases)、[ALVR](https://github.com/alvr-org/ALVR/releases) | 游戏与串流上游 | 提供活跃维护的发布资产和版本事实；下载脚本应以最新 Release API 复核资产名、架构与签名。 |
| npm `@picoxr/pico-cli` | 官方 CLI | 覆盖诊断、设备、文件、日志、空间截图、UI 自动化、场景树和空间 ML；用 `npm view` 与 `--help` 核对当前命令面。 |
| Homebrew `adb`、`scrcpy`、OBS WebSocket v5 | 成熟工具链 | 组合可完成设备连接、镜像、窗口/浏览器源和无 GUI 控制；纯 stdlib WebSocket 客户端模式已验证，但不得回显鉴权信息。 |
| `cmd/spacepro-sshd/main.go`、`scripts/bootstrap-tailcat.sh`、`scripts/bootstrap-wireless-kit.sh` | 本仓库无线实现 | 纯 Go rootless SSH、PTY/exec、端口映射与引导脚本已形成可复用方案；后续优先修实现和测试，不再散落临时脚本。 |
| `~/.local/bin/spacepro-wireless-*`、`~/.config/spacepro/` 与对应用户 LaunchAgent | 本机部署实例 | 用于核对隧道、麦克风守护和实际运行状态；仅保留可复用配置模板，私钥、地址和私有策略不得入库。 |

## 7. 本仓库知识库与可复用实现

| 来源 | 类型 | 为何有价值 |
|---|---|---|
| `docs/AGENT_ONBOARDING_PLAYBOOK.md`、`skills/spacepro/SKILL.md`、`skills/spacepro-zero-to-hero/SKILL.md` | Agent 入口与上手剧本 | 新会话应先读，了解只读/写操作边界、标准工具链、装机步骤和常见失败，减少重复探索。 |
| `docs/TOOLCHAIN_AND_WORKFLOWS.md` 与 `docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md` | 工具链与架构知识 | 汇总官方工具版本、pico-cli 工作流、显示/OpenXR/AVF 边界及客户端共存规则，是版本核验和路线选择的起点。 |
| `docs/PITFALLS_AND_HARDWARE_BUGS.md` 与 `docs/DEVELOPER_FIELD_NOTES.md` | 踩坑与排障手册 | 沉淀音频抢占、USB/投屏、WebView、FLV、传感器和启动器等实测问题；适合转成官方缺陷报告与回归测试。 |
| `docs/WIRELESS_AND_NETWORKING.md` | 无线与投屏 runbook | 包含无线 ADB、tailcat/sshd、端口映射、4K FLV、本地网络权限和 AP 隔离等闭环步骤；执行前先核对当前环境。 |
| `docs/MAC_THREE_DISPLAY_FIELD_REPORT.md`、`docs/MAC_DISPLAY_CHECK.md`、`internal/mac/` | 显示拓扑现场报告与实现 | 保存 EDID/时序、接口切换、编码遥测和 QA 清单，并提供 `--json`、`--dry-run`、`--stream-status` 的标准只读 CLI。 |
| `docs/SPATIAL_DEV_ROUTES.md` 与 `docs/DISTRIBUTION_AND_STORE.md` | 开发及上架路线 | 对齐 Unity、Spatial Compose、WebSpatial、OpenXR/NDK、SDK 版本矩阵、16 KB 对齐、打包与商店要求。 |
| `docs/ECOSYSTEM_AND_REVIEWS.md`、`docs/COMMUNITY_PLAYBOOK_AND_ECOSYSTEM.md`、`docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`、`docs/IDEAS.md` | 生态、创意与选题库 | 将公开报道、真机实测和创意按证据等级整理；后续应持续记录来源、日期、兴趣和未验证问题，而非只收结论。 |
| `docs/CONTESTS_AND_AWARDS.md`、`docs/CONTROLLERS_AND_TRACKERS.md`、`docs/VISIONOS_MIGRATION_AND_PITFALLS.md`、`docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md` | 专项知识 | 覆盖赛事硬规格、配件首日验收、visionOS 迁移和离线 AI，可直接转成检查清单与交付计划。 |
| `internal/cast/`、`tools/spatial-cast/`、`tools/spatial-lint/` | 可测试实现 | Cast 客户端、直连采集与 Spatial UI Linter 已产品化；新传输方式应复用接口并补测试，不再维护平行脚本。 |
| `scripts/zero-leak-audit.sh`、CI 工作流与各应用仓库的质量门禁 | 发布治理 | 零泄漏、16 KB ELF、Go race、文档链接、CJK/文档同步和截图规则可形成统一门禁；绿灯后仍要检查测试深度。 |

## 8. 真机 QA、视觉证据与发布素材

| 来源 | 类型 | 为何有价值 |
|---|---|---|
| `~/Downloads/PICO-XR-QA-2026-12-03/install.jsonl` 与后续日期目录中的安装台账 | APK↔设备字节证据 | 记录包名、前后 SHA-256、安装时间、成功状态和 `device_bytes_match`，是交付与回滚审计的核心格式。 |
| `~/Downloads/PICO-XR-QA-2026-12-03/asr-verified.json`、`mt-verified.json` 及 QA 脚本 | 真机功能回执 | 保存模型加载/推理时延、字幕与翻译结果、缺模型拒绝等边界；公开时移除测试语料中的个人信息。 |
| `~/Downloads/PICO-XR-QA-2026-12-03/` 与 `~/Downloads/PICO-XR-QA-2026-12-04/` | 原始 QA 证据库 | 含显示测量、协议回归、截图、日志、升级/回滚回执和哈希清单；多数文件仅限本机，引用应提取脱敏结论。 |
| `~/Downloads/PICO-XR-UI-2026-12-03/`、`~/Downloads/PICO-XR-UI-2026-12-04/` | 最终视觉交付目录 | 自包含离线相册、改前对照、总览图、中文验收与版本清单，可作为 PR 媒体和视觉复验的模板。 |
| `多角度视觉验收.md`、`验收与版本.md`、`设计参考与技能.md` | 验收方法与事实索引 | 坐标色值、alpha、焦点、帧高光位移、哈希、CI 和未验边界均有明确记录，避免“看起来不错”式验收。 |
| 临时验收工作目录中的 `audit-delivery.py`、`compose-evidence.py`、`match-installed.py`、`verify-gallery.cjs`、`pr-states.py` 等 | 证据流水线源码 | 已实现哈希绑定、图册行为回归、PR/CI 汇总与交付审计；临时目录易失，应筛选通用部分迁入仓库 `scripts/` 并补测试。 |
| 回滚目录中的 `ROLLBACK.md`、升级/回滚 JSON 与服务切换回执 | 变更留痕模板 | 记录前后 PID、正式程序哈希、响应哈希、数据与配对状态保留情况，是原位服务升级和回滚的复用范式。 |
| `cwebp`、`sips`、`ffprobe`、`ffmpeg framemd5`、`apksigner verify`、`aapt2 dump badging` | 媒体与 APK 校验命令 | 可核验尺寸、时长、帧变化、签名和包元数据；公开媒体还应执行逐帧隐私审计。 |
| [NPS Dead Mesquite 素材授权页](https://npgallery.nps.gov/AssetDetail/F44FF828-155D-4519-3E8CDA6F43338416) | 公有领域素材来源 | 提供可追溯的公开授权链路；保存授权页与获取日期，不以“网上找到”替代许可证据。 |
| [AffectUI License](https://www.affectui.com/license)、[Terms](https://www.affectui.com/terms) 与本地组件目录中的 `catalog/source.json` | 商业组件授权事实源 | 决定组件能否复用、修改和再分发；官网 JS 渲染失败时核对仓库内自述，但不能用自述替代正式条款。 |
| [Lucide License](https://lucide.dev/license) | 开源图标许可 | 成熟图标集的 ISC 许可来源；优先复用项目已有图标并保持风格、尺寸和许可证一致。 |

## 9. 公开评测、竞品与赛事

| 来源 | 类型 | 为何有价值 |
|---|---|---|
| [Space Pro 首发评测视频](https://www.bilibili.com/video/BV1KJkvzvEfP) | 第三方深度评测 | 可用于交叉核对硬件口径、真实演示和交互细节；视频中的演示是创意线索，不应冒充自研能力或官方承诺。 |
| [Road to VR 发布报道](https://roadtovr.com/pico-space-pro-launch-date-specs-price/) | 第三方报道 | 与官方规格页交叉验证发布日期、规格和价格；冲突时以官方与真机证据为准。 |
| [公开发布直播](https://live.bilibili.com/22057116) 与 [Bilibili API](https://api.bilibili.com/) | 公开活动与元数据入口 | 可核查公开投稿、时间和作者信息；请求遵守站点规则，不采集非公开个人数据。 |
| [PICO Space Program 中国赛](https://spaceprogram-cn.picoxr.com/) | 官方赛事来源 | 赛程、评分维度、素材规格、稳定性和利益冲突条款的一手来源；所有截止日期与规则在提交前重查。 |
| [Build with AI — PICO Space Program](https://pico-space-program.devpost.com/) | 全球赛事规则 | 提供奖金、截止时间和参赛资格条款；不同赛区规则不可混用，资格问题应依据原文判断。 |
| [Depthray 商店页](https://store.picoxr.com/cn/detail/1/7687668893993123845)、[Woodford XR](https://www.woodfordxr.com/) 与 [公开讨论](https://www.reddit.com/r/virtualreality/comments/1xir8sr/depthray_v110_is_out_realtime_2dto3d_video_player/) | 竞品与用户需求来源 | 用于核对端上 2D→3D 的产品定位、版本和权限；社区反馈可发现差异化需求，但需与官方 API 能力分开标注。 |

## 10. 设计实现参考与独立评审

| 来源 | 类型 | 为何有价值 |
|---|---|---|
| [Callstack Liquid Glass（固定提交）](https://github.com/callstack/liquid-glass/blob/b7fd5abbabcd1dc5233d35c97c3f51bcb407d015/ios/LiquidGlassView.swift) | 原生材质实现参考 | 可研究平台能力与降级策略；固定提交确保评审引用稳定，不能替代目标平台实测。 |
| [Drei MeshTransmissionMaterial（固定提交）](https://github.com/pmndrs/drei/blob/bf6f4addf47467d3885de272d94ca5127f6ef68f/src/core/MeshTransmissionMaterial.tsx) | Web 玻璃材质实现 | 提供 transmission、backside、samples、resolution 等参数及性能权衡，适合做浏览器对照样片。 |
| [Radix Toggle Group（固定提交）](https://github.com/radix-ui/primitives/blob/eb3a2b7091293e27df8f9ba906632d8daa3d81a3/packages/react/toggle-group/src/toggle-group.tsx) | 键盘与选中语义参考 | 用于核对 roving focus、选中状态和键盘行为，避免自研空间控件只有视觉效果。 |
| 本机已缓存的 `web-design-guidelines`、`frontend-design`、`product-design` 技能 | 离线 UI 评审规则 | 覆盖设计克隆、焦点、语义、动效、素材真实性与同框对比；记录技能版本或提交，避免规则漂移。 |
| 独立浏览器探针与隔离截图 harness | 交叉验收范式 | 对多种视口、焦点、减少透明度和错误状态读取计算样式，保留 `results.json` 与截图；独立环境比同一会话自评更可信。 |
| `codex exec` 只读独立审计与直读源码复核 | 跨工具验证方法 | 工作记录中的深层并发、TTY、事件序与解析问题由独立审计发现；应作为高风险交付的固定验收动作，而非只让同族模型互评。 |
| `gh event listen`、`gh run watch`、只读 SQLite、`fcntl.flock` 串行构建 | 可复用工程手法 | 用事件替代频繁轮询、以只读方式查数据库、串行化共享构建资源，降低状态误判和相互干扰。 |

## 11. Agent 取证、知识挖掘与交接

| 来源 | 类型 | 为何有价值 |
|---|---|---|
| `~/.gemini/antigravity/brain/<会话ID>/.system_generated/logs/transcript*.jsonl` | 完整会话轨迹 | 还原真实用户消息、工具参数、长报告和时间线；复盘优先读全量记录而非压缩摘要，引用前必须脱敏。 |
| `.../.system_generated/steps/<步骤>/output.txt`、`media_*.jpg` 与 `tasks/task-<ID>.log` | 截断输出、截图与后台日志 | 是核验代理是否真成功的权威出处；截图常含私密画面，仅能本地审计，公开需重做或严格脱敏。 |
| Antigravity Conversations 本地 HTTP+JSON API 文档 | 会话编排接口 | 可只读查询会话状态和摘要；地址与 CSRF 值只从环境变量读取，不落盘、不输出。 |
| `native_swarm`、`swarm_pane`、`swarm_monitor` 技能及消息板 | 多 Agent 编排规范 | 消息序号、游标、成员状态、契约与验收退回均可持久追踪；worker 完成后应回收证据，不能只看口头终报。 |
| `~/.agents/skills/olk/`、`~/.agents/skills/open-lark/` 与只读 OpenLark 路由 | 自有 Lark 数据只读入口 | 可按授权检索文档、消息、会议与上下文；高讨论度主题可提炼为公开通用实践、兴趣和问题清单，但不得复制内部原文、人员信息或链接。 |
| `skills/pico-ego-qa/`、`skills/ego-qa/` 与 `ego-browser` 技能 | 隔离浏览器 QA | 默认无头、专用目录和独立服务名，适合页面验收与截图；失败时按启动器路径排查，不擅自操作用户日常浏览器。 |
| `/tmp/claude-takeover/` 下的压缩片段、检查点与媒体索引 | 本机复盘索引 | 可定位跨会话工作弧和原始证据；属于私有工作材料，公开仓库只吸收可复用方法、公开 URL 和脱敏结论。 |
| 各仓库 `AGENTS.md`、`CONTRIBUTING.md`、协作/合并与隐私检查脚本 | 项目治理事实源 | 修改任何仓库前先读本地硬规则；合并锁、精确 head、隐私扫描、禁止截图入库和 ratchet 等做法可移植，但须适配目标项目。 |
| 本机验收脚本中的 CDP/WebView 断言模式 | WebView 真机 QA 方法 | 通过显式端口转发、页面列表和 `Runtime.evaluate` 验证真实登录态或 DOM；临时凭据只走安全输入通道，结束后清理隧道。 |
| 内部文档、群聊与会议 | 未公开信息源 | 另有内部资料，见本机私有笔记 |

## 建议的固定复用顺序

1. 先读本仓库 onboarding、技能、踩坑与对应 runbook，再查官方文档和公开上游。
2. 需要归因时回到本机日志、完整会话输出和机器回执，保留时间线、版本与证据边界。
3. 新结论按“公开事实 / 本机实测 / 第三方观点 / 待复测”分级；版本和赛程类信息重新核验。
4. 通用脚本、检查清单和脱敏结论及时入库；临时目录、私有媒体与凭据不作为公开交付物。
5. 公开 PR 或 Release 前同时执行功能验收、独立评审、媒体逐帧审计与零泄漏检查。
