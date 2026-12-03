package main

import (
	"bytes"
	"encoding/json"
	"image/color"
	"image/png"
	"math"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/internal/app"
)

type focusTestObject struct {
	app.InspectionObject
	Position *screenPosition `json:"position"`
}

type focusTestReport struct {
	Screen screenInfo    `json:"screen"`
	Guides inspectGuides `json:"guides"`
	Frames []struct {
		Frame   int               `json:"frame"`
		Scene   string            `json:"scene"`
		ASCII   []string          `json:"ascii"`
		Objects []focusTestObject `json:"objects"`
	} `json:"frames"`
}

func inspectSubDemo(t *testing.T, wantStatus int, args ...string) focusTestReport {
	t.Helper()
	var output, errs bytes.Buffer
	args = append([]string{"--json"}, args...)
	args = append(args, filepath.Join("..", "..", "examples", "submersible-variants.reel"))
	if status := inspect(args, &output, &errs); status != wantStatus {
		t.Fatalf("%v: status %d, wanted %d: %s", args, status, wantStatus, errs.String())
	}
	if wantStatus == 1 && !strings.Contains(errs.String(), "no scene object") {
		t.Fatalf("wrong failure: %s", errs.String())
	}
	var report focusTestReport
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatalf("invalid JSON: %v: %s", err, output.Bytes())
	}
	return report
}

func TestInspectFocusCountsPlacedBoltsAndDrillsIntoOneAssembly(t *testing.T) {
	report := inspectSubDemo(t, 0, "--at", "4", "--focus", "porthole")
	if report.Screen != (screenInfo{1920, 1080, "16:9", "top-left", "right", "down"}) || len(report.Frames) != 1 {
		t.Fatalf("unexpected viewport or samples: %+v", report)
	}
	f := report.Frames[0]
	if f.Frame != 120 || f.Scene != "side-portholes" || len(f.Objects) != 2 {
		t.Fatalf("expected only the two ports in the close-up: %+v", f)
	}
	left := "3d/inspection-port-1/porthole-1"
	right := "3d/inspection-port-2/porthole-1"
	want := []struct {
		path       string
		bolts      int
		centerPctX float64
	}{{left, 4, 25}, {right, 12, 75}}
	for i, port := range f.Objects {
		expected := want[i]
		if port.ID != expected.path || port.Label != "porthole" || port.Layer != "3d" || port.Visibility != "in-frame" {
			t.Fatalf("unexpected result: %+v", port)
		}
		bolts := 0
		for _, item := range port.Contents {
			if item.Label == "bolt" && item.Kind == "cylinder" {
				bolts += item.Count
			}
		}
		if bolts != expected.bolts || len(port.Children) != 1 || port.Children[0].ID != expected.path+"/radial-1" {
			t.Fatalf("can't locate bolt pattern in %+v", port)
		}
		if port.Position == nil || port.Position.CenterPX.Y != 540 || math.Abs(port.Position.CenterPct.X-expected.centerPctX) > 1 {
			t.Fatalf("unexpected center: %+v", port.Position)
		}
	}
	// Follow a path returned by the report, then confirm the pattern's count
	// independently from the addressed bolt primitives.
	boltRing := f.Objects[1].Children[0].ID
	ring := inspectSubDemo(t, 0, "--at", "4", "--focus", boltRing).Frames[0].Objects
	if len(ring) != 1 || ring[0].ID != boltRing || len(ring[0].Contents) != 1 || ring[0].Contents[0].Label != "bolt" || ring[0].Contents[0].Count != 12 {
		t.Fatalf("wrong scope: %+v", ring)
	}
	leaves := inspectSubDemo(t, 0, "--at", "4", "--focus", "bolt").Frames[0].Objects
	seen := map[string]bool{}
	perParent := map[string]int{}
	for _, bolt := range leaves {
		if seen[bolt.ID] || bolt.Label != "bolt" || bolt.Kind != "cylinder" || bolt.Position == nil || len(bolt.Contents) != 0 {
			t.Fatalf("expected unique located bolt primitive: %+v", bolt)
		}
		seen[bolt.ID] = true
		perParent[path.Dir(bolt.ID)]++
	}
	if len(leaves) != 16 || perParent[left+"/radial-1"] != 4 || perParent[boltRing] != 12 {
		t.Fatalf("incorrect placed bolt counts: %v", perParent)
	}
}

func TestInspectFocusTextKeepsOnlyMatchingGeometry(t *testing.T) {
	var out, errs bytes.Buffer
	// At six seconds a caption spelling out both counts is visible in the draft.
	// The focused text must obtain the counts without including that caption.
	args := []string{"--at", "6", "--ascii=false", "--focus", "porthole", filepath.Join("..", "..", "examples", "submersible-variants.reel")}
	if status := inspect(args, &out, &errs); status != 0 {
		t.Fatal(errs.String())
	}
	text := out.String()
	for _, evidence := range []string{`"bolt"(cylinder)=4`, `"bolt"(cylinder)=12`, "origin=top-left", "+x=right +y=down", "px(x,y,w,h)=", "center="} {
		if !strings.Contains(text, evidence) {
			t.Errorf("missing %q from focused output: %s", evidence, text)
		}
	}
	if strings.Contains(text, "Orange hull") || strings.Contains(text, "3d/nereid") {
		t.Fatalf("focused output leaked unrelated scene objects: %s", text)
	}
}

