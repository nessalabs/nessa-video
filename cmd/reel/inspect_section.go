package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/nessalabs/nessa-video/internal/app"
	"github.com/nessalabs/nessa-video/scene3d"
)

type openingExpectation struct {
	Count  int     `json:"count"`
	Width  float64 `json:"width_m"`
	Height float64 `json:"height_m"`
}

// Groups follow the same order as the measured openings. Keep counts as runs
// so checking a typo in a requested count does not allocate that many entries.
func parseOpeningExpectations(raw string) ([]openingExpectation, error) {
	if strings.TrimSpace(raw) == "0" {
		return []openingExpectation{{Count: 0}}, nil
	}
	var groups []openingExpectation
	total := 0
	for _, group := range strings.Split(raw, ",") {
		fields := strings.Split(strings.TrimSpace(group), "x")
		if len(fields) != 3 {
			return nil, fmt.Errorf("use --expect-openings COUNTxWIDTHxHEIGHT in metres, e.g. 2x.270x.230, or 0")
		}
		count, errCount := strconv.Atoi(fields[0])
		width, errWidth := strconv.ParseFloat(fields[1], 64)
		height, errHeight := strconv.ParseFloat(fields[2], 64)
		if errCount != nil || count <= 0 || count > math.MaxInt-total || errWidth != nil || errHeight != nil ||
			!(width > 0 && width < math.Inf(1) && height > 0 && height < math.Inf(1)) {
			return nil, fmt.Errorf("invalid opening group %q: use a positive integer count and two positive finite dimensions", group)
		}
		total += count
		groups = append(groups, openingExpectation{count, width, height})
	}
	return groups, nil
}

func openingsMatch(actual []scene3d.OpeningDimension, expected []openingExpectation, tolerance float64) bool {
	index := 0
	for _, e := range expected {
		if e.Count > len(actual)-index {
			return false
		}
		for _, o := range actual[index : index+e.Count] {
			if math.Abs(o.Width-e.Width) > tolerance || math.Abs(o.Height-e.Height) > tolerance {
				return false
			}
		}
		index += e.Count
	}
	return index == len(actual)
}

type spacingExpectation struct {
	A, B   int
	Metres float64
}

func parseSpacingExpectation(raw string) (spacingExpectation, error) {
	fields := strings.Split(raw, ",")
	if len(fields) == 3 {
		a, ea := strconv.Atoi(strings.TrimSpace(fields[0]))
		b, eb := strconv.Atoi(strings.TrimSpace(fields[1]))
		m, em := strconv.ParseFloat(strings.TrimSpace(fields[2]), 64)
		if ea == nil && eb == nil && em == nil && a > 0 && b > 0 && a != b && m >= 0 && m < math.Inf(1) {
			return spacingExpectation{a, b, m}, nil
		}
	}
	return spacingExpectation{}, fmt.Errorf("use I,J,METRES with two distinct positive opening indices and a finite nonnegative distance")
}

type spacingResult struct {
	Pair     [2]int   `json:"pair"`
	Expected float64  `json:"expected_m"`
	Actual   *float64 `json:"actual_m"`
	Match    bool     `json:"match"`
}

func (e spacingExpectation) measure(openings []scene3d.OpeningDimension, tolerance float64) spacingResult {
	result := spacingResult{Pair: [2]int{e.A, e.B}, Expected: e.Metres}
	if max(e.A, e.B) <= len(openings) {
		a, b := openings[e.A-1].Center, openings[e.B-1].Center
		d := math.Hypot(math.Hypot(a[0]-b[0], a[1]-b[1]), a[2]-b[2])
		result.Actual = &d
		result.Match = math.Abs(d-e.Metres) <= tolerance
	}
	return result
}

type sectionResult struct {
	scene3d.SectionMeasurement
	Spacings []spacingResult `json:"spacings,omitempty"`
	Match    *bool           `json:"match,omitempty"`
}

type sectionReport struct {
	Focus     string               `json:"focus"`
	Frame     int                  `json:"frame"`
	Seconds   float64              `json:"seconds"`
	Sections  []sectionResult      `json:"sections"`
	Expected  []openingExpectation `json:"expected_openings,omitempty"`
	Tolerance *float64             `json:"tolerance_m,omitempty"`
	Pass      *bool                `json:"pass,omitempty"`
}

func runSection(in *app.Inspector, frame int, focus string, stations []string, expected []openingExpectation, spacings []spacingExpectation, tolerance float64, asJSON bool, out, errs io.Writer) int {
	seconds := float64(frame) / float64(in.FPS)
	world, localTime := in.WorldAt(seconds)
	if world == nil {
		fmt.Fprintf(errs, "reel inspect: frame %d has no 3D world\n", frame)
		return 1
	}
	report := sectionReport{Focus: focus, Frame: frame, Seconds: seconds, Expected: expected}
	pass := true
	checking := expected != nil || len(spacings) > 0
	if checking {
		report.Tolerance, report.Pass = &tolerance, &pass
	}
	for _, station := range stations {
		measured, err := world.SectionDimensions(focus, station, localTime)
		if err != nil {
			fmt.Fprintf(errs, "reel inspect: %s at %s: %v\n", focus, station, err)
			return 1
		}
		row := sectionResult{SectionMeasurement: measured}
		if checking {
			match := expected == nil || openingsMatch(measured.Openings, expected, tolerance)
			for _, e := range spacings {
				r := e.measure(row.Openings, tolerance)
				row.Spacings = append(row.Spacings, r)
				match = match && r.Match
			}
			row.Match = &match
			pass = pass && match
		}
		report.Sections = append(report.Sections, row)
	}
	if asJSON {
		if err := json.NewEncoder(out).Encode(report); err != nil {
			fmt.Fprintln(errs, err)
			return 1
		}
	} else {
		report.print(out)
	}
	if !pass {
		return 1
	}
	return 0
}

func (r sectionReport) print(out io.Writer) {
	fmt.Fprintf(out, "f%d %.3fs  %s  sections in metres\n", r.Frame, r.Seconds, r.Focus)
	for _, row := range r.Sections {
		fmt.Fprintf(out, "  %s  %d openings", row.Station, len(row.Openings))
		for _, o := range row.Openings {
			fmt.Fprintf(out, "  #%d %.8g x %.8g m center=(%.7g,%.7g,%.7g)", o.Index, o.Width, o.Height, o.Center[0], o.Center[1], o.Center[2])
		}
		for _, gap := range row.Spacings {
			fmt.Fprintf(out, "  #%d–#%d ", gap.Pair[0], gap.Pair[1])
			if gap.Actual == nil {
				fmt.Fprint(out, "missing opening")
			} else {
				fmt.Fprintf(out, "%.8g m", *gap.Actual)
			}
			fmt.Fprintf(out, " (expected %.8g m)", gap.Expected)
		}
		if row.Match != nil {
			if *row.Match {
				fmt.Fprint(out, "  PASS")
			} else {
				fmt.Fprint(out, "  FAIL")
			}
		}
		fmt.Fprintln(out)
	}
	if r.Expected != nil {
		fmt.Fprint(out, "expected")
		for _, e := range r.Expected {
			if e.Count == 0 {
				fmt.Fprint(out, "  0 openings")
			} else {
				fmt.Fprintf(out, "  %d x (%.8g x %.8g m)", e.Count, e.Width, e.Height)
			}
		}
		fmt.Fprintln(out)
	}
	if r.Tolerance != nil {
		fmt.Fprintf(out, "tolerance %.8g m\n", *r.Tolerance)
	}
}
