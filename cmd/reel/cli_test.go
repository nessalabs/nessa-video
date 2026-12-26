package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	skill "github.com/nessalabs/nessa-video/skills/reel"
)

func TestSkillCmdTopicRouting(t *testing.T) {
	run := func(args ...string) (int, string, string) {
		var out, errs bytes.Buffer
		code := skillTo(args, &out, &errs)
		return code, out.String(), errs.String()
	}

	codeQuick, outQuick, errQuick := run()
	if codeQuick != 0 || errQuick != "" {
		t.Fatalf("skill (no args): code=%d err=%q", codeQuick, errQuick)
	}
	if !strings.Contains(outQuick, "More topics: reel skill 2d | 3d | audio | video | web | craft | all") {
		t.Errorf("skill (no args) missing topics footer")
	}
	if !strings.Contains(outQuick, "Install for an agent: reel skill install [DIR]") {
		t.Errorf("skill (no args) missing install footer")
	}

	codeAll, outAll, errAll := run("all")
	if codeAll != 0 || errAll != "" {
		t.Fatalf("skill all: code=%d err=%q", codeAll, errAll)
	}
	if len(outQuick)*3 >= len(outAll) {
		t.Errorf("expected compact quick output (%d bytes) to be much smaller than all (%d bytes)", len(outQuick), len(outAll))
	}

	topics := map[string]string{
		"2d":    "references/language.md",
		"3d":    "references/3d.md",
		"audio": "references/audio.md",
		"video": "references/video.md",
		"web":   "references/web.md",
	}
	for topic, file := range topics {
		code, out, errs := run(topic)
		if code != 0 || errs != "" {
			t.Fatalf("skill %s: code=%d err=%q", topic, code, errs)
		}
		want, err := skill.Files.ReadFile(file)
		if err != nil {
			t.Fatalf("read embedded %s: %v", file, err)
		}
		if out != string(want) {
			t.Errorf("skill %s output mismatch with %s (got %d bytes, want %d bytes)", topic, file, len(out), len(want))
		}
	}

	codeCraft, outCraft, errCraft := run("craft")
	if codeCraft != 0 || errCraft != "" {
		t.Fatalf("skill craft: code=%d err=%q", codeCraft, errCraft)
	}
	skillMD, _ := skill.Files.ReadFile("SKILL.md")
	explainingMD, _ := skill.Files.ReadFile("references/explaining.md")
	if !strings.Contains(outCraft, string(skillMD)) || !strings.Contains(outCraft, string(explainingMD)) {
		t.Errorf("skill craft must include both SKILL.md and references/explaining.md")
	}

	tmp := t.TempDir()
	codeInstall, outInstall, errInstall := run("install", tmp)
	if codeInstall != 0 || errInstall != "" || !strings.Contains(outInstall, tmp) {
		t.Fatalf("skill install: code=%d out=%q err=%q", codeInstall, outInstall, errInstall)
	}
	if _, err := os.Stat(filepath.Join(tmp, "SKILL.md")); err != nil {
		t.Errorf("installed SKILL.md missing: %v", err)
	}

	codeBad, _, errBad := run("unknown-topic")
	if codeBad != 2 || !strings.Contains(errBad, "unknown topic") {
		t.Errorf("invalid topic: got code=%d err=%q, want code=2", codeBad, errBad)
	}

	codeExtra, _, _ := run("2d", "extra")
	if codeExtra != 2 {
		t.Errorf("extra arg: got code=%d, want 2", codeExtra)
	}
}

func TestRefSignaturesAndNewMetadata(t *testing.T) {
	var out bytes.Buffer
	refTo(&out)
	s := out.String()
	for _, want := range []string{
		"Core & Narration:",
		"States & Attention:",
		"Motion & Camera:",
		"Data & Plots:",
		`say ["heading"]`,
		`focus SEL [only]`,
		`pulse SEL, shake SEL`,
		`send SEL [to=#dst]`,
		`Ease modes`,
		`spring`,
		`pop`,
		`slide-left`,
		`paper`,
		`service`,
		`panel`,
		`compare`,
		`steps`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("ref output missing %q", want)
		}
	}
}

