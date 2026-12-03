package scene3d

import "math"

// PoseTime is the scene-local time shared by the apparatus and its readouts.
// Captions continue on the video clock while an experiment is held.
func (w *World) PoseTime(seconds float64) float64 {
	if w.FreezeAt != nil {
		seconds = min(seconds, *w.FreezeAt)
	}
	if w.Cadence == StopMotion {
		seconds = math.Floor(seconds*12) / 12
	}
	return seconds
}
