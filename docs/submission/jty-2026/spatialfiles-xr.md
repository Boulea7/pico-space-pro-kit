# 第十一届金陀螺奖申报包 · SpatialFiles 空间文件柜

> 本文件为可直接粘贴的申报材料，只备料、不打开/不填写/不提交任何表单。
> 企业名称统一填团队名 **Boulea7**；联系人姓名、联系方式两栏留空，由申报人本人填写，本材料不含任何真实姓名、手机号、微信或邮箱。
> 备料日期：2026-12-05。产品事实来自公开仓库 <https://github.com/Boulea7/spatialfiles-xr> 的 README、`docs/SPEC.md`、`docs/SOAK_CHECKLIST.md` 与 `store/` 素材；本稿在同目录套件旧稿 `../spatialfiles-xr.md`（PICO Space Program 申报稿）基础上按金陀螺字段与 1200–1900 字要求重写。
> 第 6 款候选在 PhotoSpace 与 SpatialFiles 之间按「素材与完成度」比较后选定 SpatialFiles：v1.0 主链路完整交付、222 个测试全绿、中英隐私政策完整、30 张真实渲染界面帧与 4 张详情图齐备且已有金陀螺类目论证；PhotoSpace 的 MR 挂墙 Stage 与隐私政策占位仍未收尾。

---

## 一、表单字段对照（按题号顺序）

| 题号 | 字段 | 粘贴内容 |
| --- | --- | --- |
| 01 | 企业名称* | `Boulea7` |
| 02 | 参评奖项-游戏类（多选≤2） | 不勾选 |
| 03 | 参评奖项-XR类（多选≤2） | ☑ VR/AR创新之星 |
| 04 | 参评作品名称*（50字内） | `SpatialFiles 空间文件柜：PICO Space Pro W1+W2 双窗原生空间文件管理` |
| 05 | 参评作品版号 | ☑ 无版号（工具/应用类，无游戏版号） |
| 06 | 宣传视频链接（选填） | `无`（仓库当前无视频文件、`vibelab.yaml` videos 为空；旧稿已建议补录 1–3 分钟真机实录，本包不虚构链接） |
| 07 | 参评企业/产品简介*（2000字内） | 见第二节正文 |
| 08 | 参选作品素材* | 3 张合规副本，见第三节 |
| 09 | 参评联系人姓名* | （留空，本人填写） |
| 10 | 联系方式（微信/电话/邮箱）* | （留空，本人填写） |

---

## 二、可直接粘贴的简介正文

SpatialFiles（空间文件柜）是面向 PICO Space Pro / PICO OS 6 的原生空间文件管理应用，用 Kotlin 与 PICO Spatial SDK 6.3.4 的 Spatial Compose 构建，包名 `io.github.boulea7.spatialfiles`，版本 1.0.0，默认简体中文、可一键切换 English，产品代码与原创素材以 Apache-2.0 协议开源，仓库地址 https://github.com/Boulea7/spatialfiles-xr 。它没有把手机文件管理器拉伸成一块 2D 面板，而是按空间计算的使用方式重新设计了文件柜：W1 文件柜主窗与 W2 独立预览/传输窗在共享空间同屏协作，打通系统授权文件夹、U 盘与 GazeDrop 投件三条真实本地文件链路。

