# WebSpatial 空间练习

这是一个 React + TypeScript 示例。首页用加减键计数，支持编辑名称、归零和独立显示。IndexedDB 事务合并同源窗口的计数与改名操作，第一次编辑时会迁移旧版 localStorage 记录。独立显示窗口会随主窗口更新。浏览器限制弹窗或存储时，可在当前窗口查看计数。界面默认使用简体中文，支持切换英语。

“材质”页可以在沙丘实景、两种摄影棚照明、纯白和纯黑背景之间切换。选择磨砂或不透明试片会同步更改底部导航。两张摄影棚画面使用同一机位，主光分别从左上和右后照入。展开“查看空间几何体”可以给球体和方块换色，普通浏览器显示二维光照示意，WebSpatial 使用 SDK 的纯色几何材质。“规格”列出示例的间距与字号。

![桌面浏览器中的空间计数器，显示计数、编辑名称及独立查看操作](../../docs/media/webspatial-counter-desktop.webp)

![相同照片上的磨砂与实底试片，桌面浏览器实拍](../../docs/media/webspatial-material-desktop.webp)

[摄影棚前侧柔光](../../docs/media/webspatial-studio-softbox.webp) · [同一机位的右后轮廓光](../../docs/media/webspatial-studio-rim.webp) · [360 px 宽度下的材质试片](../../docs/media/webspatial-material-narrow.webp) · [窄屏交互规格页](../../docs/media/webspatial-spec-narrow.webp)

## 本地运行

在本目录执行以下命令，然后打开终端打印的本机地址。

```bash
npm install
npm run dev
```

在本机打开 `http://localhost:5173/?view=materials&environment=softbox` 可直接进入摄影棚。切换照明时地址栏会更新，可以复制当前地址与其他人分享相同的场景。

```bash
npm run build
node ../../tools/spatial-lint/cli.mjs --strict .
```

安装测试用 Chromium 后，可复现多窗口并发、存储失败、弹窗焦点和 WebXR 会话退出的回归测试。

```bash
npx playwright-core install chromium
npm run test:browser
```

## 在头显运行

启动开发服务器并连接已授权的头显后，可执行以下命令。修改清单后，重新打开头显应用以读取新窗口配置。

```bash
adb reverse tcp:5173 tcp:5173
pico-cli url launch --manifest-url http://localhost:5173/app.webmanifest
```

## 复用界面

- 主窗口使用近白色阅读面。试片和悬浮导航的亮边沿光源方向渐隐，背景模糊仅作用于玻璃表面。鼠标从侧面经过时反光会轻微移动，开启减少动效后保持静止。减少透明度或缺少背景模糊支持时使用实底，键盘焦点有单独的高对比轮廓。
- 本例为眼手输入保留至少 60 px 的点击区域、16 px 的相邻按钮间距和 24 px 的重置操作间距。可以从同一组变量取值。[CSS 变量](src/tokens/spatial-tokens.css) · [TypeScript 参数](src/tokens/spatialTokens.ts)
- 编辑面板在保存时才写入名称。按取消或 Esc 会保留原值。打开编辑面板或重置确认时，焦点移到标题，用户可以自行选中输入框。

## 素材与界面参考

标题栏、浏览器标签和 Web 应用清单共用 v0.3.0 原有的蓝色图标。仓库内的 Spatial Compose 与 Controller Tracker 两个原生示例也沿用各自的启动图标。三者都是示例自己的应用标识。[Web 图标](public/icon-spatial.svg) · [Spatial Compose 图标](../spatial-compose-kotlin/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png) · [Controller Tracker 图标](../controller-tracker-harness/app/src/main/res/mipmap-xxxhdpi/ic_spatial_launcher.png)

照片取自美国国家公园管理局的《Dead Mesquite》，原始素材标为公共领域。本例随包提供 1024 × 768 的 WebP，可在离线运行时使用。照片用于观察玻璃背后的纹理，文档插图则截自实际浏览器预览。[NPS 原图与使用权](https://npgallery.nps.gov/AssetDetail/F44FF828-155D-4519-3E8CDA6F43338416)

两张摄影棚底图由本项目用 Blender Cycles 渲染。纸材、纹理和面积灯均在场景中生成。两张 WebP 随示例提供，采用仓库许可证。[摄影棚柔光](public/studio-environment.webp) · [摄影棚轮廓光](public/studio-environment-rim.webp) · [许可证](../../LICENSE)

页内功能图标来自 Feather 4.29.2，采用 MIT 许可证。主窗口与悬浮导航的分层参考 Apple 的材质指引，Web 版以 CSS 实现轻微模糊，保留系统减少透明度和减少动效选项。[Feather](https://github.com/feathericons/feather/tree/v4.29.2) · [随包许可证](public/FEATHER-LICENSE.txt) · [Apple Materials](https://developer.apple.com/design/human-interface-guidelines/materials)
