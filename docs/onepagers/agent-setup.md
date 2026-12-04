# 给有 AI Agent 的普通用户：一页搞定设备接入（复制即用的提示词 + 每步怎么确认成功）

> 用法：把第 1 节的提示词整段发给你的 AI Agent，它会先体检、再动手；你只需要亲手完成头显里的 4 个点击动作。每一步都有「看到什么算成功」。
> 整理日期：2026-12-05。适用设备：PICO Space Pro（机型 `B3110`，PICO OS 6.3 / Android 16，国行量产锁机）。事实用 `〔标签〕` 标注来源，标签对照见第 4 节。

## 一、先看结论

| 类别 | 内容 | 来源 |
| --- | --- | --- |
| **最少要求** | PICO Space Pro 全套（头显 + 算力盒 + 连接光纤线）；一台 Mac 或 Windows 电脑；一根**能传数据的全功能 USB-C 线**（纯充电线不行）；一个已装好的 AI Agent（Claude Code、Codex、Antigravity、Cursor 等）；头显与电脑连同一个 5 GHz 或 6 GHz Wi-Fi | 〔PB §2〕〔SK Phase 1〕 |
| **推荐配置** | macOS：本套件的永久无线回环、外接麦守护、MCP 工具在 macOS 真机验证最完整；路由器 5 GHz 固定信道 **149**（消除 Mac 无线串流约每 60 秒一次的微卡顿）；安装官方 **PICO Connect 20.6.7**（要求头显 PICO OS ≥ 6.3.0）；安装官方 PICO CLI 需要 Node.js ≥ 20 | 〔PB §2〕〔SK Phase 2〕〔CM §0〕〔NPM〕 |
| **型号与价格（中国）** | 256 GB：标准价 ¥15,999，首销价 ¥13,499；512 GB：标准价 ¥17,499，首销价 ¥14,999。首销期 2026-12-02 至 12-06、每天限量 1,000 台，首销赠价值 ¥888 配件礼包（含 PICO 空间手柄）。价格与促销以官方页面为准 | 〔OF §1〕〔SPEC〕 |
| **可选配件** | 官方磁吸近视镜片 ¥599（避免眼镜刮花 Pancake 镜片、提升眼动追踪精度）；PICO 空间手柄单只 ¥699（非标配） | 〔PB §2〕〔JD〕〔CM §1.2〕 |

**六个最常见的坑（先记住，Agent 也会按这些规则避坑）**

| # | 坑 | 后果 | 正确做法 |
| --- | --- | --- | --- |
| 1 | 用纯充电 USB-C 线 | 电脑完全看不到头显 | 换全功能数据线；头显亮屏时在授权框点「一律允许」再点允许 〔PB §8〕 |
| 2 | 头显里的 USB 调试授权没点 | `adb devices` 为空或显示 `unauthorized` | 戴上头显确认授权弹窗，勾选「一律允许使用这台计算机进行调试」 〔PB §2〕 |
| 3 | 无线接通后仍对 USB 序列号跑 `adb reverse` | 拔掉 USB 线瞬间，8 条伴侣隧道全部断开（UsbFfs 覆写） | 隧道一律绑 `127.0.0.1:15555`，或用 `--tunnel-mode ssh-r` 〔PB §7〕〔SK 规则 3〕 |
| 4 | 装 PICO Connect 后外接 USB 麦没声音 | 重连时外接麦被硬件静音、默认输入被切到虚拟麦 | macOS 运行 `spacepro mac audio-guard install --prefer-mic "你的麦名关键词" --fix-pico-settings` 〔PB §2/§8〕 |
| 5 | Mac 直连头显局域网 IP 报 `No route to host` | macOS 本地网络隐私拦截子进程直连局域网 | 走套件配置的 `127.0.0.1` 回环地址，不要直连局域网 IP 〔PB §8〕〔CM §3.1〕 |
| 6 | 对量产锁机尝试解锁 Bootloader、用破坏性删除命令 | 可能损坏设备、失去保修 | 锁机固件 `ro.boot.flash.locked=1`，只做官方支持的调试与安装；禁止 `rm -rf` 〔PB §7〕〔CM §0〕 |

