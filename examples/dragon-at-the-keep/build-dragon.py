"""Build the dragon and its articulated right wing in metres. Python 3 standard library."""
import math
import struct
from collections import defaultdict
from pathlib import Path
from random import Random

from glb import write_glb

ROOT = Path(__file__).resolve().parent
TAU = math.tau
PALETTE = {
    'hide': '346659', 'spine': '25483F', 'jade': '54826B', 'sage': '69917A',
    'scute': '8E805B', 'ventral': 'A19169', 'ochre': '9B7146', 'ivory': 'DDD2A9',
    'root': '68583D', 'horn': 'B8A478', 'charcoal': '20252A', 'gum': '763D43',
    'tongue': 'A95157', 'iris': 'F2AA35', 'ember': 'CB620E', 'glint': 'FFF1CC',
    'scaleDeep': '3B6354', 'scaleMid': '4A6C5B', 'scaleLichen': '536F5F', 'scaleWarm': '63765D',
    'jawLight': '968864', 'jawMid': '8E805D', 'jawDark': '807657',
    'hornOchre': 'A99875', 'hornGold': 'C5B690',
    'freckle': '415E4B', 'olive': '687A58', 'patina': '577969', 'moss': '637C65',
    'lid': '627C62', 'irisDark': '916425', 'irisPale': 'DFC275',
    'membrane': '814F4A', 'membraneLight': '8D5951', 'vein': '654740',
}


def add(a, b):
    return tuple(x + y for x, y in zip(a, b))


def sub(a, b):
    return tuple(x - y for x, y in zip(a, b))


def mul(vector, scale):
    return tuple(component * scale for component in vector)


def dot(a, b):
    return sum(x * y for x, y in zip(a, b))


def cross(a, b):
    ax, ay, az = a
    bx, by, bz = b
    return (ay * bz - az * by, az * bx - ax * bz, ax * by - ay * bx)


def unit(vector):
    length = math.sqrt(dot(vector, vector))
    return mul(vector, 1 / (length or 1))


def mix(start, end, fraction):
    return add(mul(start, 1 - fraction), mul(end, fraction))


def translate(point, *offsets):
    for direction, distance in offsets:
        point = add(point, mul(direction, distance))
    return point


class Model:
    def __init__(self):
        self.groups = defaultdict(lambda: ([], []))

    def geometry(self, material, vertices, faces):
        pos, tri = self.groups[material]
        start = len(pos)
        pos.extend(vertices)
        tri.extend(tuple(i + start for i in f) for f in faces)

    def save(self, name):
        content = bytearray()
        views = []
        accessors = []
        materials = []
        primitives = []

        def append_accessor(rows, fmt, shape, target, bounds=False):
            off = len(content)
            for row in rows:
                content.extend(struct.pack('<' + fmt, *row))
            views.append(dict(
                buffer=0, byteOffset=off, byteLength=len(content) - off, target=target,
            ))
            while len(content) % 4:
                content.append(0)
            component_type = 5126 if fmt.endswith('f') else 5125
            accessor = dict(
                bufferView=len(views) - 1, componentType=component_type, count=len(rows), type=shape,
            )
            if bounds:
                accessor.update(min=list(map(min, zip(*rows))), max=list(map(max, zip(*rows))))
            accessors.append(accessor)
            return len(accessors) - 1

        total = 0
        for name_mat, (vertices, faces) in self.groups.items():
            normals = [(0, 0, 0)] * len(vertices)
            for a, b, c in faces:
                n = cross(sub(vertices[b], vertices[a]), sub(vertices[c], vertices[a]))
                for i in (a, b, c):
                    normals[i] = add(normals[i], n)
            normals = [unit(n) if dot(n, n) > 1e-18 else (0, 1, 0) for n in normals]
            position_index = append_accessor(vertices, '3f', 'VEC3', 34962, True)
            normal_index = append_accessor(normals, '3f', 'VEC3', 34962)
            index_accessor = append_accessor([(i,) for f in faces for i in f], 'I', 'SCALAR', 34963)
            srgb = bytes.fromhex(PALETTE[name_mat])
            rgb = [(v / 255 / 12.92 if v / 255 <= .04045 else ((v / 255 + .055) / 1.055)**2.4)
                   for v in srgb]
            materials.append(dict(
                name=name_mat,
                doubleSided=True,
                pbrMetallicRoughness=dict(baseColorFactor=[*rgb, 1], metallicFactor=0, roughnessFactor=.66),
            ))
            primitives.append(dict(
                attributes={'POSITION': position_index, 'NORMAL': normal_index},
                indices=index_accessor,
                material=len(materials) - 1,
            ))
            total += len(faces)
        model = dict(
            asset={'version': '2.0', 'generator': 'Reel authored dragon'},
            scene=0,
            scenes=[dict(nodes=[0])],
            nodes=[dict(mesh=0)],
            meshes=[dict(name=name, primitives=primitives)],
            materials=materials,
            accessors=accessors,
            bufferViews=views,
            buffers=[dict(byteLength=len(content))],
        )
        length = write_glb(ROOT / (name + ".glb"), model, [content])
        print(name, total, 'triangles,', length, 'bytes')


