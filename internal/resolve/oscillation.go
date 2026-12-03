package resolve

import "github.com/nessalabs/nessa-video/scene3d"

func (p worldProps) oscillate(placement *scene3d.Placement) *scene3d.Placement {
	p.keys("rotate at period phase start stop clock")
	p.uniqueProps()
	p.noChildren()
	var cycle scene3d.Oscillation
	if clock, ok := p.Prop("clock"); ok {
		switch clock {
		case "travel":
			cycle.TravelClock = true
		case "time":
		default:
			p.bad("clock", "use travel for distance-paced cycles or time for scene seconds")
			return nil
		}
	}
	_, translates := p.Prop("at")
	_, rotates := p.Prop("rotate")
	if !translates && !rotates {
		p.r.diags.Errorf(p.Pos, "give an angular or positional amplitude", "oscillate needs rotate= or at=")
		return nil
	}
	cycle.At = p.vec("at", scene3d.Vec{})
	cycle.Rotate = p.vec("rotate", scene3d.Vec{})
	cycle.Phase = p.number("phase", 0, -1e9, 1e9)
	raw, ok := p.Prop("period")
	if !ok {
		p.r.diags.Errorf(p.Pos, "give the time for one complete cycle", "oscillate needs period=")
		return nil
	}
	period, ok := p.r.duration(raw, p.Pos, false)
	if !ok {
		return nil
	}
	cycle.Period = period.Seconds()
	if start, ok := p.Prop("start"); ok {
		t, valid := p.r.duration(start, p.Pos, false)
		if !valid {
			return nil
		}
		cycle.Start = t.Seconds()
	}
	if stop, ok := p.Prop("stop"); ok && stop != "never" {
		t, valid := p.r.duration(stop, p.Pos, false)
		if !valid {
			return nil
		}
		cycle.Stop = t.Seconds()
		if cycle.Stop <= cycle.Start {
			p.bad("stop", "choose a time later than start, or never")
			return nil
		}
	}
	result, err := placement.WithOscillation(cycle)
	if err != nil {
		p.r.diags.Errorf(p.Pos, "check the time and amplitude", "%v", err)
	}
	return result
}
