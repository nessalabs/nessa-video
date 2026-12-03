package scene3d

import (
	"image/color"
	"math"
)

// SwingCount is a labelled pendulum's number of full round trips since release.
type SwingCount struct {
	Label     string
	Color     color.RGBA
	Completed int
}

// SwingCounters samples the enabled pendulum counters in scene order. Counts
// use the rendered pose time, so a held image also holds its count. It is safe
// to seek backwards or sample frames concurrently from an unmodified world.
func (w *World) SwingCounters(seconds float64) []SwingCount {
	t := w.PoseTime(seconds)
	var counts []SwingCount
	for i := range w.Objects {
		o := &w.Objects[i]
		if o.Counter == "" || o.swing == nil {
			continue
		}
		cycles := o.swing.cycles(max(0, t-o.Release), w.Gravity)
		counts = append(counts, SwingCount{
			Label: o.Counter, Color: o.Color, Completed: int(math.Floor(cycles)),
		})
	}
	return counts
}
