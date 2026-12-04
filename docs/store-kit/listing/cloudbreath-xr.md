# 云息 Cloudbreath · 商店上架文案包（中英）

> 用途：云息 Cloudbreath（PICO Space Pro / PICO OS 6 完全离线空间呼吸练习应用，版本 0.1.0）在 PICO Vibe Lab / PICO 商店提交所需的全套文案，中文、英文各一份。
> 证据基线日期：2026-12-04（与云息仓库 `vibelab.yaml`、`store/README.md` 标注的证据日期一致）。
> 事实来源：任务指定的 `~/Developer/Personal/cloudbreath-xr/` 下 `README.md`、`vibelab.yaml`、`store/README.md`，并补充同仓 `PRIVACY.md`、`ASSET_CREDITS.md`、`i18n/CloudbreathStrings.kt`、`tools/make_poster.py`、`docs/VIBELAB_RULES.md`。关键结论后以〔源：…〕标注；完整来源清单见第 4 节。
> 占位符：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}` 为只有用户本人掌握的信息，提交前替换；本包不编造主体、邮箱或网址。
> 字数口径（Vibe Lab 网页表单 / CLI 0.1.16）：应用名 ≤50 字符；一句话简介 ≤80；应用简介与版本说明各 ≤1000 字符（Markdown 仅允许 H1–H3、加粗、有序/无序列表、超链接、代码块）；审核备注 ≤1000 Unicode 码点；网页表单自定义标签每个 ≤10 字符、标签最多 10 个；CLI yaml 路线标签数组去重后必须恰好 1 个官方预设键。〔源：cloudbreath-xr/docs/VIBELAB_RULES.md 第 20、180–200、351–360 行；官方发布指南 https://developer-cn.picoxr.com/document/distribute/upload-to-vibelab/ 〕
> 渠道差异：PICO **Store** 正式提审口径与 Vibe Lab 不同（转引：详情截图 4–7 张、视频 ≤100 MB、一句话 ≤60 字符、更新日志 ≤8000 字符、安装包 ≤4 GB），本包副标题另给 ≤60 字符变体；Store 字段上限以官方《应用信息审核标准》当期页面为准（待核）：https://developer-cn.picoxr.com/document/distribute/app-information-review/ 〔源：cloudbreath-xr/docs/VIBELAB_RULES.md 第 364 行〕

## 1. 中文文案（简体中文，应用默认语言）

### 1.1 应用名

- **Vibe Lab / 中国区商店名称（推荐，与现行清单一致，实测 14 字符）**：

```text
云息 Cloudbreath
```

- 满足名称 ≤50 字符限制。〔源：cloudbreath-xr/vibelab.yaml `app.name`（第 22 行）；长度规则 cloudbreath-xr/docs/VIBELAB_RULES.md 第 180、351 行〕
- 命名口径：团队 SOP 为「品牌名 + 品类钩子」，**赛事前缀 `【PICO Space Program 参赛作品】` 不放名称、放简介首行**；该前缀位置在官方赛规 PDF/表单中尚未逐字证实，提交前以当期表单/FAQ 为准（待核，见第 3 节）。〔源：cloudbreath-xr/vibelab.yaml 第 26–27 行注释；cloudbreath-xr/docs/VIBELAB_RULES.md 第 502、535 行〕
- 备选纯中文品类名：`云息 · 空间呼吸练习`（10 字符）。应用内英文品牌名为 `Cloudbreath`、中文副标为 `云息`。〔源：cloudbreath-xr/app/src/main/kotlin/io/github/boulea7/cloudbreath/i18n/CloudbreathStrings.kt 第 146–147、285–286 行〕

### 1.2 副标题 / 一句话简介（Slogan）

**Vibe Lab 主用版（现行清单原文，实测 44 字符，≤80）：**

```text
注视云团捏合开始：三种精确呼吸节律、CC0 音景混音与打卡日历，完全离线的空间呼吸练习。
```

该句覆盖「谁 + 什么场景 + 空间独有能力 + 结果」：PICO Space Pro 空间内注视云团捏合、三种节律、CC0 混音、打卡、完全离线。〔源：cloudbreath-xr/vibelab.yaml 第 24 行 `app.slogan`；cloudbreath-xr/README.md 第 13–29 行〕

**PICO Store 一句话 ≤60 字符变体（实测 31 字符）：**

```text
注视云团捏合呼吸：三种节律、CC0 音景与打卡日历，完全离线。
```

### 1.3 短描述（商店短介绍 / 搜索摘要位）

```text
云息是一款面向 PICO Space Pro 的完全离线空间呼吸练习应用。注视原创柔白云团并捏合，即可跟随 4-7-8、方块 4-4-4-4 与共振（约 5.5 次/分）三种经逐毫秒核验的节律练习；另有睡前放松、快速重置两个自动换节律序列，三套可任意混音的 CC0 自然音景，以及自动打卡日历、连续天数与趋势统计。无账号、无数据收集、不申请网络权限。
```

- 实测 175 字符。用途：商店「短描述 / 简介摘要」字段；若目标表单只有 slogan + 长描述（Vibe Lab 即如此），可将本段作为长描述开头或审核沟通补充。各商店短描述字段长度上限以提交表单为准（待核）。
- 事实依据：三种节律参数与默认共振模式〔源：cloudbreath-xr/README.md 第 15–17 行〕；两个序列时长与半开边界自动切换〔源：README.md 第 18 行；CloudbreathStrings.kt 第 159–167 行〕；离线 / 无账号 / 无权限〔源：README.md 第 31 行；cloudbreath-xr/PRIVACY.md 第 8–19 行〕。