def sample(points, steps):
    """Catmull–Rom sample of the supplied center and two semi-axes."""
    data = []
    for i in range(len(points) - 1):
        control_points = (
            points[max(i - 1, 0)], points[i], points[i + 1], points[min(i + 2, len(points) - 1)],
        )
        for j in range(steps):
            t = j / steps
            data.append(tuple(
                .5 * ((2 * q) + (-p + r) * t + (2 * p - 5 * q + 4 * r - s) * t * t
                      + (-p + 3 * q - 3 * r + s) * t**3)
                for p, q, r, s in zip(*control_points)
            ))
    return data + [points[-1]]


def ring_mesh(model, rings, mat):
    count = len(rings[0])
    vertices = [v for ring in rings for v in ring]
    faces = []
    for j in range(len(rings) - 1):
        for i in range(count):
            a = j * count + i
            b = j * count + (i + 1) % count
            faces.extend(((a, b, b + count), (a, b + count, a + count)))
    for i in range(1, count - 1):
        k = (len(rings) - 1) * count
        faces.extend(((0, i + 1, i), (k, k + i, k + i + 1)))
    model.geometry(mat, vertices, faces)


def tube(model, points, mat, sides=10, steps=2):
    """Continuous parallel-transport cross sections, optionally anisotropic."""
    rows = sample(points, steps)
    rings = []
    across = (1, 0, 0)
    for i, row in enumerate(rows):
        pos = row[:3]
        direction = unit(sub(rows[min(i + 1, len(rows) - 1)][:3], rows[max(0, i - 1)][:3]))
        if abs(dot(across, direction)) > .97:
            across = (0, 1, 0) if abs(direction[1]) < .85 else (0, 0, 1)
        across = unit(sub(across, mul(direction, dot(across, direction))))
        up = cross(direction, across)
        rings.append([translate(pos, (across, max(.001, row[3]) * math.cos(TAU * j / sides)),
                     (up, max(.001, row[4]) * math.sin(TAU * j / sides))) for j in range(sides)])
    ring_mesh(model, rings, mat)


def ellipsoid(model, pos, radii, mat, axes=((1, 0, 0), (0, 1, 0), (0, 0, 1)), sides=14, rows=8):
    rings = []
    for j in range(rows + 1):
        a = math.pi * ((j + .001) / (rows + .002) - .5)
        radius = math.cos(a)
        ring = []
        for i in range(sides):
            b = TAU * i / sides
            # Rings oriented counterclockwise around local +Z.
            ring.append(translate(
                pos,
                (axes[0], radii[0] * radius * math.cos(b)),
                (axes[1], radii[1] * radius * math.sin(b)),
                (axes[2], radii[2] * math.sin(a)),
            ))
        rings.append(ring)
    ring_mesh(model, rings, mat)


