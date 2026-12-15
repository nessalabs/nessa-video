package app

import (
	"fmt"
	"image"
	"math"

	"github.com/nessalabs/nessa-video/scene3d"
)

type VisualMeasurements struct {
	Dark   float64 `json:"dark_fraction"`
	Bright float64 `json:"bright_fraction"`
	Edges  float64 `json:"edge_fraction"`
	Sky    float64 `json:"sky_fraction"`
}

// Each skyline sample is the lowest blue-sky run in a vertical strip,
// expressed as a fraction of frame height. Comparing strips also catches
// shifted silhouettes when both views have the same amount of sky.
type skyline [16]float64

type Feedback struct {
	Timeline      *image.RGBA         `json:"-"`
	SkylineError  *float64            `json:"skyline_mean_absolute_error,omitempty"`
	Materials     int                 `json:"material_variants"`
	Unsupported   []int               `json:"unsupported_lines,omitempty"`
	Penetration   [][2]int            `json:"overlap_lines,omitempty"`
	Image         *VisualMeasurements `json:"image,omitempty"`
	Reference     *VisualMeasurements `json:"reference,omitempty"`
	TemporalDelta []float64           `json:"adjacent_frame_delta,omitempty"`
}

// VisualStats estimates contrast and visible detail at a fixed sampling scale.
// A blue upper-region heuristic measures sky, not semantic segmentation.
func VisualStats(img image.Image) VisualMeasurements {
	stats, _ := measureView(img)
	return stats
}
func measureView(img image.Image) (VisualMeasurements, skyline) {
	var line skyline
	var run, lastSky [192]int
	b := img.Bounds()
	var m VisualMeasurements
	var prev [192]int
	for y := range 108 {
		left := 0
		for x := range 192 {
			r, g, bv, _ := img.At(b.Min.X+b.Dx()*x/192, b.Min.Y+b.Dy()*y/108).RGBA()
			v := int((r*54 + g*183 + bv*19) >> 16)
			if v < 14 {
				m.Dark++
			}
			if v > 244 {
				m.Bright++
			}
			if y < 72 && bv > r+6000 && bv > g && g > r {
				m.Sky++
				run[x]++
				if run[x] >= 3 {
					lastSky[x] = y + 1
				}
			} else {
				run[x] = 0
			}
			if x > 0 && absDiff(v, left) > 32 || y > 0 && absDiff(v, prev[x]) > 32 {
				m.Edges++
			}
			left = v
			prev[x] = v
		}
	}
	for x, h := range lastSky {
		line[x/12] += float64(h) / (108 * 12)
	}
	const n = 192 * 108
	return VisualMeasurements{m.Dark / n, m.Bright / n, m.Edges / n, m.Sky / n}, line
}
func absDiff(a, b int) int { return max(a-b, b-a) }
func frameDelta(a, b *image.RGBA) float64 {
	var sum float64
	for y := 0; y < a.Rect.Dy(); y += 3 {
		for x := 0; x < a.Rect.Dx(); x += 3 {
			p, q := a.RGBAAt(x, y), b.RGBAAt(x, y)
			sum += float64(absDiff(int(p.R), int(q.R)) + absDiff(int(p.G), int(q.G)) + absDiff(int(p.B), int(q.B)))
		}
	}
	return sum / (255 * 3 * math.Ceil(float64(a.Rect.Dx())/3) * math.Ceil(float64(a.Rect.Dy())/3))
}

func (a *WorldAudit) inspectWorld(w *scene3d.World, t float64, img *image.RGBA, ref image.Image) {
	f := &Feedback{}
	a.Feedback = f
	warn := func(s string, args ...any) { a.Warnings = append(a.Warnings, fmt.Sprintf(s, args...)) }
	contacts := w.Contacts(t)
	for _, i := range contacts.Floating {
		f.Unsupported = append(f.Unsupported, w.Objects[i].SourceLine)
	}
	for _, pair := range contacts.Intersections {
		f.Penetration = append(f.Penetration, [2]int{w.Objects[pair[0]].SourceLine, w.Objects[pair[1]].SourceLine})
	}
	if contacts.Limited {
		warn("Contact scan reached the pair limit. Isolate a smaller assembly before checking support.")
	}
	if len(contacts.Floating) > 0 {
		warn("%s has no chain of touching bounds to ground at Y=0. Check the base or place it on a named support.", auditID(w, contacts.Floating[0]))
	}
	if len(contacts.Intersections) > 0 {
		pair := contacts.Intersections[0]
		warn("%s and %s overlap by over 60%% of the smaller box. Check inset depths and remove unintended duplicate solids.", auditID(w, pair[0]), auditID(w, pair[1]))
	}
	materials := map[[5]int]bool{}
	for _, o := range w.Objects {
		c := o.Color
		materials[[5]int{int(o.Surface), int(o.Texture), int(c.R), int(c.G), int(c.B)}] = true
	}
	f.Materials = len(materials)
	if f.Materials == 1 && len(w.Objects) > 20 {
		warn("One base paint across %d objects. Check surface assignments for timber, masonry and trim.", len(w.Objects))
	}
	if img == nil {
		return
	}
	m, rendered := measureView(img)
	f.Image = &m
	if m.Dark > .22 {
		warn("%.0f%% very dark samples. Check shadow detail or increase ambient-power.", 100*m.Dark)
	}
	if m.Bright > .25 {
		warn("%.0f%% near-white samples. Check highlights or lower exposure.", 100*m.Bright)
	}
	if m.Edges < .012 {
		warn("Few contrasting edges. Verify camera coverage and foreground detail.")
	}
	if ref == nil {
		return
	}
	target, reference := measureView(ref)
	f.Reference = &target
	if m.Sky > .02 && target.Sky > .02 {
		var delta float64
		for i, h := range rendered {
			delta += math.Abs(h-reference[i]) / float64(len(rendered))
		}
		f.SkylineError = &delta
		if delta > .12 {
			warn("Estimated skyline differs by %.0f%% of frame height. Check the camera pitch and roof heights against a matched view.", 100*delta)
		}
	}
	if m.Edges < target.Edges*.6 {
		warn("Edge density is below 60%% of the reference. Check carving, joinery and paving at matching scale.")
	}
	if math.Abs(m.Sky-target.Sky) > .14 {
		warn("Blue-sky coverage differs from the reference by %.0f percentage points. Compare roof silhouettes and framing.", 100*math.Abs(m.Sky-target.Sky))
	}
}
