"""Translate resolved Reel finishes into Blender Principled BSDF materials."""
import bpy


def linear_rgb(hex_color):
    srgb = [int(hex_color[i:i + 2], 16) / 255 for i in (0, 2, 4)]
    return tuple(v / 12.92 if v <= .04045 else ((v + .055) / 1.055) ** 2.4 for v in srgb) + (1,)


def material(item):
    kind = item["Finish"]
    name = item["MaterialName"] or "Surface"
    mat = bpy.data.materials.new(name)
    mat.use_nodes = True
    tree = mat.node_tree
    shader = tree.nodes.get("Principled BSDF")
    tint = linear_rgb(item["Color"])
    shader.inputs["Base Color"].default_value = tint
    if not kind:
        shader.inputs["Roughness"].default_value = .5
        return mat

    # Frequencies are in Reel metres. X is the object's grain direction in
    # both renderers. Object coordinates keep the pattern fixed during motion.
    coordinates = tree.nodes.new("ShaderNodeTexCoord")
    stretch = tree.nodes.new("ShaderNodeVectorMath")
    stretch.operation = "MULTIPLY"
    tree.links.new(coordinates.outputs["Object"], stretch.inputs[0])
    if kind in ("wood", "stone"):
        if kind == "stone":
            stretch.inputs[1].default_value = (1, 1, 1)
            fine_scale, roughness, bump_strength, bump_distance = 21.6, .84, .14, .001
            coarse_scale, distortion, tone_range = 2.4, .12, (.76, 1.24)
        else:
            stretch.inputs[1].default_value = (.54, 7.4, 7.4)
            fine_scale, roughness, bump_strength, bump_distance = 24.6, .34, .16, .00117
            shader.inputs["Coat Weight"].default_value = .30
            shader.inputs["Coat Roughness"].default_value = .19
            coarse_scale, distortion, tone_range = 6.12, .65, (.43, 1.32)
        grain = tree.nodes.new("ShaderNodeTexNoise")
        grain.inputs["Scale"].default_value = coarse_scale
        grain.inputs["Detail"].default_value = 3.2
        grain.inputs["Distortion"].default_value = distortion
        tree.links.new(stretch.outputs["Vector"], grain.inputs["Vector"])
        tones = tree.nodes.new("ShaderNodeValToRGB")
        for element, position, gain in zip(tones.color_ramp.elements, (.22, .78), tone_range):
            element.position = position
            element.color = tuple(min(1, v * gain) for v in tint[:3]) + (1,)
        tree.links.new(grain.outputs["Fac"], tones.inputs["Fac"])
        tree.links.new(tones.outputs["Color"], shader.inputs["Base Color"])
    elif kind in ("metal", "brushed-metal"):
        stretch.inputs[1].default_value = (.22, 2.1, 2.1)
        fine_scale, roughness, bump_strength, bump_distance = 111, .27, .045, .00017
        shader.inputs["Metallic"].default_value = .90
        # Blender renamed this socket between 4.x and 5.x.
        anisotropic = shader.inputs.get("Anisotropic IOR Level") or shader.inputs["Anisotropic"]
        anisotropic.default_value = .25
    else:
        raise ValueError(f"Unsupported Reel material finish {kind!r}")

    noise = tree.nodes.new("ShaderNodeTexNoise")
    noise.inputs["Scale"].default_value = fine_scale
    noise.inputs["Detail"].default_value = 2
    noise.inputs["Distortion"].default_value = .12
    tree.links.new(stretch.outputs["Vector"], noise.inputs["Vector"])
    spread = tree.nodes.new("ShaderNodeMapRange")
    spread.inputs["To Min"].default_value = roughness - .11
    spread.inputs["To Max"].default_value = roughness + .11
    tree.links.new(noise.outputs["Fac"], spread.inputs["Value"])
    tree.links.new(spread.outputs["Result"], shader.inputs["Roughness"])
    bump = tree.nodes.new("ShaderNodeBump")
    bump.inputs["Strength"].default_value = bump_strength
    bump.inputs["Distance"].default_value = bump_distance
    tree.links.new(noise.outputs["Fac"], bump.inputs["Height"])
    tree.links.new(bump.outputs["Normal"], shader.inputs["Normal"])
    return mat
