# PICO Vibe Lab 云构建兼容检查总报告（2026-12-05）

> 任务：对 `Boulea7` 账号下全部 19 个 PICO Space Pro / Vibe Lab 参赛仓库，按官方《Vibe Lab 应用提交与开发要求》
> 做干净克隆云构建兼容模拟，汇总总表、每仓阻断项与修复清单、通用结论。
> 报告日期：2026-12-05。检查执行窗口：2026-12-04 深夜至 2026-12-05 凌晨（本机时间）。
> 数据来源：19 个并行检查 agent 的结构化结果（每仓含 `repo / sha / build / breakers / fixes / warnings`），
> 所有结论均有 `/tmp/claude-takeover/cloudcheck/` 下的构建日志、checker JSON、APK 与解码后的官方要求原文佐证。
> 本文件只汇总与定优先级；每仓的可直接粘贴申报稿见 `docs/submission/vibelab/<repo>-xr.md`
> （wordspace 见 `docs/submission/wordspace-xr.md`，另有 8 仓早期申报稿在 `docs/submission/<repo>-xr.md`）。

---

## 1. 结论速览

- **19 个仓库全部完成干净克隆模拟**：每个仓库都在 `/tmp/claude-takeover/cloudcheck/<repo>` 全新副本中，
  按任务指定环境（`JAVA_HOME=~/.local/share/mise/installs/java/temurin-21`、`ANDROID_HOME=~/Library/Android/sdk`）
  运行官方云入口 `./gradlew --max-workers=2 assembleRelease`（monorepo 仓在其真实 Gradle 根 `android/` 下运行），
  并普遍补做云端同口径 **JDK 17** 干净重建、空 `GRADLE_USER_HOME` 冷缓存构建、移除 `local.properties`
  仅靠 `ANDROID_HOME` 构建、`vibelab_check.py v1.2.3` 清单+APK 校验、`zipalign -c -P 16 4` 与 ELF `PT_LOAD p_align` 解析。
- **构建字段统计：18 仓 Gradle 构建成功，1 仓（holovoice-xr）在干净克隆中实测 BUILD FAILED**
  （硬依赖的 38 MB sherpa-onnx AAR 未入库）。
- **阻断项统计：共 12 个阻断项，分布在 5 个仓库**；其余 **14 仓 `breakers=[]`、checker 均为 0 FAIL**，
  按当前 GitHub 默认分支锁定 SHA 已具备 Vibe Lab 云构建条件（剩余仅为 `app.id` 回填、SHA 锁定等提交动作）。
- **5 个需先修复的仓库**（按严重度排序）：
  1. `Boulea7/holovoice-xr`（d0f5fec）— **3 阻断**：仓库根≠Gradle 根；38 MB AAR 未提交导致干净克隆必失败；`vibelab.yaml` 6 项契约 FAIL。修复形态已在 `/tmp` 端到端验证通过。
  2. `Boulea7/neon-coaster-xr`（65be2f8）— **4 阻断**：网页游戏产物未入库，云端只打出 8.4 MB 无内容空壳；仓库根布局；清单 17 项 FAIL；技术栈路由待定。
  3. `Boulea7/netsight-mr`（67267ef）— **2 阻断**：`android/` 子目录布局（根目录无 Gradle 工程）；清单 5 项 FAIL。修复稿 checker 已复验 0 FAIL。
  4. `Boulea7/gazedrop-xr`（6885e6c）— **2 阻断**：同上布局问题；清单 5 项 FAIL（含复数非法标签键）。修复稿 checker 已复验 0 FAIL。
  5. `Boulea7/openstereo-xr`（de85669）— **1 阻断（条件性云风险）**：Gradle 挂 `prepareDepthModel` Exec，构建期用 python3 从 HuggingFace 下载 33.5 MB MiDaS 权重；本机/CI 有 python 与网络所以成功，PICO 云镜像不保证。**文件级修复已在一次性副本验证：提交权重、删除 Exec 后 JDK17 最小 PATH 构建成功，APK 与基线 SHA-256 逐字节相同。**
- **共性好消息**：19 仓工具链全部落在官方硬口径内（Gradle 8.13、AGP 8.13.2、Kotlin 2.1.20、compile/targetSdk 35、
  minSdk 32/35、Java/Kotlin 目标 11 或 17 ≤ 云端 JDK 17、仅公开 Maven 源含 PICO Volcengine、无 `org.gradle.java.home`、
  默认产出未签名 APK 由平台统一签名、包名均为正式 reverse-domain 而非模板默认、唯一原生库 `libandroidx.graphics.path.so`
  等全部满足 16 KB 对齐）。多个仓库的 JDK17 产物与 JDK21 产物 **SHA-256 完全一致**，冷缓存全量依赖解析成功，
  且同一锁定 SHA 的 GitHub Actions 多为绿色（部分 run id 见各仓小节）。
- **普遍模拟噪声（非仓库缺陷）**：每个检查副本按任务要求写入仅含 `sdk.dir` 的 `local.properties`，
  它被 `.gitignore` 忽略、未被 git 跟踪，checker 因此报 1 条 WARN；所有仓库均额外验证了无 `local.properties`
  时仅靠 `ANDROID_HOME` 构建成功——真实云端检出不存在该 WARN。

---

## 2. 总表

> 「警告数」取团队规定检查器 `/Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_check.py` **v1.2.3**
> 在带 APK 运行时的结构化 WARN 条数（`P/W/F` = PASS/WARN/FAIL）。清单类 FAIL 已计入「阻断项」，不在警告列重复。
> 4 个 monorepo 仓的 checker 原始运行以真实 Gradle 根 `android/` 为 `repo_path`；括号内为应用本报告修复稿后的复验结果。
> 完整 40 位 SHA 见第 4 节各仓详情。

