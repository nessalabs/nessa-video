package app

import (
	"fmt"
	"io"

	"github.com/nessalabs/nessa-video/scene3d"
)

func (r CheckReport) ExportScene(dst io.Writer, name string, seconds float64, glb bool) error {
	if !r.OK || r.video == nil || r.plan == nil {
		return fmt.Errorf("check the script before exporting")
	}
	for _, planned := range r.plan.Scenes {
		s := planned.Scene
		if s.World != nil && (name == "" || name == s.Name) {
			if glb {
				return s.World.ExportGLB(dst, seconds)
			}
			return s.World.ExportInstances(dst, seconds)
		}
	}
	return fmt.Errorf("no matching 3D scene %q", name)
}

func (r CheckReport) CheckSurfaces() map[string][]scene3d.SurfaceConflict {
	result := map[string][]scene3d.SurfaceConflict{}
	if !r.OK || r.video == nil {
		return result
	}
	for _, s := range r.video.Scenes {
		if s.World != nil {
			hits := s.World.SurfaceConflicts(0, 10000)
			if len(hits) > 0 {
				result[s.Name] = hits
			}
		}
	}
	return result
}

// WebView pairs the static snapshot with matching world-space navigation data.
func (r CheckReport) WebView(name string, seconds float64) (map[string]any, error) {
	if r.OK && r.video != nil {
		for _, s := range r.video.Scenes {
			if s.World != nil && (name == "" || s.Name == name) {
				c := s.World.WorldCamera(seconds)
				return map[string]any{"title": r.video.Title, "game": s.World.Game, "eye": c.Eye, "target": c.Target, "terrain": s.World.ReviewTerrain(seconds)}, nil
			}
		}
	}
	return nil, fmt.Errorf("no matching 3D scene %q", name)
}
