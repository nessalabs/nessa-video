package main

import (
	"testing"

	"github.com/nessalabs/nessa-video/internal/app"
)

func TestIssueRunsSplitAtCleanFramesAndSceneCuts(t *testing.T) {
	s := newIssueSummary(10, .56)
	f := app.InspectionFrame{Scene: "front", Objects: []app.InspectionObject{{ID: "port"}}}
	crop := inspectCrop{ID: "port", Guide: "square", Status: "cut", CutPct: 30}
	for index, loss := range []float64{30, 48, 0, 47, 47, 47} {
		crop.CutPct = loss
		crop.Status = "cut"
		if index == 2 {
			crop.Status = "inside"
		}
		if index >= 4 {
			f.Scene = "stern"
		}
		f.Objects[0].Bounds.X = float64(index)
		s.add(index, f, inspectComposition{Crops: []inspectCrop{crop}})
	}
	if s.IssueFrames != 5 || len(s.Ranges) != 3 {
		t.Fatalf("expected a clean gap and camera cut: %+v", s)
	}
	want := []struct {
		first, last, peak int
		scene             string
		start, end        float64
	}{{0, 1, 1, "front", 0, .2}, {3, 3, 3, "front", .3, .4}, {4, 5, 4, "stern", .4, .56}}
	for i, r := range s.Ranges {
		w := want[i]
		if r.StartFrame != w.first || r.EndFrame != w.last || r.Peak.Frame != w.peak || r.Scene != w.scene || r.StartTime != w.start || r.EndTime != w.end {
			t.Errorf("run %d = %+v, expected %+v", i, r, w)
		}
	}
	if s.Worst == nil || s.Worst.Frame != 1 || s.Worst.SeverityPct != 48 || s.Worst.Crop.CutPct != 48 || s.Worst.A.Bounds.X != 1 {
		t.Fatalf("lost peak or its screen geometry: %+v", s.Worst)
	}
}

func TestIssuePeakTieBreakAndIndependentIssueIdentities(t *testing.T) {
	s := newIssueSummary(24, 1)
	f := app.InspectionFrame{Scene: "demo", Objects: []app.InspectionObject{{ID: "a"}, {ID: "z"}}}
	// Reverse order deliberately, including one overlap whose participants
	// swap roles between samples. The affected-object percentages must follow.
	bad := inspectComposition{
		Crops: []inspectCrop{
			{Guide: "square", ID: "z", Status: "cut", CutPct: 84},
			{Guide: "square", ID: "a", Status: "cut", CutPct: 84},
			{Guide: "safe/title", ID: "a", Status: "cut", CutPct: 6},
		},
		Overlaps: inspectOverlaps{{A: "z", B: "a", APct: 84, BPct: 12}},
	}
	s.add(2, f, bad)
	if s.Worst == nil || s.Worst.Frame != 2 || s.Worst.Crop == nil || s.Worst.Crop.ID != "a" || s.Worst.Crop.Guide != "square" {
		t.Fatalf("same-frame tie must prefer crop, then objects consistently: %+v", s.Worst)
	}
	bad.Overlaps[0] = inspectOverlap{A: "a", B: "z", APct: 12, BPct: 84}
	s.add(3, f, bad)
	if len(s.Ranges) != 4 || s.IssueFrames != 2 || s.Worst.Frame != 2 {
		t.Fatalf("range identity or tied global peak changed: %+v", s)
	}
	p := s.Ranges[3].Peak
	if p.Overlap == nil || p.Overlap.APct != 12 || p.Overlap.BPct != 84 || p.A.ID != "a" || p.B.ID != "z" || p.Frame != 2 {
		t.Fatalf("overlap evidence or canonical pair changed: %+v", p)
	}
	bad.Overlaps[0].APct = 92
	s.add(4, f, bad)
	if s.Worst.Frame != 4 || s.Worst.Overlap == nil || s.Worst.SeverityPct != 92 || len(s.Ranges) != 4 {
		t.Fatalf("higher overlap did not win: %+v", s)
	}
}

func TestIssueSummaryMakesNoClaimAcrossUnsampledFrames(t *testing.T) {
	s := newIssueSummary(30, 10)
	frame := app.InspectionFrame{Scene: "shot"}
	s.add(0, frame, inspectComposition{})
	if s.Ranges == nil || len(s.Ranges) != 0 || s.Worst != nil || s.IssueFrames != 0 {
		t.Fatalf("clean summary: %+v", s)
	}
	bad := inspectComposition{Crops: []inspectCrop{{ID: "part", Guide: "square", Status: "outside", CutPct: 100}}}
	s.add(3, frame, bad)
	s.add(6, frame, bad)
	if len(s.Ranges) != 2 || s.Ranges[0].EndFrame != 3 || s.Ranges[1].StartFrame != 6 {
		t.Fatalf("unsampled gap was presented as continuous: %+v", s.Ranges)
	}
}
