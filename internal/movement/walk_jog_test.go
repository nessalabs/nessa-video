package movement

import (
	"math"
	"testing"
)

func gaitSoleHeight(foot Key, edge float64) float64 {
	offset := rotatedOffset(foot, [3]float64{0, -.09, edge})
	return .09 + offset[1] + foot.Y
}

func TestWalkRocksFromHeelToToe(t *testing.T) {
	p := Defaults("walk")
	leading := walkJogFoot("walk", 2.51, 1, p)
	trailing := walkJogFoot("walk", 2.51, 0, p)
	if leading.Pitch >= -4 || trailing.Pitch <= 10 {
		t.Fatalf("double support should start with the trailing toe and leading heel, got %.1f and %.1f degrees", trailing.Pitch, leading.Pitch)
	}
	if math.Abs(gaitSoleHeight(leading, -.071)) > 1e-9 ||
		math.Abs(gaitSoleHeight(trailing, .196)) > 1e-9 {
		t.Fatal("double support lost ground contact")
	}
	var spans [2]float64
	for i, step := range []float64{2.36, 2.56} {
		foot := walkJogFoot("walk", step, 0, p)
		tip := rotatedOffset(foot, [3]float64{0, -.09, .196})
		spans[i] = foot.Z + tip[2]
	}
	if math.Abs(spans[0]-spans[1]) > 1e-9 {
		t.Fatal("planted toe slid")
	}
	if walkJogHips("walk", 2, 0, p) <= walkJogHips("walk", 2.5, 1, p) {
		t.Fatal("walk should rise over the stance leg")
	}
}

func TestJogPassesThroughFlight(t *testing.T) {
	p := Defaults("jog")
	trailing := walkJogFoot("jog", 2.5, 0, p)
	leading := walkJogFoot("jog", 2.5, 1, p)
	for _, foot := range []Key{trailing, leading} {
		if min(gaitSoleHeight(foot, -.071), gaitSoleHeight(foot, .196)) <= 0 {
			t.Fatal("shoe did not clear the floor during flight")
		}
	}
	if walkJogHips("jog", 2, 0, p) >= walkJogHips("jog", 2.5, 1, p) {
		t.Fatal("jog should rise from mid-stance into flight")
	}
}

func TestWalkJogStepLimits(t *testing.T) {
	rest := map[string][3]float64{}
	for _, b := range HumanBones() {
		rest[b.Name] = b.Rest
	}
	for _, name := range []string{"walk", "jog"} {
		p := Defaults(name)
		for _, stepCount := range []float64{2, 3, 64} {
			p["steps"] = stepCount
			tr, err := HumanTracks(name, p, rest)
			if err != nil {
				t.Fatal(name, stepCount, err)
			}
			for _, role := range []string{"leftFoot", "rightFoot"} {
				keys := tr[role]
				first, last := keys[0], keys[len(keys)-1]
				if first != (Key{}) || last.Y != 0 || last.Pitch != 0 || math.Abs(last.Z-stepCount*p["stride"]) > 1e-8 {
					t.Fatalf("%s %g %s did not start and finish square, got %+v %+v", name, stepCount, role, first, last)
				}
			}
		}
	}
}
