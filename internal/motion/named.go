package motion

import (
	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/diag"
)

type NamedMoment struct {
	Name      string
	Start     float64
	Pos       diag.Pos
	Precision string
}

type precision uint8

const (
	scripted precision = iota
	measured
	estimated
)

func (p precision) String() string { return [...]string{"scripted", "measured", "estimated"}[p] }

type momentTime struct {
	seconds   float64
	precision precision
}

func (sp *ScenePlan) recordMoments(st c.Step, starts, ends momentTime, times map[string]momentTime) {
	for _, d := range st.Decls {
		at := starts
		switch d.Key {
		case "mark-start":
		case "mark-end":
			at = ends
		default:
			continue
		}
		times[d.Value] = at
		sp.Moments = append(sp.Moments, NamedMoment{Name: d.Value, Start: at.seconds, Pos: d.Pos, Precision: at.precision.String()})
	}
}

func (sp *ScenePlan) checkMoments(ds *diag.List) {
	for _, m := range sp.Moments {
		if m.Start < 0 || m.Start >= sp.Dur {
			ds.Errorf(m.Pos, "choose a time before the scene cut", "moment %q at %.6gs outside scene [0, %.6gs)", m.Name, m.Start, sp.Dur)
		}
	}
	for i, st := range sp.Scene.Steps {
		if st.MomentRef != "" || st.Sound != nil {
			t := sp.timeline[i].Start
			if t < 0 || t >= sp.Dur {
				if st.Sound != nil {
					ds.Errorf(st.Pos, "start the sound before the cut", "sound %q at %.6gs outside scene [0, %.6gs)", st.Sound.Path, t, sp.Dur)
					continue
				}
				ds.Errorf(st.Pos, "adjust the offset", "reference to %q at %.6gs outside scene [0, %.6gs)", st.MomentRef, t, sp.Dur)
			}
		}
	}
}