## 二、复制即用：把这段提示词发给你的 AI Agent

先在电脑上取得本仓库（你正在仓库里阅读可跳过这一步）：

```bash
git clone https://github.com/Boulea7/pico-space-pro-kit.git
cd pico-space-pro-kit
```

打开你的 AI Agent，把下面整段复制给它：

```text
你是我的 PICO Space Pro 设备接入助手。我没有命令行经验，请用通俗中文一步步引导我。
请先阅读 docs/onepagers/agent-setup.md、docs/AGENT_ONBOARDING_PLAYBOOK.md 和 skills/spacepro-zero-to-hero/SKILL.md。
严格按这个顺序做：只读检查 → 运行 ./scripts/one-click-setup.sh --dry-run 预览 → 每一步变更前用中文说明要改什么并等我明确同意 → 执行 → 真机验证。
帮我完成：① 引导我在头显里开启开发者模式和 USB 调试；② 一键配置永久无线连接；③ macOS 外接麦克风防静音守护；
④ 把 spacepro MCP 接入你自己（默认 --readonly 只读）；⑤ 扫描并配对已安装的伴侣空间应用。
每完成一步，运行本页「第三步」表里的验证命令，把实际输出贴给我看。不要打印或记录设备序列号、密码、令牌、Cookie、内网地址。
```

想走 PICO 官方路线（开发空间应用、安装官方 Agent 知识库与插件），再发一句：

```text
请按 https://developer-cn.picoxr.com/document/pico-cli/quickstart-common/ 帮我安装官方 @picoxr/pico-cli（Node.js ≥ 20），
运行 pico-cli setup 把 PICO 官方 Agent 插件装到我当前使用的 Agent，然后引导我连接 PICO Space Pro，并用 adb 或 pico-cli 验证设备被识别。
```

官方插件市场支持 Claude Code、Codex、Cursor、Antigravity、GitHub Copilot、Trae、Grok 等 13 个 Agent 宿主 〔PLUG〕〔OF §4.2〕。

## 三、分步操作与每步成功信号

