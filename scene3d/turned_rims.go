package scene3d

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Authored cross-sections and actual angular cuts. Paint can add cuts between
// regular samples of a loft. All its material partitions share these rings.
type meshRims struct {
	lathe    bool
	sections []rimSection
	angles   []float64
}

type rimSection struct {
	axis, rx, ry float64
}

func (r *meshRims) section(selector string) (rimSection, error) {
	last := len(r.sections) - 1
	i := 0
	switch selector {
	case "start":
	case "end":
		i = last
	case "top", "bottom":
		if !r.lathe {
			return rimSection{}, fmt.Errorf("top and bottom use a lathe's Y axis; use start, end or an authored loft section")
		}
		for j, s := range r.sections {
			curr := r.sections[i]
			// A flat cap can have several concentric rings at the extreme
			// height. Top and bottom denote its outer boundary.
			if selector == "top" && s.axis > curr.axis || selector == "bottom" && s.axis < curr.axis || s.axis == curr.axis && s.rx > curr.rx {
				i = j
			}
		}
	default:
		raw, ok := strings.CutPrefix(selector, "row:")
		n, err := strconv.Atoi(raw)
		if !ok || err != nil || n < 1 || n > last+1 {
			return rimSection{}, fmt.Errorf("unknown rim %q; choose a named row, start, end or row:1 through row:%d", selector, last+1)
		}
		i = n - 1
	}
	if r.sections[i].rx == 0 {
		return rimSection{}, fmt.Errorf("rim %q collapses to a zero-radius point; select a row with positive radius", selector)
	}
	return r.sections[i], nil
}

func rimChordFraction(lower, angle, upper float64) float64 {
	a := math.Sin((angle - lower) * radians)
	b := math.Sin((upper - angle) * radians)
	return a / (a + b)
}

// RimPoint returns a point on an emitted polygon edge, using the angular
// coordinate of the builder. row:N indexes the one-based authored sections.
// For an elliptical loft the angular coordinate is measured on the unit circle
// before the X and Y radii are applied (the same convention as angle paint).
func (o Object) RimPoint(selector string, degrees float64) (Vec, error) {
	if o.Mesh == nil || o.Mesh.Unpainted().rims == nil {
		return Vec{}, fmt.Errorf("rim requires a lathe or loft")
	}
	r := o.Mesh.Unpainted().rims
	s, err := r.section(selector)
	if err != nil {
		return Vec{}, err
	}
	if !representable(degrees) {
		return Vec{}, fmt.Errorf("rim needs a finite angle")
	}
	start, end := r.angles[0], r.angles[len(r.angles)-1]
	angle := degrees
	if angle < start || angle > end {
		offset := math.Mod(degrees-start, 360)
		if offset < 0 {
			offset += 360
		}
		angle = start + offset
	}
	if angle > end {
		return Vec{}, fmt.Errorf("angle %g is outside the retained rim from %g to %g degrees", degrees, start, end)
	}
	vertex := func(a float64) Vec {
		if r.lathe {
			sin, cos := math.Sincos(a * radians)
			return Vec{s.rx * sin, s.axis, s.rx * cos}
		}
		sin, cos := math.Sincos(math.Mod(a, 360) * radians)
		return Vec{s.rx * cos, s.ry * sin, s.axis}
	}
	i, exact := slices.BinarySearch(r.angles, angle)
	if exact {
		return o.surfacePoint(vertex(r.angles[i]))
	}
	lower, upper := r.angles[i-1], r.angles[i]
	t := rimChordFraction(lower, angle, upper)
	return o.surfacePoint(vertex(lower).mul(1 - t).add(vertex(upper).mul(t)))
}
