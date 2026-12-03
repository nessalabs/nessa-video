package scene3d

import (
	"image"
	"math"
	"testing"
)

func nearPathPoint(a, b Vec, tolerance float64) bool {
	d := a.sub(b)
	return d.dot(d) <= tolerance*tolerance
}

func TestPathTravelAndTubeShareCentreline(t *testing.T) {
	knots := []Vec{{0, 0, 0}, {0, 1.5, .2}, {1.3, 2, -.1}, {2, 1.75, 0}}
	p, err := NewPath(knots)
	if err != nil {
		t.Fatal(err)
	}
	const sides = 12
	const radius = .23
	m, err := p.Tube(radius, sides, 0)
	if err != nil {
		t.Fatal(err)
	}
	// Recover the centre of each ring from its rendered vertices, independently
	// of the path's distance table and frame construction.
	var centers []Vec
	for offset := 0; offset < len(m.vertices); offset += sides + 1 {
		var center Vec
		for _, v := range m.vertices[offset : offset+sides] {
			center = center.add(v.Position)
		}
		centers = append(centers, center.mul(1.0/sides))
	}
	distances := make([]float64, len(centers))
	for i := 1; i < len(centers); i++ {
		step := centers[i].sub(centers[i-1])
		distances[i] = distances[i-1] + math.Sqrt(step.dot(step))
	}
	length := distances[len(distances)-1]
	for i := 1; i < len(centers); i++ {
		mid := (distances[i-1] + distances[i]) / (2 * length)
		if !nearPathPoint(p.Point(mid), centers[i-1].add(centers[i]).mul(.5), 1e-10) {
			t.Fatalf("tracer left tube center on span %d", i)
		}
	}
	for _, knot := range knots {
		found := false
		for _, center := range centers {
			found = found || nearPathPoint(center, knot, 1e-10)
		}
		if !found {
			t.Fatalf("curve missed authored point %v", knot)
		}
	}
	knots[0].X = 99
	if p.Point(-1) != (Vec{}) || p.Point(3) != knots[len(knots)-1] {
		t.Fatal("path endpoints changed or distance did not clamp")
	}
}

func TestTubeRimHitsActualEditedMesh(t *testing.T) {
	const radius, opening, sides = .28, 140., 5
	for _, bend := range []Vec{{X: .4, Y: .9}, {X: .8, Y: .7, Z: .6}} {
		p, err := NewPath([]Vec{{}, bend, {X: 1.1, Y: 1.3, Z: .2}})
		if err != nil {
			t.Fatal(err)
		}
		m, err := p.Tube(radius, sides, opening)
		if err != nil {
			t.Fatal(err)
		}
		edge, err := p.TubeRim(1, radius, opening/2, sides, opening)
		if err != nil || !nearPathPoint(edge, m.vertices[len(m.vertices)-(sides+1)].Position, 1e-12) {
			t.Fatalf("end cut rim = %v, error %v", edge, err)
		}
		for _, fraction := range []float64{0, .1241, .6317, 1} {
			for _, angle := range []float64{opening / 2, 99, 162, 196.78, -opening / 2} {
				got, err := p.TubeRim(fraction, radius, angle, sides, opening)
				if err != nil {
					t.Fatal(err)
				}
				hit := false
				for _, face := range m.faces {
					a, b, c := m.vertices[face[0]].Position, m.vertices[face[1]].Position, m.vertices[face[2]].Position
					u, v, w := b.sub(a), c.sub(a), got.sub(a)
					normal := u.cross(v)
					if math.Abs(w.dot(normal.unit())) > 1e-10 {
						continue
					}
					denominator := normal.dot(normal)
					s, t := w.cross(v).dot(normal)/denominator, u.cross(w).dot(normal)/denominator
					hit = hit || s >= -1e-10 && t >= -1e-10 && s+t <= 1+1e-10
				}
				if !hit {
					t.Fatalf("bound point %v at %v/%v missed every triangle", got, fraction, angle)
				}
			}
		}
		if _, err := p.TubeRim(1, radius, -5, sides, opening); err == nil {
			t.Fatal("landmark in removed wall was accepted")
		}
	}
}