| 步骤 | 做什么 | 看到什么算成功 | 来源 |
| --- | --- | --- | --- |
| **1. 头显 4 个手动动作（约 60 秒，仅首次）** | 戴头显：设置 → 通用 → 关于本机 → 连点「软件版本号」7 次，直到提示已处于开发者模式；返回 → 开发者选项 → 打开 USB 调试；用全功能 C 线连接电脑与算力盒，头显弹窗勾「一律允许」并允许；头显与电脑连同一 5/6 GHz Wi-Fi | Agent 运行 `adb devices`：出现一行设备，状态为 **`device`**（不是 `unauthorized`，列表不为空） | 〔PB §2〕〔SK Phase 1〕 |
| **2. 只读体检** | 在仓库根目录运行 `./scripts/one-click-setup.sh --dry-run`。缺 `adb` 时 Agent 会先问你，macOS 用 `brew install android-platform-tools` | 预览列出全部阶段（构建 CLI、ADB 探测、幽灵进程修复、无线桥接、护麦、8 路隧道、生态扫描）且无报错；Agent 用中文复述将要做的变更 | 〔PB Step 1〕〔SK Phase 0〕 |
| **3. 一键配置** | 你确认后运行 `./scripts/one-click-setup.sh`（逐项确认）；已明确授权全自动可运行 `./scripts/one-click-setup.sh --yes`。macOS 有外接麦可加 `--prefer-mic "BOYA"`（换成你的麦名关键词） | 六个阶段全部走完；`./bin/spacepro doctor` 与 `./bin/spacepro wireless doctor` 检查通过 | 〔PB Step 2/3〕〔CM §3.1〕 |
| **4. 拔掉 USB-C 线，无线验收** | 拔线后让 Agent 运行下方验收命令，并截一张真实空间画面 | 三个信号同时成立：① `adb -s 127.0.0.1:15555 reverse --list` 输出中**没有 `UsbFfs`**；② `ssh -T spacepro 'getprop ro.product.model'` 返回 **`B3110`**；③ `./bin/spacepro xr capture-shot --spatial --out check.png` 生成可打开的头显真实截图 | 〔PB Step 3〕〔SK Phase 2/6〕〔BM〕 |
| **5.（macOS）外接麦守护** | 先 `./bin/spacepro mac audio-guard audit` 看现状；再 `./bin/spacepro mac audio-guard install --prefer-mic "<麦名关键词>" --fix-pico-settings --confirm` | `./bin/spacepro mac audio-guard status` 显示守护已安装运行；重连一次 PICO Connect 后，系统输入里你的 USB 麦仍在且未静音，录 3 秒回放有声音 | 〔PB §3 阶段4/§8〕〔SK Phase 3〕 |
| **6. 把 MCP 接进 Agent** | 让 Agent 把下面配置加入它的 MCP 设置（`command` 路径由 Agent 自动填为本仓库 `bin/spacepro` 的绝对路径；先用只读），然后重启 Agent | `./bin/spacepro mcp tools --json` 列出 **36 个只读工具**；在 Agent 里问「用 spacepro 查一下头显状态」，它能调用 `spacepro_*` 工具并返回真实设备信息 | 〔PB §4〕〔CM §3.2〕 |
| **7. 伴侣应用（可选）** | 脚本第 6 阶段自动扫描本机仓库、监听端口和头显已装 APK，列出 7 款应用（OpenLark Spatial、Persona Spatial、Buffin Spatial、NetSight MR、HoloVoice XR、GazeDrop XR、Neon Coaster XR）各自的一条配对命令；让 Agent 按提示执行 | 扫描表中目标应用显示已就绪；戴上头显能打开对应应用，或隧道端口有健康响应（例如 NetSight 的 `127.0.0.1:9477/api/v1/health`） | 〔PB §5〕〔SK Phase 5〕 |

第 4 步验收命令，可直接让 Agent 执行：

```bash
./bin/spacepro wireless doctor
./bin/spacepro doctor
adb -s 127.0.0.1:15555 reverse --list
ssh -T spacepro 'getprop ro.product.model'
```

第 6 步的 MCP 配置模板（把 `<仓库目录>` 换成实际克隆目录）：

```json
{
  "mcpServers": {
    "spacepro": {
      "command": "<仓库目录>/bin/spacepro",
      "args": ["mcp", "serve", "--readonly"]
    }
  }
}
```

Windows 用户：第 1 步的开发者模式、USB 调试和 `adb devices` 检查完全相同；PICO Connect 有 Windows 版，官方 PICO CLI 支持 Windows。本页的 macOS 护麦步骤跳过，其余脚本步骤让 Agent 按你的环境适配。〔CONN〕〔OF §4.1〕

## 四、出问题先查这张表

| 现象 | 最可能原因 | 一句话处理 | 来源 |
| --- | --- | --- | --- |
| `adb devices` 空白 | 纯充电线，或授权弹窗未确认 | 换全功能线；亮屏在头显里点允许；重跑 dry-run | 〔PB §8〕 |
| 拔线后所有伴侣应用断连 | 隧道误绑在 USB（UsbFfs） | 重跑 `./scripts/one-click-setup.sh --yes --skip-build --skip-audio-guard` 重绑无线隧道 | 〔PB §8〕 |
| `ssh spacepro` 卡住并反复弹 1Password 窗口 | 全局 SSH 配置被 1Password Agent 接管 | `spacepro wireless bridge-install --confirm` 会写入 `IdentityAgent none` 与 `UseKeychain yes` | 〔PB §8〕〔SK Phase 2〕 |
| Mac 无线串流每约 60 秒卡一下 | macOS AWDL 周期切频干扰 | 路由器 5 GHz 固定信道 149 | 〔PB §2〕 |
| 坐飞机/高铁没有路由器 | 无局域网 | `./bin/spacepro offline probe` 后用 `./bin/spacepro offline tunnel --profile all --mode adb` 走 USB 回环与端侧离线模型 | 〔PB §8〕〔SK Phase 6〕 |
| 没有头显也想先开发 | — | 用官方 PICO Emulator v6.3.0（macOS 需 Apple Silicon）或 PICO Developer Center v1.5.1（设备管理、文件、上传、ADB，含 macOS Apple Silicon 版与 Windows 版） | 〔OF §4.3〕 |