| # | 仓库 | 锁定提交（短） | 模拟构建结果 | 阻断项 | 检查器 P/W/F | 警告数 | 云提交判定 |
| --- | --- | --- | --- | ---: | --- | ---: | --- |
| 1 | Boulea7/wordspace-xr（空间单词卡） | `fefa6892` | PASS：JDK21 `assembleRelease` 1m02s/49 任务；JDK17 复跑成功；CI run 47284046235 绿 | 0 | 27/1/0 | 1 | **可提交**（完成 app.id/SHA 动作） |
| 2 | Boulea7/cloudbreath-xr（云息） | `a132f5a6` | PASS：18s/44 任务；JDK17 空缓存冷构建 3m49s；无 local.properties 成功；CI 47324622982 绿 | 0 | 26/1/0 | 1 | **可提交** |
| 3 | Boulea7/gaze-repel-xr（眼神退退退） | `823e8aa` | PASS：17s/44 任务；JDK17 产物 SHA 一致；CI 47286488716 绿 | 0 | 27/1/0 | 1 | **可提交**（建议先清 `/tmp` 路径文档残留） |
| 4 | Boulea7/lamp-letters-xr（灯下回信） | `79bd0426` | PASS：44 任务；JDK17 clean 产物与 JDK21 字节一致 | 0 | 24/1/0 | 1 | **可提交** |
| 5 | Boulea7/meme-museum-xr（梗博物馆） | `b3c71c7b` | PASS：19s；JDK17 clean 18s；无 local.properties 成功；混合仓 web 产物 78 文件已入库 | 0 | 27/1/0 | 1 | **可提交** |
| 6 | Boulea7/focusspace-xr（专注舱） | `20d40068` | PASS：25s/44 任务；CI 47284061840 同 SHA 11 步全绿 | 0 | 27/1/0 | 1 | **可提交** |
| 7 | Boulea7/tracespace-xr（轨迹空间） | `06e9153d` | PASS：JDK21 clean 17s；JDK17 clean 24s；两版 APK SHA 一致 | 0 | 27/1/0 | 1 | **可提交**（yaml 注释漂移可选修） |
| 8 | Boulea7/spatialfiles-xr（空间文件） | `62c56b43` | PASS：JDK17 空缓存冷构建 2m20s；无 local.properties 成功 | 0 | 24/2/0 | 2 | **可提交**（2 WARN：模拟 local.properties + debug 扩展字段） |
| 9 | Boulea7/tracing-table-xr（追踪桌） | `86f5061c` | PASS：JDK21 46s；JDK17 clean 1m11s；空缓存 4m19s；单测 27/27；CI 同 SHA 绿 | 0 | 25/1/0 | 1 | **可提交**（先确认包名 `dev.spacepro.tracing` 平台唯一） |
| 10 | Boulea7/photospace-xr（空间相册） | `7cccef72` | PASS：27s/44 任务；JDK17 clean 产物字节一致；3 个 .so 全 16KB | 0 | 26/1/0 | 1 | **可提交** |
| 11 | Boulea7/fitcounter-xr（FitCounter） | `44353c1a` | PASS：49 任务；JDK17 clean 1m13s；空缓存 3m55s；跨副本 APK SHA 一致；CI 绿 | 0 | 27/1/0 | 1 | **可提交**（建议修 README `--offline` 示例） |
| 12 | Boulea7/spatialpuzzle-xr（空间拼图） | `456b2f87` | PASS：23–26s；JDK17 clean 与空缓存产物三方 SHA 一致 | 0 | 24/1/0 | 1 | **可提交** |
| 13 | Boulea7/musicspace-xr（音乐空间） | `15e7779e` | PASS：39s/49 任务；JDK17 clean；空缓存 5m27s | 0 | 28/1/0 | 1 | **可提交**（文档漂移/CI JDK 矩阵可选） |
| 14 | Boulea7/slidespace-xr（幻灯片空间） | `44d16e2e` | PASS：空缓存 JDK21 4m35s；JDK17 1m11s；两版 APK SHA 一致 | 0 | 25/1/0 | 1 | **可提交** |
| 15 | Boulea7/openstereo-xr（OpenStereo） | `de856696` | PASS（本机）：JDK21/JDK17 均成功；但构建期 python+HF 下载模型是条件性云阻断 | **1** | 26/2/0 | 2 | **修复后提交**（修复已在副本验证，APK 字节不变） |
| 16 | Boulea7/holovoice-xr（HoloVoice） | `d0f5fece` | **FAIL**：干净克隆在 `android/` 构建 4s 失败（缺 AAR）；补齐 AAR 与布局后 JDK21 1m14s 成功 | **3** | 原 18/3/**6**；修复形态 21/2/0 | 3 | **不可直接提交**：结构+缺失二进制+清单 |
| 17 | Boulea7/neon-coaster-xr（霓虹过山车） | `65be2f85` | Gradle PASS 但产物仅 8.4 MB 空壳（无游戏 web 产物）；补 `npm build` 后 APK 9.04 MB 含游戏 | **4** | android 根 17/5/**17** | 5 | **不可直接提交**：产物入库+结构+清单+路由 |
| 18 | Boulea7/netsight-mr（NetSight MR） | `67267ef1` | `android/` 内 PASS：JDK21 26s/47 任务；JDK17 成功；APK 34.83 MiB | **2** | 16/5/**5**；修复稿 19/5/0 | 5 | **不可直接提交**：结构+清单 |
| 19 | Boulea7/gazedrop-xr（GazeDrop） | `6885e6cd` | `android/` 内 PASS：JDK21 31s、JDK17 55s、JDK17 冷缓存 4m16s；三版 APK 一致 | **2** | 17/4/**5**；修复稿 21/4/0 | 4 | **不可直接提交**：结构+清单 |
| — | **合计 19 仓** | — | **18 PASS / 1 FAIL**（另有 3 仓「子目录内 PASS、根布局不可提交」） | **12** | — | 34（各运行 WARN 之和） | **14 仓可直接走提交动作；5 仓先修复** |

阻断项分布：`breakers` 数量为 0 的 14 仓；1 项的 1 仓（openstereo）；2 项的 2 仓（netsight-mr、gazedrop-xr）；
3 项的 1 仓（holovoice）；4 项的 1 仓（neon-coaster）。

---

## 3. 官方云构建契约（本次所有判定的基准）

来源：<https://developer-cn.picoxr.com/document/distribute/pico-vibelab-requirements/>。
该页为 Next.js + Quill Delta 的 JS 渲染 SPA，WebFetch 只拿到导航外壳；各 agent 均用 `curl` 取原始 HTML
（约 463 KB）并解码内嵌 `self.__next_f` flight / Quill Delta 载荷得到完整条文，存档如
`/tmp/claude-takeover/cloudcheck/pico-requirements-full.txt`、`pico-requirements-official.txt`、
`/tmp/claude-takeover/vibelab-req.html`、`focusspace-req-live.html`、`meme-req-decoded.txt` 等。
清单契约另以 `/Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_rules.json`（schema 1.0.0，证据基准 2026-12-04）
与官方 `@picoxr/pico-release-cli-cn@0.1.16` 的 zod 契约为准。

**Android Spatial 云构建硬口径（19 仓逐条比对）：**

1. **仓库根即 Gradle 工程根**：一个仓库只放一个应用；在仓库根执行 `./gradlew assembleRelease`；
   `gradlew`、`gradlew.bat`、`gradle/wrapper/gradle-wrapper.jar` 必须提交（gradlew 需可执行位）。
2. **工具链版本**：Gradle wrapper **8.13**；AGP **8.13.x**（本批全部 `8.13.2`）；云端 **JDK 17**，
   Java/Kotlin source/target 与 toolchain **≤ 17**；`gradle.properties` 不得设 `org.gradle.java.home`。
3. **SDK**：`compileSdk/targetSdk` 为 **35 或 36**；`minSdk ≤ 35`（本批为 32 或 35）。
   无 C/C++ 源码时不要求 NDK/CMake（本批工程自身均无 C/C++，唯一 `.so` 来自 AAR 预构建）。
4. **单模块单 APK**：恰好一个 `com.android.application` 模块；只产 APK，不支持 AAB/Split；
   产物为 `app-release-unsigned.apk`，**APK 由 PICO 平台统一签名**；构建脚本不要配置 release 签名
   （若保留签名配置，缺 keystore 时也必须能构建）；`local.properties`、keystore、密钥不得提交。
5. **依赖源**：仅公开 Maven —— `google()`、`mavenCentral()`、`gradlePluginPortal()` 与
   `https://artifact.bytedance.com/repository/Volcengine`（`com.pico.spatial:*:6.3.4`）；
   禁止 `mavenLocal()`、私有源与凭据。
6. **构建期不得调用 Node 等外部工具**：需要 Node 构建的网页内容必须先在本地构建并把**产物提交进工程**；
   同理，Python 脚本、构建期下载模型/二进制也不应成为云构建硬依赖（openstereo、holovoice、neon 三仓踩中此线）。
7. **包名**：不得为模板默认值（`com.example.*`、`com.unity.*`、`com.DefaultCompany.*` 等）；
   包名首次提交后不可更改，改包名视为另一个应用。
8. **16 KB 页对齐**：`zipalign -c -P 16 4 <apk>` 通过；APK 内每个 `.so` 的所有 `PT_LOAD` 段 `p_align ≥ 0x4000`；
   建议 `packaging.jniLibs.useLegacyPackaging=false`（未压缩页对齐存放）。官方页面内嵌 Unity Agent Prompt v1.5
   当前 `page_size_policy=warn`（现役 PICO 设备实测 4 KB 页），但团队 checker v1.2.3 按更严的 enforce 口径，
   本批所有含 `.so` 的 APK 均已达到。
9. **仓库与提交**：提交仓库 URL + 完整 40 位 commit SHA（云构建锁定该 commit，更新必须推新 commit）；
   GitHub 单文件 ≤ 100 MB（> 50 MB 警告）。
10. **vibelab.yaml / 表单契约**（官方 Gradle 云打包器本身不读 yaml，但 `pico-release-cli add/commit` 与网页表单预检会拦截）：
    `app.slogan` ≤ 80 码点；`app.description` ≤ 1000 码点；`app.category` ∈ `application|game`；
    `app.tags` 走 CLI yaml 路线**去重后恰好 1 个官方预设键**（合法键共 11 个，注意是单数
    `vibelab_server_vibe_app_tag_utility`，复数 `..._utilities` 非法）；
    `build.features` 为 9 个枚举之一或多个（`body_tracking/hand_tracking/eye_tracking/expression_simulation/avatar/
    mixed_reality/mixed_reality_capture/controller_support/none`），`microphone` 不是合法枚举；
    必填 `app.landscape`（2560×1440，CLI 接受 PNG ≤5 MiB，网页表单要 JPG ≤5 MiB）与
    `app.detail_images`（1–7 张，精确 2560×1440、每张 ≤5 MiB）；`app.id` 首次为 `null` 是正确状态，
    由 `pico-release-cli add` 或网页表单创建云草稿后回填。

---

## 4. 跨仓通用结论与 recurring 问题

### 4.1 已经被 19 仓共同证明的合规基线

- **工具链版本零偏差**：所有仓库 wrapper 均钉 `gradle-8.13-bin.zip` 且 wrapper jar/脚本已跟踪；
  AGP 全部 8.13.2；Kotlin 2.1.20；SDK 35；Java/Kotlin 目标为 11（17 仓）或 17（slidespace、holovoice），
  均 ≤ 云端 JDK 17，且没有任何仓库声明 Java toolchain 更高版本或 `org.gradle.java.home`。
- **JDK 17 云口径保真**：除任务指定的 JDK 21 主跑外，全部仓库都有 JDK 17 干净重建成功记录；
  wordspace、cloudbreath、gaze-repel、lamp-letters、meme-museum、focusspace、tracespace、photospace、
  fitcounter、spatialpuzzle、musicspace、openstereo、slidespace、tracing-table、netsight、gazedrop、holovoice
  的 JDK17/21 产物或修复形态产物有 SHA-256 一致记录（Gradle 确定性构建）。
- **冷缓存可复现**：cloudbreath（3m49s）、spatialfiles（2m20s）、tracing-table（4m19s）、fitcounter（3m55s）、
  spatialpuzzle（4m17s）、musicspace（5m27s）、gazedrop（4m16s）、slidespace（4m35s）等使用全新空
  `GRADLE_USER_HOME` 从四个公开源完整下载 Gradle 发行包与全部依赖（含 `com.pico.spatial:bom:6.3.4`）成功，
  证明不依赖作者机热缓存、`mavenLocal` 或私有源。
- **16 KB 对齐全绿**：所有含原生库的 APK 都通过 build-tools 35.0.0 与 37.0.0（部分还有 36.0.0）的
  `zipalign -c -P 16 4`，并经独立 Python ELF 解析确认唯一/全部 `.so` 的 `PT_LOAD p_align=0x4000`；
  最常见的 `lib/arm64-v8a/libandroidx.graphics.path.so`（约 10 KB，来自 androidx AAR）为 STORED 未压缩。
  photospace/openstereo 另有 TensorFlow Lite 的 `.so`（含 GPU），同样达标。neon-coaster 无 `.so`（检查 N/A，zipalign 仍通过）。
- **签名交接正确**：14 个干净仓默认 release 不挂 signingConfig，产出 AGP 8.13 线的 unsigned APK
  （不含 `META-INF/MANIFEST.MF` 是该工具链正常形态）；meme-museum、focusspace、spatialfiles、fitcounter、
  openstereo 等还用一次性 keytool 密钥做了 `apksigner sign` + `apksigner verify`（v3 Verifies）+ 签名后
  zipalign 仍通过的闭环，证明 PICO 平台统一重签路径可行。holovoice/netsight/gazedrop/neon 当前 release
  无条件复用自动生成的 debug 签名（不依赖任何入库 keystore，也能构建），平台会重签，属合规 WARN 而非阻断。
- **权限与隐私口径干净**：多数仓 AndroidManifest 零权限或仅 AGP 自动生成的
  `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`；tracing-table 仅 `com.picovr.permission.SPATIAL_DATA`；
  没有仓库提交 `local.properties`、`*.jks/*.keystore/*.p12/.env`、token 或私钥；`git grep /Users/ln`
  在构建脚本/源码中零命中（仅 checker 自测夹具里的 `/Users/tester/...` 合成字符串与个别文档/脚本残留，已逐一定位）。
- **CI 旁证**：多个锁定 SHA 的 GitHub Actions 为绿（wordspace 47284046235、cloudbreath 47324622982、
  gaze-repel 47286488716、focusspace 47284061840、tracing-table 该 SHA run 成功、fitcounter 4m43s 成功、
  openstereo 47340672158 成功）。检查期间本机 `gh` 的 Boulea7 keyring token 失效且共享出口 IP 的 GitHub API
  配额被并行 agent 耗尽（403 rate limit），所有远端 SHA 均改用 `git ls-remote origin HEAD/refs/heads/main`
  权威核对，与克隆 HEAD 一致。

### 4.2 五类 recurring 阻断模式（修复时按类批量处理）

1. **Monorepo 布局与「仓库根=Gradle 根」冲突（4 仓：holovoice、neon-coaster、netsight-mr、gazedrop）**。
   这些仓的 Android 工程与 `vibelab.yaml` 都在 `android/` 子目录，仓库根是 Makefile + web/daemon/engine/docs。
   `android/vibelab.yaml` 里的 `build.working_dir: "."` 是**团队扩展键**：官方 `pico-release-cli-cn@0.1.16`
   zod 契约的 build 段只有 `repo_url/repo_visibility/commit_sha/tech_stack/ai_tool/ai_model/features/teammates`，
   CLI 会剥离 `working_dir/command/apk_path/abi/sdk/page_size_kb/spatial`，云打包器不消费它。
   团队既定解法见 `/Users/ln/Developer/Personal/vibelab-starter/docs/VIBELAB_RULES.md` 第 76 行
   （GazeDrop 先例：导出 `android/` 内容提升为根的单应用提交仓 + Git Bundle 留档，JDK17+Gradle8.13+AGP8.13.2 已验证）。
   holovoice 的提升形态已在 `/tmp/claude-takeover/cloudcheck/holovoice-viblab-submit` 端到端验证
   （BUILD SUCCESSFUL 1m14s、checker 21P/2W/0F、zipalign 通过）；netsight/gazedrop 的清单修复稿在原 `android/`
   根复验 0 FAIL。**推荐统一新建 `<repo>-vibelab` 单应用提交仓**，避免在原 monorepo 大改 CI 的
   `working-directory: android`、Makefile `cd android` 与文档目录树。
2. **构建期依赖未入库的二进制/外部工具（3 仓，各一种形态）**：
   - openstereo：33.5 MB MiDaS `.tflite` 被 `.gitignore` 的 `*.tflite` 排除，Gradle `Exec` 调 python3 从
     HuggingFace 下载——官方只保证 Gradle 与公开 Maven，python/外网模型主机均不在契约内。修复已验证：
     权重随仓 + 取反白名单 + 删 Exec，APK 字节不变。
   - holovoice：38.15 MB sherpa-onnx 静态 AAR 被 `android/app/libs/.gitignore` 的 `*.aar` 排除，
     干净克隆 `assembleRelease` 4 秒硬失败（transform 找不到 AAR）；AAR 只靠 CI 的 cache+curl 或离线脚本获取。
     修复：AAR 随提交仓入库 + 调整 `.gitignore` 与 CI 的 zero-leak audit 白名单。
   - neon-coaster：`game/dist/` 与 `android/app/src/main/assets/web/` 均被忽略，同步任务用 `onlyIf` 静默跳过，
     干净云端产出没有游戏内容的 8.4 MB 启动壳（应用全部功能依赖该 web 产物）。修复：`npm run build` 产物
     提交到 `android/app/src/main/assets/web/`，并把静默跳过改为 fail-fast 或删除同步任务。
   共同原则：**云构建的输入必须全部在锁定 commit 内或来自四个公开 Maven 源；任何「构建时下载/生成」的环节
   要么入库产物，要么改成 Gradle 内公开依赖，要么显式失败提示。**
3. **vibelab.yaml 契约漂移（4 个 monorepo 仓共 33 个 checker FAIL）**：高频问题为 slogan 超 80 码点
   （holovoice 102、neon 95、netsight 123、gazedrop 116）、标签使用复数非法键 `..._tag_utilities`
   （netsight、gazedrop）或 7 个自由文本标签（neon）或 2 个预设键（holovoice、netsight、gazedrop）、
   `category: Games` 大小写非法（neon）、`features` 写成长散文或含非法枚举 `microphone`
   （neon、holovoice）、缺 `app.landscape` 与 `app.detail_images`（4 仓全缺；现成 2560×1440 宽海报
   多为 `android/assets/banner-wide-2560x1440.png`，详情图则需把 1920×1080 素材经
   `vibelab-starter/tools/make_poster.py` 生成真截图，不能用放大占位图正式提交）。
   本报告第 5 节给出了每仓已验证的替换文案与字段块。
4. **提交元数据动作普遍未完成（19 仓共性，非构建阻断）**：所有仓 `vibelab.yaml` 的 `app.id: null`
   （fresh fork 正确状态）；正式提交需先用 `@picoxr/pico-release-cli-cn add` 或网页表单创建云草稿、
   回填数字 App ID，并在表单填写本报告核验的完整 40 位 SHA（见各仓小节）；若修复产生新 commit，
   必须以新 SHA 重新走检查与提交（云构建锁定所填 commit）。
   参赛前缀 `【PICO Space Program 参赛作品】` 建议加在 description 首行（多仓申报稿与 CONTEST_SUBMISSION_KIT
   已用），但该前缀口径尚未在当期官方表单/PDF 逐字证实，提交前以当期表单/FAQ 为准；赛事截止 2026-12-19 09:00（北京时间）。
5. **工具链与文档的小漂移（批量可选加固）**：部分仓 README/skill 写「需要 JDK 21」而云端固定 JDK 17
   （tracing-table、neon-coaster、slidespace 等；因字节码目标 ≤17 且 JDK17 实测通过，无实际风险，
   建议统一改写为「JDK 17+，云端使用 17」，防止未来 agent 加 JDK21 toolchain 或 `org.gradle.java.home`）；
   多个 CI 只跑 JDK21，建议加 JDK17 矩阵腿作为云口径门禁；部分仓 vendored checker 旧于 v1.2.3
   （lamp-letters v1.1.0、focusspace v1.2.0），建议同步；若干 actions 大版本触发 Node 20 弃用注解；
   个别文档/脚本残留本机绝对路径（gaze-repel 的 `/tmp/lamp-assets-venv`、fitcounter README 的 `--offline`
   示例、musicspace/tracespace/gaze-repel 中「尚未 push/未建仓」的过期状态说明、spatialfiles 的
   `rootProject.name="VibeLabStarter"` 模板名）。

### 4.3 对 pico-space-pro-kit / vibelab-starter 工具侧的反哺

- **checker 漏报需加固（最重要）**：`/Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_check.py`
  的 `check_forbidden`（约 1435–1441 行）外部工具扫描目前只匹配 `node/npm/npx/yarn/pnpm`，
  **不扫描 Gradle 脚本中的 `Exec/commandLine/ProcessBuilder` 调用 `python3/python` 等解释器，
  也不识别构建链路里的非 Maven 主机下载（如 huggingface.co）**——openstereo 因此在存在实质云风险时
  仍得到 PASS 26/WARN 2/FAIL 0。建议：增加对 `*.kts/*.gradle` 中 `Exec`/`commandLine`/`ProcessBuilder`
  调用任意解释器或非声明仓库主机的 FAIL（或可配置 WARN），在 `vibelab_rules.json` 增补规则与证据基准，
  然后把 checker+rules 同步到全部参赛仓的 `tools/vibelab_check.py` vendored 副本。
- **工作流取证隔离**：本次 19 agent 共享 `/tmp/claude-takeover/cloudcheck/`，spatialpuzzle 等仓遇到
  通用日志名（`build.log`、`build-jdk17.log`）被并行 agent 覆盖/截断；建议 fan-out 工作流为每个检查
  分配私有日志/产物子目录（本次各 agent 已用唯一名重跑补救）。
- **可沉淀的新工具/技能**：本次反复执行的「干净克隆 → 规定配方构建 → JDK17 保真 → 冷缓存 → checker --apk
  → zipalign/ELF → 清单契约 → SHA/CI 核对」已是稳定流水线，建议固化为 `vibelab-cloudcheck` 技能或
  `tools/cloudbuild_compat_check.py`（输入仓库 URL/SHA，输出本报告同款 JSON 记录），并把
  「monorepo 提升提交仓」「web 产物入库」「二进制随仓」做成自动预检项。

---

## 5. 每仓阻断项与修复清单

> 每仓给出：锁定提交与判定、构建/检查证据要点、阻断项（如有）、修复清单（区分【阻断修复】与
> 【提交动作/可选加固】）、非阻断观察与证据路径。14 个无阻断仓的修复数组中若有仓库特定的
> 可选项也一并列出；共性提交动作（app.id、SHA、前缀、真机验收）见第 4.2.4 与第 6 节。

### 5.1 Boulea7/wordspace-xr — 空间单词卡

- **锁定提交**：`fefa6892365ef7429782c5310be4a47334253afe`（GitHub 默认分支 main HEAD，`git ls-remote` 与只读主检出
  `/Users/ln/Developer/Personal/wordspace-xr` 干净树一致；该提交即 CI 修复提交，父提交「remove machine-specific paths」CI 曾失败）。
- **判定**：✅ 无阻断，云构建兼容通过。
- **构建证据**：干净浅克隆 `/tmp/claude-takeover/cloudcheck/wordspace-xr`，仅加 gitignored `local.properties`
  （单行 `sdk.dir=/Users/ln/Library/Android/sdk`）；规定配方 `JAVA_HOME=temurin-21 ANDROID_HOME=~/Library/Android/sdk
  ./gradlew --max-workers=2 assembleRelease` → BUILD SUCCESSFUL in 1m2s，49/49 任务；
  产物 `app/build/outputs/apk/release/app-release-unsigned.apk` = 25,848,621 B（24.65 MiB），
  sha256 `4136cdd39554b30ef552ba99c51fd0dbb2086dcee94fc7f58e0621dd1537490a`；
  JDK17（temurin-17）同命令复跑 BUILD SUCCESSFUL（compileReleaseKotlin/lintVital 重跑通过）。
- **门禁**：`zipalign -c -P 16 4`（build-tools/35.0.0）JDK17 前后均 exit 0，唯一原生库
  `lib/arm64-v8a/libandroidx.graphics.path.so` STORED、3 个 PT_LOAD 均 0x4000；
  `vibelab_check.py v1.2.3 --apk` → PASS 27 / WARN 1 / FAIL 0。
- **清单/包名**：applicationId/namespace `io.github.boulea7.wordspace`（正式 owner 包名），versionCode 1 /
  versionName 1.0 与 vibelab.yaml 一致；target/min/compileSdk 35；output-metadata 单一 SINGLE APK；
  Manifest 零权限，badging 仅自动生成的 `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`，无 INTERNET。
- **静态扫描**：`git ls-files local.properties` 空；无 jks/keystore/p12/env/secret 跟踪；
  `app/build.gradle.kts` 无 signingConfigs；gradle.properties 无 `org.gradle.java.home`；
  wrapper  exactly `gradle-8.13-bin.zip`、AGP 8.13.2（libs.versions.toml）；Java/Kotlin target 11；
  settings 用 `FAIL_ON_PROJECT_REPOS` 仅四个公开源；Gradle/KTS/properties 无 Exec/commandLine/node/npm/python；
  `git grep /Users/ln` 零命中；最大跟踪文件 `tools/fonts/NotoSansSC-VF.ttf` 17.4 MB（工具字体不打包），
  无 >50 MB 文件、无 LFS；165 个跟踪文件。
- **形态判定**：纯原生 Jetpack Compose/PICO Spatial 应用，非混合仓；唯一 Node 代码是
  `tools/spatial-lint/` 零依赖 lint（仅独立 `spatial-lint` Actions job 与可选本地 lint 调用，README 明示构建不依赖）；
  `tools/*.py` 生成的 decks TSV、商店图、图标均已提交，Gradle 不调用。
- **CI 旁证**：GitHub Actions run 47284046235（fefa689，ubuntu-24.04，JDK21，platforms;android-35 +
  build-tools;35.0.0）completed success（4m13s），跑 testDebugUnitTest + assembleRelease + spatial-lint strict +
  deck TSV 一致性。
- **修复清单**：无文件级修复。
- **提交时动作（非缺陷）**：`vibelab.yaml` 的 `app.id: null` 与 `build.commit_sha` 注释占位是设计状态；
  正式提交用当时远端 HEAD（今日核验值 `fefa6892…53afe`，提交前再 `git ls-remote` 确认）；
  不要为了钉 SHA 去改 yaml（那本身会产生新 commit）。残留说明：本地构建复用了热 `~/.gradle` 缓存，
  冷环境风险由绿色 fresh-ubuntu CI 与 JDK17 运行覆盖。证据：`/tmp/claude-takeover/cloudcheck/` 下
  `build-release.log`、`build-release-jdk17.log`、`checker2.log`、`vibelab-req-full.txt`、`actions.html`、`apk-inspect/`。

### 5.2 Boulea7/cloudbreath-xr — 云息

- **锁定提交**：`a132f5a639aa9db0c70f3a9a628ecb49bf0b5d9e`（main，PUBLIC，pushedAt 2026-12-04T11:22:19Z）。
- **判定**：✅ 无阻断。
- **构建证据**：深度 1 干净克隆 `/tmp/claude-takeover/cloudcheck/cloudbreath-xr`；规定配方
  `./gradlew --max-workers=2 assembleRelease` → BUILD SUCCESSFUL in 18s，44/44 任务；
  APK `app-release-unsigned.apk` = 26,764,065 B（25.52 MiB）；badging：
  `io.github.boulea7.cloudbreath` vc1 vn0.1.0，compile/target 35，arm64-v8a，label「云息」。
  额外保真三连：① 空 `GRADLE_USER_HOME=/tmp/claude-takeover/gradle-home-cold` 冷下载 Gradle 8.13 与全部依赖
  （含 com.pico.spatial 6.3.4 全套）→ SUCCESS 3m49s 零解析错误；② 移走 build 后 JDK17 冷 home 重建 → SUCCESS 41s；
  ③ 删除 local.properties 仅靠 `ANDROID_HOME/ANDROID_SDK_ROOT` → SUCCESS。
- **门禁**：starter checker v1.2.3 → PASS 26 / WARN 1 / FAIL 0；仓内 `tools/vibelab_check.py --apk`
  （CI 同款）→ PASS 25 / WARN 1 / FAIL 0；唯一 WARN 为模拟 local.properties。
  16KB 三方式验证（35.0.0 与 37.0.0 zipalign 均成功；checker ELF PASS；独立解析唯一
  `libandroidx.graphics.path.so` 10,096 B，3×PT_LOAD=0x4000，STORED）。
- **清单**：字段长度全部独立复核（name 14/50、slogan 39/80、description 749/1000、version.notes 571/1000、
  review_notes 670/1000）；tags 恰好 1 个预设键 `vibelab_server_vibe_app_tag_social_lifestyle`；
  category=application、tech_stack=android_spatial、ai_tool='Claude Code'、features=['controller_support']；
  8 张商店图（icon 1024²、poster+6 detail 2560×1440）尺寸/格式/体积全过（最大 295 KiB）；方赛海报齐备；
  description 首行有 Space Program 前缀；无占位残留。
- **CI/测试**：Actions run 47324622982（a132f5a，ubuntu-latest，Temurin JDK17，Python3.12+pyyaml/pillow，
  platform-35/build-tools 35.0.0）11 步全绿，含 cloud-equivalent release 构建、checker --apk、tools 单测；
  干净克隆内 `python3 -I -m unittest discover -s tools` → 39 tests OK。
- **修复清单**：无文件级修复。
- **非阻断观察**：README 约 155–158 行的可选手动 lint 引用 `node ../pico-space-pro-kit/tools/spatial-lint/cli.mjs`，
  Node 不被任何 Gradle 任务或 CI 调用；`.github/workflows/ci.yml:61` artifact 名仍为
  `vibelab-starter-release-apk`（cosmetic）；`vibelab.yaml` 头 1–16 行仍自称 "THIS IS A TEMPLATE MANIFEST"
  但值全真实、占位扫描干净（注释对 CLI 惰性）；description 首行参赛前缀口径待对照当期表单（内容事项）；
  本地日志两条良性噪声（build-tools 37 的 SDK XML v4 警告、无 NDK 时无法 strip 10 KB 预构建 so）。
  提交时填仓库 URL + SHA `a132f5a6…5d9e`，`app.id=null` 走 CLI/表单回填。

### 5.3 Boulea7/gaze-repel-xr — 眼神退退退

- **锁定提交**：`823e8aafe9beedcb1eab47d86b3a55485ff8ca20`（main；CI run 47286488716 在该 SHA 全绿）。
- **判定**：✅ 无阻断；有 6 项非阻断修复/加固建议（其中 2 项是最新提交想清除的本机路径残留）。
- **构建证据**：干净副本 `/tmp/claude-takeover/cloudcheck/gaze-repel-xr`；规定配方 → BUILD SUCCESSFUL 17s，
  44/44；APK = 26,767,059 B（25.53 MiB），sha256 `1301e6b1cc19478bf5093496264f0e0f8724f84606bdccf20ebe8055cf3dc463`；
  JDK17（temurin-17.0.21）干净重建 SUCCESS 18s 且 APK sha256 完全一致；
  上游 CI run 47286488716（823e8aa，ubuntu+JDK17）assembleRelease 2m11s 成功、checker zipalign/ELF PASS、APK artifact 上传。
- **门禁**：规定 checker v1.2.3 → PASS 27 / WARN 1 / FAIL 0；仓内 v1.1.0 checker 同样 pass（26/1/0）；
  zipalign 35/37 均 exit 0；唯一 so 对齐达标；badging `io.github.boulea7.gazerepel` vc1 vn0.1.0
  label「眼神退退退」，target/compile 35，arm64-v8a，launchable `platform.LaunchActivity`；
  仅自动生成权限，无 INTERNET（纯离线声明一致）。
- **路径扫描**：构建脚本/源码/配置零本机绝对路径；仅 4 处可选物料工具/文档残留 `/tmp/lamp-assets-venv`
  （不在 Gradle 云路径，9 张 store 物料与 17 张 screens PNG 均已提交且媒体项全 PASS）；
  `docs/ROADSHOW.md:92` 命中是源码相对路径子串误报。
- **修复清单**（均非云构建阻断）：
  1. `tools/make_poster.py:25`（模块 docstring 用法示例）与 `:64`（Pillow 缺失时 stderr 报错）硬编码
     `/tmp/lamp-assets-venv/bin/python`；删除该示例，统一改为脚本内已给出的可移植命令
     `uv run --with pillow python tools/make_poster.py` 或仓库内 `.venv` 说明。副本路径
     `/tmp/claude-takeover/cloudcheck/gaze-repel-xr/tools/make_poster.py`。
  2. `README.md:123` 与 `store/README.md:74` 同样引用 `/tmp/lamp-assets-venv/bin/python tools/make_poster.py`，
     一并替换为 `uv run --with pillow`，避免新机器上 Agent/开发者按文档调用不存在的路径。
  3. `README.md` 约 138 行发布状态过期：仍写「代码提交在本地 main、按任务纪律未 push、需仓库所有者创建公开仓库
     Boulea7/gaze-repel-xr 并推送」；实际公开仓库已存在、main 最新即 823e8aa、CI 绿。更新为已发布/CI 绿状态，
     记录 SHA 与 Vibe Lab 提交入口。
  4. `vibelab.yaml` 的 `app.id: null`：提交前由 `@picoxr/pico-release-cli-cn add` 或网页表单创建云草稿后回填
     数字 App ID；头注释自述 description 首行【PICO Space Program 参赛作品】前缀位置需对照当期表单/FAQ 再确认
     （人工提交动作，非构建修复）。另建议把团队扩展键 `build.command: "./gradlew assembleDebug testDebugUnitTest"`
     明确标注为 CI/测试入口（`.github/workflows/ci.yml` 实际跑 assembleRelease + checker），官方云打包在根执行
     `./gradlew assembleRelease`，而 `build.apk_path` 指向 release 未签名包；checker 1.2.3 对该 manifest PASS，
     非阻断，仅防 Agent 误读入口。
  5. （可选）`.github/workflows/ci.yml` 的 `actions/checkout@v4`、`setup-python@v5`、`upload-artifact@v4`、
     `gradle/actions/setup-gradle@v4` 在 GitHub 上触发 Node 20 弃用注解（被强制 Node 24）；不影响云打包，
     下次维护升级到 Node24 目标的 action 大版本即可消除 CI 警告。
- **证据**：`/tmp/claude-takeover/cloudcheck/gaze-build-jdk21.log`、`gaze-build-jdk17.log`、
  `gaze-check-final.json`、`gaze-check-final-jdk17.json`、`gaze-check-prescribed.txt`、
  `gaze-check-repolocal.json`、`gaze-ci-run.log`、`gaze-apk-jdk21.apk`。

### 5.4 Boulea7/lamp-letters-xr — 灯下回信

- **锁定提交**：`79bd0426f2c7e677de61cb4eec14e32b468d9fa4`（main；克隆 HEAD 与本地主检出一致；
  该 HEAD 刚清理过 soak 清单与测试夹具中的本机路径）。
- **判定**：✅ 无阻断。
- **构建证据**：干净浅克隆 `/tmp/claude-takeover/cloudcheck/lamp-letters-xr`，tracked 工作树 0 改动；
  规定配方 → BUILD SUCCESSFUL（44 tasks），日志 `/tmp/claude-takeover/cloudcheck/build.log`；
  APK = 41,185,353 B（39.28 MiB），sha256 `4afae210b113ccf6c00f498eeda9ad21338de8fb6d5d4a0450e72fe674501a86`；
  JDK17（17.0.21）移走 local.properties 条件下 `clean assembleRelease` → SUCCESS（`build-jdk17.log`），
  APK 与 JDK21 产物 sha256 完全相同；也证明不依赖 local.properties。
- **门禁**：starter checker v1.2.3 `--apk` → PASS 24 / WARN 1 / FAIL 0（`check-apk.json/txt`）；
  仓内自带 checker v1.1.0（rules 也旧）带 `--apk` → PASS 23 / WARN 1 / FAIL 0（即 CI 门禁为绿）；
  zipalign 35/37 均 RC=0；唯一 so `libandroidx.graphics.path.so` 3×PT_LOAD=0x4000；
  badging `io.github.boulea7.lampletters` vn0.1.0 label「灯下回信」，target 35，arm64-v8a。
- **静态扫描**：tracked 文本无 `/Users/<name>`、`/home/<name>`、`/private/tmp`、`/Volumes` 绝对路径；
  无 mavenLocal/私源/凭据；release 签名仅在 `app/build.gradle.kts:41-43` 由
  `-Pvibelab.localDebugSigning=true` 条件挂 debug，默认不挂；公开仓库连通性实测（PICO BOM 6.3.4 pom 200、
  AGP 8.13.2 pom 200、kotlin-stdlib 2.1.20 pom 200、gradle-8.13 zip 官方跳转正常）；
  最大跟踪文件 `app/src/main/assets/fonts/NotoSerifSC.ttf` 约 24.5 MB、`tools/fonts/NotoSansSC-VF.ttf` 约 17 MB，
  均低于 GitHub 50/100 MB 阈值。
- **修复清单**：无阻断修复。可选文件级打磨：
  1. `app/src/main/kotlin/io/github/boulea7/lampletters/core/store/LampFileStore.kt:24` 是 release 编译唯一
     Kotlin 警告——`target.parentFile` 为可空 `File?` 接收者却直接调 `.toPath()`（第 22 行已用
     `target.parentFile?.mkdirs()`）；建议改为 `val dir = target.parentFile ?: error("...")`，
     再 `dir.mkdirs()` 与 `Files.createTempFile(dir.toPath(), ...)`，消除警告。
  2. 建议把仓内 `tools/vibelab_check.py` 与 `tools/vibelab_rules.json` 同步到 starter v1.2.3，
     以获得 APK 时效/更严 16KB 与 JSON 契约检查（非阻断维护项）。
  3. 提交动作：`app.id: null` 走 CLI 绑定；对照当期赛规表单复核 description 首行前缀（yaml 注释自标未逐字证实）。
- **未验证项**：`gh run list` 遭遇 API 403 速率限制，未直接核对远端 CI；但已按 ci.yml 等价步骤
  （JDK17、assembleRelease、仓 checker --apk、Python 测试除外）复现成功；构建复用本机热缓存，
  未做完全空 home 冷构建（所有声明地址实测公开可达且双 JDK 字节一致，冷风险极低）。

### 5.5 Boulea7/meme-museum-xr — 梗博物馆（Web+Android 混合）

- **锁定提交**：`b3c71c7bac1fc387ceeab980db2210a07da4c45c`（origin/HEAD 一致）。
- **判定**：✅ 无阻断；混合仓的「Node 产物入库」契约已正确满足。
- **构建证据**：干净克隆 `/tmp/claude-takeover/cloudcheck/meme-museum-xr`；规定配方 JDK21
  `./gradlew --max-workers=2 assembleRelease` → SUCCESS 19s（`meme-build-jdk21.log`）；
  JDK17 `clean assembleRelease` → SUCCESS 18s（`meme-build-jdk17.log`）；
  移除 local.properties 仅设 ANDROID_HOME → SUCCESS（`meme-build-nolocalprop.log`）；
  APK = 44,837,515 B（42.76 MiB），sha256 `5494f8adeab0087dd09d08b26fcfea678b0a6e2b0969567d8bdf9de6cbf03f1b`；
  output-metadata 单一 SINGLE；最大跟踪文件 `tools/fonts/NotoSerifSC-VF.ttf` 约 24 MB（不打包）。
- **门禁**：starter checker → PASS 27 / WARN 1 / FAIL 0（`meme-check-starter-final.log`）；
  仓内 checker `--apk` 同样 PASS 27/1/0（`meme-check-repo.log`）；zipalign 35/37 exit 0，
  唯一 so `libandroidx.graphics.path.so` 3×PT_LOAD=0x4000；媒体全部合规（icon 1024² 52 KiB；
  poster+7 detail 2560×1440 最大 491 KiB）。
- **混合入口正确性（重点）**：`app/build.gradle.kts` 注册 `syncWebAssets`（对**已跟踪** `/web` 的
  普通 Copy/Sync，排除 `*.test.*/*.map/.DS_Store`）挂到 preBuild，并经 `mergeReleaseAssets` 的
  `verifyWebAssets` 断言 `index.html、app.mjs、host.mjs、style.css、vendor/three.module.min.js、
  vendor/three.core.min.js` 存在；`/web` 下 78 个文件全部 git 跟踪；`package.json/npm test` 仅 CI/本地，
  无任何 Gradle exec/commandLine/node/python。云入口就是根 `./gradlew assembleRelease`。
- **签名闭环**：release 默认无 signingConfig 产出 unsigned；用一次性 keystore + build-tools 37 apksigner
  签副本（`/tmp/claude-takeover/cloudcheck/meme-signtest/test-signed.apk`）→ `apksigner verify` Verifies (v3)，
  签名后 `zipalign -c -P 16 4` 仍通过。AGP 8.13 unsigned APK 无 META-INF/MANIFEST.MF 属正常中间态。
- **修复清单**：无需代码/配置修复；提交与可选项：
  1. `vibelab.yaml` 的 `app.id: null`：首次提交经 `pico-release-cli add` 或网页表单创建云草稿后回填数字 ID；
     checker 对 null 放行；建议提交的锁定 manifest 携带最终 app.id。
  2. 提交时粘贴 SHA `b3c71c7bac1fc387ceeab980db2210a07da4c45c` 并确认仓库名未变；
     `build.repo_url` 已正确为 `https://github.com/Boulea7/meme-museum-xr`；
     若 app.id 或任何修复之后才提交，需重跑检查并提交新 40 位 SHA。
  3. 工具链/签名/混合入口均已合规，无需改动（wrapper 8.13、AGP 8.13.2、target 11、min 32、arm64-only、
     useLegacyPackaging=false）。
  4. 可选可移植性 nit：`tools/process_paintings.py:41-42` 以 `os.path.exists` 兜底探测硬编码
     `/opt/homebrew/bin/ffmpeg`；该开发期素材管线不被 Gradle/云构建调用，建议优先 `shutil.which('ffmpeg')`。
  5. `tools/test_vibelab_check.py:415,422` 的 `/opt/jdk17`、`/opt/android-sdk` 是 checker 自测夹具的合成值，
     上游 HEAD 已有「remove machine-specific path from a test fixture」清理，无需动作。
  6. **提交 QA 缺口（云构建之外）**：README 234–236 行与 review_notes 自述仍待真机/头显验收——
     控制器触觉（SpatialControllerHapticDriver + Vibrator 回退）、WebViewAssetLoader 运行时行为、
     MediaStore 文件导入导出、16KB 页设备；本次只证明构建/签名/对齐。