def shield(model, center, across, along, normal, width, length, height, mat):
    """Overlapping keeled scute. The longest corner points rearwards."""
    points = [
        (-0.68, -0.35),
        (0, -0.58),
        (0.68, -0.35),
        (1, 0.03),
        (0.5, 0.38),
        (0, 0.72),
        (-0.5, 0.38),
        (-1, 0.03),
    ]
    ring = [translate(center, (across, x * width), (along, y * length)) for x, y in points]
    # The long axis and across can point either way on mirrored body parts.
    if dot(cross(sub(ring[1], ring[0]), sub(ring[2], ring[0])), normal) < 0:
        ring.reverse()
    top = translate(center, (normal, height))
    model.geometry(mat, ring + [top], [(i, (i + 1) % 8, 8) for i in range(8)])


def axial(model, sections, material, sides=28):
    rows = sample(sections, 4)
    ring_mesh(model, [[(x + rx * math.cos(TAU * i / sides), y + ry * math.sin(TAU * i / sides), z)
              for i in range(sides)] for x, y, z, rx, ry in rows], material)
    return rows


def scales(model, rows, density, tiles, rng, skull=False, jaw=False):
    """Fit every corner to the actual sampled skin before adding the central keel."""
    def section(z):
        low, high = 0, len(rows) - 1
        while low + 1 < high:
            mid = (low + high) // 2
            if rows[mid][2] <= z:
                low = mid
            else:
                high = mid
        a, b = rows[low], rows[high]
        return mix(a, b, max(0, min(1, (z - a[2]) / (b[2] - a[2]))))

    def at(a, z, lift):
        x, y, z, rx, ry = section(z)
        c, s = math.cos(a), math.sin(a)
        normal = unit((c / rx, s / ry, 0))
        return translate((x + rx * c, y + ry * s, z), (normal, lift))
    z = rows[0][2] + .045
    j = 0
    while z < rows[-1][2] - .045:
        x, y, _, rx, ry = section(z)
        dz = density * (.68 + .4 * rx)
        count = max(9, round(tiles * (.55 + rx)))
        if rx < .065:
            z += dz
            continue
        for i in range(count):
            a = TAU * (i + .49 * (j % 2) + rng.uniform(-.11, .11)) / count
            zz = z + rng.uniform(-.11, .11) * dz
            h = math.sin(a)
            # Vary the scute width near the lip and eye, including tiny nuchal scales.
            size = (.88 + .13 * rng.random()) if skull else (.94 + .12 * rng.random())
            half = math.pi / count * size
            relief = (.002 + .006 * rng.random()) if skull else (.006 + .012 * rx)
            if skull:
                mat = rng.choice(
                    ('scaleDeep',
                     'scaleMid',
                     'scaleMid',
                     'scaleLichen',
                     'scaleLichen'))
                if h > .8:
                    mat = rng.choice(('scaleWarm', 'scaleLichen', 'scaleMid', 'scaleLichen'))
            elif jaw:
                mat = rng.choice(('jawDark', 'jawMid', 'jawLight', 'jawMid'))
            elif h > -.36:
                mat = rng.choice(
                    ('scaleDeep',
                     'scaleMid',
                     'scaleLichen',
                     'scaleMid',
                     'moss',
                     'jade'))
            else:
                mat = rng.choice(('scute', 'olive', 'jawMid', 'jawDark'))
            outline = [
                (-0.82, -0.28),
                (-0.31, -0.54),
                (0.35, -0.53),
                (0.87, -0.27),
                (1, 0.06),
                (0.54, 0.4),
                (0.04, 0.62),
                (-0.73, 0.36),
                (-0.99, 0.04),
            ]
            pts = [at(a + da * half, zz + dl * dz * 1.62, relief * .10 + .0005)
                   for da, dl in outline]
            pts.append(at(a, zz + .02 * dz, relief + .004))
            n = len(outline)
            model.geometry(mat, pts, [(i, (i + 1) % n, n) for i in range(n)])
        j += 1
        z += dz


