package movement

import "slices"

// Bone identifies a joint and its parent in the standard humanoid hierarchy.
// Rest is the joint center in model-space metres with Y up, Z forward and X
// pointing toward the model's left. Hips have no parent.
type Bone struct {
	Name, Parent string
	Rest         [3]float64
}

var bones = humanoidBones()

var extendedBones = append(HumanBones(), FaceBones()...)

// IsFaceBone distinguishes optional controls from the base eyes and jaw.
func IsFaceBone(role string) bool {
	b, ok := HumanBone(role)
	return ok && b.Parent == "head" && role != "jaw" && role != "leftEye" && role != "rightEye"
}

var bonesByName = func() map[string]Bone {
	index := make(map[string]Bone, len(extendedBones))
	for _, bone := range extendedBones {
		index[bone.Name] = bone
	}
	return index
}()

// HumanBones returns the humanoid bone definitions in parent-first order.
// The rest positions describe Reel's default, with the arms at its sides.
func HumanBones() []Bone {
	return slices.Clone(bones)
}

// RigBones keeps the base rig small unless face controls were bound.
func RigBones(face bool) []Bone {
	if face {
		return slices.Clone(extendedBones)
	}
	return HumanBones()
}

// HumanBone finds a canonical bone by its exact case-sensitive name.
func HumanBone(name string) (Bone, bool) {
	bone, ok := bonesByName[name]
	return bone, ok
}

// Use the full VRM 1.0 humanoid hierarchy, including optional joints.
// https://github.com/vrm-c/vrm-specification/blob/master/specification/VRMC_vrm-1.0/humanoid.md
func humanoidBones() []Bone {
	bones := []Bone{
		{"hips", "", [3]float64{0, .96, 0}},
		{"spine", "hips", [3]float64{0, 1.055, 0}},
		{"chest", "spine", [3]float64{0, 1.22, 0}},
		{"upperChest", "chest", [3]float64{0, 1.36, 0}},
		{"neck", "upperChest", [3]float64{0, 1.51, 0}},
		{"head", "neck", [3]float64{0, 1.58, .012}},
		{"jaw", "head", [3]float64{0, 1.65, .012}},
	}
	for _, side := range []struct {
		name string
		sign float64
	}{{"left", 1}, {"right", -1}} {
		add := func(suffix, parent string, x, y, z float64) {
			bones = append(bones, Bone{side.name + suffix, parent, [3]float64{side.sign * x, y, z}})
		}
		add("Eye", "head", .034, 1.7006, .094)
		add("UpperLeg", "hips", .102, .96, 0)
		add("LowerLeg", side.name+"UpperLeg", .102, .525, 0)
		add("Foot", side.name+"LowerLeg", .102, .09, 0)
		add("Toes", side.name+"Foot", .102, .032, .115)
		add("Shoulder", "upperChest", .075, 1.453, 0)
		add("UpperArm", side.name+"Shoulder", .225, 1.453, 0)
		add("LowerArm", side.name+"UpperArm", .225, 1.133, 0)
		add("Hand", side.name+"LowerArm", .225, .853, 0)

		// In the arms-down pose the palms face the thighs. The thumb sits
		// in front of the fingers and turns toward the palm when gripping.
		add("ThumbMetacarpal", side.name+"Hand", .218, .827, .019)
		add("ThumbProximal", side.name+"ThumbMetacarpal", .209, .798, .035)
		add("ThumbDistal", side.name+"ThumbProximal", .204, .777, .043)
		for _, finger := range []struct {
			name    string
			y, z    float64
			lengths [2]float64
		}{
			{"Index", .777, .029, [2]float64{.038, .021}},
			{"Middle", .772, .009, [2]float64{.043, .024}},
			{"Ring", .775, -.011, [2]float64{.040, .023}},
			{"Little", .782, -.028, [2]float64{.031, .018}},
		} {
			add(finger.name+"Proximal", side.name+"Hand", .224, finger.y, finger.z)
			add(finger.name+"Intermediate", side.name+finger.name+"Proximal", .222, finger.y-finger.lengths[0], finger.z)
			add(finger.name+"Distal", side.name+finger.name+"Intermediate", .219, finger.y-finger.lengths[0]-finger.lengths[1], finger.z)
		}
	}
	return bones
}
