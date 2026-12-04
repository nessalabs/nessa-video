package resolve

import (
	"os"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

// Sample the emitted front cap at the actual changed dimensions. A capped-off
// hole, a stale cached part or a prop that only changes the drawing fails here.
func capCovers(m scene3d.FilmMesh, x, y float64) bool {
	for _, f := range m.Triangles {
		a, b, c := m.Positions[f[0]], m.Positions[f[1]], m.Positions[f[2]]
		if a[2] <= 0 || b[2] != a[2] || c[2] != a[2] {
			continue
		}
		left := func(u, v [3]float64) bool { return (v[0]-u[0])*(y-u[1])-(v[1]-u[1])*(x-u[0]) >= -1e-12 }
		if left(a, b) && left(b, c) && left(c, a) {
			return true
		}
	}
	return false
}

func TestWorkshopDimensionEditsChangeActualOpenings(t *testing.T) {
	src, err := os.ReadFile("../../examples/outline-workshop.reel")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		caseName, old, new, material string
		points                       [][2]float64
		before                       []bool
	}{
		{"arch width", "archHalfWidth = .52", "archHalfWidth = .70", "sandstone", [][2]float64{{-.61, 0}, {.61, 0}}, []bool{true, true}},
		{"bolt spacing", "boltHalfSpacing = .53", "boltHalfSpacing = .68", "anodized", [][2]float64{{-.53, -.34}, {.53, -.34}, {-.53, .34}, {.53, .34}, {-.68, -.34}, {.68, -.34}, {-.68, .34}, {.68, .34}}, []bool{false, false, false, false, true, true, true, true}},
		{"cylinder bore", "boreRadius = .36", "boreRadius = .40", "gasket-stock", [][2]float64{{-.82, 0}, {.82, 0}}, []bool{true, true}},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			orig := string(src)
			if strings.Count(orig, tc.old) != 1 {
				t.Fatal("edit should affect one declaration")
			}
			for phase, source := range []string{orig, strings.Replace(orig, tc.old, tc.new, 1)} {
				r := Script(source)
				if r.Diags.HasErrors() {
					t.Fatal(r.Diags)
				}
				f, err := r.Video.Scenes[0].World.Film("parts", 1280, 600, 24, []float64{0})
				if err != nil {
					t.Fatal(err)
				}
				found := false
				for _, o := range f.Objects {
					if o.MaterialName != tc.material {
						continue
					}
					found = true
					for i, q := range tc.points {
						want := tc.before[i] != (phase == 1)
						if got := capCovers(f.Meshes[o.Mesh], q[0], q[1]); got != want {
							t.Errorf("phase %d, point %v: solid=%v want %v", phase, q, got, want)
						}
					}
				}
				if !found {
					t.Fatalf("missing %s", tc.material)
				}
			}
		})
	}
}

func TestExtrudeReportsAuthoredInputErrors(t *testing.T) {
	for _, tc := range []struct{ src, message string }{
		{"extrude depth=.1\n      outline 0,0 1,0 0,1\n      hole circle radius=0", "invalid hole circle"},
		{"extrude depth=.1\n      outline 0,0 1x0 0,1", "invalid outline point"},
		{"extrude depth=.1\n      outline 0,0 1,0 0,1\n      outline 0,0 1,0 0,1", "exactly one outline"},
		{"extrude depth=.1\n      outline 0,0 1,0 0,1\n      hole circle at=3,3 radius=.2", "hole 1 must lie inside"},
	} {
		r := Script("video \"test\"\nscene s\n  world\n    " + tc.src + "\n")
		if !r.Diags.HasErrors() {
			t.Fatalf("accepted %s", tc.src)
		}
		found := false
		for _, d := range r.Diags {
			if strings.Contains(d.Msg, tc.message) {
				found = true
			}
		}
		if !found {
			t.Errorf("wanted %q in %v", tc.message, r.Diags)
		}
	}
}