def raised_horn(model, r, mid, tip, radius):
    """Continuous taper and corrugations in keratin grow from base toward tip."""
    rings = []
    across = (1, 0, 0)
    segments = 44
    for j in range(segments + 1):
        t = j / segments
        p = mix(mix(r, mid, t), mix(mid, tip, t), t)
        tangent = unit(mix(sub(mid, r), sub(tip, mid), t))
        across = unit(sub(across, mul(tangent, dot(across, tangent))))
        up = cross(tangent, across)
        taper = (1 - t)**.76
        rib = (.085 * math.cos(TAU * t * 11) * max(0, 1 - t * 1.45))
        rad = radius * max(.013, taper) * (1 + rib)
        ring = []
        for i in range(12):
            a = TAU * i / 12
            fluted = 1 + .038 * math.cos(5 * a + t * 2)
            ring.append(translate(p, (across, rad * math.cos(a) * fluted),
                        (up, rad * .84 * math.sin(a) * fluted)))
        rings.append(ring)
    # Duplicate boundary rings only where the horn changes material.
    for a, b, mat in ((0, 3, 'root'), (3, 7, 'scute'), (7, 12, 'hornOchre'),
                      (12, 21, 'horn'), (21, 29, 'hornGold'), (29, 44, 'ivory')):
        ring_mesh(model, rings[a:b + 1], mat)


