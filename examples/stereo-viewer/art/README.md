# Parallax Studio artwork

The two offset slide mounts share an optical axis. The launcher's flat mark comes from compositing the three groups in [the editable SVG](parallax-symbol.svg). Each spatial layer is a 1024 × 1024 PNG with its own signed distance mask. The base is opaque throughout the inscribed circle. The second and third layers contain the mint and ivory mounts. [PICO app icon and layering guide](https://developer-cn.picoxr.com/document/spatial-design/app-icon/)

The bundled motion study is an original 4-second, 480 × 270 monocular video at 24 fps. Follow the jade sphere as it crosses in front of the clay sphere. Their outlines give you a point of reference when comparing the eyes. The clip contains 96 distinct frames and has no audio. The SVG, renderer and motion study use the [repository's MIT license](../../../LICENSE).

The 1024 × 768 sample photograph, *Dead Mesquite*, comes from the U.S. National Park Service. NPGallery lists it as public domain. Its WebP bytes match the sample in the repository's [WebSpatial starter](../../webspatial-react/README.md). [NPS original and rights](https://npgallery.nps.gov/AssetDetail/F44FF828-155D-4519-3E8CDA6F43338416)

## Sound and picture timing

The [sound sample](../app/src/main/res/raw/sample_sync.mp4) pairs the moving sculpture with three quiet notes. Each lamp in the upper left lights for three frames when its note starts. A small pointer underneath advances throughout the four seconds. The score, marker artwork and generator use the repository's MIT license.

| Lamp center in source pixels | First lit frame (zero-based) | Picture onset | Note |
| --- | ---: | ---: | ---: |
| 31, 29 | 18 | 0.750 s | G4, 392 Hz |
| 49, 29 | 48 | 2.000 s | B4, 493.88 Hz |
| 67, 29 | 78 | 3.250 s | D5, 587.33 Hz |

The MP4 contains H.264 video at 480 × 270 and 24 fps, plus mono 48 kHz AAC-LC audio. In the decoded sample, a 5 × 5 patch at each lamp center has a mean green level above 240 when lit and below 100 when dark (8-bit RGB). At a −52 dBFS threshold over 1 ms windows, each note crosses the threshold 1 ms after its lamp starts. The decoded clip peaks at −20.11 dBFS. These are source measurements. Headset audio routing, processing and display presentation introduce their own delay.

## Regenerate the artwork

Run these commands from the sample root (`examples/stereo-viewer`). The icon and silent-motion generators use Python 3 and NumPy. The icon export also needs Inkscape, Pillow and SciPy. The motion export uses FFmpeg with the VP9 encoder. The sound sample uses the existing silent clip, the Python standard library, FFmpeg with libx264 and AAC, and ffprobe. Its verification decodes pictures and PCM in memory.

```sh
python3 art/render_icons.py
python3 art/render_motion.py
python3 art/render_sync_sample.py
python3 art/render_sync_sample.py --check
```
