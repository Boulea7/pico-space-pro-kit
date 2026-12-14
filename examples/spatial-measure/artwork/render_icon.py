"""Export the three authored SVG layers through PICO's Spatial icon generator."""

from pathlib import Path
import os
import shutil
import subprocess
import tempfile
import xml.etree.ElementTree as ET


SOURCE = Path(__file__).with_name("point-ruler.svg")
RESOURCES = SOURCE.parents[1] / "app/src/main/res"
LAYERS = ("background", "blade", "points")
SVG = "http://www.w3.org/2000/svg"


def main():
    ET.register_namespace("", SVG)
    with tempfile.TemporaryDirectory() as directory:
        work = Path(directory)
        for name in LAYERS:
            tree = ET.parse(SOURCE)
            for group in tree.getroot().findall(f"{{{SVG}}}g"):
                if group.get("id") != name:
                    tree.getroot().remove(group)
            svg, png = work / f"{name}.svg", work / f"{name}.png"
            tree.write(svg, encoding="utf-8")
            subprocess.run([
                "inkscape", str(svg), "--export-area-page", "--export-background-opacity=0",
                f"--export-filename={png}",
            ], check=True)

        # The official tool also updates manifest metadata, so generate in an empty module.
        module = work / "app"
        main_dir = module / "src/main"
        main_dir.mkdir(parents=True)
        (work / "settings.gradle.kts").write_text('rootProject.name = "PointRulerIcon"\ninclude(":app")\n')
        (module / "build.gradle.kts").write_text('plugins { id("com.android.application") }\n')
        (main_dir / "AndroidManifest.xml").write_text(
            '<manifest xmlns:android="http://schemas.android.com/apk/res/android"><application/></manifest>\n'
        )
        args = [
            os.environ.get("PICO_CLI", "pico-cli"), "project", "icon", "create",
            "--dir", str(work), "--target-module", ":app",
        ]
        for name in LAYERS:
            args += ["--image", str(work / f"{name}.png")]
        subprocess.run(args, check=True)

        outputs = [f"drawable/icon_3d_{kind}_{i}.png" for kind in ("layer", "sdf") for i in range(3)]
        outputs += ["mipmap-xxxhdpi/ic_spatial_launcher.png", "values/drawables_3d.xml"]
        for relative in outputs:
            target = RESOURCES / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(main_dir / "res" / relative, target)


if __name__ == "__main__":
    main()
