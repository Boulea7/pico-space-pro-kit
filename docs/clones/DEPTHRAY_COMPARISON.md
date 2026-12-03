# Depthray × Parallax Studio × OpenStereo-XR 干净室对比

> 产出日期：2026-12-04。归属 W30「收费应用干净室分析 → Top10 评分 → 前三规格」与看板 T51/M03（Depthray 开源复刻立项）。
> 本文只写入 `docs/clones/DEPTHRAY_COMPARISON.md`，是功能、许可与实现计划的对照分析，不是逆向报告。

## 0. 分析边界与引用约定

**干净室声明（先读）**

- 本文是**功能级干净室对照**：依据公开商店页、公开评论接口、开发者官网、GitHub LICENSE/源码文档、本仓已有调研与 kit 示例源码做独立分析。**没有反编译 Depthray 业务代码，没有提取或复制 Depthray 的代码、图标、界面文案、影院美术、音效或字体**。
- 调研中对设备上已安装的 Depthray APK 只做过只读核对：`adb pull` 后用 zipfile 列目录、算文件大小与 SHA-256 前缀、读随包许可证文本，**未提取或反编译业务代码**（`docs/research/claude-sweep/depth-2d3d.md:34`）。本文引用该核对的结论均转引自上述调研文档。
- 对 Depthray 行为的描述分四类证据：【商店数据】（商店嵌入 JSON/评论接口，2026-12-04 抓取）、【评论归纳】（114 条评分中取到 110 条评论，19 条 ≤3 星差评全文）、【源码/资产核对】（APK 清单哈希与公开开源仓交叉比对）、【调研推断】（明确标注）。凡未在 PICO Space Pro 上实测的项一律标 **待实测**。
- 脱敏：本文不含设备序列号、局域网真实地址、凭据、令牌或本机绝对路径；外部事实附 URL。

**三方对象**

| 代号 | 对象 | 性质 | 本文证据基线 |
| --- | --- | --- | --- |
| **DR** | Depthray 3D 视频播放器（包名 `com.woodfordxr.depthray`，开发商 Woodford XR） | 商业闭源（模型/部分库为开源许可资产），免费本体 + 内购解锁 | `docs/research/claude-sweep/pico-store-clones.md` 第一节（下称 **SC**）、`docs/research/claude-sweep/depth-2d3d.md`（下称 **D2D**） |
| **PS** | 视差放映室 Parallax Studio（包名 `dev.spacepro.stereoviewer`，kit 示例 `examples/stereo-viewer`，versionName 0.3.0/versionCode 4） | 本 kit 自有 MIT 示例，三种深度来源 + 自研 DIBR + Spatial SDK 分眼输出 | Codex 只读检出的 `examples/stereo-viewer/` 源码、`README.md`、`MODEL.md`、`app/src/main/assets/model-licenses/ATTRIBUTION.txt`（下称 **PS 路径:行**；行号对 0.3.0 版本。本工作树 `claude/takeover-board` 内同名示例为较早 0.1.0 快照，其中 `StereoConverter.kt`、`MonocularDepth.kt` 两版一致） |
| **OSX** | **OpenStereo-XR（工作名）**：规划中的开源全源立体播放器 | 未建仓、无产品代码；规划见 `docs/clones/RANKING.md` §3.6/§3.10（下称 **RK**）、`docs/research/claude-brainstorm/clones-money.md` m01（下称 **CM**）、`docs/handoff/GAPS_own-apps.md` OA-19（下称 **OA19**）、`docs/handoff/MASTER_BACKLOG.md` T51（下称 **MB**） | 计划文档 |

**引用简写**：`SC:行` = `docs/research/claude-sweep/pico-store-clones.md:行`；`D2D:行` = `docs/research/claude-sweep/depth-2d3d.md:行`；`RK:行` = `docs/clones/RANKING.md:行`；`OA19:行` = `docs/handoff/GAPS_own-apps.md:行`；`MB:行` = `docs/handoff/MASTER_BACKLOG.md:行`；`CM:行` = `docs/research/claude-brainstorm/clones-money.md:行`。所有外部 URL 的访问/复核日期为 2026-12-04，来源表见第 8 节。

**命名说明**：任务书称规划产品为 `openstereo-xr`；调研中产品名写作 OpenStereo / OpenStereoPlayer，建议新仓 `Boulea7/openstereo-xr`（`CM:102`），看板 T51 登记的干净室工作代号为 `depthray-open`（`MB:57`），并明确「正式发布名避开他人商标，`depthray-open` 仅作内部代号」（`CM:98`）。本文统一称 **OpenStereo-XR**；仓库名与「OpenStereo」名称的商标/同名核查列为待办。

---

## 1. 结论速览

1. **Depthray 是当前 PICO 端侧 2D→3D 播放器的质量与功能标杆，不是「包装官方能力」的割韭菜应用。** 中国区免费本体 +「Depthray 解锁」内购 **CNY 59.9 无折扣**，**114 条评分、推荐率 91%**（5 星 80 / 4 星 14 / 3 星 10 / 2 星 5 / 1 星 5），新品榜 No.2；Meta Quest 与全球 PICO 同为 Free + Unlock **USD 9.99**，Meta 端 4.5/5（106 评分）（`SC:13`、`SC:34-43`、`SC:57-65`）。
2. **Depthray 的真实壁垒是自有端侧深度转换 + 全格式播放 + 多源集成 + 空间影院的工程完成度；其扣分集中在发布工程、NAS 新手引导与 IAP 退款制度，而非功能造假。** 开发者对中文评论几乎逐条回复并快速发版，是 91% 评分的主要原因（`SC:67-80`、`SC:215`）。
3. **Parallax Studio 已是正确技术骨架，但只是高质量切片，不是商业影院。** 它在 PICO Space Pro 后台测试中以 480×270/24fps 样片发布 62 帧/2.681 秒、中位间隔 43.11 ms、约 22.75 发布帧/秒（`examples/stereo-viewer/README.md:45`）；但全仓无网络权限、无字幕、无布局识别、无持久化、无 NAS/DLNA、无影院环境、无 Release/CI，佩戴融合未验收（`OA19:304`、`OA19:446`）。
4. **Depthray 商用转换栈与 Parallax 同代同源**：APK 内 4 个深度模型中 3 个与开发者开源的 `Gilleece/moonlight-android-xr`（GPL-3.0）资产字节级一致，运行时只有 LiteRT/TFLite GPU delegate，无 QNN/ONNX Runtime/MNN（`D2D:8`、`D2D:36-43`）。这证明路线可行，也划出许可红线：**MIT 权重可复用，GPL 代码一行不拷，算法按文档思路独立实现**（`D2D:47`、`RK:232`）。
5. **OpenStereo-XR 应分两期、两条腿**：v0.1 先做「现成立体片全源播放器」（不做 AI，6–10 周/1–2 人，Slice-0 2–3 周），把 Depthray/4XVR 差评清单转成验收用例，主目标 2027-02-01 全球 Devpost；v0.2 再做端侧实时 2D→3D（ZipDepth MIT 首选、Depth Anything V2 Small Apache 备选，3–6 月/2 人，先 4–8 周 SM8850P 技术验证）（`RK:108-117`、`RK:143-149`、`RK:207`、`RK:215`、`SC:189-191`）。
6. **差异化不在「算法更神」，而在干净许可 + 开源信任 + NAS 零门槛向导/中文输入/诊断 + 差评级打磨 + SM8850P 公开基准 + 与 GazeDrop/NetSight/HoloVoice 矩阵联动**（`SC:192`、`RK:111`、`CM:63`、`CM:89`）。

---

## 2. 功能逐项对照

评级记号：**有**＝已实现且有证据；**部分**＝有骨架但缺关键能力/未真机验收；**无**＝源码/商店功能面无此项；**计划**＝OSX 规划中；**待实测**＝宣称或代理基准，未在目标机验证。

### 2.1 产品、商业与平台

| 维度 | Depthray 1.1.6（DR） | Parallax Studio 0.3.0（PS） | OpenStereo-XR（OSX）计划 | 证据 |
| --- | --- | --- | --- | --- |
| 产品定位 | 付费商业「任意视频实时 2D→3D + 全源影院播放器」 | kit 教学/验证示例：比较原图、估深、双眼效果的技术切片 | 开源全源立体影院；v0.1 现成立体片，v0.2 实时 2D→3D | `SC:45-53`；`examples/stereo-viewer/README.md:3-11`；`RK:117`、`RK:149` |
| 收费模式 | 本体免费；内购「Depthray 解锁」CNY 59.9（无折扣，2026-10-19 上线）；跨区 USD 9.99；官网口径「Free to try, one purchase unlocks it for good」，试用仅 5 分钟（用户评论） | 完全免费；kit 示例 MIT，无内购、无账号 | 核心永久免费开源（Apache-2.0/MIT）；未来若收费优先买断+退款标注或原创内容包/赞助，**不做不可退 IAP 解锁** | `SC:39-42`、`SC:69`、`D2D:148`；`LICENSE:1-3`（kit 根 MIT）；`RK:216`、`CM:100` |
| 口碑 | 中国区 91% 推荐/114 评；Meta 4.5/5（106 评，VRDB 58 条评论）；新品榜 No.2；官方 B 站上线视频（62 秒，抓取时 5744 播放/121 赞/48 评） | 无商店发布；JVM 23 测试 + 14 androidTest；真机后台数据见 2.4；佩戴融合未验收 | 目标把竞品差评做成公开回归用例与 issue 闭环；评论→GitHub issue→版本说明 | `SC:13`、`SC:43`、`SC:65`；`OA19:446`；`README.md:45-53`；`SC:215`、`OA19:313` |
| 版本/迭代 | v1.1.6（versionCode 29，2026-11-20）；2026-10-15 上架后约 5 周 6 版，开发者高频修复 | 0.3.0（versionCode 4）；0.2.1 真机测量、0.3.0 有声版模拟器 14 测试 | Slice-0（2–3 周）→ v0.1（6–10 周）→ v0.2（3–6 月）；T51 骨架待授权建仓 | `SC:36`；`app/build.gradle.kts:15-16`；`RK:113`；`MB:57` |
| 兼容机型 | PICO Space Pro、4 Ultra、4 Pro、4、Neo3；手柄 + 手势标签；Meta 端 Quest 2/Pro/3/3S（VRDB） | 目标 PICO OS 6 / compileSdk 35 / minSdk 35 / 仅 arm64-v8a；在 Space Pro（SM8850P）后台测试通过 | 同目标机矩阵；16KB 对齐、R1001 图标、arm64；真机格式/热稳矩阵 | `SC:38`、`SC:42`；`app/build.gradle.kts:9-19`；`RK:81`；`CM:81` |
| 包体/体积 | 商店标注约 540 MB（565,885,954 字节）；拉取 base.apk 565,951,513 字节；其中 GeckoView `libxul.so` 约 154 MB、影院 atlas/ASTC 与 HRTF 占大头 | 调试示例 APK（含 33,507,904 字节 MiDaS 权重、2 段各 4 秒原创运动样片 `res/raw/sample_motion.webm` 与 `res/raw/sample_sync.mp4`，另含 1 张 NPS 公共领域照片 `res/raw/sample_photo.webp`；`README.md:3` 原文即「两段……原创运动样片」）；模型随 APK、运行期离线 | 轻量优先：不内置 Gecko（用系统 WebView 或不做网页源）、影院用轻量 Compose/Spatial + 少量 CC0 资产，不塞数百 MB ASTC | `SC:37`；`D2D:8`、`D2D:10`、`D2D:43`；`MODEL.md:7`；`README.md:3`、`art/README.md`；`D2D:204`、`RK:112` |
| UI 语言 | 18 种语言（简繁中、英、日、韩、德、法、俄等） | 中英双语**跟随系统语言**（系统中文显中文，否则英文），界面文案为代码内双语；应用名有 `values-zh-rCN` 中文资源 | 中英双语为基线（参赛/矩阵规范），架构上预留多语；NAS 表单必须唤起中文 IME | `SC:37`、`SC:50`；`ViewerScreen.kt:58`、`ViewerController.kt:144-146`；`res/values-zh-rCN/strings.xml:2`；`CM:69` |
| 隐私承诺 | 官方承诺无账号、无数据分析、无崩溃报告、无广告；除用户自加服务器外数据不离头显；服务器密码加密存储，移除服务器/卸载即删 | 无任何网络权限（Manifest 无 `uses-permission`）；模型离线；仅 SAF/content 访问用户选择的媒体 | 无账号/无分析/无广告写进隐私页；服务器密码 AndroidKeyStore 加密；网络权限按源模块最小申请 | `SC:53`；`AndroidManifest.xml:2-73`（全文无权限声明）；`CM:69` |

