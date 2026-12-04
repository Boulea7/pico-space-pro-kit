# SpatialFiles（空间文件柜）首次使用与文案评审 · uiux_r3

- 评审日期：2026-12-04
- 评审对象：`/Users/ln/Developer/Personal/spatialfiles-xr`（公开仓库 <https://github.com/Boulea7/spatialfiles-xr>，包名 `io.github.boulea7.spatialfiles`，versionName `1.0.0`；Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose）
- 任务范围：首次使用全链路——授权文件夹步骤、首启引导、空状态/错误态、权限与隐私提示文案、SMB 未支持的诚实提示、中英文案自然度；产出总体评分（满分 10）、最多 20 条问题、重写后的引导文案（中英）。
- 证据来源（本机文件 + 公开网页，未访问任何私有服务）：`README.md`、`docs/SPEC.md`（F1 首启闭环、§4.2 SMB 回退闸门与 2026-12-04 执行记录、§9 i18n）、`docs/PRIVACY.md`（中英双语）、`vibelab.yaml`、`store/README.md`；`app/src/main/kotlin/io/github/boulea7/spatialfiles/i18n/FilesCopy.kt`（838 行全量双语键表，下称 `FilesCopy.kt`）、`core/i18n/CoreCopy.kt`、`ui/CabinetScreen.kt`（`FirstRunGuide`/`SourceRail`/`SourceBanners`/`FileContent`/Toast）、`ui/FilesKit.kt`（`FilesStateView`）、`ui/SettingsScreen.kt`（隐私弹窗）、`ui/SmbScreen.kt`、`platform/LaunchActivity.kt`、`platform/SpatialApplication.kt`、`platform/saf/SafFileSource.kt`、`state/FileCabinetController.kt`、`state/SourceTitles.kt`、`state/CabinetFixtures.kt`、`app/src/main/AndroidManifest.xml` 及构建产物 `app/build/intermediates/merged_manifest/{debug,release}/.../AndroidManifest.xml`；测试 `app/src/test/kotlin/.../screenshot/StoreScreenScreenshotTest.kt`、`screenshot/StoreScreenFixtures.kt`、`i18n/FilesI18nCompletenessTest.kt`；逐张查看截图 `store/screens/real-first-run-zh.png`、`real-empty-zh.png`、`real-error-zh.png`、`real-gazedrop-inbox-zh.png`、`real-cabinet-en.png`、`real-settings-zh.png`；公开网页核实仓库与配套应用仓库（URL 见问题 6、14）。
- 证据边界：只读评审，未运行 app、未使用 adb、未做真机/头显验证（任务约束）。截图为 Roborazzi + Robolectric 在 JVM 渲染的生产 Compose（`store/README.md` 物料说明；`README.md:21`），不含系统 SAF 选择器；系统选择器在 PICO OS 6 上的实际落点与确认按钮文案、VR 内 toast 可读性、特大字号/英文下引导列换行均为源码与几何推算，标「待核」。
- 同批已有视觉专题评审 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/reviews/uiux_r3/spatialfiles-xr-glass.md`（11/15），裁切/残影/玻璃质感等视觉问题不重复，本报告聚焦首用流程与文案。

## 总体评分：7.5 / 10

一句话结论：**这是一套文案纪律和隐私诚实度明显高于平均水平的首启设计——单屏引导把「只访问你授权的文件夹、不申请所有文件访问、可撤销」讲得清楚且与 Manifest、隐私政策、构建产物完全一致，SAF 持久授权接线扎实，空/错状态大多有动作闭环；但首启屏的第二条出路「打开 GazeDrop 收件箱」在全新安装的生产状态下是一条代码可证的死路（无授权树 → SecurityException → 错误页 + 误诊横幅，且引导永久不再出现），而唯一的首启截图用的是带 20/5/8 个文件的夹具富状态；SMB 顺延在仓库与商店物料里交代得极其诚实，应用内却静默消失、只藏在三级深的隐私弹窗里，还残留已下线的引导键和 SPEC 旧「三条出路」。修掉 P1 三项、补齐英文首启截图与文案回归，预计可达 8.5/10。**

| 评审维度（权重） | 得分 | 核心判断 |
| --- | ---: | --- |
| 授权文件夹步骤与权限说明（35%） | 7.0/10 | SAF 接线正确（`takePersistableUriPermission` 读写持久授权、根文档名解析、按卷 id 分类去重、取消不崩溃，`LaunchActivity.kt:40-56,105-110`；`FileCabinetController.kt:284-332`）；引导隐私承诺与合并 Manifest 实测一致（debug/release 合并清单仅含 androidx 自动生成的 `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`，无 INTERNET/存储权限）。扣分：次路径 GazeDrop 首启必败（问题 1）、系统选择器步骤无预期管理且未预定位下载（问题 3）、取消反馈弱（问题 16） |
| 空状态与错误态（25%） | 8.5/10 | 空文件夹（带「新建文件夹」CTA）、搜索无结果（带「清除搜索」）、GazeDrop 空收件箱、加载错误四态均为「图标 + 标题 + 解释 + 动作」结构，文案不恐吓、可执行（`CabinetScreen.kt:653-720`；截图 `real-empty-zh.png`/`real-error-zh.png`）；删除「不进入回收站、无法恢复」、外部打开「不内置视频/音频解码」均为诚实限制文案。扣分：错误页承诺「重新授权」却只有重试钮（问题 4）、GazeDrop 空态无动作无解释（问题 6） |
| SMB 未支持的诚实提示（15%） | 7.0/10 | 外部诚实度是本批作品范本：`README.md:15`、`docs/SPEC.md:67-74` 执行记录、`docs/PRIVACY.md:50-59`、`vibelab.yaml` 描述末条、`store/README.md:11-24` 一致声明 SMB 顺延 v1.1、v1.0 不声明 INTERNET、SMB 截图不进商店物料（该文档称 `real-smb-*.png` 为 6 张；2026-12-04 本机核对磁盘与截图测试均为 5 张，源文档计数疑似过期，见第四节证据链）；扣分在应用内无任何「NAS 即将支持」提示、隐私说明入口深、死键与 SPEC 矛盾（问题 7、8、9） |
| 中英文案自然度与双语工程（25%） | 8.5/10 | 200+ 键中英字段一一对应，反射完整性测试保证键齐全、非空、`{0}` 占位符集合一致，另有关键短语锁定测试（`FilesI18nCompletenessTest.kt:31-70`）；中文短句口语化、无 AI 腔，英文整体是自然产品英语，语言切换即时不重建。扣分：tagline 术语堆叠与直译（问题 12）、个别工程腔（问题 17）、英文 SMB 裸反引号（问题 9）、路径命名不一致（问题 10） |
| **合计（满分 10）** | **7.5** | **文案与状态体系是强项，首用主路径（授权下载 → 浏览）短而稳；失分集中在一条被截图掩盖的次路径缺陷、首启证据与真实生产状态的落差，以及范围回退后的应用内提示收尾** |

## 一、首次使用步骤还原（代码 + 截图证据）

主窗 W1 固定 1120×680dp（`Main.kt:46-50` 注释；`AndroidManifest.xml` MainPlanarWindow meta）；默认简体中文（`FilesCopy.kt:294` ZH_CN 为默认表；`CoreCopy.kt:104` `DEFAULT_LOCALE_CODE="zh-CN"`）。

| 步 | 用户经历（最短主路径） | 界面/代码事实 | 来源 |
| --- | --- | --- | --- |
| 0 | 从 PICO 启动器打开「空间文件柜」 | `SpatialApplication.onCreate` 注入 SAF 工厂与 JSON 持久化，IO 协程加载 `settings.json`/`sources.json` 后 `hydrateProductionSources`；UI 经 `launch(::mainApp)` 立即构建，控制器单例 `FileCabinetController.shared` 的 `sources` 默认是确定性夹具宇宙 | `SpatialApplication.kt:31-61`；`FileCabinetController.kt:164-168`；`Main.kt:52-60` |
| 1 | 看到首启引导：左侧「文件来源」栏 + 右侧居中授权卡 | `activeSourceId=null` 时右栏渲染 `FirstRunGuide`：104dp 柜形图标砖、标题「授权访问头显里的文件」、正文（只访问授权文件夹/不申请所有文件访问/可撤销）、蓝色主钮「选择文件夹」（带文件夹图标，minWidth 280dp）、浅色次钮「打开 GazeDrop 收件箱」（带收件箱图标）、底部灰色 hint；右上有「EN」语言钮与设置齿轮 | 截图 `store/screens/real-first-run-zh.png`；`CabinetScreen.kt:122-141,372-429`；`FilesCopy.kt:338-346` |
| 2 | 点「选择文件夹」 | 先 `actions.commit()` 触发刻意提交触觉，再 `context.findLaunchActivity()?.launchSourceTreePicker()`；Activity 注册 `ActivityResultContracts.OpenDocumentTree()`，以 `launcher.launch(null)` 拉起**系统**目录选择器（不传初始 URI） | `CabinetScreen.kt:125-134`；`LaunchActivity.kt:40-56,86-99,105-110` |
| 3 | 在系统选择器选中「下载」（或任意文件夹/U 盘卷）并确认 | 回调拿到 tree URI：立即 `takePersistableUriPermission(READ|WRITE)`；在选择器回调内同步查询根文档显示名（`SafFileSource.queryTreeDisplayName` 为 ContentResolver 查询，非后台线程）；`onSafTreeResult` 按 document id 分类——规范 `primary:Download` 归 LocalTree 并显示「下载/Downloads」，`XXXX-YYYY:` 卷归 UsbVolume；同 id/同规范 Download 去重；授权 Download 时派生 `Download/GazeDrop` 子目录的 GazeDrop 源；激活新源、`loadCurrent()`、原子写 `sources.json`、settings 记 `lastSourceId/onboardingCompleted`、弹 3.2s toast「文件夹已授权，正在加载文件」 | `LaunchActivity.kt:43-56`、`SafFileSource.kt:179-191`（根文档显示名查询 `queryTreeDisplayName`）；`FileCabinetController.kt:284-332`；`SourceTitles.kt:62-88`；`FilesCopy.kt:345` |
| 4 | 进入文件柜浏览 | 面包屑根名随 locale；搜索/排序/视图/刷新/新建文件夹工具条；文件夹为空时显示「这个文件夹是空的」+ 说明 + 主 CTA「新建文件夹」 | 截图 `real-empty-zh.png`、`real-cabinet-zh.png`；`CabinetScreen.kt:436-448,694-719` |
| 5 | 在系统选择器点取消 | 回调 uri=null → `onSafTreeResult(null)` → toast「已取消选择；可重新选择文件夹，或先打开 GazeDrop 收件箱」；引导屏保留，可再次点主钮 | `FileCabinetController.kt:285-287`；`CabinetScreen.kt:904-918`；`FilesCopy.kt:346` |
| 6 | （次路径）点「打开 GazeDrop 收件箱」 | `selectSource(GazeDrop)` 立即把 `onboardingCompleted=true`、`lastSourceId=GazeDrop` 写入设置；但全新安装 `sources.json` 为空时 `hydrateProductionSources(emptyList())` 给 GazeDrop 挂的是 `treeUri=null` 的适配器，`children()` 直接抛 `SecurityException` → 错误页「无法读取这个文件夹」+ 仅「重试」；可用性置 AUTHORIZATION_REQUIRED → 顶部琥珀横幅「文件夹授权已失效或被系统撤销…」+「重新选择文件夹」 | `FileCabinetController.kt:220-231,256-271,371-391`；`SafFileSource.kt:54-56,168-174`；`CabinetScreen.kt:607-636,657-668`。详见问题 1 |
| 7 | （重启后） | settings 已持久化 `lastSourceId=GazeDrop`；启动恢复 `restoreLastSource()` 再次选中无树 GazeDrop → 同样失败；`activeSourceId` 非空，首启引导不再出现；用户只能靠横幅「重新选择文件夹」走回主路径 | `FileCabinetController.kt:234-237`；`SpatialApplication.kt:52-58` |
| 8 | （免授权路径，首启屏未提及） | 其他应用/系统分享经 `ACTION_VIEW`/`ACTION_SEND` 把单个 content 文件交给本应用时，`LaunchActivity` 解析显示名/大小后直达 W2 预览，仅获该 URI 临时读授权，不需要文件夹树授权 | `LaunchActivity.kt:113-146`；`docs/PRIVACY.md:23,82` |

**步数结论**：主路径（点「选择文件夹」→ 系统选择器选「下载」→ 确认）共 **2 个应用内动作 + 1 次系统选择器确认**即进入可浏览文件柜，无登录、无运行时权限弹窗、无强制多屏引导，路径短是最大优点；但第 6–7 步的次路径在真实全新安装上是断的，且首启屏文案把它推荐为「没有准备好授权」时的替代出路。

## 二、授权文件夹流程与权限提示文案评估

做得好的地方（均有证据）：

1. **权限叙事与技术事实完全一致，且是「最小授权」话术的正面样板**。引导正文「SpatialFiles 只能访问你授权的文件夹，不申请『所有文件访问』权限；授权可随时在系统设置中撤销」（`FilesCopy.kt:339-340`）对应：不使用 `MANAGE_EXTERNAL_STORAGE`、不申请传统存储权限（`docs/PRIVACY.md:20-21`）；源 Manifest 无任何 `<uses-permission>`（`app/src/main/AndroidManifest.xml:1-32`），debug/release 合并清单实测仅剩 androidx 自动生成的 `io.github.boulea7.spatialfiles.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`（`app/build/intermediates/merged_manifest/debug/processDebugMainManifest/AndroidManifest.xml`、`.../release/processReleaseMainManifest/AndroidManifest.xml`，2026-12-04 本机读取）；撤销路径在隐私政策写明「设置 → 应用 → 空间文件柜 → 权限」或应用内「重新选择文件夹」（`docs/PRIVACY.md:20,63`）。`FilesI18nCompletenessTest.kt:53` 还把 `guideBody.contains("所有文件访问")` 锁为验收短语。
2. **授权工程闭环扎实**：选中即 `takePersistableUriPermission(READ|WRITE)`（`LaunchActivity.kt:45-51`），重启后 `SourceStore` 的 `sources.json` 恢复并重建适配器（`SpatialApplication.kt:55-57`；`FileCabinetController.kt:244-272`）；规范 Download 树 URI 编码差异（`primary:Download` vs `primary%3ADownload`）与重复授权做了去重（`FileCabinetController.kt:277-312`；`SourceTitles.kt:71-78`）；选择器拉起失败（`launch` 抛异常）与取消都回调 null 且不崩溃（`LaunchActivity.kt:93-98`）。
3. **不弹任何应用自造的权限恐吓框**：权限获取完全交给系统 SAF 选择器，应用内只有说明性引导卡，符合 SPEC F1「不弹权限恐吓框」（`docs/SPEC.md:86`）。
4. **语言切换在首启屏即可见且即时**：右上 globe + 目标语言短标（中文界面显示「EN」、英文界面显示「中」，`FilesCopy.kt:298,561`；截图 `real-first-run-zh.png`、`real-cabinet-en.png`），切换走 StateFlow 不重建 Activity（`FilesCopy.kt:9-13` 注释；`FileCabinetController.toggleLocale`），并有测试锁定按钮文案（`FilesI18nCompletenessTest.kt:50-51`）。

流程与文案的缺口（详见问题 1–3、12、16）：

- 引导只讲「为什么授权、边界是什么」，**没讲「接下来会发生什么」**：用户点「选择文件夹」后离开应用进入系统选择器，需要在系统 UI 里选目录并确认（Android SAF 通常还有「允许访问」类确认）；文案没有这一步预期，也没有说明授权包含写能力（新建/重命名/删除/整理，`README.md:13` 的 v1.0 主功能）与 U 盘同样走该选择器。代码侧 `launch(null)` 未传初始 URI，与 SPEC「默认引导定位『下载』」（`docs/SPEC.md:44,82-83`）不一致；真机选择器默认落点待核。
- 取消后的反馈是 3.2 秒自动消失的底部 toast（`CabinetScreen.kt:906-917`），文案还推荐了那条在未授权时走不通的 GazeDrop 路径；引导屏本身没有持久的「已取消」内联状态。
- 首启屏左栏在截图里是三个「已就绪 · N 个文件」的夹具来源，与真实首启左栏（生产 hydrate 空记录后仅 GazeDrop 一行、无计数）不同；且控制器默认状态就是夹具、生产 hydrate 在 IO 协程异步完成（`FileCabinetController.kt:164`；`SpatialApplication.kt:52-60`），冷启动存在短暂渲染假来源的窗口（实际时长待核）。

## 三、空状态与错误态评估

整体是本应用文案的强项，与同批作品相比处于上游：

- **空文件夹**：`emptyFolderTitle`「这个文件夹是空的」+ `emptyFolderBody`「可以新建文件夹，或通过复制 / 移动把文件整理到这里。」+ 蓝色主 CTA「新建文件夹」（`FilesCopy.kt:377-378`；`CabinetScreen.kt:711-718`；截图 `real-empty-zh.png`），标题、原因、动作三要素齐全。
- **搜索无结果**：`searchNoMatchPattern`「没有找到匹配「{0}」的文件」+ `searchNoMatchHint`「试试更短的关键词，或清除搜索查看全部文件」+「清除搜索」按钮（`FilesCopy.kt:350-351`；`CabinetScreen.kt:698-705`），占位符与按钮联动正确。
- **加载错误**：`errorLoadTitle`「无法读取这个文件夹」+ `errorLoadBody` 列出「存储提供方暂时不可用、授权已失效或目录被移动」三类原因 +「重试」主钮（`FilesCopy.kt:383-384`；截图 `real-error-zh.png`）；SecurityException 另有琥珀横幅 `bannerAuthRequired` +「重新选择文件夹」动作（`CabinetScreen.kt:612-620`），注释明确错误页是唯一完整错误呈现、避免横幅叠加（`CabinetScreen.kt:634-635`）。
- **破坏性与能力边界文案诚实**：删除确认「将从设备上永久删除「{0}」，不进入回收站，且无法恢复。」/ `"…will be permanently deleted… It will not go to Trash and cannot be restored."`（`FilesCopy.kt:393,657`）；外部打开「「{0}」将交给系统或专用播放器打开；SpatialFiles 不内置视频 / 音频解码。」（`FilesCopy.kt:547,814`）；PDF 损坏「文件可能已损坏或加密；可以改用其他应用打开」（`FilesCopy.kt:535,802`；`:801` 为英文标题行）；加密 ZIP「暂不支持预览，请在电脑上解密后再打开」（`CoreCopy.kt:173,251`）。
- **W2 空态**：「选择一个文件开始预览」+「在主窗口点按图片、PDF、ZIP 或文本文件，内容会在这个独立窗口中打开并实时同步」（`FilesCopy.kt:524-525,791-792`）；传输空态有明确指引（但「下载」措辞见问题 17）。

不足：① 错误正文承诺「重新授权」，但错误页 `FilesStateView` 只接了 `primary=重试`，组件本身支持 `secondaryLabel/onSecondary`（`FilesKit.kt:543-544,582-588`）却未使用；通用异常分支不切换 AUTHORIZATION_REQUIRED、不显示横幅（`FileCabinetController.kt:387-390`），该情形下用户在错误页找不到「重新选择文件夹」（问题 4）。② GazeDrop 空态分支没有任何按钮（`CabinetScreen.kt:706-710`），且文案假设用户知道 GazeDrop 是什么（问题 6）。③ 授权失效横幅文案在「从未授权」的首启 GazeDrop 场景下属于误诊（问题 5）。

## 四、SMB 未支持的诚实提示评估

结论：**对外（商店/仓库/隐私文档）的诚实披露是满分级，对内（应用首启与导航）的提示收尾没做完。**

对外证据链（一致、可核实）：

- `README.md:15` 明确「SMB 按 SPEC §4.2 回退闸门顺延 v1.1：离线构建缓存无 smbj，v1.0 不声明 INTERNET（合并清单已核验），生产导航移除 SMB 入口与默认 NAS 来源；SMB 表单、校验、全角拦截、诊断建议、已保存服务器、ServerStore/CredentialCipher 与相关测试/截图作为 v1.1 基础保留」。
- `docs/SPEC.md:59-74` 保留原 SMB 方案与权限理由，并附 2026-12-04 执行记录：回退闸门已触发，「生产导航移除 SMB 入口（首启引导与 SourceRail 的『添加服务器』行、默认 SMB 来源运行时）」（`SPEC.md:69`）。
- `docs/PRIVACY.md:50-59`（中）/ `:109-118`（英）专节说明 v1.0 无网络权限、v1.1 将声明 INTERNET、smbj 仅连用户自填局域网主机、Keystore 加密凭据、无遥测。
- `vibelab.yaml` 商店描述最后一条主动写明「SMB / NAS 连接……按 docs/SPEC.md §4.2 顺延至 v1.1；当前版本保留完整表单、校验、分步状态、中文诊断建议与已保存服务器界面」；版本说明同样记录「本版本不申请网络权限；SMB / NAS 真实连接顺延 v1.1」。
- `store/README.md:11-24` 声明 `real-smb-*.png` 仅作 v1.1 预留回归、不用于 v1.0 商店页，海报/详情无 SMB chip 或网络权限宣传；计数核对：该文档第 17 行与第 153-155 行称「6 张 / six files」，但 2026-12-04 本机核对 `store/screens/`（git 跟踪）与 `StoreScreenScreenshotTest.kt:191-245` 的 `fileName` 均只有 5 帧（`real-smb-form-zh`、`real-smb-form-opaque-zh`、`real-smb-fullwidth-zh`、`real-smb-advice-zh`、`real-smb-saved-zh`），源文档「6 张」与其自身物料表（`store/README.md:142-145` 列 4 行覆盖 5 文件）不一致，应为过期计数；`tools/make_poster.py:1024-1031` 的海报 hero 候选顺序为 cabinet-zh → cabinet-en → first-run → smb-form，实际存在 `real-cabinet-zh.png` 时不会选用 SMB 帧；4 张详情图映射（`store/README.md:188-193`）不含 SMB。
- 构建产物佐证无网络权限：debug/release 合并 Manifest 均无 `INTERNET`（本机 `app/build/intermediates/merged_manifest/...` 实测）。

应用内的缺口：

1. **v1.0 生产界面没有任何 SMB/NAS 入口或「即将支持」提示**。`SourceRail` 只遍历 `controller.sources`，而生产 `hydrateProductionSources` 只重建持久化 SAF 源 + GazeDrop（`FileCabinetController.kt:244-272`）；「添加 SMB 服务器」行已按注释移除（`CabinetScreen.kt:228-229`）；首启 `FirstRunGuide` 只渲染两个按钮（`CabinetScreen.kt:406-420`）。全 `app/src/main` 检索，`openSmbFormForAdd()`（`FileCabinetController.kt:863-866`）**没有任何 UI 调用方**——SMB 表单路由在发布包内不可达（仅截图预览辅助函数 `showSmbAdvicePreview/showSmbSuccessPreview` 直接置路由，`FileCabinetController.kt:422-438`，供测试渲染）。
2. **唯一面向用户的 SMB 说明在「设置 → 关于 → 隐私说明 → 弹窗」第三层**：`privacyDialogBody` 中一句「SMB 网络连接计划在 v1.1 提供，届时会在本说明与 docs/PRIVACY.md 写明权限理由与凭据保护方式」（`FilesCopy.kt:510-511` 中 / `:777-778` 英）。对冲着 SMB/NAS 而来的目标用户（`docs/SPEC.md:18` 把「中文 NAS 用户评论差评簇」列为首要画像），首屏找不到 NAS 入口时没有任何就近解释。
3. **回退清理不彻底，留下自相矛盾的文案与规格**：双语键表仍保留 `guideAddSmb`「添加 SMB 服务器 / Add SMB server」（`FilesCopy.kt:343,607`）但无任何渲染引用；`navAddServer`、`navSmb`、`navLocalSub`、`navGazeDropSub`、`navUsbSub` 同样在 main 代码中零引用（grep 仅命中键表自身）；`docs/SPEC.md:86` 的 F1 第 5 步仍写「W1 空态给出三条出路（重新选择、打开 GazeDrop 收件箱、添加 SMB）」，与 §4.2 执行记录和实际两按钮引导冲突。键表有反射完整性测试保证「键存在、两语对齐」，但没有「死键」门禁。
4. **商店描述那句「当前版本保留完整表单……界面」可能让审核员/用户以为 SMB 界面可达**；代码确实保留且测试齐全，但产品导航无入口，建议措辞改为「代码保留 v1.1 基础，v1.0 界面不提供 SMB 入口」。

## 五、中英文案自然度评估

总体：中文成熟、克制、口语化，几乎没有「赋能/闭环/打造」类 AI 腔，按钮多为动宾结构且与动作一致（「选择文件夹」「新建文件夹」「永久删除」「重新选择文件夹」）；英文是自然的产品英语（"Choose folder"、"This folder is empty"、"Delete permanently"、"Could not read this folder"），两语键位与占位符顺序严格同构。以下为可低成本替换的具体不自然/不一致点（重写成稿见第七节）：

| 位置（`FilesCopy.kt` 行号，除注明） | 现文案（中 / 英） | 问题 | 建议方向 |
| --- | --- | --- | --- |
| `brandTagline` `:297` / `:560` | 「原生空间文件管理 · SAF / USB / GazeDrop / 预览」/ "Native spatial file cabinet · SAF / USB / GazeDrop / preview" | 首屏品牌副标直给系统缩写 SAF，普通用户不懂；英文 "Native spatial file cabinet" 像直译，末尾 preview 小写与大写缩写并列不协调（截图 `real-first-run-zh.png`、`real-cabinet-en.png` 可见） | 改用户收益句：「在头显里管理你的文件 · 授权文件夹 / U 盘 / GazeDrop」/ "Your files in the headset — authorized folders, USB drives and GazeDrop"；SAF 术语留给引导正文与隐私弹窗 |
| `guideHint` `:344` / `:608` | 「没有准备好授权？可以先打开 GazeDrop 收件箱，查看投到 Downloads/GazeDrop 的文件。」/ "Not ready to authorize? Open the GazeDrop inbox first to see files sent to Downloads/GazeDrop." | 承诺的路径在未授权时不可用（问题 1）；「没有准备好授权」语气略怪；路径名与文档不一致（问题 10） | 改为说明依赖关系：「GazeDrop 文件保存在『下载 / GazeDrop』；授权『下载』后，收件箱会自动出现在左侧。」 |
| `emptyGazeBody` `:380` / `:644` | 「用 GazeDrop 把文件投到 Downloads/GazeDrop，回到这里即可打开预览。」/ "Send files to Downloads/GazeDrop with GazeDrop; they appear here ready to preview." | 未解释 GazeDrop 是独立配套应用；无动作按钮；路径单复数与 `PRIVACY.md` 的 `Download/GazeDrop` 不一致 | 补一句配套关系与系统分享兜底（成稿见第七节） |
| `errorLoadBody` `:384` / `:648` | 「存储提供方暂时不可用、授权已失效或目录被移动；请重试或重新授权。」/ "The provider is unavailable, authorization expired or the folder moved. Retry or re-authorize." | 中文三类原因用顿号连写略密；英文并列结构缺连词；「重新授权」在错误页无按钮（问题 4） | 拆成两句并让错误页提供「重新选择文件夹」次钮（第七节成稿） |
| `bannerAuthRequired` `:333` / `:596` | 「文件夹授权已失效或被系统撤销，请重新选择授权文件夹；其他来源不受影响。」 | 对从未授权的首启 GazeDrop 场景是误诊（问题 5） | 中性化：「这个文件夹现在无法访问（授权可能已失效或文件夹被移动）；请重新选择文件夹，其他来源不受影响。」 |
| `smbStep2Body` `:701`；`CoreCopy.kt:221` | 英："Share names look like `share` or `Public`; mind case." / "…for example `share` or `Public`" | 普通 `Text` 不渲染 Markdown，反引号会原样显示（`SmbScreen.kt:128` StepCard 为纯 Text）；中文对应文案无反引号 | 去掉反引号改引号；v1.1 恢复 SMB 入口前修掉并补英文截图（问题 9） |
| `w2TransferEmptyHint` `:523` / `:790` | 「在主窗口复制、移动或下载文件后……」/ "Copy, move or download files in the main window…" | v1.0 本地链路只有复制/移动（SMB 下载顺延 v1.1，`README.md:13,15`），「下载」是 SMB 时代残留，与功能不符（问题 17） | 删去「下载」/ "download" |
| `statusExternalRequestedPattern` `:425` / `:689` | 「已请求系统打开「{0}」」/ "Asked the system to open \"{0}\"" | 「已请求系统」是实现视角，用户看不到「请求」；英文同样生硬 | 「正在用其他应用打开「{0}」…」/ "Opening \"{0}\" in another app…" |
| `navGazeDropSub` `:312` / `:575`（死键） | 「Downloads/GazeDrop」/ "Downloads/GazeDrop" | 该副标题键无 UI 引用；实际路径规范为 `primary:Download` 下 `GazeDrop`（`SourceTitles.kt:77`），文档多写 `Download/GazeDrop` | 统一路径口径（问题 10）；若恢复来源副标题层再渲染 |
| `privacyDialogBody` `:508-513` / `:773-780` | 长段隐私说明，末句「完整中英双版隐私政策见仓库 docs/PRIVACY.md；问题与投诉可通过仓库 Issues 联系。」 | 文案本身准确，但弹窗内无链接/按钮可跳转（`SettingsScreen.kt:169-181` 只有「完成」）；GitHub Pages 隐私站实测 404（问题 14） | 弹窗加「查看完整隐私政策」可点行，URL 用 {{隐私政策网址}}；联系渠道用 {{联系邮箱}} 或保留 Issues |

## 六、问题清单（共 20 条；工作量 S≤0.5 人日 / M 0.5–1.5 人日 / L>1.5 人日）

### P1 · 影响首用确定性，建议提交前修

**问题 1（严重度：高）首启次按钮「打开 GazeDrop 收件箱」在全新安装生产状态下必然进入错误态，且引导永久不再出现**
- 位置：按钮与接线 `ui/CabinetScreen.kt:135-141,414-420`；文案 `i18n/FilesCopy.kt:344,608`（`guideHint`）、`:342,606`（`guideOpenGazeDrop`）；生产首启来源装配 `state/FileCabinetController.kt:244-272`（空 persisted 走 `:265-269` 给 GazeDrop 挂 `treeUri=null` 适配器）；空树访问抛异常 `platform/saf/SafFileSource.kt:55,168-174`；失败状态机 `FileCabinetController.kt:371-391`；选择即写完成态 `FileCabinetController.kt:220-231`；重启恢复 `:234-237` + `platform/SpatialApplication.kt:52-58`。
- 描述：全新安装无 `sources.json` 时，生产来源列表只有一个 GazeDrop 运行时（READY、无计数），其 `SafFileSource.treeUri=null`。用户按引导 hint「没有准备好授权？可以先打开 GazeDrop 收件箱」点次钮 → `selectSource(GazeDrop)` → `children()` 抛 `SecurityException("SAF tree not granted…")` → 右栏显示错误页「无法读取这个文件夹」（主钮仅「重试」，对 null 树永远失败）+ 琥珀横幅「授权已失效或被系统撤销」（带「重新选择文件夹」）。同时 `selectSource` 已把 `onboardingCompleted=true`、`lastSourceId=GazeDrop` 持久化到 `settings.json`；杀进程重进后 `restoreLastSource()` 再次选中同一无树源、重复失败，`activeSourceId` 非空使 `FirstRunGuide` 不再渲染。用户虽可经横幅「重新选择文件夹」恢复，但首启文案承诺的「免授权先看收件箱」不存在；GazeDrop 收件箱在数据模型上就是已授权 Download 树下的 `GazeDrop/` 子目录（`FileCabinetController.kt:314-319`；`docs/PRIVACY.md:23`），未授权 Download 不可能浏览它。JVM 截图用的夹具 GazeDrop 有 5 个文件且适配器可用（`state/CabinetFixtures.kt:74-77`；`app/src/test/.../screenshot/StoreScreenFixtures.kt:69`），所以 `real-first-run-zh.png` 与 `real-gazedrop-inbox-zh.png` 都掩盖了该路径。
- 建议（任选组合）：① 首启未授权时把次按钮改为与主按钮同动作（拉起 `launchSourceTreePicker()`），文案改为「选择 GazeDrop 所在的下载文件夹」或直接去掉次按钮、在 hint 说明「授权『下载』后 GazeDrop 收件箱自动出现」；② `hydrateProductionSources` 在无 primary Download 授权时不加入 null-tree 的 GazeDrop 运行时（授权回调 `onSafTreeResult` 已有添加逻辑，`FileCabinetController.kt:314-319`）；③ `loadCurrent` 捕获到「未授权树」时不写 `lastSourceId/onboardingCompleted`，或失败后把 `activeSourceId` 回退 null 重显引导；④ 错误页加「重新选择文件夹」次钮（问题 4）。补一条控制器/接线测试：空持久化 hydrate → 选 GazeDrop → 断言进入 AUTHORIZATION_REQUIRED 且不持久化 lastSourceId（或断言 UI 回引导）。
- 工作量：S–M（状态机微调 + 测试，约 0.5–1 人日）。

**问题 2（严重度：中高）唯一的首启截图是夹具富状态，与真实首启左栏不一致；异步 hydrate 前存在夹具闪帧窗口**
- 位置：截图 `store/screens/real-first-run-zh.png`（左栏「下载 已就绪·20 个文件 / GazeDrop 收件箱 已就绪·5 个文件 / U 盘 已就绪·8 个文件」）；截图夹具 `app/src/test/kotlin/io/github/boulea7/spatialfiles/screenshot/StoreScreenFixtures.kt:69`（`firstRun() = FileCabinetController()`）；夹具来源与计数 `state/CabinetFixtures.kt:59-86`；控制器默认来源 `FileCabinetController.kt:164`；生产替换在 IO 协程 `SpatialApplication.kt:52-58`。
- 描述：真实全新安装首屏（hydrate 完成后）左栏只有「GazeDrop 收件箱」一行且无文件计数（`SourceRuntime.fileCount=null` 时不渲染计数，`CabinetScreen.kt:323-330`），没有「下载」「U 盘」行，更没有 20/5/8 计数。仓库对「截图使用确定性夹具宇宙」有公开声明（`README.md:17,21`；`store/README.md` 物料说明），且该帧未进入 4 张上架详情图（`store/README.md:188-192` 详情映射；`tools/make_poster.py:1024-1031` 中 first-run 仅为海报 hero 第三回退，实际选用 `real-cabinet-zh.png`），所以不构成上架物料虚假宣传；但 `real-first-run-zh.png` 是 README 屏幕清单中唯一的首启画面（`README.md:28`）、随公开仓分发，评审/用户对照真机首启会看到明显不同的来源栏。此外 UI 在 `onCreate` 即 `launch(::mainApp)`，而夹具→真实来源的替换在 IO 协程，冷启动首帧可能短暂渲染带假计数的三来源（时长取决于 JSON 加载与窗口构建，**待核**）。
- 建议：新增生产首启夹具帧（`hydrateProductionSources(emptyList())` 后保持 `activeSourceId=null`）渲染 `real-first-run-prod-zh.png` 与英文帧，纳入截图测试；现有夹具首启帧可保留为「引导 + 完整来源导航」演示但在 `store/README.md` 映射表注明「夹具演示态，非全新安装」；考虑 hydrate 完成前来源栏显示骨架/不渲染计数，避免假数据闪帧。
- 工作量：S–M（夹具 + 1–2 张截图用例，约 0.5 人日）。

**问题 3（严重度：中高）授权步骤缺少系统选择器内的确认预期，且选择器未预定位「下载」，与 SPEC 口径不符**
- 位置：引导正文 `FilesCopy.kt:339-340`（只说「选择『下载』或你存放文件的文件夹」）；拉起选择器 `LaunchActivity.kt:93-95`（`launcher.launch(null)`）；SPEC 口径 `docs/SPEC.md:44`（「`ACTION_OPEN_DOCUMENT_TREE`（默认引导定位『下载』）」）、`:82-83`（F1 冷启动与引导文案）。
- 描述：用户点「选择文件夹」后离开应用进入系统 SAF 选择器，需要在系统 UI 中浏览、选中目录并确认（不同 Android/PICO 版本的按钮文案为「使用此文件夹」/「允许」等，系统界面不在本仓截图与测试范围内，PICO OS 6 实际表现**待核**）；现有引导没有一句话预告这一步，首次使用 VR 用户可能在系统选择器里犹豫或误选根目录。同时 `OpenDocumentTree` 契约支持传入初始 URI，代码传 null 由系统决定默认位置，并未实现 SPEC 承诺的「默认引导定位下载」；若系统默认落在最近使用或其他位置，与引导「选择『下载』」的指令增加一步寻找成本。
- 建议：引导正文/步骤行补「接下来会打开系统文件夹选择器：选中『下载』（或 U 盘），再点『允许 / 使用此文件夹』」（成稿见第七节）；`launchSourceTreePicker()` 改为 `launchOpenDocumentTree(Uri.parse("content://com.android.externalstorage.documents/tree/" + Uri.encode("primary:Download")))` 并在 `launch` 抛异常时回退 null（现有 try/catch 已覆盖）；加一条接线测试断言传入初始 URI。真机走查时记录 PICO 选择器默认落点与确认文案并回写 SPEC。
- 工作量：S（文案 + 约 10 行代码 + 测试，2–4 小时）。

### P2 · 影响理解效率与一致性

**问题 4（严重度：中）错误页文案承诺「重新授权」，但错误态只有「重试」按钮**
- 位置：文案 `FilesCopy.kt:384,648`；错误视图调用 `CabinetScreen.kt:657-668`（只传 `primaryLabel=copy.retry`）；组件已支持次按钮 `ui/FilesKit.kt:543-544,582-588`；通用异常不置授权状态 `FileCabinetController.kt:387-390`；截图 `store/screens/real-error-zh.png`（画面只有「重试」）。
- 描述：`errorLoadBody` 结尾「请重试或重新授权」给出两个动作，但错误页唯一按钮是重试；重试对授权失效类原因（SecurityException 已走横幅分支）或目录被移动类原因都可能无效。SecurityException 路径顶部横幅确有「重新选择文件夹」（`CabinetScreen.kt:612-620`），但普通 `Exception`（提供方暂时不可用等）不切换 `AUTHORIZATION_REQUIRED`、不显示横幅，用户在错误页内没有任何重授入口。同批视觉评审 `spatialfiles-xr-glass.md` 问题簇也记录了「错误文案承诺重新授权却无该按钮」，本报告从文案-动作一致性确认。
- 建议：错误视图增加 `secondaryLabel=copy.sourceReauthorize`（「重新选择文件夹」），`onSecondary` 复用横幅的 `context.findLaunchActivity()?.launchSourceTreePicker()`；或把正文改为按异常类型分流——授权类才提重新授权并显示次钮，其余只给重试。
- 工作量：S（约 2–3 小时 + 截图重录）。

**问题 5（严重度：中）授权横幅对「从未授权」场景误诊为「授权已失效或被系统撤销」**
- 位置：`FilesCopy.kt:333,596`（`bannerAuthRequired`）；触发条件 `FileCabinetController.kt:382-386`（任何 SecurityException 都置 AUTHORIZATION_REQUIRED）；首启 null-tree GazeDrop 必触发（问题 1）。
- 描述：横幅文案的前提是用户曾经授权；全新安装首次点 GazeDrop 时用户从未授予过任何文件夹，「授权已失效或被系统撤销」会让用户以为自己操作过授权又被系统收回，产生不必要的困惑与对系统/应用的不信任。
- 建议：将横幅改为不预设历史的中性表述（第七节成稿），或在控制器区分 `treeUri==null`（从未授权）与持久授权抛 SecurityException（被撤销）两种状态分别给文案；问题 1 的路径修复后该场景不再从首启进入，但其他「授权后清数据/撤销」场景仍需要现有文案。
- 工作量：S（文案 + 可选状态区分）。

**问题 6（严重度：中）「GazeDrop」在应用内无定义、空态无动作，与独立配套应用的关系未交代**
- 位置：`emptyGazeTitle/Body` `FilesCopy.kt:379-380,643-644`；GazeDrop 空态分支无按钮 `CabinetScreen.kt:706-710`；应用内对 GazeDrop 的全部说明仅 `docs/PRIVACY.md:23,82` 的目录约定与 Intent 描述；公开网页核实存在同一作者的独立配套应用 `Boulea7/gazedrop-xr`（<https://github.com/Boulea7/gazedrop-xr>，README 说明其接收文件自动保存到 `~/Downloads/GazeDrop/`，2026-12-04 访问）。
- 描述：SpatialFiles 的 GazeDrop 收件箱依赖外部 GazeDrop XR 应用把文件落到 `Download/GazeDrop`（或经系统分享直接投递单文件，路径 8）。但首启 hint、收件箱空态、商店海报卖点（`tools/make_poster.py:153,160,220-221`「GazeDrop 一键打开」）都直接使用 GazeDrop 名称，应用内没有任何一处告诉独立用户「GazeDrop 是另一个配套应用、如何获取、不装它也能用系统分享」。空收件箱是新用户授权 Download 后最可能先看到的状态之一，当前文案只说「用 GazeDrop 把文件投到…」，没有可点的下一步。
- 建议：空态正文补配套关系与系统分享兜底（成稿见第七节）；给 GazeDrop 空态加一个次动作「查看投递方式」（展开三行说明或打开仓库说明页，URL 用 {{GazeDrop 说明网址}}，若不希望外链则在应用内加静态帮助卡）；首启引导把 GazeDrop 从「第二条出路」降级为授权后的自动来源说明（与问题 1 修复一致）。
- 工作量：S–M（文案 + 帮助卡/链接，约 0.5 人日）。

**问题 7（严重度：中）SMB 在 v1.0 应用内静默缺席，就近提示缺失，且 SPEC F1 仍写「三条出路」**
- 位置：导航移除 `CabinetScreen.kt:228-229`；路由不可达 `FileCabinetController.kt:863-866`（`openSmbFormForAdd` 无 main 调用方）；唯一应用内说明 `FilesCopy.kt:510-511,777-778`（隐私弹窗）；SPEC 旧文 `docs/SPEC.md:86` vs 执行记录 `docs/SPEC.md:67-74`；商店描述 `vibelab.yaml` description 末条。
- 描述：团队按闸门诚实回退并在所有对外文档中声明，但产品界面没有给寻找 NAS 的用户任何就近预期：来源栏只有本地/GazeDrop/USB 与设置；SMB 目标画像（中文 NAS 用户，`SPEC.md:18`）若从赛事介绍或旧规格期待 SMB，需进入 设置→关于→隐私说明 弹窗才能看到「计划 v1.1」。同时 SPEC F1 验收口径（`:86` 三条出路）与实现（两条按钮）不一致，后续维护者可能按旧规格误接回 `guideAddSmb`。
- 建议：在 SourceRail 底部（设置行上方）加一条不可点击或点击打开隐私弹窗的弱提示行「NAS / SMB · v1.1 支持」/ "NAS / SMB · coming in v1.1"（视觉用 muted 文本 + Server 图标，不做可点入口，符合「v1.0 不留半成品入口」原则，`SPEC.md:36`）；同步把 `SPEC.md:86` 改为两条出路并注明 §4.2 回退；`vibelab.yaml` 描述中「保留完整表单……界面」改为「保留 v1.1 离线基础代码，v1.0 界面无 SMB 入口」。
- 工作量：S（一行组件 + 文案 + 文档同步，2–4 小时）。

**问题 8（严重度：中低）6 个来源/引导文案键为死键，设计中的来源副标题层从未渲染**
- 位置：声明 `FilesCopy.kt:35-39,52,71`；赋值 `:310-315`（`navLocalSub="SAF 授权文件夹"`、`navGazeDropSub="Downloads/GazeDrop"`、`navUsbSub="系统存储提供方"`）、`:324`（`navAddServer`）、`:343`（`guideAddSmb`）及英文对应 `:573-578,587,607`；全 `app/src/main` grep 无引用；`SourceRow` 实际只渲染名称 + 状态点 + 计数（`CabinetScreen.kt:301-332`）。
- 描述：反射完整性测试只保证键齐全与两语对齐，死键不报错；这些副标题本可承担「SAF 授权文件夹 / 系统存储提供方」的解释职能（对首启理解来源类型有帮助），却从未上线；`guideAddSmb` 更是回退前引导第三按钮的残留，可能让后续开发者误以为该按钮应存在。
- 建议：二选一——在 `SourceRow` 名称下、状态行旁恢复渲染 `nav*Sub`（注意与状态/计数同行的空间，截图中该行已有「● 已就绪 · 20 个文件」，副标题可并入名称下第二行或信息对话框）；或删除死键（接口成员删除后编译强制中英同步，测试无需改结构），`guideAddSmb` 随问题 7 的「v1.1 提示行」重新定义用途。
- 工作量：S。

**问题 9（严重度：低）英文 SMB 文案含字面 Markdown 反引号，纯 Text 会原样显示**
- 位置：`FilesCopy.kt:701`（`smbStep2Body` EN：``Share names look like `share` or `Public`; mind case.``）；`core/i18n/CoreCopy.kt:221`（`smbShareStep1` EN：``for example `share` or `Public```）；渲染为普通 `Text`（`ui/SmbScreen.kt:128` StepCard；建议卡同理）。
- 描述：应用没有 Markdown 渲染，反引号会作为字符出现在界面上；中文对应文案用「share 或『公共』」无此问题。SMB 路由 v1.0 生产不可达且 SMB 截图只有中文帧（`store/screens/real-smb-*.png` 均为 zh），当前终端用户不可见，但键表随 APK 发布、v1.1 恢复入口时即暴露，且英文 SMB 无截图门禁。
- 建议：把反引号改为英文引号（`"share" or "Public"`）或在文案组件支持极简行内代码样式；补英文 SMB 表单/建议截图用例。
- 工作量：S（改 2 条字符串）。

**问题 10（严重度：中低）GazeDrop 目录路径在 UI 文案与文档间单复数/写法不一致**
- 位置：UI 用 `Downloads/GazeDrop`（`FilesCopy.kt:312,344,380` 中、`:575,608,644` 英）；`README.md:12` 与 `docs/PRIVACY.md:23` 用 `Download/GazeDrop`；代码规范树 document id 为 `primary:Download`（`SourceTitles.kt:77`），应用内规范来源显示名是「下载」/「Downloads」（`FilesCopy.kt:316,579`）；配套 GazeDrop 应用 README 写 `~/Downloads/GazeDrop/`。
- 描述：用户在系统文件管理器中看到的目录名随语言/版本可能是「下载」或 Download；文案里 `Downloads/GazeDrop`（复数）与代码判定的 `primary:Download`（单数）及隐私文档不一致，排查「文件投到哪里」时容易对不上路径。
- 建议：统一为「下载/GazeDrop（系统 Download 目录下的 GazeDrop 子文件夹）」的首次双语表述，之后统称「GazeDrop 收件箱」；UI 路径串与 `docs/PRIVACY.md`、README 对齐到同一写法（建议以代码事实 `Download/GazeDrop` 为准，或全部改用本地化「下载/GazeDrop」避免英文单复数争议）。
- 工作量：S（文案 + 文档）。

**问题 11（严重度：中低）首启引导没有英文/大字号截图与布局回归，重写文案无像素门禁**
- 位置：截图用例仅 `realFirstRunChinese`（`StoreScreenScreenshotTest.kt:117-119`）；`store/screens/` 24 张 PNG 中无 `real-first-run-en.png`；英文引导正文长度约为中文 2 倍（`FilesCopy.kt:602-604` vs `:339-340`），引导列根为 `verticalScroll` + `Center`（`CabinetScreen.kt:379-386`），按钮 `widthIn(min=280.dp)`（`:411,419`）；i18n 测试只校验键/占位符与个别中文短语（`FilesI18nCompletenessTest.kt:48-70`）。
- 描述：本报告第七节的重写文案（含更长的三步预期说明）落地后，英文在 1120×680dp 窗、特大字号下是否换行/挤压/首帧可见没有截图证据；项目已有成熟 Roborazzi 流水线，补帧成本低。
- 建议：新增 `real-first-run-en.png` 与 `real-first-run-zh-xl.png`（或降低透明度分支）用例，断言主 CTA 底边在视口内；文案改动后重跑 `./gradlew --offline :app:recordStoreScreens`（命令见 `README.md:90-93`）并人工核对。
- 工作量：M（测试夹具 + 2–4 帧，约 0.5 人日）。

### P3 · 打磨、证据与提交准备

**问题 12（严重度：低中）首屏 tagline 堆叠技术缩写，英文不自然**
- 位置：`FilesCopy.kt:297`（中）/`:560`（英）；渲染于 `CabinetScreen.kt:174-180`（`maxLines=1`）；截图 `real-first-run-zh.png`、`real-cabinet-en.png`。
- 描述：中文「原生空间文件管理 · SAF / USB / GazeDrop / 预览」把 SAF 这一系统框架名放在品牌副标，新用户首屏即遇术语；英文 "Native spatial file cabinet" 是「原生空间文件柜」的逐字直译，英语产品不这样自称，且 "preview" 小写与 SAF/USB/GazeDrop 大写并列。特大字号下 `maxLines=1` 还有省略风险（截断行为待核）。
- 建议：采用第七节重写 tagline；SAF 术语只在引导正文括号与隐私弹窗出现（隐私弹窗已有「系统存储访问框架（SAF）」全称，`FilesCopy.kt:508`）。
- 工作量：S。

**问题 13（严重度：低）引导未说明授权包含写能力，也未点明 U 盘走同一选择器**
- 位置：`guideBody` `FilesCopy.kt:339-340,602-604`；写授权事实 `LaunchActivity.kt:48-49`、`docs/PRIVACY.md:20`；v1.0 CRUD 范围 `README.md:13`；U 盘分类 `FileCabinetController.kt:296-302`。
- 描述：现文案强调「只能访问授权文件夹」的边界（很好），但用户不知道授权后应用能做什么——文件管理器的新建/重命名/删除/复制移动都需要写权限，提前一句「可以在里面浏览和整理文件」能减少「为什么要读写」的疑虑；产品卖点含 U 盘（左栏夹具有 U 盘行、商店描述有 U 盘），但引导只举「下载或你存放文件的文件夹」，未明说 U 盘目录也可在此选择。
- 建议：第七节正文加入「授权后可浏览、预览并整理（新建/重命名/删除/复制移动）文件；U 盘里的文件夹也可以这样选择」。
- 工作量：S（文案，注意同步 `FilesI18nCompletenessTest.kt:53` 对「所有文件访问」的断言——重写稿保留该短语即可不动测试）。

**问题 14（严重度：低中）隐私弹窗无可用链接；公开隐私政策 Pages 未上线；提交所需网址/邮箱需占位**
- 位置：弹窗只有「完成」按钮 `ui/SettingsScreen.kt:169-181`；弹窗文案指向仓库路径 `FilesCopy.kt:513,780`；`docs/PRIVACY.md:6-8,65,124` 联系渠道仅 GitHub Issues；`vibelab.yaml` 中 `contact_email` 刻意不填（注释见该文件 version 段）；`docs/SPEC.md:217` 计划「docs/PRIVACY.md 中英双版并发布 GitHub Pages 供商店隐私问卷填写」。
- 核实（2026-12-04 本机 curl）：仓库公开可访问 <https://github.com/Boulea7/spatialfiles-xr>（HTTP 200，default_branch=main，visibility=public）；隐私原文 raw 地址 <https://raw.githubusercontent.com/Boulea7/spatialfiles-xr/main/docs/PRIVACY.md>（HTTP 200）；计划中的 Pages 地址 <https://Boulea7.github.io/spatialfiles-xr/> 返回 HTTP 404（Pages 未启用或路径不同，**待核**）。
- 描述：头显内用户无法按弹窗文字「见仓库 docs/PRIVACY.md」自行打开；商店隐私问卷若要求可访问隐私政策 URL，当前只有 GitHub 仓库文件链接可用，Pages 目标未落地。按公共规则本报告不编造主体与联系方式，后续文案/表单中发行主体、联系邮箱、隐私政策网址一律用 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 占位，需用户确认。
- 建议：隐私弹窗增加「查看完整隐私政策」可点行，经系统浏览器打开 `{{隐私政策网址}}`（提交前启用 GitHub Pages 或直接用仓库 PRIVACY 链接）；Vibe Lab 表单的 contact_email 与隐私 URL 由用户补齐；若需要应用内离线隐私全文，可像同类作品那样把 `docs/PRIVACY.md` 复制进 `app/src/main/assets/` 并在弹窗内滚动展示（当前弹窗是单段 Text，长文阅读体验一般）。
- 工作量：S–M（链接行 + 可选资产打包，约 0.5 人日）。

**问题 15（严重度：低）默认语言固定简体中文，不跟随系统 locale**
- 位置：默认中文 `FilesCopy.kt:294`（ZH_CN 为默认表）、`core/i18n/CoreCopy.kt:104`；`README.md:3` 声明「默认简体中文，可即时切换 English」；未见 `Locale.getDefault()` 首启检测（全仓检索口径）；语言钮在首启屏右上醒目（截图 `real-first-run-zh.png`）。
- 描述：面向 PICO 中国区赛事与中文 NAS 画像，默认中文是合理且明示的产品决策；但英文系统/英文评审设备首屏为中文，可能影响第一印象与审核路径；`vibelab.yaml` 第 60 行被注释的 `review_notes` 测试路径（启动 → 授权下载 → 浏览 → 预览 → 复制到 GazeDrop）未包含语言切换步骤，审核实际是否先切语言**待核**。是否刻意不跟随系统**待核**（仓内无决策注释）。
- 建议：首启未产生设置时按 `Locale.getDefault().language` 决定默认（`en` 开头用 EN），用户手动切换后持久化不再跟随；或保持现状，在商店英文描述首句注明 "Bilingual Chinese/English; switch anytime from the top-right button"。
- 工作量：S（1–2 小时 + 测试）。

**问题 16（严重度：低）取消选择仅靠 3.2 秒底部 toast，无持久内联反馈且文案指向问题路径**
- 位置：toast 自动消失 `CabinetScreen.kt:906-917`（delay 3200ms）；文案 `FilesCopy.kt:346,610`；`FilesToast` 右侧为 X 图标关闭钮，其无障碍标签取 `toastDismiss`＝「知道了」（`CabinetScreen.kt:911-915`；`ui/FilesKit.kt:667-688`；`FilesCopy.kt:430`）。
- 描述：取消 SAF 选择器后用户回到引导屏，引导卡本身没有状态变化；一条约 30 字的底部胶囊 3.2 秒后消失，VR 中注视/读取节奏下可能错过；且 toast 建议「先打开 GazeDrop 收件箱」正是问题 1 的断路径。
- 建议：在引导按钮区下方增加持久内联提示（取消后显示「已取消选择，可随时重新选择文件夹」，下次点击主钮或授权成功后清除）；toast 文案缩短为「已取消选择」；与问题 1 的路径修复一起改。
- 工作量：S。

**问题 17（严重度：低）W2 传输空态「下载」措辞与 v1.0 功能不符；外部打开状态文案工程腔**
- 位置：`w2TransferEmptyHint` `FilesCopy.kt:523`（中「复制、移动或下载文件后」）/`:790`（英 "Copy, move or download files"）；v1.0 传输能力为本地复制/移动（`README.md:13`；`TransferQueue` 方向枚举虽含 download/upload 但生产 SMB 不可达，`CoreCopy.kt:161-163`）；`statusExternalRequestedPattern` `FilesCopy.kt:425,689`。
- 描述：「下载」是 SMB 下载链路的残留措辞，v1.0 用户在主窗口只能复制/移动，空态提示列举了不存在的动作；「已请求系统打开「{0}」」把实现层（向系统发 Intent）暴露给用户。
- 建议：改为「在主窗口复制或移动文件后，进度、速度与取消 / 重试会显示在这里。」/ "After you copy or move files in the main window, progress, speed and cancel / retry appear here."；外部打开反馈改为「正在用其他应用打开「{0}」…」/ "Opening \"{0}\" in another app…"。
- 工作量：S（文案 + 重录 `real-transfers-zh.png` 若该串出现在帧中——该 hint 在 W2 空传输态，现有 transfers 截图是五态列表，可能不含空态，重录前先核对）。

**问题 18（严重度：低（工程守卫））i18n 测试不覆盖死键、裸 Markdown 反引号与路径常量一致性**
- 位置：`app/src/test/kotlin/io/github/boulea7/spatialfiles/i18n/FilesI18nCompletenessTest.kt:1-70`（反射键齐全 + 占位符 + 少量中文短语锁定）；死键现状见问题 8；反引号见问题 9；路径写法见问题 10。
- 描述：200+ 键 × 双语的反射完整性是很好的基础，但回退删入口后残留死键与过期 SPEC 文案没有任何门禁；文案质量类问题（裸反引号、路径单复数）只能靠人工评审发现。
- 建议：增加轻量守卫：① 扫描 `FilesCopy` 键在 `app/src/main` 的引用（允许测试/截图辅助引用），未引用键列入白名单或失败；② 断言英文文案不含未被渲染支持的 Markdown 标记（如裸反引号）；③ 把 GazeDrop 相对路径常量（`Download/GazeDrop`）集中到 `SourceConfig.GazeDrop.PRESET_PATH`（模型中已有该常量被夹具使用，`CabinetFixtures.kt:77`；`:78` 为该 SourceRuntime 闭合行），文案与文档引用同一事实源。
- 工作量：S–M（测试约 0.5 人日）。

**问题 19（严重度：中（质量覆盖））首用真机链路未验收，问题 1/3/16 的真机表现待核**
- 位置：任务约束本次未运行 app/adb；`README.md` 构建验证节只记录 JVM 测试与截图（`README.md:72-86`）；SPEC 验收清单中 SAF 真机项仍为未勾选 `[ ]`（`docs/SPEC.md:247`：「授权『下载』后浏览真实目录；杀进程重进持久授权仍在；系统设置撤销授权后显示中文重授引导且不崩溃；选择器取消有三条出路」）。
- 描述：本报告所有流程结论来自源码状态机与 JVM 渲染；系统 SAF 选择器在 PICO OS 6/Android 16 上的默认落点与确认文案、`OpenDocumentTree` 传初始 URI 的兼容性、VR 内 toast/内联提示可读性、引导列在特大字号与英文下的几何、真实 null-tree GazeDrop 的异常类型（代码按 SecurityException 捕获，`FileCabinetController.kt:382`）均需真机确认。问题 1 是代码路径确定性缺陷（不依赖真机），但修复后的交互需真机回归。
- 建议：提交前按以下走查清单在 PICO Space Pro 上执行并记录（脱敏）：① 全新安装冷启动，截图首屏左栏实际来源；② 直接点「打开 GazeDrop 收件箱」复现问题 1 并确认错误/横幅；③ 点「选择文件夹」记录系统选择器落点与确认按钮文案，验证传初始 URI 后是否定位 Download；④ 取消选择器观察 toast 与引导；⑤ 授权 Download 后确认左栏自动出现「下载」「GazeDrop 收件箱」且收件箱可读；⑥ 杀进程重进确认持久授权与来源恢复；⑦ 系统设置撤销授权后确认横幅 + 重授；⑧ 切 English + 特大字号检查引导换行与按钮可见性。
- 工作量：M（真机走查约 0.5–1 人日，含记录）。

**问题 20（严重度：低（提交准备））发行主体、联系邮箱、隐私政策网址等用户专属信息需补齐占位**
- 位置：`vibelab.yaml`（`app.name`/`teammates: []`/`contact_email` 注释不填）；`docs/PRIVACY.md:6-8` 联系仅 GitHub Issues；本评审公共规则要求此类信息用占位符。
- 描述：作品仓刻意使用公开 GitHub Issues 作为联系渠道、不写个人邮箱，这是可接受的隐私选择；但 Vibe Lab / Space Program 网页提审表单若强制要求发行主体名称、联系邮箱或隐私政策 URL，这些信息只有用户知道，本报告与重写文案不虚构；第七节文案中需要这些位置时以 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 标注。
- 建议：提交前由用户确认表单字段；若需要首启隐私告知，可在引导卡底部加一行现有事实的小字「全程本机处理 · 无账号 · 无网络权限 · 无广告」（与合并 Manifest、`FilesCopy.kt:505-506` 一致），不新增弹窗。
- 工作量：S（信息补齐 + 可选一行文案）。

## 七、重写后的首次使用引导文案（中英成稿）

设计原则：① 先讲用户能做什么，再讲权限边界；② 把系统选择器的三步预期讲在前面，减少「离开应用后不知道点哪」；③ 不承诺当前走不通的路径——GazeDrop 是授权 Download 后的自动来源，免授权的系统分享路径只在空态/帮助里说明；④ 术语全部换成大白话，SAF 只在隐私弹窗保留全称；⑤ 所有数字/能力与代码一致（v1.0 无 INTERNET 已由合并 Manifest 实测；本地动作为复制/移动/CRUD；SMB 为 v1.1）；⑥ 中文保留「所有文件访问」短语以兼容 `FilesI18nCompletenessTest.kt:53` 的锁定断言（若改断言需同步）；⑦ 不使用任何第三方游戏/影视 IP 名称。

推荐交互（配合问题 1、3 的小改）：首启屏保持单屏，但把原「打开 GazeDrop 收件箱」次按钮替换为「GazeDrop 怎么投递？」帮助入口（或直接移除次按钮、把 GazeDrop 关系写进 hint）；主按钮文案不变；正文下增加一行三步预期；按钮区下增加一行隐私微标。若保留双按钮，则次按钮必须改为拉起同一个文件夹选择器（不能再直接选 null-tree 的 GazeDrop 源）。

### 7.1 首启引导主屏（替换 `guideTitle` / `guideBody` / `guideHint`，新增 `guideSteps`、`guidePrivacyLine`）

**中文（简体，默认）**

- 标题（`guideTitle`，沿用）：**授权访问头显里的文件**
- 正文（`guideBody`，替换）：
  > 空间文件柜只访问你亲手选择的文件夹，比如系统的「下载」，或 U 盘里的目录。授权后，你可以在头显里浏览和预览文件，也可以新建文件夹、重命名、删除，以及复制、移动文件。
  > 我们不申请「所有文件访问」权限，v1.0 也不联网；授权随时可以在系统设置中撤销。
- 三步预期（新键 `guideSteps`，建议渲染为三行带序号小字或一行三段）：
  > ① 点「选择文件夹」　② 在系统选择器里选中「下载」或 U 盘　③ 点「允许 / 使用此文件夹」
  - 注：系统选择器确认按钮的实际文案以 PICO OS 6 真机为准（问题 19 待核），文案用「允许 / 使用此文件夹」兼容两种叫法。
- 主按钮（`guideChooseFolder`，沿用）：**选择文件夹**
- 次按钮（原 `guideOpenGazeDrop` 位置，二选一）：
  - 方案 A（推荐）移除次按钮，改为帮助文字链接：**GazeDrop 怎么把文件投进来？**（打开 7.4 帮助卡）
  - 方案 B 保留按钮但改语义：**选择 GazeDrop 所在的文件夹**（点击与主按钮同动作，拉起选择器并预定位 Download，见问题 3）
- 底部说明（`guideHint`，替换原误导承诺）：
  > GazeDrop 投来的文件保存在「下载 / GazeDrop」里；授权「下载」后，左侧来源栏会自动出现「GazeDrop 收件箱」。
- 隐私微标（新键 `guidePrivacyLine`，按钮下方最小字）：
  > 全程本机处理 · 无账号 · 无网络权限 · 无广告 · 开源 Apache-2.0

**English**

- Title (`guideTitle`): **Authorize access to files on your headset**
- Body (`guideBody`, replace):
  > SpatialFiles only accesses folders you choose yourself — for example the system Downloads folder or a directory on a USB drive. Once authorized, you can browse and preview files in the headset, and create folders, rename, delete, copy and move them.
  > We never request all-files access, and v1.0 has no network permission. You can revoke the grant in system settings at any time.
- Steps (`guideSteps`, new key):
  > 1. Tap **Choose folder** · 2. Pick **Downloads** or a USB drive in the system picker · 3. Tap **Allow** / **Use this folder**
- Primary button (`guideChooseFolder`): **Choose folder**
- Secondary (same slot as `guideOpenGazeDrop`):
  - Option A (recommended): replace the button with a text link **How do I send files with GazeDrop?** (opens the 7.4 help card)
  - Option B: **Choose the folder that contains GazeDrop** (same picker action as primary, pre-locating Downloads per issue 3)
- Helper line (`guideHint`, replace):
  > Files sent by GazeDrop are saved in Downloads/GazeDrop. After you authorize Downloads, the **GazeDrop inbox** appears automatically in the source list.
- Privacy micro-line (`guidePrivacyLine`, new key):
  > On-device only · No account · No network permission · No ads · Open source (Apache-2.0)

落点：`app/src/main/kotlin/io/github/boulea7/spatialfiles/i18n/FilesCopy.kt:67-74`（F1 键区）与 ZH `:338-346` / EN `:601-610` 赋值；`FirstRunGuide` 渲染于 `ui/CabinetScreen.kt:397-427`（新增 `guideSteps` 与微标两个 Text 即可，根列已有滚动兜底）；文案落地后按问题 11 补英文/特大字号首启截图并重跑 `:app:recordStoreScreens`。

### 7.2 取消 / 授权反馈（替换 `statusSafCancelled`，新增引导内联取消提示；`statusSafGranted` 沿用）

- `statusSafCancelled`（toast，缩短）
  - 中：**已取消选择，可随时重新选择文件夹**
  - EN: **Selection cancelled. Choose a folder again anytime.**
- 新键 `guideCancelledInline`（取消后在按钮区下方持久显示，问题 16）
  - 中：**已取消。点「选择文件夹」重新开始；授权前也可以用系统分享把文件发给空间文件柜预览。**
  - EN: **Cancelled. Tap Choose folder to try again. Before authorizing, you can also share a file to SpatialFiles from the system share sheet to preview it.**
- `statusSafGranted`（沿用现稿，已准确）
  - 中：文件夹已授权，正在加载文件
  - EN: Folder authorized; loading files

### 7.3 错误态与授权横幅（替换 `errorLoadBody`、`bannerAuthRequired`；`errorLoadTitle` 沿用；`sourceReauthorize` 英文优化）

- `errorLoadBody`（错误页正文，配合新增「重新选择文件夹」次钮，问题 4）
  - 中：**这个文件夹现在读不出来。可能是存储提供方暂时不可用、授权已被系统撤销，或文件夹被移动 / 重命名。可以先重试；仍然失败，请重新选择文件夹。**
  - EN: **This folder can't be read right now. The storage provider may be unavailable, the grant may have been revoked, or the folder was moved or renamed. Try again; if it still fails, choose the folder again.**
- 错误页按钮：主 `retry`「重试 / Retry」（沿用）；次用 `sourceReauthorize`，建议英文由 "Re-select folder" 改为 **Choose folder again**（中文「重新选择文件夹」沿用）。
- `bannerAuthRequired`（中性化，问题 5）
  - 中：**这个文件夹目前无法访问：授权可能已失效，或文件夹被移动。请重新选择授权文件夹；其他来源不受影响。**
  - EN: **This folder is currently unavailable: the grant may have expired or the folder moved. Choose the authorized folder again; other sources are unaffected.**
- `bannerUsbUnplugged`、`bannerOffline`、`bannerCredentials` 现稿自然且动作明确，建议不改。

### 7.4 GazeDrop 空态与帮助（替换 `emptyGazeBody`；`emptyGazeTitle` 沿用；新增帮助卡文案）

- `emptyGazeBody`
  - 中：**GazeDrop 是配套的文件投递应用：用它把文件投到头显，文件会自动保存到「下载 / GazeDrop」，回到这里就能预览。你也可以在任意应用里点「分享」，把文件发给「空间文件柜」直接打开。**
  - EN: **GazeDrop is the companion file-drop app: send files to this headset with it and they are saved to Downloads/GazeDrop, ready to preview here. You can also tap Share in any app and send a file to SpatialFiles to open it directly.**
- 空态新增动作（问题 6）：按钮「查看投递说明」/ **How to send files**，打开应用内帮助卡或 `{{GazeDrop 说明网址}}`（若外链，需用户确认 URL；配套仓库为 <https://github.com/Boulea7/gazedrop-xr>，是否在产品内链接由发行方决定）。
- 帮助卡三行要点（建议文案）：
  - 中：① 在头显或同局域网设备上打开 GazeDrop，把文件投送到本头显；② 文件保存在「下载 / GazeDrop」，授权「下载」后在此收件箱可见；③ 不装 GazeDrop 也可以：在系统相册/文件管理器里分享文件到「空间文件柜」，会直接打开预览。
  - EN: ① Open GazeDrop on the headset or a device on the same network and send files to this headset; ② files land in Downloads/GazeDrop and appear here after you authorize Downloads; ③ no GazeDrop needed: share a file from the system gallery or file manager to SpatialFiles to preview it.

### 7.5 SMB 诚实提示收尾（新增来源栏弱提示行；微调 `privacyDialogBody` 的 SMB 句；`guideAddSmb` 死键处置见问题 8）

- 新键 `navSmbComing`（SourceRail 设置行上方不可点弱提示，问题 7）
  - 中：**NAS / SMB · 计划在 v1.1 支持**
  - EN: **NAS / SMB · planned for v1.1**
- `privacyDialogBody` 中 SMB 句替换为：
  - 中：**v1.0 不提供 NAS / SMB 连接，也不申请网络权限；SMB 局域网连接计划在 v1.1 提供，届时会在本说明与隐私政策中写明权限理由与凭据保护方式。**
  - EN: **v1.0 does not include NAS/SMB connections and declares no network permission. SMB LAN support is planned for v1.1; the permission reason and credential protection will be documented here and in the privacy policy at that time.**
- 商店 `vibelab.yaml` 描述末条建议把「当前版本保留完整表单、校验、分步状态、中文诊断建议与已保存服务器界面」改为「SMB 表单与诊断代码作为 v1.1 基础保留在仓库中，v1.0 应用界面不提供 SMB 入口」，避免审核员按描述寻找入口。

### 7.6 其他顺手替换的文案（问题 12、17）

- `brandTagline`
  - 中：**在头显里管理你的文件 · 授权文件夹 / U 盘 / GazeDrop**
  - EN: **Your files in the headset · authorized folders, USB drives and GazeDrop**
- `w2TransferEmptyHint`
  - 中：**在主窗口复制或移动文件后，进度、速度与取消 / 重试会显示在这里。**
  - EN: **After you copy or move files in the main window, progress, speed and cancel / retry appear here.**
- `statusExternalRequestedPattern`（`{0}` 为文件名占位）
  - 中：**正在用其他应用打开「{0}」…**
  - EN: **Opening "{0}" in another app…**
- 英文 SMB 两处裸反引号（`FilesCopy.kt:701`、`CoreCopy.kt:221`）改为引号：`Share names look like "share" or "Public"; mind case.` / `…for example "share" or "Public"`。

### 7.7 落地与验收说明

1. 文案全部落在 `i18n/FilesCopy.kt` 与 `core/i18n/CoreCopy.kt`，改后反射完整性测试自动校验中英键与占位符；新增键需同时加 ZH/EN 两个 data class 字段与赋值（或复用现有键）。
2. `FilesI18nCompletenessTest.kt:53` 锁定中文 `guideBody` 含「所有文件访问」——7.1 成稿保留该短语，测试无需改；若采用更短写法，需同步更新断言。
3. 文案改动后按 `README.md:88-93` 重跑 `./gradlew --offline :app:recordStoreScreens`，至少新增英文首启帧与特大字号首启帧（问题 11），并人工核对 7.1 三步行在 1120×680dp 视口首帧可见（引导列虽可滚动，但主 CTA 应首帧可见——现稿正文比原案略长，建议把三步行做成紧凑单行/三小段并压缩品牌区间距）。
4. 问题 1 的代码修复是 7.1 方案 A/B 生效的前提：若不修复 null-tree GazeDrop 状态机，任何保留「打开 GazeDrop 收件箱」按钮的文案都会把用户带进错误态。
5. 涉及发行主体、联系邮箱、隐私政策网址的位置（商店表单、隐私弹窗外链、GazeDrop 帮助链接）使用 `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`、`{{GazeDrop 说明网址}}` 占位，由用户提供后替换；本报告未编造任何联系方式或 URL（仓库 Issues 与已核实的公开仓库链接除外）。
6. 真机走查清单见问题 19；本次评审未运行应用、未使用 adb，所有「待核」项以真机/系统 UI 实测为准。
