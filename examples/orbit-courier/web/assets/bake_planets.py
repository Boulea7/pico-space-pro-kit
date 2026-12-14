"""Bake Orbit Courier's offline material atlas with Blender's bundled NumPy.

blender -b --factory-startup --python bake_planets.py -- moon.jpg relief.jpg planet-atlas.png
"""
from pathlib import Path
import math
import struct
import sys
import zlib

import bpy
import numpy as np

CELL = 288
RADIUS = CELL / 2 - 3
row, col = np.mgrid[:CELL, :CELL]
nx = (col + 0.5 - CELL / 2) / RADIUS
ny = (CELL / 2 - row - 0.5) / RADIUS
nz = np.sqrt(np.maximum(0.0, 1 - nx * nx - ny * ny))
mask = np.clip((1 - np.hypot(nx, ny)) * RADIUS + 0.50, 0, 1)
lon = np.arctan2(nx, nz)
lat = np.arcsin(np.clip(ny, -1, 1))
light = np.array([-0.63, 0.57, 0.53])
light /= np.linalg.norm(light)
diffuse = nx * light[0] + ny * light[1] + nz * light[2]


def hash3(x, y, z):
    with np.errstate(over='ignore'):
        value = x.astype('int64').astype('uint32') * 374761393 + y.astype('int64').astype('uint32') * 668265263 + z.astype('int64').astype('uint32') * 1442695041
        value = (value ^ (value >> 13)) * 1274126177
        return (value ^ (value >> 16)).astype(float) / 4294967295


def noise(x, y, z):
    ix, iy, iz = np.floor(x), np.floor(y), np.floor(z)
    fx, fy, fz = x - ix, y - iy, z - iz
    fx, fy, fz = (u*u*(3-2*u) for u in (fx, fy, fz))
    result = np.zeros_like(x)
    for dx in range(2):
        for dy in range(2):
            for dz in range(2):
                weights = (fx if dx else 1-fx) * (fy if dy else 1-fy) * (fz if dz else 1-fz)
                result += weights * hash3(ix+dx, iy+dy, iz+dz)
    return result


def fbm(x, y, z, frequency, octaves=5):
    result = np.zeros_like(x)
    amplitude = 0.53
    for i in range(octaves):
        result += amplitude * noise(x*frequency+7*i, y*frequency-9*i, z*frequency+2*i)
        frequency *= 2.04
        amplitude *= 0.5
    return result


def mix(a, b, t):
    t = np.clip(t, 0, 1)[..., None]
    return np.asarray(a) * (1-t) + np.asarray(b) * t


def craters(seed, count):
    rng = np.random.default_rng(seed)
    relief = np.zeros_like(nx)
    ejecta = np.zeros_like(nx)
    for i in range(count):
        phi, u = rng.uniform(-math.pi, math.pi), rng.uniform(-1, 1)
        v = np.sqrt(1-u*u)
        cx, cy, cz = v*np.sin(phi), u, v*np.cos(phi)
        if cz < -0.22:
            continue
        radius = rng.uniform(0.028, 0.12) if i > 7 else rng.uniform(0.12, 0.23)
        r = np.sqrt(np.maximum(0, 2-2*(cx*nx+cy*ny+cz*nz))) / radius
        bowl = np.maximum(0, 1-r*r)
        lip = np.exp(-((r-0.94)/0.13)**2)
        relief += radius * (-0.7*bowl + 0.38*lip)
        ejecta += 0.12 * lip - 0.07 * bowl
    return relief, ejecta


def with_light(albedo, relief, strength, bounce=(9, 13, 19), specular=0):
    gy, gx = np.gradient(relief)
    bumps = np.clip((gx+gy)*strength, -0.46, 0.46)
    lambert = np.maximum(diffuse, 0)
    rounded = np.minimum(1.14, 0.82*lambert + 0.29*np.sqrt(lambert))
    scattered = np.clip(rounded + bumps * np.sqrt(lambert), 0, 1.16)
    rim = (1-nz)**4 * (0.16 + 0.36*lambert)
    color = albedo*(0.092 + 0.88*scattered[..., None]) + np.array(bounce)*(1-lambert[..., None])
    half = np.maximum(0, -0.360*nx+0.326*ny+0.874*nz)
    return color + np.array([85, 131, 164]) * rim[..., None] + specular * (half**32)[..., None]


def lunar_surface(path):
    image = bpy.data.images.load(str(path.resolve()), check_existing=False)
    width, height = image.size
    data = np.empty(width*height*4, dtype=np.float32)
    image.pixels.foreach_get(data)
    data = data.reshape((height, width, 4))[:, :, :3]
    # The SVS map places zero longitude midway across the equirectangular image.
    px = ((lon/(2*np.pi) + 0.52)*width).astype(int) % width
    py = np.clip(((lat/np.pi + 0.5)*height).astype(int), 0, height-1)
    return data[py, px]


coarse = fbm(nx, ny, nz, 2.9)
fine = fbm(nx+9, ny, nz, 36, 3)
rough = fbm(nx, ny+4, nz+2, 10)


