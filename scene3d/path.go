package scene3d

import (
	"fmt"
	"math"
	"slices"
	"sort"
)

// Path is an immutable, distance-indexed centreline in a component's local frame.
// Its stations pass through every authored point. Tubes and followers share the
// same sampled curve, including the straight segments between successive rings.
type Path struct {
	points   []Vec // interpolation controls, including the two endpoints
	stations []pathStation
}

type pathStation struct {
	center, front, side Vec
	distance            float64
}

const pathSubdivisions = 16 // chords per authored span; each knot has a station

// NewPath interpolates the given points with a centripetal Catmull-Rom spline.
// It samples 16 chords per span, and orients consecutive rings by parallel
// transport. At the start, the front faces projected +Z (or +Y near the Z axis).
func NewPath(points []Vec) (*Path, error) {
	const maxStations = 1 << 18
	if len(points) < 2 || len(points)-1 > (maxStations-1)/pathSubdivisions {
		return nil, fmt.Errorf("a path needs between 2 and %d points", 1+(maxStations-1)/pathSubdivisions)
	}
	// Use sqrt(chord length) for knot time. Centripetal interpolation avoids
	// loops inside individual spans when adjacent chords have different lengths.
	times := make([]float64, len(points)-1)
	velocities := make([]Vec, len(points))
	for i, point := range points {
		if !point.valid() {
			return nil, fmt.Errorf("path point %d needs finite coordinates", i+1)
		}
		if i == 0 {
			continue
		}
		delta := point.sub(points[i-1])
		if delta == (Vec{}) {
			return nil, fmt.Errorf("path points %d and %d coincide", i, i+1)
		}
		h := math.Sqrt(math.Sqrt(delta.dot(delta)))
		times[i-1] = h
		velocity := delta.mul(1 / h)
		if i == 1 {
			velocities[0] = velocity
		} else {
			prev := velocities[i-1]
			if prev.unit().dot(velocity.unit()) <= -1+1e-12 {
				return nil, fmt.Errorf("path reverses direction at point %d", i)
			}
			prevH := times[i-2]
			velocities[i-1] = prev.mul(h / (prevH + h)).add(velocity.mul(prevH / (prevH + h)))
		}
		velocities[i] = velocity
	}

	p := &Path{points: slices.Clone(points), stations: make([]pathStation, 0, 1+len(times)*pathSubdivisions)}
	var previousTangent Vec
	for i, h := range times {
		start, end := points[i], points[i+1]
		m0, m1 := velocities[i].mul(h), velocities[i+1].mul(h)
		// The cubic is start + m0*t + a*t² + b*t³.
		chord := end.sub(start)
		a := chord.mul(3).sub(m0.mul(2)).sub(m1)
		b := m0.add(m1).sub(chord.mul(2))
		first := 1
		if i == 0 {
			first = 0
		}
		for j := first; j <= pathSubdivisions; j++ {
			t := float64(j) / pathSubdivisions
			center := start.add(m0.add(a.add(b.mul(t)).mul(t)).mul(t))
			if j == pathSubdivisions {
				center = end
			}
			tangent := m0.add(a.mul(2 * t)).add(b.mul(3 * t * t)).unit()
			if !center.valid() || tangent == (Vec{}) {
				return nil, fmt.Errorf("path span %d has an unrepresentable position or stationary tangent", i+1)
			}
			front := Vec{Z: 1}
			distance := 0.0
			if len(p.stations) == 0 {
				if math.Abs(tangent.Z) > .9999 {
					front = Vec{Y: 1}
				}
				front = front.sub(tangent.mul(front.dot(tangent)))
			} else {
				last := p.stations[len(p.stations)-1]
				step := center.sub(last.center)
				distance = last.distance + math.Sqrt(step.dot(step))
				denominator := 1 + previousTangent.dot(tangent)
				if distance <= last.distance || denominator < 1e-12 {
					return nil, fmt.Errorf("path span %d has indistinct or reversing stations", i+1)
				}
				// Rotate the previous normal by the shortest rotation between
				// tangents. This avoids a seam flip at a vertical tangent.
				front = last.front.sub(previousTangent.add(tangent).mul(last.front.dot(tangent) / denominator))
			}
			side := tangent.cross(front).unit()
			front = side.cross(tangent)
			p.stations = append(p.stations, pathStation{center, front, side, distance})
			previousTangent = tangent
		}
	}
	return p, nil
}

// span resolves a distance fraction into a station interval and its local fraction.
func (p *Path) span(fraction float64) (int, float64) {
	last := len(p.stations) - 1
	if !(fraction > 0) {
		return 0, 0
	}
	if fraction >= 1 {
		return last - 1, 1
	}
	distance := p.stations[last].distance * fraction
	i := sort.Search(last, func(i int) bool { return p.stations[i+1].distance >= distance })
	a, b := p.stations[i].distance, p.stations[i+1].distance
	return i, (distance - a) / (b - a)
}

func pathLerp(a, b Vec, f float64) Vec {
	return a.mul(1 - f).add(b.mul(f))
}

// Point evaluates travel by fraction of total chord length, clamped to [0,1].
func (p *Path) Point(fraction float64) Vec {
	i, f := p.span(fraction)
	return pathLerp(p.stations[i].center, p.stations[i+1].center, f)
}

