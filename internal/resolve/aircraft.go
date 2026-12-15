package resolve

import (
	"github.com/nessalabs/nessa-video/internal/movement"
	"github.com/nessalabs/nessa-video/scene3d"
)

// Rotate in axle space before applying the outer motion. Interpolating the
// angle alone keeps the hub fixed even across multiple full revolutions.
func applyLocalJoint(o scene3d.Object, keys []movement.Key, start float64) (scene3d.Object, error) {
	p := keys[0]
	center, err := scene3d.NewPlacement(av(-p.X, -p.Y, -p.Z), scene3d.Vec{}, 1, "")
	if err != nil {
		return o, err
	}
	o, err = center.Apply(o)
	if err != nil {
		return o, err
	}
	axis, err := scene3d.NewPlacement(av(p.X, p.Y, p.Z), scene3d.Vec{}, 1, "")
	if err != nil {
		return o, err
	}
	poses := make([]scene3d.PoseKey, len(keys))
	for i, k := range keys {
		poses[i] = scene3d.PoseKey{Seconds: start + k.Time, Rotate: av(k.Pitch, k.Yaw, k.Roll)}
	}
	spin, err := axis.WithPoses(poses)
	if err != nil {
		return o, err
	}
	return spin.Apply(o)
}
