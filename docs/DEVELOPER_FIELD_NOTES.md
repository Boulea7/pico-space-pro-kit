# PICO Space Pro 开发现场排障

2026 年 12 月 3–4 日在一台 B3110（PICO OS 6、Android 16）上复查。文中给出头显、宿主和接收端各自看到的结果。ADB 命令按 Android SDK Platform-Tools 37.0.3，Web App 启动参数按 `@picoxr/pico-cli` 1.0.0。

## 插线能装 APK，拔线后应用连不上宿主

同一台头显通过 USB 和已授权的无线 ADB 枚举了两次。一次经 USB 部署后，恢复原来的无线 `reverse` 映射，头显应用才重新连到日用宿主。以后需要拔线运行时，先记下那条工作的映射属于哪种传输。向同一设备端口重复绑定可能改变它使用的传输。

在开发机运行下面的只读检查。把 `USB_ID` 和 `WLAN_ID` 设为本次列表中的两个 `transport_id`。在本机分别比对两路读取的非空 `ro.serialno`，只记录是否相同。重连后重新取 ID。

```sh
adb devices -l
adb -t "$USB_ID" get-state
adb -t "$WLAN_ID" get-state
usb_serial=$(adb -t "$USB_ID" shell getprop ro.serialno)
wifi_serial=$(adb -t "$WLAN_ID" shell getprop ro.serialno)
if [ -n "$usb_serial" ] && [ "$usb_serial" = "$wifi_serial" ]; then
  echo '两种传输连接同一台设备'
else
  echo '未能确认是同一台设备'
fi
unset usb_serial wifi_serial
adb forward --list
adb -t "$USB_ID" reverse --list
adb -t "$WLAN_ID" reverse --list
```