def moon(source, height_map):
    surface = lunar_surface(source)
    y = surface @ np.array([0.2126, 0.7152, 0.0722])
    relief = lunar_surface(height_map)[:, :, 0]
    mineral = np.clip((y-0.31)/0.43, 0.0, 1.0)
    color = mix([88, 88, 86], [234, 224, 205], mineral)
    return with_light(color, relief, 2.8)


def ice():
    glass = fbm(nx-1, ny+5, nz, 2.4)
    warp = fbm(nx, ny, nz+5, 6, 3) - 0.5
    distort = fbm(nx+8, ny+6, nz, 4.4) - 0.5
    x, y, z = nx+0.21*warp, ny+0.23*distort, nz+0.15*(rough-0.5)
    rng = np.random.default_rng(89)
    closest, second = np.full_like(nx, 5), np.full_like(nx, 5)
    for v in rng.normal(size=(62,3)):
        v /= np.linalg.norm(v)
        distance = np.sqrt((x-v[0])**2+(y-v[1])**2+(z-v[2])**2)
        second = np.minimum(np.maximum(closest, distance), second)
        closest = np.minimum(distance, closest)
    edge = second-closest
    fissure = np.exp(-(edge/(0.005+0.015*glass))**2) * np.clip((rough-0.24)*2.8, 0.28, 1)
    frost = np.exp(-((edge-0.028)/0.023)**2)
    flow = np.abs(np.sin(2.3*lon+5*lat+12*glass+2*np.sin(8*lon)))
    tide = np.exp(-(flow/0.11)**2)
    shell = np.clip(0.25 + 1.62*(glass-0.32) + 0.42*rough + frost*0.12 - tide*0.22, 0, 1)
    color = mix([45, 97, 109], [229, 238, 218], shell)
    color = mix(color, [42, 79, 82], 0.65*fissure + 0.12*tide)
    color += (fine[...,None]-0.43)*25
    return with_light(color, rough*0.12-0.05*fissure, 8, specular=23)


def rock():
    relief, ejecta = craters(32, 117)
    vein = np.abs(np.sin(6*lon + 14*coarse + 7*rough))
    sand = np.clip((coarse-0.34)*1.5 + 0.33*rough + 0.12*ejecta, 0, 1)
    color = mix([105, 54, 41], [236, 178, 125], sand)
    color = mix(color, [232, 200, 159], np.exp(-(vein/0.19)**2)*0.23)
    color += (fine[...,None]-0.45)*42
    return with_light(color, relief+rough*0.23+fine*0.07, 12)


def gas():
    vortex = np.exp(-((nx-0.2)/0.30)**2 - ((ny+0.17)/0.13)**2)
    belt = lat + 0.024*np.sin(8*lon) + 0.064*(rough-0.5) + 0.13*vortex
    bands = np.sin(22*belt+0.9*np.sin(5*belt)) + 0.48*np.sin(52*belt+1.6) + 0.23*np.sin(137*belt+4*rough)
    color = mix([141, 96, 73], [224, 208, 178], 0.48 + bands*0.30)
    color = mix(color, [191, 117, 77], vortex*0.6)
    color += (fine[...,None]-0.45)*14
    return with_light(color, rough*0.015, 2, specular=4)


def sun():
    convection = fbm(nx, ny, nz, 13)
    filigree = np.abs(np.sin(13*lon + 7*lat + 30*rough))
    net = np.exp(-(filigree/0.2)**2)
    hot = (convection-0.31)*1.5 + (fine-0.35)*0.62 + net*0.16
    color = mix([207, 90, 42], [255, 226, 157], hot)
    for sx, sy, size in [(-0.40, 0.24, 0.054), (-0.32, 0.28, 0.018), (0.38,-0.41,0.03)]:
        spot = np.exp(-((nx-sx)/size)**2 - ((ny-sy)/(size*0.6))**2)
        color = mix(color, [124, 67, 43], spot*0.65)
    return color * (0.63+0.34*nz+0.07*diffuse)[...,None]


def png(path, array):
    def chunk(kind, data):
        return struct.pack('!I', len(data)) + kind + data + struct.pack('!I', zlib.crc32(kind+data) & 0xffffffff)
    h, w, _ = array.shape
    ihdr = struct.pack('!IIBBBBB', w, h, 8, 6, 0, 0, 0)
    pixels = b''.join(b'\x00'+r.tobytes() for r in array)
    path.write_bytes(b'\x89PNG\r\n\x1a\n'+chunk(b'IHDR', ihdr)+chunk(b'IDAT', zlib.compress(pixels,9))+chunk(b'IEND',b''))


source, height_map, output = map(Path, sys.argv[sys.argv.index('--')+1:])
cells = []
for material in [moon(source, height_map), ice(), gas(), sun(), rock()]:
    rgb = np.clip(np.rint(material), 0, 255)
    rgb[mask <= 0] = 0
    cells.append(np.dstack([rgb, np.rint(mask*255)]).astype('uint8'))
png(output, np.concatenate(cells, axis=1))
print(f'Baked five {CELL}px materials to {output} ({output.stat().st_size:,} bytes)')
