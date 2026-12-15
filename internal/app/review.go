package app

import (
	"fmt"
	"image"
	"strings"

	"github.com/nessalabs/nessa-video/internal/resolve"
	"github.com/nessalabs/nessa-video/internal/stage"
	"github.com/nessalabs/nessa-video/scene3d"
	"golang.org/x/image/draw"
)

// ReviewCache belongs to a single watch process with fixed options.
type ReviewCache struct {
	Session resolve.Session
	Shots   map[[32]byte]cachedShot
	Reused  int
}
type cachedShot struct {
	img   *image.RGBA
	audit WorldAudit
	tree  string
}
type ReviewOptions struct {
	Cache                              *ReviewCache
	Reference                          image.Image
	World, Temporal, Geometry, Profile bool
}

func drawThumb(dst *image.RGBA, bounds image.Rectangle, src *image.RGBA) {
	draw.ApproxBiLinear.Scale(dst, bounds, src, src.Bounds(), draw.Src, nil)
}

func previewBytes(img *image.RGBA, a WorldAudit) int {
	var n int
	if img != nil {
		n = len(img.Pix)
	}
	if a.Feedback != nil && a.Feedback.Timeline != nil {
		n += len(a.Feedback.Timeline.Pix)
	}
	return n
}

func (s Stills) Review(rep CheckReport, only string, depth int, emit func(Still, float64, WorldAudit, string) error) error {
	return s.ReviewWith(rep, only, depth, ReviewOptions{}, emit)
}

