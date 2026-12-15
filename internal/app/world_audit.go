package app

import (
	"fmt"
	"math"
	"math/bits"
	"strings"

	"github.com/nessalabs/nessa-video/scene3d"
)

// WorldAudit reports projected top-level bounds, without testing occlusion.
// Hidden placements are excluded. The plan uses world X and Z in metres.
type WorldAudit struct {
	Terrain       []scene3d.TerrainInfo `json:"terrain,omitempty"`
	Cost          GeometryCost          `json:"cost"`
	Feedback      *Feedback             `json:"feedback,omitempty"`
	PoseTime      float64               `json:"pose_time"`
	Eye           scene3d.Vec           `json:"eye"`
	Target        scene3d.Vec           `json:"target"`
	Groups        int                   `json:"groups"`
	InFrame       int                   `json:"in_frame"`
	Partial       int                   `json:"partial"`
	Offscreen     int                   `json:"offscreen"`
	Plan          string                `json:"plan"`
	Warnings      []string              `json:"warnings"`
	Conflicts     []AuditConflict       `json:"conflicts"`
	MoreConflicts bool                  `json:"more_conflicts,omitempty"`
}

type AuditConflict struct {
	A     string  `json:"a"`
	B     string  `json:"b"`
	Axis  string  `json:"axis"`
	Plane float64 `json:"plane_m"`
	Area  float64 `json:"area_m2"`
	LineA int     `json:"line_a,omitempty"`
	LineB int     `json:"line_b,omitempty"`
}

func auditID(w *scene3d.World, i int) string {
	o := &w.Objects[i]
	name := o.Inspect
	if o.LayoutGroup != nil {
		name = strings.TrimSpace(o.LayoutGroup.ID + " " + name)
	}
	if o.SourceLine > 0 {
		name = fmt.Sprintf("%s (line %d)", strings.TrimSpace(name), o.SourceLine)
	}
	return strings.TrimSpace(fmt.Sprintf("3d/mesh-%d %s", i+1, name))
}

type footprint struct{ lo, hi scene3d.Vec }

// AuditWorld samples one shot-local time without rasterizing geometry.
func AuditWorld(w *scene3d.World, width, height int, seconds float64) WorldAudit {
	a := WorldAudit{Warnings: []string{}, Conflicts: []AuditConflict{}}
	warn := func(format string, args ...any) { a.Warnings = append(a.Warnings, fmt.Sprintf(format, args...)) }
	var projector scene3d.LayoutProjector
	rows, err := projector.Project(w, width, height, seconds)
	if err != nil {
		warn("Cannot inspect the shot. %v", err)
		return a
	}
	c := w.WorldCamera(seconds)
	a.PoseTime, a.Eye, a.Target = w.PoseTime(seconds), c.Eye, c.Target
	footprints := make([]footprint, 0, len(w.Objects))
	// Match the projector's first-appearance order even for hidden groups.
	groups := map[*scene3d.LayoutGroup]int{}
	active := make([]bool, len(rows))
	next, inside := 0, 0
	for i := range w.Objects {
		o := &w.Objects[i]
		k, ok := groups[o.LayoutGroup]
		if !ok {
			k = next
			next++
			if o.LayoutGroup != nil {
				groups[o.LayoutGroup] = k
			}
		}
		lo, hi, visible, contains := projector.WorldFootprint(o, a.PoseTime, w.Gravity, c.Eye)
		if !visible {
			continue
		}
		active[k] = true
		footprints = append(footprints, footprint{lo, hi})
		if contains {
			if inside < 2 {
				warn("Camera at (%.2f, %.2f, %.2f) is inside %s. An intentional interior may be fine. If the view is blocked, move the eye outside the solid or adjust this waypoint.", c.Eye.X, c.Eye.Y, c.Eye.Z, auditID(w, i))
			}
			inside++
		}
	}
	a.Plan = auditPlan(footprints, c)
	var examples []string
	var maxArea float64
	for i, row := range rows {
		if !active[i] {
			continue
		}
		a.Groups++
		maxArea = max(maxArea, row.W*row.H)
		switch row.Visibility {
		case "in-frame":
			a.InFrame++
		case "partial":
			a.Partial++
		case "offscreen":
			a.Offscreen++
			if len(examples) < 3 {
				examples = append(examples, row.ID)
			}
		}
	}
	// A large assembly often surrounds the camera intentionally, so a clipped
	// group box says little about framing. Keep counts for inspection.
	assembly := len(footprints) >= 100 && len(footprints) >= 4*a.Groups
	switch {
	case a.Groups == 0:
		warn("No active geometry. Check hidden pose keys and placement times.")
	case a.Offscreen == a.Groups || !assembly && a.Offscreen*2 >= a.Groups:
		warn("%d of %d groups are outside the frame (%s). Aim the target toward the footprint cluster or move the eye back along the viewing direction.", a.Offscreen, a.Groups, strings.Join(examples, ", "))
	case !assembly && a.Partial*2 >= a.Groups:
		warn("%d of %d group bounds cross a frame edge or the near plane. For a wider shot, move the eye back or increase the vertical FOV from %.1f degrees.", a.Partial, a.Groups, c.FOV)
	case maxArea < float64(width)*float64(height)*.01:
		warn("The largest group covers only %.2f%% of the frame by projected bounds. Move closer or reduce the vertical FOV from %.1f degrees.", 100*maxArea/float64(width)/float64(height), c.FOV)
	}
	const limit = 6
	hits := w.SurfaceConflicts(seconds, limit+1)
	a.MoreConflicts = len(hits) > limit
	for _, h := range hits[:min(limit, len(hits))] {
		a.Conflicts = append(a.Conflicts, AuditConflict{auditID(w, h.A), auditID(w, h.B), h.Axis, h.Plane, h.Area, w.Objects[h.A].SourceLine, w.Objects[h.B].SourceLine})
	}
	if len(a.Conflicts) > 0 {
		h := a.Conflicts[0]
		note := ""
		if a.MoreConflicts {
			note = fmt.Sprintf(" Showing only %d conflicts.", limit)
		}
		warn("%s and %s share %.4g m² on the %s face at %.5g m. Buried faces may be harmless. If visible, trim the overlap or remove the duplicate face.%s", h.A, h.B, h.Area, h.Axis, h.Plane, note)
	}
	return a
}

