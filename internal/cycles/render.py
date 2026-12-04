"""Blender entry point for reel render --renderer cycles."""
import argparse
import json
import math
import sys
from pathlib import Path

import bpy
import numpy as np
from mathutils import Matrix, Vector

sys.path.insert(0, str(Path(__file__).resolve().parent))
from materials import linear_rgb, material

# Right-handed Reel +Y up to Blender +Z up. All lengths stay in metres.
C = np.array(((1., 0., 0.), (0., 0., -1.), (0., 1., 0.)))


def set_device(scene, requested):
    prefs = bpy.context.preferences.addons["cycles"].preferences
    candidates = ("METAL", "OPTIX", "CUDA", "HIP", "ONEAPI") if requested == "AUTO" else (requested,)
    for backend in candidates:
        if backend == "CPU":
            break
        try:
            prefs.compute_device_type = backend
            prefs.refresh_devices()
        except (TypeError, ValueError, RuntimeError):
            continue
        if any(d.type == backend for d in prefs.devices):
            for dev in prefs.devices:
                dev.use = dev.type == backend
            scene.cycles.device = "GPU"
            return backend
    if requested not in ("AUTO", "CPU"):
        raise RuntimeError(f"Cycles device {requested} unavailable. Select --device cpu or auto.")
    scene.cycles.device = "CPU"
    return "CPU"


def light_studio(scene, film):
    scene.world = bpy.data.worlds.new("Studio environment")
    scene.world.use_nodes = True
    world = scene.world.node_tree.nodes.get("Background")
    world.inputs["Color"].default_value = (.34, .41, .48, 1.)
    world.inputs["Strength"].default_value = .25

    first = film["Camera"][0]
    depth = first["FocusDistance"]
    center = Vector(C @ (np.array(first["Eye"]) + depth * np.array(first["Forward"])))
    # Use the first shot's size and light direction for a world-fixed studio.
    # A camera orbit can then reveal genuine moving reflections.
    radius = max(.001, depth * math.tan(math.radians(first["VerticalFOV"]) / 2))
    key = Vector(C @ np.array(film["Light"])).normalized()
    up = Vector((0., 0., 1.))
    side = key.cross(up)
    if side.length < .01:
        side = Vector((1., 0., 0.))
    side.normalize()
    back = up.cross(side).normalized()

    def area(name, direction, power, width, height, tint):
        lamp = bpy.data.lights.new(name, type="AREA")
        lamp.shape = "RECTANGLE"
        lamp.energy = power * radius**2
        lamp.size, lamp.size_y = radius * width, radius * height
        lamp.color = tint
        obj = bpy.data.objects.new(name, lamp)
        scene.collection.objects.link(obj)
        obj.location = center + direction * radius
        obj.rotation_euler = (-direction).to_track_quat("-Z", "Y").to_euler()

    area("Key", key * 3.8, 208, 2., 1.6, (1., .86, .69))
    area("Rim", -back * 2.2 + up * 2.2, 170, .9, 1.8, (.66, .83, 1.))
    area("Strip", -back * .8 + up * 2.4, 92, 2.2, .27, (1., .89, .73))
    area("Fill", -side * 2.3 + back + up * .95, 63, .85, 1.3, (.85, .91, 1.))


def light_daylight(scene, film):
    lighting = film.get("DaylightLighting", {})
    scene.world = bpy.data.worlds.new("Daylight sky")
    scene.world.use_nodes = True
    tree = scene.world.node_tree
    background = tree.nodes.get("Background")
    # World ray elevation gives a pale horizon and a cooler zenith. The
    # transparent film still lets the compositor draw the authored backdrop.
    direction = tree.nodes.new("ShaderNodeTexCoord")
    axes = tree.nodes.new("ShaderNodeSeparateXYZ")
    tree.links.new(direction.outputs["Generated"], axes.inputs[0])
    ramp = tree.nodes.new("ShaderNodeValToRGB")
    sky_color = linear_rgb(lighting["SkyColor"])[:3] if "SkyColor" in lighting else None
    for stop, preset in zip(ramp.color_ramp.elements, ((.85, .89, .94), (.48, .69, 1.))):
        rgb = preset
        if sky_color is not None:
            # Keep the horizon-to-zenith falloff while replacing the sky hue.
            luminance = .2126 * preset[0] + .7152 * preset[1] + .0722 * preset[2]
            rgb = tuple(channel * luminance for channel in sky_color)
        stop.color = rgb + (1.,)
    tree.links.new(axes.outputs["Z"], ramp.inputs[0])
    tree.links.new(ramp.outputs["Color"], background.inputs["Color"])
    background.inputs["Strength"].default_value = .9 * lighting.get("SkyIntensity", 1.)

    lamp = bpy.data.lights.new("Sun", type="SUN")
    lamp.energy = 2.1 * lighting.get("SunIntensity", 1.)
    lamp.angle = math.radians(3.)
    lamp.color = linear_rgb(lighting["SunColor"])[:3] if "SunColor" in lighting else (1., .92, .80)
    obj = bpy.data.objects.new("Sun", lamp)
    scene.collection.objects.link(obj)
    toward_sun = Vector(C @ np.array(film["Light"]))
    obj.rotation_euler = (-toward_sun).to_track_quat("-Z", "Y").to_euler()


