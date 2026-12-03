# 头显后台 WebView 验收

本目录是单独的 Android Instrumentation APK，目标是设备上已安装、使用相同调试签名的回声花园产品。验收器借用产品 Application 已绑定的本机地址，以静音和减弱动态打开打包的正常入口，点击游戏按钮并检查第一句、错音保留前缀、合鸣、暂停、第二句续演和短谱码刷新恢复。验收器使用独立 WebView 数据目录，且不创建 Activity。

先在示例根目录构建验收器，再对选定的测试设备运行。已冻结的游戏包可以继续使用。

```sh
./gradlew -p smoke --max-workers=1 assembleDebug
adb -s "$ANDROID_SERIAL" install -r -t smoke/build/outputs/apk/debug/EchoGardenSmoke-debug.apk
adb -s "$ANDROID_SERIAL" shell am instrument -w dev.picospace.echogarden.smoke/.EchoGardenSmoke
```

成功输出包含 `ECHO_GARDEN_WEBVIEW_OK`、真实 WebView 版本、渲染路径和最终状态。这个用例验证离屏 WebView 的产品交互。双眼显示、指尖触键、空间定位与佩戴舒适度需要前台头显体验。
