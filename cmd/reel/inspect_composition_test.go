package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type compositionTestFrame struct {
	Frame    int             `json:"frame"`
	Crops    []inspectCrop   `json:"crops"`
	Overlaps inspectOverlaps `json:"overlaps"`
	ASCII    []string        `json:"ascii"`
}

func inspectCompositionFrame(t *testing.T, file string, args ...string) compositionTestFrame {
	t.Helper()
	var out, errs bytes.Buffer
	args = append(append([]string{"--json"}, args...), file)
	if code := inspect(args, &out, &errs); code != 0 {
		t.Fatalf("%v: %s", args, errs.String())
	}
	var report struct {
		Frames []compositionTestFrame `json:"frames"`
	}
	if err := json.Unmarshal(out.Bytes(), &report); err != nil || len(report.Frames) != 1 {
		t.Fatalf("expected one sampled frame: %s (%v)", out.String(), err)
	}
	return report.Frames[0]
}

func TestInspectCompositionReframesBothPortholesAtFourSeconds(t *testing.T) {
	const left = "3d/inspection-port-1/porthole-1"
	const right = "3d/inspection-port-2/porthole-1"
	for _, example := range []string{"submersible-variants.reel", "porthole-square.reel"} {
		file := filepath.Join("..", "..", "examples", example)
		f := inspectCompositionFrame(t, file, "--at", "4", "--focus", "porthole", "--crop", "square", "--overlaps")
		if f.Frame != 120 || len(f.Crops) != 2 || f.Overlaps == nil || len(f.Overlaps) != 0 {
			t.Fatalf("%s: expected two separate, measured ports at frame 120: %+v", example, f)
		}
		for i, row := range f.Crops {
			if row.ID != []string{left, right}[i] || row.Guide != "square" || math.Abs(row.CutPct+row.RetainedPct-100) > .011 {
				t.Fatalf("%s: bad selection or area shares: %+v", example, row)
			}
			if example == "submersible-variants.reel" {
				if row.Status != "cut" || row.CutPX == nil || math.Abs(row.CutPct-40.7) > .1 {
					t.Fatalf("expected the square to remove 40.7%% of each original porthole box: %+v", row)
				}
				near, far := row.CutPX.Left, row.CutPX.Right
				if i == 1 {
					near, far = far, near
				}
				if math.Abs(near-268.2) > .2 || far != 0 || row.CutPX.Top != 0 || row.CutPX.Bottom != 0 {
					t.Fatalf("cut the wrong edge or amount: %+v", row.CutPX)
				}
			} else if row.Status != "inside" || row.CutPct != 0 || row.RetainedPct != 100 || row.ClearancePX == nil || *row.ClearancePX <= 0 {
				t.Fatalf("reframed porthole needs positive clearance: %+v", row)
			}
		}
		// A full path requests only the chosen port, even when both are visible.
		f = inspectCompositionFrame(t, file, "--at", "4", "--focus", right, "--guides", "square")
		if len(f.Crops) != 1 || f.Crops[0].ID != right || f.Overlaps != nil {
			t.Fatalf("guide and focused diagnostics: %+v", f)
		}
	}
}

func TestInspectCompositionMarksOnlyTheOverlappingRegion(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "boxes.reel")
	const src = "video \"Two boxes\"\n  size 320x180 fps 30\nscene test 1s\n  world bg=#C8D8D6\n    camera eye=0,0,7 target=0,0,0 fov=40\n    box at=-0.3,0,0 scale=1.6 color=#28738A\n    box at=0.5,0,0 scale=1.2 color=#396884\n"
	if err := os.WriteFile(file, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	plain := filepath.Join(dir, "plain.png")
	marked := filepath.Join(dir, "marked.png")
	f := inspectCompositionFrame(t, file, "--at", "0", "--ascii", "--sheet", plain, "--thumb-width", "160")
	if f.Crops != nil || f.Overlaps != nil || strings.Contains(strings.Join(f.ASCII, ""), "!") {
		t.Fatal("plain inspection should omit crop and overlap diagnostics")
	}
	f = inspectCompositionFrame(t, file, "--at", "0", "--ascii", "--overlaps", "--sheet", marked, "--thumb-width", "160")
	if len(f.Overlaps) != 1 || !strings.Contains(strings.Join(f.ASCII, ""), "!") {
		t.Fatalf("missing overlap record or ASCII mark: %+v", f)
	}
	pair := f.Overlaps[0]
	if pair.A != "3d/box-1" || pair.B != "3d/box-2" || pair.APct <= 0 || pair.BPct <= pair.APct || pair.BPct > 100 {
		t.Fatalf("incorrect object identities or relative coverage: %+v", pair)
	}
	read := func(name string) image.Image {
		t.Helper()
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	a, b := read(plain), read(marked)
	if a.Bounds() != b.Bounds() {
		t.Fatal("hatching changed thumbnail dimensions")
	}
	// The 160x90 thumbnail is half the authored resolution. Its origin is
	// the sheet's six-pixel gutter. All changed pixels must lie in this box.
	r := pair.IntersectionPX
	hatch := image.Rect(int(math.Floor(r.X/2)), int(math.Floor(r.Y/2)),
		int(math.Ceil((r.X+r.W)/2)), int(math.Ceil((r.Y+r.H)/2))).Add(image.Pt(6, 6))
	changed := 0
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			if a.At(x, y) == b.At(x, y) {
				continue
			}
			if !image.Pt(x, y).In(hatch) {
				t.Fatalf("overlap mark outside reported region %v at (%d,%d)", hatch, x, y)
			}
			changed++
		}
	}
	if changed == 0 || changed >= hatch.Dx()*hatch.Dy() {
		t.Fatalf("expected hatch lines within %v, changed %d pixels", hatch, changed)
	}
}

func TestInspectCompositionRejectsInvalidCropBeforeReplacingSheet(t *testing.T) {
	file := filepath.Join("..", "..", "examples", "submersible-variants.reel")
	sheet := filepath.Join(t.TempDir(), "existing.png")
	if err := os.WriteFile(sheet, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, ratio := range []string{"", "wide", "4", "1:0", "-1:2", "1:2:3", "nan:3"} {
		var out, errs bytes.Buffer
		if code := inspect([]string{"--at", "4", "--crop", ratio, "--sheet", sheet, file}, &out, &errs); code != 2 || !strings.Contains(errs.String(), "--crop") {
			t.Errorf("bad crop %q: exit %d, %s", ratio, code, errs.String())
		}
	}
	if got, err := os.ReadFile(sheet); err != nil || string(got) != "existing" {
		t.Fatal("invalid crop replaced an existing sheet", err)
	}
}
