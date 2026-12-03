# PICO OS 6 商店应用与开发对照

2026 年 12 月 4 日核对中国区商店。四个分类页和 55 个搜索结果页合计出现 395 个不同的主商品。最适合短期独立实现的是把自己的参考图贴到真实纸面、就地预览收到的 PDF，以及观看自己的立体媒体。设备侧记录来自 OS 6.3.0，实际投送和屏幕编码另有现场记录。

## 查询范围

| 中国区公开页面 | 查询方法 | 当时加载的主商品 |
| --- | --- | --- |
| [Space Pro 专区](https://store.picoxr.com/cn/tab/2/163)、[应用](https://store.picoxr.com/cn/tab/1/55/97)、[免费](https://store.picoxr.com/cn/tab/1/56/98)、[无手柄专区](https://store.picoxr.com/cn/tab/1/158/1172) | 读取页面渲染后的商品链接。无手柄专区滚动三次，读至末尾。 | 依次有 60、25、26、47 张带标题的卡片。Space Pro 专区内去重 38 个，四页合并去重 106 个。 |
| 22 个应用搜索页 | 每个词查看「全部应用」的首个结果页。检索文件、PDF、阅读、漫画、办公、远程桌面、白板、绘画、建模、全景、摄影、空间测量、扫描、立体、相片、录音、音乐、专注、计时、单词、UVC、过山车。[查询示例](https://store.picoxr.com/cn/search/1?keyWords=PDF) | 286 次展示，去重 240 个。 |
| 33 个综合搜索页 | 每个词读综合结果首页的应用。检索寸手、尺规、空间尺、测量、测距、直尺、白板、笔记、讲演、节拍器、钢琴、练字、文件管理、冥想、专注、单词、画笔、建模、尺子、尺、量尺、空间测量、空间测距、室内测量、测距仪、距离、测绘、平面、水平仪、hand ruler、ruler、measure、spotlight。[查询示例](https://store.picoxr.com/cn/search?keyWords=ruler) | 251 次展示，去重 166 个。 |

两个搜索入口合计用了 50 个不同的词。三个来源合并得到 695 次主商品展示，以商品 ID 去重为 395 个，已排除捆绑包和独立附加内容。搜索中会混入名称或简介相近的游戏。下文按三项条件筛选工具，即可找到有效的国区详情、详情明示支持 Space Pro、公开描述能落实到一项可测试的操作。系统自带组件另据 PICO 官方说明和量产设备记录。价格均为核对时商品页所列人民币金额。

## 与现有工作直接相关的应用

| 产品或系统组件 | 可核实的能力 | 开源项目可采用的实现或验证方法 |
| --- | --- | --- |
| Depthray 3D 视频播放器 | 中国区版本 1.1.6，11 月 20 日更新。应用可获取，**「Depthray 解锁」内购 ¥59.90**。商品列出在头显上将单目影片实时转成立体、播放已有左右或上下片源，以及读取本地、USB 和网络媒体。本轮真机安装的是 1.1.6，系统可将含 `content://` 的 MP4 和 JPEG 打开请求匹配到该应用。内购权益和转换帧率仍待实际播放验证。 | 将单目转换、现成立体片的解包分别设计成播放模式。用同一张带左右眼标记的已知测试片核对眼序，再用单目运动片测试转换。[Depthray 商品及内购](https://store.picoxr.com/cn/detail/1/7687668893993123845) |
| PICO TV | 商店将此版本的支持机型列为 Space Pro。官方介绍有一键转立体、全景直播、文字或语音搜片。已采集的 OS 6.3.0 系统元数据列出 `pico_tv.open_mono2stereo`，作用于 PICO TV 正在播放的受支持内容。 | 可以把同一片段在第一方播放器中的观感用作对照。真机上的 PICO TV 5.1.3 没有匹配通用 MP4 `content://` 打开请求。该动作的公开参数没有自定义帧输入或左右眼输出，普通应用中的实时转换须独立验证。[PICO TV 商店页](https://store.picoxr.com/cn/detail/1/7633313726493491206) · [真机导出的 App Functions](APP_FUNCTIONS_CATALOG.md) |
| PICO 本地播放器 | PICO 产品页列出本地、USB、NAS、MV-HEVC、字幕与音轨，以及实时 2D 转 3D。真机另枚举到 `com.picoxr.videoplayer` 的播放、定位、屏幕尺寸和场景控制等 11 项动作。 | 开源播放器可先通过系统文件选择器取得单个影片，允许用户选择交给系统播放器或在应用内播放。真机只读查询已匹配到此包的 MP4 `content://` 打开入口。还需播放样片验证编码与布局。[PICO 产品说明](https://www.picoxr.com/cn/products/pico-space-pro/) · [本地播放器与 PICO TV 分包记录](APP_FUNCTIONS_CATALOG.md) |
| 4XVR 视频播放器 | 开发者列出头显端 2D 转 3D、MVC 蓝光立体片、USB 存储和多种 NAS 协议，还支持已有片源的多种左右或上下排列。 | 对片源分别保存投影方式、眼序和上次位置。用 SBS 画面和单目画面各测一次。记录实际解码的尺寸、帧数和是否丢帧。[4XVR 商店页](https://store.picoxr.com/cn/detail/1/7278276366968291383) |
| Thru3D 媒体播放器 | 商店列出对普通视频和照片分别调节立体强度、兼容的空间照片与 MV-HEVC、端侧字幕及人物透视。 | 单独提供立体强度和回到平面的控制。用快速横移、前景边缘与字幕检验视差是否闪动。人物分割和字幕分别验收。[Thru3D 商店页](https://store.picoxr.com/cn/detail/1/7694550447880814627) |
| Kandao XR | 支持播放看到科技相机拍摄的空间视频、全景视频、3D 照片和全景照片，商店显示兼容 Space Pro。 | 用自有的双目照片或标准测试图校验左右顺序、投影和初始视角。把真实双目素材作为转换效果之外的独立参照。[Kandao XR 商店页](https://store.picoxr.com/cn/detail/1/7343539465668821028) |
| 虚拟房屋编辑器 | 开发者说明墙、地板和天花板可按设计生成网格。家具可拖动、旋转和摆放。应用列在国区商店的早期测试项目中。 | 将用户编辑的设计尺寸和由设备命中点测得的尺寸分别标明。测量可采用真实房间网格，编辑器可使用自行生成的模型。[商店页](https://store.picoxr.com/cn/detail/1/7166549269078343688) · [PICO 空间网格](https://developer-cn.picoxr.com/document/spatial-sdk/spatial-mesh/) |
| 拼图巡游 | Space Pro 专区可见。开发者介绍拼图模型由真实地点的摄影测量扫描制成，用户在空间中拾取和拼合。 | 用自己制作的模型测小尺寸目标的选取、旋转和放手位置。另加一个原尺寸刻度物检验比例。拍摄重建、渲染和头显现场测距各自验证。[拼图巡游商店页](https://store.picoxr.com/cn/detail/1/2870) · [PICO 三维资源加载](https://developer-cn.picoxr.com/document/spatial-sdk/asset-bundle/) |
| 再度光年 | 开发者列出手机端上传图片、PDF、视频后同步到头显资料库，并按类型预览，可用于多人演示。 | GazeDrop 的同类流程可以直接用现有的发送、收件与保存回执。从安卓系统分享进入，以实际打开文件、大小和摘要核验接收结果。[再度光年商店页](https://store.picoxr.com/cn/detail/1/7533525830631358464) · [GazeDrop 真实双端演示](https://github.com/Boulea7/gazedrop-xr/pull/1) |
| PICO 系统文件 | 量产 OS 6.3.0 的 `com.picoxr.files` 实际公布了新窗口、最近文件、文件信息等动作。本仓已有正常文件选择器与系统分享的开发路线。 | 用 Android 的 `ACTION_OPEN_DOCUMENT` 读取用户选中的本机或 USB 文件。保留 `content://` URI。测试拔盘、拒绝和重新授权。[设备端动作](APP_FUNCTIONS_CATALOG.md) · [Android 存储访问框架](https://developer.android.com/training/data-storage/shared/documents-files) |
| PICO 互联 | 官方支持最多三块桌面。量产 App Functions 列出增加和最小化窗口。增加屏幕的动作说明，达到当前限制时会返回提示。此前三块 Mac 显示器同时存在的现场，发送端在同一观察窗口只记录了两路屏幕编码。 | 诊断第三屏时分别记录 Mac 显示器、互联内选中的桌面、实际发送的视频流和头显显示的窗口。每个桌面选择不同编号的本地测试卡，观察是否在独立更新。[PICO 互联](https://www.picoxr.com/cn/software/pico-connect) · [三屏现场记录](MAC_THREE_DISPLAY_FIELD_REPORT.md) |
| XR Profiling Toolkit | 国区页面列出 VR 和 MR 测试场景、图形特性开关、自动测试、性能数据导出及报告。 | 比较立体转换开启前后的相同影片片段。分别记录源帧时间、深度计算、双目渲染和呈现。通用基准用于比较图形开销，实际影片与头显窗口各自留数据。[商店页](https://store.picoxr.com/cn/detail/1/7576925939398098984) |

## 空间工具、文件和创作

| 商品与当日收费方式 | 商品描述与可独立开发的部分 |
| --- | --- |
| 金冉画板 0.2.0 ¥69.90，墙绘投影 1.0.2 ¥29.90，铅笔－学习画画 1.0.0 ¥34.90 | 金冉画板把参考图贴在真实画板上，可缩放、旋转、改透明度。墙绘投影使用真实墙面，铅笔支持真实纸笔练习。三个产品共同指向一件小工具，即把用户自己的图固定在一个现实平面上。[金冉画板](https://store.picoxr.com/cn/detail/1/7675608038585221166) · [墙绘投影](https://store.picoxr.com/cn/detail/1/7704997488868081706) · [铅笔－学习画画](https://store.picoxr.com/cn/detail/1/7683944882641092661) |
| AirScan 空间扫描 1.0，获取 | 开发者称头显端记录照片、深度与头部姿态，可生成带尺寸的平面图，导出 SVG、DXF、PDF、GLB 或 PLY。可先独立实现两个表面点的米制距离与导出。自动房间轮廓与纹理重建需分别验证。[AirScan](https://store.picoxr.com/cn/detail/1/7708851462521208885) |
| AnExplorer 文件管理器 6.0.8，普通版获取并含内购。专业版当日 ¥99.90，原价 ¥198.90 | 开发者列出 USB 与本地文件、PDF、图片和压缩包浏览。GazeDrop 收件页可先支持 PDF 翻页和图片缩放，使用同一落盘文件，避免重复传输。[普通版](https://store.picoxr.com/cn/detail/1/7293748670124703750) · [专业版](https://store.picoxr.com/cn/detail/1/7576377778292031541) |
| 空间笔记 1.0、XR-PPT Player 0.2，均显示获取 | 空间笔记支持指尖书写、导入 PDF 并导出带批注的文档。XR-PPT 从其平台展示课件。先做离线 PDF 翻页和书签，直接播放 PPTX、编辑批注可以各自验收。[空间笔记](https://store.picoxr.com/cn/detail/1/7694946630201671715) · [XR-PPT Player](https://store.picoxr.com/cn/detail/1/7420155484159721512) |
| 空间术语 1.11，获取 | 商品写明可开多个终端、管理远程服务器和在本地 Termux 运行 CLI。Persona 或 Buffin 可用实机对照窗口切换、恢复目录和离线提示，另行核验各自 Mac 宿主中的实际进程。[空间术语](https://store.picoxr.com/cn/detail/1/7703047082633920512) |
| 写意画笔 2.1.0、写意建模 1.1.0，均显示获取 | 两款商品分别说明了 Open Brush 和 Open Blocks 来源。有完整画笔或建模需求时可复用已有实现，直接查阅源仓的 Apache 2.0 许可和版权文件。[写意画笔](https://store.picoxr.com/cn/detail/1/7539111599894855707) · [画笔代码与许可](https://github.com/bigeyex/openqybrush/blob/main/LICENSE) · [写意建模](https://store.picoxr.com/cn/detail/1/7541721832144060443) · [Open Blocks 上游许可](https://github.com/icosa-foundation/open-blocks/blob/main/LICENSE) |
| 高空冒险 0.2.3 ¥24.90，漫步地球 1.4.9 当日 ¥21.90，原价 ¥39.90 | 前者把海岛过山车标作测试内容，并提供 VR／MR 场景切换。后者支持在全景地点环顾，在部分地点前后移动。用原创轨道核验坐姿启停，或用自己的全景照片连接游览热点，能够分别测试这两类交互。[高空冒险](https://store.picoxr.com/cn/detail/1/7405152167406862376) · [漫步地球](https://store.picoxr.com/cn/detail/1/7591715194045464626) |
| UVC 快传 1.5，获取 | 这个开源工具在 Android USB 主机外接 UVC 摄像头后，可把 MJPEG 发到局域网。其状态接口可供 CLI 查询摄像头协商情况。官方扩展坞的桌面输入需要单独核对通路。[UVC 快传](https://store.picoxr.com/cn/detail/1/7673593512746680361) · [源码和状态接口](https://github.com/ShirasawaSama/EasyUVCStreamer) |
| VR 单词斩 1.58，¥59.90 | 商品介绍把词库和音乐结合。若目标是少量自选词的复习，可导入自己的双语词表，在空间窗口中翻卡，用系统语音朗读并恢复上次进度。[VR 单词斩](https://store.picoxr.com/cn/detail/1/7340942965126447123) |

## 四个可复现的项目

### 给真实纸面贴参考图

通过系统文件选择器打开自己的图片，在 PICO 空间网格上用三个非共线命中点确定纸面的方向与尺寸。把图像贴到该平面，提供透明度、旋转、锁定和一键隐藏。可用平面材质显示图像，若需要离开后回来继续画，可按官方锚点流程保存和重新定位。[PICO 空间网格](https://developer-cn.picoxr.com/document/spatial-sdk/spatial-mesh/) · [可贴图材质](https://developer-cn.picoxr.com/document/spatial-sdk/material/) · [空间锚点](https://developer.picoxr.com/document/spatial-sdk/spatial-anchor/)

先用一张有 10 厘米方格的打印纸校准，再沿三个角、边中点和圆心检查重合。记录直视、侧视和离开后返回的偏差，跟踪丢失时允许重新对齐。桌面高度和纸面上实际落笔的位置均应在佩戴状态验证。

### 端侧立体播放器

PICO 的 `VideoMaterial` 提供单视、左右并排及多视图等显示布局。公开 SpatialVideo 例程展示空间视频播放与沉浸切换。由单目视频生成两个不同视点，还需要产生与画面内容相关的视差，以及处理前景边缘处新露出的背景。官方在系统影院提供实时转换的产品说明，没有公开承诺向第三方返回其转换结果。[VideoMaterial 开发指南](https://developer-cn.picoxr.com/document/spatial-sdk/use-video-material/) · [官方 SpatialVideo 示例](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialVideo)

首轮可使用左右眼各有不同字母的短片、前景移动且有固定前后关系的单目图形，以及包含遮挡边缘的自然运动片。记录本机实际解码尺寸、转换频率、左右眼是否对调、新露出区域的伪影以及关闭转换后的状态。商品页所写的最高解码规格和实际转换帧率分别记录。

可用 DeoVR Classic 对照同一段本地测试片。发行方的帮助页分别列出新版 DeoVR 和 Classic 的 PICO 商店条目，另为 Classic 提供 SideQuest 的「DeoVR Pico」下载入口。2026 年 12 月 4 日，新版国际商品页显示 1.18.1 并列出 Space Pro。国区公开目录用两个国际商品 ID 均未返回有效详情；同一天查询国区已上架的播放器能正常返回商品。中文界面也可能属于国际商店，可用域名区分入口。[发行方平台清单](https://deovr.zendesk.com/hc/en-us/articles/35162609176477-Install-DeoVR-App) · [新版国际商品页](https://store-global.picoxr.com/global/detail/1/7628239608660525061) · [Classic 国际商品页](https://store-global.picoxr.com/global/detail/1/7093170485210398725)

本次实机使用发行方链接的 SideQuest PICO 包 `com.deovr.pico`，版本 15.11.4031（4031）。安装前校验了 APK 签名和 arm64-v8a，安装后读回设备上的 `base.apk`，SHA-256 与下载原件一致，Android 也能解析启动入口。安装时保留了正在使用的窗口。沉浸播放、手势、音轨及帧率待佩戴测试。[DeoVR Pico 下载页](https://sidequestvr.com/app/12018/deovr-pico)

### 房间两点测量

设备硬件提供 dToF 深度感知。PICO Spatial SDK 能提供扫描表面的三角网格，并随使用者移动更新。可沿指向射线取两个真实表面命中点，在同一米制参考空间内求距离。视频中的相对深度只有在明确的尺度标定条件下才有物理长度含义。[Space Pro 感知规格](https://www.picoxr.com/cn/products/pico-space-pro/specs) · [空间网格指南](https://developer-cn.picoxr.com/document/spatial-sdk/spatial-mesh/) · [官方 SpatialMesh 示例](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialMesh)

用卷尺标出 0.5 米、1 米和 2 米，每档重复取点，记录偏差、距离变化、跟踪丢失以及无命中时的界面。把网格更新延迟、玻璃或镜面误判、人工选点偏差分别记录，先验证最稳定的漫反射墙面。未完成尺标比对的构建应把读数标为估测。

### 文件投送后直接预览

以同一张公开测试图片、一份页码各异的自制 PDF 和一段自制 SBS 视频，从系统文件应用分享至 GazeDrop。接收后从本地查看图片，使用 Android 的 `PdfRenderer` 顺序打开和关闭 PDF 页面，再在断网后恢复上次页码。对视频系统则可传入带读取授权的 `content://`。文件名与内容摘要贯穿发送、接收和预览。演练同名文件、拒收、离线后重查、视频 URI 已失效的恢复过程。现有双端证据覆盖收发与落盘。跨应用实际播放及离线翻页仍需现场验收。[Android 接收系统分享](https://developer.android.com/training/sharing/receive) · [Android PDF 渲染](https://developer.android.com/reference/android/graphics/pdf/PdfRenderer) · [GazeDrop 实际收发](https://github.com/Boulea7/gazedrop-xr/pull/1)

## 从实验工程到可安装 APK

上述四个实验以及 `examples/spatial-compose-kotlin/`、`~/Developer/Personal/vibelab-starter` 一类 Gradle 工程，统一用 `spacepro app build` 复现构建，避免每个 worker 手抄 `JAVA_HOME`/`ANDROID_HOME` 与锁参数：

```bash
spacepro toolchain resolve --json          # 确认 JDK 17/21 与 Android SDK build-tools
spacepro app build --project <实验工程目录> --jdk 17 --dry-run --json   # 先看解析环境与 argv
spacepro app build --project <实验工程目录> --variant debug --jdk 17 --json
```

命令自动注入解析出的工具链环境、按工程加 `~/.cache/spacepro/locks/build-<hash>.lock` 互斥锁、把完整日志落到 `~/.cache/spacepro/logs/`、汇总 JUnit 测试统计，并在信封 `data.artifacts[]` 给出 APK 的 `path/bytes/sha256/package`。2026-12-04 对 `vibelab-starter` 的真实 debug 构建产出 `app-debug.apk`（约 31 MB，包名 `io.github.boulea7.vibelabstarter`，SHA-256 与 `shasum` 一致）。拿到 APK 后用 `spacepro offline sideload <apk>` 或 `spacepro system verify-apk` 进入安装与核验环节；构建细节与退出码见 [`TOOLCHAIN_AND_WORKFLOWS.md` 第 6 节](TOOLCHAIN_AND_WORKFLOWS.md#6-可复现构建spacepro-toolchain-resolve-与-spacepro-app-build) 与 [`DISTRIBUTION_AND_STORE.md` 第三节](DISTRIBUTION_AND_STORE.md)。