### 2.2 输入源与跨应用集成

| 输入源 | DR | PS | OSX 计划 | 证据 |
| --- | --- | --- | --- | --- |
| 头显本地存储 | 有 | 有（系统文件选择器 `ACTION_OPEN_DOCUMENT`/`pickMedia`，SAF） | 有（SAF + `DocumentsContract`，持久化 URI 授权） | `SC:49`；`MediaInput.kt:35-44`；`ViewerController.kt:147`；`OA19:308` |
| USB 驱动器 | 有；v1.0.2 有 U 盘读取 bug，v1.1.0 修复，11-06 仍有「不能识别 U 盘视频」反馈；Neo3 用户不会找 U 盘文件 | 无专门 USB 路径（SAF 可经系统提供器访问部分 USB；未做 NTFS/读卡器矩阵） | 有（SAF/`UsbManager` + libaums 等候选）；NTFS/exFAT/读卡器真机矩阵列为验收；不捆绑 ntfs-3g | `SC:71`；`OA19:304`；`RK:84`、`RK:244` |
| SMB/NAS | 有；1.1.6 起支持 SMB1 老路由器/硬盘盒（APK 含 `libdsm.so`+`libxr-smb1.so` 与 `depthray-libdsm` 构建配方）；**最大持续痛点**：无自动发现、字段无指导、不能输中文 | 无（Manifest 无 INTERNET；`openMedia` 仅 content/resource） | v0.1 主打：smbj（Apache-2.0）SMB2/3 手动中文表单 + mDNS/WS-Discovery 自动发现 + 品牌 NAS 图文向导 + 复用 NetSight 的端口/协商诊断卡；SMB1 用 jcifs-ng（LGPL-2.1）作独立可替换模块 | `SC:49`、`SC:72`；`D2D:43`、`D2D:32`；`OA19:304`；`RK:84`、`RK:246`；`CM:69` |
| DLNA/UPnP | 有 | 无 | v0.1：优先自研 SSDP/SOAP 或 Cling 2.x（CDDL-1.0 路径）独立模块；jUPnP 为 CDDL | `SC:49`；`RK:112`、`RK:247-248`；`CM:79` |
| Plex / Emby / Jellyfin | 有（含 Plex/Emby 账户登录） | 无 | v0.1：只做三家**公开 HTTP API 客户端**，不碰服务端代码（Jellyfin 服务端 GPL-2.0）；Plex/Emby 按专有服务公开 API/条款实现 | `SC:49`；`RK:240`；`SC:188`；`CM:79` |
| WebDAV / 网盘 | 无内置网盘直连；开发者建议用 WebDAV + Alist/OpenList/CD2 中转（网盘平台注册审核困难）；有用户要求投屏/网盘 | 无 | WebDAV（OkHttp，Apache）列入 v0.1；**绝不内嵌/链接 Alist（AGPL-3.0）**，只在向导文字推荐用户自托管；不做百度/115/阿里等未授权抓取 | `SC:73`；`RK:239`、`RK:270`；`CM:99` |
| 网页/YouTube 源 | 首发有 YouTube，因 PICO 商店政策移除（用户因此差评）；1.1.x 加入完整内置 GeckoView 浏览器（APK `libxul.so` 约 154 MB、`omni.ja` 与 gecko 页面），修过网页控件冲突与连续播放黑屏有声 | 无 | 不内置 YouTube/流媒体抓取；如需网页源优先系统 WebView（Chromium 系），用 GeckoView（MPL-2.0）则不改其文件并履行文件级 copyleft；网页连续播放黑屏作为回归用例 | `SC:70`、`SC:49`、`SC:76`；`D2D:43`；`RK:249`、`RK:270`；`CM:99` |
| 跨应用 `content://` 集成 | 有：1.1.6 起支持其他应用让 DR 从指定位置播放、播放整个列表、打开图片；支持 `content://` MP4/JPEG 匹配（本仓真机已验证系统能把打开请求匹配到 DR） | 部分：Manifest 注册 `VIEW` + `content` + `image/*`/`video/*` intent-filter，可被「打开方式」调起；无「从指定位置/播放列表」协议 | 文档化 `content://`/深链 URI 协议（与 GazeDrop `gazedrop://beam` 对齐），支持指定位置/列表/图片；与 GazeDrop 收件箱 `Downloads/GazeDrop` 打通 | `SC:52`；`OS6_APP_EXPLORATIONS.md:19`；`AndroidManifest.xml:40-50`；`RK:114`；`CM:68`、`CM:80` |
| 图片/空间照片 | 支持打开图片；兼容空间照片/MV-HEVC 生态（调研称 DR 与 Thru3D/4XVR 均支持 MV-HEVC，**商店功能清单未单列，待实测**） | 有照片立体转换（JPEG/PNG/WebP 解码、透明 Alpha 保留、照片长边 1024/眼）；支持外部对齐灰度深度图；内置 NPS 公共领域照片与原创样片 | v0.1 先做 SBS/JPS/双目 JPEG 识别与眼序记忆；v0.2 做 Apple 空间照片/MV-HEVC 导入（MediaCodec 多视图或 Mac 侧转 SBS）与空间照片校验 | `SC:52`；`StereoConverter.kt:123-139`；`README.md:3`、`README.md:17`、`README.md:19`；`D2D:22`、`D2D:127-130`、`D2D:225` |
| 投屏 | 评论中有「为什么不支持投屏」诉求；商店功能面未见投屏 | 无 | 不把投屏列为 v0.1 核心；可经 NetSight/kit cast 生态另案（`internal/cast` 已有空间截图/串流工具） | `SC:73`；`D2D:242` |

### 2.3 格式、解码、字幕与立体布局

| 维度 | DR | PS | OSX 计划 | 证据 |
| --- | --- | --- | --- | --- |
| 容器 | mp4/mkv/mov/webm/ts/m2ts（商店宣称） | 经 `MediaExtractor` 打开 content URI；实测样片 mp4/webm；无容器能力矩阵 | Media3/MediaCodec 为主，特殊封装/长尾用 libVLC（LGPL）未修改 AAR 兜底；真机容器矩阵 | `SC:48`；`MediaInput.kt:172-228`；`RK:112`、`RK:242`；`SC:187` |
| 视频编码 | H.264/HEVC/VP9/AV1，宣称最高 4K120、8/10-bit | MediaCodec 系统硬解；播放尺寸自适应每眼长边 384 起步、256–640 调整（暂停恢复高分辨率）；未做编码枚举/HDR 管线 | Media3 硬解 H.264/HEVC/VP9/AV1；在 SM8850P 真机逐项验证 4K/120/10-bit；能力页用 `MediaCodecList` 如实标注 | `SC:48`；`README.md:19`；`PlaybackSize.kt`（0.3.0）；`OA19:311`；`CM:72` |
| HDR | 宣称 HDR10/HDR10+/HLG/杜比视界 | HDR10/HLG 路径直接抛错回退（缺口实证）；杜比视界无管线 | HDR 走 Surface 色彩空间直出；杜比视界列为**待实测**（SM8850P/PICO OS 6 解码能力需真机矩阵） | `SC:48`；`OA19:304`；`OA19:311`；`D2D:204`；`SC:256` |
| 音频 | 应用内解码 AC-3/E-AC-3/DTS/DTS-HD/TrueHD/FLAC/ALAC；虚拟环绕 5.1/7.1；APK 含 FFmpeg 与 `libgkcodecs`、HRTF wav | 有音轨检测与 Android 媒体时钟播放（`MovieAudio.kt` 342 行）；音频焦点抢占/恢复、解码失败仍看画面、静音切换；模拟器 57 对时钟记录音频领先中位 19 ms、绝对偏差 P95 33 ms；AC-3/DTS 等无解码 | Media3 TrackSelector/多音轨/倍速；AC-3/DTS/TrueHD/PGS 评估 FFmpeg LGPL 动态库（独立 `.so`、NOTICE/源码/可替换声明，DR 自身即以 LGPL `libffmpegJNI.so` + About 声明为合规范式）；扬声器延迟佩戴实测 | `SC:48`；`README.md:11`、`README.md:47`；`MovieAudio.kt`；`OA19:304`；`RK:115`、`RK:243`；`README.md:47` |
| 字幕 | 内嵌 SRT/ASS/WebVTT/PGS/DVB + 同目录外挂；可调大小、位置、延迟、文字背景框、首选语言 | **无**（全仓 SRT/ASS/WebVTT/PGS 命中 0） | v0.1：Media3 原生 SRT/WebVTT + 自研 Compose 字幕层（字号/位置/延迟/背景）+ 外挂 SAF/同目录发现；ASS 用 libass（ISC）或扩展；PGS/DVB 列 P1 后做（FFmpeg/libass 路径）；**字幕层不参与深度 warp，单独合成** | `SC:50`；`OA19:304`、`OA19:309`；`RK:112`；`D2D:120`；`CM:72` |
| 立体布局识别 | 自动识别左右并排（SBS）/上下（TB）/180°/360°；手动设置按文件记忆；1.1.6 修复交换眼序导致的串片重影 | 固定 `StereoImage(..., TextureLayout.SideBySide)` 单一路径；**会把真实 SBS 整片当单目再次重投影（正确性隐患）**；无 OU/TB/180/360 | `LayoutMode{MONO,SBS_HALF,SBS_FULL,TB,OU,PANO_180,PANO_360,MVHEVC}`：SBS/OU 拆半幅直送显示、跳过深度重投影；全景走球面/半球网格或 `VideoMaterial` equirect；宽高比+文件名标记+元数据自动识别；按文件 DataStore 记忆 | `SC:47`；`README.md:21`；`OA19:304`、`OA19:310`；`D2D:126`、`D2D:129`；`CM:77` |
| 眼序（左右） | 可手动交换左右眼，**按视频分别记忆**；1.1.6 修串片重影 | 有「交换双眼」开关与即时预览（`StereoConverter` 左右输出互换）；无持久化；眼别融合需用左右异字样校准片佩戴验收（未做） | 交换 + 按文件记忆（layout/eyeSwap/strength 等 URI 级 DataStore）；交付自制眼序标记测试片与 A/B 验收（`COMPARISON_ACCEPTANCE` 计划） | `SC:47`；`StereoConverter.kt:39-42`；`ViewerScreen.kt:273`；`OA19:307-308`；`D2D:118`、`D2D:255` |
| 倍速/进度/列表 | 有播放控制；1.1.6 控制栏可绕用户一整圈；评论报进度条光标圆头变大盖过进度栏、难精准落点（开发者当天确认并承诺修复）；支持播放列表 | 暂停/跳转/进度条；固定 42 ms 循环节拍（理论上限约 23.8 发布帧/s）；seek 拖动回弹竞争与坏片返回问题在缺口清单 | 按源帧率节拍 `coerceIn(16,66)`、预算改 30；进度命中区放大 + 跟随光环（光标 bug 作回归用例）；倍速、播放列表连播、进度记忆、崩溃恢复 | `SC:51`、`SC:75`、`SC:52`；`ViewerController.kt:507`；`OA19:304`、`OA19:308`、`OA19:310`；`CM:71`、`CM:73` |

