package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func inspectSummaryJSON(t *testing.T, wantCode int, file string, args ...string) (summaryReport, string) {
	t.Helper()
	var out, errs bytes.Buffer
	args = append([]string{"--summary", "--json"}, args...)
	if code := inspect(append(args, file), &out, &errs); code != wantCode {
		t.Fatalf("inspect %v: got exit %d, want %d: %s", args, code, wantCode, errs.String())
	}
	report := summaryReport{issueSummary: &issueSummary{}}
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("invalid summary JSON: %s (%v)", out.Bytes(), err)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(out.Bytes(), &keys); err != nil || keys["frames"] != nil || keys["ranges"] == nil || keys["worst"] == nil {
		t.Fatalf("expected ranges and a worst-frame result, got keys %v", keys)
	}
	return report, errs.String()
}

func TestInspectSummaryScansEveryFrameAndRendersOnlyThePeak(t *testing.T) {
	file := filepath.Join("..", "..", "examples", "submersible-variants.reel")
	dir := t.TempDir()
	sheet := filepath.Join(dir, "peak.png")
	r, _ := inspectSummaryJSON(t, 0, file, "--crop", "square", "--exclude", "3d/plane-1", "--sheet", sheet, "--thumb-width", "200")
	if r.First != 0 || r.Last != 299 || r.Checked != 300 || r.IssueFrames != 300 || !r.Overlaps || r.WorstImage != sheet {
		t.Fatalf("wrong inspection interval or output: %+v", r)
	}
	p := r.Worst
	if p == nil || p.Frame != 119 || p.Scene != "lineup" || p.Crop == nil || p.Crop.ID != "3d/nereid-2" || p.SeverityPct != 44.09 {
		t.Fatalf("scan missed the moving camera's peak before the cut: %+v", p)
	}
	var caption, rightHull bool
	for _, span := range r.Ranges {
		if span.Peak.Crop == nil || span.Peak.Crop.ID == "3d/plane-1" || span.Suggestion == "" {
			t.Fatalf("unexpected issue or missing fix: %+v", span)
		}
		switch span.Peak.Crop.ID {
		case "@heading":
			caption = span.Scene == "side-portholes" && span.StartFrame == 121 && span.EndFrame == 209 && span.EndTime == 7
		case "3d/nereid-2":
			if span.Scene == "lineup" {
				rightHull = span.StartFrame == 0 && span.EndFrame == 119 && span.EndTime == 4 && span.Peak.Frame == p.Frame
			}
		}
	}
	if !caption || !rightHull {
		t.Fatalf("did not separate caption onset or scene boundary: %+v", r.Ranges)
	}

	// A direct inspection of frame 119 must produce the same sole tile,
	// including the time/frame caption and the selected object's outline.
	direct := filepath.Join(dir, "single.png")
	var out, errs bytes.Buffer
	if code := inspect([]string{"--at", "3.967", "--focus", p.Crop.ID, "--crop", "square", "--thumb-width", "200", "--sheet", direct, file}, &out, &errs); code != 0 {
		t.Fatal(errs.String())
	}
	got, err := os.ReadFile(sheet)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(direct)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("summary preview differs from a direct render of frame 119: %v", err)
	}
}

func TestInspectSummaryCleanUnknownFocusAndSparseRequests(t *testing.T) {
	file := filepath.Join("..", "..", "examples", "porthole-square.reel")
	sheet := filepath.Join(t.TempDir(), "previous.png")
	if err := os.WriteFile(sheet, []byte("previous"), 0600); err != nil {
		t.Fatal(err)
	}
	r, _ := inspectSummaryJSON(t, 0, file, "--at", "4", "--crop", "square", "--focus", "porthole", "--sheet", sheet)
	if r.Checked != 1 || r.First != 120 || r.IssueFrames != 0 || r.Worst != nil || r.Ranges == nil || len(r.Ranges) != 0 || r.WorstImage != "" {
		t.Fatalf("expected a clean single frame without a preview: %+v", r)
	}
	miss, diagnostic := inspectSummaryJSON(t, 1, file, "--from", "4", "--to", "4.1", "--crop", "square", "--focus", "missing", "--sheet", sheet)
	if miss.Checked != 4 || miss.IssueFrames != 0 || !strings.Contains(diagnostic, "no scene object") {
		t.Fatalf("unmatched selector: %+v (%s)", miss, diagnostic)
	}
	var out, errs bytes.Buffer
	if code := inspect([]string{"--summary", "--every-frames", "2", "--crop", "square", "--sheet", sheet, file}, &out, &errs); code != 2 || !strings.Contains(errs.String(), "stride") {
		t.Fatalf("should reject a sparse scan, got exit %d (%s)", code, errs.String())
	}
	if got, err := os.ReadFile(sheet); err != nil || string(got) != "previous" {
		t.Fatalf("a request without a worst frame changed the previous preview: %v", err)
	}
}

func TestInspectSummarySplitsAdjacentShotsWithTheSameName(t *testing.T) {
	file := filepath.Join(t.TempDir(), "repeat.reel")
	const shot = "scene cut 0.1s\n  world\n    camera eye=0,0,6 target=0,0,0 fov=35\n    box\n    sphere\n"
	if err := os.WriteFile(file, []byte("video \"Cuts\"\n  size 320x180 fps 10\n"+shot+shot), 0600); err != nil {
		t.Fatal(err)
	}
	r, _ := inspectSummaryJSON(t, 0, file, "--overlaps")
	if r.Checked != 2 || len(r.Ranges) != 2 || r.Ranges[0].StartFrame != 0 || r.Ranges[0].EndFrame != 0 || r.Ranges[1].StartFrame != 1 || r.Ranges[1].EndFrame != 1 {
		t.Fatalf("a pair present on both sides of a same-name cut must produce two spans: %+v", r.Ranges)
	}
}
