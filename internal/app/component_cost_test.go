package app

import (
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func TestNestedCosts(t *testing.T) {
	r := CheckWith(`video "City"
part tower
  box
  sphere
scene demo 1s
  world
    grid cols=3 step=2,0,0
      use tower
    pagoda detail=low
`, "", nil)
	if !r.OK {
		t.Fatal(r.Diags)
	}
	w := r.video.Scenes[0].World
	c := geometryCost(w, true)
	total := 0
	for i := range w.Objects {
		total += w.Objects[i].TriangleCount()
	}
	if len(c.Components) != 3 || c.Triangles != total || c.UniqueTriangles >= total {
		t.Fatal(c)
	}
	row := c.Components[0]
	if row.Line != 4 || row.Name != "sphere" || row.Objects != 3 || row.Triangles != 3*scene3d.Primitive("sphere").TriangleCount() {
		t.Fatal(row)
	}
}