### 2.4 2D→3D 质量、模型与性能（本对比核心）

| 维度 | DR | PS | OSX 计划 | 证据 |
| --- | --- | --- | --- | --- |
| 转换原理 | 商店未公开技术细节；APK 资产 + 同源开源仓交叉核对（调研推断）：LiteRT GPU delegate 跑 ZipDepth/MiDaS 单目深度 + 自研 DIBR 双目 warp + 时域滤波；含 Nightfall 署名的 `edgepad` 上采样模型 | 三条深度来源：① 自研色彩/纹理/位置快速估深（无模型）；② MiDaS v2.1 Small 256×256 FP16（LiteRT 1.4.2，ImageNet 归一化，相对逆深度）；③ 用户自备同宽高比对齐灰度深度图 | 沿用并产品化同一正确骨架：`DepthBackend` 抽象 + 三档质量；v0.1 可继续用 MiDaS 标准档；v0.2 首选 ZipDepth 512×288 FP16（MIT，6.1M 参数，ECCV 2026），高质量档 Depth Anything V2 Small 518（Apache-2.0）或 DA3-SMALL（Apache-2.0） | `D2D:45`；`MODEL.md:3-5`；`StereoConverter.kt:50-71`；`README.md:13-17`；`D2D:14`、`D2D:16`、`D2D:197-201`（点子1） |
| 模型资产核对 | APK 内 `zipdepth_512x288_fp16.tflite`（12,330,168 B）、`zipdepth_256_int8dr.tflite`（6,302,104 B）、`midas_v21_small_256_fp16.tflite`（33,204,096 B）与 moonlight-android-xr 公开资产大小/SHA-256 前缀完全一致；`edgepad_512x288_fp16.tflite` 为 Nightfall 作者微调导出、派生自 ZipDepth（MIT） | 仅 `midas_small_256_fp16.tflite`（33,507,904 B，SHA-256 固定并由 `prepare_model.py` 构建校验）；用 litert-community 转换版（与 DR 内 33,204,096 B 的 Moonlight 版不是同一文件） | 新模型用**我们自己的导出脚本**从官方 MIT/Apache 权重导出，固定版本 + 完整 SHA-256 + 许可证随 APK + 离线构建（延续 PS 的 `MODEL.md` 做法）；可复用 Moonlight `convert_zipdepth.py` 的**图改写思路**（mean pool/reduction、convex head、DEPTH_TO_SPACE）但不拷其 GPL 代码 | `D2D:38-41`；`MODEL.md:7`；`ATTRIBUTION.txt:14-18`；`D2D:71`、`D2D:243` |
| 推理后端 | 仅 `libtensorflowlite_jni.so` + `libtensorflowlite_gpu_jni.so`（LiteRT GPU delegate）；另有 OpenXR/PICO loader、FFmpeg、libdsm、GeckoView；**无 QNN/ONNX Runtime/MNN** | LiteRT 1.4.2：同线程创建/调用/释放；GPU delegate 尝试 → XNNPACK CPU → 内置 CPU 算子三级回退；首帧 dispatch 失败可运行时降级；设备测试记录后端名与用时 | 阶段一 LiteRT GPU（Adreno 840，零越权最稳）；阶段二 ONNX Runtime ≥1.24.4 + QNN EP/QAIRT（必须自带 `libQnn*.so` 与匹配 HTP 代际 context；注意 SM8850P 上旧 ORT ≤1.23.2 会 SIGILL）；XNNPACK/CPU 兜底 | `D2D:43`；`MonocularDepth.kt:18-20`、`MonocularDepth.kt:45-94`、`MonocularDepth.kt:108-121`；`app/build.gradle.kts:53-54`；`D2D:24`、`D2D:73` |
| 转换性能（已测/代理） | **DR 自身转换帧率/分辨率/丢帧未实测（待实测）**。代理基准：同源 Moonlight 在 Quest 3（XR2 Gen 2）LiteRT GPU 上 ZipDepth 512×288 约 15 ms/张（空闲）/16 ms（串流负载），MiDaS 约 24 ms；warp 着色器 1080p 1.3 ms/帧、4K 4.7 ms；深度默认 20 张/秒、滞后约 50 ms | B3110 后台 instrumentation：480×270@24fps 样片、默认强度 0.45，2.681 s 发布 62 帧（61 帧内容不同），相邻发布间隔中位 43.11 ms/P95 58.73 ms，按 61 间隔计 22.75 帧/秒；每眼 384×216（余两帧 320×180）；设备测试钩子记录 MiDaS GPU delegate 单次推理 108–166 ms（口径含何阶段待复核，且深度有复用/缓存）；**未测合成器与佩戴呈现帧率** | 验收目标（规划）：1080p 源 ZipDepth GPU 档端到端不丢合成帧、深度率 governor 目标 30–60 张/s（NPU）/兜底 20 张/s（GPU）；DA V2 高质量档 ≥30 深度张/s；androidTest 输出每模型后端/P50/P95 推理 ms/深度率/warp ms/丢帧/温度；用 `spacepro depth bench` 公开 B3110 基准 | `D2D:14`、`D2D:20`；`SC:256`；`README.md:45`；`OA19:464`；`D2D:116`、`D2D:122`、`D2D:198`；`D2D:211` |
| 深度质量/观感 | 评论两极：大量对比好评「比 20 块的强太多」（指 ¥19.9 的 Thru3D 一档）；也有「3d 效果一般」「画面变形衔接不顺畅」；3D 质量主题在 110 条评论中约 31 条；具体模型为 ZipDepth/MiDaS 一代，非最新 | MiDaS v2.1 Small（21M 参数，上游 2025-08-25 归档）；快速估深在背景与主体同色时易误判；视频短复用邻近深度，切镜/快速运动可能短暂错位；宿主 `check_model.py` 验证层次正确、重复推理差 0、左右翻转相关 0.9953 | 升级 ZipDepth（DA V2 Large 伪标签蒸馏、14.1M 对数据/17 域）+ 时域低通/逐像素平均/切镜重置 + 颜色引导四分分辨率上采样 + 遮挡感知 gather warp + 高对比边缘视差衰减 + 字幕层保护；主观评审矩阵（快速横移/前景边缘/字幕/运动模糊） | `SC:74`；`RK:145`；`SC:74`；`MODEL.md:3-5`；`README.md:15-16`；`OA19:464`；`D2D:12`、`D2D:14`、`D2D:117-122` |
| 视差/舒适参数 | 商店提供立体强度等调节（具体档位/默认值未公开，待实测）；Moonlight 同源参数经盲测：默认分离仅帧宽 0.6%（ZipDepth）/0.5%（MiDaS），更大视差不增景深反加重疲劳与边缘伪影；掉帧先减半深度率再降显示刷新率（下限 72 Hz） | 最大视差硬限单眼画宽 **2%**（`amplitude = strength × width × 0.01`，强度 0–1）；默认强度 0.45；强度归零输出完全相同原图（有单测）；有「对比原图」 | 默认收紧到帧宽约 0.5–0.6%（1080p 眼宽约 10–12 px）；舒适/标准/强三档 + 「景深强度」与「出屏量 convergence」两个独立滑块；归零必须逐像素等于原图（回归测试）；佩戴舒适度/SSQ 真人验收 | `D2D:20`；`StereoConverter.kt:20`、`StereoConverter.kt:26-30`；`README.md:19`；`D2D:119`；`OA19:502`（T50 式真机验收） |
| DIBR/遮挡处理 | 自研 warp（推断与 Moonlight 文档一致）；已知伪影为高对比背景前剪影涂抹、遮挡区像素拉伸（Moonlight 公开经验） | 逐像素重投影 + z-buffer 近处覆盖 + 逆采样亚像素 + 遮挡空洞向相邻背景延伸（不拖前景剪影）+ premultiplied-alpha 混合保透明；6 个几何单测覆盖视差方向/翻转/透明/遮挡补洞 | 从 CPU IntArray 逐像素升级为 GLSL/Vulkan compute gather warp（1080p/4K 预算参照 1.3/4.7 ms）；异步深度线程 + 最新帧邮箱 + 过时帧丢弃；warp 与字幕/UI 分层 | `D2D:20`、`D2D:45`；`StereoConverter.kt:77-121`；`OA19:464`；`D2D:113-118`；`OA19:310` |
| 送显/渲染路径 | OpenXR 原生（APK 含 `libopenxr_loader.so`、`libxr-renderer.so`、PICO platform loader）；影院为 Full Space 房间 | PICO Spatial SDK 6.3.4 `StereoImage(ImageBitmap, TextureLayout.SideBySide)`，系统把左右半幅分送两眼；当前为共享空间平面窗口（`MainPlanarWindow`，1040×740 dp） | v0.1 沿用 `StereoImage`/`VideoMaterial` 快速落地；v0.2 评估原生 OpenXR/Vulkan per-eye layer（参照 `examples/openxr-native`）以获得真正 6DoF 运动视差；Full Space 曲面银幕 | `D2D:43`；`README.md:21`；`AndroidManifest.xml:52-70`；`CM:77`、`CM:218`（media.md 路线） |

### 2.5 影院环境、交互、工程与生态