### 5.6 Boulea7/focusspace-xr — 专注舱

- **锁定提交**：`20d40068d983aeffcf4222d92cb78dc37a31a03c`（reset --hard origin/HEAD；api.github.com 与 gh 双重确认）。
- **判定**：✅ 无阻断。
- **构建证据**：重置干净副本 `/tmp/claude-takeover/cloudcheck/focusspace-xr`；JDK21 规定配方
  `./gradlew --max-workers=2 --console=plain assembleRelease` → SUCCESS 25s，44/44
  （`focusspace-cloudbuild.log`）；APK = 27,297,167 B（26.03 MiB），sha256
  `a821c9e58239dc4ab64cc1c437948bb6bf3295da85aa301aea75d15402511b55`；
  badging `io.github.boulea7.focusspace` vc1 vn0.1.0 label「专注舱」，min/target/compile 35，arm64-v8a；
  唯一声明权限是自动生成的 `...DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION`（无 INTERNET/危险权限）。
- **门禁**：starter checker v1.2.3 → PASS 27 / WARN 1 / FAIL 0（`focusspace-check-starter.json`、
  `focusspace-check-exact.txt`）；仓内 vendored checker v1.2.0（CI 用）同样 27/1/0；
  16KB 三方式（35.0.0 zipalign、checker 调 37.0.0、独立 ELF 解析唯一 so 3×0x4000）全过；
  一次性密钥签名副本 `apksigner verify` Verifies 且签名后 zipalign 仍过（`focusspace-sign-test/`）。
- **资产/体积**：最大跟踪文件 `tools/fonts/NotoSansSC-VF.ttf` 16.95 MiB；171 个跟踪文件共 32.4 MiB；
  GitHub 仓约 55 MB；8 张 vibelab 媒体全过（icon 54 KiB、poster 330 KiB、detail 175–232 KiB、
  square-poster 61 KiB）；`app/src/main/assets/audio` 下 11 个 ogg/wav 已打包；
  noCompress 覆盖 .bundle/.glb/.ktx/.usdz/.ogg/.wav；无 Spatial-Editor bundle 模块。
- **CI 旁证**：Actions run 47284061840（精确 SHA 20d40068，ubuntu-latest）conclusion=success，11 步全绿，
  含「Set up JDK 17 (matches Vibe Lab cloud)」、cloud-equivalent `assembleRelease --no-daemon --stacktrace`、
  checker `--apk`、Python 单测。
- **修复清单**：无必须修复项。可选：
  1. 非阻断编译警告：`app/src/main/kotlin/io/github/boulea7/focusspace/audio/SoundscapeMixer.kt:146` 与 `:267`
     两处 deprecated AudioFocus API；AGP「Unable to strip libandroidx.graphics.path.so」（本机无 NDK，
     10 KB 预构建 so 已对齐）与 SDK XML v4 本地警告均良性。
  2. 可选把仓内 vendored checker v1.2.0/rules 同步到 starter v1.2.3（APK 时效语义更新）。
  3. 提交动作：`app.id: null` 回填；表单锁定 SHA `20d40068d983aeffcf4222d92cb78dc37a31a03c`。
  检查中把副本内旧 build 目录移到 `app/build.prev-025805/`、`.gradle.prev-025805/`（仅 /tmp 内未跟踪），
  主检出与 GitHub 未改。

### 5.7 Boulea7/tracespace-xr — 轨迹空间

- **锁定提交**：`06e9153d9eae0eb35f7c020028c2e452d0d4e299`（最新提交「chore: remove machine-specific paths
  from a test fixture and store notes」已清理本机路径）。
- **判定**：✅ 无阻断；1 项注释级可选卫生修复。
- **构建证据**：副本 `/tmp/claude-takeover/cloudcheck/ts-mine/`；JDK21 `clean assembleRelease`
  → SUCCESS 17s/44 任务（`build-jdk21-clean.log`）；JDK17.0.21.1（`./gradlew --version` 确认 Launcher/Daemon
  17.0.21.1，无 org.gradle.java.home）`clean assembleRelease` → SUCCESS 24s（`build-jdk17-clean.log`）；
  移走 local.properties 仅 ANDROID_HOME → SUCCESS（`build-no-localprops.log`）；
  两版 APK 字节同一 sha256 `5a123595310ab6d4c1afa7f0e1a8f8e400f64b3901bad580f2dd41291644d39f`
  （25,712,667 B / 24.52 MiB）。
- **门禁**：starter checker v1.2.3 静态与 `--apk` 均 verdict=pass，27 PASS / 1 WARN / 0 FAIL
  （`checker-fresh.json`）；zipalign 35 exit 0 + verbose 唯一 so OK；ELF 3×0x4000；
  badging `io.github.boulea7.tracespace`，target 35，arm64-v8a；unsigned 无签名块（默认无 signingConfig）。
- **静态扫描**：`git grep` 对 `/Users/`、`/private/tmp`、`/home/` 全跟踪文件零命中；107/107 app/src 文件
  被跟踪；构建后 `git status --short` 空；最大跟踪文件 `tools/fonts/NotoSansSC-VF.ttf` 约 17 MiB。
- **构建警告（非阻断）**：`StageScene.kt:120` 1 处实验性 PICO SpatialUI API（BOM 6.3.4 预期，且 Manifest
  已配 `pico.spatial.use_experimental_api=1`）；`BundledLineArt.kt` 5 处 `quadraticBezierTo` 弃用
  （建议换 `quadraticTo`）；AGP 无法 strip 预构建 so 的良性提示。
- **修复清单**：
  1. （可选、注释-only、需在上游仓授权后落地）`vibelab.yaml` 头部 checklist 注释（14–23 行）与
     build 段注释（84–90 行）仍声称 2026-12-04 glass-round 提交是本地-only/未推送，并引用 YAML 中不存在的
     `build.commit_sha` 键；`git ls-remote origin HEAD` 已证实远端 main = `06e9153d…e299` 且包含这些提交。
     建议把注释更新为记录冻结 SHA `06e9153d9eae0eb35f7c020028c2e452d0d4e299`（网页表单用），
     或在官方 CLI schema 支持时加 CLI commit-lock 字段。不影响 YAML 解析/checker/云构建。
  2. 提交动作：`app.id: null` 回填；表单锁定上述 40 位 SHA。

### 5.8 Boulea7/spatialfiles-xr — 空间文件

- **锁定提交**：`62c56b4339dc4449502134aaaad71ae7d21a4507`（fetch + reset --hard origin/HEAD；
  `gh repo view` 确认 PUBLIC、defaultBranch=main、pushedAt 2026-12-04T08:03:16Z）。
- **判定**：✅ 无阻断（checker 2 WARN 均为环境/团队扩展字段）。
- **构建证据**：副本 `/tmp/claude-takeover/cloudcheck/spatialfiles-xr`；JDK21 先 clean 再
  `./gradlew --max-workers=2 assembleRelease` → SUCCESS（44 tasks，43 executed，`/tmp/claude-takeover/sp-check-run/build-jdk21.log`）；
  最强保真：JDK17.0.21 + 全新空 `GRADLE_USER_HOME=/tmp/claude-takeover/sp-check-run/gradle-home-jdk17-cold`，
  wrapper 重下 Gradle 8.13，`clean assembleRelease` → SUCCESS 2m20s，PICO BOM 6.3.4 等冷解析成功
  （`build-jdk17-cold.log`）；移走 local.properties 仅环境变量构建 RC=0（`build-nolocalprops.log`）。
  APK = 25,725,935 B（24.53 MiB），JDK17 冷产物 sha256
  `e7eec5aad729f424e5c07113c10c5790c0bfbb19133ca5cb12279f180de20287`（两次字节数一致）；
  badging `io.github.boulea7.spatialfiles` vc1 vn1.0.0，compile/target 35，launchable `platform.LaunchActivity`，
  权限仅自动生成项（无 INTERNET，与隐私声明一致）。
- **门禁**：starter checker v1.2.3 → PASS 24 / WARN 2 / FAIL 0（`checker-starter.json`；带新 APK 复跑
  `checker-my-apk.json`、`checker-jdk17-cold.json` 同结果）；仓内 checker（CI 命令，带 `--apk` release）
  同样 24/2/0；zipalign 35/37 均成功，唯一 so 10,096 B ELF64 AArch64、3×0x4000、STORED；
  一次性密钥签名 v3 Verified（`/tmp/claude-takeover/sp-check-run/test-signed.apk`）。
- **静态扫描**：跟踪文件无 `/Users/`、`/home/`、`/Volumes/`；settings 仅四个公开源 + FAIL_ON_PROJECT_REPOS；
  所有 kts/gradle 无 Exec/commandLine/ProcessBuilder/node/npm/python；无 package.json/web 目录（纯原生）；
  gradle.properties 仅 4 行无 java.home；无 .gitmodules/LFS；171 跟踪文件约 27 MB，最大
  `tools/fonts/NotoSansSC-VF.ttf` 17.8 MB；vibelab 媒体全合规（icon 61 KiB、poster 313 KiB、detail 167–227 KiB）。
  `CredentialCipher.kt`/`SpatialTokens.kt` 是加密工具与 UI 令牌，无硬编码秘密。
- **WARN 说明**：① 模拟副本 local.properties（gitignored，云端无）；② `vibelab.yaml:79` 团队扩展
  `build.command: "./gradlew assembleDebug"` 与 `:82 build.apk_path` 指向 debug 包，是团队本地 debug 验收闸门
  （注释 80–81 已说明云走 release）；裸 checker 因 debug APK 不存在出 1 条 WARN，随后回退 release unsigned 完成 APK 检查；
  官方 CLI 剥离这些扩展键，CI 显式传 `--apk` release 路径，对云构建零影响。
