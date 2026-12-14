# Orbit Courier art credits

The Moon in `web/assets/planet-atlas.webp` uses the 1024 × 512 LROC color map and LOLA elevation map from Ernie Wright's **CGI Moon Kit** at NASA's Scientific Visualization Studio. Source imagery came from the Lunar Reconnaissance Orbiter Camera team at Arizona State University. The SVS map includes Lunar Orbiter Laser Altimeter data at the poles. The LOLA elevation map supplies the surface relief across the visible hemisphere. For the game we selected a visible hemisphere, added directional lighting and calibrated the tones for a small display. [NASA CGI Moon Kit](https://svs.gsfc.nasa.gov/4720/) · [Original color map](https://svs.gsfc.nasa.gov/vis/a000000/a004700/a004720/lroc_color_poles_1k.jpg) · [Original elevation map](https://svs.gsfc.nasa.gov/vis/a000000/a004700/a004720/ldem_3_8bit.jpg) · [NASA imagery guidelines](https://www.nasa.gov/nasa-brand-center/images-and-media/)

The ice moon, ringed gas giant, star and mineral asteroid use original procedural materials authored for Orbit Courier. The ship, mooring clamps, station, telescope engraving, stars and rings are original Canvas artwork. These original assets are available under the repository license.

## Rebuild the atlas

The distributed WebP contains five 288 × 288 tiles, ordered Moon, ice, gas, star and rock. All game artwork ships with the game and loads locally. The optional baking step uses Blender's bundled NumPy and Google's `cwebp` encoder. From this example's root, download the source maps to a temporary directory, then run the following commands.

```sh
curl -fLsS 'https://svs.gsfc.nasa.gov/vis/a000000/a004700/a004720/lroc_color_poles_1k.jpg' -o /tmp/orbit-courier-moon.jpg
curl -fLsS 'https://svs.gsfc.nasa.gov/vis/a000000/a004700/a004720/ldem_3_8bit.jpg' -o /tmp/orbit-courier-relief.jpg
shasum -a 256 /tmp/orbit-courier-moon.jpg /tmp/orbit-courier-relief.jpg
blender -b --factory-startup --python-exit-code 1 --python web/assets/bake_planets.py -- /tmp/orbit-courier-moon.jpg /tmp/orbit-courier-relief.jpg /tmp/orbit-courier-atlas.png
cwebp -quiet -q 96 -m 6 -alpha_q 100 /tmp/orbit-courier-atlas.png -o web/assets/planet-atlas.webp
```

The color map has SHA-256 `b246064f217f8d479df78c49c7c8595a8f5fbda008a72fd539978d2e121e0109`. The elevation map has SHA-256 `6d93f887e7d8bedfe35ab89ba785e5e3ca12381bd092a5e6abe2c707dda8bb98`.

The radio dish uses a trimmed isometric sprite from Kenney Space Kit. The button cue is select_003.ogg from Kenney Interface Sounds. Both are CC0 1.0. [Space Kit](https://kenney.nl/assets/space-kit) · [Interface Sounds](https://kenney.nl/assets/interface-sounds) · [CC0](https://creativecommons.org/publicdomain/zero/1.0/)
