# PICO Space Pro 直连规则建议（Clash/mihomo · FlClash）

> 状态：**只读分析与规则建议**。本文未修改任何实际配置（FlClash profile、Clash 配置、路由、DNS），未对头戴执行任何写操作或设备命令；所有结论来自本仓库文档、本机历史会话中的实测记录（trace 语境）、系统包名与 2026-12-04 的公开资料核验。
>
> 日期：2026-12-04
> 适用对象：PICO Space Pro（代号 Swan，型号 `B3110`，PICO OS 6 / Android 16，国行账号 + 中国大陆网络）；头显端 FlClash（包名 `com.follow.clash`，mihomo 内核，安装脚本见 [`../../scripts/install-flclash-apk.sh`](../../scripts/install-flclash-apk.sh)），以及在 Mac/PC 上使用同一套 mihomo/Clash 规则的接收端。
> 配套文档：[`../WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md)（头显 `:3342` HTTP-FLV 投屏与 mDNS 真机定型）、[`../TOOLCHAIN_AND_WORKFLOWS.md`](../TOOLCHAIN_AND_WORKFLOWS.md)（PDC / PICO Connect 下载与互斥）、[`../SPATIAL_DEV_ROUTES.md`](../SPATIAL_DEV_ROUTES.md)（Spatial SDK Maven 源）、[`../OS6_APP_EXPLORATIONS.md`](../OS6_APP_EXPLORATIONS.md)（国区商店调研）、[`../research/claude-sweep/pico-store-clones.md`](../research/claude-sweep/pico-store-clones.md)（商店 API 实测）。

---

## 0. 结论速览

1. **国行 PICO 的核心流量几乎全部落在两个自有品牌后缀上**：`picoxr.com`（现行主品牌域，含 `www / store / developer(-cn) / touping / cast / lf-streaming-archives` 等）与 `picovr.com`（旧品牌域但仍大规模承载账号护照、商店 API、固件 OTA、静态 CDN）。另有 PDC 安装包专用下载域 `dlpicoxr.com` **不被** `picoxr.com` 后缀覆盖，需要单独加。
2. 这些国行端点大量 CNAME 到中国大陆 CDN/调度（字节 CDN、网宿 Kunlun、华为云 CDN、阿里云等），**默认应走 DIRECT**。绕海外代理回连可能导致商店/账号/OTA/投屏变慢、登录风控或连通性探测失真。中文社区直连规则集（geek5nan `china_max`、TrevorLee `DIY_DIRECT`、lincanyi `SelfDirect`、Noktomezo `prefer-direct`）均把 `picoxr.com` / `picovr.com` 归入直连。
3. **局域网投屏/串流数据面根本不走公网域名**：头显 `PicoCast`（`com.pvr.picocast`）在 `wlan0:3342` 提供 HTTP-FLV，mDNS UDP/5353 负责发现。私网段（`10/8`、`172.16/12`、`192.168/16`、Tailscale `100.64/10`、链路本地与多播）必须 DIRECT 且置于 TUN 劫持之前。
4. **共享字节系 CDN/云后缀（`bytedance.com`、`bytegoofy.com`、`byteimg.com`、`bytecdn.cn`、`applogcdn.com`、`volcengine.com`、`volces.com`、`snssdk.com` 等）不要按"PICO 域名"做后缀级直连或代理**：它们同时承载抖音、豆包/Seedance 等 AI 能力、火山引擎与大量第三方桶。PICO 专项规则只写 PICO 自有域；共享域仅在有设备侧抓包证据后按精确主机名处理。
5. 规则块应放在 profile `rules:` 的**最前部**，早于通用 `GEOSITE`/`GEOIP`、通用字节规则、rule-provider 与 `MATCH` 兜底，避免被订阅里把 `picoxr.com` 归入代理的规则集（如 vrbeeshop `vrbee_proxy.yaml`）抢先命中。

置信度总评：核心三后缀 + 私网规则 = **高**（官方页面/制品实测 + 本机 trace + 多份社区规则 + 固件清单多源一致）；分组内具体主机映射 = **高/中**（见下表）；共享字节域取舍与 OS6 AI 后端 = **中/待补证**。

---

## 1. 推荐直连的 DOMAIN-SUFFIX 清单（按服务分组，附证据与置信度）

证据标记：

- **[trace]**：本机 2026-12 多代理会话转录中的实测输出（curl 状态码、客户端运行日志、投屏短码会话、前端 JS 逆向、`adb ss/netstat` 记录）。
- **[APK]**：头显/脚本中确认的系统包名、服务与端口。
- **[repo]**：本仓库已落地文档（路径见上）。
- **[公开]**：2026-12-04 抓取的官方页面/内嵌 JSON、DNS/证书透明度核验、社区规则原文（来源清单见 §5.3）。

置信度：**高** = 两类以上独立证据一致或本仓真机记录；**中** = 单一公开来源（CT 枚举/社区清单）或仅 DNS 存活、语境间接；**低** = 仅搜索摘要/历史残留/测试环境。

### 1.1 商店（Store）

| 规则后缀（DOMAIN-SUFFIX） | 覆盖的关键主机与服务 | 证据来源 | 置信度 |
|---|---|---|---|
| `store.picoxr.com` | 中国区 PICO 商店 Web：专区页、搜索、商品详情（如 `/cn/detail/1/...`） | [repo] `OS6_APP_EXPLORATIONS.md` 中 30 个商店链接与 55 个搜索词调研；[公开] 官网导航/页脚 | 高 |
| `appstore-cn.picoxr.com` | 国行商店公开 API：`/api/app/v1/ranking/list`（六榜）、`/api/app/v1/comment/comments`（评论分页） | [repo] `research/claude-sweep/pico-store-clones.md` 记录 2026-12-04 实际调用并取到榜单/114 条评论 | 高 |
| `mall.picoxr.com` | 官方硬件商城（官网导航键 `mall.picoxr.com?channel=OfficalWebsiteTop`，cn allowlist，含 Space Pro/扩展坞商品） | [公开] 官网内嵌导航 JSON；[repo] 新调研语料命中 6 次 | 中-高 |
| `appstore.picovr.com` | 旧国行商店 API（仍解析到字节 CDN） | [公开] CertSpotter CT 枚举 + DNS 存活 | 中 |
| `store-global.picoxr.com` | 全球商店 Web（如 `/global/detail/1/2367`，Akamai 边缘） | [repo] `SPATIAL_GAME_STUDIES.md` 商品链接；[公开] 官网引用、DNS 活 | 中（国行日常不命中；动作可选，见 §2.3） |
| `us-appstore.picovr.com` | 旧全球商店 API（CNAME 到 `us-west-2.elb.amazonaws.com`） | [公开] CT + DNS CNAME | 中（海外分区） |

### 1.2 账号 / 鉴权 / 设备授权（Account）

> 本组是**最不能绕代理**的一类：登录、OAuth、付费应用许可校验走海外出口可能触发风控或回调失败。社区固件屏蔽表 PicoFck 在全域屏蔽 `*picovr*`/`*picoxr*` 的同时，专门把下列登录必需域加 `@@important` 白名单。

| 规则后缀 | 覆盖主机与服务 | 证据来源 | 置信度 |
|---|---|---|---|
| `api.passport.picovr.com` | 账号 passport API（登录核心） | [公开] PicoFck（声明取自 Pico 4 国行固件 5.8.2）白名单 `@@||*api.passport.picovr.com^$important`；DNS 活（字节 CDN） | 高 |
| `user-api.picovr.com` | 用户 API | [公开] PicoFck 登录白名单；DNS 活 | 高 |
| `user.picovr.com` | 用户服务 | [公开] PicoFck 白名单；DNS 活 | 高 |
| `avatar.picovr.com` | 头像/虚拟形象 | [公开] PicoFck 白名单；DNS 活 | 高 |
| `sso.picovr.com`、`oauth.picovr.com`、`api-cn.picovr.com`、`api.picovr.com` | 旧/现行 SSO、OAuth、国行 API | [公开] DNS 均活、字节 CDN 调度 | 中-高 |
| `sso.picoxr.com`、`user.picoxr.com` | 中国区 SSO 与用户服务（新品牌域） | [公开] DNS/CNAME 核验活 | 中-高 |
| `matrix-cn.picovr.com` | 国行 matrix 服务 | [公开] PicoFck 规则整体屏蔽 `*matrix-cn.picovr*` 并注释"for login once"需临时放行 → 说明登录链路依赖；DNS 活 | 中 |
| `pico-license-device.picovr.com` | 设备授权/Entitlement（付费应用许可校验） | [公开] PicoFck 屏蔽关键词 `*pico-license-device*`；DNS CNAME `direct.toutiao-other-v3.lq.bytelb.net`（字节 LB） | 中（伞后缀 `picovr.com` 已覆盖，无需单列） |
| `user-global.picoxr.com`、`us-passport.picovr.com`、`user-us.picovr.com` | 全球账号/用户（Akamai / AWS `us-west-2`） | [公开] CT + DNS | 中（海外分区，见 §2.3） |

注：`user-pico-boe.bytedance.net`、`user-pico-openapi-boei18n.bytedance.net` 是固件配置里出现的字节 **BOE 内网测试环境**，解析为 `10.x` 内网地址，公网不可达，**不要**写进公网规则。

### 1.3 更新 / OTA / 制品下载（Update）

| 规则后缀 | 覆盖主机与确切用途 | 证据来源 | 置信度 |
|---|---|---|---|
| `alistatic.pui.picovr.com` | **国行 PICO OS 固件整包**：`/<版本>-RELEASE-user-<代号>-<构建>.zip`，覆盖 `phoenix`(PICO 4)、`sparrow`(PICO 4 Ultra)、`neo3`、`merline` 等，版本 5.9.9–5.14.4，单包可达 5.6 GB；同域托管国行 Cast APK 与 `RemotePlayAssistant_*_国内.dmg` | [公开] 官网 `/cn/software/pico-cast` 内嵌软件目录 JSON 的 `deviceDown[].link.cn`；抽查固件 zip HEAD 返回 200 | 高 |
| `static.us-pui.picovr.com` | 全球固件整包（同 JSON `link.global`，网宿 Kunlun 调度） | [公开] 官网目录 + DNS | 中-高 |
| `lf-streaming-archives.picoxr.com` | **PICO Connect / 互联（Swan 线 v20.6.7）现行制品库**：`/obj/pico-streaming-public/deploy_artifacts/pico_connect_pc_swan/.../PICOConnect-v20.6.7.8-*.exe`、`...-darwin-universal-CN.dmg`；更新检查 JSON `.../macOS_universal/20.6.x_update_v2.json` | [trace] 已安装 PICO Connect 客户端运行日志（2026-12-02 20:23–20:25）反复 GET 该 update JSON 返回 200 并 `report tracking data`；agent curl 核对 JSON（deploy_version 20.6.5.1）；安装包 HEAD 200；[repo] `TOOLCHAIN_AND_WORKFLOWS.md` 同主题 | 高 |
| `p3-pico-website-sucai-cn.picovr.com` | 国行官网素材 TOS 桶：`com.pico.screencastmain-cnRelease-1.4.0-10004000-cb845dd-20261126.apk`（PICO Cast 国行 1.4.0，2026-11-26 构建）、官网 App APK | [公开] 官网软件页下载链接；APK HEAD 200 | 高 |
| `source.picovr.com` | 旧下载源（如 `RemotePlayAssistant_2.3.0.0_cn_20220802_signed.exe` 旧串流助手/飞屏） | [公开] 官网软件目录；DNS 活（网宿） | 中 |
| `zstatic.picovr.com` | 全球静态资源（CNAME CloudFront） | [公开] CT + DNS | 中 |
| `astatic-pui.picovr.com`、`pui.picovr.com`、`sdk.picovr.com` | PUI 静态资源 / SDK 下载 | [公开] CT 枚举 + DNS 活 | 中 |
| `dlpicoxr.com` | **PICO Developer Center（PDC）桌面端安装包专用域**：`lf-picodevelopercenter.dlpicoxr.com/obj/tron-demo-sg/.../picodevelopercenter-v1.5.1-darwin-arm64.dmg`（及 x64/win32） | [repo] `TOOLCHAIN_AND_WORKFLOWS.md` 第 15–17 行官方直链（已 HEAD 校验/下载）；[公开] CT 枚举 `%.dlpicoxr.com` | 高（PC/Mac 侧开发者场景） |

> 注意：trace 中还出现过 `lf-picodevelopercenter.picoxr.com`（3 次）这一旧/并行主机名，它已被 `DOMAIN-SUFFIX,picoxr.com` 兜底；现行文档直链在 `dlpicoxr.com`，两者都要覆盖。

### 1.4 互联串流（PICO Connect / Streaming）

| 规则后缀 | 用途 | 证据来源 | 置信度 |
|---|---|---|---|
| `picoxr.com`（伞后缀，见 §1.7） | PICO Connect 客户端回源更新/制品（`lf-streaming-archives.picoxr.com`）、账号与配置 | [trace] PICO Connect 客户端日志；[APK] 头显端 `com.picovr.picostreamassistant`（MirrorCastService，trace 中 PID 26784 运行中）；PC 端 `ps_server` | 高 |
| 私网 IP-CIDR（见 §3.1） | PICO Connect 局域网发现与串流数据面 | [repo] `WIRELESS_AND_NETWORKING.md` 第一节 mDNS/无线 ADB、第五节 :3342；[repo] `TOOLCHAIN_AND_WORKFLOWS.md` PDC 与 PICO Connect 互斥规则 | 高 |
| `pis-test-stream.picoxr.com` | PIS 测试串流域（CT 可见，字节 CDN） | [公开] CertSpotter CT；无权威服务说明 | 低（伞后缀已覆盖，不单独加） |

### 1.5 投屏（Screen Cast / 网页投屏）

| 规则后缀 | 覆盖主机与机制 | 证据来源 | 置信度 |
|---|---|---|---|
| `touping.picoxr.com` | **国行官方网页投屏入口**：头显「投屏 → Chrome/Edge 浏览器」给出带短码会话地址（形如 `touping.picoxr.com/<短码>`，用户在 trace 中亲自报出投屏码）；会话 URL 实测 `HTTP/2 200`（Tengine）；无码根路径在 Chrome 无障碍快照中显示「投屏地址错误，请检查后重试」。trace 命中 66 次，为全语料最高频 PICO 域 | [trace] agy_00/01/02/04/05/07 及 checkpoints 中 curl 核验、Chrome 桥读取、投屏码与 OBS 场景记录；[APK] `com.picoxr.mirrorcast`（PICO 投屏 / MirrorCastActivity） | 高 |
| `cast.picoxr.com` | **全球 PICO Screencast 网页应用**（同一 `pico_cast_web_online` 前端，SG/apsinf 部署，源站字节 TLB、边缘 Akamai）；`GET /api/cast/info` 返回结构化 JSON（带 `log_id`）；设备码页 chunk 含 `/api/cast/info` | [公开] 直接抓取首页/JS/API（2026-12-04）；官网 `/uk/software/pico-cast`、`/global/blog/vr-casting` | 高 |
| `lf3-statics-cn.picovr.com` | 国行网页投屏前端静态资源：`/obj/pico-fe-cn/pico/pico_cast_web_online/static/js/main.b06d9d9d.js`、`57.bcc0bf87.js`（trace 中逆向 grep `ws/wss/RTCPeerConnection` 与投屏文案）；兼托管官网配图/备案图 | [trace] JS 抓取与逆向；[公开] 官网页 host 提取 | 高 |
| `lf16-statics.picovr.com` | 海外投屏前端：`/obj/pico-fe-sg/pico/pico_cast_web_online/static/js/main.*.js`（`cast.picoxr.com` HTML 引用） | [公开] 抓取 `cast.picoxr.com` HTML/JS | 中-高 |
| `screen.picoxr.com` | 投屏备用固定域名候选 | [trace] 仅 3 次且全部来自搜索词/搜索摘要（"固定域名如 touping... 或 screen.picoxr.com"），无实测会话 | 低（伞后缀已覆盖，无需单列） |
| `connectivitycheck.picovr.com` | 国行系统网络连通性探测（`GET /` 返回 403 为探测端点常态） | [公开] PicoFck 清单；CorleoneSalute VR-Ecosystem；DNS 活（阿里云北京） | 高（建议 DIRECT，理由见 §3.2） |
| `connectivitycheck-global.picovr.com` | 全球连通性探测 | [公开] tdsq369 `pb.list` 拦截节；PicoFck（规则中注释放行）；DNS 活 | 中-高（直连或可选 REJECT，见 §1.6 注） |

投屏媒体数据面（`http://<头显IP>:3342/cast`、`/test.flv`）是私网流量，见 §3。

### 1.6 开发者平台 / 社区 / 企业 / 赛事（Developer & Community）

| 规则后缀 | 用途 | 证据来源 | 置信度 |
|---|---|---|---|
| `developer-cn.picoxr.com` | 中国开发者平台/文档/新闻/支持（空间网格、材质、VideoMaterial、OS6 FAQ、离线升级文档） | [repo] 多份文档引用；[trace] codex 子代理实际检索 Web 文档；[公开] OS 5.9.0 中文公告 | 高 |
| `developer.picoxr.com` | 全球开发者平台/文档（Spatial SDK、设计规范 56×56dp 热区、`/llmstxt/`；Akamai） | [repo] 29 处引用；[trace] developer 子代理大量使用；[公开] 活 | 高（归属）；国行网络体验中 |
| `spaceprogram-cn.picoxr.com` | PICO Space Program 2026 中国区大赛官网/报名/规则 PDF | [trace] 用户亲自贴出域名并表示参赛，会话产出报名草稿；agy_11 HTTP 200 核验；[repo] `CONTESTS_AND_AWARDS.md` | 高 |
| `bbs.picoxr.com` | 现中文官方论坛（旧中文开发者社区迁移入口之一，如 `/category/152`） | [repo] `TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`、`pico-dev-account.md` | 高 |
| `bbs.picovr.com` | 旧 BBS 域，官网页仍引用（与 `bbs.picoxr.com` 同 CDN 调度） | [公开] 官网页面 host 提取 + DNS 活 | 中-高 |
| `community.picoxr.com` | 全球社区（如 `/eu/category/...`，Akamai edgekey） | [repo] `research/claude-sweep/pico-dev-account.md` | 中 |
| `business-cn.picoxr.com`、`business.picoxr.com` | PICO Business 企业站（国行 `/cn/doc/EnterpriseAPI-Others`、全球 `/us/doc/MDM-device`） | [公开] 官网导航 + WebSearch 文档页 | 中-高 |
| `lbe.picoxr.com` | PICO 大空间/LBE 线下内容发行平台（`/distribution`、`/docs/lbe/desc`） | [repo] `research/claude-sweep/pico-dev-account.md`、`monetization.md` | 中-高 |
| `booking.picoxr.com` | 新品体验预约（官网导航 `nav_1st_swan_booking`，Space Pro/Swan 预约，cn allowlist） | [公开] 官网内嵌导航 JSON | 中 |
| `pico-interactive.com` | 旧企业/开发者品牌域兜底：`developer-global.pico-interactive.com` 仍解析（Akamai edgekey）；`developer-cn.pico-interactive.com` 已关停并迁移至 Freshdesk + GitHub `Pico-Developer/*` + `bbs.picoxr.com` | [repo] `TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md` 记载关停；[公开] DNS/CT；CorleoneSalute VR-Ecosystem 收录 | 中（兜底可选） |

非 PICO 自有但开发者常用的第三方入口（**不进 PICO 直连块**，跟随既有规则）：`picodevsupport.freshdesk.com`（官方工单）、`pico-space-program.devpost.com`（全球大赛）、`github.com` / `raw.githubusercontent.com`（官方组织 `Pico-Developer`、`picoxr` 与 FlClash 自身发布）。

> 遥测端点说明：`log.picoxr.com`（国行日志/埋点，字节 CDN，`/` 返回 404）与 `log-global.picoxr.com`（全球，Akamai）被伞后缀覆盖、默认 DIRECT。**直连不等于放行遥测**：若目标是去隐私上报，可在 PICO DIRECT 块**之前**加精确拦截（社区已验证的最小两点，见 [tdsq369/clashgz `pb.list`](https://github.com/tdsq369/clashgz) 第 9–11 行）：
>
> ```yaml
> # 可选：PICO 日志/连通性遥测拦截（放在 PICO DIRECT 块之前；先验证登录/商店/投屏正常）
> - DOMAIN-SUFFIX,log-global.picoxr.com,REJECT
> - DOMAIN-SUFFIX,connectivitycheck-global.picovr.com,REJECT
> ```
>
> 不建议照搬 [LordArrin/PicoFck](https://github.com/LordArrin/PicoFck) 的全域屏蔽：它默认 `||*picovr*^`、`||*picoxr*^` 全杀，必须手工为 `api.passport`、`user-api`、`user`、`avatar` 加 `@@important` 白名单，且其 `||*akamai.com*^` 通配会误伤大量非 PICO 服务。

### 1.7 品牌主后缀兜底（核心两条）

| 规则后缀 | 覆盖范围 | 证据来源 | 置信度 |
|---|---|---|---|
| `picoxr.com` | 全部 `*.picoxr.com`（含上表未列全的新子域、`www`、各区域路径主机） | 多份社区规则直接整后缀收录：[vrbeeshop/mihomo_rules `vrbee_proxy.yaml`](https://github.com/vrbeeshop/mihomo_rules) 第 53–54 行（该集归代理，语境为海外 VR 用户）；[geek5nan/rules `china_max/part-19.list`](https://github.com/geek5nan/rules) 第 3123 行（归直连）；Energetic3906、Nemu-x、dorian6996、dartraiden、legiz-ru、Noktomezo 等均收录 | 高 |
| `picovr.com` | 全部 `*.picovr.com`（账号/商店/OTA/旧 CDN/旧论坛） | 同上：geek5nan 第 3122 行、TrevorLee `DIY_DIRECT.list` 第 26 行（`# PICO` 节）、lincanyi `SelfDirect.list` 第 136 行、Noktomezo `prefer-direct.yaml` 第 404–405 行 | 高 |

> 注意区分同名无关域：`picooc.com` 是 PICOOC 体脂秤、`picosmos.net` 是 Picosmos C++ 库，与 PICO XR 无关，**不要**加入本清单（geek5nan 列表中它们与 `picovr/picoxr` 同段但互不相干）。

### 1.8 可直接粘贴的规则块（推荐落地形态）

把下面整段并入 FlClash 当前 profile 的 `rules:` **顶部**（在任何订阅 rule-provider、`GEOSITE`/`GEOIP`、通用字节规则与 `MATCH` 兜底之前）。动作均为 `DIRECT`；语法为 Clash/mihomo 通用，FlClash（mihomo 内核）直接兼容。

```yaml
# ================= PICO Space Pro 直连规则（2026-12-04 建议）=================
# 顺序原则：本段置于 rules: 最前；更具体的可选代理覆盖要放在本段之前。
# 依据：本仓 docs/handoff/PICO_DOMAINS_DIRECT.md（证据与置信度见该文档）。

# --- 局域网 / 私网 / 多播：投屏 :3342 HTTP-FLV、mDNS 发现、无线 ADB、Tailscale ---
- IP-CIDR,<private-ip>/8,DIRECT,no-resolve
- IP-CIDR,<private-ip>/12,DIRECT,no-resolve
- IP-CIDR,<private-ip>/16,DIRECT,no-resolve
- IP-CIDR,<tailnet-ip>/10,DIRECT,no-resolve      # Tailscale CGNAT 段（tailcat / 官方 Tailscale）
- IP-CIDR,169.254.0.0/16,DIRECT,no-resolve     # 链路本地
- IP-CIDR,224.0.0.0/4,DIRECT,no-resolve        # IPv4 多播（mDNS 224.0.0.251）
- IP-CIDR6,fe80::/10,DIRECT,no-resolve         # IPv6 链路本地
- IP-CIDR6,ff02::/16,DIRECT,no-resolve         # IPv6 多播（mDNS ff02::fb）

# --- 商店：国行商店 Web/API、硬件商城、旧商店 API、全球商店 ---
- DOMAIN-SUFFIX,store.picoxr.com,DIRECT
- DOMAIN-SUFFIX,appstore-cn.picoxr.com,DIRECT
- DOMAIN-SUFFIX,mall.picoxr.com,DIRECT
- DOMAIN-SUFFIX,appstore.picovr.com,DIRECT
- DOMAIN-SUFFIX,store-global.picoxr.com,DIRECT

# --- 账号 / 鉴权 / 设备授权：登录与付费校验，勿绕代理 ---
- DOMAIN-SUFFIX,api.passport.picovr.com,DIRECT
- DOMAIN-SUFFIX,user-api.picovr.com,DIRECT
- DOMAIN-SUFFIX,user.picovr.com,DIRECT
- DOMAIN-SUFFIX,avatar.picovr.com,DIRECT
- DOMAIN-SUFFIX,sso.picovr.com,DIRECT
- DOMAIN-SUFFIX,oauth.picovr.com,DIRECT
- DOMAIN-SUFFIX,api-cn.picovr.com,DIRECT
- DOMAIN-SUFFIX,api.picovr.com,DIRECT
- DOMAIN-SUFFIX,sso.picoxr.com,DIRECT
- DOMAIN-SUFFIX,user.picoxr.com,DIRECT
- DOMAIN-SUFFIX,matrix-cn.picovr.com,DIRECT

# --- 更新 / OTA / 制品：固件整包、PICO Connect 与 PDC 安装包、更新 JSON ---
- DOMAIN-SUFFIX,alistatic.pui.picovr.com,DIRECT
- DOMAIN-SUFFIX,static.us-pui.picovr.com,DIRECT
- DOMAIN-SUFFIX,astatic-pui.picovr.com,DIRECT
- DOMAIN-SUFFIX,pui.picovr.com,DIRECT
- DOMAIN-SUFFIX,sdk.picovr.com,DIRECT
- DOMAIN-SUFFIX,lf-streaming-archives.picoxr.com,DIRECT
- DOMAIN-SUFFIX,p3-pico-website-sucai-cn.picovr.com,DIRECT
- DOMAIN-SUFFIX,source.picovr.com,DIRECT
- DOMAIN-SUFFIX,zstatic.picovr.com,DIRECT
- DOMAIN-SUFFIX,dlpicoxr.com,DIRECT            # PDC 安装包专用域（不被 picoxr.com 覆盖）

# --- 互联串流 / 网页投屏：入口、信令、前端静态、连通性探测 ---
- DOMAIN-SUFFIX,touping.picoxr.com,DIRECT      # 国行网页投屏入口（touping.picoxr.com/<短码>）
- DOMAIN-SUFFIX,cast.picoxr.com,DIRECT         # 全球 PICO Screencast
- DOMAIN-SUFFIX,lf3-statics-cn.picovr.com,DIRECT
- DOMAIN-SUFFIX,lf16-statics.picovr.com,DIRECT
- DOMAIN-SUFFIX,connectivitycheck.picovr.com,DIRECT
- DOMAIN-SUFFIX,connectivitycheck-global.picovr.com,DIRECT

# --- 开发者平台 / 社区 / 企业 / LBE / 预约 / 旧域兜底 ---
- DOMAIN-SUFFIX,developer-cn.picoxr.com,DIRECT
- DOMAIN-SUFFIX,developer.picoxr.com,DIRECT
- DOMAIN-SUFFIX,spaceprogram-cn.picoxr.com,DIRECT
- DOMAIN-SUFFIX,bbs.picoxr.com,DIRECT
- DOMAIN-SUFFIX,bbs.picovr.com,DIRECT
- DOMAIN-SUFFIX,community.picoxr.com,DIRECT
- DOMAIN-SUFFIX,business-cn.picoxr.com,DIRECT
- DOMAIN-SUFFIX,business.picoxr.com,DIRECT
- DOMAIN-SUFFIX,lbe.picoxr.com,DIRECT
- DOMAIN-SUFFIX,booking.picoxr.com,DIRECT
- DOMAIN-SUFFIX,pico-interactive.com,DIRECT

# --- 品牌主后缀兜底：覆盖所有未单列的 *.picoxr.com / *.picovr.com ---
- DOMAIN-SUFFIX,picoxr.com,DIRECT
- DOMAIN-SUFFIX,picovr.com,DIRECT
# ========================== PICO 直连规则结束 ==========================
```

可选覆盖（若实测全球分区主机在直连下慢/不可达，把这些规则**加到 PICO 块之前**并把动作改成你的代理组；不要把整个 `picoxr.com` 改成代理）：

```yaml
# - DOMAIN-SUFFIX,developer.picoxr.com,<你的代理组>
# - DOMAIN-SUFFIX,store-global.picoxr.com,<你的代理组>
# - DOMAIN-SUFFIX,community.picoxr.com,<你的代理组>
# - DOMAIN-SUFFIX,cast.picoxr.com,<你的代理组>
# - DOMAIN-SUFFIX,user-global.picoxr.com,<你的代理组>
# - DOMAIN-SUFFIX,us-passport.picovr.com,<你的代理组>
# - DOMAIN-SUFFIX,us-appstore.picovr.com,<你的代理组>
# - DOMAIN-SUFFIX,shop-checkout-global.picoxr.com,<你的代理组>  # CNAME 到 shops.myshopify.com
```

---

## 2. 不建议整体直连或需谨慎的域

### 2.1 与 AI / 海外 / 其他字节业务共享的通用 CDN 与云后缀

这些域在 PICO 链路中确实出现过，但它们是**多业务共享基础设施**；按后缀写 `DIRECT` 会绕过你为其他业务（尤其是 AI 服务、海外服务）配置的分流，按后缀写 `PROXY/REJECT` 又可能误伤 PICO 功能或开发依赖。**原则：PICO 专项规则只覆盖 PICO 自有域；共享域保持你现有的通用分流，待设备侧抓包确认精确主机后再加精确规则。**

| 共享后缀/主机 | PICO 侧已观察到的用途（证据） | 共享与风险 | 建议动作 |
|---|---|---|---|
| `artifact.bytedance.com`（`DOMAIN-SUFFIX,bytedance.com`） | Spatial SDK Maven 仓库 `https://artifact.bytedance.com/repository/Volcengine`（`com.pico.spatial:bom:6.3.4`），[repo] `SPATIAL_DEV_ROUTES.md` L54；trace 零泄漏审计确认暂存 diff 仅允许该公开 URL | 字节制品库主域，同域承载大量内部/公开仓库；`*.bytedance.net` 含 BOE 内网测试环境（`user-pico-boe...` 解析 10.x，公网不可达） | 仅在 **Mac/PC 开发机** Gradle 场景按需加精确 `DOMAIN,artifact.bytedance.com,DIRECT`（或按你的开发网络策略）；头显日常 PICO 功能不依赖 |
| `lf3-cdn-tos.bytegoofy.com`（`DOMAIN-SUFFIX,bytegoofy.com`） | 官网 pico-connect 页引用的旧版 PICOConnect 10.6.6/10.6.7 Win/Mac 包（`/obj/tron-demo/...`），[trace] 3 次、[公开] 页面链接 | 字节 TOS/bytegoofy 通用 CDN，`tron-demo` 等桶被大量项目共用 | 不进 PICO 块；下载旧版客户端若被代理拖慢，临时加精确主机 `DOMAIN,lf3-cdn-tos.bytegoofy.com,DIRECT` |
| `p3-pico-cn-website.byteimg.com`（`DOMAIN-SUFFIX,byteimg.com`） | 官网图片（ByteDance ImageX） | 通用图片 CDN，抖音/头条等共用 | 跟随现有 CDN/国内直连策略，无需 PICO 专项 |
| `lf-static.applogcdn.com`（`DOMAIN-SUFFIX,applogcdn.com`） | 官网页面加载 AppLog 采集 SDK（`/obj/applog-sdk-static/log-sdk/collect/5/collect.js`） | 字节 AppLog/DataRangers 遥测静态域，全字节系应用共用 | 不做 PICO 直连；如需去遥测按通用隐私规则处理 |
| `snssdk.com` / `isnssdk.com` / `sgsnssdk.com` / `zijieapi.com` / DataRangers 相关域 | PicoFck 固件 5.8.2 域名清单中出现的 AppLog/埋点/监控关键词（PICO 系统与应用可能调用） | 字节系统一埋点/统计基础设施，抖音等同样使用 | 不按 PICO 放行；拦截需整体评估，建议用现成字节隐私规则集而非自造 PICO 规则 |
| `volcengine.com` / `volces.com`（含 `www.volcengine.com`、`developer.volcengine.com`） | 火山引擎赛事页引用（新调研语料）；Spatial SDK 构建链与 PICO OS 6 豆包/Seedance 等 AI 能力**可能**的后端 | 火山引擎是通用云/AI 平台，与你需要走代理/WARP 的 AI 流量高度重叠；OS6/Swan 实际 AI 端点**未经设备抓包确认** | **最需要谨慎的一组**：保持通用规则；在完成 §4.4 设备侧只读提取前，不要把 `volcengine/volces` 后缀并入 PICO DIRECT，也不要仅凭猜测拦截 |
| DNS/CDN 调度别名：`bytedns1.com`、`bytedns3.com`、`cdngslb.com`、`cdnbuild.net`、`queniuck.com`、`queniuiq.com`、`queniubg.com`、`queniusy.com`、`queniuso.com`、`ttdns2.com`、`kunlungr.com`、`kunluncan.com`、`cdnhwc9.com`、`bytelb.net` | PICO 国行域名 CNAME 链中观察到的调度/CDN 别名（[公开] dig/CNAME 核验） | 多客户共用的调度基础设施；CNAME 目标域名通常不参与 Clash 规则匹配（规则匹配原始查询域名，除非开启 sniff） | **不要**把这些加为业务直连后缀；排障时用 `dig` 跟踪 CNAME 链即可；DNS 服务器建议用国内解析器（见 §3.3） |

参考：[blackmatrix7/ios_rule_script](https://github.com/blackmatrix7/ios_rule_script) 的 `rule/Clash/ByteDance/ByteDance.yaml`（文件头 `UPDATED: 2026-10-04`，370 条 DOMAIN-SUFFIX）中**没有任何 `picoxr/picovr/pico-interactive` 条目**，但包含上述共享后缀（`bytedance.com`、`byteimg.com`、`bytecdn.cn`、`bytegoofy.com`、`toutiao.com`、`douyin.com`、`volces.com`、`volcengine.com`、`bytedns1.com` 等）。这意味着：如果你订阅了 ByteDance 规则集且其动作是代理/拦截，PICO 自有域不受影响（后缀不重叠），但 PICO 页面/客户端引用的共享 CDN 主机可能被该集命中——这正是只对 PICO 自有域做前置直连、共享域保持显式决策的原因。

### 2.2 第三方海外 SaaS / 边缘网络

- `picodevsupport.freshdesk.com`（Freshdesk 工单）、`pico-space-program.devpost.com`（Devpost 大赛）、`github.com` / `objects.githubusercontent.com` / `raw.githubusercontent.com`（官方 SDK、FlClash APK 发布）：按你既有的海外/代理规则走即可。
- `shop-checkout-global.picoxr.com` / `shop-checkout-test-global.picoxr.com` 是 PICO 自有子域（伞后缀默认 DIRECT），但 CNAME 到 `shops.myshopify.com`（Shopify 结账）。若国行网络下全球硬件结账异常，用 §1.8 的前置可选覆盖把该精确主机改代理。
- **切勿添加 `DOMAIN-SUFFIX,akamai.com,REJECT/DIRECT` 之类通配**：PicoFck 的 `||*akamai.com*^` 是 DNS 屏蔽表的激进写法，Akamai 承载海量非 PICO 服务（包括 `developer.picoxr.com`、`cast.picoxr.com` 边缘本身），通配动作会大面积误伤。

### 2.3 同一后缀下的全球分区主机（直连 vs 代理的取舍）

`picoxr.com` / `picovr.com` 是按分区走两套基础设施的：国行端点在大陆 CDN 上（直连最优），全球端点多在 Akamai / AWS / CloudFront / Shopify 上。伞后缀 `DIRECT` 是与国行使用场景匹配的默认（社区 `china_max` 系列一致）；如果你在头显或 Mac 上高频使用全球开发者文档/全球商店/全球社区且实测慢，按 §1.8 可选覆盖**单点**改代理，不要整体翻转主后缀。

| 全球分区主机 | 基础设施（2026-12-04 核验） | 国行网络默认直连预期 |
|---|---|---|
| `developer.picoxr.com` | Akamai edgekey | 可连，文档/资源可能偏慢 |
| `store-global.picoxr.com` | Akamai | 国行账号主要用 `store.picoxr.com`，此域偶发访问 |
| `community.picoxr.com` | Akamai edgekey | 可连，可能慢 |
| `cast.picoxr.com` | 源站字节 TLB + Akamai 边缘（SG） | 国行投屏实际入口是 `touping.picoxr.com`；此为全球入口 |
| `user-global.picoxr.com` | `ttdns2` + Akamai 段 IP | 仅全球账号场景 |
| `us-passport.picovr.com` | AWS ELB `us-west-2` | 仅全球账号 |
| `us-appstore.picovr.com` | AWS ELB `us-west-2` | 仅全球商店 |
| `user-us.picovr.com` | Akamai edgekey | 仅美区用户 |
| `zstatic.picovr.com` | CloudFront | 全球静态 |
| `developer-global.pico-interactive.com` | Akamai edgekey | 旧全球开发者站 |

反面参照：[vrbeeshop/mihomo_rules](https://github.com/vrbeeshop/mihomo_rules) 把 `picoxr.com` + `picovr.com` 整体放进**代理**集（俄语 VR 商店维护、每日更新），[Noktomezo/RussiaFancyLists](https://github.com/Noktomezo/RussiaFancyLists) 等俄语反审查列表把 `picoxr.com` 列入 geoblock/代理。那是海外网络语境下的选择；**国行设备 + 国行账号 + 大陆网络应采用直连默认**。

### 2.4 已废弃 / 不存在 / 不要写进规则的域

- **`pico-xr.com`（连字符域）当前不存在任何有效业务记录**：NS 仍委托 Akamai（6 台 `*.akam.net`），SOA 停在 2022-05，但 `pico-xr.com`、`www`、`developer-global` 及 IDN `投屏`（`xn--sgtv9l.pico-xr.com`）在 223.5.5.5 / 119.29.29.29 / 8.8.8.8 / 1.1.1.1 上全部 NXDOMAIN（2026-12-04 交叉验证）。公开代码中唯一残留是官方仓库 `picoxr/PICO_UE5_OpenXRSample` README 里的死链接。早期口述的 `投屏.pico-xr.com` 实际对应 **`touping.picoxr.com`**。不要添加 `DOMAIN-SUFFIX,pico-xr.com`（无效规则且误导后续维护）。
- `api.picoxr.com`：仅见于第三方 VR 域名研究清单，四个公共解析器均 NXDOMAIN（疑似过时或仅内网）。
- `passport.picovr.com`（裸域）：CT 证书中出现，当前无 A 记录。
- `lf16-picoverse-i18n.picovr.com`：仅见于 QuantumultX Media 列表（2026-04），当前 DNS 无记录。

---

## 3. 局域网与投屏专项建议

### 3.1 私网流量必须绕过代理/TUN

头显上的高价值投屏与串流路径是**内网直连**，任何把私网 IP 送进代理隧道的规则都会造成黑屏、超时或绕远：

- **原生 4K HTTP-FLV 投屏**：拔掉 USB 后，`PicoCast`（`com.pvr.picocast`）在头显 `wlan0:3342` 监听（单路独占）：
  - `POST http://<头显IP>:3342/api/cast_initiative`（成功返回 `{"code":0,"message":"success"}`）；
  - `GET http://<头显IP>:3342/test.flv?abr_pts=-800`（`video/x-flv`，3840×2160@30，约 15 Mbps）；
  - USB 场景用 `adb forward tcp:13342 tcp:3342` 走环回 `127.0.0.1:13342`。
  - 以上为 [`../WIRELESS_AND_NETWORKING.md`](../WIRELESS_AND_NETWORKING.md) 第五节真机定型记录。
- **mDNS 发现**：无线 ADB 的 `_adb-tls-connect._tcp` 与设备发现依赖 UDP 5353；需要 AP 未开启客户端隔离（AP Isolation）且网段放行 UDP 5353（同文档第一节与第 263 行）。
- **PICO Connect 局域网串流**与 rootless `spacepro-sshd`（:2222）、`tailcat` 同理走私网/Tailscale。

落地要点：

1. §1.8 规则块顶部的 `IP-CIDR` / `IP-CIDR6` 私网与多播规则必须保留且位于代理规则之前，全部带 `no-resolve`（IP 规则不需要也不应触发 DNS 解析）。
2. FlClash 基于 Android `VpnService` + mihomo TUN：规则模式（Rule）下私网目标命中 DIRECT 即从物理网卡发出。若使用全局模式（Global）则所有流量进代理——**PICO 场景务必用 Rule 模式**。
3. Android 只允许一个活动 VpnService：FlClash TUN 与官方 Tailscale VPN App 不能同时运行；rootless `tailcat` / `spacepro-sshd` 不受影响（见 [`../../scripts/install-flclash-apk.sh`](../../scripts/install-flclash-apk.sh) 末尾说明）。Tailscale 的 `<tailnet-ip>/10` 已显式 DIRECT。
4. 若路由器/AP 开启了客户端隔离，mDNS 与 `:3342` 直连都会失败——这是网络问题而非规则问题，先在 AP 侧关闭隔离。
5. macOS 接收端注意：macOS 15+ 会拦截 OBS 的本地网络访问，需在「系统设置 → 隐私与安全性 → 本地网络」允许 OBS 并重启 OBS（与代理无关，但影响 OBS 采集 `http://<头显IP>:3342/test.flv`）。

### 3.2 网页投屏的"公网信令 + 内网媒体"两段结构

trace 中对投屏网页 JS（`pico_cast_web_online`）的逆向与真机排查表明，网页投屏是混合链路：

- **公网段（走 §1 直连域名规则）**：投屏入口与短码会话 `touping.picoxr.com/<码>`（国行）/ `cast.picoxr.com/<码>`（全球）；页面与 JS 来自 `lf3-statics-cn.picovr.com` / `lf16-statics.picovr.com`；页面内 WebSocket / WebRTC 信令（JS 中可见 `ws/wss/RTCPeerConnection`）的具体主机可能随版本变化——若 FlClash 日志出现新的 `*.picoxr.com` / `*.picovr.com` 子域，两条伞后缀会自动兜底；若出现第三方 TURN/STUN/RTC 主机，按日志中的精确域名再决定。
- **内网段（走 §3.1 IP-CIDR）**：网页 JS 会探测并连接局域网通道 `http://<头显局域网IP>:3342/cast`（trace 中经 `adb ss/netstat` 与 JS 排查确认 `192.168.31.x:3342` 一类地址）；FLV 媒体走 `:3342/test.flv`。
- 因此**只加域名规则不加私网 IP 规则，网页投屏可能信令正常但画面失败**；两类规则缺一不可。
- 设备侧对应组件：`com.picoxr.mirrorcast`（投屏 UI / MirrorCastActivity）、`com.picovr.picostreamassistant`（MirrorCastService，PICO Connect 串流助手）、`com.pvr.picocast`（`:3342` 服务）。

### 3.3 DNS 与规则顺序建议

- PICO 国行域名多为国内 CDN 调度，建议 mihomo DNS 的国内解析走国内公共解析器（如 `223.5.5.5`、`119.29.29.29`），避免国内业务域名经海外 DNS 解析到不理想的边缘；不要把 §2.1 的 CNAME 调度别名当作规则目标。
- 规则匹配基于客户端查询的原始域名；CNAME 链上的 CDN 别名不会被 `DOMAIN-SUFFIX` 规则匹配（除非启用 sniff 并按嗅探结果匹配），所以规则写业务域名（`picoxr.com` / `picovr.com` / `dlpicoxr.com`）即可。
- 若 profile 使用 rule-provider 订阅且其中含 PICO 条目（例如某些 VR/直连集把 `picoxr.com` 放进代理 provider），本地 `rules:` 中前置的本段规则优先命中（mihomo/Clash 首条匹配即停止）。

---

## 4. 验证方法（头显访问服务 + FlClash 连接日志核对）

> 以下均为只读/正常使用验证，不需要修改配置；建议落地规则后按表逐项走一遍并留存 FlClash 连接截图。

### 4.1 规则加载自检

1. 头显打开 FlClash → Profiles 导入/更新含本段的 YAML → 启动并批准 Android VPN 授权；主页确认内核运行、模式为 **Rule**（不是 Global/Direct 全局）。
2. 在 FlClash 的规则页确认 PICO 规则存在且排在订阅规则之前；若使用 mihomo 外部控制器，可在本机只读查询（端口/secret 以 FlClash 设置为准）：
   ```bash
   curl -sS http://127.0.0.1:9090/rules | python3 -I -c "import sys,json; [print(r['type'], r['payload'], r['proxy']) for r in json.load(sys.stdin)['rules'] if 'pico' in r['payload'].lower() or 'picovr' in r['payload'].lower() or 'dlpico' in r['payload'].lower()]"
   ```

### 4.2 业务动作 × 预期命中对照表

| # | 头显/电脑上的验证动作 | 预期触发域名/地址 | FlClash 连接日志应显示 | 成功判据 |
|---|---|---|---|---|
| 1 | 打开 PICO 商店，浏览专区/搜索/榜单/详情 | `store.picoxr.com`、`appstore-cn.picoxr.com` | 命中 `DOMAIN-SUFFIX,store.picoxr.com` / `appstore-cn...` 或兜底 `picoxr.com`，链为 **DIRECT** | 页面、榜单、评论正常加载；目标 IP 属大陆 CDN |
| 2 | 账号登录 / 打开个人中心 / 头像 | `api.passport.picovr.com`、`user-api.picovr.com`、`user.picovr.com`、`avatar.picovr.com`、`sso.picoxr.com` | 对应精确规则或 `picovr.com` 兜底 → DIRECT | 登录成功、头像与昵称加载；无风控/回调失败 |
| 3 | 触发系统更新检查；PC 启动 PICO Connect 看更新 | `alistatic.pui.picovr.com`（OTA 清单/包）、`lf-streaming-archives.picoxr.com`（`20.6.x_update_v2.json`） | DIRECT | 更新检查返回版本信息；下载速度正常（**不要**在验证中真的刷写固件） |
| 4 | 头显「投屏 → Chrome/Edge」，Mac Chrome 打开短码页 | `touping.picoxr.com`、`lf3-statics-cn.picovr.com`；随后 `192.168.x.x:3342` | 域名规则 DIRECT；`:3342` 连接命中 `IP-CIDR,<private-ip>/16` → DIRECT | Chrome 显示头显画面；日志中 :3342 无代理链 |
| 5 | PICO Connect 无线串流桌面 | `lf-streaming-archives.picoxr.com`（更新）+ 局域网私网数据 | 域名 DIRECT + 私网 IP-CIDR DIRECT | 串流建立、延迟正常；无节点绕路 |
| 6 | 头显浏览器/Mac 打开开发者文档、Space Program 大赛页、论坛 | `developer-cn.picoxr.com`、`spaceprogram-cn.picoxr.com`、`bbs.picoxr.com` | 对应规则 → DIRECT | 页面正常打开（HTTP 200） |
| 7 | （可选）Mac 上 Gradle 拉取 Spatial SDK | `artifact.bytedance.com` | 按你为该主机配置的规则（建议精确 DIRECT） | `com.pico.spatial:bom:6.3.4` 依赖解析成功 |
| 8 | （可选）Mac 侧只读核验制品/入口 | `curl -sI https://touping.picoxr.com/`；`curl -sS https://lf-streaming-archives.picoxr.com/.../macOS_universal/20.6.x_update_v2.json` | Mac 端 Clash 日志同样核对命中 | 入口/JSON 返回 200 |

### 4.3 FlClash 日志核对步骤

- 打开 FlClash → **连接（Connections）** 页：复现上述动作后，按 Host 过滤 `picoxr` / `picovr` / `dlpico`；每条连接可展开查看目标 IP、命中规则（形如 `DomainSuffix(picoxr.com) => DIRECT`）与代理链（DIRECT 时无节点）。
- 打开 **日志（Logs）** 页可看到规则匹配与 DNS 解析细节；重点确认：
  - 所有 PICO 自有域连接的出口动作是 DIRECT，**没有**出现代理节点或 `MATCH`/订阅规则名；
  - `:3342` 与 UDP/5353 相关连接走私网 DIRECT；
  - 若某条 PICO 连接命中了非预期规则，把本规则块在 profile 中前移，或用 FlClash 的覆写（Override）能力前置注入后重新加载。
- 零泄漏抽查：在连接列表中确认 `*.picoxr.com` / `*.picovr.com` 的目标 IP 均为国内 CDN/公网 PICO 端点、链路为 DIRECT；如需进一步确认头显整体出口，可在头显浏览器访问 IP 回显服务对比 FlClash 中其他连接的出口，但该检查与 PICO 规则验收分开进行。

### 4.4 设备侧只读补证（可选，需另行授权 adb）

本文的公开资料边界是：OS 6 / Swan（B3110）专属 OTA 新端点、豆包/Seedance/火山 AI 后端域名、`com.pvr.*` 各包完整外联清单尚未在公开网页完整披露。建议后续用**只读**步骤补全（本任务未执行）：

```bash
adb devices
adb shell pm list packages | grep -Ei 'pico|picovr|pvr|follow.clash'
adb shell dumpsys package com.pvr.picocast | grep -E 'versionName|Activity|Service' | head
adb shell dumpsys package com.picoxr.mirrorcast | head -40
adb shell dumpsys package com.picovr.picostreamassistant | head -40
# 复现投屏/商店/AI 功能时采样连接（只读）：
adb shell ss -tnp 2>/dev/null | grep -E '3342|picovr|picoxr' || adb shell netstat -tnp
# 拉取 APK 到独立空目录后离线 grep 域名（不要在解压目录内运行解释器）：
adb shell pm path com.pvr.picocast
adb pull <apk-path> /tmp/pico-apk-audit/
```

把提取到的新域名与 §1 清单对照：PICO 自有域由伞后缀兜底；共享字节/火山域再决定是否加精确规则。

---

## 5. 证据来源与置信度说明

### 5.1 证据如何支撑每条规则

- **trace 语境（[trace]）**：来自本机 2026-12 多代理工作会话的历史记录文本（域名扫描命中 267 次/16 个去重域名的指定语料，以及当前 worktree 更新语料 785 次命中）。关键可复核事实包括：`touping.picoxr.com` 66 次命中且会话 URL 实测 200、投屏短码由头显给出并由用户口述；PICO Connect 客户端自身日志反复请求 `lf-streaming-archives.picoxr.com` 更新 JSON；投屏 JS 位于 `lf3-statics-cn.picovr.com/obj/pico-fe-cn/pico/pico_cast_web_online/`；设备组件包名与 `:3342` 局域网通道经 `adb ss/netstat` 确认。本文不包含任何会话中的文档 token、会议号、订阅链接或凭据。
- **系统 APK 包名（[APK]）**：`com.picoxr.mirrorcast`、`com.picovr.picostreamassistant`、`com.pvr.picocast`、`com.picoxr.worldspace`、`com.follow.clash`（FlClash）；脚本侧包名引用见 [`../../scripts/install-gaming-apks.sh`](../../scripts/install-gaming-apks.sh) 与 [`../../scripts/install-flclash-apk.sh`](../../scripts/install-flclash-apk.sh)。
- **本仓库文档（[repo]）**：`docs/WIRELESS_AND_NETWORKING.md`、`docs/TOOLCHAIN_AND_WORKFLOWS.md`、`docs/SPATIAL_DEV_ROUTES.md`、`docs/OS6_APP_EXPLORATIONS.md`、`docs/CONTESTS_AND_AWARDS.md`、`docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`、`docs/SPATIAL_GAME_STUDIES.md`、`docs/research/claude-sweep/pico-store-clones.md`、`docs/research/claude-sweep/pico-dev-account.md`、`docs/research/claude-sweep/monetization.md`。
- **公开资料（[公开]）**：2026-12-04 实际抓取/核验，主要来源见 §5.3；DNS 存活与 CNAME 经 `223.5.5.5` / `119.29.29.29` / `8.8.8.8` / `1.1.1.1` 交叉验证；制品 URL 经只读 HEAD/GET 核验。

### 5.2 置信度使用建议

- 标 **高** 的条目可直接粘贴启用（§1.8 规则块即按此组织）。
- 标 **中** 的条目（多为全球分区主机、CT 枚举域、旧域）已被两条伞后缀覆盖，单列精确规则主要是为了可读性与后续单点改代理；即使不逐条添加，伞后缀也会按 DIRECT 处理。
- 标 **低** 的条目（`screen.picoxr.com`、`pis-test-stream.picoxr.com`、已 NXDOMAIN 的连字符域）不建议单列规则；`pico-xr.com` 明确不要加。
- 任何与 AI/火山/共享字节域相关的新规则，应以 §4.4 设备侧证据升级置信度后再落地。

### 5.3 主要公开来源

官方与一手资料：

- PICO 中国官网与软件页：<https://www.picoxr.com/cn/>、<https://www.picoxr.com/cn/software/pico-connect>、<https://www.picoxr.com/cn/software/pico-cast>、<https://www.picoxr.com/cn/legal/privacy-policy>
- PICO Screencast：<https://cast.picoxr.com/>（含 `/api/cast/info`）；Cast for PICO 说明 <https://www.picoxr.com/uk/software/pico-cast>；投屏博客 <https://www.picoxr.com/global/blog/vr-casting>
- 开发者：<https://developer.picoxr.com/>、<https://developer-cn.picoxr.com/>（含 OS 5.9.0 公告与离线升级文档）、<https://spaceprogram-cn.picoxr.com/>、<https://business.picoxr.com/us/doc/MDM-device>、<https://business-cn.picoxr.com/cn/doc/EnterpriseAPI-Others>
- 官方 GitHub：<https://github.com/Pico-Developer>、<https://github.com/picoxr>（含 `PICO_UE5_OpenXRSample` 中 `pico-xr.com` 死链残留）

社区规则与固件域名清单（逐条核对过原文行号）：

- [LordArrin/PicoFck](https://github.com/LordArrin/PicoFck)（AdGuard Home 表，作者声明域名取自 Pico 4 国行固件 5.8.2，列表 Last modified 2025-01-24；登录白名单与全域屏蔽见其 `pico` 文件）
- [tdsq369/clashgz `pb.list`](https://github.com/tdsq369/clashgz)（第 9–11 行 PICO 连通性/日志拦截节）
- [vrbeeshop/mihomo_rules `vrbee_proxy.yaml`](https://github.com/vrbeeshop/mihomo_rules)（第 53–54 行 `DOMAIN-SUFFIX,picoxr.com` / `picovr.com` 归代理集）
- [geek5nan/rules `china_max/part-19.list`](https://github.com/geek5nan/rules)（第 3122–3123 行归直连；注意 3120–3121 的 `picooc.com`/`picosmos.net` 无关）
- [TrevorLeeXOR/config `DIY_DIRECT.list`](https://github.com/TrevorLeeXOR/config)（第 25–26 行 `# PICO`）、[lincanyi/SelfDefineScriptsRule `SelfDirect.list`](https://github.com/lincanyi/SelfDefineScriptsRule)（第 136 行）、[Noktomezo/RussiaFancyLists](https://github.com/Noktomezo/RussiaFancyLists)（`prefer-direct.yaml` 第 404–405 行）
- [blackmatrix7/ios_rule_script `ByteDance.yaml`](https://github.com/blackmatrix7/ios_rule_script)（无 PICO 条目；共享字节后缀清单，头部 UPDATED 2026-10-04）
- [CorleoneSalute/SHADOW-BLOCKER-BLOCKLIST `research/VR-Ecosystem.txt`](https://github.com/CorleoneSalute/SHADOW-BLOCKER-BLOCKLIST)（PICO/ByteDance 研究节）
- 其他收录 `picoxr.com` 的规则集：Energetic3906/rule、Nemu-x/privWL-clash、dorian6996/mihomo-rules、dartraiden/no-russia-hosts、legiz-ru/mihomo-rule-sets、xtrime-ru/antizapret-vpn-docker、DXC-0/respect-my-internet（`no-bytedance.txt` 仅 hosts 屏蔽 `picovr.com`）、iRoySwift/Profiles（已失效的 `lf16-picoverse-i18n` 条目）

DNS/证书核验：crt.sh `%.picoxr.com`、CertSpotter Issuances API（`picovr.com` / `dlpicoxr.com` / `pico-interactive.com`）；公共解析器交叉 dig；官方制品 URL 只读 HEAD/GET。

### 5.4 未决项（需后续补证，不影响本规则块主体）

1. OS 6 / Swan（B3110）专属 OTA 端点与 AI（豆包/Seedance/火山）后端域名：公开资料只覆盖到 OS 5.x 固件目录；需 §4.4 设备侧只读提取。
2. `lf-picodevelopercenter.picoxr.com`（trace 旧主机）与 `lf-picodevelopercenter.dlpicoxr.com`（现行官方直链）的桶/分区对应关系未完全确认；两个后缀均已在规则中覆盖。
3. 头显 FlClash 实际 profile 中既有规则/订阅的具体内容未在本任务范围内读取（任务限定只写本文档）；落地时以 §4.1/4.3 的日志核对为准。

---

## 6. 边界与维护

- 本文是**规则建议文档**，不是配置变更：未创建或修改任何 Clash/mihomo/FlClash 配置、系统网络设置或设备状态；§1.8 代码块由使用者自行粘贴并按 §4 验证。
- 规则清单的复核日期为 2026-12-04；PICO 域名体系随 OS 6/Swan 演进，建议在完成设备侧域名提取后回写本文档并与 [`BOARD.md`](../BOARD.md) 中 W14（FlClash 同步与免泄露方案）等 handoff 任务交叉引用。
- 本文面向公开仓库，已剔除任何个人会话中的文档 token、会议号、订阅链接、凭据与具体家庭网段；局域网示例统一使用 `192.168.x.x` 占位。
