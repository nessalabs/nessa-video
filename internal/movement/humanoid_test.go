package movement

import (
	"math"
	"strings"
	"testing"
)

func TestHumanBoneHierarchy(t *testing.T) {
	bones := HumanBones()
	if len(bones) != 55 {
		t.Fatalf("expected 55 humanoid joints, got %d", len(bones))
	}
	if bones[0].Name != "hips" || bones[0].Parent != "" {
		t.Fatalf("expected hips as root, got %+v", bones[0])
	}
	seen := make(map[string]Bone, len(bones))
	for i, bone := range bones {
		if _, ok := seen[bone.Name]; ok || bone.Name == "" {
			t.Fatalf("invalid or repeated bone name %q", bone.Name)
		}
		if named, ok := HumanBone(bone.Name); !ok || named != bone {
			t.Fatalf("lookup disagrees for %s", bone.Name)
		}
		if i > 0 {
			parent, ok := seen[bone.Parent]
			if !ok || parent.Rest == bone.Rest {
				t.Fatalf("%s has missing, unordered or coincident parent %s", bone.Name, bone.Parent)
			}
		}
		for _, value := range bone.Rest {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				t.Fatalf("%s has invalid rest position %v", bone.Name, bone.Rest)
			}
		}
		if suffix, left := strings.CutPrefix(bone.Name, "left"); left {
			right, ok := HumanBone("right" + suffix)
			parent := bone.Parent
			if p, bilateral := strings.CutPrefix(bone.Parent, "left"); bilateral {
				parent = "right" + p
			}
			if !ok || right.Rest != ([3]float64{-bone.Rest[0], bone.Rest[1], bone.Rest[2]}) || right.Parent != parent {
				t.Fatalf("%s has no matching mirrored joint", bone.Name)
			}
		}
		seen[bone.Name] = bone
	}
	if _, ok := HumanBone("leftWrist"); ok {
		t.Fatal("unknown joint resolved")
	}
	bones[0] = Bone{}
	if b := HumanBones()[0]; b.Name != "hips" {
		t.Fatal("caller can mutate the shared skeleton")
	}
}

func TestHumanBoneChains(t *testing.T) {
	chains := [][]string{
		{"hips", "spine", "chest", "upperChest", "neck", "head", "jaw"},
		{"hips", "leftUpperLeg", "leftLowerLeg", "leftFoot", "leftToes"},
		{"head", "leftEye"},
		{"upperChest", "leftShoulder", "leftUpperArm", "leftLowerArm", "leftHand"},
		{"leftHand", "leftThumbMetacarpal", "leftThumbProximal", "leftThumbDistal"},
	}
	for _, name := range []string{"Index", "Middle", "Ring", "Little"} {
		chains = append(chains, []string{"leftHand", "left" + name + "Proximal", "left" + name + "Intermediate", "left" + name + "Distal"})
	}
	for _, chain := range chains {
		for i := 1; i < len(chain); i++ {
			if bone, ok := HumanBone(chain[i]); !ok || bone.Parent != chain[i-1] {
				t.Fatalf("%s does not link to %s", chain[i], chain[i-1])
			}
		}
	}
}
