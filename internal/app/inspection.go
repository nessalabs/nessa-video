package app

import (
	"fmt"
	"math"
	"strings"

	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/layout"
	"github.com/nessalabs/nessa-video/internal/motion"
	"github.com/nessalabs/nessa-video/internal/render"
	"github.com/nessalabs/nessa-video/internal/stage"
	"github.com/nessalabs/nessa-video/scene3d"
)

// InspectionBounds is clipped to the viewport and expressed as percentages.
// X and Y start at its top-left corner. An offscreen object has zero area.
type InspectionBounds struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

type InspectionObject struct {
	ID         string                  `json:"id"`
	Kind       string                  `json:"kind"`
	Label      string                  `json:"label"`
	Layer      string                  `json:"layer"`
	Visibility string                  `json:"visibility"`
	Bounds     InspectionBounds        `json:"bounds"`
	Contents   []scene3d.InstanceCount `json:"contents,omitempty"`
	Children   []scene3d.LayoutGroup   `json:"children,omitempty"`
}

type InspectionFrame struct {
	Callouts   []scene3d.CalloutTip `json:"callouts,omitempty"`
	CameraFOV  float64              `json:"-"` // vertical field of view for 3D framing suggestions
	Time       float64              `json:"time"`
	SceneTime  float64              `json:"scene_time"`
	SceneStart float64              `json:"-"` // timeline identity even when two shots share a name
	Scene      string               `json:"scene"`
	Objects    []InspectionObject   `json:"objects"`
}

// Inspector samples a resolved plan without drawing images or encoding video.
// A single inspector can query any number of times, including out of order.
type Inspector struct {
	Width, Height, FPS, FrameCount int
	Duration                       float64
	plan                           *motion.Plan
	stage                          *stage.Stage
	layouts                        map[*c.Scene]layout.Result
	elementIDs                     map[*c.Element]string
	projector                      scene3d.LayoutProjector
}

func NewInspector(rep CheckReport, measure layout.Measurer) (*Inspector, error) {
	if !rep.OK || rep.video == nil || rep.plan == nil || len(rep.plan.Scenes) == 0 {
		return nil, fmt.Errorf("layout inspection needs a valid script with a scene")
	}
	if measure == nil {
		return nil, fmt.Errorf("layout inspection needs a text measurer")
	}
	v := rep.video
	st := &stage.Stage{Tokens: v.Tokens, Measure: measure, W: v.Width, H: v.Height}
	i := &Inspector{Width: v.Width, Height: v.Height, FPS: v.FPS, FrameCount: frameCount(rep.plan.Total, v.FPS), Duration: rep.plan.Total,
		plan: rep.plan, stage: st, layouts: st.Layouts(rep.plan), elementIDs: map[*c.Element]string{}}
	for _, sc := range v.Scenes {
		counts := map[string]int{}
		sc.Root.Walk(func(e *c.Element) {
			kind := e.Kind()
			counts[kind]++
			switch {
			case e.ID() != "":
				i.elementIDs[e] = "2d/#" + e.ID()
			default:
				i.elementIDs[e] = fmt.Sprintf("2d/%s-%d", kind, counts[kind])
			}
		})
	}
	return i, nil
}

func (i *Inspector) At(seconds float64) (InspectionFrame, error) {
	return i.AtComponent(seconds, "")
}

// AtComponent selects a 3D instance or a 2D layout ID within the current scene.
// An empty selector returns the usual top-level scene layout.
func (i *Inspector) AtComponent(seconds float64, selector string) (InspectionFrame, error) {
	if math.IsNaN(seconds) || seconds < 0 || seconds > i.Duration {
		return InspectionFrame{}, fmt.Errorf("time %g is outside the video (0 to %gs)", seconds, i.Duration)
	}
	sp, t := i.plan.At(seconds)
	out := InspectionFrame{Time: seconds, SceneTime: t, SceneStart: sp.Start, Scene: sp.Scene.Name, Objects: []InspectionObject{}}
	if strings.HasPrefix(selector, "#") {
		selector = "2d/" + selector
	}
	stageID := strings.HasPrefix(selector, "2d/")
	if w := sp.Scene.World; w != nil && !stageID {
		out.CameraFOV = w.Camera.FOV
		var rows []scene3d.ProjectedGroup
		var err error
		if selector == "" {
			out.Callouts = w.CalloutTips(i.Width, i.Height, t)
			rows, err = i.projector.Project(w, i.Width, i.Height, t)
		} else {
			rows, err = i.projector.ProjectComponent(w, i.Width, i.Height, t, selector)
		}
		if err != nil {
			return InspectionFrame{}, err
		}
		for _, row := range rows {
			out.Objects = append(out.Objects, InspectionObject{ID: row.ID, Kind: row.Kind, Layer: "3d", Label: row.Label, Visibility: row.Visibility, Bounds: i.percent(row.X, row.Y, row.W, row.H), Contents: row.Contents, Children: row.Children})
		}
	}
	if selector != "" && !stageID {
		return out, nil
	}
	for _, el := range i.stage.Inspect2D(sp.Scene, i.layouts[sp.Scene], sp.At(t)) {
		id, kind, label := el.ID, el.Kind, el.Label
		if e := el.Element; e != nil {
			id, kind = i.elementIDs[e], e.Kind()
			if label == "" {
				label = e.Text
			}
			if label == "" {
				label = e.Label()
			}
		}
		if stageID && id != selector {
			continue
		}
		bounds, visibility := i.clip(el.Rect)
		if el.Hidden {
			visibility = "hidden"
		}
		out.Objects = append(out.Objects, InspectionObject{ID: id, Kind: kind, Layer: "2d", Label: label, Visibility: visibility, Bounds: bounds})
	}
	return out, nil
}

func (i *Inspector) percent(x, y, w, h float64) InspectionBounds {
	sx, sy := 100/float64(i.Width), 100/float64(i.Height)
	return InspectionBounds{X: x * sx, Y: y * sy, W: w * sx, H: h * sy}
}

func (i *Inspector) clip(r layout.Rect) (InspectionBounds, string) {
	x, y := max(0, r.X), max(0, r.Y)
	right, bottom := min(float64(i.Width), r.X+r.W), min(float64(i.Height), r.Y+r.H)
	if right <= x || bottom <= y {
		return InspectionBounds{}, "offscreen"
	}
	status := "in-frame"
	if x > r.X || y > r.Y || right < r.X+r.W || bottom < r.Y+r.H {
		status = "partial"
	}
	return i.percent(x, y, right-x, bottom-y), status
}

// WorldAt gives inspectors the evaluated shot's world and scene-local seconds.
func (i *Inspector) WorldAt(seconds float64) (*scene3d.World, float64) {
	sp, t := i.plan.At(seconds)
	return sp.Scene.World, t
}

// DisplayFrame prepares the same native display list used by still and video export.
func (i *Inspector) DisplayFrame(seconds float64) (*render.List, string) {
	sp, t := i.plan.At(seconds)
	return i.stage.Frame(sp.Scene, i.layouts[sp.Scene], sp.At(t)), sp.Scene.Name
}
