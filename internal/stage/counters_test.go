package stage

import (
	"image/color"
	"testing"

	"github.com/nessalabs/nessa-video/internal/render"
	"github.com/nessalabs/nessa-video/scene3d"
)

func TestSwingCountersLayOutEveryLabelAndReading(t *testing.T) {
	s := &Stage{Measure: prop{}}
	draw := func(width float64, orange int) []render.Op {
		p := &painter{s: s, l: &render.List{}, opt: s.Options(), m: render.Identity(), draw: 1}
		p.swingCounters([]scene3d.SwingCount{
			{Label: "Orange", Completed: orange, Color: color.RGBA{R: 252, G: 120, A: 255}},
			{Label: "Blue", Completed: 1, Color: color.RGBA{B: 250, A: 255}},
		}, width, 720)
		var text []render.Op
		for _, op := range p.l.Ops {
			if op.Kind == render.TextOp {
				text = append(text, op)
			}
		}
		return text
	}
	wide := draw(1280, 2)
	first := draw(1280, 0)
	for i, want := range []string{"Orange", "2 swings", "Blue", "1 swing"} {
		if len(wide) != 4 || wide[i].Text != want {
			t.Fatalf("counter texts = %+v", wide)
		}
		if wide[i].X != first[i].X || wide[i].Y != first[i].Y {
			t.Fatal("readouts shifted while counting")
		}
	}
	if wide[0].X >= wide[2].X || wide[0].Y != wide[2].Y {
		t.Fatal("wide layout should put counters side by side")
	}
	narrow := draw(320, 2)
	if narrow[0].Y >= narrow[2].Y || narrow[3].X >= 320 {
		t.Fatal("narrow layout should wrap into rows")
	}
}