func TestPathFrameAndDistance(t *testing.T) {
	for _, direction := range []Vec{{Y: 1}, {Z: 1}} {
		p, err := NewPath([]Vec{{}, direction.mul(.1), direction.mul(4)})
		if err != nil {
			t.Fatal(err)
		}
		for n := 0; n <= 50; n++ {
			fraction := float64(n) / 50
			center := p.Point(fraction)
			if !nearPathPoint(center, direction.mul(4*fraction), 1e-12) {
				t.Fatal("speed varied on a straight path")
			}
			front := p.Rim(fraction, 1, 0).sub(center)
			side := p.Rim(fraction, 1, 90).sub(center)
			if !nearPathPoint(front.cross(side), direction, 1e-12) {
				t.Fatal("invalid frame", front, side)
			}
			if direction.Y == 1 && !nearPathPoint(front, Vec{Z: 1}, 1e-12) {
				t.Fatal("opening isn't at local +Z")
			}
		}
	}
}

func TestPathRejectsInvalidGeometry(t *testing.T) {
	for _, points := range [][]Vec{nil, {{}}, {{}, {}}, {{}, {X: 1}, {}}, {{}, {Y: math.Inf(1)}}, {{}, {Z: math.NaN()}}} {
		if _, err := NewPath(points); err == nil {
			t.Fatalf("accepted %v", points)
		}
	}
	p, err := NewPath([]Vec{{}, {Y: 1}})
	if err != nil {
		t.Fatal(err)
	}
	for _, params := range []struct {
		r   float64
		n   int
		cut float64
	}{{0, 8, 0}, {1, 2, 0}, {1, 8, 360}, {1, 8, -1}, {math.Inf(1), 8, 0}, {1, 8, math.NaN()}, {1, 1 << 30, 0}} {
		if _, err := p.Tube(params.r, params.n, params.cut); err == nil {
			t.Fatalf("invalid tube accepted: %v", params)
		}
	}
}

func TestTubeOpeningExposesCellAndInnerWall(t *testing.T) {
	p, err := NewPath([]Vec{{Y: -.8}, {Y: .8}})
	if err != nil {
		t.Fatal(err)
	}
	w := NewWorld()
	w.Camera = Camera{Eye: Vec{Z: 4}, FOV: 32}
	cell := NewObject(Primitive("sphere"))
	cell.At = p.Point(.5)
	cell.Scale = Vec{.20, .20, .20}
	dst := image.NewRGBA(image.Rect(0, 0, 120, 120))
	r := &Renderer{EnablePicking: true}
	for _, tc := range []struct {
		opening float64
		center  int
	}{{0, 0}, {160, 1}} {
		tube, err := p.Tube(.30, 24, tc.opening)
		if err != nil {
			t.Fatal(err)
		}
		w.Objects = []Object{NewObject(tube), cell}
		if err := r.Draw(dst, w, 0); err != nil {
			t.Fatal(err)
		}
		if obj, ok := r.ObjectAt(60, 60); !ok || obj != tc.center {
			t.Fatalf("opening %g: got centre ID %v (%v), want %v", tc.opening, obj, ok, tc.center)
		}
		if obj, ok := r.ObjectAt(60, 40); !ok || obj != 0 {
			t.Fatalf("opening %g: tube interior missing above cell", tc.opening)
		}
	}
}

func TestTubeRejectsUnresolvableAngularSteps(t *testing.T) {
	p, err := NewPath([]Vec{{}, {Y: 1}})
	if err != nil {
		t.Fatal(err)
	}
	opening := math.Nextafter(360, 0)
	if _, err := p.Tube(.4, 1024, opening); err == nil {
		t.Fatal("accepted coincident tube meridians")
	}
	if _, err := p.TubeRim(1, .4, 180, 1024, opening); err == nil {
		t.Fatal("rim produced an undefined surface location")
	}
}