| 维度 | DR | PS | OSX 计划 | 证据 |
| --- | --- | --- | --- | --- |
| 观影环境 | 10+ 影院环境（含「温馨小窝」、承诺新 Ultra Cinema IMAX 风格场景），可调光照/位置；`.room` + 大量 ASTC atlas + HRTF 音频；评论有「画面和场景差强人意」 | 无影院环境；共享空间内一个调整面板 + 立体画面 | 1 个原创/CC0 轻量影院进 Slice-0，v0.1 扩 2–3 个；曲面银幕距离/尺寸/曲率滑块 + ColorMatrix 色彩调节 + 光照；资产只取自已核许可的 CC0 库或全部原创，**不复制 DR 场景美术** | `SC:51`、`SC:75`；`D2D:43`；`OA19:311`；`RK:268-269`；`CM:77` |
| 操控 | PICO 手柄 + 手势追踪；控制栏绕身一整圈、重定位回正；1.1.6 跨应用播放控制 | 手柄/触控 Compose 按钮 + 进度条；无手势专项；设备测试用专用 Application 不开窗 | 手柄射线 + 手势/捏合 + 凝视命中区三输入降级（沿用 kit 输入兼容矩阵经验）；多窗（片库主窗 + 播放窗 + 控制/字幕副窗）满足大赛多窗口硬门槛 | `SC:38`、`SC:51-52`；`ViewerScreen.kt:185-281`；`RK:190`；`CM:71`、`CM:77` |
| 新手引导/UX | 有「高级用户指南」（设置 > 关于）；但 NAS 字段无指导、无中文输入是头号持续差评；工具条不清晰 | 无 onboarding；界面为功能面板（打开文件/调整/深度模式/样片），离屏 Compose 渲染验证过 | 3 步引导（选片 → 连 NAS/本地 → 眼序/强度校准）；玻璃质感面板（kit 有 HTML 玻璃原型与 SpatialTokens 基础，Compose 玻璃待移植）；中文表单逐字段提示 + 品牌 NAS 示例；无障碍（字号/对比度/减少动效） | `SC:52`、`SC:72`、`SC:75`；`ViewerScreen.kt:75-87`；`OA19:304`、`OA19:308`、`OA19:311`；`OA19:419`；`CM:69` |
| 设置持久化 | 手动设置按文件记忆（眼序/格式）；评论另有「设置重启重置」主要针对 4XVR 等竞品 | 无 SharedPreferences/DataStore（设备无 shared_prefs）、未 `takePersistableUriPermission`；进程死亡/换媒体后位置/强度/模式全丢 | DataStore + 按 URI 的 profile（layout/eyeSwap/strength/depthMode/position/muted）+ 全局屏幕参数；URI 持久授权 | `SC:47`；`OA19:304`、`OA19:308` |
| 稳定性/长测 | 有网页连播多片后「绝对黑屏但有声音」需重进（开发者确认研究修复）；竞品集群有高码率闪退/连播崩溃 | 有跳转/后台/静音恢复/音轨失败的模拟器测试；未做 30 分钟 soak；三份验收 JSON 自标空间呈现未测 | `spacepro xr soak-test` 30 分钟 + 内存/温度/ANR 记录；崩溃恢复与播放列表连播；参赛硬门槛 30 分钟无崩溃 | `SC:76`；`README.md:47`；`RK:190`；`MB:T57`；`CM:73`、`CM:81` |
| 发布工程 | 商业上架：签名 APK、IAP（PICO Entitlement/Platform SDK）、18 语言商店物料、官方宣发 | debug 示例：无 release buildType/签名/Release APK；CI 不跑 Android；但有 R1001 三层图标元数据、16KB 对齐配置、单元/设备测试与模型哈希校验 | 新仓 Day1 骨架：Apache/MIT LICENSE + THIRD_PARTY_NOTICES + `verify-licenses.sh` + Android CI（JDK21：`testDebugUnitTest`+`assembleDebug`+`check_model`）+ release 签名 workflow + Release APK/SHA256 + zero-leak 审计 + R1001/16KB/spatial-lint；参赛前缀提 Vibe Lab | `app/build.gradle.kts:23-28`；`AndroidManifest.xml:27-30`；`OA19:308`、`OA19:328`；`RK:278`；`MB:57`；`CM:87` |
| 基准/公开证据 | 商店评分与评论是唯一公开口碑；转换性能无公开基准 | 有 README 真机数据、JVM/设备测试、`check_model.py` 桌面推理检查；数据分散在 handoff 审计 | 公开 SM8850P 深度模型基准报告 + `spacepro depth bench/models/verify` 与 `spacepro stereo convert/verify`（可选封装 iw3）；自制眼序/视差/运动测试片集；同片 A/B 验收文档 | `README.md:45-47`；`MODEL.md:11-20`；`D2D:209-217`、`D2D:232-234`；`OA19:313` |
| 矩阵联动 | 独立应用；仅系统级 content 集成与官方宣发 | 是 kit 示例，可被文档/CLI 引用；与 GazeDrop 等无代码联动 | GazeDrop 投片/字幕（MIT 仓，已核验 LICENSE）、NetSight NAS 诊断（MIT）、HoloVoice 离线双语字幕/翻译（MIT，ORT≥1.24.4 踩坑经验可复用）、PhotoSpace/TraceSpace 共用深度/标定内核；CLI `spacepro` 命令族 | `RK:277`；`D2D:244-248`；`CM:68`、`CM:80`；本任务逐个读取 `gazedrop-xr/LICENSE`、`holovoice-xr/LICENSE`、`netsight-mr/LICENSE`、`neon-coaster-xr/LICENSE`、`meme-museum-xr/LICENSE` 均为 MIT |
| 开源/许可 | 闭源商业应用；APK 随附 MIT（ZipDepth/MiDaS/edgepad）、Apache-2.0（LiteRT）、LGPL-2.1（FFmpeg/libdsm/libtasn1）、MPL-2.0（GeckoView）、OFL（字体）等许可证文本；开发者另有 GPL-3.0 同源开源项目 | 示例代码 MIT（kit 根 LICENSE，Copyright (c) 2026 Boulea7）；模型署名齐备：MiDaS MIT、EfficientNet-Lite3 Apache-2.0、litert-community 转换 MIT、LiteRT Apache-2.0 | 主仓 Apache-2.0 或 MIT（T51 登记 MIT，RK/CM 建议 Apache-2.0）；依赖面全宽松优先；LGPL/CDDL/专有 SDK 独立模块 + NOTICE + 源码/替换声明；**不引入任何 GPL/AGPL 代码与 CC-BY-NC 权重** | `D2D:43`；`ATTRIBUTION.txt:1-22`；`LICENSE:1-3`；`RK:115`、`RK:228-256`；`CM:102` |

---

## 3. Depthray 做得好的地方（91% 评分的构成）

**评分结构（中国区，商店分布字段；`SC:57-63`）**

| 星级 | 5 | 4 | 3 | 2 | 1 | 推荐率 | 评论样本 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 数量 | 80 | 14 | 10 | 5 | 5 | **91%** | 114 评分；评论接口取到 110 条 |

Meta Quest 端约 68% 5 星 / 20% 4 星 / 6% 3 星 / 4% 2 星 / 3% 1 星，4.5/5、106 评分（VRDB 聚合，`SC:42`、`SC:65`）。正向评论标签集中在「高沉浸感（11 票）」「画风精美（10 票）」（`SC:65`）。

1. **端侧 AI 转换是真壁垒且质量被付费用户认可。** 它没有调用 PICO 不开放的系统 mono2stereo API（该系统动作只作用于 PICO TV 受支持内容，无第三方帧输入），深度估计、warp、时序、遮挡全是自有工程（`SC:184`；`GAPS_games-clones.md:75` X5 校准）。评论中「总体效果比那个 20 块的强太多，那个 20 块的我也买了」代表其相对 ¥19.9 一档 Thru3D 的质量溢价（`SC:74`）；3D 质量主题约占评论 31/110（`RK:145`）。
2. **功能广度一次到位。** 编码/HDR/音频/字幕/源/环境/语言/机型的清单覆盖了播放器品类的全部主流诉求（第 2 节），且把 SMB1、Plex/Emby/Jellyfin 登录、GeckoView 浏览器、HRTF、10+ 房间这些重集成项都做进了一个约 540 MB 的包（`SC:47-53`；`D2D:43`）。
3. **小团队的评论运营是评分主引擎。** 开发者 Woodford XR 对中文差评几乎逐条回复、给填写示例、承诺版本时间并兑现（10-19 支付事故当天回复修复；v1.0.2 U 盘 bug 在 v1.1.0 修；NAS 自动发现/中文输入承诺进 v1.1.0；11-21 光标 bug 当天确认）（`SC:69-78`）。调研结论：「Depthray 回复率接近 100%、常当天回复并给出修复版本时间，高评分与快速响应强相关」（`SC:215`）；RK 亦记其「100% 评论回复、5 周迭代 6 版」（`RK:111`）。
4. **商业模型被跨区验证。** ¥59.9 一次性 IAP 解锁、无订阅、跨 PICO 中国/全球与 Meta Quest 三店同价档（¥59.9 / $9.99），并获 PICO 官方 B 站账号上线视频与新品榜曝光（`SC:40-43`、`D2D:148`）。这证明「头显端实时 2D→3D 播放器」愿意被付费，也证明官方流量会给优质第三方工具。
5. **隐私叙事与合规姿态清晰。** 无账号/无分析/无崩溃报告/无广告、服务器密码加密、随 APK 分发全部开源组件许可证（`SC:53`；`D2D:43`）。这正是开源替代品可以直接继承并做得更彻底的信任点。
6. **技术选型与我们同代，降低了路线风险。** 其商用栈（LiteRT GPU + ZipDepth/MiDaS + DIBR）与 Parallax 已验证路线同源，且 ZipDepth 是 MIT、6.1M 参数、手机端 15 ms 级的当代模型——我们不需要赌未知技术，只需要在模型换代、时序、NPU、产品面和打磨上超越（`D2D:8`、`D2D:14`、`D2D:26`）。

**Depthray 的弱点（也是 OSX 的机会）**：模型停在 ZipDepth/MiDaS 一代、无 NPU 路径（APK 无 QNN/ORT）、包体臃肿（GeckoView 154 MB + 影院 atlas/HRTF）、无开放 CLI/格式工具链、NAS 上手体验差、IAP 不可退的信任结构、网页源稳定性与进度条命中这类打磨 bug（`D2D:26`；`SC:72`、`SC:76-77`、`SC:75`）。

---

## 4. 用户投诉 → OpenStereo-XR 验收用例

投诉主题来自 `SC:67-78` 的全量评论归纳（不披露用户昵称）；跨播放器集群的共性差评见 `RK:110` 与 `SC:92-119` 总表。下表每条都应转成 OSX 的回归测试/验收用例。

