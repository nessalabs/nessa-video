package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/nessalabs/nessa-video/internal/app"
	"github.com/nessalabs/nessa-video/internal/render/canvas"
)

const impactUsage = `reel impact identifies which shots to review after an edit.

  reel impact --save before.json film.reel
  reel impact --since before.json film.reel
  reel impact --since before.json --json film.reel

The first frame is a zero-based timeline frame at the start of each affected
shot. This compares resolved 3D inputs, 2D drawing commands and script narration
at the authored export settings. It does not render pixels or call a voice.
Removed shots use baseline coordinates. Run with the same Reel build and voice
cache. Changes to renderer code, voice waveform, or CLI export overrides (such
as external music) are outside the comparison. An offscreen edit can flag a shot.
Shots with repeated names match by occurrence. --save writes a JSON snapshot.
`

func impact(args []string, out, errs io.Writer) int {
	fs := flag.NewFlagSet("impact", flag.ContinueOnError)
	fs.SetOutput(errs)
	fs.Usage = func() { fmt.Fprint(errs, impactUsage) }
	save := fs.String("save", "", "write a baseline snapshot")
	since := fs.String("since", "", "compare against a baseline snapshot")
	asJSON := fs.Bool("json", false, "print machine-readable results")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 1 || (*save == "") == (*since == "") {
		fs.Usage()
		return 2
	}
	fail := func(err error) int { fmt.Fprintln(errs, "reel impact:", err); return 1 }
	var previous app.ImpactSnapshot
	if *since != "" {
		data, err := os.ReadFile(*since)
		if err != nil {
			return fail(err)
		}
		if err := json.Unmarshal(data, &previous); err != nil {
			return fail(fmt.Errorf("read baseline: %w", err))
		}
		if err := previous.Validate(); err != nil {
			return fail(err)
		}
	}
	file := fs.Arg(0)
	src, err := os.ReadFile(file)
	if err != nil {
		return fail(err)
	}
	rep := app.CheckWith(string(src), filepath.Dir(file), offlineVoice)
	if !rep.OK {
		if *asJSON {
			_ = json.NewEncoder(out).Encode(rep)
		} else {
			fmt.Fprint(errs, rep.FormatText(file))
		}
		return 1
	}
	cv, err := canvas.New()
	if err != nil {
		return fail(err)
	}
	snapshot, err := rep.Impact(cv)
	if err != nil {
		return fail(err)
	}
	if *save != "" {
		if err := saveImpact(*save, file, snapshot); err != nil {
			return fail(err)
		}
		if *asJSON {
			_ = json.NewEncoder(out).Encode(snapshot)
		} else {
			fmt.Fprintf(out, "Saved %d shots to %s\n", len(snapshot.Shots), *save)
		}
		return 0
	}
	diff := snapshot.Since(previous)
	if *asJSON {
		if err := json.NewEncoder(out).Encode(diff); err != nil {
			return fail(err)
		}
		return 0
	}
	fmt.Fprintf(out, "%d affected, %d unchanged\n", len(diff.Changes), diff.Unchanged)
	for _, c := range diff.Changes {
		name := c.Shot
		if c.Occurrence > 1 {
			name += fmt.Sprintf(" [%d]", c.Occurrence)
		}
		fmt.Fprintf(out, "  %s  %s", name, c.Status)
		if len(c.Reasons) > 0 {
			fmt.Fprintf(out, " (%s)", strings.Join(c.Reasons, ", "))
		}
		if c.Frame != nil {
			fmt.Fprintf(out, "  %s frame %d at %.6gs", c.Timeline, *c.Frame, *c.Seconds)
		} else {
			fmt.Fprintf(out, "  no encoded frame on %s timeline", c.Timeline)
		}
		fmt.Fprintln(out)
	}
	return 0
}

// Atomically replace a snapshot, following the still/sheet export convention.
func saveImpact(path, src string, snapshot app.ImpactSnapshot) error {
	if !strings.EqualFold(filepath.Ext(path), ".json") {
		return fmt.Errorf("--save needs a JSON output path")
	}
	if dest, err := os.Stat(path); err == nil {
		input, err := os.Stat(src)
		if err != nil {
			return err
		}
		if os.SameFile(dest, input) {
			return fmt.Errorf("--save must differ from the input script")
		}
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".reel-impact-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	enc := json.NewEncoder(tmp)
	enc.SetIndent("", "  ")
	err = enc.Encode(snapshot)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
