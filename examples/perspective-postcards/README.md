# 借景邮票 · Perspective Postcards

移动视点，让分布在不同深度的三件纸雕拼成图案。鲸落湾藏着鲸尾，橘帆港藏着帆船，苔原谷藏着狐狸。拍好后，转到侧面看它们原来相隔多远。

![鲸落湾取景台与四个捏合方向键](store/cover.jpg)

![游戏内拍下的橘帆港明信片](media/saffron-quay.jpg)

## 试玩

从本目录启动静态网页，无需安装 JavaScript 依赖。

```sh
python3 -m http.server 8080 --bind 127.0.0.1 --directory web
```

在浏览器打开 `http://127.0.0.1:8080`。首次打开后，支持 Service Worker 的浏览器会缓存三座景台。在头显窗口注视四个方向键并捏合，轮廓合拢后选择「拍摄」。每次移动都可撤销。手机或鼠标也可拖动取景。键盘方向键移动，按住 Shift 加大步幅，空格拍照。提示会指出还要往哪个方向移动。可以撤销上次拖动或按键，也可重置本关视点。

同一网址的窗口共享相册，各自记住当前景点和未完成的构图。每个景点在相册占一张；同一天拍摄多次，也会保存最后一次成功的构图。重新取景、误拍或中途放开取消的手势都会保留原件。相册打开时能看到其他窗口刚刚拍好的卡；点一张卡就能回看或导出。导出的是带拍摄当天本地日期的 1600 × 1000 虚拟明信片 PNG。玩家可以自己选择保存位置。

## 空间取景与 Android

支持沉浸式 WebXR 的安全页面会提供「空间取景」。坐着看向纸景下沿，注视四个方向键并捏合即可完成对位。注视「拍摄」捏合，然后可看侧面、换景或通过「窗口相册」导出。两眼分别渲染，移动头部也会改变透视。手柄可用扳机选择同一组按钮。

Android 包内含全部图形与代码。窗口使用 WebView，系统浏览器支持沉浸时可从窗口打开它。Android 窗口把成品保存在应用内，再次打开或本地服务换端口后仍可回看。升级时会接续原网址上可读取的旧相册。系统浏览器保管自己的相册。在 Android 窗口导出会调用系统文件保存器。应用使用回环 HTTP 读取随包资源，没有账户、远程素材、摄像头或录音权限。

```sh
./gradlew --offline --max-workers=2 :app:assembleDebug :app:assembleDebugAndroidTest
node --test tests/*.test.mjs
```

本机构建需要 Android SDK 35、JDK 17 或以上及已缓存的 Gradle 依赖。游戏 APK 在 `app/build/outputs/apk/debug/app-debug.apk`。单独的 `androidTest` APK 是验收工具，运行其 `dev.picospace.postcards.PostcardSmokeRunner` 后，会在独立的临时回环网址加载正式游戏，用两份正式 WebView 和隔离的应用存储检查误拍、移动、撤销、拍摄、侧视、双窗口跨端口收藏和相册重开，最后将导出的虚拟 PNG 写入并核对应用私有临时文件。设备实际佩戴、光学效果、手势识别和系统文件选择界面需要分别体验。

## 素材与许可

三座景台、图标、纸雕轮廓、程序绘图、邮戳和游戏代码为本项目原创，随 Kit 的 MIT 许可分发。Android 本地服务器沿用 Neon Coaster 的 MIT 实现，改为只提供随包资源。Gradle Wrapper 使用 Apache License 2.0。随 APK 放入了 Kit 与 Neon Coaster 的许可文本。[Kit MIT](licenses/Kit-MIT.txt) · [Neon Coaster MIT](licenses/Neon-Coaster-MIT.txt)

用静态服务器提供整个示例目录，打开 [双眼捏合测试](tests/xr.html)，可验证固定头姿取景、手部漂移、取消、跟踪丢失、拍摄与返回相册。

## CC0 素材

印刷纸纹取自 Poly Haven White Plaster 02 的 `white_plaster_02_diff_2k.jpg`。确认音取自 Kenney Interface Sounds 的 `click_003.ogg`。两项均为 CC0 1.0，随应用离线提供。[图像来源](https://polyhaven.com/a/white_plaster_02) · [音效来源](https://kenney.nl/assets/interface-sounds) · [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/)
