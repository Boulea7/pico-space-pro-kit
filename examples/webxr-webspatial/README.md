# WebXR 空间模式检测

这个单页示例询问浏览器是否支持透视 AR、虚拟现实 VR 和页面内显示。用户进入沉浸模式后，示例用 WebGL 为每只眼分别绘制方块，并把它固定在初始视线前方约一米处。退出后可再次进入。

如果运行时提供有界地面参考空间，运行记录会显示安全区的顶点数量。普通桌面浏览器可以打开检测界面，实际透视、双眼画面和安全区需要在支持的头显上检查。

## 在本机查看

在仓库根目录运行以下命令，然后打开本机的 8080 端口。

```sh
python3 -m http.server 8080 --bind 127.0.0.1 --directory examples/webxr-webspatial
```

## 在头显运行

WebXR 需要安全上下文。连接已授权的头显后，在仓库根目录运行脚本，通过 USB 转发到头显上的 localhost。

```sh
./scripts/serve-webxr-demo.sh
```

在头显浏览器打开 `http://localhost:8080/`。安装了 PICO CLI 时也可在脚本后加 `--launch` 打开清单。开发空间面板和独立窗口时可使用独立的 React 示例。[WebSpatial 空间练习](../webspatial-react/README.md)