- **修复清单**：无阻断修复。可选打磨：
  1. 若希望裸跑 starter checker 也零 WARN，可把 `vibelab.yaml` 两个扩展字段对齐为
     `./gradlew assembleRelease` 与 `app/build/outputs/apk/release/app-release-unsigned.apk`（或本地先 assembleDebug）。
  2. 纯 cosmetic：`settings.gradle.kts:29` `rootProject.name` 仍为模板名 `"VibeLabStarter"`，
     不影响 applicationId/APK 名/云构建，可改为 `SpatialFiles`。
  3. 提交动作：`vibelab.yaml:19 app.id: null` 由 CLI add 回写；表单填仓库 URL 与 SHA
     `62c56b4339dc4449502134aaaad71ae7d21a4507`。本地日志 SDK XML v4 警告来自本机 build-tools 37，云端镜像匹配。

### 5.9 Boulea7/tracing-table-xr — 追踪桌

- **锁定提交**：`86f5061c96bb61d6fc89a9aaade5aaa2ea94ed0b`（gh + git fetch 双确认 main；
  前序失败提交 6ea99bb2 已由 befb4e17 与 86f5061 修复）。
- **判定**：✅ 无阻断；有 1 个提交前需在平台侧确认的包名唯一性事项。
- **构建证据**：副本 `/tmp/claude-takeover/cloudcheck/tracing-table-xr`（fetch + reset --hard origin/HEAD；
  仅加 sdk.dir-only local.properties）；JDK21 `assembleRelease` → SUCCESS（49 tasks，46s）；
  JDK17 `clean assembleRelease` → SUCCESS（50 tasks，1m11s）；全新空 GRADLE_USER_HOME JDK17 clean →
  SUCCESS 4m19s（冷解析 PICO BOM 6.3.4 全套）；三个 APK 字节同一 sha256
  `7bb13ca01740aa95104942fe0f80b52acb00643528e4bfa49a8d52cb0edee4cd`
  （24,846,035 B / 23.70 MiB）。
- **门禁**：starter checker v1.2.3 静态与 `--apk` 均 pass：25 PASS / 1 WARN / 0 FAIL；
  zipalign 35/37 exit 0；唯一 so `libandroidx.graphics.path.so`（stripped，STORED，3×0x4000）；
  `useLegacyPackaging=false`（`app/build.gradle.kts:24-28`）；
  badging **package=`dev.spacepro.tracing`** versionCode=3 versionName=0.1.2，min/target/compile 35，
  arm64-v8a，launchable `dev.spacepro.tracing.TracingActivity`；权限仅
  `com.picovr.permission.SPATIAL_DATA` + 自动生成权限（无 INTERNET/相机/麦克风/存储）。
- **测试/CI**：JDK17 下 `:app:testDebugUnitTest` 27/27 通过（6 类：TraceGeometry 9、TraceConsoleLogic 5、
  TraceCountdown 5、TraceReticle 3、TraceSceneGeometry 2、TraceSoak 3，0 失败/错误/跳过）；
  GitHub Actions CI 在精确 SHA 86f5061（2026-12-04T11:21:36Z push，ubuntu-24.04，Temurin JDK21，
  装 platform-35 + build-tools 35.0.0，跑 testDebugUnitTest + assembleRelease）conclusion=success。
- **资产/体积**：媒体全过（icon-1024.png 564 KiB、poster 162 KiB、5 张 detail 约 0.2 MiB）；
  最大跟踪文件 `store/icon-layers/layer-0.png` 仅 0.64 MiB。
- **修复清单**：无云构建代码修复。提交/文档事项：
  1. **包名唯一性（提交前平台侧确认）**：`applicationId/namespace='dev.spacepro.tracing'` 是从
     pico-space-pro-kit examples/tracing-table 继承的刻意非模板包名，与本批其余 18 仓的 `io.github.boulea7.*`
     不同且在批次内唯一；包名首次提交后不可变，首次 Vibe Lab 提交前需确认 Boulea7 名下平台无已存在的
     同包名应用/草稿。只读手段无法核实平台侧占用。
  2. `vibelab.yaml:27 app.id: null`（CLI add 分配）且未写 commit_sha；网页提交粘贴完整 SHA
     `86f5061c96bb61d6fc89a9aaade5aaa2ea94ed0b`。`vibelab.yaml:17-22` 头注释部分过期
     （仓已公开、PRIVACY.md 完整，含发布者 Boulea7、生效日 2026-12-04、GitHub-Issues 联系）；
     store-questionnaire 字段（法人实体、已验证联系邮箱、公开 HTTPS 隐私 URL、年龄分级）与仓外 release 签名
     仍是所有者任务（README:99、docs/SOAK_CHECKLIST.md）。
  3. 文档口径加固：README:10、53、122 让本地/agent 用 JDK 21，而云端固定 JDK 17；因目标 JVM 11 且
     JDK17 冷构建复现同一 APK，安全；建议改写为「JDK 17+（云端 17；Temurin 17 与 21 均验证）」，
     防止未来加 JDK21 toolchain 或 org.gradle.java.home。
  4. 验证边界：`app/src/androidTest/.../TracingDeviceTest.kt` 3 个仪器测试、真机 Plane 追踪/三角精度、
     第二个 WindowContainer 同步、PICO 签名 release 包未执行（无 headset/adb），属所有者验收项。

### 5.10 Boulea7/photospace-xr — 空间相册

- **锁定提交**：`7cccef720512d7416dbca46a5f8ba596fd2a61ee`（gh 确认默认分支 main tip，
  committed 2026-12-04T08:48:56Z；检查副本 `/tmp/claude-takeover/cloudcheck/photospace-xr`）。
- **判定**：✅ 无阻断。
- **构建证据**：仅加 sdk.dir-only gitignored `local.properties`（`.gitignore:4`，`git ls-files` 空）；
  JDK21 规定配方 → SUCCESS 27s/44 任务（`/tmp/claude-takeover/cloudcheck/ps-build-release.log`）；
  JDK17 `clean assembleRelease` → SUCCESS 23s/44（`ps-build-jdk17-clean.log`），再生同一 34,409,357 B APK
  （32.82 MiB）；checker v1.2.3 `--apk --json` → PASS 26 / WARN 1 / FAIL 0（`ps-check-apk.txt/json`），
  唯一 WARN 为模拟 local.properties。
- **门禁**：badging `io.github.boulea7.photospace` vc1 vn0.1.0 label「空间相册」，compile/target 35、min 32，
  arm64-v8a；`zipalign -c -P 16 4` exit 0 且 verbose 报告**全部 3 个 .so** `(OK)`：
  `libandroidx.graphics.path.so`、`libtensorflowlite_jni.so`、`libtensorflowlite_gpu_jni.so`；
  独立 ELF 解析三者所有 PT_LOAD `p_align=0x4000`；checker native check PASS。
- **依赖与工具卫生**：settings 仅 google/mavenCentral/gradlePluginPortal/公开 PICO Volcengine；
  实测 `com.pico.spatial:bom:6.3.4` pom 200、`com.google.ai.edge.litert:litert:1.4.2` 与
  `litert-gpu:1.4.2` pom 在 dl.google.com 200（LiteRT 1.4.2 不在 Maven Central 属预期，google() 已声明且为允许源）；
  所有 .kts/.gradle 无 Exec/ProcessBuilder/Runtime/getenv/mavenLocal；根无 package.json；
  `tools/spatial-lint` Node 工具仅 CI 的 Node22 job 调用；无 C/C++/CMake/ndkVersion（3 个 so 均来自 AAR）。
- **模型权重处理（安全）**：`.gitignore` 排除 `app/src/main/assets/models/*.tflite`（MiDaS 权重由
  `tools/prepare_model.py` 复现）；干净克隆中 `syncBundledDepthModel` Copy 任务 `NO-SOURCE`，
  app 回退确定性 QuickCPU 深度，云构建无需下载模型或 Python 步骤——与 openstereo 的关键差异正在于此
  （photospace 把模型做成可选且有代码回退，且没有 Gradle Exec 下载门禁）。
- **路径扫描**：`git grep /Users/<name>` 仅命中 `tools/test_vibelab_check.py:423` 的合成夹具
  `sdk.dir=/Users/tester/Library/Android/sdk`；构建后 git status 干净。
- **修复清单**：无文件级修复。提交/边界事项：`app.id: null` 为文档记载的 fresh-fork 约定
  （vibelab-starter/vibelab.yaml:19-20 注释 + VIBELAB_RULES.md:192 列 app.id 可选）；
  提交填 SHA `7cccef72…a61ee`；真机验收缺口（MR Stage 平面锚定、30 分钟 Space Pro 浸泡、
  MiDaS 端侧后端/时延、真实视频与法人信息）见仓内 docs/ROADSHOW.md、docs/SOAK_CHECKLIST.md，
  影响产品验证不影响云构建。本地日志 SDK XML v4 与无法 strip so 为本机工具链噪声。

### 5.11 Boulea7/fitcounter-xr — FitCounter 健身计数

- **锁定提交**：`44353c1a2fb6eb1eb1f462040b7d750e5c0e25680`（`git ls-remote --symref` 确认 refs/heads/main 与 HEAD
  均指向该 SHA；`gh run list` 显示该提交 CI completed/success，4m43s，ubuntu-24.04 + Temurin JDK21，
  含 `:app:assembleRelease` 与 assembleDebugAndroidTest）。
- **判定**：✅ 无阻断；1 项文档示例加固。
- **构建证据（四连验证）**：干净 depth-1 克隆 `/tmp/claude-takeover/cloudcheck/fitcounter-xr`，
  仅创建 sdk.dir-only local.properties，构建后 `git status --short` 空：
  1. JDK21 规定配方 `./gradlew --max-workers=2 assembleRelease` → SUCCESS，49 tasks 全执行（`build-release.log`）；
  2. JDK17.0.21.1 `clean assembleRelease` → SUCCESS 1m13s（`build-jdk17.log`）；
  3. 全新空 `GRADLE_USER_HOME=/tmp/claude-takeover/ghome-cold` + `--no-daemon` 冷启动 → Gradle 8.13 重下、
     全套依赖（含 PICO BOM 6.3.4 与传递 ui-text 2.2.3）公开解析，缓存 1.2 GB，SUCCESS 3m55s（`build-cold.log`）；
  4. 移走 local.properties 仅设 ANDROID_HOME/ANDROID_SDK_ROOT → SUCCESS。
  APK = 25,954,363 B（24.75 MiB），sha256
  `51878a06b2cce6a49cb204a55171917d7b4d110de36771511127ad1ec45337d2`；
  该哈希与 JDK17 产物、JDK21 产物、只读主检出 `/Users/ln/Developer/Personal/fitcounter-xr`（同 SHA、干净树）
  内 2026-12-04 18:46 构建的 APK 完全一致——跨 JDK 与机器副本确定性可复现。
- **门禁**：starter checker `--apk` → PASS 27 / WARN 1 / FAIL 0；仓内 `tools/vibelab_check.py` 与
  `vibelab_rules.json` 同 starter 逐字节相同（sha256 一致），仓内副本（CI 跑法）同为 27/1/0；
  不带 `--apk` 时 23/2/0（缺 APK 的 WARN 构建后消失）；zipalign 37.0.0 与 35.0.0 均 RC=0；
  唯一 so 10,096 B ELF、3×0x4000；badging `io.github.boulea7.fitcounter` vc1 vn1.0
  label「FitCounter 健身计数」，compile/target 35，launchable `platform.FitActivity`；
  Manifest 零权限、单一 Application/MAIN-LAUNCHER，含 PICO 实验 API 与 R1001 三层图标 meta-data。
- **清单**：tags 恰好 1 个预设键 `vibelab_server_vibe_app_tag_social_lifestyle`；7 张 detail 图与
  icon/poster/square-poster 尺寸体积全过；description 首行 Space Program 前缀；无 TODO/占位。
- **签名闭环**：仓内无任何 signingConfig/keystore；在 `/tmp/claude-takeover/sign-test` 用一次性密钥
  `apksigner sign` 成功、`verify` Verifies（v3），签名后补齐 META-INF 与签名块，平台重签链路可行。
- **静态扫描**：wrapper 8.13（jar 43,705 B 跟踪、gradlew 100755）；AGP 8.13.2/Kotlin 2.1.20；
  target 11、无 toolchain、无 java.home；settings 三公开源冷解析成功；无 mavenLocal/凭据；
  唯一 package.json 在 `tools/spatial-lint`（零依赖 Node 门禁，仅 CI Node22 作业，不属 assembleRelease）；
  7 个提示音 WAV、商店 JPG、17 张截图等生成产物均已提交；最大跟踪文件 `tools/fonts/NotoSansSC-VF.ttf` 17 MB。
- **修复清单**：
  1. （非阻断、可选文档加固，唯一可改进项）`README.md:101` 的 release 示例为
     `./gradlew --offline :app:assembleRelease`。`--offline` 只在本机 Gradle 缓存预热时可用；
     干净克隆/云端冷缓存（本次实测需下载约 1.2 GB）会因无法解析依赖失败，无背景 Agent/开发者照做可能误判仓库损坏。
     建议改为 `./gradlew :app:assembleRelease`，或注明 `--offline` 仅限缓存就绪的本机；
     与 `vibelab.yaml:82 build.command: "./gradlew assembleRelease"`（云端实际入口，已验证）保持一致。
     无需改任何 Gradle 脚本或源码。
  2. 提交动作：`vibelab.yaml:16 app.id: null` 首次提交正确取值；正式提交填仓库地址与完整 SHA
     `44353c1a2fb6eb1eb1f462040b7d750e5c0e25680`；平台分配 app id 后后续更新必须沿用包名
     `io.github.boulea7.fitcounter`（官方明确改包名视为另一个应用、已安装用户收不到更新）。
     包名与 PICO 线上已有应用的唯一性无法只读核实（GitHub API 未认证限流），需提交者在表单侧确认。
  3. 可选加固：`.github/workflows/ci.yml` android 作业仅 JDK21，可增加 JDK17 矩阵腿与云基线对齐
     （本机已用 JDK17 clean 构建出字节相同 APK，风险极低）。

### 5.12 Boulea7/spatialpuzzle-xr — 空间拼图

- **锁定提交**：`456b2f8748cb9a46782041911817547577ba385a`（depth-1 克隆 HEAD = `git ls-remote refs/heads/main`；
  PUBLIC，pushedAt 2026-12-04T11:52:20Z）。
- **判定**：✅ 无阻断。
- **构建证据**：克隆 `/tmp/claude-takeover/cloudcheck/spatialpuzzle-xr`；仅加 gitignored local.properties；
  JDK21 规定配方 → SUCCESS exit 0（44 tasks，约 23–26s 暖缓存），唯一产物 release unsigned APK；
  JDK17.0.21 `clean assembleRelease` → SUCCESS 30s（`sp-jdk17-clean-verify.log`）；
  全新空 `GRADLE_USER_HOME=/tmp/claude-takeover/cloudcheck/gh-cold-sp`（1.1 GB）JDK21 `--no-daemon clean
  assembleRelease` → SUCCESS 4m17s（`sp-cold-jdk21.log`），冷缓存含 PICO BOM 6.3.4 全套；
  APK = 28,798,229 B（27.46 MiB），sha256
  `1731564da0558048bf83432e30a2d84bb19a1d2895a4f52c693b67f8f144d647`，三次构建字节一致
  （留存 `apk-jdk21.apk`、`apk-cold-jdk21.apk`）。
- **门禁**：starter checker `--apk` → verdict pass，24 PASS / 1 WARN / 0 FAIL（`vibelab-check-cold.json`）；
  仓内 `tools/vibelab_check.py` 与 `vibelab_rules.json` 和 starter 副本 `cmp` 逐字节相同；
  zipalign 35 exit 0、checker 调 37 也 PASS；唯一 so `libandroidx.graphics.path.so` ELF64、3×PT_LOAD=0x4000；
  badging `io.github.boulea7.spatialpuzzle` vc1 vn0.1.0 label「空间拼图」，compile/target 35、min 32，
  arm64-v8a，launchable `platform.PuzzleActivity`；APK 无 v1 签名（默认无 signingConfig，debug 签名仅
  `-Pvibelab.localDebugSigning=true` 开启）。
- **Manifest/资产**：Manifest 声明零 `android.permission.*`（显式 `tools:node=remove` 去掉
  DYNAMIC_RECEIVER 权限节点），`allowBackup=false`，含 MainPlanarWindow/puzzle_gallery 的 PICO 窗口容器
  meta-data 与 yaml 一致；APK 内含 14 个已提交 gallery JPEG、gallery.json、9 个 ogg/wav 与法律文档；
  6 张商店图（icon 1024²、poster+4 detail 2560×1440、square poster）尺寸合规。
- **形态判定**：纯原生 Android Spatial Compose，**不是** web+android 混合（与 neon/netsight/gazedrop/holovoice 不同）；
  yaml build 块（working_dir '.'、command `./gradlew assembleRelease`、apk_path release unsigned）与 README
  本地构建节给出同一云入口；无 package.json/web 树。
- **修复清单**：无。非阻断 nit：`app/src/main/kotlin/io/github/boulea7/spatialpuzzle/ui/PiecePainter.kt:97`
  `Path.computeBounds(RectF, boolean)` 弃用警告（不失败；lint abortOnError=false、checkReleaseBuilds=false）；
  本机 SDK XML v4 警告与云端镜像无关。
- **取证备注（工作流侧）**：`/tmp/claude-takeover/cloudcheck` 是约 16 个并行 checkout 共享工作区，
  通用名 `build.log`/`build-jdk17.log` 曾被并发 agent 同名覆盖；已用唯一名重跑并保留 APK 副本。
  `gh run list` 因 Boulea7 keyring token 无效 + 共享 API 配额 403 未取到 CI，SHA 经 git 协议权威核对；
  仓 ci.yml（ubuntu-24.04、JDK21、platform-35/build-tools 35.0.0）跑 testDebugUnitTest +
  assembleDebug + assembleRelease，与云入口同工具链。

### 5.13 Boulea7/musicspace-xr — 音乐空间

- **锁定提交**：`15e7779e8316efea7207dd2adb86e39d6f3ec85b`（main PUBLIC，pushedAt 2026-12-04T12:36:30Z；
  git ls-remote HEAD 与浅克隆一致）。
- **判定**：✅ 无阻断；5 项提交/加固建议（1 项提交动作 + 3 项文档/CI/警告清理 + 1 项合规确认）。
- **构建证据（三次全绿）**：干净克隆 `/tmp/claude-takeover/cloudcheck/musicspace-xr`；
  ① JDK21 规定配方 → SUCCESS（49 actionable，39s，`build-musicspace-jdk21.log`）；
  ② JDK17 `clean assembleRelease` → SUCCESS 59s（`build-musicspace-jdk17.log`）；
  ③ 最严格云模拟：JDK17 + 空 `GRADLE_USER_HOME=/tmp/claude-takeover/cloudcheck/gradle-home-fresh`
  + `--no-daemon` `clean assembleRelease` → SUCCESS 5m27s（`build-musicspace-freshhome.log`），
  新缓存 1.2 GB，Gradle 8.13 与 AGP 8.13.2/Kotlin 2.1.20/AndroidX/Compose/PICO BOM 6.3.4 全部从
  google/mavenCentral/gradlePluginPortal/公开 Volcengine 全新下载。
  三次 APK 字节恒定 34,226,445 B（32.64 MiB）；zipalign 36.0.0 与 checker 的 37.0.0 均 exit 0，
  verbose 唯一 so `libandroidx.graphics.path.so` (OK)；独立 ELF 解析 3×PT_LOAD=0x4000；
  APK 无 META-INF v1 签名（unsigned 符合平台统一签名）；APK 内含 59 个 instruments WAV/OGG
  （合计 8,135,078 B，noCompress .wav/.ogg）。
