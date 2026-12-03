package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestInspectActualJigReportsPinAndAxisAcrossCuts(t *testing.T) {
	var out, errs bytes.Buffer
	file := filepath.Join("..", "..", "examples", "align-joints.reel")
	args := []string{"--summary", "--json", "--measure", "needle.hole,table.center,needle.tip,table.edge", file}
	if status := inspect(args, &out, &errs); status != 0 {
		t.Fatalf("inspect: %s", &errs)
	}
	var report struct {
		Checked    int             `json:"checked"`
		WorstGap   measuredFrame   `json:"worst_gap"`
		WorstAngle measuredFrame   `json:"worst_angle"`
		Frames     []measuredFrame `json:"frames"`
	}
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Checked != 240 || len(report.Frames) != 0 || report.WorstGap.Gap > 1e-6 || report.WorstAngle.Angle == nil || *report.WorstAngle.Angle > 1e-5 {
		t.Fatalf("unexpected report: %s", &out)
	}
	for _, bad := range [][]string{{"--measure", "bad,point", file}, {"--measure", "a,b,c", file}, {"--measure", "needle.tip,table.edge", "--focus", "needle", file}} {
		out.Reset()
		errs.Reset()
		if inspect(bad, &out, &errs) == 0 || strings.TrimSpace(errs.String()) == "" {
			t.Fatalf("accepted %v", bad)
		}
	}
}