技术创新体现在原生空间双窗架构与可复现工程上。W1 是 Manifest 声明的 MainPlanarWindow（Form.Planar，1120×680dp），作为进程级导航根，负责来源导航、目录面包屑与返回栈、搜索（支持中文拼音与物理键盘）、名称/修改时间/大小排序、网格/列表视图、新建文件夹与重命名/删除/复制/移动/信息等 CRUD；W2 是固定 id `spatialfiles_preview` 的独立 WindowContainer（920×780dp，Planar + Dynamic），承载图片、PDF、ZIP、文本预览与五态传输列表。应用级 `FileCabinetController` 以 StateFlow 单例统一持有来源、目录、预览与传输状态，控制器不依赖 Android Context，JVM 测试用确定性夹具文件系统、生产环境注入真实 SAF 来源，两套实现经同一 `FileSource` 端口与同一状态机；W2 反复开关只重建内容、不销毁控制器，窗口尺寸与位置记忆到 settings.json。文件链路全部真实接通：启动时注册系统 OpenDocumentTree，选中文件夹后立即 `takePersistableUriPermission(READ|WRITE)`，`SafFileSource`（DocumentFile）实现列目录、重命名、新建、删除与流式复制；tree URI 由 SourceStore 以 sources.json 原子写（tmp+fsync+重命名）加 `.bak` 备份与损坏隔离持久化，应用启动在 IO 协程恢复重建，授权失效时来源顶部出现「需要重新授权」状态条与重授按钮，不影响其他来源；U 盘经 ExternalStorageProvider 卷授权访问并监听插拔。GazeDrop 闭环方面，应用派生授权 Download 树下的约定目录 `Download/GazeDrop` 作为收件箱来源，Manifest 注册 ACTION_VIEW/ACTION_SEND（image/*、application/pdf、application/zip、*/*），singleTask Activity 在冷启动与热启动都解析 content URI、查询显示名与大小后直达 W2；FileProvider authority 为 `io.github.boulea7.spatialfiles.fileprovider`，只暴露 `cache/shared/` 与 `files/spatialfiles/transfers/` 两个子目录，「用其他应用打开」带临时读授权与系统选择器。

预览与传输能力按真实文件类型做深：图片预览支持裸手双手捏合改变间距缩放（0.5–4×，以双手中点为锚、边界阻尼）、单手拖拽平移、双击复位、旋转 90° 与上一张/下一张，手柄用扳机拖拽与摇杆缩放，物理键盘实现 `+/-/0/←/→`，所有变换只作用于图像层，文件名与「大小·格式·宽×高」元信息固定；PDF 经系统 PdfRenderer 逐页渲染、按钮/滑动/PageUp/PageDown 翻页、可缩放平移、离开页面回收位图，渲染失败给中文提示并可转交外部应用；ZIP 用自研纯 Kotlin ZipTreeBuilder 显示真实层级目录树，目录整行可展开、文件行可预览或提取，支持全部解压到 SAF 目标目录，对缺失 UTF-8 标志的中文 ZIP 按 GBK 回退，拒绝 `..` 路径穿越，加密 ZIP 明确提示暂不支持；视频/音频不在应用内解码，经 FileProvider 生成临时授权 content:// 转交系统播放器。复制与移动由 TransferQueue 驱动排队、进行、完成、失败、取消五态队列，IO 协程真实字节复制并回报进度，同名策略提供自动重命名、覆盖二次确认与跳过，失败分类给因。

交互与无障碍遵循空间应用红线：系统 InteractionKit 把注视映射为面板 hover 高亮，全部自定义可点元素链式调用 `spatialHoverEffect()` 且 hover 零触觉、零音效、不触发动作；裸手捏合即点击确认，长按约 350ms（带进度环）打开上下文菜单或拖拽；手柄射线加扳机等价；物理键盘提供 Tab 焦点、IME 中文输入、F2 重命名、Delete 后 Enter 确认、Ctrl+F 搜索、Esc 与 Android 13+ OnBackInvokedCallback 的返回优先级链（对话框→上下文菜单→W2 关闭→W1 子路由→目录返回栈→根页退出）。所有可点区域 ≥60dp、相邻控件 ≥16dp，提供标准/大/特大三档字号、降低透明度（所有玻璃表面转为近不透明实白）、减弱动效（加载指示改静态图标）、触觉与 CC0 提示音开关；200+ 中英文案键有反射完整性测试。质量验证包括 222 个 Gradle JVM/Robolectric 测试全部通过（22 项控制器状态机、11 项传输队列与历史淘汰、4 项 45 模拟分钟固定种子浸泡/持久化/作用域释放/并发闸门、30 项 Roborazzi 截图断言 PNG 存在与精确 IHDR 尺寸等），Python 物料与校验工具 106 个 unittest 通过，海报/图标/详情由参数化 Pillow 管线合成并通过 WCAG 对比度与 CJK 断行回归。

产品体验与隐私是它的差异化：白色液态玻璃视觉（冷白高不透明表面、同心圆角 32/22/16dp、冷蓝反光边、令牌化颜色字号间距），默认中文、StateFlow 即时切换英文不重建 Activity；首启引导用一张卡说明「只访问你选择的文件夹、不申请所有文件访问、可撤销」；W1 来源导航显示状态点与真实文件计数，评审可以在 W1 浏览目录的同时在 W2 查看图片/PDF 或观察传输进度。v1.0 合并清单不声明 INTERNET 等任何网络权限，无账号、无云同步、无统计、无崩溃上报、无广告、`allowBackup=false`，中英双语隐私政策见 `docs/PRIVACY.md` 与应用内设置；第三方依赖与素材许可台账（THIRD_PARTY_NOTICES.md、ASSET_CREDITS.md）齐全，PICO Spatial SDK 作为平台 Maven 依赖不复制再分发。

