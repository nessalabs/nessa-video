package app

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func TestReviewDependencies(t *testing.T) {
	src := `video "Town"
  size 640x360 fps 24
part roof
  hip-roof width=5 palette=newar
part house
  use roof
part garden
  sphere color=#112233
scene street 2s
  world style=clay
    use house
scene park 2s
  world style=clay
    use garden
`
	cache := &ReviewCache{}
	review := func(text string, parsed, reused int) {
		t.Helper()
		r := CheckSession(text, "", nil, &cache.Session)
		if !r.OK {
			t.Fatal(r.Diags)
		}
		if err := (Stills{}).ReviewWith(r, "", 2, ReviewOptions{Cache: cache, Geometry: true}, func(_ Still, _ float64, a WorldAudit, _ string) error {
			if a.Feedback == nil {
				t.Error("missing feedback")
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if cache.Session.Parsed != parsed || cache.Reused != reused {
			t.Fatalf("got %d parsed %d reused, want %d, %d", cache.Session.Parsed, cache.Reused, parsed, reused)
		}
	}
	review(src, 6, 0)
	review(src, 0, 2)
	if cache.Session.Reused != 2 {
		t.Fatal(cache.Session.Reused)
	}
	src = strings.Replace(src, "width=5", "width=6", 1)
	review(src, 1, 1)
	src = strings.Replace(src, "#112233", "#123456", 1)
	review(src, 1, 1)
	review(strings.Replace(src, "640x360", "1280x720", 1), 1, 0)
}

func TestFeedbackAndReferences(t *testing.T) {
	w := scene3d.NewWorld()
	o := scene3d.NewObject(scene3d.Primitive("box"))
	o.SourceLine = 3
	o.At.Y = 2
	w.Objects = []scene3d.Object{o, o}
	img := image.NewRGBA(image.Rect(0, 0, 96, 96))
	white := image.NewRGBA(img.Bounds())
	for y := range 96 {
		for x := range 96 {
			white.Set(x, y, color.White)
		}
	}
	a := WorldAudit{}
	a.inspectWorld(w, 0, img, white)
	f := a.Feedback
	if len(f.Penetration) != 1 || len(f.Unsupported) != 1 || f.Image.Dark != 1 || f.Reference.Bright != 1 || frameDelta(img, white) != 1 {
		t.Fatalf("%+v", f)
	}
}

func TestShiftedSkyline(t *testing.T) {
	render, ref := image.NewRGBA(image.Rect(0, 0, 192, 108)), image.NewRGBA(image.Rect(0, 0, 192, 108))
	for x := range 192 {
		for y := range 20 + 40*(x/96) {
			sky := color.RGBA{50, 160, 240, 255}
			render.Set(x, y, sky)
			ref.Set(191-x, y, sky)
		}
	}
	a := WorldAudit{}
	a.inspectWorld(scene3d.NewWorld(), 0, render, ref)
	f := a.Feedback
	if f.Image.Sky != f.Reference.Sky || f.SkylineError == nil || *f.SkylineError < .36 || *f.SkylineError > .38 {
		t.Fatal(f)
	}
}
