package scene3d

import (
	"math"
	"strings"
	"testing"
)

func sectionTestProfile(width float64) ([]Point2, [][]Point2) {
	rect := func(loX, loY, hiX, hiY float64) []Point2 {
		return []Point2{{loX * width, loY}, {hiX * width, loY}, {hiX * width, hiY}, {loX * width, hiY}}
	}
	return rect(-.38, -.19, .38, .19), [][]Point2{rect(-.28, -.115, -.055, .115), rect(.055, -.115, .28, .115)}
}

func sectionTestWorld(m *Mesh) *World {
	w := NewWorld()
	w.Objects = []Object{NewObject(m)}
	w.Layout = []LayoutNode{{Name: "rail", ObjectCount: 1}}
	return w
}

func TestSectionChannelsFollowEditedSweepAndPlacedFrame(t *testing.T) {
	path, err := NewPath([]Vec{{-1.85, .28, -.45}, {-.55, .28, -.45}, {.40, .30, -.36}, {.99, .40, .05}, {1.18, .50, .91}, {1.18, .54, 1.50}})
	if err != nil {
		t.Fatal(err)
	}
	for _, width := range []float64{1, 1.2} {
		outer, holes := sectionTestProfile(width)
		mesh, err := path.Sweep(outer, holes, Vec{Y: 1})
		if err != nil {
			t.Fatal(err)
		}
		w := sectionTestWorld(mesh)
		w.Objects[0].Scale = Vec{2, 2, 2}
		w.Objects[0].Rotate = Vec{20, 10, 40}
		w.Objects[0].At = Vec{3, 4, 5}
		w.Objects[0].Spin = Vec{Y: 30}
		for _, station := range []string{"start", "knot:4", "end"} {
			result, err := w.SectionDimensions("rail", station, 1)
			if err != nil {
				t.Fatal(station, err)
			}
			if len(result.Openings) != 2 {
				t.Fatalf("%s: %+v", station, result)
			}
			for i, h := range result.Openings {
				if h.Index != i+1 || math.Abs(h.Width-.225*width*2) > 1e-8 || math.Abs(h.Height-.46) > 1e-8 {
					t.Fatalf("%s: %+v", station, h)
				}
			}
			var mid [3]float64
			for i := range mid {
				mid[i] = (result.Openings[0].Center[i] + result.Openings[1].Center[i]) / 2
				if math.Abs(mid[i]-result.Center[i]) > 1e-8 {
					t.Fatal("wrong opening origins", mid, result.Center)
				}
			}
		}
	}
}

func TestSectionExtrusionAndCoplanarBlockers(t *testing.T) {
	outer, holes := sectionTestProfile(1)
	m, err := Extrude(outer, holes, .18)
	if err != nil {
		t.Fatal(err)
	}
	w := sectionTestWorld(m)
	for _, s := range []string{"start", "middle", "end"} {
		r, err := w.SectionDimensions("rail", s, 0)
		if err != nil || len(r.Openings) != 2 {
			t.Fatal(s, r, err)
		}
	}
	// Independently cover the first hole with two emitted triangles. Its
	// authored width is unchanged, but no physical opening remains at +Z.
	i := len(m.vertices)
	for _, p := range holes[0] {
		m.vertices = append(m.vertices, Vertex{Position: Vec{p.X, p.Y, .09}})
	}
	m.tri(i, i+1, i+2)
	if _, e := w.SectionDimensions("rail", "end", 0); e == nil || !strings.Contains(e.Error(), "obstruct") {
		t.Fatal("partial blocker passed", e)
	}
	m.tri(i+2, i+3, i)
	res, err := w.SectionDimensions("rail", "end", 0)
	if err != nil || len(res.Openings) != 1 || res.Openings[0].Center[0] < 0 {
		t.Fatal(res, err)
	}
	for _, s := range []string{"start", "middle"} {
		r, err := w.SectionDimensions("rail", s, 0)
		if err != nil || len(r.Openings) != 2 {
			t.Fatal(s, r, err)
		}
	}
	w.Objects[0].Scale = Vec{2, 3, 4}
	r, e := w.SectionDimensions("rail", "middle", 0)
	if e != nil || math.Abs(r.Openings[0].Width-.45) > 1e-8 || math.Abs(r.Openings[0].Height-.69) > 1e-8 {
		t.Fatal(r, e)
	}
}

func TestSectionDiagnosesSelectorsAndStation(t *testing.T) {
	w := sectionTestWorld(Primitive("box"))
	if _, err := w.SectionDimensions("rail", "end", 0); err == nil {
		t.Fatal("box accepted")
	}
	outer, holes := sectionTestProfile(1)
	m, _ := Extrude(outer, holes, .18)
	w.Objects[0].Mesh = m
	for _, tc := range [][2]string{{"missing", "end"}, {"rail", "knot:0"}, {"rail", "unknown"}} {
		if _, e := w.SectionDimensions(tc[0], tc[1], 0); e == nil {
			t.Fatal("accepted", tc)
		}
	}
}