| # | 投诉主题（来源） | 典型事实 | 根因/性质 | OSX 对策与验收用例 | 优先级 |
| --- | --- | --- | --- | --- | --- |
| C1 | 上线付费事故 + 5 分钟试用困惑（`SC:69`） | 10-17~10-19 多条 1–3 星：付费报错「未完成上架」；重度用户（PICO 4 Pro，30.4 小时）称只能试 5 分钟；开发者 10-19 修复 | 发布工程/试用策略 | OSX 开源免费从根上规避；若未来做 Pro，先透明试用时长与功能边界、前置买断并标注退款支持；建「购买/解锁流程」真机走查清单 | P2（商业化时） |
| C2 | YouTube 被移除（`SC:70`） | 首发用户「看上这个功能买的」，因商店政策移除 | 平台内容政策风险 | 不内置 YouTube/流媒体抓取；网页源（若做）只用系统 WebView 且不做未授权内容入口；商店文案不承诺平台源 | P1（合规） |
| C3 | U 盘/外接存储兼容（`SC:71`） | v1.0.2 PICO U 盘读取 bug（v1.1.0 修）；11-06 仍有「不能识别 U 盘视频」；Neo3 用户不知如何找 U 盘 | SAF/USB/文件系统矩阵 + 引导 | SAF/USB 真机矩阵：FAT32/exFAT/NTFS（经系统 vold/SAF，不绑 ntfs-3g）、读卡器、大容量盘；首启「从 U 盘打开」图文；每条矩阵录屏 | P0（Slice-0 本地源） |
| C4 | SMB/NAS 无自动发现、字段无指导、不能中文输入（`SC:72`） | Space Pro 用户：「NAS 不支持内网自动搜索识别，需要填写一堆东西且没备注指导」；华为家庭存储用户：「主机/共享/用户名怎么填？键盘不能输入中文」；1 星「SMB 咋链接？也没有中文输入？」；SMB 主题在 110 条中约 18 条（`RK:82`） | 网络源 UX + 协议发现 + IME | **头号差异功能**：mDNS/DNS-SD + WS-Discovery 自动列设备；表单逐字段中文提示与品牌 NAS（群晖/威联通/华为家庭存储）图文示例；强制唤起中文 IME；连接诊断卡（445 可达、SMB 协商、凭据、带宽）+ 中文错误建议（复用 NetSight 发现/诊断思路）；密码 KeyStore 加密 | P0/P1（v0.1 主打） |
| C5 | 投屏与网盘直连缺失（`SC:73`） | 「为什么不支持投屏，不支持投屏没资源」；「网盘连接都是标配了」；开发者建议 WebDAV+Alist 中转 | 源覆盖/平台审核 | WebDAV 原生支持 + 向导推荐用户自托管 Alist/OpenList/CD2；投屏走 kit cast/NetSight 另案；不做未授权网盘 | P1 |
| C6 | 3D 效果预期差/变形/衔接不顺 + 价格敏感（`SC:74`） | 「3d 效果一般」（2 星）；「画面有点变形衔接不顺畅……这功能不全还贵，其它软件基本都打 6 折 5 折」；¥59.9 双十一无折扣被对比 | 转换质量主观 + 定价信任 | 默认保守视差（0.5–0.6%）+ 三档/双滑块；眼序标记片与运动/边缘/字幕测试矩阵主观评审；公开基准与样片集，宣传不夸大；开源免费建立信任 | P0（v0.2 质量门） |
| C7 | 场景/UI 打磨：场景差强人意、工具条不清晰、进度光标 bug（`SC:75`） | 11-21 5 星详报：控制栏拉近时进度条光标圆头变大盖过进度栏，快进/后退难精准落点；开发者当天确认 | VR 交互命中区/布局 bug | 进度条命中区自适应放大、光标圆头尺寸有上限并加布局测试；控制栏绕身不越靠越近；多轮 UI/UX 评审与真机拖条验收 | P0（Slice-0 控制栏） |
| C8 | 网页连续播放黑屏有声（`SC:76`） | 用内置网页开迅雷云盘连播多片后点内部播放「绝对黑屏但有声音」，需退出重进 | 播放器/网页层状态恢复 | 播放内核状态机 + 崩溃/黑屏恢复（重建 Surface/解码器）；连播 soak 含多源切换；若做 WebView 源加专项用例 | P1 |
| C9 | IAP 不能退款的信任损耗（`SC:77`、`SC:214`） | 「购买后才发现看不懂怎么使用，还不能退款」；制度根因：PICO 自动退款仅适用直接购买应用（14 自然日/累计 ≤120 分钟/页面标注），**内购/DLC/捆绑包一律不退** | 商业模式与退款制度 | 开源免费完全规避；若未来收费：优先直接买断（符合自动退款规则）+ 页面标注退款支持 + 透明试用；付费点与开源核心用适配器隔离 PICO Entitlement | P2 |
| C10 | 新设备适配询问（`SC:78`） | 11-30 用户问是否支持「即将发布的 PICO Space」；开发者答购买绑账号、换机同账号免重购 | 设备兼容沟通 | 兼容矩阵文档化（Space Pro/4 Ultra/4 Pro/4/Neo3 真机或代理验证）；新设备发布后走 `spacepro` 基准与 soak 回归 | P2（持续） |
| C11 | 跨集群共性：眼序/曲率选项缺失、设置重启重置、密码不保存、高码率崩溃、字幕匹配 bug、8K 连播闪退（`RK:110`、`SC:95-98`） | 4XVR 1680 评（84%）、MOON 3153 评（88%）、NEX 46 评、Thru3D 222 评的差评簇高度收敛 | 播放器工程长尾 | 建「竞品差评 → issue → 验收用例」台账；v0.1 真机矩阵含 4K/8K/高码率、NTFS、SMB 密码持久化、设置持久化、字幕匹配、30 分钟连播 | P0/P1 |

---

## 5. 许可证干净积木核验

核验依据：`RK:228-256` 的逐仓许可表（W30 已逐仓/官方页核验）、`D2D` 模型与运行时许可表、`tracespace-SPEC.md:540-548` 的依赖许可范式，以及本次任务对六个自有应用仓根 LICENSE 的逐个读取（GazeDrop / HoloVoice / NetSight / Neon Coaster / Meme Museum 五个根 LICENSE 均为 MIT，版权行逐字核对；WordSpace 本地仓根 LICENSE 缺失，见 5.1 末行）。结论：**OpenStereo-XR 可以做到主仓全宽松许可，LGPL/CDDL/专有组件以独立模块 + 未修改依赖 + 声明方式隔离；GPL/AGPL/CC-NC 不进分发物。**

### 5.1 可直接使用/衍生的干净积木

| 积木 | 用途模块 | 许可（来源） | 分发注意 |
| --- | --- | --- | --- |
| kit `examples/stereo-viewer` 全部自有代码与图标流程 | `os-core-dibr`/`os-core-depth` 基线 | kit 根 LICENSE 为 MIT（`LICENSE:1-3`，Copyright (c) 2026 Boulea7）；`RK:276` 记示例均 MIT、带单测/设备测试 | 新产品仓 vendoring 冻结快照并保留版权声明；建议文件头注明来源与快照版本；PS 内模型许可文件随附 |
| MiDaS v2.1 Small 权重（Intel ISL，René Ranftl 等） | 标准深度档 | MIT（`ATTRIBUTION.txt:3-8`；`MODEL.md:9`；`D2D:53`）；上游仓库 2025-08-25 归档但许可不变 | 随 APK 附 `MiDaS-MIT.txt` 与署名 |
| EfficientNet-Lite3 主干 | MiDaS 主干 | Apache-2.0（`ATTRIBUTION.txt:10-12`） | 附 Apache 许可 |
| litert-community MiDaS FP16 转换 | PS 现用权重 | MIT（转换分发，`ATTRIBUTION.txt:14-18`） | 原样打包、保留 SHA 登记 |
| Google LiteRT 1.4.2 / GPU delegate | 推理后端一阶段 | Apache-2.0（`ATTRIBUTION.txt:20-22`；依赖坐标 `app/build.gradle.kts:53-54`） | 附 `LiteRT-NOTICES.txt` |
| ZipDepth 代码与权重（Fabio Tosi，ECCV 2026） | v0.2 首选实时模型 | **MIT**（LICENSE 实测 Copyright (c) 2026 Fabio Tosi；DR APK 内许可证文本可证；`D2D:57`、`D2D:47`） | 用官方权重/自导出 TFLite，固定 SHA + 随附 MIT；可参考 Moonlight 转换脚本思路但不拷 GPL 代码 |
| Depth Anything V2 **Small**（24.8M） | v0.2 高质量档备选 | Small 代码与权重 **Apache-2.0**（`D2D:16`、`D2D:58`；`RK:250`） | **严禁** Base/Large/Giant（CC-BY-NC-4.0）进入可分发产品，只能作 PC 研究教师模型 |
| Depth Anything 3 `DA3-SMALL/BASE/MONO/METRIC` | v0.2+ 高质量档 | Apache-2.0（`D2D:16`、`D2D:62-63`）；QAI 配方 checkpoint 身份待核对（`D2D:105`） | 立项时复核具体导出权重与许可元数据 |
| Video Depth Anything Small | 离线/时序后端（CLI 可选） | Small Apache-2.0；Base/Large CC-BY-NC（`D2D:61`） | 仅 Small 可进分发 |
| Android Media3/ExoPlayer | `os-player` 解码/轨道/字幕 | Apache-2.0（`RK:112`；`SC:187`） | 正常依赖 |
| smbj | `os-source-smb`（SMB2/3） | Apache-2.0（`RK:84`） | 正常依赖 |
| OkHttp / Coil / AndroidX / Kotlin / Compose | 网络、图片、UI | Apache-2.0（`RK:84`、`RK:97`） | 正常依赖 |
| libass | ASS 字幕渲染 | ISC（`RK:112`） | 原生库随附许可 |
| FFmpeg（仅无 GPL/nonfree 部件的 LGPL 构建） | AC-3/DTS/TrueHD/PGS 兜底 | LGPL-2.1-or-later（`RK:243`；DR 同范式 `D2D:43`） | 独立 `.so` 动态加载、About/NOTICE 附 LICENSE、构建配置与源码获取方式；不启用 `--enable-gpl/--enable-nonfree` |
| libVLC 官方 `org.videolan.android:libvlc-all` 未修改 AAR | 特殊格式兜底 | libVLC 库 LGPL-2.1+（应用层 GPL，不拷应用代码）（`RK:242`） | 只依赖官方 AAR，履行 LGPL 声明/源码/可替换义务 |
| Cling 2.x（DLNA） | `os-source-dlna` | LGPL-2.1 或 CDDL-1.0 双许可；2.x 可选 CDDL 可混淆（`RK:247`） | 选 CDDL 路径或以自研 SSDP/SOAP 替代；修改库本身须开源 |
| jUPnP | DLNA 备选 | CDDL-1.0（`RK:248`） | 未修改依赖 + 文件级声明 |
| Qualcomm QNN/QAIRT 运行时 | v0.2 NPU 后端（可选） | Qualcomm AI Stack 专有许可：只能随应用以目标码分发、不得单独抽取再分发（`RK:251`；`D2D:73`） | `libQnn*.so` 打进 APK 私有 jniLibs + 许可声明；MVP 优先 LiteRT/NNAPI 宽松栈 |
| PICO Spatial SDK 6.3.4 / Platform SDK | 空间 UI/`StereoImage`/未来 IAP | PICO 开发者协议专有、非 OSI（`RK:252`） | 仅 Gradle 依赖按协议使用，**不在仓库再分发 SDK 二进制/源码**；应用代码可保持 Apache/MIT；付费上架才接 Entitlement |
| `Pico-Developer/PICO-Spatial-SDK-Sample-SpatialVideo` 等官方样例 | 180/360、4K/8K SBS 播放参考 | 样例 LICENSE 为 Apache-2.0（Copyright 2026 PICO）（`RK:253`；`D2D:129`） | 可参考/复用样例代码并保留 NOTICE |
| iw3（`nagadomi/nunif`） | `spacepro stereo convert` 离线后端参照/封装 | 仓库 MIT（`D2D:142`） | 注意其 Windows/PyAV wheel 可能捆绑 GPL 版 FFmpeg；我们只封装或在 Mac/主机侧独立环境调用，不把二进制塞进 APK |
| 自有矩阵仓 GazeDrop / HoloVoice / NetSight / Neon Coaster / Meme Museum | 投送、诊断、字幕联动、图标/打包工具链 | 本次逐个读取各仓根 `LICENSE`：五个仓均为 **MIT**（版权行分别为 GazeDrop XR Contributors；Boulea7 and HoloVoice XR Contributors；NetSight MR Contributors；Neon Coaster XR Contributors；Meme Museum: Blob Restorer contributors）；`RK:277` 同结论 | 跨仓只走协议/Intent/HTTP 契约，不 vendoring 代码；若复用代码按 MIT 保留声明 |
| WordSpace（`wordspace-xr`） | Spatial Compose 壳/多窗模式参照 | `docs/SPEC.md:6` 声明 Apache-2.0、仓 `Boulea7/wordspace-xr`；**本次在本地工作仓根未见到 LICENSE 文件（仅 `third_party/ECDICT/LICENSE`，ECDICT 为 MIT 词库）** | 引用其模式不拷代码；若要 vendoring 先要求补根 LICENSE。2026-12-04 只读核对：本地 `wordspace-xr` 是 git 仓但无 remote，`Boulea7/wordspace-xr` GitHub 坐标经 API 查询返回 404（公开仓尚未建立/推送），根 LICENSE 待建仓时补齐（本文 7.3 第 6 项同列） |
| 素材资产（影院环境/图标/音效/字体） | `os-cinema`/UI | 只用 `pico-asset-library` 已核许可的 CC0/宽松资产（Poly Haven、Kenney、Quaternius、ambientCG、Khronos 样例等）或全部原创（`RK:269`） | 逐件登记许可与哈希；禁止使用 DR/MOON/Skybox 等任何商业场景美术与图标 |