def dragon_body():
    rng = Random(111)
    model = Model()
    # Tail and neck are continuous with the torso, so the silhouette stays muscular.
    body = [
        (-0.12, 0.28, -5.1, 0.012, 0.012),
        (-0.52, 0.45, -4.55, 0.08, 0.088),
        (-0.63, 0.36, -3.75, 0.145, 0.15),
        (-0.4, 0.12, -2.95, 0.21, 0.23),
        (-0.09, -0.01, -2.1, 0.34, 0.34),
        (0, -0.015, -1.45, 0.56, 0.53),
        (0, 0, -0.7, 0.77, 0.69),
        (0, 0.11, 0.1, 0.7, 0.73),
        (0, 0.43, 0.71, 0.48, 0.58),
        (0, 0.8, 1.06, 0.31, 0.42),
        (0, 1.21, 1.45, 0.277, 0.36),
        (0, 1.42, 1.88, 0.31, 0.33),
        (0, 1.44, 2.12, 0.3, 0.26),
    ]
    rows = axial(model, body, 'hide')
    scales(model, rows, .135, 23, rng)
    for j, (cx, cy, z, rx, ry) in enumerate(rows[1:-1], 1):
        if rx < .07:
            continue
        if j % 2 == 0:
            size = .055 + .30 * rx
            tube(model, [
                (cx, cy + ry * 0.94, z, size * 0.49, size * 0.41),
                (cx, cy + ry + size * 0.45, z - 0.055, size * 0.35, size * 0.37),
                (cx + 0.012, cy + ry + size * 1.5, z - size * 0.82, 0.003, 0.002),
            ], 'scute', 8, 2)

    # Broad cheek plates, bony nasal bridge and a distinct mobile lower jaw.
    headrows = axial(model, [
        (0, 1.48, 1.76, 0.18, 0.22),
        (0, 1.55, 1.94, 0.36, 0.34),
        (0, 1.61, 2.16, 0.44, 0.35),
        (0, 1.6, 2.39, 0.4, 0.3),
        (0, 1.57, 2.57, 0.3, 0.18),
        (0, 1.56, 2.83, 0.225, 0.125),
        (0, 1.57, 3.05, 0.252, 0.13),
        (0, 1.55, 3.2, 0.17, 0.095),
        (0, 1.54, 3.23, 0.01, 0.018),
    ], 'hide', 32)
    scales(model, headrows, .040, 43, rng, skull=True)
    jawrows = axial(model, [
        (0, 1.35, 2.02, 0.23, 0.18),
        (0, 1.3, 2.35, 0.344, 0.15),
        (0, 1.295, 2.59, 0.285, 0.105),
        (0, 1.25, 2.86, 0.2, 0.075),
        (0, 1.235, 3.07, 0.2, 0.075),
        (0, 1.255, 3.18, 0.06, 0.045),
    ], 'ventral', 24)
    scales(model, jawrows, .065, 25, rng, jaw=True)
    ellipsoid(model, (0, 1.41, 2.48), (.28, .14, .49), 'gum')
    tube(model, [
        (0, 1.36, 2.42, 0.17, 0.045),
        (0, 1.34, 2.68, 0.175, 0.043),
        (0, 1.32, 2.94, 0.115, 0.038),
        (0, 1.31, 3.12, 0.02, 0.013),
    ], 'tongue', 14)
    for k in (-1, 1):
        # Upper lip and cheek have a curved silhouette past the row of teeth.
        tube(model, [
            (k * 0.36, 1.48, 2.2, 0.045, 0.067),
            (k * 0.34, 1.46, 2.43, 0.042, 0.058),
            (k * 0.245, 1.47, 2.68, 0.032, 0.039),
            (k * 0.21, 1.48, 2.93, 0.019, 0.03),
            (k * 0.159, 1.48, 3.14, 0.016, 0.024),
        ], 'scaleMid', 10)
        for j in range(10):
            t = j / 9
            z = 2.48 + t * .60
            x = k * (.268 - .111 * t)
            lng = .072 + (.115 if j in (2, 7) else .032 * (1 - t))
            tube(model, [
                (x, 1.474, z, 0.021, 0.022),
                (x * 0.98, 1.45, z, 0.019, 0.019),
                (x * 0.94, 1.474 - lng, z - 0.027, 0.001, 0.001),
            ], 'ivory', 7, 2)
            if j % 2 == 0:
                tube(model, [(x * .94, 1.32, z + .026, .012, .015),
                     (x * .96, 1.367, z + .014, .001, .001)], 'ivory', 6, 1)
        # Glint and slit are set on the eye's outward-facing convex surface.
        outward = unit((k * .91, .12, .39))
        horizontal = unit((outward[2], 0, -outward[0]))
        vertical = unit(cross(outward, horizontal))
        axes = (horizontal, vertical, outward)
        eye = (k * .375, 1.702, 2.404)
        for offset, radii, mat in [
            (0.003, (0.135, 0.078, 0.035), 'freckle'),
            (0.018, (0.111, 0.066, 0.034), 'root'),
            (0.041, (0.085, 0.057, 0.029), 'irisDark'),
            (0.054, (0.065, 0.05, 0.025), 'iris'),
        ]:
            ellipsoid(model, add(eye, mul(outward, offset)), radii, mat, axes, 24, 12)
        # Pigment streaks vary in width and length around the narrow slit.
        for f in range(38):
            a = TAU * f / 38 + rng.uniform(-.035, .035)
            b = a + rng.uniform(-.12, .12)
            start = rng.uniform(.33, .58)
            end = rng.uniform(.76, .96)

            def fiber(u, v):
                height = .054 + .025 * math.sqrt(max(0, 1 - u * u - v * v)) + .0013
                return translate(eye, (outward, height), (horizontal, .065 * u), (vertical, .05 * v))

            pp = fiber(math.cos(a) * start, math.sin(a) * start)
            qq = fiber(math.cos(b) * end, math.sin(b) * end)
            pigment = 'irisDark' if f % 3 else 'irisPale'
            tube(model, [(*pp, .0015, .0012), (*qq, .0006, .0007)], pigment, 4, 1)
        ellipsoid(model, translate(eye, (outward, .078)),
                  (.0105, .041, .0035), 'charcoal', axes, 14, 8)
        ellipsoid(model, translate(eye, (outward, .082), (horizontal, -.018),
                  (vertical, .014)), (.006, .005, .002), 'glint', axes, 8, 5)
        for upper in (True, False):
            nodes = []
            for j in range(11):
                t = j / 10
                arc = math.sin(math.pi * t)
                xx = (t - .5) * .238
                yy = (.044 if upper else -.040) * arc + .012 * (t - .5)
                center = translate(eye, (horizontal, xx), (vertical, yy),
                                   (outward, .014 + .048 * arc))
                radius = (.009 + (.015 if upper else .009) * arc)
                nodes.append((*center, radius, radius * .78))
            tube(model, nodes, 'lid' if upper else 'olive', 7, 2)
        # Taper brow into the cheek, with scale plates along the ridged arch.
        tube(model, [
            (k * 0.25, 1.735, 2.612, 0.012, 0.018),
            (k * 0.329, 1.76, 2.522, 0.036, 0.042),
            (k * 0.406, 1.776, 2.41, 0.049, 0.044),
            (k * 0.395, 1.792, 2.24, 0.057, 0.055),
            (k * 0.311, 1.77, 2.03, 0.028, 0.037),
        ], 'patina', 12)
        for j in range(6):
            a = j / 5
            center = (k * (.342 + .069 * math.sin(math.pi * a)),
                      1.792 + .016 * math.sin(math.pi * a), 2.51 - a * .31)
            shield(model, center, unit((k * .8, .45, 0)), (0, 0, -1),
                   unit((k * .5, .866, 0)), .034, .072, .011, 'moss' if j % 2 else 'jade')
        nose = (k * .193, 1.64, 3.045)
        ellipsoid(model, nose, (.080, .050, .037), 'scute', axes)
        ellipsoid(model, add(nose, mul(outward, .030)), (.053, .024, .016), 'charcoal', axes)
        # Swept horns taper through ridged bases into an unbroken distal hook.
        for h, (root, dest) in enumerate([
            ((0.28, 1.83, 2.12), (0.68, 2.29, 1.13)),
            ((0.34, 1.64, 2.07), (0.79, 1.82, 1.44)),
            ((0.32, 1.45, 2.05), (0.67, 1.41, 1.55)),
            ((0.25, 1.36, 2.18), (0.52, 1.19, 1.8)),
        ]):
            r = (k * root[0], root[1], root[2])
            tip = (k * dest[0], dest[1], dest[2])
            if k < 0 and h == 1:
                tip = add(tip, (.042, -.043, .10))
            mid = add(mix(r, tip, .50), (k * .13, .20 if h == 0 else .09, .074))
            rad = .118 if h == 0 else .075 if h == 1 else .063
            raised_horn(model, r, mid, tip, rad)
        for j in range(5):
            zz = 2.00 + j * .085
            yy = 1.56 + .034 * math.sin(j)
            shield(model, (k * (.395 + .034 * math.sin(j * .65)), yy, zz), (0, 1, 0),
                   (0, 0, -1), (k, 0, 0), .056, .15, .025, 'sage' if j % 2 else 'jade')
    return model


