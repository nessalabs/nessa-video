"""Build the keep's reusable stonework and the glacial cirque. Coordinates are metres."""
from math import cos, exp, pi, sin, sqrt
import struct
from collections import defaultdict
from pathlib import Path
from random import Random

from glb import write_glb

ROOT = Path(__file__).resolve().parent
TAU = 2 * pi


class FacetedMesh:
    """Build solids from polygon faces, with smooth or flat shading on export."""

    def __init__(self):
        self.vertices = []
        self.faces = []

    def facet(self, points):
        first = len(self.vertices)
        self.vertices.extend(points)
        self.faces.append(tuple(range(first, first + len(points))))

    def solid(self, bottom, top):
        self.facet(top[::-1])
        self.facet(bottom)
        for i in range(len(top)):
            j = (i + 1) % len(top)
            self.facet([bottom[i], top[i], top[j], bottom[j]])

    def save(self, name, smooth=False):
        # Compute angle-continuous normals for the landscape. Masonry retains
        # a real edge between neighboring faces. Pack meters into portable GLB.
        triangles = []
        normals = defaultdict(lambda: [0., 0., 0.])
        for face in self.faces:
            first = self.vertices[face[0]]
            for j in range(2, len(face)):
                tri = (first, self.vertices[face[j - 1]], self.vertices[face[j]])
                a = [tri[1][i] - first[i] for i in range(3)]
                b = [tri[2][i] - first[i] for i in range(3)]
                n = (
                    a[1] * b[2] - a[2] * b[1],
                    a[2] * b[0] - a[0] * b[2],
                    a[0] * b[1] - a[1] * b[0],
                )
                for v in tri:
                    for i in range(3):
                        normals[v][i] += n[i]
                triangles.append((tri, n))
        index, vertices, directions, faces = {}, [], [], []
        for triangle, flat in triangles:
            for v in triangle:
                n = normals[v] if smooth else flat
                size = sqrt(sum(k * k for k in n)) or 1
                direction = tuple(round(k / size, 5) for k in n)
                key = (v, direction)
                if key not in index:
                    index[key] = len(vertices)
                    vertices.append(v)
                    directions.append(direction)
                faces.append(index[key])
        blocks = [b''.join(struct.pack('<3f', *v) for v in values)
                  for values in (vertices, directions)]
        blocks.append(struct.pack('<%dI' % len(faces), *faces))
        views, offset = [], 0
        for block in blocks:
            views.append(dict(buffer=0, byteOffset=offset, byteLength=len(block)))
            offset += len(block)
        accessors = [
            dict(bufferView=i, componentType=5126, count=len(vertices), type='VEC3')
            for i in (0, 1)
        ]
        accessors[0].update(min=list(map(min, zip(*vertices))), max=list(map(max, zip(*vertices))))
        accessors.append(dict(bufferView=2, componentType=5125, count=len(faces), type='SCALAR'))
        primitive = dict(attributes={'POSITION': 0, 'NORMAL': 1}, indices=2)
        doc = dict(
            asset={'version': '2.0'},
            scene=0,
            scenes=[dict(nodes=[0])],
            nodes=[dict(mesh=0)],
            meshes=[dict(primitives=[primitive])],
            buffers=[dict(byteLength=offset)],
            bufferViews=views,
            accessors=accessors,
        )
        write_glb(ROOT / (name + ".glb"), doc, blocks)


def tower_stone():
    rng = Random(751)
    stone = [FacetedMesh() for _ in range(3)]
    for row in range(19):
        n = 25 if row < 17 else 29
        z = row * .285
        for j in range(n):
            a = TAU * (j + .48 * (row % 2)) / n
            angles = [a + .009, a + TAU / n - .009]
            radius = 1.68 + .19 * max(0, 1 - row / 7) + .12 * (row > 16) + rng.uniform(-.021, .025)
            ring = [(r * cos(u), r * sin(u)) for r, u in
                    [(radius, angles[0]), (radius, angles[1]), (radius - .18, angles[1]), (radius - .18, angles[0])]]
            block = rng.choices(stone, [6, 2, 2])[0]
            block.solid([(x, z + .012, y) for x, y in ring],
                        [(x, z + .274 + rng.uniform(-.006, .006), y) for x, y in ring])
    for i, s in enumerate(stone):
        s.save('tower-stone-' + str(i))


