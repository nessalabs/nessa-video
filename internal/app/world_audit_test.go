package app

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func TestWorldAuditFraming(t *testing.T) {
	w := scene3d.NewWorld()
	box := scene3d.NewObject(scene3d.Primitive("box"))
	box.At.X = 100
	hidden, err := scene3d.NewPlacement(scene3d.Vec{}, scene3d.Vec{}, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	hidden, err = hidden.WithPoses([]scene3d.PoseKey{{Hidden: true}})
	if err != nil {
		t.Fatal(err)
	}
	other, err := hidden.Apply(box)
	if err != nil {
		t.Fatal(err)
	}
	w.Objects = []scene3d.Object{other, box}
	a := AuditWorld(w, 1280, 720, 0)
	if a.Groups != 1 || a.Offscreen != 1 || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0], "3d/mesh-2") {
		t.Fatal(a)
	}
	if !strings.Contains(a.Plan, "C camera facing -Z") || !strings.Contains(a.Plan, "^") {
		t.Fatal(a.Plan)
	}
	if _, err := json.Marshal(a); err != nil {
		t.Fatal(err)
	}
	if bad := AuditWorld(nil, 0, 0, -1); len(bad.Warnings) == 0 {
		t.Fatal("missing invalid input warning")
	}
}

func TestWorldAuditInsideAndConflicts(t *testing.T) {
	w := scene3d.NewWorld()
	w.Camera.Orbit = 90
	freeze := 1.
	w.FreezeAt = &freeze
	p, err := scene3d.NewPlacement(scene3d.Vec{X: 7, Y: 1.1}, scene3d.Vec{Y: 90}, 1, "x")
	if err != nil {
		t.Fatal(err)
	}
	o, err := p.Apply(scene3d.NewObject(scene3d.Primitive("box")))
	if err != nil {
		t.Fatal(err)
	}
	o.Scale = scene3d.Vec{X: .5, Y: 1, Z: 2}
	o.Inspect = "post"
	o.SourceLine = 16
	w.Objects = []scene3d.Object{o, o}
	w.Objects[1].Color.R = 0
	w.Objects[1].Inspect = "cap"
	w.Objects[1].SourceLine = 22
	a := AuditWorld(w, 800, 600, 3)
	if a.PoseTime != 1 || math.Abs(a.Eye.X-7) > 1e-8 || len(a.Warnings) == 0 || !strings.Contains(a.Warnings[0], "inside") || !strings.Contains(a.Warnings[0], "line 16") {
		t.Fatal(a)
	}
	if len(a.Conflicts) != 6 || a.Conflicts[0].Axis != "+Y" || a.Conflicts[0].LineB != 22 || math.Abs(a.Conflicts[0].Area-1) > 1e-8 || !strings.Contains(a.Conflicts[0].B, "cap") {
		t.Fatal(a.Conflicts)
	}
	w.Camera.Eye.X = .4
	b := AuditWorld(w, 800, 600, 3)
	if strings.Contains(strings.Join(b.Warnings, " "), "inside") {
		t.Fatal("ignored rotated box axes")
	}
}

func BenchmarkAuditWorld(b *testing.B) {
	path := os.Getenv("REEL_AUDIT_SCRIPT")
	if path == "" {
		b.Skip("set REEL_AUDIT_SCRIPT to a 3D script")
	}
	src, err := os.ReadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	report := CheckIn(string(src), filepath.Dir(path))
	if !report.OK {
		b.Fatal(report.Diags)
	}
	for _, shot := range report.video.Scenes {
		if w := shot.World; w != nil {
			b.Run(shot.Name, func(b *testing.B) {
				b.Logf("%d objects", len(w.Objects))
				for b.Loop() {
					AuditWorld(w, report.video.Width, report.video.Height, 0)
				}
			})
		}
	}
}

func TestWorldAuditInterior(t *testing.T) {
	w := scene3d.NewWorld()
	group := &scene3d.LayoutGroup{ID: "3d/hall-1"}
	o := scene3d.NewObject(scene3d.Primitive("box"))
	o.LayoutGroup = group
	for i := range 100 {
		o.At.X = float64(i%2) * 100
		o.Color.R = uint8(i)
		w.Objects = append(w.Objects, o)
	}
	a := AuditWorld(w, 1280, 720, 0)
	if a.Partial != 1 || len(a.Warnings) != 1 || !a.MoreConflicts || !strings.Contains(a.Warnings[0], "only 6") {
		t.Fatal(a)
	}
}