func TestCheckLayoutOverlappingAndClean(t *testing.T) {
	overlapScript := `video "Overlap Test"
  size 1280x720
scene bad 3s
  place
    box #a "Alpha" x=200 y=200 w=200 h=100
    box #b "Beta" x=260 y=220 w=200 h=100
`
	cleanScript := `video "Clean Test"
  size 1280x720
scene good 3s
  row gap=48 align=center
    box #a "Alpha" w=160 h=70
    box #b "Beta" w=160 h=70
`
	clippedScript := `video "Clipped Test"
  size 1280x720
scene edge 3s
  place
    box #anchor "Anchor" x=0 y=200 w=200 h=80
    box #clip "Too Far" x=-600 y=200 w=200 h=80
`

	// Overlapping place scene via stdin: text output reports overlap.
	var out, errs bytes.Buffer
	code := checkTo([]string{"--layout", "-"}, strings.NewReader(overlapScript), &out, &errs)
	if code != 0 || errs.Len() != 0 {
		t.Fatalf("check --layout overlap: code=%d errs=%q", code, errs.String())
	}
	if !strings.Contains(out.String(), `layout: scene "bad"`) || !strings.Contains(out.String(), "overlap 2d/#a") || !strings.Contains(out.String(), "2d/#b") {
		t.Errorf("expected overlap warning in text output, got:\n%s", out.String())
	}

	// Overlapping place scene in --json mode exposes layout_issues.
	out.Reset()
	errs.Reset()
	code = checkTo([]string{"--layout", "--json", "-"}, strings.NewReader(overlapScript), &out, &errs)
	if code != 0 {
		t.Fatalf("check --layout --json overlap: code=%d errs=%q", code, errs.String())
	}
	var rep checkLayoutReport
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("unmarshal layout json: %v\n%s", err, out.String())
	}
	if !rep.OK || len(rep.LayoutIssues) == 0 || rep.LayoutIssues[0].Kind != "overlap" {
		t.Errorf("expected ok=true with overlap issue, got ok=%v issues=%+v", rep.OK, rep.LayoutIssues)
	}

	// Clipped 2D box is reported as partial.
	out.Reset()
	errs.Reset()
	code = checkTo([]string{"--layout", "--json", "-"}, strings.NewReader(clippedScript), &out, &errs)
	if code != 0 {
		t.Fatalf("check --layout --json clipped: code=%d errs=%q", code, errs.String())
	}
	var clippedRep checkLayoutReport
	if err := json.Unmarshal(out.Bytes(), &clippedRep); err != nil {
		t.Fatalf("unmarshal clipped json: %v", err)
	}
	foundPartial := false
	for _, iss := range clippedRep.LayoutIssues {
		if iss.Kind == "partial" && iss.Object == "2d/#clip" {
			foundPartial = true
		}
	}
	if !foundPartial {
		t.Errorf("expected partial clipping issue for 2d/#clip, got %+v", clippedRep.LayoutIssues)
	}

	// Non-overlapping row scene passes clean (text & json).
	out.Reset()
	errs.Reset()
	code = checkTo([]string{"--layout", "-"}, strings.NewReader(cleanScript), &out, &errs)
	if code != 0 || errs.Len() != 0 {
		t.Fatalf("check --layout clean: code=%d errs=%q", code, errs.String())
	}
	if !strings.Contains(out.String(), "layout: ok") || strings.Contains(out.String(), "overlap") {
		t.Errorf("expected clean layout: ok, got:\n%s", out.String())
	}

	out.Reset()
	errs.Reset()
	code = checkTo([]string{"--layout", "--json", "-"}, strings.NewReader(cleanScript), &out, &errs)
	if code != 0 {
		t.Fatalf("check --layout --json clean: code=%d errs=%q", code, errs.String())
	}
	var cleanRep checkLayoutReport
	if err := json.Unmarshal(out.Bytes(), &cleanRep); err != nil {
		t.Fatalf("unmarshal clean json: %v", err)
	}
	if len(cleanRep.LayoutIssues) != 0 {
		t.Errorf("expected 0 layout issues on clean row scene, got %+v", cleanRep.LayoutIssues)
	}

	// Without --layout, --json keeps the original schema without layout_issues.
	out.Reset()
	errs.Reset()
	code = checkTo([]string{"--json", "-"}, strings.NewReader(cleanScript), &out, &errs)
	if code != 0 {
		t.Fatalf("check --json clean: code=%d errs=%q", code, errs.String())
	}
	var raw map[string]any
	if err := json.Unmarshal(out.Bytes(), &raw); err != nil {
		t.Fatalf("unmarshal plain check json: %v", err)
	}
	if _, has := raw["layout_issues"]; has {
		t.Errorf("plain check --json without --layout should not include layout_issues")
	}
}