- **门禁**：规定 checker v1.2.3 与仓内 checker（CI 入口）结果一致：PASS 28 / WARN 1 / FAIL 0
  （`checker-postbuild.log`）；唯一 WARN 是模拟 local.properties；构建前裸跑的唯一 WARN 是
  apk_path 产物不存在（规则 skip_when_apk_missing=true，构建后消失）。yaml 字段/长度/正则/枚举/
  图片物料/首行前缀/占位符全过。
- **静态扫描**：Gradle 脚本无 node/npm/npx/ProcessBuilder/exec/commandLine；根无 package.json/web 目录
  （纯原生 android_spatial）；无 signingConfig/keystore；`.gitignore` 含 local.properties/*.apk/*.keystore/
  keystore.properties，`git ls-files local.properties` 空；applicationId/namespace
  `io.github.boulea7.musicspace` 非模板；Manifest 零 uses-permission（无 INTERNET/RECORD_AUDIO）；
  被跟踪内容唯一 `/Users/` 字符串是 `tools/test_vibelab_check.py:445` 夹具 `/Users/tester/Library/Android/sdk`；
  wrapper jar 43,705 B 跟踪、gradlew 100755；最大跟踪文件 `store/screens/real-score-picker-zh.png` 约 1.36 MB；
  无 LFS/.gitmodules。仓内零依赖 `tools/spatial-lint` 手动 `--strict` 扫描 112 文件 PASS 0 error 0 warning
  （仅 CI 独立 Node22 job）。
- **修复清单**：
  1. `vibelab.yaml:19`：正式在 PICO Vibe Lab 创作者平台创建/关联应用后，把 `app.id: null` 回填为平台分配的
     应用 ID；若所用 CLI profile（`vibelab_rules.json` 的 `manifest.profiles.cli_yaml_v0_1_16`）要求，
     再补 `build.commit_sha: 15e7779e8316efea7207dd2adb86e39d6f3ec85b`。属提交元数据，不影响 Gradle 云构建；
     当前 checker 对 null 放行（FAIL 0）。
  2. 文档漂移：`vibelab.yaml:5-6` 头注释、`:62` version.notes 末条与 `README.md:395` 仍写
     「本地不配置 remote、不 push；正式提交前由用户建仓、推送并回填 build.commit_sha/app.id」，
     但仓已公开在 `https://github.com/Boulea7/musicspace-xr`、main 最新即 15e7779e（pushedAt
     2026-12-04T12:36:30Z）。建议改为记录真实仓库 URL 与锁定 commit，避免后续 Agent/流程误判「尚未建仓推送」。
  3. CI 对齐：`.github/workflows/ci.yml` android job 的「Set up JDK 21 (Temurin)」步骤增加 temurin-17
     矩阵腿或单独 JDK17 `./gradlew --max-workers=2 :app:assembleRelease` 门禁，与云端 JDK17 基线对齐；
     JDK21 可保留给 Robolectric/JVM 单测路径（已实测 JDK17 空缓存成功）。
  4. 警告清理：`app/src/main/kotlin/io/github/boulea7/musicspace/midi/MidiController.kt:85,108,111`
     有 3 条 MidiManager 废弃 API 警告（`registerDeviceCallback(DeviceCallback,Handler)`、`getDevices()`、
     MidiDeviceInfo 访问）；未开 allWarningsAsErrors 不阻断；建议换非废弃等价 API 或加带理由的
     `@Suppress("DEPRECATION")`，让 release 日志零警告。
  5. 合规确认：无需为云打包修改任何 Gradle/AGP/Kotlin/JDK/SDK/NDK/对齐/签名/包名/体积/依赖项；
     唯一提交侧待办是第 1 条 app.id 回填，其余为文档漂移与 CI 镜像、警告清理类加固。

### 5.14 Boulea7/openstereo-xr — OpenStereo 开源 2D 转立体（含 1 个已验证修复的条件性阻断）

- **锁定提交**：`de8566960ac5a6eb7a2af46a4a110dd088ce2fa2`（reset --hard origin/HEAD 复核；
  上游 CI run 47340672158 在 de85669 push 上 success，ubuntu-24.04 自带 python3）。
- **判定**：构建字段 PASS（本机 JDK21/JDK17 均成功），但存在 **1 个实质云构建阻断风险**
  （构建期 python3 + HuggingFace 下载模型，违反官方「构建只跑 Gradle、不调用其他工具、依赖仅公开 Maven」
  契约；PICO 云镜像是否带 python3、能否访问 huggingface.co 均无文档保证）。**文件级修复已在一次性副本
  完整验证，修复后 APK 与基线 SHA-256 逐字节相同**，落地后即可提交。
- **构建证据（修复前基线）**：副本 `/tmp/claude-takeover/cloudcheck/openstereo-xr`；JDK21
  `clean` + `./gradlew --max-workers=2 assembleRelease`（--console=plain）→ SUCCESS（50 任务中 49 executed），
  clean 后 `prepareDepthModel` 重新从 HuggingFace 拉取 33,507,904 B 模型并校验；JDK17 同样 SUCCESS；
  三次基线 APK（JDK21、JDK17、修复验证）sha256 均为
  `da2d6cc56662874e46b0db6aea216e8f658ddf1e06272f76a1db9422a6c2e240`（66,303,149 B / 63.23 MiB）。
- **门禁**：checker v1.2.3 静态与 `--json` 两次均 verdict=pass、26 PASS / 2 WARN / 0 FAIL；
  两条 WARN 为模拟 local.properties 与 APK 63.2 MiB 超 50 MiB 警告线（未超 100 MiB 硬限；
  规则 JSON 标注 Vibe Lab APK 体积上限 not_in_official_vibelab_docs）；
  zipalign 35/37 ` -c -P 16 4` 均 exit 0；APK 内 3 个 so
  （`libandroidx.graphics.path.so`、`libtensorflowlite_gpu_jni.so`、`libtensorflowlite_jni.so`）
  均 ELF64 AArch64、STORED、3×PT_LOAD=0x4000；APK 无签名块、build.gradle.kts 无 signingConfig，符合平台统一签名。
- **合规项**：wrapper 8.13、AGP 8.13.2、Kotlin 2.1.20、compile/target 35、min 35、Java/Kotlin 目标 11、
  无 toolchain/java.home；abiFilters arm64-v8a；useLegacyPackaging=false；applicationId
  `io.github.boulea7.openstereo` 非模板；yaml schema/物料/长度全过（tags 为
  `vibelab_server_vibe_app_tag_media_entertainment`；icon 1024²、landscape 2560×1440、7 detail 全 JPEG 合规）；
  settings 仅四公开源；无 keystore/密钥跟踪；最大跟踪文件 `store/screens/real-w1-empty-error.png` 706 KB；
  Manifest 含实验 API 与窗口 meta-data、零权限；纯原生仓（spatial-lint Node 仅 CI 独立 job）。
- **阻断项（1 个）**：`app/build.gradle.kts:103-109` 注册 `prepareDepthModel` Exec 任务并挂到 preBuild
  （`:107 commandLine("python3", "tools/prepare_model.py")`），`:44` 把 `app/build/generated/depth-assets`
  加为 assets 源；MiDaS 权重 `midas_small_256_fp16.tflite`（33,507,904 B，
  sha256 `bec9bce704789e504ec306196fcb0aabe90fd25c2b9d7db382339741950890ca`，
  HF revision `60029dd423757afaed8f7a38fb4042b105ca1f6e`）被 `.gitignore:20` `*.tflite` 排除、不入库；
  干净克隆必须由 python 脚本从 huggingface.co 下载校验。云端任一条件不满足，preBuild Exec 直接失败且无跳过开关，
  assembleRelease 硬失败（运行时 DepthProviders 的 QUICK 回退救不了构建期失败）。本机成功仅因有 python3.13
  与 HF 可达；上游 CI 成功因 ubuntu-24.04 自带 python3——均不能证明 PICO 云镜像条件。
- **修复清单**：
  1. 【阻断修复，已在 /tmp 一次性副本验证；按任务要求未推送/未改主检出，应在 Boulea7/openstereo-xr
     @de85669 开分支/PR 落地】(a) 新增提交二进制 `app/src/main/assets/midas_small_256_fp16.tflite`
     （内容取 `tools/prepare_model.py` 钉死的 33,507,904 B / 上述 SHA；许可文本已在
     `app/src/main/assets/model-licenses/MiDaS-MIT.txt`）；(b) 编辑 `app/build.gradle.kts`：
     删除 40–44 行 WP7 注释与 `sourceSets["main"].assets.srcDir(layout.buildDirectory.dir("generated/depth-assets"))`，
     删除 100–109 行 `prepareDepthModel` 的 `tasks.registering(Exec::class)` 块及
     `tasks.named("preBuild").configure { dependsOn(prepareDepthModel) }`，其余构建逻辑不动；
     (c) 编辑 `.gitignore`，在第 20 行 `*.tflite` 后加取反规则
     `!app/src/main/assets/midas_small_256_fp16.tflite`（已验证 `git add -n` 会纳入；33.5 MB 低于
     GitHub 50 MB 警告线与 100 MB 硬限）。验证结果：改后用 JDK17、**最小 PATH**
     （仅 `JAVA_HOME/bin:/usr/bin:/bin:/usr/sbin:/sbin`，不含 ~/.local/bin 的 python shim）执行
     `./gradlew --no-daemon --max-workers=2 clean assembleRelease` BUILD SUCCESSFUL，日志中
     prepareDepthModel 出现 0 次；APK 内 `assets/midas_small_256_fp16.tflite` 为 STORED、SHA 与钉值一致；
     zipalign -P16 通过；checker 仍 26/2/0；修复后 APK 与基线 SHA-256 完全相同（da2d6cc5…e240），行为不变。
  2. 【文档与 CI 一致性，同一 PR】README.md 166–177 行及 319 行附近「模型不提交、由 prepare_model.py
     从 HuggingFace 下载」改为「权重随仓提交、长度+SHA-256 固定，prepare_model.py 保留为换版/校验工具
     （支持 --source 本地档）」；`vibelab.yaml:33` description 与 `:59` version.notes 中「权重不入库、
     构建期校验、缺失自动回退」措辞改为权重随包；`.github/workflows/ci.yml:52-56` 关于 assembleRelease
     触发 prepareDepthModel 并在干净 runner 下载模型的注释更新（Gradle 任务本身无需改）；
     建议 CI 增加对 `app/src/main/assets/midas_small_256_fp16.tflite` 的 SHA-256 断言
     （仓库已有 `androidTest/OpenModelAssetTest.kt` 校验 APK 内模型哈希）。
  3. 【自检器加固，pico-space-pro-kit / vibelab-starter 工具侧】扩展
     `/Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_check.py` 的 `check_forbidden`
     （当前 1435–1441 行外部工具扫描只匹配 node/npm/npx/yarn/pnpm），对 Gradle 脚本中任何
     Exec/commandLine/ProcessBuilder 调用 python3/python 或其他解释器、以及构建任务链路里的非 Maven
     主机下载（如 huggingface.co）增加 FAIL 或可配置 WARN，并在 `tools/vibelab_rules.json` 增补规则与
     证据基准；改进后把 checker 与 rules 同步到各参赛仓 vendored 副本（openstereo 的 vendored 同为 1.2.3），
     否则这类 python 构建门禁会持续被误判 PASS。
  4. 【可选体积优化，非阻断】APK 63.2 MiB 超 checker 50 MiB 警告线但低于 100 MiB 硬限，官方未规定
     Vibe Lab APK 体积上限；若要压到 50 MiB 以下，可把
     `app/src/main/kotlin/io/github/boulea7/openstereo/depth/MonocularDepth.kt:25` 的
     `context.assets.openFd(...)` 内存映射改为 `assets.open(...)` 流式读取，并从
     `app/build.gradle.kts:22` noCompress 列表移除 tflite 允许压缩；FP16 权重近不可压，收益预计有限，
     优先级低于第 1 项。
- **证据目录**：`/tmp/claude-takeover/osxr-work/`（`build-jdk21-clean.log`、`build-jdk17-clean.log`、
  `build-fix-validate.log`、`checker-final.json`、`zipalign35.txt`、`apksigner.txt`、三个 APK）；
  官方条文 `req.html`/`req-flight.txt`。全程只读主检出与 GitHub，/tmp 副本中的修复编辑仅用于验证、未 commit。

### 5.15 Boulea7/slidespace-xr — 幻灯片空间

- **锁定提交**：`44d16e2e2021d3f06d8cb3d0fc725fbdf9283811`（main tip，2026-12-05 00:53:41 +0800，
  「fix(ui): make the bookmark panel solid so notes text no longer ghosts through」；
  副本 `/tmp/claude-takeover/cloudcheck/slidespace-xr` fetch + reset --hard origin/HEAD，跟踪树干净）。
- **判定**：✅ 无阻断。注意本仓 Java/Kotlin 目标为 **17**（本批唯一与 holovoice 同为 17 的仓），
  已用云端 JDK17 实证通过。
- **构建证据（最高保真冷构建）**：隔离全新 `GRADLE_USER_HOME=/tmp/claude-takeover/cloudcheck/gradle-home-slidespace`
  （无 ~/.gradle 缓存/init 脚本），JDK21 `./gradlew --max-workers=2 --no-daemon --console=plain clean
  assembleRelease` → SUCCESS 4m35s（50 tasks，49 executed，`slidespace-mine-cold-jdk21.log`），
  冷 home 从四公开源下载 Gradle 8.13 与全部依赖（PICO BOM 6.3.4 在新缓存中）；
  JDK17.0.21（`-Dkotlin.compiler.execution.strategy=in-process` 让 Kotlin 编译器跑在 JDK17 daemon）
  第二次 clean → SUCCESS 1m11s（`slidespace-mine-cold-jdk17.log`）；两版 APK 字节同一 sha256
  `df82fd51f7377106c1dca7da261b562a7db9de8b6115b343a4424d4446483205`（25,744,762 B / 24.55 MiB）；
  移走 local.properties 仅 ANDROID_HOME 跑 `:app:assembleRelease` → SUCCESS
  （`slidespace-mine-nolocalprops.log`）。
- **门禁**：starter checker v1.2.3 `--apk .../slidespace-mine-jdk21.apk --json` → exit 0，
  25 PASS / 1 WARN / 0 FAIL（`slidespace-mine-check-freshapk.json`；静态 `slidespace-mine-check.json` 同）；
  唯一 WARN 为模拟 local.properties（`git ls-files local.properties` 0）；
  zipalign 35/37 对 JDK21/JDK17 APK 均 exit 0；唯一 so `libandroidx.graphics.path.so` 3×PT_LOAD=0x4000；
  output-metadata 单一 SINGLE；APK unsigned（apksigner verify exit 1、无 META-INF v1），
  `app/build.gradle.kts` 无 signingConfigs/release 签名。
- **契约矩阵**：wrapper 8.13（gradlew/gradlew.bat/jar 全跟踪）；AGP 8.13.2；compile/target 35、min 32；
  `compileOptions source/targetCompatibility=VERSION_17`、`kotlinOptions.jvmTarget='17'`，
  无 toolchain pin、无 org.gradle.java.home、无 gradle-daemon-jvm.properties（满足 ≤17）；
  单 :app 模块无 AAB/split；abiFilters arm64-v8a；useLegacyPackaging=false；
  noCompress 含 .bundle/.glb/.ktx/.usdz；applicationId/namespace `io.github.boulea7.slidespace`
  非模板；yaml 字段/枚举/数组全过，`app.id: null` 被 schema `string|number|null` 明确允许；
  8 张媒体（icon-1024.jpg、poster-2560x1440.jpg、square-poster-1024.jpg、detail-1..5.jpg）全跟踪且尺寸/体积合规；
  首行 Space Program 前缀；无占位；无 keystore/密钥/符号链接/.gitmodules；无 C/C++/ndkVersion/CMake。
- **修复清单**：无文件级修复。非阻断观察：
  1. 仓内 `tools/spatial-lint/` Node 工具仅 CI 独立 Node22 job 与文档引用，任何 Gradle/Kotlin 脚本
     无 node/npm/python/exec/commandLine，yaml build.command 恰为 `./gradlew assembleRelease`，云不需要 Node。
  2. README:216 与 ci.yml 标准化本地/CI 用 JDK21；云端固定 JDK17——本仓目标 17 且 JDK17 clean 构建证明云 parity；
     可选在 README:216 注明「云基线 JDK 17（JDK 17 即可）」减少 agent 混淆。
  3. 冷构建良性噪声：AGP「Unable to strip ... libandroidx.graphics.path.so」（本机无 NDK；预构建已对齐）
     与 `app/src/main/kotlin/io/github/boulea7/slidespace/platform/SlideActivity.kt:105`
     `onBackPressed` 弃用警告；lintVitalRelease 完成，不影响 release。
  4. 提交动作：`app.id: null` 回填；表单锁定 SHA `44d16e2e2021d3f06d8cb3d0fc725fbdf9283811`；
     真机 PDF 渲染延迟/内存、控制器/凝视手感、R1–R6 30 分钟浸泡仍按 docs/SOAK_CHECKLIST.md 由所有者验收。

### 5.16 Boulea7/holovoice-xr — HoloVoice 离线空间字幕/声纹（build=FAIL，3 阻断）

- **锁定提交**：`d0f5fece4ca41abafedc4682724575c990349aac`（检查期间 git fetch + ls-remote 复核 origin/main 未变；
  副本 `/tmp/claude-takeover/cloudcheck/holovoice-xr`；修复形态验证副本
  `/tmp/claude-takeover/cloudcheck/holovoice-viblab-submit`）。
- **判定**：❌ **当前锁定 SHA 直接提交 Vibe Lab 云构建必然失败/被清单拦截**：干净克隆按仓库记载入口
  `android/` 跑 `./gradlew --max-workers=2 assembleRelease` 实测 **BUILD FAILED in 4s**（缺 AAR）；
  且仓库根不是 Gradle 根、`android/vibelab.yaml` 有 6 项 checker FAIL。三项修复均已在 /tmp 副本验证有效。
- **阻断项**：
  1. **[布局阻断] 仓库根≠Gradle 工程根，违反官方第一约定**。仓库根只有 Makefile、README.md、`.github/`、
     `android/`、`web/`、`engine/`、`docs/`、`scripts/`、`skills/`，没有 settings.gradle(.kts)/gradlew/
     gradle-wrapper；完整 Android 工程与 vibelab.yaml 都在 `android/` 子目录
     （`android/settings.gradle.kts`、`android/gradlew`、`android/gradle/wrapper/gradle-wrapper.properties`
     = gradle-8.13、`android/vibelab.yaml`）。对克隆根运行 checker 实测 FAIL 5（根缺 settings、缺 wrapper、
     AGP/SDK 无法识别、未找到 vibelab.yaml）。云端按锁定 commit 在仓库根跑 release 构建将找不到 Gradle 工程。
  2. **[缺失未提交二进制·干净克隆构建实测失败]** `android/app/build.gradle.kts:94` 硬依赖
     `implementation(files("libs/sherpa-onnx-static-link-onnxruntime-2.0.3.aar"))`
     （sherpa-onnx v2.0.3 静态 AAR，38.15 MiB），但 AAR 未入库：`git ls-files` 无任何 *.aar/*.so，
     `android/app/libs/` 下只有 `.gitignore`（内容 `*.aar`，注释称 AAR 约 38 MB 由
     `scripts/push-offline-models.sh --with-aar` 下载并排除 git）。干净副本仅写
     `android/local.properties`（sdk.dir），按 README:166-167 与 Makefile:51 的入口在 `android/` 运行
     规定命令 → `:app:mergeReleaseNativeLibs Failed to transform sherpa-onnx-static-link-onnxruntime-2.0.3.aar
     to attributes android-jni — .../android/app/libs/sherpa-onnx-static-link-onnxruntime-2.0.3.aar
     (No such file or directory)`，GRADLE_EXIT=1（证据 `/tmp/claude-takeover/cloudcheck/build-noaar.log`）。
     该 AAR 只由 `.github/workflows/ci.yml:86-93` 的 actions/cache+curl 或
     `scripts/push-offline-models.sh:18-21,101-103` 从 GitHub releases 下载；Vibe Lab 云只跑 Gradle，
     不跑 Actions 或脚本。
  3. **[vibelab.yaml 提交契约不合规·checker 实测 6 FAIL]** 清单位于 `android/vibelab.yaml`；对 `android/`
     运行 checker v1.2.3 结论 FAIL（PASS 14 / WARN 2 / FAIL 6；带 `--apk` 时 PASS 18 / WARN 3 / FAIL 6）：
     ① 第 6 行 slogan 102 字符 > 80；② 第 8–26 行 description 折叠后 1424 字符 > 1000；
     ③ 第 28–29 行 tags 含非官方预设键 `vibelab_server_vibe_app_tag_accessibility`（官方 11 键无此值）；
     ④ tags 去重后 2 个预设键（productivity+accessibility），CLI 0.1.16 zod 要求 yaml 路线恰好 1 个；
     ⑤ 缺 `app.detail_images`（必填 1–7 张 2560×1440、每张 ≤5 MiB）；
     ⑥ 第 55–61 行 `build.features` 含非法枚举 `microphone`（合法 9 枚举中无此项）。
     这些会在 pico-release-cli add/commit 或网页表单预检阶段被拦截。
- **修复清单**：
  1. 【文件级·布局】为 Vibe Lab 新建专用单应用提交仓（团队 gazedrop 已用同一做法留档），把
     `Boulea7/holovoice-xr@d0f5fec` 的 `android/` 目录内容整体提升为提交仓根：根目录放置
     `settings.gradle.kts`、`build.gradle.kts`、`gradle.properties`、`gradlew`、`gradlew.bat`、
     `gradle/wrapper/`（含 gradle-wrapper.jar，已确认 59 KB 且 gradlew 带可执行位）、`app/`、`gradle/`、
     `assets/`、`vibelab.yaml`；yaml 移到根后 `app.icon=app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png`
     与 `app.landscape=assets/banner-wide-2560x1440.png` 均为相对 Gradle 根路径，无需改路径；
     不要提交 local.properties。**已在验证副本端到端证实**：复制 android/ 全部源码（不含 build/.gradle）
     + AAR + 修正后 yaml + 仅 sdk.dir 的 local.properties，JDK21 全新 `./gradlew --max-workers=2
     assembleRelease` BUILD SUCCESSFUL in 1m14s，checker `--apk` verdict=pass（21 PASS / 2 WARN / 0 FAIL），
     zipalign -c -P 16 4 通过（证据 `build-submit.log`、`check-submit-apk.json`）。
     若选择原仓就地改造，则需把 `android/*` 移到仓库根并同步修改 `.github/workflows/ci.yml` 中所有
     `working-directory: android`（第 95 行等）与 Makefile 的 `cd android`（第 52、167 行）。
  2. 【文件级·缺失 AAR】让预编译 AAR 随提交仓自包含：将
     `sherpa-onnx-static-link-onnxruntime-2.0.3.aar`（38.15 MiB，已按 CI 同一 URL
     `https://github.com/k2-fsa/sherpa-onnx/releases/download/v2.0.3/sherpa-onnx-static-link-onnxruntime-2.0.3.aar`
     下载到 `/tmp/claude-takeover/cloudcheck/staging` 并校验为有效 ZIP/AAR）提交到提交仓 `app/libs/`
     （原路径 `android/app/libs/`），保持 `android/app/build.gradle.kts:94` 的 `files(...)` 依赖不变。
     配套两处必须同改否则仓库自身 CI 会红：`android/app/libs/.gitignore` 的 `*.aar` 规则改为删除或加
     `!sherpa-onnx-static-link-onnxruntime-2.0.3.aar` 白名单；`.github/workflows/ci.yml:213-218` 的 audit 步骤
     当前用 `git ls-files '*.onnx' '*.aar' '*.tar.bz2'` 发现即 exit 1，需改为只禁止模型类二进制
     （*.onnx/*.gguf/*.tar.bz2）或对该唯一 AAR 显式白名单（CI 第 86–93 行的临时 curl 缓存步骤在 AAR 入库后
     可保留为缓存加速或删除）。体积合规：38.15 MiB < GitHub 100 MiB 硬限且不触发 >50 MiB 警告；
     AAR 内含 arm64-v8a/armeabi-v7a/x86/x86_64 四 ABI，`app/build.gradle.kts:19-21` abiFilters 仅
     arm64-v8a 已在 APK 正确裁剪（实测 APK 仅 arm64-v8a）。备选：换经确认的公开 Maven 坐标
     （Maven Central 检索未得该 static-link-onnxruntime 变体）或新增 Gradle 构建期下载任务，均不如随仓稳妥。
  3. 【文件级·vibelab.yaml 内容】修正提交仓根 yaml（源 `android/vibelab.yaml`）：第 6 行 slogan 精简到
     ≤80 码点，验证通过稿：`100% 离线 ARM64 空间分人双语字幕与声纹分离，面向 PICO Space Pro。`；
     第 8–26 行 description 压缩到 ≤1000 码点，并按 `docs/CONTEST_SUBMISSION_KIT.md` 已声明的 2026
     Space Program 参赛身份在首行加前缀 `【PICO Space Program 参赛作品】`（checker contest_prefix WARN 消除）；
     第 27–29 行 tags 改为仅一个预设键 `- vibelab_server_vibe_app_tag_productivity`（或更贴切的
     `vibelab_server_vibe_app_tag_utility`），删除 accessibility 键，无障碍/听障字幕定位写入 description/notes
     正文；网页表单路线可另加自定义标签 无障碍、字幕（每个 ≤10 字符、最多 10 个），但 CLI yaml 的 tags
     数组不能放非预设字符串；新增 `app.detail_images` 列 1–7 张 2560×1440、单张 ≤5 MiB 真实详情图
     （现有 `docs/media/holovoice-xr-poster.png` 与 `holovoice-xr-qr-poster.png` 实测仅 1920×1080、
     `holovoice-xr-preview.webp` 为 WebP，均不合规；可用 `vibelab-starter/tools/make_poster.py` 从真机素材生成；
     验证稿暂用 `assets/banner-wide-2560x1440.png` 复用通过 schema，正式提交必须替换为不同详情截图）；
     第 55–61 行 features 删除 `- microphone`，保留已实现的 `hand_tracking、eye_tracking、mixed_reality、
     controller_support` 四枚举（RECORD_AUDIO 权限与 HoloVoiceAudioService 已在 Manifest 表达）。
     修正稿已写入 `holovoice-viblab-submit/vibelab.yaml` 并经 checker 复验 0 FAIL。
  4. 【文件级·版本一致性】`android/app/build.gradle.kts:16-17` defaultConfig 为 versionCode=1、
     versionName="0.1.0"，与 `android/vibelab.yaml:36` `version.name: V0.2.0`、第 37–47 行 V0.2.0 发布说明、
     `docs/CONTEST_SUBMISSION_KIT.md` 及第 5 节所称 GitHub Release v0.2.0 不一致；aapt 实测 badging 为
     versionCode='1' versionName='0.1.0'。建议在提交仓 `app/build.gradle.kts` 改为 versionCode=2、
     versionName="0.2.0"（debug 后缀逻辑可保留），随上述修复重新 assembleRelease 并以新 SHA 提交，
     避免清单版本与审核包版本对不上。
  5. 【提交物料/签名路线确认】保持 `android/app/build.gradle.kts:38-45` release 块不配置 signingConfig
     （当前正确：本地与 CI 产物均 unsigned，仓内无 keystore/签名密码/local.properties 入库，checker 禁用项 PASS；
     官方规定 APK 由 Vibe Lab 平台统一签名）。物料格式按通道区分：CLI yaml 路线接受 PNG
     （app.icon 实测 1024×1024 PNG 259 KiB ≤4 MiB PASS；app.landscape 2560×1440 PNG 3169 KiB ≤5 MiB PASS）；
     若改用网页表单，app.icon 仅列 JPG/JPEG ≤4 MB、landscape 要求 JPG/JPEG ≤5 MB，需用
     `tools/make_icon.py`/`make_poster.py` 或 `sips` 导出 JPG；包内 PXRC-Package-R1001 三层 1024 PNG 图标
     属 APK 内资源，与表单物料是两套规范，不要互相替代。
- **通过项与残留观察**：云工具链版本与官方口径完全一致且双 JDK 实证（wrapper 8.13、AGP 8.13.2、Kotlin 2.1.20、
  compile/target 35/min 32、Java/Kotlin target 17、无 java.home；仓库仅四公开源，PICO BOM 6.3.4 可解析；
  JDK21 主跑成功后 JDK17 重跑 SUCCESS 32s）。AAR 补齐后 APK 33.64 MiB；zipalign 35/37 均 Verification
  successful；APK 内仅 `libandroidx.graphics.path.so` 与 `lib/arm64-v8a/libsherpa-onnx-jni.so`（24.9 MB），
  均 ELF64 AArch64、PT_LOAD 0x4000、STORED。混合仓其他工具风险已排除：Gradle 脚本无 ProcessBuilder/Runtime.exec/
  commandLine/npm/node；`web/`（React 19 + @webspatial/* + Vite）是独立 WebSpatial 客户端，web/dist 与
  node_modules 被根 .gitignore 忽略，Android APK 不打包 web 产物；`engine/`（Go daemon + Python local_asr）
  不参与 Android 云打包。低优先级运行时项：`android/app/proguard-rules.pro` 未显式 keep
  `com.k2fsa.sherpa.onnx.**`，release 开 isMinifyEnabled=true（R8），云打包只验证出包，修复合入后需在
  PICO Space Pro 真机验证 release 包离线 ASR/声纹链路（CI 也只跑 assembleRelease/lint 不装机）。
  `build.ai_tool='Antigravity'` 11 字符过 CLI 自定义上限 20，但网页表单「其他」限 10 字符时需缩短或选预设。
- **证据**：`/tmp/claude-takeover/cloudcheck/build-noaar.log`、`build-withaar.log`、`build-jdk17.log`、
  `build-submit.log`、`check-android-apk.json`（原 android 根 6 FAIL + APK 全 PASS）、
  `check-submit-apk.json`（修复形态 21/2/0）、`pico-requirements-official.txt`、`staging/`（AAR）。

### 5.17 Boulea7/neon-coaster-xr — 霓虹过山车（build=pass 但产物空壳，4 阻断）

- **锁定提交**：`65be2f85d91849354c5a3b7f7684ca2bb85441be`（git fetch 确认 origin/main HEAD 仍为该 SHA；
  副本 `/tmp/claude-takeover/cloudcheck/neon-coaster-xr`）。注意本机主检出
  `/Users/ln/Developer/Personal/neon-coaster-xr` 在 `feat/station-boarding` 分支 @`88993dfda91b4b9cfae1c7851446099606dabc28`，
  与 GitHub main 已分叉且其 android/vibelab.yaml slogan 已改为英文新文案；本次对主检出与 GitHub 只读，
  修复落地前需与可能在该 feature 分支工作的并行会话协调。
- **判定**：Gradle 命令在干净克隆退出 0，但**云端按当前提交只会得到没有游戏内容的 8.4 MB 启动壳**，
  叠加布局与清单阻断，不可直接提交。
- **阻断项**：
  1. **[致命·云产物缺游戏内容]** GitHub main @65be2f8 干净克隆按云端方式只跑 Gradle 时 assembleRelease 成功，
     但 APK 不含任何网页游戏产物：`game/dist/`（`.gitignore:21`）与 `android/app/src/main/assets/web/`
     （`.gitignore:36`）均被忽略且未跟踪（`git ls-files` 无 assets/web）；`android/app/build.gradle.kts:6-12`
     的 `syncWebGameDist` 用 `onlyIf{...}`（第 9 行）在 `../game/dist` 不存在时静默跳过。实测干净副本
     （仅写 `android/local.properties=sdk.dir`，JDK21，在 `android/` 跑规定命令）BUILD SUCCESSFUL（44 tasks），
     产出 `app-release.apk` 仅 8.4 MB，unzip 无 assets/web、无 .so；而该 APK 全部功能就是
     LocalGameHttpServer 从 assets/web 托管游戏（`http://127.0.0.1:18477`）。仓库 CI
     （`.github/workflows/ci.yml:48-66`）靠 game job 上传 game-dist artifact、android job 下载到 game/dist
     才通过，Vibe Lab 云打包不跑该 workflow/artifact 交接。直接违反官方「构建过程不能调用 Node 等其他工具；
     需要 Node 构建的内容（如网页），先在本地构建好，把产物提交到工程里」。已在副本内 `cd game && npm ci &&
     npm run build`（dist 672 KB，vite 成功）后用 JDK17 跑 clean assembleRelease：syncWebGameDist 执行、
     SUCCESS、APK 9.04 MiB 且含 assets/web/index.html + 3 个 chunk、zipalign 通过——工具链没问题，唯一缺口是
     Node 产物未入库。
  2. **[硬结构 R4·Gradle 根不在仓库根]** 官方明文「一个仓库只放一个应用，工程根目录就是仓库根目录」，
     干净克隆命令为根目录 `./gradlew assembleRelease`；本仓 Gradle 工程整体在 `android/` 子目录
     （settings.gradle.kts、build.gradle.kts、gradlew、gradlew.bat、gradle/wrapper、app/），仓库根没有
     settings.gradle(.kts)/gradlew。按任务字面把 checker 指向副本根运行 → 退出码 1，FAIL：repo_shape
     （根缺 settings）、wrapper（缺 gradle/wrapper/gradle-wrapper.properties）、agp/sdk 未识别、
     manifest（根未找到 vibelab.yaml）。`android/vibelab.yaml` 也缺少兄弟参考仓 gazedrop/netsight 的
     `build.working_dir:"."/build.command/build.apk_path` 团队扩展字段；这些字段不在官方 CLI 0.1.16 zod
     schema 内（官方 CLI 剥离 build.*），官方云打包文档也无 android/ 子目录约定。团队规则
     `VIBELAB_RULES.md §2.1` 对完全相同的 android/ 布局（gazedrop）的既定解法是导出提升根的单应用提交仓；
     `gh repo list Boulea7` 显示只有 neon-coaster-xr，没有对应提升版提交仓。
  3. **[清单契约·vibelab.yaml 17 项 FAIL]** 对正确 Gradle 根运行 checker
     `vibelab_check.py .../neon-coaster-xr/android --apk .../app-release.apk --json` 退出 1，
     汇总 PASS 17 / WARN 5 / FAIL 17（`neon-check-android-full.json`；根运行 `neon-check-root.json`）。
     所有 Gradle/APK 技术项全部 PASS（repo_shape 单 application 模块 app、wrapper 8.13、AGP 8.13.2、
     compile/target 35、min 32、Java/Kotlin target 11、abiFilters 仅 arm64-v8a、useLegacyPackaging=false、
     applicationId `dev.neoncoaster.xr` 非模板、APK 9.04 MiB<100、zipalign -P16 通过、无 .so）。
     17 个 FAIL 全在 `android/vibelab.yaml`：slogan 95 码点>80（第 3 行）；`app.category='Games'` 非法
     （第 19 行，只接受 application/game）；7 个自由文本 tags（11–18 行）均非官方预设键，且
     Roller Coaster/MR Passthrough/PICO Space Pro 超过网页自定义标签每个 ≤10 字符，CLI 契约要求去重后
     恰好 1 个预设键（最贴切 `vibelab_server_vibe_app_tag_action_shooter` 动作射击，或
     `vibelab_server_vibe_app_tag_media_entertainment` 影音娱乐）；缺必填 `app.landscape`
     （现有 `android/assets/banner-wide-2560x1440.png` 是 2560×1440 PNG/约 4 MB，可转 JPG 引用）与
     `app.detail_images`（1–7 张 2560×1440；docs/media 海报为 1920×1080 级 PNG）；
     `build.features`（37–42 行）是 5 句长散文而非 9 个枚举键（本仓应取
     `mixed_reality、controller_support、hand_tracking、eye_tracking`，均有 Kotlin 输入代码与 Manifest
     权限/meta-data 支撑）。这些会阻断 CLI add/commit 校验与网页表单提交；清单是表单/CLI 元数据，
     官方 Gradle 云打包器本身不读取它。
  4. **[技术栈路由]** `android/vibelab.yaml:34 build.tech_stack: webxr_android_hybrid` 是自定义串
     （20 字符，恰好满足 CLI custom≤20，但超过网页表单「其他」手动输入 ≤10，checker WARN）。按官方发布指南
     技术栈表与团队 `VIBELAB_RULES.md §2.3`，仅 `android_spatial/unity` 触发云端 Gradle 打包与自动校验；
     custom/其他不触发云打包、仅人工审核；规则文档待复核项 #8 指出纯 WebXR/hybrid 不属于 PICO Space Program
     规则 PDF 按 SDK 形态定义的四种作品类型，参赛资格未确认（可先以 Vibe Lab hybrid 上架）。本仓 Android 壳是
     标准 Android Gradle 工程（依赖仅 androidx.core-ktx/appcompat/junit，未依赖 com.pico.spatial SDK，
     但 AndroidManifest 声明 `com.picovr.permission.SPATIAL_DATA/EYE_TRACKING/HAND_TRACKING` 与
     `pico.spatial.*` meta-data）；若目标是走 Vibe Lab 云打包，提交技术栈应选 `android_spatial`；
     若坚持 hybrid 则实际不走云构建，应按人工审核路径在 README/GitHub Release v0.1.0 提供 APK。
- **修复清单**：
  1. 【提交预构建网页产物，修复阻断 1，官方合规路径】在 GitHub Boulea7/neon-coaster-xr 的修复分支
     （或与主检出 `/Users/ln/Developer/Personal/neon-coaster-xr` 的 feature 分支协调后）执行
     `cd game && npm ci && npm run build`，把 `game/dist` 的 `index.html` 与 `assets/index-*.js`、
     `assets/index-*.css`、`assets/three-*.js`（约 672 KB）复制到 `android/app/src/main/assets/web/`；
     编辑仓库根 `.gitignore` 删除第 36 行 `android/app/src/main/assets/web/`（第 21 行 `game/dist/` 可继续忽略），
     随后 `git add android/app/src/main/assets/web/` 并提交。已验证的正确产物在检查副本
     `/tmp/claude-takeover/cloudcheck/neon-coaster-xr/android/app/src/main/assets/web/`（JDK17 构建已打进 APK）。
  2. 【让网页同步 fail-fast】`android/app/build.gradle.kts:6-12` 与 `:81-83`：把第 9 行
     `onlyIf { gameDistDir.exists() && File(gameDistDir, "index.html").exists() }` 的静默跳过改为任务内
     显式断言 `../game/dist/index.html` 存在，缺失即抛 `GradleException` 并提示「先在 game/ 运行
     npm ci && npm run build，或将产物提交到 android/app/src/main/assets/web」；若决定以 assets/web 为已提交源，
     可删除 syncWebGameDist 任务及 preBuild 的 dependsOn，从根上避免云端静默产出无游戏 APK。
  3. 【解决仓库形态 R4，二选一】方案 A（团队既定、R4 合规）：新建单应用提交仓，把 `android/` 下全部内容
     （build.gradle.kts、settings.gradle.kts、gradle.properties、gradlew、gradlew.bat、gradle/、app/、
     vibelab.yaml）提升到仓库根，网页产物放 `app/src/main/assets/web/`；若保留根级 game/ 目录则把
     syncWebGameDist 的 `rootProject.file("../game/dist")` 改为新布局对应的 `rootProject.file("game/dist")`。
     方案 B（仅团队工具链）：继续用 monorepo 直接提交时，在 `android/vibelab.yaml` build 段补齐
     `working_dir: "."`、`command: "./gradlew assembleRelease"`、
     `apk_path: "app/build/outputs/apk/release/app-release.apk"` 及 abi/min_sdk/compile_sdk/target_sdk/
     page_size_kb（对齐 `/tmp/claude-takeover/cloudcheck/gazedrop-xr/android/vibelab.yaml`），
     但需明确这些是官方 CLI 会剥离、官方云打包不保证读取的团队扩展，R4 仍以方案 A 为准。
  4. 【修正 android/vibelab.yaml 清单】第 3 行 slogan 精简到 ≤80 码点，候选（实测 50 字符）：
     `双世界 90fps WebXR 过山车射击：霓虹夜城与魔导城堡，VR/MR 透视，PICO 离线畅玩`；
     第 19 行 `category: Games` 改为 `category: game`；tags（11–18 行）走 CLI 路线只保留 1 个预设键
     `vibelab_server_vibe_app_tag_action_shooter`（或 `vibelab_server_vibe_app_tag_media_entertainment`），
     走网页表单则用最多 10 个、每个 ≤10 字符的自定义标签（如 WebXR/过山车/VR/MR/赛博朋克/魔法/射击）；
     新增 `app.landscape` 指向由 `android/assets/banner-wide-2560x1440.png` 转换的 2560×1440 JPG（≤5 MB，
     用 `vibelab-starter/tools/make_poster.py` 或 sips），新增 `app.detail_images` 1–7 张 2560×1440 JPG
     （用 docs/media 海报或实机截图经 make_poster.py 生成）；把 build.features（37–42 行）长句替换为枚举列表
     `[mixed_reality, controller_support, hand_tracking, eye_tracking]`，被删产品描述移入 version.notes 或
     app.description。
  5. 【参赛前缀】若参加 2026 PICO Space Program，按 `docs/CONTEST_SUBMISSION_KIT.md` 第 2 行已定义的标题前缀，
     在 `android/vibelab.yaml` 的 app.description 首行加入 `【PICO Space Program 参赛作品】`（25 码点），
     消除 checker contest_prefix WARN；官方赛事表单/FAQ 尚未逐字证实该前缀口径，提交前以当期表单为准。
  6. 【签名对齐与 CI 门禁（非阻断加固）】`android/app/build.gradle.kts:43` 当前 release 无条件
     `signingConfig = signingConfigs.getByName("debug")`：已验证仓库无任何 keystore 也能构建（产物用本机自动
     生成的 Android Debug 证书签名，apksigner 实测 CN=Android Debug；Vibe Lab 平台会统一重签），且与
     gazedrop 主仓写法一致、checker 仅 WARN，可保留；若严格遵循官方「Android Spatial 构建脚本不要配置 release
     签名」并对齐 vibelab-starter 模板（默认产出 app-release-unsigned.apk，debug 签名仅本地用
     `-Pvibelab.localDebugSigning=true` 开启，见 `vibelab-starter/skills/vibelab-publish/SKILL.md:250-256`），
     删除第 43 行并把验收/检查 APK 路径改为 `app/build/outputs/apk/release/app-release-unsigned.apk`。
     另需更正文档 JDK 口径：README.md:136、238 与 `skills/neon-coaster/SKILL.md:12` 写明构建需 JDK 21，
     但云端固定 JDK 17；本工程 Java/Kotlin 目标均 11、未声明 toolchain，已用 temurin-17 跑通
     `clean assembleRelease`，应改为「JDK 17（云口径）或更高本地 JDK；字节码目标 ≤17（本仓 11）」。
  7. 【修复后复验与 CI 扩展】在全新克隆重跑门禁：`python3 -I /Users/ln/Developer/Personal/vibelab-starter/tools/
     vibelab_check.py <gradle-root> --apk <release-apk> --json` 需 verdict=pass（0 FAIL）；
     `$ANDROID_HOME/build-tools/35.0.0/zipalign -c -P 16 4 <apk>` 退出 0；并把
     `.github/workflows/ci.yml:99-146` 中「APK 内含 assets/web/index.html 与 JS chunk、ABI=arm64-v8a、
     so 的 PT_LOAD p_align≥16384、R1001 图标 1024×1024」的 Python 断言从 debug APK 扩展到 release APK
     （当前 CI 只校验 app-debug.apk）。
- **证据**：`/tmp/claude-takeover/cloudcheck/neon-coaster-assembleRelease.log`（任务规定 JDK21 干净克隆动作）、
  `neon-coaster-release-jdk17-full.log`（JDK17+web 产物全量构建）、`neon-check-android-full.json`、
  `neon-check-root.json`、`req-decoded.txt`/`pico-requirements-official.txt`。

### 5.18 Boulea7/netsight-mr — NetSight MR（2 阻断，修复稿已复验 0 FAIL）

- **锁定提交**：`67267ef12a5e2be0d7f77d8125a53719ba798502`（gh + git fetch 双重确认 defaultBranch=main；
  副本 `/tmp/claude-takeover/cloudcheck/netsight-mr`）。本机主检出 `/Users/ln/Developer/Personal/netsight-mr`
  当前在 `feat/paired-computer-panel` 分支（HEAD `adb0135e92165a7d0460199c0c6b21eb47ff6bea`，与 GitHub main
  不同；该分支 yaml slogan 已改为 60 字符的 'A shared-space system monitor for your paired computer.'，
  但仍保留双标签+错误复数键、仍缺 landscape/detail_images）；修复应落到 GitHub main（或先合并特性分支）
  后推新 SHA，避免把特性分支状态误当锁定提交。
- **判定**：`android/` 内 Gradle 构建全绿（JDK21/17），但仓库根布局 + 清单 5 FAIL 构成云提交阻断；
  应用修复稿后 checker 已达 PASS 19 / WARN 5 / FAIL 0（实验性改动已 `git checkout --` 还原，副本跟踪树干净）。
- **阻断项**：
  1. **[仓库根≠Gradle 根·官方云打包硬阻断]** GitHub main 最新 67267ef 是 web(React)+Go bridge+Android
     混合 monorepo，Android Gradle 工程根在 `/tmp/claude-takeover/cloudcheck/netsight-mr/android`
     （settings.gradle.kts、gradlew、gradle/wrapper、单一 :app module）；仓库根没有 gradlew/settings.gradle.kts，
     实测在仓库根执行 `./gradlew assembleRelease` 报 'no such file or directory'。官方要求「一个仓库只放一个应用，
     工程根目录就是仓库根目录」，云端按克隆仓库根跑 `./gradlew assembleRelease`。`android/vibelab.yaml:37`
     的 `build.working_dir: "."` 是团队扩展字段：官方 CLI 0.1.16 zod 契约 build 段只有
     `repo_url/repo_visibility/commit_sha/tech_stack/ai_tool/ai_model/features/teammates`，
     没有 working_dir/command/apk_path（依据 `vibelab_rules.json` 与 `docs/VIBELAB_RULES.md:229`），
     云打包器不消费它。`gh repo list Boulea7` 显示账号下只有 netsight-mr 等 monorepo，不存在已把 android/
     提升到根的独立提交仓。按团队 GazeDrop 先例（VIBELAB_RULES.md:76，导出单应用提交仓+Git Bundle 留档），
     必须新建根即 Gradle 根的单应用提交仓并提交其 40 位 SHA。
  2. **[android/vibelab.yaml 清单 5 项 FAIL]** 对正确 Gradle 根运行 checker 的原始结果为
     PASS 16 / WARN 5 / FAIL 5（证据 `/tmp/claude-takeover/cloudcheck/netsight-check-pristine.txt`）：
     (a) `android/vibelab.yaml:6` slogan 123 个 Unicode 码点，超 CLI/网页表单上限 80；
     (b) 第 16 行标签键 `vibelab_server_vibe_app_tag_utilities` 不是官方预设键，正确为单数
     `vibelab_server_vibe_app_tag_utility`；
     (c) 第 14–16 行去重后有 2 个标签，而 CLI 0.1.16 契约 app.tags 恰好 1 项且必须是预设键；
     (d) 缺必填 `app.landscape`（2560×1440 宽海报；现成 `android/assets/banner-wide-2560x1440.png`
     实测 2560×1440、3,392,877 B，合规可直接引用）；
     (e) 缺必填 `app.detail_images`（1–7 张、CLI 要求精确 2560×1440；现有
     `docs/media/onboarding-stage0.png` 与 `optics-hud.png` 仅 1920×1080，不满足精确尺寸）。
     对副本应用下述文件级修复后重跑同一 checker 达到 PASS 19 / WARN 5 / FAIL 0
     （`netsight-check-final.txt`）。
- **构建/APK 证据（均通过）**：干净克隆仅新建 `android/local.properties`（sdk.dir；被仓库 `.gitignore:35`
  的 `android/local.properties` 规则忽略、未跟踪）；JDK21 在 `android/` 跑规定命令 → BUILD SUCCESSFUL 26s，
  47 task 全执行（`netsight-build.log`）；JDK17（17.0.21.1）复跑 SUCCESS（`netsight-build-jdk17.log`），
  证明 Java/Kotlin 目标 11、无 toolchain 高于 17。APK `android/app/build/outputs/apk/release/app-release.apk`
  = 36,524,454 B（34.83 MiB），sha256 `5848a2e7b96ea32faf6052ce568a34672d2e9017c2feea068ba27b57e25a206b`；
  badging `dev.netsight.mr` vc2 vn0.2.0；zipalign 35/37 exit 0；APK 内仅
  `lib/arm64-v8a/libandroidx.graphics.path.so`（10,096 B、STORED、3×0x4000），ABI 仅 arm64-v8a；
  apksigner 显示签名者 CN=Android Debug（release 复用 debug signingConfig 所致，平台统一重签）。
  静态扫描：wrapper 8.13（jar/脚本已提交）、AGP 8.13.2、SDK 35/35/min32、target 11、无 ndkVersion/
  externalNativeBuild/C++ 源码（不需 NDK）；仓库仅四公开源 + FAIL_ON_PROJECT_REPOS，PICO BOM 6.3.4 pom 200；
  无 mavenLocal/凭据；zero_leak_audit.py 142 文件通过；Gradle/Kotlin 无 Exec/commandLine/npm/node；
  web/ 的 npm 产物 dist 未提交且不被 android 工程引用（Android 根本不依赖 web 产物）；
  最大跟踪文件 `android/assets/banner-wide-2560x1440.png` 3.3 MB；ci.yml（ubuntu-latest、JDK21）跑
  testDebugUnitTest/lintDebug/assembleDebug/assembleRelease 并内置 zipalign -P16 与 ELF/arm64 断言。
  按任务字面把克隆根传给 checker 的结果是 PASS 2 / WARN 4 / FAIL 5（`netsight-check-root.txt`），
  五项 FAIL 全因检查根是 monorepo 根而非 Gradle 根。
- **修复清单**：
  1. 【仓库级修复，解决根约定冲突，参照 VIBELAB_RULES.md:76 GazeDrop 先例】新建专用单应用提交仓
     （如 `github.com/Boulea7/netsight-mr-vibelab`），把 `android/` 内的
     `settings.gradle.kts、build.gradle.kts、gradle.properties、gradlew、gradlew.bat、gradle/`（含 wrapper jar）、
     `app/、assets/、vibelab.yaml` 提升到新仓库根；不要带入 local.properties、build/、.gradle/；
     新仓 `.gitignore` 覆盖 `/local.properties、/build/、/app/build/、*.apk`；提升后 yaml 的
     `build.working_dir` 保持 `"."`（此时即真根），`build.apk_path` 保持
     `app/build/outputs/apk/release/app-release.apk`；推送后在 Vibe Lab 填新仓 URL 与新 commit 完整 40 位 SHA。
     不建议在原 monorepo 根直接重构 Gradle：需同步改 ci.yml 的 working-directory: android、Makefile 中所有
     `cd android`、README 目录树与 yaml 位置，爆炸半径大且影响 web/bridge 既有 CI。
  2. 【slogan】`android/vibelab.yaml:6` 精简到 ≤80 码点，使用已通过 checker 验证的文案（75 码点）：
     `MR LAN radar, smart-home deck & floating camera windows for PICO Space Pro.`
  3. 【tags】第 14–16 行收敛为恰好 1 个官方预设键——保留第 15 行
     `- vibelab_server_vibe_app_tag_productivity`，删除第 16 行复数
     `vibelab_server_vibe_app_tag_utilities`；若更想归为实用工具，则把该键改为官方单数
     `vibelab_server_vibe_app_tag_utility` 且整块仍只保留一个标签。
  4. 【媒体字段】在 app 段（第 18 行 icon 之后、videos 之前）新增
     `landscape: assets/banner-wide-2560x1440.png`（CLI yaml 路线接受 PNG，2560×1440、3.24 MiB 合规；
     走网页表单则需 JPG/JPEG ≤5 MiB，用 make_poster.py 或 `sips -s format jpeg` 转换）；
     新增 `detail_images:` 列表填 1–7 张精确 2560×1440 详情图（由真机/头显截图经
     `vibelab-starter/tools/make_poster.py` 导出；现有两张 1920×1080 截图不合 CLI 精确尺寸要求，不能直接填）。
  5. 【签名加固（非阻断，checker WARN）】`android/app/build.gradle.kts:37-39` 当前 release 无条件
     `signingConfig = signingConfigs.getByName("debug")`，不依赖自定义 keystore、缺文件也能构建
     （debug.keystore 由 AGP 自动生成），APK 以 Android Debug 证书签名、平台统一重签，故不构成云阻断；
     但按官方口径与 checker 建议可改为开关式：
     `if (providers.gradleProperty("vibelab.localDebugSigning").isPresent) { signingConfig = signingConfigs.getByName("debug") }`，
     使默认云端 assembleRelease 产出 app-release-unsigned.apk；若改默认无签名，需同步修改
     `android/vibelab.yaml:39` 的 apk_path、Makefile build-android 的 zipalign 路径与 ci.yml 中
     app-release.apk 校验路径。
  6. 【文案与分支协调】`build.ai_tool: Antigravity` 11 字符过 CLI 自定义上限 20，但网页表单「其他」手动
     输入限 10 字符——走网页表单时需缩短或选预设项，且须与真实工具链一致；仓库
     `docs/CONTEST_SUBMISSION_KIT.md` 明确参加 2026 PICO Space Program 且已备 1024 方海报，建议在
     `android/vibelab.yaml:8` description 首行加前缀 `【PICO Space Program 参赛作品】`（与 KIT:3 中文标题前缀一致，
     提交前对照当期表单确认）；第 9 行 'for your real physical devices' 会被 checker 占位符正则误判为占位标记
     （WARN 非 FAIL），可改写为 'for real physical devices' 使检查干净。所有清单与结构修复应落到 GitHub main
     （或先合并 feat/paired-computer-panel）后推送新 commit，再以新 SHA 提交 Vibe Lab（锁定 commit，更新必须新 commit）。
- **证据**：`/tmp/claude-takeover/cloudcheck/netsight-build.log`、`netsight-build-jdk17.log`、
  `netsight-check-pristine.txt`、`netsight-check-root.txt`、`netsight-check-final.txt`。

### 5.19 Boulea7/gazedrop-xr — GazeDrop 眼神隔空投送（2 阻断，修复稿已复验 0 FAIL）

- **锁定提交**：`6885e6cdd100f8ce3b2de6ddbb99dc0eaaad4123`（默认分支 main；副本
  `/tmp/claude-takeover/cloudcheck/gazedrop-xr`）。远端另有分支 `claude/gd-xr-iterate@dbc5299`、
  `ux/consent-first-sharing@2693df6`，均为 monorepo 形态；`gh repo list Boulea7` 显示今天不存在扁平化
  GazeDrop 提交仓。
- **判定**：`android/` Gradle 工程本身三档构建全绿、APK 门禁全过；但直接提交 monorepo SHA 会在仓库根
  找不到 Gradle 工程，且清单 5 FAIL。修复稿在副本复验 checker 21 PASS / 4 WARN / 0 FAIL。
- **阻断项**：
  1. **[BLOCKER / repo-shape，最高优先级]** `Boulea7/gazedrop-xr@6885e6c` 是 web+android+Go-daemon
     monorepo：Android Gradle 工程与 vibelab.yaml  live 在 `android/`（android/settings.gradle.kts、
     android/build.gradle.kts、android/gradlew、android/gradle/wrapper、android/app）；仓库根只有
     Makefile、web/、daemon/、proto/、scripts/、docs/，没有 settings.gradle/gradlew。官方要求
     「一个仓库只放一个应用，工程根目录就是仓库根目录」，云打包器在仓库根构建 Gradle 工程。
     `android/vibelab.yaml` 内 `build.working_dir: "."` 是团队扩展：`docs/VIBELAB_RULES.md:229-230`
     记录官方 CLI 0.1.16 schema 无 build.working_dir 字段（官方 CLI 剥离 build.* 与 spatial 段），
     云构建不能用它找到 android/。团队规则文档第 76 行已记录完全相同的 GazeDrop 情况与解法
     （导出 android/ 内容提升为根的扁平化单应用提交仓、debug 签名移除、monorepo 遗留配置清理；
     干净克隆 JDK17+Gradle8.13+AGP8.13.2 已验证）。模拟中按仓库声明的 hybrid 入口
     （`android/gradlew assembleRelease`）运行是绿的，但把 `Boulea7/gazedrop-xr@6885e6c` 直接交给
     根目录云打包器有「no Gradle project at repository root」风险。
  2. **[BLOCKER / vibelab.yaml CLI 契约，5 FAIL]** 在真实 Gradle 根 `android/` 运行 checker v1.2.3
     （rules 基线 2026-12-04，带 --apk）原始结论 17 PASS / 4 WARN / 5 FAIL
     （`/tmp/claude-takeover/cloudcheck/gazedrop-check-android.log` 与 `.json`）：
     (1) `app.slogan` 第 6 行 116 Unicode 码点，超 80 上限；
     (2) 第 19 行 tags 用 `vibelab_server_vibe_app_tag_utilities`（复数），不在官方 10/11 键枚举，
     规范键为单数 `vibelab_server_vibe_app_tag_utility`（`tools/vibelab_rules.json` 的
     `enums.tags_known_noncanonical_in_local_manifests` 明确列出 gazedrop-xr）；
     (3) tags 有 2 个不同预设键（productivity + 非法复数），CLI 0.1.16 cli_yaml profile 要求去重后
     恰好 1 个（max_items=1）；
     (4) 缺 `app.landscape`（2560×1440 宽海报必填；合规素材已存在
     `android/assets/banner-wide-2560x1440.png`，实测 2560×1440 PNG、3,381,201 B = 3.22 MiB < 5 MiB，
     但未被引用）；
     (5) 缺 `app.detail_images`（1–7 张各精确 2560×1440、≤5 MiB；尚无合规详情图——
     `docs/media/gazedrop-xr-poster.png` 与 `gazedrop-xr-locked-poster.png` 为 1920×1080，
     `gazedrop-xr-preview.webp` 为 960×540）。
  3. **[CONTRACT RISK，非构建失败]** `android/app/build.gradle.kts:37` 在 release 块无条件
     `signingConfig = signingConfigs.getByName("debug")`。assembleRelease 不需要任何入库 keystore
     （AGP 自动提供 Android debug keystore；产物为 CN=Android Debug 的 v2 签名 APK，apksigner 验证过），
     云构建不被阻断且 PICO 会重签；但官方要求 Android Spatial release 脚本不应配置 release 签名
     （或缺签名文件时必须能构建），checker 发 WARN 建议改用 `-Pvibelab.localDebugSigning` 开关，
     使默认云 assembleRelease 产出 app-release-unsigned.apk。仓内 CI android job 只跑
     testDebugUnitTest/lintDebug/assembleDebug 并对 app-debug.apk 做对齐检查，release 变体与 release
     APK 的 16KB 检查未被 CI 覆盖（本次本地 release 运行补齐）。
- **构建/APK 证据（三档全绿）**：干净克隆 `/tmp/claude-takeover/cloudcheck/gazedrop-xr`，仅创建
  `android/local.properties`（sdk.dir；无其他宿主文件拷贝）：
  (1) JDK21（temurin-21）`./android/gradlew --max-workers=2 assembleRelease` → SUCCESS 31s，exit 0
  （`gazedrop-build-jdk21.log`）；
  (2) 云端基线 JDK17（temurin-17.0.21，Gradle Launcher JVM 17.0.21.1）`clean assembleRelease`
  → SUCCESS 55s（`gazedrop-build-jdk17.log`）；
  (3) 最高保真：空 `GRADLE_USER_HOME=/tmp/claude-takeover/cloudcheck/gazedrop-gradle-home-fresh`
  JDK17 `clean assembleRelease` → SUCCESS 4m16s（`gazedrop-build-freshhome-jdk17.log`），
  全新下载 Gradle 8.13 与全部依赖（仅声明公开源）。无全局 ~/.gradle/gradle.properties 或 init 脚本注入；
  项目 gradle.properties 无 org.gradle.java.home。
  release 产物 `android/app/build/outputs/apk/release/app-release.apk` = 28,487,045 B（27.17 MiB），
  三次构建大小一致（证据副本 `gazedrop-app-release-jdk21.apk/-jdk17.apk/-freshhome-jdk17.apk`）；
  badging `dev.gazedrop.xr` vc1 vn0.1.0，compile/target 35、min 32，native-code arm64-v8a only；
  `zipalign -c -P 16 4` 用 build-tools 35.0.0/36.0.0（checker 还用 37.0.0）均 exit 0；
  唯一原生库 `lib/arm64-v8a/libandroidx.graphics.path.so` STORED、全部 PT_LOAD p_align=0x4000；
  checker APK 三项（size/zipalign/native_align）PASS。最大跟踪文件 `android/assets/banner-wide-2560x1440.png`
  3.38 MB，无跟踪文件 >5 MB。静态扫描干净：wrapper 8.13（gradlew 100755、jar 提交）、AGP 8.13.2、
  Kotlin 2.1.20、Java/Kotlin target 11、单 :app、settings 四公开源 + FAIL_ON_PROJECT_REPOS、
  无 mavenLocal/file:///或 /Users//home 绝对路径；Gradle 脚本无 node/npm/exec/ProcessBuilder
  （web/ React 与 daemon/ Go 是独立 CI job，不是 Android 构建输入；APK 不含 WebView 与 assets/web 包，
  仅 assets/dexopt baseline profiles）。
- **修复清单**：
  1. 【结构/提交仓，文件级】创建 Vibe Lab 单应用提交仓或专用提交分支，把
     `/tmp/claude-takeover/cloudcheck/gazedrop-xr/android/` 的内容提升到仓库根
     （settings.gradle.kts、build.gradle.kts、gradle.properties、gradlew、gradlew.bat、gradle/、
     libs via gradle/libs.versions.toml、app/、assets/、vibelab.yaml），使 settings.gradle.kts 与 gradlew
     位于仓库根（R4）；不要把 web/、daemon/、proto/、Makefile、scripts/ 或 monorepo 根 .github workflow
     带入提交根（或替换为根级 android workflow）。根 `.gitignore` 加
     `local.properties`、`.gradle/`、`.kotlin/`、`app/build/`、`build/`、`*.apk`、`*.aab`、`*.jks`、
     `*.keystore`；验证 `git ls-files` 无 local.properties/keystore；然后提交修正后的 manifest+签名改动，
     提交新的完整 40 位 SHA（`git rev-parse HEAD`）。先例与精确步骤：
     `/Users/ln/Developer/Personal/vibelab-starter/docs/VIBELAB_RULES.md` 第 76 行（GazeDrop 扁平化导出已
     JDK17+Gradle8.13+AGP8.13.2 验证）与 checker  guidance「monorepo 请传 android/ 这类子目录」。
     android/ Gradle 工程本身已证明可干净构建；扁平化是打包/提交步骤，不是源码修复。
  2. 【slogan】`android/vibelab.yaml:6` 把 116 字符英文 slogan 换成 ≤80 码点行；已验证替换稿（49 字符，
     checker 接受）：`眼神锁定即配对，局域网隔空投送文件与 AI 上下文胶囊的 PICO Space Pro 空间应用。`
     （备选 79 字符英文：`Eye-gaze lock to beam files and AI context capsules over LAN on PICO Space Pro.`）
  3. 【tags】第 17–19 行收敛为恰好一个规范 CLI 预设键并删除复数非规范键；已验证块：
     `tags:\n    - vibelab_server_vibe_app_tag_productivity`（productivity=办公效率，最贴合文件传输/
     AI 上下文工作流；规则表把旧 `..._utilities` 映射到 `vibelab_server_vibe_app_tag_utility`，
     若归实用工具可选后者）。走网页表单而非 CLI yaml 时，可加单数 utility 键 + ≤10 字符自定义标签
     （如 局域网、隔空投送）；不要使用复数键。
  4. 【媒体】在 `android/vibelab.yaml` 第 21 行 icon 之后接线现有宽海报并补详情图；已验证行：
     `landscape: assets/banner-wide-2560x1440.png`（素材已跟踪，2560×1440、3.22 MiB）与
     `detail_images:\n    - store/detail-1.jpg\n    - store/detail-2.jpg`。正式提交必须生成 1–7 张真实
     2560×1440 详情/商店截图（头显/真机捕获或 `vibelab-starter/tools/make_poster.py`；模板媒体管线在
     `/Users/ln/Developer/Personal/vibelab-starter/store`）放到 `android/store/`（扁平化后为根 `store/`），
     每张 ≤5 MiB JPG/PNG；检查副本中通过把 docs/media 两张海报放大到 2560×1440 生成的
     `store/detail-*.jpg` 只是证明修复的占位，必须替换为真实作品图。上述编辑后 checker 在副本报告
     verdict pass `{'PASS': 21, 'WARN': 4, 'FAIL': 0}`（`gazedrop-check-fixed.json`）。
  5. 【签名开关】`android/app/build.gradle.kts` buildTypes.release（约 34–40 行）删除无条件
     `signingConfig = signingConfigs.getByName("debug")`，采用 vibelab-starter 模板
     （`/Users/ln/Developer/Personal/vibelab-starter/app/build.gradle.kts:41-43`）的已验证开关模式：
     `if ((project.findProperty("vibelab.localDebugSigning") as? String)?.toBoolean() == true) { signingConfig = signingConfigs.getByName("debug") }`，
     使默认云端 `./gradlew assembleRelease` 产出 app-release-unsigned.apk 且无签名配置，本地头显测试用
     `./gradlew assembleRelease -Pvibelab.localDebugSigning=true`。若采纳，把 `android/vibelab.yaml`
     `build.apk_path` 改为 `app/build/outputs/apk/release/app-release-unsigned.apk`
     （build.* 仅团队/checker 使用，官方 CLI 忽略）。当前行为已能无 keystore 构建且平台重签，
     故这是合规/卫生修复而非构建阻断。
  6. 【CI release 门禁 + 可选文案】`.github/workflows/ci.yml` android job（working-directory android）
     在 debug 任务后增加 release 门禁：`./gradlew --max-workers=2 assembleRelease --no-daemon`，
     并对 `app/build/outputs/apk/release/app-release.apk`（或签名修复后的 app-release-unsigned.apk）
     运行现有 zipalign/ELF 检查与 `zipalign -c -P 16 4`——今天 CI 只构建并对齐 assembleDebug，
     release 路径仅由本次人工检查证明。可选：`build.ai_tool 'Antigravity'` 11 字符过 CLI（≤20）但超网页
     表单「Other」≤10，走 CLI yaml 或用 ≤10 字符标签，并保持 `build.ai_model 'gemini-4-neon-xhigh'`
     真实；若进入 2026 PICO Space Program，在 app.description 首行加团队约定前缀
     `【PICO Space Program 参赛作品】`（前缀尚未在官方表单/PDF 逐字证实，提交前对照当期 FAQ）。
- **证据**：`/tmp/claude-takeover/cloudcheck/gazedrop-build-jdk21.log`、`gazedrop-build-jdk17.log`、
  `gazedrop-build-freshhome-jdk17.log`、`gazedrop-check-android.log/.json`、`gazedrop-check-fixed.json`、
  三个 APK 副本。

---

## 6. 统一行动清单（按优先级）

**P0 — 提交 Vibe Lab 前必须落地（5 仓，12 个阻断项）**

| 仓库 | 动作 | 验证标准 |
| --- | --- | --- |
| holovoice-xr | 建 `*-vibelab` 提升根提交仓；提交 38 MB sherpa AAR + 改 .gitignore/CI audit 白名单；修 yaml 6 项（slogan/description/tags×1/删 microphone/补 detail_images/前缀）；versionCode 2 / versionName 0.2.0 | 新仓根 `./gradlew assembleRelease` JDK17 成功；checker `--apk` 0 FAIL；zipalign -P16 通过；记录新 40 位 SHA |
| neon-coaster-xr | 提交 `game/dist` 构建产物到 `android/app/src/main/assets/web/` 并删 .gitignore 排除；同步任务 fail-fast；建提升根提交仓（或明确走 hybrid 人工审核路由并改 tech_stack）；修 yaml 17 项 | 干净克隆根构建的 release APK 内含 assets/web/index.html+chunks；checker 0 FAIL；CI 断言扩到 release APK |
| netsight-mr | 建 `netsight-mr-vibelab` 提升仓；修 slogan（75 字符稿）、tags 收敛为单个 productivity/单数 utility、接 landscape 与 1–7 张 2560×1440 detail；签名开关可选 | 修复稿已复验 19P/5W/0F；新仓全新克隆 JDK17 构建 + checker 0 FAIL；新 SHA |
| gazedrop-xr | 按 VIBELAB_RULES.md:76 建提升仓；修 slogan（49 字符稿）、tags 单 productivity（删复数键）、接 banner + 真实 detail 图；release 签名改 opt-in；CI 加 release 门禁 | 修复稿已复验 21P/4W/0F；三档构建证据可复现；新 SHA |
| openstereo-xr | 落地「tflite 随仓 + .gitignore 白名单 + 删 prepareDepthModel Exec」PR（修复已验证 APK 字节不变）；同步文档/CI 注释与模型哈希断言；随后用增强后的 checker 复跑 | 最小 PATH + JDK17 干净构建成功且日志无 prepareDepthModel；APK SHA 仍 da2d6cc5…；checker 0 FAIL |

**P1 — 全部 19 仓的提交动作（不解决则无法完成平台提交）**

1. 用 `@picoxr/pico-release-cli-cn add` 或开发者中心网页表单创建云草稿，回填 `vibelab.yaml` 的数字 `app.id`
   （当前全部为 null，属 fresh 状态）；若修复产生新 commit，以最终锁定的 40 位 SHA 为准并重新跑本报告同款检查。
2. 表单填写仓库 URL（不带 `.git`）与锁定 SHA；本报告核验的今日 SHA 见总表/各小节；提交前再 `git ls-remote` 确认远端 HEAD。
3. 网页表单通道把 icon/landscape 导出为 JPG（icon ≤4 MB、landscape ≤5 MB）；CLI yaml 通道可直接用已验证 PNG。
   4 个 monorepo 仓必须补齐 1–7 张精确 2560×1440 真实详情图（make_poster.py 从真机素材生成，禁止放大占位图正式提交）。
4. 参赛前缀 `【PICO Space Program 参赛作品】` 以当期官方表单/FAQ 逐字口径为准；赛事与提交截止
   **2026-12-19 09:00（北京时间）**，云打包+人工审核需时间，建议 12-12 前完成首次提交。
5. 所有者侧验收（云构建检查不覆盖）：PICO Space Pro 真机/adb 安装运行、控制器/凝视/手势手感、
   16KB 页设备、30 分钟浸泡（各仓 docs/SOAK_CHECKLIST.md / ROADSHOW.md 已列）；tracing-table 需先在平台侧
   确认包名 `dev.spacepro.tracing` 未被占用；tracing/photospace/holovoice 等还需完成隐私问卷字段
   （法人实体、联系邮箱、隐私 URL、年龄分级）与 release 签名路线确认。

**P2 — 批量打磨（不阻断提交）**

- 文档路径/状态漂移：gaze-repel 4 处 `/tmp/lamp-assets-venv` 与过期发布状态；fitcounter README:101
  `--offline` 示例；musicspace README:395/yaml 头「未 push」；tracespace yaml 过期注释；
  spatialfiles `rootProject.name="VibeLabStarter"` 与 debug 扩展字段；多仓 README「需 JDK21」统一为
  「JDK 17+（云 17）」。
- CI：全部仓增加/对齐 JDK17 云口径矩阵腿；gazedrop/netsight/neon 的 CI 补 release APK 构建与对齐/内容断言；
  升级触发 Node20 弃用注解的 actions 大版本；lamp-letters/focusspace 等把 vendored checker/rules 同步到 v1.2.3。
- 代码警告清理：gaze-repel?（无）、lamp-letters LampFileStore.kt 可空接收者警告、focusspace AudioFocus
  弃用、tracespace quadraticBezierTo/实验 API、musicspace MidiManager 3 条废弃、spatialpuzzle
  computeBounds 弃用、slidespace onBackPressed、holovoice R8 keep sherpa 规则（配合真机验证）。
- 工具链反哺：增强 `vibelab_check.py` 的外部工具/非 Maven 下载扫描（见 4.3），新增 `vibelab-cloudcheck`
  固化本次流水线；fan-out 工作流为每 agent 分配私有证据目录。

---

## 7. 复现方法与证据索引

**规定构建配方（每仓在干净克隆根；monorepo 仓为其 `android/` 真实 Gradle 根）：**

```bash
export JAVA_HOME="$HOME/.local/share/mise/installs/java/temurin-21"
export ANDROID_HOME="$HOME/Library/Android/sdk"
# 仅当本机 SDK 路径需要时写 gitignored local.properties：echo "sdk.dir=$ANDROID_HOME" > local.properties
./gradlew --max-workers=2 assembleRelease
# 云端 JDK17 保真：
export JAVA_HOME="$HOME/.local/share/mise/installs/java/temurin-17"   # 17.0.21
./gradlew --max-workers=2 clean assembleRelease
# 冷缓存保真：
export GRADLE_USER_HOME="/tmp/<private>/gradle-home-cold"
./gradlew --no-daemon --max-workers=2 clean assembleRelease
```

**清单与 APK 门禁：**

```bash
python3 -I /Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_check.py \
  <repo-or-gradle-root> --apk <app-release-unsigned.apk> --json
"$ANDROID_HOME/build-tools/35.0.0/zipalign" -c -P 16 4 <app-release-unsigned.apk>
git ls-remote origin HEAD        # 权威核对锁定 SHA（GitHub API 限流时的替代）
```

**官方要求原文存档**（JS 渲染页，正文从内嵌 flight/Quill Delta 解码）：
`/tmp/claude-takeover/cloudcheck/pico-requirements-full.txt`、`pico-requirements-official.txt`、
`/tmp/claude-takeover/vibelab-req.html`、`/tmp/claude-takeover/cloudcheck/req-decoded.txt`、
`focusspace-mine-req.html`、`meme-req-decoded.txt`、`requirements-latin-1.txt` 等；
规则契约：`/Users/ln/Developer/Personal/vibelab-starter/tools/vibelab_rules.json`（schema 1.0.0，证据基准 2026-12-04）
与 `/Users/ln/Developer/Personal/vibelab-starter/docs/VIBELAB_RULES.md`。

**各仓证据目录**：构建日志、checker JSON/TXT、APK 副本、zipalign/ELF 输出、签名测试均在
`/tmp/claude-takeover/cloudcheck/<repo>/` 及同级专属目录（如 `ts-mine/`、`sp-check-run/`、`osxr-work/`、
`holovoice-viblab-submit/`、`staging/`、`sign-test/`、`_gaze-prebuild-backup/`）。
注意 `/tmp/claude-takeover/cloudcheck` 为并行共享工作区，同名通用日志可能被覆盖；各仓小节引用的
唯一名日志（如 `sp-jdk17-clean-verify.log`、`slidespace-mine-cold-jdk17.log`、`gaze-build-jdk17.log`）为有效证据。

**配套申报文档**（同仓库，字段级可直接粘贴）：
- `docs/submission/vibelab/`：cloudbreath-xr、fitcounter-xr、focusspace-xr、gaze-repel-xr、gazedrop-xr、
  holovoice-xr、lamp-letters-xr、meme-museum-xr、musicspace-xr、neon-coaster-xr、netsight-mr、openstereo-xr、
  photospace-xr、slidespace-xr、spatialfiles-xr、spatialpuzzle-xr、tracespace-xr、tracing-table-xr（18 份）；
- `docs/submission/wordspace-xr.md` 及 `docs/submission/` 下早期 8 仓申报稿
  （cloudbreath/focusspace/gaze-repel/lamp-letters/meme-museum/spatialfiles/tracespace/tracing-table/wordspace）；
- `docs/submission/jty-2026/`：金陀螺奖相关材料（gazedrop/holovoice/neon-coaster/netsight/slidespace/spatialfiles）。

**边界声明**：本次检查是云构建就绪度模拟——证明锁定提交在干净副本中可由 Gradle 8.13 + AGP 8.13.2 +
JDK17/21 + 全公开依赖完整产出，并通过对齐/体积/清单/签名交接检查；所有操作对 GitHub 远端与各主检出只读
（除 /tmp 一次性副本内为验证修复所做的编辑，且未 commit/push）。最终云端结果以 PICO 平台端到端构建为准；
真机运行、头显验收与平台表单侧唯一性/资格确认不在本次范围内。