### 5.2 红线：禁止拷入 OpenStereo-XR 主仓的来源

| 来源 | 许可（已核验） | 处置 |
| --- | --- | --- |
| `Gilleece/moonlight-android-xr`（DR 开发者同源 OpenXR 深度串流，541 stars） | **GPL-3.0**（`D2D:47`、`RK:232`） | 只读思路/参数（深度线程、时域滤波、视差数值、转换图改写方向）；**严禁复制 Kotlin/C/C++/GLSL 代码或着色器**；拷入即迫使整个作品 GPL |
| `NorthBoundWisdom/immivio`（2026-10 新开源 Quest+PICO 播放器，约 8★，Godot） | GPL-3.0（`RK:233`） | 只看 issue/路线，不拷代码 |
| `tB0nE/nightfall`（DR `edgepad` 模型署名的 Nightfall 作者项目） | GPL-3.0（`D2D:45`、`RK:234`） | 不拷代码/派生权重；深度直接用官方 ZipDepth MIT 权重 |
| `AlistGo/alist`（网盘聚合/WebDAV 中转） | AGPL-3.0（`RK:239`） | 绝不内嵌/链接进 APK；仅文字推荐用户自托管 |
| `jellyfin/jellyfin` 服务端 | GPL-2.0（`RK:240`） | 只做公开 HTTP API 客户端 |
| `mozilla-mobile/firefox-android`（GeckoView） | MPL-2.0 文件级 copyleft（`RK:249`） | MVP 不做网页源或优先系统 WebView；用 GeckoView 则不改其文件、修改部分开源 |
| `AgNO3/jcifs-ng`（SMB1） | LGPL-2.1（`RK:246`） | 仅以未修改 JAR/AAR 依赖 + 声明/可替换；新代码优先 smbj |
| `mpv-player/mpv` 默认构建 | GPLv2+（可出自取 LGPL 构建）（`RK:241`） | 优先 Media3/libVLC；用 libmpv 必须自取合规 LGPL 构建 |
| `1hakr/AnExplorer` 开源旧核心 | Apache-2.0 但代码冻结 2018 v4.0.0；「AnExplorer」商标/图标不随许可授权；6.x 商业版未开源（`RK:255`） | 仅作文件管理器架构参考；不反编译商业版；OSX 文件能力走自研 + 宽松库 |
| Depth Anything V2 Base/Large/Giant、DA3 Giant/Nested 等 | CC-BY-NC-4.0（`D2D:16`、`D2D:64`、`RK:250`） | 禁止进入开源/商业分发包；仅 PC 离线研究 |
| Apple Depth Pro 权重 | Apple 自定义许可，未明确授予商业使用权（`D2D:65`） | 不用于商业分发；可作 PC 研究对照 |
| DR 本身（代码/资源/商标/包名/截图/文案） | 商业专有 + 他人商标（`RK:260` 禁用清单含 Depthray/Woodford XR/包名） | 不反编译业务代码、不复制资产、不蹭名；商店文案用描述性「for PICO Space Pro / 适配 PICO OS 6」 |

---

## 6. Depthray 功能 → OpenStereo-XR 实现计划映射

工作量为**干净室规划估算**（人日 pd / 周），阶段总量锚定已评审排期：Slice-0 2–3 周（`RK:113`、`RK:117`）、完整 v0.1 6–10 周/1–2 人（`RK:113`）、v0.2 3–6 月/2 人且技术验证 4–8 周（`RK:147`）、1–3 天竖切（`CM:83-87`）、OA19 的 P0/P1/P2 清单（`OA19:306-313`）。优先级：**P0-S0**＝Slice-0（12 月下旬启动，可冲 2027-02-01 Devpost 的最小闭环）；**P1-v01**＝v0.1 全源；**P2-v02**＝AI 实时转换；**P0-QA**＝发布/验真前置。