def leg(fore):
    """A right limb in its own shoulder or hip frame, for posing in Reel."""
    model = Model()
    elbow = (.28 if fore else .29, -.61 if fore else -.51, .15 if fore else .52)
    wrist = (.24 if fore else .29, -.99 if fore else -.89, -.18 if fore else .14)
    palm = (.22 if fore else .27, -1.05 if fore else -.95, .02 if fore else .42)
    hip = (0, 0, 0)
    ellipsoid(model, hip, (.27, .38, .34), 'hide')
    tube(model, [(*hip, .22, .25), (*elbow, .15, .17),
         (*wrist, .078, .10), (*palm, .107, .095)], 'hide', 14, 4)
    ellipsoid(model, palm, (.13, .087, .135), 'scute')
    # Articulated wrists and segmented pads catch the edge light in silhouette.
    for j in range(5):
        point = mix(elbow, wrist, j / 5)
        ellipsoid(model, add(point, (.056, -.010, .050)),
                  (.070, .034, .059), 'scaleLichen', sides=8, rows=4)
    for i in (-1, 0, 1):
        mid = add(palm, (i * .085, -.055, .14))
        root = add(palm, (i * .14, -.10, .22))
        tip = add(root, (i * .027, -.11, -.015))
        tube(model, [(*palm, .052, .048), (*mid, .042, .038), (*root, .028, .03)], 'jade', 8)
        tube(model, [(*root, .037, .04), (*mix(root, tip, .6), .023, .02),
             (*tip, .002, .002)], 'ivory', 8)
    return model