`forward --list` 列出主机端的所有转发，按首列识别目标。`reverse --list` 从设备端查看监听，留意标出的传输和两端端口。最后在目标应用发起一次只读请求，并在预期的宿主确认收到它。USB 与无线各验一次，才知道哪条路实际承载应用流量。[ADB 设备选择与端口转发](https://developer.android.com/tools/adb)

USB 短暂恢复时，可用 `spacepro wireless doctor --adb-paths --serial-file "$PICO_SERIAL_FILE" --json` 确认头显实际回答了 shell，身份也与本机留存的参照相符。12 月 5 日复核了同一台头显上的 Persona、Buffin、点尺和过山车。四款均为单 APK，先逐一核对各自新旧包的签名，再用同一通道执行 `pm path --user 0 "$PACKAGE"` 找到已安装的 `base.apk`，在头显用 `sha256sum` 读取完整文件。四份摘要均与各自的候选包一致，每款的应用 UID 和首次安装时间均与升级前一致。Mac 在 04:29:56 和 04:45:57 两次记录连接终止，ADB 守护进程始终相同。第二次断开前，头显先报告 `Awake`，随后报告 `Asleep`。Mac 在两个窗口内均无睡眠或唤醒记录。后来在佩戴期间，Mac 的 IOUSB 设备树也记录到同一硬件多次消失后重新枚举。重新选择时可按原硬件标识核验新的 transport ID；这些记录仍不足以判定线缆、接口或固件是原因。

## 同一份网页能打开，空间副窗或附件却没反应

12 月 5 日实测 Buffin 时，第一次向正式页面派发触摸后，草稿仍在，Mac 上的用户消息和模型运行数均为零。重新进入同一个已配对会话，激活正式发送按钮后，Mac 上的 Claude Code 只收到一条请求，9.443 秒完成。头显同一会话显示了逐字相同的回复。检查这类流程时，记录页面是否提交、宿主是否接单、模型是否完成以及头显是否显示同一回复。佩戴者的眼手操作需要另行实测。

先确认打开网页的入口。原生 APK 里的 Android WebView 由应用的 Activity 承载。本次真机上的工作区在该 WebView 中收到了宿主回复，也能从菜单打开原生副窗。独立的 WebSpatial 示例用 `pico-cli url launch --device "$ADB_SERIAL" --manifest-url "$MANIFEST_URL"` 启动 Web App。把参数改为 `--url` 会在 PICO Browser 打开普通页面。[WebSpatial 示例](../examples/webspatial-react/README.md) · [原生空间窗示例](../examples/spatial-compose-kotlin/README.md)

从日常入口冷启动，记录承载页面的包、路由和窗口。打开副窗后，核对主副窗是否仍指向同一任务。原生应用查自己的 WebView 和窗口回调，从 manifest 启动的应用查 Web App Runtime 中的场景。一次游戏实测里，页面报告支持沉浸式 VR，单目窗口也有动画，活动 XR 会话仍为 `none`。验收沉浸显示时，要在实际进入后记录会话模式与双眼呈现。

桌面浏览器能弹出文件选取框，原生 WebView 的 `WebChromeClient` 没有处理 `onShowFileChooser` 时，Android 默认取消请求。宿主需按请求的文件类型、单选或多选打开系统选择器。将结果交回发起请求的窗口，用户取消时以空结果结束这一次回调。[Android 文件选择回调](https://developer.android.com/reference/android/webkit/WebChromeClient#onShowFileChooser(android.webkit.WebView,android.webkit.ValueCallback,android.webkit.WebChromeClient.FileChooserParams))

复查时先写一行草稿，选取自建文件后在发送前退出，再试一次取消选择，核对草稿和附件各自的状态。系统「文件 → 分享」还要测试目标应用已经打开的情况。真机有一次从已打开的目标应用看见预览，显式发起传输、接收端同意后，落盘文件与发起端 SHA-256 相同。网页草稿测试、系统选择器回调、接收端落盘分别记录。

## 浏览器改好了，装上的版本还是旧界面

从准备分发的 APK 解出网页，和同一次正式构建逐文件比对。包括入口 HTML、脚本、样式和稍后才加载的资源，同时检查缺少或多出的文件。现场有两个客户端，一个连日用宿主，另一个并装在同一台头显上，连隔离测试宿主。两端各使用与宿主匹配的协议。两个正式 APK 各含 11 个 Web 文件，逐个比对后用包内文件运行了页面。可用 `unzip -Z1 "$APK"` 找到本项目的资源前缀。

对新旧 APK 分别运行 `apksigner verify --print-certs "$APK"` 核对签名证书，用 `aapt2 dump badging "$APK"` 核对应用 ID 和版本号（Android Build-Tools 36.0.0）。实测中，前一版在头显冷启后保留了历史，并与原配对宿主完成了新一轮往返。新一版沿用原应用 ID 和签名，原位升级后读回的 `base.apk` 与待装文件 SHA-256 一致。新一版仍需在头显冷启并复查原配对和往返。并装的新包名使用另一份应用数据。[Android 应用签名](https://developer.android.com/studio/publish/app-signing)

## 终端列表有条目，一开副窗就抢走主窗连接

用临时工作区准备一个空任务和一个有两个真实伪终端（PTY）的任务。在按任务显示终端的客户端里检查空任务的菜单，再切到有终端的任务，选中第二行。此次两套协议的桌面复测里，空任务没有独立终端入口。打开已有终端的副窗或高亮已有行时，副窗的终端 WebSocket 数均为零，主窗仍能输入。

显式接管后，副窗建立一条连接，原连接关闭。用一次简单运算核对真实 shell 的输出和屏幕上的字符。关闭副窗后，主窗保留原选择，手动接回后还能看见副窗留下的输出。两套协议各连匹配的隔离宿主。真机上也分别核实了默认未连接和显式创建临时 PTY，日用客户端与并装测试客户端使用各自的配对。桌面副窗和头显原生窗口分别验收。

## 投屏返回 HTTP 200，OBS 仍然只有静帧

从头显的「投屏」进入设备提供的 `/cast` 页面，点「建立投屏」，在头显完成当次系统确认。该页面先查会话状态并发起请求，播放器出现播放事件后才通知成功。本次唤起请求返回 HTTP 200 和业务码 0，但 USB、无线各自转发的同一媒体路径随后均返回 404，收到的视频包数为零。另一次状态查询同为 HTTP 200，业务码却是 −4。

沿同一传输读取播放器请求的媒体路径（这版为 `/test.flv?abr_pts=-800`），先找带展示时间戳的 FLV 视频数据包，再解码。一次 OBS 仍按约 30 fps 渲染时，两个已登记的投屏源都已结束。另一次设备编码器曾报 3840 × 2160、约 29.94 fps，记录的是当时的源端采样。工具包 v0.3.0 的 `spacepro cast camera` 另走 scrcpy 摄像头采集，其 `--camera-fps` 默认请求 30 fps。[摄像头采集实现](../internal/cast/cast.go)

### 画面有多少张真正发生了变化？

在自己生成的画面里放上持续递增、接收端也能读出的标记。对本地测试文件，下面两条命令分别列出每个视频包的展示时间戳，以及解码缩图的逐帧摘要（FFmpeg 9.1）。同时看连续相同摘要、标记值和长时间间隔。缩图适合发现整幅静止，细小字形的变化要在标记所在区域以原分辨率核对。

```sh
ffprobe -v error -select_streams v:0 -show_entries packet=pts_time,flags -of csv=p=0 "$TEST_FLV"
ffmpeg -v error -i "$TEST_FLV" -map 0:v:0 -an -vf 'scale=160:90:flags=area,format=gray' -fps_mode passthrough -f framemd5 -
```

| 实测样本 | 怎样判读 |
| --- | --- |
| 30 fps 的合成文件中，每个动画画面保留两帧 | 120 个展示包只有 59 次相邻画面变化，约每秒 15 次。编码或导出的 30 fps 只说明时间安排。 |
| 真机上的合成应用在独立虚拟显示器约每秒绘制 89.8 次 | 无线接收端解码 126 帧，160 × 90 亮度缩图全部相同，全部缺少源图案。遇到此结果，先核对目标 Activity 的 display ID 和采集器选择的显示器，再验图案。该次接收没有捕获到可验证的动态图。 |

## 能列出 DP 模式，如何确认输入源？

一次按名称查找 `DP_IN0`、`DP_IN1` 返回空列表，命令却已成功并输出了其他相机行。这个固件的 `SensorTest getcaminfo` 允许传感器名称列留空。保留每一行的模块 ID、格式、宽、高及旋转角，再按模块归并。该机上两个 DP 输入模块的十进制 ID 分别为 `2097152` 和 `4194304`。只读原始入口为 `adb -t "$USB_ID" shell /system_ext/bin/SensorTest getcaminfo`。[含空名称行的回归用例](../internal/xr/xr_test.go)

模式表给出模块声明的能力。要确认此刻的来源和时序，还要在实际输入上显示标记，从相应接收端读到该标记并记录协商时序。命令失败、命令成功但没列该模块、列出模式但未测到信号，这三种结果应分别记录。[Mac 三屏与扩展坞实测](MAC_THREE_DISPLAY_FIELD_REPORT.md)

## 源图正确，启动器却显示另一张图或裁掉边缘

从产品正式图标保留一份像素基准。检查最终 APK 的启动 Activity 与 application 实际使用的 `android:icon`、`android:roundIcon`，再按清单引用逐项对应 PICO 的 `icon.3d.list` 与 `icon.sdf.list`。按声明的前后关系正确叠合图层，再与对应版本、相同分辨率的基准比对 RGBA。一次基准检查中，1024 × 1024 的全部 1,048,576 个合成像素都相同。[工具包图层与距离场顺序](../examples/spatial-compose-kotlin/app/src/main/res/values/drawables_3d.xml)

再按圆形遮罩预览，检查关键轮廓离圆心最远的像素。Android 自适应图标在 108 × 108 dp 画布中央给出 66 × 66 dp 安全区。用 PackageManager 回读启动 Activity 解析出的图标，核对系统选中了哪一项资源。真实启动器中的遮罩、可辨度和空间层次需另行观察。[Android 自适应图标规范](https://developer.android.com/develop/ui/compose/system/icon_design_adaptive)
