# 回声花园 · Echo Garden

六株植物围成一座水上乐园。先听花开的先后，再按同一顺序演奏。每株花都有固定的空间位置、名称、编号、剪影和音色。第一句是月莲、铃兰、蓝晶（2、1、3）。九句乐谱分为初绽、潮起和合鸣，从三株乐器逐渐扩展到六株，共 42 音。每句完成后，花园会将其中的音重新编成一小段和声。

![林景前方的六株植物和对应的演奏键](store/cover.jpg)

桌面浏览器实拍。注视花或对应琴键并捏合即可演奏。第一句会依次点亮月莲、铃兰和蓝晶，玩家可用键盘 2、1、3 回奏。

## 演奏

| 入口 | 操作 |
| --- | --- |
| PICO 窗口或手机 | 注视植物或下方同名演奏键并捏合，触屏也可点选。 |
| PICO Browser 沉浸模式 | 点击「进入头显」。注视花或编号牌并捏合一次发声。可注视设置键来暂停、静音、减弱动态或回到窗口编辑花谱。手柄可选同一目标。开启「轻敲」后可用指尖或手柄前端敲近处琴键。乐器的声音从对应的花发出。 |
| 桌面 | 点击植物或使用数字键 1–6。R 重听，M 静音，Esc 暂停或继续。 |
| 自由演奏 | 任意演奏，自动保存最近八个音。「我的花谱」可以挑一音改写、删音、撤销，或用简短的花谱码和同伴换谱。回奏会重现间隔并回赠和声。 |

九句合奏会在每句末自动保存，下次入园可以从下一句继续。独立网页使用浏览器本地存储，Android 宿主额外使用设备上的应用设置。花谱码记录音高和以 50 毫秒为单位的时值，在另一端粘贴即可回奏。也支持直接输入 1–6 的一至八个数字，按均匀节拍演奏。

可坐姿游玩。场景固定，没有自动移动相机。静音时，花的轮廓、编号和当前音序依然提供完整提示。弹错会保留已经弹对的前缀。暂停发生在示范中时，会从该句开头重新播放。打开头显系统面板、离开窗口或结束沉浸会话会暂停乐句并停止余音。回到花园后，按「继续演奏」才会恢复。

## 本地运行

在本示例目录运行以下命令，然后在本机浏览器打开终端报告的地址。网页、三维库、模型和音色均在本地。

```sh
python3 -m http.server 8080 --bind 127.0.0.1 --directory web
node --test test/*.test.mjs
```

Android 安装包使用 Android SDK 35、JDK 21 和仓库内的 Gradle Wrapper。

```sh
./gradlew --offline --max-workers=2 :app:assembleDebug
```

APK 位于 `app/build/outputs/apk/debug/app-debug.apk`，包名为 `dev.picospace.echogarden`。安装后从应用列表打开「回声花园」。Android WebView 提供空间窗口内的触控玩法。如果 WebView 没有沉浸式 WebXR，应用会在点击按钮后将同一局的乐章与设置交给支持 WebXR 的浏览器，再由玩家确认进入。宿主把打包素材挂在仅设备本机可访问的 HTTP 服务上。普通浏览器体验头显模式时，需要支持 WebXR 的可信上下文。

## 作品和许可

- 原创六株植物、曲谱、参数合成的六种音色、启动图标、远山与反光水面随仓库 MIT 许可发布。场景中的植物几何与光照在游戏运行时构成。音频使用 Web Audio 的 HRTF 空间化，无需录音权限。
- Three.js 0.174.0 的两个正式分发文件位于 `web/vendor`，旁边保留上游 MIT 许可。[Three.js](https://github.com/mrdoob/three.js/tree/r174)
- 离线 Android HTTP 宿主沿用 Neon Coaster XR 的 MIT 实现，沿用的版本在本目录附有版权声明。[许可](licenses/Neon-Coaster-MIT.txt)
- 空间控制使用 WebXR 手追可选能力，设备没有提供手指关节时仍可使用支持的射线输入。[WebXR Hand Input](https://www.w3.org/TR/webxr-hand-input-1/)

![自由演奏窗口中的已录琴键和花谱](store/detail.jpg)

受控双眼测试驱动正式花园场景，在固定头姿下验证捏合演奏、开始、静音、退出及丢跟踪。打开静态服务器上的测试页即可重跑。[WebXR 捏合测试](test/xr.html) · [Android WebView 测试步骤](smoke/README.md)

## CC0 素材

林间全景取自 Poly Haven Cedar Bridge Sunset 1 的 `cedar_bridge_sunset_1_1k.hdr`。确认音取自 Kenney Interface Sounds 的 `glass_001.ogg`。两项均为 CC0 1.0，随应用离线提供。[图像来源](https://polyhaven.com/a/cedar_bridge_sunset_1) · [音效来源](https://kenney.nl/assets/interface-sounds) · [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/)