def build_mesh(source, scale, name):
    pos = np.array(source["Positions"]) * scale
    normals = np.array(source["Normals"]) / scale
    lengths = np.linalg.norm(normals, axis=1, keepdims=True)
    normals /= np.where(lengths > 0, lengths, 1.)
    faces = np.array(source["Triangles"])
    sides = np.cross(pos[faces[:, 1]] - pos[faces[:, 0]], pos[faces[:, 2]] - pos[faces[:, 0]])
    reversed_faces = np.einsum("ij,ij->i", sides, normals[faces].sum(axis=1)) < 0
    faces[reversed_faces] = faces[reversed_faces, ::-1]
    mesh = bpy.data.meshes.new(name)
    mesh.from_pydata((pos @ C.T).tolist(), [], faces.tolist(), shade_flat=False)
    mesh.normals_split_custom_set_from_vertices((normals @ C.T).tolist())
    mesh.update()
    mesh.materials.append(None)
    return mesh


def object_matrix(pose, mirror):
    matrix = np.eye(4)
    matrix[:3, :3] = C @ (np.array(pose[1:]).T * mirror) @ C.T
    matrix[:3, 3] = C @ pose[0]
    return Matrix(matrix.tolist())


def populate(scene, film, objects=None):
    meshes, materials, moving = {}, {}, []
    for item in film["Objects"] or ():
        poses = item["Poses"]
        # Bake a reflection into the local geometry to keep transformed
        # normals and polygon winding consistent, even on mirrored instances.
        mirror = np.array((-1. if np.linalg.det(poses[0][1:]) < 0 else 1., 1., 1.))
        scale = np.array(item["Scale"]) * mirror
        key = item["Mesh"], tuple(scale)
        if key not in meshes:
            meshes[key] = build_mesh(film["Meshes"][item["Mesh"]], scale, item["Path"])
        obj = bpy.data.objects.new(item["Path"], meshes[key])
        scene.collection.objects.link(obj)
        if objects is not None:
            objects.append(obj)
        key = tuple(item[k] for k in ("MaterialFile", "MaterialName", "Finish", "Color"))
        if key not in materials:
            materials[key] = material(item)
        obj.material_slots[0].link = "OBJECT"
        obj.material_slots[0].material = materials[key]
        obj.matrix_world = object_matrix(poses[0], mirror)
        if len(poses) > 1:
            moving.append((obj, poses, mirror))
    return moving


def linked_area_lights(scene, film, objects):
    emitters = []
    for spec in film.get("AreaLights", ()):
        lamp = bpy.data.lights.new(spec["Name"], type="AREA")
        lamp.shape = "RECTANGLE"
        lamp.energy = spec["Power"]
        lamp.size, lamp.size_y = spec["Width"], spec["Height"]
        lamp.color = linear_rgb(spec["Color"])[:3]
        obj = bpy.data.objects.new(spec["Name"], lamp)
        scene.collection.objects.link(obj)
        obj.location = Vector(C @ np.array(spec["At"]))
        if spec["Only"] is not None:
            receivers = bpy.data.collections.new(spec["Name"] + " receivers")
            for index in spec["Only"]:
                receivers.objects.link(objects[index])
            obj.light_linking.receiver_collection = receivers
        emitters.append((obj, spec["Targets"]))
    return emitters