def wing():
    model = Model()
    shoulder = (0, 0, 0)
    elbow = (.79, .30, -.48)
    wrist = (1.78, .63, .40)
    # The first ray forms the leading edge. The last attaches close to the hip.
    tips = [
        (3.94, 0.68, -0.06),
        (3.7, 0.41, -1.22),
        (2.96, 0.2, -1.94),
        (1.91, 0.03, -2.27),
        (0.76, -0.19, -1.72),
        (-0.09, -0.16, -1.1),
    ]
    joints = [(2.78, .81, .37), (2.75, .68, -.44), (2.37, .57, -.71),
              (1.84, .42, -.90), (1.23, .21, -.71), elbow]

    def bone(pos1, pos2, pos3, t):
        return mix(mix(pos1, pos2, t), mix(pos2, pos3, t), t)

    def sail(i, u, v):
        p = bone(wrist, joints[i], tips[i], v)
        q = bone(wrist, joints[i + 1], tips[i + 1], v)
        center = mix(p, q, u)
        arc = math.sin(math.pi * u)
        # Concave trailing edge and catenary-like curvature between the fingers.
        center = mix(center, wrist, .18 * arc * v**3)
        return add(center, (0, arc * (.17 * math.sin(math.pi * v) - .09 * v * v), 0))
    n = 10
    for i in range(len(tips) - 1):
        vertices = [sail(i, a / n, b / n) for b in range(n + 1) for a in range(n + 1)]
        faces = []
        for b in range(n):
            for a in range(n):
                k = b * (n + 1) + a
                if b:
                    faces.append((k, k + 1, k + n + 2))
                faces.append((k, k + n + 2, k + n + 1))
        # Keep the light-facing surface normal in +Y on all fingers.
        checked = []
        for a, b, c in faces:
            if cross(sub(vertices[b], vertices[a]), sub(vertices[c], vertices[a]))[1] < 0:
                b, c = c, b
            checked.append((a, b, c))
        model.geometry('membrane' if i % 2 == 0 else 'membraneLight', vertices, checked)
        for j in range(1, 6):
            u = j / 6
            nodes = []
            for t in (.17, .35, .61, .83, .98):
                pos = sail(i, u + .035 * math.sin(3 * t + j), t)
                pos = add(pos, (0, .0055, 0))
                rr = .0085 * (1 - .69 * t)
                nodes.append((*pos, rr, rr))
            tube(model, nodes, 'vein', 5, 2)
    for i, (joint, tip) in enumerate(zip(joints, tips)):
        rr = .067 - i * .005
        nodes = []
        for v in (0, .24, .48, .72, .90, 1):
            pos = bone(wrist, joint, tip, v)
            radius = rr * (1 - v) + .010
            nodes.append((*pos, radius, radius * .94))
        tube(model, nodes, 'jade' if i == 0 else 'root', 9, 2)
    tube(model, [(*shoulder, .19, .20), (*elbow, .12, .14), (*wrist, .137, .115)], 'hide', 14, 4)
    for i in range(6):
        t = i / 6
        p = mix(elbow, wrist, t)
        ellipsoid(model, add(p, (0, .11, 0)), (.095, .045, .11), 'scute', sides=9, rows=4)
    tube(model, [
        (*wrist, 0.086, 0.076),
        (1.79, 0.71, 0.54, 0.06, 0.058),
        (1.82, 0.79, 0.62, 0.023, 0.02),
        (1.85, 0.8, 0.59, 0.002, 0.002),
    ], 'ivory', 9, 2)
    return model


if __name__ == '__main__':
    dragon_body().save('dragon-body')
    wing().save('dragon-wing')
    leg(True).save('dragon-foreleg')
    leg(False).save('dragon-hindleg')