// KnotFraction returns the distance fraction of a one-based authored control
// point. Both centerline and tube-surface attachments can use the same station.
func (p *Path) KnotFraction(index int) (float64, bool) {
	if p == nil || index < 1 || index > len(p.points) {
		return 0, false
	}
	return p.stations[(index-1)*pathSubdivisions].distance / p.stations[len(p.stations)-1].distance, true
}

func (s pathStation) radial(degrees float64) Vec {
	sin, cos := math.Sincos(math.Mod(degrees, 360) * radians)
	return s.front.mul(cos).add(s.side.mul(sin))
}

// Rim evaluates the ideal circular profile at a travel fraction. Angles are
// degrees around the direction of travel, measured from the transported front.
// Use TubeRim to bind a point to the actual triangulated surface.
func (p *Path) Rim(fraction, radius, degrees float64) Vec {
	i, f := p.span(fraction)
	a, b := p.stations[i], p.stations[i+1]
	direction := pathLerp(a.radial(degrees), b.radial(degrees), f).unit()
	return pathLerp(a.center, b.center, f).add(direction.mul(radius))
}

func (p *Path) checkTube(radius float64, sides int, opening float64) error {
	if p == nil || len(p.stations) < 2 {
		return fmt.Errorf("a tube needs a path")
	}
	if !(radius > 0) || !representable(radius) {
		return fmt.Errorf("tube radius must be positive and finite")
	}
	if sides < 3 || sides > 1024 || len(p.stations) > (1<<20)/(sides+1) {
		return fmt.Errorf("a tube needs 3–1024 sides and at most 1048576 sampled vertices")
	}
	if !(opening >= 0 && opening < 360) {
		return fmt.Errorf("tube opening must be at least 0 and less than 360 degrees")
	}
	// Keep neighbouring angular samples distinct even at the largest meridian.
	if (360-opening)/float64(sides) <= math.Nextafter(360, math.Inf(1))-360 {
		return fmt.Errorf("remaining tube wall is too narrow for %d angular samples", sides)
	}
	return nil
}

func tubeAngle(column, sides int, opening float64) float64 {
	return opening/2 + (360-opening)*float64(column)/float64(sides)
}

// Tube sweeps an open-ended circular wall along the path. A positive opening
// removes a longitudinal wedge centred on the front seam, exposing its interior.
func (p *Path) Tube(radius float64, sides int, opening float64) (*Mesh, error) {
	if err := p.checkTube(radius, sides, opening); err != nil {
		return nil, err
	}
	cols := sides + 1
	m := &Mesh{vertices: make([]Vertex, 0, len(p.stations)*cols), faces: make([]face, 0, 2*(len(p.stations)-1)*sides)}
	length := p.stations[len(p.stations)-1].distance
	for row, station := range p.stations {
		for col := 0; col <= sides; col++ {
			angle := tubeAngle(col, sides, opening)
			normal := station.radial(angle)
			position := station.center.add(normal.mul(radius))
			if math.Abs(position.X) > math.MaxFloat32 || math.Abs(position.Y) > math.MaxFloat32 || math.Abs(position.Z) > math.MaxFloat32 {
				return nil, fmt.Errorf("tube surface exceeds renderable coordinates")
			}
			m.vertices = append(m.vertices, Vertex{position, normal, angle / 360, station.distance / length})
			if row > 0 && col > 0 {
				d := len(m.vertices) - 1
				a, b, c := d-cols-1, d-cols, d-1
				m.tri(a, b, d)
				m.tri(a, d, c)
			}
		}
	}
	return m, nil
}

// TubeRim evaluates an exact point on a triangle of the same Tube. Between
// angular vertices the given radial ray intersects a chord of the polygon.
// Inside the cutaway wedge there is no surface to attach to.
func (p *Path) TubeRim(fraction, radius, degrees float64, sides int, opening float64) (Vec, error) {
	if err := p.checkTube(radius, sides, opening); err != nil {
		return Vec{}, err
	}
	if !(fraction >= 0 && fraction <= 1) || !representable(degrees) {
		return Vec{}, fmt.Errorf("rim needs a distance fraction in [0,1] and a finite angle")
	}
	angle := math.Mod(degrees, 360)
	if angle < 0 {
		angle += 360
	}
	start, end := opening/2, 360-opening/2
	if angle < start || angle > end {
		return Vec{}, fmt.Errorf("rim angle %g is inside the removed tube opening", degrees)
	}
	col := min(sides-1, int((angle-start)/(end-start)*float64(sides)))
	lower, upper := tubeAngle(col, sides, opening), tubeAngle(col+1, sides, opening)
	// Solve for the intersection of the chosen ray and the chord; linear
	// interpolation in angle only hits that ray at a side's midpoint.
	x := math.Sin((angle - lower) * radians)
	y := math.Sin((upper - angle) * radians)
	around := x / (x + y)
	row, along := p.span(fraction)
	a, b := p.stations[row], p.stations[row+1]
	p00 := a.center.add(a.radial(lower).mul(radius))
	p11 := b.center.add(b.radial(upper).mul(radius))
	if around >= along {
		p01 := a.center.add(a.radial(upper).mul(radius))
		return p00.mul(1 - around).add(p01.mul(around - along)).add(p11.mul(along)), nil
	}
	p10 := b.center.add(b.radial(lower).mul(radius))
	return p00.mul(1 - along).add(p10.mul(along - around)).add(p11.mul(around)), nil
}
