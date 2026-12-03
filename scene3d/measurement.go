package scene3d

import (
	"fmt"
	"math"
)

// ReferenceMeasurement compares actual world points, regardless of camera or occlusion.
type ReferenceMeasurement struct {
	Gap   float64  `json:"gap_m"`
	Angle *float64 `json:"angle_deg,omitempty"`
}

func (w *World) Measure(points []*Object, seconds float64) (ReferenceMeasurement, error) {
	if len(points) != 2 && len(points) != 4 {
		return ReferenceMeasurement{}, fmt.Errorf("expected two contact points or four points for an axis check")
	}
	t := w.PoseTime(seconds)
	var p [4]Vec
	for i, anchor := range points {
		if anchor == nil {
			return ReferenceMeasurement{}, fmt.Errorf("measurement needs a resolved point")
		}
		p[i], _ = anchor.pose(t, w.Gravity)
	}
	d := p[0].sub(p[1])
	result := ReferenceMeasurement{Gap: math.Sqrt(d.dot(d))}
	if len(points) == 4 {
		a, b := p[2].sub(p[0]), p[3].sub(p[1])
		if a == (Vec{}) || b == (Vec{}) {
			return result, fmt.Errorf("axis endpoints coincide")
		}
		a, b = a.unit(), b.unit()
		n := a.cross(b)
		degrees := math.Atan2(math.Sqrt(n.dot(n)), a.dot(b)) / radians
		result.Angle = &degrees
	}
	return result, nil
}