应用价值上，SpatialFiles 是空间生产力工具从架构、数据链路到隐私的完整工程实践：在头显里管理下载文件夹与 U 盘、一键承接 GazeDrop 从电脑投来的图片/PDF/ZIP、不跳出应用即可预览、复制移动有五态进度，且飞行模式下完整可用。它也是「克隆即可复现」的开源样本——评审拿到仓库就能构建、跑 222 个测试、用同一套渲染与物料管线复现商店素材。作品以 Boulea7 团队名义独立开发，Apache-2.0 开源，无版号，按「无版号」填报；SMB/NAS 连接因离线构建缓存无 smbj 按回退闸门顺延 v1.1，v1.0 不声明网络权限、商店物料不宣传该能力，边界如实。

---

## 三、参选素材清单（副本位于 `assets/`，已用指定 venv 的 Pillow 检查尺寸/大小并逐张 Read 目视核验）

| 上传顺序建议 | 素材文件 | 规格（实测） | 内容与核验结论 |
| --- | --- | --- | --- |
| 1（主视觉/横版海报） | `assets/spatialfiles-1-poster.jpg` | 2560×1440 JPG，约 313 KB | 官方宽幅海报「空间文件柜 SpatialFiles」：蓝色三抽屉柜品牌标、能力要点（本机/U盘文件管理、GazeDrop 收件箱一键打开 ZIP/PDF/图片、不申请网络权限只访问授权文件夹、中英双语）、W1 主窗真实渲染与「真实 Compose 渲染」按钮、页脚 github.com/Boulea7/spatialfiles-xr；干净无第三方 IP、无黑边、无房间画面 |
| 2 | `assets/spatialfiles-2-detail-dualwindow.jpg` | 2560×1440 JPG，约 227 KB | 详情图 1「文件柜主窗 + 独立预览窗 · 传输状态实时可见」：W2 预览与传输队列（共享文档.pdf 下载进行、工具包.zip 已完成等五态）合成卡，带「真实界面·JVM 渲染」角标 |
| 3（icon） | `assets/spatialfiles-3-icon.jpg` | 1024×1024 JPG，约 61 KB | 原创蓝色圆角三抽屉柜图标（`store/icon-1024.jpg`），满足 icon ≥500×500；与 R1001 三层空间图标同源 |

其余可用素材（未复制进本包）：`store/detail-2.jpg`（PDF 预览）、`detail-3.jpg`（ZIP 浏览解压）、`detail-4.jpg`（GazeDrop 收件箱）、`store/screens/real-cabinet-zh.png`（2240×1360 W1 主窗）、`real-preview-pdf-zh.png`、`real-preview-image-zh.png`、`real-preview-zip-zh.png`、`real-transfers-zh.png`、`real-first-run-zh.png` 等 30 张真实界面帧。

---

## 四、备料备注（不粘贴，供申报人本人提交前确认）

1. 表单需本人登录腾讯文档后填写；本包未提交。截止 2026-12-06。
2. 仓库当前无演示视频，第 06 题填「无」；旧稿建议补录真机实录（前 15 秒展示 W1+W2 双窗，随后覆盖 SAF 授权、U 盘、图片缩放、PDF/ZIP、五态传输、GazeDrop 分享直达、中英切换与无障碍设置），录好公开后可替换。
3. 真机 Spatial 宿主窗口交互、30 分钟 crash-free soak 报告尚未入库（仓库有 45 模拟分钟浸泡测试与 `docs/SOAK_CHECKLIST.md` 协议），简介未声称已完成真机 soak；商店帧为 JVM/Robolectric 渲染的生产 Compose。
4. 本稿与 `../spatialfiles-xr.md`（PICO Space Program 版完整申报稿）事实口径一致；提交金陀螺时以本文件第二节为粘贴正文。
5. 联系人两项留空由本人填写；COI/雇主政策与提交授权由本人确认。
