package resolve

import "testing"

func TestImportedSoundPathsFollowTheirDeclarations(t *testing.T) {
	r := ScriptWith(`import click from "sounds/cues.reel"
video "Cue"
scene s 3s
  box #a
  box #b
  #a -> #b
  click`, moduleFiles(map[string]string{"sounds/cues.reel": `sequence click
  sound "start.wav"
  send #a
    on arrive sound "arrival.wav"
  say "Ready now"
    on "now" sound "finish.wav"`}, nil))
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	steps := r.Video.Scenes[0].Steps
	for i, file := range map[int]string{0: "start.wav", 2: "arrival.wav", 4: "finish.wav"} {
		if steps[i].Sound == nil || steps[i].Sound.Path != "sounds/"+file {
			t.Fatal(steps[i])
		}
	}
}