def render(film, dest, samples, device):
    bpy.ops.wm.read_factory_settings(use_empty=True)
    scene = bpy.context.scene
    scene.render.engine = "CYCLES"
    selected = set_device(scene, device)
    print(f"REEL_DEVICE {selected}", flush=True)
    scene.cycles.samples = samples
    scene.cycles.use_denoising = True
    scene.cycles.max_bounces = 6
    scene.cycles.adaptive_threshold = .027
    scene.cycles.seed = 412
    scene.render.use_persistent_data = True
    scene.view_settings.view_transform = "AgX"
    scene.view_settings.look = "AgX - Medium High Contrast"
    scene.view_settings.exposure = .05
    # Blender clamps the base canvas to four pixels per axis. Its percentage
    # supports Reel's smaller drafts while preserving the exact aspect ratio.
    factor = 2 if min(film["Width"], film["Height"]) < 4 else 1
    scene.render.resolution_x = film["Width"] * factor
    scene.render.resolution_y = film["Height"] * factor
    scene.render.resolution_percentage = 100 // factor
    if (scene.render.resolution_x, scene.render.resolution_y) != (film["Width"] * factor, film["Height"] * factor):
        raise ValueError(f"Cycles cannot render the requested size {film['Width']}x{film['Height']}")
    scene.render.image_settings.file_format = "PNG"
    scene.render.image_settings.color_mode = "RGBA"
    scene.render.image_settings.compression = 12
    scene.render.film_transparent = True
    scene.frame_start = 0
    scene.frame_end = film["FrameCount"] - 1
    if scene.frame_end != film["FrameCount"] - 1:
        raise ValueError(f"Scene exceeds Cycles' frame limit of {scene.frame_end + 1}")
    scene.render.fps = film["FPS"]
    if film.get("Lighting") == "daylight":
        light_daylight(scene, film)
    else:
        light_studio(scene, film)
    objects = []
    moving = populate(scene, film, objects)
    emitters = linked_area_lights(scene, film, objects)
    camera = bpy.data.cameras.new("Reel lens")
    camera.sensor_fit = "VERTICAL"
    camera.clip_start = .05
    camera.clip_end = 1.e9
    camera_obj = bpy.data.objects.new("Reel camera", camera)
    scene.collection.objects.link(camera_obj)
    scene.camera = camera_obj

    def apply_pose(current_scene, *_):
        i = current_scene.frame_current
        if i < 0 or i >= film["FrameCount"]:
            return
        for obj, poses, mirror in moving:
            obj.matrix_world = object_matrix(poses[i], mirror)
        for lamp, targets in emitters:
            target = Vector(C @ np.array(targets[i if len(targets) > 1 else 0]))
            lamp.rotation_euler = (target - lamp.location).to_track_quat("-Z", "Y").to_euler()
        row = film["Camera"][i]
        transform = np.eye(4)
        transform[:3, :3] = C @ np.array([row["Right"], row["Up"], -np.array(row["Forward"])]).T
        transform[:3, 3] = C @ np.array(row["Eye"])
        camera_obj.matrix_world = Matrix(transform.tolist())
        # Blender clamps focal length to 1 mm. Widen the sensor only when
        # necessary to preserve the authored field of view at that minimum.
        span = 2 * math.tan(math.radians(row["VerticalFOV"]) * .5)
        camera.sensor_height = max(24., span)
        camera.lens = camera.sensor_height / span

    def report(current_scene, *_):
        print(f"REEL_FRAME {current_scene.frame_current + 1}", flush=True)

    bpy.app.handlers.frame_change_pre.append(apply_pose)
    bpy.app.handlers.render_write.append(report)
    scene.frame_set(0)
    apply_pose(scene)
    scene.render.filepath = str(dest / "frame_######")
    result = bpy.ops.render.render(animation=True)
    if "FINISHED" not in result:
        raise RuntimeError(f"Cycles animation failed with {result}")


if __name__ == "__main__":
    if bpy.app.version < (4, 2, 0):
        raise RuntimeError("Reel requires Blender 4.2 or newer for Cycles export")
    p = argparse.ArgumentParser()
    p.add_argument("snapshot", type=Path)
    p.add_argument("output", type=Path)
    p.add_argument("samples", type=int)
    p.add_argument("device")
    args = p.parse_args(sys.argv[sys.argv.index("--") + 1:])
    with args.snapshot.open() as source:
        render(json.load(source), args.output.resolve(), args.samples, args.device)