def mountains():
    # Each ring has an independent ridgeline, saddles, subsidiary rock ribs and snow line.
    for layer, (radius, base, relief) in enumerate([(138, 8, 19), (92, .6, 13), (62, -8, 9)]):
        rng = Random(308 + layer)
        peaks = [(TAU * (i + rng.random() * .74) / 19, rng.uniform(.46, 1.2),
                  rng.uniform(.06, .22)) for i in range(19)]
        rock, snow = FacetedMesh(), FacetedMesh()

        def point(i, j):
            t = (i % 640) * TAU / 640
            slope = j / 9
            summit = max(w * exp(-abs((t - a + pi) % TAU - pi) / width) for a, w, width in peaks)
            ridge = relief * (summit + .09 * sin(23 * t + layer) + .039 * sin(67 * t + layer))
            ribs = sin(t * 34 + 2 * sin(t * 9) + j * .21) + .34 * sin(t * 71 - j * .33)
            d = radius - slope * (14 + relief * .68) + (2.7 * ribs + 1.3 *
                                                        sin(14 * t)) * (.20 + .8 * sin(slope * pi))
            h = base + ridge * (1 - slope) - (base + 17) * slope + 1.35 * ribs * \
                sin(slope * pi) + .21 * sin(t * 163 + 2 * j) + .13 * sin(317 * t - j)
            return (d * cos(t), h, d * sin(t))
        for i in range(640):
            for j in range(9):
                a, b, c, d = point(i, j), point(i + 1, j), point(i + 1, j + 1), point(i, j + 1)
                for tri in ((a, b, c), (a, c, d)):
                    h = sum(p[1] for p in tri) / 3
                    cap = layer < 2 and h > base + relief * (.53 + .12 * sin(i * .19)) and j < 4
                    (snow if cap else rock).facet(tri[::-1])
        rock.save('range-' + str(layer), smooth=True)
        if snow.faces:
            snow.save('snow-' + str(layer), smooth=True)


def crag():
    rng = Random(472)
    cliff = FacetedMesh()
    rings = []
    for row, (height, r) in enumerate(
            [(-16, 14), (-10, 12), (-5.8, 10.8), (-3.6, 9.8), (-1.72, 9.2)]):
        ring = []
        for i in range(56):
            a = i * TAU / 56
            radius = r + .6 * sin(7 * a) + .35 * sin(13 * a) + rng.uniform(-.35, .35)
            ring.append((radius * cos(a), height + rng.uniform(-.32, .32), radius * .69 * sin(a)))
        rings.append(ring)
    for low, high in zip(rings, rings[1:]):
        for i in range(len(low)):
            j = (i + 1) % len(low)
            cliff.facet([low[i], high[i], high[j]])
            cliff.facet([low[i], high[j], low[j]])
    previous = rings[-1]
    for r in (.85, .72, .59, .46, .33, .20, .07, .001):
        current = [(x * r, -1.48 + .14 * r * sin(i * .72 + r * 12) + .06 * r *
                    cos(i * 1.42), z * r) for i, (x, y, z) in enumerate(rings[-1])]
        for i in range(56):
            j = (i + 1) % 56
            cliff.facet([previous[i], current[i], previous[j]])
            cliff.facet([previous[j], current[i], current[j]])
        previous = current
    cliff.save('promontory', smooth=True)


def ground_height(r, a):
    return -7 + .055 * (r - 30) + 1.4 * sin(a * 6) + .65 * \
        sin(a * 19 + r * .32) + .26 * cos(32 * a - r * .57)


