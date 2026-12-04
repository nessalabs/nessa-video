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

func TestInspectSectionVerifiesRailEditAtTwoStations(t *testing.T) {
	original, err := os.ReadFile("../../examples/swept-rail.reel")
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(original), "use curved-rail as=rail", "use curved-rail as=rail width=1.2", 1)
	if edited == string(original) {
		t.Fatal("test requires one change to the rail instance")
	}
	path := filepath.Join(t.TempDir(), "rail.reel")
	var out, errs bytes.Buffer
	run := func(extra ...string) int {
		out.Reset()
		errs.Reset()
		args := append([]string{"--focus", "rail", "--section", "end,knot:4"}, extra...)
		return inspect(append(args, path), &out, &errs)
	}
	for _, tc := range []struct {
		src, expected, spacing string
		width, distance        float64
	}{
		{string(original), "2x.225x.230", "1,2,.335", .225, .335},
		{edited, "2x.270x.230", "1,2,.402", .270, .402},
	} {
		if err := os.WriteFile(path, []byte(tc.src), 0600); err != nil {
			t.Fatal(err)
		}
		if code := run("--at", "1", "--expect-openings", tc.expected, "--expect-spacing", tc.spacing, "--json"); code != 0 {
			t.Fatalf("code %d, %s %s", code, out.String(), errs.String())
		}
		var report sectionReport
		if err := json.Unmarshal(out.Bytes(), &report); err != nil {
			t.Fatal(err)
		}
		if report.Pass == nil || !*report.Pass || len(report.Sections) != 2 || report.Frame != 24 || report.Seconds != 1 {
			t.Fatalf("wrong report: %s", out.String())
		}
		for i, row := range report.Sections {
			if row.Station != []string{"end", "knot:4"}[i] || row.Match == nil || !*row.Match || len(row.Openings) != 2 {
				t.Fatalf("wrong station: %+v", row)
			}
			for j, o := range row.Openings {
				if o.Index != j+1 || math.Abs(o.Width-tc.width) > 1e-6 || math.Abs(o.Height-.23) > 1e-6 {
					t.Fatalf("wrong opening: %+v", o)
				}
			}
			if len(row.Spacings) != 1 || !row.Spacings[0].Match || row.Spacings[0].Actual == nil || math.Abs(*row.Spacings[0].Actual-tc.distance) > 1e-6 {
				t.Fatalf("wrong spacing: %+v", row.Spacings)
			}
		}
	}
	// A stale target, missing/extra channel, or reference to a nonexistent
	// opening must fail while keeping the actual measurements available.
	for _, args := range [][]string{
		{"--expect-openings", "2x.225x.230"}, {"--expect-openings", "1x.270x.230"}, {"--expect-openings", "3x.270x.230"}, {"--expect-spacing", "1,3,.402"}, {"--expect-spacing", "1,2,.335"},
	} {
		if code := run(args...); code != 1 || strings.Count(out.String(), "FAIL") != 2 || !strings.Contains(out.String(), "2 openings") {
			t.Fatalf("%v got %d %s %s", args, code, out.String(), errs.String())
		}
	}
	if code := run("--expect-openings", "1x.2705x.230,1x.270x.230", "--tolerance", ".001"); code != 0 || strings.Count(out.String(), "PASS") != 2 {
		t.Fatalf("tolerance: %d %s", code, out.String())
	}
	if code := run("--json"); code != 0 || strings.Contains(out.String(), "\"pass\"") {
		t.Fatalf("discovery: %d %s", code, out.String())
	}
}

func TestInspectSectionRejectsInvalidFlagCombinations(t *testing.T) {
	for _, args := range [][]string{
		{"--section", "end"}, {"--section", "end,", "--focus", "rail"},
		{"--focus", "rail", "--section", "end", "--summary"},
		{"--focus", "rail", "--section", "end", "--from", "1"},
		{"--focus", "rail", "--section", "end", "--clearance", "a,b"},
		{"--expect-openings", "2x.225x.230"}, {"--expect-spacing", "1,2,.335"},
		{"--focus", "rail", "--section", "end", "--expect-openings", "2xNaNx1"},
		{"--focus", "rail", "--section", "end", "--expect-openings", "-1x1x1"},
		{"--focus", "rail", "--section", "end", "--expect-openings", "garbage"},
		{"--focus", "rail", "--section", "end", "--expect-spacing", "0,2,1"},
		{"--focus", "rail", "--section", "end", "--expect-spacing", "1,1,.335"},
		{"--focus", "rail", "--section", "end", "--expect-spacing", "1,2,NaN"},
		{"--focus", "rail", "--section", "end", "--expect-openings", "2x1x1", "--tolerance", "NaN"},
		{"--focus", "rail", "--section", "end", "--tolerance", ".1"},
	} {
		var out, errs bytes.Buffer
		if code := inspect(append(args, "../../examples/swept-rail.reel"), &out, &errs); code != 2 || errs.Len() == 0 {
			t.Errorf("flags %v: %d %s %s", args, code, out.String(), errs.String())
		}
	}
}