| DR 能力（证据） | OSX 模块（建议包/目录） | 现有基线 | 主要工作 | 估算 | 优先级/里程碑 |
| --- | --- | --- | --- | --- | --- |
| 应用骨架/上架工程（`SC:34-43`） | `openstereo-xr` 仓：Gradle/CI/签名/许可台账/`THIRD_PARTY_NOTICES` | kit 有 Android CI 范式、R1001/16KB/spatial-lint/zero-leak 脚本；T51 要求玻璃 starter+lint+CI（`MB:57`） | 建仓（需授权）、Apache/MIT LICENSE、JDK21 CI（单测+assemble+模型校验）、release 签名 workflow、Release APK+SHA、许可扫描门禁 | 3–5 pd | **P0-QA**，Day0 |
| 本地/USB 媒体打开（`SC:49`、`SC:71`） | `os-source-local`（SAF/USB） | PS `MediaInput.kt` 已支持 content URI 图片/视频解码（`MediaInput.kt:35-228`）；Manifest 已有 VIEW filter | `ACTION_OPEN_DOCUMENT` 浏览、持久化 URI 授权、`ACTION_SEND` 接收、USB/NTFS/exFAT/读卡器真机矩阵与引导页 | 5–8 pd + 真机矩阵 | **P0-S0**（C3） |
| 播放内核/解码/控制（`SC:48`、`SC:75`） | `os-player`（Media3 + MediaCodec） | PS 自研 MediaExtractor 取帧 + 42 ms 节拍循环 + `MovieAudio` 音频时钟/焦点（`ViewerController.kt:507`；`MovieAudio.kt`） | 换/包 Media3：硬解、seek、倍速、TrackSelector、多音轨、音频焦点、Surface 零拷贝；节拍按源帧率；进度命中区修复（C7） | 8–12 pd | **P0-S0** |
| SBS/TB/180/360 布局自动识别与拆半直显（`SC:47`） | `os-layout`（`LayoutMode` + 布局识别器） | PS 仅固定 SideBySide 且会对 SBS 二次重投影（`OA19:304`）；官方 SpatialVideo 样例 Apache-2.0（`RK:253`） | MONO/SBS_HALF/SBS_FULL/TB/OU/PANO180/PANO360/MVHEVC 枚举；文件名/宽高比/元数据识别；SBS/OU 拆半直送 `StereoImage`/`VideoMaterial`；全景网格/equirect | 6–10 pd | **P0-S0**（SBS/OU）/ **P1-v01**（全景/MVHEVC） |
| 眼序交换 + 按文件记忆 + 重影修复（`SC:47`） | `os-layout` + `os-persistence` | PS 有交换开关与单测（`StereoConverter.kt:39-42`），无持久化 | DataStore 按 URI 存 eyeSwap/layout/strength；自制左右异字样片；佩戴眼序 A/B 验收；串片回归 | 2–3 pd + 设备窗 | **P0-S0** |
| 强度/视差/原图对比（`SC:47` 功能面） | `os-core-dibr` + UI 滑块 | 2% 硬限、强度 0 归零同图有测试（`StereoConverter.kt:20-30`） | 默认改 0.5–0.6% 帧宽；舒适/标准/强三档 + 强度/出屏双滑块；实时预览 | 2–4 pd | **P0-S0**（参数）/ **P2-v02**（调优） |
| 持久化/进度记忆/播放列表/连播（`SC:52`、`SC:76`） | `os-persistence`、`os-playlist` | PS 无 DataStore（`OA19:304`） | URI profile、播放位置、muted、模式；播放列表、连播、崩溃恢复、黑屏重建 | 5–8 pd | **P0-S0**（位置/设置）/ **P1-v01**（列表/恢复） |
| 字幕 SRT/WebVTT/ASS + 样式（`SC:50`） | `os-subtitle` | PS 无字幕（`OA19:304`） | Media3 字幕 + Compose 字幕层（大小/位置/延迟/背景/首选语言）；外挂 SAF + 同目录发现；ASS 走 libass（ISC）；字幕层不 warp | 8–12 pd | **P1-v01** |
| PGS/DVB 位图字幕、AC-3/DTS/TrueHD（`SC:48`、`SC:50`） | `os-subtitle`/`os-audio-codec`（FFmpeg LGPL 独立模块） | PS 仅基础音轨检测（`MediaInput.kt:153-161`） | 合规 LGPL FFmpeg 动态库 + 真机解码矩阵；PGS/DVB 渲染；NOTICE/源码声明 | 8–15 pd + 真机 | **P1-v01 后期 / P2** |
| HDR10/HLG/杜比视界、4K120/AV1（`SC:48`） | `os-player` 能力矩阵 | PS HDR 直接抛错回退（`OA19:304`）；仓有 SM8850P 基准框架（`D2D:24`） | Surface 色彩空间直出 HDR；`MediaCodecList` 能力页；SM8850P 真机逐项（含杜比视界，待实测） | 2–4 周（含真机） | **P1-v01**（HDR10/HLG）/ **待实测**（DV/4K120） |
| SMB2/3 手动连接 + 中文表单（`SC:49`、`SC:72`） | `os-source-smb`（smbj）+ `os-nas-wizard` | 矩阵有 NetSight 网络诊断 Go bridge/Kotlin（MIT 仓）；RK 已核 smbj Apache | smbj 连接/列目录/流式播放；中文 IME 表单、字段提示、凭据 KeyStore；错误码中文化 | 8–12 pd | **P1-v01**（主打 C4） |
| SMB1 老设备（DR 1.1.6 卖点，`D2D:43`） | `os-source-smb1`（jcifs-ng LGPL 独立模块） | 无 | 未修改 jcifs-ng AAR 隔离模块 + LGPL 声明；或评估 libdsm 构建配方（注意其许可）；真机老路由/硬盘盒矩阵 | 3–5 pd | **P1-v01 后期** |
| NAS 自动发现 + 诊断向导（C4） | `os-nas-wizard` + 复用 NetSight 发现引擎思路 | NetSight 已有 mDNS/SSDP/WS-Discovery/端口探测/错误码（`RK:86`、`RK:277`） | mDNS/DNS-SD + WS-Discovery 发现设备；品牌 NAS 图文；诊断卡（445/协商/凭据/带宽）；与 NetSight 应用联动或抽公共库 | 8–12 pd | **P1-v01**（差异核心） |
| DLNA/UPnP（`SC:49`） | `os-source-dlna` | 无；NetSight T42 规划 dlna.go SOAP（`MB:48`） | 自研 SSDP/SOAP（推荐，许可最干净）或 Cling 2.x CDDL 模块；设备浏览/投屏式播放 | 8–12 pd | **P1-v01** |
| Plex/Emby/Jellyfin（`SC:49`） | `os-source-media-server` | 无 | 三家公开 HTTP API 客户端（登录/库/转码直连选择）；不碰服务端；账户令牌加密存储 | 10–15 pd | **P1-v01** |
| WebDAV（`SC:73` 开发者建议路径） | `os-source-webdav`（OkHttp） | 无 | WebDAV 浏览/流式；与 Alist/OpenList 自托管场景兼容；向导文字指引 | 4–6 pd | **P1-v01** |
| 内置网页/浏览器源（`SC:49`、`SC:70`、`SC:76`） | （可选）`os-web-source` | 无；kit 有 webspatial/WebView 经验 | 一期不做；若做优先系统 WebView，不做平台抓取；黑屏恢复用例 C8 | 10+ pd | **P2/不做（政策风险）** |
| 跨应用 `content://`/GazeDrop 投送（`SC:52`、`OS6_APP_EXPLORATIONS.md:19`） | `os-integrations`（Intent/深链协议） | PS 已有 VIEW content filter（`AndroidManifest.xml:40-50`）；GazeDrop 有分享接收与落盘约定（`RK:277`） | 文档化 URI 协议（文件/位置/列表/图片）；GazeDrop 收件箱一键「在 OpenStereo 打开」；`gazedrop://beam` 对齐 | 3–5 pd | **P1-v01**（Slice-0 可先做 content 打开） |
| HoloVoice 实时字幕/翻译联动（`RK:114`） | `os-integrations` + `os-subtitle` | HoloVoice 已有端侧 ASR/双语翻译/独立转写窗（MIT）；ORT≥1.24.4 坑已踩（`D2D:245`） | 字幕副窗/轨道对接；验证与播放音轨共存、音频焦点；深度贴合字幕列 v0.2+ | 5–8 pd | **P1-v01 钩子 / P2 深化** |
| 多窗空间 UI/玻璃面板/onboarding/多语（`SC:51-52`、`SC:75`） | `os-ui-shell`（Spatial Compose + Spatial Tokens） | PS 为单面板 Compose 中英双语；WordSpace/TraceSpace SPEC 有 Subwindow/Tokens/引导模式（`tracespace-SPEC.md`）；玻璃仅 HTML 原型（`OA19:419`） | 片库主窗 + 播放窗 + 控制/字幕副窗；玻璃材质移植；3 步引导；控制栏绕身与命中区；中英 i18n 框架；无障碍 | 10–15 pd | **P0-S0**（单窗+基础控制）/ **P1-v01**（多窗+引导+玻璃） |
| 原创影院环境（`SC:51`） | `os-cinema`（环境包 + 银幕参数） | PS 无环境；kit media 有 Parallax 截图；资产库有 CC0 来源（`RK:269`） | Slice-0 1 个原创/CC0 轻量环境；v0.1 2–3 个；曲面银幕距离/尺寸/曲率 + ColorMatrix；资产许可台账 | 每个 3–6 pd | **P0-S0**（1 个）/ **P1-v01**（2–3 个）/ 10+ 远期 |
| 隐私/无账号/密码保管（`SC:53`） | `os-privacy` | PS 零权限离线 | 隐私页、无分析/广告、KeyStore 存服务器密码、移除即删；最小权限申请 | 3–5 pd | **P1-v01** |
| 深度引擎换代：ZipDepth + 自有导出/校验（`D2D:197-201`） | `os-core-depth`（模型清单/`DepthBackend`） | PS 已有固定 SHA 模型准备脚本与三级回退（`prepare_model.py`、`MonocularDepth.kt`） | 写我们自己的 ZipDepth 512×288 FP16/256 INT8 导出脚本（参考图改写思路）；模型清单（URL/字节/SHA/许可/商用标记）；ATTRIBUTION 补 ZipDepth/DA | 4–8 周技术验证 | **P2-v02 起点**（4–8 周闸门） |
| NPU 后端 ORT-QNN/QAIRT（`D2D:73-105`） | `os-core-depth-qnn` | 仓 `SM8850P_OFFLINE_BENCHMARKS.md` 有 ORT≥1.24.4 与 sherpa-onnx 验证；HoloVoice 同栈经验 | ORT 1.24.4+ QNN EP；自带 QAIRT `.so` 与 B3110 HTP context（代际待确认）；先用 QAI Hub 资产/代理基准，再实测；热稳/功耗 | 6–10 周 | **P2-v02** |
| 时序一致/边缘上采样/遮挡 gather warp/字幕保护（`D2D:111-122`） | `os-core-dibr`（GLSL/Vulkan） | PS CPU DIBR 几何完整但无 GPU/时序（`StereoConverter.kt`）；FrameDepth 有帧缓存复用雏形（`FrameDepth.kt:10-20`） | 异步深度线程 + 邮箱/governor；EMA+切镜重置；引导/双边上采样；gather warp；边缘视差衰减；字幕分层 | 4–8 周 | **P2-v02** |
| 质量档位/热切换/性能回执（`D2D:121`、`CM:73`） | `os-core-depth` + `os-bench` | PS 三深度模式（QUICK/MODEL/MAP，`ViewerController.kt:18`） | 极速/均衡/高质量三档；会话前选模型；会话结束性能回执（分辨率/帧率/后端/温度） | 2–4 周 | **P2-v02** |
| 公开基准与 CLI 工具族（`D2D:209-217`） | kit `internal/depth`、`cmd/spacepro`（`spacepro depth/stereo`） | kit CLI/MCP 64 工具契约、adb 自动化、`xr capture-shot`；`internal/gaming` 已有 moonlight 条目 | `depth bench/models`、`stereo convert`（封装 iw3，MIT）、`stereo verify`（眼序/标定片）；发布 B3110 基准报告与测试片集 | 3–6 周（可与 v0.2 并行） | **P2-v02 配套 / 可提前** |
| 离线高质量预处理/MV-HEVC 工作流（`D2D:224-230`） | `spacepro stereo convert` + Mac 管线 | iw3/SpatialConverter/StereoWeave 生态已核（`D2D:128`、`D2D:142`） | Mac 侧 iw3 DA-Small/ZipDepth 转 Full SBS/MV-HEVC；经 GazeDrop/SMB 投递；头显识别 MV-HEVC | 2–4 周 | **P1-v01 后期 / P2** |
| 评论运营与 A/B 验收文档（`SC:215`、`OA19:313`） | 仓库 issue 模板 + `docs/clones/depthray-open/MAPPING.md`、`COMPARISON_ACCEPTANCE.md` | 本文件即功能对照首件；RK 已要求 per-clone MAPPING（`GAPS_kit-cli-docs.md` 相关项） | 建「差评→issue」模板；同片源 DR/PS/OSX A/B（眼序、转换 fps、视差、音画、崩溃）；评论→版本说明闭环 | 持续（运营） | **P0-QA 起持续** |
| 未来付费/Entitlement（`SC:193`、`RK:216`） | `os-pro` 适配器（PICO Platform SDK 隔离） | 仓 `DISTRIBUTION_AND_STORE.md` 已记录审核/Entitlement 要求 | 开源核心不锁；若做 Pro 模型包/影院包，接 PICO Entitlement Check 与买断退款标注；不做不可退 IAP | 后置 | **P3（商业化决策门）** |

**里程碑与赛程对齐**（`RK:190`、`RK:204-216`、`CM:83-87`）：

- **现在–2026-12-19（中国区冲刺）**：OpenStereo-XR 不承诺完整 MVP；可由独立代理启动 Slice-0 骨架与本对照/映射文档；12-19 主力仍是 WordSpace/TraceSpace/FocusSpace/Neon Coaster（`RK:194-202`）。
- **12 月下旬–2027-02-01（Devpost 全球赛区，$50k 奖池、模拟器 + `pico-cli` 可评审）**：完成 Slice-0 → v0.1（本地立体片 + Media3 全布局 + 眼序记忆 + SAF/USB + 基础控制 + 1 原创影院 + 多窗 soak），随后补 SMB/WebDAV/DLNA/Jellyfin + 字幕 + NAS 向导/NetSight + GazeDrop/HoloVoice 钩子，提交 Devpost 并上 Vibe Lab/Early Access（`RK:207`）。
- **2027 Q1 起**：v0.2 先 4–8 周 SM8850P 技术验证（ZipDepth LiteRT GPU → ORT-QNN），公开基准达标后投入时序/遮挡/高质量档完整实时转换（`RK:215`、`RK:149`）。

---

## 7. 差异化、风险与待实测清单

### 7.1 我们相对 DR 的可辩护差异（全部来自已记录差评或许可/生态事实）

1. **许可与信任代差**：Apache/MIT 全宽松主仓 + 模型许可随附 + 公开源码；DR 是闭源商业 IAP 且其同源开源项目为 GPL-3.0（`RK:232`、`D2D:47`）。
2. **NAS 零门槛**：自动发现 + 中文表单/IME + 品牌图文 + NetSight 诊断卡，直接命中 DR 110 条评论中约 18 条 SMB/NAS 主题与四类播放器共同头号差评（`SC:72`、`RK:82`、`RK:152`）。
3. **差评级验收**：C1–C11 全部转成自动化/真机回归用例，包括进度光标命中、眼序标记片、U 盘文件系统矩阵、黑屏恢复、30 分钟 soak（第 4 节）。
4. **当代模型 + SM8850P NPU 公开基准**：ZipDepth/DA V2 Small/DA3-SMALL + LiteRT/ORT-QNN 双后端，公开 P50/P95/功耗/热与样片集；DR 停在 ZipDepth/MiDaS 一代且无 NPU 路径（`D2D:26`、`D2D:109`、`D2D:232-234`）。
5. **轻量与开放工具链**：不内置 154 MB GeckoView 与数百 MB ASTC/HRTF；提供 `spacepro depth/stereo` CLI 与 iw3 离线转换腿，形成「Mac/PC 批量转 SBS → GazeDrop/SMB 投递 → 头显播放/实时转换」闭环（`D2D:204`、`D2D:209-217`）。
6. **矩阵联动**：GazeDrop 投片、NetSight 诊断、HoloVoice 字幕/翻译、PhotoSpace/TraceSpace 共用深度与标定内核——单一商业播放器没有的生态面（`RK:114`、`D2D:244-248`）。

### 7.2 主要风险与对策（综合 `CM:93-100`、`D2D:251-293`）