// A difference grid counts overlapping footprints in constant work per object,
// including very large ground slabs. Rows run toward positive Z.
func auditPlan(objects []footprint, c scene3d.Camera) string {
	const cols, rows = 49, 17
	minX, maxX := min(c.Eye.X, c.Target.X), max(c.Eye.X, c.Target.X)
	minZ, maxZ := min(c.Eye.Z, c.Target.Z), max(c.Eye.Z, c.Target.Z)
	for _, o := range objects {
		minX, maxX = min(minX, o.lo.X), max(maxX, o.hi.X)
		minZ, maxZ = min(minZ, o.lo.Z), max(maxZ, o.hi.Z)
	}
	scale := max((maxX-minX)/(cols-3), (maxZ-minZ)/(2*(rows-3)), 1e-9)
	// Large ground planes and distant scenery otherwise hide the whole street.
	focus := max(1, math.Hypot(c.Eye.X-c.Target.X, c.Eye.Z-c.Target.Z))
	local := scale > focus/8
	if local {
		scale = focus / 8
		minX, maxX = c.Eye.X, c.Target.X
		minZ, maxZ = c.Eye.Z, c.Target.Z
	}
	cell := func(v scene3d.Vec) (int, int) {
		x := int(math.Round((v.X-(minX+maxX)/2)/scale)) + cols/2
		z := int(math.Round((v.Z-(minZ+maxZ)/2)/(2*scale))) + rows/2
		return max(0, min(cols-1, x)), max(0, min(rows-1, z))
	}
	var density [rows + 1][cols + 1]int
	for _, o := range objects {
		if local && (o.hi.X < (minX+maxX)*.5-scale*24 || o.lo.X > (minX+maxX)*.5+scale*24 ||
			o.hi.Z < (minZ+maxZ)*.5-scale*16 || o.lo.Z > (minZ+maxZ)*.5+scale*16) {
			continue
		}
		x, z := cell(o.lo)
		u, v := cell(o.hi)
		density[z][x]++
		density[z][u+1]--
		density[v+1][x]--
		density[v+1][u+1]++
	}
	var grid [rows][cols]byte
	for z := range rows {
		n := 0
		for x := range cols {
			n += density[z][x]
			density[z][x] = n
			if z > 0 {
				density[z][x] += density[z-1][x]
			}
			grid[z][x] = " .:+#"[min(4, density[z][x])]
			if local {
				grid[z][x] = " .:~+%#@"[min(7, bits.Len(uint(density[z][x])))]
			}
		}
	}
	x, z := cell(c.Eye)
	u, v := cell(c.Target)
	grid[v][u] = 'T'
	grid[z][x] = 'C'
	dx, dz := c.Target.X-c.Eye.X, c.Target.Z-c.Eye.Z
	direction := "vertical"
	if dx != 0 || dz != 0 {
		i := (int(math.Round(math.Atan2(dz, dx)*4/math.Pi)) + 8) % 8
		direction = [8]string{"+X", "+X +Z", "+Z", "-X +Z", "-X", "-X -Z", "-Z", "+X -Z"}[i]
		ax, az := x+[8]int{1, 1, 0, -1, -1, -1, 0, 1}[i], z+[8]int{0, 1, 1, 1, 0, -1, -1, -1}[i]
		if ax >= 0 && ax < cols && az >= 0 && az < rows && (ax != u || az != v) {
			grid[az][ax] = ">\\v/<\\^/"[i]
		}
	}
	var out strings.Builder
	if local {
		out.WriteString("Camera crop · ")
	}
	fmt.Fprintf(&out, "Top view   +X right, +Z down   %.3g m/column, %.3g m/row\n", scale, 2*scale)
	for _, line := range grid {
		fmt.Fprintf(&out, "|%s|\n", line[:])
	}
	target := "T target"
	if x == u && z == v {
		target = "target in camera cell"
	}
	fmt.Fprintf(&out, "C camera facing %s, %s\n", direction, target)
	if local {
		out.WriteString(". : ~ + % # @ footprints 1 2+ 4+ 8+ 16+ 32+ 64+")
	} else {
		out.WriteString(". : + # footprint counts 1 2 3 4+")
	}
	return out.String()
}
