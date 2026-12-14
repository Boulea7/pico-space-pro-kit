"""Render the editable symbol as three spatial layers and a flat launcher."""
import subprocess
import tempfile
from pathlib import Path
from xml.etree import ElementTree

import numpy as np
from PIL import Image
from scipy.ndimage import distance_transform_edt

HERE = Path(__file__).resolve().parent
RES = HERE.parent / "app/src/main/res"
NAMES = ("base", "rear", "near")


def export_layer(name, directory):
    document = ElementTree.parse(HERE / "parallax-symbol.svg")
    root = document.getroot()
    for node in list(root):
        if node.get("id") in NAMES and node.get("id") != name:
            root.remove(node)
    svg = directory / f"{name}.svg"
    png = directory / f"{name}.png"
    document.write(svg, encoding="utf-8", xml_declaration=True)
    subprocess.run(
        ["inkscape", str(svg), "--export-area-page", f"--export-filename={png}"],
        check=True,
    )
    with Image.open(png) as image:
        return image.convert("RGBA")


def distance_mask(layer):
    inside = np.asarray(layer.getchannel("A")) >= 128
    distance = distance_transform_edt(inside) - distance_transform_edt(~inside)
    # Positive values point into the silhouette, with the contour at half gray.
    values = np.rint(np.clip(128 + distance * 4, 0, 255)).astype(np.uint8)
    return Image.fromarray(values).convert("RGB")


if __name__ == "__main__":
    drawable = RES / "drawable-nodpi"
    launcher = RES / "mipmap-xxxhdpi"
    drawable.mkdir(parents=True, exist_ok=True)
    launcher.mkdir(parents=True, exist_ok=True)
    composite = Image.new("RGBA", (1024, 1024))
    with tempfile.TemporaryDirectory() as scratch:
        for index, name in enumerate(NAMES):
            layer = export_layer(name, Path(scratch))
            alpha = np.asarray(layer.getchannel("A"))
            if not alpha.any():
                raise ValueError(f"The {name} layer is empty")
            if index == 0:
                y, x = np.ogrid[-511.5:512, -511.5:512]
                if np.any(alpha[(x * x + y * y) <= 512 ** 2] != 255):
                    raise ValueError("The PICO background must cover the inscribed circle")
            layer.save(drawable / f"icon_3d_layer_{index}.png", optimize=True)
            distance_mask(layer).save(drawable / f"icon_3d_sdf_{index}.png", optimize=True)
            composite.alpha_composite(layer)
    composite.resize((512, 512), Image.Resampling.LANCZOS).save(
        launcher / "ic_spatial_launcher.webp", lossless=True
    )