func (s Stills) ReviewWith(rep CheckReport, only string, depth int, opt ReviewOptions, emit func(Still, float64, WorldAudit, string) error) error {
	next := map[[32]byte]cachedShot{}
	budget := 128 << 20
	if opt.Cache != nil {
		opt.Cache.Reused = 0
	}
	if !rep.OK {
		return fmt.Errorf("script has errors")
	}
	if err := rep.setOutputScale(s.Scale); err != nil {
		return err
	}
	v := rep.video
	st := &stage.Stage{Tokens: v.Tokens, Measure: s.Measure, W: v.Width, H: v.Height}
	found := false
	for i, sp := range rep.plan.Scenes {
		sc := sp.Scene
		if sc.World == nil || only != "" && sc.Name != only {
			continue
		}
		found = true
		t := sp.Dur * .5
		var key [32]byte
		var reusable bool
		if opt.Cache != nil {
			key, reusable = opt.Cache.Session.SceneKey(sc.Name)
			if row, ok := opt.Cache.Shots[key]; ok && reusable {
				opt.Cache.Reused++
				next[key] = row
				budget -= previewBytes(row.img, row.audit)
				if err := emit(Still{Index: i + 1, Scene: sc.Name, Image: row.img}, sp.Start+t, row.audit, row.tree); err != nil {
					return err
				}
				continue
			}
		}
		var img *image.RGBA
		audit := AuditWorld(sc.World, v.Width, v.Height, t)
		if opt.World {
			audit.Terrain = sc.World.ReviewTerrain(t)
			for _, land := range audit.Terrain {
				for _, msg := range []string{land.RouteBlocker, land.VistaBlocker} {
					if msg != "" {
						audit.Warnings = append(audit.Warnings, msg)
					}
				}
			}
		}
		audit.Cost = geometryCost(sc.World, opt.Profile)
		if s.Raster != nil {
			layout := st.Layout(sc)
			draw := func(at float64) (*image.RGBA, error) {
				dest := image.NewRGBA(image.Rect(0, 0, v.Width, v.Height))
				return dest, s.Raster.Rasterize(st.Frame(sc, layout, sp.At(at)), dest)
			}
			var err error
			img, err = draw(t)
			if err != nil {
				return err
			}
			if opt.Profile {
				if err := audit.Cost.profile(s.Raster, st.Frame(sc, layout, sp.At(t))); err != nil {
					return err
				}
			}
			if opt.Geometry || opt.Reference != nil || opt.Temporal {
				audit.inspectWorld(sc.World, t, img, opt.Reference)
			}
			if opt.Temporal && t >= 1/float64(v.FPS) {
				dt := 1 / float64(v.FPS)
				// Sample the shot boundaries too. A camera starting inside a
				// wall can look perfectly clear at the midpoint.
				side := max(v.Width, v.Height, 448)
				width, height := max(1, v.Width*448/side), max(1, v.Height*448/side)
				strip := image.NewRGBA(image.Rect(0, 0, width*3, height))
				for index, at := range []float64{0, t, max(0., sp.Dur-dt)} {
					frame := img
					if index != 1 {
						frame, err = draw(at)
						if err != nil {
							return err
						}
						m := VisualStats(frame)
						if m.Edges < .01 && m.Edges < audit.Feedback.Image.Edges*.3 {
							audit.Warnings = append(audit.Warnings, fmt.Sprintf("Low detail at %.3fs in this shot. Inspect the camera for an obstructed view.", at))
						}
					}
					drawThumb(strip, image.Rect(index*width, 0, (index+1)*width, height), frame)
				}
				audit.Feedback.Timeline = strip
				for _, at := range []float64{t - dt, t + dt} {
					neighbor, err := draw(at)
					if err != nil {
						return err
					}
					audit.Feedback.TemporalDelta = append(audit.Feedback.TemporalDelta, frameDelta(img, neighbor))
				}
				d := audit.Feedback.TemporalDelta
				if max(d[0], d[1]) > .14 || max(d[0], d[1]) > 4*min(d[0], d[1])+.025 {
					audit.Warnings = append(audit.Warnings, "Large or asymmetric frame change near midpoint. Inspect camera keys, cuts and thin overlapping details at adjacent frames.")
				}
			}
		} else if opt.Geometry {
			audit.inspectWorld(sc.World, t, nil, nil)
		}
		tree := outline(sc.World.Layout, depth)
		if reusable && previewBytes(img, audit) <= budget {
			next[key] = cachedShot{img, audit, tree}
			budget -= previewBytes(img, audit)
		}
		if err := emit(Still{Index: i + 1, Scene: sc.Name, Image: img}, sp.Start+t, audit, tree); err != nil {
			return err
		}
	}
	if opt.Cache != nil {
		opt.Cache.Shots = next
	}
	if !found {
		return fmt.Errorf("no matching 3D scene %q", only)
	}
	return nil
}

// Summarize repeated siblings once, preserving their first occurrence.
// The line identifies the authored placement rather than a generated vertex.
func outline(nodes []scene3d.LayoutNode, depth int) string {
	var out strings.Builder
	var walk func([]scene3d.LayoutNode, int)
	lines := 0
	walk = func(nodes []scene3d.LayoutNode, level int) {
		if level >= depth || lines >= 64 {
			return
		}
		type key struct {
			name, label string
			objects     int
		}
		counts := map[key]int{}
		var unique []scene3d.LayoutNode
		for _, n := range nodes {
			k := key{n.Name, n.Label, n.ObjectCount}
			if counts[k] == 0 {
				unique = append(unique, n)
			}
			counts[k]++
		}
		for _, n := range unique {
			if lines >= 64 {
				return
			}
			label := n.Name
			if n.Label != "" && n.Label != n.Name {
				label += " " + n.Label
			}
			count := counts[key{n.Name, n.Label, n.ObjectCount}]
			fmt.Fprintf(&out, "%sL%d  %s ×%d  (%d objects)\n", strings.Repeat("  ", level), n.SourceLine, label, count, count*n.ObjectCount)
			lines++
			walk(n.Children, level+1)
		}
	}
	walk(nodes, 0)
	if lines >= 64 {
		out.WriteString("Tree limited to 64 rows. Use inspect --focus for a specific assembly.\n")
	}
	return out.String()
}
