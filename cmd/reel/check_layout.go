package main

import (
	"fmt"
	"io"
	"math"
	"slices"

	"github.com/nessalabs/nessa-video/internal/app"
	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/render/canvas"
)

type layoutIssue struct {
	Scene   string  `json:"scene"`
	Time    float64 `json:"time"`
	Kind    string  `json:"kind"` // "overlap", "partial", "offscreen"
	Object  string  `json:"object,omitempty"`
	A       string  `json:"a,omitempty"`
	B       string  `json:"b,omitempty"`
	APct    float64 `json:"a_pct,omitempty"`
	BPct    float64 `json:"b_pct,omitempty"`
	Message string  `json:"message"`
}

type checkLayoutReport struct {
	app.CheckReport
	LayoutIssues []layoutIssue `json:"layout_issues"`
}

// checkLayout runs a fast layout pass (text measurement only, no PNG
// rasterization) by sampling each scene near its end and checking for
// overlapping elements and clipped/offscreen 2D elements.
func checkLayout(rep app.CheckReport) ([]layoutIssue, error) {
	issues := []layoutIssue{}
	if !rep.OK || len(rep.Scenes) == 0 {
		return issues, nil
	}
	cv, err := canvas.New()
	if err != nil {
		return nil, err
	}
	insp, err := app.NewInspector(rep, cv)
	if err != nil {
		return nil, err
	}
	screen := inspectScreen(insp.Width, insp.Height)
	for _, sc := range rep.Scenes {
		t := sc.Start + max(0.0, sc.Seconds-0.1)
		if t > insp.Duration {
			t = insp.Duration
		}
		frame, err := insp.At(t)
		if err != nil {
			return nil, err
		}
		roundedT := math.Round(t*10) / 10
		checked := filterLayoutOverlapObjects(frame.Objects)
		for _, pair := range findInspectOverlaps(checked, screen) {
			msg := fmt.Sprintf(
				"layout: scene %q (%.1fs): overlap %s (%g%%) + %s (%g%%) — increase gap= or split scene",
				sc.Name, roundedT, pair.A, pair.APct, pair.B, pair.BPct,
			)
			issues = append(issues, layoutIssue{
				Scene:   sc.Name,
				Time:    roundedT,
				Kind:    "overlap",
				A:       pair.A,
				B:       pair.B,
				APct:    pair.APct,
				BPct:    pair.BPct,
				Message: msg,
			})
		}
		for _, o := range frame.Objects {
			if o.Layer != "2d" || !isLeaf2DKind(o.Kind) {
				continue
			}
			switch o.Visibility {
			case "partial":
				msg := fmt.Sprintf(
					"layout: scene %q (%.1fs): %s is partially clipped offscreen — reduce size, increase margin, or split scene",
					sc.Name, roundedT, o.ID,
				)
				issues = append(issues, layoutIssue{
					Scene:   sc.Name,
					Time:    roundedT,
					Kind:    "partial",
					Object:  o.ID,
					Message: msg,
				})
			case "offscreen":
				msg := fmt.Sprintf(
					"layout: scene %q (%.1fs): %s is offscreen — check placement or split scene",
					sc.Name, roundedT, o.ID,
				)
				issues = append(issues, layoutIssue{
					Scene:   sc.Name,
					Time:    roundedT,
					Kind:    "offscreen",
					Object:  o.ID,
					Message: msg,
				})
			}
		}
	}
	return issues, nil
}

func writeLayoutIssues(out io.Writer, issues []layoutIssue) {
	if len(issues) == 0 {
		fmt.Fprintln(out, "layout: ok")
		return
	}
	for _, issue := range issues {
		fmt.Fprintln(out, issue.Message)
	}
}

func isLeaf2DKind(kind string) bool {
	return kind == "heading" || kind == "subtitle" ||
		slices.Contains(c.Primitives, kind) ||
		slices.Contains(c.Blocks, kind)
}

// filterLayoutOverlapObjects keeps 3D objects and drawn 2D leaf elements while
// dropping 2D layout containers and component wrappers whose bounding boxes
// naturally enclose their children.
func filterLayoutOverlapObjects(objects []app.InspectionObject) []app.InspectionObject {
	leaves := make([]app.InspectionObject, 0, len(objects))
	for _, o := range objects {
		if o.Layer != "2d" {
			leaves = append(leaves, o)
			continue
		}
		if !isLeaf2DKind(o.Kind) || o.Kind == "badge" {
			continue
		}
		leaves = append(leaves, o)
	}
	// A mermaid flowchart emits both the enclosing mermaid container and its
	// child node shapes; skip the mermaid container when child shapes lie inside it.
	out := leaves[:0]
	for _, o := range leaves {
		if o.Layer == "2d" && o.Kind == "mermaid" && containsOther2DLeaf(o, leaves) {
			continue
		}
		out = append(out, o)
	}
	return out
}

func containsOther2DLeaf(parent app.InspectionObject, leaves []app.InspectionObject) bool {
	pb := parent.Bounds
	if pb.W <= 0 || pb.H <= 0 {
		return false
	}
	const eps = 1e-3
	for _, other := range leaves {
		if other.ID == parent.ID || other.Layer != "2d" || other.Kind == "heading" || other.Kind == "subtitle" {
			continue
		}
		ob := other.Bounds
		if ob.W <= 0 || ob.H <= 0 {
			continue
		}
		if ob.X >= pb.X-eps && ob.Y >= pb.Y-eps && ob.X+ob.W <= pb.X+pb.W+eps && ob.Y+ob.H <= pb.Y+pb.H+eps {
			return true
		}
	}
	return false
}