| 风险 | 说明 | 对策 |
| --- | --- | --- |
| 转换画质追平需大量主观调优 | DR 有单人 5 周 6 版与盲测参数积累；PS 仅 MiDaS 256 演示级 | v0.1 主打零算法风险的现成立体片；v0.2 保守默认强度 + 测试片矩阵 + 真人佩戴评审；不夸大效果 |
| SM8850P NPU 工具链不可外推 | QAI 基准最接近代际是 Galaxy S26/XR2 Gen2 代理；HTP 代际（v75/v79 或更新）未从只读属性确认；QNN context 与架构绑定 | 先 LiteRT GPU 零越权路径；QNN 阶段自带 QAIRT `.so` 与 context；用同一模型/输入在 B3110 实测计时/热/功耗，代理数字只作预期（`D2D:109`） |
| ORT 在 SM8850P 的 SIGILL 坑 | 内核开 SME 且 Android 16 收紧向量探测，ORT ≤1.23.2 初始化秒退 | ORT ≥1.24.4（HoloVoice/sherpa-onnx 已验证）（`D2D:24`、`D2D:245`） |
| 全格式长尾 | 4K120/AV1/杜比视界/PGS/DVB/AC-3/DTS/NTFS/8K 连播均未在 B3110 验证 | Media3 硬解优先 + LGPL FFmpeg/libVLC 兜底；真机验收矩阵逐项过；能力页如实标注 |
| 许可传染 | GPL 的 moonlight/nightfall/immivio、AGPL 的 Alist、LGPL 的 FFmpeg/VLC/Cling/jcifs、高通专有 QNN | 第 5 节分轨：主仓宽松；copyleft/专有组件独立模块、未修改依赖、声明/源码/替换；CI 许可扫描；模型许可与代码许可分开审计 |
| 商标/商店政策 | Depthray 等名称与图标受保护；YouTube/网盘入口曾被砍 | 独立原创名 OpenStereo-XR（名称可用性待核查）；不蹭名、不用对方素材；不做未授权平台抓取；上架遵守 PICO 内容政策 |
| 建仓/发布授权与设备窗口 | `Boulea7/openstereo-xr` 仓不存在；签名上架、购买对照应用、佩戴验收需用户授权与头显窗口 | 本文与 MAPPING 先行；建仓、设备 10–15 分钟走查、是否付费决策列为用户决策门（`OA19:314`、`GAPS_games-clones.md:136`） |

### 7.3 待实测/待补清单（本文不做推测性填充）

1. **DR 在 Space Pro 上的真实转换表现**：转换分辨率、深度率、丢帧、视差档位、眼序正确性、4K120/AV1/HDR/杜比视界/PGS 解码、5 分钟试用触发逻辑、¥59.9 IAP 购买与 Entitlement 流程——需同片源佩戴 A/B（`D2D:255`、`SC:256`）。
2. **PS 0.3.0 佩戴验收**：双眼融合、控制器拖条、扬声器延迟、30 分钟 soak 均未做（`README.md:53` 自列体验层验收待补）。设备装机版本以 2026-12-04 只读 `adb dumpsys package` 复核为准：`dev.spacepro.stereoviewer` 已装 **0.3.0 / versionCode 4**（当日 03:49 更新；`OA19:446`、`OA19:464` 记 APK=源码=装机包三方哈希一致）；更早的接管审计快照曾记录机上为 0.2.1 / versionCode 3（`GAPS_games-clones.md:127`）。`README.md:45` 的 62 帧 / 2.681 s / 22.75 fps 基准明确采自 0.2.1 的正式播放控制器，其固定 42 ms 节拍在 0.3.0 `ViewerController.kt:507` 未变；0.3.0 有声版模拟器的 57 对时钟数据见 `README.md:47`。
3. **B3110 深度基准**：ZipDepth/DA V2 Small/DA3-SMALL/MiDaS 在 LiteRT GPU 与 ORT-QNN 的 P50/P95、后端名、功耗、热降频；PS 记录的 MiDaS GPU 108–166 ms 口径需用统一基准复核（`OA19:464`；`D2D:109`）。
4. **MV-HEVC 硬解/多视图**在 PICO OS 6 + SM8850P 的 MediaCodec 行为；PICO VideoMaterial 文档正文为前端渲染，布局枚举以 SDK 实际 API 为准（`D2D:293`）。
5. **edgepad 图结构与 Nightfall MIT/GPL 关系**、QAI DA3 配方 checkpoint 身份、Depth Pro 商用许可、MNN/NCNN/NNAPI 路线、Reddit/酷安/BBS 最新评价补采（`D2D:293`、`D2D:151`）。
6. **OpenStereo-XR 仓名/商标可用性**、wordspace-xr 根 LICENSE 补件、PICO 商店分成/签约条款（`RK:286`；本文第 5.1 节）。

---

## 8. 证据来源

**本仓文档（均为仓库相对路径，2026-12-04 读取）**

| 路径 | 本文使用内容 |
| --- | --- |
| `docs/research/claude-sweep/pico-store-clones.md` | Depthray 商品/价格/评分/功能/110 条评论主题（第一节，:28-85）、23 应用全景表（:92-121）、候选 8 开源播放器规划与合规（:182-193）、退款制度（:214）、评论运营（:215）、待验证与来源表（:256-302） |
| `docs/research/claude-sweep/depth-2d3d.md` | APK 只读核对与同源证据（:8、:30-47）、模型许可/尺寸/基准表（:49-109）、DIBR 升级八条（:111-122）、格式/MV-HEVC/iw3（:124-144）、落地点子与模块文件对应（:195-249）、待验证与事实核查（:251-293） |
| `docs/clones/RANKING.md` | Top15 评分（openstereo-v01 #6 4.05、openstereo-ai #10 3.60）、v0.1/v0.2 切片与排期（:108-117、:143-149、:204-216）、许可红线表（:224-256）、商标禁用（:258-264）、自有干净资产（:274-278） |
| `docs/research/claude-brainstorm/clones-money.md` | m01 OpenStereo 完整体验流程/技术方案/1–3 天 MVP/风险/仓名建议（:57-102）、前提纠正与变现原则（:13、:25、:35） |
| `docs/handoff/GAPS_own-apps.md` | OA-19 Parallax 影院化缺口硬证据与 P0/P1/P2 方案（:301-314）、DW-3 现状与真机数据（:446、:464） |
| `docs/handoff/MASTER_BACKLOG.md` | T51 depthray-open 立项（:57、:126）、T57 soak（:63） |
| `docs/handoff/GAPS_games-clones.md` | M03 Depthray 复刻里程碑与前提校准 X5（Depthray 非「包装官方能力」、PICO 无第三方 mono2stereo API，:75）、执行者与用户决策门（:120-136） |
| `docs/OS6_APP_EXPLORATIONS.md` | Depthray 1.1.6 真机安装与 `content://` 匹配验证（:19） |
| `docs/clones/tracespace-SPEC.md` | Apache-2.0 + MIT vendoring 范式与依赖许可表（:8、:134、:540-548） |
| `examples/stereo-viewer/`（Codex 只读检出，0.3.0） | `README.md`、`MODEL.md`、`app/build.gradle.kts`、`AndroidManifest.xml`、`ATTRIBUTION.txt`、`StereoConverter.kt`、`MonocularDepth.kt`、`FrameDepth.kt`、`MediaInput.kt`、`ViewerController.kt`、`ViewerScreen.kt`、`res/values*/strings.xml` |
| `LICENSE`（kit 根） | kit 示例 MIT 许可 |
| 六个应用仓根 `LICENSE` / `wordspace-xr/docs/SPEC.md` | 矩阵联动模块许可核验（第 5.1 节） |

**关键外部来源（URL，访问/复核 2026-12-04；完整来源表见 SC/D2D）**

- Depthray PICO 中国商店页：https://store.picoxr.com/cn/detail/1/7687668893993123845
- Woodford XR 官网（功能与开源项目清单）：https://www.woodfordxr.com/apps.html
- Meta Quest 商店页（Depthray 3D Video Player，体验 ID 1343679048826072）：https://www.meta.com/en-gb/experiences/depthray-3d-video-player/1343679048826072/
- 全球 PICO 内购页（USD 9.99）：https://store-global.picoxr.com/en/detail/3/7690637057042972725
- 同源开源项目（GPL-3.0，仅思路参考）：https://github.com/Gilleece/moonlight-android-xr
- Depthray SMB 库配方：https://github.com/Gilleece/depthray-libdsm
- ZipDepth（MIT，代码+权重）：https://github.com/fabiotosi92/ZipDepth ；论文 https://arxiv.org/abs/2607.08771
- Depth Anything V2（Small Apache-2.0 / Base-Large CC-BY-NC）：https://github.com/DepthAnything/Depth-Anything-V2
- Depth Anything 3（Apache 变体与 NC 变体）：https://github.com/ByteDance-Seed/Depth-Anything-3
- MiDaS（MIT，已归档）：https://github.com/isl-org/MiDaS ；PS 权重出处 https://huggingface.co/litert-community/MiDaS-small
- ZipDepth QNN/SM8350 量化参考（应用代码 0BSD、模型 MIT、QAIRT 专有）：https://github.com/meh301/ZipDepth-Quantized-Qualcomm-QNN-SM8350
- Qualcomm AI Hub 深度模型 perf 基准：https://aihub.qualcomm.com/mobile/models/depth_anything_v2 、https://aihub.qualcomm.com/mobile/models/midas
- iw3/nunif（MIT，2D→SBS 离线工具）：https://github.com/nagadomi/nunif/blob/master/iw3/README.md
- PICO 官方 SpatialVideo 样例（Apache-2.0）：https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialVideo ；VideoMaterial 文档：https://developer-cn.picoxr.com/document/spatial-sdk/use-video-material/
- PICO 官方 B 站上线视频：https://www.bilibili.com/video/BV1GWJk6xENT/

**方法学备注**：商店定量数据以当日 `_ROUTER_DATA` 嵌入字段与评论接口分布为准；评论主题来自全量/差评样本归纳，不披露用户昵称；外部 URL 经独立事实核查代理逐一 HTTP/API 核验（约 30 个做正文级比对，无死链/编造 URL，见 `D2D:267`）。本文不构成对任何商业产品的法律或质量结论；涉及上架、收费、商标与真机验收的事项以用户授权后的实测与法务动作准。

**2026-12-04 接管怀疑论复核记录**：对第 1 节十条承重结论逐条回源并复跑只读核验——重解析当日商店嵌入 JSON 与 110 条评论原始留档（星级分布 80/14/10/5/5、推荐率 91%、≤3 星恰 19 条、关键引语逐字命中）；对已留档的 Depthray APK 解包模型重算 SHA-256（四个前缀与 `D2D:38-41` 全一致，其中三个与 moonlight 公开资产同哈希）；逐个读取六个矩阵仓根 LICENSE（五个 MIT 版权行逐字相符，WordSpace 根 LICENSE 确缺）；只读 `adb dumpsys package` 复核机上 Parallax Studio 为 0.3.0/versionCode 4、Depthray 为 1.1.6/versionCode 29；经 GitHub API 复核 moonlight/ZipDepth/immivio/nightfall/nunif/Alist/jellyfin/DA/MiDaS 的许可与星标，并对第 8 节 19 个外部 URL 做状态检查（17 个 200；Meta 页对裸 curl 返回 400、nunif 网页返回 429 限流，均为反爬/限流，其内容已由 `SC`/`D2D` 的渲染与 API 核验记录支撑）。本轮就地更正 4 处：PS 样片数量（2 段运动样片 + 1 张照片，非「3 段小样片」）、7.3 第 2 项机上 PS 版本时点（当前为 0.3.0/vc4，0.2.1/vc3 是更早快照，62 帧基准采自 0.2.1 控制器）、第 5 节开头六仓 LICENSE 表述、WordSpace GitHub 坐标当前 404/本地无 remote。未新增「待实测」项：第 7.3 节清单已覆盖全部需真机窗口或法务动作的未决事项。
