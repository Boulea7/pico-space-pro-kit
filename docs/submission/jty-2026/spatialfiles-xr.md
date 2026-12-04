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
| 04 | 参评作品名称*（50字内） | `SpatialFiles 空间文件柜：PICO Space Pro 双窗空间文件管理` |
| 05 | 参评作品版号 | ☑ 无版号（工具/应用类，无游戏版号） |
| 06 | 宣传视频链接（选填） | `无`（仓库当前无视频文件、`vibelab.yaml` videos 为空；旧稿已建议补录 1–3 分钟真机实录，本包不虚构链接） |
| 07 | 参评企业/产品简介*（2000字内） | 见第二节正文 |
| 08 | 参选作品素材* | 3 张合规副本，见第三节 |
| 09 | 参评联系人姓名* | （留空，本人填写） |
| 10 | 联系方式（微信/电话/邮箱）* | （留空，本人填写） |

---

## 二、可直接粘贴的简介正文

SpatialFiles（空间文件柜）是面向 PICO Space Pro / PICO OS 6 的原生空间文件管理应用，用 Kotlin 加 PICO Spatial SDK 6.3.4 Spatial Compose 构建，包名 io.github.boulea7.spatialfiles，版本 1.0.0，默认中文、可切 English，Apache-2.0 开源，仓库 https://github.com/Boulea7/spatialfiles-xr 。它不把手机文件管理器拉伸成 2D 面板，而用 W1 主窗加 W2 独立预览/传输窗同屏的双窗结构，打通系统授权文件夹、U 盘与 GazeDrop 投件三条真实本地文件链路。

技术创新：一是原生空间双窗架构——W1 为 MainPlanarWindow（1120×680dp）进程导航根，负责来源导航、目录树、搜索排序、网格列表与增删改查；W2 为固定 id spatialfiles_preview 的独立窗（920×780dp，Planar+Dynamic），承载图片、PDF、ZIP、文本预览与五态传输；应用级 FileCabinetController 以 StateFlow 单例持有状态，控制器不依赖 Android Context，JVM 测试用确定性夹具文件系统、生产环境注入真实 SAF 来源，经同一 FileSource 端口与状态机；W2 反复开关只重建内容不销毁控制器，窗口尺寸位置记忆。二是真实文件链路：SAF OpenDocumentTree 授权后立即 takePersistableUriPermission(READ|WRITE)，tree URI 经 sources.json 原子写加 .bak 备份与损坏隔离持久化、启动恢复，授权失效有重授状态机；U 盘经 ExternalStorageProvider 卷授权与插拔监听；GazeDrop 约定目录 Download/GazeDrop 派生自授权 Download 树，Manifest 注册 ACTION_VIEW/SEND（图片、PDF、ZIP、文本），singleTask 冷热启动解析 content URI 直达 W2；FileProvider 只暴露 cache/shared 与 files/spatialfiles/transfers 两个子目录。三是类型预览与传输：图片支持双手捏合缩放 0.5–4×（双手中点锚、边界阻尼）、拖拽、双击复位、旋转与键盘 +/-/0/方向键；PDF 用系统 PdfRenderer 逐页渲染并回收位图；ZIP 用自研纯 Kotlin 树构建器显示真实层级目录、中文 GBK 回退、拒绝路径穿越、加密包提示；复制移动走排队、进行、完成、失败、取消五态队列与真实字节流，同名策略支持自动重命名、覆盖确认与跳过。四是交互与无障碍：注视映射 hover 高亮，全部可点元素链式 spatialHoverEffect 且 hover 零触觉零音效；捏合确认、长按 350ms 菜单、手柄射线扳机、物理键盘 Tab/IME/F2/Delete/Ctrl+F/Esc 与 OnBackInvokedCallback 返回优先级链等价；热区 ≥60dp、三档字号、降低透明度、减弱动效、触觉提示音开关；200+ 中英键有反射完整性测试。质量上 222 个 JVM/Robolectric 测试全过（含状态机、传输队列、45 模拟分钟浸泡与 30 张截图断言），Python 物料工具 106 个 unittest，海报管线通过 WCAG 对比度与 CJK 断行回归。

产品体验：白色液态玻璃视觉（令牌化颜色、圆角与反光边），中文即时切英文不重建 Activity；首启引导说明只访问所选文件夹、不申请所有文件访问、可撤销；来源导航显示状态点与真实文件计数，W1 浏览目录时 W2 可同屏预览或观察传输进度；删除二次确认并明示永久删除。v1.0 不声明 INTERNET 等任何网络权限，无账号、云同步、统计、崩溃上报与广告，allowBackup=false，中英隐私政策随仓与应用内可读，依赖与素材许可台账齐全。

应用价值：它把空间文件管理做成覆盖架构、数据链路与隐私的完整实践——在头显里管理下载文件夹与 U 盘、承接 GazeDrop 投来的图片/PDF/ZIP、不跳出应用即可预览、复制移动有五态反馈，飞行模式完整可用；克隆仓库即可构建、跑 222 个测试、复现物料管线，是隐私优先的空间生产力开源样本。作品以 Boulea7 团队独立开发，Apache-2.0 开源，无版号，按「无版号」填报；SMB/NAS 顺延 v1.1 且 v1.0 不宣传，边界如实。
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
