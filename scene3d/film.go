// A Film carries the evaluated geometry and cameras that an offline renderer
// needs. The world remains the authority for motion, including camera follow.
package scene3d

import (
	"fmt"
	"image/color"
	"math"
	"slices"
)

// Film describes one 3D pass at the requested output resolution. Position,
// scale and camera bases use the native right-handed, Y-up coordinate system.
// Color strings are six sRGB hex digits. Light points toward the key light.
type Film struct {
	Name                           string
	Width, Height, FPS, FrameCount int
	Light                          [3]float64
	Background                     string
	Lighting                       string                `json:",omitempty"`
	DaylightLighting               *FilmDaylightLighting `json:",omitempty"`
	AreaLights                     []FilmAreaLight       `json:",omitempty"`
	Meshes                         []FilmMesh
	Objects                        []FilmObject
	Camera                         []FilmCamera
}

// FilmAreaLight lists direct receivers by Film.Objects index. Nil lights all
// geometry, while a linked selection containing no renderable mesh stays empty.
type FilmAreaLight struct {
	Name, Color          string
	At                   [3]float64
	Width, Height, Power float64
	Targets              [][3]float64
	Only                 []int
}

// FilmDaylightLighting uses the same six-digit sRGB encoding as FilmObject.
// An absent color keeps the preset emitter. Intensities may explicitly be zero.
type FilmDaylightLighting struct {
	SunColor, SkyColor         string `json:",omitempty"`
	SunIntensity, SkyIntensity float64
}

// FilmMesh stores indexed triangles in object space. Positions, normals and
// UVs share an index. Multiple objects can reference the same immutable mesh.
type FilmMesh struct {
	Positions, Normals [][3]float64
	UVs                [][2]float64
	Triangles          [][3]int
}

// FilmPose contains the world origin followed by the three basis columns.
// A mirrored placement has a negative determinant.
type FilmPose [4][3]float64

// FilmObject carries instance scale (including enclosing placements) separately
// from rigid motion. Static objects have one pose, moving objects one per frame.
type FilmObject struct {
	Path, Label, Color, MaterialFile, MaterialName, Finish string
	Mesh                                                   int
	Scale                                                  [3]float64
	Poses                                                  []FilmPose
}

// FilmCamera uses the native camera's vertical field of view in degrees.
type FilmCamera struct {
	Eye, Right, Up, Forward    [3]float64
	VerticalFOV, FocusDistance float64
}

func filmXYZ(v Vec) [3]float64 { return [3]float64{v.X, v.Y, v.Z} }

func filmColor(c color.RGBA) string { return fmt.Sprintf("%02X%02X%02X", c.R, c.G, c.B) }