## 五、官方信息入口与来源标签

官方入口（2026-12-05 可访问；页面内容可能更新，以官方最新页面为准）：

| 用途 | 链接 |
| --- | --- |
| PICO CLI 快速开始（本页官方提示词引用） | https://developer-cn.picoxr.com/document/pico-cli/quickstart-common/ 〔CLI〕 |
| PICO CLI npm 包（2026-12-05 实时查询：最新 1.0.0，要求 Node `>=20`） | https://www.npmjs.com/package/@picoxr/pico-cli 〔NPM〕 |
| 官方 Agent 插件市场（13 个 Agent 宿主） | https://github.com/Pico-Developer/PICO-Intelligent-Plugins 〔PLUG〕 |
| 开发者资源页（SDK、模拟器、Spatial Editor、Developer Center 下载） | https://developer-cn.picoxr.com/resources/ 〔RES〕 |
| PICO 互联下载（macOS / Windows） | https://www.picoxr.com/cn/software/pico-connect 〔CONN〕 |
| Space Pro 规格页 / 产品页 | https://www.picoxr.com/cn/products/pico-space-pro/specs 〔SPEC〕 |
| 官方磁吸近视镜片（¥599） | https://item.jd.com/10238802000353.html 〔JD〕 |
| 开发者文档总入口 / 中国区支持 | https://developer-cn.picoxr.com/document/ · https://developer-cn.picoxr.com/support/ 〔OF §6〕 |

标签对照：〔PB〕本仓 `docs/AGENT_ONBOARDING_PLAYBOOK.md`；〔CM〕本仓 `docs/CAPABILITY_MAP.md`；〔OF〕本仓 `docs/official/LAUNCH_PUBLIC_FACTS.md`（公开事实逐条附官网 URL，仓内核验日 2026-12-04）；〔SK〕本仓 `skills/spacepro-zero-to-hero/SKILL.md`；〔BM〕本仓 `docs/SM8850P_OFFLINE_BENCHMARKS.md`；〔CLI〕〔NPM〕〔PLUG〕〔RES〕〔CONN〕〔SPEC〕〔JD〕为上表对应网页。

## 深入阅读（仓库内详细文档）

- [零基础一键配置手册：中英复制提示词、六阶段脚本、7 应用矩阵、FAQ](../AGENT_ONBOARDING_PLAYBOOK.md)
- [能力地图：硬件传感器、OS/SDK API、CLI/MCP、自研应用四层盘点](../CAPABILITY_MAP.md)
- [公开事实与官方链接全表：价格、规格、SDK、CLI、分发、PICO Space Program](../official/LAUNCH_PUBLIC_FACTS.md)
- [Agent 零到英雄执行 Skill：Phase 0–6 流程与安全铁律](../../skills/spacepro-zero-to-hero/SKILL.md)
- [真机踩坑与硬件缺陷大全：UsbFfs、抢麦、AWDL、16 KB ELF、WebSpatial](../PITFALLS_AND_HARDWARE_BUGS.md)
- [四层无线持久化与网络诊断](../WIRELESS_AND_NETWORKING.md)
- [100% 离线 AI 与断网出行方案](../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)
- [PICO 开发路线：Spatial SDK / Unity / WebSpatial / OpenXR](../SPATIAL_DEV_ROUTES.md)
- [商店上架、Vibe Lab 与 16 KB 对齐指南](../DISTRIBUTION_AND_STORE.md)
