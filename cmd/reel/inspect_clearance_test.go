package main

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInspectClearanceFindsMaximumSeparationInMiddleOfAnimation(t *testing.T) {
	source := `video "Joint"
  size 320x180 fps 10
part connector
  box
scene joint 2s
  world
    box inspect="Socket"
    use connector as=plug
      pose 0s at=1,0,0
      pose 1s at=1.25,0,0
      pose 1.8s at=1,0,0
`
	file := filepath.Join(t.TempDir(), "joint.reel")
	if err := os.WriteFile(file, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	run := func(args ...string) int {
		out.Reset()
		errs.Reset()
		return inspect(append(args, file), &out, &errs)
	}
	if run("--clearance", "Socket,plug", "--summary", "--json") != 0 {
		t.Fatal(errs.String())
	}
	var result struct {
		Checked int
		Worst   clearanceFrame `json:"worst_gap"`
		Frames  []clearanceFrame
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	m := result.Worst
	if len(result.Frames) != 0 || result.Checked != 20 || m.Frame != 10 || m.Seconds != 1 || math.Abs(m.Gap-.25) > 1e-12 || m.PointA[0] != .5 || m.PointB[0] != .75 {
		t.Fatalf("wrong gap or witnesses: %s", &out)
	}
	if run("--clearance", "Socket,plug", "--at", "0") != 0 || !strings.Contains(out.String(), "gap 0 m") {
		t.Fatalf("%s %s", &out, &errs)
	}
	for _, args := range [][]string{{"--clearance", "box,plug"}, {"--clearance", "connector,plug"}, {"--clearance", "Socket,missing"}, {"--clearance", "Socket"}, {"--clearance", "Socket,plug", "--measure", "Socket,plug"}, {"--clearance", "Socket,plug", "--width", "24"}, {"--clearance", "Socket,plug", "--exposure"}} {
		if run(args...) == 0 || errs.Len() == 0 {
			t.Fatalf("accepted %v", args)
		}
	}
}