// Film evaluates the world at the caller's scene-local times, in output order.
// Pass the actual timeline samples so transitions between scenes with fractional
// frame lengths use the same clock as Draw. Time is frozen/quantized by the world.
// Trails, procedural textures and image maps need the native renderer. Renderers
// can composite DrawCallouts and the stage's counters over evaluated geometry.
func (w *World) Film(name string, width, height, fps int, times []float64) (*Film, error) {
	if err := w.validate(); err != nil {
		return nil, err
	}
	if width < 1 || height < 1 || fps < 1 || len(times) == 0 {
		return nil, fmt.Errorf("film needs positive dimensions, frame rate and at least one frame time")
	}
	paths, err := w.filmPaths()
	if err != nil {
		return nil, err
	}
	f := &Film{
		Name: name, Width: width, Height: height, FPS: fps, FrameCount: len(times),
		Light: filmXYZ(w.Light.unit()), Background: filmColor(w.Background),
		Meshes: make([]FilmMesh, 0), Objects: make([]FilmObject, 0, len(w.Objects)),
		Camera: make([]FilmCamera, len(times)),
	}
	if w.Style == Daylight {
		f.Lighting = "daylight"
		if d := w.DaylightLighting; d != nil {
			l := &FilmDaylightLighting{SunIntensity: d.SunIntensity, SkyIntensity: d.SkyIntensity}
			if d.SunColor.A != 0 {
				l.SunColor = filmColor(d.SunColor)
			}
			if d.SkyColor.A != 0 {
				l.SkyColor = filmColor(d.SkyColor)
			}
			f.DaylightLighting = l
		}
	}
	// Camera follow adds the same offset to the target and eye. Orbit rotates
	// about the target. Both preserve this authored focus distance.
	offset := w.Camera.Eye.sub(w.Camera.Target)
	focus := math.Sqrt(offset.dot(offset))
	poseTimes := make([]float64, len(times))
	for i, t := range times {
		if t < 0 || !representable(t) {
			return nil, fmt.Errorf("frame %d needs a finite, nonnegative scene time", i)
		}
		poseTimes[i] = w.PoseTime(t)
		v := w.view(width, height, poseTimes[i])
		f.Camera[i] = FilmCamera{filmXYZ(v.eye), filmXYZ(v.right), filmXYZ(v.up), filmXYZ(v.forward), w.Camera.FOV, focus}
	}
	bounds := LayoutProjector{local: make(map[*Mesh]box3)}
	for _, l := range w.AreaLights {
		lamp := FilmAreaLight{Name: l.Name, At: filmXYZ(l.At), Color: filmColor(l.Color), Width: l.Width, Height: l.Height, Power: l.Power}
		if len(l.Only) > 0 {
			lamp.Only = []int{}
		}
		for _, t := range poseTimes {
			target, err := l.target(w, t, &bounds)
			if err != nil {
				return nil, err
			}
			if target == l.At {
				return nil, fmt.Errorf("area light %q coincides with its aim at %.3fs", l.Name, t)
			}
			lamp.Targets = append(lamp.Targets, filmXYZ(target))
		}
		if slices.IndexFunc(lamp.Targets, func(p [3]float64) bool { return p != lamp.Targets[0] }) < 0 {
			lamp.Targets = lamp.Targets[:1]
		}
		f.AreaLights = append(f.AreaLights, lamp)
	}
	meshIDs := make(map[*Mesh]int)
	for i := range w.Objects {
		o := &w.Objects[i]
		switch {
		case o.Trail > 0:
			return nil, fmt.Errorf("%s has a motion trail, which requires the native renderer", paths[i])
		case o.BaseColorTexture != nil:
			return nil, fmt.Errorf("%s has an image texture, which requires the native renderer", paths[i])
		case o.Texture != Solid:
			return nil, fmt.Errorf("%s has a procedural texture, which requires the native renderer", paths[i])
		}
		mesh := o.Mesh
		if len(mesh.faces) == 0 {
			continue
		}
		id, seen := meshIDs[mesh]
		if !seen {
			id = len(f.Meshes)
			meshIDs[mesh] = id
			m := FilmMesh{
				Positions: make([][3]float64, len(mesh.vertices)), Normals: make([][3]float64, len(mesh.vertices)),
				UVs: make([][2]float64, len(mesh.vertices)), Triangles: slices.Clone(mesh.faces),
			}
			for i, vertex := range mesh.vertices {
				m.Positions[i] = filmXYZ(vertex.Position)
				m.Normals[i] = filmXYZ(vertex.Normal)
				m.UVs[i] = [2]float64{vertex.U, vertex.V}
			}
			f.Meshes = append(f.Meshes, m)
		}
		for j := range w.AreaLights {
			if l := &w.AreaLights[j]; len(l.Only) > 0 && l.includes(i) {
				f.AreaLights[j].Only = append(f.AreaLights[j].Only, len(f.Objects))
			}
		}
		f.Objects = append(f.Objects, FilmObject{
			Path: paths[i], Label: o.Inspect, Color: filmColor(o.Color), Mesh: id, Scale: filmXYZ(o.Scale),
			MaterialFile: o.MaterialFile, MaterialName: o.MaterialName, Finish: o.Finish,
			Poses: o.filmPoses(poseTimes, w.Gravity),
		})
	}
	return f, nil
}

func (o *Object) filmPoses(times []float64, gravity float64) []FilmPose {
	at, axes := o.pose(times[0], gravity)
	initial := FilmPose{filmXYZ(at), filmXYZ(axes.x), filmXYZ(axes.y), filmXYZ(axes.z)}
	poses := []FilmPose{initial}
	for i := 1; i < len(times); i++ {
		at, axes := o.pose(times[i], gravity)
		pose := FilmPose{filmXYZ(at), filmXYZ(axes.x), filmXYZ(axes.y), filmXYZ(axes.z)}
		if len(poses) == 1 {
			if pose == initial {
				continue
			}
			poses = make([]FilmPose, len(times))
			for k := range i {
				poses[k] = initial
			}
		}
		poses[i] = pose
	}
	return poses
}

func (w *World) filmPaths() ([]string, error) {
	paths := make([]string, len(w.Objects))
	if len(w.Layout) == 0 {
		for i := range paths {
			paths[i] = fmt.Sprintf("3d/object-%d", i+1)
		}
		return paths, nil
	}
	var visit func([]LayoutNode, string, []string) error
	visit = func(nodes []LayoutNode, parent string, dest []string) error {
		count := 0
		for slot := range layoutSlots(nodes, parent) {
			n := slot.node
			if n.ObjectCount < 0 || n.ObjectCount > len(dest)-count {
				return fmt.Errorf("layout %s has an invalid draw range", slot.meta.ID)
			}
			span := dest[count : count+n.ObjectCount]
			count += len(span)
			if len(n.Children) > 0 {
				if err := visit(n.Children, slot.meta.ID, span); err != nil {
					return err
				}
			} else {
				for i := range span {
					span[i] = slot.meta.ID
				}
			}
		}
		if count != len(dest) {
			return fmt.Errorf("layout %s accounts for %d of %d draw objects", parent, count, len(dest))
		}
		return nil
	}
	return paths, visit(w.Layout, "3d", paths)
}
