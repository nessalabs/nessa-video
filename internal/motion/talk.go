package motion

import (
	"fmt"
	"strings"

	"github.com/nessalabs/nessa-video/internal/markup"
	"github.com/nessalabs/nessa-video/internal/movement"
	"github.com/nessalabs/nessa-video/internal/voice"
	"github.com/nessalabs/nessa-video/scene3d"
)

// Bind after planning, so pauses, speech overrides and measured word times
// agree with the narration mix. A later voice pass gets a fresh world.
func (sp *ScenePlan) bindSpeech(tm Timings) error {
	if sp.Scene.TalkEmotion == "" || sp.Scene.World == nil {
		return nil
	}
	if len(sp.captions) == 0 {
		return fmt.Errorf("human.talk needs a say line in the scene")
	}
	if !(sp.Dur > 0 && sp.Dur <= 120) {
		return fmt.Errorf("human.talk needs a scene up to 120 seconds long")
	}
	var words []movement.SpeechWord
	for _, line := range sp.captions {
		if len(line.Said) > 0 {
			for _, w := range line.Said {
				words = append(words, movement.SpeechWord{Text: w.Text, Start: line.Start + w.Start, End: line.Start + w.End})
			}
			continue
		}
		text := markup.Strip(sp.Scene.Steps[line.Step].Spoken())
		duration := line.Speech
		if duration <= 0 {
			duration = float64(len(strings.Fields(text))) / tm.WordsPerSec
		}
		for _, w := range voice.EstimateWords(text, duration) {
			words = append(words, movement.SpeechWord{Text: w.Text, Start: line.Start + w.Start, End: line.Start + w.End})
		}
	}
	tracks := map[string][]scene3d.PoseKey{}
	for role, keys := range movement.Talk(words, sp.Scene.TalkEmotion, sp.Dur) {
		poses := make([]scene3d.PoseKey, len(keys))
		for i, k := range keys {
			poses[i] = scene3d.PoseKey{Seconds: k.Time, At: scene3d.Vec{X: k.X, Y: k.Y, Z: k.Z}, Rotate: scene3d.Vec{X: k.Pitch, Y: k.Yaw, Z: k.Roll}}
		}
		tracks[role] = poses
	}
	world, err := sp.Scene.World.WithPoseTracks(tracks)
	if err != nil {
		return err
	}
	scene := *sp.Scene
	scene.World = world
	sp.Scene = &scene
	return nil
}
