# Parallax Studio artwork

The two offset slide mounts share an optical axis. The launcher's flat mark comes from compositing the three groups in [the editable SVG](parallax-symbol.svg). Each spatial layer is a 1024 × 1024 PNG with its own signed distance mask. The base is opaque throughout the inscribed circle. The second and third layers contain the mint and ivory mounts. [PICO app icon and layering guide](https://developer-cn.picoxr.com/document/spatial-design/app-icon/)

The bundled motion study is an original 4-second, 480 × 270 monocular video at 24 fps. Follow the jade sphere as it crosses in front of the clay sphere. Their outlines give you a point of reference when comparing the eyes. The clip contains 96 distinct frames and has no audio. The SVG, renderer and motion study use the [repository's MIT license](../../../LICENSE).

The 1024 × 768 sample photograph, *Dead Mesquite*, comes from the U.S. National Park Service. NPGallery lists it as public domain. Its WebP bytes match the sample in the repository's [WebSpatial starter](../../webspatial-react/README.md). [NPS original and rights](https://npgallery.nps.gov/AssetDetail/F44FF828-155D-4519-3E8CDA6F43338416)

## Regenerate the artwork

The generators use Python 3 and NumPy. The icon export also needs Inkscape, Pillow and SciPy. The motion export uses FFmpeg with the VP9 encoder.

```sh
python3 art/render_icons.py
python3 art/render_motion.py
```
