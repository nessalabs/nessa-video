package app

import (
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorldLoadsSharedRelativeBackdrop(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "assets"), 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, "assets", "sky.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(f, image.NewRGBA(image.Rect(0, 0, 32, 16)), nil); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	s := "video \"Sky\"\nscene shore 1s\n  world backdrop=assets/sky.jpg\n    box\nscene dunes 1s\n  world backdrop=assets/sky.jpg\n    sphere\n"
	rep := CheckIn(s, dir)
	if !rep.OK {
		t.Fatal(rep.FormatText("sky.reel"))
	}
	sky := rep.video.Scenes[0].World.Backdrop
	if sky == nil || sky.Bounds().Dx() != 32 || sky != rep.video.Scenes[1].World.Backdrop {
		t.Fatal("one decoded panorama should serve both shots")
	}
	if err := os.WriteFile(filepath.Join(dir, "broken.jpg"), []byte("bad data"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"broken.jpg", "absent.png"} {
		bad := CheckIn(strings.ReplaceAll(s, "assets/sky.jpg", name), dir)
		if bad.OK || !strings.Contains(bad.FormatText("sky.reel"), "backdrop") {
			t.Fatalf("missing backdrop diagnostic for %s", name)
		}
	}
}

func TestPalettedPNGBackdropAlpha(t *testing.T) {
	img := image.NewPaletted(image.Rect(0, 0, 2, 1), color.Palette{color.NRGBA{255, 0, 0, 0}, color.NRGBA{0, 120, 0, 255}})
	img.SetColorIndex(1, 0, 1)
	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, "sky clouds.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	rep := CheckIn("video \"Backdrop\"\nscene studio 1s\n  world backdrop=\"sky clouds.png\"\n    sphere\n", dir)
	if !rep.OK {
		t.Fatal(rep.FormatText("sky.reel"))
	}
	textures := rep.video.Scenes[0].World.Backdrop
	if textures.NRGBAAt(0, 0).A != 0 || textures.NRGBAAt(1, 0) != (color.NRGBA{0, 120, 0, 255}) {
		t.Fatal("PNG palette lost alpha or tint")
	}
}
