package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/internal/app"
)

func TestImpactSharedMeshMaterialAndDelayedMotion(t *testing.T) {
	dir := t.TempDir()
	write := func(name, src string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
	}
	const entry = `import { rail as track, coating } from "./parts.reel"
video "Track"
  size 320x180 fps 10
scene control 1.15s
  world style=clay
    sphere color=#CC7535
scene section 1s
  world style=studio backdrop=sky.png
    use track
scene moving 2s
  world style=studio backdrop=sky.png
    camera eye=0,1,8 fov=35
    use track
      pose 0s rotate=0,0,0
      pose 1s rotate=0,30,0
scene finish 1s
  world style=studio
    sphere material=coating
`
	const module = `material coating color=#996644 finish=wood
part rail
  mesh file="rail.obj" material=coating
`
	const mesh = "v 0 0 0\nv 1 0 0\nv 0 1 0\nf 1 2 3\n"
	sky := func(r uint8) {
		t.Helper()
		im := image.NewNRGBA(image.Rect(0, 0, 4, 2))
		im.SetNRGBA(1, 1, color.NRGBA{R: r, A: 255})
		var b bytes.Buffer
		if err := png.Encode(&b, im); err != nil {
			t.Fatal(err)
		}
		write("sky.png", b.String())
	}
	sky(30)
	write("film.reel", entry)
	write("parts.reel", module)
	write("rail.obj", mesh)
	file := filepath.Join(dir, "film.reel")
	baseline := filepath.Join(dir, "before.json")
	run := func(args ...string) string {
		t.Helper()
		var out, err bytes.Buffer
		if c := impact(args, &out, &err); c != 0 {
			t.Fatalf("impact %v exit %d: %s %s", args, c, &err, &out)
		}
		return out.String()
	}
	run("--save", baseline, file)
	diff := func() app.ImpactDiff {
		t.Helper()
		var d app.ImpactDiff
		if err := json.Unmarshal([]byte(run("--json", "--since", baseline, file)), &d); err != nil {
			t.Fatal(err)
		}
		return d
	}
	expect := func(shots ...string) app.ImpactDiff {
		t.Helper()
		d := diff()
		var got []string
		for _, c := range d.Changes {
			got = append(got, c.Shot)
		}
		if !reflect.DeepEqual(got, shots) || d.Unchanged != 4-len(shots) {
			t.Fatalf("changes %v; want %v", d, shots)
		}
		return d
	}
	expect()
	sky(31)
	expect("section", "moving")
	sky(30)
	write("rail.obj", strings.Replace(mesh, "v 1 0 0", "v 2 0 0", 1))
	d := expect("section", "moving")
	if *d.Changes[0].Frame != 12 || *d.Changes[0].Seconds != 1.2 || *d.Changes[1].Frame != 22 {
		t.Fatal(d)
	}
	write("rail.obj", mesh)
	write("parts.reel", strings.Replace(module, "finish=wood", "finish=metal", 1))
	expect("section", "moving", "finish")
	write("parts.reel", module)
	write("film.reel", strings.Replace(entry, "0,30,0", "0,76,0", 1))
	expect("moving")
	write("film.reel", strings.Replace(entry, "fov=35", "fov=22", 1))
	expect("moving")
	write("film.reel", strings.Replace(entry, "scene control 1.15s", "scene control 1.45s", 1))
	expect("control", "section", "moving", "finish")
	write("film.reel", "# a comment and a blank line\n\n"+entry)
	expect()
}

func TestImpactNarrationAndCarry(t *testing.T) {
	const src = `video "Thermometer"
  size 320x180 fps 8
  voice phonon
scene reading 2s
  box #dial "cold"
  say "Read" speak="first"
scene carry 2s
  wait 1s
scene reset 2s
  clear
  box #new "fixed"
`
	dir := t.TempDir()
	file := filepath.Join(dir, "film.reel")
	baseline := filepath.Join(dir, "baseline.json")
	run := func(s string, args ...string) string {
		t.Helper()
		if err := os.WriteFile(file, []byte(s), 0644); err != nil {
			t.Fatal(err)
		}
		var out, err bytes.Buffer
		if c := impact(append(args, file), &out, &err); c != 0 {
			t.Fatalf("%d: %s %s", c, &err, &out)
		}
		return out.String()
	}
	run(src, "--save", baseline)
	report := run(strings.Replace(src, "first", "other", 1), "--since", baseline)
	if !strings.Contains(report, "reading  modified (narration)") || !strings.Contains(report, "1 affected, 2 unchanged") {
		t.Fatal(report)
	}
	report = run(strings.Replace(src, "cold", "warm", 1), "--since", baseline)
	if !strings.Contains(report, "2 affected, 1 unchanged") || !strings.Contains(report, "carry  modified (display)") {
		t.Fatal(report)
	}
}
