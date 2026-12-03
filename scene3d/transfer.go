package scene3d

import "fmt"

// A contact is a named point in an instance frame. Its location depends only
// on placement tracks, so the same trajectory is valid at any scene gravity.
type transferContact struct {
	at    Vec
	frame *Placement
}

func (c transferContact) position(t float64) Vec {
	if c.frame == nil {
		return c.at
	}
	at, _ := c.frame.pose(t, c.at, basis{})
	return at
}

type transferContacts struct {
	from, to   transferContact
	stationary Vec // pickup position when the carry has no bends and both endpoints coincide
}

func (f *pathFollow) position(t float64) Vec {
	if contacts := f.contacts; contacts != nil {
		switch {
		case t < f.delay:
			return contacts.from.position(t)
		case t >= f.delay+f.duration:
			return contacts.to.position(t)
		case f.path == nil:
			return contacts.stationary
		}
	}
	return f.path.Point((t - f.delay) / f.duration)
}

// WithTransfer moves a local pin from one named point to another. Before pickup
// and after landing the pin stays on its live contact in the containing frame.
// The two contacts supply the path's first and last controls at handoff time.
// Interior controls, instance orientation, mirror and scale remain authored.
// Like WithFollow, duration and delay are measured in scene-local seconds.
func (p *Placement) WithTransfer(path *Path, from, to Object, pin Vec, duration, delay float64) (*Placement, error) {
	if path == nil || len(path.points) < 2 || len(path.stations) < 2 {
		return nil, fmt.Errorf("transfer needs a valid guide path")
	}
	return p.transfer(path, path.points[1:len(path.points)-1], from, to, pin, duration, delay)
}

// WithTransferVia takes just the interior controls. The contacts supply both
// endpoints; an empty list moves straight or holds at a coincident handoff.
func (p *Placement) WithTransferVia(interior []Vec, from, to Object, pin Vec, duration, delay float64) (*Placement, error) {
	return p.transfer(nil, interior, from, to, pin, duration, delay)
}

func (p *Placement) transfer(guide *Path, interior []Vec, from, to Object, pin Vec, duration, delay float64) (*Placement, error) {
	if p == nil || p.origin != (Vec{}) || p.inner != nil {
		return nil, fmt.Errorf("a transfer locates its pin at the contact; use a landmark for an offset")
	}
	if !pin.valid() {
		return nil, fmt.Errorf("transfer needs a finite local pin")
	}
	result, err := p.timedFollow(guide, duration, delay)
	if err != nil {
		return nil, err
	}
	landing := delay + duration
	if !representable(landing) || landing <= delay {
		return nil, fmt.Errorf("transfer landing time must be representable and later than pickup")
	}
	if !from.At.valid() || !to.At.valid() || from.Bounce != 0 || to.Bounce != 0 || from.swing != nil || to.swing != nil {
		return nil, fmt.Errorf("transfer endpoints must be finite landmarks or instance origins")
	}
	contacts := &transferContacts{
		from: transferContact{from.At, from.placement},
		to:   transferContact{to.At, to.placement},
	}
	result.follow.contacts = contacts
	if err := result.follow.fitTransfer(interior); err != nil {
		return nil, err
	}
	result.pin = &pin
	return result, nil
}

// Fit once when a contact frame changes. During playback the same curve can
// serve every frame and every seek within the carry.
func (f *pathFollow) fitTransfer(interior []Vec) error {
	contacts := f.contacts
	start, end := contacts.from.position(f.delay), contacts.to.position(f.delay+f.duration)
	if !start.valid() || !end.valid() {
		return fmt.Errorf("transfer endpoints exceed the renderer's coordinate range")
	}
	if len(interior) == 0 && start == end {
		f.path = nil
		contacts.stationary = start
		return nil
	}
	if f.path != nil && start == f.path.points[0] && end == f.path.points[len(f.path.points)-1] {
		return nil
	}
	controls := make([]Vec, len(interior)+2)
	controls[0], controls[len(controls)-1] = start, end
	copy(controls[1:], interior)
	curve, err := NewPath(controls)
	if err != nil {
		return fmt.Errorf("transfer path between pickup and landing: %w", err)
	}
	f.path = curve
	return nil
}
