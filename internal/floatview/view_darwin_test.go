//go:build darwin && cgo

package floatview

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// AppKit needs the process's main thread. The separate test process enforces a
// no-window policy while running the same event and audio loop as the CLI.
func TestOffscreenTransport(t *testing.T) {
	helper := filepath.Join(t.TempDir(), "transport")
	build := exec.Command("xcrun", "clang", "-fobjc-arc", "-framework", "AppKit",
		"-framework", "QuartzCore", "-framework", "CoreGraphics", "-framework", "AVFoundation",
		"-framework", "CoreAudio", "testdata/transport.m", "-o", helper)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build native test: %v\n%s", err, out)
	}
	for _, mode := range []string{"escape", "paused", "natural", "narrated", "narrated-slow"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			out, err := exec.CommandContext(ctx, helper, mode).CombinedOutput()
			var exit *exec.ExitError
			if errors.As(err, &exit) && exit.ExitCode() == 77 {
				t.Skip("no macOS audio output device")
			}
			if err != nil {
				t.Fatalf("native transport: %v\n%s", err, out)
			}
			t.Logf("%s", out)
		})
	}
}
