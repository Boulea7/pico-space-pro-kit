# 点尺图标

空心端点代表测量起点，暖黄色实心端点代表终点。中间的五个刻度直接切入尺身轮廓。主图层放在中央，侧视时两个端点仍落在尺身上。淡青白色底层完全不透明，光照和阴影交给空间启动器。[PICO 图标与分层规范](https://developer-cn.picoxr.com/document/spatial-design/app-icon/)

三个独立图层在同一份原创矢量文件中。图片与脚本使用本仓库的 MIT 许可。[可编辑源图](point-ruler.svg) · [许可证](../../../LICENSE)

在本目录安装好 Inkscape、Python 3 与 `@picoxr/pico-cli` 后运行

```sh
python3 render_icon.py
```

导出器只需要本机工具。它先从主图导出三个 1024 像素 PNG，再调用官方图标工具生成三张距离场和静态启动图。输出写入 Android 模块的资源目录。可用 `PICO_CLI` 指定本机命令路径。若较新 Java 为 JNA 输出 restricted native access 警告，可在本次命令前附加 `JAVA_TOOL_OPTIONS=--enable-native-access=ALL-UNNAMED`。
