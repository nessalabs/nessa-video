package scene3d

import (
	"fmt"
	"math"
)

// ProfilePoint locates a point in a lathe's radial cross-section, in metres.
type ProfilePoint struct{ Radius, Height float64 }

// Lathe revolves a profile around local Y. Angles run from +Z towards +X in
// degrees. Trace the outer wall from bottom to top for outward normals. Repeat
// the first point at the end to close a profile such as a duct's cross-section.
func Lathe(profile []ProfilePoint, sides int, start, end float64) (*Mesh, error) {
	if sides < 3 || sides > 1024 || len(profile) < 2 || len(profile) > (1<<20)/(sides+1) {
		return nil, fmt.Errorf("lathe needs at least two points, 3–1024 sides and at most 1048576 sampled vertices")
	}
	if !representable(start) || !representable(end) || !(end > start && end-start <= 360) {
		return nil, fmt.Errorf("lathe angle must increase by at most 360 degrees")
	}
	hasRadius := false
	for i, p := range profile {
		if !representable(p.Radius) || !representable(p.Height) || p.Radius < 0 {
			return nil, fmt.Errorf("profile point %d needs a nonnegative radius and finite coordinates", i+1)
		}
		if i > 0 && p == profile[i-1] {
			return nil, fmt.Errorf("adjacent profile points must be distinct")
		}
		hasRadius = hasRadius || p.Radius > 0
	}
	closed := profile[0] == profile[len(profile)-1]
	if !hasRadius || closed && len(profile) < 4 {
		return nil, fmt.Errorf("lathe profile needs a surface with positive area")
	}

	rims := &meshRims{lathe: true, sections: make([]rimSection, len(profile)), angles: make([]float64, sides+1)}
	for i, p := range profile {
		rims.sections[i] = rimSection{p.Height, p.Radius, p.Radius}
	}
	for i := range rims.angles {
		rims.angles[i] = start + float64(i)/float64(sides)*(end-start)
	}
	m := Mesh{rims: rims}
	m.grid(len(profile)-1, sides, func(alongProfile, aroundAxis float64) Vertex {
		i := int(math.Round(alongProfile * float64(len(profile)-1)))
		p := profile[i]
		prev, next := max(0, i-1), min(len(profile)-1, i+1)
		if closed && (i == 0 || i == len(profile)-1) {
			prev, next = len(profile)-2, 1
		}
		dy := profile[next].Height - profile[prev].Height
		dr := profile[next].Radius - profile[prev].Radius
		s, c := math.Sincos((start + aroundAxis*(end-start)) * radians)
		return Vertex{
			Position: Vec{p.Radius * s, p.Height, p.Radius * c},
			Normal:   Vec{dy * s, -dr, dy * c}.unit(),
			U:        aroundAxis, V: alongProfile,
		}
	})
	return &m, nil
}
