# PICO Space Pro（PICO OS 6）打包、侧载与商店上架指南

> 依据截至 **2026-12-15** 的 PICO 官方文档、`@picoxr/pico-cli@1.0.0`、`PICO Developer Center 1.5.1`、`PICO-Intelligent-Plugins`（设计规范与校验脚本）、Vibe Lab 线上控制台云构建实测以及真机验证结果整理。中国大陆消费者商店的创建应用、提审与收款流程核对至 **2026-12-06**，赛事与 Vibe Lab 规则更新至 **2026-12-15**。

---

## 一、四条分发与安装路径总览

| 分发路线 | 适用技术栈 | 是否需要 `.apk` 打包 | 分发/上架通道 |
| :--- | :--- | :--- | :--- |
| **1. 本地开发直拉 / 侧载** | WebSpatial / Kotlin / Unity / C++ NDK | WebSpatial 不需要；其余需要 `.apk` | `pico-cli url launch` / `adb install -r` / `PDC 1.5.1` |
| **2. PICO Web App（零原生壳）** | WebSpatial + React 2.0 + `app.webmanifest` | **不需要**（Chromium M138 原生空间运行时承载） | 托管到 HTTPS + 官方 Web App / 合作提审通道 |
| **3. PICO Vibe Lab（创作者极速通道）** | `android_spatial` / `unity` / `ue` / `godot` | 需要 release `.apk`（须过 16KB 对齐校验） | `pico-release-cli-cn` (`init` -> `add` -> `commit` -> `push`) |
| **4. PICO Store（正式商店 / Early Access）** | 通过 APK 提交的应用与游戏 | 需要统一签名的 `arm64-v8a` `.apk` | [中国大陆开发者控制台](https://developer-cn.picoxr.com/newconsole/) / [其他地区开发者平台](https://developer.picoxr.com/) |

> **关键变更提醒**：**PICO Lab（旧版测试分发通道）已下线关闭**，统一由 **PICO Store** 内的 **Early Access（抢先体验）** 标签承接早期测试版本；与旧 PICO Lab 仅限免费不同，Early Access 支持**付费买断、内购（IAP）、商店搜索、上新榜与编辑推荐**。

---

## 二、WebSpatial 免 APK 原生运行规范（PICO OS 6 独有）

PICO OS 6 内置三套均基于 **Chromium M138** 的网页内核，**只有 Space Web App Runtime（`com.picoxr.webapp.runtime`）完整启用 WebSpatial 空间能力**（普通 PICO Browser 与 WebView 会自动降级为标准 2D 网页）。

### 1. 为什么在 PICO OS 6 不使用 `@webspatial/builder`
官方文档（`webspatial-docs/docs/api/builder/publish.md`）明确说明：`@webspatial/builder` 仅用于将网页包进 **Xcode / visionOS 原生混合壳（`.ipa`）** 以发布到 Apple App Store；**在已内置 WebSpatial Runtime 且支持 URLManifest 直拉的 PICO OS 6 上，无需使用 `@webspatial/builder` 打包原生外壳**。

### 2. 必备 `app.webmanifest` 配置
HTML `<head>` 中声明 `<link rel="manifest" href="/app.webmanifest" />`（MIME 需为 `application/manifest+json`，字段严格使用 `snake_case`）：

```json
{
  "name": "Spatial Workspace App",
  "start_url": "/",
  "display": "standalone",
  "icons": [
    { "src": "/icon-512.png", "sizes": "512x512", "type": "image/png" }
  ],
  "xr_main_scene": {
    "type": "volume",
    "default_size": { "width": 100, "height": 100, "depth": "1m" },
    "resizability": {
      "min_width": 50,
      "max_width": 500,
      "min_height": 50,
      "max_height": 500
    },
    "world_scaling": "dynamic",
    "world_alignment": "gravityAligned",
    "baseplate_visibility": "hidden"
  }
}
```
- `baseplate_visibility: "hidden"` 可去除系统默认不透明窗体底板，实现纯浮空透明 / Cloud Crystal 玻璃面板。

### 3. 本地调试拉起与真机 HTTP 放行
- 生产环境必须使用 **HTTPS**；真机局域网开发临时允许明文 HTTP Manifest 时，先在头显开启 WebAppService 调试模式：
  ```bash
  adb shell am broadcast -p com.picoxr.webappservice \
    -a com.picoxr.webappservice.action.TOGGLE_DEBUG_MODE --ez enable true
  ```
- 一键唤起空间运行时 `WebRouterActivity`（不要误用只开 2D 浏览器的 `--url`）：
  ```bash
  pico-cli url launch --manifest-url http://localhost:5173/app.webmanifest
  ```
- 在开发机桌面 Chrome 打开 `chrome://inspect`，即可实时断点调试头显里的空间 DOM、React 状态与网络请求。

---

## 三、原生 APK 构建门槛与 Manifest 矩阵

### 1. 各路线 `AndroidManifest.xml` 必填项

| 应用形态 | 关键 Manifest 声明 |
| :--- | :--- |
| **Spatial Compose（Kotlin 6.3.4）** | `<activity>` 配齐：<br>• `pico.spatial.windowcontainer.id`（如 `"MainPage"`）<br>• `pico.spatial.windowcontainer.style`（`"0"` 自动、`"1"` Planar、`"2"` Volumetric，或 Stage `1` Mixed / `2` Progressive / `3` Full）<br>• `android:configChanges="screenSize\|smallestScreenSize\|screenLayout\|orientation\|density\|uiMode\|keyboardHidden\|navigation\|keyboard"`<br>• `<application>` 下若使用实验 API（SDK 6.3.4+ 强制要求）：`<meta-data android:name="pico.spatial.use_experimental_api" android:value="1" />` |
| **传统 OpenXR / Unity Full Space** | `<meta-data android:name="pvr.app.type" android:value="vr" />`、`pvr.display.orientation`（按需）及 `<uses-permission android:name="org.khronos.openxr.permission.OPENXR" />` |
| **Unity PICO Spatial 模式** | 需包含 `SpatialAdapterPlayerActivity` 与 `com.bytedance.pico.spatialadapter` 运行时配置 |

### 2. 硬性二进制与图标合规要求（Android 15/16 & `PXRC-Package-R1001`）
1. **仅限 64 位 `arm64-v8a`**：拒绝纯 32 位 `.so`，构建须配置 `abiFilters.add("arm64-v8a")`。
2. **16 KB ELF 页对齐（`0x4000`）**：Vibe Lab 与 Android 16 审核脚本会核验所有 `arm64-v8a` 原生共享库是否满足 16 KB ELF LOAD 段对齐（`Validate-VibeLabApk.py`），建议使用 AGP `8.5+` 与 NDK `r27+`（开启 `extractNativeLibs=false` 保持未压缩页对齐打包）。
3. **`PXRC-Package-R1001` 分层立体图标（Space Pro 强制）**：
   - 必须包含 **2–3 个图层**（1 层不透明背景 + 1–2 层前景，1024×1024 PNG，Display P3），按 `mesh.svg` 的中心/扩展/缓冲三区构图；
   - 轮廓 SDF 由 PICO 工具链/插件生成，禁止手工硬画固定静态高光/投影；
   - 可通过 `pico-cli project icon` 或 PICO Spatial Plugin 工具生成并写入模块资源。

### 3. 用 `spacepro app build` 产出带哈希清单的 APK

本地构建与交付物料生成统一走 `spacepro app build`（详见 [`TOOLCHAIN_AND_WORKFLOWS.md` 第 6 节](TOOLCHAIN_AND_WORKFLOWS.md#6-可复现构建spacepro-toolchain-resolve-与-spacepro-app-build)）：它先经 `spacepro toolchain resolve` 注入正确的 JDK 17/21 与 `ANDROID_HOME`（避免默认 `java` 落到 Temurin 25 或 macOS stub），按工程加 `~/.cache/spacepro/locks/build-<hash>.lock` 互斥锁，同步执行 Gradle 并落脱敏日志，解析 JUnit 统计，最后对每个 APK 输出 `{variant,path,bytes,sha256,package}`（包名由 `aapt2 dump badging` 读取）。

```bash
# 预览解析出的环境与命令（无副作用）
spacepro app build --project ./your-app --jdk 17 --dry-run --json
# debug 构建 + 单测 + APK 产物清单
spacepro app build --project ./your-app --variant debug --jdk 17 --json
# release（未配置签名时 AGP 产出 app-release-unsigned.apk；云端/Vibe Lab 负责签名）
spacepro app build --project ./your-app --variant release --tasks assemble --offline --json
```

拿到信封里的 `artifacts[].sha256` 后，可直接与 `shasum -a 256 <apk>` 核对，并把同一摘要交给 `spacepro system verify-apk --package <pkg> --apk <apk> --json` 与头显已安装基包比对；构建失败时信封带 `log_path`/`log_tail`，测试失败返回退出码 `1`（`error.code=TESTS_FAILED`，与 `BUILD_FAILED` 同码、按 code 分支），工具链缺失返回 `3`（`TOOLCHAIN_MISSING`）；`system verify-apk` 的 `APK_HASH_MISMATCH` 仍返回 `5`。`--tasks assemble`/`lint` 不采集 JUnit，历史或其他变体的旧报告不会影响本次构建判定。

---

## 四、本地侧载安装方式

1. **ADB / `pico-cli` 直接安装（有线或无线调试均可）**：
   ```bash
   adb install -r path/to/app-release.apk
   # 或使用 pico-cli：
   pico-cli app install path/to/app-release.apk --replace
   pico-cli app bundle verify path/to/app-release.apk   # 校验 3D 资源 .bundle 打包完整性
   ```
2. **PICO Developer Center (`PDC 1.5.1`) 图形化安装与调试**：
   - 支持直接拖拽/导入 APK 至头显并查看性能与投屏画面。
   - **重要兼容规则**：使用 PDC 的调试串流或投屏诊断前，需先停止 PC 端和头显端的 **PICO Connect（`ps_server`）**，避免争抢桌面/流媒体句柄。

---

## 五、PICO Vibe Lab 云构建硬红线与 5 星评审标准（2026-12 实测更新）

### 1. Vibe Lab 云构建硬红线（线上控制台实测验证） `[官方口径 / Official]` + `[本仓库实测 / Field Verified]`

PICO Vibe Lab（`https://developer-cn.picoxr.com/vibelab/myapp`）面向个人/独立创作者与 AI 辅助开发作品，**免商业 ICP 备案与游戏版号**，审核周期通常约 **24 小时**。但云端自动构建机存在以下 **7 条硬红线**，任意一条不满足都会导致云端构建直接失败或审核驳回：

| # | 硬红线项目 | 云端强制规则与避坑要点 |
| :---: | :--- | :--- |
| **1** | **仅接受 GitHub 仓库 + 40 位 Commit SHA** | 控制台**不支持手工上传 `.apk`**；所有包体均由云端按指定 40 位完整 Commit SHA 克隆构建并执行**平台统一签名**（切勿向仓库提交本地签名 Keystore）。私有仓库需配置只读 Deploy Key。 |
| **2** | **单仓单应用 + 根目录即 Gradle 根** | 云端构建机强制要求 `settings.gradle(.kts)` 与 `gradlew` 位于**仓库根目录**（若把 Android 工程放在 `android/` 子目录会直接构建失败，需导出独立根目录包装仓）。 |
| **3** | **纯离线构建、严禁 Node / Python 任务** | 云端直接运行 `./gradlew assembleRelease` 且环境隔离——**无外网拉取模型、无 Node.js、无 Python**。任何在 Gradle 阶段调用 `npm`、`python3` 或在线下载 ML 权重的脚本都会直接报错；端侧模型必须合规随仓离线打包且注意许可证（例如勿内置禁止商用/产品开发的模型权重）。 |
| **4** | **架构、页对齐与体积红线** | 仅允许 **`arm64-v8a`**（严禁残留 32 位 `.so`）、全部原生库强制满足 **16 KB ELF 页对齐（`0x4000`）**、最终 Release APK 体积必须 **`< 100 MiB`**（GitHub 单文件同样 `< 100 MiB`）。 |
| **5** | **`vibelab.yaml` 元数据与素材契约** | 需对齐 `pico-release` CLI 规范：宣传语（slogan）`≤ 80` 字符、精确选择 **1 个预设分类标签**、据实填写所用 AI IDE 与 AI 模型、`1024×1024` `PXRC-Package-R1001` 2–3 层立体图标、`2560×1440` 宽幅海报 + `1–7` 张实机详情截图，且 APK `aapt2` 读取的 `app_name` 需与展示名称一致。 |
| **6** | **Spatial SDK `6.3.4` 实验性 API 清单开关** | 若调用了任意实验性空间 API，必须在 `AndroidManifest.xml` 显式添加 `<meta-data android:name="pico.spatial.use_experimental_api" android:value="1" />`，否则真机运行时直接崩溃。 |
| **7** | **防“陈旧 APK 误过检”** | 本地校验前务必确保 APK 修改时间晚于 `app/src/main`、Gradle 脚本与 `gradle/` 全部源码文件；提交前先用本地门禁复核： |

```bash
# 本地离线试构建 + APK 预检 + 空间 UI 静态门禁（提交 Vibe Lab 前必跑）
spacepro app build --project . --variant release --tasks assemble --offline --json
spacepro apk preflight --apk ./app/build/outputs/apk/release/app-release-unsigned.apk --json
spacepro system apk-audit ./app/build/outputs/apk/release/app-release-unsigned.apk --json
node tools/spatial-lint/cli.mjs --strict .
```
> 后续版本将提供一站式 `spacepro vibelab preflight` 命令，把根目录 Gradle、无 Node/Python、离线干跑、`vibelab.yaml` 与上述包体校验合并为单一门禁（见 [`TODO_ROADMAP.md`](TODO_ROADMAP.md)）。

### 2. Vibe Lab 5 星评审标准与赛事时间线（截至 2026-12-15） `[官方口径 / Official]`

- **5 星质量准入门槛**：
  - **1★（直接驳回）**：纯 2D 平面套壳移植，未做空间化适配；
  - **3★（过审基线）**：要求具备 **≥ 2 个空间窗口/面板** 且融合 **≥ 2 项原生空间特性**（如 3D 实体/模型、空间锚点、眼手自然交互、彩色透视 MR 融合等）；
  - **4★–5★（重点推荐）**：多窗协作完整、符合 Cloud Crystal 视觉美学与人体工学（`>=60dp` 命中区）、通过连续 **30 分钟无崩溃** 稳定性验证。
- **2026–2027 关键赛事节点（2026-12-15 状态刷新）**：
  - **金陀螺奖（2026）**：已于 **`2026-12-06` 截止申报**（已归档，公开展示页请确保仓库主干名称与已提交无侵权名称一致）。
  - **PICO Space Program 2026 中国区开发者大赛**（[spaceprogram-cn.picoxr.com](https://spaceprogram-cn.picoxr.com/)）：作品提交截止 **`2026-12-19 09:00 UTC+8`**（线下真机测期至 `12-18`，初筛 `12-19`–`12-23`，入围公布 `12-24`，北京线下决赛 **`12-26`**）。通过 Vibe Lab 提交参赛须在简介前缀标注 **`【PICO Space Program 参赛作品】`**（官方亦提示配合 `【PICO开发者大赛参赛作品】` 赛区标签，具体以提交页实时要求为准），硬门槛为**多窗口支持 + 30 分钟无崩溃**，**开源与可二次开发有额外加分**。
  - **Global "Build with AI" — PICO Space Program（海外 Devpost）**：提交截止 **`2027-02-01 12:00 PM PT`**，支持官方 PICO Emulator 评审。

### 3. Vibe Lab CLI 发布流程与 PICO Store 中国大陆消费者商店提审清单

#### A. PICO Vibe Lab（`pico-release` CLI）
官方提供 `pico-release` CLI（通过 `pico-cli tool list --format json` 解析当前区域的真实可执行名，中国区为 `pico-release-cli-cn`；注意美国区暂不可用）：

```bash
# 1. 初始化 vibelab.yaml（或在已有应用上 --from-app <id>）
pico-release-cli-cn init --json

# 2. 将源码与 vibelab.yaml 推送到 GitHub（仓库根目录含 gradlew；单文件 < 100 MB）
# 3. 申请云端草稿 app.id 并回写到 vibelab.yaml
pico-release-cli-cn add --json

# 4. 同步元数据标签、Commit SHA 与宣传图到草稿并自动区分“资料更新 / 版本更新”
pico-release-cli-cn commit --json

# 5. 提交审阅并轮询审核状态
pico-release-cli-cn push --wait --interval 10s --timeout 30m --json
pico-release-cli-cn state <APP_ID> --json
```

#### B. PICO Store 中国大陆消费者商店提审清单

> **补充官方口径（付费 / 版号）**：根据官方生态团队 2026-12 答复，纯**付费买断游戏或付费 DLC（不含应用内购 IAP）**不要求中国大陆游戏版号（ISBN）；若涉及商业内购或平台结算，请按开发者控制台正式合规指引办理。

1. **创建应用。** 用 PICO 账号登录中国大陆开发者控制台，创建或选择发布组织。在「我的应用」点击「创建应用」，填写应用名称并选择发布平台。组织创建后即可建应用，主体资质可随后认证。[创建应用](https://developer-cn.picoxr.com/document/distribute/create-an-app/)
2. **付费内容。** 发布付费下载或含内购的应用时，需填写收款资料，并按个人或企业身份签署相应分发协议。中国大陆个人开发者在大陆消费者商店结算时填写抖音 UID。完全免费的应用可以跳过这两步。[应用分发概览](https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/) · [填写收款信息](https://developer-cn.picoxr.com/document/distribute/complete-payment-information/)
3. **提交正式应用。** 组织通过主体资质认证后，打开应用卡片，依次选择「应用发布 → 应用提交 → 正式应用 → 创建新版本」。选择「消费者商店（中国大陆）」，关联应用信息版本和正式构建版本，再点击「提交审核」。审核通过后，平台按所选发布方式上架。[发布正式应用](https://developer-cn.picoxr.com/document/distribute/formal-app/)

- **三大包体硬不变量**（每次发版不可破坏）：
  1. `applicationId`（包名）跨版本与跨渠道必须完全一致；
  2. 签名证书（Keystore）必须永久一致（否则无法覆盖升级，且账号/OIDC/社交平台服务校验失败）；
  3. `versionCode` 必须严格高于当前所有已提交与线上版本。
- **PXRC（PICO XR Check）三项审核**：
  1. **App Information Review**：本地化中/英名称、简介、更新说明、截图/视频、年龄分级、隐私政策、`PXRC-Package-R1001` 分层图标与单启动入口校验。
  2. **App Content Review**：严格区分 **中国大陆版** 与 **海外全球版** 合规内容标准。
  3. **App Functionality Review**：检查 `arm64-v8a` 全 64 位架构、冷/热启动稳定性、帧率与热耗。付费应用必须启用 PICO 用户权限校验（Entitlement Check），PICO 也建议免费应用启用。[用户权限校验](https://developer-cn.picoxr.com/document/unity/user-entitlement-check/)
- **入库素材库**：如仓库附带 `store/` 素材目录，请按统一命名约定维护 `LEDGER.json` 台账与 `SHA256SUMS`，并在提交前完成脱敏审查与签名包实拍复核。

---

## 六、官方 Good Cases 与设计反例避坑表（`CE-001`–`CE-016`）

官方推荐参考开源样例（`github.com/Pico-Developer` & `webspatial.dev/showcase`）：
- **Kotlin Spatial Compose 旗舰范例**：[`PICO-Spatial-SDK-Sample-WelcomeSpace`](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-WelcomeSpace)（同时演示 Planar + Volumetric + Full Space Stage 联动、跨容器 `bundle` IPC 与单手拖拽旋转/捏合缩放）与 [`PICO-Spatial-SDK-Sample-SpatialUI`](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialUI)（Cloud Crystal 材质、`TabBarPlacement.Left` 配合 `followViewpoints`、工具栏与弹窗）。
- **WebSpatial 官方范例**：`sample-solarsystem`、`sample-techshop`、`WebSpatialPlayground`、`doubaodemo`。

来自官方 `PICO-Intelligent-Plugins`（`pico-spatial-app-designer`）的典型设计避坑要点：
- **注视隐私与防疲劳**：WebSpatial 严格保证用户未捏合确认前眼动注视**不触发** `:hover` 与 JS 事件，仅在捏合瞬时同时派发 `pointerover/enter/down`；原生开发也应克制高频眼动触发的音效/跳变，避免扫视疲劳。
- **高频反例（避坑对照）**：
  - `CE-001`：不要叠加多层冗余不透明背板（应保持单层 Cloud Crystal 系统半透材质，且 Volumetric 容器内的 2D 面板要有清晰承载面）；
  - `CE-004` / `CE-012`：避免同一视图出现互相抢夺焦点的双标题栏、或常驻冗余工具与重复层级导航；
  - `CE-008`：不要对不可滚动区域错误声明滚动溢出标记；
  - `CE-010` / `CE-014`：优先使用 Spatial UI 标准组件与高对比主操作填充色，不要在自定义底色上画糊掉边界的自绘控件；
  - `CE-011`：独立面板/弹窗操作必须具备完整闭环（打开、确认/反馈、取消/关闭、错误恢复）。
