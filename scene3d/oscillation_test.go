package scene3d

import (
	"math"
	"testing"
)

func TestOpposedJointsReturnToRestOnACarriedPart(t *testing.T) {
	base, _ := NewPlacement(Vec{Y: .5}, Vec{}, 1, "")
	makeFoot := func(phase float64) Object {
		cycle, err := base.WithOscillation(Oscillation{Rotate: Vec{Z: 30}, Period: 1, Start: 1, Stop: 3, Phase: phase})
		if err != nil {
			t.Fatal(err)
		}
		shoe := NewObject(Primitive("box"))
		shoe.At.Y = -.5
		shoe, err = cycle.Apply(shoe)
		if err != nil {
			t.Fatal(err)
		}
		parent, _ := NewPlacement(Vec{X: 2}, Vec{}, 2, "")
		shoe, err = parent.Apply(shoe)
		if err != nil {
			t.Fatal(err)
		}
		return shoe
	}
	left, right := makeFoot(0), makeFoot(.5)
	for _, sample := range []struct{ seconds, x float64 }{{3.1, 2}, {1.25, 2.5}, {1.75, 1.5}, {.5, 2}, {1.25, 2.5}} {
		a, _ := left.pose(sample.seconds, 0)
		b, _ := right.pose(sample.seconds, 0)
		if math.Abs(a.X-sample.x) > 1e-9 || math.Abs(a.X+b.X-4) > 1e-9 {
			t.Fatalf("at %g: left %v right %v", sample.seconds, a, b)
		}
	}
}
