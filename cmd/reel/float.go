package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/nessalabs/nessa-video/internal/floatpreview"
	"github.com/nessalabs/nessa-video/internal/floatview"
)

const floatUsage = `usage: reel float [--timeout DURATION] [--mute] FILE

Play the script's 3D worlds in a transparent floating window on macOS.
Narration uses the same voice and cue timing as an MP4 export.

  reel float examples/four-stroke-engine.reel
  reel float --timeout 12s examples/four-stroke-engine.reel

The window closes and audio stops at the end of the timeline. Press Escape
to dismiss it early. If another app has focus, click the model first.
--timeout adds a wall-clock deadline (e.g. 12s or 2m) from when playback
opens, including time spent paused. --mute skips voice synthesis and playback.

Drag the model to orbit, scroll to zoom, and Option-drag to move it.
Press Space to pause or resume, or F for playback controls.
`

func floatCmd(args []string, out, errs io.Writer) int {
	flags := flag.NewFlagSet("float", flag.ContinueOnError)
	flags.SetOutput(errs)
	flags.Usage = func() { fmt.Fprint(flags.Output(), floatUsage) }
	timeout := flags.Duration("timeout", 0, "maximum time on screen")
	mute := flags.Bool("mute", false, "skip narration")
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		fmt.Fprint(out, floatUsage)
		return 0
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 || *timeout < 0 {
		fmt.Fprint(errs, floatUsage)
		return 2
	}
	if !floatview.Supported {
		fmt.Fprintln(errs, "reel float requires the native macOS build. Use reel render for an MP4 on this platform.")
		return 1
	}
	file := flags.Arg(0)
	loadDotEnv(dotEnvPaths(file)...)
	p, err := floatpreview.Open(context.Background(), file, floatpreview.Options{
		Mute: *mute, NewVoice: narrationVoice, Log: func(s string) { fmt.Fprintln(errs, s) },
	})
	if err != nil {
		fmt.Fprintln(errs, "reel float:", err)
		return 1
	}
	fmt.Fprintln(errs, "Opening", p.Title, "· Esc closes · F shows controls")
	err = floatview.Run(floatview.Options{
		Title: p.Title, FPS: p.FPS, Duration: p.Duration, AudioWAV: p.AudioWAV, Timeout: *timeout,
	}, p.Draw)
	if err != nil {
		fmt.Fprintln(errs, "reel float:", err)
		return 1
	}
	return 0
}
