"""Render the web game's authored orbital emblem into PICO launcher layers."""
import os
from pathlib import Path
import shutil
import subprocess
from tempfile import TemporaryDirectory
from xml.etree import ElementTree as ET

ANDROID = Path(__file__).resolve().parents[1]
SOURCE = ANDROID.parent / "web/icon.svg"
RESOURCES = ANDROID / "app/src/main/res"
SVG = "{http://www.w3.org/2000/svg}"
ET.register_namespace("", SVG[1:-1])


def main():
    source = ET.parse(SOURCE).getroot()
    shapes = [node for node in source if node.tag != SVG + "defs"]
    # The source paints the field, rear orbit, planet, near orbit, ship and distant marker.
    assert [node.tag.removeprefix(SVG) for node in shapes] == ["rect", "path", "circle", "path", "path", "circle"]
    with TemporaryDirectory() as scratch:
        work = Path(scratch)
        layers = []
        for level, selected in enumerate(((0,), (1, 2, 5), (3, 4))):
            layer = ET.Element(source.tag, {**source.attrib, "width": "1024", "height": "1024"})
            layer.append(source.find(SVG + "defs"))
            layer.extend(shapes[i] for i in selected)
            svg, png = work / f"layer-{level}.svg", work / f"layer-{level}.png"
            ET.ElementTree(layer).write(svg, encoding="utf-8")
            subprocess.run(["inkscape", str(svg), "--export-area-page",
                            "--export-background-opacity=0", f"--export-filename={png}"], check=True)
            layers.extend(["--image", str(png)])
        main_dir = work / "app/src/main"
        main_dir.mkdir(parents=True)
        (work / "settings.gradle.kts").write_text('rootProject.name = "OrbitIcon"\ninclude(":app")\n')
        (work / "app/build.gradle.kts").write_text('plugins { id("com.android.application") }\n')
        (main_dir / "AndroidManifest.xml").write_text(
            '<manifest xmlns:android="http://schemas.android.com/apk/res/android"><application/></manifest>\n')
        subprocess.run([os.environ.get("PICO_CLI","pico-cli"), "project", "icon", "create",
                        "--dir", str(work.resolve()), "--target-module", ":app", "--format", "json", *layers], check=True)
        outputs = [f"drawable/icon_3d_{kind}_{i}.png" for kind in ("sdf","layer") for i in range(3)]
        for name in [*outputs, "mipmap-xxxhdpi/ic_spatial_launcher.png", "values/drawables_3d.xml"]:
            dest = RESOURCES / name
            dest.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(main_dir / "res" / name, dest)


if __name__ == "__main__":
    main()
