package main

import "github.com/nessalabs/nessa-video/internal/app"

// Each measurement refers to the same projected boxes as single-frame inspect.
// Keep the source bounds at a range's peak so advice can use screen geometry
// without keeping or re-running the intervening frames.
type issuePeak struct {
	Frame       int                  `json:"frame"`
	Time        float64              `json:"time"`
	Scene       string               `json:"scene"`
	SeverityPct float64              `json:"severity_pct"`
	Crop        *inspectCrop         `json:"crop,omitempty"`
	Overlap     *inspectOverlap      `json:"overlap,omitempty"`
	A           app.InspectionObject `json:"-"`
	B           app.InspectionObject `json:"-"`
	CameraFOV   float64              `json:"-"`
}

type issueRange struct {
	Scene      string    `json:"scene"`
	StartFrame int       `json:"start_frame"`
	EndFrame   int       `json:"end_frame_inclusive"`
	StartTime  float64   `json:"start_time"`
	EndTime    float64   `json:"end_time_exclusive"`
	Peak       issuePeak `json:"peak"`
	Suggestion string    `json:"suggestion,omitempty"`
}

type issueKey struct {
	Guide, A, B string // A second object distinguishes overlaps from crop measurements.
}

func (p issuePeak) key() issueKey {
	if p.Crop != nil {
		return issueKey{Guide: p.Crop.Guide, A: p.Crop.ID}
	}
	return issueKey{A: p.Overlap.A, B: p.Overlap.B}
}

// Ties across time select the earliest frame. Within one frame prefer crop
// to overlap, then sort by guide and object IDs for a reproducible witness.
func (p issuePeak) worseThan(other *issuePeak) bool {
	if other == nil || p.SeverityPct != other.SeverityPct {
		return other == nil || p.SeverityPct > other.SeverityPct
	}
	if p.Frame != other.Frame {
		return p.Frame < other.Frame
	}
	if (p.Crop == nil) != (other.Crop == nil) {
		return p.Crop != nil
	}
	a, b := p.key(), other.key()
	if a.Guide != b.Guide {
		return a.Guide < b.Guide
	}
	if a.A != b.A {
		return a.A < b.A
	}
	return a.B < b.B
}

type issueSummary struct {
	Ranges      []issueRange `json:"ranges"`
	Worst       *issuePeak   `json:"worst"`
	IssueFrames int          `json:"issue_frames"`
	fps         int
	duration    float64
	scene       string
	sceneStart  float64
	recent      map[issueKey]int
}

func newIssueSummary(fps int, duration float64) *issueSummary {
	return &issueSummary{Ranges: []issueRange{}, fps: fps, duration: duration, recent: make(map[issueKey]int)}
}

// add consumes frames in playback order. A clean frame or a skipped index
// breaks a run, even if its endpoints have the same issue.
func (s *issueSummary) add(index int, frame app.InspectionFrame, composition inspectComposition) {
	if frame.Scene != s.scene || frame.SceneStart != s.sceneStart {
		clear(s.recent)
	}
	s.scene, s.sceneStart = frame.Scene, frame.SceneStart
	t := float64(index) / float64(s.fps)
	objects := make(map[string]app.InspectionObject, len(frame.Objects))
	for _, o := range frame.Objects {
		objects[o.ID] = o
	}
	affected := false
	for _, crop := range composition.Crops {
		if crop.Status == "cut" || crop.Status == "outside" {
			s.observe(issuePeak{Frame: index, Time: t, Scene: frame.Scene, CameraFOV: frame.CameraFOV,
				SeverityPct: crop.CutPct, Crop: &crop, A: objects[crop.ID]})
			affected = true
		}
	}
	for _, overlap := range composition.Overlaps {
		if overlap.A > overlap.B {
			overlap.A, overlap.B = overlap.B, overlap.A
			overlap.APct, overlap.BPct = overlap.BPct, overlap.APct
		}
		s.observe(issuePeak{Frame: index, Time: t, Scene: frame.Scene, CameraFOV: frame.CameraFOV, SeverityPct: max(overlap.APct, overlap.BPct),
			Overlap: &overlap, A: objects[overlap.A], B: objects[overlap.B]})
		affected = true
	}
	if affected {
		s.IssueFrames++
	}
}

func (s *issueSummary) observe(p issuePeak) {
	key := p.key()
	i, exists := s.recent[key]
	if !exists || s.Ranges[i].EndFrame != p.Frame-1 {
		i = len(s.Ranges)
		s.Ranges = append(s.Ranges, issueRange{Scene: p.Scene, StartFrame: p.Frame, StartTime: p.Time, Peak: p})
		s.recent[key] = i
	}
	r := &s.Ranges[i]
	r.EndFrame = p.Frame
	r.EndTime = min(s.duration, float64(p.Frame+1)/float64(s.fps))
	if p.SeverityPct > r.Peak.SeverityPct {
		r.Peak = p
	}
	if p.worseThan(s.Worst) {
		s.Worst = &p
	}
}