def valley_floor():
    valley = FacetedMesh()

    def point(i, r):
        a = (i % 170) * TAU / 170
        return (r * cos(a), ground_height(r, a), r * sin(a))
    for i in range(170):
        for r in range(1, 81, 2):
            a, b, c, d = point(i, r), point(i + 1, r), point(i + 1, r + 2), point(i, r + 2)
            valley.facet([a, b, c])
            valley.facet([a, c, d])
    valley.save('valley-floor', smooth=True)


def forest():
    # Decreasing branch length and asymmetric boughs break the conifer silhouettes.
    rng = Random(812)
    grove, needles, light_needles = FacetedMesh(), FacetedMesh(), FacetedMesh()
    for i in range(840):
        a = rng.uniform(0, TAU)
        r = rng.uniform(23, 53)
        x, z = r * cos(a), r * sin(a)
        h = rng.uniform(1.8, 4.25)
        base = ground_height(r, a) - .23
        lower = [(x + .09 * cos(k * TAU / 5), base, z + .09 * sin(k * TAU / 5)) for k in range(5)]
        crown = [(x + .014 * cos(k * TAU / 5), base + h * .95, z + .014 * sin(k * TAU / 5))
                 for k in range(5)]
        grove.solid(lower, crown)
        for level in range(10):
            f = (level + 1) / 11
            y = base + h * (.10 + .9 * f)
            angle = rng.random() * TAU
            for k in range(7):
                yaw = angle + TAU * (k + rng.uniform(-.12, .12)) / 7
                width = h * (.20 * (1 - f) + .024) * rng.uniform(.8, 1.17)
                dx, dz = cos(yaw), sin(yaw)
                tip = (x + width * dx, y - h * .10, z + width * dz)
                mid = (x + .48 * width * dx, y + .013 * h, z + .48 * width * dz)
                fan = .43 * width
                left = (mid[0] - fan * dz, y - .08 * h, mid[2] + fan * dx)
                right = (mid[0] + fan * dz, y - .074 * h, mid[2] - fan * dx)
                branch = needles if rng.random() > .25 else light_needles
                branch.facet([(x, y + .07 * h, z), left, mid])
                branch.facet([left, tip, mid])
                branch.facet([mid, tip, right])
                branch.facet([mid, right, (x, y + .07 * h, z)])
    grove.save('firs')
    needles.save('pine-boughs', smooth=True)
    light_needles.save('pine-tips', smooth=True)


def shingles():
    stone = [FacetedMesh() for i in range(3)]
    profile = [(5.48, 1.97), (5.69, 1.60), (6.31, 1.20), (7.89, .59), (9.11, .15), (9.32, .04)]

    def radius(y):
        for (a, u), (b, v) in zip(profile, profile[1:]):
            if y <= b:
                return u + (v - u) * (y - a) / (b - a)
        return .04
    rng = Random(61)
    for j in range(18):
        y = 5.51 + j * .207
        r = radius(y)
        tiles = max(5, round(TAU * r / .293))
        for k in range(tiles):
            start = (k + (j % 2) * .5) * TAU / tiles
            end = start + TAU / tiles - .004
            height = .215
            top = radius(y + height) + .014
            bottom = r + .041 + rng.uniform(.004, .021)

            def at(angle, y, r):
                return r * cos(angle), y, r * sin(angle)
            shingle = rng.choices(stone, [7, 2, 1])[0]
            shingle.facet([at(start, y + .015, bottom), at(start, y + height, top), at(end, y + height,
                          top), at(end, y + .009, bottom), at((start + end) / 2, y - .014, bottom + .003)])
    for i, tiles in enumerate(stone):
        tiles.save('shingles-' + str(i))


if __name__ == '__main__':
    tower_stone()
    mountains()
    crag()
    forest()
    valley_floor()
    shingles()