func TestRenderDraftFlagAndStdin(t *testing.T) {
	var errs bytes.Buffer

	// Baseline defaults without --draft
	opts, code := parseRenderFlags([]string{"demo.reel"}, &errs)
	if code != 0 {
		t.Fatalf("baseline parse failed: code=%d err=%q", code, errs.String())
	}
	if opts.scale != 1 || opts.preset != "veryfast" || opts.crf != 18 || opts.out != "demo.mp4" {
		t.Errorf("baseline opts = %+v, want scale=1 preset=veryfast crf=18 out=demo.mp4", opts)
	}

	// --draft applies fast defaults
	errs.Reset()
	opts, code = parseRenderFlags([]string{"--draft", "demo.reel"}, &errs)
	if code != 0 {
		t.Fatalf("draft parse failed: code=%d err=%q", code, errs.String())
	}
	if opts.scale != 0.5 || opts.preset != "ultrafast" || opts.crf != 28 {
		t.Errorf("draft opts = %+v, want scale=0.5 preset=ultrafast crf=28", opts)
	}

	// Explicit overrides win over --draft defaults
	errs.Reset()
	opts, code = parseRenderFlags([]string{"--draft", "--scale", "0.75", "--preset", "fast", "--crf", "22", "demo.reel"}, &errs)
	if code != 0 {
		t.Fatalf("draft override parse failed: code=%d err=%q", code, errs.String())
	}
	if opts.scale != 0.75 || opts.preset != "fast" || opts.crf != 22 {
		t.Errorf("draft override opts = %+v, want scale=0.75 preset=fast crf=22", opts)
	}

	// Partial override preserves other --draft defaults
	errs.Reset()
	opts, code = parseRenderFlags([]string{"--draft", "--scale", "0.25", "demo.reel"}, &errs)
	if code != 0 {
		t.Fatalf("partial draft override parse failed: code=%d err=%q", code, errs.String())
	}
	if opts.scale != 0.25 || opts.preset != "ultrafast" || opts.crf != 28 {
		t.Errorf("partial override opts = %+v, want scale=0.25 preset=ultrafast crf=28", opts)
	}

	// Stdin "-" defaults output path to "out.mp4"
	errs.Reset()
	opts, code = parseRenderFlags([]string{"--draft", "-"}, &errs)
	if code != 0 {
		t.Fatalf("stdin render parse failed: code=%d err=%q", code, errs.String())
	}
	if opts.file != "-" || opts.out != "out.mp4" {
		t.Errorf("stdin opts = %+v, want file=- out=out.mp4", opts)
	}

	// Stdin "-" respects explicit -o
	errs.Reset()
	opts, code = parseRenderFlags([]string{"-o", "preview.mp4", "-"}, &errs)
	if code != 0 {
		t.Fatalf("stdin render -o parse failed: code=%d err=%q", code, errs.String())
	}
	if opts.out != "preview.mp4" {
		t.Errorf("stdin -o opts = %+v, want out=preview.mp4", opts)
	}
}