func TestInspectFocusGuidedSheetAndMissingFrames(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "guide.png")
	report := inspectSubDemo(t, 0, "--focus", "inspection-port", "--from", "2", "--to", "8", "--every-frames", "60",
		"--position", "--guides", "square,golden", "--ascii", "--sheet", dst, "--thumb-width", "160")
	if len(report.Frames) != 4 || len(report.Guides) != 2 || report.Guides[0].Rectangles[0].Left != 21.875 {
		t.Fatalf("unexpected composition geometry or samples: %+v", report)
	}
	for i, f := range report.Frames {
		if f.Frame != 60*(i+1) || len(f.Objects) != []int{0, 2, 2, 0}[i] || !strings.Contains(strings.Join(f.ASCII, ""), ":") {
			t.Fatalf("wrong focus or guide at frame %d: %+v", f.Frame, f)
		}
	}
	before, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	sheet, err := png.Decode(bytes.NewReader(before))
	if err != nil {
		t.Fatal(err)
	}
	// Check the guided pixels in the first (no match) and second (match)
	// 160x90 tiles, with 6 px gutters. Focus has no effect on guide placement.
	for _, x := range []int{6, 172} {
		if got := color.RGBAModel.Convert(sheet.At(x+35, 6+2)); got != (color.RGBA{248, 132, 223, 255}) {
			t.Fatalf("missing square crop at %d: %v", x+35, got)
		}
	}
	b := report.Frames[1].Objects[0].Bounds
	cornerX, cornerY := 172+int(math.Floor(b.X*1.6)), 6+int(math.Floor(b.Y*.9))
	if got := color.RGBAModel.Convert(sheet.At(cornerX, cornerY)); got != (color.RGBA{20, 235, 218, 255}) {
		t.Fatalf("missing focused corner at (%d,%d): %v", cornerX, cornerY, got)
	}
	miss := inspectSubDemo(t, 1, "--focus", "missing-part", "--at", "4", "--sheet", dst)
	if len(miss.Frames) != 1 || len(miss.Frames[0].Objects) != 0 {
		t.Fatalf("wrong empty focus response: %+v", miss)
	}
	after, err := os.ReadFile(dst)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("unmatched focus replaced the existing preview", err)
	}
}

func TestInspectFocusUsesInstanceReferencesAndPreservesLayoutIDs(t *testing.T) {
	file := filepath.Join(t.TempDir(), "alias.reel")
	source := `video "Gauges"
part needle
  sphere
part gauge
  use needle as=hand
part legacy as=default
  box
scene demo 1s
  world
    use gauge as=left
    use gauge as=right
    use gauge
    use legacy as=plain
    camera follow=right.hand`
	if err := os.WriteFile(file, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		selector string
		ids      []string
	}{
		{"right", []string{"3d/gauge-2"}},
		{"right.hand", []string{"3d/gauge-2/needle-1"}},
		{"left.hand", []string{"3d/gauge-1/needle-1"}},
		{"needle", []string{"3d/gauge-1/needle-1", "3d/gauge-2/needle-1", "3d/gauge-3/needle-1"}},
		{"3d/gauge-3/needle-1", []string{"3d/gauge-3/needle-1"}},
		{"hand", nil}, {"plain", nil}, {"left.", nil},
	} {
		t.Run(tc.selector, func(t *testing.T) {
			var out, errs bytes.Buffer
			status := inspect([]string{"--at", "0", "--focus", tc.selector, "--json", file}, &out, &errs)
			if len(tc.ids) == 0 {
				if status != 1 || !strings.Contains(errs.String(), "no scene object matches") {
					t.Fatalf("expected no match, got %d: %s", status, &errs)
				}
				return
			}
			if status != 0 {
				t.Fatalf("status %d: %s", status, &errs)
			}
			var report focusTestReport
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatal(err)
			}
			if len(report.Frames) != 1 || len(report.Frames[0].Objects) != len(tc.ids) {
				t.Fatalf("unexpected frames: %+v", report.Frames)
			}
			for i, obj := range report.Frames[0].Objects {
				if obj.ID != tc.ids[i] || (obj.Label != "gauge" && obj.Label != "needle") {
					t.Errorf("unexpected group %q with label %q", obj.ID, obj.Label)
				}
			}
		})
	}
}

func TestInspectFocusAcceptsLiveStageCameraTarget(t *testing.T) {
	file := filepath.Join("..", "..", "examples", "references", "layout-follow.reel")
	for _, focus := range []string{"#parcel", "2d/#parcel"} {
		var out, errs bytes.Buffer
		status := inspect([]string{"--from", "1", "--to", "3", "--every-frames", "15", "--focus", focus, "--json", file}, &out, &errs)
		if status != 0 {
			t.Fatalf("focus %s: %s", focus, &errs)
		}
		var report focusTestReport
		if err := json.Unmarshal(out.Bytes(), &report); err != nil || len(report.Frames) != 5 {
			t.Fatalf("invalid samples: %v", err)
		}
		for _, frame := range report.Frames {
			if len(frame.Objects) != 1 || frame.Objects[0].ID != "2d/#parcel" {
				t.Fatalf("frame %d selected %+v", frame.Frame, frame.Objects)
			}
			b := frame.Objects[0].Bounds
			if math.Abs(b.X+b.W/2-50) > .01 {
				t.Fatalf("frame %d parcel drifted horizontally: %+v", frame.Frame, b)
			}
		}
	}
}
