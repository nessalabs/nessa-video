package scene3d

import "testing"

func BenchmarkSurfaceConflictsGrid(b *testing.B) {
	var w World
	for x := range 128 {
		for z := range 128 {
			o := NewObject(Primitive("box"))
			o.At = Vec{float64(x), 0, float64(z)}
			o.Color.R = uint8((x + z) % 2)
			w.Objects = append(w.Objects, o)
		}
	}
	for b.Loop() {
		if hits := w.SurfaceConflicts(0, 0); len(hits) != 0 {
			b.Fatalf("unexpected conflicts: %d", len(hits))
		}
	}
}

// A slab spanning every partition should match each tile exactly once.
// Adjacent tile planes are within tolerance, but only two levels match the slab.
func TestSurfaceConflictsSpanningSlab(t *testing.T) {
	var w World
	const side = 19
	for x := range side {
		for z := range side {
			o := NewObject(Primitive("box"))
			o.At = Vec{float64(x), float64((x+z)%3) * .000075, float64(z)}
			w.Objects = append(w.Objects, o)
		}
	}
	slab := NewObject(Primitive("box"))
	slab.At = Vec{9, -.5, 9}
	slab.Scale = Vec{20, 2, 20}
	slab.Color.R = 0
	w.Objects = append(w.Objects, slab)
	seen := make(map[int]bool)
	for _, hit := range w.SurfaceConflicts(0, 0) {
		i := min(hit.A, hit.B)
		if hit.Axis != "+Y" || hit.Area != 1 || max(hit.A, hit.B) != side*side || seen[i] {
			t.Fatalf("unexpected conflict %+v", hit)
		}
		seen[i] = true
	}
	for i := range side * side {
		if seen[i] != ((i/side+i%side)%3 < 2) {
			t.Fatalf("wrong result for tile %d", i)
		}
	}
	if hits := w.SurfaceConflicts(0, 7); len(hits) != 7 {
		t.Fatalf("expected 7 conflicts, got %d", len(hits))
	}
}
